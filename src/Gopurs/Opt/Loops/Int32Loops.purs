module Gopurs.Opt.Loops.Int32Loops (loop, collapseDecls) where

import Prelude
import Data.Array as Array
import Data.Enum (fromEnum)
import Data.Foldable (all, any, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String (Pattern(..), contains)
import Data.String.CodePoints as CodePoints
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoFunctions (Parameters, iterationBindings)

-- Int's public representation remains int64: zshr and bottom / -1 can produce
-- values outside the signed 32-bit range. Version only scalar tail loops whose
-- selected slots (scalar Int64 params or flattened native record leaf fields)
-- are written by proven narrowing operations (including through proven-normalized
-- local branch temporaries). Check their initial values once, then keep slots
-- and iteration aliases native inside the loop. Also prove non-negativity on
-- monotonic int32 loop counters used with positive constant div/mod to avoid
-- per-iteration Euclidean sign checks, and hoist loop-invariant Value array
-- representation dispatches out of pure tail loops.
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

-- Leave loops with linear string-concatenation accumulators in single-loop form
-- so LinearStringBuilder, zero-copy spans, and StringWriterSpec can promote them
-- instead of duplicating them behind an Int32Loops closure.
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

-- Leave loops that directly index native Go slices in single-loop form so
-- STArrayLoops/CountedOpt (subslice bounds-check elimination) and SimdLoops
-- (vectorization) optimize the loop instead of being shadowed by an Int32Loops IIFE.
hasNativeSliceIndex :: Array GoExpr -> Boolean
hasNativeSliceIndex = any check
  where
  check = case _ of
    GoIndex obj (GoInt 0) -> check obj
    GoIndex _ _ -> true
    GoBlock ss -> any check ss
    GoIfElse c y n -> check c || any check y || any check n
    GoFor _ ss -> any check ss
    GoForRange _ ss -> any check ss
    GoAssign _ e -> check e
    GoMutate _ e -> check e
    GoReturn e -> check e
    GoCall fn args -> check fn || any check args
    GoBinOp _ l r -> check l || check r
    GoPrefixOp _ e -> check e
    GoSelector e _ -> check e
    GoStructAccess e _ -> check e
    GoStructValue _ _ args -> any check args
    GoConstructor _ _ _ args -> any check args
    GoRecordDict _ ps -> any (check <<< snd) ps
    GoRecordUpdateNative _ o ps -> check o || any (check <<< snd) ps
    _ -> false

slot :: String -> String
slot name = name <> "_loop"

cast :: String -> GoExpr -> GoExpr
cast name value = GoCall (GoVar name) [ value ]

arithmetic :: GoExpr -> Maybe { operator :: String, left :: GoExpr, right :: GoExpr }
arithmetic = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") name) [ left, right ]
    | name == "IntAdd" -> Just { operator: "+", left, right }
    | name == "IntSub" -> Just { operator: "-", left, right }
    | name == "IntBitAnd" -> Just { operator: "&", left, right }
    | name == "IntBitOr" -> Just { operator: "|", left, right }
    | name == "IntBitXor" -> Just { operator: "^", left, right }
  _ -> Nothing

constPosMod :: GoExpr -> Maybe { left :: GoExpr, divisor :: Int }
constPosMod = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntModPos64") [ left, GoCall (GoVar "int64") [ GoInt d ] ]
    | d > 0 && signedLiteral d -> Just { left, divisor: d }
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntModPos64") [ left, GoInt d ]
    | d > 0 && signedLiteral d -> Just { left, divisor: d }
  _ -> Nothing

constPosDiv :: GoExpr -> Maybe { left :: GoExpr, divisor :: Int }
constPosDiv = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntDivPos64") [ left, GoCall (GoVar "int64") [ GoInt d ] ]
    | d > 0 && signedLiteral d -> Just { left, divisor: d }
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntDivPos64") [ left, GoInt d ]
    | d > 0 && signedLiteral d -> Just { left, divisor: d }
  _ -> Nothing

powerOfTwoMask :: GoExpr -> Maybe { left :: GoExpr, mask :: Int }
powerOfTwoMask = case _ of
  GoBinOp "&" left (GoInt mask) | mask >= 0 && signedLiteral mask -> Just { left, mask }
  _ -> Nothing

matchGuardedMul :: GoExpr -> Maybe { left :: GoExpr, right :: GoExpr }
matchGuardedMul = case _ of
  GoCall
    (GoFuncBlock [ Tuple "guardedLeft" TypeInt64, Tuple "guardedRight" TypeInt64 ]
      [ GoIfElse _ [ GoReturn (GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "*" (GoVar "guardedLeft") (GoVar "guardedRight") ] ]) ] []
      , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "IntMulSlow") [ GoVar "guardedLeft", GoVar "guardedRight" ])
      ]
      TypeInt64)
    [ left, right ] -> Just { left, right }
  _ -> Nothing

smallInt21Lit :: GoExpr -> Maybe Int
smallInt21Lit = case _ of
  GoInt value | value >= -2097152 && value <= 2097152 -> Just value
  GoCall (GoVar "int64") [ GoInt value ] | value >= -2097152 && value <= 2097152 -> Just value
  _ -> Nothing

