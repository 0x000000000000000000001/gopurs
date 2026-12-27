module Gopurs.Opt.Linear.STArrayLoops.SliceParams.Rewrite
  ( applySpecializations
  , cachedValueKey
  , pruneDeadLocals
  , wrapPhaseCallsInBody
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Ast.Walk (foldGoExprChildren, mapGoExprChildren)
import Gopurs.Opt.Linear.STArrayLoops.SliceParams.Analysis
  ( FnAnalysis
  , FnDeclRec
  , MatchedSTOp(..)
  , SliceElemKind(..)
  , SpecKey
  , collectNonCallFnRefs
  , elemKindSliceFn
  , elemKindTag
  , elemKindToGoType
  , emitFactoryExpr
  , isLocalLiftedName
  , matchFactoryCall
  , matchSTArrayIfElse
  , matchVarValueCopy
  )

type RewriteFnCtx =
  { ownerTag :: String
  , moduleFns :: Map String FnDeclRec
  , inPlaceSpecs :: Map String (Map Int SliceElemKind)
  , specLocals :: Map String SliceElemKind
  , readOnlyLocals :: Set String
  , rootMap :: Map String String
  , rootKinds :: Map String SliceElemKind
  }

type PhaseArgSpec =
  { idx :: Int
  , arrVar :: String
  , kind :: SliceElemKind
  }

cachedValueKey :: String -> String
cachedValueKey name = "__cached__:" <> name

specTag :: Array (Tuple Int SliceElemKind) -> String
specTag pairs = String.joinWith "_" (map (\(Tuple i k) -> "p" <> show i <> elemKindTag k) pairs)

-- Prune unreachable `___gopurs_local*` functions left dead after specialization.
pruneDeadLocals :: String -> Array GoDecl -> Array GoDecl
pruneDeadLocals modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    collectRefs = go Set.empty
      where
      go acc = case _ of
        GoRef (SymbolReference sym) | sym.owner == ownerTag -> Set.insert sym.name acc
        other -> foldGoExprChildren go acc other
    fnRefs = Map.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag -> Just (Tuple fn.name.name (collectRefs fn.body))
        _ -> Nothing)
      decls
    rootSeeds = foldl
      (\acc d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag && not (isLocalLiftedName fn.name.name) ->
          Set.union (Set.insert fn.name.name acc) (collectRefs fn.body)
        GoCachedValue b -> Set.union acc (collectRefs b.expression)
        GoInitDecl _ e -> Set.union acc (collectRefs e)
        _ -> acc)
      Set.empty
      decls
    bfs visited frontier
      | Set.isEmpty frontier = visited
      | otherwise =
          let
            nexts = foldl
              (\acc n ->
                let rs = fromMaybe Set.empty (Map.lookup n fnRefs)
                in Set.union acc (Set.difference rs visited))
              Set.empty
              (Set.toUnfoldable frontier :: Array String)
          in bfs (Set.union visited nexts) nexts
    live = bfs rootSeeds rootSeeds
  in
    Array.filter
      (\d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag && isLocalLiftedName fn.name.name ->
          Set.member fn.name.name live
        _ -> true)
      decls

applySpecializations
  :: String
  -> Array GoDecl
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map String (Map String SliceElemKind)
  -> Map String (Set String)
  -> Map SpecKey (Map Int SliceElemKind)
  -> Array GoDecl
