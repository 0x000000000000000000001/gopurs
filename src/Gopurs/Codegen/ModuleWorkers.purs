module Gopurs.Codegen.ModuleWorkers (declaration, boxedWrapper) where

import Prelude
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (all, any)
import Data.Map as Map
import Data.Maybe (Maybe(..), isJust)
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..), fst, snd)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Codegen.ExprAnalysis (extractExprFuncType, functionResultAfter, getExprType, isEffectNode, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, TranslateExpr, bindParameters, flattenStmts)
import Gopurs.Opt.Fusion.ArrayIndexedFold as ArrayIndexedFold
import Gopurs.Opt.Fusion.ArrayProducerFold as ArrayProducerFold
import Gopurs.Codegen.BindingExprs as BindingExprs
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs, qualifiedTarget)
import Gopurs.Codegen.ControlExprs as ControlExprs
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.Opt.Effects.ImmediateEffectBranches as ImmediateEffectBranches
import Gopurs.Ast.GoAst (GoDecl(..), GoExpr(..), GoType(..), isPureConstantExpr, rawGo, sanitizeName)
import Gopurs.Ast.GoSymbol (GoReference(..), generated, referenceName)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoFunctions (Parameters, curriedFunction, iterationBindings, loopParameters, namedParameters)
import Gopurs.Ast.Printer (printGoExpr)
import Gopurs.Opt.Loops.Int32Loops as Int32Loops
import Gopurs.Opt.Linear.LinearOrdMapLoops as LinearOrdMapLoops
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Opt.Effects.EffectRefHoist as EffectRefHoist
import Gopurs.Opt.Loops.AffineLoops as AffineLoops
import Gopurs.Opt.Records.RecordAffineLoops as RecordAffineLoops
import Gopurs.Intrinsics.ArraySnoc as ArraySnoc
import Gopurs.Opt.Fusion.FunctionFusion as FunctionFusion
import Gopurs.Opt.Fusion.ListFilter as ListFilter
import Gopurs.Opt.Loops.Int32Recursion as Int32Recursion
import Gopurs.Opt.Loops.TailAddLoops as TailAddLoops
import Gopurs.Opt.Calls.CpsDefunc as CpsDefunc
import Gopurs.Opt.Calls.ForkJoinRec as ForkJoinRec
import Gopurs.Intrinsics.StringOps as StringOps
import Gopurs.Intrinsics.MapOps as MapOps
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr)
import PureScript.Backend.Optimizer.CoreFn (ExprType(Any), Ident(..), ModuleName(..), Qualified(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendSyntax(..), Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type Worker =
  { ident :: String
  , args :: Array String
  , body :: TcoExpr
  , val :: TcoExpr
  }

-- Use precisely the ABI published by ModuleBindings, including native record
-- projections. A self-recursive singleton gets a loop; peers in larger groups
-- remain ordinary calls. Module bodies begin with no captured local bindings.
declaration :: TranslateExpr -> ExprContext -> Set String -> Map.Map String FunctionFusion.CountedSummary -> Map.Map String MapOps.KeyOrd -> Boolean -> Worker -> GoDecl
declaration translate context@{ codegenStateRef, modNameStr, moduleFunctions } moduleBindingNames countedCombinators localInsertWithOrd isSelfRecursive fn =
  let
    info = Map.lookup fn.ident moduleFunctions
    params = namedParameters fn.args (case info of
      Just signature -> signature.fArgs
      Nothing -> [])
    expectedBodyType = map (functionResultAfter (Array.length fn.args)) (extractExprFuncType (getExprType fn.val))
    paramExprTypes = case extractExprFuncType (getExprType fn.val) of
      Just sig -> Map.fromFoldable $ Array.mapMaybe
        (\(Tuple argName exprTy) -> case exprTy of
          Any -> Nothing
          ty -> Just (Tuple argName ty))
        (Array.zip fn.args sig.fArgs)
      Nothing -> Map.empty
    loop = if isSelfRecursive then
      [ { ident: fn.ident, loopLabel: fn.ident, loopParams: map fst (loopParameters params), goTypes: map snd params, extraMutates: [] } ]
      else []
    workerContext = context
      { depth = 0
      , bound = bindParameters params Map.empty
      , localExprTypes = paramExprTypes
      , tcoIdent = Just fn.ident
      , loopCtx = loop
      , options = { isTail: isSelfRecursive, inEffectBlock: false }
      , mbExpectedExprType = expectedBodyType
      , mbExpectedGoType = if Array.null fn.args then Nothing else Just resultType
      }
    resultType = case info of
      Just signature | Array.length fn.args < Array.length signature.fArgs -> TypeValue
      Just signature -> signature.fRet
      Nothing -> TypeValue
    tailAdd = if isSelfRecursive then
      case TailAddLoops.worker translate workerContext fn.ident params resultType fn.body of
        Just loopBody -> Just loopBody
        Nothing -> case TailAddLoops.boolWorker translate workerContext fn.ident params resultType fn.body of
          Just loopBody -> Just loopBody
          Nothing -> case CpsDefunc.worker translate workerContext fn.ident params resultType fn.body of
            Just loopBody -> Just loopBody
            Nothing -> effectTailLoop translate context fn.ident params resultType fn.body
      else Nothing
    buildStatements boxed =
      let
        native = case ListFilter.workerWith translate workerContext params resultType fn.val of
          Just filtered -> Just filtered
          Nothing -> case ArraySnoc.worker modNameStr fn.ident params resultType fn.body of
            Just snoc -> Just snoc
            Nothing -> case MapOps.fromFoldableWithWorker workerContext localInsertWithOrd fn.ident params resultType fn.body of
              Just mapBuilt -> Just mapBuilt
              Nothing -> case MapOps.findMinMaxWorker workerContext fn.ident params resultType of
                Just minMax -> Just minMax
                Nothing -> case MapOps.toUnfoldableWorker workerContext fn.ident params resultType of
                  Just unf -> Just unf
                  Nothing -> StringOps.asciiCharPredWorker params resultType fn.val
        result = case native of
          Just lowered -> lowered
          Nothing -> translate workerContext 0 fn.body
        returning = if boxed then boxGoExpr codegenStateRef modNameStr result.expr result.exprType
          else coerceGoExpr codegenStateRef modNameStr result.expr result.exprType resultType
        statements = flattenStmts result.stmts <> [ GoReturn returning ]
        workerName = "Call_" <> modNameStr <> "_" <> fn.ident
      in
        if isSelfRecursive && not boxed then
          guardNullableSelfCalls workerName params statements
        else statements

    wrapBody boxed usesLoopParams guardedStatements = case tailAdd of
      Just loopBody -> loopBody
      Nothing ->
        let
          hasBodyLoop = isSelfRecursive && SlabLoops.hasContinue fn.ident guardedStatements
        in
          if hasBodyLoop then
            let
              looped = AffineLoops.wrap translate workerContext (AffineLoops.globalTarget modNameStr fn.ident) params resultType fn.body
                (LinearOrdMapLoops.optimize params (Int32Loops.loop fn.ident params resultType guardedStatements))
            in case if boxed then Nothing else FunctionFusion.iteratorWorkerGuard fn.ident params resultType fn.body of
              Just guardStmt -> GoBlock [ guardStmt, looped ]
              Nothing -> looped
          else if usesLoopParams then
            GoBlock (iterationBindings params <> flattenTailReturn guardedStatements)
          else
            GoBlock (flattenTailReturn guardedStatements)

    value = if Array.null fn.args then
      -- A zero-argument abstraction still defers its whole body until called.
      curriedFunction [ Tuple "_" TypeValue ] TypeValue
        (wrapBody true false (buildStatements true))
      else
        let
          workerName = "Call_" <> modNameStr <> "_" <> fn.ident
          target = AffineLoops.globalTarget modNameStr fn.ident
          isReserved ident name = Map.member ident moduleFunctions
            || any (\signature -> referenceName signature.reference == name) context.metadata.ffiFunctions
          hotParams = if isSelfRecursive then loopParameters params else params
          coldArgs = map (GoVar <<< fst) hotParams
          makeColdCall name = GoCall (GoRef (SymbolReference (generated modNameStr name))) coldArgs
          recordColdIdent = "__gopurs_affine_cold_" <> fn.ident
          recordColdName = "Call_" <> modNameStr <> "_" <> recordColdIdent
          scalarColdIdent = "__gopurs_cold_affine_" <> fn.ident
          scalarColdName = "Call_" <> modNameStr <> "_" <> scalarColdIdent
          i32RecColdIdent = "__gopurs_cold_i32_" <> fn.ident
          i32RecColdName = "Call_" <> modNameStr <> "_" <> i32RecColdIdent
          i32RecWorkerIdent = "__gopurs_i32_" <> fn.ident
          i32RecWorkerName = "Call_" <> modNameStr <> "_" <> i32RecWorkerIdent
          countedColdIdent = "__gopurs_cold_counted_" <> fn.ident
          countedColdName = "Call_" <> modNameStr <> "_" <> countedColdIdent
          hot = if isSelfRecursive then
            case (if isReserved recordColdIdent recordColdName then Nothing
                  else RecordAffineLoops.hot target params resultType fn.body (makeColdCall recordColdName)) of
              Just fast -> Just { coldName: recordColdName, fast, extra: [] }
              Nothing -> case (if isReserved scalarColdIdent scalarColdName then Nothing
                else map (\fast -> { coldName: scalarColdName, fast, extra: [] })
                  (AffineLoops.hot translate workerContext target params resultType fn.body (makeColdCall scalarColdName))) of
                Just found -> Just found
                Nothing -> case (if isReserved i32RecColdIdent i32RecColdName || isReserved i32RecWorkerIdent i32RecWorkerName then Nothing
                  else map (\p -> { coldName: i32RecColdName, fast: p.fast, extra: [ p.worker ] })
                    (Int32Recursion.plan modNameStr fn.ident params resultType fn.body (generated modNameStr i32RecWorkerName) (makeColdCall i32RecColdName))) of
                  Just found -> Just found
                  Nothing -> if isReserved countedColdIdent countedColdName then Nothing
                    else map (\fast -> { coldName: countedColdName, fast, extra: [] })
                      (FunctionFusion.countedProducerHot workerContext params resultType fn.body (makeColdCall countedColdName))
            else if isReserved countedColdIdent countedColdName then Nothing
              else case Map.lookup fn.ident countedCombinators of
                Just summary -> map (\fast -> { coldName: countedColdName, fast, extra: [] })
                  (FunctionFusion.countedCombinatorHot params resultType summary (makeColdCall countedColdName))
                Nothing -> Nothing
          emitOrdinary _ =
            let
              guardedFalse = case tailAdd of
                Just _ -> []
                Nothing -> buildStatements false
              hasBodyLoop = isSelfRecursive && not (isJust tailAdd) && SlabLoops.hasContinue fn.ident guardedFalse
              usesLoopParams = isSelfRecursive && (isJust tailAdd || isJust hot || hasBodyLoop)
              workerParams = if usesLoopParams then loopParameters params else params
              original = wrapBody false usesLoopParams guardedFalse
              declare name workerBody = GoFunctionDecl
                { name: generated modNameStr name, params: workerParams, result: resultType, body: workerBody }
            in { hasBodyLoop, original, declare }
          mbDirectExec = do
            directInfo <- Map.lookup fn.ident context.directEffects
            let
              execLoop = if isSelfRecursive then
                [ { ident: fn.ident, loopLabel: fn.ident, loopParams: map fst (loopParameters params), goTypes: map snd params, extraMutates: [] } ]
                else []
              execCtx = context
                { depth = 0
                , bound = bindParameters params Map.empty
                , localExprTypes = paramExprTypes
                , tcoIdent = if isSelfRecursive then Just fn.ident else Nothing
                , loopCtx = execLoop
                , options = { isTail: isSelfRecursive, inEffectBlock: true }
                , mbExpectedExprType = Nothing
                , mbExpectedGoType = Just directInfo.fRet
                }
              execRes = runDirectEffect translate directInfo.fRet execCtx 0 fn.body
              retExpr = coerceGoExpr codegenStateRef modNameStr execRes.expr execRes.exprType directInfo.fRet
              rawExecStmts = flattenStmts execRes.stmts <> [ GoReturn retExpr ]
              hasExecLoop = isSelfRecursive && SlabLoops.hasContinue fn.ident rawExecStmts
              execLoopParams = loopParameters params
              execLoopNames = map fst execLoopParams
              execBody =
                if hasExecLoop then
                  let
                    invHoisted = EffectRefHoist.hoistInvariantParams params execLoopParams execLoopNames rawExecStmts
                  in
                    case EffectRefHoist.hoist params execLoopNames invHoisted.preLoop invHoisted.loopStmts of
                      Just hoisted ->
                        let afterMul = EffectRefHoist.guardLoopIntMuls Set.empty params execLoopNames hoisted.preLoop hoisted.loopStmts
                        in GoBlock (afterMul.preLoop <> [ GoFor fn.ident afterMul.loopStmts ])
                      Nothing ->
                        GoBlock [ GoFor fn.ident (iterationBindings params <> rawExecStmts) ]
                else
                  GoBlock (flattenTailReturn rawExecStmts)
              execSym = generated modNameStr ("Exec_" <> modNameStr <> "_" <> fn.ident)
              execDecl = GoFunctionDecl
                { name: execSym
                , params: if hasExecLoop then execLoopParams else params
                , result: directInfo.fRet
                , body: execBody
                }
              delegatedCall =
                if (DirectEffects.isBareEffectDefer fn.body || isEffectNode fn.body) && resultType == TypeValue && not (isJust hot) then
                  let
                    callExec = GoCall (GoRef (SymbolReference execSym)) (map (GoVar <<< fst) params)
                    boxedExec = boxGoExpr codegenStateRef modNameStr callExec directInfo.fRet
                    thunk = GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
                      [ GoFuncBlock [ Tuple "_" TypeValue ] [ GoReturn boxedExec ] TypeValue ]
                  in Just (GoFunctionDecl { name: generated modNameStr workerName, params, result: resultType, body: GoBlock [ GoReturn thunk ] })
                else Nothing
            pure { execDecl, delegatedCall }
          workers = case mbDirectExec of
            Just { execDecl, delegatedCall: Just callDecl } -> [ execDecl, callDecl ]
            Just { execDecl, delegatedCall: Nothing } ->
              let ord = emitOrdinary unit
              in [ execDecl ] <> case hot of
                Just split -> split.extra <> [ ord.declare split.coldName ord.original, ord.declare workerName split.fast ]
                Nothing -> [ ord.declare workerName ord.original ]
            Nothing ->
              let ord = emitOrdinary unit
              in case hot of
                Just split -> split.extra <> [ ord.declare split.coldName ord.original, ord.declare workerName split.fast ]
                Nothing ->
                  let
                    fjDecls =
                      if isSelfRecursive
                        && not (isJust tailAdd)
                        && not ord.hasBodyLoop
                        && not (isReserved (fn.ident <> "___fj_seq") (workerName <> "___fj_seq"))
                        && not (isReserved (fn.ident <> "___fj_par") (workerName <> "___fj_par")) then
                        ForkJoinRec.tryPlan translate workerContext fn.ident params paramExprTypes expectedBodyType resultType fn.body ord.original
                      else Nothing
                  in case fjDecls of
                    Just decls -> decls
                    Nothing -> [ ord.declare workerName ord.original ]
        in
          unsafePerformEffect do
            Ref.modify_ (\state -> state { declarations = state.declarations <> workers }) codegenStateRef
            pure (case indexedWrapper translate context params fn.body of
              Just wrapper -> wrapper
              Nothing -> case elementaryIterWrapper workerContext fn.val fn.args fn.body of
                Just iterVal -> iterVal
                Nothing -> case comparingWrapper context moduleBindingNames fn.ident params resultType fn.body of
                  Just cmpVal -> cmpVal
                  Nothing -> boxedWrapper context fn.ident params resultType)
  in
    GoCachedValue { identifier: generated modNameStr (modNameStr <> "_" <> fn.ident), expression: value, goType: TypeValue }

needsDirectEffect :: TcoExpr -> Boolean
needsDirectEffect expr = case unwrapTcoExpr expr of
  EffectDefer _ -> true
  Branch _ _ -> true
  Let _ _ _ rest -> needsDirectEffect rest
  LetRec _ _ rest -> needsDirectEffect rest
  _ -> false

runDirectEffect :: TranslateExpr -> GoType -> ExprContext -> Int -> TcoExpr -> ExprResult
runDirectEffect translate fRet ctx id expr =
  if not ctx.options.inEffectBlock then translate ctx id expr
  else case unwrapTcoExpr expr of
    EffectDefer inner ->
      runDirectEffect translate fRet ctx id inner
    Branch cases fb ->
      ControlExprs.branchWith translate
        (\bCtx bId bExpr -> runDirectEffect translate fRet (bCtx { options = { isTail: bCtx.options.isTail, inEffectBlock: true } }) bId bExpr)
        (ctx { mbExpectedExprType = Nothing, mbExpectedGoType = Just fRet })
        id cases fb
    Let mbIdent lvl rhs inner -> case unwrapTcoExpr inner of
      Local bodyIdent bodyLvl | bodyIdent == mbIdent && bodyLvl == lvl ->
        runDirectEffect translate fRet ctx id rhs
      _ | needsDirectEffect inner ->
        BindingExprs.nonRecursive (runDirectEffect translate fRet) ctx id mbIdent lvl rhs inner
      _ ->
        translate ctx id expr
    LetRec lvl binds inner ->
      BindingExprs.recursive (runDirectEffect translate fRet) ctx id expr lvl binds inner
    _ ->
      ImmediateEffectBranches.executeInnerEffect translate ctx id expr

-- Self-tail-recursive Effect-returning worker lowering:
-- For `f p1..pn = <Effect tree with tail self-calls inside EffectBind/Branch>`,
-- hoist the single `Func(func(_ Value) Value { ... })` outside the `for` loop
-- and copy parameters into closure-local loop variables so repeated execution
-- of the returned Effect remains 100% referentially transparent with zero
-- per-iteration closure allocations.
effectTailLoop
  :: TranslateExpr
  -> ExprContext
  -> String
  -> Parameters
  -> GoType
  -> TcoExpr
  -> Maybe GoExpr
effectTailLoop translate context@{ codegenStateRef, modNameStr } fnIdent params resultType body =
  if resultType /= TypeValue || Array.null params || not (isEffectTailLoop fnIdent (Array.length params) body) then Nothing
  else
    let
      lParams = loopParameters params
      effLoopNames = Array.mapWithIndex (\i _ -> "__eff_lp_" <> show i) params
      effLoopCtx = [ { ident: fnIdent, loopLabel: fnIdent, loopParams: effLoopNames, goTypes: map snd params, extraMutates: [] } ]
      effCtx = context
        { depth = 0
        , bound = bindParameters params Map.empty
        , tcoIdent = Just fnIdent
        , loopCtx = effLoopCtx
        , options = { isTail: true, inEffectBlock: true }
        , mbExpectedExprType = Nothing
        , mbExpectedGoType = Nothing
        }
      runEffectTail ctx nextId expr =
        if ctx.options.isTail && not (Array.null ctx.loopCtx) then
          let tailCtx = ctx { options = { isTail: true, inEffectBlock: true } }
          in case unwrapTcoExpr expr of
            Branch cases fb ->
              ControlExprs.branchWith translate runEffectTail
                (tailCtx { mbExpectedExprType = Nothing, mbExpectedGoType = Just TypeValue })
                nextId cases fb
            EffectDefer inner ->
              runEffectTail tailCtx nextId inner
            Let mbIdent lvl rhs inner ->
              BindingExprs.nonRecursive runEffectTail tailCtx nextId mbIdent lvl rhs inner
            _ ->
              translate tailCtx nextId expr
        else
          translate ctx nextId expr
      res = runEffectTail effCtx 0 body
      retVal = boxGoExpr codegenStateRef modNameStr res.expr res.exprType
      rawBodyStmts = flattenStmts res.stmts <> [ GoReturn retVal ]
      invHoisted = EffectRefHoist.hoistInvariantParams params lParams effLoopNames rawBodyStmts
      loopStmts =
        [ GoIfElse (rawGo "false") [ GoContinue fnIdent ] [] ]
        <> invHoisted.loopStmts
      closureStmts = case EffectRefHoist.hoist params effLoopNames invHoisted.preLoop loopStmts of
        Just hoisted -> hoisted.preLoop <> [ GoFor fnIdent hoisted.loopStmts ]
        Nothing -> invHoisted.preLoop <> [ GoFor fnIdent loopStmts ]
      thunk = GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
        [ GoFuncBlock [ Tuple "_" TypeValue ] closureStmts TypeValue ]
    in Just (GoBlock [ GoReturn thunk ])

isEffectTailLoop :: String -> Int -> TcoExpr -> Boolean
isEffectTailLoop fnIdent arity root =
  let res = checkTail false root
  in res.ok && res.hasEffectTailCall
  where
  isSelfVar expr = case qualifiedTarget expr of
    Just target -> sanitizeName target.name == fnIdent
    Nothing -> false

  mentionsSelf expr = case unwrapTcoExpr expr of
    Var _ -> isSelfVar expr
    syn -> Syn.anySyntaxChild mentionsSelf syn

  checkTail inBind expr = case unwrapTcoExpr expr of
    EffectPure val ->
      { ok: not (mentionsSelf val), hasEffectTailCall: false }
    EffectBind _ _ rhs tailBody ->
      if mentionsSelf rhs then { ok: false, hasEffectTailCall: false }
      else checkTail true tailBody
    EffectDefer inner ->
      if inBind then { ok: false, hasEffectTailCall: false }
      else checkTail inBind inner
    Let _ _ rhs inner ->
      if mentionsSelf rhs then { ok: false, hasEffectTailCall: false }
      else if inBind && hasBranchOutsideEffect inner then { ok: false, hasEffectTailCall: false }
      else checkTail inBind inner
    Branch cases fb ->
      let
        condOk = all (\(Pair c _) -> not (mentionsSelf c)) cases
        branchRes = map (\(Pair _ b) -> checkTail inBind b) (NEA.toArray cases)
        fbRes = checkTail inBind fb
        allRes = Array.snoc branchRes fbRes
      in
        { ok: condOk && all _.ok allRes
        , hasEffectTailCall: any _.hasEffectTailCall allRes
        }
    Fail _ ->
      { ok: true, hasEffectTailCall: false }
    App _ _ ->
      let
        Tuple head spine = collectGoSpine expr
        args = getGoSpineArgs spine
      in
        if isSelfVar head && Array.length args == arity && all (not <<< mentionsSelf) args then
          { ok: true, hasEffectTailCall: inBind }
        else
          { ok: false, hasEffectTailCall: false }
    _ ->
      { ok: false, hasEffectTailCall: false }

  hasBranchOutsideEffect expr = case unwrapTcoExpr expr of
    Branch _ _ -> true
    Let _ _ _ inner -> hasBranchOutsideEffect inner
    EffectDefer _ -> true
    _ -> false

-- When a 1-argument self-recursive worker over a nullable pointer ADT returns
-- a pure scalar constant immediately on `param == nil`, guard direct self-calls
-- on pure pointer reads (`v.Fi` or local vars) with a local nil check so empty
-- leaf children skip function-call and stack-check overhead entirely.
guardNullableSelfCalls :: String -> Parameters -> Array GoExpr -> Array GoExpr
guardNullableSelfCalls workerName params stmts = case params of
  [ Tuple paramName (TypeStructPointer _) ] ->
    case findNullConstReturn paramName stmts of
      Just constVal -> rewriteStmts constVal stmts
      Nothing -> stmts
  _ -> stmts
  where
  findNullConstReturn paramName xs =
    case xs of
      [ GoRaw { text: declText }, GoIfElse cond [ GoMutate lhs constVal ] _, GoReturn (GoVar tmpVar) ]
        | String.contains (Pattern ("var " <> tmpVar <> " ")) declText
        , lhs == tmpVar
        , isNullParamCond paramName cond
        , isPureConstantExpr constVal ->
            Just constVal
      [ GoRaw { text: declText }, GoIfElse cond _ [ GoMutate lhs constVal ], GoReturn (GoVar tmpVar) ]
        | String.contains (Pattern ("var " <> tmpVar <> " ")) declText
        , lhs == tmpVar
        , isNonNullParamCond paramName cond
        , isPureConstantExpr constVal ->
            Just constVal
      _ -> do
        decl <- Array.index xs 0
        open <- Array.index xs 1
        firstIf <- Array.index xs 2
        endLabel <- Array.index xs (Array.length xs - 2)
        ret <- Array.last xs
        tmpVar <- case ret of
          GoReturn (GoVar v) -> Just v
          _ -> Nothing
        label <- case endLabel of
          GoRaw { text } -> String.stripSuffix (Pattern ":") text
          _ -> Nothing
        case decl, open, firstIf of
          GoRaw { text: declText }, GoRaw { text: "{" }, GoIfElse cond [ GoMutate lhs constVal, GoRaw { text: gotoText } ] []
            | String.contains (Pattern ("var " <> tmpVar <> " ")) declText
            , lhs == tmpVar
            , gotoText == "goto " <> label
            , isNullParamCond paramName cond
            , isPureConstantExpr constVal ->
                Just constVal
          _, _, _ -> Nothing

  isNullParamCond paramName = case _ of
    GoRaw { text } -> text == "(" <> paramName <> " == nil)"
    GoBinOp "==" (GoVar v) (GoRaw { text: "nil" }) -> v == paramName
    _ -> false

  isNonNullParamCond paramName = case _ of
    GoRaw { text } -> text == "(" <> paramName <> " != nil)"
    GoBinOp "!=" (GoVar v) (GoRaw { text: "nil" }) -> v == paramName
    _ -> false

  isPureCheapPtrArg = case _ of
    GoVar _ -> true
    GoStructAccess (GoVar _) _ -> true
    GoConstructorAccess (GoVar _) _ _ _ true -> true
    _ -> false

  rewriteStmts constVal = Array.concatMap (rewriteStmt constVal)

  rewriteStmt constVal = case _ of
    GoAssign lhs (GoCall (GoRef (SymbolReference sym)) [ arg ])
      | sym.name == workerName && isPureCheapPtrArg arg ->
          let tmp = "__nc_" <> lhs
          in
            [ GoAssign lhs constVal
            , GoIfElse (rawGo (tmp <> " := " <> printGoExpr arg <> "; " <> tmp <> " != nil"))
                [ GoMutate lhs (GoCall (GoRef (SymbolReference sym)) [ GoVar tmp ]) ] []
            ]
    GoIfElse cond t f -> [ GoIfElse cond (rewriteStmts constVal t) (rewriteStmts constVal f) ]
    GoBlock inner -> [ GoBlock (rewriteStmts constVal inner) ]
    other -> [ other ]

-- Unwrap a trailing zero-argument IIFE `return func() T { stmts }()` in a
-- non-recursive worker when its statements introduce no local bindings or loop
-- labels. Go's inliner penalizes functions containing closure literals (+57
-- cost), so unwrapping restores direct inlining of tiny guarded fast paths.
flattenTailReturn :: Array GoExpr -> Array GoExpr
flattenTailReturn stmts = case Array.unsnoc stmts of
  Just { init, last: GoReturn (GoCall (GoFuncBlock [] innerStmts _) []) }
    | Array.all isDeclFreeStmt innerStmts -> init <> innerStmts
  Just { init, last: GoReturn (GoCall (GoFuncLit [] innerStmts innerRet _) []) }
    | Array.all isDeclFreeStmt innerStmts -> init <> innerStmts <> [ GoReturn innerRet ]
  _ -> stmts
  where
  isDeclFreeStmt = case _ of
    GoReturn _ -> true
    GoMutate _ _ -> true
    GoRaw { text } -> not (String.contains (Pattern ":=") text || String.contains (Pattern "var ") text)
    GoIfElse _ t f -> Array.all isDeclFreeStmt t && Array.all isDeclFreeStmt f
    GoBlock inner -> Array.all isDeclFreeStmt inner
    _ -> false

-- A scalar indexed fold can read either representation directly. Keep the
-- public Value wrapper on its original Value buffer instead of first copying
-- it into the native worker's array. Admission is shared with the fold emitter.
indexedWrapper :: TranslateExpr -> ExprContext -> Parameters -> TcoExpr -> Maybe GoExpr
indexedWrapper translate context params body = case params of
  [ Tuple name (TypeNativeArray TypeInt64) ] -> do
    let
      boxedContext = context { bound = bindParameters [ Tuple name TypeValue ] Map.empty }
      Tuple function spine = collectGoSpine body
    result <- case ArrayProducerFold.emitIndexedFoldLanes translate boxedContext 0 function (getGoSpineArgs spine) of
      Just r -> Just r
      Nothing -> ArrayIndexedFold.emit translate boxedContext 0 function (getGoSpineArgs spine)
    pure (GoCall (GoVar "gopurs_runtime.Func")
      [ GoFuncLit [ Tuple name TypeValue ] (flattenStmts result.stmts)
          (boxGoExpr context.codegenStateRef context.modNameStr result.expr result.exprType) TypeValue ])
  _ -> Nothing

elementaryIterWrapper :: ExprContext -> TcoExpr -> Array String -> TcoExpr -> Maybe GoExpr
elementaryIterWrapper workerContext val args body = case extractExprFuncType (getExprType val), args of
  Just sig, [ _, _ ] | FunctionFusion.isEndoIteratorType (Just sig) ->
    if FunctionFusion.isZeroIterator args body then
      Just (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue") [ GoCall (GoVar "int64") [ GoInt 0 ] ])
    else if FunctionFusion.isOneIterator args body then
      Just (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue") [ GoCall (GoVar "int64") [ GoInt 1 ] ])
    else Nothing
  Just sig, [ nParam, fParam, xParam ]
    | FunctionFusion.isEndoIteratorType (extractExprFuncType (functionResultAfter 1 sig)) ->
      case FunctionFusion.countedSuccOperand workerContext [ fParam, xParam ] body of
        Just (Tuple nExpr outerFirst) ->
          let slowName = if outerFirst then "SuccCountedIterOuterSlow" else "SuccCountedIterInnerSlow"
          in Just $ GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
            [ GoFuncBlock [ Tuple nParam TypeValue ]
                [ GoIfElse
                    (GoBinOp "&&"
                      (GoBinOp "==" (GoStructAccess nExpr "Type") (GoSelector (GoVar "gopurs_runtime") "TypeCountedIntIter"))
                      (GoBinOp "<" (GoCall (GoVar "uint64") [ GoStructAccess nExpr "IntVal" ]) (GoBinOp "<<" (GoInt 1) (GoInt 62))))
                    [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue")
                        [ GoBinOp "+" (GoStructAccess nExpr "IntVal") (GoCall (GoVar "int64") [ GoInt 1 ]) ]) ]
                    []
                , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") slowName) [ nExpr ])
                ] TypeValue
            ]
        Nothing -> Nothing
  Just sig, [ mParam, nParam, fParam, xParam ]
    | FunctionFusion.isEndoIteratorType (extractExprFuncType (functionResultAfter 2 sig)) ->
      case FunctionFusion.countedCompositionOperands workerContext [ fParam, xParam ] body of
        Just (Tuple mExpr nExpr) ->
          Just $ GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
            [ GoFuncBlock [ Tuple mParam TypeValue, Tuple nParam TypeValue ]
                [ GoIfElse
                    (GoBinOp "&&"
                      (GoBinOp "&&"
                        (GoBinOp "==" (GoStructAccess mExpr "Type") (GoSelector (GoVar "gopurs_runtime") "TypeCountedIntIter"))
                        (GoBinOp "==" (GoStructAccess nExpr "Type") (GoSelector (GoVar "gopurs_runtime") "TypeCountedIntIter")))
                      (GoBinOp "<"
                        (GoCall (GoVar "uint64") [ GoBinOp "|" (GoStructAccess mExpr "IntVal") (GoStructAccess nExpr "IntVal") ])
                        (GoBinOp "<<" (GoInt 1) (GoInt 31))))
                    [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue")
                        [ GoBinOp "*" (GoStructAccess mExpr "IntVal") (GoStructAccess nExpr "IntVal") ]) ]
                    []
                , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "ComposeCountedIntIteratorsSlow") [ mExpr, nExpr ])
                ] TypeValue
            ]
        Nothing -> case FunctionFusion.countedAdditionOperands workerContext [ fParam, xParam ] body of
          Just (Tuple mExpr nExpr) ->
            Just $ GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
              [ GoFuncBlock [ Tuple mParam TypeValue, Tuple nParam TypeValue ]
                  [ GoIfElse
                      (GoBinOp "&&"
                        (GoBinOp "&&"
                          (GoBinOp "==" (GoStructAccess mExpr "Type") (GoSelector (GoVar "gopurs_runtime") "TypeCountedIntIter"))
                          (GoBinOp "==" (GoStructAccess nExpr "Type") (GoSelector (GoVar "gopurs_runtime") "TypeCountedIntIter")))
                        (GoBinOp "<"
                          (GoCall (GoVar "uint64") [ GoBinOp "|" (GoStructAccess mExpr "IntVal") (GoStructAccess nExpr "IntVal") ])
                          (GoBinOp "<<" (GoInt 1) (GoInt 62))))
                      [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue")
                          [ GoBinOp "+" (GoStructAccess mExpr "IntVal") (GoStructAccess nExpr "IntVal") ]) ]
                      []
                  , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "AddCountedIntIteratorsSlow") [ mExpr, nExpr ])
                  ] TypeValue
              ]
          Nothing -> Nothing
  _, _ -> Nothing

