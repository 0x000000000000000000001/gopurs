module Gopurs.SlabLoops
  ( optimize
  , optimizeRecursive
  , hasContinue
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo, structTypeName)
import Gopurs.GoSymbol (GoReference(..), GoSymbol, generated)

-- General geometric slab allocation for pointer ADT constructors allocated inside
-- TCO `GoFor` loops and non-TCO self-recursive functions (e.g. Cons cells, Tree
-- nodes, AST builders, Endo workers).
-- Amortizes Go `runtime.newobject` calls by up to 1024x and lays out nodes
-- contiguously for linear cache-line traversal while preserving identical
-- `*Constructor_...` pointer identity, Rc=1, and GC semantics.

type SlabState =
  { slabs :: Map String Int
  , slabTypes :: Array String
  , decls :: Array GoExpr
  , nextPtr :: Int
  , pointerMode :: Boolean
  }

optimize :: GoExpr -> GoExpr
optimize = case _ of
  GoFor label stmts -> optimizeFor label stmts
  GoBlock stmts -> GoBlock (map optimize stmts)
  other -> other

hasContinue :: String -> Array GoExpr -> Boolean
hasContinue label = Array.any go
  where
  needle = Pattern ("continue " <> label)
  go = case _ of
    GoContinue target -> target == label
    GoBlock inner -> Array.any go inner
    GoIfElse _ yes no -> Array.any go yes || Array.any go no
    GoFor _ inner -> Array.any go inner
    GoForRange _ inner -> Array.any go inner
    GoRaw code -> String.contains needle code.text
    _ -> false

optimizeFor :: String -> Array GoExpr -> GoExpr
optimizeFor label stmts =
  if not (hasContinue label stmts) then
    GoFor label stmts
  else
    let
      initial = { slabs: Map.empty, slabTypes: [], decls: [], nextPtr: 0, pointerMode: false }
      res = rewriteStmts initial stmts
    in
      if Array.null res.state.decls then
        GoFor label stmts
      else
        GoBlock (res.state.decls <> [ GoFor label res.stmts ])

-- | General geometric slab allocation for non-TCO self-recursive functions.
-- | When a self-recursive `GoFunctionDecl` allocates 1..3 pointer ADT types
-- | outside escaping closures and never uses its own symbol as a first-class
-- | value or inside an escaping closure, splits out `<worker>___gopurs_rslab`
-- | taking a single stack-allocated slab state pointer `__rslab *struct{...}`
-- | and leaves `<worker>` as a thin wrapper. Small/single-node calls pay only
-- | `new(T)` (zero slab over-allocation) because every slab starts at cap = 1.
optimizeRecursive
  :: String
  -> String
  -> String
  -> Array (Tuple String GoType)
  -> GoType
  -> GoExpr
  -> Maybe (Array GoDecl)
optimizeRecursive modNameStr workerName rslabName params resultType body
  | Array.any (\(Tuple p _) -> p == "__rslab") params = Nothing
  | hasAnyLoop body = Nothing
  | otherwise = do
      let arity = Array.length params
      let rslabSym = generated modNameStr rslabName
      rewrittenCalls <- rewriteDirectSelfCalls workerName arity rslabSym body
      if rewrittenCalls.count < 1 then
        Nothing
      else
        let
          initial = { slabs: Map.empty, slabTypes: [], decls: [], nextPtr: 0, pointerMode: true }
          bodyStmts = case rewrittenCalls.expr of
            GoBlock stmts -> stmts
            other -> [ other ]
          res = rewriteStmts initial bodyStmts
          slabCount = Array.length res.state.slabTypes
        in
          if slabCount < 1 || slabCount > 3 then
            Nothing
          else
            let
              structFields = String.joinWith "; "
                (Array.mapWithIndex
                  (\i t -> "s" <> show i <> " []" <> t <> "; i" <> show i <> " int; c" <> show i <> " int")
                  res.state.slabTypes)
              structInit = String.joinWith ", "
                (Array.mapWithIndex (\i _ -> "c" <> show i <> ": 1") res.state.slabTypes)
              structTypeStr = "struct{ " <> structFields <> " }"
              rslabParamTy = TypeInterface ("*" <> structTypeStr)
              rslabParams = Array.snoc params (Tuple "__rslab" rslabParamTy)
              rslabDecl = GoFunctionDecl
                { name: rslabSym
                , params: rslabParams
                , result: resultType
                , body: GoBlock res.stmts
                }
              wrapperParams = Array.mapWithIndex
                (\i (Tuple p ty) -> Tuple (if p == "_" then "__rslab_arg_" <> show i else p) ty)
                params
              wrapperArgs = map (GoVar <<< fst) wrapperParams <> [ rawGo "&__rslab" ]
              wrapperBody = GoBlock
                [ rawGo ("__rslab := " <> structTypeStr <> "{" <> structInit <> "}")
                , GoReturn (GoCall (GoRef (SymbolReference rslabSym)) wrapperArgs)
                ]
              wrapperDecl = GoFunctionDecl
                { name: generated modNameStr workerName
                , params: wrapperParams
                , result: resultType
                , body: wrapperBody
                }
            in
              Just [ rslabDecl, wrapperDecl ]

