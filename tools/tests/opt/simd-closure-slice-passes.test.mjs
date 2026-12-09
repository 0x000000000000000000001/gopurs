import assert from "node:assert/strict";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { SymbolReference, generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as ClosureCoalesce from "../../../output/Gopurs.Opt.Calls.ClosureCoalesce/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";
import * as LinearStringBuilder from "../../../output/Gopurs.Opt.Linear.LinearStringBuilder/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as SimdLoops from "../../../output/Gopurs.Opt.Loops.SimdLoops/index.js";
import * as SliceProducerFusion from "../../../output/Gopurs.Opt.Fusion.SliceProducerFusion/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
import * as TailReturnPass from "../../../output/Gopurs.Opt.Calls.TailReturnPass/index.js";

const rt = (m) => new Go.GoSelector(new Go.GoVar("gopurs_runtime"), m);
const printAll = (decls) => decls.map(printGoDecl).join("\n");

const makeGuardedMul = (checkedSide, shift, lhs, rhs) =>
  new Go.GoCall(
    new Go.GoFuncBlock(
      [new Tuple("guardedLeft", Go.TypeInt64.value), new Tuple("guardedRight", Go.TypeInt64.value)],
      [
        new Go.GoIfElse(
          new Go.GoBinOp(
            "<=",
            new Go.GoCall(new Go.GoVar("uint64"), [
              new Go.GoBinOp(
                "+",
                new Go.GoVar(checkedSide),
                new Go.GoBinOp("<<", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(1)]), new Go.GoInt(shift)),
              ),
            ]),
            new Go.GoBinOp("<<", new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoInt(2)]), new Go.GoInt(shift)),
          ),
          [
            new Go.GoReturn(
              new Go.GoCall(new Go.GoVar("int64"), [
                new Go.GoCall(new Go.GoVar("int32"), [
                  new Go.GoBinOp("*", new Go.GoVar("guardedLeft"), new Go.GoVar("guardedRight")),
                ]),
              ]),
            ),
          ],
          [],
        ),
        new Go.GoReturn(new Go.GoCall(rt("IntMul"), [new Go.GoVar("guardedLeft"), new Go.GoVar("guardedRight")])),
      ],
      Go.TypeInt64.value,
    ),
    [lhs, rhs],
  );

test("STArrayLoops Pass 6A specializes non-empty hoisted STArray loops into leaf fast loops with fresh internal labels and fails closed on mixed kinds or calls", () => {
  const makeLeafFn = (fnName, opts = {}) =>
    new Go.GoFunctionDecl({
      name: generated("M")(fnName),
      params: [new Tuple("n", Go.TypeInt64.value), new Tuple("arr_loop", Go.TypeValue.value)],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
        new Go.GoMutate("var acc_loop int64", new Go.GoInt(0)),
        Go.rawGo("var __loop_res_9 int64"),
        new Go.GoFor("exec_inner_1", [
          Go.rawGo("var i int64 = i_loop"),
          Go.rawGo("_ = i"),
          Go.rawGo("var acc int64 = acc_loop"),
          Go.rawGo("_ = acc"),
          Go.rawGo("var arr gopurs_runtime.Value = arr_loop"),
          Go.rawGo("_ = arr"),
          new Go.GoIfElse(
            new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoCall(rt("STArrayLength"), [new Go.GoVar("arr")])),
            [new Go.GoMutate("__loop_res_9", new Go.GoVar("acc")), Go.rawGo("goto __loop_done_9")],
            [],
          ),
          Go.rawGo("var __t3 int64"),
          new Go.GoIfElse(
            new Go.GoBinOp("==", new Go.GoVar("i"), new Go.GoInt(0)),
            [new Go.GoMutate("__t3", new Go.GoInt(1)), Go.rawGo("goto end_branch_3")],
            [],
          ),
          new Go.GoMutate("__t3", new Go.GoVar("i")),
          Go.rawGo("end_branch_3:"),
          new Go.GoAssign("__stPkArr_4", new Go.GoVar("arr")),
          new Go.GoAssign("__stPkIdx_4", new Go.GoVar("i")),
          Go.rawGo("var __stPkVal_4 int64"),
          new Go.GoIfElse(
            Go.rawGo(
              "__stPkSl_4 := gopurs_runtime.STArrayInts(__stPkArr_4); uint64(__stPkIdx_4) < uint64(len(__stPkSl_4))",
            ),
            [new Go.GoMutate("__stPkVal_4", Go.rawGo("__stPkSl_4[__stPkIdx_4]"))],
            [
              new Go.GoAssign(
                "__stPkSlow_4",
                new Go.GoCall(rt("STArrayPeekIntMaybeSlow"), [
                  new Go.GoVar("__stPkArr_4"),
                  new Go.GoVar("__stPkIdx_4"),
                ]),
              ),
              new Go.GoIfElse(
                new Go.GoSelector(new Go.GoVar("__stPkSlow_4"), "V1"),
                [new Go.GoMutate("__stPkVal_4", new Go.GoSelector(new Go.GoVar("__stPkSlow_4"), "V0"))],
                [new Go.GoMutate("__stPkVal_4", new Go.GoInt(7))],
              ),
            ],
          ),
          new Go.GoAssign("__stPoArr_5", new Go.GoVar("arr")),
          new Go.GoAssign("__stPoIdx_5", new Go.GoVar("i")),
          new Go.GoAssign(
            "__stPoVal_5",
            new Go.GoCall(rt("IntAdd"), [new Go.GoVar("__stPkVal_4"), new Go.GoVar("__t3")]),
          ),
          Go.rawGo("var __stPoOk_5 bool"),
          new Go.GoIfElse(
            Go.rawGo(
              opts.mixedKind
                ? "__stPoSl_5 := gopurs_runtime.STArrayVals(__stPoArr_5); uint64(__stPoIdx_5) < uint64(len(__stPoSl_5))"
                : "__stPoSl_5 := gopurs_runtime.STArrayInts(__stPoArr_5); uint64(__stPoIdx_5) < uint64(len(__stPoSl_5))",
            ),
            [
              new Go.GoMutate(
                "__stPoSl_5[__stPoIdx_5]",
                opts.mixedKind ? new Go.GoCall(rt("Int"), [new Go.GoVar("__stPoVal_5")]) : new Go.GoVar("__stPoVal_5"),
              ),
              new Go.GoMutate("__stPoOk_5", Go.rawGo("true")),
            ],
            [
              new Go.GoMutate(
                "__stPoOk_5",
                opts.mixedKind
                  ? new Go.GoCall(rt("STArrayPokeValueSlow"), [
                      new Go.GoVar("__stPoArr_5"),
                      new Go.GoVar("__stPoIdx_5"),
                      new Go.GoCall(rt("Int"), [new Go.GoVar("__stPoVal_5")]),
                    ])
                  : new Go.GoCall(rt("STArrayPokeIntSlow"), [
                      new Go.GoVar("__stPoArr_5"),
                      new Go.GoVar("__stPoIdx_5"),
                      new Go.GoVar("__stPoVal_5"),
                    ]),
              ),
            ],
          ),
          ...(opts.withUserCall
            ? [
                new Go.GoMutate(
                  "_",
                  new Go.GoCall(new Go.GoRef(new SymbolReference(generated("M")("Exec_M_helper"))), [
                    new Go.GoVar("arr"),
                  ]),
                ),
              ]
            : []),
          new Go.GoMutate("i_loop", new Go.GoCall(rt("IntAdd"), [new Go.GoVar("i"), new Go.GoInt(1)])),
          new Go.GoMutate("acc_loop", new Go.GoCall(rt("IntAdd"), [new Go.GoVar("acc"), new Go.GoVar("__stPkVal_4")])),
          new Go.GoMutate("arr_loop", new Go.GoVar("arr")),
          new Go.GoContinue("exec_inner_1"),
        ]),
        Go.rawGo("__loop_done_9: ;"),
        new Go.GoReturn(new Go.GoBinOp("+", new Go.GoVar("__loop_res_9"), new Go.GoInt(1))),
      ]),
    });

  const helperDecl = new Go.GoFunctionDecl({
    name: generated("M")("Exec_M_helper"),
    params: [new Tuple("a", Go.TypeValue.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoReturn(new Go.GoInt(0)),
  });

  const outPos = printAll(STArrayLoops.optimizeDecls("M")([makeLeafFn("Exec_M_leafPos")]));
  assert.match(outPos, /if len\(__st_sl_exec_inner_1_0\) > 0 \{/, "must guard non-empty hoisted slice");
  assert.match(outPos, /exec_inner_1_f0:/, "must rename fast loop label");
  assert.match(outPos, /end_branch_3_f0:/, "must rename internal end_branch label inside fast loop");
  assert.match(outPos, /goto __loop_done_9\b/, "must preserve jump to external __loop_done label");
  assert.doesNotMatch(outPos, /__loop_done_9_f0/, "must not rename labels defined outside the loop");
  const fastPart = outPos.split("exec_inner_1:\n")[0];
  assert.doesNotMatch(fastPart, /STArrayPeekIntMaybeSlow/, "fast branch must strip STArrayPeekIntMaybeSlow");
  assert.doesNotMatch(fastPart, /STArrayPokeIntSlow/, "fast branch must strip STArrayPokeIntSlow");
  assert.doesNotMatch(fastPart, /STArrayLength/, "fast branch must replace STArrayLength with int64(len(sl))");
  assert.match(fastPart, /int64\(len\(__st_sl_exec_inner_1_0\)\)/, "fast branch must use int64(len(sl))");
  assert.match(fastPart, /__stPkVal_4 = 7/, "fast branch must retain default value on OOB peek");

  const outMixed = printAll(STArrayLoops.optimizeDecls("M")([makeLeafFn("Exec_M_mixedKind", { mixedKind: true })]));
  assert.doesNotMatch(outMixed, /exec_inner_1_f0:/, "mixed slice kinds on same root must fail closed");

  const riskyHelperDecl = new Go.GoFunctionDecl({
    name: generated("M")("Exec_M_helper"),
    params: [new Tuple("a", Go.TypeValue.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "_",
        new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "STArrayPokeFloatSlow"), [
          new Go.GoVar("a"),
          new Go.GoInt(0),
          Go.rawGo("1.0"),
        ]),
      ),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  });

  const outKindStableCall = printAll(
    STArrayLoops.optimizeDecls("M")([helperDecl, makeLeafFn("Exec_M_userCall", { withUserCall: true })]),
  );
  assert.match(outKindStableCall, /exec_inner_1_f0:/, "calling provably kind-stable local Exec_ helper may specialize");

  const outRiskyCall = printAll(
    STArrayLoops.optimizeDecls("M")([riskyHelperDecl, makeLeafFn("Exec_M_userCall", { withUserCall: true })]),
  );
  assert.doesNotMatch(
    outRiskyCall,
    /exec_inner_1_f0:/,
    "calling kind-mutating local Exec_ helper inside loop must fail closed on leaf specialization",
  );
});

