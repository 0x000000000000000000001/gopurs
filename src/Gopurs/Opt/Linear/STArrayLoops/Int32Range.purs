module Gopurs.Opt.Linear.STArrayLoops.Int32Range
  ( CountedIV
  , SubSlicePlan
  , analyzeFastInt32Pokes
  , buildSubSliceExpr
  , formatOffset
  , intLitOf
  , int32ArraysPassedToCalls
  , optimizeLoopIntRangeMuls
  , rawCouldMutateOrAddr
  , rewriteInt32ToInt64Slice
  , simplifyProvenInt32Muls
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Int as Int
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo, recordFieldName)
import Gopurs.Opt.Linear.STArrayLoops.Common (LoopInfo, isSimpleIdent, matchHoistedBoundsTop, slowPeekMaybeArrVar, unwrapInt64Else)

data Int32Key
  = ScalarKey String
  | FieldKey String String
derive instance eqInt32Key :: Eq Int32Key
derive instance ordInt32Key :: Ord Int32Key
type Int32Scan =
  { declared :: Set String
  , tainted :: Set String
  , recordTainted :: Set String
  , writes :: Map Int32Key (Array GoExpr)
  , recFields :: Map String (Set String)
  , recCopies :: Map String (Array (Tuple String (Set String)))
  }
simplifyProvenInt32Muls :: Set String -> Set String -> Set String -> GoExpr -> GoExpr
simplifyProvenInt32Muls paramNames provenInt32Params int32Slices body =
  if not (hasGuardedMul body) then body
  else
    let
      proven = computeProvenInt32 paramNames provenInt32Params int32Slices body
    in
      if Set.isEmpty proven then body
      else rewriteGuardedMuls int32Slices proven body
hasGuardedMul :: GoExpr -> Boolean
hasGuardedMul = go
  where
  go = case _ of
    expr@(GoCall _ _) | matchGuardedMul expr /= Nothing -> true
    GoCall fn args -> go fn || Array.any go args
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoFuncBlock _ ss _ -> Array.any go ss
    GoFuncLit _ ss ret _ -> Array.any go ss || go ret
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoConstructor _ _ _ args -> Array.any go args
    GoConstructorDict _ args -> Array.any go args
    GoConstructorAccess e _ _ _ _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ ps -> Array.any (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o || Array.any (go <<< snd) ps
    GoRecordUpdateDict o ps -> go o || Array.any (go <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> go o || Array.any (go <<< snd) u1 || Array.any (go <<< snd) u2
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoTypeAssertion e _ -> go e
    GoIndex e i -> go e || go i
    GoIIFE _ b bd -> go b || go bd
    GoLetRec bs bd -> Array.any (go <<< snd) bs || go bd
    GoBranch bs d -> Array.any (\(Tuple c v) -> go c || go v) bs || go d
    _ -> false
matchGuardedMul :: GoExpr -> Maybe { checkedSide :: String, shift :: Int, lhs :: GoExpr, rhs :: GoExpr }
matchGuardedMul = case _ of
  GoCall
    (GoFuncBlock [ Tuple "guardedLeft" TypeInt64, Tuple "guardedRight" TypeInt64 ]
      [ GoIfElse
          (GoBinOp "<="
            (GoCall (GoVar "uint64")
              [ GoBinOp "+" (GoVar checkedSide)
                  (GoBinOp "<<" (GoCall (GoVar "int64") [ GoInt 1 ]) (GoInt shift))
              ])
            (GoBinOp "<<" (GoCall (GoVar "uint64") [ GoInt 2 ]) (GoInt shift2)))
          [ GoReturn
              (GoCall (GoVar "int64")
                [ GoCall (GoVar "int32") [ GoBinOp "*" (GoVar "guardedLeft") (GoVar "guardedRight") ] ])
          ]
          []
      , GoReturn
          (GoCall (GoSelector (GoVar "gopurs_runtime") mulFn) [ GoVar "guardedLeft", GoVar "guardedRight" ])
      ]
      TypeInt64)
    [ lhs, rhs ]
    | shift == shift2
    , (checkedSide == "guardedLeft" || checkedSide == "guardedRight")
    , (mulFn == "IntMul" || mulFn == "IntMulSlow") ->
        Just { checkedSide, shift, lhs, rhs }
  _ -> Nothing
computeProvenInt32 :: Set String -> Set String -> Set String -> GoExpr -> Set Int32Key
computeProvenInt32 paramNames provenInt32Params int32Slices root =
  let
    unprovenParams = Set.difference paramNames provenInt32Params
    initWrites = Map.fromFoldable $ map (\p -> Tuple (ScalarKey p) [ GoInt 0 ]) (Set.toUnfoldable provenInt32Params :: Array String)
    initScan :: Int32Scan
    initScan =
      { declared: provenInt32Params
      , tainted: unprovenParams
      , recordTainted: paramNames
      , writes: initWrites
      , recFields: Map.empty
      , recCopies: Map.empty
      }
    scan = walk initScan root
    -- Propagate known record fields across copy edges (e.g. arg -> state -> parameter)
    propagatedFields = propagateRecFields scan.recCopies scan.recFields
    -- Materialize copy edges into per-field writes on clean record variables
    allWrites = foldl
      (\ws (Tuple dst copies) ->
        if Set.member dst scan.tainted || Set.member dst scan.recordTainted then ws
        else
          let dstFields = fromMaybe Set.empty (Map.lookup dst propagatedFields)
          in foldl
            (\ws1 (Tuple src excluded) ->
              foldl
                (\ws2 f ->
                  if Set.member f excluded then ws2
                  else Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) (GoStructAccess (GoVar src) f))) (FieldKey dst f) ws2)
                ws1
                (Set.toUnfoldable dstFields :: Array String))
            ws
            copies)
      scan.writes
      (Map.toUnfoldable scan.recCopies :: Array (Tuple String (Array (Tuple String (Set String)))))

    candidates :: Set Int32Key
    candidates = Set.filter isEligible (Map.keys allWrites)
      where
      isEligible = case _ of
        ScalarKey v -> Set.member v scan.declared && not (Set.member v scan.tainted)
        FieldKey v _ -> Set.member v scan.declared && not (Set.member v scan.tainted) && not (Set.member v scan.recordTainted)

    fixpoint current =
      let
        next = Set.filter
          (\k -> case Map.lookup k allWrites of
            Just ws | not (Array.null ws) -> Array.all (isProvenInt32 int32Slices current) ws
            _ -> false)
          current
      in
        if Set.size next == Set.size current then next else fixpoint next
  in
    fixpoint candidates
  where
  addWrite k e st =
    st { writes = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) e)) k st.writes }

  addRecField v f st =
    st { recFields = Map.alter (\cur -> Just (Set.insert f (fromMaybe Set.empty cur))) v st.recFields }

  addRecCopy dst src excluded st =
    st { recCopies = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) (Tuple src excluded))) dst st.recCopies }

  recordWriteToVar v rhs st = case rhs of
    GoRecordDict _ props ->
      foldl (\s (Tuple f e) ->
        let fn = recordFieldName f
        in addRecField v fn (addWrite (FieldKey v fn) e s))
        st
        props
    GoRecordUpdateNative _ (GoVar src) props ->
      let
        updFields = Set.fromFoldable (map (recordFieldName <<< fst) props)
        s1 = addRecCopy v src updFields st
      in foldl (\s (Tuple f e) ->
        let fn = recordFieldName f
        in addRecField v fn (addWrite (FieldKey v fn) e s))
        s1
        props
    GoVar src ->
      addRecCopy v src Set.empty (addWrite (ScalarKey v) rhs st)
    _ ->
      let s1 = addWrite (ScalarKey v) rhs st
      in s1 { recordTainted = Set.insert v s1.recordTainted }

  declareVar v mbRhs st =
    if Set.member v st.declared || Set.member v st.tainted then
      st { tainted = Set.insert v st.tainted, recordTainted = Set.insert v st.recordTainted }
    else
      let s1 = st { declared = Set.insert v st.declared }
      in case mbRhs of
        Just rhs -> recordWriteToVar v rhs s1
        Nothing -> addWrite (ScalarKey v) (GoInt 0) (s1 { recordTainted = Set.insert v s1.recordTainted })

  taintAll tokens st =
    foldl (\s v -> s { tainted = Set.insert v s.tainted, recordTainted = Set.insert v s.recordTainted }) st tokens

  walkMany st xs = foldl walk st xs

  walk st = case _ of
    GoAssign v rhs ->
      walk (declareVar v (Just rhs) st) rhs
    GoMutate lhs rhs ->
      let
        st1 =
          if lhs == "_" then st
          else if isSimpleIdent lhs then recordWriteToVar lhs rhs st
          else case String.split (Pattern ".") lhs of
            [ v, f ] | isSimpleIdent v && isSimpleIdent f ->
              addRecField v f (addWrite (FieldKey v f) rhs st)
            _ ->
              case String.stripPrefix (Pattern "var ") lhs of
                Just rest -> case String.stripSuffix (Pattern " int64") rest of
                  Just v | isSimpleIdent v -> declareVar v (Just rhs) st
                  _ -> taintAll (extractIdentTokens lhs) st
                Nothing -> st
      in walk st1 rhs
    GoPrefixOp "&" (GoVar v) ->
      st { tainted = Set.insert v st.tainted, recordTainted = Set.insert v st.recordTainted }
    GoPrefixOp _ e -> walk st e
    GoRaw { text } ->
      let t = String.trim text
      in case String.stripPrefix (Pattern "var ") t of
        Just rest ->
          case String.stripSuffix (Pattern " int64") rest of
            Just v | isSimpleIdent v -> declareVar v Nothing st
            _ -> case String.split (Pattern " int64 = ") rest of
              [ v, rhsStr ] | isSimpleIdent v && isSimpleIdent (String.trim rhsStr) ->
                declareVar v (Just (GoVar (String.trim rhsStr))) st
              _ -> taintAll (extractIdentTokens rest) st
        Nothing ->
          case String.stripPrefix (Pattern "_ = ") t of
            Just _ -> st
            Nothing ->
              if rawCouldMutateOrAddr t then taintAll (extractIdentTokens t) st
              else st
    GoFor _ ss -> walkMany st ss
    GoForRange hdr ss -> walkMany (taintAll (extractIdentTokens hdr) st) ss
    GoBlock ss -> walkMany st ss
    GoIfElse c y n -> walkMany (walkMany (walk st c) y) n
    GoReturn e -> walk st e
    GoCall fn args -> walkMany (walk st fn) args
    GoTypeApply f _ -> walk st f
    GoSelector e _ -> walk st e
    GoFuncBlock ps ss _ -> walkMany (taintAll (map fst ps) st) ss
    GoFuncLit ps ss ret _ -> walk (walkMany (taintAll (map fst ps) st) ss) ret
    GoConstructor _ _ _ args -> walkMany st args
    GoConstructorDict _ args -> walkMany st args
    GoConstructorAccess e _ _ _ _ -> walk st e
    GoBoxStructPointer _ e -> walk st e
    GoBoxIntArray e -> walk st e
    GoUnboxIntArray e -> walk st e
    GoFreshFilterArray e -> walk st e
    GoStructValue _ _ args -> walkMany st args
    GoRecordDict _ ps -> walkMany st (map snd ps)
    GoRecordUpdateNative _ o ps -> walkMany (walk st o) (map snd ps)
    GoRecordUpdateDict o ps -> walkMany (walk st o) (map snd ps)
    GoRecordUpdateStatic o _ u1 u2 -> walkMany (walkMany (walk st o) (map snd u1)) (map snd u2)
    GoRecordAccess e _ -> walk st e
    GoStructAccess e _ -> walk st e
    GoRecordFieldAccess e _ -> walk st e
    GoRecordAccessStatic e _ _ -> walk st e
    GoBinOp _ l r -> walk (walk st l) r
    GoTypeAssertion e _ -> walk st e
    GoIndex e i -> walk (walk st e) i
    GoIIFE k b bd -> walk (walk (taintAll [ k ] st) b) bd
    GoLetRec bs bd -> walk (walkMany (taintAll (map fst bs) st) (map snd bs)) bd
    GoBranch bs d -> walk (foldl (\s (Tuple c v) -> walk (walk s c) v) st bs) d
    _ -> st

  propagateRecFields copies fields0 = goProp fields0
    where
    edges = Map.toUnfoldable copies :: Array (Tuple String (Array (Tuple String (Set String))))
    goProp cur =
      let
        step m (Tuple dst cs) =
          let
            extra = foldl (\acc (Tuple src _) -> Set.union acc (fromMaybe Set.empty (Map.lookup src cur))) Set.empty cs
          in if Set.isEmpty extra then m
             else Map.alter (\prev -> Just (Set.union (fromMaybe Set.empty prev) extra)) dst m
        next = foldl step cur edges
      in if next == cur then cur else goProp next
