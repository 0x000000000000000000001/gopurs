import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { iterationBindings, loopParameters } from "../../../output/Gopurs.Ast.GoFunctions/index.js";
import { loop } from "../../../output/Gopurs.Opt.Loops.Int32Loops/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { intAdd } from "../../../../gopurs-prelude/src/Data/Semiring.js";
import { intSub } from "../../../../gopurs-prelude/src/Data/Ring.js";
import { intDiv } from "../../../../gopurs-prelude/src/Data/EuclideanRing.js";
import { zshr } from "../../../../gopurs-integers/src/Data/Int/Bits.js";

const i64 = Go.TypeInt64.value;
const variable = (name) => new Go.GoVar(name);
const cast = (name, value) => new Go.GoCall(variable(name), [value]);
const integer = (n) => cast("int64", new Go.GoInt(n));
const call = (name, ...args) => new Go.GoCall(variable(name), args);
const runtime = (name, ...args) => new Go.GoCall(new Go.GoSelector(variable("gopurs_runtime"), name), args);
const binary = (op, left, right) => new Go.GoBinOp(op, left, right);
const n = variable("remaining"),
  seed = variable("seed"),
  step = variable("step");
const params = ["remaining", "seed", "step"].map((name) => new Tuple(name, i64));
const assignSeed = (expr) => new Go.GoMutate("seed_loop", expr);
const again = new Go.GoContinue("again");
const body = (update) => [
  new Go.GoIfElse(binary("==", n, integer(0)), [new Go.GoReturn(seed)], []),
  new Go.GoMutate("remaining_loop", runtime("IntSub", n, integer(1))),
  ...update,
  again,
];
const original = (statements) => new Go.GoFor("again", [...iterationBindings(params), ...statements]);
const optimized = (statements) => loop("again")(params)(i64)(statements);

test("integer loop admission rejects wide assignments, opaque references and nested scopes", () => {
  const add = body([assignSeed(runtime("IntAdd", seed, step))]);
  const code = printGoExpr(optimized(add));
  assert.match(code, /remaining_loop := int32\(remaining_loop\)/);
  assert.match(code, /seed_loop := int32\(seed_loop\)/);
  assert.doesNotMatch(code, /step_loop := int32/);
  assert.match(code, /int64\(int32\(seed_loop\)\)/, "guard the initial accumulator");
  assert.match(code, /return int64\(seed\)/, "widen at the return boundary");

  for (const expr of [
    runtime("IntZshr", seed, step),
    runtime("IntDiv", seed, step),
    call("external", seed),
    integer(4294967295),
  ]) {
    const mixed = printGoExpr(optimized(body([assignSeed(expr)])));
    assert.match(mixed, /remaining_loop := int32/);
    assert.doesNotMatch(mixed, /seed_loop := int32/);
  }
  const branches = body([
    new Go.GoIfElse(
      binary("<", seed, integer(0)),
      [assignSeed(runtime("IntAdd", seed, step))],
      [assignSeed(runtime("IntZshr", seed, step))],
    ),
  ]);
  assert.doesNotMatch(
    printGoExpr(optimized(branches)),
    /seed_loop := int32/,
    "one wide branch invalidates the slot proof",
  );

  for (const unsafe of [
    Go.rawGo("observe(remaining, seed)"),
    new Go.GoAssign("remaining", integer(1)),
    new Go.GoAssign("seed", integer(1)),
    new Go.GoAssign("remaining_loop", integer(1)),
    new Go.GoAssign("seed_loop", integer(1)),
    new Go.GoMutate("remaining", integer(1)),
    new Go.GoMutate("seed", integer(1)),
    call("observe", variable("remaining_loop"), variable("seed_loop")),
    call("save", new Go.GoFuncLit([], [], seed, i64)),
    new Go.GoFor("nested", [new Go.GoContinue("nested")]),
    new Go.GoContinue("outer"),
    new Go.GoRecordDict(new Go.TypeRecord([]), []),
  ]) {
    // Shadowing just one parameter can leave the other admissible. Require
    // that the affected parameter is never narrowed, or that the whole loop
    // is rejected when the AST form/scope is unknown.
    const statements = [unsafe, ...add];
    const rendered = printGoExpr(optimized(statements));
    if (unsafe instanceof Go.GoAssign || unsafe instanceof Go.GoMutate) {
      const name = unsafe.value0.replace(/_loop$/, "");
      assert.ok(!rendered.includes(`${name}_loop := int32`), rendered);
    } else assert.equal(rendered, printGoExpr(original(statements)));
  }
  const noBackedge = [new Go.GoReturn(seed)];
  assert.equal(printGoExpr(optimized(noBackedge)), printGoExpr(original(noBackedge)));
  assert.equal(printGoExpr(loop("again")(params)(Go.TypeValue.value)(add)), printGoExpr(original(add)));
});

