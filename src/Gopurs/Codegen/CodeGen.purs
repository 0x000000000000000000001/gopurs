module Gopurs.Codegen.CodeGen
  ( translate
  , translateWithFunctions
  , PreparedModule
  , prepareModule
  , prepareModuleWithProfile
  , workerInputs
  , workerOwners
  , globalTypeDemands
  , translatePreparedWithFunctions
  ) where

import Prelude
import Gopurs.Cache.LookupTable as LookupTable
import Control.Alternative (guard)
import PureScript.Backend.Optimizer.Syntax (BackendAccessor(..), BackendOperator(..), BackendOperator1(..), BackendOperator2(..), BackendSyntax(PrimEffect, PrimOp, Branch, Fail, CtorDef, CtorSaturated, Lit, UncurriedAbs, Abs, Update, Accessor, LetRec, Let, EffectDefer, EffectPure, EffectBind, UncurriedEffectAbs, UncurriedEffectApp, UncurriedApp, App, Local, Var, Typed))
import PureScript.Backend.Optimizer.Syntax as Syn
import PureScript.Backend.Optimizer.Convert (BackendModule)
import PureScript.Backend.Optimizer.Semantics (NeutralExpr(..))
import Data.String as String
import Data.Array as Array
import Data.Maybe (Maybe(..), fromMaybe)
import Data.Newtype (unwrap)
import PureScript.Backend.Optimizer.CoreFn (Ident(..), Literal(..), Prop(..), Qualified(..))
import PureScript.Backend.Optimizer.CoreFn as CoreFn
import Data.Tuple (Tuple(..))
import Effect.Unsafe (unsafePerformEffect)
import Effect.Ref (Ref)
import Effect.Ref as Ref
import Data.String.Pattern (Pattern(..), Replacement(..))
import Data.Map as Map
import Data.Set as Set
import Data.Int.Bits ((.|.))
import Data.Foldable (foldl)
import Gopurs.Codegen.DeclFeatures as DeclFeatures
import Gopurs.Ast.GoAst (GoExpr(..), GoDecl(..), GoType(..), GoFile, capitalize, sanitizeName)
import Gopurs.Ast.GoSymbol (GoReference(..), generated, foreignSymbol)
import Gopurs.Ast.Printer (printGoFile)
import PureScript.Backend.Optimizer.Codegen.Tco (TcoExpr(..))
import PureScript.Backend.Optimizer.FreeVars (localId)
import Gopurs.Opt.Fusion.ThunkFusion (optimizeThunkProducers)
import Gopurs.Opt.Fusion.FunctionFusion (optimizeFunctionProducers)
import Gopurs.Opt.Fusion.ListFusion as ListFusion
import Gopurs.Opt.Fusion.ListReverseFoldFusion as ListReverseFoldFusion
import Gopurs.Opt.Fusion.CatamorphismFusion as CatamorphismFusion
import Gopurs.Opt.Effects.ImmediateApplications (optimizeImmediateApplications)
import Gopurs.Opt.Effects.ResidualEffectBind as ResidualEffectBind
import Gopurs.Opt.Fusion.RecordBuilderFusion as RecordBuilderFusion
import Gopurs.Opt.Fusion.GenericFusion as GenericFusion
import Gopurs.Opt.Calls.RecursiveEtaExpand as RecursiveEtaExpand
import Gopurs.Opt.Calls.StepLoopElim as StepLoopElim
import Gopurs.Opt.Loops.LetRecProductUnbox as LetRecProductUnbox
import Gopurs.Intrinsics.RegexMatchProjection as RegexMatchProjection
import Gopurs.Opt.Linear.Ownership as Ownership
import Gopurs.Opt.Linear.LinearList as LinearList
import Gopurs.Ast.GoTypes (goTypeOf)
import Gopurs.Codegen.CodegenState (CodegenMetadata, CodegenState, FunctionInfo)
import Gopurs.Ast.GoConversions (boxGoExpr, coerceGoExpr, generateReboxFunctions)
import Gopurs.Codegen.PrimitiveExprs as PrimitiveExprs
import Gopurs.Intrinsics.NumericOps as NumericOps
import Gopurs.Codegen.RecordExprs as RecordExprs
import Gopurs.Opt.Records.RecordReadGroups as RecordReadGroups
import Gopurs.Opt.Fusion.ClosedIndexedFolds as ClosedIndexedFolds
import Gopurs.Opt.Fusion.CodePointFold as CodePointFold
import Gopurs.Codegen.AdtExprs as AdtExprs
import Gopurs.Codegen.ConstructorExprs as ConstructorExprs
import Gopurs.Codegen.LiteralExprs as LiteralExprs
import Gopurs.Intrinsics.ArrayIntrinsics as ArrayIntrinsics
import Gopurs.Intrinsics.ArrayIntrinsics.AutoPar as AutoPar
import Gopurs.Intrinsics.StringOps as StringOps
import Gopurs.Opt.Calls.ClosedDictionaries (cacheClosedDictionaries)
import Gopurs.Opt.Loops.ClosedScalar as ClosedScalar
import Gopurs.Opt.Fusion.ConstructorFold as ConstructorFold
import Gopurs.Opt.Linear.BorrowedObjects (borrowReadOnlyObjects)
import Gopurs.Opt.Linear.RefLoopRegions as RefLoopRegions
import Gopurs.DecoderSchemas (specializeDecoderSchemas)
import Gopurs.Codegen.CallExprs as CallExprs
import Gopurs.Codegen.FunctionExprs as FunctionExprs
import Gopurs.Codegen.BindingExprs as BindingExprs
import Gopurs.Codegen.ControlExprs as ControlExprs
import Gopurs.Codegen.EffectExprs as EffectExprs
import Gopurs.Opt.Effects.DirectEffects as DirectEffects
import Gopurs.FfiBridge.ImmediateEffects as ImmediateEffects
import Gopurs.Codegen.TypedExprs as TypedExprs
import Gopurs.Opt.Records.RecordConsumer as RecordConsumer
import Gopurs.Codegen.ModuleBindings as ModuleBindings
import Gopurs.Codegen.ModuleDeclarations as ModuleDeclarations
import Gopurs.Opt.Linear.OwnedListLoops as OwnedListLoops
import Gopurs.Opt.Loops.CharCodeLoops as CharCodeLoops
import Gopurs.Opt.Fusion.ListProducerFusion as ListProducerFusion
import Gopurs.Opt.Fusion.STCodePointBuilderFusion as STCodePointBuilderFusion
import Gopurs.Opt.Fusion.STStringBuilderFusion as STStringBuilderFusion
import Gopurs.Opt.Fusion.StringWriterSpec as StringWriterSpec
import Gopurs.Opt.Loops.Int32Loops as Int32Loops
import Gopurs.Opt.Loops.SimdLoops as SimdLoops
import Gopurs.Opt.Loops.SliceBce as SliceBce
import Gopurs.Opt.Linear.SlabLoops as SlabLoops
import Gopurs.Opt.Calls.ClosureCoalesce as ClosureCoalesce
import Gopurs.Opt.Loops.ValueArrayLoops as ValueArrayLoops
import Gopurs.Opt.Calls.MultiReturn as MultiReturn
import Gopurs.Opt.Linear.LinearOrdMapOwned as LinearOrdMapOwned
import Gopurs.Opt.Linear.LinearLoopSlices as LinearLoopSlices
import Gopurs.Opt.Linear.LinearLoopRecordState as LinearLoopRecordState
import Gopurs.Opt.Loops.SliceLoopFusion as SliceLoopFusion
import Gopurs.Opt.Linear.LinearRecordState as LinearRecordState
import Gopurs.Opt.Linear.InterpreterArena as InterpreterArena
import Gopurs.Opt.Linear.ConstArrayCafs as ConstArrayCafs
import Gopurs.Opt.Linear.LinearArraySnoc as LinearArraySnoc
import Gopurs.Opt.Linear.OwnedArrayPipelines as OwnedArrayPipelines
import Gopurs.Opt.Linear.LinearStringBuilder as LinearStringBuilder
import Gopurs.Opt.Calls.ClosedAdtHoist as ClosedAdtHoist
import Gopurs.Opt.Calls.ClosedCallHoist as ClosedCallHoist
import Gopurs.Opt.Calls.DominatedBranchCse as DominatedBranchCse
import Gopurs.Opt.Calls.ReboxOpt as ReboxOpt
import Gopurs.Opt.Calls.TailReturnPass as TailReturnPass
import Gopurs.Opt.Calls.AdtMicroOpts as AdtMicroOpts
import Gopurs.Opt.Fusion.SliceProducerFusion as SliceProducerFusion
import Gopurs.Opt.Linear.STArrayLoops as STArrayLoops
import Gopurs.Opt.Linear.LocalSTArrays as LocalSTArrays
import Gopurs.Opt.Linear.LocalSTRefs as LocalSTRefs
import Gopurs.Ast.GoImports (collectImports)
import Gopurs.Codegen.ExprAnalysis (getExprType, isEffectNode)
import Gopurs.Codegen.ExprContext (ModuleFunctions, StmtTree(..), TranslateExpr, childContext)

