import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Maybe from "../../../output/Data.Maybe/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as Printer from "../../../output/Gopurs.Ast.Printer/index.js";
import * as SlabLoops from "../../../output/Gopurs.Opt.Linear.SlabLoops/index.js";
import * as StepFold from "../../../output/Gopurs.Opt.Linear.InterpreterArena.StepFold/index.js";
import * as OwnedListLoops from "../../../output/Gopurs.Opt.Linear.OwnedListLoops/index.js";
import * as AsciiVersion from "../../../output/Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";

function printDecls(decls) {
  return decls.map((d) => Printer.printGoDecl(d)).join("\n\n");
}

function makeDecl(name, params, result, body) {
  return new Go.GoFunctionDecl({
    name: GoSymbol.generated("TestMod")(name),
    params,
    result,
    body,
  });
}

function rtCall(fn, args) {
  return new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), fn), args);
}

function symCall(fn, args) {
  return new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(GoSymbol.generated("TestMod")(fn))), args);
}

function nodeCtor(a, b) {
  return new Go.GoConstructor("Node", GoSymbol.generated("TestMod")("Constructor_TestMod_Node"), [], [a, b]);
}

// ---------------------------------------------------------------------------
// M2: SlabLoops counted-loop exact initial slab pre-sizing
// ---------------------------------------------------------------------------

