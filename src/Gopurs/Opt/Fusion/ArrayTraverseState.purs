module Gopurs.Opt.Fusion.ArrayTraverseState
  ( emit
  , analyzeLocalStateIdentityDicts
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Metadata.AdtMetadata (PointerAdtPaths)
import Gopurs.Intrinsics.ArrayIntrinsics.Callback as Callback
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ExprAnalysis (extractFuncType, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), constructorNames, goTypeToStr, rawGo, structPointer)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoTypes (appliedAdt, goTypeOf)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Prop(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetCtorField, GetProp), BackendSyntax(Abs, Accessor, CtorSaturated, EffectBind, EffectDefer, EffectPure, Let, Lit, Local, PrimEffect, UncurriedAbs, UncurriedEffectApp), Level)

type StateTraversal =
  { indexed :: Boolean
  , callbackOffset :: Int
  , stateExprTy :: ExprType
  , args :: Array TcoExpr
  }

type InlineStateLambda =
  { idxParam :: Maybe (Tuple (Maybe Ident) Level)
  , elemParam :: Tuple (Maybe Ident) Level
  , outerLets :: Array { mbId :: Maybe Ident, lvl :: Level, val :: TcoExpr }
  , stateParam :: Tuple (Maybe Ident) Level
  , body :: TcoExpr
  }

-- | Fuse `Data.Traversable.traverse` / `Data.TraversableWithIndex.traverseWithIndex`
-- | on `Array` with the canonical `Applicative (StateT s Identity)` (`State s`)
-- | instance into a strict left-to-right loop threading state `s` directly.
-- | Eliminates `traverseArrayImpl`'s binary-tree applicative closures and
-- | intermediate array concatenations while preserving exact evaluation order.
emit :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array TcoExpr -> Maybe ExprResult
emit translate context nextId fn args = do
  guard (Map.member "Data_Tuple.Tuple" context.metadata.ctorTypes)
  traversal <- recognize context.modNameStr context.localStateIdentityDicts fn args
  let
    cbIdx = traversal.callbackOffset
    arrIdx = cbIdx + 1
    stateIdx = cbIdx + 2
  cbArg <- Array.index traversal.args cbIdx
  arrArg <- Array.index traversal.args arrIdx
  let mbInitStateArg = Array.index traversal.args stateIdx
  pure (emitLoop translate context nextId traversal cbArg arrArg mbInitStateArg)

recognize :: String -> Map.Map String ExprType -> TcoExpr -> Array TcoExpr -> Maybe StateTraversal
recognize modNameStr localStateDicts fn args = do
  tr <- recognizeForm modNameStr localStateDicts fn args
  let n = Array.length tr.args
  guard (n == tr.callbackOffset + 2 || n == tr.callbackOffset + 3)
  pure tr

recognizeForm :: String -> Map.Map String ExprType -> TcoExpr -> Array TcoExpr -> Maybe StateTraversal
recognizeForm modNameStr localStateDicts fn args = case unwrapTcoExpr fn of
  Accessor dictionary acc | isTraverseField acc -> do
    guard (isNamed "Data.Traversable" "traversableArray" dictionary)
    applicative <- Array.index args 0
    stateExprTy <- matchStateIdentityApplicative modNameStr localStateDicts applicative
    pure { indexed: false, callbackOffset: 1, stateExprTy, args }
  Accessor dictionary acc | isTraverseWithIndexField acc -> do
    guard (isNamed "Data.TraversableWithIndex" "traversableWithIndexArray" dictionary)
    applicative <- Array.index args 0
    stateExprTy <- matchStateIdentityApplicative modNameStr localStateDicts applicative
    pure { indexed: true, callbackOffset: 1, stateExprTy, args }
  _ -> do
    { mbMod, name } <- qualifiedTarget fn
    let indexed = mbMod == Just (ModuleName "Data.TraversableWithIndex")
    guard (if indexed then name == "traverseWithIndexDefault" || name == "traverseWithIndex"
      else mbMod == Just (ModuleName "Data.Traversable") && name == "traverse")
    dictionary <- Array.index args 0
    applicative <- Array.index args 1
    guard (if indexed then isNamed "Data.TraversableWithIndex" "traversableWithIndexArray" dictionary
      else isNamed "Data.Traversable" "traversableArray" dictionary)
    stateExprTy <- matchStateIdentityApplicative modNameStr localStateDicts applicative
    pure { indexed, callbackOffset: 2, stateExprTy, args }
  where
  isTraverseField = case _ of
    GetProp "traverse" -> true
    GetCtorField _ _ _ (Ident c) field idx ->
      field == "traverse" || ((c == "Traversable" || c == "Traversable$Dict") && idx == 3)
    _ -> false
  isTraverseWithIndexField = case _ of
    GetProp "traverseWithIndex" -> true
    GetCtorField _ _ _ (Ident c) field idx ->
      field == "traverseWithIndex" || ((c == "TraversableWithIndex" || c == "TraversableWithIndex$Dict") && idx == 3)
    _ -> false

