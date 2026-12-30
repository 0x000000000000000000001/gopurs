import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as Printer from "../../../output/Gopurs.Ast.Printer/index.js";
import * as LinearRecordState from "../../../output/Gopurs.Opt.Linear.LinearRecordState/index.js";
import * as AdtMicroOpts from "../../../output/Gopurs.Opt.Calls.AdtMicroOpts/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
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

const recFields = [
  new Tuple("a", Go.TypeInt64.value),
  new Tuple("b", Go.TypeInt64.value),
  new Tuple("c", Go.TypeInt64.value),
  new Tuple("d", Go.TypeInt64.value),
];
const recTy = new Go.TypeRecord(recFields);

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

// ---------------------------------------------------------------------------
// LinearRecordState tail-recursive GoFor record-state promotion
// ---------------------------------------------------------------------------

test("LinearRecordState promotes tail-recursive GoFor record-state loops and runs identically in Go", () => {
  const recStr = Go.goTypeToStr(recTy);
  const worker = makeDecl(
    "Call_TestMod_matchLoop",
    [new Tuple("n_loop", Go.TypeInt64.value), new Tuple("st_loop", recTy)],
    recTy,
    new Go.GoBlock([
      new Go.GoFor("match_lbl", [
        Go.rawGo("if false { continue match_lbl }"),
        Go.rawGo("var n int64 = n_loop"),
        Go.rawGo(`var st ${recStr} = st_loop`),
        new Go.GoIfElse(
          new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)),
          [new Go.GoReturn(new Go.GoVar("st"))],
          [],
        ),
        new Go.GoMutate("n_loop", new Go.GoBinOp("-", new Go.GoVar("n"), new Go.GoInt(1))),
        new Go.GoMutate(
          "st_loop",
          new Go.GoRecordUpdateNative(recTy, new Go.GoVar("st"), [
            new Tuple("a", new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("st"), "a"), new Go.GoVar("n"))),
            new Tuple("b", new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("st"), "b"), new Go.GoInt(1))),
          ]),
        ),
        Go.rawGo("continue match_lbl"),
      ]),
    ]),
  );

  const driver = makeDecl(
    "Call_TestMod_driver",
    [new Tuple("iters", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("acc", Go.rawGo(`${recStr}{P_a: 1, P_b: 2, P_c: 3, P_d: 4}`)),
      new Go.GoAssign("i", Go.rawGo("int64(0)")),
      new Go.GoFor("drv_lbl", [
        Go.rawGo("if false { continue drv_lbl }"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("iters")),
          [
            new Go.GoReturn(
              new Go.GoBinOp(
                "+",
                new Go.GoRecordFieldAccess(new Go.GoVar("acc"), "a"),
                new Go.GoRecordFieldAccess(new Go.GoVar("acc"), "b"),
              ),
            ),
          ],
          [],
        ),
        new Go.GoMutate("acc", symCall("Call_TestMod_matchLoop", [new Go.GoInt(5), new Go.GoVar("acc")])),
        new Go.GoMutate("i", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        Go.rawGo("continue drv_lbl"),
      ]),
    ]),
  );

  const out = LinearRecordState.optimizeDecls("TestMod")([worker, driver]);
  const code = printDecls(out);
  assert.match(
    code,
    /Call_TestMod_matchLoop___gopurs_mut\(/,
    "tail-recursive GoFor helper must get ___gopurs_mut companion",
  );
  assert.match(code, /st_loop\.P_a =/, "mutated field must update pointer in place");
  assert.doesNotMatch(
    code.split("Call_TestMod_matchLoop___gopurs_mut")[1] || "",
    /st_loop =/,
    "___gopurs_mut loop must not reassign full record struct",
  );

  // Compile & execute generated Go to verify exact numeric semantics.
  const tmp = mkdtempSync(join(tmpdir(), "gopurs-record-state-gofor-"));
  try {
    mkdirSync(join(tmp, "gopurs_runtime"), { recursive: true });
    writeFileSync(join(tmp, "go.mod"), "module recordstatetest\n\ngo 1.24\n");
    writeFileSync(join(tmp, "gopurs_runtime", "runtime.go"), runtimeGoCode);
    const goSrc = [
      "package main",
      'import ("fmt"; gopurs_runtime "recordstatetest/gopurs_runtime")',
      "var _ = gopurs_runtime.OrdMapEmptyVal",
      code,
      "func main() { fmt.Println(Call_TestMod_driver(10)) }",
    ].join("\n\n");
    writeFileSync(join(tmp, "main.go"), goSrc);
    const run = spawnSync("go", ["run", "."], { cwd: tmp, encoding: "utf8" });
    assert.equal(run.status, 0, `go run failed: ${run.stderr}`);
    // Initial a=1, b=2; each of 10 iterations adds (5+4+3+2+1)=15 to a and 5 to b => a=151, b=52 => sum=203.
    assert.equal(run.stdout.trim(), "203");
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
});

