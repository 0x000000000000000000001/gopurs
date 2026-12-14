module Gopurs.Intrinsics.FoldableOps.Common
  ( emitHoistedRefUpdateLoop
  , emitRefModify
  , emitRefModifyBody
  , emitRefModifyImmediate
  , emitRefModifyImpl
  , extractHoistedRefModify
  , extractPureReadEffect
  , isPureScalarGoType
  , isPureTotalValue
  , named
  , namedPrefix
  , neutralExpr
  , unwrapLets
  , unwrapPureEffect
  , usesLevel
  ) where

import Prelude
import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Opt.Fusion.ArrayTraverseTotal as ArrayTraverseTotal
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident, Literal(..), ModuleName(..), Prop(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendOperator(..), BackendSyntax(..), Level)
import PureScript.Backend.Optimizer.Syntax as Syn

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false
namedPrefix :: String -> String -> TcoExpr -> Boolean
namedPrefix modName base expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName)
    && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false
unwrapLets :: TcoExpr -> { lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }, body :: TcoExpr }
unwrapLets expr = case unwrapTcoExpr expr of
  Let ident lvl val inner ->
    let rest = unwrapLets inner
    in { lets: Array.cons { ident, lvl, val } rest.lets, body: rest.body }
  _ -> { lets: [], body: expr }
emitRefModifyBody :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitRefModifyBody translate context nextId expr =
  let Tuple fn spine = collectGoSpine expr
  in emitRefModifyImpl true translate context nextId fn (getGoSpineArgs spine)
emitRefModifyImmediate :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitRefModifyImmediate = emitRefModifyBody
emitRefModify :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitRefModify = emitRefModifyImpl false
emitRefModifyImpl :: Boolean -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitRefModifyImpl immediate translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  kind <-
    if named "Effect.Ref" "modifyImpl" fn && Array.length args == 2 then Just "modifyImpl"
    else if (namedPrefix "Effect.Ref" "modify_" fn || namedPrefix "Effect.Ref" "modify" fn) && Array.length args == 2 then
      Just (if namedPrefix "Effect.Ref" "modify_" fn then "modify_" else "modify")
    else Nothing
  cbArg <- Array.index args 0
  refArg <- Array.index args 1
  Tuple paramKey innerBody <- case unwrapTcoExpr cbArg of
    Abs params body | NEA.length params == 1 ->
      let Tuple ident lvl = NEA.head params
      in Just (Tuple (localId ident lvl) body)
    _ -> Nothing
  let unwrapped = unwrapLets innerBody
  Tuple stateExpr mbValueExpr <- case kind of
    "modifyImpl" -> case unwrapTcoExpr unwrapped.body of
      Lit (LitRecord props) | Array.length props == 2 -> do
        sProp <- Array.find (\(Prop k _) -> k == "state") props
        vProp <- Array.find (\(Prop k _) -> k == "value") props
        case sProp, vProp of
          Prop _ se, Prop _ ve -> Just (Tuple se (Just ve))
      _ -> Nothing
    "modify" -> Just (Tuple unwrapped.body (Just unwrapped.body))
    _ -> Just (Tuple unwrapped.body Nothing)
  let
    resRef = translate (childContext context Nothing) nextId refArg
    refBox = boxGoExpr codegenStateRef modNameStr resRef.expr resRef.exprType
    suffix = show resRef.nextId
    refVar = "refMod_ref_" <> suffix
    curVar = "refMod_cur_" <> suffix
    initBound = Map.insert paramKey { name: curVar, goType: TypeValue } context.bound
    letAcc = foldl
      (\acc item ->
        let r = translate (childContext (context { bound = acc.bound }) Nothing) acc.nextId item.val
            origKey = localId item.ident item.lvl
            vName = origKey <> "_rm_" <> show r.nextId
        in { stmts: acc.stmts <> flattenStmts r.stmts <> [ GoAssign vName r.expr ]
           , bound: Map.insert origKey { name: vName, goType: r.exprType } acc.bound
           , nextId: r.nextId + 1
           })
      { stmts: [], bound: initBound, nextId: resRef.nextId + 1 }
      unwrapped.lets
    resState = translate (childContext (context { bound = letAcc.bound }) Nothing) letAcc.nextId stateExpr
    stateBox = boxGoExpr codegenStateRef modNameStr resState.expr resState.exprType
    stVar = "refMod_st_" <> suffix
    valVar = "refMod_val_" <> suffix
    { extraStmts, valExpr, valType, finalNextId } = case kind, mbValueExpr of
      "modifyImpl", Just valueExpr ->
        let resVal = translate (childContext (context { bound = letAcc.bound }) Nothing) resState.nextId valueExpr
        in { extraStmts: flattenStmts resVal.stmts, valExpr: resVal.expr, valType: resVal.exprType, finalNextId: resVal.nextId }
      "modify", _ ->
        let newStateVar = "refMod_next_" <> suffix
        in { extraStmts: [ GoAssign newStateVar resState.expr ], valExpr: GoVar newStateVar, valType: resState.exprType, finalNextId: resState.nextId }
      _, _ ->
        { extraStmts: [], valExpr: rawGo "gopurs_runtime.Value{}", valType: TypeValue, finalNextId: resState.nextId }
    storeExpr = case kind of
      "modify" -> boxGoExpr codegenStateRef modNameStr valExpr valType
      _ -> stateBox
    runStmts =
      [ GoAssign stVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ GoVar refVar ])
      , GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") "Lock") []
      , GoAssign curVar (GoSelector (GoVar stVar) "Val")
      ]
      <> letAcc.stmts
      <> flattenStmts resState.stmts
      <> extraStmts
      <> [ GoMutate (stVar <> ".Val") storeExpr
         , GoAssign valVar valExpr
         , GoCall (GoSelector (GoSelector (GoVar stVar) "Mu") "Unlock") []
         ]
  if immediate then
    pure
      { stmts: resRef.stmts <> StmtLeaf (GoAssign refVar refBox) <> foldl (\a s -> a <> StmtLeaf s) StmtEmpty runStmts
      , expr: GoVar valVar
      , exprType: valType
      , nextId: finalNextId
      }
  else
    let valBox = boxGoExpr codegenStateRef modNameStr (GoVar valVar) valType
    in pure
      { stmts: resRef.stmts <> StmtLeaf (GoAssign refVar refBox)
      , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
          [ GoFuncBlock [ Tuple "_" TypeValue ] (runStmts <> [ GoReturn valBox ]) TypeValue ]
      , exprType: TypeValue
      , nextId: finalNextId
      }
