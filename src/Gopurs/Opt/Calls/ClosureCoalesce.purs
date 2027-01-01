module Gopurs.Opt.Calls.ClosureCoalesce
  ( optimizeDecls
  , optimizeDeclsWith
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
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, structTypeName)
import Gopurs.Ast.GoCode (referencedImports)
import Gopurs.Ast.GoSymbol (GoSymbol)
import Gopurs.Ast.Walk (rawBraceBalance)
import Gopurs.Opt.Calls.ClosureCoalesce.Hoist (LiftState, Scope, addNonInt64Local, addTypedLocal, addTypedParams, collectMutatedVars, collectNonEscapingApplyOnlyVars, emptyScope, hasGenericParam, isGuaranteedInt64Expr, isRuntimeFuncCall, parseRawShortDecl, parseRawVarDecl, scopeForRangeHeader, tryLiftFunc)

-- | General scalar-capture closure lifting and nested ADT
-- | constructor coalescing.
-- |
-- | 1. Scalar-capture closure lifting (`liftScalarClosures`):
-- |    Any `gopurs_runtime.Func(func(arg gopurs_runtime.Value) gopurs_runtime.Value { ... })`
-- |    whose free variables from enclosing scopes consist solely of 1 or 2
-- |    immutable `int64` locals (never mutated or address-taken anywhere in the
-- |    enclosing function) is lifted to static package-level function(s) and
-- |    constructed via `gopurs_runtime.FuncCapInt` (1 int64) or
-- |    `gopurs_runtime.FuncCapInt2` (2 int64s, packed into `Value.IntVal` with
-- |    zero heap allocations for all canonical 32-bit PureScript `Int`s and an
-- |    exact closure fallback for wider 64-bit values).
-- |
-- | 2. Nested ADT struct coalescing (`coalesceAdtDecls`):
-- |    Any `return`, `:=`, or `=` statement whose root expression directly
-- |    constructs a tree of 2..8 non-nullary, concrete `GoConstructor` nodes
-- |    (boxed or unboxed) is rewritten to allocate a single composite struct
-- |    `__adt_pack_N := new(struct{ F0 T0; F1 T1; ... })` and populate fields
-- |    in exact left-to-right operand evaluation order, preserving all
-- |    side-effect ordering, `Rc`, pointer identity, and GC safety while turning
-- |    k separate `runtime.mallocgc` calls into 1.

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls = optimizeDeclsWith { hasFuncLit: true, hasConstructor: true }

optimizeDeclsWith :: { hasFuncLit :: Boolean, hasConstructor :: Boolean } -> String -> Array GoDecl -> Array GoDecl
optimizeDeclsWith hints modNameStr decls =
  let
    d1 = if hints.hasFuncLit then liftScalarClosures modNameStr decls else decls
  in
    if hints.hasConstructor then coalesceAdtDecls d1 else d1

--------------------------------------------------------------------------------
-- Scalar-Capture Closure Lifting Traversal
--------------------------------------------------------------------------------

type LiftCtx =
  { modNameStr :: String
  , fnRetMap :: Map String GoType
  , mutated :: Set String
  , nonEscapingApplyOnly :: Set String
  }

liftScalarClosures :: String -> Array GoDecl -> Array GoDecl
liftScalarClosures modNameStr decls =
  let
    fnRetMap :: Map String GoType
    fnRetMap = Map.fromFoldable $ Array.mapMaybe
      (\d -> case d of
        GoFunctionDecl fn -> Just (Tuple fn.name.name fn.result)
        _ -> Nothing)
      decls

    step acc decl = case decl of
      GoFunctionDecl fn
        | not (Array.any (hasGenericParam <<< snd) fn.params)
        , not (hasGenericParam fn.result) ->
            let
              mutated = collectMutatedVars fn.body
              nonEscapingApplyOnly = collectNonEscapingApplyOnlyVars fn.params fn.body
              initScope = addTypedParams mutated fn.params emptyScope
              ctx = { modNameStr, fnRetMap, mutated, nonEscapingApplyOnly }
              rewritten = rewriteClosureExpr ctx initScope acc.st fn.body
            in
              { st: rewritten.st, out: Array.snoc acc.out (GoFunctionDecl (fn { body = rewritten.expr })) }
      other ->
        acc { out = Array.snoc acc.out other }

    res = foldl step { st: { nextId: 0, decls: [] }, out: [] } decls
  in
    if Array.null res.st.decls then decls
    else res.out <> res.st.decls

