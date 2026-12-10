module Gopurs.Opt.Linear.LinearOrdMapOwned.Fuse
  ( allSliceOrdMapInsertsFresh
  , fuseConcatMemberExpr
  , fuseLookupInsertExpr
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Opt.Linear.LinearOrdMapOwned.Analysis (exprMentionsAny, extractBranchGroup)
import Gopurs.Opt.Linear.LinearOrdMapOwned.Types (FnInfo, Slot(..), containsIdent, derefBareResV0, noRawResV0Use, normField, refName, safeReadAfterWrite)

-- ---- Zero-allocation ConcatString{2,3} + OrdMapMemberStr fusion ----
-- Rewrites:
--   v := gopurs_runtime.ConcatString3(a, b, c)
--   if gopurs_runtime.OrdMapMemberStr(v, m) { <thenStmts> }
-- into:
--   if v, __omk_ok := gopurs_runtime.OrdMapMemberStr3Key(a, b, c, m); __omk_ok {
--       _ = v
--       <thenStmts>
--   }
-- when `v` is not referenced in `m` or any statement after the `if`.
-- Both hits and misses allocate 0 bytes on stack-sized strings (<= 64 bytes)
-- because `OrdMapMemberStr*Key` returns the already-interned key from `strOA`.
fuseConcatMemberExpr :: GoExpr -> GoExpr
fuseConcatMemberExpr = go
  where
  go = case _ of
    GoBlock ss -> GoBlock (fuseStmts ss)
    GoFor l ss -> GoFor l (fuseStmts ss)
    GoForRange h ss -> GoForRange h (fuseStmts ss)
    GoIfElse c y n -> GoIfElse (go c) (fuseStmts y) (fuseStmts n)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (fuseStmts ss) ty
    GoFuncLit ps ss e ty -> GoFuncLit ps (fuseStmts ss) (go e) ty
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector o f -> GoSelector (go o) f
    GoReturn e -> GoReturn (go e)
    GoAssign v e -> GoAssign v (go e)
    GoMutate l r -> GoMutate l (go r)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (map go) ps)
    GoRecordUpdateStatic o n us fb -> GoRecordUpdateStatic (go o) n (map (map go) us) (map (map go) fb)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
    GoIIFE v e b -> GoIIFE v (go e) (go b)
    GoLetRec bs b -> GoLetRec (map (map go) bs) (go b)
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o n i -> GoRecordAccessStatic (go o) n i
    GoConstructor n sym tys args -> GoConstructor n sym tys (map go args)
    GoConstructorDict n args -> GoConstructorDict n (map go args)
    GoConstructorAccess o sym tys i b -> GoConstructorAccess (go o) sym tys i b
    GoBranch arms def -> GoBranch (map (\(Tuple c t) -> Tuple (go c) (go t)) arms) (go def)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoBoxStructPointer s e -> GoBoxStructPointer s (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    other -> other

  fuseStmts :: Array GoExpr -> Array GoExpr
  fuseStmts stmts = step 0 []
    where
    n = Array.length stmts
    step i acc
      | i >= n = acc
      | otherwise = case tryFuse i of
          Just { fused, nextIdx } -> step nextIdx (Array.snoc acc fused)
          Nothing -> case Array.index stmts i of
            Just s -> step (i + 1) (Array.snoc acc (go s))
            Nothing -> acc
    tryFuse i = do
      s0 <- Array.index stmts i
      s1 <- Array.index stmts (i + 1)
      Tuple v (Tuple helper concatArgs) <- case s0 of
        GoAssign v (GoCall (GoSelector (GoVar "gopurs_runtime") "ConcatString") [ a, b ]) ->
          Just (Tuple v (Tuple "OrdMapMemberStr2Key" [ a, b ]))
        GoAssign v (GoCall (GoSelector (GoVar "gopurs_runtime") "ConcatString3") [ a, b, c ]) ->
          Just (Tuple v (Tuple "OrdMapMemberStr3Key" [ a, b, c ]))
        _ -> Nothing
      let
        vSet = Set.singleton v
        -- Also allow an intervening `_ = v` statement emitted by Go codegen
        Tuple ifIdx ifStmt = case s1 of
          GoMutate "_" (GoVar v') | v' == v ->
            case Array.index stmts (i + 2) of
              Just s2 -> Tuple (i + 2) s2
              Nothing -> Tuple (i + 1) s1
          GoRaw r | String.trim r.text == ("_ = " <> v) ->
            case Array.index stmts (i + 2) of
              Just s2 -> Tuple (i + 2) s2
              Nothing -> Tuple (i + 1) s1
          _ -> Tuple (i + 1) s1
      Tuple mExpr thenStmts <- case ifStmt of
        GoIfElse (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberStr") [ GoVar v', mExpr ]) thenStmts []
          | v' == v -> Just (Tuple mExpr thenStmts)
        _ -> Nothing
      let rest = Array.drop (ifIdx + 1) stmts
      if exprMentionsAny vSet mExpr || Array.any (exprMentionsAny vSet) rest then
        Nothing
      else
        let
          argStrs = map (printGoExpr <<< go) (Array.snoc concatArgs mExpr)
          condRaw = rawGo (v <> ", __omk_ok := gopurs_runtime." <> helper <> "(" <> String.joinWith ", " argStrs <> "); __omk_ok")
          thenBody = Array.cons (GoMutate "_" (GoVar v)) (fuseStmts thenStmts)
        in
          Just { fused: GoIfElse condRaw thenBody [], nextIdx: ifIdx + 1 }
-- ---- Single-probe owned OrdMapLookup{Int,Str,TupleIntInt}Typed + OrdMapInsert*Typed fusion ----
-- Rewrites:
--   res := func(_k K, _m gopurs_runtime.Value) struct{V0 V; V1 bool} {
--       _unbox := ...
--       _v, _ok := gopurs_runtime.OrdMapLookup{Int,Str}Typed(_k, _m, _unbox)
--       return struct{V0 V; V1 bool}{_v, _ok}
--   }(k, m)
--   if res.V1 { ... OrdMapInsert{Int,Str}Typed(k, newV, m, boxV) ... } else { ... }
-- into a single-probe lookup returning `struct{V0 V; V1 bool; V2 *V}` via
-- `OrdMapLookupSlot{Int,Str}Typed`, and updating `*res.V2 = newV` in place on hit
-- whenever `res.V2 != nil` (owned map), falling back verbatim to `OrdMapInsert*Typed`
-- when `res.V2 == nil` (sealed/persistent map).
-- Fail-closed module-level proof that every slice value inserted into a typed
-- OrdMap in this module is freshly allocated (never aliased across keys or
-- from a live subslice). When true AND `OrdMapIsFreshOwned(m)` holds at
-- runtime (owned map started from `empty`), `*slot = snoc(v, x)` inside the
-- hit branch can safely use `*slot = AppendGrow(v, x)` without copying.
allSliceOrdMapInsertsFresh :: Map String FnInfo -> Array GoDecl -> Boolean
allSliceOrdMapInsertsFresh fnMap decls =
  let
    freshSlots = computeFreshSliceReturnSlots fnMap
  in
    Array.all (declOk freshSlots) decls
  where
  isFreshSliceExpr :: Set (Tuple String Slot) -> Map String String -> GoExpr -> Boolean
  isFreshSliceExpr freshSlots callBinds = case _ of
    GoRaw r ->
      let t = String.trim r.text
      in String.indexOf (Pattern "[]") t == Just 0 && String.stripSuffix (Pattern "}") t /= Nothing
    GoCall (GoVar "make") [ GoRaw r, _ ] ->
      String.indexOf (Pattern "[]") (String.trim r.text) == Just 0
    GoCall (GoVar "make") [ GoRaw r, _, _ ] ->
      String.indexOf (Pattern "[]") (String.trim r.text) == Just 0
    GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ _, _ ] -> true
    GoCall (GoSelector (GoVar "gopurs_runtime") "PrependCopySlice") [ _, _ ] -> true
    GoCall (GoRef ref) [ _, _ ] ->
      let n = refName ref
      in n == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") n == Just 0
    GoCall (GoVar n) [ _, _ ] ->
      n == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") n == Just 0
    GoVar v -> case Map.lookup v callBinds of
      Just fnName -> Set.member (Tuple fnName BareSlot) freshSlots
      Nothing -> false
    GoRecordFieldAccess (GoVar v) f -> case Map.lookup v callBinds of
      Just fnName -> Set.member (Tuple fnName (FieldSlot (normField f))) freshSlots
      Nothing -> false
    GoRecordAccess (GoVar v) f -> case Map.lookup v callBinds of
      Just fnName -> Set.member (Tuple fnName (FieldSlot (normField f))) freshSlots
      Nothing -> false
    GoStructAccess (GoVar v) f -> case Map.lookup v callBinds of
      Just fnName -> Set.member (Tuple fnName (FieldSlot (normField f))) freshSlots
      Nothing -> false
    GoSelector (GoVar v) f -> case Map.lookup v callBinds of
      Just fnName -> Set.member (Tuple fnName (FieldSlot (normField f))) freshSlots
      Nothing -> false
    _ -> false

  isSliceBoxer :: GoExpr -> Boolean
  isSliceBoxer = case _ of
    GoFuncBlock _ [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") fn) _) ] _ ->
      fn == "BoxTypedSlice" || fn == "IntArray" || fn == "StringArray" || fn == "FloatArray"
    GoSelector (GoVar "gopurs_runtime") fn ->
      fn == "IntArray" || fn == "StringArray" || fn == "FloatArray"
    _ -> false

  declOk :: Set (Tuple String Slot) -> GoDecl -> Boolean
  declOk freshSlots = case _ of
    GoFunctionDecl fn -> checkExpr freshSlots Map.empty fn.body
    GoCachedValue b -> checkExpr freshSlots Map.empty b.expression
    GoInitDecl _ e -> checkExpr freshSlots Map.empty e
    _ -> true

  checkStmts :: Set (Tuple String Slot) -> Map String String -> Array GoExpr -> Boolean
  checkStmts freshSlots binds0 stmts =
    (foldl
      (\acc s ->
        if not acc.ok then acc
        else
          let
            ok' = checkExpr freshSlots acc.binds s
            binds' = case s of
              GoAssign v (GoCall (GoRef ref) _) -> Map.insert v (refName ref) acc.binds
              GoAssign v (GoCall (GoVar fn) _) -> Map.insert v fn acc.binds
              GoAssign v _ -> Map.delete v acc.binds
              _ -> acc.binds
          in { ok: ok', binds: binds' })
      { ok: true, binds: binds0 }
      stmts).ok

  checkExpr :: Set (Tuple String Slot) -> Map String String -> GoExpr -> Boolean
  checkExpr freshSlots binds = go
    where
    go = case _ of
      GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ kArg, valArg, mArg, boxFn ]
        | (fnName == "OrdMapInsertIntTyped" || fnName == "OrdMapInsertStrTyped")
        , isSliceBoxer boxFn ->
            isFreshSliceExpr freshSlots binds valArg && go kArg && go valArg && go mArg
      GoBlock ss -> checkStmts freshSlots binds ss
      GoFor _ ss -> checkStmts freshSlots binds ss
      GoForRange _ ss -> checkStmts freshSlots binds ss
      GoIfElse c y n -> go c && checkStmts freshSlots binds y && checkStmts freshSlots binds n
      GoFuncBlock _ ss _ -> checkStmts freshSlots binds ss
      GoFuncLit _ ss e _ -> checkStmts freshSlots binds ss && go e
      GoCall fn args -> go fn && Array.all go args
      GoReturn e -> go e
      GoAssign _ e -> go e
      GoMutate _ e -> go e
      GoRecordDict _ ps -> Array.all (go <<< snd) ps
      GoRecordUpdateNative _ o ps -> go o && Array.all (go <<< snd) ps
      GoRecordUpdateDict o ps -> go o && Array.all (go <<< snd) ps
      GoStructValue _ _ args -> Array.all go args
      GoConstructor _ _ _ args -> Array.all go args
      GoBoxStructPointer _ e -> go e
      GoBinOp _ l r -> go l && go r
      GoPrefixOp _ e -> go e
      GoIIFE _ e b -> go e && go b
      _ -> true

  -- Prove whether a same-module function returns a freshly allocated slice in `slot`
  -- (e.g. `matchLevel` returning `GRec{..., P_rest: kept_8}` where `kept_8` starts from `[]T{}`
  -- and is only ever mutated via `AppendGrow` or `append(kept_8, ...)`).
  computeFreshSliceReturnSlots :: Map String FnInfo -> Set (Tuple String Slot)
  computeFreshSliceReturnSlots fns =
    foldl
      (\acc (Tuple fnName fn) ->
        let
          slots = case fn.result of
            TypeNativeArray _ -> [ BareSlot ]
            TypeRecord fields -> Array.mapMaybe (\(Tuple k ty) -> case ty of
              TypeNativeArray _ -> Just (FieldSlot (normField k))
              _ -> Nothing) fields
            _ -> []
        in foldl (\s sl -> if fnReturnsFreshSlice sl fn then Set.insert (Tuple fnName sl) s else s) acc slots)
      Set.empty
      (Map.toUnfoldable fns :: Array (Tuple String FnInfo))

  fnReturnsFreshSlice :: Slot -> FnInfo -> Boolean
  fnReturnsFreshSlice slot fn =
    let
      normBody = TailReturnPass.optimizeWithParams (Set.fromFoldable (map fst fn.params)) fn.body
      -- Collect vars initialized from fresh empty/literal slice and only mutated via
      -- self-alias, `AppendGrow(v, _)`, or `append(v, _)`.
      freshVars0 = collectFreshSliceVars normBody
    in not (Set.isEmpty freshVars0) && allReturnsFresh freshVars0 normBody
    where
    isEmptyOrLitSlice = case _ of
      GoRaw r ->
        let t = String.trim r.text
        in String.indexOf (Pattern "[]") t == Just 0 && String.stripSuffix (Pattern "}") t /= Nothing
      GoCall (GoVar "make") [ GoRaw r, _ ] -> String.indexOf (Pattern "[]") (String.trim r.text) == Just 0
      GoCall (GoVar "make") [ GoRaw r, _, _ ] -> String.indexOf (Pattern "[]") (String.trim r.text) == Just 0
      _ -> false

    collectFreshSliceVars :: GoExpr -> Set String
    collectFreshSliceVars body =
      let
        seeds = collectSeeds Set.empty body
        withIter = expandIterAliases seeds body
      in Set.filter (\v -> onlyFreshMutations withIter v body) withIter

    collectSeeds acc = case _ of
      GoMutate lhs rhs | isEmptyOrLitSlice rhs ->
        case String.stripPrefix (Pattern "var ") (String.trim lhs) >>= (\r -> Array.head (String.split (Pattern " ") r)) of
          Just v -> Set.insert v acc
          Nothing -> acc
      GoAssign v rhs | isEmptyOrLitSlice rhs -> Set.insert v acc
      GoBlock ss -> foldl collectSeeds acc ss
      GoFor _ ss -> foldl collectSeeds acc ss
      GoForRange _ ss -> foldl collectSeeds acc ss
      GoIfElse _ y n -> foldl collectSeeds (foldl collectSeeds acc y) n
      _ -> acc

    expandIterAliases seeds = go seeds
      where
      go acc = case _ of
        GoMutate lhs (GoVar rhs) | Set.member rhs acc ->
          case String.stripPrefix (Pattern "var ") (String.trim lhs) >>= (\r -> Array.head (String.split (Pattern " ") r)) of
            Just v -> Set.insert v acc
            Nothing -> acc
        GoRaw { text } ->
          case String.stripPrefix (Pattern "var ") (String.trim text) of
            Just rest -> case Array.head (String.split (Pattern " ") rest) of
              Just v ->
                let lp = v <> "_loop"
                in if Set.member lp acc && String.stripSuffix (Pattern (" = " <> lp)) rest /= Nothing then
                     Set.insert v acc
                   else acc
              Nothing -> acc
            Nothing -> acc
        GoBlock ss -> foldl go acc ss
        GoFor _ ss -> foldl go acc ss
        GoForRange _ ss -> foldl go acc ss
        GoIfElse _ y n -> foldl go (foldl go acc y) n
        _ -> acc

    onlyFreshMutations :: Set String -> String -> GoExpr -> Boolean
    onlyFreshMutations freshSet v = check
      where
      check = case _ of
        GoMutate lhs rhs
          | lhs == v -> isFreshRhs rhs
          | Just declV <- String.stripPrefix (Pattern "var ") (String.trim lhs) >>= (\r -> Array.head (String.split (Pattern " ") r))
          , declV == v -> isFreshRhs rhs
        GoRaw { text }
          | containsIdent v text ->
              let t = String.trim text
              in t == ("_ = " <> v)
                || String.indexOf (Pattern ("var " <> v <> " ")) t == Just 0
                || String.contains (Pattern (v <> " = append(" <> v <> ", ")) t
                || (not (String.contains (Pattern (v <> " = ")) t) && not (String.contains (Pattern (v <> " :=")) t))
        GoBlock ss -> Array.all check ss
        GoFor _ ss -> Array.all check ss
        GoForRange _ ss -> Array.all check ss
        GoIfElse _ y n -> Array.all check y && Array.all check n
        _ -> true

      isFreshRhs = case _ of
        e | isEmptyOrLitSlice e -> true
        GoVar r -> Set.member r freshSet
        GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ GoVar r, _ ] -> Set.member r freshSet
        GoCall (GoSelector (GoVar "gopurs_runtime") "PrependCopySlice") [ _, _ ] -> true
        GoCall (GoVar "append") [ GoVar r, _ ] -> Set.member r freshSet
        GoRaw { text } -> isCappedThreeIndexSlice text
        _ -> false

    allReturnsFresh :: Set String -> GoExpr -> Boolean
    allReturnsFresh freshSet = check
      where
      check = case _ of
        GoReturn e -> returnExprMatches e
        GoBlock ss -> Array.all check ss
        GoFor _ ss -> Array.all check ss
        GoForRange _ ss -> Array.all check ss
        GoIfElse _ y n -> Array.all check y && Array.all check n
        -- Skip inner IIFEs (their returns are local to the IIFE)
        GoCall (GoFuncBlock _ _ _) _ -> true
        GoCall (GoFuncLit _ _ _ _) _ -> true
        _ -> true

      returnExprMatches = case slot of
        BareSlot -> case _ of
          GoVar v -> Set.member v freshSet
          e -> isEmptyOrLitSlice e
        FieldSlot f -> case _ of
          GoRecordDict _ props ->
            case Array.find (\(Tuple k _) -> normField k == f) props of
              Just (Tuple _ (GoVar v)) -> Set.member v freshSet
              Just (Tuple _ e) -> isEmptyOrLitSlice e
              Nothing -> false
          _ -> false
fuseLookupInsertExpr :: Boolean -> GoExpr -> GoExpr
fuseLookupInsertExpr uniqueSliceOrdMaps = go
  where
  go = case _ of
    GoBlock ss -> GoBlock (fuseStmts ss)
    GoFor l ss -> GoFor l (fuseStmts ss)
    GoForRange h ss -> GoForRange h (fuseStmts ss)
    GoIfElse c y n -> GoIfElse (go c) (fuseStmts y) (fuseStmts n)
    GoFuncBlock ps ss ty -> GoFuncBlock ps (fuseStmts ss) ty
    GoFuncLit ps ss e ty -> GoFuncLit ps (fuseStmts ss) (go e) ty
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector o f -> GoSelector (go o) f
    GoReturn e -> GoReturn (go e)
    GoAssign v e -> GoAssign v (go e)
    GoMutate l r -> GoMutate l (go r)
    GoRecordDict ty ps -> GoRecordDict ty (map (map go) ps)
    GoRecordUpdateDict o ps -> GoRecordUpdateDict (go o) (map (map go) ps)
    GoRecordUpdateStatic o n us fb -> GoRecordUpdateStatic (go o) n (map (map go) us) (map (map go) fb)
    GoRecordUpdateNative ty o ps -> GoRecordUpdateNative ty (go o) (map (map go) ps)
    GoIIFE v e b -> GoIIFE v (go e) (go b)
    GoLetRec bs b -> GoLetRec (map (map go) bs) (go b)
    GoRecordAccess o f -> GoRecordAccess (go o) f
    GoStructAccess o f -> GoStructAccess (go o) f
    GoRecordFieldAccess o f -> GoRecordFieldAccess (go o) f
    GoRecordAccessStatic o n i -> GoRecordAccessStatic (go o) n i
    GoConstructor n sym tys args -> GoConstructor n sym tys (map go args)
    GoConstructorDict n args -> GoConstructorDict n (map go args)
    GoConstructorAccess o sym tys i b -> GoConstructorAccess (go o) sym tys i b
    GoBranch arms def -> GoBranch (map (\(Tuple c t) -> Tuple (go c) (go t)) arms) (go def)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoBoxStructPointer s e -> GoBoxStructPointer s (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    other -> other

  fuseStmts :: Array GoExpr -> Array GoExpr
  fuseStmts stmts = step 0 []
    where
    n = Array.length stmts
    step i acc
      | i >= n = acc
      | otherwise = case tryFuseLookup i stmts of
          Just { emitted, nextIdx } -> step nextIdx (acc <> emitted)
          Nothing -> case tryFuseMemberInsertStr i stmts of
            Just { emitted, nextIdx } -> step nextIdx (acc <> emitted)
            Nothing -> case Array.index stmts i of
              Just s -> step (i + 1) (Array.snoc acc (go s))
              Nothing -> acc

  matchLookupTyped :: GoExpr -> Maybe
    { resVar :: String
    , valTy :: GoType
    , adtName :: String
    , insertHelper :: String
    , keyExpr :: GoExpr
    , mapExpr :: GoExpr
    , buildNewLookup :: GoType -> GoExpr
    , buildPtrLookup :: GoType -> GoExpr
    }
  matchLookupTyped = case _ of
    GoAssign resVar
      (GoCall
        (GoFuncBlock [ Tuple "_k" keyTy, Tuple "_m" TypeValue ]
          [ GoAssign "_unbox" unboxFn
          , GoRaw rawCall
          , GoReturn (GoStructValue adtName [ valTy, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
          ]
          (TypeStructValue _ [ _, TypeBool ]))
        [ keyExpr, mapExpr ])
      | isPureKeyOrMapExpr keyExpr && isPureKeyOrMapExpr mapExpr ->
          let
            mkPtrLookup ptrHelper fallbackHelper slotTy =
              let
                ptrCall = GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") ptrHelper) [ valTy ]) [ GoVar "_k", GoVar "_m" ]
                fbBody =
                  [ GoAssign "_unbox" (go unboxFn)
                  , rawGo "_fb := _unbox(_bv)"
                  , GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [ rawGo "&_fb", rawGo "true", rawGo "false" ])
                  ]
              in
                GoAssign resVar
                  (GoCall
                    (GoFuncBlock [ Tuple "_k" keyTy, Tuple "_m" TypeValue ]
                      [ rawGo ("_ptr, _mut, _st := " <> printGoExpr ptrCall)
                      , GoIfElse (rawGo "_st == 1")
                          [ GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [ GoVar "_ptr", rawGo "true", GoVar "_mut" ]) ]
                          []
                      , GoIfElse (rawGo "_st == 0")
                          [ GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] []) ]
                          []
                      , GoIfElse (rawGo ("_bv, _bok := gopurs_runtime." <> fallbackHelper <> "(_k, _m); _bok"))
                          fbBody
                          []
                      , GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [])
                      ]
                      slotTy)
                    [ go keyExpr, go mapExpr ])
          in case String.trim rawCall.text of
            "_v, _ok := gopurs_runtime.OrdMapLookupIntTyped(_k, _m, _unbox)" ->
              Just
                { resVar, valTy, adtName, insertHelper: "OrdMapInsertIntTyped", keyExpr, mapExpr
                , buildNewLookup: \slotTy -> GoAssign resVar
                    (GoCall
                      (GoFuncBlock [ Tuple "_k" keyTy, Tuple "_m" TypeValue ]
                        [ GoAssign "_unbox" (go unboxFn)
                        , rawGo "_ptr, _v, _ok := gopurs_runtime.OrdMapLookupSlotIntTyped(_k, _m, _unbox)"
                        , GoReturn (GoStructValue adtName [ valTy, TypeBool, TypePointer valTy ] [ GoVar "_v", GoVar "_ok", GoVar "_ptr" ])
                        ]
                        slotTy)
                      [ go keyExpr, go mapExpr ])
                , buildPtrLookup: mkPtrLookup "OrdMapLookupSlotIntPtr" "OrdMapLookupInt"
                }
            "_v, _ok := gopurs_runtime.OrdMapLookupStrTyped(_k, _m, _unbox)" ->
              Just
                { resVar, valTy, adtName, insertHelper: "OrdMapInsertStrTyped", keyExpr, mapExpr
                , buildNewLookup: \slotTy -> GoAssign resVar
                    (GoCall
                      (GoFuncBlock [ Tuple "_k" keyTy, Tuple "_m" TypeValue ]
                        [ GoAssign "_unbox" (go unboxFn)
                        , rawGo "_ptr, _v, _ok := gopurs_runtime.OrdMapLookupSlotStrTyped(_k, _m, _unbox)"
                        , GoReturn (GoStructValue adtName [ valTy, TypeBool, TypePointer valTy ] [ GoVar "_v", GoVar "_ok", GoVar "_ptr" ])
                        ]
                        slotTy)
                      [ go keyExpr, go mapExpr ])
                , buildPtrLookup: mkPtrLookup "OrdMapLookupSlotStrPtr" "OrdMapLookupStr"
                }
            _ -> Nothing
    GoAssign resVar
      (GoCall
        (GoFuncBlock [ Tuple kParam keyTy, Tuple "_m" TypeValue ]
          [ sK0@(GoAssign "_k0" _)
          , sK1@(GoAssign "_k1" _)
          , GoAssign "_ext" extFn
          , GoAssign "_unbox" unboxFn
          , GoRaw rawCall
          , GoReturn (GoStructValue adtName [ valTy, TypeBool ] [ GoVar "_v", GoVar "_ok" ])
          ]
          (TypeStructValue _ [ _, TypeBool ]))
        [ keyExpr, mapExpr ])
      | isPureKeyOrMapExpr keyExpr && isPureKeyOrMapExpr mapExpr
      , String.trim rawCall.text == "_v, _ok := gopurs_runtime.OrdMapLookupTupleIntIntTyped(_k0, _k1, _m, _ext, _unbox)" ->
          let
            mkTuplePtrLookup slotTy =
              let
                ptrCall = GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "OrdMapLookupSlotTupleIntIntPtr") [ valTy ]) [ GoVar "_k0", GoVar "_k1", GoVar "_m" ]
              in
                GoAssign resVar
                  (GoCall
                    (GoFuncBlock [ Tuple kParam keyTy, Tuple "_m" TypeValue ]
                      [ sK0
                      , sK1
                      , rawGo ("_ptr, _mut, _st := " <> printGoExpr ptrCall)
                      , GoIfElse (rawGo "_st == 1")
                          [ GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [ GoVar "_ptr", rawGo "true", GoVar "_mut" ]) ]
                          []
                      , GoIfElse (rawGo "_st == 0")
                          [ GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] []) ]
                          []
                      , GoAssign "_ext" (go extFn)
                      , GoIfElse (rawGo "_bv, _bok := gopurs_runtime.OrdMapLookupTupleIntInt(_k0, _k1, _m, _ext); _bok")
                          [ GoAssign "_unbox" (go unboxFn)
                          , rawGo "_fb := _unbox(_bv)"
                          , GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [ rawGo "&_fb", rawGo "true", rawGo "false" ])
                          ]
                          []
                      , GoReturn (GoStructValue adtName [ TypePointer valTy, TypeBool, TypeBool ] [])
                      ]
                      slotTy)
                    [ go keyExpr, go mapExpr ])
          in
          Just
            { resVar, valTy, adtName, insertHelper: "OrdMapInsertTupleIntIntTyped", keyExpr, mapExpr
            , buildNewLookup: \slotTy -> GoAssign resVar
                (GoCall
                  (GoFuncBlock [ Tuple kParam keyTy, Tuple "_m" TypeValue ]
                    [ sK0
                    , sK1
                    , GoAssign "_ext" (go extFn)
                    , GoAssign "_unbox" (go unboxFn)
                    , rawGo "_ptr, _v, _ok := gopurs_runtime.OrdMapLookupSlotTupleIntIntTyped(_k0, _k1, _m, _ext, _unbox)"
                    , GoReturn (GoStructValue adtName [ valTy, TypeBool, TypePointer valTy ] [ GoVar "_v", GoVar "_ok", GoVar "_ptr" ])
                    ]
                    slotTy)
                  [ go keyExpr, go mapExpr ])
            , buildPtrLookup: mkTuplePtrLookup
            }
    _ -> Nothing

  isPtrModeValTy :: GoType -> Boolean
  isPtrModeValTy = case _ of
    TypeRecord _ -> true
    TypeNativeArray _ -> true
    TypeStructValue _ _ -> true
    _ -> false

  tryFuseLookup :: Int -> Array GoExpr -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
  tryFuseLookup idx stmts = do
    s0 <- Array.index stmts idx
    lk <- matchLookupTyped s0
    let
      -- Skip optional `_ = resVar` or uninitialized `var __t...` decls between lookup and branch
      skipMid i acc = case Array.index stmts i of
        Just s | isBlankDiscard lk.resVar s || isTempVarDecl s ->
          skipMid (i + 1) (Array.snoc acc s)
        _ -> Tuple i acc
      Tuple branchIdx midStmts = skipMid (idx + 1) []
      restAll = Array.drop (idx + 1) stmts
    -- Soundness: resVar may ONLY be accessed via `.V0` / `.V1` (never passed/assigned whole)
    if not (Array.all (onlyFieldV0V1Use lk.resVar) restAll) then Nothing
    else
      let
        kStr = printGoExpr lk.keyExpr
        mStr = printGoExpr lk.mapExpr
        kmVars = Set.union (collectExprVars lk.keyExpr) (collectExprVars lk.mapExpr)
        slotTy = TypeStructValue lk.adtName [ lk.valTy, TypeBool, TypePointer lk.valTy ]
        ptrSlotTy = TypeStructValue lk.adtName [ TypePointer lk.valTy, TypeBool, TypeBool ]
        canTryPtr restAfter missS hitS =
          isPtrModeValTy lk.valTy
            && not (Array.any (exprMentionsAny (Set.singleton lk.resVar)) restAfter)
            && not (Array.any (exprMentionsAny (Set.singleton lk.resVar)) missS)
            && noRawResV0Use lk.resVar hitS
      in case Array.index stmts branchIdx of
        Just (GoIfElse cond yes no) -> do
          isHitThen <- matchBoolV1Cond lk.resVar cond
          let
            hitStmts = if isHitThen then yes else no
            missStmts = if isHitThen then no else yes
            restAfter = Array.drop (branchIdx + 1) stmts
            tryPtr = canTryPtr restAfter missStmts hitStmts
          resPtr <- rewriteHitStmts true lk.resVar lk.insertHelper kStr mStr lk.mapExpr kmVars hitStmts
          if tryPtr && resPtr.changed && resPtr.ptrSafe then
            let
              newLookupAssign = lk.buildPtrLookup ptrSlotTy
              rewrittenHit = map (derefBareResV0 lk.resVar) resPtr.stmts
              yes' = fuseStmts (if isHitThen then rewrittenHit else missStmts)
              no' = fuseStmts (if isHitThen then missStmts else rewrittenHit)
            in Just { emitted: [ newLookupAssign ] <> midStmts <> [ GoIfElse (go cond) yes' no' ], nextIdx: branchIdx + 1 }
          else do
            res <- rewriteHitStmts false lk.resVar lk.insertHelper kStr mStr lk.mapExpr kmVars hitStmts
            if not res.changed then Nothing
            else
              let
                newLookupAssign = lk.buildNewLookup slotTy
                yes' = fuseStmts (if isHitThen then res.stmts else missStmts)
                no' = fuseStmts (if isHitThen then missStmts else res.stmts)
              in Just { emitted: [ newLookupAssign ] <> midStmts <> [ GoIfElse (go cond) yes' no' ], nextIdx: branchIdx + 1 }
        Just _ -> do
          grp <- extractBranchGroup branchIdx stmts
          case grp.arms of
            [ arm1, arm2 ]
              | Array.null arm1.condStmts
              , Array.null arm2.condStmts
              , Just cond <- arm1.mbCond
              , Nothing <- arm2.mbCond -> do
                  isHitArm1 <- matchBoolV1Cond lk.resVar cond
                  let
                    hitStmts = if isHitArm1 then arm1.body else arm2.body
                    missStmts = if isHitArm1 then arm2.body else arm1.body
                    restAfter = Array.drop grp.nextIdx stmts
                    tryPtr = canTryPtr restAfter missStmts hitStmts
                  case Array.index stmts (grp.nextIdx - 1) of
                    Just (GoRaw lblRaw) | Just endLbl <- String.stripSuffix (Pattern ":") lblRaw.text -> do
                      resPtr <- rewriteHitStmts true lk.resVar lk.insertHelper kStr mStr lk.mapExpr kmVars hitStmts
                      if tryPtr && resPtr.changed && resPtr.ptrSafe then
                        let
                          newLookupAssign = lk.buildPtrLookup ptrSlotTy
                          rewrittenHit = map (derefBareResV0 lk.resVar) resPtr.stmts
                          arm1Body = fuseStmts (if isHitArm1 then rewrittenHit else arm1.body)
                          arm2Body = fuseStmts (if isHitArm1 then arm2.body else rewrittenHit)
                          rebuilt =
                            [ rawGo "{"
                            , GoIfElse (go cond) (Array.snoc arm1Body (rawGo ("goto " <> endLbl))) []
                            , rawGo "}"
                            , rawGo "{"
                            ] <> arm2Body <>
                            [ rawGo "}"
                            , rawGo (endLbl <> ":")
                            ]
                        in Just { emitted: [ newLookupAssign ] <> midStmts <> rebuilt, nextIdx: grp.nextIdx }
                      else do
                        res <- rewriteHitStmts false lk.resVar lk.insertHelper kStr mStr lk.mapExpr kmVars hitStmts
                        if not res.changed then Nothing
                        else
                          let
                            newLookupAssign = lk.buildNewLookup slotTy
                            arm1Body = fuseStmts (if isHitArm1 then res.stmts else arm1.body)
                            arm2Body = fuseStmts (if isHitArm1 then arm2.body else res.stmts)
                            rebuilt =
                              [ rawGo "{"
                              , GoIfElse (go cond) (Array.snoc arm1Body (rawGo ("goto " <> endLbl))) []
                              , rawGo "}"
                              , rawGo "{"
                              ] <> arm2Body <>
                              [ rawGo "}"
                              , rawGo (endLbl <> ":")
                              ]
                          in Just { emitted: [ newLookupAssign ] <> midStmts <> rebuilt, nextIdx: grp.nextIdx }
                    _ -> Nothing
            _ -> Nothing
        Nothing -> Nothing

  -- ---- Single-probe owned OrdMapMemberStr + OrdMapInsertStr fusion ----
  -- Rewrites:
  --   if OrdMapMemberStr(k, m) { <present> } else { ... OrdMapInsertStr(k, v, m) ... }
  -- (both GoIfElse and 2-arm goto branch groups) into:
  --   __omia_m, __omia_ok := gopurs_runtime.OrdMapInsertStrIfAbsent(k, v, m)
  --   if !__omia_ok { <present> } else { ... __omia_m ... }
  -- whenever `k` and `m` are pure, `v` is a total pure expression not mutating
  -- `m`, `<present>` does not mutate `m`, and `<absent>` contains a single
  -- matching `OrdMapInsertStr(k, v, m)` with no other mutation of `m`.
  matchMemberStrCond :: GoExpr -> Maybe { kExpr :: GoExpr, mExpr :: GoExpr, negated :: Boolean }
  matchMemberStrCond = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberStr") [ kExpr, mExpr ] ->
      Just { kExpr, mExpr, negated: false }
    GoPrefixOp "!" (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapMemberStr") [ kExpr, mExpr ]) ->
      Just { kExpr, mExpr, negated: true }
    _ -> Nothing

  tryFuseMemberInsertStr :: Int -> Array GoExpr -> Maybe { emitted :: Array GoExpr, nextIdx :: Int }
  tryFuseMemberInsertStr idx stmts =
    let
      resMapVar = "__omia_m_" <> show idx
      resOkVar = "__omia_ok_" <> show idx
      tryBody kExpr mExpr presentStmts absentStmts =
        if not (isPureKeyOrMapExpr kExpr && isPureKeyOrMapExpr mExpr) then Nothing
        else
          let
            kStr = printGoExpr kExpr
            mStr = printGoExpr mExpr
            kmVars = Set.union (collectExprVars kExpr) (collectExprVars mExpr)
          in
            if Array.any (exprMayMutateMap mStr kmVars) presentStmts then Nothing
            else case rewriteSingleInsertStr kStr mStr kmVars resMapVar absentStmts of
              Just { valExpr, stmts: absentStmts' }
                | isTotalPureExpr valExpr
                , not (exprMayMutateMap mStr kmVars valExpr) ->
                    let
                      Tuple helperFn rawValExpr = case valExpr of
                        GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ innerInt ] ->
                          Tuple "OrdMapInsertStrIntIfAbsent" innerInt
                        _ ->
                          Tuple "OrdMapInsertStrIfAbsent" valExpr
                      callArgs = String.joinWith ", " [ printGoExpr (go kExpr), printGoExpr (go rawValExpr), printGoExpr (go mExpr) ]
                      bindStmt = rawGo (resMapVar <> ", " <> resOkVar <> " := gopurs_runtime." <> helperFn <> "(" <> callArgs <> ")")
                      discardStmt = GoMutate "_" (GoVar resMapVar)
                    in Just { bindStmts: [ bindStmt, discardStmt ], absentStmts: absentStmts' }
              _ -> Nothing
    in case Array.index stmts idx of
      Just (GoIfElse cond yes no) | not (Array.null no) -> do
        mc <- matchMemberStrCond cond
        let
          presentStmts = if mc.negated then no else yes
          absentStmts = if mc.negated then yes else no
        r <- tryBody mc.kExpr mc.mExpr presentStmts absentStmts
        let
          newCond = if mc.negated then GoVar resOkVar else GoPrefixOp "!" (GoVar resOkVar)
          yes' = fuseStmts (if mc.negated then r.absentStmts else presentStmts)
          no' = fuseStmts (if mc.negated then presentStmts else r.absentStmts)
        Just { emitted: r.bindStmts <> [ GoIfElse newCond yes' no' ], nextIdx: idx + 1 }
      Just _ -> do
        grp <- extractBranchGroup idx stmts
        case grp.arms of
          [ arm1, arm2 ]
            | Array.null arm1.condStmts
            , Array.null arm2.condStmts
            , Just cond <- arm1.mbCond
            , Nothing <- arm2.mbCond -> do
                mc <- matchMemberStrCond cond
                let
                  presentStmts = if mc.negated then arm2.body else arm1.body
                  absentStmts = if mc.negated then arm1.body else arm2.body
                r <- tryBody mc.kExpr mc.mExpr presentStmts absentStmts
                case Array.index stmts (grp.nextIdx - 1) of
                  Just (GoRaw lblRaw) | Just endLbl <- String.stripSuffix (Pattern ":") lblRaw.text ->
                    let
                      newCond = if mc.negated then GoVar resOkVar else GoPrefixOp "!" (GoVar resOkVar)
                      arm1Body = fuseStmts (if mc.negated then r.absentStmts else arm1.body)
                      arm2Body = fuseStmts (if mc.negated then arm2.body else r.absentStmts)
                      rebuilt =
                        r.bindStmts <>
                        [ rawGo "{"
                        , GoIfElse newCond (Array.snoc arm1Body (rawGo ("goto " <> endLbl))) []
                        , rawGo "}"
                        , rawGo "{"
                        ] <> arm2Body <>
                        [ rawGo "}"
                        , rawGo (endLbl <> ":")
                        ]
                    in Just { emitted: rebuilt, nextIdx: grp.nextIdx }
                  _ -> Nothing
          _ -> Nothing
      Nothing -> Nothing

  rewriteSingleInsertStr
    :: String -> String -> Set String -> String -> Array GoExpr
    -> Maybe { valExpr :: GoExpr, stmts :: Array GoExpr }
  rewriteSingleInsertStr kStr mStr kmVars replVar stmts =
    let
      step { found, bad, out } s =
        if bad then { found, bad: true, out }
        else case rwStmt found s of
          { found: f', bad: b', stmt: s' } -> { found: f', bad: b', out: Array.snoc out s' }
      res = foldl step { found: Nothing, bad: false, out: [] } stmts
    in case res.found of
      Just valExpr | not res.bad -> Just { valExpr, stmts: res.out }
      _ -> Nothing
    where
    rwStmt found s = case s of
      GoMutate lhs rhs ->
        if Array.any (\v -> containsIdent v lhs) (Array.fromFoldable kmVars) then
          { found, bad: true, stmt: s }
        else
          let r = rwExpr found rhs
          in { found: r.found, bad: r.bad, stmt: GoMutate lhs r.expr }
      GoAssign v rhs ->
        if Set.member v kmVars then
          { found, bad: true, stmt: s }
        else
          let r = rwExpr found rhs
          in { found: r.found, bad: r.bad, stmt: GoAssign v r.expr }
      GoReturn rhs ->
        let r = rwExpr found rhs
        in { found: r.found, bad: r.bad, stmt: GoReturn r.expr }
      _ ->
        if exprMayMutateMap mStr kmVars s then { found, bad: true, stmt: s }
        else { found, bad: false, stmt: s }

    rwExpr found expr = case expr of
      GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertStr") [ kArg, vArg, mArg ]
        | printGoExpr kArg == kStr
        , printGoExpr mArg == mStr ->
            case found of
              Nothing -> { found: Just vArg, bad: false, expr: GoVar replVar }
              Just _ -> { found, bad: true, expr }
      GoRecordDict ty ps ->
        let r = rwPairs found ps
        in { found: r.found, bad: r.bad, expr: GoRecordDict ty r.pairs }
      GoRecordUpdateNative ty o ps ->
        let
          ro = rwExpr found o
          rp = rwPairs ro.found ps
        in { found: rp.found, bad: ro.bad || rp.bad, expr: GoRecordUpdateNative ty ro.expr rp.pairs }
      GoStructValue n tys args ->
        let ra = rwArgs found args
        in { found: ra.found, bad: ra.bad, expr: GoStructValue n tys ra.args }
      GoConstructor n sym tys args ->
        let ra = rwArgs found args
        in { found: ra.found, bad: ra.bad, expr: GoConstructor n sym tys ra.args }
      other ->
        { found, bad: exprMayMutateMap mStr kmVars other, expr: other }

    rwPairs f0 ps = foldl
      (\acc (Tuple f e) ->
        if acc.bad then acc
        else
          let r = rwExpr acc.found e
          in { found: r.found, bad: r.bad, pairs: Array.snoc acc.pairs (Tuple f r.expr) })
      { found: f0, bad: false, pairs: [] }
      ps

    rwArgs f0 args = foldl
      (\acc e ->
        if acc.bad then acc
        else
          let r = rwExpr acc.found e
          in { found: r.found, bad: r.bad, args: Array.snoc acc.args r.expr })
      { found: f0, bad: false, args: [] }
      args

  isTempVarDecl :: GoExpr -> Boolean
  isTempVarDecl = case _ of
    GoRaw r ->
      let t = String.trim r.text
      in String.indexOf (Pattern "var ") t == Just 0 && not (String.contains (Pattern "=") t)
    _ -> false

  isBlankDiscard :: String -> GoExpr -> Boolean
  isBlankDiscard v = case _ of
    GoMutate "_" (GoVar v') -> v == v'
    GoRaw r -> String.trim r.text == ("_ = " <> v)
    _ -> false

  matchBoolV1Cond :: String -> GoExpr -> Maybe Boolean
  matchBoolV1Cond v = case _ of
    GoStructAccess (GoVar v') "V1" | v' == v -> Just true
    GoSelector (GoVar v') "V1" | v' == v -> Just true
    GoRecordFieldAccess (GoVar v') "V1" | v' == v -> Just true
    GoPrefixOp "!" (GoStructAccess (GoVar v') "V1") | v' == v -> Just false
    GoPrefixOp "!" (GoSelector (GoVar v') "V1") | v' == v -> Just false
    GoPrefixOp "!" (GoRecordFieldAccess (GoVar v') "V1") | v' == v -> Just false
    GoRaw r ->
      let t = String.trim r.text
      in
        if t == (v <> ".V1") || t == ("(" <> v <> ".V1)") then Just true
        else if t == ("!" <> v <> ".V1") || t == ("(!" <> v <> ".V1)") then Just false
        else Nothing
    _ -> Nothing

  rawOnlyFieldV0V1 :: String -> String -> Boolean
  rawOnlyFieldV0V1 v text =
    let
      vLen = CU.length v
      tLen = CU.length text
      isIdCh c =
        (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
      goPos pos
        | pos + vLen > tLen = true
        | CU.take vLen (CU.drop pos text) == v =
            let
              beforeOk = pos == 0 || case CU.charAt (pos - 1) text of
                Just c -> not (isIdCh c)
                Nothing -> true
              afterCh = CU.charAt (pos + vLen) text
              afterOk = case afterCh of
                Just c -> not (isIdCh c)
                Nothing -> true
            in
              if beforeOk && afterOk then
                let suffix = CU.drop (pos + vLen) text
                in
                  if CU.take 3 suffix == ".V0" || CU.take 3 suffix == ".V1" then
                    case CU.charAt 3 suffix of
                      Just c | isIdCh c -> false
                      _ -> goPos (pos + vLen + 3)
                  else false
              else goPos (pos + 1)
        | otherwise = goPos (pos + 1)
    in goPos 0

  onlyFieldV0V1Use :: String -> GoExpr -> Boolean
  onlyFieldV0V1Use v = check
    where
    check = case _ of
      GoVar v' -> v' /= v
      GoStructAccess (GoVar v') f | v' == v -> f == "V0" || f == "V1"
      GoSelector (GoVar v') f | v' == v -> f == "V0" || f == "V1"
      GoRecordFieldAccess (GoVar v') f | v' == v -> f == "V0" || f == "V1"
      GoMutate "_" (GoVar v') | v' == v -> true
      GoRaw r ->
        let t = String.trim r.text
        in t == ("_ = " <> v) || rawOnlyFieldV0V1 v r.text
      GoBlock ss -> Array.all check ss
      GoFor _ ss -> Array.all check ss
      GoForRange h ss -> not (containsIdent v h) && Array.all check ss
      GoIfElse c y n -> check c && Array.all check y && Array.all check n
      GoFuncBlock ps ss _ ->
        if Array.any (\(Tuple p _) -> p == v) ps then true else Array.all check ss
      GoFuncLit ps ss e _ ->
        if Array.any (\(Tuple p _) -> p == v) ps then true else Array.all check ss && check e
      GoCall fn args -> check fn && Array.all check args
      GoTypeApply fn _ -> check fn
      GoSelector o _ -> check o
      GoStructAccess o _ -> check o
      GoRecordAccess o _ -> check o
      GoRecordFieldAccess o _ -> check o
      GoRecordAccessStatic o _ _ -> check o
      GoReturn e -> check e
      GoAssign lhs e -> lhs /= v && check e
      GoMutate lhs e -> not (containsIdent v lhs) && check e
      GoRecordDict _ ps -> Array.all (check <<< snd) ps
      GoRecordUpdateDict o ps -> check o && Array.all (check <<< snd) ps
      GoRecordUpdateStatic o _ us fb -> check o && Array.all (check <<< snd) us && Array.all (check <<< snd) fb
      GoRecordUpdateNative _ o ps -> check o && Array.all (check <<< snd) ps
      GoIIFE bv e b -> check e && (bv == v || check b)
      GoLetRec bs b -> Array.all (check <<< snd) bs && check b
      GoConstructor _ _ _ args -> Array.all check args
      GoConstructorDict _ args -> Array.all check args
      GoConstructorAccess o _ _ _ _ -> check o
      GoBranch arms def -> Array.all (\(Tuple c t) -> check c && check t) arms && check def
      GoBinOp _ l r -> check l && check r
      GoPrefixOp _ e -> check e
      GoTypeAssertion e _ -> check e
      GoIndex e i -> check e && check i
      GoBoxStructPointer _ e -> check e
      GoBoxIntArray e -> check e
      GoUnboxIntArray e -> check e
      GoFreshFilterArray e -> check e
      GoStructValue _ _ args -> Array.all check args
      _ -> true

  -- Walk statements in `hit` branch, replacing matching `OrdMapInsert{Int,Str}Typed(k, newV, m, boxV)`
  -- before any invalidating operation on `m` or `k`.
  -- Also tracks which fields of the live slot were mutated so zero-copy `ptrMode`
  -- fails closed whenever a subsequent read overlaps a mutated field.
  rewriteHitStmts
    :: Boolean -> String -> String -> String -> String -> GoExpr -> Set String
    -> Array GoExpr
    -> Maybe { stmts :: Array GoExpr, changed :: Boolean, ptrSafe :: Boolean }
  rewriteHitStmts ptrMode resVar insertHelper kStr mStr mapExpr kmVars stmts =
    let r = rwSeq stmts
    in Just { stmts: r.stmts, changed: r.changed, ptrSafe: r.ptrSafe }
    where
    -- WriteTrack encoded cleanly as:
    --   writtenAll == true  -> whole slot overwritten (*slot = ...)
    --   writtenAll == false, Set.isEmpty writtenFields -> no write yet
    --   writtenAll == false, non-empty writtenFields   -> only those normalized fields mutated
    noWt = { all: false, fields: Set.empty }
    hasWt w = w.all || not (Set.isEmpty w.fields)
    mergeWt a b =
      if a.all || b.all then { all: true, fields: Set.empty }
      else { all: false, fields: Set.union a.fields b.fields }

    endsWithExit ss = case Array.last ss of
      Just (GoReturn _) -> true
      Just (GoRaw { text }) ->
        let t = String.trim text
        in t == "return" || String.stripPrefix (Pattern "goto end_branch_") t /= Nothing
      Just (GoBlock inner) -> endsWithExit inner
      _ -> false

    rwSeq ss =
      let r = step ss 0 false false noWt true []
      in { stmts: r.acc, changed: r.changed, inv: r.inv, wt: r.wt, ptrSafe: r.ptrSafe }

    step ss idx inv ch wt safe acc
      | idx >= Array.length ss = { acc, changed: ch, inv, wt, ptrSafe: safe }
      | otherwise = case Array.index ss idx of
          Nothing -> { acc, changed: ch, inv, wt, ptrSafe: safe }
          Just s ->
            if inv then
              let safe' = safe && (not (hasWt wt) || safeReadAfterWrite wt resVar s)
              in step ss (idx + 1) true ch wt safe' (Array.snoc acc s)
            else
              let
                safeBefore = safe && (not (hasWt wt) || safeReadAfterWrite wt resVar s)
                r = rwStmt s
                wt' = mergeWt wt r.wt
              in step ss (idx + 1) r.inv (ch || r.ch) wt' (safeBefore && r.safe) (Array.snoc acc r.stmt)

    rwStmt :: GoExpr -> { stmt :: GoExpr, inv :: Boolean, ch :: Boolean, wt :: { all :: Boolean, fields :: Set String }, safe :: Boolean }
    rwStmt = case _ of
      GoReturn e ->
        let r = rwExpr e
        in { stmt: GoReturn r.expr, inv: true, ch: r.ch, wt: r.wt, safe: r.safe }
      GoAssign lhs e ->
        let
          r = rwExpr e
          inv' = r.inv || r.ch || Set.member lhs kmVars
        in { stmt: GoAssign lhs r.expr, inv: inv', ch: r.ch, wt: r.wt, safe: r.safe }
      GoMutate lhs e ->
        let
          r = rwExpr e
          inv' = r.inv || r.ch || Array.any (\v -> containsIdent v lhs) (Array.fromFoldable kmVars)
        in { stmt: GoMutate lhs r.expr, inv: inv', ch: r.ch, wt: r.wt, safe: r.safe }
      GoBlock ss ->
        let
          r = rwSeq ss
          inv' = if endsWithExit ss then true else (r.inv || r.changed)
          wt' = if endsWithExit ss then noWt else r.wt
        in { stmt: GoBlock r.stmts, inv: inv', ch: r.changed, wt: wt', safe: r.ptrSafe }
      GoIfElse c y n ->
        let
          rc = rwExpr c
        in
          if rc.inv || rc.ch then
            let
              safeBranches = not (hasWt rc.wt) || (Array.all (safeReadAfterWrite rc.wt resVar) y && Array.all (safeReadAfterWrite rc.wt resVar) n)
            in { stmt: GoIfElse rc.expr y n, inv: true, ch: rc.ch, wt: rc.wt, safe: rc.safe && safeBranches }
          else
            let
              ry = rwSeq y
              rn = rwSeq n
              yExit = endsWithExit y
              nExit = endsWithExit n
              yInvAfter = not yExit && (ry.inv || ry.changed)
              nInvAfter = not nExit && (rn.inv || rn.changed)
              wtAfter = mergeWt (if yExit then noWt else ry.wt) (if nExit then noWt else rn.wt)
            in { stmt: GoIfElse rc.expr ry.stmts rn.stmts, inv: yInvAfter || nInvAfter, ch: rc.ch || ry.changed || rn.changed, wt: wtAfter, safe: rc.safe && ry.ptrSafe && rn.ptrSafe }
      other@(GoRaw { text }) ->
        let
          t = String.trim text
          isControlRaw = String.contains (Pattern "goto ") t
            || String.stripSuffix (Pattern ":") t /= Nothing
        in { stmt: other, inv: isControlRaw || exprMayMutateMap mStr kmVars other, ch: false, wt: noWt, safe: true }
      other ->
        { stmt: other, inv: exprMayMutateMap mStr kmVars other, ch: false, wt: noWt, safe: true }

    isResV0 = case _ of
      GoStructAccess (GoVar v) "V0" | v == resVar -> true
      GoSelector (GoVar v) "V0" | v == resVar -> true
      GoRecordFieldAccess (GoVar v) "V0" | v == resVar -> true
      GoRaw { text } ->
        let t = String.trim text
        in t == (resVar <> ".V0") || t == ("(" <> resVar <> ".V0)")
      _ -> false

    isSnocFnName n =
      n == "Call_Data_Array_snoc" || String.indexOf (Pattern "Call_Data_Array_snoc__") n == Just 0

    matchSnocResV0 = case _ of
      GoCall (GoRef ref) [ sliceArg, elemArg ]
        | isResV0 sliceArg && isSnocFnName (refName ref) ->
            Just elemArg
      GoCall (GoVar n) [ sliceArg, elemArg ]
        | isResV0 sliceArg && isSnocFnName n ->
            Just elemArg
      _ -> Nothing

    slotPtrPrefix = if ptrMode then resVar <> ".V0" else resVar <> ".V2"
    slotMutGuard =
      if ptrMode then GoStructAccess (GoVar resVar) "V2"
      else GoBinOp "!=" (GoStructAccess (GoVar resVar) "V2") (rawGo "nil")

    buildSlotWriteStmts newVal = case newVal of
      GoRecordUpdateNative _ base updates | isResV0 base && not (Array.null updates) ->
        let
          fs = Set.fromFoldable (map (normField <<< fst) updates)
          stmtsOut =
            if Array.length updates == 1 then
              case Array.head updates of
                Just (Tuple f e) -> [ GoMutate (slotPtrPrefix <> "." <> normField f) e ]
                Nothing -> [ GoMutate ("*" <> slotPtrPrefix) newVal ]
            else
              let
                indexed = Array.mapWithIndex Tuple updates
                assigns = map (\(Tuple i (Tuple _ e)) -> GoAssign ("__omf_" <> show i) e) indexed
                muts = map (\(Tuple i (Tuple f _)) -> GoMutate (slotPtrPrefix <> "." <> normField f) (GoVar ("__omf_" <> show i))) indexed
              in assigns <> muts
        in { stmts: stmtsOut, wt: { all: false, fields: fs } }
      _ | uniqueSliceOrdMaps, Just elemArg <- matchSnocResV0 newVal ->
        { stmts:
            [ GoIfElse
                (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapIsFreshOwned") [ mapExpr ])
                [ GoMutate ("*" <> slotPtrPrefix) (GoCall (GoSelector (GoVar "gopurs_runtime") "AppendGrow") [ GoStructAccess (GoVar resVar) "V0", elemArg ]) ]
                [ GoMutate ("*" <> slotPtrPrefix) newVal ]
            ]
        , wt: { all: true, fields: Set.empty }
        }
      _ ->
        { stmts: [ GoMutate ("*" <> slotPtrPrefix) newVal ]
        , wt: { all: true, fields: Set.empty }
        }

    rwExpr :: GoExpr -> { expr :: GoExpr, inv :: Boolean, ch :: Boolean, wt :: { all :: Boolean, fields :: Set String }, safe :: Boolean }
    rwExpr expr = case expr of
      GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ kArg, newVal, mArg, boxFn ]
        | fnName == insertHelper
        , printGoExpr kArg == kStr
        , printGoExpr mArg == mStr
        , not (exprMayMutateMap mStr kmVars newVal) ->
            let
              sw = buildSlotWriteStmts newVal
              inPlaceIIFE = GoCall
                (GoFuncBlock []
                  [ GoIfElse
                      slotMutGuard
                      (sw.stmts <> [ GoReturn mapExpr ])
                      []
                  , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") fnName) [ kArg, newVal, mArg, boxFn ])
                  ]
                  TypeValue)
                []
            in { expr: inPlaceIIFE, inv: false, ch: true, wt: sw.wt, safe: true }
      GoCall
        (GoFuncBlock [ Tuple _ _, Tuple "_v" _, Tuple "_m" TypeValue ]
          [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "OrdMapInsertTupleIntIntTyped") _) ]
          TypeValue)
        [ kArg, newVal, mArg ]
        | insertHelper == "OrdMapInsertTupleIntIntTyped"
        , printGoExpr kArg == kStr
        , printGoExpr mArg == mStr
        , not (exprMayMutateMap mStr kmVars newVal) ->
            let
              sw = buildSlotWriteStmts newVal
              inPlaceIIFE = GoCall
                (GoFuncBlock []
                  [ GoIfElse
                      slotMutGuard
                      (sw.stmts <> [ GoReturn mapExpr ])
                      []
                  , GoReturn expr
                  ]
                  TypeValue)
                []
            in { expr: inPlaceIIFE, inv: false, ch: true, wt: sw.wt, safe: true }
      GoRecordUpdateNative ty o ps ->
        let
          ro = rwExpr o
          rp = rwPairs ro.inv ro.ch ro.wt ro.safe ps
        in { expr: GoRecordUpdateNative ty ro.expr rp.pairs, inv: rp.inv, ch: rp.ch, wt: rp.wt, safe: rp.safe }
      GoRecordDict ty ps ->
        let rp = rwPairs false false noWt true ps
        in { expr: GoRecordDict ty rp.pairs, inv: rp.inv, ch: rp.ch, wt: rp.wt, safe: rp.safe }
      GoStructValue n tys args ->
        let ra = rwArgs false false noWt true args
        in { expr: GoStructValue n tys ra.args, inv: ra.inv, ch: ra.ch, wt: ra.wt, safe: ra.safe }
      GoConstructor n sym tys args ->
        let ra = rwArgs false false noWt true args
        in { expr: GoConstructor n sym tys ra.args, inv: ra.inv, ch: ra.ch, wt: ra.wt, safe: ra.safe }
      GoFuncBlock ps ss ty ->
        -- Zero-arg IIFE (like record update/clone blocks)
        if Array.null ps then
          case rewriteHitStmts ptrMode resVar insertHelper kStr mStr mapExpr kmVars ss of
            Just r -> { expr: GoFuncBlock ps r.stmts ty, inv: true, ch: r.changed, wt: if r.changed then { all: true, fields: Set.empty } else noWt, safe: r.ptrSafe }
            Nothing -> { expr, inv: true, ch: false, wt: noWt, safe: true }
        else { expr, inv: false, ch: false, wt: noWt, safe: true }
      GoCall (GoFuncBlock [] ss ty) [] ->
        case rewriteHitStmts ptrMode resVar insertHelper kStr mStr mapExpr kmVars ss of
          Just r -> { expr: GoCall (GoFuncBlock [] r.stmts ty) [], inv: true, ch: r.changed, wt: if r.changed then { all: true, fields: Set.empty } else noWt, safe: r.ptrSafe }
          Nothing -> { expr, inv: true, ch: false, wt: noWt, safe: true }
      other ->
        { expr: other, inv: exprMayMutateMap mStr kmVars other, ch: false, wt: noWt, safe: true }

    rwPairs inv0 ch0 wt0 safe0 ps = goP 0 inv0 ch0 wt0 safe0 []
      where
      goP i inv ch wt safe acc
        | i >= Array.length ps = { pairs: acc, inv, ch, wt, safe }
        | otherwise = case Array.index ps i of
            Nothing -> { pairs: acc, inv, ch, wt, safe }
            Just (Tuple f e) ->
              if inv then
                let safe' = safe && (not (hasWt wt) || safeReadAfterWrite wt resVar e)
                in goP (i + 1) true ch wt safe' (Array.snoc acc (Tuple f e))
              else
                let
                  safeBefore = safe && (not (hasWt wt) || safeReadAfterWrite wt resVar e)
                  r = rwExpr e
                in goP (i + 1) r.inv (ch || r.ch) (mergeWt wt r.wt) (safeBefore && r.safe) (Array.snoc acc (Tuple f r.expr))

    rwArgs inv0 ch0 wt0 safe0 args = goA 0 inv0 ch0 wt0 safe0 []
      where
      goA i inv ch wt safe acc
        | i >= Array.length args = { args: acc, inv, ch, wt, safe }
        | otherwise = case Array.index args i of
            Nothing -> { args: acc, inv, ch, wt, safe }
            Just e ->
              if inv then
                let safe' = safe && (not (hasWt wt) || safeReadAfterWrite wt resVar e)
                in goA (i + 1) true ch wt safe' (Array.snoc acc e)
              else
                let
                  safeBefore = safe && (not (hasWt wt) || safeReadAfterWrite wt resVar e)
                  r = rwExpr e
                in goA (i + 1) r.inv (ch || r.ch) (mergeWt wt r.wt) (safeBefore && r.safe) (Array.snoc acc r.expr)
isPureKeyOrMapExpr :: GoExpr -> Boolean
isPureKeyOrMapExpr = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoString _ -> true
  GoSelector o _ -> isPureKeyOrMapExpr o
  GoStructAccess o _ -> isPureKeyOrMapExpr o
  GoRecordAccess o _ -> isPureKeyOrMapExpr o
  GoRecordFieldAccess o _ -> isPureKeyOrMapExpr o
  GoConstructorAccess o _ _ _ _ -> isPureKeyOrMapExpr o
  _ -> false
collectExprVars :: GoExpr -> Set String
collectExprVars = case _ of
  GoVar v -> Set.singleton v
  GoSelector o _ -> collectExprVars o
  GoStructAccess o _ -> collectExprVars o
  GoRecordAccess o _ -> collectExprVars o
  GoRecordFieldAccess o _ -> collectExprVars o
  GoConstructorAccess o _ _ _ _ -> collectExprVars o
  _ -> Set.empty
isTotalPureExpr :: GoExpr -> Boolean
isTotalPureExpr = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoString _ -> true
  GoSelector o _ -> isTotalPureExpr o
  GoStructAccess o _ -> isTotalPureExpr o
  GoRecordAccess o _ -> isTotalPureExpr o
  GoRecordFieldAccess o _ -> isTotalPureExpr o
  GoBinOp op l r -> op /= "/" && op /= "%" && isTotalPureExpr l && isTotalPureExpr r
  GoPrefixOp _ e -> isTotalPureExpr e
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
    Array.elem fn [ "Int", "Float", "Bool", "Str", "IntAdd", "IntSub", "IntMul", "IntNegate", "IntBitAnd", "IntBitOr", "IntBitXor", "IntShl", "IntShr", "IntZshr" ]
      && Array.all isTotalPureExpr args
  GoCall (GoVar fn) args ->
    (fn == "int64" || fn == "int32" || fn == "float64" || fn == "max" || fn == "min") && Array.all isTotalPureExpr args
  GoRecordDict _ ps -> Array.all (isTotalPureExpr <<< snd) ps
  GoStructValue _ _ args -> Array.all isTotalPureExpr args
  _ -> false
exprMayMutateMap :: String -> Set String -> GoExpr -> Boolean
exprMayMutateMap mStr kmVars = check
  where
  check = case _ of
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
      let
        isMut = Array.elem fn
          [ "OrdMapInsertInt", "OrdMapInsertIntTyped", "OrdMapDeleteInt"
          , "OrdMapInsertStr", "OrdMapInsertStrTyped", "OrdMapDeleteStr"
          , "OrdMapInsertTupleIntInt", "OrdMapInsertTupleIntIntLazy", "OrdMapInsertTupleIntIntTyped", "OrdMapDeleteTupleIntInt"
          , "OrdMapInsertNum", "OrdMapDeleteNum", "OrdMapInsertCmp", "OrdMapDeleteCmp"
          , "OrdMapEnterOwned", "OrdMapSealOwned", "OrdMapInsertStrIfAbsent", "OrdMapInsertStrIntIfAbsent"
          ]
      in (isMut && Array.any (\a -> printGoExpr a == mStr) args) || Array.any check args
    GoCall (GoVar fn) args ->
      if fn == "int64" || fn == "int32" || fn == "float64" || fn == "len" || fn == "max" || fn == "min" then
        Array.any check args
      else
        -- Unknown function call receiving the map or its container could mutate it
        Array.any (exprMentionsAny kmVars) args || Array.any check args
    GoCall fn args -> check fn || Array.any check args
    GoMutate lhs rhs -> Array.any (\v -> containsIdent v lhs) (Array.fromFoldable kmVars) || check rhs
    GoAssign _ e -> check e
    GoReturn e -> check e
    GoBlock ss -> Array.any check ss
    GoIfElse c y n -> check c || Array.any check y || Array.any check n
    GoRecordDict _ ps -> Array.any (check <<< snd) ps
    GoRecordUpdateNative _ o ps -> check o || Array.any (check <<< snd) ps
    GoStructValue _ _ args -> Array.any check args
    GoConstructor _ _ _ args -> Array.any check args
    GoBinOp _ l r -> check l || check r
    GoPrefixOp _ e -> check e
    GoRaw r -> Array.any (\v -> containsIdent v r.text) (Array.fromFoldable kmVars)
    _ -> false

-- Recognize Go 3-index full-slice expressions `arr[lo:hi:hi]` whose capacity is
-- strictly capped at `len` (zero spare capacity, so downstream `AppendGrow` can
-- never overwrite elements past `hi` in the backing array).
isCappedThreeIndexSlice :: String -> Boolean
isCappedThreeIndexSlice raw =
  let t = String.trim raw
  in case String.indexOf (Pattern "[") t, String.stripSuffix (Pattern "]") t of
    Just openIdx, Just withoutClose ->
      let
        arrPart = String.trim (CU.take openIdx t)
        sliceSpec = CU.drop (openIdx + 1) withoutClose
        parts = map String.trim (String.split (Pattern ":") sliceSpec)
      in case parts of
        [ lo, hi1, hi2 ] ->
          isSimpleIdent arrPart && lo /= "" && hi1 /= "" && hi1 == hi2
        _ -> false
    _, _ -> false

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
