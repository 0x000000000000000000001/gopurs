module Gopurs.Opt.Linear.SlabLoops
  ( optimizeRecursive
  , optimizeDecls
  , module CoreExport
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
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Opt.Linear.SlabLoops.Core (hasAnyLoop, optimizeFor, rewriteStmts)
import Gopurs.Opt.Linear.SlabLoops.Hoist (RslabEntry, addForwardingWrappers, filterByMask, hoistRslabInDecl)
import Gopurs.Opt.Linear.SlabLoops.Purity (GroupFn, collectNonEffectFreeCallArgs, computePureFns, exprMentionsIdent)
import Gopurs.Opt.Linear.SlabLoops.Core (hasContinue, optimize) as CoreExport

-- | General geometric slab allocation for non-TCO self-recursive functions.
-- | When a self-recursive `GoFunctionDecl` allocates 1..3 pointer ADT types
-- | outside escaping closures and never uses its own symbol as a first-class
-- | value or inside an escaping closure, splits out `<worker>___gopurs_rslab`
-- | taking a single stack-allocated slab state pointer `__rslab *struct{...}`
-- | and leaves `<worker>` as a thin wrapper. Small/single-node calls pay only
-- | `new(T)` (zero slab over-allocation) because every slab starts at cap = 1.
optimizeRecursive
  :: String
  -> String
  -> String
  -> Array (Tuple String GoType)
  -> GoType
  -> GoExpr
  -> Maybe (Array GoDecl)
optimizeRecursive modNameStr workerName rslabName params resultType body
  | Array.any (\(Tuple p _) -> p == "__rslab") params = Nothing
  | hasAnyLoop body = Nothing
  | otherwise = do
      let arity = Array.length params
      let rslabSym = generated modNameStr rslabName
      rewrittenCalls <- rewriteDirectSelfCalls workerName arity rslabSym body
      if rewrittenCalls.count < 1 then
        Nothing
      else
        let
          initial = { slabs: Map.empty, slabTypes: [], sliceSlabs: Map.empty, sliceSlabTypes: [], decls: [], nextPtr: 0, pointerMode: true }
          bodyStmts = case rewrittenCalls.expr of
            GoBlock stmts -> stmts
            other -> [ other ]
          res = rewriteStmts initial bodyStmts
          slabCount = Array.length res.state.slabTypes
          sliceCount = Array.length res.state.sliceSlabTypes
        in
          if slabCount + sliceCount < 1 || slabCount > 8 || sliceCount > 4 then
            Nothing
          else
            let
              structFieldsArr =
                Array.mapWithIndex
                  (\i t -> "S" <> show i <> " []" <> t <> "; I" <> show i <> " int; C" <> show i <> " int")
                  res.state.slabTypes
                <> Array.mapWithIndex
                  (\i t -> "Sl" <> show i <> " []" <> t <> "; Sli" <> show i <> " int; Slc" <> show i <> " int")
                  res.state.sliceSlabTypes
              structInitArr =
                Array.mapWithIndex (\i _ -> "C" <> show i <> ": 1") res.state.slabTypes
                <> Array.mapWithIndex (\i _ -> "Slc" <> show i <> ": 8") res.state.sliceSlabTypes
              structFields = String.joinWith "; " structFieldsArr
              structInit = String.joinWith ", " structInitArr
              structTypeStr = "struct{ " <> structFields <> " }"
              rslabParamTy = TypeInterface ("*" <> structTypeStr)
              rslabParams = Array.snoc params (Tuple "__rslab" rslabParamTy)
              rslabDecl = GoFunctionDecl
                { name: rslabSym
                , params: rslabParams
                , result: resultType
                , body: GoBlock res.stmts
                }
              wrapperParams = Array.mapWithIndex
                (\i (Tuple p ty) -> Tuple (if p == "_" then "__rslab_arg_" <> show i else p) ty)
                params
              wrapperArgs = map (GoVar <<< fst) wrapperParams <> [ rawGo "&__rslab" ]
              wrapperBody = GoBlock
                [ rawGo ("__rslab := " <> structTypeStr <> "{" <> structInit <> "}")
                , GoReturn (GoCall (GoRef (SymbolReference rslabSym)) wrapperArgs)
                ]
              wrapperDecl = GoFunctionDecl
                { name: generated modNameStr workerName
                , params: wrapperParams
                , result: resultType
                , body: wrapperBody
                }
            in
              Just [ rslabDecl, wrapperDecl ]
-- | Unified module-level slab optimization pass over Go declarations.
-- | 1. Detects recursive strongly connected components (size 1..8) of module
-- |    `GoFunctionDecl`s and lowers qualifying SCCs to shared stack-allocated
-- |    `__rslab` workers (amortizing allocations across mutual recursion,
-- |    eta-expanded wrappers, and inner `GoFor`/`GoForRange` loops).
-- | 2. Runs loop-local geometric slab allocation (`optimizeFor`) on every
-- |    remaining `GoFor` loop in non-SCC declarations and cached values.
optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    allFnNames :: Set String
    allFnNames = Set.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn -> Just fn.name.name
        _ -> Nothing)
      decls

    eligibleList :: Array { name :: String, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
    eligibleList = Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn
          | fn.name.owner == ("generated/" <> modNameStr)
          , not (Array.any (\(Tuple p _) -> p == "__rslab") fn.params)
          , String.stripSuffix (Pattern "___gopurs_rslab") fn.name.name == Nothing ->
              Just { name: fn.name.name, params: fn.params, result: fn.result, body: fn.body }
        _ -> Nothing)
      decls

    eligibleMap = Map.fromFoldable (map (\f -> Tuple f.name f) eligibleList)
    fnOrder = map _.name eligibleList

    adj :: Map String (Array String)
    adj = Map.fromFoldable $ map
      (\f -> Tuple f.name (collectReferencedFns eligibleMap f.body))
      eligibleList

    revAdj :: Map String (Array String)
    revAdj = foldl
      (\acc (Tuple u vs) ->
        foldl (\m v -> Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) u)) v m) acc vs)
      Map.empty
      (Map.toUnfoldable adj :: Array (Tuple String (Array String)))

    sccs = computeSCCs fnOrder adj revAdj

    sccOf :: Map String (Array String)
    sccOf = foldl
      (\acc scc -> foldl (\m u -> Map.insert u scc m) acc scc)
      Map.empty
      sccs

    directAllocMap :: Map String Boolean
    directAllocMap = Map.fromFoldable $ map
      (\f -> Tuple f.name (exprHasSlabAlloc f.body))
      eligibleList

    collectAllocHelpers :: Set String -> Array String -> Array String
    collectAllocHelpers claimed scc =
      let
        isSccCandidate grp =
          Array.all
            (\h -> Map.member h eligibleMap
              && not (Set.member h claimed)
              && not (Set.member (h <> "___gopurs_rslab") allFnNames))
            grp
        bfs visited queue order = case Array.uncons queue of
          Nothing -> order
          Just { head: u, tail: rest } ->
            let
              callees = case Map.lookup u eligibleMap of
                Just fn -> collectDirectSyncCalleeFns eligibleMap fn.body
                Nothing -> []
              step acc v =
                if Set.member v acc.visited then acc
                else
                  let grp = fromMaybe [ v ] (Map.lookup v sccOf)
                  in
                    if isSccCandidate grp && not (Array.any (\m -> Set.member m acc.visited) grp) then
                      { visited: foldl (flip Set.insert) acc.visited grp
                      , added: acc.added <> grp
                      }
                    else acc
              res = foldl step { visited, added: [] } callees
            in bfs res.visited (rest <> res.added) (order <> res.added)
        reachable = bfs (Set.fromFoldable scc) scc []
        reachSet = Set.fromFoldable reachable
        -- Keep only helpers/sub-SCCs that directly allocate a slab-eligible
        -- constructor/slice or transitively call another kept helper that does.
        seedAlloc = Set.fromFoldable (Array.filter (\h -> fromMaybe false (Map.lookup h directAllocMap)) reachable)
        growAlloc cur =
          let
            next1 = foldl
              (\s h ->
                if Set.member h s then s
                else
                  let
                    callees = case Map.lookup h eligibleMap of
                      Just fn -> collectDirectSyncCalleeFns eligibleMap fn.body
                      Nothing -> []
                  in if Array.any (\c -> Set.member c s) callees then Set.insert h s else s)
              cur
              reachable
            -- Keep mutual-recursion sub-SCCs atomic.
            next2 = foldl
              (\s h ->
                if Set.member h s then
                  foldl (flip Set.insert) s (fromMaybe [ h ] (Map.lookup h sccOf))
                else s)
              next1
              reachable
          in if Set.size next2 == Set.size cur then cur else growAlloc next2
        allocSet = if Set.isEmpty reachSet then Set.empty else growAlloc seedAlloc
      in
        Array.filter (\h -> Set.member h allocSet) reachable

    groupResults :: { replacements :: Map String (Array GoDecl), entries :: Map String RslabEntry, claimed :: Set String }
    groupResults = foldl
      (\acc scc ->
        let
          isRec = case scc of
            [] -> false
            [ u ] -> Array.elem u (fromMaybe [] (Map.lookup u adj))
            _ -> true
          alreadyClaimed = Array.any (\u -> Set.member u acc.claimed) scc
          validNames = Array.all (\u -> not (Set.member (u <> "___gopurs_rslab") allFnNames)) scc
        in
          if not isRec || alreadyClaimed || Array.length scc > 8 || not validNames then
            acc
          else
            let
              helpers = collectAllocHelpers acc.claimed scc
              expandedNames =
                if Array.null helpers || Array.length scc + Array.length helpers > 12 then scc
                else scc <> helpers
              expandedDecls = Array.mapMaybe (\u -> Map.lookup u eligibleMap) expandedNames
              bareDecls = Array.mapMaybe (\u -> Map.lookup u eligibleMap) scc
              attempt = case optimizeRecursiveGroup modNameStr expandedDecls of
                Just res -> Just res
                Nothing ->
                  if Array.length expandedNames > Array.length scc then
                    optimizeRecursiveGroup modNameStr bareDecls
                  else Nothing
            in case attempt of
              Just res ->
                { replacements: Map.union res.replacements acc.replacements
                , entries: Map.union res.entries acc.entries
                , claimed: Set.union (Set.fromFoldable (Map.keys res.replacements)) acc.claimed
                }
              Nothing -> acc
      )
      { replacements: Map.empty, entries: Map.empty, claimed: Set.empty }
      sccs

    emittedDecls = Array.concatMap
      (\decl -> case decl of
        GoFunctionDecl fn -> case Map.lookup fn.name.name groupResults.replacements of
          Just emitted -> emitted
          Nothing -> [ GoFunctionDecl (fn { body = optimizeLoopsInExpr fn.body }) ]
        GoCachedValue binding ->
          [ GoCachedValue (binding { expression = optimizeLoopsInExpr binding.expression }) ]
        other -> [ other ])
      decls

    forwarded =
      if Map.isEmpty groupResults.entries then
        { decls: emittedDecls, entries: groupResults.entries }
      else
        addForwardingWrappers modNameStr allFnNames groupResults.entries emittedDecls
    purity = computePureFns modNameStr forwarded.decls
    hoistCtx =
      { entries: forwarded.entries
      , pureFns: purity.pureFns
      , readOnlyScalarFns: purity.readOnlyScalarFns
      , scalarPureFns: purity.scalarPureFns
      }
  in
    if Map.isEmpty forwarded.entries then
      forwarded.decls
    else
      map (hoistRslabInDecl hoistCtx) forwarded.decls
