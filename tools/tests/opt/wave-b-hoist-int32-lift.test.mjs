import assert from "node:assert/strict";
import test from "node:test";
import * as DataMaybe from "../../../output/Data.Maybe/index.js";
import * as DataSet from "../../../output/Data.Set/index.js";
import * as DataTuple from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as EffectRefHoist from "../../../output/Gopurs.Opt.Effects.EffectRefHoist/index.js";
import * as Int32Loops from "../../../output/Gopurs.Opt.Loops.Int32Loops/index.js";
import * as SimdLoops from "../../../output/Gopurs.Opt.Loops.SimdLoops/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";

function rtCall(name, args) {
  return new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name), args);
}

function makeDecl(name, params, result, body) {
  return new Go.GoFunctionDecl({
    name: { owner: "TestMod", name },
    params,
    result,
    body,
  });
}

test("EffectRefHoist hoists Exec loop invariant record-field ref, preserves read snapshot, and guards IntMul", () => {
  const params = [
    new DataTuple.Tuple("i", Go.TypeInt64.value),
    new DataTuple.Tuple("env", Go.TypeValue.value),
    new DataTuple.Tuple("acc", Go.TypeInt64.value),
  ];
  const lParams = [
    new DataTuple.Tuple("i_loop", Go.TypeInt64.value),
    new DataTuple.Tuple("env_loop", Go.TypeValue.value),
    new DataTuple.Tuple("acc_loop", Go.TypeInt64.value),
  ];
  const loopNames = ["i_loop", "env_loop", "acc_loop"];
  const rawBody = [
    new Go.GoIfElse(
      new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoInt(10)),
      [new Go.GoReturn(new Go.GoVar("acc"))],
      [],
    ),
    new Go.GoAssign("ref", new Go.GoSelector(new Go.GoVar("env"), "P_ref")),
    new Go.GoAssign("st", rtCall("AsEffectRef", [new Go.GoVar("ref")])),
    new Go.GoCall(new Go.GoSelector(new Go.GoSelector(new Go.GoVar("st"), "Mu"), "Lock"), []),
    new Go.GoAssign("cur", new Go.GoSelector(new Go.GoVar("st"), "Val")),
    new Go.GoMutate(
      "st.Val",
      rtCall("Int", [rtCall("IntAdd", [new Go.GoSelector(new Go.GoVar("cur"), "IntVal"), new Go.GoVar("acc")])]),
    ),
    new Go.GoCall(new Go.GoSelector(new Go.GoSelector(new Go.GoVar("st"), "Mu"), "Unlock"), []),
    new Go.GoAssign(
      "nextAcc",
      rtCall("IntBitAnd", [
        rtCall("IntMul", [new Go.GoVar("acc"), new Go.GoSelector(new Go.GoVar("env"), "P_mul")]),
        new Go.GoInt(1023),
      ]),
    ),
    new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
    new Go.GoMutate("env_loop", new Go.GoVar("env")),
    new Go.GoMutate("acc_loop", new Go.GoVar("nextAcc")),
    new Go.GoContinue("lp"),
  ];

  const inv = EffectRefHoist.hoistInvariantParams(params)(lParams)(loopNames)(rawBody);
  const hoisted = EffectRefHoist.hoist(params)(loopNames)(inv.preLoop)(inv.loopStmts);
  assert.ok(hoisted instanceof DataMaybe.Just, "expected EffectRefHoist.hoist to succeed");

  const withMul = EffectRefHoist.guardLoopIntMuls(DataSet.empty)(params)(loopNames)(hoisted.value0.preLoop)(
    hoisted.value0.loopStmts,
  );
  const preText = withMul.preLoop.map(printGoExpr).join("\n");
  const loopText = withMul.loopStmts.map(printGoExpr).join("\n");

  assert.match(preText, /__gopurs_hoist_ref_st := gopurs_runtime\.AsEffectRef\(env\.P_ref\)/);
  assert.match(preText, /__gopurs_hoist_ref_st\.Mu\.Lock\(\)/);
  assert.match(preText, /__gopurs_mul32_ok :=/);
  assert.doesNotMatch(preText, /i_loop := i_loop/, "must not redeclare loop param when lpName == origLoopName");
  assert.doesNotMatch(loopText, /AsEffectRef/, "AsEffectRef must be hoisted out of loop");
  assert.match(loopText, /cur := __gopurs_hoist_ref_val/, "must snapshot hoisted ref val into local cur");
  assert.match(loopText, /gopurs_runtime\.IntMulExact32/);
  assert.match(loopText, /__gopurs_hoist_ref_st\.Mu\.Unlock\(\)/);
});

