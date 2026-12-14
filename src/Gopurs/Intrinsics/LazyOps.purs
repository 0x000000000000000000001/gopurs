module Gopurs.Intrinsics.LazyOps
  ( emit
  , fuseLet
  ) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable as Foldable
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Codegen.CallArguments (applyBoxed)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts, isDeferredCellName)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoConversions (boxGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..), Level(..))
import PureScript.Backend.Optimizer.Syntax as Syn

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId _expression fn args =
  case emitDefer translate context nextId fn args of
    Just r -> Just r
    Nothing -> case emitForce translate context nextId fn args of
      Just r -> Just r
      Nothing -> case emitBind translate context nextId fn args of
        Just r -> Just r
        Nothing -> emitMap translate context nextId fn args

-- ---- Single-use Lazy thunk fusion inside a memoizing outer `defer` ----
-- If `let x = <pureLazyThunk> in body` only uses `x` syntactically once,
-- strictly as `Data.Lazy.force x` inside a `Data.Lazy.defer` (which itself
-- memoizes), then `x` cannot escape and its thunk executes at most once.
-- Fusing it eliminates intermediate LazyCell + closure allocations soundly.

fuseLet :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
fuseLet translate context nextId _mbIdent lvl binding body =
  if not (isPureLazyThunk binding) then Nothing
  else
    let
      bindingFrees = freeLevels Set.empty binding
      usage = countLazyUsage false Set.empty bindingFrees lvl body
    in
      if not usage.unsafe && usage.safeForces == 1 then
        Just (translate context nextId (substLazyLocal lvl binding body))
      else
        Nothing

