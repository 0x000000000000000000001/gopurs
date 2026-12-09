import assert from "node:assert/strict";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as ClosedAdtHoist from "../../../output/Gopurs.Opt.Calls.ClosedAdtHoist/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as LinearArraySnoc from "../../../output/Gopurs.Opt.Linear.LinearArraySnoc/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";
import * as LinearStringBuilder from "../../../output/Gopurs.Opt.Linear.LinearStringBuilder/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
import * as SlabLoops from "../../../output/Gopurs.Opt.Linear.SlabLoops/index.js";

const rt = (m) => new Go.GoSelector(new Go.GoVar("gopurs_runtime"), m);
const printAll = (decls) => decls.map(printGoDecl).join("\n");

test("LinearArraySnoc promotes fresh ([]T)(nil) loop accumulator and rejects aliased or read-after-snoc loops", () => {
  const snocRef = new Go.GoRef(new SymbolReference(generated("Data_Array")("Call_Data_Array_snoc__123")));
  const fnPos = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_collect"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: new Go.TypeNativeArray(Go.TypeInt64.value),
    body: new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var acc_loop []int64", Go.rawGo("([]int64)(nil)")),
      new Go.GoFor("loop", [
        new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
        new Go.GoMutate("var acc []int64", new Go.GoVar("acc_loop")),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("acc"))],
          [],
        ),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoMutate("acc_loop", new Go.GoCall(snocRef, [new Go.GoVar("acc"), new Go.GoVar("i")])),
        new Go.GoContinue("loop"),
      ]),
    ]),
  });

  const outPos = printAll(LinearArraySnoc.optimizeDecls("M")([fnPos]));
  assert.match(outPos, /gopurs_runtime\.AppendGrow\(acc, i\)/, "expected linear snoc promoted to AppendGrow");
  assert.doesNotMatch(outPos, /Call_Data_Array_snoc__123/, "snoc call should be replaced");

  // Negative: read-after-snoc of old alias `acc` must fail closed.
  const fnNeg = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_collectBad"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: new Go.TypeNativeArray(Go.TypeInt64.value),
    body: new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var acc_loop []int64", Go.rawGo("([]int64)(nil)")),
      new Go.GoFor("loop", [
        new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
        new Go.GoMutate("var acc []int64", new Go.GoVar("acc_loop")),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("acc"))],
          [],
        ),
        new Go.GoMutate("acc_loop", new Go.GoCall(snocRef, [new Go.GoVar("acc"), new Go.GoVar("i")])),
        new Go.GoAssign("badLen", new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("acc")])),
        new Go.GoMutate("i_loop", new Go.GoVar("badLen")),
        new Go.GoContinue("loop"),
      ]),
    ]),
  });

  const outNeg = printAll(LinearArraySnoc.optimizeDecls("M")([fnNeg]));
  assert.match(outNeg, /Call_Data_Array_snoc__123/, "read-after-snoc must fail closed");
  assert.doesNotMatch(outNeg, /append\(/);
});

test("LinearStringBuilder promotes append/reset/len loops, omits unused end_branch labels, and rejects prepend or read-after-write", () => {
  const fnPos = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_buildStr"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var buf_loop string", new Go.GoString("")),
      new Go.GoFor("loop", [
        new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
        new Go.GoMutate("var buf string", new Go.GoVar("buf_loop")),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("buf"))],
          [],
        ),
        // Braced branch group where every arm terminates (regression for unused end_branch_8 label).
        Go.rawGo("{"),
        new Go.GoIfElse(
          new Go.GoBinOp("==", new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("buf")]), new Go.GoInt(10)),
          [
            new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
            new Go.GoMutate("buf_loop", new Go.GoString("")),
            new Go.GoContinue("loop"),
            Go.rawGo("goto end_branch_8"),
          ],
          [],
        ),
        Go.rawGo("}"),
        Go.rawGo("{"),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoMutate("buf_loop", new Go.GoCall(rt("ConcatString"), [new Go.GoVar("buf"), new Go.GoString("x")])),
        new Go.GoContinue("loop"),
        Go.rawGo("}"),
        Go.rawGo("end_branch_8:"),
      ]),
    ]),
  });

  const outPos = printAll(LinearStringBuilder.optimizeDecls("M")([fnPos]));
  assert.match(outPos, /var buf_loop__sb_buf \[64\]byte/);
  assert.match(outPos, /buf_loop__sb := buf_loop__sb_buf\[:0\]/);
  assert.match(outPos, /buf_loop__sb = gopurs_runtime\.AppendStr\(buf_loop__sb, "x"\)/);
  assert.match(outPos, /buf_loop__sb = buf_loop__sb\[:0\]/);
  assert.match(outPos, /len\(buf_loop__sb\)/);
  assert.match(outPos, /gopurs_runtime\.BytesToString\(buf_loop__sb\)/);
  assert.doesNotMatch(outPos, /end_branch_8:/, "unused end_branch label must not be emitted when all arms terminate");

  // Negative 1: prepend (`"x" <> buf`) must fail closed.
  const fnPrepend = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_prependBad"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var buf_loop string", new Go.GoString("")),
      new Go.GoFor("loop", [
        new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
        new Go.GoMutate("var buf string", new Go.GoVar("buf_loop")),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("buf"))],
          [],
        ),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoMutate("buf_loop", new Go.GoCall(rt("ConcatString"), [new Go.GoString("x"), new Go.GoVar("buf")])),
        new Go.GoContinue("loop"),
      ]),
    ]),
  });
  const outPrepend = printAll(LinearStringBuilder.optimizeDecls("M")([fnPrepend]));
  assert.doesNotMatch(outPrepend, /StringBuilder/, "prepend must fail closed");

  // Negative 2: non-empty initial seed must fail closed.
  const fnNonEmpty = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_nonEmptyBad"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var buf_loop string", new Go.GoString("seed")),
      new Go.GoFor("loop", [
        new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
        new Go.GoMutate("var buf string", new Go.GoVar("buf_loop")),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("buf"))],
          [],
        ),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoMutate("buf_loop", new Go.GoCall(rt("ConcatString"), [new Go.GoVar("buf"), new Go.GoString("x")])),
        new Go.GoContinue("loop"),
      ]),
    ]),
  });
  const outNonEmpty = printAll(LinearStringBuilder.optimizeDecls("M")([fnNonEmpty]));
  assert.doesNotMatch(outNonEmpty, /StringBuilder/, "non-empty seed must fail closed");
});

