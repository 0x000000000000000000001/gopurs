module Gopurs.Opt.Fusion.ListProducerFusion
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
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..))
import Gopurs.Ast.GoSymbol (GoReference(..))
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Opt.Fusion.ListProducerFusion.Rewrite
  ( CmpOp(..)
  , MatchedProducer
  , ProducerInfo
  , endsWith
  , extractIntLit
  , flipCmpOp
  , parseCmpOp
  , rewriteDecl
  , substExpr
  )

-- | General producer-to-consumer stream fusion for tail-recursive singly-linked
-- | `Data.List.Types.Cons` accumulator builders.
-- |
-- | Recognizes same-module tail-recursive builder functions of the form:
-- |   func build(k_loop int64, acc_loop *Cons[E], extra...) *Cons[E] {
-- |     label: for {
-- |       k := k_loop; acc := acc_loop; ...
-- |       if k <op> stop { return acc }
-- |       k_loop = k - step // or k + step
-- |       acc_loop = &Cons[E]{1, elemExpr(k, extra...), acc}
-- |       continue label
-- |     }
-- |   }
-- |
-- | When a freshly built list (direct call or 1-step PBO-peeled branch,
-- | including outlined `___gopurs_cold_branch_*` wrappers) is consumed solely
-- | by a single read-only `for ; cur != nil; cur = cur.V1` traversal loop and
-- | never escapes, rewrites the consumer loop to iterate the counter directly
-- | in head-to-tail order (guarded by exact int32 non-wraparound bounds, with
-- | fallback to the original builder on out-of-range/wraparound inputs).
-- | Also pre-sizes constant-capacity temporary slice buffers initialized right
-- | before the consumer loop from the exact trip count (clamped to 65536).

type ColdWrapper =
  { params :: Array String
  , retExpr :: GoExpr
  }

type AnalysisEnv =
  { ownerTag :: String
  , producers :: Map String ProducerInfo
  , coldWrappers :: Map String ColdWrapper
  }

optimizeDecls :: String -> Array GoDecl -> Array GoDecl
optimizeDecls modNameStr decls =
  let
    ownerTag = "generated/" <> modNameStr
    producers = Map.fromFoldable $ Array.mapMaybe (analyzeProducer ownerTag) decls
  in
    if Map.isEmpty producers then decls
    else
      let
        coldWrappers = Map.fromFoldable $ Array.mapMaybe (analyzeColdWrapper ownerTag) decls
        env = { ownerTag, producers, coldWrappers }
      in
        map (rewriteDecl (matchProducerAtHead env)) decls

-- ============================================================================
-- 1. Analyze tail-recursive Cons-accumulator producers & cold-branch wrappers
-- ============================================================================

analyzeColdWrapper :: String -> GoDecl -> Maybe (Tuple String ColdWrapper)
analyzeColdWrapper ownerTag = case _ of
  GoFunctionDecl fn
    | fn.name.owner == ownerTag
    , String.contains (Pattern "___gopurs_cold_branch_") fn.name.name ->
        case unwrapSingleBlock (TailReturnPass.optimize fn.body) of
          [ GoReturn retExpr ] ->
            Just (Tuple fn.name.name { params: map fst fn.params, retExpr })
          _ -> Nothing
  _ -> Nothing

unwrapSingleBlock :: GoExpr -> Array GoExpr
unwrapSingleBlock = case _ of
  GoBlock stmts -> stmts
  other -> [ other ]

consElemType :: GoType -> Maybe { elemTy :: GoType, fullPath :: String }
consElemType = case _ of
  TypeStructPointer sp
    | sp.structName == "Constructor_Data_List_Types_Cons"
    , [ elemTy ] <- sp.typeArgs ->
        Just { elemTy, fullPath: sp.fullPath }
  _ -> Nothing