freeLevels :: Set.Set Level -> TcoExpr -> Set.Set Level
freeLevels bound expr = case unwrapTcoExpr expr of
  Local _ l -> if Set.member l bound then Set.empty else Set.singleton l
  Let _ l rhs inner -> Set.union (freeLevels bound rhs) (freeLevels (Set.insert l bound) inner)
  LetRec l bs inner ->
    let b' = Set.insert l bound
    in Foldable.foldl (\acc (Tuple _ rhs) -> Set.union acc (freeLevels b' rhs)) (freeLevels b' inner) bs
  Abs params inner ->
    let b' = Foldable.foldl (\acc (Tuple _ l) -> Set.insert l acc) bound params
    in freeLevels b' inner
  UncurriedAbs params inner ->
    let b' = Foldable.foldl (\acc (Tuple _ l) -> Set.insert l acc) bound params
    in freeLevels b' inner
  UncurriedEffectAbs params inner ->
    let b' = Foldable.foldl (\acc (Tuple _ l) -> Set.insert l acc) bound params
    in freeLevels b' inner
  EffectBind _ l rhs inner -> Set.union (freeLevels bound rhs) (freeLevels (Set.insert l bound) inner)
  syntax -> Foldable.foldl (\acc child -> Set.union acc (freeLevels bound child)) Set.empty syntax

isPureLazyThunk :: TcoExpr -> Boolean
isPureLazyThunk expr = case unwrapTcoExpr expr of
  Let _ _ rhs inner -> isPureLazyThunk rhs && isPureLazyThunk inner
  _ -> case extractInlineDeferBody expr of
    Just _ -> true
    Nothing -> case extractInlineBind expr of
      Just { lArg, fParam: _, fBody: _ } -> isPureLazyThunk lArg
      Nothing -> case extractInlineMap expr of
        Just { lArg, fParam: _, fBody: _ } -> isPureLazyThunk lArg
        Nothing -> false

type LazyUsage = { safeForces :: Int, unsafe :: Boolean }

combineUsage :: LazyUsage -> LazyUsage -> LazyUsage
combineUsage a b = { safeForces: a.safeForces + b.safeForces, unsafe: a.unsafe || b.unsafe }

emptyUsage :: LazyUsage
emptyUsage = { safeForces: 0, unsafe: false }

unsafeUsage :: LazyUsage
unsafeUsage = { safeForces: 0, unsafe: true }

isLocalLvl :: Level -> TcoExpr -> Boolean
isLocalLvl target expr = case unwrapTcoExpr expr of
  Local _ l -> l == target
  _ -> false

countLazyUsage :: Boolean -> Set.Set Level -> Set.Set Level -> Level -> TcoExpr -> LazyUsage
countLazyUsage inDefer shadowed bindingFrees target expr = case unwrapTcoExpr expr of
  Local _ l ->
    if l == target then unsafeUsage else emptyUsage
  Let _ l rhs inner ->
    let
      rUsage = countLazyUsage inDefer shadowed bindingFrees target rhs
      iUsage =
        if l == target then emptyUsage
        else countLazyUsage inDefer (Set.insert l shadowed) bindingFrees target inner
    in combineUsage rUsage iUsage
  EffectBind _ l rhs inner ->
    let
      rUsage = countLazyUsage inDefer shadowed bindingFrees target rhs
      iUsage =
        if l == target then emptyUsage
        else countLazyUsage inDefer (Set.insert l shadowed) bindingFrees target inner
    in combineUsage rUsage iUsage
  App _ _ ->
    case collectGoSpine expr of
      Tuple fn spine ->
        let args = getGoSpineArgs spine
        in
          -- `Data.Lazy.force x ...` where `x` is our target local inside a defer
          if named "Data.Lazy" "force" fn then
            case Array.uncons args of
              Just { head, tail } | isLocalLvl target head ->
                let
                  capturedFree = not (Set.isEmpty (Set.intersection shadowed bindingFrees))
                  here = if inDefer && not capturedFree then { safeForces: 1, unsafe: false } else unsafeUsage
                  rest = Array.foldl (\acc a -> combineUsage acc (countLazyUsage inDefer shadowed bindingFrees target a)) emptyUsage tail
                in
                  combineUsage here rest
              _ ->
                Array.foldl (\acc a -> combineUsage acc (countLazyUsage inDefer shadowed bindingFrees target a)) (countLazyUsage inDefer shadowed bindingFrees target fn) args
          -- `Data.Lazy.defer (\_ -> inner)`: enters memoizing defer!
          else if named "Data.Lazy" "defer" fn then
            case args of
              [ thunk ] -> case unwrapTcoExpr thunk of
                Abs params inner
                  | NEA.length params == 1
                  , Tuple _ paramLvl <- NEA.head params
                  , not (mentionsLevel paramLvl inner) ->
                      if paramLvl == target then emptyUsage
                      else countLazyUsage true (Set.insert paramLvl shadowed) bindingFrees target inner
                _ -> countLazyUsage false shadowed bindingFrees target thunk
              _ -> Array.foldl (\acc a -> combineUsage acc (countLazyUsage inDefer shadowed bindingFrees target a)) emptyUsage args
          else
            Array.foldl (\acc a -> combineUsage acc (countLazyUsage inDefer shadowed bindingFrees target a)) (countLazyUsage inDefer shadowed bindingFrees target fn) args
  -- Entering a non-defer closure: any use inside could execute 0, 1, or N times!
  Abs params inner ->
    if Foldable.any (\(Tuple _ l) -> l == target) params then emptyUsage
    else if mentionsLevel target inner then unsafeUsage else emptyUsage
  UncurriedAbs params inner ->
    if Array.any (\(Tuple _ l) -> l == target) params then emptyUsage
    else if mentionsLevel target inner then unsafeUsage else emptyUsage
  UncurriedEffectAbs params inner ->
    if Array.any (\(Tuple _ l) -> l == target) params then emptyUsage
    else if mentionsLevel target inner then unsafeUsage else emptyUsage
  LetRec l _ _ ->
    if l == target then emptyUsage
    else if mentionsLevel target expr then unsafeUsage else emptyUsage
  syntax ->
    Foldable.foldl (\acc child -> combineUsage acc (countLazyUsage inDefer shadowed bindingFrees target child)) emptyUsage syntax

mentionsLevel :: Level -> TcoExpr -> Boolean
mentionsLevel target expr = case unwrapTcoExpr expr of
  Local _ l -> l == target
  Let _ l rhs inner -> mentionsLevel target rhs || (l /= target && mentionsLevel target inner)
  EffectBind _ l rhs inner -> mentionsLevel target rhs || (l /= target && mentionsLevel target inner)
  LetRec l bs inner -> l /= target && (Foldable.any (\(Tuple _ rhs) -> mentionsLevel target rhs) bs || mentionsLevel target inner)
  Abs params inner -> not (Foldable.any (\(Tuple _ l) -> l == target) params) && mentionsLevel target inner
  UncurriedAbs params inner -> not (Array.any (\(Tuple _ l) -> l == target) params) && mentionsLevel target inner
  UncurriedEffectAbs params inner -> not (Array.any (\(Tuple _ l) -> l == target) params) && mentionsLevel target inner
  syntax -> Syn.anySyntaxChild (mentionsLevel target) syntax

substLazyLocal :: Level -> TcoExpr -> TcoExpr -> TcoExpr
substLazyLocal target replacement expr@(TcoExpr ann syntax) = case syntax of
  Local _ l | l == target -> replacement
  Typed ty inner -> TcoExpr ann (Typed ty (substLazyLocal target replacement inner))
  Let mbIdent l rhs inner ->
    let rhs' = substLazyLocal target replacement rhs
        inner' = if l == target then inner else substLazyLocal target replacement inner
    in TcoExpr ann (Let mbIdent l rhs' inner')
  EffectBind mbIdent l rhs inner ->
    let rhs' = substLazyLocal target replacement rhs
        inner' = if l == target then inner else substLazyLocal target replacement inner
    in TcoExpr ann (EffectBind mbIdent l rhs' inner')
  LetRec l bs inner ->
    if l == target then expr
    else TcoExpr ann (LetRec l (map (\(Tuple n rhs) -> Tuple n (substLazyLocal target replacement rhs)) bs) (substLazyLocal target replacement inner))
  Abs params inner ->
    if Foldable.any (\(Tuple _ l) -> l == target) params then expr
    else TcoExpr ann (Abs params (substLazyLocal target replacement inner))
  UncurriedAbs params inner ->
    if Array.any (\(Tuple _ l) -> l == target) params then expr
    else TcoExpr ann (UncurriedAbs params (substLazyLocal target replacement inner))
  UncurriedEffectAbs params inner ->
    if Array.any (\(Tuple _ l) -> l == target) params then expr
    else TcoExpr ann (UncurriedEffectAbs params (substLazyLocal target replacement inner))
  _ -> TcoExpr ann (map (substLazyLocal target replacement) syntax)

-- ---- Helpers ----

named :: String -> String -> TcoExpr -> Boolean
named modName name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName) && target.name == name
  Nothing -> false

