module Gopurs.Opt.Linear.STArrayLoops.CountedOpt
  ( collectDefinedLabels
  , matchHoistedBoundsTop
  , mentionsVar
  , optimizeCountedFastLoop
  , rawMentionsWord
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
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Opt.Linear.STArrayLoops.Common (LoopInfo, isSimpleIdent, resizeFreeBuiltins)
import Gopurs.Opt.Linear.STArrayLoops.Int32Range (CountedIV, SubSlicePlan, buildSubSliceExpr, formatOffset, intLitOf, optimizeLoopIntRangeMuls, rawCouldMutateOrAddr)

mentionsVar :: String -> GoExpr -> Boolean
mentionsVar target = go
  where
  go = case _ of
    GoVar v -> v == target
    GoRaw { text } -> rawMentionsWord target text
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange h ss -> rawMentionsWord target h || Array.any go ss
    GoReturn e -> go e
    GoAssign _ e -> go e
    GoMutate lhs e -> rawMentionsWord target lhs || go e
    GoCall fn args -> go fn || Array.any go args
    GoTypeApply f _ -> go f
    GoSelector e _ -> go e
    GoFuncBlock _ ss _ -> Array.any go ss
    GoFuncLit _ ss ret _ -> Array.any go ss || go ret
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
    GoIIFE _ b body -> go b || go body
    GoLetRec bs body -> Array.any (go <<< snd) bs || go body
    GoBranch bs d -> Array.any (\(Tuple c v) -> go c || go v) bs || go d
    _ -> false
rawMentionsWord :: String -> String -> Boolean
rawMentionsWord word text =
  let
    wLen = String.length word
    isIdentChar ch =
      (ch >= "a" && ch <= "z")
        || (ch >= "A" && ch <= "Z")
        || (ch >= "0" && ch <= "9")
        || ch == "_"
    searchFrom s = case String.indexOf (Pattern word) s of
      Nothing -> false
      Just idx ->
        let
          prevOk = idx == 0 || not (isIdentChar (String.take 1 (String.drop (idx - 1) s)))
          afterStr = String.drop (idx + wLen) s
          nextOk = afterStr == "" || not (isIdentChar (String.take 1 afterStr))
        in
          if prevOk && nextOk then true
          else searchFrom (String.drop (idx + 1) s)
  in
    if word == "" then false else searchFrom text
matchHoistedBoundsTop :: String -> Maybe (Tuple String String)
matchHoistedBoundsTop cond = do
  let t = String.trim cond
  rest <- String.stripPrefix (Pattern "uint64(") t
  mid <- String.indexOf (Pattern ") < uint64(len(") rest
  let idxV = String.take mid rest
  let after = String.drop (mid + 15) rest
  hV <- String.stripSuffix (Pattern "))") after
  if isSimpleIdent idxV && isSimpleIdent hV then Just (Tuple idxV hV) else Nothing
parseLabelDecl :: String -> Maybe String
parseLabelDecl raw =
  let t = String.trim raw
  in case String.stripSuffix (Pattern ": ;") t of
    Just lbl | isSimpleIdent lbl && lbl /= "default" -> Just lbl
    _ -> case String.stripSuffix (Pattern ":") t of
      Just lbl | isSimpleIdent lbl && lbl /= "default" -> Just lbl
      _ -> Nothing
collectDefinedLabels :: GoExpr -> Set String
collectDefinedLabels = go Set.empty
  where
  go acc = case _ of
    GoFor lbl ss -> foldl go (Set.insert lbl acc) ss
    GoForRange _ ss -> foldl go acc ss
    GoBlock ss -> foldl go acc ss
    GoIfElse _ y n -> foldl go (foldl go acc y) n
    GoRaw { text } -> case parseLabelDecl text of
      Just lbl -> Set.insert lbl acc
      Nothing -> acc
    -- Closures have their own Go label scope; do not descend into them.
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    _ -> acc
type CountedOptResult =
  { beforeGuard :: Array GoExpr
  , extraGuards :: Array String
  , preLoopStmts :: Array GoExpr
  , optBody :: Array GoExpr
  }
type AffineIdx =
  { base :: Maybe String
  , offset :: Int
  }
type SafeIndexSite =
  { arrArg :: String
  , idxArg :: String
  , arrSrc :: String
  , slotTy :: GoType
  , zeroExpr :: GoExpr
  , maybeTy :: GoType
  }
type StridedSite =
  { sliceVar :: String
  , stride :: String
  , off :: Int
  , col :: Maybe String
  }
type StridedPlan =
  { sliceVar :: String
  , stride :: String
  , off :: Int
  , col :: Maybe String
  , strVar :: String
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
          -- Step 1: Hoist loop-invariant `r.IntMul(invA, invB)` before the guard
          -- so hoisted products can participate as affine bases in the guard!
          mulHoist = hoistInvariantIntMuls label info resolveRoot isInvariantRoot bodyStmts
          body1 = mulHoist.stmts
          isInv' r = Set.member r mulHoist.hoistedSet || isInvariantRoot r
          -- Step 2: Collect single-assignment immutable local expressions
          localExprs = collectImmutableLocals info body1
          -- Step 3: Collect affine slice sites, strided slice sites & invariant safeIndex sites
          collected = collectAffineAndInvSites civ resolveRoot isInv' hoistedKinds hoistedVars localExprs body1
          -- Build deduplicated sub-slice plans grouped by (sliceVar, base)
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
          -- Build pre-loop bindings for hoisted invariant native `arrayIndex` IIFEs
          invIdxEntries = Array.mapWithIndex
            (\i entry ->
              let vName = "__st_idx_" <> label <> "_" <> show i
              in { key: entry.key, varName: vName, slotTy: entry.site.slotTy, decl: buildInvSafeIndexDecl vName entry.arrRoot entry.invIdx entry.site })
            collected.invIndexes
          invIdxPairs = map (\e -> Tuple e.key e.varName) invIdxEntries
          -- Rewrite loop body
          rewritten = rewriteCountedBody civ resolveRoot isInv' hoistedVars localExprs planMap stridedMap invIdxPairs ivStartVar body1
          folded = foldKnownJustBranches rewritten.knownJust rewritten.stmts
          unwrapped = map (unwrapUnitIVArith civ.iv civ.ivLoop) folded
          noNoopMuts = dropInvariantSelfMutates resolveRoot isInvariantRoot unwrapped
          pruned = pruneDeadPureLoopAssigns noNoopMuts
          withStridedStep =
            if Array.null stridedPlans then pruned
            else insertStridedIncrements label stridedPlans pruned
          -- Step 4: SIMD-guarded Int32/Int21 range hoisting for guardedMul & r.IntMul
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
detectCountedIV :: LoopInfo -> (String -> String) -> (String -> Boolean) -> Array GoExpr -> Maybe CountedIV
detectCountedIV info resolveRoot isInvariantRoot stmts =
  let
    headerInt64s :: Map String String
    headerInt64s = Map.fromFoldable (Array.mapMaybe matchInt64Header stmts)

    matchInt64Header = case _ of
      GoRaw { text } -> do
        rest <- String.stripPrefix (Pattern "var ") (String.trim text)
        case String.split (Pattern " int64 = ") rest of
          [ iv, ivLoop ] | isSimpleIdent iv && isSimpleIdent (String.trim ivLoop) ->
            let lp = String.trim ivLoop
            in if not (Set.member lp info.declared) then Just (Tuple iv lp) else Nothing
          _ -> Nothing
      _ -> Nothing

    definedLabels = collectDefinedLabels (GoBlock stmts)

    firstExecStmt ss = goIdx 0
      where
      goIdx i = case Array.index ss i of
        Nothing -> Nothing
        Just s -> case s of
          GoRaw { text } ->
            let t = String.trim text
            in if String.stripPrefix (Pattern "var ") t /= Nothing
                 || String.stripPrefix (Pattern "_ = ") t /= Nothing
                 || t == "{"
                 || t == "}"
               then goIdx (i + 1)
               else Just s
          GoBlock inner -> case firstExecStmt inner of
            Just found -> Just found
            Nothing -> goIdx (i + 1)
          _ -> Just s

    exitTerminates exitStmts = case Array.last exitStmts of
      Just (GoReturn _) -> true
      Just (GoRaw { text }) -> case String.stripPrefix (Pattern "goto ") (String.trim text) of
        Just lbl -> not (Set.member (String.trim lbl) definedLabels)
        Nothing -> false
      Just (GoBlock inner) -> exitTerminates inner
      _ -> false
  in do
    firstStmt <- firstExecStmt stmts
    { op, iv, limVar, exitStmts } <- case firstStmt of
      GoIfElse (GoBinOp op (GoVar iv) (GoVar limVar)) exitStmts [] -> Just { op, iv, limVar, exitStmts }
      _ -> Nothing
    inclusive <- case op of
      ">=" -> Just false
      ">" -> Just true
      _ -> Nothing
    ivLoop <- Map.lookup iv headerInt64s
    let limitRoot = resolveRoot limVar
    if not (isInvariantRoot limitRoot)
      || Set.member limitRoot info.declared
      || limitRoot == ivLoop
      || not (exitTerminates exitStmts)
      || Map.member iv info.mutates
    then Nothing
    else
      let
        ivLoopMuts = fromMaybe [] (Map.lookup ivLoop info.mutates)
        allUnitInc = not (Array.null ivLoopMuts) && Array.all (isUnitIncOf iv) ivLoopMuts
        ivLoopClean = checkIvLoopUsage iv ivLoop stmts
      in
        if allUnitInc && ivLoopClean then Just { iv, ivLoop, limitRoot, inclusive }
        else Nothing
isUnitIncOf :: String -> GoExpr -> Boolean
isUnitIncOf iv = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar v, one ] -> v == iv && intLitOf one == Just 1
  GoBinOp "+" (GoVar v) one -> v == iv && intLitOf one == Just 1
  _ -> false
-- Ensure `ivLoop` is never read except in its own `var iv int64 = ivLoop` header,
-- never mutated via GoRaw, and never referenced inside nested loops or closures.
checkIvLoopUsage :: String -> String -> Array GoExpr -> Boolean
checkIvLoopUsage iv ivLoop = Array.all goTop
  where
  expectedHeader = "var " <> iv <> " int64 = " <> ivLoop
  goTop = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in t == expectedHeader
           || (not (rawMentionsWord ivLoop t)
                && (String.stripPrefix (Pattern "_ = ") t /= Nothing
                      || not (rawCouldMutateOrAddr t && rawMentionsWord iv t)))
    GoMutate lhs rhs | lhs == ivLoop -> not (mentionsVar ivLoop rhs)
    GoMutate lhs rhs -> not (rawMentionsWord ivLoop lhs) && not (rawMentionsWord iv lhs) && goExpr rhs
    GoBlock ss -> Array.all goTop ss
    GoIfElse c y n -> goExpr c && Array.all goTop y && Array.all goTop n
    -- Fail closed if nested loops or closures mention ivLoop
    GoFor _ ss -> not (Array.any (mentionsVar ivLoop) ss)
    GoForRange h ss -> not (rawMentionsWord ivLoop h) && not (Array.any (mentionsVar ivLoop) ss)
    GoFuncBlock _ ss _ -> not (Array.any (mentionsVar ivLoop) ss)
    GoFuncLit _ ss ret _ -> not (Array.any (mentionsVar ivLoop) ss) && not (mentionsVar ivLoop ret)
    other -> goExpr other

  goExpr e = not (mentionsVar ivLoop e)
hoistInvariantIntMuls
  :: String
  -> LoopInfo
  -> (String -> String)
  -> (String -> Boolean)
  -> Array GoExpr
  -> { decls :: Array GoExpr, hoistedSet :: Set String, stmts :: Array GoExpr }
hoistInvariantIntMuls label info resolveRoot isInvariantRoot stmts =
  let
    isInvVar v =
      let r = resolveRoot v
      in isInvariantRoot r && not (Set.member r info.declared)

    collectPairs acc = case _ of
      GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ GoVar a, GoVar b ]
        | isInvVar a && isInvVar b ->
            let pair = Tuple (resolveRoot a) (resolveRoot b)
            in if Array.elem pair acc then acc else Array.snoc acc pair
      GoBlock ss -> foldl collectPairs acc ss
      GoIfElse c y n -> foldl collectPairs (foldl collectPairs (collectPairs acc c) y) n
      GoAssign _ e -> collectPairs acc e
      GoMutate _ e -> collectPairs acc e
      GoReturn e -> collectPairs acc e
      GoCall fn args -> foldl collectPairs (collectPairs acc fn) args
      GoBinOp _ l r -> collectPairs (collectPairs acc l) r
      GoPrefixOp _ e -> collectPairs acc e
      GoIndex e i -> collectPairs (collectPairs acc e) i
      GoSelector e _ -> collectPairs acc e
      GoStructValue _ _ args -> foldl collectPairs acc args
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> collectPairs a e) acc ps
      GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> collectPairs a e) (collectPairs acc o) ps
      -- Do not descend into nested loops or closures
      GoFor _ _ -> acc
      GoForRange _ _ -> acc
      GoFuncBlock _ _ _ -> acc
      GoFuncLit _ _ _ _ -> acc
      _ -> acc

    pairs = foldl collectPairs [] stmts
  in
    if Array.null pairs then { decls: [], hoistedSet: Set.empty, stmts }
    else
      let
        pairMap = Map.fromFoldable $ Array.mapWithIndex
          (\i p -> Tuple p ("__st_licm_" <> label <> "_" <> show i))
          pairs
        decls = Array.concat $ Array.mapWithIndex
          (\i (Tuple aR bR) ->
            let v = "__st_licm_" <> label <> "_" <> show i
            in [ GoAssign v (GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ GoVar aR, GoVar bR ])
               , rawGo ("_ = " <> v)
               ])
          pairs
        hoistedSet = Set.fromFoldable (Map.values pairMap)
        rep = case _ of
          GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ GoVar a, GoVar b ]
            | isInvVar a && isInvVar b ->
                case Map.lookup (Tuple (resolveRoot a) (resolveRoot b)) pairMap of
                  Just v -> GoVar v
                  Nothing -> GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ GoVar a, GoVar b ]
          GoBlock ss -> GoBlock (map rep ss)
          GoIfElse c y n -> GoIfElse (rep c) (map rep y) (map rep n)
          GoAssign k e -> GoAssign k (rep e)
          GoMutate k e -> GoMutate k (rep e)
          GoReturn e -> GoReturn (rep e)
          GoCall fn args -> GoCall (rep fn) (map rep args)
          GoBinOp op l r -> GoBinOp op (rep l) (rep r)
          GoPrefixOp op e -> GoPrefixOp op (rep e)
          GoIndex e i -> GoIndex (rep e) (rep i)
          GoSelector e f -> GoSelector (rep e) f
          GoStructValue n tys args -> GoStructValue n tys (map rep args)
          GoRecordDict ty ps -> GoRecordDict ty (map (map rep) ps)
          GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (rep o) (map (map rep) ps)
          other -> other
      in { decls, hoistedSet, stmts: map rep stmts }