analyzeProducer :: String -> GoDecl -> Maybe (Tuple String ProducerInfo)
analyzeProducer ownerTag = case _ of
  GoFunctionDecl fn
    | fn.name.owner == ownerTag -> do
        { elemTy, fullPath } <- consElemType fn.result
        -- Must have 2..6 parameters: at least one Int64 counter and one *Cons[elemTy] acc.
        let arity = Array.length fn.params
        if arity < 2 || arity > 6 then Nothing else pure unit
        { label, stmts } <- case TailReturnPass.optimize fn.body of
          GoFor label stmts -> Just { label, stmts }
          GoBlock [ GoFor label stmts ] -> Just { label, stmts }
          _ -> Nothing
        -- Parse iteration bindings `var p T = p_loop` + `_ = p` and extract core body statements.
        parsed <- parseLoopHeader fn.params stmts
        -- Recognize base-exit + single recursive step.
        { cond, retExpr, stepStmts } <- extractBaseAndStep label parsed.rest
        -- Return expression must be one of the *Cons[elemTy] parameters (`accVar`).
        accVar <- case retExpr of
          GoVar v -> Just v
          _ -> Nothing
        accParam <- Array.find (\p -> p.localName == accVar) parsed.boundParams
        accCons <- consElemType accParam.goType
        if accCons.elemTy /= elemTy then Nothing else pure unit
        -- Find the mutated counter parameter and the Cons push onto accLoopVar.
        { kParam, isUp, step, elemExpr } <- analyzeStep label parsed.boundParams accParam stepStmts
        -- Condition must compare kVar against a pure loop-invariant stopExpr.
        let invariantVars = Set.fromFoldable $ Array.mapMaybe
              (\p -> if p.index /= kParam.index && p.index /= accParam.index then Just p.localName else Nothing)
              parsed.boundParams
        { cmpOp, stopExpr } <- parseStopCond kParam.localName invariantVars cond
        -- Check direction compatibility with exit condition.
        if not (isDirectionCompatible isUp cmpOp step) then Nothing else pure unit
        -- Verify elemExpr is pure and only references kVar + invariantVars (never accVar).
        let allowedElemVars = Set.insert kParam.localName invariantVars
        if not (isPureExpr allowedElemVars elemExpr) then Nothing else pure unit
        let
          extraParams = Array.filter (\p -> p.index /= kParam.index && p.index /= accParam.index) parsed.boundParams
        pure $ Tuple fn.name.name
          { name: fn.name.name
          , sym: fn.name
          , arity
          , kIdx: kParam.index
          , accIdx: accParam.index
          , extraIdxs: map _.index extraParams
          , kVar: kParam.localName
          , accVar: accParam.localName
          , extraVars: map (\p -> Tuple p.index p.localName) extraParams
          , elemGoTy: elemTy
          , consFullPath: fullPath
          , cmpOp
          , stopExpr
          , isUp
          , step
          , elemExpr
          }
  _ -> Nothing

type BoundParam =
  { index :: Int
  , loopName :: String
  , localName :: String
  , goType :: GoType
  }

parseLoopHeader :: Array (Tuple String GoType) -> Array GoExpr -> Maybe { boundParams :: Array BoundParam, rest :: Array GoExpr }
parseLoopHeader params stmts =
  let
    stmts0 = case Array.uncons stmts of
      Just { head: GoIfElse (GoVar "false") [ GoContinue _ ] [], tail } -> tail
      _ -> stmts
    go idx acc rem =
      if idx >= Array.length params then
        Just { boundParams: acc, rest: rem }
      else case Array.index params idx of
        Nothing -> Nothing
        Just (Tuple loopName goType) ->
          case Array.uncons rem of
            Just { head: h, tail: t1 } -> do
              localName <- matchIterBind loopName h
              let
                t2 = case Array.uncons t1 of
                  Just { head: GoMutate "_" (GoVar v), tail } | v == localName -> tail
                  Just { head: GoRaw c, tail } | String.trim c.text == ("_ = " <> localName) -> tail
                  _ -> t1
              go (idx + 1) (Array.snoc acc { index: idx, loopName, localName, goType }) t2
            Nothing -> Nothing
  in
    go 0 [] stmts0

