module Gopurs.Opt.Linear.STArrayLoops.Int32Range.FastPokes
  ( ByteDeps
  , ForRangeBounds
  , Int32ReturnMap
  , analyzeFastBytePokes
  , analyzeFastInt32Pokes
  , classifyByteHoistedSlices
  , computeInt32ReturnFns
  , int32ArraysPassedToCalls
  , rewriteInt32ToByteSlice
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
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.Walk (anyGoExprChild, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Linear.STArrayLoops.Common (LoopInfo, matchHoistedBoundsTop, slowPeekMaybeArrVar, unwrapInt64Else)
import Gopurs.Opt.Linear.STArrayLoops.Int32Range.Proof (intLitOf, matchGuardedMul)

type ForRangeBounds =
  { iv :: String
  , loVar :: Maybe String
  , hiVar :: Maybe String
  }

-- Maps module-local `TypeInt64`-returning function names to the set of
-- 0-based `TypeInt64` parameter indices that must be signed int32 for every
-- return value of the function to be guaranteed signed int32.
type Int32ReturnMap = Map String (Set Int)

computeInt32ReturnFns :: String -> Array GoDecl -> Int32ReturnMap
computeInt32ReturnFns modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    fnList = Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn | fn.name.owner == ownerTag && fn.result == TypeInt64 -> Just fn
        _ -> Nothing)
      decls
    step curMap =
      Map.fromFoldable $ Array.mapMaybe
        (\fn -> map (Tuple fn.name.name) (analyzeFnInt32Return curMap fn))
        fnList
    fix prev =
      let next = step prev
      in if next == prev then next else fix next
  in
    fix Map.empty

analyzeFnInt32Return
  :: Int32ReturnMap
  -> { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType, body :: GoExpr }
  -> Maybe (Set Int)
analyzeFnInt32Return retMap fn =
  let
    bodyStmts = case fn.body of
      GoBlock ss -> ss
      GoFuncBlock _ ss _ -> ss
      other -> [ other ]
    retInfo = collectFnReturns bodyStmts
  in
    if retInfo.hasOpaqueReturn || Array.null retInfo.returns then Nothing
    else
      let
        hdrPairs = collectAllInt64Headers bodyStmts
        hdrDup = Set.size (Set.fromFoldable (map (\(Tuple iv _) -> iv) hdrPairs)) /= Array.length hdrPairs
      in if hdrDup then Nothing
      else
        let
          headerInt64 = Map.fromFoldable hdrPairs
          writes = collectFastInt32Writes Set.empty bodyStmts
          int64Params = Array.mapMaybe
            (\i -> case Array.index fn.params i of
              Just (Tuple p TypeInt64) -> Just (Tuple p i)
              _ -> Nothing)
            (Array.range 0 (Array.length fn.params - 1))
          paramIdxMap = Map.fromFoldable int64Params
          paramNames = Map.keys paramIdxMap
          loopVarSet = Set.fromFoldable (Map.values headerInt64)
          initParamMap = foldl (\acc (Tuple p _) -> Map.insert p (Set.singleton p) acc) Map.empty int64Params
          initLoopMap = foldl
            (\acc (Tuple iterV loopV) ->
              if Set.member loopV paramNames then
                Map.insert iterV (Set.singleton loopV) (Map.insert loopV (Set.singleton loopV) acc)
              else acc)
            initParamMap
            hdrPairs
          initLocals = foldl
            (\acc k ->
              if Set.member k loopVarSet || Map.member k headerInt64 || Set.member k paramNames then acc
              else Map.insert k Set.empty acc)
            initLoopMap
            (Set.toUnfoldable (Map.keys writes) :: Array String)
          evalAll m ws =
            if Array.null ws then Nothing
            else foldl
              (\acc e -> do
                d0 <- acc
                d1 <- evalFastInt32Expr retMap Set.empty m e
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
                      let d' = if Set.member k paramNames then Set.insert k deps else deps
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
                        let d' = if Set.member loopV paramNames then Set.insert loopV deps else deps
                        in Map.insert iterV d' (Map.insert loopV d' acc)
                      Nothing -> Map.delete iterV (Map.delete loopV acc))
                m1
                hdrPairs
            in
              if m2 == m then m2 else fixStep m2
          finalMap = fixStep initLocals
          retDeps = foldl
            (\acc e -> do
              d0 <- acc
              d1 <- evalFastInt32Expr retMap Set.empty finalMap e
              pure (Set.union d0 d1))
            (Just Set.empty)
            retInfo.returns
        in
          retDeps >>= \deps ->
            foldl
              (\acc v -> do
                s <- acc
                idx <- Map.lookup v paramIdxMap
                pure (Set.insert idx s))
              (Just Set.empty)
              (Set.toUnfoldable deps :: Array String)

