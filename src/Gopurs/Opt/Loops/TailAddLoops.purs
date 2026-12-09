-- Turn recursion in the right operand of IntAdd into an accumulator loop.
-- The accumulator is private and IntAdd is total/associative modulo 2^32;
-- every observable operand and argument retains its original evaluation order.
module Gopurs.Opt.Loops.TailAddLoops (worker, boolWorker) where

import Prelude hiding (add)

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldMap, foldl, foldr)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (coerceGoExpr)
import Gopurs.Ast.GoFunctions (Parameters, iterationBindings)
import Gopurs.Ast.GoSymbol (GoReference)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(Boolean, Int), Ident(..), Literal(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorNum(..), BackendSyntax(..), Level, Pair(..))

data Plan
  = Finish TcoExpr
  | Step TcoExpr (Array TcoExpr)
  | Choice (Array (Tuple TcoExpr Plan)) Plan

worker :: TranslateExpr -> ExprContext -> String -> Parameters -> GoType -> TcoExpr -> Maybe GoExpr
worker translate context name params resultType source = do
  guard (resultType == TypeInt64 && not (Array.null params))
  let plan = recognize context.modNameStr name (Array.length params) source
  guard (hasStep plan)
  let
    prefix = freshPrefix (Array.cons name (map fst params) <> bindingNames source)
    acc = prefix <> "acc"
    used = prefix <> "used"
    label = prefix <> "loop"
    baseCases = extractBaseCases (map fst params) plan
    unfoldStep = extractPureStep context.modNameStr name (map fst params) plan
    guardInfo =
      if not (Array.null baseCases) && hasLeftSelfCall context.modNameStr name (Array.length params) plan then
        case Map.lookup name context.moduleFunctions of
          Just info | info.arity == Array.length params && info.fArgs == map snd params && info.fRet == TypeInt64 ->
            Just { owner: context.modNameStr, name, ref: info.reference, baseCases, unfoldStep }
          _ -> Nothing
      else Nothing
    emitted = emit translate context params { prefix, acc, used, label, guardInfo } 0 plan
  pure $ GoBlock
    [ GoAssign acc (GoCall (GoVar "int64") [ GoInt 0 ])
    , GoAssign used (GoVar "false")
    , GoFor label (iterationBindings params <> emitted.statements)
    ]

-- Lower self-recursive boolean `&&` / `||` tail-position chains into a flat
-- iterative loop with exact short-circuit evaluation order (e.g. `safe`, `all`,
-- `any`, `elem`, list equality/prefix predicates).
data BoolPlan
  = BFinish TcoExpr
  | BStep Boolean TcoExpr BoolPlan -- true = && (short-circuit false), false = || (short-circuit true)
  | BSelf (Array TcoExpr)
  | BLet (Maybe Ident) Level TcoExpr BoolPlan
  | BChoice (Array (Tuple TcoExpr BoolPlan)) BoolPlan