test("EffectRefHoist fails closed when loop contains unknown call", () => {
  const params = [new DataTuple.Tuple("i", Go.TypeInt64.value), new DataTuple.Tuple("r", Go.TypeValue.value)];
  const lParams = [
    new DataTuple.Tuple("i_loop", Go.TypeInt64.value),
    new DataTuple.Tuple("r_loop", Go.TypeValue.value),
  ];
  const loopNames = ["i_loop", "r_loop"];
  const rawBody = [
    new Go.GoAssign("st", rtCall("AsEffectRef", [new Go.GoVar("r")])),
    new Go.GoCall(new Go.GoVar("unknownSideEffect"), [new Go.GoVar("r")]),
    new Go.GoMutate("r_loop", new Go.GoVar("r")),
    new Go.GoContinue("lp"),
  ];
  const inv = EffectRefHoist.hoistInvariantParams(params)(lParams)(loopNames)(rawBody);
  const hoisted = EffectRefHoist.hoist(params)(loopNames)(inv.preLoop)(inv.loopStmts);
  assert.ok(hoisted instanceof DataMaybe.Nothing, "must fail closed on unknown call");
});

test("Int32Loops.collapseDecls collapses nested 32-bit modular arithmetic trees and preserves constant-only trees", () => {
  const nested = rtCall("IntBitAnd", [
    rtCall("IntAdd", [rtCall("IntSub", [new Go.GoVar("x"), new Go.GoInt(3)]), new Go.GoVar("y")]),
    new Go.GoInt(1023),
  ]);
  const constOnly = rtCall("IntAdd", [rtCall("IntAdd", [new Go.GoInt(2147483647), new Go.GoInt(1)]), new Go.GoInt(2)]);
  const single = rtCall("IntAdd", [new Go.GoVar("x"), new Go.GoInt(1)]);

  const decl = makeDecl(
    "f",
    [],
    Go.TypeInt64.value,
    new Go.GoBlock([new Go.GoAssign("a", nested), new Go.GoAssign("b", constOnly), new Go.GoReturn(single)]),
  );
  const [outDecl] = Int32Loops.collapseDecls([decl]);
  const out = printGoExpr(outDecl.value0.body);

  assert.match(out, /a := int64\(\(\(\(int32\(x\)\) - \(int32\(3\)\)\) \+ \(int32\(y\)\)\) & \(int32\(1023\)\)\)/);
  assert.match(out, /b := gopurs_runtime\.IntAdd\(/, "constant-only tree must stay runtime-safe");
  assert.match(out, /return gopurs_runtime\.IntAdd\(x, 1\)/, "non-nested single IntAdd stays unchanged");
});

test("STArrayLoops hoists STArrayInt32s fast loop for int32-proven pokes and fails closed on non-int32 opaque poke", () => {
  const mkLoop = (valExpr) =>
    new Go.GoFor("lp", [
      Go.rawGo("var i int64 = i_loop"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
        [new Go.GoReturn(new Go.GoVar("i"))],
        [],
      ),
      new Go.GoAssign("__stPoIdx_0", new Go.GoVar("i")),
      new Go.GoAssign("__stPkVal_0", Go.rawGo("int64(__stPoSl_0[i])")),
      new Go.GoAssign("__stPoVal_0", valExpr),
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
      new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
      new Go.GoContinue("lp"),
    ]);

  // Positive: IntAdd result is unconditionally int32 -> fast loop strips STArrayPokeIntSlow.
  const goodDecl = makeDecl(
    "good",
    [],
    Go.TypeInt64.value,
    new Go.GoBlock([mkLoop(rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(5)]))]),
  );
  const [goodOut] = STArrayLoops.optimizeDecls("TestMod")([goodDecl]);
  const goodText = printGoExpr(goodOut.value0.body);
  assert.match(goodText, /__st_sl_lp_0 := gopurs_runtime\.STArrayInt32s\(arr\)/);
  assert.match(goodText, /if len\(__st_sl_lp_0\) > 0/);
  assert.match(
    goodText,
    /__st_sl_lp_0 = gopurs_runtime\.STArrayInt32s\(arr\)/,
    "slow loop must reload slice after promotion",
  );

  // Unprovable IntDiv(i, d) (MinInt32 / -1 = +2^31): must NOT write int32(...) into an
  // int32 fast loop, and instead safely promotes to []int64 via STArrayEnsureInt64s
  // guarded by STArrayIntLen(arr) > 0 while keeping slice reload in the slow fallback.
  const badDecl = makeDecl(
    "bad",
    [],
    Go.TypeInt64.value,
    new Go.GoBlock([mkLoop(rtCall("IntDiv", [new Go.GoVar("i"), new Go.GoVar("d")]))]),
  );
  const [badOut] = STArrayLoops.optimizeDecls("TestMod")([badDecl]);
  const badText = printGoExpr(badOut.value0.body);
  assert.doesNotMatch(badText, /if len\(__st_sl_lp_0\) > 0/, "opaque IntDiv poke must not enter int32 fast loop");
  assert.match(badText, /gopurs_runtime\.STArrayIntLen\(arr\) > 0/, "opaque IntDiv poke guards on STArrayIntLen");
  assert.match(badText, /gopurs_runtime\.STArrayEnsureInt64s\(arr\)/, "opaque IntDiv poke promotes to []int64 safely");
  assert.doesNotMatch(badText, /_i64_i64/, "promoted slice read must not double-suffix _i64");
  assert.match(
    badText,
    /__st_sl_lp_0 = gopurs_runtime\.STArrayInt32s\(arr\)/,
    "slow loop must guard against int64 promotion",
  );
});

