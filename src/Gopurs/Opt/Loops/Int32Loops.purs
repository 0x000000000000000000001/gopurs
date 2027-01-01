module Gopurs.Opt.Loops.Int32Loops
  ( loop
  , module ExprCollapseExport
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (all, any, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String (Pattern(..), contains)
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..))
import Gopurs.Ast.GoFunctions (Parameters, iterationBindings)
import Gopurs.Ast.Walk (anyGoExprChild, isSimpleIdent, rawBraceBalance)
import Gopurs.Opt.Loops.Int32Loops.ExprCollapse (arithmetic, cast, constPosDiv, constPosMod, hoistInvariantArrays, hoistInvariantArraysReturn, identTokens, matchGuardedMul, mentionsIdent, normalized, parseDiscardRaw, rewrite, slot)
import Gopurs.Opt.Loops.Int32Loops.ExprCollapse (collapseDecls) as ExprCollapseExport

-- | Int's public representation remains int64: zshr and bottom / -1 can produce
-- | values outside the signed 32-bit range. Version only scalar tail loops whose
-- | selected slots (scalar Int64 params or flattened native record leaf fields)
-- | are written by proven narrowing operations (including through proven-normalized
-- | local branch temporaries). Check their initial values once, then keep slots
-- | and iteration aliases native inside the loop. Also prove non-negativity on
-- | monotonic int32 loop counters used with positive constant div/mod to avoid
-- | per-iteration Euclidean sign checks, and hoist loop-invariant Value array
-- | representation dispatches out of pure tail loops.
loop :: String -> Parameters -> GoType -> Array GoExpr -> GoExpr
loop label params result statements =
  let
    originalLoop = hoistInvariantArrays label params [] result (iterationBindings params <> statements)
  in
    if not (supportedResult result) || hasLinearStringAccum params statements || hasNativeSliceIndex statements then originalLoop
    else
      let
        expanded = expandRecordSlots label params statements
        { promoted, normTemps } = analyzeInt32Slots label expanded.params expanded.statements
      in
        case Array.uncons promoted of
          Just { head, tail } ->
            let
              nonNeg = analyzeNonNegative label promoted expanded.statements
              initOf name = fromMaybe (GoVar (slot name)) (Map.lookup name expanded.initExpr)
              fits name =
                if Set.member name nonNeg then
                  GoBinOp "<=" (cast "uint64" (initOf name)) (GoInt top)
                else
                  GoBinOp "==" (initOf name) (cast "int64" (cast "int32" (initOf name)))
              guard = foldl (GoBinOp "&&") (fits head) (map fits tail)
              initialPromoted = map (\name -> GoAssign (slot name) (cast "int32" (initOf name))) promoted
              initialUnpromotedLeaves = Array.mapMaybe (\(Tuple name _) ->
                if Set.member name expanded.recordLeaves && not (Array.elem name promoted) then
                  Just (GoAssign (slot name) (initOf name))
                else Nothing) expanded.params
              initial = initialPromoted <> initialUnpromotedLeaves
              aliases = Array.concatMap (\param@(Tuple name _) ->
                if Array.elem name promoted then [ GoAssign name (GoVar (slot name)) ]
                else iterationBindings [ param ]) expanded.params
              rewritten = aliases <> map (rewrite promoted nonNeg normTemps) expanded.statements
              fastBranch = hoistInvariantArraysReturn label expanded.params initial result rewritten
            in
              -- Rename loop-local labels so the fast int32 branch runs inline
              -- without a closure IIFE (which Go refuses to inline above cost 80),
              -- falling back to an IIFE only on opaque multiline GoRaw labels.
              GoIfElse guard fastBranch [ originalLoop ]
          Nothing ->
            originalLoop

supportedResult :: GoType -> Boolean
supportedResult = case _ of
  TypeInt64 -> true
  TypeRecord _ -> true
  TypeBool -> true
  TypeFloat64 -> true
  TypeString -> true
  _ -> false

