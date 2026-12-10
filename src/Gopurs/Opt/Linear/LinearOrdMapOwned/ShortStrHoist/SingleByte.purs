module Gopurs.Opt.Linear.LinearOrdMapOwned.ShortStrHoist.SingleByte
  ( DenseIntLookupSite
  , HoistCtx
  , Member3Site
  , RwStmtsFn
  , collapseIdentityInsertBranch
  , collectMember3Sites
  , collectSingleByteSliceSites
  , extractDeclVar
  , isSafeSingleByteMidBody
  , matchSingleByteEq
  , parseInsertStrIntIfAbsentRaw
  , parseMember3KeyRaw
  , parseSingleElemRangeHdr
  , resolveAlias
  , rewritePackedInsertIfAbsent
  , rewritePackedInsertIfAbsentDirect
  , tryVersionSingleByteRange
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
import Data.Tuple (Tuple(..))
import Gopurs.Ast.GoAst (GoExpr(..), GoType, rawGo)
import Gopurs.Ast.Walk (containsIdent, flattenBlocks, foldGoExprChildren, isSimpleIdent)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis (exprMentionsAny)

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

type HoistCtx =
  { inScope :: Set String
  , borrowed :: Map String { viewVar :: String, okVar :: String }
  , prepped :: Map (Tuple String String) { pkVar :: String, shVar :: String, okVar :: String }
  , denseBorrowed :: Map String { viewVar :: String, valTy :: GoType }
  , singleBytes :: Map String { bytesVar :: String, okVar :: String }
  }

type RwStmtsFn =
  Map String String
  -> HoistCtx
  -> Int
  -> Array GoExpr
  -> { stmts :: Array GoExpr, nextId :: Int }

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

extractDeclVar :: String -> Maybe String
extractDeclVar lhs = do
  rest <- String.stripPrefix (Pattern "var ") (String.trim lhs)
  v <- Array.head (String.split (Pattern " ") rest)
  if isSimpleIdent v then Just v else Nothing

resolveAlias :: Map String String -> String -> String
resolveAlias aliases = go 0
  where
  go d v
    | d >= 8 = v
    | otherwise = case Map.lookup v aliases of
        Just b -> go (d + 1) b
        Nothing -> v

collectMember3Sites :: GoExpr -> Array Member3Site
collectMember3Sites = go []
  where
  go acc = case _ of
    GoIfElse (GoRaw { text }) y n ->
      let
        acc1 = case parseMember3KeyRaw text of
          Just site -> Array.snoc acc site
          Nothing -> acc
      in foldl go (foldl go acc1 y) n
    other -> foldGoExprChildren go acc other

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
    other -> foldGoExprChildren go acc other

-- Version a single-element `for _, mid := range src` loop whose body only uses
-- `mid` in 1-byte comparisons and hoisted `OrdStrShortPrep3` + `OrdMapBorrowStrShort`
-- probes, lifting `sb.ok && b.ok && p.ok` out of the loop and iterating over `[]byte`.
tryVersionSingleByteRange
  :: RwStmtsFn
  -> Map String String
  -> HoistCtx
  -> HoistCtx
  -> Int
  -> String
  -> Array GoExpr
  -> Maybe { expr :: GoExpr, nextId :: Int }
tryVersionSingleByteRange rwStmts aliases ctx ctxSlow id0 hdr ss = do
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
    rFast = rwFastStmts rwStmts aliases ctxSlow midVar byteVar (id0 + 1) ss
    rSlow = rwStmts aliases ctxSlow rFast.nextId ss
    fastLoop = GoForRange ("_, " <> byteVar <> " := range " <> sb.bytesVar) rFast.stmts
    slowLoop = GoForRange hdr rSlow.stmts
  Just
    { expr: GoIfElse (rawGo (String.joinWith " && " guards)) [ fastLoop ] [ slowLoop ]
    , nextId: rSlow.nextId
    }

rwFastStmts
  :: RwStmtsFn
  -> Map String String
  -> HoistCtx
  -> String
  -> String
  -> Int
  -> Array GoExpr
  -> { stmts :: Array GoExpr, nextId :: Int }
rwFastStmts rwStmts aliases ctx midVar byteVar id0 ss =
  foldl
    (\acc stmt ->
      let res = rwFastStmt acc.nextId stmt
      in { stmts: acc.stmts <> res.stmts, nextId: res.nextId })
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
      let res = rwFastStmts rwStmts aliases ctx midVar byteVar nid inner
      in { stmts: [ GoBlock res.stmts ], nextId: res.nextId }
    GoIfElse c y n ->
      let
        ry = rwFastStmts rwStmts aliases ctx midVar byteVar nid y
        rn = rwFastStmts rwStmts aliases ctx midVar byteVar ry.nextId n
      in { stmts: [ GoIfElse (rwFastExpr c) ry.stmts rn.stmts ], nextId: rn.nextId }
    GoMutate "_" (GoVar v) | v == midVar -> { stmts: [], nextId: nid }
    GoRaw { text } | String.trim text == ("_ = " <> midVar) -> { stmts: [], nextId: nid }
    other -> { stmts: [ other ], nextId: nid }

-- Direct rewrite when `pkLocal` is guaranteed non-zero (inside fast single-byte loop).
rewritePackedInsertIfAbsentDirect
  :: Set String -> String -> Array GoExpr -> { stmts :: Array GoExpr, used :: Boolean }
rewritePackedInsertIfAbsentDirect candAliases0 pkLocal stmts0 =
  let res = walk candAliases0 stmts0
  in { stmts: res.stmts, used: res.used }
  where
  walk aliases0 ss =
    foldl
      (\acc s ->
        let stepRes = walkStmt acc.aliases s
        in { aliases: stepRes.aliases, used: acc.used || stepRes.used, stmts: acc.stmts <> stepRes.stmts })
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
      let innerRes = walk aliases inner
      in { aliases, used: innerRes.used, stmts: [ GoBlock innerRes.stmts ] }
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
  let res = walk candAliases0 stmts0
  in { stmts: res.stmts, used: res.used }
  where
  walk aliases0 ss =
    foldl
      (\acc s ->
        let stepRes = walkStmt acc.aliases s
        in { aliases: stepRes.aliases, used: acc.used || stepRes.used, stmts: acc.stmts <> stepRes.stmts })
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
      let innerRes = walk aliases inner
      in { aliases, used: innerRes.used, stmts: [ GoBlock innerRes.stmts ] }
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
