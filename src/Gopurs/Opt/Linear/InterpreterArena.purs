module Gopurs.Opt.Linear.InterpreterArena
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.CodeUnits as CU
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, structTypeName)
import Gopurs.Ast.GoCode (GoCode)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Opt.Linear.InterpreterArena.StepFold as StepFold

-- | General open-world interpreter arena & direct closure dispatch pass.
-- |
-- | When a tail-recursive interpreter loop (`GoFor`) maintains a non-escaping
-- | `gopurs_runtime.Value` step state (`prog_loop`) and invokes continuation
-- | closures via `prog_loop = gopurs_runtime.Apply(k, scalarArg)` (with any
-- | auxiliary stack holding only closures consumed as callee of `Apply`),
-- | every previously allocated arena node in `prog` is provably dead at the
-- | moment `prog_loop` is overwritten by the `Apply` result.
-- |
-- | This pass:
-- |   1. Lifts closed 1-arg ADT-constructing `gopurs_runtime.Func(...)`
-- |      literals in the module into named package-level helpers (`IaUfn_*`)
-- |      so their static `funcval` pointer (`FuncPtr`) can be matched directly.
-- |   2. Identifies non-recursive same-module ADT producer functions
-- |      (`Cap1_*`, `Cap2P_*`/`Cap2_*`, `IaUfn_*`, and same-module helpers they
-- |      call) whose constructed ADTs only embed child arena nodes or non-arena
-- |      values (scalars, `FuncCapInt`/`FuncCapInt2`, hoisted constants, or
-- |      scalar arguments).
-- |   3. Synthesizes an arena struct (`IaArena_<mod>_0`) holding one slot per
-- |      allocation site and arena-writing companions (`F___ia(..., __ia *IaArena)`).
-- |   4. Inside each proved non-escaping interpreter loop, allocates a local
-- |      `var __ia IaArena_<mod>_0` before the loop and rewrites each eligible
-- |      `prog_loop = gopurs_runtime.Apply(k, scalarArg)` into an O(1)
-- |      `k.UnsafePtr` switch calling `F___ia(..., &__ia)` with an exact
-- |      `default: prog_loop = gopurs_runtime.Apply(k, scalarArg)` open-world
-- |      fallback for any external, wide-64-bit, or dynamic closure.

type FnRec =
  { name :: GoSymbol
  , params :: Array (Tuple String GoType)
  , result :: GoType
  , body :: GoExpr
  }

data ProducerKind
  = Cap1Kind
  | Cap2PKind
  | UfnKind
  | HelperKind

derive instance eqProducerKind :: Eq ProducerKind

type ProducerInfo =
  { fn :: FnRec
  , kind :: ProducerKind
  , allocCount :: Int
  }

type ArenaSlot =
  { fieldName :: String
  , typeStr :: String
  }

type AllocState =
  { nextSlot :: Int
  , slots :: Array ArenaSlot
  }

--------------------------------------------------------------------------------
-- AST & identifier helpers
--------------------------------------------------------------------------------