-- Deliberately exclude general division, unsigned shifts and arbitrary
-- Int-returning calls. Types alone do not prove a signed 32-bit result.
normalized :: GoExpr -> Boolean
normalized expr = case expr of
  GoInt value -> signedLiteral value
  GoCall (GoVar "int64") [ GoInt value ] -> signedLiteral value
  GoCall (GoSelector (GoVar "gopurs_runtime") name) [ _, _ ]
    | name == "IntMul" || name == "IntMulExact32" -> true
  _ -> case matchGuardedMul expr of
    Just _ -> true
    Nothing -> case arithmetic expr of
      Just _ -> true
      Nothing -> case constPosMod expr of
        Just _ -> true
        Nothing -> case powerOfTwoMask expr of
          Just _ -> true
          Nothing -> false

-- PBO can fold zshr or bottom / -1 to an Int literal outside this range.
signedLiteral :: Int -> Boolean
signedLiteral value = value >= bottom && value <= top

isSimpleIdent :: String -> Boolean
isSimpleIdent text =
  let codes = map fromEnum (CodePoints.toCodePointArray text)
  in case Array.uncons codes of
    Just { head, tail } -> isStart head && all isRest tail
    Nothing -> false
  where
  isStart c = c == 95 || (c >= 65 && c <= 90) || (c >= 97 && c <= 122)
  isRest c = isStart c || (c >= 48 && c <= 57)

isIdentCharCode :: Int -> Boolean
isIdentCharCode c = c == 95 || (c >= 48 && c <= 57) || (c >= 65 && c <= 90) || (c >= 97 && c <= 122)

identTokens :: String -> Array String
identTokens text =
  let
    chars = CodePoints.toCodePointArray text
    step acc cp =
      if isIdentCharCode (fromEnum cp) then
        acc { cur = acc.cur <> CodePoints.singleton cp }
      else if acc.cur == "" then acc
      else { tokens: Array.snoc acc.tokens acc.cur, cur: "" }
    final = foldl step { tokens: [], cur: "" } chars
  in
    if final.cur == "" then final.tokens else Array.snoc final.tokens final.cur

mentionsIdent :: String -> String -> Boolean
mentionsIdent name text =
  any (\tok -> tok == name || tok == slot name) (identTokens text)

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

parseDiscardRaw :: GoExpr -> Maybe String
parseDiscardRaw = case _ of
  GoRaw { text, imports } | Array.null imports -> do
    name <- String.stripPrefix (Pattern "_ = ") text
    if isSimpleIdent name then Just name else Nothing
  _ -> Nothing

-- Collect locally declared int64 temporaries (e.g. ControlExprs branch temps
-- `var __tN int64`) with strict scope dominance: a variable is only admitted
-- when declared once inside the loop body, never referenced outside its active
-- declaration scope, and never mentioned in arbitrary GoRaw code.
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
              if text == "{" then pushScope state
              else if text == "}" then popScope state
              else state { raws = Array.snoc state.raws text }
      GoRaw { text } -> state { raws = Array.snoc state.raws text }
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

-- Fail closed on opaque references, shadowing, closures, nested loops and
-- unrecognized AST forms. Collects all RHS expressions assigned to `slot name`.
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
        GoCall fn args -> walk fn || any walk args
        GoSelector obj _ -> walk obj
        GoStructAccess obj _ -> walk obj
        GoStructValue _ _ args -> any walk args
        GoRecordFieldAccess obj _ -> walk obj
        GoRecordDict _ props -> any (walk <<< snd) props
        GoRecordUpdateNative _ obj updates -> walk obj || any (walk <<< snd) updates
        GoBinOp _ l r -> walk l || walk r
        GoPrefixOp _ v -> walk v
        GoTypeAssertion v _ -> walk v
        GoIndex obj idx -> walk obj || walk idx
        GoAssign _ v -> walk v
        GoMutate _ v -> walk v
        GoReturn v -> walk v
        GoBlock inner -> any walk inner
        GoIfElse c y n -> walk c || any walk y || any walk n
        _ -> false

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

children :: GoExpr -> Array GoExpr
children = case _ of
  GoCall fn args -> Array.cons fn args
  GoSelector obj _ -> [ obj ]
  GoRecordFieldAccess obj _ -> [ obj ]
  GoRecordDict _ props -> map snd props
  GoRecordUpdateNative _ obj updates -> Array.cons obj (map snd updates)
  GoBinOp _ left right -> [ left, right ]
  GoPrefixOp _ value -> [ value ]
  GoTypeAssertion value _ -> [ value ]
  GoIndex obj index -> [ obj, index ]
  _ -> []

readsNative :: Array String -> GoExpr -> Boolean
readsNative names = go
  where
  go (GoVar name) = Array.elem name names
  go expr = Array.any go (children expr)

known32 :: Array String -> Set String -> GoExpr -> Boolean
known32 names normTemps (GoVar name) = Array.elem name names || Set.member name normTemps
known32 _ _ expr = normalized expr

