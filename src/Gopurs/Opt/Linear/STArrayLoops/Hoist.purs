module Gopurs.Opt.Linear.STArrayLoops.Hoist
  ( bodyIsKindStable
  , rewriteExpr
  , module FastBodyExport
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
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoExpr(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (allGoExprChildren, isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Linear.STArrayLoops.Common (LoopInfo, collectLoopInfo, collectSliceSites, loopIsResizeFree, matchSliceCond, rawHasRiskyCall, resizeFreeBuiltins, resizeFreeRuntimeMethods)
import Gopurs.Opt.Linear.STArrayLoops.CountedOpt (collectDefinedLabels, optimizeCountedFastLoop, pruneUnusedLabels, rawMentionsWord)
import Gopurs.Opt.Linear.STArrayLoops.Hoist.FastBody (eliminateMaskedBounds, stripSlowFallbacks)
import Gopurs.Opt.Linear.STArrayLoops.Hoist.FastBody (unboxDeadLocalMaybe) as FastBodyExport
import Gopurs.Opt.Linear.STArrayLoops.Hoist.RecordAccum (optimizeInPlaceRecordSTArray, optimizeLoopRecordUpdates)
import Gopurs.Opt.Linear.STArrayLoops.Int32Range (ForRangeBounds, Int32ReturnMap, analyzeFastInt32Pokes, classifyByteHoistedSlices, int32ArraysPassedToCalls, rewriteInt32ToByteSlice, rewriteInt32ToInt64Slice)
import Gopurs.Opt.Linear.SlabLoops as SlabLoops

rewriteExpr :: Int32ReturnMap -> Set String -> Set String -> Set String -> Map String String -> GoExpr -> GoExpr
rewriteExpr int32RetFns rfFns ksFns ks64Fns nativeSlices = go
  where
  goStmts = Array.concatMap (rewriteStmtInBlock int32RetFns rfFns ksFns ks64Fns nativeSlices)

  go = case _ of
    GoBlock stmts -> GoBlock (goStmts stmts)
    GoFor label stmts ->
      let stmts0 = optimizeLoopRecordUpdates label stmts
      in case tryHoistFor int32RetFns rfFns ksFns ks64Fns nativeSlices label stmts0 of
        Just hoisted -> GoBlock hoisted
        Nothing -> GoFor label (goStmts stmts0)
    GoForRange hdr stmts ->
      case tryHoistForRange int32RetFns rfFns ksFns ks64Fns nativeSlices hdr stmts of
        Just hoisted -> GoBlock hoisted
        Nothing -> GoForRange hdr (goStmts stmts)
    GoIfElse c y n -> GoIfElse (go c) (goStmts y) (goStmts n)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (goStmts ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (goStmts ss) (go ret) rt
    other -> mapGoExprChildren go other

rewriteStmtInBlock :: Int32ReturnMap -> Set String -> Set String -> Set String -> Map String String -> GoExpr -> Array GoExpr
rewriteStmtInBlock int32RetFns rfFns ksFns ks64Fns nativeSlices = case _ of
  GoFor label stmts ->
    let stmts0 = optimizeLoopRecordUpdates label stmts
    in case tryHoistFor int32RetFns rfFns ksFns ks64Fns nativeSlices label stmts0 of
      Just hoisted -> hoisted
      Nothing -> [ GoFor label (Array.concatMap (rewriteStmtInBlock int32RetFns rfFns ksFns ks64Fns nativeSlices) stmts0) ]
  GoForRange hdr stmts ->
    case tryHoistForRange int32RetFns rfFns ksFns ks64Fns nativeSlices hdr stmts of
      Just hoisted -> hoisted
      Nothing -> [ GoForRange hdr (Array.concatMap (rewriteStmtInBlock int32RetFns rfFns ksFns ks64Fns nativeSlices) stmts) ]
  other -> [ rewriteExpr int32RetFns rfFns ksFns ks64Fns nativeSlices other ]

tryHoistFor :: Int32ReturnMap -> Set String -> Set String -> Set String -> Map String String -> String -> Array GoExpr -> Maybe (Array GoExpr)
tryHoistFor int32RetFns rfFns ksFns ks64Fns nativeSlices "" bodyStmts =
  tryHoistLoopWith int32RetFns rfFns ksFns ks64Fns nativeSlices Nothing Set.empty (GoFor "") bodyStmts
tryHoistFor int32RetFns rfFns ksFns ks64Fns nativeSlices label bodyStmts
  | not (SlabLoops.hasContinue label bodyStmts) = Nothing
  | not (loopIsResizeFree rfFns bodyStmts) = Nothing
  | otherwise =
      let
        info = collectLoopInfo bodyStmts
        resolveRoot v = goResolve 0 v
          where
          goResolve depth cur
            | depth > 8 || Map.member cur info.mutates = cur
            | otherwise = case Map.lookup cur info.aliases of
                Just (Just parent) | parent /= cur -> goResolve (depth + 1) parent
                _ -> cur

        isInvariantRoot r =
          not (Set.member r info.declared)
            && Array.all (\rhs -> case rhs of
                GoVar x -> resolveRoot x == r
                _ -> false) (fromMaybe [] (Map.lookup r info.mutates))

        sites = collectSliceSites bodyStmts
        -- Collect unique (root, sliceFn) pairs in encounter order
        pairs = foldl
          (\acc site ->
            let root = resolveRoot site.arrVar
                key = Tuple root site.sliceFn
            in if isInvariantRoot root && not (Array.elem key acc) then
                 Array.snoc acc key
               else acc)
          []
          sites
      in
        if Array.null pairs then
          trySpecializeNativeCountedFor int32RetFns rfFns ksFns ks64Fns nativeSlices label info resolveRoot isInvariantRoot bodyStmts
        else
          let
            hoistMap :: Map (Tuple String String) String
            hoistMap = Map.fromFoldable $ Array.mapWithIndex
              (\i pair -> Tuple pair ("__st_sl_" <> label <> "_" <> show i))
              pairs
            decls = Array.mapWithIndex
              (\i (Tuple root sliceFn) ->
                let v = "__st_sl_" <> label <> "_" <> show i
                in [ rawGo (v <> " := " <> sliceFn <> "(" <> root <> ")")
                   , rawGo ("_ = " <> v)
                   ])
              pairs
            rewrittenBody = map (rewriteSliceChecks resolveRoot hoistMap) bodyStmts
            hoistedVars = Set.fromFoldable (Map.values hoistMap)
            inPlaceBody = optimizeInPlaceRecordSTArray resolveRoot hoistedVars rewrittenBody
            -- Also recurse into any inner loops inside the rewritten body
            finalBody = Array.concatMap (rewriteStmtInBlock int32RetFns rfFns ksFns ks64Fns nativeSlices) inPlaceBody
            slowLoop = GoFor label finalBody
            loopStmts = specializeNonEmptyFastLoop int32RetFns rfFns ksFns ks64Fns nativeSlices (Just label) Nothing info resolveRoot isInvariantRoot pairs hoistMap (GoFor label) rewrittenBody slowLoop
          in
            Just (Array.concat decls <> loopStmts)

trySpecializeNativeCountedFor
  :: Int32ReturnMap
  -> Set String
  -> Set String
  -> Set String
  -> Map String String
  -> String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array GoExpr
  -> Maybe (Array GoExpr)
trySpecializeNativeCountedFor int32RetFns rfFns ksFns ks64Fns nativeSlices label info resolveRoot isInvariantRoot bodyStmts =
  let
    finalBody = Array.concatMap (rewriteStmtInBlock int32RetFns rfFns ksFns ks64Fns nativeSlices) bodyStmts
    invNativeKinds = Map.filterKeys isInvariantRoot nativeSlices
    invNativeVars = Map.keys invNativeKinds
    counted = optimizeCountedFastLoop label info resolveRoot isInvariantRoot invNativeKinds invNativeVars finalBody
    slowLoop = GoFor label finalBody
    wrapFast beforeStmts guards preStmts optStmts =
      let
        fastLoop0 = GoFor label (pruneUnusedLabels optStmts)
        definedLabels = collectDefinedLabels fastLoop0
        suffix = pickFreshLabelSuffix definedLabels 0
      in case renameDefinedLabels definedLabels suffix fastLoop0 of
        Nothing -> Nothing
        Just fastLoop -> Just (beforeStmts <> [ GoIfElse (rawGo (String.joinWith " && " guards)) (preStmts <> [ fastLoop ]) [ slowLoop ] ])
  in
    if not (Array.null counted.preLoopStmts) && not (Array.null counted.extraGuards) then
      wrapFast counted.beforeGuard counted.extraGuards counted.preLoopStmts counted.optBody
    else if not (Set.isEmpty invNativeVars) then
      let masked = eliminateMaskedBounds invNativeVars info finalBody
      in if Array.null masked.guards then Nothing
         else wrapFast [] masked.guards [] masked.stmts
    else Nothing

extractForRangeHeaderVars :: String -> Maybe (Set String)
extractForRangeHeaderVars hdr =
  let
    trimmed = String.trim hdr
    clauses = map String.trim (String.split (Pattern ";") trimmed)
    parseDeclLhs clause = case String.split (Pattern ":=") clause of
      [ lhs, _ ] ->
        let vars = Array.filter (\v -> v /= "_" && isSimpleIdent v) (map String.trim (String.split (Pattern ",") lhs))
        in Just (Set.fromFoldable vars)
      _ -> Nothing
  in
    if trimmed == "" then
      Just Set.empty
    else case clauses of
      [ rangeClause ] | String.contains (Pattern " range ") rangeClause -> parseDeclLhs rangeClause
      [ initClause, _, postClause ] -> do
        declVars <- parseDeclLhs initClause
        -- Only allow simple post-clause mutation of the declared loop index (e.g. `i++` or `i--`).
        let postTarget =
              case String.stripSuffix (Pattern "++") postClause of
                Just v -> Just (String.trim v)
                Nothing -> map String.trim (String.stripSuffix (Pattern "--") postClause)
        case postTarget of
          Just v | Set.member v declVars -> Just declVars
          _ -> Nothing
      _ -> Nothing

parseForRangeBounds :: String -> Maybe ForRangeBounds
parseForRangeBounds hdr =
  let
    clauses = map String.trim (String.split (Pattern ";") (String.trim hdr))
    parseBound s =
      let t = String.trim s
      in if isSimpleIdent t then Just (Just t)
         else case Int.fromString t of
           Just n | n >= bottom && n <= top -> Just Nothing
           _ -> case String.stripPrefix (Pattern "int64(") t >>= String.stripSuffix (Pattern ")") of
             Just inner -> case Int.fromString (String.trim inner) of
               Just n | n >= bottom && n <= top -> Just Nothing
               _ -> Nothing
             Nothing -> Nothing
  in case clauses of
    [ initClause, condClause, postClause ] -> do
      Tuple iv loStr <- case String.split (Pattern ":=") initClause of
        [ l, r ] | isSimpleIdent (String.trim l) -> Just (Tuple (String.trim l) (String.trim r))
        _ -> Nothing
      hiStr <- case String.split (Pattern " < ") condClause of
        [ l, r ] | String.trim l == iv -> Just (String.trim r)
        _ -> Nothing
      postIv <- map String.trim (String.stripSuffix (Pattern "++") postClause)
      if postIv /= iv then Nothing else pure unit
      loVar <- parseBound loStr
      hiVar <- parseBound hiStr
      Just { iv, loVar, hiVar }
    _ -> Nothing

tryHoistForRange :: Int32ReturnMap -> Set String -> Set String -> Set String -> Map String String -> String -> Array GoExpr -> Maybe (Array GoExpr)
tryHoistForRange int32RetFns rfFns ksFns ks64Fns nativeSlices hdr bodyStmts
  | rawHasRiskyCall hdr = Nothing
  | otherwise = do
      hdrVars <- extractForRangeHeaderVars hdr
      let mbBounds = parseForRangeBounds hdr
      tryHoistLoopWith int32RetFns rfFns ksFns ks64Fns nativeSlices mbBounds hdrVars (GoForRange hdr) bodyStmts

tryHoistLoopWith
  :: Int32ReturnMap
  -> Set String
  -> Set String
  -> Set String
  -> Map String String
  -> Maybe ForRangeBounds
  -> Set String
  -> (Array GoExpr -> GoExpr)
  -> Array GoExpr
  -> Maybe (Array GoExpr)
tryHoistLoopWith int32RetFns rfFns ksFns ks64Fns nativeSlices mbRangeBounds hdrVars wrapLoop bodyStmts
  | not (loopIsResizeFree rfFns bodyStmts) = Nothing
  | otherwise =
      let
        info0 = collectLoopInfo bodyStmts
        info = info0 { declared = Set.union hdrVars info0.declared }
        resolveRoot v = goResolve 0 v
          where
          goResolve depth cur
            | depth > 8 || Map.member cur info.mutates = cur
            | otherwise = case Map.lookup cur info.aliases of
                Just (Just parent) | parent /= cur -> goResolve (depth + 1) parent
                _ -> cur

        isInvariantRoot r =
          not (Set.member r info.declared)
            && Array.all (\rhs -> case rhs of
                GoVar x -> resolveRoot x == r
                _ -> false) (fromMaybe [] (Map.lookup r info.mutates))

        sites = collectSliceSites bodyStmts
        entries = foldl
          (\acc site ->
            let root = resolveRoot site.arrVar
                key = Tuple root site.sliceFn
            in if isInvariantRoot root && not (Array.any (\e -> e.key == key) acc) then
                 Array.snoc acc { key, varName: "__st_h_" <> site.slVar }
               else acc)
          []
          sites
      in
      if Array.null entries then
        let
          invNativeVars = Set.filter isInvariantRoot (Map.keys nativeSlices)
          finalBody = Array.concatMap (rewriteStmtInBlock int32RetFns rfFns ksFns ks64Fns nativeSlices) bodyStmts
          masked = eliminateMaskedBounds invNativeVars info finalBody
        in if Array.null masked.guards then Nothing
           else
             let
               fastLoop0 = wrapLoop (pruneUnusedLabels masked.stmts)
               definedLabels = collectDefinedLabels fastLoop0
               suffix = pickFreshLabelSuffix definedLabels 0
             in case renameDefinedLabels definedLabels suffix fastLoop0 of
               Nothing -> Nothing
               Just fastLoop -> Just [ GoIfElse (rawGo (String.joinWith " && " masked.guards)) [ fastLoop ] [ wrapLoop finalBody ] ]
      else
        let
          hoistMap :: Map (Tuple String String) String
          hoistMap = Map.fromFoldable (map (\e -> Tuple e.key e.varName) entries)
          decls = map
            (\e ->
              let Tuple root sliceFn = e.key
              in [ rawGo (e.varName <> " := " <> sliceFn <> "(" <> root <> ")")
                 , rawGo ("_ = " <> e.varName)
                 ])
            entries
          rewrittenBody = map (rewriteSliceChecks resolveRoot hoistMap) bodyStmts
          hoistedVars = Set.fromFoldable (Map.values hoistMap)
          inPlaceBody = optimizeInPlaceRecordSTArray resolveRoot hoistedVars rewrittenBody
          finalBody = Array.concatMap (rewriteStmtInBlock int32RetFns rfFns ksFns ks64Fns nativeSlices) inPlaceBody
          slowLoop = wrapLoop finalBody
          pairs = map _.key entries
          loopStmts = specializeNonEmptyFastLoop int32RetFns rfFns ksFns ks64Fns nativeSlices Nothing mbRangeBounds info resolveRoot isInvariantRoot pairs hoistMap wrapLoop rewrittenBody slowLoop
        in
          Just (Array.concat decls <> loopStmts)

rewriteSliceChecks :: (String -> String) -> Map (Tuple String String) String -> GoExpr -> GoExpr
rewriteSliceChecks resolveRoot hoistMap = go
  where
  refreshInt32Stmts = Array.mapMaybe
    (\(Tuple (Tuple root sliceFn) hVar) ->
      if sliceFn == "gopurs_runtime.STArrayInt32s" || sliceFn == "gopurs_runtime.STArrayBytes" then
        Just (rawGo (hVar <> " = " <> sliceFn <> "(" <> root <> ")"))
      else Nothing)
    (Map.toUnfoldable hoistMap :: Array (Tuple (Tuple String String) String))

  go = case _ of
    GoIfElse cond@(GoRaw { text }) yes no ->
      case matchSliceCond text of
        Just site ->
          let root = resolveRoot site.arrVar
              key = Tuple root site.sliceFn
          in case Map.lookup key hoistMap of
            Just hVar ->
              let
                newCond = case site.int32ValVar of
                  Nothing -> rawGo ("uint64(" <> site.idxVar <> ") < uint64(len(" <> hVar <> "))")
                  Just valV ->
                    if site.sliceFn == "gopurs_runtime.STArrayBytes" then
                      rawGo ("uint64(" <> site.idxVar <> ") < uint64(len(" <> hVar <> ")) && uint64(" <> valV <> ") <= 255")
                    else
                      rawGo ("uint64(" <> site.idxVar <> ") < uint64(len(" <> hVar <> ")) && int64(int32(" <> valV <> ")) == " <> valV)
                yes' = map (replaceSliceVar site.slVar hVar <<< go) yes
                no' = case site.int32ValVar of
                  Nothing -> map go no
                  Just _ -> map go no <> refreshInt32Stmts
              in GoIfElse newCond yes' no'
            Nothing -> GoIfElse cond (map go yes) (map go no)
        Nothing -> GoIfElse cond (map go yes) (map go no)
    GoIfElse c y n -> GoIfElse c (map go y) (map go n)
    GoBlock ss -> GoBlock (map go ss)
    GoFor lbl ss -> GoFor lbl (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (map go ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (map go ss) ret rt
    other -> other

  replaceSliceVar oldVar newVar = rep
    where
    pat = Pattern oldVar
    repl = Replacement newVar
    rep = case _ of
      GoVar v | v == oldVar -> GoVar newVar
      GoRaw r -> GoRaw (r { text = String.replaceAll pat repl r.text })
      GoMutate lhs rhs -> GoMutate (String.replaceAll pat repl lhs) (rep rhs)
      GoAssign lhs rhs -> GoAssign lhs (rep rhs)
      GoIndex e i -> GoIndex (rep e) (rep i)
      GoCall fn args -> GoCall (rep fn) (map rep args)
      GoBlock ss -> GoBlock (map rep ss)
      GoIfElse c y n -> GoIfElse (rep c) (map rep y) (map rep n)
      GoReturn e -> GoReturn (rep e)
      other -> other

specializeNonEmptyFastLoop
  :: Int32ReturnMap
  -> Set String
  -> Set String
  -> Set String
  -> Map String String
  -> Maybe String
  -> Maybe ForRangeBounds
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array (Tuple String String)
  -> Map (Tuple String String) String
  -> (Array GoExpr -> GoExpr)
  -> Array GoExpr
  -> GoExpr
  -> Array GoExpr
specializeNonEmptyFastLoop int32RetFns rfFns ksFns ks64Fns nativeSlices mbForLabel mbRangeBounds info resolveRoot isInvariantRoot pairs hoistMap wrapLoop rewrittenBody slowLoop =
  let
    uniqueRoots = Set.size (Set.fromFoldable (map fst pairs)) == Array.length pairs
    hoistedVarList = Array.mapMaybe (\pair -> Map.lookup pair hoistMap) pairs
    hoistedVars = Set.fromFoldable hoistedVarList
    hoistedKinds = Map.fromFoldable
      (Array.mapMaybe (\pair@(Tuple _ sliceFn) -> map (\hVar -> Tuple hVar sliceFn) (Map.lookup pair hoistMap)) pairs)
    int32HoistedVars = Set.fromFoldable
      (Array.mapMaybe (\(Tuple h k) -> if k == "gopurs_runtime.STArrayInt32s" then Just h else Nothing)
        (Map.toUnfoldable hoistedKinds :: Array (Tuple String String)))
    rootToVar = Map.fromFoldable
      (Array.mapMaybe (\pair@(Tuple root _) -> map (Tuple root) (Map.lookup pair hoistMap)) pairs)
  in
    if not uniqueRoots || Array.null hoistedVarList then [ slowLoop ]
    else
      let
        int32Proven = analyzeFastInt32Pokes int32RetFns mbRangeBounds int32HoistedVars info resolveRoot isInvariantRoot rewrittenBody
        stripped = stripSlowFallbacks resolveRoot rootToVar hoistedVars int32Proven false rewrittenBody
        int32Pairs = Array.filter (\(Tuple _ fn) -> fn == "gopurs_runtime.STArrayInt32s") pairs
        allPairsInt32 = Array.length int32Pairs == Array.length pairs
        buildFastBranch suffixStart varList kindsToUse varsToUse strippedStmts pokeCheckVars extraGuardsIn extraPreLoop fallbackStmts =
          let
            inPlaceFast = optimizeInPlaceRecordSTArray resolveRoot varsToUse strippedStmts
            fastFinalBody0 = Array.concatMap (rewriteStmtInBlock int32RetFns rfFns ksFns ks64Fns nativeSlices) inPlaceFast
            counted = case mbForLabel of
              Just lbl -> optimizeCountedFastLoop lbl info resolveRoot isInvariantRoot kindsToUse varsToUse fastFinalBody0
              Nothing -> { beforeGuard: [], extraGuards: [], preLoopStmts: [], optBody: fastFinalBody0 }
            masked = eliminateMaskedBounds varsToUse info counted.optBody
            fastLoop0 = wrapLoop (pruneUnusedLabels masked.stmts)
            definedLabels = collectDefinedLabels fastLoop0
            suffix = pickFreshLabelSuffix definedLabels suffixStart
          in
            case renameDefinedLabels definedLabels suffix fastLoop0 of
              Nothing -> fallbackStmts
              Just fastLoop ->
                let
                  baseGuards = map (\h -> "len(" <> h <> ") > 0") varList
                  pokeGuards = map (\v -> "int64(int32(" <> v <> ")) == " <> v)
                    (Set.toUnfoldable pokeCheckVars :: Array String)
                  guardCond = rawGo (String.joinWith " && " (baseGuards <> pokeGuards <> extraGuardsIn <> counted.extraGuards <> masked.guards))
                in
                  counted.beforeGuard <> [ GoIfElse guardCond (extraPreLoop <> counted.preLoopStmts <> [ fastLoop ]) fallbackStmts ]
        tryReadOnlyInt64Branch suffixStart fallback =
          if Set.isEmpty int32HoistedVars then Nothing
          else
            let
              stripped64 = stripSlowFallbacks resolveRoot rootToVar hoistedVars Map.empty true rewrittenBody
              stable64 = bodyIsKindStable false ksFns stripped64.stmts
                || (allPairsInt32 && bodyIsKindStable true ks64Fns stripped64.stmts)
            in
              if stripped64.count == 0 || not stable64 then Nothing
              else
                let
                  renameMap = Map.fromFoldable $ Array.mapMaybe
                    (\pair -> map (\h -> Tuple h (h <> "_i64")) (Map.lookup pair hoistMap))
                    int32Pairs
                  roDecls64 = Array.concatMap
                    (\pair@(Tuple root _) -> case Map.lookup pair hoistMap of
                      Just h ->
                        let h64 = h <> "_i64"
                        in [ rawGo (h64 <> " := gopurs_runtime.STArrayInts(" <> root <> ")"), rawGo ("_ = " <> h64) ]
                      Nothing -> [])
                    int32Pairs
                  varList64 = map (\h -> fromMaybe h (Map.lookup h renameMap)) hoistedVarList
                  kinds64 = Map.fromFoldable
                    (Array.mapMaybe
                      (\pair@(Tuple _ sliceFn) ->
                        map (\h ->
                          if sliceFn == "gopurs_runtime.STArrayInt32s" then Tuple (h <> "_i64") "gopurs_runtime.STArrayInts"
                          else Tuple h sliceFn)
                          (Map.lookup pair hoistMap))
                      pairs)
                  vars64 = Set.fromFoldable varList64
                  stmts64 = map (rewriteInt32ToInt64Slice renameMap) stripped64.stmts
                in
                  Just (roDecls64 <> buildFastBranch suffixStart varList64 kinds64 vars64 stmts64 Set.empty [] [] fallback)
      in
        if stripped.count > 0 && bodyIsKindStable false ksFns stripped.stmts then
          let
            byteClass = classifyByteHoistedSlices nativeSlices int32HoistedVars info resolveRoot isInvariantRoot stripped.stmts
            hasByteTier = not (Set.isEmpty byteClass.byteSlices)
            int32OnlyPairs = Array.filter
              (\pair -> case Map.lookup pair hoistMap of
                Just h -> not (Set.member h byteClass.byteSlices)
                Nothing -> false)
              int32Pairs
            int32Roots = Set.fromFoldable (map fst int32Pairs)
            canEnsureInt32 =
              not (Array.null int32OnlyPairs)
                && not (int32ArraysPassedToCalls resolveRoot int32Roots stripped.stmts)
            ensureInt32Stmts =
              if canEnsureInt32 then
                Array.mapMaybe
                  (\pair@(Tuple root _) -> map (\h ->
                    GoIfElse
                      (rawGo ("len(" <> h <> ") == 0 && len(gopurs_runtime.STArrayBytes(" <> root <> ")) > 0"))
                      [ rawGo (h <> " = gopurs_runtime.STArrayEnsureInt32s(" <> root <> ")") ]
                      []) (Map.lookup pair hoistMap))
                  int32OnlyPairs
              else []
            int32SuffixStart = if hasByteTier then 1 else 0
            ro64SuffixStart = if hasByteTier then 2 else 1
            fallbackStmts = fromMaybe [ slowLoop ] (tryReadOnlyInt64Branch ro64SuffixStart [ slowLoop ])
            int32Branch =
              buildFastBranch int32SuffixStart hoistedVarList hoistedKinds hoistedVars stripped.stmts stripped.int32Checks [] [] fallbackStmts
          in
            if not hasByteTier then
              ensureInt32Stmts <> int32Branch
            else
              let
                bytePairs = Array.filter
                  (\pair -> case Map.lookup pair hoistMap of
                    Just h -> Set.member h byteClass.byteSlices
                    Nothing -> false)
                  int32Pairs
                byteRenameMap = Map.fromFoldable $ Array.mapMaybe
                  (\pair -> map (\h -> Tuple h (h <> "_u8")) (Map.lookup pair hoistMap))
                  bytePairs
                byteDecls = Array.concatMap
                  (\pair@(Tuple root _) -> case Map.lookup pair hoistMap of
                    Just h ->
                      let h8 = h <> "_u8"
                      in [ rawGo (h8 <> " := gopurs_runtime.STArrayBytes(" <> root <> ")"), rawGo ("_ = " <> h8) ]
                    Nothing -> [])
                  bytePairs
                varListByte = map (\h -> fromMaybe h (Map.lookup h byteRenameMap)) hoistedVarList
                kindsByte = Map.fromFoldable
                  (Array.mapMaybe
                    (\pair@(Tuple _ sliceFn) ->
                      map (\h -> case Map.lookup h byteRenameMap of
                        Just h8 -> Tuple h8 "gopurs_runtime.STArrayBytes"
                        Nothing -> Tuple h sliceFn)
                        (Map.lookup pair hoistMap))
                    pairs)
                varsByte = Set.fromFoldable varListByte
                stmtsByte = map (rewriteInt32ToByteSlice byteRenameMap) stripped.stmts
                byteScalarGuards = map (\v -> "uint64(" <> v <> ") <= 255")
                  (Set.toUnfoldable byteClass.byteDeps.scalars :: Array String)
                byteSliceGuards = map (\sl -> "gopurs_runtime.AllByte(" <> sl <> ")")
                  (Set.toUnfoldable byteClass.byteDeps.slices :: Array String)
                remInt32Checks = Set.difference stripped.int32Checks byteClass.byteDeps.scalars
                canPromoteByteForTier2 =
                  not (int32ArraysPassedToCalls resolveRoot int32Roots stripped.stmts)
                tier2PromoteStmts =
                  if not canPromoteByteForTier2 then []
                  else
                    let
                      allEligible = String.joinWith " && " $ Array.mapMaybe
                        (\pair -> map (\h ->
                          case Map.lookup h byteRenameMap of
                            Just h8 -> "(len(" <> h <> ") > 0 || len(" <> h8 <> ") > 0)"
                            Nothing -> "len(" <> h <> ") > 0") (Map.lookup pair hoistMap))
                        int32Pairs
                      anyNeedsPromo = String.joinWith " || " $ Array.mapMaybe
                        (\pair -> map (\h -> "len(" <> h <> ") == 0") (Map.lookup pair hoistMap))
                        bytePairs
                      promoEach = Array.mapMaybe
                        (\pair@(Tuple root _) -> map (\h ->
                          GoIfElse
                            (rawGo ("len(" <> h <> ") == 0"))
                            [ rawGo (h <> " = gopurs_runtime.STArrayEnsureInt32s(" <> root <> ")") ]
                            []) (Map.lookup pair hoistMap))
                        bytePairs
                    in
                      if allEligible == "" || anyNeedsPromo == "" then []
                      else [ GoIfElse (rawGo ("(" <> anyNeedsPromo <> ") && " <> allEligible)) promoEach [] ]
              in
                ensureInt32Stmts <> byteDecls <> buildFastBranch 0 varListByte kindsByte varsByte stmtsByte remInt32Checks (byteScalarGuards <> byteSliceGuards) [] (tier2PromoteStmts <> int32Branch)
        else if not (Set.isEmpty int32HoistedVars) then
          case tryPromoteInt32FastLoop int32RetFns rfFns ksFns ks64Fns nativeSlices info resolveRoot rootToVar hoistedVars hoistedVarList pairs int32Pairs hoistMap wrapLoop rewrittenBody slowLoop of
            Just promoted -> promoted
            Nothing -> fromMaybe [ slowLoop ] (tryReadOnlyInt64Branch 0 [ slowLoop ])
        else [ slowLoop ]

tryPromoteInt32FastLoop
  :: Int32ReturnMap
  -> Set String
  -> Set String
  -> Set String
  -> Map String String
  -> LoopInfo
  -> (String -> String)
  -> Map String String
  -> Set String
  -> Array String
  -> Array (Tuple String String)
  -> Array (Tuple String String)
  -> Map (Tuple String String) String
  -> (Array GoExpr -> GoExpr)
  -> Array GoExpr
  -> GoExpr
  -> Maybe (Array GoExpr)
tryPromoteInt32FastLoop int32RetFns rfFns ksFns ks64Fns nativeSlices info resolveRoot rootToVar hoistedVars hoistedVarList pairs int32Pairs hoistMap wrapLoop rewrittenBody slowLoop =
  let
    int32Roots = Set.fromFoldable (map fst int32Pairs)
    stripped64 = stripSlowFallbacks resolveRoot rootToVar hoistedVars Map.empty true rewrittenBody
    canPromote = stripped64.count > 0
      && bodyIsKindStable false ksFns stripped64.stmts
      && not (int32ArraysPassedToCalls resolveRoot int32Roots stripped64.stmts)
  in
    if not canPromote then Nothing
    else
      let
        renameMap = Map.fromFoldable $ Array.mapMaybe
          (\pair -> map (\h -> Tuple h (h <> "_i64")) (Map.lookup pair hoistMap))
          int32Pairs
        promoteDecls = Array.concatMap
          (\pair@(Tuple root _) -> case Map.lookup pair hoistMap of
            Just h ->
              let h64 = h <> "_i64"
              in [ rawGo (h64 <> " := gopurs_runtime.STArrayEnsureInt64s(" <> root <> ")"), rawGo ("_ = " <> h64) ]
            Nothing -> [])
          int32Pairs
        promotedStmts = map (rewriteInt32ToInt64Slice renameMap) stripped64.stmts
        promotedVars = Set.fromFoldable (map (\h -> fromMaybe h (Map.lookup h renameMap)) hoistedVarList)
        inPlaceFast = optimizeInPlaceRecordSTArray resolveRoot promotedVars promotedStmts
        fastFinalBody0 = Array.concatMap (rewriteStmtInBlock int32RetFns rfFns ksFns ks64Fns nativeSlices) inPlaceFast
        masked = eliminateMaskedBounds promotedVars info fastFinalBody0
        fastLoop0 = wrapLoop (pruneUnusedLabels masked.stmts)
        definedLabels = collectDefinedLabels fastLoop0
        suffix = pickFreshLabelSuffix definedLabels 0
        h64ToRoot = Array.mapMaybe
          (\pair@(Tuple root _) -> map (\h -> Tuple (h <> "_i64") root) (Map.lookup pair hoistMap))
          int32Pairs
        rewriteGuardToPre g =
          foldl
            (\acc (Tuple h64 root) ->
              String.replaceAll (Pattern ("len(" <> h64 <> ")"))
                (Replacement ("gopurs_runtime.STArrayIntLen(" <> root <> ")"))
                acc)
            g
            h64ToRoot
      in
        case renameDefinedLabels definedLabels suffix fastLoop0 of
          Nothing -> Just [ slowLoop ]
          Just fastLoop ->
            let
              baseGuards = Array.mapMaybe
                (\pair@(Tuple root fn) -> map (\h ->
                  if fn == "gopurs_runtime.STArrayInt32s" then
                    "gopurs_runtime.STArrayIntLen(" <> root <> ") > 0"
                  else
                    "len(" <> h <> ") > 0") (Map.lookup pair hoistMap))
                pairs
              maskedGuards = map rewriteGuardToPre masked.guards
              guardCond = rawGo (String.joinWith " && " (baseGuards <> maskedGuards))
            in
              Just [ GoIfElse guardCond (promoteDecls <> [ fastLoop ]) [ slowLoop ] ]

-- Ensure no remaining operation in the stripped body can call `promoteToVals`
-- or mutate/resize any STArray's backing representation.
bodyIsKindStable :: Boolean -> Set String -> Array GoExpr -> Boolean
bodyIsKindStable allowIntPoke ksFns = Array.all go
  where
  go = case _ of
    GoForRange h ss -> not (rawHasKindRisk h) && Array.all go ss
    GoCall (GoFuncBlock _ ss _) args -> Array.all go args && Array.all go ss
    GoCall (GoFuncLit _ ss ret _) args -> Array.all go args && Array.all go ss && go ret
    GoCall callee args -> isKindStableCallee callee && Array.all go args
    GoLetRec _ _ -> false
    GoRaw { text } -> not (rawHasKindRisk text)
    other -> allGoExprChildren go other

  rawHasKindRisk text =
    rawHasRiskyCall text
      || (String.contains (Pattern "STArrayPoke") text
            && not (allowIntPoke && isOnlyIntPokeSlowRaw text))

  isOnlyIntPokeSlowRaw text =
    String.contains (Pattern "STArrayPokeIntSlow") text
      && not (String.contains (Pattern "STArrayPokeFloat") text)
      && not (String.contains (Pattern "STArrayPokeBool") text)
      && not (String.contains (Pattern "STArrayPokeString") text)
      && not (String.contains (Pattern "STArrayPokeValue") text)
      && not (String.contains (Pattern "STArrayPokeTyped") text)
      && not (String.contains (Pattern "STArrayPoke(") text)

  isKindStableRuntime m =
    Set.member m resizeFreeRuntimeMethods
      && (not (String.contains (Pattern "STArrayPoke") m)
            || (allowIntPoke && m == "STArrayPokeIntSlow"))

  isKindStableCallee = case _ of
    GoVar v -> Set.member v resizeFreeBuiltins
    GoSelector (GoVar "gopurs_runtime") m -> isKindStableRuntime m
    GoSelector (GoVar "math") _ -> true
    GoTypeApply (GoSelector (GoVar "gopurs_runtime") m) _ -> isKindStableRuntime m
    GoRef (SymbolReference sym) ->
      Set.member sym.name ksFns
        || String.stripPrefix (Pattern "Get_") sym.name /= Nothing
        || String.stripPrefix (Pattern "UnboxRec_") sym.name /= Nothing
        || String.stripPrefix (Pattern "BoxRec_") sym.name /= Nothing
        || String.stripPrefix (Pattern "Call_Data_Ord_min") sym.name /= Nothing
        || String.stripPrefix (Pattern "Call_Data_Ord_max") sym.name /= Nothing
    _ -> false

pickFreshLabelSuffix :: Set String -> Int -> String
pickFreshLabelSuffix labels k =
  let suf = "_f" <> show k
      collision = Array.any (\l -> String.stripSuffix (Pattern suf) l /= Nothing) (Set.toUnfoldable labels)
  in if collision then pickFreshLabelSuffix labels (k + 1) else suf

renameDefinedLabels :: Set String -> String -> GoExpr -> Maybe GoExpr
renameDefinedLabels definedLabels suffix =
  if Set.isEmpty definedLabels then Just else go
  where
  labelList :: Array String
  labelList = Set.toUnfoldable definedLabels

  ren l = if l /= "" && Set.member l definedLabels then l <> suffix else l

  rewriteRawText text =
    let t = String.trim text
    in case String.stripSuffix (Pattern ": ;") t of
      Just lbl | Set.member lbl definedLabels -> Just (lbl <> suffix <> ": ;")
      _ -> case String.stripSuffix (Pattern ":") t of
        Just lbl | Set.member lbl definedLabels -> Just (lbl <> suffix <> ":")
        _ -> case String.stripPrefix (Pattern "goto ") t of
          Just lbl | Set.member lbl definedLabels -> Just ("goto " <> lbl <> suffix)
          _ -> case String.stripPrefix (Pattern "continue ") t of
            Just lbl | Set.member lbl definedLabels -> Just ("continue " <> lbl <> suffix)
            _ -> case String.stripPrefix (Pattern "break ") t of
              Just lbl | Set.member lbl definedLabels -> Just ("break " <> lbl <> suffix)
              _ ->
                if Array.any (\l -> rawMentionsWord l text) labelList then Nothing
                else Just text

  go = case _ of
    GoFor lbl ss -> map (GoFor (ren lbl)) (traverse go ss)
    GoForRange hdr ss ->
      if Array.any (\l -> rawMentionsWord l hdr) labelList then Nothing
      else map (GoForRange hdr) (traverse go ss)
    GoContinue lbl -> Just (GoContinue (ren lbl))
    GoBlock ss -> map GoBlock (traverse go ss)
    GoIfElse c y n -> do
      c' <- go c
      y' <- traverse go y
      n' <- traverse go n
      pure (GoIfElse c' y' n')
    GoRaw r -> map (\t -> GoRaw (r { text = t })) (rewriteRawText r.text)
    GoFuncBlock ps ss rt -> Just (GoFuncBlock ps ss rt)
    GoFuncLit ps ss ret rt -> Just (GoFuncLit ps ss ret rt)
    GoReturn e -> map GoReturn (go e)
    GoAssign k e -> map (GoAssign k) (go e)
    GoMutate k e -> map (GoMutate k) (go e)
    GoCall fn args -> do
      fn' <- go fn
      args' <- traverse go args
      pure (GoCall fn' args')
    other -> Just other
