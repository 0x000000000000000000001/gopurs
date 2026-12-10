import test from "node:test";
import assert from "node:assert/strict";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as Printer from "../../../output/Gopurs.Ast.Printer/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
import * as AllInt32Hoist from "../../../output/Gopurs.Opt.Linear.STArrayLoops.AllInt32Hoist/index.js";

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

function rtCall(name, args) {
  return new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name), args);
}

function symCall(name, args) {
  return new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(GoSymbol.generated("TestMod")(name))), args);
}

function makeIntPoke(suffix, arrVar, idxExpr, valExpr) {
  const idxV = `__stPoIdx_${suffix}`;
  const valV = `__stPoVal_${suffix}`;
  const arrV = `__stPoArr_${suffix}`;
  const slV = `__stPoSl_${suffix}`;
  const sl64V = `__stPoSl64_${suffix}`;
  const okV = `__stPoOk_${suffix}`;
  return [
    new Go.GoAssign(idxV, idxExpr),
    new Go.GoAssign(valV, valExpr),
    new Go.GoAssign(arrV, new Go.GoVar(arrVar)),
    Go.rawGo(`var ${okV} bool`),
    new Go.GoIfElse(
      Go.rawGo(
        `${slV} := gopurs_runtime.STArrayInt32s(${arrV}); uint64(${idxV}) < uint64(len(${slV})) && int64(int32(${valV})) == ${valV}`,
      ),
      [
        new Go.GoMutate(`${slV}[${idxV}]`, new Go.GoCall(new Go.GoVar("int32"), [new Go.GoVar(valV)])),
        new Go.GoMutate(okV, Go.rawGo("true")),
      ],
      [
        new Go.GoIfElse(
          Go.rawGo(`${sl64V} := gopurs_runtime.STArrayInts(${arrV}); uint64(${idxV}) < uint64(len(${sl64V}))`),
          [new Go.GoMutate(`${sl64V}[${idxV}]`, new Go.GoVar(valV)), new Go.GoMutate(okV, Go.rawGo("true"))],
          [
            new Go.GoMutate(
              okV,
              rtCall("STArrayPokeIntSlow", [new Go.GoVar(arrV), new Go.GoVar(idxV), new Go.GoVar(valV)]),
            ),
          ],
        ),
      ],
    ),
  ];
}

function makeIntPeekDefault(suffix, arrVar, idxExpr, defExpr) {
  const idxV = `__stPkIdx_${suffix}`;
  const arrV = `__stPkArr_${suffix}`;
  const slV = `__stPkSl_${suffix}`;
  const sl64V = `__stPkSl64_${suffix}`;
  const valV = `__stPkVal_${suffix}`;
  const slowV = `__stPkSlow_${suffix}`;
  return {
    valV,
    stmts: [
      new Go.GoAssign(idxV, idxExpr),
      new Go.GoAssign(arrV, new Go.GoVar(arrVar)),
      Go.rawGo(`var ${valV} int64`),
      new Go.GoIfElse(
        Go.rawGo(`${slV} := gopurs_runtime.STArrayInt32s(${arrV}); uint64(${idxV}) < uint64(len(${slV}))`),
        [new Go.GoMutate(valV, Go.rawGo(`int64(${slV}[${idxV}])`))],
        [
          new Go.GoIfElse(
            Go.rawGo(`${sl64V} := gopurs_runtime.STArrayInts(${arrV}); uint64(${idxV}) < uint64(len(${sl64V}))`),
            [new Go.GoMutate(valV, Go.rawGo(`${sl64V}[${idxV}]`))],
            [
              new Go.GoAssign(slowV, rtCall("STArrayPeekIntMaybeSlow", [new Go.GoVar(arrV), new Go.GoVar(idxV)])),
              new Go.GoIfElse(
                new Go.GoSelector(new Go.GoVar(slowV), "V1"),
                [new Go.GoMutate(valV, new Go.GoSelector(new Go.GoVar(slowV), "V0"))],
                [new Go.GoMutate(valV, defExpr)],
              ),
            ],
          ),
        ],
      ),
    ],
  };
}

