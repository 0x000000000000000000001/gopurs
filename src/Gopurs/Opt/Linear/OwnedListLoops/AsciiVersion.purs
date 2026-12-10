module Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion
  ( AnalyzedDecl
  , propagateAsciiDecls
  , versionAsciiLoops
  ) where

import Prelude
import Data.Array as Array
import Data.Char as Char
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as SCU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Opt.Linear.OwnedListLoops.Common (AsciiHoistResult, prependStmts)
import Gopurs.Opt.Linear.OwnedListLoops.SpanFastScan as SpanFastScan

type AnalyzedDecl =
  { decl :: GoDecl
  , ascii :: Maybe
      { name :: GoSymbol
      , params :: Array (Tuple String GoType)
      , result :: GoType
      , hoisted :: AsciiHoistResult
      }
  }
type AsciiTarget =
  { asciiSym :: GoSymbol
  , arity :: Int
  , hoistParamIndices :: Array Int
  , hoistParams :: Array String
  }
propagateAsciiDecls :: Array AnalyzedDecl -> Array GoDecl
propagateAsciiDecls analyzed =
  let
    allFnNames :: Set String
    allFnNames = Set.fromFoldable $ Array.mapMaybe
      (\item -> case item.decl of
        GoFunctionDecl fn -> Just fn.name.name
        _ -> Nothing)
      analyzed

    directTargets :: Map String AsciiTarget
    directTargets = Map.fromFoldable $ Array.mapMaybe
      (\item -> do
        a <- item.ascii
        if String.stripSuffix (Pattern "___gopurs_ascii") a.name.name /= Nothing
          || Set.member (a.name.name <> "___gopurs_ascii") allFnNames
          || Array.any (\(Tuple p _) -> String.stripPrefix (Pattern "__ascii_") p /= Nothing) a.params then
          Nothing
        else do
          indices <- traverse (\p -> Array.findIndex (\(Tuple name _) -> name == p) a.params) a.hoisted.hoistParams
          Just $ Tuple a.name.name
            { asciiSym: a.name { name = a.name.name <> "___gopurs_ascii" }
            , arity: Array.length a.params
            , hoistParamIndices: indices
            , hoistParams: a.hoisted.hoistParams
            }
      )
      analyzed

    -- Also recognize 1-line forwarding wrappers (`func F(ps...) { return G(args...) }`)
    -- where `G` is in `directTargets` (e.g., MutualTailRec SCC wrappers `parseExpr`/`parseMul`/`parseAtom`).
    wrapperTargets :: Map String { target :: AsciiTarget, fn :: { name :: GoSymbol, params :: Array (Tuple String GoType), result :: GoType }, calleeAsciiSym :: GoSymbol, callArgs :: Array GoExpr }
    wrapperTargets = Map.fromFoldable $ Array.mapMaybe
      (\item -> case item.decl of
        GoFunctionDecl fn
          | not (Map.member fn.name.name directTargets)
          , String.stripSuffix (Pattern "___gopurs_ascii") fn.name.name == Nothing
          , not (Set.member (fn.name.name <> "___gopurs_ascii") allFnNames) ->
              let
                retCall = case fn.body of
                  GoReturn (GoCall (GoRef (SymbolReference sym)) args) -> Just { sym, args }
                  GoBlock [ GoReturn (GoCall (GoRef (SymbolReference sym)) args) ] -> Just { sym, args }
                  _ -> Nothing
              in do
                { sym, args } <- retCall
                calleeTgt <- Map.lookup sym.name directTargets
                if Array.length args /= calleeTgt.arity then Nothing else pure unit
                mapped <- traverse
                  (\cIdx -> do
                    arg <- Array.index args cIdx
                    pName <- case arg of
                      GoVar v -> Just v
                      _ -> Nothing
                    pIdx <- Array.findIndex (\(Tuple nm _) -> nm == pName) fn.params
                    Just (Tuple pIdx pName))
                  calleeTgt.hoistParamIndices
                Just $ Tuple fn.name.name
                  { target:
                      { asciiSym: fn.name { name = fn.name.name <> "___gopurs_ascii" }
                      , arity: Array.length fn.params
                      , hoistParamIndices: map fst mapped
                      , hoistParams: map snd mapped
                      }
                  , fn: { name: fn.name, params: fn.params, result: fn.result }
                  , calleeAsciiSym: calleeTgt.asciiSym
                  , callArgs: args
                  }
        _ -> Nothing)
      analyzed

    asciiTargets :: Map String AsciiTarget
    asciiTargets = Map.union directTargets (map _.target wrapperTargets)
  in
    if Map.isEmpty asciiTargets then
      map _.decl analyzed
    else
      let
        rewritten = map
          (\item -> case item.ascii of
            Just a ->
              let r = rewriteAsciiCalls asciiTargets a.hoisted.knownAscii a.hoisted.bodyNoPreamble
              in { item, rewrittenBody: Just r.expr, used: r.used }
            Nothing ->
              { item, rewrittenBody: Nothing, used: Set.empty })
          analyzed

        usedDirectly :: Set String
        usedDirectly = foldl (\acc r -> Set.union acc r.used) Set.empty rewritten

        -- If a wrapper is used, its underlying direct target is also used!
        usedTargets :: Set String
        usedTargets = foldl
          (\acc wName -> case Map.lookup wName wrapperTargets of
            Just w | Set.member wName acc ->
              case String.stripSuffix (Pattern "___gopurs_ascii") w.calleeAsciiSym.name of
                Just origCallee -> Set.insert origCallee acc
                Nothing -> acc
            _ -> acc)
          usedDirectly
          (Array.fromFoldable usedDirectly)
        predMap = collectSimpleStringPredicates (map _.decl analyzed)
      in
        if Set.isEmpty usedTargets then
          map _.decl analyzed
        else
          Array.concatMap
            (\r -> case r.item.ascii, r.rewrittenBody of
              Just a, Just bodyNoPreamble ->
                case Map.lookup a.name.name asciiTargets of
                  Just target | Set.member a.name.name usedTargets ->
                    let
                      asciiVarSet = Set.fromFoldable (map (\p -> "__ascii_" <> p) a.hoisted.hoistParams)
                      -- Pure ASCII-specialized companion: no bool flag params, no `if __ascii_p`
                      -- branches, and no UTF-16 `StringCharAtCU` / `CharCode` fallback bloat.
                      companionDecl = GoFunctionDecl
                        { name: target.asciiSym
                        , params: a.params
                        , result: a.result
                        , body: simplifyAsciiTrue predMap asciiVarSet bodyNoPreamble
                        }
                      wrapperParams = Array.mapWithIndex
                        (\i (Tuple p ty) -> Tuple (if p == "_" then "__ascii_arg_" <> show i else p) ty)
                        a.params
                      wrapperArgs = map (GoVar <<< fst) wrapperParams
                      asciiChecks = map (\p -> rawGo ("gopurs_runtime.StringIsASCIIFast(" <> p <> ")")) a.hoisted.hoistParams
                      asciiCond = case Array.uncons asciiChecks of
                        Just { head, tail } -> foldl (GoBinOp "&&") head tail
                        Nothing -> rawGo "false"
                      falseDecls = Array.concatMap
                        (\p ->
                          [ rawGo ("__ascii_" <> p <> " := false")
                          , rawGo ("_ = __ascii_" <> p)
                          ])
                        a.hoisted.hoistParams
                      fallbackStmts = case suffixAllLocalLabels "__fb" a.hoisted.bodyNoPreamble of
                        GoBlock stmts -> stmts
                        other -> [ other ]
                      wrapperDecl = GoFunctionDecl
                        { name: a.name
                        , params: wrapperParams
                        , result: a.result
                        , body: GoBlock
                            ([ GoIfElse asciiCond [ GoReturn (GoCall (GoRef (SymbolReference target.asciiSym)) wrapperArgs) ] [] ]
                              <> falseDecls
                              <> fallbackStmts)
                        }
                    in
                      [ companionDecl, wrapperDecl ]
                  _ | not (Set.isEmpty r.used) ->
                    let
                      asciiVarSet = Set.fromFoldable (map (\p -> "__ascii_" <> p) a.hoisted.hoistParams)
                      asciiChecks = map (\p -> rawGo ("gopurs_runtime.StringIsASCIIFast(" <> p <> ")")) a.hoisted.hoistParams
                      asciiCond = case Array.uncons asciiChecks of
                        Just { head, tail } -> foldl (GoBinOp "&&") head tail
                        Nothing -> rawGo "false"
                      falseDecls = Array.concatMap
                        (\p ->
                          [ rawGo ("__ascii_" <> p <> " := false")
                          , rawGo ("_ = __ascii_" <> p)
                          ])
                        a.hoisted.hoistParams
                      fastStmts = case simplifyAsciiTrue predMap asciiVarSet bodyNoPreamble of
                        GoBlock stmts -> stmts
                        other -> [ other ]
                      fallbackStmts = case suffixAllLocalLabels "__fb" a.hoisted.bodyNoPreamble of
                        GoBlock stmts -> stmts
                        other -> [ other ]
                    in
                      [ GoFunctionDecl
                          { name: a.name
                          , params: a.params
                          , result: a.result
                          , body: GoBlock [ GoIfElse asciiCond fastStmts (falseDecls <> fallbackStmts) ]
                          }
                      ]
                  _ ->
                    [ GoFunctionDecl
                        { name: a.name
                        , params: a.params
                        , result: a.result
                        , body: prependStmts a.hoisted.preamble bodyNoPreamble
                        }
                    ]
              _, _ ->
                case r.item.decl of
                  GoFunctionDecl fn
                    | Just w <- Map.lookup fn.name.name wrapperTargets
                    , Set.member fn.name.name usedTargets ->
                        let
                          wComp = GoFunctionDecl
                            { name: w.target.asciiSym
                            , params: w.fn.params
                            , result: w.fn.result
                            , body: GoReturn (GoCall (GoRef (SymbolReference w.calleeAsciiSym)) w.callArgs)
                            }
                        in [ wComp, r.item.decl ]
                  _ -> [ r.item.decl ]
            )
            rewritten