isRuntimeExpr :: GoExpr -> Boolean
isRuntimeExpr = case _ of
  GoVar _ -> true
  GoIndex _ _ -> true
  GoSelector _ _ -> true
  GoRecordFieldAccess _ _ -> true
  GoCall (GoVar name) [ arg ]
    | name == "int64" || name == "int32" || name == "int" || name == "uint64" || name == "uint32" -> isRuntimeExpr arg
  GoCall _ _ -> true
  GoBinOp _ l r -> isRuntimeExpr l || isRuntimeExpr r
  GoPrefixOp _ v -> isRuntimeExpr v
  _ -> false

comparison :: String -> Boolean
comparison op = Array.elem op [ "==", "!=", "<", "<=", ">", ">=" ]

rewrite :: Array String -> Set String -> Set String -> GoExpr -> GoExpr
rewrite names nonNeg normTemps = wide
  where
  narrow expr = case expr of
    GoVar name
      | Array.elem name names -> expr
      | Set.member name normTemps -> cast "int32" expr
    GoInt value | signedLiteral value -> cast "int32" expr
    GoCall (GoVar "int64") [ GoInt value ] -> narrow (GoInt value)
    _ -> case matchGuardedMul expr of
      Just { left, right }
        | Just c <- smallInt21Lit right, known32 names normTemps left, readsNative names left ->
            GoBinOp "*" (narrow left) (cast "int32" (GoInt c))
        | Just c <- smallInt21Lit left, known32 names normTemps right, readsNative names right ->
            GoBinOp "*" (cast "int32" (GoInt c)) (narrow right)
      _ -> case arithmetic expr of
        -- A native operand also prevents Go constant expressions overflowing at
        -- type checking time. Constant-only additions retain the runtime helper.
        Just { operator, left, right } | readsNative names expr ->
          GoBinOp operator (narrow left) (narrow right)
        _ -> case constPosMod expr of
          Just { left, divisor } | known32 names normTemps left ->
            case left of
              GoVar v | Set.member v nonNeg ->
                cast "int32" (GoBinOp "%" (cast "uint32" (GoVar v)) (cast "uint32" (GoInt divisor)))
              _ ->
                GoCall (GoSelector (GoVar "gopurs_runtime") "IntModPos32") [ narrow left, cast "int32" (GoInt divisor) ]
          _ -> case constPosDiv expr of
            Just { left, divisor } | known32 names normTemps left ->
              case left of
                GoVar v | Set.member v nonNeg ->
                  cast "int32" (GoBinOp "/" (cast "uint32" (GoVar v)) (cast "uint32" (GoInt divisor)))
                _ ->
                  GoCall (GoSelector (GoVar "gopurs_runtime") "IntDivPos32") [ narrow left, cast "int32" (GoInt divisor) ]
            _ -> case powerOfTwoMask expr of
              Just { left, mask } | known32 names normTemps left ->
                GoBinOp "&" (narrow left) (cast "int32" (GoInt mask))
              _ ->
                let widened = wide expr
                in
                  if isRuntimeExpr widened then cast "int32" widened
                  else
                    -- Constant unsigned expressions cannot convert directly to int32 in Go.
                    cast "int32" (GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd")
                      [ widened, cast "int64" (GoInt 0) ])

  wide expr = case expr of
    GoVar name | Array.elem name names -> cast "int64" expr
    GoCall fn args -> case matchGuardedMul expr of
      Just { left, right }
        | (smallInt21Lit right /= Nothing && known32 names normTemps left && readsNative names left)
            || (smallInt21Lit left /= Nothing && known32 names normTemps right && readsNative names right) ->
            cast "int64" (narrow expr)
      _ -> case arithmetic expr of
        Just _ | readsNative names expr -> cast "int64" (narrow expr)
        _ -> case expr of
          GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ left, right ]
            | known32 names normTemps left && known32 names normTemps right ->
                GoCall (GoSelector (GoVar "gopurs_runtime") "IntMulExact32") [ wide left, wide right ]
          _ -> case constPosMod expr of
            Just { left } | known32 names normTemps left -> cast "int64" (narrow expr)
            _ -> case constPosDiv expr of
              Just { left } | known32 names normTemps left -> cast "int64" (narrow expr)
              _ -> GoCall (wide fn) (map wide args)
    GoBinOp op left right
      | comparison op && known32 names normTemps left && known32 names normTemps right -> GoBinOp op (narrow left) (narrow right)
      | otherwise -> case powerOfTwoMask expr of
          Just { left: inner } | known32 names normTemps inner -> cast "int64" (narrow expr)
          _ -> GoBinOp op (wide left) (wide right)
    GoSelector obj field -> GoSelector (wide obj) field
    GoStructAccess obj field -> GoStructAccess (wide obj) field
    GoStructValue adt tys args -> GoStructValue adt tys (map wide args)
    GoRecordFieldAccess obj field -> GoRecordFieldAccess (wide obj) field
    GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (wide v)) props)
    GoRecordUpdateNative ty obj updates ->
      GoRecordUpdateNative ty (wide obj) (map (\(Tuple k v) -> Tuple k (wide v)) updates)
    GoPrefixOp op value -> GoPrefixOp op (wide value)
    GoTypeAssertion value ty -> GoTypeAssertion (wide value) ty
    GoIndex obj index -> GoIndex (wide obj) (wide index)
    GoAssign target value -> GoAssign target (wide value)
    GoMutate target value
      | Array.any (\name -> target == slot name) names -> GoMutate target (narrow value)
      | otherwise -> GoMutate target (wide value)
    GoReturn value -> GoReturn (wide value)
    GoBlock values -> GoBlock (map wide values)
    GoIfElse cond yes no -> GoIfElse (wide cond) (map wide yes) (map wide no)
    _ -> expr

