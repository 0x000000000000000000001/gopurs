import assert from "node:assert/strict";
import test from "node:test";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as StepLoopElim from "../../../output/Gopurs.Opt.Calls.StepLoopElim/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";

const ne = (syn) => NeutralExpr(syn);
const loc = (name, lvl) => ne(new S.Local(name ? new Just(name) : Nothing.value, lvl));
const qv = (mod, name) => ne(new S.Var(new C.Qualified(new Just(mod), name)));
const app = (fn, ...args) => ne(new S.App(fn, args));
const abs1 = (name, lvl, body) => ne(new S.Abs([new Tuple(name ? new Just(name) : Nothing.value, lvl)], body));
const let1 = (name, lvl, rhs, body) => ne(new S.Let(name ? new Just(name) : Nothing.value, lvl, rhs, body));
const typed = (ty, e) => ne(new S.Typed(ty, e));

const loopQual = new C.Qualified(new Just("Control.Monad.Rec.Class"), "Loop");
const doneQual = new C.Qualified(new Just("Control.Monad.Rec.Class"), "Done");

const mkLoop = (val) => ne(new S.CtorSaturated(loopQual, C.SumType.value, "Step", "Loop", [new Tuple("value0", val)]));
const mkDone = (val) => ne(new S.CtorSaturated(doneQual, C.SumType.value, "Step", "Done", [new Tuple("value0", val)]));
const isLoop = (e) => ne(new S.PrimOp(new S.Op1(new S.OpIsTag(loopQual), e)));
const isDone = (e) => ne(new S.PrimOp(new S.Op1(new S.OpIsTag(doneQual), e)));
const getLoop0 = (ty, e) =>
  typed(ty, ne(new S.Accessor(e, new S.GetCtorField(loopQual, C.SumType.value, "Step", "Loop", "value0", 0))));
const getDone0 = (ty, e) =>
  typed(ty, ne(new S.Accessor(e, new S.GetCtorField(doneQual, C.SumType.value, "Step", "Done", "value0", 0))));

const runPass = (body) =>
  StepLoopElim.optimize({
    name: "StepLoopElimProbe",
    bindings: [{ recursive: false, bindings: [new Tuple("probe", body)] }],
  }).bindings[0].bindings[0].value1;

const countNodes = (expr, pred) => {
  let n = 0;
  const visit = (node) => {
    if (!node || typeof node !== "object") return;
    if (pred(node)) n++;
    if (Array.isArray(node)) {
      for (const item of node) visit(item);
      return;
    }
    for (const k of Object.keys(node)) visit(node[k]);
  };
  visit(expr);
  return n;
};

const countStepCtors = (expr) =>
  countNodes(
    expr,
    (node) =>
      node instanceof S.CtorSaturated &&
      node.value0?.value0?.value0 === "Control.Monad.Rec.Class" &&
      (node.value0.value1 === "Loop" || node.value0.value1 === "Done"),
  );

