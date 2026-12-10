import assert from "node:assert/strict";
import test from "node:test";
import * as DataTuple from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as AdtMicroOpts from "../../../output/Gopurs.Opt.Calls.AdtMicroOpts/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";

const { Tuple } = DataTuple;

function rtCall(name, args) {
  return new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name), args);
}

function sym(name) {
  return GoSymbol.generated("TestMod")(name);
}

function makeDecl(name, params, result, body) {
  return new Go.GoFunctionDecl({ name: sym(name), params, result, body });
}

test("Wave G2: STArrayLoops emits read-only STArrayInts fast branch alongside STArrayInt32s fast branch", () => {
  const decl = makeDecl(
    "Exec_Test_dpInner",
    [
      new Tuple("j_loop", Go.TypeInt64.value),
      new Tuple("n_loop", Go.TypeInt64.value),
      new Tuple("arr_loop", Go.TypeValue.value),
    ],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoFor("dp_loop", [
        Go.rawGo("var j int64 = j_loop"),
        Go.rawGo("var n int64 = n_loop"),
        Go.rawGo("var arr gopurs_runtime.Value = arr_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("j"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoInt(0))],
          [],
        ),
        new Go.GoAssign("__stPoIdx_0", new Go.GoVar("j")),
        new Go.GoAssign("__stPoVal_0", rtCall("IntAdd", [new Go.GoVar("j"), new Go.GoInt(1)])),
        new Go.GoAssign("__stPoArr_0", new Go.GoVar("arr")),
        Go.rawGo("var __stPoOk_0 bool"),
        new Go.GoIfElse(
          Go.rawGo(
            "__stPoSl_0 := gopurs_runtime.STArrayInt32s(__stPoArr_0); uint64(__stPoIdx_0) < uint64(len(__stPoSl_0)) && int64(int32(__stPoVal_0)) == __stPoVal_0",
          ),
          [
            new Go.GoMutate(
              "__stPoSl_0[__stPoIdx_0]",
              new Go.GoCall(new Go.GoVar("int32"), [new Go.GoVar("__stPoVal_0")]),
            ),
            new Go.GoMutate("__stPoOk_0", Go.rawGo("true")),
          ],
          [
            new Go.GoMutate(
              "__stPoOk_0",
              rtCall("STArrayPokeIntSlow", [
                new Go.GoVar("__stPoArr_0"),
                new Go.GoVar("__stPoIdx_0"),
                new Go.GoVar("__stPoVal_0"),
              ]),
            ),
          ],
        ),
        new Go.GoMutate("j_loop", rtCall("IntAdd", [new Go.GoVar("j"), new Go.GoInt(1)])),
        new Go.GoMutate("n_loop", new Go.GoVar("n")),
        new Go.GoMutate("arr_loop", new Go.GoVar("arr")),
        new Go.GoContinue("dp_loop"),
      ]),
    ]),
  );

  const out = printGoDecl(STArrayLoops.optimizeDecls("TestMod")([decl])[0]);
  assert.match(out, /gopurs_runtime\.STArrayInt32s\(arr_loop\)/);
  assert.match(out, /gopurs_runtime\.STArrayInts\(arr_loop\)/);
  // Read-only dual-tier branch must NEVER mutate array kind via STArrayEnsureInt64s.
  assert.doesNotMatch(out, /STArrayEnsureInt64s/);
  // Both fast loops must have distinct renamed labels.
  assert.match(out, /dp_loop_f0:/);
  assert.match(out, /dp_loop_f1:/);
});