parseLocalLabelDecl :: String -> Maybe String
parseLocalLabelDecl text =
  let
    t = String.trim text
    isPlainLbl lbl =
      lbl /= "" && lbl /= "default"
        && not (String.contains (Pattern " ") lbl)
        && not (String.contains (Pattern "\t") lbl)
        && not (String.contains (Pattern "\n") lbl)
  in case String.stripSuffix (Pattern ": ;") t of
    Just lbl | isPlainLbl lbl -> Just lbl
    _ -> case String.stripSuffix (Pattern ":;") t of
      Just lbl | isPlainLbl lbl -> Just lbl
      _ -> case String.stripSuffix (Pattern ":") t of
        Just lbl | isPlainLbl lbl -> Just lbl
        _ -> Nothing
collectDefinedLocalLabels :: GoExpr -> Set String
collectDefinedLocalLabels = go Set.empty
  where
  go acc = case _ of
    GoFor lbl ss ->
      let acc1 = if lbl == "" then acc else Set.insert lbl acc
      in foldl go acc1 ss
    GoRaw { text } -> case parseLocalLabelDecl text of
      Just lbl -> Set.insert lbl acc
      Nothing -> acc
    GoBlock ss -> foldl go acc ss
    GoForRange _ ss -> foldl go acc ss
    GoIfElse _ y n -> foldl go (foldl go acc y) n
    GoAssign _ e -> go acc e
    GoMutate _ e -> go acc e
    GoReturn e -> go acc e
    GoCall fn args -> foldl go (go acc fn) args
    -- Closures have their own Go label scope; do not descend into them.
    GoFuncBlock _ _ _ -> acc
    GoFuncLit _ _ _ _ -> acc
    _ -> acc
renameDefinedLocalLabels :: Set String -> String -> GoExpr -> GoExpr
renameDefinedLocalLabels labels suffix =
  if Set.isEmpty labels then identity else go
  where
  ren lbl = if Set.member lbl labels then lbl <> suffix else lbl

  rewriteRaw text =
    let t = String.trim text
    in case String.stripSuffix (Pattern ": ;") t of
      Just lbl | Set.member lbl labels -> lbl <> suffix <> ": ;"
      _ -> case String.stripSuffix (Pattern ":;") t of
        Just lbl | Set.member lbl labels -> lbl <> suffix <> ":;"
        _ -> case String.stripSuffix (Pattern ":") t of
          Just lbl | Set.member lbl labels -> lbl <> suffix <> ":"
          _ -> case String.stripPrefix (Pattern "goto ") t of
            Just lbl | Set.member lbl labels -> "goto " <> lbl <> suffix
            _ -> case String.stripPrefix (Pattern "continue ") t of
              Just lbl | Set.member lbl labels -> "continue " <> lbl <> suffix
              _ -> case String.stripPrefix (Pattern "break ") t of
                Just lbl | Set.member lbl labels -> "break " <> lbl <> suffix
                _ -> case String.stripPrefix (Pattern "if false { continue ") t >>= String.stripSuffix (Pattern " }") of
                  Just lbl | Set.member lbl labels -> "if false { continue " <> lbl <> suffix <> " }"
                  _ -> text

  go = case _ of
    GoFor lbl ss -> GoFor (ren lbl) (map go ss)
    GoContinue lbl -> GoContinue (ren lbl)
    GoRaw rec -> GoRaw (rec { text = rewriteRaw rec.text })
    GoBlock ss -> GoBlock (map go ss)
    GoForRange hdr ss -> GoForRange hdr (map go ss)
    GoIfElse c y n -> GoIfElse (go c) (map go y) (map go n)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoReturn e -> GoReturn (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    -- Closures have their own Go label scope; do not rename labels inside them.
    GoFuncBlock ps ss rt -> GoFuncBlock ps ss rt
    GoFuncLit ps ss ret rt -> GoFuncLit ps ss ret rt
    other -> other
suffixAllLocalLabels :: String -> GoExpr -> GoExpr
suffixAllLocalLabels suffix expr = renameDefinedLocalLabels (collectDefinedLocalLabels expr) suffix expr
type SimpleStringPred = { param :: String, expr :: GoExpr }
collectSimpleStringPredicates :: Array GoDecl -> Map String SimpleStringPred
collectSimpleStringPredicates = foldl step Map.empty
  where
  step acc = case _ of
    GoFunctionDecl fn
      | [ Tuple param TypeString ] <- fn.params
      , fn.result == TypeBool ->
          case extractSingleReturn fn.body of
            Just expr | isPureStringPredExpr param expr ->
              Map.insert fn.name.name { param, expr } acc
            _ -> acc
    _ -> acc

  extractSingleReturn = case _ of
    GoReturn e -> Just e
    GoBlock [ GoReturn e ] -> Just e
    _ -> Nothing

  isPureStringPredExpr param = go
    where
    go = case _ of
      GoVar v -> v == param
      GoInt _ -> true
      GoString _ -> true
      GoRaw { text } ->
        let t = String.trim text
        in t == "true" || t == "false" || (String.stripPrefix (Pattern "byte(") t /= Nothing && String.stripSuffix (Pattern ")") t /= Nothing)
      GoBinOp _ l r -> go l && go r
      GoPrefixOp _ e -> go e
      GoIndex e i -> go e && go i
      GoCall (GoVar fn) [ a ] | fn == "len" || fn == "byte" -> go a
      GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ a ] -> go a
      _ -> false
substVarExpr :: String -> GoExpr -> GoExpr -> GoExpr
substVarExpr target repl = go
  where
  go = case _ of
    GoVar v | v == target -> repl
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoIndex e i -> GoIndex (go e) (go i)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoSelector o f -> GoSelector (go o) f
    other -> other
