import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import * as ValueArrayLoops from "../../../output/Gopurs.Opt.Loops.ValueArrayLoops/index.js";

function runGoProgram(t, mainSource) {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-valarr-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(dir, "gopurs_runtime/runtime.go"), runtimeGoCode);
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

const mkDecl = (name, params, result, body) =>
  new Go.GoFunctionDecl({
    name: generated("TestMod")(name),
    params,
    result,
    body,
  });

test("ValueArrayLoops: Int64 read-only ranged callee rewrites BorrowIntArray callers and handles all array representations", (t) => {
  const sumSym = generated("TestMod")("Call_TestMod_sumInts");
  const sumDecl = mkDecl(
    "Call_TestMod_sumInts",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("acc", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)])),
      new Go.GoForRange("_, v := range xs", [
        new Go.GoMutate("acc", new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoVar("v"))),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  );

  const callerDecl = mkDecl(
    "Call_TestMod_caller",
    [new Tuple("v", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoCall(new Go.GoRef(new SymbolReference(sumSym)), [
          new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "BorrowIntArray"), [new Go.GoVar("v")]),
        ]),
      ),
    ]),
  );

  const outDecls = ValueArrayLoops.optimizeDecls("TestMod")([sumDecl, callerDecl]);
  const printed = outDecls.map(printGoDecl).join("\n");
  assert.match(printed, /Call_TestMod_sumInts___gopurs_valarr_0/, "must emit entry dispatcher");
  assert.match(printed, /Call_TestMod_sumInts___gopurs_valarr_0_i32/, "must emit single-loop int32 helper");
  assert.match(printed, /Call_TestMod_sumInts___gopurs_valarr_0_val/, "must emit single-loop Value helper");

  const out = runGoProgram(
    t,
    `package main
import (
	"fmt"
	gopurs_runtime "gopurs/output/gopurs_runtime"
)
${printed}
func main() {
	a32 := gopurs_runtime.Int32Array([]int32{10, -3, 7})
	a64 := gopurs_runtime.IntArray([]int64{100, 200, 1<<40})
	aval := gopurs_runtime.Array([]gopurs_runtime.Value{gopurs_runtime.Int(5), gopurs_runtime.Int(9)})
	empty := gopurs_runtime.Array(nil)
	fmt.Printf("%d %d %d %d\\n",
		Call_TestMod_caller(a32),
		Call_TestMod_caller(a64),
		Call_TestMod_caller(aval),
		Call_TestMod_caller(empty))
}
`,
  );
  assert.equal(out, `14 ${300 + 2 ** 40} 14 0`);
});

