import { withReboxFields } from "../../harness/codegen-metadata.mjs";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { empty as emptyMap } from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as CodeGen from "../../../output/Gopurs.Codegen.CodeGen/index.js";
import { optimizeFunctionProducers } from "../../../output/Gopurs.Opt.Fusion.FunctionFusion/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";

const moduleName = "CountingFixture";
const intType = C.Int.value;
const expr = (syntax) => new NeutralExpr(syntax);
const typed = (type, value) => expr(new S.Typed(type, value));
const local = (type, level) => typed(type, expr(new S.Local(Nothing.value, level)));
const integer = (value) => typed(intType, expr(new S.Lit(new C.LitInt(value))));
const variable = (name, module = moduleName) =>
  expr(new S.Var(new C.Qualified(module === null ? Nothing.value : new Just(module), name)));
const apply = (type, fn, ...args) => typed(type, expr(new S.App(fn, args)));
const lambda = (type, levels, body) =>
  typed(
    type,
    expr(
      new S.Abs(
        levels.map((level) => new Tuple(Nothing.value, level)),
        body,
      ),
    ),
  );
const binary = (type, operator, left, right) => typed(type, expr(new S.PrimOp(new S.Op2(operator, left, right))));
const bindings = (source) => source.bindings.flatMap((group) => group.bindings);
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

function optimized(source) {
  const before = JSON.stringify(source);
  const result = optimizeFunctionProducers(source);
  assert.equal(JSON.stringify(source), before, "the input IR must remain immutable");
  return result;
}

function workerNames(source, result) {
  const originalNames = new Set(bindings(source).map((pair) => pair.value0));
  return bindings(result)
    .map((pair) => pair.value0)
    .filter((name) => !originalNames.has(name));
}