simplifyAsciiTrue :: Map String SimpleStringPred -> Set String -> GoExpr -> GoExpr
simplifyAsciiTrue predMap asciiVars rootExpr =
  optimizeDominatedAsciiChars predMap (goExpr rootExpr)
  where
  orderedVars = Array.sortBy (\a b -> compare (String.length b) (String.length a)) (Array.fromFoldable asciiVars)

  simplifyGuardedCharAt :: String -> String
  simplifyGuardedCharAt text =
    let t = String.trim text
    in case Array.findMap
        (\v -> do
          rest <- String.stripPrefix (Pattern ("if " <> v <> " { ")) t
          idx <- String.indexOf (Pattern " } else { ") rest
          Just (String.take idx rest))
        orderedVars of
      Just fastPart -> fastPart
      Nothing ->
        foldl
          (\acc v ->
            String.replaceAll (Pattern ("&& " <> v <> " && ")) (Replacement "&& ")
              (String.replaceAll (Pattern ("&& " <> v <> " {")) (Replacement "{") acc))
          text
          orderedVars

  goStmts :: Array GoExpr -> Array GoExpr
  goStmts xs = Array.concatMap goStmt xs

  goStmt :: GoExpr -> Array GoExpr
  goStmt = case _ of
    GoIfElse (GoVar v) yes _ | Set.member v asciiVars -> goStmts yes
    GoBlock inner -> [ GoBlock (goStmts inner) ]
    other -> [ goExpr other ]

  goExpr :: GoExpr -> GoExpr
  goExpr = case _ of
    -- Collapse `func(_s string) int64 { if __ascii { return int64(len(_s)) }; return StringLengthCU(_s) }(sVar)` -> `int64(len(sVar))`
    GoCall (GoFuncBlock [ Tuple "_s" TypeString ] [ GoIfElse (GoVar v) [ GoReturn (GoRaw { text: "int64(len(_s))" }) ] [], _ ] TypeInt64) [ sExpr ]
      | Set.member v asciiVars ->
          GoCall (GoVar "int64") [ GoCall (GoVar "len") [ goExpr sExpr ] ]
    -- Collapse `StringTakeCU` / `StringDropCU` / `StringSliceCU` ASCII IIFEs into inlineable runtime helpers.
    GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ] [ GoIfElse (GoVar v) _ [], GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringTakeCU") [ GoVar "_n", GoVar "_s" ]) ] TypeString) [ nExpr, sExpr ]
      | Set.member v asciiVars ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "SliceTakeASCII") [ goExpr nExpr, goExpr sExpr ]
    GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ] [ GoIfElse (GoVar v) _ [], GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringDropCU") [ GoVar "_n", GoVar "_s" ]) ] TypeString) [ nExpr, sExpr ]
      | Set.member v asciiVars ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "SliceDropASCII") [ goExpr nExpr, goExpr sExpr ]
    GoCall (GoFuncBlock [ Tuple "_a" TypeInt64, Tuple "_b" TypeInt64, Tuple "_s" TypeString ] [ GoIfElse (GoVar v) _ [], GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringSliceCU") [ GoVar "_a", GoVar "_b", GoVar "_s" ]) ] TypeString) [ aExpr, bExpr, sExpr ]
      | Set.member v asciiVars ->
          GoCall (GoSelector (GoVar "gopurs_runtime") "SliceRangeASCII") [ goExpr aExpr, goExpr bExpr, goExpr sExpr ]
    GoIfElse (GoVar v) yes _ | Set.member v asciiVars -> GoBlock (goStmts yes)
    GoIfElse c y n -> GoIfElse (goExpr c) (goStmts y) (goStmts n)
    GoBlock inner -> GoBlock (goStmts inner)
    GoFor lbl inner -> GoFor lbl (goStmts inner)
    GoForRange hdr inner -> GoForRange hdr (goStmts inner)
    GoAssign k e -> GoAssign k (goExpr e)
    GoMutate k e -> GoMutate k (goExpr e)
    GoReturn e -> GoReturn (goExpr e)
    GoCall fn args -> GoCall (goExpr fn) (map goExpr args)
    GoTypeApply fn tys -> GoTypeApply (goExpr fn) tys
    GoSelector e f -> GoSelector (goExpr e) f
    GoFuncBlock ps inner rt -> GoFuncBlock ps (goStmts inner) rt
    GoFuncLit ps inner ret rt -> GoFuncLit ps (goStmts inner) (goExpr ret) rt
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map goExpr args)
    GoConstructorDict tag args -> GoConstructorDict tag (map goExpr args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (goExpr e) sym tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (goExpr e)
    GoBoxIntArray e -> GoBoxIntArray (goExpr e)
    GoUnboxIntArray e -> GoUnboxIntArray (goExpr e)
    GoFreshFilterArray e -> GoFreshFilterArray (goExpr e)
    GoStructValue n tys args -> GoStructValue n tys (map goExpr args)
    GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (goExpr o) (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateDict o props -> GoRecordUpdateDict (goExpr o) (map (\(Tuple k v) -> Tuple k (goExpr v)) props)
    GoRecordUpdateStatic o sz u1 u2 ->
      GoRecordUpdateStatic (goExpr o) sz
        (map (\(Tuple k v) -> Tuple k (goExpr v)) u1)
        (map (\(Tuple k v) -> Tuple k (goExpr v)) u2)
    GoRecordAccess e f -> GoRecordAccess (goExpr e) f
    GoStructAccess e f -> GoStructAccess (goExpr e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (goExpr e) f
    GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (goExpr e) sz idx
    GoBinOp op l r -> GoBinOp op (goExpr l) (goExpr r)
    GoPrefixOp op e -> GoPrefixOp op (goExpr e)
    GoTypeAssertion e ty -> GoTypeAssertion (goExpr e) ty
    GoIndex e i -> GoIndex (goExpr e) (goExpr i)
    GoIIFE k b body -> GoIIFE k (goExpr b) (goExpr body)
    GoLetRec binds body -> GoLetRec (map (\(Tuple k v) -> Tuple k (goExpr v)) binds) (goExpr body)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (goExpr c) (goExpr v)) bs) (goExpr d)
    GoRaw rec -> GoRaw (rec { text = simplifyGuardedCharAt rec.text })
    other -> other
-- | Inside proven-ASCII blocks where `v := struct{V0 string; V1 bool}{c, ok}`
-- | comes from a 1-byte ASCII slice (`if uint64(i) < uint64(len(s)) { c = s[i:i+1]; ok = true }`),
-- | any use of `v.V0` dominated by `v.V1 == true` is guaranteed to have `len(v.V0) == 1`
-- | and `v.V0[0] < 0x80`. Lower `CharCode(v.V0)` -> `int64(v.V0[0])` and 6-branch
-- | string-ordered range checks (`c >= 'a' && c <= 'z'`) -> `(v.V0[0] >= byte(a)) && (v.V0[0] <= byte(z))`.
optimizeDominatedAsciiChars :: Map String SimpleStringPred -> GoExpr -> GoExpr
optimizeDominatedAsciiChars predMap = goExpr Set.empty Set.empty
  where
  -- Track `cVar -> okVar` pairs set by pure-ASCII `if uint64(i) < uint64(len(s)) { c = s[i:i+1]; ok = true }`.
  parsePureAsciiAssignFull :: String -> Maybe { iVar :: String, sVar :: String, cVar :: String, okVar :: String }
  parsePureAsciiAssignFull text = do
    let t = String.trim text
    r1 <- String.stripPrefix (Pattern "if uint64(") t
    idx1 <- String.indexOf (Pattern ") < uint64(len(") r1
    let iVar = String.take idx1 r1
    let r2 = String.drop (idx1 + 15) r1
    idx2 <- String.indexOf (Pattern ")) { ") r2
    let sVar = String.take idx2 r2
    let r3 = String.drop (idx2 + 5) r2
    idx3 <- String.indexOf (Pattern " = ") r3
    let cVar = String.take idx3 r3
    let r4 = String.drop (idx3 + 3) r3
    r5 <- String.stripPrefix (Pattern (sVar <> "[" <> iVar <> ":" <> iVar <> "+1]; ")) r4
    okVar <- String.stripSuffix (Pattern " = true }") r5
    Just { iVar, sVar, cVar, okVar }

  parsePureAsciiAssign :: String -> Maybe (Tuple String String)
  parsePureAsciiAssign text =
    map (\r -> Tuple r.cVar r.okVar) (parsePureAsciiAssignFull text)

  asciiByteOfLit :: String -> Maybe Int
  asciiByteOfLit s = case SCU.toCharArray s of
    [ ch ] ->
      let code = Char.toCharCode ch
      in if code >= 0 && code < 128 then Just code else Nothing
    _ -> Nothing

  stripOuterParens :: String -> String
  stripOuterParens s =
    let t = String.trim s
    in case String.stripPrefix (Pattern "(") t >>= String.stripSuffix (Pattern ")") of
      Just inner -> stripOuterParens inner
      Nothing -> t

  -- Helper to extract `(varName, field)` from GoSelector, GoStructAccess, or GoRaw (`v.V0` / `v.V1`).
  matchFieldOfVar :: GoExpr -> Maybe (Tuple String String)
  matchFieldOfVar = case _ of
    GoSelector (GoVar v) f -> Just (Tuple v f)
    GoStructAccess (GoVar v) f -> Just (Tuple v f)
    GoRaw { text } ->
      let t = stripOuterParens text
      in case String.split (Pattern ".") t of
        [ v, f ]
          | (f == "V0" || f == "V1")
          , v /= ""
          , not (String.contains (Pattern " ") v)
          , not (String.contains (Pattern "(") v)
          , not (String.contains (Pattern ")") v) ->
              Just (Tuple v f)
        _ -> Nothing
    _ -> Nothing

  matchNegatedV1 :: GoExpr -> Maybe String
  matchNegatedV1 = case _ of
    GoRaw { text } -> do
      inner <- String.stripPrefix (Pattern "!") (stripOuterParens text)
      case matchFieldOfVar (rawGo inner) of
        Just (Tuple v "V1") -> Just v
        _ -> Nothing
    _ -> Nothing

  -- Collect all `v` guaranteed `v.V1 == true` when `cond` evaluates to true.
  extractTrueConfirmed :: Set String -> GoExpr -> Set String
  extractTrueConfirmed asciiMaybes = go
    where
    go = case _ of
      e | Just (Tuple v "V1") <- matchFieldOfVar e, Set.member v asciiMaybes -> Set.singleton v
      GoBinOp "&&" l r -> Set.union (go l) (go r)
      _ -> Set.empty

  isByteLit :: GoExpr -> Boolean
  isByteLit = case _ of
    GoCall (GoVar "byte") [ GoInt _ ] -> true
    GoRaw { text } ->
      let t = String.trim text
      in String.stripPrefix (Pattern "byte(") t /= Nothing && String.stripSuffix (Pattern ")") t /= Nothing
    _ -> false

  -- Match `(len(x) == 0 || x[0] < byte(lo)) != true` -> `x[0] >= byte(lo)` when `x = v.V0` and `v` is confirmed.
  matchGeByte :: Set String -> GoExpr -> Maybe GoExpr
  matchGeByte confirmed = case _ of
    GoBinOp "!="
      (GoBinOp "||"
        (GoBinOp "==" (GoCall (GoVar "len") [ x1 ]) (GoInt 0))
        (GoBinOp "<" (GoIndex x2 (GoInt 0)) loByte))
      (GoRaw { text: "true" })
      | isByteLit loByte
      , Just (Tuple v1 "V0") <- matchFieldOfVar x1
      , Just (Tuple v2 "V0") <- matchFieldOfVar x2
      , v1 == v2 && Set.member v1 confirmed ->
          Just (GoBinOp ">=" (GoIndex x1 (GoInt 0)) loByte)
    _ -> Nothing

  -- Match `(len(x) > 0 && (x[0] > byte(hi) || (x[0] == byte(hi) && len(x) > 1))) != true` -> `x[0] <= byte(hi)`
  matchLeByte :: Set String -> GoExpr -> Maybe GoExpr
  matchLeByte confirmed = case _ of
    GoBinOp "!="
      (GoBinOp "&&"
        (GoBinOp ">" (GoCall (GoVar "len") [ x1 ]) (GoInt 0))
        (GoBinOp "||"
          (GoBinOp ">" (GoIndex x2 (GoInt 0)) hiByte)
          (GoBinOp "&&"
            (GoBinOp "==" (GoIndex x3 (GoInt 0)) hiByte2)
            (GoBinOp ">" (GoCall (GoVar "len") [ x4 ]) (GoInt 1)))))
      (GoRaw { text: "true" })
      | isByteLit hiByte && hiByte == hiByte2
      , Just (Tuple v1 "V0") <- matchFieldOfVar x1
      , Just (Tuple v2 "V0") <- matchFieldOfVar x2
      , Just (Tuple v3 "V0") <- matchFieldOfVar x3
      , Just (Tuple v4 "V0") <- matchFieldOfVar x4
      , v1 == v2 && v1 == v3 && v1 == v4 && Set.member v1 confirmed ->
          Just (GoBinOp "<=" (GoIndex x1 (GoInt 0)) hiByte)
    _ -> Nothing

  goStmts :: Set String -> Set String -> Array GoExpr -> Array GoExpr
  goStmts asciiMaybes confirmed rawStmts =
    let
      stmts = Array.concatMap (\s -> case s of
        GoBlock inner -> inner
        other -> [ other ]) rawStmts
      rewritten = (foldl step { pairs: Map.empty, maybes: asciiMaybes, out: [] } stmts).out
    in unboxByteMaybes rewritten
    where
    step st stmt = case stmt of
      GoRaw { text } ->
        case parsePureAsciiAssign text of
          Just (Tuple cVar okVar) ->
            st { pairs = Map.insert cVar okVar st.pairs, out = Array.snoc st.out stmt }
          Nothing ->
            st { out = Array.snoc st.out stmt }
      GoAssign v (GoStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ] [ GoVar cVar, GoVar okVar ])
        | Map.lookup cVar st.pairs == Just okVar ->
            st { maybes = Set.insert v st.maybes, out = Array.snoc st.out stmt }
      _ ->
        st { out = Array.snoc st.out (goExpr st.maybes confirmed stmt) }

  -- If an ASCII charAt `v := struct{V0 string; V1 bool}{cVar, okVar}` is only
  -- ever accessed via `v.V1` and `v.V0[0]` in the remainder of this block,
  -- unbox it to `var cVar byte` + `var okVar bool` with direct `s[i]` load.
  unboxByteMaybes :: Array GoExpr -> Array GoExpr
  unboxByteMaybes = go []
    where
    go prefix remaining = case Array.uncons remaining of
      Nothing -> prefix
      Just { head: stmt, tail: rest } -> case stmt of
        GoAssign v (GoStructValue "Data.Maybe.Maybe" [ TypeString, TypeBool ] [ GoVar cVar, GoVar okVar ])
          | Just { assignIdx, declIdx, info } <- findAsciiInit prefix cVar okVar
          , canUnboxByteMaybe v rest
          , not (mentionsVar cVar rest)
          , not (mentionsVar okVar rest) ->
              let
                newDecl = rawGo ("var " <> cVar <> " byte")
                newAssign = rawGo ("if uint64(" <> info.iVar <> ") < uint64(len(" <> info.sVar <> ")) { " <> cVar <> " = " <> info.sVar <> "[" <> info.iVar <> "]; " <> okVar <> " = true }")
                prefix1 = fromMaybe prefix (Array.updateAt declIdx newDecl prefix)
                prefix2 = fromMaybe prefix1 (Array.updateAt assignIdx newAssign prefix1)
                prefix3 = prefix2 <> [ GoMutate "_" (GoVar cVar), GoMutate "_" (GoVar okVar) ]
                rest' = map (substByteMaybe v cVar okVar) rest
              in go prefix3 rest'
        _ -> go (Array.snoc prefix stmt) rest

    findAsciiInit prefix cVar okVar = do
      assignIdx <- Array.findLastIndex
        (\s -> case s of
          GoRaw { text } -> case parsePureAsciiAssignFull text of
            Just info -> info.cVar == cVar && info.okVar == okVar
            Nothing -> false
          _ -> false)
        prefix
      info <- case Array.index prefix assignIdx of
        Just (GoRaw { text }) -> parsePureAsciiAssignFull text
        _ -> Nothing
      let beforeAssign = Array.slice 0 assignIdx prefix
      declIdx <- Array.findLastIndex
        (\s -> case s of
          GoRaw { text } -> String.trim text == ("var " <> cVar <> " string")
          _ -> false)
        beforeAssign
      let between = Array.slice (declIdx + 1) assignIdx prefix
      if mentionsVar cVar between then Nothing
      else Just { assignIdx, declIdx, info }

    canUnboxByteMaybe :: String -> Array GoExpr -> Boolean
    canUnboxByteMaybe v = Array.all check
      where
      check = case _ of
        GoMutate "_" (GoVar x) | x == v -> true
        GoIndex x (GoInt 0) | matchFieldOfVar x == Just (Tuple v "V0") -> true
        e | matchFieldOfVar e == Just (Tuple v "V1") -> true
        e | matchNegatedV1 e == Just v -> true
        GoVar x -> x /= v
        GoRaw { text } -> not (String.contains (Pattern v) text)
        GoAssign k e -> k /= v && check e
        GoMutate k e -> k /= v && check e
        GoReturn e -> check e
        GoBlock ss -> Array.all check ss
        GoFor _ ss -> Array.all check ss
        GoForRange hdr ss -> not (String.contains (Pattern v) hdr) && Array.all check ss
        GoIfElse c y n -> check c && Array.all check y && Array.all check n
        GoCall fn args -> check fn && Array.all check args
        GoTypeApply fn _ -> check fn
        GoSelector e _ -> check e
        GoFuncBlock ps ss _ -> Array.all (\(Tuple p _) -> p /= v) ps && Array.all check ss
        GoFuncLit ps ss ret _ -> Array.all (\(Tuple p _) -> p /= v) ps && Array.all check ss && check ret
        GoConstructor _ _ _ args -> Array.all check args
        GoConstructorDict _ args -> Array.all check args
        GoConstructorAccess e _ _ _ _ -> check e
        GoBoxStructPointer _ e -> check e
        GoBoxIntArray e -> check e
        GoUnboxIntArray e -> check e
        GoFreshFilterArray e -> check e
        GoStructValue _ _ args -> Array.all check args
        GoRecordDict _ props -> Array.all (check <<< snd) props
        GoRecordUpdateNative _ o props -> check o && Array.all (check <<< snd) props
        GoRecordUpdateDict o props -> check o && Array.all (check <<< snd) props
        GoRecordUpdateStatic o _ u1 u2 -> check o && Array.all (check <<< snd) u1 && Array.all (check <<< snd) u2
        GoRecordAccess e _ -> check e
        GoStructAccess e _ -> check e
        GoRecordFieldAccess e _ -> check e
        GoRecordAccessStatic e _ _ -> check e
        GoBinOp _ l r -> check l && check r
        GoPrefixOp _ e -> check e
        GoTypeAssertion e _ -> check e
        GoIndex e i -> check e && check i
        GoIIFE k b body -> k /= v && check b && check body
        GoLetRec binds body -> Array.all (\(Tuple k e) -> k /= v && check e) binds && check body
        GoBranch bs d -> Array.all (\(Tuple c e) -> check c && check e) bs && check d
        _ -> true

    mentionsVar :: String -> Array GoExpr -> Boolean
    mentionsVar target = Array.any has
      where
      has = case _ of
        GoVar x -> x == target
        GoRaw { text } -> String.contains (Pattern target) text
        GoAssign k e -> k == target || has e
        GoMutate k e -> k == target || has e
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
        GoRecordDict _ props -> Array.any (has <<< snd) props
        GoRecordUpdateNative _ o props -> has o || Array.any (has <<< snd) props
        GoRecordUpdateDict o props -> has o || Array.any (has <<< snd) props
        GoRecordUpdateStatic o _ u1 u2 -> has o || Array.any (has <<< snd) u1 || Array.any (has <<< snd) u2
        GoRecordAccess e _ -> has e
        GoStructAccess e _ -> has e
        GoRecordFieldAccess e _ -> has e
        GoRecordAccessStatic e _ _ -> has e
        GoBinOp _ l r -> has l || has r
        GoPrefixOp _ e -> has e
        GoTypeAssertion e _ -> has e
        GoIndex e i -> has e || has i
        GoIIFE k b body -> k == target || has b || has body
        GoLetRec binds body -> Array.any (\(Tuple k e) -> k == target || has e) binds || has body
        GoBranch bs d -> Array.any (\(Tuple c e) -> has c || has e) bs || has d
        _ -> false

    substByteMaybe :: String -> String -> String -> GoExpr -> GoExpr
    substByteMaybe v cVar okVar = rw
      where
      rw = case _ of
        GoMutate "_" (GoVar x) | x == v -> GoMutate "_" (GoVar okVar)
        GoIndex x (GoInt 0) | matchFieldOfVar x == Just (Tuple v "V0") -> GoVar cVar
        e | matchFieldOfVar e == Just (Tuple v "V1") -> GoVar okVar
        e | matchNegatedV1 e == Just v -> GoPrefixOp "!" (GoVar okVar)
        GoAssign k e -> GoAssign k (rw e)
        GoMutate k e -> GoMutate k (rw e)
        GoReturn e -> GoReturn (rw e)
        GoBlock ss -> GoBlock (map rw ss)
        GoFor lbl ss -> GoFor lbl (map rw ss)
        GoForRange hdr ss -> GoForRange hdr (map rw ss)
        GoIfElse c y n -> GoIfElse (rw c) (map rw y) (map rw n)
        GoCall fn args -> GoCall (rw fn) (map rw args)
        GoTypeApply fn tys -> GoTypeApply (rw fn) tys
        GoSelector e f -> GoSelector (rw e) f
        GoFuncBlock ps ss rt -> GoFuncBlock ps (map rw ss) rt
        GoFuncLit ps ss ret rt -> GoFuncLit ps (map rw ss) (rw ret) rt
        GoConstructor tag sym tys args -> GoConstructor tag sym tys (map rw args)
        GoConstructorDict tag args -> GoConstructorDict tag (map rw args)
        GoConstructorAccess e sym tys i b -> GoConstructorAccess (rw e) sym tys i b
        GoBoxStructPointer h e -> GoBoxStructPointer h (rw e)
        GoBoxIntArray e -> GoBoxIntArray (rw e)
        GoUnboxIntArray e -> GoUnboxIntArray (rw e)
        GoFreshFilterArray e -> GoFreshFilterArray (rw e)
        GoStructValue n tys args -> GoStructValue n tys (map rw args)
        GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k e) -> Tuple k (rw e)) props)
        GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (rw o) (map (\(Tuple k e) -> Tuple k (rw e)) props)
        GoRecordUpdateDict o props -> GoRecordUpdateDict (rw o) (map (\(Tuple k e) -> Tuple k (rw e)) props)
        GoRecordUpdateStatic o sz u1 u2 -> GoRecordUpdateStatic (rw o) sz (map (\(Tuple k e) -> Tuple k (rw e)) u1) (map (\(Tuple k e) -> Tuple k (rw e)) u2)
        GoRecordAccess e f -> GoRecordAccess (rw e) f
        GoStructAccess e f -> GoStructAccess (rw e) f
        GoRecordFieldAccess e f -> GoRecordFieldAccess (rw e) f
        GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (rw e) sz idx
        GoBinOp op l r -> GoBinOp op (rw l) (rw r)
        GoPrefixOp op e -> GoPrefixOp op (rw e)
        GoTypeAssertion e ty -> GoTypeAssertion (rw e) ty
        GoIndex e i -> GoIndex (rw e) (rw i)
        GoIIFE k b body -> GoIIFE k (rw b) (rw body)
        GoLetRec binds body -> GoLetRec (map (\(Tuple k e) -> Tuple k (rw e)) binds) (rw body)
        GoBranch bs d -> GoBranch (map (\(Tuple c e) -> Tuple (rw c) (rw e)) bs) (rw d)
        other -> other

  goExpr :: Set String -> Set String -> GoExpr -> GoExpr
  goExpr asciiMaybes confirmed expr =
    case matchGeByte confirmed expr of
      Just r -> r
      Nothing -> case matchLeByte confirmed expr of
        Just r -> r
        Nothing -> case expr of
          GoCall (GoSelector (GoVar "gopurs_runtime") "CharCode") [ x ]
            | Just (Tuple v "V0") <- matchFieldOfVar x
            , Set.member v confirmed ->
                GoCall (GoVar "int64") [ GoIndex x (GoInt 0) ]
          GoCall (GoSelector sb "WriteString") [ x ]
            | Just (Tuple v "V0") <- matchFieldOfVar x
            , Set.member v confirmed ->
                GoCall (GoSelector (goExpr asciiMaybes confirmed sb) "WriteByte") [ GoIndex x (GoInt 0) ]
          GoCall (GoSelector sb "WriteString") [ GoString lit ]
            | Just code <- asciiByteOfLit lit ->
                GoCall (GoSelector (goExpr asciiMaybes confirmed sb) "WriteByte") [ GoCall (GoVar "byte") [ GoInt code ] ]
          GoCall (GoSelector (GoVar "gopurs_runtime") "AppendStr") [ buf, x ]
            | Just (Tuple v "V0") <- matchFieldOfVar x
            , Set.member v confirmed ->
                GoCall (GoVar "append") [ goExpr asciiMaybes confirmed buf, GoIndex x (GoInt 0) ]
          GoCall (GoSelector (GoVar "gopurs_runtime") "AppendStr") [ buf, GoString lit ]
            | Just code <- asciiByteOfLit lit ->
                GoCall (GoVar "append") [ goExpr asciiMaybes confirmed buf, GoCall (GoVar "byte") [ GoInt code ] ]
          GoBinOp op l (GoString lit)
            | (op == "==" || op == "!=" || op == "<" || op == "<=" || op == ">" || op == ">=")
            , Just (Tuple v "V0") <- matchFieldOfVar l
            , Set.member v confirmed
            , Just code <- asciiByteOfLit lit ->
                GoBinOp op (GoIndex l (GoInt 0)) (GoCall (GoVar "byte") [ GoInt code ])
          GoBinOp op (GoString lit) r
            | (op == "==" || op == "!=" || op == "<" || op == "<=" || op == ">" || op == ">=")
            , Just (Tuple v "V0") <- matchFieldOfVar r
            , Set.member v confirmed
            , Just code <- asciiByteOfLit lit ->
                GoBinOp op (GoCall (GoVar "byte") [ GoInt code ]) (GoIndex r (GoInt 0))
          GoBinOp op l (GoVar other)
            | (op == "==" || op == "!=")
            , Just (Tuple v "V0") <- matchFieldOfVar l
            , Set.member v confirmed
            , other /= v ->
                if op == "==" then
                  GoBinOp "&&"
                    (GoBinOp "==" (GoCall (GoVar "len") [ GoVar other ]) (GoInt 1))
                    (GoBinOp "==" (GoIndex (GoVar other) (GoInt 0)) (GoIndex l (GoInt 0)))
                else
                  GoBinOp "||"
                    (GoBinOp "!=" (GoCall (GoVar "len") [ GoVar other ]) (GoInt 1))
                    (GoBinOp "!=" (GoIndex (GoVar other) (GoInt 0)) (GoIndex l (GoInt 0)))
          GoBinOp op (GoVar other) r
            | (op == "==" || op == "!=")
            , Just (Tuple v "V0") <- matchFieldOfVar r
            , Set.member v confirmed
            , other /= v ->
                if op == "==" then
                  GoBinOp "&&"
                    (GoBinOp "==" (GoCall (GoVar "len") [ GoVar other ]) (GoInt 1))
                    (GoBinOp "==" (GoIndex (GoVar other) (GoInt 0)) (GoIndex r (GoInt 0)))
                else
                  GoBinOp "||"
                    (GoBinOp "!=" (GoCall (GoVar "len") [ GoVar other ]) (GoInt 1))
                    (GoBinOp "!=" (GoIndex (GoVar other) (GoInt 0)) (GoIndex r (GoInt 0)))
          GoCall callee [ x ]
            | Just (Tuple v "V0") <- matchFieldOfVar x
            , Set.member v confirmed
            , Just pred <- lookupPred callee ->
                goExpr asciiMaybes confirmed (substVarExpr pred.param x pred.expr)
          GoBinOp "&&" l r ->
            let
              l' = goExpr asciiMaybes confirmed l
              confirmedR = Set.union confirmed (extractTrueConfirmed asciiMaybes l)
            in GoBinOp "&&" l' (goExpr asciiMaybes confirmedR r)
          GoIfElse c y n ->
            let
              c' = goExpr asciiMaybes confirmed c
              confirmedYes = Set.union confirmed (extractTrueConfirmed asciiMaybes c)
              confirmedNo = case c of
                GoPrefixOp "!" inner -> Set.union confirmed (extractTrueConfirmed asciiMaybes inner)
                _ -> confirmed
            in GoIfElse c' (goStmts asciiMaybes confirmedYes y) (goStmts asciiMaybes confirmedNo n)
          GoBlock inner -> GoBlock (goStmts asciiMaybes confirmed inner)
          GoFor lbl inner -> GoFor lbl (goStmts asciiMaybes confirmed inner)
          GoForRange hdr inner -> GoForRange hdr (goStmts asciiMaybes confirmed inner)
          GoAssign k e -> GoAssign k (goExpr asciiMaybes confirmed e)
          GoMutate k e -> GoMutate k (goExpr asciiMaybes confirmed e)
          GoReturn e -> GoReturn (goExpr asciiMaybes confirmed e)
          GoCall fn args -> GoCall (goExpr asciiMaybes confirmed fn) (map (goExpr asciiMaybes confirmed) args)
          GoTypeApply fn tys -> GoTypeApply (goExpr asciiMaybes confirmed fn) tys
          GoSelector e f -> GoSelector (goExpr asciiMaybes confirmed e) f
          GoFuncBlock ps inner rt ->
            let
              shadow = Set.fromFoldable (map fst ps)
              m' = Set.difference asciiMaybes shadow
              c' = Set.difference confirmed shadow
            in GoFuncBlock ps (goStmts m' c' inner) rt
          GoFuncLit ps inner ret rt ->
            let
              shadow = Set.fromFoldable (map fst ps)
              m' = Set.difference asciiMaybes shadow
              c' = Set.difference confirmed shadow
            in GoFuncLit ps (goStmts m' c' inner) (goExpr m' c' ret) rt
          GoConstructor tag sym tys args -> GoConstructor tag sym tys (map (goExpr asciiMaybes confirmed) args)
          GoConstructorDict tag args -> GoConstructorDict tag (map (goExpr asciiMaybes confirmed) args)
          GoConstructorAccess e sym tys i b -> GoConstructorAccess (goExpr asciiMaybes confirmed e) sym tys i b
          GoBoxStructPointer h e -> GoBoxStructPointer h (goExpr asciiMaybes confirmed e)
          GoBoxIntArray e -> GoBoxIntArray (goExpr asciiMaybes confirmed e)
          GoUnboxIntArray e -> GoUnboxIntArray (goExpr asciiMaybes confirmed e)
          GoFreshFilterArray e -> GoFreshFilterArray (goExpr asciiMaybes confirmed e)
          GoStructValue n tys args -> GoStructValue n tys (map (goExpr asciiMaybes confirmed) args)
          GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) props)
          GoRecordUpdateNative ty o props -> GoRecordUpdateNative ty (goExpr asciiMaybes confirmed o) (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) props)
          GoRecordUpdateDict o props -> GoRecordUpdateDict (goExpr asciiMaybes confirmed o) (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) props)
          GoRecordUpdateStatic o sz u1 u2 ->
            GoRecordUpdateStatic (goExpr asciiMaybes confirmed o) sz
              (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) u1)
              (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) u2)
          GoRecordAccess e f -> GoRecordAccess (goExpr asciiMaybes confirmed e) f
          GoStructAccess e f -> GoStructAccess (goExpr asciiMaybes confirmed e) f
          GoRecordFieldAccess e f -> GoRecordFieldAccess (goExpr asciiMaybes confirmed e) f
          GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (goExpr asciiMaybes confirmed e) sz idx
          GoBinOp op l r -> GoBinOp op (goExpr asciiMaybes confirmed l) (goExpr asciiMaybes confirmed r)
          GoPrefixOp op e -> GoPrefixOp op (goExpr asciiMaybes confirmed e)
          GoTypeAssertion e ty -> GoTypeAssertion (goExpr asciiMaybes confirmed e) ty
          GoIndex e i -> GoIndex (goExpr asciiMaybes confirmed e) (goExpr asciiMaybes confirmed i)
          GoIIFE k b body -> GoIIFE k (goExpr asciiMaybes confirmed b) (goExpr (Set.delete k asciiMaybes) (Set.delete k confirmed) body)
          GoLetRec binds body -> GoLetRec (map (\(Tuple k v) -> Tuple k (goExpr asciiMaybes confirmed v)) binds) (goExpr asciiMaybes confirmed body)
          GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (goExpr asciiMaybes confirmed c) (goExpr asciiMaybes confirmed v)) bs) (goExpr asciiMaybes confirmed d)
          other -> other

  lookupPred :: GoExpr -> Maybe SimpleStringPred
  lookupPred = case _ of
    GoRef (SymbolReference sym) -> Map.lookup sym.name predMap
    GoRef (LocalReference name) -> Map.lookup name predMap
    GoVar name -> Map.lookup name predMap
    _ -> Nothing