optimizeRecursiveGroup
  :: String
  -> Array GroupFn
  -> Maybe { replacements :: Map String (Array GoDecl), entries :: Map String RslabEntry }
optimizeRecursiveGroup modNameStr fns = do
  let
    initialLiveMap = Map.fromFoldable $ map
      (\f -> Tuple f.name (map (\(Tuple p _) -> p /= "_" && exprMentionsIdent p f.body) f.params))
      fns
    -- Only strip an unused param if every SCC call site passes an effect-free argument at that slot.
    checkedLiveMap = foldl (collectNonEffectFreeCallArgs initialLiveMap) initialLiveMap fns
    sccMap = Map.fromFoldable $ map
      (\f -> Tuple f.name
        { arity: Array.length f.params
        , rslabSym: generated modNameStr (f.name <> "___gopurs_rslab")
        , liveMask: fromMaybe (Array.replicate (Array.length f.params) true) (Map.lookup f.name checkedLiveMap)
        })
      fns
  rewrittenFns <- traverse
    (\f -> do
      r <- rewriteDirectGroupCalls sccMap f.body
      Just { fn: f, body: r.expr, count: r.count })
    fns
  let totalCalls = foldl (\c r -> c + r.count) 0 rewrittenFns
  if totalCalls < 1 then
    Nothing
  else
    let
      initial = { slabs: Map.empty, slabTypes: [], sliceSlabs: Map.empty, sliceSlabTypes: [], decls: [], nextPtr: 0, pointerMode: true }
      slabbed = foldl
        (\acc rf ->
          let
            bodyStmts = case rf.body of
              GoBlock stmts -> stmts
              other -> [ other ]
            res = rewriteStmts acc.state bodyStmts
            -- Also slab-optimize any GoFor loops nested inside escaping closures.
            finalStmts = map optimizeLoopsInEscapingClosures res.stmts
          in
            { state: res.state
            , items: Array.snoc acc.items { fn: rf.fn, stmts: finalStmts }
            })
        { state: initial, items: [] }
        rewrittenFns
      slabCount = Array.length slabbed.state.slabTypes
      sliceCount = Array.length slabbed.state.sliceSlabTypes
    in
      if slabCount + sliceCount < 1 || slabCount > 8 || sliceCount > 4 then
        Nothing
      else
        let
          slabTypeSet = Set.fromFoldable slabbed.state.slabTypes
          hasSelfSlabParam params = Array.any
            (\(Tuple _ ty) -> case ty of
              TypeStructPointer ptr -> Set.member ptr.fullPath slabTypeSet || Set.member ptr.structName slabTypeSet
              _ -> false)
            params
          structFieldsArr =
            Array.mapWithIndex
              (\i t -> "S" <> show i <> " []" <> t <> "; I" <> show i <> " int; C" <> show i <> " int")
              slabbed.state.slabTypes
            <> Array.mapWithIndex
              (\i t -> "Sl" <> show i <> " []" <> t <> "; Sli" <> show i <> " int; Slc" <> show i <> " int")
              slabbed.state.sliceSlabTypes
          structInitArr =
            Array.mapWithIndex (\i _ -> "C" <> show i <> ": 1") slabbed.state.slabTypes
            <> Array.mapWithIndex (\i _ -> "Slc" <> show i <> ": 8") slabbed.state.sliceSlabTypes
          hoistInitArr =
            Array.mapWithIndex (\i _ -> "C" <> show i <> ": 16") slabbed.state.slabTypes
            <> Array.mapWithIndex (\i _ -> "Slc" <> show i <> ": 16") slabbed.state.sliceSlabTypes
          structFields = String.joinWith "; " structFieldsArr
          structInit = String.joinWith ", " structInitArr
          hoistInit = String.joinWith ", " hoistInitArr
          structTypeStr = "struct{ " <> structFields <> " }"
          rslabParamTy = TypeInterface ("*" <> structTypeStr)
          emitPair item =
            let
              f = item.fn
              rslabSym = generated modNameStr (f.name <> "___gopurs_rslab")
              liveMask = fromMaybe (Array.replicate (Array.length f.params) true) (Map.lookup f.name checkedLiveMap)
              liveParams = filterByMask liveMask f.params
              rslabParams = Array.snoc liveParams (Tuple "__rslab" rslabParamTy)
              rslabDecl = GoFunctionDecl
                { name: rslabSym
                , params: rslabParams
                , result: f.result
                , body: GoBlock item.stmts
                }
              wrapperParams = Array.mapWithIndex
                (\i (Tuple p ty) -> Tuple (if p == "_" then "__rslab_arg_" <> show i else p) ty)
                f.params
              wrapperLiveArgs = map (GoVar <<< fst) (filterByMask liveMask wrapperParams)
              wrapperArgs = wrapperLiveArgs <> [ rawGo "&__rslab" ]
              wrapperBody = GoBlock
                [ rawGo ("__rslab := " <> structTypeStr <> "{" <> structInit <> "}")
                , GoReturn (GoCall (GoRef (SymbolReference rslabSym)) wrapperArgs)
                ]
              wrapperDecl = GoFunctionDecl
                { name: generated modNameStr f.name
                , params: wrapperParams
                , result: f.result
                , body: wrapperBody
                }
            in
              Tuple f.name [ rslabDecl, wrapperDecl ]
          emitEntry item =
            let
              f = item.fn
              rslabSym = generated modNameStr (f.name <> "___gopurs_rslab")
              liveMask = fromMaybe (Array.replicate (Array.length f.params) true) (Map.lookup f.name checkedLiveMap)
            in
              Just $ Tuple f.name
                { arity: Array.length f.params
                , rslabSym
                , structTypeStr
                , structInit
                , hoistInit
                , liveMask
                , numStructSlabs: slabCount
                , numSliceSlabs: sliceCount
                , allowReset: not (hasSelfSlabParam f.params)
                }
        in
          Just
            { replacements: Map.fromFoldable (map emitPair slabbed.items)
            , entries: Map.fromFoldable (Array.mapMaybe emitEntry slabbed.items)
            }