setTopScope :: Array Scope -> Scope -> Array Scope
setTopScope stack sc = case Array.unsnoc stack of
  Nothing -> [ sc ]
  Just { init } -> Array.snoc init sc

applyRawScopeBalance :: Array Scope -> Scope -> { minDelta :: Int, endDelta :: Int } -> Array Scope
applyRawScopeBalance stack curScope bal =
  let
    pops = max 0 (-bal.minDelta)
    pushes = bal.endDelta + pops
    popN k st
      | k <= 0 = st
      | otherwise = case Array.unsnoc st of
          Just { init } | not (Array.null init) -> popN (k - 1) init
          _ -> st
    afterPop = popN pops stack
    topAfterPop = fromMaybe curScope (Array.last afterPop)
    pushN k st = if k <= 0 then st else pushN (k - 1) (Array.snoc st topAfterPop)
  in
    pushN pushes afterPop

rewriteClosureStmts :: LiftCtx -> Array Scope -> LiftState -> Array GoExpr -> { stack :: Array Scope, st :: LiftState, ss :: Array GoExpr }
rewriteClosureStmts ctx stack st ss = foldl step { stack, st, ss: [] } ss
  where
  step acc stmt =
    let
      curScope = fromMaybe emptyScope (Array.last acc.stack)
      stepStmt = case stmt of
        GoRaw code ->
          let
            t = String.trim code.text
            bal = rawBraceBalance code.text
          in
            if bal.minDelta /= 0 || bal.endDelta /= 0 then
              { stack: applyRawScopeBalance acc.stack curScope bal, st: acc.st, stmt }
            else if String.indexOf (Pattern "case ") t == Just 0 || t == "default:" then
              let
                resetStack = case Array.unsnoc acc.stack of
                  Just { init } | not (Array.null init) ->
                    Array.snoc init (fromMaybe emptyScope (Array.last init))
                  _ -> acc.stack
              in { stack: resetStack, st: acc.st, stmt }
            else case parseRawVarDecl t of
              Just { name, isInt64 } ->
                let nextSc = if isInt64 then addTypedLocal ctx.mutated name TypeInt64 curScope else addNonInt64Local name curScope
                in { stack: setTopScope acc.stack nextSc, st: acc.st, stmt }
              Nothing -> case parseRawShortDecl t of
                Just name ->
                  { stack: setTopScope acc.stack (addNonInt64Local name curScope), st: acc.st, stmt }
                Nothing ->
                  { stack: acc.stack, st: acc.st, stmt }
        GoBlock inner ->
          let r = rewriteClosureStmts ctx acc.stack acc.st inner
          in { stack: r.stack, st: r.st, stmt: GoBlock r.ss }
        GoAssign name rhs ->
          let
            r = rewriteAssignRhs ctx curScope acc.st name rhs
            isInt = isGuaranteedInt64Expr ctx.fnRetMap curScope.int64Locals r.expr
            nextSc = if isInt then addTypedLocal ctx.mutated name TypeInt64 curScope else addNonInt64Local name curScope
          in { stack: setTopScope acc.stack nextSc, st: r.st, stmt: GoAssign name r.expr }
        GoMutate name rhs ->
          let r = rewriteClosureExpr ctx curScope acc.st rhs
          in { stack: acc.stack, st: r.st, stmt: GoMutate name r.expr }
        GoIfElse c y n ->
          let
            rc = rewriteClosureExpr ctx curScope acc.st c
            ry = rewriteClosureStmts ctx [ curScope ] rc.st y
            rn = rewriteClosureStmts ctx [ curScope ] ry.st n
          in { stack: acc.stack, st: rn.st, stmt: GoIfElse rc.expr ry.ss rn.ss }
        GoFor lbl inner ->
          let r = rewriteClosureStmts ctx [ curScope ] acc.st inner
          in { stack: acc.stack, st: r.st, stmt: GoFor lbl r.ss }
        GoForRange hdr inner ->
          let r = rewriteClosureStmts ctx [ scopeForRangeHeader hdr curScope ] acc.st inner
          in { stack: acc.stack, st: r.st, stmt: GoForRange hdr r.ss }
        other ->
          let r = rewriteClosureExpr ctx curScope acc.st other
          in { stack: acc.stack, st: r.st, stmt: r.expr }
    in { stack: stepStmt.stack, st: stepStmt.st, ss: Array.snoc acc.ss stepStmt.stmt }