test("LinearOrdMapOwned wraps strictly linear map loops in EnterOwned/SealOwned and fails closed on read-after-insert", () => {
  const fnPos = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_fillMap"),
    params: [new Tuple("n", Go.TypeInt64.value), new Tuple("m0", Go.TypeValue.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var m_loop gopurs_runtime.Value", new Go.GoVar("m0")),
      new Go.GoFor("loop", [
        new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
        new Go.GoMutate("var m gopurs_runtime.Value", new Go.GoVar("m_loop")),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("m"))],
          [],
        ),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoMutate(
          "m_loop",
          new Go.GoCall(rt("OrdMapInsertInt"), [
            new Go.GoVar("i"),
            new Go.GoCall(rt("Int"), [new Go.GoVar("i")]),
            new Go.GoVar("m"),
          ]),
        ),
        new Go.GoContinue("loop"),
      ]),
    ]),
  });
  const outPos = printAll(LinearOrdMapOwned.optimizeDecls("M")([fnPos]));
  assert.match(outPos, /OrdMapEnterOwned\(/);
  assert.match(outPos, /OrdMapSealOwned\(/);

  // Negative: reading old `m` after inserting into `m_loop` must fail closed.
  const fnNeg = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_fillMapBad"),
    params: [new Tuple("n", Go.TypeInt64.value), new Tuple("m0", Go.TypeValue.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var m_loop gopurs_runtime.Value", new Go.GoVar("m0")),
      new Go.GoFor("loop", [
        new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
        new Go.GoMutate("var m gopurs_runtime.Value", new Go.GoVar("m_loop")),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("m"))],
          [],
        ),
        new Go.GoMutate(
          "m_loop",
          new Go.GoCall(rt("OrdMapInsertInt"), [
            new Go.GoVar("i"),
            new Go.GoCall(rt("Int"), [new Go.GoVar("i")]),
            new Go.GoVar("m"),
          ]),
        ),
        new Go.GoAssign("sz", new Go.GoCall(rt("OrdMapSize"), [new Go.GoVar("m")])),
        new Go.GoMutate("i_loop", new Go.GoVar("sz")),
        new Go.GoContinue("loop"),
      ]),
    ]),
  });
  const outNeg = printAll(LinearOrdMapOwned.optimizeDecls("M")([fnNeg]));
  assert.doesNotMatch(outNeg, /OrdMapEnterOwned/, "read-after-insert must fail closed");
});

