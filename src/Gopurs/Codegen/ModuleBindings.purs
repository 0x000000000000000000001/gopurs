module Gopurs.Codegen.ModuleBindings
  ( TcoBindingGroup
  , prepare
  , computeDirectEffects
  , declarations
  ) where

import Prelude
import Data.Array as Array
import Data.Array.NonEmpty (fromArray)
import Data.Array.NonEmpty as NEA
import Data.Foldable (any, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), snd)
import Effect.Ref (Ref)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, extractUncurriedAbs, getGoSpineArgs)
import Gopurs.Codegen.CodegenState (CodegenMetadata, CodegenState, FunctionInfo)
import Gopurs.Opt.Fusion.ArrayTraverseConst as ArrayTraverseConst
import Gopurs.Opt.Fusion.ArrayTraverseState as ArrayTraverseState
import Gopurs.Metadata.ConstructorLayout as ConstructorLayout
import Gopurs.Codegen.ControlExprs as ControlExprs
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Codegen.EffectExprs as EffectExprs
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (DirectEffectInfo, LocalEqTarget(..), ModuleFunctions, TranslateExpr, flattenStmts, wrapInStmts)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), sanitizeName)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr, workerResultType)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Intrinsics.MapOps as MapOps
import Gopurs.Intrinsics.ArrayIntrinsics.AutoPar as AutoPar
import Gopurs.Codegen.ModuleWorkers as ModuleWorkers
import Gopurs.Opt.Calls.MutualTailRec as MutualTailRec
import Gopurs.Opt.Fusion.FunctionFusion as FunctionFusion
import Gopurs.Opt.Fusion.ListFilter as ListFilter
import Gopurs.Metadata.NativeRecordArgs (workerArguments)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.Codegen.Tco as Tco
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.CoreFn as CoreFn
import PureScript.Backend.Optimizer.FfiSupport (hashString)
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Semantics (EvalRef(..), InlineAccessor(..), InlineDirective(..), InlineDirectiveMap)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Level(..), Pair(..))

type TcoBindingGroup =
  { recursive :: Boolean
  , bindings :: Array (Tuple Ident TcoExpr)
  }

