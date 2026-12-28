module Gopurs.Opt.Effects.ImmediateEffectBranches (emit, executeInnerEffect) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (any)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), snd)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident, Literal(..), ModuleName)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, curriedTarget, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments as Arguments
import Gopurs.Codegen.CodegenState (FunctionInfo)
import Gopurs.Codegen.ControlExprs as ControlExprs
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext)
import Gopurs.FfiBridge.ImmediateEffects as FfiWorkers
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo, sanitizeName)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (goTypeOf, isBytesExprType)
import Gopurs.Opt.Effects.ImmediateEffectCombinators as Combinators
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Level, Pair(..))

-- Called only where the enclosing effect block immediately executes the action.
-- It does not rewrite values saved for later execution. Known effect nodes,
-- direct-style `Exec_` calls, tail-recursive effect jumps, and combinators
-- execute without thunk allocation or runtime Apply.
emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emit translate context nextId expression = case unwrapTcoExpr expression of
  EffectDefer inner | not (DirectEffects.isBareEffectDefer inner) && (isEffectNode inner || benefits context inner) ->
    Just (executeInnerEffect translate context nextId inner)
  Branch branches otherwise -> do
    guard (benefits context expression)
    let
      targetGoType = resolveTargetGoType context expression
      joined = context { mbExpectedExprType = Nothing, mbExpectedGoType = Just targetGoType }
    pure (ControlExprs.branchWith translate (execute targetGoType translate) joined nextId branches otherwise)
  Let mbIdent lvl rhs body -> case unwrapTcoExpr body of
    EffectBind resIdent resLvl action cont
      | isLocalRef mbIdent lvl action
      , not (DirectEffects.usesLocal mbIdent lvl cont)
      , Just resRhs <- DirectEffects.emitDirectCall translate (executeInnerEffect translate)
          (context { depth = context.depth + 1, tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: true }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing })
          (nextId + 1)
          rhs ->
          let
            originalName = localId resIdent resLvl
            name = originalName <> "_" <> show nextId
            typedRhs = case resRhs.exprType, resRhs.expr of
              TypeInt64, GoInt _ -> GoCall (GoVar "int64") [ resRhs.expr ]
              _, _ -> resRhs.expr
            newBound = Map.insert originalName { name, goType: resRhs.exprType } context.bound
            newLocalExprTypes = case DirectEffects.resolveEffectResultType context rhs of
              Just innerTy -> Map.insert originalName innerTy context.localExprTypes
              Nothing -> context.localExprTypes
            contCtx = context
              { depth = context.depth + 1
              , bound = newBound
              , localExprTypes = newLocalExprTypes
              , tcoIdent = Nothing
              , options = { isTail: context.options.isTail, inEffectBlock: true }
              }
            resCont = executeInnerEffect translate contCtx resRhs.nextId cont
          in
            Just
              { stmts: resRhs.stmts <> StmtLeaf (GoAssign name typedRhs) <> resCont.stmts
              , expr: resCont.expr
              , exprType: resCont.exprType
              , nextId: resCont.nextId
              }
    _ | DirectEffects.usedOnlyAsEffectAction mbIdent lvl body
      , Just prepared <- DirectEffects.prepareDeferredDirectCall translate context (nextId + 1) rhs ->
      let
        originalName = localId mbIdent lvl
        defName = originalName <> "_def_" <> show nextId
        newBound = Map.insert originalName { name: defName, goType: TypeValue } context.bound
        newDirectEffects = Map.insert defName prepared.directInfo context.directEffects
        newLocalExprTypes = case getExprType rhs of
          Any -> context.localExprTypes
          ty -> Map.insert originalName ty context.localExprTypes
        bodyCtx = context
          { depth = context.depth + 1
          , bound = newBound
          , directEffects = newDirectEffects
          , localExprTypes = newLocalExprTypes
          , tcoIdent = Nothing
          }
        resBody = executeInnerEffect translate bodyCtx prepared.nextId body
      in Just
        { stmts: prepared.stmts <> resBody.stmts
        , expr: resBody.expr
        , exprType: resBody.exprType
        , nextId: resBody.nextId
        }
    _ | not (isLambda rhs) && not (isEffectNode body) && benefits context body ->
      let
        originalName = localId mbIdent lvl
        name = originalName <> "_" <> show nextId
        resRhs = translate (childContext context Nothing) (nextId + 1) rhs
        typedRhs = case resRhs.exprType, resRhs.expr of
          TypeInt64, GoInt _ -> GoCall (GoVar "int64") [ resRhs.expr ]
          _, _ -> resRhs.expr
        newBound = Map.insert originalName { name, goType: resRhs.exprType } context.bound
        newLocalExprTypes = case getExprType rhs of
          Any -> context.localExprTypes
          ty -> Map.insert originalName ty context.localExprTypes
        bodyCtx = context
          { depth = context.depth + 1
          , bound = newBound
          , localExprTypes = newLocalExprTypes
          , tcoIdent = Nothing
          }
      in
        let resBody = executeInnerEffect translate bodyCtx resRhs.nextId body
        in Just
          { stmts: resRhs.stmts <> StmtLeaf (GoAssign name typedRhs) <> resBody.stmts
          , expr: resBody.expr
          , exprType: resBody.exprType
          , nextId: resBody.nextId
          }
    _ -> Nothing
  _ -> case matchImmediateAppliedAbs expression of
    Just { params, args, body } ->
      let
        boundFold = Array.foldl
          (\acc (Tuple (Tuple pIdent pLvl) argExpr) ->
            let
              resArg = translate (childContext context Nothing) acc.nextId argExpr
              origKey = localId pIdent pLvl
              goName = origKey <> "_beta_" <> show resArg.nextId
              typedArg = case resArg.exprType, resArg.expr of
                TypeInt64, GoInt _ -> GoCall (GoVar "int64") [ resArg.expr ]
                _, _ -> resArg.expr
              newLocalTys = case getExprType argExpr of
                Any -> acc.localExprTypes
                ty -> Map.insert origKey ty acc.localExprTypes
            in
              { stmts: acc.stmts <> resArg.stmts <> StmtLeaf (GoAssign goName typedArg)
              , bound: Map.insert origKey { name: goName, goType: resArg.exprType } acc.bound
              , localExprTypes: newLocalTys
              , nextId: resArg.nextId + 1
              })
          { stmts: StmtEmpty, bound: context.bound, localExprTypes: context.localExprTypes, nextId }
          (Array.zip params args)
        bodyCtx = context
          { depth = context.depth + 1
          , bound = boundFold.bound
          , localExprTypes = boundFold.localExprTypes
          , tcoIdent = Nothing
          }
        resBody = executeInnerEffect translate bodyCtx boundFold.nextId body
      in Just
        { stmts: boundFold.stmts <> resBody.stmts
        , expr: resBody.expr
        , exprType: resBody.exprType
        , nextId: resBody.nextId
        }
    Nothing -> case DirectEffects.emitTailEffectCall translate context nextId expression of
      Just result -> Just result
      Nothing -> case DirectEffects.emitDirectCall translate (executeInnerEffect translate) context nextId expression of
        Just result -> Just result
        Nothing -> case DirectEffects.emitDeferredDirectCall (executeInnerEffect translate) context nextId expression of
          Just result -> Just result
          Nothing -> case emitDirectFfiEffect translate context nextId expression of
            Just result -> Just result
            Nothing -> Combinators.emitWith (emit translate) translate context nextId expression
  where
  isLocalRef ident lvl e = case unwrapTcoExpr e of
    Local i l -> i == ident && l == lvl
    _ -> false
  isLambda e = case unwrapTcoExpr e of
    Abs _ _ -> true
    UncurriedAbs _ _ -> true
    UncurriedEffectAbs _ _ -> true
    _ -> false