test("StepLoopElim eliminates inline Step Loop/Done loops across Int, Number, String, Boolean, Record, and ADT types", () => {
  const cases = [
    { label: "Int", stateTy: C.Int.value, retTy: C.Int.value, lit: ne(new S.Lit(new C.LitInt(1))) },
    { label: "Number", stateTy: C.Number.value, retTy: C.Number.value, lit: ne(new S.Lit(new C.LitNumber(-0.0))) },
    { label: "String", stateTy: C.String.value, retTy: C.String.value, lit: ne(new S.Lit(new C.LitString("ok"))) },
    { label: "Boolean", stateTy: C.Boolean.value, retTy: C.Boolean.value, lit: ne(new S.Lit(new C.LitBoolean(true))) },
    {
      label: "Record",
      stateTy: new C.Record(new C.Row([new Tuple("pos", C.Int.value)], Nothing.value)),
      retTy: new C.Record(new C.Row([new Tuple("pos", C.Int.value), new Tuple("ok", C.Boolean.value)], Nothing.value)),
      lit: ne(new S.Lit(new C.LitRecord([new C.Prop("pos", ne(new S.Lit(new C.LitInt(0))))]))),
    },
    {
      label: "ADT",
      stateTy: new C.ADT("Data.Maybe.Maybe", ["Data", "Maybe"], [C.Int.value]),
      retTy: new C.ADT("Data.Either.Either", ["Data", "Either"], [C.String.value, C.Int.value]),
      lit: ne(new S.Lit(new C.LitInt(0))),
    },
  ];

  for (const tc of cases) {
    // letrec go = \step -> case step of
    //   Loop a -> let nxt = if cond(a) then Loop a else Done res in go nxt
    //   Done b -> b
    // in let init = if cond(lit) then Loop lit else Done res in go init
    const condExpr = (x) => app(qv("Probe", "keepGoing"), x);
    const stepBranch = (x) =>
      ne(
        new S.Branch(
          [new S.Pair(condExpr(x), mkLoop(typed(tc.stateTy, x)))],
          mkDone(typed(tc.retTy, app(qv("Probe", "finish"), x))),
        ),
      );
    const goBody = abs1(
      "step",
      2,
      ne(
        new S.Branch(
          [
            new S.Pair(
              isLoop(loc("step", 2)),
              let1(
                "a",
                3,
                getLoop0(tc.stateTy, loc("step", 2)),
                let1("nxt", 4, stepBranch(loc("a", 3)), app(loc("go", 1), loc("nxt", 4))),
              ),
            ),
            new S.Pair(isDone(loc("step", 2)), getDone0(tc.retTy, loc("step", 2))),
          ],
          ne(new S.Fail("Failed pattern match")),
        ),
      ),
    );
    const scope = let1("init", 5, stepBranch(typed(tc.stateTy, tc.lit)), app(loc("go", 1), loc("init", 5)));
    const prog = ne(new S.LetRec(1, [new Tuple("go", typed(new C.Func([C.Any.value], tc.retTy), goBody))], scope));

    const out = runPass(prog);
    assert.equal(countStepCtors(out), 0, `${tc.label}: all Loop/Done constructors must be eliminated`);
    assert.ok(out instanceof S.LetRec, `${tc.label}: direct LetRec worker preserved`);
  }
});

test("StepLoopElim eliminates shared local step helper without code duplication (Case A)", () => {
  const recTy = new C.Record(new C.Row([new Tuple("i", C.Int.value), new Tuple("n", C.Int.value)], Nothing.value));
  const fBody = abs1(
    "st",
    10,
    ne(
      new S.Branch(
        [new S.Pair(app(qv("Probe", "lt"), loc("st", 10)), mkLoop(typed(recTy, loc("st", 10))))],
        mkDone(typed(C.Int.value, ne(new S.Lit(new C.LitInt(42))))),
      ),
    ),
  );
  const goBody = abs1(
    "step",
    20,
    ne(
      new S.Branch(
        [
          new S.Pair(isLoop(loc("step", 20)), app(loc("go", 15), app(loc("f", 5), getLoop0(recTy, loc("step", 20))))),
          new S.Pair(isDone(loc("step", 20)), getDone0(C.Int.value, loc("step", 20))),
        ],
        ne(new S.Fail("Failed pattern match")),
      ),
    ),
  );
  const seed = typed(recTy, ne(new S.Lit(new C.LitRecord([new C.Prop("i", ne(new S.Lit(new C.LitInt(0))))]))));
  const prog = let1(
    "f",
    5,
    typed(new C.Func([recTy], C.Any.value), fBody),
    ne(new S.LetRec(15, [new Tuple("go", goBody)], app(loc("go", 15), app(loc("f", 5), seed)))),
  );

  const out = runPass(prog);
  assert.equal(countStepCtors(out), 0, "Case A must eliminate all Loop/Done constructors");
  assert.ok(out instanceof S.LetRec, "Dead local helper Let f must be removed after fusion into direct LetRec");
  assert.equal(
    countNodes(out, (n) => n instanceof S.Var && n.value0?.value1 === "lt"),
    1,
    "Step helper body must not be duplicated",
  );
});