isPureTotalValue :: Map.Map String { name :: String, goType :: GoType } -> Array Level -> TcoExpr -> Boolean
isPureTotalValue bound localLevels expr =
  ArrayTraverseTotal.totalInt localLevels expr || case unwrapTcoExpr expr of
    Lit (LitNumber _) -> true
    Lit (LitString _) -> true
    Lit (LitChar _) -> true
    Lit (LitBoolean _) -> true
    Local ident lvl ->
      Array.elem lvl localLevels || case Map.lookup (localId ident lvl) bound of
        Just { goType } -> goType == TypeInt64 || goType == TypeFloat64 || goType == TypeString || goType == TypeBool
        Nothing -> false
    Accessor base (GetProp _) -> isPureNativeRecordAccess bound base
    PrimOp (Op2 _ l r) -> isPureTotalValue bound localLevels l && isPureTotalValue bound localLevels r
    PrimOp (Op1 _ v) -> isPureTotalValue bound localLevels v
    _ -> false
isPureNativeRecordAccess :: Map.Map String { name :: String, goType :: GoType } -> TcoExpr -> Boolean
isPureNativeRecordAccess bound expr = case unwrapTcoExpr expr of
  Local ident lvl -> case Map.lookup (localId ident lvl) bound of
    Just { goType: TypeRecord _ } -> true
    _ -> false
  _ -> false
unwrapPureEffect :: Map.Map String { name :: String, goType :: GoType } -> Array Level -> TcoExpr -> Maybe TcoExpr
unwrapPureEffect bound levels expr = case unwrapTcoExpr expr of
  EffectPure val -> Just val
  EffectDefer inner -> unwrapPureEffect bound levels inner
  Let ident lvl val body -> do
    guard (isPureTotalValue bound levels val)
    inner <- unwrapPureEffect bound (Array.snoc levels lvl) body
    pure (TcoExpr (case expr of TcoExpr a _ -> a) (Let ident lvl val inner))
  _ -> Nothing
isPureScalarGoType :: GoType -> Boolean
isPureScalarGoType = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeString -> true
  TypeBool -> true
  _ -> false
usesLevel :: Level -> TcoExpr -> Boolean
usesLevel target (TcoExpr _ syntax) = case syntax of
  Local _ lvl -> lvl == target
  _ -> Syn.anySyntaxChild (usesLevel target) syntax
