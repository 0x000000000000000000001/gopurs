import assert from "node:assert/strict";
import test from "node:test";
import { empty as emptyMap } from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as EndoWorkers from "../../../output/Gopurs.Opt.Calls.EndoWorkers/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as SlabLoops from "../../../output/Gopurs.Opt.Linear.SlabLoops/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";

const e = (syn) => new NeutralExpr(syn);
const typed = (ty, x) => e(new S.Typed(ty, x));
const local = (name, lvl) => e(new S.Local(name ? new Just(name) : Nothing.value, lvl));
const mvar = (mod, name) => e(new S.Var(new C.Qualified(new Just(mod), name)));
const app = (fn, args) => e(new S.App(fn, args));
const abs = (params, body) => e(new S.Abs(params, body));
const letE = (name, lvl, rhs, body) => e(new S.Let(name ? new Just(name) : Nothing.value, lvl, rhs, body));
const listIntTy = new C.ADT("Data.List.Types.List", ["Data", "List", "Types", "List"], [C.Int.value]);
const endoFnTy = new C.Func([listIntTy], listIntTy);
const tupleQual = new C.Qualified(new Just("Data.Tuple"), "Tuple");
const consQual = new C.Qualified(new Just("Data.List.Types"), "Cons");
const nilCtor = e(
  new S.CtorSaturated(new C.Qualified(new Just("Data.List.Types"), "Nil"), C.SumType.value, "List", "Nil", []),
);
const tupleGet = (base, idx) =>
  e(new S.Accessor(base, new S.GetCtorField(tupleQual, C.ProductType.value, "Tuple", "Tuple", `value${idx}`, idx)));
const mkTuple = (v0, v1) =>
  e(
    new S.CtorSaturated(tupleQual, C.ProductType.value, "Tuple", "Tuple", [
      new Tuple("value0", v0),
      new Tuple("value1", v1),
    ]),
  );
const mkCons = (h, t) =>
  e(new S.CtorSaturated(consQual, C.SumType.value, "List", "Cons", [new Tuple("value0", h), new Tuple("value1", t)]));

function mkModule(bindings) {
  return {
    name: "EndoFixture",
    bindings,
    comments: [],
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    dataTypes: emptyMap,
    dataDecls: [],
    classDecls: [],
    foreign: emptyMap,
    implementations: emptyMap,
    directives: emptyMap,
  };
}

function bindingNames(mod) {
  return mod.bindings.flatMap((g) => g.bindings.map((b) => b.value0));
}