-- | Leave loops with linear string-concatenation accumulators in single-loop form
-- | so LinearStringBuilder, zero-copy spans, and StringWriterSpec can promote them
-- | instead of duplicating them behind an Int32Loops closure.
hasLinearStringAccum :: Parameters -> Array GoExpr -> Boolean
hasLinearStringAccum params stmts =
  let
    strSlots = Set.fromFoldable $ Array.mapMaybe
      (\(Tuple name ty) -> if ty == TypeString then Just (slot name) else Nothing)
      params
    hasConcat = case _ of
      GoCall (GoSelector (GoVar "gopurs_runtime") m) _ ->
        m == "ConcatString" || m == "ConcatString3" || m == "ConcatString4"
      _ -> false
    check = case _ of
      GoMutate k rhs | Set.member k strSlots -> hasConcat rhs
      GoBlock ss -> any check ss
      GoIfElse _ y n -> any check y || any check n
      _ -> false
  in
    not (Set.isEmpty strSlots) && any check stmts

-- | Leave loops that directly index native Go slices in single-loop form so
-- | STArrayLoops/CountedOpt (subslice bounds-check elimination) and SimdLoops
-- | (vectorization) optimize the loop instead of being shadowed by an Int32Loops IIFE.
hasNativeSliceIndex :: Array GoExpr -> Boolean
hasNativeSliceIndex = any check
  where
  check = case _ of
    GoIndex obj (GoInt 0) -> check obj
    GoIndex _ _ -> true
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    other -> anyGoExprChild check other

mentionsRecordIdent :: String -> String -> Boolean
mentionsRecordIdent recName text =
  let prefix = Pattern (recName <> "_rf_")
  in any (\tok -> tok == recName || tok == slot recName || String.indexOf prefix tok == Just 0) (identTokens text)

parseVarInt64Decl :: GoExpr -> Maybe String
parseVarInt64Decl = case _ of
  GoRaw { text, imports } | Array.null imports -> do
    rest <- String.stripPrefix (Pattern "var ") text
    name <- String.stripSuffix (Pattern " int64") rest
    if isSimpleIdent name then Just name else Nothing
  _ -> Nothing

-- | Collect locally declared int64 temporaries (e.g. ControlExprs branch temps
-- | `var __tN int64`) with strict scope dominance: a variable is only admitted
-- | when declared once inside the loop body, never referenced outside its active
-- | declaration scope, and never mentioned in arbitrary GoRaw code.
type TempScan =
  { scopes :: Array (Set String)
  , declared :: Set String
  , tainted :: Set String
  , writes :: Map String (Array GoExpr)
  , raws :: Array String
  }

