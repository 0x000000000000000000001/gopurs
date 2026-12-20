-- | Proven-invariant iterative + small-slab specialization for balanced binary
-- | tree builders starting from Empty (`nil`).
-- |
-- | Mechanically verifies a 4-state regular tree automaton (B_OK / R_OK / NO_RR /
-- | ROOT_RR) on any 2-child pointer ADT with an enum tag field, constructor-shaped
-- | rebalancer, single-descent inserter, root-normalizing wrapper, and tail-loop
-- | builder. When invoked with an Empty root (provably B_OK), emits an internal
-- | iterative path-stack + side-only rebalance + early-exit + 512-node small-slab
-- | worker. Public functions and non-Empty callers retain exact general semantics.
module Gopurs.Opt.Linear.Ownership.BalancedLoop
  ( FastEntry
  , prepare
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), goTypeToStr, rawGo, sanitizeName)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Codegen.CodegenState (CodegenMetadata, FunctionInfo)
import Gopurs.Opt.IrSyntax (strip)
import Gopurs.Opt.Linear.Ownership.Analysis (modulePrefix, pathExpr, pathValue, scalar, treeTerm)
import Gopurs.Opt.Linear.Ownership.BalancedLoop.Analysis
  ( BalancerSpec
  , DescentAction(..)
  , DescentTree(..)
  , InserterSpec
  , NormalizerSpec
  , RotationCase
  , recognizeBalancer
  , recognizeInserter
  , recognizeNormalizer
  )
import Gopurs.Opt.Linear.Ownership.Continuations (pathOfGoExpr)
import Gopurs.Opt.Linear.Ownership.Types (Argument(..), Candidate, Candidates, Context, Env, Path(..), TreeSpec, TreeTerm(..), Value(..))
import PureScript.Backend.Optimizer.CoreFn (Ident(..), ModuleName)
import PureScript.Backend.Optimizer.Semantics (NeutralExpr)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(Branch, Let), Pair(..))

type FastEntry =
  { fastWorker :: Ident
  , fastNative :: String
  , treeArgIdx :: Int
  , spec :: TreeSpec
  }

data BuildStep
  = BuildDone Boolean -- true = return Keep tree, false = return nil
  | BuildRecurse (Array GoExpr) (Array GoExpr) -- next build scalar args, insert scalar args

data BuildTree
  = BuildLeaf BuildStep
  | BuildBranch GoExpr BuildTree BuildTree

type BuilderSpec =
  { fn :: Candidate
  , bal :: BalancerSpec
  , norm :: NormalizerSpec
  , treeArgIdx :: Int
  , scalarIndices :: Array Int
  , body :: BuildTree
  }

prepare
  :: CodegenMetadata
  -> ModuleName
  -> Candidates
  -> { declarations :: Array GoDecl
     , functions :: Map.Map String FunctionInfo
     , fastEntries :: Map.Map Ident FastEntry
     }
prepare metadata moduleName accepted =
  let
    owner = modulePrefix moduleName
    allCands = Array.fromFoldable (Map.values accepted)
    balancers = Array.mapMaybe (recognizeBalancer metadata moduleName accepted) allCands
    findFamily buildFn = Array.findMap (\bal -> do
      guard (bal.fn.spec.ty == buildFn.spec.ty)
      ins <- Array.findMap (\c ->
        if c.spec.ty == bal.fn.spec.ty && c.original /= bal.fn.original then
          recognizeInserter metadata moduleName accepted bal c
        else Nothing) allCands
      norm <- Array.findMap (\c ->
        if c.spec.ty == bal.fn.spec.ty && c.original /= bal.fn.original && c.original /= ins.fn.original then
          recognizeNormalizer metadata moduleName accepted bal ins c
        else Nothing) allCands
      guard (buildFn.original /= bal.fn.original && buildFn.original /= ins.fn.original && buildFn.original /= norm.fn.original)
      recognizeBuilder metadata moduleName accepted bal norm buildFn) balancers
    builders = Array.mapMaybe findFamily allCands
    usedNames = Set.fromFoldable $ Array.concatMap (\c -> [ c.native, c.consume ]) allCands
    emitAll = foldl (\acc b ->
      let
        insFastName = freshSymbolName (b.norm.ins.fn.native <> "_fast") acc.used
        buildFastWorker = Ident (unwrap b.fn.worker <> "_fast")
        buildFastName = freshSymbolName ("Call_" <> owner <> "_" <> sanitizeName (unwrap buildFastWorker)) (Set.insert insFastName acc.used)
        nextUsed = Set.insert buildFastName (Set.insert insFastName acc.used)
        decls = emitBuilderFamily owner insFastName buildFastName b
        entry = { fastWorker: buildFastWorker, fastNative: buildFastName, treeArgIdx: b.treeArgIdx, spec: b.fn.spec }
        fnInfo =
          { arrayFold: Nothing
          , codePointFold: Nothing
          , pureWorker: Nothing
          , reference: SymbolReference (generated owner buildFastName)
          , fArgs: b.fn.argTypes
          , fRet: b.fn.spec.goType
          , arity: Array.length b.fn.args
          }
      in
        { used: nextUsed
        , declarations: acc.declarations <> decls
        , functions: Map.insert (sanitizeName (unwrap buildFastWorker)) fnInfo acc.functions
        , fastEntries: Map.insert b.fn.original entry acc.fastEntries
        }) { used: usedNames, declarations: [], functions: Map.empty, fastEntries: Map.empty } builders
  in
    { declarations: emitAll.declarations
    , functions: emitAll.functions
    , fastEntries: emitAll.fastEntries
    }