rawCouldMutateOrAddr :: String -> Boolean
rawCouldMutateOrAddr t =
  String.contains (Pattern ":=") t
    || String.contains (Pattern " = ") t
    || String.contains (Pattern "+=") t
    || String.contains (Pattern "-=") t
    || String.contains (Pattern "*=") t
    || String.contains (Pattern "/=") t
    || String.contains (Pattern "%=") t
    || String.contains (Pattern "&=") t
    || String.contains (Pattern "|=") t
    || String.contains (Pattern "^=") t
    || String.contains (Pattern "++") t
    || String.contains (Pattern "--") t
    || String.contains (Pattern "&") t
extractIdentTokens :: String -> Array String
extractIdentTokens text = go 0 "" []
  where
  len = String.length text
  isId ch = (ch >= "a" && ch <= "z") || (ch >= "A" && ch <= "Z") || (ch >= "0" && ch <= "9") || ch == "_"
  go i cur acc
    | i >= len = if cur == "" then acc else Array.snoc acc cur
    | otherwise =
        let ch = String.take 1 (String.drop i text)
        in if isId ch then go (i + 1) (cur <> ch) acc
           else if cur == "" then go (i + 1) "" acc
           else go (i + 1) "" (Array.snoc acc cur)
isSignedInt32 :: Int -> Boolean
isSignedInt32 n = n >= (-2147483648) && n <= 2147483647
intLitOf :: GoExpr -> Maybe Int
intLitOf = case _ of
  GoInt n -> Just n
  GoCall (GoVar "int64") [ GoInt n ] -> Just n
  _ -> Nothing
