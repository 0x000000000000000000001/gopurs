module Gopurs.Codegen.BindingExprs
  ( nonRecursive
  , recursive
  ) where

import Prelude
import Data.Array as Array
import Data.Array.NonEmpty (NonEmptyArray)
import Data.Array.NonEmpty as NEA
import Data.Foldable (any, foldMap, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Codegen.BindingExprs.Recursive as Recursive
import Gopurs.Codegen.CallAnalysis (collectGoSpine, extractUncurriedAbs, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ControlExprs as ControlExprs
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Codegen.ExprAnalysis (extractExprFuncType, functionResultAfter, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, StmtTree(..), bindParameters, childContext, flattenStmts)
import Gopurs.Ast.GoAst (rawGo, GoDecl(..), GoExpr(..), GoType(..), goTypeToStr)
import Gopurs.Ast.GoConversions (coerceGoExpr, workerResultType)
import Gopurs.Ast.GoFunctions (Parameters)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Ast.GoTypes (goTypeOf, isCompositeGoType, structFieldGoTypeOf)
import Gopurs.Codegen.BoxedHelpers as BoxedHelpers
import Gopurs.Codegen.LocalWorkers as LocalWorkers
import Gopurs.Opt.Effects.ImmediateFfiEffects as ImmediateFfiEffects
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import Gopurs.Opt.Effects.ImmediateEffectCombinators as ImmediateEffectCombinators
import Gopurs.Opt.Fusion.ArrayTraverseConst as ArrayTraverseConst
import Gopurs.Opt.Fusion.ArrayTraverseFold as ArrayTraverseFold
import Gopurs.Opt.Fusion.StringSplitFold as StringSplitFold
import Gopurs.Intrinsics.StringOps as StringOps
import Gopurs.Intrinsics.LazyOps as LazyOps
import Gopurs.Intrinsics.ListOps as ListOps
import Gopurs.Intrinsics.MapOps as MapOps
import Gopurs.Intrinsics.ArrayOps as ArrayOps
import Gopurs.Intrinsics.FoldableOps as FoldableOps
import Gopurs.Ast.Printer (printGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoAnalysis(..), TcoExpr(..), TcoRef(..), TcoUsage(..))
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(Any, Record, Row, ForAll, ConstrainedType), Ident(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..), Level(..), Pair(..))

nonRecursive :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> ExprResult
nonRecursive translate context nextId mbIdent lvl binding body =
  case ArrayTraverseConst.emitLet translate context nextId mbIdent lvl binding body of
    Just result -> result
    Nothing -> nonRecursiveAfterConst translate context nextId mbIdent lvl binding body

nonRecursiveAfterConst :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> ExprResult
nonRecursiveAfterConst translate context nextId mbIdent lvl binding body =
  case ArrayTraverseFold.emit translate context nextId mbIdent lvl binding body of
    Just result -> result
    Nothing -> case StringSplitFold.emit translate context nextId mbIdent lvl binding body of
      Just result -> result
      Nothing -> case LazyOps.fuseLet translate context nextId mbIdent lvl binding body of
        Just result -> result
        Nothing -> case StringOps.fuseCountPrefixLet translate context nextId mbIdent lvl binding body of
          Just result -> result
          Nothing -> case StringOps.fuseFromCharArrayMapLet translate context nextId mbIdent lvl binding body of
            Just result -> result
            Nothing -> case ListOps.fuseLetZipReverse translate context nextId mbIdent lvl binding body of
              Just result -> result
              Nothing -> case MapOps.emitLetSetFromFoldable translate context nextId mbIdent lvl binding body of
                Just result -> result
                Nothing -> case ArrayOps.emitLetBindST translate context nextId mbIdent lvl binding body of
                  Just result -> result
                  Nothing -> case ImmediateFfiEffects.translate translate context nextId mbIdent lvl binding body of
                    Just result -> result
                    Nothing -> case ImmediateEffectCombinators.translateLet (ImmediateEffectBranches.emit translate) translate context nextId mbIdent lvl binding body of
                      Just result -> result
                      Nothing -> case emitLetBindDirect translate context nextId mbIdent lvl binding body of
                        Just result -> result
                        Nothing -> case emitLetDeferredDirect translate context nextId mbIdent lvl binding body of
                          Just result -> result
                          Nothing -> case emitLetBindImmediateEffect translate context nextId mbIdent lvl binding body of
                            Just result -> result
                            Nothing -> case ImmediateFfiEffects.bindThunk translate context nextId mbIdent lvl binding body of
                              Just result -> result
                              Nothing -> case ImmediateFfiEffects.sinkPureEffectRef translate context nextId mbIdent lvl binding body of
                                Just result -> result
                                Nothing -> case inlineSingleUseBinding translate context nextId mbIdent lvl binding body of
                                  Just result -> result
                                  Nothing -> nonRecursiveBinding translate context nextId mbIdent lvl binding body

emitLetBindImmediateEffect :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitLetBindImmediateEffect translate context nextId actionIdent actionLevel binding body = case unwrapTcoExpr body of
  EffectBind resIdent resLvl action cont
    | context.options.inEffectBlock
    , case unwrapTcoExpr action of
        Local i l -> i == actionIdent && l == actionLevel
        _ -> false
    , not (DirectEffects.usesLocal actionIdent actionLevel cont) ->
        case FoldableOps.emitImmediateEffect translate context nextId resIdent resLvl binding cont of
          Just result -> Just result
          Nothing ->
            let
              bindingCtx = context
                { depth = context.depth + 1
                , tcoIdent = Nothing
                , loopCtx = []
                , options = { isTail: false, inEffectBlock: true }
                , mbExpectedExprType = Nothing
                , mbExpectedGoType = Nothing
                }
            in do
              resRhs <- ImmediateEffectBranches.emit translate bindingCtx (nextId + 1) binding
              let
                originalName = localId resIdent resLvl
                resName = originalName <> "_" <> show nextId
                typedRhs = case resRhs.exprType, resRhs.expr of
                  TypeInt64, GoInt _ -> GoCall (GoVar "int64") [ resRhs.expr ]
                  _, _ -> resRhs.expr
                newBound = Map.insert originalName { name: resName, goType: resRhs.exprType } context.bound
                newLocalExprTypes = case DirectEffects.resolveEffectResultType context binding of
                  Just innerTy -> Map.insert originalName innerTy context.localExprTypes
                  Nothing -> context.localExprTypes
                contCtx = context
                  { depth = context.depth + 1
                  , bound = newBound
                  , localExprTypes = newLocalExprTypes
                  , tcoIdent = Nothing
                  , options = { isTail: context.options.isTail, inEffectBlock: true }
                  }
                resCont = ImmediateEffectBranches.executeInnerEffect translate contCtx resRhs.nextId cont
              pure
                { stmts: resRhs.stmts <> StmtLeaf (GoAssign resName typedRhs) <> resCont.stmts
                , expr: resCont.expr
                , exprType: resCont.exprType
                , nextId: resCont.nextId
                }
  _ -> Nothing

emitLetBindDirect :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitLetBindDirect translate context nextId actionIdent actionLevel binding body = case unwrapTcoExpr body of
  EffectBind resIdent resLvl action cont
    | context.options.inEffectBlock
    , isLocalRef actionIdent actionLevel action
    , not (DirectEffects.usesLocal actionIdent actionLevel cont) ->
        let
          bindingCtx = context
            { depth = context.depth + 1
            , tcoIdent = Nothing
            , loopCtx = []
            , options = { isTail: false, inEffectBlock: true }
            , mbExpectedExprType = Nothing
            , mbExpectedGoType = Nothing
            }
        in do
          resRhs <- DirectEffects.emitDirectCall translate (ImmediateEffectBranches.executeInnerEffect translate) bindingCtx (nextId + 1) binding
          let
            originalName = localId resIdent resLvl
            resName = originalName <> "_" <> show nextId
            typedRhs = case resRhs.exprType, resRhs.expr of
              TypeInt64, GoInt _ -> GoCall (GoVar "int64") [ resRhs.expr ]
              _, _ -> resRhs.expr
            newBound = Map.insert originalName { name: resName, goType: resRhs.exprType } context.bound
            newLocalExprTypes = case DirectEffects.resolveEffectResultType context binding of
              Just innerTy -> Map.insert originalName innerTy context.localExprTypes
              Nothing -> context.localExprTypes
            contCtx = context
              { depth = context.depth + 1
              , bound = newBound
              , localExprTypes = newLocalExprTypes
              , tcoIdent = Nothing
              , options = { isTail: context.options.isTail, inEffectBlock: true }
              }
            resCont = ImmediateEffectBranches.executeInnerEffect translate contCtx resRhs.nextId cont
          pure
            { stmts: resRhs.stmts <> StmtLeaf (GoAssign resName typedRhs) <> resCont.stmts
            , expr: resCont.expr
            , exprType: resCont.exprType
            , nextId: resCont.nextId
            }
  _ -> Nothing
  where
  isLocalRef ident lvl e = case unwrapTcoExpr e of
    Local i l -> i == ident && l == lvl
    _ -> false

emitLetDeferredDirect :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
emitLetDeferredDirect translate context nextId actionIdent actionLevel binding body
  | context.options.inEffectBlock && DirectEffects.usedOnlyAsEffectAction actionIdent actionLevel body = do
      prepared <- DirectEffects.prepareDeferredDirectCall translate context (nextId + 1) binding
      let
        originalName = localId actionIdent actionLevel
        defName = originalName <> "_def_" <> show nextId
        newBound = Map.insert originalName { name: defName, goType: TypeValue } context.bound
        newDirectEffects = Map.insert defName prepared.directInfo context.directEffects
        newLocalExprTypes = case getExprType binding of
          Any -> context.localExprTypes
          ty -> Map.insert originalName ty context.localExprTypes
        bodyCtx = context
          { depth = context.depth + 1
          , bound = newBound
          , directEffects = newDirectEffects
          , localExprTypes = newLocalExprTypes
          , tcoIdent = Nothing
          }
        resBody = ImmediateEffectBranches.executeInnerEffect translate bodyCtx prepared.nextId body
      pure
        { stmts: prepared.stmts <> resBody.stmts
        , expr: resBody.expr
        , exprType: resBody.exprType
        , nextId: resBody.nextId
        }
  | otherwise = Nothing

runDirectEffectBody :: TranslateExpr -> GoType -> ExprContext -> Int -> TcoExpr -> ExprResult
runDirectEffectBody translate directRet = go
  where
  go ctx id expr =
    if not ctx.options.inEffectBlock then translate ctx id expr
    else case unwrapTcoExpr expr of
      EffectDefer inner ->
        go ctx id inner
      Branch cases fb ->
        ControlExprs.branchWith translate
          (\bCtx bId bExpr -> go (bCtx { options = { isTail: bCtx.options.isTail, inEffectBlock: true } }) bId bExpr)
          (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just directRet })
          id cases fb
      Let mbIdent lvl rhs inner -> case unwrapTcoExpr inner of
        Local bodyIdent bodyLvl | bodyIdent == mbIdent && bodyLvl == lvl ->
          go ctx id rhs
        _ -> nonRecursive go ctx id mbIdent lvl rhs inner
      LetRec lvl binds inner ->
        recursive go ctx id expr lvl binds inner
      _ ->
        ImmediateEffectBranches.executeInnerEffect translate ctx id expr