test("ValueArrayLoops: 2-field scalar record callee rewrites unboxArray callers and handles Record2Int32, Record2, and heterogeneous fallback", (t) => {
  const recTy = new Go.TypeRecord([new Tuple("a", Go.TypeInt64.value), new Tuple("b", Go.TypeInt64.value)]);
  const sumRecSym = generated("TestMod")("Call_TestMod_sumPairs");
  const sumRecDecl = mkDecl(
    "Call_TestMod_sumPairs",
    [new Tuple("ps", new Go.TypeNativeArray(recTy))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("acc", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)])),
      new Go.GoForRange("_, p := range ps", [
        new Go.GoMutate(
          "acc",
          new Go.GoBinOp(
            "+",
            new Go.GoVar("acc"),
            new Go.GoBinOp(
              "+",
              new Go.GoBinOp("*", new Go.GoRecordFieldAccess(new Go.GoVar("p"), "a"), new Go.GoInt(10)),
              new Go.GoRecordFieldAccess(new Go.GoVar("p"), "b"),
            ),
          ),
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  );

  // Structured unboxArray IIFE matching GoConversions.unboxArray for scalar TypeRecord
  const unboxRecExpr = new Go.GoCall(
    new Go.GoFuncBlock(
      [],
      [
        new Go.GoAssign("_ua_src", new Go.GoVar("v")),
        new Go.GoAssign(
          "_ua_arr",
          new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "ArrayValues"), [new Go.GoVar("_ua_src")]),
        ),
        Go.rawGo(`_ua_out := make([]${Go.goTypeToStr(recTy)}, len(_ua_arr))\n/* hoisted fast path placeholder */`),
        new Go.GoForRange("_ua_i, _ua_v := range _ua_arr", [
          new Go.GoMutate("_ua_out[_ua_i]", new Go.GoCall(new Go.GoVar("unboxPair"), [new Go.GoVar("_ua_v")])),
        ]),
        new Go.GoReturn(new Go.GoVar("_ua_out")),
      ],
      new Go.TypeNativeArray(recTy),
    ),
    [],
  );

  const callerDecl = mkDecl(
    "Call_TestMod_callPairs",
    [new Tuple("v", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([new Go.GoReturn(new Go.GoCall(new Go.GoRef(new SymbolReference(sumRecSym)), [unboxRecExpr]))]),
  );

  const outDecls = ValueArrayLoops.optimizeDecls("TestMod")([sumRecDecl, callerDecl]);
  const printed = outDecls.map(printGoDecl).join("\n");
  assert.match(printed, /Call_TestMod_sumPairs___gopurs_valarr_0_r2i32/, "must emit TypeRecord2Int32 helper");
  assert.match(printed, /Call_TestMod_sumPairs___gopurs_valarr_0_rec/, "must emit TypeRecord2 helper");
  assert.match(printed, /Call_TestMod_sumPairs___gopurs_valarr_0_fb/, "must emit fallback helper");

  const out = runGoProgram(
    t,
    `package main
import (
	"fmt"
	gopurs_runtime "gopurs/output/gopurs_runtime"
)
func unboxPair(v gopurs_runtime.Value) struct{ P_a int64; P_b int64 } {
	return struct{ P_a int64; P_b int64 }{
		P_a: gopurs_runtime.RecordGet(v, "a").IntVal,
		P_b: gopurs_runtime.RecordGet(v, "b").IntVal,
	}
}
${printed}
func main() {
	k2 := gopurs_runtime.InternRecordKeys2("a", "b")
	k2rev := gopurs_runtime.InternRecordKeys2("b", "a")
	// 1. Homogeneous TypeRecord2Int32
	r2i32 := gopurs_runtime.Array([]gopurs_runtime.Value{
		gopurs_runtime.RecordShape2(k2, gopurs_runtime.Int(2), gopurs_runtime.Int(3)),
		gopurs_runtime.RecordShape2(k2, gopurs_runtime.Int(4), gopurs_runtime.Int(5)),
	})
	// 2. Homogeneous TypeRecord2 (outside int32 forces RecordData2)
	big := int64(1 << 40)
	r2big := gopurs_runtime.Array([]gopurs_runtime.Value{
		gopurs_runtime.RecordShape2(k2, gopurs_runtime.Int(1), gopurs_runtime.Int(big)),
	})
	// 3. Heterogeneous mixed key orders (forces fallback)
	mixed := gopurs_runtime.Array([]gopurs_runtime.Value{
		gopurs_runtime.RecordShape2(k2, gopurs_runtime.Int(1), gopurs_runtime.Int(2)),
		gopurs_runtime.RecordShape2(k2rev, gopurs_runtime.Int(9), gopurs_runtime.Int(3)),
	})
	fmt.Printf("%d %d %d\\n", Call_TestMod_callPairs(r2i32), Call_TestMod_callPairs(r2big), Call_TestMod_callPairs(mixed))
}
`,
  );
  assert.equal(out, `68 ${10 + 2 ** 40} 51`);
});

test("ValueArrayLoops: fail-closed when callee mutates, escapes, or uses parameter in raw Go", () => {
  const mutSym = generated("TestMod")("Call_TestMod_mutator");
  const mutDecl = mkDecl(
    "Call_TestMod_mutator",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoForRange("i, v := range xs", [
        new Go.GoMutate("xs[i]", new Go.GoBinOp("+", new Go.GoVar("v"), new Go.GoInt(1))),
      ]),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  );

  const escSym = generated("TestMod")("Call_TestMod_escaper");
  const escDecl = mkDecl(
    "Call_TestMod_escaper",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([new Go.GoReturn(new Go.GoCall(new Go.GoVar("sink"), [new Go.GoVar("xs")]))]),
  );

  const caller = mkDecl(
    "Call_TestMod_callBoth",
    [new Tuple("v", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoBinOp(
          "+",
          new Go.GoCall(new Go.GoRef(new SymbolReference(mutSym)), [
            new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "BorrowIntArray"), [new Go.GoVar("v")]),
          ]),
          new Go.GoCall(new Go.GoRef(new SymbolReference(escSym)), [
            new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "BorrowIntArray"), [new Go.GoVar("v")]),
          ]),
        ),
      ),
    ]),
  );

  const outDecls = ValueArrayLoops.optimizeDecls("TestMod")([mutDecl, escDecl, caller]);
  const printed = outDecls.map(printGoDecl).join("\n");
  assert.doesNotMatch(printed, /___gopurs_valarr_/, "mutating or escaping callees must fail closed");
});

