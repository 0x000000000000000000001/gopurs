module Gopurs.Opt.Fusion.StringWriterSpec
  ( writeKey
  , optimizeDecls
  , optimizeDeclsWith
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
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.Walk (allGoExprChildren, anyGoExprChild, containsIdent, flattenBlocks, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass

-- | Cross-module metadata key for synthesized `Write_` companions.
-- | `$` cannot occur in a PureScript identifier.
writeKey :: String -> String
writeKey name = "$gopursWrite$" <> name

-- | General String-Builder Writer Specialization:
-- | 1. Synthesizes `Write_<F>(__wsb *gopurs_runtime.StringBuilder, params...)`
-- |    companions for pure `string`-returning functions whose returns build
-- |    strings via `ConcatString*`, `Data_Show_ShowIntImpl`,
-- |    `Data_String_Common_JoinWith(sep, arrayMap(...))`, local non-escaping
-- |    `StringBuilder` loops, or calls to other writer-specialized functions.
-- | 2. Rewrites `Call_<F>` to allocate one `StringBuilder`, delegate to
-- |    `Write_<F>`, and zero-copy `.Finish()`.
-- | 3. Rewrites standalone `Data_String_Common_JoinWith(sep, arrayMap(...))`
-- |    expressions across all module declarations to stream directly into one
-- |    `StringBuilder` without allocating intermediate `[]string` slices.

type WriterCtx =
  { sbVar :: String
  , sbIsPtr :: Boolean
  , writers :: Map String GoSymbol
  }

data LocalDef
  = LocalStrExpr GoExpr
  | LocalStrClosure String GoType (Array GoExpr)

type CandidateFn =
  { name :: GoSymbol
  , writerSym :: GoSymbol
  , params :: Array (Tuple String GoType)
  , optBody :: GoExpr
  , directBenefit :: Boolean
  , calledFns :: Set String
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls = (optimizeDeclsWith modNameStr Map.empty decls).decls

optimizeDeclsWith
  :: String
  -> Map String GoSymbol
  -> Array GoDecl
  -> { decls :: Array GoDecl, generatedWriters :: Map String { writerSym :: GoSymbol, params :: Array (Tuple String GoType) } }
optimizeDeclsWith _modNameStr externalWriters decls =
  let
    existingNames = Set.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn -> Just fn.name.name
        _ -> Nothing)
      decls

    candidates :: Map String CandidateFn
    candidates = Map.fromFoldable $ Array.mapMaybe (analyzeCandidate existingNames) decls

    eligible :: Set String
    eligible = computeEligible externalWriters candidates

    localWriterMap :: Map String GoSymbol
    localWriterMap = Map.fromFoldable $ Array.mapMaybe
      (\name -> do
        c <- Map.lookup name candidates
        Just (Tuple name c.writerSym))
      (Array.fromFoldable eligible)

    writerMap :: Map String GoSymbol
    writerMap = Map.union localWriterMap externalWriters

    optCandidates :: Map String OptCandidateFn
    optCandidates = Map.fromFoldable $ Array.mapMaybe (analyzeOptCandidate existingNames writerMap) decls

    optWriterMap :: Map String GoSymbol
    optWriterMap = map _.writerSym optCandidates

    generatedWriters :: Map String { writerSym :: GoSymbol, params :: Array (Tuple String GoType) }
    generatedWriters = Map.fromFoldable $ Array.mapMaybe
      (\name -> do
        c <- Map.lookup name candidates
        Just (Tuple name { writerSym: c.writerSym, params: c.params }))
      (Array.fromFoldable eligible)

    -- First, transform eligible GoFunctionDecls into [Write_F, Call_F wrapper]
    -- and emit WriteOpt_F companions for eligible Maybe String functions.
    -- Then rewrite standalone JoinWith(sep, arrayMap(...)), builder calls, and
    -- unboxed JoinWith calls across all declarations.
    transformDecl :: GoDecl -> Array GoDecl
    transformDecl decl = case decl of
      GoFunctionDecl fn -> case Map.lookup fn.name.name candidates of
        Just cand | Set.member fn.name.name eligible ->
          case buildWriterDecl writerMap cand of
            Just writeDecl ->
              [ writeDecl, buildCallWrapper cand ]
            Nothing ->
              [ GoFunctionDecl (fn { body = rewriteStandaloneJoinMaps writerMap fn.body }) ]
        _ -> case Map.lookup fn.name.name optCandidates of
          Just optCand ->
            [ buildOptWriterDecl writerMap optCand
            , GoFunctionDecl (fn { body = rewriteStandaloneJoinMaps writerMap fn.body })
            ]
          Nothing ->
            [ GoFunctionDecl (fn { body = rewriteStandaloneJoinMaps writerMap fn.body }) ]
      GoCachedValue b ->
        [ GoCachedValue (b { expression = rewriteStandaloneJoinMaps writerMap b.expression }) ]
      other -> [ other ]

    decls1 = Array.concatMap transformDecl decls
    decls2 = map (rewriteBuilderCallsInDecl writerMap optWriterMap) decls1
    decls3 = map rewriteUnboxedJoinWithDecl decls2
  in
    { decls: decls3, generatedWriters }

rewriteUnboxedJoinWithDecl :: GoDecl -> GoDecl
rewriteUnboxedJoinWithDecl = case _ of
  GoFunctionDecl fn ->
    let sbVars = collectDeclSbVars fn.params fn.body
    in GoFunctionDecl (fn { body = rewriteUnboxedJoinWithExpr sbVars fn.body })
  GoCachedValue b ->
    let sbVars = collectDeclSbVars [] b.expression
    in GoCachedValue (b { expression = rewriteUnboxedJoinWithExpr sbVars b.expression })
  GoInitDecl sym e ->
    let sbVars = collectDeclSbVars [] e
    in GoInitDecl sym (rewriteUnboxedJoinWithExpr sbVars e)
  other -> other

-- | Rewrite residual `Data_String_Common_JoinWith(sep, xs).StrVal()` calls that
-- | immediately discard the `StrWithCodeUnits` box back to a native `string`:
-- | - `sb.WriteString(JoinWith(sep, BorrowStringArray(v)).StrVal())` -> `sb.WriteJoinWithValue(sep, v)`
-- | - `sb.WriteString(JoinWith(sep, xs).StrVal())` -> `sb.WriteJoinWith(sep, xs)`
-- | - `JoinWith(sep, BorrowStringArray(v)).StrVal()` -> `gopurs_runtime.StringJoinWithValue(sep, v)`
-- | - `JoinWith(sep, xs).StrVal()` -> `gopurs_runtime.StringJoinWith(sep, xs)`
-- | Calls that keep the boxed `Value` (without immediate `.StrVal()`) remain untouched.
rewriteUnboxedJoinWithExpr :: Map String Boolean -> GoExpr -> GoExpr
rewriteUnboxedJoinWithExpr sbVars = go
  where
  matchUnboxedJoin = case _ of
    GoCall (GoSelector (GoCall fn [ sepExpr, xsExpr ]) "StrVal") []
      | calleeName fn == Just "Data_String_Common_JoinWith" ->
          case xsExpr of
            GoCall (GoSelector (GoVar "gopurs_runtime") "BorrowStringArray") [ arrVal ] ->
              Just { sep: go sepExpr, arrVal: Just (go arrVal), xs: go xsExpr }
            _ ->
              Just { sep: go sepExpr, arrVal: Nothing, xs: go xsExpr }
    _ -> Nothing

  go = case _ of
    GoCall (GoSelector sbExpr@(GoVar sbName) "WriteString") [ arg ]
      | Map.member sbName sbVars
      , Just j <- matchUnboxedJoin arg ->
          case j.arrVal of
            Just arrVal -> GoCall (GoSelector sbExpr "WriteJoinWithValue") [ j.sep, arrVal ]
            Nothing -> GoCall (GoSelector sbExpr "WriteJoinWith") [ j.sep, j.xs ]
    expr
      | Just j <- matchUnboxedJoin expr ->
          case j.arrVal of
            Just arrVal -> GoCall (GoSelector (GoVar "gopurs_runtime") "StringJoinWithValue") [ j.sep, arrVal ]
            Nothing -> GoCall (GoSelector (GoVar "gopurs_runtime") "StringJoinWith") [ j.sep, j.xs ]
    other -> mapGoExprChildren go other

-- ---- Phase 1: Candidate Analysis & Fixed-Point Eligibility ----

analyzeCandidate :: Set String -> GoDecl -> Maybe (Tuple String CandidateFn)
analyzeCandidate existingNames = case _ of
  GoFunctionDecl fn
    | fn.result == TypeString
    , Just suffix <- String.stripPrefix (Pattern "Call_") fn.name.name
    , not (String.contains (Pattern "___gopurs_cold_") fn.name.name)
    , not (Array.any (\(Tuple p _) -> p == "__wsb") fn.params)
    , not (mentionsVar "__wsb" fn.body) ->
        let
          writerName = "Write_" <> suffix
        in
          if Set.member writerName existingNames then Nothing
          else
            let
              paramSet = Set.fromFoldable (map fst fn.params)
              optBody = TailReturnPass.optimizeWithParams paramSet fn.body
            in
              if hasRawReturn optBody then Nothing
              else
                let
                  directBenefit = hasDirectWriterBenefit fn.params optBody
                  calledFns = collectReturnCallees optBody
                in
                  Just $ Tuple fn.name.name
                    { name: fn.name
                    , writerSym: fn.name { name = writerName }
                    , params: fn.params
                    , optBody
                    , directBenefit
                    , calledFns
                    }
  _ -> Nothing

computeEligible :: Map String GoSymbol -> Map String CandidateFn -> Set String
computeEligible externalWriters candidates =
  let
    seed = Set.fromFoldable $ Array.mapMaybe
      (\(Tuple name c) ->
        if c.directBenefit || Array.any (\callee -> Map.member callee externalWriters) (Array.fromFoldable c.calledFns) then
          Just name
        else Nothing)
      (Map.toUnfoldable candidates :: Array (Tuple String CandidateFn))
  in
    fixpoint seed
  where
  fixpoint cur =
    let
      next = foldl
        (\acc (Tuple name c) ->
          if Set.member name acc then acc
          else if Array.any (\callee -> Set.member callee acc) (Array.fromFoldable c.calledFns) then
            Set.insert name acc
          else acc)
        cur
        (Map.toUnfoldable candidates :: Array (Tuple String CandidateFn))
    in
      if Set.size next == Set.size cur then cur else fixpoint next

hasDirectWriterBenefit :: Array (Tuple String GoType) -> GoExpr -> Boolean
hasDirectWriterBenefit params body =
  isJust (matchLocalStringBuilderFusion params body) || hasReturnBenefit Map.empty body
  where
  unmutatedParams = Set.fromFoldable $ Array.mapMaybe
    (\(Tuple p _) -> if p /= "_" && not (isMutated p body) then Just p else Nothing)
    params

  hasReturnBenefit defs = case _ of
    GoReturn e -> isBeneficialExpr defs e
    GoBlock ss -> hasStmtsBenefit defs (flattenBlocks ss)
    GoIfElse _ y n -> hasStmtsBenefit defs (flattenBlocks y) || hasStmtsBenefit defs (flattenBlocks n)
    GoFor _ ss -> hasStmtsBenefit Map.empty (flattenBlocks ss)
    GoForRange _ ss -> hasStmtsBenefit Map.empty (flattenBlocks ss)
    -- Do not inspect returns inside nested closures.
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    _ -> false

  hasStmtsBenefit initDefs stmts =
    case matchPureGuardPhi stmts of
      Just phi ->
        let
          prefixDefs = collectPureDefs unmutatedParams initDefs phi.prefix
        in
          hasStmtsBenefit initDefs phi.prefix
            || Array.any (isBeneficialExpr prefixDefs) phi.phiExprs
            || isBeneficialExpr prefixDefs phi.thenExpr
      Nothing ->
        (foldl
          (\st stmt -> case stmt of
            GoAssign v rhs | isPureParamStringExpr unmutatedParams rhs ->
              st { defs = Map.insert v rhs st.defs }
            GoMutate k _ ->
              st { defs = Map.delete k st.defs }
            other ->
              st { hit = st.hit || hasReturnBenefit st.defs other })
          { defs: initDefs, hit: false }
          stmts).hit

  isBeneficialExpr defs expr = case expr of
    GoVar v -> case Map.lookup v defs of
      Just defExpr -> isBeneficialExpr (Map.delete v defs) defExpr
      Nothing -> false
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) _
      | fn == "ConcatString" || fn == "ConcatString3" || fn == "ConcatString4" -> true
    GoCall fn [ _ ] | calleeName fn == Just "Data_Show_ShowIntImpl" -> true
    GoCall fn [ _ ] | calleeName fn == Just "Data_Show_ShowNumberImpl" -> true
    _ -> isJust (matchJoinWithMap expr)

collectReturnCallees :: GoExpr -> Set String
collectReturnCallees = go Map.empty
  where
  goStmts closures stmts =
    let
      flat = flattenBlocks stmts
      fromPhi = case matchPureGuardPhi flat of
        Just phi ->
          foldl (\a e -> Set.union a (collectExpr closures e))
            (collectExpr closures phi.thenExpr)
            phi.phiExprs
        Nothing -> Set.empty
    in
      Set.union fromPhi (_.acc (foldl step { closures, acc: Set.empty } flat))
    where
    step st stmt = case stmt of
      GoAssign v rhs -> case matchLocalStrClosure rhs of
        Just (Tuple _ (Tuple _ bodyStmts)) ->
          st { closures = Map.insert v bodyStmts st.closures }
        Nothing -> st
      _ ->
        st { acc = Set.union st.acc (go st.closures stmt) }

  go closures = case _ of
    GoReturn e -> collectExpr closures e
    GoBlock ss -> goStmts closures ss
    GoIfElse _ y n -> Set.union (goStmts closures y) (goStmts closures n)
    GoFor _ ss -> goStmts closures ss
    GoForRange _ ss -> goStmts closures ss
    GoFuncBlock _ _ _ -> Set.empty
    GoFuncLit _ _ _ _ -> Set.empty
    _ -> Set.empty

  collectExpr closures expr = case matchJoinWithMap expr of
    Just { mapStmts } -> collectMapCallees closures mapStmts
    Nothing -> case expr of
      GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
        | fn == "ConcatString" || fn == "ConcatString3" || fn == "ConcatString4" ->
            foldl (\a e -> Set.union a (collectExpr closures e)) Set.empty args
      GoCall (GoVar v) [ _ ] | Just bodyStmts <- Map.lookup v closures ->
        goStmts closures bodyStmts
      GoCall fn _ | Just name <- calleeName fn, String.stripPrefix (Pattern "Call_") name /= Nothing ->
        Set.singleton name
      _ -> Set.empty

  collectMapCallees closures = foldl step Set.empty
    where
    step acc = case _ of
      GoForRange _ body -> foldl step acc body
      GoIfElse _ y n -> foldl step (foldl step acc y) n
      GoBlock ss -> foldl step acc ss
      GoMutate lhs rhs | String.contains (Pattern "[") lhs ->
        Set.union acc (collectExpr closures rhs)
      _ -> acc

-- ---- Phase 2: Writer Synthesis ----

buildCallWrapper :: CandidateFn -> GoDecl
buildCallWrapper cand =
  let
    wrapperParams = Array.mapWithIndex
      (\i (Tuple p ty) -> Tuple (if p == "_" then "__warg_" <> show i else p) ty)
      cand.params
    callArgs = Array.cons (rawGo "&__wsb") (map (GoVar <<< fst) wrapperParams)
  in
    GoFunctionDecl
      { name: cand.name
      , params: wrapperParams
      , result: TypeString
      , body: GoBlock
          [ rawGo "var __wsb gopurs_runtime.StringBuilder"
          , GoCall (GoRef (SymbolReference cand.writerSym)) callArgs
          , GoReturn (GoCall (GoSelector (GoVar "__wsb") "Finish") [])
          ]
      }

buildWriterDecl :: Map String GoSymbol -> CandidateFn -> Maybe GoDecl
buildWriterDecl writerMap cand =
  let
    ctx :: WriterCtx
    ctx = { sbVar: "__wsb", sbIsPtr: true, writers: writerMap }

    unmutatedParams = Set.fromFoldable $ Array.mapMaybe
      (\(Tuple p _) -> if p /= "_" && not (isMutated p cand.optBody) then Just p else Nothing)
      cand.params

    body = case matchLocalStringBuilderFusion cand.params cand.optBody of
      Just plan -> applyLocalStringBuilderFusion ctx plan cand.optBody
      Nothing -> rewriteFuncBodyToWriter ctx unmutatedParams cand.optBody
  in
    Just $ GoFunctionDecl
      { name: cand.writerSym
      , params: Array.cons (Tuple "__wsb" (TypeInterface "*gopurs_runtime.StringBuilder")) cand.params
      , result: TypeInterface ""
      , body
      }

-- ---- Local StringBuilder Loop Fusion (e.g. escapeStr) ----

data LocalSbPlan
  = DirectSbReturn String
  | WrappedSbReturn
      { sbVar :: String
      , resVar :: String
      , prefix :: Array GoExpr
      , suffix :: Array GoExpr
      }

matchLocalStringBuilderFusion :: Array (Tuple String GoType) -> GoExpr -> Maybe LocalSbPlan
matchLocalStringBuilderFusion params body = do
  sbVar <- case findSingleLocalSb body of
    [ v ] -> Just v
    _ -> Nothing
  if not (sbOnlyWritesAndFinalizes sbVar body) then Nothing else pure unit
  if allReturnsAreSbFinalize sbVar body then
    Just (DirectSbReturn sbVar)
  else do
    stmts <- case body of
      GoBlock ss -> Just ss
      _ -> Nothing
    { init, last } <- Array.unsnoc stmts
    retExpr <- case last of
      GoReturn e -> Just e
      _ -> Nothing
    if hasAnyReturnOutsideClosures init then Nothing else pure unit
    let paramSet = Set.fromFoldable (Array.mapMaybe (\(Tuple p _) -> if p /= "_" && not (isMutated p body) then Just p else Nothing) params)
    { resVar, prefix, suffix } <- splitSingleResultConcat paramSet retExpr
    if not (hasStringVarDecl resVar init) then Nothing else pure unit
    if not (verifySbResultFlow sbVar resVar init) then Nothing else pure unit
    Just (WrappedSbReturn { sbVar, resVar, prefix, suffix })

findSingleLocalSb :: GoExpr -> Array String
findSingleLocalSb = go
  where
  go = case _ of
    GoRaw { text } -> case parseSbDecl text of
      Just v -> [ v ]
      Nothing -> []
    GoBlock ss -> Array.concatMap go ss
    GoIfElse _ y n -> Array.concatMap go y <> Array.concatMap go n
    GoFor _ ss -> Array.concatMap go ss
    GoForRange _ ss -> Array.concatMap go ss
    GoFuncBlock _ _ _ -> []
    GoFuncLit _ _ _ _ -> []
    _ -> []

  parseSbDecl text = do
    rest <- String.stripPrefix (Pattern "var ") (String.trim text)
    v <- String.stripSuffix (Pattern " gopurs_runtime.StringBuilder") rest
    if v /= "" && not (String.contains (Pattern " ") v) then Just v else Nothing

sbOnlyWritesAndFinalizes :: String -> GoExpr -> Boolean
sbOnlyWritesAndFinalizes sbVar = check
  where
  check = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in t == ("var " <> sbVar <> " gopurs_runtime.StringBuilder")
        || t == ("_ = &" <> sbVar)
        || not (String.contains (Pattern sbVar) t)
    GoMutate "_" (GoPrefixOp "&" (GoVar v)) | v == sbVar -> true
    GoCall (GoSelector (GoVar v) m) args
      | v == sbVar ->
          ((m == "WriteString" || m == "WriteByte" || m == "Write" || m == "WriteInt" || m == "WriteNumber" || isWriteCodePointMethod m) && Array.all check args)
            || ((m == "String" || m == "Finish") && Array.null args)
    GoVar v -> v /= sbVar
    GoAssign k e -> k /= sbVar && check e
    GoMutate k e -> not (String.contains (Pattern sbVar) k) && check e
    GoForRange hdr ss -> not (String.contains (Pattern sbVar) hdr) && Array.all check ss
    GoFuncBlock ps ss _ -> Array.all (\(Tuple p _) -> p /= sbVar) ps && Array.all check ss
    GoFuncLit ps ss ret _ -> Array.all (\(Tuple p _) -> p /= sbVar) ps && Array.all check ss && check ret
    GoIIFE k b e -> k /= sbVar && check b && check e
    GoLetRec bs e -> Array.all (\(Tuple k v) -> k /= sbVar && check v) bs && check e
    other -> allGoExprChildren check other

isSbFinalize :: String -> GoExpr -> Boolean
isSbFinalize sbVar = case _ of
  GoCall (GoSelector (GoVar v) m) [] -> v == sbVar && (m == "String" || m == "Finish")
  _ -> false

allReturnsAreSbFinalize :: String -> GoExpr -> Boolean
allReturnsAreSbFinalize sbVar = go
  where
  go = case _ of
    GoReturn e -> isSbFinalize sbVar e || isFailStringExpr e
    GoBlock ss -> Array.all go ss
    GoIfElse _ y n -> Array.all go y && Array.all go n
    GoFor _ ss -> Array.all go ss
    GoForRange _ ss -> Array.all go ss
    GoFuncBlock _ _ _ -> true
    GoFuncLit _ _ _ _ -> true
    _ -> true

hasAnyReturnOutsideClosures :: Array GoExpr -> Boolean
hasAnyReturnOutsideClosures = Array.any go
  where
  go = case _ of
    GoReturn _ -> true
    GoBlock ss -> Array.any go ss
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    _ -> false

flattenConcatArgs :: GoExpr -> Array GoExpr
flattenConcatArgs = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
    | fn == "ConcatString" || fn == "ConcatString3" || fn == "ConcatString4" ->
        Array.concatMap flattenConcatArgs args
  other -> [ other ]

splitSingleResultConcat :: Set String -> GoExpr -> Maybe { resVar :: String, prefix :: Array GoExpr, suffix :: Array GoExpr }
splitSingleResultConcat paramSet retExpr =
  let
    parts = flattenConcatArgs retExpr
    varIndices = Array.mapMaybe
      (\(Tuple idx e) -> case e of
        GoVar v | not (Set.member v paramSet) -> Just (Tuple idx v)
        _ -> Nothing)
      (Array.mapWithIndex Tuple parts)
  in
    case varIndices of
      [ Tuple idx resVar ] ->
        let
          prefix = Array.slice 0 idx parts
          suffix = Array.slice (idx + 1) (Array.length parts) parts
        in
          if Array.all (isHoistablePrefixExpr paramSet) prefix
            && not (Array.any (mentionsVar resVar) prefix)
            && not (Array.any (mentionsVar resVar) suffix) then
            Just { resVar, prefix, suffix }
          else Nothing
      _ -> Nothing

isHoistablePrefixExpr :: Set String -> GoExpr -> Boolean
isHoistablePrefixExpr paramSet = go
  where
  go = case _ of
    GoString _ -> true
    GoInt _ -> true
    GoVar v -> Set.member v paramSet
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
      | fn == "ConcatString" || fn == "ConcatString3" || fn == "ConcatString4" ->
          Array.all go args
    GoCall fn [ a ] | calleeName fn == Just "Data_Show_ShowIntImpl" -> go a
    GoCall fn [ a ] | calleeName fn == Just "Data_Show_ShowNumberImpl" -> go a
    _ -> false

hasStringVarDecl :: String -> Array GoExpr -> Boolean
hasStringVarDecl v = Array.any check
  where
  check = case _ of
    GoRaw { text } -> String.trim text == ("var " <> v <> " string")
    GoBlock ss -> Array.any check ss
    _ -> false

verifySbResultFlow :: String -> String -> Array GoExpr -> Boolean
verifySbResultFlow sbVar resVar stmts =
  let
    decls = collectStringVarDecls stmts
    assigns = collectMutateMap stmts
    -- Traverse backwards from resVar: every assigned RHS must be sb.String()/Finish()
    -- or another string var whose assignments also only come from sb.String()/Finish().
    go visited queue = case Array.uncons queue of
      Nothing -> Just visited
      Just { head: v, tail } ->
        if Set.member v visited then go visited tail
        else if not (Set.member v decls) then Nothing
        else
          let
            rhss = fromMaybe [] (Map.lookup v assigns)
            step acc rhs = do
              q <- acc
              if isSbFinalize sbVar rhs then Just q
              else case rhs of
                GoVar u -> Just (Array.snoc q u)
                _ -> Nothing
          in case foldl step (Just tail) rhss of
            Just nextQ -> go (Set.insert v visited) nextQ
            Nothing -> Nothing
  in
    case go Set.empty [ resVar ] of
      Just carriers ->
        -- Ensure resVar itself is never read inside init (only written/declared/discarded).
        not (readsVarOutsideCarrierAssign resVar carriers stmts)
      Nothing -> false
  where
  collectStringVarDecls = foldl step Set.empty
    where
    step acc = case _ of
      GoRaw { text } -> case String.stripPrefix (Pattern "var ") (String.trim text) >>= String.stripSuffix (Pattern " string") of
        Just v | v /= "" && not (String.contains (Pattern " ") v) -> Set.insert v acc
        _ -> acc
      GoBlock ss -> foldl step acc ss
      GoIfElse _ y n -> foldl step (foldl step acc y) n
      GoFor _ ss -> foldl step acc ss
      GoForRange _ ss -> foldl step acc ss
      _ -> acc

  collectMutateMap = foldl step Map.empty
    where
    step acc = case _ of
      GoMutate k rhs | k /= "_" ->
        Map.alter (\prev -> Just (Array.snoc (fromMaybe [] prev) rhs)) k acc
      GoBlock ss -> foldl step acc ss
      GoIfElse _ y n -> foldl step (foldl step acc y) n
      GoFor _ ss -> foldl step acc ss
      GoForRange _ ss -> foldl step acc ss
      _ -> acc

  readsVarOutsideCarrierAssign target carriers = Array.any check
    where
    check = case _ of
      GoRaw { text } ->
        let t = String.trim text
        in t /= ("var " <> target <> " string") && String.contains (Pattern target) t
      GoMutate "_" (GoVar v) | v == target -> false
      GoMutate k (GoVar v) | v == target -> not (Set.member k carriers)
      GoMutate k rhs | k == target -> check rhs
      GoVar v -> v == target
      GoForRange hdr ss -> String.contains (Pattern target) hdr || Array.any check ss
      other -> anyGoExprChild check other

applyLocalStringBuilderFusion :: WriterCtx -> LocalSbPlan -> GoExpr -> GoExpr
applyLocalStringBuilderFusion ctx plan body = case plan of
  DirectSbReturn sbVar ->
    rewriteDirectSb sbVar body
  WrappedSbReturn { sbVar, resVar, prefix, suffix } ->
    case body of
      GoBlock stmts -> case Array.unsnoc stmts of
        Just { init } ->
          let
            prefixStmts = Array.concatMap (emitWriteExpr ctx Map.empty) prefix
            suffixStmts = Array.concatMap (emitWriteExpr ctx Map.empty) suffix
            rewrittenInit = rewriteWrappedSbStmts sbVar (insertPrefixBeforeSb sbVar prefixStmts init)
          in
            GoBlock (rewrittenInit <> [ GoMutate "_" (GoVar resVar) ] <> suffixStmts <> [ rawGo "return" ])
        Nothing -> body
      _ -> body
  where
  sbDeclText sbVar = "var " <> sbVar <> " gopurs_runtime.StringBuilder"
  sbDiscardText sbVar = "_ = &" <> sbVar

  rewriteDirectSb sbVar = rw
    where
    rwStmts xs = Array.concatMap rwStmt xs
    rwStmt = case _ of
      GoRaw { text } | String.trim text == sbDeclText sbVar || String.trim text == sbDiscardText sbVar -> []
      GoMutate "_" (GoPrefixOp "&" (GoVar v)) | v == sbVar -> []
      GoReturn e
        | isSbFinalize sbVar e -> [ rawGo "return" ]
        | isFailStringExpr e -> emitFailReturn e
      other -> [ rw other ]
    rw = case _ of
      GoCall (GoSelector (GoVar v) m) args | v == sbVar ->
        GoCall (GoSelector (GoVar ctx.sbVar) m) (map rw args)
      GoBlock ss -> GoBlock (rwStmts ss)
      GoIfElse c y n -> GoIfElse (rw c) (rwStmts y) (rwStmts n)
      GoFor lbl ss -> GoFor lbl (rwStmts ss)
      GoForRange hdr ss -> GoForRange hdr (rwStmts ss)
      GoAssign k e -> GoAssign k (rw e)
      GoMutate k e -> GoMutate k (rw e)
      other -> other

  insertPrefixBeforeSb sbVar prefixStmts stmts =
    if Array.null prefixStmts then stmts
    else (foldl step { inserted: false, out: [] } stmts).out
    where
    step st stmt =
      if not st.inserted && mentionsVar sbVar stmt then
        { inserted: true, out: st.out <> prefixStmts <> [ stmt ] }
      else
        { inserted: st.inserted, out: Array.snoc st.out stmt }

  rewriteWrappedSbStmts sbVar xs = Array.concatMap rwStmt xs
    where
    rwStmt = case _ of
      GoRaw { text } | String.trim text == sbDeclText sbVar || String.trim text == sbDiscardText sbVar -> []
      GoMutate "_" (GoPrefixOp "&" (GoVar v)) | v == sbVar -> []
      other -> [ rw other ]
    rw = case _ of
      e | isSbFinalize sbVar e -> GoString ""
      GoCall (GoSelector (GoVar v) m) args | v == sbVar ->
        GoCall (GoSelector (GoVar ctx.sbVar) m) (map rw args)
      GoBlock ss -> GoBlock (rewriteWrappedSbStmts sbVar ss)
      GoIfElse c y n -> GoIfElse (rw c) (rewriteWrappedSbStmts sbVar y) (rewriteWrappedSbStmts sbVar n)
      GoFor lbl ss -> GoFor lbl (rewriteWrappedSbStmts sbVar ss)
      GoForRange hdr ss -> GoForRange hdr (rewriteWrappedSbStmts sbVar ss)
      GoAssign k e -> GoAssign k (rw e)
      GoMutate k e -> GoMutate k (rw e)
      other -> other

-- ---- General Function Body -> Writer Lowering ----

rewriteFuncBodyToWriter :: WriterCtx -> Set String -> GoExpr -> GoExpr
rewriteFuncBodyToWriter ctx unmutatedParams = case _ of
  GoBlock stmts -> GoBlock (rewriteStmts Map.empty stmts)
  GoReturn e -> GoBlock (emitReturn e Map.empty)
  GoFor lbl stmts -> GoFor lbl (rewriteStmts Map.empty stmts)
  GoForRange hdr stmts -> GoForRange hdr (rewriteStmts Map.empty stmts)
  GoIfElse c y n -> GoIfElse c (rewriteStmts Map.empty y) (rewriteStmts Map.empty n)
  other -> GoBlock (emitReturn other Map.empty)
  where
  emitReturn e localDefs
    | isFailStringExpr e = emitFailReturn e
    | otherwise = emitWriteExpr ctx localDefs e <> [ rawGo "return" ]

  rewriteStmts :: Map String LocalDef -> Array GoExpr -> Array GoExpr
  rewriteStmts initDefs rawStmts =
    let
      stmts = flattenBlocks rawStmts
    in
      case matchPureGuardPhi stmts of
        Just phi ->
          let
            prefixRes = rewriteSeq initDefs phi.prefix
            pureDefs = collectLocalStrExprs prefixRes.defs
            fastBranch = rewriteStmts prefixRes.defs (inlinePureVarsInArgs pureDefs phi.fastBranch)
            slowBody =
              [ rawGo ("var " <> phi.tmpVar <> " string") ]
                <> phi.branchStmts
                <> phi.labelStmt
                <> [ GoAssign phi.resVar (GoVar phi.tmpVar), GoMutate "_" (GoVar phi.resVar) ]
                <> emitReturn phi.thenExpr prefixRes.defs
            sunk = sinkPureDefsIntoSlow unmutatedParams prefixRes.out fastBranch slowBody
          in
            dropUnusedPureStrAssigns unmutatedParams
              (sunk.prefix <> [ GoIfElse (GoPrefixOp "!" phi.cond) fastBranch [] ] <> sunk.slow)
        Nothing ->
          dropUnusedPureStrAssigns unmutatedParams (rewriteSeq initDefs stmts).out

  rewriteSeq :: Map String LocalDef -> Array GoExpr -> { defs :: Map String LocalDef, out :: Array GoExpr }
  rewriteSeq initDefs stmts =
    let
      step st stmt = case stmt of
        GoRaw { text } ->
          let t = String.trim text
          in
            if t == "{" then
              { defs: st.defs, stack: Array.snoc st.stack st.defs, out: Array.snoc st.out stmt }
            else if t == "}" then
              case Array.unsnoc st.stack of
                Just { init, last } -> { defs: last, stack: init, out: Array.snoc st.out stmt }
                Nothing -> { defs: Map.empty, stack: [], out: Array.snoc st.out stmt }
            else if String.stripPrefix (Pattern "case ") t /= Nothing
              || t == "default:"
              || String.contains (Pattern "}") t
              || String.stripSuffix (Pattern ":") t /= Nothing then
              { defs: Map.empty, stack: st.stack, out: Array.snoc st.out stmt }
            else
              st { out = Array.snoc st.out stmt }
        GoAssign v rhs ->
          case matchLocalStrClosure rhs of
            Just (Tuple p (Tuple pTy bodyStmts)) ->
              st
                { defs = Map.insert v (LocalStrClosure p pTy bodyStmts) st.defs
                , out = Array.snoc st.out stmt
                }
            Nothing ->
              if isPureParamStringExpr unmutatedParams rhs then
                -- Defer emitting `v := rhs`; emit only if `v` is still read outside `emitWriteExpr`
                -- (we keep it in `defs` and drop unused pure concat bindings cleanly below).
                st
                  { defs = Map.insert v (LocalStrExpr rhs) st.defs
                  , out = Array.snoc st.out stmt
                  }
              else
                st
                  { defs = Map.delete v st.defs
                  , out = Array.snoc st.out stmt
                  }
        GoReturn e ->
          st { out = st.out <> emitReturn e st.defs }
        GoBlock inner ->
          st { out = Array.snoc st.out (GoBlock (rewriteStmts st.defs inner)) }
        GoIfElse c y n ->
          st { out = Array.snoc st.out (GoIfElse c (rewriteStmts st.defs y) (rewriteStmts st.defs n)) }
        GoFor lbl inner ->
          st { out = Array.snoc st.out (GoFor lbl (rewriteStmts Map.empty inner)) }
        GoForRange hdr inner ->
          st { out = Array.snoc st.out (GoForRange hdr (rewriteStmts Map.empty inner)) }
        GoMutate k _ ->
          st { defs = Map.delete k st.defs, out = Array.snoc st.out stmt }
        other ->
          st { out = Array.snoc st.out other }

      res = foldl step { defs: initDefs, stack: [], out: [] } stmts
    in
      { defs: res.defs, out: res.out }

  dropUnusedPureStrAssigns :: Set String -> Array GoExpr -> Array GoExpr
  dropUnusedPureStrAssigns params xs = go [] xs
    where
    trySinkIntoSingleBranch v bindStmts remStmts =
      let
        indices = Array.mapMaybe
          (\(Tuple i s) -> if mentionsVar v s then Just i else Nothing)
          (Array.mapWithIndex Tuple remStmts)
      in case indices of
        [ idx ] -> do
          targetStmt <- Array.index remStmts idx
          rewritten <- sinkIntoIf v bindStmts targetStmt
          Array.updateAt idx rewritten remStmts
        _ -> Nothing

    sinkIntoIf v bindStmts = case _ of
      GoIfElse cond yes no
        | not (mentionsVar v cond) ->
            let
              inYes = Array.any (mentionsVar v) yes
              inNo = Array.any (mentionsVar v) no
            in
              if inYes && not inNo then
                Just (GoIfElse cond (dropUnusedPureStrAssigns params (bindStmts <> yes)) no)
              else if inNo && not inYes then
                Just (GoIfElse cond yes (dropUnusedPureStrAssigns params (bindStmts <> no)))
              else Nothing
      GoBlock [ single ] ->
        map (\inner -> GoBlock [ inner ]) (sinkIntoIf v bindStmts single)
      _ -> Nothing

    go prefix rem = case Array.uncons rem of
      Nothing -> prefix
      Just { head: stmt, tail: rest } -> case stmt of
        GoAssign v rhs
          | isPureParamStringExpr params rhs ->
              let
                Tuple afterDiscard tailRest = case Array.uncons rest of
                  Just { head: GoMutate "_" (GoVar u), tail: t2 } | u == v -> Tuple true t2
                  _ -> Tuple false rest
                bindStmts = if afterDiscard then [ stmt, GoMutate "_" (GoVar v) ] else [ stmt ]
              in
                if not (Array.any (mentionsVar v) tailRest) then
                  go prefix (if afterDiscard then tailRest else rest)
                else case trySinkIntoSingleBranch v bindStmts tailRest of
                  Just sunkRest -> go prefix sunkRest
                  Nothing -> go (Array.snoc prefix stmt) rest
        _ -> go (Array.snoc prefix stmt) rest

-- ---- Core Expression Writer Emitter ----

emitWriteExpr :: WriterCtx -> Map String LocalDef -> GoExpr -> Array GoExpr
emitWriteExpr ctx localDefs expr = case expr of
  GoString s -> emitWriteLit ctx.sbVar s
  GoVar v -> case Map.lookup v localDefs of
    Just (LocalStrExpr defExpr) -> emitWriteExpr ctx (Map.delete v localDefs) defExpr
    _ -> [ GoCall (GoSelector (GoVar ctx.sbVar) "WriteString") [ GoVar v ] ]
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
    | fn == "ConcatString" || fn == "ConcatString3" || fn == "ConcatString4" ->
        Array.concatMap (emitWriteExpr ctx localDefs) args
  GoCall fn [ arg ]
    | calleeName fn == Just "Data_Show_ShowIntImpl" ->
        [ GoCall (GoSelector (GoVar ctx.sbVar) "WriteInt") [ arg ] ]
  GoCall fn [ arg ]
    | calleeName fn == Just "Data_Show_ShowNumberImpl" ->
        [ GoCall (GoSelector (GoVar ctx.sbVar) "WriteNumber") [ arg ] ]
  GoCall fn args
    | Just name <- calleeName fn
    , Just writeSym <- Map.lookup name ctx.writers ->
        let sbArg = if ctx.sbIsPtr then GoVar ctx.sbVar else rawGo ("&" <> ctx.sbVar)
        in [ GoCall (GoRef (SymbolReference writeSym)) (Array.cons sbArg args) ]
  GoCall (GoVar fnVar) [ arg ]
    | Just (LocalStrClosure param paramTy bodyStmts) <- Map.lookup fnVar localDefs ->
        emitInlinedClosureWrite ctx (Map.delete param (Map.delete fnVar localDefs)) param paramTy bodyStmts arg
  _ | Just cpw <- matchFromCodePointArrayWrite expr ->
      [ GoCall (GoSelector (GoVar ctx.sbVar) cpw.method) cpw.args ]
  _ -> case matchJoinWithMap expr of
    Just { sepExpr, mapStmts, resVar } ->
      case rewriteArrayMapToWriter ctx localDefs sepExpr resVar mapStmts of
        Just fusedStmts -> fusedStmts
        Nothing -> [ GoCall (GoSelector (GoVar ctx.sbVar) "WriteString") [ expr ] ]
    Nothing ->
      [ GoCall (GoSelector (GoVar ctx.sbVar) "WriteString") [ expr ] ]

emitInlinedClosureWrite :: WriterCtx -> Map String LocalDef -> String -> GoType -> Array GoExpr -> GoExpr -> Array GoExpr
emitInlinedClosureWrite ctx localDefs param paramTy bodyStmts arg =
  case bodyStmts of
    [ GoReturn retExpr ] ->
      [ rawGo "{"
      , GoAssign param arg
      , GoMutate "_" (GoVar param)
      ]
        <> emitWriteExpr ctx localDefs retExpr
        <> [ rawGo "}" ]
    _ ->
      if hasRawReturn (GoBlock bodyStmts) || hasLoopControl (GoBlock bodyStmts) then
        [ GoCall (GoSelector (GoVar ctx.sbVar) "WriteString") [ GoCall (GoFuncBlock [ Tuple param paramTy ] bodyStmts TypeString) [ arg ] ] ]
      else
        let
          rewrittenBody = rewriteClosureBody bodyStmts
        in
          [ GoCall (GoFuncBlock [ Tuple param paramTy ] rewrittenBody (TypeInterface "")) [ arg ] ]
  where
  rewriteClosureBody xs = Array.concatMap rwStmt xs
  rwStmt = case _ of
    GoReturn e
      | isFailStringExpr e -> emitFailReturn e
      | otherwise -> emitWriteExpr ctx localDefs e <> [ rawGo "return" ]
    GoBlock ss -> [ GoBlock (rewriteClosureBody ss) ]
    GoIfElse c y n -> [ GoIfElse c (rewriteClosureBody y) (rewriteClosureBody n) ]
    other -> [ other ]

  hasLoopControl = case _ of
    GoFor _ _ -> true
    GoForRange _ _ -> true
    GoContinue _ -> true
    GoRaw { text } -> String.contains (Pattern "continue") text || String.contains (Pattern "break") text
    GoBlock ss -> Array.any hasLoopControl ss
    GoIfElse _ y n -> Array.any hasLoopControl y || Array.any hasLoopControl n
    _ -> false

emitWriteLit :: String -> String -> Array GoExpr
emitWriteLit sbVar s
  | s == "" = []
  | Just code <- asciiByteOfLit s =
      [ GoCall (GoSelector (GoVar sbVar) "WriteByte") [ GoCall (GoVar "byte") [ GoInt code ] ] ]
  | otherwise =
      [ GoCall (GoSelector (GoVar sbVar) "WriteString") [ GoString s ] ]

-- ---- JoinWith + arrayMap Fusion ----

matchJoinWithMap :: GoExpr -> Maybe { sepExpr :: GoExpr, mapStmts :: Array GoExpr, resVar :: String }
matchJoinWithMap = case _ of
  GoCall (GoSelector inner "StrVal") [] -> matchInner inner
  _ -> Nothing
  where
  matchInner = case _ of
    GoCall fn [ sepExpr, mapIIFE ] | calleeName fn == Just "Data_String_Common_JoinWith" ->
      case mapIIFE of
        GoCall (GoFuncLit [] bodyStmts (GoVar resVar) (TypeNativeArray TypeString)) [] ->
          Just { sepExpr, mapStmts: bodyStmts, resVar }
        GoCall (GoFuncBlock [] stmts (TypeNativeArray TypeString)) [] -> do
          { init, last } <- Array.unsnoc stmts
          resVar <- case last of
            GoReturn (GoVar v) -> Just v
            _ -> Nothing
          Just { sepExpr, mapStmts: init, resVar }
        _ -> Nothing
    _ -> Nothing

rewriteArrayMapToWriter
  :: WriterCtx
  -> Map String LocalDef
  -> GoExpr
  -> String
  -> Array GoExpr
  -> Maybe (Array GoExpr)
rewriteArrayMapToWriter ctx localDefs sepExpr resVar mapStmts = do
  let
    sepIsLit = case sepExpr of
      GoString _ -> true
      _ -> false
    sepVar = "__wsep_" <> resVar
    sepInit =
      if sepIsLit then []
      else [ GoAssign sepVar sepExpr, GoMutate "_" (GoVar sepVar) ]
    emitSep iVar = case sepExpr of
      GoString "" -> [ GoMutate "_" (GoVar iVar) ]
      GoString lit -> [ GoIfElse (GoBinOp ">" (GoVar iVar) (GoInt 0)) (emitWriteLit ctx.sbVar lit) [] ]
      _ -> [ GoIfElse (GoBinOp ">" (GoVar iVar) (GoInt 0)) [ GoCall (GoSelector (GoVar ctx.sbVar) "WriteString") [ GoVar sepVar ] ] [] ]
  rewritten <- rewriteStmts emitSep mapStmts
  Just ([ rawGo "{" ] <> sepInit <> rewritten <> [ rawGo "}" ])
  where
  rewriteStmts :: (String -> Array GoExpr) -> Array GoExpr -> Maybe (Array GoExpr)
  rewriteStmts emitSep = foldl step (Just [])
    where
    step acc stmt = do
      out <- acc
      case stmt of
        GoRaw { text } | String.trim text == ("var " <> resVar <> " []string") -> Just out
        GoAssign k (GoCall (GoVar "make") [ GoRaw { text }, _ ])
          | k == resVar && String.trim text == "[]string" -> Just out
        GoMutate k (GoCall (GoVar "make") [ GoRaw { text }, _ ])
          | k == resVar && String.trim text == "[]string" -> Just out
        GoForRange hdr loopBody -> do
          iVar <- parseRangeIndexVar hdr
          if String.contains (Pattern resVar) hdr then Nothing else pure unit
          { init, last } <- Array.unsnoc loopBody
          if Array.any (mentionsVar resVar) init then Nothing else pure unit
          elemExpr <- case last of
            GoMutate lhs rhs | lhs == (resVar <> "[" <> iVar <> "]") -> Just rhs
            _ -> Nothing
          if mentionsVar resVar elemExpr then Nothing else pure unit
          let writeElem = emitWriteExpr ctx localDefs elemExpr
          Just (Array.snoc out (GoForRange hdr (init <> emitSep iVar <> writeElem)))
        GoIfElse c y n -> do
          if mentionsVar resVar c then Nothing else pure unit
          y' <- rewriteStmts emitSep y
          n' <- rewriteStmts emitSep n
          Just (Array.snoc out (GoIfElse c y' n'))
        GoBlock ss -> do
          ss' <- rewriteStmts emitSep ss
          Just (Array.snoc out (GoBlock ss'))
        other ->
          if mentionsVar resVar other then Nothing
          else Just (Array.snoc out other)

  parseRangeIndexVar :: String -> Maybe String
  parseRangeIndexVar hdr = do
    idxComma <- String.indexOf (Pattern ",") hdr
    let iVar = String.trim (String.take idxComma hdr)
    if iVar /= "" && iVar /= "_" && not (String.contains (Pattern " ") iVar) && String.contains (Pattern ":= range ") hdr then
      Just iVar
    else Nothing

-- ---- Phase 3: Standalone JoinWith(sep, arrayMap(...)) Fusion ----

rewriteStandaloneJoinMaps :: Map String GoSymbol -> GoExpr -> GoExpr
rewriteStandaloneJoinMaps writerMap = go Map.empty
  where
  goStmts :: Map String LocalDef -> Array GoExpr -> Array GoExpr
  goStmts initDefs stmts = (foldl step { defs: initDefs, stack: [], out: [] } stmts).out
    where
    step st stmt = case stmt of
      GoRaw { text } ->
        let t = String.trim text
        in
          if t == "{" then
            { defs: st.defs, stack: Array.snoc st.stack st.defs, out: Array.snoc st.out stmt }
          else if t == "}" then
            case Array.unsnoc st.stack of
              Just { init, last } -> { defs: last, stack: init, out: Array.snoc st.out stmt }
              Nothing -> { defs: Map.empty, stack: [], out: Array.snoc st.out stmt }
          else if String.stripPrefix (Pattern "case ") t /= Nothing || t == "default:" || String.contains (Pattern "}") t then
            { defs: Map.empty, stack: st.stack, out: Array.snoc st.out stmt }
          else
            st { out = Array.snoc st.out stmt }
      GoAssign v rhs ->
        let
          rhs' = go st.defs rhs
          defs' = case matchLocalStrClosure rhs' of
            Just (Tuple p (Tuple pTy bodyStmts)) -> Map.insert v (LocalStrClosure p pTy bodyStmts) st.defs
            Nothing -> Map.delete v st.defs
        in st { defs = defs', out = Array.snoc st.out (GoAssign v rhs') }
      GoMutate k rhs ->
        st { defs = Map.delete k st.defs, out = Array.snoc st.out (GoMutate k (go st.defs rhs)) }
      other ->
        st { out = Array.snoc st.out (go st.defs other) }

  go :: Map String LocalDef -> GoExpr -> GoExpr
  go defs expr = case matchJoinWithMap expr of
    Just { sepExpr, mapStmts, resVar } ->
      let
        ctx :: WriterCtx
        ctx = { sbVar: "__wsb", sbIsPtr: false, writers: writerMap }
      in case rewriteArrayMapToWriter ctx defs sepExpr resVar mapStmts of
        Just fusedStmts ->
          GoCall
            (GoFuncBlock []
              ([ rawGo "var __wsb gopurs_runtime.StringBuilder" ]
                <> fusedStmts
                <> [ GoReturn (GoCall (GoSelector (GoVar "__wsb") "Finish") []) ])
              TypeString)
            []
        Nothing -> descend defs expr
    Nothing -> descend defs expr

  descend defs = case _ of
    GoBlock ss -> GoBlock (goStmts defs ss)
    GoFor lbl ss -> GoFor lbl (goStmts Map.empty ss)
    GoForRange hdr ss -> GoForRange hdr (goStmts Map.empty ss)
    GoIfElse c y n -> GoIfElse (go defs c) (goStmts defs y) (goStmts defs n)
    GoFuncBlock ps ss rt ->
      let defs' = foldl (\m (Tuple p _) -> Map.delete p m) defs ps
      in GoFuncBlock ps (goStmts defs' ss) rt
    GoFuncLit ps ss ret rt ->
      let
        defs' = foldl (\m (Tuple p _) -> Map.delete p m) defs ps
        ss' = goStmts defs' ss
      in GoFuncLit ps ss' (go defs' ret) rt
    GoIIFE k b e -> GoIIFE k (go defs b) (go (Map.delete k defs) e)
    GoLetRec bs e ->
      let defs' = foldl (\m (Tuple k _) -> Map.delete k m) defs bs
      in GoLetRec (map (\(Tuple k v) -> Tuple k (go defs' v)) bs) (go defs' e)
    other -> mapGoExprChildren (go defs) other

-- ---- Shared Small Helpers ----

calleeName :: GoExpr -> Maybe String
calleeName = case _ of
  GoRef (SymbolReference sym) -> Just sym.name
  GoRef (LocalReference name) -> Just name
  GoVar name -> Just name
  _ -> Nothing

matchFromCodePointArrayWrite :: GoExpr -> Maybe { method :: String, args :: Array GoExpr }
matchFromCodePointArrayWrite = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) args -> case fn of
    "StringFromCodePointArray" -> Just { method: "WriteCodePointArray", args }
    "StringFromCodePointArrayInt32" -> Just { method: "WriteCodePointArrayInt32", args }
    "StringFromCodePointArrayBytes" -> Just { method: "WriteCodePointArrayBytes", args }
    "StringFromCodePointArrayValues" -> Just { method: "WriteCodePointArrayValues", args }
    "StringFromCodePointArrayValue" -> Just { method: "WriteCodePointArrayValue", args }
    "StringFromCodePointArraySliceInt64" -> Just { method: "WriteCodePointSliceInt64", args }
    "StringFromCodePointArraySliceInt32" -> Just { method: "WriteCodePointSliceInt32", args }
    "StringFromCodePointArraySliceBytes" -> Just { method: "WriteCodePointSliceBytes", args }
    "StringFromCodePointArraySliceValues" -> Just { method: "WriteCodePointSliceValues", args }
    "StringFromCodePointArraySliceValue" -> Just { method: "WriteCodePointSliceValue", args }
    _ -> Nothing
  _ -> Nothing

isWriteCodePointMethod :: String -> Boolean
isWriteCodePointMethod = case _ of
  "WriteCodePointArray" -> true
  "WriteCodePointArrayInt32" -> true
  "WriteCodePointArrayBytes" -> true
  "WriteCodePointArrayValues" -> true
  "WriteCodePointArrayValue" -> true
  "WriteCodePointSliceInt64" -> true
  "WriteCodePointSliceInt32" -> true
  "WriteCodePointSliceBytes" -> true
  "WriteCodePointSliceValues" -> true
  "WriteCodePointSliceValue" -> true
  _ -> false

asciiByteOfLit :: String -> Maybe Int
asciiByteOfLit s = case SCU.toCharArray s of
  [ ch ] ->
    let code = Char.toCharCode ch
    in if code >= 0 && code < 128 then Just code else Nothing
  _ -> Nothing

isFailStringExpr :: GoExpr -> Boolean
isFailStringExpr = case _ of
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Fail") _) _ -> true
  GoCall (GoSelector (GoVar "gopurs_runtime") "Fail") _ -> true
  GoRaw { text } -> String.stripPrefix (Pattern "gopurs_runtime.Fail[string](") (String.trim text) /= Nothing
  _ -> false

emitFailReturn :: GoExpr -> Array GoExpr
emitFailReturn = case _ of
  GoRaw { text } -> [ rawGo ("_ = " <> String.trim text), rawGo "return" ]
  other -> [ GoMutate "_" other, rawGo "return" ]

matchLocalStrClosure :: GoExpr -> Maybe (Tuple String (Tuple GoType (Array GoExpr)))
matchLocalStrClosure = case _ of
  GoFuncBlock [ Tuple p pTy ] bodyStmts TypeString | p /= "_" ->
    Just (Tuple p (Tuple pTy bodyStmts))
  GoFuncLit [ Tuple p pTy ] stmts retExpr TypeString | p /= "_" ->
    Just (Tuple p (Tuple pTy (stmts <> [ GoReturn retExpr ])))
  _ -> Nothing

isPureParamStringExpr :: Set String -> GoExpr -> Boolean
isPureParamStringExpr params = go
  where
  go = case _ of
    GoString _ -> true
    GoInt _ -> true
    GoVar v -> Set.member v params
    GoConstructorAccess e _ _ _ _ -> go e
    GoSelector e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
      | fn == "ConcatString" || fn == "ConcatString3" || fn == "ConcatString4" ->
          Array.all go args
    GoCall fn [ a ] | calleeName fn == Just "Data_Show_ShowIntImpl" -> go a
    GoCall fn [ a ] | calleeName fn == Just "Data_Show_ShowNumberImpl" -> go a
    _ -> false

hasRawReturn :: GoExpr -> Boolean
hasRawReturn = go
  where
  go = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in t == "return" || String.stripPrefix (Pattern "return ") t /= Nothing
    GoBlock ss -> Array.any go ss
    GoIfElse c y n -> go c || Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    _ -> false

isMutated :: String -> GoExpr -> Boolean
isMutated target = go
  where
  go = case _ of
    GoMutate k _ -> k == target || String.stripPrefix (Pattern (target <> ".")) k /= Nothing || String.stripPrefix (Pattern (target <> "[")) k /= Nothing
    GoRaw { text } -> String.contains (Pattern (target <> " =")) text
    GoBlock ss -> Array.any go ss
    GoIfElse _ y n -> Array.any go y || Array.any go n
    GoFor _ ss -> Array.any go ss
    GoForRange _ ss -> Array.any go ss
    GoFuncBlock _ ss _ -> Array.any go ss
    GoFuncLit _ ss _ _ -> Array.any go ss
    _ -> false

mentionsVar :: String -> GoExpr -> Boolean
mentionsVar target = has
  where
  has = case _ of
    GoVar x -> x == target
    GoRaw { text } -> String.contains (Pattern target) text
    GoAssign k e -> k == target || has e
    GoMutate k e -> String.contains (Pattern target) k || has e
    GoForRange hdr ss -> String.contains (Pattern target) hdr || Array.any has ss
    GoFuncBlock ps ss _ -> Array.any (\(Tuple p _) -> p == target) ps || Array.any has ss
    GoFuncLit ps ss ret _ -> Array.any (\(Tuple p _) -> p == target) ps || Array.any has ss || has ret
    GoIIFE k b e -> k == target || has b || has e
    GoLetRec bs e -> Array.any (\(Tuple k v) -> k == target || has v) bs || has e
    other -> anyGoExprChild has other

-- ---- Pure-Guard Phi-Return Sinking (e.g. formatJsonNumber) ----

type PureGuardPhi =
  { prefix :: Array GoExpr
  , tmpVar :: String
  , branchStmts :: Array GoExpr
  , labelStmt :: Array GoExpr
  , resVar :: String
  , cond :: GoExpr
  , thenExpr :: GoExpr
  , fastBranch :: Array GoExpr
  , phiExprs :: Array GoExpr
  }

-- | Recognize a tail sequence of the form:
-- |   <prefix...>
-- |   var __tN string
-- |   <branch statements assigning __tN = e_i [; goto end_branch_N]>
-- |   [end_branch_N:]
-- |   resVar := __tN
-- |   [_ = resVar]
-- |   { if cond { return thenExpr } }
-- |   { return resVar }
-- | where `cond` is pure and independent of `__tN` / `resVar`.
matchPureGuardPhi :: Array GoExpr -> Maybe PureGuardPhi
matchPureGuardPhi stmts = do
  let len = Array.length stmts
  -- Peel trailing `{ return resVar }` or `return resVar`
  Tuple beforeRet resVar <- peelTailReturnVar stmts len
  -- Peel preceding `{ if cond { return thenExpr } }` or `if cond { return thenExpr }`
  Tuple beforeIf { cond, thenExpr } <- peelTailGuardIf stmts beforeRet
  -- Peel optional `_ = resVar`
  let beforeDiscard = peelOptionalDiscardVar resVar stmts beforeIf
  -- Peel `resVar := tmpVar`
  Tuple beforeAssign tmpVar <- peelAssignFromVar resVar stmts beforeDiscard
  if tmpVar == resVar || not (isPureGuardExpr cond) || mentionsVar tmpVar cond || mentionsVar resVar cond then
    Nothing
  else do
    -- Optional label `end_branch_N:`
    Tuple bodyEnd mbLabel <- peelOptionalLabel stmts beforeAssign
    -- Find matching `var tmpVar string` declaration
    declIdx <- findStringVarDecl tmpVar stmts (bodyEnd - 1) 0
    let
      prefix = Array.slice 0 declIdx stmts
      branchStmts = Array.slice (declIdx + 1) bodyEnd stmts
      labelStmt = case mbLabel of
        Just l -> [ rawGo l.declText ]
        Nothing -> []
    if Array.null branchStmts || not (tmpOnlyWrittenInBranch tmpVar branchStmts) then
      Nothing
    else do
      { rewritten, exprs } <- rewritePhiBranchToReturns tmpVar (map _.name mbLabel) branchStmts
      let
        noDanglingGoto = case mbLabel of
          Nothing -> true
          Just l -> not (Array.any (mentionsGotoLabel l.name) rewritten)
      if noDanglingGoto && not (Array.null exprs) then
        Just
          { prefix
          , tmpVar
          , branchStmts
          , labelStmt
          , resVar
          , cond
          , thenExpr
          , fastBranch: rewritten
          , phiExprs: exprs
          }
      else
        Nothing
  where
  peelTailReturnVar arr endIdx =
    if endIdx >= 1 then case Array.index arr (endIdx - 1) of
      Just (GoReturn (GoVar v)) -> Just (Tuple (endIdx - 1) v)
      Just (GoRaw { text }) | String.trim text == "}" && endIdx >= 3 ->
        case Array.index arr (endIdx - 2), Array.index arr (endIdx - 3) of
          Just (GoReturn (GoVar v)), Just (GoRaw { text: tOpen }) | String.trim tOpen == "{" ->
            Just (Tuple (endIdx - 3) v)
          _, _ -> Nothing
      _ -> Nothing
    else Nothing

  peelTailGuardIf arr endIdx =
    if endIdx >= 1 then case Array.index arr (endIdx - 1) of
      Just (GoIfElse cond [ GoReturn thenExpr ] []) ->
        Just (Tuple (endIdx - 1) { cond, thenExpr })
      Just (GoRaw { text }) | String.trim text == "}" && endIdx >= 3 ->
        case Array.index arr (endIdx - 2), Array.index arr (endIdx - 3) of
          Just (GoIfElse cond [ GoReturn thenExpr ] []), Just (GoRaw { text: tOpen }) | String.trim tOpen == "{" ->
            Just (Tuple (endIdx - 3) { cond, thenExpr })
          _, _ -> Nothing
      _ -> Nothing
    else Nothing

  peelOptionalDiscardVar v arr endIdx =
    if endIdx >= 1 then case Array.index arr (endIdx - 1) of
      Just (GoMutate "_" (GoVar u)) | u == v -> endIdx - 1
      _ -> endIdx
    else endIdx

  peelAssignFromVar v arr endIdx =
    if endIdx >= 1 then case Array.index arr (endIdx - 1) of
      Just (GoAssign lhs (GoVar rhs)) | lhs == v -> Just (Tuple (endIdx - 1) rhs)
      _ -> Nothing
    else Nothing

  peelOptionalLabel arr endIdx =
    if endIdx >= 1 then case Array.index arr (endIdx - 1) of
      Just (GoRaw { text }) ->
        let t = String.trim text
        in case String.stripSuffix (Pattern ":") t of
          Just nm | isSimpleIdent nm && nm /= "default" ->
            Just (Tuple (endIdx - 1) (Just { name: nm, declText: t }))
          _ -> Just (Tuple endIdx Nothing)
      _ -> Just (Tuple endIdx Nothing)
    else Just (Tuple endIdx Nothing)

  findStringVarDecl tmp arr idx depth
    | idx < 0 = Nothing
    | otherwise = case Array.index arr idx of
        Nothing -> Nothing
        Just (GoRaw { text }) ->
          let
            t = String.trim text
            nextDepth = depth - rawBraceDeltaStr t
          in
            if depth == 0 && t == ("var " <> tmp <> " string") then Just idx
            else if nextDepth < 0 then Nothing
            else findStringVarDecl tmp arr (idx - 1) nextDepth
        _ -> findStringVarDecl tmp arr (idx - 1) depth

  rawBraceDeltaStr text = go 0 0
    where
    len = SCU.length text
    go i acc
      | i >= len = acc
      | otherwise = case SCU.charAt i text of
          Just '{' -> go (i + 1) (acc + 1)
          Just '}' -> go (i + 1) (acc - 1)
          _ -> go (i + 1) acc

  tmpOnlyWrittenInBranch tmp = Array.all check
    where
    check = case _ of
      GoMutate lhs rhs -> not (mentionsVar tmp rhs) && (lhs == tmp || not (containsIdent tmp lhs))
      GoBlock ss -> Array.all check ss
      GoIfElse c y n -> not (mentionsVar tmp c) && Array.all check y && Array.all check n
      GoFor _ ss -> Array.all check ss
      GoForRange h ss -> not (containsIdent tmp h) && Array.all check ss
      other -> not (mentionsVar tmp other)

  mentionsGotoLabel lbl = go
    where
    pat = Pattern ("goto " <> lbl)
    go = case _ of
      GoRaw { text } -> String.contains pat text
      GoBlock ss -> Array.any go ss
      GoIfElse _ y n -> Array.any go y || Array.any go n
      GoFor _ ss -> Array.any go ss
      GoForRange _ ss -> Array.any go ss
      _ -> false

  rewritePhiBranchToReturns tmp mbLbl arr = go true arr
    where
    isGotoLbl = case mbLbl of
      Just lbl -> case _ of
        GoRaw { text } -> String.trim text == ("goto " <> lbl)
        _ -> false
      Nothing -> const false

    go isTail xs = step 0 [] []
      where
      n = Array.length xs
      onlyCloseAfter k =
        let
          chk j
            | j >= n = true
            | otherwise = case Array.index xs j of
                Just (GoRaw { text }) | let t = String.trim text in t == "}" || t == "} }" -> chk (j + 1)
                _ -> false
        in chk (k + 1)
      step i outAcc exprAcc
        | i >= n = Just { rewritten: outAcc, exprs: exprAcc }
        | otherwise = case Array.index xs i of
            Nothing -> Just { rewritten: outAcc, exprs: exprAcc }
            Just s -> case s of
              GoMutate lhs rhs | lhs == tmp ->
                if i + 1 < n && (case Array.index xs (i + 1) of
                    Just nxt -> isGotoLbl nxt
                    Nothing -> false) then
                  step (i + 2) (Array.snoc outAcc (GoReturn rhs)) (Array.snoc exprAcc rhs)
                else if isTail && onlyCloseAfter i then
                  step (i + 1) (Array.snoc outAcc (GoReturn rhs)) (Array.snoc exprAcc rhs)
                else
                  Nothing
              GoIfElse c y nArms -> do
                let armTail = isTail && onlyCloseAfter i
                ry <- go armTail (flattenBlocks y)
                rn <- go armTail (flattenBlocks nArms)
                step (i + 1) (Array.snoc outAcc (GoIfElse c ry.rewritten rn.rewritten)) (exprAcc <> ry.exprs <> rn.exprs)
              GoBlock sub -> do
                rsub <- go (isTail && onlyCloseAfter i) (flattenBlocks sub)
                step (i + 1) (outAcc <> rsub.rewritten) (exprAcc <> rsub.exprs)
              other ->
                step (i + 1) (Array.snoc outAcc other) exprAcc

isPureGuardExpr :: GoExpr -> Boolean
isPureGuardExpr = go
  where
  go = case _ of
    GoVar _ -> true
    GoInt _ -> true
    GoString _ -> true
    GoRaw { text } ->
      let t = String.trim text
      in t == "true" || t == "false" || isSimpleNumeric t
    GoPrefixOp op e | op == "!" || op == "-" -> go e
    GoBinOp op l r
      | op == "&&" || op == "||" || op == "==" || op == "!=" || op == "<" || op == "<=" || op == ">" || op == ">=" ->
          go l && go r
    GoSelector e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoCall (GoSelector (GoVar "math") fn) args
      | fn == "Floor" || fn == "Ceil" || fn == "Trunc" || fn == "Abs" || fn == "IsNaN" || fn == "IsInf" ->
          Array.all go args
    GoCall (GoVar fn) [ a ]
      | fn == "int64" || fn == "float64" || fn == "len" -> go a
    _ -> false

  isSimpleNumeric t =
    not (String.null t)
      && Array.all (\c -> (c >= '0' && c <= '9') || c == '.' || c == '-' || c == 'e' || c == 'E' || c == '+') (SCU.toCharArray t)

collectPureDefs :: Set String -> Map String GoExpr -> Array GoExpr -> Map String GoExpr
collectPureDefs unmutatedParams = foldl step
  where
  step acc = case _ of
    GoAssign v rhs | isPureParamStringExpr unmutatedParams rhs ->
      Map.insert v rhs acc
    GoMutate k _ -> Map.delete k acc
    _ -> acc

collectLocalStrExprs :: Map String LocalDef -> Map String GoExpr
collectLocalStrExprs m = Map.fromFoldable $ Array.mapMaybe
  (\(Tuple k v) -> case v of
    LocalStrExpr e -> Just (Tuple k e)
    _ -> Nothing)
  (Map.toUnfoldable m :: Array (Tuple String LocalDef))

-- | Substitute pure `LocalStrExpr` variables when passed as arguments inside a
-- | cold branch (so the outer binding becomes dead on the hot path).
inlinePureVarsInArgs :: Map String GoExpr -> Array GoExpr -> Array GoExpr
inlinePureVarsInArgs pureDefs = map rw
  where
  rw = case _ of
    GoReturn e@(GoVar _) -> GoReturn e
    GoReturn e -> GoReturn (substInArgs e)
    GoBlock ss -> GoBlock (map rw ss)
    GoIfElse c y n -> GoIfElse c (map rw y) (map rw n)
    other -> other

  substInArgs = case _ of
    GoCall fn args -> GoCall fn (map substExpr args)
    other -> other

  substExpr = case _ of
    GoVar v -> case Map.lookup v pureDefs of
      Just defExpr -> defExpr
      Nothing -> GoVar v
    other -> mapGoExprChildren substExpr other

-- | Sink pure `v := rhs` bindings from `prefix` into `slow` when `v` is never
-- | mentioned in `fastBranch` (only in `slow`) and not referenced by later
-- | prefix statements.
sinkPureDefsIntoSlow
  :: Set String
  -> Array GoExpr
  -> Array GoExpr
  -> Array GoExpr
  -> { prefix :: Array GoExpr, slow :: Array GoExpr }
sinkPureDefsIntoSlow unmutatedParams prefix fastBranch slow =
  go [] [] prefix
  where
  go kept sunk rem = case Array.uncons rem of
    Nothing -> { prefix: kept, slow: sunk <> slow }
    Just { head: stmt, tail: rest } -> case stmt of
      GoAssign v rhs | isPureParamStringExpr unmutatedParams rhs ->
        let
          Tuple hasDiscard tailRest = case Array.uncons rest of
            Just { head: GoMutate "_" (GoVar u), tail: t2 } | u == v -> Tuple true t2
            _ -> Tuple false rest
        in
          if not (Array.any (mentionsVar v) tailRest)
            && not (Array.any (mentionsVar v) fastBranch)
            && Array.any (mentionsVar v) slow then
            let
              moved = if hasDiscard then [ stmt, GoMutate "_" (GoVar v) ] else [ stmt ]
            in
              go kept (sunk <> moved) (if hasDiscard then tailRest else rest)
          else
            go (Array.snoc kept stmt) sunk rest
      _ ->
        go (Array.snoc kept stmt) sunk rest

-- ---- Phase 2b: Optional String Writer Companions (`WriteOpt_<F>`) ----

type OptCandidateFn =
  { name :: GoSymbol
  , writerSym :: GoSymbol
  , params :: Array (Tuple String GoType)
  , optBody :: GoExpr
  }

isOptStringStructType :: GoType -> Boolean
isOptStringStructType = case _ of
  TypeStructValue _ [ TypeString, TypeBool ] -> true
  _ -> false

matchOptReturn :: GoExpr -> Maybe (Maybe GoExpr)
matchOptReturn = case _ of
  GoStructValue _ _ [ strExpr, GoRaw { text } ]
    | String.trim text == "true" -> Just (Just strExpr)
    | String.trim text == "false" && isEmptyStringZero strExpr -> Just Nothing
  _ -> Nothing
  where
  isEmptyStringZero = case _ of
    GoString "" -> true
    GoRaw { text } -> String.trim text == "\"\""
    _ -> false

isFailOptExpr :: GoExpr -> Boolean
isFailOptExpr = case _ of
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "Fail") _) _ -> true
  GoCall (GoSelector (GoVar "gopurs_runtime") "Fail") _ -> true
  GoRaw { text } ->
    let t = String.trim text
    in String.stripPrefix (Pattern "gopurs_runtime.Fail[struct{V0 string; V1 bool}](") t /= Nothing
  _ -> false

analyzeOptCandidate :: Set String -> Map String GoSymbol -> GoDecl -> Maybe (Tuple String OptCandidateFn)
analyzeOptCandidate existingNames writerMap = case _ of
  GoFunctionDecl fn
    | isOptStringStructType fn.result
    , Just suffix <- String.stripPrefix (Pattern "Call_") fn.name.name
    , not (String.contains (Pattern "___gopurs_cold_") fn.name.name)
    , not (Array.any (\(Tuple p _) -> p == "__wsb") fn.params)
    , not (mentionsVar "__wsb" fn.body) ->
        let
          writerName = "WriteOpt_" <> suffix
        in
          if Set.member writerName existingNames then Nothing
          else
            let
              paramSet = Set.fromFoldable (map fst fn.params)
              optBody = TailReturnPass.optimizeWithParams paramSet fn.body
            in
              if hasRawReturn optBody then Nothing
              else
                let check = checkOptBody writerMap optBody
                in
                  if check.ok && check.beneficial then
                    Just $ Tuple fn.name.name
                      { name: fn.name
                      , writerSym: fn.name { name = writerName }
                      , params: fn.params
                      , optBody
                      }
                  else Nothing
  _ -> Nothing
  where
  checkOptBody wMap = go
    where
    combine a b = { ok: a.ok && b.ok, beneficial: a.beneficial || b.beneficial }
    go = case _ of
      GoReturn e -> case matchOptReturn e of
        Just (Just strExpr) -> { ok: true, beneficial: isOptWriteBeneficial wMap strExpr }
        Just Nothing -> { ok: true, beneficial: false }
        Nothing ->
          if isFailOptExpr e then { ok: true, beneficial: false }
          else { ok: false, beneficial: false }
      GoBlock ss -> foldl (\acc s -> combine acc (go s)) { ok: true, beneficial: false } ss
      GoIfElse _ y n ->
        combine
          (foldl (\acc s -> combine acc (go s)) { ok: true, beneficial: false } y)
          (foldl (\acc s -> combine acc (go s)) { ok: true, beneficial: false } n)
      GoFor _ ss -> foldl (\acc s -> combine acc (go s)) { ok: true, beneficial: false } ss
      GoForRange _ ss -> foldl (\acc s -> combine acc (go s)) { ok: true, beneficial: false } ss
      GoFuncBlock _ _ _ -> { ok: true, beneficial: false }
      GoFuncLit _ _ _ _ -> { ok: true, beneficial: false }
      _ -> { ok: true, beneficial: false }

  isOptWriteBeneficial wMap = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) _
      | fn == "ConcatString" || fn == "ConcatString3" || fn == "ConcatString4" -> true
    GoCall fn [ _ ] | calleeName fn == Just "Data_Show_ShowIntImpl" -> true
    GoCall fn [ _ ] | calleeName fn == Just "Data_Show_ShowNumberImpl" -> true
    GoCall fn _ | Just nm <- calleeName fn, Map.member nm wMap -> true
    _ -> false