test("StepLoopElim handles dynamic Step-returning fallback arms and fails closed on escaping go", () => {
  // 1. Dynamic fallback arm: fast branch emits Loop, slow branch calls external dynamicStep
  const stepBranch = (x) =>
    ne(
      new S.Branch(
        [new S.Pair(app(qv("Probe", "fast"), x), mkLoop(typed(C.Int.value, x)))],
        app(qv("Probe", "dynamicStep"), x),
      ),
    );
  const goBody = abs1(
    "step",
    2,
    ne(
      new S.Branch(
        [
          new S.Pair(isLoop(loc("step", 2)), app(loc("go", 1), stepBranch(getLoop0(C.Int.value, loc("step", 2))))),
          new S.Pair(isDone(loc("step", 2)), getDone0(C.Int.value, loc("step", 2))),
        ],
        ne(new S.Fail("Failed pattern match")),
      ),
    ),
  );
  const progDyn = ne(
    new S.LetRec(1, [new Tuple("go", goBody)], app(loc("go", 1), stepBranch(ne(new S.Lit(new C.LitInt(0)))))),
  );
  const outDyn = runPass(progDyn);
  assert.equal(countStepCtors(outDyn), 0, "Static Loop arm eliminated while dynamic arm dispatches safely");
  assert.equal(
    countNodes(outDyn, (n) => n instanceof S.Var && n.value0?.value1 === "dynamicStep"),
    2,
    "Dynamic helper calls preserved in both init and loop arms",
  );

  // 2. Escaping go (passed unapplied as first-class value): must fail closed untouched!
  const progEsc = ne(new S.LetRec(1, [new Tuple("go", goBody)], app(qv("Probe", "capture"), loc("go", 1))));
  const outEsc = runPass(progEsc);
  assert.ok(countStepCtors(outEsc) > 0, "Escaping Step dispatcher must remain untouched");
});