test("SimdLoops vectorizes STArrayInt32s sum and add-const loops into SumInt32 and AddConstInt32InPlace", () => {
  const sumLoop = new Go.GoFor("sumLp", [
    Go.rawGo("var i int64 = i_loop"),
    Go.rawGo("var acc int64 = acc_loop"),
    new Go.GoIfElse(
      new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
      [new Go.GoReturn(new Go.GoVar("acc"))],
      [],
    ),
    Go.rawGo("var v int64"),
    new Go.GoMutate("v", Go.rawGo("int64(sl[i])")),
    new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
    new Go.GoMutate("acc_loop", rtCall("IntAdd", [new Go.GoVar("acc"), new Go.GoVar("v")])),
    new Go.GoContinue("sumLp"),
  ]);
  const [sumOut] = SimdLoops.optimizeDecls("TestMod")([
    makeDecl("sum32", [], Go.TypeInt64.value, new Go.GoBlock([sumLoop])),
  ]);
  assert.match(printGoExpr(sumOut.value0.body), /gopurs_runtime\.SumInt32\(sl\[i_loop : n\]\)/);

  const addLoop = new Go.GoFor("addLp", [
    Go.rawGo("var i int64 = i_loop"),
    new Go.GoIfElse(new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")), [new Go.GoReturn(new Go.GoInt(0))], []),
    Go.rawGo("var v int64"),
    new Go.GoMutate("v", Go.rawGo("int64(sl[i])")),
    new Go.GoAssign("nv", rtCall("IntAdd", [new Go.GoVar("v"), new Go.GoVar("delta")])),
    new Go.GoMutate("sl[i]", new Go.GoCall(new Go.GoVar("int32"), [new Go.GoVar("nv")])),
    new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
    new Go.GoContinue("addLp"),
  ]);
  const [addOut] = SimdLoops.optimizeDecls("TestMod")([
    makeDecl("add32", [], Go.TypeInt64.value, new Go.GoBlock([addLoop])),
  ]);
  assert.match(
    printGoExpr(addOut.value0.body),
    /gopurs_runtime\.AddConstInt32InPlace\(sl\[i_loop : n\], int32\(delta\)\)/,
  );
});