isSimpleIdent :: String -> Boolean
isSimpleIdent s =
  let n = CU.length s
  in n > 0 && go 0
  where
  isCh i c =
    (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || (i > 0 && c >= '0' && c <= '9')
  go i
    | i >= CU.length s = true
    | otherwise = case CU.charAt i s of
        Just c | isCh i c -> go (i + 1)
        _ -> false

containsIdent :: String -> String -> Boolean
containsIdent needle haystack =
  let
    nLen = CU.length needle
    hLen = CU.length haystack
    isIdCh c =
      (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
    go pos
      | pos + nLen > hLen = false
      | CU.take nLen (CU.drop pos haystack) == needle =
          let
            beforeOk = pos == 0 || case CU.charAt (pos - 1) haystack of
              Just c -> not (isIdCh c)
              Nothing -> true
            afterOk = case CU.charAt (pos + nLen) haystack of
              Just c -> not (isIdCh c)
              Nothing -> true
          in if beforeOk && afterOk then true else go (pos + 1)
      | otherwise = go (pos + 1)
  in if nLen == 0 then false else go 0

hasGenericParam :: GoType -> Boolean
hasGenericParam = case _ of
  TypeGenericParam _ -> true
  TypeRecord fields -> Array.any (hasGenericParam <<< snd) fields
  TypeStructPointer { typeArgs } -> Array.any hasGenericParam typeArgs
  TypePointer inner -> hasGenericParam inner
  TypeNativeArray inner -> hasGenericParam inner
  TypeFunc args ret -> hasGenericParam ret || Array.any hasGenericParam args
  TypeResults results -> Array.any hasGenericParam results
  TypeStructValue _ fields -> Array.any hasGenericParam fields
  _ -> false

localCalleeName :: String -> GoExpr -> Maybe String
localCalleeName modNameStr = case _ of
  GoVar name -> Just name
  GoRef (LocalReference name) -> Just name
  GoRef (SymbolReference sym) | sym.owner == "generated/" <> modNameStr -> Just sym.name
  _ -> Nothing

makeIaCallee :: GoExpr -> GoExpr
makeIaCallee = case _ of
  GoVar name -> GoVar (name <> "___ia")
  GoRef (LocalReference name) -> GoRef (LocalReference (name <> "___ia"))
  GoRef (SymbolReference sym) -> GoRef (SymbolReference (sym { name = sym.name <> "___ia" }))
  other -> other

isScalarType :: GoType -> Boolean
isScalarType = case _ of
  TypeInt64 -> true
  TypeFloat64 -> true
  TypeBool -> true
  TypeString -> true
  TypeUint32 -> true
  _ -> false

-- Check whether a `GoExpr` is a provably scalar-boxed `gopurs_runtime.Value`
-- (cannot carry any pointer into the interpreter arena).
isScalarBoxedArg :: GoExpr -> Boolean
isScalarBoxedArg = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) _ ->
    fn == "Int" || fn == "Float" || fn == "Bool" || fn == "Str" || fn == "StrValue"
  GoRaw r ->
    let t = String.trim r.text
    in t == "gopurs_runtime.Value{}"
  _ -> false

isSameModuleCtorTypeStr :: String -> String -> Boolean
isSameModuleCtorTypeStr modNameStr tyStr =
  let
    prefix = "Constructor_" <> modNameStr <> "_"
    -- Every `Constructor_` identifier in `tyStr` must belong to `modNameStr`,
    -- and no external package qualifier (other than `gopurs_runtime.Value`) may appear.
    cleaned = String.replaceAll (Pattern "gopurs_runtime.Value") (Replacement "") tyStr
    checkCtors pos = case String.indexOf (Pattern "Constructor_") (CU.drop pos cleaned) of
      Nothing -> true
      Just rel ->
        let start = pos + rel
        in String.indexOf (Pattern prefix) (CU.drop start cleaned) == Just 0
          && checkCtors (start + 12)
  in
    not (String.contains (Pattern ".") cleaned)
      && checkCtors 0

parsePackAllocRaw :: String -> GoCode -> Maybe { varName :: String, structTyStr :: String }
parsePackAllocRaw modNameStr r = do
  let t = String.trim r.text
  eqIdx <- String.indexOf (Pattern " := new(") t
  let
    varName = String.take eqIdx t
    rest = String.drop (eqIdx + 8) t
  inner <- String.stripSuffix (Pattern ")") rest
  if String.indexOf (Pattern "__adt_pack_") varName == Just 0
    && String.indexOf (Pattern "struct{ ") inner == Just 0
    && isSameModuleCtorTypeStr modNameStr inner then
      Just { varName, structTyStr: inner }
  else Nothing

isConstAdtGetterCall :: String -> GoExpr -> Boolean
isConstAdtGetterCall modNameStr = case _ of
  GoCall fn [] -> case localCalleeName modNameStr fn of
    Just name ->
      String.indexOf (Pattern ("Get_" <> modNameStr <> "___const_adt_")) name == Just 0
    Nothing -> false
  _ -> false

--------------------------------------------------------------------------------
-- Step 1: Lift closed 1-arg ADT-constructing `gopurs_runtime.Func` literals
-- into named top-level `IaUfn_<mod>_<id>` functions so `FuncPtr` can match them.
--------------------------------------------------------------------------------

type UfnLiftState =
  { nextId :: Int
  , ufnDecls :: Array GoDecl
  , ufnNames :: Set String
  , dedup :: Array { argName :: String, retExpr :: GoExpr, sym :: GoSymbol }
  }

liftClosedUnaryFuncs :: String -> Array GoDecl -> { decls :: Array GoDecl, ufnNames :: Set String }
liftClosedUnaryFuncs modNameStr decls =
  let
    step acc d = case d of
      GoCachedValue b ->
        let r = liftExpr acc.st b.expression
        in { st: r.st, out: Array.snoc acc.out (GoCachedValue (b { expression = r.expr })) }
      GoFunctionDecl fn ->
        let r = liftExpr acc.st fn.body
        in { st: r.st, out: Array.snoc acc.out (GoFunctionDecl (fn { body = r.expr })) }
      other ->
        acc { out = Array.snoc acc.out other }

    res = foldl step { st: { nextId: 0, ufnDecls: [], ufnNames: Set.empty, dedup: [] }, out: [] } decls
  in
    { decls: res.out <> res.st.ufnDecls
    , ufnNames: res.st.ufnNames
    }
  where
  liftExpr st = case _ of
    GoCall fn@(GoSelector (GoVar "gopurs_runtime") "Func") [ bodyFn ]
      | Just { argName, retExpr } <- matchClosedUnaryAdtFunc bodyFn ->
          case Array.find (\e -> e.argName == argName && e.retExpr == retExpr) st.dedup of
            Just existing ->
              { st, expr: GoCall fn [ GoRef (SymbolReference existing.sym) ] }
            Nothing ->
              let
                ufnName = "IaUfn_" <> modNameStr <> "_" <> show st.nextId
                ufnSym = generated modNameStr ufnName
                ufnDecl = GoFunctionDecl
                  { name: ufnSym
                  , params: [ Tuple argName TypeValue ]
                  , result: TypeValue
                  , body: GoBlock [ GoReturn retExpr ]
                  }
                st' =
                  { nextId: st.nextId + 1
                  , ufnDecls: Array.snoc st.ufnDecls ufnDecl
                  , ufnNames: Set.insert ufnName st.ufnNames
                  , dedup: Array.snoc st.dedup { argName, retExpr, sym: ufnSym }
                  }
              in { st: st', expr: GoCall fn [ GoRef (SymbolReference ufnSym) ] }
    GoBoxStructPointer h e ->
      let r = liftExpr st e
      in { st: r.st, expr: GoBoxStructPointer h r.expr }
    GoConstructor tag sym tys args ->
      let r = liftList st args
      in { st: r.st, expr: GoConstructor tag sym tys r.xs }
    GoCall fn args ->
      let
        rf = liftExpr st fn
        ra = liftList rf.st args
      in { st: ra.st, expr: GoCall rf.expr ra.xs }
    GoBlock ss ->
      let r = liftList st ss
      in { st: r.st, expr: GoBlock r.xs }
    GoReturn e ->
      let r = liftExpr st e
      in { st: r.st, expr: GoReturn r.expr }
    GoAssign v e ->
      let r = liftExpr st e
      in { st: r.st, expr: GoAssign v r.expr }
    GoMutate v e ->
      let r = liftExpr st e
      in { st: r.st, expr: GoMutate v r.expr }
    GoIfElse c y n ->
      let
        rc = liftExpr st c
        ry = liftList rc.st y
        rn = liftList ry.st n
      in { st: rn.st, expr: GoIfElse rc.expr ry.xs rn.xs }
    GoFor lbl ss ->
      let r = liftList st ss
      in { st: r.st, expr: GoFor lbl r.xs }
    GoForRange hdr ss ->
      let r = liftList st ss
      in { st: r.st, expr: GoForRange hdr r.xs }
    GoFuncBlock ps ss ty ->
      let r = liftList st ss
      in { st: r.st, expr: GoFuncBlock ps r.xs ty }
    GoFuncLit ps ss e ty ->
      let
        rs = liftList st ss
        re = liftExpr rs.st e
      in { st: re.st, expr: GoFuncLit ps rs.xs re.expr ty }
    GoIIFE v e b ->
      let
        re = liftExpr st e
        rb = liftExpr re.st b
      in { st: rb.st, expr: GoIIFE v re.expr rb.expr }
    other -> { st, expr: other }

  liftList st arr = foldl
    (\acc x ->
      let r = liftExpr acc.st x
      in { st: r.st, xs: Array.snoc acc.xs r.expr })
    { st, xs: [] }
    arr

  matchClosedUnaryAdtFunc = case _ of
    GoFuncBlock [ Tuple argName TypeValue ] [ GoReturn retExpr ] TypeValue
      | isSimpleClosedAdtBody argName retExpr -> Just { argName, retExpr }
    GoFuncLit [ Tuple argName TypeValue ] [] retExpr TypeValue
      | isSimpleClosedAdtBody argName retExpr -> Just { argName, retExpr }
    _ -> Nothing

  -- Closed 1-arg ADT constructor returning a single same-module concrete ADT
  -- whose fields only reference `argName` or pure scalar/const expressions.
  isSimpleClosedAdtBody argName = case _ of
    GoBoxStructPointer _ (GoConstructor _ sym typeArgs args)
      | sym.owner == "generated/" <> modNameStr
      , not (Array.null args)
      , not (Array.any hasGenericParam typeArgs)
      , isSameModuleCtorTypeStr modNameStr (structTypeName sym.name typeArgs) ->
          Array.all (isClosedArgExpr argName) args
    _ -> false

  isClosedArgExpr argName = case _ of
    GoVar v -> v == argName
    GoInt _ -> true
    GoString _ -> true
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) [ a ] ->
      (fn == "Int" || fn == "Float" || fn == "Bool" || fn == "Str") && isClosedArgExpr argName a
    _ -> false

--------------------------------------------------------------------------------
-- Step 2: Analyze non-recursive arena-safe ADT producer functions
--------------------------------------------------------------------------------

classifyProducer :: String -> Set String -> FnRec -> Maybe ProducerKind
classifyProducer modNameStr ufnNames fn
  | fn.result /= TypeValue = Nothing
  | Array.any (hasGenericParam <<< snd) fn.params = Nothing
  | Set.member fn.name.name ufnNames =
      case fn.params of
        [ Tuple _ TypeValue ] -> Just UfnKind
        _ -> Nothing
  | String.indexOf (Pattern ("Cap1_" <> modNameStr <> "_")) fn.name.name == Just 0 =
      case fn.params of
        [ Tuple _ TypeInt64, Tuple _ TypeValue ] -> Just Cap1Kind
        _ -> Nothing
  | String.indexOf (Pattern ("Cap2P_" <> modNameStr <> "_")) fn.name.name == Just 0 =
      case fn.params of
        [ Tuple _ TypeInt64, Tuple _ TypeValue ] -> Just Cap2PKind
        _ -> Nothing
  | String.indexOf (Pattern ("Cap2_" <> modNameStr <> "_")) fn.name.name == Just 0 =
      case fn.params of
        [ Tuple _ TypeInt64, Tuple _ TypeInt64, Tuple _ TypeValue ] -> Just HelperKind
        _ -> Nothing
  | String.indexOf (Pattern ("Call_" <> modNameStr <> "_")) fn.name.name == Just 0
  , not (String.contains (Pattern "___ia") fn.name.name)
  , Array.all (isScalarType <<< snd) fn.params =
      Just HelperKind
  | otherwise = Nothing

-- Verify a candidate producer function body is arena-safe given the set of
-- already-verified arena-safe callees (bottom-up DAG, guaranteeing non-recursion).
-- Returns `Just allocCount` (number of arena allocation sites, direct or transitive)
-- if safe, or `Nothing` if unsafe.
verifyProducerBody :: String -> Set String -> Set String -> FnRec -> Maybe Int
verifyProducerBody modNameStr verifiedCallees ufnNames fn =
  let
    paramSet = Set.fromFoldable (map fst fn.params)
    -- Only check non-looping pure bodies (no GoFor / GoForRange)
    res = checkExpr false Set.empty paramSet fn.body
  in
    if res.ok && res.allocs > 0 then Just res.allocs else Nothing
  where
  -- Check that a field expression placed into an arena-allocated ADT cannot
  -- hold a pointer into the arena (other than sibling pack pointers `&__adt_pack_N.Fk`)
  -- and does not create closures capturing arena pointers.
  isSafeNonArenaField packVars expr = case expr of
    GoVar _ -> true
    GoInt _ -> true
    GoString _ -> true
    GoSelector o _ -> isSafeNonArenaField packVars o
    GoStructAccess o _ -> isSafeNonArenaField packVars o
    GoRecordAccess o _ -> isSafeNonArenaField packVars o
    GoRecordFieldAccess o _ -> isSafeNonArenaField packVars o
    GoBinOp _ l r -> isSafeNonArenaField packVars l && isSafeNonArenaField packVars r
    GoPrefixOp _ e -> isSafeNonArenaField packVars e
    GoCall (GoSelector (GoVar "gopurs_runtime") rfn) args
      | rfn == "FuncCapInt" || rfn == "FuncCapInt2" ->
          Array.all (isSafeScalarOrFnArg packVars) args
      | rfn == "Func" ->
          case args of
            [ GoRef (SymbolReference sym) ] -> Set.member sym.name ufnNames
            _ -> false
      | rfn == "Int" || rfn == "Float" || rfn == "Bool" || rfn == "Str"
        || rfn == "IntAdd" || rfn == "IntSub" || rfn == "IntMul" || rfn == "IntMulSlow"
        || rfn == "IntModPos64" || rfn == "IntModPos32" || rfn == "IntMod" || rfn == "IntDiv"
        || rfn == "IntNegate" || rfn == "IntBitAnd" || rfn == "IntBitOr" || rfn == "IntBitXor"
        || rfn == "IntShl" || rfn == "IntShr" || rfn == "IntZshr" ->
          Array.all (isSafeNonArenaField packVars) args
      | otherwise -> false
    GoCall (GoVar gfn) args
      | gfn == "int64" || gfn == "int32" || gfn == "uint64" || gfn == "uint32"
        || gfn == "float64" || gfn == "min" || gfn == "max" ->
          Array.all (isSafeNonArenaField packVars) args
    GoCall (GoFuncBlock ps ss _) args ->
      -- Guarded int mul IIFE `func(guardedLeft, guardedRight int64) int64 { ... }(x, 3)`
      Array.all (isScalarType <<< snd) ps
        && Array.all (isSafeNonArenaField packVars) args
        && Array.all (isSafePureScalarStmt) ss
    GoCall fnExpr [] | isConstAdtGetterCall modNameStr (GoCall fnExpr []) -> true
    GoBoxStructPointer _ (GoRaw r) ->
      -- Internal child pointer inside the same coalesced pack: `&__adt_pack_N.Fk`
      isPackFieldAddr packVars r.text
    GoRaw r ->
      let t = String.trim r.text
      in isPackFieldAddr packVars t || t == "gopurs_runtime.Value{}"
    _ -> false

  isSafeScalarOrFnArg packVars = case _ of
    GoRef (SymbolReference _) -> true
    GoRef (LocalReference _) -> true
    other -> isSafeNonArenaField packVars other

  isSafePureScalarStmt = case _ of
    GoIfElse c y n -> isSafePureScalarExpr c && Array.all isSafePureScalarStmt y && Array.all isSafePureScalarStmt n
    GoReturn e -> isSafePureScalarExpr e
    GoAssign _ e -> isSafePureScalarExpr e
    GoMutate "_" e -> isSafePureScalarExpr e
    GoBlock ss -> Array.all isSafePureScalarStmt ss
    _ -> false

  isSafePureScalarExpr = case _ of
    GoVar _ -> true
    GoInt _ -> true
    GoBinOp _ l r -> isSafePureScalarExpr l && isSafePureScalarExpr r
    GoPrefixOp _ e -> isSafePureScalarExpr e
    GoCall (GoVar fnName) args ->
      (fnName == "int64" || fnName == "int32" || fnName == "uint64" || fnName == "uint32")
        && Array.all isSafePureScalarExpr args
    GoCall (GoSelector (GoVar "gopurs_runtime") fnName) args ->
      Array.elem fnName [ "IntAdd", "IntSub", "IntMul", "IntMulSlow", "IntModPos64", "IntModPos32", "IntMod", "IntDiv", "IntNegate", "IntBitAnd", "IntBitOr", "IntBitXor", "IntShl", "IntShr", "IntZshr" ]
        && Array.all isSafePureScalarExpr args
    _ -> false

  isPackFieldAddr packVars text =
    let t = String.trim text
    in case String.stripPrefix (Pattern "&") t of
      Just rest -> case String.indexOf (Pattern ".F") rest of
        Just dotIdx -> Set.member (String.take dotIdx rest) packVars
        Nothing -> false
      Nothing -> false

  isPackFieldMut packVars lhs =
    case String.indexOf (Pattern ".F") lhs of
      Just dotIdx -> Set.member (String.take dotIdx lhs) packVars
      Nothing -> false

  checkStmts :: Boolean -> Set String -> Set String -> Array GoExpr -> { ok :: Boolean, allocs :: Int, packVars :: Set String }
  checkStmts inRet packVars0 locals stmts = foldl step { ok: true, allocs: 0, packVars: packVars0 } stmts
    where
    step acc s
      | not acc.ok = acc
      | otherwise = case s of
          GoRaw r -> case parsePackAllocRaw modNameStr r of
            Just p ->
              { ok: true, allocs: acc.allocs + 1, packVars: Set.insert p.varName acc.packVars }
            Nothing ->
              let t = String.trim r.text
              in
                if t == "{" || t == "}"
                  || String.indexOf (Pattern "_ = ") t == Just 0
                  || String.indexOf (Pattern "__adt_pack_") t == Just 0 && String.contains (Pattern ".Rc = ") t then
                    acc
                else acc { ok = false }
          _ ->
            let r = checkExpr inRet acc.packVars locals s
            in { ok: r.ok, allocs: acc.allocs + r.allocs, packVars: acc.packVars }

  checkExpr :: Boolean -> Set String -> Set String -> GoExpr -> { ok :: Boolean, allocs :: Int }
  checkExpr _ packVars locals = case _ of
    GoBlock ss ->
      let r = checkStmts false packVars locals ss
      in { ok: r.ok, allocs: r.allocs }
    GoIfElse c y n ->
      let
        rc = isSafeNonArenaField packVars c
        ry = checkStmts false packVars locals y
        rn = checkStmts false packVars locals n
      in { ok: rc && ry.ok && rn.ok, allocs: ry.allocs + rn.allocs }
    GoAssign _ rhs ->
      if isSafeNonArenaField packVars rhs then { ok: true, allocs: 0 }
      else { ok: false, allocs: 0 }
    GoMutate "_" _ ->
      { ok: true, allocs: 0 }
    GoMutate lhs rhs
      | isPackFieldMut packVars lhs ->
          { ok: isSafeNonArenaField packVars rhs, allocs: 0 }
      | otherwise ->
          { ok: false, allocs: 0 }
    GoReturn rhs -> checkReturnExpr packVars rhs
    GoRaw r ->
      let t = String.trim r.text
      in { ok: t == "{" || t == "}" || String.indexOf (Pattern "_ = ") t == Just 0, allocs: 0 }
    _ -> { ok: false, allocs: 0 }

  checkReturnExpr packVars = case _ of
    GoBoxStructPointer _ (GoRaw r) | isPackFieldAddr packVars r.text ->
      { ok: true, allocs: 0 }
    GoBoxStructPointer _ (GoConstructor _ sym typeArgs args)
      | sym.owner == "generated/" <> modNameStr
      , not (Array.null args)
      , not (Array.any hasGenericParam typeArgs)
      , isSameModuleCtorTypeStr modNameStr (structTypeName sym.name typeArgs)
      , Array.all (isSafeNonArenaField packVars) args ->
          { ok: true, allocs: 1 }
    GoCall fnExpr args | Just callee <- localCalleeName modNameStr fnExpr ->
      if Set.member callee verifiedCallees && Array.all (isSafeNonArenaField packVars) args then
        { ok: true, allocs: 1 }
      else { ok: false, allocs: 0 }
    GoCall fnExpr [] | isConstAdtGetterCall modNameStr (GoCall fnExpr []) ->
      { ok: true, allocs: 0 }
    _ -> { ok: false, allocs: 0 }

-- Bottom-up DAG fixpoint of arena-safe producer functions.
discoverProducers :: String -> Set String -> Map String FnRec -> Map String ProducerInfo
discoverProducers modNameStr ufnNames fnMap = go Map.empty
  where
  candidates :: Array (Tuple String { fn :: FnRec, kind :: ProducerKind })
  candidates = Array.mapMaybe
    (\(Tuple name fn) -> map (\kind -> Tuple name { fn, kind }) (classifyProducer modNameStr ufnNames fn))
    (Map.toUnfoldable fnMap :: Array (Tuple String FnRec))

  go cur =
    let
      verifiedSet = Map.keys cur
      next = foldl
        (\acc (Tuple name cand) ->
          if Map.member name acc then acc
          else case verifyProducerBody modNameStr verifiedSet ufnNames cand.fn of
            Just allocCount ->
              Map.insert name { fn: cand.fn, kind: cand.kind, allocCount } acc
            Nothing -> acc)
        cur
        candidates
    in if Map.size next == Map.size cur then cur else go next

--------------------------------------------------------------------------------
-- Step 3: Synthesize `F___ia(..., __ia *IaArena_<mod>_0)` and arena struct slots
--------------------------------------------------------------------------------

synthesizeIaDecls
  :: String
  -> String
  -> Map String ProducerInfo
  -> Set String
  -> { arenaFields :: Array (Tuple String GoType), iaDecls :: Array GoDecl }
synthesizeIaDecls modNameStr arenaTypeName producers targetNames =
  let
    -- Transitive closure of producer functions reachable from `targetNames`
    allNeeded = closeCallees targetNames
    initSt = { nextSlot: 0, slots: [] }
    res = foldl
      (\acc fnName -> case Map.lookup fnName producers of
        Nothing -> acc
        Just info ->
          let
            r = rewriteProducerBody modNameStr producers acc.st info.fn.body
            iaDecl = GoFunctionDecl
              { name: info.fn.name { name = info.fn.name.name <> "___ia" }
              , params: Array.snoc info.fn.params (Tuple "__ia" (TypePointer (TypeNamed (generated modNameStr arenaTypeName))))
              , result: TypeValue
              , body: r.expr
              }
          in { st: r.st, decls: Array.snoc acc.decls iaDecl })
      { st: initSt, decls: [] }
      (Array.fromFoldable allNeeded)
    arenaFields = map (\s -> Tuple s.fieldName (TypeInterface s.typeStr)) res.st.slots
  in
    { arenaFields, iaDecls: res.decls }
  where
  closeCallees cur =
    let
      added = foldl
        (\s name -> case Map.lookup name producers of
          Just info -> Set.union s (collectProducerCallees modNameStr producers info.fn.body)
          Nothing -> s)
        cur
        (Array.fromFoldable cur)
    in if Set.size added == Set.size cur then cur else closeCallees added

collectProducerCallees :: String -> Map String ProducerInfo -> GoExpr -> Set String
collectProducerCallees modNameStr producers = go
  where
  go = case _ of
    GoBlock ss -> foldl (\a s -> Set.union a (go s)) Set.empty ss
    GoIfElse _ y n ->
      Set.union
        (foldl (\a s -> Set.union a (go s)) Set.empty y)
        (foldl (\a s -> Set.union a (go s)) Set.empty n)
    GoReturn rhs -> go rhs
    GoCall fn args ->
      let
        fromFn = case localCalleeName modNameStr fn of
          Just callee | Map.member callee producers -> Set.singleton callee
          _ -> Set.empty
      in foldl (\a x -> Set.union a (go x)) fromFn args
    _ -> Set.empty

rewriteProducerBody
  :: String
  -> Map String ProducerInfo
  -> AllocState
  -> GoExpr
  -> { st :: AllocState, expr :: GoExpr }
rewriteProducerBody modNameStr producers st0 = go st0
  where
  allocSlot st tyStr =
    let
      fieldName = "S" <> show st.nextSlot
      st' = { nextSlot: st.nextSlot + 1, slots: Array.snoc st.slots { fieldName, typeStr: tyStr } }
    in { st: st', fieldName }

  goStmts st arr = foldl
    (\acc s ->
      let r = goStmt acc.st s
      in { st: r.st, stmts: acc.stmts <> r.stmts })
    { st, stmts: [] }
    arr

  goStmt st = case _ of
    GoRaw r | Just p <- parsePackAllocRaw modNameStr r ->
      let a = allocSlot st p.structTyStr
      in { st: a.st, stmts: [ rawGo (p.varName <> " := &__ia." <> a.fieldName) ] }
    GoReturn (GoBoxStructPointer hash (GoConstructor tag sym typeArgs args))
      | sym.owner == "generated/" <> modNameStr
      , not (Array.null args)
      , not (Array.any hasGenericParam typeArgs) ->
          let
            tyStr = structTypeName sym.name typeArgs
            a = allocSlot st tyStr
            rcStmt = if tag == "" then [] else [ rawGo ("__ia." <> a.fieldName <> ".Rc = 1") ]
            fieldStmts = Array.mapWithIndex
              (\j argExpr -> GoMutate ("__ia." <> a.fieldName <> ".V" <> show j) argExpr)
              args
            retStmt = GoReturn (GoBoxStructPointer hash (rawGo ("&__ia." <> a.fieldName)))
          in { st: a.st, stmts: rcStmt <> fieldStmts <> [ retStmt ] }
    GoReturn (GoCall fn args) | Just callee <- localCalleeName modNameStr fn, Map.member callee producers ->
      { st, stmts: [ GoReturn (GoCall (makeIaCallee fn) (Array.snoc args (GoVar "__ia"))) ] }
    GoBlock ss ->
      let r = goStmts st ss
      in { st: r.st, stmts: [ GoBlock r.stmts ] }
    GoIfElse c y n ->
      let
        ry = goStmts st y
        rn = goStmts ry.st n
      in { st: rn.st, stmts: [ GoIfElse c ry.stmts rn.stmts ] }
    other -> { st, stmts: [ other ] }

  go st = case _ of
    GoBlock ss ->
      let r = goStmts st ss
      in { st: r.st, expr: GoBlock r.stmts }
    other ->
      let r = goStmt st other
      in case r.stmts of
        [ single ] -> { st: r.st, expr: single }
        many -> { st: r.st, expr: GoBlock many }

--------------------------------------------------------------------------------
-- Step 4: Detect non-escaping interpreter `GoFor` loops & rewrite `Apply`
--------------------------------------------------------------------------------

type LoopPlan =
  { progLoop :: String
  , progIter :: String
  , stkVar :: Maybe String
  }

-- Find a non-escaping `TypeValue` state variable `prog_loop` in a `GoFor` loop
-- inside a scalar-returning function, where:
--   - `prog_loop` is updated at least once via `prog_loop = gopurs_runtime.Apply(k, scalarArg)`
--   - `prog` / `prog_loop` never escapes (only tag checks, constructor field reads,
--     loop self-updates, scalar extractions, or pushes to a closure-only `[]Value` stack).
analyzeInterpreterLoop :: GoType -> Array GoExpr -> Array GoExpr -> Maybe LoopPlan
analyzeInterpreterLoop fnRet preStmts loopStmts = do
  if not (isScalarType fnRet) then Nothing
  else do
    -- Find `var <progLoop> gopurs_runtime.Value = ...` in preStmts
    let
      valLoopVars = Array.mapMaybe parseValueLoopVarDecl preStmts
      -- Optional overlay/closure stack `var __ov_buf_X [N]gopurs_runtime.Value; __ov_X := __ov_buf_X[:0]`
      ovStacks = Set.fromFoldable (Array.mapMaybe parseOverlayStackVar preStmts)
    -- Only allow at most 1 non-scalar loop variable (plus optional closure-only stack)
    case valLoopVars of
      [ progLoop ] -> do
        -- Check paired iter var `var <progIter> gopurs_runtime.Value = <progLoop>` at top of loopStmts
        progIter <- Array.findMap (parseIterVarDecl progLoop) loopStmts
        -- Collect any other `var <x> ...` in preStmts: must be scalar, dead pointer, or ovStack
        let
          preOk = Array.all (isAllowedPreStmt progLoop ovStacks) preStmts
          -- Find if there is a single closure-only stack var referenced
          mbStk = case Array.fromFoldable ovStacks of
            [ s ] -> Just s
            [] -> Nothing
            _ -> Nothing
        if not preOk then Nothing
        else if Set.size ovStacks > 1 then Nothing
        else if not (hasEligibleApplySite progLoop loopStmts) then Nothing
        else if not (verifyLoopNoEscape progLoop progIter mbStk loopStmts) then Nothing
        else Just { progLoop, progIter, stkVar: mbStk }
      _ -> Nothing

parseValueLoopVarDecl :: GoExpr -> Maybe String
parseValueLoopVarDecl = case _ of
  GoRaw r -> do
    let t = String.trim r.text
    rest <- String.stripPrefix (Pattern "var ") t
    idx <- String.indexOf (Pattern " gopurs_runtime.Value = ") rest
    let v = String.take idx rest
    if isSimpleIdent v && String.stripSuffix (Pattern "_loop") v /= Nothing then Just v
    else Nothing
  GoMutate lhs _ -> do
    let t = String.trim lhs
    rest <- String.stripPrefix (Pattern "var ") t
    v <- String.stripSuffix (Pattern " gopurs_runtime.Value") rest
    if isSimpleIdent v && String.stripSuffix (Pattern "_loop") v /= Nothing then Just v
    else Nothing
  _ -> Nothing

parseOverlayStackVar :: GoExpr -> Maybe String
parseOverlayStackVar = case _ of
  GoRaw r -> do
    let t = String.trim r.text
    idx <- String.indexOf (Pattern " := __ov_buf_") t
    let v = String.take idx t
    if isSimpleIdent v then Just v else Nothing
  GoAssign v (GoRaw r) ->
    if isSimpleIdent v && String.indexOf (Pattern "__ov_buf_") (String.trim r.text) == Just 0 then Just v
    else Nothing
  _ -> Nothing

parseIterVarDecl :: String -> GoExpr -> Maybe String
parseIterVarDecl loopVar = case _ of
  GoRaw r -> do
    let t = String.trim r.text
    rest <- String.stripPrefix (Pattern "var ") t
    suffix <- String.stripSuffix (Pattern (" gopurs_runtime.Value = " <> loopVar)) rest
    if isSimpleIdent suffix then Just suffix else Nothing
  _ -> Nothing

isAllowedPreStmt :: String -> Set String -> GoExpr -> Boolean
isAllowedPreStmt progLoop ovStacks = case _ of
  GoRaw r ->
    let t = String.trim r.text
    in
      if t == "{" || t == "" then true
      else if String.indexOf (Pattern ("var " <> progLoop <> " ")) t == Just 0 then true
      else if String.indexOf (Pattern "_ = ") t == Just 0 then true
      else if String.indexOf (Pattern "var __ov_buf_") t == Just 0 then true
      else if String.contains (Pattern " := __ov_buf_") t then true
      else if String.indexOf (Pattern "var ") t == Just 0 then
        -- Scalar loop var or nil-initialized dead pointer from OwnedListLoops
        String.contains (Pattern " int64 = ") t
          || String.contains (Pattern " float64 = ") t
          || String.contains (Pattern " bool = ") t
          || String.contains (Pattern " string = ") t
          || String.contains (Pattern " uint32 = ") t
          || String.contains (Pattern ")(nil)") t
      else false
  GoAssign v _ -> Set.member v ovStacks || isSimpleIdent v
  GoMutate "_" _ -> true
  GoMutate lhs rhs ->
    let t = String.trim lhs
    in
      t == ("var " <> progLoop <> " gopurs_runtime.Value")
        || (String.indexOf (Pattern "var ") t == Just 0 &&
              ( String.stripSuffix (Pattern " int64") t /= Nothing
                  || String.stripSuffix (Pattern " float64") t /= Nothing
                  || String.stripSuffix (Pattern " bool") t /= Nothing
                  || String.stripSuffix (Pattern " string") t /= Nothing
                  || String.stripSuffix (Pattern " uint32") t /= Nothing
                  || case rhs of
                       GoRaw rr -> String.contains (Pattern ")(nil)") rr.text
                       _ -> false
              ))
  _ -> false

hasEligibleApplySite :: String -> Array GoExpr -> Boolean
hasEligibleApplySite progLoop = Array.any check
  where
  check = case _ of
    GoMutate lhs (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ _, argExpr ])
      | lhs == progLoop && isScalarBoxedArg argExpr -> true
    GoBlock ss -> Array.any check ss
    GoIfElse _ y n -> Array.any check y || Array.any check n
    _ -> false

-- Soundness verifier:
--   1. `progLoop` is ONLY read in `var <progIter> gopurs_runtime.Value = <progLoop>` and `_ = <progLoop>`
--      and ONLY written via `progLoop = <field-of-progIter | Apply(k, scalarArg)>`.
--   2. `progIter` (and any tag-switch temp `__t_sw_*` / `__t_tag_*` extracted from `progIter`)
--      NEVER escapes: only tag checks, constructor field reads, scalar extractions,
--      or `Apply` callee/scalar-arg uses.
--   3. If `mbStk` (`__ov_stk`) is present, its elements are ONLY popped as callee (arg 0)
--      of `gopurs_runtime.Apply(stk[len(stk)-1], scalarArg)` (never assigned to `progLoop`,
--      never returned, never stored elsewhere).
verifyLoopNoEscape :: String -> String -> Maybe String -> Array GoExpr -> Boolean
verifyLoopNoEscape progLoop progIter mbStk stmts =
  let
    -- Collect any tag-switch temp variables (`var __t_sw_... = (*Constructor_...)(progIter.UnsafePtr).V...`)
    tagTemps = collectTagTemps progIter stmts
    tracked = Set.insert progIter tagTemps
  in
    Array.all (verifyStmt tracked) stmts
  where
  collectTagTemps baseVar arr = foldl step Set.empty arr
    where
    step acc = case _ of
      GoRaw r -> case parseTagTempDecl baseVar r.text of
        Just tmp -> Set.insert tmp acc
        Nothing -> acc
      GoBlock ss -> Set.union acc (collectTagTemps baseVar ss)
      GoIfElse _ y n -> Set.union acc (Set.union (collectTagTemps baseVar y) (collectTagTemps baseVar n))
      _ -> acc

  parseTagTempDecl baseVar text = do
    let t = String.trim text
    rest <- String.stripPrefix (Pattern "var ") t
    idx <- String.indexOf (Pattern " gopurs_runtime.Value = ") rest
    let
      v = String.take idx rest
      rhs = String.drop (idx + 24) rest
    if (String.indexOf (Pattern "__t_sw_") v == Just 0 || String.indexOf (Pattern "__t_tag_") v == Just 0)
      && isSimpleIdent v
      && String.contains (Pattern ("(" <> baseVar <> ".UnsafePtr)")) rhs then
        Just v
    else Nothing

  isTracked tracked v = Set.member v tracked

  -- Every mention of `progLoop` or any tracked var in `GoRaw` must be a safe tag check,
  -- switch header, blank discard, iter decl, or stack append/pop/len.
  rawIsSafe tracked text =
    let t = String.trim text
    in
      if t == ("var " <> progIter <> " gopurs_runtime.Value = " <> progLoop) then true
      else if t == ("_ = " <> progIter) || t == ("_ = " <> progLoop) then true
      else if isJust (parseTagTempDecl progIter t) then true
      else if containsIdent progLoop t then false
      else
        let
          mentionsTracked = Array.any (\v -> containsIdent v t) (Array.fromFoldable tracked)
          mentionsStk = case mbStk of
            Just s -> containsIdent s t
            Nothing -> false
        in
          if not mentionsTracked && not mentionsStk then true
          else if mentionsTracked && not mentionsStk then
            -- Tag test / switch header / blank discard on tracked var
            Array.any (\v ->
              t == ("if " <> v <> ".Type == 9 {")
                || t == ("switch " <> v <> ".IntVal {")
                || t == ("_ = " <> v)
                || String.contains (Pattern (v <> ".Type == 9 && " <> v <> ".IntVal == ")) t)
              (Array.fromFoldable tracked)
          else case mbStk of
            Just stk ->
              -- Allowed stack raw forms:
              --   `(len(stk) == 0)` / `(len(stk) != 0)`
              --   `stk = stk[:len(stk)-1]`
              --   `stk = append(stk, (*Constructor_...)(progIter.UnsafePtr).V...)`
              t == ("(len(" <> stk <> ") == 0)")
                || t == ("(len(" <> stk <> ") != 0)")
                || t == (stk <> " = " <> stk <> "[:len(" <> stk <> ")-1]")
                || (String.indexOf (Pattern (stk <> " = append(" <> stk <> ", ")) t == Just 0
                     && not (containsIdent progLoop t))
            Nothing -> false

  -- Check that `expr` never lets `progLoop`, `tracked`, or `mbStk` escape whole.
  exprIsSafe tracked = check
    where
    check = case _ of
      GoVar v ->
        v /= progLoop
          && not (isTracked tracked v)
          && Just v /= mbStk
      GoConstructorAccess (GoVar v) _ _ _ _ | isTracked tracked v -> true
      GoConstructorAccess inner _ _ _ _ -> check inner
      GoSelector (GoConstructorAccess (GoVar v) _ _ _ _) "IntVal" | isTracked tracked v -> true
      GoSelector (GoConstructorAccess (GoVar v) _ _ _ _) "FloatVal" | isTracked tracked v -> true
      GoSelector (GoConstructorAccess (GoVar v) _ _ _ _) "BoolVal" | isTracked tracked v -> true
      GoSelector (GoConstructorAccess (GoVar v) _ _ _ _) "StrVal" | isTracked tracked v -> true
      GoSelector (GoVar v) f | isTracked tracked v ->
        f == "Type" || f == "IntVal" || f == "FloatVal" || f == "BoolVal" || f == "StrVal"
      GoSelector o _ -> check o
      GoCall (GoVar "len") [ GoVar s ] | Just s == mbStk -> true
      GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ kArg, argExpr ] ->
        isSafeCalleeExpr tracked kArg && isScalarBoxedArg argExpr && check argExpr
      GoCall (GoSelector (GoVar "gopurs_runtime") rfn) args
        | Array.elem rfn [ "Int", "Float", "Bool", "Str", "IntAdd", "IntSub", "IntMul", "IntMulSlow", "IntModPos64", "IntModPos32", "IntMod", "IntDiv", "IntNegate", "IntBitAnd", "IntBitOr", "IntBitXor", "IntShl", "IntShr", "IntZshr" ] ->
            Array.all check args
        | otherwise -> false
      GoCall (GoVar gfn) args
        | Array.elem gfn [ "int64", "int32", "uint64", "uint32", "float64", "min", "max" ] ->
            Array.all check args
        | otherwise -> false
      GoCall (GoFuncBlock ps ss _) args ->
        Array.all (isScalarType <<< snd) ps
          && Array.all check args
          && Array.all (verifyStmt tracked) ss
      GoCall _ _ -> false
      GoBinOp _ l r -> check l && check r
      GoPrefixOp _ e -> check e
      GoStructAccess o _ -> check o
      GoRecordAccess o _ -> check o
      GoRecordFieldAccess o _ -> check o
      GoRaw r -> rawIsSafe tracked r.text
      GoInt _ -> true
      GoString _ -> true
      _ -> false

  isSafeCalleeExpr tracked = case _ of
    GoConstructorAccess (GoVar v) _ _ _ _ | isTracked tracked v -> true
    GoConstructorAccess (GoConstructorAccess (GoVar v) _ _ _ _) _ _ _ _ | isTracked tracked v -> true
    GoRaw r -> case mbStk of
      Just stk ->
        let t = String.trim r.text
        in t == (stk <> "[len(" <> stk <> ")-1]")
      Nothing -> false
    GoIndex (GoVar s) _ | Just s == mbStk -> true
    _ -> false

  verifyStmt tracked = case _ of
    GoBlock ss -> Array.all (verifyStmt tracked) ss
    GoIfElse c y n ->
      exprIsSafe tracked c && Array.all (verifyStmt tracked) y && Array.all (verifyStmt tracked) n
    GoMutate lhs rhs
      | lhs == progLoop ->
          case rhs of
            GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ kArg, argExpr ] ->
              isSafeCalleeExpr tracked kArg && isScalarBoxedArg argExpr && exprIsSafe tracked argExpr
            GoConstructorAccess (GoVar v) _ _ _ _ | isTracked tracked v -> true
            GoConstructorAccess (GoConstructorAccess (GoVar v) _ _ _ _) _ _ _ _ | isTracked tracked v -> true
            GoVar v | isTracked tracked v -> true
            _ -> false
      | Just lhs == mbStk ->
          case rhs of
            GoCall (GoVar "append") [ GoVar s, pushed ] | s == lhs ->
              isSafeCalleeExpr tracked pushed
            GoRaw r ->
              String.trim r.text == (lhs <> "[:len(" <> lhs <> ")-1]")
            _ -> false
      | lhs == "_" -> true
      | otherwise ->
          not (containsIdent progLoop lhs)
            && not (Array.any (\v -> containsIdent v lhs) (Array.fromFoldable tracked))
            && exprIsSafe tracked rhs
    GoAssign lhs rhs ->
      lhs /= progLoop && not (isTracked tracked lhs) && Just lhs /= mbStk && exprIsSafe tracked rhs
    GoReturn e ->
      exprIsSafe tracked e
    GoContinue _ -> true
    GoRaw r -> rawIsSafe tracked r.text
    _ -> false

