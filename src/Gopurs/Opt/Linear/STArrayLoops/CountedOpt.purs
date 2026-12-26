module Gopurs.Opt.Linear.STArrayLoops.CountedOpt
  ( optimizeCountedFastLoop
  , module AnalysisExport
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Walk (containsIdent, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Linear.STArrayLoops.Common (LoopInfo, resizeFreeBuiltins)
import Gopurs.Opt.Linear.STArrayLoops.CountedOpt.Analysis
  ( SafeIndexSite
  , StridedPlan
  , StridedSite
  , analyzeAffineIdx
  , analyzeInvariantIdx
  , analyzeStridedIdx
  , collectAffineAndInvSites
  , collectImmutableLocals
  , detectCountedIV
  , hoistInvariantIntMuls
  , matchFlatSafeNativeIndexPair
  , matchSafeNativeIndex
  )
import Gopurs.Opt.Linear.STArrayLoops.CountedOpt.Analysis
  ( collectDefinedLabels
  , matchHoistedBoundsTop
  , mentionsVar
  , pruneUnusedLabels
  , rawMentionsWord
  ) as AnalysisExport
import Gopurs.Opt.Linear.STArrayLoops.Int32Range (CountedIV, SubSlicePlan, buildSubSliceExpr, formatOffset, intLitOf, optimizeLoopIntRangeMuls)

type CountedOptResult =
  { beforeGuard :: Array GoExpr
  , extraGuards :: Array String
  , preLoopStmts :: Array GoExpr
  , optBody :: Array GoExpr
  }

optimizeCountedFastLoop
  :: String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String String
  -> Set String
  -> Array GoExpr
  -> CountedOptResult
optimizeCountedFastLoop label info resolveRoot isInvariantRoot hoistedKinds hoistedVars bodyStmts =
  let
    noChange = { beforeGuard: [], extraGuards: [], preLoopStmts: [], optBody: bodyStmts }
  in
    case detectCountedIV info resolveRoot isInvariantRoot bodyStmts of
      Nothing -> noChange
      Just civ ->
        let
          -- Hoist loop-invariant `r.IntMul(invA, invB)` before the guard
          -- so hoisted products can participate as affine bases in the guard.
          mulHoist = hoistInvariantIntMuls label info resolveRoot isInvariantRoot bodyStmts
          body1 = mulHoist.stmts
          isInv' r = Set.member r mulHoist.hoistedSet || isInvariantRoot r
          -- Collect single-assignment immutable local expressions.
          localExprs = collectImmutableLocals info body1
          -- Collect affine slice sites, strided slice sites & invariant safeIndex sites.
          collected = collectAffineAndInvSites civ resolveRoot isInv' hoistedKinds hoistedVars localExprs body1
          -- Build deduplicated sub-slice plans grouped by (sliceVar, base).
          plans :: Array SubSlicePlan
          plans = Array.mapWithIndex
            (\i (Tuple (Tuple sliceVar base) { minOff, maxOff, isInt64 }) ->
              { sliceVar, base, minOff, maxOff, subVar: "__st_sub_" <> label <> "_" <> show i, isInt64 })
            (Map.toUnfoldable collected.affineGroups :: Array (Tuple (Tuple String (Maybe String)) { minOff :: Int, maxOff :: Int, isInt64 :: Boolean }))
          planMap :: Map (Tuple String (Maybe String)) SubSlicePlan
          planMap = Map.fromFoldable (map (\p -> Tuple (Tuple p.sliceVar p.base) p) plans)
          stridedPlans :: Array StridedPlan
          stridedPlans = Array.mapWithIndex
            (\i s ->
              { sliceVar: s.sliceVar
              , stride: s.stride
              , off: s.off
              , col: s.col
              , strVar: "__st_str_" <> label <> "_" <> show i
              })
            collected.stridedSites
          stridedMap :: Map StridedSite StridedPlan
          stridedMap = Map.fromFoldable (map (\p -> Tuple { sliceVar: p.sliceVar, stride: p.stride, off: p.off, col: p.col } p) stridedPlans)
          needsIvStart = Array.any (\p -> p.minOff < 0) plans
          ivStartVar = "__st_iv0_" <> label
          hiExcl = if civ.inclusive then "(" <> civ.limitRoot <> " + 1)" else civ.limitRoot
          maxAffinePos = foldl (\m p -> if p.maxOff > m then p.maxOff else m) 0 plans
          globalMaxPos = foldl (\m s -> let po = if s.off > 0 then s.off else 0 in if po > m then po else m) maxAffinePos stridedPlans
          ivGuard =
            if civ.inclusive then
              civ.ivLoop <> " >= 0 && " <> civ.ivLoop <> " <= " <> civ.limitRoot <> " && " <> civ.limitRoot <> " <= " <> show (2147483646 - globalMaxPos)
            else
              civ.ivLoop <> " >= 0 && " <> civ.ivLoop <> " < " <> civ.limitRoot <> " && " <> civ.limitRoot <> " <= " <> show (2147483647 - globalMaxPos)
          planGuards = Array.concatMap (buildPlanGuards civ hiExcl) plans
          stridedGuards = Array.concatMap (buildStridedGuards civ hiExcl) stridedPlans
          ivStartStmts =
            if needsIvStart then [ rawGo (ivStartVar <> " := " <> civ.ivLoop), rawGo ("_ = " <> ivStartVar) ]
            else []
          subSliceStmts = Array.concatMap (buildSubSliceDecl civ hiExcl ivStartVar) plans
          stridedInitStmts = Array.concatMap (buildStridedInit civ) stridedPlans
          -- Build pre-loop bindings for hoisted invariant native `arrayIndex` IIFEs.
          invIdxEntries = Array.mapWithIndex
            (\i entry ->
              let vName = "__st_idx_" <> label <> "_" <> show i
              in { key: entry.key, varName: vName, slotTy: entry.site.slotTy, decl: buildInvSafeIndexDecl vName entry.arrRoot entry.invIdx entry.site })
            collected.invIndexes
          invIdxPairs = map (\e -> Tuple e.key e.varName) invIdxEntries
          -- Rewrite loop body.
          rewritten = rewriteCountedBody civ resolveRoot isInv' hoistedVars localExprs planMap stridedMap invIdxPairs ivStartVar body1
          folded = AnalysisExport.pruneUnusedLabels (foldKnownJustBranches rewritten.knownJust rewritten.stmts)
          unwrapped = map (unwrapUnitIVArith civ.iv civ.ivLoop) folded
          noNoopMuts = dropInvariantSelfMutates resolveRoot isInvariantRoot unwrapped
          pruned = pruneDeadPureLoopAssigns noNoopMuts
          withStridedStep =
            if Array.null stridedPlans then pruned
            else insertStridedIncrements label stridedPlans pruned
          -- SIMD-guarded Int32/Int21 range hoisting for guardedMul & r.IntMul.
          rangeOpt = optimizeLoopIntRangeMuls civ hiExcl hoistedKinds plans invIdxEntries withStridedStep
          invBeforeDecls = Array.concatMap
            (\e -> [ e.decl, rawGo ("_ = " <> e.varName) ])
            invIdxEntries
          invOkGuards = map (\e -> e.varName <> ".V1") invIdxEntries
        in
          { beforeGuard: mulHoist.decls <> invBeforeDecls
          , extraGuards: Array.nub (Array.concatMap (String.split (Pattern " && ")) ([ ivGuard ] <> planGuards <> stridedGuards <> invOkGuards <> rangeOpt.rangeGuards))
          , preLoopStmts: ivStartStmts <> subSliceStmts <> stridedInitStmts
          , optBody: rangeOpt.stmts
          }

buildStridedGuards :: CountedIV -> String -> StridedPlan -> Array String
buildStridedGuards civ hiExcl p =
  let
    hiIv = "(" <> hiExcl <> " - 1)" <> formatOffset p.off
    hiIdx = "(" <> hiIv <> ") * " <> p.stride <> case p.col of
      Just c -> " + " <> c
      Nothing -> ""
  in
    [ p.stride <> " >= 0"
    , p.stride <> " <= 2147483647"
    ]
      <> (case p.col of
            Just c -> [ c <> " >= 0", c <> " <= 2147483647" ]
            Nothing -> [])
      <> (if p.off < 0 then [ civ.ivLoop <> " >= " <> show (-p.off) ] else [])
      <> [ hiIdx <> " <= 2147483647"
         , hiIdx <> " < int64(len(" <> p.sliceVar <> "))"
         ]

buildStridedInit :: CountedIV -> StridedPlan -> Array GoExpr
buildStridedInit civ p =
  let
    initIdx = "(" <> civ.ivLoop <> formatOffset p.off <> ") * " <> p.stride <> case p.col of
      Just c -> " + " <> c
      Nothing -> ""
  in
    [ rawGo (p.strVar <> " := " <> initIdx)
    , rawGo ("_ = " <> p.strVar)
    ]

insertStridedIncrements :: String -> Array StridedPlan -> Array GoExpr -> Array GoExpr
insertStridedIncrements label plans = goArray
  where
  incStmts = map (\p -> GoMutate p.strVar (GoBinOp "+" (GoVar p.strVar) (GoVar p.stride))) plans
  goArray ss = Array.concatMap goStmt ss

  goStmt = case _ of
    GoContinue lbl | lbl == label -> incStmts <> [ GoContinue lbl ]
    GoBlock ss -> [ GoBlock (goArray ss) ]
    GoIfElse c y n -> [ GoIfElse c (goArray y) (goArray n) ]
    -- Do not descend into nested loops or closures
    other -> [ other ]

buildPlanGuards :: CountedIV -> String -> SubSlicePlan -> Array String
buildPlanGuards civ hiExcl p =
  let
    maxPos = if p.maxOff > 0 then p.maxOff else 0
  in case p.base of
    Nothing ->
      (if p.minOff < 0 then [ civ.ivLoop <> " >= " <> show (-p.minOff) ] else [])
        <> [ hiExcl <> formatOffset p.maxOff <> " <= int64(len(" <> p.sliceVar <> "))" ]
    Just baseRoot ->
      [ baseRoot <> " >= 0"
      , baseRoot <> " <= " <> show (2147483647 - maxPos) <> " - " <> hiExcl
      ]
        <> (if p.minOff < 0 then [ baseRoot <> " + " <> civ.ivLoop <> " >= " <> show (-p.minOff) ] else [])
        <> [ baseRoot <> " + " <> hiExcl <> formatOffset p.maxOff <> " <= int64(len(" <> p.sliceVar <> "))" ]

buildSubSliceDecl :: CountedIV -> String -> String -> SubSlicePlan -> Array GoExpr
buildSubSliceDecl _ hiExcl ivStartVar p =
  [ rawGo (p.subVar <> " := " <> buildSubSliceExpr hiExcl ivStartVar p)
  , rawGo ("_ = " <> p.subVar)
  ]

buildInvSafeIndexDecl :: String -> String -> GoExpr -> SafeIndexSite -> GoExpr
buildInvSafeIndexDecl vName arrRoot invIdx site =
  let
    idxTmp = vName <> "_i"
    inBounds = GoBinOp "<"
      (GoCall (GoVar "uint64") [ GoVar idxTmp ])
      (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoVar arrRoot ] ])
    justRet = GoStructValue "Data.Maybe.Maybe" [ site.slotTy, TypeBool ]
      [ GoIndex (GoVar arrRoot) (GoVar idxTmp), rawGo "true" ]
    nothingRet = GoStructValue "Data.Maybe.Maybe" [ site.slotTy, TypeBool ]
      [ site.zeroExpr, rawGo "false" ]
  in
    GoAssign vName
      (GoCall
        (GoFuncLit []
          [ GoAssign idxTmp invIdx
          , GoIfElse inBounds [ GoReturn justRet ] []
          ]
          nothingRet
          site.maybeTy)
        [])

