module Gopurs.Opt.Linear.PrivateSTRegions (admit, emit) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.Set as Set
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), snd)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Opt.Effects.ImmediateFfiEffects as ImmediateFfiEffects
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.CoreFn as CF
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendEffect(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorOrd(..), BackendSyntax(Abs, Branch, CtorSaturated, EffectBind, EffectDefer, EffectPure, Fail, Let, Lit, Local, PrimEffect, PrimOp, UncurriedEffectApp, Var), Level, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

data Handle = RefHandle | ArrayHandle
derive instance Eq Handle

type Scope = Map.Map Level Handle

-- A plan certifies every use of every private handle before code generation.
-- Ordinary values retain their original TAST and use the usual translator.
data Plan
  = Pure TcoExpr
  | Opaque TcoExpr
  | Bind (Maybe Ident) Level Plan Plan
  | LetValue (Maybe Ident) Level TcoExpr Plan
  | NewRef Level TcoExpr Plan
  | NewArray Level ExprType Plan
  | ThawArray Level Boolean TcoExpr ExprType Plan
  | ReadRef Level
  | WriteRef Level TcoExpr
  | Push Level TcoExpr
  | ArrayLen Level
  | ArrayPeek Level TcoExpr
  | ArrayPoke Level TcoExpr TcoExpr
  | ArrayPartialPeek Level TcoExpr
  | ArrayPartialPoke Level TcoExpr TcoExpr
  | Freeze Level Boolean
  | While Plan Plan
  | For TcoExpr TcoExpr (Maybe Ident) Level Plan
  | Branches (Array (Tuple TcoExpr Plan)) Plan

admit :: TcoExpr -> Boolean
admit expression = isJust do
  args <- arguments "Control.Monad.ST.Internal" "run" expression
  case args of
    [ action ] -> checked action
    _ -> Nothing

emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId fn args = do
  guard (named "Control.Monad.ST.Internal" "run" fn)
  action <- case args of
    [ action ] -> Just action
    _ -> Nothing
  plan <- checked action
  let
    outerRetGo = case context.mbExpectedGoType of
      Just gt -> Just gt
      Nothing -> map (goTypeOf context.metadata context.modNameStr) context.mbExpectedExprType
  pure (generate translate outerRetGo (childContext context Nothing) Map.empty nextId plan)

checked :: TcoExpr -> Maybe Plan
checked action = do
  plan <- inspect Map.empty action
  guard (allocates plan)
  pure plan

-- These are synchronous ST operations. Unknown calls may run only when none
-- of the private handles occurs anywhere in their arguments or closures.
-- Local usage annotations are deliberately not treated as ownership evidence.
inspect :: Scope -> TcoExpr -> Maybe Plan
inspect scope expression = case unwrapTcoExpr expression of
  EffectDefer inner -> do
    -- A defer returns the result of its body, without an extra opaque-action
    -- call. Only unfold bodies which the ordinary emitter executes directly.
    guard (directEffectBody inner)
    inspect scope inner
  EffectPure value -> Pure value <$ guard (independent scope value)
  EffectBind ident level value body -> do
    guard (not (Map.member level scope))
    case allocation value of
      Just (AllocRef initial) -> do
        guard (independent scope initial)
        NewRef level initial <$> inspect (Map.insert level RefHandle scope) body
      Just AllocNewArray -> NewArray level (getExprType value) <$> inspect (Map.insert level ArrayHandle scope) body
      Just (AllocThawArray isUnsafe src) -> do
        guard (independent scope src)
        ThawArray level isUnsafe src (getExprType value) <$> inspect (Map.insert level ArrayHandle scope) body
      Nothing -> Bind ident level <$> inspect scope value <*> inspect scope body
  Let ident level value body -> do
    guard (not (Map.member level scope) && independent scope value)
    LetValue ident level value <$> inspect scope body
  Branch branches def -> Branches
    <$> traverse (\(Pair cond body) -> do
      guard (independent scope cond)
      Tuple cond <$> inspect scope body) (NEA.toArray branches)
    <*> inspect scope def
  Fail _ -> Pure expression <$ guard (independent scope expression)
  PrimEffect (EffectRefRead ref) -> ReadRef <$> handle scope RefHandle ref
  PrimEffect (EffectRefWrite ref value) -> do
    level <- handle scope RefHandle ref
    guard (independent scope value)
    pure (WriteRef level value)
  UncurriedEffectApp fn args | named "Data.Array.ST" "pushImpl" fn -> case args of
    [ value, array ] -> do
      level <- handle scope ArrayHandle array
      guard (independent scope value)
      pure (Push level value)
    _ -> Nothing
  UncurriedEffectApp fn args | named "Data.Array.ST" "lengthImpl" fn -> case args of
    [ array ] -> case handle scope ArrayHandle array of
      Just level -> Just (ArrayLen level)
      Nothing -> Opaque expression <$ guard (independent scope expression)
    _ -> Nothing
  UncurriedEffectApp fn args | named "Data.Array.ST" "peekImpl" fn -> case args of
    [ justFn, nothingVal, idx, array ] | isCanonicalJust justFn && isCanonicalNothing nothingVal ->
      case handle scope ArrayHandle array of
        Just level -> ArrayPeek level idx <$ guard (independent scope idx)
        Nothing -> Opaque expression <$ guard (independent scope expression)
    _ -> Opaque expression <$ guard (independent scope expression)
  UncurriedEffectApp fn args | named "Data.Array.ST" "pokeImpl" fn -> case args of
    [ idx, value, array ] ->
      case handle scope ArrayHandle array of
        Just level -> ArrayPoke level idx value <$ guard (independent scope idx && independent scope value)
        Nothing -> Opaque expression <$ guard (independent scope expression)
    _ -> Nothing
  UncurriedEffectApp fn args | named "Data.Array.ST.Partial" "peekImpl" fn -> case args of
    [ idx, array ] ->
      case handle scope ArrayHandle array of
        Just level -> ArrayPartialPeek level idx <$ guard (independent scope idx)
        Nothing -> Opaque expression <$ guard (independent scope expression)
    _ -> Nothing
  UncurriedEffectApp fn args | named "Data.Array.ST.Partial" "pokeImpl" fn -> case args of
    [ idx, value, array ] ->
      case handle scope ArrayHandle array of
        Just level -> ArrayPartialPoke level idx value <$ guard (independent scope idx && independent scope value)
        Nothing -> Opaque expression <$ guard (independent scope expression)
    _ -> Nothing
  UncurriedEffectApp fn args | named "Data.Array.ST" "unsafeFreezeImpl" fn -> case args of
    [ array ] -> (\lvl -> Freeze lvl true) <$> handle scope ArrayHandle array
    _ -> Nothing
  UncurriedEffectApp fn args | named "Data.Array.ST" "freezeImpl" fn -> case args of
    [ array ] -> (\lvl -> Freeze lvl false) <$> handle scope ArrayHandle array
    _ -> Nothing
  _ | Just args <- arguments "Control.Monad.ST.Internal" "while" expression -> case args of
    [ condition, body ] -> do
      -- Preparing an action outside its suspension is a separate evaluation
      -- step. Do not move such a Let into the repeated loop computation.
      guard (repeatable condition && repeatable body)
      While <$> inspect scope condition <*> inspect scope body
    _ -> Nothing
  _ | Just args <- forArguments expression -> case args of
    [ lo, hi, cb ] -> case unwrapTcoExpr cb of
      Abs params step | NEA.length params == 1 -> do
        let Tuple mbI iLvl = NEA.head params
        guard (independent scope lo && independent scope hi && not (Map.member iLvl scope))
        guard (repeatable step)
        For lo hi mbI iLvl <$> inspect scope step
      _ -> Nothing
    _ -> Nothing
  _ | Just [ array ] <- arguments "Data.Array.ST" "length" expression ->
    case handle scope ArrayHandle array of
      Just level -> Just (ArrayLen level)
      Nothing -> Opaque expression <$ guard (independent scope expression)
  _ | Just [ _dict, idx, array ] <- arguments "Data.Array.ST.Partial" "peek" expression ->
    case handle scope ArrayHandle array of
      Just level -> ArrayPartialPeek level idx <$ guard (independent scope idx)
      Nothing -> Opaque expression <$ guard (independent scope expression)
  _ | Just [ _dict, idx, value, array ] <- arguments "Data.Array.ST.Partial" "poke" expression ->
    case handle scope ArrayHandle array of
      Just level -> ArrayPartialPoke level idx value <$ guard (independent scope idx && independent scope value)
      Nothing -> Opaque expression <$ guard (independent scope expression)
  _ | Just [ ref ] <- arguments "Control.Monad.ST.Internal" "read" expression ->
    ReadRef <$> handle scope RefHandle ref
  _ | Just [ value, ref ] <- arguments "Control.Monad.ST.Internal" "write" expression -> do
    level <- handle scope RefHandle ref
    guard (independent scope value)
    pure (WriteRef level value)
  _ -> Opaque expression <$ guard (independent scope expression)

repeatable :: TcoExpr -> Boolean
repeatable expression = case unwrapTcoExpr expression of
  EffectDefer _ -> true
  EffectBind _ _ _ _ -> true
  EffectPure _ -> true
  PrimEffect _ -> true
  UncurriedEffectApp _ _ -> true
  Local _ _ -> true
  Var _ -> true
  -- In particular, constructing an opaque action with an App can allocate
  -- state captured by that action. It must not be reconstructed on each turn.
  _ -> false

directEffectBody :: TcoExpr -> Boolean
directEffectBody expression = case unwrapTcoExpr expression of
  EffectBind _ _ _ _ -> true
  EffectPure _ -> true
  PrimEffect _ -> true
  UncurriedEffectApp _ _ -> true
  Fail _ -> true
  Let _ _ _ body -> directEffectBody body
  _ -> false

data AllocKind
  = AllocRef TcoExpr
  | AllocNewArray
  | AllocThawArray Boolean TcoExpr

allocation :: TcoExpr -> Maybe AllocKind
allocation expression = case unwrapTcoExpr expression of
  PrimEffect (EffectRefNew initial) -> Just (AllocRef initial)
  UncurriedEffectApp fn [ src ] | named "Data.Array.ST" "thawImpl" fn -> Just (AllocThawArray false src)
  UncurriedEffectApp fn [ src ] | named "Data.Array.ST" "unsafeThawImpl" fn -> Just (AllocThawArray true src)
  _ | Just [ initial ] <- arguments "Control.Monad.ST.Internal" "newImpl" expression -> Just (AllocRef initial)
  _ | named "Data.Array.ST" "new" expression || named "Data.Array.ST" "newImpl" expression -> Just AllocNewArray
  _ | Just [ src ] <- arguments "Data.Array.ST" "thaw" expression -> Just (AllocThawArray false src)
  _ | Just [ src ] <- arguments "Data.Array.ST" "thawImpl" expression -> Just (AllocThawArray false src)
  _ | Just [ src ] <- arguments "Data.Array.ST" "unsafeThaw" expression -> Just (AllocThawArray true src)
  _ | Just [ src ] <- arguments "Data.Array.ST" "unsafeThawImpl" expression -> Just (AllocThawArray true src)
  _ -> Nothing

handle :: Scope -> Handle -> TcoExpr -> Maybe Level
handle scope kind expression = case unwrapTcoExpr expression of
  Local _ level | Map.lookup level scope == Just kind -> Just level
  _ -> Nothing

independent :: Scope -> TcoExpr -> Boolean
independent scope (TcoExpr _ syntax) = case syntax of
  Local _ level -> not (Map.member level scope)
  _ -> Syn.allSyntaxChild (independent scope) syntax

named :: String -> String -> TcoExpr -> Boolean
named owner name expression = case qualifiedTarget expression of
  Just target -> target.mbMod == Just (ModuleName owner) && target.name == name
  _ -> false

arguments :: String -> String -> TcoExpr -> Maybe (Array TcoExpr)
arguments owner name expression = do
  let Tuple fn spine = collectGoSpine expression
  guard (named owner name fn)
  pure (getGoSpineArgs spine)

forArguments :: TcoExpr -> Maybe (Array TcoExpr)
forArguments expression = case unwrapTcoExpr expression of
  UncurriedEffectApp fn args | named "Control.Monad.ST.Internal" "for" fn || named "Control.Monad.ST.Internal" "forImpl" fn ->
    Just args
  _ ->
    let Tuple fn spine = collectGoSpine expression
    in if named "Control.Monad.ST.Internal" "for" fn || named "Control.Monad.ST.Internal" "forImpl" fn then
      Just (getGoSpineArgs spine)
    else Nothing

isCanonicalJust :: TcoExpr -> Boolean
isCanonicalJust = named "Data.Maybe" "Just"

isCanonicalNothing :: TcoExpr -> Boolean
isCanonicalNothing expr = case unwrapTcoExpr expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Maybe")) _) _ _ (Ident "Nothing") [] -> true
  _ -> named "Data.Maybe" "Nothing" expr

allocates :: Plan -> Boolean
allocates = case _ of
  NewRef _ _ _ -> true
  NewArray _ _ _ -> true
  ThawArray _ _ _ _ _ -> true
  Bind _ _ a b -> allocates a || allocates b
  LetValue _ _ _ b -> allocates b
  While a b -> allocates a || allocates b
  For _ _ _ _ b -> allocates b
  Branches bs def -> any (\(Tuple _ body) -> allocates body) bs || allocates def
  _ -> false

type LocalCell = { name :: String, goType :: GoType, terminalUnsafeFreeze :: Boolean }
type Locals = Map.Map Level LocalCell

generate :: TranslateExpr -> Maybe GoType -> ExprContext -> Locals -> Int -> Plan -> ExprResult
generate translate outerRetGo context@{ codegenStateRef, modNameStr } locals nextId plan =
  let
    pureValue = translate (childContext context Nothing)
    boxed result = boxGoExpr codegenStateRef modNameStr result.expr result.exprType
    cell level = case Map.lookup level locals of
      Just value -> value
      Nothing -> { name: "__invalid_private_st_cell", goType: TypeValue, terminalUnsafeFreeze: false }
    unit = { stmts: StmtEmpty, expr: rawGo "gopurs_runtime.Value{}", exprType: TypeValue, nextId }
    localResult level = let value = cell level
      in { stmts: StmtEmpty, expr: GoVar value.name, exprType: value.goType, nextId }
    continue ident level result body =
      let
        name = "__st_value" <> show result.nextId
        bound = Map.insert (localId ident level) { name, goType: result.exprType } context.bound
        rest = generate translate outerRetGo (context { bound = bound }) locals (result.nextId + 1) body
      in rest { stmts = result.stmts <> StmtLeaf (GoAssign name (scalarBinding result.exprType result.expr)) <> rest.stmts }
  in case plan of
    Pure expression -> pureValue nextId expression
    Opaque expression -> case ImmediateFfiEffects.invokeBoundThunkExpr context expression of
      Just invoked ->
        { stmts: StmtEmpty
        , expr: boxGoExpr codegenStateRef modNameStr invoked.adapted.expr invoked.adapted.exprType
        , exprType: TypeValue
        , nextId
        }
      Nothing ->
        if isEffectNode expression then
          translate (context { options = { isTail: false, inEffectBlock: true }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nextId expression
        else
          let result = translate (context { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nextId expression
          in result { expr = executeIfOpaque expression (boxed result), exprType = TypeValue }
    Bind ident level value body -> continue ident level (generate translate Nothing context locals nextId value) body
    LetValue ident level value body -> continue ident level (pureValue nextId value) body
    NewRef level initial body ->
      let
        initCtx = case unwrapTcoExpr initial of
          CtorSaturated _ _ _ _ _ -> (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
          Lit (LitRecord _) -> (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
          _ -> childContext context Nothing
        result = translate initCtx nextId initial
        ty = case result.exprType of
          TypeString -> TypeString
          TypeBool -> TypeBool
          TypeInt64 -> TypeInt64
          TypeFloat64 -> TypeFloat64
          _ -> TypeValue
        name = "__st_ref" <> show result.nextId
        value = coerceGoExpr codegenStateRef modNameStr result.expr result.exprType ty
        -- Native scalar literals need an explicit Go type at their binding.
        initialValue = scalarBinding ty value
        rest = generate translate outerRetGo context (Map.insert level { name, goType: ty, terminalUnsafeFreeze: false } locals) (result.nextId + 1) body
      in rest { stmts = result.stmts <> StmtLeaf (GoAssign name initialValue) <> rest.stmts }
    NewArray level arrExprTy body ->
      let
        elemTy = inferArrayElemType context outerRetGo level arrExprTy body
        name = "__st_array" <> show nextId
        canZeroCopyFreeze = not (planMutatesAfterFreeze level body)
        capInit = case inferInitialCapacity level body of
          Just (CapForDiff loExpr hiExpr) ->
            let
              rLo = pureValue (nextId + 1) loExpr
              rHi = pureValue rLo.nextId hiExpr
              loI = coerceGoExpr codegenStateRef modNameStr rLo.expr rLo.exprType TypeInt64
              hiI = coerceGoExpr codegenStateRef modNameStr rHi.expr rHi.exprType TypeInt64
              capExpr = GoBinOp "-" hiI loI
            in
              { stmts: rLo.stmts <> rHi.stmts
              , initExpr: GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "MakeSliceCap") [ elemTy ]) [ capExpr ]
              , nextId: rHi.nextId
              }
          Just (CapSumLens lenExprs) ->
            let
              trLen acc e =
                let r = pureValue acc.nextId e
                    eI = coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeInt64
                in { stmts: acc.stmts <> r.stmts, exprs: Array.snoc acc.exprs eI, nextId: r.nextId }
              res = foldl trLen { stmts: StmtEmpty, exprs: [], nextId: nextId + 1 } lenExprs
              sumExpr = case Array.uncons res.exprs of
                Just { head, tail } -> foldl (\a b -> GoBinOp "+" a b) head tail
                Nothing -> GoInt 0
            in
              { stmts: res.stmts
              , initExpr: GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "MakeSliceCap") [ elemTy ]) [ sumExpr ]
              , nextId: res.nextId
              }
          Nothing ->
            { stmts: StmtEmpty
            , initExpr:
                if elemTy == TypeValue then rawGo "[]gopurs_runtime.Value{}"
                else GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "EmptySlice") [ elemTy ]) []
            , nextId: nextId + 1
            }
        rest = generate translate outerRetGo context (Map.insert level { name, goType: TypeNativeArray elemTy, terminalUnsafeFreeze: canZeroCopyFreeze } locals) capInit.nextId body
      in rest { stmts = capInit.stmts <> StmtLeaf (GoAssign name capInit.initExpr) <> rest.stmts }
    ThawArray level isUnsafe srcExpr arrExprTy body ->
      let
        srcRes = pureValue nextId srcExpr
        elemTy = case srcRes.exprType of
          TypeNativeArray inner | isConcreteSliceElem inner -> inner
          _ -> inferArrayElemType context outerRetGo level arrExprTy body
        sliceTy = TypeNativeArray elemTy
        srcSlice = coerceGoExpr codegenStateRef modNameStr srcRes.expr srcRes.exprType sliceTy
        name = "__st_array" <> show srcRes.nextId
        initExpr =
          if isUnsafe then
            GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "UnsafeThawSlice") [ elemTy ]) [ srcSlice ]
          else if planPushesTo level body then
            GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "CopySliceExtra") [ elemTy ]) [ srcSlice, GoInt 1 ]
          else
            GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "CopySlice") [ elemTy ]) [ srcSlice ]
        canZeroCopyFreeze = not (planMutatesAfterFreeze level body)
        rest = generate translate outerRetGo context (Map.insert level { name, goType: sliceTy, terminalUnsafeFreeze: canZeroCopyFreeze } locals) (srcRes.nextId + 1) body
      in rest { stmts = srcRes.stmts <> StmtLeaf (GoAssign name initExpr) <> rest.stmts }
    ReadRef level -> localResult level
    WriteRef level expression ->
      let target = cell level
          writeCtx = case target.goType, unwrapTcoExpr expression of
            TypeValue, CtorSaturated _ _ _ _ _ -> (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
            TypeValue, Lit (LitRecord _) -> (childContext context Nothing) { mbExpectedGoType = Just TypeValue }
            _, _ -> childContext context Nothing
          result = translate writeCtx nextId expression
      in { stmts: result.stmts <> StmtLeaf (GoMutate target.name
            (coerceGoExpr codegenStateRef modNameStr result.expr result.exprType target.goType))
         , expr: GoVar target.name, exprType: target.goType, nextId: result.nextId }
    Push level expression ->
      let target = cell level
          elemTy = arrayElemOf target.goType
          pushCtx =
            if elemTy == TypeValue then childContext context Nothing
            else (childContext context Nothing) { mbExpectedGoType = Just elemTy }
          result = translate pushCtx nextId expression
          elemExpr = coerceGoExpr codegenStateRef modNameStr result.expr result.exprType elemTy
      in { stmts: result.stmts <> StmtLeaf (GoMutate target.name
            (GoCall (GoVar "append") [ GoVar target.name, elemExpr ]))
         , expr: GoCall (GoVar "int64") [ GoCall (GoVar "len") [ GoVar target.name ] ]
         , exprType: TypeInt64, nextId: result.nextId }
    ArrayLen level ->
      let target = cell level
      in { stmts: StmtEmpty
         , expr: GoCall (GoVar "int64") [ GoCall (GoVar "len") [ GoVar target.name ] ]
         , exprType: TypeInt64, nextId }
    ArrayPeek level idxExpr ->
      let target = cell level
          elemTy = arrayElemOf target.goType
          rIdx = pureValue nextId idxExpr
          idxInt = coerceGoExpr codegenStateRef modNameStr rIdx.expr rIdx.exprType TypeInt64
          sfx = show rIdx.nextId
          idxVar = "__st_pk_i" <> sfx
          resVar = "__st_pk_r" <> sfx
          maybeTy = TypeStructValue "Data.Maybe.Maybe" [ elemTy, TypeBool ]
      in { stmts: rIdx.stmts
             <> StmtLeaf (GoAssign idxVar idxInt)
             <> StmtLeaf (GoAssign resVar (GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Zero") [ maybeTy ]) []))
             <> StmtLeaf (GoIfElse
                  (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> target.name <> "))"))
                  [ GoMutate resVar (GoStructValue "Data.Maybe.Maybe" [ elemTy, TypeBool ] [ GoIndex (GoVar target.name) (GoVar idxVar), rawGo "true" ]) ]
                  [])
         , expr: GoVar resVar, exprType: maybeTy, nextId: rIdx.nextId + 1 }
    ArrayPoke level idxExpr valExpr ->
      let target = cell level
          elemTy = arrayElemOf target.goType
          rIdx = pureValue nextId idxExpr
          valCtx =
            if elemTy == TypeValue then childContext context Nothing
            else (childContext context Nothing) { mbExpectedGoType = Just elemTy }
          rVal = translate valCtx rIdx.nextId valExpr
          idxInt = coerceGoExpr codegenStateRef modNameStr rIdx.expr rIdx.exprType TypeInt64
          valCoerced = coerceGoExpr codegenStateRef modNameStr rVal.expr rVal.exprType elemTy
          sfx = show rVal.nextId
          idxVar = "__st_po_i" <> sfx
          okVar = "__st_po_ok" <> sfx
      in { stmts: rIdx.stmts <> rVal.stmts
             <> StmtLeaf (GoAssign idxVar idxInt)
             <> StmtLeaf (rawGo ("var " <> okVar <> " bool"))
             <> StmtLeaf (GoIfElse
                  (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> target.name <> "))"))
                  [ GoMutate (target.name <> "[" <> idxVar <> "]") valCoerced
                  , GoMutate okVar (rawGo "true")
                  ]
                  [])
         , expr: GoVar okVar, exprType: TypeBool, nextId: rVal.nextId + 1 }
    ArrayPartialPeek level idxExpr ->
      let target = cell level
          elemTy = arrayElemOf target.goType
          rIdx = pureValue nextId idxExpr
          idxInt = coerceGoExpr codegenStateRef modNameStr rIdx.expr rIdx.exprType TypeInt64
      in { stmts: rIdx.stmts
         , expr: GoIndex (GoVar target.name) idxInt
         , exprType: elemTy, nextId: rIdx.nextId }
    ArrayPartialPoke level idxExpr valExpr ->
      let target = cell level
          elemTy = arrayElemOf target.goType
          rIdx = pureValue nextId idxExpr
          valCtx =
            if elemTy == TypeValue then childContext context Nothing
            else (childContext context Nothing) { mbExpectedGoType = Just elemTy }
          rVal = translate valCtx rIdx.nextId valExpr
          idxInt = coerceGoExpr codegenStateRef modNameStr rIdx.expr rIdx.exprType TypeInt64
          valCoerced = coerceGoExpr codegenStateRef modNameStr rVal.expr rVal.exprType elemTy
          sfx = show rVal.nextId
          idxVar = "__st_ppo_i" <> sfx
      in unit
           { stmts = rIdx.stmts <> rVal.stmts
               <> StmtLeaf (GoAssign idxVar idxInt)
               <> StmtLeaf (GoMutate (target.name <> "[" <> idxVar <> "]") valCoerced)
           , nextId = rVal.nextId + 1
           }
    Freeze level isUnsafe ->
      let target = cell level
          elemTy = arrayElemOf target.goType
      in if isUnsafe && target.terminalUnsafeFreeze then
        { stmts: StmtEmpty, expr: GoVar target.name, exprType: TypeNativeArray elemTy, nextId }
      else
        let name = "__st_frozen" <> show nextId
        in { stmts: StmtLeaf (GoAssign name (GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "CopySlice") [ elemTy ]) [ GoVar target.name ]))
           , expr: GoVar name, exprType: TypeNativeArray elemTy, nextId: nextId + 1 }
    While condition body ->
      let
        -- Atomic opaque actions are values prepared before while is called.
        -- Resolve even a global getter once, including when the first test is
        -- false, and repeatedly invoke that same action value.
        prepare start (Opaque expression) =
          let result = pureValue start expression
              name = "__st_action" <> show result.nextId
          in { before: result.stmts <> StmtLeaf (GoAssign name (boxed result))
             , result: { stmts: StmtEmpty
               , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
                   [ GoVar name, rawGo "gopurs_runtime.Value{}" ]
               , exprType: TypeValue, nextId: result.nextId + 1 } }
        prepare start stepAction = { before: StmtEmpty, result: generate translate Nothing context locals start stepAction }
        testPlan = prepare nextId condition
        bodyPlan = prepare testPlan.result.nextId body
        test = testPlan.result
        action = bodyPlan.result
        conditionValue = coerceGoExpr codegenStateRef modNameStr test.expr test.exprType TypeBool
        statements = flattenStmts test.stmts
          <> [ GoIfElse (GoPrefixOp "!" conditionValue) [ rawGo "break" ] [] ]
          <> flattenStmts action.stmts <> [ GoMutate "_" action.expr ]
      in unit { stmts = testPlan.before <> bodyPlan.before <> StmtLeaf (GoForRange "" statements), nextId = action.nextId }
    For lo hi mbI iLvl body ->
      let
        rLo = pureValue nextId lo
        rHi = pureValue rLo.nextId hi
        loInt = coerceGoExpr codegenStateRef modNameStr rLo.expr rLo.exprType TypeInt64
        hiInt = coerceGoExpr codegenStateRef modNameStr rHi.expr rHi.exprType TypeInt64
        sfx = show rHi.nextId
        loVar = "__st_for_lo" <> sfx
        hiVar = "__st_for_hi" <> sfx
        idxVar = "__st_for_i" <> sfx
        stepCtx = context { bound = Map.insert (localId mbI iLvl) { name: idxVar, goType: TypeInt64 } context.bound }
        rStep = generate translate Nothing stepCtx locals (rHi.nextId + 1) body
        hdr = idxVar <> " := " <> loVar <> "; " <> idxVar <> " < " <> hiVar <> "; " <> idxVar <> "++"
        loopStmts = flattenStmts rStep.stmts <> [ GoMutate "_" rStep.expr ]
      in unit
        { stmts = rLo.stmts <> rHi.stmts
            <> StmtLeaf (GoAssign loVar (scalarBinding TypeInt64 loInt))
            <> StmtLeaf (GoAssign hiVar (scalarBinding TypeInt64 hiInt))
            <> StmtLeaf (GoForRange hdr loopStmts)
        , nextId = rStep.nextId
        }
    Branches branches def ->
      let
        resultName = "__st_branch" <> show nextId
        fallback = generate translate outerRetGo context locals (nextId + 1) def
        addBranch acc (Tuple condition body) =
          let test = pureValue acc.nextId condition
              action = generate translate outerRetGo context locals test.nextId body
              statements = flattenStmts test.stmts <> [ GoIfElse
                (coerceGoExpr codegenStateRef modNameStr test.expr test.exprType TypeBool)
                (flattenStmts action.stmts <> [ GoMutate resultName (boxed action) ]) acc.statements ]
          in { statements, nextId: action.nextId }
        result = foldl addBranch
          { statements: flattenStmts fallback.stmts <> [ GoMutate resultName (boxed fallback) ], nextId: fallback.nextId }
          (Array.reverse branches)
      in { stmts: StmtLeaf (rawGo ("var " <> resultName <> " gopurs_runtime.Value")) <> StmtLeaf (GoBlock result.statements)
         , expr: GoVar resultName, exprType: TypeValue, nextId: result.nextId }

