module Gopurs.Opt.Fusion.ArrayTraverseConst
  ( analyzeLocalConstDicts
  , emit
  , emitLet
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (any, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (coerceGoExpr)
import Gopurs.Ast.Walk (allGoExprChildren, containsIdent)
import Gopurs.Cache.LookupTable as LookupTable
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments (applyBoxed)
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, bindParameters, childContext, flattenStmts)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator2(..), BackendOperatorNum(..), BackendSyntax(..), Level)
import PureScript.Backend.Optimizer.Syntax as Syn

-- | Strip transparent `Typed` and `TypeApp` wrappers for structural matching.
unwrapSyntax :: TcoExpr -> BackendSyntax TcoExpr
unwrapSyntax (TcoExpr _ syn) = case syn of
  Typed _ inner -> unwrapSyntax inner
  Syn.TypeApp inner _ -> unwrapSyntax inner
  other -> other

-- | Exact associative pure monoids whose `traverse` over a constant functor
-- | (`map _ x = x`, `pure _ = zero`, `apply = op`) is semantically identical
-- | to a strict left-to-right fold over the input array.
data ConstMonoid
  = MonoidIntAdd
  | MonoidIntBitAnd
  | MonoidIntBitOr
  | MonoidIntBitXor
  | MonoidBoolAnd
  | MonoidBoolOr

type ConstTraversal =
  { indexed :: Boolean
  , monoid :: ConstMonoid
  , callback :: TcoExpr
  , input :: TcoExpr
  }

-- | Collect pure top-level dictionary bindings (`Functor` / `Apply` / `Applicative`
-- | records or constructors) defined in the current module so constant-functor
-- | traversals resolve local dictionaries identically on both Haskell `purs` and `mu`.
analyzeLocalConstDicts :: forall r. Array { bindings :: Array (Tuple Ident TcoExpr) | r } -> Map String TcoExpr
analyzeLocalConstDicts groups =
  foldl
    ( \acc (Tuple (Ident name) val) ->
        if isPureDictBinding val then Map.insert name val acc else acc
    )
    Map.empty
    (Array.concatMap _.bindings groups)

-- | Peel leading pure dictionary `Let` bindings (`Apply` / `Applicative` / `Functor`)
-- | that are only consumed by an adjacent constant-functor array traversal,
-- | lowering the entire dictionary construction + traversal into a zero-allocation
-- | strict left-to-right fold loop.
emitLet :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitLet translate context nextId _ lvl binding body = do
  guard (isPureDictBinding binding)
  let
    peeled = collectDictLets (Map.singleton lvl binding) body
    peeledLevels = Map.keys peeled.env
  traversal <- recognizeCall context.modNameStr context.metadata context.localConstDicts peeled.env peeled.body
  guard (not (usesAnyLevel peeledLevels traversal.callback))
  guard (not (usesAnyLevel peeledLevels traversal.input))
  pure (emitFold translate context nextId traversal)

-- | Direct recognition at a call site when no enclosing dictionary `Let` is present.
emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId fn args = do
  traversal <- recognizeApp context.modNameStr context.metadata context.localConstDicts Map.empty fn args
  pure (emitFold translate context nextId traversal)

isPureDictBinding :: TcoExpr -> Boolean
isPureDictBinding expr = case unwrapSyntax expr of
  CtorSaturated (Qualified (Just (ModuleName m)) (Ident c)) _ _ _ _ ->
    (m == "Control.Apply" && (c == "Apply" || c == "Apply$Dict"))
      || (m == "Control.Applicative" && (c == "Applicative" || c == "Applicative$Dict"))
      || (m == "Data.Functor" && (c == "Functor" || c == "Functor$Dict"))
  Lit (LitRecord _) -> true
  _ -> false

