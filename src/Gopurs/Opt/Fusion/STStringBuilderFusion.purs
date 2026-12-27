-- | General STArray String + String.joinWith -> StringBuilder fusion pass.
-- |
-- | 1. Interprocedural greatest-fixpoint analysis over module-local functions
-- |    identifies parameters `out` (`TypeValue`) that are ONLY used by discarded
-- |    string pushes (`STArrayPushStringFast` / `STArrayPushString` / boxed
-- |    `STArrayPush*` with `Str`) and/or forwarded to push-only helpers.
-- |    Supports both return-preserving helpers (`ModeKeepReturn`) and
-- |    int64-push-length-returning helpers (`ModeDiscardReturn`) whose callers
-- |    discard the returned length.
-- | 2. Intraprocedural control-flow-sensitive analysis finds local
-- |    `buf := gopurs_runtime.STArrayNew()` buffers that never escape, are only
-- |    mutated via string pushes and proven push-only helpers before freezing,
-- |    and whose `STArrayUnsafeFreeze` / `STArrayFreeze` is only consumed by
-- |    `joinWith` with a constant separator (and optional emptiness checks).
-- | 3. Lowers each eligible `buf` directly to `var buf__sb gopurs_runtime.StringBuilder`,
-- |    streams pushed expressions (`ConcatString*`, `ShowIntImpl`, `ShowNumberImpl`,
-- |    single ASCII bytes, strings) directly into `buf__sb`, synthesizes demanded
-- |    `ExecSb*` helper companions accepting `*gopurs_runtime.StringBuilder`, and
-- |    replaces `joinWith` with zero-copy `buf__sb.Finish()`.
module Gopurs.Opt.Fusion.STStringBuilderFusion
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Char as Char
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Ast.Walk (anyGoExprChild, containsIdent, exprMentionsIdent, flattenBlocks, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)

data RetMode
  = ModeKeepReturn
  | ModeDiscardReturn

derive instance eqRetMode :: Eq RetMode
derive instance ordRetMode :: Ord RetMode

data HelperFlavor
  = FlavorPlain
  | FlavorHas
  | FlavorSep

derive instance eqHelperFlavor :: Eq HelperFlavor
derive instance ordHelperFlavor :: Ord HelperFlavor

type HelperKey =
  { fnName :: String
  , paramIdx :: Int
  , mode :: RetMode
  }

type HelperDemand =
  { fnName :: String
  , paramIdx :: Int
  , mode :: RetMode
  , flavor :: HelperFlavor
  }

type FnInfo =
  { name :: GoSymbol
  , params :: Array (Tuple String GoType)
  , result :: GoType
  , body :: GoExpr
  }

type LocalBufPlan =
  { bufVar :: String
  , sbVar :: String
  , hasVar :: String
  , aliases :: Set String
  , frozenVars :: Set String
  , sep :: String
  , needsHas :: Boolean
  , helperFlavor :: HelperFlavor
  , deadVars :: Set String
  }

-- | Main entry point.
optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    existingNames = Set.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn -> Just fn.name.name
        _ -> Nothing)
      decls

    fnMap :: Map String FnInfo
    fnMap = Map.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn -> Just (Tuple fn.name.name fn)
        _ -> Nothing)
      decls

    validHelpers :: Map HelperKey (Set String)
    validHelpers = computePushOnlyHelpers fnMap

    stepDecl acc decl = case decl of
      GoFunctionDecl fn ->
        let
          res = fuseLocalBufsInExpr modNameStr existingNames fnMap validHelpers (Set.fromFoldable (map fst fn.params)) fn.body
        in
          { decls: Array.snoc acc.decls (GoFunctionDecl (fn { body = res.expr }))
          , demands: Set.union acc.demands res.demands
          }
      GoCachedValue b ->
        let
          res = fuseLocalBufsInExpr modNameStr existingNames fnMap validHelpers Set.empty b.expression
        in
          { decls: Array.snoc acc.decls (GoCachedValue (b { expression = res.expr }))
          , demands: Set.union acc.demands res.demands
          }
      other ->
        acc { decls = Array.snoc acc.decls other }

    rewritten = foldl stepDecl { decls: [], demands: Set.empty } decls
  in
    if Set.isEmpty rewritten.demands then
      rewritten.decls
    else
      let
        allCompanions = synthesizeDemandedHelpers modNameStr existingNames fnMap validHelpers rewritten.demands
      in
        rewritten.decls <> allCompanions

-- ---- Companion Naming ----

companionName :: HelperDemand -> String
companionName d =
  let
    prefix = case d.flavor, d.mode of
      FlavorPlain, ModeKeepReturn -> "ExecSb_"
      FlavorPlain, ModeDiscardReturn -> "ExecSbV_"
      FlavorHas, ModeKeepReturn -> "ExecSbH_"
      FlavorHas, ModeDiscardReturn -> "ExecSbHV_"
      FlavorSep, ModeKeepReturn -> "ExecSbS_"
      FlavorSep, ModeDiscardReturn -> "ExecSbSV_"
  in
    prefix <> d.fnName <> "_p" <> show d.paramIdx

-- ---- Shared Statement / Push / Call Pattern Matchers ----

calleeName :: GoExpr -> Maybe String
calleeName = case _ of
  GoRef (SymbolReference sym) -> Just sym.name
  GoRef (LocalReference name) -> Just name
  GoVar name -> Just name
  _ -> Nothing

matchBoxedStringArg :: GoExpr -> Maybe GoExpr
matchBoxedStringArg = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ inner ] -> Just inner
  GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits") [ inner, _ ] -> Just inner
  _ -> Nothing

matchFastPushCall :: Set String -> GoExpr -> Maybe { arrVar :: String, valExpr :: GoExpr, slowFn :: String, boxed :: Boolean }
matchFastPushCall aliases = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayPushStringFast") [ GoVar a, valExpr ]
    | Set.member a aliases ->
        Just { arrVar: a, valExpr, slowFn: "STArrayPushString", boxed: false }
  GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayPushFast") [ GoVar a, valExpr ]
    | Set.member a aliases
    , Just inner <- matchBoxedStringArg valExpr ->
        Just { arrVar: a, valExpr: inner, slowFn: "STArrayPush", boxed: true }
  _ -> Nothing

matchSlowPushCall :: String -> String -> Boolean -> GoExpr -> GoExpr -> Boolean
matchSlowPushCall arrVar slowFn boxed expectedVal = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ GoVar a, valArg ]
    | fn == slowFn && a == arrVar ->
        if boxed then matchBoxedStringArg valArg == Just expectedVal
        else valArg == expectedVal
  _ -> false

matchDirectPushCall :: Set String -> GoExpr -> Maybe { arrVar :: String, valExpr :: GoExpr }
matchDirectPushCall aliases = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayPushString") [ GoVar a, valExpr ]
    | Set.member a aliases ->
        Just { arrVar: a, valExpr }
  GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayPush") [ GoVar a, valArg ]
    | Set.member a aliases
    , Just inner <- matchBoxedStringArg valArg ->
        Just { arrVar: a, valExpr: inner }
  _ -> Nothing

-- | Match a 2-statement inline fast/slow push pair at `stmts[idx..idx+1]`.
matchPushPairAt
  :: Set String
  -> Array GoExpr
  -> Int
  -> Maybe { lenVar :: String, arrVar :: String, valExpr :: GoExpr }
matchPushPairAt aliases stmts idx = do
  s0 <- Array.index stmts idx
  s1 <- Array.index stmts (idx + 1)
  case s0, s1 of
    GoAssign lenVar rhs0, GoIfElse (GoBinOp "<" (GoVar lenVar2) (GoInt 0)) [ GoMutate lenVar3 rhs1 ] []
      | lenVar == lenVar2 && lenVar == lenVar3
      , Just p <- matchFastPushCall aliases rhs0
      , matchSlowPushCall p.arrVar p.slowFn p.boxed p.valExpr rhs1
      , not (mentionsAny aliases p.valExpr) ->
          Just { lenVar, arrVar: p.arrVar, valExpr: p.valExpr }
    _, _ -> Nothing

-- | Match a 1-statement direct push at `stmts[idx]`.
matchDirectPushStmt
  :: Set String
  -> GoExpr
  -> Maybe { mbLenVar :: Maybe String, arrVar :: String, valExpr :: GoExpr }
matchDirectPushStmt aliases = case _ of
  GoAssign lenVar rhs
    | Just p <- matchDirectPushCall aliases rhs
    , not (mentionsAny aliases p.valExpr) ->
        Just { mbLenVar: Just lenVar, arrVar: p.arrVar, valExpr: p.valExpr }
  GoMutate "_" rhs
    | Just p <- matchDirectPushCall aliases rhs
    , not (mentionsAny aliases p.valExpr) ->
        Just { mbLenVar: Nothing, arrVar: p.arrVar, valExpr: p.valExpr }
  rhs
    | Just p <- matchDirectPushCall aliases rhs
    , not (mentionsAny aliases p.valExpr) ->
        Just { mbLenVar: Nothing, arrVar: p.arrVar, valExpr: p.valExpr }
  _ -> Nothing

-- | Match a call to a module-local function passing one alias of `aliases` at
-- | exactly one argument position, with no alias mentioned in other arguments.
matchAliasHelperCall
  :: Set String
  -> GoExpr
  -> Maybe { fnName :: String, paramIdx :: Int, args :: Array GoExpr }
matchAliasHelperCall aliases = case _ of
  GoCall fn args | Just fnName <- calleeName fn ->
    let
      hits = Array.mapMaybe
        (\(Tuple i arg) -> case arg of
          GoVar v | Set.member v aliases -> Just i
          _ -> Nothing)
        (Array.mapWithIndex Tuple args)
    in
      case hits of
        [ paramIdx ] ->
          let
            otherArgs = Array.mapMaybe
              (\(Tuple i arg) -> if i == paramIdx then Nothing else Just arg)
              (Array.mapWithIndex Tuple args)
          in
            if Array.any (mentionsAny aliases) otherArgs then Nothing
            else Just { fnName, paramIdx, args }
        _ -> Nothing
  _ -> Nothing

-- ---- Variable / Scope / Dead-Int-Sink Analysis ----

type VarScan =
  { declCounts :: Map String Int
  , mutatedVars :: Set String
  , assignPairs :: Array (Tuple String String)
  , rawVars :: Set String
  , closureVars :: Set String
  }