hasAnyLoop :: GoExpr -> Boolean
hasAnyLoop = case _ of
  GoFor _ _ -> true
  GoBlock stmts -> Array.any hasAnyLoop stmts
  GoIfElse _ y n -> Array.any hasAnyLoop y || Array.any hasAnyLoop n
  GoForRange _ inner -> Array.any hasAnyLoop inner
  _ -> false

-- Rewrite every synchronous direct self-call `workerName(a1..ak)` into
-- `rslabSym(a1..ak, __rslab)`. Rejects (`Nothing`) if `workerName` escapes
-- as a value, appears in raw code, or is called inside a non-synchronous closure.
rewriteDirectSelfCalls :: String -> Int -> GoSymbol -> GoExpr -> Maybe { expr :: GoExpr, count :: Int }
rewriteDirectSelfCalls workerName arity rslabSym = go false
  where
  workerPattern = Pattern workerName

  goMany inClosure exprs = do
    results <- traverse (go inClosure) exprs
    Just
      { exprs: map _.expr results
      , count: foldl (\c r -> c + r.count) 0 results
      }

  goProps inClosure props = do
    results <- traverse (\(Tuple k v) -> (\r -> Tuple (Tuple k r.expr) r.count) <$> go inClosure v) props
    Just
      { props: map fst results
      , count: foldl (\c (Tuple _ n) -> c + n) 0 results
      }

  go inClosure = case _ of
    GoVar v ->
      if v == workerName then Nothing else Just { expr: GoVar v, count: 0 }
    GoRef ref -> case ref of
      SymbolReference sym | sym.name == workerName -> Nothing
      LocalReference v | v == workerName -> Nothing
      _ -> Just { expr: GoRef ref, count: 0 }
    GoRaw code ->
      if String.contains workerPattern code.text then Nothing
      else Just { expr: GoRaw code, count: 0 }
    GoCall (GoRef (SymbolReference sym)) args | sym.name == workerName ->
      if inClosure || Array.length args /= arity then
        Nothing
      else do
        rArgs <- goMany inClosure args
        Just
          { expr: GoCall (GoRef (SymbolReference rslabSym)) (Array.snoc rArgs.exprs (GoVar "__rslab"))
          , count: rArgs.count + 1
          }
    GoCall (GoFuncBlock [] body retType) [] -> do
      rBody <- goMany inClosure body
      Just { expr: GoCall (GoFuncBlock [] rBody.exprs retType) [], count: rBody.count }
    GoCall (GoFuncLit [] body retExpr retType) [] -> do
      rBody <- goMany inClosure body
      rRet <- go inClosure retExpr
      Just { expr: GoCall (GoFuncLit [] rBody.exprs rRet.expr retType) [], count: rBody.count + rRet.count }
    GoFuncBlock ps body retType -> do
      rBody <- goMany true body
      Just { expr: GoFuncBlock ps rBody.exprs retType, count: rBody.count }
    GoFuncLit ps body retExpr retType -> do
      rBody <- goMany true body
      rRet <- go true retExpr
      Just { expr: GoFuncLit ps rBody.exprs rRet.expr retType, count: rBody.count + rRet.count }
    GoCall fn args -> do
      rFn <- go inClosure fn
      rArgs <- goMany inClosure args
      Just { expr: GoCall rFn.expr rArgs.exprs, count: rFn.count + rArgs.count }
    GoTypeApply fn tys -> do
      rFn <- go inClosure fn
      Just { expr: GoTypeApply rFn.expr tys, count: rFn.count }
    GoSelector e f -> do
      r <- go inClosure e
      Just { expr: GoSelector r.expr f, count: r.count }
    GoBlock stmts -> do
      r <- goMany inClosure stmts
      Just { expr: GoBlock r.exprs, count: r.count }
    GoReturn e -> do
      r <- go inClosure e
      Just { expr: GoReturn r.expr, count: r.count }
    GoAssign k e -> do
      r <- go inClosure e
      Just { expr: GoAssign k r.expr, count: r.count }
    GoMutate k e -> do
      r <- go inClosure e
      Just { expr: GoMutate k r.expr, count: r.count }
    GoIfElse c y n -> do
      rc <- go inClosure c
      ry <- goMany inClosure y
      rn <- goMany inClosure n
      Just { expr: GoIfElse rc.expr ry.exprs rn.exprs, count: rc.count + ry.count + rn.count }
    GoForRange h inner -> do
      r <- goMany inClosure inner
      Just { expr: GoForRange h r.exprs, count: r.count }
    GoConstructor tag sym tys args -> do
      r <- goMany inClosure args
      Just { expr: GoConstructor tag sym tys r.exprs, count: r.count }
    GoConstructorDict tag args -> do
      r <- goMany inClosure args
      Just { expr: GoConstructorDict tag r.exprs, count: r.count }
    GoConstructorAccess e sym tys i b -> do
      r <- go inClosure e
      Just { expr: GoConstructorAccess r.expr sym tys i b, count: r.count }
    GoBoxStructPointer h e -> do
      r <- go inClosure e
      Just { expr: GoBoxStructPointer h r.expr, count: r.count }
    GoBoxIntArray e -> do
      r <- go inClosure e
      Just { expr: GoBoxIntArray r.expr, count: r.count }
    GoUnboxIntArray e -> do
      r <- go inClosure e
      Just { expr: GoUnboxIntArray r.expr, count: r.count }
    GoFreshFilterArray e -> do
      r <- go inClosure e
      Just { expr: GoFreshFilterArray r.expr, count: r.count }
    GoStructValue n tys args -> do
      r <- goMany inClosure args
      Just { expr: GoStructValue n tys r.exprs, count: r.count }
    GoRecordDict ty props -> do
      r <- goProps inClosure props
      Just { expr: GoRecordDict ty r.props, count: r.count }
    GoRecordUpdateNative ty orig props -> do
      ro <- go inClosure orig
      rp <- goProps inClosure props
      Just { expr: GoRecordUpdateNative ty ro.expr rp.props, count: ro.count + rp.count }
    GoRecordUpdateDict orig props -> do
      ro <- go inClosure orig
      rp <- goProps inClosure props
      Just { expr: GoRecordUpdateDict ro.expr rp.props, count: ro.count + rp.count }
    GoRecordUpdateStatic orig sz updates fb -> do
      ro <- go inClosure orig
      ru <- traverse (\(Tuple idx v) -> (\r -> Tuple (Tuple idx r.expr) r.count) <$> go inClosure v) updates
      rf <- goProps inClosure fb
      Just
        { expr: GoRecordUpdateStatic ro.expr sz (map fst ru) rf.props
        , count: ro.count + foldl (\c (Tuple _ n) -> c + n) 0 ru + rf.count
        }
    GoRecordAccess e f -> do
      r <- go inClosure e
      Just { expr: GoRecordAccess r.expr f, count: r.count }
    GoStructAccess e f -> do
      r <- go inClosure e
      Just { expr: GoStructAccess r.expr f, count: r.count }
    GoRecordFieldAccess e f -> do
      r <- go inClosure e
      Just { expr: GoRecordFieldAccess r.expr f, count: r.count }
    GoRecordAccessStatic e sz idx -> do
      r <- go inClosure e
      Just { expr: GoRecordAccessStatic r.expr sz idx, count: r.count }
    GoBinOp op l r -> do
      rl <- go inClosure l
      rr <- go inClosure r
      Just { expr: GoBinOp op rl.expr rr.expr, count: rl.count + rr.count }
    GoPrefixOp op e -> do
      r <- go inClosure e
      Just { expr: GoPrefixOp op r.expr, count: r.count }
    GoTypeAssertion e ty -> do
      r <- go inClosure e
      Just { expr: GoTypeAssertion r.expr ty, count: r.count }
    GoIndex e i -> do
      re <- go inClosure e
      ri <- go inClosure i
      Just { expr: GoIndex re.expr ri.expr, count: re.count + ri.count }
    GoIIFE k b body -> do
      rb <- go inClosure b
      rbody <- go inClosure body
      Just { expr: GoIIFE k rb.expr rbody.expr, count: rb.count + rbody.count }
    GoLetRec binds body -> do
      rBinds <- goProps true binds
      rBody <- go inClosure body
      Just { expr: GoLetRec rBinds.props rBody.expr, count: rBinds.count + rBody.count }
    GoBranch bs d -> do
      rbs <- traverse (\(Tuple c v) -> (\rc rv -> Tuple (Tuple rc.expr rv.expr) (rc.count + rv.count)) <$> go inClosure c <*> go inClosure v) bs
      rd <- go inClosure d
      Just { expr: GoBranch (map fst rbs) rd.expr, count: foldl (\c (Tuple _ n) -> c + n) 0 rbs + rd.count }
    other ->
      Just { expr: other, count: 0 }

