import assert from "node:assert/strict";
import test from "node:test";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { optimize } from "../../../output/Gopurs.Opt.Fusion.GenericFusion/index.js";

const ne = (syn) => syn;
const typed = (ty, inner) => ne(new S.Typed(ty, inner));
const qual = (mod, name) => new C.Qualified(new Just(mod), name);
const qvar = (mod, name) => ne(new S.Var(qual(mod, name)));
const app = (fn, ...args) => ne(new S.App(fn, args));
const local = (ident, level) => ne(new S.Local(ident, level));
const letExpr = (ident, level, val, body) => ne(new S.Let(ident, level, val, body));

const itemTy = new C.ADT("Main.Item", ["Main", "Item"], []);

function makeGenericDict() {
  const xVar = typed(itemTy, local(new Just("x"), 0));
  const ctorQual = qual("Main", "Item");
  const isTag = typed(C.Boolean.value, ne(new S.PrimOp(new S.Op1(new S.OpIsTag(ctorQual), xVar))));
  const field0 = typed(
    C.Int.value,
    ne(new S.Accessor(xVar, new S.GetCtorField(ctorQual, C.ProductType.value, "Item", "Item", "value0", 0))),
  );
  const branch = ne(new S.Branch([new S.Pair(isTag, field0)], ne(new S.Fail("impossible"))));
  const fromFn = typed(new C.Func([itemTy], C.Any.value), ne(new S.Abs([new Tuple(new Just("x"), 0)], branch)));
  return ne(new S.Lit(new C.LitRecord([new C.Prop("from", fromFn)])));
}

function makeModule(bindings) {
  return {
    name: "Main",
    imports: [],
    exports: [],
    reexports: [],
    foreign: [],
    bindings,
    dataTypes: [],
  };
}

function collectFreeLevels(expr, bound = new Set()) {
  const free = new Set();
  const visit = (node, env) => {
    if (!node || typeof node !== "object") return;
    if (node instanceof S.Local) {
      if (!env.has(node.value1)) free.add(node.value1);
      return;
    }
    if (node instanceof S.Typed) {
      visit(node.value1, env);
      return;
    }
    if (node instanceof S.TypeApp) {
      visit(node.value0, env);
      return;
    }
    if (node instanceof S.Abs || node instanceof S.UncurriedAbs || node instanceof S.UncurriedEffectAbs) {
      const next = new Set(env);
      for (const param of node.value0) next.add(param.value1);
      visit(node.value1, next);
      return;
    }
    if (node instanceof S.Let || node instanceof S.EffectBind) {
      visit(node.value2, env);
      const next = new Set(env);
      next.add(node.value1);
      visit(node.value3, next);
      return;
    }
    if (node instanceof S.LetRec) {
      const next = new Set(env);
      for (let i = 0; i < node.value1.length; i++) next.add(node.value0 + i);
      for (const pair of node.value1) visit(pair.value1, next);
      visit(node.value2, next);
      return;
    }
    if (node instanceof S.App || node instanceof S.UncurriedApp || node instanceof S.UncurriedEffectApp) {
      visit(node.value0, env);
      for (const arg of node.value1) visit(arg, env);
      return;
    }
    if (node instanceof S.Branch) {
      for (const pair of node.value0) {
        visit(pair.value0, env);
        visit(pair.value1, env);
      }
      visit(node.value1, env);
      return;
    }
    if (node instanceof S.Accessor) {
      visit(node.value0, env);
      return;
    }
    if (node instanceof S.PrimOp) {
      const op = node.value0;
      if (op instanceof S.Op1) visit(op.value1, env);
      else if (op instanceof S.Op2) {
        visit(op.value1, env);
        visit(op.value2, env);
      }
      return;
    }
    if (node instanceof S.CtorSaturated) {
      for (const field of node.value4) visit(field.value1, env);
      return;
    }
    if (node instanceof S.Lit) {
      const lit = node.value0;
      if (lit instanceof C.LitRecord) {
        for (const prop of lit.value0) visit(prop.value1, env);
      } else if (lit instanceof C.LitArray) {
        for (const elem of lit.value0) visit(elem, env);
      }
    }
  };
  visit(expr, bound);
  return free;
}

