import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as Printer from "../../../output/Gopurs.Ast.Printer/index.js";
import * as LinearLoopRecordState from "../../../output/Gopurs.Opt.Linear.LinearLoopRecordState/index.js";
import * as LinearLoopSlices from "../../../output/Gopurs.Opt.Linear.LinearLoopSlices/index.js";
import * as SliceLoopFusion from "../../../output/Gopurs.Opt.Loops.SliceLoopFusion/index.js";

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

function varInit(name, goTy, rhs) {
  return Go.rawGo(`var ${name} ${Go.goTypeToStr(goTy)} = ${rhs}`);
}

function varZero(name, goTy) {
  return Go.rawGo(`var ${name} ${Go.goTypeToStr(goTy)}`);
}

function goFloat(lit) {
  return Go.rawGo(`float64(${lit})`);
}

function goBool(v) {
  return Go.rawGo(v ? "true" : "false");
}

function compileAndRunGo(goSource) {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-opt-loop-test-"));
  try {
    writeFileSync(join(dir, "go.mod"), "module testmod\n\ngo 1.22\n");
    writeFileSync(join(dir, "main.go"), goSource);
    const res = spawnSync("go", ["run", "."], {
      cwd: dir,
      encoding: "utf8",
      env: { ...process.env, GOWORK: "off", GOPROXY: "off" },
    });
    assert.equal(res.status, 0, `go run failed:\nSTDOUT:\n${res.stdout}\nSTDERR:\n${res.stderr}\nCODE:\n${goSource}`);
    return res.stdout.trim();
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

const mixedRecType = new Go.TypeRecord([
  new Tuple("a", Go.TypeInt64.value),
  new Tuple("b", Go.TypeInt64.value),
  new Tuple("flag", Go.TypeBool.value),
  new Tuple("label", Go.TypeString.value),
  new Tuple("weight", Go.TypeFloat64.value),
]);

test("LinearLoopRecordState mutates linear TCO record state in place and preserves field-swap read-before-write semantics across Int, Number, String, Boolean", () => {
  const stepRec = new Go.GoRecordUpdateNative(mixedRecType, new Go.GoVar("st_1"), [
    new Tuple("a", new Go.GoRecordFieldAccess(new Go.GoVar("st_1"), "b")),
    new Tuple("b", new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("st_1"), "a"), new Go.GoInt(1))),
    new Tuple(
      "weight",
      new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("st_1"), "weight"), goFloat("0.25")),
    ),
    new Tuple("flag", new Go.GoPrefixOp("!", new Go.GoRecordFieldAccess(new Go.GoVar("st_1"), "flag"))),
    new Tuple(
      "label",
      new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("st_1"), "label"), new Go.GoString("x")),
    ),
  ]);

  const loopDecl = makeDecl(
    "Call_TestMod_swapLoop",
    [
      new Tuple("i_0_loop", Go.TypeInt64.value),
      new Tuple("n_1_loop", Go.TypeInt64.value),
      new Tuple("st_1_loop", mixedRecType),
    ],
    mixedRecType,
    new Go.GoFor("loop", [
      varInit("i_0", Go.TypeInt64.value, "i_0_loop"),
      varInit("n_1", Go.TypeInt64.value, "n_1_loop"),
      varInit("st_1", mixedRecType, "st_1_loop"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("i_0"), new Go.GoVar("n_1")),
        [new Go.GoReturn(new Go.GoVar("st_1"))],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoAssign("st_next", stepRec),
      new Go.GoMutate("i_0_loop", new Go.GoBinOp("+", new Go.GoVar("i_0"), new Go.GoInt(1))),
      new Go.GoMutate("n_1_loop", new Go.GoVar("n_1")),
      new Go.GoMutate("st_1_loop", new Go.GoVar("st_next")),
      new Go.GoContinue("loop"),
      Go.rawGo("}"),
    ]),
  );

  const optimized = LinearLoopRecordState.optimizeDecls("TestMod")([loopDecl]);
  const printed = printDecls(optimized);
  assert.ok(!printed.includes("clone :="), `expected in-place record state update without struct clone:\n${printed}`);
  assert.ok(printed.includes("__ru_"), `expected temporary snapshot for field swap read-before-write:\n${printed}`);

  const unoptPrinted = printDecls([
    makeDecl("Call_TestMod_swapLoopOrig", loopDecl.value0.params, loopDecl.value0.result, loopDecl.value0.body),
  ]);

  const goSource = `package main
import (
  "fmt"
  "math"
)
${printed}
${unoptPrinted}
func main() {
  init := struct{ P_a int64; P_b int64; P_flag bool; P_label string; P_weight float64 }{
    P_a: 10, P_b: 20, P_flag: false, P_label: "s", P_weight: math.Copysign(0, -1),
  }
  got := Call_TestMod_swapLoop(0, 5, init)
  want := Call_TestMod_swapLoopOrig(0, 5, init)
  if got != want {
    panic(fmt.Sprintf("mismatch: got=%+v want=%+v", got, want))
  }
  nanInit := init
  nanInit.P_weight = math.NaN()
  gotNan := Call_TestMod_swapLoop(0, 3, nanInit)
  if !math.IsNaN(gotNan.P_weight) || gotNan.P_a != 21 || gotNan.P_b != 12 {
    panic(fmt.Sprintf("NaN/swap mismatch: %+v", gotNan))
  }
  if init.P_a != 10 || init.P_b != 20 || init.P_label != "s" {
    panic("caller record mutated")
  }
  fmt.Printf("ok:%d:%d:%v:%s:%.2f\\n", got.P_a, got.P_b, got.P_flag, got.P_label, got.P_weight)
}
`;
  const out = compileAndRunGo(goSource);
  assert.equal(out, "ok:22:13:true:sxxxxx:1.25");
});