test("Wave G3: SmallLoopClean eliminates invariant loop params, trivial copies, loop label, and lowers IntAdd/IntSub; fails closed on parallel multi-var updates", () => {
  const posDecl = makeDecl(
    "Call_Test_prefixMatch",
    [
      new Tuple("buf", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("p1_loop", Go.TypeInt64.value),
      new Tuple("p2_loop", Go.TypeInt64.value),
      new Tuple("n_loop", Go.TypeInt64.value),
      new Tuple("acc_loop", Go.TypeInt64.value),
    ],
    Go.TypeInt64.value,
    new Go.GoFor("match_lbl", [
      Go.rawGo("var p1 int64 = p1_loop"),
      Go.rawGo("_ = p1"),
      Go.rawGo("var p2 int64 = p2_loop"),
      Go.rawGo("_ = p2"),
      Go.rawGo("var n int64 = n_loop"),
      Go.rawGo("_ = n"),
      Go.rawGo("var acc int64 = acc_loop"),
      Go.rawGo("_ = acc"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(
          "||",
          new Go.GoBinOp(">=", new Go.GoVar("acc"), new Go.GoInt(18)),
          new Go.GoBinOp(">=", rtCall("IntAdd", [new Go.GoVar("p2"), new Go.GoVar("acc")]), new Go.GoVar("n")),
        ),
        [new Go.GoReturn(new Go.GoVar("acc"))],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoAssign("a0", new Go.GoVar("buf")),
      new Go.GoAssign("i0", rtCall("IntAdd", [new Go.GoVar("p1"), new Go.GoVar("acc")])),
      Go.rawGo("var t0 int64"),
      new Go.GoMutate("t0", new Go.GoInt(-1)),
      new Go.GoIfElse(
        new Go.GoBinOp(
          "<",
          new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar("i0")]),
          new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("a0")])]),
        ),
        [new Go.GoMutate("t0", new Go.GoIndex(new Go.GoVar("a0"), new Go.GoVar("i0")))],
        [],
      ),
      new Go.GoAssign("a1", new Go.GoVar("buf")),
      new Go.GoAssign("i1", rtCall("IntAdd", [new Go.GoVar("p2"), new Go.GoVar("acc")])),
      Go.rawGo("var t1 int64"),
      new Go.GoMutate("t1", new Go.GoInt(-1)),
      new Go.GoIfElse(
        new Go.GoBinOp(
          "<",
          new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar("i1")]),
          new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("a1")])]),
        ),
        [new Go.GoMutate("t1", new Go.GoIndex(new Go.GoVar("a1"), new Go.GoVar("i1")))],
        [],
      ),
      new Go.GoIfElse(
        new Go.GoBinOp("==", new Go.GoVar("t0"), new Go.GoVar("t1")),
        [
          new Go.GoMutate("p1_loop", new Go.GoVar("p1")),
          new Go.GoMutate("p2_loop", new Go.GoVar("p2")),
          new Go.GoMutate("n_loop", new Go.GoVar("n")),
          new Go.GoMutate("acc_loop", rtCall("IntAdd", [new Go.GoVar("acc"), new Go.GoInt(1)])),
          new Go.GoContinue("match_lbl"),
        ],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoReturn(new Go.GoVar("acc")),
      Go.rawGo("}"),
    ]),
  );

  const posOut = printGoDecl(AdtMicroOpts.optimizeDecls("TestMod")([posDecl])[0]);
  assert.doesNotMatch(posOut, /match_lbl/);
  assert.doesNotMatch(posOut, /if false \{ continue/);
  assert.doesNotMatch(posOut, /var p1 int64/);
  assert.doesNotMatch(posOut, /var acc int64/);
  assert.doesNotMatch(posOut, /a0 := buf/);
  assert.doesNotMatch(posOut, /gopurs_runtime\.IntAdd/);
  assert.match(posOut, /t0 := int64\(-1\)/);
  assert.doesNotMatch(posOut, /_ = i0/);
  assert.match(posOut, /if \(t0\) != \(t1\)/);

  // Parallel swap of 2 updating vars (`a_loop = b; b_loop = a`): MUST NOT drop header copies!
  const swapDecl = makeDecl(
    "Call_Test_fibSwap",
    [
      new Tuple("n_loop", Go.TypeInt64.value),
      new Tuple("a_loop", Go.TypeInt64.value),
      new Tuple("b_loop", Go.TypeInt64.value),
    ],
    Go.TypeInt64.value,
    new Go.GoFor("swap_lbl", [
      Go.rawGo("var n int64 = n_loop"),
      Go.rawGo("var a int64 = a_loop"),
      Go.rawGo("var b int64 = b_loop"),
      new Go.GoIfElse(
        new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)),
        [new Go.GoReturn(new Go.GoVar("a"))],
        [],
      ),
      new Go.GoMutate("n_loop", rtCall("IntSub", [new Go.GoVar("n"), new Go.GoInt(1)])),
      new Go.GoMutate("a_loop", new Go.GoVar("b")),
      new Go.GoMutate("b_loop", rtCall("IntAdd", [new Go.GoVar("a"), new Go.GoVar("b")])),
      new Go.GoContinue("swap_lbl"),
    ]),
  );
  const swapOut = printGoDecl(AdtMicroOpts.optimizeDecls("TestMod")([swapDecl])[0]);
  // All 3 vars update -> MUST keep header copies `var a int64 = a_loop` and `var b int64 = b_loop`.
  assert.match(swapOut, /var a int64 = a_loop/);
  assert.match(swapOut, /var b int64 = b_loop/);

  // Discarded alias of write-only local (`var ok bool; if ... { ok = true }; tmp := ok; _ = tmp`):
  // MUST keep `_ = ok` so Go does not fail with "declared and not used: ok" (e.g. --dev void poke).
  const voidAliasDecl = makeDecl(
    "Exec_Test_voidPokeLoop",
    [new Tuple("i_loop", Go.TypeInt64.value), new Tuple("n_loop", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoFor("vp_lbl", [
      Go.rawGo("var i int64 = i_loop"),
      new Go.GoMutate("_", new Go.GoVar("i")),
      Go.rawGo("var n int64 = n_loop"),
      new Go.GoMutate("_", new Go.GoVar("n")),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
        [new Go.GoReturn(new Go.GoVar("i"))],
        [],
      ),
      Go.rawGo("var __stPoOk_1 bool"),
      new Go.GoIfElse(
        new Go.GoBinOp("<", new Go.GoVar("i"), new Go.GoInt(10)),
        [new Go.GoMutate("__stPoOk_1", Go.rawGo("true"))],
        [new Go.GoMutate("__stPoOk_1", Go.rawGo("false"))],
      ),
      new Go.GoAssign("__local_1", new Go.GoVar("__stPoOk_1")),
      new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
      new Go.GoMutate("n_loop", new Go.GoVar("n")),
      new Go.GoContinue("vp_lbl"),
    ]),
  );
  const voidAliasOut = printGoDecl(AdtMicroOpts.optimizeDecls("TestMod")([voidAliasDecl])[0]);
  assert.match(voidAliasOut, /var __stPoOk_1 bool/);
  assert.match(voidAliasOut, /_ = __stPoOk_1/);
});