collectImmutableLocals :: LoopInfo -> Array GoExpr -> Map String GoExpr
collectImmutableLocals info stmts =
  let
    step st = case _ of
      GoAssign v rhs ->
        if Set.member v st.seen || Map.member v info.mutates then
          st { poisoned = Set.insert v st.poisoned }
        else
          st { seen = Set.insert v st.seen, exprs = Map.insert v rhs st.exprs }
      GoBlock ss -> foldl step st ss
      GoIfElse _ y n -> foldl step (foldl step st y) n
      GoFor _ _ -> st
      GoForRange _ _ -> st
      GoFuncBlock _ _ _ -> st
      GoFuncLit _ _ _ _ -> st
      _ -> st
    res = foldl step { seen: Set.empty, poisoned: Set.empty, exprs: Map.empty } stmts
  in foldl (\m v -> Map.delete v m) res.exprs (Set.toUnfoldable res.poisoned :: Array String)
matchFlatSafeNativeIndexPair :: GoExpr -> GoExpr -> Maybe { resVar :: String, site :: SafeIndexSite }
matchFlatSafeNativeIndexPair s1 s2 = case s1, s2 of
  GoAssign resVar (GoStructValue "Data.Maybe.Maybe" [ slotTy1, TypeBool ] [ zeroExpr, GoRaw { text: "false" } ]),
  GoIfElse
    (GoBinOp "<"
      (GoCall (GoVar "uint64") [ GoVar idxArg ])
      (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoVar arrArg ] ]))
    [ GoMutate resVar1
        (GoStructValue "Data.Maybe.Maybe" [ slotTy, TypeBool ]
          [ GoIndex (GoVar arrArg1) (GoVar idxArg1), GoRaw { text: "true" } ])
    ]
    []
    | resVar1 == resVar
    , arrArg1 == arrArg
    , idxArg1 == idxArg
    , slotTy == slotTy1 ->
        Just
          { resVar
          , site:
              { arrArg
              , idxArg
              , arrSrc: arrArg
              , slotTy
              , zeroExpr
              , maybeTy: TypeStructValue "Data.Maybe.Maybe" [ slotTy, TypeBool ]
              }
          }
  _, _ -> Nothing