-- Analyze recursion before publishing the native signatures used by calls.
prepare :: CodegenMetadata -> String -> BackendModule -> { bindings :: Array TcoBindingGroup, functions :: ModuleFunctions }
prepare metadata modNameStr mod =
  let
    Tuple _ tcoBindings = foldl
      ( \(Tuple env acc) group ->
          let
            neBindings = fromArray group.bindings

            env' = case neBindings of
              Just ne | group.recursive -> Tco.topLevelTcoEnvGroup mod.name ne <> env
              _ -> env
            tcoBinds = map
              (\(Tuple id val) -> Tuple id (Tco.analyze env' val))
              group.bindings
          in
            Tuple env' (Array.snoc acc { recursive: group.recursive, bindings: tcoBinds })
      )
      (Tuple [] [])
      mod.bindings

    moduleFunctions :: ModuleFunctions
    moduleFunctions = Map.fromFoldable $ Array.concatMap
      ( \group ->
          if group.recursive then
            let
              mutRecBinds = traverse (\(Tuple _ val) -> extractUncurriedAbs val) group.bindings
            in
              case mutRecBinds of
                Just _ -> map (bindingSignature metadata modNameStr) group.bindings
                Nothing -> map (\(Tuple (Ident name) _) -> Tuple (sanitizeName name) (boxedSignature modNameStr name)) group.bindings
          else
            map (bindingSignature metadata modNameStr) group.bindings
      )
      tcoBindings
  in
    { bindings: tcoBindings, functions: moduleFunctions }

boxedSignature :: String -> String -> FunctionInfo
boxedSignature modNameStr name =
  { arrayFold: Nothing, codePointFold: Nothing, pureWorker: Nothing, reference: SymbolReference (generated modNameStr ("Call_" <> modNameStr <> "_" <> sanitizeName name)), fArgs: [], fRet: TypeValue, arity: 0 }

-- Unwrap leading pure-function LetRec bindings floated above a module lambda
-- (e.g. `f = let rec go = \a -> ... in \x y -> ...`), or eta-expand a pure
-- worker-wrapper partial application (`f = let rec go = \a b c -> ... in go Nil`),
-- turning the CAF into a direct native Go function while preserving exact
-- scoping, evaluation order, and purity.
extractModuleAbs :: TcoExpr -> Maybe { args :: Array String, body :: TcoExpr }
extractModuleAbs root = go root
  where
  declaredArity = map (\s -> Array.length s.fArgs) (extractFuncType root)
  go expr = case extractUncurriedAbs expr of
    Just abs -> Just abs
    Nothing -> case expr of
      TcoExpr _ (Typed _ inner) -> go inner
      TcoExpr analysis (LetRec lvl binds inner)
        | Array.all (\(Tuple _ v) -> case extractUncurriedAbs v of
            Just bAbs -> not (Array.null bAbs.args)
            Nothing -> false) (NEA.toArray binds) ->
            case extractUncurriedAbs inner of
              Just { args, body } | not (Array.null args) ->
                Just { args, body: TcoExpr analysis (LetRec lvl binds body) }
              _ ->
                etaExpandLetRecApp analysis lvl binds inner
      _ -> Nothing

  etaExpandLetRecApp analysis lvl binds inner =
    let
      Tuple fn spine = collectGoSpine inner
      appliedArgs = getGoSpineArgs spine
      isDirectCurried = case unwrapTcoExpr inner of
        UncurriedApp _ _ -> false
        _ -> true
    in
      if not isDirectCurried || Array.null appliedArgs || not (Array.all isTrivialPureArg appliedArgs) then
        Nothing
      else case unwrapTcoExpr fn of
        Local (Just targetIdent) targetLvl | targetLvl == lvl ->
          case Array.find (\(Tuple bindIdent _) -> bindIdent == targetIdent) (NEA.toArray binds) of
            Just (Tuple _ targetVal) -> case extractUncurriedAbs targetVal of
              Just targetAbs ->
                let
                  missing = Array.length targetAbs.args - Array.length appliedArgs
                  withinDeclared = case declaredArity of
                    Just n -> missing <= n
                    Nothing -> false
                in
                  if missing > 0 && withinDeclared then
                    let
                      baseLvl = maxTcoLevel root + 1
                      TcoExpr innerAn _ = inner
                      extraParams = Array.mapWithIndex
                        (\i _ ->
                          let
                            ident = Just (Ident ("__eta_" <> show i))
                            pLvl = Level (baseLvl + i)
                          in
                            { key: localId ident pLvl
                            , expr: TcoExpr innerAn (Local ident pLvl)
                            }
                        )
                        (Array.replicate missing unit)
                    in
                      case NEA.fromArray (map _.expr extraParams) of
                        Just extraNEA ->
                          Just
                            { args: map _.key extraParams
                            , body: TcoExpr analysis (LetRec lvl binds (TcoExpr innerAn (App inner extraNEA)))
                            }
                        Nothing -> Nothing
                  else Nothing
              Nothing -> Nothing
            Nothing -> Nothing
        _ -> Nothing

  isTrivialPureArg arg = case unwrapTcoExpr arg of
    Lit (LitInt _) -> true
    Lit (LitNumber _) -> true
    Lit (LitString _) -> true
    Lit (LitBoolean _) -> true
    Lit (LitChar _) -> true
    Lit (LitArray xs) -> Array.null xs
    Lit (LitRecord fs) -> Array.null fs
    CtorSaturated _ _ _ _ fs -> Array.null fs
    CtorDef _ _ _ _ -> true
    Var _ -> true
    Local _ _ -> true
    _ -> false

  maxTcoLevel (TcoExpr _ syn) = case syn of
    Local _ (Level n) -> n
    Abs params body -> max (foldl (\m (Tuple _ (Level n)) -> max m n) 0 params) (maxTcoLevel body)
    UncurriedAbs params body -> max (foldl (\m (Tuple _ (Level n)) -> max m n) 0 params) (maxTcoLevel body)
    Let _ (Level n) v b -> max n (max (maxTcoLevel v) (maxTcoLevel b))
    LetRec (Level n) bs b -> max n (max (foldl (\m (Tuple _ v) -> max m (maxTcoLevel v)) 0 bs) (maxTcoLevel b))
    EffectBind _ (Level n) v b -> max n (max (maxTcoLevel v) (maxTcoLevel b))
    other -> foldl (\m child -> max m (maxTcoLevel child)) 0 other

extractModuleAbsFor :: CodegenMetadata -> String -> TcoExpr -> Maybe { args :: Array String, body :: TcoExpr }
extractModuleAbsFor metadata modNameStr root =
  let
    toGoType = goTypeOf metadata modNameStr
  in
    case toGoType (getExprType root) of
      TypeChurchSum _ _ -> Nothing
      _ -> case extractModuleAbs root of
        Just extracted ->
          case extractFuncType root of
            Just { fArgs, fRet }
              | Array.length extracted.args > Array.length fArgs
              , not (Array.null fArgs) ->
                  case toGoType fRet of
                    TypeChurchSum _ _ ->
                      fromMaybe (Just extracted) (map Just (splitChurchSumAbs (Array.length fArgs) fRet root))
                    _ -> Just extracted
            _ -> Just extracted
        Nothing -> Nothing

splitChurchSumAbs :: Int -> ExprType -> TcoExpr -> Maybe { args :: Array String, body :: TcoExpr }
splitChurchSumAbs targetArity retTy = go [] targetArity
  where
  go acc remaining (TcoExpr an syn) = case syn of
    Typed _ inner -> go acc remaining inner
    Abs params body ->
      let
        arr = NEA.toArray params
        n = Array.length arr
      in
        if n == remaining then
          Just { args: acc <> map (\(Tuple mbI lvl) -> localId mbI lvl) arr, body: TcoExpr an (Typed retTy body) }
        else if n > remaining then do
          rest <- NEA.fromArray (Array.drop remaining arr)
          let taken = Array.take remaining arr
          pure { args: acc <> map (\(Tuple mbI lvl) -> localId mbI lvl) taken, body: TcoExpr an (Typed retTy (TcoExpr an (Abs rest body))) }
        else
          go (acc <> map (\(Tuple mbI lvl) -> localId mbI lvl) arr) (remaining - n) body
    UncurriedAbs params body ->
      let
        n = Array.length params
      in
        if n == remaining then
          Just { args: acc <> map (\(Tuple mbI lvl) -> localId mbI lvl) params, body: TcoExpr an (Typed retTy body) }
        else if n > remaining then
          let
            taken = Array.take remaining params
            rest = Array.drop remaining params
          in
            Just { args: acc <> map (\(Tuple mbI lvl) -> localId mbI lvl) taken, body: TcoExpr an (Typed retTy (TcoExpr an (UncurriedAbs rest body))) }
        else
          go (acc <> map (\(Tuple mbI lvl) -> localId mbI lvl) params) (remaining - n) body
    _ -> Nothing

-- Syntax fixes worker arity. A computation between lambdas leaves a boxed
-- function result; fully consumed native sums use their specialized ABI.
-- Read-only record projections are selected here and reused by ModuleWorkers.
bindingSignature :: CodegenMetadata -> String -> Tuple Ident TcoExpr -> Tuple String FunctionInfo
bindingSignature metadata modNameStr (Tuple (Ident name) value) =
  let
    fallback = boxedSignature modNameStr name
    toGoType = goTypeOf metadata modNameStr
    signature = case extractModuleAbsFor metadata modNameStr value of
      Just { args, body } ->
        let
          annotation = extractFuncType value
          parameters = case annotation of
            Just { fArgs, fRet } ->
              let
                baseParams = workerArguments toGoType args body
                  (Array.take (Array.length args) fArgs)
                  (if Array.length args < Array.length fArgs then Any else fRet)
                  <> Array.replicate (Array.length args - Array.length fArgs) TypeValue
                effectiveRet = if Array.length args < Array.length fArgs then Any else fRet
              in
                Array.mapWithIndex
                  (\idx goTy -> case goTy, Array.index fArgs idx of
                    TypeValue, Just paramExprTy -> fromMaybe TypeValue (scalarFnParam toGoType fArgs effectiveRet idx paramExprTy)
                    _, _ -> goTy
                  )
                  baseParams
            Nothing -> Array.replicate (Array.length args) TypeValue
          result = case annotation of
            Just { fArgs, fRet } | Array.length args >= Array.length fArgs ->
              guardReboxingFuncSlots metadata modNameStr body (workerResultType toGoType fRet)
            _ -> TypeValue
        in
          fallback
            { fArgs = fromMaybe parameters (ListFilter.workerArguments metadata (Array.zip args parameters) result value)
            , fRet = result, arity = Array.length args }
      Nothing -> fallback
  in
    Tuple (sanitizeName name) signature

-- The ordinary native sum ABI intentionally boxes non-record payloads. For a
-- Tuple containing an array or an ADT pointer this would copy those payloads
-- merely to return them to a concrete caller, which immediately unboxes them.
-- The instantiated pointer layout is already established by the TAST and ADT
-- metadata. Publish that same layout to callers and retain the canonical box
-- only in the public getter. No body-specific or consumer-name rule is needed.
isScalarGoType :: GoType -> Boolean
isScalarGoType = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeFloat32 -> true
  TypeBool -> true
  TypeString -> true
  TypeBytes -> true
  _ -> false

-- Concrete record fields without type parameters or typed generic ADT pointers
-- stay safe across `TypeFunc` boundaries without triggering recursive Rebox chains.
isConcreteFnField :: GoType -> Boolean
isConcreteFnField = case _ of
  TypeGenericParam _ -> false
  TypeResults _ -> false
  TypeInterface _ -> false
  TypeStructPointer { typeArgs } -> Array.all (\ta -> ta == TypeValue) typeArgs
  TypeStructValue _ fs -> Array.all isConcreteFnField fs
  TypeChurchSum variants slots -> Array.all (\(Tuple _ ft) -> isConcreteFnField ft) variants && Array.all isConcreteFnField slots
  TypeRecord fs -> Array.all (\(Tuple _ ft) -> isConcreteFnField ft) fs
  TypeNativeArray inner -> isConcreteFnField inner
  TypeFunc as r -> Array.all isConcreteFnField as && isConcreteFnField r
  _ -> true

isNativeFnParamSlot :: GoType -> Boolean
isNativeFnParamSlot = case _ of
  TypeRecord fs -> Array.all (\(Tuple _ ft) -> isConcreteFnField ft) fs
  TypeChurchSum _ _ -> true
  other -> isScalarGoType other

isNativeFnRetSlot :: GoType -> Boolean
isNativeFnRetSlot = case _ of
  TypeStructValue _ slots -> Array.all isNativeFnParamSlot slots
  TypeChurchSum _ _ -> true
  other -> isNativeFnParamSlot other

-- Unbox monomorphic unary function parameters (`Int -> Int`, `Record -> Record`,
-- `Record -> Int`, `Int -> Maybe Int`, `Record -> Maybe Record`, etc.) to native
-- Go `func(A) R`, preserving FunctionFusion's `[ Int, Value, Int ] -> Int`
-- counted-iterator ABI.
scalarFnParam :: (ExprType -> GoType) -> Array ExprType -> ExprType -> Int -> ExprType -> Maybe GoType
scalarFnParam toGoType allArgs retTy idx paramTy = case paramTy of
  Func [ a ] r ->
    let
      aGo = toGoType a
      rGo = workerResultType toGoType r
      isCountedIter = Array.length allArgs == 3 && idx == 1
        && map toGoType (Array.index allArgs 0) == Just TypeInt64
        && map toGoType (Array.index allArgs 2) == Just TypeInt64
        && aGo == TypeInt64 && rGo == TypeInt64
        && (toGoType retTy == TypeInt64 || toGoType retTy == TypeValue)
    in
      if isNativeFnParamSlot aGo && isNativeFnRetSlot rGo && not isCountedIter then
        Just (TypeFunc [ aGo ] rGo)
      else Nothing
  _ -> Nothing

-- Compute both module-local direct-effect metadata (including inlineable small
-- leaf bodies) and cross-module exported `Exec_` signatures keyed under
-- `<Module>.$gopursDirectExec$<rawName>` so callers in other modules invoke
-- `Exec_` directly with zero closure allocation or runtime `Apply`.
computeDirectEffects
  :: CodegenMetadata
  -> InlineDirectiveMap
  -> String
  -> String
  -> ModuleFunctions
  -> Array TcoBindingGroup
  -> { local :: Map.Map String DirectEffectInfo, global :: Map.Map String FunctionInfo }
computeDirectEffects metadata directives modNameOrig modNameStr moduleFunctions groups =
  let
    hasInlineNever name =
      case Map.lookup (EvalExtern (Qualified (Just (ModuleName modNameOrig)) (Ident name))) directives of
        Just dirs -> any (_ == InlineNever) (Map.delete (InlineProp "$gopurs$devOpaque") dirs)
        Nothing -> false
    entries = Array.concatMap
      (\group ->
        let
          extractor = if group.recursive then extractUncurriedAbs else extractModuleAbsFor metadata modNameStr
        in
          if group.recursive
            && not (isJust (traverse (\(Tuple _ v) -> extractor v) group.bindings)) then
            []
          else
            Array.mapMaybe
              (\(Tuple (Ident name) val) ->
                let
                  ident = sanitizeName name
                in case extractor val, Map.lookup ident moduleFunctions, extractFuncType val of
                  Just { args, body }, Just info, Just { fArgs, fRet }
                    | Array.length args >= 1
                    , info.arity == Array.length args
                    , Array.length args == Array.length fArgs
                    , Array.all DirectEffects.isConcreteDirectType info.fArgs
                    , (group.recursive && Array.length group.bindings == 1)
                        || (isJust (DirectEffects.effectInnerType fRet) && DirectEffects.isDirectEffectHelperBody modNameStr body) ->
                      case DirectEffects.directEffectReturnType metadata modNameStr fRet of
                        Just directRet ->
                          let
                            execName = "Exec_" <> modNameStr <> "_" <> ident
                            ref = SymbolReference (generated modNameStr execName)
                            inlineBody =
                              if not group.recursive && not (hasInlineNever name) && DirectEffects.isSmallLeafEffectBody body then
                                Just { params: args, paramTypes: fArgs, body }
                              else Nothing
                            localInfo =
                              { reference: ref
                              , fArgs: info.fArgs
                              , fRet: directRet
                              , arity: info.arity
                              , inlineBody
                              , captures: []
                              , captureKeys: []
                              }
                            globalInfo =
                              { reference: ref
                              , fArgs: info.fArgs
                              , fRet: directRet
                              , arity: info.arity
                              , arrayFold: Nothing
                              , codePointFold: Nothing
                              , pureWorker: Nothing
                              }
                          in Just { ident, rawName: name, localInfo, globalInfo }
                        Nothing -> Nothing
                  _, _, _
                    | not group.recursive
                    , DirectEffects.isBareDirectEffect val
                    , DirectEffects.isDirectEffectHelperBody modNameStr val ->
                      case DirectEffects.directEffectReturnType metadata modNameStr (getExprType val) of
                        Just directRet | directRet /= TypeValue ->
                          let
                            execName = "Exec_" <> modNameStr <> "_" <> ident
                            ref = SymbolReference (generated modNameStr execName)
                            localInfo =
                              { reference: ref
                              , fArgs: []
                              , fRet: directRet
                              , arity: 0
                              , inlineBody: Nothing
                              , captures: []
                              , captureKeys: []
                              }
                            globalInfo =
                              { reference: ref
                              , fArgs: []
                              , fRet: directRet
                              , arity: 0
                              , arrayFold: Nothing
                              , codePointFold: Nothing
                              , pureWorker: Nothing
                              }
                          in Just { ident, rawName: name, localInfo, globalInfo }
                        _ -> Nothing
                  _, _, _ -> Nothing
              )
              group.bindings
      )
      groups
  in
    { local: Map.fromFoldable (map (\e -> Tuple e.ident e.localInfo) entries)
    , global: Map.fromFoldable (map (\e -> Tuple (modNameOrig <> "." <> DirectEffects.execKey e.rawName) e.globalInfo) entries)
    }

-- Declarations and loop bodies share the same child translator as local
-- bindings. Each recursive group publishes its function declarations together.
declarations :: TranslateExpr -> CodegenMetadata -> BackendModule -> Ref CodegenState -> String -> ModuleFunctions -> Map.Map String (Set.Set String) -> Array TcoBindingGroup -> Array GoDecl
declarations translate metadata backendModule codegenStateRef modNameStr moduleFunctions localAdtCtors groups =
  let
    countedCombinators = FunctionFusion.analyzeCountedCombinators modNameStr moduleFunctions groups
    moduleBindingNames = Set.fromFoldable (map (\(Tuple (Ident name) _) -> sanitizeName name) (Array.concatMap _.bindings groups))
    localOrdKinds = MapOps.analyzeLocalOrdKinds modNameStr groups
    localStateIdentityDicts = ArrayTraverseState.analyzeLocalStateIdentityDicts modNameStr groups
    localConstDicts = ArrayTraverseConst.analyzeLocalConstDicts groups
    localPureWorkers = AutoPar.analyzeLocalPureWorkersWithExternal modNameStr localAdtCtors metadata.globalFunctions groups
    baseEqDicts = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple (Ident name) val) ->
        let
          ident = sanitizeName name
          hasWorker = case Map.lookup ident moduleFunctions of
            Just info -> info.arity > 0
            Nothing -> false
        in if hasWorker then Nothing
           else case extractEqDictFn val of
             Just _ -> Just (Tuple ident (generated modNameStr ("Call_" <> modNameStr <> "_" <> ident <> "___eq")))
             Nothing -> Nothing)
      (Array.concatMap _.bindings groups)
    arrayEqDicts = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple (Ident name) val) ->
        let ident = sanitizeName name
        in if Map.member ident baseEqDicts then Nothing
           else do
             innerIdent <- extractEqArrayLocalDict modNameStr val
             workerSym <- Map.lookup innerIdent baseEqDicts
             Just (Tuple ident (ArrayEq workerSym)))
      (Array.concatMap _.bindings groups)
    localEqDicts = Map.union (map DirectEq baseEqDicts) arrayEqDicts
    localInsertWithOrd = MapOps.analyzeLocalInsertWithOrd modNameStr groups
    unusedModuleArgs = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple (Ident name) val) -> case extractModuleAbsFor metadata modNameStr val of
        Just { args, body } ->
          let
            used = ControlExprs.freeLocals Set.empty body
            unused = map (\arg -> not (Set.member arg used)) args
          in if Array.any identity unused then Just (Tuple (sanitizeName name) unused) else Nothing
        Nothing -> Nothing
      )
      (Array.concatMap _.bindings groups)
    moduleDirectEffects = (computeDirectEffects metadata backendModule.directives (unwrap backendModule.name) modNameStr moduleFunctions groups).local
  in
  Array.concatMap
    ( \group ->
        let
          recVars = if group.recursive then map (\(Tuple (Ident name) _) -> sanitizeName name) group.bindings else []

          context = { metadata, backendModule, codegenStateRef, depth: 0, modNameStr, recVars, moduleFunctions, localOrdKinds, localStateIdentityDicts, localConstDicts, localPureWorkers, localAdtCtors, localEqDicts, localExprTypes: Map.empty, unusedModuleArgs, liftedLocals: Map.empty, inlineLoops: Map.empty, directEffects: moduleDirectEffects, bound: Map.empty, tcoIdent: Nothing, loopCtx: [], options: { isTail: false, inEffectBlock: false }, mbExpectedExprType: Nothing, mbExpectedGoType: Nothing }

          processBindingGroup :: Array (Tuple Ident TcoExpr) -> Array GoDecl
          processBindingGroup binds =
            let
              extractor = if group.recursive then extractUncurriedAbs else extractModuleAbsFor metadata modNameStr
              mutRecBinds = traverse (\(Tuple (Ident name) val) -> map (\abs -> { ident: sanitizeName name, args: abs.args, body: abs.body, val: val }) (extractor val)) binds
            in
              case mutRecBinds of
                Just fns ->
                  case if group.recursive && Array.length fns >= 2 && not (Array.any (\f -> Map.member f.ident moduleDirectEffects) fns) then MutualTailRec.declarations translate context fns else Nothing of
                    Just sccDecls -> sccDecls
                    Nothing ->
                      map (ModuleWorkers.declaration translate context moduleBindingNames countedCombinators localInsertWithOrd (group.recursive && Array.length group.bindings == 1)) fns
                Nothing ->
                  Array.concatMap
                    ( \(Tuple (Ident name) expr) ->
                        let ident = sanitizeName name
                        in case Map.lookup ident baseEqDicts, extractEqDictFn expr of
                          Just workerSym, Just { args: [ p0, p1 ], body } ->
                            let
                              eqBound = Map.fromFoldable
                                [ Tuple p0 { name: p0, goType: TypeValue }
                                , Tuple p1 { name: p1, goType: TypeValue }
                                ]
                              eqCtx = context
                                { depth = 0
                                , bound = eqBound
                                , tcoIdent = Nothing
                                , loopCtx = []
                                , options = { isTail: true, inEffectBlock: false }
                                , mbExpectedExprType = Just Boolean
                                , mbExpectedGoType = Just TypeBool
                                }
                              resEq = translate eqCtx 0 body
                              retBool = coerceGoExpr codegenStateRef modNameStr resEq.expr resEq.exprType TypeBool
                              eqWorkerDecl = GoFunctionDecl
                                { name: workerSym
                                , params: [ Tuple p0 TypeValue, Tuple p1 TypeValue ]
                                , result: TypeBool
                                , body: GoBlock (flattenStmts resEq.stmts <> [ GoReturn retBool ])
                                }
                              eqLayout = ConstructorLayout.layout metadata "Data.Eq" "Eq" Nothing
                              eqHash = hashString eqLayout.identity.baseStructName
                              dictExpr = GoBoxStructPointer eqHash
                                (GoConstructor eqHash eqLayout.identity.symbol [ TypeValue ]
                                  [ GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
                                      [ GoFuncLit [ Tuple "_eq_x" TypeValue, Tuple "_eq_y" TypeValue ] []
                                          (GoCall (GoSelector (GoVar "gopurs_runtime") "Bool")
                                            [ GoCall (GoRef (SymbolReference workerSym)) [ GoVar "_eq_x", GoVar "_eq_y" ] ])
                                          TypeValue
                                      ]
                                  ])
                            in
                              [ eqWorkerDecl
                              , GoCachedValue { identifier: generated modNameStr (modNameStr <> "_" <> ident), expression: dictExpr, goType: TypeValue }
                              ]
                          _, _ ->
                            case Map.lookup ident moduleDirectEffects of
                              Just directInfo | directInfo.arity == 0 && not group.recursive ->
                                let
                                  execSym = generated modNameStr ("Exec_" <> modNameStr <> "_" <> ident)
                                  innerBody = case unwrapTcoExpr expr of
                                    EffectDefer inner -> inner
                                    _ -> expr
                                  execCtx = context
                                    { depth = 0
                                    , bound = Map.empty
                                    , tcoIdent = Nothing
                                    , loopCtx = []
                                    , options = { isTail: true, inEffectBlock: true }
                                    , mbExpectedExprType = DirectEffects.effectInnerType (getExprType expr)
                                    , mbExpectedGoType = Just directInfo.fRet
                                    }
                                  resExec = translate execCtx 0 innerBody
                                  retExpr = coerceGoExpr codegenStateRef modNameStr resExec.expr resExec.exprType directInfo.fRet
                                  execDecl = GoFunctionDecl
                                    { name: execSym
                                    , params: []
                                    , result: directInfo.fRet
                                    , body: GoBlock (flattenStmts resExec.stmts <> [ GoReturn retExpr ])
                                    }
                                  thunkExpr = nullaryDirectEffectThunk codegenStateRef modNameStr execSym directInfo.fRet expr
                                in
                                  [ execDecl
                                  , GoCachedValue { identifier: generated modNameStr (modNameStr <> "_" <> ident), expression: thunkExpr, goType: TypeValue }
                                  ]
                              _ ->
                                let
                                  bindingContext = context { depth = 0, bound = Map.empty, tcoIdent = (Just ident), loopCtx = [], options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = (Just (annotationType expr)) }
                                  res = case EffectExprs.wrapCachedInt translate bindingContext 0 expr of
                                    Just cached -> cached
                                    Nothing -> translate bindingContext 0 expr
                                in
                                  [ GoCachedValue { identifier: generated modNameStr (modNameStr <> "_" <> ident), expression: wrapInStmts [] res.stmts TypeValue (boxGoExpr codegenStateRef modNameStr res.expr res.exprType), goType: TypeValue } ]
                    )
                    binds
        in
          if group.recursive then
            processBindingGroup group.bindings
          else
            Array.concatMap (\b -> processBindingGroup [ b ]) group.bindings
    )
    groups