matchIterBind :: String -> GoExpr -> Maybe String
matchIterBind loopName = case _ of
  GoAssign localName (GoVar rhs) | rhs == loopName -> Just localName
  GoRaw code ->
    let
      txt = String.trim code.text
      suffix = " = " <> loopName
    in
      if String.contains (Pattern "var ") txt && endsWith suffix txt then
        case String.stripPrefix (Pattern "var ") txt of
          Just afterVar -> Array.head (String.split (Pattern " ") (String.trim afterVar))
          Nothing -> Nothing
      else Nothing
  _ -> Nothing

-- Strip `{` ... `}` raw-brace groups into structured groups.
stripBraceGroups :: Array GoExpr -> Array (Array GoExpr)
stripBraceGroups stmts = go stmts []
  where
  go rem acc = case Array.uncons rem of
    Nothing -> acc
    Just { head: GoRaw c, tail } | String.trim c.text == "{" ->
      case takeUntilClose 0 [] tail of
        Just { inside, after } -> go after (Array.snoc acc inside)
        Nothing -> Array.snoc acc rem
    Just { head, tail } ->
      go tail (Array.snoc acc [ head ])

  takeUntilClose depth inside rem = case Array.uncons rem of
    Nothing -> Nothing
    Just { head: GoRaw c, tail } | String.trim c.text == "{" ->
      takeUntilClose (depth + 1) (Array.snoc inside (GoRaw c)) tail
    Just { head: GoRaw c, tail } | String.trim c.text == "}" ->
      if depth == 0 then Just { inside, after: tail }
      else takeUntilClose (depth - 1) (Array.snoc inside (GoRaw c)) tail
    Just { head, tail } ->
      takeUntilClose depth (Array.snoc inside head) tail

extractBaseAndStep :: String -> Array GoExpr -> Maybe { cond :: GoExpr, retExpr :: GoExpr, stepStmts :: Array GoExpr }
extractBaseAndStep label stmts =
  case stripBraceGroups stmts of
    [ [ GoIfElse cond [ GoReturn retExpr ] [] ], stepStmts ]
      | endsWithContinue label stepStmts ->
          Just { cond, retExpr, stepStmts }
    [ [ GoIfElse cond [ GoReturn retExpr ] stepStmts ] ]
      | endsWithContinue label stepStmts ->
          Just { cond, retExpr, stepStmts }
    _ -> Nothing

endsWithContinue :: String -> Array GoExpr -> Boolean
endsWithContinue label stmts = case Array.last stmts of
  Just (GoContinue target) -> target == label
  _ -> false

analyzeStep
  :: String
  -> Array BoundParam
  -> BoundParam
  -> Array GoExpr
  -> Maybe { kParam :: BoundParam, isUp :: Boolean, step :: Int, elemExpr :: GoExpr }
analyzeStep label boundParams accParam stepStmts = do
  { init: muts, last } <- Array.unsnoc stepStmts
  case last of
    GoContinue l | l == label -> pure unit
    _ -> Nothing
  -- Collect all GoMutate target -> rhs; reject any other statement kind.
  mutMap <- foldl
    (\mAcc s -> do
      m <- mAcc
      case s of
        GoMutate target rhs ->
          if Map.member target m then Nothing else Just (Map.insert target rhs m)
        _ -> Nothing)
    (Just Map.empty)
    muts
  -- accParam.loopName must be updated to &Cons[E]{1, elemExpr, accVar}.
  accRhs <- Map.lookup accParam.loopName mutMap
  elemExpr <- matchConsPush accParam.localName accRhs
  -- Exactly one TypeInt64 parameter must be updated via k - step or k + step;
  -- all other parameters must remain invariant (either unmutated or mutated to themselves).
  let
    nonAccParams = Array.filter (\p -> p.index /= accParam.index) boundParams
    checkParam p = case Map.lookup p.loopName mutMap of
      Nothing -> Just (Tuple p Nothing)
      Just (GoVar v) | v == p.localName -> Just (Tuple p Nothing)
      Just rhs -> case p.goType of
        TypeInt64 -> do
          stepInfo <- matchCounterStep p.localName rhs
          pure (Tuple p (Just stepInfo))
        _ -> Nothing
  checked <- Array.foldM (\acc p -> map (\r -> Array.snoc acc r) (checkParam p)) [] nonAccParams
  -- Also ensure mutMap has no unexpected targets outside loop parameters.
  let loopNames = Set.fromFoldable (map _.loopName boundParams)
  if Array.any (\k -> not (Set.member k loopNames)) (Array.fromFoldable (Map.keys mutMap)) then Nothing else pure unit
  let stepped = Array.mapMaybe (\(Tuple p mbS) -> map (\s -> { p, s }) mbS) checked
  case stepped of
    [ { p: kParam, s: { isUp, step } } ] ->
      Just { kParam, isUp, step, elemExpr }
    _ -> Nothing