collectLocalTemps :: Set String -> Array GoExpr -> Map String (Array GoExpr)
collectLocalTemps reserved stmts =
  let
    emptyState :: TempScan
    emptyState =
      { scopes: [ Set.empty ]
      , declared: Set.empty
      , tainted: reserved
      , writes: Map.empty
      , raws: []
      }
    inScope name state = any (Set.member name) state.scopes
    pushScope state = state { scopes = Array.snoc state.scopes Set.empty }
    popScope state = case Array.unsnoc state.scopes of
      Just { init } | not (Array.null init) -> state { scopes = init }
      _ -> state
    applyRawScopeBalance bal state =
      let
        pops = max 0 (-bal.minDelta)
        pushes = bal.endDelta + pops
        popN k st = if k <= 0 then st else popN (k - 1) (popScope st)
        pushN k st = if k <= 0 then st else pushN (k - 1) (pushScope st)
      in pushN pushes (popN pops state)
    declare name state =
      if Set.member name state.declared || Set.member name state.tainted then
        state { tainted = Set.insert name state.tainted }
      else
        let
          scopes' = case Array.unsnoc state.scopes of
            Just { init, last } -> Array.snoc init (Set.insert name last)
            Nothing -> [ Set.singleton name ]
        in
          state
            { scopes = scopes'
            , declared = Set.insert name state.declared
            , writes = Map.insertWith (<>) name [] state.writes
            }
    recordWrite name rhs state =
      if not (inScope name state) then state { tainted = Set.insert name state.tainted }
      else state { writes = Map.insertWith (<>) name [ rhs ] state.writes }
    useVar name state =
      if Set.member name state.declared && not (inScope name state) then
        state { tainted = Set.insert name state.tainted }
      else state
    walkExpr expr state = case expr of
      GoVar name -> useVar name state
      GoString _ -> state
      GoInt _ -> state
      GoCall fn args -> foldl (flip walkExpr) (walkExpr fn state) args
      GoSelector obj _ -> walkExpr obj state
      GoBinOp _ l r -> walkExpr r (walkExpr l state)
      GoPrefixOp _ v -> walkExpr v state
      GoTypeAssertion v _ -> walkExpr v state
      GoIndex obj idx -> walkExpr idx (walkExpr obj state)
      GoStructAccess obj _ -> walkExpr obj state
      GoStructValue _ _ args -> foldl (flip walkExpr) state args
      GoRecordFieldAccess obj _ -> walkExpr obj state
      GoRecordDict _ props -> foldl (\s (Tuple _ v) -> walkExpr v s) state props
      GoRecordUpdateNative _ obj updates ->
        foldl (\s (Tuple _ v) -> walkExpr v s) (walkExpr obj state) updates
      GoRaw { text } -> state { raws = Array.snoc state.raws text }
      _ -> state
    walkStmt stmt state = case stmt of
      GoRaw { text, imports } | Array.null imports ->
        case parseVarInt64Decl stmt of
          Just name -> declare name state
          Nothing -> case parseDiscardRaw stmt of
            Just _ -> state
            Nothing ->
              let t = String.trim text
              in
                if t == "{" then pushScope state
                else if t == "}" then popScope state
                else
                  let
                    s1 = state { raws = Array.snoc state.raws text }
                  in
                    if String.indexOf (Pattern "case ") t == Just 0 || t == "default:" then
                      pushScope (popScope s1)
                    else
                      applyRawScopeBalance (rawBraceBalance text) s1
      GoRaw { text } ->
        applyRawScopeBalance (rawBraceBalance text) (state { raws = Array.snoc state.raws text })
      GoAssign name rhs ->
        let s1 = walkExpr rhs state
            s2 = declare name s1
        in recordWrite name rhs s2
      GoMutate name rhs ->
        let s1 = walkExpr rhs state
        in recordWrite name rhs s1
      GoReturn value -> walkExpr value state
      GoContinue _ -> state
      GoBlock inner -> popScope (foldl (flip walkStmt) (pushScope state) inner)
      GoIfElse cond yes no ->
        let sCond = walkExpr cond state
            sYes = popScope (foldl (flip walkStmt) (pushScope sCond) yes)
        in popScope (foldl (flip walkStmt) (pushScope sYes) no)
      other -> walkExpr other state
    finalState = foldl (flip walkStmt) emptyState stmts
    mentionedInRaw name = any (\text -> contains (Pattern name) text) finalState.raws
  in
    Map.filterWithKey (\name _ -> not (Set.member name finalState.tainted) && not (mentionedInRaw name)) finalState.writes

-- ---------------------------------------------------------------------------
-- Native Record Loop-Slot Scalarization
-- ---------------------------------------------------------------------------
-- Scalarize pure flat or nested TypeRecord loop parameters into per-leaf
-- scalar slots inside the fast path so Int64 record fields participate in
-- Int32 narrowing and stay in registers without rebuilding structs per step.

type RecordLeaf =
  { path :: Array String
  , fieldVar :: String
  , leafTy :: GoType
  }

type ExpandedLoop =
  { params :: Parameters
  , statements :: Array GoExpr
  , initExpr :: Map String GoExpr
  , recordLeaves :: Set String
  }

flattenRecord :: String -> GoType -> Maybe (Array RecordLeaf)
flattenRecord recName rootTy = do
  rawLeaves <- go [] rootTy
  let count = Array.length rawLeaves
  if count < 1 || count > 16 || not (any (\l -> l.leafTy == TypeInt64) rawLeaves) then Nothing
  else Just (Array.mapWithIndex (\idx l -> { path: l.path, fieldVar: recName <> "_rf_" <> show idx, leafTy: l.leafTy }) rawLeaves)
  where
  go prefix = case _ of
    TypeRecord fields | not (Array.null fields) ->
      map Array.concat (traverse (\(Tuple k ty) -> go (Array.snoc prefix k) ty) fields)
    TypeRecord _ -> Nothing
    leafTy -> Just [ { path: prefix, leafTy } ]