collectDictLets :: Map Level TcoExpr -> TcoExpr -> { env :: Map Level TcoExpr, body :: TcoExpr }
collectDictLets env expr = case unwrapSyntax expr of
  Let _ lvl val inner | isPureDictBinding val ->
    collectDictLets (Map.insert lvl val env) inner
  _ -> { env, body: expr }

usesAnyLevel :: Set Level -> TcoExpr -> Boolean
usesAnyLevel targets = go
  where
  go (TcoExpr _ syn) = case syn of
    Local _ lvl -> Set.member lvl targets
    Typed _ inner -> go inner
    Let _ lvl val body -> go val || (if Set.member lvl targets then false else go body)
    LetRec lvl binds body ->
      if Set.member lvl targets then false
      else any (go <<< snd) binds || go body
    Abs params body ->
      if any (\(Tuple _ lvl) -> Set.member lvl targets) params then false
      else go body
    UncurriedAbs params body ->
      if any (\(Tuple _ lvl) -> Set.member lvl targets) params then false
      else go body
    UncurriedEffectAbs params body ->
      if any (\(Tuple _ lvl) -> Set.member lvl targets) params then false
      else go body
    EffectBind _ lvl val body -> go val || (if Set.member lvl targets then false else go body)
    other -> any go other

isSameModule :: String -> Maybe ModuleName -> Boolean
isSameModule modNameStr = case _ of
  Nothing -> true
  Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m == modNameStr

resolveDict :: String -> Map String TcoExpr -> Map Level TcoExpr -> TcoExpr -> TcoExpr
resolveDict modNameStr localDicts env expr = case unwrapSyntax expr of
  Local _ lvl -> case Map.lookup lvl env of
    Just bound -> resolveDict modNameStr localDicts (Map.delete lvl env) bound
    Nothing -> expr
  Var (Qualified mbMod (Ident name)) | isSameModule modNameStr mbMod ->
    case Map.lookup name localDicts of
      Just bound -> resolveDict modNameStr (Map.delete name localDicts) env bound
      Nothing -> expr
  _ -> expr

recognizeCall :: String -> CodegenMetadata -> Map String TcoExpr -> Map Level TcoExpr -> TcoExpr -> Maybe ConstTraversal
recognizeCall modNameStr metadata localDicts env expr =
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  in
    if Array.null args then Nothing
    else recognizeApp modNameStr metadata localDicts env fn args

isTraverseField :: BackendAccessor -> Boolean
isTraverseField = case _ of
  GetProp "traverse" -> true
  GetCtorField _ _ _ (Ident c) field idx ->
    field == "traverse" || ((c == "Traversable" || c == "Traversable$Dict") && idx == 3)
  _ -> false

isTraverseWithIndexField :: BackendAccessor -> Boolean
isTraverseWithIndexField = case _ of
  GetProp "traverseWithIndex" -> true
  GetCtorField _ _ _ (Ident c) field idx ->
    field == "traverseWithIndex" || ((c == "TraversableWithIndex" || c == "TraversableWithIndex$Dict") && idx == 3)
  _ -> false