scalarBinding :: GoType -> GoExpr -> GoExpr
scalarBinding TypeInt64 value = GoCall (GoVar "int64") [ value ]
scalarBinding TypeFloat64 value = GoCall (GoVar "float64") [ value ]
scalarBinding TypeUint32 value = GoCall (GoVar "uint32") [ value ]
scalarBinding _ value = value

arrayElemOf :: GoType -> GoType
arrayElemOf (TypeNativeArray inner) = inner
arrayElemOf _ = TypeValue

hasGenericGoParam :: GoType -> Boolean
hasGenericGoParam = case _ of
  TypeGenericParam _ -> true
  TypeRecord fields -> Array.any (hasGenericGoParam <<< snd) fields
  TypeStructPointer { typeArgs } -> Array.any hasGenericGoParam typeArgs
  TypePointer inner -> hasGenericGoParam inner
  TypeNativeArray inner -> hasGenericGoParam inner
  TypeFunc args ret -> hasGenericGoParam ret || Array.any hasGenericGoParam args
  TypeResults results -> Array.any hasGenericGoParam results
  TypeStructValue _ fields -> Array.any hasGenericGoParam fields
  TypeChurchSum variants slots -> Array.any (hasGenericGoParam <<< snd) variants || Array.any hasGenericGoParam slots
  _ -> false

