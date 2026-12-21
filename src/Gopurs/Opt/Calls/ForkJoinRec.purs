-- | General automatic pure divide-and-conquer fork-join recursion pass for Go.
-- |
-- | Recognizes pure, non-TCO, self-recursive singleton workers containing 2 or 4
-- | independent recursive self-calls (either via a `Let` chain or nested inside
-- | pure `PrimOp` / `CtorSaturated` / `App` / `UncurriedApp` expressions) with a
-- | provable root granularity guard (unit-decrement `Int` depth parameter,
-- | branching recursive ADT spine depth, or native array length).
-- |
-- | Emits a three-function decomposition:
-- |   1. `<worker>___fj_seq`: sequential worker calling itself directly, eligible
-- |      for all post-codegen optimizations including per-goroutine `SlabLoops`.
-- |   2. `<worker>___fj_par`: bounded-depth goroutine fork-join worker using
-- |      `gopurs_runtime.ParJoinRec2` / `ParJoinRec4` (excluded from `SlabLoops`
-- |      so no mutable slab pointer ever crosses a goroutine boundary).
-- |   3. `<worker>`: fast entry dispatcher checking the root granularity guard
-- |      and `gopurs_runtime.FjDepthCutoff()` before entering `___fj_par`.
module Gopurs.Opt.Calls.ForkJoinRec
  ( tryPlan
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Foldable as Foldable
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Newtype (unwrap)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, sanitizeName)
import Gopurs.Ast.GoConversions (coerceGoExpr)
import Gopurs.Ast.GoFunctions (Parameters)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Ast.Walk (mapGoExprChildren)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, TranslateExpr, bindParameters, childContext, flattenStmts)
import Gopurs.Intrinsics.ArrayIntrinsics.AutoPar as AutoPar
import Gopurs.Metadata.ConstructorLayout as ConstructorLayout
import PureScript.Backend.Optimizer.Codegen.Tco (TcoAnalysis, TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.CoreFn as CoreFn
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator2(..), BackendOperatorNum(..), BackendSyntax(Accessor, App, Branch, CtorSaturated, Let, LetRec, Lit, Local, PrimOp, Typed, UncurriedApp, Var), Level(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type SelfCallSite =
  { args :: Array TcoExpr
  , mbId :: Maybe Ident
  , lvl :: Level
  }

type PreLet =
  { mbId :: Maybe Ident
  , lvl :: Level
  , val :: TcoExpr
  }

type ExtractedSite =
  { calls :: Array SelfCallSite
  , rewritten :: TcoExpr
  , preLets :: Array PreLet
  }

type RecCtorInfo =
  { hashStr :: String
  , sym :: GoSymbol
  , typeArgs :: Array GoType
  , recFields :: Array Int
  }

data RootGuard
  = IntDepthGuard String Int
  | AdtSpineGuard (Array { paramName :: String, ctors :: Array RecCtorInfo }) Int Int
  | ArrayLenGuard String Int

tryPlan
  :: TranslateExpr
  -> ExprContext
  -> String
  -> Parameters
  -> Map String ExprType
  -> Maybe ExprType
  -> GoType
  -> TcoExpr
  -> GoExpr
  -> Maybe (Array GoDecl)
tryPlan translate context fnIdent params paramExprTypes expectedBodyType resultType body originalSeqBody = do
  let arity = Array.length params
  guard (arity >= 1)
  nonSelfCost <- AutoPar.analyzePureWorkerBody context fnIdent body
  let
    modNameStr = context.modNameStr
    entryName = "Call_" <> modNameStr <> "_" <> fnIdent
    seqName = entryName <> "___fj_seq"
    parName = entryName <> "___fj_par"
  guard (hasAnyForkJoinSite modNameStr fnIdent arity body)
  let
    isHeavyLeaf = nonSelfCost.hasLoop || nonSelfCost.ops >= 64
    safeParams = Array.mapWithIndex
      (\i (Tuple p ty) -> Tuple (if p == "_" then "__fj_unused_" <> show i else p) ty)
      params
    paramNames = map fst safeParams
  rootGuard <- detectRootGuard context modNameStr fnIdent arity isHeavyLeaf params body
  let
    seqSym = generated modNameStr seqName
    parSym = generated modNameStr parName
    entrySym = generated modNameStr entryName
    seqBody = rewriteSelfSymbol entryName seqSym originalSeqBody
    seqDecl = GoFunctionDecl
      { name: seqSym
      , params: safeParams
      , result: resultType
      , body: seqBody
      }
    parParams = [ Tuple "__fj_depth" TypeInt64, Tuple "__fj_cutoff" TypeInt64 ] <> safeParams
    parCtx = context
      { depth = 0
      , bound = bindParameters params Map.empty
      , localExprTypes = paramExprTypes
      , tcoIdent = Nothing
      , loopCtx = []
      , options = { isTail: false, inEffectBlock: false }
      , mbExpectedExprType = expectedBodyType
      , mbExpectedGoType = Just resultType
      }
    seqCall = GoCall (GoRef (SymbolReference seqSym)) (map GoVar paramNames)
    cutoffCheck = GoIfElse
      (GoBinOp ">=" (GoVar "__fj_depth") (GoVar "__fj_cutoff"))
      [ GoReturn seqCall ]
      []
    parRes = emitParStmts translate parCtx fnIdent params expectedBodyType resultType parSym 0 body
    parDecl = GoFunctionDecl
      { name: parSym
      , params: parParams
      , result: resultType
      , body: GoBlock (Array.cons cutoffCheck parRes.stmts)
      }
    parEntryCall = GoCall (GoRef (SymbolReference parSym)) ([ GoInt 0, GoVar "__fj_cutoff" ] <> map GoVar paramNames)
    entryBody = emitEntryBody rootGuard seqCall parEntryCall
    entryDecl = GoFunctionDecl
      { name: entrySym
      , params: safeParams
      , result: resultType
      , body: entryBody
      }
  pure [ seqDecl, parDecl, entryDecl ]

rewriteSelfSymbol :: String -> GoSymbol -> GoExpr -> GoExpr
rewriteSelfSymbol entryName seqSym = go
  where
  go = case _ of
    GoRef (SymbolReference sym) | sym.name == entryName ->
      GoRef (SymbolReference seqSym)
    other ->
      mapGoExprChildren go other

emitEntryBody :: RootGuard -> GoExpr -> GoExpr -> GoExpr
emitEntryBody rootGuard seqCall parEntryCall = case rootGuard of
  IntDepthGuard p minD ->
    GoBlock
      [ GoIfElse
          (GoBinOp "<" (GoVar p) (GoCall (GoVar "int64") [ GoInt minD ]))
          [ GoReturn seqCall ]
          []
      , GoAssign "__fj_cutoff" (GoCall (GoSelector (GoVar "gopurs_runtime") "FjDepthCutoff") [])
      , GoIfElse
          (GoBinOp "<=" (GoVar "__fj_cutoff") (GoCall (GoVar "int64") [ GoInt 0 ]))
          [ GoReturn seqCall ]
          []
      , GoReturn parEntryCall
      ]
  ArrayLenGuard p minLen ->
    GoBlock
      [ GoIfElse
          (GoBinOp "<" (GoCall (GoVar "len") [ GoVar p ]) (GoInt minLen))
          [ GoReturn seqCall ]
          []
      , GoAssign "__fj_cutoff" (GoCall (GoSelector (GoVar "gopurs_runtime") "FjDepthCutoff") [])
      , GoIfElse
          (GoBinOp "<=" (GoVar "__fj_cutoff") (GoCall (GoVar "int64") [ GoInt 0 ]))
          [ GoReturn seqCall ]
          []
      , GoReturn parEntryCall
      ]
  AdtSpineGuard targets minL minR ->
    let
      spineChecks = Array.mapWithIndex (\idx tgt -> emitSpineCheck idx tgt minL minR seqCall) targets
    in
      GoBlock
        ( [ GoAssign "__fj_cutoff" (GoCall (GoSelector (GoVar "gopurs_runtime") "FjDepthCutoff") [])
          , GoIfElse
              (GoBinOp "<=" (GoVar "__fj_cutoff") (GoCall (GoVar "int64") [ GoInt 0 ]))
              [ GoReturn seqCall ]
              []
          ]
          <> Array.concat spineChecks
          <> [ GoReturn parEntryCall ]
        )

emitSpineCheck :: Int -> { paramName :: String, ctors :: Array RecCtorInfo } -> Int -> Int -> GoExpr -> Array GoExpr
emitSpineCheck idx tgt minL minR seqCall =
  let
    walkOne :: String -> Int -> (Array Int -> Maybe Int) -> Array GoExpr
    walkOne cursorName steps pickField =
      let
        stepCases = Array.mapMaybe (\c -> do
          fIdx <- pickField c.recFields
          let fieldExpr = GoConstructorAccess (GoVar cursorName) c.sym c.typeArgs fIdx false
          pure
            ( GoIfElse
                (GoBinOp "==" (GoSelector (GoVar cursorName) "IntVal") (rawGo c.hashStr))
                [ GoMutate cursorName fieldExpr
                , rawGo ("__fj_ok_" <> show idx <> " = true")
                ]
                []
            )) tgt.ctors
        loopBody =
          [ GoIfElse
              (GoBinOp "||"
                (GoBinOp "!=" (GoSelector (GoVar cursorName) "Type") (GoInt 9))
                (GoBinOp "==" (GoSelector (GoVar cursorName) "UnsafePtr") (rawGo "nil")))
              [ GoReturn seqCall ]
              []
          , GoAssign ("__fj_ok_" <> show idx) (GoVar "false")
          ]
          <> stepCases
          <> [ GoIfElse
                 (GoPrefixOp "!" (GoVar ("__fj_ok_" <> show idx)))
                 [ GoReturn seqCall ]
                 []
             ]
      in
        [ GoAssign cursorName (GoVar tgt.paramName)
        , rawGo ("for __fj_i := 0; __fj_i < " <> show steps <> "; __fj_i++ {")
        ]
        <> loopBody
        <> [ rawGo "}" ]
  in
    walkOne ("__fj_cl_" <> show idx) minL Array.head
      <> walkOne ("__fj_cr_" <> show idx) minR Array.last

-- | Detect a provable root granularity guard from the function's parameters and body.
detectRootGuard :: ExprContext -> String -> String -> Int -> Boolean -> Parameters -> TcoExpr -> Maybe RootGuard
detectRootGuard context modNameStr fnIdent arity isHeavyLeaf params body =
  case detectIntDepthGuard of
    Just g -> Just g
    Nothing -> case detectAdtSpineGuard of
      Just g -> Just g
      Nothing -> detectArrayLenGuard
  where
  fjCalls :: Array (Tuple (Map String String) (Array TcoExpr))
  fjCalls = collectCalls Map.empty body

  decSrcOf :: Map String String -> TcoExpr -> Maybe String
  decSrcOf decMap e = case unwrapTcoExpr e of
    PrimOp (Op2 (OpIntNum OpSubtract) lhs rhs) -> case unwrapTcoExpr rhs of
      Lit (LitInt 1) -> localNameOf lhs
      _ -> Nothing
    PrimOp (Op2 (OpIntNum OpAdd) lhs rhs) -> case unwrapTcoExpr rhs of
      Lit (LitInt (-1)) -> localNameOf lhs
      _ -> case unwrapTcoExpr lhs of
        Lit (LitInt (-1)) -> localNameOf rhs
        _ -> Nothing
    _ -> localNameOf e >>= flip Map.lookup decMap

  collectCalls :: Map String String -> TcoExpr -> Array (Tuple (Map String String) (Array TcoExpr))
  collectCalls decMap e = case extractForkJoinSites modNameStr fnIdent arity 0 e of
    Just site ->
      let
        dm' = foldl
          (\dm l ->
            let nm = localId l.mbId l.lvl
            in case decSrcOf dm l.val of
              Just src | nm /= "_" -> Map.insert nm src dm
              _ -> dm)
          decMap
          site.preLets
      in map (\c -> Tuple dm' c.args) site.calls
    Nothing -> case unwrapTcoExpr e of
      Let mbId lvl val inner ->
        let
          nm = localId mbId lvl
          dm' = case decSrcOf decMap val of
            Just src | nm /= "_" -> Map.insert nm src decMap
            _ -> decMap
        in collectCalls dm' inner
      Branch branches def ->
        Array.concatMap (\(Pair _ arm) -> collectCalls decMap arm) (NEA.toArray branches)
          <> collectCalls decMap def
      LetRec _ _ inner ->
        collectCalls decMap inner
      _ -> []

  detectIntDepthGuard :: Maybe RootGuard
  detectIntDepthGuard =
    if Array.null fjCalls then Nothing
    else Array.findMap (\(Tuple i (Tuple pName goTy)) ->
      if pName /= "_" && goTy == TypeInt64
        && Array.all (\(Tuple dm args) ->
             case Array.index args i of
               Just a -> decSrcOf dm a == Just pName
               Nothing -> false
           ) fjCalls
      then Just (IntDepthGuard pName (if isHeavyLeaf then 8 else 15))
      else Nothing
    ) (Array.mapWithIndex Tuple params)

  detectAdtSpineGuard :: Maybe RootGuard
  detectAdtSpineGuard =
    let
      targets = Array.mapMaybe (\(Tuple pName goTy) ->
        if pName == "_" || goTy /= TypeValue then Nothing
        else
          let ctors = collectRecCtorsForParam pName
          in if Array.null ctors then Nothing
             else Just { paramName: pName, ctors }
      ) params
    in
      if Array.null targets then Nothing
      else Just (AdtSpineGuard targets (if isHeavyLeaf then 13 else 15) (if isHeavyLeaf then 6 else 14))

  collectRecCtorsForParam :: String -> Array RecCtorInfo
  collectRecCtorsForParam pName =
    let
      goC :: Map String { mbMod :: Maybe ModuleName, ctorName :: String, typeName :: String, fields :: Set Int } -> TcoExpr -> Map String { mbMod :: Maybe ModuleName, ctorName :: String, typeName :: String, fields :: Set Int }
      goC acc expr@(TcoExpr _ syn) =
        let
          acc1 = case unwrapTcoExpr expr of
            Accessor base (GetCtorField (Qualified mbMod _) _ (ProperName typeName) (Ident ctorName) _ fIdx)
              | localNameOf base == Just pName ->
                  let
                    defMod = case mbMod of
                      Just (ModuleName m) -> m
                      Nothing -> modNameStr
                    ctorLayout = ConstructorLayout.layout context.metadata defMod ctorName Nothing
                    isSameAdtName adtName adtParts =
                      adtName == typeName
                        || Array.last adtParts == Just typeName
                        || String.stripSuffix (Pattern ("." <> typeName)) adtName /= Nothing
                    isRecField = case ctorLayout.constructorFields of
                      Just ci -> case Array.index ci.fields fIdx of
                        Just (ADT adtName adtParts _) -> isSameAdtName adtName adtParts
                        Just (CoreFn.TypeApp (ADT adtName adtParts _) _) -> isSameAdtName adtName adtParts
                        _ -> false
                      Nothing -> false
                  in
                    if isRecField && not (Set.member ctorLayout.identity.structName context.metadata.elidedCtors) then
                      let key = defMod <> "." <> ctorName
                      in Map.alter
                           (\cur -> Just case cur of
                             Just prev -> prev { fields = Set.insert fIdx prev.fields }
                             Nothing -> { mbMod, ctorName, typeName, fields: Set.singleton fIdx })
                           key
                           acc
                    else acc
            _ -> acc
        in
          Foldable.foldl goC acc1 syn

      collected = Map.values (goC Map.empty body)
    in
      Array.mapMaybe (\entry ->
        let fs = Array.sort (Array.fromFoldable entry.fields)
        in if Array.length fs < 2 then Nothing
           else
             let
               defMod = case entry.mbMod of
                 Just (ModuleName m) -> m
                 Nothing -> modNameStr
               ctorLayout = ConstructorLayout.layout context.metadata defMod entry.ctorName Nothing
               typeArgs = map (const TypeValue) (fromMaybe [] (map _.vars ctorLayout.constructorFields))
             in
               Just
                 { hashStr: hashString ctorLayout.identity.baseStructName
                 , sym: ctorLayout.identity.symbol
                 , typeArgs
                 , recFields: fs
                 }
      ) (Array.fromFoldable collected)

  detectArrayLenGuard :: Maybe RootGuard
  detectArrayLenGuard =
    Array.findMap (\(Tuple pName goTy) -> case goTy of
      TypeNativeArray _ | pName /= "_" -> Just (ArrayLenGuard pName 256)
      _ -> Nothing
    ) params

-- | Translate a function body in parallel fork-join return position.
emitParStmts
  :: TranslateExpr
  -> ExprContext
  -> String
  -> Parameters
  -> Maybe ExprType
  -> GoType
  -> GoSymbol
  -> Int
  -> TcoExpr
  -> { stmts :: Array GoExpr, nextId :: Int }
emitParStmts translate ctx fnIdent params expectedBodyType resultType parSym nextId expr =
  let
    arity = Array.length params
    modNameStr = ctx.modNameStr
  in
    case extractForkJoinSites modNameStr fnIdent arity nextId expr of
      Just site ->
        emitForkJoinSite translate ctx fnIdent params expectedBodyType resultType parSym nextId site
      Nothing -> case unwrapTcoExpr expr of
        Branch branches def ->
          let
            step acc (Pair cond arm) =
              let
                cRes = translate (childContext ctx Nothing) acc.nextId cond
                cBool = coerceGoExpr ctx.codegenStateRef modNameStr cRes.expr cRes.exprType TypeBool
                aRes = emitParStmts translate ctx fnIdent params expectedBodyType resultType parSym cRes.nextId arm
              in
                { stmts: acc.stmts <> flattenStmts cRes.stmts <> [ GoIfElse cBool aRes.stmts [] ]
                , nextId: aRes.nextId
                }
            branchRes = foldl step { stmts: [], nextId } (NEA.toArray branches)
            defRes = emitParStmts translate ctx fnIdent params expectedBodyType resultType parSym branchRes.nextId def
          in
            { stmts: branchRes.stmts <> defRes.stmts, nextId: defRes.nextId }
        Let mbId lvl val inner | hasAnyForkJoinSite modNameStr fnIdent arity inner || containsSelfCall modNameStr fnIdent inner ->
          let
            bRes = bindLocal translate ctx nextId mbId lvl val
            iRes = emitParStmts translate bRes.ctx fnIdent params expectedBodyType resultType parSym bRes.nextId inner
          in
            { stmts: bRes.stmts <> iRes.stmts, nextId: iRes.nextId }
        _ -> case matchSelfCall modNameStr fnIdent arity expr of
          Just singleArgs | not (Array.any (containsSelfCall modNameStr fnIdent) singleArgs) ->
            let
              evalRes = emitParCallArgs translate ctx params parSym nextId singleArgs
            in
              { stmts: evalRes.stmts <> [ GoReturn evalRes.callExpr ], nextId: evalRes.nextId }
          _ ->
            let
              res = translate ctx nextId expr
              retExpr = coerceGoExpr ctx.codegenStateRef modNameStr res.expr res.exprType resultType
            in
              { stmts: flattenStmts res.stmts <> [ GoReturn retExpr ], nextId: res.nextId }

emitForkJoinSite
  :: TranslateExpr
  -> ExprContext
  -> String
  -> Parameters
  -> Maybe ExprType
  -> GoType
  -> GoSymbol
  -> Int
  -> ExtractedSite
  -> { stmts :: Array GoExpr, nextId :: Int }
emitForkJoinSite translate ctx0 fnIdent params expectedBodyType resultType parSym nextId0 site =
  let
    preRes = foldl
      (\acc pl ->
        let r = bindLocal translate acc.ctx acc.nextId pl.mbId pl.lvl pl.val
        in { ctx: r.ctx, stmts: acc.stmts <> r.stmts, nextId: r.nextId })
      { ctx: ctx0, stmts: [], nextId: nextId0 }
      site.preLets
    ctxPre = preRes.ctx
    -- Reserve unique closure ids and build one zero-arg Go closure per self-call.
    closuresRes = foldl
      (\acc sc ->
        let
          callEval = emitParCallArgs translate ctxPre params parSym acc.nextId sc.args
          fnExpr = GoFuncBlock [] (callEval.stmts <> [ GoReturn callEval.callExpr ]) resultType
        in
          { closures: Array.snoc acc.closures fnExpr
          , nextId: callEval.nextId
          })
      { closures: [], nextId: preRes.nextId + 16 }
      site.calls
    arrVar = "__fj_res_" <> show preRes.nextId
    joinFn = if Array.length site.calls == 4 then "ParJoinRec4" else "ParJoinRec2"
    joinCall = GoCall (GoSelector (GoVar "gopurs_runtime") joinFn) ([ GoVar "__fj_depth" ] <> closuresRes.closures)
    joinAssign = GoAssign arrVar joinCall
    bindRes = foldl
      (\acc (Tuple i sc) ->
        let
          origName = localId sc.mbId sc.lvl
          goName = origName <> "_fj_" <> show acc.nextId
          newBound = Map.insert origName { name: goName, goType: resultType } acc.ctx.bound
          newTypes = case expectedBodyType of
            Just ty | ty /= Any -> Map.insert origName ty acc.ctx.localExprTypes
            _ -> acc.ctx.localExprTypes
          assignStmts =
            [ GoAssign goName (GoIndex (GoVar arrVar) (GoInt i))
            , rawGo ("_ = " <> goName)
            ]
        in
          { ctx: acc.ctx { bound = newBound, localExprTypes = newTypes }
          , stmts: acc.stmts <> assignStmts
          , nextId: acc.nextId + 1
          })
      { ctx: ctxPre, stmts: [], nextId: closuresRes.nextId }
      (Array.mapWithIndex Tuple site.calls)
    afterRes = emitParStmts translate bindRes.ctx fnIdent params expectedBodyType resultType parSym bindRes.nextId site.rewritten
  in
    { stmts: preRes.stmts <> [ joinAssign ] <> bindRes.stmts <> afterRes.stmts
    , nextId: afterRes.nextId
    }

emitParCallArgs
  :: TranslateExpr
  -> ExprContext
  -> Parameters
  -> GoSymbol
  -> Int
  -> Array TcoExpr
  -> { stmts :: Array GoExpr, callExpr :: GoExpr, nextId :: Int }
emitParCallArgs translate ctx params parSym nextId args =
  let
    step acc (Tuple (Tuple _ paramTy) argExpr) =
      let
        r = translate (childContext ctx Nothing) acc.nextId argExpr
        coerced = coerceGoExpr ctx.codegenStateRef ctx.modNameStr r.expr r.exprType paramTy
      in
        { stmts: acc.stmts <> flattenStmts r.stmts
        , exprs: Array.snoc acc.exprs coerced
        , nextId: r.nextId
        }
    evaluated = foldl step { stmts: [], exprs: [], nextId } (Array.zip params args)
    nextDepth = GoBinOp "+" (GoVar "__fj_depth") (GoCall (GoVar "int64") [ GoInt 1 ])
    callExpr = GoCall (GoRef (SymbolReference parSym)) ([ nextDepth, GoVar "__fj_cutoff" ] <> evaluated.exprs)
  in
    { stmts: evaluated.stmts, callExpr, nextId: evaluated.nextId }

bindLocal
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> Maybe Ident
  -> Level
  -> TcoExpr
  -> { ctx :: ExprContext, stmts :: Array GoExpr, nextId :: Int }
bindLocal translate ctx nextId mbId lvl val =
  let
    origName = localId mbId lvl
    goName = origName <> "_fj_" <> show nextId
    r = translate (childContext ctx Nothing) (nextId + 1) val
    newBound = Map.insert origName { name: goName, goType: r.exprType } ctx.bound
    valTy = getExprType val
    newTypes = if valTy == Any then ctx.localExprTypes else Map.insert origName valTy ctx.localExprTypes
    bindStmts =
      flattenStmts r.stmts
        <> [ GoAssign goName r.expr
           , rawGo ("_ = " <> goName)
           ]
  in
    { ctx: ctx { bound = newBound, localExprTypes = newTypes }
    , stmts: bindStmts
    , nextId: r.nextId
    }

-- | Match a saturated direct self-call `fnIdent(arg0, ..., argK-1)`.
matchSelfCall :: String -> String -> Int -> TcoExpr -> Maybe (Array TcoExpr)
matchSelfCall owner fnIdent arity expr =
  let
    Tuple callee spine = collectGoSpine expr
    args = getGoSpineArgs spine
  in
    case unwrapTcoExpr callee of
      Var (Qualified moduleName (Ident ident))
        | sanitizeName ident == fnIdent
          && Array.length args == arity
          && (moduleName == Nothing || map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) moduleName == Just owner) ->
            Just args
      _ -> Nothing

containsSelfCall :: String -> String -> TcoExpr -> Boolean
containsSelfCall owner fnIdent = go
  where
  go (TcoExpr _ syn) = case syn of
    Var (Qualified moduleName (Ident ident)) ->
      sanitizeName ident == fnIdent
        && (moduleName == Nothing || map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) moduleName == Just owner)
    other ->
      Foldable.any go other

mentionsAnyLevel :: Set Level -> TcoExpr -> Boolean
mentionsAnyLevel lvls = go
  where
  go (TcoExpr _ syn) = case syn of
    Local _ lvl -> Set.member lvl lvls
    other -> Foldable.any go other

localNameOf :: TcoExpr -> Maybe String
localNameOf expr = case unwrapTcoExpr expr of
  Local mbId lvl -> Just (localId mbId lvl)
  _ -> Nothing

-- | Extract 2 or 4 independent direct self-calls from either a `Let` chain
-- | (Form A) or nested pure `PrimOp` / `CtorSaturated` / `App` / `UncurriedApp`
-- | expressions up to depth 3 (Form B).
extractForkJoinSites :: String -> String -> Int -> Int -> TcoExpr -> Maybe ExtractedSite
extractForkJoinSites owner fnIdent arity seedId expr =
  case tryLetChain [] expr of
    Just r -> Just r
    Nothing -> tryInlineExpr expr
  where
  tryLetChain pre e = case unwrapTcoExpr e of
    Let mbId lvl val inner ->
      case matchSelfCall owner fnIdent arity val of
        Just args0 | not (Array.any (containsSelfCall owner fnIdent) args0) ->
          collectMoreLets [ { args: args0, mbId, lvl } ] [] inner
        _ | not (containsSelfCall owner fnIdent val) ->
          tryLetChain (Array.snoc pre { mbId, lvl, val }) inner
        _ -> Nothing
    _ -> Nothing
    where
    collectMoreLets calls midLets cur =
      let
        boundLvls = Set.fromFoldable (map _.lvl calls)
      in
        case unwrapTcoExpr cur of
          Let mbId2 lvl2 val2 inner2 ->
            let
              indep = not (mentionsAnyLevel boundLvls val2)
            in
              case matchSelfCall owner fnIdent arity val2 of
                Just args2 | indep && not (Array.any (containsSelfCall owner fnIdent) args2) && Array.length calls < 4 ->
                  let calls' = Array.snoc calls { args: args2, mbId: mbId2, lvl: lvl2 }
                  in if Array.length calls' == 4 then
                       Just { calls: calls', rewritten: inner2, preLets: pre <> midLets }
                     else case collectMoreLets calls' midLets inner2 of
                       Just r4 -> Just r4
                       Nothing ->
                         if Array.length calls' == 2 then
                           Just { calls: calls', rewritten: inner2, preLets: pre <> midLets }
                         else Nothing
                _ | indep && not (containsSelfCall owner fnIdent val2) && Array.length midLets < 4 ->
                  collectMoreLets calls (Array.snoc midLets { mbId: mbId2, lvl: lvl2, val: val2 }) inner2
                _ -> Nothing
          _ -> Nothing

  mkPlaceholder :: TcoAnalysis -> Int -> { mbId :: Maybe Ident, lvl :: Level, ref :: TcoExpr }
  mkPlaceholder an idx =
    let
      mbId = Just (Ident "__fj_r")
      lvl = Level (1000000 + seedId * 8 + idx)
    in
      { mbId, lvl, ref: TcoExpr an (Local mbId lvl) }

  tryInlineExpr e =
    let
      stepDepth :: Int -> { calls :: Array SelfCallSite, expr :: TcoExpr } -> TcoExpr -> { calls :: Array SelfCallSite, expr :: TcoExpr }
      stepDepth d st sub@(TcoExpr an syn) =
        if Array.length st.calls >= 4 then { calls: st.calls, expr: sub }
        else case matchSelfCall owner fnIdent arity sub of
          Just args | not (Array.any (containsSelfCall owner fnIdent) args) ->
            let p = mkPlaceholder an (Array.length st.calls)
            in { calls: Array.snoc st.calls { args, mbId: p.mbId, lvl: p.lvl }, expr: p.ref }
          _ | d <= 0 -> { calls: st.calls, expr: sub }
          _ -> case syn of
            Typed ty inner ->
              let r = stepDepth d st inner
              in { calls: r.calls, expr: TcoExpr an (Typed ty r.expr) }
            Syn.TypeApp inner ty ->
              let r = stepDepth d st inner
              in { calls: r.calls, expr: TcoExpr an (Syn.TypeApp r.expr ty) }
            PrimOp (Op2 op a b) ->
              let
                rA = stepDepth (d - 1) st a
                rB = stepDepth (d - 1) { calls: rA.calls, expr: b } b
              in
                { calls: rB.calls, expr: TcoExpr an (PrimOp (Op2 op rA.expr rB.expr)) }
            CtorSaturated q ct pn cn fields ->
              let
                res = foldl
                  (\acc (Tuple fnm fe) ->
                    let r = stepDepth (d - 1) { calls: acc.calls, expr: fe } fe
                    in { calls: r.calls, fs: Array.snoc acc.fs (Tuple fnm r.expr) })
                  { calls: st.calls, fs: [] }
                  fields
              in
                { calls: res.calls, expr: TcoExpr an (CtorSaturated q ct pn cn res.fs) }
            App fn args ->
              let
                rFn = stepDepth (d - 1) st fn
                res = foldl
                  (\acc ae ->
                    let r = stepDepth (d - 1) { calls: acc.calls, expr: ae } ae
                    in { calls: r.calls, as: Array.snoc acc.as r.expr })
                  { calls: rFn.calls, as: [] }
                  (NEA.toArray args)
              in case NEA.fromArray res.as of
                Just asNe -> { calls: res.calls, expr: TcoExpr an (App rFn.expr asNe) }
                Nothing -> { calls: st.calls, expr: sub }
            UncurriedApp fn args ->
              let
                res = foldl
                  (\acc ae ->
                    let r = stepDepth (d - 1) { calls: acc.calls, expr: ae } ae
                    in { calls: r.calls, as: Array.snoc acc.as r.expr })
                  { calls: st.calls, as: [] }
                  args
              in
                { calls: res.calls, expr: TcoExpr an (UncurriedApp fn res.as) }
            _ -> { calls: st.calls, expr: sub }

      finish calls rewritten =
        if Array.length calls == 2 || Array.length calls == 4 then
          Just { calls, rewritten, preLets: [] }
        else Nothing
    in
      case unwrapTcoExpr e of
        PrimOp (Op2 _ _ _) ->
          let r = stepDepth 3 { calls: [], expr: e } e
          in finish r.calls r.expr
        CtorSaturated _ _ _ _ _ ->
          let r = stepDepth 3 { calls: [], expr: e } e
          in finish r.calls r.expr
        App _ _ ->
          let r = stepDepth 3 { calls: [], expr: e } e
          in finish r.calls r.expr
        UncurriedApp _ _ ->
          let r = stepDepth 3 { calls: [], expr: e } e
          in finish r.calls r.expr
        _ -> Nothing

hasAnyForkJoinSite :: String -> String -> Int -> TcoExpr -> Boolean
hasAnyForkJoinSite owner fnIdent arity = go
  where
  go e =
    if isJust (extractForkJoinSites owner fnIdent arity 0 e) then true
    else case unwrapTcoExpr e of
      Branch branches def ->
        Array.any (\(Pair _ arm) -> go arm) (NEA.toArray branches) || go def
      Let _ _ _ inner -> go inner
      LetRec _ _ inner -> go inner
      _ -> false
