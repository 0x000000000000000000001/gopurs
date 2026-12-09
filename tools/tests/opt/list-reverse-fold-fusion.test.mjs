import assert from "node:assert/strict";
import test from "node:test";
import { empty as emptyMap } from "../../../output/Data.Map/index.js";
import { Just } from "../../../output/Data.Maybe/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import { optimize } from "../../../output/Gopurs.Opt.Fusion.ListReverseFoldFusion/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";

const int = C.Int.value;
const bool = C.Boolean.value;
const listInt = new C.ADT("Data.List.Types.List", ["Data", "List", "Types", "List"], [int]);
const expr = (syntax) => new NeutralExpr(syntax);
const typed = (ty, value) => expr(new S.Typed(ty, value));
const integer = (n) => typed(int, expr(new S.Lit(new C.LitInt(n))));
const local = (name, level, ty) => typed(ty, expr(new S.Local(new Just(name), level)));
const qualified = (module, name) => new C.Qualified(new Just(module), name);
const variable = (module, name) => expr(new S.Var(qualified(module, name)));
const apply = (ty, fn, ...args) => typed(ty, expr(new S.App(fn, args)));
const lambda = (ty, args, body) =>
  typed(
    ty,
    expr(
      new S.Abs(
        args.map(([name, level]) => new Tuple(new Just(name), level)),
        body,
      ),
    ),
  );
const numOp = (op, a, b) => typed(int, expr(new S.PrimOp(new S.Op2(new S.OpIntNum(op), a, b))));
const ordOp = (op, a, b) => typed(bool, expr(new S.PrimOp(new S.Op2(new S.OpIntOrd(op), a, b))));
const nilExpr = typed(
  listInt,
  expr(new S.CtorSaturated(qualified("Data.List.Types", "Nil"), C.SumType.value, "List", "Nil", [])),
);
const consExpr = (h, t) =>
  typed(
    listInt,
    expr(
      new S.CtorSaturated(qualified("Data.List.Types", "Cons"), C.SumType.value, "List", "Cons", [
        new Tuple("value0", h),
        new Tuple("value1", t),
      ]),
    ),
  );

function containsQualified(node, targetMod, targetName) {
  if (!node || typeof node !== "object") return false;
  if (node instanceof NeutralExpr) return containsQualified(node.value0, targetMod, targetName);
  if (node instanceof S.Var) {
    const q = node.value0;
    return q.value0 instanceof Just && q.value0.value0 === targetMod && q.value1 === targetName;
  }
  if (node instanceof S.CtorSaturated) {
    const q = node.value0;
    if (q.value0 instanceof Just && q.value0.value0 === targetMod && q.value1 === targetName) return true;
  }
  if (Array.isArray(node)) return node.some((x) => containsQualified(x, targetMod, targetName));
  return Object.values(node).some((v) => containsQualified(v, targetMod, targetName));
}