rewriteClosureMany :: LiftCtx -> Scope -> LiftState -> Array GoExpr -> { st :: LiftState, xs :: Array GoExpr }
rewriteClosureMany ctx sc st = foldl
  (\acc x ->
    let r = rewriteClosureExpr ctx sc acc.st x
    in { st: r.st, xs: Array.snoc acc.xs r.expr })
  { st, xs: [] }

rewriteClosurePairs :: forall k. LiftCtx -> Scope -> LiftState -> Array (Tuple k GoExpr) -> { st :: LiftState, xs :: Array (Tuple k GoExpr) }
rewriteClosurePairs ctx sc st = foldl
  (\acc (Tuple k v) ->
    let r = rewriteClosureExpr ctx sc acc.st v
    in { st: r.st, xs: Array.snoc acc.xs (Tuple k r.expr) })
  { st, xs: [] }

rewriteAssignRhs :: LiftCtx -> Scope -> LiftState -> String -> GoExpr -> { st :: LiftState, expr :: GoExpr }
rewriteAssignRhs ctx sc st name rhs = case rhs of
  GoCall fn [ arg ] | isRuntimeFuncCall fn && Set.member name ctx.nonEscapingApplyOnly ->
    let ra = rewriteClosureExpr ctx sc st arg
    in { st: ra.st, expr: GoCall fn [ ra.expr ] }
  _ -> rewriteClosureExpr ctx sc st rhs

