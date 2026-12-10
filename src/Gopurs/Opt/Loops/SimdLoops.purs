module Gopurs.Opt.Loops.SimdLoops
  ( optimizeDecls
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
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Opt.Linear.SlabLoops as SlabLoops

-- | General SIMD loop vectorization pass for canonical counted native-slice loops.
-- |
-- | Runs after `STArrayLoops` (Pass 6C) and rewrites side-effect-free, unit-step
-- | counted `GoFor` loops whose bodies match exact bit-preserving vector kernels:
-- |   1. BLAS-1 DAXPY (`dst[i] = dst[i] + a * src[i]`) -> `AxpyFloat64`
-- |   2. 2D Euclidean nearest-neighbor argmin -> `ArgMinDistSq2DFloat64`
-- |   3. Exact wrapping int32 sum of `[]int64` -> `SumInt64Wrap32`
-- |   4. Elementwise wrapping add-const on `[]int64` -> `AddConstInt64Wrap32InPlace`
-- |
-- | Every rewrite emits a self-contained bounds guard and preserves the original
-- | loop in the `else` branch so semantics are 100% preserved even if called
-- | outside Pass 6C's fast guard or with arbitrary starting indices.

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls _ = map optimizeDecl

optimizeDecl :: GoDecl -> GoDecl
optimizeDecl = case _ of
  GoFunctionDecl fn -> GoFunctionDecl (fn { body = rewriteExpr fn.body })
  GoCachedValue b -> GoCachedValue (b { expression = rewriteExpr b.expression })
  GoInitDecl sym e -> GoInitDecl sym (rewriteExpr e)
  other -> other

rewriteExpr :: GoExpr -> GoExpr
rewriteExpr = go
  where
  go = case _ of
    GoBlock ss -> GoBlock (Array.concatMap rewriteStmt ss)
    GoIfElse c y n -> GoIfElse (go c) (Array.concatMap rewriteStmt y) (Array.concatMap rewriteStmt n)
    GoFor lbl ss ->
      let ss' = Array.concatMap rewriteStmt ss
      in case tryVectorizeFor lbl ss' of
        Just replacement -> GoBlock replacement
        Nothing -> GoFor lbl ss'
    GoForRange h ss -> GoForRange h (Array.concatMap rewriteStmt ss)
    GoFuncBlock ps ss rt -> GoFuncBlock ps (Array.concatMap rewriteStmt ss) rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps (Array.concatMap rewriteStmt ss) (go ret) rt
    GoCall fn args -> GoCall (go fn) (map go args)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    other -> other

rewriteStmt :: GoExpr -> Array GoExpr
rewriteStmt = case _ of
  GoFor lbl ss ->
    let ss' = Array.concatMap rewriteStmt ss
    in case tryVectorizeFor lbl ss' of
      Just replacement -> replacement
      Nothing -> [ GoFor lbl ss' ]
  other -> [ rewriteExpr other ]

type LoopHeader =
  { iterToLoop :: Map String String
  , iterTypes :: Map String String
  , loopVars :: Set String
  }

type LoopStructure =
  { header :: LoopHeader
  , iv :: String
  , ivLoop :: String
  , limitVar :: String
  , limitExpr :: GoExpr
  , inclusive :: Boolean
  , exitStmts :: Array GoExpr
  , bodyStmts :: Array GoExpr
  }

isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  let n = String.length s
  in n > 0 && not (String.contains (Pattern " ") s)
       && not (String.contains (Pattern ".") s)
       && not (String.contains (Pattern "[") s)
       && not (String.contains (Pattern "(") s)
       && not (String.contains (Pattern ")") s)

parseHeaderVar :: GoExpr -> Maybe { iterVar :: String, tyText :: String, loopVar :: String }
parseHeaderVar = case _ of
  GoRaw { text } -> do
    rest <- String.stripPrefix (Pattern "var ") (String.trim text)
    case String.split (Pattern " = ") rest of
      [ lhsPart, rhsPart ] -> do
        let loopVar = String.trim rhsPart
        spIdx <- String.indexOf (Pattern " ") (String.trim lhsPart)
        let iterVar = String.take spIdx (String.trim lhsPart)
        let tyText = String.trim (String.drop (spIdx + 1) (String.trim lhsPart))
        if isSimpleIdent iterVar && isSimpleIdent loopVar && tyText /= "" then
          Just { iterVar, tyText, loopVar }
        else Nothing
      _ -> Nothing
  _ -> Nothing

flattenBlocks :: Array GoExpr -> Array GoExpr
flattenBlocks = Array.concatMap go
  where
  go = case _ of
    GoBlock ss -> flattenBlocks ss
    GoRaw { text } | String.trim text == "{" || String.trim text == "}" -> []
    other -> [ other ]

isLoopPreambleNoise :: GoExpr -> Boolean
isLoopPreambleNoise = case _ of
  GoRaw { text } ->
    let t = String.trim text
    in String.stripPrefix (Pattern "_ = ") t /= Nothing
         || (String.stripPrefix (Pattern "if false { continue ") t /= Nothing)
  GoIfElse (GoRaw { text }) [ GoContinue _ ] [] | String.trim text == "false" -> true
  _ -> false

parseLoopStructure :: String -> Array GoExpr -> Maybe LoopStructure
parseLoopStructure label stmts
  | not (SlabLoops.hasContinue label stmts) = Nothing
  | otherwise =
      let
        flat = flattenBlocks stmts
        splitHeader idx acc = case Array.index flat idx of
          Nothing -> Tuple acc []
          Just s -> case parseHeaderVar s of
            Just h -> splitHeader (idx + 1) (Array.snoc acc h)
            Nothing ->
              if isLoopPreambleNoise s then splitHeader (idx + 1) acc
              else Tuple acc (Array.drop idx flat)
        Tuple headers rest = splitHeader 0 []
        iterToLoop = Map.fromFoldable (map (\h -> Tuple h.iterVar h.loopVar) headers)
        iterTypes = Map.fromFoldable (map (\h -> Tuple h.iterVar h.tyText) headers)
        loopVars = Set.fromFoldable (map _.loopVar headers)
        header = { iterToLoop, iterTypes, loopVars }
      in case Array.uncons rest of
        Just { head: GoIfElse (GoBinOp op (GoVar iv) (GoVar limVar)) exitStmts [], tail: bodyStmts }
          | op == ">=" || op == ">" -> do
              ivLoop <- Map.lookup iv iterToLoop
              if Map.lookup iv iterTypes /= Just "int64" then Nothing
              else if Map.member limVar iterToLoop && Map.lookup limVar iterTypes /= Just "int64" then Nothing
              else
                let
                  inclusive = op == ">"
                  limLoop = fromMaybe limVar (Map.lookup limVar iterToLoop)
                  limitExpr = if inclusive then GoBinOp "+" (GoVar limLoop) (GoInt 1) else GoVar limLoop
                in
                  if limLoop == ivLoop || not (exitTerminates exitStmts) then Nothing
                  else Just { header, iv, ivLoop, limitVar: limVar, limitExpr, inclusive, exitStmts, bodyStmts }
        _ -> Nothing
  where
  exitTerminates ss = case Array.last (flattenBlocks ss) of
    Just (GoReturn _) -> true
    Just (GoRaw { text }) -> String.stripPrefix (Pattern "goto ") (String.trim text) /= Nothing
    _ -> false

-- Check whether an expression is an increment `iv + 1` or `r.IntAdd(iv, 1)`.
isIvInc :: String -> GoExpr -> Boolean
isIvInc iv = case _ of
  GoBinOp "+" (GoVar v) (GoInt 1) -> v == iv
  GoBinOp "+" (GoVar v) (GoCall (GoVar "int64") [ GoInt 1 ]) -> v == iv
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar v, GoInt 1 ] -> v == iv
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar v, GoCall (GoVar "int64") [ GoInt 1 ] ] -> v == iv
  _ -> false