freshSymbolName :: String -> Set.Set String -> String
freshSymbolName base used =
  if not (Set.member base used) then base
  else go 0
  where
  go n =
    let candidate = base <> "_" <> show n
    in if Set.member candidate used then go (n + 1) else candidate

-- ============================================================================
-- Step D: Recognize tail-loop builder calling `norm` (`buildTree`)
-- ============================================================================

recognizeBuilder
  :: CodegenMetadata
  -> ModuleName
  -> Candidates
  -> BalancerSpec
  -> NormalizerSpec
  -> Candidate
  -> Maybe BuilderSpec
recognizeBuilder metadata moduleName candidates bal norm fn = do
  let spec = fn.spec
      context = { metadata, moduleName, candidates, candidate: fn }
      treeParamIndices = Array.mapMaybe (\(Tuple i ty) -> if ty == spec.goType then Just i else Nothing)
        (Array.mapWithIndex Tuple fn.argTypes)
  treeArgIdx <- case treeParamIndices of
    [ idx ] -> Just idx
    _ -> Nothing
  let scalarIndices = Array.filter (_ /= treeArgIdx) (Array.range 0 (Array.length fn.argTypes - 1))
      env = Map.fromFoldable $ Array.mapWithIndex (\index ref ->
        let ty = fromMaybe TypeValue (Array.index fn.argTypes index)
        in Tuple ref $
          if index == treeArgIdx then Tree (Path "__tree" [])
          else Scalar { expr: GoVar ("__arg" <> show index), goType: ty, reads: [] })
        fn.args
  body <- parseBuildTree context env norm fn.original treeArgIdx scalarIndices fn.body
  guard (hasBuildStep true body && hasBuildStep false body)
  pure { fn, bal, norm, treeArgIdx, scalarIndices, body }

parseBuildTree
  :: Context
  -> Env
  -> NormalizerSpec
  -> Ident
  -> Int
  -> Array Int
  -> NeutralExpr
  -> Maybe BuildTree