--------------------------------------------------------------------------------
-- Step 5: Rewrite eligible interpreter loops
--------------------------------------------------------------------------------

type DispatchTargets =
  { capTargets :: Array { fn :: FnRec, ptrVar :: String }
  , ufnTargets :: Array { fn :: FnRec, ptrVar :: String }
  }

rewriteApplyInLoop
  :: String
  -> Maybe StepFold.LoopModel
  -> Map String FnRec
  -> Map String StepFold.StaticVal
  -> Map String String
  -> LoopPlan
  -> DispatchTargets
  -> Map String FnRec
  -> Array GoExpr
  -> { stmts :: Array GoExpr, count :: Int, usedCallees :: Set String }
rewriteApplyInLoop modNameStr mbModel fnMap constAdts arenaSlots plan targets iaFnMap stmts0 =
  case mbModel of
    Just model ->
      let
        r = StepFold.optimizeSwitchArms model goStmts emitApplyDispatchPop stmts0
      in { stmts: r.stmts, count: r.count, usedCallees: r.used }
    Nothing ->
      let r = goStmts 0 stmts0
      in { stmts: r.stmts, count: r.count, usedCallees: r.used }
  where
  emitApplyDispatchPop uid pt kExpr argExpr =
    emitApplyDispatch uid (Just pt) kExpr argExpr

  goStmts id0 arr = foldl
    (\acc s ->
      let r = goStmt acc.nextId s
      in { stmts: acc.stmts <> r.stmts, nextId: r.nextId, count: acc.count + r.count, used: Set.union acc.used r.used })
    { stmts: [], nextId: id0, count: 0, used: Set.empty }
    arr

  -- Inline small straight-line `___ia` companions directly into switch case arms
  -- (avoiding function-call overhead when Go declines to inline `Cap1_*___ia` /
  -- `Cap2_*___ia` due to guarded-mul IIFEs or multi-slot pack writes).
  -- Each Go switch `case` clause has its own lexical block, and `break` exits
  -- only the switch (verified: producers never contain `for` or `switch`).
  tryInlineIaArm :: String -> String -> String -> Array GoExpr -> Maybe (Array GoExpr)
  tryInlineIaArm kVar argVar fnName callArgs =
    inlineStep 0 (Set.fromFoldable [ plan.progLoop, "__ia", kVar, argVar ]) fnName callArgs
    where
    inlineStep :: Int -> Set String -> String -> Array GoExpr -> Maybe (Array GoExpr)
    inlineStep depth reserved name args
      | depth > 3 = Nothing
      | otherwise = do
          iaFn <- Map.lookup name iaFnMap
          userParams <- Array.init iaFn.params
          if Array.length userParams /= Array.length args then Nothing else pure unit
          let
            paramNames = Array.filter (_ /= "_") (map fst userParams)
            localNames = collectLocalVars iaFn.body
            allBound = Set.union (Set.fromFoldable paramNames) localNames
          if not (Set.isEmpty (Set.intersection allBound reserved)) then Nothing
          else if hasLoopOrSwitch iaFn.body then Nothing
          else
            let
              bindStmts = Array.concatMap
                (\(Tuple (Tuple p _) argExpr) ->
                  if p == "_" then [ GoMutate "_" argExpr ]
                  else [ GoAssign p argExpr, GoMutate "_" (GoVar p) ])
                (Array.zip userParams args)
              reserved' = Set.union reserved allBound
              bodyStmts = case iaFn.body of
                GoBlock ss -> ss
                other -> [ other ]
            in case bodyStmts of
              -- Single tail-call forwarding (e.g. Cap1_2___ia -> stepProgram___ia, Cap2P_0___ia -> Cap2_0___ia)
              [ GoReturn (GoCall callee calleeArgs) ]
                | Just rawCallee <- localCalleeName modNameStr callee
                , Just calleeBase <- String.stripSuffix (Pattern "___ia") rawCallee
                , Just (GoVar "__ia") <- Array.last calleeArgs
                , Just innerArgs <- Array.init calleeArgs ->
                    case inlineStep (depth + 1) reserved' calleeBase innerArgs of
                      Just inlined -> Just (bindStmts <> [ GoBlock inlined ])
                      Nothing -> Nothing
              _ -> do
                rewritten <- rewriteTopReturns false bodyStmts
                Just (bindStmts <> rewritten)

    -- Convert top-level/branch-level `return e` into `prog_loop = e; break`
    -- (never descending into GoFuncBlock / GoFuncLit IIFEs!).
    rewriteTopReturns :: Boolean -> Array GoExpr -> Maybe (Array GoExpr)
    rewriteTopReturns inBranch ss =
      let n = Array.length ss
      in Array.foldM
        (\acc (Tuple i stmt) ->
          let isLast = not inBranch && i == n - 1
          in case stmt of
            GoReturn (GoCall callee calleeArgs)
              | Just rawCallee <- localCalleeName modNameStr callee
              , Just _ <- String.stripSuffix (Pattern "___ia") rawCallee
              , Just (GoVar "__ia") <- Array.last calleeArgs ->
                  -- Non-trivial callee call inside multi-statement body: bail out to direct call
                  Nothing
            GoReturn e ->
              Just (acc <> [ GoMutate plan.progLoop e ] <> (if isLast then [] else [ rawGo "break" ]))
            GoBlock inner -> do
              r <- rewriteTopReturns inBranch inner
              Just (Array.snoc acc (GoBlock r))
            GoIfElse c y nArms -> do
              ry <- rewriteTopReturns true y
              rn <- rewriteTopReturns true nArms
              Just (Array.snoc acc (GoIfElse c ry rn))
            other -> Just (Array.snoc acc other))
        []
        (Array.mapWithIndex Tuple ss)

    collectLocalVars :: GoExpr -> Set String
    collectLocalVars = go Set.empty
      where
      go acc = case _ of
        GoAssign v e -> go (Set.insert v acc) e
        GoRaw r -> case parsePackAllocRaw modNameStr r of
          Just p -> Set.insert p.varName acc
          Nothing -> case String.stripPrefix (Pattern "var ") (String.trim r.text) of
            Just rest -> case Array.head (String.split (Pattern " ") (String.trim rest)) of
              Just v | isSimpleIdent v -> Set.insert v acc
              _ -> acc
            Nothing -> case String.indexOf (Pattern " := ") (String.trim r.text) of
              Just idx ->
                let v = String.trim (String.take idx (String.trim r.text))
                in if isSimpleIdent v then Set.insert v acc else acc
              Nothing -> acc
        GoBlock ss -> foldl go acc ss
        GoIfElse c y n -> foldl go (foldl go (go acc c) y) n
        GoReturn e -> go acc e
        GoMutate _ e -> go acc e
        _ -> acc

    hasLoopOrSwitch :: GoExpr -> Boolean
    hasLoopOrSwitch = case _ of
      GoFor _ _ -> true
      GoForRange _ _ -> true
      GoContinue _ -> true
      GoRaw r ->
        let t = String.trim r.text
        in String.indexOf (Pattern "switch ") t == Just 0
          || String.indexOf (Pattern "for ") t == Just 0
          || t == "for {"
      GoBlock ss -> Array.any hasLoopOrSwitch ss
      GoIfElse _ y n -> Array.any hasLoopOrSwitch y || Array.any hasLoopOrSwitch n
      _ -> false

  emitApplyDispatch uid mbPopTarget kExpr argExpr =
    let
      kVar = "__ia_k_" <> show uid
      argVar = "__ia_arg_" <> show uid
      fallbackStmt = GoMutate plan.progLoop
        (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar kVar, GoVar argVar ])

      buildCases isCap ts fid0 = foldl
        (\acc t ->
          let
            callArgs = if isCap then [ GoSelector (GoVar kVar) "IntVal", GoVar argVar ] else [ GoVar argVar ]
            folded = do
              model <- mbModel
              StepFold.tryFoldArm modNameStr model mbPopTarget fnMap constAdts arenaSlots t.fn.name.name callArgs acc.fid
          in case folded of
            Just fr ->
              acc
                { stmts = acc.stmts <> [ rawGo ("case " <> t.ptrVar <> ":") ] <> fr.stmts
                , fid = fr.nextId
                , hitPop = acc.hitPop || fr.hitPop
                }
            Nothing -> case tryInlineIaArm kVar argVar t.fn.name.name callArgs of
              Just inlinedStmts ->
                acc { stmts = acc.stmts <> [ rawGo ("case " <> t.ptrVar <> ":") ] <> inlinedStmts }
              Nothing ->
                let
                  callStmt = GoMutate plan.progLoop
                    (GoCall (GoRef (SymbolReference (t.fn.name { name = t.fn.name.name <> "___ia" })))
                      (callArgs <> [ GoPrefixOp "&" (GoVar "__ia") ]))
                in
                  { stmts: acc.stmts <> [ rawGo ("case " <> t.ptrVar <> ":"), callStmt ]
                  , used: Set.insert t.fn.name.name acc.used
                  , fid: acc.fid
                  , hitPop: acc.hitPop
                  })
        { stmts: [], used: Set.empty, fid: fid0, hitPop: false }
        ts

      capBuilt = buildCases true targets.capTargets (uid * 100)
      ufnBuilt = buildCases false targets.ufnTargets capBuilt.fid

      ufnBranch =
        if Array.null targets.ufnTargets then [ fallbackStmt ]
        else
          [ GoIfElse
              (GoBinOp "==" (GoSelector (GoVar kVar) "Type") (GoSelector (GoVar "gopurs_runtime") "TypeFunc"))
              ([ rawGo ("switch " <> kVar <> ".UnsafePtr {") ] <> ufnBuilt.stmts <> [ rawGo "default:", fallbackStmt, rawGo "}" ])
              [ fallbackStmt ]
          ]

      dispatchStmt =
        if Array.null targets.capTargets then
          case ufnBranch of
            [ single ] -> single
            many -> GoBlock many
        else
          GoIfElse
            (GoBinOp "==" (GoSelector (GoVar kVar) "Type") (GoSelector (GoVar "gopurs_runtime") "TypeFuncCapInt"))
            ([ rawGo ("switch " <> kVar <> ".UnsafePtr {") ] <> capBuilt.stmts <> [ rawGo "default:", fallbackStmt, rawGo "}" ])
            ufnBranch
    in
      { stmts:
          [ GoAssign kVar kExpr
          , GoAssign argVar argExpr
          , dispatchStmt
          ]
      , nextId: uid + 1
      , count: 1
      , used: Set.union capBuilt.used ufnBuilt.used
      , hitPop: capBuilt.hitPop || ufnBuilt.hitPop
      }

  goStmt uid = case _ of
    GoMutate lhs (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ kExpr, argExpr ])
      | lhs == plan.progLoop && isScalarBoxedArg argExpr ->
          let r = emitApplyDispatch uid Nothing kExpr argExpr
          in { stmts: r.stmts, nextId: r.nextId, count: r.count, used: r.used }
    GoBlock ss ->
      let r = goStmts uid ss
      in { stmts: [ GoBlock r.stmts ], nextId: r.nextId, count: r.count, used: r.used }
    GoIfElse c y n ->
      let
        ry = goStmts uid y
        rn = goStmts ry.nextId n
      in { stmts: [ GoIfElse c ry.stmts rn.stmts ], nextId: rn.nextId, count: ry.count + rn.count, used: Set.union ry.used rn.used }
    other -> { stmts: [ other ], nextId: uid, count: 0, used: Set.empty }

