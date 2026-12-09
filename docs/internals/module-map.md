# Module map

Use this map to find the module responsible for a compiler behavior and see
which `Gopurs.*` modules it imports directly. Each row describes one PureScript
module. The phase groups organize responsibilities; they are not execution
order or a proposed directory layout. The [architecture guide](architecture.md)
explains execution order; the [naming guide](naming.md) defines the terminology.

The map covers **199 modules**. `node tools/checks/check-docs.mjs` verifies source
paths, duplicate rows and complete coverage against `src/`. Import lists below
are sorted and deduplicated from the module source.

## Driver — orchestration

| Module and source | Phase | Responsibility | Direct dependencies |
| --- | --- | --- | --- |
| `Gopurs.Driver`<br>`src/Gopurs/Driver.purs` | Driver | Orders compilation phases and exposes `compile`. | `Cache.HeaderPreload`, `Driver.Build`, `Driver.Cache`, `Driver.Config`, `Driver.Manifest`, `Driver.Output`, `Driver.Prepare`, `Driver.Prepare.Persistent`, `Frontend.Compile`, `Frontend.MemoryTast`, `Frontend.MuHost`, `Host.Diagnostics`, `Host.Metrics` |
| `Gopurs.Driver.Build`<br>`src/Gopurs/Driver/Build.purs` | Driver | Selects the PBO builder, publishes signatures and feeds emission batches. | `Cache.HeaderPreload`, `Cache.Modules`, `Cache.Wire`, `CodeGen`, `Driver.Cache`, `Driver.Config`, `Driver.Prepare`, `Emission`, `Host.Metrics` |
| `Gopurs.Driver.Config`<br>`src/Gopurs/Driver/Config.purs` | Driver | Reads CLI options and environment settings with their bounds. | `Emission`, `Frontend.MuHost` |
| `Gopurs.Driver.Manifest`<br>`src/Gopurs/Driver/Manifest.purs` | Driver | Constructs, reads and compares input/output manifests. | `Cache.Wire`, `ExprContext` |
| `Gopurs.Driver.Output`<br>`src/Gopurs/Driver/Output.purs` | Driver | Emits prepared modules, runtime source and entry points. | `CodeGen`, `CodegenState`, `Driver.Cache`, `ExprContext`, `FfiBridge`, `FfiSupport`, `FfiTypes`, `GoSource`, `GoSymbol`, `Host.Diagnostics`, `Runtime.Simd`, `Runtime.Source` |
| `Gopurs.Driver.TreeShake`<br>`src/Gopurs/Driver/TreeShake.purs` | Driver | Prunes unreachable declarations and builds minimal declaration sets for `--main`. | `Cache.Wire`, `GoAst` |
| `Gopurs.Emission`<br>`src/Gopurs/Emission.purs` | Driver | Schedules emission batches, dependencies and fiber backpressure. | `Host.Metrics` |

## Frontend — embedded `mu` integration

| Module and source | Phase | Responsibility | Direct dependencies |
| --- | --- | --- | --- |
| `Gopurs.Frontend.Compile`<br>`src/Gopurs/Frontend/Compile.purs` | Frontend | Runs the embedded `mu` frontend in memory, manages `.mu-cache`, resolves Go deps, and serves lazy `MemoryTast`. | `BuildCache`, `Driver.Config`, `Frontend.MemoryTast`, `Frontend.MuBridge`, `Frontend.MuHost`, `Frontend.SpagoSources`, `Host.Metrics` |
| `Gopurs.Frontend.MemoryTast`<br>`src/Gopurs/Frontend/MemoryTast.purs` | Frontend | Defines the in-memory typed CoreFn provider interface passed from `mu` to PBO. | — |
| `Gopurs.Frontend.MuBridge`<br>`src/Gopurs/Frontend/MuBridge.purs` | Frontend | Converts `mu` in-memory typed modules directly into PBO `CoreFn.Module Ann` with pointer memoization. | `Frontend.MuHost` |
| `Gopurs.Frontend.MuHost`<br>`src/Gopurs/Frontend/MuHost.purs` | Frontend | Exposes Go/JS host capabilities, `MuPerfOps`, Go dependency installation, and `go build` helpers for `mu`. | — |
| `Gopurs.Frontend.SpagoSources`<br>`src/Gopurs/Frontend/SpagoSources.purs` | Frontend | Discovers workspace and transitive dependency `.purs` sources directly from `spago.yaml` and `spago.lock`. | `Frontend.MuHost` |
| `Gopurs.Frontend.Watch`<br>`src/Gopurs/Frontend/Watch.purs` | Frontend | Runs explicit foreground `--watch` incremental rebuild loops with warm in-memory caches. | `Driver`, `Driver.Config`, `Frontend.MuHost`, `Frontend.SpagoSources`, `Host.Watch` |

## Prepare — loading, metadata and specialization

| Module and source | Phase | Responsibility | Direct dependencies |
| --- | --- | --- | --- |
| `Gopurs.AdtMetadata`<br>`src/Gopurs/AdtMetadata.purs` | Prepare | Derives ADT pointer and enum representations from TAST. | `GoAst` |
| `Gopurs.ClassMetadata`<br>`src/Gopurs/ClassMetadata.purs` | Prepare | Indexes classes, superclasses and methods by label. | — |
| `Gopurs.ConstructorLayout`<br>`src/Gopurs/ConstructorLayout.purs` | Prepare | Resolves constructor identity, fields and generic arguments. | `CodegenState`, `ConstructorMetadata`, `GoAst`, `GoSymbol`, `GoTypes`, `SharedContainerLayout` |
| `Gopurs.ConstructorMetadata`<br>`src/Gopurs/ConstructorMetadata.purs` | Prepare | Describes constructors, fields and identities. | `GoAst` |
| `Gopurs.Driver.Prepare`<br>`src/Gopurs/Driver/Prepare.purs` | Prepare | Loads TAST, assembles metadata and prepares specialized modules. | `AdtMetadata`, `Cache.LookupTable`, `Cache.Wire`, `ClassMetadata`, `CodegenState`, `ConstructorMetadata`, `Driver.Cache`, `Driver.Prepare.Projection`, `Driver.Prepare.Proof`, `Driver.TreeShake`, `GlobalTypes`, `Host.Metrics`, `Monomorphization`, `Preparation`, `ReboxMetadata`, `SharedRecordLayout` |
| `Gopurs.Driver.Prepare.Persistent`<br>`src/Gopurs/Driver/Prepare/Persistent.purs` | Prepare | Preloads, projects and publishes persistent preparation artifacts. | `BuildCache`, `Cache.LookupTable`, `Cache.Wire`, `ClassMetadata`, `Driver.Cache`, `Driver.Manifest`, `Driver.Prepare`, `Driver.Prepare.Projection`, `Driver.Prepare.ProjectionCapsule`, `Driver.Prepare.Proof`, `Driver.TreeShake`, `GlobalTypes`, `Host.Metrics`, `Monomorphization`, `Preparation` |
| `Gopurs.Driver.Prepare.Projection`<br>`src/Gopurs/Driver/Prepare/Projection.purs` | Prepare | Splits and merges prepared-module projections. | `Cache.LookupTable`, `CodegenState` |
| `Gopurs.Driver.Prepare.ProjectionCapsule`<br>`src/Gopurs/Driver/Prepare/ProjectionCapsule.purs` | Prepare | Packs and reopens projections as verified fragments. | `Cache.LookupTable`, `CodegenState`, `Driver.Prepare.Projection` |
| `Gopurs.Driver.Prepare.Proof`<br>`src/Gopurs/Driver/Prepare/Proof.purs` | Prepare | Computes preparation identity and reuse proofs. | `Cache.Wire`, `GlobalTypes`, `Monomorphization`, `SharedContainerUsage`, `SharedRecordLayout` |
| `Gopurs.GlobalTypes`<br>`src/Gopurs/GlobalTypes.purs` | Prepare | Resolves global types of bindings and FFI imports. | — |
| `Gopurs.Monomorphization`<br>`src/Gopurs/Monomorphization.purs` | Prepare | Collects, propagates and applies monomorphic specializations. | `Cache.Wire`, `GlobalTypes`, `Monomorphization.ForeignForwarders`, `NativeRecordArgs` |
| `Gopurs.Monomorphization.ForeignForwarders`<br>`src/Gopurs/Monomorphization/ForeignForwarders.purs` | Prepare | Recognizes FFI wrappers excluded from specialized copies. | — |
| `Gopurs.Preparation`<br>`src/Gopurs/Preparation.purs` | Prepare | Runs one ordered, bounded round of preparation jobs in `Aff`. | — |
| `Gopurs.ReboxMetadata`<br>`src/Gopurs/ReboxMetadata.purs` | Prepare | Indexes fields converted between native and boxed representations. | `ClassMetadata`, `ConstructorMetadata`, `GoAst` |
| `Gopurs.SharedContainerUsage`<br>`src/Gopurs/SharedContainerUsage.purs` | Prepare | Selects concrete container families observed in source function-value types. | — |
| `Gopurs.SharedRecordLayout`<br>`src/Gopurs/SharedRecordLayout.purs` | Prepare | Selects shared record layouts from function-value and recursive-use evidence. | `AdtMetadata`, `SharedContainerUsage` |