parseBuildTree context env norm buildName treeArgIdx scalarIndices expr = case strip expr of
  Branch branches fallback -> goBranches (NEA.toArray branches) fallback
  Let name level val body ->
    case pathValue context env val of
      Just path -> parseBuildTree context (Map.insert (Tuple name level) (Tree path) env) norm buildName treeArgIdx scalarIndices body
      Nothing -> case scalar context env val of
        Just sc | Array.null sc.reads -> parseBuildTree context (Map.insert (Tuple name level) (Scalar sc) env) norm buildName treeArgIdx scalarIndices body
        _ -> Nothing
  _ -> BuildLeaf <$> parseBuildLeaf
  where
  goBranches branches fallback = case Array.uncons branches of
    Nothing -> parseBuildTree context env norm buildName treeArgIdx scalarIndices fallback
    Just { head: Pair cond yes, tail } -> do
      sc <- scalar context env cond
      guard (sc.goType == TypeBool && Array.null sc.reads)
      yesTree <- parseBuildTree context env norm buildName treeArgIdx scalarIndices yes
      noTree <- goBranches tail fallback
      pure (BuildBranch sc.expr yesTree noTree)

  parseBuildLeaf = case treeTerm context env expr of
    Just (Keep (Path "__tree" [])) -> Just (BuildDone true)
    Just Empty -> Just (BuildDone false)
    Just (Call callee args) | callee == buildName && Array.length args == Array.length scalarIndices + 1 -> do
      treeArg <- Array.index args treeArgIdx
      insArgs <- case treeArg of
        TreeArg (Call normName iArgs) | normName == norm.fn.original -> Just iArgs
        _ -> Nothing
      guard (Array.length insArgs == Array.length norm.ins.fn.argTypes)
      guard (case Array.index insArgs norm.ins.treeArgIdx of
        Just (TreeArg (Keep (Path "__tree" []))) -> true
        _ -> false)
      nextScalars <- traverse (\idx -> case Array.index args idx of
        Just (ScalarArg sc) | Array.null sc.reads -> Just sc.expr
        _ -> Nothing) scalarIndices
      insScalars <- traverse (\idx -> case Array.index insArgs idx of
        Just (ScalarArg sc) | Array.null sc.reads -> Just sc.expr
        _ -> Nothing) norm.ins.scalarIndices
      pure (BuildRecurse nextScalars insScalars)
    _ -> Nothing

hasBuildStep :: Boolean -> BuildTree -> Boolean
hasBuildStep wantRecurse = go
  where
  go (BuildLeaf (BuildRecurse _ _)) = wantRecurse
  go (BuildLeaf (BuildDone _)) = not wantRecurse
  go (BuildBranch _ y n) = go y || go n

-- ============================================================================
-- Code Emission: Iterative Path-Stack + Side-Only Balance + Small Slab
-- ============================================================================

emitBuilderFamily :: String -> String -> String -> BuilderSpec -> Array GoDecl
emitBuilderFamily owner insFastName buildFastName b =
  let overflowName = insFastName <> "_overflow"
  in
    [ emitOverflowHelper owner overflowName b.bal b.norm.ins
    , emitFastInserter owner overflowName insFastName b.bal b.norm.ins
    , emitFastBuilder owner overflowName buildFastName b
    ]

emitOverflowHelper :: String -> String -> BalancerSpec -> InserterSpec -> GoDecl
emitOverflowHelper owner overflowName bal ins =
  let
    spec = ins.fn.spec
    ptrTypeStr = goTypeToStr spec.goType
    scalarParams = map (\i -> Tuple ("__arg" <> show i) (fromMaybe TypeValue (Array.index ins.fn.argTypes i))) ins.scalarIndices
    params = scalarParams <>
      [ Tuple "__cur" spec.goType
      , Tuple "__path" (TypeInterface ("[64]" <> ptrTypeStr))
      , Tuple "__dirMask" (TypeInterface "uint64")
      , Tuple "__depth" (TypeInterface "int")
      ]
    insConsumeArgs = Array.mapWithIndex (\i _ ->
      if i == ins.treeArgIdx then GoVar "__cur" else GoVar ("__arg" <> show i)) ins.fn.argTypes
    balConsumeArgs = Array.mapWithIndex (\i _ -> GoStructAccess (GoVar "__p") ("V" <> show i)) spec.fields
    body = GoBlock
      [ GoAssign "__r" (GoCall (GoRef (SymbolReference (generated owner ins.fn.consume))) (insConsumeArgs <> [ rawGo "nil" ]))
      , GoForRange "__depth > 0"
          [ rawGo "__depth--"
          , GoAssign "__p" (rawGo "__path[__depth]")
          , GoIfElse (rawGo "(__dirMask & 1) == 0")
              [ GoIfElse (GoBinOp "!=" (GoStructAccess (GoVar "__p") ("V" <> show bal.leftIdx)) (GoVar "__r"))
                  [ GoMutate ("__p.V" <> show bal.leftIdx) (GoVar "__r") ] []
              ]
              [ GoIfElse (GoBinOp "!=" (GoStructAccess (GoVar "__p") ("V" <> show bal.rightIdx)) (GoVar "__r"))
                  [ GoMutate ("__p.V" <> show bal.rightIdx) (GoVar "__r") ] []
              ]
          , rawGo "__dirMask >>= 1"
          , GoMutate "__r" (GoCall (GoRef (SymbolReference (generated owner bal.fn.consume))) (balConsumeArgs <> [ GoVar "__p" ]))
          ]
      , GoReturn (GoVar "__r")
      ]
  in
    GoFunctionDecl
      { name: generated owner overflowName
      , params
      , result: spec.goType
      , body
      }

