-- | General Go-AST pass that scalarizes local, provably non-escaping STRef
-- | cells (`r := gopurs_runtime.NewSTRef(init)`) inside any function body
-- | (`Exec_`, `Call_`, `ST.run`, lifted workers, closures) into plain Go stack
-- | variables (`int64`, `float64`, `bool`, `string`, unboxed `GRec_*`, or
-- | stack `gopurs_runtime.Value`), eliminating heap allocation, `ReadSTRef` /
-- | `WriteSTRef` / `AnyToValue` calls, and redundant boxing of read locals.
module Gopurs.Opt.Linear.LocalSTRefs
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (any, foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Ast.Walk (containsIdent, foldGoExprChildren, isSimpleIdent, mapGoExprChildren)

data RefKind
  = RefInt64
  | RefFloat64
  | RefBool
  | RefString
  | RefRecord GoSymbol
  | RefValue

derive instance eqRefKind :: Eq RefKind

optimizeDecls :: Array GoDecl -> Array GoDecl
optimizeDecls = map optimizeDecl

optimizeDecl :: GoDecl -> GoDecl
optimizeDecl = case _ of
  GoFunctionDecl fn ->
    let
      params = Set.fromFoldable (map fst fn.params)
      body' = optimizeBody params fn.body
    in
      GoFunctionDecl (fn { body = body' })
  GoCachedValue b ->
    GoCachedValue (b { expression = optimizeBody Set.empty b.expression })
  GoInitDecl sym expr ->
    GoInitDecl sym (optimizeBody Set.empty expr)
  other -> other

optimizeBody :: Set String -> GoExpr -> GoExpr
optimizeBody paramNames body =
  let
    analysis = analyzeRefs paramNames body
    candidates = validCandidates analysis
  in
    if Map.isEmpty candidates then
      simplifyBoxUnboxExpr body
    else
      let
        kinds = inferKinds candidates analysis.readAliases
        rewritten = rewriteRefs kinds body
        unboxedLocals = unboxImmutableReadLocals paramNames rewritten
      in
        simplifyBoxUnboxExpr unboxedLocals

type RefAnalysis =
  { declCounts :: Map String Int
  , newRefs :: Map String GoExpr
  , writes :: Map String (Array GoExpr)
  , readAliases :: Map String String
  , badVars :: Set String
  , mutatedVars :: Set String
  }

emptyAnalysis :: RefAnalysis
emptyAnalysis =
  { declCounts: Map.empty
  , newRefs: Map.empty
  , writes: Map.empty
  , readAliases: Map.empty
  , badVars: Set.empty
  , mutatedVars: Set.empty
  }

incDecl :: String -> RefAnalysis -> RefAnalysis
incDecl v st =
  st { declCounts = Map.alter (\m -> Just (fromMaybe 0 m + 1)) v st.declCounts }

markBad :: String -> RefAnalysis -> RefAnalysis
markBad v st = st { badVars = Set.insert v st.badVars }

markMutated :: String -> RefAnalysis -> RefAnalysis
markMutated v st = st { mutatedVars = Set.insert v st.mutatedVars, badVars = Set.insert v st.badVars }

analyzeRefs :: Set String -> GoExpr -> RefAnalysis
analyzeRefs paramNames root =
  let
    st1 = visitStmt root (emptyAnalysis { badVars = paramNames, mutatedVars = paramNames })
    rawTexts = collectRawTexts root
    allCandidates = Array.fromFoldable (Map.keys st1.newRefs)
    badFromRaw = foldl
      (\bad name ->
        if any (\t -> containsIdent name t) rawTexts then Set.insert name bad
        else bad)
      st1.badVars
      allCandidates
    -- A readAlias is clean iff it is declared once, never mutated/shadowed,
    -- and never referenced in raw Go text. Reading it in WriteSTRef or other
    -- expressions does NOT invalidate its type alias.
    cleanAliases = Map.filterWithKey
      (\alias _ ->
        Map.lookup alias st1.declCounts == Just 1
          && not (Set.member alias st1.mutatedVars)
          && not (any (\t -> containsIdent alias t) rawTexts))
      st1.readAliases
  in
    st1 { badVars = badFromRaw, readAliases = cleanAliases }
  where
  visitStmt :: GoExpr -> RefAnalysis -> RefAnalysis
  visitStmt expr st = case expr of
    GoAssign lhs rhs ->
      let
        st0 = incDecl lhs st
      in
        case matchNewSTRef rhs of
          Just initExpr | isSimpleIdent lhs ->
            let
              st1 = st0 { newRefs = Map.insert lhs initExpr st0.newRefs }
            in
              visitExpr initExpr st1
          _ -> case matchReadSTRef rhs of
            Just refName | isSimpleIdent lhs ->
              st0 { readAliases = Map.insert lhs refName st0.readAliases }
            _ -> visitExpr rhs st0

    GoMutate "_" (GoVar _) ->
      -- `_ = rRef` is a harmless Go unused-variable marker, not an escape.
      st

    GoMutate lhs rhs ->
      let
        st0 = if lhs /= "_" then markMutated lhs st else st
      in
        visitExpr rhs st0

    GoBlock ss -> foldl (flip visitStmt) st ss

    GoIfElse cond yes no ->
      let
        st1 = visitExpr cond st
        st2 = foldl (flip visitStmt) st1 yes
      in
        foldl (flip visitStmt) st2 no

    GoFor _ ss -> foldl (flip visitStmt) st ss

    GoForRange _ ss -> foldl (flip visitStmt) st ss

    GoReturn e -> visitExpr e st

    other -> visitExpr other st

  visitExpr :: GoExpr -> RefAnalysis -> RefAnalysis
  visitExpr expr st = case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "ReadSTRef") [ GoVar _ ] ->
      st

    GoCall (GoSelector (GoVar "gopurs_runtime") "WriteSTRef") [ GoVar refName, valExpr ] ->
      let
        st1 = st { writes = Map.alter (\m -> Just (Array.snoc (fromMaybe [] m) valExpr)) refName st.writes }
      in
        visitExpr valExpr st1

    GoVar v ->
      markBad v st

    GoRef (LocalReference v) ->
      markBad v st

    GoFuncBlock ps ss _ ->
      let
        st0 = foldl (\acc (Tuple p _) -> markMutated p (incDecl p acc)) st ps
      in
        foldl (flip visitStmt) st0 ss

    GoFuncLit ps ss ret _ ->
      let
        st0 = foldl (\acc (Tuple p _) -> markMutated p (incDecl p acc)) st ps
        st1 = foldl (flip visitStmt) st0 ss
      in
        visitExpr ret st1

    GoIIFE v b body ->
      let
        st0 = markMutated v (incDecl v st)
        st1 = visitExpr b st0
      in
        visitExpr body st1

    GoLetRec bs body ->
      let
        st0 = foldl (\acc (Tuple k _) -> markMutated k (incDecl k acc)) st bs
        st1 = foldl (\acc (Tuple _ e) -> visitExpr e acc) st0 bs
      in
        visitExpr body st1

    GoBlock ss -> foldl (flip visitStmt) st ss
    GoIfElse cond yes no ->
      foldl (flip visitStmt) (foldl (flip visitStmt) (visitExpr cond st) yes) no
    GoFor _ ss -> foldl (flip visitStmt) st ss
    GoForRange _ ss -> foldl (flip visitStmt) st ss
    GoAssign _ _ -> visitStmt expr st
    GoMutate _ _ -> visitStmt expr st
    GoReturn e -> visitExpr e st

    other -> foldGoExprChildren (flip visitExpr) st other

validCandidates :: RefAnalysis -> Map String { init :: GoExpr, writes :: Array GoExpr }
validCandidates st =
  Map.fromFoldable $ Array.mapMaybe
    (\(Tuple name initExpr) ->
      if Map.lookup name st.declCounts == Just 1
        && not (Set.member name st.badVars)
        && not (mentionsName name initExpr) then
        Just (Tuple name { init: initExpr, writes: fromMaybe [] (Map.lookup name st.writes) })
      else Nothing)
    (Map.toUnfoldable st.newRefs :: Array (Tuple String GoExpr))

mentionsName :: String -> GoExpr -> Boolean
mentionsName target = go
  where
  go = case _ of
    GoVar v -> v == target
    GoRef (LocalReference v) -> v == target
    GoRaw { text } -> containsIdent target text
    GoAssign v rhs -> v == target || go rhs
    GoMutate v rhs -> containsIdent target v || go rhs
    GoForRange h ss -> containsIdent target h || any go ss
    other -> foldGoExprChildren (\acc c -> acc || go c) false other

collectRawTexts :: GoExpr -> Array String
collectRawTexts = go []
  where
  go acc = case _ of
    GoRaw { text } -> Array.snoc acc text
    GoForRange hdr ss -> foldl go (Array.snoc acc hdr) ss
    GoMutate lhs rhs | lhs /= "_" && not (isSimpleIdent lhs) -> go (Array.snoc acc lhs) rhs
    other -> foldGoExprChildren go acc other

matchNewSTRef :: GoExpr -> Maybe GoExpr
matchNewSTRef = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "NewSTRef") [ initExpr ] -> Just initExpr
  _ -> Nothing

matchReadSTRef :: GoExpr -> Maybe String
matchReadSTRef = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "ReadSTRef") [ GoVar name ] -> Just name
  _ -> Nothing