isNamed :: String -> String -> TcoExpr -> Boolean
isNamed mod name expr = case qualifiedTarget expr of
  Just target -> target.mbMod == Just (ModuleName mod) && target.name == name
  Nothing -> false

isLocalTarget :: String -> TcoExpr -> Maybe String
isLocalTarget modNameStr expr = do
  target <- qualifiedTarget expr
  let
    sameMod = case target.mbMod of
      Nothing -> true
      Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m == modNameStr
  guard sameMod
  pure target.name

isApplyStateIdentityExpr :: TcoExpr -> Boolean
isApplyStateIdentityExpr expr =
  let
    Tuple h spine = collectGoSpine expr
    spArgs = getGoSpineArgs spine
  in
    isNamed "Control.Monad.State.Trans" "applyStateT" h
      && case spArgs of
        [ inner ] -> isNamed "Data.Identity" "monadIdentity" inner
        _ -> false

isApplicativeStateIdentityExpr :: TcoExpr -> Boolean
isApplicativeStateIdentityExpr expr =
  let
    Tuple h spine = collectGoSpine expr
    spArgs = getGoSpineArgs spine
  in
    isNamed "Control.Monad.State.Trans" "applicativeStateT" h
      && case spArgs of
        [ inner ] -> isNamed "Data.Identity" "monadIdentity" inner
        _ -> false

analyzeLocalStateIdentityDicts :: forall r. String -> Array { bindings :: Array (Tuple Ident TcoExpr) | r } -> Map.Map String ExprType
analyzeLocalStateIdentityDicts modNameStr groups =
  let
    allBinds = Array.concatMap _.bindings groups
    applyDicts = foldl
      (\acc (Tuple (Ident name) val) ->
        if isApplyStateIdentityExpr val then Set.insert name acc else acc)
      Set.empty
      allBinds
    isKnownApply e =
      isApplyStateIdentityExpr e
        || case isLocalTarget modNameStr e of
          Just n -> Set.member n applyDicts
          Nothing -> false
    isApply0Thunk e = case unwrapTcoExpr e of
      Abs params body ->
        let grouped = collectCurriedAbs params body
        in NEA.length grouped.args == 1 && isKnownApply grouped.body
      UncurriedAbs [ _ ] body -> isKnownApply body
      _ -> false
    isStatePureFn e = case unwrapTcoExpr e of
      Abs params body ->
        let grouped = collectCurriedAbs params body
        in case NEA.toArray grouped.args of
          [ Tuple _ aLvl, Tuple _ sLvl ] -> isTupleOfLocals aLvl sLvl grouped.body
          _ -> false
      UncurriedAbs [ Tuple _ aLvl, Tuple _ sLvl ] body -> isTupleOfLocals aLvl sLvl body
      _ -> false
    isTupleOfLocals aLvl sLvl body = case unwrapTcoExpr body of
      CtorSaturated _ _ _ (Ident "Tuple") [ Tuple _ e0, Tuple _ e1 ] ->
        isLocalLvl aLvl e0 && isLocalLvl sLvl e1
      _ -> false
    isLocalLvl lvl e = case unwrapTcoExpr e of
      Local _ l -> l == lvl
      _ -> false
    isInlinedStateAppDict val = case unwrapTcoExpr val of
      Lit (LitRecord props) ->
        let
          findProp k = Array.findMap (\(Prop p v) -> if p == k then Just v else Nothing) props
        in
          case findProp "Apply0", findProp "pure" of
            Just a0, Just p -> isApply0Thunk a0 && isStatePureFn p
            _, _ -> false
      CtorSaturated _ _ _ (Ident "Applicative") fields ->
        case map snd fields of
          [ a0, p ] -> isApply0Thunk a0 && isStatePureFn p
          _ -> false
      _ -> false
  in
    foldl
      (\acc (Tuple (Ident name) val) ->
        if isApplicativeStateIdentityExpr val || isInlinedStateAppDict val then
          Map.insert name (fromMaybe Any (extractStateType (getExprType val))) acc
        else acc)
      Map.empty
      allBinds