isProvenInt32 :: Set String -> Set Int32Key -> GoExpr -> Boolean
isProvenInt32 int32Slices proven = go
  where
  isInt32SliceReadRaw txt =
    case String.stripPrefix (Pattern "int64(") (String.trim txt) >>= String.stripSuffix (Pattern ")") of
      Just inner -> case String.indexOf (Pattern "[") inner of
        Just idx -> Set.member (String.trim (String.take idx inner)) int32Slices
        Nothing -> false
      Nothing -> false

  go = case _ of
    GoInt n -> isSignedInt32 n
    GoRaw { text } | isInt32SliceReadRaw text -> true
    GoVar v -> Set.member (ScalarKey v) proven
    GoStructAccess (GoVar v) f -> Set.member (FieldKey v f) proven
    GoRecordFieldAccess (GoVar v) f -> Set.member (FieldKey v (recordFieldName f)) proven
    GoCall (GoVar "int64") [ GoInt n ] -> isSignedInt32 n
    GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ _ ] ] -> true
    GoCall (GoVar fn) [ a, b ] | fn == "min" || fn == "max" -> go a && go b
    GoCall (GoSelector (GoVar "gopurs_runtime") m) args
      | m == "IntAdd"
          || m == "IntSub"
          || m == "IntMul"
          || m == "IntNegate"
          || m == "IntBitAnd"
          || m == "IntBitOr"
          || m == "IntBitXor"
          || m == "IntBitNot"
          || m == "IntShl"
          || m == "IntShr"
          || m == "IntZshr" -> true
      | m == "IntModPos64" -> case args of
          [ _, d ] -> case intLitOf d of
            Just n -> n > 0 && n <= 2147483647
            Nothing -> false
          _ -> false
      | otherwise -> false
    GoBinOp "&" a b ->
      isNonNegInt32Lit a || isNonNegInt32Lit b
    GoBinOp ">>" a b ->
      go a && case intLitOf b of
        Just n -> n >= 0 && n <= 63
        Nothing -> false
    expr | matchGuardedMul expr /= Nothing -> true
    _ -> false

  isNonNegInt32Lit e = case intLitOf e of
    Just n -> n >= 0 && n <= 2147483647
    Nothing -> false
isRuntimeGoExpr :: GoExpr -> Boolean
isRuntimeGoExpr = case _ of
  GoVar _ -> true
  GoIndex _ _ -> true
  GoSelector _ _ -> true
  GoStructAccess _ _ -> true
  GoRecordFieldAccess _ _ -> true
  GoCall (GoVar name) [ arg ] | name == "int64" || name == "int32" || name == "int" -> isRuntimeGoExpr arg
  GoCall _ _ -> true
  GoBinOp _ l r -> isRuntimeGoExpr l || isRuntimeGoExpr r
  GoPrefixOp _ v -> isRuntimeGoExpr v
  _ -> false
rewriteGuardedMuls :: Set String -> Set Int32Key -> GoExpr -> GoExpr
rewriteGuardedMuls int32Slices proven = go
  where
  go = case _ of
    GoCall fn args ->
      let
        args' = map go args
        rebuilt = GoCall fn args'
      in case matchGuardedMul rebuilt of
        Just { checkedSide, shift, lhs, rhs } ->
          let checkedExpr = if checkedSide == "guardedLeft" then lhs else rhs
          in if shift >= 32 && isProvenInt32 int32Slices proven checkedExpr && (isRuntimeGoExpr lhs || isRuntimeGoExpr rhs) then
               if intLitOf lhs == Just 1 && isProvenInt32 int32Slices proven rhs then rhs
               else if intLitOf rhs == Just 1 && isProvenInt32 int32Slices proven lhs then lhs
               else GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "*" lhs rhs ] ]
             else GoCall (go fn) args'
        Nothing -> GoCall (go fn) args'
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoFor lbl ss -> GoFor lbl (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (map go ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (map go ss) (go ret) rt
    GoTypeApply f tys -> GoTypeApply (go f) tys
    GoSelector e f -> GoSelector (go e) f
    GoConstructor t s tys args -> GoConstructor t s tys (map go args)
    GoConstructorDict t args -> GoConstructorDict t (map go args)
    GoConstructorAccess o s tys i b -> GoConstructorAccess (go o) s tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (map go) ps)
    GoRecordUpdateStatic o sz u1 u2 -> GoRecordUpdateStatic (go o) sz (map (map go) u1) (map (map go) u2)
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o sz i -> GoRecordAccessStatic (go o) sz i
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoIIFE k b bd -> GoIIFE k (go b) (go bd)
    GoLetRec bs bd -> GoLetRec (map (map go) bs) (go bd)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other
type CountedIV =
  { iv :: String
  , ivLoop :: String
  , limitRoot :: String
  , inclusive :: Boolean
  }
type SubSlicePlan =
  { sliceVar :: String
  , base :: Maybe String
  , minOff :: Int
  , maxOff :: Int
  , subVar :: String
  , isInt64 :: Boolean
  }
formatOffset :: Int -> String
formatOffset o
  | o > 0 = " + " <> show o
  | o < 0 = " - " <> show (-o)
  | otherwise = ""
buildSubSliceExpr :: String -> String -> SubSlicePlan -> String
buildSubSliceExpr hiExcl ivStartExpr p =
  if p.minOff > 0 && p.minOff == p.maxOff then
    case p.base of
      Nothing -> p.sliceVar <> "[" <> show p.minOff <> ":][:" <> hiExcl <> "]"
      Just b -> p.sliceVar <> "[" <> b <> " + " <> show p.minOff <> ":][:" <> hiExcl <> "]"
  else if p.minOff >= 0 then
    case p.base of
      Nothing -> p.sliceVar <> "[:" <> hiExcl <> formatOffset p.maxOff <> "]"
      Just b -> p.sliceVar <> "[" <> b <> " : " <> b <> " + " <> hiExcl <> formatOffset p.maxOff <> "]"
  else
    let
      basePrefix = case p.base of
        Nothing -> ""
        Just b -> b <> " + "
      lo = basePrefix <> ivStartExpr <> formatOffset p.minOff
      hi = basePrefix <> hiExcl <> formatOffset p.maxOff
    in p.sliceVar <> "[" <> lo <> " : " <> hi <> "]"
type RangeOptResult =
  { rangeGuards :: Array String
  , invBeforeGuard :: Set String
  , stmts :: Array GoExpr
  }
type Int21Deps =
  { subs :: Set String
  , invs :: Set String
  }
optimizeLoopIntRangeMuls
  :: CountedIV
  -> String
  -> Map String String
  -> Array SubSlicePlan
  -> Array { key :: Tuple String GoExpr, varName :: String, slotTy :: GoType, decl :: GoExpr }
  -> Array GoExpr
  -> RangeOptResult
optimizeLoopIntRangeMuls civ hiExcl hoistedKinds plans invIdxEntries stmts =
  let
    noOp = { rangeGuards: [], invBeforeGuard: Set.empty, stmts }
    int64Subs :: Map String SubSlicePlan
    int64Subs = Map.fromFoldable (Array.mapMaybe (\p -> if p.isInt64 then Just (Tuple p.subVar p) else Nothing) plans)
    int64Invs :: Set String
    int64Invs = Set.fromFoldable (Array.mapMaybe (\e -> if e.slotTy == TypeInt64 then Just e.varName else Nothing) invIdxEntries)
    int64Hoisted :: Set String
    int64Hoisted = Set.fromFoldable
      (Array.mapMaybe (\(Tuple h k) -> if k == "gopurs_runtime.STArrayInts" then Just h else Nothing)
        (Map.toUnfoldable hoistedKinds :: Array (Tuple String String)))
    int32Hoisted :: Set String
    int32Hoisted = Set.fromFoldable
      (Array.mapMaybe (\(Tuple h k) -> if k == "gopurs_runtime.STArrayInt32s" then Just h else Nothing)
        (Map.toUnfoldable hoistedKinds :: Array (Tuple String String)))
    int32Slices :: Set String
    int32Slices = Set.union int32Hoisted
      (Set.fromFoldable (Array.mapMaybe (\p -> if Set.member p.sliceVar int32Hoisted then Just p.subVar else Nothing) plans))
  in
    if (Map.isEmpty int64Subs && Set.isEmpty int64Invs && Set.isEmpty int32Slices) || not (Array.any hasLoopRangeMul stmts) then
      noOp
    else
      let
        -- Collect local writes to check whether any int64 slice is mutated inside the loop
        uncondWrites = collectLoopLocalWrites stmts
        uncondInt32 = solveUncondInt32 civ.iv uncondWrites
        writeSafety = checkInt64SliceWrites int64Subs int64Hoisted uncondInt32 stmts
        canInt32 = writeSafety.allWritesInt32
        canInt21 = not writeSafety.hasAnyInt64Write
      in
        if not canInt32 && not canInt21 then noOp
        else
          let
            maybeSubMap = collectMaybeSubLocals int64Subs stmts
            invAliasMap = collectInvAliasLocals int64Invs stmts
            solved = solveLoopIntRanges civ.iv canInt32 canInt21 int32Slices int64Subs invAliasMap maybeSubMap uncondWrites
            rewritten = rewriteLoopRangeMuls canInt32 canInt21 int32Slices int64Subs invAliasMap maybeSubMap solved.v32 solved.v21 stmts
            used21Subs = rewritten.used21Subs
            used32Subs = Set.difference rewritten.used32Subs used21Subs
            used21Invs = rewritten.used21Invs
            sub21Guards = Array.mapMaybe
              (\sub -> map (\p -> "gopurs_runtime.AllInt21(" <> buildSubSliceExpr hiExcl civ.ivLoop p <> ")") (Map.lookup sub int64Subs))
              (Set.toUnfoldable used21Subs :: Array String)
            sub32Guards = Array.mapMaybe
              (\sub -> map (\p -> "gopurs_runtime.AllInt32(" <> buildSubSliceExpr hiExcl civ.ivLoop p <> ")") (Map.lookup sub int64Subs))
              (Set.toUnfoldable used32Subs :: Array String)
            inv21Guards = map
              (\iv -> "uint64(" <> iv <> ".V0 + (1<<21))>>22 == 0")
              (Set.toUnfoldable used21Invs :: Array String)
          in
            if rewritten.count == 0 then noOp
            else
              { rangeGuards: sub21Guards <> sub32Guards <> inv21Guards
              , invBeforeGuard: used21Invs
              , stmts: rewritten.stmts
              }
hasLoopRangeMul :: GoExpr -> Boolean
hasLoopRangeMul = go
  where
  isWideGuardedMul e = case matchGuardedMul e of
    Just g -> g.shift >= 32
    Nothing -> false

  go = case _ of
    e@(GoCall _ _) | isWideGuardedMul e -> true
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ _, _ ] -> true
    GoCall (GoFuncBlock [] ss _) [] -> Array.any go ss
    GoCall (GoFuncLit [] ss ret _) [] -> Array.any go ss || go ret
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoAssign _ e -> go e
    GoMutate _ e -> go e
    GoReturn e -> go e
    GoCall fn args -> go fn || Array.any go args
    GoBinOp _ l r -> go l || go r
    GoPrefixOp _ e -> go e
    GoIndex e i -> go e || go i
    GoSelector e _ -> go e
    GoStructAccess e _ -> go e
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ ps -> Array.any (go <<< snd) ps
    GoRecordUpdateNative _ o ps -> go o || Array.any (go <<< snd) ps
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    GoFor _ _ -> false
    GoForRange _ _ -> false
    _ -> false
