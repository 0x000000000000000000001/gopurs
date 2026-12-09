module Gopurs.Opt.Linear.SlabLoops
  ( optimize
  , optimizeRecursive
  , optimizeDecls
  , hasContinue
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
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, structTypeName)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)

-- General geometric slab allocation for pointer ADT constructors allocated inside
-- TCO `GoFor` loops and non-TCO self-recursive functions (e.g. Cons cells, Tree
-- nodes, AST builders, Endo workers).
-- Amortizes Go `runtime.newobject` calls by up to 1024x and lays out nodes
-- contiguously for linear cache-line traversal while preserving identical
-- `*Constructor_...` pointer identity, Rc=1, and GC semantics.

type SlabState =
  { slabs :: Map String Int
  , slabTypes :: Array String
  , sliceSlabs :: Map String Int
  , sliceSlabTypes :: Array String
  , decls :: Array GoExpr
  , nextPtr :: Int
  , pointerMode :: Boolean
  }

optimize :: GoExpr -> GoExpr
optimize = case _ of
  GoFor label stmts -> optimizeFor label stmts
  GoBlock stmts -> GoBlock (map optimize stmts)
  other -> other

hasContinue :: String -> Array GoExpr -> Boolean
hasContinue label = Array.any go
  where
  needle = Pattern ("continue " <> label)
  go = case _ of
    GoContinue target -> target == label
    GoBlock inner -> Array.any go inner
    GoIfElse _ yes no -> Array.any go yes || Array.any go no
    GoFor _ inner -> Array.any go inner
    GoForRange _ inner -> Array.any go inner
    GoRaw code -> String.contains needle code.text
    _ -> false

optimizeFor :: String -> Array GoExpr -> GoExpr
optimizeFor label stmts =
  if not (hasContinue label stmts) then
    GoFor label stmts
  else
    let
      initial = { slabs: Map.empty, slabTypes: [], sliceSlabs: Map.empty, sliceSlabTypes: [], decls: [], nextPtr: 0, pointerMode: false }
      res = rewriteStmts initial stmts
    in
      if Array.null res.state.decls then
        GoFor label stmts
      else
        GoBlock (res.state.decls <> [ GoFor label res.stmts ])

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

hasAnyLoop :: GoExpr -> Boolean
hasAnyLoop = case _ of
  GoFor _ _ -> true
  GoBlock stmts -> Array.any hasAnyLoop stmts
  GoIfElse _ y n -> Array.any hasAnyLoop y || Array.any hasAnyLoop n
  _ -> false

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
      }
  in
    if Map.isEmpty forwarded.entries then
      forwarded.decls
    else
      map (hoistRslabInDecl hoistCtx) forwarded.decls

type RslabEntry =
  { arity :: Int
  , rslabSym :: GoSymbol
  , structTypeStr :: String
  , structInit :: String
  , hoistInit :: String
  , liveMask :: Array Boolean
  , numStructSlabs :: Int
  , numSliceSlabs :: Int
  , allowReset :: Boolean
  }

type GroupFn = { name :: String, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }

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

rewriteStmts :: SlabState -> Array GoExpr -> { state :: SlabState, stmts :: Array GoExpr }
rewriteStmts state stmts =
  foldl
    (\acc stmt ->
      let r = rewriteStmt acc.state stmt
      in { state: r.state, stmts: acc.stmts <> r.stmts }
    )
    { state, stmts: [] }
    stmts

rewriteStmt :: SlabState -> GoExpr -> { state :: SlabState, stmts :: Array GoExpr }
rewriteStmt state = case _ of
  GoMutate target rhs ->
    let r = rewriteRhs state rhs
    in { state: r.state, stmts: r.stmts <> [ GoMutate target r.expr ] }
  GoAssign target (GoCall (GoVar "make") [ GoRaw { text: sliceTyStr }, lenExpr ])
    | state.pointerMode
    , not (containsConstructor lenExpr)
    , Just elemTyStr <- String.stripPrefix (Pattern "[]") sliceTyStr
    , not (String.contains (Pattern "\n") elemTyStr)
    , Map.member elemTyStr state.sliceSlabs || Array.length state.sliceSlabTypes < 4 ->
        emitSliceSlabAlloc state target elemTyStr lenExpr
  GoAssign target rhs ->
    let r = rewriteRhs state rhs
    in { state: r.state, stmts: r.stmts <> [ GoAssign target r.expr ] }
  GoReturn rhs ->
    let r = rewriteRhs state rhs
    in { state: r.state, stmts: r.stmts <> [ GoReturn r.expr ] }
  GoCall fn args | isPureCallee fn && Array.any (hasExtractableConstructor (not state.pointerMode)) args ->
    case extractCallArgs state fn args of
      Just r -> { state: r.state, stmts: r.stmts <> [ r.expr ] }
      Nothing -> { state, stmts: [ GoCall fn args ] }
  GoBlock inner ->
    let r = rewriteStmts state inner
    in { state: r.state, stmts: [ GoBlock r.stmts ] }
  GoFor label inner ->
    let r = rewriteStmts state inner
    in { state: r.state, stmts: [ GoFor label r.stmts ] }
  GoForRange header inner ->
    let r = rewriteStmts state inner
    in { state: r.state, stmts: [ GoForRange header r.stmts ] }
  GoIfElse cond yes no ->
    let
      ry = rewriteStmts state yes
      rn = rewriteStmts ry.state no
    in
      { state: rn.state, stmts: [ GoIfElse cond ry.stmts rn.stmts ] }
  other ->
    { state, stmts: [ other ] }

rewriteRhs :: SlabState -> GoExpr -> { state :: SlabState, stmts :: Array GoExpr, expr :: GoExpr }
rewriteRhs state rhs = case rhs of
  GoCall (GoFuncBlock [] body retType) [] ->
    let rb = rewriteStmts state body
    in { state: rb.state, stmts: [], expr: GoCall (GoFuncBlock [] rb.stmts retType) [] }
  GoCall (GoFuncLit [] body retExpr retType) [] ->
    let
      rb = rewriteStmts state body
      rr = case extractExpr rb.state retExpr of
        Just r | not (Array.null r.stmts) -> r
        _ -> { state: rb.state, stmts: [], expr: retExpr }
    in
      { state: rr.state
      , stmts: []
      , expr: GoCall (GoFuncLit [] (rb.stmts <> rr.stmts) rr.expr retType) []
      }
  GoCall fn [ GoCall (GoFuncBlock [] body retType) [] ] | isPureCallee fn ->
    let rb = rewriteStmts state body
    in { state: rb.state, stmts: [], expr: GoCall fn [ GoCall (GoFuncBlock [] rb.stmts retType) [] ] }
  GoCall fn [ GoCall (GoFuncLit [] body retExpr retType) [] ] | isPureCallee fn ->
    let
      rb = rewriteStmts state body
      rr = case extractExpr rb.state retExpr of
        Just r | not (Array.null r.stmts) -> r
        _ -> { state: rb.state, stmts: [], expr: retExpr }
    in
      { state: rr.state
      , stmts: []
      , expr: GoCall fn [ GoCall (GoFuncLit [] (rb.stmts <> rr.stmts) rr.expr retType) [] ]
      }
  GoCall fn args | isPureCallee fn && Array.any (hasExtractableConstructor (not state.pointerMode)) args ->
    case extractCallArgs state fn args of
      Just r -> r
      Nothing -> { state, stmts: [], expr: rhs }
  _ | hasExtractableConstructor (not state.pointerMode) rhs ->
    case extractExpr state rhs of
      Just r -> r
      Nothing -> { state, stmts: [], expr: rhs }
  _ ->
    { state, stmts: [], expr: rhs }

isPureCallee :: GoExpr -> Boolean
isPureCallee = case _ of
  GoVar _ -> true
  GoRef _ -> true
  GoSelector (GoVar _) _ -> true
  GoSelector (GoRef _) _ -> true
  GoRaw _ -> true
  _ -> false

extractCallArgs :: SlabState -> GoExpr -> Array GoExpr -> Maybe { state :: SlabState, stmts :: Array GoExpr, expr :: GoExpr }
extractCallArgs state fn args = do
  extracted <- extractSeq state args
  Just { state: extracted.state, stmts: extracted.stmts, expr: GoCall fn extracted.exprs }

extractSeq :: SlabState -> Array GoExpr -> Maybe { state :: SlabState, stmts :: Array GoExpr, exprs :: Array GoExpr }
extractSeq state exprs = do
  res <- foldl
    (\mbAcc expr -> do
      acc <- mbAcc
      if acc.sawEffectful then
        case extractInPlace acc.state expr of
          Just r ->
            Just { state: r.state, stmts: acc.stmts, exprs: Array.snoc acc.exprs r.expr, sawEffectful: true }
          Nothing ->
            Just { state: acc.state, stmts: acc.stmts, exprs: Array.snoc acc.exprs expr, sawEffectful: true }
      else do
        r <- extractExpr acc.state expr
        let eff = not (isEffectFree r.expr)
        Just { state: r.state, stmts: acc.stmts <> r.stmts, exprs: Array.snoc acc.exprs r.expr, sawEffectful: eff }
    )
    (Just { state, stmts: [], exprs: [], sawEffectful: false })
    exprs
  Just { state: res.state, stmts: res.stmts, exprs: res.exprs }

-- Extract constructors without hoisting statements ahead of an earlier
-- possibly-effectful sibling expression. Synchronous zero-arg IIFEs and
-- typed record literals/updates keep slab allocations inside their own
-- immediately-invoked body, preserving exact left-to-right evaluation order.
extractInPlace :: SlabState -> GoExpr -> Maybe { state :: SlabState, expr :: GoExpr }
extractInPlace state = case _ of
  GoCall (GoFuncBlock [] body retType) [] ->
    let rb = rewriteStmts state body
    in Just { state: rb.state, expr: GoCall (GoFuncBlock [] rb.stmts retType) [] }
  GoCall (GoFuncLit [] body retExpr retType) [] ->
    let
      rb = rewriteStmts state body
      rr = case extractExpr rb.state retExpr of
        Just r | not (Array.null r.stmts) -> r
        _ -> { state: rb.state, stmts: [], expr: retExpr }
    in
      Just { state: rr.state, expr: GoCall (GoFuncLit [] (rb.stmts <> rr.stmts) rr.expr retType) [] }
  expr@(GoRecordUpdateNative ty _ _) | hasExtractableConstructor (not state.pointerMode) expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ty) [] }
  expr@(GoRecordDict ty@(TypeRecord _) _) | hasExtractableConstructor (not state.pointerMode) expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ty) [] }
  expr@(GoBoxStructPointer _ _) | hasExtractableConstructor (not state.pointerMode) expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr TypeValue) [] }
  expr@(GoConstructor _ structName typeArgs _) | hasExtractableConstructor (not state.pointerMode) expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      let ptrTy = TypeInterface ("*" <> structTypeName structName.name typeArgs)
      in Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ptrTy) [] }
  expr@(GoStructValue name fields _) | hasExtractableConstructor (not state.pointerMode) expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr (TypeStructValue name fields)) [] }
  GoCall fn args | not state.pointerMode && isPureCallee fn && Array.any (hasExtractableConstructor true) args ->
    let
      step acc arg = case extractInPlace acc.state arg of
        Just r -> { state: r.state, args: Array.snoc acc.args r.expr, changed: true }
        Nothing -> { state: acc.state, args: Array.snoc acc.args arg, changed: acc.changed }
      res = foldl step { state, args: [], changed: false } args
    in if res.changed then Just { state: res.state, expr: GoCall fn res.args } else Nothing
  _ -> Nothing