nonRecursiveBinding :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> ExprResult
nonRecursiveBinding translate context@{ metadata, codegenStateRef, depth, modNameStr, moduleFunctions, bound } nextId mbIdent lvl binding body =
  let
    originalName = localId mbIdent lvl
    name = originalName <> "_" <> show nextId
    expectedGoTypeFromAst = goTypeOf metadata modNameStr (getExprType binding)

    mbFunc = extractUncurriedAbs binding
  in
    case mbFunc of
      Just abs | Array.length abs.args > 0 ->
        let
          params0 = LocalWorkers.parameters context abs.args binding
          toGoType = goTypeOf metadata modNameStr
          annotatedRetExpected = case extractExprFuncType (getExprType binding) of
            Just sig ->
              let retExprTy = functionResultAfter (Array.length abs.args) sig
                  retGoTy = workerResultType toGoType retExprTy
              in if retGoTy == TypeValue then Just TypeValue else Just retGoTy
            Nothing -> Nothing
          keepWrapper = LocalWorkers.needsWrapper originalName (Array.length params0) body
          params = if keepWrapper then params0 else LocalWorkers.inferCallSiteParams context originalName params0 body
          mbDirectRet =
            if not keepWrapper
              && Array.all (DirectEffects.isConcreteDirectType <<< snd) params
              && DirectEffects.usedOnlyInImmediateEffectPositions context.options.inEffectBlock originalName (Array.length params) body then
              case extractExprFuncType (getExprType binding) of
                Just sig | Array.length abs.args == Array.length sig.fArgs ->
                  DirectEffects.directEffectReturnType metadata modNameStr sig.fRet
                _ -> Nothing
            else Nothing
        in
          case mbDirectRet of
            Just directRet ->
              emitNonRecursiveDirectEffect translate context nextId originalName name params binding abs.body body directRet
            Nothing ->
              let
                mbLifted = if not keepWrapper then LocalWorkers.liftNonRecursive translate context params annotatedRetExpected abs.body else Nothing
              in
                case mbLifted of
                  Just lifted ->
                    let
                      newBound = Map.insert originalName { name, goType: TypeValue } bound
                      newLiftedLocals = Map.insert name lifted context.liftedLocals
                      localModuleFunctions =
                        if Array.null lifted.captures then
                          Map.insert name
                            { arrayFold: Nothing, codePointFold: Nothing, pureWorker: Nothing, reference: lifted.ref, fArgs: lifted.fArgs, fRet: lifted.fRet, arity: lifted.arity }
                            moduleFunctions
                        else moduleFunctions
                      resBodyOuter = translate (context { depth = (depth + 1), moduleFunctions = localModuleFunctions, liftedLocals = newLiftedLocals, bound = newBound, tcoIdent = Nothing, mbExpectedExprType = Nothing }) (nextId + 1) body
                    in
                      resBodyOuter
                  Nothing ->
                    emitNonRecursiveWorker translate context nextId originalName name params keepWrapper annotatedRetExpected abs.body body

      _ | not (DirectEffects.usesLocal mbIdent lvl body) && isDeadPurePartialApp context binding ->
        translate (context { depth = (depth + 1), tcoIdent = Nothing }) nextId body

      _ ->
        let
          -- An identity continuation consumes this binding as the enclosing
          -- result. Propagate only that concrete ABI, never an unrelated
          -- parent's expectation into arbitrary let-bound computations.
          bindingExpected =
            if context.options.inEffectBlock then Nothing
            else case unwrapTcoExpr body of
              Local bodyIdent bodyLevel | bodyIdent == mbIdent && bodyLevel == lvl -> context.mbExpectedGoType
              _ -> Nothing
          resBinding = translate (context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = bindingExpected }) (nextId + 1) binding
          -- Keep a composite producer's boxed representation across the let,
          -- EXCEPT for all-Value class dictionaries (Apply, Bind, Functor, Monad, etc.)
          -- where unboxing once via CoerceToStruct turns every method read into a direct `.V<idx>` load.
          isUnboxableClassDict = case expectedGoTypeFromAst of
            TypeStructPointer { fullName } ->
              case Map.lookup fullName metadata.classDeclsFields of
                Just info -> Array.all
                  (\field -> structFieldGoTypeOf metadata info.vars modNameStr field."type" == TypeValue)
                  info.fields
                Nothing -> false
            _ -> false
          actualGoType = fromMaybe
            ( if expectedGoTypeFromAst == TypeValue
                || (expectedGoTypeFromAst == TypeNativeArray TypeValue && case resBinding.exprType of
                      TypeNativeArray inner -> inner /= TypeValue
                      _ -> false)
                || (resBinding.exprType == TypeValue && isCompositeGoType expectedGoTypeFromAst && not isUnboxableClassDict)
                || isSameAdtStructValue expectedGoTypeFromAst resBinding.exprType
              then resBinding.exprType
              else expectedGoTypeFromAst
            )
            bindingExpected
          newBound = Map.insert originalName { name, goType: actualGoType } bound
          newLocalExprTypes = case resolveBindingExprType context.localExprTypes binding of
            Any -> context.localExprTypes
            ty -> Map.insert originalName ty context.localExprTypes
          resBody = translate (context { depth = (depth + 1), bound = newBound, localExprTypes = newLocalExprTypes, tcoIdent = Nothing }) resBinding.nextId body
          letStmt =
            if actualGoType == resBinding.exprType then
              StmtLeaf (GoAssign name resBinding.expr)
            else
              StmtLeaf (rawGo ("var " <> name <> " " <> goTypeToStr actualGoType <> " = " <> printGoExpr (coerceGoExpr codegenStateRef modNameStr resBinding.expr resBinding.exprType actualGoType) <> "\n_ = " <> name))
        in
          { stmts: resBinding.stmts <> letStmt <> resBody.stmts, expr: resBody.expr, exprType: resBody.exprType, nextId: resBody.nextId }