test("LinearLoopRecordState fails closed when an earlier generation remains live or escapes to a closure", () => {
  const twoFieldRec = new Go.TypeRecord([new Tuple("a", Go.TypeInt64.value), new Tuple("b", Go.TypeInt64.value)]);

  // Earlier generation `st_1` is read AFTER `st_2 := st_1 { a = st_1.a + 10 }`.
  const liveOldGenDecl = makeDecl(
    "Call_TestMod_liveOldGen",
    [new Tuple("i_0_loop", Go.TypeInt64.value), new Tuple("st_1_loop", twoFieldRec)],
    Go.TypeInt64.value,
    new Go.GoFor("loop", [
      varInit("i_0", Go.TypeInt64.value, "i_0_loop"),
      varInit("st_1", twoFieldRec, "st_1_loop"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("i_0"), new Go.GoInt(3)),
        [new Go.GoReturn(new Go.GoRecordFieldAccess(new Go.GoVar("st_1"), "b"))],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoAssign(
        "st_2",
        new Go.GoRecordUpdateNative(twoFieldRec, new Go.GoVar("st_1"), [
          new Tuple("a", new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("st_1"), "a"), new Go.GoInt(10))),
        ]),
      ),
      new Go.GoAssign(
        "st_3",
        new Go.GoRecordUpdateNative(twoFieldRec, new Go.GoVar("st_2"), [
          new Tuple(
            "b",
            new Go.GoBinOp(
              "+",
              new Go.GoRecordFieldAccess(new Go.GoVar("st_2"), "b"),
              new Go.GoRecordFieldAccess(new Go.GoVar("st_1"), "a"),
            ),
          ),
        ]),
      ),
      new Go.GoMutate("i_0_loop", new Go.GoBinOp("+", new Go.GoVar("i_0"), new Go.GoInt(1))),
      new Go.GoMutate("st_1_loop", new Go.GoVar("st_3")),
      new Go.GoContinue("loop"),
      Go.rawGo("}"),
    ]),
  );

  const printedLive = printDecls(LinearLoopRecordState.optimizeDecls("TestMod")([liveOldGenDecl]));
  assert.ok(
    printedLive.includes("clone :="),
    `live older generation must fail closed and keep struct clone:\n${printedLive}`,
  );

  // Closure capture of `st_1` must also fail closed.
  const closureCaptureDecl = makeDecl(
    "Call_TestMod_closureEscape",
    [new Tuple("i_0_loop", Go.TypeInt64.value), new Tuple("st_1_loop", twoFieldRec)],
    Go.TypeInt64.value,
    new Go.GoFor("loop", [
      varInit("i_0", Go.TypeInt64.value, "i_0_loop"),
      varInit("st_1", twoFieldRec, "st_1_loop"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("i_0"), new Go.GoInt(2)),
        [new Go.GoReturn(new Go.GoRecordFieldAccess(new Go.GoVar("st_1"), "a"))],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoAssign(
        "fn_cap",
        new Go.GoFuncLit([], [], new Go.GoRecordFieldAccess(new Go.GoVar("st_1"), "a"), Go.TypeInt64.value),
      ),
      new Go.GoAssign(
        "st_2",
        new Go.GoRecordUpdateNative(twoFieldRec, new Go.GoVar("st_1"), [
          new Tuple("a", new Go.GoBinOp("+", new Go.GoCall(new Go.GoVar("fn_cap"), []), new Go.GoInt(1))),
        ]),
      ),
      new Go.GoMutate("i_0_loop", new Go.GoBinOp("+", new Go.GoVar("i_0"), new Go.GoInt(1))),
      new Go.GoMutate("st_1_loop", new Go.GoVar("st_2")),
      new Go.GoContinue("loop"),
      Go.rawGo("}"),
    ]),
  );
  const printedEsc = printDecls(LinearLoopRecordState.optimizeDecls("TestMod")([closureCaptureDecl]));
  assert.ok(printedEsc.includes("clone :="), `closure-captured record state must fail closed:\n${printedEsc}`);
});

