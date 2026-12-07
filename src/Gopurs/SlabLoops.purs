module Gopurs.SlabLoops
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
import Gopurs.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, structTypeName)
import Gopurs.GoSymbol (GoReference(..), GoSymbol, generated)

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

    groupResults :: { replacements :: Map String (Array GoDecl), entries :: Map String RslabEntry }
    groupResults = foldl
      (\acc scc ->
        let
          isRec = case scc of
            [] -> false
            [ u ] -> Array.elem u (fromMaybe [] (Map.lookup u adj))
            _ -> true
          validNames = Array.all (\u -> not (Set.member (u <> "___gopurs_rslab") allFnNames)) scc
        in
          if not isRec || Array.length scc > 8 || not validNames then
            acc
          else
            let sccDecls = Array.mapMaybe (\u -> Map.lookup u eligibleMap) scc
            in case optimizeRecursiveGroup modNameStr sccDecls of
              Just res ->
                { replacements: Map.union res.replacements acc.replacements
                , entries: Map.union res.entries acc.entries
                }
              Nothing -> acc
      )
      { replacements: Map.empty, entries: Map.empty }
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
  in
    if Map.isEmpty forwarded.entries then
      forwarded.decls
    else
      map (hoistRslabInDecl forwarded.entries) forwarded.decls

type RslabEntry =
  { arity :: Int
  , rslabSym :: GoSymbol
  , structTypeStr :: String
  , structInit :: String
  , hoistInit :: String
  , liveMask :: Array Boolean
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
              if hasSelfSlabParam f.params then Nothing
              else
                Just $ Tuple f.name
                  { arity: Array.length f.params
                  , rslabSym
                  , structTypeStr
                  , structInit
                  , hoistInit
                  , liveMask
                  }
        in
          Just
            { replacements: Map.fromFoldable (map emitPair slabbed.items)
            , entries: Map.fromFoldable (Array.mapMaybe emitEntry slabbed.items)
            }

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
  GoBlock stmts -> GoBlock (map optimizeLoopsInExpr stmts)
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
  GoCall fn args | isPureCallee fn && Array.any hasExtractableConstructor args ->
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
  GoCall fn args | isPureCallee fn && Array.any hasExtractableConstructor args ->
    case extractCallArgs state fn args of
      Just r -> r
      Nothing -> { state, stmts: [], expr: rhs }
  _ | hasExtractableConstructor rhs ->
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
  expr@(GoRecordUpdateNative ty _ _) | hasExtractableConstructor expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ty) [] }
  expr@(GoRecordDict ty@(TypeRecord _) _) | hasExtractableConstructor expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ty) [] }
  expr@(GoBoxStructPointer _ _) | hasExtractableConstructor expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr TypeValue) [] }
  expr@(GoConstructor _ structName typeArgs _) | hasExtractableConstructor expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      let ptrTy = TypeInterface ("*" <> structTypeName structName.name typeArgs)
      in Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ptrTy) [] }
  expr@(GoStructValue name fields _) | hasExtractableConstructor expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr (TypeStructValue name fields)) [] }
  _ -> Nothing

