module Gopurs.Opt.Calls.ClosedAdtHoist
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), isPureConstantExpr, isStatelessFuncExpr)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)

-- | General hoisting of closed constant boxed ADT constructors (e.g.
-- | `Impure (GetState Pure)`, `Lit 0`, `Just 0`) out of function bodies into
-- | module-level immutable (`Rc = 0`) cached package variables.
-- |
-- | Semantics & soundness:
-- |   1. Only expressions with zero free local variables and zero side effects
-- |      (pure literals, pure runtime scalar wrappers, nested closed
-- |      constructors, and same-module stateless `.rodata` function getters) are
-- |      hoisted.
-- |   2. Same-module stateless function getters (`Get_<Ctor>()`) referenced
-- |      inside a hoisted ADT are inlined directly as their `.rodata`
-- |      `gopurs_runtime.Func(...)` literal, guaranteeing zero Go package init
-- |      cycles.
-- |   3. Every `GoConstructor` inside the hoisted tree has its tag cleared to
-- |      `""` so Go emits `Rc: 0` (shared/immutable), ensuring `OwnedListLoops`
-- |      never mutates a hoisted constant in place.

type HoistState =
  { nextId :: Int
  , decls :: Array GoDecl
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    statelessGetters :: Map String GoExpr
    statelessGetters = Map.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoCachedValue b
          | b.goType == TypeValue && isStatelessFuncExpr b.expression ->
              Just (Tuple ("Get_" <> b.identifier.name) b.expression)
        _ -> Nothing)
      decls

    step acc decl = case decl of
      GoFunctionDecl fn ->
        let r = rewriteExpr modNameStr statelessGetters acc.st fn.body
        in { st: r.st, out: Array.snoc acc.out (GoFunctionDecl (fn { body = r.expr })) }
      other ->
        acc { out = Array.snoc acc.out other }

    res = foldl step { st: { nextId: 0, decls: [] }, out: [] } decls
  in
    if Array.null res.st.decls then decls
    else res.out <> res.st.decls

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