scanBodyVars :: Set String -> GoExpr -> VarScan
scanBodyVars paramNames root =
  go false
    { declCounts: Map.empty
    , mutatedVars: Set.empty
    , assignPairs: []
    , rawVars: Set.empty
    , closureVars: Set.empty
    }
    root
  where
  inc v st = st { declCounts = Map.alter (\m -> Just (fromMaybe 0 m + 1)) v st.declCounts }
  addMut v st = st { mutatedVars = Set.insert v st.mutatedVars }
  addRawText txt st =
    let t = String.trim txt
    in
      if isHarmlessDiscardRaw t then st
      else foldl (\s id -> s { rawVars = Set.insert id s.rawVars }) st (extractIdents t)

  isHarmlessDiscardRaw t =
    case String.stripPrefix (Pattern "_ = ") t of
      Just rest -> isSimpleIdent (String.trim rest)
      Nothing -> false

  go inClosure st expr = case expr of
    GoAssign lhs rhs ->
      let
        st1 = inc lhs st
        st2 = case rhs of
          GoVar rhsV | isSimpleIdent lhs && isSimpleIdent rhsV ->
            st1 { assignPairs = Array.snoc st1.assignPairs (Tuple lhs rhsV) }
          _ -> st1
        st3 = if inClosure then st2 { closureVars = Set.insert lhs st2.closureVars } else st2
      in
        go inClosure st3 rhs
    GoMutate "_" (GoVar _) -> st
    GoMutate lhs rhs ->
      let
        st1 = if lhs /= "_" then addMut lhs st else st
        st2 = if lhs /= "_" && not (isSimpleIdent lhs) then addRawText lhs st1 else st1
      in
        go inClosure st2 rhs
    GoRaw { text } -> addRawText text st
    GoVar v ->
      if inClosure then st { closureVars = Set.insert v st.closureVars } else st
    GoRef (LocalReference v) ->
      if inClosure then st { closureVars = Set.insert v st.closureVars } else st
    GoForRange hdr ss ->
      let st1 = addRawText hdr st
      in foldl (go inClosure) st1 ss
    GoCall (GoFuncBlock [] ss _) [] ->
      foldl (go inClosure) st ss
    GoCall (GoFuncLit [] ss ret _) [] ->
      go inClosure (foldl (go inClosure) st ss) ret
    GoFuncBlock ps ss _ ->
      let st1 = foldl (\acc (Tuple p _) -> inc p (addMut p acc)) st ps
      in foldl (go true) st1 ss
    GoFuncLit ps ss ret _ ->
      let st1 = foldl (\acc (Tuple p _) -> inc p (addMut p acc)) st ps
      in go true (foldl (go true) st1 ss) ret
    GoIIFE v b body ->
      let st1 = inc v (addMut v st)
      in go true (go true st1 b) body
    GoLetRec bs body ->
      let st1 = foldl (\acc (Tuple k _) -> inc k (addMut k acc)) st bs
      in go true (foldl (\acc (Tuple _ e) -> go true acc e) st1 bs) body
    other ->
      let _ = paramNames
      in foldGoExprChildren (go inClosure) st other

collectAliases :: Set String -> VarScan -> String -> Set String
collectAliases paramNames scan rootVar = fixpoint (Set.singleton rootVar)
  where
  fixpoint cur =
    let
      next = foldl
        (\acc (Tuple lhs rhs) ->
          if Set.member rhs acc
            && not (Set.member lhs acc)
            && not (Set.member lhs paramNames)
            && Map.lookup lhs scan.declCounts == Just 1
            && not (Set.member lhs scan.mutatedVars)
            && not (Set.member lhs scan.rawVars)
            && not (Set.member lhs scan.closureVars) then
            Set.insert lhs acc
          else acc)
        cur
        scan.assignPairs
    in
      if Set.size next == Set.size cur then cur else fixpoint next

-- | Compute the greatest set of local variables whose reads are exclusively
-- | dead discards (`_ = v`), copies into other dead-sink vars, push fast-path
-- | `< 0` guards on `pushLenVars`, or (when `allowReturn`) direct `GoReturn`.
computeDeadIntSinks :: Boolean -> Set String -> Set String -> GoExpr -> Set String
computeDeadIntSinks allowReturn paramNames pushLenVars root =
  let
    allLocals = Set.difference (collectLocalVars root) paramNames
    rawBad = collectBadRawVars root
    seed = Set.difference allLocals rawBad
  in
    fixpoint seed
  where
  fixpoint cur =
    let
      bad = findLiveReads allowReturn pushLenVars cur root
      next = Set.difference cur bad
    in
      if Set.size next == Set.size cur then cur else fixpoint next

  collectLocalVars = go Set.empty
    where
    go acc = case _ of
      GoAssign lhs rhs | lhs /= "_" && isSimpleIdent lhs ->
        go (Set.insert lhs acc) rhs
      GoRaw { text } -> case parseVarInt64Decl (String.trim text) of
        Just v -> Set.insert v acc
        Nothing -> acc
      GoCall (GoFuncBlock [] ss _) [] ->
        foldl go acc ss
      GoCall (GoFuncLit [] ss ret _) [] ->
        go (foldl go acc ss) ret
      GoFuncBlock _ _ _ -> acc
      GoFuncLit _ _ _ _ -> acc
      other -> foldGoExprChildren go acc other

  collectBadRawVars = go Set.empty
    where
    go acc = case _ of
      GoRaw { text } ->
        let t = String.trim text
        in
          if isJust (parseVarInt64Decl t) || isDiscardRaw t then acc
          else foldl (flip Set.insert) acc (extractIdents t)
      GoForRange hdr ss ->
        foldl go (foldl (flip Set.insert) acc (extractIdents hdr)) ss
      GoMutate lhs rhs | lhs /= "_" && not (isSimpleIdent lhs) ->
        go (foldl (flip Set.insert) acc (extractIdents lhs)) rhs
      GoCall (GoFuncBlock [] ss _) [] ->
        foldl go acc ss
      GoCall (GoFuncLit [] ss ret _) [] ->
        go (foldl go acc ss) ret
      GoFuncBlock _ ss _ ->
        foldl (\a s -> Set.union a (collectAllVars s)) acc ss
      GoFuncLit _ ss ret _ ->
        Set.union (foldl (\a s -> Set.union a (collectAllVars s)) acc ss) (collectAllVars ret)
      GoIIFE _ b body ->
        Set.union acc (Set.union (collectAllVars b) (collectAllVars body))
      GoLetRec bs body ->
        Set.union acc (Set.union (foldl (\a (Tuple _ e) -> Set.union a (collectAllVars e)) Set.empty bs) (collectAllVars body))
      other -> foldGoExprChildren go acc other

  parseVarInt64Decl t = do
    rest <- String.stripPrefix (Pattern "var ") t
    v <- String.stripSuffix (Pattern " int64") rest
    if isSimpleIdent v then Just v else Nothing

  isDiscardRaw t = case String.stripPrefix (Pattern "_ = ") t of
    Just rest -> isSimpleIdent (String.trim rest)
    Nothing -> false

findLiveReads :: Boolean -> Set String -> Set String -> GoExpr -> Set String
findLiveReads allowReturn pushLenVars curDead = goStmt Set.empty
  where
  goStmts acc stmts = goIdx 0 acc
    where
    len = Array.length stmts
    goIdx i a
      | i >= len = a
      | otherwise = case Array.index stmts i of
          Nothing -> a
          Just stmt -> case stmt, Array.index stmts (i + 1) of
            GoAssign lenVar rhs0, Just (GoIfElse (GoBinOp "<" (GoVar lenVar2) (GoInt 0)) [ GoMutate lenVar3 rhs1 ] [])
              | lenVar == lenVar2 && lenVar == lenVar3 && Set.member lenVar pushLenVars ->
                  goIdx (i + 2) (goExpr (goExpr a rhs0) rhs1)
            _, _ ->
              goIdx (i + 1) (goStmt a stmt)

  goStmt acc = case _ of
    GoBlock ss -> goStmts acc (flattenBlocks ss)
    GoIfElse c y n -> goStmts (goStmts (goExpr acc c) (flattenBlocks y)) (flattenBlocks n)
    GoFor _ ss -> goStmts acc (flattenBlocks ss)
    GoForRange _ ss -> goStmts acc (flattenBlocks ss)
    GoMutate "_" (GoVar _) -> acc
    GoMutate lhs (GoVar v)
      | Set.member lhs curDead -> acc
      | otherwise -> Set.insert v acc
    GoAssign lhs (GoVar v)
      | lhs == "_" || Set.member lhs curDead -> acc
      | otherwise -> Set.insert v acc
    GoAssign _ rhs -> goExpr acc rhs
    GoMutate _ rhs -> goExpr acc rhs
    GoReturn (GoVar v)
      | allowReturn -> acc
      | otherwise -> Set.insert v acc
    GoReturn rhs -> goExpr acc rhs
    other -> goExpr acc other

  goExpr acc = case _ of
    GoVar v -> Set.insert v acc
    GoRef (LocalReference v) -> Set.insert v acc
    GoBlock ss -> goStmts acc (flattenBlocks ss)
    GoIfElse c y n -> goStmts (goStmts (goExpr acc c) (flattenBlocks y)) (flattenBlocks n)
    GoFor _ ss -> goStmts acc (flattenBlocks ss)
    GoForRange _ ss -> goStmts acc (flattenBlocks ss)
    GoCall (GoFuncBlock [] ss _) [] ->
      Set.union acc (findLiveReads false pushLenVars curDead (GoBlock ss))
    GoCall (GoFuncLit [] ss ret _) [] ->
      Set.union (Set.union acc (findLiveReads false pushLenVars curDead (GoBlock ss))) (goExpr Set.empty ret)
    GoFuncBlock _ ss _ -> foldl (\a s -> Set.union a (collectAllVars s)) acc ss
    GoFuncLit _ ss ret _ -> Set.union (foldl (\a s -> Set.union a (collectAllVars s)) acc ss) (collectAllVars ret)
    other -> foldGoExprChildren goExpr acc other

collectPushLenVars :: Set String -> GoExpr -> Set String
collectPushLenVars aliases = goStmt Set.empty
  where
  goStmts acc stmts = goIdx 0 acc
    where
    len = Array.length stmts
    goIdx i a
      | i >= len = a
      | otherwise = case matchPushPairAt aliases stmts i of
          Just p -> goIdx (i + 2) (Set.insert p.lenVar a)
          Nothing -> case Array.index stmts i of
            Nothing -> a
            Just stmt -> case matchDirectPushStmt aliases stmt of
              Just { mbLenVar: Just lv } -> goIdx (i + 1) (Set.insert lv a)
              _ -> goIdx (i + 1) (goStmt a stmt)

  goStmt acc = case _ of
    GoBlock ss -> goStmts acc (flattenBlocks ss)
    GoIfElse _ y n -> goStmts (goStmts acc (flattenBlocks y)) (flattenBlocks n)
    GoFor _ ss -> goStmts acc (flattenBlocks ss)
    GoForRange _ ss -> goStmts acc (flattenBlocks ss)
    GoCall (GoFuncBlock [] ss _) [] -> goStmts acc (flattenBlocks ss)
    GoCall (GoFuncLit [] ss ret _) [] -> goStmt (goStmts acc (flattenBlocks ss)) ret
    GoAssign _ rhs -> goStmt acc rhs
    GoMutate _ rhs -> goStmt acc rhs
    GoReturn rhs -> goStmt acc rhs
    _ -> acc

