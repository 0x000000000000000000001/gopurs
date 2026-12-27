-- | General `Control.Monad.Rec.Class.Step` (`Loop` / `Done`) elimination for
-- | PBO-inlined `tailRec` loops.
-- |
-- | When upstream PBO inlines `Control.Monad.Rec.Class.tailRec`, it produces a
-- | local `LetRec go` over a boxed `Step a b` parameter:
-- |
-- |   letrec go = \step -> case step of
-- |     Loop a -> go (stepBody a)
-- |     Done b -> b
-- |   in go initStep
-- |
-- | (or with a local `let f = \a -> fBody` shared between `go (f a)` and
-- | `go (f seed)`). Because `go` threads `Step a b` as a heap-allocated ADT,
-- | every iteration allocates a `Loop` wrapper and boxes the loop state, and
-- | loop exit boxes the return value inside `Done` only to unbox it again.
-- |
-- | This pass transforms any non-escaping `Step` dispatcher `LetRec` into a
-- | direct recursive worker `goDirect :: a -> b` where every tail `Loop a'`
-- | becomes a direct tail call `goDirect a'` and every tail `Done b'` returns
-- | `b'` directly, preserving exact strict evaluation order and falling back
-- | soundly on any dynamic `Step`-returning tail arm.
module Gopurs.Opt.Calls.StepLoopElim
  ( optimize
  ) where

import Prelude

import Control.Monad.State (State, evalState, get, put)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..), fromMaybe, isJust)
import Data.Traversable (traverse)
import Data.Tuple (Tuple(..))
import Gopurs.Opt.Calls.RecursiveEtaExpand.Common (collectApp, exprSizeExceeds, freshLevel, mapBindings, peelOuterAbs, rebuildApp)
import Gopurs.Opt.Effects.ImmediateApplications.Scope (maximumLevel, occurrences)
import Gopurs.Opt.IrSyntax (annotation, isLeafSyntax, strip)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(..), Ident(..), Literal(..), ModuleName(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendSyntax(..), Level(..), Pair(..))

type LocalFnInfo =
  { ident :: Maybe Ident
  , paramIdent :: Maybe Ident
  , paramLvl :: Level
  , paramType :: ExprType
  , body :: NeutralExpr
  }

type TopStepFn =
  { ident :: Ident
  , params :: Array (Tuple (Maybe Ident) Level)
  , paramTypes :: Array ExprType
  , retType :: ExprType
  , body :: NeutralExpr
  }

type LocalPartialTopFn =
  { topFn :: TopStepFn
  , capturedArgs :: Array NeutralExpr
  }

type StepDispatch =
  { stepLvl :: Level
  , loopArmBody :: NeutralExpr
  , stateType :: ExprType
  , retType :: ExprType
  , loopCtorQual :: Qualified Ident
  , doneCtorQual :: Qualified Ident
  , loopFieldName :: String
  , doneFieldName :: String
  }

optimize :: BackendModule -> BackendModule
optimize mod =
  let topStepFns = collectTopStepFns mod
  in mapBindings (optimizeExpr mod.name topStepFns) mod

collectTopStepFns :: BackendModule -> Map Ident TopStepFn
collectTopStepFns mod =
  foldl step Map.empty (Array.concatMap _.bindings mod.bindings)
  where
  step acc (Tuple fnIdent rhs) =
    if not (mentionsStepCtor rhs) then acc
    else
      let peeled = peelOuterAbs rhs
      in if Array.null peeled.params
           || mentionsTopIdent mod.name fnIdent peeled.body
           || exprSizeExceeds 8000 peeled.body then acc
         else
           let
             Tuple pTypes rType = extractArrowTypes (Array.length peeled.params) (fromMaybe Any (annotation rhs))
           in Map.insert fnIdent
             { ident: fnIdent
             , params: peeled.params
             , paramTypes: pTypes
             , retType: rType
             , body: peeled.body
             }
             acc

extractArrowTypes :: Int -> ExprType -> Tuple (Array ExprType) ExprType
extractArrowTypes needed = go []
  where
  go acc ty
    | Array.length acc >= needed = Tuple (Array.take needed acc) ty
    | otherwise = case ty of
        Func args r -> go (acc <> args) r
        _ -> Tuple (acc <> Array.replicate (needed - Array.length acc) Any) Any

mentionsTopIdent :: ModuleName -> Ident -> NeutralExpr -> Boolean
mentionsTopIdent modName target (NeutralExpr syn) = case syn of
  Var (Qualified mbMod i) ->
    i == target && (mbMod == Just modName || mbMod == Nothing)
  _ -> Array.any (mentionsTopIdent modName target) (foldl Array.snoc [] syn)

