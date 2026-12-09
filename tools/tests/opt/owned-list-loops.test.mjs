import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { empty as emptyMap, insert } from "../../../output/Data.Map/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as OwnedListLoops from "../../../output/Gopurs.Opt.Linear.OwnedListLoops/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const baseMeta = withReboxFields({
  elidedCtors: emptySet,
  ctorTypes: emptyMap,
  pointerAdtPaths: emptyMap,
  pointerAdtNodes: emptySet,
  pointerAdtLeaves: emptyMap,
  enumAdts: emptySet,
  enumCtors: emptySet,
  globalTypes: emptyMap,
  globalFunctions: emptyMap,
  classDeclsFields: emptyMap,
});

const consSym = generated("Data_List_Types")("Constructor_Data_List_Types_Cons");
const revSym = generated("Data_List")("___gopurs_list_reverse_int64");
const revRef = new Go.GoRef(new SymbolReference(revSym));
const mkStructPtr = (mod, structName, typeArgs) =>
  new Go.TypeStructPointer({
    baseStructName: structName,
    fullName: structName,
    structName,
    symbol: generated(mod)(structName),
    fullPath: Go.structTypeName(structName)(typeArgs),
    typeArgs,
  });

function runGoProgram(t, mainSource) {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-owned-list-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(dir, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(join(dir, "main.go"), mainSource);
  const res = spawnSync("go", ["run", "."], {
    cwd: dir,
    encoding: "utf8",
    timeout: 30_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.equal(res.status, 0, `go run failed:\nstdout:\n${res.stdout}\nstderr:\n${res.stderr}`);
  return res.stdout.trim();
}

test("Pass 1: OwnedListLoops rewrites owned nil-initialized Cons reverse in place and rejects non-nil or escaping accumulators", (t) => {
  const consPtr = "*Constructor_Data_List_Types_Cons[int64]";
  const buildBlock = (initRhs, extraStmt = null, afterLoopStmt = null) => {
    const loopBody = [
      Go.rawGo(`var acc ${consPtr} = acc_loop`),
      Go.rawGo("_ = acc"),
      Go.rawGo("var n int64 = n_loop"),
      ...(extraStmt ? [extraStmt] : []),
      new Go.GoIfElse(
        Go.rawGo("(n <= 0)"),
        [new Go.GoReturn(new Go.GoCall(revRef, [new Go.GoVar("acc")]))],
        [
          new Go.GoMutate(
            "acc_loop",
            new Go.GoConstructor("1358893437", consSym, [Go.TypeInt64.value], [new Go.GoVar("n"), new Go.GoVar("acc")]),
          ),
          new Go.GoMutate("n_loop", Go.rawGo("n - 1")),
          new Go.GoContinue("loop0"),
        ],
      ),
    ];
    return new Go.GoBlock([
      new Go.GoMutate(`var acc_loop ${consPtr}`, initRhs),
      Go.rawGo("var n_loop int64 = n0"),
      new Go.GoFor("loop0", loopBody),
      ...(afterLoopStmt ? [afterLoopStmt] : []),
    ]);
  };

  // Positive: nil-initialized uniquely owned accumulator -> in-place pointer reversal
  const optPos = OwnedListLoops.optimizeExpr(baseMeta)(buildBlock(Go.rawGo("nil")));
  const printedPos = printGoExpr(optPos);
  assert.doesNotMatch(
    printedPos,
    /___gopurs_list_reverse_int64/,
    "owned nil-initialized reverse must be rewritten in place",
  );
  assert.match(printedPos, /_cur != nil/, "must emit in-place reversal loop");

  // Negative 1: non-nil seed (persistent input list) must NOT reverse in place
  const optNonNil = OwnedListLoops.optimizeExpr(baseMeta)(buildBlock(new Go.GoVar("seed")));
  assert.match(
    printGoExpr(optNonNil),
    /___gopurs_list_reverse_int64/,
    "non-nil seeded list must keep allocating reverse",
  );

  // Negative 2: accumulator escaping to an external sink inside the loop must NOT reverse in place
  const optEsc = OwnedListLoops.optimizeExpr(baseMeta)(
    buildBlock(Go.rawGo("nil"), new Go.GoCall(new Go.GoVar("observe"), [new Go.GoVar("acc")])),
  );
  assert.match(
    printGoExpr(optEsc),
    /___gopurs_list_reverse_int64/,
    "escaping accumulator must not be reversed in place",
  );

  // Negative 3: acc_loop read after the loop must NOT reverse in place
  const optAfter = OwnedListLoops.optimizeExpr(baseMeta)(
    buildBlock(Go.rawGo("nil"), null, new Go.GoReturn(new Go.GoVar("acc_loop"))),
  );
  assert.match(
    printGoExpr(optAfter),
    /___gopurs_list_reverse_int64/,
    "post-loop use of acc_loop must reject in-place reverse",
  );

  // E2E Go execution verifying exact list order for n0 = 0 and n0 = 4
  const fnDecl = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_build"),
    params: [new Tuple("n0", Go.TypeInt64.value)],
    result: mkStructPtr("Data_List_Types", "Constructor_Data_List_Types_Cons", [Go.TypeInt64.value]),
    body: optPos,
  });
  const out = runGoProgram(
    t,
    `package main
import "fmt"
type Constructor_Data_List_Types_Cons[A any] struct { Rc uint32; V0 A; V1 *Constructor_Data_List_Types_Cons[A] }
${printGoDecl(fnDecl)}
func collect(xs *Constructor_Data_List_Types_Cons[int64]) []int64 {
	var out []int64
	for cur := xs; cur != nil; cur = cur.V1 { out = append(out, cur.V0) }
	return out
}
func main() {
	fmt.Printf("%v %v\\n", collect(Call_TestMod_build(0)), collect(Call_TestMod_build(4)))
}
`,
  );
  assert.equal(out, "[] [4 3 2 1]");
});

test("Pass 2: OwnedListLoops lowers non-escaping LIFO worklist (plain + ModeTag1) and rejects escaping worklist", (t) => {
  const consIntPtr = "*Constructor_Data_List_Types_Cons[int64]";
  const mkPlainLoop = (extraEscape = null) =>
    new Go.GoFor("wl0", [
      Go.rawGo(`var stk ${consIntPtr} = stk_loop`),
      Go.rawGo("_ = stk"),
      Go.rawGo("var sum int64 = sum_loop"),
      ...(extraEscape ? [extraEscape] : []),
      new Go.GoIfElse(
        Go.rawGo("(stk == nil)"),
        [new Go.GoReturn(new Go.GoVar("sum"))],
        [
          new Go.GoAssign("h", new Go.GoConstructorAccess(new Go.GoVar("stk"), consSym, [Go.TypeInt64.value], 0, true)),
          new Go.GoIfElse(
            Go.rawGo("(h > 1)"),
            [
              new Go.GoMutate(
                "stk_loop",
                new Go.GoConstructor(
                  "1358893437",
                  consSym,
                  [Go.TypeInt64.value],
                  [
                    Go.rawGo("h - 1"),
                    new Go.GoConstructor(
                      "1358893437",
                      consSym,
                      [Go.TypeInt64.value],
                      [
                        Go.rawGo("h - 2"),
                        new Go.GoConstructorAccess(new Go.GoVar("stk"), consSym, [Go.TypeInt64.value], 1, true),
                      ],
                    ),
                  ],
                ),
              ),
              new Go.GoMutate("sum_loop", Go.rawGo("sum + 1")),
              new Go.GoContinue("wl0"),
            ],
            [
              new Go.GoMutate(
                "stk_loop",
                new Go.GoConstructorAccess(new Go.GoVar("stk"), consSym, [Go.TypeInt64.value], 1, true),
              ),
              new Go.GoMutate("sum_loop", Go.rawGo("sum + h")),
              new Go.GoContinue("wl0"),
            ],
          ),
        ],
      ),
    ]);

  const optPlain = OwnedListLoops.optimizeExpr(baseMeta)(mkPlainLoop());
  const printedPlain = printGoExpr(optPlain);
  assert.match(printedPlain, /var __ov_buf_stk \[\d+\]int64/, "plain LIFO worklist must lower to stack overlay buffer");
  assert.match(printedPlain, /__base_stk/, "must keep read-only base pointer for initial list");

  // Negative: escaping stk passed to unknown function must reject overlay lowering
  const optEsc = OwnedListLoops.optimizeExpr(baseMeta)(
    mkPlainLoop(new Go.GoCall(new Go.GoVar("escape"), [new Go.GoVar("stk")])),
  );
  assert.doesNotMatch(printGoExpr(optEsc), /__ov_buf_stk/, "escaping worklist must not be lowered to overlay");

  // ModeTag1: 1-field sum constructors over Value with metadata.ctorTypes resolving V0 :: int64
  const ctorA = generated("Mod")("Constructor_Mod_StepA");
  const ctorB = generated("Mod")("Constructor_Mod_StepB");
  const tag1Meta = {
    ...baseMeta,
    ctorTypes: insert(ordString)("Mod.StepB")({ vars: [], fields: [C.Int.value] })(
      insert(ordString)("Mod.StepA")({ vars: [], fields: [C.Int.value] })(emptyMap),
    ),
  };
  const consValPtr = "*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]";
  const tag1Loop = new Go.GoFor("wl1", [
    Go.rawGo(`var stk ${consValPtr} = stk_loop`),
    Go.rawGo("_ = stk"),
    new Go.GoIfElse(
      Go.rawGo("(stk != nil)"),
      [
        Go.rawGo("var __t_tag_0 gopurs_runtime.Value = (stk).V0"),
        Go.rawGo("_ = __t_tag_0"),
        new Go.GoIfElse(
          Go.rawGo("(__t_tag_0.IntVal == 111)"),
          [
            new Go.GoAssign(
              "x",
              new Go.GoConstructorAccess(
                new Go.GoConstructorAccess(new Go.GoVar("stk"), consSym, [Go.TypeValue.value], 0, true),
                ctorA,
                [],
                0,
                false,
              ),
            ),
            new Go.GoMutate(
              "stk_loop",
              new Go.GoConstructor(
                "1358893437",
                consSym,
                [Go.TypeValue.value],
                [
                  new Go.GoBoxStructPointer("222", new Go.GoConstructor("222", ctorB, [], [new Go.GoVar("x")])),
                  new Go.GoConstructorAccess(new Go.GoVar("stk"), consSym, [Go.TypeValue.value], 1, true),
                ],
              ),
            ),
            new Go.GoContinue("wl1"),
          ],
          [
            new Go.GoMutate(
              "stk_loop",
              new Go.GoConstructorAccess(new Go.GoVar("stk"), consSym, [Go.TypeValue.value], 1, true),
            ),
            new Go.GoContinue("wl1"),
          ],
        ),
      ],
      [new Go.GoReturn(new Go.GoInt(0))],
    ),
  ]);
  const printedTag1 = printGoExpr(OwnedListLoops.optimizeExpr(tag1Meta)(tag1Loop));
  assert.match(
    printedTag1,
    /var __ov_buf_stk \[\d+\]struct\{ tag int64; v0 int64 \}/,
    "ModeTag1 must unbox 1-field sum ctors with resolved int64 payload",
  );
  assert.doesNotMatch(printedTag1, /Constructor_Mod_StepB\{/, "ModeTag1 push must not allocate ephemeral StepB struct");

  // Execute plain LIFO overlay in Go verifying exact LIFO semantics and base immutability
  const fnDecl = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_eval"),
    params: [
      new Tuple("init", mkStructPtr("Data_List_Types", "Constructor_Data_List_Types_Cons", [Go.TypeInt64.value])),
    ],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([Go.rawGo(`var stk_loop ${consIntPtr} = init`), Go.rawGo("var sum_loop int64 = 0"), optPlain]),
  });
  const out = runGoProgram(
    t,
    `package main
import "fmt"
type Constructor_Data_List_Types_Cons[A any] struct { Rc uint32; V0 A; V1 *Constructor_Data_List_Types_Cons[A] }
${printGoDecl(fnDecl)}
func main() {
	base := &Constructor_Data_List_Types_Cons[int64]{Rc: 1, V0: 4, V1: &Constructor_Data_List_Types_Cons[int64]{Rc: 1, V0: 3, V1: nil}}
	fmt.Printf("%d %d\\n", Call_TestMod_eval(base), base.V0)
}
`,
  );
  // eval(4) = 1 + eval(3) + eval(2); eval(2)=1+1+0=2; eval(3)=1+2+1=4; eval(4)=1+4+2=7; base=[4,3] => 7+4=11; base.V0 unchanged=4
  assert.equal(out, "11 4");
});