test("STArrayLoops Pass 6B unwraps guardedIntProduct on proven Int32 scalars and record fields, and fails closed on opaque params or raw additions", () => {
  const recType = new Go.TypeRecord([new Tuple("i", Go.TypeInt64.value), new Tuple("raw", Go.TypeInt64.value)]);

  const fn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_provenInt32"),
    params: [new Tuple("paramN", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      // Proven Int32 scalar from guardedMul
      new Go.GoAssign("key", makeGuardedMul("guardedLeft", 52, new Go.GoVar("paramN"), new Go.GoInt(2))),
      new Go.GoAssign("h1", makeGuardedMul("guardedLeft", 38, new Go.GoVar("key"), new Go.GoInt(26543))),
      // Proven Int32 record field initialized to 0 and updated by IntAdd
      new Go.GoAssign(
        "st",
        new Go.GoRecordDict(recType, [new Tuple("i", new Go.GoInt(0)), new Tuple("raw", new Go.GoVar("paramN"))]),
      ),
      new Go.GoMutate(
        "st",
        new Go.GoRecordDict(recType, [
          new Tuple(
            "i",
            new Go.GoCall(rt("IntAdd"), [new Go.GoRecordFieldAccess(new Go.GoVar("st"), "i"), new Go.GoInt(1)]),
          ),
          new Tuple("raw", new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("st"), "raw"), new Go.GoInt(1))),
        ]),
      ),
      new Go.GoAssign(
        "hFieldOk",
        makeGuardedMul("guardedLeft", 38, new Go.GoRecordFieldAccess(new Go.GoVar("st"), "i"), new Go.GoInt(15973)),
      ),
      new Go.GoAssign(
        "hFieldBad",
        makeGuardedMul("guardedLeft", 38, new Go.GoRecordFieldAccess(new Go.GoVar("st"), "raw"), new Go.GoInt(15973)),
      ),
      // Negative: opaque param with shift >= 32 must stay guarded
      new Go.GoAssign("hParam", makeGuardedMul("guardedLeft", 38, new Go.GoVar("paramN"), new Go.GoInt(26543))),
      // Negative: proven Int32 with shift < 32 (otherBits > 21) must stay guarded
      new Go.GoAssign("hSmallShift", makeGuardedMul("guardedLeft", 31, new Go.GoVar("key"), new Go.GoInt(4000000))),
      new Go.GoReturn(
        new Go.GoCall(rt("IntAdd"), [
          new Go.GoCall(rt("IntAdd"), [new Go.GoVar("h1"), new Go.GoVar("hFieldOk")]),
          new Go.GoCall(rt("IntAdd"), [
            new Go.GoVar("hFieldBad"),
            new Go.GoCall(rt("IntAdd"), [new Go.GoVar("hParam"), new Go.GoVar("hSmallShift")]),
          ]),
        ]),
      ),
    ]),
  });

  const out = printAll(STArrayLoops.optimizeDecls("M")([fn]));
  assert.match(out, /h1 := int64\(int32\(\(key\) \* \(26543\)\)\)/, "proven Int32 scalar must unwrap guardedMul");
  assert.match(
    out,
    /hFieldOk := int64\(int32\(\(st\.P_i\) \* \(15973\)\)\)/,
    "proven Int32 record field must unwrap guardedMul",
  );
  assert.match(out, /hFieldBad := func\(guardedLeft int64/, "record field mutated via raw + param must stay guarded");
  assert.match(out, /hParam := func\(guardedLeft int64/, "opaque function parameter must stay guarded");
  assert.match(out, /hSmallShift := func\(guardedLeft int64/, "shift < 32 must stay guarded");
});

test("LinearOrdMapOwned promotes inline GoFor loops exiting via __loop_done_N and fails closed when exit returns untracked map", () => {
  const fn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_inlineLoopMap"),
    params: [new Tuple("m0", Go.TypeValue.value), new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoMutate("var m_loop gopurs_runtime.Value", new Go.GoVar("m0")),
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      Go.rawGo("var __loop_res_1 int64"),
      new Go.GoFor("inline_loop_1", [
        Go.rawGo("var m gopurs_runtime.Value = m_loop"),
        Go.rawGo("_ = m"),
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("_ = i"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [
            new Go.GoMutate("__loop_res_1", new Go.GoCall(rt("OrdMapSize"), [new Go.GoVar("m")])),
            Go.rawGo("goto __loop_done_1"),
          ],
          [],
        ),
        new Go.GoAssign(
          "mNext",
          new Go.GoCall(rt("OrdMapInsertInt"), [
            new Go.GoVar("i"),
            new Go.GoCall(rt("Int"), [new Go.GoVar("i")]),
            new Go.GoVar("m"),
          ]),
        ),
        new Go.GoMutate("m_loop", new Go.GoVar("mNext")),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoContinue("inline_loop_1"),
      ]),
      Go.rawGo("__loop_done_1: ;"),
      new Go.GoReturn(new Go.GoBinOp("+", new Go.GoVar("__loop_res_1"), new Go.GoInt(1))),
    ]),
  });

  const out = printAll(LinearOrdMapOwned.optimizeDecls("M")([fn]));
  assert.match(
    out,
    /m_loop = gopurs_runtime\.OrdMapEnterOwned\(m_loop\)/,
    "must hoist OrdMapEnterOwned before inline GoFor loop exiting via __loop_done_N",
  );
});

