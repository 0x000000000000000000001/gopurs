module Gopurs.Opt.Linear.OwnedListLoops
  ( optimizeDecls
  , optimizeExpr
  , module AsciiVersionExport
  ) where

import Prelude
import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..))
import Gopurs.Opt.Linear.OwnedListLoops.AsciiHoist (hoistStringIsASCIIWithInfo)
import Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion (AnalyzedDecl, propagateAsciiDecls)
import Gopurs.Opt.Linear.OwnedListLoops.Common (ConsStructCatalog, NilInitInfo, applyOwnedReverse, collectConsStructCatalog, defaultConsStructCatalog, parseIterBinding, parseNilLoopInit, parseVarDeclName, prependStmts, stmtsMentionIdent)
import Gopurs.Opt.Linear.OwnedListLoops.FifoQueue (FifoPopHelper, applyFifoQueueRingBuffer, collectFifoPopHelpers, parseQueueIterBinding)
import Gopurs.Opt.Linear.OwnedListLoops.FoldElim (eliminateDeadFoldlAccs, fuseOrdMapSingletonInits)
import Gopurs.Opt.Linear.OwnedListLoops.LifoStack (applyLifoOverlay)
import Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion (versionAsciiLoops) as AsciiVersionExport

optimizeDecls :: CodegenMetadata -> Array GoDecl -> Array GoDecl
optimizeDecls metadata decls =
  let
    consCatalog = collectConsStructCatalog decls
    fifoPopHelpers = collectFifoPopHelpers decls
    analyzed = map (optimizeDeclWithAscii metadata consCatalog fifoPopHelpers) decls
  in
    propagateAsciiDecls analyzed
optimizeDeclWithAscii :: CodegenMetadata -> ConsStructCatalog -> Map String FifoPopHelper -> GoDecl -> AnalyzedDecl
optimizeDeclWithAscii metadata consCatalog fifoPopHelpers = case _ of
  GoFunctionDecl fn ->
    let
      body1 = optimizeExprWithInits metadata consCatalog fifoPopHelpers Map.empty fn.body
      hoisted = hoistStringIsASCIIWithInfo fn.params body1
      finalBody =
        if Array.null hoisted.hoistParams then hoisted.bodyNoPreamble
        else prependStmts hoisted.preamble hoisted.bodyNoPreamble
    in
      { decl: GoFunctionDecl (fn { body = finalBody })
      , ascii:
          if Array.null hoisted.hoistParams then Nothing
          else Just { name: fn.name, params: fn.params, result: fn.result, hoisted }
      }
  GoCachedValue binding ->
    { decl: GoCachedValue (binding { expression = optimizeExprWithInits metadata consCatalog fifoPopHelpers Map.empty binding.expression })
    , ascii: Nothing
    }
  other ->
    { decl: other, ascii: Nothing }