isConcreteSliceElem :: GoType -> Boolean
isConcreteSliceElem = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeString -> true
  TypeBool -> true
  TypeRecord fields -> not (Array.any (hasGenericGoParam <<< snd) fields)
  TypeStructPointer sp -> not (Array.any hasGenericGoParam sp.typeArgs)
  TypeNativeArray inner -> not (hasGenericGoParam inner)
  _ -> false

extractSTArrayElemExprType :: ExprType -> Maybe ExprType
extractSTArrayElemExprType = case _ of
  ADT "Control.Monad.ST.Internal.ST" _ [ _, inner ] -> extractSTArrayElemExprType inner
  CF.TypeApp (ADT "Control.Monad.ST.Internal.ST" _ [ _ ]) [ inner ] -> extractSTArrayElemExprType inner
  CF.TypeApp (ADT "Control.Monad.ST.Internal.ST" _ []) [ _, inner ] -> extractSTArrayElemExprType inner
  ADT "Data.Array.ST.STArray" _ [ _, elem ] -> Just elem
  CF.TypeApp (ADT "Data.Array.ST.STArray" _ [ _ ]) [ elem ] -> Just elem
  CF.TypeApp (ADT "Data.Array.ST.STArray" _ []) [ _, elem ] -> Just elem
  ForAll _ inner -> extractSTArrayElemExprType inner
  ConstrainedType _ inner -> extractSTArrayElemExprType inner
  _ -> Nothing

