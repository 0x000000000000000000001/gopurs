import assert from "node:assert/strict";
import test from "node:test";
import * as DataMap from "../../../output/Data.Map.Internal/index.js";
import * as DataSet from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";
import * as LinearStringBuilder from "../../../output/Gopurs.Opt.Linear.LinearStringBuilder/index.js";
import * as OwnedListLoops from "../../../output/Gopurs.Opt.Linear.OwnedListLoops/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";

const rt = (m) => new Go.GoSelector(new Go.GoVar("gopurs_runtime"), m);
const printAll = (decls) => decls.map(printGoDecl).join("\n");

const emptyMeta = {
  elidedCtors: DataSet.empty,
  ctorTypes: DataMap.empty,
  globalTypes: DataMap.empty,
  globalFunctions: DataMap.empty,
  ffiFunctions: DataMap.empty,
  classDeclsFields: DataMap.empty,
  reboxFields: DataMap.empty,
  pointerAdtPaths: DataMap.empty,
  pointerAdtNodes: DataMap.empty,
  enumAdts: DataSet.empty,
  enumCtors: DataSet.empty,
  flatSumAdts: DataMap.empty,
  sharedRecords: DataSet.empty,
};

test("STArrayLoops mutates closed-record loop accumulators in place and fails closed on post-update reads", () => {
  const recType = new Go.TypeRecord([new Tuple("a", Go.TypeInt64.value), new Tuple("b", Go.TypeInt64.value)]);

  const makeFn = (fnName, readIterAfterMutate) =>
    new Go.GoFunctionDecl({
      name: generated("M")(fnName),
      params: [new Tuple("n", Go.TypeInt64.value), new Tuple("st_loop", recType)],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
        new Go.GoFor("loop", [
          Go.rawGo("var i int64 = i_loop"),
          Go.rawGo("_ = i"),
          Go.rawGo("var st struct{ P_a int64; P_b int64 } = st_loop"),
          Go.rawGo("_ = st"),
          new Go.GoIfElse(
            new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
            [new Go.GoReturn(new Go.GoStructAccess(new Go.GoVar("st"), "a"))],
            [],
          ),
          new Go.GoMutate(
            "st_loop",
            new Go.GoRecordUpdateNative(recType, new Go.GoVar("st"), [
              new Tuple("a", new Go.GoBinOp("+", new Go.GoStructAccess(new Go.GoVar("st"), "a"), new Go.GoInt(1))),
              new Tuple("b", new Go.GoStructAccess(new Go.GoVar("st"), "a")),
            ]),
          ),
          new Go.GoMutate(
            "i_loop",
            readIterAfterMutate
              ? new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoStructAccess(new Go.GoVar("st"), "a"))
              : new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1)),
          ),
          new Go.GoContinue("loop"),
        ]),
      ]),
    });

  const outPos = printAll(STArrayLoops.optimizeDecls("M")([makeFn("Call_M_recLoop", false)]));
  assert.match(outPos, /__ru_0 :=/, "multi-field update must stage RHS temps before mutating");
  assert.match(outPos, /st_loop\.P_a = __ru_0/, "must mutate st_loop.P_a directly");
  assert.match(outPos, /st_loop\.P_b = __ru_1/, "must mutate st_loop.P_b directly");
  assert.doesNotMatch(outPos, /var st struct/, "must eliminate per-iteration struct copy");

  const outNeg = printAll(STArrayLoops.optimizeDecls("M")([makeFn("Call_M_recLoopPostRead", true)]));
  assert.match(outNeg, /var st struct/, "reading iterVar after st_loop update must fail closed");
  assert.doesNotMatch(outNeg, /__ru_0 :=/, "post-update iterVar read must not emit in-place field mutations");
});

