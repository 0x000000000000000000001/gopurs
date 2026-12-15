import assert from "node:assert/strict";
import test from "node:test";
import { monadIdentity } from "../../../output/Data.Identity/index.js";
import { Cons, Nil } from "../../../output/Data.List.Types/index.js";
import * as Map from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { Left, Right } from "../../../output/Data.Either/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import { unfoldableArray } from "../../../output/Data.Unfoldable/index.js";
import * as Aff from "../../../output/Effect.Aff/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as PBO from "../../../output/PureScript.Backend.Optimizer.Monomorphize/index.js";
import { buildGlobalTypes } from "../../../output/Gopurs.Metadata.GlobalTypes/index.js";
import {
  decoderReaderBarriers,
  isEligibleInModule,
  moduleExportedBarriers,
  monomorphizeModules,
  monomorphizeModulesWith,
  monomorphizeModulesWithDispatch,
} from "../../../output/Gopurs.Codegen.Monomorphization/index.js";
import * as DataSet from "../../../output/Data.Set/index.js";
import { runPreparationJobs } from "../../../output/Gopurs.Driver.Preparation/index.js";

const mapOf = (entries) => entries.reduce((map, [key, value]) => Map.insert(ordString)(key)(value)(map), Map.empty);
const keys = (map) => Map.toUnfoldable(unfoldableArray)(map).map((pair) => pair.value0);
const list = (values) => values.reduceRight((tail, value) => new Cons(value, tail), Nil.value);
const array = (values) => (values instanceof Cons ? [values.value0, ...array(values.value1)] : []);
const int = C.Int.value,
  variable = new C.TypeVar("a");
const mono = new C.Func([int], int),
  poly = new C.ForAll(["a"], new C.Func([variable], variable));
const ann = (type) => ({
  span: C.emptySpan,
  meta: Nothing.value,
  sourceUsage: Nothing.value,
  type: type === null ? Nothing.value : new Just(type),
});
const ref = (owner, name, type = poly) =>
  new C.ExprVar(ann(type), new C.Qualified(owner === null ? Nothing.value : new Just(owner), name));
const literal = (n) => new C.ExprLit(ann(int), new C.LitInt(n));
const app = (fn, value, type = int) => new C.ExprApp(ann(type), fn, value);
const lambda = (name, body, type = poly) => new C.ExprAbs(ann(type), name, body);
const binding = (name, type, body) => new C.Binding(ann(type), name, body);
const nonrec = (name, type, body) => new C.NonRec(binding(name, type, body));
const moduleOf = (name, decls, foreign = []) => ({
  name,
  path: `${name}.purs`,
  span: C.emptySpan,
  imports: [],
  comments: [],
  decls,
  exports: decls.flatMap((group) =>
    group instanceof C.NonRec ? [group.value0.value1] : group.value0.map((b) => b.value1),
  ),
  reExports: Map.empty,
  dataDecls: [],
  classDecls: [],
  foreign: mapOf(foreign),
});
const identity = () => nonrec("identity", poly, lambda("value", ref(null, "value", variable)));
const program = () => [
  moduleOf("Generic", [identity()]),
  moduleOf("Wrapper", [
    nonrec("wrap", mono, lambda("value", app(ref("Generic", "identity"), ref(null, "value", int)), mono)),
  ]),
  moduleOf("Caller", [nonrec("answer", int, app(ref("Wrapper", "wrap", mono), literal(42)))]),
];
const declarations = (modules) =>
  modules.flatMap((mod) =>
    mod.decls.flatMap((group) =>
      (group instanceof C.NonRec ? [group.value0] : group.value0).map((b) => `${mod.name}.${b.value1}`),
    ),
  );
const specialized = (modules, name) => declarations(modules).filter((value) => value.startsWith(name + "__"));
const facts = (value) =>
  value && typeof value === "object"
    ? [...(Object.hasOwn(value, "sourceUsage") ? [value.sourceUsage] : []), ...Object.values(value).flatMap(facts)]
    : [];
