module Gopurs.Intrinsics.ArrayIntrinsics.AutoPar
  ( ParPlan
  , AssocIntOp
  , AssocFoldPlan
  , analyzeLocalPureWorkers
  , analyzeLocalPureWorkersWithExternal
  , analyzeCallback
  , analyzePureExpr
  , analyzePureWorkerBody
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
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(GetProp), BackendEffect(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorNum(..), BackendOperatorOrd(..), BackendSyntax(..), Level, Pair(..))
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
      effOps = min 4096 (max ops (if hasLoop then 64 else 16))
      rawMinLen = 200000 / effOps
      minLen = if hasLoop && ops >= 2000 then 32 else max 256 (min 8192 rawMinLen)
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

-- | Verify that a self-recursive worker body is strictly pure and return the
-- | non-self leaf work cost (seeding the self-call itself as pure with
-- | `hasLoop: false` so `isHeavyLeaf` reflects actual per-call / leaf helper
-- | work rather than self-recursion alone).
analyzePureWorkerBody :: ExprContext -> String -> TcoExpr -> Maybe { ops :: Int, hasLoop :: Boolean }
analyzePureWorkerBody context fnIdent expr =
  let
    env0 = envFromContext context
    env = env0 { localPureWorkers = Map.insert (sanitizeName fnIdent) { ops: 2, hasLoop: false } env0.localPureWorkers }
  in
    analyzeExpr env Map.empty expr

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
    TcoExpr _ (Var (Qualified (Just (ModuleName "Control.Monad.ST.Internal")) (Ident "run"))), [ stAction ] ->
      analyzeSTAction env localFns stAction
    _, _ -> do
      calleeCost <- analyzeCallee env localFns fn
      argsCost <- analyzeAll env localFns args
      pure (addCost calleeCost argsCost)

-- | Analyze a self-contained `ST.run` action (`forall r. ST r a`).
-- | Strictly rejects `unsafeThaw*`, `Effect.*`, `Unsafe.*`, `Partial.*`,
-- | `Debug.*`, `Foreign.*`, and `Control.Monad.ST.Global` so parallel workers
-- | can never alias or mutate shared outer arrays/state (`-race` safe).
analyzeSTAction :: PureEnv -> Map String WorkCost -> TcoExpr -> Maybe WorkCost
analyzeSTAction env localFns0 = go localFns0
  where
  go lf expr@(TcoExpr _ syn) = case syn of
    Typed _ inner -> go lf inner
    Syn.TypeApp inner _ -> go lf inner
    EffectDefer inner -> go lf inner
    EffectPure val -> analyzeExpr env lf val
    EffectBind mbIdent lvl binding cont -> do
      c1 <- go lf binding
      let lf' = Map.delete (localId mbIdent lvl) lf
      c2 <- go lf' cont
      pure (addCost { ops: 1, hasLoop: false } (addCost c1 c2))
    PrimEffect eff -> case eff of
      EffectRefNew initVal -> map (addCost { ops: 2, hasLoop: false }) (analyzeExpr env lf initVal)
      EffectRefRead refExpr -> map (addCost { ops: 1, hasLoop: false }) (analyzeExpr env lf refExpr)
      EffectRefWrite refExpr valExpr -> do
        c1 <- analyzeExpr env lf refExpr
        c2 <- analyzeExpr env lf valExpr
        pure (addCost { ops: 2, hasLoop: false } (addCost c1 c2))
    Let mbIdent lvl binding body ->
      case stripWrappers binding of
        TcoExpr _ (Abs params fnBody) ->
          let grouped = collectCurriedAbs params fnBody
          in case go lf grouped.body of
            Just fnCost ->
              let lf' = Map.insert (localId mbIdent lvl) (addCost { ops: 1, hasLoop: false } fnCost) lf
              in go lf' body
            Nothing -> do
              fnCost <- analyzeExpr env lf grouped.body
              let lf' = Map.insert (localId mbIdent lvl) (addCost { ops: 1, hasLoop: false } fnCost) lf
              go lf' body
        TcoExpr _ (UncurriedAbs _ fnBody) ->
          case go lf fnBody of
            Just fnCost ->
              let lf' = Map.insert (localId mbIdent lvl) (addCost { ops: 1, hasLoop: false } fnCost) lf
              in go lf' body
            Nothing -> do
              fnCost <- analyzeExpr env lf fnBody
              let lf' = Map.insert (localId mbIdent lvl) (addCost { ops: 1, hasLoop: false } fnCost) lf
              go lf' body
        TcoExpr _ (UncurriedEffectAbs _ fnBody) -> do
          fnCost <- go lf fnBody
          let lf' = Map.insert (localId mbIdent lvl) (addCost { ops: 1, hasLoop: false } fnCost) lf
          go lf' body
        _ -> do
          case go lf binding of
            Just c1 ->
              let lf' = Map.insert (localId mbIdent lvl) c1 lf
              in map (addCost c1) (go lf' body)
            Nothing -> do
              c1 <- analyzeExpr env lf binding
              c2 <- go lf body
              pure (addCost c1 c2)
    LetRec lvl bindings body -> do
      let
        bindingArr = NEA.toArray bindings
        seedEntry = { ops: 16, hasLoop: true }
        seeded = foldl (\m (Tuple ident _) -> Map.insert (localId (Just ident) lvl) seedEntry m) lf bindingArr
      checked <- Array.foldM
        (\acc (Tuple ident val) ->
          let b = unwrapBindingBody val
          in case go seeded b of
            Just c -> pure (Array.snoc acc (Tuple (localId (Just ident) lvl) { ops: min 4096 (max 64 (c.ops * 8)), hasLoop: true }))
            Nothing -> do
              c <- analyzeExpr env seeded b
              pure (Array.snoc acc (Tuple (localId (Just ident) lvl) { ops: min 4096 (max 64 (c.ops * 8)), hasLoop: true })))
        []
        bindingArr
      let updated = foldl (\m (Tuple k v) -> Map.insert k v m) lf checked
      cBody <- go updated body
      pure (addCost { ops: 64, hasLoop: true } cBody)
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
          defCost <- if defIsFail then Just zeroCost else go lf def
          res <- Array.foldM
            (\acc (Pair cond branchBody) -> do
              cc <- analyzeExpr env lf cond
              cb <- go lf branchBody
              pure
                { condCost: addCost acc.condCost (addCost { ops: 1, hasLoop: false } cc)
                , bodyCost: maxBranchCost acc.bodyCost cb
                })
            { condCost: zeroCost, bodyCost: defCost }
            branchArr
          pure (addCost res.condCost res.bodyCost)
    UncurriedEffectApp fn args -> goSTCall lf fn args
    App _ _ ->
      let Tuple head spine = collectGoSpine expr
      in goSTCall lf head (getGoSpineArgs spine)
    UncurriedApp fn args -> goSTCall lf fn args
    Var (Qualified (Just (ModuleName "Data.Array.ST")) (Ident n))
      | n == "new" || n == "newImpl" -> Just { ops: 3, hasLoop: false }
    _ -> analyzeExpr env lf expr

  goSTCallback lf cb = case stripWrappers cb of
    TcoExpr _ (Abs params body) -> go lf (collectCurriedAbs params body).body
    TcoExpr _ (UncurriedAbs _ body) -> go lf body
    TcoExpr _ (UncurriedEffectAbs _ body) -> go lf body
    TcoExpr _ (Local mbIdent lvl) -> Map.lookup (localId mbIdent lvl) lf
    _ -> Nothing

  goSTCall lf fn args = case stripWrappers fn of
    TcoExpr _ (Local mbIdent lvl) -> do
      cFn <- Map.lookup (localId mbIdent lvl) lf
      cArgs <- analyzeAll env lf args
      pure (addCost cFn cArgs)
    TcoExpr _ (Accessor dict (GetProp "map")) -> case args of
      [ pureFn, act ] | isSTDict dict -> do
        cFn <- analyzeCallbackCostWith env lf pureFn
        cAct <- go lf act
        pure (addCost { ops: 1, hasLoop: false } (addCost cFn cAct))
      _ -> Nothing
    TcoExpr _ (Var (Qualified Nothing ident)) -> do
      cFn <- resolvePureCall env (Qualified Nothing ident)
      cArgs <- analyzeAll env lf args
      pure (addCost cFn cArgs)
    TcoExpr _ (Var (Qualified (Just (ModuleName m)) (Ident n))) -> case m of
      "Control.Monad.ST.Internal" ->
        if isBase "for" n then case args of
          [ lo, hi, cb ] -> do
            cLo <- analyzeExpr env lf lo
            cHi <- analyzeExpr env lf hi
            cCb <- goSTCallback lf cb
            pure (addCost { ops: min 4096 (max 128 (cCb.ops * 16)), hasLoop: true } (addCost cLo cHi))
          _ -> Nothing
        else if isBase "while" n then case args of
          [ cond, body ] -> do
            cCond <- go lf cond
            cBody <- go lf body
            pure { ops: min 4096 (max 256 ((cCond.ops + cBody.ops) * 16)), hasLoop: true }
          _ -> Nothing
        else if isBase "until" n then case args of
          [ body ] -> do
            cBody <- go lf body
            pure { ops: min 4096 (max 256 (cBody.ops * 16)), hasLoop: true }
          _ -> Nothing
        else if isBase "foreach" n then case args of
          [ arr, cb ] -> do
            cArr <- analyzeExpr env lf arr
            cCb <- goSTCallback lf cb
            pure (addCost { ops: min 4096 (max 128 (cCb.ops * 16)), hasLoop: true } cArr)
          _ -> Nothing
        else if Set.member n safeSTInternalFns then
          case n, args of
            "map_", [ pureFn, act ] -> do
              cFn <- analyzeCallbackCostWith env lf pureFn
              cAct <- go lf act
              pure (addCost { ops: 1, hasLoop: false } (addCost cFn cAct))
            "bind_", [ act, cb ] -> do
              c1 <- go lf act
              c2 <- goSTCallback lf cb
              pure (addCost { ops: 1, hasLoop: false } (addCost c1 c2))
            _, _ -> map (addCost { ops: 2, hasLoop: false }) (analyzeAll env lf args)
        else Nothing
      "Control.Monad.ST.Ref" ->
        if Set.member n safeSTRefFns then
          map (addCost { ops: 2, hasLoop: false }) (analyzeAll env lf args)
        else Nothing
      "Data.Array.ST" ->
        -- Strictly reject unsafeThaw / unsafeThawImpl (aliases outer immutable Array!).
        if Set.member n safeSTArrayFns then
          map (addCost { ops: 3, hasLoop: false }) (analyzeAll env lf args)
        else Nothing
      "Data.Functor" -> case n, args of
        "void", [ dict, act ] | isSTDict dict -> go lf act
        "voidRight", [ dict, v, act ] | isSTDict dict -> addCost <$> analyzeExpr env lf v <*> go lf act
        "voidLeft", [ dict, act, v ] | isSTDict dict -> addCost <$> go lf act <*> analyzeExpr env lf v
        "map", [ dict, f, act ] | isSTDict dict -> addCost <$> analyzeCallbackCostWith env lf f <*> go lf act
        _, _ -> Nothing
      "Control.Apply" -> case n, args of
        "applyFirst", [ dict, a, b ] | isSTDict dict -> addCost <$> go lf a <*> go lf b
        "applySecond", [ dict, a, b ] | isSTDict dict -> addCost <$> go lf a <*> go lf b
        _, _ -> Nothing
      "Control.Applicative" -> case n, args of
        "pure", [ dict, v ] | isSTDict dict -> analyzeExpr env lf v
        "when", [ dict, c, act ] | isSTDict dict -> addCost <$> analyzeExpr env lf c <*> go lf act
        "unless", [ dict, c, act ] | isSTDict dict -> addCost <$> analyzeExpr env lf c <*> go lf act
        _, _ -> Nothing
      _ -> do
        cFn <- resolvePureCall env (Qualified (Just (ModuleName m)) (Ident n))
        cArgs <- analyzeAll env lf args
        pure (addCost cFn cArgs)
    _ -> Nothing

  isBase base n = n == base || n == (base <> "Impl") || String.indexOf (Pattern (base <> "__")) n == Just 0

  isSTDict d = case stripWrappers d of
    TcoExpr _ (Var (Qualified (Just (ModuleName "Control.Monad.ST.Internal")) (Ident nm))) ->
      nm == "functorST" || nm == "applyST" || nm == "applicativeST" || nm == "bindST" || nm == "monadST"
    TcoExpr _ (App inner _) -> case stripWrappers inner of
      TcoExpr _ (Accessor d2 (GetProp _)) -> isSTDict d2
      _ -> false
    _ -> false

safeSTInternalFns :: Set String
safeSTInternalFns = Set.fromFoldable
  [ "new", "newImpl", "read", "write", "modify", "modify'", "modifyImpl"
  , "pure_", "map_", "bind_"
  ]

safeSTRefFns :: Set String
safeSTRefFns = Set.fromFoldable
  [ "new", "read", "write", "modify", "modify'" ]

safeSTArrayFns :: Set String
safeSTArrayFns = Set.fromFoldable
  [ "new", "newImpl", "thaw", "thawImpl", "clone", "cloneImpl"
  , "freeze", "freezeImpl", "unsafeFreeze", "unsafeFreezeImpl"
  , "peek", "peekImpl", "poke", "pokeImpl"
  , "push", "pushImpl", "pushAll", "pushAllImpl"
  , "pop", "popImpl", "shift", "shiftImpl", "unshift", "unshiftImpl"
  , "splice", "spliceImpl", "length", "lengthImpl"
  , "sort", "sortBy", "sortByImpl", "reverse", "reverseImpl"
  ]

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
  hasUnconditional || hasComplementaryPair || hasClosedSumTags || hasClosedProductTags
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
        in case closedCtorSet first of
          Just required -> Set.subset required names
          Nothing -> false
      _ -> false
    Nothing -> false

  closedCtorSet tag =
    if isSameModuleTag tag then Map.lookup tag.ctor env.localAdtCtors
    else case tag.modKey of
      "Data.Maybe" -> Just (Set.fromFoldable [ "Just", "Nothing" ])
      "Data.Either" -> Just (Set.fromFoldable [ "Left", "Right" ])
      "Data.Ordering" -> Just (Set.fromFoldable [ "LT", "EQ", "GT" ])
      _ -> Nothing

  extractConjTags expr = case stripWrappers expr of
    TcoExpr _ (PrimOp (Op2 OpBooleanAnd a b)) -> do
      ta <- extractConjTags a
      tb <- extractConjTags b
      pure (ta <> tb)
    TcoExpr _ (PrimOp (Op1 (OpIsTag (Qualified mbMod (Ident ctor))) scrut)) ->
      case stripWrappers scrut of
        TcoExpr _ (Local _ lvl) ->
          let modKey = case mbMod of
                Nothing -> env.modNameStr
                Just (ModuleName m) -> m
          in Just [ { lvl, mbMod, modKey, ctor } ]
        _ -> Nothing
    _ -> Nothing

  -- General exhaustiveness check for 2-scrutinee closed-ADT matches such as
  -- `case a, b of ...` (e.g. `RTrie x RTrie`, `BTree x BTree`, `Maybe x Maybe`).
  hasClosedProductTags = case Array.foldM (\acc (Pair c _) -> map (Array.snoc acc) (extractConjTags c)) [] arms of
    Just armTagLists ->
      let
        allTags = Array.concat armTagLists
        domains = foldl
          (\m tag ->
            case closedCtorSet tag of
              Just req -> Map.insert tag.lvl req m
              Nothing -> m)
          Map.empty
          allTags
        allHaveDomains = Array.all (\t -> Map.member t.lvl domains) allTags
      in
        if not allHaveDomains || Map.size domains /= 2 then false
        else case (Map.toUnfoldable domains :: Array (Tuple Level (Set String))) of
          [ Tuple l1 s1, Tuple l2 s2 ] ->
            let
              c1s = Array.fromFoldable s1
              c2s = Array.fromFoldable s2
            in
              Array.length c1s * Array.length c2s <= 64
                && Array.all (\c1 ->
                     Array.all (\c2 ->
                       Array.any (\armTags ->
                         Array.all (\t ->
                           (t.lvl == l1 && t.ctor == c1) || (t.lvl == l2 && t.ctor == c2)
                         ) armTags
                       ) armTagLists
                     ) c2s
                   ) c1s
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
  , "Data.Unit"
  , "Data.Void"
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
