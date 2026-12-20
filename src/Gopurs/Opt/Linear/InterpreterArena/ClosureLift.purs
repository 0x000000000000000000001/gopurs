module Gopurs.Opt.Linear.InterpreterArena.ClosureLift
  ( AllocState
  , ArenaSlot
  , FnRec
  , ProducerInfo
  , ProducerKind(..)
  , closeProducerCallees
  , discoverProducers
  , isScalarBoxedArg
  , isScalarType
  , liftClosedUnaryFuncs
  , synthesizeIaDecls
  , tryInlineIaArm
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
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, structTypeName)
import Gopurs.Ast.GoCode (GoCode)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Ast.Walk (isSimpleIdent)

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

type UfnLiftState =
  { nextId :: Int
  , ufnDecls :: Array GoDecl
  , ufnNames :: Set String
  , dedup :: Array { argName :: String, retExpr :: GoExpr, sym :: GoSymbol }
  }

--------------------------------------------------------------------------------
-- AST & identifier helpers
--------------------------------------------------------------------------------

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

-- | Check whether a `GoExpr` is a provably scalar-boxed `gopurs_runtime.Value`
-- | (cannot carry any pointer into the interpreter arena).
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
-- Lift closed 1-arg ADT-constructing `gopurs_runtime.Func` literals into named
-- top-level `IaUfn_<mod>_<id>` functions so `FuncPtr` can match them.
--------------------------------------------------------------------------------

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
  wrap1 :: UfnLiftState -> (GoExpr -> GoExpr) -> GoExpr -> { st :: UfnLiftState, expr :: GoExpr }
  wrap1 st mk e =
    let res = liftExpr st e
    in { st: res.st, expr: mk res.expr }

  wrapList :: UfnLiftState -> (Array GoExpr -> GoExpr) -> Array GoExpr -> { st :: UfnLiftState, expr :: GoExpr }
  wrapList st mk xs =
    let res = liftList st xs
    in { st: res.st, expr: mk res.xs }

  liftExpr :: UfnLiftState -> GoExpr -> { st :: UfnLiftState, expr :: GoExpr }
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
    GoBoxStructPointer h e -> wrap1 st (GoBoxStructPointer h) e
    GoConstructor tag sym tys args -> wrapList st (GoConstructor tag sym tys) args
    GoCall fn args ->
      let
        rf = liftExpr st fn
        ra = liftList rf.st args
      in { st: ra.st, expr: GoCall rf.expr ra.xs }
    GoBlock ss -> wrapList st GoBlock ss
    GoReturn e -> wrap1 st GoReturn e
    GoAssign v e -> wrap1 st (GoAssign v) e
    GoMutate v e -> wrap1 st (GoMutate v) e
    GoIfElse c y n ->
      let
        rc = liftExpr st c
        ry = liftList rc.st y
        rn = liftList ry.st n
      in { st: rn.st, expr: GoIfElse rc.expr ry.xs rn.xs }
    GoFor lbl ss -> wrapList st (GoFor lbl) ss
    GoForRange hdr ss -> wrapList st (GoForRange hdr) ss
    GoFuncBlock ps ss ty -> wrapList st (\xs -> GoFuncBlock ps xs ty) ss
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

  liftList :: UfnLiftState -> Array GoExpr -> { st :: UfnLiftState, xs :: Array GoExpr }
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
-- Analyze non-recursive arena-safe ADT producer functions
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

isSafePureScalarStmt :: GoExpr -> Boolean
isSafePureScalarStmt = case _ of
  GoIfElse c y n -> isSafePureScalarExpr c && Array.all isSafePureScalarStmt y && Array.all isSafePureScalarStmt n
  GoReturn e -> isSafePureScalarExpr e
  GoAssign _ e -> isSafePureScalarExpr e
  GoMutate "_" e -> isSafePureScalarExpr e
  GoBlock ss -> Array.all isSafePureScalarStmt ss
  _ -> false

isSafePureScalarExpr :: GoExpr -> Boolean
isSafePureScalarExpr = case _ of
  GoVar _ -> true
  GoInt _ -> true
  GoBinOp _ l r -> isSafePureScalarExpr l && isSafePureScalarExpr r
  GoPrefixOp _ e -> isSafePureScalarExpr e
  GoCall (GoVar fnName) args ->
    (fnName == "int64" || fnName == "int32" || fnName == "uint64" || fnName == "uint32")
      && Array.all isSafePureScalarExpr args
  GoCall (GoSelector (GoVar "gopurs_runtime") fnName) args ->
    Array.elem fnName [ "IntAdd", "IntSub", "IntMul", "IntMulSlow", "IntMulGuardedLeft", "IntMulGuardedRight", "IntModPos64", "IntModPos32", "IntMod", "IntDiv", "IntNegate", "IntBitAnd", "IntBitOr", "IntBitXor", "IntShl", "IntShr", "IntZshr" ]
      && Array.all isSafePureScalarExpr args
  _ -> false

isPackFieldAddr :: Set String -> String -> Boolean
isPackFieldAddr packVars text =
  let t = String.trim text
  in case String.stripPrefix (Pattern "&") t of
    Just rest -> case String.indexOf (Pattern ".F") rest of
      Just dotIdx -> Set.member (String.take dotIdx rest) packVars
      Nothing -> false
    Nothing -> false