-- Execute an already-unwrapped effect expression inside an immediate effect
-- block (such as the body of an `Exec_` worker or the continuation of an
-- `EffectBind`), honoring `isTail` and `loopCtx`.
executeInnerEffect :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
executeInnerEffect translate context nextId expression = case unwrapTcoExpr expression of
  EffectDefer inner -> executeInnerEffect translate context nextId inner
  _ ->
    case emit translate context nextId expression of
      Just result -> result
      Nothing ->
        let
          known = isEffectNode expression
          effCtx =
            if known then context { options = { isTail: context.options.isTail, inEffectBlock: true } }
            else context { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }
          translated = translate effCtx nextId expression
        in
          if known then translated
          else
            let boxed = boxGoExpr context.codegenStateRef context.modNameStr translated.expr translated.exprType
            in translated { expr = executeIfOpaque expression boxed, exprType = TypeValue }

resolveTargetGoType :: ExprContext -> TcoExpr -> GoType
resolveTargetGoType context expression =
  let
    scalarGoOf = case _ of
      Int -> Just TypeInt64
      Number -> Just TypeFloat64
      Boolean -> Just TypeBool
      String -> Just TypeString
      ty | isBytesExprType ty -> Just TypeBytes
      ADT "Data.Maybe.Maybe" _ [ elem ] ->
        let
          toGoTy = goTypeOf context.metadata context.modNameStr
          slotTy = case toGoTy elem of
            TypeInt64 -> TypeInt64
            TypeFloat64 -> TypeFloat64
            TypeBool -> TypeBool
            TypeString -> TypeString
            TypeBytes -> TypeBytes
            gt@(TypeRecord fields) | Array.all (DirectEffects.isNoFuncDirectType <<< snd) fields -> gt
            _ -> TypeValue
        in Just (TypeStructValue "Data.Maybe.Maybe" [ slotTy, TypeBool ])
      _ -> Nothing
    inferFromLeaf e = case DirectEffects.resolveEffectResultType context e >>= scalarGoOf of
      Just gt -> Just gt
      Nothing -> case unwrapTcoExpr e of
        EffectDefer inner -> inferFromLeaf inner
        EffectPure val -> case getExprType val of
          ty | Just gt <- scalarGoOf ty -> Just gt
          _ -> case unwrapTcoExpr val of
            Lit (LitInt _) -> Just TypeInt64
            Lit (LitNumber _) -> Just TypeFloat64
            Lit (LitBoolean _) -> Just TypeBool
            Lit (LitString _) -> Just TypeString
            Local ident lvl -> case Map.lookup (localId ident lvl) context.bound of
              Just { goType } | goType /= TypeValue -> Just goType
              _ -> Nothing
            _ -> Nothing
        EffectBind _ _ _ rest -> inferFromLeaf rest
        Let _ _ _ rest -> inferFromLeaf rest
        Branch bs fb -> inferFromBranch bs fb
        App _ _ ->
          let
            Tuple fn spine = collectGoSpine e
            args = getGoSpineArgs spine
          in case DirectEffects.lookupDirectEffect context (curriedTarget context.bound fn) (Array.length args) of
            Just info | info.fRet /= TypeValue -> Just info.fRet
            _ -> Nothing
        _ -> Nothing
    inferFromBranch bs fb =
      let
        allArms = Array.snoc (map (\(Pair _ b) -> b) (NEA.toArray bs)) fb
        armTypes = Array.mapMaybe inferFromLeaf allArms
      in
        if Array.length armTypes == Array.length allArms then
          case Array.head armTypes of
            Just first | Array.all (_ == first) armTypes -> Just first
            _ -> Nothing
        else Nothing
  in
    case DirectEffects.effectInnerType (getExprType expression) >>= scalarGoOf of
      Just gt -> gt
      Nothing -> case context.mbExpectedExprType >>= DirectEffects.effectInnerType >>= scalarGoOf of
        Just gt -> gt
        Nothing -> case context.mbExpectedGoType of
          Just gt | gt /= TypeValue -> gt
          _ -> case unwrapTcoExpr expression of
            Branch bs fb -> case inferFromBranch bs fb of
              Just gt -> gt
              Nothing -> TypeValue
            _ -> TypeValue