-- ---- Phase A: Interprocedural Push-Only Helper Analysis ----

type HelperCheckResult =
  { ok :: Boolean
  , hasPush :: Boolean
  , deps :: Array { fnName :: String, paramIdx :: Int, mustKeepReturn :: Boolean }
  , deadVars :: Set String
  }

computePushOnlyHelpers :: Map String FnInfo -> Map HelperKey (Set String)
computePushOnlyHelpers fnMap =
  let
    initial :: Map HelperKey HelperCheckResult
    initial = Map.fromFoldable $ Array.concatMap analyzeFn (Array.fromFoldable (Map.values fnMap))

    -- Greatest fixpoint: prune any helper whose callee dep is missing.
    fixpoint :: Map HelperKey HelperCheckResult -> Map HelperKey HelperCheckResult
    fixpoint cur =
      let
        keepKey _ res =
          Array.all (\dep ->
            if dep.mustKeepReturn then
              Map.member { fnName: dep.fnName, paramIdx: dep.paramIdx, mode: ModeKeepReturn } cur
            else
              Map.member { fnName: dep.fnName, paramIdx: dep.paramIdx, mode: ModeKeepReturn } cur
                || Map.member { fnName: dep.fnName, paramIdx: dep.paramIdx, mode: ModeDiscardReturn } cur)
            res.deps
        next = Map.filterWithKey keepKey cur
      in
        if Map.size next == Map.size cur then cur else fixpoint next

    pruned = fixpoint initial

    -- Keep only helpers that (transitively) perform at least one string push,
    -- so unrelated TypeValue parameters (e.g. generic ADT values) are never
    -- misclassified as string builders.
    hasTransitivePush :: Set HelperKey
    hasTransitivePush = pushFixpoint seedPush
      where
      seedPush = Set.fromFoldable $ Array.mapMaybe
        (\(Tuple k r) -> if r.hasPush then Just k else Nothing)
        (Map.toUnfoldable pruned :: Array (Tuple HelperKey HelperCheckResult))
      pushFixpoint cur =
        let
          next = foldl
            (\acc (Tuple k r) ->
              if Set.member k acc then acc
              else if Array.any (\dep ->
                Set.member { fnName: dep.fnName, paramIdx: dep.paramIdx, mode: ModeKeepReturn } acc
                  || (not dep.mustKeepReturn && Set.member { fnName: dep.fnName, paramIdx: dep.paramIdx, mode: ModeDiscardReturn } acc))
                r.deps then
                Set.insert k acc
              else acc)
            cur
            (Map.toUnfoldable pruned :: Array (Tuple HelperKey HelperCheckResult))
        in
          if Set.size next == Set.size cur then cur else pushFixpoint next
  in
    Map.fromFoldable $ Array.mapMaybe
      (\(Tuple k r) ->
        if Set.member k hasTransitivePush then Just (Tuple k r.deadVars)
        else Nothing)
      (Map.toUnfoldable pruned :: Array (Tuple HelperKey HelperCheckResult))
  where
  analyzeFn :: FnInfo -> Array (Tuple HelperKey HelperCheckResult)
  analyzeFn fn =
    if hasRawReturn fn.body || hasConflictingParamNames fn.params then []
    else
      let
        paramNames = Set.fromFoldable (map fst fn.params)
        scan = scanBodyVars paramNames fn.body
        modes =
          if fn.result == TypeInt64 then [ ModeKeepReturn, ModeDiscardReturn ]
          else [ ModeKeepReturn ]
      in
        Array.concatMap
          (\(Tuple idx (Tuple pName pTy)) ->
            if pTy /= TypeValue || pName == "_"
              || Set.member pName scan.mutatedVars
              || Set.member pName scan.rawVars
              || Set.member pName scan.closureVars then
              []
            else
              let
                aliases = collectAliases paramNames scan pName
                pushLenVars = collectPushLenVars aliases fn.body
              in
                Array.mapMaybe
                  (\mode ->
                    let
                      allowRet = mode == ModeDiscardReturn
                      deadVars = computeDeadIntSinks allowRet paramNames pushLenVars fn.body
                      res = checkHelperBody fnMap aliases mode deadVars fn.body
                    in
                      if res.ok then Just (Tuple { fnName: fn.name.name, paramIdx: idx, mode } res)
                      else Nothing)
                  modes)
          (Array.mapWithIndex Tuple fn.params)

hasConflictingParamNames :: Array (Tuple String GoType) -> Boolean
hasConflictingParamNames =
  Array.any (\(Tuple p _) -> p == "__sbSep" || p == "__sbHas")

checkHelperBody
  :: Map String FnInfo
  -> Set String
  -> RetMode
  -> Set String
  -> GoExpr
  -> HelperCheckResult
checkHelperBody fnMap aliases mode deadVars root =
  let
    init = { ok: true, hasPush: false, deps: [], deadVars }
  in
    goStmt init root
  where
  allowRet = mode == ModeDiscardReturn

  fail st = st { ok = false }

  goStmts st stmts = goIdx 0 st
    where
    len = Array.length stmts
    goIdx i acc
      | not acc.ok || i >= len = acc
      | otherwise = case matchPushPairAt aliases stmts i of
          Just p ->
            if Set.member p.lenVar deadVars then
              goIdx (i + 2) (acc { hasPush = true })
            else
              fail acc
          Nothing -> case Array.index stmts i of
            Nothing -> acc
            Just stmt -> goIdx (i + 1) (goStmt acc stmt)

  recordCall st { fnName, paramIdx } mustKeep =
    if Map.member fnName fnMap then
      st { deps = Array.snoc st.deps { fnName, paramIdx, mustKeepReturn: mustKeep } }
    else
      fail st

  checkSyncIife st = case _ of
    GoCall (GoFuncBlock [] ss _) [] ->
      let sub = checkHelperBody fnMap aliases ModeKeepReturn deadVars (GoBlock ss)
      in if sub.ok then st { hasPush = st.hasPush || sub.hasPush, deps = st.deps <> sub.deps } else fail st
    GoCall (GoFuncLit [] ss ret _) [] ->
      if mentionsAny aliases ret then fail st
      else
        let sub = checkHelperBody fnMap aliases ModeKeepReturn deadVars (GoBlock ss)
        in if sub.ok then st { hasPush = st.hasPush || sub.hasPush, deps = st.deps <> sub.deps } else fail st
    other ->
      if mentionsAny aliases other then fail st else st

  goStmt st stmt
    | not st.ok = st
    | otherwise = case stmt of
        GoBlock ss -> goStmts st (flattenBlocks ss)
        GoIfElse c y n ->
          if mentionsAny aliases c then fail st
          else goStmts (goStmts st (flattenBlocks y)) (flattenBlocks n)
        GoFor _ ss -> goStmts st (flattenBlocks ss)
        GoForRange hdr ss ->
          if anyIdentInText aliases hdr then fail st
          else goStmts st (flattenBlocks ss)
        GoAssign lhs (GoVar rhs)
          | Set.member lhs aliases && Set.member rhs aliases -> st
        GoMutate "_" (GoVar v)
          | Set.member v aliases -> st
        GoRaw { text } ->
          let t = String.trim text
          in
            if isHarmlessAliasDiscard aliases t || not (anyIdentInText aliases t) then st
            else fail st
        _ | Just p <- matchDirectPushStmt aliases stmt ->
            case p.mbLenVar of
              Nothing -> st { hasPush = true }
              Just lv -> if Set.member lv deadVars then st { hasPush = true } else fail st
        GoCall _ _ | Just c <- matchAliasHelperCall aliases stmt ->
          recordCall st c false
        GoMutate "_" rhs | Just c <- matchAliasHelperCall aliases rhs ->
          recordCall st c false
        GoAssign lhs rhs | Just c <- matchAliasHelperCall aliases rhs ->
          recordCall st c (lhs /= "_" && not (Set.member lhs deadVars))
        GoMutate lhs rhs | Just c <- matchAliasHelperCall aliases rhs ->
          recordCall st c (lhs /= "_" && not (Set.member lhs deadVars))
        GoReturn rhs | Just c <- matchAliasHelperCall aliases rhs ->
          recordCall st c (not allowRet)
        GoCall (GoFuncBlock [] _ _) [] -> checkSyncIife st stmt
        GoCall (GoFuncLit [] _ _ _) [] -> checkSyncIife st stmt
        GoAssign lhs rhs
          | not (Set.member lhs aliases) -> checkSyncIife st rhs
        GoMutate lhs rhs
          | not (anyIdentInText aliases lhs) -> checkSyncIife st rhs
        GoReturn rhs -> checkSyncIife st rhs
        other ->
          if mentionsAny aliases other then fail st else st

-- ---- Phase B: Local STArrayNew() + JoinWith Fusion ----

type LocalFusionResult =
  { expr :: GoExpr
  , demands :: Set HelperDemand
  }

fuseLocalBufsInExpr
  :: String
  -> Set String
  -> Map String FnInfo
  -> Map HelperKey (Set String)
  -> Set String
  -> GoExpr
  -> LocalFusionResult
