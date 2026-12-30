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
import * as Ref from "../../../output/Effect.Ref/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { boxGoExpr } from "../../../output/Gopurs.Ast.GoConversions/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { application, uncurriedApplication } from "../../../output/Gopurs.Codegen.CallExprs/index.js";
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
const typed = (ty, val) => new TcoExpr(null, new Syntax.Typed(ty, val));

test("curried Data.Array.index, Data.Array.unsafeIndex, and uncurried unsafeIndexImpl avoid ArrayValues across types and IEEE-754 edge values", (t) => {
  const recordType = new Core.Record(new Core.Row([new Tuple("k", Core.Int.value)], Nothing.value));
  const nativeRecord = new Go.TypeRecord([new Tuple("k", Go.TypeInt64.value)]);
  const specs = [
    {
      name: "IntNative",
      core: Core.Int.value,
      go: Go.TypeInt64.value,
      srcGo: new Go.TypeNativeArray(Go.TypeInt64.value),
    },
    { name: "IntBoxed", core: Core.Int.value, go: Go.TypeInt64.value, srcGo: Go.TypeValue.value },
    {
      name: "NumNative",
      core: Core.Number.value,
      go: Go.TypeFloat64.value,
      srcGo: new Go.TypeNativeArray(Go.TypeFloat64.value),
    },
    { name: "NumBoxed", core: Core.Number.value, go: Go.TypeFloat64.value, srcGo: Go.TypeValue.value },
    {
      name: "StrNative",
      core: Core.String.value,
      go: Go.TypeString.value,
      srcGo: new Go.TypeNativeArray(Go.TypeString.value),
    },
    {
      name: "BoolNative",
      core: Core.Boolean.value,
      go: Go.TypeBool.value,
      srcGo: new Go.TypeNativeArray(Go.TypeBool.value),
    },
    { name: "RecNative", core: recordType, go: nativeRecord, srcGo: new Go.TypeNativeArray(nativeRecord) },
  ];

  const decls = [];
  for (const spec of specs) {
    const mkTranslator = () => (_ctx) => (nextId) => (expr) => {
      const syn = expr.value1;
      assert.ok(syn instanceof Syntax.Var);
      const name = syn.value0.value1;
      if (name === "xs") return { stmts: StmtEmpty.value, expr: new Go.GoVar("xs"), exprType: spec.srcGo, nextId };
      if (name === "i")
        return { stmts: StmtEmpty.value, expr: new Go.GoVar("i"), exprType: Go.TypeInt64.value, nextId };
      if (name === "dict")
        return { stmts: StmtEmpty.value, expr: new Go.GoVar("dict"), exprType: Go.TypeValue.value, nextId };
      assert.fail(`unexpected var: ${name}`);
    };

    const arrArg = typed(new Core.Array(spec.core), variable("xs"));
    const idxArg = variable("i");

    // 1. Curried Data.Array.index xs i
    {
      const ctx = context();
      const callExpr = new TcoExpr(null, new Syntax.App(variable("index", new Just("Data.Array")), [arrArg, idxArg]));
      const res = application(mkTranslator())(ctx)(0)(callExpr);
      const body = [...flattenStmts(res.stmts), new Go.GoReturn(res.expr)].map(printGoExpr).join("\n");
      assert.doesNotMatch(body, /ArrayValues|Call_Data_Array_index/, `safe${spec.name} must not copy array`);
      decls.push(
        `func safe${spec.name}(xs ${Go.goTypeToStr(spec.srcGo)}, i int64) ${Go.goTypeToStr(res.exprType)} {\n${body}\n}`,
      );
    }

    // 2. Curried Data.Array.unsafeIndex dict xs i
    {
      const ctx = context();
      const callExpr = new TcoExpr(
        null,
        new Syntax.App(variable("unsafeIndex", new Just("Data.Array")), [variable("dict"), arrArg, idxArg]),
      );
      const res = application(mkTranslator())(ctx)(0)(callExpr);
      const boxed = boxGoExpr(ctx.codegenStateRef)("Probe")(res.expr)(res.exprType);
      const body = [...flattenStmts(res.stmts), new Go.GoReturn(boxed)].map(printGoExpr).join("\n");
      assert.doesNotMatch(
        body,
        /ArrayValues|Call_Data_Array_unsafeIndex/,
        `unsafeCurried${spec.name} must not copy array`,
      );
      decls.push(
        `func unsafeCurried${spec.name}(dict gopurs_runtime.Value, xs ${Go.goTypeToStr(spec.srcGo)}, i int64) gopurs_runtime.Value {\n${body}\n}`,
      );
    }

    // 3. Uncurried Data.Array.unsafeIndexImpl xs i
    {
      const ctx = context();
      const fn = variable("unsafeIndexImpl", new Just("Data.Array"));
      const callExpr = new TcoExpr(null, new Syntax.UncurriedApp(fn, [arrArg, idxArg]));
      const res = uncurriedApplication(mkTranslator())(ctx)(0)(callExpr)(fn)([arrArg, idxArg]);
      const boxed = boxGoExpr(ctx.codegenStateRef)("Probe")(res.expr)(res.exprType);
      const body = [...flattenStmts(res.stmts), new Go.GoReturn(boxed)].map(printGoExpr).join("\n");
      assert.doesNotMatch(
        body,
        /ArrayValues|Call_Data_Array_unsafeIndex/,
        `unsafeUncurried${spec.name} must not copy array`,
      );
      decls.push(
        `func unsafeUncurried${spec.name}(xs ${Go.goTypeToStr(spec.srcGo)}, i int64) gopurs_runtime.Value {\n${body}\n}`,
      );
    }
  }

  const directory = mkdtempSync(join(tmpdir(), "gopurs-curried-index-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  const kField = Go.recordFieldName("k");
  writeFileSync(
    join(directory, "main.go"),
    `package main
import ("fmt"; "math"; "runtime"; "gopurs/output/gopurs_runtime")
var sink gopurs_runtime.Value
var sinkI struct{V0 int64; V1 bool}
${decls.join("\n")}
func allocBytes(f func()) float64 {
  f()
  var b, a runtime.MemStats
  runtime.ReadMemStats(&b)
  const reps = 2000
  for i := 0; i < reps; i++ { f() }
  runtime.ReadMemStats(&a)
  return float64(a.TotalAlloc - b.TotalAlloc) / reps
}
func main() {
  negZero := math.Copysign(0, -1)
  nums := []float64{math.NaN(), negZero, math.Inf(1), math.Inf(-1), 2.5}
  numsBoxed := gopurs_runtime.FloatArray(nums)
  if !math.IsNaN(safeNumNative(nums, 0).V0) || !safeNumNative(nums, 0).V1 { panic("NaN native safe") }
  if !math.Signbit(safeNumNative(nums, 1).V0) || safeNumNative(nums, 1).V0 != 0 { panic("-0.0 native safe") }
  if !math.IsInf(safeNumBoxed(numsBoxed, 2).V0, 1) || !math.IsInf(safeNumBoxed(numsBoxed, 3).V0, -1) { panic("Inf boxed safe") }
  if safeNumNative(nums, -1).V1 || safeNumNative(nums, 5).V1 { panic("oob safe") }
  if !math.Signbit(unsafeCurriedNumNative(gopurs_runtime.Value{}, nums, 1).FloatVal()) { panic("-0.0 unsafe curried") }
  if !math.IsNaN(unsafeUncurriedNumBoxed(numsBoxed, 0).FloatVal()) { panic("NaN unsafe uncurried") }
  strs := []string{"a", "b"}
  if safeStrNative(strs, 1).V0 != "b" || unsafeCurriedStrNative(gopurs_runtime.Value{}, strs, 0).StrVal() != "a" { panic("str") }
  bools := []bool{true, false}
  if !safeBoolNative(bools, 0).V0 || unsafeUncurriedBoolNative(bools, 1).BoolVal() { panic("bool") }
  recs := []${Go.goTypeToStr(nativeRecord)}{{${kField}: 41}, {${kField}: 42}}
  if safeRecNative(recs, 1).V0.${kField} != 42 { panic("rec") }
  // Constant allocation bytes independent of slice length (16 vs 16384).
  for _, n := range []int{16, 16384} {
    xs := make([]int64, n)
    for i := range xs { xs[i] = int64(i * 3) }
    bx := gopurs_runtime.IntArray(xs)
    c1 := allocBytes(func() { sinkI = safeIntNative(xs, int64(n/2)) })
    c2 := allocBytes(func() { sink = unsafeCurriedIntNative(gopurs_runtime.Value{}, xs, int64(n/2)) })
    c3 := allocBytes(func() { sink = unsafeCurriedIntBoxed(gopurs_runtime.Value{}, bx, int64(n/2)) })
    if c1 > 128 || c2 > 128 || c3 > 128 {
      panic(fmt.Sprintf("n=%d allocs too high: safe=%.1f unsafeNat=%.1f unsafeBox=%.1f", n, c1, c2, c3))
    }
  }
  fmt.Println("curried array index ok")
}
`,
  );
  const result = spawnSync("go", ["run", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 60_000,
    env: { ...process.env, GOWORK: "off", GOTOOLCHAIN: "local" },
  });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stdout + result.stderr);
  assert.equal(result.stdout.trim(), "curried array index ok");
});
