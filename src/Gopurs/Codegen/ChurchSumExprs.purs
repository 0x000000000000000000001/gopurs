module Gopurs.Codegen.ChurchSumExprs
  ( tryInjection
  , tryUncurriedInjection
  , eliminate
  ) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty (NonEmptyArray, toArray)
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.Tuple (Tuple(..))
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Ast.ChurchSum (ChurchSumLayout)
import Gopurs.Ast.ChurchSum as ChurchSum
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Codegen.CallArguments (applyBoxed)
import Gopurs.Codegen.CallArguments as CallArguments
import Gopurs.Codegen.ControlExprs as ControlExprs
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts, isDeferredCellName)
import Gopurs.Codegen.RecordExprs as RecordExprs
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (Ident, Literal(..), Prop(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator2(..), BackendSyntax(..), Level, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

-- | Try to lower a unary lambda `\handlers -> handlers.<label> payload` whose
-- | target type is a closed-row Church sum into a direct stack-allocated flat
-- | struct literal (zero closure allocation). Only fires when `payload` does
-- | not reference `handlers` and is provably pure and terminating; arbitrary or
-- | lazy/impure closures return `Nothing` so normal closure translation + tag-0
-- | fallback wrapping preserves exact call-by-value semantics.
tryInjection
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> TcoExpr
  -> NonEmptyArray (Tuple (Maybe Ident) Level)
  -> TcoExpr
  -> Maybe ExprResult
tryInjection translate context nextId tcoExpr args body
  | NEA.length args /= 1 = Nothing
  | otherwise =
      let Tuple _ hLvl = NEA.head args
      in lowerInjection translate context nextId tcoExpr hLvl body

tryUncurriedInjection
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> TcoExpr
  -> Array (Tuple (Maybe Ident) Level)
  -> TcoExpr
  -> Maybe ExprResult
tryUncurriedInjection translate context nextId tcoExpr args body = case args of
  [ Tuple _ hLvl ] -> lowerInjection translate context nextId tcoExpr hLvl body
  _ -> Nothing

lowerInjection
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> TcoExpr
  -> Level
  -> TcoExpr
  -> Maybe ExprResult
lowerInjection translate context@{ codegenStateRef, modNameStr } nextId tcoExpr hLvl body = do
  Tuple variants slots <- targetChurchSum context tcoExpr
  layout <- ChurchSum.computeLayout variants
  Tuple label payloadExpr <- matchInjectionBody hLvl body
  variant <- Array.find (\v -> v.label == label) layout.variants
  if mentionsLevel hLvl payloadExpr || not (isPureTerminatingExpr payloadExpr) then
    Nothing
  else
    let
      payloadCtx = (childContext context Nothing) { mbExpectedGoType = Just variant.payloadType }
      resPayload = translate payloadCtx nextId payloadExpr
      coerced = coerceGoExpr codegenStateRef modNameStr resPayload.expr resPayload.exprType variant.payloadType
      needsBind = case variant.flatLeaves, coerced of
        Just leaves, GoVar _ | Array.length leaves > 1 -> false
        Just leaves, _ | Array.length leaves > 1 -> true
        _, _ -> false
      Tuple bindStmt (Tuple payloadRef nextId') =
        if needsBind then
          let pVar = "__cs_p_" <> show resPayload.nextId
          in Tuple (StmtLeaf (GoAssign pVar coerced)) (Tuple (GoVar pVar) (resPayload.nextId + 1))
        else
          Tuple StmtEmpty (Tuple coerced resPayload.nextId)
      packed = ChurchSum.packIntoStruct (boxGoExpr codegenStateRef modNameStr) layout variant payloadRef
    in
      Just
        { stmts: resPayload.stmts <> bindStmt
        , expr: packed
        , exprType: TypeChurchSum variants slots
        , nextId: nextId'
        }

targetChurchSum :: ExprContext -> TcoExpr -> Maybe (Tuple (Array (Tuple String GoType)) (Array GoType))
targetChurchSum { metadata, modNameStr, mbExpectedExprType, mbExpectedGoType } tcoExpr =
  case mbExpectedGoType of
    Just (TypeChurchSum variants slots) -> Just (Tuple variants slots)
    _ -> case mbExpectedExprType >>= \ty -> toChurch (goTypeOf metadata modNameStr ty) of
      Just found -> Just found
      Nothing -> toChurch (goTypeOf metadata modNameStr (getExprType tcoExpr))
  where
  toChurch = case _ of
    TypeChurchSum variants slots -> Just (Tuple variants slots)
    _ -> Nothing

matchInjectionBody :: Level -> TcoExpr -> Maybe (Tuple String TcoExpr)
matchInjectionBody hLvl expr = case unwrapTcoExpr expr of
  App callee args | NEA.length args == 1 -> do
    label <- matchHandlerProp hLvl callee
    pure (Tuple label (NEA.head args))
  UncurriedApp callee [ arg ] -> do
    label <- matchHandlerProp hLvl callee
    pure (Tuple label arg)
  _ -> Nothing

matchHandlerProp :: Level -> TcoExpr -> Maybe String
matchHandlerProp hLvl expr = case unwrapTcoExpr expr of
  Accessor target (GetProp label) -> case unwrapTcoExpr target of
    Local _ lvl | lvl == hLvl -> Just label
    _ -> Nothing
  _ -> Nothing

mentionsLevel :: Level -> TcoExpr -> Boolean
mentionsLevel target (TcoExpr _ syn) = case syn of
  Local _ lvl -> lvl == target
  _ -> Syn.anySyntaxChild (mentionsLevel target) syn

-- | Conservative purity and termination check for evaluating a Church-sum
-- | payload eagerly at injection time instead of lazily at elimination time.
isPureTerminatingExpr :: TcoExpr -> Boolean
isPureTerminatingExpr (TcoExpr _ syn) = case syn of
  Lit (LitInt _) -> true
  Lit (LitNumber _) -> true
  Lit (LitString _) -> true
  Lit (LitChar _) -> true
  Lit (LitBoolean _) -> true
  Lit (LitArray xs) -> Array.all isPureTerminatingExpr xs
  Lit (LitRecord props) -> Array.all (\(Prop _ e) -> isPureTerminatingExpr e) props
  Local _ _ -> true
  CtorDef _ _ _ _ -> true
  CtorSaturated _ _ _ _ fields -> Array.all (\(Tuple _ e) -> isPureTerminatingExpr e) fields
  Accessor e _ -> isPureTerminatingExpr e
  Update e props -> isPureTerminatingExpr e && Array.all (\(Prop _ v) -> isPureTerminatingExpr v) props
  Typed _ inner -> isPureTerminatingExpr inner
  Syn.TypeApp inner _ -> isPureTerminatingExpr inner
  Let _ _ val body -> isPureTerminatingExpr val && isPureTerminatingExpr body
  Branch branches def ->
    Array.all (\(Pair c b) -> isPureTerminatingExpr c && isPureTerminatingExpr b) (toArray branches)
      && isPureTerminatingExpr def
  PrimOp op -> case op of
    Op1 _ a -> isPureTerminatingExpr a
    Op2 OpArrayIndex _ _ -> false
    Op2 _ a b -> isPureTerminatingExpr a && isPureTerminatingExpr b
  _ -> false

data ClassifiedHandler
  = InlineLam { param :: Tuple (Maybe Ident) Level, body :: TcoExpr, origExpr :: TcoExpr }
  | PreEvaled { varName :: String, goType :: GoType }

extractUnaryLambda :: TcoExpr -> Maybe { param :: Tuple (Maybe Ident) Level, body :: TcoExpr }
extractUnaryLambda expr = case unwrapTcoExpr expr of
  Abs params body | NEA.length params == 1 -> Just { param: NEA.head params, body }
  UncurriedAbs [ param ] body -> Just { param, body }
  _ -> Nothing

-- | Lower application of a `TypeChurchSum` value to its handler record (plus
-- | any over-applied arguments) into a direct Go `switch` on the variant tag,
-- | inlining literal lambda handlers with zero closure allocations and falling
-- | back to an outlined `//go:noinline` helper for tag-0 closures in `default:`.
eliminate
  :: TranslateExpr
  -> ExprContext
  -> ExprResult
  -> Array (Tuple String GoType)
  -> Array GoType
  -> Array TcoExpr
  -> ExprResult
eliminate translate context@{ codegenStateRef, modNameStr } resFn variants _ args =
  case Array.uncons args, ChurchSum.computeLayout variants of
    Just { head: handlersArg, tail: extraArgs }, Just layout ->
      let
        Tuple csVar (Tuple bindCs nextId0) = case resFn.expr of
          GoVar existing -> Tuple existing (Tuple resFn.stmts resFn.nextId)
          _ ->
            let
              name = "__cs_val_" <> show resFn.nextId
              stmts = resFn.stmts <> StmtLeaf (GoAssign name resFn.expr) <> StmtLeaf (rawGo ("_ = " <> name))
            in Tuple name (Tuple stmts (resFn.nextId + 1))
        targetRetGo =
          if not (Array.null extraArgs) then Just TypeValue
          else context.mbExpectedGoType
        elimRes = case unwrapTcoExpr handlersArg of
          Lit (LitRecord props) ->
            fromMaybe (eliminateDynamic translate context layout csVar bindCs nextId0 targetRetGo handlersArg)
              (eliminateLiteralRecord translate context layout csVar bindCs nextId0 targetRetGo props)
          _ ->
            eliminateDynamic translate context layout csVar bindCs nextId0 targetRetGo handlersArg
      in
        if Array.null extraArgs then elimRes
        else
          let
            translatedExtra = translateExtraArgs translate context elimRes.stmts elimRes.nextId extraArgs
            boxedArgs = CallArguments.boxRemaining context 0 translatedExtra
            applied = applyBoxed (boxGoExpr codegenStateRef modNameStr elimRes.expr elimRes.exprType) boxedArgs
          in
            { stmts: translatedExtra.stmts, expr: applied, exprType: TypeValue, nextId: translatedExtra.nextId }
    _, _ ->
      let
        translated = translateExtraArgs translate context resFn.stmts resFn.nextId args
        boxedArgs = CallArguments.boxRemaining context 0 translated
        applied = applyBoxed (boxGoExpr codegenStateRef modNameStr resFn.expr resFn.exprType) boxedArgs
      in
        { stmts: translated.stmts, expr: applied, exprType: TypeValue, nextId: translated.nextId }

translateExtraArgs
  :: TranslateExpr
  -> ExprContext
  -> StmtTree
  -> Int
  -> Array TcoExpr
  -> CallArguments.Arguments
translateExtraArgs translate context initialStmts initialNextId extraArgs =
  foldl
    ( \acc arg ->
        let res = translate (childContext context Nothing) acc.nextId arg
        in
          { stmts: acc.stmts <> res.stmts
          , exprs: Array.snoc acc.exprs res.expr
          , exprTypes: Array.snoc acc.exprTypes res.exprType
          , nextId: res.nextId
          }
    )
    { stmts: initialStmts, exprs: [], exprTypes: [], nextId: initialNextId }
    extraArgs

derefFallbackPtr :: String -> GoExpr -> Array GoExpr
derefFallbackPtr valVar ptrExpr =
  [ rawGo ("var " <> valVar <> " gopurs_runtime.Value")
  , GoIfElse (GoBinOp "!=" ptrExpr (rawGo "nil"))
      [ GoMutate valVar (GoPrefixOp "*" ptrExpr) ]
      []
  ]

eliminateLiteralRecord
  :: TranslateExpr
  -> ExprContext
  -> ChurchSumLayout
  -> String
  -> StmtTree
  -> Int
  -> Maybe GoType
  -> Array (Prop TcoExpr)
  -> Maybe ExprResult
eliminateLiteralRecord translate context@{ codegenStateRef, modNameStr } layout csVar bindCs nextId0 targetRetGo rawProps =
  let
    sortedProps = Array.sortBy (comparing \(Prop k _) -> k) rawProps
    visibleProps = Array.nubBy (comparing \(Prop k _) -> k) sortedProps
    propMap = Map.fromFoldable (map (\(Prop k e) -> Tuple k e) visibleProps)
    allCovered = Array.all (\v -> Map.member v.label propMap) layout.variants
  in
    if not allCovered then Nothing
    else
      let
        -- Step 1: Evaluate non-lambda handler fields before the switch to
        -- preserve strict call-by-value order and side effects.
        preEvaled = foldl
          ( \acc (Prop k e) -> case extractUnaryLambda e of
              Just { param, body } ->
                acc { classified = Map.insert k (InlineLam { param, body, origExpr: e }) acc.classified }
              Nothing ->
                let
                  hRes = translate (childContext context Nothing) acc.nextId e
                  hVar = "__cs_h_" <> show hRes.nextId
                in
                  { stmts: acc.stmts <> hRes.stmts <> StmtLeaf (GoAssign hVar hRes.expr) <> StmtLeaf (rawGo ("_ = " <> hVar))
                  , classified: Map.insert k (PreEvaled { varName: hVar, goType: hRes.exprType }) acc.classified
                  , nextId: hRes.nextId + 1
                  }
          )
          { stmts: StmtEmpty, classified: Map.empty :: Map String ClassifiedHandler, nextId: nextId0 }
          visibleProps

        -- Step 2: Translate each variant case body directly with unpacked payload.
        caseCompiled = foldl
          ( \acc variant ->
              let
                payloadExpr = ChurchSum.unpackFromStruct
                  (\e t -> coerceGoExpr codegenStateRef modNameStr e TypeValue t)
                  layout variant (GoVar csVar)
              in
                case Map.lookup variant.label preEvaled.classified of
                  Just (InlineLam { param: Tuple mbIdent pLvl, body }) ->
                    let
                      pKey = localId mbIdent pLvl
                      pVar = "__cs_p_" <> show acc.nextId
                      bindP = StmtLeaf (GoAssign pVar payloadExpr) <> StmtLeaf (rawGo ("_ = " <> pVar))
                      caseCtx = (childContext context Nothing)
                        { bound = Map.insert pKey { name: pVar, goType: variant.payloadType } context.bound
                        , mbExpectedGoType = targetRetGo
                        }
                      resBody = translate caseCtx (acc.nextId + 1) body
                    in
                      { cases: Array.snoc acc.cases
                          { tag: variant.tag
                          , stmts: bindP <> resBody.stmts
                          , expr: resBody.expr
                          , exprType: resBody.exprType
                          }
                      , nextId: resBody.nextId
                      }
                  Just (PreEvaled { varName, goType }) ->
                    let
                      Tuple callExpr callTy = case goType of
                        TypeFunc [ aTy ] rTy ->
                          Tuple
                            (GoCall (GoVar varName) [ coerceGoExpr codegenStateRef modNameStr payloadExpr variant.payloadType aTy ])
                            rTy
                        _ ->
                          Tuple
                            ( GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
                                [ boxGoExpr codegenStateRef modNameStr (GoVar varName) goType
                                , boxGoExpr codegenStateRef modNameStr payloadExpr variant.payloadType
                                ]
                            )
                            TypeValue
                    in
                      { cases: Array.snoc acc.cases
                          { tag: variant.tag
                          , stmts: StmtEmpty
                          , expr: callExpr
                          , exprType: callTy
                          }
                      , nextId: acc.nextId
                      }
                  Nothing -> acc
          )
          { cases: [], nextId: preEvaled.nextId }
          layout.variants

        -- Step 3: Unify result Go type across all variant cases.
        resultGoType = case targetRetGo of
          Just t -> t
          Nothing -> inferUnifiedType (map _.exprType caseCompiled.cases)

        fallbackPtrExpr = GoSelector (GoVar csVar) ("V" <> show layout.fallbackSlot)

        -- Step 4: Prefer outlining the cold tag-0 fallback into a `//go:noinline`
        -- helper so closure construction and heap writes never inflate the hot
        -- switch function's stack frame or Go inline cost.
        Tuple defaultStmts (Tuple defaultExpr nextIdAfterDefault) =
          case outlineColdFallback translate context visibleProps preEvaled.classified fallbackPtrExpr resultGoType of
            Just coldCall ->
              Tuple StmtEmpty (Tuple coldCall caseCompiled.nextId)
            Nothing ->
              let
                built = buildInlineFallback translate context visibleProps preEvaled.classified caseCompiled.nextId
                fbValVar = "__cs_fb_" <> show built.nextId
                fbDerefStmts = foldl (\a s -> a <> StmtLeaf s) StmtEmpty (derefFallbackPtr fbValVar fallbackPtrExpr)
                boxedHandlersRec = (RecordExprs.literal TypeValue built.fields).expr
                fallbackApply = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar fbValVar, boxedHandlersRec ]
                coercedDef = coerceGoExpr codegenStateRef modNameStr fallbackApply TypeValue resultGoType
              in
                Tuple (fbDerefStmts <> built.stmts) (Tuple coercedDef (built.nextId + 1))

        resVar = "__cs_res_" <> show nextIdAfterDefault
        declRes = StmtLeaf (rawGo ("var " <> resVar <> " " <> goTypeToStr resultGoType))
        caseStmts = foldl
          ( \acc c ->
              let coerced = coerceGoExpr codegenStateRef modNameStr c.expr c.exprType resultGoType
              in acc
                <> StmtLeaf (rawGo ("case " <> show c.tag <> ":"))
                <> c.stmts
                <> StmtLeaf (GoMutate resVar coerced)
          )
          StmtEmpty
          caseCompiled.cases
        switchTree =
          StmtLeaf (rawGo ("switch " <> csVar <> ".V" <> show layout.tagSlot <> " {"))
            <> caseStmts
            <> StmtLeaf (rawGo "default:")
            <> defaultStmts
            <> StmtLeaf (GoMutate resVar defaultExpr)
            <> StmtLeaf (rawGo "}")
      in
        Just
          { stmts: bindCs <> preEvaled.stmts <> declRes <> switchTree
          , expr: GoVar resVar
          , exprType: resultGoType
          , nextId: nextIdAfterDefault + 1
          }

buildInlineFallback
  :: TranslateExpr
  -> ExprContext
  -> Array (Prop TcoExpr)
  -> Map String ClassifiedHandler
  -> Int
  -> { stmts :: StmtTree, fields :: Array (Tuple String GoExpr), nextId :: Int }
buildInlineFallback translate context@{ codegenStateRef, modNameStr } visibleProps classified startNextId =
  foldl
    ( \acc (Prop k _) -> case Map.lookup k classified of
        Just (InlineLam { origExpr }) ->
          let
            hRes = translate (childContext context Nothing) acc.nextId origExpr
            boxed = boxGoExpr codegenStateRef modNameStr hRes.expr hRes.exprType
          in
            { stmts: acc.stmts <> hRes.stmts
            , fields: Array.snoc acc.fields (Tuple k boxed)
            , nextId: hRes.nextId
            }
        Just (PreEvaled { varName, goType }) ->
          let boxed = boxGoExpr codegenStateRef modNameStr (GoVar varName) goType
          in acc { fields = Array.snoc acc.fields (Tuple k boxed) }
        Nothing -> acc
    )
    { stmts: StmtEmpty, fields: [], nextId: startNextId }
    visibleProps

outlineColdFallback
  :: TranslateExpr
  -> ExprContext
  -> Array (Prop TcoExpr)
  -> Map String ClassifiedHandler
  -> GoExpr
  -> GoType
  -> Maybe GoExpr
outlineColdFallback translate context@{ codegenStateRef, modNameStr, bound, moduleFunctions } visibleProps classified fallbackPtrExpr resultGoType
  | not (isConcreteGoType resultGoType) = Nothing
  | otherwise =
      let
        inlineExprs = Array.mapMaybe
          (\(Prop k _) -> case Map.lookup k classified of
            Just (InlineLam { origExpr }) -> Just origExpr
            _ -> Nothing)
          visibleProps
        preEvalList = Array.mapMaybe
          (\(Prop k _) -> case Map.lookup k classified of
            Just (PreEvaled info) -> Just { key: k, info }
            _ -> Nothing)
          visibleProps
        freeKeys = Array.fromFoldable (foldl (\s e -> Set.union s (ControlExprs.freeLocals Set.empty e)) Set.empty inlineExprs)
        hasThunkBinding key =
          Map.member ("$gopursBoundThunk$" <> key) bound
            || Map.member ("$gopursStatelessThunk$" <> key) bound
        resolve key =
          if hasThunkBinding key || Map.member key moduleFunctions || Map.member key context.liftedLocals || Map.member key context.inlineLoops then Nothing
          else case Map.lookup key bound of
            Just binding
              | isConcreteGoType binding.goType
              , not (isDeferredCellName binding.name)
              , not (Map.member binding.name moduleFunctions)
              , not (Map.member binding.name context.liftedLocals)
              , not (Map.member binding.name context.inlineLoops) ->
                  Just { key, binding }
            _ -> Nothing
        resolvedFree = Array.mapMaybe resolve freeKeys
        allPreConcrete = Array.all (\p -> isConcreteGoType p.info.goType) preEvalList
      in
        if Array.length freeKeys > 6
          || Array.length preEvalList > 6
          || Array.length resolvedFree /= Array.length freeKeys
          || not allPreConcrete then
          Nothing
        else
          let
            freeParams = Array.mapWithIndex (\idx entry -> Tuple ("cold_arg_" <> show idx) entry.binding.goType) resolvedFree
            preParams = Array.mapWithIndex (\idx entry -> Tuple ("cold_h_" <> show idx) entry.info.goType) preEvalList
            coldBound = Array.foldl
              (\acc (Tuple idx entry) -> Map.insert entry.key { name: "cold_arg_" <> show idx, goType: entry.binding.goType } acc)
              Map.empty
              (Array.mapWithIndex Tuple resolvedFree)
            coldClassified = foldl
              (\acc (Tuple idx entry) -> Map.insert entry.key (PreEvaled (entry.info { varName = "cold_h_" <> show idx })) acc)
              classified
              (Array.mapWithIndex Tuple preEvalList)
            coldModuleFunctions = Map.filter (\info -> case info.reference of
              LocalReference _ -> false
              _ -> true) moduleFunctions
            coldContext = context
              { bound = coldBound
              , moduleFunctions = coldModuleFunctions
              , liftedLocals = Map.empty
              , inlineLoops = Map.empty
              , directEffects = Map.filter (\info -> case info.reference of
                  LocalReference _ -> false
                  _ -> true) context.directEffects
              , depth = 0
              , tcoIdent = Nothing
              , loopCtx = []
              , recVars = []
              , options = { isTail: false, inEffectBlock: false }
              , mbExpectedExprType = Nothing
              , mbExpectedGoType = Nothing
              }
            built = buildInlineFallback translate coldContext visibleProps coldClassified 0
            boxedHandlersRec = (RecordExprs.literal TypeValue built.fields).expr
            fallbackApply = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar "_fbVal", boxedHandlersRec ]
            coercedRet = coerceGoExpr codegenStateRef modNameStr fallbackApply TypeValue resultGoType
            allParams = [ Tuple "_fbPtr" (TypePointer TypeValue) ] <> freeParams <> preParams
            allArgs = [ fallbackPtrExpr ] <> map (\e -> GoVar e.binding.name) resolvedFree <> map (\e -> GoVar e.info.varName) preEvalList
            bodyStmts = derefFallbackPtr "_fbVal" (GoVar "_fbPtr") <> flattenStmts built.stmts <> [ GoReturn coercedRet ]
          in
            Just (unsafePerformEffect do
              state <- Ref.read codegenStateRef
              let
                coldName = "Call_" <> modNameStr <> "___gopurs_cold_church_fallback_" <> show state.globalId
                decl = GoFunctionDecl
                  { name: generated modNameStr coldName
                  , params: allParams
                  , result: resultGoType
                  , body: GoBlock bodyStmts
                  }
              Ref.modify_ (\current -> current
                { globalId = current.globalId + 1
                , declarations = current.declarations <> [ decl ]
                }) codegenStateRef
              pure (GoCall (GoRef (SymbolReference (generated modNameStr coldName))) allArgs))

eliminateDynamic
  :: TranslateExpr
  -> ExprContext
  -> ChurchSumLayout
  -> String
  -> StmtTree
  -> Int
  -> Maybe GoType
  -> TcoExpr
  -> ExprResult
eliminateDynamic translate context@{ codegenStateRef, modNameStr } layout csVar bindCs nextId0 targetRetGo handlersArg =
  let
    hRes = translate (childContext context Nothing) nextId0 handlersArg
    hVar = "__cs_h_" <> show hRes.nextId
    bindH = hRes.stmts <> StmtLeaf (GoAssign hVar hRes.expr) <> StmtLeaf (rawGo ("_ = " <> hVar))
    resultGoType = fromMaybe TypeValue targetRetGo
    recFieldTypes = case hRes.exprType of
      TypeRecord fs -> Just (Map.fromFoldable fs)
      _ -> Nothing
    resVar = "__cs_res_" <> show (hRes.nextId + 1)
    declRes = StmtLeaf (rawGo ("var " <> resVar <> " " <> goTypeToStr resultGoType))
    variantCase variant =
      let
        payloadExpr = ChurchSum.unpackFromStruct
          (\e t -> coerceGoExpr codegenStateRef modNameStr e TypeValue t)
          layout variant (GoVar csVar)
        Tuple fnExpr fnGoTy = case recFieldTypes >>= Map.lookup variant.label of
          Just fTy -> Tuple (GoRecordFieldAccess (GoVar hVar) variant.label) fTy
          Nothing ->
            Tuple
              ( GoCall (GoSelector (GoVar "gopurs_runtime") "RecordGet")
                  [ boxGoExpr codegenStateRef modNameStr (GoVar hVar) hRes.exprType
                  , GoString variant.label
                  ]
              )
              TypeValue
        Tuple callExpr callTy = case fnGoTy of
          TypeFunc [ aTy ] rTy ->
            Tuple
              (GoCall fnExpr [ coerceGoExpr codegenStateRef modNameStr payloadExpr variant.payloadType aTy ])
              rTy
          _ ->
            Tuple
              ( GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
                  [ boxGoExpr codegenStateRef modNameStr fnExpr fnGoTy
                  , boxGoExpr codegenStateRef modNameStr payloadExpr variant.payloadType
                  ]
              )
              TypeValue
        coerced = coerceGoExpr codegenStateRef modNameStr callExpr callTy resultGoType
      in
        StmtLeaf (rawGo ("case " <> show variant.tag <> ":"))
          <> StmtLeaf (GoMutate resVar coerced)
    fbValVar = "__cs_fb_" <> show (hRes.nextId + 2)
    fbPtrExpr = GoSelector (GoVar csVar) ("V" <> show layout.fallbackSlot)
    fbDerefStmts = foldl (\a s -> a <> StmtLeaf s) StmtEmpty (derefFallbackPtr fbValVar fbPtrExpr)
    fallbackApply = GoCall (GoSelector (GoVar "gopurs_runtime") "Apply")
      [ GoVar fbValVar
      , boxGoExpr codegenStateRef modNameStr (GoVar hVar) hRes.exprType
      ]
    defaultExpr = coerceGoExpr codegenStateRef modNameStr fallbackApply TypeValue resultGoType
    switchTree =
      StmtLeaf (rawGo ("switch " <> csVar <> ".V" <> show layout.tagSlot <> " {"))
        <> foldl (\acc v -> acc <> variantCase v) StmtEmpty layout.variants
        <> StmtLeaf (rawGo "default:")
        <> fbDerefStmts
        <> StmtLeaf (GoMutate resVar defaultExpr)
        <> StmtLeaf (rawGo "}")
  in
    { stmts: bindCs <> bindH <> declRes <> switchTree
    , expr: GoVar resVar
    , exprType: resultGoType
    , nextId: hRes.nextId + 3
    }

inferUnifiedType :: Array GoType -> GoType
inferUnifiedType types = case Array.head types of
  Just first | first /= TypeValue && isConcreteGoType first ->
    let firstStr = goTypeToStr first
    in if Array.all (\t -> goTypeToStr t == firstStr) types then first else TypeValue
  _ -> TypeValue

isConcreteGoType :: GoType -> Boolean
isConcreteGoType = case _ of
  TypeResults _ -> false
  TypeGenericParam _ -> false
  TypePointer inner -> isConcreteGoType inner
  TypeNativeArray inner -> isConcreteGoType inner
  TypeRecord fields -> Array.all (\(Tuple _ t) -> isConcreteGoType t) fields
  TypeFunc args ret -> Array.all isConcreteGoType args && isConcreteGoType ret
  TypeStructValue _ args -> Array.all isConcreteGoType args
  TypeChurchSum variants slots -> Array.all (\(Tuple _ t) -> isConcreteGoType t) variants && Array.all isConcreteGoType slots
  _ -> true