matchSafeNativeIndex :: GoExpr -> Maybe SafeIndexSite
matchSafeNativeIndex = case _ of
  GoCall
    (GoFuncLit []
      [ GoAssign "arrayIndex_value" (GoVar arrArg)
      , GoAssign arrSrc (GoVar "arrayIndex_value")
      , GoIfElse
          (GoBinOp "<"
            (GoCall (GoVar "uint64") [ GoVar idxArg ])
            (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoRaw { text: arrSrc1 } ] ]))
          [ GoReturn
              (GoStructValue "Data.Maybe.Maybe" [ slotTy, TypeBool ]
                [ GoIndex (GoRaw { text: arrSrc2 }) (GoVar idxArg1), GoRaw { text: "true" } ])
          ]
          []
      ]
      (GoStructValue "Data.Maybe.Maybe" [ slotTy1, TypeBool ] [ zeroExpr, GoRaw { text: "false" } ])
      maybeTy)
    []
    | arrSrc1 == arrSrc
    , arrSrc2 == ("(" <> arrSrc <> ")")
    , idxArg1 == idxArg
    , slotTy == slotTy1 ->
        Just { arrArg, idxArg, arrSrc, slotTy, zeroExpr, maybeTy }
  _ -> Nothing
analyzeAffineIdx
  :: CountedIV
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String GoExpr
  -> GoExpr
  -> Maybe AffineIdx