test("STArrayLoops fuses hoisted typed-record STArray peek+update+poke and fails closed on post-poke read of mutated field", () => {
  const recType = new Go.TypeRecord([new Tuple("x", Go.TypeFloat64.value), new Tuple("y", Go.TypeFloat64.value)]);

  const structStr = "struct{\n\tP_x float64\n\tP_y float64\n}";
  const makeFn = (fnName, readMutatedFieldAfterPoke) =>
    new Go.GoFunctionDecl({
      name: generated("M")(fnName),
      params: [new Tuple("arr", Go.TypeValue.value), new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
      result: Go.TypeFloat64.value,
      body: new Go.GoBlock([
        new Go.GoMutate("var sum float64", Go.rawGo("0.0")),
        new Go.GoForRange("_, idx := range xs", [
          Go.rawGo(`var pk0 ${structStr}`),
          new Go.GoIfElse(
            Go.rawGo(
              `__st_sl_0 := gopurs_runtime.STArrayTyped[${structStr}](arr); uint64(idx) < uint64(len(__st_sl_0))`,
            ),
            [new Go.GoMutate("pk0", Go.rawGo("__st_sl_0[idx]"))],
            [new Go.GoMutate("pk0", Go.rawGo("gopurs_runtime.STArrayPeekTypedMaybeSlow(arr, idx, unbox).V0"))],
          ),
          new Go.GoAssign("rec", new Go.GoVar("pk0")),
          new Go.GoAssign(
            "upd0",
            new Go.GoRecordUpdateNative(recType, new Go.GoVar("rec"), [
              new Tuple("x", new Go.GoBinOp("+", new Go.GoStructAccess(new Go.GoVar("rec"), "P_x"), Go.rawGo("1.0"))),
            ]),
          ),
          Go.rawGo("var ok0 bool"),
          new Go.GoIfElse(
            Go.rawGo(
              `__st_sl_1 := gopurs_runtime.STArrayTyped[${structStr}](arr); uint64(idx) < uint64(len(__st_sl_1))`,
            ),
            [new Go.GoMutate("__st_sl_1[idx]", new Go.GoVar("upd0")), new Go.GoMutate("ok0", Go.rawGo("true"))],
            [new Go.GoMutate("ok0", Go.rawGo("gopurs_runtime.STArrayPokeTypedSlow(arr, idx, upd0, box)"))],
          ),
          Go.rawGo("_ = ok0"),
          new Go.GoMutate(
            "sum",
            new Go.GoBinOp(
              "+",
              new Go.GoVar("sum"),
              new Go.GoStructAccess(new Go.GoVar("rec"), readMutatedFieldAfterPoke ? "P_x" : "P_y"),
            ),
          ),
        ]),
        new Go.GoReturn(new Go.GoVar("sum")),
      ]),
    });

  const outPos = printAll(STArrayLoops.optimizeDecls("M")([makeFn("Call_M_stInPlace", false)]));
  assert.match(
    outPos,
    /__st_h___st_sl_0 := gopurs_runtime\.STArrayTyped/,
    "must hoist typed STArray slice across GoForRange",
  );
  assert.match(outPos, /__stPtr_pk0 = &__st_h___st_sl_0\[idx\]/, "must pointer-peek element in place");
  assert.match(outPos, /__st_h___st_sl_0\[idx\]\.P_x = __stU_upd0_0/, "must write updated field directly into slice");

  const outNeg = printAll(STArrayLoops.optimizeDecls("M")([makeFn("Call_M_stOverlap", true)]));
  assert.match(outNeg, /__st_h___st_sl_0 := gopurs_runtime\.STArrayTyped/, "slice hoist still applies safely");
  assert.doesNotMatch(
    outNeg,
    /__stPtr_pk0/,
    "reading mutated field of rec after poke must fail closed on pointer-peek fusion",
  );
});

test("STArrayLoops hoists STArrayVals across GoForRange and fails closed on resizing ops", () => {
  const makeRangeFn = (fnName, includePush) =>
    new Go.GoFunctionDecl({
      name: generated("M")(fnName),
      params: [new Tuple("arr", Go.TypeValue.value), new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoForRange("_, idx := range xs", [
          new Go.GoIfElse(
            Go.rawGo("__st_sl_0 := gopurs_runtime.STArrayVals(arr); uint64(idx) < uint64(len(__st_sl_0))"),
            [new Go.GoMutate("__st_sl_0[idx]", new Go.GoCall(rt("Int"), [new Go.GoVar("idx")]))],
            [],
          ),
          ...(includePush
            ? [
                new Go.GoMutate(
                  "_",
                  new Go.GoCall(rt("STArrayPush"), [new Go.GoVar("arr"), new Go.GoCall(rt("Int"), [new Go.GoInt(1)])]),
                ),
              ]
            : []),
        ]),
        new Go.GoReturn(new Go.GoInt(0)),
      ]),
    });

  const outPos = printAll(STArrayLoops.optimizeDecls("M")([makeRangeFn("Call_M_valsRange", false)]));
  assert.match(
    outPos,
    /__st_h___st_sl_0 := gopurs_runtime\.STArrayVals\(arr\)/,
    "must hoist STArrayVals before GoForRange",
  );

  const outNeg = printAll(STArrayLoops.optimizeDecls("M")([makeRangeFn("Call_M_valsResize", true)]));
  assert.doesNotMatch(outNeg, /__st_h___st_sl_0/, "resizing STArrayPush inside GoForRange must fail closed");
});