benefits :: ExprContext -> TcoExpr -> Boolean
benefits context expression = case unwrapTcoExpr expression of
  EffectDefer inner -> not (DirectEffects.isBareEffectDefer inner) && (isEffectNode inner || benefits context inner)
  Branch branches otherwise -> any (\(Pair _ body) -> benefits context body) branches || benefits context otherwise
  Let _ _ rhs body -> case unwrapTcoExpr body of
    EffectBind _ _ _ _ -> DirectEffects.isDirectCall context rhs || benefits context body
    _ -> case unwrapTcoExpr rhs of
      Abs _ _ -> false
      UncurriedAbs _ _ -> false
      UncurriedEffectAbs _ _ -> false
      _ -> benefits context body
  _ ->
    isEffectNode expression
      || DirectEffects.isDirectCall context expression
      || isDeferredEffectRef context expression
      || isDirectFfiEffect context expression
      || isImmediateAppliedAbs expression
      || isTailEffectCall context expression
      || Combinators.isCombinator context.modNameStr expression
  where
  isDeferredEffectRef ctx expr = case curriedTarget ctx.bound expr of
    Just { mbMod, name } ->
      let
        isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just ctx.modNameStr || mbMod == Nothing
      in
        if isLocal then
          case Map.lookup name ctx.directEffects of
            Just info -> info.arity == 0
            Nothing -> case Map.lookup (sanitizeName name) ctx.directEffects of
              Just info -> info.arity == 0
              Nothing -> false
        else case mbMod of
          Just owner -> case Map.lookup (unwrap owner <> "." <> DirectEffects.execKey name) ctx.metadata.globalFunctions of
            Just fnInfo -> fnInfo.arity == 0
            Nothing -> false
          Nothing -> false
    Nothing -> false
  isDirectFfiEffect ctx expr = case lookupDirectFfiEffect ctx expr of
    Just _ -> true
    Nothing -> false
  isImmediateAppliedAbs expr = case matchImmediateAppliedAbs expr of
    Just _ -> true
    Nothing -> false
  isTailEffectCall ctx expr =
    ctx.options.isTail && ctx.options.inEffectBlock && case unwrapTcoExpr expr of
      App _ _ -> not (null ctx.loopCtx)
      _ -> false
  null xs = case xs of
    [] -> true
    _ -> false

