module Gopurs.Opt.Effects.DirectEffects
  ( execKey
  , effectInnerType
  , resolveEffectResultType
  , isSTType
  , isDirectSTHelperBody
  , isDirectEffectHelperBody
  , directEffectReturnType
  , isConcreteDirectType
  , isNoFuncDirectType
  , isBareEffectDefer
  , isBareDirectEffect
  , isSmallLeafEffectBody
  , hoistDirectEffects
  , lookupDirectEffect
  , isDirectCall
  , emitDirectCall
  , emitDeferredDirectCall
  , prepareDeferredDirectCall
  , emitTailEffectCall
  , usedOnlyInImmediateEffectPositions
  , usedOnlyAsEffectAction
  , usesLocal
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any, foldMap, sum)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Newtype (unwrap)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), snd)
import Gopurs.Cache.LookupTable as LookupTable
import Gopurs.Codegen.CallAnalysis (CallTarget, collectGoSpine, curriedTarget, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Codegen.ExprAnalysis (extractExprFuncType, functionResultAfter, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (DirectEffectInfo, ExprContext, ExprResult, LoopTarget, StmtTree(..), TranslateExpr, childContext)
import Gopurs.Opt.Effects.ImmediateEffectCombinators as Combinators
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo, sanitizeName)
import Gopurs.Ast.GoConversions (coerceGoExpr, workerResultType)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.GoTypes (goTypeOf)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..)) as CoreFn
import PureScript.Backend.Optimizer.CoreFn (ExprType(ADT), Ident(..), Literal(LitRecord), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(Abs, App, Branch, CtorSaturated, EffectBind, EffectDefer, EffectPure, Let, LetRec, Lit, Local, UncurriedAbs, UncurriedEffectAbs, Var), Level, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

-- '$' cannot occur in a PureScript value identifier. Keep cross-module
-- direct-effect worker signatures in globalFunctions without colliding with
-- ordinary callable bindings.
execKey :: String -> String
execKey name = "$gopursDirectExec$" <> name

-- Unwrap one synchronous effect layer (`Effect a` or `ST r a`).
effectInnerType :: CoreFn.ExprType -> Maybe CoreFn.ExprType
effectInnerType = case _ of
  CoreFn.ForAll _ inner -> effectInnerType inner
  ADT "Effect.Effect" _ [ inner ] -> Just inner
  CoreFn.TypeApp (ADT "Effect.Effect" _ []) [ inner ] -> Just inner
  ADT "Control.Monad.ST.Internal.ST" _ [ _, inner ] -> Just inner
  CoreFn.TypeApp (ADT "Control.Monad.ST.Internal.ST" _ [ _ ]) [ inner ] -> Just inner
  CoreFn.TypeApp (ADT "Control.Monad.ST.Internal.ST" _ []) [ _, inner ] -> Just inner
  _ -> Nothing

-- Resolve the inner result type `a` of an executed `Effect a` / `ST r a`
-- expression, falling back to `metadata.globalTypes` when PBO stripped the
-- `Typed` wrapper on an `App` node.
resolveEffectResultType :: ExprContext -> TcoExpr -> Maybe CoreFn.ExprType
resolveEffectResultType context expr = case effectInnerType (getExprType expr) of
  Just inner -> Just inner
  Nothing ->
    if not (onlyCurriedSpine expr) then Nothing
    else
      let
        Tuple fn spine = collectGoSpine expr
        args = getGoSpineArgs spine
      in case qualifiedTarget fn of
        Just { mbMod: Just owner, name } -> do
          fnTy <- LookupTable.lookup (unwrap owner <> "." <> name) context.metadata.globalTypes
          sig <- extractExprFuncType fnTy
          effectInnerType (functionResultAfter (Array.length args) sig)
        _ -> Nothing

isSTType :: CoreFn.ExprType -> Boolean
isSTType = case _ of
  CoreFn.ForAll _ inner -> isSTType inner
  ADT "Control.Monad.ST.Internal.ST" _ [ _, _ ] -> true
  CoreFn.TypeApp (ADT "Control.Monad.ST.Internal.ST" _ [ _ ]) [ _ ] -> true
  CoreFn.TypeApp (ADT "Control.Monad.ST.Internal.ST" _ []) [ _, _ ] -> true
  _ -> false

-- Non-recursive top-level Effect/ST helpers expose an explicit monadic,
-- primitive, or combinator effect body rather than delegating to a bare
-- thunk combinator like `tailRecM` or `EffectPure`.
isDirectSTHelperBody :: TcoExpr -> Boolean
isDirectSTHelperBody = isDirectEffectHelperBody ""

isDirectEffectHelperBody :: String -> TcoExpr -> Boolean
isDirectEffectHelperBody modNameStr = go
  where
  go expr = case unwrapTcoExpr expr of
    EffectBind _ _ _ _ -> true
    Syn.UncurriedEffectApp _ _ -> true
    Syn.PrimEffect _ -> true
    Branch _ _ -> true
    Let _ _ _ body -> go body
    LetRec _ _ body -> go body
    EffectDefer inner -> case unwrapTcoExpr inner of
      EffectPure _ -> false
      _ -> go inner
    _ -> Combinators.isCombinator modNameStr expr

-- Direct-style execution is admitted only for non-nested Effect/ST actions so
-- stripping a single EffectDefer can never accidentally execute an inner action
-- returned as a value (e.g. `Effect (Effect a)`).
directEffectReturnType :: CodegenMetadata -> String -> CoreFn.ExprType -> Maybe GoType
directEffectReturnType metadata modNameStr retExprType = do
  inner <- effectInnerType retExprType
  guard (not (isJust (effectInnerType inner)))
  let
    toGoType = goTypeOf metadata modNameStr
    goRet = workerResultType toGoType inner
    safeRet = case goRet of
      TypeInt64 -> TypeInt64
      TypeFloat64 -> TypeFloat64
      TypeFloat32 -> TypeFloat32
      TypeBool -> TypeBool
      TypeString -> TypeString
      TypeUint32 -> TypeUint32
      TypeBytes -> TypeBytes
      TypeNativeArray elem | isConcreteDirectType elem -> goRet
      TypeStructValue _ slots | all isNoFuncDirectType slots -> goRet
      TypeRecord fields | all (isNoFuncDirectType <<< snd) fields -> goRet
      _ -> TypeValue
  pure safeRet

isConcreteDirectType :: GoType -> Boolean
isConcreteDirectType = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeFloat32 -> true
  TypeBool -> true
  TypeString -> true
  TypeUint32 -> true
  TypeBytes -> true
  TypeValue -> true
  TypeNativeArray inner -> isConcreteDirectType inner
  TypeStructValue _ slots -> all isConcreteDirectType slots
  TypeRecord fields -> all (isConcreteDirectType <<< snd) fields
  TypeStructPointer { typeArgs } -> all isConcreteDirectType typeArgs
  TypeFunc args ret -> all isConcreteDirectType args && isConcreteDirectType ret
  _ -> false

isNoFuncDirectType :: GoType -> Boolean
isNoFuncDirectType = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeFloat32 -> true
  TypeBool -> true
  TypeString -> true
  TypeUint32 -> true
  TypeBytes -> true
  TypeValue -> true
  TypeNativeArray inner -> isNoFuncDirectType inner
  TypeStructValue _ slots -> all isNoFuncDirectType slots
  TypeRecord fields -> all (isNoFuncDirectType <<< snd) fields
  _ -> false

isBareEffectDefer :: TcoExpr -> Boolean
isBareEffectDefer expr = case unwrapTcoExpr expr of
  EffectDefer _ -> true
  _ -> false

-- A top-level deferred effect action (`EffectDefer` or any `isEffectNode`,
-- which CodeGen already defers in full via `EffectExprs.wrap`) executes no
-- eager pure pre-work when the binding is forced, so calling a nullary `Exec_`
-- worker directly is 100% equivalent to forcing the cached thunk.
isBareDirectEffect :: TcoExpr -> Boolean
isBareDirectEffect expr = isBareEffectDefer expr || isEffectNode expr

-- Small, non-recursive leaf effect bodies (such as `peekOr`, `peekNum`, `swapAt`,
-- `getBit`, `setBit`) inline cleanly at direct-effect call sites so Go can
-- keep inner-loop STArray slice loads in registers without call overhead.
isSmallLeafEffectBody :: TcoExpr -> Boolean
isSmallLeafEffectBody root =
  let
    inner = case unwrapTcoExpr root of
      EffectDefer e -> e
      _ -> root
    go (TcoExpr _ syn) = case syn of
      LetRec _ _ _ -> Nothing
      Abs _ _ -> Nothing
      UncurriedAbs _ _ -> Nothing
      UncurriedEffectAbs _ _ -> Nothing
      _ ->
        let
          childSizes = map go syn
        in
          if any (\m -> case m of
            Nothing -> true
            Just _ -> false) childSizes
          then Nothing
          else Just (1 + sum (map (fromMaybe 0) childSizes))
  in case go inner of
    Just n -> n <= 100
    Nothing -> false

-- Retain only top-level zero-capture symbol direct-effect entries when hoisting
-- a local function to package scope so it never references a non-remapped capture.
hoistDirectEffects :: Map String DirectEffectInfo -> Map String DirectEffectInfo
hoistDirectEffects = Map.filter (\info -> case info.reference of
  LocalReference _ -> false
  _ -> Array.null info.captures)

lookupDirectEffect :: ExprContext -> Maybe CallTarget -> Int -> Maybe DirectEffectInfo
lookupDirectEffect { modNameStr, directEffects, metadata } target count = do
  { mbMod, name } <- target
  let isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr || mbMod == Nothing
  if isLocal then do
    info <- case Map.lookup name directEffects of
      Just found -> Just found
      Nothing -> Map.lookup (sanitizeName name) directEffects
    guard (count == info.arity && info.arity >= 1)
    pure info
  else do
    owner <- mbMod
    fnInfo <- Map.lookup (unwrap owner <> "." <> execKey name) metadata.globalFunctions
    guard (count == fnInfo.arity && fnInfo.arity >= 1)
    pure
      { reference: fnInfo.reference
      , fArgs: fnInfo.fArgs
      , fRet: fnInfo.fRet
      , arity: fnInfo.arity
      , inlineBody: Nothing
      , captures: []
      , captureKeys: []
      }

isDirectCall :: ExprContext -> TcoExpr -> Boolean
isDirectCall context expr = case unwrapTcoExpr expr of
  App _ _ ->
    let
      Tuple fn spine = collectGoSpine expr
      args = getGoSpineArgs spine
    in
      onlyCurriedSpine expr && isJust (lookupDirectEffect context (curriedTarget context.bound fn) (Array.length args))
  _ -> false

onlyCurriedSpine :: TcoExpr -> Boolean
onlyCurriedSpine expr = case unwrapTcoExpr expr of
  App fn _ -> onlyCurriedSpine fn
  Syn.TypeApp fn _ -> onlyCurriedSpine fn
  Local _ _ -> true
  Var _ -> true
  _ -> false

-- Emit a direct call to an `Exec_` worker when already in an immediate effect
-- execution context, avoiding thunk closure construction and runtime Apply.
-- Small non-recursive leaf workers inline directly at the call site.
emitDirectCall :: TranslateExpr -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitDirectCall translate executeEffect context nextId expr = do
  guard context.options.inEffectBlock
  guard (onlyCurriedSpine expr)
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
    target = curriedTarget context.bound fn
  info <- lookupDirectEffect context target (Array.length args)
  let
    calleeName = case target of
      Just t -> Just t.name
      Nothing -> Nothing
    translated = Array.foldl
      (\acc (Tuple index arg) ->
        let
          argExpectedGo = case Array.index info.fArgs index of
            Just t@(TypeFunc _ _) -> Just t
            Just TypeValue | isConstructedComposite arg -> Just TypeValue
            Just t@(TypeStructPointer _) | isConstructedComposite arg -> Just t
            _ -> Nothing
          argCtx = (childContext context Nothing) { mbExpectedGoType = argExpectedGo }
          result = translate argCtx acc.nextId arg
        in
          { stmts: acc.stmts <> result.stmts
          , exprs: Array.snoc acc.exprs result.expr
          , exprTypes: Array.snoc acc.exprTypes result.exprType
          , nextId: result.nextId
          })
      { stmts: StmtEmpty, exprs: [], exprTypes: [], nextId }
      (Array.mapWithIndex Tuple args)
    callArgs = CallArguments.coercePrefixBorrow context info.arity info.fArgs translated
  case info.inlineBody of
    Just inl | Array.length inl.params == Array.length callArgs ->
      let
        bindFold = Array.foldl
          (\acc (Tuple idx origKey) ->
            let
              goTy = fromMaybe TypeValue (Array.index info.fArgs idx)
              argExpr = fromMaybe (rawGo "nil") (Array.index callArgs idx)
              goName = "__inlEff_" <> origKey <> "_" <> show acc.nextId
              typedArg = case goTy, argExpr of
                TypeInt64, GoInt _ -> GoCall (GoVar "int64") [ argExpr ]
                _, _ -> argExpr
              exprTy = fromMaybe CoreFn.Any (Array.index inl.paramTypes idx)
              newLocalTys = case exprTy of
                CoreFn.Any -> acc.localExprTypes
                ty -> Map.insert origKey ty acc.localExprTypes
            in
              { stmts: acc.stmts <> StmtLeaf (GoAssign goName typedArg)
              , bound: Map.insert origKey { name: goName, goType: goTy } acc.bound
              , localExprTypes: newLocalTys
              , nextId: acc.nextId + 1
              })
          { stmts: translated.stmts, bound: Map.empty, localExprTypes: Map.empty, nextId: translated.nextId }
          (Array.mapWithIndex Tuple inl.params)
        nextDirectEffects = case calleeName of
          Just nm -> Map.update (\d -> Just (d { inlineBody = Nothing })) nm context.directEffects
          Nothing -> context.directEffects
        inlCtx = context
          { depth = context.depth + 1
          , bound = bindFold.bound
          , localExprTypes = bindFold.localExprTypes
          , directEffects = nextDirectEffects
          , tcoIdent = Nothing
          , loopCtx = []
          , options = { isTail: false, inEffectBlock: true }
          , mbExpectedExprType = Nothing
          , mbExpectedGoType = Just info.fRet
          }
        inlRes = executeEffect inlCtx bindFold.nextId inl.body
        retExpr = coerceGoExpr context.codegenStateRef context.modNameStr inlRes.expr inlRes.exprType info.fRet
      in pure { stmts: bindFold.stmts <> inlRes.stmts, expr: retExpr, exprType: info.fRet, nextId: inlRes.nextId }
    _ ->
      let call = GoCall (GoRef info.reference) (info.captures <> callArgs)
      in pure { stmts: translated.stmts, expr: call, exprType: info.fRet, nextId: translated.nextId }

-- Prepare a pure effect-action construction `f a1 .. ak` whose body is a bare
-- `EffectDefer` (so constructing the thunk performs zero work before execution):
-- evaluate all arguments eagerly at the `Let` site in exact left-to-right order
-- and return an arity-0 `DirectEffectInfo` that executes `Exec_f(argVars...)`
-- (or inlines its body) when bound in an immediate effect position.
prepareDeferredDirectCall
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> TcoExpr
  -> Maybe { stmts :: StmtTree, directInfo :: DirectEffectInfo, innerExprType :: Maybe CoreFn.ExprType, nextId :: Int }
prepareDeferredDirectCall translate context nextId expr = do
  guard (onlyCurriedSpine expr)
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  info <- lookupDirectEffect context (curriedTarget context.bound fn) (Array.length args)
  inl <- info.inlineBody
  guard (isBareEffectDefer inl.body || isEffectNode inl.body)
  let
    translated = Array.foldl
      (\acc (Tuple index arg) ->
        let
          argExpectedGo = case Array.index info.fArgs index of
            Just t@(TypeFunc _ _) -> Just t
            Just TypeValue | isConstructedComposite arg -> Just TypeValue
            Just t@(TypeStructPointer _) | isConstructedComposite arg -> Just t
            _ -> Nothing
          argCtx = (childContext context Nothing) { mbExpectedGoType = argExpectedGo }
          result = translate argCtx acc.nextId arg
        in
          { stmts: acc.stmts <> result.stmts
          , exprs: Array.snoc acc.exprs result.expr
          , exprTypes: Array.snoc acc.exprTypes result.exprType
          , nextId: result.nextId
          })
      { stmts: StmtEmpty, exprs: [], exprTypes: [], nextId }
      (Array.mapWithIndex Tuple args)
    callArgs = CallArguments.coercePrefixBorrow context info.arity info.fArgs translated
    boundArgs = Array.foldl
      (\acc (Tuple idx argExpr) ->
        let
          goTy = fromMaybe TypeValue (Array.index info.fArgs idx)
          argVar = "__defEff_arg_" <> show acc.nextId
          typedArg = case goTy, argExpr of
            TypeInt64, GoInt _ -> GoCall (GoVar "int64") [ argExpr ]
            _, _ -> argExpr
        in
          { stmts: acc.stmts <> StmtLeaf (GoAssign argVar typedArg)
          , vars: Array.snoc acc.vars (GoVar argVar)
          , nextId: acc.nextId + 1
          })
      { stmts: translated.stmts, vars: [], nextId: translated.nextId }
      (Array.mapWithIndex Tuple callArgs)
    deferredInfo =
      { reference: info.reference
      , fArgs: info.fArgs
      , fRet: info.fRet
      , arity: 0
      , inlineBody: Just inl
      , captures: info.captures <> boundArgs.vars
      , captureKeys: []
      }
  pure
    { stmts: boundArgs.stmts
    , directInfo: deferredInfo
    , innerExprType: effectInnerType (getExprType expr)
    , nextId: boundArgs.nextId
    }

emitDeferredDirectCall :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitDeferredDirectCall executeEffect context nextId expr = do
  guard context.options.inEffectBlock
  let
    Tuple headExpr spine = collectGoSpine expr
  guard (Array.null (getGoSpineArgs spine))
  { mbMod, name } <- curriedTarget context.bound headExpr
  let
    isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just context.modNameStr || mbMod == Nothing
  info <-
    if isLocal then
      case Map.lookup name context.directEffects of
        Just found -> Just found
        Nothing -> Map.lookup (sanitizeName name) context.directEffects
    else do
      owner <- mbMod
      fnInfo <- Map.lookup (unwrap owner <> "." <> execKey name) context.metadata.globalFunctions
      pure
        { reference: fnInfo.reference
        , fArgs: fnInfo.fArgs
        , fRet: fnInfo.fRet
        , arity: fnInfo.arity
        , inlineBody: Nothing
        , captures: []
        , captureKeys: []
        }
  guard (info.arity == 0)
  case info.inlineBody of
    Just inl | Array.length inl.params == Array.length info.captures ->
      let
        bindFold = Array.foldl
          (\acc (Tuple idx origKey) ->
            let
              goTy = fromMaybe TypeValue (Array.index info.fArgs idx)
              argExpr = fromMaybe (rawGo "nil") (Array.index info.captures idx)
              goName = "__inlEff_" <> origKey <> "_" <> show acc.nextId
              exprTy = fromMaybe CoreFn.Any (Array.index inl.paramTypes idx)
              newLocalTys = case exprTy of
                CoreFn.Any -> acc.localExprTypes
                ty -> Map.insert origKey ty acc.localExprTypes
            in
              { stmts: acc.stmts <> StmtLeaf (GoAssign goName argExpr)
              , bound: Map.insert origKey { name: goName, goType: goTy } acc.bound
              , localExprTypes: newLocalTys
              , nextId: acc.nextId + 1
              })
          { stmts: StmtEmpty, bound: Map.empty, localExprTypes: Map.empty, nextId }
          (Array.mapWithIndex Tuple inl.params)
        inlCtx = context
          { depth = context.depth + 1
          , bound = bindFold.bound
          , localExprTypes = bindFold.localExprTypes
          , directEffects = Map.update (\d -> Just (d { inlineBody = Nothing })) name context.directEffects
          , tcoIdent = Nothing
          , loopCtx = []
          , options = { isTail: false, inEffectBlock: true }
          , mbExpectedExprType = Nothing
          , mbExpectedGoType = Just info.fRet
          }
        inlRes = executeEffect inlCtx bindFold.nextId inl.body
        retExpr = coerceGoExpr context.codegenStateRef context.modNameStr inlRes.expr inlRes.exprType info.fRet
      in pure { stmts: bindFold.stmts <> inlRes.stmts, expr: retExpr, exprType: info.fRet, nextId: inlRes.nextId }
    _ ->
      pure { stmts: StmtEmpty, expr: GoCall (GoRef info.reference) info.captures, exprType: info.fRet, nextId }

-- Emit a self-tail jump inside a direct-style effect loop worker when the tail
-- action is a saturated self-call.
emitTailEffectCall :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitTailEffectCall translate context@{ codegenStateRef, modNameStr } nextId expr = do
  guard (context.options.inEffectBlock && context.options.isTail)
  guard (onlyCurriedSpine expr)
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  target <- findTailTarget context fn
  guard (Array.length args == Array.length target.loopParams)
  let
    translated = Array.foldl
      (\acc (Tuple index arg) ->
        let
          argExpectedGo = case Array.index target.goTypes index of
            Just t@(TypeFunc _ _) -> Just t
            Just TypeValue | isConstructedComposite arg -> Just TypeValue
            Just t@(TypeStructPointer _) | isConstructedComposite arg -> Just t
            _ -> Nothing
          result = translate ((childContext context Nothing) { mbExpectedGoType = argExpectedGo }) acc.nextId arg
        in
          { stmts: acc.stmts <> result.stmts
          , exprs: Array.snoc acc.exprs result.expr
          , exprTypes: Array.snoc acc.exprTypes result.exprType
          , nextId: result.nextId
          })
      { stmts: StmtEmpty, exprs: [], exprTypes: [], nextId }
      (Array.mapWithIndex Tuple args)
    assigns = Array.mapWithIndex
      (\index param -> GoMutate param (coerceGoExpr codegenStateRef modNameStr
        (fromMaybe (rawGo "nil") (Array.index translated.exprs index))
        (fromMaybe TypeValue (Array.index translated.exprTypes index))
        (fromMaybe TypeValue (Array.index target.goTypes index))))
      target.loopParams
    extraAssigns = map (\(Tuple name val) -> GoMutate name val) target.extraMutates
    expectedGoType = fromMaybe TypeValue context.mbExpectedGoType
  pure
    { stmts: translated.stmts <> foldMap StmtLeaf extraAssigns <> foldMap StmtLeaf assigns <> StmtLeaf (GoContinue target.loopLabel)
    , expr: rawGo ("func() " <> goTypeToStr expectedGoType <> " { panic(\"unreachable\") }()")
    , exprType: expectedGoType
    , nextId: translated.nextId
    }

findTailTarget :: ExprContext -> TcoExpr -> Maybe LoopTarget
findTailTarget { bound, loopCtx, modNameStr } fn = case unwrapTcoExpr fn of
  Local mbIdent lvl ->
    let binding = fromMaybe { name: localId mbIdent lvl, goType: TypeValue } (Map.lookup (localId mbIdent lvl) bound)
    in Array.find (\target -> target.ident == binding.name) loopCtx
  Var (Qualified mbMod (Ident name)) | sameModule mbMod ->
    Array.find (\target -> target.ident == sanitizeName name) loopCtx
  _ -> Nothing
  where
  sameModule = case _ of
    Nothing -> true
    Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m == modNameStr

isConstructedComposite :: TcoExpr -> Boolean
isConstructedComposite arg = case unwrapTcoExpr arg of
  CtorSaturated _ _ _ _ _ -> true
  Lit (LitRecord _) -> true
  _ -> false

usesLocal :: Maybe Ident -> Level -> TcoExpr -> Boolean
usesLocal ident level (TcoExpr _ syntax) = case syntax of
  Local otherIdent otherLevel -> ident == otherIdent && level == otherLevel
  _ -> Syn.anySyntaxChild (usesLocal ident level) syntax

-- True iff every reference to `(mbIdent, lvl)` in `expr` occurs directly as
-- an executed effect action (never returned or passed as a thunk value).
usedOnlyAsEffectAction :: Maybe Ident -> Level -> TcoExpr -> Boolean
usedOnlyAsEffectAction mbIdent lvl = go true
  where
  go inImm expr = case unwrapTcoExpr expr of
    Local i l | i == mbIdent && l == lvl -> inImm
    EffectDefer inner -> go true inner
    EffectBind _ _ action cont -> go true action && go true cont
    Branch cases fb ->
      all (\(Pair c b) -> not (usesLocal mbIdent lvl c) && go inImm b) cases && go inImm fb
    Let _ _ rhs cont ->
      not (usesLocal mbIdent lvl rhs) && go (if isLambda rhs then false else inImm) cont
    App _ _ | inImm ->
      let
        Tuple fn spine = collectGoSpine expr
        args = getGoSpineArgs spine
      in case qualifiedTarget fn, args of
        Just { mbMod: Just (ModuleName "Data.Functor"), name: "void" }, [ dict, act ]
          | isKnownEffectDict dict -> go true act
        Just { mbMod: Just (ModuleName "Control.Applicative"), name }, [ dict, cond, act ]
          | (name == "when" || name == "unless") && isKnownEffectDict dict ->
              not (usesLocal mbIdent lvl cond) && go true act
        Just { mbMod: Just (ModuleName "Data.Functor"), name: "map" }, [ dict, f, act ]
          | isKnownEffectDict dict -> not (usesLocal mbIdent lvl f) && go true act
        _, _ -> not (usesLocal mbIdent lvl expr)
    _ -> not (usesLocal mbIdent lvl expr)
  isKnownEffectDict dict = case qualifiedTarget dict of
    Just { mbMod: Just (ModuleName "Effect"), name } ->
      name == "functorEffect" || name == "applicativeEffect"
    Just { mbMod: Just (ModuleName "Control.Monad.ST.Internal"), name } ->
      name == "functorST" || name == "applicativeST"
    _ -> false
  isLambda e = case unwrapTcoExpr e of
    Abs _ _ -> true
    UncurriedAbs _ _ -> true
    UncurriedEffectAbs _ _ -> true
    _ -> false

-- True iff every reference to `target` in `expr` is a saturated curried call in
-- a guaranteed immediate effect execution position (so no thunk wrapper is ever
-- needed for `target`). Fail-closed: any unknown or escaping use returns false.
usedOnlyInImmediateEffectPositions :: Boolean -> String -> Int -> TcoExpr -> Boolean
usedOnlyInImmediateEffectPositions initialImm target arity = usedOnlyInImmediateEffectPositionsDepth 0 initialImm target arity

usedOnlyInImmediateEffectPositionsDepth :: Int -> Boolean -> String -> Int -> TcoExpr -> Boolean
usedOnlyInImmediateEffectPositionsDepth depth initialImm target arity = go initialImm
  where
  extractAbs e = case unwrapTcoExpr e of
    Abs params inner ->
      let rest = extractAbs inner
      in { arity: NEA.length params + rest.arity, body: rest.body }
    _ -> { arity: 0, body: e }

  extractNestedEffectBind recLvl (Tuple ident v) =
    let abs = extractAbs v
    in if abs.arity < 1 then Nothing
       else case extractExprFuncType (getExprType v) of
         Just sig | abs.arity == Array.length sig.fArgs ->
           case effectInnerType sig.fRet of
             Just inner | not (isJust (effectInnerType inner)) ->
               Just { key: localId (Just ident) recLvl, arity: abs.arity, body: abs.body }
             _ -> Nothing
         _ -> Nothing

  go inImm expr = case unwrapTcoExpr expr of
    Local ident level -> localId ident level /= target
    EffectDefer inner -> go true inner
    EffectBind _ _ rhs cont -> go true rhs && go true cont
    EffectPure val -> go false val
    Branch cases fb ->
      all (\(Pair c b) -> go false c && go inImm b) cases && go inImm fb
    Let ident lvl rhs cont ->
      case unwrapTcoExpr cont of
        EffectBind _ _ action rest
          | inImm
          , isLocalRef ident lvl action
          , not (usesLocal ident lvl rest) ->
              go true rhs && go true rest
        _ ->
          let
            contImm = if isLambda rhs then false else inImm
          in
            go false rhs && go contImm cont
    LetRec recLvl binds cont ->
      let
        contImm = if inImm && not (isEffectNode cont) then false else inImm
        nestedExec =
          if depth >= 4 then Nothing
          else do
            bs <- traverse (extractNestedEffectBind recLvl) (NEA.toArray binds)
            guard (all (\b ->
              usedOnlyInImmediateEffectPositionsDepth (depth + 1) contImm b.key b.arity cont
                && all (\peer -> usedOnlyInImmediateEffectPositionsDepth (depth + 1) true b.key b.arity peer.body) bs) bs)
            pure bs
      in case nestedExec of
        Just bs -> all (\b -> go true b.body) bs && go inImm cont
        Nothing -> all (\(Tuple _ v) -> go false v) binds && go inImm cont
    App _ _ ->
      let
        Tuple fn spine = collectGoSpine expr
        args = getGoSpineArgs spine
      in
        if inImm && isTargetRef fn && onlyCurriedSpine expr && Array.length args == arity then
          all (go false) args
        else if isSTRun fn args then
          case args of
            [ act ] -> go true act
            _ -> false
        else if inImm && isImmediateCombinator fn args then
          checkCombinator fn args
        else if isTargetRef fn then
          false
        else
          go false fn && all (go false) args
    syn -> Syn.allSyntaxChild (go false) syn

  isLocalRef ident lvl e = case unwrapTcoExpr e of
    Local i l -> i == ident && l == lvl
    _ -> false

  isLambda e = case unwrapTcoExpr e of
    Abs _ _ -> true
    UncurriedAbs _ _ -> true
    UncurriedEffectAbs _ _ -> true
    _ -> false

  isTargetRef e = case unwrapTcoExpr e of
    Local ident lvl -> localId ident lvl == target
    _ -> false

  isSTRun fn args = case qualifiedTarget fn, args of
    Just t, [ _ ] -> t.mbMod == Just (ModuleName "Control.Monad.ST.Internal") && t.name == "run"
    _, _ -> false

  isImmediateCombinator fn args = case qualifiedTarget fn of
    Just { mbMod: Just (ModuleName m), name } ->
      (m == "Data.Functor" && name == "void" && Array.length args == 2)
        || (m == "Control.Applicative" && (name == "when" || name == "unless") && Array.length args == 3)
        || (m == "Data.Functor" && name == "map" && Array.length args == 3)
    _ -> false

  checkCombinator fn args = case qualifiedTarget fn, args of
    Just { name: "void" }, [ dict, act ] -> isKnownEffectDict dict && go true act
    Just { name }, [ dict, cond, act ] | name == "when" || name == "unless" ->
      isKnownEffectDict dict && go false cond && go true act
    Just { name: "map" }, [ dict, f, act ] ->
      isKnownEffectDict dict && go false f && go true act
    _, _ -> false

  isKnownEffectDict dict = case qualifiedTarget dict of
    Just { mbMod: Just (ModuleName "Effect"), name } ->
      name == "functorEffect" || name == "applicativeEffect"
    Just { mbMod: Just (ModuleName "Control.Monad.ST.Internal"), name } ->
      name == "functorST" || name == "applicativeST"
    _ -> false