collectDirectSyncCalleeFns :: forall a. Map String a -> GoExpr -> Array String
collectDirectSyncCalleeFns fnMap expr = Array.fromFoldable (go Set.empty expr)
  where
  goMany acc xs = foldl go acc xs
  goProps :: forall k. Set String -> Array (Tuple k GoExpr) -> Set String
  goProps acc ps = foldl (\a (Tuple _ v) -> go a v) acc ps
  go acc = case _ of
    GoCall (GoRef (SymbolReference sym)) args ->
      let acc1 = if Map.member sym.name fnMap then Set.insert sym.name acc else acc
      in goMany acc1 args
    GoCall (GoFuncBlock [] body _) [] -> goMany acc body
    GoCall (GoFuncLit [] body ret _) [] -> go (goMany acc body) ret
    -- Skip escaping closures.
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    GoLetRec _ body -> go acc body
    GoCall fn args -> goMany (go acc fn) args
    GoTypeApply fn _ -> go acc fn
    GoSelector e _ -> go acc e
    GoBlock stmts -> goMany acc stmts
    GoReturn e -> go acc e
    GoAssign _ e -> go acc e
    GoMutate _ e -> go acc e
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoFor _ inner -> goMany acc inner
    GoForRange _ inner -> goMany acc inner
    GoConstructor _ _ _ args -> goMany acc args
    GoConstructorDict _ args -> goMany acc args
    GoConstructorAccess e _ _ _ _ -> go acc e
    GoBoxStructPointer _ e -> go acc e
    GoBoxIntArray e -> go acc e
    GoUnboxIntArray e -> go acc e
    GoFreshFilterArray e -> go acc e
    GoStructValue _ _ args -> goMany acc args
    GoRecordDict _ props -> goProps acc props
    GoRecordUpdateNative _ orig props -> goProps (go acc orig) props
    GoRecordUpdateDict orig props -> goProps (go acc orig) props
    GoRecordUpdateStatic orig _ u1 u2 -> goProps (goProps (go acc orig) u1) u2
    GoRecordAccess e _ -> go acc e
    GoStructAccess e _ -> go acc e
    GoRecordFieldAccess e _ -> go acc e
    GoRecordAccessStatic e _ _ -> go acc e
    GoBinOp _ l r -> go (go acc l) r
    GoPrefixOp _ e -> go acc e
    GoTypeAssertion e _ -> go acc e
    GoIndex e i -> go (go acc e) i
    GoIIFE _ b body -> go (go acc b) body
    GoBranch bs d -> go (foldl (\a (Tuple c v) -> go (go a c) v) acc bs) d
    _ -> acc