namedPrefix :: String -> String -> TcoExpr -> Boolean
namedPrefix modName base expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName modName)
    && (target.name == base || String.indexOf (Pattern (base <> "__")) target.name == Just 0)
  Nothing -> false

-- Extract body from `Data.Lazy.defer (\_ -> body)` (only when the Unit parameter is unused)
extractInlineDeferBody :: TcoExpr -> Maybe TcoExpr
extractInlineDeferBody = extractInlineDeferBodyForArgs []

extractInlineDeferBodyForArgs :: Array TcoExpr -> TcoExpr -> Maybe TcoExpr
extractInlineDeferBodyForArgs extraArgs expr = case unwrapTcoExpr expr of
  Let mbIdent lvl rhs inner | not (Foldable.any (mentionsLevel lvl) extraArgs) -> do
    innerBody <- extractInlineDeferBodyForArgs extraArgs inner
    pure (TcoExpr (case expr of TcoExpr a _ -> a) (Let mbIdent lvl rhs innerBody))
  _ -> case collectGoSpine expr of
    Tuple fn spine ->
      case getGoSpineArgs spine of
        [ thunk ] | named "Data.Lazy" "defer" fn ->
          case unwrapTcoExpr thunk of
            Abs params body
              | NEA.length params == 1
              , Tuple _ paramLvl <- NEA.head params
              , not (mentionsLevel paramLvl body) -> Just body
            _ -> Nothing
        _ -> Nothing

extractInlineBind :: TcoExpr -> Maybe { lArg :: TcoExpr, fParam :: Tuple (Maybe Ident) Level, fBody :: TcoExpr }
extractInlineBind expr = case collectGoSpine expr of
  Tuple fn spine ->
    let args = getGoSpineArgs spine
    in case unwrapTcoExpr fn, args of
      Accessor dict (GetProp "bind"), [ l, f ] | named "Data.Lazy" "bindLazy" dict ->
        case unwrapTcoExpr f of
          Abs params body | NEA.length params == 1 -> Just { lArg: l, fParam: NEA.head params, fBody: body }
          _ -> Nothing
      _, [ dict, l, f ] | namedPrefix "Control.Bind" "bind" fn && named "Data.Lazy" "bindLazy" dict ->
        case unwrapTcoExpr f of
          Abs params body | NEA.length params == 1 -> Just { lArg: l, fParam: NEA.head params, fBody: body }
          _ -> Nothing
      _, _ -> Nothing

extractInlineMap :: TcoExpr -> Maybe { lArg :: TcoExpr, fParam :: Tuple (Maybe Ident) Level, fBody :: TcoExpr }
extractInlineMap expr = case collectGoSpine expr of
  Tuple fn spine ->
    let args = getGoSpineArgs spine
    in case unwrapTcoExpr fn, args of
      Accessor dict (GetProp "map"), [ f, l ] | named "Data.Lazy" "functorLazy" dict ->
        case unwrapTcoExpr f of
          Abs params body | NEA.length params == 1 -> Just { lArg: l, fParam: NEA.head params, fBody: body }
          _ -> Nothing
      _, [ dict, f, l ] | namedPrefix "Data.Functor" "map" fn && named "Data.Lazy" "functorLazy" dict ->
        case unwrapTcoExpr f of
          Abs params body | NEA.length params == 1 -> Just { lArg: l, fParam: NEA.head params, fBody: body }
          _ -> Nothing
      _, _ -> Nothing

-- Trivial pure expression that cannot diverge, allocate, or perform work,
-- so evaluating it at `defer` time is 100% observationally identical.
isTrivialImmediate :: TcoExpr -> Boolean
isTrivialImmediate expr = case unwrapTcoExpr expr of
  Lit _ -> true
  Local _ _ -> true
  _ -> false

