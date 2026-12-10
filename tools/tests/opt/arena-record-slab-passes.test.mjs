import assert from "node:assert/strict";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { SymbolReference, generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as InterpreterArena from "../../../output/Gopurs.Opt.Linear.InterpreterArena/index.js";
import * as LinearArraySnoc from "../../../output/Gopurs.Opt.Linear.LinearArraySnoc/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";
import * as LinearRecordState from "../../../output/Gopurs.Opt.Linear.LinearRecordState/index.js";
import * as OwnedListLoops from "../../../output/Gopurs.Opt.Linear.OwnedListLoops/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as SlabLoops from "../../../output/Gopurs.Opt.Linear.SlabLoops/index.js";
import * as SliceProducerFusion from "../../../output/Gopurs.Opt.Fusion.SliceProducerFusion/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";

const rt = (m) => new Go.GoSelector(new Go.GoVar("gopurs_runtime"), m);
const printAll = (decls) => decls.map(printGoDecl).join("\n");

test("LinearRecordState synthesizes void *GRec companion for linear record-updating loop helpers and fails closed on aliasing", () => {
  const recTy = new Go.TypeRecord([
    new Tuple("a", Go.TypeInt64.value),
    new Tuple("b", Go.TypeInt64.value),
    new Tuple("c", Go.TypeInt64.value),
  ]);
  const stepSym = generated("M")("Call_M_step");
  const stepFn = new Go.GoFunctionDecl({
    name: stepSym,
    params: [new Tuple("st", recTy), new Tuple("x", Go.TypeInt64.value)],
    result: recTy,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoRecordUpdateNative(recTy, new Go.GoVar("st"), [
          new Tuple(
            "a",
            new Go.GoCall(rt("IntAdd"), [new Go.GoRecordFieldAccess(new Go.GoVar("st"), "a"), new Go.GoVar("x")]),
          ),
        ]),
      ),
    ]),
  });

  const makeDriver = (escapeAlias) =>
    new Go.GoFunctionDecl({
      name: generated("M")("Call_M_run"),
      params: [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoAssign(
          "acc",
          new Go.GoRecordDict(recTy, [
            new Tuple("a", new Go.GoInt(0)),
            new Tuple("b", new Go.GoInt(1)),
            new Tuple("c", new Go.GoInt(2)),
          ]),
        ),
        new Go.GoForRange("_, x := range xs", [
          ...(escapeAlias
            ? [new Go.GoAssign("snap", new Go.GoVar("acc")), new Go.GoMutate("_", new Go.GoVar("snap"))]
            : []),
          new Go.GoMutate(
            "acc",
            new Go.GoCall(new Go.GoRef(new SymbolReference(stepSym)), [new Go.GoVar("acc"), new Go.GoVar("x")]),
          ),
        ]),
        new Go.GoReturn(new Go.GoRecordFieldAccess(new Go.GoVar("acc"), "a")),
      ]),
    });

  // Positive: linear record accumulator in loop uses `Call_M_step___gopurs_mut(&acc, x)`.
  const outPos = printAll(LinearRecordState.optimizeDecls("M")([stepFn, makeDriver(false)]));
  assert.match(outPos, /func Call_M_step___gopurs_mut\(st \*struct\{/);
  assert.match(outPos, /Call_M_step___gopurs_mut\(&\(acc\), x\)/);

  // Negative: helper whose parameter escapes into a closure must NOT get a mut companion.
  const escapingStep = new Go.GoFunctionDecl({
    name: stepSym,
    params: [new Tuple("st", recTy), new Tuple("x", Go.TypeInt64.value)],
    result: recTy,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "f",
        new Go.GoFuncLit(
          [new Tuple("_", Go.TypeValue.value)],
          [],
          new Go.GoRecordFieldAccess(new Go.GoVar("st"), "a"),
          Go.TypeInt64.value,
        ),
      ),
      new Go.GoMutate("_", new Go.GoVar("f")),
      new Go.GoReturn(new Go.GoRecordUpdateNative(recTy, new Go.GoVar("st"), [new Tuple("a", new Go.GoVar("x"))])),
    ]),
  });
  const outNeg = printAll(LinearRecordState.optimizeDecls("M")([escapingStep, makeDriver(false)]));
  assert.doesNotMatch(outNeg, /Call_M_step___gopurs_mut/);
});