matchConsPush :: String -> GoExpr -> Maybe GoExpr
matchConsPush accVar = case _ of
  GoConstructor _ sym _ [ elemExpr, GoVar tailVar ]
    | sym.name == "Constructor_Data_List_Types_Cons" && tailVar == accVar ->
        Just elemExpr
  _ -> Nothing

matchCounterStep :: String -> GoExpr -> Maybe { isUp :: Boolean, step :: Int }
matchCounterStep kVar = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntSub") [ GoVar v, rhs ]
    | v == kVar -> do
        s <- extractPosInt rhs
        pure { isUp: false, step: s }
  GoBinOp "-" (GoVar v) rhs
    | v == kVar -> do
        s <- extractPosInt rhs
        pure { isUp: false, step: s }
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ GoVar v, rhs ]
    | v == kVar -> do
        s <- extractPosInt rhs
        pure { isUp: true, step: s }
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ lhs, GoVar v ]
    | v == kVar -> do
        s <- extractPosInt lhs
        pure { isUp: true, step: s }
  GoBinOp "+" (GoVar v) rhs
    | v == kVar -> do
        s <- extractPosInt rhs
        pure { isUp: true, step: s }
  GoBinOp "+" lhs (GoVar v)
    | v == kVar -> do
        s <- extractPosInt lhs
        pure { isUp: true, step: s }
  _ -> Nothing

extractPosInt :: GoExpr -> Maybe Int
extractPosInt e = do
  n <- extractIntLit e
  if n >= 1 && n <= 1048576 then Just n else Nothing

parseStopCond :: String -> Set String -> GoExpr -> Maybe { cmpOp :: CmpOp, stopExpr :: GoExpr }
parseStopCond kVar invariantVars = case _ of
  GoBinOp opStr lhs rhs -> do
    op <- parseCmpOp opStr
    if lhs == GoVar kVar && isPureExpr invariantVars rhs then
      Just { cmpOp: op, stopExpr: rhs }
    else if rhs == GoVar kVar && isPureExpr invariantVars lhs then
      Just { cmpOp: flipCmpOp op, stopExpr: lhs }
    else
      Nothing
  _ -> Nothing

isDirectionCompatible :: Boolean -> CmpOp -> Int -> Boolean
isDirectionCompatible isUp cmpOp step =
  if isUp then
    case cmpOp of
      CmpEq -> step == 1
      CmpGe -> true
      CmpGt -> true
      _ -> false
  else
    case cmpOp of
      CmpEq -> step == 1
      CmpLe -> true
      CmpLt -> true
      _ -> false

-- Check that an expression is pure (no side effects, no closures, no raw Go,
-- no arbitrary function calls) and only references variables in `allowed`.
isPureExpr :: Set String -> GoExpr -> Boolean
isPureExpr allowed = go
  where
  go = case _ of
    GoVar v -> Set.member v allowed
    GoInt _ -> true
    GoString _ -> true
    GoBinOp _ l r -> go l && go r
    GoPrefixOp _ e -> go e
    GoSelector (GoVar v) _ -> Set.member v allowed
    GoSelector e _ -> go e
    GoStructValue _ _ args -> Array.all go args
    GoCall (GoVar fn) args
      | fn == "int64" || fn == "int32" || fn == "uint64" || fn == "uint32" || fn == "float64" || fn == "bool" ->
          Array.all go args
    GoCall (GoSelector (GoVar "gopurs_runtime") fn) args
      | isPureRuntimeFn fn -> Array.all go args
    _ -> false