matchWriteSTRef :: GoExpr -> Maybe { refName :: String, valExpr :: GoExpr }
matchWriteSTRef = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "WriteSTRef") [ GoVar refName, valExpr ] ->
    Just { refName, valExpr }
  _ -> Nothing

matchBoxedScalar :: GoExpr -> Maybe { kind :: RefKind, inner :: GoExpr }
matchBoxedScalar = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ inner ] ->
    Just { kind: RefInt64, inner }
  GoCall (GoSelector (GoVar "gopurs_runtime") "Float") [ inner ] ->
    Just { kind: RefFloat64, inner }
  GoCall (GoSelector (GoVar "gopurs_runtime") "Bool") [ inner ] ->
    Just { kind: RefBool, inner }
  GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ inner ] ->
    Just { kind: RefString, inner }
  GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits") [ inner, _ ] ->
    Just { kind: RefString, inner }
  GoCall (GoRef (SymbolReference sym)) [ inner ]
    | String.stripPrefix (Pattern "BoxRec_") sym.name /= Nothing ->
        Just { kind: RefRecord sym, inner }
  _ -> Nothing

inferKinds
  :: Map String { init :: GoExpr, writes :: Array GoExpr }
  -> Map String String
  -> Map String RefKind
inferKinds candidates readAliases =
  let
    names = Array.fromFoldable (Map.keys candidates)
    classifyExpr current expr = case matchBoxedScalar expr of
      Just { kind } -> Just kind
      Nothing -> case matchReadSTRef expr of
        Just src | Map.member src candidates -> Map.lookup src current
        _ -> case expr of
          GoVar alias -> case Map.lookup alias readAliases of
            Just src | Map.member src candidates -> Map.lookup src current
            _ -> Just RefValue
          _ -> Just RefValue

    joinKinds :: Maybe RefKind -> Maybe RefKind -> Maybe RefKind
    joinKinds Nothing b = b
    joinKinds a Nothing = a
    joinKinds (Just RefValue) _ = Just RefValue
    joinKinds _ (Just RefValue) = Just RefValue
    joinKinds (Just a) (Just b) = if a == b then Just a else Just RefValue

    step current =
      Map.fromFoldable $ Array.mapMaybe
        (\name -> case Map.lookup name candidates of
          Nothing -> Nothing
          Just info ->
            let
              allExprs = Array.cons info.init info.writes
              combined = foldl (\acc e -> joinKinds acc (classifyExpr current e)) Nothing allExprs
            in
              map (Tuple name) combined)
        names

    fixpoint n current
      | n <= 0 = current
      | otherwise =
          let next = step current
          in if next == current then current else fixpoint (n - 1) next

    inferred = fixpoint (Array.length names + 1) Map.empty
  in
    Map.fromFoldable $ map
      (\name -> Tuple name (fromMaybe RefValue (Map.lookup name inferred)))
      names