resolveBindingExprType :: Map.Map String ExprType -> TcoExpr -> ExprType
resolveBindingExprType localTypes expr = case getExprType expr of
  Any -> case unwrapTcoExpr expr of
    Local mbIdent lvl -> fromMaybe Any (Map.lookup (localId mbIdent lvl) localTypes)
    Accessor obj (GetProp prop) ->
      fromMaybe Any (lookupField prop (resolveBindingExprType localTypes obj))
    _ -> Any
  ty -> ty
  where
  lookupField prop = case _ of
    Record row -> lookupField prop row
    Row fields tail -> case Array.find (\p -> fst p == prop) fields of
      Just (Tuple _ ty) -> Just ty
      Nothing -> tail >>= lookupField prop
    ForAll _ inner -> lookupField prop inner
    ConstrainedType _ inner -> lookupField prop inner
    _ -> Nothing

emitNonRecursiveDirectEffect
  :: TranslateExpr -> ExprContext -> Int -> String -> String -> Parameters -> TcoExpr -> TcoExpr -> TcoExpr -> GoType -> ExprResult
emitNonRecursiveDirectEffect translate context@{ codegenStateRef, depth, modNameStr, bound } nextId originalName name params binding absBody body directRet =
  let
    allowed = Set.fromFoldable (map fst params)
    hoistPlan = LocalWorkers.planLocalHoist context allowed [ absBody ]
    execLocalExprTypesBase = case hoistPlan of
      Just hp ->
        foldl
          (\acc k -> case Map.lookup k context.localExprTypes of
            Just ty -> Map.insert k ty acc
            Nothing -> acc)
          Map.empty
          hp.outerCaptureKeys
      Nothing -> context.localExprTypes
    execLocalExprTypes = case extractExprFuncType (getExprType binding) of
      Just sig -> foldl
        (\acc (Tuple (Tuple pKey _) exprTy) -> case exprTy of
          Any -> acc
          ty -> Map.insert pKey ty acc)
        execLocalExprTypesBase
        (Array.zip params sig.fArgs)
      Nothing -> execLocalExprTypesBase
    { directInfo, declStmts, nextId: afterExecId } = case hoistPlan of
      Just hp ->
        let
          symName = unsafePerformEffect do
            state <- Ref.read codegenStateRef
            Ref.modify_ (\cur -> cur { globalId = cur.globalId + 1 }) codegenStateRef
            pure ("Exec_" <> modNameStr <> "___gopurs_local_" <> show state.globalId)
          sym = generated modNameStr symName
          execCtx = context
            { depth = 0
            , moduleFunctions = hp.hoistGlobalFns
            , directEffects = hp.remappedDirect
            , liftedLocals = hp.remappedLifted
            , inlineLoops = Map.empty
            , bound = bindParameters params hp.baseBound
            , localExprTypes = execLocalExprTypes
            , tcoIdent = Nothing
            , loopCtx = []
            , options = { isTail: false, inEffectBlock: true }
            , mbExpectedExprType = Nothing
            , mbExpectedGoType = Just directRet
            }
          resExec = runDirectEffectBody translate directRet execCtx (nextId + 1) absBody
          retExpr = coerceGoExpr codegenStateRef modNameStr resExec.expr resExec.exprType directRet
          decl = GoFunctionDecl
            { name: sym
            , params: hp.capParams <> params
            , result: directRet
            , body: GoBlock (flattenStmts resExec.stmts <> [ GoReturn retExpr ])
            }
          _ = unsafePerformEffect (Ref.modify_ (\cur -> cur { declarations = cur.declarations <> [ decl ] }) codegenStateRef)
        in
          { directInfo:
              { reference: SymbolReference sym
              , fArgs: map snd params
              , fRet: directRet
              , arity: Array.length params
              , inlineBody: Nothing
              , captures: hp.outerCaptures
              , captureKeys: hp.outerCaptureKeys
              }
          , declStmts: []
          , nextId: resExec.nextId
          }
      Nothing ->
        let
          execName = "Exec_local_" <> modNameStr <> "_" <> name
          execCtx = context
            { depth = depth + 1
            , bound = bindParameters params bound
            , localExprTypes = execLocalExprTypes
            , tcoIdent = Nothing
            , loopCtx = []
            , options = { isTail: false, inEffectBlock: true }
            , mbExpectedExprType = Nothing
            , mbExpectedGoType = Just directRet
            }
          resExec = runDirectEffectBody translate directRet execCtx (nextId + 1) absBody
          retExpr = coerceGoExpr codegenStateRef modNameStr resExec.expr resExec.exprType directRet
          funcTypeStr = "func(" <> String.joinWith ", " (map (goTypeToStr <<< snd) params) <> ") " <> goTypeToStr directRet
          funcLit = GoFuncBlock params (flattenStmts resExec.stmts <> [ GoReturn retExpr ]) directRet
        in
          { directInfo:
              { reference: LocalReference execName
              , fArgs: map snd params
              , fRet: directRet
              , arity: Array.length params
              , inlineBody: Nothing
              , captures: []
              , captureKeys: []
              }
          , declStmts:
              [ GoMutate ("var " <> execName <> " " <> funcTypeStr) funcLit
              , rawGo ("_ = " <> execName)
              ]
          , nextId: resExec.nextId
          }
    newDirectEffects = Map.insert name directInfo context.directEffects
    newBound = Map.insert originalName { name, goType: TypeValue } bound
    resBodyOuter = translate (context { depth = depth + 1, directEffects = newDirectEffects, bound = newBound, tcoIdent = Nothing, mbExpectedExprType = Nothing }) afterExecId body
  in
    { stmts: foldMap StmtLeaf declStmts <> resBodyOuter.stmts, expr: resBodyOuter.expr, exprType: resBodyOuter.exprType, nextId: resBodyOuter.nextId }