test("Post-mutation read of loop alias blocks LinearRecordState GoFor promotion", () => {
  const recStr = Go.goTypeToStr(recTy);
  const badWorker = makeDecl(
    "Call_TestMod_badLoop",
    [new Tuple("n_loop", Go.TypeInt64.value), new Tuple("st_loop", recTy)],
    recTy,
    new Go.GoBlock([
      new Go.GoFor("bad_lbl", [
        Go.rawGo("if false { continue bad_lbl }"),
        Go.rawGo("var n int64 = n_loop"),
        Go.rawGo(`var st ${recStr} = st_loop`),
        new Go.GoIfElse(
          new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)),
          [new Go.GoReturn(new Go.GoVar("st"))],
          [],
        ),
        new Go.GoMutate(
          "st_loop",
          new Go.GoRecordUpdateNative(recTy, new Go.GoVar("st"), [
            new Tuple("a", new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("st"), "a"), new Go.GoInt(1))),
          ]),
        ),
        // Reading pre-mutation alias `st.P_a` AFTER mutating `st_loop` is unsafe under in-place mutation!
        new Go.GoMutate(
          "n_loop",
          new Go.GoBinOp("-", new Go.GoVar("n"), new Go.GoRecordFieldAccess(new Go.GoVar("st"), "a")),
        ),
        Go.rawGo("continue bad_lbl"),
      ]),
    ]),
  );
  const driver = makeDecl(
    "Call_TestMod_badDriver",
    [new Tuple("iters", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("acc", Go.rawGo(`${recStr}{P_a: 1, P_b: 2, P_c: 3, P_d: 4}`)),
      new Go.GoFor("drv", [
        new Go.GoMutate("acc", symCall("Call_TestMod_badLoop", [new Go.GoVar("iters"), new Go.GoVar("acc")])),
        new Go.GoReturn(new Go.GoRecordFieldAccess(new Go.GoVar("acc"), "a")),
      ]),
    ]),
  );

  const out = LinearRecordState.optimizeDecls("TestMod")([badWorker, driver]);
  const code = printDecls(out);
  assert.doesNotMatch(code, /Call_TestMod_badLoop___gopurs_mut/, "post-mutation read of alias must fail closed");
});

// ---------------------------------------------------------------------------
// AdtMicroOpts tryCollapseBranchAt (Array.index + STArray.peek)
// ---------------------------------------------------------------------------