subIdxAst :: CountedIV -> String -> SubSlicePlan -> Int -> GoExpr
subIdxAst civ ivStartVar p offset
  | p.minOff > 0 && p.minOff == p.maxOff = GoVar civ.iv
  | p.minOff >= 0 =
      if offset == 0 then GoVar civ.iv
      else GoBinOp "+" (GoVar civ.iv) (GoInt offset)
  | otherwise =
      let
        delta = offset - p.minOff
        rel = GoBinOp "-" (GoVar civ.iv) (GoVar ivStartVar)
      in if delta == 0 then rel else GoBinOp "+" rel (GoInt delta)

subIdxText :: CountedIV -> String -> SubSlicePlan -> Int -> String
subIdxText civ ivStartVar p offset
  | p.minOff > 0 && p.minOff == p.maxOff = civ.iv
  | p.minOff >= 0 =
      if offset == 0 then civ.iv
      else civ.iv <> "+" <> show offset
  | otherwise =
      let delta = offset - p.minOff
      in if delta == 0 then civ.iv <> "-" <> ivStartVar
         else "(" <> civ.iv <> "-" <> ivStartVar <> ")+" <> show delta

rewriteCountedBody
  :: CountedIV
  -> (String -> String)
  -> (String -> Boolean)
  -> Set String
  -> Map String GoExpr
  -> Map (Tuple String (Maybe String)) SubSlicePlan
  -> Map StridedSite StridedPlan
  -> Array (Tuple (Tuple String GoExpr) String)
  -> String
  -> Array GoExpr
  -> { stmts :: Array GoExpr, knownJust :: Set String }