rewriteClosureExpr :: LiftCtx -> Scope -> LiftState -> GoExpr -> { st :: LiftState, expr :: GoExpr }
rewriteClosureExpr ctx sc st expr = case expr of
  GoCall fn [ arg ] | isRuntimeFuncCall fn ->
    -- First rewrite inside the closure bottom-up so nested closures lift first.
    let ra = rewriteClosureExpr ctx sc st arg
    in case tryLiftFunc ctx.modNameStr sc ra.st ra.expr of
      Just lifted -> lifted
      Nothing -> { st: ra.st, expr: GoCall fn [ ra.expr ] }
  GoBlock ss -> wrapStmts GoBlock ss
  GoFuncBlock ps ss rt ->
    let r = rewriteClosureStmts ctx [ addTypedParams ctx.mutated ps sc ] st ss
    in { st: r.st, expr: GoFuncBlock ps r.ss rt }
  GoFuncLit ps ss ret rt ->
    let
      innerSc = addTypedParams ctx.mutated ps sc
      rs = rewriteClosureStmts ctx [ innerSc ] st ss
      topSc = fromMaybe innerSc (Array.last rs.stack)
      rr = rewriteClosureExpr ctx topSc rs.st ret
    in { st: rr.st, expr: GoFuncLit ps rs.ss rr.expr rt }
  GoCall fn args ->
    let
      rf = rewriteClosureExpr ctx sc st fn
      ra = rewriteClosureMany ctx sc rf.st args
    in { st: ra.st, expr: GoCall rf.expr ra.xs }
  GoTypeApply fn tys -> wrap1 (\f -> GoTypeApply f tys) fn
  GoSelector o f -> wrap1 (\x -> GoSelector x f) o
  GoReturn e -> wrap1 GoReturn e
  GoAssign k e ->
    let r = rewriteAssignRhs ctx sc st k e
    in { st: r.st, expr: GoAssign k r.expr }
  GoMutate k e -> wrap1 (GoMutate k) e
  GoIfElse c y n ->
    let
      rc = rewriteClosureExpr ctx sc st c
      ry = rewriteClosureStmts ctx [ sc ] rc.st y
      rn = rewriteClosureStmts ctx [ sc ] ry.st n
    in { st: rn.st, expr: GoIfElse rc.expr ry.ss rn.ss }
  GoFor lbl ss -> wrapStmts (GoFor lbl) ss
  GoForRange hdr ss ->
    let r = rewriteClosureStmts ctx [ scopeForRangeHeader hdr sc ] st ss
    in { st: r.st, expr: GoForRange hdr r.ss }
  GoRecordDict ty fs ->
    let r = rewriteClosurePairs ctx sc st fs
    in { st: r.st, expr: GoRecordDict ty r.xs }
  GoRecordUpdateDict b fs ->
    let
      rb = rewriteClosureExpr ctx sc st b
      rf = rewriteClosurePairs ctx sc rb.st fs
    in { st: rf.st, expr: GoRecordUpdateDict rb.expr rf.xs }
  GoRecordUpdateStatic b sz u1 u2 ->
    let
      rb = rewriteClosureExpr ctx sc st b
      r1 = rewriteClosurePairs ctx sc rb.st u1
      r2 = rewriteClosurePairs ctx sc r1.st u2
    in { st: r2.st, expr: GoRecordUpdateStatic rb.expr sz r1.xs r2.xs }
  GoRecordUpdateNative ty b fs ->
    let
      rb = rewriteClosureExpr ctx sc st b
      rf = rewriteClosurePairs ctx sc rb.st fs
    in { st: rf.st, expr: GoRecordUpdateNative ty rb.expr rf.xs }
  GoIIFE k b body ->
    let
      rb = rewriteClosureExpr ctx sc st b
      isInt = isGuaranteedInt64Expr ctx.fnRetMap sc.int64Locals rb.expr
      innerSc = if isInt then addTypedLocal ctx.mutated k TypeInt64 sc else addNonInt64Local k sc
      rbody = rewriteClosureExpr ctx innerSc rb.st body
    in { st: rbody.st, expr: GoIIFE k rb.expr rbody.expr }
  GoLetRec bs body ->
    let
      innerSc = foldl (\s (Tuple k _) -> addNonInt64Local k s) sc bs
      rbs = rewriteClosurePairs ctx innerSc st bs
      rbody = rewriteClosureExpr ctx innerSc rbs.st body
    in { st: rbody.st, expr: GoLetRec rbs.xs rbody.expr }
  GoRecordAccess o f -> wrap1 (\x -> GoRecordAccess x f) o
  GoStructAccess o f -> wrap1 (\x -> GoStructAccess x f) o
  GoRecordFieldAccess o f -> wrap1 (\x -> GoRecordFieldAccess x f) o
  GoRecordAccessStatic o sz i -> wrap1 (\x -> GoRecordAccessStatic x sz i) o
  GoConstructor tag sym tys args -> wrapMany (GoConstructor tag sym tys) args
  GoConstructorDict tag args -> wrapMany (GoConstructorDict tag) args
  GoConstructorAccess o sym tys i b -> wrap1 (\x -> GoConstructorAccess x sym tys i b) o
  GoBranch bs def ->
    let
      rbs = foldl
        (\acc (Tuple c v) ->
          let
            rc = rewriteClosureExpr ctx sc acc.st c
            rv = rewriteClosureExpr ctx sc rc.st v
          in { st: rv.st, xs: Array.snoc acc.xs (Tuple rc.expr rv.expr) })
        { st, xs: [] }
        bs
      rdef = rewriteClosureExpr ctx sc rbs.st def
    in { st: rdef.st, expr: GoBranch rbs.xs rdef.expr }
  GoBinOp op l r -> wrap2 (GoBinOp op) l r
  GoPrefixOp op e -> wrap1 (GoPrefixOp op) e
  GoTypeAssertion e ty -> wrap1 (\x -> GoTypeAssertion x ty) e
  GoIndex e i -> wrap2 GoIndex e i
  GoBoxStructPointer h e -> wrap1 (GoBoxStructPointer h) e
  GoBoxIntArray e -> wrap1 GoBoxIntArray e
  GoUnboxIntArray e -> wrap1 GoUnboxIntArray e
  GoFreshFilterArray e -> wrap1 GoFreshFilterArray e
  GoStructValue n tys args -> wrapMany (GoStructValue n tys) args
  other -> { st, expr: other }
  where
  wrap1 mk e =
    let res = rewriteClosureExpr ctx sc st e
    in { st: res.st, expr: mk res.expr }

  wrap2 mk a b =
    let
      ra = rewriteClosureExpr ctx sc st a
      rb = rewriteClosureExpr ctx sc ra.st b
    in { st: rb.st, expr: mk ra.expr rb.expr }

  wrapMany mk xs =
    let res = rewriteClosureMany ctx sc st xs
    in { st: res.st, expr: mk res.xs }

  wrapStmts mk ss =
    let res = rewriteClosureStmts ctx [ sc ] st ss
    in { st: res.st, expr: mk res.ss }