-- | Post-SliceProducerFusion loop-level ASCII versioning:
-- | When a function declares one or more `__ascii_<p>` booleans and contains a
-- | `GoFor` loop that tests them inside the loop body, split the `GoFor` into
-- | `if __ascii_p1 && ... { <ASCII-specialized fast loop> } else { <UTF-16 fallback loop> }`,
-- | renaming ONLY labels defined inside the duplicated loop so outer gotos stay intact.
versionAsciiLoops :: Array GoDecl -> Array GoDecl
versionAsciiLoops decls =
  let
    predMap = collectSimpleStringPredicates decls
  in
    map (rewriteDecl predMap) decls
  where
  rewriteDecl predMap = case _ of
    GoFunctionDecl fn ->
      let
        body1 = hoistConstBorrowArrays fn.body
        body2 = versionExpr predMap Set.empty body1
        body3 = SpanFastScan.optimizeExpr body2
      in
        GoFunctionDecl (fn { body = body3 })
    other -> other

  -- Hoist loop-invariant `gopurs_runtime.Borrow{String,Int,Float}Array(Get_*())`
  -- calls out of enclosing `GoFor` / `GoForRange` loops (top-level pure cached
  -- getters are immutable, so hoisting avoids repeated `sync.Once` atomic loads).
  hoistConstBorrowArrays :: GoExpr -> GoExpr
  hoistConstBorrowArrays = goOuter 0 >>> _.expr
    where
    isBorrowConst = case _ of
      GoCall (GoSelector (GoVar "gopurs_runtime") bfn) [ GoCall (GoRef (SymbolReference sym)) [] ]
        | (bfn == "BorrowStringArray" || bfn == "BorrowIntArray" || bfn == "BorrowFloatArray")
        , String.stripPrefix (Pattern "Get_") sym.name /= Nothing ->
            Just (bfn <> ":" <> sym.name)
      _ -> Nothing

    hoistInLoop :: Int -> GoExpr -> { nextId :: Int, decls :: Array GoExpr, byKey :: Map String String, expr :: GoExpr }
    hoistInLoop id0 root =
      let
        r = rw { nextId: id0, decls: [], byKey: Map.empty } root
      in { nextId: r.st.nextId, decls: r.st.decls, byKey: r.st.byKey, expr: r.expr }
      where
      rw st expr = case isBorrowConst expr of
        Just key -> case Map.lookup key st.byKey of
          Just v -> { st, expr: GoVar v }
          Nothing ->
            let
              v = "__hoist_arr_" <> show st.nextId
              st' =
                { nextId: st.nextId + 1
                , decls: st.decls <> [ GoAssign v expr, GoMutate "_" (GoVar v) ]
                , byKey: Map.insert key v st.byKey
                }
            in { st: st', expr: GoVar v }
        Nothing -> case expr of
          GoBlock ss ->
            let r = rwList st ss
            in { st: r.st, expr: GoBlock r.xs }
          GoFor lbl ss ->
            let r = rwList st ss
            in { st: r.st, expr: GoFor lbl r.xs }
          GoForRange hdr ss ->
            let r = rwList st ss
            in { st: r.st, expr: GoForRange hdr r.xs }
          GoIfElse c y n ->
            let
              rc = rw st c
              ry = rwList rc.st y
              rn = rwList ry.st n
            in { st: rn.st, expr: GoIfElse rc.expr ry.xs rn.xs }
          GoAssign k e ->
            let r = rw st e
            in { st: r.st, expr: GoAssign k r.expr }
          GoMutate k e ->
            let r = rw st e
            in { st: r.st, expr: GoMutate k r.expr }
          GoReturn e ->
            let r = rw st e
            in { st: r.st, expr: GoReturn r.expr }
          GoCall (GoFuncBlock [] ss rt) [] ->
            let r = rwList st ss
            in { st: r.st, expr: GoCall (GoFuncBlock [] r.xs rt) [] }
          GoCall (GoFuncLit [] ss ret rt) [] ->
            let
              rs = rwList st ss
              re = rw rs.st ret
            in { st: re.st, expr: GoCall (GoFuncLit [] rs.xs re.expr rt) [] }
          GoCall fn args ->
            let
              rf = rw st fn
              ra = rwList rf.st args
            in { st: ra.st, expr: GoCall rf.expr ra.xs }
          GoBinOp op l r ->
            let
              rl = rw st l
              rr = rw rl.st r
            in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
          GoPrefixOp op e ->
            let r = rw st e
            in { st: r.st, expr: GoPrefixOp op r.expr }
          GoStructValue n tys args ->
            let r = rwList st args
            in { st: r.st, expr: GoStructValue n tys r.xs }
          GoRecordDict ty ps ->
            let r = foldl (\a (Tuple k e) -> let re = rw a.st e in { st: re.st, ps: Array.snoc a.ps (Tuple k re.expr) }) { st, ps: [] } ps
            in { st: r.st, expr: GoRecordDict ty r.ps }
          GoRecordUpdateNative ty o ps ->
            let
              ro = rw st o
              r = foldl (\a (Tuple k e) -> let re = rw a.st e in { st: re.st, ps: Array.snoc a.ps (Tuple k re.expr) }) { st: ro.st, ps: [] } ps
            in { st: r.st, expr: GoRecordUpdateNative ty ro.expr r.ps }
          other -> { st, expr: other }

      rwList st xs = foldl (\a x -> let r = rw a.st x in { st: r.st, xs: Array.snoc a.xs r.expr }) { st, xs: [] } xs

    goOuter id0 = case _ of
      loop@(GoFor _ _) ->
        let r = hoistInLoop id0 loop
        in if Array.null r.decls then { nextId: id0, expr: loop }
           else { nextId: r.nextId, expr: GoBlock (r.decls <> [ r.expr ]) }
      loop@(GoForRange _ _) ->
        let r = hoistInLoop id0 loop
        in if Array.null r.decls then { nextId: id0, expr: loop }
           else { nextId: r.nextId, expr: GoBlock (r.decls <> [ r.expr ]) }
      GoBlock ss ->
        let r = goOuterList id0 ss
        in { nextId: r.nextId, expr: GoBlock r.xs }
      GoIfElse c y n ->
        let
          ry = goOuterList id0 y
          rn = goOuterList ry.nextId n
        in { nextId: rn.nextId, expr: GoIfElse c ry.xs rn.xs }
      GoFuncBlock ps ss rt ->
        let r = goOuterList id0 ss
        in { nextId: r.nextId, expr: GoFuncBlock ps r.xs rt }
      GoFuncLit ps ss ret rt ->
        let
          rs = goOuterList id0 ss
          re = goOuter rs.nextId ret
        in { nextId: re.nextId, expr: GoFuncLit ps rs.xs re.expr rt }
      GoAssign k e ->
        let r = goOuter id0 e
        in { nextId: r.nextId, expr: GoAssign k r.expr }
      GoMutate k e ->
        let r = goOuter id0 e
        in { nextId: r.nextId, expr: GoMutate k r.expr }
      GoReturn e ->
        let r = goOuter id0 e
        in { nextId: r.nextId, expr: GoReturn r.expr }
      GoCall fn args ->
        let
          rf = goOuter id0 fn
          ra = goOuterList rf.nextId args
        in { nextId: ra.nextId, expr: GoCall rf.expr ra.xs }
      other -> { nextId: id0, expr: other }

    goOuterList id0 xs = foldl (\a x -> let r = goOuter a.nextId x in { nextId: r.nextId, xs: Array.snoc a.xs r.expr }) { nextId: id0, xs: [] } xs

  parseDeclaredAsciiVar :: GoExpr -> Maybe String
  parseDeclaredAsciiVar = case _ of
    GoRaw { text } ->
      let t = String.trim text
      in case String.stripPrefix (Pattern "__ascii_") t of
        Just rest -> case String.indexOf (Pattern " := ") rest of
          Just idx ->
            let rhs = String.trim (String.drop (idx + 4) rest)
            in if rhs == "false" || rhs == "true" then Nothing
               else Just ("__ascii_" <> String.take idx rest)
          Nothing -> Nothing
        Nothing -> Nothing
    _ -> Nothing

  collectUsedAsciiVars :: Set String -> GoExpr -> Set String
  collectUsedAsciiVars avail = go Set.empty
    where
    availList = Array.fromFoldable avail
    go acc = case _ of
      GoVar v | Set.member v avail -> Set.insert v acc
      GoRaw { text } ->
        foldl (\a v -> if String.contains (Pattern v) text then Set.insert v a else a) acc availList
      GoBlock ss -> foldl go acc ss
      GoFor _ ss -> foldl go acc ss
      GoForRange _ ss -> foldl go acc ss
      GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
      GoAssign _ e -> go acc e
      GoMutate _ e -> go acc e
      GoReturn e -> go acc e
      GoCall fn args -> foldl go (go acc fn) args
      GoTypeApply fn _ -> go acc fn
      GoSelector e _ -> go acc e
      GoFuncBlock _ ss _ -> foldl go acc ss
      GoFuncLit _ ss ret _ -> go (foldl go acc ss) ret
      GoBinOp _ l r -> go (go acc l) r
      GoPrefixOp _ e -> go acc e
      GoIndex e i -> go (go acc e) i
      GoStructValue _ _ args -> foldl go acc args
      GoConstructor _ _ _ args -> foldl go acc args
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> go a e) acc ps
      GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> go a e) (go acc o) ps
      _ -> acc

  versionExpr :: Map String SimpleStringPred -> Set String -> GoExpr -> GoExpr
  versionExpr predMap = go
    where
    versionLoop avail loop =
      let used = collectUsedAsciiVars avail loop
      in if Set.isEmpty used then loop
         else
           let
             cond = case Array.uncons (Array.fromFoldable used) of
               Just { head, tail } -> foldl (\a v -> GoBinOp "&&" a (GoVar v)) (GoVar head) tail
               Nothing -> rawGo "false"
             fastLoop = simplifyAsciiTrue predMap used loop
             slowLoop = suffixAllLocalLabels "__avfb" loop
           in GoIfElse cond [ fastLoop ] [ slowLoop ]

    goStmts :: Set String -> Array GoExpr -> Array GoExpr
    goStmts avail0 = _.out <<< foldl
      (\acc stmt ->
        let
          stmt' = go acc.avail stmt
          avail' = case parseDeclaredAsciiVar stmt of
            Just v -> Set.insert v acc.avail
            Nothing -> acc.avail
        in { avail: avail', out: Array.snoc acc.out stmt' })
      { avail: avail0, out: [] }

    go :: Set String -> GoExpr -> GoExpr
    go avail = case _ of
      loop@(GoFor lbl ss) ->
        let used = collectUsedAsciiVars avail loop
        in if Set.isEmpty used then GoFor lbl (goStmts avail ss)
           else versionLoop avail loop
      loop@(GoForRange hdr ss) ->
        let used = collectUsedAsciiVars avail loop
        in if Set.isEmpty used then GoForRange hdr (goStmts avail ss)
           else versionLoop avail loop
      GoBlock ss -> GoBlock (goStmts avail ss)
      GoIfElse c y n -> GoIfElse (go avail c) (goStmts avail y) (goStmts avail n)
      GoAssign k e -> GoAssign k (go avail e)
      GoMutate k e -> GoMutate k (go avail e)
      GoReturn e -> GoReturn (go avail e)
      GoCall fn args -> GoCall (go avail fn) (map (go avail) args)
      GoFuncBlock ps ss rt -> GoFuncBlock ps (goStmts avail ss) rt
      GoFuncLit ps ss ret rt -> GoFuncLit ps (goStmts avail ss) (go avail ret) rt
      other -> other