matchStateIdentityApplicative :: String -> Map.Map String ExprType -> TcoExpr -> Maybe ExprType
matchStateIdentityApplicative modNameStr localStateDicts dict
  | isApplicativeStateIdentityExpr dict =
      Just (fromMaybe Any (extractStateType (getExprType dict)))
  | Just name <- isLocalTarget modNameStr dict
  , Just stTy <- Map.lookup name localStateDicts =
      Just stTy
  | otherwise = Nothing

extractStateType :: ExprType -> Maybe ExprType
extractStateType = case _ of
  ForAll _ inner -> extractStateType inner
  ADT "Control.Applicative.Applicative" _ [ m ] -> extractStateFromM m
  _ -> Nothing
  where
  extractStateFromM = case _ of
    TypeLam _ inner -> extractStateFromM inner
    TypeApp f _ -> extractStateFromM f
    ADT "Control.Monad.State.Trans.StateT" _ [ stTy, ADT "Data.Identity.Identity" _ _ ] -> Just stTy
    Func [ stTy ] (ADT "Data.Tuple.Tuple" _ [ _, _ ]) -> Just stTy
    _ -> Nothing

extractStateOutputElemType :: ExprType -> Maybe ExprType
extractStateOutputElemType = case _ of
  ForAll _ inner -> extractStateOutputElemType inner
  Func [ _ ] ret -> extractTupleElem ret
  other -> case appliedAdt other of
    Just { fullName: "Control.Monad.State.Trans.StateT", args: [ _, idTy, b ] }
      | isIdentityAdt idTy -> Just b
    Just { fullName: "Data.Tuple.Tuple", args: [ b, _ ] } -> Just b
    _ -> Nothing
  where
  isIdentityAdt t = case appliedAdt t of
    Just { fullName: "Data.Identity.Identity" } -> true
    _ -> false
  extractTupleElem t = case appliedAdt t of
    Just { fullName: "Data.Tuple.Tuple", args: [ b, _ ] } -> Just b
    Just { fullName: "Data.Identity.Identity", args: [ inner ] } -> extractTupleElem inner
    _ -> Nothing

extractInlineTupleV0GoType :: ExprContext -> (ExprType -> GoType) -> TcoExpr -> GoType
extractInlineTupleV0GoType context toGo expr = case unwrapTcoExpr expr of
  Let _ _ _ body -> extractInlineTupleV0GoType context toGo body
  CtorSaturated _ _ _ (Ident "Tuple") [ Tuple _ v0, _ ] ->
    case toGo (getExprType v0) of
      TypeValue -> case unwrapTcoExpr v0 of
        CtorSaturated (Qualified (Just (ModuleName modName)) _) _ (ProperName tyName) (Ident ctorName) _ ->
          let fullName = modName <> "." <> tyName
          in case Map.lookup fullName context.metadata.pointerAdtPaths of
            Just info | info.ctorName == ctorName ->
              let path = String.split (Pattern ".") fullName
              in toGo (ADT fullName path (Array.replicate info.arity Any))
            _ -> TypeValue
        _ -> TypeValue
      ty -> ty
  _ -> TypeValue

