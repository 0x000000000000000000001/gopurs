module Gopurs.Opt.Linear.STArrayLoops.Int32Range.FastPokes
  ( analyzeFastInt32Pokes
  , int32ArraysPassedToCalls
  , rewriteInt32ToInt64Slice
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
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..))
import Gopurs.Ast.Walk (anyGoExprChild, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Linear.STArrayLoops.Common (LoopInfo, matchHoistedBoundsTop, slowPeekMaybeArrVar, unwrapInt64Else)
import Gopurs.Opt.Linear.STArrayLoops.Int32Range.Proof (intLitOf, matchGuardedMul)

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
      writes = collectFastInt32Writes int32HoistedVars stmts
      invSeed = foldl
        (\acc v ->
          let r = resolveRoot v
          in if isInvariantRoot r && not (Map.member r writes) then Map.insert r (Set.singleton r) acc else acc)
        Map.empty
        (Array.fromFoldable (Set.union (Map.keys info.aliases) (collectReferencedVars stmts)))
      loopVarSet = Set.fromFoldable (Map.values headerInt64)
      preLoopMutated = Set.fromFoldable
        (Array.filter (\k -> not (Set.member k info.declared) && not (Set.member k loopVarSet) && not (Map.member k headerInt64))
          (Set.toUnfoldable (Map.keys writes) :: Array String))
      initLoopMap = foldl
        (\acc (Tuple iterV loopV) ->
          Map.insert iterV (Set.singleton loopV) (Map.insert loopV (Set.singleton loopV) acc))
        invSeed
        (Map.toUnfoldable headerInt64 :: Array (Tuple String String))
      initLocals = foldl
        (\acc k -> Map.insert k (if Set.member k preLoopMutated then Set.singleton k else Set.empty) acc)
        initLoopMap
        (Array.filter (\k -> not (Set.member k loopVarSet) && not (Map.member k headerInt64))
          (Set.toUnfoldable (Map.keys writes) :: Array String))
      evalAll m ws =
        if Array.null ws then Nothing
        else foldl
          (\acc e -> do
            d0 <- acc
            d1 <- evalFastInt32Expr int32HoistedVars m e
            pure (Set.union d0 d1))
          (Just Set.empty)
          ws
      fixStep m =
        let
          m1 = foldl
            (\acc (Tuple k ws) ->
              if Set.member k loopVarSet then acc
              else case evalAll acc ws of
                Just deps ->
                  let d' = if Set.member k preLoopMutated then Set.insert k deps else deps
                  in Map.insert k d' acc
                Nothing -> Map.delete k acc)
            m
            (Map.toUnfoldable writes :: Array (Tuple String (Array GoExpr)))
          m2 = foldl
            (\acc (Tuple iterV loopV) ->
              case Map.lookup loopV writes of
                Nothing -> acc
                Just ws -> case evalAll acc ws of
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

parseInt64Header :: GoExpr -> Maybe (Tuple String String)
parseInt64Header = case _ of
  GoRaw { text } -> do
    rest <- String.stripPrefix (Pattern "var ") (String.trim text)
    case String.split (Pattern " int64 = ") rest of
      [ iv, lp ] | isSimpleIdent iv && isSimpleIdent (String.trim lp) ->
        Just (Tuple iv (String.trim lp))
      _ -> Nothing
  _ -> Nothing

evalFastInt32Expr :: Set String -> Map String (Set String) -> GoExpr -> Maybe (Set String)
evalFastInt32Expr int32HoistedVars m = evalExpr
  where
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

  evalExpr = case _ of
    GoInt n | n >= bottom && n <= top -> Just Set.empty
    GoCall (GoVar "int64") [ GoInt n ] | n >= bottom && n <= top -> Just Set.empty
    GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ _ ] ] -> Just Set.empty
    GoCall (GoVar "int64") [ GoIndex (GoVar hV) _ ] | Set.member hV int32HoistedVars -> Just Set.empty
    GoCall (GoVar "int64") [ GoVar v ] -> Map.lookup v m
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
      da <- evalExpr a
      db <- evalExpr b
      pure (Set.union da db)
    GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Fail") _) _ ->
      Just Set.empty
    expr@(GoCall _ _) | matchGuardedMul expr /= Nothing ->
      Just Set.empty
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
      | Array.elem fn
          [ "IntAdd", "IntSub", "IntMul", "IntMulExact32", "IntMulSlow", "IntMulGuardedLeft", "IntMulGuardedRight", "IntNegate"
          , "IntBitAnd", "IntBitOr", "IntBitXor", "IntBitNot"
          , "IntShl", "IntShr", "IntZshr"
          ] -> Just Set.empty
      | fn == "IntModPos64" || fn == "IntMod" -> case args of
          [ _, d ] | Just n <- intLitOf d, n > 0 && n <= top -> Just Set.empty
          _ -> Nothing
      | fn == "IntDivPos64" -> case args of
          [ a, d ] | Just n <- intLitOf d, n > 0 && n <= top -> evalExpr a
          _ -> Nothing
      | fn == "IntDiv" -> case args of
          [ a, d ] | Just n <- intLitOf d, n /= 0 && n /= (-1) && n >= bottom && n <= top -> evalExpr a
          _ -> Nothing
      | otherwise -> Nothing
    GoBinOp ">>" a b | Just n <- intLitOf b, n >= 0 && n <= 31 ->
      evalExpr a
    GoBinOp "&" a b -> case a, b of
      GoInt n, _ | n >= 0 && n <= top -> Just Set.empty
      _, GoInt n | n >= 0 && n <= top -> Just Set.empty
      GoCall (GoVar "int64") [ GoInt n ], _ | n >= 0 && n <= top -> Just Set.empty
      _, GoCall (GoVar "int64") [ GoInt n ] | n >= 0 && n <= top -> Just Set.empty
      _, _ -> Nothing
    _ -> Nothing

collectFastInt32Writes :: Set String -> Array GoExpr -> Map String (Array GoExpr)
collectFastInt32Writes int32HoistedVars = foldl go Map.empty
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

collectReferencedVars :: Array GoExpr -> Set String
collectReferencedVars = foldl go Set.empty
  where
  go acc = case _ of
    GoVar v -> Set.insert v acc
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    other -> foldGoExprChildren go acc other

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
    other -> anyGoExprChild check other

-- Rewrite hoisted int32 slice reads/writes to promoted []int64 slices inside a committed fast loop.
rewriteInt32ToInt64Slice :: Map String String -> GoExpr -> GoExpr
rewriteInt32ToInt64Slice renameMap = rw
  where
  entries :: Array (Tuple String String)
  entries = Map.toUnfoldable renameMap

  rewriteRaw text =
    foldl
      (\acc (Tuple h h64) ->
        let
          replaced = replaceWord h h64 (unwrapInt64SliceRead h acc)
        in
          case String.stripPrefix (Pattern (h64 <> " = gopurs_runtime.STArrayInt32s(")) (String.trim replaced) of
            Just rest -> h64 <> " = gopurs_runtime.STArrayInts(" <> rest
            Nothing -> replaced)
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
    GoCall (GoVar "int64") [ GoIndex (GoVar h) i ] | Just h64 <- Map.lookup h renameMap ->
      GoIndex (GoVar h64) (rw i)
    GoVar h | Just h64 <- Map.lookup h renameMap -> GoVar h64
    GoRaw r -> GoRaw (r { text = rewriteRaw r.text })
    GoForRange hdr ss -> GoForRange (rewriteRaw hdr) (map rw ss)
    other -> mapGoExprChildren rw other