neutralExpr :: TcoExpr -> NeutralExpr
neutralExpr (TcoExpr _ syntax) = NeutralExpr (map neutralExpr syntax)
-- Shared pure loop-invariant Effect.Ref.modify_/modify/modifyImpl extractor
-- for Effect.forE and Effect.foreachE so the lock is acquired once outside the loop.
extractHoistedRefModify
  :: Map.Map String { name :: String, goType :: GoType }
  -> Level
  -> TcoExpr
  -> Maybe
       { refArg :: TcoExpr
       , curKey :: String
       , curLvl :: Level
       , lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
       , stateExpr :: TcoExpr
       , stateIsInt :: Boolean
       }
extractHoistedRefModify bound elemLvl effBody = do
  let
    unwrappedBody = case unwrapTcoExpr effBody of
      EffectDefer inner -> inner
      _ -> effBody
    Tuple modFn modSpine = collectGoSpine unwrappedBody
    modArgs = getGoSpineArgs modSpine
  Tuple kind (Tuple cbMod refArg) <- case modArgs of
    [ cb, ref ] | named "Effect.Ref" "modifyImpl" modFn -> Just (Tuple "modifyImpl" (Tuple cb ref))
    [ cb, ref ] | namedPrefix "Effect.Ref" "modify_" modFn || namedPrefix "Effect.Ref" "modify" modFn ->
      Just (Tuple "modify_" (Tuple cb ref))
    _ -> Nothing
  guard (case unwrapTcoExpr refArg of
    Local _ rLvl -> rLvl /= elemLvl
    _ -> false)
  Tuple curKey curLvl <- case unwrapTcoExpr cbMod of
    Abs curParams _ | NEA.length curParams == 1 ->
      let Tuple cid clvl = NEA.head curParams
      in Just (Tuple (localId cid clvl) clvl)
    _ -> Nothing
  innerModBody <- case unwrapTcoExpr cbMod of
    Abs _ mb -> Just mb
    _ -> Nothing
  let uMod = unwrapLets innerModBody
  stateExpr <- case kind of
    "modifyImpl" -> case unwrapTcoExpr uMod.body of
      Lit (LitRecord props) | Array.length props == 2 -> do
        Prop _ se <- Array.find (\(Prop k _) -> k == "state") props
        pure se
      _ -> Nothing
    _ -> Just uMod.body
  let
    checkAcc = foldl (\acc item ->
      { ok: acc.ok && isPureTotalValue bound acc.levels item.val
      , levels: Array.snoc acc.levels item.lvl
      }) { ok: true, levels: [ elemLvl, curLvl ] } uMod.lets
  guard (checkAcc.ok && isPureTotalValue bound checkAcc.levels stateExpr)
  let stateIsInt = getExprType stateExpr == Int || ArrayTraverseTotal.totalInt checkAcc.levels stateExpr
  pure { refArg, curKey, curLvl, lets: uMod.lets, stateExpr, stateIsInt }
emitHoistedRefUpdateLoop
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> String
  -> (Array GoExpr -> GoExpr)
  -> GoExpr
  -> Map.Map String { name :: String, goType :: GoType }
  -> { refArg :: TcoExpr
     , curKey :: String
     , curLvl :: Level
     , lets :: Array { ident :: Maybe Ident, lvl :: Level, val :: TcoExpr }
     , stateExpr :: TcoExpr
     , stateIsInt :: Boolean
     }
  -> { preStmts :: StmtTree, loopBlock :: GoExpr, nextId :: Int }
