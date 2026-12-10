module Gopurs.Opt.Fusion.StringWriterSpec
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
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass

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
optimizeDecls _modNameStr decls =
  let
    existingNames = Set.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn -> Just fn.name.name
        _ -> Nothing)
      decls

    candidates :: Map String CandidateFn
    candidates = Map.fromFoldable $ Array.mapMaybe (analyzeCandidate existingNames) decls

    eligible :: Set String
    eligible = computeEligible candidates

    writerMap :: Map String GoSymbol
    writerMap = Map.fromFoldable $ Array.mapMaybe
      (\name -> do
        c <- Map.lookup name candidates
        Just (Tuple name c.writerSym))
      (Array.fromFoldable eligible)

    -- First, transform eligible GoFunctionDecls into [Write_F, Call_F wrapper].
    -- Then, rewrite standalone JoinWith(sep, arrayMap(...)) in all other decls.
    transformDecl :: GoDecl -> Array GoDecl
    transformDecl decl = case decl of
      GoFunctionDecl fn -> case Map.lookup fn.name.name candidates of
        Just cand | Set.member fn.name.name eligible ->
          case buildWriterDecl writerMap cand of
            Just writeDecl ->
              [ writeDecl, buildCallWrapper cand ]
            Nothing ->
              [ GoFunctionDecl (fn { body = rewriteStandaloneJoinMaps writerMap fn.body }) ]
        _ ->
          [ GoFunctionDecl (fn { body = rewriteStandaloneJoinMaps writerMap fn.body }) ]
      GoCachedValue b ->
        [ GoCachedValue (b { expression = rewriteStandaloneJoinMaps writerMap b.expression }) ]
      other -> [ other ]
  in
    Array.concatMap transformDecl decls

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

computeEligible :: Map String CandidateFn -> Set String
computeEligible candidates =
  let
    seed = Set.fromFoldable $ Array.mapMaybe
      (\(Tuple name c) -> if c.directBenefit then Just name else Nothing)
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
  isJust (matchLocalStringBuilderFusion params body) || hasReturnBenefit body
  where
  hasReturnBenefit = case _ of
    GoReturn e -> isBeneficialExpr e
    GoBlock ss -> Array.any hasReturnBenefit ss
    GoIfElse _ y n -> Array.any hasReturnBenefit y || Array.any hasReturnBenefit n
    GoFor _ ss -> Array.any hasReturnBenefit ss
    GoForRange _ ss -> Array.any hasReturnBenefit ss
    -- Do not inspect returns inside nested closures.
    GoFuncBlock _ _ _ -> false
    GoFuncLit _ _ _ _ -> false
    _ -> false

  isBeneficialExpr expr = case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) _
      | fn == "ConcatString" || fn == "ConcatString3" || fn == "ConcatString4" -> true
    GoCall fn [ _ ] | calleeName fn == Just "Data_Show_ShowIntImpl" -> true
    _ -> isJust (matchJoinWithMap expr)