rewriteCountedBody civ resolveRoot isInv hoistedVars localExprs planMap stridedMap invIdxPairs ivStartVar = goArray
  where
  goArray ss = loop 0 { stmts: [], knownJust: Set.empty }
    where
    n = Array.length ss

    loop idx acc
      | idx >= n = acc
      | otherwise = case Array.index ss idx, Array.index ss (idx + 1) of
          Just s1, Just s2 | Just { resVar, site } <- matchFlatSafeNativeIndexPair s1 s2 ->
            case rewriteSafeSite resVar site of
              Just r ->
                loop (idx + 2) { stmts: Array.snoc acc.stmts r.stmt, knownJust: Set.union acc.knownJust r.knownJust }
              Nothing ->
                loop (idx + 2) { stmts: acc.stmts <> [ s1, s2 ], knownJust: acc.knownJust }
          Just s1, _ ->
            let
              r = goStmt s1
              aliasJust = case r.stmt of
                GoAssign v (GoVar src) | Set.member src acc.knownJust -> Set.singleton v
                _ -> Set.empty
            in
              loop (idx + 1)
                { stmts: Array.snoc acc.stmts r.stmt
                , knownJust: Set.union acc.knownJust (Set.union r.knownJust aliasJust)
                }
          Nothing, _ -> acc

  rewriteSafeSite resVar site =
    let arrRoot = resolveRoot site.arrArg
    in if not (isInv arrRoot) then Nothing
       else case analyzeAffineIdx civ resolveRoot isInv localExprs (GoVar site.idxArg) of
         Just aff ->
           case Map.lookup (Tuple arrRoot aff.base) planMap of
             Just plan ->
               let
                 elemExpr = GoIndex (GoVar plan.subVar) (subIdxAst civ ivStartVar plan aff.offset)
                 justVal = GoStructValue "Data.Maybe.Maybe" [ site.slotTy, TypeBool ] [ elemExpr, rawGo "true" ]
               in Just { stmt: GoAssign resVar justVal, knownJust: Set.singleton resVar }
             Nothing -> Nothing
         Nothing -> case analyzeInvariantIdx civ resolveRoot isInv localExprs (GoVar site.idxArg) of
           Just invIdx -> case Array.find (\p -> fst p == Tuple arrRoot invIdx) invIdxPairs of
             Just (Tuple _ invVar) -> Just { stmt: GoAssign resVar (GoVar invVar), knownJust: Set.singleton resVar }
             Nothing -> Nothing
           Nothing -> Nothing

  replaceHoistedAccess oldStr newStr = rep
    where
    pat = Pattern oldStr
    repl = Replacement newStr
    rep = case _ of
      GoRaw r -> GoRaw (r { text = String.replaceAll pat repl r.text })
      GoMutate lhs rhs -> GoMutate (String.replaceAll pat repl lhs) (rep rhs)
      GoAssign lhs rhs -> GoAssign lhs (rep rhs)
      GoBlock ss -> GoBlock (map rep ss)
      GoIfElse c y n -> GoIfElse (rep c) (map rep y) (map rep n)
      GoCall fn args -> GoCall (rep fn) (map rep args)
      GoReturn e -> GoReturn (rep e)
      other -> other

  goStmt = case _ of
    GoIfElse cond@(GoRaw { text }) yes no ->
      case AnalysisExport.matchHoistedBoundsTop text of
        Just (Tuple idxVar hVar) | Set.member hVar hoistedVars ->
          case analyzeAffineIdx civ resolveRoot isInv localExprs (GoVar idxVar) of
            Just aff ->
              case Map.lookup (Tuple hVar aff.base) planMap of
                Just plan ->
                  let
                    oldAcc = hVar <> "[" <> idxVar <> "]"
                    newAcc = plan.subVar <> "[" <> subIdxText civ ivStartVar plan aff.offset <> "]"
                    yes' = map (replaceHoistedAccess oldAcc newAcc) yes
                    ry = goArray yes'
                  in { stmt: GoBlock ry.stmts, knownJust: ry.knownJust }
                Nothing ->
                  let ry = goArray yes
                      rn = goArray no
                  in { stmt: GoIfElse cond ry.stmts rn.stmts, knownJust: Set.union ry.knownJust rn.knownJust }
            Nothing ->
              case analyzeStridedIdx civ resolveRoot isInv localExprs (GoVar idxVar) of
                Just st ->
                  case Map.lookup (st { sliceVar = hVar }) stridedMap of
                    Just sp ->
                      let
                        oldAcc = hVar <> "[" <> idxVar <> "]"
                        newAcc = hVar <> "[" <> sp.strVar <> "]"
                        yes' = map (replaceHoistedAccess oldAcc newAcc) yes
                        ry = goArray yes'
                      in { stmt: GoBlock ry.stmts, knownJust: ry.knownJust }
                    Nothing ->
                      let ry = goArray yes
                          rn = goArray no
                      in { stmt: GoIfElse cond ry.stmts rn.stmts, knownJust: Set.union ry.knownJust rn.knownJust }
                Nothing ->
                  let ry = goArray yes
                      rn = goArray no
                  in { stmt: GoIfElse cond ry.stmts rn.stmts, knownJust: Set.union ry.knownJust rn.knownJust }
        _ ->
          let ry = goArray yes
              rn = goArray no
          in { stmt: GoIfElse cond ry.stmts rn.stmts, knownJust: Set.union ry.knownJust rn.knownJust }
    GoIfElse c y n ->
      let ry = goArray y
          rn = goArray n
      in { stmt: GoIfElse c ry.stmts rn.stmts, knownJust: Set.union ry.knownJust rn.knownJust }
    GoAssign resVar rhs -> case matchSafeNativeIndex rhs of
      Just site -> case rewriteSafeSite resVar site of
        Just r -> r
        Nothing -> { stmt: GoAssign resVar rhs, knownJust: Set.empty }
      Nothing -> { stmt: GoAssign resVar rhs, knownJust: Set.empty }
    GoBlock ss ->
      let rs = goArray ss
      in { stmt: GoBlock rs.stmts, knownJust: rs.knownJust }
    other -> { stmt: other, knownJust: Set.empty }