collectAllInt64Headers :: Array GoExpr -> Array (Tuple String String)
collectAllInt64Headers = Array.concatMap go
  where
  go s = case parseInt64Header s of
    Just pair -> [ pair ]
    Nothing -> case s of
      GoBlock ss -> Array.concatMap go ss
      GoIfElse _ y n -> Array.concatMap go y <> Array.concatMap go n
      GoFor _ ss -> Array.concatMap go ss
      GoForRange _ ss -> Array.concatMap go ss
      _ -> []

collectFnReturns :: Array GoExpr -> { returns :: Array GoExpr, hasOpaqueReturn :: Boolean }
collectFnReturns = foldl go { returns: [], hasOpaqueReturn: false }
  where
  go acc = case _ of
    GoReturn e -> acc { returns = Array.snoc acc.returns e }
    GoRaw { text } ->
      let t = String.trim text
      in if t == "return" || String.stripPrefix (Pattern "return ") t /= Nothing || String.contains (Pattern "\nreturn") t then
           acc { hasOpaqueReturn = true }
         else acc
    GoBlock ss -> foldl go acc ss
    GoIfElse _ y n -> foldl go (foldl go acc y) n
    GoFor _ ss -> foldl go acc ss
    GoForRange _ ss -> foldl go acc ss
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    _ -> acc

-- Analyze which local variables inside a hoisted loop body are guaranteed to
-- hold signed int32 values, returning for each proven variable the set of
-- pre-loop int64 root variables whose initial values must satisfy
-- `int64(int32(v)) == v` at loop entry.
analyzeFastInt32Pokes
  :: Int32ReturnMap
  -> Maybe ForRangeBounds
  -> Set String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array GoExpr
  -> Map String (Set String)
analyzeFastInt32Pokes retMap mbRangeBounds int32HoistedVars info resolveRoot isInvariantRoot stmts =
  if Set.isEmpty int32HoistedVars then Map.empty
  else
    let
      headerInt64 = Map.fromFoldable (Array.mapMaybe parseInt64Header stmts)
      writes = collectFastInt32Writes int32HoistedVars stmts
      invSeed0 = foldl
        (\acc v ->
          let r = resolveRoot v
          in if isInvariantRoot r && not (Map.member r writes) then Map.insert r (Set.singleton r) acc else acc)
        Map.empty
        (Array.fromFoldable (Set.union (Map.keys info.aliases) (collectReferencedVars stmts)))
      -- A `for iv := lo; iv < hi; iv++` counter lies strictly inside [lo, hi-1]
      -- whenever lo and hi are invariant signed int32 bounds and iv is never
      -- reassigned inside the loop body.
      invSeed = case mbRangeBounds of
        Just { iv, loVar, hiVar }
          | not (Map.member iv writes) ->
              let
                loOk = case loVar of
                  Nothing -> Just Set.empty
                  Just lv ->
                    let r = resolveRoot lv
                    in if isInvariantRoot r && not (Map.member r writes) then Just (Set.singleton r) else Nothing
                hiOk = case hiVar of
                  Nothing -> Just Set.empty
                  Just hv ->
                    let r = resolveRoot hv
                    in if isInvariantRoot r && not (Map.member r writes) then Just (Set.singleton r) else Nothing
              in case loOk, hiOk of
                Just dl, Just dh -> Map.insert iv (Set.union dl dh) invSeed0
                _, _ -> invSeed0
        _ -> invSeed0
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
            d1 <- evalFastInt32Expr retMap int32HoistedVars m e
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
  GoMutate lhs (GoVar lp) | isSimpleIdent lp -> do
    rest <- String.stripPrefix (Pattern "var ") (String.trim lhs)
    case String.split (Pattern " ") (String.trim rest) of
      [ iv, "int64" ] | isSimpleIdent iv -> Just (Tuple iv lp)
      _ -> Nothing
  GoRaw { text } -> do
    rest <- String.stripPrefix (Pattern "var ") (String.trim text)
    case String.split (Pattern " int64 = ") rest of
      [ iv, lp ] | isSimpleIdent iv && isSimpleIdent (String.trim lp) ->
        Just (Tuple iv (String.trim lp))
      _ -> Nothing
  _ -> Nothing