-- Parse `slice[idx]` from GoIndex or GoRaw.
parseSliceIndex :: GoExpr -> Maybe { slice :: String, idx :: String }
parseSliceIndex = case _ of
  GoIndex (GoVar sl) (GoVar idx) | isSimpleIdent sl && isSimpleIdent idx -> Just { slice: sl, idx }
  GoRaw { text } -> do
    let t = String.trim text
    openIdx <- String.indexOf (Pattern "[") t
    closeIdx <- String.lastIndexOf (Pattern "]") t
    if closeIdx /= String.length t - 1 then Nothing
    else do
      let sl = String.trim (String.take openIdx t)
      let idx = String.trim (String.take (closeIdx - openIdx - 1) (String.drop (openIdx + 1) t))
      let slUnwrapped = fromMaybe sl (String.stripPrefix (Pattern "(") sl >>= String.stripSuffix (Pattern ")"))
      if isSimpleIdent slUnwrapped && isSimpleIdent idx then
        Just { slice: slUnwrapped, idx }
      else Nothing
  _ -> Nothing

-- Extract pure straight-line local bindings + slice writes + tail mutations before `continue label`.
type LinearBody =
  { bindings :: Map String GoExpr
  , varTypes :: Map String String
  , sliceWrites :: Array { slice :: String, idx :: String, rhs :: GoExpr }
  , tailMutates :: Map String GoExpr
  }