-- Translate `force expr` directly, beta-reducing:
--   force (defer (\_ -> body)) -> body
--   force (bindLazy l (\x -> fBody)) -> let x = force l in force fBody
--   force (mapLazy (\x -> fBody) l) -> let x = force l in fBody
translateForced :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
translateForced translate context@{ codegenStateRef, modNameStr } nextId expr = case unwrapTcoExpr expr of
  Let mbIdent lvl rhs inner ->
    let
      canFuse = isPureLazyThunk rhs &&
        let u = countLazyUsage true Set.empty (freeLevels Set.empty rhs) lvl inner
        in not u.unsafe && u.safeForces == 1
    in
      if canFuse then
        translateForced translate context nextId (substLazyLocal lvl rhs inner)
      else
        let
          rRhs = translate (childContext context Nothing) nextId rhs
          varName = localId mbIdent lvl <> "_lf_" <> show rRhs.nextId
          key = localId mbIdent lvl
          innerCtx = context { bound = Map.insert key { name: varName, goType: rRhs.exprType } context.bound }
          rInner = translateForced translate innerCtx (rRhs.nextId + 1) inner
        in
          rInner { stmts = rRhs.stmts <> StmtLeaf (GoAssign varName rRhs.expr) <> rInner.stmts }
  _ -> case extractInlineDeferBody expr of
    Just body -> translate (childContext context Nothing) nextId body
    Nothing -> case extractInlineBind expr of
      Just { lArg, fParam: Tuple mbIdent lvl, fBody } ->
        let
          innerCtx = childContext context Nothing
          rL = translateForced translate innerCtx nextId lArg
          xVar = "lazyFusedBind_" <> show rL.nextId
          key = localId mbIdent lvl
          bodyCtx = innerCtx { bound = Map.insert key { name: xVar, goType: rL.exprType } innerCtx.bound }
          rF = translateForced translate bodyCtx (rL.nextId + 1) fBody
        in
          rF { stmts = rL.stmts <> StmtLeaf (GoAssign xVar rL.expr) <> rF.stmts }
      Nothing -> case extractInlineMap expr of
        Just { lArg, fParam: Tuple mbIdent lvl, fBody } ->
          let
            innerCtx = childContext context Nothing
            rL = translateForced translate innerCtx nextId lArg
            xVar = "lazyFusedMap_" <> show rL.nextId
            key = localId mbIdent lvl
            bodyCtx = innerCtx { bound = Map.insert key { name: xVar, goType: rL.exprType } innerCtx.bound }
            rF = translate bodyCtx (rL.nextId + 1) fBody
          in
            rF { stmts = rL.stmts <> StmtLeaf (GoAssign xVar rL.expr) <> rF.stmts }
        Nothing ->
          let
            rl = translate (childContext context Nothing) nextId expr
            lBox = boxGoExpr codegenStateRef modNameStr rl.expr rl.exprType
          in
            if isLazyIntType (getExprType expr) then
              { stmts: rl.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "LazyForceInt") [ lBox ]
              , exprType: TypeInt64
              , nextId: rl.nextId
              }
            else
              { stmts: rl.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "LazyForce") [ lBox ]
              , exprType: TypeValue
              , nextId: rl.nextId
              }

isLazyIntType :: ExprType -> Boolean
isLazyIntType = case _ of
  ADT _ [ "Data", "Lazy", "Lazy" ] [ Int ] -> true
  _ -> false

type OuterFreeVar =
  { key :: String
  , lvl :: Level
  , name :: String
  , goType :: GoType
  , exprType :: ExprType
  }

collectOuterFree :: Map.Map String { name :: String, goType :: GoType } -> TcoExpr -> Map.Map String OuterFreeVar
collectOuterFree outerBound = go Map.empty
  where
  go acc expr = case expr of
    TcoExpr _ (Typed ty (TcoExpr _ (Local mbIdent lvl))) ->
      let key = localId mbIdent lvl
      in case Map.lookup key outerBound of
        Just entry ->
          case Map.lookup key acc of
            Just prev | isLazyIntType prev.exprType -> acc
            _ -> Map.insert key { key, lvl, name: entry.name, goType: entry.goType, exprType: ty } acc
        Nothing -> acc
    TcoExpr _ (Local mbIdent lvl) ->
      let key = localId mbIdent lvl
      in case Map.lookup key outerBound of
        Just entry ->
          let ty = getExprType expr
          in case Map.lookup key acc of
            Just prev | isLazyIntType prev.exprType -> acc
            _ -> Map.insert key { key, lvl, name: entry.name, goType: entry.goType, exprType: ty } acc
        Nothing -> acc
    TcoExpr _ syntax ->
      Foldable.foldl go acc syntax

