import assert from "node:assert/strict";
import test from "node:test";
import { empty as emptyMap, insert } from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import { StmtEmpty } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as LazyOps from "../../../output/Gopurs.Intrinsics.LazyOps/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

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

const makeContext = (bound = emptyMap) => ({
  metadata,
  codegenStateRef: Ref.new({ declarations: [], globalId: 0, reboxPairs: emptySet })(),
  depth: 0,
  modNameStr: "LazyProbe",
  recVars: [],
  moduleFunctions: emptyMap,
  bound,
  localOrdKinds: emptyMap,
  localExprTypes: emptyMap,
  unusedModuleArgs: emptyMap,
  liftedLocals: emptyMap,
  inlineLoops: emptyMap,
  directEffects: emptyMap,
  tcoIdent: Nothing.value,
  loopCtx: [],
  options: { isTail: false, inEffectBlock: false },
  mbExpectedExprType: Nothing.value,
  mbExpectedGoType: Nothing.value,
});

const tco = (syn) => new TcoExpr(null, syn);
const variable = (mod, name) => tco(new S.Var(new C.Qualified(new Just(mod), name)));
const local = (name, lvl) => tco(new S.Local(new Just(name), lvl));
const intLit = (n) => tco(new S.Lit(new C.LitInt(n)));
const add = (a, b) => tco(new S.PrimOp(new S.Op2(new S.OpIntNum(S.OpAdd.value), a, b)));
const app = (fn, args) => tco(new S.App(fn, args));
const abs = (params, body) =>
  tco(
    new S.Abs(
      params.map(([n, l]) => new Tuple(new Just(n), l)),
      body,
    ),
  );
const letExpr = (name, lvl, val, body) => tco(new S.Let(new Just(name), lvl, val, body));
const deferThunk = (unitLvl, body) => app(variable("Data.Lazy", "defer"), [abs([["_", unitLvl]], body)]);
const forceCall = (arg) => app(variable("Data.Lazy", "force"), [arg]);

// Simple recursive expression translator for unit tests.
const translate = (ctx) => (nextId) => (node) => {
  const syn = node.value1;
  if (syn instanceof S.Lit && syn.value0 instanceof C.LitInt) {
    return {
      stmts: StmtEmpty.value,
      expr: Go.rawGo(`int64(${syn.value0.value0})`),
      exprType: Go.TypeInt64.value,
      nextId,
    };
  }
  if (syn instanceof S.Local) {
    const id = `${syn.value0 instanceof Just ? syn.value0.value0 : "v"}_${syn.value1}`;
    return { stmts: StmtEmpty.value, expr: Go.rawGo(id), exprType: Go.TypeInt64.value, nextId };
  }
  if (syn instanceof S.Let) {
    const rVal = translate(ctx)(nextId)(syn.value2);
    const rBody = translate(ctx)(rVal.nextId)(syn.value3);
    const id = `${syn.value0 instanceof Just ? syn.value0.value0 : "v"}_${syn.value1}`;
    return {
      stmts: StmtEmpty.value,
      expr: Go.rawGo(`(let ${id}=${printGoExpr(rVal.expr)} in ${printGoExpr(rBody.expr)})`),
      exprType: rBody.exprType,
      nextId: rBody.nextId,
    };
  }
  if (syn instanceof S.PrimOp && syn.value0 instanceof S.Op2) {
    const rl = translate(ctx)(nextId)(syn.value0.value1);
    const rr = translate(ctx)(rl.nextId)(syn.value0.value2);
    return {
      stmts: StmtEmpty.value,
      expr: Go.rawGo(`(${printGoExpr(rl.expr)} + ${printGoExpr(rr.expr)})`),
      exprType: Go.TypeInt64.value,
      nextId: rr.nextId,
    };
  }
  if (syn instanceof S.App) {
    const fnRes =
      syn.value0.value1 instanceof S.Var
        ? { expr: Go.rawGo(syn.value0.value1.value0.value1), nextId }
        : translate(ctx)(nextId)(syn.value0);
    const fnStr = printGoExpr(fnRes.expr);
    const argStrs = [];
    let nid = fnRes.nextId;
    for (const a of syn.value1) {
      const ra = translate(ctx)(nid)(a);
      argStrs.push(printGoExpr(ra.expr));
      nid = ra.nextId;
    }
    return {
      stmts: StmtEmpty.value,
      expr: Go.rawGo(`${fnStr}(${argStrs.join(",")})`),
      exprType: Go.TypeValue.value,
      nextId: nid,
    };
  }
  if (syn instanceof S.Abs) {
    const rBody = translate(ctx)(nextId)(syn.value1);
    return {
      stmts: StmtEmpty.value,
      expr: Go.rawGo(`(\\->${printGoExpr(rBody.expr)})`),
      exprType: Go.TypeValue.value,
      nextId: rBody.nextId,
    };
  }
  return { stmts: StmtEmpty.value, expr: Go.rawGo("other"), exprType: Go.TypeValue.value, nextId: nextId + 1 };
};

