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
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Walk (anyGoExprChild, containsIdent, flattenBlocks, foldGoExprChildren, isSimpleIdent)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis (exprMentionsAny)
import Gopurs.Opt.Linear.LinearOrdMapOwned.ShortStrHoist.SingleByte
  ( DenseIntLookupSite
  , HoistCtx
  , Member3Site
  , collectMember3Sites
  , collectSingleByteSliceSites
  , extractDeclVar
  , parseMember3KeyRaw
  , resolveAlias
  , rewritePackedInsertIfAbsent
  , tryVersionSingleByteRange
  )

-- Loop-invariant short-string OrdMap borrow & 3-part key prep hoisting.
-- Hoists `OrdMapBorrowStrShort(dict)` outside read-only loops and
-- `OrdStrShortPrep3(pre, suf)` outside inner loops around fused
-- `OrdMapMemberStr3Key(pre, mid, suf, dict)` probes, dispatching 1-byte `mid`
-- probes to inlineable `OrdStrShortView.LookupPacked` with exact fallback.

type IntLookupIIFE =
  { keyTy :: GoType
  , keyExpr :: GoExpr
  , mapVar :: String
  , unboxFn :: GoExpr
  , adtName :: String
  , valTy :: GoType
  , rawCall :: GoExpr
  }

matchIntLookupIIFE :: GoExpr -> Maybe IntLookupIIFE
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

hoistShortStrMemberDecls :: Array GoDecl -> Array GoDecl
hoistShortStrMemberDecls = map hoistDecl

hoistDecl :: GoDecl -> GoDecl
hoistDecl = case _ of
  GoFunctionDecl fn ->
    if not (hasHoistableSite fn.body) then GoFunctionDecl fn
    else
      let
        aliases = collectSingleCopyAliases fn.body
        initScope = Set.fromFoldable (map fst fn.params)
        initCtx =
          { inScope: initScope
          , borrowed: Map.empty
          , prepped: Map.empty
          , denseBorrowed: Map.empty
          , singleBytes: Map.empty
          }
        r = rwExpr aliases initCtx 0 fn.body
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
    other -> anyGoExprChild hasHoistableSite other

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
    GoForRange hdr ss ->
      let s1 = foldl (\acc v -> acc { counts = bump v acc.counts }) s (extractRangeBinders hdr)
      in foldl scan s1 ss
    GoFuncBlock ps ss _ ->
      let s1 = foldl (\acc (Tuple p _) -> acc { counts = bump p acc.counts }) s ps
      in foldl scan s1 ss
    GoFuncLit ps ss e _ ->
      let s1 = foldl (\acc (Tuple p _) -> acc { counts = bump p acc.counts }) s ps
      in scan (foldl scan s1 ss) e
    GoIIFE v e b -> scan (scan (s { counts = bump v s.counts }) e) b
    GoLetRec bs b ->
      let s1 = foldl (\acc (Tuple v _) -> acc { counts = bump v acc.counts }) s bs
      in scan (foldl (\acc (Tuple _ e) -> scan acc e) s1 bs) b
    other -> foldGoExprChildren scan s other

varWrittenInRaw :: String -> GoExpr -> Boolean
varWrittenInRaw v = check
  where
  check = case _ of
    GoRaw { text } ->
      containsIdent v text &&
        (String.contains (Pattern (v <> " =")) text
          || String.contains (Pattern (v <> " :=")) text
          || String.contains (Pattern ("var " <> v <> " ")) text)
    other -> anyGoExprChild check other

aliasGroup :: Map String String -> String -> Set String
aliasGroup aliases canon =
  foldl (\acc (Tuple a _) -> if resolveAlias aliases a == canon then Set.insert a acc else acc)
    (Set.singleton canon)
    (Map.toUnfoldable aliases :: Array (Tuple String String))

extractRangeBinders :: String -> Array String
extractRangeBinders hdr = case String.indexOf (Pattern ":=") hdr of
  Nothing -> []
  Just idx ->
    Array.filter (\v -> v /= "_" && isSimpleIdent v)
      (map String.trim (String.split (Pattern ",") (CU.take idx hdr)))