test("EndoWorkers promotes product-field Writer(Endo) with Let-bound composition lambdas and Safe.Coerce call sites", () => {
  const leafQual = new C.Qualified(new Just("EndoFixture"), "Leaf");
  const branchQual = new C.Qualified(new Just("EndoFixture"), "Branch");
  const treeTy = new C.ADT("EndoFixture.Tree", ["EndoFixture", "Tree"], []);
  const collectTy = new C.Func(
    [treeTy],
    new C.ADT("Data.Tuple.Tuple", ["Data", "Tuple", "Tuple"], [C.Any.value, endoFnTy]),
  );

  const leafBranch = mkTuple(
    mvar("Data.Unit", "unit"),
    typed(new C.TypeVar("a"), typed(endoFnTy, app(mvar("Data.List.Types", "Cons"), [e(new S.Lit(new C.LitInt(7)))]))),
  );
  const branchBody = letE(
    "r1",
    1,
    app(mvar("EndoFixture", "collect"), [local("t", 0)]),
    letE(
      "r2",
      2,
      app(mvar("EndoFixture", "collect"), [local("t", 0)]),
      letE(
        "v0",
        3,
        tupleGet(local("r2", 2), 0),
        letE(
          "comp",
          4,
          abs(
            [new Tuple(new Just("x"), 5)],
            app(tupleGet(local("r1", 1), 1), [app(tupleGet(local("r2", 2), 1), [local("x", 5)])]),
          ),
          mkTuple(
            local("v0", 3),
            typed(
              endoFnTy,
              abs(
                [new Tuple(new Just("y"), 6)],
                mkCons(e(new S.Lit(new C.LitInt(1))), app(local("comp", 4), [local("y", 6)])),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  const collectExpr = typed(
    collectTy,
    abs(
      [new Tuple(new Just("t"), 0)],
      e(
        new S.Branch(
          [
            new S.Pair(e(new S.PrimOp(new S.Op1(new S.OpIsTag(leafQual), local("t", 0)))), leafBranch),
            new S.Pair(e(new S.PrimOp(new S.Op1(new S.OpIsTag(branchQual), local("t", 0)))), branchBody),
          ],
          e(new S.Fail("Failed pattern match")),
        ),
      ),
    ),
  );

  const runExpr = abs(
    [new Tuple(new Just("t"), 0)],
    app(mvar("Safe.Coerce", "coerce"), [
      e(S.PrimUndefined.value),
      tupleGet(app(mvar("EndoFixture", "collect"), [local("t", 0)]), 1),
      nilCtor,
    ]),
  );

  const out = EndoWorkers.optimize(
    mkModule([
      { recursive: true, bindings: [new Tuple("collect", collectExpr)] },
      { recursive: false, bindings: [new Tuple("run", runExpr)] },
    ]),
  );
  const names = bindingNames(out);
  assert.ok(names.includes("collect"), "original collect must be preserved");
  assert.ok(
    names.some((n) => n.startsWith("collect__gopurs_endo_")),
    "must synthesize collect__gopurs_endo_* worker",
  );
});

test("EndoWorkers promotes direct Endo / DList functions with Let-bound recursive calls", () => {
  const treeTy = new C.ADT("EndoFixture.Tree", ["EndoFixture", "Tree"], []);
  const dlistTy = new C.Func([treeTy], endoFnTy);
  const leafQual = new C.Qualified(new Just("EndoFixture"), "Leaf");

  const branchBody = letE(
    "r1",
    1,
    app(mvar("EndoFixture", "flatten"), [local("t", 0)]),
    letE(
      "r2",
      2,
      app(mvar("EndoFixture", "flatten"), [local("t", 0)]),
      typed(
        endoFnTy,
        abs(
          [new Tuple(new Just("acc"), 3)],
          mkCons(e(new S.Lit(new C.LitInt(9))), app(local("r1", 1), [app(local("r2", 2), [local("acc", 3)])])),
        ),
      ),
    ),
  );

  const flattenExpr = typed(
    dlistTy,
    abs(
      [new Tuple(new Just("t"), 0)],
      e(
        new S.Branch(
          [
            new S.Pair(
              e(new S.PrimOp(new S.Op1(new S.OpIsTag(leafQual), local("t", 0)))),
              typed(endoFnTy, abs([new Tuple(new Just("acc"), 4)], local("acc", 4))),
            ),
          ],
          branchBody,
        ),
      ),
    ),
  );

  const runExpr = abs([new Tuple(new Just("t"), 0)], app(mvar("EndoFixture", "flatten"), [local("t", 0), nilCtor]));

  const out = EndoWorkers.optimize(
    mkModule([
      { recursive: true, bindings: [new Tuple("flatten", flattenExpr)] },
      { recursive: false, bindings: [new Tuple("run", runExpr)] },
    ]),
  );
  assert.ok(
    bindingNames(out).some((n) => n.startsWith("flatten__gopurs_endo_")),
    "must promote direct DList/Endo worker",
  );
});

test("EndoWorkers rejects non-linear recursive use, live non-projected fields, and Effect bodies", () => {
  const treeTy = new C.ADT("EndoFixture.Tree", ["EndoFixture", "Tree"], []);
  const collectTy = new C.Func(
    [treeTy],
    new C.ADT("Data.Tuple.Tuple", ["Data", "Tuple", "Tuple"], [C.Int.value, endoFnTy]),
  );
  const leafQual = new C.Qualified(new Just("EndoFixture"), "Leaf");
  const runExpr = (fnName) =>
    abs([new Tuple(new Just("t"), 0)], app(tupleGet(app(mvar("EndoFixture", fnName), [local("t", 0)]), 1), [nilCtor]));

  // 1. Non-linear use: r1.V1 called TWICE (must NOT duplicate recursive work!)
  const nonLinearBody = letE(
    "r1",
    1,
    app(mvar("EndoFixture", "dup"), [local("t", 0)]),
    mkTuple(
      e(new S.Lit(new C.LitInt(0))),
      typed(
        endoFnTy,
        abs(
          [new Tuple(new Just("x"), 2)],
          app(tupleGet(local("r1", 1), 1), [app(tupleGet(local("r1", 1), 1), [local("x", 2)])]),
        ),
      ),
    ),
  );
  const dupExpr = typed(
    collectTy,
    abs(
      [new Tuple(new Just("t"), 0)],
      e(
        new S.Branch(
          [
            new S.Pair(
              e(new S.PrimOp(new S.Op1(new S.OpIsTag(leafQual), local("t", 0)))),
              mkTuple(
                e(new S.Lit(new C.LitInt(0))),
                typed(endoFnTy, abs([new Tuple(new Just("x"), 3)], local("x", 3))),
              ),
            ),
          ],
          nonLinearBody,
        ),
      ),
    ),
  );
  const outDup = EndoWorkers.optimize(
    mkModule([
      { recursive: true, bindings: [new Tuple("dup", dupExpr)] },
      { recursive: false, bindings: [new Tuple("run", runExpr("dup"))] },
    ]),
  );
  assert.ok(!bindingNames(outDup).some((n) => n.includes("__gopurs_endo_")), "non-linear double call must be rejected");

  // 2. Live V0 dependency: field 1 reads r1.V0 (cannot drop field 0!)
  const liveV0Body = letE(
    "r1",
    1,
    app(mvar("EndoFixture", "dep"), [local("t", 0)]),
    letE(
      "v0",
      2,
      tupleGet(local("r1", 1), 0),
      mkTuple(
        local("v0", 2),
        typed(
          endoFnTy,
          abs([new Tuple(new Just("x"), 3)], mkCons(local("v0", 2), app(tupleGet(local("r1", 1), 1), [local("x", 3)]))),
        ),
      ),
    ),
  );
  const depExpr = typed(
    collectTy,
    abs(
      [new Tuple(new Just("t"), 0)],
      e(
        new S.Branch(
          [
            new S.Pair(
              e(new S.PrimOp(new S.Op1(new S.OpIsTag(leafQual), local("t", 0)))),
              mkTuple(
                e(new S.Lit(new C.LitInt(1))),
                typed(endoFnTy, abs([new Tuple(new Just("x"), 4)], local("x", 4))),
              ),
            ),
          ],
          liveV0Body,
        ),
      ),
    ),
  );
  const outDep = EndoWorkers.optimize(
    mkModule([
      { recursive: true, bindings: [new Tuple("dep", depExpr)] },
      { recursive: false, bindings: [new Tuple("run", runExpr("dep"))] },
    ]),
  );
  assert.ok(
    !bindingNames(outDep).some((n) => n.includes("__gopurs_endo_")),
    "live V0 dependency inside V1 must be rejected",
  );

  // 3. Impure Effect body must be rejected
  const effExpr = typed(
    collectTy,
    abs(
      [new Tuple(new Just("t"), 0)],
      e(
        new S.EffectPure(
          mkTuple(e(new S.Lit(new C.LitInt(0))), typed(endoFnTy, abs([new Tuple(new Just("x"), 2)], local("x", 2)))),
        ),
      ),
    ),
  );
  const outEff = EndoWorkers.optimize(
    mkModule([
      { recursive: true, bindings: [new Tuple("eff", effExpr)] },
      { recursive: false, bindings: [new Tuple("run", runExpr("eff"))] },
    ]),
  );
  assert.ok(!bindingNames(outEff).some((n) => n.includes("__gopurs_endo_")), "impure Effect function must be rejected");
});

test("SlabLoops.optimizeRecursive emits pointer-slab worker, renames underscore params, and rejects escaping self", () => {
  const consSym = generated("Data_List_Types")("Constructor_Data_List_Types_Cons");
  const selfSym = generated("Fixture")("Call_Fixture_build");
  const selfRef = new Go.GoRef(new SymbolReference(selfSym));
  const consTy = Go.TypeValue.value;

  const selfCall = new Go.GoCall(selfRef, [new Go.GoVar("n"), new Go.GoVar("acc")]);
  const consCtor = new Go.GoConstructor("1358893437", consSym, [Go.TypeInt64.value], [new Go.GoVar("n"), selfCall]);
  const body = new Go.GoBlock([new Go.GoReturn(consCtor)]);

  // 1. Positive case with unused `_` parameter safely renamed in wrapper
  const params = [new Tuple("_", Go.TypeInt64.value), new Tuple("acc", consTy)];
  const res = SlabLoops.optimizeRecursive("Fixture")("Call_Fixture_build")("Call_Fixture_build___gopurs_rslab")(params)(
    consTy,
  )(body);
  assert.ok(res instanceof Just, "expected recursive slab worker split");
  const printed = res.value0.map(printGoDecl).join("\n\n");
  assert.match(
    printed,
    /func Call_Fixture_build___gopurs_rslab\(_ int64, acc gopurs_runtime\.Value, __rslab \*struct\{ S0 \[\]Constructor_Data_List_Types_Cons\[int64\]; I0 int; C0 int \}\)/,
  );
  assert.match(
    printed,
    /__rslab := struct\{ S0 \[\]Constructor_Data_List_Types_Cons\[int64\]; I0 int; C0 int \}\{C0: 1\}/,
  );
  assert.match(printed, /func Call_Fixture_build\(__rslab_arg_0 int64, acc gopurs_runtime\.Value\)/);
  assert.match(printed, /Call_Fixture_build___gopurs_rslab\(n, acc, __rslab\)/);

  // 2. Negative case: self-call inside escaping closure must be rejected
  const escapingBody = new Go.GoBlock([
    new Go.GoAssign("cb", new Go.GoFuncLit([], [], selfCall, consTy)),
    new Go.GoReturn(consCtor),
  ]);
  const resEsc = SlabLoops.optimizeRecursive("Fixture")("Call_Fixture_build")("Call_Fixture_build___gopurs_rslab")(
    params,
  )(consTy)(escapingBody);
  assert.ok(resEsc instanceof Nothing, "self-call inside escaping closure must reject recursive slab");

  // 3. Negative case: self symbol passed as first-class value must be rejected
  const firstClassBody = new Go.GoBlock([new Go.GoAssign("f", selfRef), new Go.GoReturn(consCtor)]);
  const resFc = SlabLoops.optimizeRecursive("Fixture")("Call_Fixture_build")("Call_Fixture_build___gopurs_rslab")(
    params,
  )(consTy)(firstClassBody);
  assert.ok(resFc instanceof Nothing, "escaping first-class self reference must reject recursive slab");
});