-- Match a top-level `Data.Eq.Eq` 1-field class dictionary wrapping a 2-argument
-- equality function so same-module callers (including recursive Eq instances)
-- can call a direct native `func(Value, Value) bool` worker without sync.Once,
-- CoerceToStruct, or boxed Apply2 overhead.
extractEqDictFn :: TcoExpr -> Maybe { args :: Array String, body :: TcoExpr }
extractEqDictFn expr = case unwrapTcoExpr expr of
  Lit (LitRecord [ Prop "eq" fnExpr ]) | isEqDictType (getExprType expr) ->
    case extractUncurriedAbs fnExpr of
      Just abs | Array.length abs.args == 2 -> Just abs
      _ -> Nothing
  CtorSaturated (Qualified (Just (ModuleName "Data.Eq")) _) _ _ (Ident "Eq") [ Tuple _ fnExpr ] ->
    case extractUncurriedAbs fnExpr of
      Just abs | Array.length abs.args == 2 -> Just abs
      _ -> Nothing
  App fn args -> case unwrapTcoExpr fn, NEA.toArray args of
    Var (Qualified (Just (ModuleName "Data.Eq")) (Ident "Eq")), [ arg ] ->
      case extractUncurriedAbs arg of
        Just abs | Array.length abs.args == 2 -> Just abs
        _ -> Nothing
    _, _ -> Nothing
  _ -> Nothing
  where
  isEqDictType = case _ of
    ADT "Data.Eq.Eq" _ _ -> true
    CoreFn.TypeApp (ADT "Data.Eq.Eq" _ _) _ -> true
    ForAll _ inner -> isEqDictType inner
    ConstrainedType _ inner -> isEqDictType inner
    _ -> false