function buildModule({
  reverseAtExit = true,
  nilSeed = true,
  escapeAcc = false,
  useTailCont = false,
  escapeTailCont = false,
  useLetWrapper = false,
  multiUseLet = false,
  captureModulus = false,
  impureStep = false,
} = {}) {
  const modName = "RevFoldProbe";
  const goType = new C.Func([listInt, int], listInt);
  const acc = local("acc", 1, listInt);
  const n = local("n", 2, int);
  const goSelf = local("go", 0, goType);

  const exitExpr = reverseAtExit ? apply(listInt, variable("Data.List", "reverse"), acc) : acc;

  const stepBranch = escapeAcc
    ? apply(
        listInt,
        goSelf,
        consExpr(apply(int, variable("Data.List", "length"), acc), acc),
        numOp(S.OpSubtract.value, n, integer(1)),
      )
    : apply(listInt, goSelf, consExpr(n, acc), numOp(S.OpSubtract.value, n, integer(1)));

  let goBody;
  if (useTailCont) {
    const pgType = new C.Func([int], listInt);
    const pgRef = local("$pgfail_0", 4, pgType);
    const pgRhs = lambda(pgType, [["_unused", 4]], exitExpr);
    const bodyBranch = escapeTailCont
      ? typed(
          listInt,
          expr(
            new S.Branch(
              [
                new S.Pair(
                  ordOp(S.OpLte.value, n, integer(0)),
                  apply(listInt, variable("Data.List", "reverse"), apply(listInt, pgRef, integer(0))),
                ),
              ],
              stepBranch,
            ),
          ),
        )
      : typed(
          listInt,
          expr(
            new S.Branch(
              [new S.Pair(ordOp(S.OpLte.value, n, integer(0)), apply(listInt, pgRef, integer(0)))],
              stepBranch,
            ),
          ),
        );
    goBody = typed(listInt, expr(new S.Let(new Just("$pgfail_0"), 4, pgRhs, bodyBranch)));
  } else {
    goBody = typed(
      listInt,
      expr(new S.Branch([new S.Pair(ordOp(S.OpLte.value, n, integer(0)), exitExpr)], stepBranch)),
    );
  }
  const goAbs = lambda(
    goType,
    [
      ["acc", 1],
      ["n", 2],
    ],
    goBody,
  );
  const seed = nilSeed ? nilExpr : consExpr(integer(99), nilExpr);
  // Point-free partial application `build = go Nil` (missingArity = 1)
  const builderExpr = typed(
    new C.Func([int], listInt),
    expr(new S.LetRec(0, [new Tuple("go", goAbs)], apply(new C.Func([int], listInt), goSelf, seed))),
  );

  // Consumer: foldl (\a x -> (a * 31 + x) `mod` modulus) 0 (build m)
  const mParam = local("m", 10, int);
  const modParam = local("modulus", 11, int);
  const fAcc = local("a", 12, int);
  const fElem = local("x", 13, int);
  const hashExpr = numOp(S.OpAdd.value, numOp(S.OpMultiply.value, fAcc, integer(31)), fElem);
  const stepBody = impureStep
    ? typed(
        int,
        expr(new S.Branch([new S.Pair(ordOp(S.OpEq.value, fElem, integer(0)), expr(new S.Fail("boom")))], hashExpr)),
      )
    : captureModulus
      ? apply(int, variable("Data.EuclideanRing", "intMod"), hashExpr, modParam)
      : hashExpr;
  const stepFn = lambda(
    new C.Func([int, int], int),
    [
      ["a", 12],
      ["x", 13],
    ],
    stepBody,
  );
  const foldableList = variable("Data.List.Types", "foldableList");
  const foldlFn = expr(new S.Accessor(foldableList, new S.GetProp("foldl")));
  const buildCall = apply(listInt, variable(modName, "build"), mParam);

  let mainBody;
  if (useLetWrapper) {
    const xs = local("xs", 14, listInt);
    const foldCall = apply(int, foldlFn, stepFn, integer(0), xs);
    const inner = multiUseLet
      ? numOp(S.OpAdd.value, foldCall, apply(int, variable("Data.List", "length"), xs))
      : typed(int, expr(new S.EffectPure(foldCall)));
    mainBody = typed(int, expr(new S.Let(new Just("xs"), 14, buildCall, inner)));
  } else {
    mainBody = apply(int, foldlFn, stepFn, integer(0), buildCall);
  }

  const consumerArgs = captureModulus
    ? [
        ["m", 10],
        ["modulus", 11],
      ]
    : [["m", 10]];
  const consumerType = captureModulus ? new C.Func([int, int], int) : new C.Func([int], int);
  const consumerExpr = lambda(consumerType, consumerArgs, mainBody);

  return {
    name: modName,
    imports: emptySet,
    exports: emptySet,
    reExports: emptyMap,
    dataDecls: [],
    bindings: [
      { recursive: false, bindings: [new Tuple("build", builderExpr)] },
      { recursive: false, bindings: [new Tuple("run", consumerExpr)] },
    ],
    foreign: emptyMap,
  };
}