function hasFusedGxParam(expr) {
  let found = false;
  const walk = (node) => {
    if (!node || typeof node !== "object" || found) return;
    if (node instanceof S.Abs) {
      for (const param of node.value0) {
        if (param.value0 instanceof Just && param.value0.value0 === "gx") {
          found = true;
          return;
        }
      }
      walk(node.value1);
      return;
    }
    for (const val of Object.values(node)) {
      if (Array.isArray(val)) val.forEach(walk);
      else walk(val);
    }
  };
  walk(expr);
  return found;
}

test("GenericFusion preserves live peeled Let bindings referenced by fused genericEq arguments", () => {
  const genericDict = makeGenericDict();
  const dictGEq = app(
    qvar("Data.Eq.Generic", "genericEqConstructor"),
    app(qvar("Data.Eq.Generic", "genericEqArgument"), qvar("Data.Eq", "eqInt")),
  );
  const itemCtor = (n) =>
    typed(
      itemTy,
      ne(
        new S.CtorSaturated(qual("Main", "Item"), C.ProductType.value, "Item", "Item", [
          new Tuple("value0", typed(C.Int.value, ne(new S.Lit(new C.LitInt(n))))),
        ]),
      ),
    );
  const sharedLvl = 16;
  const call = typed(
    C.Boolean.value,
    letExpr(
      Nothing.value,
      sharedLvl,
      itemCtor(42),
      app(
        qvar("Data.Eq.Generic", "genericEq"),
        qvar("Main", "genericItem"),
        dictGEq,
        itemCtor(42),
        local(Nothing.value, sharedLvl),
      ),
    ),
  );

  const optimized = optimize(
    makeModule([
      { recursive: false, bindings: [new Tuple("genericItem", genericDict)] },
      { recursive: false, bindings: [new Tuple("check", call)] },
    ]),
  );

  const checkBinding = optimized.bindings.flatMap((g) => g.bindings).find((b) => b.value0 === "check");
  assert.ok(checkBinding, "expected check binding");
  assert.equal(hasFusedGxParam(checkBinding.value1), true, "genericEq call should still be fused");
  const free = collectFreeLevels(checkBinding.value1);
  assert.deepEqual([...free], [], "fused genericEq must not leave unbound local levels");
});

test("GenericFusion still drops dead pure generic dictionary Let bindings and extracts direct workers", () => {
  const genericDict = makeGenericDict();
  const deadDictLvl = 7;
  const deadDictVal = app(
    qvar("Data.Eq.Generic", "genericEqConstructor"),
    app(qvar("Data.Eq.Generic", "genericEqArgument"), qvar("Data.Eq", "eqInt")),
  );
  const eqMethod = letExpr(
    new Just("dictGEq"),
    deadDictLvl,
    deadDictVal,
    app(qvar("Data.Eq.Generic", "genericEq"), qvar("Main", "genericItem"), local(new Just("dictGEq"), deadDictLvl)),
  );
  const eqInstance = ne(new S.Lit(new C.LitRecord([new C.Prop("eq", eqMethod)])));

  const optimized = optimize(
    makeModule([
      { recursive: false, bindings: [new Tuple("genericItem", genericDict)] },
      { recursive: false, bindings: [new Tuple("eqItem", eqInstance)] },
    ]),
  );

  const names = optimized.bindings.flatMap((g) => g.bindings.map((b) => b.value0));
  assert.ok(
    names.includes("__gopurs_generic_eq_eqItem"),
    `expected direct worker extraction, got: ${names.join(", ")}`,
  );
  const worker = optimized.bindings.flatMap((g) => g.bindings).find((b) => b.value0 === "__gopurs_generic_eq_eqItem");
  assert.deepEqual([...collectFreeLevels(worker.value1)], []);
});