translate :: CodegenMetadata -> BackendModule -> String
translate metadata inputMod = (translateWithFunctions metadata inputMod).code

translateWithFunctions :: CodegenMetadata -> BackendModule -> { code :: String, functions :: ModuleFunctions, file :: GoFile }
translateWithFunctions metadata inputMod = translatePreparedWithFunctions metadata (prepareModule metadata inputMod)

type PreparedModule =
  { devMode :: Boolean
  , module :: BackendModule
  , declarations :: Array GoDecl
  , functions :: ModuleFunctions
  , workers :: Map.Map String (Maybe FunctionInfo)
  }

-- These transformations consume source metadata, not imported worker signatures
-- or module-local FFI signatures. Prepare once, before computing the emission
-- key, so references introduced by a transformation belong to its proof too.
prepareModule :: CodegenMetadata -> BackendModule -> PreparedModule
prepareModule = prepareModuleWithProfile false

prepareModuleWithProfile :: Boolean -> CodegenMetadata -> BackendModule -> PreparedModule
prepareModuleWithProfile devMode metadata inputMod
  | devMode =
      { devMode: true
      , module: inputMod
      , declarations: []
      , functions: Map.empty
      , workers: workerInputs metadata.globalFunctions inputMod
      }
  | otherwise =
      let
        projected = DominatedBranchCse.optimize (ListFusion.optimizeWith (Just metadata) (RegexMatchProjection.optimize metadata (CodePointFold.optimize (ClosedIndexedFolds.optimize inputMod))))
        constants = ClosedScalar.optimize (RefLoopRegions.optimize projected)
        constructors = ConstructorFold.optimize constants
        schemas = specializeDecoderSchemas metadata (borrowReadOnlyObjects metadata (cacheClosedDictionaries metadata (CatamorphismFusion.optimize (optimizeImmediateApplications (ListReverseFoldFusion.optimize (LetRecProductUnbox.optimize (StepLoopElim.optimize (RecursiveEtaExpand.optimize (GenericFusion.optimize (RecordBuilderFusion.optimize (optimizeImmediateApplications (ResidualEffectBind.optimize (optimizeFunctionProducers (optimizeThunkProducers constructors))))))))))))))
        owned = Ownership.prepare metadata schemas.module
        linear = LinearList.prepare metadata owned.module
      in
        { devMode: false
        , module: linear.module
        , declarations: linear.declarations <> owned.declarations <> schemas.declarations
        , functions: Map.union linear.functions owned.functions
        , workers: workerInputs metadata.globalFunctions linear.module
        }