boxForKind :: RefKind -> GoExpr -> GoExpr
boxForKind kind expr = case kind of
  RefInt64 -> GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ expr ]
  RefFloat64 -> GoCall (GoSelector (GoVar "gopurs_runtime") "Float") [ expr ]
  RefBool -> GoCall (GoSelector (GoVar "gopurs_runtime") "Bool") [ expr ]
  RefString -> GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ expr ]
  RefRecord boxSym -> GoCall (GoRef (SymbolReference boxSym)) [ expr ]
  RefValue -> expr

typedInit :: RefKind -> GoExpr -> GoExpr
typedInit kind expr = case kind of
  RefInt64 -> GoCall (GoVar "int64") [ expr ]
  RefFloat64 -> GoCall (GoVar "float64") [ expr ]
  RefBool -> GoCall (GoVar "bool") [ expr ]
  RefString -> GoCall (GoVar "string") [ expr ]
  RefRecord _ -> expr
  RefValue -> expr

unboxForKind :: RefKind -> GoExpr -> GoExpr
unboxForKind kind expr = case kind of
  RefValue -> expr
  RefInt64 -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ inner ] -> inner
    _ -> GoSelector expr "IntVal"
  RefFloat64 -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Float") [ inner ] -> inner
    _ -> GoCall (GoSelector expr "FloatVal") []
  RefBool -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Bool") [ inner ] -> inner
    _ -> GoBinOp "!=" (GoSelector expr "IntVal") (GoInt 0)
  RefString -> case expr of
    GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ inner ] -> inner
    GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits") [ inner, _ ] -> inner
    _ -> GoCall (GoSelector expr "StrVal") []
  RefRecord boxSym -> case expr of
    GoCall (GoRef (SymbolReference sym)) [ inner ] | sym == boxSym -> inner
    _ -> expr