recognizeApp :: String -> CodegenMetadata -> Map String TcoExpr -> Map Level TcoExpr -> TcoExpr -> Array TcoExpr -> Maybe ConstTraversal
recognizeApp modNameStr metadata localDicts env fn args = case unwrapSyntax fn of
  Accessor dictionary acc | isTraverseField acc -> do
    guard (isNamed "Data.Traversable" "traversableArray" dictionary)
    guard (Array.length args == 3)
    appDict <- Array.index args 0
    callback <- Array.index args 1
    input <- Array.index args 2
    monoid <- matchConstApplicative modNameStr metadata localDicts env appDict
    pure { indexed: false, monoid, callback, input }
  Accessor dictionary acc | isTraverseWithIndexField acc -> do
    guard (isNamed "Data.TraversableWithIndex" "traversableWithIndexArray" dictionary)
    guard (Array.length args == 3)
    appDict <- Array.index args 0
    callback <- Array.index args 1
    input <- Array.index args 2
    monoid <- matchConstApplicative modNameStr metadata localDicts env appDict
    pure { indexed: true, monoid, callback, input }
  _ -> do
    { mbMod, name } <- qualifiedTarget fn
    if mbMod == Just (ModuleName "Data.Traversable") && name == "traverseArrayImpl" then do
      guard (Array.length args == 6)
      applyFn <- Array.index args 0
      mapFn <- Array.index args 1
      pureFn <- Array.index args 2
      appendFn <- Array.index args 3
      callback <- Array.index args 4
      input <- Array.index args 5
      guard (isArrayAppend appendFn)
      guard (isConstMapFn mapFn)
      monoid <- matchMonoidOps applyFn pureFn
      pure { indexed: false, monoid, callback, input }
    else do
      let indexed = mbMod == Just (ModuleName "Data.TraversableWithIndex")
      guard (if indexed then name == "traverseWithIndexDefault" || name == "traverseWithIndex"
        else mbMod == Just (ModuleName "Data.Traversable") && name == "traverse")
      guard (Array.length args == 4)
      dictionary <- Array.index args 0
      appDict <- Array.index args 1
      callback <- Array.index args 2
      input <- Array.index args 3
      guard (if indexed then isNamed "Data.TraversableWithIndex" "traversableWithIndexArray" dictionary
        else isNamed "Data.Traversable" "traversableArray" dictionary)
      monoid <- matchConstApplicative modNameStr metadata localDicts env appDict
      pure { indexed, monoid, callback, input }

isNamed :: String -> String -> TcoExpr -> Boolean
isNamed mod name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName mod) && target.name == name
  Nothing -> false

isArrayAppend :: TcoExpr -> Boolean
isArrayAppend expr =
  isNamed "Data.Semigroup" "concatArray" expr
    || let
         Tuple fn spine = collectGoSpine expr
         args = getGoSpineArgs spine
       in isNamed "Data.Semigroup" "append" fn && case args of
         [ dict ] -> isNamed "Data.Semigroup" "semigroupArray" dict
         _ -> false

matchConstApplicative :: String -> CodegenMetadata -> Map String TcoExpr -> Map Level TcoExpr -> TcoExpr -> Maybe ConstMonoid
matchConstApplicative modNameStr metadata localDicts env0 rawDict = do
  let peeled = collectDictLets env0 rawDict
  { apply0Thunk, pureFn } <- extractApplicativeFields (resolveDict modNameStr localDicts peeled.env peeled.body)
  applyDict <- extractThunkBody apply0Thunk
  let peeledApply = collectDictLets peeled.env applyDict
  { functor0Thunk, applyFn } <- extractApplyFields (resolveDict modNameStr localDicts peeledApply.env peeledApply.body)
  functorDict <- extractThunkBody functor0Thunk
  let peeledFunc = collectDictLets peeledApply.env functorDict
  guard (isConstFunctor modNameStr metadata localDicts peeledFunc.env (resolveDict modNameStr localDicts peeledFunc.env peeledFunc.body))
  matchMonoidOps applyFn pureFn

extractApplicativeFields :: TcoExpr -> Maybe { apply0Thunk :: TcoExpr, pureFn :: TcoExpr }
extractApplicativeFields expr = case unwrapSyntax expr of
  CtorSaturated (Qualified (Just (ModuleName "Control.Applicative")) (Ident c)) _ _ _ fields
    | c == "Applicative" || c == "Applicative$Dict" ->
        case map snd fields of
          [ apply0Thunk, pureFn ] -> Just { apply0Thunk, pureFn }
          _ -> Nothing
  Lit (LitRecord props) -> do
    apply0Thunk <- findProp "Apply0" props
    pureFn <- findProp "pure" props
    pure { apply0Thunk, pureFn }
  _ -> Nothing