function run(modules, types = buildGlobalTypes(modules), collector = PBO.transitiveCollect) {
  const before = JSON.stringify(modules);
  const result = array(monomorphizeModulesWith(monadIdentity)(collector)(types)(list(modules)));
  assert.equal(JSON.stringify(modules), before, "source modules remain immutable");
  assert.deepEqual(
    result.map((mod) => mod.name),
    modules.map((mod) => mod.name),
    "caller-supplied module order is preserved",
  );
  return result;
}
const runAff = (aff) =>
  new Promise((resolve, reject) =>
    Aff.runAff((result) => () => (result instanceof Left ? reject(result.value0) : resolve(result.value0)))(aff)(),
  );

test("source usage identities are invalidated before collection even when no specialization survives", () => {
  const original = program().slice(0, 1);
  const body = original[0].decls[0].value0.value2;
  const source = { moduleName: "Generic", bindingId: 4 };
  body.value0.sourceUsage = new Just({
    bindingUsage: new Just({ binding: source, maxUses: new Just(1), hasEscapingUseContext: new Just(false) }),
    variableUse: Nothing.value,
  });
  body.value2.value0.sourceUsage = new Just({
    bindingUsage: Nothing.value,
    variableUse: new Just({ binding: source, lastLocalUse: new Just(true) }),
  });
  let calls = 0;
  const result = run(original, Map.empty, (ast) => (raw) => {
    calls++;
    assert.ok(facts(ast).every((value) => value instanceof Nothing));
    assert.deepEqual(Map.lookup(ordString)("Generic.identity")(ast).value0.value0, original[0].decls[0].value0.value0);
    assert.deepEqual(keys(raw), []);
    return Map.empty;
  });
  assert.equal(calls, 1);
  assert.ok(facts(result).every((value) => value instanceof Nothing));
  assert.ok(facts(original).some((value) => value instanceof Just));
  assert.deepEqual(result[0].decls[0].value0.value2.value0.type, new Just(poly));
});

test("monomorphic definitions stay visible during transitive collection but do not receive clones", () => {
  const modules = program();
  let observed = false;
  const result = run(modules, buildGlobalTypes(modules), (ast) => (raw) => {
    observed = true;
    assert.ok(keys(ast).includes("Wrapper.wrap"));
    assert.ok(keys(raw).includes("Wrapper.wrap"));
    const transitive = PBO.transitiveCollect(ast)(raw);
    assert.ok(keys(transitive).includes("Generic.identity"));
    return transitive;
  });
  assert.equal(observed, true);
  assert.ok(specialized(result, "Generic.identity").length > 0);
  assert.deepEqual(specialized(result, "Wrapper.wrap"), []);
  const wrapper = result.find((mod) => mod.name === "Wrapper").decls[0].value0;
  assert.equal(wrapper.value1, "wrap");
  assert.deepEqual(wrapper.value0.type, new Just(mono), "the original wrapper ABI is retained");
});

test("post-collection admission uses original global types, including explicit Any and opaque runtime names", () => {
  const modules = program();
  const admitted = [
    poly,
    new C.Array(variable),
    new C.Record(new C.Row([], new Just(new C.TypeVar("r")))),
    new C.ConstrainedType([new Tuple(["Example", "Class"], [variable])], mono),
    new C.ADT("Example.Box", ["Example", "Box"], [variable]),
  ];
  const rejected = [
    C.Any.value,
    mono,
    new C.ForAll(["unused"], mono),
    new C.TypeVar("Opaque"),
    new C.TypeVar("gopurs_runtime.Value"),
  ];
  for (const type of [...admitted, ...rejected]) {
    let collected = false;
    const result = run(modules, mapOf([["Generic.identity", type]]), (ast) => (raw) => {
      collected = true;
      assert.ok(keys(raw).includes("Generic.identity"));
      return PBO.transitiveCollect(ast)(raw);
    });
    assert.equal(collected, true);
    assert.equal(specialized(result, "Generic.identity").length > 0, admitted.includes(type));
  }
  assert.deepEqual(
    specialized(run(modules, Map.empty), "Generic.identity"),
    [],
    "a missing source type never justifies cloning",
  );
});