test("ClosedAdtHoist hoists closed constant boxed ADTs with Rc=0 and leaves non-closed or generic ADTs untouched", () => {
  const pureGetter = new Go.GoCachedValue({
    identifier: generated("M")("M_Pure"),
    goType: Go.TypeValue.value,
    expression: new Go.GoCall(rt("Func"), [
      new Go.GoFuncBlock(
        [new Tuple("v", Go.TypeValue.value)],
        [new Go.GoReturn(new Go.GoVar("v"))],
        Go.TypeValue.value,
      ),
    ]),
  });
  const getStateSym = generated("M")("Constructor_M_GetState");
  const pureRef = new Go.GoRef(new SymbolReference(generated("M")("Get_M_Pure")));

  const fn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_step"),
    params: [new Tuple("x", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "c1",
        new Go.GoBoxStructPointer(
          "111",
          new Go.GoConstructor("111", getStateSym, [Go.TypeValue.value], [new Go.GoCall(pureRef, [])]),
        ),
      ),
      new Go.GoAssign(
        "c2",
        new Go.GoBoxStructPointer(
          "222",
          new Go.GoConstructor(
            "222",
            getStateSym,
            [Go.TypeValue.value],
            [new Go.GoCall(rt("Int"), [new Go.GoVar("x")])],
          ),
        ),
      ),
      new Go.GoAssign(
        "c3",
        new Go.GoBoxStructPointer(
          "333",
          new Go.GoConstructor(
            "333",
            getStateSym,
            [new Go.TypeGenericParam("T_a")],
            [new Go.GoCall(rt("Int"), [new Go.GoInt(0)])],
          ),
        ),
      ),
      new Go.GoAssign(
        "c4",
        new Go.GoBoxStructPointer(
          "444",
          new Go.GoConstructor(
            "444",
            getStateSym,
            [Go.TypeValue.value],
            [
              new Go.GoCall(rt("Func"), [
                new Go.GoFuncBlock(
                  [new Tuple("v", Go.TypeValue.value)],
                  [new Go.GoReturn(new Go.GoCall(rt("Int"), [new Go.GoVar("x")]))],
                  Go.TypeValue.value,
                ),
              ]),
            ],
          ),
        ),
      ),
      new Go.GoReturn(new Go.GoVar("c1")),
    ]),
  });

  const out = printAll(ClosedAdtHoist.optimizeDecls("M")([pureGetter, fn]));
  assert.match(out, /var cache_M___const_adt_0 gopurs_runtime\.Value =/, "closed ADT should hoist to eager var");
  assert.match(
    out,
    /V0: gopurs_runtime\.Func\(/,
    "hoisted ADT should use Rc=0 struct literal and inline stateless getter",
  );
  assert.match(out, /c1 := Get_M___const_adt_0\(\)/, "call site should load hoisted constant");
  assert.match(out, /c2 := gopurs_runtime\.Value\{Type: 9, IntVal: 222/, "local-dependent ADT must NOT be hoisted");
  assert.match(out, /c3 := gopurs_runtime\.Value\{Type: 9, IntVal: 333/, "generic-type-param ADT must NOT be hoisted");
  assert.match(
    out,
    /c4 := gopurs_runtime\.Value\{Type: 9, IntVal: 444/,
    "local-capturing closure inside ADT must NOT be hoisted",
  );
  assert.equal(
    Go.isPureConstantExpr(
      new Go.GoCall(rt("Func"), [
        new Go.GoFuncBlock(
          [new Tuple("v", Go.TypeValue.value)],
          [new Go.GoReturn(new Go.GoVar("x"))],
          Go.TypeValue.value,
        ),
      ]),
    ),
    false,
    "local-capturing GoFuncBlock must NOT satisfy isPureConstantExpr",
  );
});

test("STArrayLoops hoists invariant STArray slices across resize-free loops and fails closed on resizing or non-invariant loops", () => {
  const helperSym = generated("M")("Exec_M_peekHelper");
  const helperFn = new Go.GoFunctionDecl({
    name: helperSym,
    params: [new Tuple("i", Go.TypeInt64.value), new Tuple("a", Go.TypeValue.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([new Go.GoReturn(new Go.GoInt(0))]),
  });

  const fnPos = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_sumST"),
    params: [new Tuple("n", Go.TypeInt64.value), new Tuple("arr_loop", Go.TypeValue.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoFor("loop", [
        Go.rawGo("var arr gopurs_runtime.Value = arr_loop"),
        new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("i"))],
          [],
        ),
        new Go.GoAssign("__stPkArr_1", new Go.GoVar("arr")),
        new Go.GoAssign("__stPkIdx_1", new Go.GoVar("i")),
        new Go.GoIfElse(
          Go.rawGo(
            "__stPkSl_1 := gopurs_runtime.STArrayInts(__stPkArr_1); uint64(__stPkIdx_1) < uint64(len(__stPkSl_1))",
          ),
          [Go.rawGo("_ = __stPkSl_1[__stPkIdx_1]")],
          [Go.rawGo("_ = gopurs_runtime.STArrayPeekIntMaybeSlow(__stPkArr_1, __stPkIdx_1)")],
        ),
        new Go.GoAssign(
          "h",
          new Go.GoCall(new Go.GoRef(new SymbolReference(helperSym)), [new Go.GoVar("i"), new Go.GoVar("arr")]),
        ),
        new Go.GoMutate(
          "i_loop",
          new Go.GoCall(new Go.GoVar("min"), [
            new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1)),
            new Go.GoVar("h"),
          ]),
        ),
        new Go.GoMutate("arr_loop", new Go.GoVar("arr")),
        new Go.GoContinue("loop"),
      ]),
    ]),
  });

  const outPos = printAll(STArrayLoops.optimizeDecls("M")([helperFn, fnPos]));
  assert.match(outPos, /__st_sl_loop_0 := gopurs_runtime\.STArrayInts\(arr_loop\)/);
  assert.match(outPos, /if uint64\(__stPkIdx_1\) < uint64\(len\(__st_sl_loop_0\)\)/);
  assert.match(outPos, /__st_sl_loop_0\[__stPkIdx_1\]/);

  // Negative: loop calling STArrayPushInt must fail closed.
  const fnNegPush = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_pushST"),
    params: [new Tuple("n", Go.TypeInt64.value), new Tuple("arr_loop", Go.TypeValue.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoFor("loop", [
        Go.rawGo("var arr gopurs_runtime.Value = arr_loop"),
        new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("i"))],
          [],
        ),
        new Go.GoAssign("__stPkArr_1", new Go.GoVar("arr")),
        new Go.GoAssign("__stPkIdx_1", new Go.GoVar("i")),
        new Go.GoIfElse(
          Go.rawGo(
            "__stPkSl_1 := gopurs_runtime.STArrayInts(__stPkArr_1); uint64(__stPkIdx_1) < uint64(len(__stPkSl_1))",
          ),
          [Go.rawGo("_ = __stPkSl_1[__stPkIdx_1]")],
          [Go.rawGo("_ = gopurs_runtime.STArrayPeekIntMaybeSlow(__stPkArr_1, __stPkIdx_1)")],
        ),
        new Go.GoCall(rt("STArrayPushInt"), [new Go.GoVar("arr"), new Go.GoVar("i")]),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoMutate("arr_loop", new Go.GoVar("arr")),
        new Go.GoContinue("loop"),
      ]),
    ]),
  });
  const outNeg = printAll(STArrayLoops.optimizeDecls("M")([fnNegPush]));
  assert.doesNotMatch(outNeg, /__st_sl_/, "resizing STArrayPushInt loop must fail closed");
});