foldKnownJustBranches :: Set String -> Array GoExpr -> Array GoExpr
foldKnownJustBranches knownJust
  | Set.isEmpty knownJust = identity
  | otherwise = map go
  where
  matchV1 = case _ of
    GoSelector (GoVar v) "V1" -> Just v
    GoStructAccess (GoVar v) "V1" -> Just v
    GoConstructorAccess (GoVar v) _ _ 1 _ -> Just v
    _ -> Nothing

  matchRawNotV1 t = do
    let s = String.trim t
    inner <- case String.stripPrefix (Pattern "(!") s of
      Just r -> String.stripSuffix (Pattern ".V1)") r
      Nothing -> do
        r <- String.stripPrefix (Pattern "!") s
        String.stripSuffix (Pattern ".V1") r
    if isSimpleIdent inner then Just inner else Nothing

  matchRawV1 t = do
    let s = String.trim t
    inner <- case String.stripPrefix (Pattern "(") s of
      Just r -> String.stripSuffix (Pattern ".V1)") r
      Nothing -> String.stripSuffix (Pattern ".V1") s
    if isSimpleIdent inner then Just inner else Nothing

  go = case _ of
    GoIfElse (GoPrefixOp "!" inner) yes justBr ->
      case matchV1 inner of
        Just v | Set.member v knownJust -> GoBlock (map go justBr)
        _ -> GoIfElse (GoPrefixOp "!" inner) (map go yes) (map go justBr)
    GoIfElse (GoRaw r) yes no ->
      case matchRawNotV1 r.text of
        Just v | Set.member v knownJust -> GoBlock (map go no)
        _ -> case matchRawV1 r.text of
          Just v | Set.member v knownJust -> GoBlock (map go yes)
          _ -> GoIfElse (GoRaw r) (map go yes) (map go no)
    GoIfElse cond yes no ->
      case matchV1 cond of
        Just v | Set.member v knownJust -> GoBlock (map go yes)
        _ -> GoIfElse cond (map go yes) (map go no)
    GoBlock ss -> GoBlock (map go ss)
    other -> other