analyzeAffineIdx civ resolveRoot isInv localExprs = go 0
  where
  okOff o = o >= (-16) && o <= 16

  resolveInvVar v =
    case Map.lookup v localExprs of
      Just (GoVar u) -> resolveInvVar u
      _ ->
        let r = resolveRoot v
        in if isInv r && r /= civ.ivLoop && v /= civ.iv then Just r else Nothing

  go depth expr
    | depth > 8 = Nothing
    | otherwise = case expr of
        GoVar v
          | v == civ.iv -> Just { base: Nothing, offset: 0 }
          | otherwise -> case Map.lookup v localExprs of
              Just rhs -> go (depth + 1) rhs
              Nothing -> Nothing
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ a, b ] -> combineAdd (depth + 1) a b
        GoBinOp "+" a b -> combineAdd (depth + 1) a b
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntSub") [ a, b ] -> combineSub (depth + 1) a b
        GoBinOp "-" a b -> combineSub (depth + 1) a b
        _ -> Nothing

  combineAdd d a b = case intLitOf b of
    Just c -> do
      aff <- go d a
      let o = aff.offset + c
      if okOff o then Just (aff { offset = o }) else Nothing
    Nothing -> case intLitOf a of
      Just c -> do
        aff <- go d b
        let o = aff.offset + c
        if okOff o then Just (aff { offset = o }) else Nothing
      Nothing -> case go d a, b of
        Just { base: Nothing, offset }, GoVar bv ->
          case resolveInvVar bv of
            Just bRoot -> Just { base: Just bRoot, offset }
            Nothing -> Nothing
        _, _ -> case a, go d b of
          GoVar av, Just { base: Nothing, offset } ->
            case resolveInvVar av of
              Just aRoot -> Just { base: Just aRoot, offset }
              Nothing -> Nothing
          _, _ -> Nothing

  combineSub d a b = case intLitOf b of
    Just c -> do
      aff <- go d a
      let o = aff.offset - c
      if okOff o then Just (aff { offset = o }) else Nothing
    Nothing -> Nothing
