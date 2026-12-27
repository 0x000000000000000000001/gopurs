module Gopurs.Opt.Linear.SlabLoops.Core
  ( hasAnyLoop
  , hasContinue
  , isEffectFree
  , optimize
  , optimizeFor
  , rewriteStmts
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
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo, structTypeName)
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Ast.Walk (anyGoExprChild, isSimpleIdent)

type SlabState =
  { slabs :: Map String Int
  , slabTypes :: Array String
  , sliceSlabs :: Map String Int
  , sliceSlabTypes :: Array String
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
      initial = { slabs: Map.empty, slabTypes: [], sliceSlabs: Map.empty, sliceSlabTypes: [], decls: [], nextPtr: 0, pointerMode: false }
      res = rewriteStmts initial stmts
    in
      if Array.null res.state.decls then
        GoFor label stmts
      else
        let
          decls' = presizeCountedSlabDecls stmts res.stmts res.state.decls
        in
          GoBlock (decls' <> [ GoFor label res.stmts ])

type CountedBound =
  { loStr :: String
  , hiStr :: String
  , plusOne :: Boolean
  }

presizeCountedSlabDecls :: Array GoExpr -> Array GoExpr -> Array GoExpr -> Array GoExpr
presizeCountedSlabDecls origStmts rewStmts decls = case detectCountedLoopBound origStmts of
  Nothing -> decls
  Just b -> Array.concatMap (rewriteCapDecl b) decls
  where
  rewriteCapDecl b stmt = case stmt of
    GoRaw { text }
      | Just rest <- String.stripPrefix (Pattern "__slab_cap_") (String.trim text)
      , Just capIdxStr <- String.stripSuffix (Pattern " := 1") rest ->
          let
            capVar = "__slab_cap_" <> capIdxStr
            slabVar = "__slab_" <> capIdxStr
            maxCap = if hasUnconditionalSlabAlloc slabVar rewStmts then "65536" else "512"
            guardStmt =
              if b.plusOne then
                rawGo ("if __scLo, __scHi := " <> b.loStr <> ", " <> b.hiStr <> "; __scHi >= __scLo { if __scN := uint64(__scHi - __scLo); __scN >= 1 { if __scN >= " <> maxCap <> " { " <> capVar <> " = " <> maxCap <> " } else { " <> capVar <> " = int(__scN) + 1 } } }")
              else
                rawGo ("if __scLo, __scHi := " <> b.loStr <> ", " <> b.hiStr <> "; __scHi > __scLo { if __scN := uint64(__scHi - __scLo); __scN > 1 { if __scN > " <> maxCap <> " { __scN = " <> maxCap <> " }; " <> capVar <> " = int(__scN) } }")
          in [ stmt, guardStmt ]
    _ -> [ stmt ]

detectCountedLoopBound :: Array GoExpr -> Maybe CountedBound
detectCountedLoopBound stmts = do
  let
    parsed = scanLeading stmts Map.empty 0
    aliases = parsed.aliases
  guardStmt <- Array.index stmts parsed.nextIdx
  cond <- matchExitGuard guardStmt
  case cond of
    GoBinOp op (GoVar iv) limExpr | op == ">=" || op == ">" -> do
      ivLoop <- Map.lookup iv aliases
      limStr <- resolveLimit aliases limExpr
      if checkStepOnly iv ivLoop 1 stmts then
        Just { loStr: ivLoop, hiStr: limStr, plusOne: op == ">" }
      else Nothing
    GoBinOp op (GoVar iv) limExpr | op == "<=" || op == "<" -> do
      ivLoop <- Map.lookup iv aliases
      limStr <- resolveLimit aliases limExpr
      if checkStepOnly iv ivLoop (-1) stmts then
        Just { loStr: limStr, hiStr: ivLoop, plusOne: op == "<" }
      else Nothing
    _ -> Nothing
  where
  scanLeading xs aliases idx = case Array.index xs idx of
    Nothing -> { aliases, nextIdx: idx }
    Just s -> case s of
      GoRaw { text } ->
        let t = String.trim text
        in case parseInt64Alias t of
          Just (Tuple v lp) -> scanLeading xs (Map.insert v lp aliases) (idx + 1)
          Nothing ->
            if String.indexOf (Pattern "if false { continue ") t == Just 0
              || String.indexOf (Pattern "_ = ") t == Just 0
              || String.indexOf (Pattern "var ") t == Just 0
              || t == "{"
            then scanLeading xs aliases (idx + 1)
            else { aliases, nextIdx: idx }
      GoMutate "_" _ -> scanLeading xs aliases (idx + 1)
      _ -> { aliases, nextIdx: idx }

  parseInt64Alias t = do
    rest <- String.stripPrefix (Pattern "var ") t
    case String.split (Pattern " int64 = ") rest of
      [ lhs, rhs ] ->
        let l = String.trim lhs
            r = String.trim rhs
        in if isSimpleIdent l && isSimpleIdent r then Just (Tuple l r) else Nothing
      _ -> Nothing

  isExitingBranch yes = case Array.last yes of
    Just (GoReturn _) -> true
    Just (GoRaw { text }) -> String.indexOf (Pattern "goto end_branch_") (String.trim text) == Just 0
    _ -> false

  matchExitGuard = case _ of
    GoIfElse cond yes [] | isExitingBranch yes -> Just cond
    GoBlock [ GoIfElse cond yes [] ] | isExitingBranch yes -> Just cond
    _ -> Nothing

  resolveLimit aliases = case _ of
    GoInt k -> Just ("int64(" <> show k <> ")")
    GoCall (GoVar "int64") [ GoInt k ] -> Just ("int64(" <> show k <> ")")
    GoVar lv -> do
      lvLoop <- Map.lookup lv aliases
      if isLoopInvariant lv lvLoop stmts then Just lvLoop else Nothing
    _ -> Nothing

  isLoopInvariant lv lvLoop xs = Array.all go xs
    where
    go = case _ of
      GoMutate lhs rhs | lhs == lvLoop -> rhs == GoVar lv || rhs == GoVar lvLoop
      GoMutate lhs _ | lhs == lv -> false
      GoBlock inner -> Array.all go inner
      GoIfElse _ y n -> Array.all go y && Array.all go n
      GoFor _ inner -> Array.all go inner
      GoForRange _ inner -> Array.all go inner
      _ -> true

  checkStepOnly iv ivLoop dir xs =
    let
      collectAliases :: Set String -> Array GoExpr -> Set String
      collectAliases cur = foldl goA cur
        where
        goA s = case _ of
          GoAssign lhs (GoVar v) | Set.member v s -> Set.insert lhs s
          GoBlock inner -> foldl goA s inner
          GoIfElse _ y n -> foldl goA (foldl goA s y) n
          GoFor _ inner -> foldl goA s inner
          GoForRange _ inner -> foldl goA s inner
          _ -> s
      ivAliases = collectAliases (Set.singleton iv) xs
      step acc s = case s of
        GoMutate lhs rhs | lhs == ivLoop ->
          if isUnitStep ivAliases dir rhs then acc { hits = acc.hits + 1 }
          else acc { ok = false }
        GoMutate lhs _ | Set.member lhs ivAliases -> acc { ok = false }
        GoBlock inner -> foldl step acc inner
        GoIfElse _ y n -> foldl step (foldl step acc y) n
        GoFor _ inner -> foldl step acc inner
        GoForRange _ inner -> foldl step acc inner
        _ -> acc
      res = foldl step { ok: true, hits: 0 } xs
    in res.ok && res.hits > 0

  isUnitStep ivAliases dir rhs =
    let
      isOne = case _ of
        GoInt 1 -> true
        GoCall (GoVar "int64") [ GoInt 1 ] -> true
        _ -> false
    in case dir, rhs of
      1, GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar v, e ] -> Set.member v ivAliases && isOne e
      1, GoBinOp "+" (GoVar v) e -> Set.member v ivAliases && isOne e
      (-1), GoCall (GoSelector (GoVar "gopurs_runtime") "IntSub") [ GoVar v, e ] -> Set.member v ivAliases && isOne e
      (-1), GoBinOp "-" (GoVar v) e -> Set.member v ivAliases && isOne e
      _, _ -> false

hasUnconditionalSlabAlloc :: String -> Array GoExpr -> Boolean
hasUnconditionalSlabAlloc slabVar = Array.any go
  where
  needle = Pattern ("&" <> slabVar <> "[")
  go = case _ of
    GoRaw { text } -> String.contains needle text
    GoBlock inner -> Array.any go inner
    GoIfElse (GoBinOp "<" _ (GoCall (GoVar "len") [ GoVar sv ])) _ _ | sv == slabVar -> true
    _ -> false

hasAnyLoop :: GoExpr -> Boolean
hasAnyLoop = case _ of
  GoFor _ _ -> true
  GoBlock stmts -> Array.any hasAnyLoop stmts
  GoIfElse _ y n -> Array.any hasAnyLoop y || Array.any hasAnyLoop n
  _ -> false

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
  GoAssign target (GoCall (GoVar "make") [ GoRaw { text: sliceTyStr }, lenExpr ])
    | state.pointerMode
    , not (containsConstructor lenExpr)
    , Just elemTyStr <- String.stripPrefix (Pattern "[]") sliceTyStr
    , not (String.contains (Pattern "\n") elemTyStr)
    , Map.member elemTyStr state.sliceSlabs || Array.length state.sliceSlabTypes < 4 ->
        emitSliceSlabAlloc state target elemTyStr lenExpr
  GoAssign target rhs ->
    let r = rewriteRhs state rhs
    in { state: r.state, stmts: r.stmts <> [ GoAssign target r.expr ] }
  GoReturn rhs ->
    let r = rewriteRhs state rhs
    in { state: r.state, stmts: r.stmts <> [ GoReturn r.expr ] }
  GoCall fn args | isPureCallee fn && Array.any (hasExtractableConstructor state.pointerMode) args ->
    case extractCallArgs state fn args of
      Just r -> { state: r.state, stmts: r.stmts <> [ r.expr ] }
      Nothing -> { state, stmts: [ GoCall fn args ] }
  GoBlock inner ->
    let r = rewriteStmts state inner
    in { state: r.state, stmts: [ GoBlock r.stmts ] }
  GoFor label inner ->
    let r = rewriteStmts state inner
    in { state: r.state, stmts: [ GoFor label r.stmts ] }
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
  GoCall fn args | isPureCallee fn && Array.any (hasExtractableConstructor state.pointerMode) args ->
    case extractCallArgs state fn args of
      Just r -> r
      Nothing -> { state, stmts: [], expr: rhs }
  _ | hasExtractableConstructor state.pointerMode rhs ->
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
  expr@(GoRecordUpdateNative ty _ _) | hasExtractableConstructor state.pointerMode expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ty) [] }
  expr@(GoRecordDict ty@(TypeRecord _) _) | hasExtractableConstructor state.pointerMode expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ty) [] }
  expr@(GoBoxStructPointer _ _) | hasExtractableConstructor state.pointerMode expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr TypeValue) [] }
  expr@(GoConstructor _ structName typeArgs _) | hasExtractableConstructor state.pointerMode expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      let ptrTy = TypeInterface ("*" <> structTypeName structName.name typeArgs)
      in Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ptrTy) [] }
  expr@(GoStructValue name fields _) | hasExtractableConstructor state.pointerMode expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr (TypeStructValue name fields)) [] }
  expr | state.pointerMode, Just _ <- matchSmallBoxedValueArray expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr (TypeNativeArray TypeValue)) [] }
  GoCall fn args | not state.pointerMode && isPureCallee fn && Array.any (hasExtractableConstructor false) args ->
    let
      step acc arg = case extractInPlace acc.state arg of
        Just r -> { state: r.state, args: Array.snoc acc.args r.expr, changed: true }
        Nothing -> { state: acc.state, args: Array.snoc acc.args arg, changed: acc.changed }
      res = foldl step { state, args: [], changed: false } args
    in if res.changed then Just { state: res.state, expr: GoCall fn res.args } else Nothing
  _ -> Nothing