extractFieldPath :: String -> GoExpr -> Maybe (Array String)
extractFieldPath recName = case _ of
  GoVar v | v == recName -> Just []
  GoRecordFieldAccess inner prop -> map (\p -> Array.snoc p prop) (extractFieldPath recName inner)
  _ -> Nothing

fieldAccessChain :: GoExpr -> Array String -> GoExpr
fieldAccessChain = foldl GoRecordFieldAccess

decomposeRecordUpdate :: String -> Array String -> GoType -> GoExpr -> Maybe (Array (Tuple (Array String) GoExpr))
decomposeRecordUpdate recName expectedPath expectedTy expr = case expectedTy of
  TypeRecord fields ->
    if extractFieldPath recName expr == Just expectedPath then Just []
    else case expr of
      GoRecordUpdateNative uTy base updates
        | uTy == expectedTy && extractFieldPath recName base == Just expectedPath ->
            let keys = map fst updates
                fieldMap = Map.fromFoldable fields
            in
              if Array.length (Array.nub keys) /= Array.length keys then Nothing
              else map Array.concat (traverse (\(Tuple k val) -> do
                fTy <- Map.lookup k fieldMap
                decomposeRecordUpdate recName (Array.snoc expectedPath k) fTy val) updates)
      GoRecordDict dTy props
        | dTy == expectedTy && Array.length props == Array.length fields ->
            let keys = map fst props
                fieldMap = Map.fromFoldable fields
            in
              if Array.length (Array.nub keys) /= Array.length keys then Nothing
              else map Array.concat (traverse (\(Tuple k val) -> do
                fTy <- Map.lookup k fieldMap
                decomposeRecordUpdate recName (Array.snoc expectedPath k) fTy val) props)
      _ -> Nothing
  _ -> Just [ Tuple expectedPath expr ]

reconstructRecord :: Array String -> GoType -> Map (Array String) String -> Maybe GoExpr
reconstructRecord prefix ty leafMap = case ty of
  TypeRecord fields -> do
    props <- traverse (\(Tuple k fTy) -> do
      val <- reconstructRecord (Array.snoc prefix k) fTy leafMap
      pure (Tuple k val)) fields
    pure (GoRecordDict ty props)
  _ -> map GoVar (Map.lookup prefix leafMap)

subRecordType :: Array String -> GoType -> Maybe GoType
subRecordType path ty = case Array.uncons path of
  Nothing -> Just ty
  Just { head, tail } -> case ty of
    TypeRecord fields -> do
      nextTy <- Map.lookup head (Map.fromFoldable fields)
      subRecordType tail nextTy
    _ -> Nothing