test("the negate intrinsic is the exact early AST barrier while other same-named globals remain available", () => {
  const negate = () => nonrec("negate", poly, lambda("value", ref(null, "value", variable)));
  const modules = [
    moduleOf("Data.Ring", [negate()]),
    moduleOf("Other", [negate()]),
    moduleOf("Caller", [
      nonrec("ring", int, app(ref("Data.Ring", "negate"), literal(1))),
      nonrec("other", int, app(ref("Other", "negate"), literal(1))),
    ]),
  ];
  const result = run(modules, buildGlobalTypes(modules), (ast) => (raw) => {
    assert.equal(keys(ast).includes("Data.Ring.negate"), false);
    assert.ok(keys(ast).includes("Other.negate"));
    assert.ok(keys(raw).includes("Data.Ring.negate"), "its typed calls are still collected");
    return PBO.transitiveCollect(ast)(raw);
  });
  assert.deepEqual(specialized(result, "Data.Ring.negate"), []);
  assert.ok(specialized(result, "Other.negate").length > 0);
});

test("foreign wrappers and row-only readers retain their bodies for collection and share their original workers", () => {
  const row = new C.Record(new C.Row([new Tuple("id", int)], new Just(new C.TypeVar("r"))));
  const readerType = new C.ForAll(["r"], new C.Func([row], int));
  const concrete = new C.Record(new C.Row([new Tuple("id", int)], Nothing.value));
  const modules = [
    moduleOf(
      "Foreign",
      [
        nonrec("forward", poly, lambda("value", app(ref("Foreign", "ffi"), ref(null, "value", variable), variable))),
        nonrec(
          "read",
          readerType,
          lambda("row", new C.ExprAccessor(ann(int), ref(null, "row", row), "id"), readerType),
        ),
      ],
      [["ffi", new Just(poly)]],
    ),
    moduleOf("Caller", [
      nonrec("ffi", int, app(ref("Foreign", "forward"), literal(7))),
      nonrec(
        "row",
        int,
        app(
          ref("Foreign", "read", readerType),
          new C.ExprLit(ann(concrete), new C.LitRecord([new C.Prop("id", literal(8))])),
        ),
      ),
    ]),
  ];
  const result = run(modules, buildGlobalTypes(modules), (ast) => (raw) => {
    assert.ok(keys(ast).includes("Foreign.forward"));
    assert.ok(keys(ast).includes("Foreign.read"));
    assert.equal(keys(ast).includes("Foreign.ffi"), false);
    for (const name of ["Foreign.forward", "Foreign.read", "Foreign.ffi"]) assert.ok(keys(raw).includes(name), name);
    return PBO.transitiveCollect(ast)(raw);
  });
  for (const name of ["Foreign.forward", "Foreign.read", "Foreign.ffi"])
    assert.deepEqual(specialized(result, name), []);
});

test("canonical JSON reader wrappers retain dictionary operands without blocking their callees or other readers", () => {
  const owner = "Data.Argonaut.Decode.Combinators";
  const readers = ["getField", "getFieldOptional", "getFieldOptional'"];
  const definitions = (names) =>
    names.map((name) =>
      nonrec(name, poly, lambda("value", app(ref("Generic", "identity"), ref(null, "value", variable), variable))),
    );
  const calls = [...readers.map((name) => [owner, name]), [owner, "otherReader"], ["Other", "getField"]];
  const modules = [
    moduleOf("Generic", [identity()]),
    moduleOf(owner, definitions([...readers, "otherReader"])),
    moduleOf("Other", definitions(["getField"])),
    moduleOf(
      "Caller",
      calls.map(([mod, name], index) => nonrec("answer" + index, int, app(ref(mod, name), literal(index)))),
    ),
  ];
  const result = run(modules, buildGlobalTypes(modules), (ast) => (raw) => {
    for (const name of readers) {
      assert.ok(keys(ast).includes(owner + "." + name), "retain the real wrapper body for PBO");
      assert.ok(keys(raw).includes(owner + "." + name), "collect its dictionary instantiations before filtering");
    }
    return PBO.transitiveCollect(ast)(raw);
  });
  for (const name of readers) assert.deepEqual(specialized(result, owner + "." + name), []);
  for (const name of ["Generic.identity", owner + ".otherReader", "Other.getField"]) {
    assert.ok(specialized(result, name).length > 0, name + " remains eligible");
  }
});