function makeBoolPoke(suffix, arrVar, idxExpr, valExpr) {
  const idxV = `__stPoIdx_${suffix}`;
  const valV = `__stPoVal_${suffix}`;
  const arrV = `__stPoArr_${suffix}`;
  const slV = `__stPoSl_${suffix}`;
  const okV = `__stPoOk_${suffix}`;
  return [
    new Go.GoAssign(idxV, idxExpr),
    new Go.GoAssign(valV, valExpr),
    new Go.GoAssign(arrV, new Go.GoVar(arrVar)),
    Go.rawGo(`var ${okV} bool`),
    new Go.GoIfElse(
      Go.rawGo(`${slV} := gopurs_runtime.STArrayBools(${arrV}); uint64(${idxV}) < uint64(len(${slV}))`),
      [new Go.GoMutate(`${slV}[${idxV}]`, new Go.GoVar(valV)), new Go.GoMutate(okV, Go.rawGo("true"))],
      [
        new Go.GoMutate(
          okV,
          rtCall("STArrayPokeBoolSlow", [new Go.GoVar(arrV), new Go.GoVar(idxV), new Go.GoVar(valV)]),
        ),
      ],
    ),
  ];
}

function makeGuardedMul(lhs, rhs, shift = 50) {
  return new Go.GoCall(
    new Go.GoFuncBlock(
      [new Tuple("guardedLeft", Go.TypeInt64.value), new Tuple("guardedRight", Go.TypeInt64.value)],
      [
        new Go.GoIfElse(
          new Go.GoBinOp(
            "<=",
            new Go.GoCall(new Go.GoVar("uint64"), [
              new Go.GoBinOp(
                "+",
                new Go.GoVar("guardedLeft"),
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
        new Go.GoReturn(rtCall("IntMulSlow", [new Go.GoVar("guardedLeft"), new Go.GoVar("guardedRight")])),
      ],
      Go.TypeInt64.value,
    ),
    [lhs, rhs],
  );
}

test("Wave J1: closed int32 STArray specializes to []int32 across cyclic local-lifted workers and eliminates guardedMul", () => {
  const peek1 = makeIntPeekDefault(
    "1",
    "arr_1",
    makeGuardedMul(new Go.GoVar("acc_0"), new Go.GoInt(8)),
    new Go.GoInt(0),
  );
  const worker = makeDecl(
    "Exec_TestMod___gopurs_localrec_1",
    [new Tuple("acc_0_loop", Go.TypeInt64.value), new Tuple("arr_1_loop", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoFor("loop1", [
      new Go.GoMutate("var acc_0 int64", new Go.GoVar("acc_0_loop")),
      Go.rawGo("var arr_1 gopurs_runtime.Value = arr_1_loop"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("acc_0"), new Go.GoInt(10)),
        [new Go.GoReturn(new Go.GoVar("acc_0"))],
        [],
      ),
      ...peek1.stmts,
      ...makeIntPoke(
        "2",
        "arr_1",
        new Go.GoVar("acc_0"),
        rtCall("IntAdd", [new Go.GoVar(peek1.valV), new Go.GoInt(1)]),
      ),
      new Go.GoMutate("acc_0_loop", rtCall("IntAdd", [new Go.GoVar("acc_0"), new Go.GoInt(1)])),
      new Go.GoMutate("arr_1_loop", new Go.GoVar("arr_1")),
      new Go.GoContinue("loop1"),
    ]),
  );

  const caller = makeDecl(
    "Call_TestMod_run",
    [new Tuple("n", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign(
        "buf",
        rtCall("STArrayReplicateInt", [new Go.GoVar("n"), new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(-1)])]),
      ),
      new Go.GoReturn(
        symCall("Exec_TestMod___gopurs_localrec_1", [
          new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)]),
          new Go.GoVar("buf"),
        ]),
      ),
    ]),
  );

  const out = printDecls(STArrayLoops.optimizeDecls("TestMod")([worker, caller]));
  assert.match(out, /MakeSliceInt32/);
  assert.match(out, /arr_1_loop \[\]int32/);
  assert.doesNotMatch(out, /STArrayInt32s/);
  assert.doesNotMatch(out, /STArrayPokeIntSlow/);
  assert.doesNotMatch(out, /IntMulSlow/);
});

test("Wave J1 negative: 64-bit arbitrary int64 poke downgrades STArrayReplicateInt cleanly to []int64", () => {
  const worker = makeDecl(
    "Exec_TestMod___gopurs_local_1",
    [new Tuple("bigVal", Go.TypeInt64.value), new Tuple("arr", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      ...makeIntPoke("1", "arr", new Go.GoInt(0), new Go.GoVar("bigVal")),
      ...makeIntPeekDefault("2", "arr", new Go.GoInt(0), new Go.GoInt(0)).stmts,
      new Go.GoReturn(new Go.GoVar("__stPkVal_2")),
    ]),
  );

  const caller = makeDecl(
    "Call_TestMod_bigPoke",
    [new Tuple("bigVal", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("buf", rtCall("STArrayReplicateInt", [new Go.GoInt(8), new Go.GoInt(0)])),
      new Go.GoReturn(symCall("Exec_TestMod___gopurs_local_1", [new Go.GoVar("bigVal"), new Go.GoVar("buf")])),
    ]),
  );

  const out = printDecls(STArrayLoops.optimizeDecls("TestMod")([worker, caller]));
  assert.match(out, /MakeSliceInt64/);
  assert.match(out, /arr \[\]int64/);
  assert.doesNotMatch(out, /MakeSliceInt32/);
  assert.doesNotMatch(out, /STArrayPokeIntSlow/);
});

test("Wave J1 negative: escaping or resized STArray fails closed and stays r.Value", () => {
  const escaping = makeDecl(
    "Call_TestMod_escape",
    [new Tuple("n", Go.TypeInt64.value)],
    Go.TypeValue.value,
    new Go.GoBlock([
      new Go.GoAssign("buf", rtCall("STArrayReplicateBool", [new Go.GoVar("n"), Go.rawGo("false")])),
      ...makeBoolPoke("1", "buf", new Go.GoInt(0), Go.rawGo("true")),
      new Go.GoReturn(new Go.GoVar("buf")),
    ]),
  );

  const resized = makeDecl(
    "Call_TestMod_resized",
    [new Tuple("n", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("buf", rtCall("STArrayReplicateInt", [new Go.GoVar("n"), new Go.GoInt(0)])),
      new Go.GoAssign("_p", rtCall("STArrayPushInt", [new Go.GoVar("buf"), new Go.GoInt(42)])),
      new Go.GoReturn(rtCall("STArrayLength", [new Go.GoVar("buf")])),
    ]),
  );

  const out = printDecls(STArrayLoops.optimizeDecls("TestMod")([escaping, resized]));
  assert.match(out, /STArrayReplicateBool/);
  assert.match(out, /STArrayReplicateInt/);
  assert.doesNotMatch(out, /MakeSliceBool/);
  assert.doesNotMatch(out, /MakeSliceInt32/);
  assert.doesNotMatch(out, /MakeSliceInt64/);
});

test("Wave J1 soundness: ping-pong buffer swap unifies ThawInts ([]int64) and ReplicateInt ([]int32) to []int64", () => {
  const swapLoop = makeDecl(
    "Exec_TestMod___gopurs_localrec_swap",
    [
      new Tuple("i_loop", Go.TypeInt64.value),
      new Tuple("prev_loop", Go.TypeValue.value),
      new Tuple("curr_loop", Go.TypeValue.value),
    ],
    Go.TypeInt64.value,
    new Go.GoFor("sw", [
      new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
      Go.rawGo("var prev gopurs_runtime.Value = prev_loop"),
      Go.rawGo("var curr gopurs_runtime.Value = curr_loop"),
      new Go.GoIfElse(new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoInt(4)), [new Go.GoReturn(new Go.GoInt(0))], []),
      ...makeIntPoke("1", "curr", new Go.GoInt(0), new Go.GoVar("i")),
      new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
      new Go.GoMutate("prev_loop", new Go.GoVar("curr")),
      new Go.GoMutate("curr_loop", new Go.GoVar("prev")),
      new Go.GoContinue("sw"),
    ]),
  );

  const caller = makeDecl(
    "Call_TestMod_dp",
    [new Tuple("seed", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("prev", rtCall("STArrayThawInts", [new Go.GoVar("seed")])),
      new Go.GoAssign("curr", rtCall("STArrayReplicateInt", [new Go.GoInt(8), new Go.GoInt(0)])),
      new Go.GoReturn(
        symCall("Exec_TestMod___gopurs_localrec_swap", [new Go.GoInt(0), new Go.GoVar("prev"), new Go.GoVar("curr")]),
      ),
    ]),
  );

  const out = printDecls(STArrayLoops.optimizeDecls("TestMod")([swapLoop, caller]));
  assert.match(out, /CloneSliceInt64/);
  assert.match(out, /MakeSliceInt64/);
  assert.match(out, /prev_loop \[\]int64, curr_loop \[\]int64/);
  assert.doesNotMatch(out, /MakeSliceInt32/);
});

