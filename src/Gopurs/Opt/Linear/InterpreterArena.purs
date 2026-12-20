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
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Ast.Walk (containsIdent, isSimpleIdent)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Opt.Linear.InterpreterArena.ClosureLift (FnRec, ProducerInfo, ProducerKind(..), closeProducerCallees, discoverProducers, isScalarBoxedArg, isScalarType, liftClosedUnaryFuncs, synthesizeIaDecls, tryInlineIaArm)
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

--------------------------------------------------------------------------------
-- Detect non-escaping interpreter `GoFor` loops & verify no-escape soundness
--------------------------------------------------------------------------------

type LoopPlan =
  { progLoop :: String
  , progIter :: String
  , stkVar :: Maybe String
  }

type DispatchTarget =
  { fn :: FnRec
  , ptrVar :: String
  }

type DispatchTargets =
  { capTargets :: Array DispatchTarget
  , ufnTargets :: Array DispatchTarget
  }

type ApplyRewriteCtx =
  { modNameStr :: String
  , mbModel :: Maybe StepFold.LoopModel
  , fnMap :: Map String FnRec
  , constAdts :: Map String StepFold.StaticVal
  , arenaSlots :: Map String String
  , plan :: LoopPlan
  , targets :: DispatchTargets
  , iaFnMap :: Map String FnRec
  }

-- | Find a non-escaping `TypeValue` state variable `prog_loop` in a `GoFor` loop
-- | inside a scalar-returning function, where:
-- |   - `prog_loop` is updated at least once via `prog_loop = gopurs_runtime.Apply(k, scalarArg)`
-- |   - `prog` / `prog_loop` never escapes (only tag checks, constructor field reads,
-- |     loop self-updates, scalar extractions, or pushes to a closure-only `[]Value` stack).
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

parseTagTempDecl :: String -> String -> Maybe String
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

collectTagTemps :: String -> Array GoExpr -> Set String
collectTagTemps baseVar = foldl step Set.empty
  where
  step acc = case _ of
    GoRaw r -> case parseTagTempDecl baseVar r.text of
      Just tmp -> Set.insert tmp acc
      Nothing -> acc
    GoBlock ss -> Set.union acc (collectTagTemps baseVar ss)
    GoIfElse _ y n -> Set.union acc (Set.union (collectTagTemps baseVar y) (collectTagTemps baseVar n))
    _ -> acc

-- | Soundness verifier:
-- |   1. `progLoop` is ONLY read in `var <progIter> gopurs_runtime.Value = <progLoop>` and `_ = <progLoop>`
-- |      and ONLY written via `progLoop = <field-of-progIter | Apply(k, scalarArg)>`.
-- |   2. `progIter` (and any tag-switch temp `__t_sw_*` / `__t_tag_*` extracted from `progIter`)
-- |      NEVER escapes: only tag checks, constructor field reads, scalar extractions,
-- |      or `Apply` callee/scalar-arg uses.
-- |   3. If `mbStk` (`__ov_stk`) is present, its elements are ONLY popped as callee (arg 0)
-- |      of `gopurs_runtime.Apply(stk[len(stk)-1], scalarArg)` (never assigned to `progLoop`,
-- |      never returned, never stored elsewhere).
verifyLoopNoEscape :: String -> String -> Maybe String -> Array GoExpr -> Boolean
verifyLoopNoEscape progLoop progIter mbStk stmts =
  let
    -- Collect any tag-switch temp variables (`var __t_sw_... = (*Constructor_...)(progIter.UnsafePtr).V...`)
    tagTemps = collectTagTemps progIter stmts
    tracked = Set.insert progIter tagTemps
  in
    Array.all (verifyStmt tracked) stmts
  where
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
        | Array.elem rfn [ "Int", "Float", "Bool", "Str", "IntAdd", "IntSub", "IntMul", "IntMulSlow", "IntMulGuardedLeft", "IntMulGuardedRight", "IntModPos64", "IntModPos32", "IntMod", "IntDiv", "IntNegate", "IntBitAnd", "IntBitOr", "IntBitXor", "IntShl", "IntShr", "IntZshr" ] ->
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
-- Rewrite eligible interpreter loops
--------------------------------------------------------------------------------

buildDispatchCases
  :: ApplyRewriteCtx
  -> Maybe StepFold.PopTarget
  -> String
  -> String
  -> Boolean
  -> Array DispatchTarget
  -> Int
  -> { stmts :: Array GoExpr, used :: Set String, fid :: Int, hitPop :: Boolean }
buildDispatchCases ctx mbPopTarget kVar argVar isCap ts fid0 =
  foldl step { stmts: [], used: Set.empty, fid: fid0, hitPop: false } ts
  where
  step acc t =
    let
      callArgs = if isCap then [ GoSelector (GoVar kVar) "IntVal", GoVar argVar ] else [ GoVar argVar ]
      folded = do
        model <- ctx.mbModel
        StepFold.tryFoldArm ctx.modNameStr model mbPopTarget ctx.fnMap ctx.constAdts ctx.arenaSlots t.fn.name.name callArgs acc.fid
    in case folded of
      Just fr ->
        acc
          { stmts = acc.stmts <> [ rawGo ("case " <> t.ptrVar <> ":") ] <> fr.stmts
          , fid = fr.nextId
          , hitPop = acc.hitPop || fr.hitPop
          }
      Nothing -> case tryInlineIaArm ctx.modNameStr ctx.plan.progLoop ctx.iaFnMap kVar argVar t.fn.name.name callArgs of
        Just inlinedStmts ->
          acc { stmts = acc.stmts <> [ rawGo ("case " <> t.ptrVar <> ":") ] <> inlinedStmts }
        Nothing ->
          let
            callStmt = GoMutate ctx.plan.progLoop
              (GoCall (GoRef (SymbolReference (t.fn.name { name = t.fn.name.name <> "___ia" })))
                (callArgs <> [ GoPrefixOp "&" (GoVar "__ia") ]))
          in
            { stmts: acc.stmts <> [ rawGo ("case " <> t.ptrVar <> ":"), callStmt ]
            , used: Set.insert t.fn.name.name acc.used
            , fid: acc.fid
            , hitPop: acc.hitPop
            }