inferArrayElemType :: ExprContext -> Maybe GoType -> Level -> ExprType -> Plan -> GoType
inferArrayElemType context@{ metadata, modNameStr } outerRetGo targetLvl arrExprTy body =
  let
    toConcrete ty =
      let gt = goTypeOf metadata modNameStr ty
      in if isConcreteSliceElem gt then Just gt else Nothing
    fromDecl = extractSTArrayElemExprType arrExprTy >>= toConcrete
    fromOuterReturn =
      if planReturnsFreeze targetLvl body then
        case outerRetGo of
          Just (TypeNativeArray inner) | isConcreteSliceElem inner -> Just inner
          _ -> Nothing
      else Nothing
  in case fromDecl of
    Just gt -> gt
    Nothing -> case fromOuterReturn of
      Just gt -> gt
      Nothing ->
        let
          writeExprs = collectArrayWrites targetLvl body
          writeTypes = Array.mapMaybe (inferExprGoType context) writeExprs
        in case Array.head writeTypes of
          Just first | Array.length writeTypes == Array.length writeExprs && Array.all (_ == first) writeTypes && isConcreteSliceElem first ->
            first
          _ -> TypeValue

planReturnsFreeze :: Level -> Plan -> Boolean
planReturnsFreeze target = go Map.empty
  where
  go frozenVars = case _ of
    Freeze l _ -> l == target
    Pure e -> case unwrapTcoExpr e of
      Local _ l -> Map.member l frozenVars
      _ -> false
    Bind _ lvl (Freeze l _) body ->
      go (if l == target then Map.insert lvl true frozenVars else frozenVars) body
    Bind _ _ _ body -> go frozenVars body
    LetValue _ _ _ body -> go frozenVars body
    NewRef _ _ body -> go frozenVars body
    NewArray _ _ body -> go frozenVars body
    ThawArray _ _ _ _ body -> go frozenVars body
    Branches bs def -> any (\(Tuple _ b) -> go frozenVars b) bs || go frozenVars def
    _ -> false