test("LinearOrdMapOwned fuses ConcatString{2,3} + OrdMapMemberStr into OrdMapMemberStr{2,3}Key and fails closed if candidate escapes", () => {
  const fnPos = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_concatMemberPos"),
    params: [
      new Tuple("a", Go.TypeString.value),
      new Tuple("b", Go.TypeString.value),
      new Tuple("c", Go.TypeString.value),
      new Tuple("dict", Go.TypeValue.value),
    ],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "cand3",
        new Go.GoCall(rt("ConcatString3"), [new Go.GoVar("a"), new Go.GoVar("b"), new Go.GoVar("c")]),
      ),
      new Go.GoIfElse(
        new Go.GoCall(rt("OrdMapMemberStr"), [new Go.GoVar("cand3"), new Go.GoVar("dict")]),
        [new Go.GoReturn(new Go.GoVar("cand3"))],
        [],
      ),
      new Go.GoAssign("cand2", new Go.GoCall(rt("ConcatString"), [new Go.GoVar("a"), new Go.GoVar("b")])),
      new Go.GoIfElse(
        new Go.GoCall(rt("OrdMapMemberStr"), [new Go.GoVar("cand2"), new Go.GoVar("dict")]),
        [new Go.GoReturn(new Go.GoVar("cand2"))],
        [],
      ),
      new Go.GoReturn(new Go.GoString("")),
    ]),
  });

  const outPos = printAll(LinearOrdMapOwned.optimizeDecls("M")([fnPos]));
  assert.match(outPos, /cand3, __omk_ok := gopurs_runtime\.OrdMapMemberStr3Key\(a, b, c, dict\)/);
  assert.match(outPos, /cand2, __omk_ok := gopurs_runtime\.OrdMapMemberStr2Key\(a, b, dict\)/);
  assert.doesNotMatch(outPos, /ConcatString/);

  // Negative: cand3 is referenced AFTER the if statement -> must fail closed!
  const fnNeg = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_concatMemberEsc"),
    params: [
      new Tuple("a", Go.TypeString.value),
      new Tuple("b", Go.TypeString.value),
      new Tuple("c", Go.TypeString.value),
      new Tuple("dict", Go.TypeValue.value),
    ],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "cand3",
        new Go.GoCall(rt("ConcatString3"), [new Go.GoVar("a"), new Go.GoVar("b"), new Go.GoVar("c")]),
      ),
      new Go.GoIfElse(
        new Go.GoCall(rt("OrdMapMemberStr"), [new Go.GoVar("cand3"), new Go.GoVar("dict")]),
        [new Go.GoReturn(new Go.GoString("hit"))],
        [],
      ),
      new Go.GoReturn(new Go.GoVar("cand3")),
    ]),
  });

  const outNeg = printAll(LinearOrdMapOwned.optimizeDecls("M")([fnNeg]));
  assert.match(outNeg, /ConcatString3/, "candidate used after if must fail closed");
  assert.doesNotMatch(outNeg, /OrdMapMemberStr3Key/);
});