inspectRecordParam :: String -> String -> GoType -> Array GoExpr -> Maybe (Array (Array (Tuple (Array String) GoExpr)))
inspectRecordParam label recName recTy statements = map Array.concat (traverse goStmt statements)
  where
  reserved v = v == recName || v == slot recName || String.indexOf (Pattern (recName <> "_rf_")) v == Just 0
  manyStmts xs = map Array.concat (traverse goStmt xs)
  manyExprs xs = map Array.concat (traverse goExpr xs)
  goExpr = case _ of
    GoVar v | v == slot recName || String.indexOf (Pattern (recName <> "_rf_")) v == Just 0 -> Nothing
    GoVar _ -> Just []
    GoString _ -> Just []
    GoInt _ -> Just []
    GoRaw code
      | mentionsRecordIdent recName code.text -> Nothing
      | otherwise -> Just []
    GoCall fn args -> manyExprs (Array.cons fn args)
    GoSelector obj _ -> goExpr obj
    GoRecordFieldAccess obj _ -> goExpr obj
    GoRecordDict _ props | not (Array.null props) -> manyExprs (map snd props)
    GoRecordUpdateNative _ obj updates -> manyExprs (Array.cons obj (map snd updates))
    GoBinOp _ l r -> manyExprs [ l, r ]
    GoPrefixOp _ v -> goExpr v
    GoTypeAssertion v _ -> goExpr v
    GoIndex obj idx -> manyExprs [ obj, idx ]
    _ -> Nothing
  goStmt = case _ of
    GoRaw code ->
      case parseDiscardRaw (GoRaw code) of
        Just _ -> Just []
        Nothing ->
          if mentionsRecordIdent recName code.text then Nothing
          else Just []
    GoAssign target _ | reserved target -> Nothing
    GoAssign _ val -> goExpr val
    GoMutate target val
      | target == recName || String.indexOf (Pattern (recName <> "_rf_")) target == Just 0 -> Nothing
      | target == slot recName -> do
          leafUpdates <- decomposeRecordUpdate recName [] recTy val
          _ <- manyExprs (map snd leafUpdates)
          Just [ leafUpdates ]
      | otherwise -> goExpr val
    GoContinue target -> if target == label then Just [] else Nothing
    GoReturn val -> goExpr val
    GoBlock inner -> manyStmts inner
    GoIfElse cond yes no -> do
      _ <- goExpr cond
      y <- manyStmts yes
      n <- manyStmts no
      Just (y <> n)
    other -> goExpr other

rewriteForScalarizedRecord :: String -> GoType -> Array RecordLeaf -> Set (Array String) -> Array GoExpr -> Array GoExpr
rewriteForScalarizedRecord recName recTy leaves touchedPaths = map goStmt
  where
  leafMap = Map.fromFoldable (map (\l -> Tuple l.path l.fieldVar) leaves)
  goExpr expr = case extractFieldPath recName expr of
    Just path -> case Map.lookup path leafMap of
      Just fieldVar -> GoVar fieldVar
      Nothing -> case subRecordType path recTy of
        Just subTy -> fromMaybe expr (reconstructRecord path subTy leafMap)
        Nothing -> expr
    Nothing -> case expr of
      GoCall fn args -> GoCall (goExpr fn) (map goExpr args)
      GoSelector obj f -> GoSelector (goExpr obj) f
      GoRecordFieldAccess obj f -> GoRecordFieldAccess (goExpr obj) f
      GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
      GoRecordUpdateNative ty obj updates ->
        GoRecordUpdateNative ty (goExpr obj) (map (\(Tuple k v) -> Tuple k (goExpr v)) updates)
      GoBinOp op l r -> GoBinOp op (goExpr l) (goExpr r)
      GoPrefixOp op v -> GoPrefixOp op (goExpr v)
      GoTypeAssertion v ty -> GoTypeAssertion (goExpr v) ty
      GoIndex obj idx -> GoIndex (goExpr obj) (goExpr idx)
      other -> other
  goStmt = case _ of
    GoMutate target val | target == slot recName ->
      case decomposeRecordUpdate recName [] recTy val of
        Just leafUpdates ->
          let
            updatedSet = Set.fromFoldable (map fst leafUpdates)
            written = Array.mapMaybe (\(Tuple path rhs) ->
              map (\fv -> GoMutate (slot fv) (goExpr rhs)) (Map.lookup path leafMap)) leafUpdates
            preserved = Array.mapMaybe (\l ->
              if Set.member l.path touchedPaths && not (Set.member l.path updatedSet) then
                Just (GoMutate (slot l.fieldVar) (GoVar l.fieldVar))
              else Nothing) leaves
          in
            GoBlock (written <> preserved)
        Nothing -> GoMutate target (goExpr val)
    GoAssign target val -> GoAssign target (goExpr val)
    GoMutate target val -> GoMutate target (goExpr val)
    GoReturn val -> GoReturn (goExpr val)
    GoBlock inner -> GoBlock (map goStmt inner)
    GoIfElse cond yes no -> GoIfElse (goExpr cond) (map goStmt yes) (map goStmt no)
    other -> goExpr other