optimizeExpr :: CodegenMetadata -> GoExpr -> GoExpr
optimizeExpr metadata = optimizeExprWithInits metadata defaultConsStructCatalog Map.empty Map.empty
optimizeExprWithInits :: CodegenMetadata -> ConsStructCatalog -> Map String FifoPopHelper -> Map String NilInitInfo -> GoExpr -> GoExpr
optimizeExprWithInits metadata consCatalog fifoPopHelpers outerNilInits = go
  where
  go = case _ of
    GoBlock stmts ->
      GoBlock (optimizeBlockStmts metadata consCatalog fifoPopHelpers outerNilInits stmts)
    GoFor label stmts ->
      optimizeLoop metadata consCatalog fifoPopHelpers outerNilInits label stmts
    GoIfElse c y n ->
      GoIfElse (go c) (optimizeBlockStmts metadata consCatalog fifoPopHelpers Map.empty y) (optimizeBlockStmts metadata consCatalog fifoPopHelpers Map.empty n)
    GoForRange h inner ->
      GoForRange h (optimizeBlockStmts metadata consCatalog fifoPopHelpers Map.empty inner)
    GoReturn e -> GoReturn (go e)
    GoAssign k e -> GoAssign k (go e)
    GoMutate k e -> GoMutate k (go e)
    GoCall fn args -> GoCall (go fn) (map go args)
    GoTypeApply fn tys -> GoTypeApply (go fn) tys
    GoSelector e f -> GoSelector (go e) f
    GoFuncBlock ps body rt -> GoFuncBlock ps (optimizeBlockStmts metadata consCatalog fifoPopHelpers Map.empty body) rt
    GoFuncLit ps body ret rt -> GoFuncLit ps (optimizeBlockStmts metadata consCatalog fifoPopHelpers Map.empty body) (go ret) rt
    GoConstructor tag sym tys args -> GoConstructor tag sym tys (map go args)
    GoConstructorDict tag args -> GoConstructorDict tag (map go args)
    GoConstructorAccess e sym tys i b -> GoConstructorAccess (go e) sym tys i b
    GoBoxStructPointer h e -> GoBoxStructPointer h (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoStructValue n tys args -> GoStructValue n tys (map go args)
    GoRecordDict ty props -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateNative ty orig props -> GoRecordUpdateNative ty (go orig) (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateDict orig props -> GoRecordUpdateDict (go orig) (map (\(Tuple k v) -> Tuple k (go v)) props)
    GoRecordUpdateStatic orig sz u1 u2 ->
      GoRecordUpdateStatic (go orig) sz
        (map (\(Tuple k v) -> Tuple k (go v)) u1)
        (map (\(Tuple k v) -> Tuple k (go v)) u2)
    GoRecordAccess e f -> GoRecordAccess (go e) f
    GoStructAccess e f -> GoStructAccess (go e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (go e) f
    GoRecordAccessStatic e sz idx -> GoRecordAccessStatic (go e) sz idx
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoIndex e i -> GoIndex (go e) (go i)
    GoIIFE k b body -> GoIIFE k (go b) (go body)
    GoLetRec binds body -> GoLetRec (map (\(Tuple k v) -> Tuple k (go v)) binds) (go body)
    GoBranch bs d -> GoBranch (map (\(Tuple c v) -> Tuple (go c) (go v)) bs) (go d)
    other -> other
optimizeBlockStmts :: CodegenMetadata -> ConsStructCatalog -> Map String FifoPopHelper -> Map String NilInitInfo -> Array GoExpr -> Array GoExpr
optimizeBlockStmts metadata consCatalog fifoPopHelpers initialNilInits stmts =
  fuseOrdMapSingletonInits ((foldl step { nilInits: initialNilInits, out: [] } stmts).out)
  where
  step acc stmt = case stmt of
    GoMutate lhs rhs ->
      let
        rhs' = optimizeExprWithInits metadata consCatalog fifoPopHelpers Map.empty rhs
        nilInits' = case parseNilLoopInit consCatalog lhs rhs' of
          Just (Tuple lpName info) -> Map.insert lpName info acc.nilInits
          Nothing -> case parseVarDeclName lhs of
            Just name -> Map.delete name acc.nilInits
            Nothing -> Map.delete lhs acc.nilInits
      in
        { nilInits: nilInits', out: Array.snoc acc.out (GoMutate lhs rhs') }
    GoFor label bodyStmts ->
      let
        -- Only allow in-place reverse when the loop variable is not read after the loop.
        afterIdx = Array.length acc.out + 1
        afterStmts = Array.drop afterIdx stmts
        safeInits = Map.filterWithKey (\lpName _ -> not (stmtsMentionIdent lpName afterStmts)) acc.nilInits
        opt = optimizeLoop metadata consCatalog fifoPopHelpers safeInits label bodyStmts
      in
        { nilInits: Map.empty, out: Array.snoc acc.out opt }
    other ->
      let
        afterIdx = Array.length acc.out + 1
        afterStmts = Array.drop afterIdx stmts
        safeInits = Map.filterWithKey (\lpName _ -> not (stmtsMentionIdent lpName afterStmts)) acc.nilInits
      in
        { nilInits: acc.nilInits, out: Array.snoc acc.out (optimizeExprWithInits metadata consCatalog fifoPopHelpers safeInits other) }
optimizeLoop :: CodegenMetadata -> ConsStructCatalog -> Map String FifoPopHelper -> Map String NilInitInfo -> String -> Array GoExpr -> GoExpr
optimizeLoop metadata consCatalog fifoPopHelpers nilInits label rawStmts =
  let
    -- First recursively optimize any nested loops inside non-loop blocks/closures.
    stmts0 = map (\s -> case s of
      GoFor _ _ -> optimizeExprWithInits metadata consCatalog fifoPopHelpers Map.empty s
      _ -> s) rawStmts
    iterVars = Array.mapMaybe (parseIterBinding consCatalog) (Array.take 24 stmts0)
    queueVars = Array.mapMaybe parseQueueIterBinding (Array.take 24 stmts0)
    -- Pass 1: Owned in-place List.reverse on nil-initialized accumulator lists.
    stmts1 = foldl (applyOwnedReverse nilInits label) stmts0 iterVars
    -- Pass 2: Non-escaping LIFO worklist overlay stack.
    res2 = foldl (applyLifoOverlay metadata nilInits label) { preDecls: [], stmts: stmts1 } iterVars
    -- Pass 3: Non-escaping 2-list FIFO queue ring buffer.
    res3 = foldl (applyFifoQueueRingBuffer fifoPopHelpers) res2 queueVars
    -- Pass 4: Eliminate dead record foldl accumulators left behind by linear tx / worklist passes.
    stmts4 = eliminateDeadFoldlAccs res3.stmts
  in
    if Array.null res3.preDecls then
      GoFor label stmts4
    else
      GoBlock (res3.preDecls <> [ GoFor label stmts4 ])