exprHasSlabAlloc :: GoExpr -> Boolean
exprHasSlabAlloc = go
  where
  go = case _ of
    GoConstructor _ _ _ _ -> true
    GoAssign _ (GoCall (GoVar "make") [ GoRaw { text }, _ ]) ->
      String.stripPrefix (Pattern "[]") text /= Nothing
    GoCall (GoFuncBlock [] body _) [] -> Array.any go body
    GoCall (GoFuncLit [] body ret _) [] -> Array.any go body || go ret
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    GoLetRec _ body -> go body
    GoCall fn args -> go fn || Array.any go args
    GoTypeApply fn _ -> go fn
    GoSelector e _ -> go e
    GoBlock stmts -> Array.any go stmts
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ inner -> Array.any go inner
    GoForRange _ inner -> Array.any go inner
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateNative _ orig props -> go orig || Array.any (go <<< snd) props
    GoRecordUpdateDict orig props -> go orig || Array.any (go <<< snd) props
    GoRecordUpdateStatic orig _ u1 u2 -> go orig || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoIIFE _ b body -> go b || go body
    GoBranch bs d -> Array.any (\(Tuple c v) -> go c || go v) bs || go d
    _ -> false
collectReferencedFns :: forall a. Map String a -> GoExpr -> Array String
collectReferencedFns fnMap expr = Array.fromFoldable (go Set.empty expr)
  where
  goMany acc xs = foldl go acc xs
  goProps :: forall k. Set String -> Array (Tuple k GoExpr) -> Set String
  goProps acc ps = foldl (\a (Tuple _ v) -> go a v) acc ps
  go acc = case _ of
    GoRef (SymbolReference sym) ->
      if Map.member sym.name fnMap then Set.insert sym.name acc else acc
    GoCall fn args -> goMany (go acc fn) args
    GoTypeApply fn _ -> go acc fn
    GoSelector e _ -> go acc e
    GoBlock stmts -> goMany acc stmts
    GoReturn e -> go acc e
    GoAssign _ e -> go acc e
    GoMutate _ e -> go acc e
    GoIfElse c y n -> goMany (goMany (go acc c) y) n
    GoFor _ inner -> goMany acc inner
    GoForRange _ inner -> goMany acc inner
    GoFuncBlock _ body _ -> goMany acc body
    GoFuncLit _ body ret _ -> go (goMany acc body) ret
    GoConstructor _ _ _ args -> goMany acc args
    GoConstructorDict _ args -> goMany acc args
    GoConstructorAccess e _ _ _ _ -> go acc e
    GoBoxStructPointer _ e -> go acc e
    GoBoxIntArray e -> go acc e
    GoUnboxIntArray e -> go acc e
    GoFreshFilterArray e -> go acc e
    GoStructValue _ _ args -> goMany acc args
    GoRecordDict _ props -> goProps acc props
    GoRecordUpdateNative _ orig props -> goProps (go acc orig) props
    GoRecordUpdateDict orig props -> goProps (go acc orig) props
    GoRecordUpdateStatic orig _ u1 u2 -> goProps (goProps (go acc orig) u1) u2
    GoRecordAccess e _ -> go acc e
    GoStructAccess e _ -> go acc e
    GoRecordFieldAccess e _ -> go acc e
    GoRecordAccessStatic e _ _ -> go acc e
    GoBinOp _ l r -> go (go acc l) r
    GoPrefixOp _ e -> go acc e
    GoTypeAssertion e _ -> go acc e
    GoIndex e i -> go (go acc e) i
    GoIIFE _ b body -> go (go acc b) body
    GoLetRec binds body -> go (goProps acc binds) body
    GoBranch bs d -> go (foldl (\a (Tuple c v) -> go (go a c) v) acc bs) d
    _ -> acc