-- Extract nested constructor trees (including GoBoxStructPointer, records,
-- native record updates, struct values, and synchronous IIFEs) left-to-right
-- into geometric slab allocations while preserving exact evaluation order.
-- Bail out (Nothing) if any sub-expression hides a constructor inside an
-- unsupported control/closure wrapper.
hasExtractableConstructor :: Boolean -> GoExpr -> Boolean
hasExtractableConstructor allowCall = go
  where
  go = case _ of
    GoConstructor _ _ _ args -> not (Array.null args)
    GoBoxStructPointer _ inner -> go inner
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateNative _ orig updates ->
      go orig || Array.any (go <<< snd) updates
    GoRecordUpdateDict orig props ->
      go orig || Array.any (go <<< snd) props
    GoConstructorDict _ args -> Array.any go args
    GoCall (GoFuncBlock [] body _) [] -> Array.any containsConstructor body
    GoCall (GoFuncLit [] body retExpr _) [] -> Array.any containsConstructor body || containsConstructor retExpr
    GoCall fn args | allowCall && isPureCallee fn -> Array.any go args
    _ -> false

extractExpr :: SlabState -> GoExpr -> Maybe { state :: SlabState, stmts :: Array GoExpr, expr :: GoExpr }
extractExpr state = case _ of
  GoConstructor tag structName typeArgs args | not (Array.null args) -> do
    extracted <- extractSeq state args
    let allocated = emitSlabAlloc extracted.state (tag /= "") structName.name typeArgs extracted.exprs
    Just
      { state: allocated.state
      , stmts: extracted.stmts <> allocated.stmts
      , expr: GoVar allocated.ptrVar
      }
  GoBoxStructPointer hash inner | hasExtractableConstructor (not state.pointerMode) inner -> do
    r <- extractExpr state inner
    Just { state: r.state, stmts: r.stmts, expr: GoBoxStructPointer hash r.expr }
  GoStructValue name typeArgs args | Array.any (hasExtractableConstructor (not state.pointerMode)) args -> do
    extracted <- extractSeq state args
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoStructValue name typeArgs extracted.exprs }
  GoRecordDict ty props | Array.any (hasExtractableConstructor (not state.pointerMode) <<< snd) props -> do
    extracted <- extractSeq state (map snd props)
    let newProps = Array.zipWith (\(Tuple k _) e -> Tuple k e) props extracted.exprs
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordDict ty newProps }
  GoRecordUpdateNative ty orig updates | hasExtractableConstructor (not state.pointerMode) orig || Array.any (hasExtractableConstructor (not state.pointerMode) <<< snd) updates -> do
    extracted <- extractSeq state (Array.cons orig (map snd updates))
    case Array.uncons extracted.exprs of
      Just { head: newOrig, tail: newVals } ->
        let newUpdates = Array.zipWith (\(Tuple k _) e -> Tuple k e) updates newVals
        in Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordUpdateNative ty newOrig newUpdates }
      Nothing -> Nothing
  GoRecordUpdateDict orig props | hasExtractableConstructor (not state.pointerMode) orig || Array.any (hasExtractableConstructor (not state.pointerMode) <<< snd) props -> do
    extracted <- extractSeq state (Array.cons orig (map snd props))
    case Array.uncons extracted.exprs of
      Just { head: newOrig, tail: newVals } ->
        let newProps = Array.zipWith (\(Tuple k _) e -> Tuple k e) props newVals
        in Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordUpdateDict newOrig newProps }
      Nothing -> Nothing
  GoConstructorDict tag args | Array.any (hasExtractableConstructor (not state.pointerMode)) args -> do
    extracted <- extractSeq state args
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoConstructorDict tag extracted.exprs }
  GoCall fn args | not state.pointerMode && isPureCallee fn && Array.any (hasExtractableConstructor true) args ->
    extractCallArgs state fn args
  GoCall (GoFuncBlock [] body retType) [] ->
    let rb = rewriteStmts state body
    in Just { state: rb.state, stmts: [], expr: GoCall (GoFuncBlock [] rb.stmts retType) [] }
  GoCall (GoFuncLit [] body retExpr retType) [] ->
    let
      rb = rewriteStmts state body
      rr = case extractExpr rb.state retExpr of
        Just r | not (Array.null r.stmts) -> r
        _ -> { state: rb.state, stmts: [], expr: retExpr }
    in
      Just { state: rr.state, stmts: [], expr: GoCall (GoFuncLit [] (rb.stmts <> rr.stmts) rr.expr retType) [] }
  other ->
    if containsConstructor other then Nothing
    else Just { state, stmts: [], expr: other }

isEffectFree :: GoExpr -> Boolean
isEffectFree = case _ of
  GoVar _ -> true
  GoRef _ -> true
  GoInt _ -> true
  GoString _ -> true
  GoRecordAccess e _ -> isEffectFree e
  GoRecordFieldAccess e _ -> isEffectFree e
  GoSelector e _ -> isEffectFree e
  GoConstructorAccess e _ _ _ _ -> isEffectFree e
  GoBoxStructPointer _ e -> isEffectFree e
  GoBinOp op l r -> op /= "/" && op /= "%" && isEffectFree l && isEffectFree r
  GoPrefixOp _ e -> isEffectFree e
  GoStructValue _ _ args -> Array.all isEffectFree args
  GoRecordDict (TypeRecord _) props -> Array.all (isEffectFree <<< snd) props
  GoRecordUpdateNative _ orig updates -> isEffectFree orig && Array.all (isEffectFree <<< snd) updates
  GoCall (GoVar fn) [ arg ] | fn == "int64" || fn == "int32" || fn == "uint32" || fn == "uint64" || fn == "float64" || fn == "int" ->
    isEffectFree arg
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
    isPureRuntimeOp fn && Array.all isEffectFree args
  GoCall (GoRef (SymbolReference sym)) [] ->
    sym.name == "Get_Data_Unit_unit"
  GoRaw { text } ->
    text == "gopurs_runtime.Value{}" || text == "nil" || text == "true" || text == "false"
  _ -> false
  where
  isPureRuntimeOp = case _ of
    "Int" -> true
    "Float" -> true
    "Bool" -> true
    "Str" -> true
    "IntAdd" -> true
    "IntSub" -> true
    "IntMul" -> true
    "IntNeg" -> true
    "FloatAdd" -> true
    "FloatSub" -> true
    "FloatMul" -> true
    "FloatNeg" -> true
    _ -> false

emitSlabAlloc :: SlabState -> Boolean -> String -> Array GoType -> Array GoExpr -> { state :: SlabState, stmts :: Array GoExpr, ptrVar :: String }
emitSlabAlloc state hasRc structName typeArgs args =
  let
    typeStr = structTypeName structName typeArgs
    Tuple slabIdx state1 = case Map.lookup typeStr state.slabs of
      Just idx -> Tuple idx state
      Nothing ->
        let
          idx = Map.size state.slabs
          initSlabVar = "__slab_" <> show idx
          initIdxVar = "__slab_idx_" <> show idx
          initCapVar = "__slab_cap_" <> show idx
          decls = if state.pointerMode then [] else
            [ rawGo ("var " <> initSlabVar <> " []" <> typeStr)
            , rawGo ("var " <> initIdxVar <> " int")
            , rawGo (initCapVar <> " := 1")
            ]
        in
          Tuple idx (state
            { slabs = Map.insert typeStr idx state.slabs
            , slabTypes = Array.snoc state.slabTypes typeStr
            , decls = state.decls <> decls
            })
    slabVar = if state1.pointerMode then "__rslab.S" <> show slabIdx else "__slab_" <> show slabIdx
    idxVar = if state1.pointerMode then "__rslab.I" <> show slabIdx else "__slab_idx_" <> show slabIdx
    capVar = if state1.pointerMode then "__rslab.C" <> show slabIdx else "__slab_cap_" <> show slabIdx
    ptrVar = "__slab_ptr_" <> show state1.nextPtr
    state2 = state1 { nextPtr = state1.nextPtr + 1 }
    allocStmt = GoIfElse
      (GoBinOp "<" (GoVar idxVar) (GoCall (GoVar "len") [ GoVar slabVar ]))
      [ rawGo (ptrVar <> " = &" <> slabVar <> "[" <> idxVar <> "]")
      , rawGo (idxVar <> "++")
      ]
      [ GoIfElse
          (GoBinOp "==" (GoVar capVar) (GoInt 1))
          [ rawGo (ptrVar <> " = new(" <> typeStr <> ")")
          , rawGo (capVar <> " = 4")
          ]
          [ rawGo (slabVar <> " = make([]" <> typeStr <> ", " <> capVar <> ")")
          , rawGo (ptrVar <> " = &" <> slabVar <> "[0]")
          , rawGo (idxVar <> " = 1")
          , rawGo ("if " <> capVar <> " < 4096 { " <> capVar <> " <<= 1 }")
          ]
      ]
    rcStmts = if hasRc then [ rawGo (ptrVar <> ".Rc = 1") ] else []
    fieldSets = Array.mapWithIndex (\i arg -> GoMutate (ptrVar <> ".V" <> show i) arg) args
    stmts =
      [ rawGo ("var " <> ptrVar <> " *" <> typeStr)
      , allocStmt
      ]
      <> rcStmts
      <> fieldSets
  in
    { state: state2, stmts, ptrVar }

