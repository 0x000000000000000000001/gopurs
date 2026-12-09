import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as LinearOrdMapLoops from "../../../output/Gopurs.Opt.Linear.LinearOrdMapLoops/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";

const tupleSym = generated("Data_Tuple")("Constructor_Data_Tuple_Tuple");

function makeLookupIife(keyExpr, mapExpr) {
  return new Go.GoCall(
    new Go.GoFuncBlock(
      [new Tuple("_k", Go.TypeInt64.value), new Tuple("_m", Go.TypeValue.value)],
      [
        Go.rawGo("_v, _ok, _done := gopurs_runtime.OrdMapLookupIntFast(_k, _m)"),
        Go.rawGo("if !_done { _v, _ok = gopurs_runtime.OrdMapLookupInt(_k, _m) }"),
        new Go.GoReturn(
          new Go.GoStructValue(
            "Data.Maybe.Maybe",
            [Go.TypeValue.value, Go.TypeBool.value],
            [new Go.GoVar("_v"), new Go.GoVar("_ok")],
          ),
        ),
      ],
      new Go.TypeStructValue("Data.Maybe.Maybe", [Go.TypeValue.value, Go.TypeBool.value]),
    ),
    [keyExpr, mapExpr],
  );
}

function makeTupleField(luVar, idx) {
  return new Go.GoConstructorAccess(
    new Go.GoSelector(new Go.GoVar(luVar), "V0"),
    tupleSym,
    [Go.TypeValue.value, Go.TypeValue.value],
    idx,
    false,
  );
}

function makeInsertFlagTuple(keyExpr, mapExpr, flagVal, payloadExpr, flipped = false) {
  const fields = flipped
    ? [payloadExpr, new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Bool"), [Go.rawGo(flagVal)])]
    : [new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Bool"), [Go.rawGo(flagVal)]), payloadExpr];
  return new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapInsertInt"), [
    keyExpr,
    new Go.GoBoxStructPointer(
      "2339352186",
      new Go.GoConstructor("2339352186", tupleSym, [Go.TypeValue.value, Go.TypeValue.value], fields),
    ),
    mapExpr,
  ]);
}

function makeFlagLoop({
  flipped = false,
  returnMap = false,
  modifyPayload = false,
  flagToInsert = "true",
  leakLuAfter = false,
  extraSizeRead = false,
} = {}) {
  const flagIdx = flipped ? 1 : 0;
  const payloadIdx = flipped ? 0 : 1;
  const keyExpr = new Go.GoIndex(new Go.GoVar("keys"), new Go.GoVar("i"));
  const flagCond = new Go.GoBinOp(
    "&&",
    Go.rawGo("lu.V1"),
    new Go.GoBinOp(
      "!=",
      new Go.GoBinOp("!=", new Go.GoSelector(makeTupleField("lu", flagIdx), "IntVal"), new Go.GoInt(0)),
      Go.rawGo("true"),
    ),
  );
  const payload = modifyPayload
    ? new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Int"), [new Go.GoInt(999)])
    : makeTupleField("lu", payloadIdx);

  const thenStmts = [
    new Go.GoMutate(
      "sum_loop",
      new Go.GoBinOp("+", new Go.GoVar("sum"), new Go.GoSelector(makeTupleField("lu", payloadIdx), "IntVal")),
    ),
    new Go.GoMutate("idx_loop", makeInsertFlagTuple(keyExpr, new Go.GoVar("idx"), flagToInsert, payload, flipped)),
    new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
    new Go.GoContinue("go0"),
  ];

  const body = [
    Go.rawGo("var idx gopurs_runtime.Value = idx_loop"),
    Go.rawGo("_ = idx"),
    Go.rawGo("var i int64 = i_loop"),
    Go.rawGo("var sum int64 = sum_loop"),
    ...(extraSizeRead
      ? [
          new Go.GoAssign(
            "sz",
            new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapSize"), [new Go.GoVar("idx")]),
          ),
          Go.rawGo("_ = sz"),
        ]
      : []),
    new Go.GoIfElse(
      Go.rawGo("i >= int64(len(keys))"),
      [new Go.GoReturn(returnMap ? new Go.GoVar("idx") : new Go.GoVar("sum"))],
      [],
    ),
    new Go.GoAssign("lu", makeLookupIife(keyExpr, new Go.GoVar("idx"))),
    new Go.GoMutate("_", new Go.GoVar("lu")),
    Go.rawGo("var __t0 int64"),
    Go.rawGo("_ = __t0"),
    Go.rawGo("{"),
    new Go.GoIfElse(flagCond, thenStmts, []),
    Go.rawGo("}"),
    ...(leakLuAfter ? [Go.rawGo("if lu.V1 { sum++ }")] : []),
    new Go.GoMutate("idx_loop", new Go.GoVar("idx")),
    new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
    new Go.GoMutate("sum_loop", new Go.GoVar("sum")),
    new Go.GoContinue("go0"),
  ];

  return new Go.GoFor("go0", body);
}