extractApplyFields :: TcoExpr -> Maybe { functor0Thunk :: TcoExpr, applyFn :: TcoExpr }
extractApplyFields expr = case unwrapSyntax expr of
  CtorSaturated (Qualified (Just (ModuleName "Control.Apply")) (Ident c)) _ _ _ fields
    | c == "Apply" || c == "Apply$Dict" ->
        case map snd fields of
          [ functor0Thunk, applyFn ] -> Just { functor0Thunk, applyFn }
          _ -> Nothing
  Lit (LitRecord props) -> do
    functor0Thunk <- findProp "Functor0" props
    applyFn <- findProp "apply" props
    pure { functor0Thunk, applyFn }
  _ -> Nothing

findProp :: String -> Array (Prop TcoExpr) -> Maybe TcoExpr
findProp name = Array.findMap (\(Prop k v) -> if k == name then Just v else Nothing)

extractThunkBody :: TcoExpr -> Maybe TcoExpr
extractThunkBody expr = case unwrapSyntax expr of
  Abs params body ->
    let grouped = collectCurriedAbs params body
    in if NEA.length grouped.args == 1 then Just grouped.body else Nothing
  UncurriedAbs [ _ ] body -> Just body
  _ -> Nothing

-- | A `Functor` dictionary is a constant functor (`map _ x = x`) when:
-- | 1. Its `map` method is visibly `\ _ x -> x`, or
-- | 2. It is `Data.Const.functorConst`, or
-- | 3. Its polymorphic TAST signature is unconstrained `forall a. Functor (\b -> a)`
-- |    (a phantom type lambda returning a quantified variable, where parametricity
-- |    forces `map _ x = x`).
isConstFunctor :: String -> CodegenMetadata -> Map String TcoExpr -> Map Level TcoExpr -> TcoExpr -> Boolean
isConstFunctor modNameStr metadata localDicts env expr = case unwrapSyntax expr of
  CtorSaturated (Qualified (Just (ModuleName "Data.Functor")) (Ident c)) _ _ _ [ Tuple _ mapFn ]
    | c == "Functor" || c == "Functor$Dict" ->
        isConstMapFn mapFn
  Lit (LitRecord props) -> case findProp "map" props of
    Just mapFn -> isConstMapFn mapFn
    Nothing -> false
  Var (Qualified mbMod (Ident name)) ->
    let
      resolvedMod = case mbMod of
        Just (ModuleName m) -> m
        Nothing -> modNameStr
      fromLocal =
        if isSameModule modNameStr mbMod then
          case Map.lookup name localDicts of
            Just bound -> isConstFunctor modNameStr metadata (Map.delete name localDicts) env bound
            Nothing -> false
        else
          false
    in
      (resolvedMod == "Data.Const" && name == "functorConst")
        || fromLocal
        || case LookupTable.lookup (resolvedMod <> "." <> name) metadata.globalTypes of
            Just ty -> isParametricConstFunctorType ty
            Nothing -> false
  Local _ lvl -> case Map.lookup lvl env of
    Just bound -> isConstFunctor modNameStr metadata localDicts (Map.delete lvl env) bound
    Nothing -> false
  _ -> false

isParametricConstFunctorType :: ExprType -> Boolean
isParametricConstFunctorType = go []
  where
  go vars = case _ of
    ForAll vs body -> go (vars <> vs) body
    ADT name _ [ TypeLam [ phantom ] (TypeVar payload) ]
      | name == "Data.Functor.Functor" || name == "Data.Functor.Functor$Dict" ->
          phantom /= payload && Array.elem payload vars
    _ -> false

isConstMapFn :: TcoExpr -> Boolean
isConstMapFn expr = case extractTwoArgs expr of
  Just { arg1Lvl, body } -> case unwrapTcoExpr body of
    Local _ lvl -> lvl == arg1Lvl
    _ -> false
  Nothing -> false