collectLoopLocalWrites :: Array GoExpr -> { writes :: Map String (Array GoExpr), tainted :: Set String }
collectLoopLocalWrites = foldl go { writes: Map.empty, tainted: Set.empty }
  where
  addW v e st = st { writes = Map.alter (\m -> Just (Array.snoc (fromMaybe [] m) e)) v st.writes }
  go st = case _ of
    GoAssign v rhs -> addW v rhs st
    GoMutate lhs rhs ->
      case String.stripPrefix (Pattern "var ") lhs of
        Just rest ->
          case Array.index (String.split (Pattern " ") (String.trim rest)) 0 of
            Just v | isSimpleIdent v -> addW v rhs st
            _ -> st
        Nothing ->
          if isSimpleIdent lhs && lhs /= "_" then addW lhs rhs st
          else st
    GoBlock ss -> foldl go st ss
    GoIfElse _ y n -> foldl go (foldl go st y) n
    GoCall (GoFuncBlock [] ss _) [] -> foldl go st ss
    GoCall (GoFuncLit [] ss _ _) [] -> foldl go st ss
    GoCall _ args -> foldl go st args
    GoReturn e -> go st e
    GoRaw { text } ->
      let t = String.trim text
      in case String.stripPrefix (Pattern "var ") t of
        Just rest ->
          case String.split (Pattern " = ") rest of
            [ lhsPart, rhsPart ] ->
              case Array.index (String.split (Pattern " ") (String.trim lhsPart)) 0 of
                Just v | isSimpleIdent v ->
                  let r = String.trim rhsPart
                  in if isSimpleIdent r then addW v (GoVar r) st
                     else st { tainted = Set.insert v st.tainted }
                _ -> st
            _ -> st
        Nothing ->
          case String.split (Pattern " = ") t of
            [ lhsPart, rhsPart ] ->
              let l = String.trim lhsPart
              in if isSimpleIdent l && l /= "_" then addW l (rawGo (String.trim rhsPart)) st
                 else st
            _ -> st
    GoFor _ _ -> st
    GoForRange _ _ -> st
    GoFuncBlock _ _ _ -> st
    GoFuncLit _ _ _ _ -> st
    _ -> st
solveUncondInt32 :: String -> { writes :: Map String (Array GoExpr), tainted :: Set String } -> Set String
solveUncondInt32 iv { writes, tainted } =
  let
    keys = Array.filter (\v -> not (Set.member v tainted)) (Set.toUnfoldable (Map.keys writes) :: Array String)
    step cur =
      let
        next = foldl
          (\acc v ->
            let ws = fromMaybe [] (Map.lookup v writes)
            in if not (Array.null ws) && Array.all (isProvenInt32 Set.empty (Set.map ScalarKey acc)) ws then Set.insert v acc
               else acc)
          cur
          keys
      in if Set.size next == Set.size cur then cur else step next
  in step (Set.singleton iv)
checkInt64SliceWrites
  :: Map String SubSlicePlan
  -> Set String
  -> Set String
  -> Array GoExpr
  -> { hasAnyInt64Write :: Boolean, allWritesInt32 :: Boolean }
checkInt64SliceWrites int64Subs int64Hoisted uncondInt32 =
  foldl go { hasAnyInt64Write: false, allWritesInt32: true }
  where
  isTargetSlice s = Map.member s int64Subs || Set.member s int64Hoisted
  provenKeys = Set.map ScalarKey uncondInt32

  sliceTargetOf lhs = case String.indexOf (Pattern "[") lhs of
    Just idx ->
      let base = String.trim (String.take idx lhs)
      in if isSimpleIdent base && isTargetSlice base then Just base else Nothing
    Nothing -> Nothing

  go st = case _ of
    GoMutate lhs rhs -> case sliceTargetOf lhs of
      Just _ ->
        { hasAnyInt64Write: true
        , allWritesInt32: st.allWritesInt32 && isProvenInt32 Set.empty provenKeys rhs
        }
      Nothing -> st
    GoRaw { text } ->
      case String.split (Pattern " = ") (String.trim text) of
        [ lhsPart, _ ] -> case sliceTargetOf lhsPart of
          Just _ -> { hasAnyInt64Write: true, allWritesInt32: false }
          Nothing -> st
        _ -> st
    GoBlock ss -> foldl go st ss
    GoIfElse _ y n -> foldl go (foldl go st y) n
    GoCall (GoFuncBlock [] ss _) [] -> foldl go st ss
    GoCall (GoFuncLit [] ss _ _) [] -> foldl go st ss
    GoCall _ args -> foldl go st args
    GoReturn e -> go st e
    GoFor _ _ -> st
    GoForRange _ _ -> st
    GoFuncBlock _ _ _ -> st
    GoFuncLit _ _ _ _ -> st
    _ -> st
