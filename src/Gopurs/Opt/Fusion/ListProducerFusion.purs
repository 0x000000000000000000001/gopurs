module Gopurs.Opt.Fusion.ListProducerFusion
  ( optimizeDecls
  ) where

import Prelude

import Data.Array as Array
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoSymbol (GoReference(..), GoSymbol)
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass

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

data CmpOp
  = CmpEq
  | CmpLe
  | CmpLt
  | CmpGe
  | CmpGt

derive instance eqCmpOp :: Eq CmpOp

type ProducerInfo =
  { name :: String
  , sym :: GoSymbol
  , arity :: Int
  , kIdx :: Int
  , accIdx :: Int
  , extraIdxs :: Array Int
  , kVar :: String
  , accVar :: String
  , extraVars :: Array (Tuple Int String) -- (paramIndex, localVarName)
  , elemGoTy :: GoType
  , consFullPath :: String
  , cmpOp :: CmpOp -- condition `k <cmpOp> stopExpr` triggers `return acc`
  , stopExpr :: GoExpr -- expressed in terms of extraVars / constants
  , isUp :: Boolean -- false = IntSub(k, step), true = IntAdd(k, step)
  , step :: Int -- >= 1 (== 1 when cmpOp == CmpEq)
  , elemExpr :: GoExpr -- pure expression over kVar and extraVars
  }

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
        map (rewriteDecl env) decls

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

endsWith :: String -> String -> Boolean
endsWith suffix str =
  let
    n = String.length str
    m = String.length suffix
  in
    n >= m && String.drop (n - m) str == suffix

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

extractIntLit :: GoExpr -> Maybe Int
extractIntLit = case _ of
  GoInt n -> Just n
  GoCall (GoVar "int64") [ GoInt n ] -> Just n
  GoPrefixOp "-" inner -> map negate (extractIntLit inner)
  _ -> Nothing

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

parseCmpOp :: String -> Maybe CmpOp
parseCmpOp = case _ of
  "==" -> Just CmpEq
  "<=" -> Just CmpLe
  "<" -> Just CmpLt
  ">=" -> Just CmpGe
  ">" -> Just CmpGt
  _ -> Nothing

flipCmpOp :: CmpOp -> CmpOp
flipCmpOp = case _ of
  CmpEq -> CmpEq
  CmpLe -> CmpGe
  CmpLt -> CmpGt
  CmpGe -> CmpLe
  CmpGt -> CmpLt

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
-- 2. Rewrite producer + single-use consumer sites
-- ============================================================================

rewriteDecl :: AnalysisEnv -> GoDecl -> GoDecl
rewriteDecl env = case _ of
  GoFunctionDecl fn -> GoFunctionDecl (fn { body = rewriteExpr env fn.body })
  GoCachedValue b -> GoCachedValue (b { expression = rewriteExpr env b.expression })
  GoInitDecl sym e -> GoInitDecl sym (rewriteExpr env e)
  other -> other