test("TailReturnPass: flattens nested loop IIFEs safely and fails closed on shadowing, outer goto, or early return", () => {
  // Positive: return IntModPos64(func() { tmp := func() { for ...; return acc }(); return tmp }(), 1000003)
  const innerLoop = new Go.GoFuncLit(
    [],
    [
      new Go.GoAssign("acc", new Go.GoInt(0)),
      new Go.GoForRange("_, x := range xs", [
        new Go.GoMutate("acc", new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoVar("x"))),
      ]),
    ],
    new Go.GoVar("acc"),
    Go.TypeInt64.value,
  );
  const outerIIFE = new Go.GoFuncLit(
    [],
    [new Go.GoAssign("res", new Go.GoCall(innerLoop, []))],
    new Go.GoVar("res"),
    Go.TypeInt64.value,
  );
  const posDecl = mkDecl(
    "Call_TestMod_nestedLoop",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    new Go.GoReturn(
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "IntModPos64"), [
        new Go.GoCall(outerIIFE, []),
        new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(1000003)]),
      ]),
    ),
  );
  const posGo = printGoDecl(posDecl);
  assert.doesNotMatch(posGo, /func\(\) int64/, "nested loop IIFEs should be flattened out");
  assert.match(posGo, /for _, x := range xs/, "loop body should remain at top level");
  assert.match(posGo, /return gopurs_runtime\.IntModPos64\(res, int64\(1000003\)\)/, "outer return call preserved");

  // Negative 1: variable inside IIFE shadows function parameter -> must NOT flatten
  const shadowIIFE = new Go.GoFuncLit(
    [],
    [
      new Go.GoAssign("xs", new Go.GoInt(1)),
      new Go.GoForRange("_, x := range ys", [
        new Go.GoMutate("xs", new Go.GoBinOp("+", new Go.GoVar("xs"), new Go.GoVar("x"))),
      ]),
    ],
    new Go.GoVar("xs"),
    Go.TypeInt64.value,
  );
  const shadowDecl = mkDecl(
    "Call_TestMod_shadowParam",
    [new Tuple("xs", Go.TypeInt64.value), new Tuple("ys", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("r", new Go.GoCall(shadowIIFE, [])),
      new Go.GoReturn(new Go.GoBinOp("+", new Go.GoVar("r"), new Go.GoVar("xs"))),
    ]),
  );
  assert.match(printGoDecl(shadowDecl), /func\(\) int64/, "parameter-shadowing IIFE must fail closed");

  // Negative 2: early return inside IIFE assigned to a binding -> must NOT flatten
  const earlyRetIIFE = new Go.GoFuncLit(
    [],
    [
      new Go.GoForRange("_, x := range xs", [
        new Go.GoIfElse(
          new Go.GoBinOp(">", new Go.GoVar("x"), new Go.GoInt(0)),
          [new Go.GoReturn(new Go.GoVar("x"))],
          [],
        ),
      ]),
    ],
    new Go.GoInt(0),
    Go.TypeInt64.value,
  );
  const earlyDecl = mkDecl(
    "Call_TestMod_earlyRet",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("r", new Go.GoCall(earlyRetIIFE, [])),
      new Go.GoReturn(new Go.GoBinOp("+", new Go.GoVar("r"), new Go.GoInt(1))),
    ]),
  );
  assert.match(printGoDecl(earlyDecl), /func\(\) int64/, "early-return IIFE must fail closed");

  // Negative 3: outer goto in enclosing function -> must NOT flatten (avoids goto-over-decl)
  const gotoDecl = mkDecl(
    "Call_TestMod_outerGoto",
    [new Tuple("flag", Go.TypeBool.value), new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoIfElse(new Go.GoVar("flag"), [Go.rawGo("goto done")], []),
      new Go.GoAssign("r", new Go.GoCall(innerLoop, [])),
      new Go.GoReturn(new Go.GoVar("r")),
      Go.rawGo("done:"),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  );
  assert.match(printGoDecl(gotoDecl), /func\(\) int64/, "outer goto must fail closed");
});