buildOptWriterDecl :: Map String GoSymbol -> OptCandidateFn -> GoDecl
buildOptWriterDecl writerMap cand =
  let
    ctx :: WriterCtx
    ctx = { sbVar: "__wsb", sbIsPtr: true, writers: writerMap }

    rwStmts xs = Array.concatMap rwStmt xs
    rwStmt = case _ of
      GoReturn e -> case matchOptReturn e of
        Just (Just strExpr) -> emitWriteExpr ctx Map.empty strExpr <> [ GoReturn (rawGo "true") ]
        Just Nothing -> [ GoReturn (rawGo "false") ]
        Nothing ->
          if isFailOptExpr e then [ GoMutate "_" e, GoReturn (rawGo "false") ]
          else [ GoReturn (rawGo "false") ]
      GoBlock ss -> [ GoBlock (rwStmts ss) ]
      GoIfElse c y n -> [ GoIfElse c (rwStmts y) (rwStmts n) ]
      GoFor lbl ss -> [ GoFor lbl (rwStmts ss) ]
      GoForRange hdr ss -> [ GoForRange hdr (rwStmts ss) ]
      other -> [ other ]

    body' = case cand.optBody of
      GoBlock ss -> GoBlock (rwStmts ss)
      other -> GoBlock (rwStmt other)
  in
    GoFunctionDecl
      { name: cand.writerSym
      , params: Array.cons (Tuple "__wsb" (TypeInterface "*gopurs_runtime.StringBuilder")) cand.params
      , result: TypeBool
      , body: body'
      }

