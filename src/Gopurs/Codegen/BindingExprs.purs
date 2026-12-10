module Gopurs.Codegen.BindingExprs
  ( nonRecursive
  , recursive
  ) where

import Prelude
import Data.Array as Array
import Data.Array.NonEmpty (NonEmptyArray, toArray)
import Data.Array.NonEmpty as NEA
import Data.Foldable (any, foldMap, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, extractUncurriedAbs, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ControlExprs as ControlExprs
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Opt.Effects.EffectRefHoist as EffectRefHoist
import Gopurs.Codegen.ExprAnalysis (extractExprFuncType, functionResultAfter, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, LocalEnv, TranslateExpr, StmtTree(..), bindParameters, childContext, flattenStmts)
import Gopurs.Ast.GoAst (rawGo, GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, sanitizeName)
import Gopurs.Ast.GoConversions (coerceGoExpr, workerResultType)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Ast.GoTypes (exprTypeToGoType, isCompositeGoType, structFieldGoType)
import Gopurs.Ast.GoFunctions (iterationBindings, loopParameters)
import Gopurs.Codegen.LocalWorkers as LocalWorkers
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Opt.Effects.ImmediateFfiEffects as ImmediateFfiEffects
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import Gopurs.Opt.Effects.ImmediateEffectCombinators as ImmediateEffectCombinators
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
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(Any), Ident(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Level(..), Pair(..))

nonRecursive :: TranslateExpr -> ExprContext -> Int -> Maybe Ident -> Level -> TcoExpr -> TcoExpr -> ExprResult
nonRecursive translate context nextId mbIdent lvl binding body =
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
                newLocalExprTypes = case DirectEffects.effectInnerType (getExprType binding) of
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
            newLocalExprTypes = case DirectEffects.effectInnerType (getExprType binding) of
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
    expectedGoTypeFromAst = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr (getExprType binding)

    mbFunc = extractUncurriedAbs binding
  in
    case mbFunc of
      Just abs | Array.length abs.args > 0 ->
        let
          params0 = LocalWorkers.parameters context abs.args binding
          toGoType = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr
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
              let
                allowed = Set.fromFoldable (map fst params)
                hoistPlan = LocalWorkers.planLocalHoist context allowed [ abs.body ]
                execLocalExprTypesBase = case hoistPlan of
                  Just _ -> Map.empty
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
                      resExec = runDirectEffectBody translate directRet execCtx (nextId + 1) abs.body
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
                      resExec = runDirectEffectBody translate directRet execCtx (nextId + 1) abs.body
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
                            { arrayFold: Nothing, codePointFold: Nothing, reference: lifted.ref, fArgs: lifted.fArgs, fRet: lifted.fRet, arity: lifted.arity }
                            moduleFunctions
                        else moduleFunctions
                      resBodyOuter = translate (context { depth = (depth + 1), moduleFunctions = localModuleFunctions, liftedLocals = newLiftedLocals, bound = newBound, tcoIdent = Nothing, mbExpectedExprType = Nothing }) (nextId + 1) body
                    in
                      resBodyOuter
                  Nothing ->
                    let
                      loopBound = bindParameters params bound
                      resBodyMut = translate (context { depth = (depth + 1), bound = loopBound, tcoIdent = (Just name), loopCtx = [], options = { isTail: true, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = annotatedRetExpected }) (nextId + 1) abs.body
                      -- The binding is non-recursive: infer its native result before
                      -- publishing the signature to callers. Only its curried wrapper
                      -- crosses the Value boundary, which can otherwise copy whole lists.
                      trueFRet = resBodyMut.exprType
                      localModuleFunctions = Map.insert name (LocalWorkers.signature context name params trueFRet) moduleFunctions
                      worker = LocalWorkers.emit translate context name params keepWrapper true Nothing resBodyMut

                      newBound = Map.insert originalName { name, goType: TypeValue } bound
                      resBodyOuter = translate (context { depth = (depth + 1), moduleFunctions = localModuleFunctions, bound = newBound, tcoIdent = Nothing, mbExpectedExprType = Nothing }) resBodyMut.nextId body
                    in
                      { stmts: foldMap StmtLeaf (worker.declarations <> worker.assignments) <> resBodyOuter.stmts, expr: resBodyOuter.expr, exprType: resBodyOuter.exprType, nextId: resBodyOuter.nextId }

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
                  (\field -> structFieldGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors info.vars modNameStr field."type" == TypeValue)
                  info.fields
                Nothing -> false
            _ -> false
          actualGoType = fromMaybe
            ( if expectedGoTypeFromAst == TypeValue
                || (resBinding.exprType == TypeValue && isCompositeGoType expectedGoTypeFromAst && not isUnboxableClassDict)
                || isSameAdtStructValue expectedGoTypeFromAst resBinding.exprType
              then resBinding.exprType
              else expectedGoTypeFromAst
            )
            bindingExpected
          newBound = Map.insert originalName { name, goType: actualGoType } bound
          newLocalExprTypes = case getExprType binding of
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

recursive :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Level -> NonEmptyArray (Tuple Ident TcoExpr) -> TcoExpr -> ExprResult
recursive translate context@{ metadata, codegenStateRef, depth, modNameStr, recVars, moduleFunctions } nextId (TcoExpr tcoAnalysis _) lvl bindings body =
  let
    allocated = allocateRecursive context nextId lvl (toArray bindings)
    combinedRecVars = recVars <> map (\(Tuple (Ident i) _) -> sanitizeName i) (toArray bindings)

    isLoop = (unwrap tcoAnalysis).role.isLoop
    parsedFns =
      traverse (\(Tuple (Ident name) val) -> map (\abs -> { rawIdent: name, ident: sanitizeName name, args: abs.args, body: abs.body, val }) (extractUncurriedAbs val)) (toArray bindings)
    mutRecBinds = case parsedFns of
      Just allFns | isLoop || Array.all (\fn -> not (Array.null fn.args)) allFns -> Just allFns
      _ -> Nothing
  in
    case mutRecBinds of
      Just allFns ->
        let
          fns = pruneUnreachablePeers lvl allFns body
          standaloneGroup = isLoop && Array.length fns == 1
          -- Resolve parameters once, then publish every provisional signature
          -- before translating any body. The annotated return is provisional:
          -- bodies refine the function table in source order.
          workers = map
            ( \fn ->
                let
                  oldName = localId (Just (Ident fn.ident)) lvl
                  boundInfo = fromMaybe { name: oldName, goType: TypeValue } (Map.lookup oldName allocated.newBound)
                  newName = boundInfo.name
                  params = LocalWorkers.parameters context fn.args fn.val
                  -- The annotation flattens function-valued results into its
                  -- argument list. Only consume the worker's actual binders:
                  -- a recursive lookup may return a function still to apply.
                  expectedReturn = map (functionResultAfter (Array.length fn.args)) (extractExprFuncType (getExprType fn.val))
                  toGoType = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr
                  resultType = case expectedReturn of
                    Just ty -> workerResultType toGoType ty
                    Nothing -> TypeValue
                in
                  { oldName, newName, params, expectedReturn, resultType, body: fn.body }
            )
            fns
          directEffectSingle = case workers, fns of
            [ worker ], [ fn ] | Array.length worker.params >= 1 ->
              let
                arity = Array.length worker.params
                keepW = LocalWorkers.needsWrapper worker.oldName arity body
                  || LocalWorkers.needsWrapper worker.oldName arity fn.val
                concreteParams = Array.all (DirectEffects.isConcreteDirectType <<< snd) worker.params
              in
                if keepW || not concreteParams then Nothing
                else case extractExprFuncType (getExprType fn.val) of
                  Just sig | Array.length worker.params == Array.length sig.fArgs ->
                    case DirectEffects.directEffectReturnType metadata modNameStr sig.fRet of
                      Nothing -> Nothing
                      Just directRet ->
                        let
                          immediateOnly =
                            DirectEffects.usedOnlyInImmediateEffectPositions context.options.inEffectBlock worker.oldName arity body
                              && DirectEffects.usedOnlyInImmediateEffectPositions true worker.oldName arity worker.body
                          allowed = Set.insert worker.oldName (Set.fromFoldable (map fst worker.params))
                          hoistPlan = LocalWorkers.planLocalHoist context allowed [ worker.body ]
                          canHoist = case hoistPlan of
                            Just _ -> true
                            Nothing -> false
                          capParams = case hoistPlan of
                            Just hp -> hp.capParams
                            Nothing -> []
                          outerCaptures = case hoistPlan of
                            Just hp -> hp.outerCaptures
                            Nothing -> []
                          outerCaptureKeys = case hoistPlan of
                            Just hp -> hp.outerCaptureKeys
                            Nothing -> []
                          innerCaptures = case hoistPlan of
                            Just hp -> hp.innerCaptures
                            Nothing -> []
                          innerCaptureKeys = case hoistPlan of
                            Just hp -> hp.innerCaptureKeys
                            Nothing -> []
                          execRef =
                            if canHoist then
                              let symName = unsafePerformEffect do
                                    state <- Ref.read codegenStateRef
                                    Ref.modify_ (\cur -> cur { globalId = cur.globalId + 1 }) codegenStateRef
                                    pure ("Exec_" <> modNameStr <> "___gopurs_localrec_" <> show state.globalId)
                              in SymbolReference (generated modNameStr symName)
                            else LocalReference ("Exec_local_" <> modNameStr <> "_" <> worker.newName)
                          directInfo =
                            { reference: execRef
                            , fArgs: map snd worker.params
                            , fRet: directRet
                            , arity
                            , inlineBody: Nothing
                            , captures: outerCaptures
                            , captureKeys: outerCaptureKeys
                            }
                          selfDirectInfo = directInfo { captures = innerCaptures, captureKeys = innerCaptureKeys }
                          execLoopLabel = "exec_" <> worker.newName
                          execLoopCtx =
                            [ { ident: worker.newName
                              , loopLabel: execLoopLabel
                              , loopParams: map fst (loopParameters worker.params)
                              , goTypes: map snd worker.params
                              , extraMutates: []
                              }
                            ]
                          execDirectEffects = case hoistPlan of
                            Just hp -> Map.insert worker.newName selfDirectInfo hp.remappedDirect
                            Nothing -> Map.insert worker.newName directInfo context.directEffects
                          remappedLifted = case hoistPlan of
                            Just hp -> hp.remappedLifted
                            Nothing -> context.liftedLocals
                          execBound = case hoistPlan of
                            Just hp ->
                              bindParameters worker.params (Map.insert worker.oldName { name: worker.newName, goType: TypeValue } hp.baseBound)
                            Nothing -> bindParameters worker.params (Map.insert worker.oldName { name: worker.newName, goType: TypeValue } allocated.newBound)
                          execParamExprTypes = foldl
                            (\acc (Tuple (Tuple pKey _) exprTy) -> case exprTy of
                              Any -> acc
                              ty -> Map.insert pKey ty acc)
                            (if canHoist then Map.empty else context.localExprTypes)
                            (Array.zip worker.params sig.fArgs)
                          execCtx =
                            case hoistPlan of
                              Just hp ->
                                context
                                  { depth = 0
                                  , recVars = combinedRecVars
                                  , moduleFunctions = hp.hoistGlobalFns
                                  , directEffects = execDirectEffects
                                  , liftedLocals = remappedLifted
                                  , inlineLoops = Map.empty
                                  , bound = execBound
                                  , localExprTypes = execParamExprTypes
                                  , tcoIdent = Just worker.newName
                                  , loopCtx = execLoopCtx
                                  , options = { isTail: true, inEffectBlock: true }
                                  , mbExpectedExprType = Nothing
                                  , mbExpectedGoType = Just directRet
                                  }
                              Nothing ->
                                context
                                  { depth = depth + 1
                                  , recVars = combinedRecVars
                                  , directEffects = execDirectEffects
                                  , bound = execBound
                                  , localExprTypes = execParamExprTypes
                                  , tcoIdent = Just worker.newName
                                  , loopCtx = execLoopCtx
                                  , options = { isTail: true, inEffectBlock: true }
                                  , mbExpectedExprType = Nothing
                                  , mbExpectedGoType = Just directRet
                                  }
                          resExec = runDirectEffectBody translate directRet execCtx allocated.nextId worker.body
                          retExpr = coerceGoExpr codegenStateRef modNameStr resExec.expr resExec.exprType directRet
                          rawExecStmts = flattenStmts resExec.stmts <> [ GoReturn retExpr ]
                          hasExecLoop = SlabLoops.hasContinue execLoopLabel rawExecStmts
                          execLoopParams = loopParameters worker.params
                          execParams = if hasExecLoop then execLoopParams else worker.params
                          execGoBody =
                            if hasExecLoop then
                              let
                                execLoopNames = map fst execLoopParams
                                invHoisted = EffectRefHoist.hoistInvariantParams worker.params execLoopParams execLoopNames rawExecStmts
                                capInvariants = Set.fromFoldable (map fst capParams)
                              in
                                case EffectRefHoist.hoistWithInvariants capInvariants worker.params execLoopNames invHoisted.preLoop invHoisted.loopStmts of
                                  Just hoisted ->
                                    let afterMul = EffectRefHoist.guardLoopIntMuls capInvariants worker.params execLoopNames hoisted.preLoop hoisted.loopStmts
                                    in GoBlock (afterMul.preLoop <> [ GoFor execLoopLabel afterMul.loopStmts ])
                                  Nothing ->
                                    GoBlock [ GoFor execLoopLabel (iterationBindings worker.params <> rawExecStmts) ]
                            else GoBlock rawExecStmts
                          localExecDecls = case execRef of
                            SymbolReference sym ->
                              let decl = GoFunctionDecl { name: sym, params: capParams <> execParams, result: directRet, body: execGoBody }
                              in unsafePerformEffect do
                                Ref.modify_ (\cur -> cur { declarations = cur.declarations <> [ decl ] }) codegenStateRef
                                pure []
                            LocalReference execName ->
                              let funcTypeStr = "func(" <> String.joinWith ", " (map (goTypeToStr <<< snd) worker.params) <> ") " <> goTypeToStr directRet
                                  funcLit = GoFuncBlock execParams [ execGoBody ] directRet
                              in
                                [ rawGo ("var " <> execName <> " " <> funcTypeStr)
                                , rawGo ("_ = " <> execName)
                                , GoMutate execName funcLit
                                ]
                        in Just
                          { worker
                          , directInfo
                          , immediateOnly
                          , localExecDecls
                          , nextId: resExec.nextId
                          }
                  _ -> Nothing
            _, _ -> Nothing
          directEffectMutual =
            if Array.length workers < 2 then Nothing
            else do
              let
                checkWorker (Tuple worker fn) = do
                  let arity = Array.length worker.params
                  if arity < 1 then Nothing
                  else if not (Array.all (DirectEffects.isConcreteDirectType <<< snd) worker.params) then Nothing
                  else if LocalWorkers.needsWrapper worker.oldName arity body
                    || Array.any (\peer -> LocalWorkers.needsWrapper worker.oldName arity peer.val) fns then Nothing
                  else case extractExprFuncType (getExprType fn.val) of
                    Just sig | arity == Array.length sig.fArgs -> do
                      directRet <- DirectEffects.directEffectReturnType metadata modNameStr sig.fRet
                      pure { worker, sig, directRet, arity }
                    _ -> Nothing
              rawSpecs <- traverse checkWorker (Array.zip workers fns)
              let
                immediateOnly = Array.all
                  (\s ->
                    DirectEffects.usedOnlyInImmediateEffectPositions context.options.inEffectBlock s.worker.oldName (Array.length s.worker.params) body
                      && Array.all (\peer -> DirectEffects.usedOnlyInImmediateEffectPositions true s.worker.oldName (Array.length s.worker.params) peer.body) workers)
                  rawSpecs
                -- Collect free vars across the entire mutual group (excluding all peers and each peer's own params).
                peerOldNames = Set.fromFoldable (map (\s -> s.worker.oldName) rawSpecs)
                allAllowed = foldl (\acc s -> Set.union acc (Set.fromFoldable (map fst s.worker.params))) peerOldNames rawSpecs
                -- Check free vars per body with its own param scope + all peer names, then union.
                mutualFreeBodies = map (\s -> s.worker.body) rawSpecs
                hoistPlan =
                  if Array.all (\s ->
                    let perBodyAllowed = Set.union peerOldNames (Set.fromFoldable (map fst s.worker.params))
                        perFree = LocalWorkers.freeLocalsIn perBodyAllowed s.worker.body
                        allFree = LocalWorkers.freeLocalsIn allAllowed s.worker.body
                    in perFree == allFree) rawSpecs then
                    LocalWorkers.planLocalHoist context allAllowed mutualFreeBodies
                  else Nothing
                specs = map
                  (\s -> case hoistPlan of
                    Just hp ->
                      let
                        symName = unsafePerformEffect do
                          state <- Ref.read codegenStateRef
                          Ref.modify_ (\cur -> cur { globalId = cur.globalId + 1 }) codegenStateRef
                          pure ("Exec_" <> modNameStr <> "___gopurs_localmut_" <> show state.globalId)
                        sym = generated modNameStr symName
                        outerInfo =
                          { reference: SymbolReference sym
                          , fArgs: map snd s.worker.params
                          , fRet: s.directRet
                          , arity: s.arity
                          , inlineBody: Nothing
                          , captures: hp.outerCaptures
                          , captureKeys: hp.outerCaptureKeys
                          }
                        innerInfo = outerInfo { captures = hp.innerCaptures, captureKeys = hp.innerCaptureKeys }
                      in { worker: s.worker, sig: s.sig, directRet: s.directRet, execRef: SymbolReference sym, outerInfo, innerInfo }
                    Nothing ->
                      let
                        execName = "Exec_local_" <> modNameStr <> "_" <> s.worker.newName
                        info =
                          { reference: LocalReference execName
                          , fArgs: map snd s.worker.params
                          , fRet: s.directRet
                          , arity: s.arity
                          , inlineBody: Nothing
                          , captures: []
                          , captureKeys: []
                          }
                      in { worker: s.worker, sig: s.sig, directRet: s.directRet, execRef: LocalReference execName, outerInfo: info, innerInfo: info })
                  rawSpecs
                groupDirectEffectsOuter = foldl (\acc s -> Map.insert s.worker.newName s.outerInfo acc) context.directEffects specs
                groupDirectEffectsInner = case hoistPlan of
                  Just hp -> foldl (\acc s -> Map.insert s.worker.newName s.innerInfo acc) hp.remappedDirect specs
                  Nothing -> groupDirectEffectsOuter
                groupBoundOuter = foldl (\acc s -> Map.insert s.worker.oldName { name: s.worker.newName, goType: TypeValue } acc) allocated.newBound specs
                groupBoundInner = case hoistPlan of
                  Just hp -> foldl (\acc s -> Map.insert s.worker.oldName { name: s.worker.newName, goType: TypeValue } acc) hp.baseBound specs
                  Nothing -> groupBoundOuter
                varDecls = Array.concatMap
                  (\s -> case s.execRef of
                    SymbolReference _ -> []
                    LocalReference execName ->
                      let funcTypeStr = "func(" <> String.joinWith ", " (map (goTypeToStr <<< snd) s.worker.params) <> ") " <> goTypeToStr s.directRet
                      in [ rawGo ("var " <> execName <> " " <> funcTypeStr), rawGo ("_ = " <> execName) ])
                  specs
                capParams = case hoistPlan of
                  Just hp -> hp.capParams
                  Nothing -> []
                capInvariants = Set.fromFoldable (map fst capParams)
                built = foldl
                  (\acc s ->
                    let
                      execLoopLabel = "exec_" <> s.worker.newName
                      execLoopCtx =
                        [ { ident: s.worker.newName
                          , loopLabel: execLoopLabel
                          , loopParams: map fst (loopParameters s.worker.params)
                          , goTypes: map snd s.worker.params
                          , extraMutates: []
                          }
                        ]
                      execParamExprTypes = foldl
                        (\m (Tuple (Tuple pKey _) exprTy) -> case exprTy of
                          Any -> m
                          ty -> Map.insert pKey ty m)
                        (case hoistPlan of
                          Just _ -> Map.empty
                          Nothing -> context.localExprTypes)
                        (Array.zip s.worker.params s.sig.fArgs)
                      execCtx = case hoistPlan of
                        Just hp -> context
                          { depth = 0
                          , recVars = combinedRecVars
                          , moduleFunctions = hp.hoistGlobalFns
                          , directEffects = groupDirectEffectsInner
                          , liftedLocals = hp.remappedLifted
                          , inlineLoops = Map.empty
                          , bound = bindParameters s.worker.params groupBoundInner
                          , localExprTypes = execParamExprTypes
                          , tcoIdent = Just s.worker.newName
                          , loopCtx = execLoopCtx
                          , options = { isTail: true, inEffectBlock: true }
                          , mbExpectedExprType = Nothing
                          , mbExpectedGoType = Just s.directRet
                          }
                        Nothing -> context
                          { depth = depth + 1
                          , recVars = combinedRecVars
                          , directEffects = groupDirectEffectsInner
                          , bound = bindParameters s.worker.params groupBoundInner
                          , localExprTypes = execParamExprTypes
                          , tcoIdent = Just s.worker.newName
                          , loopCtx = execLoopCtx
                          , options = { isTail: true, inEffectBlock: true }
                          , mbExpectedExprType = Nothing
                          , mbExpectedGoType = Just s.directRet
                          }
                      resExec = runDirectEffectBody translate s.directRet execCtx acc.nextId s.worker.body
                      retExpr = coerceGoExpr codegenStateRef modNameStr resExec.expr resExec.exprType s.directRet
                      rawExecStmts = flattenStmts resExec.stmts <> [ GoReturn retExpr ]
                      hasExecLoop = SlabLoops.hasContinue execLoopLabel rawExecStmts
                      execLoopParams = loopParameters s.worker.params
                      execParams = if hasExecLoop then execLoopParams else s.worker.params
                      execGoBody =
                        if hasExecLoop then
                          let
                            execLoopNames = map fst execLoopParams
                            invHoisted = EffectRefHoist.hoistInvariantParams s.worker.params execLoopParams execLoopNames rawExecStmts
                          in
                            case EffectRefHoist.hoistWithInvariants capInvariants s.worker.params execLoopNames invHoisted.preLoop invHoisted.loopStmts of
                              Just hoisted ->
                                let afterMul = EffectRefHoist.guardLoopIntMuls capInvariants s.worker.params execLoopNames hoisted.preLoop hoisted.loopStmts
                                in GoBlock (afterMul.preLoop <> [ GoFor execLoopLabel afterMul.loopStmts ])
                              Nothing ->
                                GoBlock [ GoFor execLoopLabel (iterationBindings s.worker.params <> rawExecStmts) ]
                        else GoBlock rawExecStmts
                    in case s.execRef of
                      SymbolReference sym ->
                        let
                          decl = GoFunctionDecl { name: sym, params: capParams <> execParams, result: s.directRet, body: execGoBody }
                          _ = unsafePerformEffect (Ref.modify_ (\cur -> cur { declarations = cur.declarations <> [ decl ] }) codegenStateRef)
                        in { stmts: acc.stmts, nextId: resExec.nextId }
                      LocalReference execName ->
                        let funcLit = GoFuncBlock execParams [ execGoBody ] s.directRet
                        in { stmts: Array.snoc acc.stmts (GoMutate execName funcLit), nextId: resExec.nextId })
                  { stmts: varDecls, nextId: allocated.nextId }
                  specs
              pure
                { directEffects: groupDirectEffectsOuter
                , boundOuter: groupBoundOuter
                , immediateOnly
                , localExecDecls: built.stmts
                , nextId: built.nextId
                }
          inlineLoopCandidate = case workers, fns of
            [ worker ], [ fn ] | standaloneGroup ->
              let
                keepW = LocalWorkers.needsWrapper worker.oldName (Array.length worker.params) body
                  || LocalWorkers.needsWrapper worker.oldName (Array.length worker.params) fn.val
                concreteSig = Array.all (LocalWorkers.isConcreteGoType <<< snd) worker.params
              in
                not keepW
                  && concreteSig
                  && usedExactlyOnceDirectlyAsSaturatedApp (Just (Ident fn.rawIdent)) lvl (Array.length worker.params) body
            _, _ -> false
          hoistTarget = if inlineLoopCandidate then Nothing else case workers of
            [ worker ] ->
              let
                keepW = LocalWorkers.needsWrapper worker.oldName (Array.length worker.params) body
                  || Array.any (\peer -> LocalWorkers.needsWrapper worker.oldName (Array.length worker.params) peer.val) fns
                allowed = Set.insert worker.oldName (Set.fromFoldable (map fst worker.params))
                concreteSig = Array.all (LocalWorkers.isConcreteGoType <<< snd) worker.params
                  && LocalWorkers.isConcreteGoType worker.resultType
              in
                if not keepW && concreteSig then
                  case LocalWorkers.planLocalHoist context allowed [ worker.body ] of
                    Just hp ->
                      let
                        hoistSymName = unsafePerformEffect do
                          state <- Ref.read codegenStateRef
                          Ref.modify_ (\cur -> cur { globalId = cur.globalId + 1 }) codegenStateRef
                          pure ("Call_" <> modNameStr <> "___gopurs_localrec_" <> show state.globalId)
                      in Just { worker, symName: hoistSymName, ref: SymbolReference (generated modNameStr hoistSymName), hoistPlan: hp }
                    Nothing -> Nothing
                else Nothing
            _ -> Nothing

          published = foldl
            (\acc worker ->
              let
                baseSig = LocalWorkers.signature context worker.newName worker.params worker.resultType
                useLiftedCaps = case hoistTarget of
                  Just ht | ht.worker.newName == worker.newName && not (Array.null ht.hoistPlan.capParams) -> true
                  _ -> false
                sig = case hoistTarget of
                  Just ht | ht.worker.newName == worker.newName -> baseSig { reference = ht.ref }
                  _ -> baseSig
                newFunctions =
                  if useLiftedCaps then acc.functions
                  else Map.insert worker.newName sig acc.functions
              in
              { functions: newFunctions
              -- The local value is the boxed curried wrapper. Saturated calls
              -- obtain the native ABI from the separate function table.
              , bound: Map.insert worker.oldName { name: worker.newName, goType: TypeValue } acc.bound
              })
            { functions: moduleFunctions, bound: allocated.newBound }
            workers

        in
          case directEffectSingle, directEffectMutual of
            Just de, _ | de.immediateOnly ->
              let
                newDirectEffects = Map.insert de.worker.newName de.directInfo context.directEffects
                newBoundOuter = Map.insert de.worker.oldName { name: de.worker.newName, goType: TypeValue } allocated.newBound
                resBodyOuter = translate
                  (context
                    { depth = depth + 1
                    , recVars = combinedRecVars
                    , directEffects = newDirectEffects
                    , bound = newBoundOuter
                    , tcoIdent = Nothing
                    , mbExpectedExprType = Nothing
                    })
                  de.nextId
                  body
              in
                { stmts: foldMap StmtLeaf de.localExecDecls <> resBodyOuter.stmts
                , expr: resBodyOuter.expr
                , exprType: resBodyOuter.exprType
                , nextId: resBodyOuter.nextId
                }
            _, Just dm | dm.immediateOnly ->
              let
                resBodyOuter = translate
                  (context
                    { depth = depth + 1
                    , recVars = combinedRecVars
                    , directEffects = dm.directEffects
                    , bound = dm.boundOuter
                    , tcoIdent = Nothing
                    , mbExpectedExprType = Nothing
                    })
                  dm.nextId
                  body
              in
                { stmts: foldMap StmtLeaf dm.localExecDecls <> resBodyOuter.stmts
                , expr: resBodyOuter.expr
                , exprType: resBodyOuter.exprType
                , nextId: resBodyOuter.nextId
                }
            _, _ ->
              let
                extraDirectEffects = case directEffectSingle, directEffectMutual of
                  Just de, _ -> Map.insert de.worker.newName de.directInfo context.directEffects
                  _, Just dm -> dm.directEffects
                  _, _ -> context.directEffects
                extraDirectDecls = case directEffectSingle, directEffectMutual of
                  Just de, _ -> de.localExecDecls
                  _, Just dm -> dm.localExecDecls
                  _, _ -> []
                startNextId = case directEffectSingle, directEffectMutual of
                  Just de, _ -> de.nextId
                  _, Just dm -> dm.nextId
                  _, _ -> allocated.nextId
                translatedWorkers = foldl
                  ( \acc worker ->
                      let
                        { oldName, newName, params } = worker
                        currentLoopCtx =
                          if isLoop then
                            [ { ident: newName, loopLabel: newName, loopParams: map fst (loopParameters params), goTypes: map snd params, extraMutates: [] } ]
                          else []
                        isHoistedWorker = case hoistTarget of
                          Just ht -> ht.worker.newName == newName
                          Nothing -> false
                        -- Peer bindings keep the provisional view; only the function
                        -- table sees results inferred for earlier bodies in the group.
                        workerBound = case hoistTarget of
                          Just ht | ht.worker.newName == newName ->
                            bindParameters params (Map.insert oldName { name: newName, goType: TypeValue } ht.hoistPlan.baseBound)
                          _ -> bindParameters params published.bound
                        workerCtx =
                          case hoistTarget of
                            Just ht | ht.worker.newName == newName ->
                              let
                                hp = ht.hoistPlan
                                innerLifted =
                                  if Array.null hp.capParams then hp.remappedLifted
                                  else
                                    Map.insert newName
                                      { ref: ht.ref
                                      , fArgs: map snd params
                                      , fRet: worker.resultType
                                      , arity: Array.length params
                                      , captures: hp.innerCaptures
                                      , captureKeys: hp.innerCaptureKeys
                                      }
                                      hp.remappedLifted
                                innerGlobalFns = Map.filter (\info -> case info.reference of
                                  LocalReference _ -> false
                                  _ -> true) acc.moduleFunctions
                              in
                                context
                                  { depth = 0
                                  , recVars = combinedRecVars
                                  , moduleFunctions = innerGlobalFns
                                  , directEffects = hp.remappedDirect
                                  , liftedLocals = innerLifted
                                  , inlineLoops = Map.empty
                                  , bound = workerBound
                                  , tcoIdent = (if isLoop then Just newName else Nothing)
                                  , loopCtx = currentLoopCtx
                                  , options = { isTail: isLoop, inEffectBlock: false }
                                  , mbExpectedExprType = worker.expectedReturn
                                  , mbExpectedGoType = Just worker.resultType
                                  }
                            _ ->
                              context
                                { depth = (depth + 1)
                                , recVars = combinedRecVars
                                , moduleFunctions = acc.moduleFunctions
                                , directEffects = extraDirectEffects
                                , bound = workerBound
                                , tcoIdent = (if isLoop then Just newName else Nothing)
                                , loopCtx = currentLoopCtx
                                , options = { isTail: isLoop, inEffectBlock: false }
                                , mbExpectedExprType = worker.expectedReturn
                                , mbExpectedGoType = Just worker.resultType
                                }
                        resBodyMut0 = translate workerCtx acc.nextId worker.body
                        -- Hoisted and non-loop recursive workers call themselves via the published
                        -- native signature (`worker.resultType`), so match that exact return ABI.
                        resBodyMut =
                          if (isLoop && not isHoistedWorker) || resBodyMut0.exprType == worker.resultType then resBodyMut0
                          else resBodyMut0
                            { expr = coerceGoExpr codegenStateRef modNameStr resBodyMut0.expr resBodyMut0.exprType worker.resultType
                            , exprType = worker.resultType
                            }
                        trueFRet = resBodyMut.exprType
                        keepWrapper = LocalWorkers.needsWrapper oldName (Array.length params) body
                          || Array.any (\peer -> LocalWorkers.needsWrapper oldName (Array.length params) peer.val) fns
                      in
                        case hoistTarget of
                          Just ht | ht.worker.newName == newName ->
                            let
                              hp = ht.hoistPlan
                              emittedRef = LocalWorkers.emitTopLevelWithCaps translate (workerCtx { bound = Map.insert oldName { name: newName, goType: TypeValue } hp.baseBound }) ht.symName newName hp.capParams params (if isLoop then Just worker.body else Nothing) resBodyMut
                              newFunctions =
                                if Array.null hp.capParams then
                                  let finalSig = (LocalWorkers.signature context newName params trueFRet) { reference = emittedRef }
                                  in Map.insert newName finalSig acc.moduleFunctions
                                else acc.moduleFunctions
                              newLifted =
                                if Array.null hp.capParams then acc.liftedLocals
                                else
                                  Map.insert newName
                                    { ref: emittedRef
                                    , fArgs: map snd params
                                    , fRet: trueFRet
                                    , arity: Array.length params
                                    , captures: hp.outerCaptures
                                    , captureKeys: hp.outerCaptureKeys
                                    }
                                    acc.liftedLocals
                              newBound2 = Map.insert oldName { name: newName, goType: TypeValue } acc.newBound
                            in
                              { declarations: acc.declarations, stmts: acc.stmts, nextId: resBodyMut.nextId, moduleFunctions: newFunctions, liftedLocals: newLifted, inlineLoops: acc.inlineLoops, newBound: newBound2 }
                          _ ->
                            let
                              mbInlineLoop =
                                if inlineLoopCandidate && LocalWorkers.isConcreteGoType trueFRet then
                                  let
                                    loopId = show resBodyMut.nextId
                                    resVar = "__loop_res_" <> loopId
                                    doneLabel = "__loop_done_" <> loopId
                                  in LocalWorkers.buildInlineLoop translate (context { bound = published.bound, directEffects = extraDirectEffects }) newName resVar doneLabel params worker.body resBodyMut
                                else Nothing
                            in case mbInlineLoop of
                              Just il ->
                                let
                                  newBound2 = Map.insert oldName { name: newName, goType: TypeValue } acc.newBound
                                  newInlineLoops = Map.insert newName il acc.inlineLoops
                                in
                                  { declarations: acc.declarations, stmts: acc.stmts, nextId: resBodyMut.nextId + 1, moduleFunctions: acc.moduleFunctions, liftedLocals: acc.liftedLocals, inlineLoops: newInlineLoops, newBound: newBound2 }
                              Nothing ->
                                let
                                  emitted = LocalWorkers.emit translate (context { bound = published.bound, directEffects = extraDirectEffects }) newName params keepWrapper standaloneGroup (if isLoop then Just worker.body else Nothing) resBodyMut
                                  baseSig = LocalWorkers.signature context newName params trueFRet
                                  finalSig = case emitted.hoisted of
                                    Just ref -> baseSig { reference = ref }
                                    Nothing -> baseSig
                                  newFunctions = Map.insert newName finalSig acc.moduleFunctions
                                  newBound2 = Map.insert oldName { name: newName, goType: TypeValue } acc.newBound
                                in
                                  { declarations: acc.declarations <> emitted.declarations, stmts: acc.stmts <> emitted.assignments, nextId: resBodyMut.nextId, moduleFunctions: newFunctions, liftedLocals: acc.liftedLocals, inlineLoops: acc.inlineLoops, newBound: newBound2 }
                  )
                  { declarations: extraDirectDecls, stmts: [], nextId: startNextId, moduleFunctions: published.functions, liftedLocals: context.liftedLocals, inlineLoops: context.inlineLoops, newBound: published.bound }
                  workers
                resBodyOuter = translate (context { depth = (depth + 1), recVars = combinedRecVars, moduleFunctions = translatedWorkers.moduleFunctions, directEffects = extraDirectEffects, liftedLocals = translatedWorkers.liftedLocals, inlineLoops = translatedWorkers.inlineLoops, bound = translatedWorkers.newBound, tcoIdent = Nothing, mbExpectedExprType = Nothing }) translatedWorkers.nextId body
              in
                -- Every function in the recursive group must be in scope
                -- before emitting bodies that can refer to its peers.
                { stmts: foldMap StmtLeaf (translatedWorkers.declarations <> translatedWorkers.stmts) <> resBodyOuter.stmts, expr: resBodyOuter.expr, exprType: resBodyOuter.exprType, nextId: resBodyOuter.nextId }

      Nothing ->
        initializeRecursiveValues translate (context { recVars = combinedRecVars }) isLoop allocated (toArray bindings) body

-- Drop unreachable pure peer abstractions in a multi-function LetRec group
-- when body references at least one binding in the group (e.g. after PBO
-- specializes one recursive entry and leaves the unspecialized peer dead).
pruneUnreachablePeers
  :: forall r
   . Level
  -> Array { rawIdent :: String, val :: TcoExpr | r }
  -> TcoExpr
  -> Array { rawIdent :: String, val :: TcoExpr | r }
pruneUnreachablePeers lvl fns body
  | Array.length fns <= 1 = fns
  | otherwise =
      let
        keyOf fn = localId (Just (Ident fn.rawIdent)) lvl
        initial = Set.fromFoldable (Array.mapMaybe (\fn ->
          let k = keyOf fn in if mentionsLocal k body then Just k else Nothing) fns)
      in
        if Set.isEmpty initial then fns
        else
          let
            reachable = expand initial
            expand seen =
              let
                next = foldl (\acc fn ->
                  if Set.member (keyOf fn) seen then
                    foldl (\inner peer ->
                      let pk = keyOf peer
                      in if not (Set.member pk inner) && mentionsLocal pk fn.val then Set.insert pk inner else inner)
                      acc fns
                  else acc) seen fns
              in if Set.size next == Set.size seen then seen else expand next
          in Array.filter (\fn -> Set.member (keyOf fn) reachable) fns
  where
  mentionsLocal target (TcoExpr _ syntax) = case syntax of
    Local ident level -> localId ident level == target
    _ -> any (mentionsLocal target) syntax

type RecursiveAllocation =
  { newBound :: LocalEnv
  , newNames :: Array { oldName :: String, newName :: String }
  , nextId :: Int
  }

-- Reserve both local and module-wide identifiers before inspecting the group.
-- Every initializer receives the same complete set of renamed bindings.
allocateRecursive :: ExprContext -> Int -> Level -> Array (Tuple Ident TcoExpr) -> RecursiveAllocation
allocateRecursive { metadata, codegenStateRef, modNameStr, bound } nextId lvl =
  foldl
    (\acc (Tuple ident value) ->
      let
        oldName = localId (Just ident) lvl
        globalId = unsafePerformEffect do
          state <- Ref.read codegenStateRef
          Ref.modify_ (\current -> current { globalId = current.globalId + 1 }) codegenStateRef
          pure state.globalId
        newName = oldName <> "_" <> show acc.nextId <> "_" <> show globalId
        goType = exprTypeToGoType metadata.sharedRecords metadata.pointerAdtPaths metadata.enumAdts metadata.elidedCtors modNameStr (getExprType value)
      in
        { newBound: Map.insert oldName { name: newName, goType } acc.newBound
        , newNames: Array.snoc acc.newNames { oldName, newName }
        , nextId: acc.nextId + 1
        })
    { newBound: bound, newNames: [], nextId }

-- An early read must not observe Go's zero value. Initializers and the closures
-- they create read through cells; publish each pointer only after its complete
-- initializer and coercion. The enclosing body uses the initialized values.
initializeRecursiveValues :: TranslateExpr -> ExprContext -> Boolean -> RecursiveAllocation -> Array (Tuple Ident TcoExpr) -> TcoExpr -> ExprResult
initializeRecursiveValues translate context@{ codegenStateRef, modNameStr, depth } isLoop allocated bindings body =
  let
    initializingBound = foldl
      (\acc name -> Map.update (\binding -> Just (binding { name = "(*" <> name.newName <> "_cell)" })) name.oldName acc)
      allocated.newBound allocated.newNames
    initialized = foldl
      (\acc (Tuple (Tuple _ value) name) ->
        let
          valueResult = translate ((childContext context Nothing) { bound = initializingBound }) acc.nextId value
          expected = (fromMaybe { name: name.newName, goType: TypeValue } (Map.lookup name.oldName allocated.newBound)).goType
          assigned = coerceGoExpr codegenStateRef modNameStr valueResult.expr valueResult.exprType expected
        in
          { stmts: acc.stmts <> valueResult.stmts
              <> StmtLeaf (GoMutate name.newName assigned)
              <> StmtLeaf (GoMutate (name.newName <> "_cell") (rawGo ("&" <> name.newName)))
          , values: Array.snoc acc.values { name: name.newName, goType: expected }
          , nextId: valueResult.nextId
          })
      { stmts: StmtEmpty, values: [], nextId: allocated.nextId }
      (Array.zip bindings allocated.newNames)
    declarations = map (\value -> rawGo ("var " <> value.name <> " " <> goTypeToStr value.goType <> "\n_ = " <> value.name
      <> "\nvar " <> value.name <> "_cell *" <> goTypeToStr value.goType <> "\n_ = " <> value.name <> "_cell"
      <> "\n// FALLBACK TCO: isLoop=" <> show isLoop <> " len=" <> show (Array.length bindings))) initialized.values
    result = translate (context { depth = depth + 1, bound = allocated.newBound, tcoIdent = Nothing }) initialized.nextId body
  in
    { stmts: foldMap StmtLeaf declarations <> initialized.stmts <> result.stmts, expr: result.expr, exprType: result.exprType, nextId: result.nextId }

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
                      rBody = translate (context { bound = evalArgs.bound }) evalArgs.nextId rewritten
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
        rBody = translate (context { bound = evalArgs.bound }) evalArgs.nextId rewritten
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

usedExactlyOnceDirectlyAsSaturatedApp :: Maybe Ident -> Level -> Int -> TcoExpr -> Boolean
usedExactlyOnceDirectlyAsSaturatedApp targetIdent targetLvl expectedArity root@(TcoExpr (TcoAnalysis { usages: rootUsages }) _) =
  case Map.lookup targetRef rootUsages of
    Just (TcoUsage u) | u.total == 1 && u.call == 1 ->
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
  onlyCurried expr = case unwrapTcoExpr expr of
    App fn _ -> onlyCurried fn
    Local _ _ -> true
    _ -> false
  inspectChild acc child@(TcoExpr childAn _) =
    if not acc.valid || acc.count > 1 || not (hasTarget childAn) then acc
    else combine acc (inspect child)
  inspect expr@(TcoExpr an syntax) =
    if not (hasTarget an) then empty
    else case syntax of
      Local i l | same i l -> invalid
      App _ _ ->
        let
          Tuple spineFn spine = collectGoSpine expr
          spineArgs = getGoSpineArgs spine
        in case unwrapTcoExpr spineFn of
          Local i l | same i l ->
            if expectedArity > 0 && Array.length spineArgs == expectedArity && onlyCurried expr then
              foldl inspectChild { valid: true, count: 1 } spineArgs
            else invalid
          _ -> foldl inspectChild (inspect spineFn) spineArgs
      Let i l v inner ->
        let acc1 = inspect v
        in if same i l then acc1 else inspectChild acc1 inner
      -- Never inline a loop across nested closure/effect-thunk/LetRec boundaries.
      Abs ps _ ->
        if Array.any (\(Tuple i l) -> same i l) (NEA.toArray ps) then empty else invalid
      UncurriedAbs ps _ ->
        if Array.any (\(Tuple i l) -> same i l) ps then empty else invalid
      UncurriedEffectAbs ps _ ->
        if Array.any (\(Tuple i l) -> same i l) ps then empty else invalid
      EffectDefer _ -> invalid
      LetRec l binds _ ->
        if Array.any (\(Tuple i _) -> same (Just i) l) (NEA.toArray binds) then empty else invalid
      _ -> foldl inspectChild empty syntax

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