--------------------------------------------------------------------------------
-- Nested ADT Struct Coalescing
--------------------------------------------------------------------------------

collectTypeImports :: GoType -> Set String -> Set String
collectTypeImports ty acc = case ty of
  TypeValue -> Set.insert "gopurs/output/gopurs_runtime" acc
  TypeStructPointer p -> foldl (flip collectTypeImports) acc p.typeArgs
  TypeRecord fields -> foldl (\a (Tuple _ t) -> collectTypeImports t a) acc fields
  TypeInterface name -> foldl (flip Set.insert) acc (referencedImports name)
  TypePointer inner -> collectTypeImports inner acc
  TypeNativeArray inner -> collectTypeImports inner acc
  TypeFunc args ret -> collectTypeImports ret (foldl (flip collectTypeImports) acc args)
  TypeResults results -> foldl (flip collectTypeImports) acc results
  TypeStructValue _ fields -> foldl (flip collectTypeImports) acc fields
  TypeChurchSum _ slots -> foldl (flip collectTypeImports) acc slots
  _ -> acc

maxCoalesceNodes :: Int
maxCoalesceNodes = 8

type PackAccum =
  { fields :: Array String
  , imports :: Set String
  , stmts :: Array GoExpr
  }

coalesceAdtDecls :: Array GoDecl -> Array GoDecl
coalesceAdtDecls = map case _ of
  GoFunctionDecl fn ->
    let r = coalesceExpr 0 fn.body
    in GoFunctionDecl (fn { body = r.expr })
  other -> other

coalesceMany :: Int -> Array GoExpr -> { nextId :: Int, xs :: Array GoExpr }
coalesceMany id = foldl
  (\acc x ->
    let r = coalesceExpr acc.nextId x
    in { nextId: r.nextId, xs: Array.snoc acc.xs r.expr })
  { nextId: id, xs: [] }

coalescePairs :: forall k. Int -> Array (Tuple k GoExpr) -> { nextId :: Int, xs :: Array (Tuple k GoExpr) }
coalescePairs id = foldl
  (\acc (Tuple k v) ->
    let r = coalesceExpr acc.nextId v
    in { nextId: r.nextId, xs: Array.snoc acc.xs (Tuple k r.expr) })
  { nextId: id, xs: [] }