test("Pass 3 & 3b: OwnedListLoops lowers 2-list FIFO queues (inline + same-module pop helper + Tuple2 unboxing) and rejects escaping queues", (t) => {
  const consIntPtr = "*Constructor_Data_List_Types_Cons[int64]";
  const consIntTy = mkStructPtr("Data_List_Types", "Constructor_Data_List_Types_Cons", [Go.TypeInt64.value]);
  const qRecTy = new Go.TypeRecord([new Tuple("inbox", consIntTy), new Tuple("outbox", consIntTy)]);
  const qStructStr = Go.goTypeToStr(qRecTy);

  const stateRecTy = new Go.TypeRecord([new Tuple("acc", Go.TypeInt64.value), new Tuple("q", qRecTy)]);
  // Inline pop arms with arbitrary field names (`outbox` = front, `inbox` = back) and a foldl carrier IIFE
  const mkInlineArm = (headExpr, nextQExpr) => [
    new Go.GoAssign("x", headExpr),
    new Go.GoAssign(
      "res",
      new Go.GoCall(
        new Go.GoFuncLit(
          [],
          [
            new Go.GoAssign(
              "st",
              new Go.GoRecordDict(stateRecTy, [new Tuple("acc", new Go.GoVar("acc")), new Tuple("q", nextQExpr)]),
            ),
            new Go.GoForRange("k := int64(0); k < rem; k++", [
              new Go.GoAssign("snap", new Go.GoVar("st")),
              new Go.GoMutate(
                "st",
                new Go.GoRecordDict(stateRecTy, [
                  new Tuple(
                    "acc",
                    new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("snap"), "acc"), new Go.GoInt(1)),
                  ),
                  new Tuple(
                    "q",
                    new Go.GoRecordUpdateNative(qRecTy, new Go.GoRecordFieldAccess(new Go.GoVar("snap"), "q"), [
                      new Tuple(
                        "inbox",
                        new Go.GoConstructor(
                          "1358893437",
                          consSym,
                          [Go.TypeInt64.value],
                          [
                            Go.rawGo("x + k + 1"),
                            new Go.GoRecordFieldAccess(new Go.GoRecordFieldAccess(new Go.GoVar("snap"), "q"), "inbox"),
                          ],
                        ),
                      ),
                    ]),
                  ),
                ]),
              ),
            ]),
          ],
          new Go.GoVar("st"),
          stateRecTy,
        ),
        [],
      ),
    ),
    new Go.GoMutate("q_loop", new Go.GoRecordFieldAccess(new Go.GoVar("res"), "q")),
    new Go.GoMutate("rem_loop", Go.rawGo("0")),
    new Go.GoMutate(
      "acc_loop",
      new Go.GoBinOp(
        "+",
        new Go.GoBinOp("*", new Go.GoRecordFieldAccess(new Go.GoVar("res"), "acc"), new Go.GoInt(10)),
        Go.rawGo("(x % 10)"),
      ),
    ),
    new Go.GoContinue("qloop"),
  ];

  const inlineLoop = new Go.GoFor("qloop", [
    Go.rawGo(`var q ${qStructStr} = q_loop`),
    Go.rawGo("_ = q"),
    Go.rawGo("var rem int64 = rem_loop"),
    Go.rawGo("var acc int64 = acc_loop"),
    Go.rawGo("{"),
    Go.rawGo(`var __tag1 ${consIntPtr} = q.P_outbox`),
    Go.rawGo("_ = __tag1"),
    new Go.GoIfElse(
      Go.rawGo("(__tag1 != nil)"),
      mkInlineArm(
        new Go.GoConstructorAccess(
          new Go.GoRecordFieldAccess(new Go.GoVar("q"), "outbox"),
          consSym,
          [Go.TypeInt64.value],
          0,
          true,
        ),
        new Go.GoRecordUpdateNative(qRecTy, new Go.GoVar("q"), [
          new Tuple(
            "outbox",
            new Go.GoConstructorAccess(
              new Go.GoRecordFieldAccess(new Go.GoVar("q"), "outbox"),
              consSym,
              [Go.TypeInt64.value],
              1,
              true,
            ),
          ),
        ]),
      ),
      [],
    ),
    Go.rawGo("}"),
    Go.rawGo("{"),
    Go.rawGo(`var __tag2 ${consIntPtr} = q.P_outbox`),
    Go.rawGo("_ = __tag2"),
    new Go.GoIfElse(
      Go.rawGo("(__tag2 == nil)"),
      [
        new Go.GoAssign("rev", new Go.GoCall(revRef, [new Go.GoRecordFieldAccess(new Go.GoVar("q"), "inbox")])),
        Go.rawGo("_ = rev"),
        new Go.GoIfElse(
          Go.rawGo("(rev != nil)"),
          mkInlineArm(
            new Go.GoConstructorAccess(new Go.GoVar("rev"), consSym, [Go.TypeInt64.value], 0, true),
            new Go.GoRecordDict(qRecTy, [
              new Tuple("inbox", Go.rawGo("nil")),
              new Tuple(
                "outbox",
                new Go.GoConstructorAccess(new Go.GoVar("rev"), consSym, [Go.TypeInt64.value], 1, true),
              ),
            ]),
          ),
          [new Go.GoReturn(new Go.GoVar("acc"))],
        ),
      ],
      [],
    ),
    Go.rawGo("}"),
  ]);

  const optInline = OwnedListLoops.optimizeExpr(baseMeta)(inlineLoop);
  const printedInline = printGoExpr(optInline);
  assert.match(
    printedInline,
    /var __q_buf_q \[256\]int64/,
    "inline 2-list FIFO queue must lower to [256]int64 ring buffer",
  );
  assert.match(printedInline, /__q_head_q/, "must emit ring buffer head/tail pointers");
  assert.doesNotMatch(printedInline, /___gopurs_list_reverse_int64/, "must eliminate back-list reverse calls");

  // Pass 3b: same-module 2-list FIFO pop helper returning unboxed Tuple2 (int64, int64)
  const tupleSym = generated("Data_Tuple")("Constructor_Data_Tuple_Tuple");
  const tuplePtrTy = mkStructPtr("Data_Tuple", "Constructor_Data_Tuple_Tuple", [
    Go.TypeInt64.value,
    Go.TypeInt64.value,
  ]);
  const consTupPtrTy = mkStructPtr("Data_List_Types", "Constructor_Data_List_Types_Cons", [tuplePtrTy]);
  const consTupPtrStr = "*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, int64]]";
  const qTupRecTy = new Go.TypeRecord([new Tuple("back", consTupPtrTy), new Tuple("front", consTupPtrTy)]);
  const qTupStructStr = Go.goTypeToStr(qTupRecTy);
  const pairStructTy = new Go.TypeStructValue("Data.Tuple.Tuple", [Go.TypeInt64.value, Go.TypeInt64.value]);
  const popRetTy = new Go.TypeStructValue("Data.Maybe.Maybe", [
    new Go.TypeStructValue("Data.Tuple.Tuple", [pairStructTy, qTupRecTy]),
    Go.TypeBool.value,
  ]);
  const popSym = generated("Mod")("Call_Mod_dequeue");
  const revTupRef = new Go.GoRef(new SymbolReference(generated("Data_List")("___gopurs_list_reverse_tup")));

  const unboxPairIife = (headExpr) =>
    new Go.GoCall(
      new Go.GoFuncBlock(
        [],
        [
          new Go.GoAssign("_tp", headExpr),
          new Go.GoIfElse(Go.rawGo("_tp == nil"), [Go.rawGo('panic("nil")')], []),
          new Go.GoReturn(
            new Go.GoStructValue(
              "Data.Tuple.Tuple",
              [Go.TypeInt64.value, Go.TypeInt64.value],
              [new Go.GoSelector(new Go.GoVar("_tp"), "V0"), new Go.GoSelector(new Go.GoVar("_tp"), "V1")],
            ),
          ),
        ],
        pairStructTy,
      ),
      [],
    );

  const popHelperDecl = new Go.GoFunctionDecl({
    name: popSym,
    params: [new Tuple("q0", qTupRecTy)],
    result: popRetTy,
    body: new Go.GoBlock([
      Go.rawGo(
        "var __tOut struct{ V0 struct{ V0 struct{ V0 int64; V1 int64 }; V1 struct{ P_back *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, int64]]; P_front *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, int64]] } }; V1 bool }",
      ),
      Go.rawGo("{"),
      Go.rawGo(`var __tg1 ${consTupPtrStr} = q0.P_front`),
      new Go.GoMutate("_", new Go.GoVar("__tg1")),
      new Go.GoIfElse(
        Go.rawGo("(__tg1 != nil)"),
        [
          new Go.GoMutate(
            "__tOut",
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [new Go.TypeStructValue("Data.Tuple.Tuple", [pairStructTy, qTupRecTy]), Go.TypeBool.value],
              [
                new Go.GoStructValue(
                  "Data.Tuple.Tuple",
                  [pairStructTy, qTupRecTy],
                  [
                    unboxPairIife(
                      new Go.GoConstructorAccess(
                        new Go.GoRecordFieldAccess(new Go.GoVar("q0"), "front"),
                        consSym,
                        [tuplePtrTy],
                        0,
                        true,
                      ),
                    ),
                    new Go.GoRecordUpdateNative(qTupRecTy, new Go.GoVar("q0"), [
                      new Tuple(
                        "front",
                        new Go.GoConstructorAccess(
                          new Go.GoRecordFieldAccess(new Go.GoVar("q0"), "front"),
                          consSym,
                          [tuplePtrTy],
                          1,
                          true,
                        ),
                      ),
                    ]),
                  ],
                ),
                Go.rawGo("true"),
              ],
            ),
          ),
          Go.rawGo("goto end_pop"),
        ],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      Go.rawGo(`var __tg2 ${consTupPtrStr} = q0.P_front`),
      new Go.GoMutate("_", new Go.GoVar("__tg2")),
      new Go.GoIfElse(
        Go.rawGo("(__tg2 == nil)"),
        [
          new Go.GoAssign("rev", new Go.GoCall(revTupRef, [new Go.GoSelector(new Go.GoVar("q0"), "P_back")])),
          new Go.GoMutate("_", new Go.GoVar("rev")),
          Go.rawGo(
            "var __tIn struct{ V0 struct{ V0 struct{ V0 int64; V1 int64 }; V1 struct{ P_back *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, int64]]; P_front *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, int64]] } }; V1 bool }",
          ),
          new Go.GoIfElse(
            Go.rawGo("(rev != nil)"),
            [
              new Go.GoMutate(
                "__tIn",
                new Go.GoStructValue(
                  "Data.Maybe.Maybe",
                  [new Go.TypeStructValue("Data.Tuple.Tuple", [pairStructTy, qTupRecTy]), Go.TypeBool.value],
                  [
                    new Go.GoStructValue(
                      "Data.Tuple.Tuple",
                      [pairStructTy, qTupRecTy],
                      [
                        unboxPairIife(new Go.GoConstructorAccess(new Go.GoVar("rev"), consSym, [tuplePtrTy], 0, true)),
                        new Go.GoRecordDict(qTupRecTy, [
                          new Tuple("back", Go.rawGo("nil")),
                          new Tuple(
                            "front",
                            new Go.GoConstructorAccess(new Go.GoVar("rev"), consSym, [tuplePtrTy], 1, true),
                          ),
                        ]),
                      ],
                    ),
                    Go.rawGo("true"),
                  ],
                ),
              ),
            ],
            [
              new Go.GoMutate(
                "__tIn",
                new Go.GoStructValue(
                  "Data.Maybe.Maybe",
                  [new Go.TypeStructValue("Data.Tuple.Tuple", [pairStructTy, qTupRecTy]), Go.TypeBool.value],
                  [
                    Go.rawGo(
                      "struct{ V0 struct{ V0 int64; V1 int64 }; V1 struct{ P_back *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, int64]]; P_front *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, int64]] } }{}",
                    ),
                    Go.rawGo("false"),
                  ],
                ),
              ),
            ],
          ),
          new Go.GoMutate("__tOut", new Go.GoVar("__tIn")),
          Go.rawGo("goto end_pop"),
        ],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("end_pop:"),
      new Go.GoReturn(new Go.GoVar("__tOut")),
    ]),
  });

  const tupStateRecTy = new Go.TypeRecord([new Tuple("q", qTupRecTy), new Tuple("sum", Go.TypeInt64.value)]);
  const mkCallerDecl = (name, escapeQ = false) =>
    new Go.GoFunctionDecl({
      name: generated("Mod")(name),
      params: [new Tuple("q0", qTupRecTy)],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        Go.rawGo(`var q_loop ${qTupStructStr} = q0`),
        Go.rawGo("var sum_loop int64 = 0"),
        new Go.GoFor("bfs0", [
          Go.rawGo(`var q ${qTupStructStr} = q_loop`),
          Go.rawGo("_ = q"),
          Go.rawGo("var sum int64 = sum_loop"),
          ...(escapeQ ? [new Go.GoCall(new Go.GoVar("leak"), [new Go.GoVar("q")])] : []),
          new Go.GoAssign("pop", new Go.GoCall(new Go.GoRef(new SymbolReference(popSym)), [new Go.GoVar("q")])),
          new Go.GoMutate("_", new Go.GoVar("pop")),
          new Go.GoIfElse(
            new Go.GoPrefixOp("!", new Go.GoSelector(new Go.GoVar("pop"), "V1")),
            [new Go.GoReturn(new Go.GoVar("sum"))],
            [
              new Go.GoAssign("p", new Go.GoSelector(new Go.GoSelector(new Go.GoVar("pop"), "V0"), "V0")),
              new Go.GoAssign(
                "res",
                new Go.GoCall(
                  new Go.GoFuncLit(
                    [],
                    [
                      new Go.GoAssign(
                        "st",
                        new Go.GoRecordDict(tupStateRecTy, [
                          new Tuple("q", new Go.GoSelector(new Go.GoSelector(new Go.GoVar("pop"), "V0"), "V1")),
                          new Tuple("sum", Go.rawGo("sum + p.V0")),
                        ]),
                      ),
                      new Go.GoForRange("k := int64(0); k < p.V1; k++", [
                        new Go.GoAssign("snap", new Go.GoVar("st")),
                        new Go.GoMutate(
                          "st",
                          new Go.GoRecordDict(tupStateRecTy, [
                            new Tuple(
                              "q",
                              new Go.GoRecordUpdateNative(
                                qTupRecTy,
                                new Go.GoRecordFieldAccess(new Go.GoVar("snap"), "q"),
                                [
                                  new Tuple(
                                    "back",
                                    new Go.GoConstructor(
                                      "1358893437",
                                      consSym,
                                      [tuplePtrTy],
                                      [
                                        new Go.GoConstructor(
                                          "2339352186",
                                          tupleSym,
                                          [Go.TypeInt64.value, Go.TypeInt64.value],
                                          [Go.rawGo("p.V0 + 10 + k"), Go.rawGo("0")],
                                        ),
                                        new Go.GoRecordFieldAccess(
                                          new Go.GoRecordFieldAccess(new Go.GoVar("snap"), "q"),
                                          "back",
                                        ),
                                      ],
                                    ),
                                  ),
                                ],
                              ),
                            ),
                            new Tuple("sum", new Go.GoRecordFieldAccess(new Go.GoVar("snap"), "sum")),
                          ]),
                        ),
                      ]),
                    ],
                    new Go.GoVar("st"),
                    tupStateRecTy,
                  ),
                  [],
                ),
              ),
              new Go.GoMutate("q_loop", new Go.GoRecordFieldAccess(new Go.GoVar("res"), "q")),
              new Go.GoMutate("sum_loop", new Go.GoRecordFieldAccess(new Go.GoVar("res"), "sum")),
              new Go.GoContinue("bfs0"),
            ],
          ),
        ]),
      ]),
    });

  const optDecls = OwnedListLoops.optimizeDecls(baseMeta)([
    popHelperDecl,
    mkCallerDecl("Call_Mod_bfsGood", false),
    mkCallerDecl("Call_Mod_bfsEscaping", true),
  ]);
  const goodPrinted = printGoDecl(optDecls[1]);
  const escPrinted = printGoDecl(optDecls[2]);
  assert.match(
    goodPrinted,
    /var __q_buf_q \[256\]struct\{ V0 int64; V1 int64 \}/,
    "Pass 3b must lower helper-popped queue to unboxed Tuple2 ring buffer",
  );
  assert.doesNotMatch(goodPrinted, /Call_Mod_dequeue/, "helper pop call must be replaced by ring-buffer pop");
  assert.doesNotMatch(escPrinted, /__q_buf_q/, "escaping queue must NOT be lowered to ring buffer");

  // Execute both the inline queue (with wrap-around > 256!) and the Pass 3b Tuple2 queue in Go
  const inlineDecl = new Go.GoFunctionDecl({
    name: generated("Mod")("Call_Mod_runInline"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      Go.rawGo(
        `var q_loop ${qStructStr} = ${qStructStr}{ P_inbox: nil, P_outbox: &Constructor_Data_List_Types_Cons[int64]{Rc: 1, V0: 1, V1: &Constructor_Data_List_Types_Cons[int64]{Rc: 1, V0: 2, V1: nil}} }`,
      ),
      Go.rawGo("var rem_loop int64 = n"),
      Go.rawGo("var acc_loop int64 = 0"),
      optInline,
    ]),
  });
  const out = runGoProgram(
    t,
    `package main
import "fmt"
type Constructor_Data_List_Types_Cons[A any] struct { Rc uint32; V0 A; V1 *Constructor_Data_List_Types_Cons[A] }
type Constructor_Data_Tuple_Tuple[A any, B any] struct { Rc uint32; V0 A; V1 B }
${printGoDecl(inlineDecl)}
${goodPrinted}
func main() {
	// FIFO: starts [1, 2], rem=2 on first pop only:
	// pop 1 -> pushes 2, 3, acc = (0+2)*10 + 1 = 21; queue now [2, 2, 3]
	// pop 2 -> acc = 21*10 + 2 = 212
	// pop 2 -> acc = 212*10 + 2 = 2122
	// pop 3 -> acc = 2122*10 + 3 = 21223
	r1 := Call_Mod_runInline(2)
	// Seed Tuple2 queue with (1, 2) and (5, 1):
	// pop (1,2) -> sum=1, pushes (11,0), (12,0)
	// pop (5,1) -> sum=6, pushes (15,0)
	// pop (11,0) -> sum=17; pop (12,0) -> sum=29; pop (15,0) -> sum=44
	q0 := struct{ P_back *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, int64]]; P_front *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, int64]] }{
		P_front: &Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, int64]]{
			Rc: 1,
			V0: &Constructor_Data_Tuple_Tuple[int64, int64]{Rc: 1, V0: 1, V1: 2},
			V1: &Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[int64, int64]]{
				Rc: 1,
				V0: &Constructor_Data_Tuple_Tuple[int64, int64]{Rc: 1, V0: 5, V1: 1},
			},
		},
	}
	r2 := Call_Mod_bfsGood(q0)
	fmt.Printf("%d %d\\n", r1, r2)
}
`,
  );
  assert.equal(out, "21223 44");
});