emitHoistedRefUpdateLoop translate context@{ codegenStateRef, modNameStr } nextId suffix makeFor nonEmptyCond bound1 info =
  let
    resRef = translate (childContext context Nothing) nextId info.refArg
    refStVar = "effLoop_refSt_" <> suffix
    buildLoop curGoTy curVarName nid =
      let
        initB = Map.insert info.curKey { name: curVarName, goType: curGoTy } bound1
        letAcc = foldl
          (\acc item ->
            let r = translate (childContext (context { bound = acc.bound }) Nothing) acc.nextId item.val
                origKey = localId item.ident item.lvl
                vName = origKey <> "_el_" <> show r.nextId
            in { stmts: acc.stmts <> flattenStmts r.stmts <> [ GoAssign vName r.expr ]
               , bound: Map.insert origKey { name: vName, goType: r.exprType } acc.bound
               , nextId: r.nextId + 1
               })
          { stmts: [], bound: initB, nextId: nid }
          info.lets
        rState = translate (childContext (context { bound = letAcc.bound }) (if curGoTy == TypeInt64 then Just Int else Nothing)) letAcc.nextId info.stateExpr
        nextStateVal = if curGoTy == TypeInt64
          then coerceGoExpr codegenStateRef modNameStr rState.expr rState.exprType TypeInt64
          else boxGoExpr codegenStateRef modNameStr rState.expr rState.exprType
        loopStmt = makeFor (letAcc.stmts <> flattenStmts rState.stmts <> [ GoMutate curVarName nextStateVal ])
      in { loopStmt, nextId: rState.nextId }
    valLoop = buildLoop TypeValue ("effLoop_curV_" <> suffix) (resRef.nextId + 1)
    valBranch =
      [ GoAssign ("effLoop_curV_" <> suffix) (GoSelector (GoVar refStVar) "Val")
      , valLoop.loopStmt
      , GoMutate (refStVar <> ".Val") (GoVar ("effLoop_curV_" <> suffix))
      ]
    Tuple innerLocked finalNid = if info.stateIsInt then
      let intLoop = buildLoop TypeInt64 ("effLoop_curI_" <> suffix) valLoop.nextId
      in Tuple
        [ GoIfElse (rawGo (refStVar <> ".Val.Type == gopurs_runtime.TypeInt"))
            [ GoAssign ("effLoop_curI_" <> suffix) (rawGo (refStVar <> ".Val.IntVal"))
            , intLoop.loopStmt
            , GoMutate (refStVar <> ".Val") (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar ("effLoop_curI_" <> suffix) ])
            ]
            valBranch
        ] intLoop.nextId
      else Tuple valBranch valLoop.nextId
    loopBlock = GoIfElse nonEmptyCond
      ([ GoAssign refStVar (GoCall (GoSelector (GoVar "gopurs_runtime") "AsEffectRef") [ boxGoExpr codegenStateRef modNameStr resRef.expr resRef.exprType ])
       , GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Lock") []
       ] <> innerLocked <>
       [ GoCall (GoSelector (GoSelector (GoVar refStVar) "Mu") "Unlock") [] ])
      []
  in { preStmts: resRef.stmts, loopBlock, nextId: finalNid }
extractPureReadEffect
  :: Map.Map String { name :: String, goType :: GoType }
  -> Array Level
  -> TcoExpr
  -> Maybe { refArg :: TcoExpr, readKey :: String, readLvl :: Level, pureExpr :: TcoExpr }
extractPureReadEffect bound paramLvls expr = case unwrapTcoExpr expr of
  EffectDefer inner -> extractPureReadEffect bound paramLvls inner
  Let _ tmpLvl tmpVal body -> do
    refArg <- matchRefRead tmpVal
    guard (case unwrapTcoExpr refArg of
      Local _ rLvl -> not (Array.elem rLvl paramLvls)
      _ -> false)
    case unwrapTcoExpr body of
      EffectBind rIdent rLvl action cont -> do
        guard (case unwrapTcoExpr action of
          Local _ l -> l == tmpLvl
          _ -> false)
        pureExpr <- case unwrapTcoExpr cont of
          EffectPure e -> Just e
          _ -> Nothing
        guard (not (usesLevel tmpLvl pureExpr))
        guard (isPureTotalValue bound (Array.snoc paramLvls rLvl) pureExpr)
        pure { refArg, readKey: localId rIdent rLvl, readLvl: rLvl, pureExpr }
      _ -> Nothing
  EffectBind rIdent rLvl action cont -> do
    refArg <- matchRefRead action
    guard (case unwrapTcoExpr refArg of
      Local _ rLvl' -> not (Array.elem rLvl' paramLvls)
      _ -> false)
    pureExpr <- case unwrapTcoExpr cont of
      EffectPure e -> Just e
      _ -> Nothing
    guard (isPureTotalValue bound (Array.snoc paramLvls rLvl) pureExpr)
    pure { refArg, readKey: localId rIdent rLvl, readLvl: rLvl, pureExpr }
  _ -> Nothing
  where
  matchRefRead e =
    let Tuple f sp = collectGoSpine e
    in case getGoSpineArgs sp of
      [ ref ] | named "Effect.Ref" "read" f -> Just ref
      _ -> Nothing