function runGoProgram(t, mainSource) {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-flag-overlay-"));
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

test("LinearOrdMapLoops lowers dead-at-exit monotone flag-flip map loops to stack bitset + overflow map and executes accurately", (t) => {
  const params = [
    new Tuple("idx", Go.TypeValue.value),
    new Tuple("i", Go.TypeInt64.value),
    new Tuple("sum", Go.TypeInt64.value),
  ];

  const promoted = printGoExpr(LinearOrdMapLoops.optimize(params)(makeFlagLoop()));
  assert.doesNotMatch(promoted, /OrdMapBeginInt/, "dead-at-exit monotone flag loop must avoid OrdMapBeginInt");
  assert.match(promoted, /__flagBase_idx := idx_loop/, "must preserve read-only base map");
  assert.match(
    promoted,
    /__flagDense_idx, __flagDenseBase_idx := gopurs_runtime\.OrdMapDenseSlice\(__flagBase_idx\)/,
    "must hoist dense backing slice outside loop",
  );
  assert.match(promoted, /var __flagBits_idx \[32\]uint64/, "must declare zero-alloc stack bitset");
  assert.match(
    promoted,
    /var __flagOver_idx map\[int64\]struct\{\}/,
    "must declare lazy overflow map for out-of-range keys",
  );
  assert.match(promoted, /if !__flagSkip_\d+ \{/, "must skip lookup and guarded branch when key is already flagged");
  assert.doesNotMatch(promoted, /OrdMapInsertInt/, "monotone flag-flip insert must be lowered to bitset mark");

  // Flipped Tuple(payload, Bool) must also promote cleanly
  const promotedFlipped = printGoExpr(LinearOrdMapLoops.optimize(params)(makeFlagLoop({ flipped: true })));
  assert.doesNotMatch(promotedFlipped, /OrdMapBeginInt/, "Tuple(payload, Bool) must also lower to flag bitset overlay");
  assert.match(promotedFlipped, /var __flagBits_idx \[32\]uint64/);

  // Negative cases must fail closed and fall back to OrdMapBeginInt (never flag overlay)
  for (const [label, opts] of [
    ["map returned at exit", { returnMap: true }],
    ["payload modified on insert", { modifyPayload: true }],
    ["non-monotone false insert", { flagToInsert: "false" }],
    ["lu read after guarded if", { leakLuAfter: true }],
    ["OrdMapSize read inside loop", { extraSizeRead: true }],
  ]) {
    const out = printGoExpr(LinearOrdMapLoops.optimize(params)(makeFlagLoop(opts)));
    assert.doesNotMatch(out, /__flagBits_idx/, `${label} must NOT use flag overlay`);
    assert.match(out, /OrdMapBeginInt/, `${label} must fall back safely to OrdMapBeginInt`);
  }

  // E2E Go run verifying normal keys (0..2047), negative keys, >= 2048 keys,
  // pre-marked Tuple(true, x) entries, missing keys, and repeated visits.
  const stdout = runGoProgram(
    t,
    `package main
import (
	"fmt"
	"unsafe"
	"gopurs/output/gopurs_runtime"
)
type Constructor_Data_Tuple_Tuple[A any, B any] struct { Rc uint32; V0 A; V1 B }
func mkEntry(flag bool, val int64) gopurs_runtime.Value {
	p := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Bool(flag), gopurs_runtime.Int(val)}
	return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(p)}
}
func run(idx_loop gopurs_runtime.Value, keys []int64) int64 {
	var i_loop int64 = 0
	var sum_loop int64 = 0
	${promoted}
}
func main() {
	m := gopurs_runtime.OrdMapVal(nil)
	m = gopurs_runtime.OrdMapInsertInt(-5, mkEntry(false, 100), m)
	m = gopurs_runtime.OrdMapInsertInt(0, mkEntry(false, 10), m)
	m = gopurs_runtime.OrdMapInsertInt(42, mkEntry(true, 9999), m) // already visited in input!
	m = gopurs_runtime.OrdMapInsertInt(2047, mkEntry(false, 20), m)
	m = gopurs_runtime.OrdMapInsertInt(2048, mkEntry(false, 30), m)
	m = gopurs_runtime.OrdMapInsertInt(99999, mkEntry(false, 40), m)
	keys := []int64{-5, 0, 42, 777, 2047, 2048, 99999, -5, 0, 2047, 2048, 99999, 42}
	// Expected: 100 + 10 + 0(pre-marked) + 0(missing) + 20 + 30 + 40 + 0(repeats...) = 200
	// Also verify original map m is completely untouched by running twice!
	r1 := run(m, keys)
	r2 := run(m, keys)
	// Also test a dense flat OrdMap (contiguous 0..63) hitting hoisted OrdMapDenseSlice fast path!
	dm := gopurs_runtime.OrdMapVal(nil)
	for k := int64(0); k < 64; k++ {
		dm = gopurs_runtime.OrdMapInsertInt(k, mkEntry(k == 10, k+1), dm)
	}
	denseKeys := []int64{0, 10, 63, 64, -1, 0, 63, 5, 5}
	// Expected: 1 + 0(pre-marked) + 64 + 0(oob) + 0(neg) + 0(rep) + 0(rep) + 6 + 0(rep) = 71
	d1 := run(dm, denseKeys)
	d2 := run(dm, denseKeys)
	fmt.Printf("%d %d %d %d\\n", r1, r2, d1, d2)
}
`,
  );
  assert.equal(stdout, "200 200 71 71");
});