analyzeLinearBody :: String -> LoopHeader -> Array GoExpr -> Maybe LinearBody
analyzeLinearBody label header stmts =
  go 0 { bindings: Map.empty, varTypes: header.iterTypes, sliceWrites: [], tailMutates: Map.empty, done: false }
  where
  flat = flattenBlocks stmts
  isNoopUnit = case _ of
    GoCall (GoRef (SymbolReference sym)) [] -> sym.name == "Get_Data_Unit_unit"
    GoRaw { text } -> String.trim text == "true" || String.trim text == "false"
    _ -> false

  go idx st
    | st.done = Just { bindings: st.bindings, varTypes: st.varTypes, sliceWrites: st.sliceWrites, tailMutates: st.tailMutates }
    | otherwise = case Array.index flat idx of
        Nothing -> Nothing
        Just stmt -> case stmt of
          GoContinue lbl | lbl == label ->
            Just { bindings: st.bindings, varTypes: st.varTypes, sliceWrites: st.sliceWrites, tailMutates: st.tailMutates }
          GoRaw { text } | String.trim text == ("continue " <> label) ->
            Just { bindings: st.bindings, varTypes: st.varTypes, sliceWrites: st.sliceWrites, tailMutates: st.tailMutates }
          GoRaw { text } ->
            let t = String.trim text
            in if String.stripPrefix (Pattern "_ = ") t /= Nothing then go (idx + 1) st
               else case String.stripPrefix (Pattern "var ") t of
                 Just rest ->
                   case String.split (Pattern " ") (String.trim rest) of
                     [ v, ty ] | isSimpleIdent v ->
                       go (idx + 1) (st { varTypes = Map.insert v ty st.varTypes })
                     _ -> Nothing
                 Nothing -> Nothing
          GoAssign v rhs | isSimpleIdent v ->
            if isNoopUnit rhs then go (idx + 1) st
            else if Map.member v st.bindings || Set.member v header.loopVars then Nothing
            else go (idx + 1) (st { bindings = Map.insert v rhs st.bindings })
          GoMutate lhs rhs ->
            if Set.member lhs header.loopVars then
              if Map.member lhs st.tailMutates then Nothing
              else go (idx + 1) (st { tailMutates = Map.insert lhs rhs st.tailMutates })
            else if isSimpleIdent lhs then
              if isNoopUnit rhs then go (idx + 1) st
              else if Map.member lhs st.bindings then Nothing
              else go (idx + 1) (st { bindings = Map.insert lhs rhs st.bindings })
            else case parseSliceIndex (rawGo lhs) of
              Just sw ->
                go (idx + 1) (st { sliceWrites = Array.snoc st.sliceWrites { slice: sw.slice, idx: sw.idx, rhs } })
              Nothing -> Nothing
          _ -> Nothing

-- Resolve a local expression through straight-line bindings (including Maybe struct V0).
resolveExpr :: Map String GoExpr -> Int -> GoExpr -> GoExpr
resolveExpr bindings depth expr
  | depth > 12 = expr
  | otherwise = case expr of
      GoVar v -> case Map.lookup v bindings of
        Just rhs -> resolveExpr bindings (depth + 1) rhs
        Nothing -> GoVar v
      GoSelector (GoVar v) "V0" -> resolveMaybeV0 v expr
      GoStructAccess (GoVar v) "V0" -> resolveMaybeV0 v expr
      GoConstructorAccess (GoVar v) _ _ 0 _ -> resolveMaybeV0 v expr
      GoBinOp op l r -> GoBinOp op (resolveExpr bindings (depth + 1) l) (resolveExpr bindings (depth + 1) r)
      GoPrefixOp op e -> GoPrefixOp op (resolveExpr bindings (depth + 1) e)
      GoCall fn args -> GoCall fn (map (resolveExpr bindings (depth + 1)) args)
      GoIndex a i -> GoIndex (resolveExpr bindings (depth + 1) a) (resolveExpr bindings (depth + 1) i)
      other -> other
  where
  resolveMaybeV0 v fallback = goV0 depth v
    where
    goV0 d cur
      | d > 12 = fallback
      | otherwise = case Map.lookup cur bindings of
          Just (GoStructValue "Data.Maybe.Maybe" _ [ inner, GoRaw { text: "true" } ]) ->
            resolveExpr bindings (d + 1) inner
          Just (GoVar u) ->
            goV0 (d + 1) u
          _ -> fallback

-- Check that every loop variable NOT in `allowedMutated` is preserved (`x_loop = x`).
otherLoopVarsInvariant :: LoopHeader -> Set String -> Map String GoExpr -> Boolean
otherLoopVarsInvariant header allowedMutated tailMutates =
  Array.all checkOne (Map.toUnfoldable header.iterToLoop :: Array (Tuple String String))
  where
  checkOne (Tuple iterV loopV)
    | Set.member loopV allowedMutated = true
    | otherwise = case Map.lookup loopV tailMutates of
        Just (GoVar v) -> v == iterV
        Nothing -> true
        _ -> false