rewriteExpr :: AnalysisEnv -> GoExpr -> GoExpr
rewriteExpr env = go
  where
  go = case _ of
    GoBlock stmts -> GoBlock (rewriteStmts env stmts)
    GoFuncBlock params stmts ret -> GoFuncBlock params (rewriteStmts env stmts) ret
    GoFuncLit params stmts retExpr retTy -> GoFuncLit params (rewriteStmts env stmts) (go retExpr) retTy
    GoIfElse c y n -> GoIfElse (go c) (rewriteStmts env y) (rewriteStmts env n)
    GoFor l stmts -> GoFor l (rewriteStmts env stmts)
    GoForRange h stmts -> GoForRange h (rewriteStmts env stmts)
    GoReturn e -> GoReturn (go e)
    GoAssign v e -> GoAssign v (go e)
    GoMutate v e -> GoMutate v (go e)
    GoCall f args -> GoCall (go f) (map go args)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoSelector e f -> GoSelector (go e) f
    GoIndex e i -> GoIndex (go e) (go i)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoBoxStructPointer t e -> GoBoxStructPointer t (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoConstructor t s ts args -> GoConstructor t s ts (map go args)
    GoConstructorDict t args -> GoConstructorDict t (map go args)
    GoConstructorAccess e s ts i b -> GoConstructorAccess (go e) s ts i b
    GoStructValue n ts args -> GoStructValue n ts (map go args)
    GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordUpdateDict e ps -> GoRecordUpdateDict (go e) (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordUpdateStatic e n i1 i2 -> GoRecordUpdateStatic (go e) n (map (\(Tuple i v) -> Tuple i (go v)) i1) (map (\(Tuple k v) -> Tuple k (go v)) i2)
    GoRecordUpdateNative ty e ps -> GoRecordUpdateNative ty (go e) (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordAccess e f -> GoRecordAccess (go e) f
    GoStructAccess e f -> GoStructAccess (go e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (go e) f
    GoRecordAccessStatic e i n -> GoRecordAccessStatic (go e) i n
    GoIIFE v rhs body -> GoIIFE v (go rhs) (go body)
    GoLetRec bs body -> GoLetRec (map (\(Tuple k v) -> Tuple k (go v)) bs) (go body)
    GoBranch bs def -> GoBranch (map (\(Tuple c t) -> Tuple (go c) (go t)) bs) (go def)
    other -> other

type MatchedProducer =
  { xsVar :: String
  , producer :: ProducerInfo
  , startExpr :: GoExpr
  , extraArgs :: Array (Tuple Int GoExpr) -- (paramIndex, argExpr)
  , consumedCount :: Int -- number of statements consumed from slice
  }

rewriteStmts :: AnalysisEnv -> Array GoExpr -> Array GoExpr
rewriteStmts env stmts = go 0 []
  where
  n = Array.length stmts

  go idx acc
    | idx >= n = acc
    | otherwise =
        let rem = Array.drop idx stmts
        in case matchProducerAndConsumer env rem of
          Just { replacement, consumed } ->
            go (idx + consumed) (acc <> map (rewriteExpr env) replacement)
          Nothing ->
            case Array.index stmts idx of
              Just s -> go (idx + 1) (Array.snoc acc (rewriteExpr env s))
              Nothing -> acc

matchProducerAndConsumer :: AnalysisEnv -> Array GoExpr -> Maybe { replacement :: Array GoExpr, consumed :: Int }
matchProducerAndConsumer env rem = do
  mp <- matchProducerAtHead env rem
  let afterProd = Array.drop mp.consumedCount rem
  -- Skip optional `_ = xsVar` immediately after producer.
  let
    Tuple skippedUnderscore afterSkip = case Array.uncons afterProd of
      Just { head: GoMutate "_" (GoVar v), tail } | v == mp.xsVar -> Tuple 1 tail
      Just { head: GoRaw c, tail } | String.trim c.text == ("_ = " <> mp.xsVar) -> Tuple 1 tail
      _ -> Tuple 0 afterProd
  -- Consumer must be the very next statement (containing a GoFuncLit / GoFuncBlock IIFE
  -- consuming xsVar) OR a sibling `cur := xsVar; ...; for ; cur != nil; cur = cur.V1` sequence.
  case Array.uncons afterSkip of
    Nothing -> Nothing
    Just { head: consumerStmt, tail: restAfterConsumer } ->
      -- xsVar must NEVER be referenced in restAfterConsumer!
      if exprsMentionVar mp.xsVar restAfterConsumer then Nothing
      else case tryFuseInStmt mp consumerStmt of
        Just fusedStmt ->
          Just
            { replacement: [ fusedStmt ]
            , consumed: mp.consumedCount + skippedUnderscore + 1
            }
        Nothing ->
          -- Try sibling `cur := xsVar; ...; for ; cur != nil; cur = cur.V1` directly in afterSkip.
          case tryFuseSiblingLoop mp afterSkip of
            Just { replacement, consumed: siblingConsumed } ->
              Just
                { replacement
                , consumed: mp.consumedCount + skippedUnderscore + siblingConsumed
                }
            Nothing -> Nothing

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

-- ============================================================================
-- 3. Consumer matching & fused loop emission
-- ============================================================================

-- Find a single immediately-invoked GoFuncLit / GoFuncBlock inside `stmt` that
-- consumes `mp.xsVar` in a read-only `for ; cur != nil; cur = cur.V1` loop,
-- with zero other occurrences of `mp.xsVar` anywhere else in `stmt`.
tryFuseInStmt :: MatchedProducer -> GoExpr -> Maybe GoExpr
tryFuseInStmt mp stmt =
  if countVarRefs mp.xsVar stmt /= 1 then Nothing
  else rewriteSingleConsumerIife mp stmt

rewriteSingleConsumerIife :: MatchedProducer -> GoExpr -> Maybe GoExpr
rewriteSingleConsumerIife mp = go
  where
  go = case _ of
    GoCall (GoFuncLit [] bodyStmts retExpr retTy) [] -> do
      fusedBody <- fuseLoopInBlock mp bodyStmts (exprMentionsVar mp.xsVar retExpr)
      pure (GoCall (GoFuncLit [] fusedBody retExpr retTy) [])
    GoCall (GoFuncBlock [] bodyStmts retTy) [] -> do
      fusedBody <- fuseLoopInBlock mp bodyStmts false
      pure (GoCall (GoFuncBlock [] fusedBody retTy) [])
    GoReturn e -> map GoReturn (go e)
    GoAssign v e -> map (GoAssign v) (go e)
    GoMutate v e -> map (GoMutate v) (go e)
    GoCall f args ->
      if exprMentionsVar mp.xsVar f then Nothing
      else
        let
          idxs = Array.mapMaybe (\(Tuple i a) -> if exprMentionsVar mp.xsVar a then Just i else Nothing) (Array.mapWithIndex Tuple args)
        in case idxs of
          [ targetIdx ] -> do
            arg <- Array.index args targetIdx
            arg' <- go arg
            args' <- Array.updateAt targetIdx arg' args
            pure (GoCall f args')
          _ -> Nothing
    GoBinOp op l r ->
      if exprMentionsVar mp.xsVar l && not (exprMentionsVar mp.xsVar r) then
        map (\l' -> GoBinOp op l' r) (go l)
      else if exprMentionsVar mp.xsVar r && not (exprMentionsVar mp.xsVar l) then
        map (\r' -> GoBinOp op l r') (go r)
      else Nothing
    _ -> Nothing

tryFuseSiblingLoop :: MatchedProducer -> Array GoExpr -> Maybe { replacement :: Array GoExpr, consumed :: Int }
tryFuseSiblingLoop mp stmts = do
  { curVar, preStmts, loopIdx, loopBody, afterLoop } <- findCurLoopAtHead mp.xsVar stmts
  -- Ensure neither xsVar nor curVar is referenced after the loop.
  if exprsMentionVar mp.xsVar afterLoop || exprsMentionVar curVar afterLoop then Nothing
  else do
    fused <- buildFusedSection mp curVar preStmts loopBody
    pure { replacement: fused, consumed: loopIdx + 1 }

fuseLoopInBlock :: MatchedProducer -> Array GoExpr -> Boolean -> Maybe (Array GoExpr)
fuseLoopInBlock mp stmts retMentionsXs =
  if retMentionsXs then Nothing
  else do
    { curVar, preStmts, loopBody, afterLoop } <- findCurLoopAtHead mp.xsVar stmts
    if exprsMentionVar mp.xsVar afterLoop || exprsMentionVar curVar afterLoop then Nothing
    else do
      fused <- buildFusedSection mp curVar preStmts loopBody
      pure (fused <> afterLoop)

findCurLoopAtHead
  :: String
  -> Array GoExpr
  -> Maybe { curVar :: String, preStmts :: Array GoExpr, loopIdx :: Int, loopBody :: Array GoExpr, afterLoop :: Array GoExpr }
findCurLoopAtHead xsVar stmts = do
  -- Statement 0: `curVar := xsVar`
  curVar <- case Array.index stmts 0 of
    Just (GoAssign c (GoVar v)) | v == xsVar -> Just c
    _ -> Nothing
  let
    startIdx = case Array.index stmts 1 of
      Just (GoMutate "_" (GoVar c)) | c == curVar -> 2
      Just (GoRaw r) | String.trim r.text == ("_ = " <> curVar) -> 2
      _ -> 1
    expectedHeader = "; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1"
    scan i preAcc = case Array.index stmts i of
      Nothing -> Nothing
      Just (GoForRange h loopBody) | String.trim h == expectedHeader ->
        -- Check loopBody uses curVar ONLY as `curVar.V0` (never escaping, never mutated, never curVar.V1).
        if isReadOnlyCurHeadOnly curVar loopBody && not (exprsMentionVar xsVar loopBody) then
          Just { curVar, preStmts: preAcc, loopIdx: i, loopBody, afterLoop: Array.drop (i + 1) stmts }
        else Nothing
      Just s ->
        -- Pre-loop statements must not reference xsVar or curVar, and must be small/pure setup (<= 8 stmts).
        if i - startIdx >= 8 || exprMentionsVar xsVar s || exprMentionsVar curVar s then Nothing
        else scan (i + 1) (Array.snoc preAcc s)
  scan startIdx []

-- Verify `curVar` is ONLY accessed as `GoSelector (GoVar curVar) "V0"` inside `stmts`.
isReadOnlyCurHeadOnly :: String -> Array GoExpr -> Boolean
isReadOnlyCurHeadOnly curVar = goStmts
  where
  goStmts xs = Array.all go xs
  go = case _ of
    GoSelector (GoVar v) "V0" | v == curVar -> true
    GoVar v -> v /= curVar
    GoRaw c -> not (mentionsIdent curVar c.text)
    GoAssign v e -> v /= curVar && go e
    GoMutate v e -> v /= curVar && go e
    GoBlock xs -> goStmts xs
    GoReturn e -> go e
    GoCall f args -> go f && goStmts args
    GoBinOp _ l r -> go l && go r
    GoPrefixOp _ e -> go e
    GoSelector e _ -> go e
    GoIndex e i -> go e && go i
    GoTypeAssertion e _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoConstructor _ _ _ args -> goStmts args
    GoConstructorDict _ args -> goStmts args
    GoConstructorAccess e _ _ _ _ -> go e
    GoStructValue _ _ args -> goStmts args
    GoRecordDict _ ps -> Array.all (go <<< snd) ps
    GoRecordUpdateDict e ps -> go e && Array.all (go <<< snd) ps
    GoRecordUpdateStatic e _ i1 i2 -> go e && Array.all (go <<< snd) i1 && Array.all (go <<< snd) i2
    GoRecordUpdateNative _ e ps -> go e && Array.all (go <<< snd) ps
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoIIFE v rhs body -> v /= curVar && go rhs && go body
    GoLetRec bs body -> Array.all (\(Tuple k v) -> k /= curVar && go v) bs && go body
    GoBranch bs def -> Array.all (\(Tuple c t) -> go c && go t) bs && go def
    GoIfElse c y n -> go c && goStmts y && goStmts n
    GoFor _ xs -> goStmts xs
    GoForRange h xs -> not (mentionsIdent curVar h) && goStmts xs
    GoFuncBlock ps xs _ -> not (Array.any (\(Tuple p _) -> p == curVar) ps) && goStmts xs
    GoFuncLit ps xs ret _ -> not (Array.any (\(Tuple p _) -> p == curVar) ps) && goStmts xs && go ret
    _ -> true

-- Replace every `GoSelector (GoVar curVar) "V0"` with `replacement`.
replaceCurHead :: String -> GoExpr -> Array GoExpr -> Array GoExpr
replaceCurHead curVar replacement = goStmts
  where
  goStmts xs = map go xs
  go = case _ of
    GoSelector (GoVar v) "V0" | v == curVar -> replacement
    GoBlock xs -> GoBlock (goStmts xs)
    GoReturn e -> GoReturn (go e)
    GoAssign v e -> GoAssign v (go e)
    GoMutate v e -> GoMutate v (go e)
    GoCall f args -> GoCall (go f) (goStmts args)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoSelector e f -> GoSelector (go e) f
    GoIndex e i -> GoIndex (go e) (go i)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoBoxStructPointer t e -> GoBoxStructPointer t (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoConstructor t s ts args -> GoConstructor t s ts (goStmts args)
    GoConstructorDict t args -> GoConstructorDict t (goStmts args)
    GoConstructorAccess e s ts i b -> GoConstructorAccess (go e) s ts i b
    GoStructValue n ts args -> GoStructValue n ts (goStmts args)
    GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordUpdateDict e ps -> GoRecordUpdateDict (go e) (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordUpdateStatic e n i1 i2 -> GoRecordUpdateStatic (go e) n (map (\(Tuple i v) -> Tuple i (go v)) i1) (map (\(Tuple k v) -> Tuple k (go v)) i2)
    GoRecordUpdateNative ty e ps -> GoRecordUpdateNative ty (go e) (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordAccess e f -> GoRecordAccess (go e) f
    GoStructAccess e f -> GoStructAccess (go e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (go e) f
    GoRecordAccessStatic e i n -> GoRecordAccessStatic (go e) i n
    GoIIFE v rhs body -> GoIIFE v (go rhs) (go body)
    GoLetRec bs body -> GoLetRec (map (\(Tuple k v) -> Tuple k (go v)) bs) (go body)
    GoBranch bs def -> GoBranch (map (\(Tuple c t) -> Tuple (go c) (go t)) bs) (go def)
    GoIfElse c y n -> GoIfElse (go c) (goStmts y) (goStmts n)
    GoFor l xs -> GoFor l (goStmts xs)
    GoForRange h xs -> GoForRange h (goStmts xs)
    GoFuncBlock ps xs ret -> GoFuncBlock ps (goStmts xs) ret
    GoFuncLit ps xs ret ty -> GoFuncLit ps (goStmts xs) (go ret) ty
    other -> other

type PreSizedBuf =
  { bufVar :: String
  , sliceTyExpr :: GoExpr
  , sliceTyStr :: String
  , origCap :: GoExpr
  }

matchTempSliceMake :: GoExpr -> Maybe PreSizedBuf
matchTempSliceMake = case _ of
  GoAssign bufVar (GoCall (GoVar "make") [ sliceTyExpr@(GoRaw sliceTy), GoInt 0, origCap ])
    | isJust (extractIntLit origCap) && String.indexOf (Pattern "[]") (String.trim sliceTy.text) == Just 0 ->
        Just { bufVar, sliceTyExpr, sliceTyStr: String.trim sliceTy.text, origCap }
  _ -> Nothing

buildFusedSection :: MatchedProducer -> String -> Array GoExpr -> Array GoExpr -> Maybe (Array GoExpr)
buildFusedSection mp curVar preStmts loopBody =
  let
    prod = mp.producer
    pfx = "__lp_" <> curVar
    startVar = pfx <> "_start"
    stopVar = pfx <> "_stop"
    kVar = pfx <> "_k"
    cntVar = pfx <> "_cnt"
    capVar = pfx <> "_cap"
    firstVar = pfx <> "_first"
    stepsVar = pfx <> "_steps"

    extraBindings = Array.mapWithIndex
      (\i (Tuple paramIdx argExpr) ->
        let vName = pfx <> "_e" <> show i
        in { paramIdx, vName, stmt: GoAssign vName argExpr })
      mp.extraArgs

    extraSub = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple paramIdx localName) ->
        map (\b -> Tuple localName (GoVar b.vName)) (Array.find (\b -> b.paramIdx == paramIdx) extraBindings))
      prod.extraVars

    instStopExpr = substExpr extraSub prod.stopExpr
    elemSub = Map.insert prod.kVar (GoVar kVar) extraSub
    instElemExpr = substExpr elemSub prod.elemExpr

    -- Partition preStmts into:
    -- 1. Any `buf := make([]T, 0, constCap)` -> hoist `var buf []T`, size dynamically in fast branch, origCap in slow branch.
    -- 2. All other preStmts -> stay before the `if`.
    partitioned = foldl
      (\acc s -> case matchTempSliceMake s of
        Just b -> acc
          { hoisted = Array.snoc acc.hoisted (rawGo ("var " <> b.bufVar <> " " <> b.sliceTyStr))
          , fastInits = Array.snoc acc.fastInits b
          , slowInits = Array.snoc acc.slowInits (GoMutate b.bufVar (GoCall (GoVar "make") [ b.sliceTyExpr, GoInt 0, b.origCap ]))
          }
        Nothing -> acc { hoisted = Array.snoc acc.hoisted s })
      { hoisted: [], fastInits: [], slowInits: [] }
      preStmts

    hasPreSized = not (Array.null partitioned.fastInits)
    fastBufSetup =
      if not hasPreSized then []
      else
        [ rawGo (capVar <> " := int(" <> cntVar <> ")")
        , rawGo ("if " <> capVar <> " > 65536 { " <> capVar <> " = 65536 }")
        , rawGo ("if " <> capVar <> " < 0 { " <> capVar <> " = 0 }")
        ] <> map (\b -> GoMutate b.bufVar (GoCall (GoVar "make") [ b.sliceTyExpr, GoInt 0, GoVar capVar ])) partitioned.fastInits

    fastBody = replaceCurHead curVar instElemExpr loopBody

    stepStr = show prod.step
    step64 = "int64(" <> stepStr <> ")"
    minI32 = "int64(-2147483648)"
    maxI32 = "int64(2147483647)"
    inI32 v = "(" <> v <> " >= " <> minI32 <> " && " <> v <> " <= " <> maxI32 <> ")"

    -- Exact int32 non-wraparound runtime guard + fast-path loop & trip count.
    fastSpec =
      if not prod.isUp then
        -- Countdown: k_next = k - step
        case prod.cmpOp of
          CmpEq ->
            -- step == 1 guaranteed by analysis.
            -- When start >= stop (and both int32): pushed start, start-1, ..., stop+1.
            -- Head-to-tail order: k = stop+1, stop+2, ..., start (count = start - stop).
            { guardCond: rawGo (startVar <> " >= " <> stopVar <> " && " <> inI32 startVar <> " && " <> inI32 stopVar)
            , fastStmts:
                (if hasPreSized then [ rawGo (cntVar <> " := " <> startVar <> " - " <> stopVar) ] else [])
                  <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> stopVar <> " + 1; " <> kVar <> " <= " <> startVar <> "; " <> kVar <> "++") fastBody ]
            }
          CmpLe ->
            -- Exit when k <= stop. Guard ensures stop - step doesn't underflow int32.
            -- If start <= stop -> 0 iterations; else first = start - ((start - stop - 1)/step)*step.
            { guardCond: rawGo (inI32 startVar <> " && " <> stopVar <> " >= " <> minI32 <> "+" <> step64 <> " && " <> stopVar <> " <= " <> maxI32)
            , fastStmts:
                [ rawGo ("var " <> cntVar <> " int64")
                , rawGo ("var " <> firstVar <> " int64")
                , GoIfElse (rawGo (startVar <> " > " <> stopVar))
                    [ rawGo (stepsVar <> " := (" <> startVar <> " - " <> stopVar <> " - 1) / " <> step64)
                    , rawGo (firstVar <> " = " <> startVar <> " - " <> stepsVar <> "*" <> step64)
                    , rawGo (cntVar <> " = " <> stepsVar <> " + 1")
                    ]
                    [ rawGo (firstVar <> " = " <> startVar <> " + 1") ]
                , rawGo ("_ = " <> cntVar)
                ] <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> firstVar <> "; " <> kVar <> " <= " <> startVar <> "; " <> kVar <> " += " <> step64) fastBody ]
            }
          CmpLt ->
            -- Exit when k < stop. If start < stop -> 0 iterations; else first = start - ((start - stop)/step)*step.
            { guardCond: rawGo (inI32 startVar <> " && " <> stopVar <> " >= " <> minI32 <> "+" <> step64 <> " && " <> stopVar <> " <= " <> maxI32)
            , fastStmts:
                [ rawGo ("var " <> cntVar <> " int64")
                , rawGo ("var " <> firstVar <> " int64")
                , GoIfElse (rawGo (startVar <> " >= " <> stopVar))
                    [ rawGo (stepsVar <> " := (" <> startVar <> " - " <> stopVar <> ") / " <> step64)
                    , rawGo (firstVar <> " = " <> startVar <> " - " <> stepsVar <> "*" <> step64)
                    , rawGo (cntVar <> " = " <> stepsVar <> " + 1")
                    ]
                    [ rawGo (firstVar <> " = " <> startVar <> " + 1") ]
                , rawGo ("_ = " <> cntVar)
                ] <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> firstVar <> "; " <> kVar <> " <= " <> startVar <> "; " <> kVar <> " += " <> step64) fastBody ]
            }
          _ ->
            { guardCond: GoVar "false", fastStmts: [] }
      else
        -- Countup: k_next = k + step
        case prod.cmpOp of
          CmpEq ->
            -- step == 1. When start <= stop: pushed start, start+1, ..., stop-1.
            -- Head-to-tail order: k = stop-1, stop-2, ..., start (count = stop - start).
            { guardCond: rawGo (startVar <> " <= " <> stopVar <> " && " <> inI32 startVar <> " && " <> inI32 stopVar)
            , fastStmts:
                (if hasPreSized then [ rawGo (cntVar <> " := " <> stopVar <> " - " <> startVar) ] else [])
                  <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> stopVar <> " - 1; " <> kVar <> " >= " <> startVar <> "; " <> kVar <> "--") fastBody ]
            }
          CmpGe ->
            -- Exit when k >= stop. If start >= stop -> 0 iterations; else first = start + ((stop - start - 1)/step)*step.
            { guardCond: rawGo (inI32 startVar <> " && " <> stopVar <> " >= " <> minI32 <> " && " <> stopVar <> " <= " <> maxI32 <> "-" <> step64)
            , fastStmts:
                [ rawGo ("var " <> cntVar <> " int64")
                , rawGo ("var " <> firstVar <> " int64")
                , GoIfElse (rawGo (startVar <> " < " <> stopVar))
                    [ rawGo (stepsVar <> " := (" <> stopVar <> " - " <> startVar <> " - 1) / " <> step64)
                    , rawGo (firstVar <> " = " <> startVar <> " + " <> stepsVar <> "*" <> step64)
                    , rawGo (cntVar <> " = " <> stepsVar <> " + 1")
                    ]
                    [ rawGo (firstVar <> " = " <> startVar <> " - 1") ]
                , rawGo ("_ = " <> cntVar)
                ] <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> firstVar <> "; " <> kVar <> " >= " <> startVar <> "; " <> kVar <> " -= " <> step64) fastBody ]
            }
          CmpGt ->
            -- Exit when k > stop. If start > stop -> 0 iterations; else first = start + ((stop - start)/step)*step.
            { guardCond: rawGo (inI32 startVar <> " && " <> stopVar <> " >= " <> minI32 <> " && " <> stopVar <> " <= " <> maxI32 <> "-" <> step64)
            , fastStmts:
                [ rawGo ("var " <> cntVar <> " int64")
                , rawGo ("var " <> firstVar <> " int64")
                , GoIfElse (rawGo (startVar <> " <= " <> stopVar))
                    [ rawGo (stepsVar <> " := (" <> stopVar <> " - " <> startVar <> ") / " <> step64)
                    , rawGo (firstVar <> " = " <> startVar <> " + " <> stepsVar <> "*" <> step64)
                    , rawGo (cntVar <> " = " <> stepsVar <> " + 1")
                    ]
                    [ rawGo (firstVar <> " = " <> startVar <> " - 1") ]
                , rawGo ("_ = " <> cntVar)
                ] <> fastBufSetup
                  <> [ GoForRange (kVar <> " := " <> firstVar <> "; " <> kVar <> " >= " <> startVar <> "; " <> kVar <> " -= " <> step64) fastBody ]
            }
          _ ->
            { guardCond: GoVar "false", fastStmts: [] }

    -- Fallback: invoke the original producer directly with captured arguments & run original loop.
    fallbackCallArgs = Array.mapMaybe
      (\idx ->
        if idx == prod.kIdx then Just (GoVar startVar)
        else if idx == prod.accIdx then Just (rawGo ("(*" <> prod.consFullPath <> ")(nil)"))
        else map (\b -> GoVar b.vName) (Array.find (\b -> b.paramIdx == idx) extraBindings))
      (Array.range 0 (prod.arity - 1))

    slowStmts =
      [ GoAssign curVar (GoCall (GoRef (SymbolReference prod.sym)) fallbackCallArgs)
      , GoMutate "_" (GoVar curVar)
      ] <> partitioned.slowInits
        <> [ GoForRange ("; " <> curVar <> " != nil; " <> curVar <> " = " <> curVar <> ".V1") loopBody ]

    setupStmts =
      [ GoAssign startVar mp.startExpr ]
        <> map _.stmt extraBindings
        <> [ GoAssign stopVar instStopExpr ]
        <> partitioned.hoisted
  in
    if Array.length fallbackCallArgs /= prod.arity then Nothing
    else Just (setupStmts <> [ GoIfElse fastSpec.guardCond fastSpec.fastStmts slowStmts ])