test("Wave G2 soundness: STArrayLoops unwraps inline STArrayInts fallback for int32 provenance and blocks caller hoisting across STArrayEnsureInt64s callees", () => {
  // 1. Nested inline STArrayInts else-branch inside STArrayInt32s peek+poke still proves int32.
  const nestedDecl = makeDecl(
    "Exec_Test_siftLike",
    [new Tuple("i_loop", Go.TypeInt64.value), new Tuple("arr_loop", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoFor("sift_lbl", [
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("var arr gopurs_runtime.Value = arr_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp("<=", new Go.GoVar("i"), new Go.GoInt(0)),
          [new Go.GoReturn(new Go.GoInt(0))],
          [],
        ),
        new Go.GoAssign("__stPkIdx_1", new Go.GoVar("i")),
        new Go.GoAssign("__stPkArr_1", new Go.GoVar("arr")),
        Go.rawGo("var __stPkVal_1 int64"),
        new Go.GoIfElse(
          Go.rawGo(
            "__stPkSl_1 := gopurs_runtime.STArrayInt32s(__stPkArr_1); uint64(__stPkIdx_1) < uint64(len(__stPkSl_1))",
          ),
          [new Go.GoMutate("__stPkVal_1", Go.rawGo("int64(__stPkSl_1[__stPkIdx_1])"))],
          [
            new Go.GoIfElse(
              Go.rawGo(
                "__stPkSl64_1 := gopurs_runtime.STArrayInts(__stPkArr_1); uint64(__stPkIdx_1) < uint64(len(__stPkSl64_1))",
              ),
              [new Go.GoMutate("__stPkVal_1", Go.rawGo("__stPkSl64_1[__stPkIdx_1]"))],
              [
                new Go.GoAssign(
                  "__stPkSlow_1",
                  rtCall("STArrayPeekIntMaybeSlow", [new Go.GoVar("__stPkArr_1"), new Go.GoVar("__stPkIdx_1")]),
                ),
                new Go.GoIfElse(
                  new Go.GoSelector(new Go.GoVar("__stPkSlow_1"), "V1"),
                  [new Go.GoMutate("__stPkVal_1", new Go.GoSelector(new Go.GoVar("__stPkSlow_1"), "V0"))],
                  [new Go.GoMutate("__stPkVal_1", new Go.GoInt(0))],
                ),
              ],
            ),
          ],
        ),
        new Go.GoAssign("__stPoIdx_2", new Go.GoVar("i")),
        new Go.GoAssign("__stPoVal_2", new Go.GoVar("__stPkVal_1")),
        new Go.GoAssign("__stPoArr_2", new Go.GoVar("arr")),
        Go.rawGo("var __stPoOk_2 bool"),
        new Go.GoIfElse(
          Go.rawGo(
            "__stPoSl_2 := gopurs_runtime.STArrayInt32s(__stPoArr_2); uint64(__stPoIdx_2) < uint64(len(__stPoSl_2)) && int64(int32(__stPoVal_2)) == __stPoVal_2",
          ),
          [
            new Go.GoMutate(
              "__stPoSl_2[__stPoIdx_2]",
              new Go.GoCall(new Go.GoVar("int32"), [new Go.GoVar("__stPoVal_2")]),
            ),
            new Go.GoMutate("__stPoOk_2", Go.rawGo("true")),
          ],
          [
            new Go.GoIfElse(
              Go.rawGo(
                "__stPoSl64_2 := gopurs_runtime.STArrayInts(__stPoArr_2); uint64(__stPoIdx_2) < uint64(len(__stPoSl64_2))",
              ),
              [
                new Go.GoMutate("__stPoSl64_2[__stPoIdx_2]", new Go.GoVar("__stPoVal_2")),
                new Go.GoMutate("__stPoOk_2", Go.rawGo("true")),
              ],
              [
                new Go.GoMutate(
                  "__stPoOk_2",
                  rtCall("STArrayPokeIntSlow", [
                    new Go.GoVar("__stPoArr_2"),
                    new Go.GoVar("__stPoIdx_2"),
                    new Go.GoVar("__stPoVal_2"),
                  ]),
                ),
              ],
            ),
          ],
        ),
        new Go.GoMutate("i_loop", rtCall("IntSub", [new Go.GoVar("i"), new Go.GoInt(1)])),
        new Go.GoMutate("arr_loop", new Go.GoVar("arr")),
        new Go.GoContinue("sift_lbl"),
      ]),
    ]),
  );
  const nestedOut = printGoDecl(STArrayLoops.optimizeDecls("TestMod")([nestedDecl])[0]);
  assert.match(nestedOut, /sift_lbl_f0:/);
  assert.match(nestedOut, /sift_lbl_f1:/);
  assert.doesNotMatch(nestedOut, /STArrayEnsureInt64s/);

  // 2. If a callee emits STArrayEnsureInt64s, a caller loop invoking that callee MUST NOT hoist STArrayInt32s across the call.
  const calleeSym = sym("Exec_Test_promotingCallee");
  const promotingCallee = makeDecl(
    "Exec_Test_promotingCallee",
    [
      new Tuple("i_loop", Go.TypeInt64.value),
      new Tuple("d_loop", Go.TypeInt64.value),
      new Tuple("arr_loop", Go.TypeValue.value),
    ],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoFor("p_lbl", [
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("var d int64 = d_loop"),
        Go.rawGo("var arr gopurs_runtime.Value = arr_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp("<=", new Go.GoVar("i"), new Go.GoInt(0)),
          [new Go.GoReturn(new Go.GoInt(0))],
          [],
        ),
        new Go.GoAssign("__stPoIdx_0", new Go.GoVar("i")),
        new Go.GoAssign("__stPoVal_0", rtCall("IntDiv", [new Go.GoVar("i"), new Go.GoVar("d")])),
        new Go.GoAssign("__stPoArr_0", new Go.GoVar("arr")),
        Go.rawGo("var __stPoOk_0 bool"),
        new Go.GoIfElse(
          Go.rawGo(
            "__stPoSl_0 := gopurs_runtime.STArrayInt32s(__stPoArr_0); uint64(__stPoIdx_0) < uint64(len(__stPoSl_0)) && int64(int32(__stPoVal_0)) == __stPoVal_0",
          ),
          [
            new Go.GoMutate(
              "__stPoSl_0[__stPoIdx_0]",
              new Go.GoCall(new Go.GoVar("int32"), [new Go.GoVar("__stPoVal_0")]),
            ),
            new Go.GoMutate("__stPoOk_0", Go.rawGo("true")),
          ],
          [
            new Go.GoMutate(
              "__stPoOk_0",
              rtCall("STArrayPokeIntSlow", [
                new Go.GoVar("__stPoArr_0"),
                new Go.GoVar("__stPoIdx_0"),
                new Go.GoVar("__stPoVal_0"),
              ]),
            ),
          ],
        ),
        new Go.GoMutate("i_loop", rtCall("IntSub", [new Go.GoVar("i"), new Go.GoInt(1)])),
        new Go.GoMutate("d_loop", new Go.GoVar("d")),
        new Go.GoMutate("arr_loop", new Go.GoVar("arr")),
        new Go.GoContinue("p_lbl"),
      ]),
    ]),
  );
  const caller = makeDecl(
    "Exec_Test_outerCaller",
    [new Tuple("k_loop", Go.TypeInt64.value), new Tuple("arr_loop", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoFor("outer_lbl", [
        Go.rawGo("var k int64 = k_loop"),
        Go.rawGo("var arr gopurs_runtime.Value = arr_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp("<=", new Go.GoVar("k"), new Go.GoInt(0)),
          [new Go.GoReturn(new Go.GoInt(0))],
          [],
        ),
        new Go.GoAssign("__stPkIdx_9", new Go.GoVar("k")),
        new Go.GoAssign("__stPkArr_9", new Go.GoVar("arr")),
        Go.rawGo("var __stPkRes_9 struct{V0 int64; V1 bool}"),
        new Go.GoIfElse(
          Go.rawGo(
            "__stPkSl_9 := gopurs_runtime.STArrayInt32s(__stPkArr_9); uint64(__stPkIdx_9) < uint64(len(__stPkSl_9))",
          ),
          [new Go.GoMutate("__stPkRes_9", Go.rawGo("struct{V0 int64; V1 bool}{int64(__stPkSl_9[__stPkIdx_9]), true}"))],
          [
            new Go.GoMutate(
              "__stPkRes_9",
              rtCall("STArrayPeekIntMaybeSlow", [new Go.GoVar("__stPkArr_9"), new Go.GoVar("__stPkIdx_9")]),
            ),
          ],
        ),
        new Go.GoAssign(
          "r",
          new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(calleeSym)), [
            new Go.GoVar("k"),
            new Go.GoInt(-1),
            new Go.GoVar("arr"),
          ]),
        ),
        new Go.GoMutate("k_loop", rtCall("IntSub", [new Go.GoVar("k"), new Go.GoInt(1)])),
        new Go.GoMutate("arr_loop", new Go.GoVar("arr")),
        new Go.GoContinue("outer_lbl"),
      ]),
    ]),
  );
  const [calleeOutDecl, callerOutDecl] = STArrayLoops.optimizeDecls("TestMod")([promotingCallee, caller]);
  assert.match(printGoDecl(calleeOutDecl), /STArrayEnsureInt64s/);
  assert.doesNotMatch(printGoDecl(callerOutDecl), /__st_sl_outer_lbl/);
});