test("recursive groups are indexed and rewritten without reordering modules", () => {
  const modules = program();
  modules[0].decls = [new C.Rec([modules[0].decls[0].value0])];
  const ordered = [modules[2], modules[0], modules[1]];
  const result = run(ordered, buildGlobalTypes(ordered), (ast) => (raw) => {
    assert.ok(keys(ast).includes("Generic.identity"));
    return PBO.transitiveCollect(ast)(raw);
  });
  assert.ok(specialized(result, "Generic.identity").length > 0);
});

test("the global AST index remains compatible with generic maps across groups and key orderings", () => {
  const modules = ["Z.Shared", "A.Shared", "A", "M.é", "M.𐐀", "M.\uff23"].map((name, i) =>
    moduleOf(name, [
      nonrec("same", int, literal(i)),
      new C.Rec([binding("rec", int, literal(i + 10)), binding("same", int, literal(i + 20))]),
      nonrec("samePrefix", int, literal(i + 30)),
    ]),
  );
  const entries = modules.flatMap((mod) =>
    mod.decls.flatMap((group) =>
      (group instanceof C.NonRec ? [group.value0] : group.value0).map((b) => [`${mod.name}.${b.value1}`, b]),
    ),
  );
  const reference = mapOf(entries);
  let collected = false;
  run(modules, Map.empty, (ast) => (_raw) => {
    collected = true;
    assert.deepEqual(Map.toUnfoldable(unfoldableArray)(ast), Map.toUnfoldable(unfoldableArray)(reference));
    for (const [key] of entries)
      assert.deepEqual(Map.lookup(ordString)(key)(ast), Map.lookup(ordString)(key)(reference));
    assert.deepEqual(
      Map.filterKeys(ordString)((key) => key.startsWith("A"))(ast),
      Map.filterKeys(ordString)((key) => key.startsWith("A"))(reference),
    );
    assert.deepEqual(
      Map.filter(ordString)((b) => b.value1 === "same")(ast),
      Map.filter(ordString)((b) => b.value1 === "same")(reference),
    );
    return Map.empty;
  });
  assert.equal(collected, true);
});

test("pure and Aff preparation produce identical specialized modules at every supported job bound", async () => {
  const modules = program(),
    types = buildGlobalTypes(modules),
    input = list(modules);
  const expected = array(monomorphizeModules(types)(input));
  for (const jobs of [-1, 0, 1, 3, 8, 99]) {
    const collect = (ast) => (raw) => PBO.transitiveCollectWith(Aff.monadRecAff)(runPreparationJobs(jobs))(ast)(raw);
    const result = await runAff(monomorphizeModulesWith(Aff.monadAff)(collect)(types)(input));
    assert.deepEqual(array(result), expected, `jobs=${jobs}`);
  }
});

test("dispatch preparation matches the sequential rewrite with reversed per-module execution", async () => {
  const modules = program(),
    types = buildGlobalTypes(modules),
    input = list(modules);
  const expected = array(monomorphizeModules(types)(input));
  // The dispatcher evaluates tasks last-first but stores every result at its
  // input index: scheduling order must not leak into the produced modules.
  const dispatch = (tasks) =>
    Aff.makeAff((done) => () => {
      const results = [];
      for (let index = tasks.length - 1; index >= 0; index -= 1) results[index] = tasks[index](undefined);
      done(new Right(results))();
      return Aff.nonCanceler;
    });
  const collect = (ast) => (raw) => PBO.transitiveCollectWith(Aff.monadRecAff)(runPreparationJobs(2))(ast)(raw);
  const result = await runAff(monomorphizeModulesWithDispatch(Aff.monadAff)(collect)(dispatch)(types)(input));
  assert.deepEqual(array(result), expected);
  assert.deepEqual(
    array(result).map((mod) => mod.name),
    modules.map((mod) => mod.name),
    "module order is preserved",
  );
});

