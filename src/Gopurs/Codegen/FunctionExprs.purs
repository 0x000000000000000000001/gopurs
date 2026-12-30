module Gopurs.Codegen.FunctionExprs
  ( abstraction
  , uncurriedAbstraction
  , effectAbstraction
  ) where

import Prelude
import Gopurs.Ast.GoSymbol (generated)
import Data.Array as Array
import Data.Array.NonEmpty (NonEmptyArray, toArray)
import Data.Array.NonEmpty as NonEmptyArray
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Set (Set)
import Data.Set as Set
import Data.Tuple (Tuple(..), fst, snd)
import Effect.Ref as Ref
import Effect.Unsafe (unsafePerformEffect)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs)
import Gopurs.Codegen.ChurchSumExprs as ChurchSumExprs
import Gopurs.Codegen.CodegenState (CodegenMetadata)
import Gopurs.Codegen.ExprAnalysis (FunctionType, extractExprFuncType, extractFuncType, functionResultAfter, getExprType, unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, ExprResult, LocalEnv, TranslateExpr, StmtTree(..), bindParameters, childContext, flattenStmts, isDeferredCellName)
import Gopurs.Opt.Fusion.FunctionFusion as FunctionFusion
import Gopurs.Ast.GoAst (rawGo, GoExpr(..), GoDecl(..), GoType(..))
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr)
import Gopurs.Ast.GoFunctions (Parameters, curriedFunction, hasNativeRecordArgument)
import Gopurs.Ast.GoTypes (goTypeOf)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoAnalysis(..), TcoExpr(..), TcoRef(..))
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendSyntax(..), Level(..), Pair(..))

abstraction :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> NonEmptyArray (Tuple (Maybe Ident) Level) -> TcoExpr -> ExprResult
abstraction translate context@{ codegenStateRef, modNameStr, mbExpectedExprType, mbExpectedGoType } nextId tcoExpr args body =
  let
    grouped = collectCurriedAbs args body
    consumed = NonEmptyArray.length grouped.args
    mbFuncTy = functionTypeOrExpected (extractFuncType tcoExpr) mbExpectedExprType

    -- A computation may still separate us from further lambdas.
    -- Consume only the parameters actually collected, not the full
    -- flattened function type's argument list.
    mbBodyType = case mbFuncTy of
      Just signature | consumed <= Array.length signature.fArgs -> Just (functionResultAfter consumed signature)
      _ -> Nothing

    paramsWithTypes = boxedParameters (toArray grouped.args)
    params = map fst paramsWithTypes
  in
    case ChurchSumExprs.tryInjection translate context nextId tcoExpr grouped.args grouped.body of
      Just injected -> injected
      Nothing -> case mbExpectedGoType of
        Just targetTy@(TypeFunc expectedArgs expectedRet) | consumed == Array.length expectedArgs ->
          let
            nativeParams = Array.zipWith Tuple params expectedArgs
            hoisted = hoistFieldCaptures translate context nextId (Set.fromFoldable params) grouped.body
            nativeRes = translate
              ((closureContext (context { bound = hoisted.bound }) nativeParams mbBodyType) { mbExpectedGoType = Just expectedRet })
              hoisted.nextId hoisted.body
            retExpr = coerceGoExpr codegenStateRef modNameStr nativeRes.expr nativeRes.exprType expectedRet
          in
            { stmts: hoisted.stmts
            , expr: GoFuncLit nativeParams (flattenStmts nativeRes.stmts) retExpr expectedRet
            , exprType: targetTy
            , nextId: nativeRes.nextId
            }
        _ ->
          let
            hoisted = hoistFieldCaptures translate context nextId (Set.fromFoldable params) grouped.body
            res = boxedAbstraction translate (context { bound = hoisted.bound }) hoisted.nextId (grouped { body = hoisted.body }) consumed mbFuncTy mbBodyType paramsWithTypes params
          in res { stmts = hoisted.stmts <> res.stmts }