test("Wave J1 Case B: non-resizing read phase after STArrayPush wraps with slice clone and preserves exported ABI", () => {
  const reader = makeDecl(
    "Exec_TestMod_readSum",
    [new Tuple("i_loop", Go.TypeInt64.value), new Tuple("arr_loop", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      ...makeIntPeekDefault("1", "arr_loop", new Go.GoVar("i_loop"), new Go.GoInt(0)).stmts,
      new Go.GoReturn(new Go.GoVar("__stPkVal_1")),
    ]),
  );

  const driver = makeDecl(
    "Call_TestMod_twoPhase",
    [],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("buf", rtCall("STArrayNew", [])),
      new Go.GoAssign("_p", rtCall("STArrayPushInt", [new Go.GoVar("buf"), new Go.GoInt(7)])),
      new Go.GoReturn(symCall("Exec_TestMod_readSum", [new Go.GoInt(0), new Go.GoVar("buf")])),
    ]),
  );

  const out = printDecls(STArrayLoops.optimizeDecls("TestMod")([reader, driver]));
  // Exported ABI preserved
  assert.match(out, /func Exec_TestMod_readSum\(i_loop int64, arr_loop gopurs_runtime\.Value\) int64/);
  // Case B clone emitted and guarded by len(__st_cs_...) > 0
  assert.match(out, /func Exec_TestMod_readSum__gopurs_sl_p1i32\(i_loop int64, arr_loop \[\]int32\) int64/);
  assert.match(out, /if len\(__st_cs_0_0\) > 0/);
});

