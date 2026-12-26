import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { empty as emptyMap } from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { application } from "../../../output/Gopurs.Codegen.CallExprs/index.js";
import { StmtEmpty, flattenStmts } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as Core from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as Syntax from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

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

const context = () => ({
  metadata,
  codegenStateRef: Ref.new({ declarations: [], globalId: 0, reboxPairs: emptySet })(),
  depth: 0,
  modNameStr: "Probe",
  recVars: [],
  moduleFunctions: emptyMap,
  liftedLocals: emptyMap,
  inlineLoops: emptyMap,
  directEffects: emptyMap,
  localEqDicts: emptyMap,
  localExprTypes: emptyMap,
  unusedModuleArgs: emptyMap,
  bound: emptyMap,
  tcoIdent: Nothing.value,
  loopCtx: [],
  options: { isTail: false, inEffectBlock: false },
  mbExpectedExprType: Nothing.value,
  mbExpectedGoType: Nothing.value,
});

const variable = (name, mod = Nothing.value) => new TcoExpr(null, new Syntax.Var(new Core.Qualified(mod, name)));

const unsafeClampOracle = (n) => {
  if (!Number.isFinite(n)) return 0;
  if (n >= 2147483647) return 2147483647;
  if (n <= -2147483648) return -2147483648;
  return n | 0;
};

test("NumericOps Data.Int.{round,floor,ceil} and embedded STArrayPushAll match PureScript semantics", (t) => {
  const translateArg = (_ctx) => (nextId) => (expr) => {
    const syn = expr.value1;
    assert.ok(syn instanceof Syntax.Var);
    assert.equal(syn.value0.value1, "x");
    return { stmts: StmtEmpty.value, expr: new Go.GoVar("x"), exprType: Go.TypeFloat64.value, nextId };
  };

  const decls = [];
  for (const [psName, runtimeHelper] of [
    ["round", "IntRound"],
    ["floor", "IntFloor"],
    ["ceil", "IntCeil"],
  ]) {
    const ctx = context();
    const callExpr = new TcoExpr(
      null,
      new Syntax.App(variable(psName, new Just("Data.Int")), [variable("x")]),
    );
    const res = application(translateArg)(ctx)(0)(callExpr);
    assert.equal(res.exprType, Go.TypeInt64.value);
    const body = [...flattenStmts(res.stmts), new Go.GoReturn(res.expr)].map(printGoExpr).join("\n");
    assert.match(body, new RegExp(`gopurs_runtime\\.${runtimeHelper}\\(x\\)`));
    decls.push(`func call_${psName}(x float64) int64 {\n${body}\n}`);
  }

  const samples = [
    ["math.NaN()", Number.NaN],
    ["math.Inf(1)", Number.POSITIVE_INFINITY],
    ["math.Inf(-1)", Number.NEGATIVE_INFINITY],
    ["math.Copysign(0, -1)", -0.0],
    ["0.0", 0.0],
    ["-0.5", -0.5],
    ["-0.1", -0.1],
    ["0.5", 0.5],
    ["-1.5", -1.5],
    ["1.5", 1.5],
    ["2147483646.5", 2147483646.5],
    ["2147483647.0", 2147483647.0],
    ["2147483648.0", 2147483648.0],
    ["-2147483647.5", -2147483647.5],
    ["-2147483648.0", -2147483648.0],
    ["-2147483649.0", -2147483649.0],
    ["1e20", 1e20],
    ["-1e20", -1e20],
    ["math.MaxFloat64", Number.MAX_VALUE],
    ["-math.MaxFloat64", -Number.MAX_VALUE],
  ];

  const casesGo = samples
    .map(
      ([goExpr, jsVal]) =>
        `{${JSON.stringify(goExpr)}, ${goExpr}, ${unsafeClampOracle(Math.round(jsVal))}, ${unsafeClampOracle(Math.floor(jsVal))}, ${unsafeClampOracle(Math.ceil(jsVal))}}`,
    )
    .join(",\n\t\t");

  const directory = mkdtempSync(join(tmpdir(), "gopurs-int-clamp-pushall-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(
    join(directory, "probe_test.go"),
    `package probe_test

import (
	"math"
	"testing"
	"gopurs/output/gopurs_runtime"
)

${decls.join("\n\n")}

func TestIntClampLoweringParity(t *testing.T) {
	cases := []struct {
		label string
		in    float64
		round int64
		floor int64
		ceil  int64
	}{
		${casesGo},
	}
	for _, tc := range cases {
		if got := call_round(tc.in); got != tc.round {
			t.Fatalf("round(%s) = %d, want %d", tc.label, got, tc.round)
		}
		if got := call_floor(tc.in); got != tc.floor {
			t.Fatalf("floor(%s) = %d, want %d", tc.label, got, tc.floor)
		}
		if got := call_ceil(tc.in); got != tc.ceil {
			t.Fatalf("ceil(%s) = %d, want %d", tc.label, got, tc.ceil)
		}
	}
}

func TestEmbeddedSTArrayPushAllStaysUnboxed(t *testing.T) {
	for _, n := range []int{1, 16, 17, 100, 1024} {
		xs := make([]int64, n)
		for i := range xs {
			xs[i] = int64(i)
		}
		st := gopurs_runtime.STArrayNew()
		if gotLen := gopurs_runtime.STArrayPushAll(gopurs_runtime.IntArray(xs), st); gotLen != int64(n) {
			t.Fatalf("n=%d: pushAll len=%d, want %d", n, gotLen, n)
		}
		frozen := gopurs_runtime.STArrayUnsafeFreeze(st)
		if frozen.Type != gopurs_runtime.TypeIntArray {
			t.Fatalf("n=%d: frozen.Type=%d, want TypeIntArray (%d)", n, frozen.Type, gopurs_runtime.TypeIntArray)
		}
	}
}
`,
  );

  const result = spawnSync("go", ["test", "-race", "-count=1", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 60_000,
    env: { ...process.env, GOMAXPROCS: "2" },
  });
  assert.equal(result.status, 0, `${result.stdout}\n${result.stderr}`);
});
