module Gopurs.Opt.Fusion.GenericFusion
  ( optimize
  ) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Foldable (foldM, foldl)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Newtype (unwrap)
import Data.Set as Set
import Data.String as String
import Data.String.Pattern (Pattern(..))
import Data.Tuple (Tuple(..))
import Gopurs.Opt.Effects.ImmediateApplications.Scope (maximumLevel)
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ConstructorType(..), ExprType(ADT, Any, Boolean, Func, Int, String), Ident(..), Literal(..), ModuleName(..), Prop(..), ProperName(..), Qualified(..))
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendOperatorOrd(..), BackendSyntax(..), Level(..), Pair(..))

-- Deforest `Data.Eq.Generic.genericEq`, `Data.Ord.Generic.genericCompare`, and
-- `Data.Show.Generic.genericShow` directly into constructor-tag switches using
-- the module's derived `Data.Generic.Rep.Generic` `from` mapping, eliminating
-- all intermediate `Inl`/`Inr`/`Product`/`NoArguments` allocations.
--
-- Also extracts direct module-local worker bindings for fused `Eq`/`Ord`/`Show`
-- dictionary instances and rewrites saturated same-module dictionary calls to
-- invoke those workers directly without `Apply`/`Apply2` or `CoerceToStruct`.
optimize :: BackendModule -> BackendModule
optimize mod =
  let
    modName = mod.name
    modBindings = foldl
      (\acc group -> foldl (\m (Tuple ident expr) -> Map.insert (unwrap ident) expr m) acc group.bindings)
      Map.empty
      mod.bindings
    -- Phase 1: Rewrite genericEq / genericCompare / genericShow across bindings,
    -- and collect direct worker bindings for top-level Eq/Ord/Show instances.
    phase1 = foldl
      (\st group ->
        let
          res = foldl
            (\gst (Tuple ident expr) ->
              let
                rw = rewriteExpr modName modBindings Map.empty expr
              in case extractDirectWorker modName (unwrap ident) rw of
                Just w ->
                  { bindings: Array.snoc gst.bindings (Tuple ident w.wrappedDict)
                  , workers: Array.snoc gst.workers { recursive: false, bindings: [ Tuple (Ident w.workerName) w.workerExpr ] }
                  , workerMap: Map.insert (Tuple (unwrap ident) w.prop) { workerName: w.workerName, arity: w.arity, workerType: w.workerType } gst.workerMap
                  }
                Nothing ->
                  gst { bindings = Array.snoc gst.bindings (Tuple ident rw) }
            )
            { bindings: [], workers: [], workerMap: st.workerMap }
            group.bindings
        in
          { groups: st.groups <> res.workers <> [ group { bindings = res.bindings } ]
          , workerMap: res.workerMap
          }
      )
      { groups: [], workerMap: Map.empty }
      mod.bindings
    -- Phase 2: Rewrite saturated same-module calls to those fused Eq/Ord/Show
    -- instances into direct calls to the lifted worker bindings.
    finalGroups =
      if Map.isEmpty phase1.workerMap then phase1.groups
      else map (\group -> group
        { bindings = map (\(Tuple ident expr) ->
            if isDirectWorkerName (unwrap ident) then Tuple ident expr
            else Tuple ident (rewriteDirectCalls modName phase1.workerMap expr)) group.bindings
        }) phase1.groups
  in
    mod { bindings = finalGroups }

isDirectWorkerName :: String -> Boolean
isDirectWorkerName name =
  Array.any (\p -> String.indexOf (Pattern p) name == Just 0)
    [ "__gopurs_generic_eq_", "__gopurs_generic_cmp_", "__gopurs_generic_show_" ]

type DirectWorkerInfo =
  { workerName :: String
  , arity :: Int
  , workerType :: ExprType
  }

type GenericArm =
  { ctorQual :: Qualified Ident
  , sumPath :: Array Boolean -- false = Inl, true = Inr
  , fields :: Array { accessor :: BackendAccessor, fieldTy :: ExprType }
  }

type GenericShape =
  { valType :: ExprType
  , arms :: Array GenericArm
  }

strip :: NeutralExpr -> NeutralExpr
strip (NeutralExpr syn) = case syn of
  Typed _ inner -> strip inner
  TypeApp inner _ -> strip inner
  _ -> NeutralExpr syn

exprTypeOf :: NeutralExpr -> ExprType
exprTypeOf (NeutralExpr syn) = case syn of
  Typed ty _ -> ty
  TypeApp inner _ -> exprTypeOf inner
  _ -> Any

collectSpine :: NeutralExpr -> Tuple NeutralExpr (Array NeutralExpr)
collectSpine = go []
  where
  go acc expr = case strip expr of
    NeutralExpr (App fn args) -> go (NEA.toArray args <> acc) fn
    other -> Tuple other acc

namedQual :: String -> String -> NeutralExpr -> Boolean
namedQual modStr nameStr expr = case strip expr of
  NeutralExpr (Var (Qualified (Just (ModuleName m)) (Ident n))) -> m == modStr && n == nameStr
  _ -> false

resolveRef :: ModuleName -> Map.Map String NeutralExpr -> Map.Map Level NeutralExpr -> NeutralExpr -> NeutralExpr
resolveRef modName modBindings localEnv expr = case strip expr of
  NeutralExpr (Local _ lvl) -> case Map.lookup lvl localEnv of
    Just bound -> resolveRef modName modBindings localEnv bound
    Nothing -> expr
  NeutralExpr (Var (Qualified mbMod (Ident name)))
    | mbMod == Just modName || mbMod == Nothing -> case Map.lookup name modBindings of
        Just bound -> bound
        Nothing -> expr
  _ -> expr

