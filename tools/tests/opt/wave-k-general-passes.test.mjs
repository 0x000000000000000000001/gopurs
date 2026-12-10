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
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
import * as AllInt32Hoist from "../../../output/Gopurs.Opt.Linear.STArrayLoops.AllInt32Hoist/index.js";
import * as ShortStrHoist from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned.ShortStrHoist/index.js";
import * as Int32Loops from "../../../output/Gopurs.Opt.Loops.Int32Loops/index.js";
import * as TailReturnPass from "../../../output/Gopurs.Opt.Calls.TailReturnPass/index.js";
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

function makeGuardedMul(lhs, rhs, shift = 49) {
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

test("Wave K0: AllInt32Hoist resolves loop-header slice alias and never emits AllInt32 inside a loop", () => {
  const sliceTy = new Go.TypeNativeArray(Go.TypeInt64.value);
  const inner = makeDecl(
    "Exec_TestMod___gopurs_localrec_row",
    [new Tuple("i_loop", Go.TypeInt64.value), new Tuple("src_loop", sliceTy)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoIfElse(
        Go.rawGo("gopurs_runtime.AllInt32(src_loop[:8])"),
        [new Go.GoReturn(new Go.GoInt(1))],
        [new Go.GoReturn(new Go.GoInt(0))],
      ),
    ]),
  );

  // Outer loop passes its loop-header slice alias `src_0` into inner on every iteration.
  const outer = makeDecl(
    "Exec_TestMod___gopurs_localrec_grid",
    [new Tuple("y_loop", Go.TypeInt64.value), new Tuple("src_0_loop", sliceTy)],
    Go.TypeInt64.value,
    new Go.GoFor("grid", [
      new Go.GoMutate("var y int64", new Go.GoVar("y_loop")),
      Go.rawGo("var src_0 []int64 = src_0_loop"),
      new Go.GoIfElse(new Go.GoBinOp(">=", new Go.GoVar("y"), new Go.GoInt(4)), [new Go.GoReturn(new Go.GoInt(0))], []),
      new Go.GoAssign("r", symCall("Exec_TestMod___gopurs_localrec_row", [new Go.GoVar("y"), new Go.GoVar("src_0")])),
      new Go.GoMutate("y_loop", rtCall("IntAdd", [new Go.GoVar("y"), new Go.GoInt(1)])),
      new Go.GoMutate("src_0_loop", new Go.GoVar("src_0")),
      new Go.GoContinue("grid"),
    ]),
  );

  // Entry calls outer ONCE outside any loop -> AllInt32 must hoist all the way to entry!
  const entry = makeDecl(
    "Call_TestMod_blur",
    [new Tuple("img", sliceTy)],
    Go.TypeInt64.value,
    new Go.GoReturn(symCall("Exec_TestMod___gopurs_localrec_grid", [new Go.GoInt(0), new Go.GoVar("img")])),
  );

  const out = printDecls(AllInt32Hoist.optimizeDecls("TestMod")([inner, outer, entry]));
  assert.match(out, /Call_TestMod_blur[\s\S]*gopurs_runtime\.AllInt32\(img\)/, "entry must compute AllInt32 once");
  const outerSection = out.split("func Exec_TestMod___gopurs_localrec_grid")[1].split("func Call_TestMod_blur")[0];
  assert.doesNotMatch(outerSection, /AllInt32\(/, "outer loop must forward bool flag, never call AllInt32 in loop");
  assert.match(outerSection, /__st_all32 bool/, "outer loop must receive hoisted bool flag");

  // Negative: when the only caller invokes inner inside a loop with a local non-param slice,
  // AllInt32Hoist must NOT hoist AllInt32 into that loop (activeFns requires a non-loop entry site).
  const loopOnlyCaller = makeDecl(
    "Call_TestMod_loopOnly",
    [new Tuple("img", sliceTy)],
    Go.TypeInt64.value,
    new Go.GoFor("lp", [
      new Go.GoAssign("sub", new Go.GoVar("img")),
      new Go.GoReturn(symCall("Exec_TestMod___gopurs_localrec_row", [new Go.GoInt(0), new Go.GoVar("sub")])),
    ]),
  );
  const negOut = printDecls(AllInt32Hoist.optimizeDecls("TestMod")([inner, loopOnlyCaller]));
  assert.doesNotMatch(negOut, /__st_all32/, "loop-only caller with no non-loop entry must not trigger hoist");
});

test("Wave K0: SliceParams aliases read-only STArrayThawInts directly and keeps CloneSliceInt64 when poked", () => {
  const sliceTy = new Go.TypeNativeArray(Go.TypeInt64.value);
  const roWorker = makeDecl(
    "Exec_TestMod___gopurs_local_ro",
    [new Tuple("arr", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      ...makeIntPeekDefault("1", "arr", new Go.GoInt(0), new Go.GoInt(0)).stmts,
      new Go.GoReturn(new Go.GoVar("__stPkVal_1")),
    ]),
  );
  const roCaller = makeDecl(
    "Call_TestMod_readOnly",
    [new Tuple("src", sliceTy)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("th", rtCall("STArrayThawInts", [new Go.GoVar("src")])),
      new Go.GoReturn(symCall("Exec_TestMod___gopurs_local_ro", [new Go.GoVar("th")])),
    ]),
  );
  const roOut = printDecls(STArrayLoops.optimizeDecls("TestMod")([roWorker, roCaller]));
  assert.match(roOut, /th := src/, "read-only STArrayThawInts must alias source slice directly");
  assert.doesNotMatch(roOut, /CloneSliceInt64/, "read-only STArrayThawInts must not clone");

  // Negative: poked thawed array MUST still clone so immutable source slice is never mutated.
  const rwWorker = makeDecl(
    "Exec_TestMod___gopurs_local_rw",
    [new Tuple("arr", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      ...makeIntPoke("2", "arr", new Go.GoInt(0), new Go.GoInt(99)),
      ...makeIntPeekDefault("3", "arr", new Go.GoInt(0), new Go.GoInt(0)).stmts,
      new Go.GoReturn(new Go.GoVar("__stPkVal_3")),
    ]),
  );
  const rwCaller = makeDecl(
    "Call_TestMod_readWrite",
    [new Tuple("src", sliceTy)],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("th", rtCall("STArrayThawInts", [new Go.GoVar("src")])),
      new Go.GoReturn(symCall("Exec_TestMod___gopurs_local_rw", [new Go.GoVar("th")])),
    ]),
  );
  const rwOut = printDecls(STArrayLoops.optimizeDecls("TestMod")([rwWorker, rwCaller]));
  assert.match(rwOut, /CloneSliceInt64/, "mutated STArrayThawInts must preserve CloneSliceInt64");
});