recursive :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Level -> NonEmptyArray (Tuple Ident TcoExpr) -> TcoExpr -> ExprResult
recursive translate = Recursive.recursive runDirectEffectBody translate

isSameAdtStructValue :: GoType -> GoType -> Boolean
isSameAdtStructValue (TypeStructPointer { fullName }) (TypeStructValue adtName _) = fullName == adtName
isSameAdtStructValue _ _ = false

-- Beta-reduce a single-use non-recursive local lambda (`let f = \x -> e in ... (f a) ...`),
-- inline small tail-called join thunks inside TCO loops (`let $fail0 = \_ -> ... go ... in ...`),
-- or saturate a single-use partial constructor / known worker application
-- while eagerly evaluating partial arguments at the Let site to preserve strictness.
inlineSingleUseBinding :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> Maybe ExprResult
inlineSingleUseBinding translate context@{ metadata, modNameStr, moduleFunctions } nextId mbIdent lvl binding body =
  case unwrapTcoExpr binding of
    Abs params fnBody ->
      let
        paramArr = NEA.toArray params
        arity = Array.length paramArr
      in
        if arity > 0 && usedExactlyOnceAsSaturatedApp mbIdent lvl arity body then
          let
            rewritten = replaceSaturatedApp mbIdent lvl arity
              (\appAnalysis callArgs ->
                foldl (\acc (Tuple (Tuple pId pLvl) argExpr) -> TcoExpr appAnalysis (Let pId pLvl argExpr acc))
                  fnBody
                  (Array.reverse (Array.zip paramArr callArgs)))
              body
          in
            Just (translate context nextId rewritten)
        else if arity == 1
          && context.options.isTail
          && not (Array.null context.loopCtx)
          && isSmallTailJoinBody fnBody
          && usedOnlyAsTailSaturatedApps mbIdent lvl 1 3 body then
          let
            rewritten = replaceSaturatedApp mbIdent lvl 1
              (\appAnalysis callArgs ->
                case paramArr, callArgs of
                  [ Tuple pId pLvl ], [ argExpr ] ->
                    let TcoExpr (TcoAnalysis { usages }) _ = fnBody
                    in if not (Map.member (TcoLocal pId pLvl) usages) && isPureDiscardableArg argExpr then
                      fnBody
                    else
                      TcoExpr appAnalysis (Let pId pLvl argExpr fnBody)
                  _, _ ->
                    foldl (\acc (Tuple (Tuple pId pLvl) argExpr) -> TcoExpr appAnalysis (Let pId pLvl argExpr acc))
                      fnBody
                      (Array.reverse (Array.zip paramArr callArgs)))
              body
          in
            Just (translate context nextId rewritten)
        else Nothing
    _ ->
      let
        Tuple fn spine = collectGoSpine binding
        partialArgs = getGoSpineArgs spine
      in
        if Array.null partialArgs then Nothing
        else case unwrapTcoExpr fn of
          Var qual@(Qualified mbMod (Ident ctorName)) ->
            let
              modKey = case mbMod of
                Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m
                Nothing -> modNameStr
            in case Map.lookup (modKey <> "." <> ctorName) metadata.ctorTypes of
              Just ctorInfo ->
                let
                  totalArity = Array.length ctorInfo.fields
                  partialLen = Array.length partialArgs
                  remaining = totalArity - partialLen
                in
                  if remaining > 0 && usedExactlyOnceAsSaturatedApp mbIdent lvl remaining body then
                    let
                      evalArgs = evalPartialArgs "__pctor_" partialArgs
                      rewritten = replaceSaturatedApp mbIdent lvl remaining
                        (\appAnalysis restArgs ->
                          let
                            allArgs = evalArgs.synArgs <> restArgs
                            namedFields = Array.mapWithIndex (\i e -> Tuple ("value" <> show i) e) allArgs
                          in
                            TcoExpr appAnalysis (CtorSaturated qual SumType (ProperName ctorName) (Ident ctorName) namedFields))
                        body
                      rBody = translate (context { depth = context.depth + 1, bound = evalArgs.bound, tcoIdent = Nothing }) evalArgs.nextId rewritten
                    in
                      Just (rBody { stmts = evalArgs.stmts <> rBody.stmts })
                  else Nothing
              Nothing -> inlinePartialWorker fn partialArgs
          _ -> inlinePartialWorker fn partialArgs
  where
  evalPartialArgs prefix pArgs = foldl
    (\acc (Tuple idx argExpr) ->
      let
        rArg = translate (childContext context Nothing) acc.nextId argExpr
        varName = prefix <> show nextId <> "_" <> show idx
        synKey = localId (Just (Ident varName)) (Level (-1))
        TcoExpr argAn _ = argExpr
        synExpr = TcoExpr argAn (Local (Just (Ident varName)) (Level (-1)))
      in
        { stmts: acc.stmts <> rArg.stmts <> StmtLeaf (GoAssign varName rArg.expr)
        , bound: Map.insert synKey { name: varName, goType: rArg.exprType } acc.bound
        , synArgs: Array.snoc acc.synArgs synExpr
        , nextId: rArg.nextId
        })
    { stmts: StmtEmpty, bound: context.bound, synArgs: [], nextId: nextId + 1 }
    (Array.mapWithIndex Tuple pArgs)

  inlinePartialWorker fn partialArgs = do
    { mbMod, name } <- qualifiedTarget fn
    let isLocal = map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) mbMod == Just modNameStr || mbMod == Nothing
    info <- if isLocal then Map.lookup name moduleFunctions
      else do
        mn <- mbMod
        Map.lookup (unwrap mn <> "." <> name) metadata.globalFunctions
    let remaining = info.arity - Array.length partialArgs
    if remaining > 0 && usedExactlyOnceAsSaturatedApp mbIdent lvl remaining body then
      let
        evalArgs = evalPartialArgs "__pfn_" partialArgs
        rewritten = replaceSaturatedApp mbIdent lvl remaining
          (\appAnalysis restArgs ->
            case NEA.fromArray (evalArgs.synArgs <> restArgs) of
              Just allArgs -> TcoExpr appAnalysis (App fn allArgs)
              Nothing -> fn)
          body
        rBody = translate (context { depth = context.depth + 1, bound = evalArgs.bound, tcoIdent = Nothing }) evalArgs.nextId rewritten
      in
        Just (rBody { stmts = evalArgs.stmts <> rBody.stmts })
    else Nothing