test("LinearStringBuilder promotes non-resetting loops to StringBuilder.Finish and resetting loops to stack [64]byte slice", () => {
  const fnFinish = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_joinNoReset"),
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
        new Go.GoMutate("buf_loop", new Go.GoCall(rt("ConcatString"), [new Go.GoVar("buf"), new Go.GoString("a")])),
        new Go.GoContinue("loop"),
      ]),
    ]),
  });

  const outFinish = printAll(LinearStringBuilder.optimizeDecls("M")([fnFinish]));
  assert.match(outFinish, /var buf_loop__sb gopurs_runtime\.StringBuilder/);
  assert.match(outFinish, /buf_loop__sb\.WriteString\("a"\)/);
  assert.match(
    outFinish,
    /return buf_loop__sb\.Finish\(\)/,
    "non-resetting loop must transfer buffer zero-copy via Finish()",
  );
  assert.doesNotMatch(
    outFinish,
    /buf_loop__sb_buf \[64\]byte/,
    "Finish()-returning loop must not stack-allocate [64]byte",
  );
});

test("OwnedListLoops hoists ASCII guard for invariant StringTakeCU/StringDropCU and fails closed on reassigned string vars", () => {
  const makeFn = (fnName, reassignStr) =>
    new Go.GoFunctionDecl({
      name: generated("M")(fnName),
      params: [new Tuple("word", Go.TypeString.value), new Tuple("n", Go.TypeInt64.value)],
      result: Go.TypeString.value,
      body: new Go.GoBlock([
        new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
        new Go.GoMutate("var out_loop string", new Go.GoString("")),
        new Go.GoFor("loop", [
          new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
          new Go.GoMutate("var out string", new Go.GoVar("out_loop")),
          new Go.GoIfElse(
            new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
            [new Go.GoReturn(new Go.GoVar("out"))],
            [],
          ),
          new Go.GoAssign(
            "pre",
            new Go.GoCall(
              new Go.GoFuncBlock(
                [new Tuple("_n", Go.TypeInt64.value), new Tuple("_s", Go.TypeString.value)],
                [new Go.GoReturn(new Go.GoCall(rt("StringTakeCU"), [new Go.GoVar("_n"), new Go.GoVar("_s")]))],
                Go.TypeString.value,
              ),
              [new Go.GoVar("i"), new Go.GoVar("word")],
            ),
          ),
          new Go.GoAssign(
            "suf",
            new Go.GoCall(
              new Go.GoFuncBlock(
                [new Tuple("_n", Go.TypeInt64.value), new Tuple("_s", Go.TypeString.value)],
                [new Go.GoReturn(new Go.GoCall(rt("StringDropCU"), [new Go.GoVar("_n"), new Go.GoVar("_s")]))],
                Go.TypeString.value,
              ),
              [new Go.GoVar("i"), new Go.GoVar("word")],
            ),
          ),
          ...(reassignStr ? [new Go.GoMutate("word", new Go.GoVar("suf"))] : []),
          new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
          new Go.GoMutate("out_loop", new Go.GoVar("pre")),
          new Go.GoContinue("loop"),
        ]),
      ]),
    });

  const outPos = printAll(OwnedListLoops.optimizeDecls(emptyMeta)([makeFn("Call_M_sliceAscii", false)]));
  assert.match(
    outPos,
    /__ascii_word := gopurs_runtime\.StringIsASCIIFast\(word\)/,
    "invariant string param must hoist ASCII guard",
  );
  assert.match(outPos, /if __ascii_word \{/, "StringTakeCU/StringDropCU must emit ASCII fast-slice branch");

  const outNeg = printAll(OwnedListLoops.optimizeDecls(emptyMeta)([makeFn("Call_M_sliceMutated", true)]));
  assert.doesNotMatch(
    outNeg,
    /__ascii_word :=/,
    "mutated string variable inside loop must fail closed on ASCII hoisting",
  );
});