test("dispatch actions are deferred and re-running the same Aff recomputes every module", async () => {
  const modules = program(),
    types = buildGlobalTypes(modules),
    input = list(modules);
  let dispatchCalls = 0,
    evaluations = 0;
  const dispatch = (tasks) => {
    dispatchCalls += 1;
    return Aff.makeAff((done) => () => {
      evaluations += 1;
      done(new Right(tasks.map((task) => task(undefined))))();
      return Aff.nonCanceler;
    });
  };
  const collect = (ast) => (raw) => PBO.transitiveCollectWith(Aff.monadRecAff)(runPreparationJobs(1))(ast)(raw);
  const aff = monomorphizeModulesWithDispatch(Aff.monadAff)(collect)(dispatch)(types)(input);
  assert.equal(dispatchCalls, 0, "constructing the action must not dispatch");
  assert.equal(evaluations, 0, "constructing the action must not evaluate a module");
  const first = await runAff(aff);
  assert.equal(dispatchCalls, 1, "the dispatch runs once with the action");
  assert.equal(evaluations, 1, "every module is evaluated on the first run");
  const second = await runAff(aff);
  assert.equal(dispatchCalls, 2, "re-running the action recomputes the rewrite");
  assert.equal(evaluations, 2, "no result is cached across runs");
  assert.deepEqual(array(first), array(second));
});

test("dispatch failures surface when the action runs, not when it is built", async () => {
  const modules = program(),
    types = buildGlobalTypes(modules),
    input = list(modules);
  const failure = new Error("dispatch failure");
  const dispatch = () => Aff.throwError(Aff.monadThrowAff)(failure);
  const collect = (ast) => (raw) => PBO.transitiveCollectWith(Aff.monadRecAff)(runPreparationJobs(1))(ast)(raw);
  let aff = null;
  assert.doesNotThrow(() => {
    aff = monomorphizeModulesWithDispatch(Aff.monadAff)(collect)(dispatch)(types)(input);
  });
  assert.ok(aff, "the action is built without running the dispatch");
  await assert.rejects(runAff(aff), (error) => error === failure);
});

test("preparation dispatches the final rewrite through runPreparationJobs at every job bound", async () => {
  const modules = program(),
    types = buildGlobalTypes(modules),
    input = list(modules);
  const expected = array(monomorphizeModules(types)(input));
  for (const jobs of [-1, 0, 1, 3, 8, 99]) {
    const collect = (ast) => (raw) => PBO.transitiveCollectWith(Aff.monadRecAff)(runPreparationJobs(jobs))(ast)(raw);
    const result = await runAff(
      monomorphizeModulesWithDispatch(Aff.monadAff)(collect)(runPreparationJobs(jobs))(types)(input),
    );
    assert.deepEqual(array(result), expected, `jobs=${jobs}`);
  }
});