containsConstructor :: GoExpr -> Boolean
containsConstructor = case _ of
  GoConstructor _ _ _ _ -> true
  GoCall f args -> containsConstructor f || Array.any containsConstructor args
  GoSelector e _ -> containsConstructor e
  GoBlock stmts -> Array.any containsConstructor stmts
  GoReturn e -> containsConstructor e
  GoAssign _ e -> containsConstructor e
  GoMutate _ e -> containsConstructor e
  GoBinOp _ l r -> containsConstructor l || containsConstructor r
  GoPrefixOp _ e -> containsConstructor e
  GoIndex e i -> containsConstructor e || containsConstructor i
  GoTypeAssertion e _ -> containsConstructor e
  GoBoxStructPointer _ e -> containsConstructor e
  GoBoxIntArray e -> containsConstructor e
  GoUnboxIntArray e -> containsConstructor e
  GoFreshFilterArray e -> containsConstructor e
  GoIfElse c y n -> containsConstructor c || Array.any containsConstructor y || Array.any containsConstructor n
  GoBranch bs d -> Array.any (\(Tuple c v) -> containsConstructor c || containsConstructor v) bs || containsConstructor d
  GoStructValue _ _ args -> Array.any containsConstructor args
  GoConstructorAccess e _ _ _ _ -> containsConstructor e
  GoConstructorDict _ args -> Array.any containsConstructor args
  GoRecordDict _ props -> Array.any (containsConstructor <<< snd) props
  GoRecordUpdateDict orig props -> containsConstructor orig || Array.any (containsConstructor <<< snd) props
  GoRecordUpdateStatic orig _ updates fallback ->
    containsConstructor orig || Array.any (containsConstructor <<< snd) updates || Array.any (containsConstructor <<< snd) fallback
  GoRecordUpdateNative _ orig updates -> containsConstructor orig || Array.any (containsConstructor <<< snd) updates
  GoRecordAccess e _ -> containsConstructor e
  GoStructAccess e _ -> containsConstructor e
  GoRecordFieldAccess e _ -> containsConstructor e
  GoRecordAccessStatic e _ _ -> containsConstructor e
  GoFuncBlock _ body _ -> Array.any containsConstructor body
  GoFuncLit _ body ret _ -> Array.any containsConstructor body || containsConstructor ret
  GoIIFE _ binding body -> containsConstructor binding || containsConstructor body
  GoFor _ body -> Array.any containsConstructor body
  GoForRange _ body -> Array.any containsConstructor body
  _ -> false

emitSliceSlabAlloc :: SlabState -> String -> String -> GoExpr -> { state :: SlabState, stmts :: Array GoExpr }
emitSliceSlabAlloc state target elemTyStr lenExpr =
  let
    Tuple idx state1 = case Map.lookup elemTyStr state.sliceSlabs of
      Just i -> Tuple i state
      Nothing ->
        let i = Map.size state.sliceSlabs
        in Tuple i (state
             { sliceSlabs = Map.insert elemTyStr i state.sliceSlabs
             , sliceSlabTypes = Array.snoc state.sliceSlabTypes elemTyStr
             })
    slVar = "__rslab.Sl" <> show idx
    sliVar = "__rslab.Sli" <> show idx
    slcVar = "__rslab.Slc" <> show idx
    lenVar = "__sl_n_" <> show state1.nextPtr
    state2 = state1 { nextPtr = state1.nextPtr + 1 }
    stmts =
      [ rawGo (target <> " := []" <> elemTyStr <> "{}")
      , GoAssign lenVar lenExpr
      , GoIfElse (GoBinOp ">" (GoVar lenVar) (GoInt 0))
          [ GoIfElse (GoBinOp "<=" (GoVar lenVar) (GoInt 64))
              [ GoIfElse (rawGo (sliVar <> " + " <> lenVar <> " > len(" <> slVar <> ")"))
                  [ rawGo ("if " <> slcVar <> " < " <> lenVar <> " { " <> slcVar <> " = " <> lenVar <> " }")
                  , rawGo (slVar <> " = make([]" <> elemTyStr <> ", " <> slcVar <> ")")
                  , rawGo (sliVar <> " = 0")
                  , rawGo ("if " <> slcVar <> " < 4096 { " <> slcVar <> " <<= 1 }")
                  ]
                  []
              , rawGo (target <> " = " <> slVar <> "[" <> sliVar <> " : " <> sliVar <> "+" <> lenVar <> " : " <> sliVar <> "+" <> lenVar <> "]")
              , rawGo (sliVar <> " += " <> lenVar)
              ]
              [ rawGo (target <> " = make([]" <> elemTyStr <> ", " <> lenVar <> ")") ]
          ]
          []
      ]
  in
    { state: state2, stmts }

type HoistCtx =
  { entries :: Map String RslabEntry
  , pureFns :: Set String
  , readOnlyScalarFns :: Set String
  }

-- | Hoist stack-allocated `__rslab` buffers outside synchronous `GoFor` and
-- | `GoForRange` loops that directly call module-level `rslab` entry wrappers.
-- | Amortizes geometric slab growth across loop iterations while keeping
-- | escaping closures isolated (each loop inside an escaping closure hoists
-- | its own slab buffer). When iteration-local escape analysis proves that
-- | pointers allocated from a hoisted slab never outlive the loop iteration,
-- | resets the slab bump indices at the start of each iteration to reuse the
-- | warmed backing buffers in O(1) with zero per-iteration heap growth.
hoistRslabInDecl :: HoistCtx -> GoDecl -> GoDecl
hoistRslabInDecl ctx = case _ of
  GoFunctionDecl fn ->
    let r = hoistExpr ctx 0 fn.body
    in GoFunctionDecl (fn { body = r.expr })
  GoCachedValue binding ->
    let r = hoistExpr ctx 0 binding.expression
    in GoCachedValue (binding { expression = r.expr })
  other -> other

type HoistLoopState =
  { nextId :: Int
  , byType :: Map String String
  , order :: Array { varName :: String, info :: RslabEntry }
  }

hoistExpr :: HoistCtx -> Int -> GoExpr -> { nextId :: Int, expr :: GoExpr }
hoistExpr ctx nextId0 expr = case expr of
  GoFor label body ->
    hoistLoop ctx nextId0 (\b -> GoFor label b) body
  GoForRange header body ->
    hoistLoop ctx nextId0 (\b -> GoForRange header b) body
  GoBlock stmts ->
    let r = hoistExprs ctx nextId0 stmts
    in { nextId: r.nextId, expr: GoBlock r.exprs }
  GoIfElse c y n ->
    let
      rc = hoistExpr ctx nextId0 c
      ry = hoistExprs ctx rc.nextId y
      rn = hoistExprs ctx ry.nextId n
    in { nextId: rn.nextId, expr: GoIfElse rc.expr ry.exprs rn.exprs }
  GoReturn e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoReturn r.expr }
  GoAssign k e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoAssign k r.expr }
  GoMutate k e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoMutate k r.expr }
  GoCall fn args ->
    let
      rf = hoistExpr ctx nextId0 fn
      ra = hoistExprs ctx rf.nextId args
    in { nextId: ra.nextId, expr: GoCall rf.expr ra.exprs }
  GoTypeApply fn tys ->
    let r = hoistExpr ctx nextId0 fn
    in { nextId: r.nextId, expr: GoTypeApply r.expr tys }
  GoSelector e f ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoSelector r.expr f }
  GoFuncBlock ps body rt ->
    let r = hoistExprs ctx nextId0 body
    in { nextId: r.nextId, expr: GoFuncBlock ps r.exprs rt }
  GoFuncLit ps body ret rt ->
    let
      rb = hoistExprs ctx nextId0 body
      rr = hoistExpr ctx rb.nextId ret
    in { nextId: rr.nextId, expr: GoFuncLit ps rb.exprs rr.expr rt }
  GoConstructor tag sym tys args ->
    let r = hoistExprs ctx nextId0 args
    in { nextId: r.nextId, expr: GoConstructor tag sym tys r.exprs }
  GoConstructorDict tag args ->
    let r = hoistExprs ctx nextId0 args
    in { nextId: r.nextId, expr: GoConstructorDict tag r.exprs }
  GoConstructorAccess e sym tys i b ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoConstructorAccess r.expr sym tys i b }
  GoBoxStructPointer h e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoBoxStructPointer h r.expr }
  GoBoxIntArray e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoBoxIntArray r.expr }
  GoUnboxIntArray e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoUnboxIntArray r.expr }
  GoFreshFilterArray e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoFreshFilterArray r.expr }
  GoStructValue n tys args ->
    let r = hoistExprs ctx nextId0 args
    in { nextId: r.nextId, expr: GoStructValue n tys r.exprs }
  GoRecordDict ty props ->
    let r = hoistPropsStr ctx nextId0 props
    in { nextId: r.nextId, expr: GoRecordDict ty r.props }
  GoRecordUpdateNative ty orig props ->
    let
      ro = hoistExpr ctx nextId0 orig
      rp = hoistPropsStr ctx ro.nextId props
    in { nextId: rp.nextId, expr: GoRecordUpdateNative ty ro.expr rp.props }
  GoRecordUpdateDict orig props ->
    let
      ro = hoistExpr ctx nextId0 orig
      rp = hoistPropsStr ctx ro.nextId props
    in { nextId: rp.nextId, expr: GoRecordUpdateDict ro.expr rp.props }
  GoRecordUpdateStatic orig sz u1 u2 ->
    let
      ro = hoistExpr ctx nextId0 orig
      ru1 = hoistPropsInt ctx ro.nextId u1
      ru2 = hoistPropsStr ctx ru1.nextId u2
    in { nextId: ru2.nextId, expr: GoRecordUpdateStatic ro.expr sz ru1.props ru2.props }
  GoRecordAccess e f ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoRecordAccess r.expr f }
  GoStructAccess e f ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoStructAccess r.expr f }
  GoRecordFieldAccess e f ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoRecordFieldAccess r.expr f }
  GoRecordAccessStatic e sz idx ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoRecordAccessStatic r.expr sz idx }
  GoBinOp op l r ->
    let
      rl = hoistExpr ctx nextId0 l
      rr = hoistExpr ctx rl.nextId r
    in { nextId: rr.nextId, expr: GoBinOp op rl.expr rr.expr }
  GoPrefixOp op e ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoPrefixOp op r.expr }
  GoTypeAssertion e ty ->
    let r = hoistExpr ctx nextId0 e
    in { nextId: r.nextId, expr: GoTypeAssertion r.expr ty }
  GoIndex e i ->
    let
      re = hoistExpr ctx nextId0 e
      ri = hoistExpr ctx re.nextId i
    in { nextId: ri.nextId, expr: GoIndex re.expr ri.expr }
  GoIIFE k b body ->
    let
      rb = hoistExpr ctx nextId0 b
      rbody = hoistExpr ctx rb.nextId body
    in { nextId: rbody.nextId, expr: GoIIFE k rb.expr rbody.expr }
  GoLetRec binds body ->
    let
      rb = hoistPropsStr ctx nextId0 binds
      rbody = hoistExpr ctx rb.nextId body
    in { nextId: rbody.nextId, expr: GoLetRec rb.props rbody.expr }
  GoBranch bs d ->
    let
      step acc (Tuple c v) =
        let
          rc = hoistExpr ctx acc.nextId c
          rv = hoistExpr ctx rc.nextId v
        in { nextId: rv.nextId, items: Array.snoc acc.items (Tuple rc.expr rv.expr) }
      rbs = foldl step { nextId: nextId0, items: [] } bs
      rd = hoistExpr ctx rbs.nextId d
    in { nextId: rd.nextId, expr: GoBranch rbs.items rd.expr }
  other ->
    { nextId: nextId0, expr: other }