matchingUnboxRec :: GoSymbol -> GoSymbol -> Boolean
matchingUnboxRec boxSym unboxSym =
  case String.stripPrefix (Pattern "BoxRec_") boxSym.name, String.stripPrefix (Pattern "UnboxRec_") unboxSym.name of
    Just s1, Just s2 -> s1 == s2 && boxSym.owner == unboxSym.owner
    _, _ -> false

rewriteRefs :: Map String RefKind -> GoExpr -> GoExpr
rewriteRefs kinds = rewriteExpr
  where
  rewriteStmts :: Array GoExpr -> Array GoExpr
  rewriteStmts ss = Array.concatMap rewriteStmt ss

  rewriteStmt :: GoExpr -> Array GoExpr
  rewriteStmt stmt = case stmt of
    GoAssign lhs rhs
      | Just kind <- Map.lookup lhs kinds
      , Just initExpr <- matchNewSTRef rhs ->
          let
            init' = rewriteExpr initExpr
            unboxed = unboxForKind kind init'
          in
            [ GoAssign lhs (typedInit kind unboxed)
            , GoMutate "_" (GoVar lhs)
            ]

    GoMutate "_" rhs
      | Just { refName, valExpr } <- matchWriteSTRef rhs
      , Just kind <- Map.lookup refName kinds ->
          [ GoMutate refName (unboxForKind kind (rewriteExpr valExpr)) ]

    GoMutate "_" (GoSelector rhs _)
      | Just { refName, valExpr } <- matchWriteSTRef rhs
      , Just kind <- Map.lookup refName kinds ->
          [ GoMutate refName (unboxForKind kind (rewriteExpr valExpr)) ]

    GoMutate "_" (GoCall (GoSelector rhs _) [])
      | Just { refName, valExpr } <- matchWriteSTRef rhs
      , Just kind <- Map.lookup refName kinds ->
          [ GoMutate refName (unboxForKind kind (rewriteExpr valExpr)) ]

    GoAssign lhs rhs
      | Just { refName, valExpr } <- matchWriteSTRef rhs
      , Just kind <- Map.lookup refName kinds ->
          [ GoMutate refName (unboxForKind kind (rewriteExpr valExpr))
          , GoAssign lhs (boxForKind kind (GoVar refName))
          ]

    GoAssign lhs (GoSelector rhs "IntVal")
      | Just { refName, valExpr } <- matchWriteSTRef rhs
      , Map.lookup refName kinds == Just RefInt64 ->
          [ GoMutate refName (unboxForKind RefInt64 (rewriteExpr valExpr))
          , GoAssign lhs (GoVar refName)
          ]

    GoAssign lhs (GoCall (GoSelector rhs "FloatVal") [])
      | Just { refName, valExpr } <- matchWriteSTRef rhs
      , Map.lookup refName kinds == Just RefFloat64 ->
          [ GoMutate refName (unboxForKind RefFloat64 (rewriteExpr valExpr))
          , GoAssign lhs (GoVar refName)
          ]

    GoAssign lhs (GoCall (GoSelector rhs "StrVal") [])
      | Just { refName, valExpr } <- matchWriteSTRef rhs
      , Map.lookup refName kinds == Just RefString ->
          [ GoMutate refName (unboxForKind RefString (rewriteExpr valExpr))
          , GoAssign lhs (GoVar refName)
          ]

    GoAssign lhs (GoBinOp "!=" (GoSelector rhs "IntVal") (GoInt 0))
      | Just { refName, valExpr } <- matchWriteSTRef rhs
      , Map.lookup refName kinds == Just RefBool ->
          [ GoMutate refName (unboxForKind RefBool (rewriteExpr valExpr))
          , GoAssign lhs (GoVar refName)
          ]

    GoReturn rhs
      | Just { refName, valExpr } <- matchWriteSTRef rhs
      , Just kind <- Map.lookup refName kinds ->
          [ GoMutate refName (unboxForKind kind (rewriteExpr valExpr))
          , GoReturn (boxForKind kind (GoVar refName))
          ]

    GoCall (GoSelector (GoVar "gopurs_runtime") "WriteSTRef") [ GoVar refName, valExpr ]
      | Just kind <- Map.lookup refName kinds ->
          [ GoMutate refName (unboxForKind kind (rewriteExpr valExpr)) ]

    GoBlock ss -> [ GoBlock (rewriteStmts ss) ]
    GoIfElse c y n -> [ GoIfElse (rewriteExpr c) (rewriteStmts y) (rewriteStmts n) ]
    GoFor lbl ss -> [ GoFor lbl (rewriteStmts ss) ]
    GoForRange hdr ss -> [ GoForRange hdr (rewriteStmts ss) ]
    other -> [ rewriteExpr other ]

  rewriteExpr :: GoExpr -> GoExpr
  rewriteExpr expr = case expr of
    GoBlock ss -> GoBlock (rewriteStmts ss)
    GoIfElse c y n -> GoIfElse (rewriteExpr c) (rewriteStmts y) (rewriteStmts n)
    GoFor lbl ss -> GoFor lbl (rewriteStmts ss)
    GoForRange hdr ss -> GoForRange hdr (rewriteStmts ss)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (rewriteStmts ss) ty
    GoFuncLit ps ss ret ty -> GoFuncLit ps (rewriteStmts ss) (rewriteExpr ret) ty

    GoSelector rhs "IntVal"
      | Just refName <- matchReadSTRef rhs
      , Map.lookup refName kinds == Just RefInt64 ->
          GoVar refName

    GoBinOp "!=" (GoSelector rhs "IntVal") (GoInt 0)
      | Just refName <- matchReadSTRef rhs
      , Map.lookup refName kinds == Just RefBool ->
          GoVar refName

    GoBinOp "==" (GoSelector rhs "IntVal") (GoInt 0)
      | Just refName <- matchReadSTRef rhs
      , Map.lookup refName kinds == Just RefBool ->
          GoPrefixOp "!" (GoVar refName)

    GoCall (GoSelector rhs "FloatVal") []
      | Just refName <- matchReadSTRef rhs
      , Map.lookup refName kinds == Just RefFloat64 ->
          GoVar refName

    GoCall (GoSelector rhs "StrVal") []
      | Just refName <- matchReadSTRef rhs
      , Map.lookup refName kinds == Just RefString ->
          GoVar refName

    GoCall (GoRef (SymbolReference unboxSym)) [ rhs ]
      | Just refName <- matchReadSTRef rhs
      , Just (RefRecord boxSym) <- Map.lookup refName kinds
      , matchingUnboxRec boxSym unboxSym ->
          GoVar refName

    GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ arrExpr, rhs ]
      | fnName == "STArrayPush" || fnName == "STArrayPushFast"
      , Just refName <- matchReadSTRef rhs
      , Just kind <- Map.lookup refName kinds ->
          let helperOf = if fnName == "STArrayPushFast" then pushFastHelperForKind else pushHelperForKind
          in case helperOf kind of
            Just helper -> GoCall (GoSelector (GoVar "gopurs_runtime") helper) [ rewriteExpr arrExpr, GoVar refName ]
            Nothing -> GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ rewriteExpr arrExpr, boxForKind kind (GoVar refName) ]

    _ | Just refName <- matchReadSTRef expr
      , Just kind <- Map.lookup refName kinds ->
          boxForKind kind (GoVar refName)

    _ | Just { refName, valExpr } <- matchWriteSTRef expr
      , Just kind <- Map.lookup refName kinds ->
          GoCall (GoFuncBlock []
            [ GoMutate refName (unboxForKind kind (rewriteExpr valExpr))
            , GoReturn (boxForKind kind (GoVar refName))
            ] TypeValue) []

    other -> mapGoExprChildren rewriteExpr other