-- Verify `target` occurs strictly once in `expr`, exclusively as the leaf of an
-- unconditionally-evaluated `Data.Lazy.force (... target)` chain (never behind a
-- branch, nested lambda, or nested defer).
isStrictSingleLazyForce :: Level -> TcoExpr -> Boolean
isStrictSingleLazyForce target expr =
  let res = checkBody expr
  in not res.unsafe && res.safeForces == 1
  where
  checkForced e = case unwrapTcoExpr e of
    Local _ l | l == target -> { safeForces: 1, unsafe: false }
    Let _ l rhs inner ->
      let
        canFuse = isPureLazyThunk rhs &&
          let u = countLazyUsage true Set.empty (freeLevels Set.empty rhs) l inner
          in not u.unsafe && u.safeForces == 1
      in
        if canFuse then checkForced (substLazyLocal l rhs inner)
        else combineUsage (checkBody rhs) (if l == target then emptyUsage else checkForced inner)
    _ -> case extractInlineDeferBody e of
      Just inner -> checkBody inner
      Nothing -> case extractInlineBind e of
        Just { lArg, fBody } ->
          combineUsage (checkForced lArg) (if mentionsLevel target fBody then unsafeUsage else emptyUsage)
        Nothing -> case extractInlineMap e of
          Just { lArg, fBody } ->
            combineUsage (checkForced lArg) (if mentionsLevel target fBody then unsafeUsage else emptyUsage)
          Nothing ->
            if mentionsLevel target e then unsafeUsage else emptyUsage

  checkBody e = case unwrapTcoExpr e of
    Local _ l ->
      if l == target then unsafeUsage else emptyUsage
    App _ _ ->
      case collectGoSpine e of
        Tuple fn spine ->
          let args = getGoSpineArgs spine
          in
            if named "Data.Lazy" "force" fn then
              case Array.uncons args of
                Just { head, tail } ->
                  Array.foldl (\acc a -> combineUsage acc (checkBody a)) (checkForced head) tail
                Nothing -> emptyUsage
            else if named "Data.Lazy" "defer" fn then
              if mentionsLevel target e then unsafeUsage else emptyUsage
            else
              Array.foldl (\acc a -> combineUsage acc (checkBody a)) (checkBody fn) args
    UncurriedApp fn args ->
      Array.foldl (\acc a -> combineUsage acc (checkBody a)) (checkBody fn) args
    PrimOp op ->
      Foldable.foldl (\acc child -> combineUsage acc (checkBody child)) emptyUsage op
    Let _ l rhs inner ->
      let
        canFuse = isPureLazyThunk rhs &&
          let u = countLazyUsage true Set.empty (freeLevels Set.empty rhs) l inner
          in not u.unsafe && u.safeForces == 1
      in
        if canFuse then checkBody (substLazyLocal l rhs inner)
        else combineUsage (checkBody rhs) (if l == target then emptyUsage else checkBody inner)
    _ ->
      if mentionsLevel target e then unsafeUsage else emptyUsage

replacePrevWithDefer :: Level -> TcoExpr -> TcoExpr
replacePrevWithDefer target expr@(TcoExpr ann syntax) = case syntax of
  Local _ l | l == target ->
    TcoExpr ann
      (App (TcoExpr ann (Var (Qualified (Just (ModuleName "Data.Lazy")) (Ident "defer"))))
        (NEA.singleton (TcoExpr ann (Abs (NEA.singleton (Tuple Nothing (Level (-1)))) expr))))
  Typed ty inner -> TcoExpr ann (Typed ty (replacePrevWithDefer target inner))
  _ -> TcoExpr ann (map (replacePrevWithDefer target) syntax)

tryEmitStep :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
tryEmitStep translate context@{ codegenStateRef, modNameStr } nextId body = do
  let
    freeVars = Array.fromFoldable (Map.values (collectOuterFree context.bound body))
    strictPrevCandidates = Array.filter (\v -> v.goType == TypeValue && not (isDeferredCellName v.name) && isStrictSingleLazyForce v.lvl body) freeVars
  prevVar <- case strictPrevCandidates of
    [ v ] -> Just v
    _ -> Nothing
  let
    otherVars = Array.filter (\v -> v.key /= prevVar.key) freeVars
  mbArgVar <- case otherVars of
    [] -> Just Nothing
    [ v ] | v.goType == TypeInt64 && not (isDeferredCellName v.name) -> Just (Just v)
    _ -> Nothing
  let
    substBody = replacePrevWithDefer prevVar.lvl body
    stepBound0 = Map.singleton prevVar.key { name: "_lazyPrev", goType: TypeValue }
    stepBound = case mbArgVar of
      Just av -> Map.insert av.key { name: "_lazyArg", goType: TypeInt64 } stepBound0
      Nothing -> stepBound0
    stepCtx = childContext (context { bound = stepBound, liftedLocals = Map.empty, inlineLoops = Map.empty, directEffects = DirectEffects.hoistDirectEffects context.directEffects, recVars = [] }) Nothing
    rStep = translate stepCtx nextId substBody
    rBox = boxGoExpr codegenStateRef modNameStr rStep.expr rStep.exprType
    argExpr = case mbArgVar of
      Just av -> GoVar av.name
      Nothing -> GoInt 0
    fnStmts =
      [ GoMutate "_" (GoVar "_lazyPrev")
      , GoMutate "_" (GoVar "_lazyArg")
      ] <> flattenStmts rStep.stmts <> [ GoReturn rBox ]
    stepFn = GoFuncBlock [ Tuple "_lazyPrev" TypeValue, Tuple "_lazyArg" TypeInt64 ] fnStmts TypeValue
  pure
    { stmts: StmtEmpty
    , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "LazyDeferStep") [ GoVar prevVar.name, argExpr, stepFn ]
    , exprType: TypeValue
    , nextId: rStep.nextId
    }

-- ---- 1. Data.Lazy.defer ----