-- Drop no-op invariant loop-back mutations `r = x` (where `r` is an invariant
-- loop root and `resolveRoot x == r`), letting Go's SSA prove pass see that
-- loop limits and sub-slice lengths are strictly invariant across iterations.
dropInvariantSelfMutates :: (String -> String) -> (String -> Boolean) -> Array GoExpr -> Array GoExpr
dropInvariantSelfMutates resolveRoot isInvariantRoot = Array.concatMap go
  where
  go = case _ of
    GoMutate lhs (GoVar rhs) | isInvariantRoot lhs && resolveRoot rhs == lhs -> []
    GoBlock ss -> [ GoBlock (Array.concatMap go ss) ]
    GoIfElse c y n -> [ GoIfElse c (Array.concatMap go y) (Array.concatMap go n) ]
    other -> [ other ]

-- Drop pure single-use dead local definitions left behind after affine/strided
-- index rewriting (crucially including dead `r.IntMul(...)` calls whose
-- `//go:noinline IntMulSlow` prevents Go from dead-code-eliminating them).
pruneDeadPureLoopAssigns :: Array GoExpr -> Array GoExpr
pruneDeadPureLoopAssigns = iterate 4
  where
  iterate n ss
    | n <= 0 = ss
    | otherwise =
        let
          declared = collectAssigns ss
          used = collectUses ss
          dead = Set.difference declared used
        in
          if Set.isEmpty dead then ss
          else
            let ss' = dropDead dead ss
            in iterate (n - 1) ss'

  isPureRhs = case _ of
    GoVar _ -> true
    GoInt _ -> true
    GoBinOp _ l r -> isPureRhs l && isPureRhs r
    GoPrefixOp _ e -> isPureRhs e
    GoCall (GoVar fn) args | Set.member fn resizeFreeBuiltins -> Array.all isPureRhs args
    GoCall (GoSelector (GoVar "gopurs_runtime") m) args
      | m == "IntAdd" || m == "IntSub" || m == "IntMul" || m == "IntMulSlow" || m == "IntMulGuardedLeft" || m == "IntMulGuardedRight"
          || m == "IntNegate" || m == "IntBitAnd" || m == "IntBitOr" || m == "IntBitXor"
          || m == "IntShl" || m == "IntShr" || m == "IntZshr" ->
          Array.all isPureRhs args
    _ -> false

  isDeadIndexTemp v =
    String.stripPrefix (Pattern "__inlEff_idx_") v /= Nothing
      || String.stripPrefix (Pattern "__inlEff_arr_") v /= Nothing
      || String.stripPrefix (Pattern "__stPkIdx_") v /= Nothing
      || String.stripPrefix (Pattern "__stPkArr_") v /= Nothing
      || String.stripPrefix (Pattern "__stPoIdx_") v /= Nothing
      || String.stripPrefix (Pattern "__stPoArr_") v /= Nothing
      || String.stripPrefix (Pattern "arrayIndex_arg_") v /= Nothing

  collectAssigns = foldl goA Set.empty
    where
    goA acc = case _ of
      GoAssign v rhs | isSimpleIdent v && isDeadIndexTemp v && isPureRhs rhs -> Set.insert v acc
      GoBlock ss -> foldl goA acc ss
      GoIfElse _ y n -> foldl goA (foldl goA acc y) n
      _ -> acc

  collectUses = foldl goU Set.empty
    where
    addRawWords txt acc = Set.insert ("__RAW__:" <> txt) acc
    goU acc = case _ of
      GoVar v -> Set.insert v acc
      GoMutate lhs rhs -> goU (addRawWords lhs acc) rhs
      GoRaw { text } ->
        let t = String.trim text
        in case String.stripPrefix (Pattern "_ = ") t of
          Just v | isSimpleIdent (String.trim v) -> acc
          _ -> addRawWords t acc
      GoForRange h ss -> foldl goU (addRawWords h acc) ss
      other -> foldGoExprChildren goU acc other

  dropDead deadCandidates ss =
    let
      rawTexts = Array.mapMaybe
        (\u -> String.stripPrefix (Pattern "__RAW__:") u)
        (Set.toUnfoldable (collectUses ss) :: Array String)
      trulyDead = Set.filter (\v -> not (Array.any (containsIdent v) rawTexts)) deadCandidates
      filterStmt = case _ of
        GoAssign v rhs | Set.member v trulyDead && isPureRhs rhs -> []
        GoRaw { text } ->
          case String.stripPrefix (Pattern "_ = ") (String.trim text) of
            Just v | Set.member (String.trim v) trulyDead -> []
            _ -> [ rawGo text ]
        GoBlock inner -> [ GoBlock (Array.concatMap filterStmt inner) ]
        GoIfElse c y n -> [ GoIfElse c (Array.concatMap filterStmt y) (Array.concatMap filterStmt n) ]
        other -> [ other ]
    in
      if Set.isEmpty trulyDead then ss
      else Array.concatMap filterStmt ss

-- Under `0 <= iv <= 2147483646`, `iv + 1 <= 2147483647` and `iv - 1 >= -1`,
-- so both `r.IntAdd(iv, 1)` and `r.IntSub(iv, 1)` are exact in signed int32.
unwrapUnitIVArith :: String -> String -> GoExpr -> GoExpr
unwrapUnitIVArith iv _ = go
  where
  go = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar v, one ]
      | v == iv && intLitOf one == Just 1 -> GoBinOp "+" (GoVar v) (GoInt 1)
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntSub") [ GoVar v, one ]
      | v == iv && intLitOf one == Just 1 -> GoBinOp "-" (GoVar v) (GoInt 1)
    -- Do not descend into nested loops, closures, or local bindings
    e@(GoFor _ _) -> e
    e@(GoForRange _ _) -> e
    e@(GoFuncBlock _ _ _) -> e
    e@(GoFuncLit _ _ _ _) -> e
    e@(GoIIFE _ _ _) -> e
    e@(GoLetRec _ _) -> e
    other -> mapGoExprChildren go other