test("InterpreterArena lifts unary ADT closures, inlines straight-line arena arms into O(1) switch, and fails closed when prog escapes", () => {
  const ctorSym = generated("M")("Constructor_M_Pure");
  const capSym = generated("M")("Cap1_M_0");
  const capDecl = new Go.GoFunctionDecl({
    name: capSym,
    params: [new Tuple("k", Go.TypeInt64.value), new Tuple("arg", Go.TypeValue.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoBoxStructPointer(
          "111111",
          new Go.GoConstructor(
            "Pure",
            ctorSym,
            [],
            [new Go.GoCall(rt("IntAdd"), [new Go.GoVar("k"), new Go.GoSelector(new Go.GoVar("arg"), "IntVal")])],
          ),
        ),
      ),
    ]),
  });

  const makeRunner = (escapes) =>
    new Go.GoFunctionDecl({
      name: generated("M")("Call_M_run"),
      params: [new Tuple("p0", Go.TypeValue.value)],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        Go.rawGo("var prog_loop gopurs_runtime.Value = p0"),
        Go.rawGo("_ = prog_loop"),
        new Go.GoFor("run", [
          Go.rawGo("var prog gopurs_runtime.Value = prog_loop"),
          Go.rawGo("_ = prog"),
          ...(escapes
            ? [
                new Go.GoAssign("leaked", new Go.GoCall(new Go.GoVar("externalSink"), [new Go.GoVar("prog")])),
                Go.rawGo("_ = leaked"),
              ]
            : []),
          new Go.GoIfElse(
            Go.rawGo("(prog.Type == 9 && prog.IntVal == 111111)"),
            [
              new Go.GoReturn(
                new Go.GoSelector(new Go.GoConstructorAccess(new Go.GoVar("prog"), ctorSym, [], 0, false), "IntVal"),
              ),
            ],
            [],
          ),
          new Go.GoMutate(
            "prog_loop",
            new Go.GoCall(rt("Apply"), [
              new Go.GoConstructorAccess(new Go.GoVar("prog"), ctorSym, [], 1, false),
              new Go.GoCall(rt("Int"), [new Go.GoInt(1)]),
            ]),
          ),
          new Go.GoContinue("run"),
        ]),
      ]),
    });

  // Positive: synthesizes IaArena_M_0 and inlines Cap1_M_0 directly into switch arm (no Cap1_M_0___ia call).
  const outPos = printAll(InterpreterArena.optimizeDecls("M")([capDecl, makeRunner(false)]));
  assert.match(outPos, /type IaArena_M_0 struct/);
  assert.match(outPos, /FuncCapIntPtr\(Cap1_M_0\)/);
  assert.match(outPos, /__ia\.S0\.V0 =/);
  assert.doesNotMatch(outPos, /func Cap1_M_0___ia/);

  // Negative: escaping `prog` into external call fails closed without arena or switch.
  const outNeg = printAll(InterpreterArena.optimizeDecls("M")([capDecl, makeRunner(true)]));
  assert.doesNotMatch(outNeg, /IaArena_M_0/);
  assert.doesNotMatch(outNeg, /FuncCapIntPtr/);
});

