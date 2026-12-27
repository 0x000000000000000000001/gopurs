module Gopurs.Opt.Effects.ImmediateEffectCombinators
  ( emitWith
  , translateLet
  , isCombinator
  , isSTLoop
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array.NonEmpty as NEA
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.CallArguments (applyBoxed)
import Gopurs.Codegen.ExprAnalysis (executeIfOpaque, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, StmtTree(..), TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(Any, Int), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..), Level)
import PureScript.Backend.Optimizer.Syntax as Syn

data Combinator
  = VoidEffect TcoExpr
  | VoidRightEffect TcoExpr TcoExpr
  | VoidLeftEffect TcoExpr TcoExpr
  | MapEffect TcoExpr TcoExpr
  | ApplyFirstEffect TcoExpr TcoExpr
  | ApplySecondEffect TcoExpr TcoExpr
  | WhenEffect Boolean TcoExpr TcoExpr
  | STForEffect TcoExpr TcoExpr TcoExpr
  | STWhileEffect TcoExpr TcoExpr
  | STUntilEffect TcoExpr
  | STForeachEffect TcoExpr TcoExpr
  | STRefNewEffect TcoExpr

type ExecuteNested = ExprContext -> Int -> TcoExpr -> Maybe ExprResult

isCombinator :: String -> TcoExpr -> Boolean
isCombinator modNameStr expr = case recognizeCombinator modNameStr expr of
  Just _ -> true
  Nothing -> false

isSTLoop :: String -> TcoExpr -> Boolean
isSTLoop modNameStr expr = case recognizeSTLoop modNameStr expr of
  Just _ -> true
  Nothing -> false

-- Rewrite a Let-bound single-use Effect/ST combinator immediately consumed by
-- an adjacent EffectBind (e.g. `let tmp = void functorST (push x arr) in _ <- tmp; cont`)
-- directly into in-place statements without allocating intermediate closures.
translateLet
  :: ExecuteNested
  -> TranslateExpr
  -> ExprContext
  -> Int
  -> Maybe Ident
  -> Level
  -> TcoExpr
  -> TcoExpr
  -> Maybe ExprResult
translateLet executeNested translate context nextId actionIdent actionLevel binding body = case unwrapDeferInEffectBlock context body of
  EffectBind resultIdent resultLevel action continuation -> do
    guard context.options.inEffectBlock
    case unwrapTcoExpr action of
      Local ident level -> guard (ident == actionIdent && level == actionLevel)
      _ -> Nothing
    guard (not (usesLocal actionIdent actionLevel continuation))
    let bindingCtx = context { depth = context.depth + 1, tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: true }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing }
    resAction <- emitWith executeNested translate bindingCtx (nextId + 1) binding
    let
      originalName = localId resultIdent resultLevel
      resultName = originalName <> "_" <> show nextId
      newBound = Map.insert originalName { name: resultName, goType: TypeValue } context.bound
      bodyCtx = context { depth = context.depth + 1, bound = newBound, tcoIdent = Nothing, options = { isTail: context.options.isTail, inEffectBlock: true } }
      executedCont = executeNested bodyCtx resAction.nextId continuation
      resCont = case executedCont of
        Just r -> r
        Nothing ->
          let opaque = not (isEffectNode continuation)
              effCtx = if opaque then bodyCtx { options = { isTail: false, inEffectBlock: false }, mbExpectedExprType = Nothing, mbExpectedGoType = Nothing } else bodyCtx
          in translate effCtx resAction.nextId continuation
      actionBoxed = boxGoExpr context.codegenStateRef context.modNameStr resAction.expr resAction.exprType
      contExpr = case executedCont of
        Just _ -> resCont.expr
        Nothing ->
          if not (isEffectNode continuation) then
            executeIfOpaque continuation (boxGoExpr context.codegenStateRef context.modNameStr resCont.expr resCont.exprType)
          else resCont.expr
      contType = case executedCont of
        Just _ -> resCont.exprType
        Nothing -> if not (isEffectNode continuation) then TypeValue else resCont.exprType
    pure
      { stmts: resAction.stmts <> StmtLeaf (GoAssign resultName actionBoxed) <> resCont.stmts
      , expr: contExpr
      , exprType: contType
      , nextId: resCont.nextId
      }
  _ -> Nothing