applySpecializations modNameStr decls moduleFns analyses localSpecs readOnlyLocals initialClones =
  let
    ownerTag = "generated/" <> modNameStr
    nonCallRefs = collectNonCallFnRefs modNameStr decls

    -- Determine which local-lifted functions can be specialized IN-PLACE:
    -- Every call site to `fnName` across the ENTIRE module must agree on the same non-empty spec,
    -- and `fnName` must never be referenced as a non-call value, and no Case B seed targets `fnName`.
    inPlaceSpecs :: Map String (Map Int SliceElemKind)
    inPlaceSpecs = computeInPlaceSpecs ownerTag decls moduleFns analyses localSpecs initialClones nonCallRefs

    -- Rewrite all existing declarations (applying `localSpecs` and `inPlaceSpecs`),
    -- collecting any needed clones `(calleeName, specList)` in a worklist.
    initWork = foldl
      (\st d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag ->
          let
            myLocals = fromMaybe Map.empty (Map.lookup fn.name.name localSpecs)
            myRo = fromMaybe Set.empty (Map.lookup fn.name.name readOnlyLocals)
            myParams = fromMaybe Map.empty (Map.lookup fn.name.name inPlaceSpecs)
          in
            if Map.isEmpty myLocals && Map.isEmpty myParams then
              st { decls = Array.snoc st.decls d }
            else
              let rew = rewriteFunction ownerTag moduleFns analyses inPlaceSpecs fn.name.name myParams myLocals myRo fn
              in
                { decls: Array.snoc st.decls (GoFunctionDecl rew.fn)
                , needed: Map.union st.needed rew.neededClones
                }
        GoCachedValue b | b.identifier.owner == ownerTag ->
          let
            key = cachedValueKey b.identifier.name
            myLocals = fromMaybe Map.empty (Map.lookup key localSpecs)
            myRo = fromMaybe Set.empty (Map.lookup key readOnlyLocals)
          in
            if Map.isEmpty myLocals then
              st { decls = Array.snoc st.decls d }
            else
              let
                pseudoFn = { name: b.identifier, params: [], result: b.goType, body: b.expression }
                rew = rewriteFunction ownerTag moduleFns analyses inPlaceSpecs key Map.empty myLocals myRo pseudoFn
              in
                { decls: Array.snoc st.decls (GoCachedValue (b { expression = rew.fn.body }))
                , needed: Map.union st.needed rew.neededClones
                }
        other -> st { decls = Array.snoc st.decls other })
      { decls: [], needed: initialClones }
      decls

    -- Expand clone worklist until fixpoint (handles self- and mutual-recursion cleanly).
    expandClones emitted pending
      | Map.isEmpty pending = emitted
      | otherwise =
          let
            entries = Map.toUnfoldable pending :: Array (Tuple SpecKey (Map Int SliceElemKind))
            step = foldl
              (\acc (Tuple key@(Tuple origName specList) specMap) ->
                if Map.member key acc.emitted then acc
                else case Map.lookup origName moduleFns of
                  Nothing -> acc
                  Just origFn ->
                    let
                      cloneName = origName <> "__gopurs_sl_" <> specTag specList
                      cloneFn0 = origFn { name = generated modNameStr cloneName }
                      myLocals = fromMaybe Map.empty (Map.lookup origName localSpecs)
                      myRo = fromMaybe Set.empty (Map.lookup origName readOnlyLocals)
                      rew = rewriteFunction ownerTag moduleFns analyses inPlaceSpecs origName specMap myLocals myRo cloneFn0
                    in
                      { emitted: Map.insert key (GoFunctionDecl rew.fn) acc.emitted
                      , nextPending: Map.union acc.nextPending rew.neededClones
                      })
              { emitted, nextPending: Map.empty }
              entries
            unseen = Map.filterKeys (\k -> not (Map.member k step.emitted)) step.nextPending
          in expandClones step.emitted unseen

    allClones = expandClones Map.empty initWork.needed
    cloneDecls = Array.fromFoldable (Map.values allClones)
  in
    initWork.decls <> cloneDecls

computeInPlaceSpecs
  :: String
  -> Array GoDecl
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map String (Map String SliceElemKind)
  -> Map SpecKey (Map Int SliceElemKind)
  -> Set String
  -> Map String (Map Int SliceElemKind)
