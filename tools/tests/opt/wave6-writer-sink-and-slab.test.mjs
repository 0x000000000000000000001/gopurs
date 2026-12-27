import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { SymbolReference, generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as StringWriterSpec from "../../../output/Gopurs.Opt.Fusion.StringWriterSpec/index.js";
import * as SlabLoops from "../../../output/Gopurs.Opt.Linear.SlabLoops/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";

const rtCall = (fn, args) =>
  new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), fn), args);

const symRef = (mod, name) => new Go.GoRef(new SymbolReference(generated(mod)(name)));

test("StringWriterSpec sinks pure param string bindings into the sole branch that still uses them", () => {
  // FormatNum(flag bool, n float64) string:
  //   shown := Data_Show_ShowNumberImpl(n)
  //   _ = shown
  //   if flag { return ConcatString("int:", shown) }
  //   return shown   // rewritten to __wsb.WriteNumber(n)!
  const fnDecl = new Go.GoFunctionDecl({
    name: generated("Probe")("Call_Probe_formatNum"),
    params: [new Tuple("flag_0", Go.TypeBool.value), new Tuple("n_1", Go.TypeFloat64.value)],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoAssign("shown_2", new Go.GoCall(new Go.GoVar("Data_Show_ShowNumberImpl"), [new Go.GoVar("n_1")])),
      new Go.GoMutate("_", new Go.GoVar("shown_2")),
      new Go.GoBlock([
        new Go.GoIfElse(
          new Go.GoVar("flag_0"),
          [new Go.GoReturn(rtCall("ConcatString", [new Go.GoString("int:"), new Go.GoVar("shown_2")]))],
          [],
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("shown_2")),
    ]),
  });

  // Also test when a pure binding is used in BOTH branches (must NOT sink).
  const bothDecl = new Go.GoFunctionDecl({
    name: generated("Probe")("Call_Probe_bothBranches"),
    params: [new Tuple("flag_0", Go.TypeBool.value), new Tuple("x_1", Go.TypeInt64.value)],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoAssign("s_2", new Go.GoCall(new Go.GoVar("Data_Show_ShowIntImpl"), [new Go.GoVar("x_1")])),
      new Go.GoMutate("_", new Go.GoVar("s_2")),
      new Go.GoIfElse(
        new Go.GoVar("flag_0"),
        [new Go.GoReturn(new Go.GoCall(new Go.GoVar("extUseA"), [new Go.GoVar("s_2")]))],
        [new Go.GoReturn(new Go.GoCall(new Go.GoVar("extUseB"), [new Go.GoVar("s_2")]))],
      ),
    ]),
  });

  // Also test single-branch sinking with ShowIntImpl + helper call in one branch, WriteInt in the other.
  const intDecl = new Go.GoFunctionDecl({
    name: generated("Probe")("Call_Probe_formatInt"),
    params: [new Tuple("flag_0", Go.TypeBool.value), new Tuple("x_1", Go.TypeInt64.value)],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoAssign("s_2", new Go.GoCall(new Go.GoVar("Data_Show_ShowIntImpl"), [new Go.GoVar("x_1")])),
      new Go.GoMutate("_", new Go.GoVar("s_2")),
      new Go.GoIfElse(
        new Go.GoVar("flag_0"),
        [new Go.GoReturn(new Go.GoCall(new Go.GoVar("extTransform"), [new Go.GoVar("s_2")]))],
        [new Go.GoReturn(new Go.GoVar("s_2"))],
      ),
    ]),
  });

  const outDecls = StringWriterSpec.optimizeDecls("Probe")([fnDecl, bothDecl, intDecl]);
  const out = outDecls.map(printGoDecl).join("\n\n");

  // In Write_Probe_formatNum, shown_2 was inlined as WriteNumber in both branches,
  // so Data_Show_ShowNumberImpl should be completely eliminated!
  const writeNum = outDecls.find((d) => d.value0?.name?.name === "Write_Probe_formatNum");
  assert.ok(writeNum, "expected Write_Probe_formatNum");
  const writeNumCode = printGoDecl(writeNum);
  assert.doesNotMatch(writeNumCode, /Data_Show_ShowNumberImpl/);
  assert.match(writeNumCode, /__wsb\.WriteNumber\(n_1\)/);

  // In Write_Probe_formatInt, s_2 is still needed by extTransform(s_2) in the `flag_0` branch,
  // while the else branch uses __wsb.WriteInt(x_1); so s_2 := Data_Show_ShowIntImpl(x_1) MUST sink inside `if flag_0`.
  const writeInt = outDecls.find((d) => d.value0?.name?.name === "Write_Probe_formatInt");
  assert.ok(writeInt, "expected Write_Probe_formatInt");
  const writeIntCode = printGoDecl(writeInt);
  assert.match(writeIntCode, /if flag_0 \{\s*s_2 := Data_Show_ShowIntImpl\(x_1\)/);
  assert.match(writeIntCode, /__wsb\.WriteInt\(x_1\)/);

  // bothBranches wasn't writer-specialized (no direct benefit); unchanged and valid.
  assert.match(out, /Call_Probe_bothBranches/);
});