inferExprGoType :: ExprContext -> TcoExpr -> Maybe GoType
inferExprGoType context@{ metadata, modNameStr } expr =
  let
    toConcrete ty = case ty of
      Any -> Nothing
      _ ->
        let gt = goTypeOf metadata modNameStr ty
        in if isConcreteSliceElem gt then Just gt else Nothing
  in case toConcrete (getExprType expr) of
    Just gt -> Just gt
    Nothing -> case unwrapTcoExpr expr of
      Lit (LitInt _) -> Just TypeInt64
      Lit (LitNumber _) -> Just TypeFloat64
      Lit (LitBoolean _) -> Just TypeBool
      Lit (LitString _) -> Just TypeString
      Local ident lvl ->
        case Map.lookup (localId ident lvl) context.bound of
          Just { goType } | isConcreteSliceElem goType -> Just goType
          _ -> Map.lookup (localId ident lvl) context.localExprTypes >>= toConcrete
      _ -> Nothing

collectArrayWrites :: Level -> Plan -> Array TcoExpr
collectArrayWrites target = go
  where
  go = case _ of
    Push l e | l == target -> [ e ]
    ArrayPoke l _ e | l == target -> [ e ]
    ArrayPartialPoke l _ e | l == target -> [ e ]
    Bind _ _ a b -> go a <> go b
    LetValue _ _ _ b -> go b
    NewRef _ _ b -> go b
    NewArray _ _ b -> go b
    ThawArray _ _ _ _ b -> go b
    While c b -> go c <> go b
    For _ _ _ _ b -> go b
    Branches bs def -> Array.concatMap (\(Tuple _ b) -> go b) bs <> go def
    _ -> []