computeInPlaceSpecs ownerTag decls moduleFns analyses localSpecs initialClones nonCallRefs =
  let
    seedTargetFns = Set.fromFoldable (map fst (Set.toUnfoldable (Map.keys initialClones) :: Array SpecKey))

    -- Iterative forward propagation of param specializations for local-lifted functions.
    -- Any call site passing an unspecialized arg or conflicting kind poisons that (fnName, paramIdx)
    -- from in-place specialization (it will simply use a clone instead).
    collectCallsWithSpec :: Map String (Map Int SliceElemKind) -> Map String (Array (Map Int SliceElemKind))
    collectCallsWithSpec curInPlace = foldl goDecl Map.empty decls
      where
      goDecl acc = case _ of
        GoFunctionDecl fn | fn.name.owner == ownerTag ->
          let
            a = Map.lookup fn.name.name analyses
            rootMap = fromMaybe Map.empty (map _.rootMap a)
            myLocals = fromMaybe Map.empty (Map.lookup fn.name.name localSpecs)
            myParams = fromMaybe Map.empty (Map.lookup fn.name.name curInPlace)
            paramKinds = case a of
              Just an -> Map.fromFoldable $ Array.mapMaybe
                (\(Tuple idx k) -> map (\pName -> Tuple pName k) (Map.lookup idx an.paramIdxToName))
                (Map.toUnfoldable myParams :: Array (Tuple Int SliceElemKind))
              Nothing -> Map.empty
            rootKinds = Map.union myLocals paramKinds
            varKind v = Map.lookup v rootMap >>= \r -> Map.lookup r rootKinds
          in goExpr varKind acc fn.body
        GoCachedValue b | b.identifier.owner == ownerTag ->
          let
            key = cachedValueKey b.identifier.name
            a = Map.lookup key analyses
            rootMap = fromMaybe Map.empty (map _.rootMap a)
            myLocals = fromMaybe Map.empty (Map.lookup key localSpecs)
            varKind v = Map.lookup v rootMap >>= \r -> Map.lookup r myLocals
          in goExpr varKind acc b.expression
        GoCachedValue b -> goExpr (const Nothing) acc b.expression
        GoInitDecl _ e -> goExpr (const Nothing) acc e
        _ -> acc

      goExpr varKind acc = case _ of
        GoCall (GoRef (SymbolReference sym)) args | sym.owner == ownerTag && Map.member sym.name moduleFns ->
          let
            callSpec = Map.fromFoldable $ Array.mapMaybe
              (\(Tuple i arg) -> case arg of
                GoVar v -> map (\k -> Tuple i k) (varKind v)
                _ -> Nothing)
              (Array.mapWithIndex Tuple args)
            acc1 = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) callSpec)) sym.name acc
          in foldl (goExpr varKind) acc1 args
        other -> foldGoExprChildren (goExpr varKind) acc other

    -- Start optimistic for local-lifted functions, converge cleanly.
    step cur =
      let
        callsMap = collectCallsWithSpec cur
        next = Map.fromFoldable $ Array.mapMaybe
          (\(Tuple fnName specs) ->
            if not (isLocalLiftedName fnName)
              || Set.member fnName nonCallRefs
              || Set.member fnName seedTargetFns
              || Array.null specs
            then Nothing
            else
              -- Keep param indices where every call passes the SAME SliceElemKind.
              case Array.index specs 0 of
                Nothing -> Nothing
                Just firstSpec ->
                  let
                    agreed = Map.fromFoldable $ Array.mapMaybe
                      (\(Tuple idx k) ->
                        if Array.all (\s -> Map.lookup idx s == Just k) specs then Just (Tuple idx k)
                        else Nothing)
                      (Map.toUnfoldable firstSpec :: Array (Tuple Int SliceElemKind))
                  in if Map.isEmpty agreed then Nothing else Just (Tuple fnName agreed))
          (Map.toUnfoldable callsMap :: Array (Tuple String (Array (Map Int SliceElemKind))))
      in if next == cur then cur else step next
  in
    step Map.empty

varRootKind :: RewriteFnCtx -> String -> Maybe (Tuple String SliceElemKind)
varRootKind ctx v = do
  r <- Map.lookup v ctx.rootMap
  k <- Map.lookup r ctx.rootKinds
  pure (Tuple r k)

callSpecOfArgs :: RewriteFnCtx -> Array GoExpr -> Array (Tuple Int SliceElemKind)
callSpecOfArgs ctx args = Array.mapMaybe
  (\(Tuple i arg) -> case arg of
    GoVar v -> map (\k -> Tuple i k) (map snd (varRootKind ctx v))
    _ -> Nothing)
  (Array.mapWithIndex Tuple args)

rewriteFunction
  :: String
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map String (Map Int SliceElemKind)
  -> String
  -> Map Int SliceElemKind
  -> Map String SliceElemKind
  -> Set String
  -> FnDeclRec
  -> { fn :: FnDeclRec, neededClones :: Map SpecKey (Map Int SliceElemKind) }