-- ---- Phase 3b: Module-Wide Builder Call & WriteOpt Fusion ----

collectDeclSbVars :: Array (Tuple String GoType) -> GoExpr -> Map String Boolean
collectDeclSbVars params body =
  let
    fromParams = foldl
      (\m (Tuple p ty) -> case ty of
        TypeInterface "*gopurs_runtime.StringBuilder" | p /= "_" -> Map.insert p true m
        _ -> m)
      Map.empty
      params
  in
    foldl (\m v -> Map.insert v false m) fromParams (findAllLocalSbs body)
  where
  findAllLocalSbs = go
    where
    go = case _ of
      GoRaw { text } -> case parseDecl (String.trim text) of
        Just v -> [ v ]
        Nothing -> []
      other -> foldGoExprChildren (\acc c -> acc <> go c) [] other
    parseDecl t = do
      rest <- String.stripPrefix (Pattern "var ") t
      v <- String.stripSuffix (Pattern " gopurs_runtime.StringBuilder") rest
      if isSimpleIdent v then Just v else Nothing

rewriteBuilderCallsInDecl :: Map String GoSymbol -> Map String GoSymbol -> GoDecl -> GoDecl
rewriteBuilderCallsInDecl writerMap optWriterMap = case _ of
  GoFunctionDecl fn ->
    let sbVars = collectDeclSbVars fn.params fn.body
    in
      if Map.isEmpty sbVars then GoFunctionDecl fn
      else GoFunctionDecl (fn { body = rewriteBuilderExpr writerMap optWriterMap sbVars fn.body })
  GoCachedValue b ->
    let sbVars = collectDeclSbVars [] b.expression
    in
      if Map.isEmpty sbVars then GoCachedValue b
      else GoCachedValue (b { expression = rewriteBuilderExpr writerMap optWriterMap sbVars b.expression })
  other -> other