extractEqArrayLocalDict :: String -> TcoExpr -> Maybe String
extractEqArrayLocalDict modNameStr expr = case unwrapTcoExpr expr of
  App fn args -> case unwrapTcoExpr fn, NEA.toArray args of
    Var (Qualified (Just (ModuleName "Data.Eq")) (Ident "eqArray")), [ inner ] -> localDictName inner
    _, _ -> Nothing
  UncurriedApp fn [ inner ] -> case unwrapTcoExpr fn of
    Var (Qualified (Just (ModuleName "Data.Eq")) (Ident "eqArray")) -> localDictName inner
    _ -> Nothing
  _ -> Nothing
  where
  localDictName e = case unwrapTcoExpr e of
    Var (Qualified mbMod (Ident n)) ->
      let isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr || mbMod == Nothing
      in if isLocal then Just (sanitizeName n) else Nothing
    _ -> Nothing

-- Cached values use only an outer annotation, not primitive-result inference.
annotationType :: TcoExpr -> ExprType
annotationType (TcoExpr _ (Typed ty _)) = ty
annotationType _ = Any

-- Keep a `TypeFunc` slot whose parameter/return carries a typed generic ADT
-- pointer (requiring recursive `Rebox` if it ever crosses `Value`) only when
-- every tail return constructs that slot directly as an `Abs` or 1-arg-missing
-- partial constructor. Otherwise erase that slot to `TypeValue` to prevent
-- O(N^2) recursive Rebox chains across non-inlined combinators (e.g. `--dev`).
guardReboxingFuncSlots :: CodegenMetadata -> String -> TcoExpr -> GoType -> GoType
guardReboxingFuncSlots metadata modNameStr body = case _ of
  TypeStructValue adtName slots | Array.any isReboxingFuncType slots ->
    let
      checked = Array.mapWithIndex
        (\slotIdx slotTy ->
          if isReboxingFuncType slotTy && not (allTailReturnsDirectFunc metadata modNameStr slotIdx body) then
            TypeValue
          else slotTy
        )
        slots
    in TypeStructValue adtName checked
  other -> other
  where
  hasTypedStructPtr = case _ of
    TypeStructPointer { typeArgs } -> Array.any (\ta -> ta /= TypeValue) typeArgs
    TypeStructValue _ fs -> Array.any hasTypedStructPtr fs
    TypeRecord fs -> Array.any (hasTypedStructPtr <<< snd) fs
    TypeFunc as r -> Array.any hasTypedStructPtr as || hasTypedStructPtr r
    _ -> false

  isReboxingFuncType = case _ of
    TypeFunc as r -> Array.any hasTypedStructPtr as || hasTypedStructPtr r
    _ -> false