test("Runtime: IntModPos64, IntModPos32, and ExtractIntFn preserve exact Euclidean and closure semantics", (t) => {
  const out = runGoProgram(
    t,
    `package main
import (
	"fmt"
	"math"
	gopurs_runtime "gopurs/output/gopurs_runtime"
)
func main() {
	// Test IntModPos64 across negative, zero, <b, [b..4b), >=4b, >MaxInt32, MinInt64, MaxInt64
	divs := []int64{1, 2, 3, 5, 7, 13, 17, 1000003, 0x3fffffff, 2147483647}
	baseVals := []int64{math.MinInt64, -1<<40, math.MinInt32, -1000004, -1000003, -7, -1, 0, 1, 2, math.MaxInt32, int64(1)<<40, math.MaxInt64}
	for _, b := range divs {
		vals := append([]int64{}, baseVals...)
		for _, k := range []int64{-4, -3, -2, -1, 1, 2, 3, 4} {
			vals = append(vals, k*b-1, k*b, k*b+1)
		}
		for _, a := range vals {
			got := gopurs_runtime.IntModPos64(a, b)
			want := gopurs_runtime.IntMod(a, b)
			if got != want {
				panic(fmt.Sprintf("IntModPos64(%d, %d) = %d, want %d", a, b, got, want))
			}
		}
	}
	// Test IntModPos32 across full int32 edge cases
	divs32 := []int32{1, 2, 3, 5, 7, 13, 17, 1000003, math.MaxInt32}
	vals32 := []int32{math.MinInt32, -1000004, -1000003, -7, -1, 0, 1, 2, 6, 7, 8, 1000002, 1000003, 1000004, math.MaxInt32}
	for _, b := range divs32 {
		for _, a := range vals32 {
			got := int64(gopurs_runtime.IntModPos32(a, b))
			want := gopurs_runtime.IntMod(int64(a), int64(b))
			if got != want {
				panic(fmt.Sprintf("IntModPos32(%d, %d) = %d, want %d", a, b, got, want))
			}
		}
	}
	// Test ExtractIntFn on Func, IntAddFunc, and MakeIntFnChain
	f1 := gopurs_runtime.ExtractIntFn(gopurs_runtime.Func(func(v gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(v.IntVal * 3 + 1)
	}))
	f2 := gopurs_runtime.ExtractIntFn(gopurs_runtime.MakeIntFnChain(nil, []func(int64) int64{
		func(x int64) int64 { return x + 5 },
		func(x int64) int64 { return x * 2 },
	}))
	fmt.Printf("ok %d %d\\n", f1(10), f2(10))
}
`,
  );
  assert.equal(out, "ok 31 30");
});