isSmallTailJoinBody :: TcoExpr -> Boolean
isSmallTailJoinBody root@(TcoExpr (TcoAnalysis { tailCalls }) _) =
  not (Map.isEmpty tailCalls) && (let info = inspect root in info.noRec && info.nodes <= 60)
  where
  inspect (TcoExpr _ syn) = case syn of
    LetRec _ _ _ -> { noRec: false, nodes: 61 }
    _ -> foldl
      (\acc child ->
        if not acc.noRec || acc.nodes > 60 then acc
        else
          let c = inspect child
          in { noRec: acc.noRec && c.noRec, nodes: acc.nodes + c.nodes })
      { noRec: true, nodes: 1 }
      syn

isPureDiscardableArg :: TcoExpr -> Boolean
isPureDiscardableArg expr = case unwrapTcoExpr expr of
  Var _ -> true
  Local _ _ -> true
  Lit _ -> true
  PrimUndefined -> true
  _ -> false

usedOnlyAsTailSaturatedApps :: Maybe Ident -> Level -> Int -> Int -> TcoExpr -> Boolean
usedOnlyAsTailSaturatedApps targetIdent targetLvl expectedArity maxCount root@(TcoExpr (TcoAnalysis { usages: rootUsages }) _) =
  case Map.lookup targetRef rootUsages of
    Just (TcoUsage u) | u.total >= 1 && u.total <= maxCount && u.call == u.total && Set.member expectedArity u.arities ->
      let res = inspectTail root
      in res.valid && res.count == u.total
    _ -> false
  where
  targetRef = TcoLocal targetIdent targetLvl
  same i l = i == targetIdent && l == targetLvl
  empty = { valid: true, count: 0 }
  invalid = { valid: false, count: 0 }
  combine a b = { valid: a.valid && b.valid, count: a.count + b.count }
  hasTarget (TcoAnalysis { usages }) = Map.member targetRef usages
  inspectTail (TcoExpr an syntax) =
    if not (hasTarget an) then empty
    else case syntax of
      Typed _ inner -> inspectTail inner
      TypeApp inner _ -> inspectTail inner
      Branch branches fallback ->
        foldl
          (\acc (Pair cond branchBody) ->
            if not acc.valid then acc
            else if hasTarget (case cond of TcoExpr ca _ -> ca) then invalid
            else combine acc (inspectTail branchBody))
          (inspectTail fallback)
          branches
      Let i l val inner ->
        if hasTarget (case val of TcoExpr va _ -> va) then invalid
        else if same i l then empty
        else inspectTail inner
      App fn args ->
        case unwrapTcoExpr fn of
          Local i l | same i l && NEA.length args == expectedArity ->
            if any (\(TcoExpr ca _) -> hasTarget ca) args then invalid
            else { valid: true, count: 1 }
          _ -> invalid
      _ -> invalid