fuseLocalBufsInExpr modNameStr existingNames fnMap validHelpers paramNames root0 =
  let
    nested = fuseNestedScopes root0
    root = nested.expr
    scan = scanBodyVars paramNames root
    newBufs = findLocalSTArrayNews scan paramNames root
    plans = Array.mapMaybe (analyzeLocalBuf existingNames fnMap validHelpers paramNames scan root) newBufs
  in
    if Array.null plans then
      nested
    else
      foldl
        (\acc plan ->
          let
            res = applyLocalBufPlan modNameStr validHelpers plan acc.expr
          in
            { expr: res.expr, demands: Set.union acc.demands res.demands })
        nested
        plans
  where
  unwrapBlock = case _ of
    GoBlock ss -> ss
    other -> [ other ]

  fuseNestedScopes :: GoExpr -> LocalFusionResult
  fuseNestedScopes = go
    where
    goArr xs = foldl
      (\acc x ->
        let r = go x
        in { arr: Array.snoc acc.arr r.expr, demands: Set.union acc.demands r.demands })
      { arr: [], demands: Set.empty }
      xs

    goPairs xs = foldl
      (\acc (Tuple k v) ->
        let r = go v
        in { arr: Array.snoc acc.arr (Tuple k r.expr), demands: Set.union acc.demands r.demands })
      { arr: [], demands: Set.empty }
      xs

    go = case _ of
      GoFuncBlock ps ss retTy ->
        let
          innerParams = Set.union paramNames (Set.fromFoldable (map fst ps))
          res = fuseLocalBufsInExpr modNameStr existingNames fnMap validHelpers innerParams (GoBlock ss)
        in
          { expr: GoFuncBlock ps (unwrapBlock res.expr) retTy, demands: res.demands }
      GoFuncLit ps ss ret retTy ->
        let
          innerParams = Set.union paramNames (Set.fromFoldable (map fst ps))
          origBlock = GoBlock (ss <> [ GoReturn ret ])
          res = fuseLocalBufsInExpr modNameStr existingNames fnMap validHelpers innerParams origBlock
        in
          if res.expr == origBlock then
            { expr: GoFuncLit ps ss ret retTy, demands: res.demands }
          else
            { expr: GoFuncBlock ps (unwrapBlock res.expr) retTy, demands: res.demands }
      GoBlock ss ->
        let r = goArr ss
        in { expr: GoBlock r.arr, demands: r.demands }
      GoIfElse c y n ->
        let
          rc = go c
          ry = goArr y
          rn = goArr n
        in
          { expr: GoIfElse rc.expr ry.arr rn.arr
          , demands: Set.union rc.demands (Set.union ry.demands rn.demands)
          }
      GoFor lbl ss ->
        let r = goArr ss
        in { expr: GoFor lbl r.arr, demands: r.demands }
      GoForRange hdr ss ->
        let r = goArr ss
        in { expr: GoForRange hdr r.arr, demands: r.demands }
      GoAssign lhs rhs ->
        let r = go rhs
        in { expr: GoAssign lhs r.expr, demands: r.demands }
      GoMutate lhs rhs ->
        let r = go rhs
        in { expr: GoMutate lhs r.expr, demands: r.demands }
      GoReturn rhs ->
        let r = go rhs
        in { expr: GoReturn r.expr, demands: r.demands }
      GoCall fn args ->
        let
          rf = go fn
          ra = goArr args
        in { expr: GoCall rf.expr ra.arr, demands: Set.union rf.demands ra.demands }
      GoBinOp op l r ->
        let
          rl = go l
          rr = go r
        in { expr: GoBinOp op rl.expr rr.expr, demands: Set.union rl.demands rr.demands }
      GoPrefixOp op e ->
        let r = go e
        in { expr: GoPrefixOp op r.expr, demands: r.demands }
      GoSelector e f ->
        let r = go e
        in { expr: GoSelector r.expr f, demands: r.demands }
      GoTypeApply e ts ->
        let r = go e
        in { expr: GoTypeApply r.expr ts, demands: r.demands }
      GoTypeAssertion e ty ->
        let r = go e
        in { expr: GoTypeAssertion r.expr ty, demands: r.demands }
      GoIndex a b ->
        let
          ra = go a
          rb = go b
        in { expr: GoIndex ra.expr rb.expr, demands: Set.union ra.demands rb.demands }
      GoConstructor tag sym tys args ->
        let r = goArr args
        in { expr: GoConstructor tag sym tys r.arr, demands: r.demands }
      GoConstructorDict tag args ->
        let r = goArr args
        in { expr: GoConstructorDict tag r.arr, demands: r.demands }
      GoConstructorAccess e sym tys idx boxed ->
        let r = go e
        in { expr: GoConstructorAccess r.expr sym tys idx boxed, demands: r.demands }
      GoStructValue nm tys args ->
        let r = goArr args
        in { expr: GoStructValue nm tys r.arr, demands: r.demands }
      GoRecordDict ty fields ->
        let r = goPairs fields
        in { expr: GoRecordDict ty r.arr, demands: r.demands }
      GoRecordUpdateDict base fields ->
        let
          rb = go base
          rf = goPairs fields
        in { expr: GoRecordUpdateDict rb.expr rf.arr, demands: Set.union rb.demands rf.demands }
      GoRecordUpdateNative ty base fields ->
        let
          rb = go base
          rf = goPairs fields
        in { expr: GoRecordUpdateNative ty rb.expr rf.arr, demands: Set.union rb.demands rf.demands }
      GoRecordAccess e f ->
        let r = go e
        in { expr: GoRecordAccess r.expr f, demands: r.demands }
      GoStructAccess e f ->
        let r = go e
        in { expr: GoStructAccess r.expr f, demands: r.demands }
      GoRecordFieldAccess e f ->
        let r = go e
        in { expr: GoRecordFieldAccess r.expr f, demands: r.demands }
      GoRecordAccessStatic e s i ->
        let r = go e
        in { expr: GoRecordAccessStatic r.expr s i, demands: r.demands }
      GoBoxStructPointer tag e ->
        let r = go e
        in { expr: GoBoxStructPointer tag r.expr, demands: r.demands }
      GoBoxIntArray e ->
        let r = go e
        in { expr: GoBoxIntArray r.expr, demands: r.demands }
      GoUnboxIntArray e ->
        let r = go e
        in { expr: GoUnboxIntArray r.expr, demands: r.demands }
      GoFreshFilterArray e ->
        let r = go e
        in { expr: GoFreshFilterArray r.expr, demands: r.demands }
      GoIIFE v b body ->
        let
          rb = go b
          rbody = go body
        in { expr: GoIIFE v rb.expr rbody.expr, demands: Set.union rb.demands rbody.demands }
      GoLetRec bs body ->
        let
          rbs = goPairs bs
          rbody = go body
        in { expr: GoLetRec rbs.arr rbody.expr, demands: Set.union rbs.demands rbody.demands }
      other -> { expr: other, demands: Set.empty }

findLocalSTArrayNews :: VarScan -> Set String -> GoExpr -> Array String
findLocalSTArrayNews scan paramNames = go
  where
  go = case _ of
    GoAssign lhs (GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayNew") [])
      | isSimpleIdent lhs
      , not (Set.member lhs paramNames)
      , Map.lookup lhs scan.declCounts == Just 1
      , not (Set.member lhs scan.mutatedVars)
      , not (Set.member lhs scan.rawVars)
      , not (Set.member lhs scan.closureVars) ->
          [ lhs ]
    GoFuncBlock _ _ _ -> []
    GoFuncLit _ _ _ _ -> []
    other -> foldGoExprChildren (\acc c -> acc <> go c) [] other

data JoinConsumerKind
  = JoinUnboxed
  | JoinBoxed
  | JoinWriteTo GoExpr

matchFreezeArg :: Set String -> GoExpr -> Maybe String
matchFreezeArg aliases = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ GoVar a ]
    | (fn == "STArrayUnsafeFreeze" || fn == "STArrayFreeze") && Set.member a aliases ->
        Just a
  _ -> Nothing

matchFrozenRef :: Set String -> Set String -> GoExpr -> Boolean
matchFrozenRef aliases frozenVars = case _ of
  GoVar v -> Set.member v frozenVars
  e -> isJust (matchFreezeArg aliases e)

matchJoinWithExpr
  :: Set String
  -> Set String
  -> GoExpr
  -> Maybe { sep :: String, kind :: JoinConsumerKind, inlineFreeze :: Boolean }
matchJoinWithExpr aliases frozenVars expr = case expr of
  -- Pattern 1: Data_String_Common_JoinWith(sep, BorrowStringArray(frozen)).StrVal()
  GoCall (GoSelector (GoCall fn [ GoString sep, xsExpr ]) "StrVal") []
    | calleeName fn == Just "Data_String_Common_JoinWith" ->
        matchXs sep JoinUnboxed xsExpr
  -- Pattern 2: gopurs_runtime.StringJoinWithValue(sep, frozen)
  GoCall (GoSelector (GoVar "gopurs_runtime") "StringJoinWithValue") [ GoString sep, arrExpr ]
    | matchFrozenRef aliases frozenVars arrExpr ->
        Just { sep, kind: JoinUnboxed, inlineFreeze: isJust (matchFreezeArg aliases arrExpr) }
  -- Pattern 3: otherSb.WriteJoinWithValue(sep, frozen)
  GoCall (GoSelector sbExpr "WriteJoinWithValue") [ GoString sep, arrExpr ]
    | matchFrozenRef aliases frozenVars arrExpr ->
        Just { sep, kind: JoinWriteTo sbExpr, inlineFreeze: isJust (matchFreezeArg aliases arrExpr) }
  -- Pattern 4: boxed Data_String_Common_JoinWith(sep, BorrowStringArray(frozen))
  GoCall fn [ GoString sep, xsExpr ]
    | calleeName fn == Just "Data_String_Common_JoinWith" ->
        matchXs sep JoinBoxed xsExpr
  _ -> Nothing
  where
  matchXs sep kind = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ arrExpr ]
      | matchFrozenRef aliases frozenVars arrExpr ->
          Just { sep, kind, inlineFreeze: isJust (matchFreezeArg aliases arrExpr) }
    arrExpr
      | matchFrozenRef aliases frozenVars arrExpr ->
          Just { sep, kind, inlineFreeze: isJust (matchFreezeArg aliases arrExpr) }
    _ -> Nothing

-- | Match an emptiness check on a frozen array: returns `Just true` when the
-- | expression tests "is empty", `Just false` when it tests "is non-empty".
matchEmptinessCheck :: Set String -> GoExpr -> Maybe Boolean
matchEmptinessCheck frozenVars = case _ of
  GoBinOp op l r
    | isFrozenLen l && isZeroExpr r -> cmpZero op
    | isZeroExpr l && isFrozenLen r -> cmpZero (flipCmp op)
    | isFrozenLen l && isOneExpr r && op == "<" -> Just true
    | isFrozenLen l && isOneExpr r && op == ">=" -> Just false
    | isOneExpr l && isFrozenLen r && op == ">" -> Just true
    | isOneExpr l && isFrozenLen r && op == "<=" -> Just false
  _ -> Nothing
  where
  isFrozenLen = case _ of
    GoCall (GoVar "int64") [ inner ] -> isFrozenLen inner
    GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ GoVar v ] -> Set.member v frozenVars
    _ -> false
  isZeroExpr = case _ of
    GoInt 0 -> true
    GoCall (GoVar "int64") [ GoInt 0 ] -> true
    _ -> false
  isOneExpr = case _ of
    GoInt 1 -> true
    GoCall (GoVar "int64") [ GoInt 1 ] -> true
    _ -> false
  cmpZero = case _ of
    "==" -> Just true
    "<=" -> Just true
    "!=" -> Just false
    ">" -> Just false
    _ -> Nothing
  flipCmp = case _ of
    "==" -> "=="
    "!=" -> "!="
    "<" -> ">"
    ">" -> "<"
    "<=" -> ">="
    ">=" -> "<="
    other -> other