emitDefer :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitDefer translate context@{ codegenStateRef, modNameStr } nextId fn args =
  case args of
    [ thunk ] | named "Data.Lazy" "defer" fn ->
      case unwrapTcoExpr thunk of
        Abs params body
          | NEA.length params == 1
          , Tuple _ paramLvl <- NEA.head params
          , not (mentionsLevel paramLvl body) ->
          if isTrivialImmediate body then
            let
              rb = translate (childContext context Nothing) nextId body
              lazyExpr = case rb.exprType of
                TypeInt64 -> GoCall (GoSelector (GoVar "gopurs_runtime") "LazyInt") [ rb.expr ]
                TypeFloat64 -> GoCall (GoSelector (GoVar "gopurs_runtime") "LazyFloat") [ rb.expr ]
                TypeBool -> GoCall (GoSelector (GoVar "gopurs_runtime") "LazyBool") [ rb.expr ]
                TypeString -> GoCall (GoSelector (GoVar "gopurs_runtime") "LazyString") [ rb.expr ]
                _ -> GoCall (GoSelector (GoVar "gopurs_runtime") "LazyVal")
                  [ boxGoExpr codegenStateRef modNameStr rb.expr rb.exprType ]
            in
              Just
                { stmts: rb.stmts
                , expr: lazyExpr
                , exprType: TypeValue
                , nextId: rb.nextId
                }
          else case tryEmitStep translate context nextId body of
            Just stepRes -> Just stepRes
            Nothing ->
              let
                rb = translate (childContext context Nothing) nextId body
                bBox = boxGoExpr codegenStateRef modNameStr rb.expr rb.exprType
                fnLit = GoFuncBlock [] (flattenStmts rb.stmts <> [ GoReturn bBox ]) TypeValue
              in
                Just
                  { stmts: StmtEmpty
                  , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "LazyDefer") [ fnLit ]
                  , exprType: TypeValue
                  , nextId: rb.nextId
                  }
        _ ->
          let
            rt = translate (childContext context Nothing) nextId thunk
            tBox = boxGoExpr codegenStateRef modNameStr rt.expr rt.exprType
          in
            Just
              { stmts: rt.stmts
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "LazyDeferFunc") [ tBox ]
              , exprType: TypeValue
              , nextId: rt.nextId
              }
    _ -> Nothing

-- ---- 2. Data.Lazy.force (including beta-reduction of force (defer/bind/map ...) and over-application) ----

emitForce :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitForce translate context@{ codegenStateRef, modNameStr } nextId fn args =
  if not (named "Data.Lazy" "force" fn) then Nothing
  else case Array.uncons args of
    Nothing -> Nothing
    Just { head: lazyArg, tail: extraArgs } ->
      if Array.null extraArgs then
        Just (translateForced translate context nextId lazyArg)
      else case extractInlineDeferBodyForArgs extraArgs lazyArg of
        Just body ->
          Just (applyInlineBody translate context nextId body extraArgs)
        Nothing ->
          let
            rl = translateForced translate context nextId lazyArg
            lBox = boxGoExpr codegenStateRef modNameStr rl.expr rl.exprType
            step acc arg =
              let
                ra = translate (childContext context Nothing) acc.nextId arg
                aBox = boxGoExpr codegenStateRef modNameStr ra.expr ra.exprType
              in
                { stmts: acc.stmts <> ra.stmts, boxedArgs: Array.snoc acc.boxedArgs aBox, nextId: ra.nextId }
            done = Array.foldl step { stmts: rl.stmts, boxedArgs: [], nextId: rl.nextId } extraArgs
          in
            Just
              { stmts: done.stmts
              , expr: applyBoxed lBox done.boxedArgs
              , exprType: TypeValue
              , nextId: done.nextId
              }

