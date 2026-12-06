import assert from "node:assert/strict";
import test from "node:test";
import { empty as emptyMap } from "../../output/Data.Map/index.js";
import { Just, Nothing } from "../../output/Data.Maybe/index.js";
import { empty as emptySet } from "../../output/Data.Set/index.js";
import * as Ref from "../../output/Effect.Ref/index.js";
import { StmtEmpty } from "../../output/Gopurs.ExprContext/index.js";
import * as Go from "../../output/Gopurs.GoAst/index.js";
import { emit } from "../../output/Gopurs.MapOps/index.js";
import { printGoExpr } from "../../output/Gopurs.Printer/index.js";
import { TcoExpr } from "../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as C from "../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as S from "../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../harness/codegen-metadata.mjs";

const metadata = withReboxFields({
  elidedCtors: emptySet,
  ctorTypes: emptyMap,
  pointerAdtPaths: emptyMap,
  pointerAdtNodes: emptySet,
  pointerAdtLeaves: emptyMap,
  enumAdts: emptySet,
  enumCtors: emptySet,
  globalTypes: emptyMap,
  globalFunctions: emptyMap,
  classDeclsFields: emptyMap,
});

const makeContext = (modNameStr = "Data_Map_Internal") => ({
  metadata,
  codegenStateRef: Ref.new({ declarations: [], globalId: 0, reboxPairs: emptySet })(),
  depth: 0,
  modNameStr,
  recVars: [],
  moduleFunctions: emptyMap,
  bound: emptyMap,
  localOrdKinds: emptyMap,
  unusedModuleArgs: emptyMap,
  liftedLocals: emptyMap,
  tcoIdent: Nothing.value,
  loopCtx: [],
  options: { isTail: false, inEffectBlock: false },
  mbExpectedExprType: Nothing.value,
  mbExpectedGoType: Nothing.value,
});

const variable = (moduleName, name) =>
  new TcoExpr(null, new S.Var(new C.Qualified(moduleName ? new Just(moduleName) : Nothing.value, name)));

test("MapOps.emit rejects partial 2-argument Data.Map.Internal.filterWithKey calls", () => {
  const forbidden = () => {
    throw new Error("partial filterWithKey application must not be intercepted");
  };
  const fnQualified = variable("Data.Map.Internal", "filterWithKey");
  const fnLocal = variable(null, "filterWithKey");
  const ordDict = variable("Data.Ord", "ordString");
  const pred = variable("Probe", "predicate");
  const expr = new TcoExpr(null, new S.App(fnQualified, [ordDict, pred]));

  assert.deepEqual(emit(forbidden)(makeContext("Probe"))(0)(expr)(fnQualified)([ordDict, pred]), Nothing.value);
  assert.deepEqual(
    emit(forbidden)(makeContext("Data_Map_Internal"))(0)(expr)(fnLocal)([ordDict, pred]),
    Nothing.value,
  );
});