collectFrozenVars :: Set String -> VarScan -> Set String -> GoExpr -> Set String
collectFrozenVars paramNames scan aliases = go Set.empty
  where
  go acc = case _ of
    GoAssign lhs rhs
      | isJust (matchFreezeArg aliases rhs)
      , isSimpleIdent lhs
      , not (Set.member lhs paramNames)
      , Map.lookup lhs scan.declCounts == Just 1
      , not (Set.member lhs scan.mutatedVars)
      , not (Set.member lhs scan.rawVars)
      , not (Set.member lhs scan.closureVars) ->
          Set.insert lhs acc
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    other -> foldGoExprChildren go acc other

-- ---- Forward Control-Flow State Machine (Temporal Soundness) ----

data BufPhase
  = PhUnreachable
  | PhPre
  | PhMutating
  | PhFrozen
  | PhConsumed
  | PhInvalid

derive instance eqBufPhase :: Eq BufPhase

joinPhase :: BufPhase -> BufPhase -> BufPhase
joinPhase PhUnreachable b = b
joinPhase a PhUnreachable = a
joinPhase PhInvalid _ = PhInvalid
joinPhase _ PhInvalid = PhInvalid
joinPhase a b
  | a == b = a
  | otherwise = case a, b of
      PhMutating, PhPre -> PhMutating
      PhPre, PhMutating -> PhMutating
      PhConsumed, _ -> PhConsumed
      _, PhConsumed -> PhConsumed
      _, _ -> PhInvalid

type FlowState =
  { phase :: BufPhase
  , sep :: Maybe String
  , joinCount :: Int
  , hasEmptyCheck :: Boolean
  , usesHelper :: Boolean
  , labelPhases :: Map String BufPhase
  , seenLabels :: Set String
  }

analyzeLocalBuf
  :: Set String
  -> Map String FnInfo
  -> Map HelperKey (Set String)
  -> Set String
  -> VarScan
  -> GoExpr
  -> String
  -> Maybe LocalBufPlan
analyzeLocalBuf existingNames fnMap validHelpers paramNames scan root bufVar =
  let
    aliases = collectAliases paramNames scan bufVar
    frozenVars = collectFrozenVars paramNames scan aliases root
    allTracked = Set.union aliases frozenVars
    sbVar = bufVar <> "__sb"
    hasVar = bufVar <> "__has"
    pushLenVars = collectPushLenVars aliases root
    deadVars = computeDeadIntSinks false paramNames pushLenVars root
  in
    if Set.member sbVar existingNames
      || Set.member hasVar existingNames
      || exprMentionsIdent sbVar root
      || exprMentionsIdent hasVar root then
      Nothing
    else
      let
        initSt :: FlowState
        initSt =
          { phase: PhPre
          , sep: Nothing
          , joinCount: 0
          , hasEmptyCheck: false
          , usesHelper: false
          , labelPhases: Map.empty
          , seenLabels: Set.empty
          }
        finalSt = checkFlow aliases frozenVars allTracked bufVar validHelpers deadVars fnMap initSt root
      in
        case finalSt.sep of
          Just sep
            | finalSt.phase /= PhInvalid
            , finalSt.joinCount >= 1 ->
                let
                  needsHas = sep /= "" || finalSt.hasEmptyCheck
                  helperFlavor =
                    if sep /= "" then FlavorSep
                    else if needsHas then FlavorHas
                    else FlavorPlain
                in
                  Just
                    { bufVar
                    , sbVar
                    , hasVar
                    , aliases
                    , frozenVars
                    , sep
                    , needsHas
                    , helperFlavor
                    , deadVars
                    }
          _ -> Nothing

checkFlow
  :: Set String
  -> Set String
  -> Set String
  -> String
  -> Map HelperKey (Set String)
  -> Set String
  -> Map String FnInfo
  -> FlowState
  -> GoExpr
  -> FlowState