collectMaybeSubLocals :: Map String SubSlicePlan -> Array GoExpr -> Map String String
collectMaybeSubLocals int64Subs = foldl go Map.empty
  where
  go acc = case _ of
    GoAssign v (GoStructValue "Data.Maybe.Maybe" _ [ GoIndex (GoVar sub) _, GoRaw { text: "true" } ])
      | Map.member sub int64Subs -> Map.insert v sub acc
    GoAssign v (GoVar src) -> case Map.lookup src acc of
      Just sub -> Map.insert v sub acc
      Nothing -> acc
    GoBlock ss -> foldl go acc ss
    GoIfElse _ y n -> foldl go (foldl go acc y) n
    _ -> acc
collectInvAliasLocals :: Set String -> Array GoExpr -> Map String String
collectInvAliasLocals int64Invs stmts =
  let
    seed = Map.fromFoldable (map (\v -> Tuple v v) (Set.toUnfoldable int64Invs :: Array String))
    go acc = case _ of
      GoAssign v (GoVar src) -> case Map.lookup src acc of
        Just invRoot -> Map.insert v invRoot acc
        Nothing -> acc
      GoBlock ss -> foldl go acc ss
      GoIfElse _ y n -> foldl go (foldl go acc y) n
      _ -> acc
  in foldl go seed stmts
matchInt64SubRead :: Map String SubSlicePlan -> GoExpr -> Maybe String
matchInt64SubRead int64Subs = case _ of
  GoIndex (GoVar sub) _ | Map.member sub int64Subs -> Just sub
  GoRaw { text } ->
    let t = String.trim text
    in case String.indexOf (Pattern "[") t of
      Just idx ->
        let base = String.trim (String.take idx t)
        in if isSimpleIdent base && Map.member base int64Subs && String.stripSuffix (Pattern "]") t /= Nothing then
             Just base
           else Nothing
      Nothing -> Nothing
  _ -> Nothing
matchV0Access :: GoExpr -> Maybe String
matchV0Access = case _ of
  GoSelector (GoVar v) "V0" -> Just v
  GoStructAccess (GoVar v) "V0" -> Just v
  GoConstructorAccess (GoVar v) _ _ 0 _ -> Just v
  _ -> Nothing
exprInt32Deps
  :: Boolean
  -> Set String
  -> Map String SubSlicePlan
  -> Map String String
  -> Map String String
  -> Map String (Set String)
  -> GoExpr
  -> Maybe (Set String)
exprInt32Deps canInt32 int32Slices int64Subs invAliasMap maybeSubMap v32 = go
  where
  isInt32SliceReadRaw t =
    case String.stripPrefix (Pattern "int64(") (String.trim t) >>= String.stripSuffix (Pattern ")") of
      Just inner -> case String.indexOf (Pattern "[") inner of
        Just idx -> Set.member (String.trim (String.take idx inner)) int32Slices
        Nothing -> false
      Nothing -> false

  go = case _ of
    GoInt n | isSignedInt32 n -> Just Set.empty
    GoCall (GoVar "int64") [ GoInt n ] | isSignedInt32 n -> Just Set.empty
    GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ _ ] ] -> Just Set.empty
    GoCall (GoVar "int64") [ GoIndex (GoVar sl) _ ] | Set.member sl int32Slices -> Just Set.empty
    GoRaw { text } | isInt32SliceReadRaw text -> Just Set.empty
    GoVar v -> Map.lookup v v32
    e | canInt32 && matchInt64SubRead int64Subs e /= Nothing ->
      map Set.singleton (matchInt64SubRead int64Subs e)
    e | matchV0Access e /= Nothing -> case matchV0Access e of
      Just mv ->
        if canInt32 then
          case Map.lookup mv maybeSubMap of
            Just sub -> Just (Set.singleton sub)
            Nothing -> Nothing
        else Nothing
      Nothing -> Nothing
    GoCall (GoSelector (GoVar "gopurs_runtime") m) args
      | m == "IntAdd" || m == "IntSub" || m == "IntMul" || m == "IntMulSlow"
          || m == "IntNegate" || m == "IntBitAnd" || m == "IntBitOr" || m == "IntBitXor"
          || m == "IntBitNot" || m == "IntShl" || m == "IntShr" || m == "IntZshr" ->
          Just Set.empty
      | m == "IntModPos64" -> case args of
          [ _, d ] -> case intLitOf d of
            Just n | n > 0 && n <= 2147483647 -> Just Set.empty
            _ -> Nothing
          _ -> Nothing
      | otherwise -> Nothing
    GoBinOp "&" a b ->
      case intLitOf a, intLitOf b of
        Just n, _ | n >= 0 && n <= 2147483647 -> Just Set.empty
        _, Just n | n >= 0 && n <= 2147483647 -> Just Set.empty
        _, _ -> Nothing
    GoBinOp ">>" a b -> case intLitOf b of
      Just n | n >= 0 && n <= 63 -> go a
      _ -> Nothing
    e | matchGuardedMul e /= Nothing -> Just Set.empty
    _ ->
      let _ = invAliasMap
      in Nothing
exprInt21Deps
  :: Boolean
  -> Map String SubSlicePlan
  -> Map String String
  -> Map String String
  -> Map String Int21Deps
  -> GoExpr
  -> Maybe Int21Deps
exprInt21Deps canInt21 int64Subs invAliasMap maybeSubMap v21
  | not canInt21 = const Nothing
  | otherwise = go
  where
  emptyD = { subs: Set.empty, invs: Set.empty }
  go = case _ of
    GoInt n | n >= (-2097152) && n <= 2097151 -> Just emptyD
    GoCall (GoVar "int64") [ GoInt n ] | n >= (-2097152) && n <= 2097151 -> Just emptyD
    GoVar v -> Map.lookup v v21
    e | matchInt64SubRead int64Subs e /= Nothing ->
      map (\sub -> { subs: Set.singleton sub, invs: Set.empty }) (matchInt64SubRead int64Subs e)
    e | matchV0Access e /= Nothing -> case matchV0Access e of
      Just mv ->
        case Map.lookup mv invAliasMap of
          Just invRoot -> Just { subs: Set.empty, invs: Set.singleton invRoot }
          Nothing -> map (\sub -> { subs: Set.singleton sub, invs: Set.empty }) (Map.lookup mv maybeSubMap)
      Nothing -> Nothing
    _ -> Nothing
solveLoopIntRanges
  :: String
  -> Boolean
  -> Boolean
  -> Set String
  -> Map String SubSlicePlan
  -> Map String String
  -> Map String String
  -> { writes :: Map String (Array GoExpr), tainted :: Set String }
  -> { v32 :: Map String (Set String), v21 :: Map String Int21Deps }