-- Extract nested constructor trees (including GoBoxStructPointer, records,
-- native record updates, struct values, and synchronous IIFEs) left-to-right
-- into geometric slab allocations while preserving exact evaluation order.
-- Bail out (Nothing) if any sub-expression hides a constructor inside an
-- unsupported control/closure wrapper.
hasExtractableConstructor :: GoExpr -> Boolean
hasExtractableConstructor = case _ of
  GoConstructor _ _ _ args -> not (Array.null args)
  GoBoxStructPointer _ inner -> hasExtractableConstructor inner
  GoStructValue _ _ args -> Array.any hasExtractableConstructor args
  GoRecordDict _ props -> Array.any (hasExtractableConstructor <<< snd) props
  GoRecordUpdateNative _ orig updates ->
    hasExtractableConstructor orig || Array.any (hasExtractableConstructor <<< snd) updates
  GoRecordUpdateDict orig props ->
    hasExtractableConstructor orig || Array.any (hasExtractableConstructor <<< snd) props
  GoConstructorDict _ args -> Array.any hasExtractableConstructor args
  GoCall (GoFuncBlock [] body _) [] -> Array.any containsConstructor body
  GoCall (GoFuncLit [] body retExpr _) [] -> Array.any containsConstructor body || containsConstructor retExpr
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
  GoBoxStructPointer hash inner | hasExtractableConstructor inner -> do
    r <- extractExpr state inner
    Just { state: r.state, stmts: r.stmts, expr: GoBoxStructPointer hash r.expr }
  GoStructValue name typeArgs args | Array.any hasExtractableConstructor args -> do
    extracted <- extractSeq state args
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoStructValue name typeArgs extracted.exprs }
  GoRecordDict ty props | Array.any (hasExtractableConstructor <<< snd) props -> do
    extracted <- extractSeq state (map snd props)
    let newProps = Array.zipWith (\(Tuple k _) e -> Tuple k e) props extracted.exprs
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordDict ty newProps }
  GoRecordUpdateNative ty orig updates | hasExtractableConstructor orig || Array.any (hasExtractableConstructor <<< snd) updates -> do
    extracted <- extractSeq state (Array.cons orig (map snd updates))
    case Array.uncons extracted.exprs of
      Just { head: newOrig, tail: newVals } ->
        let newUpdates = Array.zipWith (\(Tuple k _) e -> Tuple k e) updates newVals
        in Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordUpdateNative ty newOrig newUpdates }
      Nothing -> Nothing
  GoRecordUpdateDict orig props | hasExtractableConstructor orig || Array.any (hasExtractableConstructor <<< snd) props -> do
    extracted <- extractSeq state (Array.cons orig (map snd props))
    case Array.uncons extracted.exprs of
      Just { head: newOrig, tail: newVals } ->
        let newProps = Array.zipWith (\(Tuple k _) e -> Tuple k e) props newVals
        in Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordUpdateDict newOrig newProps }
      Nothing -> Nothing
  GoConstructorDict tag args | Array.any hasExtractableConstructor args -> do
    extracted <- extractSeq state args
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoConstructorDict tag extracted.exprs }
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

-- | Hoist stack-allocated `__rslab` buffers outside synchronous `GoFor` and
-- | `GoForRange` loops that directly call module-level `rslab` entry wrappers.
-- | Amortizes geometric slab growth across loop iterations while keeping
-- | escaping closures isolated (each loop inside an escaping closure hoists
-- | its own slab buffer).
hoistRslabInDecl :: Map String RslabEntry -> GoDecl -> GoDecl
hoistRslabInDecl entries = case _ of
  GoFunctionDecl fn ->
    let r = hoistExpr entries 0 fn.body
    in GoFunctionDecl (fn { body = r.expr })
  GoCachedValue binding ->
    let r = hoistExpr entries 0 binding.expression
    in GoCachedValue (binding { expression = r.expr })
  other -> other

type HoistLoopState =
  { nextId :: Int
  , byType :: Map String String
  , order :: Array { varName :: String, info :: RslabEntry }
  }