allTailReturnsDirectFunc :: CodegenMetadata -> String -> Int -> TcoExpr -> Boolean
allTailReturnsDirectFunc metadata modNameStr slotIdx = go
  where
  go expr = case unwrapTcoExpr expr of
    Let _ _ _ inner -> go inner
    LetRec _ _ inner -> go inner
    Branch bs def ->
      Array.all (\(Pair _ b) -> go b) (NEA.toArray bs) && go def
    Fail _ -> true
    CtorSaturated _ _ _ _ fields ->
      case Array.index fields slotIdx of
        Just (Tuple _ fieldExpr) -> isDirectFuncProducer fieldExpr
        Nothing -> false
    _ -> false

  isDirectFuncProducer expr = case unwrapTcoExpr expr of
    Abs _ _ -> true
    App _ _ ->
      let
        Tuple fn spine = collectGoSpine expr
        partialArgs = getGoSpineArgs spine
      in case unwrapTcoExpr fn of
        Var (Qualified mbMod (Ident ctorName)) | not (Array.null partialArgs) ->
          let
            modKey = case mbMod of
              Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m
              Nothing -> modNameStr
          in case Map.lookup (modKey <> "." <> ctorName) metadata.ctorTypes of
            Just ctorInfo -> Array.length partialArgs + 1 == Array.length ctorInfo.fields
            Nothing -> false
        _ -> false
    _ -> false

nullaryDirectEffectThunk :: Ref CodegenState -> String -> GoSymbol -> GoType -> TcoExpr -> GoExpr
nullaryDirectEffectThunk codegenStateRef modNameStr execSym fRet expr =
  let
    baseThunk = GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
      [ GoFuncBlock [ Tuple "_" TypeValue ]
          [ GoReturn (boxGoExpr codegenStateRef modNameStr (GoCall (GoRef (SymbolReference execSym)) []) fRet) ]
          TypeValue
      ]
  in
    if fRet == TypeInt64 && EffectExprs.isCachedIntEffect expr then
      GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData")
        [ baseThunk, GoRef (SymbolReference execSym) ]
    else
      baseThunk