-- Try to convert a closed constant expression into an immutable (`Rc = 0`),
-- init-cycle-free constant expression suitable for an eager package `var`.
toImmutableConst :: Map String GoExpr -> GoExpr -> Maybe GoExpr
toImmutableConst statelessGetters = go
  where
  go = case _ of
    e@(GoBoxStructPointer hash (GoConstructor _ sym typeArgs args))
      | not (Array.null args) && not (Array.any hasGenericParam typeArgs) -> do
          args' <- traverseArr go args
          Just (GoBoxStructPointer hash (GoConstructor "" sym typeArgs args'))
      | otherwise ->
          if isPureConstantExpr e then Just e else Nothing
    GoCall (GoRef (SymbolReference sym)) [] ->
      Map.lookup sym.name statelessGetters
    e ->
      if isPureConstantExpr e then Just e else Nothing

  traverseArr :: (GoExpr -> Maybe GoExpr) -> Array GoExpr -> Maybe (Array GoExpr)
  traverseArr f xs = foldl
    (\mbAcc x -> do
      acc <- mbAcc
      y <- f x
      Just (Array.snoc acc y))
    (Just [])
    xs

rewriteExpr :: String -> Map String GoExpr -> HoistState -> GoExpr -> { st :: HoistState, expr :: GoExpr }
rewriteExpr modNameStr statelessGetters = go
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

  go st expr = case expr of
    GoBoxStructPointer hash (GoConstructor _ sym typeArgs args)
      | not (Array.null args) ->
          case toImmutableConst statelessGetters expr of
            Just constExpr ->
              let
                idName = modNameStr <> "___const_adt_" <> show st.nextId
                decl = GoCachedValue
                  { identifier: generated modNameStr idName
                  , expression: constExpr
                  , goType: TypeValue
                  }
                getterSym = generated modNameStr ("Get_" <> idName)
                st' =
                  { nextId: st.nextId + 1
                  , decls: Array.snoc st.decls decl
                  }
              in
                { st: st', expr: GoCall (GoRef (SymbolReference getterSym)) [] }
            Nothing ->
              let r = goMany st args
              in { st: r.st, expr: GoBoxStructPointer hash (GoConstructor (extractTag expr) sym typeArgs r.xs) }
    GoBlock ss ->
      let r = goMany st ss
      in { st: r.st, expr: GoBlock r.xs }
    GoCall fn args ->
      let
        rf = go st fn
        ra = goMany rf.st args
      in { st: ra.st, expr: GoCall rf.expr ra.xs }
    GoTypeApply fn tys ->
      let r = go st fn
      in { st: r.st, expr: GoTypeApply r.expr tys }
    GoSelector obj f ->
      let r = go st obj
      in { st: r.st, expr: GoSelector r.expr f }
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
    GoConstructor tag sym tys args ->
      let r = goMany st args
      in { st: r.st, expr: GoConstructor tag sym tys r.xs }
    GoConstructorDict tag args ->
      let r = goMany st args
      in { st: r.st, expr: GoConstructorDict tag r.xs }
    GoConstructorAccess o sym tys i b ->
      let r = go st o
      in { st: r.st, expr: GoConstructorAccess r.expr sym tys i b }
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
    GoStructValue n tys args ->
      let r = goMany st args
      in { st: r.st, expr: GoStructValue n tys r.xs }
    GoRecordDict ty props ->
      let r = goPairs st props
      in { st: r.st, expr: GoRecordDict ty r.xs }
    GoRecordUpdateNative ty o props ->
      let
        ro = go st o
        rp = goPairs ro.st props
      in { st: rp.st, expr: GoRecordUpdateNative ty ro.expr rp.xs }
    GoRecordUpdateDict o props ->
      let
        ro = go st o
        rp = goPairs ro.st props
      in { st: rp.st, expr: GoRecordUpdateDict ro.expr rp.xs }
    GoRecordUpdateStatic o sz u1 u2 ->
      let
        ro = go st o
        r1 = goPairs ro.st u1
        r2 = goPairs r1.st u2
      in { st: r2.st, expr: GoRecordUpdateStatic ro.expr sz r1.xs r2.xs }
    GoRecordAccess o f ->
      let r = go st o
      in { st: r.st, expr: GoRecordAccess r.expr f }
    GoStructAccess o f ->
      let r = go st o
      in { st: r.st, expr: GoStructAccess r.expr f }
    GoRecordFieldAccess o f ->
      let r = go st o
      in { st: r.st, expr: GoRecordFieldAccess r.expr f }
    GoRecordAccessStatic o sz i ->
      let r = go st o
      in { st: r.st, expr: GoRecordAccessStatic r.expr sz i }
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
    GoIndex e i ->
      let
        re = go st e
        ri = go re.st i
      in { st: ri.st, expr: GoIndex re.expr ri.expr }
    GoIIFE k b body ->
      let
        rb = go st b
        rbody = go rb.st body
      in { st: rbody.st, expr: GoIIFE k rb.expr rbody.expr }
    GoLetRec bs body ->
      let
        rb = goPairs st bs
        rbody = go rb.st body
      in { st: rbody.st, expr: GoLetRec rb.xs rbody.expr }
    GoBranch bs def ->
      let
        rbs = foldl
          (\acc (Tuple c v) ->
            let
              rc = go acc.st c
              rv = go rc.st v
            in { st: rv.st, xs: Array.snoc acc.xs (Tuple rc.expr rv.expr) })
          { st, xs: [] }
          bs
        rdef = go rbs.st def
      in { st: rdef.st, expr: GoBranch rbs.xs rdef.expr }
    other -> { st, expr: other }

  extractTag = case _ of
    GoBoxStructPointer _ (GoConstructor t _ _ _) -> t
    _ -> ""