test("LinearOrdMapOwned promotes fresh-owned unique-slice slot snoc to AppendGrow and fails closed when a shared slice parameter is inserted", () => {
  const snocSym = generated("Data_Array")("Call_Data_Array_snoc__1");
  const sliceTy = new Go.TypeNativeArray(Go.TypeInt64.value);
  const boxSliceFn = new Go.GoFuncBlock(
    [new Tuple("_s", sliceTy)],
    [new Go.GoReturn(new Go.GoCall(rt("IntArray"), [new Go.GoVar("_s")]))],
    Go.TypeValue.value,
  );

  const addFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_add"),
    params: [
      new Tuple("k", Go.TypeInt64.value),
      new Tuple("x", Go.TypeInt64.value),
      new Tuple("m", Go.TypeValue.value),
    ],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "res",
        new Go.GoCall(
          new Go.GoFuncBlock(
            [new Tuple("_k", Go.TypeInt64.value), new Tuple("_m", Go.TypeValue.value)],
            [
              new Go.GoAssign(
                "_unbox",
                new Go.GoFuncBlock(
                  [new Tuple("_v", Go.TypeValue.value)],
                  [new Go.GoReturn(new Go.GoCall(rt("BorrowIntArray"), [new Go.GoVar("_v")]))],
                  sliceTy,
                ),
              ),
              Go.rawGo("_v, _ok := gopurs_runtime.OrdMapLookupIntTyped(_k, _m, _unbox)"),
              new Go.GoReturn(
                new Go.GoStructValue(
                  "Data.Maybe.Maybe",
                  [sliceTy, Go.TypeBool.value],
                  [new Go.GoVar("_v"), new Go.GoVar("_ok")],
                ),
              ),
            ],
            new Go.TypeStructValue("Data.Maybe.Maybe", [sliceTy, Go.TypeBool.value]),
          ),
          [new Go.GoVar("k"), new Go.GoVar("m")],
        ),
      ),
      new Go.GoIfElse(
        new Go.GoPrefixOp("!", new Go.GoStructAccess(new Go.GoVar("res"), "V1")),
        [
          new Go.GoReturn(
            new Go.GoCall(rt("OrdMapInsertIntTyped"), [
              new Go.GoVar("k"),
              Go.rawGo("[]int64{x}"),
              new Go.GoVar("m"),
              boxSliceFn,
            ]),
          ),
        ],
        [
          new Go.GoReturn(
            new Go.GoCall(rt("OrdMapInsertIntTyped"), [
              new Go.GoVar("k"),
              new Go.GoCall(new Go.GoRef(new SymbolReference(snocSym)), [Go.rawGo("res.V0"), new Go.GoVar("x")]),
              new Go.GoVar("m"),
              boxSliceFn,
            ]),
          ),
        ],
      ),
    ]),
  });

  // Positive: only fresh literal `[]int64{x}` and `snoc` inserted -> emits `OrdMapIsFreshOwned` + `AppendGrow`.
  const outPos = printAll(LinearOrdMapOwned.optimizeDecls("M")([addFn]));
  assert.match(outPos, /OrdMapLookupSlotIntTyped/);
  assert.match(outPos, /OrdMapIsFreshOwned\(m\)/);
  assert.match(outPos, /AppendGrow\(res\.V0, x\)/);

  // Negative: another function inserts an external slice parameter `xs` -> fails closed, keeps `snoc`.
  const badInserter = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_putShared"),
    params: [new Tuple("k", Go.TypeInt64.value), new Tuple("xs", sliceTy), new Tuple("m", Go.TypeValue.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoCall(rt("OrdMapInsertIntTyped"), [
          new Go.GoVar("k"),
          new Go.GoVar("xs"),
          new Go.GoVar("m"),
          boxSliceFn,
        ]),
      ),
    ]),
  });
  const outNeg = printAll(LinearOrdMapOwned.optimizeDecls("M")([addFn, badInserter]));
  assert.match(outNeg, /OrdMapLookupSlotIntTyped/);
  assert.doesNotMatch(outNeg, /OrdMapIsFreshOwned/);
  assert.doesNotMatch(outNeg, /AppendGrow/);
});