planMutatesArray :: Level -> Plan -> Boolean
planMutatesArray target = go
  where
  go = case _ of
    Push l _ -> l == target
    ArrayPoke l _ _ -> l == target
    ArrayPartialPoke l _ _ -> l == target
    Bind _ _ a b -> go a || go b
    LetValue _ _ _ b -> go b
    NewRef _ _ b -> go b
    NewArray _ _ b -> go b
    ThawArray _ _ _ _ b -> go b
    While c b -> go c || go b
    For _ _ _ _ b -> go b
    Branches bs def -> any (\(Tuple _ b) -> go b) bs || go def
    _ -> false

planPushesTo :: Level -> Plan -> Boolean
planPushesTo target = go
  where
  go = case _ of
    Push l _ -> l == target
    Bind _ _ a b -> go a || go b
    LetValue _ _ _ b -> go b
    NewRef _ _ b -> go b
    NewArray _ _ b -> go b
    ThawArray _ _ _ _ b -> go b
    While c b -> go c || go b
    For _ _ _ _ b -> go b
    Branches bs def -> any (\(Tuple _ b) -> go b) bs || go def
    _ -> false

planFreezesArray :: Level -> Plan -> Boolean
planFreezesArray target = go
  where
  go = case _ of
    Freeze l _ -> l == target
    Bind _ _ a b -> go a || go b
    LetValue _ _ _ b -> go b
    NewRef _ _ b -> go b
    NewArray _ _ b -> go b
    ThawArray _ _ _ _ b -> go b
    While c b -> go c || go b
    For _ _ _ _ b -> go b
    Branches bs def -> any (\(Tuple _ b) -> go b) bs || go def
    _ -> false