test("SlabLoops recognizes switch/case/panic purity for hoisted rslab per-iteration reset", () => {
  const nodeSym = generated("M")("Constructor_M_Lit");
  const buildSym = generated("M")("Call_M_build");
  const evalSym = generated("M")("Call_M_eval");
  const driverSym = generated("M")("Call_M_driver");

  const buildDecl = new Go.GoFunctionDecl({
    name: buildSym,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)),
        [
          new Go.GoReturn(
            new Go.GoBoxStructPointer("101", new Go.GoConstructor("101", nodeSym, [], [new Go.GoInt(1)])),
          ),
        ],
        [
          new Go.GoAssign(
            "child",
            new Go.GoCall(new Go.GoRef(new SymbolReference(buildSym)), [
              new Go.GoBinOp("-", new Go.GoVar("n"), new Go.GoInt(1)),
            ]),
          ),
          new Go.GoReturn(
            new Go.GoBoxStructPointer("101", new Go.GoConstructor("101", nodeSym, [], [new Go.GoVar("child")])),
          ),
        ],
      ),
    ]),
  });

  const evalDecl = new Go.GoFunctionDecl({
    name: evalSym,
    params: [new Tuple("e", Go.TypeValue.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      Go.rawGo("if e.Type == 9 {"),
      Go.rawGo("switch e.IntVal {"),
      Go.rawGo("case 101:"),
      new Go.GoReturn(new Go.GoInt(7)),
      Go.rawGo("default:"),
      Go.rawGo('panic("unreachable mutual-rec state")'),
      Go.rawGo("} }"),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  });

  const driverDecl = new Go.GoFunctionDecl({
    name: driverSym,
    params: [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("acc", new Go.GoInt(0)),
      new Go.GoForRange("_, x := range xs", [
        new Go.GoMutate(
          "acc",
          new Go.GoBinOp(
            "+",
            new Go.GoVar("acc"),
            new Go.GoCall(new Go.GoRef(new SymbolReference(evalSym)), [
              new Go.GoCall(new Go.GoRef(new SymbolReference(buildSym)), [new Go.GoVar("x")]),
            ]),
          ),
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  });

  const out = printAll(SlabLoops.optimizeDecls("M")([buildDecl, evalDecl, driverDecl]));
  assert.match(out, /__rslab_h_0\.I0 = 0/, "hoisted rslab should reset per iteration when eval uses switch/case/panic");
});