-- Imported ordinary and immediate-effect workers use qualified Var targets;
-- local targets use the module's
-- own signatures. Include every such Var, even if it is not called, and record
-- absences in the exact batch snapshot. TCO preserves these qualifications.
workerInputs :: ModuleFunctions -> BackendModule -> Map.Map String (Maybe FunctionInfo)
workerInputs available = foldWorkerReferences
  (\owner name acc ->
    let
      prefix = unwrap owner <> "."
      primary = prefix <> name
    in
      if Map.member primary acc then acc
      else
        let
          k1 = prefix <> ImmediateEffects.key name
          k2 = prefix <> ImmediateEffects.factoryKey name
          k3 = prefix <> ImmediateEffects.statelessFactoryKey name
          k4 = prefix <> DirectEffects.execKey name
          k5 = prefix <> StringWriterSpec.writeKey name
          k6 = prefix <> ValueArrayLoops.valArrKey name
          k7 = prefix <> ValueArrayLoops.valArrExecKey name
        in
          Map.insert k7 (Map.lookup k7 available)
            (Map.insert k6 (Map.lookup k6 available)
              (Map.insert k5 (Map.lookup k5 available)
                (Map.insert k4 (Map.lookup k4 available)
                  (Map.insert k3 (Map.lookup k3 available)
                    (Map.insert k2 (Map.lookup k2 available)
                      (Map.insert k1 (Map.lookup k1 available)
                        (Map.insert primary (Map.lookup primary available) acc))))))))
  Map.empty

-- The emitter can resolve immutable owner contributions without decoding every
-- earlier module's signatures. Keep the exact qualified-Var inventory shared
-- with workerInputs, including FFI targets and references introduced by passes.
workerOwners :: BackendModule -> Set.Set String
workerOwners = foldWorkerReferences (\owner _ -> Set.insert (unwrap owner)) Set.empty

-- Conservative requests are collected explicitly by the emitter. They do not
-- need to be complete: LookupTable checks coverage on every actual lookup.
globalTypeDemands :: BackendModule -> Set.Set String
globalTypeDemands mod = foldl
  (\acc group -> foldl (\entries (Tuple _ value) -> visit entries value) acc group.bindings)
  (Set.fromFoldable
    [ "Data.Argonaut.Decode.Internal.Record.schemaDecoderABI1"
    , "Data.Argonaut.Decode.Parser.textDecoderABI1"
    , "Data.Argonaut.Decode.Parser.streamDecoderABI1"
    , "Data.Argonaut.Decode.Parser.streamDecoderABI2"
    , "Data.Argonaut.Decode.Internal.Record.borrowObject"
    , RegexMatchProjection.helperName
    , RegexMatchProjection.testHelperName
    , RegexMatchProjection.adapterName
    ]) mod.bindings
  where
  visit acc (NeutralExpr syntax) = case syntax of
    Var (Qualified (Just owner) (Ident name)) -> Set.insert (unwrap owner <> "." <> name) acc
    _ -> foldl visit acc syntax

foldWorkerReferences :: forall a. (CoreFn.ModuleName -> String -> a -> a) -> a -> BackendModule -> a
foldWorkerReferences insert initial mod = foldl
  (\acc group -> foldl (\entries (Tuple _ value) -> visit entries value) acc group.bindings)
  initial
  mod.bindings
  where
  visit acc (NeutralExpr syntax) = case syntax of
    Var (Qualified (Just owner) (Ident name)) | owner /= mod.name ->
      insert owner name acc
    _ -> foldl visit acc syntax