matchSmallBoxedValueArray :: GoExpr -> Maybe (Array GoExpr)
matchSmallBoxedValueArray = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ GoCall (GoSelector (GoVar "gopurs_runtime") fn) elems ]
    | (fn == "Array1" && Array.length elems == 1)
      || (fn == "Array2" && Array.length elems == 2)
      || (fn == "Array3" && Array.length elems == 3)
      || (fn == "Array4" && Array.length elems == 4) ->
        Just elems
  _ -> Nothing

-- Extract nested constructor trees (including GoBoxStructPointer, records,
-- native record updates, struct values, small fixed Value arrays in rslab mode,
-- and synchronous IIFEs) left-to-right into geometric slab allocations while
-- preserving exact evaluation order.
hasExtractableConstructor :: Boolean -> GoExpr -> Boolean
hasExtractableConstructor pointerMode = go
  where
  allowCall = not pointerMode
  go expr = case expr of
    GoConstructor _ _ _ args -> not (Array.null args)
    GoBoxStructPointer _ inner -> go inner
    GoStructValue _ _ args -> Array.any go args
    GoRecordDict _ props -> Array.any (go <<< snd) props
    GoRecordUpdateNative _ orig updates ->
      go orig || Array.any (go <<< snd) updates
    GoRecordUpdateDict orig props ->
      go orig || Array.any (go <<< snd) props
    GoConstructorDict _ args -> Array.any go args
    GoCall (GoFuncBlock [] body _) [] -> Array.any containsConstructor body
    GoCall (GoFuncLit [] body retExpr _) [] -> Array.any containsConstructor body || containsConstructor retExpr
    _ | pointerMode, Just _ <- matchSmallBoxedValueArray expr -> true
    GoCall fn args | allowCall && isPureCallee fn -> Array.any go args
    _ -> false