isPureRuntimeFn :: String -> Boolean
isPureRuntimeFn fn =
  fn == "IntAdd" || fn == "IntSub" || fn == "IntMul" || fn == "IntNegate"
    || fn == "IntBitAnd" || fn == "IntBitOr" || fn == "IntBitXor" || fn == "IntBitNot"
    || fn == "IntShl" || fn == "IntShr" || fn == "IntZshr"
    || fn == "IntDiv" || fn == "IntMod" || fn == "IntModPos64" || fn == "IntModPos32"
    || fn == "IntDivPos64" || fn == "IntDivPos32"

-- ============================================================================
-- 2. Producer call-site matching (direct & 1-step PBO-peeled branches)
-- ============================================================================

-- Match either:
-- (A) Direct call: `xs := Call_M_build(start, nil, extras...)`
-- (B) `var xs *Cons[E]` + `xs = Call_M_build(start, nil, extras...)`
-- (C) 1-step PBO-peeled branch:
--     `var xs *Cons[E]`
--     `{` `if cond(start, stop) { xs = nil; goto end }` `}`
--     `xs = Call_M_build(step(start), &Cons{1, elem(start), nil}, extras...)` (or via cold_branch wrapper!)
--     `end:`
matchProducerAtHead :: AnalysisEnv -> Array GoExpr -> Maybe MatchedProducer
matchProducerAtHead env rem =
  case matchPeeledProducer env rem of
    Just r -> Just r
    Nothing -> matchDirectProducer env rem

matchDirectProducer :: AnalysisEnv -> Array GoExpr -> Maybe MatchedProducer
matchDirectProducer env rem = case rem of
  _ -> case Array.index rem 0 of
    Just (GoAssign xsVar callExpr) -> do
      matched <- matchDirectBuildCall env callExpr
      pure (matched { xsVar = xsVar, consumedCount = 1 })
    Just (GoRaw declCode) -> do
      xsVar <- parseConsVarDecl declCode.text
      case Array.index rem 1 of
        Just (GoMutate target callExpr) | target == xsVar -> do
          matched <- matchDirectBuildCall env callExpr
          pure (matched { xsVar = xsVar, consumedCount = 2 })
        _ -> Nothing
    _ -> Nothing

matchDirectBuildCall
  :: AnalysisEnv
  -> GoExpr
  -> Maybe { xsVar :: String, producer :: ProducerInfo, startExpr :: GoExpr, extraArgs :: Array (Tuple Int GoExpr), consumedCount :: Int }
matchDirectBuildCall env = case _ of
  GoCall fn args -> do
    fnName <- matchLocalCallSym env.ownerTag fn
    prod <- Map.lookup fnName env.producers
    if Array.length args /= prod.arity then Nothing else pure unit
    startExpr <- Array.index args prod.kIdx
    accArg <- Array.index args prod.accIdx
    if not (isNilConsExpr accArg) then Nothing else pure unit
    extraArgs <- Array.foldM
      (\acc idx -> map (\a -> Array.snoc acc (Tuple idx a)) (Array.index args idx))
      []
      prod.extraIdxs
    pure { xsVar: "", producer: prod, startExpr, extraArgs, consumedCount: 0 }
  _ -> Nothing