emitFastInserter :: String -> String -> String -> BalancerSpec -> InserterSpec -> GoDecl
emitFastInserter owner overflowName insFastName bal ins =
  let
    spec = ins.fn.spec
    ptrTypeStr = goTypeToStr spec.goType
    structTypeStr = fromMaybe ptrTypeStr (String.stripPrefix (Pattern "*") ptrTypeStr)
    scalarParams = map (\i -> Tuple ("__arg" <> show i) (fromMaybe TypeValue (Array.index ins.fn.argTypes i))) ins.scalarIndices
    params = scalarParams <>
      [ Tuple "__root" spec.goType
      , Tuple "__slab" (TypeInterface ("*[]" <> structTypeStr))
      , Tuple "__pos" (TypeInterface "*int")
      ]
    overflowArgs = map (\i -> GoVar ("__arg" <> show i)) ins.scalarIndices
      <> [ GoVar "__cur", GoVar "__path", GoVar "__dirMask", GoVar "__depth" ]
    overflowFallback =
      [ GoReturn (GoCall (GoRef (SymbolReference (generated owner overflowName))) overflowArgs) ]
    emitDescent = case _ of
      DescentLeaf DescendLeft ->
        [ GoMutate "__cur" (GoStructAccess (GoVar "__cur") ("V" <> show bal.leftIdx)) ]
      DescentLeaf DescendRight ->
        [ rawGo "__dirMask |= 1"
        , GoMutate "__cur" (GoStructAccess (GoVar "__cur") ("V" <> show bal.rightIdx))
        ]
      DescentLeaf KeepUnchanged ->
        [ GoReturn (GoVar "__root") ]
      DescentBranch cond yes no ->
        [ GoIfElse cond (emitDescent yes) (emitDescent no) ]
    slabAlloc =
      [ GoIfElse (rawGo "*__pos == len(*__slab)")
          [ rawGo ("*__slab = make([]" <> structTypeStr <> ", 512)")
          , rawGo "*__pos = 0"
          ] []
      , GoAssign "__r" (rawGo "&(*__slab)[*__pos]")
      , rawGo "*__pos++"
      , GoMutate "__r.Rc" (GoInt 1)
      ] <> map (\(Tuple idx valExpr) -> GoMutate ("__r.V" <> show idx) valExpr) ins.leafScalars
    leftRots = Array.filter (\r -> r.childSlot == bal.leftIdx) bal.rotations
    rightRots = Array.filter (\r -> r.childSlot == bal.rightIdx) bal.rotations
    emitSideAscent sideIdx rots =
      [ GoIfElse (GoBinOp "!=" (GoStructAccess (GoVar "__p") ("V" <> show sideIdx)) (GoVar "__r"))
          [ GoMutate ("__p.V" <> show sideIdx) (GoVar "__r") ] []
      , GoIfElse (GoBinOp "==" (GoStructAccess (GoVar "__p") ("V" <> show bal.tagIdx)) bal.guardTag)
          [ GoIfElse (GoBinOp "==" (GoStructAccess (GoVar "__r") ("V" <> show bal.tagIdx)) bal.triggerTag)
              (Array.concatMap (emitRotationCheck bal) rots)
              []
          , GoReturn (GoVar "__root")
          ] []
      , GoMutate "__r" (GoVar "__p")
      ]
    -- Fresh leaf has triggerTag and nil children: attach directly to parent;
    -- if parent has guardTag no rotation is possible so return immediately.
    leafAttach =
      [ GoIfElse (rawGo "__depth == 0")
          [ GoReturn (GoVar "__r") ] []
      , rawGo "__depth--"
      , GoAssign "__p" (rawGo "__path[__depth]")
      , GoIfElse (rawGo "(__dirMask & 1) == 0")
          [ GoMutate ("__p.V" <> show bal.leftIdx) (GoVar "__r") ]
          [ GoMutate ("__p.V" <> show bal.rightIdx) (GoVar "__r") ]
      , rawGo "__dirMask >>= 1"
      , GoIfElse (GoBinOp "==" (GoStructAccess (GoVar "__p") ("V" <> show bal.tagIdx)) bal.guardTag)
          [ GoReturn (GoVar "__root") ] []
      , GoMutate "__r" (GoVar "__p")
      ]
    body = GoBlock
      ([ rawGo ("var __path [64]" <> ptrTypeStr)
       , rawGo "var __dirMask uint64"
       , GoAssign "__depth" (GoInt 0)
       , GoAssign "__cur" (GoVar "__root")
       , GoForRange "__cur != nil"
           ([ GoIfElse (rawGo "uint(__depth) >= uint(len(__path))") overflowFallback []
            , rawGo "__path[__depth] = __cur"
            , rawGo "__depth++"
            , rawGo "__dirMask <<= 1"
            ]
             <> emitDescent ins.descent)
       ] <> slabAlloc <> leafAttach <>
          [ GoForRange "__depth > 0"
              [ rawGo "__depth--"
              , GoMutate "__p" (rawGo "__path[__depth]")
              , GoAssign "__d" (rawGo "__dirMask & 1")
              , rawGo "__dirMask >>= 1"
              , GoIfElse (rawGo "__d == 0")
                  (emitSideAscent bal.leftIdx leftRots)
                  (emitSideAscent bal.rightIdx rightRots)
              ]
          , GoReturn (GoVar "__r")
          ])
  in
    GoFunctionDecl
      { name: generated owner insFastName
      , params
      , result: spec.goType
      , body
      }