boxedAbstraction :: TranslateExpr -> ExprContext -> Int -> { args :: NonEmptyArray (Tuple (Maybe Ident) Level), body :: TcoExpr } -> Int -> Maybe FunctionType -> Maybe ExprType -> Parameters -> Array String -> ExprResult
boxedAbstraction translate context@{ codegenStateRef, metadata, modNameStr } nextId grouped consumed mbFuncTy mbBodyType paramsWithTypes params =
  let
    -- Anonymous curried closures group by five. Do not substitute the module
    -- wrapper's ten-argument policy or cross a computation between lambdas.
    buildFunc :: Array String -> GoExpr -> GoExpr
    buildFunc ps innerExpr =
      let
        len = Array.length ps
        bodyStmts = case innerExpr of
          GoBlock stmts -> stmts
          _ -> [ GoReturn innerExpr ]
      in
        if len == 1 then
          GoCall (GoSelector (GoVar "gopurs_runtime") "Func") [ GoFuncBlock [ Tuple (fromMaybe "" (Array.index ps 0)) TypeValue ] bodyStmts TypeValue ]
        else if len >= 2 && len <= 5 then
          let
            goParams = map (\p -> Tuple p TypeValue) ps
          in
            GoCall (GoSelector (GoVar "gopurs_runtime") ("Func" <> show len)) [ GoFuncBlock goParams bodyStmts TypeValue ]
        else
          let
            chunk = Array.take 5 ps
            rest = Array.drop 5 ps
          in
            buildFunc chunk (buildFunc rest innerExpr)

    emitBoxedBody :: Unit -> { resBody :: ExprResult, funcExpr :: GoExpr }
    emitBoxedBody _ =
      let
        resBody = translate (closureContext context paramsWithTypes mbBodyType) nextId grouped.body
        funcExpr = buildFunc params (GoBlock (flattenStmts resBody.stmts <> [ GoReturn (boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType) ]))
      in
        { resBody, funcExpr }

    -- A second entry point uses the exact TAST argument representation. Its
    -- result stays Value so consumers polymorphic in that result can use it.
    -- Small leaf bodies emit independent boxed and native bodies; larger or
    -- nested abstractions translate once into a shared native function so
    -- nested lambdas stay linear instead of blowing up as 2^depth.
    nativeTypes = case mbFuncTy of
      Just signature | consumed <= Array.length signature.fArgs ->
        map (goTypeOf metadata modNameStr)
          (Array.take consumed signature.fArgs)
      _ -> []
    hasRecArg = hasNativeRecordArgument nativeTypes
    mbNativeRetRec = nativeRetRecordType metadata modNameStr hasRecArg grouped.body mbBodyType
  in
    if consumed <= 5 && hasRecArg then
      case mbNativeRetRec of
        Just retRecTy ->
          let
            nativeParams = Array.zipWith Tuple params nativeTypes
            nativeBody = translate ((closureContext context nativeParams mbBodyType) { mbExpectedGoType = Just retRecTy }) nextId grouped.body
          in
            if nativeBody.exprType == retRecTy then
              let
                unboxedVar = "__unboxed_fn_" <> show nativeBody.nextId
                nativeVar = "__native_fn_" <> show (nativeBody.nextId + 1)
                unboxedFunction = GoFuncLit nativeParams (flattenStmts nativeBody.stmts) nativeBody.expr retRecTy
                forwardArgs = map GoVar params
                nativeFunction = GoFuncLit nativeParams []
                  (boxGoExpr codegenStateRef modNameStr (GoCall (GoVar unboxedVar) forwardArgs) retRecTy)
                  TypeValue
                unboxedArgs = Array.zipWith (\p ty -> coerceGoExpr codegenStateRef modNameStr (GoVar p) TypeValue ty) params nativeTypes
                boxedWrapper = buildFunc params (GoBlock [ GoReturn (GoCall (GoVar nativeVar) unboxedArgs) ])
                expr = GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionDataPair")
                  [ boxedWrapper, GoVar nativeVar, GoVar unboxedVar ]
              in
                { stmts: StmtLeaf (GoAssign unboxedVar unboxedFunction) <> StmtLeaf (GoAssign nativeVar nativeFunction)
                , expr
                , exprType: TypeValue
                , nextId: nativeBody.nextId + 2
                }
            else
              let
                nativeFunction = GoFuncLit nativeParams (flattenStmts nativeBody.stmts)
                  (boxGoExpr codegenStateRef modNameStr nativeBody.expr nativeBody.exprType) TypeValue
                nativeVar = "__native_fn_" <> show nativeBody.nextId
                unboxedArgs = Array.zipWith (\p ty -> coerceGoExpr codegenStateRef modNameStr (GoVar p) TypeValue ty) params nativeTypes
                boxedWrapper = buildFunc params (GoBlock [ GoReturn (GoCall (GoVar nativeVar) unboxedArgs) ])
                expr = GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ boxedWrapper, GoVar nativeVar ]
              in
                { stmts: StmtLeaf (GoAssign nativeVar nativeFunction), expr, exprType: TypeValue, nextId: nativeBody.nextId + 1 }
        Nothing ->
          if isSmallLeafTcoExpr 20 grouped.body then
            let
              { resBody, funcExpr } = emitBoxedBody unit
              nativeParams = Array.zipWith Tuple params nativeTypes
              nativeBody = translate (closureContext context nativeParams mbBodyType) resBody.nextId grouped.body
              nativeFunction = GoFuncLit nativeParams (flattenStmts nativeBody.stmts)
                (boxGoExpr codegenStateRef modNameStr nativeBody.expr nativeBody.exprType) TypeValue
              expr = GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ funcExpr, nativeFunction ]
            in
              { stmts: StmtEmpty, expr, exprType: TypeValue, nextId: nativeBody.nextId }
          else
            let
              nativeParams = Array.zipWith Tuple params nativeTypes
              nativeBody = translate (closureContext context nativeParams mbBodyType) nextId grouped.body
              nativeFunction = GoFuncLit nativeParams (flattenStmts nativeBody.stmts)
                (boxGoExpr codegenStateRef modNameStr nativeBody.expr nativeBody.exprType) TypeValue
              nativeVar = "__native_fn_" <> show nativeBody.nextId
              unboxedArgs = Array.zipWith (\p ty -> coerceGoExpr codegenStateRef modNameStr (GoVar p) TypeValue ty) params nativeTypes
              boxedWrapper = buildFunc params (GoBlock [ GoReturn (GoCall (GoVar nativeVar) unboxedArgs) ])
              expr = GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ boxedWrapper, GoVar nativeVar ]
            in
              { stmts: StmtLeaf (GoAssign nativeVar nativeFunction), expr, exprType: TypeValue, nextId: nativeBody.nextId + 1 }
    else if consumed <= 5 && case mbNativeRetRec of
      Just _ -> true
      Nothing -> false then
      case mbNativeRetRec of
        Just retRecTy ->
          let
            nativeBody = translate ((closureContext context paramsWithTypes mbBodyType) { mbExpectedGoType = Just retRecTy }) nextId grouped.body
          in
            if nativeBody.exprType == retRecTy then
              let
                unboxedVar = "__unboxed_fn_" <> show nativeBody.nextId
                unboxedFunction = GoFuncLit paramsWithTypes (flattenStmts nativeBody.stmts) nativeBody.expr retRecTy
                boxedWrapper = buildFunc params
                  (GoBlock [ GoReturn (boxGoExpr codegenStateRef modNameStr (GoCall (GoVar unboxedVar) (map GoVar params)) retRecTy) ])
                expr = GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ boxedWrapper, GoVar unboxedVar ]
              in
                { stmts: StmtLeaf (GoAssign unboxedVar unboxedFunction), expr, exprType: TypeValue, nextId: nativeBody.nextId + 1 }
            else
              let
                funcExpr = buildFunc params (GoBlock (flattenStmts nativeBody.stmts <> [ GoReturn (boxGoExpr codegenStateRef modNameStr nativeBody.expr nativeBody.exprType) ]))
              in
                { stmts: StmtEmpty, expr: funcExpr, exprType: TypeValue, nextId: nativeBody.nextId }
        Nothing ->
          let { resBody, funcExpr } = emitBoxedBody unit
          in { stmts: StmtEmpty, expr: funcExpr, exprType: TypeValue, nextId: resBody.nextId }
    else if consumed == 1 && nativeTypes == [ TypeInt64 ] && mbBodyType == Just Int then
      case Array.index params 0 >>= \p -> FunctionFusion.intAddFuncDelta context p grouped.body of
        Just deltaExpr ->
          { stmts: StmtEmpty
          , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "IntAddFunc") [ deltaExpr ]
          , exprType: TypeValue
          , nextId
          }
        Nothing ->
          let
            nativeParams = Array.zipWith Tuple params nativeTypes
            nativeBody = translate ((closureContext context nativeParams mbBodyType) { mbExpectedGoType = Just TypeInt64 }) nextId grouped.body
            nativeFunction = GoFuncLit nativeParams (flattenStmts nativeBody.stmts)
              (coerceGoExpr codegenStateRef modNameStr nativeBody.expr nativeBody.exprType TypeInt64) TypeInt64
            p0 = fromMaybe "_" (Array.index params 0)
            nativeVar = "__native_fn_" <> show nativeBody.nextId
            boxedWrapper = buildFunc params
              (GoBlock [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Int")
                [ GoCall (GoVar nativeVar) [ coerceGoExpr codegenStateRef modNameStr (GoVar p0) TypeValue TypeInt64 ] ]) ])
            expr = GoCall (GoSelector (GoVar "gopurs_runtime") "WithFunctionData") [ boxedWrapper, GoVar nativeVar ]
          in
            { stmts: StmtLeaf (GoAssign nativeVar nativeFunction), expr, exprType: TypeValue, nextId: nativeBody.nextId + 1 }
    else if consumed == 2 && FunctionFusion.isEndoIteratorType mbFuncTy then
      case FunctionFusion.countedWorkerCallCount context params grouped.body of
        Just countExpr ->
          let
            { resBody, funcExpr } = emitBoxedBody unit
            expr = GoCall (GoFuncBlock []
              [ GoIfElse (GoBinOp ">=" countExpr (GoCall (GoVar "int64") [ GoInt 0 ]))
                  [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue") [ countExpr ]) ]
                  []
              , GoReturn funcExpr
              ] TypeValue) []
          in
            { stmts: StmtEmpty, expr, exprType: TypeValue, nextId: resBody.nextId }
        Nothing ->
          if FunctionFusion.isZeroIterator params grouped.body then
            { stmts: StmtEmpty
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue") [ GoCall (GoVar "int64") [ GoInt 0 ] ]
            , exprType: TypeValue
            , nextId
            }
          else if FunctionFusion.isOneIterator params grouped.body then
            { stmts: StmtEmpty
            , expr: GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue") [ GoCall (GoVar "int64") [ GoInt 1 ] ]
            , exprType: TypeValue
            , nextId
            }
          else case FunctionFusion.countedSuccOperand context params grouped.body of
            Just (Tuple nExpr outerFirst) ->
              let
                slowName = if outerFirst then "SuccCountedIterOuterSlow" else "SuccCountedIterInnerSlow"
                expr = GoCall (GoFuncBlock []
                  [ GoIfElse
                      (GoBinOp "&&"
                        (GoBinOp "==" (GoStructAccess nExpr "Type") (GoSelector (GoVar "gopurs_runtime") "TypeCountedIntIter"))
                        (GoBinOp "<" (GoCall (GoVar "uint64") [ GoStructAccess nExpr "IntVal" ]) (GoBinOp "<<" (GoInt 1) (GoInt 62))))
                      [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "CountedIntIteratorValue")
                          [ GoBinOp "+" (GoStructAccess nExpr "IntVal") (GoCall (GoVar "int64") [ GoInt 1 ]) ]) ]
                      []
                  , GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") slowName) [ nExpr ])
                  ] TypeValue) []
              in
                { stmts: StmtEmpty, expr, exprType: TypeValue, nextId }
            Nothing -> case FunctionFusion.countedCompositionOperands context params grouped.body of
              Just (Tuple mExpr nExpr) ->
                let
                  expr = GoCall (GoFuncBlock []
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
                    ] TypeValue) []
                in
                  { stmts: StmtEmpty, expr, exprType: TypeValue, nextId }
              Nothing -> case FunctionFusion.countedAdditionOperands context params grouped.body of
                Just (Tuple mExpr nExpr) ->
                  let
                    expr = GoCall (GoFuncBlock []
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
                      ] TypeValue) []
                  in
                    { stmts: StmtEmpty, expr, exprType: TypeValue, nextId }
                Nothing ->
                  let { resBody, funcExpr } = emitBoxedBody unit
                  in { stmts: StmtEmpty, expr: funcExpr, exprType: TypeValue, nextId: resBody.nextId }
    else
      let { resBody, funcExpr } = emitBoxedBody unit
      in { stmts: StmtEmpty, expr: funcExpr, exprType: TypeValue, nextId: resBody.nextId }