analyzeInvariantIdx
  :: CountedIV
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String GoExpr
  -> GoExpr
  -> Maybe GoExpr
analyzeInvariantIdx civ resolveRoot isInv localExprs = go 0
  where
  go depth expr
    | depth > 8 = Nothing
    | otherwise = case expr of
        GoInt n -> Just (GoInt n)
        GoCall (GoVar "int64") [ GoInt n ] -> Just (GoCall (GoVar "int64") [ GoInt n ])
        GoVar v
          | v == civ.iv || v == civ.ivLoop -> Nothing
          | otherwise -> case Map.lookup v localExprs of
              Just rhs -> go (depth + 1) rhs
              Nothing ->
                let r = resolveRoot v
                in if isInv r && r /= civ.ivLoop then Just (GoVar r) else Nothing
        GoCall (GoSelector (GoVar "gopurs_runtime") m) [ a, b ]
          | m == "IntAdd" || m == "IntSub" || m == "IntMul" -> do
              a' <- go (depth + 1) a
              b' <- go (depth + 1) b
              pure (GoCall (GoSelector (GoVar "gopurs_runtime") m) [ a', b' ])
        GoBinOp op a b
          | op == "+" || op == "-" -> do
              a' <- go (depth + 1) a
              b' <- go (depth + 1) b
              pure (GoBinOp op a' b')
        _ -> Nothing