-- ============================================================================
-- 4. AST substitution & variable-reference utilities
-- ============================================================================

substExpr :: Map String GoExpr -> GoExpr -> GoExpr
substExpr sub = go
  where
  go = case _ of
    GoVar v -> fromMaybe (GoVar v) (Map.lookup v sub)
    GoCall f args -> GoCall (go f) (map go args)
    GoBinOp op l r -> GoBinOp op (go l) (go r)
    GoPrefixOp op e -> GoPrefixOp op (go e)
    GoSelector e f -> GoSelector (go e) f
    GoIndex e i -> GoIndex (go e) (go i)
    GoTypeAssertion e ty -> GoTypeAssertion (go e) ty
    GoBoxStructPointer t e -> GoBoxStructPointer t (go e)
    GoBoxIntArray e -> GoBoxIntArray (go e)
    GoUnboxIntArray e -> GoUnboxIntArray (go e)
    GoFreshFilterArray e -> GoFreshFilterArray (go e)
    GoConstructor t s ts args -> GoConstructor t s ts (map go args)
    GoConstructorDict t args -> GoConstructorDict t (map go args)
    GoConstructorAccess e s ts i b -> GoConstructorAccess (go e) s ts i b
    GoStructValue n ts args -> GoStructValue n ts (map go args)
    GoRecordDict ty ps -> GoRecordDict ty (map (\(Tuple k v) -> Tuple k (go v)) ps)
    GoRecordAccess e f -> GoRecordAccess (go e) f
    GoStructAccess e f -> GoStructAccess (go e) f
    GoRecordFieldAccess e f -> GoRecordFieldAccess (go e) f
    GoRecordAccessStatic e i n -> GoRecordAccessStatic (go e) i n
    other -> other