usedExactlyOnceAsSaturatedApp :: Maybe Ident -> Level -> Int -> TcoExpr -> Boolean
usedExactlyOnceAsSaturatedApp targetIdent targetLvl expectedArity root@(TcoExpr (TcoAnalysis { usages: rootUsages }) _) =
  case Map.lookup targetRef rootUsages of
    Just (TcoUsage u) | u.total == 1 && u.call == 1 && Set.member expectedArity u.arities ->
      let res = inspect root
      in res.valid && res.count == 1
    _ -> false
  where
  targetRef = TcoLocal targetIdent targetLvl
  same i l = i == targetIdent && l == targetLvl
  empty = { valid: true, count: 0 }
  invalid = { valid: false, count: 0 }
  combine a b = { valid: a.valid && b.valid, count: a.count + b.count }
  hasTarget (TcoAnalysis { usages }) = Map.member targetRef usages
  inspectChild acc child@(TcoExpr childAn _) =
    if not acc.valid || acc.count > 1 || not (hasTarget childAn) then acc
    else combine acc (inspect child)
  inspect (TcoExpr an syntax) =
    if not (hasTarget an) then empty
    else case syntax of
      Local i l | same i l -> invalid
      App fn args ->
        case unwrapTcoExpr fn of
          Local i l | same i l ->
            if NEA.length args == expectedArity then
              foldl inspectChild { valid: true, count: 1 } args
            else invalid
          _ -> foldl inspectChild (inspect fn) args
      Let i l v inner ->
        let acc1 = inspect v
        in if same i l then acc1 else inspectChild acc1 inner
      Abs ps inner ->
        if Array.any (\(Tuple i l) -> same i l) (NEA.toArray ps) then empty else inspect inner
      UncurriedAbs ps inner ->
        if Array.any (\(Tuple i l) -> same i l) ps then empty else inspect inner
      UncurriedEffectAbs ps inner ->
        if Array.any (\(Tuple i l) -> same i l) ps then empty else inspect inner
      LetRec l binds inner ->
        if Array.any (\(Tuple i _) -> same (Just i) l) (NEA.toArray binds) then empty
        else foldl (\acc (Tuple _ v) -> inspectChild acc v) (inspect inner) binds
      _ -> foldl inspectChild empty syntax