-- Source metadata must be the same as at preparation. Output supplies the
-- freshly parsed local FFI signatures here. Restrict imported signatures to
-- exactly the snapshot covered by the emission key, including on fresh builds.
translatePreparedWithFunctions :: CodegenMetadata -> PreparedModule -> { code :: String, functions :: ModuleFunctions, file :: GoFile }
translatePreparedWithFunctions sourceMetadata prepared =
  let
    metadata = sourceMetadata { globalFunctions = Map.mapMaybe identity prepared.workers }
    mod = prepared.module
    modNameStrOrig = unwrap mod.name
    modNameStr = String.replaceAll (Pattern ".") (Replacement "_") modNameStrOrig

    codegenStateRef :: Ref CodegenState
    codegenStateRef = unsafePerformEffect $
      Ref.new { declarations: ModuleDeclarations.constructors metadata modNameStr mod, globalId: 0, reboxPairs: Set.empty, recordUnboxers: Map.empty, recordBoxers: Map.empty, flatSumAdts: metadata.flatSumAdts }

    preparedBindings = ModuleBindings.prepare metadata modNameStr mod
    -- The module's FFI functions are keyed by raw identifier; local functions
    -- take precedence when names collide.
    -- Reserved immediate-effect signatures must never become ordinary local
    -- calls after sanitizing their otherwise impossible PureScript names.
    ffiLocalFunctions = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple (Ident name) _) -> map (Tuple (sanitizeName name)) (Map.lookup name metadata.ffiFunctions))
      (Map.toUnfoldable mod.foreign)
    localAdtCtors = Map.fromFoldable $ Array.concatMap
      (\decl ->
        let ctorSet = Set.fromFoldable (map _.name decl.constructors)
        in map (\ctor -> Tuple ctor.name ctorSet) decl.constructors)
      mod.dataDecls
    describedFunctions =
      if prepared.devMode then preparedBindings.functions
      else
        let
          foldDescriptors = Map.fromFoldable (Array.concatMap (\group -> if group.recursive then [] else
            map (\(Tuple (Ident name) value) -> Tuple (sanitizeName name) (ClosedIndexedFolds.describe value)) group.bindings) mod.bindings)
          codePointDescriptors = Map.fromFoldable (Array.concatMap (\group -> if group.recursive then [] else
            map (\(Tuple (Ident name) value) -> Tuple (sanitizeName name) (CodePointFold.describe value)) group.bindings) mod.bindings)
          localPureWorkers = AutoPar.analyzeLocalPureWorkersWithExternal modNameStr localAdtCtors metadata.globalFunctions preparedBindings.bindings
        in
          Map.fromFoldable (map (\(Tuple name info) -> Tuple name (info
            { arrayFold = if info.fArgs == [ TypeNativeArray TypeInt64 ] && info.fRet == TypeInt64 && info.arity == 1 then fromMaybe Nothing (Map.lookup name foldDescriptors) else Nothing
            , codePointFold = if info.fArgs == [ TypeString ] && info.fRet == TypeInt64 && info.arity == 1 then fromMaybe Nothing (Map.lookup name codePointDescriptors) else Nothing
            , pureWorker = Map.lookup name localPureWorkers
            })) (Map.toUnfoldable preparedBindings.functions :: Array (Tuple String FunctionInfo)))
    moduleFunctions = Map.union (Map.union prepared.functions describedFunctions) ffiLocalFunctions
    normalFunctions = Map.fromFoldable $ Array.concatMap
      (\group -> Array.mapMaybe
        (\(Tuple (Ident name) _) -> do
          info <- Map.lookup (sanitizeName name) moduleFunctions
          guard (info.arity >= 1 && info.arity <= 10)
          pure (Tuple (unwrap mod.name <> "." <> name) info))
        group.bindings)
      preparedBindings.bindings
    -- Export FFI functions as `<Module>.<ident>` for callers in other modules.
    ffiGlobalFunctions = Map.fromFoldable $ map
      (\(Tuple name info) -> Tuple (unwrap mod.name <> "." <> name) info)
      (Map.toUnfoldable metadata.ffiFunctions :: Array (Tuple String FunctionInfo))
    directEffectGlobalFunctions =
      (ModuleBindings.computeDirectEffects metadata mod.directives modNameStrOrig modNameStr moduleFunctions preparedBindings.bindings).global

    Tuple allDeclsAst helpers = unsafePerformEffect do
      let
        proofs = if prepared.devMode then Map.empty else RecordConsumer.prepare modNameStr moduleFunctions preparedBindings.bindings
        translator = if Map.isEmpty proofs then translateExpr else translateExprWith proofs
        d = ModuleBindings.declarations translator metadata mod codegenStateRef modNameStr moduleFunctions localAdtCtors preparedBindings.bindings
      h <- Ref.read codegenStateRef
      pure (Tuple d h)

    foreignGetters = map
      (\(Tuple (Ident name) _) -> GoForeignGetter
        { name: generated modNameStr ("Get_" <> modNameStr <> "_" <> sanitizeName name)
        , value: foreignSymbol modNameStr ("_Gopurs_" <> modNameStr <> "_" <> capitalize (sanitizeName name))
        })
      (Map.toUnfoldable mod.foreign)
    externalWriters = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple key info) ->
        if String.contains (Pattern ".$gopursWrite$") key then
          case info.reference of
            SymbolReference writeSym -> case String.stripPrefix (Pattern "Write_") writeSym.name of
              Just suffix -> Just (Tuple ("Call_" <> suffix) writeSym)
              Nothing -> Nothing
            _ -> Nothing
        else Nothing)
      (Map.toUnfoldable metadata.globalFunctions :: Array (Tuple String FunctionInfo))
    externalValArrs = Map.fromFoldable $ Array.mapMaybe
      (\(Tuple key info) ->
        if String.contains (Pattern ".$gopursValArr$") key || String.contains (Pattern ".$gopursValArrExec$") key then
          case info.reference of
            SymbolReference vaSym -> do
              ext <- ValueArrayLoops.parseExternalValArr vaSym info.arity
              pure (Tuple ext.origName ext)
            _ -> Nothing
        else Nothing)
      (Map.toUnfoldable metadata.globalFunctions :: Array (Tuple String FunctionInfo))
    rawModuleDecls = allDeclsAst <> prepared.declarations <> helpers.declarations
    reboxDecls = unsafePerformEffect (generateReboxFunctions metadata codegenStateRef modNameStr)
    Tuple declarationGroups extraGlobalFunctions =
      if prepared.devMode then
        Tuple
          [ rawModuleDecls
          , reboxDecls
          , foreignGetters
          ]
          Map.empty
      else
        let
          optRawModuleDecls = TailReturnPass.optimizeSelfTailDecls rawModuleDecls
          feats = DeclFeatures.scanDecls optRawModuleDecls
          has = DeclFeatures.hasFeature feats
          hasAny = DeclFeatures.hasAnyFeature feats
          hasLoop = hasAny (DeclFeatures.bitGoFor .|. DeclFeatures.bitGoForRange)
          runWhen cond pass ds = if cond then pass ds else ds
          preValArrDecls =
            optRawModuleDecls
              # ConstArrayCafs.optimizeDecls modNameStr reboxDecls
              # runWhen (hasLoop || hasAny (DeclFeatures.bitOrdMap .|. DeclFeatures.bitCharCode)) (OwnedListLoops.optimizeDecls metadata)
              # runWhen (has DeclFeatures.bitGoFor) (ListProducerFusion.optimizeDecls modNameStr)
              # runWhen (has DeclFeatures.bitBoxedCtor) (ClosedAdtHoist.optimizeDecls modNameStr)
              # ClosedCallHoist.optimizeDecls modNameStr
              # runWhen (hasAny (DeclFeatures.bitGoFor .|. DeclFeatures.bitConstructor .|. DeclFeatures.bitNativeArray)) (SlabLoops.optimizeDecls modNameStr)
              # runWhen (hasAny (DeclFeatures.bitFuncLit .|. DeclFeatures.bitConstructor))
                  (ClosureCoalesce.optimizeDeclsWith
                    { hasFuncLit: has DeclFeatures.bitFuncLit
                    , hasConstructor: has DeclFeatures.bitConstructor
                    } modNameStr)
          valArrRes =
            if hasAny (DeclFeatures.bitGoForRange .|. DeclFeatures.bitNativeArray) || not (Map.isEmpty externalValArrs) then
              ValueArrayLoops.optimizeDeclsWith modNameStr externalValArrs preValArrDecls
            else
              { decls: preValArrDecls, generatedValArrs: Map.empty }
          exportedValArrs = Map.fromFoldable $ Array.concatMap
            (\group -> Array.concatMap
              (\(Tuple (Ident rawName) _) ->
                let
                  san = sanitizeName rawName
                  callEntry = case Map.lookup ("Call_" <> modNameStr <> "_" <> san) valArrRes.generatedValArrs of
                    Just g ->
                      [ Tuple (unwrap mod.name <> "." <> ValueArrayLoops.valArrKey rawName)
                          { reference: SymbolReference g.sym
                          , fArgs: map (\(Tuple _ ty) -> ty) g.params
                          , fRet: g.result
                          , arity: Array.length g.params
                          , arrayFold: Nothing
                          , codePointFold: Nothing
                          , pureWorker: Nothing
                          }
                      ]
                    Nothing -> []
                  execEntry = case Map.lookup ("Exec_" <> modNameStr <> "_" <> san) valArrRes.generatedValArrs of
                    Just g ->
                      [ Tuple (unwrap mod.name <> "." <> ValueArrayLoops.valArrExecKey rawName)
                          { reference: SymbolReference g.sym
                          , fArgs: map (\(Tuple _ ty) -> ty) g.params
                          , fRet: g.result
                          , arity: Array.length g.params
                          , arrayFold: Nothing
                          , codePointFold: Nothing
                          , pureWorker: Nothing
                          }
                      ]
                    Nothing -> []
                in callEntry <> execEntry)
              group.bindings)
            preparedBindings.bindings
          preWriterDecls =
            valArrRes.decls
              # runWhen (has DeclFeatures.bitCharCode) (CharCodeLoops.optimizeDecls modNameStr)
              # runWhen (has DeclFeatures.bitStructValueReturn) (MultiReturn.optimizeDecls modNameStr)
              # runWhen hasLoop (LinearArraySnoc.optimizeDecls modNameStr)
              # runWhen (hasLoop && has DeclFeatures.bitConcatString) (LinearStringBuilder.optimizeDecls modNameStr)
              # runWhen (has DeclFeatures.bitOrdMap) (LinearOrdMapOwned.optimizeDecls modNameStr)
              # runWhen (hasLoop && has DeclFeatures.bitRecord) (LinearRecordState.optimizeDecls modNameStr)
              # runWhen (has DeclFeatures.bitGoFor && has DeclFeatures.bitNativeArray) (LinearLoopSlices.optimizeDecls modNameStr)
              # runWhen (has DeclFeatures.bitGoFor && has DeclFeatures.bitRecord) (LinearLoopRecordState.optimizeDecls modNameStr)
              # runWhen (has DeclFeatures.bitGoForRange) (SliceLoopFusion.optimizeDecls modNameStr)
              # runWhen (has DeclFeatures.bitGoFor && has DeclFeatures.bitApply) (InterpreterArena.optimizeDecls modNameStr)
              # runWhen (hasAny (DeclFeatures.bitGoForRange .|. DeclFeatures.bitNativeArrayReturn)) (SliceProducerFusion.optimizeDecls modNameStr)
              # runWhen (hasLoop || has DeclFeatures.bitCharCode) OwnedListLoops.versionAsciiLoops
              # runWhen (has DeclFeatures.bitOrdMap) LinearOrdMapOwned.hoistShortStrMemberDecls
              # runWhen (has DeclFeatures.bitSTRef) LocalSTRefs.optimizeDecls
              # runWhen (has DeclFeatures.bitSTArray && has DeclFeatures.bitJoinWith) (STStringBuilderFusion.optimizeDecls modNameStr)
              # runWhen (has DeclFeatures.bitFromCodePointArray) (STCodePointBuilderFusion.optimizeDecls modNameStr)
              # runWhen (hasAny (DeclFeatures.bitSTArray .|. DeclFeatures.bitNativeArray)) LocalSTArrays.optimizeDecls
          swRes =
            if hasAny (DeclFeatures.bitStringReturn .|. DeclFeatures.bitJoinWith) then
              StringWriterSpec.optimizeDeclsWith modNameStr externalWriters preWriterDecls
            else
              { decls: preWriterDecls, generatedWriters: Map.empty }
          exportedWriters = Map.fromFoldable $ Array.concatMap
            (\group -> Array.mapMaybe
              (\(Tuple (Ident rawName) _) -> do
                let callKey = "Call_" <> modNameStr <> "_" <> sanitizeName rawName
                w <- Map.lookup callKey swRes.generatedWriters
                pure $ Tuple (unwrap mod.name <> "." <> StringWriterSpec.writeKey rawName)
                  { reference: SymbolReference w.writerSym
                  , fArgs: Array.cons (TypeInterface "*gopurs_runtime.StringBuilder") (map (\(Tuple _ ty) -> ty) w.params)
                  , fRet: TypeInterface ""
                  , arity: Array.length w.params
                  , arrayFold: Nothing
                  , codePointFold: Nothing
                  , pureWorker: Nothing
                  })
              group.bindings)
            preparedBindings.bindings
          allModuleDecls =
            swRes.decls
              # runWhen hasLoop TailReturnPass.flattenLoopIIFEsDecls
              # STArrayLoops.optimizeDeclsWith
                  { hasSTArray: has DeclFeatures.bitSTArray
                  , hasLoopRecord: hasLoop && has DeclFeatures.bitRecord
                  , hasGuardedMul: has DeclFeatures.bitGuardedMul
                  , hasBoxMaybeRaw: has DeclFeatures.bitBoxMaybeRaw
                  , hasAllInt32: hasAny (DeclFeatures.bitAllInt32 .|. DeclFeatures.bitSTArray)
                  } modNameStr
              # runWhen hasLoop (SimdLoops.optimizeDecls modNameStr)
              # AdtMicroOpts.optimizeDeclsWith
                  { hasLoop
                  , hasEqOrOpt: hasAny (DeclFeatures.bitEqFn .|. DeclFeatures.bitStructDecl .|. DeclFeatures.bitStructValue .|. DeclFeatures.bitSTArray .|. DeclFeatures.bitApply)
                  } modNameStr
              # runWhen (hasAny (DeclFeatures.bitNativeArray .|. DeclFeatures.bitNativeArrayReturn)) (OwnedArrayPipelines.optimizeDecls modNameStr)
              # runWhen hasLoop SliceBce.optimizeDecls
              # runWhen (not (Array.null reboxDecls)) (ReboxOpt.optimizeDecls modNameStr reboxDecls)
          finalizeDecls =
            if has DeclFeatures.bitRecord then Int32Loops.collapseDecls <<< map RecordReadGroups.declaration
            else Int32Loops.collapseDecls
        in
          Tuple
            [ finalizeDecls allModuleDecls
            , Int32Loops.collapseDecls (map RecordReadGroups.declaration reboxDecls)
            , foreignGetters
            ]
            (Map.union exportedWriters exportedValArrs)
    goFile = { packageName: "purescript", imports: collectImports declarationGroups, declarationGroups }

  in
    { code: printGoFile goFile
    , functions: Map.union normalFunctions (Map.union directEffectGlobalFunctions (Map.union extraGlobalFunctions ffiGlobalFunctions))
    , file: goFile
    }