test("polymorphic forall a producer, n <= 0 guard, zeroC/oneC/succC and TAST false-positive rejection", (t) => {
  const tvA = new C.TypeVar("a");
  const tvM = new C.TypeVar("m");
  const listA = new C.ADT("Data.List.List", ["Data", "List", "List"], [tvA]);
  const polyCb = new C.Func([tvA], tvA);
  const polyIter = new C.Func([polyCb, tvA], tvA);
  const polyProd = new C.ForAll(["a"], new C.Func([intType, polyCb, tvA], tvA));
  const polyIterForAll = new C.ForAll(["a"], polyIter);
  const n0 = local(intType, 0),
    f2 = local(polyCb, 2),
    x3 = local(tvA, 3);
  const prevApp = apply(tvA, local(polyIter, 1), f2, x3);
  const built = apply(
    polyIter,
    typed(polyProd, variable("repeatPoly")),
    binary(intType, new S.OpIntNum(S.OpSubtract.value), n0, integer(1)),
  );
  const condLte = binary(C.Boolean.value, new S.OpIntOrd(S.OpLte.value), n0, integer(0));
  const polyZero = typed(polyIterForAll, lambda(polyIter, [10, 11], local(tvA, 11)));
  const polyOne = typed(polyIterForAll, lambda(polyIter, [12, 13], apply(tvA, local(polyCb, 12), local(tvA, 13))));
  const polyProdExpr = typed(
    polyProd,
    expr(
      new S.Abs(
        [new Tuple(Nothing.value, 0)],
        typed(
          polyIter,
          expr(
            new S.Branch(
              [new S.Pair(condLte, typed(polyIter, variable("zeroPoly")))],
              typed(
                polyIter,
                expr(new S.Let(Nothing.value, 1, built, lambda(polyIter, [2, 3], apply(tvA, f2, prevApp)))),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  // Non-endo polymorphic HOF with shape `\f x -> m (n f) x` (like foldMap / over):
  // must NOT emit ComposeCountedIntIteratorsSlow!
  const nonEndoInner = new C.Func([new C.Func([tvA], tvM), listA], tvM);
  const nonEndoType = new C.ForAll(
    ["a", "m"],
    new C.Func(
      [new C.Func([new C.Func([tvA], tvM), listA], tvM), new C.Func([new C.Func([tvA], tvM)], new C.Func([tvA], tvM))],
      nonEndoInner,
    ),
  );
  const nonEndoExpr = typed(
    nonEndoType,
    lambda(
      nonEndoType,
      [20, 21],
      lambda(
        nonEndoInner,
        [22, 23],
        apply(
          tvM,
          local(new C.Func([new C.Func([tvA], tvM), listA], tvM), 20),
          apply(
            new C.Func([tvA], tvM),
            local(new C.Func([new C.Func([tvA], tvM)], new C.Func([tvA], tvM)), 21),
            local(new C.Func([tvA], tvM), 22),
          ),
          local(listA, 23),
        ),
      ),
    ),
  );

  // Real endo succC combinator `\n f x -> f (n f x)` (top-level 3-arg)
  // and inner 2-arg lambda after a let binding (`let c = repeatPoly k in \f x -> f (c f x)`)
  const succType = new C.ForAll(["a"], new C.Func([polyIter, polyCb, tvA], tvA));
  const succExpr = typed(
    succType,
    lambda(
      succType,
      [30, 31, 32],
      apply(tvA, local(polyCb, 31), apply(tvA, local(polyIter, 30), local(polyCb, 31), local(tvA, 32))),
    ),
  );
  const succLetType = new C.ForAll(["a"], new C.Func([intType], polyIter));
  const succLetExpr = typed(
    succLetType,
    expr(
      new S.Abs(
        [new Tuple(Nothing.value, 40)],
        typed(
          polyIter,
          expr(
            new S.Let(
              Nothing.value,
              41,
              apply(polyIter, typed(polyProd, variable("repeatPoly")), local(intType, 40)),
              lambda(
                polyIter,
                [42, 43],
                apply(tvA, local(polyCb, 42), apply(tvA, local(polyIter, 41), local(polyCb, 42), local(tvA, 43))),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  const mod = {
    name: moduleName,
    bindings: [
      { recursive: false, bindings: [new Tuple("zeroPoly", polyZero), new Tuple("onePoly", polyOne)] },
      { recursive: true, bindings: [new Tuple("repeatPoly", polyProdExpr)] },
      {
        recursive: false,
        bindings: [
          new Tuple("nonEndoCompose", nonEndoExpr),
          new Tuple("succPoly", succExpr),
          new Tuple("succLet", succLetExpr),
        ],
      },
    ],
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

  const opt = optimized(mod);
  assert.equal(workerNames(mod, opt).length, 1, "polymorphic n<=0 producer must be fused");
  const code = CodeGen.translate(metadata)(mod);
  assert.ok(code.includes("CountedIterApply("), "polymorphic worker must dispatch through CountedIterApply");
  assert.ok(
    !code.includes("ComposeCountedIntIteratorsSlow"),
    "non-endo polymorphic HOF must NOT emit counted-iterator checks",
  );
  assert.ok(code.includes("SuccCountedIterOuterSlow"), "endo succC combinator must emit fast counted successor");

  const directory = mkdtempSync(join(tmpdir(), "gopurs-counted-poly-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "purescript"));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(join(directory, `purescript/${moduleName}.go`), code);
  writeFileSync(
    join(directory, "main.go"),
    `package main
import (
    "fmt"
    "gopurs/output/gopurs_runtime"
    "gopurs/output/purescript"
)
func main() {
    z := purescript.Get_${moduleName}_zeroPoly()
    o := purescript.Get_${moduleName}_onePoly()
    if z.Type != gopurs_runtime.TypeCountedIntIter || z.IntVal != 0 { panic("zeroPoly not counted 0") }
    if o.Type != gopurs_runtime.TypeCountedIntIter || o.IntVal != 1 { panic("onePoly not counted 1") }
    s2 := gopurs_runtime.Apply(purescript.Get_${moduleName}_succPoly(), o)
    if s2.Type != gopurs_runtime.TypeCountedIntIter || s2.IntVal != 2 { panic("succPoly(onePoly) not counted 2") }
    s5 := purescript.Call_${moduleName}_succLet(4)
    if s5.Type != gopurs_runtime.TypeCountedIntIter || s5.IntVal != 5 { panic("succLet(4) not counted 5") }
    neg := purescript.Call_${moduleName}_repeatPoly(-5)
    if neg.Type != gopurs_runtime.TypeCountedIntIter || neg.IntVal != 0 { panic("n<=0 negative not counted 0") }
    r4 := purescript.Call_${moduleName}_repeatPoly(4)
    addExcl := gopurs_runtime.Func(func(v gopurs_runtime.Value) gopurs_runtime.Value {
        return gopurs_runtime.Str(v.StrVal() + "!")
    })
    if got := gopurs_runtime.Apply2(r4, addExcl, gopurs_runtime.Str("ps")).StrVal(); got != "ps!!!!" {
        panic("unexpected string result: " + got)
    }
    if got := gopurs_runtime.Apply2(r4, gopurs_runtime.IntAddFunc(7), gopurs_runtime.Int(10)).IntVal; got != 38 {
        panic(fmt.Sprintf("unexpected int result: %d", got))
    }
    fmt.Println("poly ok")
}
`,
  );
  const result = spawnSync("go", ["run", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 30_000,
    env: {
      ...process.env,
      GOWORK: "off",
      GOCACHE: process.env.GOCACHE ?? join(tmpdir(), "gopurs-counted-tests-go-cache"),
    },
  });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stdout + result.stderr);
  assert.equal(result.stdout, "poly ok\n");
});

test("counted-iterator DAG combinators fuse arbitrary helper networks with CSE, clamping, and overflow guards", (t) => {
  const metadata = withReboxFields({
    pointerAdtPaths: emptyMap,
    pointerAdtNodes: emptySet,
    pointerAdtLeaves: emptyMap,
    enumAdts: emptySet,
    enumCtors: emptySet,
    elidedCtors: emptySet,
    ctorTypes: emptyMap,
    classDeclsFields: emptyMap,
    globalTypes: emptyMap,
    globalFunctions: emptyMap,
  });
  const tvA = new C.TypeVar("a");
  const polyCb = new C.Func([tvA], tvA);
  const polyIter = new C.Func([polyCb, tvA], tvA);
  const polyProd = new C.Func([intType, polyCb, tvA], tvA);
  const twoParamIter = new C.Func([intType, intType, polyCb, tvA], tvA);
  const binCombTy = new C.Func([polyIter, polyIter, polyCb, tvA], tvA);

  const zero = lambda(polyIter, [1, 2], local(tvA, 2));
  // ZeroOrLess producer: n <= 0 -> zero else \f x -> f (prod (n-1) f x)
  const clampedProd = lambda(
    polyProd,
    [10],
    typed(
      polyIter,
      expr(
        new S.Branch(
          [
            new S.Pair(
              binary(C.Boolean.value, new S.OpIntOrd(S.OpLte.value), local(intType, 10), integer(0)),
              typed(polyIter, variable("zeroDag")),
            ),
          ],
          typed(
            polyIter,
            expr(
              new S.Let(
                Nothing.value,
                11,
                apply(
                  polyIter,
                  typed(polyProd, variable("clamped")),
                  binary(intType, new S.OpIntNum(S.OpSubtract.value), local(intType, 10), integer(1)),
                ),
                lambda(
                  polyIter,
                  [12, 13],
                  apply(tvA, local(polyCb, 12), apply(tvA, local(polyIter, 11), local(polyCb, 12), local(tvA, 13))),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );
  // ZeroExact producer: n == 0 -> zero else \f x -> f (exact (n-1) f x)
  const exactProd = lambda(
    polyProd,
    [20],
    typed(
      polyIter,
      expr(
        new S.Branch(
          [
            new S.Pair(
              binary(C.Boolean.value, new S.OpIntOrd(S.OpEq.value), local(intType, 20), integer(0)),
              typed(polyIter, variable("zeroDag")),
            ),
          ],
          typed(
            polyIter,
            expr(
              new S.Let(
                Nothing.value,
                21,
                apply(
                  polyIter,
                  typed(polyProd, variable("exact")),
                  binary(intType, new S.OpIntNum(S.OpSubtract.value), local(intType, 20), integer(1)),
                ),
                lambda(
                  polyIter,
                  [22, 23],
                  apply(tvA, local(polyCb, 22), apply(tvA, local(polyIter, 21), local(polyCb, 22), local(tvA, 23))),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );
  // Un-inlined mul and add combinators
  const mulComb = lambda(
    binCombTy,
    [30, 31, 32, 33],
    apply(tvA, local(polyIter, 30), apply(polyCb, local(polyIter, 31), local(polyCb, 32)), local(tvA, 33)),
  );
  const addComb = lambda(
    binCombTy,
    [34, 35, 36, 37],
    apply(
      tvA,
      local(polyIter, 34),
      local(polyCb, 36),
      apply(tvA, local(polyIter, 35), local(polyCb, 36), local(tvA, 37)),
    ),
  );
  // Helper 1 (ZeroOrLess + curried Abs): sqClamp n = let a = clamped n; b = clamped n in \f -> \x -> a (b f) x
  const sqClamp = lambda(
    polyProd,
    [40],
    typed(
      polyIter,
      expr(
        new S.Let(
          Nothing.value,
          41,
          apply(polyIter, typed(polyProd, variable("clamped")), local(intType, 40)),
          typed(
            polyIter,
            expr(
              new S.Let(
                Nothing.value,
                42,
                apply(polyIter, typed(polyProd, variable("clamped")), local(intType, 40)),
                lambda(
                  polyIter,
                  [43],
                  lambda(
                    new C.Func([tvA], tvA),
                    [44],
                    apply(
                      tvA,
                      local(polyIter, 41),
                      apply(polyCb, local(polyIter, 42), local(polyCb, 43)),
                      local(tvA, 44),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );
  // Helper 2 (2 Int params + un-inlined mul/add): linComb a b = addComb (mulComb (exact a) (exact b)) (clamped a)
  const linComb = lambda(
    twoParamIter,
    [50, 51],
    apply(
      polyIter,
      typed(binCombTy, variable("addDag")),
      apply(
        polyIter,
        typed(binCombTy, variable("mulDag")),
        apply(polyIter, typed(polyProd, variable("exact")), local(intType, 50)),
        apply(polyIter, typed(polyProd, variable("exact")), local(intType, 51)),
      ),
      apply(polyIter, typed(polyProd, variable("clamped")), local(intType, 50)),
    ),
  );
  // Helper 3 (CSE chain): pow5Exact n = let q = mulDag (exact n) (exact n) in mulDag (mulDag q q) (exact n)
  const pow5Exact = lambda(
    polyProd,
    [60],
    typed(
      polyIter,
      expr(
        new S.Let(
          Nothing.value,
          61,
          apply(
            polyIter,
            typed(binCombTy, variable("mulDag")),
            apply(polyIter, typed(polyProd, variable("exact")), local(intType, 60)),
            apply(polyIter, typed(polyProd, variable("exact")), local(intType, 60)),
          ),
          apply(
            polyIter,
            typed(binCombTy, variable("mulDag")),
            apply(polyIter, typed(binCombTy, variable("mulDag")), local(polyIter, 61), local(polyIter, 61)),
            apply(polyIter, typed(polyProd, variable("exact")), local(intType, 60)),
          ),
        ),
      ),
    ),
  );

  const mod = {
    name: moduleName,
    bindings: [
      { recursive: false, bindings: [new Tuple("zeroDag", zero)] },
      { recursive: true, bindings: [new Tuple("clamped", clampedProd)] },
      { recursive: true, bindings: [new Tuple("exact", exactProd)] },
      {
        recursive: false,
        bindings: [
          new Tuple("mulDag", mulComb),
          new Tuple("addDag", addComb),
          new Tuple("sqClamp", sqClamp),
          new Tuple("linComb", linComb),
          new Tuple("pow5Exact", pow5Exact),
        ],
      },
    ],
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

  const code = CodeGen.translate(metadata)(mod);
  assert.ok(code.includes(`Call_${moduleName}___gopurs_cold_counted_sqClamp`), "sqClamp must emit hot/cold DAG split");
  assert.ok(code.includes(`Call_${moduleName}___gopurs_cold_counted_linComb`), "linComb must emit hot/cold DAG split");
  assert.ok(
    code.includes(`Call_${moduleName}___gopurs_cold_counted_pow5Exact`),
    "pow5Exact must emit hot/cold DAG split",
  );

  const directory = mkdtempSync(join(tmpdir(), "gopurs-counted-dag-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "purescript"));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(join(directory, `purescript/${moduleName}.go`), code);
  writeFileSync(
    join(directory, "main.go"),
    `package main
import (
    "fmt"
    "gopurs/output/gopurs_runtime"
    "gopurs/output/purescript"
)
func main() {
    if v := purescript.Call_${moduleName}_sqClamp(7); v.Type != gopurs_runtime.TypeCountedIntIter || v.IntVal != 49 {
        panic(fmt.Sprintf("sqClamp(7) = %+v", v))
    }
    if v := purescript.Call_${moduleName}_sqClamp(-5); v.Type != gopurs_runtime.TypeCountedIntIter || v.IntVal != 0 {
        panic(fmt.Sprintf("sqClamp(-5) = %+v", v))
    }
    if v := purescript.Call_${moduleName}_linComb(6, 7); v.Type != gopurs_runtime.TypeCountedIntIter || v.IntVal != 48 {
        panic(fmt.Sprintf("linComb(6,7) = %+v", v))
    }
    if v := purescript.Call_${moduleName}_pow5Exact(10); v.Type != gopurs_runtime.TypeCountedIntIter || v.IntVal != 100000 {
        panic(fmt.Sprintf("pow5Exact(10) = %+v", v))
    }
    // Overflow guard: 50000^2 >= 2^31 must fall back to cold without int64 wrap
    ov := purescript.Call_${moduleName}_sqClamp(50000)
    big := uint32(50000)
    expectedOv := int64(int32(big * big))
    if got := gopurs_runtime.Apply2(ov, gopurs_runtime.IntAddFunc(1), gopurs_runtime.Int(0)).IntVal; got != expectedOv {
        panic(fmt.Sprintf("sqClamp(50000) apply = %d, want %d", got, expectedOv))
    }
    fmt.Println("dag ok")
}
`,
  );
  const result = spawnSync("go", ["run", "-race", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 30_000,
    env: {
      ...process.env,
      GOWORK: "off",
      GOCACHE: process.env.GOCACHE ?? join(tmpdir(), "gopurs-counted-tests-go-cache"),
    },
  });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stdout + result.stderr);
  assert.equal(result.stdout, "dag ok\n");
});