emitRotationCheck :: BalancerSpec -> RotationCase -> Array GoExpr
emitRotationCheck bal rot =
  let
    gField = "V" <> show rot.grandSlot
    tagField = "V" <> show bal.tagIdx
    cond = GoBinOp "&&"
      (GoBinOp "!=" (GoStructAccess (GoVar "__r") gField) (rawGo "nil"))
      (GoBinOp "==" (GoStructAccess (GoStructAccess (GoVar "__r") gField) tagField) bal.triggerTag)
  in
    [ GoIfElse cond (emitRotationBody bal rot) [] ]

-- Emit an in-place 3-cell rotation reusing {__p, __r, __g} with affinity
-- matching (minimal field mutations, zero allocations) and `continue` ascent.
emitRotationBody :: BalancerSpec -> RotationCase -> Array GoExpr
emitRotationBody bal rot =
  let
    -- Map paths rooted at "p" to local variables __p, __r, __g:
    -- Path "p" []                         -> __p
    -- Path "p" [rot.childSlot]            -> __r
    -- Path "p" [rot.childSlot, rot.grandSlot] -> __g
    rewriteExpr = case _ of
      GoStructAccess base field ->
        case pathOfGoExpr (GoStructAccess base field) of
          Just (Path "p" [ s ]) | s == rot.childSlot -> GoVar "__r"
          Just (Path "p" [ s, g ]) | s == rot.childSlot && g == rot.grandSlot -> GoVar "__g"
          _ -> GoStructAccess (rewriteExpr base) field
      GoVar "p" -> GoVar "__p"
      GoBinOp op l r -> GoBinOp op (rewriteExpr l) (rewriteExpr r)
      GoPrefixOp op x -> GoPrefixOp op (rewriteExpr x)
      GoCall fn args -> GoCall (rewriteExpr fn) (map rewriteExpr args)
      other -> other
    rewritePath (Path "p" fields) = case Array.uncons fields of
      Just { head: s, tail } | s == rot.childSlot -> case Array.uncons tail of
        Just { head: g, tail: rest } | g == rot.grandSlot -> Path "__g" rest
        _ -> Path "__r" tail
      _ -> Path "__p" fields
    rewritePath p = p
    argExpr = case _ of
      TreeArg (Keep p) -> pathExpr (rewritePath p)
      ScalarArg sc -> rewriteExpr sc.expr
      _ -> rawGo "nil"
    -- Known static facts on the 3 dead cells before mutation
    knownFact varName idx =
      if idx == bal.tagIdx then
        if varName == "__p" then Just bal.guardTag else Just bal.triggerTag
      else if varName == "__p" && idx == rot.childSlot then Just (GoVar "__r")
      else if varName == "__r" && idx == rot.grandSlot then Just (GoVar "__g")
      else Nothing
    -- Score how many fields of a target node already hold their desired value
    -- on cell `cellName` (so we pick the cell needing the fewest writes!)
    cellIsAlready cellName idx expr =
      case expr of
        GoStructAccess (GoVar v) f | v == cellName && f == "V" <> show idx -> true
        _ -> knownFact cellName idx == Just expr
    scoreCell cellName fieldExprs =
      foldl (+) 0 (map (\(Tuple idx e) -> if cellIsAlready cellName idx e then 1 else 0) fieldExprs)
    leftExprs = Array.mapWithIndex (\i a -> Tuple i (argExpr a)) rot.leftChild
    rightExprs = Array.mapWithIndex (\i a -> Tuple i (argExpr a)) rot.rightChild
    -- Pick distinct assignments of {__p, __r, __g} -> {rootCell, leftCell, rightCell}
    -- maximizing unchanged fields (among all 6 permutations of 3 cells!).
    rootBaseExprs = map (\(Tuple i e) -> Tuple i (rewriteExpr e)) rot.rootScalars
    perms =
      [ { root: "__r", left: "__g", right: "__p" }
      , { root: "__r", left: "__p", right: "__g" }
      , { root: "__g", left: "__r", right: "__p" }
      , { root: "__g", left: "__p", right: "__r" }
      , { root: "__p", left: "__r", right: "__g" }
      , { root: "__p", left: "__g", right: "__r" }
      ]
    scorePerm perm =
      let
        rootAll = rootBaseExprs <>
          [ Tuple bal.leftIdx (GoVar perm.left), Tuple bal.rightIdx (GoVar perm.right) ]
      in scoreCell perm.root rootAll + scoreCell perm.left leftExprs + scoreCell perm.right rightExprs
    best = foldl (\acc p -> if scorePerm p > scorePerm acc then p else acc)
      { root: "__r", left: "__g", right: "__p" } perms
    rootExprs = rootBaseExprs <>
      [ Tuple bal.leftIdx (GoVar best.left), Tuple bal.rightIdx (GoVar best.right) ]
    -- Snapshot any value read from a cell field that will be overwritten before
    -- it is read, by snapshotting all non-constant changed field values first.
    plannedWrites cellName exprs =
      Array.mapMaybe (\(Tuple idx e) ->
        if cellIsAlready cellName idx e then Nothing
        else Just { cell: cellName, idx, expr: e }) exprs
    allWrites = plannedWrites best.left leftExprs <> plannedWrites best.right rightExprs <> plannedWrites best.root rootExprs
    -- Snapshot every non-constant write RHS into a temp var before performing writes
    snapsAndWrites = foldl (\acc (Tuple wi w) ->
      case w.expr of
        GoVar _ -> acc { writes = Array.snoc acc.writes (GoMutate (w.cell <> ".V" <> show w.idx) w.expr) }
        GoInt _ -> acc { writes = Array.snoc acc.writes (GoMutate (w.cell <> ".V" <> show w.idx) w.expr) }
        GoRaw _ -> acc { writes = Array.snoc acc.writes (GoMutate (w.cell <> ".V" <> show w.idx) w.expr) }
        _ ->
          let tmp = "__rot_v" <> show wi
          in { snaps: Array.snoc acc.snaps (GoAssign tmp w.expr)
             , writes: Array.snoc acc.writes (GoMutate (w.cell <> ".V" <> show w.idx) (GoVar tmp))
             }) { snaps: [], writes: [] } (Array.mapWithIndex Tuple allWrites)
    assignRoot =
      if best.root == "__r" then []
      else [ GoMutate "__r" (GoVar best.root) ]
  in
    [ GoAssign "__g" (GoStructAccess (GoVar "__r") ("V" <> show rot.grandSlot)) ]
      <> snapsAndWrites.snaps
      <> snapsAndWrites.writes
      <> assignRoot
      <> [ rawGo "continue" ]