isPackFieldMut :: Set String -> String -> Boolean
isPackFieldMut packVars lhs =
  case String.indexOf (Pattern ".F") lhs of
    Just dotIdx -> Set.member (String.take dotIdx lhs) packVars
    Nothing -> false

-- | Verify a candidate producer function body is arena-safe given the set of
-- | already-verified arena-safe callees (bottom-up DAG, guaranteeing non-recursion).
-- | Returns `Just allocCount` (number of arena allocation sites, direct or transitive)
-- | if safe, or `Nothing` if unsafe.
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
        || rfn == "IntAdd" || rfn == "IntSub" || rfn == "IntMul" || rfn == "IntMulSlow" || rfn == "IntMulGuardedLeft" || rfn == "IntMulGuardedRight"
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
        && Array.all isSafePureScalarStmt ss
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

-- | Bottom-up DAG fixpoint of arena-safe producer functions.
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
-- Synthesize `F___ia(..., __ia *IaArena_<mod>_0)` and arena struct slots
--------------------------------------------------------------------------------

closeProducerCallees :: String -> Map String ProducerInfo -> Set String -> Set String
closeProducerCallees modNameStr producers = go
  where
  go cur =
    let
      added = foldl
        (\s name -> case Map.lookup name producers of
          Just info -> Set.union s (collectProducerCallees modNameStr producers info.fn.body)
          Nothing -> s)
        cur
        (Array.fromFoldable cur)
    in if Set.size added == Set.size cur then cur else go added

synthesizeIaDecls
  :: String
  -> String
  -> Map String ProducerInfo
  -> Set String
  -> { arenaFields :: Array (Tuple String GoType), iaDecls :: Array GoDecl }
synthesizeIaDecls modNameStr arenaTypeName producers targetNames =
  let
    -- Transitive closure of producer functions reachable from `targetNames`
    allNeeded = closeProducerCallees modNameStr producers targetNames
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

rewriteProducerBody :: String -> Map String ProducerInfo -> AllocState -> GoExpr -> { st :: AllocState, expr :: GoExpr }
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
-- Inline straight-line `___ia` companions directly into switch case arms
--------------------------------------------------------------------------------

-- | Inline small straight-line `___ia` companions directly into switch case arms
-- | (avoiding function-call overhead when Go declines to inline `Cap1_*___ia` /
-- | `Cap2_*___ia` due to guarded-mul IIFEs or multi-slot pack writes).
-- | Each Go switch `case` clause has its own lexical block, and `break` exits
-- | only the switch (verified: producers never contain `for` or `switch`).
tryInlineIaArm
  :: String
  -> String
  -> Map String FnRec
  -> String
  -> String
  -> String
  -> Array GoExpr
  -> Maybe (Array GoExpr)
tryInlineIaArm modNameStr progLoop iaFnMap kVar argVar fnName callArgs =
  inlineStep 0 (Set.fromFoldable [ progLoop, "__ia", kVar, argVar ]) fnName callArgs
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
          localNames = collectIaLocalVars modNameStr iaFn.body
          allBound = Set.union (Set.fromFoldable paramNames) localNames
        if not (Set.isEmpty (Set.intersection allBound reserved)) then Nothing
        else if hasIaLoopOrSwitch iaFn.body then Nothing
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
              rewritten <- rewriteIaTopReturns modNameStr progLoop false bodyStmts
              Just (bindStmts <> rewritten)

-- | Convert top-level/branch-level `return e` into `prog_loop = e; break`
-- | (never descending into GoFuncBlock / GoFuncLit IIFEs).
rewriteIaTopReturns :: String -> String -> Boolean -> Array GoExpr -> Maybe (Array GoExpr)
rewriteIaTopReturns modNameStr progLoop inBranch ss =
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
          Just (acc <> [ GoMutate progLoop e ] <> (if isLast then [] else [ rawGo "break" ]))
        GoBlock inner -> do
          r <- rewriteIaTopReturns modNameStr progLoop inBranch inner
          Just (Array.snoc acc (GoBlock r))
        GoIfElse c y nArms -> do
          ry <- rewriteIaTopReturns modNameStr progLoop true y
          rn <- rewriteIaTopReturns modNameStr progLoop true nArms
          Just (Array.snoc acc (GoIfElse c ry rn))
        other -> Just (Array.snoc acc other))
    []
    (Array.mapWithIndex Tuple ss)

collectIaLocalVars :: String -> GoExpr -> Set String
collectIaLocalVars modNameStr = go Set.empty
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

hasIaLoopOrSwitch :: GoExpr -> Boolean
hasIaLoopOrSwitch = case _ of
  GoFor _ _ -> true
  GoForRange _ _ -> true
  GoContinue _ -> true
  GoRaw r ->
    let t = String.trim r.text
    in String.indexOf (Pattern "switch ") t == Just 0
      || String.indexOf (Pattern "for ") t == Just 0
      || t == "for {"
  GoBlock ss -> Array.any hasIaLoopOrSwitch ss
  GoIfElse _ y n -> Array.any hasIaLoopOrSwitch y || Array.any hasIaLoopOrSwitch n
  _ -> false