type PeeledLet =
  { ident :: Maybe Ident
  , level :: Level
  , value :: NeutralExpr
  , envBefore :: Map.Map Level NeutralExpr
  }

-- Unwrap a `Let`-chain into localEnv and return the peeled bindings (outer-to-inner)
-- alongside the inner expression so any referenced binding can be re-wrapped.
peelLetsCollected :: Map.Map Level NeutralExpr -> NeutralExpr -> { env :: Map.Map Level NeutralExpr, lets :: Array PeeledLet, body :: NeutralExpr }
peelLetsCollected = go []
  where
  go lets env expr = case strip expr of
    NeutralExpr (Let ident lvl val body) ->
      go (Array.snoc lets { ident, level: lvl, value: val, envBefore: env }) (Map.insert lvl val env) body
    _ -> { env, lets, body: expr }

-- Unwrap a `Let`-chain into localEnv and return the inner expression.
peelLets :: Map.Map Level NeutralExpr -> NeutralExpr -> Tuple (Map.Map Level NeutralExpr) NeutralExpr
peelLets env expr =
  let res = peelLetsCollected env expr
  in Tuple res.env res.body

freeLevels :: NeutralExpr -> Set.Set Level
freeLevels (NeutralExpr syn) = case syn of
  Local _ lvl -> Set.singleton lvl
  Abs params body ->
    foldl (\s (Tuple _ l) -> Set.delete l s) (freeLevels body) params
  UncurriedAbs params body ->
    foldl (\s (Tuple _ l) -> Set.delete l s) (freeLevels body) params
  UncurriedEffectAbs params body ->
    foldl (\s (Tuple _ l) -> Set.delete l s) (freeLevels body) params
  Let _ lvl val body ->
    Set.union (freeLevels val) (Set.delete lvl (freeLevels body))
  EffectBind _ lvl val body ->
    Set.union (freeLevels val) (Set.delete lvl (freeLevels body))
  LetRec (Level start) bindings body ->
    let
      recCount = NEA.length bindings
      bound = foldl (\s i -> Set.insert (Level (start + i)) s) Set.empty (Array.range 0 (recCount - 1))
      rhsFree = foldl (\s (Tuple _ e) -> Set.union s (freeLevels e)) (freeLevels body) bindings
    in Set.difference rhsFree bound
  _ ->
    foldl (\s child -> Set.union s (freeLevels child)) Set.empty syn

isPureGenericBinding :: NeutralExpr -> Boolean
isPureGenericBinding expr = case strip expr of
  NeutralExpr (Var _) -> true
  NeutralExpr (Local _ _) -> true
  NeutralExpr (Lit _) -> true
  NeutralExpr (Accessor target _) -> isPureGenericBinding target
  NeutralExpr (CtorSaturated _ _ _ _ fields) -> Array.all (\(Tuple _ e) -> isPureGenericBinding e) fields
  NeutralExpr (App _ _) ->
    let Tuple fn args = collectSpine expr
    in case strip fn of
      NeutralExpr (Var (Qualified (Just (ModuleName m)) _))
        | m == "Data.Eq.Generic" || m == "Data.Ord.Generic" || m == "Data.Show.Generic" || m == "Data.Generic.Rep" ->
            Array.all isPureGenericBinding args
      _ -> false
  _ -> false

rewrapNeededLets :: Array { ident :: Maybe Ident, level :: Level, value :: NeutralExpr } -> NeutralExpr -> NeutralExpr
rewrapNeededLets lets body =
  (Array.foldr step { expr: body, free: freeLevels body } lets).expr
  where
  step entry acc =
    if Set.member entry.level acc.free || not (isPureGenericBinding entry.value) then
      { expr: NeutralExpr (Let entry.ident entry.level entry.value acc.expr)
      , free: Set.union (freeLevels entry.value) (Set.delete entry.level acc.free)
      }
    else
      acc

maxEnvLevel :: Map.Map Level NeutralExpr -> Int
maxEnvLevel env =
  foldl (\m (Tuple (Level l) e) -> max m (max l (maximumLevel e))) (-1) (Map.toUnfoldable env :: Array (Tuple Level NeutralExpr))