-- Beta-reduce `(let b1 = e1 in ... \p1 ... -> inner) args` without allocating a closure.
applyInlineBody :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> ExprResult
applyInlineBody translate context@{ codegenStateRef, modNameStr } nextId body extraArgs =
  go (childContext context Nothing) StmtEmpty nextId body extraArgs
  where
  go ctx stmts nid expr remArgs = case unwrapTcoExpr expr of
    Let mbIdent lvl rhs inner ->
      let
        canFuse = isPureLazyThunk rhs
          && not (Foldable.any (mentionsLevel lvl) remArgs)
          && let u = countLazyUsage true Set.empty (freeLevels Set.empty rhs) lvl inner
             in not u.unsafe && u.safeForces == 1
      in
        if canFuse then
          go ctx stmts nid (substLazyLocal lvl rhs inner) remArgs
        else
          let
            rRhs = translate (childContext ctx Nothing) nid rhs
            varName = "lazyLet_" <> show rRhs.nextId
            key = localId mbIdent lvl
            ctx' = ctx { bound = Map.insert key { name: varName, goType: rRhs.exprType } ctx.bound }
            decl = StmtLeaf (GoAssign varName rRhs.expr)
          in
            go ctx' (stmts <> rRhs.stmts <> decl) (rRhs.nextId + 1) inner remArgs
    Abs params inner | not (Array.null remArgs) ->
      let
        paramArr = NEA.toArray params
        nApply = min (Array.length paramArr) (Array.length remArgs)
        appliedPairs = Array.zip (Array.take nApply paramArr) (Array.take nApply remArgs)
        bindOne acc (Tuple (Tuple mbIdent lvl) argExpr) =
          let
            ra = translate (childContext ctx Nothing) acc.nid argExpr
            varName = "lazyArg_" <> show ra.nextId
            key = localId mbIdent lvl
            decl = StmtLeaf (GoAssign varName ra.expr)
          in
            { ctx: acc.ctx { bound = Map.insert key { name: varName, goType: ra.exprType } acc.ctx.bound }
            , stmts: acc.stmts <> ra.stmts <> decl
            , nid: ra.nextId + 1
            }
        boundAcc = Array.foldl bindOne { ctx, stmts, nid } appliedPairs
        leftoverParams = Array.drop nApply paramArr
        leftoverArgs = Array.drop nApply remArgs
      in
        if Array.null leftoverParams then
          if Array.null leftoverArgs then
            let rInner = translate boundAcc.ctx boundAcc.nid inner
            in rInner { stmts = boundAcc.stmts <> rInner.stmts }
          else
            go boundAcc.ctx boundAcc.stmts boundAcc.nid inner leftoverArgs
        else
          let rFull = translate ctx nid expr
              fBox = boxGoExpr codegenStateRef modNameStr rFull.expr rFull.exprType
              step acc arg =
                let ra = translate (childContext ctx Nothing) acc.nid arg
                in { stmts: acc.stmts <> ra.stmts, boxedArgs: Array.snoc acc.boxedArgs (boxGoExpr codegenStateRef modNameStr ra.expr ra.exprType), nid: ra.nextId }
              done = Array.foldl step { stmts: stmts <> rFull.stmts, boxedArgs: [], nid: rFull.nextId } remArgs
          in { stmts: done.stmts, expr: applyBoxed fBox done.boxedArgs, exprType: TypeValue, nextId: done.nid }
    _ ->
      let
        rFn = translate ctx nid expr
      in
        if Array.null remArgs then
          rFn { stmts = stmts <> rFn.stmts }
        else
          let
            fBox = boxGoExpr codegenStateRef modNameStr rFn.expr rFn.exprType
            step acc arg =
              let ra = translate (childContext ctx Nothing) acc.nid arg
              in { stmts: acc.stmts <> ra.stmts, boxedArgs: Array.snoc acc.boxedArgs (boxGoExpr codegenStateRef modNameStr ra.expr ra.exprType), nid: ra.nextId }
            done = Array.foldl step { stmts: stmts <> rFn.stmts, boxedArgs: [], nid: rFn.nextId } remArgs
          in
            { stmts: done.stmts, expr: applyBoxed fBox done.boxedArgs, exprType: TypeValue, nextId: done.nid }

-- ---- 3. Control.Bind.bind Data.Lazy.bindLazy ----

emitBind :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitBind translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  Tuple lArg fArg <- case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "bind"), [ l, f ]
      | named "Data.Lazy" "bindLazy" dict -> Just (Tuple l f)
    _, [ dict, l, f ]
      | namedPrefix "Control.Bind" "bind" fn && named "Data.Lazy" "bindLazy" dict -> Just (Tuple l f)
    _, _ -> Nothing
  let
    lPure = isPureLazyThunk lArg
    fLambda = case unwrapTcoExpr fArg of
      Abs params body | NEA.length params == 1 -> Just (Tuple (NEA.head params) body)
      _ -> Nothing
  case lPure, fLambda of
    true, Just (Tuple (Tuple mbIdent lvl) fBody) ->
      let
        innerCtx = childContext context Nothing
        rL = translateForced translate innerCtx nextId lArg
        xVar = "lazyBind_x_" <> show rL.nextId
        key = localId mbIdent lvl
        bodyCtx = innerCtx { bound = Map.insert key { name: xVar, goType: rL.exprType } innerCtx.bound }
        rF = translateForced translate bodyCtx (rL.nextId + 1) fBody
        fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
        thunkStmts = flattenStmts rL.stmts <> [ GoAssign xVar rL.expr ] <> flattenStmts rF.stmts <> [ GoReturn fBox ]
      in
        Just
          { stmts: StmtEmpty
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "LazyDefer") [ GoFuncBlock [] thunkStmts TypeValue ]
          , exprType: TypeValue
          , nextId: rF.nextId
          }
    false, Just (Tuple (Tuple mbIdent lvl) fBody) ->
      let
        rL = translate (childContext context Nothing) nextId lArg
        lVar = "lazyBind_l_" <> show rL.nextId
        lBox = boxGoExpr codegenStateRef modNameStr rL.expr rL.exprType
        xVar = "lazyBind_x_" <> show (rL.nextId + 1)
        key = localId mbIdent lvl
        innerCtx = childContext context Nothing
        bodyCtx = innerCtx { bound = Map.insert key { name: xVar, goType: TypeValue } innerCtx.bound }
        rF = translateForced translate bodyCtx (rL.nextId + 2) fBody
        fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
        thunkStmts =
          [ GoAssign xVar (GoCall (GoSelector (GoVar "gopurs_runtime") "LazyForce") [ GoVar lVar ]) ]
          <> flattenStmts rF.stmts
          <> [ GoReturn fBox ]
      in
        Just
          { stmts: rL.stmts <> StmtLeaf (GoAssign lVar lBox)
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "LazyDefer") [ GoFuncBlock [] thunkStmts TypeValue ]
          , exprType: TypeValue
          , nextId: rF.nextId
          }
    _, Nothing ->
      let
        rF = translate (childContext context Nothing) nextId fArg
        fVar = "lazyBind_f_" <> show rF.nextId
        fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
      in
        if lPure then
          let
            rL = translateForced translate (childContext context Nothing) (rF.nextId + 1) lArg
            lValBox = boxGoExpr codegenStateRef modNameStr rL.expr rL.exprType
            forced = GoCall (GoSelector (GoVar "gopurs_runtime") "LazyForce")
              [ GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar fVar, lValBox ] ]
            thunkStmts = flattenStmts rL.stmts <> [ GoReturn forced ]
          in
            Just
              { stmts: rF.stmts <> StmtLeaf (GoAssign fVar fBox)
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "LazyDefer") [ GoFuncBlock [] thunkStmts TypeValue ]
              , exprType: TypeValue
              , nextId: rL.nextId
              }
        else
          let
            rL = translate (childContext context Nothing) (rF.nextId + 1) lArg
            lVar = "lazyBind_l_" <> show rL.nextId
            lBox = boxGoExpr codegenStateRef modNameStr rL.expr rL.exprType
            forced = GoCall (GoSelector (GoVar "gopurs_runtime") "LazyForce")
              [ GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
                  [ GoVar fVar, GoCall (GoSelector (GoVar "gopurs_runtime") "LazyForce") [ GoVar lVar ] ]
              ]
          in
            Just
              { stmts: rF.stmts <> StmtLeaf (GoAssign fVar fBox) <> rL.stmts <> StmtLeaf (GoAssign lVar lBox)
              , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "LazyDefer") [ GoFuncBlock [] [ GoReturn forced ] TypeValue ]
              , exprType: TypeValue
              , nextId: rL.nextId + 1
              }