-- ---------------------------------------------------------------------------
-- Loop-Invariant Value Array Representation Hoisting
-- ---------------------------------------------------------------------------
-- When a pure tail loop indexes an invariant gopurs_runtime.Value via
-- ArrayAccess / ArrayLength (directly or through a local alias), hoist the
-- runtime tag switch once before the loop so the inner loop indexes a Go slice
-- held directly in registers with zero per-iteration tag checks or slice-header
-- reloads. Unrecognized tags fall back to the unmodified loop without ever
-- dereferencing UnsafePtr.

data HoistKind
  = HoistInt32
  | HoistInt64
  | HoistArray
  | HoistString

hoistInvariantArrays :: String -> Parameters -> Array GoExpr -> GoType -> Array GoExpr -> GoExpr
hoistInvariantArrays label params setup result stmts =
  case findHoistCandidate params stmts of
    Nothing -> GoFor label stmts
    Just candidate ->
      GoBlock (emitHoistedBranches "" label setup result stmts candidate <> [ GoFor label stmts ])

hoistInvariantArraysReturn :: String -> Parameters -> Array GoExpr -> GoType -> Array GoExpr -> Array GoExpr
hoistInvariantArraysReturn label params setup result stmts =
  case findHoistCandidate params stmts of
    Nothing -> emitDirectLoop "__i32" setup label result stmts
    Just candidate ->
      setup
        <> emitHoistedBranches "__i32" label [] result stmts candidate
        <> emitDirectLoop "__i32" [] label result stmts

emitDirectLoop :: String -> Array GoExpr -> String -> GoType -> Array GoExpr -> Array GoExpr
emitDirectLoop suffix setup label result stmts =
  case trySuffixLoopLabels suffix (GoFor label stmts) of
    Just renamedLoop -> setup <> [ renamedLoop ]
    Nothing -> [ GoReturn (GoCall (GoFuncBlock [] (setup <> [ GoFor label stmts ]) result) []) ]

parseLocalLabelDecl :: String -> Maybe String
parseLocalLabelDecl text =
  let t = String.trim text
  in Array.findMap (\suf -> do
    lbl <- String.stripSuffix (Pattern suf) t
    if isSimpleIdent lbl && lbl /= "default" then Just lbl else Nothing) [ ": ;", ":;", ":" ]

trySuffixLoopLabels :: String -> GoExpr -> Maybe GoExpr
trySuffixLoopLabels suffix rootExpr = do
  labels <- collectLabels Set.empty rootExpr
  if Set.isEmpty labels then Just rootExpr else rewriteLabels labels rootExpr
  where
  collectMany acc = foldl (\m s -> m >>= \a -> collectLabels a s) (Just acc)
  collectLabels acc = case _ of
    GoFor lbl ss -> collectMany (if lbl == "" then acc else Set.insert lbl acc) ss
    GoRaw { text } ->
      let t = String.trim text
      in case parseLocalLabelDecl t of
        Just lbl -> Just (Set.insert lbl acc)
        Nothing ->
          if String.contains (Pattern "\n") t && (String.contains (Pattern "goto ") t || String.contains (Pattern ":") t) then
            Nothing
          else Just acc
    GoBlock ss -> collectMany acc ss
    GoForRange _ ss -> collectMany acc ss
    GoIfElse _ y n -> collectMany acc y >>= \a -> collectMany a n
    GoAssign _ e -> collectLabels acc e
    GoMutate _ e -> collectLabels acc e
    GoReturn e -> collectLabels acc e
    GoCall fn args -> collectLabels acc fn >>= \a -> collectMany a args
    GoFuncBlock _ _ _ -> Just acc
    GoFuncLit _ _ _ _ -> Just acc
    _ -> Just acc
  rewriteLabels labels = go
    where
    ren lbl = if Set.member lbl labels then lbl <> suffix else lbl
    rewriteRaw text =
      let
        t = String.trim text
        matched = Array.findMap identity
          [ (\lbl -> if Set.member lbl labels then Just (lbl <> suffix <> ": ;") else Nothing) =<< String.stripSuffix (Pattern ": ;") t
          , (\lbl -> if Set.member lbl labels then Just (lbl <> suffix <> ":;") else Nothing) =<< String.stripSuffix (Pattern ":;") t
          , (\lbl -> if Set.member lbl labels then Just (lbl <> suffix <> ":") else Nothing) =<< String.stripSuffix (Pattern ":") t
          , (\lbl -> if Set.member lbl labels then Just ("goto " <> lbl <> suffix) else Nothing) =<< String.stripPrefix (Pattern "goto ") t
          , (\lbl -> if Set.member lbl labels then Just ("continue " <> lbl <> suffix) else Nothing) =<< String.stripPrefix (Pattern "continue ") t
          , (\lbl -> if Set.member lbl labels then Just ("break " <> lbl <> suffix) else Nothing) =<< String.stripPrefix (Pattern "break ") t
          , (\lbl -> if Set.member lbl labels then Just ("if false { continue " <> lbl <> suffix <> " }") else Nothing)
              =<< (String.stripPrefix (Pattern "if false { continue ") t >>= String.stripSuffix (Pattern " }"))
          ]
      in case matched of
        Just out -> Just out
        Nothing ->
          if any (\l -> mentionsIdent l t) (Array.fromFoldable labels)
            && (String.contains (Pattern "goto ") t || String.contains (Pattern "continue ") t || String.contains (Pattern "break ") t) then
            Nothing
          else Just text
    go = case _ of
      GoFor lbl ss -> map (GoFor (ren lbl)) (traverse go ss)
      GoContinue lbl -> Just (GoContinue (ren lbl))
      GoRaw rec -> map (\t' -> GoRaw (rec { text = t' })) (rewriteRaw rec.text)
      GoBlock ss -> map GoBlock (traverse go ss)
      GoForRange hdr ss -> map (GoForRange hdr) (traverse go ss)
      GoIfElse c y n -> GoIfElse <$> go c <*> traverse go y <*> traverse go n
      GoAssign k e -> map (GoAssign k) (go e)
      GoMutate k e -> map (GoMutate k) (go e)
      GoReturn e -> map GoReturn (go e)
      GoCall fn args -> GoCall <$> go fn <*> traverse go args
      GoFuncBlock ps ss rt -> Just (GoFuncBlock ps ss rt)
      GoFuncLit ps ss ret rt -> Just (GoFuncLit ps ss ret rt)
      other -> Just other