test("LinearLoopSlices preserves caller immutability, rollback on Nothing, loop unswitching, and small/large buffer sizes", () => {
  const elemRec = new Go.TypeRecord([
    new Tuple("k", Go.TypeInt64.value),
    new Tuple("s", Go.TypeString.value),
    new Tuple("v", Go.TypeFloat64.value),
  ]);
  const elemSlice = new Go.TypeNativeArray(elemRec);
  const maybeSlots = [elemSlice, Go.TypeBool.value];
  const maybeSlice = new Go.TypeStructValue("Data.Maybe.Maybe", maybeSlots);
  const outerRec = new Go.TypeRecord([new Tuple("items", elemSlice), new Tuple("step", Go.TypeInt64.value)]);

  // Map loop updating field `k`, followed by transactional Maybe loop updating `v`
  // with pure loop-invariant failure guard `((i_0 & 3) == 3) && (e.P_v < 0.0)`, then rollback merge.
  const mapIIFE = new Go.GoCall(
    new Go.GoFuncLit(
      [],
      [
        new Go.GoAssign("traverseId_values_1", new Go.GoRecordFieldAccess(new Go.GoVar("st_1"), "items")),
        new Go.GoAssign(
          "traverseId_output_1",
          new Go.GoCall(new Go.GoVar("make"), [
            Go.rawGo(Go.goTypeToStr(elemSlice)),
            new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("traverseId_values_1")]),
          ]),
        ),
        new Go.GoForRange("traverseId_index_1, traverseId_value_1 := range traverseId_values_1", [
          new Go.GoAssign("el_1", new Go.GoVar("traverseId_value_1")),
          new Go.GoMutate(
            "traverseId_output_1[traverseId_index_1]",
            new Go.GoRecordUpdateNative(elemRec, new Go.GoVar("el_1"), [
              new Tuple(
                "k",
                new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("el_1"), "k"), new Go.GoInt(1)),
              ),
            ]),
          ),
        ]),
      ],
      new Go.GoVar("traverseId_output_1"),
      elemSlice,
    ),
    [],
  );

  const maybeIIFE = new Go.GoCall(
    new Go.GoFuncLit(
      [],
      [
        new Go.GoAssign("traverseMaybe_values_2", new Go.GoRecordFieldAccess(new Go.GoVar("st_2"), "items")),
        new Go.GoAssign(
          "traverseMaybe_output_2",
          new Go.GoCall(new Go.GoVar("make"), [
            Go.rawGo(Go.goTypeToStr(elemSlice)),
            new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("traverseMaybe_values_2")]),
          ]),
        ),
        new Go.GoAssign("traverseMaybe_failed_2", goBool(false)),
        new Go.GoForRange("traverseMaybe_index_2 := range traverseMaybe_values_2", [
          new Go.GoAssign(
            "el_2",
            new Go.GoPrefixOp(
              "&",
              new Go.GoIndex(new Go.GoVar("traverseMaybe_values_2"), new Go.GoVar("traverseMaybe_index_2")),
            ),
          ),
          new Go.GoIfElse(
            new Go.GoBinOp(
              "&&",
              new Go.GoBinOp("==", new Go.GoBinOp("&", new Go.GoVar("i_0"), new Go.GoInt(3)), new Go.GoInt(3)),
              new Go.GoBinOp("<", new Go.GoSelector(new Go.GoVar("el_2"), "P_v"), goFloat("0.0")),
            ),
            [new Go.GoMutate("traverseMaybe_failed_2", goBool(true))],
            [
              new Go.GoAssign(
                "__mdst_2",
                new Go.GoPrefixOp(
                  "&",
                  new Go.GoIndex(new Go.GoVar("traverseMaybe_output_2"), new Go.GoVar("traverseMaybe_index_2")),
                ),
              ),
              new Go.GoMutate("*__mdst_2", new Go.GoPrefixOp("*", new Go.GoVar("el_2"))),
              new Go.GoMutate(
                "__mdst_2.P_v",
                new Go.GoBinOp("+", new Go.GoSelector(new Go.GoVar("el_2"), "P_v"), goFloat("0.5")),
              ),
            ],
          ),
        ]),
        new Go.GoIfElse(
          new Go.GoVar("traverseMaybe_failed_2"),
          [new Go.GoReturn(new Go.GoStructValue("Data.Maybe.Maybe", maybeSlots, [Go.rawGo("nil"), goBool(false)]))],
          [],
        ),
      ],
      new Go.GoStructValue("Data.Maybe.Maybe", maybeSlots, [new Go.GoVar("traverseMaybe_output_2"), goBool(true)]),
      maybeSlice,
    ),
    [],
  );

  const sumItemsDecl = makeDecl(
    "Call_TestMod_sumItems",
    [new Tuple("r_0", outerRec)],
    Go.TypeFloat64.value,
    new Go.GoBlock([
      new Go.GoAssign("vals", new Go.GoRecordFieldAccess(new Go.GoVar("r_0"), "items")),
      new Go.GoAssign("total", goFloat("0.0")),
      new Go.GoForRange("idx := range vals", [
        new Go.GoAssign("e", new Go.GoPrefixOp("&", new Go.GoIndex(new Go.GoVar("vals"), new Go.GoVar("idx")))),
        new Go.GoMutate(
          "total",
          new Go.GoBinOp(
            "+",
            new Go.GoVar("total"),
            new Go.GoBinOp(
              "+",
              new Go.GoCall(new Go.GoVar("float64"), [new Go.GoSelector(new Go.GoVar("e"), "P_k")]),
              new Go.GoSelector(new Go.GoVar("e"), "P_v"),
            ),
          ),
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("total")),
    ]),
  );

  const sliceLoopDecl = makeDecl(
    "Call_TestMod_sliceLoop",
    [
      new Tuple("i_0_loop", Go.TypeInt64.value),
      new Tuple("n_1_loop", Go.TypeInt64.value),
      new Tuple("st_1_loop", outerRec),
    ],
    Go.TypeFloat64.value,
    new Go.GoFor("loop", [
      varInit("i_0", Go.TypeInt64.value, "i_0_loop"),
      varInit("n_1", Go.TypeInt64.value, "n_1_loop"),
      varInit("st_1", outerRec, "st_1_loop"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("i_0"), new Go.GoVar("n_1")),
        [
          new Go.GoReturn(
            new Go.GoCall(
              new Go.GoRef(new GoSymbol.SymbolReference(GoSymbol.generated("TestMod")("Call_TestMod_sumItems"))),
              [new Go.GoVar("st_1")],
            ),
          ),
        ],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoAssign(
        "st_2",
        new Go.GoRecordUpdateNative(outerRec, new Go.GoVar("st_1"), [new Tuple("items", mapIIFE)]),
      ),
      new Go.GoAssign("mb_res", maybeIIFE),
      varZero("st_3", outerRec),
      new Go.GoIfElse(
        new Go.GoSelector(new Go.GoVar("mb_res"), "V1"),
        [
          new Go.GoMutate(
            "st_3",
            new Go.GoRecordUpdateNative(outerRec, new Go.GoVar("st_2"), [
              new Tuple("items", new Go.GoSelector(new Go.GoVar("mb_res"), "V0")),
            ]),
          ),
        ],
        [new Go.GoMutate("st_3", new Go.GoVar("st_2"))],
      ),
      new Go.GoMutate("i_0_loop", new Go.GoBinOp("+", new Go.GoVar("i_0"), new Go.GoInt(1))),
      new Go.GoMutate("n_1_loop", new Go.GoVar("n_1")),
      new Go.GoMutate("st_1_loop", new Go.GoVar("st_3")),
      new Go.GoContinue("loop"),
      Go.rawGo("}"),
    ]),
  );

  const afterSlices = LinearLoopSlices.optimizeDecls("TestMod")([sumItemsDecl, sliceLoopDecl]);
  const afterRec = LinearLoopRecordState.optimizeDecls("TestMod")(afterSlices);
  const afterFusion = SliceLoopFusion.optimizeDecls("TestMod")(afterRec);
  const optPrinted = printDecls(afterFusion);

  assert.ok(optPrinted.includes("__owned_slice_"), `expected entry clone + linear slice reuse:\n${optPrinted}`);
  assert.ok(
    optPrinted.includes("__scratch_buf_") && optPrinted.includes("[32]float64"),
    `expected loop-hoisted stack float64 scratch buffer:\n${optPrinted}`,
  );
  assert.ok(
    optPrinted.includes("if !(((i_0) & (3)) == (3))"),
    `expected pure invariant guard loop unswitching:\n${optPrinted}`,
  );
  assert.ok(
    !optPrinted.includes("clone :="),
    `expected LinearLoopRecordState to remove outer struct clone:\n${optPrinted}`,
  );

  const origPrinted = printDecls([
    makeDecl(
      "Call_TestMod_sliceLoopOrig",
      sliceLoopDecl.value0.params,
      sliceLoopDecl.value0.result,
      sliceLoopDecl.value0.body,
    ),
  ]);

  const goSource = `package main
import (
  "fmt"
  "math"
)
${optPrinted}
${origPrinted}
func main() {
  type Elem = struct{ P_k int64; P_s string; P_v float64 }
  type Outer = struct{ P_items []Elem; P_step int64 }
  // Test sizes spanning stack small-buffer (<=16), single-field scratch (<=32), and heap (>32)
  for _, sz := range []int{0, 1, 5, 16, 20, 32, 48} {
    src := make([]Elem, sz)
    for i := range src {
      v := float64(i) - 3.0
      if i == 0 && sz > 0 { v = math.Copysign(0, -1) }
      src[i] = Elem{P_k: int64(i * 2), P_s: "tag", P_v: v}
    }
    snap := append([]Elem(nil), src...)
    got := Call_TestMod_sliceLoop(0, 8, Outer{P_items: src, P_step: 0})
    want := Call_TestMod_sliceLoopOrig(0, 8, Outer{P_items: snap, P_step: 0})
    if got != want {
      panic(fmt.Sprintf("sz=%d mismatch got=%v want=%v", sz, got, want))
    }
    for i := range src {
      if src[i] != snap[i] {
        panic(fmt.Sprintf("sz=%d caller slice mutated at %d: %+v vs %+v", sz, i, src[i], snap[i]))
      }
    }
  }
  fmt.Println("ok-all-sizes")
}
`;
  assert.equal(compileAndRunGo(goSource), "ok-all-sizes");
});