evalFastInt32Expr :: Int32ReturnMap -> Set String -> Map String (Set String) -> GoExpr -> Maybe (Set String)
evalFastInt32Expr retMap int32HoistedVars m = evalExpr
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
    GoCall (GoRef (SymbolReference sym)) args -> evalInt32RetCall sym.name args
    GoCall (GoVar fnName) args | Map.member fnName retMap -> evalInt32RetCall fnName args
    GoBinOp ">>" a b | Just n <- intLitOf b, n >= 0 && n <= 31 ->
      evalExpr a
    GoBinOp "&" a b -> case a, b of
      GoInt n, _ | n >= 0 && n <= top -> Just Set.empty
      _, GoInt n | n >= 0 && n <= top -> Just Set.empty
      GoCall (GoVar "int64") [ GoInt n ], _ | n >= 0 && n <= top -> Just Set.empty
      _, GoCall (GoVar "int64") [ GoInt n ] | n >= 0 && n <= top -> Just Set.empty
      _, _ -> Nothing
    _ -> Nothing

  evalInt32RetCall fnName args = do
    reqParams <- Map.lookup fnName retMap
    foldl
      (\acc idx -> do
        d0 <- acc
        arg <- Array.index args idx
        d1 <- evalExpr arg
        pure (Set.union d0 d1))
      (Just Set.empty)
      (Set.toUnfoldable reqParams :: Array Int)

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

-- ============================================================================
-- Byte [0, 255] Poke Range Analysis & []byte Hoisted Slice Rewriting
-- ============================================================================

type ByteDeps =
  { scalars :: Set String
  , slices :: Set String
  }

emptyByteDeps :: ByteDeps
emptyByteDeps = { scalars: Set.empty, slices: Set.empty }

unionByteDeps :: ByteDeps -> ByteDeps -> ByteDeps
unionByteDeps a b =
  { scalars: Set.union a.scalars b.scalars
  , slices: Set.union a.slices b.slices
  }

-- | Prove which local variables inside a hoisted loop body are guaranteed to
-- | hold byte values in [0, 255], returning pre-loop invariant scalar checks
-- | (`uint64(v) <= 255`) and invariant []int64 slice checks (`AllByte(sl)`).
analyzeFastBytePokes
  :: Map String String
  -> Set String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array GoExpr
  -> Map String ByteDeps