test("STArrayLoops Pass 6C hoists sub-slices, eliminates affine bounds checks, unwraps iv+1, and hoists invariant IntMul and safeIndex", () => {
  const makeMatRowFn = (fnName, stepByTwo) =>
    new Go.GoFunctionDecl({
      name: generated("M")(fnName),
      params: [
        new Tuple("b", new Go.TypeNativeArray(Go.TypeFloat64.value)),
        new Tuple("n", Go.TypeInt64.value),
        new Tuple("j_loop", Go.TypeInt64.value),
        new Tuple("i_loop", Go.TypeInt64.value),
        new Tuple("rowK_loop", Go.TypeInt64.value),
        new Tuple("c_loop", Go.TypeValue.value),
      ],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoFor("exec_jLoop_1", [
          Go.rawGo("var j int64 = j_loop"),
          Go.rawGo("_ = j"),
          Go.rawGo("var i int64 = i_loop"),
          Go.rawGo("_ = i"),
          Go.rawGo("var rowK int64 = rowK_loop"),
          Go.rawGo("_ = rowK"),
          Go.rawGo("var c gopurs_runtime.Value = c_loop"),
          Go.rawGo("_ = c"),
          new Go.GoBlock([
            new Go.GoIfElse(
              new Go.GoBinOp(">=", new Go.GoVar("j"), new Go.GoVar("n")),
              [new Go.GoReturn(new Go.GoInt(0))],
              [],
            ),
          ]),
          new Go.GoAssign(
            "idxC",
            new Go.GoCall(rt("IntAdd"), [
              new Go.GoCall(rt("IntMul"), [new Go.GoVar("i"), new Go.GoVar("n")]),
              new Go.GoVar("j"),
            ]),
          ),
          new Go.GoAssign("__stPkArr_4", new Go.GoVar("c")),
          new Go.GoAssign("__stPkIdx_4", new Go.GoVar("idxC")),
          Go.rawGo("var __stPkVal_4 float64"),
          new Go.GoIfElse(
            Go.rawGo(
              "__stPkSl_4 := gopurs_runtime.STArrayFloats(__stPkArr_4); uint64(__stPkIdx_4) < uint64(len(__stPkSl_4))",
            ),
            [new Go.GoMutate("__stPkVal_4", Go.rawGo("__stPkSl_4[__stPkIdx_4]"))],
            [
              new Go.GoAssign(
                "__stPkSlow_4",
                new Go.GoCall(rt("STArrayPeekFloatMaybeSlow"), [
                  new Go.GoVar("__stPkArr_4"),
                  new Go.GoVar("__stPkIdx_4"),
                ]),
              ),
              new Go.GoIfElse(
                new Go.GoSelector(new Go.GoVar("__stPkSlow_4"), "V1"),
                [new Go.GoMutate("__stPkVal_4", new Go.GoSelector(new Go.GoVar("__stPkSlow_4"), "V0"))],
                [new Go.GoMutate("__stPkVal_4", Go.rawGo("0.0"))],
              ),
            ],
          ),
          new Go.GoAssign("arrayIndex_arg_8", new Go.GoVar("b")),
          new Go.GoAssign("arrayIndex_arg_9", new Go.GoCall(rt("IntAdd"), [new Go.GoVar("rowK"), new Go.GoVar("j")])),
          new Go.GoAssign(
            "mbB",
            new Go.GoCall(
              new Go.GoFuncLit(
                [],
                [
                  new Go.GoAssign("arrayIndex_value", new Go.GoVar("arrayIndex_arg_8")),
                  new Go.GoAssign("arrayIndex_source_10", new Go.GoVar("arrayIndex_value")),
                  new Go.GoIfElse(
                    new Go.GoBinOp(
                      "<",
                      new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar("arrayIndex_arg_9")]),
                      new Go.GoCall(new Go.GoVar("uint64"), [
                        new Go.GoCall(new Go.GoVar("len"), [Go.rawGo("arrayIndex_source_10")]),
                      ]),
                    ),
                    [
                      new Go.GoReturn(
                        new Go.GoStructValue(
                          "Data.Maybe.Maybe",
                          [Go.TypeFloat64.value, Go.TypeBool.value],
                          [
                            new Go.GoIndex(Go.rawGo("(arrayIndex_source_10)"), new Go.GoVar("arrayIndex_arg_9")),
                            Go.rawGo("true"),
                          ],
                        ),
                      ),
                    ],
                    [],
                  ),
                ],
                new Go.GoStructValue(
                  "Data.Maybe.Maybe",
                  [Go.TypeFloat64.value, Go.TypeBool.value],
                  [Go.rawGo("float64(0)"), Go.rawGo("false")],
                ),
                new Go.TypeStructValue("Data.Maybe.Maybe", [Go.TypeFloat64.value, Go.TypeBool.value]),
              ),
              [],
            ),
          ),
          Go.rawGo("var vB float64"),
          new Go.GoIfElse(
            new Go.GoPrefixOp("!", new Go.GoSelector(new Go.GoVar("mbB"), "V1")),
            [new Go.GoMutate("vB", Go.rawGo("0.0"))],
            [new Go.GoMutate("vB", new Go.GoSelector(new Go.GoVar("mbB"), "V0"))],
          ),
          new Go.GoAssign("__stPoArr_11", new Go.GoVar("c")),
          new Go.GoAssign("__stPoIdx_11", new Go.GoVar("idxC")),
          new Go.GoAssign("__stPoVal_11", new Go.GoBinOp("+", new Go.GoVar("__stPkVal_4"), new Go.GoVar("vB"))),
          Go.rawGo("var __stPoOk_11 bool"),
          new Go.GoIfElse(
            Go.rawGo(
              "__stPoSl_11 := gopurs_runtime.STArrayFloats(__stPoArr_11); uint64(__stPoIdx_11) < uint64(len(__stPoSl_11))",
            ),
            [
              new Go.GoMutate("__stPoSl_11[__stPoIdx_11]", new Go.GoVar("__stPoVal_11")),
              new Go.GoMutate("__stPoOk_11", Go.rawGo("true")),
            ],
            [
              new Go.GoMutate(
                "__stPoOk_11",
                new Go.GoCall(rt("STArrayPokeFloatSlow"), [
                  new Go.GoVar("__stPoArr_11"),
                  new Go.GoVar("__stPoIdx_11"),
                  new Go.GoVar("__stPoVal_11"),
                ]),
              ),
            ],
          ),
          new Go.GoMutate("j_loop", new Go.GoCall(rt("IntAdd"), [new Go.GoVar("j"), new Go.GoInt(stepByTwo ? 2 : 1)])),
          new Go.GoMutate("i_loop", new Go.GoVar("i")),
          new Go.GoMutate("rowK_loop", new Go.GoVar("rowK")),
          new Go.GoMutate("c_loop", new Go.GoVar("c")),
          new Go.GoContinue("exec_jLoop_1"),
        ]),
      ]),
    });

  const outPos = printAll(STArrayLoops.optimizeDecls("M")([makeMatRowFn("Exec_M_matRowPos", false)]));
  const fastPart = outPos.split("exec_jLoop_1:\n")[0];
  assert.match(
    fastPart,
    /__st_licm_exec_jLoop_1_0 := gopurs_runtime\.IntMul\(i_loop, n\)/,
    "must hoist invariant IntMul(i, n)",
  );
  assert.match(fastPart, /j_loop >= 0 && j_loop < n && n <= 2147483647/, "must emit induction guard");
  assert.match(
    fastPart,
    /__st_sub_exec_jLoop_1_\d+ := __st_sl_exec_jLoop_1_0\[__st_licm_exec_jLoop_1_0 : __st_licm_exec_jLoop_1_0 \+ n\]/,
    "must hoist sub-slice for hoisted STArray",
  );
  assert.match(
    fastPart,
    /__st_sub_exec_jLoop_1_\d+ := b\[rowK_loop : rowK_loop \+ n\]/,
    "must hoist sub-slice for native slice b",
  );
  assert.match(fastPart, /j_loop = \(j\) \+ \(1\)/, "must unwrap j_loop = IntAdd(j, 1) to j + 1");
  assert.doesNotMatch(fastPart, /uint64\(__stPkIdx_4\)/, "must eliminate per-iteration STArray peek bounds check");
  assert.doesNotMatch(fastPart, /uint64\(__stPoIdx_11\)/, "must eliminate per-iteration STArray poke bounds check");
  assert.doesNotMatch(fastPart, /if \(!mbB\.V1\)/, "must fold known-Just !mbB.V1 branch");

  const outNeg = printAll(STArrayLoops.optimizeDecls("M")([makeMatRowFn("Exec_M_matRowStep2", true)]));
  const fastNeg = outNeg.split("exec_jLoop_1:\n")[0];
  assert.doesNotMatch(fastNeg, /__st_sub_exec_jLoop_1_/, "non-unit step (j + 2) must fail closed on Pass 6C");
});