test("LazyOps.emit fuses force over Let-wrapped pure defer without allocating a LazyCell", () => {
  const binding = letExpr("k", 2, add(intLit(10), intLit(5)), deferThunk(3, add(local("k", 2), intLit(1))));
  const forceFn = variable("Data.Lazy", "force");
  const expr = forceCall(binding);
  const res = LazyOps.emit(translate)(makeContext())(0)(expr)(forceFn)([binding]);
  assert.ok(res instanceof Just, "force (let k = pure in defer (\\_ -> k + 1)) must fuse");
  const rendered = printGoExpr(res.value0.expr);
  assert.doesNotMatch(rendered, /LazyDefer|LazyForce/);
  assert.match(rendered, /k_2/);
});

test("LazyOps.fuseLet handles capture-avoiding shadowing when inner Let or Abs reuses the lazy level", () => {
  const outerLevel = 3;
  // Outer lazy binding: let lz_3 = defer (\_ -> 40 + 2)
  const lzBinding = deferThunk(4, add(intLit(40), intLit(2)));
  // Body: defer (\_ -> (force lz_3) + (let shadow_3 = 99 in shadow_3))
  // Level 3 is forced once on the left inside defer and shadowed on the right; must fuse cleanly
  // and must NOT substitute the lazy body into the shadowed reference!
  const body = deferThunk(
    5,
    add(forceCall(local("lz", outerLevel)), letExpr("shadow", outerLevel, intLit(99), local("shadow", outerLevel))),
  );
  const fused = LazyOps.fuseLet(translate)(makeContext())(0)(new Just("lz"))(outerLevel)(lzBinding)(body);
  assert.ok(fused instanceof Just, "shadowed inner Let at same level must not count as a second use");
  const rendered = printGoExpr(fused.value0.expr);
  assert.match(
    rendered,
    /force\(defer\(\(\\->\(int64\(40\) \+ int64\(2\)\)\)\)\)/,
    "outer force is replaced with deferred binding",
  );
  assert.match(rendered, /\(let shadow_3=int64\(99\) in shadow_3\)/, "shadowed inner local is preserved untouched");

  // Also test inner Abs shadowing the same level
  const absBody = deferThunk(
    5,
    add(forceCall(local("lz", outerLevel)), app(abs([["p", outerLevel]], local("p", outerLevel)), [intLit(7)])),
  );
  const fusedAbs = LazyOps.fuseLet(translate)(makeContext())(0)(new Just("lz"))(outerLevel)(lzBinding)(absBody);
  assert.ok(fusedAbs instanceof Just, "shadowed inner Abs at same level must not count as a second use");
  assert.match(printGoExpr(fusedAbs.value0.expr), /\\->p_3/, "shadowed inner Abs param is preserved untouched");
});

test("LazyOps.emit fuses defer over Let-chained single-force defer into LazyDeferStep and beta-reduces over-applied force", () => {
  // 1) defer (\_ -> force (let x = defer (\_ -> force prev) in defer (\_ -> force x + 9)))
  const prevRef = local("prev", 0);
  const innerDefer = deferThunk(2, forceCall(prevRef));
  const outerInnerDefer = deferThunk(4, add(forceCall(local("x", 3)), intLit(9)));
  const letChain = letExpr("x", 3, innerDefer, outerInnerDefer);
  const deferFn = variable("Data.Lazy", "defer");
  const thunk = abs([["u", 6]], forceCall(letChain));
  const whole = app(deferFn, [thunk]);
  const ctxWithPrev = {
    ...makeContext(),
    bound: insert(ordString)("prev_0")({ name: "prev_0", goType: Go.TypeValue.value })(emptyMap),
  };
  const res = LazyOps.emit(translate)(ctxWithPrev)(0)(whole)(deferFn)([thunk]);
  assert.ok(res instanceof Just, "defer over Let-chained single-force defer must emit LazyDeferStep");
  const rendered = printGoExpr(res.value0.expr);
  assert.match(rendered, /LazyDeferStep/);
  assert.match(rendered, /prev_0/);

  // 2) force (let x = defer (\_ -> 40) in defer (\_ -> \p -> force x + p)) 2
  const letFnDefer = letExpr(
    "x",
    3,
    deferThunk(2, intLit(40)),
    deferThunk(4, abs([["p", 5]], add(forceCall(local("x", 3)), local("p", 5)))),
  );
  const forceFn = variable("Data.Lazy", "force");
  const overApplied = app(forceFn, [letFnDefer, intLit(2)]);
  const resForce = LazyOps.emit(translate)(makeContext())(0)(overApplied)(forceFn)([letFnDefer, intLit(2)]);
  assert.ok(resForce instanceof Just, "over-applied force over Let-wrapped defer must beta-reduce");
  const renderedForce = printGoExpr(resForce.value0.expr);
  assert.doesNotMatch(renderedForce, /LazyDefer|LazyForce/);
});