isSmallLeafTcoExpr :: Int -> TcoExpr -> Boolean
isSmallLeafTcoExpr limit root = go 0 root <= limit
  where
  go acc (TcoExpr _ syn)
    | acc > limit = acc
    | otherwise = case syn of
        Abs _ _ -> limit + 1
        UncurriedAbs _ _ -> limit + 1
        UncurriedEffectAbs _ _ -> limit + 1
        EffectDefer _ -> limit + 1
        _ -> foldl (\a child -> if a > limit then a else go a child) (acc + 1) syn

nativeRetRecordType :: CodegenMetadata -> String -> Boolean -> TcoExpr -> Maybe ExprType -> Maybe GoType
nativeRetRecordType metadata modNameStr hasRecArg body mbBodyType =
  if constructsRecordBody hasRecArg body then
    mbBodyType >>= \bt ->
      let gt = goTypeOf metadata modNameStr bt
      in if isConcreteRecordReturn gt then Just gt else Nothing
  else Nothing

isConcreteRecordReturn :: GoType -> Boolean
isConcreteRecordReturn = case _ of
  TypeRecord fields -> not (Array.null fields) && Array.all (isConcreteField <<< snd) fields
  _ -> false
  where
  isConcreteField = case _ of
    TypeGenericParam _ -> false
    TypeResults _ -> false
    TypeInterface _ -> false
    TypeStructPointer { typeArgs } -> Array.all isConcreteField typeArgs
    TypeStructValue _ fs -> Array.all isConcreteField fs
    TypeChurchSum variants slots -> Array.all (isConcreteField <<< snd) variants && Array.all isConcreteField slots
    TypeRecord fs -> Array.all (isConcreteField <<< snd) fs
    TypeNativeArray inner -> isConcreteField inner
    TypeFunc as r -> Array.all isConcreteField as && isConcreteField r
    _ -> true

