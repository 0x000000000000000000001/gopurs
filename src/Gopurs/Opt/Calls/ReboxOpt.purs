-- | General Go-AST optimization for `Rebox_*` calls:
-- |
-- | 1. Dead pure `Rebox_*` + field-projection elimination: when intrinsic
-- |    lowering (e.g. `Semiring.add` -> `IntAdd`) leaves a local dictionary
-- |    rebox and its field extraction unused (`x := Rebox_*(CoerceToStruct(Get_*()));
-- |    y := x.V0; _ = y`), remove the dead bindings in a backward fixpoint so
-- |    the Go compiler does not heap-allocate a discarded struct on every
-- |    iteration of a hot loop.
-- | 2. Module-level CAF `Rebox_*` hoisting: any remaining live zero-free-var
-- |    `Rebox_*(CoerceToStruct[T](Get_*()))` is hoisted once per unique pair
-- |    into a `sync.Once`-guarded `GoCachedValue` (zero init cycles, 100%
-- |    `-race` safe, `Rc: 0` immutable).
module Gopurs.Opt.Calls.ReboxOpt
  ( optimizeDecls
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
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol, generated)
import Gopurs.Ast.Walk (anyGoExprChild, foldGoExprChildren, isIdentChar)

type HoistState =
  { nextId :: Int
  , cache :: Map String GoSymbol
  , decls :: Array GoDecl
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr reboxDecls decls =
  let
    reboxRetTypes :: Map String GoType
    reboxRetTypes = Map.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn | String.indexOf (Pattern "Rebox_") fn.name.name == Just 0 ->
          Just (Tuple fn.name.name fn.result)
        _ -> Nothing)
      reboxDecls

    step acc decl = case decl of
      GoFunctionDecl fn ->
        let
          bodyDce = eliminateDeadReboxBinds reboxRetTypes fn.body
          hoisted = hoistCafReboxes modNameStr reboxRetTypes acc.st bodyDce
        in
          { st: hoisted.st
          , out: Array.snoc acc.out (GoFunctionDecl (fn { body = hoisted.expr }))
          }
      other ->
        acc { out = Array.snoc acc.out other }

    res = foldl step { st: { nextId: 0, cache: Map.empty, decls: [] }, out: [] } decls
  in
    if Array.null res.st.decls then res.out
    else res.out <> res.st.decls

-- | Match `Rebox_*(gopurs_runtime.CoerceToStruct[T](Get_*()))` (closed CAF rebox).
matchCafRebox :: Map String GoType -> GoExpr -> Maybe { reboxName :: String, getterName :: String, retType :: GoType }
matchCafRebox reboxRetTypes = case _ of
  GoCall (GoRef (SymbolReference reboxSym)) [ arg ] -> do
    retType <- Map.lookup reboxSym.name reboxRetTypes
    if hasGenericParam retType then Nothing
    else case unwrapCoerceToStruct arg of
      Just (GoCall (GoRef (SymbolReference getSym)) [])
        | String.indexOf (Pattern "Get_") getSym.name == Just 0 ->
            Just { reboxName: reboxSym.name, getterName: getSym.name, retType }
      _ -> Nothing
  _ -> Nothing

unwrapCoerceToStruct :: GoExpr -> Maybe GoExpr
unwrapCoerceToStruct = case _ of
  GoCall (GoRaw { text }) [ inner ]
    | String.indexOf (Pattern "gopurs_runtime.CoerceToStruct[") text == Just 0 ->
        Just inner
  GoCall (GoTypeApply (GoSelector (GoVar "gopurs_runtime") "CoerceToStruct") [ _ ]) [ inner ] ->
    Just inner
  _ -> Nothing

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
  TypeChurchSum variants slots -> Array.any (hasGenericParam <<< snd) variants || Array.any hasGenericParam slots
  _ -> false

-- =============================================================================
-- 1. Dead pure Rebox_* + field-projection elimination
-- =============================================================================

eliminateDeadReboxBinds :: Map String GoType -> GoExpr -> GoExpr
eliminateDeadReboxBinds reboxRetTypes body0 =
  if not (mentionsRebox body0) then body0
  else loop 4 body0
  where
  loop remaining expr
    | remaining <= 0 = expr
    | otherwise =
        let
          nonNilVars = collectCafReboxVars reboxRetTypes expr
          usage = collectUsage expr
          res = pruneExpr reboxRetTypes nonNilVars usage expr
        in
          if res.changed then loop (remaining - 1) res.expr
          else res.expr