extractExpr :: SlabState -> GoExpr -> Maybe { state :: SlabState, stmts :: Array GoExpr, expr :: GoExpr }
extractExpr state expr = case expr of
  GoConstructor tag structName typeArgs args | not (Array.null args) -> do
    extracted <- extractSeq state args
    let allocated = emitSlabAlloc extracted.state (tag /= "") structName.name typeArgs extracted.exprs
    Just
      { state: allocated.state
      , stmts: extracted.stmts <> allocated.stmts
      , expr: GoVar allocated.ptrVar
      }
  _ | state.pointerMode
    , Just elems <- matchSmallBoxedValueArray expr
    , Map.member "gopurs_runtime.Value" state.sliceSlabs || Array.length state.sliceSlabTypes < 4 -> do
      extracted <- extractSeq state elems
      let allocated = emitFixedSliceSlabAlloc extracted.state "gopurs_runtime.Value" extracted.exprs
      Just
        { state: allocated.state
        , stmts: extracted.stmts <> allocated.stmts
        , expr: GoVar allocated.sliceVar
        }
  GoBoxStructPointer hash inner | hasExtractableConstructor state.pointerMode inner -> do
    r <- extractExpr state inner
    Just { state: r.state, stmts: r.stmts, expr: GoBoxStructPointer hash r.expr }
  GoStructValue name typeArgs args | Array.any (hasExtractableConstructor state.pointerMode) args -> do
    extracted <- extractSeq state args
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoStructValue name typeArgs extracted.exprs }
  GoRecordDict ty props | Array.any (hasExtractableConstructor state.pointerMode <<< snd) props -> do
    extracted <- extractSeq state (map snd props)
    let newProps = Array.zipWith (\(Tuple k _) e -> Tuple k e) props extracted.exprs
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordDict ty newProps }
  GoRecordUpdateNative ty orig updates | hasExtractableConstructor state.pointerMode orig || Array.any (hasExtractableConstructor state.pointerMode <<< snd) updates -> do
    extracted <- extractSeq state (Array.cons orig (map snd updates))
    case Array.uncons extracted.exprs of
      Just { head: newOrig, tail: newVals } ->
        let newUpdates = Array.zipWith (\(Tuple k _) e -> Tuple k e) updates newVals
        in Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordUpdateNative ty newOrig newUpdates }
      Nothing -> Nothing
  GoRecordUpdateDict orig props | hasExtractableConstructor state.pointerMode orig || Array.any (hasExtractableConstructor state.pointerMode <<< snd) props -> do
    extracted <- extractSeq state (Array.cons orig (map snd props))
    case Array.uncons extracted.exprs of
      Just { head: newOrig, tail: newVals } ->
        let newProps = Array.zipWith (\(Tuple k _) e -> Tuple k e) props newVals
        in Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordUpdateDict newOrig newProps }
      Nothing -> Nothing
  GoConstructorDict tag args | Array.any (hasExtractableConstructor state.pointerMode) args -> do
    extracted <- extractSeq state args
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoConstructorDict tag extracted.exprs }
  GoCall fn args | not state.pointerMode && isPureCallee fn && Array.any (hasExtractableConstructor false) args ->
    extractCallArgs state fn args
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
  GoSelector e _ -> isEffectFree e
  GoConstructorAccess e _ _ _ _ -> isEffectFree e
  GoBoxStructPointer _ e -> isEffectFree e
  GoBinOp op l r -> op /= "/" && op /= "%" && isEffectFree l && isEffectFree r
  GoPrefixOp _ e -> isEffectFree e
  GoStructValue _ _ args -> Array.all isEffectFree args
  GoRecordDict (TypeRecord _) props -> Array.all (isEffectFree <<< snd) props
  GoRecordUpdateNative _ orig updates -> isEffectFree orig && Array.all (isEffectFree <<< snd) updates
  GoCall (GoVar fn) [ arg ] | fn == "int64" || fn == "int32" || fn == "uint32" || fn == "uint64" || fn == "float64" || fn == "int" ->
    isEffectFree arg
  GoCall (GoSelector (GoVar "gopurs_runtime") fn) args ->
    isPureRuntimeOp fn && Array.all isEffectFree args
  GoCall (GoRef (SymbolReference sym)) [] ->
    sym.name == "Get_Data_Unit_unit"
  GoRaw { text } ->
    text == "gopurs_runtime.Value{}" || text == "nil" || text == "true" || text == "false"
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
    slabVar = if state1.pointerMode then "__rslab.S" <> show slabIdx else "__slab_" <> show slabIdx
    idxVar = if state1.pointerMode then "__rslab.I" <> show slabIdx else "__slab_idx_" <> show slabIdx
    capVar = if state1.pointerMode then "__rslab.C" <> show slabIdx else "__slab_cap_" <> show slabIdx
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
          , rawGo ("if " <> capVar <> " < 4096 { " <> capVar <> " <<= 1 }")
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
  GoTypeApply _ _ -> false
  GoLetRec _ _ -> false
  other -> anyGoExprChild containsConstructor other

