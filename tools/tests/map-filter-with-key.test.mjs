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