unwrapBoxedPointerElem
  :: PointerAdtPaths
  -> ExprResult
  -> ExprResult
unwrapBoxedPointerElem pointerAdtPaths res = case res.exprType, res.expr of
  TypeStructValue "Data.Tuple.Tuple" [ TypeValue, sTy ], GoStructValue "Data.Tuple.Tuple" [ TypeValue, sTy2 ] [ GoBoxStructPointer _ ctor@(GoConstructor _ sym typeArgs _), stExpr ] ->
    case lookupPtrTypeByStructName pointerAdtPaths sym.name typeArgs of
      Just ptrTy ->
        res
          { expr = GoStructValue "Data.Tuple.Tuple" [ ptrTy, sTy2 ] [ ctor, stExpr ]
          , exprType = TypeStructValue "Data.Tuple.Tuple" [ ptrTy, sTy ]
          }
      Nothing -> res
  _, _ -> res
  where
  lookupPtrTypeByStructName ptrPaths structName typeArgs =
    Array.findMap
      (\(Tuple fullName info) ->
        let
          parts = String.split (Pattern ".") fullName
          modPrefix = String.joinWith "_" (Array.dropEnd 1 parts)
          names = constructorNames modPrefix info.ctorName
        in
          if names.structName == structName then
            Just (structPointer { baseStructName: names.baseStructName, fullName, structName: names.structName, symbol: names.symbol } typeArgs)
          else
            Nothing)
      (Map.toUnfoldable ptrPaths)

isSimpleScalarState :: GoType -> Boolean
isSimpleScalarState = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeBool -> true
  TypeString -> true
  TypeRecord _ -> true
  _ -> false

matchInlineStateLambda :: Boolean -> TcoExpr -> Maybe InlineStateLambda
matchInlineStateLambda indexed cbArg = case unwrapTcoExpr cbArg of
  Abs params body ->
    let
      grouped = collectCurriedAbs params body
      arrParams = NEA.toArray grouped.args
    in
      if indexed then case arrParams of
        [ idxP, elemP, stateP ] ->
          Just { idxParam: Just idxP, elemParam: elemP, outerLets: [], stateParam: stateP, body: grouped.body }
        [ idxP, elemP ] -> do
          { lets, stateParam, innerBody } <- peelLetsToStateAbs [] grouped.body
          Just { idxParam: Just idxP, elemParam: elemP, outerLets: lets, stateParam, body: innerBody }
        _ -> Nothing
      else case arrParams of
        [ elemP, stateP ] ->
          Just { idxParam: Nothing, elemParam: elemP, outerLets: [], stateParam: stateP, body: grouped.body }
        [ elemP ] -> do
          { lets, stateParam, innerBody } <- peelLetsToStateAbs [] grouped.body
          Just { idxParam: Nothing, elemParam: elemP, outerLets: lets, stateParam, body: innerBody }
        _ -> Nothing
  _ -> Nothing
  where
  peelLetsToStateAbs acc expr = case unwrapTcoExpr expr of
    Let mbId lvl val inner | isPureLetVal val ->
      peelLetsToStateAbs (Array.snoc acc { mbId, lvl, val }) inner
    Abs sParams sBody ->
      let grouped = collectCurriedAbs sParams sBody
      in case NEA.toArray grouped.args of
        [ stateP ] -> Just { lets: acc, stateParam: stateP, innerBody: grouped.body }
        _ -> Nothing
    _ -> Nothing
  isPureLetVal e = case unwrapTcoExpr e of
    EffectBind _ _ _ _ -> false
    EffectPure _ -> false
    EffectDefer _ -> false
    PrimEffect _ -> false
    UncurriedEffectApp _ _ -> false
    _ -> true

emitLoop
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> StateTraversal
  -> TcoExpr
  -> TcoExpr
  -> Maybe TcoExpr
  -> ExprResult