test("LinearArraySnoc promotes snoc inside value switch groups and chained fresh folds", () => {
  const snocSym = generated("Data_Array")("Call_Data_Array_snoc__1");
  const sliceTy = new Go.TypeNativeArray(Go.TypeInt64.value);
  const fn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_collect"),
    params: [new Tuple("xs", new Go.TypeNativeArray(Go.TypeValue.value))],
    result: sliceTy,
    body: new Go.GoBlock([
      new Go.GoAssign("res", Go.rawGo("[]int64{}")),
      new Go.GoForRange("_, v := range xs", [
        Go.rawGo("if v.Type == 9 {"),
        Go.rawGo("switch v.IntVal {"),
        Go.rawGo("case 1:"),
        new Go.GoMutate(
          "res",
          new Go.GoCall(new Go.GoRef(new SymbolReference(snocSym)), [new Go.GoVar("res"), new Go.GoInt(1)]),
        ),
        Go.rawGo("goto end_sw_1"),
        Go.rawGo("} }"),
        Go.rawGo("end_sw_1:"),
      ]),
      new Go.GoReturn(new Go.GoVar("res")),
    ]),
  });

  const out = printAll(LinearArraySnoc.optimizeDecls("M")([fn]));
  assert.match(out, /gopurs_runtime\.AppendGrow\(res, 1\)/);
  assert.doesNotMatch(out, /Call_Data_Array_snoc__1/);
});

test("OwnedListLoops versionAsciiLoops hoists constant BorrowStringArray, versions GoForRange with lexical scope, and simplifies dominated ASCII predicates and CharCode", () => {
  const isDigitSym = generated("M")("Call_M_isDigit");
  const constArrSym = generated("M")("Get_M_alphabet");
  const isDigitDecl = new Go.GoFunctionDecl({
    name: isDigitSym,
    params: [new Tuple("c", Go.TypeString.value)],
    result: Go.TypeBool.value,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoBinOp(
          "&&",
          new Go.GoBinOp(
            "!=",
            new Go.GoBinOp(
              "||",
              new Go.GoBinOp("==", new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("c")]), new Go.GoInt(0)),
              new Go.GoBinOp("<", new Go.GoIndex(new Go.GoVar("c"), new Go.GoInt(0)), Go.rawGo("byte(48)")),
            ),
            Go.rawGo("true"),
          ),
          new Go.GoBinOp(
            "!=",
            new Go.GoBinOp(
              "&&",
              new Go.GoBinOp(">", new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("c")]), new Go.GoInt(0)),
              new Go.GoBinOp(
                "||",
                new Go.GoBinOp(">", new Go.GoIndex(new Go.GoVar("c"), new Go.GoInt(0)), Go.rawGo("byte(57)")),
                new Go.GoBinOp(
                  "&&",
                  new Go.GoBinOp("==", new Go.GoIndex(new Go.GoVar("c"), new Go.GoInt(0)), Go.rawGo("byte(57)")),
                  new Go.GoBinOp(">", new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("c")]), new Go.GoInt(1)),
                ),
              ),
            ),
            Go.rawGo("true"),
          ),
        ),
      ),
    ]),
  });

  const scanDecl = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_scan"),
    params: [new Tuple("words", new Go.TypeNativeArray(Go.TypeString.value))],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("sum", new Go.GoInt(0)),
      new Go.GoForRange("_, w := range words", [
        // __ascii_w is declared INSIDE the outer loop -> must NOT be tested outside the outer loop!
        Go.rawGo("__ascii_w := gopurs_runtime.StringIsASCIIFast(w)"),
        new Go.GoAssign(
          "alpha",
          new Go.GoCall(rt("BorrowStringArray"), [new Go.GoCall(new Go.GoRef(new SymbolReference(constArrSym)), [])]),
        ),
        new Go.GoMutate("_", new Go.GoVar("alpha")),
        new Go.GoForRange("i := int64(0); i < int64(len(w)); i++", [
          Go.rawGo("var c string"),
          Go.rawGo("var ok bool"),
          Go.rawGo(
            "if __ascii_w { if uint64(i) < uint64(len(w)) { c = w[i:i+1]; ok = true } } else { c, ok = gopurs_runtime.StringCharAtCU(i, w) }",
          ),
          new Go.GoAssign(
            "mb",
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [Go.TypeString.value, Go.TypeBool.value],
              [new Go.GoVar("c"), new Go.GoVar("ok")],
            ),
          ),
          new Go.GoIfElse(
            new Go.GoBinOp(
              "&&",
              Go.rawGo("mb.V1"),
              new Go.GoCall(new Go.GoRef(new SymbolReference(isDigitSym)), [Go.rawGo("mb.V0")]),
            ),
            [
              new Go.GoMutate(
                "sum",
                new Go.GoBinOp("+", new Go.GoVar("sum"), new Go.GoCall(rt("CharCode"), [Go.rawGo("mb.V0")])),
              ),
              Go.rawGo("goto __loop_done_42"),
            ],
            [],
          ),
          Go.rawGo("__loop_done_42: ;"),
        ]),
      ]),
      new Go.GoReturn(new Go.GoVar("sum")),
    ]),
  });

  const out = printAll(OwnedListLoops.versionAsciiLoops([isDigitDecl, scanDecl]));
  // Constant BorrowStringArray hoisted BEFORE outer loop
  const hoistIdx = out.indexOf("__hoist_arr_0 := gopurs_runtime.BorrowStringArray(Get_M_alphabet())");
  const outerLoopIdx = out.indexOf("for _, w := range words");
  assert.ok(hoistIdx > 0 && hoistIdx < outerLoopIdx, "expected BorrowStringArray hoisted before outer loop");
  // __ascii_w must only be tested AFTER its declaration inside the outer loop
  const declAsciiIdx = out.indexOf("__ascii_w := gopurs_runtime.StringIsASCIIFast(w)");
  const testAsciiIdx = out.indexOf("if __ascii_w {");
  assert.ok(testAsciiIdx > declAsciiIdx, "expected lexical scoping: if __ascii_w only after decl");
  // Dominated ASCII branch simplifies isDigit to byte range, CharCode to int64(c), and unboxes mb to byte + bool
  assert.match(out, /var c byte/);
  assert.match(out, /\(c\) >= \(byte\(48\)\)/);
  assert.match(out, /\(c\) <= \(byte\(57\)\)/);
  assert.match(out, /int64\(c\)/);
  // Labels with `: ;` suffix inside versioned loops are renamed cleanly in the fallback branch
  assert.match(out, /__loop_done_42: ;/);
  assert.match(out, /__loop_done_42__avfb: ;/);
  assert.match(out, /goto __loop_done_42__avfb/);
});