optimizeExpr :: ModuleName -> Map Ident TopStepFn -> NeutralExpr -> NeutralExpr
optimizeExpr modName topStepFns expr =
  if not (mentionsStepCtor expr) then expr
  else evalState (go Map.empty Map.empty expr) (maximumLevel expr + 1)
  where
  go :: Map Level LocalFnInfo -> Map Level LocalPartialTopFn -> NeutralExpr -> State Int NeutralExpr
  go fnEnv partialEnv original@(NeutralExpr syn) = case syn of
    _ | isLeafSyntax syn -> pure original

    Typed ty inner -> do
      inner' <- go fnEnv partialEnv inner
      pure (NeutralExpr (Typed ty inner'))

    Let mbIdent lvl rhs body -> do
      rhs' <- go fnEnv partialEnv rhs
      let
        mbFnInfo = extractLocalUnaryFn mbIdent rhs'
        mbPartialInfo = case mbFnInfo of
          Just _ -> Nothing
          Nothing -> extractLocalPartialTopFn modName topStepFns rhs'
        fnEnv' = case mbFnInfo of
          Just info -> Map.insert lvl info fnEnv
          Nothing -> Map.delete lvl fnEnv
        partialEnv' = case mbPartialInfo of
          Just pInfo -> Map.insert lvl pInfo partialEnv
          Nothing -> Map.delete lvl partialEnv
      body' <- go fnEnv' partialEnv' body
      if (isJust mbFnInfo || isJust mbPartialInfo) && occurrences lvl body' == 0 then
        pure body'
      else
        pure (NeutralExpr (Let mbIdent lvl rhs' body'))

    LetRec recLvl binds scope -> do
      let
        fnEnv' = Map.delete recLvl fnEnv
        partialEnv' = Map.delete recLvl partialEnv
      binds' <- traverse (\(Tuple ident rhs) -> Tuple ident <$> go fnEnv' partialEnv' rhs) binds
      scope' <- go fnEnv' partialEnv' scope
      tryEliminateStepLoop modName topStepFns fnEnv' partialEnv' recLvl binds' scope'

    Abs params body -> do
      let
        fnEnv' = foldl (\m (Tuple _ l) -> Map.delete l m) fnEnv params
        partialEnv' = foldl (\m (Tuple _ l) -> Map.delete l m) partialEnv params
      body' <- go fnEnv' partialEnv' body
      pure (NeutralExpr (Abs params body'))

    UncurriedAbs params body -> do
      let
        fnEnv' = foldl (\m (Tuple _ l) -> Map.delete l m) fnEnv params
        partialEnv' = foldl (\m (Tuple _ l) -> Map.delete l m) partialEnv params
      body' <- go fnEnv' partialEnv' body
      pure (NeutralExpr (UncurriedAbs params body'))

    UncurriedEffectAbs params body -> do
      let
        fnEnv' = foldl (\m (Tuple _ l) -> Map.delete l m) fnEnv params
        partialEnv' = foldl (\m (Tuple _ l) -> Map.delete l m) partialEnv params
      body' <- go fnEnv' partialEnv' body
      pure (NeutralExpr (UncurriedEffectAbs params body'))

    _ -> NeutralExpr <$> traverse (go fnEnv partialEnv) syn

mentionsStepCtor :: NeutralExpr -> Boolean
mentionsStepCtor (NeutralExpr syn) = case syn of
  PrimOp (Op1 (OpIsTag q) _) | isStepLoopQual q || isStepDoneQual q -> true
  CtorSaturated q _ _ _ _ | isStepLoopQual q || isStepDoneQual q -> true
  _ -> Array.any mentionsStepCtor (foldl Array.snoc [] syn)

isStepLoopQual :: Qualified Ident -> Boolean
isStepLoopQual (Qualified (Just (ModuleName "Control.Monad.Rec.Class")) (Ident "Loop")) = true
isStepLoopQual _ = false

isStepDoneQual :: Qualified Ident -> Boolean
isStepDoneQual (Qualified (Just (ModuleName "Control.Monad.Rec.Class")) (Ident "Done")) = true
isStepDoneQual _ = false

extractLocalUnaryFn :: Maybe Ident -> NeutralExpr -> Maybe LocalFnInfo
extractLocalUnaryFn mbIdent expr =
  let peeled = peelOuterAbs expr
  in case peeled.params of
    [ Tuple paramIdent paramLvl ] ->
      let
        paramType = case annotation expr of
          Just (Func args _) -> fromMaybe Any (Array.head args)
          _ -> Any
      in Just { ident: mbIdent, paramIdent, paramLvl, paramType, body: peeled.body }
    _ -> Nothing

extractLocalPartialTopFn :: ModuleName -> Map Ident TopStepFn -> NeutralExpr -> Maybe LocalPartialTopFn
extractLocalPartialTopFn modName topStepFns expr = case collectApp expr of
  Just { head, args } -> case strip head of
    Var (Qualified mbMod fnIdent)
      | mbMod == Just modName || mbMod == Nothing -> do
          topFn <- Map.lookup fnIdent topStepFns
          if Array.length args + 1 == Array.length topFn.params && Array.all isPureCapturedArg args then
            Just { topFn, capturedArgs: args }
          else Nothing
    _ -> Nothing
  Nothing -> case strip expr of
    Var (Qualified mbMod fnIdent)
      | mbMod == Just modName || mbMod == Nothing -> do
          topFn <- Map.lookup fnIdent topStepFns
          if Array.length topFn.params == 1 then
            Just { topFn, capturedArgs: [] }
          else Nothing
    _ -> Nothing

isPureCapturedArg :: NeutralExpr -> Boolean
isPureCapturedArg (NeutralExpr syn) = case syn of
  EffectBind _ _ _ _ -> false
  EffectPure _ -> false
  EffectDefer _ -> false
  PrimEffect _ -> false
  UncurriedEffectApp _ _ -> false
  UncurriedEffectAbs _ _ -> false
  Fail _ -> false
  _ -> Array.all isPureCapturedArg (foldl Array.snoc [] syn)

freshenAll :: NeutralExpr -> State Int NeutralExpr
freshenAll = rename Map.empty
  where
  fresh = freshLevel
  renameRef (Tuple ident _) = Tuple ident <$> fresh
  addRef acc (Tuple (Tuple _ old) (Tuple _ new)) = Map.insert old new acc
  rename env (NeutralExpr syn) = NeutralExpr <$> case syn of
    Local ident level -> pure (Local ident (fromMaybe level (Map.lookup level env)))
    Abs refs body -> do
      renamed <- traverse renameRef refs
      let env' = foldl addRef env (NEA.zip refs renamed)
      Abs renamed <$> rename env' body
    UncurriedAbs refs body -> do
      renamed <- traverse renameRef refs
      let env' = foldl addRef env (Array.zip refs renamed)
      UncurriedAbs renamed <$> rename env' body
    UncurriedEffectAbs refs body -> do
      renamed <- traverse renameRef refs
      let env' = foldl addRef env (Array.zip refs renamed)
      UncurriedEffectAbs renamed <$> rename env' body
    Let ident level value body -> do
      level' <- fresh
      Let ident level' <$> rename env value <*> rename (Map.insert level level' env) body
    EffectBind ident level value body -> do
      level' <- fresh
      EffectBind ident level' <$> rename env value <*> rename (Map.insert level level' env) body
    LetRec (Level base) binds scope -> do
      let k = NEA.length binds
      newBase <- get
      put (newBase + k)
      let
        env' = foldl (\m i -> Map.insert (Level (base + i)) (Level (newBase + i)) m) env (Array.range 0 (k - 1))
      binds' <- traverse (\(Tuple id rhs) -> Tuple id <$> rename env' rhs) binds
      scope' <- rename env' scope
      pure (LetRec (Level newBase) binds' scope')
    _ -> traverse (rename env) syn

tryEliminateStepLoop
  :: ModuleName
  -> Map Ident TopStepFn
  -> Map Level LocalFnInfo
  -> Map Level LocalPartialTopFn
  -> Level
  -> NEA.NonEmptyArray (Tuple Ident NeutralExpr)
  -> NeutralExpr
  -> State Int NeutralExpr
tryEliminateStepLoop modName topStepFns fnEnv partialEnv recLvl binds scope = case NEA.toArray binds of
  [ Tuple goIdent goRhs ] ->
    case recognizeStepDispatch goRhs of
      Nothing -> pure (NeutralExpr (LetRec recLvl binds scope))
      Just dispatch ->
        if not (allGoCallsSaturated recLvl scope) || not (allGoCallsSaturated recLvl dispatch.loopArmBody) then
          pure (NeutralExpr (LetRec recLvl binds scope))
        else
          -- Try Case A first: local helper `f` called as `go (f a)` in Loop arm and `go (f seed)` in scope.
          case matchDirectHelperCall fnEnv recLvl dispatch of
            Just { helperLvl, helperInfo } | allHelperCallsInGo recLvl helperLvl dispatch.loopArmBody && allHelperCallsInGo recLvl helperLvl scope -> do
              directLvl <- freshLevel
              let
                directIdent = Ident (case goIdent of Ident n -> n <> "_step")
                stateTy = pickKnownType dispatch.stateType helperInfo.paramType
                retTy = pickKnownType dispatch.retType (inferDoneType helperInfo.body)
                paramRef = Tuple helperInfo.paramIdent helperInfo.paramLvl
              renamedAbs <- freshenAll (NeutralExpr (Abs (NEA.singleton paramRef) helperInfo.body))
              let
                Tuple newParam newBody = case strip renamedAbs of
                  Abs ps b -> Tuple (NEA.head ps) b
                  _ -> Tuple paramRef helperInfo.body
              Tuple elimBody bodyChanged <- eliminateStepTails directIdent directLvl stateTy retTy dispatch newBody
              let
                rewrittenScope = rewriteHelperGoCalls directIdent directLvl recLvl helperLvl stateTy retTy scope
              if not bodyChanged then
                pure (NeutralExpr (LetRec recLvl binds scope))
              else do
                Tuple finalScope _ <- rewriteRemainingGoCalls directIdent directLvl recLvl stateTy retTy dispatch rewrittenScope
                let
                  directFn =
                    wrapFuncType stateTy retTy
                      (NeutralExpr (Abs (NEA.singleton newParam) elimBody))
                pure (NeutralExpr (LetRec directLvl (NEA.singleton (Tuple directIdent directFn)) finalScope))
            _ ->
              -- Case C1: local partially-applied same-module top-level step function
              -- `let f = topFn a1 ... aK` called as `go (f a)` in Loop arm and `go (f seed)` in scope.
              case matchDirectHelperCall partialEnv recLvl dispatch of
                Just { helperLvl, helperInfo: pInfo } | allHelperCallsInGo recLvl helperLvl dispatch.loopArmBody && allHelperCallsInGo recLvl helperLvl scope ->
                  instantiateTopStepLoop goIdent recLvl scope dispatch pInfo.topFn pInfo.capturedArgs
                    (Just helperLvl) (NeutralExpr (LetRec recLvl binds scope))
                _ ->
                  -- Case C2: direct `go (topFn a1 ... aK a)` in Loop arm.
                  case matchDirectTopCall modName topStepFns recLvl dispatch of
                    Just { topFn, capturedArgs } ->
                      instantiateTopStepLoop goIdent recLvl scope dispatch topFn capturedArgs
                        Nothing (NeutralExpr (LetRec recLvl binds scope))
                    Nothing ->
                      -- Case B: inline `stepBody` inside the Loop arm (`Loop a -> go (stepBody a)`).
                      case extractLoopStepExpr recLvl dispatch.stepLvl dispatch.loopArmBody of
                        Nothing -> pure (NeutralExpr (LetRec recLvl binds scope))
                        Just { stepExpr, hasGoCall } | hasGoCall -> do
                          directLvl <- freshLevel
                          stateLvl <- freshLevel
                          let
                            directIdent = Ident (case goIdent of Ident n -> n <> "_step")
                            stateIdent = Just (Ident "__step_a")
                            stateTy = pickKnownType dispatch.stateType (inferLoopType stepExpr)
                            retTy = pickKnownType dispatch.retType (inferDoneType stepExpr)
                            stateLocal = maybeTyped stateTy (NeutralExpr (Local stateIdent stateLvl))
                            bodyWithState = replaceStepLoopField dispatch.stepLvl stateLocal stepExpr
                          if occurrences dispatch.stepLvl bodyWithState > 0 then
                            pure (NeutralExpr (LetRec recLvl binds scope))
                          else do
                            Tuple elimBody bodyChanged <- eliminateStepTails directIdent directLvl stateTy retTy dispatch bodyWithState
                            Tuple elimScope scopeChanged <- rewriteRemainingGoCalls directIdent directLvl recLvl stateTy retTy dispatch scope
                            if not (bodyChanged || scopeChanged) then
                              pure (NeutralExpr (LetRec recLvl binds scope))
                            else
                              let
                                directFn =
                                  wrapFuncType stateTy retTy
                                    (NeutralExpr (Abs (NEA.singleton (Tuple stateIdent stateLvl)) elimBody))
                              in pure (NeutralExpr (LetRec directLvl (NEA.singleton (Tuple directIdent directFn)) elimScope))
                        _ -> pure (NeutralExpr (LetRec recLvl binds scope))
  _ -> pure (NeutralExpr (LetRec recLvl binds scope))
  where
  instantiateTopStepLoop goIdent rLvl sc dispatch topFn capturedArgs mbHelperLvl origExpr =
    case NEA.fromArray topFn.params of
      Nothing -> pure origExpr
      Just paramsNEA -> do
        directLvl <- freshLevel
        renamedAbs <- freshenAll (NeutralExpr (Abs paramsNEA topFn.body))
        case strip renamedAbs of
          Abs newPsNEA newBody -> case Array.unsnoc (NEA.toArray newPsNEA) of
            Just { init: capParams, last: stateParam } | Array.length capParams == Array.length capturedArgs -> do
              let
                directIdent = Ident (case goIdent of Ident n -> n <> "_step")
                stateParamTy = fromMaybe Any (Array.last topFn.paramTypes)
                stateTy = pickKnownType dispatch.stateType stateParamTy
                retTy = pickKnownType dispatch.retType (inferDoneType newBody)
              Tuple elimBody bodyChanged <- eliminateStepTails directIdent directLvl stateTy retTy dispatch newBody
              if not bodyChanged then
                pure origExpr
              else do
                let
                  rewrittenScope = case mbHelperLvl of
                    Just hLvl -> rewriteHelperGoCalls directIdent directLvl rLvl hLvl stateTy retTy sc
                    Nothing -> rewriteDirectTopGoCalls modName topFn.ident capturedArgs directIdent directLvl rLvl stateTy retTy sc
                Tuple finalScope _ <- rewriteRemainingGoCalls directIdent directLvl rLvl stateTy retTy dispatch rewrittenScope
                let
                  directFn =
                    wrapFuncType stateTy retTy
                      (NeutralExpr (Abs (NEA.singleton stateParam) elimBody))
                  letRecExpr = NeutralExpr (LetRec directLvl (NEA.singleton (Tuple directIdent directFn)) finalScope)
                  capPairs = Array.zipWith
                    (\(Tuple mbId l) (Tuple argTy argExpr) -> { mbId, l, rhs: maybeTyped argTy argExpr })
                    capParams
                    (Array.zip topFn.paramTypes capturedArgs)
                pure (foldl (\acc p -> NeutralExpr (Let p.mbId p.l p.rhs acc)) letRecExpr (Array.reverse capPairs))
            _ -> pure origExpr
          _ -> pure origExpr

recognizeStepDispatch :: NeutralExpr -> Maybe StepDispatch
recognizeStepDispatch goRhs =
  let
    peeled = peelOuterAbs goRhs
    outerRetTy = case annotation goRhs of
      Just (Func _ r) -> r
      _ -> Any
  in case peeled.params of
    [ Tuple _ stepLvl ] -> case strip peeled.body of
      Branch cases fallback | isFailExpr fallback ->
        let
          arms = NEA.toArray cases
          findArm pred = Array.findMap
            (\(Pair cond body) -> case strip cond of
              PrimOp (Op1 (OpIsTag q) arg) | pred q && isLocalLvl stepLvl arg ->
                Just { qual: q, body }
              _ -> Nothing)
            arms
        in case arms of
          [ _, _ ] -> do
            loopArm <- findArm isStepLoopQual
            doneArm <- findArm isStepDoneQual
            doneInfo <- matchPureDoneReturn stepLvl doneArm.body
            let
              loopFieldInfo = findLoopFieldInfo stepLvl loopArm.body
              stateType = fromMaybe Any (map _.fieldType loopFieldInfo)
              loopFieldName = fromMaybe "value0" (map _.fieldName loopFieldInfo)
              retType = pickKnownType doneInfo.fieldType outerRetTy
            pure
              { stepLvl
              , loopArmBody: loopArm.body
              , stateType
              , retType
              , loopCtorQual: loopArm.qual
              , doneCtorQual: doneArm.qual
              , loopFieldName
              , doneFieldName: doneInfo.fieldName
              }
          _ -> Nothing
      _ -> Nothing
    _ -> Nothing

isFailExpr :: NeutralExpr -> Boolean
isFailExpr expr = case strip expr of
  Fail _ -> true
  _ -> false

isLocalLvl :: Level -> NeutralExpr -> Boolean
isLocalLvl target expr = case strip expr of
  Local _ l -> l == target
  _ -> false

matchPureDoneReturn :: Level -> NeutralExpr -> Maybe { fieldName :: String, fieldType :: ExprType }
matchPureDoneReturn stepLvl expr = case strip expr of
  Accessor base (GetCtorField q _ _ _ fieldName 0) | isStepDoneQual q && isLocalLvl stepLvl base ->
    Just { fieldName, fieldType: fromMaybe Any (annotation expr) }
  Let _ lvl rhs body | isLocalLvl lvl body ->
    matchPureDoneReturn stepLvl rhs
  _ -> Nothing

findLoopFieldInfo :: Level -> NeutralExpr -> Maybe { fieldName :: String, fieldType :: ExprType }
findLoopFieldInfo stepLvl (NeutralExpr syn) = case syn of
  Typed ty inner -> case strip inner of
    Accessor base (GetCtorField q _ _ _ fieldName 0) | isStepLoopQual q && isLocalLvl stepLvl base ->
      Just { fieldName, fieldType: ty }
    _ -> findLoopFieldInfo stepLvl inner
  Accessor base (GetCtorField q _ _ _ fieldName 0) | isStepLoopQual q && isLocalLvl stepLvl base ->
    Just { fieldName, fieldType: Any }
  _ -> Array.findMap (findLoopFieldInfo stepLvl) (foldl Array.snoc [] syn)

allGoCallsSaturated :: Level -> NeutralExpr -> Boolean
allGoCallsSaturated goLvl = go
  where
  go expr@(NeutralExpr syn) = case syn of
    Local _ l | l == goLvl -> false
    Typed _ inner -> go inner
    App _ _ -> case collectApp expr of
      Just { head, args } | isLocalLvl goLvl head ->
        Array.length args == 1 && Array.all go args
      _ -> Array.all go (foldl Array.snoc [] syn)
    _ -> Array.all go (foldl Array.snoc [] syn)

-- Recognize `go (f (GetCtorField Loop 0 step))` or `let a = GetCtorField Loop 0 step in let s = f a in go s`.
matchDirectHelperCall :: forall a. Map Level a -> Level -> StepDispatch -> Maybe { helperLvl :: Level, helperInfo :: a }
matchDirectHelperCall fnEnv goLvl dispatch =
  matchIn Map.empty dispatch.loopArmBody
  where
  matchIn stateAliases expr = case strip expr of
    Let _ lvl rhs body ->
      if isStepLoopField dispatch.stepLvl rhs then
        matchIn (Map.insert lvl true stateAliases) body
      else case collectApp rhs of
        Just { head, args: [ arg ] } -> case strip head of
          Local _ fLvl | isStepArg stateAliases arg ->
            case Map.lookup fLvl fnEnv of
              Just info ->
                if isDirectGoCallWith goLvl lvl body then Just { helperLvl: fLvl, helperInfo: info }
                else Nothing
              Nothing -> Nothing
          _ -> Nothing
        _ -> Nothing
    App _ _ -> case collectApp expr of
      Just { head, args: [ stepArg ] } | isLocalLvl goLvl head ->
        case collectApp stepArg of
          Just { head: fnHead, args: [ arg ] } -> case strip fnHead of
            Local _ fLvl | isStepArg stateAliases arg ->
              map (\info -> { helperLvl: fLvl, helperInfo: info }) (Map.lookup fLvl fnEnv)
            _ -> Nothing
          _ -> Nothing
      _ -> Nothing
    _ -> Nothing

  isStepArg aliases arg =
    isStepLoopField dispatch.stepLvl arg || case strip arg of
      Local _ l -> Map.member l aliases
      _ -> false

  isDirectGoCallWith gLvl argLvl body = case collectApp body of
    Just { head, args: [ a ] } -> isLocalLvl gLvl head && isLocalLvl argLvl a
    _ -> false

-- Recognize direct `go (topFn a1 ... aK (GetCtorField Loop 0 step))` (or ANF variant).
matchDirectTopCall :: ModuleName -> Map Ident TopStepFn -> Level -> StepDispatch -> Maybe { topFn :: TopStepFn, capturedArgs :: Array NeutralExpr }
matchDirectTopCall modName topStepFns goLvl dispatch =
  matchIn Map.empty dispatch.loopArmBody
  where
  matchTopApp stateAliases e = case collectApp e of
    Just { head, args } -> case strip head, Array.unsnoc args of
      Var (Qualified mbMod fnIdent), Just { init: capArgs, last: stateArg }
        | (mbMod == Just modName || mbMod == Nothing) && isStepArg stateAliases stateArg -> do
            topFn <- Map.lookup fnIdent topStepFns
            if Array.length capArgs + 1 == Array.length topFn.params
              && Array.all (\a -> isPureCapturedArg a && occurrences dispatch.stepLvl a == 0 && occurrences goLvl a == 0) capArgs then
              Just { topFn, capturedArgs: capArgs }
            else Nothing
      _, _ -> Nothing
    Nothing -> Nothing

  matchIn stateAliases expr = case strip expr of
    Let _ lvl rhs body ->
      if isStepLoopField dispatch.stepLvl rhs then
        matchIn (Map.insert lvl true stateAliases) body
      else case matchTopApp stateAliases rhs of
        Just hit | isDirectGoCallWith goLvl lvl body -> Just hit
        _ -> Nothing
    App _ _ -> case collectApp expr of
      Just { head, args: [ stepArg ] } | isLocalLvl goLvl head ->
        matchTopApp stateAliases stepArg
      _ -> Nothing
    _ -> Nothing

  isStepArg aliases arg =
    isStepLoopField dispatch.stepLvl arg || case strip arg of
      Local _ l -> Map.member l aliases
      _ -> false

  isDirectGoCallWith gLvl argLvl body = case collectApp body of
    Just { head, args: [ a ] } -> isLocalLvl gLvl head && isLocalLvl argLvl a
    _ -> false

rewriteDirectTopGoCalls :: ModuleName -> Ident -> Array NeutralExpr -> Ident -> Level -> Level -> ExprType -> ExprType -> NeutralExpr -> NeutralExpr
rewriteDirectTopGoCalls modName topIdent capturedArgs directIdent directLvl goLvl stateTy retTy = go
  where
  sameCapturedArg a b = case strip a, strip b of
    Local _ l1, Local _ l2 -> l1 == l2
    Var q1, Var q2 -> q1 == q2
    Lit (LitInt x), Lit (LitInt y) -> x == y
    Lit (LitString x), Lit (LitString y) -> x == y
    Lit (LitBoolean x), Lit (LitBoolean y) -> x == y
    Lit (LitChar x), Lit (LitChar y) -> x == y
    PrimOp (Op1 op1 e1), PrimOp (Op1 op2 e2) -> op1 == op2 && sameCapturedArg e1 e2
    _, _ -> false

  sameCapturedArgs xs ys =
    Array.length xs == Array.length ys
      && Array.all identity (Array.zipWith sameCapturedArg xs ys)

  matchSameTop e = case collectApp e of
    Just { head, args } -> case strip head, Array.unsnoc args of
      Var (Qualified mbMod fnIdent), Just { init: capArgs, last: stateArg }
        | (mbMod == Just modName || mbMod == Nothing)
        , fnIdent == topIdent
        , sameCapturedArgs capArgs capturedArgs ->
            Just stateArg
      _, _ -> Nothing
    Nothing -> Nothing

  go original@(NeutralExpr syn) = case syn of
    _ | isLeafSyntax syn -> original
    Typed ty inner -> NeutralExpr (Typed ty (go inner))
    Let mbId tmpLvl rhs body ->
      case matchSameTop rhs of
        Just stateArg ->
          case collectApp body of
            Just { head: gHead, args: [ gArg ] }
              | isLocalLvl goLvl gHead && isLocalLvl tmpLvl gArg && occurrences tmpLvl body == 1 ->
                  makeDirectCall directIdent directLvl stateTy retTy (go stateArg)
            _ -> NeutralExpr (Let mbId tmpLvl (go rhs) (go body))
        Nothing -> NeutralExpr (Let mbId tmpLvl (go rhs) (go body))
    App _ _ -> case collectApp original of
      Just { head, args: [ stepArg ] } | isLocalLvl goLvl head ->
        case matchSameTop stepArg of
          Just stateArg -> makeDirectCall directIdent directLvl stateTy retTy (go stateArg)
          Nothing -> NeutralExpr (map go syn)
      _ -> NeutralExpr (map go syn)
    _ -> NeutralExpr (map go syn)

isStepLoopField :: Level -> NeutralExpr -> Boolean
isStepLoopField stepLvl expr = case strip expr of
  Accessor base (GetCtorField q _ _ _ _ 0) -> isStepLoopQual q && isLocalLvl stepLvl base
  _ -> false

-- Ensure `helperLvl` is ONLY used as `go (helper arg)` or `let tmp = helper arg in go tmp`.
allHelperCallsInGo :: Level -> Level -> NeutralExpr -> Boolean
allHelperCallsInGo goLvl helperLvl = go
  where
  go expr@(NeutralExpr syn) = case syn of
    Local _ l | l == helperLvl -> false
    Typed _ inner -> go inner
    Let _ tmpLvl rhs body ->
      case collectApp rhs of
        Just { head, args: [ arg ] } | isLocalLvl helperLvl head ->
          go arg && case collectApp body of
            Just { head: gHead, args: [ gArg ] }
              | isLocalLvl goLvl gHead && isLocalLvl tmpLvl gArg && occurrences tmpLvl body == 1 ->
                  true
            _ -> false
        _ -> go rhs && go body
    App _ _ -> case collectApp expr of
      Just { head, args: [ stepArg ] } | isLocalLvl goLvl head ->
        case collectApp stepArg of
          Just { head: fHead, args: [ fArg ] } | isLocalLvl helperLvl fHead ->
            go fArg
          _ -> go stepArg
      _ -> Array.all go (foldl Array.snoc [] syn)
    _ -> Array.all go (foldl Array.snoc [] syn)

rewriteHelperGoCalls :: Ident -> Level -> Level -> Level -> ExprType -> ExprType -> NeutralExpr -> NeutralExpr
rewriteHelperGoCalls directIdent directLvl goLvl helperLvl stateTy retTy = go
  where
  go original@(NeutralExpr syn) = case syn of
    _ | isLeafSyntax syn -> original
    Typed ty inner -> NeutralExpr (Typed ty (go inner))
    Let mbId tmpLvl rhs body ->
      case collectApp rhs of
        Just { head, args: [ arg ] } | isLocalLvl helperLvl head ->
          case collectApp body of
            Just { head: gHead, args: [ gArg ] }
              | isLocalLvl goLvl gHead && isLocalLvl tmpLvl gArg && occurrences tmpLvl body == 1 ->
                  makeDirectCall directIdent directLvl stateTy retTy (go arg)
            _ -> NeutralExpr (Let mbId tmpLvl (go rhs) (go body))
        _ -> NeutralExpr (Let mbId tmpLvl (go rhs) (go body))
    App _ _ -> case collectApp original of
      Just { head, args: [ stepArg ] } | isLocalLvl goLvl head ->
        case collectApp stepArg of
          Just { head: fHead, args: [ fArg ] } | isLocalLvl helperLvl fHead ->
            makeDirectCall directIdent directLvl stateTy retTy (go fArg)
          _ -> NeutralExpr (map go syn)
      _ -> NeutralExpr (map go syn)
    _ -> NeutralExpr (map go syn)

-- Extract the expression producing the next `Step` inside `Loop` arm:
-- handles `go stepExpr`, `let a = ... in go stepExpr`, `let tmp = stepExpr in go tmp`,
-- and `Branch` where every leaf ends in `go stepExpr`.
extractLoopStepExpr :: Level -> Level -> NeutralExpr -> Maybe { stepExpr :: NeutralExpr, hasGoCall :: Boolean }
extractLoopStepExpr goLvl _stepLvl = go
  where
  go original@(NeutralExpr syn) = case syn of
    Typed ty inner ->
      map (\r -> r { stepExpr = NeutralExpr (Typed ty r.stepExpr) }) (go inner)
    Let mbId lvl rhs body ->
      case collectApp body of
        Just { head, args: [ arg ] }
          | isLocalLvl goLvl head && isLocalLvl lvl arg && occurrences lvl body == 1 && occurrences goLvl rhs == 0 ->
              Just { stepExpr: rhs, hasGoCall: true }
        _ ->
          if occurrences goLvl rhs > 0 then Nothing
          else map (\r -> r { stepExpr = NeutralExpr (Let mbId lvl rhs r.stepExpr) }) (go body)
    Branch cases fallback -> do
      cases' <- traverse (\(Pair c b) -> do
        if occurrences goLvl c > 0 then Nothing
        else map (\r -> Tuple (Pair c r.stepExpr) r.hasGoCall) (go b)) cases
      fb' <- go fallback
      let
        newCases = map (\(Tuple p _) -> p) cases'
        anyGo = fb'.hasGoCall || Array.any (\(Tuple _ h) -> h) (NEA.toArray cases')
      pure { stepExpr: NeutralExpr (Branch newCases fb'.stepExpr), hasGoCall: anyGo }
    Fail _ ->
      Just { stepExpr: original, hasGoCall: false }
    App _ _ -> case collectApp original of
      Just { head, args: [ arg ] } | isLocalLvl goLvl head && occurrences goLvl arg == 0 ->
        Just { stepExpr: arg, hasGoCall: true }
      _ -> Nothing
    _ -> Nothing

replaceStepLoopField :: Level -> NeutralExpr -> NeutralExpr -> NeutralExpr
replaceStepLoopField stepLvl replacement = go
  where
  go original@(NeutralExpr syn) = case syn of
    _ | isLeafSyntax syn -> original
    Typed ty inner -> case strip inner of
      Accessor base (GetCtorField q _ _ _ _ 0) | isStepLoopQual q && isLocalLvl stepLvl base ->
        NeutralExpr (Typed ty (stripExpr replacement))
      _ -> NeutralExpr (Typed ty (go inner))
    Accessor base (GetCtorField q _ _ _ _ 0) | isStepLoopQual q && isLocalLvl stepLvl base ->
      replacement
    _ -> NeutralExpr (map go syn)
  stripExpr (NeutralExpr (Typed _ e)) = stripExpr e
  stripExpr e = e

eliminateStepTails
  :: Ident
  -> Level
  -> ExprType
  -> ExprType
  -> StepDispatch
  -> NeutralExpr
  -> State Int (Tuple NeutralExpr Boolean)
eliminateStepTails directIdent directLvl stateTy retTy dispatch = go
  where
  go original@(NeutralExpr syn) = case syn of
    Typed _ inner -> do
      Tuple inner' changed <- go inner
      pure (Tuple (maybeTyped retTy inner') changed)

    Let mbId lvl rhs body ->
      if isLocalLvl lvl body then
        go rhs
      else do
        Tuple body' changed <- go body
        pure (Tuple (NeutralExpr (Let mbId lvl rhs body')) changed)

    LetRec rLvl rBinds rScope -> do
      Tuple scope' changed <- go rScope
      pure (Tuple (NeutralExpr (LetRec rLvl rBinds scope')) changed)

    Branch cases fallback -> do
      casesRes <- traverse (\(Pair cond b) -> do
        Tuple b' ch <- go b
        pure (Tuple (Pair cond b') ch)) cases
      Tuple fb' fbCh <- go fallback
      let
        newCases = map (\(Tuple p _) -> p) casesRes
        anyCh = fbCh || Array.any (\(Tuple _ ch) -> ch) (NEA.toArray casesRes)
      pure (Tuple (NeutralExpr (Branch newCases fb')) anyCh)

    Fail _ -> pure (Tuple original false)

    CtorSaturated q _ _ _ [ Tuple _ payload ]
      | isStepLoopQual q ->
          pure (Tuple (makeDirectCall directIdent directLvl stateTy retTy payload) true)
      | isStepDoneQual q ->
          pure (Tuple (maybeTyped retTy payload) true)

    _ -> do
      -- Dynamic Step-returning tail arm: preserve exact semantics via local Step dispatch.
      tmpLvl <- freshLevel
      let
        tmpIdent = Just (Ident "__step_dyn")
        tmpVar = NeutralExpr (Local tmpIdent tmpLvl)
        isLoopCond = NeutralExpr (Typed Boolean (NeutralExpr (PrimOp (Op1 (OpIsTag dispatch.loopCtorQual) tmpVar))))
        isDoneCond = NeutralExpr (Typed Boolean (NeutralExpr (PrimOp (Op1 (OpIsTag dispatch.doneCtorQual) tmpVar))))
        loopField = maybeTyped stateTy (NeutralExpr (Accessor tmpVar (GetCtorField dispatch.loopCtorQual SumType (ProperName "Step") (Ident "Loop") dispatch.loopFieldName 0)))
        doneField = maybeTyped retTy (NeutralExpr (Accessor tmpVar (GetCtorField dispatch.doneCtorQual SumType (ProperName "Step") (Ident "Done") dispatch.doneFieldName 0)))
        loopCall = makeDirectCall directIdent directLvl stateTy retTy loopField
        br = NeutralExpr (Branch
          (NEA.cons' (Pair isLoopCond loopCall) [ Pair isDoneCond doneField ])
          (NeutralExpr (Fail "Failed pattern match")))
      pure (Tuple (NeutralExpr (Let tmpIdent tmpLvl original br)) false)

rewriteRemainingGoCalls
  :: Ident
  -> Level
  -> Level
  -> ExprType
  -> ExprType
  -> StepDispatch
  -> NeutralExpr
  -> State Int (Tuple NeutralExpr Boolean)
rewriteRemainingGoCalls directIdent directLvl goLvl stateTy retTy dispatch = go
  where
  go original@(NeutralExpr syn) = case syn of
    _ | isLeafSyntax syn -> pure (Tuple original false)
    Typed ty inner -> do
      Tuple inner' ch <- go inner
      pure (Tuple (NeutralExpr (Typed ty inner')) ch)
    Let mbId lvl rhs body ->
      case collectApp body of
        Just { head, args: [ arg ] }
          | isLocalLvl goLvl head && isLocalLvl lvl arg && occurrences lvl body == 1 && occurrences goLvl rhs == 0 -> do
              Tuple rhs' ch1 <- go rhs
              Tuple elim ch2 <- eliminateStepTails directIdent directLvl stateTy retTy dispatch rhs'
              pure (Tuple elim (ch1 || ch2))
        _ -> do
          Tuple rhs' ch1 <- go rhs
          Tuple body' ch2 <- go body
          pure (Tuple (NeutralExpr (Let mbId lvl rhs' body')) (ch1 || ch2))
    App _ _ -> case collectApp original of
      Just { head, args: [ stepArg ] } | isLocalLvl goLvl head -> do
        Tuple arg' ch1 <- go stepArg
        Tuple elim ch2 <- eliminateStepTails directIdent directLvl stateTy retTy dispatch arg'
        pure (Tuple elim (ch1 || ch2))
      _ -> goChildren original
    _ -> goChildren original

  goChildren (NeutralExpr syn) = do
    -- Track whether any child changed using a simple accumulator over children
    -- by mapping each child to a Tuple and folding.
    tagged <- traverse go syn
    let
      anyCh = foldl (\acc (Tuple _ ch) -> acc || ch) false tagged
      untagged = map (\(Tuple e _) -> e) tagged
    pure (Tuple (NeutralExpr untagged) anyCh)

makeDirectCall :: Ident -> Level -> ExprType -> ExprType -> NeutralExpr -> NeutralExpr
makeDirectCall directIdent directLvl stateTy retTy arg =
  let
    fnVar = wrapFuncType stateTy retTy (NeutralExpr (Local (Just directIdent) directLvl))
    call = rebuildApp fnVar [ maybeTyped stateTy arg ]
  in maybeTyped retTy call

wrapFuncType :: ExprType -> ExprType -> NeutralExpr -> NeutralExpr
wrapFuncType stateTy retTy expr =
  if stateTy == Any && retTy == Any then expr
  else NeutralExpr (Typed (Func [ stateTy ] retTy) expr)

maybeTyped :: ExprType -> NeutralExpr -> NeutralExpr
maybeTyped Any expr = expr
maybeTyped ty expr = case expr of
  NeutralExpr (Typed existing _) | existing /= Any -> expr
  _ -> NeutralExpr (Typed ty expr)

pickKnownType :: ExprType -> ExprType -> ExprType
pickKnownType Any b = b
pickKnownType a _ = a

inferLoopType :: NeutralExpr -> ExprType
inferLoopType (NeutralExpr syn) = case syn of
  CtorSaturated q _ _ _ [ Tuple _ payload ] | isStepLoopQual q ->
    fromMaybe Any (annotation payload)
  _ ->
    fromMaybe Any (Array.findMap (\c -> case inferLoopType c of
      Any -> Nothing
      t -> Just t) (foldl Array.snoc [] syn))

inferDoneType :: NeutralExpr -> ExprType
inferDoneType (NeutralExpr syn) = case syn of
  CtorSaturated q _ _ _ [ Tuple _ payload ] | isStepDoneQual q ->
    fromMaybe Any (annotation payload)
  _ ->
    fromMaybe Any (Array.findMap (\c -> case inferDoneType c of
      Any -> Nothing
      t -> Just t) (foldl Array.snoc [] syn))