test("Pass 4 & singleton fusion: OwnedListLoops fuses OrdMapBeginIntSingleton and eliminates dead record foldl accumulators safely", () => {
  const singletonSym = generated("Data_Map_Internal")("Get_Data_Map_Internal_singleton");
  const unitSym = generated("Data_Unit")("Get_Data_Unit_unit");
  const mkSingletonBlock = (midStmt, postStmt) =>
    new Go.GoBlock([
      new Go.GoMutate(
        "var vis_loop gopurs_runtime.Value",
        new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Apply2"), [
          new Go.GoCall(new Go.GoRef(new SymbolReference(singletonSym)), []),
          new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Int"), [new Go.GoVar("start")]),
          new Go.GoCall(new Go.GoRef(new SymbolReference(unitSym)), []),
        ]),
      ),
      ...(midStmt ? [midStmt] : []),
      new Go.GoBlock([
        new Go.GoAssign(
          "__ordTx_vis",
          new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapBeginInt"), [
            new Go.GoVar("vis_loop"),
          ]),
        ),
      ]),
      ...(postStmt ? [postStmt] : []),
    ]);

  // Positive: pure key + unit value + dead vis_loop after tx -> fused to OrdMapBeginIntSingleton
  const fused = printGoExpr(OwnedListLoops.optimizeExpr(baseMeta)(mkSingletonBlock(null, null)));
  assert.match(
    fused,
    /OrdMapBeginIntSingleton\(start, Get_Data_Unit_unit\(\)\)/,
    "must fuse Apply2(singleton) + OrdMapBeginInt",
  );
  assert.doesNotMatch(fused, /OrdMapBeginInt\(/, "must remove OrdMapBeginInt call");

  // Negative 1: key mutated before OrdMapBeginInt -> must NOT fuse
  const mutKey = printGoExpr(
    OwnedListLoops.optimizeExpr(baseMeta)(mkSingletonBlock(new Go.GoMutate("start", new Go.GoInt(99)), null)),
  );
  assert.doesNotMatch(
    mutKey,
    /OrdMapBeginIntSingleton/,
    "mutated key between decl and begin must prevent singleton fusion",
  );

  // Negative 2: vis_loop read after tx block -> must NOT fuse
  const liveAfter = printGoExpr(
    OwnedListLoops.optimizeExpr(baseMeta)(mkSingletonBlock(null, new Go.GoReturn(new Go.GoVar("vis_loop")))),
  );
  assert.doesNotMatch(liveAfter, /OrdMapBeginIntSingleton/, "post-tx read of vis_loop must prevent singleton fusion");

  // Pass 4: Dead record foldl accumulator elimination (positive + negative when a field is still live)
  const dummyRecTy = new Go.TypeRecord([new Tuple("a", Go.TypeValue.value), new Tuple("b", Go.TypeValue.value)]);
  const mkDeadFoldlLoop = (returnLiveField) =>
    new Go.GoFor("fl0", [
      Go.rawGo("var vis gopurs_runtime.Value = vis_loop"),
      Go.rawGo("_ = vis"),
      new Go.GoAssign(
        "res",
        new Go.GoCall(
          new Go.GoFuncLit(
            [],
            [
              new Go.GoAssign("arrV", new Go.GoVar("nbrs")),
              new Go.GoMutate("_", new Go.GoVar("arrV")),
              new Go.GoAssign(
                "acc",
                new Go.GoRecordDict(dummyRecTy, [
                  new Tuple("a", Go.rawGo("gopurs_runtime.Value{}")),
                  new Tuple("b", new Go.GoVar("vis")),
                ]),
              ),
              new Go.GoAssign("src", new Go.GoVar("arrV")),
              new Go.GoForRange("_, nb := range src", [
                new Go.GoAssign("snap", new Go.GoVar("acc")),
                new Go.GoMutate("_", new Go.GoVar("snap")),
                Go.rawGo("var tmp struct{ P_a gopurs_runtime.Value; P_b gopurs_runtime.Value }"),
                new Go.GoIfElse(
                  Go.rawGo("nb > 0"),
                  [
                    new Go.GoMutate(
                      "tmp",
                      new Go.GoRecordDict(dummyRecTy, [
                        new Tuple(
                          "a",
                          new Go.GoCall(
                            new Go.GoFuncLit(
                              [],
                              [Go.rawGo("tx.Insert(nb)")],
                              Go.rawGo("gopurs_runtime.Value{}"),
                              Go.TypeValue.value,
                            ),
                            [],
                          ),
                        ),
                        new Tuple("b", new Go.GoRecordFieldAccess(new Go.GoVar("snap"), "b")),
                      ]),
                    ),
                    Go.rawGo("goto end_b"),
                  ],
                  [new Go.GoMutate("tmp", new Go.GoVar("snap")), Go.rawGo("goto end_b")],
                ),
                Go.rawGo("end_b:"),
                new Go.GoMutate("acc", new Go.GoVar("tmp")),
              ]),
            ],
            new Go.GoVar("acc"),
            dummyRecTy,
          ),
          [],
        ),
      ),
      new Go.GoMutate("vis_loop", new Go.GoRecordFieldAccess(new Go.GoVar("res"), "b")),
      ...(returnLiveField
        ? [new Go.GoReturn(new Go.GoRecordFieldAccess(new Go.GoVar("res"), "a"))]
        : [new Go.GoContinue("fl0")]),
    ]);

  const optDead = printGoExpr(OwnedListLoops.optimizeExpr(baseMeta)(mkDeadFoldlLoop(false)));
  assert.doesNotMatch(
    optDead,
    /var vis gopurs_runtime\.Value = vis_loop/,
    "dead foldl accumulator and dummy record must be eliminated",
  );
  assert.match(optDead, /tx\.Insert\(nb\)/, "side-effecting statements inside dummy record foldl must be preserved");

  const optLive = printGoExpr(OwnedListLoops.optimizeExpr(baseMeta)(mkDeadFoldlLoop(true)));
  assert.match(
    optLive,
    /var vis gopurs_runtime\.Value = vis_loop/,
    "live read of res.P_a must reject dead foldl elimination",
  );
});