hoistExprs :: HoistCtx -> Int -> Array GoExpr -> { nextId :: Int, exprs :: Array GoExpr }
hoistExprs ctx nextId0 = foldl
  (\acc e ->
    let r = hoistExpr ctx acc.nextId e
    in { nextId: r.nextId, exprs: Array.snoc acc.exprs r.expr })
  { nextId: nextId0, exprs: [] }

hoistPropsStr :: HoistCtx -> Int -> Array (Tuple String GoExpr) -> { nextId :: Int, props :: Array (Tuple String GoExpr) }
hoistPropsStr ctx nextId0 = foldl
  (\acc (Tuple k v) ->
    let r = hoistExpr ctx acc.nextId v
    in { nextId: r.nextId, props: Array.snoc acc.props (Tuple k r.expr) })
  { nextId: nextId0, props: [] }

hoistPropsInt :: HoistCtx -> Int -> Array (Tuple Int GoExpr) -> { nextId :: Int, props :: Array (Tuple Int GoExpr) }
hoistPropsInt ctx nextId0 = foldl
  (\acc (Tuple k v) ->
    let r = hoistExpr ctx acc.nextId v
    in { nextId: r.nextId, props: Array.snoc acc.props (Tuple k r.expr) })
  { nextId: nextId0, props: [] }

hoistLoop :: HoistCtx -> Int -> (Array GoExpr -> GoExpr) -> Array GoExpr -> { nextId :: Int, expr :: GoExpr }
hoistLoop ctx nextId0 mkLoop body =
  let
    st0 = { nextId: nextId0, byType: Map.empty, order: [] }
    res = rewriteSyncStmts ctx st0 body
  in
    if Array.null res.st.order then
      { nextId: res.st.nextId, expr: mkLoop res.stmts }
    else
      let
        decls = map (\h -> rawGo (h.varName <> " := " <> h.info.structTypeStr <> "{" <> h.info.hoistInit <> "}")) res.st.order
        resetStmts = Array.concatMap
          (\h ->
            if h.info.allowReset && canResetHoistedRslab ctx.pureFns ctx.readOnlyScalarFns h.varName res.stmts then
              (if h.info.numStructSlabs > 0 then
                map (\i -> rawGo (h.varName <> ".I" <> show i <> " = 0")) (Array.range 0 (h.info.numStructSlabs - 1))
              else [])
              <> (if h.info.numSliceSlabs > 0 then
                map (\i -> rawGo (h.varName <> ".Sli" <> show i <> " = 0")) (Array.range 0 (h.info.numSliceSlabs - 1))
              else [])
            else [])
          res.st.order
      in
        { nextId: res.st.nextId, expr: GoBlock (decls <> [ mkLoop (resetStmts <> res.stmts) ]) }

rewriteSyncStmts :: HoistCtx -> HoistLoopState -> Array GoExpr -> { st :: HoistLoopState, stmts :: Array GoExpr }
rewriteSyncStmts ctx st0 = foldl
  (\acc s ->
    let r = rewriteSyncExpr ctx acc.st s
    in { st: r.st, stmts: Array.snoc acc.stmts r.expr })
  { st: st0, stmts: [] }

rewriteSyncPropsStr :: HoistCtx -> HoistLoopState -> Array (Tuple String GoExpr) -> { st :: HoistLoopState, props :: Array (Tuple String GoExpr) }
rewriteSyncPropsStr ctx st0 = foldl
  (\acc (Tuple k v) ->
    let r = rewriteSyncExpr ctx acc.st v
    in { st: r.st, props: Array.snoc acc.props (Tuple k r.expr) })
  { st: st0, props: [] }

rewriteSyncPropsInt :: HoistCtx -> HoistLoopState -> Array (Tuple Int GoExpr) -> { st :: HoistLoopState, props :: Array (Tuple Int GoExpr) }
rewriteSyncPropsInt ctx st0 = foldl
  (\acc (Tuple k v) ->
    let r = rewriteSyncExpr ctx acc.st v
    in { st: r.st, props: Array.snoc acc.props (Tuple k r.expr) })
  { st: st0, props: [] }

allocHoistedVar :: HoistLoopState -> RslabEntry -> { st :: HoistLoopState, varName :: String }
allocHoistedVar st info = case Map.lookup info.structTypeStr st.byType of
  Just varName -> { st, varName }
  Nothing ->
    let
      varName = "__rslab_h_" <> show st.nextId
      st1 =
        { nextId: st.nextId + 1
        , byType: Map.insert info.structTypeStr varName st.byType
        , order: Array.snoc st.order { varName, info }
        }
    in { st: st1, varName }

rewriteSyncExpr :: HoistCtx -> HoistLoopState -> GoExpr -> { st :: HoistLoopState, expr :: GoExpr }
rewriteSyncExpr ctx st0 expr = case expr of
  GoCall (GoRef (SymbolReference sym)) args
    | Just info <- Map.lookup sym.name ctx.entries
    , Array.length args == info.arity
    , droppedArgsEffectFree info.liveMask args ->
        let
          ra = rewriteSyncStmts ctx st0 (filterByMask info.liveMask args)
          alloc = allocHoistedVar ra.st info
        in
          { st: alloc.st
          , expr: GoCall (GoRef (SymbolReference info.rslabSym)) (Array.snoc ra.stmts (rawGo ("&" <> alloc.varName)))
          }
  GoCall (GoFuncBlock [] body rt) [] ->
    let rb = rewriteSyncStmts ctx st0 body
    in { st: rb.st, expr: GoCall (GoFuncBlock [] rb.stmts rt) [] }
  GoCall (GoFuncLit [] body ret rt) [] ->
    let
      rb = rewriteSyncStmts ctx st0 body
      rr = rewriteSyncExpr ctx rb.st ret
    in { st: rr.st, expr: GoCall (GoFuncLit [] rb.stmts rr.expr rt) [] }
  -- Escaping closures: never share the outer loop's slab; optimize inner loops independently.
  GoFuncBlock ps body rt ->
    let r = hoistExprs ctx st0.nextId body
    in { st: st0 { nextId = r.nextId }, expr: GoFuncBlock ps r.exprs rt }
  GoFuncLit ps body ret rt ->
    let
      rb = hoistExprs ctx st0.nextId body
      rr = hoistExpr ctx rb.nextId ret
    in { st: st0 { nextId = rr.nextId }, expr: GoFuncLit ps rb.exprs rr.expr rt }
  GoLetRec binds body ->
    let
      rb = hoistPropsStr ctx st0.nextId binds
      rbody = rewriteSyncExpr ctx (st0 { nextId = rb.nextId }) body
    in { st: rbody.st, expr: GoLetRec rb.props rbody.expr }
  GoCall fn args ->
    let
      rf = rewriteSyncExpr ctx st0 fn
      ra = rewriteSyncStmts ctx rf.st args
    in { st: ra.st, expr: GoCall rf.expr ra.stmts }
  GoTypeApply fn tys ->
    let r = rewriteSyncExpr ctx st0 fn
    in { st: r.st, expr: GoTypeApply r.expr tys }
  GoSelector e f ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoSelector r.expr f }
  GoBlock stmts ->
    let r = rewriteSyncStmts ctx st0 stmts
    in { st: r.st, expr: GoBlock r.stmts }
  GoFor label inner ->
    let r = rewriteSyncStmts ctx st0 inner
    in { st: r.st, expr: GoFor label r.stmts }
  GoForRange header inner ->
    let r = rewriteSyncStmts ctx st0 inner
    in { st: r.st, expr: GoForRange header r.stmts }
  GoIfElse c y n ->
    let
      rc = rewriteSyncExpr ctx st0 c
      ry = rewriteSyncStmts ctx rc.st y
      rn = rewriteSyncStmts ctx ry.st n
    in { st: rn.st, expr: GoIfElse rc.expr ry.stmts rn.stmts }
  GoReturn e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoReturn r.expr }
  GoAssign k e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoAssign k r.expr }
  GoMutate k e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoMutate k r.expr }
  GoConstructor tag sym tys args ->
    let r = rewriteSyncStmts ctx st0 args
    in { st: r.st, expr: GoConstructor tag sym tys r.stmts }
  GoConstructorDict tag args ->
    let r = rewriteSyncStmts ctx st0 args
    in { st: r.st, expr: GoConstructorDict tag r.stmts }
  GoConstructorAccess e sym tys i b ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoConstructorAccess r.expr sym tys i b }
  GoBoxStructPointer h e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoBoxStructPointer h r.expr }
  GoBoxIntArray e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoBoxIntArray r.expr }
  GoUnboxIntArray e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoUnboxIntArray r.expr }
  GoFreshFilterArray e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoFreshFilterArray r.expr }
  GoStructValue n tys args ->
    let r = rewriteSyncStmts ctx st0 args
    in { st: r.st, expr: GoStructValue n tys r.stmts }
  GoRecordDict ty props ->
    let r = rewriteSyncPropsStr ctx st0 props
    in { st: r.st, expr: GoRecordDict ty r.props }
  GoRecordUpdateNative ty orig props ->
    let
      ro = rewriteSyncExpr ctx st0 orig
      rp = rewriteSyncPropsStr ctx ro.st props
    in { st: rp.st, expr: GoRecordUpdateNative ty ro.expr rp.props }
  GoRecordUpdateDict orig props ->
    let
      ro = rewriteSyncExpr ctx st0 orig
      rp = rewriteSyncPropsStr ctx ro.st props
    in { st: rp.st, expr: GoRecordUpdateDict ro.expr rp.props }
  GoRecordUpdateStatic orig sz u1 u2 ->
    let
      ro = rewriteSyncExpr ctx st0 orig
      ru1 = rewriteSyncPropsInt ctx ro.st u1
      ru2 = rewriteSyncPropsStr ctx ru1.st u2
    in { st: ru2.st, expr: GoRecordUpdateStatic ro.expr sz ru1.props ru2.props }
  GoRecordAccess e f ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoRecordAccess r.expr f }
  GoStructAccess e f ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoStructAccess r.expr f }
  GoRecordFieldAccess e f ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoRecordFieldAccess r.expr f }
  GoRecordAccessStatic e sz idx ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoRecordAccessStatic r.expr sz idx }
  GoBinOp op l r ->
    let
      rl = rewriteSyncExpr ctx st0 l
      rr = rewriteSyncExpr ctx rl.st r
    in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
  GoPrefixOp op e ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoPrefixOp op r.expr }
  GoTypeAssertion e ty ->
    let r = rewriteSyncExpr ctx st0 e
    in { st: r.st, expr: GoTypeAssertion r.expr ty }
  GoIndex e i ->
    let
      re = rewriteSyncExpr ctx st0 e
      ri = rewriteSyncExpr ctx re.st i
    in { st: ri.st, expr: GoIndex re.expr ri.expr }
  GoIIFE k b body ->
    let
      rb = rewriteSyncExpr ctx st0 b
      rbody = rewriteSyncExpr ctx rb.st body
    in { st: rbody.st, expr: GoIIFE k rb.expr rbody.expr }
  GoBranch bs d ->
    let
      step acc (Tuple c v) =
        let
          rc = rewriteSyncExpr ctx acc.st c
          rv = rewriteSyncExpr ctx rc.st v
        in { st: rv.st, items: Array.snoc acc.items (Tuple rc.expr rv.expr) }
      rbs = foldl step { st: st0, items: [] } bs
      rd = rewriteSyncExpr ctx rbs.st d
    in { st: rd.st, expr: GoBranch rbs.items rd.expr }
  other ->
    { st: st0, expr: other }