test("SlabLoops resets hoisted __rslab indices per loop iteration when pure parser AST never escapes and includes IntMulSlow/StringIsASCIIFast", () => {
  const ctorSym = generated("M")("Constructor_M_Node");
  const parseSym = generated("M")("Call_M_parse");
  const evalSym = generated("M")("Call_M_eval");
  const parseDecl = new Go.GoFunctionDecl({
    name: parseSym,
    params: [new Tuple("s", Go.TypeString.value), new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        Go.rawGo("gopurs_runtime.StringIsASCIIFast(s)"),
        [
          new Go.GoIfElse(
            new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)),
            [
              new Go.GoReturn(
                new Go.GoCall(rt("Int"), [new Go.GoCall(rt("IntMulSlow"), [new Go.GoVar("n"), new Go.GoInt(3)])]),
              ),
            ],
            [],
          ),
        ],
        [],
      ),
      new Go.GoReturn(
        new Go.GoBoxStructPointer(
          "222222",
          new Go.GoConstructor(
            "Node",
            ctorSym,
            [],
            [
              new Go.GoCall(new Go.GoRef(new SymbolReference(parseSym)), [
                new Go.GoVar("s"),
                new Go.GoBinOp("-", new Go.GoVar("n"), new Go.GoInt(1)),
              ]),
            ],
          ),
        ),
      ),
    ]),
  });
  const evalDecl = new Go.GoFunctionDecl({
    name: evalSym,
    params: [new Tuple("ast", Go.TypeValue.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([new Go.GoReturn(new Go.GoSelector(new Go.GoVar("ast"), "IntVal"))]),
  });
  const makeLoopDecl = (escapes) =>
    new Go.GoFunctionDecl({
      name: generated("M")("Call_M_runAll"),
      params: [new Tuple("xs", new Go.TypeNativeArray(Go.TypeString.value))],
      result: escapes ? Go.TypeValue.value : Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoAssign("acc", escapes ? Go.rawGo("gopurs_runtime.Value{}") : new Go.GoInt(0)),
        new Go.GoForRange("_, s := range xs", [
          new Go.GoAssign(
            "ast",
            new Go.GoCall(new Go.GoRef(new SymbolReference(parseSym)), [new Go.GoVar("s"), new Go.GoInt(4)]),
          ),
          escapes
            ? new Go.GoMutate("acc", new Go.GoVar("ast"))
            : new Go.GoMutate(
                "acc",
                new Go.GoBinOp(
                  "+",
                  new Go.GoVar("acc"),
                  new Go.GoCall(new Go.GoRef(new SymbolReference(evalSym)), [new Go.GoVar("ast")]),
                ),
              ),
        ]),
        new Go.GoReturn(new Go.GoVar("acc")),
      ]),
    });

  // Positive: pure parser with IntMulSlow & StringIsASCIIFast + scalar eval -> resets `__rslab_h_0.I0 = 0` each iteration!
  const outPos = printAll(SlabLoops.optimizeDecls("M")([parseDecl, evalDecl, makeLoopDecl(false)]));
  assert.match(outPos, /__rslab_h_0\.I0 = 0/);

  // Negative: when `ast` escapes into loop-carried `acc`, slab MUST NOT reset!
  const outNeg = printAll(SlabLoops.optimizeDecls("M")([parseDecl, evalDecl, makeLoopDecl(true)]));
  assert.match(outNeg, /__rslab_h_0 :=/);
  assert.doesNotMatch(outNeg, /__rslab_h_0\.I0 = 0/);
});