-- Extract GenericShape from a derived `Data.Generic.Rep.Generic` dictionary.
extractGenericShape :: ModuleName -> Map.Map String NeutralExpr -> Map.Map Level NeutralExpr -> NeutralExpr -> Maybe GenericShape
extractGenericShape modName modBindings localEnv dictExpr = do
  let resolved = resolveRef modName modBindings localEnv dictExpr
  let Tuple env1 inner = peelLets localEnv resolved
  fromFn <- case strip inner of
    NeutralExpr (Lit (LitRecord props)) -> do
      Prop _ f <- Array.find (\(Prop k _) -> k == "from") props
      Just f
    NeutralExpr (CtorSaturated (Qualified (Just (ModuleName "Data.Generic.Rep")) _) _ _ _ fields) ->
      case fields of
        [ _, Tuple _ f ] -> Just f
        [ Tuple _ rec ] -> case strip rec of
          NeutralExpr (Lit (LitRecord props)) -> do
            Prop _ f <- Array.find (\(Prop k _) -> k == "from") props
            Just f
          _ -> Nothing
        _ -> Nothing
    _ -> Nothing
  let fromTy = exprTypeOf fromFn
  let valType = case fromTy of
        Func [ a ] _ -> a
        _ -> case exprTypeOf resolved of
          ADT _ [ "Data", "Generic", "Rep", "Generic" ] [ a, _ ] -> a
          _ -> Any
  Tuple xLvl branchExpr <- case strip fromFn of
    NeutralExpr (Abs params body) | NEA.length params == 1 ->
      let Tuple _ lvl = NEA.head params
      in Just (Tuple lvl body)
    _ -> Nothing
  let Tuple _ brInner = peelLets env1 branchExpr
  branches <- case strip brInner of
    NeutralExpr (Branch bs _) -> Just (NEA.toArray bs)
    _ -> Nothing
  arms <- foldM (\acc (Pair cond rhs) -> do
    ctorQual <- case strip cond of
      NeutralExpr (PrimOp (Op1 (OpIsTag q) target)) -> case strip target of
        NeutralExpr (Local _ l) | l == xLvl -> Just q
        _ -> Nothing
      _ -> Nothing
    Tuple sumPath payload <- extractSumPath [] rhs
    fields <- extractProductFields xLvl payload
    Just (Array.snoc acc { ctorQual, sumPath, fields })
  ) [] branches
  if Array.null arms then Nothing else Just { valType, arms }

extractSumPath :: Array Boolean -> NeutralExpr -> Maybe (Tuple (Array Boolean) NeutralExpr)
extractSumPath acc expr = case strip expr of
  NeutralExpr (CtorSaturated (Qualified (Just (ModuleName "Data.Generic.Rep")) (Ident "Inl")) _ _ _ [ Tuple _ v ]) ->
    extractSumPath (Array.snoc acc false) v
  NeutralExpr (CtorSaturated (Qualified (Just (ModuleName "Data.Generic.Rep")) (Ident "Inr")) _ _ _ [ Tuple _ v ]) ->
    extractSumPath (Array.snoc acc true) v
  _ -> Just (Tuple acc expr)

extractProductFields :: Level -> NeutralExpr -> Maybe (Array { accessor :: BackendAccessor, fieldTy :: ExprType })
extractProductFields xLvl expr = case strip expr of
  NeutralExpr (CtorSaturated (Qualified (Just (ModuleName "Data.Generic.Rep")) (Ident "NoArguments")) _ _ _ []) ->
    Just []
  NeutralExpr (Var (Qualified (Just (ModuleName "Data.Generic.Rep")) (Ident "NoArguments"))) ->
    Just []
  NeutralExpr (CtorSaturated (Qualified (Just (ModuleName "Data.Generic.Rep")) (Ident "Product")) _ _ _ [ Tuple _ l, Tuple _ r ]) -> do
    lf <- extractProductFields xLvl l
    rf <- extractProductFields xLvl r
    Just (lf <> rf)
  NeutralExpr (Accessor target acc@(GetCtorField _ _ _ _ _ _)) -> case strip target of
    NeutralExpr (Local _ l) | l == xLvl -> Just [ { accessor: acc, fieldTy: exprTypeOf expr } ]
    _ -> Nothing
  _ -> Nothing