matchPeeledProducer :: AnalysisEnv -> Array GoExpr -> Maybe MatchedProducer
matchPeeledProducer env rem = do
  -- Statement 0: `var xs *Constructor_Data_List_Types_Cons[...]`
  xsVar <- case Array.index rem 0 of
    Just (GoRaw c) -> parseConsVarDecl c.text
    _ -> Nothing
  -- Statements 1..: `{`, `if cond { xs = nil; goto endLabel }`, `}` (or unwrapped `if`).
  { cond, endLabel, nextIdx } <- matchPeeledIf xsVar 1 rem
  -- Next statement: `xs = <call>` or `{ xs = <call> }`
  { callExpr, afterCallIdx } <- matchPeeledFallback xsVar nextIdx rem
  -- Final statement: `<endLabel>:`
  case Array.index rem afterCallIdx of
    Just (GoRaw c) | String.trim c.text == (endLabel <> ":") -> pure unit
    _ -> Nothing
  -- Expand cold-branch wrapper if present.
  expandedCall <- expandColdCall env callExpr
  -- Verify `expandedCall` is `Call_M_build(step(start), &Cons{1, elem(start), nil}, extras...)`
  -- and that `cond` matches `prod.cmpOp(start, stop)`!
  case expandedCall of
    GoCall fn args -> do
      fnName <- matchLocalCallSym env.ownerTag fn
      prod <- Map.lookup fnName env.producers
      if Array.length args /= prod.arity then Nothing else pure unit
      stepArg <- Array.index args prod.kIdx
      accArg <- Array.index args prod.accIdx
      extraArgs <- Array.foldM
        (\acc idx -> map (\a -> Array.snoc acc (Tuple idx a)) (Array.index args idx))
        []
        prod.extraIdxs
      -- Build substitution map from extraVars -> extraArgs.
      let
        extraSub = Map.fromFoldable $ Array.mapMaybe
          (\(Tuple idx localName) ->
            map (Tuple localName) (map snd (Array.find (\(Tuple i _) -> i == idx) extraArgs)))
          prod.extraVars
        expectedStop = substExpr extraSub prod.stopExpr
      -- Extract `startExpr` from `cond` matching `startExpr <cmpOp> expectedStop`.
      startExpr <- matchInstantiatedCond prod.cmpOp expectedStop cond
      -- Verify `stepArg` matches `IntSub(startExpr, step)` or `IntAdd(startExpr, step)`.
      if not (matchesStepExpr prod.isUp prod.step startExpr stepArg) then Nothing else pure unit
      -- Verify `accArg` is `&Cons{1, elemExpr[k:=start, extra:=extraArgs], nil}`.
      let fullSub = Map.insert prod.kVar startExpr extraSub
      let expectedElem = substExpr fullSub prod.elemExpr
      if not (matchesPeeledCons expectedElem accArg) then Nothing else pure unit
      pure
        { xsVar
        , producer: prod
        , startExpr
        , extraArgs
        , consumedCount: afterCallIdx + 1
        }
    _ -> Nothing

parseConsVarDecl :: String -> Maybe String
parseConsVarDecl txt =
  let trimmed = String.trim txt
  in case String.stripPrefix (Pattern "var ") trimmed of
    Just rest ->
      case String.split (Pattern " ") (String.trim rest) of
        [ name, tyStr ] | String.contains (Pattern "*Constructor_Data_List_Types_Cons[") tyStr -> Just name
        _ -> Nothing
    Nothing -> Nothing

matchPeeledIf :: String -> Int -> Array GoExpr -> Maybe { cond :: GoExpr, endLabel :: String, nextIdx :: Int }
matchPeeledIf xsVar idx rem =
  case Array.index rem idx, Array.index rem (idx + 1), Array.index rem (idx + 2) of
    Just (GoRaw o), Just (GoIfElse cond yes []), Just (GoRaw cl)
      | String.trim o.text == "{" && String.trim cl.text == "}" -> do
          endLabel <- matchNilGoto xsVar yes
          pure { cond, endLabel, nextIdx: idx + 3 }
    Just (GoIfElse cond yes []), _, _ -> do
      endLabel <- matchNilGoto xsVar yes
      pure { cond, endLabel, nextIdx: idx + 1 }
    _, _, _ -> Nothing

matchNilGoto :: String -> Array GoExpr -> Maybe String
matchNilGoto xsVar = case _ of
  [ GoMutate target rhs, GoRaw gotoCode ]
    | target == xsVar && isNilConsExpr rhs ->
        String.stripPrefix (Pattern "goto ") (String.trim gotoCode.text)
  _ -> Nothing