mentionsRebox :: GoExpr -> Boolean
mentionsRebox = go
  where
  go = case _ of
    GoRef (SymbolReference sym) -> String.indexOf (Pattern "Rebox_") sym.name == Just 0
    other -> anyGoExprChild go other

collectCafReboxVars :: Map String GoType -> GoExpr -> Set String
collectCafReboxVars reboxRetTypes = go Set.empty
  where
  go acc expr = case expr of
    GoAssign name rhs ->
      let
        acc1 = case matchCafRebox reboxRetTypes rhs of
          Just _ -> Set.insert name acc
          Nothing -> acc
      in go acc1 rhs
    _ -> foldGoExprChildren go acc expr

type UsageInfo =
  { reads :: Set String
  , mutated :: Set String
  , rawIdents :: Set String
  }

collectUsage :: GoExpr -> UsageInfo
collectUsage = go { reads: Set.empty, mutated: Set.empty, rawIdents: Set.empty }
  where
  addRead v u = u { reads = Set.insert v u.reads }
  addMut v u = u { mutated = Set.insert v u.mutated }
  addRaw s u = u { rawIdents = collectRawIdents s u.rawIdents }

  go u expr = case expr of
    GoVar v -> addRead v u
    GoRef (LocalReference v) -> addRead v u
    GoRaw { text } -> addRaw text u
    GoAssign _ rhs -> go u rhs
    GoMutate "_" (GoVar _) -> u
    GoMutate lhs rhs ->
      let u1 = if lhs == "_" then u else addMut lhs u
      in go u1 rhs
    GoForRange hdr ss -> foldl go (addRaw hdr u) ss
    _ -> foldGoExprChildren go u expr

collectRawIdents :: String -> Set String -> Set String
collectRawIdents s initSet =
  let
    n = CU.length s
    scan i start acc
      | i >= n =
          if start >= 0 then Set.insert (CU.slice start n s) acc else acc
      | otherwise =
          case CU.charAt i s of
            Just ch | isIdentChar ch ->
              scan (i + 1) (if start < 0 then i else start) acc
            _ ->
              let acc' = if start >= 0 then Set.insert (CU.slice start i s) acc else acc
              in scan (i + 1) (-1) acc'
  in
    scan 0 (-1) initSet

isDeadVar :: UsageInfo -> String -> Boolean
isDeadVar u name =
  not (Set.member name u.reads)
    && not (Set.member name u.mutated)
    && not (Set.member name u.rawIdents)

isDroppablePureRhs :: Map String GoType -> Set String -> GoExpr -> Boolean
isDroppablePureRhs reboxRetTypes nonNilVars rhs = case matchCafRebox reboxRetTypes rhs of
  Just _ -> true
  Nothing -> case rhs of
    GoSelector (GoVar obj) _ -> Set.member obj nonNilVars
    GoStructAccess (GoVar obj) _ -> Set.member obj nonNilVars
    GoSelector inner _ -> case matchCafRebox reboxRetTypes inner of
      Just _ -> true
      Nothing -> false
    GoStructAccess inner _ -> case matchCafRebox reboxRetTypes inner of
      Just _ -> true
      Nothing -> false
    _ -> false