emitApplyDispatch
  :: ApplyRewriteCtx
  -> Int
  -> Maybe StepFold.PopTarget
  -> GoExpr
  -> GoExpr
  -> { stmts :: Array GoExpr, nextId :: Int, count :: Int, used :: Set String, hitPop :: Boolean }
emitApplyDispatch ctx uid mbPopTarget kExpr argExpr =
  let
    kVar = "__ia_k_" <> show uid
    argVar = "__ia_arg_" <> show uid
    fallbackStmt = GoMutate ctx.plan.progLoop
      (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ GoVar kVar, GoVar argVar ])
    capBuilt = buildDispatchCases ctx mbPopTarget kVar argVar true ctx.targets.capTargets (uid * 100)
    ufnBuilt = buildDispatchCases ctx mbPopTarget kVar argVar false ctx.targets.ufnTargets capBuilt.fid
    ufnBranch =
      if Array.null ctx.targets.ufnTargets then [ fallbackStmt ]
      else
        [ GoIfElse
            (GoBinOp "==" (GoSelector (GoVar kVar) "Type") (GoSelector (GoVar "gopurs_runtime") "TypeFunc"))
            ([ rawGo ("switch " <> kVar <> ".UnsafePtr {") ] <> ufnBuilt.stmts <> [ rawGo "default:", fallbackStmt, rawGo "}" ])
            [ fallbackStmt ]
        ]
    dispatchStmt =
      if Array.null ctx.targets.capTargets then
        case ufnBranch of
          [ single ] -> single
          many -> GoBlock many
      else
        GoIfElse
          (GoBinOp "==" (GoSelector (GoVar kVar) "Type") (GoSelector (GoVar "gopurs_runtime") "TypeFuncCapInt"))
          ([ rawGo ("switch " <> kVar <> ".UnsafePtr {") ] <> capBuilt.stmts <> [ rawGo "default:", fallbackStmt, rawGo "}" ])
          ufnBranch
  in
    { stmts: [ GoAssign kVar kExpr, GoAssign argVar argExpr, dispatchStmt ]
    , nextId: uid + 1
    , count: 1
    , used: Set.union capBuilt.used ufnBuilt.used
    , hitPop: capBuilt.hitPop || ufnBuilt.hitPop
    }

rewriteApplyStmts
  :: ApplyRewriteCtx
  -> Int
  -> Array GoExpr
  -> { stmts :: Array GoExpr, nextId :: Int, count :: Int, used :: Set String }
rewriteApplyStmts ctx id0 =
  foldl
    (\acc s ->
      let r = rewriteApplyStmt ctx acc.nextId s
      in { stmts: acc.stmts <> r.stmts, nextId: r.nextId, count: acc.count + r.count, used: Set.union acc.used r.used })
    { stmts: [], nextId: id0, count: 0, used: Set.empty }

rewriteApplyStmt
  :: ApplyRewriteCtx
  -> Int
  -> GoExpr
  -> { stmts :: Array GoExpr, nextId :: Int, count :: Int, used :: Set String }
rewriteApplyStmt ctx uid = case _ of
  GoMutate lhs (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ kExpr, argExpr ])
    | lhs == ctx.plan.progLoop && isScalarBoxedArg argExpr ->
        let r = emitApplyDispatch ctx uid Nothing kExpr argExpr
        in { stmts: r.stmts, nextId: r.nextId, count: r.count, used: r.used }
  GoBlock ss ->
    let r = rewriteApplyStmts ctx uid ss
    in { stmts: [ GoBlock r.stmts ], nextId: r.nextId, count: r.count, used: r.used }
  GoIfElse c y n ->
    let
      ry = rewriteApplyStmts ctx uid y
      rn = rewriteApplyStmts ctx ry.nextId n
    in { stmts: [ GoIfElse c ry.stmts rn.stmts ], nextId: rn.nextId, count: ry.count + rn.count, used: Set.union ry.used rn.used }
  other -> { stmts: [ other ], nextId: uid, count: 0, used: Set.empty }

rewriteApplyInLoop
  :: ApplyRewriteCtx
  -> Array GoExpr
  -> { stmts :: Array GoExpr, count :: Int, usedCallees :: Set String }
rewriteApplyInLoop ctx stmts0 =
  case ctx.mbModel of
    Just model ->
      let
        emitPop uid pt kExpr argExpr = emitApplyDispatch ctx uid (Just pt) kExpr argExpr
        r = StepFold.optimizeSwitchArms model (rewriteApplyStmts ctx) emitPop stmts0
      in { stmts: r.stmts, count: r.count, usedCallees: r.used }
    Nothing ->
      let r = rewriteApplyStmts ctx 0 stmts0
      in { stmts: r.stmts, count: r.count, usedCallees: r.used }

-- | Find `GoBlock [... preStmts ..., GoFor lbl loopStmts]` inside a function body
-- | and rewrite eligible interpreter loops.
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
                ctx = { modNameStr, mbModel, fnMap, constAdts, arenaSlots, plan, targets, iaFnMap }
                rw = rewriteApplyInLoop ctx loopStmts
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
            neededIaNames = closeProducerCallees modNameStr producers rewrittenDecls.usedCallees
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