test("STArrayLoops eliminates masked-shift bounds checks, dead local BoxMaybe allocations, and fails closed on unmasked indices", () => {
  const makeBloomDecl = (masked) =>
    new Go.GoFunctionDecl({
      name: generated("M")("Call_M_bloom"),
      params: [new Tuple("n", Go.TypeInt64.value), new Tuple("words", Go.TypeValue.value)],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoAssign("acc", new Go.GoInt(0)),
        new Go.GoForRange("i := int64(0); i < n; i++", [
          new Go.GoAssign(
            "pos",
            masked ? new Go.GoBinOp("&", new Go.GoVar("i"), Go.rawGo("16383")) : new Go.GoVar("i"),
          ),
          new Go.GoAssign(
            "wIdx",
            new Go.GoCall(rt("IntZshr"), [
              new Go.GoVar("pos"),
              new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(4)]),
            ]),
          ),
          new Go.GoAssign("__stPkArr_1", new Go.GoVar("words")),
          new Go.GoAssign("__stPkIdx_1", new Go.GoVar("wIdx")),
          Go.rawGo("var __stPkVal_1 int64"),
          new Go.GoIfElse(
            Go.rawGo(
              "__stPkSl_1 := gopurs_runtime.STArrayInts(__stPkArr_1); uint64(__stPkIdx_1) < uint64(len(__stPkSl_1))",
            ),
            [new Go.GoMutate("__stPkVal_1", Go.rawGo("__stPkSl_1[__stPkIdx_1]"))],
            [
              new Go.GoAssign(
                "__stPkSlow_1",
                new Go.GoCall(rt("STArrayPeekIntMaybeSlow"), [
                  new Go.GoVar("__stPkArr_1"),
                  new Go.GoVar("__stPkIdx_1"),
                ]),
              ),
              new Go.GoIfElse(
                new Go.GoSelector(new Go.GoVar("__stPkSlow_1"), "V1"),
                [new Go.GoMutate("__stPkVal_1", new Go.GoSelector(new Go.GoVar("__stPkSlow_1"), "V0"))],
                [new Go.GoMutate("__stPkVal_1", new Go.GoInt(0))],
              ),
            ],
          ),
          new Go.GoMutate("acc", new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoVar("__stPkVal_1"))),
        ]),
        new Go.GoReturn(new Go.GoVar("acc")),
      ]),
    });

  // Positive: `(i & 16383) >>> 4` proves index in [0, 1023] -> guard `len(sl) > 1023` & unchecked load in fast loop!
  const outPos = printAll(STArrayLoops.optimizeDecls("M")([makeBloomDecl(true)]));
  assert.match(outPos, /len\(__st_h___stPkSl_1\) > 1023/);

  // Negative: unmasked `i >>> 4` has no static bound -> keeps per-access check & no `> 1023`.
  const outNeg = printAll(STArrayLoops.optimizeDecls("M")([makeBloomDecl(false)]));
  assert.doesNotMatch(outNeg, /> 1023/);

  // Dead local BoxMaybe elimination: positive (unboxed) vs negative (escapes via return).
  const boxRaw = Go.rawGo(
    "func() gopurs_runtime.Value {\n\t\t\t\t_v := top\n\t\t\t\tif _v.V1 {\n\t\t\t\t\treturn gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}\n\t\t\t\t}\n\t\t\t\treturn gopurs_runtime.Value{Type: 9, IntVal: 930809136}\n\t\t\t}()",
  );
  const maybeDeadFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_unboxDead"),
    params: [new Tuple("top", new Go.TypeStructValue("Data.Maybe.Maybe", [Go.TypeValue.value, Go.TypeBool.value]))],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("mb", boxRaw),
      Go.rawGo("_ = mb"),
      new Go.GoIfElse(
        Go.rawGo("(mb.Type == 9 && mb.IntVal == 930809136 && mb.UnsafePtr != nil)"),
        [
          new Go.GoReturn(
            new Go.GoSelector(
              Go.rawGo("(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(mb.UnsafePtr).V0"),
              "IntVal",
            ),
          ),
        ],
        [new Go.GoReturn(new Go.GoInt(0))],
      ),
    ]),
  });
  const outUnboxPos = printAll(STArrayLoops.optimizeDecls("M")([maybeDeadFn]));
  assert.doesNotMatch(outUnboxPos, /Constructor_Data_Maybe_Just/);
  assert.match(outUnboxPos, /if \(top\.V1\)/);
  assert.match(outUnboxPos, /return top\.V0\.IntVal/);

  const maybeEscapingFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_keepEscaping"),
    params: [new Tuple("top", new Go.TypeStructValue("Data.Maybe.Maybe", [Go.TypeValue.value, Go.TypeBool.value]))],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([new Go.GoAssign("mb", boxRaw), new Go.GoReturn(new Go.GoVar("mb"))]),
  });
  const outUnboxNeg = printAll(STArrayLoops.optimizeDecls("M")([maybeEscapingFn]));
  assert.match(outUnboxNeg, /Constructor_Data_Maybe_Just/);
});