coalesceStmts :: Int -> Array GoExpr -> { nextId :: Int, ss :: Array GoExpr }
coalesceStmts id = foldl
  (\acc stmt ->
    let r = coalesceStmt acc.nextId stmt
    in { nextId: r.nextId, ss: acc.ss <> r.stmts })
  { nextId: id, ss: [] }

coalesceStmt :: Int -> GoExpr -> { nextId :: Int, stmts :: Array GoExpr }
coalesceStmt id stmt = case stmt of
  GoReturn rhs -> packStmt GoReturn rhs
  GoAssign name rhs -> packStmt (GoAssign name) rhs
  GoMutate name rhs -> packStmt (GoMutate name) rhs
  GoBlock inner ->
    let r = coalesceStmts id inner
    in { nextId: r.nextId, stmts: [ GoBlock r.ss ] }
  GoIfElse c y n ->
    let
      rc = coalesceExpr id c
      ry = coalesceStmts rc.nextId y
      rn = coalesceStmts ry.nextId n
    in { nextId: rn.nextId, stmts: [ GoIfElse rc.expr ry.ss rn.ss ] }
  GoFor lbl inner ->
    let r = coalesceStmts id inner
    in { nextId: r.nextId, stmts: [ GoFor lbl r.ss ] }
  GoForRange hdr inner ->
    let r = coalesceStmts id inner
    in { nextId: r.nextId, stmts: [ GoForRange hdr r.ss ] }
  other ->
    let r = coalesceExpr id other
    in { nextId: r.nextId, stmts: [ r.expr ] }
  where
  packStmt mk rhs =
    let rRhs = coalesceExpr id rhs
    in case tryPackRoot rRhs.nextId rRhs.expr of
      Just packed -> { nextId: packed.nextId, stmts: packed.prefix <> [ mk packed.expr ] }
      Nothing -> { nextId: rRhs.nextId, stmts: [ mk rRhs.expr ] }