test("pure class-method dictionary accessors are barrier-protected while non-trivial methods still specialize", () => {
  const dictRow = new C.Record(new C.Row([new Tuple("m", new C.Func([variable], variable))], Nothing.value));
  const accessorType = new C.ForAll(["a"], new C.Func([dictRow], new C.Func([variable], variable)));
  const dictParam = ref(null, "dict", dictRow);
  const plainAccessor = nonrec(
    "method",
    accessorType,
    lambda("dict", new C.ExprAccessor(ann(new C.Func([variable], variable)), dictParam, "m"), accessorType),
  );
  const nonTrivial = nonrec(
    "applyTwice",
    accessorType,
    lambda(
      "dict",
      lambda(
        "x",
        app(
          new C.ExprAccessor(ann(new C.Func([variable], variable)), dictParam, "m"),
          ref(null, "x", variable),
          variable,
        ),
      ),
      accessorType,
    ),
  );
  const concreteDict = new C.ExprLit(
    ann(new C.Record(new C.Row([new Tuple("m", mono)], Nothing.value))),
    new C.LitRecord([new C.Prop("m", lambda("y", ref(null, "y", int), mono))]),
  );
  const modules = [
    moduleOf("ClassMod", [plainAccessor, nonTrivial]),
    moduleOf("Caller", [
      nonrec(
        "useAccessor",
        int,
        app(app(ref("ClassMod", "method", accessorType), concreteDict, mono), literal(1), int),
      ),
      nonrec(
        "useNonTrivial",
        int,
        app(app(ref("ClassMod", "applyTwice", accessorType), concreteDict, mono), literal(2), int),
      ),
    ]),
  ];
  const result = run(modules, buildGlobalTypes(modules), (ast) => (raw) => {
    assert.ok(keys(ast).includes("ClassMod.method"), "accessor body stays visible for transitive collection");
    assert.ok(keys(ast).includes("ClassMod.applyTwice"), "multi-arg / non-accessor helper remains eligible");
    return PBO.transitiveCollect(ast)(raw);
  });
  assert.deepEqual(specialized(result, "ClassMod.method"), [], "pure 1-arg dict accessor must not be monomorphized");
  assert.ok(specialized(result, "ClassMod.applyTwice").length > 0);
});

test("typeclass dict factories and Generic-constrained wrappers are barrier-protected while ordinary constrained helpers specialize", () => {
  const clsAdt = new C.ADT("DictMod.Codec", ["DictMod", "Codec"], [variable]);
  const clsInt = new C.ADT("DictMod.Codec", ["DictMod", "Codec"], [int]);
  const dictCtorAnn = {
    span: C.emptySpan,
    meta: new Just(C.IsTypeClassConstructor.value),
    type: new Just(
      new C.Func(
        [new C.Record(new C.Row([new Tuple("decode", new C.Func([variable], variable))], Nothing.value))],
        clsAdt,
      ),
    ),
    sourceUsage: Nothing.value,
  };
  const factoryType = new C.ForAll(["a"], new C.ConstrainedType([new Tuple(["DictMod", "Codec"], [variable])], clsAdt));
  const factoryBody = lambda(
    "d",
    app(
      new C.ExprVar(dictCtorAnn, new C.Qualified(new Just("DictMod"), "Codec$Dict")),
      new C.ExprLit(
        ann(new C.Record(new C.Row([new Tuple("decode", new C.Func([variable], variable))], Nothing.value))),
        new C.LitRecord([
          new C.Prop("decode", lambda("x", ref(null, "x", variable), new C.Func([variable], variable))),
        ]),
      ),
      clsAdt,
    ),
    factoryType,
  );
  const genericFnType = new C.ForAll(
    ["a", "rep"],
    new C.ConstrainedType(
      [new Tuple(["Data", "Generic", "Rep", "Generic"], [variable, new C.TypeVar("rep")])],
      new C.Func([variable], variable),
    ),
  );
  const genericFn = nonrec(
    "genericHelper",
    genericFnType,
    lambda("gdict", lambda("x", ref(null, "x", variable), new C.Func([variable], variable)), genericFnType),
  );
  const ordinaryConstrainedType = new C.ForAll(
    ["a"],
    new C.ConstrainedType([new Tuple(["DictMod", "Codec"], [variable])], new C.Func([variable], variable)),
  );
  const ordinaryConstrained = nonrec(
    "decodeValue",
    ordinaryConstrainedType,
    lambda("d", lambda("x", ref(null, "x", variable), new C.Func([variable], variable)), ordinaryConstrainedType),
  );
  const concreteDict = new C.ExprLit(
    ann(clsInt),
    new C.LitRecord([new C.Prop("decode", lambda("y", ref(null, "y", int), mono))]),
  );
  const modules = [
    moduleOf("DictMod", [nonrec("inst_Codec_1", factoryType, factoryBody), genericFn, ordinaryConstrained]),
    moduleOf("Caller", [
      nonrec("useFactory", clsInt, app(ref("DictMod", "inst_Codec_1", factoryType), concreteDict, clsInt)),
      nonrec(
        "useGeneric",
        int,
        app(app(ref("DictMod", "genericHelper", genericFnType), concreteDict, mono), literal(1), int),
      ),
      nonrec(
        "useOrdinary",
        int,
        app(app(ref("DictMod", "decodeValue", ordinaryConstrainedType), concreteDict, mono), literal(2), int),
      ),
    ]),
  ];
  const result = run(modules, buildGlobalTypes(modules), (ast) => (raw) => PBO.transitiveCollect(ast)(raw));
  assert.deepEqual(
    specialized(result, "DictMod.inst_Codec_1"),
    [],
    "parameterized dict factory must not be monomorphized",
  );
  assert.deepEqual(
    specialized(result, "DictMod.genericHelper"),
    [],
    "Generic-constrained helper must not be monomorphized",
  );
  assert.ok(specialized(result, "DictMod.decodeValue").length > 0, "ordinary constrained helper must still specialize");
});