type HoistCandidate =
  { root :: String
  , sourceExprName :: String
  , targets :: Set String
  , intValOnly :: Boolean
  }

emitHoistedBranches :: String -> String -> Array GoExpr -> GoType -> Array GoExpr -> HoistCandidate -> Array GoExpr
emitHoistedBranches labelPrefix label setup result stmts { root, sourceExprName, targets, intValOnly } =
  let
    sliceVar = "__gopurs_hoisted_" <> root
    kinds =
      if intValOnly then [ HoistInt32, HoistInt64, HoistArray ]
      else [ HoistInt32, HoistInt64, HoistArray, HoistString ]
    branch kind =
      let
        tagName = case kind of
          HoistInt32 -> "TypeInt32Array"
          HoistInt64 -> "TypeIntArray"
          HoistArray -> "TypeArray"
          HoistString -> "TypeStringArray"
        sliceHelper = case kind of
          HoistInt32 -> "Int32Slice"
          HoistInt64 -> "Int64Slice"
          HoistArray -> "ValueSlice"
          HoistString -> "StringSlice"
        kindSuffix = case kind of
          HoistInt32 -> labelPrefix <> "__hi32"
          HoistInt64 -> labelPrefix <> "__hi64"
          HoistArray -> labelPrefix <> "__harr"
          HoistString -> labelPrefix <> "__hstr"
        cond = GoBinOp "=="
          (GoSelector (GoVar sourceExprName) "Type")
          (GoSelector (GoVar "gopurs_runtime") tagName)
        sliceDecl = GoAssign sliceVar (GoCall (GoSelector (GoVar "gopurs_runtime") sliceHelper) [ GoVar sourceExprName ])
        rewritten = map (rewriteArrayAccess kind targets sliceVar) stmts
        branchBody = emitDirectLoop kindSuffix (setup <> [ sliceDecl ]) label result rewritten
      in
        GoIfElse cond branchBody []
  in
    map branch kinds

findHoistCandidate :: Parameters -> Array GoExpr -> Maybe HoistCandidate
findHoistCandidate params stmts =
  if not (all isPureLoopStmt stmts) then Nothing
  else
    let
      paramTypes = Map.fromFoldable params
      -- Track alias chains `alias := v` (single assign, never mutated, not in opaque GoRaw).
      aliasScan = scanAliases stmts
      resolve name = go 0 name
        where
        go depth cur
          | depth > 8 = cur
          | otherwise = case Map.lookup cur aliasScan.aliases of
              Just parent -> go (depth + 1) parent
              Nothing -> cur
      accessInfo = collectArrayAccesses stmts
      roots = Array.nub (map resolve accessInfo.targets)
      isInvariant root =
        not (Set.member root aliasScan.mutated)
          && not (Set.member root aliasScan.opaqueRawVars)
          && case Map.lookup root paramTypes of
            Nothing -> not (Set.member root aliasScan.assigned)
            Just TypeValue ->
              -- Loop parameter: must only be assigned by iterationBindings (`var root ... = root_loop`)
              -- and its slot must only ever be written with `root` (or never written).
              all (\rhs -> rhs == GoVar root) (fromMaybe [] (Map.lookup (slot root) aliasScan.slotWrites))
            Just _ -> false
    in
      case Array.find isInvariant roots of
        Nothing -> Nothing
        Just root ->
          let
            targets = Set.fromFoldable (Array.filter (\t -> resolve t == root) accessInfo.targets)
            intValOnly = all (\t -> not (Set.member t accessInfo.nonIntValTargets)) (Array.fromFoldable targets)
            sourceExprName = if Map.member root paramTypes then slot root else root
          in
            Just { root, sourceExprName, targets, intValOnly }