## Rewrite — backend IR passes

| Module and source | Phase | Responsibility | Direct dependencies |
| --- | --- | --- | --- |
| `Gopurs.BorrowedObjects`<br>`src/Gopurs/BorrowedObjects.purs` | Rewrite | Proves and rewrites read-only borrowing of JSON objects. | `Cache.LookupTable`, `CodegenState` |
| `Gopurs.CatamorphismFusion`<br>`src/Gopurs/CatamorphismFusion.purs` | Rewrite | Deforests pure total closed-ADT catamorphisms across single, mutually recursive and wrapper-returning producer families. | `ImmediateApplications.Scope`, `WorkerNames` |
| `Gopurs.ClosedDictionaries`<br>`src/Gopurs/ClosedDictionaries.purs` | Rewrite | Rewrites and caches closed dictionaries. | `ClosedDictionaries.Admission`, `CodegenState` |
| `Gopurs.ClosedDictionaries.Admission`<br>`src/Gopurs/ClosedDictionaries/Admission.purs` | Rewrite | Separates existing-binding reuse from new cache admission. | `Cache.LookupTable`, `ClosedDictionaries.Scope`, `CodegenState` |
| `Gopurs.ClosedDictionaries.Scope`<br>`src/Gopurs/ClosedDictionaries/Scope.purs` | Rewrite | Checks lexical closure and absence of effects or recursion. | — |
| `Gopurs.ClosedIndexedFolds`<br>`src/Gopurs/ClosedIndexedFolds.purs` | Rewrite | Exposes closed primitive indexed array folds for downstream fusion and native workers. | `ArrayIndexedFold`, `CallAnalysis`, `CodegenState`, `ExprAnalysis`, `ImmediateApplications.Scope` |
| `Gopurs.ClosedScalar`<br>`src/Gopurs/ClosedScalar.purs` | Rewrite | Evaluates bounded closed Int computations and proven affine countdowns, retaining strict global reads and unknown work. | `ImmediateApplications.Scope` |
| `Gopurs.CodePointFold`<br>`src/Gopurs/CodePointFold.purs` | Rewrite | Exposes closed primitive code-point folds over canonical string conversions. | `ArrayIndexedFold`, `CallAnalysis`, `CallArguments`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoTypes`, `ImmediateApplications.Scope` |
| `Gopurs.CodePointTakeFold`<br>`src/Gopurs/CodePointTakeFold.purs` | Rewrite | Fuses immediately consumed canonical `take` calls into code-point folds. | `CallAnalysis`, `CodePointFold`, `CodegenState`, `ExprContext`, `ImmediateApplications.Scope` |
| `Gopurs.ConstructorFold`<br>`src/Gopurs/ConstructorFold.purs` | Rewrite | Fuses fresh constructor producers with complete ordered Int folds. | `ImmediateApplications.Scope`, `WorkerNames` |
| `Gopurs.DecoderSchemas`<br>`src/Gopurs/DecoderSchemas.purs` | Rewrite | Specializes JSON decoder schemas and workers. | `Cache.LookupTable`, `CodegenState`, `DecoderSchemas.Admission`, `DecoderSchemas.Source`, `DecoderSchemas.Workers`, `GoAst` |
| `Gopurs.DecoderSchemas.Admission`<br>`src/Gopurs/DecoderSchemas/Admission.purs` | Rewrite | Admits decoder schemas and their programs. | `DecoderSchemas.Programs`, `DecoderSchemas.Source`, `DecoderSchemas.Types` |
| `Gopurs.DecoderSchemas.Programs`<br>`src/Gopurs/DecoderSchemas/Programs.purs` | Rewrite | Derives dictionary programs from schemas. | `DecoderSchemas.Source`, `DecoderSchemas.Types` |
| `Gopurs.DecoderSchemas.Source`<br>`src/Gopurs/DecoderSchemas/Source.purs` | Rewrite | Resolves source dictionaries and schema symbols. | — |
| `Gopurs.DecoderSchemas.Stream`<br>`src/Gopurs/DecoderSchemas/Stream.purs` | Rewrite | Builds transactional streaming decoders with the historical fallback. | `CodegenState`, `DecoderSchemas.Types`, `GoAst`, `GoSymbol`, `GoTypes`, `Printer` |
| `Gopurs.DecoderSchemas.Types`<br>`src/Gopurs/DecoderSchemas/Types.purs` | Rewrite | Defines schemas, programs and admission weights. | — |
| `Gopurs.DecoderSchemas.Workers`<br>`src/Gopurs/DecoderSchemas/Workers.purs` | Rewrite | Constructs decoder-schema workers. | `CodegenState`, `DecoderSchemas.Stream`, `DecoderSchemas.Types`, `GoAst`, `GoSymbol`, `Printer` |
| `Gopurs.EndoWorkers`<br>`src/Gopurs/EndoWorkers.purs` | Rewrite | Promotes recursive Endo / difference-list builders into direct accumulator workers. | `ImmediateApplications.Scope`, `WorkerNames` |
| `Gopurs.FunctionFusion`<br>`src/Gopurs/FunctionFusion.purs` | Rewrite | Admits counted function producers and reduces their proved scalar consumers before creating workers. | `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoFunctions`, `WorkerNames` |
| `Gopurs.GenericFusion`<br>`src/Gopurs/GenericFusion.purs` | Rewrite | Deforests `genericEq`, `genericCompare` and `genericShow` directly onto constructors. | `ImmediateApplications.Scope` |
| `Gopurs.ImmediateApplications`<br>`src/Gopurs/ImmediateApplications.purs` | Rewrite | Admits and reduces safe immediate applications. | `ImmediateApplications.Scope` |
| `Gopurs.ImmediateApplications.Scope`<br>`src/Gopurs/ImmediateApplications/Scope.purs` | Rewrite | Computes occurrences, substitutions and local-level renaming. | — |
| `Gopurs.LinearList`<br>`src/Gopurs/LinearList.purs` | Rewrite | Generates consuming TRMC workers for singly-linked Int pointer lists. | `CodegenState`, `ConstructorLayout`, `GoAst`, `GoSymbol`, `GoTypes`, `Printer`, `WorkerNames` |
| `Gopurs.ListFusion`<br>`src/Gopurs/ListFusion.purs` | Rewrite | Fuses closed list producer/filter/fold pipelines into scalar loops. | `CodegenState`, `ImmediateApplications.Scope` |
| `Gopurs.ListReverseFoldFusion`<br>`src/Gopurs/ListReverseFoldFusion.purs` | Rewrite | Deforests `foldl` calls consuming pure owned `List.reverse`-builder workers into direct fused accumulators. | `ImmediateApplications.Scope`, `WorkerNames` |
| `Gopurs.NativeRecordArgs`<br>`src/Gopurs/NativeRecordArgs.purs` | Rewrite | Checks tail-call behavior and chooses record argument ABIs. | `GoAst`, `NativeRecordArgs.Projection`, `NativeRecordArgs.Source` |
| `Gopurs.NativeRecordArgs.Projection`<br>`src/Gopurs/NativeRecordArgs/Projection.purs` | Rewrite | Projects fields and admits native result layouts. | `GoAst`, `GoConversions`, `GoTypes` |
| `Gopurs.NativeRecordArgs.Source`<br>`src/Gopurs/NativeRecordArgs/Source.purs` | Rewrite | Proves shared reader sources before monomorphization. | `NativeRecordArgs.Projection` |
| `Gopurs.Ownership`<br>`src/Gopurs/Ownership.purs` | Rewrite | Computes consuming-worker fixed points and selects fresh calls. | `CodegenState`, `GoAst`, `GoSymbol`, `Ownership.Analysis`, `Ownership.BalancedLoop`, `Ownership.Candidates`, `Ownership.Types`, `Ownership.Workers` |
| `Gopurs.Ownership.Analysis`<br>`src/Gopurs/Ownership/Analysis.purs` | Rewrite | Analyzes paths, scalar terms, tree terms and freshness. | `CodegenState`, `GoAst`, `Ownership.Types`, `PrimitiveExprs` |
| `Gopurs.Ownership.BalancedLoop`<br>`src/Gopurs/Ownership/BalancedLoop.purs` | Rewrite | Specializes proven-invariant iterative and slab-backed balanced tree builders. | `CodegenState`, `GoAst`, `GoSymbol`, `Ownership.Analysis`, `Ownership.Continuations`, `Ownership.Types` |
| `Gopurs.Ownership.Candidates`<br>`src/Gopurs/Ownership/Candidates.purs` | Rewrite | Admits layouts/signatures and reserves worker/helper names. | `CodegenState`, `GoAst`, `GoTypes`, `Ownership.Analysis`, `Ownership.Types` |
| `Gopurs.Ownership.Continuations`<br>`src/Gopurs/Ownership/Continuations.purs` | Rewrite | Builds continuation structures for consuming ownership workers. | `GoAst`, `Ownership.Analysis`, `Ownership.Types`, `Printer` |
| `Gopurs.Ownership.Types`<br>`src/Gopurs/Ownership/Types.purs` | Rewrite | Defines ownership-analysis types. | `CodegenState`, `GoAst` |
| `Gopurs.Ownership.Workers`<br>`src/Gopurs/Ownership/Workers.purs` | Rewrite | Emits captures, reusable cells and consuming declarations. | `CodegenState`, `GoAst`, `GoSymbol`, `Ownership.Analysis`, `Ownership.Continuations`, `Ownership.Types` |
| `Gopurs.RecordBuilderFusion`<br>`src/Gopurs/RecordBuilderFusion.purs` | Rewrite | Fuses linear `Record.Builder` insert, modify, delete and rename pipelines. | `GoTypes`, `ImmediateApplications.Scope` |
| `Gopurs.RecursiveEtaExpand`<br>`src/Gopurs/RecursiveEtaExpand.purs` | Rewrite | Promotes curried recursive arity and fuses constructor-continuation loops. | `EndoWorkers`, `ImmediateApplications.Scope`, `WorkerNames` |
| `Gopurs.RefLoopRegions`<br>`src/Gopurs/RefLoopRegions.purs` | Rewrite | Eliminates intermediate writes in proven private, non-escaping mutable reference regions. | `ImmediateApplications.Scope` |
| `Gopurs.RegexMatchProjection`<br>`src/Gopurs/RegexMatchProjection.purs` | Rewrite | Projects whole-match regex consumers when the compatible port contract and complete uses are proven. | `Cache.LookupTable`, `CodegenState` |
| `Gopurs.ThunkFusion`<br>`src/Gopurs/ThunkFusion.purs` | Rewrite | Admits and rewrites thunk producers into counted workers, then simplifies their closed scalar calls. | `ClosedScalar`, `WorkerNames` |
| `Gopurs.WorkerNames`<br>`src/Gopurs/WorkerNames.purs` | Rewrite | Reserves worker names for fusion passes. | `GoAst` |

## Emit — Go translation and rendering

| Module and source | Phase | Responsibility | Direct dependencies |
| --- | --- | --- | --- |
| `Gopurs.AdtExprs`<br>`src/Gopurs/AdtExprs.purs` | Emit | Constructs ADT representations and constructor reuse. | `CodegenState`, `ConstructorLayout`, `ExprContext`, `GoAst`, `GoConversions`, `GoConversions.NativeAdts`, `GoTypes`, `Printer` |
| `Gopurs.AffineLoops`<br>`src/Gopurs/AffineLoops.purs` | Emit | Recognizes affine recurrences and emits bounded arithmetic fast paths while retaining strict unused global reads. | `ExprContext`, `GoAst`, `GoFunctions`, `RecordAffineLoops`, `ScalarEvolution` |
| `Gopurs.ArrayConcat`<br>`src/Gopurs/ArrayConcat.purs` | Emit | Emits native array concatenation directly for concrete consumers. | `ArrayIntrinsics.Source`, `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.ArrayEquality`<br>`src/Gopurs/ArrayEquality.purs` | Emit | Emits native array equality for canonical scalar dictionaries. | `ArrayIntrinsics.Source`, `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.ArrayIndexedFold`<br>`src/Gopurs/ArrayIndexedFold.purs` | Emit | Emits read-only indexed array folds without copying source buffers. | `ArrayIntrinsics.Source`, `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.ArrayIntrinsics`<br>`src/Gopurs/ArrayIntrinsics.purs` | Emit | Recognizes and emits map, mapWithIndex, filter and foldl. | `AdtMetadata`, `ArrayIntrinsics.Callback`, `ArrayIntrinsics.Index`, `ArrayIntrinsics.Source`, `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoTypes` |
| `Gopurs.ArrayIntrinsics.Callback`<br>`src/Gopurs/ArrayIntrinsics/Callback.purs` | Emit | Resolves native callback workers and translates adjacent typed lambdas. | `CallAnalysis`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoTypes` |
| `Gopurs.ArrayIntrinsics.Index`<br>`src/Gopurs/ArrayIntrinsics/Index.purs` | Emit | Admits indexing and converts selected elements. | `ArrayIntrinsics.Source`, `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoConversions.NativeAdts`, `GoTypes` |
| `Gopurs.ArrayIntrinsics.Source`<br>`src/Gopurs/ArrayIntrinsics/Source.purs` | Emit | Binds evaluated arrays without copying their elements. | `GoAst` |
| `Gopurs.ArrayOps`<br>`src/Gopurs/ArrayOps.purs` | Emit | Specializes array partition, span, nub, unzip, ST push and slice operations. | `AdtExprs`, `ArrayIntrinsics.Source`, `ArraySort`, `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoTypes`, `ImmediateEffectBranches` |
| `Gopurs.ArrayProducerFold`<br>`src/Gopurs/ArrayProducerFold.purs` | Emit | Fuses array producers (map, filter, mapMaybe, range, concat) into single-pass folds. | `ArrayIndexedFold`, `ArrayIntrinsics.Source`, `ArrayOps`, `ArraySort`, `CallAnalysis`, `CallArguments`, `ClosedIndexedFolds`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `ImmediateApplications.Scope`, `IndexedAddLanes` |
| `Gopurs.ArrayRangeFold`<br>`src/Gopurs/ArrayRangeFold.purs` | Emit | Fuses an Int range/filter/sum pipeline without intermediate arrays. | `ArrayIntrinsics.Callback`, `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoSymbol`, `ScalarArrayFold`, `ScalarEvolution` |
| `Gopurs.ArraySnoc`<br>`src/Gopurs/ArraySnoc.purs` | Emit | Recognizes canonical snoc workers and emits a fresh native array with shallow element copies. | `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoFunctions` |
| `Gopurs.ArraySort`<br>`src/Gopurs/ArraySort.purs` | Emit | Emits native stable array sorting for the canonical Int comparator. | `AdtExprs`, `ArrayIntrinsics.Callback`, `ArrayIntrinsics.Source`, `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.ArrayTraverse`<br>`src/Gopurs/ArrayTraverse.purs` | Emit | Emits Either and State traversal loops over arrays. | `AdtExprs`, `ArrayTraverseState`, `ArrayTraverseTotal`, `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.ArrayTraverseFold`<br>`src/Gopurs/ArrayTraverseFold.purs` | Emit | Fuses array traversals with downstream folds and indexed consumers. | `ArrayProducerFold`, `ArrayTraverse`, `ArrayTraverseTotal`, `CallAnalysis`, `CallArguments`, `ClosedIndexedFolds`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `ImmediateApplications.Scope`, `IndexedAddLanes` |
| `Gopurs.ArrayTraverseState`<br>`src/Gopurs/ArrayTraverseState.purs` | Emit | Emits native `State s` array traversal loops without intermediate thunks. | `AdtMetadata`, `ArrayIntrinsics.Callback`, `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoTypes` |
| `Gopurs.ArrayTraverseTotal`<br>`src/Gopurs/ArrayTraverseTotal.purs` | Emit | Emits total array traversals for Maybe and Effect without intermediate allocations. | `AdtExprs`, `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoTypes` |
| `Gopurs.BindingExprs`<br>`src/Gopurs/BindingExprs.purs` | Emit | Emits local bindings, recursion and initialization. | `ArrayOps`, `ArrayTraverseFold`, `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoFunctions`, `GoSymbol`, `GoTypes`, `ImmediateEffectBranches`, `ImmediateEffectCombinators`, `ImmediateFfiEffects`, `LazyOps`, `ListOps`, `LocalWorkers`, `MapOps`, `Printer`, `StringOps`, `StringSplitFold` |
| `Gopurs.CallAnalysis`<br>`src/Gopurs/CallAnalysis.purs` | Emit | Analyzes call targets, application spines and closures. | `Cache.LookupTable`, `ExprAnalysis`, `ExprContext`, `GoAst` |
| `Gopurs.CallArguments`<br>`src/Gopurs/CallArguments.purs` | Emit | Translates, captures and adapts call arguments. | `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.CallExprs`<br>`src/Gopurs/CallExprs.purs` | Emit | Selects calls, overapplication and tail jumps. | `ArrayConcat`, `ArrayEquality`, `ArrayIndexedFold`, `ArrayIntrinsics`, `ArrayIntrinsics.Callback`, `ArrayOps`, `ArrayProducerFold`, `ArrayRangeFold`, `ArraySort`, `ArrayTraverse`, `CallAnalysis`, `CallArguments`, `CodePointFold`, `CodePointTakeFold`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `FoldableOps`, `FunctionFusion`, `GoAst`, `GoConversions`, `GoConversions.NativeAdts`, `GoFunctions`, `GoTypes`, `LazyOps`, `ListOps`, `MapOps`, `NumericOps`, `ObjectOps`, `ObjectTraverse`, `PrivateSTRegions`, `RecordOps`, `ScalarArrayFold`, `StateIdentityOps`, `StringConcatFold`, `StringOps`, `TailRecEffect`, `TailRecPure` |
| `Gopurs.CharCodeLoops`<br>`src/Gopurs/CharCodeLoops.purs` | Emit | Unboxes UTF-16 code-unit decode loops, synthesizes `int64` `Char -> Char` code-unit companions, accelerates ASCII LUT `countPrefix`/`cpDrop` loops and peels ASCII `uncons` fast paths. | `GoAst`, `GoSymbol`, `TailReturnPass` |
| `Gopurs.ClosedAdtHoist`<br>`src/Gopurs/ClosedAdtHoist.purs` | Emit | Hoists closed constant boxed ADTs to package-level cached values with `Rc = 0` and inlines stateless same-module function getters. | `GoAst`, `GoSymbol` |
| `Gopurs.ClosureCoalesce`<br>`src/Gopurs/ClosureCoalesce.purs` | Emit | Lifts immutable 1- and 2-`int64` scalar-capture closures to static `FuncCapInt`/`FuncCapInt2` helpers and coalesces nested concrete ADT allocations into single packed structs. | `GoAst`, `GoCode`, `GoSymbol` |
| `Gopurs.CodeGen`<br>`src/Gopurs/CodeGen.purs` | Emit | Dispatches expression translation and assembles a module's Go file. | `AdtExprs`, `ArrayIntrinsics`, `BindingExprs`, `BorrowedObjects`, `Cache.LookupTable`, `CallExprs`, `CatamorphismFusion`, `CharCodeLoops`, `ClosedAdtHoist`, `ClosedDictionaries`, `ClosedIndexedFolds`, `ClosedScalar`, `ClosureCoalesce`, `CodePointFold`, `CodegenState`, `ConstructorExprs`, `ConstructorFold`, `ControlExprs`, `DecoderSchemas`, `EffectExprs`, `ExprAnalysis`, `ExprContext`, `FfiBridge.ImmediateEffects`, `FunctionExprs`, `FunctionFusion`, `GenericFusion`, `GoAst`, `GoConversions`, `GoImports`, `GoSymbol`, `GoTypes`, `ImmediateApplications`, `InterpreterArena`, `LinearArraySnoc`, `LinearList`, `LinearOrdMapOwned`, `LinearRecordState`, `LinearStringBuilder`, `ListFusion`, `ListProducerFusion`, `ListReverseFoldFusion`, `LiteralExprs`, `ModuleBindings`, `ModuleDeclarations`, `MultiReturn`, `NumericOps`, `OwnedListLoops`, `Ownership`, `PrimitiveExprs`, `Printer`, `RecordBuilderFusion`, `RecordConsumer`, `RecordExprs`, `RecordReadGroups`, `RecursiveEtaExpand`, `RefLoopRegions`, `RegexMatchProjection`, `STArrayLoops`, `SimdLoops`, `SlabLoops`, `SliceProducerFusion`, `StringOps`, `ThunkFusion`, `TypedExprs`, `ValueArrayLoops` |
| `Gopurs.CodegenState`<br>`src/Gopurs/CodegenState.purs` | Emit | Defines immutable emission metadata and mutable translation state. | `AdtMetadata`, `Cache.LookupTable`, `ClassMetadata`, `ConstructorMetadata`, `GoAst`, `GoSymbol`, `ReboxMetadata` |
| `Gopurs.ConstructorExprs`<br>`src/Gopurs/ConstructorExprs.purs` | Emit | Translates constructor definitions and saturated construction. | `AdtExprs`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoTypes` |
| `Gopurs.ControlExprs`<br>`src/Gopurs/ControlExprs.purs` | Emit | Translates branches, alternatives and control flow. | `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoSymbol`, `GoTypes`, `Printer` |
| `Gopurs.CpsDefunc`<br>`src/Gopurs/CpsDefunc.purs` | Emit | Defunctionalizes self-tail-recursive CPS workers into flat iterative loops. | `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoFunctions` |
| `Gopurs.DirectEffects`<br>`src/Gopurs/DirectEffects.purs` | Emit | Emits direct-style `Exec_` workers and leaf effect inlining for recursive `Effect`/`ST` loops and `ST` helpers. | `CallAnalysis`, `CallArguments`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoSymbol`, `GoTypes` |
| `Gopurs.EffectExprs`<br>`src/Gopurs/EffectExprs.purs` | Emit | Translates effect expressions and their wrappers, including native integer entries for cached typed actions. | `ArrayOps`, `ExprAnalysis`, `ExprContext`, `FoldableOps`, `GoAst`, `GoConversions`, `ImmediateEffectBranches`, `ImmediateFfiEffects` |
| `Gopurs.EffectRefHoist`<br>`src/Gopurs/EffectRefHoist.purs` | Emit | Hoists loop-invariant parameters out of tail-recursive effect loops. | `GoAst`, `GoFunctions`, `GoSymbol` |
| `Gopurs.ExprAnalysis`<br>`src/Gopurs/ExprAnalysis.purs` | Emit | Provides read-only expression analyses. | `ExprContext`, `GoAst`, `GoTypes` |
| `Gopurs.ExprContext`<br>`src/Gopurs/ExprContext.purs` | Emit | Carries translation context, results and callbacks. | `CodegenState`, `GoAst`, `GoSymbol` |
| `Gopurs.FfiBridge`<br>`src/Gopurs/FfiBridge.purs` | Emit | Assembles typed FFI bridges. | `CodegenState`, `FfiBridge.Effects`, `FfiBridge.ImmediateEffects`, `FfiBridge.Render`, `FfiBridge.Signatures`, `FfiBridge.TypeSupport`, `FfiTypes`, `GoAst`, `GoTypes` |
| `Gopurs.FfiBridge.Effects`<br>`src/Gopurs/FfiBridge/Effects.purs` | Emit | Validates effect contracts and generates deferred Go actions and asynchronous adapters. | `FfiBridge.Structured`, `FfiBridge.TypeSupport`, `FfiBridge.Values`, `FfiTypes` |
| `Gopurs.FfiBridge.ImmediateEffects`<br>`src/Gopurs/FfiBridge/ImmediateEffects.purs` | Emit | Publishes direct workers for adjacent foreign effects, exposing polymorphic interface arguments without changing their boxed representation. | `CodegenState`, `FfiBridge.Effects`, `FfiBridge.TypeSupport`, `FfiBridge.Values`, `FfiTypes`, `GoAst`, `GoSymbol` |
| `Gopurs.FfiBridge.Render`<br>`src/Gopurs/FfiBridge/Render.purs` | Emit | Renders wrappers, workers and missing-FFI declarations. | `FfiBridge.Effects`, `FfiBridge.Signatures`, `FfiBridge.Structured`, `FfiBridge.TypeSupport`, `FfiBridge.Values`, `FfiTypes`, `GoTypes` |
| `Gopurs.FfiBridge.Signatures`<br>`src/Gopurs/FfiBridge/Signatures.purs` | Emit | Matches foreign declarations to native call signatures. | `CodegenState`, `FfiBridge.TypeSupport`, `FfiTypes`, `GoAst`, `GoSymbol` |
| `Gopurs.FfiBridge.Structured`<br>`src/Gopurs/FfiBridge/Structured.purs` | Emit | Validates closed-record fields and generates conversions to Go structs. | `FfiBridge.TypeSupport`, `FfiTypes`, `GoAst`, `GoTypes`, `Printer` |
| `Gopurs.FfiBridge.TypeSupport`<br>`src/Gopurs/FfiBridge/TypeSupport.purs` | Emit | Instantiates bridge types and generic arguments. | `FfiTypes` |
| `Gopurs.FfiBridge.Values`<br>`src/Gopurs/FfiBridge/Values.purs` | Emit | Adapts FFI arguments, callbacks and results, selecting exact native integer effect metadata with a boxed fallback. | `FfiBridge.Structured`, `FfiBridge.TypeSupport`, `FfiTypes`, `GoTypes` |
| `Gopurs.FfiSupport`<br>`src/Gopurs/FfiSupport.purs` | Emit | Parses Go FFI and exposes support operations. | `FfiTypes` |
| `Gopurs.FfiTypes`<br>`src/Gopurs/FfiTypes.purs` | Emit | Defines FFI bridge types. | — |
| `Gopurs.FoldableOps`<br>`src/Gopurs/FoldableOps.purs` | Emit | Specializes foldable operations (`find`, `foldMap`, `foldM`, `traverse_`) on native containers. | `AdtExprs`, `ArrayIntrinsics.Source`, `ArrayTraverseTotal`, `CallAnalysis`, `CallArguments`, `ClosedIndexedFolds`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoSymbol`, `GoTypes`, `ImmediateApplications.Scope`, `ImmediateEffectBranches`, `IndexedAddLanes` |
| `Gopurs.FunctionExprs`<br>`src/Gopurs/FunctionExprs.purs` | Emit | Translates abstractions, applications and functions. | `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `FunctionFusion`, `GoAst`, `GoConversions`, `GoFunctions`, `GoSymbol`, `GoTypes` |
| `Gopurs.GoAst`<br>`src/Gopurs/GoAst.purs` | Emit | Defines Go expression, type and declaration nodes. | `GoCode`, `GoSymbol` |
| `Gopurs.GoCode`<br>`src/Gopurs/GoCode.purs` | Emit | Carries opaque fragments and import dependencies. | `GoSymbol` |
| `Gopurs.GoConversions`<br>`src/Gopurs/GoConversions.purs` | Emit | Selects conversions, boxing and Value access. | `CodegenState`, `GoAst`, `GoConversions.NativeAdts`, `GoConversions.Rebox`, `GoSymbol`, `Printer`, `RecordShapeGuard` |
| `Gopurs.GoConversions.NativeAdts`<br>`src/Gopurs/GoConversions/NativeAdts.purs` | Emit | Describes native Maybe, Either and Tuple layouts. | `GoAst`, `Printer` |
| `Gopurs.GoConversions.Rebox`<br>`src/Gopurs/GoConversions/Rebox.purs` | Emit | Emits conversion helpers and tracks Rebox requests. | `CodegenState`, `GoAst`, `GoSymbol`, `GoTypes`, `Host.Diagnostics`, `Printer`, `ReboxMetadata` |
| `Gopurs.GoFunctions`<br>`src/Gopurs/GoFunctions.purs` | Emit | Constructs parameters, iteration bindings and curried wrappers. | `GoAst` |
| `Gopurs.GoImports`<br>`src/Gopurs/GoImports.purs` | Emit | Collects and renders Go module imports. | `GoAst`, `GoCode`, `GoSymbol` |
| `Gopurs.GoSource`<br>`src/Gopurs/GoSource.purs` | Emit | Binds Go sources to symbols and assembles package files. | `FfiSupport`, `GoCode`, `GoSymbol` |
| `Gopurs.GoSymbol`<br>`src/Gopurs/GoSymbol.purs` | Emit | Defines and compares Go symbols. | — |
| `Gopurs.GoTypes`<br>`src/Gopurs/GoTypes.purs` | Emit | Translates PureScript annotations into Go types. | `AdtMetadata`, `GoAst`, `GoSymbol`, `SharedContainerLayout`, `SharedRecordLayout` |
| `Gopurs.ImmediateEffectBranches`<br>`src/Gopurs/ImmediateEffectBranches.purs` | Emit | Emits direct-style effect branches inside immediately executed effect blocks. | `ControlExprs`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `ImmediateEffectCombinators` |
| `Gopurs.ImmediateEffectCombinators`<br>`src/Gopurs/ImmediateEffectCombinators.purs` | Emit | Emits direct-style `void`, `map`, `<*`, `*>`, `when` and `unless` for `Effect` and `ST`. | `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.ImmediateFfiEffects`<br>`src/Gopurs/ImmediateFfiEffects.purs` | Emit | Emits immediately consumed foreign actions, preserving argument order and caching immutable scalar literal conversions to polymorphic interfaces. | `CallAnalysis`, `CallArguments`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `FfiBridge.ImmediateEffects`, `GoAst`, `GoConversions`, `GoSymbol`, `ImmediateEffectBranches` |
| `Gopurs.IndexedAddLanes`<br>`src/Gopurs/IndexedAddLanes.purs` | Emit | Emits unrolled multi-lane `int32` accumulators for normalizing additive array folds. | `ArrayIndexedFold`, `CallAnalysis`, `ClosedIndexedFolds`, `ExprAnalysis`, `GoAst` |
| `Gopurs.Int32Loops`<br>`src/Gopurs/Int32Loops.purs` | Emit | Proves and versions scalar loops with signed 32-bit state. | `GoAst`, `GoFunctions` |
| `Gopurs.Int32Recursion`<br>`src/Gopurs/Int32Recursion.purs` | Emit | Specializes pure self-recursive `Int` functions into guarded native `int32` workers. | `CallAnalysis`, `ExprAnalysis`, `GoAst`, `GoFunctions`, `GoSymbol` |
| `Gopurs.InterpreterArena`<br>`src/Gopurs/InterpreterArena.purs` | Emit | Dispatches known scalar-capture and lifted unary closures directly inside non-escaping interpreter loops using a stack-allocated reusable ADT arena with an exact `Apply` fallback. | `GoAst`, `GoCode`, `GoSymbol`, `TailReturnPass` |
| `Gopurs.LazyOps`<br>`src/Gopurs/LazyOps.purs` | Emit | Fuses single-use `Lazy` thunks inside memoizing outer `defer` expressions. | `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.LinearArraySnoc`<br>`src/Gopurs/LinearArraySnoc.purs` | Emit | Promotes strictly linear `Array.snoc` loop accumulators to in-place `append` on fresh Go slices. | `GoAst`, `GoSymbol`, `SlabLoops` |
| `Gopurs.LinearOrdMapLoops`<br>`src/Gopurs/LinearOrdMapLoops.purs` | Emit | Promotes linearly owned `OrdMap`/`Set` accumulators in tail-recursive loops to transient COW mutations. | `GoAst`, `GoFunctions`, `GoSymbol`, `SlabLoops` |
| `Gopurs.LinearOrdMapOwned`<br>`src/Gopurs/LinearOrdMapOwned.purs` | Emit | Wraps strictly linear `OrdMap` loop accumulators in `OrdMapEnterOwned`/`OrdMapSealOwned` for in-place persistent updates. | `GoAst`, `GoSymbol`, `SlabLoops` |
| `Gopurs.LinearRecordState`<br>`src/Gopurs/LinearRecordState.purs` | Emit | Synthesizes in-place `*GRec` pointer-mutating companions for linear record-updating loop helpers to eliminate value-copying overhead. | `GoAst`, `GoSymbol`, `TailReturnPass` |
| `Gopurs.LinearStringBuilder`<br>`src/Gopurs/LinearStringBuilder.purs` | Emit | Promotes strictly linear string-append loop accumulators to `strings.Builder`. | `GoAst`, `GoSymbol`, `SlabLoops` |
| `Gopurs.ListFilter`<br>`src/Gopurs/ListFilter.purs` | Emit | Builds filtered lists forward while sharing the immutable retained suffix. | `CallAnalysis`, `CodegenState`, `ConstructorLayout`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoFunctions` |
| `Gopurs.ListOps`<br>`src/Gopurs/ListOps.purs` | Emit | Specializes list construction, sorting, grouping and pipeline operations. | `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoTypes` |
| `Gopurs.ListProducerFusion`<br>`src/Gopurs/ListProducerFusion.purs` | Emit | Streams tail-recursive singly-linked `Cons`-accumulator producers directly into single-use read-only list consumers with int32 non-wraparound guards and pre-sized scratch buffers. | `GoAst`, `GoSymbol`, `TailReturnPass` |
| `Gopurs.LiteralExprs`<br>`src/Gopurs/LiteralExprs.purs` | Emit | Translates array and record literals with their conversions. | `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoTypes`, `Printer`, `RecordExprs` |
| `Gopurs.LocalWorkers`<br>`src/Gopurs/LocalWorkers.purs` | Emit | Emits local workers, parameters and signatures. | `AffineLoops`, `CallAnalysis`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoFunctions`, `GoSymbol`, `GoTypes`, `Int32Loops`, `LinearOrdMapLoops`, `SlabLoops` |
| `Gopurs.MapOps`<br>`src/Gopurs/MapOps.purs` | Emit | Specializes `Data.Map` and `Data.Set` lookups, updates, folds and batch array loops. | `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoSymbol`, `Printer` |
| `Gopurs.ModuleBindings`<br>`src/Gopurs/ModuleBindings.purs` | Emit | Emits module functions, signatures and tail-call groups, selecting typed native effect entries only for cached values. | `CallAnalysis`, `CodegenState`, `ControlExprs`, `EffectExprs`, `ExprAnalysis`, `ExprContext`, `FunctionFusion`, `GoAst`, `GoConversions`, `GoSymbol`, `GoTypes`, `ListFilter`, `MapOps`, `ModuleWorkers`, `MutualTailRec`, `NativeRecordArgs` |
| `Gopurs.ModuleDeclarations`<br>`src/Gopurs/ModuleDeclarations.purs` | Emit | Emits ADT structs and class-getter registration. | `CodegenState`, `GoAst`, `GoSymbol`, `GoTypes` |
| `Gopurs.ModuleWorkers`<br>`src/Gopurs/ModuleWorkers.purs` | Emit | Emits module workers and wrappers. | `AffineLoops`, `ArrayIndexedFold`, `ArrayProducerFold`, `ArraySnoc`, `BindingExprs`, `CallAnalysis`, `ControlExprs`, `CpsDefunc`, `EffectRefHoist`, `ExprAnalysis`, `ExprContext`, `FunctionFusion`, `GoAst`, `GoConversions`, `GoFunctions`, `GoSymbol`, `Int32Loops`, `Int32Recursion`, `LinearOrdMapLoops`, `ListFilter`, `MapOps`, `Printer`, `RecordAffineLoops`, `SlabLoops`, `StringOps`, `TailAddLoops` |
| `Gopurs.MultiReturn`<br>`src/Gopurs/MultiReturn.purs` | Emit | Flattens nested `TypeStructValue` return types on internal workers into Go multi-returns for SSA register promotion. | `GoAst`, `GoSymbol`, `Printer`, `TailReturnPass` |
| `Gopurs.MutualTailRec`<br>`src/Gopurs/MutualTailRec.purs` | Emit | Lowers mutually tail-recursive binding groups into flat state-machine loops. | `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoFunctions`, `GoSymbol`, `ModuleWorkers` |
| `Gopurs.NumericOps`<br>`src/Gopurs/NumericOps.purs` | Emit | Inlines canonical `Ord`, bitwise, math and numeric conversion operations. | `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.ObjectOps`<br>`src/Gopurs/ObjectOps.purs` | Emit | Specializes `Foreign.Object` construction, lookup, union, map, filter and fold operations. | `ArrayTraverseTotal`, `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.ObjectTraverse`<br>`src/Gopurs/ObjectTraverse.purs` | Emit | Emits Either traversal loops over objects. | `AdtExprs`, `CallAnalysis`, `CallArguments`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.OwnedListLoops`<br>`src/Gopurs/OwnedListLoops.purs` | Emit | Rewrites owned list reverse, LIFO/FIFO worklists, singleton map tx inits, dead foldl accumulators and loop-invariant ASCII checks. | `CodegenState`, `GoAst`, `GoSymbol`, `GoTypes`, `Printer` |
| `Gopurs.PrimitiveExprs`<br>`src/Gopurs/PrimitiveExprs.purs` | Emit | Translates primitives and their conversions, using native integer products where operand bounds prove exactness. | `Cache.LookupTable`, `CallAnalysis`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.Printer`<br>`src/Gopurs/Printer.purs` | Emit | Renders Go declarations as text. | `GoAst`, `GoCode`, `GoSymbol`, `Printer.Builder`, `TailReturnPass` |
| `Gopurs.Printer.Builder`<br>`src/Gopurs/Printer/Builder.purs` | Emit | Owns the private mutable buffer for one rendering operation. | — |
| `Gopurs.PrivateSTRegions`<br>`src/Gopurs/PrivateSTRegions.purs` | Emit | Proves private ST regions and emits native locals, arrays and loops. | `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `ImmediateFfiEffects` |
| `Gopurs.RecordAffineLoops`<br>`src/Gopurs/RecordAffineLoops.purs` | Emit | Collapses proved pure record recurrences while retaining unchanged fields. | `GoAst`, `GoFunctions` |
| `Gopurs.RecordConsumer`<br>`src/Gopurs/RecordConsumer.purs` | Emit | Proves and plans module-local unboxed record consumers without changing public ABI. | `AffineLoops`, `ArrayProducerFold`, `BindingExprs`, `CallAnalysis`, `CodePointFold`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoFunctions`, `GoSymbol`, `Printer`, `RecordAffineLoops`, `RecordShapeGuard` |
| `Gopurs.RecordExprs`<br>`src/Gopurs/RecordExprs.purs` | Emit | Translates records and selects their representations. | `CodegenState`, `GoAst`, `GoConversions`, `GoTypes` |
| `Gopurs.RecordOps`<br>`src/Gopurs/RecordOps.purs` | Emit | Specializes record merge, show and row operations on known layouts. | `CallAnalysis`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoTypes` |
| `Gopurs.RecordReadGroups`<br>`src/Gopurs/RecordReadGroups.purs` | Emit | Groups repeated scalar record projections under a single shape guard. | `GoAst`, `Printer`, `RecordShapeGuard` |
| `Gopurs.RecordShapeGuard`<br>`src/Gopurs/RecordShapeGuard.purs` | Emit | Registers canonical `*gopurs_runtime.RecordShape` guards for multi-field record layouts. | `CodegenState`, `GoAst`, `GoSymbol`, `Printer` |
| `Gopurs.STArrayLoops`<br>`src/Gopurs/STArrayLoops.purs` | Emit | Hoists loop-invariant `STArray` backing slices out of resize-free loops using module-level fixpoint analysis. | `GoAst`, `GoSymbol`, `SlabLoops` |
| `Gopurs.ScalarArrayFold`<br>`src/Gopurs/ScalarArrayFold.purs` | Emit | Emits read-only scalar array folds for canonical Int addition and string concatenation. | `ArrayIntrinsics.Source`, `CallAnalysis`, `CallArguments`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.ScalarEvolution`<br>`src/Gopurs/ScalarEvolution.purs` | Emit | Analyzes loop induction variables and affine recurrences for closed-form reduction. | `GoAst` |
| `Gopurs.SharedContainerLayout`<br>`src/Gopurs/SharedContainerLayout.purs` | Emit | Shares selected product/list payload layouts across higher-order boundaries. | `AdtMetadata`, `GoAst` |
| `Gopurs.SimdLoops`<br>`src/Gopurs/SimdLoops.purs` | Emit | Vectorizes canonical counted native-slice loops (DAXPY, 2D nearest-neighbor argmin, wrapping `int32` sum, add-const) into SIMD runtime kernels with exact scalar fallbacks. | `GoAst`, `GoSymbol`, `SlabLoops` |
| `Gopurs.SlabLoops`<br>`src/Gopurs/SlabLoops.purs` | Emit | Applies geometric struct and slice slab allocation across TCO loops, recursive SCCs and hoisted wrappers. | `GoAst`, `GoSymbol` |
| `Gopurs.SliceProducerFusion`<br>`src/Gopurs/SliceProducerFusion.purs` | Emit | Deforests append-only local slice producers, streams `Data.String.Common.split` loops, and promotes linear slice producers to stack-backed `___gopurs_into` buffers at non-escaping sites. | `GoAst`, `GoCode`, `GoSymbol` |
| `Gopurs.StateIdentityOps`<br>`src/Gopurs/StateIdentityOps.purs` | Emit | Specializes `StateT s Identity` (`State`) dictionaries and operations. | `CallAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.StringConcatFold`<br>`src/Gopurs/StringConcatFold.purs` | Emit | Fuses canonical string concatenation producers with closed code-point folds. | `ArrayIntrinsics.Source`, `ArrayProducerFold`, `ArrayTraverseTotal`, `CallAnalysis`, `CallArguments`, `CodePointFold`, `CodegenState`, `ExprContext`, `GoAst`, `GoConversions`, `ImmediateApplications.Scope` |
| `Gopurs.StringOps`<br>`src/Gopurs/StringOps.purs` | Emit | Specializes string length, indexOf, split, replace, case conversion, regex and char operations. | `CallAnalysis`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions` |
| `Gopurs.StringSplitFold`<br>`src/Gopurs/StringSplitFold.purs` | Emit | Fuses `Data.String.Common.split` with downstream code-point folds. | `ArrayProducerFold`, `ArrayTraverseFold`, `CallAnalysis`, `CallArguments`, `CodePointFold`, `CodegenState`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `ImmediateApplications.Scope` |
| `Gopurs.TailAddLoops`<br>`src/Gopurs/TailAddLoops.purs` | Emit | Turns right-hand Int-add recursion into an ordered accumulator loop. | `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoFunctions`, `GoSymbol` |
| `Gopurs.TailRecEffect`<br>`src/Gopurs/TailRecEffect.purs` | Emit | Emits sequential tail-recursive effect loops for the standard instances. | `AdtExprs`, `CallAnalysis`, `CallArguments`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `TailRecEffectStep` |
| `Gopurs.TailRecEffectStep`<br>`src/Gopurs/TailRecEffectStep.purs` | Emit | Recognizes canonical Step action paths and emits native loop state transitions. | `CallAnalysis`, `ControlExprs`, `DirectEffects`, `ExprAnalysis`, `ExprContext`, `FoldableOps`, `GoAst`, `GoConversions`, `GoTypes`, `ImmediateEffectBranches`, `ImmediateFfiEffects`, `IndexedAddLanes` |
| `Gopurs.TailRecPure`<br>`src/Gopurs/TailRecPure.purs` | Emit | Lowers `tailRecM` for pure monads (`Either`, `Maybe`, `Identity`) into native loops. | `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoTypes` |
| `Gopurs.TailReturnPass`<br>`src/Gopurs/TailReturnPass.purs` | Emit | Eliminates redundant tail-position branch/loop result temporaries in Go function bodies. | `GoAst`, `GoSymbol` |
| `Gopurs.TypedExprs`<br>`src/Gopurs/TypedExprs.purs` | Emit | Propagates type annotations and constructs class dictionaries. | `CallAnalysis`, `ExprAnalysis`, `ExprContext`, `GoAst`, `GoConversions`, `GoTypes` |
| `Gopurs.ValueArrayLoops`<br>`src/Gopurs/ValueArrayLoops.purs` | Emit | Eliminates caller-side `[]int64` and scalar-record `[]GRec` array copy unboxing when a same-module callee only consumes the array via read-only `range` traversal. | `GoAst`, `GoSymbol`, `Printer` |

## Cache — protocol and reuse

| Module and source | Phase | Responsibility | Direct dependencies |
| --- | --- | --- | --- |
| `Gopurs.BuildCache`<br>`src/Gopurs/BuildCache.purs` | Cache | Defines the versioned storage protocol and JSON exchanges. | — |
| `Gopurs.Cache.BindingCapsule`<br>`src/Gopurs/Cache/BindingCapsule.purs` | Cache | Encodes and selects binding capsules. | `Cache.Wire` |
| `Gopurs.Cache.HeaderPreload`<br>`src/Gopurs/Cache/HeaderPreload.purs` | Cache | Preloads and decodes cache headers. | `Cache.Wire`, `Driver.Cache`, `Host.Metrics`, `Preparation` |
| `Gopurs.Cache.LookupTable`<br>`src/Gopurs/Cache/LookupTable.purs` | Cache | Represents proven, complete cache lookups. | `Cache.Wire` |
| `Gopurs.Cache.Modules`<br>`src/Gopurs/Cache/Modules.purs` | Cache | Manages prepared, PBO and emission keys and per-module reuse. | `BuildCache`, `Cache.BindingCapsule`, `Cache.HeaderPreload`, `Cache.LookupTable`, `Cache.Wire`, `ClosedIndexedFolds`, `CodeGen`, `CodePointFold`, `CodegenState`, `Driver.Cache`, `Driver.Output`, `Driver.Prepare`, `ExprContext`, `GoAst`, `GoSymbol`, `Host.Metrics`, `Preparation` |
| `Gopurs.Cache.TypeMemo`<br>`src/Gopurs/Cache/TypeMemo.purs` | Cache | Memoizes immutable types by canonical index. | — |
| `Gopurs.Cache.Wire`<br>`src/Gopurs/Cache/Wire.purs` | Cache | Provides portable codecs and shared tables. | `Cache.TypeMemo`, `GoAst`, `GoSymbol` |
| `Gopurs.Driver.Cache`<br>`src/Gopurs/Driver/Cache.purs` | Cache | Owns the storage session, staging and FFI recipe. | `BuildCache`, `Driver.Config`, `Host.Metrics` |

## Host — compiler services

| Module and source | Phase | Responsibility | Direct dependencies |
| --- | --- | --- | --- |
| `Gopurs.Host.Diagnostics`<br>`src/Gopurs/Host/Diagnostics.purs` | Host | Writes diagnostics and marks them as non-replayable. | — |
| `Gopurs.Host.Metrics`<br>`src/Gopurs/Host/Metrics.purs` | Host | Measures phases and accumulates emission timings. | — |
| `Gopurs.Host.Resident`<br>`src/Gopurs/Host/Resident.purs` | Host | Runs a file-triggered resident compiler session. | `Driver`, `Driver.Config`, `Driver.Prepare` |
| `Gopurs.Host.Snapshot`<br>`src/Gopurs/Host/Snapshot.purs` | Host | Copies and re-executes the compiler from private storage. | — |
| `Gopurs.Host.Watch`<br>`src/Gopurs/Host/Watch.purs` | Host | Blocks in foreground until a watched source file changes or SIGINT/SIGTERM arrives. | — |

## Runtime — embedded source

| Module and source | Phase | Responsibility | Direct dependencies |
| --- | --- | --- | --- |
| `Gopurs.Runtime.Simd`<br>`src/Gopurs/Runtime/Simd.purs` | Runtime | Exposes embedded Go SIMD/assembly and generic fallback runtime source files. | — |
| `Gopurs.Runtime.Source`<br>`src/Gopurs/Runtime/Source.purs` | Runtime | Exposes embedded Go runtime source and compiler version. | — |

## Entry point

| Module and source | Phase | Responsibility | Direct dependencies |
| --- | --- | --- | --- |
| `Main`<br>`src/Main.purs` | Entry | Enters the CLI: `--help`, `--version`, `init`, native defaults, snapshot, watch/compile dispatch, and exit status. | `Driver`, `Driver.Config`, `Frontend.MuHost`, `Frontend.Watch`, `Host.Resident`, `Host.Snapshot`, `Runtime.Source` |

## Shared boundaries

The present imports include deliberate sharing across conceptual phases:
`Driver.Prepare` and rewrite passes use metadata types from `CodegenState`;
`Cache.Modules` calls `Driver.Output`; `Monomorphization` consults record-reader
proofs from `NativeRecordArgs`. `Host.Resident` is a service entry point and
depends on the driver. The table records these actual relationships.

Update a module row when its declaration, path or imports change. Add or
remove rows with the corresponding source changes, then run the documentation
checker. Foreign companions and dynamically loaded resources are not
PureScript import edges; consult the [FFI contracts](runtime-ffi-contracts.md)
and [development guide](../development.md) before removing them.