pushHelperForKind :: RefKind -> Maybe String
pushHelperForKind = case _ of
  RefInt64 -> Just "STArrayPushInt"
  RefFloat64 -> Just "STArrayPushFloat"
  RefBool -> Just "STArrayPushBool"
  RefString -> Just "STArrayPushString"
  _ -> Nothing

pushFastHelperForKind :: RefKind -> Maybe String
pushFastHelperForKind = case _ of
  RefInt64 -> Just "STArrayPushIntFast"
  RefFloat64 -> Just "STArrayPushFloatFast"
  RefBool -> Just "STArrayPushBoolFast"
  RefString -> Just "STArrayPushStringFast"
  _ -> Nothing

-- | Unbox immutable local temporaries produced by `ReadSTRef` scalarization
-- | (e.g. `r_5 := gopurs_runtime.Int(rRef)` where every use is `r_5.IntVal`,
-- | `_ = r_5`, or `STArrayPush(arr, r_5)`) into native scalar locals.
unboxImmutableReadLocals :: Set String -> GoExpr -> GoExpr
unboxImmutableReadLocals paramNames root =
  let
    rawTexts = collectRawTexts root
    st0 = collectBoxedLocals paramNames root
    candidates = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple name entry) ->
        if Map.lookup name st0.declCounts == Just 1
          && not (Set.member name st0.mutatedOrParams)
          && not (any (\t -> containsIdent name t) rawTexts)
          && not (mentionsName name entry.inner) then
          Just (Tuple name entry)
        else Nothing)
      (Map.toUnfoldable st0.boxedLocals :: Array (Tuple String { kind :: RefKind, inner :: GoExpr }))
  in
    if Map.isEmpty candidates then root
    else
      let
        badUses = checkLocalUses candidates root
        good = Map.filterWithKey (\k _ -> not (Set.member k badUses)) candidates
      in
        if Map.isEmpty good then root
        else rewriteUnboxedLocals good root