matchImmediateAppliedAbs :: TcoExpr -> Maybe { params :: Array (Tuple (Maybe Ident) Level), args :: Array TcoExpr, body :: TcoExpr }
matchImmediateAppliedAbs expr = case unwrapTcoExpr expr of
  UncurriedApp fn args -> case unwrapTcoExpr fn of
    UncurriedAbs params body | Array.length params == Array.length args && Array.length args >= 1 ->
      Just { params, args, body }
    _ -> Nothing
  App _ _ ->
    let
      Tuple fn spine = collectGoSpine expr
      args = getGoSpineArgs spine
      collectAbs e = case unwrapTcoExpr e of
        Abs ps inner ->
          let rest = collectAbs inner
          in { params: NEA.toArray ps <> rest.params, body: rest.body }
        _ -> { params: [], body: e }
      abs = collectAbs fn
    in
      if Array.length abs.params == Array.length args && Array.length args >= 1 then
        Just { params: abs.params, args, body: abs.body }
      else Nothing
  _ -> Nothing

execute :: GoType -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
execute targetGoType translate context nextId expression =
  let
    immCtx = context { options = { isTail: context.options.isTail, inEffectBlock: true } }
  in case emit translate immCtx nextId expression of
  Just result ->
    if targetGoType /= TypeValue && result.exprType /= targetGoType then
      result { expr = coerceGoExpr context.codegenStateRef context.modNameStr result.expr result.exprType targetGoType, exprType = targetGoType }
    else result
  Nothing ->
    let
      known = isEffectNode expression
      -- Preserve tail loop context when already executing inside a hoisted
      -- effect loop; outside such loops context.options.isTail is false.
      translated = translate (context
        { options = { isTail: context.options.isTail, inEffectBlock: known }
        , mbExpectedExprType = Nothing
        , mbExpectedGoType = if known && targetGoType /= TypeValue then Just targetGoType else Nothing
        }) nextId expression
      boxed = boxGoExpr context.codegenStateRef context.modNameStr translated.expr translated.exprType
      valueResult = if known then boxed else GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
        [ boxed, rawGo "gopurs_runtime.Value{}" ]
    in
      if targetGoType /= TypeValue then
        if known then
          translated { expr = coerceGoExpr context.codegenStateRef context.modNameStr translated.expr translated.exprType targetGoType, exprType = targetGoType }
        else
          translated { expr = coerceGoExpr context.codegenStateRef context.modNameStr valueResult TypeValue targetGoType, exprType = targetGoType }
      else translated { expr = valueResult, exprType = TypeValue }