test("Wave J2: AllInt32Hoist hoists AllInt32 to outer caller and preserves fallback when slice has int64 past prefix", () => {
  const inner = makeDecl(
    "Exec_TestMod___gopurs_localrec_inner",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value)), new Tuple("k", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoIfElse(
        Go.rawGo("gopurs_runtime.AllInt32(xs[:k])"),
        [new Go.GoReturn(new Go.GoInt(1))],
        [new Go.GoReturn(new Go.GoInt(0))],
      ),
    ]),
  );

  const outerLoop = makeDecl(
    "Exec_TestMod___gopurs_localrec_outer",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value)), new Tuple("n_loop", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoFor("lp", [
      new Go.GoIfElse(
        new Go.GoBinOp("<=", new Go.GoVar("n_loop"), new Go.GoInt(0)),
        [new Go.GoReturn(new Go.GoInt(0))],
        [],
      ),
      new Go.GoAssign(
        "r",
        symCall("Exec_TestMod___gopurs_localrec_inner", [new Go.GoVar("xs"), new Go.GoVar("n_loop")]),
      ),
      new Go.GoMutate("n_loop", rtCall("IntSub", [new Go.GoVar("n_loop"), new Go.GoInt(1)])),
      new Go.GoContinue("lp"),
    ]),
  );

  const entry = makeDecl(
    "Call_TestMod_entry",
    [new Tuple("dims", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    new Go.GoReturn(symCall("Exec_TestMod___gopurs_localrec_outer", [new Go.GoVar("dims"), new Go.GoInt(10)])),
  );

  const out = printDecls(AllInt32Hoist.optimizeDecls("TestMod")([inner, outerLoop, entry]));
  assert.match(out, /__st_all32 bool/);
  assert.match(out, /\(__st_all32 \|\| gopurs_runtime\.AllInt32\(xs\[:k\]\)\)/);
  assert.match(out, /Exec_TestMod___gopurs_localrec_outer\(dims, 10, gopurs_runtime\.AllInt32\(dims\)\)/);
});

test("Wave J2 negative: AllInt32Hoist fails closed if slice param is mutated", () => {
  const mutInner = makeDecl(
    "Exec_TestMod___gopurs_localrec_mut",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value)), new Tuple("k", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoMutate("xs[0]", new Go.GoInt(99)),
      new Go.GoIfElse(
        Go.rawGo("gopurs_runtime.AllInt32(xs[:k])"),
        [new Go.GoReturn(new Go.GoInt(1))],
        [new Go.GoReturn(new Go.GoInt(0))],
      ),
    ]),
  );

  const outerLoop = makeDecl(
    "Exec_TestMod___gopurs_localrec_outer",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value)), new Tuple("n_loop", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoFor("lp", [
      new Go.GoAssign("r", symCall("Exec_TestMod___gopurs_localrec_mut", [new Go.GoVar("xs"), new Go.GoVar("n_loop")])),
      new Go.GoReturn(new Go.GoVar("r")),
    ]),
  );

  const out = printDecls(AllInt32Hoist.optimizeDecls("TestMod")([mutInner, outerLoop]));
  assert.doesNotMatch(out, /__st_all32/);
});