constructsRecordBody :: Boolean -> TcoExpr -> Boolean
constructsRecordBody allowUpdate = go
  where
  go expr = case unwrapTcoExpr expr of
    Lit (LitRecord _) -> true
    Update _ _ -> allowUpdate
    Let _ _ _ body -> go body
    LetRec _ _ body -> go body
    Branch branches def ->
      Array.all (\(Pair _ b) -> go b) (toArray branches) && go def
    _ -> false

uncurriedAbstraction :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array (Tuple (Maybe Ident) Level) -> TcoExpr -> ExprResult
uncurriedAbstraction translate context nextId tcoExpr args body =
  case ChurchSumExprs.tryUncurriedInjection translate context nextId tcoExpr args body of
    Just injected -> injected
    Nothing -> uncurriedAbstractionDefault translate context nextId tcoExpr args body

uncurriedAbstractionDefault :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array (Tuple (Maybe Ident) Level) -> TcoExpr -> ExprResult
uncurriedAbstractionDefault translate context@{ codegenStateRef, modNameStr, depth, bound, moduleFunctions, tcoIdent, mbExpectedExprType } nextId tcoExpr args body =
  let
    mbFuncTy = functionTypeOrExpected (extractExprFuncType (getExprType tcoExpr)) mbExpectedExprType
    paramsWithTypes = boxedParameters args
    resBody = translate (closureContext context paramsWithTypes (map _.fRet mbFuncTy)) nextId body
    arity = Array.length args
  in
    if arity >= 2 && arity <= 10 then
      -- Only lift an uncurried abstraction to top-level `Call_<mod>_<topName>`
      -- when it is the direct top-level RHS of a module value with no outer
      -- locals in scope and no enclosing `Call_<mod>_<topName>` worker.
      case tcoIdent of
        Just topName | depth == 0 && Map.isEmpty bound && not (Map.member topName moduleFunctions) ->
          let
            callFuncDecl = GoFunctionDecl { name: generated modNameStr ("Call_" <> modNameStr <> "_" <> topName), params: paramsWithTypes, result: TypeValue, body: GoBlock (flattenStmts resBody.stmts <> [ GoReturn (boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType) ]) }
            funcExpr = unsafePerformEffect do
              Ref.modify_ (\r -> r { declarations = Array.snoc r.declarations callFuncDecl }) codegenStateRef
              pure $ GoCall (GoSelector (GoVar "gopurs_runtime") ("Func" <> show arity)) [ GoVar ("Call_" <> modNameStr <> "_" <> topName) ]
          in
            { stmts: StmtEmpty, expr: funcExpr, exprType: TypeValue, nextId: resBody.nextId }
        _ ->
          let
            funcExpr = GoCall (GoSelector (GoVar "gopurs_runtime") ("Func" <> show arity))
              [ GoFuncLit paramsWithTypes (flattenStmts resBody.stmts)
                  (boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType)
                  TypeValue
              ]
          in
            { stmts: StmtEmpty, expr: funcExpr, exprType: TypeValue, nextId: resBody.nextId }
    else
      let
        funcExpr = curriedFunction paramsWithTypes TypeValue
          (GoBlock (flattenStmts resBody.stmts <> [ GoReturn (boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType) ]))
      in
        { stmts: StmtEmpty, expr: funcExpr, exprType: TypeValue, nextId: resBody.nextId }

