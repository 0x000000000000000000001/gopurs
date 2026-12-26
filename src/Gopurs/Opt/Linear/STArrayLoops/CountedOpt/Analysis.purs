module Gopurs.Opt.Linear.STArrayLoops.CountedOpt.Analysis
  ( AffineIdx
  , InvIndexEntry
  , SafeIndexSite
  , StridedPlan
  , StridedSite
  , analyzeAffineIdx
  , analyzeInvariantIdx
  , analyzeStridedIdx
  , collectAffineAndInvSites
  , collectDefinedLabels
  , collectImmutableLocals
  , detectCountedIV
  , hoistInvariantIntMuls
  , matchFlatSafeNativeIndexPair
  , matchHoistedBoundsTop
  , matchSafeNativeIndex
  , mentionsVar
  , pruneUnusedLabels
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
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Walk (anyGoExprChild, containsIdent, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Linear.STArrayLoops.Common (LoopInfo)
import Gopurs.Opt.Linear.STArrayLoops.Int32Range (CountedIV, intLitOf, rawCouldMutateOrAddr)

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

type InvIndexEntry =
  { key :: Tuple String GoExpr
  , arrRoot :: String
  , invIdx :: GoExpr
  , site :: SafeIndexSite
  }

mentionsVar :: String -> GoExpr -> Boolean
mentionsVar target = go
  where
  go = case _ of
    GoVar v -> v == target
    GoRaw { text } -> containsIdent target text
    GoForRange h ss -> containsIdent target h || Array.any go ss
    GoMutate lhs e -> containsIdent target lhs || go e
    other -> anyGoExprChild go other

rawMentionsWord :: String -> String -> Boolean
rawMentionsWord = containsIdent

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
    GoFor lbl ss -> foldl go (if lbl == "" then acc else Set.insert lbl acc) ss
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

collectReferencedLabels :: Set String -> Array GoExpr -> Set String
collectReferencedLabels defined = foldl go Set.empty
  where
  definedArr = Array.fromFoldable defined
  go acc = case _ of
    GoContinue lbl -> Set.insert lbl acc
    GoFor _ ss -> foldl go acc ss
    GoForRange hdr ss ->
      let acc1 = foldl (\a l -> if rawMentionsWord l hdr then Set.insert l a else a) acc definedArr
      in foldl go acc1 ss
    GoBlock ss -> foldl go acc ss
    GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
    GoRaw { text } -> case parseLabelDecl text of
      Just _ -> acc
      Nothing ->
        let t = String.trim text
        in case String.stripPrefix (Pattern "goto ") t of
          Just lbl -> Set.insert (String.trim lbl) acc
          Nothing -> case String.stripPrefix (Pattern "continue ") t of
            Just lbl -> Set.insert (String.trim lbl) acc
            Nothing -> case String.stripPrefix (Pattern "break ") t of
              Just lbl -> Set.insert (String.trim lbl) acc
              Nothing ->
                foldl (\a l -> if rawMentionsWord l text then Set.insert l a else a) acc definedArr
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    other -> foldGoExprChildren go acc other

-- Remove standalone Go label declarations (`lbl:` / `lbl: ;`) that no longer
-- have any jump targeting them after branch folding or fast-path specialization.
pruneUnusedLabels :: Array GoExpr -> Array GoExpr
pruneUnusedLabels stmts =
  let
    defined = collectDefinedLabels (GoBlock stmts)
  in
    if Set.isEmpty defined then stmts
    else
      let
        referenced = collectReferencedLabels defined stmts
        dead = Set.difference defined referenced
      in
        if Set.isEmpty dead then stmts
        else dropDead dead stmts
  where
  dropDead dead = Array.concatMap case _ of
    GoRaw { text } | Just lbl <- parseLabelDecl text, Set.member lbl dead -> []
    GoBlock ss -> [ GoBlock (dropDead dead ss) ]
    GoIfElse c y n -> [ GoIfElse c (dropDead dead y) (dropDead dead n) ]
    GoFor lbl ss -> [ GoFor lbl (dropDead dead ss) ]
    GoForRange hdr ss -> [ GoForRange hdr (dropDead dead ss) ]
    other -> [ other ]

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
           || (not (containsIdent ivLoop t)
                && (String.stripPrefix (Pattern "_ = ") t /= Nothing
                      || not (rawCouldMutateOrAddr t && containsIdent iv t)))
    GoMutate lhs rhs | lhs == ivLoop -> not (mentionsVar ivLoop rhs)
    GoMutate lhs rhs -> not (containsIdent ivLoop lhs) && not (containsIdent iv lhs) && goExpr rhs
    GoBlock ss -> Array.all goTop ss
    GoIfElse c y n -> goExpr c && Array.all goTop y && Array.all goTop n
    -- Fail closed if nested loops or closures mention ivLoop
    GoFor _ ss -> not (Array.any (mentionsVar ivLoop) ss)
    GoForRange h ss -> not (containsIdent ivLoop h) && not (Array.any (mentionsVar ivLoop) ss)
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
      -- Do not descend into nested loops, closures, or local bindings
      GoFor _ _ -> acc
      GoForRange _ _ -> acc
      GoFuncBlock _ _ _ -> acc
      GoFuncLit _ _ _ _ -> acc
      GoIIFE _ _ _ -> acc
      GoLetRec _ _ -> acc
      other -> foldGoExprChildren collectPairs acc other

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
          -- Do not descend into nested loops, closures, or local bindings
          e@(GoFor _ _) -> e
          e@(GoForRange _ _) -> e
          e@(GoFuncBlock _ _ _) -> e
          e@(GoFuncLit _ _ _ _) -> e
          e@(GoIIFE _ _ _) -> e
          e@(GoLetRec _ _) -> e
          other -> mapGoExprChildren rep other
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