collectReturnCallees :: GoExpr -> Set String
collectReturnCallees = go Map.empty
  where
  goStmts closures = _.acc <<< foldl step { closures, acc: Set.empty }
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
          ((m == "WriteString" || m == "WriteByte" || m == "Write" || m == "WriteInt") && Array.all check args)
            || ((m == "String" || m == "Finish") && Array.null args)
    GoVar v -> v /= sbVar
    GoAssign k e -> k /= sbVar && check e
    GoMutate k e -> not (String.contains (Pattern sbVar) k) && check e
    GoReturn e -> check e
    GoBlock ss -> Array.all check ss
    GoFor _ ss -> Array.all check ss
    GoForRange hdr ss -> not (String.contains (Pattern sbVar) hdr) && Array.all check ss
    GoIfElse c y n -> check c && Array.all check y && Array.all check n
    GoCall fn args -> check fn && Array.all check args
    GoTypeApply fn _ -> check fn
    GoSelector e _ -> check e
    GoFuncBlock ps ss _ -> Array.all (\(Tuple p _) -> p /= sbVar) ps && Array.all check ss
    GoFuncLit ps ss ret _ -> Array.all (\(Tuple p _) -> p /= sbVar) ps && Array.all check ss && check ret
    GoConstructor _ _ _ args -> Array.all check args
    GoConstructorDict _ args -> Array.all check args
    GoConstructorAccess e _ _ _ _ -> check e
    GoBoxStructPointer _ e -> check e
    GoBoxIntArray e -> check e
    GoUnboxIntArray e -> check e
    GoFreshFilterArray e -> check e
    GoStructValue _ _ args -> Array.all check args
    GoRecordDict _ ps -> Array.all (check <<< snd) ps
    GoRecordUpdateNative _ o ps -> check o && Array.all (check <<< snd) ps
    GoRecordUpdateDict o ps -> check o && Array.all (check <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> check o && Array.all (check <<< snd) u1 && Array.all (check <<< snd) u2
    GoRecordAccess e _ -> check e
    GoStructAccess e _ -> check e
    GoRecordFieldAccess e _ -> check e
    GoRecordAccessStatic e _ _ -> check e
    GoBinOp _ l r -> check l && check r
    GoPrefixOp _ e -> check e
    GoTypeAssertion e _ -> check e
    GoIndex e i -> check e && check i
    GoIIFE k b e -> k /= sbVar && check b && check e
    GoLetRec bs e -> Array.all (\(Tuple k v) -> k /= sbVar && check v) bs && check e
    GoBranch bs d -> Array.all (\(Tuple c v) -> check c && check v) bs && check d
    _ -> true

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
      GoBlock ss -> Array.any check ss
      GoIfElse c y n -> check c || Array.any check y || Array.any check n
      GoFor _ ss -> Array.any check ss
      GoForRange hdr ss -> String.contains (Pattern target) hdr || Array.any check ss
      GoAssign _ e -> check e
      GoMutate _ e -> check e
      GoReturn e -> check e
      GoCall fn args -> check fn || Array.any check args
      GoFuncBlock _ ss _ -> Array.any check ss
      GoFuncLit _ ss e _ -> Array.any check ss || check e
      GoBinOp _ l r -> check l || check r
      GoPrefixOp _ e -> check e
      GoSelector e _ -> check e
      GoIndex e i -> check e || check i
      _ -> false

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
  rewriteStmts initDefs stmts =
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
      dropUnusedPureStrAssigns unmutatedParams res.out

  dropUnusedPureStrAssigns :: Set String -> Array GoExpr -> Array GoExpr
  dropUnusedPureStrAssigns params xs = go [] xs
    where
    go prefix rem = case Array.uncons rem of
      Nothing -> prefix
      Just { head: stmt, tail: rest } -> case stmt of
        GoAssign v rhs
          | isPureParamStringExpr params rhs
          , not (Array.any (mentionsVar v) rest) ->
              go prefix rest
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
  GoCall fn args
    | Just name <- calleeName fn
    , Just writeSym <- Map.lookup name ctx.writers ->
        let sbArg = if ctx.sbIsPtr then GoVar ctx.sbVar else rawGo ("&" <> ctx.sbVar)
        in [ GoCall (GoRef (SymbolReference writeSym)) (Array.cons sbArg args) ]
  GoCall (GoVar fnVar) [ arg ]
    | Just (LocalStrClosure param paramTy bodyStmts) <- Map.lookup fnVar localDefs ->
        emitInlinedClosureWrite ctx (Map.delete param (Map.delete fnVar localDefs)) param paramTy bodyStmts arg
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
    GoAssign k e -> GoAssign k (go defs e)
    GoMutate k e -> GoMutate k (go defs e)
    GoReturn e -> GoReturn (go defs e)
    GoCall fn args -> GoCall (go defs fn) (map (go defs) args)
    GoTypeApply fn tys -> GoTypeApply (go defs fn) tys
    GoSelector e f -> GoSelector (go defs e) f
    GoFuncBlock ps ss rt ->
      let defs' = foldl (\m (Tuple p _) -> Map.delete p m) defs ps
      in GoFuncBlock ps (goStmts defs' ss) rt
    GoFuncLit ps ss ret rt ->
      let
        defs' = foldl (\m (Tuple p _) -> Map.delete p m) defs ps
        ss' = goStmts defs' ss
      in GoFuncLit ps ss' (go defs' ret) rt
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map (go defs) args)
    GoConstructorDict tag args -> GoConstructorDict tag (map (go defs) args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (go defs e) sym tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go defs e)
    GoBoxIntArray e -> GoBoxIntArray (go defs e)
    GoUnboxIntArray e -> GoUnboxIntArray (go defs e)
    GoFreshFilterArray e -> GoFreshFilterArray (go defs e)
    GoStructValue n tys args -> GoStructValue n tys (map (go defs) args)
    GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k e) -> Tuple k (go defs e)) ps)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go defs o) (map (\(Tuple k e) -> Tuple k (go defs e)) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go defs o) (map (\(Tuple k e) -> Tuple k (go defs e)) ps)
    GoRecordUpdateStatic o sz u1 u2 ->
      GoRecordUpdateStatic (go defs o) sz
        (map (\(Tuple k e) -> Tuple k (go defs e)) u1)
        (map (\(Tuple k e) -> Tuple k (go defs e)) u2)
    GoRecordAccess e f -> GoRecordAccess (go defs e) f
    GoStructAccess e f -> GoStructAccess (go defs e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (go defs e) f
    GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (go defs e) sz idx
    GoBinOp op l r -> GoBinOp op (go defs l) (go defs r)
    GoPrefixOp op e -> GoPrefixOp op (go defs e)
    GoTypeAssertion e ty -> GoTypeAssertion (go defs e) ty
    GoIndex e i -> GoIndex (go defs e) (go defs i)
    GoIIFE k b e -> GoIIFE k (go defs b) (go (Map.delete k defs) e)
    GoLetRec bs e ->
      let defs' = foldl (\m (Tuple k _) -> Map.delete k m) defs bs
      in GoLetRec (map (\(Tuple k v) -> Tuple k (go defs' v)) bs) (go defs' e)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go defs c) (go defs v)) bs) (go defs d)
    other -> other