hoistExpr :: Map String RslabEntry -> Int -> GoExpr -> { nextId :: Int, expr :: GoExpr }
hoistExpr entries nextId0 expr = case expr of
  GoFor label body ->
    hoistLoop entries nextId0 (\b -> GoFor label b) body
  GoForRange header body ->
    hoistLoop entries nextId0 (\b -> GoForRange header b) body
  GoBlock stmts ->
    let r = hoistExprs entries nextId0 stmts
    in { nextId: r.nextId, expr: GoBlock r.exprs }
  GoIfElse c y n ->
    let
      rc = hoistExpr entries nextId0 c
      ry = hoistExprs entries rc.nextId y
      rn = hoistExprs entries ry.nextId n
    in { nextId: rn.nextId, expr: GoIfElse rc.expr ry.exprs rn.exprs }
  GoReturn e ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoReturn r.expr }
  GoAssign k e ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoAssign k r.expr }
  GoMutate k e ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoMutate k r.expr }
  GoCall fn args ->
    let
      rf = hoistExpr entries nextId0 fn
      ra = hoistExprs entries rf.nextId args
    in { nextId: ra.nextId, expr: GoCall rf.expr ra.exprs }
  GoTypeApply fn tys ->
    let r = hoistExpr entries nextId0 fn
    in { nextId: r.nextId, expr: GoTypeApply r.expr tys }
  GoSelector e f ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoSelector r.expr f }
  GoFuncBlock ps body rt ->
    let r = hoistExprs entries nextId0 body
    in { nextId: r.nextId, expr: GoFuncBlock ps r.exprs rt }
  GoFuncLit ps body ret rt ->
    let
      rb = hoistExprs entries nextId0 body
      rr = hoistExpr entries rb.nextId ret
    in { nextId: rr.nextId, expr: GoFuncLit ps rb.exprs rr.expr rt }
  GoConstructor tag sym tys args ->
    let r = hoistExprs entries nextId0 args
    in { nextId: r.nextId, expr: GoConstructor tag sym tys r.exprs }
  GoConstructorDict tag args ->
    let r = hoistExprs entries nextId0 args
    in { nextId: r.nextId, expr: GoConstructorDict tag r.exprs }
  GoConstructorAccess e sym tys i b ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoConstructorAccess r.expr sym tys i b }
  GoBoxStructPointer h e ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoBoxStructPointer h r.expr }
  GoBoxIntArray e ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoBoxIntArray r.expr }
  GoUnboxIntArray e ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoUnboxIntArray r.expr }
  GoFreshFilterArray e ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoFreshFilterArray r.expr }
  GoStructValue n tys args ->
    let r = hoistExprs entries nextId0 args
    in { nextId: r.nextId, expr: GoStructValue n tys r.exprs }
  GoRecordDict ty props ->
    let r = hoistPropsStr entries nextId0 props
    in { nextId: r.nextId, expr: GoRecordDict ty r.props }
  GoRecordUpdateNative ty orig props ->
    let
      ro = hoistExpr entries nextId0 orig
      rp = hoistPropsStr entries ro.nextId props
    in { nextId: rp.nextId, expr: GoRecordUpdateNative ty ro.expr rp.props }
  GoRecordUpdateDict orig props ->
    let
      ro = hoistExpr entries nextId0 orig
      rp = hoistPropsStr entries ro.nextId props
    in { nextId: rp.nextId, expr: GoRecordUpdateDict ro.expr rp.props }
  GoRecordUpdateStatic orig sz u1 u2 ->
    let
      ro = hoistExpr entries nextId0 orig
      ru1 = hoistPropsInt entries ro.nextId u1
      ru2 = hoistPropsStr entries ru1.nextId u2
    in { nextId: ru2.nextId, expr: GoRecordUpdateStatic ro.expr sz ru1.props ru2.props }
  GoRecordAccess e f ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoRecordAccess r.expr f }
  GoStructAccess e f ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoStructAccess r.expr f }
  GoRecordFieldAccess e f ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoRecordFieldAccess r.expr f }
  GoRecordAccessStatic e sz idx ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoRecordAccessStatic r.expr sz idx }
  GoBinOp op l r ->
    let
      rl = hoistExpr entries nextId0 l
      rr = hoistExpr entries rl.nextId r
    in { nextId: rr.nextId, expr: GoBinOp op rl.expr rr.expr }
  GoPrefixOp op e ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoPrefixOp op r.expr }
  GoTypeAssertion e ty ->
    let r = hoistExpr entries nextId0 e
    in { nextId: r.nextId, expr: GoTypeAssertion r.expr ty }
  GoIndex e i ->
    let
      re = hoistExpr entries nextId0 e
      ri = hoistExpr entries re.nextId i
    in { nextId: ri.nextId, expr: GoIndex re.expr ri.expr }
  GoIIFE k b body ->
    let
      rb = hoistExpr entries nextId0 b
      rbody = hoistExpr entries rb.nextId body
    in { nextId: rbody.nextId, expr: GoIIFE k rb.expr rbody.expr }
  GoLetRec binds body ->
    let
      rb = hoistPropsStr entries nextId0 binds
      rbody = hoistExpr entries rb.nextId body
    in { nextId: rbody.nextId, expr: GoLetRec rb.props rbody.expr }
  GoBranch bs d ->
    let
      step acc (Tuple c v) =
        let
          rc = hoistExpr entries acc.nextId c
          rv = hoistExpr entries rc.nextId v
        in { nextId: rv.nextId, items: Array.snoc acc.items (Tuple rc.expr rv.expr) }
      rbs = foldl step { nextId: nextId0, items: [] } bs
      rd = hoistExpr entries rbs.nextId d
    in { nextId: rd.nextId, expr: GoBranch rbs.items rd.expr }
  other ->
    { nextId: nextId0, expr: other }