rewriteAsciiCalls :: Map String AsciiTarget -> Map String String -> GoExpr -> { expr :: GoExpr, used :: Set String }
rewriteAsciiCalls targets = go
  where
  goStmts known stmts =
    foldl
      (\acc stmt ->
        let
          r = go acc.known stmt
          nextKnown = case stmt of
            GoAssign k (GoVar src) -> case Map.lookup src acc.known of
              Just asciiVar -> Map.insert k asciiVar acc.known
              Nothing -> Map.delete k acc.known
            GoAssign k _ -> Map.delete k acc.known
            GoMutate k _ | String.indexOf (Pattern "var ") k /= Just 0 -> Map.delete k acc.known
            _ -> acc.known
        in
          { known: nextKnown, stmts: Array.snoc acc.stmts r.expr, used: Set.union acc.used r.used }
      )
      { known, stmts: [], used: Set.empty }
      stmts

  goExprs known exprs =
    foldl
      (\acc e ->
        let r = go known e
        in { exprs: Array.snoc acc.exprs r.expr, used: Set.union acc.used r.used })
      { exprs: [], used: Set.empty }
      exprs

  goProps :: forall k. Map String String -> Array (Tuple k GoExpr) -> { props :: Array (Tuple k GoExpr), used :: Set String }
  goProps known props =
    foldl
      (\acc (Tuple k v) ->
        let r = go known v
        in { props: Array.snoc acc.props (Tuple k r.expr), used: Set.union acc.used r.used })
      { props: [], used: Set.empty }
      props

  go :: Map String String -> GoExpr -> { expr :: GoExpr, used :: Set String }
  go known = case _ of
    GoCall (GoRef (SymbolReference sym)) args ->
      let ra = goExprs known args
      in case Map.lookup sym.name targets of
        Just target | Array.length ra.exprs == target.arity ->
          let
            isKnownAsciiArg = case _ of
              GoVar v -> Map.member v known
              GoCall (GoFuncBlock [ Tuple "_n" TypeInt64, Tuple "_s" TypeString ] [ GoIfElse (GoVar _) _ [], GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ GoVar "_n", GoVar "_s" ]) ] TypeString) [ _, sExpr ]
                | fn == "StringTakeCU" || fn == "StringDropCU" -> isKnownAsciiArg sExpr
              GoCall (GoFuncBlock [ Tuple "_a" TypeInt64, Tuple "_b" TypeInt64, Tuple "_s" TypeString ] [ GoIfElse (GoVar _) _ [], GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "StringSliceCU") [ GoVar "_a", GoVar "_b", GoVar "_s" ]) ] TypeString) [ _, _, sExpr ] ->
                isKnownAsciiArg sExpr
              GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ _, sExpr ]
                | fn == "SliceTakeASCII" || fn == "SliceDropASCII" || fn == "StringTakeCU" || fn == "StringDropCU" -> isKnownAsciiArg sExpr
              GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ _, _, sExpr ]
                | fn == "SliceRangeASCII" || fn == "StringSliceCU" -> isKnownAsciiArg sExpr
              _ -> false
            allKnown = Array.all
              (\idx -> case Array.index ra.exprs idx of
                Just arg -> isKnownAsciiArg arg
                Nothing -> false)
              target.hoistParamIndices
          in if allKnown then
              { expr: GoCall (GoRef (SymbolReference target.asciiSym)) ra.exprs
              , used: Set.insert sym.name ra.used
              }
            else
              { expr: GoCall (GoRef (SymbolReference sym)) ra.exprs, used: ra.used }
        _ ->
          { expr: GoCall (GoRef (SymbolReference sym)) ra.exprs, used: ra.used }
    GoCall fn args ->
      let
        rf = go known fn
        ra = goExprs known args
      in { expr: GoCall rf.expr ra.exprs, used: Set.union rf.used ra.used }
    GoBlock inner ->
      let r = goStmts known inner
      in { expr: GoBlock r.stmts, used: r.used }
    GoFor lbl inner ->
      let r = goStmts known inner
      in { expr: GoFor lbl r.stmts, used: r.used }
    GoForRange hdr inner ->
      let r = goStmts known inner
      in { expr: GoForRange hdr r.stmts, used: r.used }
    GoIfElse c y n ->
      let
        rc = go known c
        ry = goStmts known y
        rn = goStmts known n
      in { expr: GoIfElse rc.expr ry.stmts rn.stmts, used: Set.union rc.used (Set.union ry.used rn.used) }
    GoAssign k e ->
      let r = go known e
      in { expr: GoAssign k r.expr, used: r.used }
    GoMutate k e ->
      let r = go known e
      in { expr: GoMutate k r.expr, used: r.used }
    GoReturn e ->
      let r = go known e
      in { expr: GoReturn r.expr, used: r.used }
    GoTypeApply fn tys ->
      let r = go known fn
      in { expr: GoTypeApply r.expr tys, used: r.used }
    GoSelector e f ->
      let r = go known e
      in { expr: GoSelector r.expr f, used: r.used }
    GoFuncBlock ps inner rt ->
      let
        known' = foldl (\m (Tuple p _) -> Map.delete p m) known ps
        r = goStmts known' inner
      in { expr: GoFuncBlock ps r.stmts rt, used: r.used }
    GoFuncLit ps inner ret rt ->
      let
        known' = foldl (\m (Tuple p _) -> Map.delete p m) known ps
        rb = goStmts known' inner
        rr = go rb.known ret
      in { expr: GoFuncLit ps rb.stmts rr.expr rt, used: Set.union rb.used rr.used }
    GoConstructor tag sym tys args ->
      let r = goExprs known args
      in { expr: GoConstructor tag sym tys r.exprs, used: r.used }
    GoConstructorDict tag args ->
      let r = goExprs known args
      in { expr: GoConstructorDict tag r.exprs, used: r.used }
    GoConstructorAccess e sym tys i b ->
      let r = go known e
      in { expr: GoConstructorAccess r.expr sym tys i b, used: r.used }
    GoBoxStructPointer h e ->
      let r = go known e
      in { expr: GoBoxStructPointer h r.expr, used: r.used }
    GoBoxIntArray e ->
      let r = go known e
      in { expr: GoBoxIntArray r.expr, used: r.used }
    GoUnboxIntArray e ->
      let r = go known e
      in { expr: GoUnboxIntArray r.expr, used: r.used }
    GoFreshFilterArray e ->
      let r = go known e
      in { expr: GoFreshFilterArray r.expr, used: r.used }
    GoStructValue n tys args ->
      let r = goExprs known args
      in { expr: GoStructValue n tys r.exprs, used: r.used }
    GoRecordDict ty props ->
      let r = goProps known props
      in { expr: GoRecordDict ty r.props, used: r.used }
    GoRecordUpdateNative ty o props ->
      let
        ro = go known o
        rp = goProps known props
      in { expr: GoRecordUpdateNative ty ro.expr rp.props, used: Set.union ro.used rp.used }
    GoRecordUpdateDict o props ->
      let
        ro = go known o
        rp = goProps known props
      in { expr: GoRecordUpdateDict ro.expr rp.props, used: Set.union ro.used rp.used }
    GoRecordUpdateStatic o sz u1 u2 ->
      let
        ro = go known o
        r1 = goProps known u1
        r2 = goProps known u2
      in { expr: GoRecordUpdateStatic ro.expr sz r1.props r2.props, used: Set.union ro.used (Set.union r1.used r2.used) }
    GoRecordAccess e f ->
      let r = go known e
      in { expr: GoRecordAccess r.expr f, used: r.used }
    GoStructAccess e f ->
      let r = go known e
      in { expr: GoStructAccess r.expr f, used: r.used }
    GoRecordFieldAccess e f ->
      let r = go known e
      in { expr: GoRecordFieldAccess r.expr f, used: r.used }
    GoRecordAccessStatic e sz idx ->
      let r = go known e
      in { expr: GoRecordAccessStatic r.expr sz idx, used: r.used }
    GoBinOp op l r ->
      let
        rl = go known l
        rr = go known r
      in { expr: GoBinOp op rl.expr rr.expr, used: Set.union rl.used rr.used }
    GoPrefixOp op e ->
      let r = go known e
      in { expr: GoPrefixOp op r.expr, used: r.used }
    GoTypeAssertion e ty ->
      let r = go known e
      in { expr: GoTypeAssertion r.expr ty, used: r.used }
    GoIndex e i ->
      let
        re = go known e
        ri = go known i
      in { expr: GoIndex re.expr ri.expr, used: Set.union re.used ri.used }
    GoIIFE k b body ->
      let
        rb = go known b
        rbody = go (Map.delete k known) body
      in { expr: GoIIFE k rb.expr rbody.expr, used: Set.union rb.used rbody.used }
    GoLetRec binds body ->
      let
        known' = foldl (\m (Tuple k _) -> Map.delete k m) known binds
        rb = goProps known' binds
        rbody = go known' body
      in { expr: GoLetRec rb.props rbody.expr, used: Set.union rb.used rbody.used }
    GoBranch bs d ->
      let
        rbs = foldl
          (\acc (Tuple c v) ->
            let
              rc = go known c
              rv = go known v
            in { items: Array.snoc acc.items (Tuple rc.expr rv.expr), used: Set.union acc.used (Set.union rc.used rv.used) })
          { items: [], used: Set.empty }
          bs
        rd = go known d
      in { expr: GoBranch rbs.items rd.expr, used: Set.union rbs.used rd.used }
    other -> { expr: other, used: Set.empty }