isPureLoopStmt :: GoExpr -> Boolean
isPureLoopStmt = go
  where
  allowedRuntime =
    [ "Int", "Bool", "Float", "Str"
    , "IntAdd", "IntSub", "IntMul", "IntDiv", "IntMod"
    , "IntDivPos32", "IntDivPos64", "IntModPos32", "IntModPos64", "IntModZero"
    , "IntNegate", "IntBitNot", "IntBitAnd", "IntBitOr", "IntBitXor"
    , "IntShl", "IntShr", "IntZshr", "Zshr"
    , "ArrayAccess", "ArrayLength"
    ]
  allowedBuiltins = [ "int", "int32", "int64", "uint32", "uint64", "float64", "len" ]
  isPureRaw text =
    text == "{" || text == "}"
      || String.indexOf (Pattern "var ") text == Just 0
      || String.indexOf (Pattern "_ = ") text == Just 0
      || String.indexOf (Pattern "goto ") text == Just 0
      || String.indexOf (Pattern "end_branch_") text == Just 0
      || (String.indexOf (Pattern "func() ") text == Just 0 && contains (Pattern "panic(") text)
  go = case _ of
    GoVar _ -> true
    GoString _ -> true
    GoInt _ -> true
    GoContinue _ -> true
    GoRaw { text, imports } -> Array.null imports && isPureRaw text
    GoCall (GoVar fn) args -> Array.elem fn allowedBuiltins && all go args
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args -> Array.elem fn allowedRuntime && all go args
    GoSelector obj _ -> go obj
    GoBinOp _ l r -> go l && go r
    GoPrefixOp _ v -> go v
    GoTypeAssertion v _ -> go v
    GoIndex obj idx -> go obj && go idx
    GoAssign _ v -> go v
    GoMutate _ v -> go v
    GoReturn v -> go v
    GoBlock inner -> all go inner
    GoIfElse c y n -> go c && all go y && all go n
    _ -> false

scanAliases :: Array GoExpr -> { aliases :: Map String String, assigned :: Set String, mutated :: Set String, slotWrites :: Map String (Array GoExpr), opaqueRawVars :: Set String }
scanAliases stmts =
  let
    empty = { aliases: Map.empty, assignCount: Map.empty, assigned: Set.empty, mutated: Set.empty, slotWrites: Map.empty, raws: [] }
    walk stmt st = case stmt of
      GoAssign target rhs ->
        let
          count = 1 + fromMaybe 0 (Map.lookup target st.assignCount)
          aliases' = case rhs of
            GoVar src | count == 1 -> Map.insert target src st.aliases
            _ -> Map.delete target st.aliases
        in
          st
            { aliases = aliases'
            , assignCount = Map.insert target count st.assignCount
            , assigned = Set.insert target st.assigned
            }
      GoMutate target rhs ->
        st
          { aliases = Map.delete target st.aliases
          , mutated = Set.insert target st.mutated
          , slotWrites = Map.insertWith (<>) target [ rhs ] st.slotWrites
          }
      GoBlock inner -> foldl (flip walk) st inner
      GoIfElse _ y n -> foldl (flip walk) (foldl (flip walk) st y) n
      GoRaw { text } ->
        case parseDiscardRaw stmt of
          Just _ -> st
          Nothing ->
            if text == "{" || text == "}"
              || String.indexOf (Pattern "goto ") text == Just 0
              || String.indexOf (Pattern "end_branch_") text == Just 0
              || String.indexOf (Pattern "var ") text == Just 0
              || (String.indexOf (Pattern "func() ") text == Just 0 && contains (Pattern "panic(") text)
            then st
            else st { raws = Array.snoc st.raws text }
      _ -> st
    res = foldl (flip walk) empty stmts
    cleanAliases = Map.filterWithKey (\k _ -> not (Set.member k res.mutated) && fromMaybe 0 (Map.lookup k res.assignCount) == 1) res.aliases
  in
    { aliases: cleanAliases, assigned: res.assigned, mutated: res.mutated, slotWrites: res.slotWrites, opaqueRawVars: Set.empty }