filterByMask :: forall a. Array Boolean -> Array a -> Array a
filterByMask mask xs =
  Array.mapMaybe (\(Tuple keep x) -> if keep then Just x else Nothing) (Array.zip mask xs)

droppedArgsEffectFree :: Array Boolean -> Array GoExpr -> Boolean
droppedArgsEffectFree mask args =
  Array.all (\(Tuple keep arg) -> keep || isEffectFree arg) (Array.zip mask args)

collectNonEffectFreeCallArgs
  :: Map String (Array Boolean)
  -> Map String (Array Boolean)
  -> GroupFn
  -> Map String (Array Boolean)
collectNonEffectFreeCallArgs _ liveMap fn = go liveMap fn.body
  where
  goMany :: Map String (Array Boolean) -> Array GoExpr -> Map String (Array Boolean)
  goMany acc xs = foldl go acc xs

  goPropsStr :: Map String (Array Boolean) -> Array (Tuple String GoExpr) -> Map String (Array Boolean)
  goPropsStr acc ps = foldl (\m (Tuple _ v) -> go m v) acc ps

  goPropsInt :: Map String (Array Boolean) -> Array (Tuple Int GoExpr) -> Map String (Array Boolean)
  goPropsInt acc ps = foldl (\m (Tuple _ v) -> go m v) acc ps

  go :: Map String (Array Boolean) -> GoExpr -> Map String (Array Boolean)
  go acc = case _ of
    GoCall (GoRef (SymbolReference sym)) args ->
      let
        acc1 = case Map.lookup sym.name acc of
          Just mask | Array.length mask == Array.length args ->
            let mask' = Array.zipWith (\keep arg -> keep || not (isEffectFree arg)) mask args
            in Map.insert sym.name mask' acc
          _ -> acc
      in goMany acc1 args
    GoCall f args -> goMany (go acc f) args
    GoTypeApply f _ -> go acc f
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
    GoRecordDict _ props -> goPropsStr acc props
    GoRecordUpdateNative _ orig props -> goPropsStr (go acc orig) props
    GoRecordUpdateDict orig props -> goPropsStr (go acc orig) props
    GoRecordUpdateStatic orig _ u1 u2 -> goPropsStr (goPropsInt (go acc orig) u1) u2
    GoRecordAccess e _ -> go acc e
    GoStructAccess e _ -> go acc e
    GoRecordFieldAccess e _ -> go acc e
    GoRecordAccessStatic e _ _ -> go acc e
    GoBinOp _ l r -> go (go acc l) r
    GoPrefixOp _ e -> go acc e
    GoTypeAssertion e _ -> go acc e
    GoIndex e i -> go (go acc e) i
    GoIIFE _ b body -> go (go acc b) body
    GoLetRec binds body -> go (goPropsStr acc binds) body
    GoBranch bs d -> go (foldl (\m (Tuple c v) -> go (go m c) v) acc bs) d
    _ -> acc

exprMentionsIdent :: String -> GoExpr -> Boolean
exprMentionsIdent name = go
  where
  pat = Pattern name
  go :: GoExpr -> Boolean
  go = case _ of
    GoVar v -> v == name
    GoRef (LocalReference v) -> v == name
    GoRaw { text } -> String.contains pat text
    GoCall f args -> go f || Array.any go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoBlock stmts -> Array.any go stmts
    GoReturn e -> go e
    GoAssign k e -> k == name || go e
    GoMutate k e -> String.contains pat k || go e
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ inner -> Array.any go inner
    GoForRange h inner -> String.contains pat h || Array.any go inner
    GoFuncBlock _ body _ -> Array.any go body
    GoFuncLit _ body ret _ -> Array.any go body || go ret
    GoConstructor _ _ _ args -> Array.any go args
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
    GoLetRec binds body -> Array.any (go <<< snd) binds || go body
    GoBranch bs d -> Array.any (\(Tuple c v) -> go c || go v) bs || go d
    _ -> false

-- | For non-recursive, loop-free module wrapper functions (e.g. `runParser`,
-- | `evalState`) that synchronously forward to a single `rslab` SCC, emit a
-- | companion `<fn>___gopurs_rslab` forwarding `__rslab` so outer loops calling
-- | the wrapper can hoist `__rslab` across iterations.
addForwardingWrappers
  :: String
  -> Set String
  -> Map String RslabEntry
  -> Array GoDecl
  -> { decls :: Array GoDecl, entries :: Map String RslabEntry }
addForwardingWrappers modNameStr allFnNames entries0 decls0 =
  go 4 entries0 decls0
  where
  go remaining entries decls =
    let
      res = foldl step { decls: [], entries } decls
    in
      if remaining <= 1 || Map.size res.entries == Map.size entries then
        res
      else
        go (remaining - 1) res.entries res.decls

  step acc decl = case decl of
    GoFunctionDecl fn
      | fn.name.owner == ("generated/" <> modNameStr)
      , not (Map.member fn.name.name acc.entries)
      , String.stripSuffix (Pattern "___gopurs_rslab") fn.name.name == Nothing
      , not (Set.member (fn.name.name <> "___gopurs_rslab") allFnNames)
      , not (Array.any (\(Tuple p _) -> p == "__rslab") fn.params)
      , not (hasAnyLoop fn.body) ->
          case tryBuildForwardingWrapper modNameStr acc.entries fn of
            Nothing -> acc { decls = Array.snoc acc.decls decl }
            Just fw ->
              { decls: acc.decls <> [ fw.rslabDecl, decl ]
              , entries: Map.insert fn.name.name fw.entry acc.entries
              }
    _ -> acc { decls = Array.snoc acc.decls decl }

tryBuildForwardingWrapper
  :: String
  -> Map String RslabEntry
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> Maybe { rslabDecl :: GoDecl, entry :: RslabEntry }
tryBuildForwardingWrapper modNameStr entries fn =
  let
    st0 = { nextId: 0, byType: Map.empty, order: [] }
    res = rewriteSyncExpr { entries, pureFns: Set.empty, readOnlyScalarFns: Set.empty } st0 fn.body
  in
    case res.st.order of
      [ single ] ->
        let
          -- Replace `&__rslab_h_0` with `__rslab` (forwarded pointer parameter).
          fwdBody = replaceHoistedAddrWithRslab single.varName res.expr
          liveMask = map (\(Tuple p _) -> p /= "_" && exprMentionsIdent p fwdBody) fn.params
          rslabSym = generated modNameStr (fn.name.name <> "___gopurs_rslab")
          rslabParamTy = TypeInterface ("*" <> single.info.structTypeStr)
          rslabParams = Array.snoc (filterByMask liveMask fn.params) (Tuple "__rslab" rslabParamTy)
          rslabDecl = GoFunctionDecl
            { name: rslabSym
            , params: rslabParams
            , result: fn.result
            , body: fwdBody
            }
          entry =
            { arity: Array.length fn.params
            , rslabSym
            , structTypeStr: single.info.structTypeStr
            , structInit: single.info.structInit
            , hoistInit: single.info.hoistInit
            , liveMask
            , numStructSlabs: single.info.numStructSlabs
            , numSliceSlabs: single.info.numSliceSlabs
            , allowReset: single.info.allowReset
            }
        in
          Just { rslabDecl, entry }
      _ -> Nothing