test("AdtMicroOpts collapses flat-Maybe branches on Array.index and STArray.peek", () => {
  const fnArr = makeDecl(
    "Call_TestMod_arrBranch",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value)), new Tuple("i", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("arrArg", new Go.GoVar("xs")),
      new Go.GoAssign("idxArg", new Go.GoVar("i")),
      new Go.GoAssign(
        "res",
        new Go.GoStructValue(
          "Data.Maybe.Maybe",
          [Go.TypeInt64.value, Go.TypeBool.value],
          [new Go.GoInt(0), Go.rawGo("false")],
        ),
      ),
      new Go.GoIfElse(
        new Go.GoBinOp(
          "<",
          new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar("idxArg")]),
          new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("arrArg")])]),
        ),
        [
          new Go.GoMutate(
            "res",
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [Go.TypeInt64.value, Go.TypeBool.value],
              [new Go.GoIndex(new Go.GoVar("arrArg"), new Go.GoVar("idxArg")), Go.rawGo("true")],
            ),
          ),
        ],
        [],
      ),
      new Go.GoAssign("mb", new Go.GoVar("res")),
      new Go.GoIfElse(
        new Go.GoPrefixOp("!", new Go.GoSelector(new Go.GoVar("mb"), "V1")),
        [new Go.GoReturn(new Go.GoInt(-1))],
        [new Go.GoReturn(new Go.GoBinOp("+", new Go.GoSelector(new Go.GoVar("mb"), "V0"), new Go.GoInt(7)))],
      ),
    ]),
  );

  const fnSt = makeDecl(
    "Call_TestMod_stBranch",
    [new Tuple("sl", new Go.TypeNativeArray(Go.TypeInt64.value)), new Tuple("i", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      Go.rawGo("var __stPkRes_1 struct{V0 int64; V1 bool}"),
      new Go.GoIfElse(
        Go.rawGo("uint64(i) < uint64(len(sl))"),
        [new Go.GoMutate("__stPkRes_1", Go.rawGo("struct{V0 int64; V1 bool}{sl[i], true}"))],
        [],
      ),
      new Go.GoIfElse(
        new Go.GoSelector(new Go.GoVar("__stPkRes_1"), "V1"),
        [new Go.GoReturn(new Go.GoSelector(new Go.GoVar("__stPkRes_1"), "V0"))],
        [new Go.GoReturn(new Go.GoInt(-9))],
      ),
    ]),
  );

  const out = AdtMicroOpts.optimizeDecls("TestMod")([fnArr, fnSt]);
  const code = printDecls(out);
  assert.doesNotMatch(
    code,
    /struct\{V0 int64; V1 bool\}/,
    "both Array.index and STArray.peek flat Maybe structs must be eliminated",
  );
  assert.match(
    code,
    /(?:mb__v := \(arrArg\)\[idxArg\]|return \(\(arrArg\)\[idxArg\]\) \+ \(7\))/,
    "Array.index just branch must read element directly without Maybe struct",
  );
  assert.match(
    code,
    /(?:__stPkRes_1__v := sl\[i\]|return sl\[i\])/,
    "STArray.peek just branch must read slice element directly without Maybe struct",
  );
});

test("AdtMicroOpts skips collapse when Maybe struct is used after branch or escapes whole", () => {
  const fnPostUse = makeDecl(
    "Call_TestMod_postUse",
    [new Tuple("sl", new Go.TypeNativeArray(Go.TypeInt64.value)), new Tuple("i", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      Go.rawGo("var __stPkRes_2 struct{V0 int64; V1 bool}"),
      new Go.GoIfElse(
        Go.rawGo("uint64(i) < uint64(len(sl))"),
        [new Go.GoMutate("__stPkRes_2", Go.rawGo("struct{V0 int64; V1 bool}{sl[i], true}"))],
        [],
      ),
      new Go.GoAssign("x", new Go.GoInt(0)),
      new Go.GoIfElse(
        new Go.GoSelector(new Go.GoVar("__stPkRes_2"), "V1"),
        [new Go.GoMutate("x", new Go.GoSelector(new Go.GoVar("__stPkRes_2"), "V0"))],
        [new Go.GoMutate("x", new Go.GoInt(-1))],
      ),
      // Post-branch reference to __stPkRes_2 must prevent collapsing the struct!
      new Go.GoIfElse(
        new Go.GoSelector(new Go.GoVar("__stPkRes_2"), "V1"),
        [new Go.GoReturn(new Go.GoBinOp("+", new Go.GoVar("x"), new Go.GoInt(1)))],
        [new Go.GoReturn(new Go.GoVar("x"))],
      ),
    ]),
  );

  const out = AdtMicroOpts.optimizeDecls("TestMod")([fnPostUse]);
  const code = printDecls(out);
  assert.match(code, /var __stPkRes_2 struct\{V0 int64; V1 bool\}/, "post-branch use must fail closed");
});

// ---------------------------------------------------------------------------
// SliceParams STArrayUnsafeFreeze + GoCachedValue + sameFacDup
// ---------------------------------------------------------------------------