expandRecordSlots :: String -> Parameters -> Array GoExpr -> ExpandedLoop
expandRecordSlots label params statements =
  foldl step { params: [], statements, initExpr: Map.empty, recordLeaves: Set.empty } params
  where
  step acc param@(Tuple name ty) = case ty of
    TypeRecord _ -> case tryScalarize name ty acc.statements of
      Just { leaves, stmts' } ->
        let
          newParams = map (\l -> Tuple l.fieldVar l.leafTy) leaves
          newInits = foldl (\m l -> Map.insert l.fieldVar (fieldAccessChain (GoVar (slot name)) l.path) m) acc.initExpr leaves
          newLeafSet = foldl (\s l -> Set.insert l.fieldVar s) acc.recordLeaves leaves
        in
          { params: acc.params <> newParams
          , statements: stmts'
          , initExpr: newInits
          , recordLeaves: newLeafSet
          }
      Nothing -> acc { params = Array.snoc acc.params param }
    _ -> acc { params = Array.snoc acc.params param }
  tryScalarize recName recTy stmts = do
    leaves <- flattenRecord recName recTy
    allWrites <- inspectRecordParam label recName recTy stmts
    if Array.null allWrites then Nothing
    else
      let touchedPaths = Set.fromFoldable (Array.concatMap (map fst) allWrites)
      in
        if not (any (\l -> l.leafTy == TypeInt64 && Set.member l.path touchedPaths) leaves) then Nothing
        else Just { leaves, stmts': rewriteForScalarizedRecord recName recTy leaves touchedPaths stmts }

-- | Fail closed on opaque references, shadowing, closures, nested loops and
-- | unrecognized AST forms. Collects all RHS expressions assigned to `slot name`.
inspectParam :: String -> String -> Array GoExpr -> Maybe (Array GoExpr)
inspectParam label name statements = map Array.concat (traverse go statements)
  where
  reserved value = value == name || value == slot name
  many values = map Array.concat (traverse go values)
  go = case _ of
    GoVar value | value == slot name -> Nothing
    GoVar _ -> Just []
    GoString _ -> Just []
    GoInt _ -> Just []
    GoRaw code | mentionsIdent name code.text -> Nothing
    GoRaw _ -> Just []
    GoAssign target _ | reserved target -> Nothing
    GoAssign _ value -> go value
    GoMutate target value
      | target == name -> Nothing
      | target == slot name -> map (Array.cons value) (go value)
      | otherwise -> go value
    GoContinue target -> if target == label then Just [] else Nothing
    expr | Just { left, right } <- matchGuardedMul expr -> many [ left, right ]
    GoCall fn args -> many (Array.cons fn args)
    GoSelector obj _ -> go obj
    GoStructAccess obj _ -> go obj
    GoStructValue _ _ args -> many args
    GoRecordFieldAccess obj _ -> go obj
    GoRecordDict _ props | not (Array.null props) -> many (map snd props)
    GoRecordUpdateNative _ obj updates -> many (Array.cons obj (map snd updates))
    GoBinOp _ left right -> many [ left, right ]
    GoPrefixOp _ value -> go value
    GoTypeAssertion value _ -> go value
    GoIndex obj index -> many [ obj, index ]
    GoReturn value -> go value
    GoBlock values -> many values
    GoIfElse cond yes no -> many (Array.cons cond (yes <> no))
    _ -> Nothing

-- ---------------------------------------------------------------------------
-- Non-Negativity Proof for Monotonic Int32 Counters Used in Positive Div/Mod
-- ---------------------------------------------------------------------------
-- Prove that a promoted int32 loop slot stays in [0, MaxInt32] throughout the
-- loop when its entry guard requires `uint64(init) <= MaxInt32`. Only applied
-- to slots actually consumed by positive constant IntModPos/IntDivPos so
-- negative inputs to other loops keep taking the int32 fast path.

extractConstInt :: GoExpr -> Maybe Int
extractConstInt = case _ of
  GoInt value -> Just value
  GoCall (GoVar "int64") [ GoInt value ] -> Just value
  _ -> Nothing

usesConstPosDivMod :: String -> Array GoExpr -> Boolean
usesConstPosDivMod name = any walk
  where
  walk expr = case constPosMod expr of
    Just { left } | left == GoVar name -> true
    _ -> case constPosDiv expr of
      Just { left } | left == GoVar name -> true
      _ -> case expr of
        GoFor _ _ -> false
        GoForRange _ _ -> false
        GoFuncBlock _ _ _ -> false
        GoFuncLit _ _ _ _ -> false
        other -> anyGoExprChild walk other

parseLabelRaw :: GoExpr -> Maybe String
parseLabelRaw = case _ of
  GoRaw { text, imports } | Array.null imports -> do
    lbl <- String.stripSuffix (Pattern ":") text
    if isSimpleIdent lbl then Just lbl else Nothing
  _ -> Nothing

parseGotoRaw :: GoExpr -> Maybe String
parseGotoRaw = case _ of
  GoRaw { text, imports } | Array.null imports -> do
    lbl <- String.stripPrefix (Pattern "goto ") text
    if isSimpleIdent lbl then Just lbl else Nothing
  _ -> Nothing

collectExitLabels :: Array GoExpr -> Set String
collectExitLabels stmts = Set.fromFoldable (Array.mapMaybe check (Array.range 0 (Array.length stmts - 1)))
  where
  check idx = do
    stmt <- Array.index stmts idx
    lbl <- parseLabelRaw stmt
    let tailStmts = Array.drop (idx + 1) stmts
    if isStraightExit tailStmts then Just lbl else Nothing
  isStraightExit tailStmts = case Array.last tailStmts of
    Just (GoReturn _) -> all safeExitStmt tailStmts
    _ -> false
  safeExitStmt = case _ of
    GoReturn _ -> true
    GoRaw { text, imports } | Array.null imports ->
      text == "{" || text == "}" || String.indexOf (Pattern "_ = ") text == Just 0
    _ -> false

isExitingBranch :: Set String -> Array GoExpr -> Boolean
isExitingBranch exitLabels yes =
  not (any hasLoopEffect yes) && case Array.last yes of
    Just (GoReturn _) -> true
    Just stmt -> case parseGotoRaw stmt of
      Just lbl -> Set.member lbl exitLabels
      Nothing -> false
    Nothing -> false
  where
  hasLoopEffect = case _ of
    GoContinue _ -> true
    GoMutate target _ | contains (Pattern "_loop") target -> true
    GoBlock inner -> any hasLoopEffect inner
    GoIfElse _ y n -> any hasLoopEffect y || any hasLoopEffect n
    _ -> false

dominatingExitConds :: Array GoExpr -> Array GoExpr
dominatingExitConds stmts = go 0 []
  where
  exitLabels = collectExitLabels stmts
  go idx acc = case Array.index stmts idx of
    Nothing -> acc
    Just stmt -> case stmt of
      GoRaw { text, imports } | Array.null imports ->
        if text == "{" || text == "}"
          || String.indexOf (Pattern "var ") text == Just 0
          || String.indexOf (Pattern "_ = ") text == Just 0
        then go (idx + 1) acc
        else acc
      GoIfElse cond yes [] | isExitingBranch exitLabels yes ->
        go (idx + 1) (Array.snoc acc cond)
      _ -> acc

analyzeNonNegative :: String -> Array String -> Array GoExpr -> Set String
analyzeNonNegative label promoted statements =
  let
    exitConds = dominatingExitConds statements
    stepSub name expr = case arithmetic expr of
      Just { operator: "-", left: GoVar v, right } | v == name ->
        case extractConstInt right of
          Just step | step >= 1 -> Just step
          _ -> Nothing
      _ -> Nothing
    stepAdd name expr = case arithmetic expr of
      Just { operator: "+", left: GoVar v, right } | v == name ->
        case extractConstInt right of
          Just step | step >= 1 -> Just step
          _ -> Nothing
      Just { operator: "+", left, right: GoVar v } | v == name ->
        case extractConstInt left of
          Just step | step >= 1 -> Just step
          _ -> Nothing
      _ -> Nothing
    countdownGuard name step = case _ of
      GoBinOp "==" (GoVar v) rhs | v == name -> extractConstInt rhs == Just 0 && step == 1
      GoBinOp "==" lhs (GoVar v) | v == name -> extractConstInt lhs == Just 0 && step == 1
      GoBinOp "<=" (GoVar v) rhs | v == name -> case extractConstInt rhs of
        Just k -> k >= step - 1
        Nothing -> false
      GoBinOp ">=" lhs (GoVar v) | v == name -> case extractConstInt lhs of
        Just k -> k >= step - 1
        Nothing -> false
      GoBinOp "<" (GoVar v) rhs | v == name -> case extractConstInt rhs of
        Just k -> k >= step
        Nothing -> false
      GoBinOp ">" lhs (GoVar v) | v == name -> case extractConstInt lhs of
        Just k -> k >= step
        Nothing -> false
      _ -> false
    countupGuard name step = case _ of
      GoBinOp ">=" (GoVar v) rhs | v == name -> case extractConstInt rhs of
        Just k -> k >= 0 && k <= top - step
        Nothing -> false
      GoBinOp "<=" lhs (GoVar v) | v == name -> case extractConstInt lhs of
        Just k -> k >= 0 && k <= top - step
        Nothing -> false
      GoBinOp ">" (GoVar v) rhs | v == name -> case extractConstInt rhs of
        Just k -> k >= 0 && k <= top - step - 1
        Nothing -> false
      GoBinOp "<" lhs (GoVar v) | v == name -> case extractConstInt lhs of
        Just k -> k >= 0 && k <= top - step - 1
        Nothing -> false
      _ -> false
    qualifies name =
      if not (usesConstPosDivMod name statements) then false
      else case inspectParam label name statements of
        Just writes | not (Array.null writes) ->
          let
            downOk = case traverse (stepSub name) writes of
              Just steps ->
                let maxStep = foldl max 1 steps
                in any (countdownGuard name maxStep) exitConds
              Nothing -> false
            upOk = case traverse (stepAdd name) writes of
              Just steps ->
                let maxStep = foldl max 1 steps
                in any (countupGuard name maxStep) exitConds
              Nothing -> false
          in
            downOk || upOk
        _ -> false
  in
    Set.fromFoldable (Array.filter qualifies promoted)

analyzeInt32Slots :: String -> Parameters -> Array GoExpr -> { promoted :: Array String, normTemps :: Set String }
analyzeInt32Slots label params statements =
  let
    reserved = Set.fromFoldable (Array.concatMap (\(Tuple n _) -> [ n, slot n ]) params)
    tempWrites = collectLocalTemps reserved statements
    paramWrites :: Map String (Array GoExpr)
    paramWrites = Map.fromFoldable (Array.mapMaybe (\(Tuple name ty) ->
      if ty /= TypeInt64 then Nothing
      else case inspectParam label name statements of
        Just writes | not (Array.null writes) -> Just (Tuple name writes)
        _ -> Nothing) params)
    initialParams = Set.fromFoldable (Map.keys paramWrites)
    initialTemps = Set.fromFoldable (Map.keys tempWrites)
    exprNorm pSet tSet expr = case expr of
      GoVar v -> Set.member v pSet || Set.member v tSet
      GoCall (GoVar "int64") [ inner ] -> normalized expr || exprNorm pSet tSet inner
      _ -> normalized expr
    fixpoint pSet tSet =
      let
        tSet' = Set.filter (\t -> all (exprNorm pSet tSet) (fromMaybe [] (Map.lookup t tempWrites))) tSet
        pSet' = Set.filter (\p -> all (exprNorm pSet tSet') (fromMaybe [] (Map.lookup p paramWrites))) pSet
      in
        if pSet' == pSet && tSet' == tSet then { pSet, tSet }
        else fixpoint pSet' tSet'
    { pSet, tSet } = fixpoint initialParams initialTemps
    promoted = Array.mapMaybe (\(Tuple name _) -> if Set.member name pSet then Just name else Nothing) params
  in
    { promoted, normTemps: tSet }