coalesceExpr :: Int -> GoExpr -> { nextId :: Int, expr :: GoExpr }
coalesceExpr id expr = case expr of
  GoBlock ss -> wrapStmts GoBlock ss
  GoIfElse c y n ->
    let
      rc = coalesceExpr id c
      ry = coalesceStmts rc.nextId y
      rn = coalesceStmts ry.nextId n
    in { nextId: rn.nextId, expr: GoIfElse rc.expr ry.ss rn.ss }
  GoFor lbl ss -> wrapStmts (GoFor lbl) ss
  GoForRange hdr ss -> wrapStmts (GoForRange hdr) ss
  GoFuncBlock ps ss rt -> wrapStmts (\xs -> GoFuncBlock ps xs rt) ss
  GoFuncLit ps ss ret rt ->
    let rs = coalesceStmts id (Array.snoc ss (GoReturn ret))
    in
      if rs.nextId == id then
        let
          r1 = coalesceStmts id ss
          r2 = coalesceExpr r1.nextId ret
        in { nextId: r2.nextId, expr: GoFuncLit ps r1.ss r2.expr rt }
      else
        { nextId: rs.nextId, expr: GoFuncBlock ps rs.ss rt }
  GoCall fn args ->
    let
      rf = coalesceExpr id fn
      ra = coalesceMany rf.nextId args
    in { nextId: ra.nextId, expr: GoCall rf.expr ra.xs }
  GoTypeApply fn tys -> wrap1 (\f -> GoTypeApply f tys) fn
  GoSelector o f -> wrap1 (\x -> GoSelector x f) o
  GoReturn e -> wrap1 GoReturn e
  GoAssign k e -> wrap1 (GoAssign k) e
  GoMutate k e -> wrap1 (GoMutate k) e
  GoRecordDict ty fs ->
    let res = coalescePairs id fs
    in { nextId: res.nextId, expr: GoRecordDict ty res.xs }
  GoRecordUpdateDict b fs ->
    let
      rb = coalesceExpr id b
      rf = coalescePairs rb.nextId fs
    in { nextId: rf.nextId, expr: GoRecordUpdateDict rb.expr rf.xs }
  GoRecordUpdateStatic b sz u1 u2 ->
    let
      rb = coalesceExpr id b
      r1 = coalescePairs rb.nextId u1
      r2 = coalescePairs r1.nextId u2
    in { nextId: r2.nextId, expr: GoRecordUpdateStatic rb.expr sz r1.xs r2.xs }
  GoRecordUpdateNative ty b fs ->
    let
      rb = coalesceExpr id b
      rf = coalescePairs rb.nextId fs
    in { nextId: rf.nextId, expr: GoRecordUpdateNative ty rb.expr rf.xs }
  GoIIFE k b body -> wrap2 (GoIIFE k) b body
  GoLetRec bs body ->
    let
      rbs = coalescePairs id bs
      rbody = coalesceExpr rbs.nextId body
    in { nextId: rbody.nextId, expr: GoLetRec rbs.xs rbody.expr }
  GoRecordAccess o f -> wrap1 (\x -> GoRecordAccess x f) o
  GoStructAccess o f -> wrap1 (\x -> GoStructAccess x f) o
  GoRecordFieldAccess o f -> wrap1 (\x -> GoRecordFieldAccess x f) o
  GoRecordAccessStatic o sz i -> wrap1 (\x -> GoRecordAccessStatic x sz i) o
  GoConstructor tag sym tys args -> wrapMany (GoConstructor tag sym tys) args
  GoConstructorDict tag args -> wrapMany (GoConstructorDict tag) args
  GoConstructorAccess o sym tys i b -> wrap1 (\x -> GoConstructorAccess x sym tys i b) o
  GoBranch bs def ->
    let
      rbs = foldl
        (\acc (Tuple c v) ->
          let
            rc = coalesceExpr acc.nextId c
            rv = coalesceExpr rc.nextId v
          in { nextId: rv.nextId, xs: Array.snoc acc.xs (Tuple rc.expr rv.expr) })
        { nextId: id, xs: [] }
        bs
      rdef = coalesceExpr rbs.nextId def
    in { nextId: rdef.nextId, expr: GoBranch rbs.xs rdef.expr }
  GoBinOp op l r -> wrap2 (GoBinOp op) l r
  GoPrefixOp op e -> wrap1 (GoPrefixOp op) e
  GoTypeAssertion e ty -> wrap1 (\x -> GoTypeAssertion x ty) e
  GoIndex e i -> wrap2 GoIndex e i
  GoBoxStructPointer h e -> wrap1 (GoBoxStructPointer h) e
  GoBoxIntArray e -> wrap1 GoBoxIntArray e
  GoUnboxIntArray e -> wrap1 GoUnboxIntArray e
  GoFreshFilterArray e -> wrap1 GoFreshFilterArray e
  GoStructValue n tys args -> wrapMany (GoStructValue n tys) args
  other -> { nextId: id, expr: other }
  where
  wrap1 :: (GoExpr -> GoExpr) -> GoExpr -> { nextId :: Int, expr :: GoExpr }
  wrap1 mk e =
    let res = coalesceExpr id e
    in { nextId: res.nextId, expr: mk res.expr }

  wrap2 :: (GoExpr -> GoExpr -> GoExpr) -> GoExpr -> GoExpr -> { nextId :: Int, expr :: GoExpr }
  wrap2 mk a b =
    let
      ra = coalesceExpr id a
      rb = coalesceExpr ra.nextId b
    in { nextId: rb.nextId, expr: mk ra.expr rb.expr }

  wrapMany :: (Array GoExpr -> GoExpr) -> Array GoExpr -> { nextId :: Int, expr :: GoExpr }
  wrapMany mk xs =
    let res = coalesceMany id xs
    in { nextId: res.nextId, expr: mk res.xs }

  wrapStmts :: (Array GoExpr -> GoExpr) -> Array GoExpr -> { nextId :: Int, expr :: GoExpr }
  wrapStmts mk ss =
    let res = coalesceStmts id ss
    in { nextId: res.nextId, expr: mk res.ss }