test("positive @inline default directives and module export directives are barrier-protected while @inline never stays eligible", () => {
  const inBarriers = (name) => DataSet.member(ordString)(name)(decoderReaderBarriers);
  for (const name of [
    "Control.Apply.applySecond",
    "Control.Apply.applyFirst",
    "Control.Bind.discard",
    "Control.Monad.State.Trans.evalStateT",
    "Record.get",
  ]) {
    assert.equal(inBarriers(name), true, `positive default directive ${name} must be in decoderReaderBarriers`);
  }
  for (const name of ["Data.Eq.eqArray", "Data.Show.showRecord"]) {
    assert.equal(inBarriers(name), false, `InlineNever directive ${name} must not enter default positive barriers`);
  }

  const inlineMod = {
    ...moduleOf("InlineMod", [
      nonrec("keepAlways", poly, lambda("x", ref(null, "x", variable))),
      nonrec("keepArity", poly, lambda("x", ref(null, "x", variable))),
      nonrec("allowNever", poly, lambda("x", ref(null, "x", variable))),
      nonrec("ordinaryPoly", poly, lambda("x", ref(null, "x", variable))),
    ]),
    comments: [
      new C.LineComment(" @inline export keepAlways always"),
      new C.LineComment(" @inline export keepArity arity=1"),
      new C.LineComment(" @inline export allowNever never"),
    ],
  };
  const caller = moduleOf("InlineCaller", [
    nonrec("c1", int, app(ref("InlineMod", "keepAlways"), literal(1))),
    nonrec("c2", int, app(ref("InlineMod", "keepArity"), literal(2))),
    nonrec("c3", int, app(ref("InlineMod", "allowNever"), literal(3))),
    nonrec("c4", int, app(ref("InlineMod", "ordinaryPoly"), literal(4))),
  ]);

  const exported = moduleExportedBarriers(inlineMod);
  assert.deepEqual(
    [...exported.inlineExports].sort(),
    ["InlineMod.keepAlways", "InlineMod.keepArity"],
    "moduleExportedBarriers must track positive @inline export directives only",
  );
  assert.equal(isEligibleInModule(inlineMod)("InlineMod.keepAlways"), false);
  assert.equal(isEligibleInModule(inlineMod)("InlineMod.keepArity"), false);
  assert.equal(isEligibleInModule(inlineMod)("InlineMod.allowNever"), true);
  assert.equal(isEligibleInModule(inlineMod)("InlineMod.ordinaryPoly"), true);

  const modules = [inlineMod, caller];
  const result = run(modules, buildGlobalTypes(modules), (ast) => (raw) => PBO.transitiveCollect(ast)(raw));
  assert.deepEqual(specialized(result, "InlineMod.keepAlways"), []);
  assert.deepEqual(specialized(result, "InlineMod.keepArity"), []);
  assert.ok(specialized(result, "InlineMod.allowNever").length > 0);
  assert.ok(specialized(result, "InlineMod.ordinaryPoly").length > 0);
});