comparingWrapper :: ExprContext -> Set String -> String -> Parameters -> GoType -> TcoExpr -> Maybe GoExpr
comparingWrapper { codegenStateRef, modNameStr } moduleBindingNames name params resultType body
  | modNameStr /= "Data_Ord" = Nothing
  | name == "comparing" = case params of
      [ Tuple p0 t0, Tuple p1 t1, Tuple p2 t2, Tuple p3 t3 ] ->
        let
          call = GoCall (GoRef (SymbolReference (generated modNameStr ("Call_" <> modNameStr <> "_" <> name))))
            [ coerceGoExpr codegenStateRef modNameStr (GoVar (p0 <> "_box")) TypeValue t0
            , coerceGoExpr codegenStateRef modNameStr (GoVar (p1 <> "_box")) TypeValue t1
            , coerceGoExpr codegenStateRef modNameStr (GoVar (p2 <> "_box")) TypeValue t2
            , coerceGoExpr codegenStateRef modNameStr (GoVar (p3 <> "_box")) TypeValue t3
            ]
          boxed = boxGoExpr codegenStateRef modNameStr call resultType
          cmpFn = GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
            [ GoFuncLit [ Tuple (p2 <> "_box") TypeValue, Tuple (p3 <> "_box") TypeValue ] [] boxed TypeValue ]
          ordChecks = Array.catMaybes
            [ if Set.member "ordInt" moduleBindingNames then
                Just (GoIfElse (rawGo (p0 <> "_box.UnsafePtr == Get_Data_Ord_ordInt().UnsafePtr"))
                  [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData")
                      [ GoVar "_cmp", rawGo ("gopurs_runtime.ComparingKeyInt{Project: " <> p1 <> "_box}") ]) ] [])
              else Nothing
            , if Set.member "ordString" moduleBindingNames then
                Just (GoIfElse (rawGo (p0 <> "_box.UnsafePtr == Get_Data_Ord_ordString().UnsafePtr"))
                  [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData")
                      [ GoVar "_cmp", rawGo ("gopurs_runtime.ComparingKeyString{Project: " <> p1 <> "_box}") ]) ] [])
              else Nothing
            , if Set.member "ordNumber" moduleBindingNames then
                Just (GoIfElse (rawGo (p0 <> "_box.UnsafePtr == Get_Data_Ord_ordNumber().UnsafePtr"))
                  [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData")
                      [ GoVar "_cmp", rawGo ("gopurs_runtime.ComparingKeyFloat{Project: " <> p1 <> "_box}") ]) ] [])
              else Nothing
            ]
          guardStmts =
            if Array.null ordChecks then []
            else [ GoIfElse (rawGo (p0 <> "_box.UnsafePtr != nil")) ordChecks [] ]
        in Just $ GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
          [ GoFuncBlock [ Tuple (p0 <> "_box") TypeValue, Tuple (p1 <> "_box") TypeValue ]
              ([ GoAssign "_cmp" cmpFn ] <> guardStmts <> [ GoReturn (GoVar "_cmp") ]) TypeValue
          ]
      _ -> Nothing
  | String.indexOf (Pattern "comparing__") name == Just 0 = case params of
      [ Tuple p0 t0, Tuple p1 t1, Tuple p2 t2 ] -> do
        keyTag <- comparingOrdTag body
        let
          call = GoCall (GoRef (SymbolReference (generated modNameStr ("Call_" <> modNameStr <> "_" <> name))))
            [ coerceGoExpr codegenStateRef modNameStr (GoVar (p0 <> "_box")) TypeValue t0
            , coerceGoExpr codegenStateRef modNameStr (GoVar (p1 <> "_box")) TypeValue t1
            , coerceGoExpr codegenStateRef modNameStr (GoVar (p2 <> "_box")) TypeValue t2
            ]
          boxed = boxGoExpr codegenStateRef modNameStr call resultType
          cmpFn = GoCall (GoSelector (GoVar "gopurs_runtime") "Func2")
            [ GoFuncLit [ Tuple (p1 <> "_box") TypeValue, Tuple (p2 <> "_box") TypeValue ] [] boxed TypeValue ]
        pure $ GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
          [ GoFuncBlock [ Tuple (p0 <> "_box") TypeValue ]
              [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData")
                  [ cmpFn, rawGo ("gopurs_runtime." <> keyTag <> "{Project: " <> p0 <> "_box}") ]) ] TypeValue
          ]
      _ -> Nothing
  | otherwise = Nothing