hoistExprs :: Map String RslabEntry -> Int -> Array GoExpr -> { nextId :: Int, exprs :: Array GoExpr }
hoistExprs entries nextId0 = foldl
  (\acc e ->
    let r = hoistExpr entries acc.nextId e
    in { nextId: r.nextId, exprs: Array.snoc acc.exprs r.expr })
  { nextId: nextId0, exprs: [] }

hoistPropsStr :: Map String RslabEntry -> Int -> Array (Tuple String GoExpr) -> { nextId :: Int, props :: Array (Tuple String GoExpr) }
hoistPropsStr entries nextId0 = foldl
  (\acc (Tuple k v) ->
    let r = hoistExpr entries acc.nextId v
    in { nextId: r.nextId, props: Array.snoc acc.props (Tuple k r.expr) })
  { nextId: nextId0, props: [] }

hoistPropsInt :: Map String RslabEntry -> Int -> Array (Tuple Int GoExpr) -> { nextId :: Int, props :: Array (Tuple Int GoExpr) }
hoistPropsInt entries nextId0 = foldl
  (\acc (Tuple k v) ->
    let r = hoistExpr entries acc.nextId v
    in { nextId: r.nextId, props: Array.snoc acc.props (Tuple k r.expr) })
  { nextId: nextId0, props: [] }

hoistLoop :: Map String RslabEntry -> Int -> (Array GoExpr -> GoExpr) -> Array GoExpr -> { nextId :: Int, expr :: GoExpr }
hoistLoop entries nextId0 mkLoop body =
  let
    st0 = { nextId: nextId0, byType: Map.empty, order: [] }
    res = rewriteSyncStmts entries st0 body
  in
    if Array.null res.st.order then
      { nextId: res.st.nextId, expr: mkLoop res.stmts }
    else
      let
        decls = map (\h -> rawGo (h.varName <> " := " <> h.info.structTypeStr <> "{" <> h.info.hoistInit <> "}")) res.st.order
      in
        { nextId: res.st.nextId, expr: GoBlock (decls <> [ mkLoop res.stmts ]) }

rewriteSyncStmts :: Map String RslabEntry -> HoistLoopState -> Array GoExpr -> { st :: HoistLoopState, stmts :: Array GoExpr }
rewriteSyncStmts entries st0 = foldl
  (\acc s ->
    let r = rewriteSyncExpr entries acc.st s
    in { st: r.st, stmts: Array.snoc acc.stmts r.expr })
  { st: st0, stmts: [] }