test("SliceProducerFusion fails closed on variadic append(res, xs...) spread", () => {
  const prodSym = generated("M")("Call_M_flatten");
  const sliceTy = new Go.TypeNativeArray(Go.TypeInt64.value);
  const prodFn = new Go.GoFunctionDecl({
    name: prodSym,
    params: [new Tuple("xss", new Go.TypeNativeArray(sliceTy))],
    result: sliceTy,
    body: new Go.GoBlock([
      new Go.GoAssign("res", Go.rawGo("[]int64{}")),
      new Go.GoForRange("_, xs := range xss", [
        new Go.GoMutate("res", new Go.GoCall(new Go.GoVar("append"), [new Go.GoVar("res"), Go.rawGo("xs...")])),
      ]),
      new Go.GoReturn(new Go.GoVar("res")),
    ]),
  });
  const consFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_sumFlat"),
    params: [new Tuple("xss", new Go.TypeNativeArray(sliceTy))],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("sum", new Go.GoInt(0)),
      new Go.GoAssign("arr", new Go.GoCall(new Go.GoRef(new SymbolReference(prodSym)), [new Go.GoVar("xss")])),
      new Go.GoForRange("_, v := range arr", [
        new Go.GoMutate("sum", new Go.GoBinOp("+", new Go.GoVar("sum"), new Go.GoVar("v"))),
      ]),
      new Go.GoReturn(new Go.GoVar("sum")),
    ]),
  });
  const out = printAll(SliceProducerFusion.optimizeDecls("M")([prodFn, consFn]));
  assert.doesNotMatch(out, /v := xs\.\.\./);
  assert.match(out, /append\(res, xs\.\.\.\)/);
});