rewriteBuilderExpr
  :: Map String GoSymbol
  -> Map String GoSymbol
  -> Map String Boolean
  -> GoExpr
  -> GoExpr
rewriteBuilderExpr writerMap optWriterMap sbVars = rwExpr
  where
  rwExpr = case _ of
    GoBlock ss -> GoBlock (rwStmts (flattenBlocks ss))
    GoIfElse c y n -> GoIfElse c (rwStmts (flattenBlocks y)) (rwStmts (flattenBlocks n))
    GoFor lbl ss -> GoFor lbl (rwStmts (flattenBlocks ss))
    GoForRange hdr ss -> GoForRange hdr (rwStmts (flattenBlocks ss))
    GoFuncBlock ps ss retTy -> GoFuncBlock ps (rwStmts (flattenBlocks ss)) retTy
    GoFuncLit ps ss ret retTy -> GoFuncLit ps (rwStmts (flattenBlocks ss)) (rwExpr ret) retTy
    other -> mapGoExprChildren rwExpr other

  rwStmts :: Array GoExpr -> Array GoExpr
  rwStmts stmts =
    let
      step0 = fuseOptPhiTrees stmts
      step1 = rwWriteStrings step0
    in
      if Map.isEmpty optWriterMap then step1
      else fuseWriteOpts step1

  -- Stream unboxed `Maybe String` (`struct{V0 string; V1 bool}`) phi trees
  -- directly into a `StringBuilder` when their sole consumer is
  -- `if alias.V1 { sb.WriteString(alias.V0); ... }`.
  parseOptPhiVarDecl :: String -> Maybe String
  parseOptPhiVarDecl t = do
    rest <- String.stripPrefix (Pattern "var ") t
    v <- String.stripSuffix (Pattern " struct{V0 string; V1 bool}") rest
    if isSimpleIdent v then Just v else Nothing

  fuseOptPhiTrees :: Array GoExpr -> Array GoExpr
  fuseOptPhiTrees stmts = go 0 []
    where
    len = Array.length stmts
    go i acc
      | i >= len = acc
      | otherwise = case tryFuseOptPhiAt stmts i of
          Just { nextIdx, replacement } -> go nextIdx (acc <> replacement)
          Nothing -> case Array.index stmts i of
            Nothing -> acc
            Just stmt -> go (i + 1) (Array.snoc acc stmt)

  tryFuseOptPhiAt :: Array GoExpr -> Int -> Maybe { nextIdx :: Int, replacement :: Array GoExpr }
  tryFuseOptPhiAt stmts i = do
    text <- case Array.index stmts i of
      Just (GoRaw r) -> Just r.text
      _ -> Nothing
    rootPhi <- parseOptPhiVarDecl (String.trim text)
    let len = Array.length stmts
    -- Locate the consumer `if alias.V1 { [tmp := alias.V0;] sb.WriteString(...); ... }`
    found <- findPhiConsumer rootPhi stmts (i + 1) len
    let
      midStmts = Array.slice (i + 1) found.midEnd stmts
      restAfter = Array.slice found.nextIdx len stmts
    if Array.null midStmts then Nothing else pure unit
    -- Never allow loops, closures, returns, or any mention of `sbName` inside `midStmts`.
    if Array.any (mentionsVar found.sbName) midStmts || Array.any hasForbiddenPhiConstruct midStmts then
      Nothing
    else pure unit
    -- Collect the transitive set of `struct{V0 string; V1 bool}` phi vars in `midStmts`.
    let
      allDecls = collectPhiDecls midStmts
      phiVars = collectPhiTreeVars (Set.singleton rootPhi) allDecls midStmts
      allTracked = Set.insert found.aliasVar phiVars
    -- Verify every phi var is ONLY used as a struct{V0 string; V1 bool} phi assignment,
    -- never escapes, and never appears outside `midStmts` + consumer header.
    if not (Array.all (verifyPhiStmt phiVars) midStmts)
      || Array.any (\v -> Array.any (mentionsVar v) found.restYes || Array.any (mentionsVar v) found.noStmts || Array.any (mentionsVar v) restAfter) (Array.fromFoldable allTracked)
      || not (checkPhiNoOverwrite phiVars midStmts) then
      Nothing
    else do
      isPtr <- Map.lookup found.sbName sbVars
      let
        sbCtx = { sbVar: found.sbName, sbIsPtr: isPtr, writers: writerMap }
        rewrittenMid = rwStmts (rewritePhiStmts sbCtx phiVars midStmts)
        rewrittenYes = rwStmts found.restYes
        rewrittenNo = rwStmts found.noStmts
        aliasStmts =
          if found.aliasVar == rootPhi then []
          else [ GoAssign found.aliasVar (GoVar rootPhi) ]
        newIf = GoIfElse (GoVar found.aliasVar) rewrittenYes rewrittenNo
        ifWrapped = if found.braced then [ rawGo "{", newIf, rawGo "}" ] else [ newIf ]
      Just
        { nextIdx: found.nextIdx
        , replacement:
            [ rawGo ("var " <> rootPhi <> " bool") ]
              <> rewrittenMid
              <> found.labelStmts
              <> aliasStmts
              <> found.interveningVarDecls
              <> ifWrapped
        }

  findPhiConsumer rootPhi stmts idx len
    | idx >= len = Nothing
    | otherwise =
        case tryMatchConsumerAt rootPhi stmts idx of
          Just hit -> Just hit
          Nothing -> findPhiConsumer rootPhi stmts (idx + 1) len

  matchFieldOf :: String -> GoExpr -> Maybe String
  matchFieldOf fld = case _ of
    GoSelector (GoVar v) f | f == fld -> Just v
    GoStructAccess (GoVar v) f | f == fld -> Just v
    _ -> Nothing

  isDiscardStmt :: String -> GoExpr -> Boolean
  isDiscardStmt v = case _ of
    GoMutate "_" (GoVar u) -> u == v
    GoRaw { text } -> String.trim text == ("_ = " <> v)
    _ -> false

  isZeroVarDecl :: GoExpr -> Boolean
  isZeroVarDecl = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in String.stripPrefix (Pattern "var ") t /= Nothing
        && not (String.contains (Pattern "=") t)
        && not (String.contains (Pattern "\n") t)
    _ -> false

  tryMatchConsumerAt rootPhi stmts ifIdx = do
    ifInfo <- matchOptionalBracedIf stmts ifIdx
    aliasVar <- matchFieldOf "V1" ifInfo.cond
    -- Walk backward from `ifIdx` over any zero-init `var __tN Type` decls,
    -- optional `_ = alias`, optional `alias := rootPhi`, optional label.
    let
      peelVarDecls k acc =
        if k <= 0 then Tuple k acc
        else case Array.index stmts (k - 1) of
          Just s | isZeroVarDecl s && not (mentionsVar aliasVar s) && not (mentionsVar rootPhi s) ->
            peelVarDecls (k - 1) (Array.cons s acc)
          _ -> Tuple k acc
      Tuple idxBeforeVars interveningVarDecls = peelVarDecls ifIdx []
      idxBeforeDisc = case Array.index stmts (idxBeforeVars - 1) of
        Just s | isDiscardStmt aliasVar s -> idxBeforeVars - 1
        _ -> idxBeforeVars
    Tuple idxBeforeAlias okAlias <-
      if aliasVar == rootPhi then Just (Tuple idxBeforeDisc true)
      else case Array.index stmts (idxBeforeDisc - 1) of
        Just (GoAssign lhs (GoVar rhs)) | lhs == aliasVar && rhs == rootPhi -> Just (Tuple (idxBeforeDisc - 1) true)
        _ -> Nothing
    if not okAlias then Nothing else pure unit
    let
      Tuple midEnd labelStmts = case Array.index stmts (idxBeforeAlias - 1) of
        Just s@(GoRaw { text }) | String.stripSuffix (Pattern ":") (String.trim text) /= Nothing && isSimpleIdent (String.take (String.length (String.trim text) - 1) (String.trim text)) ->
          Tuple (idxBeforeAlias - 1) [ s ]
        _ -> Tuple idxBeforeAlias []
    -- Match leading `sb.WriteString(alias.V0)` (or `tmp := alias.V0; [_ = tmp;] sb.WriteString(tmp)`) in `ifInfo.yes`.
    { sbName, restYes } <- matchLeadingPhiWrite aliasVar ifInfo.yes
    if Array.any (mentionsVar sbName) interveningVarDecls then Nothing else pure unit
    Just
      { midEnd
      , labelStmts
      , interveningVarDecls
      , aliasVar
      , sbName
      , restYes
      , noStmts: ifInfo.no
      , braced: ifInfo.braced
      , nextIdx: ifInfo.nextIdx
      }

  matchLeadingPhiWrite aliasVar yesStmts = case Array.index yesStmts 0 of
    Just (GoCall (GoSelector (GoVar sbName) "WriteString") [ arg ])
      | matchFieldOf "V0" arg == Just aliasVar && Map.member sbName sbVars ->
          Just { sbName, restYes: Array.slice 1 (Array.length yesStmts) yesStmts }
    Just (GoAssign tmp arg)
      | matchFieldOf "V0" arg == Just aliasVar && isSimpleIdent tmp ->
          let
            idx1 = skipOptionalDiscard tmp yesStmts 1
          in case Array.index yesStmts idx1 of
            Just (GoCall (GoSelector (GoVar sbName) "WriteString") [ GoVar u ])
              | u == tmp && Map.member sbName sbVars ->
                  let rest = Array.slice (idx1 + 1) (Array.length yesStmts) yesStmts
                  in if Array.any (mentionsVar tmp) rest then Nothing
                     else Just { sbName, restYes: rest }
            _ -> Nothing
    _ -> Nothing

  hasForbiddenPhiConstruct = case _ of
    GoFor _ _ -> true
    GoForRange _ _ -> true
    GoReturn _ -> true
    GoFuncBlock _ _ _ -> true
    GoFuncLit _ _ _ _ -> true
    GoIIFE _ _ _ -> true
    GoLetRec _ _ -> true
    GoRaw { text } ->
      let t = String.trim text
      in t == "return" || String.stripPrefix (Pattern "return ") t /= Nothing
    other -> anyGoExprChild hasForbiddenPhiConstruct other

  collectPhiDecls stmts = foldl go Set.empty stmts
    where
    go acc = case _ of
      GoRaw { text } -> case parseOptPhiVarDecl (String.trim text) of
        Just v -> Set.insert v acc
        Nothing -> acc
      other -> foldGoExprChildren go acc other

  collectPhiTreeVars initial allDecls stmts = fixpoint initial
    where
    fixpoint cur =
      let next = foldl scan cur stmts
      in if Set.size next == Set.size cur then cur else fixpoint next
    scan acc = case _ of
      GoMutate lhs (GoVar rhs)
        | Set.member lhs acc && Set.member rhs allDecls -> Set.insert rhs acc
      other -> foldGoExprChildren scan acc other

  verifyPhiStmt phiVars = go
    where
    mentionsPhi e = Array.any (\v -> mentionsVar v e) (Array.fromFoldable phiVars)
    go = case _ of
      GoRaw { text } ->
        let t = String.trim text
        in case parseOptPhiVarDecl t of
          Just v | Set.member v phiVars -> true
          _ -> not (Array.any (\v -> String.contains (Pattern v) t) (Array.fromFoldable phiVars))
      GoMutate lhs rhs | Set.member lhs phiVars -> case rhs of
        GoVar u | Set.member u phiVars -> true
        _ -> case matchOptReturn rhs of
          Just (Just strExpr) -> not (mentionsPhi strExpr)
          Just Nothing -> true
          Nothing -> false
      GoMutate "_" (GoVar v) | Set.member v phiVars -> true
      GoMutate lhs rhs ->
        not (Array.any (\v -> String.contains (Pattern v) lhs) (Array.fromFoldable phiVars)) && not (mentionsPhi rhs)
      GoAssign lhs rhs ->
        not (Set.member lhs phiVars) && not (mentionsPhi rhs)
      GoBlock ss -> Array.all go (flattenBlocks ss)
      GoIfElse c y n -> not (mentionsPhi c) && Array.all go (flattenBlocks y) && Array.all go (flattenBlocks n)
      other -> not (mentionsPhi other)

  -- Forward check ensuring at most one `Just strExpr` leaf write executes on any path,
  -- and no subsequent `Nothing` write can occur after a `Just` write.
  checkPhiNoOverwrite phiVars stmts =
    let
      -- Phase: 0 = Unreachable, 1 = Clean (no sb write), 2 = Written (Just emitted), 3 = Invalid
      joinP a b
        | a == 0 = b
        | b == 0 = a
        | a == 3 || b == 3 = 3
        | a == 2 || b == 2 = 2
        | otherwise = 1
      rawDelta txt = goD 0 0
        where
        n = SCU.length txt
        goD k d
          | k >= n = d
          | otherwise = case SCU.charAt k txt of
              Just '{' -> goD (k + 1) (d + 1)
              Just '}' -> goD (k + 1) (d - 1)
              _ -> goD (k + 1) d
      stepSeq st0 xs = goS 0 0 [] st0 (flattenBlocks xs)
        where
        goS idx depth sw st arr
          | st.p == 3 || idx >= Array.length arr = st
          | otherwise = case Array.index arr idx of
              Nothing -> st
              Just s -> case s of
                GoRaw { text } ->
                  let
                    t = String.trim text
                    nd = depth + rawDelta t
                  in
                    if String.contains (Pattern "switch ") t && String.contains (Pattern "{") t then
                      goS (idx + 1) nd (Array.snoc sw { pre: st.p, out: 0, hasDef: false, active: false, d: nd }) st arr
                    else if String.stripPrefix (Pattern "case ") t /= Nothing || t == "default:" then
                      case Array.unsnoc sw of
                        Just { init, last } | depth == last.d ->
                          let
                            nextOut = if last.active then joinP last.out st.p else last.out
                            nextLast = last { out = nextOut, hasDef = last.hasDef || t == "default:", active = true }
                          in goS (idx + 1) nd (Array.snoc init nextLast) (st { p = last.pre }) arr
                        _ -> st { p = 3 }
                    else if nd < depth && not (Array.null sw) then
                      let Tuple sw' st' = popSw nd sw st
                      in goS (idx + 1) nd sw' st' arr
                    else case String.stripPrefix (Pattern "goto ") t of
                      Just lbl | isSimpleIdent (String.trim lbl) ->
                        let
                          l = String.trim lbl
                          prev = fromMaybe 0 (Map.lookup l st.lbls)
                        in if Set.member l st.seen then st { p = 3 }
                           else goS (idx + 1) nd sw (st { lbls = Map.insert l (joinP prev st.p) st.lbls, p = 0 }) arr
                      _ -> case String.stripSuffix (Pattern ":") t of
                        Just lbl | isSimpleIdent lbl && lbl /= "default" ->
                          let inc = fromMaybe 0 (Map.lookup lbl st.lbls)
                          in goS (idx + 1) nd sw (st { seen = Set.insert lbl st.seen, p = joinP st.p inc }) arr
                        _ -> goS (idx + 1) nd sw st arr
                GoMutate lhs rhs | Set.member lhs phiVars -> case rhs of
                  GoVar u | Set.member u phiVars -> goS (idx + 1) depth sw st arr
                  _ -> case matchOptReturn rhs of
                    Just (Just _) ->
                      if st.p == 1 then goS (idx + 1) depth sw (st { p = 2 }) arr
                      else if st.p == 0 then goS (idx + 1) depth sw st arr
                      else st { p = 3 }
                    Just Nothing ->
                      if st.p == 1 || st.p == 0 then goS (idx + 1) depth sw st arr
                      else st { p = 3 }
                    Nothing -> st { p = 3 }
                GoBlock ss -> goS (idx + 1) depth sw (stepSeq st ss) arr
                GoIfElse _ y n ->
                  let
                    sy = stepSeq st y
                    sn = stepSeq (sy { p = st.p }) n
                  in goS (idx + 1) depth sw (sn { p = joinP sy.p sn.p }) arr
                _ -> goS (idx + 1) depth sw st arr
        popSw curD stack st = case Array.unsnoc stack of
          Just { init, last } | curD < last.d ->
            let
              armOut = if last.active then joinP last.out st.p else last.out
              merged = if last.hasDef then armOut else joinP armOut last.pre
            in popSw curD init (st { p = merged })
          _ -> Tuple stack st
      res = stepSeq { p: 1, lbls: Map.empty, seen: Set.empty } stmts
    in res.p /= 3

  rewritePhiStmts sbCtx phiVars = goList
    where
    goList xs = Array.concatMap goOne (flattenBlocks xs)
    goOne = case _ of
      GoRaw { text } -> case parseOptPhiVarDecl (String.trim text) of
        Just v | Set.member v phiVars -> [ rawGo ("var " <> v <> " bool") ]
        _ -> [ rawGo text ]
      GoMutate lhs rhs | Set.member lhs phiVars -> case rhs of
        GoVar u | Set.member u phiVars -> [ GoMutate lhs (GoVar u) ]
        _ -> case matchOptReturn rhs of
          Just (Just strExpr) -> emitWriteExpr sbCtx Map.empty strExpr <> [ GoMutate lhs (rawGo "true") ]
          Just Nothing -> [ GoMutate lhs (rawGo "false") ]
          Nothing -> [ GoMutate lhs rhs ]
      GoBlock ss -> [ GoBlock (goList ss) ]
      GoIfElse c y n -> [ GoIfElse c (goList y) (goList n) ]
      other -> [ other ]

  rwWriteStrings :: Array GoExpr -> Array GoExpr
  rwWriteStrings stmts = go 0 []
    where
    len = Array.length stmts
    go i acc
      | i >= len = acc
      | otherwise = case Array.index stmts i of
          Nothing -> acc
          Just stmt -> case stmt of
            -- Inline single-use `v := rhs` immediately before `sb.WriteString(v)`
            GoAssign v rhs | isSimpleIdent v && isWorthInliningIntoBuilder rhs ->
              let
                Tuple nextIdx hasDisc = case Array.index stmts (i + 1) of
                  Just (GoMutate "_" (GoVar u)) | u == v -> Tuple (i + 2) true
                  _ -> Tuple (i + 1) false
              in case Array.index stmts nextIdx of
                Just (GoCall (GoSelector (GoVar sbName) "WriteString") [ GoVar u ])
                  | u == v
                  , Just isPtr <- Map.lookup sbName sbVars
                  , not (Array.any (mentionsVar v) (Array.slice (nextIdx + 1) len stmts)) ->
                      let
                        ctx = { sbVar: sbName, sbIsPtr: isPtr, writers: writerMap }
                      in
                        go (nextIdx + 1) (acc <> emitWriteExpr ctx Map.empty rhs)
                _ ->
                  let _ = hasDisc
                  in go (i + 1) (Array.snoc acc stmt)
            GoCall (GoSelector (GoVar sbName) "WriteString") [ arg ]
              | Just isPtr <- Map.lookup sbName sbVars
              , isWorthInliningIntoBuilder arg ->
                  let ctx = { sbVar: sbName, sbIsPtr: isPtr, writers: writerMap }
                  in go (i + 1) (acc <> emitWriteExpr ctx Map.empty arg)
            GoBlock ss -> go (i + 1) (Array.snoc acc (GoBlock (rwStmts (flattenBlocks ss))))
            GoIfElse c y n -> go (i + 1) (Array.snoc acc (GoIfElse c (rwStmts (flattenBlocks y)) (rwStmts (flattenBlocks n))))
            GoFor lbl ss -> go (i + 1) (Array.snoc acc (GoFor lbl (rwStmts (flattenBlocks ss))))
            GoForRange hdr ss -> go (i + 1) (Array.snoc acc (GoForRange hdr (rwStmts (flattenBlocks ss))))
            other -> go (i + 1) (Array.snoc acc (mapGoExprChildren rwExpr other))

  isWorthInliningIntoBuilder = case _ of
    GoString s -> s == "" || isJust (asciiByteOfLit s)
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) _
      | fn == "ConcatString" || fn == "ConcatString3" || fn == "ConcatString4" -> true
    GoCall fn [ _ ] | calleeName fn == Just "Data_Show_ShowIntImpl" -> true
    GoCall fn [ _ ] | calleeName fn == Just "Data_Show_ShowNumberImpl" -> true
    GoCall fn _ | Just nm <- calleeName fn, Map.member nm writerMap -> true
    other -> isJust (matchFromCodePointArrayWrite other)

  -- Fuse single and paired `Call_Opt` calls feeding directly into a StringBuilder.
  fuseWriteOpts :: Array GoExpr -> Array GoExpr
  fuseWriteOpts stmts = go 0 []
    where
    len = Array.length stmts
    go i acc
      | i >= len = acc
      | otherwise = case tryFuseOptPair stmts i of
          Just { nextIdx, replacement } -> go nextIdx (acc <> replacement)
          Nothing -> case tryFuseOptSingle stmts i of
            Just { nextIdx, replacement } -> go nextIdx (acc <> replacement)
            Nothing -> case Array.index stmts i of
              Nothing -> acc
              Just stmt -> go (i + 1) (Array.snoc acc stmt)

  matchOptCallAssign = case _ of
    GoAssign lhs (GoCall fn args)
      | isSimpleIdent lhs
      , Just nm <- calleeName fn
      , Just optSym <- Map.lookup nm optWriterMap ->
          Just { lhs, optSym, args }
    _ -> Nothing

  skipOptionalDiscard v stmts idx = case Array.index stmts idx of
    Just s | isDiscardStmt v s -> idx + 1
    _ -> idx

  matchOptionalBracedIf stmts idx = case Array.index stmts idx of
    Just (GoIfElse c y n) -> Just { cond: c, yes: flattenBlocks y, no: flattenBlocks n, nextIdx: idx + 1, braced: false }
    Just (GoBlock [ GoIfElse c y n ]) -> Just { cond: c, yes: flattenBlocks y, no: flattenBlocks n, nextIdx: idx + 1, braced: true }
    Just (GoRaw { text }) | String.trim text == "{" ->
      case Array.index stmts (idx + 1), Array.index stmts (idx + 2) of
        Just (GoIfElse c y n), Just (GoRaw { text: tClose }) | String.trim tClose == "}" ->
          Just { cond: c, yes: flattenBlocks y, no: flattenBlocks n, nextIdx: idx + 3, braced: true }
        _, _ -> Nothing
    _ -> Nothing

  isPureIndexPrepStmt banVars = case _ of
    GoAssign lhs rhs ->
      isSimpleIdent lhs && not (Array.any (\v -> mentionsVar v rhs) banVars) && isPureArgExpr rhs
    GoMutate "_" (GoVar _) -> true
    _ -> false

  isPureArgExpr = case _ of
    GoVar _ -> true
    GoInt _ -> true
    GoString _ -> true
    GoSelector e _ -> isPureArgExpr e
    GoStructAccess e _ -> isPureArgExpr e
    GoRecordAccess e _ -> isPureArgExpr e
    GoRecordFieldAccess e _ -> isPureArgExpr e
    GoIndex a b -> isPureArgExpr a && isPureArgExpr b
    GoCall (GoVar fn) [ a ] | fn == "int64" || fn == "float64" || fn == "bool" || fn == "string" -> isPureArgExpr a
    _ -> false

  isSbWriteStmt sbName = case _ of
    GoCall (GoSelector (GoVar v) m) _
      | v == sbName && (m == "WriteString" || m == "WriteByte" || m == "WriteInt" || m == "WriteNumber" || m == "WriteJoinWith" || m == "WriteJoinWithValue" || isWriteCodePointMethod m) ->
          true
    GoCall fn args
      | Just nm <- calleeName fn
      , String.stripPrefix (Pattern "Write_") nm /= Nothing
      , Just a0 <- Array.head args ->
          a0 == GoVar sbName || a0 == rawGo ("&" <> sbName)
    _ -> false

  isActualReturn = case _ of
    GoRaw { text } -> String.trim text == "return"
    GoReturn _ -> true
    _ -> false

  isVoidOrPureReturn banVars = case _ of
    GoRaw { text } -> String.trim text == "return"
    GoReturn e -> not (Array.any (\v -> mentionsVar v e) banVars)
    GoMutate lhs rhs ->
      not (Array.any (\v -> v == lhs || mentionsVar v rhs) banVars)
        && not (Array.any (\sb -> mentionsVar sb rhs) (Array.fromFoldable (Map.keys sbVars)))
    _ -> false

  skipZeroVarDecls banVars stmts idx acc = case Array.index stmts idx of
    Just s | isZeroVarDecl s && not (Array.any (\v -> mentionsVar v s) banVars) ->
      skipZeroVarDecls banVars stmts (idx + 1) (Array.snoc acc s)
    _ -> { nextIdx: idx, decls: acc }

  tryFuseOptSingle :: Array GoExpr -> Int -> Maybe { nextIdx :: Int, replacement :: Array GoExpr }
  tryFuseOptSingle stmts i = do
    s0 <- Array.index stmts i
    { lhs: optVar, optSym, args } <- matchOptCallAssign s0
    let
      afterOpt0 = skipOptionalDiscard optVar stmts (i + 1)
      varSkip = skipZeroVarDecls [ optVar ] stmts afterOpt0 []
    ifInfo <- matchOptionalBracedIf stmts varSkip.nextIdx
    if matchFieldOf "V1" ifInfo.cond /= Just optVar then Nothing else pure unit
    let restAfter = Array.slice ifInfo.nextIdx (Array.length stmts) stmts
    if Array.any (mentionsVar optVar) ifInfo.no || Array.any (mentionsVar optVar) restAfter then Nothing else pure unit
    split <- splitWritesSingleOpt optVar ifInfo.yes
    if Array.any (mentionsVar split.sbName) varSkip.decls then Nothing else pure unit
    isPtr <- Map.lookup split.sbName sbVars
    let
      sbArg = if isPtr then GoVar split.sbName else rawGo ("&" <> split.sbName)
      callOpt = GoCall (GoRef (SymbolReference optSym)) (Array.cons sbArg args)
      replacement =
        if Array.null split.pre then
          [ GoIfElse callOpt (split.suf <> split.tailRet) ifInfo.no ]
        else
          let
            markVar = "__sbMark_" <> optVar
            truncStmt = GoCall (GoSelector (GoVar split.sbName) "Truncate") [ GoVar markVar ]
          in
            [ GoAssign markVar (GoCall (GoSelector (GoVar split.sbName) "Len") []) ]
              <> split.pre
              <> [ GoIfElse callOpt (split.suf <> split.tailRet) (Array.cons truncStmt ifInfo.no) ]
      wrapped = if ifInfo.braced then [ rawGo "{" ] <> replacement <> [ rawGo "}" ] else replacement
    Just { nextIdx: ifInfo.nextIdx, replacement: varSkip.decls <> wrapped }

  splitWritesSingleOpt optVar yesStmts = do
    let
      Tuple bodyStmts tailRet = case Array.unsnoc yesStmts of
        Just { init, last } | isVoidOrPureReturn [ optVar ] last -> Tuple init [ last ]
        _ -> Tuple yesStmts []
      hits = Array.mapMaybe
        (\(Tuple idx s) -> case s of
          GoCall (GoSelector (GoVar sbName) "WriteString") [ arg ]
            | matchFieldOf "V0" arg == Just optVar && Map.member sbName sbVars -> Just (Tuple idx sbName)
          _ -> Nothing)
        (Array.mapWithIndex Tuple bodyStmts)
    case hits of
      [ Tuple hitIdx sbName ] ->
        let
          pre = Array.slice 0 hitIdx bodyStmts
          suf = Array.slice (hitIdx + 1) (Array.length bodyStmts) bodyStmts
        in
          if Array.all (isSbWriteStmt sbName) pre
            && Array.all (isSbWriteStmt sbName) suf
            && not (Array.any (mentionsVar optVar) pre)
            && not (Array.any (mentionsVar optVar) suf) then
            Just { sbName, pre, suf, tailRet }
          else Nothing
      _ -> Nothing

  tryFuseOptPair :: Array GoExpr -> Int -> Maybe { nextIdx :: Int, replacement :: Array GoExpr }
  tryFuseOptPair stmts i = do
    s0 <- Array.index stmts i
    o1 <- matchOptCallAssign s0
    let after1 = skipOptionalDiscard o1.lhs stmts (i + 1)
    -- Allow 0..8 pure index-prep statements between o1 and o2.
    { prepStmts, o2Idx, o2 } <- findSecondOpt o1.lhs stmts after1 0 []
    if o2.lhs == o1.lhs || not (Array.all isPureArgExpr o2.args) || Array.any (mentionsVar o1.lhs) o2.args then
      Nothing
    else do
      let after2 = skipOptionalDiscard o2.lhs stmts (o2Idx + 1)
      ifInfo <- matchOptionalBracedIf stmts after2
      let
        condMatches = case ifInfo.cond of
          GoBinOp "&&" l r -> matchFieldOf "V1" l == Just o1.lhs && matchFieldOf "V1" r == Just o2.lhs
          _ -> false
      if not condMatches then Nothing else pure unit
      let restAfter = Array.slice ifInfo.nextIdx (Array.length stmts) stmts
      if Array.any (mentionsVar o1.lhs) ifInfo.no
        || Array.any (mentionsVar o2.lhs) ifInfo.no
        || Array.any (mentionsVar o1.lhs) restAfter
        || Array.any (mentionsVar o2.lhs) restAfter then
        Nothing
      else do
        split <- splitWritesPairOpt o1.lhs o2.lhs ifInfo.yes
        isPtr <- Map.lookup split.sbName sbVars
        let
          sbArg = if isPtr then GoVar split.sbName else rawGo ("&" <> split.sbName)
          call1 = GoCall (GoRef (SymbolReference o1.optSym)) (Array.cons sbArg o1.args)
          call2 = GoCall (GoRef (SymbolReference o2.optSym)) (Array.cons sbArg o2.args)
          markVar = "__sbMark_" <> o1.lhs
          truncStmt = GoCall (GoSelector (GoVar split.sbName) "Truncate") [ GoVar markVar ]
          innerStmts =
            if Array.any isActualReturn split.tailRet then
              -- Trailing return exits immediately on success, so fallthrough always rolls back!
              [ GoAssign markVar (GoCall (GoSelector (GoVar split.sbName) "Len") []) ]
                <> split.pre
                <> [ GoIfElse call1
                      (split.mid <> [ GoIfElse call2 (split.suf <> split.tailRet) [] ])
                      []
                   , truncStmt
                   ]
                <> ifInfo.no
            else
              let okVar = "__optOk_" <> o1.lhs
              in
                [ GoAssign markVar (GoCall (GoSelector (GoVar split.sbName) "Len") [])
                , GoAssign okVar (rawGo "false")
                ]
                  <> split.pre
                  <> [ GoIfElse call1
                        (split.mid <> [ GoIfElse call2 (split.suf <> [ GoMutate okVar (rawGo "true") ]) [] ])
                        []
                     , GoIfElse (GoPrefixOp "!" (GoVar okVar)) (Array.cons truncStmt ifInfo.no) []
                     ]
          wrapped = if ifInfo.braced then [ rawGo "{" ] <> innerStmts <> [ rawGo "}" ] else innerStmts
        Just { nextIdx: ifInfo.nextIdx, replacement: prepStmts <> wrapped }

  findSecondOpt opt1Var stmts idx steps acc
    | steps > 8 || idx >= Array.length stmts = Nothing
    | otherwise = case Array.index stmts idx of
        Nothing -> Nothing
        Just s -> case matchOptCallAssign s of
          Just o2 -> Just { prepStmts: acc, o2Idx: idx, o2 }
          Nothing ->
            if isPureIndexPrepStmt ([ opt1Var ] <> Array.fromFoldable (Map.keys sbVars)) s then
              findSecondOpt opt1Var stmts (idx + 1) (steps + 1) (Array.snoc acc s)
            else Nothing

  splitWritesPairOpt opt1 opt2 yesStmts = do
    let
      Tuple bodyStmts tailRet = case Array.unsnoc yesStmts of
        Just { init, last } | isVoidOrPureReturn [ opt1, opt2 ] last -> Tuple init [ last ]
        _ -> Tuple yesStmts []
      findHit target = Array.mapMaybe
        (\(Tuple idx s) -> case s of
          GoCall (GoSelector (GoVar sbName) "WriteString") [ arg ]
            | matchFieldOf "V0" arg == Just target && Map.member sbName sbVars -> Just (Tuple idx sbName)
          _ -> Nothing)
        (Array.mapWithIndex Tuple bodyStmts)
    case findHit opt1, findHit opt2 of
      [ Tuple i1 sb1 ], [ Tuple i2 sb2 ] | sb1 == sb2 && i1 < i2 ->
        let
          pre = Array.slice 0 i1 bodyStmts
          mid = Array.slice (i1 + 1) i2 bodyStmts
          suf = Array.slice (i2 + 1) (Array.length bodyStmts) bodyStmts
          allParts = pre <> mid <> suf
        in
          if Array.all (isSbWriteStmt sb1) allParts
            && not (Array.any (mentionsVar opt1) allParts)
            && not (Array.any (mentionsVar opt2) allParts) then
            Just { sbName: sb1, pre, mid, suf, tailRet }
          else Nothing
      _, _ -> Nothing