pruneExpr :: Map String GoType -> Set String -> UsageInfo -> GoExpr -> { expr :: GoExpr, changed :: Boolean }
pruneExpr reboxRetTypes nonNilVars usage = go
  where
  pruneStmts :: Array GoExpr -> { stmts :: Array GoExpr, changed :: Boolean }
  pruneStmts stmts =
    let
      step acc stmt = case stmt of
        GoAssign name rhs
          | isDeadVar usage name && isDroppablePureRhs reboxRetTypes nonNilVars rhs ->
              acc { dropped = Set.insert name acc.dropped, changed = true }
        GoMutate "_" (GoVar name)
          | Set.member name acc.dropped ->
              acc { changed = true }
        other ->
          let r = go other
          in { stmts: Array.snoc acc.stmts r.expr, dropped: acc.dropped, changed: acc.changed || r.changed }
      res = foldl step { stmts: [], dropped: Set.empty, changed: false } stmts
    in
      { stmts: res.stmts, changed: res.changed }

  go = case _ of
    GoBlock ss ->
      let r = pruneStmts ss
      in { expr: GoBlock r.stmts, changed: r.changed }
    GoIfElse c y n ->
      let
        ry = pruneStmts y
        rn = pruneStmts n
      in { expr: GoIfElse c ry.stmts rn.stmts, changed: ry.changed || rn.changed }
    GoFor lbl ss ->
      let r = pruneStmts ss
      in { expr: GoFor lbl r.stmts, changed: r.changed }
    GoForRange hdr ss ->
      let r = pruneStmts ss
      in { expr: GoForRange hdr r.stmts, changed: r.changed }
    GoFuncBlock ps ss rt ->
      let r = pruneStmts ss
      in { expr: GoFuncBlock ps r.stmts rt, changed: r.changed }
    GoFuncLit ps ss ret rt ->
      let r = pruneStmts ss
      in { expr: GoFuncLit ps r.stmts ret rt, changed: r.changed }
    GoAssign k e ->
      let r = go e
      in { expr: GoAssign k r.expr, changed: r.changed }
    GoMutate k e ->
      let r = go e
      in { expr: GoMutate k r.expr, changed: r.changed }
    GoReturn e ->
      let r = go e
      in { expr: GoReturn r.expr, changed: r.changed }
    GoCall f as ->
      let
        rf = go f
        ra = foldl
          (\acc a ->
            let r = go a
            in { xs: Array.snoc acc.xs r.expr, changed: acc.changed || r.changed })
          { xs: [], changed: rf.changed }
          as
      in { expr: GoCall rf.expr ra.xs, changed: ra.changed }
    other ->
      { expr: other, changed: false }

-- =============================================================================
-- 2. Module-level CAF Rebox_* hoisting
-- =============================================================================