effectAbstraction :: TranslateExpr -> ExprContext -> Int -> TcoExpr -> Array (Tuple (Maybe Ident) Level) -> TcoExpr -> ExprResult
effectAbstraction translate context@{ codegenStateRef, modNameStr, mbExpectedExprType } nextId tcoExpr args body =
  let
    mbFuncTy = functionTypeOrExpected (extractExprFuncType (getExprType tcoExpr)) mbExpectedExprType
    paramsWithTypes = boxedParameters args
    resBody = translate (closureContext context paramsWithTypes (map _.fRet mbFuncTy)) nextId body
    arity = Array.length args
  in
    if arity >= 2 && arity <= 5 then
      let
        funcExpr = GoCall (GoSelector (GoVar "gopurs_runtime") ("Func" <> show arity))
          [ GoFuncLit paramsWithTypes (flattenStmts resBody.stmts)
              (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType, rawGo "gopurs_runtime.Value{}" ])
              TypeValue
          ]
      in
        { stmts: StmtEmpty, expr: funcExpr, exprType: TypeValue, nextId: resBody.nextId }

    else
      let
        funcExpr = curriedFunction paramsWithTypes TypeValue
          (GoBlock (flattenStmts resBody.stmts <> [ GoReturn (GoCall (GoSelector (GoVar "gopurs_runtime") "Apply") [ boxGoExpr codegenStateRef modNameStr resBody.expr resBody.exprType, rawGo "gopurs_runtime.Value{}" ]) ]))
      in
        { stmts: StmtEmpty, expr: funcExpr, exprType: TypeValue, nextId: resBody.nextId }