test("SliceParams specializes GoCachedValue dual-closure factories and STArrayUnsafeFreeze to []int64 + IntArray", () => {
  const peek = makeIntPeekDefault("1", "arr_p", new Go.GoVar("i"), new Go.GoInt(0));
  const poke = makeIntPoke(
    "2",
    "arr_p",
    new Go.GoVar("i"),
    new Go.GoBinOp("+", new Go.GoVar(peek.valV), new Go.GoInt(1)),
  );

  const localHelper = makeDecl(
    "Exec_TestMod___gopurs_localrec_1",
    [new Tuple("i", Go.TypeInt64.value), new Tuple("arr_p", Go.TypeValue.value)],
    Go.TypeValue.value,
    new Go.GoBlock([...peek.stmts, ...poke, new Go.GoReturn(rtCall("Unit", []))]),
  );

  const makeClosureBody = () => [
    new Go.GoAssign("arr_buf", rtCall("STArrayReplicateInt", [new Go.GoInt(256), new Go.GoInt(0)])),
    new Go.GoAssign("u", symCall("Exec_TestMod___gopurs_localrec_1", [new Go.GoInt(3), new Go.GoVar("arr_buf")])),
    Go.rawGo("_ = u"),
    new Go.GoReturn(rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr_buf")])),
  ];

  const cachedPrep = new Go.GoCachedValue({
    identifier: GoSymbol.generated("TestMod")("TestMod_prepare"),
    goType: Go.TypeValue.value,
    expression: rtCall("WithFunctionData", [
      new Go.GoFuncBlock([new Tuple("_", Go.TypeValue.value)], makeClosureBody(), Go.TypeValue.value),
      new Go.GoFuncBlock([], makeClosureBody(), Go.TypeValue.value),
    ]),
  });

  const out = STArrayLoops.optimizeDecls("TestMod")([localHelper, cachedPrep]);
  const code = printDecls(out);
  assert.match(code, /MakeSliceInt64\(256, 0\)/, "frozen int array must downgrade ElemInt32 -> ElemInt64");
  assert.match(
    code,
    /gopurs_runtime\.Int64Array\(arr_buf\)/,
    "STArrayUnsafeFreeze must rewrite to zero-copy Int64Array",
  );
  assert.match(
    code,
    /func Exec_TestMod___gopurs_localrec_1\(i int64, arr_p \[\]int64\)/,
    "helper must specialize in-place to []int64",
  );
  assert.doesNotMatch(
    code,
    /STArrayReplicateInt|STArrayUnsafeFreeze/,
    "original boxed STArray factory/freeze must be gone",
  );
});

test("Differing duplicate factory bindings or resizing STArrayPush block SliceParams", () => {
  const localHelper = makeDecl(
    "Exec_TestMod___gopurs_localrec_2",
    [new Tuple("arr_p", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([new Go.GoReturn(rtCall("STArrayLength", [new Go.GoVar("arr_p")]))]),
  );

  // Case 1: Two sibling closures bind the same local name to DIFFERENT factory expressions.
  const mismatchCached = new Go.GoCachedValue({
    identifier: GoSymbol.generated("TestMod")("TestMod_mismatch"),
    goType: Go.TypeValue.value,
    expression: rtCall("WithFunctionData", [
      new Go.GoFuncBlock(
        [],
        [
          new Go.GoAssign("arr_buf", rtCall("STArrayReplicateInt", [new Go.GoInt(256), new Go.GoInt(0)])),
          new Go.GoReturn(rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr_buf")])),
        ],
        Go.TypeValue.value,
      ),
      new Go.GoFuncBlock(
        [],
        [
          new Go.GoAssign("arr_buf", rtCall("STArrayReplicateInt", [new Go.GoInt(128), new Go.GoInt(1)])),
          new Go.GoReturn(rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr_buf")])),
        ],
        Go.TypeValue.value,
      ),
    ]),
  });

  // Case 2: Frozen local array also calls STArrayPush (resizing).
  const resizeCached = new Go.GoCachedValue({
    identifier: GoSymbol.generated("TestMod")("TestMod_resize"),
    goType: Go.TypeValue.value,
    expression: new Go.GoFuncBlock(
      [],
      [
        new Go.GoAssign("arr_r", rtCall("STArrayReplicateInt", [new Go.GoInt(16), new Go.GoInt(0)])),
        new Go.GoAssign("u", rtCall("STArrayPush", [new Go.GoVar("arr_r"), rtCall("Int", [new Go.GoInt(9)])])),
        Go.rawGo("_ = u"),
        new Go.GoAssign("n", symCall("Exec_TestMod___gopurs_localrec_2", [new Go.GoVar("arr_r")])),
        Go.rawGo("_ = n"),
        new Go.GoReturn(rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr_r")])),
      ],
      Go.TypeValue.value,
    ),
  });

  const out = STArrayLoops.optimizeDecls("TestMod")([localHelper, mismatchCached, resizeCached]);
  const code = printDecls(out);
  assert.doesNotMatch(
    code,
    /MakeSliceInt64|MakeSliceInt32/,
    "mismatched duplicate factories and resizing STArrayPush must fail closed",
  );
  assert.match(code, /STArrayReplicateInt/, "original STArrayReplicateInt must remain untouched");
});