rewriteStmts :: SlabState -> Array GoExpr -> { state :: SlabState, stmts :: Array GoExpr }
rewriteStmts state stmts =
  foldl
    (\acc stmt ->
      let r = rewriteStmt acc.state stmt
      in { state: r.state, stmts: acc.stmts <> r.stmts }
    )
    { state, stmts: [] }
    stmts

rewriteStmt :: SlabState -> GoExpr -> { state :: SlabState, stmts :: Array GoExpr }
rewriteStmt state = case _ of
  GoMutate target rhs ->
    let r = rewriteRhs state rhs
    in { state: r.state, stmts: r.stmts <> [ GoMutate target r.expr ] }
  GoAssign target rhs ->
    let r = rewriteRhs state rhs
    in { state: r.state, stmts: r.stmts <> [ GoAssign target r.expr ] }
  GoReturn rhs ->
    let r = rewriteRhs state rhs
    in { state: r.state, stmts: r.stmts <> [ GoReturn r.expr ] }
  GoCall fn args | isPureCallee fn && Array.any hasExtractableConstructor args ->
    case extractCallArgs state fn args of
      Just r -> { state: r.state, stmts: r.stmts <> [ r.expr ] }
      Nothing -> { state, stmts: [ GoCall fn args ] }
  GoBlock inner ->
    let r = rewriteStmts state inner
    in { state: r.state, stmts: [ GoBlock r.stmts ] }
  GoForRange header inner ->
    let r = rewriteStmts state inner
    in { state: r.state, stmts: [ GoForRange header r.stmts ] }
  GoIfElse cond yes no ->
    let
      ry = rewriteStmts state yes
      rn = rewriteStmts ry.state no
    in
      { state: rn.state, stmts: [ GoIfElse cond ry.stmts rn.stmts ] }
  other ->
    { state, stmts: [ other ] }

