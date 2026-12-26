module Gopurs.Codegen.ControlExprs
  ( failure
  , branch
  , branchWith
  , emitStmtBranchRuns
  , booleanAnd
  , booleanOr
  , freeLocals
  ) where

import Prelude
import Data.Array as Array
import Data.Array.NonEmpty (NonEmptyArray, toArray)
import Data.Foldable (any, foldMap, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isNothing)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), snd)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Codegen.ExprAnalysis (getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, StmtTree(..), flattenStmts, isDeferredCellName)
import Gopurs.Ast.GoAst (rawGo, GoDecl(..), GoExpr(..), GoType(..), goTypeToStr)
import Gopurs.Ast.GoConversions (coerceGoExpr, unboxGoExpr)
import Gopurs.Ast.GoSymbol (GoReference(..), generated)
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Ast.Printer (printGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.CoreFn as CoreFn
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendSyntax(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

failure :: ExprContext -> Int -> TcoExpr -> String -> ExprResult
failure { metadata, modNameStr, mbExpectedExprType, mbExpectedGoType } nextId tcoExpr msg =
  let
    expectedGoType = fromMaybe inferredGoType mbExpectedGoType
    inferredGoType = goTypeOf metadata modNameStr
      ( case getExprType tcoExpr of
          Any -> fromMaybe Any mbExpectedExprType
          ty -> ty
      )
    expectedGoTypeStr = goTypeToStr expectedGoType
  in
    { stmts: StmtEmpty, expr: rawGo ("gopurs_runtime.Fail[" <> expectedGoTypeStr <> "](" <> printGoExpr (GoString msg) <> ")"), exprType: expectedGoType, nextId }

branch :: TranslateExpr -> ExprContext -> Int -> NonEmptyArray (Pair TcoExpr) -> TcoExpr -> ExprResult
branch translate = branchWith translate translate

-- Conditions always use the ordinary translator. A consumer which is already
-- executing the selected result may supply a distinct translator for bodies.
branchWith :: TranslateExpr -> TranslateExpr -> ExprContext -> Int -> NonEmptyArray (Pair TcoExpr) -> TcoExpr -> ExprResult
branchWith translate translateBody context@{ codegenStateRef, depth, modNameStr, mbExpectedGoType, options: { isTail } } nextId branches def =
  let
    computedBranches = foldl
      ( \acc (Pair condExpr bodyExpr) ->
          let
            effectiveBody = fromMaybe bodyExpr (reuseIdentityCtor condExpr bodyExpr)
            resCond = translate (context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) acc.nextId condExpr
            resBody = translateBody (context { depth = (depth + 1), tcoIdent = Nothing, options = { isTail, inEffectBlock: false } }) resCond.nextId effectiveBody
          in
            { nextId: resBody.nextId, results: acc.results <> [ { cond: resCond, body: resBody } ] }
      )
      { nextId, results: [] }
      (toArray branches)

    isFailNode = case unwrapTcoExpr def of
      Fail _ -> true
      _ -> false

    branchResults = map (\r -> { expr: r.body.expr, exprType: r.body.exprType }) computedBranches.results

    inferGoType mbDefResult =
      let
        allResults = (case mbDefResult of
          Just defRes | not isFailNode -> [ defRes ]
          _ -> []) <> branchResults
        allTypes = map _.exprType allResults
        hasTypeValue = Array.any
          ( \t -> case t of
              TypeValue -> true
              _ -> false
          )
          allTypes
      in
        if hasTypeValue then TypeValue
        else
          let
            nubbed = Array.nub (map goTypeToStr allTypes)
          in
            if Array.length nubbed == 1 then fromMaybe TypeValue (Array.head allTypes)
            else fromMaybe TypeValue (joinStructValues allResults)

    -- Resolve cold-branch outlining eligibility BEFORE translating `def` so
    -- nested if/else chains translate each fallback at most once (O(N)) rather
    -- than translating both `resDef` and `outlineColdBranch` at every level (O(2^N)).
    outlineResolved = case toArray branches of
      [ Pair _ fastBody ]
        | not isFailNode
        , isNothing context.tcoIdent
        , Array.null context.loopCtx
        , Array.null context.recVars
        , hasHeavyFallback def
        , not (hasHeavyFallback fastBody)
        , not (isTrivialStatePassThrough fastBody)
        , not (hasMutableEffectOp def) ->
            resolveColdBranchLocals context def
      _ -> Nothing

    defOutcome = case outlineResolved of
      Just resolved ->
        let
          cold = translateColdBranch translateBody context def resolved
          -- The consumer fixes the join representation when its ABI is known.
          -- Generic branches adapt at their exit; native branches then avoid a
          -- structural box/unbox round trip through the shared result slot.
          resolvedGoType = fromMaybe (inferGoType (Just { expr: cold.result.expr, exprType: cold.result.exprType })) mbExpectedGoType
        in
          if isConcreteGoType resolvedGoType then
            let
              callExpr = emitColdBranchDecl context cold.params cold.args cold.result resolvedGoType
            in
              { expectedGoType: resolvedGoType
              , defNextId: computedBranches.nextId
              , outlined: Just callExpr
              , inlineDef: Nothing
              }
          else
            let
              resDef = translateBody (context { depth = (depth + 1), tcoIdent = Nothing, options = { isTail, inEffectBlock: false } }) computedBranches.nextId def
            in
              { expectedGoType: resolvedGoType
              , defNextId: resDef.nextId
              , outlined: Nothing
              , inlineDef: Just resDef
              }
      Nothing ->
        let
          resDef = translateBody (context { depth = (depth + 1), tcoIdent = Nothing, options = { isTail, inEffectBlock: false } }) computedBranches.nextId def
          resolvedGoType = fromMaybe (inferGoType (Just { expr: resDef.expr, exprType: resDef.exprType })) mbExpectedGoType
        in
          { expectedGoType: resolvedGoType
          , defNextId: resDef.nextId
          , outlined: Nothing
          , inlineDef: Just resDef
          }

    expectedGoType = defOutcome.expectedGoType
    defNextId = defOutcome.defNextId

    tmpVar = "__t" <> show defNextId
    declTmp = StmtLeaf (rawGo ("var " <> tmpVar <> " " <> goTypeToStr expectedGoType))
    labelName = "end_branch_" <> show defNextId

    endsWithContinue stmts = case Array.last stmts of
      Just (GoContinue _) -> true
      _ -> false

    armStmts withGoto body =
      let
        flat = flattenStmts body.stmts
      in
        if endsWithContinue flat then flat
        else flat
          <> [ GoMutate tmpVar (coerceGoExpr codegenStateRef modNameStr body.expr body.exprType expectedGoType) ]
          <> if withGoto then [ rawGo ("goto " <> labelName) ] else []

    emitSingleArm r =
      let
        goIf = GoIfElse (unboxGoExpr codegenStateRef modNameStr r.cond.expr r.cond.exprType TypeBool) (armStmts true r.body) []
      in
        StmtLeaf (rawGo "{") <> r.cond.stmts <> StmtLeaf goIf <> StmtLeaf (rawGo "}")

    buildIfs = emitBranchRuns emitSingleArm armStmts tmpVar labelName defNextId computedBranches.results

    usedGoto = Array.any (\r -> not (endsWithContinue (flattenStmts r.body.stmts))) computedBranches.results
    endLabelStmt = if usedGoto then StmtLeaf (rawGo (labelName <> ":")) else StmtEmpty

    defEndsWithContinue = case defOutcome.inlineDef of
      Just resDef -> endsWithContinue (flattenStmts resDef.stmts)
      Nothing -> false

    defStmts = case defOutcome.outlined of
      Just callExpr ->
        StmtLeaf (GoMutate tmpVar callExpr)
      Nothing -> case defOutcome.inlineDef of
        Just resDef ->
          if defEndsWithContinue then
            StmtLeaf (rawGo "{") <> resDef.stmts <> StmtLeaf (rawGo "}")
          else
            StmtLeaf (rawGo "{") <> resDef.stmts <> StmtLeaf (GoMutate tmpVar (coerceGoExpr codegenStateRef modNameStr resDef.expr resDef.exprType expectedGoType)) <> StmtLeaf (rawGo "}")
        Nothing -> StmtEmpty

    complementaryPair =
      if not isFailNode then Nothing
      else case computedBranches.results of
        [ b1, b2 ] -> case b2.cond.stmts of
          StmtEmpty ->
            let
              c1 = unboxGoExpr codegenStateRef modNameStr b1.cond.expr b1.cond.exprType TypeBool
              c2 = unboxGoExpr codegenStateRef modNameStr b2.cond.expr b2.cond.exprType TypeBool
            in
              if areComplementaryConds c1 c2 then
                let
                  s1 = armStmts false b1.body
                  s2 = armStmts false b2.body
                  allCont = endsWithContinue s1 && endsWithContinue s2
                  keepTmp = if allCont then StmtLeaf (rawGo ("_ = " <> tmpVar)) else StmtEmpty
                in
                  Just
                    { stmts: declTmp <> keepTmp <> b1.cond.stmts <> StmtLeaf (GoIfElse c1 s1 s2)
                    , expr: GoVar tmpVar
                    , exprType: expectedGoType
                    , nextId: defNextId + 1
                    }
              else Nothing
          _ -> Nothing
        _ -> Nothing
    trichotomyPair =
      if not isFailNode then Nothing
      else case toArray branches, computedBranches.results of
        [ Pair tc1 _, Pair tc2 _, Pair tc3 _ ], [ b1, b2, b3 ]
          | isTotalOrdCond tc1 && isTotalOrdCond tc2 && isTotalOrdCond tc3
          , isStmtEmpty b2.cond.stmts && isStmtEmpty b3.cond.stmts ->
              let
                c1 = unboxGoExpr codegenStateRef modNameStr b1.cond.expr b1.cond.exprType TypeBool
                c2 = unboxGoExpr codegenStateRef modNameStr b2.cond.expr b2.cond.exprType TypeBool
                c3 = unboxGoExpr codegenStateRef modNameStr b3.cond.expr b3.cond.exprType TypeBool
              in case matchOrdBinOp c1, matchOrdBinOp c2, matchOrdBinOp c3 of
                Just o1, Just o2, Just o3
                  | o1.lhs == o2.lhs && o1.lhs == o3.lhs
                  , o1.rhs == o2.rhs && o1.rhs == o3.rhs
                  , isPureSimpleCond o1.lhs && isPureSimpleCond o1.rhs ->
                      let
                        pairs3 = [ Tuple o1.op b1.body, Tuple o2.op b2.body, Tuple o3.op b3.body ]
                        findOp op = map snd (Array.find (\(Tuple k _) -> k == op) pairs3)
                      in case findOp "<", findOp "==", findOp ">" of
                        Just bodyLT, Just bodyEQ, Just bodyGT ->
                          let
                            sLT = flattenStmts bodyLT.stmts
                            sEQ = flattenStmts bodyEQ.stmts
                            sGT = flattenStmts bodyGT.stmts
                            sameLT_EQ = sLT == sEQ && bodyLT.expr == bodyEQ.expr && bodyLT.exprType == bodyEQ.exprType
                            sameEQ_GT = sEQ == sGT && bodyEQ.expr == bodyGT.expr && bodyEQ.exprType == bodyGT.exprType
                            pureScalarMinMax =
                              (expectedGoType == TypeInt64 || expectedGoType == TypeString)
                                && Array.null sLT && Array.null sEQ && Array.null sGT
                                && bodyLT.exprType == expectedGoType
                                && bodyEQ.exprType == expectedGoType
                                && bodyGT.exprType == expectedGoType
                          in
                            case if pureScalarMinMax then liftPureMinMaxWrapper o1.lhs o1.rhs bodyLT.expr bodyEQ.expr bodyGT.expr else Nothing of
                              Just liftedExpr ->
                                Just
                                  { stmts: b1.cond.stmts
                                  , expr: liftedExpr
                                  , exprType: expectedGoType
                                  , nextId: defNextId
                                  }
                              Nothing ->
                                if sameLT_EQ then
                                  let
                                    armYes = armStmts false bodyLT
                                    armNo = armStmts false bodyGT
                                    allCont = endsWithContinue armYes && endsWithContinue armNo
                                    keepTmp = if allCont then StmtLeaf (rawGo ("_ = " <> tmpVar)) else StmtEmpty
                                  in
                                    Just
                                      { stmts: declTmp <> keepTmp <> b1.cond.stmts <> StmtLeaf (GoIfElse (GoBinOp "<=" o1.lhs o1.rhs) armYes armNo)
                                      , expr: GoVar tmpVar
                                      , exprType: expectedGoType
                                      , nextId: defNextId + 1
                                      }
                                else if sameEQ_GT then
                                  let
                                    armYes = armStmts false bodyLT
                                    armNo = armStmts false bodyEQ
                                    allCont = endsWithContinue armYes && endsWithContinue armNo
                                    keepTmp = if allCont then StmtLeaf (rawGo ("_ = " <> tmpVar)) else StmtEmpty
                                  in
                                    Just
                                      { stmts: declTmp <> keepTmp <> b1.cond.stmts <> StmtLeaf (GoIfElse (GoBinOp "<" o1.lhs o1.rhs) armYes armNo)
                                      , expr: GoVar tmpVar
                                      , exprType: expectedGoType
                                      , nextId: defNextId + 1
                                      }
                                else
                                  let
                                    armLT = armStmts false bodyLT
                                    armEQ = armStmts false bodyEQ
                                    armGT = armStmts false bodyGT
                                    allCont = endsWithContinue armLT && endsWithContinue armEQ && endsWithContinue armGT
                                    keepTmp = if allCont then StmtLeaf (rawGo ("_ = " <> tmpVar)) else StmtEmpty
                                  in
                                    Just
                                      { stmts: declTmp <> keepTmp <> b1.cond.stmts <> StmtLeaf (GoIfElse (GoBinOp "<" o1.lhs o1.rhs) armLT [ GoIfElse (GoBinOp "==" o1.lhs o1.rhs) armEQ armGT ])
                                      , expr: GoVar tmpVar
                                      , exprType: expectedGoType
                                      , nextId: defNextId + 1
                                      }
                        _, _, _ -> Nothing
                _, _, _ -> Nothing
        _, _ -> Nothing
  in
    case complementaryPair of
      Just res -> res
      Nothing -> case trichotomyPair of
        Just res -> res
        Nothing ->
          let
            allCont = not usedGoto && defEndsWithContinue
            keepTmp = if allCont then StmtLeaf (rawGo ("_ = " <> tmpVar)) else StmtEmpty
          in
            { stmts: declTmp <> keepTmp <> buildIfs <> defStmts <> endLabelStmt, expr: GoVar tmpVar, exprType: expectedGoType, nextId: defNextId + 1 }

areComplementaryConds :: GoExpr -> GoExpr -> Boolean
areComplementaryConds c1 c2 = case c1, c2 of
  GoPrefixOp "!" a, b -> isPureSimpleCond a && a == b
  a, GoPrefixOp "!" b -> isPureSimpleCond a && a == b
  GoBinOp "==" a (GoRaw { text: "true" }), GoBinOp "==" b (GoRaw { text: "false" }) -> isPureSimpleCond a && a == b
  GoBinOp "==" a (GoRaw { text: "false" }), GoBinOp "==" b (GoRaw { text: "true" }) -> isPureSimpleCond a && a == b
  GoBinOp "!=" a (GoRaw { text: "true" }), b -> isPureSimpleCond a && a == b
  a, GoBinOp "!=" b (GoRaw { text: "true" }) -> isPureSimpleCond a && a == b
  GoBinOp "==" a (GoRaw { text: "false" }), b -> isPureSimpleCond a && a == b
  a, GoBinOp "==" b (GoRaw { text: "false" }) -> isPureSimpleCond a && a == b
  GoBinOp "==" a1 b1, GoBinOp "!=" a2 b2 -> isPureSimpleCond a1 && isPureSimpleCond b1 && a1 == a2 && b1 == b2
  GoBinOp "!=" a1 b1, GoBinOp "==" a2 b2 -> isPureSimpleCond a1 && isPureSimpleCond b1 && a1 == a2 && b1 == b2
  GoRaw r1, GoRaw r2 -> isComplementaryRaw r1.text r2.text
  _, _ -> false
  where
  isSimpleAtom s =
    String.length s > 0
      && not (String.contains (Pattern " ") s)
      && not (String.contains (Pattern "(") s)

  isComplementaryRaw t1 t2 =
    let
      negMatch a b =
        (a == "(!" <> b <> ")" || a == "!" <> b) && isSimpleAtom b
      nilCheck a =
        case String.stripPrefix (Pattern "(") a >>= String.stripSuffix (Pattern " == nil)") of
          Just x | isSimpleAtom x -> Just { var: x, eq: true }
          _ -> case String.stripPrefix (Pattern "(") a >>= String.stripSuffix (Pattern " != nil)") of
            Just x | isSimpleAtom x -> Just { var: x, eq: false }
            _ -> Nothing
    in
      negMatch t1 t2
        || negMatch t2 t1
        || case nilCheck t1, nilCheck t2 of
          Just a, Just b -> a.var == b.var && a.eq /= b.eq
          _, _ -> false

isPureSimpleCond :: GoExpr -> Boolean
isPureSimpleCond = case _ of
  GoVar _ -> true
  GoRef _ -> true
  GoInt _ -> true
  GoString _ -> true
  GoSelector e _ -> isPureSimpleCond e
  GoStructAccess e _ -> isPureSimpleCond e
  GoRecordAccess e _ -> isPureSimpleCond e
  GoRecordFieldAccess e _ -> isPureSimpleCond e
  GoConstructorAccess e _ _ _ _ -> isPureSimpleCond e
  GoRaw r -> not (String.contains (Pattern " ") r.text) && not (String.contains (Pattern "(") r.text)
  _ -> false

isStmtEmpty :: StmtTree -> Boolean
isStmtEmpty = case _ of
  StmtEmpty -> true
  _ -> false

matchOrdBinOp :: GoExpr -> Maybe { op :: String, lhs :: GoExpr, rhs :: GoExpr }
matchOrdBinOp = case _ of
  GoBinOp op lhs rhs | op == "<" || op == "==" || op == ">" -> Just { op, lhs, rhs }
  _ -> Nothing

-- Lift pure deterministic outer wrappers around a total-order min/max trichotomy:
-- e.g. `if a <= b { IntAdd(1, a) } else { IntAdd(1, b) }` -> `IntAdd(1, min(a, b))`,
-- enabling branchless CSEL/CMOV codegen on ARM64 and x86-64.
liftPureMinMaxWrapper :: GoExpr -> GoExpr -> GoExpr -> GoExpr -> GoExpr -> Maybe GoExpr
liftPureMinMaxWrapper a b eLT eEQ eGT
  | eLT == a && (eEQ == a || eEQ == b) && eGT == b =
      Just (GoCall (GoVar "min") [ a, b ])
  | eLT == b && (eEQ == a || eEQ == b) && eGT == a =
      Just (GoCall (GoVar "max") [ a, b ])
  | otherwise = case eLT, eEQ, eGT of
      GoCall fn1 [ x1, y1 ], GoCall fn2 [ x2, y2 ], GoCall fn3 [ x3, y3 ]
        | fn1 == fn2 && fn1 == fn3 && isPureBinWrapper fn1 ->
            if x1 == x2 && x1 == x3 && isPureWrapArg x1 then
              map (\m -> GoCall fn1 [ x1, m ]) (liftPureMinMaxWrapper a b y1 y2 y3)
            else if y1 == y2 && y1 == y3 && isPureWrapArg y1 then
              map (\m -> GoCall fn1 [ m, y1 ]) (liftPureMinMaxWrapper a b x1 x2 x3)
            else Nothing
      GoBinOp op1 x1 y1, GoBinOp op2 x2 y2, GoBinOp op3 x3 y3
        | op1 == op2 && op1 == op3 && (op1 == "+" || op1 == "-" || op1 == "|" || op1 == "&" || op1 == "^") ->
            if x1 == x2 && x1 == x3 && isPureWrapArg x1 then
              map (\m -> GoBinOp op1 x1 m) (liftPureMinMaxWrapper a b y1 y2 y3)
            else if y1 == y2 && y1 == y3 && isPureWrapArg y1 then
              map (\m -> GoBinOp op1 m y1) (liftPureMinMaxWrapper a b x1 x2 x3)
            else Nothing
      _, _, _ -> Nothing
  where
  isPureBinWrapper = case _ of
    GoSelector (GoVar "gopurs_runtime") fn ->
      fn == "IntAdd" || fn == "IntSub" || fn == "IntBitOr" || fn == "IntBitAnd" || fn == "IntBitXor"
    GoVar fn -> fn == "min" || fn == "max"
    _ -> false

  isPureWrapArg = case _ of
    GoInt _ -> true
    GoCall (GoVar "int64") [ GoInt _ ] -> true
    other -> isPureSimpleCond other

-- Verify that a branch condition tests a total-order comparison (NO Float64 NaN).
isTotalOrdCond :: TcoExpr -> Boolean
isTotalOrdCond expr = case unwrapTcoExpr expr of
  PrimOp (Op2 op _ _) -> case op of
    OpIntOrd _ -> true
    OpStringOrd _ -> true
    OpCharOrd _ -> true
    OpBooleanOrd _ -> true
    _ -> false
  PrimOp (Op1 (OpIsTag _) inner) -> case unwrapTcoExpr inner of
    App fn args -> case unwrapTcoExpr fn of
      Var (Qualified (Just (ModuleName "Data.Ord")) (Ident "compare")) ->
        case Array.head (toArray args) of
          Just dict -> case unwrapTcoExpr dict of
            Var (Qualified (Just (ModuleName "Data.Ord")) (Ident d)) ->
              d == "ordInt" || d == "ordString" || d == "ordChar" || d == "ordBoolean"
            _ -> false
          Nothing -> false
      Var (Qualified (Just (ModuleName "Data.Ord")) (Ident fnName)) ->
        fnName == "ordIntImpl" || fnName == "ordStringImpl" || fnName == "ordCharImpl" || fnName == "ordBooleanImpl"
      _ -> false
    _ -> false
  _ -> false

-- PureScript ADTs are immutable: inside a branch guarded by `OpIsTag C v`, any
-- reconstruction `C (v.0) (v.1) ... (v.k-1)` (at top-level or nested inside a
-- larger expression such as `mkSeq (deriv c r) (Star r)`) is observationally
-- identical to `v` and reuses it with zero allocation.
reuseIdentityCtor :: TcoExpr -> TcoExpr -> Maybe TcoExpr
reuseIdentityCtor condExpr bodyExpr = case unwrapTcoExpr condExpr of
  PrimOp (Op1 (OpIsTag ctorQual) scrut) -> case unwrapTcoExpr scrut of
    Local _ scrutLvl ->
      let rewritten = rewriteBody ctorQual scrut scrutLvl bodyExpr
      in Just rewritten
    _ -> Nothing
  _ -> Nothing
  where
  isSameCtorField ctorQual scrutLvl expectedIdx expr = case unwrapTcoExpr expr of
    Accessor base (GetCtorField fieldCtor _ _ _ _ fieldIdx)
      | fieldCtor == ctorQual && fieldIdx == expectedIdx -> case unwrapTcoExpr base of
          Local _ baseLvl -> baseLvl == scrutLvl
          _ -> false
    _ -> false

  isIdentityCtor ctorQual scrutLvl expr = case unwrapTcoExpr expr of
    CtorSaturated bodyCtor _ _ _ props ->
      bodyCtor == ctorQual
        && not (Array.null props)
        && Array.all (\(Tuple idx (Tuple _ fieldExpr)) -> isSameCtorField ctorQual scrutLvl idx fieldExpr) (Array.mapWithIndex Tuple props)
    _ -> false

  rewriteBody ctorQual scrut scrutLvl = go
    where
    go expr@(TcoExpr an syntax)
      | isIdentityCtor ctorQual scrutLvl expr = scrut
      | otherwise = case syntax of
          Let ident lvl val body ->
            TcoExpr an (Let ident lvl (go val) (if lvl == scrutLvl then body else go body))
          EffectBind ident lvl val body ->
            TcoExpr an (EffectBind ident lvl (go val) (if lvl == scrutLvl then body else go body))
          Abs params body ->
            if any (\p -> snd p == scrutLvl) params then expr
            else TcoExpr an (Abs params (go body))
          UncurriedAbs params body ->
            if any (\p -> snd p == scrutLvl) params then expr
            else TcoExpr an (UncurriedAbs params (go body))
          UncurriedEffectAbs params body ->
            if any (\p -> snd p == scrutLvl) params then expr
            else TcoExpr an (UncurriedEffectAbs params (go body))
          LetRec lvl bindings body ->
            if lvl == scrutLvl then expr
            else TcoExpr an (LetRec lvl (map (\(Tuple ident val) -> Tuple ident (go val)) bindings) (go body))
          _ -> TcoExpr an (map go syntax)

-- Detect contiguous runs of 3+ pure ADT tag checks on the same scrutinee (with
-- distinct tag hashes), including direct `v`, nested temp-bound `__t_tag_k`
-- expressions (e.g. `Impure (GetState | PutState | EmitVal)`), and guarded-and
-- matches (e.g. `Just (Halt | Push | Add | ...)` inside a `Maybe` branch), so
-- Go emits a jump table / binary search `switch` instead of a linear `if` chain.
data SwitchKey
  = DirectSwitch String
  | BoundSwitch String String -- typeStr, rhsStr
  | GuardedDirectSwitch GoExpr String
  | GuardedBoundSwitch GoExpr String String -- guard, typeStr, rhsStr

derive instance eqSwitchKey :: Eq SwitchKey

type ParsedSwitchArm a =
  { key :: SwitchKey
  , isEnum :: Boolean
  , hash :: String
  , body :: a
  }

emitBranchRuns
  :: ({ cond :: ExprResult, body :: ExprResult } -> StmtTree)
  -> (Boolean -> ExprResult -> Array GoExpr)
  -> String
  -> String
  -> Int
  -> Array { cond :: ExprResult, body :: ExprResult }
  -> StmtTree
emitBranchRuns emitSingle armStmts _tmpVar _labelName baseId results =
  foldl (\s e -> s <> e) StmtEmpty
    (emitGenericBranchRuns emitSingle (\b -> armStmts true b) (\stmts -> foldl (\s e -> s <> StmtLeaf e) StmtEmpty stmts) baseId results)

emitStmtBranchRuns
  :: ({ cond :: ExprResult, body :: Array GoExpr } -> Array GoExpr)
  -> Int
  -> Array { cond :: ExprResult, body :: Array GoExpr }
  -> Array GoExpr
emitStmtBranchRuns emitSingle baseId results =
  Array.concat (emitGenericBranchRuns emitSingle identity identity baseId results)

emitGenericBranchRuns
  :: forall a out
   . ({ cond :: ExprResult, body :: a } -> out)
  -> (a -> Array GoExpr)
  -> (Array GoExpr -> out)
  -> Int
  -> Array { cond :: ExprResult, body :: a }
  -> Array out
emitGenericBranchRuns emitSingle toArmStmts wrapSwitch baseId results =
  go 0 []
  where
  total = Array.length results

  go idx acc
    | idx >= total = acc
    | otherwise = case Array.index results idx of
        Nothing -> acc
        Just arm -> case parseSwitchArm arm of
          Nothing -> go (idx + 1) (Array.snoc acc (emitSingle arm))
          Just first ->
            let
              run = collectRun (idx + 1) first.key first.isEnum (Set.singleton first.hash) [ { hash: first.hash, body: first.body } ]
            in
              if Array.length run.arms >= 3 then
                go run.nextIdx (Array.snoc acc (wrapSwitch (emitSwitchGroup idx first.key first.isEnum run.arms)))
              else
                go (idx + 1) (Array.snoc acc (emitSingle arm))

  collectRun i key isEnum seen acc = case Array.index results i of
    Just nextArm -> case parseSwitchArm nextArm of
      Just p | p.key == key && p.isEnum == isEnum && not (Set.member p.hash seen) ->
        collectRun (i + 1) key isEnum (Set.insert p.hash seen) (Array.snoc acc { hash: p.hash, body: p.body })
      _ -> { arms: acc, nextIdx: i }
    Nothing -> { arms: acc, nextIdx: i }

  emitSwitchGroup runIdx key isEnum arms =
    let
      caseStmtsArr = Array.concatMap
        (\{ hash, body } ->
          Array.cons (rawGo ("case " <> hash <> ":")) (toArmStmts body)
        )
        arms
      swVar = "__t_sw_" <> show baseId <> "_" <> show runIdx
      mkSwitchStmts scrut =
        if isEnum then
          [ rawGo ("switch uint32(" <> scrut <> ") {") ] <> caseStmtsArr <> [ rawGo "}" ]
        else
          [ rawGo ("if " <> scrut <> ".Type == 9 {")
          , rawGo ("switch " <> scrut <> ".IntVal {")
          ] <> caseStmtsArr <>
          [ rawGo "} }" ]
    in
      case key of
        DirectSwitch scrut ->
          mkSwitchStmts scrut
        BoundSwitch tyStr rhs ->
          Array.cons (rawGo ("var " <> swVar <> " " <> tyStr <> " = " <> rhs)) (mkSwitchStmts swVar)
        GuardedDirectSwitch guard scrut ->
          [ GoIfElse guard (mkSwitchStmts scrut) [] ]
        GuardedBoundSwitch guard tyStr rhs ->
          [ GoIfElse guard (Array.cons (rawGo ("var " <> swVar <> " " <> tyStr <> " = " <> rhs)) (mkSwitchStmts swVar)) [] ]

parseSwitchArm :: forall a. { cond :: ExprResult, body :: a } -> Maybe (ParsedSwitchArm a)
parseSwitchArm { cond, body } =
  let
    stmts = flattenStmts cond.stmts
  in
    case stmts, cond.expr of
      -- Case 1: direct tag check on a local variable (`(v.Type == 9 && v.IntVal == H)`, `(uint32(v) == H)`, or flat sum `(v.Vk == uint32(H))`)
      [], tagExpr | Just parsed <- parseTagTestExpr tagExpr ->
        Just { key: DirectSwitch parsed.var, isEnum: parsed.isEnum, hash: parsed.hash, body }

      -- Case 1b: direct guarded `guard && <tagTest>`
      [], GoBinOp "&&" guard tagExpr
        | isPureGuardExpr guard
        , Just parsed <- parseTagTestExpr tagExpr ->
            Just { key: GuardedDirectSwitch guard parsed.var, isEnum: parsed.isEnum, hash: parsed.hash, body }

      -- Case 2: bound temp tag check (`var __t_tag_k T = rhs; _ = __t_tag_k` + tag test on `__t_tag_k`)
      _, GoRaw { text } -> do
        parsed <- parseTagTestText text
        bound <- matchTempTagDecl parsed.var stmts
        Just { key: BoundSwitch bound.tyStr bound.rhs, isEnum: parsed.isEnum, hash: parsed.hash, body }

      -- Case 3: guarded-and via booleanAnd (`var __t_and_k bool = false; if guard { var __t_tag_k T = rhs; _ = __t_tag_k; __t_and_k = <tagTest> }` + `__t_and_k`)
      [ GoRaw declAnd, GoIfElse guard inner [] ], GoVar andVar
        | isPureGuardExpr guard
        , String.trim declAnd.text == ("var " <> andVar <> " bool = false") ->
            case Array.unsnoc inner of
              Just { init: innerPrefix, last: GoMutate lhs tagExpr }
                | lhs == andVar
                , Just parsed <- parseTagTestExpr tagExpr ->
                    if Array.null innerPrefix then
                      Just { key: GuardedDirectSwitch guard parsed.var, isEnum: parsed.isEnum, hash: parsed.hash, body }
                    else do
                      bound <- matchTempTagDecl parsed.var innerPrefix
                      Just { key: GuardedBoundSwitch guard bound.tyStr bound.rhs, isEnum: parsed.isEnum, hash: parsed.hash, body }
              _ -> Nothing

      _, _ -> Nothing

parseTagTestExpr :: GoExpr -> Maybe { var :: String, hash :: String, isEnum :: Boolean }
parseTagTestExpr = case _ of
  GoRaw { text } -> parseTagTestText text
  GoBinOp "==" (GoSelector target field) (GoRaw { text })
    | isPureSelectorPath target
    , Just hash <- String.stripPrefix (Pattern "uint32(") text >>= String.stripSuffix (Pattern ")")
    , not (String.contains (Pattern " ") hash) ->
        Just { var: printGoExpr (GoSelector target field), hash, isEnum: true }
  _ -> Nothing
  where
  isPureSelectorPath = case _ of
    GoVar _ -> true
    GoSelector inner _ -> isPureSelectorPath inner
    GoRecordFieldAccess inner _ -> isPureSelectorPath inner
    _ -> false

parseTagTestText :: String -> Maybe { var :: String, hash :: String, isEnum :: Boolean }
parseTagTestText text = do
  inner <- String.stripPrefix (Pattern "(") text >>= String.stripSuffix (Pattern ")")
  case String.split (Pattern ".Type == 9 && ") inner of
    [ varLeft, rhs ] -> do
      hash <- String.stripPrefix (Pattern (varLeft <> ".IntVal == ")) rhs
      if not (String.contains (Pattern " ") varLeft) && not (String.contains (Pattern " ") hash) then
        Just { var: varLeft, hash, isEnum: false }
      else Nothing
    _ ->
      case String.stripPrefix (Pattern "uint32(") inner of
        Just rest -> case String.split (Pattern ") == ") rest of
          [ varLeft, hash ]
            | not (String.contains (Pattern " ") varLeft) && not (String.contains (Pattern " ") hash) ->
                Just { var: varLeft, hash, isEnum: true }
          _ -> Nothing
        Nothing -> Nothing

matchTempTagDecl :: String -> Array GoExpr -> Maybe { tyStr :: String, rhs :: String }
matchTempTagDecl tmpVar stmts = case stmts of
  [ GoRaw declRaw ] -> parseDecl declRaw.text
  [ GoRaw declRaw, GoRaw blankRaw ]
    | String.trim blankRaw.text == ("_ = " <> tmpVar) -> parseDecl declRaw.text
  _ -> Nothing
  where
  parseDecl t = do
    rest <- String.stripPrefix (Pattern ("var " <> tmpVar <> " ")) (String.trim t)
    case String.indexOf (Pattern " = ") rest of
      Just eqIdx ->
        let
          tyStr = String.take eqIdx rest
          rhs = String.drop (eqIdx + 3) rest
        in
          if (tyStr == "gopurs_runtime.Value" || tyStr == "uint32") && isPureTagRhs rhs then
            Just { tyStr, rhs }
          else Nothing
      Nothing -> Nothing

isPureTagRhs :: String -> Boolean
isPureTagRhs rhs =
  let
    -- Allow `gopurs_runtime.Value` inside generic type parameters like `(*Constructor_Foo[gopurs_runtime.Value])(...)`,
    -- while rejecting any runtime function call (`gopurs_runtime.Apply(...)`, etc.).
    withoutValTy = String.replaceAll (Pattern "gopurs_runtime.Value") (Replacement "") rhs
  in
    not (String.null rhs)
      && not (String.contains (Pattern "Call_") rhs)
      && not (String.contains (Pattern "Get_") rhs)
      && not (String.contains (Pattern "Exec_") rhs)
      && not (String.contains (Pattern "func(") rhs)
      && not (String.contains (Pattern "gopurs_runtime.") withoutValTy)

isPureGuardExpr :: GoExpr -> Boolean
isPureGuardExpr = case _ of
  GoVar _ -> true
  GoSelector e _ -> isPureGuardExpr e
  GoStructAccess e _ -> isPureGuardExpr e
  GoRecordAccess e _ -> isPureGuardExpr e
  GoRecordFieldAccess e _ -> isPureGuardExpr e
  GoPrefixOp "!" e -> isPureGuardExpr e
  GoRaw r ->
    let t = String.trim r.text
    in not (String.null t)
      && not (String.contains (Pattern " ") t)
      && not (String.contains (Pattern "(") t)
  _ -> false

isConcreteGoType :: GoType -> Boolean
isConcreteGoType = case _ of
  TypeResults _ -> false
  TypeGenericParam _ -> false
  TypePointer inner -> isConcreteGoType inner
  TypeNativeArray inner -> isConcreteGoType inner
  TypeRecord fields -> Array.all (isConcreteGoType <<< snd) fields
  TypeFunc args ret -> Array.all isConcreteGoType args && isConcreteGoType ret
  TypeStructValue _ args -> Array.all isConcreteGoType args
  TypeChurchSum variants slots -> Array.all (isConcreteGoType <<< snd) variants && Array.all isConcreteGoType slots
  _ -> true

joinStructValues :: Array { expr :: GoExpr, exprType :: GoType } -> Maybe GoType
joinStructValues results = case Array.uncons results of
  Just { head: first@{ exprType: TypeStructValue adtName fields }, tail: rest } -> do
    merged <- Array.foldM joinEntry (Tuple adtName (slotStates first.expr adtName fields)) rest
    let Tuple name slots = merged
    pure (TypeStructValue name (map (fromMaybe TypeValue) slots))
  _ -> Nothing
  where
  -- Inactive payload slots of known sum constructors (Nothing's V0, Left's V1,
  -- Right's V0) carry zero values and must not erase concrete sibling payloads
  -- to Value when joining branch result types.
  slotStates :: GoExpr -> String -> Array GoType -> Array (Maybe GoType)
  slotStates expr adtName fields = case adtName, expr, fields of
    "Data.Maybe.Maybe", GoStructValue "Data.Maybe.Maybe" _ [ _, GoRaw { text: "false" } ], [ _, tag ] ->
      [ Nothing, Just tag ]
    "Data.Either.Either", GoStructValue "Data.Either.Either" _ [ _, _, GoRaw { text: "false" } ], [ l, _, tag ] ->
      [ Just l, Nothing, Just tag ]
    "Data.Either.Either", GoStructValue "Data.Either.Either" _ [ _, _, GoRaw { text: "true" } ], [ _, r, tag ] ->
      [ Nothing, Just r, Just tag ]
    _, _, _ ->
      map Just fields

  joinEntry (Tuple n1 s1) { expr, exprType: TypeStructValue n2 f2 }
    | n1 == n2 && Array.length s1 == Array.length f2 =
        Just (Tuple n1 (Array.zipWith joinSlotState s1 (slotStates expr n2 f2)))
  joinEntry _ _ = Nothing

  joinSlotState Nothing b = b
  joinSlotState a Nothing = a
  joinSlotState (Just a) (Just b) = Just (joinSlotType a b)

  joinSlotType a b
    | a == b = a
    | otherwise = case a, b of
        TypeStructValue n1 f1, TypeStructValue n2 f2 | n1 == n2 && Array.length f1 == Array.length f2 ->
          TypeStructValue n1 (Array.zipWith joinSlotType f1 f2)
        _, _ -> TypeValue

hasHeavyFallback :: TcoExpr -> Boolean
hasHeavyFallback (TcoExpr _ syntax) = case syntax of
  App _ _ -> true
  UncurriedApp _ _ -> true
  UncurriedEffectApp _ _ -> true
  EffectBind _ _ _ _ -> true
  EffectDefer _ -> true
  PrimEffect _ -> true
  Abs _ _ -> true
  UncurriedAbs _ _ -> true
  UncurriedEffectAbs _ _ -> true
  LetRec _ _ _ -> true
  _ -> Syn.anySyntaxChild hasHeavyFallback syntax

-- | Guards like `if skip then acc else <main update>`,
-- | `if invalid then st { rejected = st.rejected + 1 } else <main update>`,
-- | or effectful early exits like `if stopped then pure false else <main step>`
-- | are early exits in folds/reducers/loops, not hot fast-paths that should force
-- | the main body into a `//go:noinline` cold helper.
isTrivialStatePassThrough :: TcoExpr -> Boolean
isTrivialStatePassThrough expr = case unwrapTcoExpr expr of
  Local _ _ -> true
  Update base _ -> case unwrapTcoExpr base of
    Local _ _ -> true
    _ -> false
  EffectDefer inner -> isTrivialStatePassThrough inner
  EffectPure inner -> case unwrapTcoExpr inner of
    Lit _ -> true
    Local _ _ -> true
    Var _ -> true
    CtorSaturated _ _ _ _ [] -> true
    Update base _ -> case unwrapTcoExpr base of
      Local _ _ -> true
      _ -> false
    _ -> false
  _ -> false

isMutableHandleType :: ExprType -> Boolean
isMutableHandleType = case _ of
  ADT name _ _ ->
    name == "Control.Monad.ST.Internal.STRef"
      || name == "Effect.Ref.Ref"
      || name == "Data.Array.ST.STArray"
  CoreFn.TypeApp fn _ -> isMutableHandleType fn
  _ -> false

-- | Outlining a branch that directly touches local mutable state (STRef, Ref,
-- | STArray) into a `//go:noinline` helper forces those handles to escape across
-- | a non-inlined call boundary and blocks loop/slice hoisting optimizations.
hasMutableEffectOp :: TcoExpr -> Boolean
hasMutableEffectOp (TcoExpr _ syntax) = case syntax of
  PrimEffect _ -> true
  UncurriedEffectApp fn _ -> case unwrapTcoExpr fn of
    Var (Qualified (Just (ModuleName modName)) _) ->
      modName == "Data.Array.ST"
        || modName == "Data.Array.ST.Partial"
        || modName == "Control.Monad.ST.Internal"
        || modName == "Effect.Ref"
    _ -> false
  Abs _ _ -> false
  UncurriedAbs _ _ -> false
  UncurriedEffectAbs _ _ -> false
  _ -> Syn.anySyntaxChild hasMutableEffectOp syntax

freeLocals :: Set String -> TcoExpr -> Set String
freeLocals bound (TcoExpr _ syntax) = case syntax of
  Local ident level ->
    let key = localId ident level
    in if Set.member key bound then Set.empty else Set.singleton key
  Let ident level val body ->
    freeLocals bound val <> freeLocals (Set.insert (localId ident level) bound) body
  EffectBind ident level val body ->
    freeLocals bound val <> freeLocals (Set.insert (localId ident level) bound) body
  Abs params body ->
    freeLocals (foldl (\acc (Tuple ident level) -> Set.insert (localId ident level) acc) bound params) body
  UncurriedAbs params body ->
    freeLocals (foldl (\acc (Tuple ident level) -> Set.insert (localId ident level) acc) bound params) body
  UncurriedEffectAbs params body ->
    freeLocals (foldl (\acc (Tuple ident level) -> Set.insert (localId ident level) acc) bound params) body
  LetRec level bindings body ->
    let
      bound' = foldl (\acc (Tuple ident _) -> Set.insert (localId (Just ident) level) acc) bound bindings
    in
      foldMap (\(Tuple _ val) -> freeLocals bound' val) bindings <> freeLocals bound' body
  _ -> foldMap (freeLocals bound) syntax

type ColdBranchLocal = { key :: String, binding :: { name :: String, goType :: GoType } }

resolveColdBranchLocals :: ExprContext -> TcoExpr -> Maybe (Array ColdBranchLocal)
resolveColdBranchLocals context@{ bound, moduleFunctions } def =
  let
    keys = Array.fromFoldable (freeLocals Set.empty def)
    hasThunkBinding key =
      Map.member ("$gopursBoundThunk$" <> key) bound
        || Map.member ("$gopursStatelessThunk$" <> key) bound
    hasMutableHandle key = case Map.lookup key context.localExprTypes of
      Just ty -> isMutableHandleType ty
      Nothing -> false
    resolve key =
      if hasThunkBinding key
        || hasMutableHandle key
        || Map.member key moduleFunctions
        || Map.member key context.liftedLocals
        || Map.member key context.inlineLoops
        || Map.member key context.directEffects then Nothing
      else case Map.lookup key bound of
        Just binding
          | isConcreteGoType binding.goType
          , not (isDeferredCellName binding.name)
          , not (Map.member binding.name moduleFunctions)
          , not (Map.member binding.name context.liftedLocals)
          , not (Map.member binding.name context.inlineLoops)
          , not (Map.member binding.name context.directEffects) ->
              Just { key, binding }
        _ -> Nothing
    resolved = Array.mapMaybe resolve keys
  in
    if Array.length keys > 6 || Array.length resolved /= Array.length keys then Nothing
    else Just resolved

translateColdBranch
  :: TranslateExpr
  -> ExprContext
  -> TcoExpr
  -> Array ColdBranchLocal
  -> { params :: Array (Tuple String GoType), args :: Array GoExpr, result :: ExprResult }
translateColdBranch translateBody context@{ moduleFunctions } def resolved =
  let
    params = Array.mapWithIndex (\index entry -> Tuple ("cold_arg_" <> show index) entry.binding.goType) resolved
    coldBound = Array.foldl
      (\acc (Tuple index entry) -> Map.insert entry.key { name: "cold_arg_" <> show index, goType: entry.binding.goType } acc)
      Map.empty
      (Array.mapWithIndex Tuple resolved)
    coldModuleFunctions = Map.filter (\info -> case info.reference of
      LocalReference _ -> false
      _ -> true) moduleFunctions
    coldContext = context
      { bound = coldBound
      , moduleFunctions = coldModuleFunctions
      , liftedLocals = Map.empty
      , inlineLoops = Map.empty
      , directEffects = Map.filter (\info -> case info.reference of
          LocalReference _ -> false
          _ -> true) context.directEffects
      , depth = 0
      , tcoIdent = Nothing
      , loopCtx = []
      , recVars = []
      , options = { isTail: false, inEffectBlock: false }
      }
    coldResult = translateBody coldContext 0 def
    args = map (\entry -> GoVar entry.binding.name) resolved
  in
    { params, args, result: coldResult }

emitColdBranchDecl
  :: ExprContext
  -> Array (Tuple String GoType)
  -> Array GoExpr
  -> ExprResult
  -> GoType
  -> GoExpr
emitColdBranchDecl { codegenStateRef, modNameStr } params args coldResult expectedGoType =
  let
    coldReturn = coerceGoExpr codegenStateRef modNameStr coldResult.expr coldResult.exprType expectedGoType
  in
    unsafePerformEffect do
      state <- Ref.read codegenStateRef
      let
        coldName = "Call_" <> modNameStr <> "___gopurs_cold_branch_" <> show state.globalId
        decl = GoFunctionDecl
          { name: generated modNameStr coldName
          , params
          , result: expectedGoType
          , body: GoBlock (flattenStmts coldResult.stmts <> [ GoReturn coldReturn ])
          }
      Ref.modify_ (\current -> current
        { globalId = current.globalId + 1
        , declarations = current.declarations <> [ decl ]
        }) codegenStateRef
      pure (GoCall (GoRef (SymbolReference (generated modNameStr coldName))) args)

booleanAnd :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> ExprResult
booleanAnd translate context@{ codegenStateRef, depth, modNameStr } nextId e1 e2 =
  let
    res1 = translate (context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nextId e1
    res2 = translate (context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) res1.nextId e2
  in
    if isEmptyStmts res2.stmts then
      { expr: GoBinOp "&&" (unboxGoExpr codegenStateRef modNameStr res1.expr res1.exprType TypeBool) (unboxGoExpr codegenStateRef modNameStr res2.expr res2.exprType TypeBool), exprType: TypeBool, stmts: res1.stmts <> res2.stmts, nextId: res2.nextId }
    else
      let
        tmpVar = "__t_and_" <> show res2.nextId
        declTmp = StmtLeaf (rawGo ("var " <> tmpVar <> " bool = false"))
        guardIf = StmtLeaf (GoIfElse (unboxGoExpr codegenStateRef modNameStr res1.expr res1.exprType TypeBool)
          (flattenStmts res2.stmts <> [ GoMutate tmpVar (unboxGoExpr codegenStateRef modNameStr res2.expr res2.exprType TypeBool) ]) [])
      in
        { expr: GoVar tmpVar, exprType: TypeBool, stmts: res1.stmts <> declTmp <> guardIf, nextId: res2.nextId + 1 }

booleanOr :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> TcoExpr -> ExprResult
booleanOr translate context@{ codegenStateRef, depth, modNameStr } nextId e1 e2 =
  let
    res1 = translate (context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) nextId e1
    res2 = translate (context { depth = (depth + 1), tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }) res1.nextId e2
  in
    if isEmptyStmts res2.stmts then
      { expr: GoBinOp "||" (unboxGoExpr codegenStateRef modNameStr res1.expr res1.exprType TypeBool) (unboxGoExpr codegenStateRef modNameStr res2.expr res2.exprType TypeBool), exprType: TypeBool, stmts: res1.stmts <> res2.stmts, nextId: res2.nextId }
    else
      let
        tmpVar = "__t_or_" <> show res2.nextId
        declTmp = StmtLeaf (rawGo ("var " <> tmpVar <> " bool = true"))
        guardIf = StmtLeaf (GoIfElse (GoPrefixOp "!" (unboxGoExpr codegenStateRef modNameStr res1.expr res1.exprType TypeBool))
          (flattenStmts res2.stmts <> [ GoMutate tmpVar (unboxGoExpr codegenStateRef modNameStr res2.expr res2.exprType TypeBool) ]) [])
      in
        { expr: GoVar tmpVar, exprType: TypeBool, stmts: res1.stmts <> declTmp <> guardIf, nextId: res2.nextId + 1 }

isEmptyStmts :: StmtTree -> Boolean
isEmptyStmts StmtEmpty = true
isEmptyStmts (StmtAppend s1 s2) = isEmptyStmts s1 && isEmptyStmts s2
isEmptyStmts _ = false