-- Find `GoBlock [... preStmts ..., GoFor lbl loopStmts]` inside a function body
-- and rewrite eligible interpreter loops.
rewriteFunctionLoops
  :: String
  -> String
  -> DispatchTargets
  -> Map String FnRec
  -> Map String StepFold.StaticVal
  -> Map String String
  -> Map String FnRec
  -> FnRec
  -> { fn :: FnRec, rewritten :: Boolean, usedCallees :: Set String }
rewriteFunctionLoops modNameStr arenaTypeName targets fnMap constAdts arenaSlots iaFnMap fn =
  let
    paramNames = Set.fromFoldable (map fst fn.params)
    normBody = TailReturnPass.optimizeWithParams paramNames fn.body
    r = rwExpr normBody
  in
    if r.rewritten then { fn: fn { body = r.expr }, rewritten: true, usedCallees: r.used }
    else { fn, rewritten: false, usedCallees: Set.empty }
  where
  setupStmts :: Array GoExpr
  setupStmts =
    map (\t -> GoAssign t.ptrVar (GoCall (GoSelector (GoVar "gopurs_runtime") "FuncCapIntPtr") [ GoRef (SymbolReference t.fn.name) ])) targets.capTargets
      <> map (\t -> GoAssign t.ptrVar (GoCall (GoSelector (GoVar "gopurs_runtime") "FuncPtr") [ GoRef (SymbolReference t.fn.name) ])) targets.ufnTargets
      <> [ rawGo ("var __ia " <> arenaTypeName) ]

  rwExpr = case _ of
    GoBlock stmts ->
      let r = rwBlockStmts stmts
      in { expr: GoBlock r.stmts, rewritten: r.rewritten, used: r.used }
    other -> { expr: other, rewritten: false, used: Set.empty }

  rwBlockStmts stmts =
    case Array.findIndex isGoFor stmts of
      Just forIdx -> case Array.index stmts forIdx of
        Just (GoFor lbl loopStmts) ->
          let
            preStmts = Array.slice 0 forIdx stmts
            postStmts = Array.drop (forIdx + 1) stmts
          in case analyzeInterpreterLoop fn.result preStmts loopStmts of
            Just plan ->
              let
                mbModel = StepFold.analyzeLoopModel lbl plan.progLoop plan.progIter plan.stkVar loopStmts
                rw = rewriteApplyInLoop modNameStr mbModel fnMap constAdts arenaSlots plan targets iaFnMap loopStmts
              in
                if rw.count > 0 then
                  let
                    pooled = StepFold.rewritePooledStack plan.stkVar preStmts rw.stmts postStmts
                  in
                    { stmts: preStmts <> setupStmts <> pooled.extraPre <> [ GoFor lbl pooled.loopStmts ] <> pooled.postStmts
                    , rewritten: true
                    , used: rw.usedCallees
                    }
                else { stmts, rewritten: false, used: Set.empty }
            Nothing -> { stmts, rewritten: false, used: Set.empty }
        _ -> { stmts, rewritten: false, used: Set.empty }
      Nothing ->
        -- Check one level of nested GoBlock (e.g. `func runFree(...) { { var ...; for { ... } } }`)
        case stmts of
          [ GoBlock inner ] ->
            let r = rwBlockStmts inner
            in { stmts: [ GoBlock r.stmts ], rewritten: r.rewritten, used: r.used }
          _ -> { stmts, rewritten: false, used: Set.empty }

  isGoFor = case _ of
    GoFor _ _ -> true
    _ -> false

