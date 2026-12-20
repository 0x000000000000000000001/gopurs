-- | Phase 12.1B: General Tier-3 GPU WGSL kernel planning and zero-CGo Go emission
-- | via `Purwgsl.Kernel` (`purwgsl-kernel`).
-- |
-- | Strict invariants:
-- |   - Zero `Float64` (`Number`) lowering to GPU (stays on 2-tier CPU).
-- |   - Zero GPU references or runtime files emitted when `--no-gpu` is set or on
-- |     light / non-eligible programs (0 overhead on Stable).
-- |   - Seamless runtime fallback to Tier-2 Go goroutines if `libgopurs_gpu.dylib`
-- |     is unavailable or `GOPURS_NO_GPU=1`.
module Gopurs.Intrinsics.ArrayIntrinsics.AutoGpu
  ( ScalarCap
  , ArrayCap
  , OutRecLayout
  , GpuMapPlan
  , GpuFoldRangePlan
  , RecordFieldFold(..)
  , tryPlanRangeMap
  , tryPlanMap
  , tryPlanRangeFold
  , matchRecordAssocInfo
  , emitGpuParamsBytes
  , emitGpuCapsSlice
  , emitUnpackWordsToRecord
  , foldOpTagByte
  , foldOpGoCombine
  , foldOpIdentity
  ) where

import Prelude