collectArrayAccesses :: Array GoExpr -> { targets :: Array String, nonIntValTargets :: Set String }
collectArrayAccesses stmts = foldl (flip (walk false)) { targets: [], nonIntValTargets: Set.empty } stmts
  where
  walk underIntVal expr st = case expr of
    GoSelector inner "IntVal" -> walk true inner st
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ GoVar target, idx ] ->
      let st1 = walk false idx st
      in st1
        { targets = Array.snoc st1.targets target
        , nonIntValTargets = if underIntVal then st1.nonIntValTargets else Set.insert target st1.nonIntValTargets
        }
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ GoVar target ] ->
      st { targets = Array.snoc st.targets target }
    GoCall fn args -> foldl (flip (walk false)) (walk false fn st) args
    GoSelector obj _ -> walk false obj st
    GoBinOp _ l r -> walk false r (walk false l st)
    GoPrefixOp _ v -> walk false v st
    GoTypeAssertion v _ -> walk false v st
    GoIndex obj idx -> walk false idx (walk false obj st)
    GoAssign _ v -> walk false v st
    GoMutate _ v -> walk false v st
    GoReturn v -> walk false v st
    GoBlock inner -> foldl (flip (walk false)) st inner
    GoIfElse c y n -> foldl (flip (walk false)) (foldl (flip (walk false)) (walk false c st) y) n
    _ -> st