onlyCurriedFfiApps :: TcoExpr -> Boolean
onlyCurriedFfiApps expr = case unwrapTcoExpr expr of
  App target _ -> onlyCurriedFfiApps target
  Var _ -> true
  _ -> false

lookupFfiEffectInfo :: ExprContext -> (String -> String) -> { mbMod :: Maybe ModuleName, name :: String } -> Maybe FunctionInfo
lookupFfiEffectInfo context keyFn foreignTarget =
  let
    workerKey = keyFn foreignTarget.name
    localOwner owner = String.replaceAll (Pattern ".") (Replacement "_") (unwrap owner) == context.modNameStr
  in
    case foreignTarget.mbMod of
      Just owner | not (localOwner owner) -> Map.lookup (unwrap owner <> "." <> workerKey) context.metadata.globalFunctions
      _ -> Map.lookup workerKey context.metadata.ffiFunctions

lookupDirectFfiEffect :: ExprContext -> TcoExpr -> Maybe { info :: FunctionInfo, args :: Array TcoExpr, isFactory :: Boolean, retTy :: GoType }
lookupDirectFfiEffect context expression = do
  guard (onlyCurriedFfiApps expression)
  let Tuple target spine = collectGoSpine expression
  foreignTarget <- qualifiedTarget target
  let args = getGoSpineArgs spine
  case lookupFfiEffectInfo context FfiWorkers.factoryKey foreignTarget of
    Just info | Array.length args == info.arity -> case info.fRet of
      TypeFunc [] retTy -> Just { info, args, isFactory: true, retTy }
      _ -> Nothing
    _ -> do
      info <- lookupFfiEffectInfo context FfiWorkers.key foreignTarget
      guard (Array.length args == info.arity)
      pure { info, args, isFactory: false, retTy: info.fRet }

emitDirectFfiEffect :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitDirectFfiEffect translate context nextId expression = do
  guard context.options.inEffectBlock
  { info, args, isFactory, retTy } <- lookupDirectFfiEffect context expression
  let
    captured = Arguments.capture { prefix: "__ffi_effect_arg_", markUsed: false }
      (\index argId arg ->
        let
          argRes = translate (childContext context Nothing) argId arg
          expected = fromMaybe TypeValue (Array.index info.fArgs index)
          prepared =
            if argRes.exprType == expected then argRes.expr
            else case expected of
              TypeInterface name -> GoCall (GoVar name) [ boxGoExpr context.codegenStateRef context.modNameStr argRes.expr argRes.exprType ]
              TypeValue -> boxGoExpr context.codegenStateRef context.modNameStr argRes.expr argRes.exprType
              _ -> coerceGoExpr context.codegenStateRef context.modNameStr argRes.expr argRes.exprType expected
        in argRes { expr = prepared, exprType = expected })
      (nextId + 1) args
    rawCall =
      if isFactory then GoCall (GoCall (GoRef info.reference) captured.exprs) []
      else GoCall (GoRef info.reference) captured.exprs
    adapted = case retTy of
      TypeInterface _ -> { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Box") [ rawCall ], exprType: TypeValue }
      _ -> { expr: rawCall, exprType: retTy }
  pure { stmts: captured.stmts, expr: adapted.expr, exprType: adapted.exprType, nextId: captured.nextId }
