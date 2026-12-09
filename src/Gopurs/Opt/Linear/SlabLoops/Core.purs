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
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo, structTypeName)
import Gopurs.Ast.GoSymbol (GoReference(..))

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
        GoBlock (res.state.decls <> [ GoFor label res.stmts ])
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
  GoCall fn args | isPureCallee fn && Array.any (hasExtractableConstructor (not state.pointerMode)) args ->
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
  GoCall fn args | isPureCallee fn && Array.any (hasExtractableConstructor (not state.pointerMode)) args ->
    case extractCallArgs state fn args of
      Just r -> r
      Nothing -> { state, stmts: [], expr: rhs }
  _ | hasExtractableConstructor (not state.pointerMode) rhs ->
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
  expr@(GoRecordUpdateNative ty _ _) | hasExtractableConstructor (not state.pointerMode) expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ty) [] }
  expr@(GoRecordDict ty@(TypeRecord _) _) | hasExtractableConstructor (not state.pointerMode) expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ty) [] }
  expr@(GoBoxStructPointer _ _) | hasExtractableConstructor (not state.pointerMode) expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr TypeValue) [] }
  expr@(GoConstructor _ structName typeArgs _) | hasExtractableConstructor (not state.pointerMode) expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      let ptrTy = TypeInterface ("*" <> structTypeName structName.name typeArgs)
      in Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr ptrTy) [] }
  expr@(GoStructValue name fields _) | hasExtractableConstructor (not state.pointerMode) expr -> do
    r <- extractExpr state expr
    if Array.null r.stmts then
      Just { state: r.state, expr: r.expr }
    else
      Just { state: r.state, expr: GoCall (GoFuncLit [] r.stmts r.expr (TypeStructValue name fields)) [] }
  GoCall fn args | not state.pointerMode && isPureCallee fn && Array.any (hasExtractableConstructor true) args ->
    let
      step acc arg = case extractInPlace acc.state arg of
        Just r -> { state: r.state, args: Array.snoc acc.args r.expr, changed: true }
        Nothing -> { state: acc.state, args: Array.snoc acc.args arg, changed: acc.changed }
      res = foldl step { state, args: [], changed: false } args
    in if res.changed then Just { state: res.state, expr: GoCall fn res.args } else Nothing
  _ -> Nothing
-- Extract nested constructor trees (including GoBoxStructPointer, records,
-- native record updates, struct values, and synchronous IIFEs) left-to-right
-- into geometric slab allocations while preserving exact evaluation order.
-- Bail out (Nothing) if any sub-expression hides a constructor inside an
-- unsupported control/closure wrapper.
hasExtractableConstructor :: Boolean -> GoExpr -> Boolean
hasExtractableConstructor allowCall = go
  where
  go = case _ of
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
    GoCall fn args | allowCall && isPureCallee fn -> Array.any go args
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
  GoBoxStructPointer hash inner | hasExtractableConstructor (not state.pointerMode) inner -> do
    r <- extractExpr state inner
    Just { state: r.state, stmts: r.stmts, expr: GoBoxStructPointer hash r.expr }
  GoStructValue name typeArgs args | Array.any (hasExtractableConstructor (not state.pointerMode)) args -> do
    extracted <- extractSeq state args
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoStructValue name typeArgs extracted.exprs }
  GoRecordDict ty props | Array.any (hasExtractableConstructor (not state.pointerMode) <<< snd) props -> do
    extracted <- extractSeq state (map snd props)
    let newProps = Array.zipWith (\(Tuple k _) e -> Tuple k e) props extracted.exprs
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordDict ty newProps }
  GoRecordUpdateNative ty orig updates | hasExtractableConstructor (not state.pointerMode) orig || Array.any (hasExtractableConstructor (not state.pointerMode) <<< snd) updates -> do
    extracted <- extractSeq state (Array.cons orig (map snd updates))
    case Array.uncons extracted.exprs of
      Just { head: newOrig, tail: newVals } ->
        let newUpdates = Array.zipWith (\(Tuple k _) e -> Tuple k e) updates newVals
        in Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordUpdateNative ty newOrig newUpdates }
      Nothing -> Nothing
  GoRecordUpdateDict orig props | hasExtractableConstructor (not state.pointerMode) orig || Array.any (hasExtractableConstructor (not state.pointerMode) <<< snd) props -> do
    extracted <- extractSeq state (Array.cons orig (map snd props))
    case Array.uncons extracted.exprs of
      Just { head: newOrig, tail: newVals } ->
        let newProps = Array.zipWith (\(Tuple k _) e -> Tuple k e) props newVals
        in Just { state: extracted.state, stmts: extracted.stmts, expr: GoRecordUpdateDict newOrig newProps }
      Nothing -> Nothing
  GoConstructorDict tag args | Array.any (hasExtractableConstructor (not state.pointerMode)) args -> do
    extracted <- extractSeq state args
    Just { state: extracted.state, stmts: extracted.stmts, expr: GoConstructorDict tag extracted.exprs }
  GoCall fn args | not state.pointerMode && isPureCallee fn && Array.any (hasExtractableConstructor true) args ->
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