comparingOrdTag :: TcoExpr -> Maybe String
comparingOrdTag expr =
  let Tuple fn spine = collectGoSpine expr
      args = getGoSpineArgs spine
  in case unwrapTcoExpr fn, args of
    Accessor dict (GetProp "compare"), [ _, _ ] -> ordDictTag dict
    _, [ dict, _, _ ] -> case qualifiedTarget fn of
      Just t | (t.mbMod == Nothing || t.mbMod == Just (ModuleName "Data.Ord")) && t.name == "compare" -> ordDictTag dict
      _ -> Nothing
    _, [ lt, eq, gt, _, _ ] | isOrdering "LT" lt && isOrdering "EQ" eq && isOrdering "GT" gt -> case qualifiedTarget fn of
      Just t | t.mbMod == Nothing || t.mbMod == Just (ModuleName "Data.Ord") -> case t.name of
        "ordIntImpl" -> Just "ComparingKeyInt"
        "ordStringImpl" -> Just "ComparingKeyString"
        "ordNumberImpl" -> Just "ComparingKeyFloat"
        _ -> Nothing
      _ -> Nothing
    _, _ -> Nothing
  where
  isOrdering expected e = case unwrapTcoExpr e of
    CtorSaturated (Qualified (Just (ModuleName "Data.Ordering")) (Ident n)) _ _ _ [] -> n == expected
    Var (Qualified (Just (ModuleName "Data.Ordering")) (Ident n)) -> n == expected
    _ -> false
  ordDictTag d = case qualifiedTarget d of
    Just t | t.mbMod == Nothing || t.mbMod == Just (ModuleName "Data.Ord") -> case t.name of
      "ordInt" -> Just "ComparingKeyInt"
      "ordString" -> Just "ComparingKeyString"
      "ordNumber" -> Just "ComparingKeyFloat"
      _ -> Nothing
    _ -> Nothing