test("LinearStringBuilder Pass 3A promotes resetting ASCII charAt loops to zero-copy substring span with stack-buffer spill", () => {
  const fn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_splitTokens"),
    params: [new Tuple("line", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      Go.rawGo("__ascii_line := gopurs_runtime.StringIsCachedASCII(line) || gopurs_runtime.StringIsASCIISlow(line)"),
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var cur_loop string", new Go.GoString("")),
      new Go.GoMutate("var acc_loop []string", Go.rawGo("[]string{}")),
      new Go.GoFor("tok_loop", [
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("var cur string = cur_loop"),
        Go.rawGo("var acc []string = acc_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp(
            ">=",
            new Go.GoVar("i"),
            new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("line")])]),
          ),
          [new Go.GoReturn(new Go.GoCall(new Go.GoVar("append"), [new Go.GoVar("acc"), new Go.GoVar("cur")]))],
          [],
        ),
        new Go.GoAssign("__cu_i_2", new Go.GoVar("i")),
        new Go.GoAssign("__cu_s_2", new Go.GoVar("line")),
        Go.rawGo("var __cu_c_2 string"),
        Go.rawGo("var __cu_ok_2 bool"),
        Go.rawGo(
          "if __ascii_line { if uint64(__cu_i_2) < uint64(len(__cu_s_2)) { __cu_c_2 = __cu_s_2[__cu_i_2:__cu_i_2+1]; __cu_ok_2 = true } } else { __cu_c_2, __cu_ok_2 = gopurs_runtime.StringCharAtCU(__cu_i_2, __cu_s_2) }",
        ),
        new Go.GoAssign(
          "ch",
          new Go.GoStructValue(
            "Data.Maybe.Maybe",
            [Go.TypeString.value, Go.TypeBool.value],
            [new Go.GoVar("__cu_c_2"), new Go.GoVar("__cu_ok_2")],
          ),
        ),
        new Go.GoIfElse(
          new Go.GoBinOp("==", new Go.GoSelector(new Go.GoVar("ch"), "V0"), new Go.GoString(",")),
          [
            new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
            new Go.GoMutate("cur_loop", new Go.GoString("")),
            new Go.GoMutate(
              "acc_loop",
              new Go.GoCall(new Go.GoVar("append"), [new Go.GoVar("acc"), new Go.GoVar("cur")]),
            ),
            new Go.GoContinue("tok_loop"),
          ],
          [],
        ),
        new Go.GoIfElse(
          new Go.GoBinOp("==", new Go.GoSelector(new Go.GoVar("ch"), "V0"), new Go.GoString('"')),
          [
            new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
            new Go.GoMutate("cur_loop", new Go.GoCall(rt("ConcatString"), [new Go.GoVar("cur"), new Go.GoString('"')])),
            new Go.GoMutate("acc_loop", new Go.GoVar("acc")),
            new Go.GoContinue("tok_loop"),
          ],
          [],
        ),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoMutate(
          "cur_loop",
          new Go.GoCall(rt("ConcatString"), [new Go.GoVar("cur"), new Go.GoSelector(new Go.GoVar("ch"), "V0")]),
        ),
        new Go.GoMutate("acc_loop", new Go.GoVar("acc")),
        new Go.GoContinue("tok_loop"),
      ]),
    ]),
  });

  const out = printAll(LinearStringBuilder.optimizeDecls("M")([fn]));
  assert.match(out, /cur_loop__sb_lo := -1/, "must initialize zero-copy span state");
  assert.match(out, /cur_loop__sb_hi\+\+/, "must extend contiguous ASCII span without copying");
  assert.match(
    out,
    /gopurs_runtime\.SpanOrBytesToString\(line, cur_loop__sb_lo, cur_loop__sb_hi, cur_loop__sb\)/,
    "must emit zero-copy span or spilled bytes",
  );
  assert.match(out, /cur_loop__sb_lo = -2/, "literal append must spill span to stack buffer");
});