rewriteRhs :: SlabState -> GoExpr -> { state :: SlabState, stmts :: Array GoExpr, expr :: GoExpr }
rewriteRhs state rhs = case rhs of
  GoCall (GoFuncBlock [] body retType) [] ->
    let rb = rewriteStmts state body
    in { state: rb.state, stmts: [], expr: GoCall (GoFuncBlock [] rb.stmts retType) [] }
  GoCall (GoFuncLit [] body retExpr retType) [] ->
    let
      rb = rewriteStmts state body
      rr = case extractExpr rb.state retExpr of
        Just r | not (Array.null r.stmts) -> r
        _ -> { state: rb.state, stmts: [], expr: retExpr }
    in
      { state: rr.state
      , stmts: []
      , expr: GoCall (GoFuncLit [] (rb.stmts <> rr.stmts) rr.expr retType) []
      }
  GoCall fn [ GoCall (GoFuncBlock [] body retType) [] ] | isPureCallee fn ->
    let rb = rewriteStmts state body
    in { state: rb.state, stmts: [], expr: GoCall fn [ GoCall (GoFuncBlock [] rb.stmts retType) [] ] }
  GoCall fn [ GoCall (GoFuncLit [] body retExpr retType) [] ] | isPureCallee fn ->
    let
      rb = rewriteStmts state body
      rr = case extractExpr rb.state retExpr of
        Just r | not (Array.null r.stmts) -> r
        _ -> { state: rb.state, stmts: [], expr: retExpr }
    in
      { state: rr.state
      , stmts: []
      , expr: GoCall fn [ GoCall (GoFuncLit [] (rb.stmts <> rr.stmts) rr.expr retType) [] ]
      }
  GoCall fn args | isPureCallee fn && Array.any hasExtractableConstructor args ->
    case extractCallArgs state fn args of
      Just r -> r
      Nothing -> { state, stmts: [], expr: rhs }
  _ | hasExtractableConstructor rhs ->
    case extractExpr state rhs of
      Just r -> r
      Nothing -> { state, stmts: [], expr: rhs }
  _ ->
    { state, stmts: [], expr: rhs }

