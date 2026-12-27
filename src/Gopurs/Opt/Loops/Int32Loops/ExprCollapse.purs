module Gopurs.Opt.Loops.Int32Loops.ExprCollapse
  ( arithmetic
  , cast
  , collapseDecls
  , constPosDiv
  , constPosMod
  , hoistInvariantArrays
  , hoistInvariantArraysReturn
  , identTokens
  , matchGuardedMul
  , mentionsIdent
  , normalized
  , parseDiscardRaw
  , rewrite
  , slot
  ) where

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
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoFunctions (Parameters)
import Gopurs.Ast.Walk (foldGoExprChildren, isSimpleIdent, mapGoExprChildren)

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
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ left, right, _ ]
    | fn == "IntMulGuardedLeft" || fn == "IntMulGuardedRight" ->
      Just { left, right }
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

-- | Deliberately exclude general division, unsigned shifts and arbitrary
-- | Int-returning calls. Types alone do not prove a signed 32-bit result.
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

-- | PBO can fold zshr or bottom / -1 to an Int literal outside this range.
signedLiteral :: Int -> Boolean
signedLiteral value = value >= bottom && value <= top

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

parseDiscardRaw :: GoExpr -> Maybe String
parseDiscardRaw = case _ of
  GoRaw { text, imports } | Array.null imports -> do
    name <- String.stripPrefix (Pattern "_ = ") text
    if isSimpleIdent name then Just name else Nothing
  _ -> Nothing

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
    GoMutate target value
      | Array.any (\name -> target == slot name) names -> GoMutate target (narrow value)
      | otherwise -> GoMutate target (wide value)
    e@(GoFor _ _) -> e
    e@(GoForRange _ _) -> e
    e@(GoFuncBlock _ _ _) -> e
    e@(GoFuncLit _ _ _ _) -> e
    e@(GoIIFE _ _ _) -> e
    e@(GoLetRec _ _) -> e
    other -> mapGoExprChildren wide other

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
  = HoistByte
  | HoistInt32
  | HoistInt64
  | HoistArray
  | HoistString

type HoistCandidate =
  { root :: String
  , sourceExprName :: String
  , targets :: Set String
  , intValOnly :: Boolean
  }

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

