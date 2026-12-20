module Gopurs.Intrinsics.ArrayIntrinsics.AutoPar
  ( ParPlan
  , AssocIntOp
  , AssocFoldPlan
  , analyzeLocalPureWorkers
  , analyzeLocalPureWorkersWithExternal
  , analyzeCallback
  , analyzePureExpr
  , analyzeAssocIntFold
  ) where

import Prelude

import Control.Alternative (guard)
import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldl)
import Data.Foldable as Foldable
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Tuple (Tuple(..), snd)
import Gopurs.Ast.GoAst (sanitizeName)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs, collectGoSpine, getGoSpineArgs)
import Gopurs.Codegen.CodegenState (FunctionInfo)
import Gopurs.Codegen.ExprContext (ExprContext, PureWorkerInfo)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.CoreFn (Ident(..), Literal(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Syntax (BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorNum(..), BackendOperatorOrd(..), BackendSyntax(..), Level, Pair(..))
import PureScript.Backend.Optimizer.Syntax as Syn

type ParPlan =
  { minLen :: Int
  , ops :: Int
  , hasLoop :: Boolean
  }

type AssocIntOp =
  { opName :: String
  , combineFn :: String
  , identity :: Int
  }

type AssocFoldPlan =
  { op :: AssocIntOp
  , rhs :: TcoExpr
  , par :: ParPlan
  }

type WorkCost =
  { ops :: Int
  , hasLoop :: Boolean
  }

zeroCost :: WorkCost
zeroCost = { ops: 0, hasLoop: false }

addCost :: WorkCost -> WorkCost -> WorkCost
addCost a b =
  { ops: min 4096 (a.ops + b.ops)
  , hasLoop: a.hasLoop || b.hasLoop
  }

maxBranchCost :: WorkCost -> WorkCost -> WorkCost
maxBranchCost a b =
  { ops: max a.ops b.ops
  , hasLoop: a.hasLoop || b.hasLoop
  }

-- | Gate light callbacks strictly out (0 bytes diff on Stable / snapshots)
-- | and calibrate minLen from Phase 0 Go goroutine barrier (~5 us on M4 Pro).
mkParPlan :: WorkCost -> Maybe ParPlan
mkParPlan { ops, hasLoop } =
  if not hasLoop && ops < 16 then Nothing
  else
    let
      effOps = min 2048 (max ops (if hasLoop then 64 else 16))
      rawMinLen = 200000 / effOps
      minLen = max 256 (min 8192 rawMinLen)
    in
      Just { minLen, ops, hasLoop }

stripWrappers :: TcoExpr -> TcoExpr
stripWrappers expr@(TcoExpr _ syn) = case syn of
  Typed _ inner -> stripWrappers inner
  Syn.TypeApp inner _ -> stripWrappers inner
  _ -> expr

unwrapBindingBody :: TcoExpr -> TcoExpr
unwrapBindingBody expr = case stripWrappers expr of
  TcoExpr _ (Abs params body) -> (collectCurriedAbs params body).body
  TcoExpr _ (UncurriedAbs _ body) -> body
  other -> other

type PureEnv =
  { modNameStr :: String
  , localAdtCtors :: Map String (Set String)
  , localPureWorkers :: Map String PureWorkerInfo
  , globalFunctions :: Map String FunctionInfo
  }

-- | Collect conservative purity and work-cost summaries for same-module
-- | top-level bindings (delegating to cross-module aware analysis).
analyzeLocalPureWorkers
  :: forall r
   . String
  -> Map String (Set String)
  -> Array { recursive :: Boolean, bindings :: Array (Tuple Ident TcoExpr) | r }
  -> Map String PureWorkerInfo
analyzeLocalPureWorkers modNameStr localAdtCtors groups =
  analyzeLocalPureWorkersWithExternal modNameStr localAdtCtors Map.empty groups

-- | Collect conservative purity and work-cost summaries for `modNameStr` while
-- | consulting upstream cross-module `PureWorkerInfo` in `globalFunctions`.
-- | Runs 2 passes so same-module helper chains in any order are resolved.
analyzeLocalPureWorkersWithExternal
  :: forall r
   . String
  -> Map String (Set String)
  -> Map String FunctionInfo
  -> Array { recursive :: Boolean, bindings :: Array (Tuple Ident TcoExpr) | r }
  -> Map String PureWorkerInfo
analyzeLocalPureWorkersWithExternal modNameStr localAdtCtors globalFunctions groups =
  let
    pass initAcc = foldl processGroup initAcc groups
    processGroup acc group =
      if group.recursive then
        let
          seedEntry = { ops: 32, hasLoop: true }
          seeded = foldl (\m (Tuple (Ident name) _) -> Map.insert (sanitizeName name) seedEntry m) acc group.bindings
          env = { modNameStr, localAdtCtors, localPureWorkers: seeded, globalFunctions }
          checked = Array.foldM
            (\results (Tuple (Ident name) expr) -> do
              c <- analyzeExpr env Map.empty (unwrapBindingBody expr)
              let loopOps = min 4096 (max 64 (c.ops * 8))
              pure (Array.snoc results (Tuple (sanitizeName name) { ops: loopOps, hasLoop: true })))
            []
            group.bindings
        in case checked of
          Just entries -> foldl (\m (Tuple k v) -> Map.insert k v m) acc entries
          Nothing -> acc
      else
        foldl
          (\m (Tuple (Ident name) expr) ->
            let env = { modNameStr, localAdtCtors, localPureWorkers: m, globalFunctions }
            in case analyzeExpr env Map.empty (unwrapBindingBody expr) of
              Just c -> Map.insert (sanitizeName name) c m
              Nothing -> m)
          acc
          group.bindings
    fixpoint remaining prev =
      if remaining <= 0 then prev
      else
        let next = pass prev
        in if Map.size next <= Map.size prev then next
           else fixpoint (remaining - 1) next
    p1 = pass Map.empty
  in fixpoint 7 p1

envFromContext :: ExprContext -> PureEnv
envFromContext ctx =
  { modNameStr: ctx.modNameStr
  , localAdtCtors: ctx.localAdtCtors
  , localPureWorkers: ctx.localPureWorkers
  , globalFunctions: ctx.metadata.globalFunctions
  }

-- | Analyze a callback argument passed to `arrayMap`, `mapWithIndexArray`,
-- | or `filterImpl`. Fails closed (Nothing) on any effectful, partial, unsafe,
-- | unknown higher-order, or light callback.
analyzeCallback :: ExprContext -> TcoExpr -> Maybe ParPlan
analyzeCallback context cbArg =
  analyzeCallbackCostWith (envFromContext context) Map.empty cbArg >>= mkParPlan

-- | Analyze a standalone pure expression (e.g. a branch of `Control.Parallel`
-- | fork-join) and return a ParPlan iff it is guaranteed pure and non-trivial.
analyzePureExpr :: ExprContext -> TcoExpr -> Maybe ParPlan
analyzePureExpr context expr =
  analyzeExpr (envFromContext context) Map.empty expr >>= mkParPlan

-- | Match a strictly associative 32-bit Int `foldl` step `op acc rhs` or
-- | `op rhs acc` where `rhs` is pure, heavy, and independent of `acc`.
-- | Explicitly excludes `Float64` (`Number`) and `Int` multiplication (`IntMul`
-- | rounds via JS float64 before ToInt32 and is not strictly associative near 2^31).
analyzeAssocIntFold :: ExprContext -> Tuple (Maybe Ident) Level -> TcoExpr -> Maybe AssocFoldPlan
analyzeAssocIntFold context (Tuple _ accLvl) body = do
  { op, rhs } <- matchAssocStep accLvl body
  guard (not (mentionsLocal accLvl rhs))
  cost <- analyzeExpr (envFromContext context) Map.empty rhs
  par <- mkParPlan cost
  pure { op, rhs, par }

matchAssocStep :: Level -> TcoExpr -> Maybe { op :: AssocIntOp, rhs :: TcoExpr }
matchAssocStep accLvl expr@(TcoExpr an syn) = case syn of
  Typed _ inner -> matchAssocStep accLvl inner
  Syn.TypeApp inner _ -> matchAssocStep accLvl inner
  Let mbIdent lvl binding inner -> do
    guard (not (mentionsLocal accLvl binding))
    { op, rhs } <- matchAssocStep accLvl inner
    pure { op, rhs: TcoExpr an (Let mbIdent lvl binding rhs) }
  LetRec lvl bindings inner -> do
    guard (not (Foldable.any (mentionsLocal accLvl <<< snd) bindings))
    { op, rhs } <- matchAssocStep accLvl inner
    pure { op, rhs: TcoExpr an (LetRec lvl bindings rhs) }
  PrimOp (Op2 op2 l r) -> do
    assocOp <- assocOpFromPrimOp2 op2
    case pickOperand accLvl assocOp l r of
      Just m -> Just m
      Nothing ->
        if not (mentionsLocal accLvl r) then do
          m <- matchAssocStep accLvl l
          guard (m.op.opName == assocOp.opName)
          pure { op: assocOp, rhs: TcoExpr an (PrimOp (Op2 op2 m.rhs r)) }
        else if not (mentionsLocal accLvl l) then do
          m <- matchAssocStep accLvl r
          guard (m.op.opName == assocOp.opName)
          pure { op: assocOp, rhs: TcoExpr an (PrimOp (Op2 op2 l m.rhs)) }
        else Nothing
  App _ _ -> matchNamedAssocApp accLvl expr
  UncurriedApp _ _ -> matchNamedAssocApp accLvl expr
  _ -> Nothing

matchNamedAssocApp :: Level -> TcoExpr -> Maybe { op :: AssocIntOp, rhs :: TcoExpr }
matchNamedAssocApp accLvl expr =
  let
    Tuple head spine = collectGoSpine expr
    args = getGoSpineArgs spine
  in case args of
    [ l, r ] -> case stripWrappers head of
      TcoExpr _ (Var (Qualified (Just (ModuleName m)) (Ident n))) -> do
        assocOp <- assocOpFromQualified m n
        pickOperand accLvl assocOp l r
      _ -> Nothing
    _ -> Nothing

pickOperand :: Level -> AssocIntOp -> TcoExpr -> TcoExpr -> Maybe { op :: AssocIntOp, rhs :: TcoExpr }
pickOperand accLvl op l r
  | isAccLocal accLvl l = Just { op, rhs: r }
  | isAccLocal accLvl r = Just { op, rhs: l }
  | otherwise = Nothing

isAccLocal :: Level -> TcoExpr -> Boolean
isAccLocal accLvl expr = case stripWrappers expr of
  TcoExpr _ (Local _ lvl) -> lvl == accLvl
  _ -> false

mentionsLocal :: Level -> TcoExpr -> Boolean
mentionsLocal targetLvl (TcoExpr _ syn) = case syn of
  Local _ lvl -> lvl == targetLvl
  other -> Foldable.any (mentionsLocal targetLvl) other

assocOpFromPrimOp2 :: BackendOperator2 -> Maybe AssocIntOp
assocOpFromPrimOp2 = case _ of
  OpIntNum OpAdd -> Just { opName: "foldl-add", combineFn: "gopurs_runtime.IntAdd", identity: 0 }
  OpIntBitAnd -> Just { opName: "foldl-and", combineFn: "gopurs_runtime.IntBitAnd", identity: -1 }
  OpIntBitOr -> Just { opName: "foldl-or", combineFn: "gopurs_runtime.IntBitOr", identity: 0 }
  OpIntBitXor -> Just { opName: "foldl-xor", combineFn: "gopurs_runtime.IntBitXor", identity: 0 }
  _ -> Nothing

assocOpFromQualified :: String -> String -> Maybe AssocIntOp
assocOpFromQualified modName fnName = case modName, fnName of
  "Data.Semiring", "intAdd" -> Just { opName: "foldl-add", combineFn: "gopurs_runtime.IntAdd", identity: 0 }
  "Data.Int.Bits", "and" -> Just { opName: "foldl-and", combineFn: "gopurs_runtime.IntBitAnd", identity: -1 }
  "Data.Int.Bits", "or" -> Just { opName: "foldl-or", combineFn: "gopurs_runtime.IntBitOr", identity: 0 }
  "Data.Int.Bits", "xor" -> Just { opName: "foldl-xor", combineFn: "gopurs_runtime.IntBitXor", identity: 0 }
  "Data.Ord", "minInt" -> Just { opName: "foldl-min", combineFn: "gopurs_runtime.ParIntMin", identity: 2147483647 }
  "Data.Ord", "maxInt" -> Just { opName: "foldl-max", combineFn: "gopurs_runtime.ParIntMax", identity: -2147483648 }
  _, _ -> Nothing

analyzeAll :: PureEnv -> Map String WorkCost -> Array TcoExpr -> Maybe WorkCost
analyzeAll env localFns =
  Array.foldM
    (\acc e -> map (addCost acc) (analyzeExpr env localFns e))
    zeroCost

analyzeExpr :: PureEnv -> Map String WorkCost -> TcoExpr -> Maybe WorkCost
analyzeExpr env localFns (TcoExpr _ syn) = case syn of
  Typed _ inner ->
    analyzeExpr env localFns inner
  Syn.TypeApp inner _ ->
    analyzeExpr env localFns inner
  Lit lit -> case lit of
    LitInt _ -> Just zeroCost
    LitNumber _ -> Just zeroCost
    LitString _ -> Just zeroCost
    LitChar _ -> Just zeroCost
    LitBoolean _ -> Just zeroCost
    LitArray xs -> map (addCost { ops: 1, hasLoop: false }) (analyzeAll env localFns xs)
    LitRecord props -> map (addCost { ops: 1, hasLoop: false }) (analyzeAll env localFns (map (\(Prop _ v) -> v) props))
  Local _ _ ->
    Just zeroCost
  Var qual ->
    map (const zeroCost) (resolvePureVar env qual)
  PrimOp op -> case op of
    Op1 _ a ->
      map (addCost { ops: 1, hasLoop: false }) (analyzeExpr env localFns a)
    Op2 OpArrayIndex _ _ ->
      Nothing
    Op2 op2 a b -> do
      ca <- analyzeExpr env localFns a
      cb <- analyzeExpr env localFns b
      let opCost = case op2 of
            OpIntNum OpDivide -> 2
            OpIntNum OpMod -> 2
            OpIntNum OpMultiply -> 2
            OpNumberNum OpDivide -> 2
            OpStringAppend -> 4
            _ -> 1
      pure (addCost { ops: opCost, hasLoop: false } (addCost ca cb))
  Accessor e _ ->
    map (addCost { ops: 1, hasLoop: false }) (analyzeExpr env localFns e)
  Update e props -> do
    ce <- analyzeExpr env localFns e
    cp <- analyzeAll env localFns (map (\(Prop _ v) -> v) props)
    pure (addCost { ops: 1, hasLoop: false } (addCost ce cp))
  CtorSaturated _ _ _ _ fields ->
    map (addCost { ops: 1, hasLoop: false }) (analyzeAll env localFns (map snd fields))
  CtorDef _ _ _ _ ->
    Just zeroCost
  Abs _ body ->
    -- Analyze body to ensure returned closures do not hide effects/partial calls.
    map (const zeroCost) (analyzeExpr env localFns body)
  UncurriedAbs _ body ->
    map (const zeroCost) (analyzeExpr env localFns body)
  Let mbIdent lvl binding body ->
    case stripWrappers binding of
      TcoExpr _ (Abs params fnBody) -> do
        let grouped = collectCurriedAbs params fnBody
        fnCost <- analyzeExpr env localFns grouped.body
        let localFns' = Map.insert (localId mbIdent lvl) (addCost { ops: 1, hasLoop: false } fnCost) localFns
        analyzeExpr env localFns' body
      TcoExpr _ (UncurriedAbs _ fnBody) -> do
        fnCost <- analyzeExpr env localFns fnBody
        let localFns' = Map.insert (localId mbIdent lvl) (addCost { ops: 1, hasLoop: false } fnCost) localFns
        analyzeExpr env localFns' body
      _ -> do
        bindCost <- analyzeExpr env localFns binding
        bodyCost <- analyzeExpr env localFns body
        pure (addCost bindCost bodyCost)
  LetRec lvl bindings body -> do
    let
      bindingArr = NEA.toArray bindings
      seedEntry = { ops: 16, hasLoop: true }
      seededFns = foldl (\m (Tuple ident _) -> Map.insert (localId (Just ident) lvl) seedEntry m) localFns bindingArr
    checked <- Array.foldM
      (\acc (Tuple ident val) -> do
        c <- analyzeExpr env seededFns (unwrapBindingBody val)
        let loopOps = min 4096 (max 64 (c.ops * 8))
        pure (Array.snoc acc (Tuple (localId (Just ident) lvl) { ops: loopOps, hasLoop: true })))
      []
      bindingArr
    let updatedFns = foldl (\m (Tuple k v) -> Map.insert k v m) localFns checked
    bodyCost <- analyzeExpr env updatedFns body
    pure (addCost { ops: 64, hasLoop: true } bodyCost)
  Branch branches def ->
    let
      branchArr = NEA.toArray branches
      defIsFail = case stripWrappers def of
        TcoExpr _ (Fail _) -> true
        _ -> false
      isExhaustive = not defIsFail || isExhaustiveBranchArms env branchArr
    in
      if not isExhaustive then Nothing
      else do
        defCost <- if defIsFail then Just zeroCost else analyzeExpr env localFns def
        res <- Array.foldM
          (\acc (Pair cond branchBody) -> do
            cc <- analyzeExpr env localFns cond
            cb <- analyzeExpr env localFns branchBody
            pure
              { condCost: addCost acc.condCost (addCost { ops: 1, hasLoop: false } cc)
              , bodyCost: maxBranchCost acc.bodyCost cb
              })
          { condCost: zeroCost, bodyCost: defCost }
          branchArr
        pure (addCost res.condCost res.bodyCost)
  App fn args ->
    analyzeApp env localFns fn (NEA.toArray args)
  UncurriedApp fn args ->
    analyzeApp env localFns fn args
  EffectBind _ _ _ _ -> Nothing
  EffectPure _ -> Nothing
  EffectDefer _ -> Nothing
  PrimEffect _ -> Nothing
  UncurriedEffectApp _ _ -> Nothing
  UncurriedEffectAbs _ _ -> Nothing
  Fail _ -> Nothing
  PrimUndefined -> Nothing

analyzeApp :: PureEnv -> Map String WorkCost -> TcoExpr -> Array TcoExpr -> Maybe WorkCost
analyzeApp env localFns fn args =
  case stripWrappers fn, args of
    TcoExpr _ (Var (Qualified (Just (ModuleName m)) (Ident n))), [ cb, arr ]
      | (m == "Data.Functor" && n == "arrayMap")
        || (m == "Data.FunctorWithIndex" && n == "mapWithIndexArray")
        || (m == "Data.Array" && (n == "filter" || n == "filterImpl" || n == "concatMap" || n == "mapMaybe")) -> do
          cbCost <- analyzeCallbackCostWith env localFns cb
          arrCost <- analyzeExpr env localFns arr
          let loopOps = min 4096 (max 64 (cbCost.ops * 8))
          pure (addCost { ops: loopOps, hasLoop: true } arrCost)
    TcoExpr _ (Var (Qualified (Just (ModuleName "Control.Bind")) (Ident "arrayBind"))), [ arr, cb ] -> do
      cbCost <- analyzeCallbackCostWith env localFns cb
      arrCost <- analyzeExpr env localFns arr
      let loopOps = min 4096 (max 64 (cbCost.ops * 8))
      pure (addCost { ops: loopOps, hasLoop: true } arrCost)
    TcoExpr _ (Var (Qualified (Just (ModuleName "Data.Foldable")) (Ident n))), [ cb, initVal, arr ]
      | n == "foldlArray" || n == "foldrArray" -> do
      cbCost <- analyzeCallbackCostWith env localFns cb
      initCost <- analyzeExpr env localFns initVal
      arrCost <- analyzeExpr env localFns arr
      let loopOps = min 4096 (max 64 (cbCost.ops * 8))
      pure (addCost { ops: loopOps, hasLoop: true } (addCost initCost arrCost))
    TcoExpr _ (Var (Qualified (Just (ModuleName "Data.Array")) (Ident n))), [ cb, a, b ]
      | n == "zipWith" || n == "zipWithImpl" -> do
          cbCost <- analyzeCallbackCostWith env localFns cb
          aCost <- analyzeExpr env localFns a
          bCost <- analyzeExpr env localFns b
          let loopOps = min 4096 (max 64 (cbCost.ops * 8))
          pure (addCost { ops: loopOps, hasLoop: true } (addCost aCost bCost))
    _, _ -> do
      calleeCost <- analyzeCallee env localFns fn
      argsCost <- analyzeAll env localFns args
      pure (addCost calleeCost argsCost)

analyzeCallbackCostWith :: PureEnv -> Map String WorkCost -> TcoExpr -> Maybe WorkCost
analyzeCallbackCostWith env localFns cbArg =
  case stripWrappers cbArg of
    TcoExpr _ (Abs params body) ->
      let grouped = collectCurriedAbs params body
      in analyzeExpr env localFns grouped.body
    TcoExpr _ (UncurriedAbs _ body) ->
      analyzeExpr env localFns body
    TcoExpr _ (Let mbIdent lvl binding inner) ->
      case stripWrappers binding of
        TcoExpr _ (Abs params fnBody) -> do
          let grouped = collectCurriedAbs params fnBody
          fnCost <- analyzeExpr env localFns grouped.body
          let localFns' = Map.insert (localId mbIdent lvl) (addCost { ops: 1, hasLoop: false } fnCost) localFns
          analyzeCallbackCostWith env localFns' inner
        TcoExpr _ (UncurriedAbs _ fnBody) -> do
          fnCost <- analyzeExpr env localFns fnBody
          let localFns' = Map.insert (localId mbIdent lvl) (addCost { ops: 1, hasLoop: false } fnCost) localFns
          analyzeCallbackCostWith env localFns' inner
        _ -> do
          bindCost <- analyzeExpr env localFns binding
          innerCost <- analyzeCallbackCostWith env localFns inner
          pure (addCost bindCost innerCost)
    TcoExpr _ (LetRec lvl bindings inner) -> do
      let
        bindingArr = NEA.toArray bindings
        seedEntry = { ops: 16, hasLoop: true }
        seededFns = foldl (\m (Tuple ident _) -> Map.insert (localId (Just ident) lvl) seedEntry m) localFns bindingArr
      checked <- Array.foldM
        (\acc (Tuple ident val) -> do
          c <- analyzeExpr env seededFns (unwrapBindingBody val)
          let loopOps = min 4096 (max 64 (c.ops * 8))
          pure (Array.snoc acc (Tuple (localId (Just ident) lvl) { ops: loopOps, hasLoop: true })))
        []
        bindingArr
      let updatedFns = foldl (\m (Tuple k v) -> Map.insert k v m) localFns checked
      innerCost <- analyzeCallbackCostWith env updatedFns inner
      pure (addCost { ops: 64, hasLoop: true } innerCost)
    TcoExpr _ (Local mbIdent lvl) ->
      Map.lookup (localId mbIdent lvl) localFns
    TcoExpr _ (Var qual) ->
      resolvePureCall env qual
    expr ->
      let
        Tuple head spine = collectGoSpine expr
        appliedArgs = getGoSpineArgs spine
      in
        if Array.null appliedArgs then Nothing
        else do
          calleeCost <- analyzeCallee env localFns head
          argsCost <- analyzeAll env localFns appliedArgs
          pure (addCost calleeCost argsCost)

isExhaustiveBranchArms :: PureEnv -> Array (Pair TcoExpr) -> Boolean
isExhaustiveBranchArms env arms =
  hasUnconditional || hasComplementaryPair || hasClosedSumTags
  where
  hasUnconditional = Array.any (\(Pair cond _) -> case stripWrappers cond of
    TcoExpr _ (Lit (LitBoolean true)) -> true
    _ -> false) arms

  sameLocal a b = case stripWrappers a, stripWrappers b of
    TcoExpr _ (Local _ l1), TcoExpr _ (Local _ l2) -> l1 == l2
    _, _ -> false

  boolPolarity expr = case stripWrappers expr of
    TcoExpr _ (Local _ lvl) -> Just { lvl, pos: true }
    TcoExpr _ (PrimOp (Op1 OpBooleanNot inner)) -> case stripWrappers inner of
      TcoExpr _ (Local _ lvl) -> Just { lvl, pos: false }
      _ -> Nothing
    TcoExpr _ (PrimOp (Op2 (OpBooleanOrd OpEq) a b)) -> case stripWrappers a, stripWrappers b of
      TcoExpr _ (Local _ lvl), TcoExpr _ (Lit (LitBoolean flag)) -> Just { lvl, pos: flag }
      TcoExpr _ (Lit (LitBoolean flag)), TcoExpr _ (Local _ lvl) -> Just { lvl, pos: flag }
      _, _ -> Nothing
    TcoExpr _ (PrimOp (Op2 (OpBooleanOrd OpNotEq) a b)) -> case stripWrappers a, stripWrappers b of
      TcoExpr _ (Local _ lvl), TcoExpr _ (Lit (LitBoolean flag)) -> Just { lvl, pos: not flag }
      TcoExpr _ (Lit (LitBoolean flag)), TcoExpr _ (Local _ lvl) -> Just { lvl, pos: not flag }
      _, _ -> Nothing
    _ -> Nothing

  hasComplementaryPair = case arms of
    [ Pair c1 _, Pair c2 _ ] ->
      case boolPolarity c1, boolPolarity c2 of
        Just p1, Just p2 -> p1.lvl == p2.lvl && p1.pos /= p2.pos
        _, _ -> case stripWrappers c1, stripWrappers c2 of
          TcoExpr _ (PrimOp (Op2 (OpIntOrd OpEq) a1 b1)), TcoExpr _ (PrimOp (Op2 (OpIntOrd OpNotEq) a2 b2)) ->
            sameLocal a1 a2 && sameLocal b1 b2
          TcoExpr _ (PrimOp (Op2 (OpIntOrd OpNotEq) a1 b1)), TcoExpr _ (PrimOp (Op2 (OpIntOrd OpEq) a2 b2)) ->
            sameLocal a1 a2 && sameLocal b1 b2
          _, _ -> false
    _ -> false

  extractTagCheck (Pair cond _) = case stripWrappers cond of
    TcoExpr _ (PrimOp (Op1 (OpIsTag (Qualified mbMod (Ident ctor))) scrut)) ->
      case stripWrappers scrut of
        TcoExpr _ (Local _ lvl) ->
          let modKey = case mbMod of
                Nothing -> env.modNameStr
                Just (ModuleName m) -> m
          in Just { lvl, mbMod, modKey, ctor }
        _ -> Nothing
    _ -> Nothing

  isSameModuleTag tag = case tag.mbMod of
    Nothing -> true
    Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m == env.modNameStr

  hasClosedSumTags = case Array.foldM (\acc p -> map (Array.snoc acc) (extractTagCheck p)) [] arms of
    Just tags -> case Array.head tags of
      Just first | Array.all (\t -> t.lvl == first.lvl && t.modKey == first.modKey) tags ->
        let names = Set.fromFoldable (map _.ctor tags)
        in if isSameModuleTag first then
            case Map.lookup first.ctor env.localAdtCtors of
              Just required -> Set.subset required names
              Nothing -> false
           else case first.modKey of
            "Data.Maybe" -> Set.member "Just" names && Set.member "Nothing" names
            "Data.Either" -> Set.member "Left" names && Set.member "Right" names
            "Data.Ordering" -> Set.member "LT" names && Set.member "EQ" names && Set.member "GT" names
            _ -> false
      _ -> false
    Nothing -> false

analyzeCallee :: PureEnv -> Map String WorkCost -> TcoExpr -> Maybe WorkCost
analyzeCallee env localFns fn = case stripWrappers fn of
  TcoExpr _ (Local mbIdent lvl) ->
    Map.lookup (localId mbIdent lvl) localFns
  TcoExpr _ (Var qual) ->
    resolvePureCall env qual
  TcoExpr _ (Abs params body) ->
    let grouped = collectCurriedAbs params body
    in analyzeExpr env localFns grouped.body
  TcoExpr _ (UncurriedAbs _ body) ->
    analyzeExpr env localFns body
  TcoExpr _ (App innerFn innerArgs) ->
    analyzeApp env localFns innerFn (NEA.toArray innerArgs)
  TcoExpr _ (UncurriedApp innerFn innerArgs) ->
    analyzeApp env localFns innerFn innerArgs
  _ -> Nothing

resolvePureVar :: PureEnv -> Qualified Ident -> Maybe WorkCost
resolvePureVar = resolvePureCall

resolvePureCall :: PureEnv -> Qualified Ident -> Maybe WorkCost
resolvePureCall env (Qualified mbMod (Ident name)) =
  let
    isLocal = case mbMod of
      Nothing -> true
      Just (ModuleName m) -> String.replaceAll (Pattern ".") (Replacement "_") m == env.modNameStr
  in
    if isLocal then
      Map.lookup (sanitizeName name) env.localPureWorkers
    else case mbMod of
      Just (ModuleName m) ->
        if isForbiddenModule m then Nothing
        else case Map.lookup (m <> "." <> name) env.globalFunctions >>= _.pureWorker of
          Just pw -> Just pw
          Nothing -> pureImportedCost m name
      Nothing -> Nothing

-- | Conservative whitelist of pure, non-trapping standard library functions.
-- | Explicitly rejects Effect*, ST*, Partial*, Unsafe*, Debug*, Foreign*, and
-- | partial array/index helpers.
pureImportedCost :: String -> String -> Maybe WorkCost
pureImportedCost modName fnName =
  if isForbiddenModule modName then Nothing
  else if modName == "Data.Array" then
    if Set.member fnName safeDataArrayFns then Just { ops: 4, hasLoop: false }
    else Nothing
  else if Set.member modName pureStdlibModules then
    Just { ops: importedOpWeight modName fnName, hasLoop: false }
  else
    Nothing

isForbiddenModule :: String -> Boolean
isForbiddenModule m =
  String.indexOf (Pattern "Effect") m == Just 0
    || String.indexOf (Pattern "Control.Monad.ST") m == Just 0
    || String.indexOf (Pattern "Data.Array.ST") m == Just 0
    || String.indexOf (Pattern "Data.Array.Partial") m == Just 0
    || String.indexOf (Pattern "Partial") m == Just 0
    || String.indexOf (Pattern "Unsafe") m == Just 0
    || String.indexOf (Pattern "Debug") m == Just 0
    || String.indexOf (Pattern "Foreign") m == Just 0

safeDataArrayFns :: Set String
safeDataArrayFns = Set.fromFoldable
  [ "length", "null", "index", "indexImpl", "range", "rangeImpl"
  , "replicate", "replicateImpl", "reverse", "slice", "sliceImpl"
  , "concat", "snoc", "cons", "take", "drop", "takeEnd", "dropEnd"
  , "updateAt", "_updateAt", "insertAt", "_insertAt", "deleteAt", "_deleteAt"
  , "head", "tail", "last", "init", "uncons", "unsnoc", "catMaybes"
  , "zip", "unzip", "singleton"
  ]

pureStdlibModules :: Set String
pureStdlibModules = Set.fromFoldable
  [ "Control.Category"
  , "Control.Semigroupoid"
  , "Data.Boolean"
  , "Data.Function"
  , "Data.Int"
  , "Data.Int.Bits"
  , "Data.Number"
  , "Data.Number.Format"
  , "Data.Float32"
  , "Data.EuclideanRing"
  , "Data.Semiring"
  , "Data.Ring"
  , "Data.CommutativeRing"
  , "Data.DivisionRing"
  , "Data.Eq"
  , "Data.Ord"
  , "Data.Ordering"
  , "Data.HeytingAlgebra"
  , "Data.BooleanAlgebra"
  , "Data.Semigroup"
  , "Data.Monoid"
  , "Data.Tuple"
  , "Data.Maybe"
  , "Data.Either"
  , "Data.Show"
  , "Data.Bounded"
  , "Data.Enum"
  , "Data.Newtype"
  , "Data.Char"
  , "Data.String.CodeUnits"
  , "Data.String.CodePoints"
  , "Data.String.Common"
  , "Record"
  ]

importedOpWeight :: String -> String -> Int
importedOpWeight modName fnName = case modName of
  "Data.Number" -> case fnName of
    "sin" -> 8
    "cos" -> 8
    "tan" -> 8
    "asin" -> 8
    "acos" -> 8
    "atan" -> 8
    "atan2" -> 8
    "exp" -> 8
    "log" -> 8
    "pow" -> 10
    "sqrt" -> 4
    _ -> 2
  "Data.Show" -> 8
  "Data.String.Common" -> 6
  "Data.String.CodeUnits" -> 4
  "Data.String.CodePoints" -> 6
  "Data.EuclideanRing" -> 2
  _ -> 1