-- Extract per-constructor Eq/Ord/Show field dictionaries by walking the Sum/Product
-- dictionary tree following each arm's `sumPath`.
extractEqDicts :: ModuleName -> Map.Map String NeutralExpr -> Map.Map Level NeutralExpr -> Array Boolean -> NeutralExpr -> Maybe (Array NeutralExpr)
extractEqDicts modName modBindings = goSum []
  where
  goSum innerLets env path expr =
    let peeled = peelLetsCollected env (resolveRef modName modBindings env expr)
        innerLets' = innerLets <> map (\l -> { ident: l.ident, level: l.level, value: l.value }) peeled.lets
        Tuple fn args = collectSpine peeled.body
    in case Array.uncons path of
      Just { head: isRight, tail } -> case args of
        [ lDict, rDict ] | namedQual "Data.Eq.Generic" "genericEqSum" fn ->
          goSum innerLets' peeled.env tail (if isRight then rDict else lDict)
        _ -> Nothing
      Nothing -> case args of
        [ inner ] | namedQual "Data.Eq.Generic" "genericEqConstructor" fn ->
          goArgs innerLets' peeled.env inner
        _ -> Nothing
  goArgs innerLets env expr =
    let peeled = peelLetsCollected env (resolveRef modName modBindings env expr)
        innerLets' = innerLets <> map (\l -> { ident: l.ident, level: l.level, value: l.value }) peeled.lets
        Tuple fn args = collectSpine peeled.body
    in if namedQual "Data.Eq.Generic" "genericEqNoArguments" fn && Array.null args then Just []
    else case args of
      [ eqDict ] | namedQual "Data.Eq.Generic" "genericEqArgument" fn ->
        Just [ rewrapNeededLets innerLets' (resolveRef modName modBindings peeled.env eqDict) ]
      [ lArgs, rArgs ] | namedQual "Data.Eq.Generic" "genericEqProduct" fn -> do
        ls <- goArgs innerLets' peeled.env lArgs
        rs <- goArgs innerLets' peeled.env rArgs
        Just (ls <> rs)
      _ -> Nothing

extractOrdDicts :: ModuleName -> Map.Map String NeutralExpr -> Map.Map Level NeutralExpr -> Array Boolean -> NeutralExpr -> Maybe (Array NeutralExpr)
extractOrdDicts modName modBindings = goSum []
  where
  goSum innerLets env path expr =
    let peeled = peelLetsCollected env (resolveRef modName modBindings env expr)
        innerLets' = innerLets <> map (\l -> { ident: l.ident, level: l.level, value: l.value }) peeled.lets
        Tuple fn args = collectSpine peeled.body
    in case Array.uncons path of
      Just { head: isRight, tail } -> case args of
        [ lDict, rDict ] | namedQual "Data.Ord.Generic" "genericOrdSum" fn ->
          goSum innerLets' peeled.env tail (if isRight then rDict else lDict)
        _ -> Nothing
      Nothing -> case args of
        [ inner ] | namedQual "Data.Ord.Generic" "genericOrdConstructor" fn ->
          goArgs innerLets' peeled.env inner
        _ -> Nothing
  goArgs innerLets env expr =
    let peeled = peelLetsCollected env (resolveRef modName modBindings env expr)
        innerLets' = innerLets <> map (\l -> { ident: l.ident, level: l.level, value: l.value }) peeled.lets
        Tuple fn args = collectSpine peeled.body
    in if namedQual "Data.Ord.Generic" "genericOrdNoArguments" fn && Array.null args then Just []
    else case args of
      [ ordDict ] | namedQual "Data.Ord.Generic" "genericOrdArgument" fn ->
        Just [ rewrapNeededLets innerLets' (resolveRef modName modBindings peeled.env ordDict) ]
      [ lArgs, rArgs ] | namedQual "Data.Ord.Generic" "genericOrdProduct" fn -> do
        ls <- goArgs innerLets' peeled.env lArgs
        rs <- goArgs innerLets' peeled.env rArgs
        Just (ls <> rs)
      _ -> Nothing

extractShowInfo
  :: ModuleName
  -> Map.Map String NeutralExpr
  -> Map.Map Level NeutralExpr
  -> Array Boolean
  -> NeutralExpr
  -> Maybe { ctorName :: String, showDicts :: Array NeutralExpr }
extractShowInfo modName modBindings = goSum []
  where
  goSum innerLets env path expr =
    let peeled = peelLetsCollected env (resolveRef modName modBindings env expr)
        innerLets' = innerLets <> map (\l -> { ident: l.ident, level: l.level, value: l.value }) peeled.lets
        Tuple fn args = collectSpine peeled.body
    in case Array.uncons path of
      Just { head: isRight, tail } -> case args of
        [ lDict, rDict ] | namedQual "Data.Show.Generic" "genericShowSum" fn ->
          goSum innerLets' peeled.env tail (if isRight then rDict else lDict)
        _ -> Nothing
      Nothing -> case args of
        [ argsDict, symDict ] | namedQual "Data.Show.Generic" "genericShowConstructor" fn -> do
          ctorName <- extractSymbolString peeled.env symDict
          showDicts <- goArgs innerLets' peeled.env argsDict
          Just { ctorName, showDicts }
        _ -> Nothing
  extractSymbolString env symExpr =
    let Tuple _ e1 = peelLets env (resolveRef modName modBindings env symExpr)
    in case strip e1 of
      NeutralExpr (Lit (LitRecord props)) -> do
        Prop _ f <- Array.find (\(Prop k _) -> k == "reflectSymbol") props
        case strip f of
          NeutralExpr (Abs _ body) -> case strip body of
            NeutralExpr (Lit (LitString s)) -> Just s
            _ -> Nothing
          _ -> Nothing
      NeutralExpr (CtorSaturated _ _ _ _ [ Tuple _ f ]) -> case strip f of
        NeutralExpr (Abs _ body) -> case strip body of
          NeutralExpr (Lit (LitString s)) -> Just s
          _ -> Nothing
        _ -> Nothing
      _ -> Nothing
  goArgs innerLets env expr =
    let peeled = peelLetsCollected env (resolveRef modName modBindings env expr)
        innerLets' = innerLets <> map (\l -> { ident: l.ident, level: l.level, value: l.value }) peeled.lets
        Tuple fn args = collectSpine peeled.body
    in if namedQual "Data.Show.Generic" "genericShowArgsNoArguments" fn && Array.null args then Just []
    else case args of
      [ showDict ] | namedQual "Data.Show.Generic" "genericShowArgsArgument" fn ->
        Just [ rewrapNeededLets innerLets' (resolveRef modName modBindings peeled.env showDict) ]
      [ lArgs, rArgs ] | namedQual "Data.Show.Generic" "genericShowArgsProduct" fn -> do
        ls <- goArgs innerLets' peeled.env lArgs
        rs <- goArgs innerLets' peeled.env rArgs
        Just (ls <> rs)
      _ -> Nothing

-- ---- Builders for fused Eq, Ord, Show NeutralExprs ----

typed :: ExprType -> NeutralExpr -> NeutralExpr
typed ty e = NeutralExpr (Typed ty e)

orderingType :: ExprType
orderingType = ADT "Data.Ordering.Ordering" [ "Data", "Ordering", "Ordering" ] []

orderingCtor :: String -> NeutralExpr
orderingCtor name =
  typed orderingType $ NeutralExpr $
    CtorSaturated (Qualified (Just (ModuleName "Data.Ordering")) (Ident name)) SumType (ProperName "Ordering") (Ident name) []

buildEqField :: NeutralExpr -> NeutralExpr -> NeutralExpr -> NeutralExpr
buildEqField eqDict a b
  | namedQual "Data.Eq" "eqInt" eqDict = typed Boolean (NeutralExpr (PrimOp (Op2 (OpIntOrd OpEq) a b)))
  | namedQual "Data.Eq" "eqString" eqDict = typed Boolean (NeutralExpr (PrimOp (Op2 (OpStringOrd OpEq) a b)))
  | namedQual "Data.Eq" "eqBoolean" eqDict = typed Boolean (NeutralExpr (PrimOp (Op2 (OpBooleanOrd OpEq) a b)))
  | namedQual "Data.Eq" "eqChar" eqDict = typed Boolean (NeutralExpr (PrimOp (Op2 (OpCharOrd OpEq) a b)))
  | namedQual "Data.Eq" "eqNumber" eqDict = typed Boolean (NeutralExpr (PrimOp (Op2 (OpNumberOrd OpEq) a b)))
  | otherwise =
      typed Boolean (NeutralExpr (App (NeutralExpr (Accessor eqDict (GetProp "eq"))) (NEA.cons' a [ b ])))

buildFusedEq :: GenericShape -> Array (Array NeutralExpr) -> Int -> NeutralExpr
buildFusedEq shape fieldDicts baseLvl =
  let
    xLvl = Level baseLvl
    yLvl = Level (baseLvl + 1)
    xVar = typed shape.valType (NeutralExpr (Local (Just (Ident "gx")) xLvl))
    yVar = typed shape.valType (NeutralExpr (Local (Just (Ident "gy")) yLvl))
    mkArm (Tuple arm eqDicts) =
      let
        tagCond = typed Boolean (NeutralExpr (PrimOp (Op2 OpBooleanAnd
          (typed Boolean (NeutralExpr (PrimOp (Op1 (OpIsTag arm.ctorQual) xVar))))
          (typed Boolean (NeutralExpr (PrimOp (Op1 (OpIsTag arm.ctorQual) yVar)))))))
        fieldChecks = Array.zipWith
          (\f eqD ->
            let fa = typed f.fieldTy (NeutralExpr (Accessor xVar f.accessor))
                fb = typed f.fieldTy (NeutralExpr (Accessor yVar f.accessor))
            in buildEqField eqD fa fb)
          arm.fields
          eqDicts
        body = case Array.uncons fieldChecks of
          Nothing -> typed Boolean (NeutralExpr (Lit (LitBoolean true)))
          Just { head, tail } -> foldl (\acc c -> typed Boolean (NeutralExpr (PrimOp (Op2 OpBooleanAnd acc c)))) head tail
      in Pair tagCond body
    pairs = map mkArm (Array.zip shape.arms fieldDicts)
    branchExpr = case NEA.fromArray pairs of
      Just bs -> typed Boolean (NeutralExpr (Branch bs (typed Boolean (NeutralExpr (Lit (LitBoolean false))))))
      Nothing -> typed Boolean (NeutralExpr (Lit (LitBoolean false)))
    fnTy = Func [ shape.valType, shape.valType ] Boolean
    innerFnTy = Func [ shape.valType ] Boolean
  in
    typed fnTy (NeutralExpr (Abs (NEA.singleton (Tuple (Just (Ident "gx")) xLvl))
      (typed innerFnTy (NeutralExpr (Abs (NEA.singleton (Tuple (Just (Ident "gy")) yLvl)) branchExpr)))))

buildOrdField :: NeutralExpr -> NeutralExpr -> NeutralExpr -> NeutralExpr -> Int -> NeutralExpr
buildOrdField ordDict a b nextCmp tmpLvl =
  let
    primOrd mkOp l r cont =
      let
        ltCond = typed Boolean (NeutralExpr (PrimOp (Op2 (mkOp OpLt) l r)))
        gtCond = typed Boolean (NeutralExpr (PrimOp (Op2 (mkOp OpGt) l r)))
      in
        typed orderingType (NeutralExpr (Branch
          (NEA.cons' (Pair ltCond (orderingCtor "LT")) [ Pair gtCond (orderingCtor "GT") ])
          cont))
  in
    if namedQual "Data.Ord" "ordInt" ordDict then primOrd OpIntOrd a b nextCmp
    else if namedQual "Data.Ord" "ordString" ordDict then primOrd OpStringOrd a b nextCmp
    else if namedQual "Data.Ord" "ordBoolean" ordDict then primOrd OpBooleanOrd a b nextCmp
    else if namedQual "Data.Ord" "ordChar" ordDict then primOrd OpCharOrd a b nextCmp
    else
      let
        cLvl = Level tmpLvl
        cVar = typed orderingType (NeutralExpr (Local (Just (Ident "gcmp")) cLvl))
        callCmp = typed orderingType (NeutralExpr (App (NeutralExpr (Accessor ordDict (GetProp "compare"))) (NEA.cons' a [ b ])))
        eqTag = typed Boolean (NeutralExpr (PrimOp (Op1 (OpIsTag (Qualified (Just (ModuleName "Data.Ordering")) (Ident "EQ"))) cVar)))
      in
        typed orderingType (NeutralExpr (Let (Just (Ident "gcmp")) cLvl callCmp
          (typed orderingType (NeutralExpr (Branch (NEA.singleton (Pair eqTag nextCmp)) cVar)))))

buildFusedCompare :: GenericShape -> Array (Array NeutralExpr) -> Int -> NeutralExpr
buildFusedCompare shape fieldDicts baseLvl =
  let
    xLvl = Level baseLvl
    yLvl = Level (baseLvl + 1)
    oxLvl = Level (baseLvl + 2)
    oyLvl = Level (baseLvl + 3)
    xVar = typed shape.valType (NeutralExpr (Local (Just (Ident "gx")) xLvl))
    yVar = typed shape.valType (NeutralExpr (Local (Just (Ident "gy")) yLvl))
    oxVar = typed Int (NeutralExpr (Local (Just (Ident "gox")) oxLvl))
    oyVar = typed Int (NeutralExpr (Local (Just (Ident "goy")) oyLvl))
    mkTagOrd v =
      let
        arms = Array.mapWithIndex (\idx arm ->
          Pair
            (typed Boolean (NeutralExpr (PrimOp (Op1 (OpIsTag arm.ctorQual) v))))
            (typed Int (NeutralExpr (Lit (LitInt idx))))) shape.arms
      in case NEA.fromArray arms of
        Just bs -> typed Int (NeutralExpr (Branch bs (typed Int (NeutralExpr (Lit (LitInt 0))))))
        Nothing -> typed Int (NeutralExpr (Lit (LitInt 0)))
    mkSameCtorArm idx (Tuple arm ordDicts) =
      let
        cond = typed Boolean (NeutralExpr (PrimOp (Op2 (OpIntOrd OpEq) oxVar (typed Int (NeutralExpr (Lit (LitInt idx)))))))
        indexedFields = Array.mapWithIndex Tuple (Array.zip arm.fields ordDicts)
        fieldBody = Array.foldr
          (\(Tuple fIdx (Tuple f ordD)) cont ->
            let fa = typed f.fieldTy (NeutralExpr (Accessor xVar f.accessor))
                fb = typed f.fieldTy (NeutralExpr (Accessor yVar f.accessor))
            in buildOrdField ordD fa fb cont (baseLvl + 10 + idx * 16 + fIdx))
          (orderingCtor "EQ")
          indexedFields
      in Pair cond fieldBody
    sameCtorPairs = Array.mapWithIndex mkSameCtorArm (Array.zip shape.arms fieldDicts)
    ltBranch = Pair (typed Boolean (NeutralExpr (PrimOp (Op2 (OpIntOrd OpLt) oxVar oyVar)))) (orderingCtor "LT")
    gtBranch = Pair (typed Boolean (NeutralExpr (PrimOp (Op2 (OpIntOrd OpGt) oxVar oyVar)))) (orderingCtor "GT")
    fullBranches = NEA.cons' ltBranch (Array.cons gtBranch sameCtorPairs)
    body =
      typed orderingType (NeutralExpr (Let (Just (Ident "gox")) oxLvl (mkTagOrd xVar)
        (typed orderingType (NeutralExpr (Let (Just (Ident "goy")) oyLvl (mkTagOrd yVar)
          (typed orderingType (NeutralExpr (Branch fullBranches (orderingCtor "EQ")))))))))
    fnTy = Func [ shape.valType, shape.valType ] orderingType
    innerFnTy = Func [ shape.valType ] orderingType
  in
    typed fnTy (NeutralExpr (Abs (NEA.singleton (Tuple (Just (Ident "gx")) xLvl))
      (typed innerFnTy (NeutralExpr (Abs (NEA.singleton (Tuple (Just (Ident "gy")) yLvl)) body)))))

buildShowField :: NeutralExpr -> NeutralExpr -> NeutralExpr
buildShowField showDict val
  | namedQual "Data.Show" "showInt" showDict =
      typed String (NeutralExpr (App (NeutralExpr (Var (Qualified (Just (ModuleName "Data.Show")) (Ident "showIntImpl")))) (NEA.singleton val)))
  | namedQual "Data.Show" "showString" showDict =
      typed String (NeutralExpr (App (NeutralExpr (Var (Qualified (Just (ModuleName "Data.Show")) (Ident "showStringImpl")))) (NEA.singleton val)))
  | namedQual "Data.Show" "showNumber" showDict =
      typed String (NeutralExpr (App (NeutralExpr (Var (Qualified (Just (ModuleName "Data.Show")) (Ident "showNumberImpl")))) (NEA.singleton val)))
  | namedQual "Data.Show" "showChar" showDict =
      typed String (NeutralExpr (App (NeutralExpr (Var (Qualified (Just (ModuleName "Data.Show")) (Ident "showCharImpl")))) (NEA.singleton val)))
  | namedQual "Data.Show" "showBoolean" showDict =
      typed String (NeutralExpr (Branch
        (NEA.singleton (Pair val (typed String (NeutralExpr (Lit (LitString "true"))))))
        (typed String (NeutralExpr (Lit (LitString "false"))))))
  | otherwise =
      typed String (NeutralExpr (App (NeutralExpr (Accessor showDict (GetProp "show"))) (NEA.singleton val)))

concatStringsExpr :: Array NeutralExpr -> NeutralExpr
concatStringsExpr pieces = case Array.uncons pieces of
  Nothing -> typed String (NeutralExpr (Lit (LitString "")))
  Just { head, tail } ->
    foldl (\acc p -> typed String (NeutralExpr (PrimOp (Op2 OpStringAppend acc p)))) head tail

buildFusedShow :: GenericShape -> Array { ctorName :: String, showDicts :: Array NeutralExpr } -> Int -> NeutralExpr
buildFusedShow shape infos baseLvl =
  let
    xLvl = Level baseLvl
    xVar = typed shape.valType (NeutralExpr (Local (Just (Ident "gx")) xLvl))
    mkArm (Tuple arm info) =
      let
        cond = typed Boolean (NeutralExpr (PrimOp (Op1 (OpIsTag arm.ctorQual) xVar)))
        strExpr = if Array.null arm.fields then
          typed String (NeutralExpr (Lit (LitString info.ctorName)))
        else
          let
            shownFields = Array.zipWith
              (\f showD ->
                let fv = typed f.fieldTy (NeutralExpr (Accessor xVar f.accessor))
                in buildShowField showD fv)
              arm.fields
              info.showDicts
            pieces = case Array.uncons shownFields of
              Nothing -> [ typed String (NeutralExpr (Lit (LitString info.ctorName))) ]
              Just { head, tail } ->
                [ typed String (NeutralExpr (Lit (LitString ("(" <> info.ctorName <> " "))))
                , head
                ] <> Array.concatMap (\s -> [ typed String (NeutralExpr (Lit (LitString " "))), s ]) tail
                  <> [ typed String (NeutralExpr (Lit (LitString ")"))) ]
          in concatStringsExpr pieces
      in Pair cond strExpr
    pairs = map mkArm (Array.zip shape.arms infos)
    branchExpr = case NEA.fromArray pairs of
      Just bs -> typed String (NeutralExpr (Branch bs (typed String (NeutralExpr (Lit (LitString ""))))))
      Nothing -> typed String (NeutralExpr (Lit (LitString "")))
    fnTy = Func [ shape.valType ] String
  in
    typed fnTy (NeutralExpr (Abs (NEA.singleton (Tuple (Just (Ident "gx")) xLvl)) branchExpr))

-- ---- Expression rewriter ----

tryFuseGenericCall :: ModuleName -> Map.Map String NeutralExpr -> Map.Map Level NeutralExpr -> NeutralExpr -> Maybe NeutralExpr
tryFuseGenericCall modName modBindings localEnv expr =
  let
    Tuple fn args = collectSpine expr
    baseFor dicts =
      max (maximumLevel expr) (max (maxEnvLevel localEnv) (foldl (\m d -> max m (maximumLevel d)) (-1) dicts)) + 10
  in case args of
    [ dictG, dictGEq ] | namedQual "Data.Eq.Generic" "genericEq" fn -> do
      shape <- extractGenericShape modName modBindings localEnv dictG
      fieldDicts <- foldM (\acc arm -> do
        ds <- extractEqDicts modName modBindings localEnv arm.sumPath dictGEq
        if Array.length ds == Array.length arm.fields then Just (Array.snoc acc ds) else Nothing) [] shape.arms
      Just (buildFusedEq shape fieldDicts (baseFor (Array.concat fieldDicts)))
    [ dictG, dictGEq, xArg, yArg ] | namedQual "Data.Eq.Generic" "genericEq" fn -> do
      shape <- extractGenericShape modName modBindings localEnv dictG
      fieldDicts <- foldM (\acc arm -> do
        ds <- extractEqDicts modName modBindings localEnv arm.sumPath dictGEq
        if Array.length ds == Array.length arm.fields then Just (Array.snoc acc ds) else Nothing) [] shape.arms
      let xArg' = rewriteExpr modName modBindings localEnv xArg
          yArg' = rewriteExpr modName modBindings localEnv yArg
          fused = buildFusedEq shape fieldDicts (baseFor (Array.concat fieldDicts <> [ xArg', yArg' ]))
      Just (typed Boolean (NeutralExpr (App fused (NEA.cons' xArg' [ yArg' ]))))
    [ dictG, dictGOrd ] | namedQual "Data.Ord.Generic" "genericCompare" fn -> do
      shape <- extractGenericShape modName modBindings localEnv dictG
      fieldDicts <- foldM (\acc arm -> do
        ds <- extractOrdDicts modName modBindings localEnv arm.sumPath dictGOrd
        if Array.length ds == Array.length arm.fields then Just (Array.snoc acc ds) else Nothing) [] shape.arms
      Just (buildFusedCompare shape fieldDicts (baseFor (Array.concat fieldDicts)))
    [ dictG, dictGOrd, xArg, yArg ] | namedQual "Data.Ord.Generic" "genericCompare" fn -> do
      shape <- extractGenericShape modName modBindings localEnv dictG
      fieldDicts <- foldM (\acc arm -> do
        ds <- extractOrdDicts modName modBindings localEnv arm.sumPath dictGOrd
        if Array.length ds == Array.length arm.fields then Just (Array.snoc acc ds) else Nothing) [] shape.arms
      let xArg' = rewriteExpr modName modBindings localEnv xArg
          yArg' = rewriteExpr modName modBindings localEnv yArg
          fused = buildFusedCompare shape fieldDicts (baseFor (Array.concat fieldDicts <> [ xArg', yArg' ]))
      Just (typed orderingType (NeutralExpr (App fused (NEA.cons' xArg' [ yArg' ]))))
    [ dictG, dictGShow ] | namedQual "Data.Show.Generic" "genericShow" fn -> do
      shape <- extractGenericShape modName modBindings localEnv dictG
      infos <- foldM (\acc arm -> do
        info <- extractShowInfo modName modBindings localEnv arm.sumPath dictGShow
        if Array.length info.showDicts == Array.length arm.fields then Just (Array.snoc acc info) else Nothing) [] shape.arms
      Just (buildFusedShow shape infos (baseFor (Array.concatMap _.showDicts infos)))
    [ dictG, dictGShow, xArg ] | namedQual "Data.Show.Generic" "genericShow" fn -> do
      shape <- extractGenericShape modName modBindings localEnv dictG
      infos <- foldM (\acc arm -> do
        info <- extractShowInfo modName modBindings localEnv arm.sumPath dictGShow
        if Array.length info.showDicts == Array.length arm.fields then Just (Array.snoc acc info) else Nothing) [] shape.arms
      let xArg' = rewriteExpr modName modBindings localEnv xArg
          fused = buildFusedShow shape infos (baseFor (Array.concatMap _.showDicts infos <> [ xArg' ]))
      Just (typed String (NeutralExpr (App fused (NEA.singleton xArg'))))
    _ -> Nothing

rewriteExpr :: ModuleName -> Map.Map String NeutralExpr -> Map.Map Level NeutralExpr -> NeutralExpr -> NeutralExpr
rewriteExpr modName modBindings localEnv expr@(NeutralExpr syn) = case syn of
  Typed ty inner ->
    NeutralExpr (Typed ty (rewriteExpr modName modBindings localEnv inner))
  _ ->
    let
      peeled = peelLetsCollected localEnv expr
    in case tryFuseGenericCall modName modBindings peeled.env peeled.body of
      Just fused ->
        let
          rewrittenLets = map
            (\l -> { ident: l.ident, level: l.level, value: rewriteExpr modName modBindings l.envBefore l.value })
            peeled.lets
        in rewrapNeededLets rewrittenLets fused
      Nothing -> case syn of
        Let ident lvl val body ->
          let
            val' = rewriteExpr modName modBindings localEnv val
            body' = rewriteExpr modName modBindings (Map.insert lvl val' localEnv) body
          in NeutralExpr (Let ident lvl val' body')
        _ ->
          NeutralExpr (map (rewriteExpr modName modBindings localEnv) syn)

-- ---- Direct module-local worker extraction for fused Eq/Ord/Show dictionaries ----

extractDirectWorker
  :: ModuleName
  -> String
  -> NeutralExpr
  -> Maybe
       { workerName :: String
       , prop :: String
       , arity :: Int
       , workerType :: ExprType
       , workerExpr :: NeutralExpr
       , wrappedDict :: NeutralExpr
       }
extractDirectWorker modName dictName expr =
  let
    outerTy = exprTypeOf expr
    wrapOuter e = if outerTy == Any then e else NeutralExpr (Typed outerTy e)
  in case strip expr of
    NeutralExpr (Lit (LitRecord props)) ->
      case Array.find (\(Prop k _) -> k == "eq" || k == "compare" || k == "show") props of
        Just (Prop prop method) | isFusedMethod prop method ->
          let
            workerName = case prop of
              "eq" -> "__gopurs_generic_eq_" <> dictName
              "compare" -> "__gopurs_generic_cmp_" <> dictName
              _ -> "__gopurs_generic_show_" <> dictName
            arity = if prop == "show" then 1 else 2
            workerType = exprTypeOf method
            workerVar = typed workerType (NeutralExpr (Var (Qualified (Just modName) (Ident workerName))))
            newProps = map (\(Prop k v) -> if k == prop then Prop k workerVar else Prop k v) props
          in Just
            { workerName
            , prop
            , arity
            , workerType
            , workerExpr: method
            , wrappedDict: wrapOuter (NeutralExpr (Lit (LitRecord newProps)))
            }
        _ -> Nothing
    _ -> Nothing
  where
  -- Only lift lambdas emitted by buildFusedEq/Compare/Show (identified by their gx binder).
  isFusedMethod _ m = case strip m of
    NeutralExpr (Abs params _) -> case NEA.head params of
      Tuple (Just (Ident "gx")) _ -> true
      _ -> false
    _ -> false

rewriteDirectCalls :: ModuleName -> Map.Map (Tuple String String) DirectWorkerInfo -> NeutralExpr -> NeutralExpr
rewriteDirectCalls modName workerMap = go
  where
  go expr@(NeutralExpr syn) =
    let
      Tuple fn args = collectSpine expr
    in case matchDictCall fn args of
      Just { info, callArgs } ->
        let rewrittenArgs = map go callArgs
            workerVar = typed info.workerType (NeutralExpr (Var (Qualified (Just modName) (Ident info.workerName))))
        in case NEA.fromArray rewrittenArgs of
          Just nea ->
            let retTy = case info.workerType of
                  Func _ r -> r
                  _ -> exprTypeOf expr
            in typed retTy (NeutralExpr (App workerVar nea))
          Nothing -> NeutralExpr (map go syn)
      Nothing -> NeutralExpr (map go syn)

  matchDictCall fn args = case strip fn of
    NeutralExpr (Accessor dictExpr (GetProp prop)) -> do
      dictName <- localDictName dictExpr
      info <- Map.lookup (Tuple dictName prop) workerMap
      if Array.length args == info.arity then Just { info, callArgs: args } else Nothing
    _ -> case args of
      [ dictExpr, a, b ]
        | namedQual "Data.Eq" "eq" fn -> lookupCall dictExpr "eq" [ a, b ]
        | namedQual "Data.Ord" "compare" fn -> lookupCall dictExpr "compare" [ a, b ]
      [ dictExpr, a ]
        | namedQual "Data.Show" "show" fn -> lookupCall dictExpr "show" [ a ]
      _ -> Nothing

  lookupCall dictExpr prop callArgs = do
    dictName <- localDictName dictExpr
    info <- Map.lookup (Tuple dictName prop) workerMap
    if Array.length callArgs == info.arity then Just { info, callArgs } else Nothing

  localDictName e = case strip e of
    NeutralExpr (Var (Qualified mbMod (Ident name)))
      | mbMod == Just modName || mbMod == Nothing -> Just name
    _ -> Nothing