tryPackRoot :: Int -> GoExpr -> Maybe { nextId :: Int, prefix :: Array GoExpr, expr :: GoExpr }
tryPackRoot id rootExpr
  | not (isEligibleCtorRoot rootExpr) = Nothing
  | otherwise =
      let
        packVar = "__adt_pack_" <> show id
        initAcc = { fields: [], imports: Set.empty, stmts: [] }
        res = packNode packVar initAcc rootExpr
      in
        if Array.length res.acc.fields < 2 then
          Nothing
        else
          let
            structDecl = packVar <> " := new(struct{ " <> String.joinWith "; " res.acc.fields <> " })"
            allocStmt = GoRaw { text: structDecl, imports: Array.fromFoldable res.acc.imports }
          in
            Just
              { nextId: id + 1
              , prefix: Array.cons allocStmt res.acc.stmts
              , expr: res.expr
              }

isEligibleCtor :: String -> GoSymbol -> Array GoType -> Array GoExpr -> Boolean
isEligibleCtor _ _ typeArgs args =
  not (Array.null args) && not (Array.any hasGenericParam typeArgs)

isEligibleCtorRoot :: GoExpr -> Boolean
isEligibleCtorRoot = case _ of
  GoBoxStructPointer _ (GoConstructor tag sym typeArgs args) ->
    isEligibleCtor tag sym typeArgs args
  GoConstructor tag sym typeArgs args ->
    isEligibleCtor tag sym typeArgs args
  _ -> false

-- | Walk a constructor tree in exact left-to-right operand order, assigning
-- | each packed node's `Rc` and `V0..V(k-1)` fields directly into `packVar`.
packNode :: String -> PackAccum -> GoExpr -> { acc :: PackAccum, expr :: GoExpr }
packNode packVar acc expr
  | Array.length acc.fields >= maxCoalesceNodes = { acc, expr }
  | otherwise = case expr of
      GoBoxStructPointer hash (GoConstructor tag sym typeArgs args)
        | isEligibleCtor tag sym typeArgs args ->
            let r = packCtor packVar acc tag sym typeArgs args
            in { acc: r.acc, expr: GoBoxStructPointer hash r.ptrExpr }
      GoConstructor tag sym typeArgs args
        | isEligibleCtor tag sym typeArgs args ->
            let r = packCtor packVar acc tag sym typeArgs args
            in { acc: r.acc, expr: r.ptrExpr }
      _ ->
        { acc, expr }

packCtor
  :: String
  -> PackAccum
  -> String
  -> GoSymbol
  -> Array GoType
  -> Array GoExpr
  -> { acc :: PackAccum, ptrExpr :: GoExpr }
packCtor packVar acc tag sym typeArgs args =
  let
    slotIdx = Array.length acc.fields
    fieldName = "F" <> show slotIdx
    ctorTyStr = structTypeName sym.name typeArgs
    imports1 = foldl (flip collectTypeImports) acc.imports typeArgs
    rcStmt = if tag == "" then [] else [ rawGo (packVar <> "." <> fieldName <> ".Rc = 1") ]
    acc1 =
      { fields: Array.snoc acc.fields (fieldName <> " " <> ctorTyStr)
      , imports: imports1
      , stmts: acc.stmts <> rcStmt
      }
    acc2 = foldl
      (\a (Tuple j arg) ->
        let
          child = packNode packVar a arg
          assignField = GoMutate (packVar <> "." <> fieldName <> ".V" <> show j) child.expr
        in
          child.acc { stmts = Array.snoc child.acc.stmts assignField })
      acc1
      (Array.mapWithIndex Tuple args)
  in
    { acc: acc2
    , ptrExpr: rawGo ("&" <> packVar <> "." <> fieldName)
    }