isPureCallee :: GoExpr -> Boolean
isPureCallee = case _ of
  GoVar _ -> true
  GoRef _ -> true
  GoSelector (GoVar _) _ -> true
  GoSelector (GoRef _) _ -> true
  GoRaw _ -> true
  _ -> false

extractCallArgs :: SlabState -> GoExpr -> Array GoExpr -> Maybe { state :: SlabState, stmts :: Array GoExpr, expr :: GoExpr }
extractCallArgs state fn args = do
  extracted <- extractSeq state args
  Just { state: extracted.state, stmts: extracted.stmts, expr: GoCall fn extracted.exprs }

extractSeq :: SlabState -> Array GoExpr -> Maybe { state :: SlabState, stmts :: Array GoExpr, exprs :: Array GoExpr }
extractSeq state exprs = do
  res <- foldl
    (\mbAcc expr -> do
      acc <- mbAcc
      if acc.sawEffectful then
        case extractInPlace acc.state expr of
          Just r ->
            Just { state: r.state, stmts: acc.stmts, exprs: Array.snoc acc.exprs r.expr, sawEffectful: true }
          Nothing ->
            Just { state: acc.state, stmts: acc.stmts, exprs: Array.snoc acc.exprs expr, sawEffectful: true }
      else do
        r <- extractExpr acc.state expr
        let eff = not (isEffectFree r.expr)
        Just { state: r.state, stmts: acc.stmts <> r.stmts, exprs: Array.snoc acc.exprs r.expr, sawEffectful: eff }
    )
    (Just { state, stmts: [], exprs: [], sawEffectful: false })
    exprs
  Just { state: res.state, stmts: res.stmts, exprs: res.exprs }

