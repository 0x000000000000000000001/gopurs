module Gopurs.Opt.Linear.LinearOrdMapOwned.ShortStrHoist
  ( hoistShortStrMemberDecls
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
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis (exprMentionsAny)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Types (containsIdent)

-- ---- Loop-invariant short-string OrdMap borrow & 3-part key prep hoisting ----
-- Hoists `OrdMapBorrowStrShort(dict)` outside read-only loops and
-- `OrdStrShortPrep3(pre, suf)` outside inner loops around fused
-- `OrdMapMemberStr3Key(pre, mid, suf, dict)` probes, dispatching 1-byte `mid`
-- probes to inlineable `OrdStrShortView.LookupPacked` with exact fallback.

type Member3Site =
  { cand :: String
  , pre :: String
  , mid :: String
  , suf :: String
  , dict :: String
  }

type DenseIntLookupSite =
  { mapVar :: String
  , valTy :: GoType
  }

matchIntLookupIIFE :: GoExpr -> Maybe { keyTy :: GoType, keyExpr :: GoExpr, mapVar :: String, unboxFn :: GoExpr, adtName :: String, valTy :: GoType, rawCall :: GoExpr }
matchIntLookupIIFE = case _ of
  GoCall
    (GoFuncBlock [ Tuple "_k" keyTy, Tuple "_m" TypeValue ]
      [ GoAssign "_unbox" unboxFn
      , rawStmt@(GoRaw rawCall)
      , GoReturn (GoStructValue adtName [ valTy, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
      ]
      (TypeStructValue _ [ _, TypeBool ]))
    [ keyExpr, GoVar mapVar ]
    | isSimpleIdent mapVar
    , String.trim rawCall.text == "_v, _ok := gopurs_runtime.OrdMapLookupIntTyped(_k, _m, _unbox)" ->
        Just { keyTy, keyExpr, mapVar, unboxFn, adtName, valTy, rawCall: rawStmt }
  _ -> Nothing

isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  let len = CU.length s
  in len > 0 && checkStart (CU.charAt 0 s) && checkRest 1
  where
  checkStart = case _ of
    Just c -> (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
    Nothing -> false
  checkRest i
    | i >= CU.length s = true
    | otherwise = case CU.charAt i s of
        Just c | (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' -> checkRest (i + 1)
        _ -> false

parseMember3KeyRaw :: String -> Maybe Member3Site
parseMember3KeyRaw raw = do
  let t = String.trim raw
  prefix <- String.stripSuffix (Pattern "); __omk_ok") t
  idx <- String.indexOf (Pattern ", __omk_ok := gopurs_runtime.OrdMapMemberStr3Key(") prefix
  let
    cand = String.trim (CU.take idx prefix)
    argsStr = CU.drop (idx + CU.length ", __omk_ok := gopurs_runtime.OrdMapMemberStr3Key(") prefix
    args = map String.trim (String.split (Pattern ",") argsStr)
  case args of
    [ pre, mid, suf, dict ]
      | isSimpleIdent cand && isSimpleIdent pre && isSimpleIdent mid && isSimpleIdent suf && isSimpleIdent dict ->
          Just { cand, pre, mid, suf, dict }
    _ -> Nothing

flattenBlocks :: Array GoExpr -> Array GoExpr
flattenBlocks = Array.concatMap case _ of
  GoBlock inner -> flattenBlocks inner
  other -> [ other ]

hoistShortStrMemberDecls :: Array GoDecl -> Array GoDecl
hoistShortStrMemberDecls = map hoistDecl
  where
  hoistDecl = case _ of
    GoFunctionDecl fn ->
      if not (hasHoistableSite fn.body) then GoFunctionDecl fn
      else
        let
          aliases = collectSingleCopyAliases fn.body
          initScope = Set.fromFoldable (map fst fn.params)
          r = rwExpr aliases { inScope: initScope, borrowed: Map.empty, prepped: Map.empty, denseBorrowed: Map.empty, singleBytes: Map.empty } 0 fn.body
        in GoFunctionDecl (fn { body = r.expr })
    other -> other

  hasHoistableSite :: GoExpr -> Boolean
  hasHoistableSite expr = case matchIntLookupIIFE expr of
    Just _ -> true
    Nothing -> case expr of
      GoIfElse (GoRaw { text }) y n ->
        (case parseMember3KeyRaw text of
          Just _ -> true
          Nothing -> false) || Array.any hasHoistableSite y || Array.any hasHoistableSite n
      GoBlock ss -> Array.any hasHoistableSite ss
      GoFor _ ss -> Array.any hasHoistableSite ss
      GoForRange _ ss -> Array.any hasHoistableSite ss
      GoIfElse c y n -> hasHoistableSite c || Array.any hasHoistableSite y || Array.any hasHoistableSite n
      GoFuncBlock _ ss _ -> Array.any hasHoistableSite ss
      GoFuncLit _ ss e _ -> Array.any hasHoistableSite ss || hasHoistableSite e
      GoCall f as -> hasHoistableSite f || Array.any hasHoistableSite as
      GoAssign _ e -> hasHoistableSite e
      GoMutate _ e -> hasHoistableSite e
      GoReturn e -> hasHoistableSite e
      GoRecordDict _ ps -> Array.any (hasHoistableSite <<< snd) ps
      GoRecordUpdateNative _ o ps -> hasHoistableSite o || Array.any (hasHoistableSite <<< snd) ps
      GoStructValue _ _ as -> Array.any hasHoistableSite as
      GoConstructor _ _ _ as -> Array.any hasHoistableSite as
      GoIIFE _ e b -> hasHoistableSite e || hasHoistableSite b
      _ -> false

  collectSingleCopyAliases :: GoExpr -> Map String String
  collectSingleCopyAliases root =
    let
      st = scan { counts: Map.empty, mutated: Set.empty, copies: Map.empty, conflict: Set.empty } root
    in Map.fromFoldable $ Array.mapMaybe
      (\(Tuple a b) ->
        if not (Set.member a st.conflict)
          && not (Set.member a st.mutated)
          && not (Set.member b st.mutated)
          && fromMaybe 0 (Map.lookup b st.counts) <= 1
          && not (varWrittenInRaw a root)
          && not (varWrittenInRaw b root)
        then Just (Tuple a b)
        else Nothing)
      (Map.toUnfoldable st.copies :: Array (Tuple String String))
    where
    bump v m = Map.insert v (fromMaybe 0 (Map.lookup v m) + 1) m
    markVarDecl lhs s = case extractDeclVar lhs of
      Just v -> s { counts = bump v s.counts, conflict = Set.insert v s.conflict }
      Nothing -> if lhs == "_" then s else s { mutated = Set.insert lhs s.mutated }
    scan s = case _ of
      GoAssign v rhs ->
        let
          s1 = s { counts = bump v s.counts }
          s2 = case rhs of
            GoVar b | isSimpleIdent b && b /= v ->
              case Map.lookup v s1.copies of
                Nothing -> s1 { copies = Map.insert v b s1.copies }
                Just prev | prev == b -> s1
                Just _ -> s1 { conflict = Set.insert v s1.conflict }
            _ -> s1 { conflict = Set.insert v s1.conflict }
        in scan s2 rhs
      GoMutate lhs rhs -> scan (markVarDecl lhs s) rhs
      GoBlock ss -> foldl scan s ss
      GoFor _ ss -> foldl scan s ss
      GoForRange hdr ss ->
        let s1 = foldl (\acc v -> acc { counts = bump v acc.counts }) s (extractRangeBinders hdr)
        in foldl scan s1 ss
      GoIfElse c y n -> foldl scan (foldl scan (scan s c) y) n
      GoFuncBlock ps ss _ ->
        let s1 = foldl (\acc (Tuple p _) -> acc { counts = bump p acc.counts }) s ps
        in foldl scan s1 ss
      GoFuncLit ps ss e _ ->
        let s1 = foldl (\acc (Tuple p _) -> acc { counts = bump p acc.counts }) s ps
        in scan (foldl scan s1 ss) e
      GoCall f as -> foldl scan (scan s f) as
      GoReturn e -> scan s e
      GoRecordDict _ ps -> foldl (\acc (Tuple _ e) -> scan acc e) s ps
      GoRecordUpdateNative _ o ps -> foldl (\acc (Tuple _ e) -> scan acc e) (scan s o) ps
      GoStructValue _ _ as -> foldl scan s as
      GoConstructor _ _ _ as -> foldl scan s as
      GoIIFE v e b -> scan (scan (s { counts = bump v s.counts }) e) b
      GoLetRec bs b ->
        let s1 = foldl (\acc (Tuple v _) -> acc { counts = bump v acc.counts }) s bs
        in scan (foldl (\acc (Tuple _ e) -> scan acc e) s1 bs) b
      _ -> s

  varWrittenInRaw :: String -> GoExpr -> Boolean
  varWrittenInRaw v = check
    where
    check = case _ of
      GoRaw { text } ->
        containsIdent v text &&
          (String.contains (Pattern (v <> " =")) text
            || String.contains (Pattern (v <> " :=")) text
            || String.contains (Pattern ("var " <> v <> " ")) text)
      GoBlock ss -> Array.any check ss
      GoFor _ ss -> Array.any check ss
      GoForRange _ ss -> Array.any check ss
      GoIfElse c y n -> check c || Array.any check y || Array.any check n
      GoFuncBlock _ ss _ -> Array.any check ss
      GoFuncLit _ ss e _ -> Array.any check ss || check e
      GoCall f as -> check f || Array.any check as
      GoAssign _ e -> check e
      GoMutate _ e -> check e
      GoReturn e -> check e
      GoRecordDict _ ps -> Array.any (check <<< snd) ps
      GoRecordUpdateNative _ o ps -> check o || Array.any (check <<< snd) ps
      GoStructValue _ _ as -> Array.any check as
      GoConstructor _ _ _ as -> Array.any check as
      GoIIFE _ e b -> check e || check b
      _ -> false

  resolveAlias :: Map String String -> String -> String
  resolveAlias aliases = go 0
    where
    go d v
      | d >= 8 = v
      | otherwise = case Map.lookup v aliases of
          Just b -> go (d + 1) b
          Nothing -> v

  aliasGroup :: Map String String -> String -> Set String
  aliasGroup aliases canon =
    foldl (\acc (Tuple a _) -> if resolveAlias aliases a == canon then Set.insert a acc else acc)
      (Set.singleton canon)
      (Map.toUnfoldable aliases :: Array (Tuple String String))

  extractDeclVar :: String -> Maybe String
  extractDeclVar lhs = do
    rest <- String.stripPrefix (Pattern "var ") (String.trim lhs)
    v <- Array.head (String.split (Pattern " ") rest)
    if isSimpleIdent v then Just v else Nothing

  extractRangeBinders :: String -> Array String
  extractRangeBinders hdr = case String.indexOf (Pattern ":=") hdr of
    Nothing -> []
    Just idx ->
      Array.filter (\v -> v /= "_" && isSimpleIdent v)
        (map String.trim (String.split (Pattern ",") (CU.take idx hdr)))

  collectMember3Sites :: GoExpr -> Array Member3Site
  collectMember3Sites = go []
    where
    go acc = case _ of
      GoIfElse (GoRaw { text }) y n ->
        let acc1 = case parseMember3KeyRaw text of
              Just site -> Array.snoc acc site
              Nothing -> acc
        in foldl go (foldl go acc1 y) n
      GoBlock ss -> foldl go acc ss
      GoFor _ ss -> foldl go acc ss
      GoForRange _ ss -> foldl go acc ss
      GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
      GoFuncBlock _ ss _ -> foldl go acc ss
      GoFuncLit _ ss e _ -> go (foldl go acc ss) e
      GoCall f as -> foldl go (go acc f) as
      GoAssign _ e -> go acc e
      GoMutate _ e -> go acc e
      GoReturn e -> go acc e
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> go a e) acc ps
      GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> go a e) (go acc o) ps
      GoStructValue _ _ as -> foldl go acc as
      GoConstructor _ _ _ as -> foldl go acc as
      GoIIFE _ e b -> go (go acc e) b
      _ -> acc

  collectDenseIntLookupSites :: GoExpr -> Array DenseIntLookupSite
  collectDenseIntLookupSites = go []
    where
    go acc expr = case matchIntLookupIIFE expr of
      Just site -> go (Array.snoc acc { mapVar: site.mapVar, valTy: site.valTy }) site.keyExpr
      Nothing -> case expr of
        GoBlock ss -> foldl go acc ss
        GoFor _ ss -> foldl go acc ss
        GoForRange _ ss -> foldl go acc ss
        GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
        GoFuncBlock _ ss _ -> foldl go acc ss
        GoFuncLit _ ss e _ -> go (foldl go acc ss) e
        GoCall f as -> foldl go (go acc f) as
        GoAssign _ e -> go acc e
        GoMutate _ e -> go acc e
        GoReturn e -> go acc e
        GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> go a e) acc ps
        GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> go a e) (go acc o) ps
        GoStructValue _ _ as -> foldl go acc as
        GoConstructor _ _ _ as -> foldl go acc as
        GoIIFE _ e b -> go (go acc e) b
        _ -> acc

  isReadOnlyDictInLoop :: Set String -> GoExpr -> Boolean
  isReadOnlyDictInLoop group = check
    where
    readOnlyRt =
      [ "OrdMapMemberStr", "OrdMapMemberStr2Key", "OrdMapMemberStr3Key"
      , "OrdMapLookupStr", "OrdMapLookupStrTyped", "OrdMapSize", "OrdMapIsEmpty"
      , "OrdMapBorrowStrShort", "OrdMapToArray", "OrdMapKeys"
      , "OrdMapLookupInt", "OrdMapLookupIntTyped", "OrdMapMemberInt", "OrdMapBorrowIntDense"
      ]
    mentionsGroup e = exprMentionsAny group e
    check expr = case matchIntLookupIIFE expr of
      Just site | Set.member site.mapVar group ->
        not (mentionsGroup site.keyExpr) && check site.keyExpr && not (mentionsGroup site.unboxFn)
      _ -> case expr of
        GoAssign v (GoVar b) | Set.member b group -> Set.member v group
        GoAssign v e | matchIntLookupIIFE e /= Nothing -> not (Set.member v group) && check e
        GoAssign v e@(GoCall (GoFuncBlock [] _ _) []) -> not (Set.member v group) && check e
        GoAssign v e@(GoCall (GoFuncLit [] _ _ _) []) -> not (Set.member v group) && check e
        GoAssign v e -> not (Set.member v group) && not (mentionsGroup e) && check e
        GoMutate "_" (GoVar b) | Set.member b group -> true
        GoMutate lhs rhs | matchIntLookupIIFE rhs /= Nothing ->
          not (Array.any (\v -> containsIdent v lhs) (Array.fromFoldable group)) && check rhs
        GoMutate lhs rhs@(GoCall (GoFuncBlock [] _ _) []) ->
          not (Array.any (\v -> containsIdent v lhs) (Array.fromFoldable group)) && check rhs
        GoMutate lhs rhs@(GoCall (GoFuncLit [] _ _ _) []) ->
          not (Array.any (\v -> containsIdent v lhs) (Array.fromFoldable group)) && check rhs
        GoMutate lhs rhs ->
          not (Array.any (\v -> containsIdent v lhs) (Array.fromFoldable group))
            && not (mentionsGroup rhs) && check rhs
        GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
          if Array.elem fn readOnlyRt then Array.all check args
          else not (Array.any mentionsGroup args) && Array.all check args
        GoCall (GoFuncBlock ps ss ty) args ->
          not (Array.any mentionsGroup args) && Array.all check args && check (GoFuncBlock ps ss ty)
        GoCall (GoFuncLit ps ss e ty) args ->
          not (Array.any mentionsGroup args) && Array.all check args && check (GoFuncLit ps ss e ty)
        GoCall fn args ->
          not (mentionsGroup fn) && not (Array.any mentionsGroup args) && check fn && Array.all check args
        GoForRange hdr ss ->
          not (Array.any (\v -> Set.member v group) (extractRangeBinders hdr))
            && not (Array.any (\v -> containsIdent v hdr) (Array.fromFoldable group))
            && Array.all check ss
        GoFuncBlock ps ss _ ->
          not (Array.any (\(Tuple p _) -> Set.member p group) ps) && Array.all check ss
        GoFuncLit ps ss e _ ->
          not (Array.any (\(Tuple p _) -> Set.member p group) ps) && Array.all check ss && check e
        GoIIFE v e b -> not (Set.member v group) && check e && check b
        GoLetRec bs b ->
          not (Array.any (\(Tuple v _) -> Set.member v group) bs)
            && Array.all (check <<< snd) bs && check b
        GoRaw { text } ->
          if Array.any (\v -> containsIdent v text) (Array.fromFoldable group) then
            case parseMember3KeyRaw text of
              Just _ -> true
              Nothing -> Array.any (\v -> String.trim text == ("_ = " <> v)) (Array.fromFoldable group)
          else true
        GoBlock ss -> Array.all check ss
        GoFor _ ss -> Array.all check ss
        GoIfElse c y n -> check c && Array.all check y && Array.all check n
        GoReturn e -> not (mentionsGroup e) && check e
        GoRecordDict _ ps -> Array.all (\p -> not (mentionsGroup (snd p)) && check (snd p)) ps
        GoRecordUpdateNative _ o ps -> not (mentionsGroup o) && check o && Array.all (\p -> not (mentionsGroup (snd p)) && check (snd p)) ps
        GoStructValue _ _ as -> not (Array.any mentionsGroup as) && Array.all check as
        GoConstructor _ _ _ as -> not (Array.any mentionsGroup as) && Array.all check as
        GoBinOp _ l r -> check l && check r
        GoPrefixOp _ e -> check e
        _ -> true

  varWrittenInExpr :: String -> GoExpr -> Boolean
  varWrittenInExpr v = check
    where
    check = case _ of
      GoAssign lhs e -> lhs == v || check e
      GoMutate lhs rhs -> lhs == v || extractDeclVar lhs == Just v || check rhs
      GoForRange hdr ss -> Array.elem v (extractRangeBinders hdr) || Array.any check ss
      GoFuncBlock ps ss _ -> Array.any (\(Tuple p _) -> p == v) ps || Array.any check ss
      GoFuncLit ps ss e _ -> Array.any (\(Tuple p _) -> p == v) ps || Array.any check ss || check e
      GoIIFE k e b -> k == v || check e || check b
      GoLetRec bs b -> Array.any (\(Tuple k _) -> k == v) bs || Array.any (check <<< snd) bs || check b
      GoRaw { text } ->
        containsIdent v text &&
          (String.contains (Pattern (v <> " =")) text
            || String.contains (Pattern (v <> " :=")) text
            || String.contains (Pattern ("var " <> v <> " ")) text)
      GoBlock ss -> Array.any check ss
      GoFor _ ss -> Array.any check ss
      GoIfElse c y n -> check c || Array.any check y || Array.any check n
      GoCall f as -> check f || Array.any check as
      GoReturn e -> check e
      GoRecordDict _ ps -> Array.any (check <<< snd) ps
      GoRecordUpdateNative _ o ps -> check o || Array.any (check <<< snd) ps
      GoStructValue _ _ as -> Array.any check as
      GoConstructor _ _ _ as -> Array.any check as
      GoBinOp _ l r -> check l || check r
      GoPrefixOp _ e -> check e
      _ -> false

  sliceElemMutatedInExpr :: String -> GoExpr -> Boolean
  sliceElemMutatedInExpr v = check
    where
    check = case _ of
      GoMutate lhs rhs -> String.indexOf (Pattern (v <> "[")) (String.trim lhs) == Just 0 || check rhs
      GoCall (GoVar "copy") args | Array.index args 0 == Just (GoVar v) -> true
      GoRaw { text } -> containsIdent v text && String.contains (Pattern (v <> "[")) text && String.contains (Pattern "=") text
      GoBlock ss -> Array.any check ss
      GoFor _ ss -> Array.any check ss
      GoForRange _ ss -> Array.any check ss
      GoIfElse c y n -> check c || Array.any check y || Array.any check n
      GoFuncBlock _ ss _ -> Array.any check ss
      GoFuncLit _ ss e _ -> Array.any check ss || check e
      GoCall f as -> check f || Array.any check as
      GoAssign _ e -> check e
      GoReturn e -> check e
      GoIIFE _ e b -> check e || check b
      _ -> false

  parseSingleElemRangeHdr :: String -> Maybe { midVar :: String, srcVar :: String }
  parseSingleElemRangeHdr hdr = do
    rest <- String.stripPrefix (Pattern "_, ") (String.trim hdr)
    idx <- String.indexOf (Pattern " := range ") rest
    let
      midVar = String.trim (CU.take idx rest)
      srcVar = String.trim (CU.drop (idx + CU.length " := range ") rest)
    if isSimpleIdent midVar && isSimpleIdent srcVar then Just { midVar, srcVar }
    else Nothing

  matchSingleByteEq :: String -> GoExpr -> Maybe GoExpr
  matchSingleByteEq midVar = case _ of
    GoBinOp "&&" l r -> case matchLen1 l, matchIdx0Eq r of
      Just true, Just rhs -> Just rhs
      _, _ -> case matchLen1 r, matchIdx0Eq l of
        Just true, Just rhs -> Just rhs
        _, _ -> Nothing
    _ -> Nothing
    where
    matchLen1 = case _ of
      GoBinOp "==" (GoCall (GoVar "len") [ GoVar v ]) (GoInt 1) | v == midVar -> Just true
      GoBinOp "==" (GoInt 1) (GoCall (GoVar "len") [ GoVar v ]) | v == midVar -> Just true
      _ -> Nothing
    matchIdx0Eq = case _ of
      GoBinOp "==" (GoIndex (GoVar v) (GoInt 0)) rhs | v == midVar && not (exprMentionsAny (Set.singleton midVar) rhs) -> Just rhs
      GoBinOp "==" rhs (GoIndex (GoVar v) (GoInt 0)) | v == midVar && not (exprMentionsAny (Set.singleton midVar) rhs) -> Just rhs
      _ -> Nothing

  -- Check that `midVar` is used inside `stmts` ONLY as a 1-byte comparison or
  -- as the `mid` arg of a `Member3Site` (never escaping into `thenBody` or elsewhere).
  isSafeSingleByteMidBody :: String -> Array GoExpr -> Boolean
  isSafeSingleByteMidBody midVar stmts =
    let
      sites = collectMember3Sites (GoBlock stmts)
      midSet = Set.singleton midVar
      checkStmt s = case s of
        GoIfElse (GoRaw { text }) thenBody []
          | Just site <- parseMember3KeyRaw text ->
              site.mid == midVar && not (Array.any (exprMentionsAny midSet) thenBody)
        GoMutate "_" (GoVar v) | v == midVar -> true
        GoRaw { text } ->
          not (containsIdent midVar text) || String.trim text == ("_ = " <> midVar)
        GoBlock ss -> Array.all checkStmt ss
        GoIfElse c y n -> checkExpr c && Array.all checkStmt y && Array.all checkStmt n
        GoFor _ ss -> Array.all checkStmt ss
        GoForRange hdr ss ->
          not (containsIdent midVar hdr) && Array.all checkStmt ss
        other -> not (exprMentionsAny midSet other)
      checkExpr e = case matchSingleByteEq midVar e of
        Just _ -> true
        Nothing -> case e of
          GoBinOp _ l r -> checkExpr l && checkExpr r
          GoPrefixOp _ x -> checkExpr x
          other -> not (exprMentionsAny midSet other)
    in
      not (Array.null sites)
        && Array.all (\s -> s.mid == midVar) sites
        && Array.all checkStmt stmts

  collectSingleByteSliceSites :: GoExpr -> Array String
  collectSingleByteSliceSites = go []
    where
    go acc = case _ of
      GoForRange hdr ss ->
        let
          acc1 = case parseSingleElemRangeHdr hdr of
            Just { midVar, srcVar } | isSafeSingleByteMidBody midVar ss -> Array.snoc acc srcVar
            _ -> acc
        in foldl go acc1 ss
      GoBlock ss -> foldl go acc ss
      GoFor _ ss -> foldl go acc ss
      GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
      GoFuncBlock _ ss _ -> foldl go acc ss
      GoFuncLit _ ss e _ -> go (foldl go acc ss) e
      GoCall f as -> foldl go (go acc f) as
      GoAssign _ e -> go acc e
      GoMutate _ e -> go acc e
      GoReturn e -> go acc e
      GoRecordDict _ ps -> foldl (\a (Tuple _ e) -> go a e) acc ps
      GoRecordUpdateNative _ o ps -> foldl (\a (Tuple _ e) -> go a e) (go acc o) ps
      GoStructValue _ _ as -> foldl go acc as
      GoConstructor _ _ _ as -> foldl go acc as
      GoIIFE _ e b -> go (go acc e) b
      _ -> acc

  rwStmts
    :: Map String String
    -> { inScope :: Set String
       , borrowed :: Map String { viewVar :: String, okVar :: String }
       , prepped :: Map (Tuple String String) { pkVar :: String, shVar :: String, okVar :: String }
       , denseBorrowed :: Map String { viewVar :: String, valTy :: GoType }
       , singleBytes :: Map String { bytesVar :: String, okVar :: String }
       }
    -> Int
    -> Array GoExpr
    -> { stmts :: Array GoExpr, nextId :: Int }
  rwStmts aliases ctx0 id0 rawStmts =
    let r = foldl step { ctx: ctx0, nextId: id0, out: [] } (flattenBlocks rawStmts)
    in { stmts: r.out, nextId: r.nextId }
    where
    step acc stmt = case stmt of
      GoFor _ _ -> handleLoop acc stmt
      GoForRange _ _ -> handleLoop acc stmt
      GoIfElse (GoRaw { text }) thenBody []
        | Just site <- parseMember3KeyRaw text ->
            let
              canon = resolveAlias aliases site.dict
            in case Map.lookup canon acc.ctx.borrowed, Map.lookup (Tuple site.pre site.suf) acc.ctx.prepped of
              Just b, Just p ->
                let
                  okLocal = "__omk_ok_" <> show acc.nextId
                  pkLocal = "__omk_pk_" <> show acc.nextId
                  rThen = rwStmts aliases acc.ctx (acc.nextId + 1) thenBody
                  rwPack = rewritePackedInsertIfAbsent (Set.singleton site.cand) pkLocal rThen.stmts
                  fastBlock =
                    if rwPack.used then
                      [ rawGo "{"
                      , rawGo ("var " <> site.cand <> " string")
                      , rawGo ("var " <> okLocal <> " bool")
                      , rawGo ("var " <> pkLocal <> " uint64")
                      , GoIfElse
                          (rawGo (b.okVar <> " && " <> p.okVar <> " && len(" <> site.mid <> ") == 1"))
                          [ rawGo (pkLocal <> " = " <> p.pkVar <> " | (uint64(" <> site.mid <> "[0]) << " <> p.shVar <> ")")
                          , rawGo (site.cand <> ", " <> okLocal <> " = " <> b.viewVar <> ".LookupPacked(" <> pkLocal <> ")")
                          ]
                          [ rawGo (site.cand <> ", " <> okLocal <> " = gopurs_runtime.OrdMapMemberStr3Key(" <> site.pre <> ", " <> site.mid <> ", " <> site.suf <> ", " <> site.dict <> ")") ]
                      , GoIfElse (GoVar okLocal) rwPack.stmts []
                      , rawGo "}"
                      ]
                    else
                      [ rawGo "{"
                      , rawGo ("var " <> site.cand <> " string")
                      , rawGo ("var " <> okLocal <> " bool")
                      , GoIfElse
                          (rawGo (b.okVar <> " && " <> p.okVar <> " && len(" <> site.mid <> ") == 1"))
                          [ rawGo (site.cand <> ", " <> okLocal <> " = " <> b.viewVar <> ".LookupPacked(" <> p.pkVar <> " | (uint64(" <> site.mid <> "[0]) << " <> p.shVar <> "))") ]
                          [ rawGo (site.cand <> ", " <> okLocal <> " = gopurs_runtime.OrdMapMemberStr3Key(" <> site.pre <> ", " <> site.mid <> ", " <> site.suf <> ", " <> site.dict <> ")") ]
                      , GoIfElse (GoVar okLocal) rThen.stmts []
                      , rawGo "}"
                      ]
                in { ctx: acc.ctx, nextId: rThen.nextId, out: acc.out <> fastBlock }
              _, _ ->
                let r = rwExpr aliases acc.ctx acc.nextId stmt
                in { ctx: acc.ctx, nextId: r.nextId, out: Array.snoc acc.out r.expr }
      _ ->
        let
          r = rwExpr aliases acc.ctx acc.nextId stmt
          ctx' = updateScope acc.ctx stmt
        in { ctx: ctx', nextId: r.nextId, out: Array.snoc acc.out r.expr }

    updateScope ctx = case _ of
      GoAssign v _ ->
        ctx
          { inScope = Set.insert v ctx.inScope
          , borrowed = Map.delete v ctx.borrowed
          , denseBorrowed = Map.delete v ctx.denseBorrowed
          , singleBytes = Map.delete v ctx.singleBytes
          , prepped = Map.filterKeys (\(Tuple a b) -> a /= v && b /= v) ctx.prepped
          }
      GoMutate lhs _ -> case extractDeclVar lhs of
        Just v ->
          ctx
            { inScope = Set.insert v ctx.inScope
            , borrowed = Map.delete v ctx.borrowed
            , denseBorrowed = Map.delete v ctx.denseBorrowed
            , singleBytes = Map.delete v ctx.singleBytes
            , prepped = Map.filterKeys (\(Tuple a b) -> a /= v && b /= v) ctx.prepped
            }
        Nothing ->
          if lhs == "_" then ctx
          else ctx
            { borrowed = Map.delete lhs ctx.borrowed
            , denseBorrowed = Map.delete lhs ctx.denseBorrowed
            , singleBytes = Map.delete lhs ctx.singleBytes
            , prepped = Map.filterKeys (\(Tuple a b) -> a /= lhs && b /= lhs) ctx.prepped
            }
      GoRaw { text } -> case extractDeclVar text of
        Just v -> ctx { inScope = Set.insert v ctx.inScope }
        Nothing -> ctx
      _ -> ctx

    handleLoop acc loopExpr =
      let
        sites = collectMember3Sites loopExpr
        bRes = foldl
          (\st site ->
            let canon = resolveAlias aliases site.dict
            in if Set.member canon acc.ctx.inScope
              && not (Map.member canon st.borrowed)
              && isSimpleIdent canon
              && isReadOnlyDictInLoop (aliasGroup aliases canon) loopExpr
            then
              let
                vVar = "__om_ss_" <> show st.nextId
                okVar = "__om_ss_ok_" <> show st.nextId
                decls =
                  [ rawGo (vVar <> ", " <> okVar <> " := gopurs_runtime.OrdMapBorrowStrShort(" <> canon <> ")")
                  , GoMutate "_" (GoVar vVar)
                  , GoMutate "_" (GoVar okVar)
                  ]
              in { borrowed: Map.insert canon { viewVar: vVar, okVar } st.borrowed
                 , nextId: st.nextId + 1
                 , decls: st.decls <> decls
                 }
            else st)
          { borrowed: acc.ctx.borrowed, nextId: acc.nextId, decls: [] }
          sites
        pRes = foldl
          (\st site ->
            let
              canon = resolveAlias aliases site.dict
              key = Tuple site.pre site.suf
            in if Map.member canon bRes.borrowed
              && Set.member site.pre acc.ctx.inScope
              && Set.member site.suf acc.ctx.inScope
              && not (Map.member key st.prepped)
              && not (varWrittenInExpr site.pre loopExpr)
              && not (varWrittenInExpr site.suf loopExpr)
            then
              let
                pkVar = "__om_pk_" <> show st.nextId
                shVar = "__om_sh_" <> show st.nextId
                okVar = "__om_pk_ok_" <> show st.nextId
                decls =
                  [ rawGo (pkVar <> ", " <> shVar <> ", " <> okVar <> " := gopurs_runtime.OrdStrShortPrep3(" <> site.pre <> ", " <> site.suf <> ")")
                  , GoMutate "_" (GoVar pkVar)
                  , GoMutate "_" (GoVar shVar)
                  , GoMutate "_" (GoVar okVar)
                  ]
              in { prepped: Map.insert key { pkVar, shVar, okVar } st.prepped
                 , nextId: st.nextId + 1
                 , decls: st.decls <> decls
                 }
            else st)
          { prepped: acc.ctx.prepped, nextId: bRes.nextId, decls: [] }
          sites
        denseSites = collectDenseIntLookupSites loopExpr
        dRes = foldl
          (\st site ->
            let canon = resolveAlias aliases site.mapVar
            in if Set.member canon acc.ctx.inScope
              && not (Map.member canon st.denseBorrowed)
              && isSimpleIdent canon
              && isReadOnlyDictInLoop (aliasGroup aliases canon) loopExpr
            then
              let
                vVar = "__om_dense_" <> show st.nextId
                decls =
                  [ GoAssign vVar
                      (GoCall
                        (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "OrdMapBorrowIntDense") [ site.valTy ])
                        [ GoVar canon ])
                  , GoMutate "_" (GoVar vVar)
                  ]
              in { denseBorrowed: Map.insert canon { viewVar: vVar, valTy: site.valTy } st.denseBorrowed
                 , nextId: st.nextId + 1
                 , decls: st.decls <> decls
                 }
            else st)
          { denseBorrowed: acc.ctx.denseBorrowed, nextId: pRes.nextId, decls: [] }
          denseSites
        sbSites = collectSingleByteSliceSites loopExpr
        sbRes = foldl
          (\st srcVar ->
            let
              canon = resolveAlias aliases srcVar
              grp = aliasGroup aliases canon
              sliceMutated = Array.any (\v -> sliceElemMutatedInExpr v loopExpr) (Array.fromFoldable grp)
            in if Set.member canon acc.ctx.inScope
              && not (Map.member canon st.singleBytes)
              && isSimpleIdent canon
              && not (varWrittenInExpr canon loopExpr)
              && not sliceMutated
            then
              let
                bufVar = "__sb_buf_" <> show st.nextId
                bytesVar = "__sb_bytes_" <> show st.nextId
                okVar = "__sb_ok_" <> show st.nextId
                decls =
                  [ rawGo ("var " <> bufVar <> " [32]byte")
                  , rawGo (bytesVar <> ", " <> okVar <> " := gopurs_runtime.BorrowSingleBytes(" <> canon <> ", " <> bufVar <> "[:0])")
                  , GoMutate "_" (GoVar bytesVar)
                  , GoMutate "_" (GoVar okVar)
                  ]
              in { singleBytes: Map.insert canon { bytesVar, okVar } st.singleBytes
                 , nextId: st.nextId + 1
                 , decls: st.decls <> decls
                 }
            else st)
          { singleBytes: acc.ctx.singleBytes, nextId: dRes.nextId, decls: [] }
          sbSites
        innerCtx = acc.ctx { borrowed = bRes.borrowed, prepped = pRes.prepped, denseBorrowed = dRes.denseBorrowed, singleBytes = sbRes.singleBytes }
        rLoop = rwExpr aliases innerCtx sbRes.nextId loopExpr
      in { ctx: acc.ctx, nextId: rLoop.nextId, out: acc.out <> bRes.decls <> pRes.decls <> dRes.decls <> sbRes.decls <> [ rLoop.expr ] }

  rwExpr aliases ctx id0 expr = case matchIntLookupIIFE expr of
    Just site
      | Just db <- Map.lookup (resolveAlias aliases site.mapVar) ctx.denseBorrowed
      , db.valTy == site.valTy ->
          let
            rk = rwExpr aliases ctx id0 site.keyExpr
            idxVar = "__omd_i_" <> show rk.nextId
            fastBody =
              [ GoIfElse
                  (GoSelector (GoVar db.viewVar) "Ok")
                  [ GoAssign idxVar
                      (GoCall (GoVar "uint64") [ GoBinOp "-" (GoVar "_k") (GoSelector (GoVar db.viewVar) "Base") ])
                  , GoIfElse
                      (GoBinOp "<" (GoVar idxVar) (GoCall (GoVar "uint64") [ GoCall (GoVar "len") [ GoSelector (GoVar db.viewVar) "Vals" ] ]))
                      [ GoReturn (GoStructValue site.adtName [ site.valTy, TypeBool ] [ GoIndex (GoSelector (GoVar db.viewVar) "Vals") (GoVar idxVar), rawGo "true" ]) ]
                      []
                  , GoReturn (GoStructValue site.adtName [ site.valTy, TypeBool ] [])
                  ]
                  []
              , GoAssign "_unbox" site.unboxFn
              , site.rawCall
              , GoReturn (GoStructValue site.adtName [ site.valTy, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
              ]
          in
            { expr: GoCall
                (GoFuncBlock [ Tuple "_k" site.keyTy, Tuple "_m" TypeValue ] fastBody (TypeStructValue site.adtName [ site.valTy, TypeBool ]))
                [ rk.expr, GoVar site.mapVar ]
            , nextId: rk.nextId + 1
            }
    _ -> case expr of
      GoBlock ss ->
        let r = rwStmts aliases ctx id0 ss
        in { expr: GoBlock r.stmts, nextId: r.nextId }
      GoFor lbl ss ->
        let r = rwStmts aliases ctx id0 ss
        in { expr: GoFor lbl r.stmts, nextId: r.nextId }
      GoForRange hdr ss ->
        let
          binders = extractRangeBinders hdr
          ctx' = foldl (\c v -> c
            { inScope = Set.insert v c.inScope
            , borrowed = Map.delete v c.borrowed
            , denseBorrowed = Map.delete v c.denseBorrowed
            , singleBytes = Map.delete v c.singleBytes
            , prepped = Map.filterKeys (\(Tuple a b) -> a /= v && b /= v) c.prepped
            }) ctx binders
        in case tryVersionSingleByteRange aliases ctx ctx' id0 hdr ss of
          Just res -> res
          Nothing ->
            let r = rwStmts aliases ctx' id0 ss
            in { expr: GoForRange hdr r.stmts, nextId: r.nextId }
      GoIfElse c y n ->
        let
          rc = rwExpr aliases ctx id0 c
          ry = rwStmts aliases ctx rc.nextId y
          rn = rwStmts aliases ctx ry.nextId n
        in { expr: GoIfElse rc.expr ry.stmts rn.stmts, nextId: rn.nextId }
      GoFuncBlock ps ss ty ->
        let
          pSet = Set.fromFoldable (map fst ps)
          ctx' =
            { inScope: Set.union ctx.inScope pSet
            , borrowed: Map.filterKeys (\k -> not (Set.member k pSet)) ctx.borrowed
            , prepped: Map.filterKeys (\(Tuple a b) -> not (Set.member a pSet) && not (Set.member b pSet)) ctx.prepped
            , denseBorrowed: Map.filterKeys (\k -> not (Set.member k pSet)) ctx.denseBorrowed
            , singleBytes: Map.filterKeys (\k -> not (Set.member k pSet)) ctx.singleBytes
            }
          r = rwStmts aliases ctx' id0 ss
        in { expr: GoFuncBlock ps r.stmts ty, nextId: r.nextId }
      GoFuncLit ps ss e ty ->
        let
          pSet = Set.fromFoldable (map fst ps)
          ctx' =
            { inScope: Set.union ctx.inScope pSet
            , borrowed: Map.filterKeys (\k -> not (Set.member k pSet)) ctx.borrowed
            , prepped: Map.filterKeys (\(Tuple a b) -> not (Set.member a pSet) && not (Set.member b pSet)) ctx.prepped
            , denseBorrowed: Map.filterKeys (\k -> not (Set.member k pSet)) ctx.denseBorrowed
            , singleBytes: Map.filterKeys (\k -> not (Set.member k pSet)) ctx.singleBytes
            }
          rs = rwStmts aliases ctx' id0 ss
          re = rwExpr aliases ctx' rs.nextId e
        in { expr: GoFuncLit ps rs.stmts re.expr ty, nextId: re.nextId }
      GoCall f as ->
        let
          rf = rwExpr aliases ctx id0 f
          ra = rwExprs aliases ctx rf.nextId as
        in { expr: GoCall rf.expr ra.exprs, nextId: ra.nextId }
      GoAssign v e ->
        let r = rwExpr aliases ctx id0 e
        in { expr: GoAssign v r.expr, nextId: r.nextId }
      GoMutate l e ->
        let r = rwExpr aliases ctx id0 e
        in { expr: GoMutate l r.expr, nextId: r.nextId }
      GoReturn e ->
        let r = rwExpr aliases ctx id0 e
        in { expr: GoReturn r.expr, nextId: r.nextId }
      GoRecordDict ty ps ->
        let rp = rwPairs aliases ctx id0 ps
        in { expr: GoRecordDict ty rp.pairs, nextId: rp.nextId }
      GoRecordUpdateNative ty o ps ->
        let
          ro = rwExpr aliases ctx id0 o
          rp = rwPairs aliases ctx ro.nextId ps
        in { expr: GoRecordUpdateNative ty ro.expr rp.pairs, nextId: rp.nextId }
      GoStructValue n tys as ->
        let ra = rwExprs aliases ctx id0 as
        in { expr: GoStructValue n tys ra.exprs, nextId: ra.nextId }
      GoConstructor n sym tys as ->
        let ra = rwExprs aliases ctx id0 as
        in { expr: GoConstructor n sym tys ra.exprs, nextId: ra.nextId }
      GoIIFE v e b ->
        let
          re = rwExpr aliases ctx id0 e
          ctx' = ctx
            { inScope = Set.insert v ctx.inScope
            , borrowed = Map.delete v ctx.borrowed
            , denseBorrowed = Map.delete v ctx.denseBorrowed
            , singleBytes = Map.delete v ctx.singleBytes
            , prepped = Map.filterKeys (\(Tuple x y) -> x /= v && y /= v) ctx.prepped
            }
          rb = rwExpr aliases ctx' re.nextId b
        in { expr: GoIIFE v re.expr rb.expr, nextId: rb.nextId }
      other -> { expr: other, nextId: id0 }

  rwExprs aliases ctx id0 xs =
    foldl (\acc e -> let r = rwExpr aliases ctx acc.nextId e in { exprs: Array.snoc acc.exprs r.expr, nextId: r.nextId })
      { exprs: [], nextId: id0 }
      xs

  rwPairs aliases ctx id0 ps =
    foldl (\acc (Tuple k e) -> let r = rwExpr aliases ctx acc.nextId e in { pairs: Array.snoc acc.pairs (Tuple k r.expr), nextId: r.nextId })
      { pairs: [], nextId: id0 }
      ps

  -- Version a single-element `for _, mid := range src` loop whose body only uses
  -- `mid` in 1-byte comparisons and hoisted `OrdStrShortPrep3` + `OrdMapBorrowStrShort`
  -- probes, lifting `sb.ok && b.ok && p.ok` out of the loop and iterating over `[]byte`.
  tryVersionSingleByteRange aliases ctx ctxSlow id0 hdr ss = do
    { midVar, srcVar } <- parseSingleElemRangeHdr hdr
    sb <- Map.lookup (resolveAlias aliases srcVar) ctx.singleBytes
    if not (isSafeSingleByteMidBody midVar ss) then Nothing else pure unit
    let sites = collectMember3Sites (GoBlock ss)
    resolvedSites <- Array.foldM
      (\acc site -> do
        b <- Map.lookup (resolveAlias aliases site.dict) ctx.borrowed
        p <- Map.lookup (Tuple site.pre site.suf) ctx.prepped
        pure (Array.snoc acc { site, b, p }))
      []
      sites
    let
      guards = Array.nub ([ sb.okVar ] <> Array.concatMap (\r -> [ r.b.okVar, r.p.okVar ]) resolvedSites)
      byteVar = "__sb_b_" <> show id0
      rFast = rwFastStmts aliases ctxSlow midVar byteVar (id0 + 1) ss
      rSlow = rwStmts aliases ctxSlow rFast.nextId ss
      fastLoop = GoForRange ("_, " <> byteVar <> " := range " <> sb.bytesVar) rFast.stmts
      slowLoop = GoForRange hdr rSlow.stmts
    Just
      { expr: GoIfElse (rawGo (String.joinWith " && " guards)) [ fastLoop ] [ slowLoop ]
      , nextId: rSlow.nextId
      }

  rwFastStmts aliases ctx midVar byteVar id0 ss =
    foldl
      (\acc stmt ->
        let r = rwFastStmt acc.nextId stmt
        in { stmts: acc.stmts <> r.stmts, nextId: r.nextId })
      { stmts: [], nextId: id0 }
      (flattenBlocks ss)
    where
    rwFastExpr e = case matchSingleByteEq midVar e of
      Just rhs -> GoBinOp "==" (GoVar byteVar) rhs
      Nothing -> case e of
        GoBinOp op l r -> GoBinOp op (rwFastExpr l) (rwFastExpr r)
        GoPrefixOp op x -> GoPrefixOp op (rwFastExpr x)
        other -> other

    rwFastStmt nid stmt = case stmt of
      GoIfElse (GoRaw { text }) thenBody []
        | Just site <- parseMember3KeyRaw text
        , site.mid == midVar
        , Just b <- Map.lookup (resolveAlias aliases site.dict) ctx.borrowed
        , Just p <- Map.lookup (Tuple site.pre site.suf) ctx.prepped ->
            let
              okLocal = "__omk_ok_" <> show nid
              pkLocal = "__omk_pk_" <> show nid
              rThen = rwStmts aliases ctx (nid + 1) thenBody
              rwPack = rewritePackedInsertIfAbsentDirect (Set.singleton site.cand) pkLocal rThen.stmts
              stmtsOut =
                if rwPack.used then
                  [ rawGo "{"
                  , rawGo (pkLocal <> " := " <> p.pkVar <> " | (uint64(" <> byteVar <> ") << " <> p.shVar <> ")")
                  , GoIfElse
                      (rawGo (site.cand <> ", " <> okLocal <> " := " <> b.viewVar <> ".LookupPacked(" <> pkLocal <> "); " <> okLocal))
                      (collapseIdentityInsertBranch rwPack.stmts)
                      []
                  , rawGo "}"
                  ]
                else
                  [ GoIfElse
                      (rawGo (site.cand <> ", " <> okLocal <> " := " <> b.viewVar <> ".LookupPacked(" <> p.pkVar <> " | (uint64(" <> byteVar <> ") << " <> p.shVar <> ")); " <> okLocal))
                      rThen.stmts
                      []
                  ]
            in { stmts: stmtsOut, nextId: rThen.nextId }
      GoBlock inner ->
        let r = rwFastStmts aliases ctx midVar byteVar nid inner
        in { stmts: [ GoBlock r.stmts ], nextId: r.nextId }
      GoIfElse c y n ->
        let
          ry = rwFastStmts aliases ctx midVar byteVar nid y
          rn = rwFastStmts aliases ctx midVar byteVar ry.nextId n
        in { stmts: [ GoIfElse (rwFastExpr c) ry.stmts rn.stmts ], nextId: rn.nextId }
      GoMutate "_" (GoVar v) | v == midVar -> { stmts: [], nextId: nid }
      GoRaw { text } | String.trim text == ("_ = " <> midVar) -> { stmts: [], nextId: nid }
      other -> { stmts: [ other ], nextId: nid }

  -- Direct rewrite when `pkLocal` is guaranteed non-zero (inside fast single-byte loop).
  rewritePackedInsertIfAbsentDirect
    :: Set String -> String -> Array GoExpr -> { stmts :: Array GoExpr, used :: Boolean }
  rewritePackedInsertIfAbsentDirect candAliases0 pkLocal stmts0 =
    let r = walk candAliases0 stmts0
    in { stmts: r.stmts, used: r.used }
    where
    walk aliases0 ss =
      foldl
        (\acc s ->
          let r = walkStmt acc.aliases s
          in { aliases: r.aliases, used: acc.used || r.used, stmts: acc.stmts <> r.stmts })
        { aliases: aliases0, used: false, stmts: [] }
        ss
    walkStmt aliases s = case s of
      GoAssign v (GoVar src) | Set.member src aliases ->
        { aliases: Set.insert v aliases, used: false, stmts: [ s ] }
      GoAssign v _ ->
        { aliases: Set.delete v aliases, used: false, stmts: [ s ] }
      GoRaw { text } -> case parseInsertStrIntIfAbsentRaw text of
        Just p | Set.member p.kVar aliases ->
          { aliases
          , used: true
          , stmts: [ rawGo (p.mOut <> ", " <> p.okOut <> " := gopurs_runtime.OrdMapInsertPackedStrIntIfAbsent(" <> pkLocal <> ", " <> p.restArgs <> ")") ]
          }
        _ -> { aliases, used: false, stmts: [ s ] }
      GoBlock inner ->
        let r = walk aliases inner
        in { aliases, used: r.used, stmts: [ GoBlock r.stmts ] }
      GoIfElse c y n ->
        let
          ry = walk aliases y
          rn = walk aliases n
        in { aliases, used: ry.used || rn.used, stmts: [ GoIfElse c ry.stmts rn.stmts ] }
      _ -> { aliases, used: false, stmts: [ s ] }

  -- Collapse identity-no-op foldl branch after `mOut, okOut := OrdMapInsertPackedStrIntIfAbsent(...)`:
  -- `acc := res; var tmp T; m, ok := Insert(... acc.F); if !ok { tmp = acc; goto L }; { tmp = newE }; L:; res = tmp`
  -- into `if m, ok := Insert(... res.F); ok { acc := res; res = newE }`, eliminating struct copies on misses.
  collapseIdentityInsertBranch :: Array GoExpr -> Array GoExpr
  collapseIdentityInsertBranch rawStmts =
    let flat = flattenBlocks rawStmts
    in fromMaybe rawStmts (tryCollapse flat)
    where
    tryCollapse ss = do
      -- Find `mOut, okOut := gopurs_runtime.OrdMapInsertPackedStrIntIfAbsent(...)`
      insIdx <- Array.findIndex isPackedInsertStmt ss
      insRaw <- case Array.index ss insIdx of
        Just (GoRaw { text }) -> Just text
        _ -> Nothing
      p <- parsePackedInsertRaw insRaw
      -- Preceding statements must include `accVar := resVar` and `var tmpVar ...`
      let pre = Array.take insIdx ss
      accIdx <- Array.findIndex (\s -> case s of
        GoAssign _ (GoVar _) -> true
        _ -> false) (Array.reverse pre)
      let realAccIdx = Array.length pre - 1 - accIdx
      Tuple accVar resVar <- case Array.index pre realAccIdx of
        Just (GoAssign a (GoVar r)) | isSimpleIdent a && isSimpleIdent r && a /= r -> Just (Tuple a r)
        _ -> Nothing
      -- Check `var tmpVar ...` appears after `accVar := resVar` and before `insIdx`
      tmpIdx <- Array.findIndex (\s -> case s of
        GoRaw { text } -> String.stripPrefix (Pattern "var __t") (String.trim text) /= Nothing
        _ -> false) (Array.slice (realAccIdx + 1) insIdx ss)
      let realTmpIdx = realAccIdx + 1 + tmpIdx
      tmpVar <- case Array.index ss realTmpIdx of
        Just (GoRaw { text }) -> extractDeclVar text
        _ -> Nothing
      -- Remaining statements after `insIdx`: skip optional `_ = mOut`, then expect
      -- `{ if !(okOut) { tmpVar = accVar; goto endLbl } } { tmpVar = newVal } endLbl: resVar = tmpVar`
      let post0 = Array.drop (insIdx + 1) ss
      let
        dropDiscard xs = case Array.index xs 0 of
          Just (GoMutate "_" (GoVar v)) | v == p.mOut -> Array.drop 1 xs
          Just (GoRaw { text }) | String.trim text == ("_ = " <> p.mOut) -> Array.drop 1 xs
          _ -> xs
        post = dropDiscard post0
      -- Parse `{ if !okOut { tmpVar = accVar; goto endLbl } }` `{ tmpVar = newVal }` `endLbl:` `resVar = tmpVar`
      case post of
        [ GoRaw o1, GoIfElse (GoPrefixOp "!" (GoVar okV)) [ GoMutate t1 (GoVar a1), GoRaw gt ] [], GoRaw c1
        , GoRaw o2, GoMutate t2 newValExpr, GoRaw c2
        , GoRaw lblRaw, GoMutate r1 (GoVar t3)
        ] | String.trim o1.text == "{" && String.trim c1.text == "}"
          , String.trim o2.text == "{" && String.trim c2.text == "}"
          , okV == p.okOut && t1 == tmpVar && a1 == accVar && t2 == tmpVar && t3 == tmpVar && r1 == resVar
          , Just endLbl <- String.stripPrefix (Pattern "goto ") (String.trim gt.text)
          , String.trim lblRaw.text == (String.trim endLbl <> ":")
          , not (exprMentionsAny (Set.singleton tmpVar) newValExpr) ->
            let
              -- Keep statements before `accVar := resVar`, skip `accVar := resVar` and `var tmpVar`
              beforeAcc = Array.take realAccIdx ss
              between = Array.filter
                (\s -> case s of
                  GoMutate "_" (GoVar v) -> v /= accVar
                  GoRaw { text } -> String.trim text /= ("_ = " <> accVar)
                  _ -> true)
                (Array.slice (realAccIdx + 1) realTmpIdx ss <> Array.slice (realTmpIdx + 1) insIdx ss)
              restArgs' = String.replaceAll (Pattern (accVar <> ".")) (Replacement (resVar <> ".")) p.restArgs
              condCall = p.mOut <> ", " <> p.okOut <> " := gopurs_runtime.OrdMapInsertPackedStrIntIfAbsent(" <> p.pkArg <> ", " <> restArgs' <> "); " <> p.okOut
            in
              Just
                (beforeAcc <> between <>
                  [ GoIfElse (rawGo condCall)
                      [ GoMutate "_" (GoVar p.mOut)
                      , GoAssign accVar (GoVar resVar)
                      , GoMutate "_" (GoVar accVar)
                      , GoMutate resVar newValExpr
                      ]
                      []
                  ])
        _ -> Nothing

    isPackedInsertStmt = case _ of
      GoRaw { text } -> String.contains (Pattern " := gopurs_runtime.OrdMapInsertPackedStrIntIfAbsent(") text
      _ -> false

    parsePackedInsertRaw text = do
      let t = String.trim text
      let marker = " := gopurs_runtime.OrdMapInsertPackedStrIntIfAbsent("
      idx <- String.indexOf (Pattern marker) t
      let lhs = String.trim (CU.take idx t)
      let rhs = CU.drop (idx + CU.length marker) t
      argsStr <- String.stripSuffix (Pattern ")") rhs
      lhsParts <- case map String.trim (String.split (Pattern ",") lhs) of
        [ a, b ] | isSimpleIdent a && isSimpleIdent b -> Just { mOut: a, okOut: b }
        _ -> Nothing
      commaIdx <- String.indexOf (Pattern ",") argsStr
      let pkArg = String.trim (CU.take commaIdx argsStr)
      let restArgs = String.trim (CU.drop (commaIdx + 1) argsStr)
      if pkArg /= "" && restArgs /= "" then
        Just { mOut: lhsParts.mOut, okOut: lhsParts.okOut, pkArg, restArgs }
      else Nothing

  -- Rewrite `resM, resOk := gopurs_runtime.OrdMapInsertStrIntIfAbsent(cand, v, m)`
  -- (where `cand` is an alias of a key just retrieved by `LookupPacked(pkLocal)`)
  -- to dispatch to `OrdMapInsertPackedStrIntIfAbsent(pkLocal, v, m)` when `pkLocal != 0`.
  rewritePackedInsertIfAbsent
    :: Set String -> String -> Array GoExpr -> { stmts :: Array GoExpr, used :: Boolean }
  rewritePackedInsertIfAbsent candAliases0 pkLocal stmts0 =
    let r = walk candAliases0 stmts0
    in { stmts: r.stmts, used: r.used }
    where
    walk aliases0 ss =
      foldl
        (\acc s ->
          let r = walkStmt acc.aliases s
          in { aliases: r.aliases, used: acc.used || r.used, stmts: acc.stmts <> r.stmts })
        { aliases: aliases0, used: false, stmts: [] }
        ss
    walkStmt aliases s = case s of
      GoAssign v (GoVar src) | Set.member src aliases ->
        { aliases: Set.insert v aliases, used: false, stmts: [ s ] }
      GoAssign v _ ->
        { aliases: Set.delete v aliases, used: false, stmts: [ s ] }
      GoRaw { text } -> case parseInsertStrIntIfAbsentRaw text of
        Just p | Set.member p.kVar aliases ->
          let
            rewritten =
              [ rawGo ("var " <> p.mOut <> " gopurs_runtime.Value")
              , rawGo ("var " <> p.okOut <> " bool")
              , GoIfElse
                  (rawGo (pkLocal <> " != 0"))
                  [ rawGo (p.mOut <> ", " <> p.okOut <> " = gopurs_runtime.OrdMapInsertPackedStrIntIfAbsent(" <> pkLocal <> ", " <> p.restArgs <> ")") ]
                  [ rawGo (p.mOut <> ", " <> p.okOut <> " = gopurs_runtime.OrdMapInsertStrIntIfAbsent(" <> p.kVar <> ", " <> p.restArgs <> ")") ]
              ]
          in { aliases, used: true, stmts: rewritten }
        _ -> { aliases, used: false, stmts: [ s ] }
      GoBlock inner ->
        let r = walk aliases inner
        in { aliases, used: r.used, stmts: [ GoBlock r.stmts ] }
      GoIfElse c y n ->
        let
          ry = walk aliases y
          rn = walk aliases n
        in { aliases, used: ry.used || rn.used, stmts: [ GoIfElse c ry.stmts rn.stmts ] }
      _ -> { aliases, used: false, stmts: [ s ] }

  parseInsertStrIntIfAbsentRaw :: String -> Maybe { mOut :: String, okOut :: String, kVar :: String, restArgs :: String }
  parseInsertStrIntIfAbsentRaw text = do
    let t = String.trim text
    let marker = " := gopurs_runtime.OrdMapInsertStrIntIfAbsent("
    idx <- String.indexOf (Pattern marker) t
    let lhs = String.trim (CU.take idx t)
    let rhs = CU.drop (idx + CU.length marker) t
    argsStr <- String.stripSuffix (Pattern ")") rhs
    lhsParts <- case map String.trim (String.split (Pattern ",") lhs) of
      [ a, b ] | isSimpleIdent a && isSimpleIdent b -> Just { mOut: a, okOut: b }
      _ -> Nothing
    commaIdx <- String.indexOf (Pattern ",") argsStr
    let kVar = String.trim (CU.take commaIdx argsStr)
    let restArgs = String.trim (CU.drop (commaIdx + 1) argsStr)
    if isSimpleIdent kVar && restArgs /= "" then
      Just { mOut: lhsParts.mOut, okOut: lhsParts.okOut, kVar, restArgs }
    else
      Nothing