replaceSaturatedApp
  :: Maybe Ident
  -> Level
  -> Int
  -> (TcoAnalysis -> Array TcoExpr -> TcoExpr)
  -> TcoExpr
  -> TcoExpr
replaceSaturatedApp targetIdent targetLvl expectedArity mkReplacement = go
  where
  targetRef = TcoLocal targetIdent targetLvl
  same i l = i == targetIdent && l == targetLvl
  hasTarget (TcoAnalysis { usages }) = Map.member targetRef usages
  go expr@(TcoExpr analysis syntax) =
    if not (hasTarget analysis) then expr
    else case syntax of
      App fn args ->
        case unwrapTcoExpr fn of
          Local i l | same i l && NEA.length args == expectedArity ->
            mkReplacement analysis (map go (NEA.toArray args))
          _ -> TcoExpr analysis (App (go fn) (map go args))
      Let i l v inner ->
        TcoExpr analysis (Let i l (go v) (if same i l then inner else go inner))
      Abs ps inner ->
        if Array.any (\(Tuple i l) -> same i l) (NEA.toArray ps) then expr
        else TcoExpr analysis (Abs ps (go inner))
      UncurriedAbs ps inner ->
        if Array.any (\(Tuple i l) -> same i l) ps then expr
        else TcoExpr analysis (UncurriedAbs ps (go inner))
      UncurriedEffectAbs ps inner ->
        if Array.any (\(Tuple i l) -> same i l) ps then expr
        else TcoExpr analysis (UncurriedEffectAbs ps (go inner))
      LetRec l binds inner ->
        if Array.any (\(Tuple i _) -> same (Just i) l) (NEA.toArray binds) then expr
        else TcoExpr analysis (LetRec l (map (\(Tuple i v) -> Tuple i (go v)) binds) (go inner))
      _ -> TcoExpr analysis (map go syntax)

