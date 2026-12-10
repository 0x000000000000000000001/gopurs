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
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as RecursiveEtaExpand from "../../../output/Gopurs.Opt.Calls.RecursiveEtaExpand/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import * as TailReturnPass from "../../../output/Gopurs.Opt.Calls.TailReturnPass/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const e = (syn) => new NeutralExpr(syn);
const typed = (ty, x) => e(new S.Typed(ty, x));
const local = (name, lvl) => e(new S.Local(name ? new Just(name) : Nothing.value, lvl));
const mvar = (mod, name) => e(new S.Var(new C.Qualified(new Just(mod), name)));
const app = (fn, args) => e(new S.App(fn, args));
const abs = (params, body) => e(new S.Abs(params, body));
const letE = (name, lvl, rhs, body) => e(new S.Let(name ? new Just(name) : Nothing.value, lvl, rhs, body));
const litInt = (n) => typed(C.Int.value, e(new S.Lit(new C.LitInt(n))));
const op2 = (op, a, b) => e(new S.PrimOp(new S.Op2(op, a, b)));
const intAdd = (a, b) => typed(C.Int.value, op2(new S.OpIntNum(S.OpAdd.value), a, b));
const intSub = (a, b) => typed(C.Int.value, op2(new S.OpIntNum(S.OpSubtract.value), a, b));
const intEq = (a, b) => typed(C.Boolean.value, op2(new S.OpIntOrd(S.OpEq.value), a, b));
const intGt = (a, b) => typed(C.Boolean.value, op2(new S.OpIntOrd(S.OpGt.value), a, b));
const boolNot = (x) => typed(C.Boolean.value, e(new S.PrimOp(new S.Op1(S.OpBooleanNot.value, x))));