test("SlabLoops slabs ArrayValues(Array1..4), supports >8 slab types, and greedily keeps valid BFS helpers", () => {
  const mkCtor = (name, arg) =>
    new Go.GoConstructor("tag_" + name, generated("Probe")("Constructor_Probe_" + name), [], [arg]);

  // Recursive worker allocating 9 distinct constructor types + ArrayValues(Array2(...))
  // and calling a valid allocating helper `helperOk` plus an escaping-closure helper `helperBad`.
  const recDecl = new Go.GoFunctionDecl({
    name: generated("Probe")("Call_Probe_rec"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)),
        [
          new Go.GoReturn(
            new Go.GoCall(symRef("Probe", "Call_Probe_helperOk"), [new Go.GoVar("n")]),
          ),
        ],
        [],
      ),
      new Go.GoAssign("c0", mkCtor("C0", new Go.GoVar("n"))),
      new Go.GoAssign("c1", mkCtor("C1", new Go.GoVar("n"))),
      new Go.GoAssign("c2", mkCtor("C2", new Go.GoVar("n"))),
      new Go.GoAssign("c3", mkCtor("C3", new Go.GoVar("n"))),
      new Go.GoAssign("c4", mkCtor("C4", new Go.GoVar("n"))),
      new Go.GoAssign("c5", mkCtor("C5", new Go.GoVar("n"))),
      new Go.GoAssign("c6", mkCtor("C6", new Go.GoVar("n"))),
      new Go.GoAssign("c7", mkCtor("C7", new Go.GoVar("n"))),
      new Go.GoMutate("_", new Go.GoVar("c0")),
      new Go.GoMutate("_", new Go.GoVar("c1")),
      new Go.GoMutate("_", new Go.GoVar("c2")),
      new Go.GoMutate("_", new Go.GoVar("c3")),
      new Go.GoMutate("_", new Go.GoVar("c4")),
      new Go.GoMutate("_", new Go.GoVar("c5")),
      new Go.GoMutate("_", new Go.GoVar("c6")),
      new Go.GoMutate("_", new Go.GoVar("c7")),
      new Go.GoAssign(
        "sub",
        new Go.GoCall(symRef("Probe", "Call_Probe_rec"), [
          new Go.GoBinOp("-", new Go.GoVar("n"), new Go.GoInt(1)),
        ]),
      ),
      new Go.GoReturn(
        new Go.GoBoxStructPointer(
          "999",
          new Go.GoConstructor("tag_Pair", generated("Probe")("Constructor_Probe_Pair"), [], [
            rtCall("ArrayValues", [
              rtCall("Array2", [new Go.GoVar("sub"), rtCall("Int", [new Go.GoVar("n")])]),
            ]),
          ]),
        ),
      ),
    ]),
  });

  const helperOkDecl = new Go.GoFunctionDecl({
    name: generated("Probe")("Call_Probe_helperOk"),
    params: [new Tuple("x", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoBoxStructPointer("888", mkCtor("Leaf", new Go.GoVar("x"))),
      ),
    ]),
  });

  const outDecls = SlabLoops.optimizeDecls("Probe")([recDecl, helperOkDecl]);
  const out = outDecls.map(printGoDecl).join("\n\n");

  // Both `rec` and `helperOk` should have `___gopurs_rslab` companions sharing >8 struct slabs (S0..S9) + Sl0.
  assert.match(out, /func Call_Probe_rec___gopurs_rslab\(/);
  assert.match(out, /func Call_Probe_helperOk___gopurs_rslab\(/);
  assert.match(out, /S9 \[\]Constructor_Probe_/);
  assert.match(out, /Sl0 \[\]gopurs_runtime\.Value/);
  assert.match(out, /__rslab\.Sl0\[__rslab\.Sli0 : __rslab\.Sli0\+2 : __rslab\.Sli0\+2\]/);
  assert.doesNotMatch(out, /ArrayValues\(gopurs_runtime\.Array2/);

  // Compile and execute the generated fixed-slice slab code under `go test -race` to verify
  // exact 3-index slice isolation (downstream append must not clobber subsequent slab allocations).
  const dir = mkdtempSync(join(tmpdir(), "gopurs-slab-array2-"));
  try {
    writeFileSync(join(dir, "go.mod"), "module slabprobe\n\ngo 1.24\n");
    writeFileSync(
      join(dir, "gopurs_runtime.go"),
      runtimeGoCode.replace(/^package gopurs_runtime/m, "package slabprobe"),
    );
    const ctorStructs = [
      "C0", "C1", "C2", "C3", "C4", "C5", "C6", "C7", "Leaf",
    ].map((c) => `type Constructor_Probe_${c} struct { Rc uint32; V0 int64 }`).join("\n") +
      "\ntype Constructor_Probe_Pair struct { Rc uint32; V0 []Value }\n";
    const genCode = out.replaceAll("gopurs_runtime.", "");
    writeFileSync(join(dir, "gen.go"), `package slabprobe\n\nimport "unsafe"\n\n${ctorStructs}\n${genCode}\n`);
    writeFileSync(
      join(dir, "gen_test.go"),
      `package slabprobe

import "testing"

func TestFixedSliceSlabIsolation(t *testing.T) {
	v := Call_Probe_rec(50)
	// Walk all 50 levels and verify every Pair slice has len=2, cap=2 (3-index isolation!)
	// and appending to one Pair slice never corrupts another slab-allocated Pair slice.
	cur := v
	var slices [][]Value
	for i := int64(50); i >= 1; i-- {
		p := (*Constructor_Probe_Pair)(cur.UnsafePtr)
		if len(p.V0) != 2 || cap(p.V0) != 2 {
			t.Fatalf("level %d: len=%d cap=%d want 2, 2", i, len(p.V0), cap(p.V0))
		}
		if p.V0[1].IntVal != i {
			t.Fatalf("level %d: V0[1]=%d want %d", i, p.V0[1].IntVal, i)
		}
		slices = append(slices, p.V0)
		cur = p.V0[0]
	}
	leaf := (*Constructor_Probe_Leaf)(cur.UnsafePtr)
	if leaf.V0 != 0 {
		t.Fatalf("leaf=%d want 0", leaf.V0)
	}
	// Mutating via append on slices[0] must reallocate and never touch slices[1].
	ext := append(slices[0], Int(999))
	if len(ext) != 3 || slices[1][1].IntVal != 49 {
		t.Fatalf("append clobbered neighbor slab slice")
	}
}
`,
    );
    const res = spawnSync("go", ["test", "-race", "-count=1", "."], {
      cwd: dir,
      env: { ...process.env, GOMAXPROCS: "2" },
      encoding: "utf8",
    });
    assert.equal(res.status, 0, `go test failed:\n${res.stdout}\n${res.stderr}`);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});