rewriteFunction ownerTag moduleFns analyses inPlaceSpecs origName specParams specLocals readOnlyLocals fn =
  let
    rootMap = fromMaybe Map.empty (map _.rootMap (Map.lookup origName analyses))
    paramKinds = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple i (Tuple p _)) -> map (\k -> Tuple p k) (Map.lookup i specParams))
      (Array.mapWithIndex Tuple fn.params)
    ctx :: RewriteFnCtx
    ctx =
      { ownerTag
      , moduleFns
      , inPlaceSpecs
      , specLocals
      , readOnlyLocals
      , rootMap
      , rootKinds: Map.union specLocals paramKinds
      }
    newParams = Array.mapWithIndex
      (\i (Tuple p ty) -> case Map.lookup i specParams of
        Just k -> Tuple p (elemKindToGoType k)
        Nothing -> Tuple p ty)
      fn.params
  in
    { fn: fn { params = newParams, body = rewriteSpecExpr ctx fn.body }
    , neededClones: collectNeededClones ctx Map.empty fn.body
    }

rewriteSTArrayIfElseOp :: (GoExpr -> GoExpr) -> RewriteFnCtx -> MatchedSTOp -> Maybe GoExpr
rewriteSTArrayIfElseOp rw ctx = case _ of
  OpIntPoke { arrVar, idxVar, valVar, okVar }
    | Just (Tuple r k) <- varRootKind ctx arrVar ->
        let rhsPoke = if k == ElemInt32 then GoCall (GoVar "int32") [ GoVar valVar ] else GoVar valVar
        in Just $ GoIfElse
          (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
          [ GoMutate (r <> "[" <> idxVar <> "]") rhsPoke
          , GoMutate okVar (rawGo "true")
          ]
          []
  OpSimplePoke { arrVar, idxVar, valExpr, okVar }
    | Just (Tuple r _) <- varRootKind ctx arrVar ->
        Just $ GoIfElse
          (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
          [ GoMutate (r <> "[" <> idxVar <> "]") (rw valExpr)
          , GoMutate okVar (rawGo "true")
          ]
          []
  OpIntPeekMaybe { arrVar, idxVar, resVar, sl32Var, fast32Text, sl64Var, fast64Text }
    | Just (Tuple r k) <- varRootKind ctx arrVar ->
        let bodyTxt = if k == ElemInt32 then replaceSl sl32Var r fast32Text else replaceSl sl64Var r fast64Text
        in Just $ GoIfElse
          (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
          [ GoMutate resVar (rawGo bodyTxt) ]
          []
  OpSimplePeekMaybe { arrVar, idxVar, resVar, slVar, fastText }
    | Just (Tuple r _) <- varRootKind ctx arrVar ->
        Just $ GoIfElse
          (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
          [ GoMutate resVar (rawGo (replaceSl slVar r fastText)) ]
          []
  OpIntPeekDefault { arrVar, idxVar, valVar, defaultStmts }
    | Just (Tuple r k) <- varRootKind ctx arrVar ->
        let fastRhs = if k == ElemInt32 then rawGo ("int64(" <> r <> "[" <> idxVar <> "])") else rawGo (r <> "[" <> idxVar <> "]")
        in Just $ GoIfElse
          (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
          [ GoMutate valVar fastRhs ]
          (map rw defaultStmts)
  OpSimplePeekDefault { arrVar, idxVar, valVar, defaultStmts }
    | Just (Tuple r _) <- varRootKind ctx arrVar ->
        Just $ GoIfElse
          (rawGo ("uint64(" <> idxVar <> ") < uint64(len(" <> r <> "))"))
          [ GoMutate valVar (rawGo (r <> "[" <> idxVar <> "]")) ]
          (map rw defaultStmts)
  _ -> Nothing
  where
  replaceSl slVar arrVar txt =
    String.replaceAll (Pattern (slVar <> "[")) (Replacement (arrVar <> "[")) txt

rewriteSpecExpr :: RewriteFnCtx -> GoExpr -> GoExpr
rewriteSpecExpr ctx = rw
  where
  rw expr = case expr of
    GoAssign lhs rhs
      | Just k <- Map.lookup lhs ctx.specLocals
      , Just fac <- matchFactoryCall rhs ->
          GoAssign lhs (emitFactoryExpr (Set.member lhs ctx.readOnlyLocals) k fac)
    GoRaw { text }
      | Just (Tuple lhs rhsVar) <- matchVarValueCopy text
      , Just k <- map snd (varRootKind ctx rhsVar) ->
          rawGo ("var " <> lhs <> " " <> goTypeToStr (elemKindToGoType k) <> " = " <> rhsVar)
    GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar v ]
      | Just (Tuple r _) <- varRootKind ctx v ->
          GoCall (GoVar "int64") [ GoCall (GoVar "len") [ GoVar r ] ]
    GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayUnsafeFreeze") [ GoVar v ]
      | Just (Tuple r k) <- varRootKind ctx v ->
          let
            boxFn = case k of
              ElemInt32 -> "Int32Array"
              ElemInt64 -> "Int64Array"
              ElemFloat64 -> "FloatArray"
              ElemBool -> "BoolArray"
              ElemValue -> "Array"
          in GoCall (GoSelector (GoVar "gopurs_runtime") boxFn) [ GoVar r ]
    GoIfElse c y n
      | Just op <- matchSTArrayIfElse c y n ->
          case rewriteSTArrayIfElseOp rw ctx op of
            Just rewritten -> rewritten
            Nothing -> GoIfElse (rw c) (map rw y) (map rw n)
    GoCall (GoRef (SymbolReference sym)) args
      | sym.owner == ctx.ownerTag && Map.member sym.name ctx.moduleFns ->
          let
            args' = map rw args
            callSpecList = callSpecOfArgs ctx args'
            callSpecMap = Map.fromFoldable callSpecList
          in
            if Array.null callSpecList || Map.lookup sym.name ctx.inPlaceSpecs == Just callSpecMap then
              GoCall (GoRef (SymbolReference sym)) args'
            else
              let cloneName = sym.name <> "__gopurs_sl_" <> specTag callSpecList
              in GoCall (GoRef (SymbolReference (sym { name = cloneName }))) args'
    other -> mapGoExprChildren rw other

collectNeededClones
  :: RewriteFnCtx
  -> Map SpecKey (Map Int SliceElemKind)
  -> GoExpr
  -> Map SpecKey (Map Int SliceElemKind)
collectNeededClones ctx = go
  where
  go acc expr = case expr of
    GoAssign lhs rhs
      | Map.member lhs ctx.specLocals && matchFactoryCall rhs /= Nothing -> acc
    GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayLength") [ GoVar v ]
      | varRootKind ctx v /= Nothing -> acc
    GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayUnsafeFreeze") [ GoVar v ]
      | varRootKind ctx v /= Nothing -> acc
    GoIfElse c y n
      | Just op <- matchSTArrayIfElse c y n -> case op of
          OpIntPoke { arrVar } | varRootKind ctx arrVar /= Nothing -> acc
          OpSimplePoke { arrVar, valExpr } | varRootKind ctx arrVar /= Nothing -> go acc valExpr
          OpIntPeekMaybe { arrVar } | varRootKind ctx arrVar /= Nothing -> acc
          OpSimplePeekMaybe { arrVar } | varRootKind ctx arrVar /= Nothing -> acc
          OpIntPeekDefault { arrVar, defaultStmts } | varRootKind ctx arrVar /= Nothing -> foldl go acc defaultStmts
          OpSimplePeekDefault { arrVar, defaultStmts } | varRootKind ctx arrVar /= Nothing -> foldl go acc defaultStmts
          _ -> foldGoExprChildren go acc expr
    GoCall (GoRef (SymbolReference sym)) args
      | sym.owner == ctx.ownerTag && Map.member sym.name ctx.moduleFns ->
          let
            acc1 = foldl go acc args
            callSpecList = callSpecOfArgs ctx args
            callSpecMap = Map.fromFoldable callSpecList
          in
            if Array.null callSpecList || Map.lookup sym.name ctx.inPlaceSpecs == Just callSpecMap then acc1
            else Map.insert (Tuple sym.name callSpecList) callSpecMap acc1
    other -> foldGoExprChildren go acc other

findWrappablePhaseCall
  :: String
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map (Tuple String Int) SliceElemKind
  -> String
  -> Set String
  -> (String -> Boolean)
  -> GoSymbol
  -> Array GoExpr
  -> Maybe { calleeFn :: FnDeclRec, pairs :: Array PhaseArgSpec }
findWrappablePhaseCall ownerTag moduleFns analyses caseBEligible callerName nonValueParams isCallerEligibleParam calleeSym args =
  if calleeSym.owner /= ownerTag || calleeSym.name == callerName then Nothing
  else case Map.lookup calleeSym.name moduleFns of
    Nothing -> Nothing
    Just calleeFn ->
      let
        rawPairs = Array.mapMaybe
          (\(Tuple i arg) -> case arg of
            GoVar arrVar
              | not (Set.member arrVar nonValueParams)
              , not (isCallerEligibleParam arrVar) ->
                  case Map.lookup (Tuple calleeSym.name i) caseBEligible of
                    Just kind -> Just { idx: i, arrVar, kind }
                    Nothing -> Nothing
            _ -> Nothing)
          (Array.mapWithIndex Tuple args)
        -- Ensure swapped param pairs of callee agree on kind (or drop mismatched swap pairs).
        pairMap = Map.fromFoldable (map (\p -> Tuple p.idx p.kind) rawPairs)
        calleeAn = Map.lookup calleeSym.name analyses
        pairs = Array.filter
          (\p -> case calleeAn of
            Just ca -> case Map.lookup p.idx ca.paramIdxToName >>= \pName -> Map.lookup pName ca.usage of
              Just u -> Array.all
                (\swName -> case Map.lookup swName ca.valueParams of
                  Just swIdx -> Map.lookup swIdx pairMap == Just p.kind
                  Nothing -> false)
                (Set.toUnfoldable u.swappedWith :: Array String)
              Nothing -> true
            Nothing -> true)
          rawPairs
      in
        if Array.null pairs then Nothing
        else Just { calleeFn, pairs }

buildWrappedPhaseCall
  :: Int
  -> Map SpecKey (Map Int SliceElemKind)
  -> GoSymbol
  -> Array GoExpr
  -> Array PhaseArgSpec
  -> (GoExpr -> GoExpr)
  -> { stmts :: Array GoExpr, nextId :: Int, seeds :: Map SpecKey (Map Int SliceElemKind) }
buildWrappedPhaseCall id seeds calleeSym args pairs emitCallStmt =
  let
    specList = map (\p -> Tuple p.idx p.kind) pairs
    specMap = Map.fromFoldable specList
    cloneName = calleeSym.name <> "__gopurs_sl_" <> specTag specList
    cloneSym = calleeSym { name = cloneName }
    -- Deduplicate by `(arrVar, kind)` so passing the same array twice extracts once.
    uniqueVars = foldl
      (\acc p ->
        let k = Tuple p.arrVar p.kind
        in if Array.any (\e -> Tuple e.arrVar e.kind == k) acc then acc else Array.snoc acc p)
      []
      pairs
    varMap = Map.fromFoldable $ Array.mapWithIndex
      (\j p -> Tuple (Tuple p.arrVar p.kind) ("__st_cs_" <> show id <> "_" <> show j))
      uniqueVars
    extractFnFor = case _ of
      ElemInt32 -> "gopurs_runtime.STArrayEnsureInt32s"
      k -> elemKindSliceFn k
    extractDecls = Array.mapWithIndex
      (\j p ->
        let slVar = "__st_cs_" <> show id <> "_" <> show j
        in [ rawGo (slVar <> " := " <> extractFnFor p.kind <> "(" <> p.arrVar <> ")")
           , rawGo ("_ = " <> slVar)
           ])
      uniqueVars
    condText = String.joinWith " && " $ Array.mapWithIndex
      (\j _ -> "len(__st_cs_" <> show id <> "_" <> show j <> ") > 0")
      uniqueVars
    newArgs = Array.mapWithIndex
      (\i arg -> case Map.lookup i specMap, arg of
        Just kind, GoVar arrVar -> case Map.lookup (Tuple arrVar kind) varMap of
          Just slVar -> GoVar slVar
          Nothing -> arg
        _, _ -> arg)
      args
    fastCall = GoCall (GoRef (SymbolReference cloneSym)) newArgs
    slowCall = GoCall (GoRef (SymbolReference calleeSym)) args
    seeds' = Map.insert (Tuple calleeSym.name specList) specMap seeds
  in
    { stmts: Array.concat extractDecls <> [ GoIfElse (rawGo condText) [ emitCallStmt fastCall ] [ emitCallStmt slowCall ] ]
    , nextId: id + 1
    , seeds: seeds'
    }

-- Wrap non-loop phase calls `res := Exec_callee(..., arrVar)` (or `return Exec_callee(...)`)
-- with `if __st_cs := r.STArray<Kind>(arrVar); len(__st_cs) > 0 { ... Exec_callee__gopurs_sl(...) } else { ... }`.
wrapPhaseCallsInBody
  :: String
  -> Map String FnDeclRec
  -> Map String FnAnalysis
  -> Map (Tuple String Int) SliceElemKind
  -> FnDeclRec
  -> { body :: GoExpr, seeds :: Map SpecKey (Map Int SliceElemKind) }
wrapPhaseCallsInBody ownerTag moduleFns analyses caseBEligible callerFn =
  let res = goStmt false 0 Map.empty callerFn.body
  in { body: res.expr, seeds: res.seeds }
  where
  callerName = callerFn.name.name
  callerAnalysis = Map.lookup callerName analyses
  callerRootMap = fromMaybe Map.empty (map _.rootMap callerAnalysis)
  callerValParams = fromMaybe Map.empty (map _.valueParams callerAnalysis)

  isCallerEligibleParam arrVar =
    case Map.lookup arrVar callerRootMap of
      Just root -> case Map.lookup root callerValParams of
        Just pIdx -> Map.member (Tuple callerName pIdx) caseBEligible
        Nothing -> false
      Nothing -> false

  nonValueParams = Set.fromFoldable $ Array.mapMaybe
    (\(Tuple p ty) -> if goTypeToStr ty /= "gopurs_runtime.Value" then Just p else Nothing)
    callerFn.params

  findCall = findWrappablePhaseCall ownerTag moduleFns analyses caseBEligible callerName nonValueParams isCallerEligibleParam

  goStmts inLoop id seeds ss = foldl
    (\st s ->
      let r = goStmt inLoop st.id st.seeds s
      in { stmts: st.stmts <> r.stmts, id: r.id, seeds: r.seeds })
    { stmts: [], id, seeds }
    ss

  goStmt inLoop id seeds stmt = case stmt of
    GoBlock ss ->
      let r = goStmts inLoop id seeds ss
      in { expr: GoBlock r.stmts, stmts: [ GoBlock r.stmts ], id: r.id, seeds: r.seeds }
    GoFor lbl ss ->
      -- Never wrap inside a loop (avoid per-iteration STArray* extraction; wrap at loop caller instead).
      let r = goStmts true id seeds ss
      in { expr: GoFor lbl r.stmts, stmts: [ GoFor lbl r.stmts ], id: r.id, seeds: r.seeds }
    GoForRange hdr ss ->
      let r = goStmts true id seeds ss
      in { expr: GoForRange hdr r.stmts, stmts: [ GoForRange hdr r.stmts ], id: r.id, seeds: r.seeds }
    GoIfElse c y n ->
      let
        ry = goStmts inLoop id seeds y
        rn = goStmts inLoop ry.id ry.seeds n
        e = GoIfElse c ry.stmts rn.stmts
      in { expr: e, stmts: [ e ], id: rn.id, seeds: rn.seeds }
    GoAssign lhs (GoCall (GoRef (SymbolReference sym)) args)
      | not inLoop
      , Just { calleeFn, pairs } <- findCall sym args ->
          let
            w = buildWrappedPhaseCall id seeds sym args pairs (\c -> GoMutate lhs c)
            declStmt = rawGo ("var " <> lhs <> " " <> goTypeToStr calleeFn.result)
            outStmts = [ declStmt, rawGo ("_ = " <> lhs) ] <> w.stmts
          in { expr: GoBlock outStmts, stmts: outStmts, id: w.nextId, seeds: w.seeds }
    GoMutate lhs (GoCall (GoRef (SymbolReference sym)) args)
      | not inLoop
      , lhs /= "_"
      , Just { pairs } <- findCall sym args ->
          let w = buildWrappedPhaseCall id seeds sym args pairs (\c -> GoMutate lhs c)
          in { expr: GoBlock w.stmts, stmts: w.stmts, id: w.nextId, seeds: w.seeds }
    GoReturn (GoCall (GoRef (SymbolReference sym)) args)
      | not inLoop
      , Just { pairs } <- findCall sym args ->
          let w = buildWrappedPhaseCall id seeds sym args pairs GoReturn
          in { expr: GoBlock w.stmts, stmts: w.stmts, id: w.nextId, seeds: w.seeds }
    other -> { expr: other, stmts: [ other ], id, seeds }