test("native loops preserve signed overflow, wide entry/exit values and operand effects against JS", (t) => {
  const scenarios = [
    { name: "Add", update: [assignSeed(runtime("IntAdd", seed, step))], next: (s, d) => intAdd(s)(d) },
    { name: "Subtract", update: [assignSeed(runtime("IntSub", seed, step))], next: (s, d) => intSub(s)(d) },
    {
      name: "Branch",
      update: [
        new Go.GoIfElse(
          binary("<", seed, integer(0)),
          [assignSeed(runtime("IntSub", seed, step))],
          [assignSeed(runtime("IntAdd", seed, step))],
        ),
      ],
      next: (s, d) => (s < 0 ? intSub(s)(d) : intAdd(s)(d)),
    },
    { name: "Unsigned", update: [assignSeed(runtime("IntZshr", seed, step))], next: (s, d) => zshr(s)(d) | 0 },
    { name: "Division", update: [assignSeed(runtime("IntDiv", seed, step))], next: (s, d) => intDiv(s)(d) },
    {
      name: "WideBranch",
      update: [
        new Go.GoIfElse(
          binary("<", seed, integer(0)),
          [assignSeed(runtime("IntAdd", seed, step))],
          [assignSeed(runtime("IntZshr", seed, step))],
        ),
      ],
      next: (s, d) => (s < 0 ? intAdd(s)(d) : zshr(s)(d) | 0),
    },
    {
      name: "ConstantOverflow",
      update: [assignSeed(runtime("IntAdd", integer(2147483647), integer(1)))],
      next: () => intAdd(2147483647)(1),
    },
    { name: "UnsignedLiteral", update: [assignSeed(integer(4294967295))], next: () => 4294967295 },
    {
      name: "AddUnsignedLiteral",
      update: [assignSeed(runtime("IntAdd", seed, integer(4294967295)))],
      next: (s) => intAdd(s)(4294967295),
    },
    {
      name: "CompareUnsignedLiteral",
      update: [
        new Go.GoIfElse(
          binary("<", seed, integer(4294967295)),
          [assignSeed(runtime("IntAdd", seed, integer(1)))],
          [assignSeed(runtime("IntSub", seed, integer(1)))],
        ),
      ],
      next: (s) => (s < 4294967295 ? intAdd(s)(1) : intSub(s)(1)),
    },
    {
      name: "Effects",
      update: [assignSeed(runtime("IntAdd", call("left", seed), call("right", step)))],
      next: (s, d) => intAdd(s)(d),
      effects: true,
    },
    { name: "Simultaneous", update: [assignSeed(runtime("IntAdd", seed, n))], next: (s, d, count) => intAdd(s)(count) },
    {
      name: "WideComparison",
      update: [
        new Go.GoIfElse(
          binary("<", seed, step),
          [assignSeed(runtime("IntAdd", seed, integer(1)))],
          [assignSeed(runtime("IntSub", seed, integer(1)))],
        ),
      ],
      next: (s, d) => (s < d ? intAdd(s)(1) : intSub(s)(1)),
    },
  ];
  const definitions = [];
  const cases = [];
  const seeds = [-2147483648, -2147483647, -1, 0, 1, 2147483647, 2147483648, 4294967295, 4294967296];
  const steps = [-2147483648, -3, -1, 0, 1, 2147483647, 2147483648, 4294967295];
  for (const scenario of scenarios) {
    const statements = body(scenario.update);
    for (const [prefix, value] of [
      ["Before", original(statements)],
      ["After", optimized(statements)],
    ]) {
      definitions.push(
        printGoDecl(
          new Go.GoFunctionDecl({
            name: { owner: "generated/Probe", name: prefix + scenario.name },
            params: loopParameters(params),
            result: i64,
            body: value,
          }),
        ),
      );
    }
    for (const count of [0, 1, 2, 7, 4294967297, -4294967295]) {
      for (const initial of seeds)
        for (const delta of steps) {
          let remaining = count,
            value = initial,
            visits = 0;
          const seen = [];
          while (remaining !== 0) {
            assert.ok(visits++ < 20, "bounded oracle inputs");
            if (scenario.effects) seen.push(value, delta);
            value = scenario.next(value, delta, remaining);
            remaining = intSub(remaining)(1);
          }
          cases.push(
            `{"${scenario.name}", ${count}, ${initial}, ${delta}, ${value}, ` +
              `"${scenario.effects ? "LR".repeat(visits) : ""}", []int64{${seen.join(",")}}}`,
          );
        }
    }
  }
  const directory = process.env.GOPURS_INT32_TEST_OUTPUT ?? mkdtempSync(join(tmpdir(), "gopurs-int32-loops-"));
  if (!process.env.GOPURS_INT32_TEST_OUTPUT) t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(
    join(directory, "loops.go"),
    `package loops
import "gopurs/output/gopurs_runtime"
var order string
var seen []int64
func left(v int64) int64 { order += "L"; seen = append(seen, v); return v }
func right(v int64) int64 { order += "R"; seen = append(seen, v); return v }
${definitions.join("\n")}
`,
  );
  writeFileSync(
    join(directory, "loops_test.go"),
    `package loops
import ("testing"; "slices")
func TestLoopsAgainstJS(t *testing.T) {
    functions := map[string][2]func(int64,int64,int64)int64{
        ${scenarios.map((s) => `"${s.name}": {Before${s.name}, After${s.name}},`).join("\n")}
    }
    for _, c := range []struct {
        name string; n, seed, step, want int64; order string; seen []int64
    }{${cases.join(",\n")}} {
        for path, f := range functions[c.name] {
            order = ""; seen = nil
            got := f(c.n, c.seed, c.step)
            if got != c.want || order != c.order || !slices.Equal(seen,c.seen) {
                t.Fatalf("%s path=%d n=%d seed=%d step=%d: got %d want %d; effects %q %v want %q %v",
                    c.name,path,c.n,c.seed,c.step,got,c.want,order,seen,c.order,c.seen)
            }
        }
    }
    t.Log("${cases.length} JS oracle cases, before and after")
}
`,
  );
  const result = spawnSync("go", ["test", "-race", "-count=1", "-v", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 120_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stdout + result.stderr);
  assert.match(result.stdout, /--- PASS: TestLoopsAgainstJS/);
  if (process.env.GOPURS_INT32_TEST_OUTPUT)
    writeFileSync(join(directory, "go-test.log"), result.stdout + result.stderr);
});

test("Int32Loops promotes branch-temporary slots and hoists invariant Value array representations", (t) => {
  const idx = variable("index");
  const rem = variable("remaining");
  const acc = variable("checksum");
  const loopParams = ["remaining", "index", "checksum"].map((name) => new Tuple(name, i64));
  const stmts = [
    new Go.GoIfElse(binary("==", rem, integer(0)), [new Go.GoReturn(acc)], []),
    Go.rawGo("var __t2 int64"),
    Go.rawGo("{"),
    new Go.GoIfElse(
      binary("==", runtime("IntAdd", idx, integer(1)), variable("size")),
      [new Go.GoMutate("__t2", integer(0)), Go.rawGo("goto end_branch_2")],
      [],
    ),
    Go.rawGo("}"),
    Go.rawGo("{"),
    new Go.GoMutate("__t2", runtime("IntAdd", idx, integer(1))),
    Go.rawGo("}"),
    Go.rawGo("end_branch_2:"),
    new Go.GoAssign("arr_alias", variable("source")),
    new Go.GoMutate("remaining_loop", runtime("IntSub", rem, integer(1))),
    new Go.GoMutate("index_loop", variable("__t2")),
    new Go.GoMutate(
      "checksum_loop",
      runtime(
        "IntAdd",
        acc,
        new Go.GoSelector(runtime("ArrayAccess", variable("arr_alias"), cast("int", idx)), "IntVal"),
      ),
    ),
    again,
  ];
  const code = printGoExpr(loop("again")(loopParams)(i64)(stmts));
  assert.match(code, /index_loop := int32\(index_loop\)/, "branch temporary slot must promote index to int32");
  assert.match(
    code,
    /\(source\.Type\) == \(gopurs_runtime\.TypeInt32Array\)/,
    "invariant Value array must hoist TypeInt32Array",
  );
  assert.match(
    code,
    /\(source\.Type\) == \(gopurs_runtime\.TypeIntArray\)/,
    "invariant Value array must hoist TypeIntArray",
  );
  assert.match(code, /\(source\.Type\) == \(gopurs_runtime\.TypeArray\)/, "invariant Value array must hoist TypeArray");
  assert.match(code, /\(__gopurs_hoisted_source\)\[int\(/, "hoisted loop must index typed slice directly");
  assert.doesNotMatch(
    code,
    /IntAdd\(\(__gopurs_hoisted_source\)/,
    "runtime index load must not wrap in IntAdd(..., 0)",
  );

  // Execute across TypeInt32Array, TypeIntArray, TypeArray, and non-array (count == 0) fallback.
  const directory = mkdtempSync(join(tmpdir(), "gopurs-int32-hoist-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(
    join(directory, "hoist_test.go"),
    `package hoist
import ("testing"; "gopurs/output/gopurs_runtime")
func hoistedSum(source gopurs_runtime.Value, size int64, remaining_loop int64, index_loop int64, checksum_loop int64) int64 {
${code}
}
func refSum(vals []int64, count, start int64) int64 {
    rem, idx, acc := count, start, int64(0)
    sz := int64(len(vals))
    for rem != 0 {
        next := gopurs_runtime.IntAdd(idx, 1)
        if next == sz { next = 0 }
        acc = gopurs_runtime.IntAdd(acc, vals[idx])
        idx = next
        rem = gopurs_runtime.IntSub(rem, 1)
    }
    return acc
}
func TestHoistedArrayReads(t *testing.T) {
    vals := []int64{0, 1, -1, 2147483647, -2147483648, 42, -99, 1234567}
    i32 := make([]int32, len(vals))
    boxed := make([]gopurs_runtime.Value, len(vals))
    for i, v := range vals { i32[i] = int32(v); boxed[i] = gopurs_runtime.Int(v) }
    reprs := []gopurs_runtime.Value{
        gopurs_runtime.Int32Array(i32),
        gopurs_runtime.IntArray(vals),
        gopurs_runtime.Array(boxed),
    }
    for _, count := range []int64{0, 1, 7, 25, 1000} {
        for _, start := range []int64{0, 3, 7} {
            want := refSum(vals, count, start)
            for k, src := range reprs {
                if got := hoistedSum(src, int64(len(vals)), count, start, 0); got != want {
                    t.Fatalf("repr=%d count=%d start=%d: got %d want %d", k, count, start, got, want)
                }
            }
        }
    }
    // Non-array value with count == 0 must take fallback without dereferencing UnsafePtr.
    if got := hoistedSum(gopurs_runtime.Int(99), 8, 0, 0, 77); got != 77 {
        t.Fatalf("non-array zero-count fallback: got %d want 77", got)
    }
}
`,
  );
  const res = spawnSync("go", ["test", "-race", "-count=1", "-v", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 60_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.ifError(res.error);
  assert.equal(res.status, 0, res.stdout + res.stderr);
  assert.match(res.stdout, /--- PASS: TestHoistedArrayReads/);
});

test("Int32Loops scalarizes nested native records, preserves simultaneous updates and proves non-negative div/mod", (t) => {
  const innerTy = new Go.TypeRecord([new Tuple("e", i64), new Tuple("f", i64)]);
  const midTy = new Go.TypeRecord([new Tuple("c", i64), new Tuple("d", innerTy)]);
  const deepTy = new Go.TypeRecord([new Tuple("a", i64), new Tuple("b", midTy)]);
  const r = variable("r");
  const field = (obj, k) => new Go.GoRecordFieldAccess(obj, k);
  const deepParams = [new Tuple("remaining", i64), new Tuple("r", deepTy)];
  const deepStmts = [
    Go.rawGo("var __t0 " + Go.goTypeToStr(deepTy)),
    Go.rawGo("{"),
    new Go.GoIfElse(binary("==", n, integer(0)), [new Go.GoMutate("__t0", r), Go.rawGo("goto end_branch_0")], []),
    Go.rawGo("}"),
    Go.rawGo("{"),
    new Go.GoMutate("remaining_loop", runtime("IntSub", n, integer(1))),
    new Go.GoMutate(
      "r_loop",
      new Go.GoRecordUpdateNative(deepTy, r, [
        new Tuple("a", runtime("IntAdd", field(r, "a"), integer(1))),
        new Tuple(
          "b",
          new Go.GoRecordUpdateNative(midTy, field(r, "b"), [
            new Tuple("c", runtime("IntAdd", field(field(r, "b"), "c"), integer(2))),
            new Tuple(
              "d",
              new Go.GoRecordUpdateNative(innerTy, field(field(r, "b"), "d"), [
                new Tuple("e", runtime("IntAdd", field(field(field(r, "b"), "d"), "e"), integer(3))),
                new Tuple(
                  "f",
                  runtime("IntAdd", field(field(field(r, "b"), "d"), "f"), runtime("IntModPos64", n, integer(5))),
                ),
              ]),
            ),
          ]),
        ),
      ]),
    ),
    again,
    Go.rawGo("}"),
    Go.rawGo("end_branch_0:"),
    new Go.GoReturn(variable("__t0")),
  ];
  const deepCode = printGoExpr(loop("again")(deepParams)(deepTy)(deepStmts));
  assert.match(deepCode, /\(uint64\(remaining_loop\)\) <= \(2147483647\)/);
  assert.match(deepCode, /r_rf_0_loop := int32\(r_loop\.P_a\)/);
  assert.match(deepCode, /r_rf_3_loop := int32\(r_loop\.P_b\.P_d\.P_f\)/);
  assert.match(deepCode, /int32\(\(uint32\(remaining\)\) % \(uint32\(5\)\)\)/);
  assert.doesNotMatch(deepCode, /return func\(/, "fast path must emit direct block without closure IIFE");
  assert.doesNotMatch(
    deepCode.split("} else {")[0],
    /clone :=/,
    "nested record updates must be scalarized in fast path",
  );

  // Simultaneous cross-field swap + untouched wide int64 leaf + String leaf.
  const mixTy = new Go.TypeRecord([
    new Tuple("x", i64),
    new Tuple("y", i64),
    new Tuple("tag", Go.TypeString.value),
    new Tuple("untouched", i64),
  ]);
  const mixParams = [new Tuple("remaining", i64), new Tuple("r", mixTy)];
  const mixStmts = [
    new Go.GoIfElse(binary("<=", n, integer(0)), [new Go.GoReturn(r)], []),
    new Go.GoMutate("remaining_loop", runtime("IntSub", n, integer(1))),
    new Go.GoMutate(
      "r_loop",
      new Go.GoRecordUpdateNative(mixTy, r, [
        new Tuple("x", field(r, "y")),
        new Tuple("y", runtime("IntAdd", field(r, "x"), runtime("IntDivPos64", n, integer(3)))),
      ]),
    ),
    again,
  ];
  const mixCode = printGoExpr(loop("again")(mixParams)(mixTy)(mixStmts));
  assert.match(mixCode, /r_rf_0_loop := int32\(r_loop\.P_x\)/);
  assert.match(mixCode, /r_rf_1_loop := int32\(r_loop\.P_y\)/);
  assert.doesNotMatch(mixCode, /r_rf_3_loop := int32/, "untouched Int64 leaf must not add an int32 guard");
  assert.match(mixCode, /int32\(\(uint32\(remaining\)\) \/ \(uint32\(3\)\)\)/);

  // Count-up non-negative loop with mod/div.
  const upParams = [new Tuple("remaining", i64), new Tuple("seed", i64)];
  const upStmts = [
    new Go.GoIfElse(binary(">=", n, integer(50)), [new Go.GoReturn(seed)], []),
    new Go.GoMutate("remaining_loop", runtime("IntAdd", n, integer(3))),
    new Go.GoMutate("seed_loop", runtime("IntAdd", seed, runtime("IntModPos64", n, integer(7)))),
    again,
  ];
  const upCode = printGoExpr(loop("again")(upParams)(i64)(upStmts));
  assert.match(upCode, /\(uint64\(remaining_loop\)\) <= \(2147483647\)/);
  assert.match(upCode, /int32\(\(uint32\(remaining\)\) % \(uint32\(7\)\)\)/);

  const directory = mkdtempSync(join(tmpdir(), "gopurs-int32-rec-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  const deepDecl = printGoDecl(
    new Go.GoFunctionDecl({
      name: { owner: "generated/Probe", name: "DeepAfter" },
      params: loopParameters(deepParams),
      result: deepTy,
      body: loop("again")(deepParams)(deepTy)(deepStmts),
    }),
  );
  const deepOrig = printGoDecl(
    new Go.GoFunctionDecl({
      name: { owner: "generated/Probe", name: "DeepBefore" },
      params: loopParameters(deepParams),
      result: deepTy,
      body: new Go.GoFor("again", [...iterationBindings(deepParams), ...deepStmts]),
    }),
  );
  const mixDecl = printGoDecl(
    new Go.GoFunctionDecl({
      name: { owner: "generated/Probe", name: "MixAfter" },
      params: loopParameters(mixParams),
      result: mixTy,
      body: loop("again")(mixParams)(mixTy)(mixStmts),
    }),
  );
  const mixOrig = printGoDecl(
    new Go.GoFunctionDecl({
      name: { owner: "generated/Probe", name: "MixBefore" },
      params: loopParameters(mixParams),
      result: mixTy,
      body: new Go.GoFor("again", [...iterationBindings(mixParams), ...mixStmts]),
    }),
  );
  const upDecl = printGoDecl(
    new Go.GoFunctionDecl({
      name: { owner: "generated/Probe", name: "UpAfter" },
      params: loopParameters(upParams),
      result: i64,
      body: loop("again")(upParams)(i64)(upStmts),
    }),
  );
  const upOrig = printGoDecl(
    new Go.GoFunctionDecl({
      name: { owner: "generated/Probe", name: "UpBefore" },
      params: loopParameters(upParams),
      result: i64,
      body: new Go.GoFor("again", [...iterationBindings(upParams), ...upStmts]),
    }),
  );
  writeFileSync(
    join(directory, "rec_test.go"),
    `package rec
import ("testing"; "gopurs/output/gopurs_runtime")
${deepOrig}
${deepDecl}
${mixOrig}
${mixDecl}
${upOrig}
${upDecl}
func TestRecordAndNonNegLoops(t *testing.T) {
    for _, count := range []int64{0, 1, 5, 17, 1000} {
        for _, base := range []int64{-2147483648, -7, 0, 2147483647, 4294967295} {
            in := ${Go.goTypeToStr(deepTy)}{base, ${Go.goTypeToStr(midTy)}{base, ${Go.goTypeToStr(innerTy)}{base, base}}}
            if got, want := DeepAfter(count, in), DeepBefore(count, in); got != want {
                t.Fatalf("Deep(%d, %d): got %+v want %+v", count, base, got, want)
            }
        }
    }
    for _, count := range []int64{-5, -1, 0, 1, 2, 10, 40} {
        for _, x := range []int64{-2147483648, -3, 0, 17, 2147483647, 4294967295} {
            in := ${Go.goTypeToStr(mixTy)}{x, x + 5, "keep", 4294967295}
            if got, want := MixAfter(count, in), MixBefore(count, in); got != want {
                t.Fatalf("Mix(%d, %d): got %+v want %+v", count, x, got, want)
            }
        }
    }
    for _, start := range []int64{-10, -3, -1, 0, 1, 7, 49, 50, 100} {
        for _, s := range []int64{-5, 0, 2147483647, 4294967295} {
            if got, want := UpAfter(start, s), UpBefore(start, s); got != want {
                t.Fatalf("Up(%d, %d): got %d want %d", start, s, got, want)
            }
        }
    }
}
`,
  );
  const res = spawnSync("go", ["test", "-race", "-count=1", "-v", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 60_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.ifError(res.error);
  assert.equal(res.status, 0, res.stdout + res.stderr);
  assert.match(res.stdout, /--- PASS: TestRecordAndNonNegLoops/);
});