import Data.Array as Array
import Data.Array.NonEmpty as NEA
import Data.Either (Either(..))
import Data.Foldable (foldl, foldr)
import Data.Foldable as Foldable
import Data.Int.Bits as Bits
import Data.Map (Map)
import Data.Map as Map
import Data.Maybe (Maybe(..))
import Data.Set (Set)
import Data.Set as Set
import Data.String as String
import Data.Tuple (Tuple(..), fst, snd)
import Gopurs.Ast.GoAst (GoExpr(..), GoType(..), rawGo)
import Gopurs.Codegen.CallAnalysis (collectCurriedAbs)
import Gopurs.Codegen.ExprAnalysis (unwrapTcoExpr)
import Gopurs.Codegen.ExprContext (ExprContext, LocalBinding)
import Gopurs.Intrinsics.ArrayIntrinsics.AutoPar (ParPlan)
import Gopurs.Intrinsics.ArrayIntrinsics.AutoPar as AutoPar
import Gopurs.Runtime.Gpu as Gpu
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.CoreFn (ExprType(..), Ident(..), Literal(..), ModuleName(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator2(..), BackendOperatorNum(..), BackendSyntax(..), Level(..))
import PureScript.Backend.Optimizer.Syntax as Syn
import Purwgsl.Kernel as Kernel
import Purwgsl.Types (NewtypeInfo)

type ScalarCap =
  { key :: String
  , goName :: String
  , mbId :: Maybe Ident
  , lvl :: Level
  , ty :: ExprType
  }

type ArrayCap =
  { key :: String
  , goName :: String
  , goType :: GoType
  , mbId :: Maybe Ident
  , lvl :: Level
  }

type PreparedCaps =
  { hasParams :: Boolean
  , capBinders :: Array (Tuple (Maybe Ident) Level)
  , capTypes :: Array ExprType
  , scalars :: Array ScalarCap
  , arrayCaps :: Array ArrayCap
  , wrapBody :: NeutralExpr -> NeutralExpr
  , expectedStructSize :: Maybe Int
  , expectedFieldNames :: Array String
  }

type OutRecLayout =
  { recType :: GoType
  , fields :: Array (Tuple String GoType)
  , outWords :: Int
  , fieldWordIdxs :: Array Int
  }

type GpuMapPlan =
  { kernelId :: String
  , wgsl :: String
  , wgSize :: Int
  , minLen :: Int
  , scalars :: Array ScalarCap
  , arrayCaps :: Array ArrayCap
  , outRec :: Maybe OutRecLayout
  }

data RecordFieldFold
  = ScalarFold Kernel.FoldAssocOp
  | RecordFieldsFold (Array { fieldName :: String, assocOp :: Kernel.FoldAssocOp })

type GpuFoldRangePlan =
  { kernelId :: String
  , wgsl :: String
  , wgSize :: Int
  , minLen :: Int
  , scalars :: Array ScalarCap
  , arrayCaps :: Array ArrayCap
  , foldKind :: RecordFieldFold
  , outRec :: Maybe { recType :: GoType, fields :: Array (Tuple String GoType) }
  }

unTco :: TcoExpr -> NeutralExpr
unTco (TcoExpr _ syn) = NeutralExpr (map unTco syn)

stripNeutral :: NeutralExpr -> NeutralExpr
stripNeutral e@(NeutralExpr syn) = case syn of
  Typed _ inner -> stripNeutral inner
  Syn.TypeApp inner _ -> stripNeutral inner
  _ -> e

pad2 :: Int -> String
pad2 n = if n < 10 then "p0" <> show n else "p" <> show n

-- | Simple deterministic FNV-1a-like hash in PureScript Int32 for unique kernel keys.
hashWgslKey :: String -> String
hashWgslKey s =
  let
    chars = String.toCodePointArray s
    h1 = foldl (\h cp -> (h `Bits.xor` (fromEnumCp cp)) * 16777619) (-2128831035) chars
    h2 = foldl (\h cp -> (h * 31) + fromEnumCp cp) 5381 chars
    u1 = Bits.zshr h1 0
    u2 = Bits.zshr h2 0
  in "g_" <> show u1 <> "_" <> show u2
  where
  fromEnumCp cp = Bits.and (cpInt cp) 255
  cpInt cp = String.length (String.singleton cp) + (if cp == String.codePointFromChar '\n' then 10 else 0) + hashCodePoint cp
  hashCodePoint cp =
    let s1 = String.singleton cp
    in case s1 of
      "a" -> 97
      "e" -> 101
      "i" -> 105
      "o" -> 111
      "u" -> 117
      "0" -> 48
      "1" -> 49
      "2" -> 50
      "3" -> 51
      "4" -> 52
      "5" -> 53
      "6" -> 54
      "7" -> 55
      "8" -> 56
      "9" -> 57
      "+" -> 43
      "-" -> 45
      "*" -> 42
      "/" -> 47
      "^" -> 94
      "&" -> 38
      "|" -> 124
      _ -> 17

-- | Collect free Local binders in a NeutralExpr, skipping parameters bound inside it.
collectFreeLocals :: Set String -> NeutralExpr -> Map String (Tuple (Maybe Ident) Level)
collectFreeLocals bound = go bound Map.empty
  where
  go bnd acc (NeutralExpr syn) = case syn of
    Local mbId lvl ->
      let k = localId mbId lvl
      in if Set.member k bnd then acc else Map.insert k (Tuple mbId lvl) acc
    Let mbId lvl val body ->
      let acc1 = go bnd acc val
          bnd' = Set.insert (localId mbId lvl) bnd
      in go bnd' acc1 body
    LetRec lvl binds body ->
      let bnd' = foldl (\s (Tuple id _) -> Set.insert (localId (Just id) lvl) s) bnd (NEA.toArray binds)
          acc1 = foldl (\a (Tuple _ v) -> go bnd' a v) acc (NEA.toArray binds)
      in go bnd' acc1 body
    Abs ps body ->
      let bnd' = foldl (\s (Tuple mbId lvl) -> Set.insert (localId mbId lvl) s) bnd (NEA.toArray ps)
      in go bnd' acc body
    UncurriedAbs ps body ->
      let bnd' = foldl (\s (Tuple mbId lvl) -> Set.insert (localId mbId lvl) s) bnd ps
      in go bnd' acc body
    _ -> foldl (go bnd) acc syn

-- | Conservative JS float64-rounding safety guard: reject `Int * const` when `|const| > 65536`.
hasLargeConstIntMul :: BackendModule -> NeutralExpr -> Boolean
hasLargeConstIntMul mod root =
  let
    byName = Map.fromFoldable $ Array.concatMap
      (\g -> map (\(Tuple (Ident nm) e) -> Tuple nm e) g.bindings)
      mod.bindings
    go seen expr = case stripNeutral expr of
      NeutralExpr (PrimOp (Op2 (OpIntNum OpMultiply) a b)) ->
        isBigIntLit a || isBigIntLit b || go seen a || go seen b
      NeutralExpr (Var (Qualified mbMod (Ident nm)))
        | mbMod == Nothing || mbMod == Just mod.name
        , not (Set.member nm seen) ->
            case Map.lookup nm byName of
              Just rhs -> go (Set.insert nm seen) rhs
              Nothing -> false
      NeutralExpr syn -> Foldable.any (go seen) syn
    isBigIntLit e = case stripNeutral e of
      NeutralExpr (Lit (LitInt n)) -> n > 65536 || n < (-65536)
      _ -> false
  in go Set.empty root

extractNewtypeInfo :: BackendModule -> NewtypeInfo
extractNewtypeInfo _ = { newtypeTypes: Set.empty, newtypeCtors: Set.empty }

-- | Match a flat record GoType where every field is `TypeInt64` (1..16 fields).
matchFlatIntRecordGo :: GoType -> Maybe (Array (Tuple String GoType))
matchFlatIntRecordGo = case _ of
  TypeRecord fields
    | Array.length fields >= 1 && Array.length fields <= 16
    , Array.all (\t -> snd t == TypeInt64) fields -> Just fields
  _ -> Nothing

flatIntRecordExprType :: Array (Tuple String GoType) -> ExprType
flatIntRecordExprType fields = Record (Row (map (\(Tuple nm _) -> Tuple nm Int) fields) Nothing)

-- | Check if a Go binding represents a read-only `Array Int` variable.
isIntArrayBinding :: ExprContext -> String -> LocalBinding -> Boolean
isIntArrayBinding ctx key binding = case binding.goType of
  TypeNativeArray TypeInt64 -> true
  TypeValue -> case Map.lookup key ctx.localExprTypes of
    Just (Array Int) -> true
    _ -> false
  _ -> false

prepareCaptures :: ExprContext -> Array String -> NeutralExpr -> Maybe PreparedCaps
prepareCaptures ctx localParams body =
  let
    paramSet = Set.fromFoldable localParams
    freeMap = collectFreeLocals paramSet body
    freeKeys = Array.sort (Array.fromFoldable (Map.keys freeMap))
    classify acc key = do
      st <- acc
      Tuple mbId lvl <- Map.lookup key freeMap
      binding <- Map.lookup key ctx.bound
      case binding.goType of
        TypeInt64 ->
          Just (st { scalars = Array.snoc st.scalars { key, goName: binding.name, mbId, lvl, ty: Int } })
        TypeBool ->
          Just (st { scalars = Array.snoc st.scalars { key, goName: binding.name, mbId, lvl, ty: Boolean } })
        _ | isIntArrayBinding ctx key binding ->
          Just (st { arrs = Array.snoc st.arrs { key, goName: binding.name, goType: binding.goType, mbId, lvl } })
        _ -> Nothing
  in case foldl classify (Just { scalars: [], arrs: [] }) freeKeys of
    Nothing -> Nothing
    Just { scalars, arrs }
      | Array.length scalars > 16 || Array.length arrs > 4 -> Nothing
      | otherwise ->
          let
            arrBinders = map (\a -> Tuple a.mbId a.lvl) arrs
            arrTypes = map (\_ -> Array Int) arrs
          in case scalars of
            [] -> Just
              { hasParams: false
              , capBinders: arrBinders
              , capTypes: arrTypes
              , scalars: []
              , arrayCaps: arrs
              , wrapBody: identity
              , expectedStructSize: Nothing
              , expectedFieldNames: []
              }
            [ c0 ] -> Just
              { hasParams: true
              , capBinders: Array.cons (Tuple c0.mbId c0.lvl) arrBinders
              , capTypes: Array.cons c0.ty arrTypes
              , scalars: [ c0 ]
              , arrayCaps: arrs
              , wrapBody: identity
              , expectedStructSize: Nothing
              , expectedFieldNames: []
              }
            caps ->
              let
                k = Array.length caps
                pId = Just (Ident "__gpu_p")
                pLvl = Level (-90)
                fields = Array.mapWithIndex (\i c -> Tuple (pad2 i) c.ty) caps
                pRecTy = Record (Row fields Nothing)
                pRef = NeutralExpr (Typed pRecTy (NeutralExpr (Local pId pLvl)))
                indexed = Array.mapWithIndex (\i c -> { i, c }) caps
                wrapBody inner = foldr (\{ i, c } acc ->
                  let proj = NeutralExpr (Typed c.ty (NeutralExpr (Accessor pRef (GetProp (pad2 i)))))
                  in NeutralExpr (Let c.mbId c.lvl proj acc)
                ) inner indexed
              in Just
                { hasParams: true
                , capBinders: Array.cons (Tuple pId pLvl) arrBinders
                , capTypes: Array.cons pRecTy arrTypes
                , scalars: caps
                , arrayCaps: arrs
                , wrapBody
                , expectedStructSize: Just (k * 4)
                , expectedFieldNames: Array.mapWithIndex (\i _ -> pad2 i) caps
                }

verifyParamsLayout :: PreparedCaps -> Kernel.KernelArtifact -> Boolean
verifyParamsLayout cap art = case cap.expectedStructSize of
  Nothing -> true
  Just expectedSz -> case Map.lookup "KernelParams" art.layoutBundle.layouts of
    Nothing -> false
    Just st ->
      st.size == expectedSz
        && Array.length st.fields == Array.length cap.expectedFieldNames
        && Array.all (\(Tuple idx f) ->
            Array.index cap.expectedFieldNames idx == Just f.psName && f.offset == idx * 4
          ) (Array.mapWithIndex Tuple st.fields)

resolveOutRecLayout :: GoType -> Array (Tuple String GoType) -> Kernel.KernelArtifact -> Maybe OutRecLayout
resolveOutRecLayout recType fields art = do
  st <- Map.lookup "KernelOut" art.layoutBundle.layouts
  let k = Array.length fields
  if st.size /= k * 4 || Array.length st.fields /= k then Nothing
  else do
    idxs <- Array.foldM
      (\acc (Tuple psName _) ->
        case Array.find (\f -> f.psName == psName) st.fields of
          Just f | f.offset `mod` 4 == 0 -> Just (Array.snoc acc (f.offset / 4))
          _ -> Nothing)
      []
      fields
    Just { recType, fields, outWords: k, fieldWordIdxs: idxs }

gpuWorthTrying :: ParPlan -> Int -> Boolean
gpuWorthTrying plan capCount =
  if capCount == 0 then plan.hasLoop || plan.ops >= 32
  else plan.hasLoop || plan.ops >= 12

gpuMinLenForCost :: Boolean -> Int -> Int -> Int
gpuMinLenForCost hasLoop hostOps kernelOps =
  let eff = max 16 (min 4096 (max hostOps kernelOps))
  in if hasLoop then max 2048 (min 65536 (8000000 / eff))
     else max 65536 (min 262144 (8000000 / eff))

-- | Normalize a callback TcoExpr into `(binders, neutralBody)` for `withIndex` (1 or 2 args).
extractCallbackForGpu :: ExprContext -> Boolean -> TcoExpr -> Maybe { binders :: Array (Tuple (Maybe Ident) Level), body :: NeutralExpr }
extractCallbackForGpu ctx withIndex cbArg =
  let arity = if withIndex then 2 else 1
  in case unwrapTcoExpr cbArg of
    Abs ps body ->
      let grouped = collectCurriedAbs ps body
          bs = NEA.toArray grouped.args
      in if Array.length bs == arity then Just { binders: bs, body: unTco grouped.body } else Nothing
    UncurriedAbs bs body ->
      if Array.length bs == arity then Just { binders: bs, body: unTco body } else Nothing
    Var (Qualified mbMod (Ident nm)) ->
      let
        isLocal = case mbMod of
          Nothing -> true
          Just (ModuleName m) -> m == (case ctx.backendModule.name of ModuleName bm -> bm)
      in if not isLocal then Nothing
         else
           let
             p0 = Tuple (Just (Ident "__g_i")) (Level (-92))
             p1 = Tuple (Just (Ident "__g_x")) (Level (-91))
             bs = if withIndex then [ p0, p1 ] else [ p1 ]
             argExprs = map (\(Tuple id lvl) -> NeutralExpr (Typed Int (NeutralExpr (Local id lvl)))) bs
             fnRef = NeutralExpr (Var (Qualified (Just ctx.backendModule.name) (Ident nm)))
             appBody = case NEA.fromArray argExprs of
               Just ne -> NeutralExpr (App fnRef ne)
               Nothing -> fnRef
           in Just { binders: bs, body: appBody }
    _ -> Nothing

withSyntheticBinding :: BackendModule -> Ident -> NeutralExpr -> BackendModule
withSyntheticBinding mod ident expr =
  mod { bindings = Array.snoc mod.bindings { recursive: false, bindings: [ Tuple ident expr ] } }

-- | Try compiling `map[WithIndex] f (Array.range lo hi)` to a Tier-3 WGSL compute kernel.
tryPlanRangeMap :: ExprContext -> ParPlan -> Boolean -> TcoExpr -> GoType -> Maybe GpuMapPlan
tryPlanRangeMap ctx plan withIndex fnArg retGoType
  | Gpu.isNoGpu unit = Nothing
  | otherwise = do
      outInfo <- case retGoType of
        TypeInt64 -> Just { outExprTy: Int, recFields: Nothing }
        _ -> matchFlatIntRecordGo retGoType <#> \fs ->
          { outExprTy: flatIntRecordExprType fs, recFields: Just fs }
      cb <- extractCallbackForGpu ctx withIndex fnArg
      let mod = ctx.backendModule
      if hasLargeConstIntMul mod cb.body then Nothing
      else do
        let localParamKeys = map (\(Tuple mbId lvl) -> localId mbId lvl) cb.binders
        cap <- prepareCaptures ctx localParamKeys cb.body
        let capCount = Array.length cap.arrayCaps
        if not (gpuWorthTrying plan capCount) then Nothing
        else do
          let bindersArr = cap.capBinders <> cb.binders
              argTypes = cap.capTypes <> (if withIndex then [ Int, Int ] else [ Int ])
          bindersNe <- NEA.fromArray bindersArr
          let entryTy = Func argTypes outInfo.outExprTy
              entryExpr = NeutralExpr (Typed entryTy (NeutralExpr (Abs bindersNe (cap.wrapBody cb.body))))
              entryIdent = Ident "__gopurs_gpu_range_map"
              mod' = withSyntheticBinding mod entryIdent entryExpr
              spec =
                { mainModule: mod.name
                , targetFn: Qualified (Just mod.name) entryIdent
                , withIndex
                , hasParams: cap.hasParams
                , arrayCapCount: capCount
                }
          case Kernel.tryCompileRangeMapKernel Kernel.defaultKernelOptions spec Map.empty (extractNewtypeInfo mod) [ mod' ] of
            Left _ -> Nothing
            Right art ->
              if not (verifyParamsLayout cap art) then Nothing
              else do
                outRec <- case outInfo.recFields of
                  Nothing -> Just Nothing
                  Just fs -> map Just (resolveOutRecLayout retGoType fs art)
                let _ = Gpu.markGpuUsed unit
                    minLen = gpuMinLenForCost (plan.hasLoop || art.cost.hasLoop) plan.ops art.cost.estimatedOps
                Just
                  { kernelId: "rmap_" <> hashWgslKey art.wgsl
                  , wgsl: art.wgsl
                  , wgSize: art.workgroupSize
                  , minLen
                  , scalars: cap.scalars
                  , arrayCaps: cap.arrayCaps
                  , outRec
                  }

-- | Try compiling `map[WithIndex] f xs` on `Array Int` to a Tier-3 WGSL compute kernel.
tryPlanMap :: ExprContext -> ParPlan -> Boolean -> TcoExpr -> GoType -> GoType -> Maybe GpuMapPlan
tryPlanMap ctx plan withIndex fnArg elemGoType retGoType
  | Gpu.isNoGpu unit = Nothing
  | elemGoType /= TypeInt64 = Nothing
  | otherwise = do
      outInfo <- case retGoType of
        TypeInt64 -> Just { outExprTy: Int, recFields: Nothing }
        _ -> matchFlatIntRecordGo retGoType <#> \fs ->
          { outExprTy: flatIntRecordExprType fs, recFields: Just fs }
      cb <- extractCallbackForGpu ctx withIndex fnArg
      let mod = ctx.backendModule
      if hasLargeConstIntMul mod cb.body then Nothing
      else do
        let localParamKeys = map (\(Tuple mbId lvl) -> localId mbId lvl) cb.binders
        cap <- prepareCaptures ctx localParamKeys cb.body
        let capCount = Array.length cap.arrayCaps
        if not (gpuWorthTrying plan capCount) then Nothing
        else do
          let bindersArr = cap.capBinders <> cb.binders
              argTypes = cap.capTypes <> (if withIndex then [ Int, Int ] else [ Int ])
          bindersNe <- NEA.fromArray bindersArr
          let entryTy = Func argTypes outInfo.outExprTy
              entryExpr = NeutralExpr (Typed entryTy (NeutralExpr (Abs bindersNe (cap.wrapBody cb.body))))
              entryIdent = Ident "__gopurs_gpu_map"
              mod' = withSyntheticBinding mod entryIdent entryExpr
              compiled =
                if capCount > 0 then
                  Kernel.tryCompileMapWithCapsKernel Kernel.defaultKernelOptions
                    { mainModule: mod.name
                    , targetFn: Qualified (Just mod.name) entryIdent
                    , withIndex
                    , hasParams: cap.hasParams
                    , arrayCapCount: capCount
                    }
                    Map.empty (extractNewtypeInfo mod) [ mod' ]
                else
                  Kernel.tryCompileMapKernel Kernel.defaultKernelOptions
                    { mainModule: mod.name
                    , targetFn: Qualified (Just mod.name) entryIdent
                    , withIndex
                    , hasParams: cap.hasParams
                    }
                    Map.empty (extractNewtypeInfo mod) [ mod' ]
          case compiled of
            Left _ -> Nothing
            Right art ->
              if not (verifyParamsLayout cap art) then Nothing
              else do
                outRec <- case outInfo.recFields of
                  Nothing -> Just Nothing
                  Just fs -> map Just (resolveOutRecLayout retGoType fs art)
                let _ = Gpu.markGpuUsed unit
                    minLen = gpuMinLenForCost (plan.hasLoop || art.cost.hasLoop) plan.ops art.cost.estimatedOps
                Just
                  { kernelId: "map_" <> hashWgslKey art.wgsl
                  , wgsl: art.wgsl
                  , wgSize: art.workgroupSize
                  , minLen
                  , scalars: cap.scalars
                  , arrayCaps: cap.arrayCaps
                  , outRec
                  }

-- | Match associative 32-bit Int record update for both Tier-2 CPU and Tier-3 GPU range folds.
matchRecordAssocInfo
  :: ExprContext
  -> Tuple (Maybe Ident) Level
  -> TcoExpr
  -> GoType
  -> Maybe { fieldOps :: Array { fieldName :: String, assocOp :: Kernel.FoldAssocOp }, par :: ParPlan }
matchRecordAssocInfo ctx (Tuple _ accLvl) cbBody accGoType = do
  fields <- matchFlatIntRecordGo accGoType
  recStep <- matchRecordAssocStep accLvl cbBody
  if Array.length recStep.fieldOps /= Array.length fields then Nothing
  else do
    par <- AutoPar.analyzePureExpr ctx cbBody
    Just { fieldOps: recStep.fieldOps, par }

-- | Match associative 32-bit Int record update body:
-- | `let ... in { f0: acc.f0 + e0, f1: acc.f1 + e1, ... }` (where `e_i` does not mention `acc`).
matchRecordAssocStep
  :: Level
  -> TcoExpr
  -> Maybe
       { fieldOps :: Array { fieldName :: String, assocOp :: Kernel.FoldAssocOp }
       , mappedBody :: NeutralExpr
       }
matchRecordAssocStep accLvl root = go (unTco root)
  where
  mentionsAcc (NeutralExpr syn) = case syn of
    Local _ l -> l == accLvl
    other -> Foldable.any mentionsAcc other

  isAccField fld e = case stripNeutral e of
    NeutralExpr (Accessor base (GetProp p)) | p == fld -> case stripNeutral base of
      NeutralExpr (Local _ l) -> l == accLvl
      _ -> false
    _ -> false

  opOf op2 = case op2 of
    OpIntNum OpAdd -> Just Kernel.FoldAddI32
    OpIntBitAnd -> Just Kernel.FoldBitAndI32
    OpIntBitOr -> Just Kernel.FoldBitOrI32
    OpIntBitXor -> Just Kernel.FoldBitXorI32
    _ -> Nothing

  matchField (Prop fld val) = case stripNeutral val of
    NeutralExpr (PrimOp (Op2 op2 l r)) -> do
      aop <- opOf op2
      if isAccField fld l && not (mentionsAcc r) then Just { fieldName: fld, assocOp: aop, rhs: r }
      else if isAccField fld r && not (mentionsAcc l) then Just { fieldName: fld, assocOp: aop, rhs: l }
      else Nothing
    _ -> Nothing

  go expr = case stripNeutral expr of
    NeutralExpr (Let mbId lvl rhsVal body) | not (mentionsAcc rhsVal) -> do
      res <- go body
      Just (res { mappedBody = NeutralExpr (Let mbId lvl rhsVal res.mappedBody) })
    NeutralExpr (LetRec lvl binds body) | not (Foldable.any (mentionsAcc <<< snd) binds) -> do
      res <- go body
      Just (res { mappedBody = NeutralExpr (LetRec lvl binds res.mappedBody) })
    NeutralExpr (Lit (LitRecord props)) | Array.length props >= 1 && Array.length props <= 16 -> do
      matched <- Array.foldM (\acc p -> map (Array.snoc acc) (matchField p)) [] props
      let sorted = Array.sortWith _.fieldName matched
          outProps = map (\m -> Prop m.fieldName m.rhs) sorted
          outRecTy = Record (Row (map (\m -> Tuple m.fieldName Int) sorted) Nothing)
      Just
        { fieldOps: map (\m -> { fieldName: m.fieldName, assocOp: m.assocOp }) sorted
        , mappedBody: NeutralExpr (Typed outRecTy (NeutralExpr (Lit (LitRecord outProps))))
        }
    _ -> Nothing

assocOpFromAutoPar :: String -> Maybe Kernel.FoldAssocOp
assocOpFromAutoPar = case _ of
  "foldl-add" -> Just Kernel.FoldAddI32
  "foldl-and" -> Just Kernel.FoldBitAndI32
  "foldl-or" -> Just Kernel.FoldBitOrI32
  "foldl-xor" -> Just Kernel.FoldBitXorI32
  "foldl-min" -> Just Kernel.FoldMinI32
  "foldl-max" -> Just Kernel.FoldMaxI32
  _ -> Nothing

-- | Try compiling `Array.foldl (\acc x -> body) init (Array.range lo hi)` to Tier-3 WGSL
-- | for BOTH scalar `Int` AND flat `Int` `Record` accumulators (e.g. `Hist8`).
tryPlanRangeFold
  :: ExprContext
  -> Tuple (Maybe Ident) Level
  -> Tuple (Maybe Ident) Level
  -> TcoExpr
  -> GoType
  -> Maybe GpuFoldRangePlan
tryPlanRangeFold ctx accParam@(Tuple _ accLvl) elemParam@(Tuple elemMbId elemLvl) cbBody accGoType
  | Gpu.isNoGpu unit = Nothing
  | otherwise =
      let mod = ctx.backendModule
      in case accGoType of
        TypeInt64 -> do
          plan <- AutoPar.analyzeAssocIntFold ctx accParam cbBody
          assocOp <- assocOpFromAutoPar plan.op.opName
          let rhsN = unTco plan.rhs
          if hasLargeConstIntMul mod rhsN then Nothing
          else do
            cap <- prepareCaptures ctx [ localId elemMbId elemLvl ] rhsN
            if not (Array.null cap.arrayCaps) || not (gpuWorthTrying plan.par 0) then Nothing
            else do
              bindersNe <- NEA.fromArray (cap.capBinders <> [ elemParam ])
              let entryTy = Func (cap.capTypes <> [ Int ]) Int
                  entryExpr = NeutralExpr (Typed entryTy (NeutralExpr (Abs bindersNe (cap.wrapBody rhsN))))
                  entryIdent = Ident "__gopurs_gpu_range_fold"
                  mod' = withSyntheticBinding mod entryIdent entryExpr
                  spec =
                    { mainModule: mod.name
                    , assocOp
                    , mapFn: Qualified (Just mod.name) entryIdent
                    , hasParams: cap.hasParams
                    }
              case Kernel.tryCompileRangeFoldKernel Kernel.defaultKernelOptions spec Map.empty (extractNewtypeInfo mod) [ mod' ] of
                Left _ -> Nothing
                Right art ->
                  if not (verifyParamsLayout cap art) then Nothing
                  else
                    let _ = Gpu.markGpuUsed unit
                    in Just
                      { kernelId: "rfold_" <> hashWgslKey art.wgsl
                      , wgsl: art.wgsl
                      , wgSize: art.workgroupSize
                      , minLen: gpuMinLenForCost (plan.par.hasLoop || art.cost.hasLoop) plan.par.ops art.cost.estimatedOps
                      , scalars: cap.scalars
                      , arrayCaps: []
                      , foldKind: ScalarFold assocOp
                      , outRec: Nothing
                      }
        _ -> do
          fields <- matchFlatIntRecordGo accGoType
          recStep <- matchRecordAssocStep accLvl cbBody
          if Array.length recStep.fieldOps /= Array.length fields then Nothing
          else if hasLargeConstIntMul mod recStep.mappedBody then Nothing
          else do
            costPlan <- AutoPar.analyzePureExpr ctx cbBody
            cap <- prepareCaptures ctx [ localId elemMbId elemLvl ] recStep.mappedBody
            if not (Array.null cap.arrayCaps) || not (gpuWorthTrying costPlan 0) then Nothing
            else do
              bindersNe <- NEA.fromArray (cap.capBinders <> [ elemParam ])
              let outRecTy = flatIntRecordExprType (Array.sortWith fst fields)
                  entryTy = Func (cap.capTypes <> [ Int ]) outRecTy
                  entryExpr = NeutralExpr (Typed entryTy (NeutralExpr (Abs bindersNe (cap.wrapBody recStep.mappedBody))))
                  entryIdent = Ident "__gopurs_gpu_rec_range_fold"
                  mod' = withSyntheticBinding mod entryIdent entryExpr
                  spec =
                    { mainModule: mod.name
                    , fieldOps: map (\f -> { psName: f.fieldName, assocOp: f.assocOp }) recStep.fieldOps
                    , mapFn: Qualified (Just mod.name) entryIdent
                    , hasParams: cap.hasParams
                    }
              case Kernel.tryCompileRecordRangeFoldKernel Kernel.defaultKernelOptions spec Map.empty (extractNewtypeInfo mod) [ mod' ] of
                Left _ -> Nothing
                Right art ->
                  if not (verifyParamsLayout cap art) then Nothing
                  else
                    let _ = Gpu.markGpuUsed unit
                    in Just
                      { kernelId: "rrfold_" <> hashWgslKey art.wgsl
                      , wgsl: art.wgsl
                      , wgSize: art.workgroupSize
                      , minLen: gpuMinLenForCost (costPlan.hasLoop || art.cost.hasLoop) costPlan.ops art.cost.estimatedOps
                      , scalars: cap.scalars
                      , arrayCaps: []
                      , foldKind: RecordFieldsFold recStep.fieldOps
                      , outRec: Just { recType: accGoType, fields: Array.sortWith fst fields }
                      }

-- | Emit a Go `[]byte` expression packing 0..16 scalar captures as little-endian u32s.
emitGpuParamsBytes :: Array ScalarCap -> GoExpr
emitGpuParamsBytes caps =
  if Array.null caps then rawGo "nil"
  else
    let
      packOne c =
        let uExpr = case c.ty of
              Boolean -> "(func() uint32 { if " <> c.goName <> " { return 1 }; return 0 }())"
              _ -> "uint32(int32(" <> c.goName <> "))"
        in "byte(" <> uExpr <> "), byte(" <> uExpr <> " >> 8), byte(" <> uExpr <> " >> 16), byte(" <> uExpr <> " >> 24)"
    in rawGo ("[]byte{" <> String.joinWith ", " (map packOne caps) <> "}")

-- | Emit setup statements + expression for `[][]int64` read-only array captures.
-- | Returns `{ stmts, capsExpr, okExpr }` where `okExpr` checks any boxed `TypeValue`
-- | array capture was borrowed cleanly as `[]int64`.
emitGpuCapsSlice :: String -> Array ArrayCap -> { stmts :: Array GoExpr, capsExpr :: GoExpr, okExpr :: GoExpr }
emitGpuCapsSlice sfx arrCaps =
  if Array.null arrCaps then
    { stmts: [], capsExpr: rawGo "nil", okExpr: rawGo "true" }
  else
    let
      built = Array.mapWithIndex
        (\i c -> case c.goType of
          TypeNativeArray TypeInt64 ->
            { stmts: [], sliceVar: c.goName, okCond: Nothing }
          _ ->
            let sv = "__gpu_cap_" <> sfx <> "_" <> show i
                okv = "__gpu_cap_ok_" <> sfx <> "_" <> show i
            in
              { stmts: [ rawGo (sv <> ", " <> okv <> " := gopurs_runtime.BorrowInt64Slice(" <> c.goName <> ")") ]
              , sliceVar: sv
              , okCond: Just okv
              })
        arrCaps
      stmts = Array.concatMap _.stmts built
      capsExpr = rawGo ("[][]int64{" <> String.joinWith ", " (map _.sliceVar built) <> "}")
      okConds = Array.mapMaybe _.okCond built
      okExpr =
        if Array.null okConds then rawGo "true"
        else rawGo (String.joinWith " && " okConds)
    in { stmts, capsExpr, okExpr }

-- | Emit Go `GoRecordDict` unpacking `wordsVar[idxVar*outWords + wordIdx]` into a flat Int record.
emitUnpackWordsToRecord :: OutRecLayout -> String -> String -> GoExpr
emitUnpackWordsToRecord layout wordsVar idxVar =
  let
    props = Array.zipWith
      (\(Tuple fld _) wIdx ->
        let elemExpr = rawGo ("int64(" <> wordsVar <> "[" <> idxVar <> "*" <> show layout.outWords <> "+" <> show wIdx <> "])")
        in Tuple fld elemExpr)
      layout.fields
      layout.fieldWordIdxs
  in GoRecordDict layout.recType props

foldOpTagByte :: Kernel.FoldAssocOp -> Int
foldOpTagByte = case _ of
  Kernel.FoldAddI32 -> 0
  Kernel.FoldMulI32 -> 1
  Kernel.FoldBitAndI32 -> 2
  Kernel.FoldBitOrI32 -> 3
  Kernel.FoldBitXorI32 -> 4
  Kernel.FoldMinI32 -> 5
  Kernel.FoldMaxI32 -> 6

foldOpGoCombine :: Kernel.FoldAssocOp -> String
foldOpGoCombine = case _ of
  Kernel.FoldAddI32 -> "gopurs_runtime.IntAdd"
  Kernel.FoldMulI32 -> "gopurs_runtime.IntMul"
  Kernel.FoldBitAndI32 -> "gopurs_runtime.IntBitAnd"
  Kernel.FoldBitOrI32 -> "gopurs_runtime.IntBitOr"
  Kernel.FoldBitXorI32 -> "gopurs_runtime.IntBitXor"
  Kernel.FoldMinI32 -> "gopurs_runtime.ParIntMin"
  Kernel.FoldMaxI32 -> "gopurs_runtime.ParIntMax"

foldOpIdentity :: Kernel.FoldAssocOp -> Int
foldOpIdentity = case _ of
  Kernel.FoldAddI32 -> 0
  Kernel.FoldMulI32 -> 1
  Kernel.FoldBitAndI32 -> (-1)
  Kernel.FoldBitOrI32 -> 0
  Kernel.FoldBitXorI32 -> 0
  Kernel.FoldMinI32 -> 2147483647
  Kernel.FoldMaxI32 -> (-2147483648)