boolWorker :: TranslateExpr -> ExprContext -> String -> Parameters -> GoType -> TcoExpr -> Maybe GoExpr
boolWorker translate context@{ codegenStateRef, modNameStr } name params resultType source = do
  guard (resultType == TypeBool && not (Array.null params))
  let plan = recognizeBool modNameStr name (Array.length params) source
  guard (hasBoolStep plan)
  let
    prefix = freshPrefix (Array.cons name (map fst params) <> bindingNames source)
    label = prefix <> "bloop"
    emitted = emitBool label context 0 plan
  pure $ GoBlock [ GoFor label (iterationBindings params <> emitted.statements) ]
  where
  recognizeBool owner fnName arity expr = case unwrapTcoExpr expr of
    Branch branches fallback -> BChoice
      (map (\(Pair cond val) -> Tuple cond (recognizeBool owner fnName arity val)) (NEA.toArray branches))
      (recognizeBool owner fnName arity fallback)
    Let ident lvl rhs body ->
      BLet ident lvl rhs (recognizeBool owner fnName arity body)
    PrimOp (Op2 OpBooleanAnd left right) ->
      let sub = recognizeBool owner fnName arity right
      in if hasBoolSelf sub then BStep true left sub else BFinish expr
    PrimOp (Op2 OpBooleanOr left right) ->
      let sub = recognizeBool owner fnName arity right
      in if hasBoolSelf sub then BStep false left sub else BFinish expr
    _ -> case selfCallArgs owner fnName arity expr of
      Just args -> BSelf args
      Nothing -> BFinish expr

  hasBoolSelf = case _ of
    BSelf _ -> true
    BStep _ _ sub -> hasBoolSelf sub
    BLet _ _ _ body -> hasBoolSelf body
    BChoice bs fb -> Array.any (hasBoolSelf <<< \(Tuple _ b) -> b) bs || hasBoolSelf fb
    BFinish _ -> false

  hasBoolStep = case _ of
    BStep _ _ _ -> true
    BLet _ _ _ body -> hasBoolStep body
    BChoice bs fb -> Array.any (hasBoolStep <<< \(Tuple _ b) -> b) bs || hasBoolStep fb
    _ -> false

  emitBool label ctx nextId = case _ of
    BChoice branches fallback ->
      let
        choices = foldl (\cur (Tuple cond body) ->
          let rc = translate (childContext ctx Nothing) cur.nextId cond
              rb = emitBool label ctx rc.nextId body
          in { statements: cur.statements <> flattenStmts rc.stmts <>
                [ GoIfElse (coerceGoExpr codegenStateRef modNameStr rc.expr rc.exprType TypeBool) rb.statements [] ]
             , nextId: rb.nextId
             }) { statements: [], nextId } branches
        final = emitBool label ctx choices.nextId fallback
      in { statements: choices.statements <> final.statements, nextId: final.nextId }
    BLet ident lvl rhs body ->
      let
        rr = translate (childContext ctx Nothing) nextId rhs
        origKey = localId ident lvl
        varName = origKey <> "_tb_" <> show rr.nextId
        bound' = Map.insert origKey { name: varName, goType: rr.exprType } ctx.bound
        rb = emitBool label (ctx { bound = bound' }) (rr.nextId + 1) body
      in { statements: flattenStmts rr.stmts <> [ GoAssign varName (native rr.exprType rr.expr), GoMutate "_" (GoVar varName) ] <> rb.statements
         , nextId: rb.nextId
         }
    BStep isAnd cond sub ->
      let
        rc = translate (childContext ctx (Just Boolean)) nextId cond
        cBool = coerceGoExpr codegenStateRef modNameStr rc.expr rc.exprType TypeBool
        shortGuard = if isAnd
          then GoIfElse (GoPrefixOp "!" cBool) [ GoReturn (rawGo "false") ] []
          else GoIfElse cBool [ GoReturn (rawGo "true") ] []
        rSub = emitBool label ctx rc.nextId sub
      in { statements: flattenStmts rc.stmts <> [ shortGuard ] <> rSub.statements
         , nextId: rSub.nextId
         }
    BSelf args ->
      let
        captured = foldl (\cur (Tuple (Tuple _ ty) arg) ->
          let r = translate (childContext ctx Nothing) cur.nextId arg
              argName = "__gopurs_tb_arg_" <> show r.nextId
          in { statements: cur.statements <> flattenStmts r.stmts <>
                 [ GoAssign argName (native ty (coerceGoExpr codegenStateRef modNameStr r.expr r.exprType ty)) ]
             , values: Array.snoc cur.values (GoVar argName)
             , nextId: r.nextId + 1
             })
          { statements: [], values: [], nextId } (Array.zip params args)
        updates = Array.zipWith (\(Tuple param _) val -> GoMutate (param <> "_loop") val) params captured.values
      in { statements: captured.statements <> updates <> [ GoContinue label ]
         , nextId: captured.nextId
         }
    BFinish expr ->
      let r = translate (childContext ctx (Just Boolean)) nextId expr
      in { statements: flattenStmts r.stmts <> [ GoReturn (coerceGoExpr codegenStateRef modNameStr r.expr r.exprType TypeBool) ]
         , nextId: r.nextId
         }

recognize :: String -> String -> Int -> TcoExpr -> Plan
recognize owner name arity source = case unwrapTcoExpr source of
  Branch branches fallback -> Choice
    (map (\(Pair condition value) -> Tuple condition (recognize owner name arity value)) (NEA.toArray branches))
    (recognize owner name arity fallback)
  PrimOp (Op2 (OpIntNum OpAdd) left right) ->
    let Tuple callee spine = collectGoSpine right
        args = getGoSpineArgs spine
    in case unwrapTcoExpr callee of
      Var (Qualified moduleName (Ident ident))
        | ident == name && Array.length args == arity
          && (moduleName == Nothing || map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) moduleName == Just owner) ->
            Step left args
      _ -> Finish source
  _ -> Finish source

hasStep :: Plan -> Boolean
hasStep = case _ of
  Step _ _ -> true
  Choice branches fallback -> Array.any (hasStep <<< \(Tuple _ body) -> body) branches || hasStep fallback
  Finish _ -> false

hasLeftSelfCall :: String -> String -> Int -> Plan -> Boolean
hasLeftSelfCall owner name arity = go
  where
  go = case _ of
    Step left _ -> case selfCallArgs owner name arity left of
      Just _ -> true
      Nothing -> false
    Choice branches fallback -> Array.any (go <<< \(Tuple _ body) -> body) branches || go fallback
    Finish _ -> false

type BaseCase = { cond :: TcoExpr, leaf :: TcoExpr }
type PureStep = { leftArgs :: Array TcoExpr, rightArgs :: Array TcoExpr }
type GuardInfo = { owner :: String, name :: String, ref :: GoReference, baseCases :: Array BaseCase, unfoldStep :: Maybe PureStep }
type Names = { prefix :: String, acc :: String, used :: String, label :: String, guardInfo :: Maybe GuardInfo }
type Emitted = { statements :: Array GoExpr, nextId :: Int }

extractPureStep :: String -> String -> Array String -> Plan -> Maybe PureStep
extractPureStep owner name paramNames = go 0
  where
  go count (Choice branches fallback) =
    if count + Array.length branches > 4 then Nothing
    else if Array.all (\(Tuple cond body) -> case body of
      Finish leaf -> pureScalarExpr paramNames cond && pureScalarExpr paramNames leaf
      _ -> false) branches
    then go (count + Array.length branches) fallback
    else Nothing
  go count (Step left rightArgs) | count > 0 && count <= 4 =
    case selfCallArgs owner name (Array.length paramNames) left of
      Just leftArgs | Array.all (pureScalarExpr paramNames) leftArgs && Array.all (pureScalarExpr paramNames) rightArgs ->
        Just { leftArgs, rightArgs }
      _ -> Nothing
  go _ _ = Nothing

extractBaseCases :: Array String -> Plan -> Array BaseCase
extractBaseCases paramNames = go
  where
  go (Choice branches fallback) =
    let taken = takePure branches
    in if taken.allBase then taken.cases <> go fallback else taken.cases
  go _ = []

  takePure arr = case Array.uncons arr of
    Nothing -> { cases: [], allBase: true }
    Just { head: Tuple cond (Finish leaf), tail } | pureScalarExpr paramNames cond && pureScalarExpr paramNames leaf ->
      let rest = takePure tail
      in { cases: Array.cons { cond, leaf } rest.cases, allBase: rest.allBase }
    _ -> { cases: [], allBase: false }

pureScalarExpr :: Array String -> TcoExpr -> Boolean
pureScalarExpr paramNames = go
  where
  go expr = case unwrapTcoExpr expr of
    Lit (LitInt _) -> true
    Lit (LitBoolean _) -> true
    Local mbIdent level -> Array.elem (localId mbIdent level) paramNames
    PrimOp (Op1 op inner) ->
      (op == OpIntNegate || op == OpIntBitNot || op == OpBooleanNot) && go inner
    PrimOp (Op2 op a b) -> totalOp op && go a && go b
    _ -> false

  totalOp = case _ of
    OpIntNum OpAdd -> true
    OpIntNum OpSubtract -> true
    OpIntNum OpMultiply -> true
    OpIntOrd _ -> true
    OpBooleanOrd _ -> true
    OpBooleanAnd -> true
    OpBooleanOr -> true
    OpIntBitAnd -> true
    OpIntBitOr -> true
    OpIntBitXor -> true
    OpIntBitShiftLeft -> true
    OpIntBitShiftRight -> true
    OpIntBitZeroFillShiftRight -> true
    _ -> false

selfCallArgs :: String -> String -> Int -> TcoExpr -> Maybe (Array TcoExpr)
selfCallArgs owner name arity expr =
  let Tuple callee spine = collectGoSpine expr
      args = getGoSpineArgs spine
  in case unwrapTcoExpr callee of
    Var (Qualified moduleName (Ident ident))
      | ident == name && Array.length args == arity
        && (moduleName == Nothing || map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) moduleName == Just owner) ->
          Just args
    _ -> Nothing