const baseMetadata = withReboxFields({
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

function mkMod(name, bindings) {
  return {
    name,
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

function runGoSnippet(t, files, mainSource) {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-eta-control-passes-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "purescript"), { recursive: true });
  mkdirSync(join(dir, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(dir, "gopurs_runtime/runtime.go"), runtimeGoCode);
  for (const [name, content] of Object.entries(files)) {
    writeFileSync(join(dir, "purescript", name), content);
  }
  writeFileSync(join(dir, "main.go"), mainSource);
  const res = spawnSync("go", ["run", "."], {
    cwd: dir,
    encoding: "utf8",
    timeout: 30_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.equal(res.status, 0, `go run failed:\nstdout:\n${res.stdout}\nstderr:\n${res.stderr}`);
  return res.stdout.trim();
}

test("RecursiveEtaExpand peels unreferenced wrappers out of mutually-recursive groups and keeps referenced ones", () => {
  const fnTy = new C.Func([C.Int.value], new C.Func([C.Int.value], C.Int.value));
  // Mutual group where `f u` and `g u` bind an intermediate Let before returning `\n -> ...`
  // (the exact curried-arity shape produced by parser/monad combinators).
  // Neither calls the wrapper after promotion, so `f` and `g` wrappers peel into non-recursive bindings.
  const fExpr = typed(
    fnTy,
    abs(
      [new Tuple(new Just("u"), 0)],
      letE(
        "u1",
        10,
        intAdd(local("u", 0), litInt(1)),
        typed(
          new C.Func([C.Int.value], C.Int.value),
          abs(
            [new Tuple(new Just("n"), 1)],
            e(
              new S.Branch(
                [new S.Pair(intEq(local("n", 1), litInt(0)), local("u1", 10))],
                app(mvar("SplitMod", "g"), [local("u", 0), intSub(local("n", 1), litInt(1))]),
              ),
            ),
          ),
        ),
      ),
    ),
  );
  const gExpr = typed(
    fnTy,
    abs(
      [new Tuple(new Just("u"), 2)],
      letE(
        "u2",
        11,
        intAdd(local("u", 2), litInt(2)),
        typed(
          new C.Func([C.Int.value], C.Int.value),
          abs(
            [new Tuple(new Just("n"), 3)],
            e(
              new S.Branch(
                [new S.Pair(intEq(local("n", 3), litInt(0)), local("u2", 11))],
                intAdd(litInt(1), app(mvar("SplitMod", "f"), [local("u", 2), intSub(local("n", 3), litInt(1))])),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  const optimized = RecursiveEtaExpand.optimize(
    mkMod("SplitMod", [{ recursive: true, bindings: [new Tuple("f", fExpr), new Tuple("g", gExpr)] }]),
  );
  const recGroups = optimized.bindings.filter((g) => g.recursive);
  const nonRecNames = optimized.bindings.filter((g) => !g.recursive).flatMap((g) => g.bindings.map((b) => b.value0));
  assert.equal(recGroups.length, 1);
  const recNames = recGroups[0].bindings.map((b) => b.value0);
  assert.ok(
    recNames.every((n) => n.includes("__gopurs_eta_")),
    `expected only eta workers in rec group, got ${recNames}`,
  );
  assert.ok(
    nonRecNames.includes("f") && nonRecNames.includes("g"),
    `expected f and g wrappers peeled out, got ${nonRecNames}`,
  );

  // Negative case: if a peer still references an unpromoted member (`h`), `h` stays in the recursive group.
  const hTy = new C.Func([C.Int.value], C.Int.value);
  const hExpr = typed(
    hTy,
    abs(
      [new Tuple(new Just("k"), 4)],
      e(
        new S.Branch(
          [new S.Pair(intEq(local("k", 4), litInt(0)), litInt(0))],
          app(mvar("SplitMod", "f"), [litInt(0), intSub(local("k", 4), litInt(1))]),
        ),
      ),
    ),
  );
  const fCallsH = typed(
    fnTy,
    abs(
      [new Tuple(new Just("u"), 0)],
      letE(
        "u1",
        10,
        intAdd(local("u", 0), litInt(1)),
        typed(
          new C.Func([C.Int.value], C.Int.value),
          abs(
            [new Tuple(new Just("n"), 1)],
            e(
              new S.Branch(
                [new S.Pair(intEq(local("n", 1), litInt(0)), local("u1", 10))],
                intAdd(litInt(1), app(mvar("SplitMod", "h"), [intSub(local("n", 1), litInt(1))])),
              ),
            ),
          ),
        ),
      ),
    ),
  );
  const opt2 = RecursiveEtaExpand.optimize(
    mkMod("SplitMod", [{ recursive: true, bindings: [new Tuple("f", fCallsH), new Tuple("h", hExpr)] }]),
  );
  const rec2 = opt2.bindings.filter((g) => g.recursive).flatMap((g) => g.bindings.map((b) => b.value0));
  assert.ok(rec2.includes("h"), `referenced peer h must stay in rec group, got ${rec2}`);
  assert.ok(!rec2.includes("f"), `unreferenced wrapper f must peel out, got ${rec2}`);
});

test("RecursiveEtaExpand beta-reduces bare lambdas inside LetRec but never sinks Let-wrapped work into loops", (t) => {
  // Positive: bare lambda used inside a LetRec loop is beta-reduced (no ___gopurs_lifted_ helper).
  const stepTy = new C.Func([C.Int.value], C.Int.value);
  const loopTy = new C.Func([C.Int.value, C.Int.value], C.Int.value);
  const bareStep = typed(stepTy, abs([new Tuple(new Just("x"), 10)], intAdd(local("x", 10), litInt(3))));
  const goBody = e(
    new S.Branch(
      [new S.Pair(intEq(local("n", 2), litInt(0)), local("acc", 3))],
      app(local("go", 1), [intSub(local("n", 2), litInt(1)), app(local("step", 0), [local("acc", 3)])]),
    ),
  );
  const positiveFn = typed(
    new C.Func([C.Int.value], C.Int.value),
    abs(
      [new Tuple(new Just("k"), 4)],
      letE(
        "step",
        0,
        bareStep,
        e(
          new S.LetRec(
            1,
            [new Tuple("go", typed(loopTy, abs([new Tuple(new Just("n"), 2), new Tuple(new Just("acc"), 3)], goBody)))],
            app(local("go", 1), [local("k", 4), litInt(0)]),
          ),
        ),
      ),
    ),
  );

  // Negative: Let-wrapped lambda (`let work = Probe.tick 1 in \x -> work + x`) MUST evaluate `Probe.tick` ONCE,
  // not once per iteration of `go`.
  const wrappedStep = letE(
    "work",
    20,
    typed(C.Int.value, app(mvar("Probe", "tick"), [litInt(5)])),
    typed(stepTy, abs([new Tuple(new Just("x"), 21)], intAdd(local("x", 21), local("work", 20)))),
  );
  const goBody2 = e(
    new S.Branch(
      [new S.Pair(intEq(local("n", 23), litInt(0)), local("acc", 24))],
      app(local("go2", 22), [intSub(local("n", 23), litInt(1)), app(local("step2", 19), [local("acc", 24)])]),
    ),
  );
  const negativeFn = typed(
    new C.Func([C.Int.value], C.Int.value),
    abs(
      [new Tuple(new Just("k"), 25)],
      letE(
        "step2",
        19,
        wrappedStep,
        e(
          new S.LetRec(
            22,
            [
              new Tuple(
                "go2",
                typed(loopTy, abs([new Tuple(new Just("n"), 23), new Tuple(new Just("acc"), 24)], goBody2)),
              ),
            ],
            app(local("go2", 22), [local("k", 25), litInt(0)]),
          ),
        ),
      ),
    ),
  );

  const code = CodeGen.translate(baseMetadata)(
    mkMod("BareLam", [
      { recursive: false, bindings: [new Tuple("pos", positiveFn)] },
      { recursive: false, bindings: [new Tuple("neg", negativeFn)] },
    ]),
  );
  assert.doesNotMatch(code, /___gopurs_lifted_/, "bare lambda inside loop must be beta-reduced, not lifted");
  assert.doesNotMatch(code, /___gopurs_localrec_/, "single-call direct TCO loop must be inlined");

  const out = runGoSnippet(
    t,
    {
      "BareLam.go": code,
      "Probe.go": `package purescript
import "gopurs/output/gopurs_runtime"
var TickCalls int64
func Get_Probe_tick() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v gopurs_runtime.Value) gopurs_runtime.Value {
		TickCalls++
		return v
	})
}
`,
    },
    `package main
import (
	"fmt"
	p "gopurs/output/purescript"
)
func main() {
	r1 := p.Call_BareLam_pos(4)
	r2 := p.Call_BareLam_neg(4)
	fmt.Printf("%d %d %d\\n", r1, r2, p.TickCalls)
}
`,
  );
  assert.equal(out, "12 20 1", "Let-wrapped work must execute once (TickCalls=1), not per loop iteration");
});

test("ControlExprs emits complementary if/else without Fail and keeps Fail for non-complementary branches", (t) => {
  const compFn = typed(
    new C.Func([C.Boolean.value, C.Int.value], C.Int.value),
    abs(
      [new Tuple(new Just("flag"), 0), new Tuple(new Just("x"), 1)],
      e(
        new S.Branch(
          [
            new S.Pair(boolNot(local("flag", 0)), intAdd(local("x", 1), litInt(10))),
            new S.Pair(local("flag", 0), intAdd(local("x", 1), litInt(20))),
          ],
          e(new S.Fail("Failed pattern match")),
        ),
      ),
    ),
  );

  const nonCompFn = typed(
    new C.Func([C.Int.value], C.Int.value),
    abs(
      [new Tuple(new Just("x"), 2)],
      e(
        new S.Branch(
          [
            new S.Pair(intEq(local("x", 2), litInt(1)), litInt(100)),
            new S.Pair(intEq(local("x", 2), litInt(2)), litInt(200)),
          ],
          e(new S.Fail("Failed pattern match")),
        ),
      ),
    ),
  );

  const code = CodeGen.translate(baseMetadata)(
    mkMod("CompBranch", [
      { recursive: false, bindings: [new Tuple("comp", compFn)] },
      { recursive: false, bindings: [new Tuple("nonComp", nonCompFn)] },
    ]),
  );
  const compDecl = code.slice(
    code.indexOf("func Call_CompBranch_comp("),
    code.indexOf("func Call_CompBranch_nonComp("),
  );
  const nonCompDecl = code.slice(code.indexOf("func Call_CompBranch_nonComp("));

  assert.match(compDecl, /\} else \{/, "complementary 2-branch match must emit clean if/else");
  assert.doesNotMatch(compDecl, /gopurs_runtime\.Fail/, "complementary 2-branch match must omit unreachable Fail");
  assert.doesNotMatch(compDecl, /var __t\d+|end_branch_/, "tail complementary branch must eliminate temp and label");
  assert.match(nonCompDecl, /gopurs_runtime\.Fail/, "non-complementary match must preserve Fail fallback");

  const out = runGoSnippet(
    t,
    { "CompBranch.go": code },
    `package main
import (
	"fmt"
	p "gopurs/output/purescript"
)
func main() {
	fmt.Printf("%d %d %d %d\\n", p.Call_CompBranch_comp(false, 5), p.Call_CompBranch_comp(true, 5), p.Call_CompBranch_nonComp(1), p.Call_CompBranch_nonComp(2))
}
`,
  );
  assert.equal(out, "15 25 100 200");
});

test("Single-call direct TCO LetRec inlines loop, while multi-call and non-tail LetRec stay out-of-line", (t) => {
  const loopTy = new C.Func([C.Int.value, C.Int.value], C.Int.value);
  const mkGo = (lvl, nLvl, aLvl) =>
    typed(
      loopTy,
      abs(
        [new Tuple(new Just("n"), nLvl), new Tuple(new Just("acc"), aLvl)],
        e(
          new S.Branch(
            [new S.Pair(intEq(local("n", nLvl), litInt(0)), local("acc", aLvl))],
            app(local("go", lvl), [intSub(local("n", nLvl), litInt(1)), intAdd(local("acc", aLvl), local("n", nLvl))]),
          ),
        ),
      ),
    );

  // Positive: single-call TCO loop capturing outer local `bias` -> inlined directly with no helper function!
  const singleCall = typed(
    new C.Func([C.Int.value, C.Int.value], C.Int.value),
    abs(
      [new Tuple(new Just("n0"), 0), new Tuple(new Just("bias"), 1)],
      e(
        new S.LetRec(
          2,
          [
            new Tuple(
              "go",
              typed(
                loopTy,
                abs(
                  [new Tuple(new Just("n"), 3), new Tuple(new Just("acc"), 4)],
                  e(
                    new S.Branch(
                      [new S.Pair(intEq(local("n", 3), litInt(0)), intAdd(local("acc", 4), local("bias", 1)))],
                      app(local("go", 2), [intSub(local("n", 3), litInt(1)), intAdd(local("acc", 4), local("n", 3))]),
                    ),
                  ),
                ),
              ),
            ),
          ],
          app(local("go", 2), [local("n0", 0), litInt(0)]),
        ),
      ),
    ),
  );

  // Negative 1: called twice in body -> must NOT duplicate loop inline!
  const doubleCall = typed(
    new C.Func([C.Int.value], C.Int.value),
    abs(
      [new Tuple(new Just("n0"), 10)],
      e(
        new S.LetRec(
          11,
          [new Tuple("go", mkGo(11, 12, 13))],
          intAdd(
            app(local("go", 11), [local("n0", 10), litInt(0)]),
            app(local("go", 11), [local("n0", 10), litInt(1)]),
          ),
        ),
      ),
    ),
  );

  // Negative 2: non-tail recursion (tree-like `go (n-1) + go (n-2)`) -> must NOT inline!
  const nonTailTy = new C.Func([C.Int.value], C.Int.value);
  const nonTail = typed(
    nonTailTy,
    abs(
      [new Tuple(new Just("k"), 20)],
      e(
        new S.LetRec(
          21,
          [
            new Tuple(
              "fib",
              typed(
                nonTailTy,
                abs(
                  [new Tuple(new Just("m"), 22)],
                  e(
                    new S.Branch(
                      [new S.Pair(intGt(litInt(2), local("m", 22)), local("m", 22))],
                      intAdd(
                        app(local("fib", 21), [intSub(local("m", 22), litInt(1))]),
                        app(local("fib", 21), [intSub(local("m", 22), litInt(2))]),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ],
          app(local("fib", 21), [local("k", 20)]),
        ),
      ),
    ),
  );

  const code = CodeGen.translate(baseMetadata)(
    mkMod("InlineLoops", [
      { recursive: false, bindings: [new Tuple("single", singleCall)] },
      { recursive: false, bindings: [new Tuple("double", doubleCall)] },
      { recursive: false, bindings: [new Tuple("nonTail", nonTail)] },
    ]),
  );
  const singleStart = code.indexOf("func Call_InlineLoops_single(");
  const singleNext = code.indexOf("\nfunc ", singleStart + 1);
  const singleDecl = code.slice(singleStart, singleNext === -1 ? code.length : singleNext);
  assert.match(singleDecl, /for \{/, "single-call capturing TCO loop must inline directly");
  assert.doesNotMatch(
    singleDecl,
    /Call_local_|___gopurs_localrec_|var __loop_res_/,
    "inlined single-call tail loop must eliminate helper and result temp",
  );

  const doubleDecl = code.slice(code.indexOf("func Call_InlineLoops_double("));
  assert.doesNotMatch(
    doubleDecl,
    /for \{/,
    "double-called loop must call shared out-of-line worker instead of duplicating its loop",
  );

  const out = runGoSnippet(
    t,
    { "InlineLoops.go": code },
    `package main
import (
	"fmt"
	p "gopurs/output/purescript"
)
func main() {
	fmt.Printf("%d %d %d\\n", p.Call_InlineLoops_single(5, 100), p.Call_InlineLoops_double(5), p.Call_InlineLoops_nonTail(7))
}
`,
  );
  assert.equal(out, "115 31 13");
});

test("TailReturnPass eliminates nested tail temps and preserves non-tail temps and inner closure returns", () => {
  // Positive: nested tail branches with __t1 / __t2 -> direct returns, zero temps/labels.
  const nestedTail = new Go.GoBlock([
    Go.rawGo("var __t2 int64"),
    new Go.GoIfElse(
      Go.rawGo("x > 0"),
      [
        Go.rawGo("var __t1 int64"),
        new Go.GoIfElse(
          Go.rawGo("x > 10"),
          [new Go.GoMutate("__t1", new Go.GoInt(1))],
          [new Go.GoMutate("__t1", new Go.GoInt(2))],
        ),
        new Go.GoMutate("__t2", new Go.GoVar("__t1")),
      ],
      [new Go.GoMutate("__t2", new Go.GoInt(3))],
    ),
    new Go.GoReturn(new Go.GoVar("__t2")),
  ]);
  const optNested = printGoDecl(
    new Go.GoFunctionDecl({
      name: generated("T", "Call_T_nested"),
      params: [new Tuple("x", Go.TypeInt64.value)],
      result: Go.TypeInt64.value,
      body: TailReturnPass.optimize(nestedTail),
    }),
  );
  assert.doesNotMatch(optNested, /var __t\d+/, "nested tail temps must be eliminated");
  assert.match(optNested, /return 1/);
  assert.match(optNested, /return 2/);
  assert.match(optNested, /return 3/);

  // Negative 1: non-tail temp read in expression after branch (`__t1 + 1`) must be preserved.
  const nonTail = new Go.GoBlock([
    Go.rawGo("var __t1 int64"),
    new Go.GoIfElse(
      Go.rawGo("x > 0"),
      [new Go.GoMutate("__t1", new Go.GoInt(10))],
      [new Go.GoMutate("__t1", new Go.GoInt(20))],
    ),
    new Go.GoReturn(new Go.GoBinOp("+", new Go.GoVar("__t1"), new Go.GoInt(1))),
  ]);
  const optNonTail = printGoDecl(
    new Go.GoFunctionDecl({
      name: generated("T", "Call_T_nonTail"),
      params: [new Tuple("x", Go.TypeInt64.value)],
      result: Go.TypeInt64.value,
      body: TailReturnPass.optimize(nonTail),
    }),
  );
  assert.match(optNonTail, /var __t1 int64/, "non-tail temp read in return expression must stay intact");

  // Negative 2: temp captured inside nested GoFuncBlock must NOT be rewritten.
  const captured = new Go.GoBlock([
    Go.rawGo("var __t1 int64"),
    new Go.GoAssign("f", new Go.GoFuncBlock([], [new Go.GoReturn(new Go.GoVar("__t1"))], Go.TypeInt64.value)),
    new Go.GoMutate("__t1", new Go.GoCall(new Go.GoVar("f"), [])),
    new Go.GoReturn(new Go.GoVar("__t1")),
  ]);
  const optCaptured = printGoDecl(
    new Go.GoFunctionDecl({
      name: generated("T", "Call_T_captured"),
      params: [],
      result: Go.TypeInt64.value,
      body: TailReturnPass.optimize(captured),
    }),
  );
  assert.match(optCaptured, /var __t1 int64/, "temp referenced inside nested closure must not be eliminated");
});