analyzeFastBytePokes nativeSlices byteHoistedVars info resolveRoot isInvariantRoot stmts =
  if Set.isEmpty byteHoistedVars then Map.empty
  else
    let
      headerInt64 = Map.fromFoldable (Array.mapMaybe parseInt64Header stmts)
      writes = collectFastInt32Writes byteHoistedVars stmts
      invSeed = foldl
        (\acc v ->
          let r = resolveRoot v
          in if isInvariantRoot r && not (Map.member r writes) then
               Map.insert r { scalars: Set.singleton r, slices: Set.empty } acc
             else acc)
        Map.empty
        (Array.fromFoldable (Set.union (Map.keys info.aliases) (collectReferencedVars stmts)))
      loopVarSet = Set.fromFoldable (Map.values headerInt64)
      preLoopMutated = Set.fromFoldable
        (Array.filter (\k -> not (Set.member k info.declared) && not (Set.member k loopVarSet) && not (Map.member k headerInt64))
          (Set.toUnfoldable (Map.keys writes) :: Array String))
      initLoopMap = foldl
        (\acc (Tuple iterV loopV) ->
          let d = { scalars: Set.singleton loopV, slices: Set.empty }
          in Map.insert iterV d (Map.insert loopV d acc))
        invSeed
        (Map.toUnfoldable headerInt64 :: Array (Tuple String String))
      initLocals = foldl
        (\acc k ->
          let d = if Set.member k preLoopMutated then { scalars: Set.singleton k, slices: Set.empty } else emptyByteDeps
          in Map.insert k d acc)
        initLoopMap
        (Array.filter (\k -> not (Set.member k loopVarSet) && not (Map.member k headerInt64))
          (Set.toUnfoldable (Map.keys writes) :: Array String))
      evalAll m ws =
        if Array.null ws then Nothing
        else foldl
          (\acc e -> do
            d0 <- acc
            d1 <- evalFastByteExpr nativeSlices byteHoistedVars resolveRoot isInvariantRoot m e
            pure (unionByteDeps d0 d1))
          (Just emptyByteDeps)
          ws
      fixStep m =
        let
          m1 = foldl
            (\acc (Tuple k ws) ->
              if Set.member k loopVarSet then acc
              else case evalAll acc ws of
                Just deps ->
                  let d' = if Set.member k preLoopMutated then deps { scalars = Set.insert k deps.scalars } else deps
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
                    let d' = deps { scalars = Set.insert loopV deps.scalars }
                    in Map.insert iterV d' (Map.insert loopV d' acc)
                  Nothing -> Map.delete iterV (Map.delete loopV acc))
            m1
            (Map.toUnfoldable headerInt64 :: Array (Tuple String String))
        in
          if m2 == m then m2 else fixStep m2
    in
      fixStep initLocals

evalFastByteExpr
  :: Map String String
  -> Set String
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String ByteDeps
  -> GoExpr
  -> Maybe ByteDeps