test("SliceLoopFusion fuses disjoint pointwise loops and multi-reduction calls while failing closed on field dependencies", () => {
  const elemRec = new Go.TypeRecord([
    new Tuple("a", Go.TypeInt64.value),
    new Tuple("b", Go.TypeFloat64.value),
    new Tuple("s", Go.TypeString.value),
  ]);
  const elemSlice = new Go.TypeNativeArray(elemRec);
  const recParam = new Go.TypeRecord([new Tuple("items", elemSlice)]);

  // Two pure module-local reduction helpers (Int + Float64 non-associative left-to-right).
  const sumADecl = makeDecl(
    "Call_TestMod_sumA",
    [new Tuple("r_0", recParam)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("vals", new Go.GoRecordFieldAccess(new Go.GoVar("r_0"), "items")),
      new Go.GoAssign("acc", new Go.GoCall(new Go.GoVar("int32"), [new Go.GoInt(0)])),
      new Go.GoForRange("i := range vals", [
        new Go.GoAssign("el", new Go.GoPrefixOp("&", new Go.GoIndex(new Go.GoVar("vals"), new Go.GoVar("i")))),
        new Go.GoMutate(
          "acc",
          new Go.GoBinOp(
            "+",
            new Go.GoVar("acc"),
            new Go.GoCall(new Go.GoVar("int32"), [new Go.GoSelector(new Go.GoVar("el"), "P_a")]),
          ),
        ),
      ]),
      new Go.GoReturn(new Go.GoCall(new Go.GoVar("int64"), [new Go.GoVar("acc")])),
    ]),
  );

  const sumBDecl = makeDecl(
    "Call_TestMod_sumB",
    [new Tuple("r_0", recParam)],
    Go.TypeFloat64.value,
    new Go.GoBlock([
      new Go.GoAssign("vals", new Go.GoRecordFieldAccess(new Go.GoVar("r_0"), "items")),
      new Go.GoAssign("acc", goFloat("0.0")),
      new Go.GoForRange("i := range vals", [
        new Go.GoAssign("el", new Go.GoPrefixOp("&", new Go.GoIndex(new Go.GoVar("vals"), new Go.GoVar("i")))),
        new Go.GoMutate("acc", new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoSelector(new Go.GoVar("el"), "P_b"))),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  );

  const callerDecl = makeDecl(
    "Call_TestMod_runBoth",
    [new Tuple("r_0", recParam)],
    Go.TypeFloat64.value,
    new Go.GoBlock([
      // Two consecutive disjoint pointwise loops (P_a and P_b) -> MUST fuse into 1 loop!
      new Go.GoAssign("vals1", new Go.GoRecordFieldAccess(new Go.GoVar("r_0"), "items")),
      new Go.GoForRange("i1 := range vals1", [
        new Go.GoAssign("p1", new Go.GoPrefixOp("&", new Go.GoIndex(new Go.GoVar("vals1"), new Go.GoVar("i1")))),
        new Go.GoMutate("p1.P_a", new Go.GoBinOp("+", new Go.GoSelector(new Go.GoVar("p1"), "P_a"), new Go.GoInt(3))),
      ]),
      new Go.GoAssign("vals2", new Go.GoRecordFieldAccess(new Go.GoVar("r_0"), "items")),
      new Go.GoForRange("i2 := range vals2", [
        new Go.GoAssign("p2", new Go.GoPrefixOp("&", new Go.GoIndex(new Go.GoVar("vals2"), new Go.GoVar("i2")))),
        new Go.GoMutate("p2.P_b", new Go.GoBinOp("+", new Go.GoSelector(new Go.GoVar("p2"), "P_b"), goFloat("0.125"))),
      ]),
      // Unconditional call to both reductions on same slice -> MUST fuse into 1 loop!
      new Go.GoReturn(
        new Go.GoBinOp(
          "+",
          new Go.GoCall(new Go.GoVar("float64"), [
            new Go.GoCall(
              new Go.GoRef(new GoSymbol.SymbolReference(GoSymbol.generated("TestMod")("Call_TestMod_sumA"))),
              [new Go.GoVar("r_0")],
            ),
          ]),
          new Go.GoCall(
            new Go.GoRef(new GoSymbol.SymbolReference(GoSymbol.generated("TestMod")("Call_TestMod_sumB"))),
            [new Go.GoVar("r_0")],
          ),
        ),
      ),
    ]),
  );

  // Overlapping field dependency: loop 2 reads P_a written by loop 1 -> MUST NOT fuse!
  const dependentDecl = makeDecl(
    "Call_TestMod_dependent",
    [new Tuple("r_0", recParam)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("vals1", new Go.GoRecordFieldAccess(new Go.GoVar("r_0"), "items")),
      new Go.GoForRange("i1 := range vals1", [
        new Go.GoAssign("p1", new Go.GoPrefixOp("&", new Go.GoIndex(new Go.GoVar("vals1"), new Go.GoVar("i1")))),
        new Go.GoMutate("p1.P_a", new Go.GoBinOp("+", new Go.GoSelector(new Go.GoVar("p1"), "P_a"), new Go.GoInt(1))),
      ]),
      new Go.GoAssign("vals2", new Go.GoRecordFieldAccess(new Go.GoVar("r_0"), "items")),
      new Go.GoForRange("i2 := range vals2", [
        new Go.GoAssign("p2", new Go.GoPrefixOp("&", new Go.GoIndex(new Go.GoVar("vals2"), new Go.GoVar("i2")))),
        new Go.GoMutate(
          "p2.P_b",
          new Go.GoCall(new Go.GoVar("float64"), [new Go.GoSelector(new Go.GoVar("p2"), "P_a")]),
        ),
      ]),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  );

  const fusedDecls = SliceLoopFusion.optimizeDecls("TestMod")([sumADecl, sumBDecl, callerDecl, dependentDecl]);
  const callerPrinted = Printer.printGoDecl(fusedDecls[2]);
  const depPrinted = Printer.printGoDecl(fusedDecls[3]);

  const callerLoops = (callerPrinted.match(/for .* range /g) || []).length;
  assert.equal(
    callerLoops,
    2,
    `expected 1 fused pointwise loop + 1 fused reduction loop (total 2), got ${callerLoops}:\n${callerPrinted}`,
  );
  assert.ok(
    !callerPrinted.includes("Call_TestMod_sumA") && !callerPrinted.includes("Call_TestMod_sumB"),
    `expected both reductions fused:\n${callerPrinted}`,
  );

  const depLoops = (depPrinted.match(/for .* range /g) || []).length;
  assert.equal(depLoops, 2, `dependent loops sharing field P_a must not fuse:\n${depPrinted}`);

  const goSource = `package main
import "fmt"
${printDecls(fusedDecls)}
func main() {
  type Elem = struct{ P_a int64; P_b float64; P_s string }
  type Outer = struct{ P_items []Elem }
  // Include non-associative float64 magnitudes: (1e16 + 1.0) - 1e16 == 0.0 vs 1e16 + (1.0 - 1e16) == 1.0
  items := []Elem{
    {P_a: 2147483646, P_b: 1e16, P_s: "a"},
    {P_a: 10, P_b: 1.0, P_s: "b"},
    {P_a: -5, P_b: -1e16, P_s: "c"},
  }
  got := Call_TestMod_runBoth(Outer{P_items: items})
  var wantA int32
  var wantB float64
  for _, e := range []Elem{{2147483649, 1e16 + 0.125, "a"}, {13, 1.125, "b"}, {-2, -1e16 + 0.125, "c"}} {
    wantA += int32(e.P_a)
    wantB += e.P_b
  }
  want := float64(int64(wantA)) + wantB
  if got != want {
    panic(fmt.Sprintf("fusion mismatch got=%v want=%v", got, want))
  }
  fmt.Println("ok-fused")
}
`;
  assert.equal(compileAndRunGo(goSource), "ok-fused");
});

test("Printer flattens nested GoRecordUpdateNative inside GoStructValue without intermediate struct copies", () => {
  const innerRec = new Go.TypeRecord([new Tuple("x", Go.TypeInt64.value), new Tuple("y", Go.TypeFloat64.value)]);
  const maybeSlots = [innerRec, Go.TypeBool.value];
  const maybeInner = new Go.TypeStructValue("Data.Maybe.Maybe", maybeSlots);
  const outerRec = new Go.TypeRecord([new Tuple("item", maybeInner), new Tuple("name", Go.TypeString.value)]);

  const update = new Go.GoRecordUpdateNative(outerRec, new Go.GoVar("rec"), [
    new Tuple(
      "item",
      new Go.GoStructValue("Data.Maybe.Maybe", maybeSlots, [
        new Go.GoRecordUpdateNative(
          innerRec,
          new Go.GoSelector(new Go.GoRecordFieldAccess(new Go.GoVar("rec"), "item"), "V0"),
          [new Tuple("x", new Go.GoInt(42))],
        ),
        goBool(true),
      ]),
    ),
  ]);
  const printed = Printer.printGoExpr(update);
  assert.ok(printed.includes("clone.P_item.V0.P_x = 42"), `expected flattened GoStructValue update:\n${printed}`);
  assert.ok(printed.includes("clone.P_item.V1 = true"), `expected tag field update:\n${printed}`);
  assert.equal(
    (printed.match(/clone :=/g) || []).length,
    1,
    `expected single outer clone, no nested inner clone:\n${printed}`,
  );
});