emitHoistedBranches :: String -> String -> Array GoExpr -> GoType -> Array GoExpr -> HoistCandidate -> Array GoExpr
emitHoistedBranches labelPrefix label setup result stmts { root, sourceExprName, targets, intValOnly } =
  let
    sliceVar = "__gopurs_hoisted_" <> root
    kinds =
      if intValOnly then [ HoistByte, HoistInt32, HoistInt64, HoistArray ]
      else [ HoistByte, HoistInt32, HoistInt64, HoistArray, HoistString ]
    branch kind =
      let
        tagName = case kind of
          HoistByte -> "TypeByteArray"
          HoistInt32 -> "TypeInt32Array"
          HoistInt64 -> "TypeIntArray"
          HoistArray -> "TypeArray"
          HoistString -> "TypeStringArray"
        sliceHelper = case kind of
          HoistByte -> "ByteSlice"
          HoistInt32 -> "Int32Slice"
          HoistInt64 -> "Int64Slice"
          HoistArray -> "ValueSlice"
          HoistString -> "StringSlice"
        kindSuffix = case kind of
          HoistByte -> labelPrefix <> "__hu8"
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
collectArrayAccesses stmts = foldl (walk false) { targets: [], nonIntValTargets: Set.empty } stmts
  where
  walk underIntVal st = case _ of
    GoSelector inner "IntVal" -> walk true st inner
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ GoVar target, idx ] ->
      let st1 = walk false st idx
      in st1
        { targets = Array.snoc st1.targets target
        , nonIntValTargets = if underIntVal then st1.nonIntValTargets else Set.insert target st1.nonIntValTargets
        }
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ GoVar target ] ->
      st { targets = Array.snoc st.targets target }
    other -> foldGoExprChildren (walk false) st other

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
            HoistByte -> cast "int32" (GoIndex (GoVar sliceVar) idx')
            HoistInt32 -> GoIndex (GoVar sliceVar) idx'
            HoistInt64 -> cast "int32" (GoIndex (GoVar sliceVar) idx')
            HoistArray -> cast "int32" (GoSelector (GoIndex (GoVar sliceVar) idx') "IntVal")
            HoistString -> cast "int32" (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoIndex (GoVar sliceVar) idx' ]) "IntVal")
    GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ target, idx ]) "IntVal"
      | isTarget target ->
          let idx' = go idx
          in case kind of
            HoistByte -> cast "int64" (GoIndex (GoVar sliceVar) idx')
            HoistInt32 -> cast "int64" (GoIndex (GoVar sliceVar) idx')
            HoistInt64 -> GoIndex (GoVar sliceVar) idx'
            HoistArray -> GoSelector (GoIndex (GoVar sliceVar) idx') "IntVal"
            HoistString -> GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoIndex (GoVar sliceVar) idx' ]) "IntVal"
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ target, idx ]
      | isTarget target ->
          let idx' = go idx
          in case kind of
            HoistByte -> GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ cast "int64" (GoIndex (GoVar sliceVar) idx') ]
            HoistInt32 -> GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ cast "int64" (GoIndex (GoVar sliceVar) idx') ]
            HoistInt64 -> GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoIndex (GoVar sliceVar) idx' ]
            HoistArray -> GoIndex (GoVar sliceVar) idx'
            HoistString -> GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ GoIndex (GoVar sliceVar) idx' ]
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ target ]
      | isTarget target -> GoCall (GoVar "len") [ GoVar sliceVar ]
    other -> mapGoExprChildren go other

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
collapseExpr expr = case expr of
  GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ arr, idx ]) "IntVal" ->
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccessInt") [ collapseExpr arr, collapseExpr idx ]
  GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ arr, idx ]) "FloatVal") [] ->
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccessFloat") [ collapseExpr arr, collapseExpr idx ]
  GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ arr, idx ]) "StrVal") [] ->
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccessString") [ collapseExpr arr, collapseExpr idx ]
  -- Non-negative 32-bit constant mask on a non-mod32 expression: bit 31 is cleared so
  -- `int64(int32(x) & int32(m))` equals `x & int64(m)` for every 64-bit x, and exposes
  -- `[0, m]` directly to Go's prove pass. When the operand is already a mod-32 tree, let
  -- the tree collapse cleanly into a single `int64(...)`.
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntBitAnd") [ a, b ]
    | Just m <- nonNeg32Lit b, hasRuntimeLeaf a, not (isMod32Nested a) ->
        GoBinOp "&" (collapseExpr a) (cast "int64" (GoInt m))
    | Just m <- nonNeg32Lit a, hasRuntimeLeaf b, not (isMod32Nested b) ->
        GoBinOp "&" (collapseExpr b) (cast "int64" (GoInt m))
  -- Positive constant logical right shift (1..31): bit 31 is cleared so
  -- `int64(int32(uint32(x) >> k))` equals `int64(uint32(x) >> k)` with zero SXTW
  -- and exposes `[0, (1<<(32-k))-1]` directly to Go's prove pass.
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntZshr") [ a, b ]
    | Just k <- shiftLit b, k >= 1 && k <= 31, hasRuntimeLeaf a ->
        cast "int64" (GoBinOp ">>" (cast "uint32" (toInt32OrNarrow a)) (GoInt k))
  _ ->
    if isMod32Op expr && hasNestedMod32 expr && hasRuntimeLeaf expr then
      cast "int64" (toInt32 expr)
    else
      mapGoExprChildren collapseExpr expr
  where
  nonNeg32Lit = case _ of
    GoInt n | n >= 0 && n <= top -> Just n
    GoCall (GoVar "int64") [ GoInt n ] | n >= 0 && n <= top -> Just n
    _ -> Nothing

  shiftLit = case _ of
    GoInt n | n >= 0 && n <= 31 -> Just n
    GoCall (GoVar "int64") [ GoInt n ] | n >= 0 && n <= 31 -> Just n
    _ -> Nothing

  isMod32Bin = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ a, b ] ->
      fn == "IntAdd" || fn == "IntSub" || fn == "IntBitAnd" || fn == "IntBitOr" || fn == "IntBitXor"
        || ((fn == "IntShl" || fn == "IntShr" || fn == "IntZshr") && shiftLit b /= Nothing && hasRuntimeLeaf a)
    _ -> false

  isMod32Un = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ _ ] ->
      fn == "IntNegate" || fn == "IntBitNot"
    _ -> false

  isMod32Op e = isMod32Bin e || isMod32Un e

  isInt32CastMul = case _ of
    GoCall (GoVar "int64") [ GoBinOp "*" (GoCall (GoVar "int32") [ _ ]) (GoCall (GoVar "int32") [ _ ]) ] -> true
    GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ _ ] ] -> true
    _ -> false

  isMod32Nested e = isMod32Op e || isInt32CastMul e

  hasNestedMod32 = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ a, b ]
      | fn == "IntShl" || fn == "IntShr" || fn == "IntZshr" -> isMod32Nested a
      | otherwise -> isMod32Nested a || isMod32Nested b
    GoCall (GoSelector (GoVar "gopurs_runtime") _) [ a ] -> isMod32Nested a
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

  toInt32OrNarrow e =
    if isMod32Op e && hasRuntimeLeaf e then toInt32 e
    else collapseExpr e

  toInt32 e = case e of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ a, b ]
      | fn == "IntAdd" && (hasRuntimeLeaf a || hasRuntimeLeaf b) -> GoBinOp "+" (toInt32 a) (toInt32 b)
      | fn == "IntSub" && (hasRuntimeLeaf a || hasRuntimeLeaf b) -> GoBinOp "-" (toInt32 a) (toInt32 b)
      | fn == "IntBitAnd" && (hasRuntimeLeaf a || hasRuntimeLeaf b) -> GoBinOp "&" (toInt32 a) (toInt32 b)
      | fn == "IntBitOr" && (hasRuntimeLeaf a || hasRuntimeLeaf b) -> GoBinOp "|" (toInt32 a) (toInt32 b)
      | fn == "IntBitXor" && (hasRuntimeLeaf a || hasRuntimeLeaf b) -> GoBinOp "^" (toInt32 a) (toInt32 b)
      | fn == "IntShl", Just k <- shiftLit b, hasRuntimeLeaf a -> GoBinOp "<<" (toInt32 a) (GoInt k)
      | fn == "IntShr", Just k <- shiftLit b, hasRuntimeLeaf a -> GoBinOp ">>" (toInt32 a) (GoInt k)
      | fn == "IntZshr", Just k <- shiftLit b, hasRuntimeLeaf a ->
          if k == 0 then toInt32 a
          else cast "int32" (GoBinOp ">>" (cast "uint32" (toInt32 a)) (GoInt k))
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ a ]
      | fn == "IntNegate" && hasRuntimeLeaf a -> GoPrefixOp "-" (toInt32 a)
      | fn == "IntBitNot" && hasRuntimeLeaf a -> GoPrefixOp "^" (toInt32 a)
    GoInt n | signedLiteral n -> cast "int32" (GoInt n)
    GoCall (GoVar "int64") [ GoInt n ] | signedLiteral n -> cast "int32" (GoInt n)
    GoCall (GoVar "int64") [ inner ] ->
      case inner of
        GoCall (GoVar "int32") [ _ ] -> collapseExpr inner
        GoBinOp "*" (GoCall (GoVar "int32") [ _ ]) (GoCall (GoVar "int32") [ _ ]) -> collapseExpr inner
        _ -> cast "int32" (collapseExpr e)
    _ ->
      let lowered = collapseExpr e
      in
        if hasRuntimeLeaf lowered then cast "int32" lowered
        else
          cast "int32" (GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ lowered, cast "int64" (GoInt 0) ])