emitSliceSlabAlloc :: SlabState -> String -> String -> GoExpr -> { state :: SlabState, stmts :: Array GoExpr }
emitSliceSlabAlloc state target elemTyStr lenExpr =
  let
    Tuple idx state1 = case Map.lookup elemTyStr state.sliceSlabs of
      Just i -> Tuple i state
      Nothing ->
        let i = Map.size state.sliceSlabs
        in Tuple i (state
             { sliceSlabs = Map.insert elemTyStr i state.sliceSlabs
             , sliceSlabTypes = Array.snoc state.sliceSlabTypes elemTyStr
             })
    slVar = "__rslab.Sl" <> show idx
    sliVar = "__rslab.Sli" <> show idx
    slcVar = "__rslab.Slc" <> show idx
    lenVar = "__sl_n_" <> show state1.nextPtr
    state2 = state1 { nextPtr = state1.nextPtr + 1 }
    stmts =
      [ rawGo (target <> " := []" <> elemTyStr <> "{}")
      , GoAssign lenVar lenExpr
      , GoIfElse (GoBinOp ">" (GoVar lenVar) (GoInt 0))
          [ GoIfElse (GoBinOp "<=" (GoVar lenVar) (GoInt 64))
              [ GoIfElse (rawGo (sliVar <> " + " <> lenVar <> " > len(" <> slVar <> ")"))
                  [ rawGo ("if " <> slcVar <> " < " <> lenVar <> " { " <> slcVar <> " = " <> lenVar <> " }")
                  , rawGo (slVar <> " = make([]" <> elemTyStr <> ", " <> slcVar <> ")")
                  , rawGo (sliVar <> " = 0")
                  , rawGo ("if " <> slcVar <> " < 4096 { " <> slcVar <> " <<= 1 }")
                  ]
                  []
              , rawGo (target <> " = " <> slVar <> "[" <> sliVar <> " : " <> sliVar <> "+" <> lenVar <> " : " <> sliVar <> "+" <> lenVar <> "]")
              , rawGo (sliVar <> " += " <> lenVar)
              ]
              [ rawGo (target <> " = make([]" <> elemTyStr <> ", " <> lenVar <> ")") ]
          ]
          []
      ]
  in
    { state: state2, stmts }