type LocalScan =
  { declCounts :: Map String Int
  , mutatedOrParams :: Set String
  , boxedLocals :: Map String { kind :: RefKind, inner :: GoExpr }
  }

collectBoxedLocals :: Set String -> GoExpr -> LocalScan
collectBoxedLocals paramNames =
  go { declCounts: Map.empty, mutatedOrParams: paramNames, boxedLocals: Map.empty }
  where
  inc v st = st { declCounts = Map.alter (\m -> Just (fromMaybe 0 m + 1)) v st.declCounts }
  ban v st = st { mutatedOrParams = Set.insert v st.mutatedOrParams }
  go st expr = case expr of
    GoAssign lhs rhs ->
      let
        st1 = inc lhs st
        st2 = case matchBoxedScalar rhs of
          Just entry | isSimpleIdent lhs && entry.kind /= RefValue ->
            st1 { boxedLocals = Map.insert lhs entry st1.boxedLocals }
          _ -> st1
      in
        go st2 rhs
    GoMutate lhs rhs ->
      let st1 = if lhs /= "_" then ban lhs st else st
      in go st1 rhs
    GoFuncBlock ps ss _ ->
      let st1 = foldl (\acc (Tuple p _) -> ban p (inc p acc)) st ps
      in foldl go st1 ss
    GoFuncLit ps ss ret _ ->
      let st1 = foldl (\acc (Tuple p _) -> ban p (inc p acc)) st ps
      in go (foldl go st1 ss) ret
    GoIIFE v b body ->
      go (go (ban v (inc v st)) b) body
    GoLetRec bs body ->
      let st1 = foldl (\acc (Tuple k _) -> ban k (inc k acc)) st bs
      in go (foldl (\acc (Tuple _ e) -> go acc e) st1 bs) body
    other -> foldGoExprChildren go st other

