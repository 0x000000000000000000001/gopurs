module Gopurs.Codegen.LocalWorkers
  ( LocalHoistPlan
  , parameters
  , inferCallSiteParams
  , signature
  , needsWrapper
  , liftNonRecursive
  , planLocalHoist
  , emit
  , emitTopLevel
  , emitTopLevelWithCaps
  , buildInlineLoop
  , freeLocalsIn
  , isConcreteGoType
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (any, foldMap, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.CodegenState (FunctionInfo)
import Gopurs.Metadata.ConstructorLayout as ConstructorLayout
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Codegen.ExprAnalysis (extractExprFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (DirectEffectInfo, ExprContext, ExprResult, InlineLoop, LiftedLocal, LocalBinding, LocalEnv, TranslateExpr, bindParameters, flattenStmts, isDeferredCellName)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoFunctions (Parameters, curriedFunction, iterationBindings, loopParameters, namedParameters)
import Gopurs.Opt.Loops.Int32Loops as Int32Loops
import Gopurs.Opt.Linear.LinearOrdMapLoops as LinearOrdMapLoops
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Opt.Loops.AffineLoops as AffineLoops
import Gopurs.Ast.GoTypes (goTypeOf, instantiateGenericGoType, structFieldGoTypeOf)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..))
import PureScript.Backend.Optimizer.Syntax as Syn

-- Local workers use annotation slots directly. Module workers have a separate
-- ABI policy, including read-only record projections and native sum results.
parameters :: ExprContext -> Array String -> TcoExpr -> Parameters
parameters { metadata, modNameStr } names value =
  let
    types = case extractExprFuncType (getExprType value) of
      Just { fArgs } -> map (goTypeOf metadata modNameStr) fArgs
      Nothing -> []
  in
    namedParameters names types

workerName :: String -> String -> String
workerName modName name = "Call_local_" <> modName <> "_" <> name

signature :: ExprContext -> String -> Parameters -> GoType -> FunctionInfo
signature { modNameStr } name params result =
  { arrayFold: Nothing, codePointFold: Nothing, pureWorker: Nothing, reference: LocalReference (workerName modNameStr name), fArgs: map snd params, fRet: result, arity: Array.length params }

-- Inspect the current TCO expression, not usage annotations from an earlier
-- IR. Saturated curried calls and exact-arity uncurried calls use the
-- published native worker directly. Every other occurrence keeps the wrapper,
-- including partial applications, returned functions, callback arguments and
-- uses in peer closures.
needsWrapper :: String -> Int -> TcoExpr -> Boolean
needsWrapper target arity expression =
  let
    visit = needsWrapper target arity
    syntax = unwrapTcoExpr expression
  in case syntax of
    Local ident level -> localId ident level == target
    App _ _ ->
      let
        Tuple fn spine = collectGoSpine expression
        args = getGoSpineArgs spine
      in case unwrapTcoExpr fn of
        Local ident level | localId ident level == target && arity > 0 && Array.length args >= arity && onlyCurriedApplications expression -> any visit args
        _ -> Syn.anySyntaxChild visit syntax
    UncurriedApp fn args ->
      case unwrapTcoExpr fn of
        Local ident level | localId ident level == target && arity > 0 && Array.length args == arity -> any visit args
        _ -> Syn.anySyntaxChild visit syntax
    _ -> Syn.anySyntaxChild visit syntax

-- When a non-escaping local function (such as a PBO-synthesized uncurried join
-- point) lacks type annotations on some parameters, infer concrete Go types
-- from its saturated call sites if every call site agrees on the same safe
-- native ABI type.
inferCallSiteParams :: ExprContext -> String -> Parameters -> TcoExpr -> Parameters
inferCallSiteParams { metadata, modNameStr, bound } target params body =
  if not (Array.any (\p -> snd p == TypeValue) params) then params
  else
    let
      arity = Array.length params
      toGoTy = goTypeOf metadata modNameStr
      initEnv = map _.goType bound

      isSafeInferredGoType = case _ of
        TypeInt64 -> true
        TypeFloat64 -> true
        TypeFloat32 -> true
        TypeBool -> true
        TypeString -> true
        TypeUint32 -> true
        TypeBytes -> true
        TypeStructPointer p -> Array.all isConcreteGoType p.typeArgs
        TypeRecord fields -> Array.all (isConcreteGoType <<< snd) fields
        TypeNativeArray inner -> isConcreteGoType inner && inner /= TypeValue
        _ -> false

      inferArg env expr = case unwrapTcoExpr expr of
        Local ident level ->
          case Map.lookup (localId ident level) env of
            Just gt | gt /= TypeValue -> gt
            _ -> toGoTy (getExprType expr)
        Accessor obj (GetCtorField (Qualified mbMod _) _ _ (Ident ctorName) _ idx) ->
          let
            objTy = inferArg env obj
            defMod = case mbMod of
              Just (ModuleName m) -> m
              Nothing -> modNameStr
            ctorLayout = ConstructorLayout.layout metadata defMod ctorName Nothing
          in
            if Set.member ctorLayout.identity.structName metadata.elidedCtors then TypeValue
            else case ctorLayout.constructorFields of
              Just ctorInfo ->
                let
                  typeArgs = case objTy of
                    TypeStructPointer { baseStructName, typeArgs: tArgs }
                      | baseStructName == ctorLayout.identity.baseStructName -> tArgs
                    _ -> map (const TypeValue) ctorInfo.vars
                  tEnv = Map.fromFoldable (Array.zip ctorInfo.vars typeArgs)
                  genericTy = structFieldGoTypeOf metadata ctorInfo.vars modNameStr
                    (fromMaybe (TypeVar "") (Array.index ctorInfo.fields idx))
                in instantiateGenericGoType tEnv genericTy
              Nothing -> toGoTy (getExprType expr)
        Lit (LitInt _) -> TypeInt64
        Lit (LitNumber _) -> TypeFloat64
        Lit (LitBoolean _) -> TypeBool
        Lit (LitString _) -> TypeString
        _ -> toGoTy (getExprType expr)

      collect env expr = case unwrapTcoExpr expr of
        UncurriedApp fn args ->
          let
            here = case unwrapTcoExpr fn of
              Local ident level | localId ident level == target && Array.length args == arity ->
                [ map (inferArg env) args ]
              _ -> []
          in here <> collect env fn <> Array.concatMap (collect env) args
        App _ _ ->
          let
            Tuple fn spine = collectGoSpine expr
            args = getGoSpineArgs spine
          in case unwrapTcoExpr fn of
            Local ident level | localId ident level == target && Array.length args >= arity && onlyCurriedApplications expr ->
              [ map (inferArg env) (Array.take arity args) ] <> Array.concatMap (collect env) args
            _ -> foldMap (collect env) (unwrapTcoExpr expr)
        Let ident level val inner ->
          let
            valTy = inferArg env val
            env' = Map.insert (localId ident level) valTy env
          in collect env val <> collect env' inner
        EffectBind ident level val inner ->
          let
            env' = Map.insert (localId ident level) TypeValue env
          in collect env val <> collect env' inner
        Abs ps inner ->
          let env' = foldl (\m (Tuple i l) -> Map.insert (localId i l) TypeValue m) env ps
          in collect env' inner
        UncurriedAbs ps inner ->
          let env' = foldl (\m (Tuple i l) -> Map.insert (localId i l) TypeValue m) env ps
          in collect env' inner
        UncurriedEffectAbs ps inner ->
          let env' = foldl (\m (Tuple i l) -> Map.insert (localId i l) TypeValue m) env ps
          in collect env' inner
        LetRec level binds inner ->
          let env' = foldl (\m (Tuple i _) -> Map.insert (localId (Just i) level) TypeValue m) env binds
          in foldMap (\(Tuple _ v) -> collect env' v) binds <> collect env' inner
        syn -> foldMap (collect env) syn

      sites = collect initEnv body
    in
      if Array.null sites then params
      else
        Array.mapWithIndex
          (\idx (Tuple pName pTy) ->
            if pTy /= TypeValue then Tuple pName pTy
            else
              let
                argTys = Array.mapMaybe (\site -> Array.index site idx) sites
              in case Array.head argTys of
                Just firstTy
                  | Array.length argTys == Array.length sites
                  , isSafeInferredGoType firstTy
                  , Array.all (_ == firstTy) argTys -> Tuple pName firstTy
                _ -> Tuple pName pTy)
          params

-- collectGoSpine also flattens uncurried applications. Keep their wrappers,
-- including when an uncurried application is nested under a curried one.
onlyCurriedApplications :: TcoExpr -> Boolean
onlyCurriedApplications expression = case unwrapTcoExpr expression of
  App fn _ -> onlyCurriedApplications fn
  Local _ _ -> true
  _ -> false

-- Lambda-lift a non-escaping standalone local function to a top-level Go
-- function, passing its captured free variables as explicit parameters.
-- Avoids allocating Go closure objects on every entry to the enclosing function
-- and allows Go to devirtualize and inline direct calls.
liftNonRecursive
  :: TranslateExpr
  -> ExprContext
  -> Parameters
  -> Maybe GoType
  -> TcoExpr
  -> Maybe LiftedLocal
liftNonRecursive translate context@{ codegenStateRef, modNameStr, bound, moduleFunctions, liftedLocals, inlineLoops } params expectedRet body =
  if Array.null params then Nothing
  else
    let
      free = Array.fromFoldable (freeLocalsIn (Set.fromFoldable (map fst params)) body)
      hasThunkBinding key =
        Map.member ("$gopursBoundThunk$" <> key) bound
          || Map.member ("$gopursStatelessThunk$" <> key) bound
      classify acc key = case acc of
        Nothing -> Nothing
        Just st ->
          if hasThunkBinding key || Map.member key moduleFunctions || Map.member key inlineLoops then Nothing
          else case Map.lookup key bound of
            Nothing -> Nothing
            Just binding ->
              if Map.member binding.name inlineLoops then Nothing
              else case Map.lookup binding.name liftedLocals of
              Just liftedInfo ->
                Just
                  { usedLifted: Array.snoc st.usedLifted { key, name: binding.name, info: liftedInfo }
                  , usedHoisted: st.usedHoisted
                  , rawCaptureKeys: st.rawCaptureKeys <> liftedInfo.captureKeys
                  }
              Nothing ->
                case Map.lookup binding.name moduleFunctions of
                  Just info -> case info.reference of
                    SymbolReference _ ->
                      Just (st { usedHoisted = Array.snoc st.usedHoisted { key, name: binding.name } })
                    _ -> Nothing
                  Nothing -> case Map.lookup binding.name context.directEffects of
                    Just info -> case info.reference of
                      SymbolReference _ | Array.null info.captures ->
                        Just (st { usedHoisted = Array.snoc st.usedHoisted { key, name: binding.name } })
                      _ -> Nothing
                    Nothing -> Just (st { rawCaptureKeys = Array.snoc st.rawCaptureKeys key })
    in
      case foldl classify (Just { usedLifted: [], usedHoisted: [], rawCaptureKeys: [] }) free of
        Nothing -> Nothing
        Just { usedLifted, usedHoisted, rawCaptureKeys } ->
          let
            uniqueCapKeys = Array.nub rawCaptureKeys
            resolveCap key =
              if hasThunkBinding key || Map.member key moduleFunctions then Nothing
              else case Map.lookup key bound of
                Just binding
                  | isConcreteGoType binding.goType
                  , not (isDeferredCellName binding.name)
                  , not (Map.member binding.name moduleFunctions)
                  , not (Map.member binding.name liftedLocals) ->
                      Just { key, binding }
                _ -> Nothing
            resolved = Array.mapMaybe resolveCap uniqueCapKeys
          in
            if Array.length uniqueCapKeys > 8 || Array.length resolved /= Array.length uniqueCapKeys then Nothing
            else
              let
                capParams = Array.mapWithIndex (\i entry -> Tuple ("__cap_" <> show i) entry.binding.goType) resolved
                capNameByKey = Map.fromFoldable (Array.mapWithIndex (\i entry -> Tuple entry.key ("__cap_" <> show i)) resolved)
                liftedBound0 = foldl
                  (\acc (Tuple i entry) -> Map.insert entry.key { name: "__cap_" <> show i, goType: entry.binding.goType } acc)
                  Map.empty
                  (Array.mapWithIndex Tuple resolved)
                liftedBound1 = foldl
                  (\acc u -> Map.insert u.key { name: u.name, goType: TypeValue } acc)
                  liftedBound0
                  usedLifted
                liftedBound2 = foldl
                  (\acc u -> Map.insert u.key { name: u.name, goType: TypeValue } acc)
                  liftedBound1
                  usedHoisted
                liftedBound = bindParameters params liftedBound2
                remappedLifted = foldl
                  (\acc u ->
                    let caps' = map (\ck -> GoVar (fromMaybe "" (Map.lookup ck capNameByKey))) u.info.captureKeys
                    in Map.insert u.name (u.info { captures = caps' }) acc
                  )
                  Map.empty
                  usedLifted
                globalOnlyFunctions = Map.filter (\info -> case info.reference of
                  LocalReference _ -> false
                  _ -> true) moduleFunctions
                liftedCtx = context
                  { depth = 0
                  , bound = liftedBound
                  , moduleFunctions = globalOnlyFunctions
                  , liftedLocals = remappedLifted
                  , inlineLoops = Map.empty
                  , directEffects = DirectEffects.hoistDirectEffects context.directEffects
                  , tcoIdent = Nothing
                  , loopCtx = []
                  , recVars = []
                  , options = { isTail: false, inEffectBlock: false }
                  , mbExpectedExprType = Nothing
                  , mbExpectedGoType = expectedRet
                  }
                resBody = translate liftedCtx 0 body
                resultType = resBody.exprType
                funcBody = GoBlock (iterationBindings params <> flattenStmts resBody.stmts <> [ GoReturn resBody.expr ])
                declRef = unsafePerformEffect do
                  state <- Ref.read codegenStateRef
                  let
                    liftedName = "Call_" <> modNameStr <> "___gopurs_lifted_" <> show state.globalId
                    sym = generated modNameStr liftedName
                    decl = GoFunctionDecl
                      { name: sym
                      , params: capParams <> loopParameters params
                      , result: resultType
                      , body: funcBody
                      }
                  Ref.modify_ (\current -> current
                    { globalId = current.globalId + 1
                    , declarations = current.declarations <> [ decl ]
                    }) codegenStateRef
                  pure (SymbolReference sym)
              in
                Just
                  { ref: declRef
                  , fArgs: map snd params
                  , fRet: resultType
                  , arity: Array.length params
                  , captures: map (\entry -> GoVar entry.binding.name) resolved
                  , captureKeys: map _.key resolved
                  }

isConcreteGoType :: GoType -> Boolean
isConcreteGoType = case _ of
  TypeResults _ -> false
  TypeGenericParam _ -> false
  TypePointer inner -> isConcreteGoType inner
  TypeNativeArray inner -> isConcreteGoType inner
  TypeRecord fields -> Array.all (isConcreteGoType <<< snd) fields
  TypeFunc args ret -> Array.all isConcreteGoType args && isConcreteGoType ret
  TypeStructValue _ args -> Array.all isConcreteGoType args
  TypeChurchSum variants slots -> Array.all (isConcreteGoType <<< snd) variants && Array.all isConcreteGoType slots
  _ -> true

-- The translated body determines the native result. Only the curried wrapper
-- crosses Value. Declarations stay separate so recursive callers can place the
-- whole group's declarations before any assignment captures a peer worker.
-- When a standalone worker does not reference itself (e.g. non-recursive or
-- TCO-rewritten loop), initializing `var name func(...) R = func(...) R { ... }`
-- lets Go statically devirtualize and inline direct calls.
emit :: TranslateExpr -> ExprContext -> String -> Parameters -> Boolean -> Boolean -> Maybe TcoExpr -> ExprResult -> { declarations :: Array GoExpr, assignments :: Array GoExpr, hoisted :: Maybe GoReference }
emit translate context@{ codegenStateRef, modNameStr, bound } name params keepWrapper standalone loopBody result =
  let
    nativeName = workerName modNameStr name
    resultType = result.exprType
    body = flattenStmts result.stmts <> [ GoReturn result.expr ]
    hasBodyLoop = case loopBody of
      Just _ -> SlabLoops.hasContinue name body
      Nothing -> false
    looped = LinearOrdMapLoops.optimize params (Int32Loops.loop name params resultType body)
    closedLoop source =
      let
        allowed = Set.fromFoldable (map fst params)
        free = freeLocalsIn allowed source
        isSelfKey k = case Map.lookup k bound of
          Just b -> b.name == name
          Nothing -> false
      in
        Array.all (\k -> isSelfKey k || Set.member k allowed) (Array.fromFoldable free)
    hoistedHot = case loopBody of
      Just source | standalone && not keepWrapper && closedLoop source ->
        let
          selfTarget = AffineLoops.localTarget bound name
          coldArgs = map (GoVar <<< fst) (loopParameters params)
          makeSplit hotFn =
            let
              coldBody = AffineLoops.wrap translate context selfTarget params resultType source looped
              coldDecl coldName = GoFunctionDecl
                { name: generated modNameStr coldName
                , params: loopParameters params
                , result: resultType
                , body: coldBody
                }
              hotDecl hotName fastBody = GoFunctionDecl
                { name: generated modNameStr hotName
                , params: loopParameters params
                , result: resultType
                , body: fastBody
                }
            in
              unsafePerformEffect do
                state <- Ref.read codegenStateRef
                let
                  coldName = "Call_" <> modNameStr <> "___gopurs_cold_local_" <> show state.globalId
                  hotName = "Call_" <> modNameStr <> "___gopurs_hot_local_" <> show (state.globalId + 1)
                  coldCall = GoCall (GoRef (SymbolReference (generated modNameStr coldName))) coldArgs
                case hotFn selfTarget params resultType source coldCall of
                  Just fastBody -> do
                    Ref.modify_ (\current -> current
                      { globalId = current.globalId + 2
                      , declarations = current.declarations <> [ coldDecl coldName, hotDecl hotName fastBody ]
                      }) codegenStateRef
                    pure (Just (SymbolReference (generated modNameStr hotName)))
                  Nothing -> pure Nothing
        in
          makeSplit (AffineLoops.hot translate context)
      _ -> Nothing
    functionBody = case loopBody of
      Just source | hasBodyLoop -> AffineLoops.wrap translate context (AffineLoops.localTarget bound name) params resultType source looped
      _ -> GoBlock body
    funcTypeStr = "func(" <> String.joinWith ", " (map (goTypeToStr <<< snd) params) <> ") " <> goTypeToStr resultType
    funcLiteral = GoFuncBlock (if hasBodyLoop then loopParameters params else params) [ functionBody ] resultType
    inlineInit = standalone && not (mentionsName nativeName functionBody)
    wrapperDeclarations =
      if keepWrapper then
        [ rawGo ("var " <> name <> " gopurs_runtime.Value")
        , rawGo ("_ = " <> name)
        ]
      else []
    declarations = case hoistedHot of
      Just _ -> []
      Nothing ->
        (if inlineInit then
          [ GoMutate ("var " <> nativeName <> " " <> funcTypeStr) funcLiteral
          , rawGo ("_ = " <> nativeName)
          ]
        else
          [ rawGo ("var " <> nativeName <> " " <> funcTypeStr)
          , rawGo ("_ = " <> nativeName)
          ]) <> wrapperDeclarations
    call = GoCall (GoVar nativeName) (map (\(Tuple param ty) ->
      coerceGoExpr codegenStateRef modNameStr (GoVar (param <> "_loop_val")) TypeValue ty) params)
    boxedResult = boxGoExpr codegenStateRef modNameStr call resultType
    wrapper = if Array.null params then
      curriedFunction [ Tuple "_" TypeValue ] TypeValue (GoBlock [ GoReturn boxedResult ])
      else curriedFunction
        (map (\(Tuple param _) -> Tuple (param <> "_loop_val") TypeValue) params)
        TypeValue
        (GoBlock [ GoReturn boxedResult ])
    assignments = case hoistedHot of
      Just _ -> []
      Nothing ->
        (if inlineInit then [] else [ GoMutate nativeName funcLiteral ])
          <> if keepWrapper then [ GoMutate name wrapper ] else []
  in
    { declarations, assignments, hoisted: hoistedHot }

-- Emit a recursive local worker directly as a top-level Go function
-- declaration (with optional concrete captured parameters), eliminating per-call
-- Go closure allocations and unlocking Go inlining and loop optimizations.
emitTopLevel :: TranslateExpr -> ExprContext -> String -> String -> Parameters -> Maybe TcoExpr -> ExprResult -> GoReference
emitTopLevel translate context symName loopName params loopBody result =
  emitTopLevelWithCaps translate context symName loopName [] params loopBody result

emitTopLevelWithCaps :: TranslateExpr -> ExprContext -> String -> String -> Parameters -> Parameters -> Maybe TcoExpr -> ExprResult -> GoReference
emitTopLevelWithCaps translate context@{ codegenStateRef, modNameStr, bound } symName loopName capParams params loopBody result =
  let
    resultType = result.exprType
    body = flattenStmts result.stmts <> [ GoReturn result.expr ]
    hasBodyLoop = case loopBody of
      Just _ -> SlabLoops.hasContinue loopName body
      Nothing -> false
    looped = LinearOrdMapLoops.optimize params (Int32Loops.loop loopName params resultType body)
    functionBody = case loopBody of
      Just source | hasBodyLoop && Array.null capParams ->
        AffineLoops.wrap translate context (AffineLoops.localTarget bound loopName) params resultType source looped
      Just _ | hasBodyLoop -> looped
      _ -> GoBlock body
    sym = generated modNameStr symName
    decl = GoFunctionDecl
      { name: sym
      , params: capParams <> (if hasBodyLoop then loopParameters params else params)
      , result: resultType
      , body: functionBody
      }
  in
    unsafePerformEffect do
      Ref.modify_ (\current -> current { declarations = current.declarations <> [ decl ] }) codegenStateRef
      pure (SymbolReference sym)

type LocalHoistPlan =
  { capParams :: Parameters
  , capNameByKey :: Map String String
  , outerCaptures :: Array GoExpr
  , outerCaptureKeys :: Array String
  , innerCaptures :: Array GoExpr
  , innerCaptureKeys :: Array String
  , remappedLifted :: Map String LiftedLocal
  , remappedDirect :: Map String DirectEffectInfo
  , baseBound :: LocalEnv
  , hoistGlobalFns :: Map String FunctionInfo
  }

-- Plan lambda-lifting of one or more local functions (pure, direct-effect, or
-- mutually recursive) by resolving every free local variable outside `allowed`
-- into either a transitive call to an already-lifted/hoisted helper or up to 10
-- concrete Go capture parameters (`__cap_0`..`__cap_9`).
planLocalHoist :: ExprContext -> Set String -> Array TcoExpr -> Maybe LocalHoistPlan
planLocalHoist context allowed bodies =
  let
    freeKeys = Array.nub (Array.concatMap (Array.fromFoldable <<< freeLocalsIn allowed) bodies)
    hasThunkBinding key =
      Map.member ("$gopursBoundThunk$" <> key) context.bound
        || Map.member ("$gopursStatelessThunk$" <> key) context.bound
    classifyFree acc key = case acc of
      Nothing -> Nothing
      Just st ->
        if hasThunkBinding key || Map.member key context.moduleFunctions || Map.member key context.inlineLoops then Nothing
        else case Map.lookup key context.bound of
          Nothing -> Nothing
          Just b ->
            if Map.member b.name context.inlineLoops then Nothing
            else case Map.lookup b.name context.liftedLocals of
              Just liftedInfo ->
                Just (st
                  { usedLifted = Array.snoc st.usedLifted { key, name: b.name, info: liftedInfo }
                  , rawCaptureKeys = st.rawCaptureKeys <> liftedInfo.captureKeys
                  })
              Nothing -> case Map.lookup b.name context.directEffects of
                Just info -> case info.reference of
                  SymbolReference _ ->
                    Just (st
                      { usedDirect = Array.snoc st.usedDirect { key, name: b.name, info }
                      , rawCaptureKeys = st.rawCaptureKeys <> info.captureKeys
                      })
                  _ -> Nothing
                Nothing -> case Map.lookup b.name context.moduleFunctions of
                  Just info -> case info.reference of
                    SymbolReference _ ->
                      Just (st { usedHoisted = Array.snoc st.usedHoisted { key, name: b.name } })
                    _ -> Nothing
                  Nothing ->
                    Just (st { rawCaptureKeys = Array.snoc st.rawCaptureKeys key })
  in
    case foldl classifyFree (Just { usedLifted: [], usedDirect: [], usedHoisted: [], rawCaptureKeys: [] }) freeKeys of
      Nothing -> Nothing
      Just st ->
        let
          uniqueCapKeys = Array.nub st.rawCaptureKeys
          resolveCap :: String -> Maybe { key :: String, binding :: LocalBinding }
          resolveCap key =
            if hasThunkBinding key || Map.member key context.moduleFunctions then Nothing
            else case Map.lookup key context.bound of
              Just b
                | isConcreteGoType b.goType
                , not (isDeferredCellName b.name)
                , not (Map.member b.name context.moduleFunctions)
                , not (Map.member b.name context.liftedLocals)
                , not (Map.member b.name context.directEffects) ->
                    Just { key, binding: b }
              _ -> Nothing
          resolved = Array.mapMaybe resolveCap uniqueCapKeys
        in
          if Array.length uniqueCapKeys > 10 || Array.length resolved /= Array.length uniqueCapKeys then Nothing
          else
            let
              capParams = Array.mapWithIndex (\i entry -> Tuple ("__cap_" <> show i) entry.binding.goType) resolved
              capNameByKey = Map.fromFoldable (Array.mapWithIndex (\i entry -> Tuple entry.key ("__cap_" <> show i)) resolved)
              outerCaptures = map (\entry -> GoVar entry.binding.name) resolved
              outerCaptureKeys = map _.key resolved
              innerCaptureKeys = map fst capParams
              innerCaptures = map GoVar innerCaptureKeys
              baseDE = DirectEffects.hoistDirectEffects context.directEffects
              remappedDirect = foldl
                (\acc u ->
                  let capKeys' = map (\ck -> fromMaybe "" (Map.lookup ck capNameByKey)) u.info.captureKeys
                  in Map.insert u.name (u.info { captures = map GoVar capKeys', captureKeys = capKeys' }) acc)
                baseDE
                st.usedDirect
              remappedLifted = foldl
                (\acc u ->
                  let capKeys' = map (\ck -> fromMaybe "" (Map.lookup ck capNameByKey)) u.info.captureKeys
                  in Map.insert u.name (u.info { captures = map GoVar capKeys', captureKeys = capKeys' }) acc)
                Map.empty
                st.usedLifted
              b0 = foldl
                (\acc (Tuple i entry) -> Map.insert entry.key { name: "__cap_" <> show i, goType: entry.binding.goType } acc)
                Map.empty
                (Array.mapWithIndex Tuple resolved)
              b1 = foldl (\acc u -> Map.insert u.key { name: u.name, goType: TypeValue } acc) b0 st.usedLifted
              b2 = foldl (\acc u -> Map.insert u.key { name: u.name, goType: TypeValue } acc) b1 st.usedDirect
              baseBound = foldl (\acc u -> Map.insert u.key { name: u.name, goType: TypeValue } acc) b2 st.usedHoisted
              hoistGlobalFns = Map.filter (\info -> case info.reference of
                LocalReference _ -> false
                _ -> true) context.moduleFunctions
            in
              Just
                { capParams
                , capNameByKey
                , outerCaptures
                , outerCaptureKeys
                , innerCaptures
                , innerCaptureKeys
                , remappedLifted
                , remappedDirect
                , baseBound
                , hoistGlobalFns
                }

-- Build an inlineable Go loop block for a single-call, strictly tail-recursive
-- local LetRec worker. Rewrites top-level GoReturn statements into
-- `<resVar> = expr; goto <doneLabel>` (without touching nested GoFunc literals),
-- eliminating the extra wrapper-to-localrec function call and closure frame.
buildInlineLoop
  :: TranslateExpr
  -> ExprContext
  -> String
  -> String
  -> String
  -> Parameters
  -> TcoExpr
  -> ExprResult
  -> Maybe InlineLoop
buildInlineLoop translate context@{ modNameStr, bound } loopName resVar doneLabel params source result =
  let
    nativeName = workerName modNameStr loopName
    resultType = result.exprType
    body = flattenStmts result.stmts <> [ GoReturn result.expr ]
    hasBodyLoop = SlabLoops.hasContinue loopName body
  in
    if not hasBodyLoop then Nothing
    else
      let
        looped = LinearOrdMapLoops.optimize params (Int32Loops.loop loopName params resultType body)
        functionBody = AffineLoops.wrap translate context (AffineLoops.localTarget bound loopName) params resultType source looped
      in
        if mentionsName nativeName functionBody then Nothing
        else
          let
            rewritten = rewriteLoopReturns doneLabel resVar functionBody
          in
            Just
              { loopParams: loopParameters params
              , loopStmts: rewritten.stmts
              , resVar
              , doneLabel
              , hasGoto: rewritten.hasGoto
              , fArgs: map snd params
              , fRet: resultType
              , arity: Array.length params
              }

rewriteLoopReturns :: String -> String -> GoExpr -> { stmts :: Array GoExpr, hasGoto :: Boolean }
rewriteLoopReturns doneLabel resVar = goStmt
  where
  goStmts stmts = foldl
    (\acc s ->
      let r = goStmt s
      in { stmts: acc.stmts <> r.stmts, hasGoto: acc.hasGoto || r.hasGoto })
    { stmts: [], hasGoto: false }
    stmts
  goStmt = case _ of
    GoReturn e ->
      { stmts: [ GoMutate resVar e, rawGo ("goto " <> doneLabel) ], hasGoto: true }
    GoBlock stmts ->
      goStmts stmts
    GoIfElse cond yes no ->
      let
        ry = goStmts yes
        rn = goStmts no
      in { stmts: [ GoIfElse cond ry.stmts rn.stmts ], hasGoto: ry.hasGoto || rn.hasGoto }
    GoFor lbl stmts ->
      let rs = goStmts stmts
      in { stmts: [ GoFor lbl rs.stmts ], hasGoto: rs.hasGoto }
    GoForRange hdr stmts ->
      let rs = goStmts stmts
      in { stmts: [ GoForRange hdr rs.stmts ], hasGoto: rs.hasGoto }
    other ->
      { stmts: [ other ], hasGoto: false }

mentionsName :: String -> GoExpr -> Boolean
mentionsName target = go
  where
  many exprs = Array.any go exprs
  go = case _ of
    GoVar v -> v == target
    GoRef (LocalReference v) -> v == target
    GoRef _ -> false
    GoString _ -> false
    GoInt _ -> false
    GoCall fn args -> go fn || many args
    GoTypeApply fn _ -> go fn
    GoSelector obj _ -> go obj
    GoBlock stmts -> many stmts
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateDict obj props -> go obj || Array.any (go <<< snd) props
    GoRecordUpdateStatic obj _ updates fallback -> go obj || Array.any (go <<< snd) updates || Array.any (go <<< snd) fallback
    GoRecordUpdateNative _ obj props -> go obj || Array.any (go <<< snd) props
    GoIIFE _ val b -> go val || go b
    GoLetRec binds b -> Array.any (go <<< snd) binds || go b
    GoRecordAccess obj _ -> go obj
    GoStructAccess obj _ -> go obj
    GoRecordFieldAccess obj _ -> go obj
    GoRecordAccessStatic obj _ _ -> go obj
    GoConstructor _ _ _ args -> many args
    GoConstructorDict _ args -> many args
    GoConstructorAccess obj _ _ _ _ -> go obj
    GoBranch branches def -> Array.any (\(Tuple c t) -> go c || go t) branches || go def
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoRaw code -> String.contains (Pattern target) code.text
    GoFor _ stmts -> many stmts
    GoForRange range stmts -> String.contains (Pattern target) range || many stmts
    GoContinue _ -> false
    GoMutate lhs rhs -> String.contains (Pattern target) lhs || go rhs
    GoIfElse c t f -> go c || many t || many f
    GoFuncBlock _ stmts _ -> many stmts
    GoFuncLit _ stmts e _ -> many stmts || go e
    GoStructValue _ _ args -> many args

freeLocalsIn :: Set String -> TcoExpr -> Set String
freeLocalsIn bound (TcoExpr _ syntax) = case syntax of
  Local ident level ->
    let key = localId ident level
    in if Set.member key bound then Set.empty else Set.singleton key
  Let ident level val body ->
    freeLocalsIn bound val <> freeLocalsIn (Set.insert (localId ident level) bound) body
  EffectBind ident level val body ->
    freeLocalsIn bound val <> freeLocalsIn (Set.insert (localId ident level) bound) body
  Abs params body ->
    freeLocalsIn (foldl (\acc (Tuple ident level) -> Set.insert (localId ident level) acc) bound params) body
  UncurriedAbs params body ->
    freeLocalsIn (foldl (\acc (Tuple ident level) -> Set.insert (localId ident level) acc) bound params) body
  UncurriedEffectAbs params body ->
    freeLocalsIn (foldl (\acc (Tuple ident level) -> Set.insert (localId ident level) acc) bound params) body
  LetRec level bindings body ->
    let bound' = foldl (\acc (Tuple ident _) -> Set.insert (localId (Just ident) level) acc) bound bindings
    in foldMap (\(Tuple _ val) -> freeLocalsIn bound' val) bindings <> freeLocalsIn bound' body
  _ -> foldMap (freeLocalsIn bound) syntax