emit :: TranslateExpr -> ExprContext -> Parameters -> Names -> Int -> Plan -> Emitted
emit translate context@{ codegenStateRef, modNameStr } params names nextId = case _ of
  Choice branches fallback ->
    let
      choices = foldl (\current (Tuple condition body) ->
        let cond = translate (childContext context Nothing) current.nextId condition
            selected = emit translate context params names cond.nextId body
        in { statements: current.statements <> flattenStmts cond.stmts <>
              [ GoIfElse (coerceGoExpr codegenStateRef modNameStr cond.expr cond.exprType TypeBool) selected.statements [] ]
           , nextId: selected.nextId
           }) { statements: [], nextId } branches
      final = emit translate context params names choices.nextId fallback
    in { statements: choices.statements <> final.statements, nextId: final.nextId }
  Finish source ->
    let result = translate (childContext context (Just Int)) nextId source
        valueName = names.prefix <> "result_" <> show result.nextId
        value = GoVar valueName
    in
      { statements: flattenStmts result.stmts <>
          [ GoAssign valueName (native TypeInt64 (coerceGoExpr codegenStateRef modNameStr result.expr result.exprType TypeInt64))
          , GoIfElse (GoVar names.used) [ GoReturn (add (GoVar names.acc) value) ] []
          , GoReturn value
          ]
      , nextId: result.nextId + 1
      }
  Step left args ->
    let
      emitGuardedSelf evalCtx startId info argExprs buildFallback =
        let
          evalArgs = foldl (\current (Tuple (Tuple _ ty) argument) ->
            let result = translate (childContext evalCtx Nothing) current.nextId argument
                argName = names.prefix <> "larg_" <> show result.nextId
            in { statements: current.statements <> flattenStmts result.stmts <>
                   [ GoAssign argName (native ty (coerceGoExpr codegenStateRef modNameStr result.expr result.exprType ty)) ]
               , argNames: Array.snoc current.argNames argName
               , nextId: result.nextId + 1
               })
            { statements: [], argNames: [], nextId: startId } (Array.zip params argExprs)
          targetName = names.prefix <> "left_" <> show evalArgs.nextId
          rebound = foldl (\b (Tuple (Tuple p ty) argName) -> Map.insert p { name: argName, goType: ty } b)
            evalCtx.bound (Array.zip params evalArgs.argNames)
          innerCtx = evalCtx { bound = rebound }
          elseBranch = buildFallback innerCtx evalArgs.argNames targetName (evalArgs.nextId + 1)
          chain = foldr (\bc accBranch ->
            let
              cRes = translate (childContext innerCtx Nothing) accBranch.nextId bc.cond
              lRes = translate (childContext innerCtx (Just Int)) cRes.nextId bc.leaf
              condExpr = coerceGoExpr codegenStateRef modNameStr cRes.expr cRes.exprType TypeBool
              leafExpr = native TypeInt64 (coerceGoExpr codegenStateRef modNameStr lRes.expr lRes.exprType TypeInt64)
            in { stmts: flattenStmts cRes.stmts <>
                   [ GoIfElse condExpr (flattenStmts lRes.stmts <> [ GoMutate targetName leafExpr ]) accBranch.stmts ]
               , nextId: lRes.nextId
               }) elseBranch info.baseCases
        in { statements: evalArgs.statements <> [ rawGo ("var " <> targetName <> " int64") ] <> chain.stmts
           , leftName: targetName
           , nextId: chain.nextId
           }
      directCallFallback info _ argNames targetName id =
        { stmts: [ GoMutate targetName (GoCall (GoRef info.ref) (map GoVar argNames)) ], nextId: id }
      emitLeft = case names.guardInfo of
        Just info -> case selfCallArgs info.owner info.name (Array.length params) left of
          Just leftArgs ->
            -- Capture left self-call arguments in source order, check leading
            -- pure base cases, and for pure binary recurrences inline one step
            -- (with base-case guards on both subcalls) before recursing.
            let
              fallback = case info.unfoldStep of
                Just step -> \innerCtx _ targetName id ->
                  let
                    firstSub = emitGuardedSelf innerCtx id info step.leftArgs (directCallFallback info)
                    secondSub = emitGuardedSelf innerCtx firstSub.nextId info step.rightArgs (directCallFallback info)
                  in { stmts: firstSub.statements <> secondSub.statements <>
                         [ GoMutate targetName (GoBinOp "+" (GoVar firstSub.leftName) (GoVar secondSub.leftName)) ]
                     , nextId: secondSub.nextId
                     }
                Nothing -> directCallFallback info
            in emitGuardedSelf context nextId info leftArgs fallback
          Nothing -> ordinaryLeft
        Nothing -> ordinaryLeft
      ordinaryLeft =
        let
          first = translate (childContext context (Just Int)) nextId left
          leftName = names.prefix <> "left_" <> show first.nextId
        in { statements: flattenStmts first.stmts <>
               [ GoAssign leftName (native TypeInt64 (coerceGoExpr codegenStateRef modNameStr first.expr first.exprType TypeInt64)) ]
           , leftName
           , nextId: first.nextId + 1
           }
      captured = foldl (\current (Tuple (Tuple _ ty) argument) ->
        let result = translate (childContext context Nothing) current.nextId argument
            argName = names.prefix <> "arg_" <> show result.nextId
        in { statements: current.statements <> flattenStmts result.stmts <>
               [ GoAssign argName (native ty (coerceGoExpr codegenStateRef modNameStr result.expr result.exprType ty)) ]
           , values: Array.snoc current.values (GoVar argName)
           , nextId: result.nextId + 1
           })
        { statements: emitLeft.statements
        , values: []
        , nextId: emitLeft.nextId
        } (Array.zip params args)
      updates = Array.zipWith (\(Tuple param _) value -> GoMutate (param <> "_loop") value) params captured.values
    in
      { statements: captured.statements <>
          -- Accumulate in raw wrapping int64; Final IntAdd narrows once mod 2^32.
          [ GoMutate names.acc (GoBinOp "+" (GoVar names.acc) (GoVar emitLeft.leftName))
          , GoMutate names.used (GoVar "true")
          ] <> updates <> [ GoContinue names.label ]
      , nextId: captured.nextId
      }

