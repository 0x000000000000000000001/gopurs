module Gopurs.Opt.Linear.STArrayLoops.Int32Range
  ( CountedIV
  , SubSlicePlan
  , buildSubSliceExpr
  , formatOffset
  , optimizeLoopIntRangeMuls
  , module FastPokesExport
  , module ProofExport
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
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Walk (anyGoExprChild, isSimpleIdent)
import Gopurs.Opt.Linear.STArrayLoops.Int32Range.FastPokes (ByteDeps, ForRangeBounds, Int32ReturnMap, analyzeFastBytePokes, analyzeFastInt32Pokes, classifyByteHoistedSlices, computeInt32ReturnFns, int32ArraysPassedToCalls, rewriteInt32ToByteSlice, rewriteInt32ToInt64Slice) as FastPokesExport
import Gopurs.Opt.Linear.STArrayLoops.Int32Range.Proof (Int32Key(..), isProvenInt32, isSignedInt32, matchGuardedMul)
import Gopurs.Opt.Linear.STArrayLoops.Int32Range.Proof (intLitOf, rawCouldMutateOrAddr, simplifyProvenInt32Muls) as ProofExport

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

type RangeOptResult =
  { rangeGuards :: Array String
  , invBeforeGuard :: Set String
  , stmts :: Array GoExpr
  }

type Int21Deps =
  { subs :: Set String
  , invs :: Set String
  }

type RangeMulEnv =
  { canInt32 :: Boolean
  , canInt21 :: Boolean
  , int32Slices :: Set String
  , int64Subs :: Map String SubSlicePlan
  , invAliasMap :: Map String String
  , maybeSubMap :: Map String String
  , v32 :: Map String (Set String)
  , v21 :: Map String Int21Deps
  }

type RangeMulAcc =
  { used32Subs :: Set String
  , used21Subs :: Set String
  , used21Invs :: Set String
  , count :: Int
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
      (Array.mapMaybe (\(Tuple h k) -> if k == "gopurs_runtime.STArrayInt32s" || k == "gopurs_runtime.STArrayBytes" then Just h else Nothing)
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
            env = { canInt32, canInt21, int32Slices, int64Subs, invAliasMap, maybeSubMap, v32: solved.v32, v21: solved.v21 }
            rewritten = rewriteLoopRangeMuls env stmts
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
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    GoFor _ _ -> false
    GoForRange _ _ -> false
    other -> anyGoExprChild go other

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
      | m == "IntAdd" || m == "IntSub" || m == "IntMul" || m == "IntMulSlow" || m == "IntMulGuardedLeft" || m == "IntMulGuardedRight"
          || m == "IntNegate" || m == "IntBitAnd" || m == "IntBitOr" || m == "IntBitXor"
          || m == "IntBitNot" || m == "IntShl" || m == "IntShr" || m == "IntZshr" ->
          Just Set.empty
      | m == "IntModPos64" -> case args of
          [ _, d ] -> case ProofExport.intLitOf d of
            Just n | n > 0 && n <= 2147483647 -> Just Set.empty
            _ -> Nothing
          _ -> Nothing
      | otherwise -> Nothing
    GoBinOp "&" a b ->
      case ProofExport.intLitOf a, ProofExport.intLitOf b of
        Just n, _ | n >= 0 && n <= 2147483647 -> Just Set.empty
        _, Just n | n >= 0 && n <= 2147483647 -> Just Set.empty
        _, _ -> Nothing
    GoBinOp ">>" a b -> case ProofExport.intLitOf b of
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

emptyRangeMulAcc :: RangeMulAcc
emptyRangeMulAcc = { used32Subs: Set.empty, used21Subs: Set.empty, used21Invs: Set.empty, count: 0 }

mergeRangeMulAcc :: RangeMulAcc -> RangeMulAcc -> RangeMulAcc
mergeRangeMulAcc a b =
  { used32Subs: Set.union a.used32Subs b.used32Subs
  , used21Subs: Set.union a.used21Subs b.used21Subs
  , used21Invs: Set.union a.used21Invs b.used21Invs
  , count: a.count + b.count
  }

rewriteLoopRangeMuls
  :: RangeMulEnv
  -> Array GoExpr
  -> { stmts :: Array GoExpr, used32Subs :: Set String, used21Subs :: Set String, used21Invs :: Set String, count :: Int }
rewriteLoopRangeMuls env stmts =
  let res = rwRangeMulArray env stmts
  in
    { stmts: res.stmts
    , used32Subs: res.acc.used32Subs
    , used21Subs: res.acc.used21Subs
    , used21Invs: res.acc.used21Invs
    , count: res.acc.count
    }

rwRangeMulArray :: RangeMulEnv -> Array GoExpr -> { stmts :: Array GoExpr, acc :: RangeMulAcc }
rwRangeMulArray env = foldl
  (\st s ->
    let r = rwRangeMulExpr env s
    in { stmts: Array.snoc st.stmts r.expr, acc: mergeRangeMulAcc st.acc r.acc })
  { stmts: [], acc: emptyRangeMulAcc }

rwRangeMulExpr :: RangeMulEnv -> GoExpr -> { expr :: GoExpr, acc :: RangeMulAcc }
rwRangeMulExpr env = goExpr
  where
  asInt32 e =
    case exprInt32Deps env.canInt32 env.int32Slices env.int64Subs env.invAliasMap env.maybeSubMap env.v32 e of
      Just s -> Just { subs32: s, subs21: Set.empty, invs21: Set.empty }
      Nothing -> map (\d -> { subs32: Set.empty, subs21: d.subs, invs21: d.invs })
        (exprInt21Deps env.canInt21 env.int64Subs env.invAliasMap env.maybeSubMap env.v21 e)

  wrap32Mul a b = GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "*" a b ] ]

  goExpr = case _ of
    GoCall (GoFuncBlock [] ss rt) [] ->
      let r = rwRangeMulArray env ss
      in { expr: GoCall (GoFuncBlock [] r.stmts rt) [], acc: r.acc }
    GoCall (GoFuncLit [] ss ret rt) [] ->
      let rs = rwRangeMulArray env ss
          rr = goExpr ret
      in { expr: GoCall (GoFuncLit [] rs.stmts rr.expr rt) [], acc: mergeRangeMulAcc rs.acc rr.acc }
    GoCall fn args ->
      let
        ra = rwRangeMulArray env args
        rebuilt = GoCall fn ra.stmts
      in case matchGuardedMul rebuilt of
        Just g | g.shift >= 32 ->
          let checked = if g.checkedSide == "guardedLeft" then g.lhs else g.rhs
          in case exprInt32Deps env.canInt32 env.int32Slices env.int64Subs env.invAliasMap env.maybeSubMap env.v32 checked of
            Just deps ->
              { expr: wrap32Mul g.lhs g.rhs
              , acc: mergeRangeMulAcc ra.acc { used32Subs: deps, used21Subs: Set.empty, used21Invs: Set.empty, count: 1 }
              }
            Nothing ->
              let rf = goExpr fn
              in { expr: GoCall rf.expr ra.stmts, acc: mergeRangeMulAcc rf.acc ra.acc }
        _ -> case rebuilt of
          GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ a', b' ] | env.canInt21 ->
            case exprInt21Deps env.canInt21 env.int64Subs env.invAliasMap env.maybeSubMap env.v21 a', asInt32 b' of
              Just dA, Just dB ->
                { expr: wrap32Mul a' b'
                , acc: mergeRangeMulAcc ra.acc
                    { used32Subs: dB.subs32
                    , used21Subs: Set.union dA.subs dB.subs21
                    , used21Invs: Set.union dA.invs dB.invs21
                    , count: 1
                    }
                }
              _, _ -> case asInt32 a', exprInt21Deps env.canInt21 env.int64Subs env.invAliasMap env.maybeSubMap env.v21 b' of
                Just dA, Just dB ->
                  { expr: wrap32Mul a' b'
                  , acc: mergeRangeMulAcc ra.acc
                      { used32Subs: dA.subs32
                      , used21Subs: Set.union dB.subs dA.subs21
                      , used21Invs: Set.union dB.invs dA.invs21
                      , count: 1
                      }
                  }
                _, _ -> { expr: rebuilt, acc: ra.acc }
          _ ->
            let rf = goExpr fn
            in { expr: GoCall rf.expr ra.stmts, acc: mergeRangeMulAcc rf.acc ra.acc }
    GoBlock ss ->
      let r = rwRangeMulArray env ss
      in { expr: GoBlock r.stmts, acc: r.acc }
    GoIfElse c y n ->
      let rc = goExpr c
          ry = rwRangeMulArray env y
          rn = rwRangeMulArray env n
      in { expr: GoIfElse rc.expr ry.stmts rn.stmts, acc: mergeRangeMulAcc rc.acc (mergeRangeMulAcc ry.acc rn.acc) }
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
      in { expr: GoBinOp op rl.expr rr.expr, acc: mergeRangeMulAcc rl.acc rr.acc }
    GoPrefixOp op e ->
      let r = goExpr e
      in { expr: GoPrefixOp op r.expr, acc: r.acc }
    GoIndex e i ->
      let re = goExpr e
          ri = goExpr i
      in { expr: GoIndex re.expr ri.expr, acc: mergeRangeMulAcc re.acc ri.acc }
    GoSelector e f ->
      let r = goExpr e
      in { expr: GoSelector r.expr f, acc: r.acc }
    GoStructAccess e f ->
      let r = goExpr e
      in { expr: GoStructAccess r.expr f, acc: r.acc }
    GoStructValue n tys args ->
      let r = rwRangeMulArray env args
      in { expr: GoStructValue n tys r.stmts, acc: r.acc }
    GoRecordDict ty ps ->
      let
        step st (Tuple k v) =
          let rv = goExpr v
          in { ps: Array.snoc st.ps (Tuple k rv.expr), acc: mergeRangeMulAcc st.acc rv.acc }
        r = foldl step { ps: [], acc: emptyRangeMulAcc } ps
      in { expr: GoRecordDict ty r.ps, acc: r.acc }
    GoRecordUpdateNative ty o ps ->
      let
        ro = goExpr o
        step st (Tuple k v) =
          let rv = goExpr v
          in { ps: Array.snoc st.ps (Tuple k rv.expr), acc: mergeRangeMulAcc st.acc rv.acc }
        r = foldl step { ps: [], acc: ro.acc } ps
      in { expr: GoRecordUpdateNative ty ro.expr r.ps, acc: r.acc }
    -- Do not descend into nested loops or closures
    other -> { expr: other, acc: emptyRangeMulAcc }