functionTypeOrExpected :: Maybe FunctionType -> Maybe ExprType -> Maybe FunctionType
functionTypeOrExpected actual expected = case actual of
  Just signature -> Just signature
  Nothing -> expected >>= extractExprFuncType

boxedParameters :: Array (Tuple (Maybe Ident) Level) -> Parameters
boxedParameters = map (\(Tuple ident level) -> Tuple (localId ident level) TypeValue)

-- Capture the outer lexical bindings, but never inherit its loop targets: a
-- deferred function body cannot jump into the loop that created the closure.
closureContext :: ExprContext -> Parameters -> Maybe ExprType -> ExprContext
closureContext context params expected = (childContext context expected)
  { bound = bindParameters params context.bound
  , mbExpectedGoType = Just TypeValue
  , options = { isTail: context.options.isTail, inEffectBlock: false }
  }

-- Hoist field projections on immutable value-struct Tuples and closed Records
-- out of closures when the struct itself is never otherwise referenced inside
-- the closure, shrinking Go closure environments and eliminating dead GC scans.
hoistFieldCaptures
  :: TranslateExpr
  -> ExprContext
  -> Int
  -> Set String
  -> TcoExpr
  -> { stmts :: StmtTree, bound :: LocalEnv, body :: TcoExpr, nextId :: Int }