test("Pass 5: OwnedListLoops hoists StringIsASCII for immutable looped/multi-use string params and rejects mutated or single-use params", () => {
  const mkFn = (name, body) =>
    new Go.GoFunctionDecl({
      name: generated("StrMod")(name),
      params: [new Tuple("src", Go.TypeString.value)],
      result: Go.TypeInt64.value,
      body,
    });

  // Positive 1: immutable string param used inside a loop -> hoisted once at entry
  const loopedFn = mkFn(
    "Call_StrMod_looped",
    new Go.GoBlock([
      new Go.GoForRange("i := 0; i < len(src); i++", [
        new Go.GoAssign("__cu_s_1", new Go.GoVar("src")),
        Go.rawGo("if uint64(i) < uint64(len(__cu_s_1)) && gopurs_runtime.StringIsCachedASCII(__cu_s_1) { _ = i }"),
      ]),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  );

  // Positive 2: immutable string param used >= 2 times outside loop -> hoisted
  const multiFn = mkFn(
    "Call_StrMod_multi",
    new Go.GoBlock([
      new Go.GoAssign("__cu_s_1", new Go.GoVar("src")),
      Go.rawGo("if gopurs_runtime.StringIsCachedASCII(__cu_s_1) { _ = 1 }"),
      new Go.GoAssign("__cu_s_2", new Go.GoVar("src")),
      Go.rawGo("if gopurs_runtime.StringIsCachedASCII(__cu_s_2) { _ = 2 }"),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  );

  // Negative 1: mutated string param -> must NOT hoist
  const mutatedFn = mkFn(
    "Call_StrMod_mutated",
    new Go.GoBlock([
      new Go.GoForRange("i := 0; i < 2; i++", [
        new Go.GoMutate("src", Go.rawGo("src[1:]")),
        new Go.GoAssign("__cu_s_1", new Go.GoVar("src")),
        Go.rawGo("if gopurs_runtime.StringIsCachedASCII(__cu_s_1) { _ = i }"),
      ]),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  );

  // Negative 2: single non-loop use -> must NOT hoist (avoids O(n) scan for single O(1) index)
  const singleFn = mkFn(
    "Call_StrMod_single",
    new Go.GoBlock([
      new Go.GoAssign("__cu_s_1", new Go.GoVar("src")),
      Go.rawGo("if gopurs_runtime.StringIsCachedASCII(__cu_s_1) { _ = 1 }"),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  );

  const [optLooped, optMulti, optMutated, optSingle] = OwnedListLoops.optimizeDecls(baseMeta)([
    loopedFn,
    multiFn,
    mutatedFn,
    singleFn,
  ]).map(printGoDecl);
  assert.match(optLooped, /__ascii_src := gopurs_runtime\.StringIsASCIIFast\(src\)/);
  assert.match(optLooped, /&& __ascii_src \{/);
  assert.match(optMulti, /__ascii_src := gopurs_runtime\.StringIsASCIIFast\(src\)/);
  assert.doesNotMatch(optMutated, /__ascii_src/, "mutated string parameter must not hoist ASCII check");
  assert.doesNotMatch(optSingle, /__ascii_src/, "single non-loop use must not hoist ASCII check");
});

test("Pass 5b/5c: OwnedListLoops propagates __ascii inter-procedurally, fuses ASCII byte comparisons and CharCode, and preserves UTF-16 fallback", (t) => {
  const symLeaf = generated("AscMod")("Call_AscMod_peek");
  const symTop = generated("AscMod")("Call_AscMod_run");
  const refLeaf = new Go.GoRef(new SymbolReference(symLeaf));

  const charAtStmts = (id, vName, sName, iExpr) => [
    new Go.GoAssign(`__cu_i_${id}`, iExpr),
    new Go.GoAssign(`__cu_s_${id}`, new Go.GoVar(sName)),
    Go.rawGo(`var __cu_c_${id} string`),
    Go.rawGo(`var __cu_ok_${id} bool`),
    Go.rawGo(
      `if uint64(__cu_i_${id}) < uint64(len(__cu_s_${id})) && gopurs_runtime.StringIsCachedASCII(__cu_s_${id}) { __cu_c_${id} = __cu_s_${id}[__cu_i_${id}:__cu_i_${id}+1]; __cu_ok_${id} = true } else { __cu_c_${id}, __cu_ok_${id} = gopurs_runtime.StringCharAtCU(__cu_i_${id}, __cu_s_${id}) }`,
    ),
    new Go.GoAssign(
      vName,
      new Go.GoStructValue(
        "Data.Maybe.Maybe",
        [Go.TypeString.value, Go.TypeBool.value],
        [new Go.GoVar(`__cu_c_${id}`), new Go.GoVar(`__cu_ok_${id}`)],
      ),
    ),
    new Go.GoMutate("_", new Go.GoVar(vName)),
  ];

  // Leaf uses charAt + ASCII byte match ('+') and charAt + CharCode
  const declLeaf = new Go.GoFunctionDecl({
    name: symLeaf,
    params: [new Tuple("src", Go.TypeString.value), new Tuple("pos", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      ...charAtStmts(1, "c1", "src", new Go.GoVar("pos")),
      Go.rawGo("var __t0 int64"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(
          "&&",
          Go.rawGo("c1.V1"),
          new Go.GoBinOp("==", new Go.GoSelector(new Go.GoVar("c1"), "V0"), new Go.GoString("+")),
        ),
        [new Go.GoReturn(new Go.GoInt(1000))],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("_ = __t0"),
      ...charAtStmts(2, "c2", "src", new Go.GoVar("pos")),
      new Go.GoIfElse(
        Go.rawGo("c2.V1"),
        [
          new Go.GoAssign(
            "code",
            new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "CharCode"), [
              new Go.GoSelector(new Go.GoVar("c2"), "V0"),
            ]),
          ),
          new Go.GoReturn(new Go.GoVar("code")),
        ],
        [],
      ),
      new Go.GoReturn(new Go.GoInt(-1)),
    ]),
  });

  // Top-level hoists __ascii_s (loop over s) and forwards to Call_AscMod_peek___gopurs_ascii
  const declTop = new Go.GoFunctionDecl({
    name: symTop,
    params: [new Tuple("s", Go.TypeString.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      Go.rawGo("var sum int64 = 0"),
      new Go.GoForRange("i := int64(0); i < 3; i++", [
        new Go.GoAssign("__cu_s_9", new Go.GoVar("s")),
        Go.rawGo("if uint64(i) < uint64(len(__cu_s_9)) && gopurs_runtime.StringIsCachedASCII(__cu_s_9) { _ = i }"),
        new Go.GoMutate(
          "sum",
          new Go.GoBinOp("+", new Go.GoVar("sum"), new Go.GoCall(refLeaf, [new Go.GoVar("s"), new Go.GoVar("i")])),
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("sum")),
    ]),
  });

  const optDecls = OwnedListLoops.optimizeDecls(baseMeta)([declLeaf, declTop]);
  const fullGo = optDecls.map(printGoDecl).join("\n\n");
  assert.match(
    fullGo,
    /func Call_AscMod_peek___gopurs_ascii\(src string, pos int64\) int64/,
    "must synthesize pure-ASCII ___gopurs_ascii worker without bool flag",
  );
  assert.match(
    fullGo,
    /Call_AscMod_peek___gopurs_ascii\(s, i\)/,
    "ASCII fast branch must call pure-ASCII worker directly",
  );
  assert.match(fullGo, /gopurs_runtime\.StringIsASCIIFast\(s\)/, "entry wrapper must dispatch via StringIsASCIIFast");
  assert.match(fullGo, /== \(byte\(43\)\)/, 'ASCII charAt + == "+" must lower to direct byte comparison (43)');
  assert.match(
    fullGo,
    /int64\(\(__cu_s_2\)\[__cu_i_2\]\)/,
    "ASCII charAt + CharCode must lower to direct byte int64 load",
  );

  // E2E Go execution checking ASCII ("+a"), EOF ("+"), and non-ASCII UTF-8 ("é+")!
  const out = runGoProgram(
    t,
    `package main
import (
	"fmt"
	"gopurs/output/gopurs_runtime"
)
${fullGo}
func main() {
	// "+a": pos 0 -> 1000 ('+'), pos 1 -> 97 ('a'), pos 2 -> -1 (EOF) => 1096
	// "é+": pos 0 -> 233 ('é'), pos 1 -> 1000 ('+'), pos 2 -> -1 (EOF) => 1232
	fmt.Printf("%d %d\\n", Call_AscMod_run("+a"), Call_AscMod_run("é+"))
}
`,
  );
  assert.equal(out, "1096 1232");
});