-- Module wrappers group up to ten arguments; larger arities keep unary layers.
-- LocalWorkers and anonymous closures retain their own grouping policies.
boxedWrapper :: ExprContext -> String -> Parameters -> GoType -> GoExpr
boxedWrapper { codegenStateRef, modNameStr } name params resultType =
  let
    workerRef = GoRef (SymbolReference (generated modNameStr ("Call_" <> modNameStr <> "_" <> name)))
    arity = Array.length params
    funcMethod = if arity == 1 then "Func" else "Func" <> show arity
    allBoxed = resultType == TypeValue && all (\(Tuple _ ty) -> ty == TypeValue) params
  in
    if arity >= 1 && arity <= 10 && allBoxed then
      GoCall (GoSelector (GoVar "gopurs_runtime") funcMethod) [ workerRef ]
    else
      let
        wrapperParams = map (\(Tuple param _) -> param <> "_box") params
        call = GoCall workerRef
          (map (\(Tuple param ty) -> coerceGoExpr codegenStateRef modNameStr (GoVar (param <> "_box")) TypeValue ty) params)
        boxed = boxGoExpr codegenStateRef modNameStr call resultType
      in
        if arity <= 10 then
          GoCall (GoSelector (GoVar "gopurs_runtime") funcMethod) [ GoFuncLit (map (\param -> Tuple param TypeValue) wrapperParams) [] boxed TypeValue ]
        else Array.foldr
          (\param inner -> GoCall (GoSelector (GoVar "gopurs_runtime") "Func")
            [ GoFuncLit [ Tuple param TypeValue ] [] inner TypeValue ])
          boxed wrapperParams