solveLoopIntRanges iv canInt32 canInt21 int32Slices int64Subs invAliasMap maybeSubMap { writes, tainted } =
  let
    keys = Array.filter (\v -> not (Set.member v tainted)) (Set.toUnfoldable (Map.keys writes) :: Array String)
    merge21 a b = { subs: Set.union a.subs b.subs, invs: Set.union a.invs b.invs }
    step st =
      let
        nextV21 = foldl
          (\acc v ->
            if Map.member v acc then acc
            else
              let ws = fromMaybe [] (Map.lookup v writes)
              in if Array.null ws then acc
                 else case traverse (exprInt21Deps canInt21 int64Subs invAliasMap maybeSubMap acc) ws of
                   Just ds -> Map.insert v (foldl merge21 { subs: Set.empty, invs: Set.empty } ds) acc
                   Nothing -> acc)
          st.v21
          keys
        nextV32 = foldl
          (\acc v ->
            if Map.member v acc then acc
            else
              case Map.lookup v nextV21 of
                Just d21 -> Map.insert v d21.subs acc
                Nothing ->
                  let ws = fromMaybe [] (Map.lookup v writes)
                  in if Array.null ws then acc
                     else case traverse (exprInt32Deps canInt32 int32Slices int64Subs invAliasMap maybeSubMap acc) ws of
                       Just ds -> Map.insert v (foldl Set.union Set.empty ds) acc
                       Nothing -> acc)
          st.v32
          keys
      in
        if Map.size nextV32 == Map.size st.v32 && Map.size nextV21 == Map.size st.v21 then st
        else step { v32: nextV32, v21: nextV21 }
  in
    step { v32: Map.singleton iv Set.empty, v21: Map.empty }
rewriteLoopRangeMuls
  :: Boolean
  -> Boolean
  -> Set String
  -> Map String SubSlicePlan
  -> Map String String
  -> Map String String
  -> Map String (Set String)
  -> Map String Int21Deps
  -> Array GoExpr
  -> { stmts :: Array GoExpr, used32Subs :: Set String, used21Subs :: Set String, used21Invs :: Set String, count :: Int }
rewriteLoopRangeMuls canInt32 canInt21 int32Slices int64Subs invAliasMap maybeSubMap v32 v21 stmts =
  let
    emptyAcc = { used32Subs: Set.empty, used21Subs: Set.empty, used21Invs: Set.empty, count: 0 }
    mergeAcc a b =
      { used32Subs: Set.union a.used32Subs b.used32Subs
      , used21Subs: Set.union a.used21Subs b.used21Subs
      , used21Invs: Set.union a.used21Invs b.used21Invs
      , count: a.count + b.count
      }

    goArray ss = foldl
      (\st s ->
        let r = goExpr s
        in { stmts: Array.snoc st.stmts r.expr, acc: mergeAcc st.acc r.acc })
      { stmts: [], acc: emptyAcc }
      ss

    asInt32 e =
      case exprInt32Deps canInt32 int32Slices int64Subs invAliasMap maybeSubMap v32 e of
        Just s -> Just { subs32: s, subs21: Set.empty, invs21: Set.empty }
        Nothing -> map (\d -> { subs32: Set.empty, subs21: d.subs, invs21: d.invs })
          (exprInt21Deps canInt21 int64Subs invAliasMap maybeSubMap v21 e)

    wrap32Mul a b = GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "*" a b ] ]

    goExpr = case _ of
      GoCall (GoFuncBlock [] ss rt) [] ->
        let r = goArray ss
        in { expr: GoCall (GoFuncBlock [] r.stmts rt) [], acc: r.acc }
      GoCall (GoFuncLit [] ss ret rt) [] ->
        let rs = goArray ss
            rr = goExpr ret
        in { expr: GoCall (GoFuncLit [] rs.stmts rr.expr rt) [], acc: mergeAcc rs.acc rr.acc }
      GoCall fn args ->
        let
          ra = goArray args
          rebuilt = GoCall fn ra.stmts
        in case matchGuardedMul rebuilt of
          Just g | g.shift >= 32 ->
            let checked = if g.checkedSide == "guardedLeft" then g.lhs else g.rhs
            in case exprInt32Deps canInt32 int32Slices int64Subs invAliasMap maybeSubMap v32 checked of
              Just deps ->
                { expr: wrap32Mul g.lhs g.rhs
                , acc: mergeAcc ra.acc { used32Subs: deps, used21Subs: Set.empty, used21Invs: Set.empty, count: 1 }
                }
              Nothing ->
                let rf = goExpr fn
                in { expr: GoCall rf.expr ra.stmts, acc: mergeAcc rf.acc ra.acc }
          _ -> case rebuilt of
            GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ a', b' ] | canInt21 ->
              case exprInt21Deps canInt21 int64Subs invAliasMap maybeSubMap v21 a', asInt32 b' of
                Just dA, Just dB ->
                  { expr: wrap32Mul a' b'
                  , acc: mergeAcc ra.acc
                      { used32Subs: dB.subs32
                      , used21Subs: Set.union dA.subs dB.subs21
                      , used21Invs: Set.union dA.invs dB.invs21
                      , count: 1
                      }
                  }
                _, _ -> case asInt32 a', exprInt21Deps canInt21 int64Subs invAliasMap maybeSubMap v21 b' of
                  Just dA, Just dB ->
                    { expr: wrap32Mul a' b'
                    , acc: mergeAcc ra.acc
                        { used32Subs: dA.subs32
                        , used21Subs: Set.union dB.subs dA.subs21
                        , used21Invs: Set.union dB.invs dA.invs21
                        , count: 1
                        }
                    }
                  _, _ -> { expr: rebuilt, acc: ra.acc }
            _ ->
              let rf = goExpr fn
              in { expr: GoCall rf.expr ra.stmts, acc: mergeAcc rf.acc ra.acc }
      GoBlock ss ->
        let r = goArray ss
        in { expr: GoBlock r.stmts, acc: r.acc }
      GoIfElse c y n ->
        let rc = goExpr c
            ry = goArray y
            rn = goArray n
        in { expr: GoIfElse rc.expr ry.stmts rn.stmts, acc: mergeAcc rc.acc (mergeAcc ry.acc rn.acc) }
      GoAssign k e ->
        let r = goExpr e
        in { expr: GoAssign k r.expr, acc: r.acc }
      GoMutate k e ->
        let r = goExpr e
        in { expr: GoMutate k r.expr, acc: r.acc }
      GoReturn e ->
        let r = goExpr e
        in { expr: GoReturn r.expr, acc: r.acc }
      GoBinOp op l r ->
        let rl = goExpr l
            rr = goExpr r
        in { expr: GoBinOp op rl.expr rr.expr, acc: mergeAcc rl.acc rr.acc }
      GoPrefixOp op e ->
        let r = goExpr e
        in { expr: GoPrefixOp op r.expr, acc: r.acc }
      GoIndex e i ->
        let re = goExpr e
            ri = goExpr i
        in { expr: GoIndex re.expr ri.expr, acc: mergeAcc re.acc ri.acc }
      GoSelector e f ->
        let r = goExpr e
        in { expr: GoSelector r.expr f, acc: r.acc }
      GoStructAccess e f ->
        let r = goExpr e
        in { expr: GoStructAccess r.expr f, acc: r.acc }
      GoStructValue n tys args ->
        let r = goArray args
        in { expr: GoStructValue n tys r.stmts, acc: r.acc }
      GoRecordDict ty ps ->
        let
          step st (Tuple k v) =
            let rv = goExpr v
            in { ps: Array.snoc st.ps (Tuple k rv.expr), acc: mergeAcc st.acc rv.acc }
          r = foldl step { ps: [], acc: emptyAcc } ps
        in { expr: GoRecordDict ty r.ps, acc: r.acc }
      GoRecordUpdateNative ty o ps ->
        let
          ro = goExpr o
          step st (Tuple k v) =
            let rv = goExpr v
            in { ps: Array.snoc st.ps (Tuple k rv.expr), acc: mergeAcc st.acc rv.acc }
          r = foldl step { ps: [], acc: ro.acc } ps
        in { expr: GoRecordUpdateNative ty ro.expr r.ps, acc: r.acc }
      -- Do not descend into nested loops or closures
      other -> { expr: other, acc: emptyAcc }

    res = goArray stmts
  in
    { stmts: res.stmts
    , used32Subs: res.acc.used32Subs
    , used21Subs: res.acc.used21Subs
    , used21Invs: res.acc.used21Invs
    , count: res.acc.count
    }