-- Check that an expression does not mention any variable in `forbidden`.
exprFreeOf :: Set String -> GoExpr -> Boolean
exprFreeOf forbidden = go
  where
  go = case _ of
    GoVar v -> not (Set.member v forbidden)
    GoBinOp _ l r -> go l && go r
    GoPrefixOp _ e -> go e
    GoCall fn args -> go fn && Array.all go args
    GoSelector e _ -> go e
    GoStructAccess e _ -> go e
    GoIndex a i -> go a && go i
    GoRaw { text } -> not (Array.any (\v -> String.contains (Pattern v) text) (Set.toUnfoldable forbidden :: Array String))
    GoInt _ -> true
    GoString _ -> true
    _ -> false

-- Substitute loop header iterVars with their *_loop vars (or custom overrides) in exitStmts / pre-loop exprs.
substVars :: Map String GoExpr -> GoExpr -> GoExpr
substVars env = go
  where
  go = case _ of
    GoVar v -> fromMaybe (GoVar v) (Map.lookup v env)
    GoBlock ss -> GoBlock (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoIndex a i -> GoIndex (go a) (go i)
    GoSelector e f -> GoSelector (go e) f
    GoStructAccess e f -> GoStructAccess (go e) f
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRaw r -> GoRaw r
    other -> other

exitUsesOnly :: Set String -> Array GoExpr -> Boolean
exitUsesOnly allowed = Array.all go
  where
  go = case _ of
    GoVar v -> Set.member v allowed
    GoBlock ss -> Array.all go ss
    GoReturn e -> go e
    GoMutate lhs rhs -> isSimpleIdent lhs && go rhs
    GoCall (GoRef _) [] -> true
    GoCall (GoSelector (GoVar "gopurs_runtime") _) args -> Array.all go args
    GoRaw { text } -> String.stripPrefix (Pattern "goto ") (String.trim text) /= Nothing
    GoInt _ -> true
    _ -> false

headerToLoopEnv :: LoopHeader -> Map String GoExpr
headerToLoopEnv header = Map.mapMaybe (\lp -> Just (GoVar lp)) header.iterToLoop

sliceRangeExpr :: String -> String -> GoExpr -> GoExpr
sliceRangeExpr sl loVar hiExpr =
  case hiExpr of
    GoVar hiV -> rawGo (sl <> "[" <> loVar <> " : " <> hiV <> "]")
    GoBinOp "+" (GoVar hiV) (GoInt 1) -> rawGo (sl <> "[" <> loVar <> " : " <> hiV <> "+1]")
    _ -> rawGo (sl <> "[" <> loVar <> ":]")

hiExprText :: GoExpr -> String
hiExprText = case _ of
  GoVar hiV -> hiV
  GoBinOp "+" (GoVar hiV) (GoInt 1) -> "(" <> hiV <> " + 1)"
  _ -> "0"

tryVectorizeFor :: String -> Array GoExpr -> Maybe (Array GoExpr)
tryVectorizeFor label stmts = do
  ls <- parseLoopStructure label stmts
  case tryAxpy label ls stmts of
    Just res -> Just res
    Nothing -> case tryArgMin2D label ls stmts of
      Just res -> Just res
      Nothing -> case trySumInt64Wrap32 label ls stmts of
        Just res -> Just res
        Nothing -> tryAddConstInt64Wrap32 label ls stmts

-- ---- Pattern 1: BLAS-1 DAXPY (`dst[i] = dst[i] + a * src[i]`) ----
tryAxpy :: String -> LoopStructure -> Array GoExpr -> Maybe (Array GoExpr)
tryAxpy label ls origStmts = do
  lb <- analyzeLinearBody label ls.header ls.bodyStmts
  -- Must increment iv by 1 and leave all other loop vars invariant
  ivMut <- Map.lookup ls.ivLoop lb.tailMutates
  if not (isIvInc ls.iv ivMut) || not (otherLoopVarsInvariant ls.header (Set.singleton ls.ivLoop) lb.tailMutates) then
    Nothing
  else case lb.sliceWrites of
    [ sw ] | sw.idx == ls.iv -> do
      let
        resolved = resolveExpr lb.bindings 0 sw.rhs
      { srcSlice, scalarExpr } <- matchAxpyExpr ls.iv sw.slice resolved
      -- Verify float64 element type (via written var OR scalar factor)
      let
        isFloatVar v = Map.lookup v lb.varTypes == Just "float64"
          || case Map.lookup v lb.bindings of
               Just (GoVar u) -> Map.lookup u lb.varTypes == Just "float64"
               _ -> false
        isFloatWrite =
          (case sw.rhs of
            GoVar v -> isFloatVar v
            _ -> false)
          || (case scalarExpr of
            GoVar v -> isFloatVar v
            _ -> false)
      if not isFloatWrite then Nothing
      else do
        -- Ensure scalarExpr does not depend on iv or any local-only var
        let forbidden = Set.union (Set.singleton ls.iv) (Set.fromFoldable (Map.keys lb.bindings))
        if not (exprFreeOf forbidden scalarExpr) then Nothing
        else if not (exitUsesOnly (Set.delete ls.iv (Set.fromFoldable (Map.keys ls.header.iterToLoop))) ls.exitStmts) then Nothing
        else
          let
            env = headerToLoopEnv ls.header
            aInit = substVars env scalarExpr
            hiText = hiExprText ls.limitExpr
            guardText = ls.ivLoop <> " >= 0 && " <> ls.ivLoop <> " <= " <> hiText
              <> " && " <> hiText <> " <= int64(len(" <> sw.slice <> "))"
              <> " && " <> hiText <> " <= int64(len(" <> srcSlice <> "))"
            callStmt = GoCall (GoSelector (GoVar "gopurs_runtime") "AxpyFloat64")
              [ sliceRangeExpr sw.slice ls.ivLoop ls.limitExpr
              , sliceRangeExpr srcSlice ls.ivLoop ls.limitExpr
              , aInit
              ]
            fastStmts =
              [ GoIfElse (rawGo (ls.ivLoop <> " < " <> hiText)) [ callStmt ] [] ]
                <> map (substVars env) ls.exitStmts
          in
            Just [ GoIfElse (rawGo guardText) fastStmts [ GoFor label origStmts ] ]
    _ -> Nothing

matchAxpyExpr :: String -> String -> GoExpr -> Maybe { srcSlice :: String, scalarExpr :: GoExpr }
matchAxpyExpr iv dstSlice = case _ of
  GoBinOp "+" l r ->
    if isSliceAt dstSlice iv l then matchMulSrc r
    else if isSliceAt dstSlice iv r then matchMulSrc l
    else Nothing
  _ -> Nothing
  where
  isSliceAt sl idx e = case parseSliceIndex e of
    Just si -> si.slice == sl && si.idx == idx
    Nothing -> false

  matchMulSrc = case _ of
    GoBinOp "*" a b ->
      case parseSliceIndex a of
        Just si | si.idx == iv -> Just { srcSlice: si.slice, scalarExpr: b }
        _ -> case parseSliceIndex b of
          Just si | si.idx == iv -> Just { srcSlice: si.slice, scalarExpr: a }
          _ -> Nothing
    _ -> Nothing

-- ---- Pattern 2: 2D Euclidean Nearest-Neighbor ArgMin (`ArgMinDistSq2DFloat64`) ----
tryArgMin2D :: String -> LoopStructure -> Array GoExpr -> Maybe (Array GoExpr)
tryArgMin2D label ls origStmts =
  let
    flat = flattenBlocks ls.bodyStmts
    -- Split straight-line prefix before final `if (d < bestD) { ... continue } { ... continue }`
    splitBranch idx acc = case Array.index flat idx of
      Nothing -> Nothing
      Just (GoIfElse cond yes no) ->
        let restAfter = Array.drop (idx + 1) flat
        in case no, restAfter of
          [], [ GoBlock altStmts ] -> Just { prefix: acc, cond, yes, no: altStmts }
          [], altStmts | not (Array.null altStmts) -> Just { prefix: acc, cond, yes, no: altStmts }
          _, [] -> Just { prefix: acc, cond, yes, no }
          _, _ -> Nothing
      Just stmt -> splitBranch (idx + 1) (Array.snoc acc stmt)
  in do
    br <- splitBranch 0 []
    -- Parse bindings from prefix
    pref <- parsePrefixBindings ls.header br.prefix
    -- Match condition `d < bestD`
    Tuple dExpr bestDVar <- case br.cond of
      GoBinOp "<" l (GoVar bd) -> Just (Tuple l bd)
      _ -> Nothing
    bestDLoop <- Map.lookup bestDVar ls.header.iterToLoop
    if Map.lookup bestDVar ls.header.iterTypes /= Just "float64" then Nothing
    else do
      -- Parse both continue branches
      yesMuts <- parseTailContinue label ls.header br.yes
      noMuts <- parseTailContinue label ls.header br.no
      -- Verify iv increments in both branches
      yesIv <- Map.lookup ls.ivLoop yesMuts
      noIv <- Map.lookup ls.ivLoop noMuts
      if not (isIvInc ls.iv yesIv && isIvInc ls.iv noIv) then Nothing
      else do
        -- Find the single bestC variable updated to `iv` in yes-branch and unchanged in no-branch
        let
          bestCCands = Array.mapMaybe
            (\(Tuple iterV loopV) ->
              if loopV == ls.ivLoop || loopV == bestDLoop then Nothing
              else case Map.lookup loopV yesMuts, Map.lookup loopV noMuts of
                Just (GoVar yv), Just (GoVar nv) | yv == ls.iv && nv == iterV -> Just (Tuple iterV loopV)
                _, _ -> Nothing)
            (Map.toUnfoldable ls.header.iterToLoop :: Array (Tuple String String))
        Tuple bestCVar bestCLoop <- case bestCCands of
          [ pair ] -> Just pair
          _ -> Nothing
        -- Verify bestD updates to dExpr in yes-branch and stays bestD in no-branch
        let yesD = Map.lookup bestDLoop yesMuts
        let noD = Map.lookup bestDLoop noMuts
        let yesDOk = case yesD of
              Just e -> e == dExpr
              Nothing -> false
        let noDOk = case noD of
              Just (GoVar v) -> v == bestDVar
              Nothing -> true
              _ -> false
        let allowed = Set.fromFoldable [ ls.ivLoop, bestCLoop, bestDLoop ]
        if not yesDOk || not noDOk
          || not (otherLoopVarsInvariant ls.header allowed yesMuts)
          || not (otherLoopVarsInvariant ls.header allowed noMuts)
        then Nothing
        else do
          -- Resolve dExpr and match `(px - cx[iv])^2 + (py - cy[iv])^2`
          let resolvedD = resolveExpr pref.bindings 0 dExpr
          { pxVar, pyVar, cxSlice, cySlice } <- matchDistSq2D ls.iv ls.header.iterTypes resolvedD
          pxLoop <- Map.lookup pxVar ls.header.iterToLoop
          pyLoop <- Map.lookup pyVar ls.header.iterToLoop
          -- Exit must ONLY depend on bestC (NOT bestD or iv)
          if not (exitUsesOnly (Set.singleton bestCVar) ls.exitStmts) then Nothing
          else
            let
              hiText = hiExprText ls.limitExpr
              guardText = ls.ivLoop <> " >= 0 && " <> ls.ivLoop <> " <= " <> hiText
                <> " && " <> hiText <> " <= int64(len(" <> cxSlice <> "))"
                <> " && " <> hiText <> " <= int64(len(" <> cySlice <> "))"
              resVar = "__simd_argmin_" <> label
              callExpr = GoCall (GoSelector (GoVar "gopurs_runtime") "ArgMinDistSq2DFloat64")
                [ GoVar pxLoop
                , GoVar pyLoop
                , sliceRangeExpr cxSlice ls.ivLoop ls.limitExpr
                , sliceRangeExpr cySlice ls.ivLoop ls.limitExpr
                , GoCall (GoVar "int64") [ GoInt (-1) ]
                , GoVar bestDLoop
                ]
              updateBlock =
                [ GoAssign resVar callExpr
                , GoIfElse (GoBinOp ">=" (GoVar resVar) (GoInt 0))
                    [ GoMutate bestCLoop (GoBinOp "+" (GoVar ls.ivLoop) (GoVar resVar)) ]
                    []
                ]
              env = Map.singleton bestCVar (GoVar bestCLoop)
              fastStmts =
                [ GoIfElse (rawGo (ls.ivLoop <> " < " <> hiText)) updateBlock [] ]
                  <> map (substVars env) ls.exitStmts
            in
              Just [ GoIfElse (rawGo guardText) fastStmts [ GoFor label origStmts ] ]

parsePrefixBindings :: LoopHeader -> Array GoExpr -> Maybe { bindings :: Map String GoExpr }
parsePrefixBindings header = foldl step (Just { bindings: Map.empty })
  where
  step Nothing _ = Nothing
  step (Just st) stmt = case stmt of
    GoRaw { text } ->
      let t = String.trim text
      in if String.stripPrefix (Pattern "_ = ") t /= Nothing || String.stripPrefix (Pattern "var ") t /= Nothing then
           Just st
         else Nothing
    GoAssign v rhs | isSimpleIdent v && not (Set.member v header.loopVars) && not (Map.member v st.bindings) ->
      Just (st { bindings = Map.insert v rhs st.bindings })
    GoMutate lhs rhs | isSimpleIdent lhs && not (Set.member lhs header.loopVars) && not (Map.member lhs st.bindings) ->
      Just (st { bindings = Map.insert lhs rhs st.bindings })
    _ -> Nothing

parseTailContinue :: String -> LoopHeader -> Array GoExpr -> Maybe (Map String GoExpr)
parseTailContinue label header stmts = go 0 Map.empty
  where
  flat = flattenBlocks stmts
  go idx acc = case Array.index flat idx of
    Nothing -> Nothing
    Just (GoContinue lbl) | lbl == label -> Just acc
    Just (GoRaw { text }) | String.trim text == ("continue " <> label) -> Just acc
    Just (GoMutate lhs rhs) | Set.member lhs header.loopVars && not (Map.member lhs acc) ->
      go (idx + 1) (Map.insert lhs rhs acc)
    _ -> Nothing

matchDistSq2D
  :: String
  -> Map String String
  -> GoExpr
  -> Maybe { pxVar :: String, pyVar :: String, cxSlice :: String, cySlice :: String }
matchDistSq2D iv iterTypes = case _ of
  GoBinOp "+" t1 t2 -> do
    Tuple p1 s1 <- matchSqDiff t1
    Tuple p2 s2 <- matchSqDiff t2
    if p1 /= p2 && Map.lookup p1 iterTypes == Just "float64" && Map.lookup p2 iterTypes == Just "float64" then
      Just { pxVar: p1, pyVar: p2, cxSlice: s1, cySlice: s2 }
    else Nothing
  _ -> Nothing
  where
  matchSqDiff = case _ of
    GoBinOp "*" a b | a == b -> matchDiff a
    _ -> Nothing
  matchDiff = case _ of
    GoBinOp "-" (GoVar p) r -> case parseSliceIndex r of
      Just si | si.idx == iv -> Just (Tuple p si.slice)
      _ -> Nothing
    GoBinOp "-" l (GoVar p) -> case parseSliceIndex l of
      Just si | si.idx == iv -> Just (Tuple p si.slice)
      _ -> Nothing
    _ -> Nothing

-- ---- Pattern 3: Exact Wrapping Int64 Sum (`SumInt64Wrap32`) ----
trySumInt64Wrap32 :: String -> LoopStructure -> Array GoExpr -> Maybe (Array GoExpr)
trySumInt64Wrap32 label ls origStmts = do
  lb <- analyzeLinearBody label ls.header ls.bodyStmts
  if not (Array.null lb.sliceWrites) then Nothing
  else do
    ivMut <- Map.lookup ls.ivLoop lb.tailMutates
    if not (isIvInc ls.iv ivMut) then Nothing
    else do
      -- Find the single mutated int64 accumulator
      let
        mutCands = Array.mapMaybe
          (\(Tuple iterV loopV) ->
            if loopV == ls.ivLoop then Nothing
            else case Map.lookup loopV lb.tailMutates of
              Just (GoVar v) | v == iterV -> Nothing
              Just rhs -> Just { iterV, loopV, rhs }
              Nothing -> Nothing)
          (Map.toUnfoldable ls.header.iterToLoop :: Array (Tuple String String))
      accInfo <- case mutCands of
        [ one ] | Map.lookup one.iterV ls.header.iterTypes == Just "int64" -> Just one
        _ -> Nothing
      let allowed = Set.fromFoldable [ ls.ivLoop, accInfo.loopV ]
      if not (otherLoopVarsInvariant ls.header allowed lb.tailMutates) then Nothing
      else do
        let resolved = resolveExpr lb.bindings 0 accInfo.rhs
        { sl, is32 } <- matchWrapAddSlice accInfo.iterV ls.iv resolved
        -- Verify element type read from slice is int64
        let isIntSlice = Array.any (\ty -> ty == "int64") (Array.fromFoldable (Map.values lb.varTypes))
        if not isIntSlice then Nothing
        else if not (exitUsesOnly (Set.delete ls.iv (Set.fromFoldable (Map.keys ls.header.iterToLoop))) ls.exitStmts) then Nothing
        else
          let
            env = headerToLoopEnv ls.header
            hiText = hiExprText ls.limitExpr
            guardText = ls.ivLoop <> " >= 0 && " <> ls.ivLoop <> " <= " <> hiText
              <> " && " <> hiText <> " <= int64(len(" <> sl <> "))"
            sumCall =
              if is32 then
                GoCall (GoVar "int64")
                  [ GoCall (GoSelector (GoVar "gopurs_runtime") "SumInt32")
                      [ sliceRangeExpr sl ls.ivLoop ls.limitExpr ]
                  ]
              else
                GoCall (GoSelector (GoVar "gopurs_runtime") "SumInt64Wrap32")
                  [ sliceRangeExpr sl ls.ivLoop ls.limitExpr ]
            updStmt = GoMutate accInfo.loopV
              (GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar accInfo.loopV, sumCall ])
            fastStmts =
              [ GoIfElse (rawGo (ls.ivLoop <> " < " <> hiText)) [ updStmt ] [] ]
                <> map (substVars env) ls.exitStmts
          in
            Just [ GoIfElse (rawGo guardText) fastStmts [ GoFor label origStmts ] ]