test("ListReverseFoldFusion deforests point-free List.reverse builders consumed by foldl (direct, single-use Let+EffectPure, and captured locals)", () => {
  // Positive 1: direct non-commutative foldl over point-free `build = go Nil`
  const opt1 = optimize(buildModule());
  const allBinds1 = opt1.bindings.flatMap((g) => g.bindings);
  const helper1 = allBinds1.find((b) => b.value0.startsWith("build__gopurs_revfold_"));
  assert.ok(helper1, "must synthesize fused __gopurs_revfold_build_* helper");
  assert.equal(
    containsQualified(helper1.value1, "Data.List", "reverse"),
    false,
    "fused helper must eliminate Data.List.reverse",
  );
  assert.equal(
    containsQualified(helper1.value1, "Data.List.Types", "Cons"),
    false,
    "fused helper must eliminate Cons allocations",
  );
  const run1 = allBinds1.find((b) => b.value0 === "run");
  assert.equal(
    containsQualified(run1.value1, "RevFoldProbe", helper1.value0),
    true,
    "consumer must call synthesized fused helper",
  );
  assert.equal(
    containsQualified(run1.value1, "Data.List.Types", "foldableList"),
    false,
    "consumer must eliminate foldableList foldl",
  );
  // Original `build` binding must stay intact for external callers
  const origBuild1 = allBinds1.find((b) => b.value0 === "build");
  assert.equal(
    containsQualified(origBuild1.value1, "Data.List", "reverse"),
    true,
    "original producer must remain intact",
  );

  // Positive 2: single-use Let + EffectPure + captured local `modulus` + total stdlib `intMod`
  const opt2 = optimize(buildModule({ useLetWrapper: true, captureModulus: true }));
  const allBinds2 = opt2.bindings.flatMap((g) => g.bindings);
  const helper2 = allBinds2.find((b) => b.value0.startsWith("build__gopurs_revfold_"));
  assert.ok(helper2, "single-use Let + EffectPure with captured local must fuse");
  assert.equal(containsQualified(helper2.value1, "Data.List", "reverse"), false);
  const run2 = allBinds2.find((b) => b.value0 === "run");
  assert.equal(containsQualified(run2.value1, "RevFoldProbe", helper2.value0), true);

  // Positive 3: pattern-guard fallback local tail continuation (`let $pgfail_0 = \_ -> List.reverse acc in ... $pgfail_0 0`)
  const opt3 = optimize(buildModule({ useTailCont: true }));
  const allBinds3 = opt3.bindings.flatMap((g) => g.bindings);
  const helper3 = allBinds3.find((b) => b.value0.startsWith("build__gopurs_revfold_"));
  assert.ok(helper3, "pattern-guard tail-continuation builder must fuse");
  assert.equal(containsQualified(helper3.value1, "Data.List", "reverse"), false);
  assert.equal(containsQualified(helper3.value1, "Data.List.Types", "Cons"), false);
});

test("ListReverseFoldFusion fails closed on non-reverse exit, non-Nil seed, escaping acc, multi-use let, and partial step", () => {
  for (const [label, opts] of [
    ["non-reverse exit (LIFO order mismatch)", { reverseAtExit: false }],
    ["non-Nil initial seed", { nilSeed: false }],
    ["escaping acc in non-tail position", { escapeAcc: true }],
    ["non-tail call to local continuation thunk", { useTailCont: true, escapeTailCont: true }],
    ["multi-use let binding", { useLetWrapper: true, multiUseLet: true }],
    ["partial step containing Fail", { impureStep: true }],
  ]) {
    const opt = optimize(buildModule(opts));
    const allBinds = opt.bindings.flatMap((g) => g.bindings);
    const helper = allBinds.find((b) => b.value0.includes("__gopurs_revfold_"));
    assert.equal(helper, undefined, `${label} must NOT fuse`);
  }
});