checkLocalUses :: Map String { kind :: RefKind, inner :: GoExpr } -> GoExpr -> Set String
checkLocalUses candidates = go Set.empty
  where
  go bad expr = case expr of
    GoAssign lhs rhs | Map.member lhs candidates ->
      go bad rhs
    GoMutate "_" (GoVar _) ->
      bad
    GoSelector (GoVar v) "IntVal"
      | map _.kind (Map.lookup v candidates) == Just RefInt64 ->
          bad
    GoBinOp op (GoSelector (GoVar v) "IntVal") (GoInt 0)
      | (op == "!=" || op == "==") && map _.kind (Map.lookup v candidates) == Just RefBool ->
          bad
    GoBinOp op (GoInt 0) (GoSelector (GoVar v) "IntVal")
      | (op == "!=" || op == "==") && map _.kind (Map.lookup v candidates) == Just RefBool ->
          bad
    GoCall (GoSelector (GoVar v) "FloatVal") []
      | map _.kind (Map.lookup v candidates) == Just RefFloat64 ->
          bad
    GoCall (GoSelector (GoVar v) "StrVal") []
      | map _.kind (Map.lookup v candidates) == Just RefString ->
          bad
    GoCall (GoRef (SymbolReference unboxSym)) [ GoVar v ]
      | Just { kind: RefRecord boxSym } <- Map.lookup v candidates
      , matchingUnboxRec boxSym unboxSym ->
          bad
    GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ arrExpr, GoVar v ]
      | fnName == "STArrayPush" || fnName == "STArrayPushFast"
      , Just { kind } <- Map.lookup v candidates
      , Just _ <- pushHelperForKind kind ->
          go bad arrExpr
    GoVar v | Map.member v candidates ->
      Set.insert v bad
    GoRef (LocalReference v) | Map.member v candidates ->
      Set.insert v bad
    other -> foldGoExprChildren go bad other