replaceHoistedAddrWithRslab :: String -> GoExpr -> GoExpr
replaceHoistedAddrWithRslab varName = go
  where
  targetText = "&" <> varName
  go :: GoExpr -> GoExpr
  go = case _ of
    GoRaw { text } | text == targetText -> GoVar "__rslab"
    GoBlock stmts -> GoBlock (map go stmts)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoCall (GoFuncBlock [] body rt) [] -> GoCall (GoFuncBlock [] (map go body) rt) []
    GoCall (GoFuncLit [] body ret rt) [] -> GoCall (GoFuncLit [] (map go body) (go ret) rt) []
    GoCall f args -> GoCall (go f) (map go args)
    GoTypeApply f tys -> GoTypeApply (go f) tys
    GoSelector e f -> GoSelector (go e) f
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFor lbl inner -> GoFor lbl (map go inner)
    GoForRange h inner -> GoForRange h (map go inner)
    GoFuncBlock ps body rt -> GoFuncBlock ps body rt
    GoFuncLit ps body ret rt -> GoFuncLit ps body ret rt
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map go args)
    GoConstructorDict tag args -> GoConstructorDict tag (map go args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (go e) sym tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateNative ty orig props -> GoRecordUpdateNative ty (go orig) (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateDict orig props -> GoRecordUpdateDict (go orig) (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateStatic orig sz u1 u2 ->
      GoRecordUpdateStatic (go orig) sz (map (\(Tuple k v) -> Tuple k (go v)) u1) (map (\(Tuple k v) -> Tuple k (go v)) u2)
    GoRecordAccess e f -> GoRecordAccess (go e) f
    GoStructAccess e f -> GoStructAccess (go e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (go e) f
    GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (go e) sz idx
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoIIFE k b body -> GoIIFE k (go b) (go body)
    GoLetRec binds body -> GoLetRec binds (go body)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other

-- | Compute the greatest fixpoint of same-module `GoFunctionDecl`s that are
-- | side-effect-free (no global/caller-heap mutations, no foreign/unknown
-- | calls, no escaping closures) and the subset returning pointer-free Go
-- | scalar types (`int64`, `float64`, `bool`).
computePureFns :: String -> Array GoDecl -> { pureFns :: Set String, readOnlyScalarFns :: Set String }
computePureFns modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    fnList = Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag -> Just fn
        _ -> Nothing)
      decls
    fnMap = Map.fromFoldable (map (\fn -> Tuple fn.name.name fn) fnList)
    fixpoint current =
      let
        next = Set.filter
          (\name -> case Map.lookup name fnMap of
            Just fn -> isPureFunction current fn
            Nothing -> false)
          current
      in
        if Set.size next == Set.size current then next else fixpoint next
    pureFns = fixpoint (Set.fromFoldable (Map.keys fnMap))
    isScalarResult = case _ of
      TypeInt64 -> true
      TypeFloat64 -> true
      TypeBool -> true
      _ -> false
    readOnlyScalarFns = Set.filter
      (\name -> case Map.lookup name fnMap of
        Just fn ->
          isScalarResult fn.result
            && not (Array.any (\(Tuple p _) -> p == "__rslab") fn.params)
        Nothing -> false)
      pureFns
  in
    { pureFns, readOnlyScalarFns }

pureRuntimeMethods :: Set String
pureRuntimeMethods = Set.fromFoldable
  [ "Int", "Float", "Bool", "Str", "StrWithCodeUnits", "NormalizeStringValue"
  , "IntAdd", "IntSub", "IntMul", "IntMulSlow", "IntDiv", "IntMod", "IntModPos64", "IntModPos32", "IntNeg", "IntNegate"
  , "IntShl", "IntShr", "IntZshr", "IntAnd", "IntOr", "IntXor", "IntComplement"
  , "IntBitAnd", "IntBitOr", "IntBitXor", "IntBitShl", "IntBitShr", "IntBitZshr"
  , "FloatAdd", "FloatSub", "FloatMul", "FloatDiv", "FloatMod"
  , "CharCode", "StringIsCachedASCII", "StringIsASCIISlow", "StringIsASCII", "StringIsASCIIFast"
  , "StringCharAtCU", "StringLengthCU", "StringTakeCU", "StringDropCU", "StringSliceCU"
  , "ConcatString", "ConcatString3", "ConcatString4"
  , "EqValue", "OrdCompareValue"
  , "RecordGet", "RecordDict0", "RecordDict1", "RecordDict2", "RecordDict3", "RecordDict4", "RecordDict5"
  , "RecordShape1", "RecordShape2", "RecordShape3", "RecordShape4", "RecordShape5"
  , "RecordFields2", "RecordIntFields2"
  , "CoerceToStruct", "BorrowIntArray", "BorrowStringArray", "BorrowFloatArray", "BorrowTypedSlice", "TryUnboxTypedSlice", "BoxTypedSlice"
  , "ArrayValues", "Array", "IntArray", "StringArray", "FloatArray", "ArraySnocVal"
  , "OrdMapLookupInt", "OrdMapLookupIntFast", "OrdMapLookupStr", "OrdMapLookupNum", "OrdMapLookupTupleIntInt", "OrdMapLookupTupleIntStr"
  , "OrdMapLookupIntTyped", "OrdMapLookupStrTyped", "OrdMapLookupTupleIntIntTyped"
  , "OrdMapLookupSlotIntTyped", "OrdMapLookupSlotStrTyped", "OrdMapLookupSlotTupleIntIntTyped"
  , "OrdMapMemberInt", "OrdMapMemberStr", "OrdMapMemberTupleIntInt", "OrdMapMemberTupleIntStr"
  , "OrdMapSize", "OrdMapIsEmpty"
  , "OrdMapInsertInt", "OrdMapInsertStr", "OrdMapInsertNum", "OrdMapInsertTupleIntInt"
  , "OrdMapInsertIntTyped", "OrdMapInsertStrTyped", "OrdMapInsertTupleIntIntTyped"
  , "OrdMapDeleteInt", "OrdMapDeleteStr", "OrdMapDeleteNum", "OrdMapDeleteTupleIntInt"
  , "OrdMapFindMin", "OrdMapFindMax", "OrdMapFindMinInt", "OrdMapFindMaxInt", "OrdMapFindMinIntTyped", "OrdMapFindMaxIntTyped"
  , "OrdMapEq", "OrdMapEqStr", "OrdMapEqInt"
  , "Fail", "Box", "Unbox"
  ]

scalarResultPureRuntimeMethods :: Set String
scalarResultPureRuntimeMethods = Set.fromFoldable
  [ "IntAdd", "IntSub", "IntMul", "IntMulSlow", "IntDiv", "IntMod", "IntModPos64", "IntModPos32", "IntNeg", "IntNegate"
  , "IntShl", "IntShr", "IntZshr", "IntAnd", "IntOr", "IntXor", "IntComplement"
  , "IntBitAnd", "IntBitOr", "IntBitXor", "IntBitShl", "IntBitShr", "IntBitZshr"
  , "FloatAdd", "FloatSub", "FloatMul", "FloatDiv", "FloatMod"
  , "CharCode", "StringLengthCU", "StringIsASCII", "StringIsCachedASCII", "StringIsASCIISlow", "StringIsASCIIFast"
  , "OrdMapMemberInt", "OrdMapMemberStr", "OrdMapMemberTupleIntInt", "OrdMapMemberTupleIntStr"
  , "OrdMapSize", "OrdMapIsEmpty", "OrdMapEq", "OrdMapEqStr", "OrdMapEqInt"
  , "EqValue", "OrdCompareValue"
  ]

pureGoBuiltins :: Set String
pureGoBuiltins = Set.fromFoldable
  [ "len", "cap", "min", "max", "int", "int32", "int64", "uint32", "uint64", "float64", "byte", "rune", "string", "new", "make" ]

scalarResultGoBuiltins :: Set String
scalarResultGoBuiltins = Set.fromFoldable
  [ "len", "cap", "min", "max", "int", "int32", "int64", "uint32", "uint64", "float64", "byte", "rune" ]

collectLocalDecls :: Array (Tuple String GoType) -> GoExpr -> Set String
collectLocalDecls params body =
  let
    initLocals = Set.fromFoldable (map fst params)
    extractRawLocal text =
      let t = String.trim text
      in case String.stripPrefix (Pattern "var ") t of
        Just rest -> case Array.index (String.split (Pattern " ") (String.trim rest)) 0 of
          Just name | isSimpleIdent name -> [ name ]
          _ -> []
        Nothing -> case String.split (Pattern " := ") t of
          [ lhs, _ ] ->
            Array.filter isSimpleIdent (map String.trim (String.split (Pattern ",") lhs))
          _ -> []
    extractRangeLocals header =
      case String.split (Pattern ":=") header of
        [ lhs, _ ] -> Array.filter isSimpleIdent (map String.trim (String.split (Pattern ",") lhs))
        _ -> []
    go acc = case _ of
      GoAssign k e -> go (Set.insert k acc) e
      GoIIFE k b e -> go (go (Set.insert k acc) b) e
      GoForRange h inner -> foldl go (foldl (flip Set.insert) acc (extractRangeLocals h)) inner
      GoFor _ inner -> foldl go acc inner
      GoBlock stmts -> foldl go acc stmts
      GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
      GoReturn e -> go acc e
      GoMutate lhs e ->
        let acc1 = foldl (flip Set.insert) acc (extractRawLocal lhs)
        in go acc1 e
      GoCall (GoFuncBlock ps inner _) args ->
        foldl go (foldl go (foldl (\s (Tuple p _) -> Set.insert p s) acc ps) inner) args
      GoCall (GoFuncLit ps inner ret _) args ->
        let acc1 = foldl (\s (Tuple p _) -> Set.insert p s) acc ps
        in foldl go (go (foldl go acc1 inner) ret) args
      GoCall f args -> foldl go (go acc f) args
      GoTypeApply f _ -> go acc f
      GoSelector e _ -> go acc e
      GoConstructor _ _ _ args -> foldl go acc args
      GoConstructorDict _ args -> foldl go acc args
      GoConstructorAccess e _ _ _ _ -> go acc e
      GoBoxStructPointer _ e -> go acc e
      GoBoxIntArray e -> go acc e
      GoUnboxIntArray e -> go acc e
      GoFreshFilterArray e -> go acc e
      GoStructValue _ _ args -> foldl go acc args
      GoRecordDict _ props -> foldl (\m (Tuple _ v) -> go m v) acc props
      GoRecordUpdateNative _ o props -> foldl (\m (Tuple _ v) -> go m v) (go acc o) props
      GoRecordUpdateDict o props -> foldl (\m (Tuple _ v) -> go m v) (go acc o) props
      GoRecordUpdateStatic o _ u1 u2 -> foldl (\m (Tuple _ v) -> go m v) (foldl (\m (Tuple _ v) -> go m v) (go acc o) u1) u2
      GoRecordAccess e _ -> go acc e
      GoStructAccess e _ -> go acc e
      GoRecordFieldAccess e _ -> go acc e
      GoRecordAccessStatic e _ _ -> go acc e
      GoBinOp _ l r -> go (go acc l) r
      GoPrefixOp _ e -> go acc e
      GoTypeAssertion e _ -> go acc e
      GoIndex e i -> go (go acc e) i
      GoBranch bs d -> go (foldl (\m (Tuple c v) -> go (go m c) v) acc bs) d
      GoRaw { text } -> foldl (flip Set.insert) acc (extractRawLocal text)
      _ -> acc
  in
    go initLocals body

isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  s /= ""
    && not (String.contains (Pattern ".") s)
    && not (String.contains (Pattern "[") s)
    && not (String.contains (Pattern "*") s)
    && not (String.contains (Pattern " ") s)
    && not (String.contains (Pattern "(") s)
    && not (String.contains (Pattern ")") s)

isPureFunction :: Set String -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr } -> Boolean
isPureFunction pureFns fn =
  let
    locals = collectLocalDecls fn.params fn.body
  in
    go locals fn.body
  where
  isSafeTarget locals target =
    target == "_"
      || Set.member target locals
      || (String.stripPrefix (Pattern "var ") target /= Nothing && not (String.contains (Pattern "(") target))
      || String.stripPrefix (Pattern "__rslab.") target /= Nothing
      || String.stripPrefix (Pattern "__slab_ptr_") target /= Nothing
      || String.stripPrefix (Pattern "__cu_") target /= Nothing

  isPureCallTarget locals = case _ of
    GoRef (SymbolReference sym) ->
      Set.member sym.name pureFns
        || String.contains (Pattern "___const_adt_") sym.name
        || sym.name == "Get_Data_Map_Internal_empty"
        || sym.name == "Get_Data_Unit_unit"
    GoVar v -> Set.member v pureGoBuiltins
    GoSelector (GoVar "gopurs_runtime") m -> Set.member m pureRuntimeMethods
    GoSelector obj m | m == "StrVal" || m == "FloatVal" -> go locals obj
    GoTypeApply (GoSelector (GoVar "gopurs_runtime") m) _ ->
      m == "Fail" || m == "CoerceToStruct" || m == "Unbox"
    _ -> false

  go locals = case _ of
    GoVar _ -> true
    GoRef (LocalReference _) -> true
    GoRef (SymbolReference sym) -> Set.member sym.name pureFns
    GoString _ -> true
    GoInt _ -> true
    GoContinue _ -> true
    GoBlock stmts -> Array.all (go locals) stmts
    GoReturn e -> go locals e
    GoAssign _ e -> go locals e
    GoMutate target e -> isSafeTarget locals target && go locals e
    GoIfElse c y n -> go locals c && Array.all (go locals) y && Array.all (go locals) n
    GoFor _ inner -> Array.all (go locals) inner
    GoForRange h inner ->
      not (String.contains (Pattern "(") h) && Array.all (go locals) inner
    -- Synchronous immediately-invoked lambdas (e.g. guarded IntMul / NativeAdts coercion).
    GoCall (GoFuncBlock ps inner _) args ->
      let locals' = foldl (\s (Tuple p _) -> Set.insert p s) locals ps
      in Array.all (go locals) args && Array.all (go locals') inner
    GoCall (GoFuncLit ps inner ret _) args ->
      let locals' = foldl (\s (Tuple p _) -> Set.insert p s) locals ps
      in Array.all (go locals) args && Array.all (go locals') inner && go locals' ret
    GoCall callee args ->
      isPureCallTarget locals callee && Array.all (go locals) args
    -- Escaping closures / LetRec: reject fail-closed.
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    GoLetRec _ _ -> false
    GoTypeApply f _ -> go locals f
    GoSelector e _ -> go locals e
    GoConstructor _ _ _ args -> Array.all (go locals) args
    GoConstructorDict _ args -> Array.all (go locals) args
    GoConstructorAccess e _ _ _ _ -> go locals e
    GoBoxStructPointer _ e -> go locals e
    GoBoxIntArray e -> go locals e
    GoUnboxIntArray e -> go locals e
    GoFreshFilterArray e -> go locals e
    GoStructValue _ _ args -> Array.all (go locals) args
    GoRecordDict _ props -> Array.all (go locals <<< snd) props
    GoRecordUpdateNative _ o props -> go locals o && Array.all (go locals <<< snd) props
    GoRecordUpdateDict o props -> go locals o && Array.all (go locals <<< snd) props
    GoRecordUpdateStatic o _ u1 u2 ->
      go locals o && Array.all (go locals <<< snd) u1 && Array.all (go locals <<< snd) u2
    GoRecordAccess e _ -> go locals e
    GoStructAccess e _ -> go locals e
    GoRecordFieldAccess e _ -> go locals e
    GoRecordAccessStatic e _ _ -> go locals e
    GoBinOp _ l r -> go locals l && go locals r
    GoPrefixOp _ e -> go locals e
    GoTypeAssertion e _ -> go locals e
    GoIndex e i -> go locals e && go locals i
    GoIIFE _ b body -> go locals b && go locals body
    GoBranch bs d -> Array.all (\(Tuple c v) -> go locals c && go locals v) bs && go locals d
    GoRaw { text } -> isPureRawText locals text

isPureRawText :: Set String -> String -> Boolean
isPureRawText locals rawText =
  let
    t = String.trim rawText
    hasForbiddenCall s =
      String.contains (Pattern "Call_") s
        || String.contains (Pattern "Get_") s
        || String.contains (Pattern "Apply") s
        || String.contains (Pattern "Func") s
        || String.contains (Pattern "Effect") s
        || String.contains (Pattern "ST") s
        || String.contains (Pattern "Ref") s
        || String.contains (Pattern "go ") s
  in
    if t == "" || t == "true" || t == "false" || t == "nil" || t == "{" || t == "}" || t == "} }"
      || t == "&__rslab" || t == "gopurs_runtime.Value{}" || t == "int64(0)" || t == "float64(0)"
      || t == "\"\"" || t == "uint32(0)"
      || t == "_a >= 0 && _b >= _a && _b <= int64(len(_s))" || t == "_s[_a:_b]"
      || t == "_n <= 0" || t == "_n < int64(len(_s))" || t == "_s[:int(_n)]" || t == "_s[int(_n):]"
      || t == "int64(len(_s))" then
      true
    else if (String.stripPrefix (Pattern "byte(") t /= Nothing || String.stripPrefix (Pattern "gopurs_runtime.StringIsASCIIFast(") t /= Nothing)
      && String.stripSuffix (Pattern ")") t /= Nothing && not (hasForbiddenCall t) && not (String.contains (Pattern ";") t) then
      true
    else if String.stripPrefix (Pattern "if false { continue ") t /= Nothing then
      true
    else if String.stripPrefix (Pattern "_ = ") t /= Nothing then
      not (String.contains (Pattern "(") t)
    else if String.stripPrefix (Pattern "goto ") t /= Nothing then
      not (String.contains (Pattern "(") t)
    else if not (String.contains (Pattern " ") t) && String.stripSuffix (Pattern ":") t /= Nothing then
      true
    else if case String.stripSuffix (Pattern ": ;") t of
      Just lbl -> isSimpleIdent lbl
      Nothing -> false then
      true
    else if String.stripPrefix (Pattern "var ") t /= Nothing then
      not (hasForbiddenCall t) && not (String.contains (Pattern "(") t)
    else if String.stripPrefix (Pattern "__rslab.") t /= Nothing
      || String.stripPrefix (Pattern "__rslab := struct{") t /= Nothing
      || String.stripPrefix (Pattern "if __rslab.") t /= Nothing
      || String.stripPrefix (Pattern "__slab_ptr_") t /= Nothing then
      not (hasForbiddenCall t)
    else if String.stripPrefix (Pattern "__ascii_") t /= Nothing then
      (String.contains (Pattern "StringIsCachedASCII") t
        || String.contains (Pattern "StringIsASCIIFast") t
        || String.contains (Pattern " := false") t
        || String.contains (Pattern " := true") t)
        && not (hasForbiddenCall t)
    else if String.stripPrefix (Pattern "if uint64(") t /= Nothing
      || String.stripPrefix (Pattern "if __ascii_") t /= Nothing
      || String.stripPrefix (Pattern "__cu_") t /= Nothing then
      (String.contains (Pattern "StringCharAtCU") t || String.contains (Pattern "= true }") t)
        && not (hasForbiddenCall t)
    else if (String.contains (Pattern "OrdMapLookup") t || String.contains (Pattern "OrdMapFindMin") t || String.contains (Pattern "OrdMapFindMax") t)
      && not (hasForbiddenCall t) then
      true
    else if String.stripPrefix (Pattern "gopurs_runtime.Fail[") t /= Nothing then
      not (String.contains (Pattern ";") t)
    else if String.stripPrefix (Pattern "panic(\"") t /= Nothing && String.stripSuffix (Pattern "\")") t /= Nothing then
      not (String.contains (Pattern ";") t)
    else if String.stripPrefix (Pattern "case ") t /= Nothing && String.stripSuffix (Pattern ":") t /= Nothing then
      not (String.contains (Pattern "(") t) && not (String.contains (Pattern ";") t)
    else if case String.stripPrefix (Pattern "switch ") t >>= String.stripSuffix (Pattern " {") of
      Just v -> isSimpleIdent (String.trim v) && Set.member (String.trim v) locals
      Nothing -> false then
      true
    else if String.stripPrefix (Pattern "(!") t /= Nothing && String.stripSuffix (Pattern ")") t /= Nothing then
      not (String.contains (Pattern "(") (String.drop 2 t))
    else if String.stripPrefix (Pattern "(*") t /= Nothing && String.stripSuffix (Pattern ")(nil)") t /= Nothing then
      true
    else if String.stripPrefix (Pattern "struct{") t /= Nothing && String.stripSuffix (Pattern "}{}") t /= Nothing then
      true
    else if (String.contains (Pattern ".Type == 9") t || String.contains (Pattern ".IntVal") t)
      && not (hasForbiddenCall t) && not (String.contains (Pattern ";") t)
      && (String.stripPrefix (Pattern "(") t /= Nothing
          || String.stripPrefix (Pattern "if ") t /= Nothing
          || String.stripPrefix (Pattern "switch ") t /= Nothing
          || String.stripPrefix (Pattern "case ") t /= Nothing) then
      true
    else if isSimpleDottedIdent locals t then
      true
    else if isSliceSlabRaw locals t then
      true
    else if isNativeAdtBoxRaw t then
      true
    else
      false

isSimpleDottedIdent :: Set String -> String -> Boolean
isSimpleDottedIdent locals t =
  let parts = String.split (Pattern ".") t
  in case Array.uncons parts of
    Just { head, tail } ->
      not (Array.null tail)
        && Set.member head locals
        && Array.all isSimpleIdent parts
    Nothing -> false

isSliceSlabRaw :: Set String -> String -> Boolean
isSliceSlabRaw locals t =
  case String.split (Pattern " = ") t of
    [ lhs, rhs ] | Set.member (String.trim lhs) locals ->
      String.stripPrefix (Pattern "__rslab.Sl") (String.trim rhs) /= Nothing
        || String.stripPrefix (Pattern "make([]") (String.trim rhs) /= Nothing
    _ -> case String.split (Pattern " := ") t of
      [ lhs, rhs ] | isSimpleIdent (String.trim lhs) ->
        String.stripPrefix (Pattern "[]") (String.trim rhs) /= Nothing
          && String.stripSuffix (Pattern "{}") (String.trim rhs) /= Nothing
      _ -> false

-- Recognizes the compiler-emitted pure NativeAdts Value boxing IIFE
-- (Data.Tuple / Data.Maybe / Data.Either) with no arbitrary calls.
isNativeAdtBoxRaw :: String -> Boolean
isNativeAdtBoxRaw t =
  let
    lines = map String.trim (String.split (Pattern "\n") t)
    hasForbidden s =
      String.contains (Pattern "Call_") s
        || String.contains (Pattern "Get_") s
        || String.contains (Pattern "Apply") s
        || String.contains (Pattern "Effect") s
        || String.contains (Pattern "ST") s
        || String.contains (Pattern "Ref") s
        || String.contains (Pattern "go ") s
        || String.contains (Pattern ";") s
    okLine line =
      line == "}"
        || line == "}()"
        || (String.stripPrefix (Pattern "if _v.") line /= Nothing && not (String.contains (Pattern "(") line))
        || (String.stripPrefix (Pattern "return gopurs_runtime.Value{Type: 9,") line /= Nothing && not (hasForbidden line))
  in
    case Array.uncons lines of
      Just { head: "func() gopurs_runtime.Value {", tail: rest1 } ->
        case Array.uncons rest1 of
          Just { head: bindLine, tail: rest2 } ->
            case String.stripPrefix (Pattern "_v := ") bindLine of
              Just rhs ->
                not (String.contains (Pattern "(") rhs)
                  && not (String.contains (Pattern ";") rhs)
                  && Array.all okLine rest2
              Nothing -> false
          Nothing -> false
      _ -> false

-- | Fail-closed iteration-local escape analysis for a hoisted `__rslab` buffer.
-- | Returns true iff every pointer allocated from `rslabVar` during one loop
-- | iteration is guaranteed dead before the next iteration starts:
-- | - `rslabVar` is only passed as `&<rslabVar>` to `pureFns` rslab workers.
-- | - No value tainted by such a call is returned, stored via `GoMutate`,
-- |   passed to any function outside `readOnlyScalarFns` / pure scalar runtime
-- |   helpers, or captured by any closure.
canResetHoistedRslab :: Set String -> Set String -> String -> Array GoExpr -> Boolean
canResetHoistedRslab pureFns readOnlyScalarFns rslabVar loopBody =
  case analyzeStmts Set.empty loopBody of
    Just _ -> true
    Nothing -> false
  where
  rslabAddr = "&" <> rslabVar
  rslabPat = Pattern rslabVar

  mentionsAnyTainted :: Set String -> String -> Boolean
  mentionsAnyTainted tainted text =
    Array.any (\v -> String.contains (Pattern v) text) (Array.fromFoldable tainted)

  analyzeStmts :: Set String -> Array GoExpr -> Maybe (Set String)
  analyzeStmts tainted0 stmts =
    foldl
      (\mbT stmt -> do
        tainted <- mbT
        analyzeStmt tainted stmt)
      (Just tainted0)
      stmts

  analyzeStmt :: Set String -> GoExpr -> Maybe (Set String)
  analyzeStmt tainted = case _ of
    GoAssign k rhs -> do
      isTainted <- analyzeExpr tainted rhs
      Just (if isTainted then Set.insert k tainted else Set.delete k tainted)
    GoMutate "_" rhs -> do
      _ <- analyzeExpr tainted rhs
      Just tainted
    GoMutate lhs rhs -> do
      isTainted <- analyzeExpr tainted rhs
      case String.stripPrefix (Pattern "var ") (String.trim lhs) of
        Just rest ->
          case Array.index (String.split (Pattern " ") (String.trim rest)) 0 of
            Just k | isSimpleIdent k && not (String.contains rslabPat lhs) ->
              Just (if isTainted then Set.insert k tainted else Set.delete k tainted)
            _ -> Nothing
        Nothing ->
          if isTainted || String.contains rslabPat lhs || mentionsAnyTainted tainted lhs then
            Nothing
          else
            Just tainted
    GoReturn e -> do
      isTainted <- analyzeExpr tainted e
      if isTainted then Nothing else Just tainted
    GoIfElse cond yes no -> do
      _ <- analyzeExpr tainted cond
      _ <- analyzeStmts tainted yes
      _ <- analyzeStmts tainted no
      Just tainted
    GoBlock inner -> do
      _ <- analyzeStmts tainted inner
      Just tainted
    GoFor _ inner -> do
      _ <- analyzeStmts tainted inner
      Just tainted
    GoForRange header inner ->
      if String.contains rslabPat header || mentionsAnyTainted tainted header then
        Nothing
      else do
        _ <- analyzeStmts tainted inner
        Just tainted
    other -> do
      _ <- analyzeExpr tainted other
      Just tainted

  -- Returns Just true if the expression may hold a pointer into `rslabVar`,
  -- Just false if guaranteed pointer-free / untainted, Nothing on forbidden escape.
  analyzeExpr :: Set String -> GoExpr -> Maybe Boolean
  analyzeExpr tainted = case _ of
    GoVar v ->
      if v == rslabVar then Nothing else Just (Set.member v tainted)
    GoRef (LocalReference v) ->
      if v == rslabVar then Nothing else Just (Set.member v tainted)
    GoRef (SymbolReference _) ->
      Just false
    GoString _ -> Just false
    GoInt _ -> Just false
    GoContinue _ -> Just false
    GoRaw { text } ->
      let tr = String.trim text
      in
        if String.contains rslabPat tr then
          Nothing
        else if not (mentionsAnyTainted tainted tr) then
          Just false
        else if Array.any (\v -> tr == "_ = " <> v) (Array.fromFoldable tainted) then
          Just false
        else if isSimpleDottedIdent tainted tr then
          Just (Array.last (String.split (Pattern ".") tr) /= Just "IntVal")
        else case String.stripPrefix (Pattern "(!") tr >>= String.stripSuffix (Pattern ")") of
          Just inner | isSimpleDottedIdent tainted inner -> Just false
          _ -> Nothing
    GoSelector e field -> do
      t <- analyzeExpr tainted e
      Just (if not t || field == "IntVal" then false else true)
    GoRecordFieldAccess e _ -> analyzeExpr tainted e
    GoStructAccess e _ -> analyzeExpr tainted e
    GoRecordAccess e _ -> analyzeExpr tainted e
    GoRecordAccessStatic e _ _ -> analyzeExpr tainted e
    GoConstructorAccess e _ _ _ _ -> analyzeExpr tainted e
    GoTypeAssertion e _ -> analyzeExpr tainted e
    GoBoxStructPointer _ e -> analyzeExpr tainted e
    GoBoxIntArray e -> analyzeExpr tainted e
    GoUnboxIntArray e -> analyzeExpr tainted e
    GoFreshFilterArray e -> analyzeExpr tainted e
    GoBinOp op l r -> do
      tl <- analyzeExpr tainted l
      tr <- analyzeExpr tainted r
      let isBoolOp = op == "==" || op == "!=" || op == "<" || op == "<=" || op == ">" || op == ">=" || op == "&&" || op == "||"
      Just (if isBoolOp then false else tl || tr)
    GoPrefixOp op e -> do
      t <- analyzeExpr tainted e
      Just (if op == "!" then false else t)
    GoIndex e i -> do
      te <- analyzeExpr tainted e
      ti <- analyzeExpr tainted i
      Just (te || ti)
    GoCall (GoRef (SymbolReference sym)) args
      | Just lastArg <- Array.last args
      , GoRaw { text } <- lastArg
      , String.trim text == rslabAddr ->
          if not (Set.member sym.name pureFns) then
            Nothing
          else do
            _ <- traverse (analyzeExpr tainted) (fromMaybe [] (Array.init args))
            Just true
    GoCall (GoRef (SymbolReference sym)) args
      | Set.member sym.name readOnlyScalarFns -> do
          _ <- traverse (analyzeExpr tainted) args
          Just false
    GoCall (GoSelector (GoVar "gopurs_runtime") m) args
      | Set.member m scalarResultPureRuntimeMethods -> do
          _ <- traverse (analyzeExpr tainted) args
          Just false
    GoCall (GoSelector obj "FloatVal") [] -> do
      _ <- analyzeExpr tainted obj
      Just false
    GoCall (GoVar v) args
      | Set.member v scalarResultGoBuiltins -> do
          _ <- traverse (analyzeExpr tainted) args
          Just false
    GoCall (GoFuncBlock ps body _) args | Array.length ps == Array.length args -> do
      argTaints <- traverse (analyzeExpr tainted) args
      let tainted' = foldl (\s (Tuple (Tuple p _) t) -> if t then Set.insert p s else Set.delete p s) tainted (Array.zip ps argTaints)
      analyzeSyncBlockReturn tainted' body
    GoCall (GoFuncLit ps body ret _) args | Array.length ps == Array.length args -> do
      argTaints <- traverse (analyzeExpr tainted) args
      let tainted' = foldl (\s (Tuple (Tuple p _) t) -> if t then Set.insert p s else Set.delete p s) tainted (Array.zip ps argTaints)
      taintedAfter <- analyzeStmts tainted' body
      analyzeExpr taintedAfter ret
    GoCall callee args -> do
      tc <- analyzeExpr tainted callee
      ta <- traverse (analyzeExpr tainted) args
      if tc || Array.any identity ta then Nothing else Just false
    GoTypeApply f _ -> do
      tf <- analyzeExpr tainted f
      if tf then Nothing else Just false
    GoConstructor _ _ _ args -> Array.any identity <$> traverse (analyzeExpr tainted) args
    GoConstructorDict _ args -> Array.any identity <$> traverse (analyzeExpr tainted) args
    GoStructValue _ _ args -> Array.any identity <$> traverse (analyzeExpr tainted) args
    GoRecordDict _ props -> Array.any identity <$> traverse (analyzeExpr tainted <<< snd) props
    GoRecordUpdateNative _ o props -> do
      to <- analyzeExpr tainted o
      tp <- traverse (analyzeExpr tainted <<< snd) props
      Just (to || Array.any identity tp)
    GoRecordUpdateDict o props -> do
      to <- analyzeExpr tainted o
      tp <- traverse (analyzeExpr tainted <<< snd) props
      Just (to || Array.any identity tp)
    GoRecordUpdateStatic o _ u1 u2 -> do
      to <- analyzeExpr tainted o
      t1 <- traverse (analyzeExpr tainted <<< snd) u1
      t2 <- traverse (analyzeExpr tainted <<< snd) u2
      Just (to || Array.any identity t1 || Array.any identity t2)
    GoIIFE k b body -> do
      tb <- analyzeExpr tainted b
      let tainted' = if tb then Set.insert k tainted else Set.delete k tainted
      analyzeExpr tainted' body
    GoBranch bs d -> do
      ts <- traverse (\(Tuple c v) -> (\_ tv -> tv) <$> analyzeExpr tainted c <*> analyzeExpr tainted v) bs
      td <- analyzeExpr tainted d
      Just (td || Array.any identity ts)
    -- Escaping closures / LetRec: reject if they mention `rslabVar` or any tainted variable.
    expr@(GoFuncBlock _ _ _) ->
      if exprMentionsIdent rslabVar expr || Array.any (\v -> exprMentionsIdent v expr) (Array.fromFoldable tainted) then
        Nothing
      else Just false
    expr@(GoFuncLit _ _ _ _) ->
      if exprMentionsIdent rslabVar expr || Array.any (\v -> exprMentionsIdent v expr) (Array.fromFoldable tainted) then
        Nothing
      else Just false
    expr@(GoLetRec _ _) ->
      if exprMentionsIdent rslabVar expr || Array.any (\v -> exprMentionsIdent v expr) (Array.fromFoldable tainted) then
        Nothing
      else Just false
    -- Statement forms in expression position (rare; fail-closed).
    _ -> Nothing

  -- Analyze a synchronous expression-level GoFuncBlock, allowing GoReturn to
  -- propagate taint to the block's result value instead of escaping the loop.
  analyzeSyncBlockReturn :: Set String -> Array GoExpr -> Maybe Boolean
  analyzeSyncBlockReturn tainted0 stmts =
    _.retTainted <$> foldl
      (\mbAcc stmt -> do
        acc <- mbAcc
        case stmt of
          GoReturn e -> do
            t <- analyzeExpr acc.tainted e
            Just (acc { retTainted = acc.retTainted || t })
          GoIfElse c y n -> do
            _ <- analyzeExpr acc.tainted c
            ty <- analyzeSyncBlockReturn acc.tainted y
            tn <- analyzeSyncBlockReturn acc.tainted n
            Just (acc { retTainted = acc.retTainted || ty || tn })
          GoBlock inner -> do
            tb <- analyzeSyncBlockReturn acc.tainted inner
            Just (acc { retTainted = acc.retTainted || tb })
          other -> do
            t' <- analyzeStmt acc.tainted other
            Just (acc { tainted = t' })
      )
      (Just { tainted: tainted0, retTainted: false })
      stmts