extractOneArg :: TcoExpr -> Maybe { argLvl :: Level, body :: TcoExpr }
extractOneArg expr = case unwrapSyntax expr of
  Abs params body ->
    let grouped = collectCurriedAbs params body
    in case NEA.toArray grouped.args of
      [ Tuple _ argLvl ] -> Just { argLvl, body: grouped.body }
      _ -> Nothing
  UncurriedAbs [ Tuple _ argLvl ] body -> Just { argLvl, body }
  _ -> Nothing

extractTwoArgs :: TcoExpr -> Maybe { arg0Lvl :: Level, arg1Lvl :: Level, body :: TcoExpr }
extractTwoArgs expr = case unwrapSyntax expr of
  Abs params body ->
    let grouped = collectCurriedAbs params body
    in case NEA.toArray grouped.args of
      [ Tuple _ arg0Lvl, Tuple _ arg1Lvl ] -> Just { arg0Lvl, arg1Lvl, body: grouped.body }
      _ -> Nothing
  UncurriedAbs [ Tuple _ arg0Lvl, Tuple _ arg1Lvl ] body -> Just { arg0Lvl, arg1Lvl, body }
  _ -> Nothing

matchMonoidOps :: TcoExpr -> TcoExpr -> Maybe ConstMonoid
matchMonoidOps applyFn pureFn = do
  { arg0Lvl, arg1Lvl, body: applyBody } <- extractTwoArgs applyFn
  { body: pureBody } <- extractOneArg pureFn
  let
    isArg lvl e = case unwrapSyntax e of
      Local _ l -> l == lvl
      _ -> false
  case unwrapSyntax applyBody, unwrapSyntax pureBody of
    PrimOp (Op2 (OpIntNum OpAdd) l r), Lit (LitInt 0)
      | isArg arg0Lvl l && isArg arg1Lvl r -> Just MonoidIntAdd
    PrimOp (Op2 OpIntBitAnd l r), Lit (LitInt (-1))
      | isArg arg0Lvl l && isArg arg1Lvl r -> Just MonoidIntBitAnd
    PrimOp (Op2 OpIntBitOr l r), Lit (LitInt 0)
      | isArg arg0Lvl l && isArg arg1Lvl r -> Just MonoidIntBitOr
    PrimOp (Op2 OpIntBitXor l r), Lit (LitInt 0)
      | isArg arg0Lvl l && isArg arg1Lvl r -> Just MonoidIntBitXor
    PrimOp (Op2 OpBooleanAnd l r), Lit (LitBoolean true)
      | isArg arg0Lvl l && isArg arg1Lvl r -> Just MonoidBoolAnd
    PrimOp (Op2 OpBooleanOr l r), Lit (LitBoolean false)
      | isArg arg0Lvl l && isArg arg1Lvl r -> Just MonoidBoolOr
    _, _ -> Nothing

monoidGoType :: ConstMonoid -> GoType
monoidGoType = case _ of
  MonoidBoolAnd -> TypeBool
  MonoidBoolOr -> TypeBool
  _ -> TypeInt64

monoidExprType :: ConstMonoid -> ExprType
monoidExprType = case _ of
  MonoidBoolAnd -> Boolean
  MonoidBoolOr -> Boolean
  _ -> Int

monoidAccIsInt32 :: ConstMonoid -> Boolean
monoidAccIsInt32 = case _ of
  MonoidIntAdd -> true
  MonoidIntBitAnd -> true
  MonoidIntBitOr -> true
  MonoidIntBitXor -> true
  MonoidBoolAnd -> false
  MonoidBoolOr -> false

monoidIdentityExpr :: ConstMonoid -> GoExpr
monoidIdentityExpr = case _ of
  MonoidIntAdd -> GoCall (GoVar "int32") [ GoInt 0 ]
  MonoidIntBitAnd -> GoCall (GoVar "int32") [ GoInt (-1) ]
  MonoidIntBitOr -> GoCall (GoVar "int32") [ GoInt 0 ]
  MonoidIntBitXor -> GoCall (GoVar "int32") [ GoInt 0 ]
  MonoidBoolAnd -> rawGo "true"
  MonoidBoolOr -> rawGo "false"