rewriteUnboxedLocals :: Map String { kind :: RefKind, inner :: GoExpr } -> GoExpr -> GoExpr
rewriteUnboxedLocals good = go
  where
  go expr = case expr of
    GoAssign lhs _
      | Just { kind, inner } <- Map.lookup lhs good ->
          GoAssign lhs (typedInit kind (go inner))
    GoSelector (GoVar v) "IntVal"
      | map _.kind (Map.lookup v good) == Just RefInt64 ->
          GoVar v
    GoBinOp "!=" (GoSelector (GoVar v) "IntVal") (GoInt 0)
      | map _.kind (Map.lookup v good) == Just RefBool ->
          GoVar v
    GoBinOp "!=" (GoInt 0) (GoSelector (GoVar v) "IntVal")
      | map _.kind (Map.lookup v good) == Just RefBool ->
          GoVar v
    GoBinOp "==" (GoSelector (GoVar v) "IntVal") (GoInt 0)
      | map _.kind (Map.lookup v good) == Just RefBool ->
          GoPrefixOp "!" (GoVar v)
    GoBinOp "==" (GoInt 0) (GoSelector (GoVar v) "IntVal")
      | map _.kind (Map.lookup v good) == Just RefBool ->
          GoPrefixOp "!" (GoVar v)
    GoCall (GoSelector (GoVar v) "FloatVal") []
      | map _.kind (Map.lookup v good) == Just RefFloat64 ->
          GoVar v
    GoCall (GoSelector (GoVar v) "StrVal") []
      | map _.kind (Map.lookup v good) == Just RefString ->
          GoVar v
    GoCall (GoRef (SymbolReference unboxSym)) [ GoVar v ]
      | Just { kind: RefRecord boxSym } <- Map.lookup v good
      , matchingUnboxRec boxSym unboxSym ->
          GoVar v
    GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ arrExpr, GoVar v ]
      | fnName == "STArrayPush" || fnName == "STArrayPushFast"
      , Just { kind } <- Map.lookup v good
      , Just helper <- (if fnName == "STArrayPushFast" then pushFastHelperForKind else pushHelperForKind) kind ->
          GoCall (GoSelector (GoVar "gopurs_runtime") helper) [ go arrExpr, GoVar v ]
    other -> mapGoExprChildren go other

-- | General peephole eliminating redundant scalar box-then-unbox expressions
-- | (e.g. `gopurs_runtime.Bool(cond).IntVal != 0` -> `cond`).
simplifyBoxUnboxExpr :: GoExpr -> GoExpr
simplifyBoxUnboxExpr = go
  where
  go expr = case mapGoExprChildren go expr of
    GoBinOp "!=" (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Bool") [ b ]) "IntVal") (GoInt 0) -> b
    GoBinOp "!=" (GoInt 0) (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Bool") [ b ]) "IntVal") -> b
    GoBinOp "==" (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Bool") [ b ]) "IntVal") (GoInt 0) -> GoPrefixOp "!" b
    GoBinOp "==" (GoInt 0) (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Bool") [ b ]) "IntVal") -> GoPrefixOp "!" b
    GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ x ]) "IntVal" -> x
    GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Float") [ x ]) "FloatVal") [] -> x
    GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "Str") [ x ]) "StrVal") [] -> x
    GoCall (GoSelector (GoCall (GoSelector (GoVar "gopurs_runtime") "StrWithCodeUnits") [ x, _ ]) "StrVal") [] -> x
    GoCall (GoRef (SymbolReference unboxSym)) [ GoCall (GoRef (SymbolReference boxSym)) [ x ] ]
      | matchingUnboxRec boxSym unboxSym -> x
    other -> other
