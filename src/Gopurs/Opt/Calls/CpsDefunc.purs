-- Defunctionalize self-tail-recursive CPS workers whose continuation parameter
-- is only ever invoked in tail position, passed unchanged to a self tail-call,
-- or extended via a continuation lambda that tail-calls the same worker.
-- Replaces heap-allocated closure chains with a stack-backed continuation slice.
module Gopurs.Opt.Calls.CpsDefunc (worker) where

import Prelude

import Control.Alternative (guard)
import Control.Monad.State (State, get, put, runState)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable as Foldable
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..), snd)
import Gopurs.Codegen.CallAnalysis (collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, TranslateExpr, childContext, flattenStmts)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), goTypeToStr, rawGo)
import Gopurs.Ast.GoConversions (coerceGoExpr)
import Gopurs.Ast.GoFunctions (Parameters, iterationBindings)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (Ident(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendSyntax(..), Level, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type ContSite =
  { contId :: Int
  , contArgKey :: String
  , contCallArgs :: Array TcoExpr
  }

data CpsPlan
  = CpsApplyK TcoExpr
  | CpsTailSelf (Array TcoExpr)
  | CpsPushSelf (Array TcoExpr) ContSite
  | CpsBranch (Array (Tuple TcoExpr CpsPlan)) CpsPlan
  | CpsLet (Maybe Ident) Level TcoExpr CpsPlan
  | CpsFail String

type DataParam =
  { dataIdx :: Int
  , origIdx :: Int
  , name :: String
  , loopName :: String
  , goType :: GoType
  }

worker :: TranslateExpr -> ExprContext -> String -> Parameters -> GoType -> TcoExpr -> Maybe GoExpr
worker translate context name params resultType source = do
  guard (Array.length params >= 2)
  let
    indexed = Array.mapWithIndex Tuple params
    funcParams = Array.filter (\(Tuple _ (Tuple _ ty)) -> case ty of
      TypeFunc [ _ ] ret -> ret == resultType
      _ -> false) indexed
  { kIdx, kName, kArgTy } <- case funcParams of
    [ Tuple kIdx (Tuple kName (TypeFunc [ kArgTy ] _)) ] -> Just { kIdx, kName, kArgTy }
    _ -> Nothing
  let
    dataParams :: Array DataParam
    dataParams = Array.mapWithIndex
      (\dataIdx (Tuple origIdx (Tuple pName pTy)) ->
        { dataIdx, origIdx, name: pName, loopName: pName <> "_loop", goType: pTy })
      (Array.filter (\(Tuple i _) -> i /= kIdx) indexed)
  -- Require all non-continuation parameters to be non-function Go values.
  guard (Array.all (\p -> case p.goType of
    TypeFunc _ _ -> false
    _ -> true) dataParams)
  let
    arity = Array.length params
    dataParamSet = Set.fromFoldable (map _.name dataParams)
    Tuple mbPlan sites = runState (recognize context.modNameStr name arity kIdx kName dataParamSet source) []
  plan <- mbPlan
  guard (not (Array.null sites) && hasApplyK plan)
  let
    capturedParams = Array.filter (\p -> Array.any (\site -> Array.any (mentionsLocal p.name) site.contCallArgs) sites) dataParams
    multiTag = Array.length sites > 1
    loopLabel = "__cps_loop_" <> name
    applyLabel = "__cps_apply_" <> name
    stackBufVar = "__cps_buf_" <> name
    stackVar = "__cps_stack_" <> name
    valVar = "__cps_val_" <> name
    frameVar = "__cps_frame_" <> name
    kLoopName = kName <> "_loop"
    fieldDecls =
      (if multiTag then [ "Tag uint8" ] else [])
        <> Array.mapWithIndex (\i p -> "F" <> show i <> " " <> goTypeToStr p.goType) capturedParams
    frameStructType = "struct{" <> String.joinWith "; " fieldDecls <> "}"
    capturedIndexOf pName = Array.findIndex (\p -> p.name == pName) capturedParams
    makeFrameLiteral siteId =
      let
        fields =
          (if multiTag then [ "Tag: uint8(" <> show siteId <> ")" ] else [])
            <> Array.mapWithIndex (\i p -> "F" <> show i <> ": " <> p.name) capturedParams
      in rawGo (frameStructType <> "{" <> String.joinWith ", " fields <> "}")
    emitArgs ctx nid argExprs =
      let
        step acc (Tuple idx argExpr) =
          let
            r = translate (childContext ctx Nothing) acc.nextId argExpr
            targetTy = fromMaybe TypeValue (map _.goType (Array.index dataParams idx))
            coerced = coerceGoExpr context.codegenStateRef context.modNameStr r.expr r.exprType targetTy
            tmpName = "__cps_next_" <> show idx <> "_" <> show r.nextId
          in
            { stmts: acc.stmts <> flattenStmts r.stmts <> [ GoAssign tmpName coerced ]
            , tmps: Array.snoc acc.tmps tmpName
            , nextId: r.nextId + 1
            }
        res = Foldable.foldl step { stmts: [], tmps: [], nextId: nid } (Array.mapWithIndex Tuple argExprs)
        mutates = Array.zipWith (\p tmp -> GoMutate p.loopName (GoVar tmp)) dataParams res.tmps
      in { stmts: res.stmts <> mutates, nextId: res.nextId }
    emitPlan ctx nid = case _ of
      CpsApplyK valExpr ->
        let
          r = translate (childContext ctx Nothing) nid valExpr
          coerced = coerceGoExpr context.codegenStateRef context.modNameStr r.expr r.exprType kArgTy
        in
          { stmts: flattenStmts r.stmts <> [ GoMutate valVar coerced, rawGo ("goto " <> applyLabel) ]
          , nextId: r.nextId
          }
      CpsTailSelf otherArgs ->
        let argRes = emitArgs ctx nid otherArgs
        in { stmts: argRes.stmts <> [ GoContinue loopLabel ], nextId: argRes.nextId }
      CpsPushSelf otherArgs site ->
        let
          argRes = emitArgs ctx nid otherArgs
          pushStmt = GoMutate stackVar (GoCall (GoVar "append") [ GoVar stackVar, makeFrameLiteral site.contId ])
        in { stmts: [ pushStmt ] <> argRes.stmts <> [ GoContinue loopLabel ], nextId: argRes.nextId }
      CpsFail msg ->
        { stmts: [ GoCall (GoVar "panic") [ GoString msg ] ], nextId: nid }
      CpsLet ident lvl valExpr bodyPlan ->
        let
          r = translate (childContext ctx Nothing) nid valExpr
          origKey = localId ident lvl
          vName = origKey <> "_cps_" <> show r.nextId
          bound' = Map.insert origKey { name: vName, goType: r.exprType } ctx.bound
          rest = emitPlan (ctx { bound = bound' }) (r.nextId + 1) bodyPlan
        in
          { stmts: flattenStmts r.stmts <> [ GoAssign vName r.expr, GoMutate "_" (GoVar vName) ] <> rest.stmts
          , nextId: rest.nextId
          }
      CpsBranch branches defPlan ->
        let
          buildChain idx curNid = case Array.index branches idx of
            Nothing -> emitPlan ctx curNid defPlan
            Just (Tuple cond bodyPlan) ->
              let
                tc = translate (childContext ctx Nothing) curNid cond
                tb = emitPlan ctx tc.nextId bodyPlan
                elseRes = buildChain (idx + 1) tb.nextId
                condBool = coerceGoExpr context.codegenStateRef context.modNameStr tc.expr tc.exprType TypeBool
              in
                { stmts: flattenStmts tc.stmts <> [ GoIfElse condBool tb.stmts elseRes.stmts ]
                , nextId: elseRes.nextId
                }
        in buildChain 0 nid
    emitPopSite nid site =
      let
        frameBound = Foldable.foldl
          (\b p -> case capturedIndexOf p.name of
            Just fi -> Map.insert p.name { name: frameVar <> ".F" <> show fi, goType: p.goType } b
            Nothing -> b)
          Map.empty
          dataParams
        popBound = Map.insert site.contArgKey { name: valVar, goType: kArgTy } frameBound
        argRes = emitArgs (context { bound = popBound }) nid site.contCallArgs
      in { stmts: argRes.stmts <> [ GoContinue loopLabel ], nextId: argRes.nextId }
    bodyRes = emitPlan context 0 plan
    popDispatch = case sites of
      [ single ] ->
        (emitPopSite bodyRes.nextId single).stmts
      _ ->
        let
          buildDispatch idx nid = case Array.index sites idx of
            Nothing -> [ GoCall (GoVar "panic") [ GoString "unreachable cps tag" ] ]
            Just site ->
              let r = emitPopSite nid site
              in if idx == Array.length sites - 1 then r.stmts
                 else [ GoIfElse (GoBinOp "==" (GoSelector (GoVar frameVar) "Tag") (GoCall (GoVar "uint8") [ GoInt site.contId ]))
                          r.stmts
                          (buildDispatch (idx + 1) r.nextId)
                      ]
        in buildDispatch 0 bodyRes.nextId
    applyBlock =
      [ rawGo (applyLabel <> ":")
      , GoIfElse (GoBinOp "==" (GoCall (GoVar "len") [ GoVar stackVar ]) (GoInt 0))
          [ GoReturn (GoCall (GoVar kLoopName) [ GoVar valVar ]) ] []
      , GoAssign frameVar (rawGo (stackVar <> "[len(" <> stackVar <> ")-1]"))
      , GoMutate stackVar (rawGo (stackVar <> "[:len(" <> stackVar <> ")-1]"))
      ] <> (if Array.null capturedParams && not multiTag then [ GoMutate "_" (GoVar frameVar) ] else [])
        <> popDispatch
    dataGoParams = map (\p -> Tuple p.name p.goType) dataParams
    loopBody = iterationBindings dataGoParams <> bodyRes.stmts <> applyBlock
  pure $ GoBlock
    [ rawGo ("var " <> stackBufVar <> " [128]" <> frameStructType)
    , GoAssign stackVar (rawGo (stackBufVar <> "[:0]"))
    , rawGo ("var " <> valVar <> " " <> goTypeToStr kArgTy)
    , GoFor loopLabel loopBody
    ]

recognize :: String -> String -> Int -> Int -> String -> Set.Set String -> TcoExpr -> State (Array ContSite) (Maybe CpsPlan)
recognize owner name arity kIdx kName dataParamSet = go
  where
  go expr = case unwrapTcoExpr expr of
    Branch branches def -> do
      let brArr = NEA.toArray branches
      if Array.any (\(Pair c _) -> mentionsLocal kName c) brArr then pure Nothing
      else do
        mbBranches <- traverse (\(Pair c b) -> map (map (Tuple c)) (go b)) brArr
        mbDef <- go def
        pure (CpsBranch <$> sequenceMaybe mbBranches <*> mbDef)
    Let ident lvl val body ->
      if mentionsLocal kName val || localId ident lvl == kName then pure Nothing
      else map (map (CpsLet ident lvl val)) (go body)
    Fail msg -> pure (Just (CpsFail msg))
    _ ->
      let
        Tuple callee spine = collectGoSpine expr
        args = getGoSpineArgs spine
      in
        if isLocal kName callee && Array.length args == 1 then
          case Array.index args 0 of
            Just v | not (mentionsLocal kName v) -> pure (Just (CpsApplyK v))
            _ -> pure Nothing
        else if isSelf owner name callee && Array.length args == arity then
          case Array.index args kIdx, Array.deleteAt kIdx args of
            Just kArg, Just otherArgs | not (Array.any (mentionsLocal kName) otherArgs) ->
              if isLocal kName kArg then
                pure (Just (CpsTailSelf otherArgs))
              else case unwrapTcoExpr kArg of
                Abs rParams rBody | NEA.length rParams == 1 ->
                  let
                    Tuple rId rLvl = NEA.head rParams
                    rKey = localId rId rLvl
                    Tuple innerCallee innerSpine = collectGoSpine rBody
                    innerArgs = getGoSpineArgs innerSpine
                    allowed = Set.insert rKey dataParamSet
                  in
                    if rKey /= kName && isSelf owner name innerCallee && Array.length innerArgs == arity then
                      case Array.index innerArgs kIdx, Array.deleteAt kIdx innerArgs of
                        Just innerK, Just innerOthers
                          | isLocal kName innerK
                          && not (Array.any (mentionsLocal kName) innerOthers)
                          && Array.all (freeLocalsAllowed allowed) innerOthers -> do
                            sites <- get
                            let site = { contId: Array.length sites, contArgKey: rKey, contCallArgs: innerOthers }
                            put (Array.snoc sites site)
                            pure (Just (CpsPushSelf otherArgs site))
                        _, _ -> pure Nothing
                    else pure Nothing
                _ -> pure Nothing
            _, _ -> pure Nothing
        else pure Nothing

  sequenceMaybe :: forall a. Array (Maybe a) -> Maybe (Array a)
  sequenceMaybe = traverse identity

hasApplyK :: CpsPlan -> Boolean
hasApplyK = case _ of
  CpsApplyK _ -> true
  CpsBranch branches def -> Array.any (hasApplyK <<< snd) branches || hasApplyK def
  CpsLet _ _ _ body -> hasApplyK body
  _ -> false

isLocal :: String -> TcoExpr -> Boolean
isLocal target expr = case unwrapTcoExpr expr of
  Local ident lvl -> localId ident lvl == target
  _ -> false

isSelf :: String -> String -> TcoExpr -> Boolean
isSelf owner name expr = case unwrapTcoExpr expr of
  Var (Qualified moduleName (Ident ident)) ->
    ident == name && (moduleName == Nothing || map (String.replaceAll (Pattern ".") (Replacement "_") <<< unwrap) moduleName == Just owner)
  _ -> false

mentionsLocal :: String -> TcoExpr -> Boolean
mentionsLocal target (TcoExpr _ syntax) = case syntax of
  Local ident lvl -> localId ident lvl == target
  _ -> Syn.anySyntaxChild (mentionsLocal target) syntax

freeLocalsAllowed :: Set.Set String -> TcoExpr -> Boolean
freeLocalsAllowed allowed (TcoExpr _ syntax) = case syntax of
  Local ident lvl -> Set.member (localId ident lvl) allowed
  Abs ps body ->
    let allowed' = Foldable.foldl (\s (Tuple ident lvl) -> Set.insert (localId ident lvl) s) allowed (NEA.toArray ps)
    in freeLocalsAllowed allowed' body
  Let ident lvl val body ->
    freeLocalsAllowed allowed val && freeLocalsAllowed (Set.insert (localId ident lvl) allowed) body
  LetRec lvl bindings body ->
    let allowed' = Foldable.foldl (\s (Tuple ident _) -> Set.insert (localId (Just ident) lvl) s) allowed (NEA.toArray bindings)
    in Array.all (\(Tuple _ val) -> freeLocalsAllowed allowed' val) (NEA.toArray bindings) && freeLocalsAllowed allowed' body
  EffectBind ident lvl val body ->
    freeLocalsAllowed allowed val && freeLocalsAllowed (Set.insert (localId ident lvl) allowed) body
  _ -> Syn.allSyntaxChild (freeLocalsAllowed allowed) syntax