evalFastByteExpr nativeSlices byteHoistedVars resolveRoot isInvariantRoot m = evalExpr
  where
  isByteSliceVar sl =
    Set.member sl byteHoistedVars
      || Map.lookup (resolveRoot sl) nativeSlices == Just "gopurs_runtime.STArrayBytes"

  invInt64SliceOf sl =
    let r = resolveRoot sl
    in if isInvariantRoot r && Map.lookup r nativeSlices == Just "gopurs_runtime.STArrayInts" then Just r
       else Nothing

  isByteHoistedReadRaw t =
    case String.stripPrefix (Pattern "int64(") (String.trim t) >>= String.stripSuffix (Pattern ")") of
      Just inner -> case String.indexOf (Pattern "[") inner of
        Just idx -> isByteSliceVar (String.trim (String.take idx inner))
        Nothing -> false
      Nothing -> false

  isByteMaybeStructRaw t =
    case String.indexOf (Pattern "{int64(") t of
      Just idx ->
        let rest = String.drop (idx + 7) t
        in case String.indexOf (Pattern "[") rest of
          Just bIdx -> isByteSliceVar (String.trim (String.take bIdx rest))
          Nothing -> false
      Nothing -> false

  evalExpr = case _ of
    GoInt n | n >= 0 && n <= 255 -> Just emptyByteDeps
    GoCall (GoVar "int64") [ GoInt n ] | n >= 0 && n <= 255 -> Just emptyByteDeps
    GoCall (GoVar "int64") [ GoCall (GoVar "byte") [ _ ] ] -> Just emptyByteDeps
    GoCall (GoVar "int64") [ GoIndex (GoVar sl) _ ] | isByteSliceVar sl -> Just emptyByteDeps
    GoCall (GoVar "int64") [ GoBinOp ">>" (GoCall (GoVar "uint32") [ _ ]) sExpr ]
      | Just s <- intLitOf sExpr, s >= 24 && s <= 31 -> Just emptyByteDeps
    GoCall (GoVar "int64") [ GoVar v ] -> Map.lookup v m
    GoIndex (GoVar sl) _ ->
      if isByteSliceVar sl then Just emptyByteDeps
      else case invInt64SliceOf sl of
        Just r -> Just { scalars: Set.empty, slices: Set.singleton r }
        Nothing -> Nothing
    GoRaw { text }
      | isByteHoistedReadRaw text || isByteMaybeStructRaw text -> Just emptyByteDeps
      | otherwise -> case Int.fromString (String.trim text) of
          Just n | n >= 0 && n <= 255 -> Just emptyByteDeps
          _ -> Nothing
    GoVar v -> Map.lookup v m
    GoSelector (GoVar v) "V0" -> case Map.lookup v m of
      Just deps | Set.isEmpty deps.scalars && Set.isEmpty deps.slices -> Just emptyByteDeps
      _ -> Nothing
    GoStructAccess (GoVar v) "V0" -> case Map.lookup v m of
      Just deps | Set.isEmpty deps.scalars && Set.isEmpty deps.slices -> Just emptyByteDeps
      _ -> Nothing
    GoCall (GoVar fn) [ a, b ] | fn == "min" || fn == "max" -> do
      da <- evalExpr a
      db <- evalExpr b
      pure (unionByteDeps da db)
    GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Fail") _) _ ->
      Just emptyByteDeps
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
      | fn == "IntBitAnd" -> case args of
          [ a, b ] -> case intLitOf a, intLitOf b of
            Just n, _ | n >= 0 && n <= 255 -> Just emptyByteDeps
            _, Just n | n >= 0 && n <= 255 -> Just emptyByteDeps
            _, _ -> case evalExpr a of
              Just da -> Just da
              Nothing -> evalExpr b
          _ -> Nothing
      | fn == "IntBitOr" || fn == "IntBitXor" -> case args of
          [ a, b ] -> do
            da <- evalExpr a
            db <- evalExpr b
            pure (unionByteDeps da db)
          _ -> Nothing
      | fn == "IntZshr" -> case args of
          [ a, sExpr ] -> case intLitOf sExpr of
            Just s | s >= 24 && s <= 31 -> Just emptyByteDeps
            Just s | s >= 0 && s < 24 -> evalExpr a
            _ -> Nothing
          _ -> Nothing
      | fn == "IntModPos64" -> case args of
          [ _, d ] | Just n <- intLitOf d, n > 0 && n <= 256 -> Just emptyByteDeps
          _ -> Nothing
      | otherwise -> Nothing
    GoBinOp "&" a b -> case intLitOf a, intLitOf b of
      Just n, _ | n >= 0 && n <= 255 -> Just emptyByteDeps
      _, Just n | n >= 0 && n <= 255 -> Just emptyByteDeps
      _, _ -> case evalExpr a of
        Just da -> Just da
        Nothing -> evalExpr b
    GoBinOp "|" a b -> do
      da <- evalExpr a
      db <- evalExpr b
      pure (unionByteDeps da db)
    GoBinOp "^" a b -> do
      da <- evalExpr a
      db <- evalExpr b
      pure (unionByteDeps da db)
    GoBinOp ">>" a sExpr | Just s <- intLitOf sExpr, s >= 0 && s <= 31 ->
      evalExpr a
    _ -> Nothing

-- | Coinductively partition hoisted int32 slice vars into byte-eligible slices
-- | (every poke to the slice is proven in [0, 255], or the slice is read-only)
-- | and int32-only slices, returning the required pre-loop byte guards.
classifyByteHoistedSlices
  :: Map String String
  -> Set String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array GoExpr
  -> { byteSlices :: Set String, byteDeps :: ByteDeps }