hoistFieldCaptures translate context nextId paramKeys body@(TcoExpr (TcoAnalysis { usages: bodyUsages }) _) =
  let
    candidateRefs = foldl
      (\acc ref -> case ref of
        TcoLocal mbIdent lvl ->
          let k = localId mbIdent lvl
          in if Set.member k paramKeys then acc
             else case Map.lookup k context.bound of
               Just binding | isHoistableBinding binding -> Array.snoc acc ref
               _ -> acc
        _ -> acc
      )
      []
      (Map.keys bodyUsages)
  in
    if Array.null candidateRefs then
      { stmts: StmtEmpty, bound: context.bound, body, nextId }
    else
      let
        hasCandidate (TcoAnalysis { usages }) = Array.any (\ref -> Map.member ref usages) candidateRefs
        scanned = scanUses hasCandidate paramKeys { bare: Set.empty, fields: Map.empty } body
        eligible = Array.concatMap
          (\(Tuple varKey accMap) ->
            if Set.member varKey scanned.bare then []
            else case Map.lookup varKey context.bound of
              Just binding | isHoistableBinding binding ->
                map (\(Tuple accKey accExpr) -> { varKey, accKey, accExpr }) (Map.toUnfoldable accMap)
              _ -> []
          )
          (Map.toUnfoldable scanned.fields :: Array (Tuple String (Map String TcoExpr)))
      in
        if Array.null eligible then
          { stmts: StmtEmpty, bound: context.bound, body, nextId }
        else
          let
            built = foldl
              (\acc item ->
                let
                  resField = translate (childContext context Nothing) acc.nextId item.accExpr
                in case resField.stmts of
                  StmtEmpty ->
                    let
                      capLvl = Level (800000 + acc.nextId)
                      capIdent = Just (Ident ("__fcap_" <> show acc.nextId))
                      capKey = localId capIdent capLvl
                      capGoName = "__fcap_" <> show acc.nextId
                    in
                      { stmts: acc.stmts <> StmtLeaf (GoAssign capGoName resField.expr)
                      , bound: Map.insert capKey { name: capGoName, goType: resField.exprType } acc.bound
                      , repls: Map.insert (Tuple item.varKey item.accKey) (Tuple capIdent capLvl) acc.repls
                      , nextId: resField.nextId + 1
                      }
                  _ -> acc
              )
              { stmts: StmtEmpty, bound: context.bound, repls: Map.empty, nextId }
              eligible
            rewritten = if Map.isEmpty built.repls then body else rewriteUses hasCandidate paramKeys built.repls body
          in
            { stmts: built.stmts, bound: built.bound, body: rewritten, nextId: built.nextId }
  where
  isHoistableBinding binding =
    isHoistableStruct binding.goType && not (isDeferredCellName binding.name)

  isHoistableStruct = case _ of
    TypeStructValue "Data.Tuple.Tuple" _ -> true
    TypeRecord _ -> true
    _ -> false

  accessorKey = case _ of
    GetProp prop -> Just ("P:" <> prop)
    GetCtorField _ _ _ _ _ idx -> Just ("F:" <> show idx)
    _ -> Nothing

  scanUses :: (TcoAnalysis -> Boolean) -> Set String -> { bare :: Set String, fields :: Map String (Map String TcoExpr) } -> TcoExpr -> { bare :: Set String, fields :: Map String (Map String TcoExpr) }
  scanUses hasCandidate shadowed acc expr@(TcoExpr an syntax) =
    if not (hasCandidate an) then acc
    else case syntax of
      Accessor base accessor ->
        case unwrapTcoExpr base, accessorKey accessor of
          Local ident lvl, Just aKey ->
            let k = localId ident lvl
            in if Set.member k shadowed then acc
               else
                 let inner = fromMaybe Map.empty (Map.lookup k acc.fields)
                 in acc { fields = Map.insert k (Map.insert aKey expr inner) acc.fields }
          _, _ -> scanUses hasCandidate shadowed acc base
      Local ident lvl ->
        let k = localId ident lvl
        in if Set.member k shadowed then acc else acc { bare = Set.insert k acc.bare }
      Let ident lvl val inner ->
        let acc1 = scanUses hasCandidate shadowed acc val
        in scanUses hasCandidate (Set.insert (localId ident lvl) shadowed) acc1 inner
      EffectBind ident lvl val inner ->
        let acc1 = scanUses hasCandidate shadowed acc val
        in scanUses hasCandidate (Set.insert (localId ident lvl) shadowed) acc1 inner
      Abs ps inner ->
        scanUses hasCandidate (foldl (\s (Tuple i l) -> Set.insert (localId i l) s) shadowed ps) acc inner
      UncurriedAbs ps inner ->
        scanUses hasCandidate (foldl (\s (Tuple i l) -> Set.insert (localId i l) s) shadowed ps) acc inner
      UncurriedEffectAbs ps inner ->
        scanUses hasCandidate (foldl (\s (Tuple i l) -> Set.insert (localId i l) s) shadowed ps) acc inner
      LetRec lvl binds inner ->
        let shadowed' = foldl (\s (Tuple i _) -> Set.insert (localId (Just i) lvl) s) shadowed binds
            acc1 = foldl (\a (Tuple _ v) -> scanUses hasCandidate shadowed' a v) acc binds
        in scanUses hasCandidate shadowed' acc1 inner
      _ -> foldl (scanUses hasCandidate shadowed) acc syntax

  rewriteUses :: (TcoAnalysis -> Boolean) -> Set String -> Map (Tuple String String) (Tuple (Maybe Ident) Level) -> TcoExpr -> TcoExpr
  rewriteUses hasCandidate shadowed repls expr@(TcoExpr ann syntax) =
    if not (hasCandidate ann) then expr
    else case syntax of
      Accessor base accessor ->
        case unwrapTcoExpr base, accessorKey accessor of
          Local ident lvl, Just aKey ->
            let k = localId ident lvl
            in if Set.member k shadowed then TcoExpr ann (Accessor (rewriteUses hasCandidate shadowed repls base) accessor)
               else case Map.lookup (Tuple k aKey) repls of
                 Just (Tuple capIdent capLvl) -> TcoExpr ann (Local capIdent capLvl)
                 Nothing -> TcoExpr ann (Accessor (rewriteUses hasCandidate shadowed repls base) accessor)
          _, _ -> TcoExpr ann (Accessor (rewriteUses hasCandidate shadowed repls base) accessor)
      Let ident lvl val inner ->
        TcoExpr ann (Let ident lvl (rewriteUses hasCandidate shadowed repls val) (rewriteUses hasCandidate (Set.insert (localId ident lvl) shadowed) repls inner))
      EffectBind ident lvl val inner ->
        TcoExpr ann (EffectBind ident lvl (rewriteUses hasCandidate shadowed repls val) (rewriteUses hasCandidate (Set.insert (localId ident lvl) shadowed) repls inner))
      Abs ps inner ->
        let shadowed' = foldl (\s (Tuple i l) -> Set.insert (localId i l) s) shadowed ps
        in TcoExpr ann (Abs ps (rewriteUses hasCandidate shadowed' repls inner))
      UncurriedAbs ps inner ->
        let shadowed' = foldl (\s (Tuple i l) -> Set.insert (localId i l) s) shadowed ps
        in TcoExpr ann (UncurriedAbs ps (rewriteUses hasCandidate shadowed' repls inner))
      UncurriedEffectAbs ps inner ->
        let shadowed' = foldl (\s (Tuple i l) -> Set.insert (localId i l) s) shadowed ps
        in TcoExpr ann (UncurriedEffectAbs ps (rewriteUses hasCandidate shadowed' repls inner))
      LetRec lvl binds inner ->
        let shadowed' = foldl (\s (Tuple i _) -> Set.insert (localId (Just i) lvl) s) shadowed binds
        in TcoExpr ann (LetRec lvl (map (\(Tuple i v) -> Tuple i (rewriteUses hasCandidate shadowed' repls v)) binds) (rewriteUses hasCandidate shadowed' repls inner))
      _ -> TcoExpr ann (map (rewriteUses hasCandidate shadowed repls) syntax)