test("Wave M2: SlabLoops pre-sizes slabs on counted ascending/descending GoFor loops (and clamps conditional allocs)", () => {
  const ascDecl = makeDecl(
    "Call_TestMod_buildAsc",
    [
      new Tuple("i_loop", Go.TypeInt64.value),
      new Tuple("n_loop", Go.TypeInt64.value),
      new Tuple("acc_loop", new Go.TypeInterface("*Constructor_TestMod_Node")),
    ],
    new Go.TypeInterface("*Constructor_TestMod_Node"),
    new Go.GoBlock([
      new Go.GoFor("asc_lbl", [
        Go.rawGo("if false { continue asc_lbl }"),
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("_ = i"),
        Go.rawGo("var n int64 = n_loop"),
        Go.rawGo("_ = n"),
        Go.rawGo("var acc *Constructor_TestMod_Node = acc_loop"),
        Go.rawGo("_ = acc"),
        Go.rawGo("var __t0 *Constructor_TestMod_Node"),
        Go.rawGo("{"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoMutate("__t0", new Go.GoVar("acc")), Go.rawGo("goto end_branch_0")],
          [],
        ),
        Go.rawGo("}"),
        Go.rawGo("{"),
        new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
        new Go.GoMutate("n_loop", new Go.GoVar("n")),
        new Go.GoMutate("acc_loop", nodeCtor(new Go.GoVar("i"), new Go.GoVar("acc"))),
        new Go.GoContinue("asc_lbl"),
        Go.rawGo("}"),
        Go.rawGo("end_branch_0:"),
        new Go.GoReturn(new Go.GoVar("__t0")),
      ]),
    ]),
  );

  // Descending loop with beta-alias `sz_b := sz` and conditional allocation -> clamp 512.
  const descCondDecl = makeDecl(
    "Call_TestMod_buildDescCond",
    [
      new Tuple("sz_loop", Go.TypeInt64.value),
      new Tuple("acc_loop", new Go.TypeInterface("*Constructor_TestMod_Node")),
    ],
    new Go.TypeInterface("*Constructor_TestMod_Node"),
    new Go.GoBlock([
      new Go.GoFor("desc_lbl", [
        Go.rawGo("if false { continue desc_lbl }"),
        Go.rawGo("var sz int64 = sz_loop"),
        Go.rawGo("_ = sz"),
        Go.rawGo("var acc *Constructor_TestMod_Node = acc_loop"),
        Go.rawGo("_ = acc"),
        new Go.GoIfElse(
          new Go.GoBinOp("<=", new Go.GoVar("sz"), new Go.GoInt(1)),
          [new Go.GoReturn(new Go.GoVar("acc"))],
          [],
        ),
        new Go.GoAssign("sz_b", new Go.GoVar("sz")),
        new Go.GoIfElse(
          new Go.GoBinOp(">", new Go.GoVar("sz_b"), new Go.GoInt(2)),
          [new Go.GoMutate("acc_loop", nodeCtor(new Go.GoVar("sz_b"), new Go.GoVar("acc")))],
          [],
        ),
        new Go.GoMutate("sz_loop", rtCall("IntSub", [new Go.GoVar("sz_b"), new Go.GoInt(1)])),
        new Go.GoContinue("desc_lbl"),
      ]),
    ]),
  );

  const out = SlabLoops.optimizeDecls("TestMod")([ascDecl, descCondDecl]);
  const code = printDecls(out);
  const ascCode = code.split("Call_TestMod_buildDescCond")[0];
  const descCode = code.split("Call_TestMod_buildDescCond")[1];

  assert.match(
    ascCode,
    /if __scLo, __scHi := i_loop, n_loop; __scHi > __scLo \{ if __scN := uint64\(__scHi - __scLo\); __scN > 1 \{ if __scN > 65536/,
    "unconditional ascending loop must pre-size slab up to 65536",
  );
  assert.match(
    descCode,
    /if __scLo, __scHi := int64\(1\), sz_loop; __scHi > __scLo \{ if __scN := uint64\(__scHi - __scLo\); __scN > 1 \{ if __scN > 512/,
    "conditional descending loop with beta alias must clamp slab pre-size to 512",
  );

  // Compile & execute generated Go including extreme signed bounds (MinInt64/MaxInt64 safety).
  const tmp = mkdtempSync(join(tmpdir(), "gopurs-wavem-slab-"));
  try {
    mkdirSync(join(tmp, "gopurs_runtime"), { recursive: true });
    writeFileSync(join(tmp, "go.mod"), "module wavemtest\n\ngo 1.24\n");
    writeFileSync(join(tmp, "gopurs_runtime", "runtime.go"), runtimeGoCode);
    const goSrc = [
      "package main",
      'import ("fmt"; gopurs_runtime "wavemtest/gopurs_runtime")',
      "type Constructor_TestMod_Node struct { Rc uint32; V0 int64; V1 *Constructor_TestMod_Node }",
      code,
      "func main() { p := Call_TestMod_buildAsc(0, 100, nil); c := 0; for cur := p; cur != nil; cur = cur.V1 { c++ }; fmt.Println(c) }",
    ].join("\n\n");
    writeFileSync(join(tmp, "main.go"), goSrc);
    const run = spawnSync("go", ["run", "."], { cwd: tmp, encoding: "utf8" });
    assert.equal(run.status, 0, `go run failed: ${run.stderr}`);
    assert.equal(run.stdout.trim(), "100");
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
});

test("Wave M2 (negative/fail-closed): non-unit step blocks counted-loop slab pre-sizing", () => {
  const step2Decl = makeDecl(
    "Call_TestMod_step2",
    [
      new Tuple("i_loop", Go.TypeInt64.value),
      new Tuple("n_loop", Go.TypeInt64.value),
      new Tuple("acc_loop", new Go.TypeInterface("*Constructor_TestMod_Node")),
    ],
    new Go.TypeInterface("*Constructor_TestMod_Node"),
    new Go.GoBlock([
      new Go.GoFor("s2_lbl", [
        Go.rawGo("if false { continue s2_lbl }"),
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("var n int64 = n_loop"),
        Go.rawGo("var acc *Constructor_TestMod_Node = acc_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("acc"))],
          [],
        ),
        new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(2)])),
        new Go.GoMutate("acc_loop", nodeCtor(new Go.GoVar("i"), new Go.GoVar("acc"))),
        new Go.GoContinue("s2_lbl"),
      ]),
    ]),
  );

  const out = SlabLoops.optimizeDecls("TestMod")([step2Decl]);
  const code = printDecls(out);
  assert.doesNotMatch(code, /__scLo/, "step != +/-1 must not emit counted-loop pre-sizing");
});

// ---------------------------------------------------------------------------
// M3: InterpreterArena pooled deep-overflow stack
// ---------------------------------------------------------------------------

test("Wave M3: StepFold.rewritePooledStack upgrades Value overlay stack pushes and releases on return, failing closed if return reads stk", () => {
  const preStmts = [Go.rawGo("var __ov_buf_stk [64]gopurs_runtime.Value"), Go.rawGo("__ov_stk := __ov_buf_stk[:0]")];
  const loopStmts = [
    new Go.GoMutate(
      "__ov_stk",
      new Go.GoCall(new Go.GoVar("append"), [new Go.GoVar("__ov_stk"), new Go.GoVar("elem")]),
    ),
    new Go.GoReturn(new Go.GoVar("acc")),
  ];
  const res = StepFold.rewritePooledStack(new Maybe.Just("__ov_stk"))(preStmts)(loopStmts)([]);
  const code = [...res.extraPre, ...res.loopStmts].map((s) => Printer.printGoExpr(s)).join("\n");
  assert.match(code, /var __ia_stk_pool \*\[\]gopurs_runtime\.Value/, "must declare __ia_stk_pool");
  assert.match(
    code,
    /gopurs_runtime\.GrowValueStack\(__ov_stk, &__ia_stk_pool, elem\)/,
    "must call GrowValueStack on overflow",
  );
  assert.match(code, /gopurs_runtime\.PutValueStack\(__ia_stk_pool\)/, "must release pool before return");

  // Negative (fail-closed): return references __ov_stk -> must refuse!
  const unsafeLoop = [
    new Go.GoMutate(
      "__ov_stk",
      new Go.GoCall(new Go.GoVar("append"), [new Go.GoVar("__ov_stk"), new Go.GoVar("elem")]),
    ),
    new Go.GoReturn(new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("__ov_stk")])),
  ];
  const badRes = StepFold.rewritePooledStack(new Maybe.Just("__ov_stk"))(preStmts)(unsafeLoop)([]);
  assert.equal(badRes.extraPre.length, 0, "return referencing stack must fail closed");
});