matchPeeledFallback :: String -> Int -> Array GoExpr -> Maybe { callExpr :: GoExpr, afterCallIdx :: Int }
matchPeeledFallback xsVar idx rem =
  case Array.index rem idx of
    Just (GoMutate target callExpr) | target == xsVar ->
      Just { callExpr, afterCallIdx: idx + 1 }
    Just (GoRaw o) | String.trim o.text == "{" ->
      case Array.index rem (idx + 1), Array.index rem (idx + 2) of
        Just (GoMutate target callExpr), Just (GoRaw cl)
          | target == xsVar && String.trim cl.text == "}" ->
              Just { callExpr, afterCallIdx: idx + 3 }
        _, _ -> Nothing
    _ -> Nothing

expandColdCall :: AnalysisEnv -> GoExpr -> Maybe GoExpr
expandColdCall env = case _ of
  call@(GoCall fn args) ->
    case matchLocalCallSym env.ownerTag fn of
      Just fnName -> case Map.lookup fnName env.coldWrappers of
        Just cw | Array.length cw.params == Array.length args ->
          let sub = Map.fromFoldable (Array.zip cw.params args)
          in Just (substExpr sub cw.retExpr)
        _ -> Just call
      Nothing -> Just call
  other -> Just other

matchLocalCallSym :: String -> GoExpr -> Maybe String
matchLocalCallSym ownerTag = case _ of
  GoRef (SymbolReference sym) | sym.owner == ownerTag -> Just sym.name
  _ -> Nothing

isNilConsExpr :: GoExpr -> Boolean
isNilConsExpr = case _ of
  GoConstructor _ sym _ [] | sym.name == "Constructor_Data_List_Types_Cons" -> true
  GoVar "nil" -> true
  GoRaw c ->
    let t = String.trim c.text
    in t == "nil" || (String.contains (Pattern "(*Constructor_Data_List_Types_Cons[") t && endsWith ")(nil)" t)
  _ -> false

matchInstantiatedCond :: CmpOp -> GoExpr -> GoExpr -> Maybe GoExpr
matchInstantiatedCond expectedOp expectedStop = case _ of
  GoBinOp opStr lhs rhs -> do
    op <- parseCmpOp opStr
    if op == expectedOp && exprsAlphaEq rhs expectedStop then Just lhs
    else if flipCmpOp op == expectedOp && exprsAlphaEq lhs expectedStop then Just rhs
    else Nothing
  _ -> Nothing

matchesStepExpr :: Boolean -> Int -> GoExpr -> GoExpr -> Boolean
matchesStepExpr isUp step startExpr = case _ of
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntSub") [ a, b ]
    | not isUp -> exprsAlphaEq a startExpr && extractIntLit b == Just step
  GoBinOp "-" a b
    | not isUp -> exprsAlphaEq a startExpr && extractIntLit b == Just step
  GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ a, b ]
    | isUp -> (exprsAlphaEq a startExpr && extractIntLit b == Just step)
        || (exprsAlphaEq b startExpr && extractIntLit a == Just step)
  GoBinOp "+" a b
    | isUp -> (exprsAlphaEq a startExpr && extractIntLit b == Just step)
        || (exprsAlphaEq b startExpr && extractIntLit a == Just step)
  _ -> false

matchesPeeledCons :: GoExpr -> GoExpr -> Boolean
matchesPeeledCons expectedElem = case _ of
  GoConstructor _ sym _ [ elemArg, tailArg ]
    | sym.name == "Constructor_Data_List_Types_Cons" ->
        exprsAlphaEq elemArg expectedElem && isNilConsExpr tailArg
  _ -> false

exprsAlphaEq :: GoExpr -> GoExpr -> Boolean
exprsAlphaEq a b =
  if a == b then true
  else case extractIntLit a, extractIntLit b of
    Just x, Just y -> x == y
    _, _ -> false