computeSCCs :: Array String -> Map String (Array String) -> Map String (Array String) -> Array (Array String)
computeSCCs nodes adj revAdj =
  let
    dfs1 state u =
      if Set.member u state.visited then state
      else
        let
          s1 = state { visited = Set.insert u state.visited }
          s2 = foldl dfs1 s1 (fromMaybe [] (Map.lookup u adj))
        in s2 { order = Array.snoc s2.order u }
    pass1 = foldl dfs1 { visited: Set.empty, order: [] } nodes
    dfs2 state u =
      if Set.member u state.visited then state
      else
        let
          s1 = state { visited = Set.insert u state.visited, comp = Array.snoc state.comp u }
        in foldl dfs2 s1 (fromMaybe [] (Map.lookup u revAdj))
    pass2 = foldl
      (\acc u ->
        if Set.member u acc.visited then acc
        else
          let res = dfs2 { visited: acc.visited, comp: [] } u
          in { visited: res.visited, sccs: Array.snoc acc.sccs res.comp })
      { visited: Set.empty, sccs: [] }
      (Array.reverse pass1.order)
  in
    pass2.sccs
optimizeLoopsInExpr :: GoExpr -> GoExpr
optimizeLoopsInExpr = case _ of
  GoFor label stmts ->
    let
      opt = optimizeFor label stmts
    in
      case opt of
        GoBlock outerStmts -> GoBlock (map optimizeLoopsInEscapingClosures outerStmts)
        other -> optimizeLoopsInEscapingClosures other
  GoBlock stmts ->
    let
      step = case _ of
        s@(GoFor _ _) -> case optimizeLoopsInExpr s of
          GoBlock inner -> inner
          other -> [ other ]
        other -> [ optimizeLoopsInExpr other ]
    in GoBlock (Array.concatMap step stmts)
  GoIfElse c y n -> GoIfElse (optimizeLoopsInExpr c) (map optimizeLoopsInExpr y) (map optimizeLoopsInExpr n)
  GoForRange h inner -> GoForRange h (map optimizeLoopsInExpr inner)
  GoReturn e -> GoReturn (optimizeLoopsInExpr e)
  GoAssign k e -> GoAssign k (optimizeLoopsInExpr e)
  GoMutate k e -> GoMutate k (optimizeLoopsInExpr e)
  GoCall fn args -> GoCall (optimizeLoopsInExpr fn) (map optimizeLoopsInExpr args)
  GoTypeApply fn tys -> GoTypeApply (optimizeLoopsInExpr fn) tys
  GoSelector e f -> GoSelector (optimizeLoopsInExpr e) f
  GoFuncBlock ps body rt -> GoFuncBlock ps (map optimizeLoopsInExpr body) rt
  GoFuncLit ps body ret rt -> GoFuncLit ps (map optimizeLoopsInExpr body) (optimizeLoopsInExpr ret) rt
  GoConstructor tag sym tys args -> GoConstructor tag sym tys (map optimizeLoopsInExpr args)
  GoConstructorDict tag args -> GoConstructorDict tag (map optimizeLoopsInExpr args)
  GoConstructorAccess e sym tys i b -> GoConstructorAccess (optimizeLoopsInExpr e) sym tys i b
  GoBoxStructPointer h e -> GoBoxStructPointer h (optimizeLoopsInExpr e)
  GoBoxIntArray e -> GoBoxIntArray (optimizeLoopsInExpr e)
  GoUnboxIntArray e -> GoUnboxIntArray (optimizeLoopsInExpr e)
  GoFreshFilterArray e -> GoFreshFilterArray (optimizeLoopsInExpr e)
  GoStructValue n tys args -> GoStructValue n tys (map optimizeLoopsInExpr args)
  GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (optimizeLoopsInExpr v)) props)
  GoRecordUpdateNative ty orig props -> GoRecordUpdateNative ty (optimizeLoopsInExpr orig) (map (\(Tuple k v) -> Tuple k (optimizeLoopsInExpr v)) props)
  GoRecordUpdateDict orig props -> GoRecordUpdateDict (optimizeLoopsInExpr orig) (map (\(Tuple k v) -> Tuple k (optimizeLoopsInExpr v)) props)
  GoRecordUpdateStatic orig sz u1 u2 -> GoRecordUpdateStatic (optimizeLoopsInExpr orig) sz (map (\(Tuple k v) -> Tuple k (optimizeLoopsInExpr v)) u1) (map (\(Tuple k v) -> Tuple k (optimizeLoopsInExpr v)) u2)
  GoRecordAccess e f -> GoRecordAccess (optimizeLoopsInExpr e) f
  GoStructAccess e f -> GoStructAccess (optimizeLoopsInExpr e) f
  GoRecordFieldAccess e f -> GoRecordFieldAccess (optimizeLoopsInExpr e) f
  GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (optimizeLoopsInExpr e) sz idx
  GoBinOp op l r -> GoBinOp op (optimizeLoopsInExpr l) (optimizeLoopsInExpr r)
  GoPrefixOp op e -> GoPrefixOp op (optimizeLoopsInExpr e)
  GoTypeAssertion e ty -> GoTypeAssertion (optimizeLoopsInExpr e) ty
  GoIndex e i -> GoIndex (optimizeLoopsInExpr e) (optimizeLoopsInExpr i)
  GoIIFE k b body -> GoIIFE k (optimizeLoopsInExpr b) (optimizeLoopsInExpr body)
  GoLetRec binds body -> GoLetRec (map (\(Tuple k v) -> Tuple k (optimizeLoopsInExpr v)) binds) (optimizeLoopsInExpr body)
  GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (optimizeLoopsInExpr c) (optimizeLoopsInExpr v)) bs) (optimizeLoopsInExpr d)
  other -> other