-- ---- Shared Small Helpers ----

calleeName :: GoExpr -> Maybe String
calleeName = case _ of
  GoRef (SymbolReference sym) -> Just sym.name
  GoRef (LocalReference name) -> Just name
  GoVar name -> Just name
  _ -> Nothing

asciiByteOfLit :: String -> Maybe Int
asciiByteOfLit s = case SCU.toCharArray s of
  [ ch ] ->
    let code = Char.toCharCode ch
    in if code >= 0 && code < 128 then Just code else Nothing
  _ -> Nothing

isFailStringExpr :: GoExpr -> Boolean
isFailStringExpr = case _ of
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
    GoReturn e -> has e
    GoBlock ss -> Array.any has ss
    GoFor _ ss -> Array.any has ss
    GoForRange hdr ss -> String.contains (Pattern target) hdr || Array.any has ss
    GoIfElse c y n -> has c || Array.any has y || Array.any has n
    GoCall fn args -> has fn || Array.any has args
    GoTypeApply fn _ -> has fn
    GoSelector e _ -> has e
    GoFuncBlock ps ss _ -> Array.any (\(Tuple p _) -> p == target) ps || Array.any has ss
    GoFuncLit ps ss ret _ -> Array.any (\(Tuple p _) -> p == target) ps || Array.any has ss || has ret
    GoConstructor _ _ _ args -> Array.any has args
    GoConstructorDict _ args -> Array.any has args
    GoConstructorAccess e _ _ _ _ -> has e
    GoBoxStructPointer _ e -> has e
    GoBoxIntArray e -> has e
    GoUnboxIntArray e -> has e
    GoFreshFilterArray e -> has e
    GoStructValue _ _ args -> Array.any has args
    GoRecordDict _ ps -> Array.any (has <<< snd) ps
    GoRecordUpdateNative _ o ps -> has o || Array.any (has <<< snd) ps
    GoRecordUpdateDict o ps -> has o || Array.any (has <<< snd) ps
    GoRecordUpdateStatic o _ u1 u2 -> has o || Array.any (has <<< snd) u1 || Array.any (has <<< snd) u2
    GoRecordAccess e _ -> has e
    GoStructAccess e _ -> has e
    GoRecordFieldAccess e _ -> has e
    GoRecordAccessStatic e _ _ -> has e
    GoBinOp _ l r -> has l || has r
    GoPrefixOp _ e -> has e
    GoTypeAssertion e _ -> has e
    GoIndex e i -> has e || has i
    GoIIFE k b e -> k == target || has b || has e
    GoLetRec bs e -> Array.any (\(Tuple k v) -> k == target || has v) bs || has e
    GoBranch bs d -> Array.any (\(Tuple c v) -> has c || has v) bs || has d
    _ -> false