emitLoop translate context@{ metadata, codegenStateRef, modNameStr } nextId { indexed, stateExprTy } cbArg arrArg mbInitStateArg =
  let
    toGo = goTypeOf metadata modNameStr
    rArr = translate (childContext context Nothing) nextId arrArg
    inputIsInt = getExprType arrArg == Array Int
    source = case rArr.exprType of
      TypeNativeArray elemTy -> { expr: rArr.expr, elemTy }
      _ | inputIsInt ->
        { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowIntArray") [ rArr.expr ]
        , elemTy: TypeInt64
        }
      _ ->
        { expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ rArr.expr ]
        , elemTy: TypeValue
        }

    workerArity = if indexed then 3 else 2
    mbWorker = Callback.worker context workerArity cbArg
    mbInline = case mbWorker of
      Just _ -> Nothing
      Nothing -> matchInlineStateLambda indexed cbArg

    Tuple rInitStateOpt nextIdAfterState = case mbInitStateArg of
      Just stArg ->
        let
          stHint = case toGo stateExprTy of
            ty | isSimpleScalarState ty -> Just ty
            _ -> Nothing
          rSt = translate ((childContext context (if stateExprTy == Any then Nothing else Just stateExprTy)) { mbExpectedGoType = stHint }) rArr.nextId stArg
        in
          Tuple (Just rSt) rSt.nextId
      Nothing -> Tuple Nothing rArr.nextId

    -- Choose state Go representation for the loop variable.
    stateGoTy = case mbWorker of
      Just wInfo ->
        fromMaybe TypeValue (Array.index wInfo.fArgs (workerArity - 1))
      Nothing -> case rInitStateOpt of
        Just rSt | isSimpleScalarState rSt.exprType -> rSt.exprType
        _ -> case toGo stateExprTy of
          ty | isSimpleScalarState ty -> ty
          _ -> TypeValue

    outElemHint = case extractFuncType cbArg >>= (\sig -> extractStateOutputElemType sig.fRet) of
      Just elemExprTy -> case toGo elemExprTy of
        TypeValue -> TypeValue
        ty -> ty
      Nothing -> TypeValue

    suffix = show nextIdAfterState
    valuesName = "traverseState_vals_" <> suffix
    outName = "traverseState_out_" <> suffix
    idxName = "traverseState_i_" <> suffix
    elemName = "traverseState_v_" <> suffix
    stName = "traverseState_st_" <> suffix
    stSnapName = "traverseState_st_snap_" <> suffix
    stepResName = "traverseState_step_" <> suffix
    stepTupName = "traverseState_tup_" <> suffix
    cbName = "traverseState_cb_" <> suffix
    initArgName = "traverseState_s0_" <> suffix
    idxInt64Expr = GoCall (GoVar "int64") [ GoVar idxName ]

    extractTupleFromStep :: String -> GoType -> { outElemTy :: GoType, outVal :: GoExpr, nextSt :: GoExpr, extraStmts :: Array GoExpr }
    extractTupleFromStep varName resTy = case resTy of
      TypeStructValue "Data.Tuple.Tuple" [ vTy, sTy ] ->
        { outElemTy: vTy
        , outVal: GoSelector (GoVar varName) "V0"
        , nextSt: coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar varName) "V1") sTy stateGoTy
        , extraStmts: []
        }
      TypeStructPointer ptr | ptr.fullName == "Data.Tuple.Tuple", [ vTy, sTy ] <- ptr.typeArgs ->
        { outElemTy: vTy
        , outVal: GoSelector (GoVar varName) "V0"
        , nextSt: coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar varName) "V1") sTy stateGoTy
        , extraStmts: []
        }
      _ ->
        { outElemTy: TypeValue
        , outVal: GoSelector (GoVar stepTupName) "V0"
        , nextSt: coerceGoExpr codegenStateRef modNameStr (GoSelector (GoVar stepTupName) "V1") TypeValue stateGoTy
        , extraStmts:
            [ GoAssign stepTupName
                (GoCall (rawGo "(*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])")
                  [ GoSelector (GoVar varName) "UnsafePtr" ])
            ]
        }

    stepPlan = case mbWorker of
      Just wInfo ->
        let
          callArgs =
            if indexed then
              let
                t0 = fromMaybe TypeInt64 (Array.index wInfo.fArgs 0)
                t1 = fromMaybe TypeValue (Array.index wInfo.fArgs 1)
                t2 = fromMaybe stateGoTy (Array.index wInfo.fArgs 2)
              in
                [ coerceGoExpr codegenStateRef modNameStr idxInt64Expr TypeInt64 t0
                , coerceGoExpr codegenStateRef modNameStr (GoVar elemName) source.elemTy t1
                , coerceGoExpr codegenStateRef modNameStr (GoVar stName) stateGoTy t2
                ]
            else
              let
                t0 = fromMaybe TypeValue (Array.index wInfo.fArgs 0)
                t1 = fromMaybe stateGoTy (Array.index wInfo.fArgs 1)
              in
                [ coerceGoExpr codegenStateRef modNameStr (GoVar elemName) source.elemTy t0
                , coerceGoExpr codegenStateRef modNameStr (GoVar stName) stateGoTy t1
                ]
          callExpr = GoCall (GoRef wInfo.reference) callArgs
          extracted = extractTupleFromStep stepResName wInfo.fRet
        in
          { preStmts: StmtEmpty
          , loopStmts:
              [ GoAssign stepResName callExpr ]
              <> extracted.extraStmts
              <> [ GoMutate (outName <> "[" <> idxName <> "]") extracted.outVal
                 , GoMutate stName extracted.nextSt
                 ]
          , outElemTy: extracted.outElemTy
          , nextId: nextIdAfterState + 1
          }
      Nothing -> case mbInline of
        Just lam ->
          let
            idxBound = case lam.idxParam of
              Just (Tuple iId iLvl) ->
                Map.insert (localId iId iLvl) { name: idxName <> "_64", goType: TypeInt64 } context.bound
              Nothing -> context.bound
            Tuple eId eLvl = lam.elemParam
            Tuple sId sLvl = lam.stateParam
            elemBound = Map.insert (localId eId eLvl) { name: elemName, goType: source.elemTy } idxBound
            bodyBound = Map.insert (localId sId sLvl) { name: stSnapName, goType: stateGoTy } elemBound
            idxBindStmts = case lam.idxParam of
              Just _ ->
                [ GoAssign (idxName <> "_64") idxInt64Expr
                , GoMutate "_" (GoVar (idxName <> "_64"))
                ]
              Nothing -> []
            TcoExpr bodyAnn _ = lam.body
            combinedBody = Array.foldr
              (\item acc -> TcoExpr bodyAnn (Let item.mbId item.lvl item.val acc))
              lam.body
              lam.outerLets
            lambdaOutElemHint = case outElemHint of
              TypeValue -> case extractStateOutputElemType (getExprType lam.body) of
                Just elemExprTy -> case toGo elemExprTy of
                  TypeValue -> extractInlineTupleV0GoType context toGo lam.body
                  ty -> ty
                Nothing -> extractInlineTupleV0GoType context toGo lam.body
              other -> other
            desiredStepTy = TypeStructValue "Data.Tuple.Tuple" [ lambdaOutElemHint, stateGoTy ]
            bodyCtx = (childContext (context { bound = bodyBound }) Nothing)
              { mbExpectedGoType = Just desiredStepTy }
            rStepRaw = translate bodyCtx (nextIdAfterState + 1) combinedBody
            rStep = unwrapBoxedPointerElem metadata.pointerAdtPaths rStepRaw
            extracted = extractTupleFromStep stepResName rStep.exprType
          in
            { preStmts: StmtEmpty
            , loopStmts:
                idxBindStmts
                <> [ GoMutate "_" (GoVar elemName)
                   , GoAssign stSnapName (GoVar stName)
                   , GoMutate "_" (GoVar stSnapName)
                   ]
                <> flattenStmts rStep.stmts
                <> [ GoAssign stepResName rStep.expr ]
                <> extracted.extraStmts
                <> [ GoMutate (outName <> "[" <> idxName <> "]") extracted.outVal
                   , GoMutate stName extracted.nextSt
                   ]
            , outElemTy: extracted.outElemTy
            , nextId: rStep.nextId
            }
        Nothing ->
          let
            rCb = translate (childContext context Nothing) (nextIdAfterState + 1) cbArg
            cbVal = boxGoExpr codegenStateRef modNameStr rCb.expr rCb.exprType
            elemBox = boxGoExpr codegenStateRef modNameStr (GoVar elemName) source.elemTy
            stBox = boxGoExpr codegenStateRef modNameStr (GoVar stName) stateGoTy
            callExpr =
              if indexed then
                GoCall (GoSelector (GoVar "gopurs_runtime") "Apply3")
                  [ GoVar cbName, GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ idxInt64Expr ], elemBox, stBox ]
              else
                GoCall (GoSelector (GoVar "gopurs_runtime") "Apply2") [ GoVar cbName, elemBox, stBox ]
            extracted = extractTupleFromStep stepResName TypeValue
          in
            { preStmts: rCb.stmts <> StmtLeaf (GoAssign cbName cbVal) <> StmtLeaf (GoMutate "_" (GoVar cbName))
            , loopStmts:
                [ GoAssign stepResName callExpr ]
                <> extracted.extraStmts
                <> [ GoMutate (outName <> "[" <> idxName <> "]") extracted.outVal
                   , GoMutate stName extracted.nextSt
                   ]
            , outElemTy: extracted.outElemTy
            , nextId: rCb.nextId
            }

    outSliceType = TypeNativeArray stepPlan.outElemTy
    outSliceTypeStr = goTypeToStr outSliceType
    retTupleType = TypeStructValue "Data.Tuple.Tuple" [ outSliceType, stateGoTy ]
    retStructExpr = GoStructValue "Data.Tuple.Tuple" [ outSliceType, stateGoTy ] [ GoVar outName, GoVar stName ]

    mkLoopBody initStExpr =
      [ GoAssign outName (GoCall (GoVar "make") [ rawGo outSliceTypeStr, GoCall (GoVar "len") [ GoVar valuesName ] ])
      , GoAssign stName initStExpr
      , GoForRange (idxName <> ", " <> elemName <> " := range " <> valuesName) stepPlan.loopStmts
      ]
  in
    case rInitStateOpt of
      Just rSt ->
        let
          initStExpr = coerceGoExpr codegenStateRef modNameStr rSt.expr rSt.exprType stateGoTy
          bodyStmts = [ GoAssign valuesName source.expr ] <> mkLoopBody initStExpr
          expr = GoCall (GoFuncLit [] bodyStmts retStructExpr retTupleType) []
        in
          { stmts: rArr.stmts <> rSt.stmts <> stepPlan.preStmts
          , expr
          , exprType: retTupleType
          , nextId: stepPlan.nextId
          }
      Nothing ->
        let
          initStExpr = coerceGoExpr codegenStateRef modNameStr (GoVar initArgName) TypeValue stateGoTy
          boxedOut = boxGoExpr codegenStateRef modNameStr (GoVar outName) outSliceType
          boxedSt = boxGoExpr codegenStateRef modNameStr (GoVar stName) stateGoTy
          boxedRet = boxGoExpr codegenStateRef modNameStr
            (GoStructValue "Data.Tuple.Tuple" [ TypeValue, TypeValue ] [ boxedOut, boxedSt ])
            (TypeStructValue "Data.Tuple.Tuple" [ TypeValue, TypeValue ])
          closure = GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
            [ GoFuncLit [ Tuple initArgName TypeValue ] (mkLoopBody initStExpr) boxedRet TypeValue ]
        in
          { stmts: rArr.stmts <> stepPlan.preStmts <> StmtLeaf (GoAssign valuesName source.expr) <> StmtLeaf (GoMutate "_" (GoVar valuesName))
          , expr: closure
          , exprType: TypeValue
          , nextId: stepPlan.nextId
          }