-- Walk already-slabbed statements to optimize any GoFor loops hidden inside
-- escaping closures (non-empty param GoFuncBlock / GoFuncLit).
optimizeLoopsInEscapingClosures :: GoExpr -> GoExpr
optimizeLoopsInEscapingClosures = case _ of
  GoFuncBlock ps body rt | not (Array.null ps) -> GoFuncBlock ps (map optimizeLoopsInExpr body) rt
  GoFuncLit ps body ret rt | not (Array.null ps) -> GoFuncLit ps (map optimizeLoopsInExpr body) (optimizeLoopsInExpr ret) rt
  GoFuncBlock ps body rt -> GoFuncBlock ps (map optimizeLoopsInEscapingClosures body) rt
  GoFuncLit ps body ret rt -> GoFuncLit ps (map optimizeLoopsInEscapingClosures body) (optimizeLoopsInEscapingClosures ret) rt
  GoBlock stmts -> GoBlock (map optimizeLoopsInEscapingClosures stmts)
  GoFor label stmts -> GoFor label (map optimizeLoopsInEscapingClosures stmts)
  GoForRange h inner -> GoForRange h (map optimizeLoopsInEscapingClosures inner)
  GoIfElse c y n -> GoIfElse (optimizeLoopsInEscapingClosures c) (map optimizeLoopsInEscapingClosures y) (map optimizeLoopsInEscapingClosures n)
  GoReturn e -> GoReturn (optimizeLoopsInEscapingClosures e)
  GoAssign k e -> GoAssign k (optimizeLoopsInEscapingClosures e)
  GoMutate k e -> GoMutate k (optimizeLoopsInEscapingClosures e)
  GoCall fn args -> GoCall (optimizeLoopsInEscapingClosures fn) (map optimizeLoopsInEscapingClosures args)
  GoTypeApply fn tys -> GoTypeApply (optimizeLoopsInEscapingClosures fn) tys
  GoSelector e f -> GoSelector (optimizeLoopsInEscapingClosures e) f
  GoConstructor tag sym tys args -> GoConstructor tag sym tys (map optimizeLoopsInEscapingClosures args)
  GoConstructorDict tag args -> GoConstructorDict tag (map optimizeLoopsInEscapingClosures args)
  GoConstructorAccess e sym tys i b -> GoConstructorAccess (optimizeLoopsInEscapingClosures e) sym tys i b
  GoBoxStructPointer h e -> GoBoxStructPointer h (optimizeLoopsInEscapingClosures e)
  GoBoxIntArray e -> GoBoxIntArray (optimizeLoopsInEscapingClosures e)
  GoUnboxIntArray e -> GoUnboxIntArray (optimizeLoopsInEscapingClosures e)
  GoFreshFilterArray e -> GoFreshFilterArray (optimizeLoopsInEscapingClosures e)
  GoStructValue n tys args -> GoStructValue n tys (map optimizeLoopsInEscapingClosures args)
  GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (optimizeLoopsInEscapingClosures v)) props)
  GoRecordUpdateNative ty orig props -> GoRecordUpdateNative ty (optimizeLoopsInEscapingClosures orig) (map (\(Tuple k v) -> Tuple k (optimizeLoopsInEscapingClosures v)) props)
  GoRecordUpdateDict orig props -> GoRecordUpdateDict (optimizeLoopsInEscapingClosures orig) (map (\(Tuple k v) -> Tuple k (optimizeLoopsInEscapingClosures v)) props)
  GoRecordUpdateStatic orig sz u1 u2 -> GoRecordUpdateStatic (optimizeLoopsInEscapingClosures orig) sz (map (\(Tuple k v) -> Tuple k (optimizeLoopsInEscapingClosures v)) u1) (map (\(Tuple k v) -> Tuple k (optimizeLoopsInEscapingClosures v)) u2)
  GoRecordAccess e f -> GoRecordAccess (optimizeLoopsInEscapingClosures e) f
  GoStructAccess e f -> GoStructAccess (optimizeLoopsInEscapingClosures e) f
  GoRecordFieldAccess e f -> GoRecordFieldAccess (optimizeLoopsInEscapingClosures e) f
  GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (optimizeLoopsInEscapingClosures e) sz idx
  GoBinOp op l r -> GoBinOp op (optimizeLoopsInEscapingClosures l) (optimizeLoopsInEscapingClosures r)
  GoPrefixOp op e -> GoPrefixOp op (optimizeLoopsInEscapingClosures e)
  GoTypeAssertion e ty -> GoTypeAssertion (optimizeLoopsInEscapingClosures e) ty
  GoIndex e i -> GoIndex (optimizeLoopsInEscapingClosures e) (optimizeLoopsInEscapingClosures i)
  GoIIFE k b body -> GoIIFE k (optimizeLoopsInEscapingClosures b) (optimizeLoopsInEscapingClosures body)
  GoLetRec binds body -> GoLetRec (map (\(Tuple k v) -> Tuple k (optimizeLoopsInEscapingClosures v)) binds) (optimizeLoopsInEscapingClosures body)
  GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (optimizeLoopsInEscapingClosures c) (optimizeLoopsInEscapingClosures v)) bs) (optimizeLoopsInEscapingClosures d)
  other -> other