type InvIndexEntry =
  { key :: Tuple String GoExpr
  , arrRoot :: String
  , invIdx :: GoExpr
  , site :: SafeIndexSite
  }
collectAffineAndInvSites
  :: CountedIV
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String String
  -> Set String
  -> Map String GoExpr
  -> Array GoExpr
  -> { affineGroups :: Map (Tuple String (Maybe String)) { minOff :: Int, maxOff :: Int, isInt64 :: Boolean }
     , invIndexes :: Array InvIndexEntry
     , stridedSites :: Array StridedSite
     }
collectAffineAndInvSites civ resolveRoot isInv hoistedKinds hoistedVars localExprs =
  goList { affineGroups: Map.empty, invIndexes: [], stridedSites: [] }
  where
  recordSafeSite acc site =
    let arrRoot = resolveRoot site.arrArg
        isI64 = site.slotTy == TypeInt64
    in if not (isInv arrRoot) then acc
       else case analyzeAffineIdx civ resolveRoot isInv localExprs (GoVar site.idxArg) of
         Just aff -> addAffine arrRoot aff.base aff.offset isI64 acc
         Nothing -> case analyzeInvariantIdx civ resolveRoot isInv localExprs (GoVar site.idxArg) of
           Just invIdx -> addInvIndex arrRoot invIdx site acc
           Nothing -> acc

  goList acc0 stmts = loop 0 acc0
    where
    n = Array.length stmts
    loop idx acc
      | idx >= n = acc
      | otherwise = case Array.index stmts idx, Array.index stmts (idx + 1) of
          Just s1, Just s2 | Just { site } <- matchFlatSafeNativeIndexPair s1 s2 ->
            loop (idx + 2) (recordSafeSite acc site)
          Just s1, _ ->
            loop (idx + 1) (go acc s1)
          Nothing, _ -> acc
  addAffine sliceVar base offset isI64 acc =
    let
      k = Tuple sliceVar base
      upd = case _ of
        Nothing -> Just { minOff: offset, maxOff: offset, isInt64: isI64 }
        Just cur -> Just { minOff: min cur.minOff offset, maxOff: max cur.maxOff offset, isInt64: cur.isInt64 && isI64 }
    in acc { affineGroups = Map.alter upd k acc.affineGroups }

  addStrided site acc =
    if Array.elem site acc.stridedSites then acc
    else acc { stridedSites = Array.snoc acc.stridedSites site }

  addInvIndex arrRoot invIdx site acc =
    let k = Tuple arrRoot invIdx
    in if Array.any (\e -> e.key == k) acc.invIndexes then acc
       else acc { invIndexes = Array.snoc acc.invIndexes { key: k, arrRoot, invIdx, site } }

  go acc = case _ of
    GoIfElse (GoRaw { text }) yes no ->
      let
        acc1 = case matchHoistedBoundsTop text of
          Just (Tuple idxVar hVar) | Set.member hVar hoistedVars ->
            let isI64 = Map.lookup hVar hoistedKinds == Just "gopurs_runtime.STArrayInts"
            in case analyzeAffineIdx civ resolveRoot isInv localExprs (GoVar idxVar) of
              Just aff -> addAffine hVar aff.base aff.offset isI64 acc
              Nothing -> case analyzeStridedIdx civ resolveRoot isInv localExprs (GoVar idxVar) of
                Just st -> addStrided (st { sliceVar = hVar }) acc
                Nothing -> acc
          _ -> acc
      in goList (goList acc1 yes) no
    GoIfElse _ yes no -> goList (goList acc yes) no
    GoAssign _ rhs -> case matchSafeNativeIndex rhs of
      Just site -> recordSafeSite acc site
      Nothing -> acc
    GoBlock ss -> goList acc ss
    -- Do not descend into nested loops or closures
    GoFor _ _ -> acc
    GoForRange _ _ -> acc
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    _ -> acc
analyzeStridedIdx
  :: CountedIV
  -> (String -> String)
  -> (String -> Boolean)
  -> Map String GoExpr
  -> GoExpr
  -> Maybe StridedSite
