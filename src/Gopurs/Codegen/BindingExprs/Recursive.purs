module Gopurs.Codegen.BindingExprs.Recursive
  ( RunDirectEffectBody
  , recursive
  ) where

import Prelude
import Data.Array as Array
import Data.Array.NonEmpty (NonEmptyArray, toArray)
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldMap, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Effect.Ref (Ref)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo, sanitizeName)
import Gopurs.Ast.GoConversions (coerceGoExpr, workerResultType)
import Gopurs.Ast.GoFunctions (Parameters, iterationBindings, loopParameters)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, extractUncurriedAbs, getGoSpineArgs)
import Gopurs.Codegen.CodegenState (CodegenState)
import Gopurs.Codegen.ExprAnalysis (FunctionType, extractExprFuncType, functionResultAfter, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (DirectEffectInfo, ExprContext, ExprResult, InlineLoop, LiftedLocal, LocalEnv, ModuleFunctions, StmtTree(..), TranslateExpr, bindParameters, childContext, flattenStmts)
import Gopurs.Codegen.LocalWorkers (LocalHoistPlan)
import Gopurs.Codegen.LocalWorkers as LocalWorkers
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Opt.Effects.EffectRefHoist as EffectRefHoist
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import PureScript.Backend.Optimizer.Codegen.Tco (TcoAnalysis(..), TcoExpr(..), TcoRef(..), TcoUsage(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Level)
import PureScript.Backend.Optimizer.Syntax as Syn

type RunDirectEffectBody = TranslateExpr -> GoType -> ExprContext -> Int -> TcoExpr -> ExprResult

type ParsedRecFn =
  { rawIdent :: String, ident :: String, args :: Array String, body :: TcoExpr, val :: TcoExpr }

type RecursiveWorker =
  { oldName :: String, newName :: String, params :: Parameters, expectedReturn :: Maybe ExprType, resultType :: GoType, body :: TcoExpr }

type DirectEffectGroup =
  { directEffects :: Map String DirectEffectInfo
  , boundOuter :: LocalEnv
  , immediateOnly :: Boolean
  , usesCallWorkers :: Boolean
  , callHoistTarget :: Maybe HoistTarget
  , localExecDecls :: Array GoExpr
  , localExecAssigns :: Array GoExpr
  , nextId :: Int
  }

type PlannedHoist =
  { worker :: RecursiveWorker, hoistPlan :: LocalHoistPlan }

type HoistTarget =
  { worker :: RecursiveWorker, symName :: String, ref :: GoReference, hoistPlan :: LocalHoistPlan }

type PublishedGroup = { functions :: ModuleFunctions, bound :: LocalEnv }

type WorkerEmitAcc =
  { declarations :: Array GoExpr
  , stmts :: Array GoExpr
  , nextId :: Int
  , moduleFunctions :: ModuleFunctions
  , liftedLocals :: Map String LiftedLocal
  , inlineLoops :: Map String InlineLoop
  , newBound :: LocalEnv
  }

type RecursiveAllocation =
  { newBound :: LocalEnv, newNames :: Array { oldName :: String, newName :: String }, nextId :: Int }

allocGlobalName :: Ref CodegenState -> String -> String
allocGlobalName codegenStateRef prefix = unsafePerformEffect do
  state <- Ref.read codegenStateRef
  Ref.modify_ (\cur -> cur { globalId = cur.globalId + 1 }) codegenStateRef
  pure (prefix <> show state.globalId)

recursive :: RunDirectEffectBody -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> Level -> NonEmptyArray (Tuple Ident TcoExpr) -> TcoExpr -> ExprResult
recursive runDirect translate context@{ depth, recVars } nextId (TcoExpr tcoAnalysis _) lvl bindings body =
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
          workers = prepareWorkers context lvl allocated fns
          directNeedsCallWorkers = singleDirectEffectNeedsCallWorkers context workers fns body
          inlineLoopCandidate = isInlineLoopCandidate standaloneGroup lvl workers fns body && not directNeedsCallWorkers
          plannedHoist = if inlineLoopCandidate then Nothing else planHoistTarget context workers fns body
          localPublished = publishWorkers context allocated Nothing workers
          directEffectSingle = tryDirectEffectSingle runDirect translate context combinedRecVars allocated plannedHoist localPublished workers fns body
          directEffectMutual = tryDirectEffectMutual runDirect translate context combinedRecVars allocated localPublished workers fns body
          directEffectGroup = case directEffectSingle, directEffectMutual of
            Just de, _ -> Just de
            _, Just dm -> Just dm
            _, _ -> Nothing
        in
          case directEffectGroup of
            Just deg | deg.immediateOnly ->
              let
                resBodyOuter = translate
                  (context
                    { depth = depth + 1
                    , recVars = combinedRecVars
                    , directEffects = deg.directEffects
                    , bound = deg.boundOuter
                    , tcoIdent = Nothing
                    , mbExpectedExprType = Nothing
                    })
                  deg.nextId
                  body
              in
                { stmts: foldMap StmtLeaf (deg.localExecDecls <> deg.localExecAssigns) <> resBodyOuter.stmts
                , expr: resBodyOuter.expr
                , exprType: resBodyOuter.exprType
                , nextId: resBodyOuter.nextId
                }
            _ ->
              let
                hoistTarget = case directEffectGroup >>= _.callHoistTarget of
                  Just ht -> Just ht
                  Nothing -> map (materializeHoistTarget context) plannedHoist
                published = case hoistTarget of
                  Just _ -> publishWorkers context allocated hoistTarget workers
                  Nothing -> localPublished
                extraDirectEffects = fromMaybe context.directEffects (map _.directEffects directEffectGroup)
                extraDirectDecls = fromMaybe [] (map _.localExecDecls directEffectGroup)
                extraDirectAssigns = fromMaybe [] (map _.localExecAssigns directEffectGroup)
                directUsesCallWorkers = fromMaybe false (map _.usesCallWorkers directEffectGroup)
                startNextId = fromMaybe allocated.nextId (map _.nextId directEffectGroup)
                translatedWorkers = foldl
                  (emitRecursiveWorker translate context combinedRecVars isLoop standaloneGroup inlineLoopCandidate directUsesCallWorkers hoistTarget published extraDirectEffects fns body)
                  { declarations: extraDirectDecls, stmts: extraDirectAssigns, nextId: startNextId, moduleFunctions: published.functions, liftedLocals: context.liftedLocals, inlineLoops: context.inlineLoops, newBound: published.bound }
                  workers
                resBodyOuter = translate (context { depth = (depth + 1), recVars = combinedRecVars, moduleFunctions = translatedWorkers.moduleFunctions, directEffects = extraDirectEffects, liftedLocals = translatedWorkers.liftedLocals, inlineLoops = translatedWorkers.inlineLoops, bound = translatedWorkers.newBound, tcoIdent = Nothing, mbExpectedExprType = Nothing }) translatedWorkers.nextId body
              in
                -- Every function in the recursive group must be in scope
                -- before emitting bodies that can refer to its peers.
                { stmts: foldMap StmtLeaf (translatedWorkers.declarations <> translatedWorkers.stmts) <> resBodyOuter.stmts, expr: resBodyOuter.expr, exprType: resBodyOuter.exprType, nextId: resBodyOuter.nextId }

      Nothing ->
        initializeRecursiveValues translate (context { recVars = combinedRecVars }) isLoop allocated (toArray bindings) body

-- Resolve parameters once, then publish every provisional signature
-- before translating any body. The annotated return is provisional:
-- bodies refine the function table in source order.
prepareWorkers :: ExprContext -> Level -> RecursiveAllocation -> Array ParsedRecFn -> Array RecursiveWorker
prepareWorkers context@{ metadata, modNameStr } lvl allocated =
  map \fn ->
    let
      oldName = localId (Just (Ident fn.ident)) lvl
      boundInfo = fromMaybe { name: oldName, goType: TypeValue } (Map.lookup oldName allocated.newBound)
      newName = boundInfo.name
      params = LocalWorkers.parameters context fn.args fn.val
      -- The annotation flattens function-valued results into its
      -- argument list. Only consume the worker's actual binders:
      -- a recursive lookup may return a function still to apply.
      expectedReturn = map (functionResultAfter (Array.length fn.args)) (extractExprFuncType (getExprType fn.val))
      toGoType = goTypeOf metadata modNameStr
      resultType = case expectedReturn of
        Just ty -> workerResultType toGoType ty
        Nothing -> TypeValue
    in
      { oldName, newName, params, expectedReturn, resultType, body: fn.body }

buildDirectEffectBody
  :: RunDirectEffectBody -> TranslateExpr -> ExprContext -> Array String -> Maybe LocalHoistPlan
  -> ModuleFunctions -> Map String LiftedLocal -> Map String DirectEffectInfo -> LocalEnv -> RecursiveWorker -> FunctionType -> GoType -> Int
  -> { execParams :: Parameters, execGoBody :: GoExpr, nextId :: Int }
buildDirectEffectBody runDirect translate context@{ codegenStateRef, depth, modNameStr } combinedRecVars hoistPlan extraModuleFns extraLiftedLocals directEffectsInner boundInner worker sig directRet nextId =
  let
    execLoopLabel = "exec_" <> worker.newName
    execLoopCtx =
      [ { ident: worker.newName
        , loopLabel: execLoopLabel
        , loopParams: map fst (loopParameters worker.params)
        , goTypes: map snd worker.params
        , extraMutates: []
        }
      ]
    execParamExprTypes = foldl
      (\acc (Tuple (Tuple pKey _) exprTy) -> case exprTy of
        Any -> acc
        ty -> Map.insert pKey ty acc)
      (case hoistPlan of
        Just _ -> Map.empty
        Nothing -> context.localExprTypes)
      (Array.zip worker.params sig.fArgs)
    baseExecCtx = context
      { depth = depth + 1
      , recVars = combinedRecVars
      , moduleFunctions = Map.union extraModuleFns context.moduleFunctions
      , directEffects = directEffectsInner
      , liftedLocals = Map.union extraLiftedLocals context.liftedLocals
      , bound = bindParameters worker.params boundInner
      , localExprTypes = execParamExprTypes
      , tcoIdent = Just worker.newName
      , loopCtx = execLoopCtx
      , options = { isTail: true, inEffectBlock: true }
      , mbExpectedExprType = Nothing
      , mbExpectedGoType = Just directRet
      }
    execCtx = case hoistPlan of
      Just hp -> baseExecCtx
        { depth = 0
        , moduleFunctions = Map.union extraModuleFns hp.hoistGlobalFns
        , liftedLocals = Map.union extraLiftedLocals hp.remappedLifted
        , inlineLoops = Map.empty
        }
      Nothing -> baseExecCtx
    resExec = runDirect translate directRet execCtx nextId worker.body
    retExpr = coerceGoExpr codegenStateRef modNameStr resExec.expr resExec.exprType directRet
    rawExecStmts = flattenStmts resExec.stmts <> [ GoReturn retExpr ]
    hasExecLoop = SlabLoops.hasContinue execLoopLabel rawExecStmts
    execLoopParams = loopParameters worker.params
    execParams = if hasExecLoop then execLoopParams else worker.params
    capParams = fromMaybe [] (map _.capParams hoistPlan)
    capInvariants = Set.fromFoldable (map fst capParams)
    execGoBody =
      if hasExecLoop then
        let
          execLoopNames = map fst execLoopParams
          invHoisted = EffectRefHoist.hoistInvariantParams worker.params execLoopParams execLoopNames rawExecStmts
        in
          case EffectRefHoist.hoistWithInvariants capInvariants worker.params execLoopNames invHoisted.preLoop invHoisted.loopStmts of
            Just hoisted ->
              let afterMul = EffectRefHoist.guardLoopIntMuls capInvariants worker.params execLoopNames hoisted.preLoop hoisted.loopStmts
              in GoBlock (afterMul.preLoop <> [ GoFor execLoopLabel afterMul.loopStmts ])
            Nothing ->
              GoBlock [ GoFor execLoopLabel (iterationBindings worker.params <> rawExecStmts) ]
      else GoBlock rawExecStmts
  in
    { execParams, execGoBody, nextId: resExec.nextId }

singleDirectEffectNeedsCallWorkers :: ExprContext -> Array RecursiveWorker -> Array ParsedRecFn -> TcoExpr -> Boolean
singleDirectEffectNeedsCallWorkers { metadata, modNameStr } workers fns body =
  case workers, fns of
    [ worker ], [ fn ] | Array.length worker.params >= 1 ->
      let
        arity = Array.length worker.params
        keepW = LocalWorkers.needsWrapper worker.oldName arity body
          || LocalWorkers.needsWrapper worker.oldName arity fn.val
        concreteParams = Array.all (DirectEffects.isConcreteDirectType <<< snd) worker.params
      in
        not keepW && concreteParams && case extractExprFuncType (getExprType fn.val) of
          Just sig | Array.length worker.params == Array.length sig.fArgs ->
            isJust (DirectEffects.directEffectReturnType metadata modNameStr sig.fRet)
              && not (DirectEffects.usedOnlyInImmediateEffectPositions true worker.oldName arity worker.body)
          _ -> false
    _, _ -> false

tryDirectEffectSingle
  :: RunDirectEffectBody -> TranslateExpr -> ExprContext -> Array String -> RecursiveAllocation
  -> Maybe PlannedHoist -> PublishedGroup -> Array RecursiveWorker -> Array ParsedRecFn -> TcoExpr -> Maybe DirectEffectGroup
tryDirectEffectSingle runDirect translate context@{ metadata, codegenStateRef, modNameStr } combinedRecVars allocated plannedHoist localPublished workers fns body =
  case workers, fns of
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
                  workersImmediateOnly =
                    DirectEffects.usedOnlyInImmediateEffectPositions true worker.oldName arity worker.body
                  immediateOnly =
                    DirectEffects.usedOnlyInImmediateEffectPositions context.options.inEffectBlock worker.oldName arity body
                      && workersImmediateOnly
                  allowed = Set.insert worker.oldName (Set.fromFoldable (map fst worker.params))
                  -- When worker.body contains non-immediate recursive calls, Exec_
                  -- must dispatch them to Call_. Only hoist Exec_ when Call_ can be
                  -- hoisted with the exact same capture plan; otherwise keep both
                  -- local so Exec_local_ can call Call_local_.
                  hoistPlan =
                    if workersImmediateOnly then
                      LocalWorkers.planLocalHoist context allowed [ worker.body ]
                    else case plannedHoist of
                      Just ph | ph.worker.newName == worker.newName -> Just ph.hoistPlan
                      _ -> Nothing
                  { capParams, execRef, directInfo, execDirectEffects, boundInner } = case hoistPlan of
                    Just hp ->
                      let
                        symName = allocGlobalName codegenStateRef ("Exec_" <> modNameStr <> "___gopurs_localrec_")
                        ref = SymbolReference (generated modNameStr symName)
                        outerInfo =
                          { reference: ref, fArgs: map snd worker.params, fRet: directRet, arity
                          , inlineBody: Nothing, captures: hp.outerCaptures, captureKeys: hp.outerCaptureKeys
                          }
                        innerInfo = outerInfo { captures = hp.innerCaptures, captureKeys = hp.innerCaptureKeys }
                      in
                        { capParams: hp.capParams
                        , execRef: ref
                        , directInfo: outerInfo
                        , execDirectEffects: Map.insert worker.newName innerInfo hp.remappedDirect
                        , boundInner: Map.insert worker.oldName { name: worker.newName, goType: TypeValue } hp.baseBound
                        }
                    Nothing ->
                      let
                        ref = LocalReference ("Exec_local_" <> modNameStr <> "_" <> worker.newName)
                        info =
                          { reference: ref, fArgs: map snd worker.params, fRet: directRet, arity
                          , inlineBody: Nothing, captures: [], captureKeys: []
                          }
                      in
                        { capParams: []
                        , execRef: ref
                        , directInfo: info
                        , execDirectEffects: Map.insert worker.newName info context.directEffects
                        , boundInner: Map.insert worker.oldName { name: worker.newName, goType: TypeValue } allocated.newBound
                        }
                  callHoistTarget =
                    if workersImmediateOnly then Nothing
                    else case plannedHoist of
                      Just ph | ph.worker.newName == worker.newName -> Just (materializeHoistTarget context ph)
                      _ -> Nothing
                  { extraModuleFns, extraLiftedLocals } =
                    if workersImmediateOnly then
                      { extraModuleFns: Map.empty, extraLiftedLocals: Map.empty }
                    else case callHoistTarget of
                      Just ht ->
                        let hp = ht.hoistPlan
                        in if Array.null hp.capParams then
                          let callSig = (LocalWorkers.signature context worker.newName worker.params worker.resultType) { reference = ht.ref }
                          in { extraModuleFns: Map.singleton worker.newName callSig, extraLiftedLocals: Map.empty }
                        else
                          let callLifted =
                                { ref: ht.ref, fArgs: map snd worker.params, fRet: worker.resultType, arity
                                , captures: hp.innerCaptures, captureKeys: hp.innerCaptureKeys
                                }
                          in { extraModuleFns: Map.empty, extraLiftedLocals: Map.singleton worker.newName callLifted }
                      Nothing ->
                        { extraModuleFns: localPublished.functions, extraLiftedLocals: Map.empty }
                  built = buildDirectEffectBody runDirect translate context combinedRecVars hoistPlan extraModuleFns extraLiftedLocals execDirectEffects boundInner worker sig directRet allocated.nextId
                  { localExecDecls, localExecAssigns } = case execRef of
                    SymbolReference sym ->
                      let decl = GoFunctionDecl { name: sym, params: capParams <> built.execParams, result: directRet, body: built.execGoBody }
                      in unsafePerformEffect do
                        Ref.modify_ (\cur -> cur { declarations = cur.declarations <> [ decl ] }) codegenStateRef
                        pure { localExecDecls: [], localExecAssigns: [] }
                    LocalReference execName ->
                      let funcTypeStr = "func(" <> String.joinWith ", " (map (goTypeToStr <<< snd) worker.params) <> ") " <> goTypeToStr directRet
                          funcLit = GoFuncBlock built.execParams [ built.execGoBody ] directRet
                      in
                        { localExecDecls: [ rawGo ("var " <> execName <> " " <> funcTypeStr), rawGo ("_ = " <> execName) ]
                        , localExecAssigns: [ GoMutate execName funcLit ]
                        }
                in Just
                  { directEffects: Map.insert worker.newName directInfo context.directEffects
                  , boundOuter: Map.insert worker.oldName { name: worker.newName, goType: TypeValue } allocated.newBound
                  , immediateOnly
                  , usesCallWorkers: not workersImmediateOnly
                  , callHoistTarget
                  , localExecDecls
                  , localExecAssigns
                  , nextId: built.nextId
                  }
          _ -> Nothing
    _, _ -> Nothing

tryDirectEffectMutual
  :: RunDirectEffectBody -> TranslateExpr -> ExprContext -> Array String -> RecursiveAllocation
  -> PublishedGroup -> Array RecursiveWorker -> Array ParsedRecFn -> TcoExpr -> Maybe DirectEffectGroup
tryDirectEffectMutual runDirect translate context@{ metadata, codegenStateRef, modNameStr } combinedRecVars allocated localPublished workers fns body =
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
      workersImmediateOnly = Array.all
        (\s -> Array.all (\peer -> DirectEffects.usedOnlyInImmediateEffectPositions true s.worker.oldName (Array.length s.worker.params) peer.body) workers)
        rawSpecs
      immediateOnly = workersImmediateOnly && Array.all
        (\s -> DirectEffects.usedOnlyInImmediateEffectPositions context.options.inEffectBlock s.worker.oldName (Array.length s.worker.params) body)
        rawSpecs
      -- Collect free vars across the entire mutual group (excluding all peers and each peer's own params).
      peerOldNames = Set.fromFoldable (map (\s -> s.worker.oldName) rawSpecs)
      allAllowed = foldl (\acc s -> Set.union acc (Set.fromFoldable (map fst s.worker.params))) peerOldNames rawSpecs
      -- Check free vars per body with its own param scope + all peer names, then union.
      mutualFreeBodies = map (\s -> s.worker.body) rawSpecs
      -- Mutual Call_ workers stay local closures, so only hoist mutual Exec_
      -- workers when peer bodies exclusively make immediate peer calls.
      hoistPlan =
        if workersImmediateOnly && Array.all (\s ->
          let perBodyAllowed = Set.union peerOldNames (Set.fromFoldable (map fst s.worker.params))
          in LocalWorkers.freeLocalsIn perBodyAllowed s.worker.body == LocalWorkers.freeLocalsIn allAllowed s.worker.body) rawSpecs then
          LocalWorkers.planLocalHoist context allAllowed mutualFreeBodies
        else Nothing
      specs = map
        (\s -> case hoistPlan of
          Just hp ->
            let
              symName = allocGlobalName codegenStateRef ("Exec_" <> modNameStr <> "___gopurs_localmut_")
              sym = generated modNameStr symName
              outerInfo =
                { reference: SymbolReference sym, fArgs: map snd s.worker.params, fRet: s.directRet, arity: s.arity
                , inlineBody: Nothing, captures: hp.outerCaptures, captureKeys: hp.outerCaptureKeys
                }
              innerInfo = outerInfo { captures = hp.innerCaptures, captureKeys = hp.innerCaptureKeys }
            in { worker: s.worker, sig: s.sig, directRet: s.directRet, execRef: SymbolReference sym, outerInfo, innerInfo }
          Nothing ->
            let
              execName = "Exec_local_" <> modNameStr <> "_" <> s.worker.newName
              info =
                { reference: LocalReference execName, fArgs: map snd s.worker.params, fRet: s.directRet, arity: s.arity
                , inlineBody: Nothing, captures: [], captureKeys: []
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
      extraModuleFns = if workersImmediateOnly then Map.empty else localPublished.functions
      varDecls = Array.concatMap
        (\s -> case s.execRef of
          SymbolReference _ -> []
          LocalReference execName ->
            let funcTypeStr = "func(" <> String.joinWith ", " (map (goTypeToStr <<< snd) s.worker.params) <> ") " <> goTypeToStr s.directRet
            in [ rawGo ("var " <> execName <> " " <> funcTypeStr), rawGo ("_ = " <> execName) ])
        specs
      capParams = fromMaybe [] (map _.capParams hoistPlan)
      built = foldl
        (\acc s ->
          let builtBody = buildDirectEffectBody runDirect translate context combinedRecVars hoistPlan extraModuleFns Map.empty groupDirectEffectsInner groupBoundInner s.worker s.sig s.directRet acc.nextId
          in case s.execRef of
            SymbolReference sym ->
              let
                decl = GoFunctionDecl { name: sym, params: capParams <> builtBody.execParams, result: s.directRet, body: builtBody.execGoBody }
                _ = unsafePerformEffect (Ref.modify_ (\cur -> cur { declarations = cur.declarations <> [ decl ] }) codegenStateRef)
              in { assigns: acc.assigns, nextId: builtBody.nextId }
            LocalReference execName ->
              let funcLit = GoFuncBlock builtBody.execParams [ builtBody.execGoBody ] s.directRet
              in { assigns: Array.snoc acc.assigns (GoMutate execName funcLit), nextId: builtBody.nextId })
        { assigns: [], nextId: allocated.nextId }
        specs
    pure
      { directEffects: groupDirectEffectsOuter
      , boundOuter: groupBoundOuter
      , immediateOnly
      , usesCallWorkers: not workersImmediateOnly
      , callHoistTarget: Nothing
      , localExecDecls: varDecls
      , localExecAssigns: built.assigns
      , nextId: built.nextId
      }

isInlineLoopCandidate :: Boolean -> Level -> Array RecursiveWorker -> Array ParsedRecFn -> TcoExpr -> Boolean
isInlineLoopCandidate standaloneGroup lvl workers fns body = case workers, fns of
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

planHoistTarget :: ExprContext -> Array RecursiveWorker -> Array ParsedRecFn -> TcoExpr -> Maybe PlannedHoist
planHoistTarget context workers fns body = case workers of
  [ worker ] ->
    let
      keepW = LocalWorkers.needsWrapper worker.oldName (Array.length worker.params) body
        || Array.any (\peer -> LocalWorkers.needsWrapper worker.oldName (Array.length worker.params) peer.val) fns
      allowed = Set.insert worker.oldName (Set.fromFoldable (map fst worker.params))
      concreteSig = Array.all (LocalWorkers.isConcreteGoType <<< snd) worker.params
        && LocalWorkers.isConcreteGoType worker.resultType
    in
      if not keepW && concreteSig then
        map (\hp -> { worker, hoistPlan: hp }) (LocalWorkers.planLocalHoist context allowed [ worker.body ])
      else Nothing
  _ -> Nothing

materializeHoistTarget :: ExprContext -> PlannedHoist -> HoistTarget
materializeHoistTarget { codegenStateRef, modNameStr } { worker, hoistPlan } =
  let hoistSymName = allocGlobalName codegenStateRef ("Call_" <> modNameStr <> "___gopurs_localrec_")
  in { worker, symName: hoistSymName, ref: SymbolReference (generated modNameStr hoistSymName), hoistPlan }

publishWorkers :: ExprContext -> RecursiveAllocation -> Maybe HoistTarget -> Array RecursiveWorker -> PublishedGroup
publishWorkers context@{ moduleFunctions } allocated hoistTarget =
  foldl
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

emitRecursiveWorker
  :: TranslateExpr -> ExprContext -> Array String -> Boolean -> Boolean -> Boolean -> Boolean -> Maybe HoistTarget
  -> PublishedGroup -> Map String DirectEffectInfo -> Array ParsedRecFn -> TcoExpr
  -> WorkerEmitAcc -> RecursiveWorker -> WorkerEmitAcc
emitRecursiveWorker translate context@{ codegenStateRef, depth, modNameStr } combinedRecVars isLoop standaloneGroup inlineLoopCandidate directUsesCallWorkers hoistTarget published extraDirectEffects fns body acc worker =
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
    baseWorkerCtx = context
      { depth = depth + 1
      , recVars = combinedRecVars
      , moduleFunctions = acc.moduleFunctions
      , directEffects = extraDirectEffects
      , bound = workerBound
      , tcoIdent = if isLoop then Just newName else Nothing
      , loopCtx = currentLoopCtx
      , options = { isTail: isLoop, inEffectBlock: false }
      , mbExpectedExprType = worker.expectedReturn
      , mbExpectedGoType = Just worker.resultType
      }
    workerCtx = case hoistTarget of
      Just ht | ht.worker.newName == newName ->
        let
          hp = ht.hoistPlan
          innerLifted =
            if Array.null hp.capParams then hp.remappedLifted
            else
              Map.insert newName
                { ref: ht.ref, fArgs: map snd params, fRet: worker.resultType, arity: Array.length params
                , captures: hp.innerCaptures, captureKeys: hp.innerCaptureKeys
                }
                hp.remappedLifted
          innerGlobalFns = Map.filter (\info -> case info.reference of
            LocalReference _ -> false
            _ -> true) acc.moduleFunctions
        in
          baseWorkerCtx
            { depth = 0
            , moduleFunctions = innerGlobalFns
            , directEffects = hp.remappedDirect
            , liftedLocals = innerLifted
            , inlineLoops = Map.empty
            }
      _ -> baseWorkerCtx
    resBodyMut0 = translate workerCtx acc.nextId worker.body
    -- Hoisted and non-loop recursive workers call themselves via the published
    -- native signature (`worker.resultType`), so match that exact return ABI.
    resBodyMut =
      if (isLoop && not isHoistedWorker && not directUsesCallWorkers) || resBodyMut0.exprType == worker.resultType then resBodyMut0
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
                { ref: emittedRef, fArgs: map snd params, fRet: trueFRet, arity: Array.length params
                , captures: hp.outerCaptures, captureKeys: hp.outerCaptureKeys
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

-- Drop unreachable pure peer abstractions in a multi-function LetRec group
-- when body references at least one binding in the group (e.g. after PBO
-- specializes one recursive entry and leaves the unspecialized peer dead).
pruneUnreachablePeers :: forall r. Level -> Array { rawIdent :: String, val :: TcoExpr | r } -> TcoExpr -> Array { rawIdent :: String, val :: TcoExpr | r }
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
    _ -> Syn.anySyntaxChild (mentionsLocal target) syntax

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
        goType = goTypeOf metadata modNameStr (getExprType value)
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