exprsMentionVar :: String -> Array GoExpr -> Boolean
exprsMentionVar target = Array.any (exprMentionsVar target)

exprMentionsVar :: String -> GoExpr -> Boolean
exprMentionsVar target e = countVarRefs target e > 0

countVarRefs :: String -> GoExpr -> Int
countVarRefs target = go
  where
  sumArr xs = foldl (\a x -> a + go x) 0 xs
  go = case _ of
    GoVar v -> if v == target then 1 else 0
    GoRaw c -> if mentionsIdent target c.text then 1 else 0
    GoBlock xs -> sumArr xs
    GoReturn e -> go e
    GoAssign v e -> (if v == target then 1 else 0) + go e
    GoMutate v e -> (if v == target then 1 else 0) + go e
    GoCall f args -> go f + sumArr args
    GoBinOp _ l r -> go l + go r
    GoPrefixOp _ e -> go e
    GoSelector e _ -> go e
    GoIndex e i -> go e + go i
    GoTypeAssertion e _ -> go e
    GoBoxStructPointer _ e -> go e
    GoBoxIntArray e -> go e
    GoUnboxIntArray e -> go e
    GoFreshFilterArray e -> go e
    GoConstructor _ _ _ args -> sumArr args
    GoConstructorDict _ args -> sumArr args
    GoConstructorAccess e _ _ _ _ -> go e
    GoStructValue _ _ args -> sumArr args
    GoRecordDict _ ps -> foldl (\a (Tuple _ v) -> a + go v) 0 ps
    GoRecordUpdateDict e ps -> go e + foldl (\a (Tuple _ v) -> a + go v) 0 ps
    GoRecordUpdateStatic e _ i1 i2 -> go e + foldl (\a (Tuple _ v) -> a + go v) 0 i1 + foldl (\a (Tuple _ v) -> a + go v) 0 i2
    GoRecordUpdateNative _ e ps -> go e + foldl (\a (Tuple _ v) -> a + go v) 0 ps
    GoRecordAccess e _ -> go e
    GoStructAccess e _ -> go e
    GoRecordFieldAccess e _ -> go e
    GoRecordAccessStatic e _ _ -> go e
    GoIIFE v rhs body -> (if v == target then 1 else 0) + go rhs + go body
    GoLetRec bs body -> foldl (\a (Tuple k v) -> a + (if k == target then 1 else 0) + go v) 0 bs + go body
    GoBranch bs def -> foldl (\a (Tuple c t) -> a + go c + go t) 0 bs + go def
    GoIfElse c y n -> go c + sumArr y + sumArr n
    GoFor _ xs -> sumArr xs
    GoForRange h xs -> (if mentionsIdent target h then 1 else 0) + sumArr xs
    GoFuncBlock ps xs _ ->
      if Array.any (\(Tuple p _) -> p == target) ps then 0 else sumArr xs
    GoFuncLit ps xs ret _ ->
      if Array.any (\(Tuple p _) -> p == target) ps then 0 else sumArr xs + go ret
    _ -> 0

mentionsIdent :: String -> String -> Boolean
mentionsIdent ident text =
  let
    n = String.length ident
    total = String.length text
    checkAt pos =
      case String.indexOf' (Pattern ident) pos text of
        Nothing -> false
        Just i ->
          let
            leftOk = i == 0 || not (isIdentByte (String.take 1 (String.drop (i - 1) text)))
            rightOk = i + n >= total || not (isIdentByte (String.take 1 (String.drop (i + n) text)))
          in
            if leftOk && rightOk then true
            else checkAt (i + 1)
  in
    if n == 0 then false else checkAt 0

isIdentByte :: String -> Boolean
isIdentByte ch =
  (ch >= "a" && ch <= "z")
    || (ch >= "A" && ch <= "Z")
    || (ch >= "0" && ch <= "9")
    || ch == "_"