-- Conservative check: returns true if `target` can ever be mutated AFTER a
-- `Freeze target _` (either sequentially in a `Bind`, or across iterations of
-- an enclosing `While`/`For` loop that both freezes and mutates `target`).
planMutatesAfterFreeze :: Level -> Plan -> Boolean
planMutatesAfterFreeze target = go
  where
  go = case _ of
    Bind _ _ a b ->
      go a || go b || (planFreezesArray target a && planMutatesArray target b)
    LetValue _ _ _ b -> go b
    NewRef _ _ b -> go b
    NewArray _ _ b -> go b
    ThawArray _ _ _ _ b -> go b
    While c b ->
      go c || go b || ((planFreezesArray target c || planFreezesArray target b) && (planMutatesArray target c || planMutatesArray target b))
    For _ _ _ _ b ->
      go b || (planFreezesArray target b && planMutatesArray target b)
    Branches bs def -> any (\(Tuple _ b) -> go b) bs || go def
    _ -> false

data CapHint
  = CapForDiff TcoExpr TcoExpr
  | CapSumLens (Array TcoExpr)

-- Infer a safe, memory-bounded initial capacity hint for `NewArray` when its
-- body immediately populates the slice via a counted `For lo hi` with an
-- unconditional push or a `While` loop bounded by `Array.length` of existing
-- arrays already in scope at `NewArray`.
inferInitialCapacity :: Level -> Plan -> Maybe CapHint
inferInitialCapacity arrLvl = go (Set.singleton arrLvl) Map.empty Set.empty
  where
  usesAny :: Set.Set Level -> TcoExpr -> Boolean
  usesAny forbidden (TcoExpr _ syn) = case syn of
    Local _ l -> Set.member l forbidden
    _ -> Syn.anySyntaxChild (usesAny forbidden) syn

  isArrayLenExpr :: TcoExpr -> Boolean
  isArrayLenExpr e = case unwrapTcoExpr e of
    PrimOp (Op1 OpArrayLength _) -> true
    _ -> case arguments "Data.Array" "length" e of
      Just [ _ ] -> true
      _ -> false

  isZeroIntExpr :: TcoExpr -> Boolean
  isZeroIntExpr e = case unwrapTcoExpr e of
    Lit (LitInt 0) -> true
    _ -> false

  unconditionallyPushes :: Plan -> Boolean
  unconditionallyPushes = case _ of
    Push l _ -> l == arrLvl
    Bind _ _ a b -> unconditionallyPushes a || unconditionallyPushes b
    LetValue _ _ _ b -> unconditionallyPushes b
    NewRef _ _ b -> unconditionallyPushes b
    NewArray _ _ b -> unconditionallyPushes b
    ThawArray _ _ _ _ b -> unconditionallyPushes b
    _ -> false

  matchWhileCond :: Map.Map Level TcoExpr -> Set.Set Level -> Plan -> Maybe (Array TcoExpr)
  matchWhileCond lenMap zeroRefs = walkCond Map.empty
    where
    walkCond readMap = case _ of
      Bind _ vLvl (ReadRef refLvl) rest -> walkCond (Map.insert vLvl refLvl readMap) rest
      LetValue _ _ _ rest -> walkCond readMap rest
      Pure condExpr -> extractBounds readMap condExpr
      _ -> Nothing

    extractBounds readMap e = case unwrapTcoExpr e of
      PrimOp (Op2 OpBooleanOr c1 c2) -> do
        l1 <- matchRefLtLen readMap c1
        l2 <- matchRefLtLen readMap c2
        pure [ l1, l2 ]
      _ -> map (\l -> [ l ]) (matchRefLtLen readMap e)

    matchRefLtLen readMap e = case unwrapTcoExpr e of
      PrimOp (Op2 (OpIntOrd OpLt) lhs rhs) -> do
        rLvl <- case unwrapTcoExpr lhs of
          Local _ vLvl -> Map.lookup vLvl readMap
          _ -> Nothing
        guard (Set.member rLvl zeroRefs)
        case unwrapTcoExpr rhs of
          Local _ lenLvl -> Map.lookup lenLvl lenMap
          _ -> Nothing
      _ -> Nothing

  go :: Set.Set Level -> Map.Map Level TcoExpr -> Set.Set Level -> Plan -> Maybe CapHint
  go boundInside lenMap zeroRefs = case _ of
    LetValue _ lvl rhs rest ->
      let
        lenMap' =
          if isArrayLenExpr rhs && not (usesAny boundInside rhs) then Map.insert lvl rhs lenMap
          else lenMap
      in go (Set.insert lvl boundInside) lenMap' zeroRefs rest
    NewRef lvl initVal rest ->
      let
        zeroRefs' = if isZeroIntExpr initVal then Set.insert lvl zeroRefs else zeroRefs
      in go (Set.insert lvl boundInside) lenMap zeroRefs' rest
    Bind _ _ (For lo hi _ _ step) _ ->
      if not (usesAny boundInside lo) && not (usesAny boundInside hi) && unconditionallyPushes step then
        Just (CapForDiff lo hi)
      else Nothing
    For lo hi _ _ step ->
      if not (usesAny boundInside lo) && not (usesAny boundInside hi) && unconditionallyPushes step then
        Just (CapForDiff lo hi)
      else Nothing
    Bind _ _ (While cond loopBody) _ ->
      if planPushesTo arrLvl loopBody then
        CapSumLens <$> matchWhileCond lenMap zeroRefs cond
      else Nothing
    While cond loopBody ->
      if planPushesTo arrLvl loopBody then
        CapSumLens <$> matchWhileCond lenMap zeroRefs cond
      else Nothing
    _ -> Nothing