test("SliceProducerFusion deforests append-only local slice producers and streams Data_String_Common_Split without slice allocation", () => {
  const prodSym = generated("M")("Call_M_gen");
  const splitSym = generated("Data_String_Common")("Data_String_Common_Split");
  const getAlphaSym = generated("M")("Get_M_alpha");

  const prodFn = new Go.GoFunctionDecl({
    name: prodSym,
    params: [new Tuple("w", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      new Go.GoAssign("res", Go.rawGo("[]string{}")),
      new Go.GoForRange("_, pos := range []int64{0, 1}", [
        new Go.GoAssign(
          "al",
          new Go.GoCall(rt("BorrowStringArray"), [new Go.GoCall(new Go.GoRef(new SymbolReference(getAlphaSym)), [])]),
        ),
        new Go.GoForRange("_, c := range al", [
          new Go.GoMutate(
            "res",
            new Go.GoCall(new Go.GoVar("append"), [
              new Go.GoVar("res"),
              new Go.GoCall(rt("ConcatString"), [new Go.GoVar("w"), new Go.GoVar("c")]),
            ]),
          ),
        ]),
      ]),
      new Go.GoReturn(new Go.GoVar("res")),
    ]),
  });

  const consFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_consume"),
    params: [new Tuple("doc", Go.TypeString.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("total", new Go.GoInt(0)),
      new Go.GoAssign(
        "lines",
        new Go.GoCall(new Go.GoRef(new SymbolReference(splitSym)), [new Go.GoString("\n"), new Go.GoVar("doc")]),
      ),
      new Go.GoAssign("linesSrc", new Go.GoVar("lines")),
      new Go.GoForRange("_, line := range linesSrc", [
        new Go.GoAssign("xs", new Go.GoCall(new Go.GoRef(new SymbolReference(prodSym)), [new Go.GoVar("line")])),
        new Go.GoAssign("xsSrc", new Go.GoVar("xs")),
        new Go.GoForRange("_, item := range xsSrc", [
          new Go.GoMutate(
            "total",
            new Go.GoBinOp(
              "+",
              new Go.GoVar("total"),
              new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("item")])]),
            ),
          ),
        ]),
      ]),
      new Go.GoReturn(new Go.GoVar("total")),
    ]),
  });

  // Negative 1: producer whose result is read by len(xs) after the range loop must NOT deforest (Pass 3D),
  // though Pass 5C may safely stack-back it since xs still never escapes the function.
  const negFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_escape"),
    params: [new Tuple("w", Go.TypeString.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("xs", new Go.GoCall(new Go.GoRef(new SymbolReference(prodSym)), [new Go.GoVar("w")])),
      new Go.GoForRange("_, item := range xs", [Go.rawGo("_ = item")]),
      new Go.GoReturn(new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("xs")])])),
    ]),
  });

  // Negative 2: truly escaping slice result (returned from caller) must keep Call_M_gen(w) untouched by both Pass 3D & Pass 5C.
  const negRetFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_escapeRet"),
    params: [new Tuple("w", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      new Go.GoAssign("xs", new Go.GoCall(new Go.GoRef(new SymbolReference(prodSym)), [new Go.GoVar("w")])),
      new Go.GoReturn(new Go.GoVar("xs")),
    ]),
  });

  const out = printAll(SliceProducerFusion.optimizeDecls("M")([prodFn, consFn, negFn, negRetFn]));
  const consOut = out.split("func Call_M_consume")[1].split("func Call_M_escape(")[0];
  const negOut = out.split("func Call_M_escape(")[1].split("func Call_M_escapeRet(")[0];
  const negRetOut = out.split("func Call_M_escapeRet(")[1].split("func Call_M_gen___gopurs_into(")[0];
  assert.doesNotMatch(consOut, /Data_String_Common_Split/, "must fuse non-escaping Data_String_Common_Split loop");
  assert.match(consOut, /gopurs_runtime\.StringIndex/, "must stream split via StringIndex");
  assert.doesNotMatch(consOut, /Call_M_gen\(/, "must deforest non-escaping append-only producer call");
  assert.match(
    consOut,
    /al := gopurs_runtime\.BorrowStringArray\(Get_M_alpha\(\)\)[\s\S]*?for _, pos/,
    "must hoist pure BorrowStringArray(Get_*()) before outer range loop",
  );
  assert.match(negOut, /for _, item := range xs/, "post-loop len(xs) must fail closed on Pass 3D deforestation");
  assert.match(negRetOut, /Call_M_gen\(w\)/, "returned escaping slice must fail closed on both Pass 3D and Pass 5C");
});