translateExpr :: TranslateExpr
translateExpr = translateExprWith Map.empty

translateExprWith :: RecordConsumer.Plans -> TranslateExpr
translateExprWith proofs context@{ metadata, codegenStateRef, modNameStr, bound, options: { inEffectBlock }, mbExpectedExprType } nextId tcoExpr@(TcoExpr _ expr) =
  let
    recur = translateExprWith proofs
    child = childContext context Nothing
    isEff = isEffectNode tcoExpr
  in
    if isEff && not inEffectBlock then
      EffectExprs.wrap recur context nextId tcoExpr
    else
      case expr of
        Typed type_ a ->
          TypedExprs.annotated recur context nextId type_ a
        Var (Qualified mbMn (Ident i)) ->
          let
            safeName = sanitizeName i
            vType = case mbMn of
              Just mn ->
                let
                  modStr = unwrap mn
                in
                  case LookupTable.lookup (modStr <> "." <> i) metadata.globalTypes of
                    Just ty -> goTypeOf metadata modNameStr ty
                    Nothing -> TypeValue
              Nothing -> TypeValue
          in
            case mbMn of
              Just mn ->
                let
                  modStr = unwrap mn
                  modPkg = String.replaceAll (Pattern ".") (Replacement "_") modStr
                  rawCall = GoCall (GoRef (SymbolReference (generated modPkg ("Get_" <> modPkg <> "_" <> safeName)))) []
                in
                  { stmts: StmtEmpty, expr: coerceGoExpr codegenStateRef modNameStr rawCall TypeValue vType, exprType: vType, nextId }
              Nothing ->
                let
                  rawCall = GoCall (GoRef (SymbolReference (generated modNameStr ("Get_" <> modNameStr <> "_" <> safeName)))) []
                in
                  { stmts: StmtEmpty, expr: coerceGoExpr codegenStateRef modNameStr rawCall TypeValue vType, exprType: vType, nextId }

        Local mbIdent lvl ->
          let
            v = fromMaybe { name: localId mbIdent lvl, goType: TypeValue } (Map.lookup (localId mbIdent lvl) bound)
          in
            { stmts: StmtEmpty, expr: GoVar v.name, exprType: v.goType, nextId }

        Lit value
          | Just result <- PrimitiveExprs.literal value ->
              { stmts: StmtEmpty, expr: result.expr, exprType: result.exprType, nextId }

        Lit (LitArray xs) ->
          LiteralExprs.array recur context nextId xs

        Lit (LitRecord props) ->
          LiteralExprs.record recur context nextId (getExprType tcoExpr) props

        expr_
          | ( case expr_ of
                App _ _ -> true
                Syn.TypeApp _ _ -> true
                _ -> false
            ) ->
              CallExprs.application recur context nextId tcoExpr

        Abs args body ->
          FunctionExprs.abstraction recur context nextId tcoExpr args body

        UncurriedApp fn args ->
          CallExprs.uncurriedApplication recur context nextId tcoExpr fn args

        UncurriedAbs args body ->
          FunctionExprs.uncurriedAbstraction recur context nextId tcoExpr args body

        UncurriedEffectApp fn args ->
          CallExprs.effectApplication recur context nextId fn args

        UncurriedEffectAbs args body ->
          FunctionExprs.effectAbstraction recur context nextId tcoExpr args body

        EffectBind mbIdent lvl binding body ->
          EffectExprs.bindEffect recur context nextId mbIdent lvl binding body

        EffectPure binding ->
          EffectExprs.pureValue recur context nextId binding

        EffectDefer binding ->
          EffectExprs.defer recur context nextId binding

        Let mbIdent lvl binding body ->
          case RecordConsumer.emit proofs recur context nextId mbIdent lvl binding body of
            Just result -> result
            Nothing -> BindingExprs.nonRecursive recur context nextId mbIdent lvl binding body

        LetRec lvl bindings body ->
          BindingExprs.recursive recur context nextId tcoExpr lvl bindings body

        Accessor obj accessor ->
          let
            resObj = recur child nextId obj
          in
            case accessor of
              GetProp prop ->
                let
                  objExprType = resolveAccessorExprType metadata modNameStr context.localExprTypes obj
                  result = RecordExprs.getProp metadata codegenStateRef modNameStr prop objExprType { expr: resObj.expr, exprType: resObj.exprType }
                in
                  { stmts: resObj.stmts, expr: result.expr, exprType: result.exprType, nextId: resObj.nextId }
              GetIndex idx -> { stmts: resObj.stmts, expr: GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayAccess") [ (boxGoExpr codegenStateRef modNameStr resObj.expr resObj.exprType), GoInt idx ], exprType: TypeValue, nextId: resObj.nextId }
              GetCtorField (Qualified mbMod _) _ _ (Ident ctorName) _ idx ->
                let
                  result = AdtExprs.getField metadata codegenStateRef modNameStr
                    { moduleName: mbMod, ctorName, index: idx }
                    { expr: resObj.expr, exprType: resObj.exprType, sourceType: getExprType obj }
                in
                  { stmts: resObj.stmts, expr: result.expr, exprType: result.exprType, nextId: resObj.nextId }

        Update obj props ->
          let
            resObj = recur child nextId obj
            accProps = foldl
              ( \acc (Prop key val) ->
                  let
                    resVal = recur child acc.nextId val
                  in
                    { stmts: acc.stmts <> resVal.stmts, exprs: Array.snoc acc.exprs { key, expr: resVal.expr, goType: resVal.exprType }, exprType: TypeValue, nextId: resVal.nextId }
              )
              { stmts: StmtEmpty, exprs: [], exprType: TypeValue, nextId: resObj.nextId }
              props
            resultType = map (goTypeOf metadata modNameStr) mbExpectedExprType
            result = RecordExprs.update codegenStateRef modNameStr (getExprType obj) resultType { expr: resObj.expr, exprType: resObj.exprType } accProps.exprs
          in
            { stmts: resObj.stmts <> accProps.stmts, expr: result.expr, exprType: result.exprType, nextId: accProps.nextId }

        CtorDef _ _ (Ident name) fields ->
          ConstructorExprs.definition context nextId tcoExpr name fields

        CtorSaturated (Qualified mbMod _) _ _ (Ident name) props ->
          ConstructorExprs.saturated recur context nextId tcoExpr mbMod name props

        Fail msg ->
          ControlExprs.failure context nextId tcoExpr msg

        Branch branches def ->
          ControlExprs.branch recur context nextId branches def

        PrimOp (Op1 op1 e)
          | Just emit <- PrimitiveExprs.unary codegenStateRef modNameStr op1 ->
              let
                resE = recur child nextId e
                result = emit { expr: resE.expr, exprType: resE.exprType }
              in
                { stmts: resE.stmts, expr: result.expr, exprType: result.exprType, nextId: resE.nextId }

        PrimOp (Op1 (OpIsTag (Qualified mbMod (Ident tag))) e) ->
          case mbMod of
            Just (CoreFn.ModuleName "Data.Ordering")
              | Just fastOrd <- NumericOps.emitOrderingTagTest recur context nextId tag e -> fastOrd
            _ ->
              let
                -- An ADT's tag is independent of its unboxed representation:
                -- coercing a boxed List or flat scalar sum here would traverse
                -- or unbox its payload merely to inspect its constructor tag.
                recurOperand expected operand@(TcoExpr _ syntax) =
                  case syntax of
                    Typed type_ inner -> case goTypeOf metadata modNameStr type_ of
                      TypeStructPointer _ -> recurOperand (Just type_) inner
                      TypeStructValue _ _ -> recurOperand (Just type_) inner
                      _ -> recur (child { mbExpectedExprType = expected }) nextId operand
                    _ ->
                      recur (child { mbExpectedExprType = expected }) nextId operand
                resE = recurOperand Nothing e
              in
                AdtExprs.isTag metadata codegenStateRef modNameStr mbMod tag resE

        PrimOp (Op1 OpArrayLength e)
          | Just result <- StringOps.emitSplitLength recur child nextId e ->
              result
          | otherwise ->
              let
                resE = recur child nextId e
              in
                case resE.exprType of
                  TypeNativeArray _ -> { stmts: resE.stmts, expr: GoCall (GoVar "int64") [ GoCall (GoVar "len") [ resE.expr ] ], exprType: TypeInt64, nextId: resE.nextId }
                  _ -> { stmts: resE.stmts, expr: GoCall (GoVar "int64") [ GoCall (GoSelector (GoVar "gopurs_runtime") "ArrayLength") [ boxGoExpr codegenStateRef modNameStr resE.expr resE.exprType ] ], exprType: TypeInt64, nextId: resE.nextId }

        PrimOp (Op2 OpBooleanAnd e1 e2) ->
          ControlExprs.booleanAnd recur context nextId e1 e2

        PrimOp (Op2 OpBooleanOr e1 e2) ->
          ControlExprs.booleanOr recur context nextId e1 e2

        PrimOp (Op2 OpArrayIndex e1 e2) ->
          ArrayIntrinsics.unsafeIndex recur context nextId e1 e2

        PrimOp (Op2 OpStringAppend e1 e2)
          | Just result <- StringOps.emitConcatChain recur child nextId e1 e2 ->
              result

        PrimOp (Op2 op2 e1 e2)
          | Just result <- PrimitiveExprs.stringLengthComparison recur context nextId op2 e1 e2 ->
              result
          | Just result <- PrimitiveExprs.stringPrefixSuffixComparison recur context nextId op2 e1 e2 ->
              result
          | Just result <- PrimitiveExprs.moduloZeroComparison recur context nextId op2 e1 e2 ->
              result

        PrimOp (Op2 op2 e1 e2)
          | Just result <- PrimitiveExprs.modularIntProduct recur context nextId op2 e1 e2 ->
              result
          | Just result <- PrimitiveExprs.boundedIntProduct recur context nextId op2 e1 e2 ->
              result
          | Just result <- PrimitiveExprs.guardedIntProduct recur context nextId op2 e1 e2 ->
              result
          | Just result <- PrimitiveExprs.constantPositiveDivMod recur context nextId op2 e1 e2 ->
              result

        PrimOp (Op2 op2 e1 e2)
          | Just emit <- PrimitiveExprs.binary codegenStateRef modNameStr op2 ->
              let
                res1 = recur child nextId e1
                res2 = recur child res1.nextId e2
                result = emit { expr: res1.expr, exprType: res1.exprType } { expr: res2.expr, exprType: res2.exprType }
              in
                { stmts: res1.stmts <> res2.stmts, expr: result.expr, exprType: result.exprType, nextId: res2.nextId }

        PrimEffect eff ->
          EffectExprs.primitive recur context nextId eff

        _ -> { stmts: StmtEmpty, expr: GoVar "gopurs_runtime.Value{}", exprType: TypeValue, nextId }

resolveAccessorExprType :: CodegenMetadata -> String -> Map.Map String CoreFn.ExprType -> TcoExpr -> CoreFn.ExprType
resolveAccessorExprType metadata modNameStr localExprTypes expr@(TcoExpr _ syn) =
  case getExprType expr of
    CoreFn.Any -> case syn of
      Typed _ inner -> resolveAccessorExprType metadata modNameStr localExprTypes inner
      Syn.TypeApp inner _ -> resolveAccessorExprType metadata modNameStr localExprTypes inner
      Local mbIdent lvl -> fromMaybe CoreFn.Any (Map.lookup (localId mbIdent lvl) localExprTypes)
      Accessor inner (GetCtorField (Qualified mbMod _) _ _ (Ident ctorName) _ idx) ->
        case resolveAccessorExprType metadata modNameStr localExprTypes inner of
          CoreFn.ADT _ _ typeArgs ->
            let
              ctorMod = case mbMod of
                Just m -> String.replaceAll (Pattern ".") (Replacement "_") (unwrap m)
                Nothing -> modNameStr
              key = ctorMod <> "." <> ctorName
            in
              case Map.lookup key metadata.ctorTypes of
                Just ctorInfo | Array.length ctorInfo.vars == Array.length typeArgs ->
                  case Array.index ctorInfo.fields idx of
                    Just fieldTy ->
                      substExprType (Map.fromFoldable (Array.zip ctorInfo.vars typeArgs)) fieldTy
                    Nothing -> CoreFn.Any
                _ -> CoreFn.Any
          _ -> CoreFn.Any
      _ -> CoreFn.Any
    ty -> ty
  where
  substExprType env = go
    where
    go = case _ of
      CoreFn.TypeVar name -> fromMaybe (CoreFn.TypeVar name) (Map.lookup name env)
      CoreFn.Array t -> CoreFn.Array (go t)
      CoreFn.ADT n p args -> CoreFn.ADT n p (map go args)
      CoreFn.TypeApp f args -> CoreFn.TypeApp (go f) (map go args)
      CoreFn.Func args r -> CoreFn.Func (map go args) (go r)
      CoreFn.Record row -> CoreFn.Record (go row)
      CoreFn.Row fields tail -> CoreFn.Row (map (\(Tuple k v) -> Tuple k (go v)) fields) (map go tail)
      CoreFn.ForAll vs t -> CoreFn.ForAll vs (substExprType (foldl (flip Map.delete) env vs) t)
      CoreFn.ConstrainedType cs t -> CoreFn.ConstrainedType (map (\(Tuple q args) -> Tuple q (map go args)) cs) (go t)
      other -> other