// ---------------------------------------------------------------------------
// M4: Cross-function ASCII propagation through string-splitting drivers
// ---------------------------------------------------------------------------

test("Wave M4: AsciiVersion propagates ASCII provenance across split, ASCII-preserving slice helper, and indexed field calls", () => {
  // Pure ASCII-slice-preserving helper: parseFields(line string) []string
  const parseFields = makeDecl(
    "Call_TestMod_parseFields",
    [new Tuple("line_0", Go.TypeString.value)],
    new Go.TypeNativeArray(Go.TypeString.value),
    new Go.GoBlock([
      new Go.GoFor("pf_lbl", [
        Go.rawGo("if false { continue pf_lbl }"),
        new Go.GoAssign("__cu_s_1", new Go.GoVar("line_0")),
        Go.rawGo("var __cu_c_1 string"),
        Go.rawGo("var __cu_ok_1 bool"),
        Go.rawGo(
          "if gopurs_runtime.StringIsCachedASCII(__cu_s_1) { if uint64(0) < uint64(len(__cu_s_1)) { __cu_c_1 = __cu_s_1[0:0+1]; __cu_ok_1 = true } } else { __cu_c_1, __cu_ok_1 = gopurs_runtime.StringCharAtCU(0, __cu_s_1) }",
        ),
        new Go.GoReturn(
          new Go.GoCall(
            new Go.GoRef(new GoSymbol.SymbolReference(GoSymbol.generated("Data_Array")("Call_Data_Array_snoc__1"))),
            [Go.rawGo("[]string{}"), new Go.GoVar("__cu_c_1")],
          ),
        ),
      ]),
    ]),
  );

  // Pure ASCII scalar helper: parseNum(s string) int64
  const parseNum = makeDecl(
    "Call_TestMod_parseNum",
    [new Tuple("s_0", Go.TypeString.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoFor("pn_lbl", [
        Go.rawGo("if false { continue pn_lbl }"),
        new Go.GoAssign("__cu_s_2", new Go.GoVar("s_0")),
        Go.rawGo("var __cu_c_2 string"),
        Go.rawGo("var __cu_ok_2 bool"),
        Go.rawGo(
          "if gopurs_runtime.StringIsCachedASCII(__cu_s_2) { if uint64(0) < uint64(len(__cu_s_2)) { __cu_c_2 = __cu_s_2[0:0+1]; __cu_ok_2 = true } } else { __cu_c_2, __cu_ok_2 = gopurs_runtime.StringCharAtCU(0, __cu_s_2) }",
        ),
        new Go.GoReturn(
          new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("__cu_c_2")])]),
        ),
      ]),
    ]),
  );

  // Impure/non-ASCII-preserving helper (contains non-ASCII literal "é") -> must NOT propagate ASCII slice provenance!
  const parseNonAsciiFields = makeDecl(
    "Call_TestMod_parseNonAscii",
    [new Tuple("line_0", Go.TypeString.value)],
    new Go.TypeNativeArray(Go.TypeString.value),
    new Go.GoBlock([
      new Go.GoFor("pna_lbl", [
        Go.rawGo("if false { continue pna_lbl }"),
        new Go.GoAssign("__cu_s_3", new Go.GoVar("line_0")),
        Go.rawGo("var __cu_c_3 string"),
        Go.rawGo("var __cu_ok_3 bool"),
        Go.rawGo(
          "if gopurs_runtime.StringIsCachedASCII(__cu_s_3) { if uint64(0) < uint64(len(__cu_s_3)) { __cu_c_3 = __cu_s_3[0:0+1]; __cu_ok_3 = true } } else { __cu_c_3, __cu_ok_3 = gopurs_runtime.StringCharAtCU(0, __cu_s_3) }",
        ),
        new Go.GoReturn(
          new Go.GoCall(
            new Go.GoRef(new GoSymbol.SymbolReference(GoSymbol.generated("Data_Array")("Call_Data_Array_snoc__1"))),
            [Go.rawGo("[]string{}"), new Go.GoString("é")],
          ),
        ),
      ]),
    ]),
  );

  // Driver splitting doc_0, calling parseFields + indexing + parseNum (positive) and parseNonAscii + indexing + parseNum (negative).
  const makeDriver = (driverName, fieldsFn) =>
    makeDecl(
      driverName,
      [new Tuple("doc_0", Go.TypeString.value)],
      Go.TypeInt64.value,
      new Go.GoBlock([
        new Go.GoAssign(
          "lines",
          new Go.GoCall(
            new Go.GoRef(
              new GoSymbol.SymbolReference(GoSymbol.generated("Data_String_Common")("Data_String_Common_Split")),
            ),
            [new Go.GoString("\n"), new Go.GoVar("doc_0")],
          ),
        ),
        new Go.GoAssign("total", Go.rawGo("int64(0)")),
        new Go.GoForRange("_, line := range lines", [
          new Go.GoAssign("cols", symCall(fieldsFn, [new Go.GoVar("line")])),
          new Go.GoAssign("arrArg", new Go.GoVar("cols")),
          new Go.GoAssign(
            "mbRes",
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [Go.TypeString.value, Go.TypeBool.value],
              [Go.rawGo('""'), Go.rawGo("false")],
            ),
          ),
          new Go.GoIfElse(
            Go.rawGo("uint64(0) < uint64(len(arrArg))"),
            [
              new Go.GoMutate(
                "mbRes",
                new Go.GoStructValue(
                  "Data.Maybe.Maybe",
                  [Go.TypeString.value, Go.TypeBool.value],
                  [new Go.GoIndex(new Go.GoVar("arrArg"), new Go.GoInt(0)), Go.rawGo("true")],
                ),
              ),
            ],
            [],
          ),
          Go.rawGo("var field string"),
          new Go.GoIfElse(
            new Go.GoPrefixOp("!", new Go.GoSelector(new Go.GoVar("mbRes"), "V1")),
            [new Go.GoMutate("field", new Go.GoString("0"))],
            [new Go.GoMutate("field", new Go.GoSelector(new Go.GoVar("mbRes"), "V0"))],
          ),
          new Go.GoMutate(
            "total",
            new Go.GoBinOp("+", new Go.GoVar("total"), symCall("Call_TestMod_parseNum", [new Go.GoVar("field")])),
          ),
        ]),
        new Go.GoReturn(new Go.GoVar("total")),
      ]),
    );

  const emptyMeta = { ffiFunctions: [], constructorShapes: new Map(), recordShapes: new Map() };
  const out = AsciiVersion.versionAsciiLoops(
    OwnedListLoops.optimizeDecls(emptyMeta)([
      parseFields,
      parseNum,
      parseNonAsciiFields,
      makeDriver("Call_TestMod_driverGood", "Call_TestMod_parseFields"),
      makeDriver("Call_TestMod_driverNonAscii", "Call_TestMod_parseNonAscii"),
    ]),
  );
  const code = printDecls(out);
  const goodSection = code.split("func Call_TestMod_driverGood")[1].split("func Call_TestMod_driverNonAscii")[0];
  const badSection = code.split("func Call_TestMod_driverNonAscii")[1];

  assert.match(
    goodSection,
    /if gopurs_runtime\.StringIsASCIIFast\(doc_0\)/,
    "driverGood must hoist StringIsASCIIFast(doc_0)",
  );
  assert.match(
    goodSection,
    /Call_TestMod_parseFields___gopurs_ascii\(line\)/,
    "driverGood must call parseFields___gopurs_ascii",
  );
  assert.match(
    goodSection,
    /Call_TestMod_parseNum___gopurs_ascii\(field\)/,
    "driverGood must propagate ASCII slice to parseNum___gopurs_ascii",
  );
  assert.match(
    badSection,
    /Call_TestMod_parseNonAscii___gopurs_ascii\(line\)/,
    "driverNonAscii may still call parseNonAscii___gopurs_ascii on ASCII line",
  );
  assert.doesNotMatch(
    badSection,
    /Call_TestMod_parseNum___gopurs_ascii/,
    "driverNonAscii MUST fail closed and NOT assume non-ASCII-producing slice elements are ASCII",
  );
});