test("SimdLoops vectorizes AXPY, 2D nearest-neighbor argmin, wrapping int64 sum, and add-const, and fails closed on non-matching loops", () => {
  const unitCall = new Go.GoCall(new Go.GoRef(new SymbolReference(generated("Data_Unit")("Get_Data_Unit_unit"))), []);

  // 1. AXPY: dst[j] = dst[j] + a * src[j]
  const axpyFn = new Go.GoFunctionDecl({
    name: generated("M")("Exec_M_axpy"),
    params: [
      new Tuple("dst", new Go.TypeNativeArray(Go.TypeFloat64.value)),
      new Tuple("src", new Go.TypeNativeArray(Go.TypeFloat64.value)),
      new Tuple("j_loop", Go.TypeInt64.value),
      new Tuple("n_loop", Go.TypeInt64.value),
      new Tuple("a_loop", Go.TypeFloat64.value),
    ],
    result: Go.TypeValue.value,
    body: new Go.GoFor("axpy_f0", [
      Go.rawGo("var j int64 = j_loop"),
      Go.rawGo("var n int64 = n_loop"),
      Go.rawGo("var a float64 = a_loop"),
      Go.rawGo("{"),
      new Go.GoIfElse(new Go.GoBinOp(">=", new Go.GoVar("j"), new Go.GoVar("n")), [new Go.GoReturn(unitCall)], []),
      Go.rawGo("}"),
      Go.rawGo("{"),
      Go.rawGo("var old float64"),
      new Go.GoMutate("old", Go.rawGo("dst[j]")),
      new Go.GoAssign(
        "mv",
        new Go.GoStructValue(
          "Data.Maybe.Maybe",
          [Go.TypeFloat64.value, Go.TypeBool.value],
          [new Go.GoIndex(new Go.GoVar("src"), new Go.GoVar("j")), Go.rawGo("true")],
        ),
      ),
      Go.rawGo("var t float64"),
      new Go.GoMutate(
        "t",
        new Go.GoBinOp(
          "+",
          new Go.GoVar("old"),
          new Go.GoBinOp("*", new Go.GoVar("a"), new Go.GoStructAccess(new Go.GoVar("mv"), "V0")),
        ),
      ),
      new Go.GoMutate("dst[j]", new Go.GoVar("t")),
      new Go.GoMutate("j_loop", new Go.GoBinOp("+", new Go.GoVar("j"), new Go.GoInt(1))),
      new Go.GoMutate("n_loop", new Go.GoVar("n")),
      new Go.GoMutate("a_loop", new Go.GoVar("a")),
      new Go.GoContinue("axpy_f0"),
      Go.rawGo("}"),
    ]),
  });

  // 2. 2D nearest-neighbor argmin
  const argminFn = new Go.GoFunctionDecl({
    name: generated("M")("Exec_M_argmin"),
    params: [
      new Tuple("cx", new Go.TypeNativeArray(Go.TypeFloat64.value)),
      new Tuple("cy", new Go.TypeNativeArray(Go.TypeFloat64.value)),
      new Tuple("c_loop", Go.TypeInt64.value),
      new Tuple("k_loop", Go.TypeInt64.value),
      new Tuple("px_loop", Go.TypeFloat64.value),
      new Tuple("py_loop", Go.TypeFloat64.value),
      new Tuple("bestC_loop", Go.TypeInt64.value),
      new Tuple("bestD_loop", Go.TypeFloat64.value),
    ],
    result: Go.TypeInt64.value,
    body: new Go.GoFor("argmin_f0", [
      Go.rawGo("var c int64 = c_loop"),
      Go.rawGo("var k int64 = k_loop"),
      Go.rawGo("var px float64 = px_loop"),
      Go.rawGo("var py float64 = py_loop"),
      Go.rawGo("var bestC int64 = bestC_loop"),
      Go.rawGo("var bestD float64 = bestD_loop"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("c"), new Go.GoVar("k")),
        [new Go.GoReturn(new Go.GoVar("bestC"))],
        [],
      ),
      new Go.GoAssign("mx", Go.rawGo("cx[c]")),
      new Go.GoAssign("my", Go.rawGo("cy[c]")),
      new Go.GoAssign("dx", new Go.GoBinOp("-", new Go.GoVar("px"), new Go.GoVar("mx"))),
      new Go.GoAssign("dy", new Go.GoBinOp("-", new Go.GoVar("py"), new Go.GoVar("my"))),
      new Go.GoAssign(
        "d",
        new Go.GoBinOp(
          "+",
          new Go.GoBinOp("*", new Go.GoVar("dx"), new Go.GoVar("dx")),
          new Go.GoBinOp("*", new Go.GoVar("dy"), new Go.GoVar("dy")),
        ),
      ),
      new Go.GoIfElse(
        new Go.GoBinOp("<", new Go.GoVar("d"), new Go.GoVar("bestD")),
        [
          new Go.GoMutate("c_loop", new Go.GoBinOp("+", new Go.GoVar("c"), new Go.GoInt(1))),
          new Go.GoMutate("k_loop", new Go.GoVar("k")),
          new Go.GoMutate("px_loop", new Go.GoVar("px")),
          new Go.GoMutate("py_loop", new Go.GoVar("py")),
          new Go.GoMutate("bestC_loop", new Go.GoVar("c")),
          new Go.GoMutate("bestD_loop", new Go.GoVar("d")),
          new Go.GoContinue("argmin_f0"),
        ],
        [],
      ),
      new Go.GoBlock([
        new Go.GoMutate("c_loop", new Go.GoBinOp("+", new Go.GoVar("c"), new Go.GoInt(1))),
        new Go.GoMutate("k_loop", new Go.GoVar("k")),
        new Go.GoMutate("px_loop", new Go.GoVar("px")),
        new Go.GoMutate("py_loop", new Go.GoVar("py")),
        new Go.GoMutate("bestC_loop", new Go.GoVar("bestC")),
        new Go.GoMutate("bestD_loop", new Go.GoVar("bestD")),
        new Go.GoContinue("argmin_f0"),
      ]),
    ]),
  });

  // 3. Wrapping int64 sum
  const sumFn = new Go.GoFunctionDecl({
    name: generated("M")("Exec_M_sum"),
    params: [
      new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("i_loop", Go.TypeInt64.value),
      new Tuple("n_loop", Go.TypeInt64.value),
      new Tuple("acc_loop", Go.TypeInt64.value),
    ],
    result: Go.TypeInt64.value,
    body: new Go.GoFor("sum_f0", [
      Go.rawGo("var i int64 = i_loop"),
      Go.rawGo("var n int64 = n_loop"),
      Go.rawGo("var acc int64 = acc_loop"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
        [new Go.GoReturn(new Go.GoVar("acc"))],
        [],
      ),
      Go.rawGo("var v int64"),
      new Go.GoMutate("v", Go.rawGo("xs[i]")),
      new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
      new Go.GoMutate("n_loop", new Go.GoVar("n")),
      new Go.GoMutate("acc_loop", new Go.GoCall(rt("IntAdd"), [new Go.GoVar("acc"), new Go.GoVar("v")])),
      new Go.GoContinue("sum_f0"),
    ]),
  });

  // 4. Negative: argmin whose exit returns bestD instead of bestC must fail closed
  const argminNeg = new Go.GoFunctionDecl({
    name: generated("M")("Exec_M_argminNeg"),
    params: argminFn.value0.params,
    result: Go.TypeFloat64.value,
    body: new Go.GoFor("argmin_neg", [
      Go.rawGo("var c int64 = c_loop"),
      Go.rawGo("var k int64 = k_loop"),
      Go.rawGo("var px float64 = px_loop"),
      Go.rawGo("var py float64 = py_loop"),
      Go.rawGo("var bestC int64 = bestC_loop"),
      Go.rawGo("var bestD float64 = bestD_loop"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("c"), new Go.GoVar("k")),
        [new Go.GoReturn(new Go.GoVar("bestD"))],
        [],
      ),
      new Go.GoAssign("mx", Go.rawGo("cx[c]")),
      new Go.GoAssign("my", Go.rawGo("cy[c]")),
      new Go.GoAssign("dx", new Go.GoBinOp("-", new Go.GoVar("px"), new Go.GoVar("mx"))),
      new Go.GoAssign("dy", new Go.GoBinOp("-", new Go.GoVar("py"), new Go.GoVar("my"))),
      new Go.GoAssign(
        "d",
        new Go.GoBinOp(
          "+",
          new Go.GoBinOp("*", new Go.GoVar("dx"), new Go.GoVar("dx")),
          new Go.GoBinOp("*", new Go.GoVar("dy"), new Go.GoVar("dy")),
        ),
      ),
      new Go.GoIfElse(
        new Go.GoBinOp("<", new Go.GoVar("d"), new Go.GoVar("bestD")),
        [
          new Go.GoMutate("c_loop", new Go.GoBinOp("+", new Go.GoVar("c"), new Go.GoInt(1))),
          new Go.GoMutate("k_loop", new Go.GoVar("k")),
          new Go.GoMutate("px_loop", new Go.GoVar("px")),
          new Go.GoMutate("py_loop", new Go.GoVar("py")),
          new Go.GoMutate("bestC_loop", new Go.GoVar("c")),
          new Go.GoMutate("bestD_loop", new Go.GoVar("d")),
          new Go.GoContinue("argmin_neg"),
        ],
        [],
      ),
      new Go.GoBlock([
        new Go.GoMutate("c_loop", new Go.GoBinOp("+", new Go.GoVar("c"), new Go.GoInt(1))),
        new Go.GoMutate("k_loop", new Go.GoVar("k")),
        new Go.GoMutate("px_loop", new Go.GoVar("px")),
        new Go.GoMutate("py_loop", new Go.GoVar("py")),
        new Go.GoMutate("bestC_loop", new Go.GoVar("bestC")),
        new Go.GoMutate("bestD_loop", new Go.GoVar("bestD")),
        new Go.GoContinue("argmin_neg"),
      ]),
    ]),
  });

  // 5. Negative: non-unit step (j + 2) must fail closed
  const nonUnitAxpy = new Go.GoFunctionDecl({
    name: generated("M")("Exec_M_axpyStep2"),
    params: axpyFn.value0.params,
    result: Go.TypeValue.value,
    body: new Go.GoFor("axpy_s2", [
      Go.rawGo("var j int64 = j_loop"),
      Go.rawGo("var n int64 = n_loop"),
      Go.rawGo("var a float64 = a_loop"),
      new Go.GoIfElse(new Go.GoBinOp(">=", new Go.GoVar("j"), new Go.GoVar("n")), [new Go.GoReturn(unitCall)], []),
      Go.rawGo("var old float64"),
      new Go.GoMutate("old", Go.rawGo("dst[j]")),
      new Go.GoMutate(
        "dst[j]",
        new Go.GoBinOp("+", new Go.GoVar("old"), new Go.GoBinOp("*", new Go.GoVar("a"), Go.rawGo("src[j]"))),
      ),
      new Go.GoMutate("j_loop", new Go.GoBinOp("+", new Go.GoVar("j"), new Go.GoInt(2))),
      new Go.GoMutate("n_loop", new Go.GoVar("n")),
      new Go.GoMutate("a_loop", new Go.GoVar("a")),
      new Go.GoContinue("axpy_s2"),
    ]),
  });

  const out = printAll(SimdLoops.optimizeDecls("M")([axpyFn, argminFn, sumFn, argminNeg, nonUnitAxpy]));
  const axpyOut = out.split("func Exec_M_axpy(")[1].split("func Exec_M_argmin(")[0];
  const argminOut = out.split("func Exec_M_argmin(")[1].split("func Exec_M_sum(")[0];
  const sumOut = out.split("func Exec_M_sum(")[1].split("func Exec_M_argminNeg(")[0];
  const negArgminOut = out.split("func Exec_M_argminNeg(")[1].split("func Exec_M_axpyStep2(")[0];
  const negStepOut = out.split("func Exec_M_axpyStep2(")[1];

  assert.match(
    axpyOut,
    /gopurs_runtime\.AxpyFloat64\(dst\[j_loop : n_loop\], src\[j_loop : n_loop\], a_loop\)/,
    "must vectorize float64 AXPY loop",
  );
  assert.match(
    argminOut,
    /gopurs_runtime\.ArgMinDistSq2DFloat64\(px_loop, py_loop, cx\[c_loop : k_loop\], cy\[c_loop : k_loop\], int64\(-1\), bestD_loop\)/,
    "must vectorize 2D argmin loop",
  );
  assert.match(
    sumOut,
    /gopurs_runtime\.SumInt64Wrap32\(xs\[i_loop : n_loop\]\)/,
    "must vectorize wrapping int64 sum loop",
  );
  assert.doesNotMatch(negArgminOut, /ArgMinDistSq2DFloat64/, "argmin whose exit uses bestD must fail closed");
  assert.doesNotMatch(negStepOut, /AxpyFloat64/, "non-unit-step AXPY must fail closed");
});