-- Analyze which local variables inside a hoisted loop body are guaranteed to
-- hold signed int32 values, returning for each proven variable the set of
-- pre-loop int64 root variables whose initial values must satisfy
-- `int64(int32(v)) == v` at loop entry.
analyzeFastInt32Pokes
  :: Set String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array GoExpr
  -> Map String (Set String)
analyzeFastInt32Pokes int32HoistedVars info resolveRoot isInvariantRoot stmts =
  if Set.isEmpty int32HoistedVars then Map.empty
  else
    let
      headerInt64 = Map.fromFoldable (Array.mapMaybe parseInt64Header stmts)
      writes = collectWrites stmts
      invSeed = foldl
        (\acc v ->
          let r = resolveRoot v
          in if isInvariantRoot r && not (Map.member r writes) then Map.insert r (Set.singleton r) acc else acc)
        Map.empty
        (Array.fromFoldable (Set.union (Map.keys info.aliases) (collectReferencedVars stmts)))
      loopVarSet = Set.fromFoldable (Map.values headerInt64)
      initLoopMap = foldl
        (\acc (Tuple iterV loopV) ->
          Map.insert iterV (Set.singleton loopV) (Map.insert loopV (Set.singleton loopV) acc))
        invSeed
        (Map.toUnfoldable headerInt64 :: Array (Tuple String String))
      initLocals = foldl (\acc k -> Map.insert k Set.empty acc) initLoopMap
        (Array.filter (\k -> not (Set.member k loopVarSet) && not (Map.member k headerInt64))
          (Set.toUnfoldable (Map.keys writes) :: Array String))
      fixStep m =
        let
          m1 = foldl
            (\acc (Tuple k ws) ->
              if Set.member k loopVarSet then acc
              else case evalAllWrites acc ws of
                Just deps -> Map.insert k deps acc
                Nothing -> Map.delete k acc)
            m
            (Map.toUnfoldable writes :: Array (Tuple String (Array GoExpr)))
          m2 = foldl
            (\acc (Tuple iterV loopV) ->
              case Map.lookup loopV writes of
                Nothing -> acc
                Just ws -> case evalAllWrites acc ws of
                  Just deps ->
                    let d' = Set.insert loopV deps
                    in Map.insert iterV d' (Map.insert loopV d' acc)
                  Nothing -> Map.delete iterV (Map.delete loopV acc))
            m1
            (Map.toUnfoldable headerInt64 :: Array (Tuple String String))
        in
          if m2 == m then m2 else fixStep m2
    in
      fixStep initLocals
  where
  parseInt64Header = case _ of
    GoRaw { text } -> do
      rest <- String.stripPrefix (Pattern "var ") (String.trim text)
      case String.split (Pattern " int64 = ") rest of
        [ iv, lp ] | isSimpleIdent iv && isSimpleIdent (String.trim lp) ->
          Just (Tuple iv (String.trim lp))
        _ -> Nothing
    _ -> Nothing

  isInt32HoistedReadRaw t =
    case String.stripPrefix (Pattern "int64(") (String.trim t) >>= String.stripSuffix (Pattern ")") of
      Just inner -> case String.indexOf (Pattern "[") inner of
        Just idx -> Set.member (String.trim (String.take idx inner)) int32HoistedVars
        Nothing -> false
      Nothing -> false

  isInt32MaybeStructRaw t =
    case String.indexOf (Pattern "{int64(") t of
      Just idx ->
        let rest = String.drop (idx + 7) t
        in case String.indexOf (Pattern "[") rest of
          Just bIdx -> Set.member (String.trim (String.take bIdx rest)) int32HoistedVars
          Nothing -> false
      Nothing -> false

  evalAllWrites m ws =
    if Array.null ws then Nothing
    else foldl
      (\acc e -> do
        d0 <- acc
        d1 <- evalExpr m e
        pure (Set.union d0 d1))
      (Just Set.empty)
      ws

  evalExpr m = case _ of
    GoInt n | n >= bottom && n <= top -> Just Set.empty
    GoCall (GoVar "int64") [ GoInt n ] | n >= bottom && n <= top -> Just Set.empty
    GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ _ ] ] -> Just Set.empty
    GoCall (GoVar "int64") [ GoIndex (GoVar hV) _ ] | Set.member hV int32HoistedVars -> Just Set.empty
    GoRaw { text }
      | isInt32HoistedReadRaw text || isInt32MaybeStructRaw text -> Just Set.empty
      | otherwise -> case Int.fromString (String.trim text) of
          Just n | n >= bottom && n <= top -> Just Set.empty
          _ -> Nothing
    GoVar v -> Map.lookup v m
    GoSelector (GoVar v) "V0" -> case Map.lookup v m of
      Just deps | Set.isEmpty deps -> Just Set.empty
      _ -> Nothing
    GoStructAccess (GoVar v) "V0" -> case Map.lookup v m of
      Just deps | Set.isEmpty deps -> Just Set.empty
      _ -> Nothing
    GoCall (GoVar fn) [ a, b ] | fn == "min" || fn == "max" -> do
      da <- evalExpr m a
      db <- evalExpr m b
      pure (Set.union da db)
    GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Fail") _) _ ->
      Just Set.empty
    expr@(GoCall _ _) | matchGuardedMul expr /= Nothing ->
      Just Set.empty
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
      | Array.elem fn
          [ "IntAdd", "IntSub", "IntMul", "IntMulExact32", "IntMulSlow", "IntNegate"
          , "IntBitAnd", "IntBitOr", "IntBitXor", "IntBitNot"
          , "IntShl", "IntShr", "IntZshr"
          ] -> Just Set.empty
      | fn == "IntModPos64" || fn == "IntMod" -> case args of
          [ _, d ] | Just n <- intLitOf d, n > 0 && n <= top -> Just Set.empty
          _ -> Nothing
      | fn == "IntDivPos64" -> case args of
          [ a, d ] | Just n <- intLitOf d, n > 0 && n <= top -> evalExpr m a
          _ -> Nothing
      | fn == "IntDiv" -> case args of
          [ a, d ] | Just n <- intLitOf d, n /= 0 && n /= (-1) && n >= bottom && n <= top -> evalExpr m a
          _ -> Nothing
      | otherwise -> Nothing
    GoBinOp ">>" a b | Just n <- intLitOf b, n >= 0 && n <= 31 ->
      evalExpr m a
    GoBinOp "&" a b -> case a, b of
      GoInt n, _ | n >= 0 && n <= top -> Just Set.empty
      _, GoInt n | n >= 0 && n <= top -> Just Set.empty
      GoCall (GoVar "int64") [ GoInt n ], _ | n >= 0 && n <= top -> Just Set.empty
      _, GoCall (GoVar "int64") [ GoInt n ] | n >= 0 && n <= top -> Just Set.empty
      _, _ -> Nothing
    _ -> Nothing

  collectWrites = foldl go Map.empty
    where
    addW k e acc = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) e)) k acc
    go acc = case _ of
      GoAssign k e | isSimpleIdent k -> addW k e acc
      GoMutate k e | k /= "_" && isSimpleIdent k -> addW k e acc
      GoBlock ss -> foldl go acc ss
      GoIfElse (GoRaw { text }) yes no ->
        case matchHoistedBoundsTop text of
          Just (Tuple _ hV) | Set.member hV int32HoistedVars ->
            case unwrapInt64Else no of
              [ GoAssign slowV slowCall
              , GoIfElse (GoSelector (GoVar slowV1) "V1") [ GoMutate _ (GoSelector (GoVar slowV2) "V0") ] defStmts
              ] | slowV == slowV1 && slowV == slowV2 && slowPeekMaybeArrVar slowCall /= Nothing ->
                foldl go (foldl go acc yes) defStmts
              [ GoMutate _ slowCall ] | slowPeekMaybeArrVar slowCall /= Nothing ->
                foldl go acc yes
              _ -> foldl go (foldl go acc yes) no
          _ -> foldl go (foldl go acc yes) no
      GoIfElse _ y n -> foldl go (foldl go acc y) n
      GoFor _ ss -> foldl go acc ss
      GoForRange _ ss -> foldl go acc ss
      _ -> acc

  collectReferencedVars = foldl go Set.empty
    where
    go acc = case _ of
      GoVar v -> Set.insert v acc
      GoAssign _ e -> go acc e
      GoMutate _ e -> go acc e
      GoCall f args -> foldl go (go acc f) args
      GoBinOp _ l r -> go (go acc l) r
      GoPrefixOp _ e -> go acc e
      GoSelector e _ -> go acc e
      GoBlock ss -> foldl go acc ss
      GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
      GoFor _ ss -> foldl go acc ss
      GoForRange _ ss -> foldl go acc ss
      GoReturn e -> go acc e
      _ -> acc