checkFlow aliases frozenVars allTracked bufVar validHelpers deadVars _fnMap st0 root =
  goStmt st0 root
  where
  inv st = st { phase = PhInvalid }

  recordSep st s = case st.sep of
    Nothing -> st { sep = Just s, joinCount = st.joinCount + 1 }
    Just prev -> if prev == s then st { joinCount = st.joinCount + 1 } else inv st

  -- Validate and advance phase for an expression that may contain JoinWith or
  -- emptiness checks on frozenVars, forbidding any other use of allTracked.
  checkExpr st expr
    | st.phase == PhInvalid = st
    | otherwise = case matchJoinWithExpr aliases frozenVars expr of
        Just j ->
          let
            needPhase = if j.inlineFreeze then PhMutating else PhFrozen
            okPhase = st.phase == needPhase || st.phase == PhUnreachable
          in
            if not okPhase then inv st
            else
              let
                st1 = recordSep st j.sep
                st2 = case j.kind of
                  JoinWriteTo sbE -> if mentionsAny allTracked sbE then inv st1 else st1
                  _ -> st1
              in
                if st2.phase == PhInvalid || st2.phase == PhUnreachable then st2
                else st2 { phase = PhConsumed }
        Nothing -> case matchEmptinessCheck frozenVars expr of
          Just _ ->
            if st.phase == PhFrozen || st.phase == PhUnreachable then
              st { hasEmptyCheck = true }
            else
              inv st
          Nothing -> case expr of
            GoVar v | Set.member v allTracked -> inv st
            GoRef (LocalReference v) | Set.member v allTracked -> inv st
            GoRaw { text } | anyIdentInText allTracked text -> inv st
            GoCall (GoFuncBlock [] ss _) [] ->
              if not (Array.any (mentionsAny allTracked) ss) then st
              else if (st.phase == PhMutating || st.phase == PhUnreachable)
                && not (Array.any (mentionsAny frozenVars) ss)
                && not (Array.any (containsFreezeOf aliases) ss) then
                let sub = goStmts st (flattenBlocks ss)
                in
                  if sub.phase == PhInvalid || sub.joinCount /= st.joinCount then inv sub
                  else if sub.phase == PhMutating || sub.phase == PhUnreachable then sub { phase = st.phase }
                  else inv sub
              else inv st
            GoCall (GoFuncLit [] ss ret _) [] ->
              if not (Array.any (mentionsAny allTracked) ss) && not (mentionsAny allTracked ret) then st
              else if mentionsAny allTracked ret then inv st
              else if (st.phase == PhMutating || st.phase == PhUnreachable)
                && not (Array.any (mentionsAny frozenVars) ss)
                && not (Array.any (containsFreezeOf aliases) ss) then
                let sub = goStmts st (flattenBlocks ss)
                in
                  if sub.phase == PhInvalid || sub.joinCount /= st.joinCount then inv sub
                  else if sub.phase == PhMutating || sub.phase == PhUnreachable then sub { phase = st.phase }
                  else inv sub
              else inv st
            GoFuncBlock _ ss _ ->
              if Array.any (mentionsAny allTracked) ss then inv st else st
            GoFuncLit _ ss ret _ ->
              if Array.any (mentionsAny allTracked) ss || mentionsAny allTracked ret then inv st else st
            GoIIFE _ b body ->
              if mentionsAny allTracked b || mentionsAny allTracked body then inv st else st
            GoLetRec bs body ->
              if Array.any (mentionsAny allTracked <<< snd) bs || mentionsAny allTracked body then inv st else st
            other -> foldGoExprChildren checkExpr st other

  isValidHelperCall { fnName, paramIdx } mustKeep =
    if mustKeep then
      Map.member { fnName, paramIdx, mode: ModeKeepReturn } validHelpers
    else
      Map.member { fnName, paramIdx, mode: ModeKeepReturn } validHelpers
        || Map.member { fnName, paramIdx, mode: ModeDiscardReturn } validHelpers

  handleHelperCall st c mustKeep =
    if not (isValidHelperCall c mustKeep) then inv st
    else if st.phase == PhMutating then st { usesHelper = true }
    else if st.phase == PhUnreachable then st
    else inv st

  goStmts st stmts = goIdx 0 0 [] st
    where
    len = Array.length stmts
    -- Track raw brace depth so bare `{` / `}` inside a `case` arm never close
    -- an enclosing `switch`, while `} }` or `}` closing the `switch` pops it.
    goIdx i depth swStack acc
      | acc.phase == PhInvalid || i >= len = acc
      | otherwise = case matchPushPairAt aliases stmts i of
          Just p ->
            if not (Set.member p.lenVar deadVars) || mentionsAny allTracked p.valExpr then
              inv acc
            else if acc.phase == PhMutating || acc.phase == PhUnreachable then
              goIdx (i + 2) depth swStack (checkExpr acc p.valExpr)
            else
              inv acc
          Nothing -> case Array.index stmts i of
            Nothing -> acc
            Just stmt -> case stmt of
              GoRaw { text } ->
                let
                  t = String.trim text
                  nextDepth = depth + rawBraceDelta t
                in
                  if String.contains (Pattern "switch ") t && String.contains (Pattern "{") t then
                    if anyIdentInText allTracked t then inv acc
                    else goIdx (i + 1) nextDepth (Array.snoc swStack { pre: acc.phase, out: PhUnreachable, hasDefault: false, activeArm: false, swDepth: nextDepth }) acc
                  else if String.stripPrefix (Pattern "case ") t /= Nothing || t == "default:" then
                    if anyIdentInText allTracked t then inv acc
                    else case Array.unsnoc swStack of
                      Just { init, last } | depth == last.swDepth ->
                        let
                          nextOut = if last.activeArm then joinPhase last.out acc.phase else last.out
                          nextSw = last { out = nextOut, hasDefault = last.hasDefault || t == "default:", activeArm = true }
                        in
                          goIdx (i + 1) nextDepth (Array.snoc init nextSw) (acc { phase = last.pre })
                      _ -> inv acc
                  else if nextDepth < depth && not (Array.null swStack) then
                    let
                      Tuple swStack' acc' = popClosedSwitches nextDepth swStack acc
                    in
                      if anyIdentInText allTracked t then inv acc'
                      else goIdx (i + 1) nextDepth swStack' acc'
                  else case parseGotoRaw t of
                    Just lbl ->
                      if Set.member lbl acc.seenLabels then
                        -- Backward raw goto: fail closed.
                        inv acc
                      else
                        let
                          prev = fromMaybe PhUnreachable (Map.lookup lbl acc.labelPhases)
                          acc' = acc
                            { labelPhases = Map.insert lbl (joinPhase prev acc.phase) acc.labelPhases
                            , phase = PhUnreachable
                            }
                        in goIdx (i + 1) nextDepth swStack acc'
                    Nothing -> case parseLabelRaw t of
                      Just lbl ->
                        let
                          incoming = fromMaybe PhUnreachable (Map.lookup lbl acc.labelPhases)
                          acc' = acc
                            { seenLabels = Set.insert lbl acc.seenLabels
                            , phase = joinPhase acc.phase incoming
                            }
                        in goIdx (i + 1) nextDepth swStack acc'
                      Nothing ->
                        if isHarmlessAliasDiscard allTracked t || not (anyIdentInText allTracked t) then
                          goIdx (i + 1) nextDepth swStack acc
                        else
                          inv acc
              _ ->
                goIdx (i + 1) depth swStack (goStmt acc stmt)

    popClosedSwitches curDepth stack acc = case Array.unsnoc stack of
      Just { init, last } | curDepth < last.swDepth ->
        let
          armOut = if last.activeArm then joinPhase last.out acc.phase else last.out
          merged = if last.hasDefault then armOut else joinPhase armOut last.pre
        in
          popClosedSwitches curDepth init (acc { phase = merged })
      _ -> Tuple stack acc

  rawBraceDelta :: String -> Int
  rawBraceDelta text = go 0 0
    where
    len = SCU.length text
    go i acc
      | i >= len = acc
      | otherwise = case SCU.charAt i text of
          Just '{' -> go (i + 1) (acc + 1)
          Just '}' -> go (i + 1) (acc - 1)
          _ -> go (i + 1) acc

  goStmt st stmt
    | st.phase == PhInvalid = st
    | otherwise = case stmt of
        GoBlock ss -> goStmts st (flattenBlocks ss)

        GoAssign lhs (GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayNew") [])
          | lhs == bufVar ->
              if st.phase == PhPre then st { phase = PhMutating }
              else if st.phase == PhUnreachable then st
              else inv st

        GoAssign lhs (GoVar rhs)
          | Set.member lhs aliases && Set.member rhs aliases ->
              if st.phase == PhMutating || st.phase == PhUnreachable then st
              else inv st

        GoAssign lhs rhs
          | Set.member lhs frozenVars && isJust (matchFreezeArg aliases rhs) ->
              if st.phase == PhMutating then st { phase = PhFrozen }
              else if st.phase == PhUnreachable then st
              else inv st

        GoMutate "_" (GoVar v)
          | Set.member v allTracked -> st

        _ | Just p <- matchDirectPushStmt aliases stmt ->
            let
              lenOk = case p.mbLenVar of
                Nothing -> true
                Just lv -> Set.member lv deadVars
            in
              if not lenOk || mentionsAny allTracked p.valExpr then inv st
              else if st.phase == PhMutating || st.phase == PhUnreachable then checkExpr st p.valExpr
              else inv st

        GoCall _ _ | Just c <- matchAliasHelperCall aliases stmt ->
          if Array.any (mentionsAny frozenVars) c.args then inv st
          else handleHelperCall st c false

        GoMutate "_" rhs | Just c <- matchAliasHelperCall aliases rhs ->
          if Array.any (mentionsAny frozenVars) c.args then inv st
          else handleHelperCall st c false

        GoAssign lhs rhs | Just c <- matchAliasHelperCall aliases rhs ->
          if Array.any (mentionsAny frozenVars) c.args then inv st
          else handleHelperCall st c (lhs /= "_" && not (Set.member lhs deadVars))

        GoMutate lhs rhs | Just c <- matchAliasHelperCall aliases rhs ->
          if Array.any (mentionsAny frozenVars) c.args then inv st
          else handleHelperCall st c (lhs /= "_" && not (Set.member lhs deadVars))

        GoReturn rhs ->
          case matchAliasHelperCall aliases rhs of
            Just c ->
              if Array.any (mentionsAny frozenVars) c.args then inv st
              else (handleHelperCall st c true) { phase = PhUnreachable }
            Nothing ->
              let st1 = checkExpr st rhs
              in if st1.phase == PhInvalid then st1 else st1 { phase = PhUnreachable }

        GoIfElse cond yes no ->
          let stC = checkExpr st cond
          in
            if stC.phase == PhInvalid then stC
            else
              let
                stY = goStmts stC (flattenBlocks yes)
                stN = goStmts (stY { phase = stC.phase }) (flattenBlocks no)
              in
                if stY.phase == PhInvalid || stN.phase == PhInvalid then inv stN
                else stN { phase = joinPhase stY.phase stN.phase }

        GoFor _ body ->
          checkLoop st (flattenBlocks body)

        GoForRange hdr body ->
          if anyIdentInText allTracked hdr then inv st
          else checkLoop st (flattenBlocks body)

        GoContinue _ ->
          -- Inside a loop body; loop checker enforces state invariance across iterations.
          st

        GoAssign _ rhs -> checkExpr st rhs
        GoMutate _ rhs -> checkExpr st rhs
        other -> checkExpr st other

  checkLoop st bodyStmts =
    let
      mentionsTracked = Array.any (mentionsAny allTracked) bodyStmts
      createsBuf = Array.any (containsNewOf bufVar) bodyStmts
    in
      if not mentionsTracked then st
      else if createsBuf then
        -- Entire lifecycle must live inside one loop iteration!
        if st.phase /= PhPre && st.phase /= PhUnreachable then inv st
        else
          let stBody = goStmts (st { phase = PhPre }) bodyStmts
          in
            if stBody.phase == PhInvalid then stBody
            else stBody { phase = st.phase }
      else if st.phase == PhMutating then
        -- Buffer created outside loop: loop body may ONLY stay in PhMutating
        -- (no freeze, no JoinWith inside loop!).
        let stBody = goStmts st bodyStmts
        in
          if stBody.phase == PhMutating || stBody.phase == PhUnreachable then
            stBody { phase = PhMutating }
          else
            inv stBody
      else
        inv st

  containsNewOf target = case _ of
    GoAssign lhs (GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayNew") []) -> lhs == target
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    other -> anyGoExprChild (containsNewOf target) other

  containsFreezeOf als = case _ of
    e | isJust (matchFreezeArg als e) -> true
    other -> anyGoExprChild (containsFreezeOf als) other

-- ---- Phase C: Lowering Local Buffers & Synthesizing Helper Companions ----

type EmitSbTarget =
  { sbVar :: String
  , sbIsPtr :: Boolean
  , sepExpr :: Maybe GoExpr
  , hasExpr :: Maybe { varName :: String, isPtr :: Boolean }
  }

emitPushToBuilder :: EmitSbTarget -> GoExpr -> Array GoExpr
emitPushToBuilder tgt valExpr =
  let
    sepAndHasStmts = case tgt.sepExpr, tgt.hasExpr of
      Just sepE, Just h ->
        let
          hasRead = if h.isPtr then GoPrefixOp "*" (GoVar h.varName) else GoVar h.varName
          hasLhs = if h.isPtr then "*" <> h.varName else h.varName
          writeSep = case sepE of
            GoString lit -> emitWriteLit tgt.sbVar lit
            _ -> [ GoCall (GoSelector (GoVar tgt.sbVar) "WriteString") [ sepE ] ]
        in
          [ GoIfElse hasRead writeSep []
          , GoMutate hasLhs (rawGo "true")
          ]
      Nothing, Just h ->
        let hasLhs = if h.isPtr then "*" <> h.varName else h.varName
        in [ GoMutate hasLhs (rawGo "true") ]
      _, _ -> []
  in
    sepAndHasStmts <> emitWriteValue tgt.sbVar valExpr

emitWriteValue :: String -> GoExpr -> Array GoExpr
emitWriteValue sbVar = case _ of
  GoString s -> emitWriteLit sbVar s
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
    | fn == "ConcatString" || fn == "ConcatString3" || fn == "ConcatString4" ->
        Array.concatMap (emitWriteValue sbVar) args
  GoCall fn [ arg ]
    | calleeName fn == Just "Data_Show_ShowIntImpl" ->
        [ GoCall (GoSelector (GoVar sbVar) "WriteInt") [ arg ] ]
  GoCall fn [ arg ]
    | calleeName fn == Just "Data_Show_ShowNumberImpl" ->
        [ GoCall (GoSelector (GoVar sbVar) "WriteNumber") [ arg ] ]
  other ->
    [ GoCall (GoSelector (GoVar sbVar) "WriteString") [ other ] ]

emitWriteLit :: String -> String -> Array GoExpr
emitWriteLit sbVar s
  | s == "" = []
  | Just code <- asciiByteOfLit s =
      [ GoCall (GoSelector (GoVar sbVar) "WriteByte") [ GoCall (GoVar "byte") [ GoInt code ] ] ]
  | otherwise =
      [ GoCall (GoSelector (GoVar sbVar) "WriteString") [ GoString s ] ]

asciiByteOfLit :: String -> Maybe Int
asciiByteOfLit s = case SCU.toCharArray s of
  [ ch ] ->
    let code = Char.toCharCode ch
    in if code >= 0 && code < 128 then Just code else Nothing
  _ -> Nothing

-- | Count total occurrences of every variable identifier in an expression,
-- | used to safely sink single-use `tmp := concatExpr` bindings into pushes.
countVarMentions :: GoExpr -> Map String Int
countVarMentions = go Map.empty
  where
  bump v = Map.alter (\m -> Just (fromMaybe 0 m + 1)) v
  go acc = case _ of
    GoVar v -> bump v acc
    GoRef (LocalReference v) -> bump v acc
    GoRaw { text } -> foldl (\m id -> bump id m) acc (extractIdents text)
    GoAssign lhs rhs -> go (bump lhs acc) rhs
    GoMutate lhs rhs -> go (foldl (\m id -> bump id m) acc (extractIdents lhs)) rhs
    GoForRange hdr ss -> foldl go (foldl (\m id -> bump id m) acc (extractIdents hdr)) ss
    other -> foldGoExprChildren go acc other

applyLocalBufPlan
  :: String
  -> Map HelperKey (Set String)
  -> LocalBufPlan
  -> GoExpr
  -> LocalFusionResult
applyLocalBufPlan modNameStr validHelpers plan root =
  let
    varCounts = countVarMentions root
    tgt :: EmitSbTarget
    tgt =
      { sbVar: plan.sbVar
      , sbIsPtr: false
      , sepExpr: if plan.sep /= "" then Just (GoString plan.sep) else Nothing
      , hasExpr: if plan.needsHas then Just { varName: plan.hasVar, isPtr: false } else Nothing
      }
    res = rewriteExprWithTarget modNameStr validHelpers plan.aliases plan.frozenVars (Just plan) tgt false plan.deadVars varCounts root
  in
    res

rewriteExprWithTarget
  :: String
  -> Map HelperKey (Set String)
  -> Set String
  -> Set String
  -> Maybe LocalBufPlan
  -> EmitSbTarget
  -> Boolean
  -> Set String
  -> Map String Int
  -> GoExpr
  -> LocalFusionResult
rewriteExprWithTarget modNameStr validHelpers aliases frozenVars mbLocal tgt discardRet deadVars varCounts root =
  goExpr root
  where
  sbArgExpr = if tgt.sbIsPtr then GoVar tgt.sbVar else rawGo ("&" <> tgt.sbVar)

  extraHelperArgs flavor = case flavor of
    FlavorPlain -> []
    FlavorHas -> case tgt.hasExpr of
      Just h -> [ if h.isPtr then GoVar h.varName else rawGo ("&" <> h.varName) ]
      Nothing -> []
    FlavorSep -> case tgt.sepExpr, tgt.hasExpr of
      Just se, Just h -> [ se, if h.isPtr then GoVar h.varName else rawGo ("&" <> h.varName) ]
      _, _ -> []

  targetFlavor = case tgt.sepExpr, tgt.hasExpr of
    Just _, Just _ -> FlavorSep
    Nothing, Just _ -> FlavorHas
    _, _ -> FlavorPlain

  buildHelperCall { fnName, paramIdx, args } mustKeep =
    let
      chosenMode =
        if mustKeep then ModeKeepReturn
        else if Map.member { fnName, paramIdx, mode: ModeKeepReturn } validHelpers then ModeKeepReturn
        else ModeDiscardReturn
      demand :: HelperDemand
      demand = { fnName, paramIdx, mode: chosenMode, flavor: targetFlavor }
      sym = generated modNameStr (companionName demand)
      rewrittenArgs =
        Array.mapWithIndex
          (\i a -> if i == paramIdx then sbArgExpr else (goExpr a).expr)
          args
          <> extraHelperArgs targetFlavor
    in
      { call: GoCall (GoRef (SymbolReference sym)) rewrittenArgs
      , demand
      , isVoid: chosenMode == ModeDiscardReturn
      }

  -- Check if preceding statement `GoAssign tmp rhs` is a single-use temp for
  -- `valExpr = GoVar tmp` (count == 3 for fast+slow pair: 1 decl + 2 uses; or
  -- count == 4 if there is also `_ = tmp`).
  tryInlinePrevTemp :: Array GoExpr -> GoExpr -> Int -> Maybe { prevTrimmed :: Array GoExpr, inlinedExpr :: GoExpr }
  tryInlinePrevTemp outAcc valExpr pushUses = case valExpr of
    GoVar tmp -> case Array.unsnoc outAcc of
      Just { init: init1, last: GoMutate "_" (GoVar u) } | u == tmp ->
        case Array.unsnoc init1 of
          Just { init: init2, last: GoAssign lhs rhs }
            | lhs == tmp
            , Map.lookup tmp varCounts == Just (2 + pushUses)
            , not (mentionsAny aliases rhs) ->
                Just { prevTrimmed: init2, inlinedExpr: rhs }
          _ -> Nothing
      Just { init: init1, last: GoAssign lhs rhs }
        | lhs == tmp
        , Map.lookup tmp varCounts == Just (1 + pushUses)
        , not (mentionsAny aliases rhs) ->
            Just { prevTrimmed: init1, inlinedExpr: rhs }
      _ -> Nothing
    _ -> Nothing

  goStmts :: Array GoExpr -> { stmts :: Array GoExpr, demands :: Set HelperDemand }
  goStmts rawStmts =
    let
      stmts = flattenBlocks rawStmts
      len = Array.length stmts

      -- Check if `lenVar` is ONLY used inside the fast+slow push pair (count == 3:
      -- assign + if-cond + slow-mutate) plus optionally one `_ = lenVar` (count == 4)
      -- or one `return lenVar` (count == 4 in discardRet) or `_unused := lenVar; _ = _unused`.
      isDiscardOf v = case _ of
        GoMutate "_" (GoVar u) -> u == v
        GoRaw { text } -> String.trim text == ("_ = " <> v)
        _ -> false

      notUsedLater v startIdx =
        not (Array.any (mentionsAny (Set.singleton v)) (Array.slice startIdx len stmts))

      emitLenPlaceholder outAcc lenVar nextIdx
        | Just s <- Array.index stmts nextIdx
        , isDiscardOf lenVar s
        , notUsedLater lenVar (nextIdx + 1) =
            { out: outAcc, skip: 1 }
        | discardRet
        , Just (GoReturn (GoVar v)) <- Array.index stmts nextIdx
        , v == lenVar
        , notUsedLater lenVar (nextIdx + 1) =
            { out: Array.snoc outAcc (rawGo "return"), skip: 1 }
        | Just (GoAssign u (GoVar v)) <- Array.index stmts nextIdx
        , v == lenVar
        , Just s2 <- Array.index stmts (nextIdx + 1)
        , isDiscardOf u s2
        , Set.member u deadVars
        , notUsedLater lenVar (nextIdx + 2)
        , notUsedLater u (nextIdx + 2) =
            { out: outAcc, skip: 2 }
        | notUsedLater lenVar nextIdx =
            { out: outAcc, skip: 0 }
        | otherwise =
            { out: outAcc <> [ GoAssign lenVar (GoCall (GoVar "int64") [ GoInt 0 ]), GoMutate "_" (GoVar lenVar) ], skip: 0 }

      goIdx i outAcc demAcc
        | i >= len = { stmts: outAcc, demands: demAcc }
        | otherwise = case matchPushPairAt aliases stmts i of
            Just p ->
              let
                Tuple baseOut pushExpr = case tryInlinePrevTemp outAcc p.valExpr 2 of
                  Just { prevTrimmed, inlinedExpr } -> Tuple prevTrimmed inlinedExpr
                  Nothing -> Tuple outAcc p.valExpr
                valRes = goExpr pushExpr
                writes = emitPushToBuilder tgt valRes.expr
                after = emitLenPlaceholder (baseOut <> writes) p.lenVar (i + 2)
              in
                goIdx (i + 2 + after.skip) after.out (Set.union demAcc valRes.demands)
            Nothing -> case Array.index stmts i of
              Nothing -> { stmts: outAcc, demands: demAcc }
              Just stmt -> case matchDirectPushStmt aliases stmt of
                Just p ->
                  let
                    Tuple baseOut pushExpr = case tryInlinePrevTemp outAcc p.valExpr 1 of
                      Just { prevTrimmed, inlinedExpr } -> Tuple prevTrimmed inlinedExpr
                      Nothing -> Tuple outAcc p.valExpr
                    valRes = goExpr pushExpr
                    writes = emitPushToBuilder tgt valRes.expr
                    lenStmts = case p.mbLenVar of
                      Nothing -> []
                      Just lv -> [ GoAssign lv (GoCall (GoVar "int64") [ GoInt 0 ]), GoMutate "_" (GoVar lv) ]
                  in
                    goIdx (i + 1) (baseOut <> writes <> lenStmts) (Set.union demAcc valRes.demands)
                Nothing ->
                  let r = goStmt stmt
                  in goIdx (i + 1) (outAcc <> r.stmts) (Set.union demAcc r.demands)
    in
      goIdx 0 [] Set.empty

  goStmt :: GoExpr -> { stmts :: Array GoExpr, demands :: Set HelperDemand }
  goStmt stmt = case stmt of
    GoAssign lhs (GoCall (GoSelector (GoVar "gopurs_runtime") "STArrayNew") [])
      | Just loc <- mbLocal, lhs == loc.bufVar ->
          let
            sbDecls =
              [ rawGo ("var " <> loc.sbVar <> " gopurs_runtime.StringBuilder")
              , rawGo ("_ = &" <> loc.sbVar)
              ]
            hasDecls =
              if loc.needsHas then
                [ rawGo ("var " <> loc.hasVar <> " bool")
                , GoMutate "_" (GoVar loc.hasVar)
                ]
              else []
          in
            { stmts: sbDecls <> hasDecls, demands: Set.empty }

    GoAssign lhs (GoVar rhs)
      | Set.member lhs aliases && Set.member rhs aliases ->
          { stmts: [], demands: Set.empty }

    GoAssign lhs rhs
      | Set.member lhs frozenVars && isJust (matchFreezeArg aliases rhs) ->
          { stmts: [], demands: Set.empty }

    GoMutate "_" (GoVar v)
      | Set.member v aliases || Set.member v frozenVars ->
          { stmts: [], demands: Set.empty }

    GoRaw { text }
      | isHarmlessAliasDiscard (Set.union aliases frozenVars) (String.trim text) ->
          { stmts: [], demands: Set.empty }

    GoCall _ _ | Just c <- matchAliasHelperCall aliases stmt ->
      let hc = buildHelperCall c false
      in { stmts: [ hc.call ], demands: Set.singleton hc.demand }

    GoMutate "_" rhs | Just c <- matchAliasHelperCall aliases rhs ->
      let hc = buildHelperCall c false
      in
        if hc.isVoid then { stmts: [ hc.call ], demands: Set.singleton hc.demand }
        else { stmts: [ GoMutate "_" hc.call ], demands: Set.singleton hc.demand }

    GoAssign lhs rhs | Just c <- matchAliasHelperCall aliases rhs ->
      let
        mustKeep = lhs /= "_" && not (Set.member lhs deadVars)
        hc = buildHelperCall c mustKeep
      in
        if hc.isVoid then
          { stmts:
              [ hc.call
              , GoAssign lhs (GoCall (GoVar "int64") [ GoInt 0 ])
              , GoMutate "_" (GoVar lhs)
              ]
          , demands: Set.singleton hc.demand
          }
        else
          { stmts: [ GoAssign lhs hc.call ], demands: Set.singleton hc.demand }

    GoMutate lhs rhs | Just c <- matchAliasHelperCall aliases rhs ->
      let
        mustKeep = lhs /= "_" && not (Set.member lhs deadVars)
        hc = buildHelperCall c mustKeep
      in
        if hc.isVoid then
          { stmts: [ hc.call, GoMutate lhs (GoCall (GoVar "int64") [ GoInt 0 ]) ]
          , demands: Set.singleton hc.demand
          }
        else
          { stmts: [ GoMutate lhs hc.call ], demands: Set.singleton hc.demand }

    GoReturn rhs -> case matchAliasHelperCall aliases rhs of
      Just c ->
        let hc = buildHelperCall c (not discardRet)
        in
          if discardRet then
            if hc.isVoid then
              { stmts: [ hc.call, rawGo "return" ], demands: Set.singleton hc.demand }
            else
              { stmts: [ GoMutate "_" hc.call, rawGo "return" ], demands: Set.singleton hc.demand }
          else
            { stmts: [ GoReturn hc.call ], demands: Set.singleton hc.demand }
      Nothing ->
        let r = goExpr rhs
        in
          if discardRet then
            case r.expr of
              GoVar v | Set.member v deadVars ->
                { stmts: [ rawGo "return" ], demands: r.demands }
              _ ->
                { stmts: [ GoMutate "_" r.expr, rawGo "return" ], demands: r.demands }
          else
            { stmts: [ GoReturn r.expr ], demands: r.demands }

    GoBlock ss ->
      let r = goStmts ss
      in { stmts: [ GoBlock r.stmts ], demands: r.demands }

    GoIfElse c y n ->
      let
        rc = goExpr c
        ry = goStmts y
        rn = goStmts n
      in
        { stmts: [ GoIfElse rc.expr ry.stmts rn.stmts ]
        , demands: Set.union rc.demands (Set.union ry.demands rn.demands)
        }

    GoFor lbl ss ->
      let r = goStmts ss
      in { stmts: [ GoFor lbl r.stmts ], demands: r.demands }

    GoForRange hdr ss ->
      let r = goStmts ss
      in { stmts: [ GoForRange hdr r.stmts ], demands: r.demands }

    other ->
      let r = goExpr other
      in { stmts: [ r.expr ], demands: r.demands }

  goExpr :: GoExpr -> LocalFusionResult
  goExpr expr = case matchJoinWithExpr aliases frozenVars expr of
    Just j ->
      let
        finishCall = GoCall (GoSelector (GoVar tgt.sbVar) "Finish") []
        replaced = case j.kind of
          JoinUnboxed -> finishCall
          JoinBoxed -> GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ finishCall ]
          JoinWriteTo sbE -> GoCall (GoSelector sbE "WriteString") [ finishCall ]
      in
        { expr: replaced, demands: Set.empty }
    Nothing -> case matchEmptinessCheck frozenVars expr of
      Just isEmptyTest -> case tgt.hasExpr of
        Just h ->
          let hasRead = if h.isPtr then GoPrefixOp "*" (GoVar h.varName) else GoVar h.varName
          in { expr: if isEmptyTest then GoPrefixOp "!" hasRead else hasRead, demands: Set.empty }
        Nothing -> { expr, demands: Set.empty }
      Nothing -> case expr of
        GoBlock ss ->
          let r = goStmts ss
          in { expr: GoBlock r.stmts, demands: r.demands }
        GoIfElse c y n ->
          let
            rc = goExpr c
            ry = goStmts y
            rn = goStmts n
          in
            { expr: GoIfElse rc.expr ry.stmts rn.stmts
            , demands: Set.union rc.demands (Set.union ry.demands rn.demands)
            }
        GoFor lbl ss ->
          let r = goStmts ss
          in { expr: GoFor lbl r.stmts, demands: r.demands }
        GoForRange hdr ss ->
          let r = goStmts ss
          in { expr: GoForRange hdr r.stmts, demands: r.demands }
        GoCall (GoFuncBlock [] ss retTy) [] ->
          let
            sub = rewriteExprWithTarget modNameStr validHelpers aliases frozenVars Nothing tgt false deadVars varCounts (GoBlock ss)
            ss' = case sub.expr of
              GoBlock xs -> xs
              x -> [ x ]
          in { expr: GoCall (GoFuncBlock [] ss' retTy) [], demands: sub.demands }
        GoCall (GoFuncLit [] ss ret retTy) [] ->
          let
            sub = rewriteExprWithTarget modNameStr validHelpers aliases frozenVars Nothing tgt false deadVars varCounts (GoBlock ss)
            ss' = case sub.expr of
              GoBlock xs -> xs
              x -> [ x ]
            rret = goExpr ret
          in { expr: GoCall (GoFuncLit [] ss' rret.expr retTy) [], demands: Set.union sub.demands rret.demands }
        other ->
          -- Recurse on expression children, collecting any nested demands (none expected inside pure subexprs).
          let
            demAcc = foldGoExprChildren (\d c -> Set.union d (goExpr c).demands) Set.empty other
            expr' = mapGoExprChildren (\c -> (goExpr c).expr) other
          in
            { expr: expr', demands: demAcc }

-- ---- Transitive Helper Companion Synthesis ----

synthesizeDemandedHelpers
  :: String
  -> Set String
  -> Map String FnInfo
  -> Map HelperKey (Set String)
  -> Set HelperDemand
  -> Array GoDecl
synthesizeDemandedHelpers modNameStr existingNames fnMap validHelpers initialDemands =
  go (Array.fromFoldable initialDemands) Set.empty []
  where
  go queue done acc = case Array.uncons queue of
    Nothing -> acc
    Just { head: d, tail } ->
      if Set.member d done then go tail done acc
      else
        let
          done' = Set.insert d done
          cname = companionName d
        in
          if Set.member cname existingNames then go tail done' acc
          else case Map.lookup d.fnName fnMap, Map.lookup { fnName: d.fnName, paramIdx: d.paramIdx, mode: d.mode } validHelpers of
            Just fn, Just deadVars ->
              case Array.index fn.params d.paramIdx of
                Just (Tuple pName _) ->
                  let
                    paramNames = Set.fromFoldable (map fst fn.params)
                    scan = scanBodyVars paramNames fn.body
                    aliases = collectAliases paramNames scan pName
                    varCounts = countVarMentions fn.body
                    tgt :: EmitSbTarget
                    tgt =
                      { sbVar: pName
                      , sbIsPtr: true
                      , sepExpr: if d.flavor == FlavorSep then Just (GoVar "__sbSep") else Nothing
                      , hasExpr:
                          if d.flavor == FlavorHas || d.flavor == FlavorSep then
                            Just { varName: "__sbHas", isPtr: true }
                          else Nothing
                      }
                    res = rewriteExprWithTarget modNameStr validHelpers aliases Set.empty Nothing tgt (d.mode == ModeDiscardReturn) deadVars varCounts fn.body
                    baseParams = Array.mapWithIndex
                      (\i (Tuple nm ty) ->
                        if i == d.paramIdx then Tuple nm (TypeInterface "*gopurs_runtime.StringBuilder")
                        else Tuple nm ty)
                      fn.params
                    extraParams = case d.flavor of
                      FlavorPlain -> []
                      FlavorHas -> [ Tuple "__sbHas" (TypeInterface "*bool") ]
                      FlavorSep -> [ Tuple "__sbSep" TypeString, Tuple "__sbHas" (TypeInterface "*bool") ]
                    bodyStmts = case extraParams of
                      [] -> res.expr
                      _ ->
                        let
                          discards = map (\(Tuple nm _) -> GoMutate "_" (GoVar nm)) extraParams
                        in case res.expr of
                          GoBlock ss -> GoBlock (discards <> ss)
                          other -> GoBlock (Array.snoc discards other)
                    decl = GoFunctionDecl
                      { name: generated modNameStr cname
                      , params: baseParams <> extraParams
                      , result: if d.mode == ModeDiscardReturn then TypeInterface "" else fn.result
                      , body: bodyStmts
                      }
                    newDemands = Array.filter (\nd -> not (Set.member nd done')) (Array.fromFoldable res.demands)
                  in
                    go (tail <> newDemands) done' (Array.snoc acc decl)
                Nothing -> go tail done' acc
            _, _ -> go tail done' acc

-- ---- Small Text & AST Utilities ----

mentionsAny :: Set String -> GoExpr -> Boolean
mentionsAny names expr =
  Array.any (\v -> exprMentionsIdent v expr) (Array.fromFoldable names)

anyIdentInText :: Set String -> String -> Boolean
anyIdentInText names text =
  Array.any (\v -> containsIdent v text) (Array.fromFoldable names)

isHarmlessAliasDiscard :: Set String -> String -> Boolean
isHarmlessAliasDiscard aliases t = case String.stripPrefix (Pattern "_ = ") t of
  Just rest -> Set.member (String.trim rest) aliases
  Nothing -> false

hasRawReturn :: GoExpr -> Boolean
hasRawReturn = go
  where
  go = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in t == "return" || String.stripPrefix (Pattern "return ") t /= Nothing
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    other -> anyGoExprChild go other

parseGotoRaw :: String -> Maybe String
parseGotoRaw t = do
  rest <- String.stripPrefix (Pattern "goto ") t
  let lbl = String.trim rest
  if isSimpleIdent lbl then Just lbl else Nothing

parseLabelRaw :: String -> Maybe String
parseLabelRaw t =
  let
    stripped = case String.stripSuffix (Pattern ": ;") t of
      Just p -> Just p
      Nothing -> String.stripSuffix (Pattern ":") t
  in case stripped of
    Just lbl | isSimpleIdent lbl && lbl /= "default" -> Just lbl
    _ -> Nothing

collectAllVars :: GoExpr -> Set String
collectAllVars = go Set.empty
  where
  go acc = case _ of
    GoVar v -> Set.insert v acc
    GoRef (LocalReference v) -> Set.insert v acc
    GoRaw { text } -> foldl (flip Set.insert) acc (extractIdents text)
    GoAssign lhs rhs -> go (Set.insert lhs acc) rhs
    GoMutate lhs rhs -> go (foldl (flip Set.insert) acc (extractIdents lhs)) rhs
    GoForRange hdr ss -> foldl go (foldl (flip Set.insert) acc (extractIdents hdr)) ss
    other -> foldGoExprChildren go acc other

extractIdents :: String -> Array String
extractIdents text = go 0 (-1) []
  where
  len = SCU.length text
  isStart c = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
  isCont c = isStart c || (c >= '0' && c <= '9')
  flush start end acc
    | start < 0 || end <= start = acc
    | otherwise =
        let tok = SCU.slice start end text
        in if tok == "_" then acc else Array.snoc acc tok
  go i start acc
    | i >= len = flush start len acc
    | otherwise = case SCU.charAt i text of
        Just c
          | start < 0 && isStart c -> go (i + 1) i acc
          | start >= 0 && isCont c -> go (i + 1) start acc
          | start >= 0 -> go (i + 1) (-1) (flush start i acc)
          | otherwise -> go (i + 1) (-1) acc
        Nothing -> flush start i acc