matchWrapAddSlice :: String -> String -> GoExpr -> Maybe { sl :: String, is32 :: Boolean }
matchWrapAddSlice accVar iv = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ a, b ] -> checkPair a b
  GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "+" a b ] ] -> checkPair a b
  _ -> Nothing
  where
  parseMaybeInt32Read = case _ of
    GoCall (GoVar "int64") [ inner ] -> map (\si -> { sl: si.slice, idx: si.idx, is32: true }) (parseSliceIndex inner)
    GoRaw { text } ->
      case String.stripPrefix (Pattern "int64(") (String.trim text) >>= String.stripSuffix (Pattern ")") of
        Just inner -> map (\si -> { sl: si.slice, idx: si.idx, is32: true }) (parseSliceIndex (rawGo inner))
        Nothing -> map (\si -> { sl: si.slice, idx: si.idx, is32: false }) (parseSliceIndex (rawGo text))
    e -> map (\si -> { sl: si.slice, idx: si.idx, is32: false }) (parseSliceIndex e)

  checkPair a b = case a, parseMaybeInt32Read b of
    GoVar v, Just si | v == accVar && si.idx == iv -> Just { sl: si.sl, is32: si.is32 }
    _, _ -> case parseMaybeInt32Read a, b of
      Just si, GoVar v | v == accVar && si.idx == iv -> Just { sl: si.sl, is32: si.is32 }
      _, _ -> Nothing