-- ---- 4. Data.Functor.map Data.Lazy.functorLazy ----

emitMap :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emitMap translate context@{ codegenStateRef, modNameStr } nextId fn args = do
  Tuple fArg lArg <- case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "map"), [ f, l ]
      | named "Data.Lazy" "functorLazy" dict -> Just (Tuple f l)
    _, [ dict, f, l ]
      | namedPrefix "Data.Functor" "map" fn && named "Data.Lazy" "functorLazy" dict -> Just (Tuple f l)
    _, _ -> Nothing
  let
    lPure = isPureLazyThunk lArg
    fLambda = case unwrapTcoExpr fArg of
      Abs params body | NEA.length params == 1 -> Just (Tuple (NEA.head params) body)
      _ -> Nothing
  case lPure, fLambda of
    true, Just (Tuple (Tuple mbIdent lvl) fBody) ->
      let
        innerCtx = childContext context Nothing
        rL = translateForced translate innerCtx nextId lArg
        xVar = "lazyMap_x_" <> show rL.nextId
        key = localId mbIdent lvl
        bodyCtx = innerCtx { bound = Map.insert key { name: xVar, goType: rL.exprType } innerCtx.bound }
        rF = translate bodyCtx (rL.nextId + 1) fBody
        fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
        thunkStmts = flattenStmts rL.stmts <> [ GoAssign xVar rL.expr ] <> flattenStmts rF.stmts <> [ GoReturn fBox ]
      in
        Just
          { stmts: StmtEmpty
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "LazyDefer") [ GoFuncBlock [] thunkStmts TypeValue ]
          , exprType: TypeValue
          , nextId: rF.nextId
          }
    false, Just (Tuple (Tuple mbIdent lvl) fBody) ->
      let
        rL = translate (childContext context Nothing) nextId lArg
        lVar = "lazyMap_l_" <> show rL.nextId
        lBox = boxGoExpr codegenStateRef modNameStr rL.expr rL.exprType
        xVar = "lazyMap_x_" <> show (rL.nextId + 1)
        key = localId mbIdent lvl
        innerCtx = childContext context Nothing
        bodyCtx = innerCtx { bound = Map.insert key { name: xVar, goType: TypeValue } innerCtx.bound }
        rF = translate bodyCtx (rL.nextId + 2) fBody
        fBox = boxGoExpr codegenStateRef modNameStr rF.expr rF.exprType
        thunkStmts =
          [ GoAssign xVar (GoCall (GoSelector (GoVar "gopurs_runtime") "LazyForce") [ GoVar lVar ]) ]
          <> flattenStmts rF.stmts
          <> [ GoReturn fBox ]
      in
        Just
          { stmts: rL.stmts <> StmtLeaf (GoAssign lVar lBox)
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "LazyDefer") [ GoFuncBlock [] thunkStmts TypeValue ]
          , exprType: TypeValue
          , nextId: rF.nextId
          }
    _, _ -> Nothing