--------------------------------------------------------------------------------
-- Top-level entry point
--------------------------------------------------------------------------------

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls0 =
  let
    lifted = liftClosedUnaryFuncs modNameStr decls0
    decls = lifted.decls
    ufnNames = lifted.ufnNames

    fnMap :: Map String FnRec
    fnMap = foldl
      (\acc d -> case d of
        GoFunctionDecl fn ->
          let
            paramNames = Set.fromFoldable (map fst fn.params)
            normBody =
              if fn.result == TypeValue then TailReturnPass.optimizeWithParams paramNames fn.body
              else fn.body
          in Map.insert fn.name.name (fn { body = normBody }) acc
        _ -> acc)
      Map.empty
      decls

    producers = discoverProducers modNameStr ufnNames fnMap

    capList = Array.mapMaybe
      (\(Tuple _ info) -> case info.kind of
        Cap1Kind -> Just info.fn
        Cap2PKind -> Just info.fn
        _ -> Nothing)
      (Map.toUnfoldable producers :: Array (Tuple String ProducerInfo))

    ufnList = Array.mapMaybe
      (\(Tuple _ info) -> case info.kind of
        UfnKind -> Just info.fn
        _ -> Nothing)
      (Map.toUnfoldable producers :: Array (Tuple String ProducerInfo))
  in
    if Array.null capList && Array.null ufnList then decls0
    else
      let
        arenaTypeName = "IaArena_" <> modNameStr <> "_0"
        targetNameSet = Set.fromFoldable (map _.name.name capList <> map _.name.name ufnList)
        synth = synthesizeIaDecls modNameStr arenaTypeName producers targetNameSet
        iaFnMap = foldl
          (\acc d -> case d of
            GoFunctionDecl f
              | Just baseName <- String.stripSuffix (Pattern "___ia") f.name.name ->
                  Map.insert baseName f acc
            _ -> acc)
          Map.empty
          synth.iaDecls
        targets :: DispatchTargets
        targets =
          { capTargets: Array.mapWithIndex (\i fn -> { fn, ptrVar: "__ia_cptr_" <> show i }) capList
          , ufnTargets: Array.mapWithIndex (\i fn -> { fn, ptrVar: "__ia_uptr_" <> show i }) ufnList
          }

        constAdts = StepFold.extractConstAdts modNameStr decls
        arenaSlots = Map.fromFoldable $ Array.mapMaybe
          (\(Tuple fieldName ty) -> case ty of
            TypeInterface tyStr -> Just (Tuple tyStr fieldName)
            _ -> Nothing)
          synth.arenaFields
        rewrittenDecls = foldl
          (\acc d -> case d of
            GoFunctionDecl fn | isScalarType fn.result ->
              let r = rewriteFunctionLoops modNameStr arenaTypeName targets fnMap constAdts arenaSlots iaFnMap fn
              in
                { decls: Array.snoc acc.decls (GoFunctionDecl r.fn)
                , anyRewritten: acc.anyRewritten || r.rewritten
                , usedCallees: Set.union acc.usedCallees r.usedCallees
                }
            other ->
              acc { decls = Array.snoc acc.decls other })
          { decls: [], anyRewritten: false, usedCallees: Set.empty }
          decls
      in
        if not rewrittenDecls.anyRewritten then decls0
        else
          let
            -- Keep only `___ia` declarations transitively needed by non-inlined arms
            closeUsed cur =
              let
                added = foldl
                  (\s name -> case Map.lookup name producers of
                    Just info -> Set.union s (collectProducerCallees modNameStr producers info.fn.body)
                    Nothing -> s)
                  cur
                  (Array.fromFoldable cur)
              in if Set.size added == Set.size cur then cur else closeUsed added
            neededIaNames = closeUsed rewrittenDecls.usedCallees
            keptIaDecls = Array.filter
              (\d -> case d of
                GoFunctionDecl f | Just base <- String.stripSuffix (Pattern "___ia") f.name.name ->
                  Set.member base neededIaNames
                _ -> true)
              synth.iaDecls
            arenaDecl = GoStructDecl
              { name: generated modNameStr arenaTypeName
              , typeParams: []
              , fields: synth.arenaFields
              }
          in
            rewrittenDecls.decls <> [ arenaDecl ] <> keptIaDecls