emitFixedSliceSlabAlloc :: SlabState -> String -> Array GoExpr -> { state :: SlabState, stmts :: Array GoExpr, sliceVar :: String }
emitFixedSliceSlabAlloc state elemTyStr elems =
  let
    k = Array.length elems
    kStr = show k
    Tuple idx state1 = case Map.lookup elemTyStr state.sliceSlabs of
      Just i -> Tuple i state
      Nothing ->
        let i = Map.size state.sliceSlabs
        in Tuple i (state
             { sliceSlabs = Map.insert elemTyStr i state.sliceSlabs
             , sliceSlabTypes = Array.snoc state.sliceSlabTypes elemTyStr
             })
    slVar = "__rslab.Sl" <> show idx
    sliVar = "__rslab.Sli" <> show idx
    slcVar = "__rslab.Slc" <> show idx
    sliceVar = "__slab_sl_" <> show state1.nextPtr
    state2 = state1 { nextPtr = state1.nextPtr + 1 }
    growStmt = GoIfElse (rawGo (sliVar <> " + " <> kStr <> " > len(" <> slVar <> ")"))
      [ rawGo (slVar <> " = make([]" <> elemTyStr <> ", " <> slcVar <> ")")
      , rawGo (sliVar <> " = 0")
      , rawGo ("if " <> slcVar <> " < 4096 { " <> slcVar <> " <<= 1 }")
      ]
      []
    carveStmt = rawGo (sliceVar <> " := " <> slVar <> "[" <> sliVar <> " : " <> sliVar <> "+" <> kStr <> " : " <> sliVar <> "+" <> kStr <> "]")
    advStmt = rawGo (sliVar <> " += " <> kStr)
    elemSets = Array.mapWithIndex (\i e -> GoMutate (sliceVar <> "[" <> show i <> "]") e) elems
    stmts = [ growStmt, carveStmt, advStmt ] <> elemSets
  in
    { state: state2, stmts, sliceVar }