-- Extract constructors without hoisting statements ahead of an earlier
-- possibly-effectful sibling expression. Synchronous zero-arg IIFEs and
-- typed record literals/updates keep slab allocations inside their own
-- immediately-invoked body, preserving exact left-to-right evaluation order.
extractInPlace :: SlabState -> GoExpr -> Maybe { state :: SlabState, expr :: GoExpr }
extractInPlace state = case _ of
  GoCall (GoFuncBlock [] body retType) [] ->
    let rb = rewriteStmts state body
    in Just { state: rb.state, expr: GoCall (GoFuncBlock [] rb.stmts retType) [] }
  GoCall (GoFuncLit [] body retExpr retType) [] ->
    let
      rb = rewriteStmts state body
      rr = case extractExpr rb.state retExpr of
        Just r | not (Array.null r.stmts) -> r
        _ -> { state: rb.state, stmts: [], expr: retExpr }
    in
      Just { state: rr.state, expr: GoCall (GoFuncLit [] (rb.stmts <> rr.stmts) rr.expr retType) [] }
  expr@(GoRecordUpdateNative ty _ _) | hasExtractableConstructor expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ty) [] }
  expr@(GoRecordDict ty@(TypeRecord _) _) | hasExtractableConstructor expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ty) [] }
  _ -> Nothing

-- Extract nested constructor trees (including GoBoxStructPointer, records,
-- native record updates, struct values, and synchronous IIFEs) left-to-right
-- into geometric slab allocations while preserving exact evaluation order.
-- Bail out (Nothing) if any sub-expression hides a constructor inside an
-- unsupported control/closure wrapper.
hasExtractableConstructor :: GoExpr -> Boolean
hasExtractableConstructor = case _ of
  GoConstructor _ _ _ args -> not (Array.null args)
  GoBoxStructPointer _ inner -> hasExtractableConstructor inner
  GoStructValue _ _ args -> Array.any hasExtractableConstructor args
  GoRecordDict _ props -> Array.any (hasExtractableConstructor <<< snd) props
  GoRecordUpdateNative _ orig updates ->
    hasExtractableConstructor orig || Array.any (hasExtractableConstructor <<< snd) updates
  GoRecordUpdateDict orig props ->
    hasExtractableConstructor orig || Array.any (hasExtractableConstructor <<< snd) props
  GoConstructorDict _ args -> Array.any hasExtractableConstructor args
  GoCall (GoFuncBlock [] body _) [] -> Array.any containsConstructor body
  GoCall (GoFuncLit [] body retExpr _) [] -> Array.any containsConstructor body || containsConstructor retExpr
  _ -> false

extractExpr :: SlabState -> GoExpr -> Maybe { state :: SlabState, stmts :: Array GoExpr, expr :: GoExpr }
extractExpr state = case _ of
  GoConstructor tag structName typeArgs args | not (Array.null args) -> do
    extracted <- extractSeq state args
    let allocated = emitSlabAlloc extracted.state (tag /= "") structName.name typeArgs extracted.exprs
    Just
      { state: allocated.state
      , stmts: extracted.stmts <> allocated.stmts
      , expr: GoVar allocated.ptrVar
      }
  GoBoxStructPointer hash inner | hasExtractableConstructor inner -> do
    r <- extractExpr state inner
    Just { state: r.state, stmts: r.stmts, expr: GoBoxStructPointer hash r.expr }
  GoStructValue name typeArgs args | Array.any hasExtractableConstructor args -> do
    extracted <- extractSeq state args
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoStructValue name typeArgs extracted.exprs }
  GoRecordDict ty props | Array.any (hasExtractableConstructor <<< snd) props -> do
    extracted <- extractSeq state (map snd props)
    let newProps = Array.zipWith (\(Tuple k _) e -> Tuple k e) props extracted.exprs
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordDict ty newProps }
  GoRecordUpdateNative ty orig updates | hasExtractableConstructor orig || Array.any (hasExtractableConstructor <<< snd) updates -> do
    extracted <- extractSeq state (Array.cons orig (map snd updates))
    case Array.uncons extracted.exprs of
      Just { head: newOrig, tail: newVals } ->
        let newUpdates = Array.zipWith (\(Tuple k _) e -> Tuple k e) updates newVals
        in Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordUpdateNative ty newOrig newUpdates }
      Nothing -> Nothing
  GoRecordUpdateDict orig props | hasExtractableConstructor orig || Array.any (hasExtractableConstructor <<< snd) props -> do
    extracted <- extractSeq state (Array.cons orig (map snd props))
    case Array.uncons extracted.exprs of
      Just { head: newOrig, tail: newVals } ->
        let newProps = Array.zipWith (\(Tuple k _) e -> Tuple k e) props newVals
        in Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordUpdateDict newOrig newProps }
      Nothing -> Nothing
  GoConstructorDict tag args | Array.any hasExtractableConstructor args -> do
    extracted <- extractSeq state args
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoConstructorDict tag extracted.exprs }
  GoCall (GoFuncBlock [] body retType) [] ->
    let rb = rewriteStmts state body
    in Just { state: rb.state, stmts: [], expr: GoCall (GoFuncBlock [] rb.stmts retType) [] }
  GoCall (GoFuncLit [] body retExpr retType) [] ->
    let
      rb = rewriteStmts state body
      rr = case extractExpr rb.state retExpr of
        Just r | not (Array.null r.stmts) -> r
        _ -> { state: rb.state, stmts: [], expr: retExpr }
    in
      Just { state: rr.state, stmts: [], expr: GoCall (GoFuncLit [] (rb.stmts <> rr.stmts) rr.expr retType) [] }
  other ->
    if containsConstructor other then Nothing
    else Just { state, stmts: [], expr: other }