rewriteSyncPropsStr :: Map String RslabEntry -> HoistLoopState -> Array (Tuple String GoExpr) -> { st :: HoistLoopState, props :: Array (Tuple String GoExpr) }
rewriteSyncPropsStr entries st0 = foldl
  (\acc (Tuple k v) ->
    let r = rewriteSyncExpr entries acc.st v
    in { st: r.st, props: Array.snoc acc.props (Tuple k r.expr) })
  { st: st0, props: [] }

rewriteSyncPropsInt :: Map String RslabEntry -> HoistLoopState -> Array (Tuple Int GoExpr) -> { st :: HoistLoopState, props :: Array (Tuple Int GoExpr) }
rewriteSyncPropsInt entries st0 = foldl
  (\acc (Tuple k v) ->
    let r = rewriteSyncExpr entries acc.st v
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

rewriteSyncExpr :: Map String RslabEntry -> HoistLoopState -> GoExpr -> { st :: HoistLoopState, expr :: GoExpr }
rewriteSyncExpr entries st0 expr = case expr of
  GoCall (GoRef (SymbolReference sym)) args
    | Just info <- Map.lookup sym.name entries
    , Array.length args == info.arity
    , droppedArgsEffectFree info.liveMask args ->
        let
          ra = rewriteSyncStmts entries st0 (filterByMask info.liveMask args)
          alloc = allocHoistedVar ra.st info
        in
          { st: alloc.st
          , expr: GoCall (GoRef (SymbolReference info.rslabSym)) (Array.snoc ra.stmts (rawGo ("&" <> alloc.varName)))
          }
  GoCall (GoFuncBlock [] body rt) [] ->
    let rb = rewriteSyncStmts entries st0 body
    in { st: rb.st, expr: GoCall (GoFuncBlock [] rb.stmts rt) [] }
  GoCall (GoFuncLit [] body ret rt) [] ->
    let
      rb = rewriteSyncStmts entries st0 body
      rr = rewriteSyncExpr entries rb.st ret
    in { st: rr.st, expr: GoCall (GoFuncLit [] rb.stmts rr.expr rt) [] }
  -- Escaping closures: never share the outer loop's slab; optimize inner loops independently.
  GoFuncBlock ps body rt ->
    let r = hoistExprs entries st0.nextId body
    in { st: st0 { nextId = r.nextId }, expr: GoFuncBlock ps r.exprs rt }
  GoFuncLit ps body ret rt ->
    let
      rb = hoistExprs entries st0.nextId body
      rr = hoistExpr entries rb.nextId ret
    in { st: st0 { nextId = rr.nextId }, expr: GoFuncLit ps rb.exprs rr.expr rt }
  GoLetRec binds body ->
    let
      rb = hoistPropsStr entries st0.nextId binds
      rbody = rewriteSyncExpr entries (st0 { nextId = rb.nextId }) body
    in { st: rbody.st, expr: GoLetRec rb.props rbody.expr }
  GoCall fn args ->
    let
      rf = rewriteSyncExpr entries st0 fn
      ra = rewriteSyncStmts entries rf.st args
    in { st: ra.st, expr: GoCall rf.expr ra.stmts }
  GoTypeApply fn tys ->
    let r = rewriteSyncExpr entries st0 fn
    in { st: r.st, expr: GoTypeApply r.expr tys }
  GoSelector e f ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoSelector r.expr f }
  GoBlock stmts ->
    let r = rewriteSyncStmts entries st0 stmts
    in { st: r.st, expr: GoBlock r.stmts }
  GoFor label inner ->
    let r = rewriteSyncStmts entries st0 inner
    in { st: r.st, expr: GoFor label r.stmts }
  GoForRange header inner ->
    let r = rewriteSyncStmts entries st0 inner
    in { st: r.st, expr: GoForRange header r.stmts }
  GoIfElse c y n ->
    let
      rc = rewriteSyncExpr entries st0 c
      ry = rewriteSyncStmts entries rc.st y
      rn = rewriteSyncStmts entries ry.st n
    in { st: rn.st, expr: GoIfElse rc.expr ry.stmts rn.stmts }
  GoReturn e ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoReturn r.expr }
  GoAssign k e ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoAssign k r.expr }
  GoMutate k e ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoMutate k r.expr }
  GoConstructor tag sym tys args ->
    let r = rewriteSyncStmts entries st0 args
    in { st: r.st, expr: GoConstructor tag sym tys r.stmts }
  GoConstructorDict tag args ->
    let r = rewriteSyncStmts entries st0 args
    in { st: r.st, expr: GoConstructorDict tag r.stmts }
  GoConstructorAccess e sym tys i b ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoConstructorAccess r.expr sym tys i b }
  GoBoxStructPointer h e ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoBoxStructPointer h r.expr }
  GoBoxIntArray e ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoBoxIntArray r.expr }
  GoUnboxIntArray e ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoUnboxIntArray r.expr }
  GoFreshFilterArray e ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoFreshFilterArray r.expr }
  GoStructValue n tys args ->
    let r = rewriteSyncStmts entries st0 args
    in { st: r.st, expr: GoStructValue n tys r.stmts }
  GoRecordDict ty props ->
    let r = rewriteSyncPropsStr entries st0 props
    in { st: r.st, expr: GoRecordDict ty r.props }
  GoRecordUpdateNative ty orig props ->
    let
      ro = rewriteSyncExpr entries st0 orig
      rp = rewriteSyncPropsStr entries ro.st props
    in { st: rp.st, expr: GoRecordUpdateNative ty ro.expr rp.props }
  GoRecordUpdateDict orig props ->
    let
      ro = rewriteSyncExpr entries st0 orig
      rp = rewriteSyncPropsStr entries ro.st props
    in { st: rp.st, expr: GoRecordUpdateDict ro.expr rp.props }
  GoRecordUpdateStatic orig sz u1 u2 ->
    let
      ro = rewriteSyncExpr entries st0 orig
      ru1 = rewriteSyncPropsInt entries ro.st u1
      ru2 = rewriteSyncPropsStr entries ru1.st u2
    in { st: ru2.st, expr: GoRecordUpdateStatic ro.expr sz ru1.props ru2.props }
  GoRecordAccess e f ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoRecordAccess r.expr f }
  GoStructAccess e f ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoStructAccess r.expr f }
  GoRecordFieldAccess e f ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoRecordFieldAccess r.expr f }
  GoRecordAccessStatic e sz idx ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoRecordAccessStatic r.expr sz idx }
  GoBinOp op l r ->
    let
      rl = rewriteSyncExpr entries st0 l
      rr = rewriteSyncExpr entries rl.st r
    in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
  GoPrefixOp op e ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoPrefixOp op r.expr }
  GoTypeAssertion e ty ->
    let r = rewriteSyncExpr entries st0 e
    in { st: r.st, expr: GoTypeAssertion r.expr ty }
  GoIndex e i ->
    let
      re = rewriteSyncExpr entries st0 e
      ri = rewriteSyncExpr entries re.st i
    in { st: ri.st, expr: GoIndex re.expr ri.expr }
  GoIIFE k b body ->
    let
      rb = rewriteSyncExpr entries st0 b
      rbody = rewriteSyncExpr entries rb.st body
    in { st: rbody.st, expr: GoIIFE k rb.expr rbody.expr }
  GoBranch bs d ->
    let
      step acc (Tuple c v) =
        let
          rc = rewriteSyncExpr entries acc.st c
          rv = rewriteSyncExpr entries rc.st v
        in { st: rv.st, items: Array.snoc acc.items (Tuple rc.expr rv.expr) }
      rbs = foldl step { st: st0, items: [] } bs
      rd = rewriteSyncExpr entries rbs.st d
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
addForwardingWrappers modNameStr allFnNames entries decls =
  foldl step { decls: [], entries } decls
  where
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
    res = rewriteSyncExpr entries st0 fn.body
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