hoistCafReboxes :: String -> Map String GoType -> HoistState -> GoExpr -> { st :: HoistState, expr :: GoExpr }
hoistCafReboxes modNameStr reboxRetTypes = go
  where
  goMany st xs = foldl
    (\acc x ->
      let r = go acc.st x
      in { st: r.st, xs: Array.snoc acc.xs r.expr })
    { st, xs: [] }
    xs

  goPairs :: forall k. HoistState -> Array (Tuple k GoExpr) -> { st :: HoistState, xs :: Array (Tuple k GoExpr) }
  goPairs st xs = foldl
    (\acc (Tuple k v) ->
      let r = go acc.st v
      in { st: r.st, xs: Array.snoc acc.xs (Tuple k r.expr) })
    { st, xs: [] }
    xs

  go st expr = case matchCafRebox reboxRetTypes expr of
    Just info ->
      let key = info.reboxName <> "|" <> info.getterName
      in case Map.lookup key st.cache of
        Just getterSym ->
          { st, expr: GoCall (GoRef (SymbolReference getterSym)) [] }
        Nothing ->
          let
            idName = modNameStr <> "___const_rebox_" <> show st.nextId
            decl = GoCachedValue
              { identifier: generated modNameStr idName
              , expression: expr
              , goType: info.retType
              }
            getterSym = generated modNameStr ("Get_" <> idName)
            st' =
              { nextId: st.nextId + 1
              , cache: Map.insert key getterSym st.cache
              , decls: Array.snoc st.decls decl
              }
          in
            { st: st', expr: GoCall (GoRef (SymbolReference getterSym)) [] }
    Nothing -> case expr of
      GoBlock ss ->
        let r = goMany st ss
        in { st: r.st, expr: GoBlock r.xs }
      GoCall f as ->
        let
          rf = go st f
          ra = goMany rf.st as
        in { st: ra.st, expr: GoCall rf.expr ra.xs }
      GoTypeApply f tys ->
        let r = go st f
        in { st: r.st, expr: GoTypeApply r.expr tys }
      GoSelector o f ->
        let r = go st o
        in { st: r.st, expr: GoSelector r.expr f }
      GoStructAccess o f ->
        let r = go st o
        in { st: r.st, expr: GoStructAccess r.expr f }
      GoRecordAccess o f ->
        let r = go st o
        in { st: r.st, expr: GoRecordAccess r.expr f }
      GoRecordFieldAccess o f ->
        let r = go st o
        in { st: r.st, expr: GoRecordFieldAccess r.expr f }
      GoRecordAccessStatic o a b ->
        let r = go st o
        in { st: r.st, expr: GoRecordAccessStatic r.expr a b }
      GoRecordDict ty fs ->
        let r = goPairs st fs
        in { st: r.st, expr: GoRecordDict ty r.xs }
      GoRecordUpdateDict o fs ->
        let
          ro = go st o
          rf = goPairs ro.st fs
        in { st: rf.st, expr: GoRecordUpdateDict ro.expr rf.xs }
      GoRecordUpdateStatic o n ups fs ->
        let
          ro = go st o
          ru = goPairs ro.st ups
          rf = goPairs ru.st fs
        in { st: rf.st, expr: GoRecordUpdateStatic ro.expr n ru.xs rf.xs }
      GoRecordUpdateNative ty o fs ->
        let
          ro = go st o
          rf = goPairs ro.st fs
        in { st: rf.st, expr: GoRecordUpdateNative ty ro.expr rf.xs }
      GoIIFE n a b ->
        let
          ra = go st a
          rb = go ra.st b
        in { st: rb.st, expr: GoIIFE n ra.expr rb.expr }
      GoLetRec bs body ->
        let
          rbs = goPairs st bs
          rb = go rbs.st body
        in { st: rb.st, expr: GoLetRec rbs.xs rb.expr }
      GoReturn e ->
        let r = go st e
        in { st: r.st, expr: GoReturn r.expr }
      GoAssign k e ->
        let r = go st e
        in { st: r.st, expr: GoAssign k r.expr }
      GoMutate k e ->
        let r = go st e
        in { st: r.st, expr: GoMutate k r.expr }
      GoIfElse c y n ->
        let
          rc = go st c
          ry = goMany rc.st y
          rn = goMany ry.st n
        in { st: rn.st, expr: GoIfElse rc.expr ry.xs rn.xs }
      GoFor lbl ss ->
        let r = goMany st ss
        in { st: r.st, expr: GoFor lbl r.xs }
      GoForRange hdr ss ->
        let r = goMany st ss
        in { st: r.st, expr: GoForRange hdr r.xs }
      GoFuncBlock ps ss rt ->
        let r = goMany st ss
        in { st: r.st, expr: GoFuncBlock ps r.xs rt }
      GoFuncLit ps ss ret rt ->
        let
          rs = goMany st ss
          rr = go rs.st ret
        in { st: rr.st, expr: GoFuncLit ps rs.xs rr.expr rt }
      GoBranch cs def ->
        let
          rcs = foldl
            (\acc (Tuple c b) ->
              let
                rc = go acc.st c
                rb = go rc.st b
              in { st: rb.st, xs: Array.snoc acc.xs (Tuple rc.expr rb.expr) })
            { st, xs: [] }
            cs
          rdef = go rcs.st def
        in { st: rdef.st, expr: GoBranch rcs.xs rdef.expr }
      GoBinOp op l r ->
        let
          rl = go st l
          rr = go rl.st r
        in { st: rr.st, expr: GoBinOp op rl.expr rr.expr }
      GoPrefixOp op e ->
        let r = go st e
        in { st: r.st, expr: GoPrefixOp op r.expr }
      GoTypeAssertion e ty ->
        let r = go st e
        in { st: r.st, expr: GoTypeAssertion r.expr ty }
      GoIndex a i ->
        let
          ra = go st a
          ri = go ra.st i
        in { st: ri.st, expr: GoIndex ra.expr ri.expr }
      GoStructValue n fs es ->
        let r = goMany st es
        in { st: r.st, expr: GoStructValue n fs r.xs }
      GoConstructor tag sym tys as ->
        let r = goMany st as
        in { st: r.st, expr: GoConstructor tag sym tys r.xs }
      GoConstructorDict tag as ->
        let r = goMany st as
        in { st: r.st, expr: GoConstructorDict tag r.xs }
      GoConstructorAccess o sym tys idx b ->
        let r = go st o
        in { st: r.st, expr: GoConstructorAccess r.expr sym tys idx b }
      GoBoxStructPointer h e ->
        let r = go st e
        in { st: r.st, expr: GoBoxStructPointer h r.expr }
      GoBoxIntArray e ->
        let r = go st e
        in { st: r.st, expr: GoBoxIntArray r.expr }
      GoUnboxIntArray e ->
        let r = go st e
        in { st: r.st, expr: GoUnboxIntArray r.expr }
      GoFreshFilterArray e ->
        let r = go st e
        in { st: r.st, expr: GoFreshFilterArray r.expr }
      other ->
        { st, expr: other }