rewriteDirectSelfCalls :: String -> Int -> GoSymbol -> GoExpr -> Maybe { expr :: GoExpr, count :: Int }
rewriteDirectSelfCalls workerName arity rslabSym =
  rewriteDirectGroupCalls (Map.singleton workerName { arity, rslabSym, liveMask: Array.replicate arity true })
rewriteDirectGroupCalls :: Map String { arity :: Int, rslabSym :: GoSymbol, liveMask :: Array Boolean } -> GoExpr -> Maybe { expr :: GoExpr, count :: Int }
rewriteDirectGroupCalls groupMap = go false
  where
  memberPatterns = map Pattern (Array.fromFoldable (Map.keys groupMap))

  goMany inClosure exprs = do
    results <- traverse (go inClosure) exprs
    Just
      { exprs: map _.expr results
      , count: foldl (\c r -> c + r.count) 0 results
      }

  goProps inClosure props = do
    results <- traverse (\(Tuple k v) -> (\r -> Tuple (Tuple k r.expr) r.count) <$> go inClosure v) props
    Just
      { props: map fst results
      , count: foldl (\c (Tuple _ n) -> c + n) 0 results
      }

  go inClosure = case _ of
    GoVar v ->
      if Map.member v groupMap then Nothing else Just { expr: GoVar v, count: 0 }
    GoRef ref -> case ref of
      SymbolReference sym | Map.member sym.name groupMap -> Nothing
      LocalReference v | Map.member v groupMap -> Nothing
      _ -> Just { expr: GoRef ref, count: 0 }
    GoRaw code ->
      if Array.any (\pat -> String.contains pat code.text) memberPatterns then Nothing
      else Just { expr: GoRaw code, count: 0 }
    GoCall (GoRef (SymbolReference sym)) args | Map.member sym.name groupMap ->
      case Map.lookup sym.name groupMap of
        Just info ->
          if inClosure || Array.length args /= info.arity then
            Nothing
          else do
            rArgs <- goMany inClosure (filterByMask info.liveMask args)
            Just
              { expr: GoCall (GoRef (SymbolReference info.rslabSym)) (Array.snoc rArgs.exprs (GoVar "__rslab"))
              , count: rArgs.count + 1
              }
        Nothing -> Nothing
    GoCall (GoFuncBlock [] body retType) [] -> do
      rBody <- goMany inClosure body
      Just { expr: GoCall (GoFuncBlock [] rBody.exprs retType) [], count: rBody.count }
    GoCall (GoFuncLit [] body retExpr retType) [] -> do
      rBody <- goMany inClosure body
      rRet <- go inClosure retExpr
      Just { expr: GoCall (GoFuncLit [] rBody.exprs rRet.expr retType) [], count: rBody.count + rRet.count }
    GoFuncBlock ps body retType -> do
      rBody <- goMany true body
      Just { expr: GoFuncBlock ps rBody.exprs retType, count: rBody.count }
    GoFuncLit ps body retExpr retType -> do
      rBody <- goMany true body
      rRet <- go true retExpr
      Just { expr: GoFuncLit ps rBody.exprs rRet.expr retType, count: rBody.count + rRet.count }
    GoCall fn args -> do
      rFn <- go inClosure fn
      rArgs <- goMany inClosure args
      Just { expr: GoCall rFn.expr rArgs.exprs, count: rFn.count + rArgs.count }
    GoTypeApply fn tys -> do
      rFn <- go inClosure fn
      Just { expr: GoTypeApply rFn.expr tys, count: rFn.count }
    GoSelector e f -> do
      r <- go inClosure e
      Just { expr: GoSelector r.expr f, count: r.count }
    GoBlock stmts -> do
      r <- goMany inClosure stmts
      Just { expr: GoBlock r.exprs, count: r.count }
    GoReturn e -> do
      r <- go inClosure e
      Just { expr: GoReturn r.expr, count: r.count }
    GoAssign k e -> do
      r <- go inClosure e
      Just { expr: GoAssign k r.expr, count: r.count }
    GoMutate k e -> do
      r <- go inClosure e
      Just { expr: GoMutate k r.expr, count: r.count }
    GoIfElse c y n -> do
      rc <- go inClosure c
      ry <- goMany inClosure y
      rn <- goMany inClosure n
      Just { expr: GoIfElse rc.expr ry.exprs rn.exprs, count: rc.count + ry.count + rn.count }
    GoFor label inner -> do
      r <- goMany inClosure inner
      Just { expr: GoFor label r.exprs, count: r.count }
    GoForRange h inner -> do
      r <- goMany inClosure inner
      Just { expr: GoForRange h r.exprs, count: r.count }
    GoConstructor tag sym tys args -> do
      r <- goMany inClosure args
      Just { expr: GoConstructor tag sym tys r.exprs, count: r.count }
    GoConstructorDict tag args -> do
      r <- goMany inClosure args
      Just { expr: GoConstructorDict tag r.exprs, count: r.count }
    GoConstructorAccess e sym tys i b -> do
      r <- go inClosure e
      Just { expr: GoConstructorAccess r.expr sym tys i b, count: r.count }
    GoBoxStructPointer h e -> do
      r <- go inClosure e
      Just { expr: GoBoxStructPointer h r.expr, count: r.count }
    GoBoxIntArray e -> do
      r <- go inClosure e
      Just { expr: GoBoxIntArray r.expr, count: r.count }
    GoUnboxIntArray e -> do
      r <- go inClosure e
      Just { expr: GoUnboxIntArray r.expr, count: r.count }
    GoFreshFilterArray e -> do
      r <- go inClosure e
      Just { expr: GoFreshFilterArray r.expr, count: r.count }
    GoStructValue n tys args -> do
      r <- goMany inClosure args
      Just { expr: GoStructValue n tys r.exprs, count: r.count }
    GoRecordDict ty props -> do
      r <- goProps inClosure props
      Just { expr: GoRecordDict ty r.props, count: r.count }
    GoRecordUpdateNative ty orig props -> do
      ro <- go inClosure orig
      rp <- goProps inClosure props
      Just { expr: GoRecordUpdateNative ty ro.expr rp.props, count: ro.count + rp.count }
    GoRecordUpdateDict orig props -> do
      ro <- go inClosure orig
      rp <- goProps inClosure props
      Just { expr: GoRecordUpdateDict ro.expr rp.props, count: ro.count + rp.count }
    GoRecordUpdateStatic orig sz updates fb -> do
      ro <- go inClosure orig
      ru <- traverse (\(Tuple idx v) -> (\r -> Tuple (Tuple idx r.expr) r.count) <$> go inClosure v) updates
      rf <- goProps inClosure fb
      Just
        { expr: GoRecordUpdateStatic ro.expr sz (map fst ru) rf.props
        , count: ro.count + foldl (\c (Tuple _ n) -> c + n) 0 ru + rf.count
        }
    GoRecordAccess e f -> do
      r <- go inClosure e
      Just { expr: GoRecordAccess r.expr f, count: r.count }
    GoStructAccess e f -> do
      r <- go inClosure e
      Just { expr: GoStructAccess r.expr f, count: r.count }
    GoRecordFieldAccess e f -> do
      r <- go inClosure e
      Just { expr: GoRecordFieldAccess r.expr f, count: r.count }
    GoRecordAccessStatic e sz idx -> do
      r <- go inClosure e
      Just { expr: GoRecordAccessStatic r.expr sz idx, count: r.count }
    GoBinOp op l r -> do
      rl <- go inClosure l
      rr <- go inClosure r
      Just { expr: GoBinOp op rl.expr rr.expr, count: rl.count + rr.count }
    GoPrefixOp op e -> do
      r <- go inClosure e
      Just { expr: GoPrefixOp op r.expr, count: r.count }
    GoTypeAssertion e ty -> do
      r <- go inClosure e
      Just { expr: GoTypeAssertion r.expr ty, count: r.count }
    GoIndex e i -> do
      re <- go inClosure e
      ri <- go inClosure i
      Just { expr: GoIndex re.expr ri.expr, count: re.count + ri.count }
    GoIIFE k b body -> do
      rb <- go inClosure b
      rbody <- go inClosure body
      Just { expr: GoIIFE k rb.expr rbody.expr, count: rb.count + rbody.count }
    GoLetRec binds body -> do
      rBinds <- goProps true binds
      rBody <- go inClosure body
      Just { expr: GoLetRec rBinds.props rBody.expr, count: rBinds.count + rBody.count }
    GoBranch bs d -> do
      rbs <- traverse (\(Tuple c v) -> (\rc rv -> Tuple (Tuple rc.expr rv.expr) (rc.count + rv.count)) <$> go inClosure c <*> go inClosure v) bs
      rd <- go inClosure d
      Just { expr: GoBranch (map fst rbs) rd.expr, count: foldl (\c (Tuple _ n) -> c + n) 0 rbs + rd.count }
    other ->
      Just { expr: other, count: 0 }