isEffectFree :: GoExpr -> Boolean
isEffectFree = case _ of
  GoVar _ -> true
  GoRef _ -> true
  GoInt _ -> true
  GoString _ -> true
  GoRecordAccess e _ -> isEffectFree e
  GoRecordFieldAccess e _ -> isEffectFree e
  GoBoxStructPointer _ e -> isEffectFree e
  GoBinOp op l r -> op /= "/" && op /= "%" && isEffectFree l && isEffectFree r
  GoPrefixOp _ e -> isEffectFree e
  GoStructValue _ _ args -> Array.all isEffectFree args
  GoRecordDict (TypeRecord _) props -> Array.all (isEffectFree <<< snd) props
  GoRecordUpdateNative _ orig updates -> isEffectFree orig && Array.all (isEffectFree <<< snd) updates
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
    isPureRuntimeOp fn && Array.all isEffectFree args
  _ -> false
  where
  isPureRuntimeOp = case _ of
    "Int" -> true
    "Float" -> true
    "Bool" -> true
    "Str" -> true
    "IntAdd" -> true
    "IntSub" -> true
    "IntMul" -> true
    "IntNeg" -> true
    "FloatAdd" -> true
    "FloatSub" -> true
    "FloatMul" -> true
    "FloatNeg" -> true
    _ -> false