-- An unused binding whose RHS is an under-saturated application of a known
-- local multi-argument function to trivial pure arguments only builds a
-- partial closure and cannot diverge or perform effects.
isDeadPurePartialApp :: ExprContext -> TcoExpr -> Boolean
isDeadPurePartialApp { modNameStr, moduleFunctions } expr =
  let
    Tuple fn spine = collectGoSpine expr
    args = getGoSpineArgs spine
  in
    not (Array.null args)
      && Array.all isTrivialArg args
      && case qualifiedTarget fn of
          Just { mbMod, name } ->
            let
              isLocal = case mbMod of
                Nothing -> true
                Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m == modNameStr
            in
              if isLocal then case Map.lookup name moduleFunctions of
                Just info -> Array.length args < Array.length info.fArgs
                Nothing -> false
              else false
          Nothing -> false
  where
  isTrivialArg e = case unwrapTcoExpr e of
    Local _ _ -> true
    Var _ -> true
    Lit _ -> true
    _ -> false

emitNonRecursiveWorker
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> String
  -> String
  -> Parameters
  -> Boolean
  -> Maybe GoType
  -> TcoExpr
  -> TcoExpr
  -> ExprResult
emitNonRecursiveWorker translate context@{ depth, moduleFunctions, bound } nextId originalName name params keepWrapper annotatedRetExpected absBody body =
  let
    directCalls = BoxedHelpers.hasDirectCall originalName (Array.length params) body
    loopBound = bindParameters params bound
    bodyExpected = if keepWrapper && not directCalls then Just TypeValue else annotatedRetExpected
    resBodyMut = translate (context { depth = (depth + 1), bound = loopBound, tcoIdent = (Just name), loopCtx = [], options = { isTail: true, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = bodyExpected }) (nextId + 1) absBody
    newBound = Map.insert originalName { name, goType: TypeValue } bound
  in
    case if keepWrapper && not directCalls then BoxedHelpers.emitBoxedOnly context name params resBodyMut else Nothing of
      Just boxedOnly ->
        let
          resBodyOuter = translate (context { depth = (depth + 1), bound = newBound, tcoIdent = Nothing, mbExpectedExprType = Nothing }) resBodyMut.nextId body
        in
          { stmts: foldMap StmtLeaf (boxedOnly.declarations <> boxedOnly.assignments) <> resBodyOuter.stmts, expr: resBodyOuter.expr, exprType: resBodyOuter.exprType, nextId: resBodyOuter.nextId }
      Nothing ->
        let
          trueFRet = resBodyMut.exprType
          localModuleFunctions = Map.insert name (LocalWorkers.signature context name params trueFRet) moduleFunctions
          worker = LocalWorkers.emit translate context name params keepWrapper true Nothing resBodyMut
          resBodyOuter = translate (context { depth = (depth + 1), moduleFunctions = localModuleFunctions, bound = newBound, tcoIdent = Nothing, mbExpectedExprType = Nothing }) resBodyMut.nextId body
        in
          { stmts: foldMap StmtLeaf (worker.declarations <> worker.assignments) <> resBodyOuter.stmts, expr: resBodyOuter.expr, exprType: resBodyOuter.exprType, nextId: resBodyOuter.nextId }