test("ClosureCoalesce lifts 1- and 2-int64 immutable closures, coalesces nested ADTs in exact order, and fails closed on mutation/3-captures/raw/single-node", () => {
  const pureSym = generated("M")("Constructor_M_Pure");
  const putSym = generated("M")("Constructor_M_Put");
  const impSym = generated("M")("Constructor_M_Impure");
  const consSym = generated("M")("Constructor_M_Cons");
  const tupSym = generated("M")("Constructor_M_Tuple");
  const stepSym = generated("M")("Call_M_step");

  const mkBox = (hash, sym, args) =>
    new Go.GoBoxStructPointer(hash, new Go.GoConstructor("1", sym, [Go.TypeValue.value], args));

  // 1. Nested closures: outer captures x (int64), inner captures x and s2 (assigned from IntModPos64)
  //    AND inner returns a 3-node nested boxed ADT tree, while else branch returns a 1-node ADT.
  const nestedFn = new Go.GoFunctionDecl({
    name: stepSym,
    params: [new Tuple("x", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("s", Go.TypeValue.value)],
            [
              new Go.GoAssign(
                "s2",
                new Go.GoCall(rt("IntModPos64"), [
                  new Go.GoStructAccess(new Go.GoVar("s"), "IntVal"),
                  new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(97)]),
                ]),
              ),
              new Go.GoReturn(
                new Go.GoCall(rt("Func"), [
                  new Go.GoFuncBlock(
                    [new Tuple("_", Go.TypeValue.value)],
                    [
                      Go.rawGo("var __t_branch_0 gopurs_runtime.Value"),
                      Go.rawGo("{"),
                      new Go.GoIfElse(
                        new Go.GoBinOp("==", new Go.GoBinOp("&", new Go.GoVar("x"), new Go.GoInt(3)), new Go.GoInt(0)),
                        [
                          new Go.GoMutate(
                            "__t_branch_0",
                            mkBox("100", impSym, [
                              mkBox("200", putSym, [
                                new Go.GoVar("s2"),
                                mkBox("300", pureSym, [new Go.GoCall(rt("Int"), [new Go.GoVar("s2")])]),
                              ]),
                            ]),
                          ),
                          Go.rawGo("goto end_branch_0"),
                        ],
                        [],
                      ),
                      Go.rawGo("}"),
                      Go.rawGo("{"),
                      new Go.GoMutate(
                        "__t_branch_0",
                        mkBox("300", pureSym, [new Go.GoCall(rt("Int"), [new Go.GoVar("s2")])]),
                      ),
                      Go.rawGo("}"),
                      Go.rawGo("end_branch_0:"),
                      new Go.GoReturn(new Go.GoVar("__t_branch_0")),
                    ],
                    Go.TypeValue.value,
                  ),
                ]),
              ),
            ],
            Go.TypeValue.value,
          ),
        ]),
      ),
    ]),
  });

  // 2. Loop-local immutable int64 `var i int64 = i_loop` captured by 1-arg closure
  const loopCapFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_loopCap"),
    params: [new Tuple("i_loop", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoFor("lp", [
      Go.rawGo("var i int64 = i_loop"),
      new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
      new Go.GoReturn(
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("_u", Go.TypeValue.value)],
            [new Go.GoReturn(new Go.GoCall(new Go.GoRef(new SymbolReference(stepSym)), [new Go.GoVar("i")]))],
            Go.TypeValue.value,
          ),
        ]),
      ),
    ]),
  });

  // 3. Unboxed 2-node ADT coalescing: Cons(Tuple(a, b), nil)
  const unboxedAdtFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_unboxed"),
    params: [new Tuple("a", Go.TypeInt64.value), new Tuple("b", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "xs",
        new Go.GoConstructor(
          "1",
          consSym,
          [Go.TypeValue.value],
          [
            new Go.GoConstructor(
              "1",
              tupSym,
              [Go.TypeInt64.value, Go.TypeInt64.value],
              [new Go.GoVar("a"), new Go.GoVar("b")],
            ),
            new Go.GoConstructor("1", consSym, [Go.TypeValue.value], []),
          ],
        ),
      ),
      new Go.GoReturn(new Go.GoCall(rt("Box"), [new Go.GoVar("xs")])),
    ]),
  });

  // 4. Negative: mutated captured int64 MUST NOT lift
  const mutNegFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_mutNeg"),
    params: [new Tuple("m", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "f",
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("a", Go.TypeValue.value)],
            [
              new Go.GoReturn(
                new Go.GoCall(rt("Int"), [
                  new Go.GoBinOp("+", new Go.GoVar("m"), new Go.GoStructAccess(new Go.GoVar("a"), "IntVal")),
                ]),
              ),
            ],
            Go.TypeValue.value,
          ),
        ]),
      ),
      new Go.GoMutate("m", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(99)])),
      new Go.GoReturn(new Go.GoVar("f")),
    ]),
  });

  // 5. Negative: 3 int64 captures, non-int64 capture, or unanalyzed GoRaw MUST NOT lift
  const negMiscFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_negMisc"),
    params: [
      new Tuple("a", Go.TypeInt64.value),
      new Tuple("b", Go.TypeInt64.value),
      new Tuple("c", Go.TypeInt64.value),
      new Tuple("s", Go.TypeString.value),
    ],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "f3",
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("_", Go.TypeValue.value)],
            [
              new Go.GoReturn(
                new Go.GoCall(rt("Int"), [
                  new Go.GoBinOp("+", new Go.GoVar("a"), new Go.GoBinOp("+", new Go.GoVar("b"), new Go.GoVar("c"))),
                ]),
              ),
            ],
            Go.TypeValue.value,
          ),
        ]),
      ),
      new Go.GoAssign(
        "fStr",
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("_", Go.TypeValue.value)],
            [new Go.GoReturn(new Go.GoCall(rt("Str"), [new Go.GoVar("s")]))],
            Go.TypeValue.value,
          ),
        ]),
      ),
      new Go.GoAssign(
        "fRaw",
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("_", Go.TypeValue.value)],
            [new Go.GoReturn(new Go.GoCall(rt("Int"), [Go.rawGo("a + 1")]))],
            Go.TypeValue.value,
          ),
        ]),
      ),
      new Go.GoReturn(new Go.GoVar("f3")),
    ]),
  });

  const out = printAll(ClosureCoalesce.optimizeDecls("M")([nestedFn, loopCapFn, unboxedAdtFn, mutNegFn, negMiscFn]));
  const stepOut = out.split("func Call_M_step(")[1].split("func Call_M_loopCap(")[0];
  const loopOut = out.split("func Call_M_loopCap(")[1].split("func Call_M_unboxed(")[0];
  const unboxedOut = out.split("func Call_M_unboxed(")[1].split("func Call_M_mutNeg(")[0];
  const mutOut = out.split("func Call_M_mutNeg(")[1].split("func Call_M_negMisc(")[0];
  const negMiscOut = out.split("func Call_M_negMisc(")[1].split("func Cap")[0];
  const capOut = "func Cap" + out.split("func Cap").slice(1).join("func Cap");

  assert.match(stepOut, /gopurs_runtime\.FuncCapInt\(Cap1_M_/, "outer 1-int64 closure must lift to FuncCapInt");
  assert.match(
    capOut,
    /gopurs_runtime\.FuncCapInt2\(Cap2P_M_\d+, Cap2_M_\d+, s2, x\)/,
    "inner 2-int64 closure must lift to FuncCapInt2",
  );
  assert.match(
    loopOut,
    /gopurs_runtime\.FuncCapInt\(Cap1_M_\d+, i\)/,
    "immutable loop-local var i int64 must lift to FuncCapInt",
  );
  assert.match(
    capOut,
    /__adt_pack_0 := new\(struct\{ F0 Constructor_M_Impure\[gopurs_runtime\.Value\]; F1 Constructor_M_Put\[gopurs_runtime\.Value\]; F2 Constructor_M_Pure\[gopurs_runtime\.Value\] \}\)/,
    "3-node nested boxed ADT must coalesce into single pack struct",
  );
  assert.match(
    capOut,
    /&Constructor_M_Pure\[gopurs_runtime\.Value\]\{1, gopurs_runtime\.Int\(s2\)\}/,
    "single-node ADT branch must stay uncoalesced",
  );
  assert.match(
    unboxedOut,
    /__adt_pack_0 := new\(struct\{ F0 Constructor_M_Cons\[gopurs_runtime\.Value\]; F1 Constructor_M_Tuple\[int64, int64\] \}\)/,
    "unboxed 2-node ADT must coalesce into single pack struct",
  );
  assert.doesNotMatch(mutOut, /FuncCapInt/, "mutated int64 capture must fail closed");
  assert.doesNotMatch(negMiscOut, /FuncCapInt/, "3-int64, string, and raw-expr captures must fail closed");
});