analyzeStridedIdx civ resolveRoot isInv localExprs = go 0
  where
  resolveInvVar v =
    case Map.lookup v localExprs of
      Just (GoVar u) -> resolveInvVar u
      _ ->
        let r = resolveRoot v
        in if isInv r && r /= civ.ivLoop && v /= civ.iv then Just r else Nothing

  matchScaled d expr = case expr of
    GoVar v -> case Map.lookup v localExprs of
      Just rhs | d < 6 -> matchScaled (d + 1) rhs
      _ -> Nothing
    GoCall (GoSelector (GoVar "gopurs_runtime") "IntMul") [ a, b ] -> matchMulPair a b
    GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "*" a b ] ] -> matchMulPair a b
    GoBinOp "*" a b -> matchMulPair a b
    _ -> Nothing

  matchMulPair a b = case analyzeAffineIdx civ resolveRoot isInv localExprs a, b of
    Just { base: Nothing, offset }, GoVar sv ->
      map (\stride -> { sliceVar: "", stride, off: offset, col: Nothing }) (resolveInvVar sv)
    _, _ -> case a, analyzeAffineIdx civ resolveRoot isInv localExprs b of
      GoVar sv, Just { base: Nothing, offset } ->
        map (\stride -> { sliceVar: "", stride, off: offset, col: Nothing }) (resolveInvVar sv)
      _, _ -> Nothing

  go d expr
    | d > 8 = Nothing
    | otherwise = case expr of
        GoVar v -> case Map.lookup v localExprs of
          Just rhs -> go (d + 1) rhs
          Nothing -> Nothing
        GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ a, b ] -> matchAdd d a b
        GoBinOp "+" a b -> matchAdd d a b
        _ -> matchScaled d expr

  matchAdd d a b = case matchScaled (d + 1) a, b of
    Just st, GoVar cv -> map (\c -> st { col = Just c }) (resolveInvVar cv)
    _, _ -> case a, matchScaled (d + 1) b of
      GoVar cv, Just st -> map (\c -> st { col = Just c }) (resolveInvVar cv)
      _, _ -> Nothing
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
      case matchHoistedBoundsTop text of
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
      Just site ->
        let arrRoot = resolveRoot site.arrArg
        in if not (isInv arrRoot) then { stmt: GoAssign resVar rhs, knownJust: Set.empty }
           else case analyzeAffineIdx civ resolveRoot isInv localExprs (GoVar site.idxArg) of
             Just aff ->
               case Map.lookup (Tuple arrRoot aff.base) planMap of
                 Just plan ->
                   let
                     elemExpr = GoIndex (GoVar plan.subVar) (subIdxAst civ ivStartVar plan aff.offset)
                     justVal = GoStructValue "Data.Maybe.Maybe" [ site.slotTy, TypeBool ] [ elemExpr, rawGo "true" ]
                   in { stmt: GoAssign resVar justVal, knownJust: Set.singleton resVar }
                 Nothing -> { stmt: GoAssign resVar rhs, knownJust: Set.empty }
             Nothing -> case analyzeInvariantIdx civ resolveRoot isInv localExprs (GoVar site.idxArg) of
               Just invIdx -> case Array.find (\p -> fst p == Tuple arrRoot invIdx) invIdxPairs of
                 Just (Tuple _ invVar) -> { stmt: GoAssign resVar (GoVar invVar), knownJust: Set.singleton resVar }
                 Nothing -> { stmt: GoAssign resVar rhs, knownJust: Set.empty }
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
      | m == "IntAdd" || m == "IntSub" || m == "IntMul" || m == "IntMulSlow"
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
    addRawWords txt acc =
      let
        isWordChar c = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
        -- Split on non-word characters by scanning code units via String.split isn't needed;
        -- instead check against assigned candidates in `dropDead` or collect raw text.
        _ = isWordChar
      in Set.insert ("__RAW__:" <> txt) acc
    goU acc = case _ of
      GoVar v -> Set.insert v acc
      GoAssign _ rhs -> goU acc rhs
      GoMutate lhs rhs -> goU (addRawWords lhs acc) rhs
      GoRaw { text } ->
        let t = String.trim text
        in case String.stripPrefix (Pattern "_ = ") t of
          Just v | isSimpleIdent (String.trim v) -> acc
          _ -> addRawWords t acc
      GoBlock ss -> foldl goU acc ss
      GoIfElse c y n -> foldl goU (foldl goU (goU acc c) y) n
      GoFor _ ss -> foldl goU acc ss
      GoForRange h ss -> foldl goU (addRawWords h acc) ss
      GoReturn e -> goU acc e
      GoCall fn args -> foldl goU (goU acc fn) args
      GoTypeApply f _ -> goU acc f
      GoSelector e _ -> goU acc e
      GoStructAccess e _ -> goU acc e
      GoRecordFieldAccess e _ -> goU acc e
      GoRecordAccess e _ -> goU acc e
      GoRecordAccessStatic e _ _ -> goU acc e
      GoConstructor _ _ _ args -> foldl goU acc args
      GoConstructorDict _ args -> foldl goU acc args
      GoConstructorAccess e _ _ _ _ -> goU acc e
      GoBoxStructPointer _ e -> goU acc e
      GoBoxIntArray e -> goU acc e
      GoUnboxIntArray e -> goU acc e
      GoFreshFilterArray e -> goU acc e
      GoStructValue _ _ args -> foldl goU acc args
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> goU a e) acc ps
      GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> goU a e) (goU acc o) ps
      GoRecordUpdateDict o ps -> foldl (\a (Tuple _ e) -> goU a e) (goU acc o) ps
      GoRecordUpdateStatic o _ u1 u2 -> foldl (\a (Tuple _ e) -> goU a e) (foldl (\a (Tuple _ e) -> goU a e) (goU acc o) u1) u2
      GoBinOp _ l r -> goU (goU acc l) r
      GoPrefixOp _ e -> goU acc e
      GoTypeAssertion e _ -> goU acc e
      GoIndex e i -> goU (goU acc e) i
      GoFuncBlock _ ss _ -> foldl goU acc ss
      GoFuncLit _ ss ret _ -> goU (foldl goU acc ss) ret
      GoIIFE _ b bd -> goU (goU acc b) bd
      GoLetRec bs bd -> goU (foldl (\a (Tuple _ e) -> goU a e) acc bs) bd
      GoBranch bs d -> goU (foldl (\a (Tuple c v) -> goU (goU a c) v) acc bs) d
      _ -> acc

  dropDead deadCandidates ss =
    let
      rawTexts = Array.mapMaybe
        (\u -> String.stripPrefix (Pattern "__RAW__:") u)
        (Set.toUnfoldable (collectUses ss) :: Array String)
      trulyDead = Set.filter (\v -> not (Array.any (rawMentionsWord v) rawTexts)) deadCandidates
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
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoReturn e -> GoReturn (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoIndex e i -> GoIndex (go e) (go i)
    GoSelector e f -> GoSelector (go e) f
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
    -- Do not descend into nested loops or closures
    other -> other