collectDenseIntLookupSites :: GoExpr -> Array DenseIntLookupSite
collectDenseIntLookupSites = go []
  where
  go acc expr = case matchIntLookupIIFE expr of
    Just site -> go (Array.snoc acc { mapVar: site.mapVar, valTy: site.valTy }) site.keyExpr
    Nothing -> foldGoExprChildren go acc expr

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
    other -> anyGoExprChild check other

sliceElemMutatedInExpr :: String -> GoExpr -> Boolean
sliceElemMutatedInExpr v = check
  where
  check = case _ of
    GoMutate lhs rhs -> String.indexOf (Pattern (v <> "[")) (String.trim lhs) == Just 0 || check rhs
    GoCall (GoVar "copy") args | Array.index args 0 == Just (GoVar v) -> true
    GoRaw { text } -> containsIdent v text && String.contains (Pattern (v <> "[")) text && String.contains (Pattern "=") text
    other -> anyGoExprChild check other

bindScopeVar :: String -> HoistCtx -> HoistCtx
bindScopeVar v ctx =
  ctx
    { inScope = Set.insert v ctx.inScope
    , borrowed = Map.delete v ctx.borrowed
    , denseBorrowed = Map.delete v ctx.denseBorrowed
    , singleBytes = Map.delete v ctx.singleBytes
    , prepped = Map.filterKeys (\(Tuple a b) -> a /= v && b /= v) ctx.prepped
    }

shadowParamsCtx :: Set String -> HoistCtx -> HoistCtx
shadowParamsCtx pSet ctx =
  { inScope: Set.union ctx.inScope pSet
  , borrowed: Map.filterKeys (\k -> not (Set.member k pSet)) ctx.borrowed
  , prepped: Map.filterKeys (\(Tuple a b) -> not (Set.member a pSet) && not (Set.member b pSet)) ctx.prepped
  , denseBorrowed: Map.filterKeys (\k -> not (Set.member k pSet)) ctx.denseBorrowed
  , singleBytes: Map.filterKeys (\k -> not (Set.member k pSet)) ctx.singleBytes
  }

updateScope :: HoistCtx -> GoExpr -> HoistCtx
updateScope ctx = case _ of
  GoAssign v _ -> bindScopeVar v ctx
  GoMutate lhs _ -> case extractDeclVar lhs of
    Just v -> bindScopeVar v ctx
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

rwStmts :: Map String String -> HoistCtx -> Int -> Array GoExpr -> { stmts :: Array GoExpr, nextId :: Int }
rwStmts aliases ctx0 id0 rawStmts =
  let res = foldl step { ctx: ctx0, nextId: id0, out: [] } (flattenBlocks rawStmts)
  in { stmts: res.out, nextId: res.nextId }
  where
  step acc stmt = case stmt of
    GoFor _ _ -> handleLoop aliases acc stmt
    GoForRange _ _ -> handleLoop aliases acc stmt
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

hoistStrShortBorrows
  :: Map String String
  -> HoistCtx
  -> GoExpr
  -> Int
  -> Array Member3Site
  -> { borrowed :: Map String { viewVar :: String, okVar :: String }, nextId :: Int, decls :: Array GoExpr }