monoidCombineExpr :: ConstMonoid -> GoExpr -> GoExpr -> GoExpr
monoidCombineExpr op acc val = case op of
  MonoidIntAdd -> GoBinOp "+" acc (GoCall (GoVar "int32") [ val ])
  MonoidIntBitAnd -> GoBinOp "&" acc (GoCall (GoVar "int32") [ val ])
  MonoidIntBitOr -> GoBinOp "|" acc (GoCall (GoVar "int32") [ val ])
  MonoidIntBitXor -> GoBinOp "^" acc (GoCall (GoVar "int32") [ val ])
  MonoidBoolAnd -> GoBinOp "&&" acc val
  MonoidBoolOr -> GoBinOp "||" acc val

emitFold :: TranslateExpr -> ExprContext -> Int -> ConstTraversal -> ExprResult
emitFold translate context@{ codegenStateRef, modNameStr } nextId { indexed, monoid, callback, input } =
  let
    resGoType = monoidGoType monoid
    resExprType = monoidExprType monoid
    inputRes = translate (childContext context Nothing) nextId input
    suffix = show inputRes.nextId
    valuesName = "traverseConst_values_" <> suffix
    accName = "traverseConst_acc_" <> suffix
    indexName = "traverseConst_index_" <> suffix
    valueName = "traverseConst_value_" <> suffix
    stepName = "traverseConst_step_" <> suffix
    inputIsInt = getExprType input == Array Int
    source = case inputRes.exprType of
      TypeNativeArray elemTy -> { expr: inputRes.expr, elementType: elemTy }
      _ | inputIsInt ->
        { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ inputRes.expr ]
        , elementType: TypeInt64
        }
      _ ->
        { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ inputRes.expr ]
        , elementType: TypeValue
        }
    expectedArity = if indexed then 2 else 1
    inlineAbs = case unwrapTcoExpr callback of
      Abs params body ->
        let grouped = collectCurriedAbs params body
        in if NEA.length grouped.args == expectedArity then Just (Tuple (NEA.toArray grouped.args) grouped.body) else Nothing
      UncurriedAbs params body | Array.length params == expectedArity ->
        Just (Tuple params body)
      _ -> Nothing
    loopData = case inlineAbs of
      Just (Tuple params body) ->
        let
          paramNames = map (\(Tuple mbId lvl) -> localId mbId lvl) params
          paramTypes = if indexed then [ TypeInt64, source.elementType ] else [ source.elementType ]
          elemParamName = fromMaybe "_" (Array.index paramNames (if indexed then 1 else 0))
          loopCtx = (childContext context (Just resExprType))
            { bound = bindParameters (Array.zip paramNames paramTypes) context.bound
            , mbExpectedGoType = Just resGoType
            }
          bodyRes = translate loopCtx (inputRes.nextId + 1) body
          stepVal = coerceGoExpr codegenStateRef modNameStr bodyRes.expr bodyRes.exprType resGoType
          bodyStmtsFlat = flattenStmts bodyRes.stmts
          borrowElemPtr = case source.elementType of
            TypeRecord _ ->
              elemParamName /= "_"
                && Array.all (onlyFieldReadsOf elemParamName) bodyStmtsFlat
                && onlyFieldReadsOf elemParamName stepVal
            _ -> false
          elemInit =
            if borrowElemPtr then
              GoPrefixOp "&" (GoIndex (GoVar valuesName) (GoVar indexName))
            else
              GoVar valueName
          paramBindings =
            if indexed then
              [ GoAssign (fromMaybe "_" (Array.index paramNames 0)) (GoCall (GoVar "int64") [ GoVar indexName ])
              , GoAssign elemParamName elemInit
              ]
            else
              [ GoAssign elemParamName elemInit ]
          stepStmts = paramBindings <> bodyStmtsFlat <> combineStmts monoid accName stepName stepVal
        in
          { preStmts: StmtEmpty, loopStmts: stepStmts, indexOnly: borrowElemPtr, nextId: bodyRes.nextId }
      Nothing ->
        let
          cbRes = translate (childContext context Nothing) (inputRes.nextId + 1) callback
          cbName = "traverseConst_cb_" <> suffix
          cbParamTy = case cbRes.exprType of
            TypeFunc fArgs _ -> fromMaybe TypeValue (Array.index fArgs (if indexed then 1 else 0))
            _ -> TypeValue
          cbRetTy = case cbRes.exprType of
            TypeFunc _ r -> r
            _ -> TypeValue
          argVal = coerceGoExpr codegenStateRef modNameStr (GoVar valueName) source.elementType cbParamTy
          idxExpr = GoCall (GoVar "int64") [ GoVar indexName ]
          callExpr = case cbRes.exprType of
            TypeFunc _ _ -> GoCall (GoVar cbName) (if indexed then [ idxExpr, argVal ] else [ argVal ])
            _ -> applyBoxed (GoVar cbName)
              (if indexed then [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ idxExpr ], argVal ] else [ argVal ])
          stepVal = coerceGoExpr codegenStateRef modNameStr callExpr cbRetTy resGoType
          pre = cbRes.stmts <> StmtLeaf (GoAssign cbName cbRes.expr) <> StmtLeaf (GoMutate "_" (GoVar cbName))
        in
          { preStmts: pre, loopStmts: combineStmts monoid accName stepName stepVal, indexOnly: false, nextId: cbRes.nextId }
    rangeHeader =
      if loopData.indexOnly then indexName <> " := range " <> valuesName
      else (if indexed then indexName else "_") <> ", " <> valueName <> " := range " <> valuesName
    loopBody =
      [ GoAssign valuesName source.expr
      , GoAssign accName (monoidIdentityExpr monoid)
      , GoForRange rangeHeader loopData.loopStmts
      ]
    retAccExpr =
      if monoidAccIsInt32 monoid then GoCall (GoVar "int64") [ GoVar accName ]
      else GoVar accName
  in
    { stmts: inputRes.stmts <> loopData.preStmts
    , expr: GoCall (GoFuncLit [] loopBody retAccExpr resGoType) []
    , exprType: resGoType
    , nextId: loopData.nextId + 1
    }