-- Return true if any variable whose root is in `roots` is passed as an argument
-- to a non-runtime function call inside `stmts`. Promoting such an STArray from
-- int32 to int64 in an outer loop would break inner callees that expect STArrayInt32s.
int32ArraysPassedToCalls :: (String -> String) -> Set String -> Array GoExpr -> Boolean
int32ArraysPassedToCalls resolveRoot roots = Array.any check
  where
  argMentionsRoot = case _ of
    GoVar v -> Set.member (resolveRoot v) roots
    _ -> false

  isRuntimeCall = case _ of
    GoSelector (GoVar "gopurs_runtime") _ -> true
    GoTypeApply (GoSelector (GoVar "gopurs_runtime") _) _ -> true
    GoVar _ -> true
    _ -> false

  check = case _ of
    GoCall callee args ->
      (not (isRuntimeCall callee) && Array.any argMentionsRoot args)
        || check callee
        || Array.any check args
    GoBlock ss -> Array.any check ss
    GoIfElse c y n -> check c || Array.any check y || Array.any check n
    GoFor _ ss -> Array.any check ss
    GoForRange _ ss -> Array.any check ss
    GoAssign _ e -> check e
    GoMutate _ e -> check e
    GoReturn e -> check e
    GoBinOp _ l r -> check l || check r
    GoPrefixOp _ e -> check e
    GoSelector e _ -> check e
    GoRecordDict _ ps -> Array.any (check <<< snd) ps
    GoRecordUpdateNative _ o ps -> check o || Array.any (check <<< snd) ps
    GoStructValue _ _ args -> Array.any check args
    GoConstructor _ _ _ args -> Array.any check args
    _ -> false

-- Rewrite hoisted int32 slice reads/writes to promoted []int64 slices inside a committed fast loop.
rewriteInt32ToInt64Slice :: Map String String -> GoExpr -> GoExpr
rewriteInt32ToInt64Slice renameMap = rw
  where
  entries :: Array (Tuple String String)
  entries = Map.toUnfoldable renameMap

  rewriteRaw text =
    foldl
      (\acc (Tuple h h64) -> replaceWord h h64 (unwrapInt64SliceRead h acc))
      text
      entries

  isWordChar ch =
    (ch >= "a" && ch <= "z") || (ch >= "A" && ch <= "Z") || (ch >= "0" && ch <= "9") || ch == "_"

  replaceWord word repl = scanWord
    where
    wLen = String.length word
    scanWord rest = case String.indexOf (Pattern word) rest of
      Nothing -> rest
      Just idx ->
        let
          before = String.take idx rest
          after = String.drop (idx + wLen) rest
          prevOk = idx == 0 || not (isWordChar (String.drop (idx - 1) before))
          nextOk = String.length after == 0 || not (isWordChar (String.take 1 after))
        in
          if prevOk && nextOk then before <> repl <> scanWord after
          else before <> word <> scanWord after

  unwrapInt64SliceRead h text =
    let pat = "int64(" <> h <> "["
    in case String.indexOf (Pattern pat) text of
      Nothing -> text
      Just idx ->
        let
          before = String.take idx text
          after = String.drop (idx + 6) text
        in case String.indexOf (Pattern "])") after of
          Nothing -> text
          Just closeIdx ->
            before <> String.take (closeIdx + 1) after <> unwrapInt64SliceRead h (String.drop (closeIdx + 2) after)

  rewriteLhs lhs =
    foldl (\acc (Tuple h h64) -> replaceWord h h64 acc) lhs entries

  lhsTargetsPromoted lhs =
    Array.any (\(Tuple h _) -> String.stripPrefix (Pattern (h <> "[")) lhs /= Nothing) entries

  rw = case _ of
    GoMutate lhs (GoCall (GoVar "int32") [ val ]) | lhsTargetsPromoted lhs ->
      GoMutate (rewriteLhs lhs) (rw val)
    GoMutate lhs rhs -> GoMutate (rewriteLhs lhs) (rw rhs)
    GoAssign k rhs -> GoAssign k (rw rhs)
    GoCall (GoVar "int64") [ GoIndex (GoVar h) i ] | Just h64 <- Map.lookup h renameMap ->
      GoIndex (GoVar h64) (rw i)
    GoVar h | Just h64 <- Map.lookup h renameMap -> GoVar h64
    GoRaw r -> GoRaw (r { text = rewriteRaw r.text })
    GoBlock ss -> GoBlock (map rw ss)
    GoIfElse c y n -> GoIfElse (rw c) (map rw y) (map rw n)
    GoFor lbl ss -> GoFor lbl (map rw ss)
    GoForRange hdr ss -> GoForRange (rewriteRaw hdr) (map rw ss)
    GoReturn e -> GoReturn (rw e)
    GoCall fn args -> GoCall (rw fn) (map rw args)
    GoBinOp op l r -> GoBinOp op (rw l) (rw r)
    GoPrefixOp op e -> GoPrefixOp op (rw e)
    GoIndex e i -> GoIndex (rw e) (rw i)
    GoSelector e f -> GoSelector (rw e) f
    GoTypeAssertion e ty -> GoTypeAssertion (rw e) ty
    GoRecordDict ty ps -> GoRecordDict ty (map (map rw) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (rw o) (map (map rw) ps)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (map rw ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (map rw ss) (rw ret) rt
    GoStructValue n tys args -> GoStructValue n tys (map rw args)
    GoConstructor t s tys args -> GoConstructor t s tys (map rw args)
    other -> other