hoistStrShortBorrows aliases ctx loopExpr id0 =
  foldl
    (\st site ->
      let canon = resolveAlias aliases site.dict
      in if Set.member canon ctx.inScope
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
    { borrowed: ctx.borrowed, nextId: id0, decls: [] }

hoistPrep3Keys
  :: Map String String
  -> HoistCtx
  -> Map String { viewVar :: String, okVar :: String }
  -> GoExpr
  -> Int
  -> Array Member3Site
  -> { prepped :: Map (Tuple String String) { pkVar :: String, shVar :: String, okVar :: String }, nextId :: Int, decls :: Array GoExpr }
hoistPrep3Keys aliases ctx borrowed loopExpr id0 =
  foldl
    (\st site ->
      let
        canon = resolveAlias aliases site.dict
        key = Tuple site.pre site.suf
      in if Map.member canon borrowed
        && Set.member site.pre ctx.inScope
        && Set.member site.suf ctx.inScope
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
    { prepped: ctx.prepped, nextId: id0, decls: [] }

hoistDenseIntBorrows
  :: Map String String
  -> HoistCtx
  -> GoExpr
  -> Int
  -> Array DenseIntLookupSite
  -> { denseBorrowed :: Map String { viewVar :: String, valTy :: GoType }, nextId :: Int, decls :: Array GoExpr }
hoistDenseIntBorrows aliases ctx loopExpr id0 =
  foldl
    (\st site ->
      let canon = resolveAlias aliases site.mapVar
      in if Set.member canon ctx.inScope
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
    { denseBorrowed: ctx.denseBorrowed, nextId: id0, decls: [] }

hoistSingleByteSlices
  :: Map String String
  -> HoistCtx
  -> GoExpr
  -> Int
  -> Array String
  -> { singleBytes :: Map String { bytesVar :: String, okVar :: String }, nextId :: Int, decls :: Array GoExpr }
hoistSingleByteSlices aliases ctx loopExpr id0 =
  foldl
    (\st srcVar ->
      let
        canon = resolveAlias aliases srcVar
        grp = aliasGroup aliases canon
        sliceMutated = Array.any (\v -> sliceElemMutatedInExpr v loopExpr) (Array.fromFoldable grp)
      in if Set.member canon ctx.inScope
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
    { singleBytes: ctx.singleBytes, nextId: id0, decls: [] }

handleLoop
  :: Map String String
  -> { ctx :: HoistCtx, nextId :: Int, out :: Array GoExpr }
  -> GoExpr
  -> { ctx :: HoistCtx, nextId :: Int, out :: Array GoExpr }
handleLoop aliases acc loopExpr =
  let
    sites = collectMember3Sites loopExpr
    bRes = hoistStrShortBorrows aliases acc.ctx loopExpr acc.nextId sites
    pRes = hoistPrep3Keys aliases acc.ctx bRes.borrowed loopExpr bRes.nextId sites
    denseSites = collectDenseIntLookupSites loopExpr
    dRes = hoistDenseIntBorrows aliases acc.ctx loopExpr pRes.nextId denseSites
    sbSites = collectSingleByteSliceSites loopExpr
    sbRes = hoistSingleByteSlices aliases acc.ctx loopExpr dRes.nextId sbSites
    innerCtx = acc.ctx
      { borrowed = bRes.borrowed
      , prepped = pRes.prepped
      , denseBorrowed = dRes.denseBorrowed
      , singleBytes = sbRes.singleBytes
      }
    rLoop = rwExpr aliases innerCtx sbRes.nextId loopExpr
  in { ctx: acc.ctx, nextId: rLoop.nextId, out: acc.out <> bRes.decls <> pRes.decls <> dRes.decls <> sbRes.decls <> [ rLoop.expr ] }

rwExpr :: Map String String -> HoistCtx -> Int -> GoExpr -> { expr :: GoExpr, nextId :: Int }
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
        ctx' = foldl (\c v -> bindScopeVar v c) ctx binders
      in case tryVersionSingleByteRange rwStmts aliases ctx ctx' id0 hdr ss of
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
        ctx' = shadowParamsCtx (Set.fromFoldable (map fst ps)) ctx
        r = rwStmts aliases ctx' id0 ss
      in { expr: GoFuncBlock ps r.stmts ty, nextId: r.nextId }
    GoFuncLit ps ss e ty ->
      let
        ctx' = shadowParamsCtx (Set.fromFoldable (map fst ps)) ctx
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
        ctx' = bindScopeVar v ctx
        rb = rwExpr aliases ctx' re.nextId b
      in { expr: GoIIFE v re.expr rb.expr, nextId: rb.nextId }
    other -> { expr: other, nextId: id0 }

rwExprs :: Map String String -> HoistCtx -> Int -> Array GoExpr -> { exprs :: Array GoExpr, nextId :: Int }
rwExprs aliases ctx id0 xs =
  foldl (\acc e -> let r = rwExpr aliases ctx acc.nextId e in { exprs: Array.snoc acc.exprs r.expr, nextId: r.nextId })
    { exprs: [], nextId: id0 }
    xs

rwPairs :: Map String String -> HoistCtx -> Int -> Array (Tuple String GoExpr) -> { pairs :: Array (Tuple String GoExpr), nextId :: Int }
rwPairs aliases ctx id0 ps =
  foldl (\acc (Tuple k e) -> let r = rwExpr aliases ctx acc.nextId e in { pairs: Array.snoc acc.pairs (Tuple k r.expr), nextId: r.nextId })
    { pairs: [], nextId: id0 }
    ps