test("StepLoopElim eliminates same-module top-level partially-applied Step functions (Case C1/C2) and freshens nested LetRec", () => {
  const modName = "StepTopProbe";
  const recTy = new C.Record(new C.Row([new Tuple("pos", C.Int.value)], Nothing.value));
  const topStepQual = new C.Qualified(new Just(modName), "stepFn");
  const topStepVar = ne(new S.Var(topStepQual));

  // Top-level step function with 2 captured args + state arg AND an inner LetRec (to test freshenAll):
  // stepFn = \xs lim st ->
  //   letrec inner = \k -> k
  //   in if keep(xs, lim, inner st) then Loop st else Done (finish st)
  const innerRec = ne(
    new S.LetRec(
      50,
      [new Tuple("inner", abs1("k", 51, loc("k", 51)))],
      ne(
        new S.Branch(
          [
            new S.Pair(
              app(qv("Probe", "keep"), loc("xs", 1), loc("lim", 2), app(loc("inner", 50), loc("st", 3))),
              mkLoop(typed(recTy, loc("st", 3))),
            ),
          ],
          mkDone(typed(C.String.value, app(qv("Probe", "finish"), loc("st", 3)))),
        ),
      ),
    ),
  );
  const topStepRhs = typed(
    new C.Func([C.Any.value, C.Int.value, recTy], C.Any.value),
    ne(
      new S.Abs([new Tuple(new Just("xs"), 1), new Tuple(new Just("lim"), 2), new Tuple(new Just("st"), 3)], innerRec),
    ),
  );

  // Case C1: let f = stepFn input len in letrec go = ... in go (f seed)
  const goBodyC1 = abs1(
    "step",
    20,
    ne(
      new S.Branch(
        [
          new S.Pair(isLoop(loc("step", 20)), app(loc("go", 15), app(loc("f", 12), getLoop0(recTy, loc("step", 20))))),
          new S.Pair(isDone(loc("step", 20)), getDone0(C.String.value, loc("step", 20))),
        ],
        ne(new S.Fail("Failed pattern match")),
      ),
    ),
  );
  const seed = typed(recTy, ne(new S.Lit(new C.LitRecord([new C.Prop("pos", ne(new S.Lit(new C.LitInt(0))))]))));
  const callerC1 = abs1(
    "input",
    10,
    let1(
      "len",
      11,
      ne(new S.Lit(new C.LitInt(99))),
      let1(
        "f",
        12,
        app(topStepVar, loc("input", 10), loc("len", 11)),
        ne(new S.LetRec(15, [new Tuple("go", goBodyC1)], app(loc("go", 15), app(loc("f", 12), seed)))),
      ),
    ),
  );

  // Case C2: direct go (stepFn input len a) without intermediate let f
  const goBodyC2 = abs1(
    "step",
    20,
    ne(
      new S.Branch(
        [
          new S.Pair(
            isLoop(loc("step", 20)),
            app(loc("go", 15), app(topStepVar, loc("input", 10), loc("len", 11), getLoop0(recTy, loc("step", 20)))),
          ),
          new S.Pair(isDone(loc("step", 20)), getDone0(C.String.value, loc("step", 20))),
        ],
        ne(new S.Fail("Failed pattern match")),
      ),
    ),
  );
  const callerC2 = abs1(
    "input",
    10,
    let1(
      "len",
      11,
      ne(new S.Lit(new C.LitInt(99))),
      ne(
        new S.LetRec(
          15,
          [new Tuple("go", goBodyC2)],
          app(loc("go", 15), app(topStepVar, loc("input", 10), loc("len", 11), seed)),
        ),
      ),
    ),
  );

  // Recursive top-level stepFn must NOT be inlined (fails closed cleanly).
  const recTopQual = new C.Qualified(new Just(modName), "recStepFn");
  const recTopVar = ne(new S.Var(recTopQual));
  const recTopRhs = abs1("st", 1, app(recTopVar, mkLoop(loc("st", 1))));
  const goBodyRec = abs1(
    "step",
    20,
    ne(
      new S.Branch(
        [
          new S.Pair(
            isLoop(loc("step", 20)),
            app(loc("go", 15), app(loc("f", 12), getLoop0(C.Int.value, loc("step", 20)))),
          ),
          new S.Pair(isDone(loc("step", 20)), getDone0(C.Int.value, loc("step", 20))),
        ],
        ne(new S.Fail("Failed pattern match")),
      ),
    ),
  );
  const callerRec = let1(
    "f",
    12,
    recTopVar,
    ne(
      new S.LetRec(
        15,
        [new Tuple("go", goBodyRec)],
        app(loc("go", 15), app(loc("f", 12), ne(new S.Lit(new C.LitInt(0))))),
      ),
    ),
  );

  const outMod = StepLoopElim.optimize({
    name: modName,
    bindings: [
      {
        recursive: false,
        bindings: [
          new Tuple("stepFn", topStepRhs),
          new Tuple("recStepFn", recTopRhs),
          new Tuple("callerC1", callerC1),
          new Tuple("callerC2", callerC2),
          new Tuple("callerRec", callerRec),
        ],
      },
    ],
  });
  const byName = new Map(outMod.bindings[0].bindings.map((t) => [t.value0, t.value1]));

  const outC1 = byName.get("callerC1");
  const outC2 = byName.get("callerC2");
  const outRec = byName.get("callerRec");

  assert.equal(countStepCtors(outC1), 0, "Case C1 must eliminate all Loop/Done constructors");
  assert.equal(
    countNodes(outC1, (n) => n instanceof S.Var && n.value0?.value1 === "stepFn"),
    0,
    "Case C1 must remove partial application of top-level stepFn",
  );
  // Inner LetRec level (50) must be freshened to a fresh level != 50
  const innerLetRecs = [];
  const collectLetRecs = (node) => {
    if (!node || typeof node !== "object") return;
    if (node instanceof S.LetRec) innerLetRecs.push(node.value0);
    for (const k of Object.keys(node)) collectLetRecs(node[k]);
  };
  collectLetRecs(outC1);
  assert.ok(innerLetRecs.length >= 2, "Case C1 must preserve nested LetRec");
  assert.ok(!innerLetRecs.includes(50), "Nested LetRec level must be freshened to avoid collisions");

  assert.equal(countStepCtors(outC2), 0, "Case C2 must eliminate all Loop/Done constructors");
  assert.equal(
    countNodes(outC2, (n) => n instanceof S.Var && n.value0?.value1 === "stepFn"),
    0,
    "Case C2 must eliminate direct top-level stepFn call",
  );

  assert.ok(
    countNodes(outRec, (n) => n instanceof S.Var && n.value0?.value1 === "recStepFn") > 0,
    "Recursive top-level step function must fail closed untouched",
  );
});