rewriteArrayAccess :: HoistKind -> Set String -> String -> GoExpr -> GoExpr
rewriteArrayAccess kind targets sliceVar = go
  where
  isTarget (GoVar name) = Set.member name targets
  isTarget _ = false
  go = case _ of
    GoCall (GoVar "int32") [ GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ target, idx ]) "IntVal" ]
      | isTarget target ->
          let idx' = go idx
          in case kind of
            HoistInt32 -> GoIndex (GoVar sliceVar) idx'
            HoistInt64 -> cast "int32" (GoIndex (GoVar sliceVar) idx')
            HoistArray -> cast "int32" (GoSelector (GoIndex (GoVar sliceVar) idx') "IntVal")
            HoistString -> cast "int32" (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoIndex (GoVar sliceVar) idx' ]) "IntVal")
    GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ target, idx ]) "IntVal"
      | isTarget target ->
          let idx' = go idx
          in case kind of
            HoistInt32 -> cast "int64" (GoIndex (GoVar sliceVar) idx')
            HoistInt64 -> GoIndex (GoVar sliceVar) idx'
            HoistArray -> GoSelector (GoIndex (GoVar sliceVar) idx') "IntVal"
            HoistString -> GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoIndex (GoVar sliceVar) idx' ]) "IntVal"
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ target, idx ]
      | isTarget target ->
          let idx' = go idx
          in case kind of
            HoistInt32 -> GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ cast "int64" (GoIndex (GoVar sliceVar) idx') ]
            HoistInt64 -> GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoIndex (GoVar sliceVar) idx' ]
            HoistArray -> GoIndex (GoVar sliceVar) idx'
            HoistString -> GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoIndex (GoVar sliceVar) idx' ]
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ target ]
      | isTarget target -> GoCall (GoVar "len") [ GoVar sliceVar ]
    GoCall fn args -> GoCall (go fn) (map go args)
    GoSelector obj field -> GoSelector (go obj) field
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op v -> GoPrefixOp op (go v)
    GoTypeAssertion v ty -> GoTypeAssertion (go v) ty
    GoIndex obj idx -> GoIndex (go obj) (go idx)
    GoAssign target v -> GoAssign target (go v)
    GoMutate target v -> GoMutate target (go v)
    GoReturn v -> GoReturn (go v)
    GoBlock inner -> GoBlock (map go inner)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    other -> other

-- ---------------------------------------------------------------------------
-- Nested 32-bit Modular Arithmetic Tree Collapsing
-- ---------------------------------------------------------------------------
-- PureScript's IntAdd, IntSub, IntBitAnd, IntBitOr, IntBitXor, IntNegate,
-- IntBitNot, and IntShl depend solely on the low 32 bits of their operands and
-- return int64(int32(res)). When two or more such operations are nested, Go
-- emits an SXTW (sign-extend 32->64) after every intermediate helper call,
-- lengthening serial dependency chains. Collapsing nested trees into a single
-- int64(<int32 expression>) eliminates every intermediate sign extension and
-- enables native 32-bit ADDW/SUBW/ANDW/ORRW/EORW instructions with exact
-- semantics across all 64-bit inputs.

collapseDecls :: Array GoDecl -> Array GoDecl
collapseDecls = map collapseDecl

collapseDecl :: GoDecl -> GoDecl
collapseDecl = case _ of
  GoFunctionDecl fn -> GoFunctionDecl (fn { body = collapseExpr fn.body })
  GoCachedValue cv -> GoCachedValue (cv { expression = collapseExpr cv.expression })
  other -> other

collapseExpr :: GoExpr -> GoExpr
collapseExpr expr =
  if isMod32Op expr && hasNestedMod32 expr && hasRuntimeLeaf expr then
    cast "int64" (toInt32 expr)
  else
    descend collapseExpr expr
  where
  isMod32Bin = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ _, _ ] ->
      fn == "IntAdd" || fn == "IntSub" || fn == "IntBitAnd" || fn == "IntBitOr" || fn == "IntBitXor"
    _ -> false

  isMod32Un = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ _ ] ->
      fn == "IntNegate" || fn == "IntBitNot"
    _ -> false

  isMod32Op e = isMod32Bin e || isMod32Un e

  hasNestedMod32 = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") _) [ a, b ] -> isMod32Op a || isMod32Op b
    GoCall (GoSelector (GoVar "gopurs_runtime") _) [ a ] -> isMod32Op a
    _ -> false

  -- Go rejects constant int32 overflow at compile time (e.g. int32(2147483647) + int32(1)).
  -- Require at least one runtime leaf so every emitted int32 operator evaluates at runtime.
  hasRuntimeLeaf = case _ of
    GoVar _ -> true
    GoRef _ -> true
    GoIndex _ _ -> true
    GoSelector (GoVar "gopurs_runtime") _ -> false
    GoSelector e _ -> hasRuntimeLeaf e
    GoStructAccess e _ -> hasRuntimeLeaf e
    GoRecordFieldAccess e _ -> hasRuntimeLeaf e
    GoRecordAccess e _ -> hasRuntimeLeaf e
    GoRecordAccessStatic e _ _ -> hasRuntimeLeaf e
    GoConstructorAccess e _ _ _ _ -> hasRuntimeLeaf e
    GoCall (GoVar fn) [ a ] | fn == "int64" || fn == "int32" || fn == "int" || fn == "uint64" || fn == "uint32" ->
      hasRuntimeLeaf a
    GoCall fn args -> hasRuntimeLeaf fn || any hasRuntimeLeaf args
    GoBinOp _ l r -> hasRuntimeLeaf l || hasRuntimeLeaf r
    GoPrefixOp _ e -> hasRuntimeLeaf e
    GoTypeAssertion e _ -> hasRuntimeLeaf e
    _ -> false

  toInt32 e = case e of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ a, b ]
      | fn == "IntAdd" && (hasRuntimeLeaf a || hasRuntimeLeaf b) -> GoBinOp "+" (toInt32 a) (toInt32 b)
      | fn == "IntSub" && (hasRuntimeLeaf a || hasRuntimeLeaf b) -> GoBinOp "-" (toInt32 a) (toInt32 b)
      | fn == "IntBitAnd" && (hasRuntimeLeaf a || hasRuntimeLeaf b) -> GoBinOp "&" (toInt32 a) (toInt32 b)
      | fn == "IntBitOr" && (hasRuntimeLeaf a || hasRuntimeLeaf b) -> GoBinOp "|" (toInt32 a) (toInt32 b)
      | fn == "IntBitXor" && (hasRuntimeLeaf a || hasRuntimeLeaf b) -> GoBinOp "^" (toInt32 a) (toInt32 b)
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ a ]
      | fn == "IntNegate" && hasRuntimeLeaf a -> GoPrefixOp "-" (toInt32 a)
      | fn == "IntBitNot" && hasRuntimeLeaf a -> GoPrefixOp "^" (toInt32 a)
    GoInt n | signedLiteral n -> cast "int32" (GoInt n)
    GoCall (GoVar "int64") [ GoInt n ] | signedLiteral n -> cast "int32" (GoInt n)
    GoCall (GoVar "int64") [ inner ] ->
      case inner of
        GoCall (GoVar "int32") [ _ ] -> collapseExpr inner
        _ -> cast "int32" (collapseExpr e)
    _ ->
      let lowered = collapseExpr e
      in
        if hasRuntimeLeaf lowered then cast "int32" lowered
        else
          cast "int32" (GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ lowered, cast "int64" (GoInt 0) ])

  descend f = case _ of
    GoCall fn args -> GoCall (f fn) (map f args)
    GoSelector obj field -> GoSelector (f obj) field
    GoStructAccess obj field -> GoStructAccess (f obj) field
    GoRecordFieldAccess obj field -> GoRecordFieldAccess (f obj) field
    GoRecordAccess obj field -> GoRecordAccess (f obj) field
    GoRecordAccessStatic obj i s -> GoRecordAccessStatic (f obj) i s
    GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (f v)) props)
    GoRecordUpdateNative ty obj updates -> GoRecordUpdateNative ty (f obj) (map (\(Tuple k v) -> Tuple k (f v)) updates)
    GoBinOp op l r -> GoBinOp op (f l) (f r)
    GoPrefixOp op v -> GoPrefixOp op (f v)
    GoTypeAssertion v ty -> GoTypeAssertion (f v) ty
    GoBoxStructPointer h v -> GoBoxStructPointer h (f v)
    GoIndex obj idx -> GoIndex (f obj) (f idx)
    GoAssign target v -> GoAssign target (f v)
    GoMutate target v -> GoMutate target (f v)
    GoReturn v -> GoReturn (f v)
    GoBlock inner -> GoBlock (map f inner)
    GoFor lbl inner -> GoFor lbl (map f inner)
    GoForRange hdr inner -> GoForRange hdr (map f inner)
    GoIfElse c y n -> GoIfElse (f c) (map f y) (map f n)
    GoFuncBlock ps inner rt -> GoFuncBlock ps (map f inner) rt
    GoFuncLit ps inner ret rt -> GoFuncLit ps (map f inner) (f ret) rt
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (f c) (f v)) bs) (f d)
    GoIIFE nm v b -> GoIIFE nm (f v) (f b)
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map f args)
    GoStructValue n tys args -> GoStructValue n tys (map f args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (f e) sym tys i b
    other -> other