test("Wave K2: ShortStrHoist hoists BorrowSingleBytes above outer loop, versions single-byte range, and fails closed on mutation", (t) => {
  const positiveDecl = makeDecl(
    "Call_TestMod_outerBfs",
    [
      new Tuple("dict", Go.TypeValue.value),
      new Tuple("pre", Go.TypeString.value),
      new Tuple("suf", Go.TypeString.value),
      new Tuple("alpha", new Go.TypeNativeArray(Go.TypeString.value)),
      new Tuple("dists", Go.TypeValue.value),
    ],
    Go.TypeValue.value,
    new Go.GoBlock([
      new Go.GoFor("bfs", [
        new Go.GoAssign("srcCopy", new Go.GoVar("alpha")),
        new Go.GoForRange("_, ch := range srcCopy", [
          new Go.GoIfElse(
            Go.rawGo("cand, __omk_ok := gopurs_runtime.OrdMapMemberStr3Key(pre, ch, suf, dict); __omk_ok"),
            [
              new Go.GoAssign("kAlias", new Go.GoVar("cand")),
              Go.rawGo("__omia_m, __omia_ok := gopurs_runtime.OrdMapInsertStrIntIfAbsent(kAlias, int64(1), dists)"),
              new Go.GoIfElse(
                new Go.GoVar("__omia_ok"),
                [new Go.GoMutate("dists", new Go.GoVar("__omia_m"))],
                [new Go.GoMutate("dists", new Go.GoVar("dists"))],
              ),
            ],
            [],
          ),
        ]),
        new Go.GoReturn(new Go.GoVar("dists")),
      ]),
    ]),
  );

  const out = Printer.printGoDecl(ShortStrHoist.hoistShortStrMemberDecls([positiveDecl])[0]);
  const beforeLoop = out.split("bfs:")[0];
  assert.match(beforeLoop, /var __sb_buf_\d+ \[32\]byte/, "zero-alloc scratch must hoist above outer GoFor");
  assert.match(
    beforeLoop,
    /gopurs_runtime\.BorrowSingleBytes\(alpha, __sb_buf_\d+\[:0\]\)/,
    "BorrowSingleBytes must hoist above outer GoFor",
  );
  assert.match(out, /for _, __sb_b_\d+ := range __sb_bytes_\d+/, "inner range must version to []byte fast loop");
  assert.match(out, /LookupPacked\(__omk_pk_/, "fast loop must use packed LookupPacked");
  assert.match(out, /OrdMapInsertPackedStrIntIfAbsent\(__omk_pk_/, "fast loop must forward packed uint64 key");

  // Negative: mutating an element of the slice inside the outer loop must prevent hoisting BorrowSingleBytes above it.
  const mutatedDecl = makeDecl(
    "Call_TestMod_mutatedAlpha",
    [
      new Tuple("dict", Go.TypeValue.value),
      new Tuple("pre", Go.TypeString.value),
      new Tuple("suf", Go.TypeString.value),
      new Tuple("alpha", new Go.TypeNativeArray(Go.TypeString.value)),
    ],
    Go.TypeValue.value,
    new Go.GoBlock([
      new Go.GoFor("bfs", [
        new Go.GoMutate("alpha[0]", new Go.GoString("zz")),
        new Go.GoForRange("_, ch := range alpha", [
          new Go.GoIfElse(
            Go.rawGo("cand, __omk_ok := gopurs_runtime.OrdMapMemberStr3Key(pre, ch, suf, dict); __omk_ok"),
            [new Go.GoReturn(rtCall("Str", [new Go.GoVar("cand")]))],
            [],
          ),
        ]),
        new Go.GoReturn(new Go.GoVar("dict")),
      ]),
    ]),
  );
  const mutOut = Printer.printGoDecl(ShortStrHoist.hoistShortStrMemberDecls([mutatedDecl])[0]);
  assert.doesNotMatch(
    mutOut.split("bfs:")[0],
    /BorrowSingleBytes/,
    "element-mutated slice must not hoist above outer loop",
  );

  // Runtime edge cases for BorrowSingleBytes and OrdStrShortPrep3 (empty, multi-byte UTF-8, >7 bytes, >32 elems).
  const dir = mkdtempSync(join(tmpdir(), "gopurs-wavek-rt-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(dir, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(
    join(dir, "rt_test.go"),
    `package rt
import ("testing"; "gopurs/output/gopurs_runtime")
func TestBorrowSingleBytesAndPrep3(t *testing.T) {
  var buf [32]byte
  b, ok := gopurs_runtime.BorrowSingleBytes([]string{"a", "b", "z"}, buf[:0])
  if !ok || string(b) != "abz" { t.Fatalf("ascii failed: %q %v", b, ok) }
  if _, ok := gopurs_runtime.BorrowSingleBytes([]string{"a", ""}, buf[:0]); ok { t.Fatal("empty element must fail") }
  if _, ok := gopurs_runtime.BorrowSingleBytes([]string{"a", "é"}, buf[:0]); ok { t.Fatal("utf8 2-byte element must fail") }
  if _, ok := gopurs_runtime.BorrowSingleBytes([]string{"ab"}, buf[:0]); ok { t.Fatal("2-byte element must fail") }
  big := make([]string, 40)
  for i := range big { big[i] = string(byte('a' + i%26)) }
  b2, ok := gopurs_runtime.BorrowSingleBytes(big, buf[:0])
  if !ok || len(b2) != 40 { t.Fatalf("overflow scratch failed: len=%d ok=%v", len(b2), ok) }
  pk, sh, ok := gopurs_runtime.OrdStrShortPrep3("ab", "d")
  if !ok { t.Fatal("prep3 4-byte failed") }
  got := pk | (uint64('c') << sh)
  // Verify against OrdMapBorrowStrShort + LookupPacked
  m := gopurs_runtime.OrdMapFromStrArraySet([]string{"abcd", "wxyz"})
  v, vok := gopurs_runtime.OrdMapBorrowStrShort(m)
  if !vok { t.Fatal("borrow short failed") }
  if s, hit := v.LookupPacked(got); !hit || s != "abcd" { t.Fatalf("lookup hit failed: %q %v", s, hit) }
  if _, hit := v.LookupPacked(pk | (uint64('q') << sh)); hit { t.Fatal("lookup miss failed") }
  if _, _, ok := gopurs_runtime.OrdStrShortPrep3("abcd", "efg"); ok { t.Fatal("8-byte prep3 must fail") }
}
`,
  );
  const res = spawnSync("go", ["test", "-race", "-count=1", "."], {
    cwd: dir,
    encoding: "utf8",
    timeout: 60_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.ifError(res.error);
  assert.equal(res.status, 0, res.stdout + res.stderr);
});

test("Wave K3: Int32Loops lowers small-const guardedMul, admits index-0 string check, emits IIFE-free __i32 block, and TailReturnPass collapses __i32 labels", (t) => {
  const i64 = Go.TypeInt64.value;
  const params = [new Tuple("i", i64), new Tuple("n", i64), new Tuple("acc", i64)];
  const stmts = [
    Go.rawGo("var __t4 int64"),
    Go.rawGo("{"),
    new Go.GoIfElse(
      new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
      [new Go.GoMutate("__t4", new Go.GoVar("acc")), Go.rawGo("goto end_branch_4")],
      [],
    ),
    Go.rawGo("}"),
    Go.rawGo("{"),
    new Go.GoIfElse(
      new Go.GoBinOp("==", new Go.GoIndex(new Go.GoVar("s"), new Go.GoInt(0)), Go.rawGo("byte(48)")),
      [
        new Go.GoMutate(
          "i_loop",
          rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(1)])]),
        ),
        new Go.GoMutate("n_loop", new Go.GoVar("n")),
        new Go.GoMutate(
          "acc_loop",
          rtCall("IntAdd", [
            makeGuardedMul(new Go.GoVar("acc"), new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(10)])),
            new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(7)]),
          ]),
        ),
        new Go.GoContinue("parse"),
      ],
      [],
    ),
    new Go.GoMutate("__t4", new Go.GoVar("acc")),
    Go.rawGo("}"),
    Go.rawGo("end_branch_4:"),
    new Go.GoReturn(new Go.GoVar("__t4")),
  ];

  const looped = Int32Loops.loop("parse")(params)(i64)(stmts);
  const cleaned = TailReturnPass.optimize(looped);
  const code = Printer.printGoExpr(cleaned);

  assert.match(
    code,
    /acc_loop := int32\(acc_loop\)/,
    "small-const guardedMul + index-0 check must promote acc to int32",
  );
  assert.match(code, /parse__i32:/, "fast loop must use renamed __i32 label directly");
  assert.doesNotMatch(code, /return func\(\)/, "fast path must NOT emit a non-inlined closure IIFE");
  assert.doesNotMatch(code, /end_branch_4__i32/, "TailReturnPass must collapse suffixed end_branch_4__i32 label");
  assert.match(
    code.split("} else {")[0],
    /\(acc\) \* \(int32\(10\)\)/,
    "fast path must lower guardedMul to int32 multiply",
  );

  // Negative 1: large constant (> 2^21) in guardedMul must NOT lower to raw int32 multiply (preserves 53-bit JS float guard).
  const bigMulStmts = [
    new Go.GoIfElse(
      new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
      [new Go.GoReturn(new Go.GoVar("acc"))],
      [],
    ),
    new Go.GoMutate(
      "i_loop",
      rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(1)])]),
    ),
    new Go.GoMutate("n_loop", new Go.GoVar("n")),
    new Go.GoMutate(
      "acc_loop",
      makeGuardedMul(new Go.GoVar("acc"), new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(5000000)]), 30),
    ),
    new Go.GoContinue("parse"),
  ];
  const bigMulCode = Printer.printGoExpr(Int32Loops.loop("parse")(params)(i64)(bigMulStmts));
  assert.match(
    bigMulCode.split("} else {")[0],
    /IntMulSlow/,
    "guardedMul with |c| > 2^21 must preserve IntMulSlow guard",
  );
  assert.doesNotMatch(
    bigMulCode.split("} else {")[0],
    /\(acc\) \* \(int32\(5000000\)\)/,
    "guardedMul with |c| > 2^21 must not lower to raw int32 multiply",
  );

  // Negative 2: opaque multiline GoRaw with embedded goto falls back cleanly to IIFE instead of colliding labels.
  const opaqueStmts = [
    new Go.GoIfElse(
      new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
      [new Go.GoReturn(new Go.GoVar("acc"))],
      [],
    ),
    Go.rawGo("if false {\ngoto lbl_opaque\n}\nlbl_opaque:"),
    new Go.GoMutate(
      "i_loop",
      rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(1)])]),
    ),
    new Go.GoMutate("n_loop", new Go.GoVar("n")),
    new Go.GoMutate(
      "acc_loop",
      rtCall("IntAdd", [new Go.GoVar("acc"), new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(1)])]),
    ),
    new Go.GoContinue("parse"),
  ];
  const opaqueCode = Printer.printGoExpr(Int32Loops.loop("parse")(params)(i64)(opaqueStmts));
  assert.match(opaqueCode, /return func\(\)/, "opaque multiline GoRaw goto must fail closed to IIFE");

  // Go -race execution oracle comparing fast int32 path + wide 64-bit fallback (including int32 wraparound!).
  const dir = mkdtempSync(join(tmpdir(), "gopurs-wavek-i32-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(dir, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(
    join(dir, "parse_test.go"),
    `package ptest
import ("testing"; "gopurs/output/gopurs_runtime")
func runOpt(s string, i_loop int64, n_loop int64, acc_loop int64) int64 {
${code}
}
func runRef(s string, i, n, acc int64) int64 {
  for i < n {
    if s[0] == byte(48) {
      acc = gopurs_runtime.IntAdd(gopurs_runtime.IntMul(acc, 10), 7)
      i = gopurs_runtime.IntAdd(i, 1)
      continue
    }
    return acc
  }
  return acc
}
func TestGuardedMulInt32WrapAndFallback(t *testing.T) {
  for _, tc := range []struct{ s string; n, acc int64 }{
    {"0", 0, 0},
    {"0", 12, 0},
    {"0", 15, 214748364},
    {"0", 5, -2147483648},
    {"0", 5, 4294967297}, // wide 64-bit entry triggers else fallback
    {"1", 10, 42},
  } {
    got := runOpt(tc.s, 0, tc.n, tc.acc)
    want := runRef(tc.s, 0, tc.n, tc.acc)
    if got != want { t.Fatalf("tc=%+v: got %d want %d", tc, got, want) }
  }
}
`,
  );
  const res = spawnSync("go", ["test", "-race", "-count=1", "."], {
    cwd: dir,
    encoding: "utf8",
    timeout: 60_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.ifError(res.error);
  assert.equal(res.status, 0, res.stdout + res.stderr);
});