-- | For boolean monoids, bind the per-element result before `&&`/`||` so Go's
-- | short-circuiting never skips evaluating later elements' callbacks.
combineStmts :: ConstMonoid -> String -> String -> GoExpr -> Array GoExpr
combineStmts monoid accName stepName stepVal = case monoid of
  MonoidBoolAnd ->
    [ GoAssign stepName stepVal
    , GoMutate accName (monoidCombineExpr monoid (GoVar accName) (GoVar stepName))
    ]
  MonoidBoolOr ->
    [ GoAssign stepName stepVal
    , GoMutate accName (monoidCombineExpr monoid (GoVar accName) (GoVar stepName))
    ]
  _ ->
    [ GoMutate accName (monoidCombineExpr monoid (GoVar accName) stepVal) ]

-- True when every occurrence of `ident` inside `expr` is strictly a field read
-- `ident.P_...`, so `ident` can safely hold `&values[i]` instead of copying
-- the entire record struct per element.
onlyFieldReadsOf :: String -> GoExpr -> Boolean
onlyFieldReadsOf ident = go
  where
  go = case _ of
    GoVar v -> v /= ident
    GoRecordFieldAccess (GoVar v) _ | v == ident -> true
    GoRaw r -> not (containsIdent ident r.text)
    GoMutate lhs rhs -> not (containsIdent ident lhs) && go rhs
    GoForRange hdr ss -> not (containsIdent ident hdr) && Array.all go ss
    other -> allGoExprChildren go other