test("SliceProducerFusion Pass 5C promotes linear loop slice producers to stack-backed ___gopurs_into at non-escaping sites and fails closed on escape or aliased producers", () => {
  const parseSym = generated("M")("Call_M_parseFields");
  const aliasProdSym = generated("M")("Call_M_aliasProd");

  // 1. Linear TCO-loop slice producer (mirrors parseCsvFields)
  const parseFn = new Go.GoFunctionDecl({
    name: parseSym,
    params: [new Tuple("line", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      Go.rawGo("{"),
      Go.rawGo("var i_loop int64 = int64(0)"),
      Go.rawGo("var acc_loop []string = []string{}"),
      new Go.GoFor("lp", [
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("var acc []string = acc_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoInt(5)),
          [new Go.GoReturn(new Go.GoCall(rt("AppendGrow"), [new Go.GoVar("acc"), new Go.GoVar("line")]))],
          [],
        ),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoMutate("acc_loop", new Go.GoCall(rt("AppendGrow"), [new Go.GoVar("acc"), new Go.GoVar("line")])),
        new Go.GoContinue("lp"),
      ]),
      Go.rawGo("}"),
    ]),
  });

  // 2. Negative producer: aliases `acc` into a second slice before appending -> MUST NOT generate ___gopurs_into
  const aliasProdFn = new Go.GoFunctionDecl({
    name: aliasProdSym,
    params: [new Tuple("line", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      Go.rawGo("var acc []string = []string{}"),
      new Go.GoAssign("other", new Go.GoVar("acc")),
      new Go.GoMutate("acc", new Go.GoCall(rt("AppendGrow"), [new Go.GoVar("acc"), new Go.GoVar("line")])),
      new Go.GoReturn(new Go.GoVar("other")),
    ]),
  });

  // 3. Positive consumer: calls parseFields and only indexes via arrayIndex IIFE
  const goodConsumer = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_useNonEscaping"),
    params: [new Tuple("line", Go.TypeString.value)],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoAssign("cols", new Go.GoCall(new Go.GoRef(new SymbolReference(parseSym)), [new Go.GoVar("line")])),
      new Go.GoAssign("arg0", new Go.GoVar("cols")),
      new Go.GoAssign("idx", new Go.GoInt(1)),
      new Go.GoAssign(
        "mv",
        new Go.GoCall(
          new Go.GoFuncLit(
            [],
            [
              new Go.GoAssign("val", new Go.GoVar("arg0")),
              new Go.GoAssign("src", new Go.GoVar("val")),
              new Go.GoIfElse(
                new Go.GoBinOp(
                  "<",
                  new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar("idx")]),
                  new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoCall(new Go.GoVar("len"), [Go.rawGo("src")])]),
                ),
                [
                  new Go.GoReturn(
                    new Go.GoStructValue(
                      "Data.Maybe.Maybe",
                      [Go.TypeString.value, Go.TypeBool.value],
                      [new Go.GoIndex(Go.rawGo("(src)"), new Go.GoVar("idx")), Go.rawGo("true")],
                    ),
                  ),
                ],
                [],
              ),
            ],
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [Go.TypeString.value, Go.TypeBool.value],
              [new Go.GoString(""), Go.rawGo("false")],
            ),
            new Go.TypeStructValue("Data.Maybe.Maybe", [Go.TypeString.value, Go.TypeBool.value]),
          ),
          [],
        ),
      ),
      new Go.GoReturn(new Go.GoStructAccess(new Go.GoVar("mv"), "V0")),
    ]),
  });

  // 4. Negative consumer: returns `cols` (escaping!) + calls aliasProd (non-linear producer!)
  const badConsumer = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_useEscaping"),
    params: [new Tuple("line", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      new Go.GoAssign("a", new Go.GoCall(new Go.GoRef(new SymbolReference(aliasProdSym)), [new Go.GoVar("line")])),
      new Go.GoAssign("n", new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("a")])),
      Go.rawGo("_ = n"),
      new Go.GoAssign("cols", new Go.GoCall(new Go.GoRef(new SymbolReference(parseSym)), [new Go.GoVar("line")])),
      new Go.GoReturn(new Go.GoVar("cols")),
    ]),
  });

  const out = printAll(SliceProducerFusion.optimizeDecls("M")([parseFn, aliasProdFn, goodConsumer, badConsumer]));
  const goodOut = out.split("func Call_M_useNonEscaping(")[1].split("func Call_M_useEscaping(")[0];
  const badOut = out.split("func Call_M_useEscaping(")[1].split("func Call_M_parseFields___gopurs_into(")[0];
  const intoOut = out.split("func Call_M_parseFields___gopurs_into(")[1] || "";

  assert.match(goodOut, /var __sbuf_0 \[8\]string/, "non-escaping call must allocate stack [8]T scratch buffer");
  assert.match(
    goodOut,
    /cols := Call_M_parseFields___gopurs_into\(line, __sbuf_0\[:0\]\)/,
    "non-escaping call must invoke ___gopurs_into with stack slice",
  );
  assert.match(
    intoOut,
    /var acc_loop \[\]string = __gopurs_sbuf/,
    "___gopurs_into must seed accumulator from __gopurs_sbuf",
  );
  assert.doesNotMatch(badOut, /___gopurs_into/, "escaping slice and aliased producer must both fail closed");
  assert.doesNotMatch(out, /Call_M_aliasProd___gopurs_into/, "aliased producer must not generate ___gopurs_into");
});

test("TailReturnPass eliminates multi-line anonymous record struct tail temporaries and rejects multi-statement raw declarations", () => {
  const multiLineDecl = "var __t0 struct{\n\tP_acc int64\n\tP_tick int64\n}";
  const body = new Go.GoBlock([
    Go.rawGo(multiLineDecl),
    new Go.GoIfElse(
      new Go.GoBinOp(">", new Go.GoVar("x"), new Go.GoInt(0)),
      [new Go.GoMutate("__t0", new Go.GoVar("a"))],
      [new Go.GoMutate("__t0", new Go.GoVar("b"))],
    ),
    new Go.GoReturn(new Go.GoVar("__t0")),
  ]);
  const fn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_recTail"),
    params: [new Tuple("x", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body,
  });
  const printed = printGoDecl(fn);
  assert.doesNotMatch(printed, /var __t0/, "multi-line record struct tail temp must be eliminated");
  assert.match(printed, /return a[\s\S]*return b/, "both branches must return directly");

  // Negative: raw fragment with second statement after newline at depth 0 must NOT be treated as single var decl.
  const badBody = new Go.GoBlock([
    Go.rawGo("var __t1 int64\nx = 2"),
    new Go.GoIfElse(
      new Go.GoBinOp(">", new Go.GoVar("x"), new Go.GoInt(0)),
      [new Go.GoMutate("__t1", new Go.GoInt(1))],
      [new Go.GoMutate("__t1", new Go.GoInt(2))],
    ),
    new Go.GoReturn(new Go.GoVar("__t1")),
  ]);
  const badOpt = TailReturnPass.optimize(badBody);
  const badFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_badDecl"),
    params: [new Tuple("x", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: badOpt,
  });
  assert.match(printGoDecl(badFn), /var __t1 int64/, "multi-statement raw var decl must fail closed");
});