add :: GoExpr -> GoExpr -> GoExpr
add left right = GoCall (GoSelector (GoVar "gopurs_runtime") "IntAdd") [ left, right ]

-- A captured untyped literal must keep the worker ABI, rather than defaulting
-- to Go's machine int in a short declaration.
native :: GoType -> GoExpr -> GoExpr
native TypeInt64 value = GoCall (GoVar "int64") [ value ]
native TypeFloat64 value = GoCall (GoVar "float64") [ value ]
native TypeUint32 value = GoCall (GoVar "uint32") [ value ]
native _ value = value

-- Reserve a complete prefix, including temporary slots and the loop label.
-- The suffix chosen by another emitter cannot collide with this family.
freshPrefix :: Array String -> String
freshPrefix used = choose 0
  where
  choose index =
    let prefix = "__gopurs_tail_add_" <> show index <> "_"
    in if Array.any (String.contains (Pattern prefix)) used then choose (index + 1) else prefix

bindingNames :: TcoExpr -> Array String
bindingNames (TcoExpr _ syntax) = own <> foldMap bindingNames syntax
  where
  refs = map (\(Tuple name level) -> localId name level)
  own = case syntax of
    Local name level -> [ localId name level ]
    Let name level _ _ -> [ localId name level ]
    LetRec level bindings _ -> map (\(Tuple name _) -> localId (Just name) level) (NEA.toArray bindings)
    Abs args _ -> refs (NEA.toArray args)
    UncurriedAbs args _ -> refs args
    UncurriedEffectAbs args _ -> refs args
    EffectBind name level _ _ -> [ localId name level ]
    _ -> []