-- Lower statically known Effect/ST functor & applicative combinators when their
-- resulting action is executed immediately inside an enclosing Effect/ST block.
emitWith :: ExecuteNested -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> Maybe ExprResult
emitWith executeNested translate context nextId expression = do
  combinator <- recognizeCombinator context.modNameStr expression
  case combinator of
    VoidEffect action ->
      let
        res = executeAction executeNested translate context nextId action
        discardStmt = discardExpr res.expr
      in
        Just
          { stmts: res.stmts <> discardStmt
          , expr: unitValue
          , exprType: TypeValue
          , nextId: res.nextId
          }

    VoidRightEffect valExpr action ->
      let
        valRes = translate (pureContext context) nextId valExpr
        valName = "__eff_vr_" <> show valRes.nextId
        valBoxed = boxGoExpr context.codegenStateRef context.modNameStr valRes.expr valRes.exprType
        actRes = executeAction executeNested translate context (valRes.nextId + 1) action
      in
        Just
          { stmts: valRes.stmts <> StmtLeaf (GoAssign valName valBoxed) <> actRes.stmts <> discardExpr actRes.expr
          , expr: GoVar valName
          , exprType: TypeValue
          , nextId: actRes.nextId
          }

    VoidLeftEffect action valExpr ->
      if isInertAction context.modNameStr action then
        let
          valRes = translate (pureContext context) nextId valExpr
          valName = "__eff_vl_" <> show valRes.nextId
          valBoxed = boxGoExpr context.codegenStateRef context.modNameStr valRes.expr valRes.exprType
          actRes = executeAction executeNested translate context (valRes.nextId + 1) action
        in
          Just
            { stmts: valRes.stmts <> StmtLeaf (GoAssign valName valBoxed) <> actRes.stmts <> discardExpr actRes.expr
            , expr: GoVar valName
            , exprType: TypeValue
            , nextId: actRes.nextId
            }
      else
        let
          actThunk = translate (pureContext context) nextId action
          actName = "__eff_vla_" <> show actThunk.nextId
          actBoxed = boxGoExpr context.codegenStateRef context.modNameStr actThunk.expr actThunk.exprType
          valRes = translate (pureContext context) (actThunk.nextId + 1) valExpr
          valName = "__eff_vl_" <> show valRes.nextId
          valBoxed = boxGoExpr context.codegenStateRef context.modNameStr valRes.expr valRes.exprType
          runStmt = StmtLeaf (GoMutate "_" (applyBoxed (GoVar actName) [ unitValue ]))
        in
          Just
            { stmts: actThunk.stmts <> StmtLeaf (GoAssign actName actBoxed) <> valRes.stmts <> StmtLeaf (GoAssign valName valBoxed) <> runStmt
            , expr: GoVar valName
            , exprType: TypeValue
            , nextId: valRes.nextId + 1
            }

    MapEffect fnExpr action ->
      let
        fnRes = translate (pureContext context) nextId fnExpr
        fnName = "__eff_mapf_" <> show fnRes.nextId
        fnBind = case fnRes.expr of
          GoCall (GoSelector (GoVar "gopurs_runtime") "Func") [ GoFuncBlock _ _ _ ] ->
            { stmts: fnRes.stmts, expr: fnRes.expr, exprType: fnRes.exprType, nextId: fnRes.nextId }
          GoCall (GoSelector (GoVar "gopurs_runtime") "Func") [ GoFuncLit _ _ _ _ ] ->
            { stmts: fnRes.stmts, expr: fnRes.expr, exprType: fnRes.exprType, nextId: fnRes.nextId }
          _ ->
            { stmts: fnRes.stmts <> StmtLeaf (GoAssign fnName fnRes.expr), expr: GoVar fnName, exprType: fnRes.exprType, nextId: fnRes.nextId + 1 }
        actRes = executeAction executeNested translate context fnBind.nextId action
        resName = "__eff_mapx_" <> show actRes.nextId
        applied = case fnBind.exprType of
          TypeFunc [ argTy ] retTy ->
            let
              coercedArg = coerceGoExpr context.codegenStateRef context.modNameStr (GoVar resName) actRes.exprType argTy
            in
              boxGoExpr context.codegenStateRef context.modNameStr (GoCall fnBind.expr [ coercedArg ]) retTy
          _ ->
            let
              fnBoxed = boxGoExpr context.codegenStateRef context.modNameStr fnBind.expr fnBind.exprType
              argBoxed = boxGoExpr context.codegenStateRef context.modNameStr (GoVar resName) actRes.exprType
            in
              applyBoxed fnBoxed [ argBoxed ]
      in
        Just
          { stmts: fnBind.stmts <> actRes.stmts <> StmtLeaf (GoAssign resName actRes.expr)
          , expr: applied
          , exprType: TypeValue
          , nextId: actRes.nextId + 1
          }

    ApplyFirstEffect actA actB ->
      emitApplyPair executeNested translate context nextId true actA actB

    ApplySecondEffect actA actB ->
      emitApplyPair executeNested translate context nextId false actA actB

    WhenEffect isUnless condExpr action -> do
      -- Only elide evaluating `action` when constructing the action itself is
      -- observably pure (e.g. EffectDefer / EffectBind / Local / Var).
      guard (isInertAction context.modNameStr action)
      let
        condRes = translate (pureContext context) nextId condExpr
        condBool = coerceGoExpr context.codegenStateRef context.modNameStr condRes.expr condRes.exprType TypeBool
        testExpr = if isUnless then GoPrefixOp "!" condBool else condBool
        actRes = executeAction executeNested translate context condRes.nextId action
        bodyStmts = flattenStmts (actRes.stmts <> discardExpr actRes.expr)
      pure
        { stmts: condRes.stmts <> StmtLeaf (GoIfElse testExpr bodyStmts [])
        , expr: unitValue
        , exprType: TypeValue
        , nextId: actRes.nextId
        }

    STForEffect loArg hiArg cbArg ->
      let
        rLo = translate (childContext context (Just Int)) nextId loArg
        rHi = translate (childContext context (Just Int)) rLo.nextId hiArg
        loInt = coerceGoExpr context.codegenStateRef context.modNameStr rLo.expr rLo.exprType TypeInt64
        hiInt = coerceGoExpr context.codegenStateRef context.modNameStr rHi.expr rHi.exprType TypeInt64
        sfx = show rHi.nextId
        loVar = "stFor_lo_" <> sfx
        hiVar = "stFor_hi_" <> sfx
        idxVar = "stFor_i_" <> sfx
        hdr = idxVar <> " := " <> loVar <> "; " <> idxVar <> " < " <> hiVar <> "; " <> idxVar <> "++"
      in case unwrapTcoExpr cbArg of
        Abs params stepExpr | NEA.length params == 1 ->
          let
            Tuple mbI iLvl = NEA.head params
            stepCtx = context
              { depth = context.depth + 1
              , bound = Map.insert (localId mbI iLvl) { name: idxVar, goType: TypeInt64 } context.bound
              , localExprTypes = Map.insert (localId mbI iLvl) Int context.localExprTypes
              , tcoIdent = Nothing
              , loopCtx = []
              , options = { isTail: false, inEffectBlock: true }
              , mbExpectedExprType = Nothing
              , mbExpectedGoType = Nothing
              }
            rStep = executeAction executeNested translate stepCtx (rHi.nextId + 1) stepExpr
            loopStmt = GoForRange hdr (flattenStmts (rStep.stmts <> discardExpr rStep.expr))
          in Just
            { stmts: rLo.stmts <> rHi.stmts <> StmtLeaf (GoAssign loVar loInt) <> StmtLeaf (GoAssign hiVar hiInt) <> StmtLeaf loopStmt
            , expr: unitValue
            , exprType: TypeValue
            , nextId: rStep.nextId
            }
        _ ->
          let
            rCb = translate (pureContext context) (rHi.nextId + 1) cbArg
            cbVar = "stFor_cb_" <> sfx
            cbBox = boxGoExpr context.codegenStateRef context.modNameStr rCb.expr rCb.exprType
            callStmt = GoMutate "_" (applyBoxed (applyBoxed (GoVar cbVar) [ GoCall (GoSelector (GoVar "gopurs_runtime") "Int") [ GoVar idxVar ] ]) [ unitValue ])
            loopStmt = GoForRange hdr [ callStmt ]
          in Just
            { stmts: rLo.stmts <> rHi.stmts <> rCb.stmts <> StmtLeaf (GoAssign loVar loInt) <> StmtLeaf (GoAssign hiVar hiInt) <> StmtLeaf (GoAssign cbVar cbBox) <> StmtLeaf loopStmt
            , expr: unitValue
            , exprType: TypeValue
            , nextId: rCb.nextId + 1
            }

    STWhileEffect condArg bodyArg ->
      let
        sfx = show nextId
        condPrep =
          if canPeelToRepeatable context.modNameStr condArg then
            let
              peeled = peelPureLets translate context (nextId + 1) condArg
            in
              { pre: peeled.stmts
              , condRes: executeActionWithExpected executeNested translate peeled.ctx (Just TypeBool) peeled.nextId peeled.inner
              }
          else
            let
              rC = translate (pureContext context) (nextId + 1) condArg
              cVar = "stWhile_c_" <> sfx
              cBox = boxGoExpr context.codegenStateRef context.modNameStr rC.expr rC.exprType
            in
              { pre: rC.stmts <> StmtLeaf (GoAssign cVar cBox)
              , condRes: { stmts: StmtEmpty, expr: applyBoxed (GoVar cVar) [ unitValue ], exprType: TypeValue, nextId: rC.nextId + 1 }
              }
        condBool = coerceGoExpr context.codegenStateRef context.modNameStr condPrep.condRes.expr condPrep.condRes.exprType TypeBool
        bodyPrep =
          if canPeelToRepeatable context.modNameStr bodyArg then
            let
              peeled = peelPureLets translate context condPrep.condRes.nextId bodyArg
            in
              { pre: peeled.stmts
              , bodyRes: executeAction executeNested translate peeled.ctx peeled.nextId peeled.inner
              }
          else
            let
              rB = translate (pureContext context) condPrep.condRes.nextId bodyArg
              bVar = "stWhile_b_" <> sfx
              bBox = boxGoExpr context.codegenStateRef context.modNameStr rB.expr rB.exprType
            in
              { pre: rB.stmts <> StmtLeaf (GoAssign bVar bBox)
              , bodyRes: { stmts: StmtEmpty, expr: applyBoxed (GoVar bVar) [ unitValue ], exprType: TypeValue, nextId: rB.nextId + 1 }
              }
        loopBody =
          flattenStmts condPrep.condRes.stmts
            <> [ GoIfElse (GoPrefixOp "!" condBool) [ rawGo "break" ] [] ]
            <> flattenStmts (bodyPrep.bodyRes.stmts <> discardExpr bodyPrep.bodyRes.expr)
      in Just
        { stmts: condPrep.pre <> bodyPrep.pre <> StmtLeaf (GoFor "" loopBody)
        , expr: unitValue
        , exprType: TypeValue
        , nextId: bodyPrep.bodyRes.nextId
        }

    STUntilEffect bodyArg ->
      let
        sfx = show nextId
        bodyPrep =
          if canPeelToRepeatable context.modNameStr bodyArg then
            let
              peeled = peelPureLets translate context (nextId + 1) bodyArg
            in
              { pre: peeled.stmts
              , bodyRes: executeActionWithExpected executeNested translate peeled.ctx (Just TypeBool) peeled.nextId peeled.inner
              }
          else
            let
              rB = translate (pureContext context) (nextId + 1) bodyArg
              bVar = "stUntil_b_" <> sfx
              bBox = boxGoExpr context.codegenStateRef context.modNameStr rB.expr rB.exprType
            in
              { pre: rB.stmts <> StmtLeaf (GoAssign bVar bBox)
              , bodyRes: { stmts: StmtEmpty, expr: applyBoxed (GoVar bVar) [ unitValue ], exprType: TypeValue, nextId: rB.nextId + 1 }
              }
        doneBool = coerceGoExpr context.codegenStateRef context.modNameStr bodyPrep.bodyRes.expr bodyPrep.bodyRes.exprType TypeBool
        loopBody =
          flattenStmts bodyPrep.bodyRes.stmts
            <> [ GoIfElse doneBool [ rawGo "break" ] [] ]
      in Just
        { stmts: bodyPrep.pre <> StmtLeaf (GoFor "" loopBody)
        , expr: unitValue
        , exprType: TypeValue
        , nextId: bodyPrep.bodyRes.nextId
        }

    STForeachEffect arrArg cbArg ->
      let
        rArr = translate (pureContext context) nextId arrArg
        sfx = show rArr.nextId
        arrVar = "stFe_arr_" <> sfx
        idxVar = "stFe_i_" <> sfx
        elVar = "stFe_el_" <> sfx
        Tuple arrInit (Tuple elemGoTy (Tuple lenExpr elemExpr)) = case rArr.exprType of
          TypeNativeArray inner ->
            Tuple (StmtLeaf (GoAssign arrVar rArr.expr))
              (Tuple inner (Tuple (GoCall (GoVar "len") [ GoVar arrVar ]) (rawGo (arrVar <> "[" <> idxVar <> "]"))))
          _ ->
            let arrBox = boxGoExpr context.codegenStateRef context.modNameStr rArr.expr rArr.exprType
            in Tuple (StmtLeaf (GoAssign arrVar (GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayValues") [ arrBox ])))
              (Tuple TypeValue (Tuple (GoCall (GoVar "len") [ GoVar arrVar ]) (rawGo (arrVar <> "[" <> idxVar <> "]"))))
        lenVar = "stFe_n_" <> sfx
        hdr = idxVar <> " := 0; " <> idxVar <> " < " <> lenVar <> "; " <> idxVar <> "++"
      in case unwrapTcoExpr cbArg of
        Abs params stepExpr | NEA.length params == 1 ->
          let
            Tuple mbE eLvl = NEA.head params
            stepCtx = context
              { depth = context.depth + 1
              , bound = Map.insert (localId mbE eLvl) { name: elVar, goType: elemGoTy } context.bound
              , tcoIdent = Nothing
              , loopCtx = []
              , options = { isTail: false, inEffectBlock: true }
              , mbExpectedExprType = Nothing
              , mbExpectedGoType = Nothing
              }
            rStep = executeAction executeNested translate stepCtx (rArr.nextId + 1) stepExpr
            loopStmt = GoForRange hdr ([ GoAssign elVar elemExpr ] <> flattenStmts (rStep.stmts <> discardExpr rStep.expr))
          in Just
            { stmts: rArr.stmts <> arrInit <> StmtLeaf (GoAssign lenVar lenExpr) <> StmtLeaf loopStmt
            , expr: unitValue
            , exprType: TypeValue
            , nextId: rStep.nextId
            }
        _ ->
          let
            rCb = translate (pureContext context) (rArr.nextId + 1) cbArg
            cbVar = "stFe_cb_" <> sfx
            cbBox = boxGoExpr context.codegenStateRef context.modNameStr rCb.expr rCb.exprType
            elBox = boxGoExpr context.codegenStateRef context.modNameStr (GoVar elVar) elemGoTy
            callStmt = GoMutate "_" (applyBoxed (applyBoxed (GoVar cbVar) [ elBox ]) [ unitValue ])
            loopStmt = GoForRange hdr [ GoAssign elVar elemExpr, callStmt ]
          in Just
            { stmts: rArr.stmts <> arrInit <> rCb.stmts <> StmtLeaf (GoAssign lenVar lenExpr) <> StmtLeaf (GoAssign cbVar cbBox) <> StmtLeaf loopStmt
            , expr: unitValue
            , exprType: TypeValue
            , nextId: rCb.nextId + 1
            }

    STRefNewEffect initArg ->
      let
        rInit = translate (pureContext context) nextId initArg
        initBox = boxGoExpr context.codegenStateRef context.modNameStr rInit.expr rInit.exprType
      in Just
        { stmts: rInit.stmts
        , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "NewSTRef") [ initBox ]
        , exprType: TypeValue
        , nextId: rInit.nextId + 1
        }

emitApplyPair
  :: ExecuteNested
  -> TranslateExpr
  -> ExprContext
  -> Int
  -> Boolean
  -> TcoExpr
  -> TcoExpr
  -> Maybe ExprResult
emitApplyPair executeNested translate context nextId keepFirst actA actB =
  if isInertAction context.modNameStr actB then
    let
      resA = executeAction executeNested translate context nextId actA
      aName = "__eff_apA_" <> show resA.nextId
      aBoxed = boxGoExpr context.codegenStateRef context.modNameStr resA.expr resA.exprType
      resB = executeAction executeNested translate context (resA.nextId + 1) actB
    in
      if keepFirst then
        Just
          { stmts: resA.stmts <> StmtLeaf (GoAssign aName aBoxed) <> resB.stmts <> discardExpr resB.expr
          , expr: GoVar aName
          , exprType: TypeValue
          , nextId: resB.nextId
          }
      else
        Just
          { stmts: resA.stmts <> discardExpr resA.expr <> resB.stmts
          , expr: boxGoExpr context.codegenStateRef context.modNameStr resB.expr resB.exprType
          , exprType: TypeValue
          , nextId: resB.nextId
          }
  else if isInertAction context.modNameStr actA then
    let
      -- Strict PureScript evaluates actB's thunk expression before running actA.
      thunkB = translate (pureContext context) nextId actB
      bThunkName = "__eff_apB_" <> show thunkB.nextId
      bThunkBoxed = boxGoExpr context.codegenStateRef context.modNameStr thunkB.expr thunkB.exprType
      resA = executeAction executeNested translate context (thunkB.nextId + 1) actA
      aName = "__eff_apA_" <> show resA.nextId
      aBoxed = boxGoExpr context.codegenStateRef context.modNameStr resA.expr resA.exprType
      runB = applyBoxed (GoVar bThunkName) [ unitValue ]
    in
      if keepFirst then
        Just
          { stmts: thunkB.stmts <> StmtLeaf (GoAssign bThunkName bThunkBoxed) <> resA.stmts <> StmtLeaf (GoAssign aName aBoxed) <> StmtLeaf (GoMutate "_" runB)
          , expr: GoVar aName
          , exprType: TypeValue
          , nextId: resA.nextId + 1
          }
      else
        Just
          { stmts: thunkB.stmts <> StmtLeaf (GoAssign bThunkName bThunkBoxed) <> resA.stmts <> discardExpr resA.expr
          , expr: runB
          , exprType: TypeValue
          , nextId: resA.nextId
          }
  else
    Nothing

executeAction :: ExecuteNested -> TranslateExpr -> ExprContext -> Int -> TcoExpr -> ExprResult
executeAction executeNested translate context nextId action =
  executeActionWithExpected executeNested translate context Nothing nextId action

executeActionWithExpected :: ExecuteNested -> TranslateExpr -> ExprContext -> Maybe GoType -> Int -> TcoExpr -> ExprResult
executeActionWithExpected executeNested translate context expectedGo nextId action =
  let
    inner = stripEffectDefer action
    effCtx = context { depth = context.depth + 1, tcoIdent = Nothing, loopCtx = [], options = { isTail: false, inEffectBlock: true }, mbExpectedExprType = Nothing, mbExpectedGoType = expectedGo }
  in
    case executeNested effCtx nextId inner of
      Just res -> res
      Nothing ->
        if isEffectNode inner then
          translate effCtx nextId inner
        else
          let
            res = translate (pureContext context) nextId inner
            boxed = boxGoExpr context.codegenStateRef context.modNameStr res.expr res.exprType
          in res { expr = executeIfOpaque inner boxed, exprType = TypeValue }

isLambdaNode :: TcoExpr -> Boolean
isLambdaNode expr = case unwrapTcoExpr expr of
  Abs _ _ -> true
  UncurriedAbs _ _ -> true
  UncurriedEffectAbs _ _ -> true
  _ -> false

canPeelToRepeatable :: String -> TcoExpr -> Boolean
canPeelToRepeatable modNameStr expr = case unwrapTcoExpr expr of
  Let _ _ rhs body | not (isLambdaNode rhs) -> canPeelLetToDefer body
  _ -> isRepeatableSTAction modNameStr expr
  where
  canPeelLetToDefer e = case unwrapTcoExpr e of
    Let _ _ rhs body | not (isLambdaNode rhs) -> canPeelLetToDefer body
    EffectDefer _ -> true
    _ -> isRepeatableSTAction modNameStr e

-- Evaluate leading non-lambda `Let` bindings once before entering `ST.while` /
-- `ST.until` (matching strict PureScript action-construction order) so the
-- inner repeatable effect body executes directly in the loop without closures.
peelPureLets :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> { stmts :: StmtTree, ctx :: ExprContext, inner :: TcoExpr, nextId :: Int }
peelPureLets translate = go StmtEmpty
  where
  go accStmts ctx nextId expr = case unwrapTcoExpr expr of
    Let mbIdent lvl rhs body | not (isLambdaNode rhs) ->
      let
        resRhs = translate (pureContext ctx) nextId rhs
        origKey = localId mbIdent lvl
        goName = origKey <> "_pre_" <> show resRhs.nextId
        typedRhs = case resRhs.exprType, resRhs.expr of
          TypeInt64, GoInt _ -> GoCall (GoVar "int64") [ resRhs.expr ]
          _, _ -> resRhs.expr
        newBound = Map.insert origKey { name: goName, goType: resRhs.exprType } ctx.bound
        newLocalTys = case getExprType rhs of
          Any -> ctx.localExprTypes
          ty -> Map.insert origKey ty ctx.localExprTypes
        nextCtx = ctx { bound = newBound, localExprTypes = newLocalTys }
      in
        go (accStmts <> resRhs.stmts <> StmtLeaf (GoAssign goName typedRhs)) nextCtx (resRhs.nextId + 1) body
    _ ->
      { stmts: accStmts, ctx, inner: expr, nextId }

stripEffectDefer :: TcoExpr -> TcoExpr
stripEffectDefer expr = case unwrapTcoExpr expr of
  EffectDefer inner -> stripEffectDefer inner
  _ -> expr

-- An action expression is inert if evaluating it to a thunk value cannot have
-- observable side effects or panic before the thunk itself is invoked.
isInertAction :: String -> TcoExpr -> Boolean
isInertAction modNameStr expr = case unwrapTcoExpr expr of
  EffectDefer _ -> true
  Local _ _ -> true
  Var _ -> true
  EffectBind _ _ _ _ -> true
  EffectPure _ -> true
  PrimEffect _ -> true
  UncurriedEffectApp _ _ -> true
  _ -> case recognizeCombinator modNameStr expr of
    Just (VoidEffect inner) -> isInertAction modNameStr inner
    Just (ApplyFirstEffect a b) -> isInertAction modNameStr a && isInertAction modNameStr b
    Just (ApplySecondEffect a b) -> isInertAction modNameStr a && isInertAction modNameStr b
    Just (STWhileEffect c b) -> isInertAction modNameStr c && isInertAction modNameStr b
    Just (STUntilEffect b) -> isInertAction modNameStr b
    Just (WhenEffect _ c a) -> isInertPure c && isInertAction modNameStr a
    _ -> false
  where
  isInertPure e = case unwrapTcoExpr e of
    Local _ _ -> true
    Var _ -> true
    Lit _ -> true
    _ -> false

unwrapDeferInEffectBlock :: ExprContext -> TcoExpr -> BackendSyntax TcoExpr
unwrapDeferInEffectBlock ctx expr = case unwrapTcoExpr expr of
  EffectDefer inner | ctx.options.inEffectBlock -> unwrapTcoExpr inner
  other -> other

isRepeatableSTAction :: String -> TcoExpr -> Boolean
isRepeatableSTAction modNameStr expr = case unwrapTcoExpr expr of
  EffectDefer _ -> true
  EffectBind _ _ _ _ -> true
  EffectPure _ -> true
  PrimEffect _ -> true
  UncurriedEffectApp _ _ -> true
  Local _ _ -> true
  Var _ -> true
  _ -> isCombinator modNameStr expr

recognizeSTLoop :: String -> TcoExpr -> Maybe Combinator
recognizeSTLoop modNameStr expr =
  let
    Tuple head args = case unwrapTcoExpr expr of
      UncurriedEffectApp fn as -> Tuple fn as
      _ ->
        if onlyCurriedSpine expr then
          let Tuple h sp = collectGoSpine expr
          in Tuple h (getGoSpineArgs sp)
        else Tuple expr []
    matchesBase base n = n == base || n == (base <> "Impl") || String.indexOf (Pattern (base <> "__")) n == Just 0
  in case qualifiedTarget head of
    Just { mbMod, name } | resolveMod modNameStr mbMod == "Control.Monad.ST.Internal" ->
      case args of
        [ lo, hi, cb ] | matchesBase "for" name -> Just (STForEffect lo hi cb)
        [ cond, body ] | matchesBase "while" name -> Just (STWhileEffect cond body)
        [ body ] | matchesBase "until" name -> Just (STUntilEffect body)
        [ arr, cb ] | matchesBase "foreach" name -> Just (STForeachEffect arr cb)
        [ initVal ] | name == "new" || name == "newImpl" -> Just (STRefNewEffect initVal)
        _ -> Nothing
    _ -> Nothing

recognizeCombinator :: String -> TcoExpr -> Maybe Combinator
recognizeCombinator modNameStr expr = case recognizeSTLoop modNameStr expr of
  Just stLoop -> Just stLoop
  Nothing -> do
    guard (onlyCurriedSpine expr)
    let
      Tuple head spine = collectGoSpine expr
      args = getGoSpineArgs spine
    case unwrapTcoExpr head of
      Accessor dict (GetProp "map") -> case args of
        [ fnArg, actionArg ] | isEffectOrSTFunctor modNameStr dict -> Just (MapEffect fnArg actionArg)
        _ -> Nothing
      _ -> case qualifiedTarget head of
        Just { mbMod, name } ->
          let modStr = resolveMod modNameStr mbMod
          in case modStr, name, args of
            "Data.Functor", "void", [ dict, action ] | isEffectOrSTFunctor modNameStr dict ->
              Just (VoidEffect action)
            "Data.Functor", "voidRight", [ dict, val, action ] | isEffectOrSTFunctor modNameStr dict ->
              Just (VoidRightEffect val action)
            "Data.Functor", "voidLeft", [ dict, action, val ] | isEffectOrSTFunctor modNameStr dict ->
              Just (VoidLeftEffect action val)
            "Data.Functor", "map", [ dict, fnArg, action ] | isEffectOrSTFunctor modNameStr dict ->
              Just (MapEffect fnArg action)
            "Control.Apply", "applyFirst", [ dict, actA, actB ] | isEffectOrSTApply modNameStr dict ->
              Just (ApplyFirstEffect actA actB)
            "Control.Apply", "applySecond", [ dict, actA, actB ] | isEffectOrSTApply modNameStr dict ->
              Just (ApplySecondEffect actA actB)
            "Control.Applicative", "when", [ dict, cond, action ] | isEffectOrSTApplicative modNameStr dict ->
              Just (WhenEffect false cond action)
            "Control.Applicative", "unless", [ dict, cond, action ] | isEffectOrSTApplicative modNameStr dict ->
              Just (WhenEffect true cond action)
            _, _, _ -> Nothing
        Nothing -> Nothing

onlyCurriedSpine :: TcoExpr -> Boolean
onlyCurriedSpine expr = case unwrapTcoExpr expr of
  App fn _ -> onlyCurriedSpine fn
  UncurriedApp _ _ -> false
  UncurriedEffectApp _ _ -> false
  _ -> true

resolveMod :: String -> Maybe ModuleName -> String
resolveMod modNameStr = case _ of
  Just (ModuleName m) -> m
  Nothing -> case modNameStr of
    "Data_Functor" -> "Data.Functor"
    "Control_Apply" -> "Control.Apply"
    "Control_Applicative" -> "Control.Applicative"
    "Effect" -> "Effect"
    "Control_Monad_ST_Internal" -> "Control.Monad.ST.Internal"
    other -> other

isEffectOrSTFunctor :: String -> TcoExpr -> Boolean
isEffectOrSTFunctor modNameStr expr = case unwrapTcoExpr expr of
  Var (Qualified mbMod (Ident name)) ->
    let m = resolveMod modNameStr mbMod
    in (m == "Effect" && name == "functorEffect")
      || (m == "Control.Monad.ST.Internal" && name == "functorST")
  App fn _ -> case unwrapTcoExpr fn of
    Accessor dict (GetProp "Functor0") -> isEffectOrSTApply modNameStr dict
    _ -> false
  _ -> false

isEffectOrSTApply :: String -> TcoExpr -> Boolean
isEffectOrSTApply modNameStr expr = case unwrapTcoExpr expr of
  Var (Qualified mbMod (Ident name)) ->
    let m = resolveMod modNameStr mbMod
    in (m == "Effect" && name == "applyEffect")
      || (m == "Control.Monad.ST.Internal" && name == "applyST")
  App fn _ -> case unwrapTcoExpr fn of
    Accessor dict (GetProp "Apply0") -> isEffectOrSTApplicative modNameStr dict
    _ -> false
  _ -> false

isEffectOrSTApplicative :: String -> TcoExpr -> Boolean
isEffectOrSTApplicative modNameStr expr = case unwrapTcoExpr expr of
  Var (Qualified mbMod (Ident name)) ->
    let m = resolveMod modNameStr mbMod
    in (m == "Effect" && name == "applicativeEffect")
      || (m == "Control.Monad.ST.Internal" && name == "applicativeST")
  _ -> false

pureContext :: ExprContext -> ExprContext
pureContext context = childContext context Nothing

unitValue :: GoExpr
unitValue = rawGo "gopurs_runtime.Value{}"

discardExpr :: GoExpr -> StmtTree
discardExpr expr =
  if expr == unitValue then StmtEmpty
  else StmtLeaf (GoMutate "_" expr)

usesLocal :: Maybe Ident -> Level -> TcoExpr -> Boolean
usesLocal ident level (TcoExpr _ syntax) = case syntax of
  Local otherIdent otherLevel -> ident == otherIdent && level == otherLevel
  _ -> Syn.anySyntaxChild (usesLocal ident level) syntax