-- ---- Pattern 4: Elementwise Wrapping Add-Const (`AddConstInt64Wrap32InPlace` / `AddConstInt32InPlace`) ----
tryAddConstInt64Wrap32 :: String -> LoopStructure -> Array GoExpr -> Maybe (Array GoExpr)
tryAddConstInt64Wrap32 label ls origStmts = do
  lb <- analyzeLinearBody label ls.header ls.bodyStmts
  ivMut <- Map.lookup ls.ivLoop lb.tailMutates
  if not (isIvInc ls.iv ivMut) || not (otherLoopVarsInvariant ls.header (Set.singleton ls.ivLoop) lb.tailMutates) then
    Nothing
  else case lb.sliceWrites of
    [ sw ] | sw.idx == ls.iv -> do
      let
        Tuple is32 rhsUnwrapped = case sw.rhs of
          GoCall (GoVar "int32") [ inner ] -> Tuple true (resolveExpr lb.bindings 0 inner)
          other -> Tuple false (resolveExpr lb.bindings 0 other)
      deltaExpr <- matchWrapAddConst is32 sw.slice ls.iv rhsUnwrapped
      let forbidden = Set.union (Set.singleton ls.iv) (Set.fromFoldable (Map.keys lb.bindings))
      if not (exprFreeOf forbidden deltaExpr) then Nothing
      else if not (exitUsesOnly (Set.delete ls.iv (Set.fromFoldable (Map.keys ls.header.iterToLoop))) ls.exitStmts) then Nothing
      else
        let
          env = headerToLoopEnv ls.header
          dInit = substVars env deltaExpr
          hiText = hiExprText ls.limitExpr
          guardText = ls.ivLoop <> " >= 0 && " <> ls.ivLoop <> " <= " <> hiText
            <> " && " <> hiText <> " <= int64(len(" <> sw.slice <> "))"
          callStmt =
            if is32 then
              GoCall (GoSelector (GoVar "gopurs_runtime") "AddConstInt32InPlace")
                [ sliceRangeExpr sw.slice ls.ivLoop ls.limitExpr
                , GoCall (GoVar "int32") [ dInit ]
                ]
            else
              GoCall (GoSelector (GoVar "gopurs_runtime") "AddConstInt64Wrap32InPlace")
                [ sliceRangeExpr sw.slice ls.ivLoop ls.limitExpr
                , dInit
                ]
          fastStmts =
            [ GoIfElse (rawGo (ls.ivLoop <> " < " <> hiText)) [ callStmt ] [] ]
              <> map (substVars env) ls.exitStmts
        in
          Just [ GoIfElse (rawGo guardText) fastStmts [ GoFor label origStmts ] ]
    _ -> Nothing

matchWrapAddConst :: Boolean -> String -> String -> GoExpr -> Maybe GoExpr
matchWrapAddConst is32 sl iv = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ a, b ] -> checkPair a b
  GoCall (GoVar "int64") [ GoCall (GoVar "int32") [ GoBinOp "+" a b ] ] -> checkPair a b
  _ -> Nothing
  where
  isSl e =
    if is32 then case e of
      GoCall (GoVar "int64") [ inner ] -> case parseSliceIndex inner of
        Just si -> si.slice == sl && si.idx == iv
        Nothing -> false
      GoRaw { text } ->
        case String.stripPrefix (Pattern "int64(") (String.trim text) >>= String.stripSuffix (Pattern ")") of
          Just inner -> case parseSliceIndex (rawGo inner) of
            Just si -> si.slice == sl && si.idx == iv
            Nothing -> false
          Nothing -> false
      _ -> false
    else case parseSliceIndex e of
      Just si -> si.slice == sl && si.idx == iv
      Nothing -> false
  checkPair a b
    | isSl a = Just b
    | isSl b = Just a
    | otherwise = Nothing