renameInsArgs :: GoExpr -> GoExpr
renameInsArgs = case _ of
  GoVar v -> case String.stripPrefix (Pattern "__arg") v of
    Just rest -> GoVar ("__ins_arg_" <> rest)
    Nothing -> GoVar v
  GoStructAccess base f -> GoStructAccess (renameInsArgs base) f
  GoBinOp op l r -> GoBinOp op (renameInsArgs l) (renameInsArgs r)
  GoPrefixOp op x -> GoPrefixOp op (renameInsArgs x)
  GoCall fn args -> GoCall (renameInsArgs fn) (map renameInsArgs args)
  other -> other

emitFastBuilder :: String -> String -> String -> BuilderSpec -> GoDecl
emitFastBuilder owner overflowName buildFastName b =
  let
    spec = b.fn.spec
    bal = b.bal
    ins = b.norm.ins
    ptrTypeStr = goTypeToStr spec.goType
    structTypeStr = fromMaybe ptrTypeStr (String.stripPrefix (Pattern "*") ptrTypeStr)
    params = Array.mapWithIndex (\i ty -> Tuple (if i == b.treeArgIdx then "__tree" else "__arg" <> show i) ty) b.fn.argTypes
    fallbackArgs = map (GoVar <<< fst) params
    insArgDecls = map (\i ->
      let ty = fromMaybe TypeValue (Array.index ins.fn.argTypes i)
      in rawGo ("var __ins_arg_" <> show i <> " " <> goTypeToStr ty)) ins.scalarIndices
    overflowArgs = map (\i -> GoVar ("__ins_arg_" <> show i)) ins.scalarIndices
      <> [ GoVar "__cur", GoVar "__path", GoVar "__dirMask", GoVar "__depth" ]
    leftRots = Array.filter (\r -> r.childSlot == bal.leftIdx) bal.rotations
    rightRots = Array.filter (\r -> r.childSlot == bal.rightIdx) bal.rotations
    emitInlineInsert doneLabel skipNormLabel =
      let
        overflowFallback =
          [ GoMutate "__tree" (GoCall (GoRef (SymbolReference (generated owner overflowName))) overflowArgs)
          , rawGo ("goto " <> doneLabel)
          ]
        emitDescent = case _ of
          DescentLeaf DescendLeft ->
            [ GoMutate "__cur" (GoStructAccess (GoVar "__cur") ("V" <> show bal.leftIdx)) ]
          DescentLeaf DescendRight ->
            [ rawGo "__dirMask |= 1"
            , GoMutate "__cur" (GoStructAccess (GoVar "__cur") ("V" <> show bal.rightIdx))
            ]
          DescentLeaf KeepUnchanged ->
            [ rawGo ("goto " <> skipNormLabel) ]
          DescentBranch cond yes no ->
            [ GoIfElse (renameInsArgs cond) (emitDescent yes) (emitDescent no) ]
        slabAlloc =
          [ GoIfElse (rawGo "__pos == len(__slab)")
              [ rawGo ("__slab = make([]" <> structTypeStr <> ", 512)")
              , rawGo "__pos = 0"
              ] []
          , GoMutate "__r" (rawGo "&__slab[__pos]")
          , rawGo "__pos++"
          , GoMutate "__r.Rc" (GoInt 1)
          ] <> map (\(Tuple idx valExpr) -> GoMutate ("__r.V" <> show idx) (renameInsArgs valExpr)) ins.leafScalars
        emitSideAscent sideIdx rots =
          [ GoIfElse (GoBinOp "!=" (GoStructAccess (GoVar "__p") ("V" <> show sideIdx)) (GoVar "__r"))
              [ GoMutate ("__p.V" <> show sideIdx) (GoVar "__r") ] []
          , GoIfElse (GoBinOp "==" (GoStructAccess (GoVar "__p") ("V" <> show bal.tagIdx)) bal.guardTag)
              [ GoIfElse (GoBinOp "==" (GoStructAccess (GoVar "__r") ("V" <> show bal.tagIdx)) bal.triggerTag)
                  (Array.concatMap (emitRotationCheck bal) rots)
                  []
              , rawGo ("goto " <> skipNormLabel)
              ] []
          , GoMutate "__r" (GoVar "__p")
          ]
        leafAttach =
          [ GoIfElse (rawGo "__depth == 0")
              [ GoMutate "__tree" (GoVar "__r")
              , GoMutate ("__tree.V" <> show bal.tagIdx) bal.guardTag
              , rawGo ("goto " <> skipNormLabel)
              ] []
          , rawGo "__depth--"
          , GoMutate "__p" (rawGo "__path[__depth]")
          , GoIfElse (rawGo "(__dirMask & 1) == 0")
              [ GoMutate ("__p.V" <> show bal.leftIdx) (GoVar "__r") ]
              [ GoMutate ("__p.V" <> show bal.rightIdx) (GoVar "__r") ]
          , rawGo "__dirMask >>= 1"
          , GoIfElse (GoBinOp "==" (GoStructAccess (GoVar "__p") ("V" <> show bal.tagIdx)) bal.guardTag)
              [ rawGo ("goto " <> skipNormLabel) ] []
          , GoMutate "__r" (GoVar "__p")
          ]
      in
        [ GoMutate "__depth" (GoInt 0)
        , GoMutate "__dirMask" (GoInt 0)
        , GoMutate "__cur" (GoVar "__tree")
        , GoForRange "__cur != nil"
            ([ GoIfElse (rawGo "uint(__depth) >= uint(len(__path))") overflowFallback []
             , rawGo "__path[__depth] = __cur"
             , rawGo "__depth++"
             , rawGo "__dirMask <<= 1"
             ]
              <> emitDescent ins.descent)
        ] <> slabAlloc <> leafAttach <>
          [ GoForRange "__depth > 0"
              [ rawGo "__depth--"
              , GoMutate "__p" (rawGo "__path[__depth]")
              , GoAssign "__d" (rawGo "__dirMask & 1")
              , rawGo "__dirMask >>= 1"
              , GoIfElse (rawGo "__d == 0")
                  (emitSideAscent bal.leftIdx leftRots)
                  (emitSideAscent bal.rightIdx rightRots)
              ]
          , GoMutate "__tree" (GoVar "__r")
          , rawGo (doneLabel <> ":")
          ]
    emitStep labelIdx = case _ of
      BuildLeaf (BuildDone true) -> Tuple labelIdx [ GoReturn (GoVar "__tree") ]
      BuildLeaf (BuildDone false) -> Tuple labelIdx [ GoReturn (rawGo "nil") ]
      BuildLeaf (BuildRecurse nextScalars insScalars) ->
        let
          doneLabel = "__done_ins_" <> show labelIdx
          skipNormLabel = "__skip_norm_" <> show labelIdx
          assignInsArgs = Array.zipWith (\idx e -> GoMutate ("__ins_arg_" <> show idx) e) ins.scalarIndices insScalars
          nextBindings = Array.mapWithIndex (\i e -> Tuple ("__next_" <> show i) e) nextScalars
          assignNexts = map (\(Tuple n e) -> GoAssign n e) nextBindings
          updateScalars = Array.zipWith (\idx (Tuple n _) -> GoMutate ("__arg" <> show idx) (GoVar n)) b.scalarIndices nextBindings
        in
          Tuple (labelIdx + 1)
            ( assignInsArgs
                <> emitInlineInsert doneLabel skipNormLabel
                <> [ GoIfElse (GoBinOp "!=" (GoVar "__tree") (rawGo "nil"))
                       [ GoMutate ("__tree.V" <> show bal.tagIdx) bal.guardTag ] []
                   , rawGo (skipNormLabel <> ":")
                   ]
                <> assignNexts
                <> updateScalars
            )
      BuildBranch cond yes no ->
        let
          Tuple idx1 yesStmts = emitStep labelIdx yes
          Tuple idx2 noStmts = emitStep idx1 no
        in Tuple idx2 [ GoIfElse cond yesStmts noStmts ]
    Tuple _ stepStmts = emitStep 0 b.body
  in
    GoFunctionDecl
      { name: generated owner buildFastName
      , params
      , result: spec.goType
      , body: GoBlock
          ([ GoIfElse (GoBinOp "!=" (GoVar "__tree") (rawGo "nil"))
               [ GoReturn (GoCall (GoRef (SymbolReference (generated owner b.fn.native))) fallbackArgs) ] []
           , rawGo ("var __slab []" <> structTypeStr)
           , rawGo "var __pos int"
           , rawGo ("var __path [64]" <> ptrTypeStr)
           , rawGo "var __dirMask uint64"
           , rawGo "var __depth int"
           , rawGo ("var __cur " <> ptrTypeStr)
           , rawGo ("var __r " <> ptrTypeStr)
           , rawGo ("var __p " <> ptrTypeStr)
           ] <> insArgDecls <> [ GoForRange "" stepStmts ])
      }