classifyByteHoistedSlices nativeSlices int32HoistedVars info resolveRoot isInvariantRoot strippedStmts =
  if Set.isEmpty int32HoistedVars then
    { byteSlices: Set.empty, byteDeps: emptyByteDeps }
  else
    let
      pokesBySlice = collectHoistedPokes int32HoistedVars strippedStmts
      fix cur =
        if Set.isEmpty cur then { byteSlices: Set.empty, byteDeps: emptyByteDeps }
        else
          let
            byteProven = analyzeFastBytePokes nativeSlices cur info resolveRoot isInvariantRoot strippedStmts
            evalSlice h =
              let pokes = fromMaybe [] (Map.lookup h pokesBySlice)
              in foldl
                (\acc e -> do
                  d0 <- acc
                  d1 <- evalFastByteExpr nativeSlices cur resolveRoot isInvariantRoot byteProven e
                  pure (unionByteDeps d0 d1))
                (Just emptyByteDeps)
                pokes
            evaluated = Array.mapMaybe
              (\h -> map (Tuple h) (evalSlice h))
              (Set.toUnfoldable cur :: Array String)
            next = Set.fromFoldable (map (\(Tuple h _) -> h) evaluated)
          in
            if Set.size next == Set.size cur then
              { byteSlices: next
              , byteDeps: foldl (\acc (Tuple _ d) -> unionByteDeps acc d) emptyByteDeps evaluated
              }
            else
              fix next
    in
      fix int32HoistedVars

collectHoistedPokes :: Set String -> Array GoExpr -> Map String (Array GoExpr)
collectHoistedPokes targetSlices = foldl go Map.empty
  where
  addP h e acc = Map.alter (\cur -> Just (Array.snoc (fromMaybe [] cur) e)) h acc

  sliceTargetOf lhs = case String.indexOf (Pattern "[") lhs of
    Just idx ->
      let base = String.trim (String.take idx lhs)
      in if Set.member base targetSlices then Just base else Nothing
    Nothing -> Nothing

  go acc = case _ of
    GoMutate lhs rhs -> case sliceTargetOf lhs of
      Just h ->
        let valExpr = case rhs of
              GoCall (GoVar "int32") [ inner ] -> inner
              other -> other
        in addP h valExpr acc
      Nothing -> acc
    GoBlock ss -> foldl go acc ss
    GoIfElse _ y n -> foldl go (foldl go acc y) n
    GoFor _ ss -> foldl go acc ss
    GoForRange _ ss -> foldl go acc ss
    _ -> acc

-- | Rewrite selected hoisted int32 slices to []byte slices inside a committed
-- | fast loop: `h[i] = int32(v)` -> `h_u8[i] = byte(v)`, preserving `int64(h_u8[i])` reads.
rewriteInt32ToByteSlice :: Map String String -> GoExpr -> GoExpr
rewriteInt32ToByteSlice renameMap = rw
  where
  entries :: Array (Tuple String String)
  entries = Map.toUnfoldable renameMap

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

  rewriteRaw text =
    foldl
      (\acc (Tuple h h8) ->
        let replaced = replaceWord h h8 acc
        in case String.stripPrefix (Pattern (h8 <> " = gopurs_runtime.STArrayInt32s(")) (String.trim replaced) of
          Just rest -> h8 <> " = gopurs_runtime.STArrayBytes(" <> rest
          Nothing -> replaced)
      text
      entries

  rewriteLhs lhs =
    foldl (\acc (Tuple h h8) -> replaceWord h h8 acc) lhs entries

  lhsTargetsByte lhs =
    Array.any (\(Tuple h _) -> String.stripPrefix (Pattern (h <> "[")) lhs /= Nothing) entries

  rw = case _ of
    GoMutate lhs (GoCall (GoVar "int32") [ val ]) | lhsTargetsByte lhs ->
      GoMutate (rewriteLhs lhs) (GoCall (GoVar "byte") [ rw val ])
    GoMutate lhs rhs -> GoMutate (rewriteLhs lhs) (rw rhs)
    GoVar h | Just h8 <- Map.lookup h renameMap -> GoVar h8
    GoRaw r -> GoRaw (r { text = rewriteRaw r.text })
    GoForRange hdr ss -> GoForRange (rewriteRaw hdr) (map rw ss)
    other -> mapGoExprChildren rw other