test("MapOps.emit optimizes saturated 3-argument Data.Map.Internal.filterWithKey calls", () => {
  const translate = () => (nextId) => (node) => ({
    stmts: StmtEmpty.value,
    expr: Go.rawGo(node.value1.value0.value1),
    exprType: Go.TypeValue.value,
    nextId: nextId + 1,
  });
  const fn = variable("Data.Map.Internal", "filterWithKey");
  const ordDict = variable("Data.Ord", "ordString");
  const pred = variable("Probe", "predicate");
  const mp = variable("Probe", "sampleMap");
  const expr = new TcoExpr(null, new S.App(fn, [ordDict, pred, mp]));

  const result = emit(translate)(makeContext("Probe"))(0)(expr)(fn)([ordDict, pred, mp]);
  assert.ok(result instanceof Just);
  assert.match(printGoExpr(result.value0.expr), /OrdMapFilterWithKey\(sampleMap,/);

  const specializedFn = variable("Data.Map.Internal", "filterWithKey__123");
  const specializedExpr = new TcoExpr(null, new S.App(specializedFn, [pred, mp]));
  const specialized = emit(translate)(makeContext("Probe"))(0)(specializedExpr)(specializedFn)([pred, mp]);
  assert.ok(specialized instanceof Just);
  assert.match(printGoExpr(specialized.value0.expr), /OrdMapFilterWithKey\(sampleMap,/);
});

test("MapOps.emit folds Data.Set.toList directly over OrdMap keys", () => {
  const unwrap = (node) => node.value1 instanceof S.Typed ? unwrap(node.value1.value1) : node.value1;
  const translate = () => (nextId) => (node) => {
    const syn = unwrap(node);
    const name = syn instanceof S.Var ? syn.value0.value1 : syn instanceof S.Local ? "acc" : "arg";
    return {
      stmts: StmtEmpty.value,
      expr: Go.rawGo(name),
      exprType: name === "seed" || name === "acc" ? Go.TypeInt64.value : Go.TypeValue.value,
      nextId: nextId + 1,
    };
  };
  const foldlFn = variable("Data.Foldable", "foldl");
  const listDict = variable("Data.List.Types", "foldableList");
  const setToList = variable("Data.Set", "toList");
  const intSetType = new C.ADT("Data.Set.Set", ["Data", "Set", "Set"], [C.Int.value]);
  const strSetType = new C.ADT("Data.Set.Set", ["Data", "Set", "Set"], [C.String.value]);
  const intSetArg = new TcoExpr(null, new S.Typed(intSetType, variable("Probe", "intSet")));
  const strSetArg = new TcoExpr(null, new S.Typed(strSetType, variable("Probe", "strSet")));
  const stepAbs = (ty) => new TcoExpr(null, new S.Typed(
    new C.Func([C.Int.value, ty], C.Int.value),
    new TcoExpr(null, new S.Abs([
      { value0: new Just("acc"), value1: 0 },
      { value0: new Just("x"), value1: 1 },
    ], new TcoExpr(null, new S.Local(new Just("acc"), 0)))),
  ));
  const intStep = stepAbs(C.Int.value);
  const strStep = stepAbs(C.String.value);
  const seed = variable("Probe", "seed");

  const toListInt = new TcoExpr(null, new S.App(setToList, [intSetArg]));
  const callInt = new TcoExpr(null, new S.App(foldlFn, [listDict, intStep, seed, toListInt]));
  const resInt = emit(translate)(makeContext("Probe"))(0)(callInt)(foldlFn)([listDict, intStep, seed, toListInt]);
  assert.ok(resInt instanceof Just);
  assert.match(printGoExpr(resInt.value0.expr), /OrdMapFoldlIntKeys/);

  const toListStr = new TcoExpr(null, new S.App(setToList, [strSetArg]));
  const callStr = new TcoExpr(null, new S.App(foldlFn, [listDict, strStep, seed, toListStr]));
  const resStr = emit(translate)(makeContext("Probe"))(0)(callStr)(foldlFn)([listDict, strStep, seed, toListStr]);
  assert.ok(resStr instanceof Just);
  assert.match(printGoExpr(resStr.value0.expr), /OrdMapFoldlKeysInt/);

  const otherToList = new TcoExpr(null, new S.App(variable("Other.Mod", "toList"), [intSetArg]));
  const callOther = new TcoExpr(null, new S.App(foldlFn, [listDict, intStep, seed, otherToList]));
  assert.deepEqual(
    emit(() => { throw new Error("unexpected"); })(makeContext("Probe"))(0)(callOther)(foldlFn)([listDict, intStep, seed, otherToList]),
    Nothing.value,
  );
});

test("MapOps.emit folds empty Set construction from array into OrdMapFrom*ArraySet and keeps batch tx otherwise", () => {
  const translate = () => (nextId) => (node) => {
    const inner = node.value1;
    const isArr = inner instanceof S.Var && inner.value0.value1 === "arr";
    return {
      stmts: StmtEmpty.value,
      expr: Go.rawGo(inner instanceof S.Var ? inner.value0.value1 : "val"),
      exprType: isArr ? new Go.TypeNativeArray(Go.TypeInt64.value) : Go.TypeValue.value,
      nextId: nextId + 1,
    };
  };
  const foldlArray = variable("Data.Foldable", "foldlArray");
  const emptySetVar = variable("Data.Set", "empty");
  const existingSetVar = variable("Probe", "existingSet");
  const arrVar = variable("Probe", "arr");
  const localVar = (name, lvl) => new TcoExpr(null, new S.Local(new Just(name), lvl));
  const abs2 = (body) => new TcoExpr(null, new S.Abs([
    { value0: new Just("m"), value1: 0 },
    { value0: new Just("x"), value1: 1 },
  ], body));

  // Inlined Data.Map.Internal.insertImpl (compareInt ordInt) x unit m
  const cmpIntOrd = new TcoExpr(null, new S.App(variable("Data.Map.Internal", "compareInt"), [
    variable("Data.Ord", "ordInt"),
  ]));
  const insertImplBody = new TcoExpr(null, new S.App(variable("Data.Map.Internal", "insertImpl"), [
    cmpIntOrd,
    localVar("x", 1),
    variable("Data.Unit", "unit"),
    localVar("m", 0),
  ]));
  const directStep = abs2(insertImplBody);
  const directCall = new TcoExpr(null, new S.App(foldlArray, [directStep, emptySetVar, arrVar]));
  const resDirect = emit(translate)(makeContext("Data_Set"))(0)(directCall)(foldlArray)([directStep, emptySetVar, arrVar]);
  assert.ok(resDirect instanceof Just);
  assert.match(printGoExpr(resDirect.value0.expr), /OrdMapFromIntArraySet\(arr\)/);

  // Direct Data.Set.insert ordInt x m into empty set
  const setInsertBody = new TcoExpr(null, new S.App(variable("Data.Set", "insert"), [
    variable("Data.Ord", "ordInt"),
    localVar("x", 1),
    localVar("m", 0),
  ]));
  const setStep = abs2(setInsertBody);
  const resSet = emit(translate)(makeContext("Probe"))(0)(directCall)(foldlArray)([setStep, emptySetVar, arrVar]);
  assert.ok(resSet instanceof Just);
  assert.match(printGoExpr(resSet.value0.expr), /OrdMapFromIntArraySet\(arr\)/);

  // Non-empty initial set must use OrdMapBeginInt batch transaction, not OrdMapFromIntArraySet
  const resNonEmpty = emit(translate)(makeContext("Probe"))(0)(directCall)(foldlArray)([setStep, existingSetVar, arrVar]);
  assert.ok(resNonEmpty instanceof Just);
  assert.match(printGoExpr(resNonEmpty.value0.expr), /OrdMapBeginInt/);
  assert.doesNotMatch(printGoExpr(resNonEmpty.value0.expr), /OrdMapFromIntArraySet/);
});