emitSlabAlloc :: SlabState -> Boolean -> String -> Array GoType -> Array GoExpr -> { state :: SlabState, stmts :: Array GoExpr, ptrVar :: String }
emitSlabAlloc state hasRc structName typeArgs args =
  let
    typeStr = structTypeName structName typeArgs
    Tuple slabIdx state1 = case Map.lookup typeStr state.slabs of
      Just idx -> Tuple idx state
      Nothing ->
        let
          idx = Map.size state.slabs
          initSlabVar = "__slab_" <> show idx
          initIdxVar = "__slab_idx_" <> show idx
          initCapVar = "__slab_cap_" <> show idx
          decls = if state.pointerMode then [] else
            [ rawGo ("var " <> initSlabVar <> " []" <> typeStr)
            , rawGo ("var " <> initIdxVar <> " int")
            , rawGo (initCapVar <> " := 1")
            ]
        in
          Tuple idx (state
            { slabs = Map.insert typeStr idx state.slabs
            , slabTypes = Array.snoc state.slabTypes typeStr
            , decls = state.decls <> decls
            })
    slabVar = if state1.pointerMode then "__rslab.s" <> show slabIdx else "__slab_" <> show slabIdx
    idxVar = if state1.pointerMode then "__rslab.i" <> show slabIdx else "__slab_idx_" <> show slabIdx
    capVar = if state1.pointerMode then "__rslab.c" <> show slabIdx else "__slab_cap_" <> show slabIdx
    ptrVar = "__slab_ptr_" <> show state1.nextPtr
    state2 = state1 { nextPtr = state1.nextPtr + 1 }
    allocStmt = GoIfElse
      (GoBinOp "<" (GoVar idxVar) (GoCall (GoVar "len") [ GoVar slabVar ]))
      [ rawGo (ptrVar <> " = &" <> slabVar <> "[" <> idxVar <> "]")
      , rawGo (idxVar <> "++")
      ]
      [ GoIfElse
          (GoBinOp "==" (GoVar capVar) (GoInt 1))
          [ rawGo (ptrVar <> " = new(" <> typeStr <> ")")
          , rawGo (capVar <> " = 4")
          ]
          [ rawGo (slabVar <> " = make([]" <> typeStr <> ", " <> capVar <> ")")
          , rawGo (ptrVar <> " = &" <> slabVar <> "[0]")
          , rawGo (idxVar <> " = 1")
          , rawGo ("if " <> capVar <> " < 512 { " <> capVar <> " <<= 1 }")
          ]
      ]
    rcStmts = if hasRc then [ rawGo (ptrVar <> ".Rc = 1") ] else []
    fieldSets = Array.mapWithIndex (\i arg -> GoMutate (ptrVar <> ".V" <> show i) arg) args
    stmts =
      [ rawGo ("var " <> ptrVar <> " *" <> typeStr)
      , allocStmt
      ]
      <> rcStmts
      <> fieldSets
  in
    { state: state2, stmts, ptrVar }

containsConstructor :: GoExpr -> Boolean
containsConstructor = case _ of
  GoConstructor _ _ _ _ -> true
  GoCall f args -> containsConstructor f || Array.any containsConstructor args
  GoSelector e _ -> containsConstructor e
  GoBlock stmts -> Array.any containsConstructor stmts
  GoReturn e -> containsConstructor e
  GoAssign _ e -> containsConstructor e
  GoMutate _ e -> containsConstructor e
  GoBinOp _ l r -> containsConstructor l || containsConstructor r
  GoPrefixOp _ e -> containsConstructor e
  GoIndex e i -> containsConstructor e || containsConstructor i
  GoTypeAssertion e _ -> containsConstructor e
  GoBoxStructPointer _ e -> containsConstructor e
  GoBoxIntArray e -> containsConstructor e
  GoUnboxIntArray e -> containsConstructor e
  GoFreshFilterArray e -> containsConstructor e
  GoIfElse c y n -> containsConstructor c || Array.any containsConstructor y || Array.any containsConstructor n
  GoBranch bs d -> Array.any (\(Tuple c v) -> containsConstructor c || containsConstructor v) bs || containsConstructor d
  GoStructValue _ _ args -> Array.any containsConstructor args
  GoConstructorAccess e _ _ _ _ -> containsConstructor e
  GoConstructorDict _ args -> Array.any containsConstructor args
  GoRecordDict _ props -> Array.any (containsConstructor <<< snd) props
  GoRecordUpdateDict orig props -> containsConstructor orig || Array.any (containsConstructor <<< snd) props
  GoRecordUpdateStatic orig _ updates fallback ->
    containsConstructor orig || Array.any (containsConstructor <<< snd) updates || Array.any (containsConstructor <<< snd) fallback
  GoRecordUpdateNative _ orig updates -> containsConstructor orig || Array.any (containsConstructor <<< snd) updates
  GoRecordAccess e _ -> containsConstructor e
  GoStructAccess e _ -> containsConstructor e
  GoRecordFieldAccess e _ -> containsConstructor e
  GoRecordAccessStatic e _ _ -> containsConstructor e
  GoFuncBlock _ body _ -> Array.any containsConstructor body
  GoFuncLit _ body ret _ -> Array.any containsConstructor body || containsConstructor ret
  GoIIFE _ binding body -> containsConstructor binding || containsConstructor body
  GoFor _ body -> Array.any containsConstructor body
  GoForRange _ body -> Array.any containsConstructor body
  _ -> false
