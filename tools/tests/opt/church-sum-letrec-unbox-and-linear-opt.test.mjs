// Multi-type unit tests for:
// 1. Gopurs.Ast.ChurchSum (compact slot-sharing layout across Int/Number/String/Boolean/Record/ADT/Array).
// 2. Gopurs.Opt.Linear.LinearLoopRecordState (promoteLinearFieldTemps + fail-closed invariants).
// 3. Gopurs.Opt.Loops.SliceLoopFusion (intervening disjoint sibling-field mutations + fail-closed invariants).
// 4. Gopurs.Opt.Linear.LinearLoopSlices (multi-field update + labelled rollback merge + fail-closed invariants).
import assert from "node:assert/strict";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as ChurchSum from "../../../output/Gopurs.Ast.ChurchSum/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as LinearLoopRecordState from "../../../output/Gopurs.Opt.Linear.LinearLoopRecordState/index.js";
import * as LinearLoopSlices from "../../../output/Gopurs.Opt.Linear.LinearLoopSlices/index.js";
import * as LetRecProductUnbox from "../../../output/Gopurs.Opt.Loops.LetRecProductUnbox/index.js";
import * as SliceLoopFusion from "../../../output/Gopurs.Opt.Loops.SliceLoopFusion/index.js";
import * as CF from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as Syn from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";

const printAll = (decls) => decls.map(printGoDecl).join("\n");

test("ChurchSum.computeLayout shares alignment-ordered slots across mixed Int/Number/String/Boolean/Record/ADT/Array variants", () => {
  const recTy = new Go.TypeRecord([new Tuple("count", Go.TypeInt64.value), new Tuple("ratio", Go.TypeFloat64.value)]);
  const maybeIntTy = new Go.TypeStructValue("Data.Maybe.Maybe", [Go.TypeInt64.value, Go.TypeBool.value]);
  const variants = [
    new Tuple("aInt", Go.TypeInt64.value),
    new Tuple("bNum", Go.TypeFloat64.value),
    new Tuple("cStr", Go.TypeString.value),
    new Tuple("dBool", Go.TypeBool.value),
    new Tuple("eRec", recTy),
    new Tuple("fMaybe", maybeIntTy),
    new Tuple("gArr", new Go.TypeNativeArray(Go.TypeInt64.value)),
  ];
  const mbLayout = ChurchSum.computeLayout(variants);
  assert.ok(mbLayout.value0, "7-variant ChurchSum must produce Just layout");
  const layout = mbLayout.value0;
  // 7 variants => tags 1..7, tag 0 reserved for fallback pointer.
  assert.equal(layout.variants.length, 7);
  assert.equal(layout.variants[0].tag, 1);
  assert.equal(layout.variants[6].tag, 7);
  // Peak demand across variants: at most 1 int64 (aInt, eRec, fMaybe share slot),
  // 1 float64 (bNum, eRec share slot), 1 string (cStr), 1 bool (dBool, fMaybe share slot),
  // 1 Value (gArr boxes into Value slot), plus 1 *gopurs_runtime.Value fallback pointer + 1 uint32 tag.
  const slotStrs = layout.slots.map(Go.goTypeToStr);
  assert.equal(slotStrs.filter((s) => s === "int64").length, 1, "int64 slots must be shared across variants");
  assert.equal(slotStrs.filter((s) => s === "float64").length, 1, "float64 slots must be shared across variants");
  assert.equal(slotStrs.filter((s) => s === "string").length, 1, "string slot allocated once");
  assert.equal(slotStrs.filter((s) => s === "bool").length, 1, "bool slot shared between Boolean and Maybe");
  assert.equal(slotStrs.filter((s) => s === "*gopurs_runtime.Value").length, 1, "exact 1 tag-0 fallback pointer");
  assert.equal(slotStrs.filter((s) => s === "uint32").length, 1, "exact 1 tag uint32 slot");

  // Pure scalar variants (Int, Number, Boolean) must allocate ZERO gopurs_runtime.Value slots.
  const scalarLayout = ChurchSum.computeLayout([
    new Tuple("i", Go.TypeInt64.value),
    new Tuple("n", Go.TypeFloat64.value),
    new Tuple("b", Go.TypeBool.value),
  ]).value0;
  const scalarSlots = scalarLayout.slots.map(Go.goTypeToStr);
  assert.equal(
    scalarSlots.filter((s) => s === "gopurs_runtime.Value").length,
    0,
    "scalar ChurchSum needs no Value slot",
  );

  // Fail closed on < 2 or > 16 variants.
  assert.equal(
    ChurchSum.computeLayout([new Tuple("only", Go.TypeInt64.value)]).value0,
    undefined,
    "< 2 variants must fail closed",
  );
  const seventeen = Array.from({ length: 17 }, (_, i) => new Tuple(`k${i}`, Go.TypeInt64.value));
  assert.equal(ChurchSum.computeLayout(seventeen).value0, undefined, "> 16 variants must fail closed");
});

test("LinearLoopRecordState promotes linear branch field temps in place across mixed types and fails closed on mid-read or post-read", () => {
  const payloadRec = new Go.TypeRecord([
    new Tuple("base", Go.TypeInt64.value),
    new Tuple("rate", Go.TypeFloat64.value),
    new Tuple("label", Go.TypeString.value),
  ]);
  const eitherTy = new Go.TypeStructValue("Data.Either.Either", [Go.TypeInt64.value, payloadRec, Go.TypeBool.value]);
  const stateTy = new Go.TypeRecord([new Tuple("meta", Go.TypeInt64.value), new Tuple("primary", eitherTy)]);

  const makeLoop = (fnName, mode) => {
    const midStmt =
      mode === "mid-reads-field"
        ? new Go.GoAssign("leak", new Go.GoSelector(new Go.GoRecordFieldAccess(new Go.GoVar("st"), "primary"), "V0"))
        : new Go.GoAssign("okRead", new Go.GoSelector(new Go.GoVar("alias"), "V2"));
    const postStmt =
      mode === "post-reads-alias"
        ? new Go.GoMutate(
            "acc_loop",
            new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoSelector(new Go.GoVar("alias"), "V0")),
          )
        : new Go.GoMutate("acc_loop", new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoInt(1)));
    return new Go.GoFunctionDecl({
      name: generated("M")(fnName),
      params: [
        new Tuple("i_loop", Go.TypeInt64.value),
        new Tuple("st_loop", stateTy),
        new Tuple("acc_loop", Go.TypeInt64.value),
      ],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoFor("loop", [
          Go.rawGo("var i int64 = i_loop"),
          Go.rawGo("_ = i"),
          Go.rawGo(`var st ${Go.goTypeToStr(stateTy)} = st_loop`),
          Go.rawGo("_ = st"),
          Go.rawGo("var acc int64 = acc_loop"),
          Go.rawGo("_ = acc"),
          new Go.GoIfElse(
            new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoInt(10)),
            [new Go.GoReturn(new Go.GoVar("acc"))],
            [],
          ),
          Go.rawGo("{"),
          Go.rawGo(`var __t1 ${Go.goTypeToStr(eitherTy)}`),
          new Go.GoIfElse(
            new Go.GoSelector(new Go.GoRecordFieldAccess(new Go.GoVar("st"), "primary"), "V2"),
            [
              new Go.GoMutate(
                "__t1",
                new Go.GoStructValue(
                  "Data.Either.Either",
                  [Go.TypeInt64.value, payloadRec, Go.TypeBool.value],
                  [
                    new Go.GoInt(0),
                    new Go.GoRecordUpdateNative(
                      payloadRec,
                      new Go.GoSelector(new Go.GoRecordFieldAccess(new Go.GoVar("st"), "primary"), "V1"),
                      [
                        new Tuple(
                          "base",
                          new Go.GoBinOp(
                            "+",
                            new Go.GoRecordFieldAccess(
                              new Go.GoSelector(new Go.GoRecordFieldAccess(new Go.GoVar("st"), "primary"), "V1"),
                              "base",
                            ),
                            new Go.GoInt(1),
                          ),
                        ),
                      ],
                    ),
                    Go.rawGo("true"),
                  ],
                ),
              ),
            ],
            [
              new Go.GoMutate(
                "__t1",
                new Go.GoStructValue(
                  "Data.Either.Either",
                  [Go.TypeInt64.value, payloadRec, Go.TypeBool.value],
                  [
                    new Go.GoSelector(new Go.GoRecordFieldAccess(new Go.GoVar("st"), "primary"), "V0"),
                    Go.rawGo(`${Go.goTypeToStr(payloadRec)}{}`),
                    Go.rawGo("false"),
                  ],
                ),
              ),
            ],
          ),
          new Go.GoAssign("alias", new Go.GoVar("__t1")),
          midStmt,
          new Go.GoAssign(
            "st1",
            new Go.GoRecordUpdateNative(stateTy, new Go.GoVar("st"), [
              new Tuple(
                "meta",
                new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("st"), "meta"), new Go.GoInt(1)),
              ),
              new Tuple("primary", new Go.GoVar("alias")),
            ]),
          ),
          new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
          new Go.GoMutate("st_loop", new Go.GoVar("st1")),
          postStmt,
          new Go.GoContinue("loop"),
          Go.rawGo("}"),
        ]),
      ]),
    });
  };

  const outOk = printAll(LinearLoopRecordState.optimizeDecls("M")([makeLoop("Call_M_ok", "ok")]));
  assert.doesNotMatch(outOk, /var __t1 /, "promoted linear field temp must remove var __t1 declaration");
  assert.match(
    outOk,
    /st_loop\.P_primary\.V1\.P_base =/,
    "promoted field must mutate P_primary.V1.P_base directly in place",
  );
  assert.match(outOk, /okRead := st_loop\.P_primary\.V2/, "mid read of alias must redirect to st_loop.P_primary");

  const outMidRead = printAll(
    LinearLoopRecordState.optimizeDecls("M")([makeLoop("Call_M_midRead", "mid-reads-field")]),
  );
  assert.match(outMidRead, /var __t1 /, "mid-statement reading old st_loop.P_primary must fail closed");

  const outPostRead = printAll(
    LinearLoopRecordState.optimizeDecls("M")([makeLoop("Call_M_postRead", "post-reads-alias")]),
  );
  assert.match(outPostRead, /var __t1 /, "post-write read of alias must fail closed");
});

test("SliceLoopFusion skips pure disjoint sibling-field mutations between same-slice loops and fails closed on interfering mutations", () => {
  const makeFn = (fnName, interveningStmt, secondLoopReadsMeta) =>
    new Go.GoFunctionDecl({
      name: generated("M")(fnName),
      params: [
        new Tuple(
          "st",
          new Go.TypeRecord([
            new Tuple("items", new Go.TypeNativeArray(Go.TypeInt64.value)),
            new Tuple("meta", Go.TypeInt64.value),
          ]),
        ),
        new Tuple("newMeta", Go.TypeInt64.value),
      ],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoAssign("valsA", new Go.GoRecordFieldAccess(new Go.GoVar("st"), "items")),
        new Go.GoForRange("iA := range valsA", [
          new Go.GoAssign("eA", new Go.GoPrefixOp("&", new Go.GoIndex(new Go.GoVar("valsA"), new Go.GoVar("iA")))),
          new Go.GoMutate(
            "eA.P_base",
            new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("eA"), "base"), new Go.GoInt(1)),
          ),
        ]),
        interveningStmt,
        new Go.GoAssign("valsB", new Go.GoRecordFieldAccess(new Go.GoVar("st"), "items")),
        new Go.GoForRange("iB := range valsB", [
          new Go.GoAssign("eB", new Go.GoPrefixOp("&", new Go.GoIndex(new Go.GoVar("valsB"), new Go.GoVar("iB")))),
          new Go.GoMutate(
            "eB.P_tax",
            new Go.GoBinOp(
              "+",
              new Go.GoRecordFieldAccess(new Go.GoVar("eB"), "tax"),
              secondLoopReadsMeta ? new Go.GoRecordFieldAccess(new Go.GoVar("st"), "meta") : new Go.GoInt(2),
            ),
          ),
        ]),
        new Go.GoReturn(new Go.GoInt(0)),
      ]),
    });

  const safeOut = printAll(
    SliceLoopFusion.optimizeDecls("M")([
      makeFn("Call_M_safe", new Go.GoMutate("st.P_meta", new Go.GoVar("newMeta")), false),
    ]),
  );
  assert.equal(
    (safeOut.match(/for .* := range /g) ?? []).length,
    1,
    "disjoint sibling mutation must allow fusing both slice loops into 1",
  );
  assert.match(safeOut, /st\.P_meta = newMeta/, "sibling field mutation must be preserved after the fused loop");

  const badSliceMut = printAll(
    SliceLoopFusion.optimizeDecls("M")([
      makeFn("Call_M_badSlice", new Go.GoMutate("st.P_items", new Go.GoVar("newMeta")), false),
    ]),
  );
  assert.equal(
    (badSliceMut.match(/for .* := range /g) ?? []).length,
    2,
    "mutating st.P_items between loops must fail closed",
  );

  const badDepRead = printAll(
    SliceLoopFusion.optimizeDecls("M")([
      makeFn("Call_M_badDep", new Go.GoMutate("st.P_meta", new Go.GoVar("newMeta")), true),
    ]),
  );
  assert.equal(
    (badDepRead.match(/for .* := range /g) ?? []).length,
    2,
    "second loop reading st.P_meta must fail closed",
  );
});

test("LinearLoopSlices optimizes multi-field GoRecordUpdateNative with labelled rollback merge and fails closed on live dead gen", () => {
  const itemTy = new Go.TypeRecord([new Tuple("base", Go.TypeInt64.value), new Tuple("tax", Go.TypeFloat64.value)]);
  const stateTy = new Go.TypeRecord([
    new Tuple("items", new Go.TypeNativeArray(itemTy)),
    new Tuple("meta", Go.TypeInt64.value),
  ]);
  const maybeSliceTy = new Go.TypeStructValue("Data.Maybe.Maybe", [new Go.TypeNativeArray(itemTy), Go.TypeBool.value]);

  const makeFn = (fnName, readDeadGen) =>
    new Go.GoFunctionDecl({
      name: generated("M")(fnName),
      params: [
        new Tuple("i_loop", Go.TypeInt64.value),
        new Tuple("st_loop", stateTy),
        new Tuple("acc_loop", Go.TypeInt64.value),
      ],
      result: Go.TypeInt64.value,
      body: new Go.GoBlock([
        new Go.GoFor("loop", [
          Go.rawGo("var i int64 = i_loop"),
          Go.rawGo("_ = i"),
          Go.rawGo(`var st ${Go.goTypeToStr(stateTy)} = st_loop`),
          Go.rawGo("_ = st"),
          Go.rawGo("var acc int64 = acc_loop"),
          Go.rawGo("_ = acc"),
          new Go.GoIfElse(
            new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoInt(5)),
            [new Go.GoReturn(new Go.GoVar("acc"))],
            [],
          ),
          Go.rawGo("{"),
          new Go.GoAssign(
            "st1",
            new Go.GoRecordUpdateNative(stateTy, new Go.GoVar("st"), [
              new Tuple(
                "items",
                new Go.GoCall(
                  new Go.GoFuncLit(
                    [],
                    [
                      new Go.GoAssign("vals", new Go.GoRecordFieldAccess(new Go.GoVar("st"), "items")),
                      new Go.GoAssign(
                        "out",
                        new Go.GoCall(new Go.GoVar("make"), [
                          Go.rawGo(Go.goTypeToStr(new Go.TypeNativeArray(itemTy))),
                          new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("vals")]),
                        ]),
                      ),
                      new Go.GoForRange("idx, elem := range vals", [
                        new Go.GoAssign("x", new Go.GoVar("elem")),
                        new Go.GoMutate(
                          "out[idx]",
                          new Go.GoRecordUpdateNative(itemTy, new Go.GoVar("x"), [
                            new Tuple(
                              "base",
                              new Go.GoBinOp(
                                "+",
                                new Go.GoRecordFieldAccess(new Go.GoVar("x"), "base"),
                                new Go.GoInt(1),
                              ),
                            ),
                          ]),
                        ),
                      ]),
                    ],
                    new Go.GoVar("out"),
                    new Go.TypeNativeArray(itemTy),
                  ),
                  [],
                ),
              ),
              new Tuple(
                "meta",
                new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("st"), "meta"), new Go.GoInt(1)),
              ),
            ]),
          ),
          new Go.GoAssign(
            "mb",
            new Go.GoCall(
              new Go.GoFuncLit(
                [],
                [
                  new Go.GoAssign("tvals", new Go.GoRecordFieldAccess(new Go.GoVar("st1"), "items")),
                  new Go.GoAssign(
                    "tout",
                    new Go.GoCall(new Go.GoVar("make"), [
                      Go.rawGo(Go.goTypeToStr(new Go.TypeNativeArray(itemTy))),
                      new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("tvals")]),
                    ]),
                  ),
                  new Go.GoAssign("failed", Go.rawGo("false")),
                  new Go.GoForRange("tidx := range tvals", [
                    new Go.GoAssign(
                      "te",
                      new Go.GoPrefixOp("&", new Go.GoIndex(new Go.GoVar("tvals"), new Go.GoVar("tidx"))),
                    ),
                    new Go.GoIfElse(
                      new Go.GoBinOp("==", new Go.GoRecordFieldAccess(new Go.GoVar("te"), "tax"), Go.rawGo("0.0")),
                      [new Go.GoMutate("failed", Go.rawGo("true"))],
                      [
                        new Go.GoAssign(
                          "dst",
                          new Go.GoPrefixOp("&", new Go.GoIndex(new Go.GoVar("tout"), new Go.GoVar("tidx"))),
                        ),
                        new Go.GoMutate("*dst", new Go.GoPrefixOp("*", new Go.GoVar("te"))),
                        new Go.GoMutate(
                          "dst.P_tax",
                          new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("te"), "tax"), Go.rawGo("0.5")),
                        ),
                      ],
                    ),
                  ]),
                  new Go.GoIfElse(
                    new Go.GoVar("failed"),
                    [
                      new Go.GoReturn(
                        new Go.GoStructValue(
                          "Data.Maybe.Maybe",
                          [new Go.TypeNativeArray(itemTy), Go.TypeBool.value],
                          [Go.rawGo("nil"), Go.rawGo("false")],
                        ),
                      ),
                    ],
                    [],
                  ),
                ],
                new Go.GoStructValue(
                  "Data.Maybe.Maybe",
                  [new Go.TypeNativeArray(itemTy), Go.TypeBool.value],
                  [new Go.GoVar("tout"), Go.rawGo("true")],
                ),
                maybeSliceTy,
              ),
              [],
            ),
          ),
          Go.rawGo("_ = mb"),
          Go.rawGo(`var __t9 ${Go.goTypeToStr(stateTy)}`),
          Go.rawGo("{"),
          new Go.GoIfElse(
            new Go.GoSelector(new Go.GoVar("mb"), "V1"),
            [
              new Go.GoMutate(
                "__t9",
                new Go.GoRecordUpdateNative(stateTy, new Go.GoVar("st1"), [
                  new Tuple("items", new Go.GoSelector(new Go.GoVar("mb"), "V0")),
                ]),
              ),
              Go.rawGo("goto end_branch_9"),
            ],
            [],
          ),
          Go.rawGo("}"),
          Go.rawGo("{"),
          new Go.GoMutate("__t9", new Go.GoVar("st1")),
          Go.rawGo("}"),
          Go.rawGo("end_branch_9:"),
          new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
          new Go.GoMutate("st_loop", new Go.GoVar("__t9")),
          new Go.GoMutate(
            "acc_loop",
            new Go.GoBinOp(
              "+",
              new Go.GoVar("acc"),
              readDeadGen
                ? new Go.GoRecordFieldAccess(new Go.GoVar("st"), "meta")
                : new Go.GoRecordFieldAccess(new Go.GoVar("__t9"), "meta"),
            ),
          ),
          new Go.GoContinue("loop"),
          Go.rawGo("}"),
        ]),
      ]),
    });

  const outOk = printAll(LinearLoopSlices.optimizeDecls("M")([makeFn("Call_M_linearOk", false)]));
  assert.match(outOk, /__owned_buf_0/, "multi-field update + labelled rollback must emit owned entry clone");
  assert.match(
    outOk,
    /var __scratch_buf_0 \[32\]float64/,
    "single-field float64 traverse must hoist stack float64 scratch buffer",
  );
  assert.doesNotMatch(outOk, /out := make/, "pointwise map must update in place without per-iteration make");

  const outNeg = printAll(LinearLoopSlices.optimizeDecls("M")([makeFn("Call_M_linearDeadRead", true)]));
  assert.doesNotMatch(outNeg, /__owned_buf_0/, "reading generation-0 st after in-place map must fail closed");
});

test("LetRecProductUnbox keeps concrete closed records intact and preserves ADT leaf types on Tuple unboxing", () => {
  const bufTy = new CF.ADT(
    "Mu.Pure.ChunkList",
    ["Mu", "Pure", "ChunkList"],
    [new CF.ADT("Mu.Token", ["Mu", "Token"], [])],
  );
  const maybeTokTy = new CF.ADT(
    "Data.Maybe.Maybe",
    ["Data", "Maybe", "Maybe"],
    [new CF.ADT("Mu.Token", ["Mu", "Token"], [])],
  );
  const recTy = new CF.Record(new CF.Row([new Tuple("buf", bufTy), new Tuple("last", maybeTokTy)], Nothing.value));
  const loc = (name, lvl) => new Syn.Local(new Just(name), lvl);
  const gvar = (mod, name) => new Syn.Var(new CF.Qualified(new Just(mod), name));
  const recLit = (bufExpr, lastExpr) =>
    new Syn.Lit(new CF.LitRecord([new CF.Prop("buf", bufExpr), new CF.Prop("last", lastExpr)]));
  const stepApp = new Syn.App(loc("go", 0), [
    new Syn.PrimOp(new Syn.Op2(new Syn.OpIntNum(Syn.OpAdd.value), loc("i", 1), new Syn.Lit(new CF.LitInt(1)))),
    recLit(
      new Syn.App(gvar("Mu.Pure", "pushBuf"), [new Syn.Accessor(loc("acc", 2), new Syn.GetProp("buf"))]),
      new Syn.Accessor(loc("acc", 2), new Syn.GetProp("last")),
    ),
  ]);
  const doneBranch = new Syn.Branch(
    [
      new Syn.Pair(
        new Syn.PrimOp(new Syn.Op2(new Syn.OpIntOrd(Syn.OpGte.value), loc("i", 1), new Syn.Lit(new CF.LitInt(10)))),
        new Syn.Accessor(loc("acc", 2), new Syn.GetProp("buf")),
      ),
    ],
    stepApp,
  );
  const buildMod = (accParamTy) => ({
    name: "M",
    bindings: [
      {
        recursive: false,
        bindings: [
          new Tuple(
            "run",
            new Syn.LetRec(
              0,
              [
                new Tuple(
                  "go",
                  new Syn.Typed(
                    new CF.Func([CF.Int.value, accParamTy], bufTy),
                    new Syn.Abs([new Tuple(new Just("i"), 1), new Tuple(new Just("acc"), 2)], doneBranch),
                  ),
                ),
              ],
              new Syn.App(loc("go", 0), [
                new Syn.Lit(new CF.LitInt(0)),
                recLit(gvar("Mu.Pure", "emptyBuf"), gvar("Data.Maybe", "Nothing")),
              ]),
            ),
          ),
        ],
      },
    ],
  });

  // 1. Concrete closed record { buf :: ChunkList Token, last :: Maybe Token } must NOT be split into Any scalars.
  const keptMod = LetRecProductUnbox.optimize(buildMod(recTy));
  const keptGo = keptMod.bindings[0].bindings[0].value1.value1[0].value1;
  const keptArity = keptGo.value1.value0.length;
  assert.equal(keptArity, 2, "concrete closed record parameter must remain a single native record struct (arity 2)");

  // 2. Existential Any parameter carrying { sum :: Int, flag :: Boolean } MUST unbox to concrete Int + Boolean scalars.
  const exRecLit = (s, f) => new Syn.Lit(new CF.LitRecord([new CF.Prop("flag", f), new CF.Prop("sum", s)]));
  const exMod = {
    name: "M",
    bindings: [
      {
        recursive: false,
        bindings: [
          new Tuple(
            "runEx",
            new Syn.LetRec(
              0,
              [
                new Tuple(
                  "go",
                  new Syn.Typed(
                    new CF.Func([CF.Int.value, CF.Any.value], CF.Int.value),
                    new Syn.Abs(
                      [new Tuple(new Just("i"), 1), new Tuple(new Just("acc"), 2)],
                      new Syn.Branch(
                        [
                          new Syn.Pair(
                            new Syn.PrimOp(
                              new Syn.Op2(
                                new Syn.OpIntOrd(Syn.OpGte.value),
                                loc("i", 1),
                                new Syn.Lit(new CF.LitInt(10)),
                              ),
                            ),
                            new Syn.Accessor(loc("acc", 2), new Syn.GetProp("sum")),
                          ),
                        ],
                        new Syn.App(loc("go", 0), [
                          new Syn.PrimOp(
                            new Syn.Op2(new Syn.OpIntNum(Syn.OpAdd.value), loc("i", 1), new Syn.Lit(new CF.LitInt(1))),
                          ),
                          exRecLit(
                            new Syn.PrimOp(
                              new Syn.Op2(
                                new Syn.OpIntNum(Syn.OpAdd.value),
                                new Syn.Accessor(loc("acc", 2), new Syn.GetProp("sum")),
                                loc("i", 1),
                              ),
                            ),
                            new Syn.Lit(new CF.LitBoolean(true)),
                          ),
                        ]),
                      ),
                    ),
                  ),
                ),
              ],
              new Syn.App(loc("go", 0), [
                new Syn.Lit(new CF.LitInt(0)),
                exRecLit(new Syn.Lit(new CF.LitInt(0)), new Syn.Lit(new CF.LitBoolean(false))),
              ]),
            ),
          ),
        ],
      },
    ],
  };
  const unboxedMod = LetRecProductUnbox.optimize(exMod);
  const unboxedGo = unboxedMod.bindings[0].bindings[0].value1.value1[0].value1;
  assert.equal(
    unboxedGo.value1.value0.length,
    3,
    "existential Any record parameter must unbox to 3 params (i, flag, sum)",
  );
  assert.equal(unboxedGo.value0.value0[1], CF.Boolean.value, "flag leaf must infer Boolean");
  assert.equal(unboxedGo.value0.value0[2], CF.Int.value, "sum leaf must infer Int");

  // 3. Tuple (ChunkList Token) Int MUST unbox to 3 params AND preserve the concrete ChunkList Token ADT type (not Any).
  const tupleQual = new CF.Qualified(new Just("Data.Tuple"), "Tuple");
  const tupleTy = new CF.ADT("Data.Tuple.Tuple", ["Data", "Tuple", "Tuple"], [bufTy, CF.Int.value]);
  const mkTuple = (a, b) =>
    new Syn.CtorSaturated(tupleQual, CF.ProductType.value, "Tuple", "Tuple", [
      new Tuple("value0", a),
      new Tuple("value1", b),
    ]);
  const getTuple = (idx) => new Syn.GetCtorField(tupleQual, CF.ProductType.value, "Tuple", "Tuple", `value${idx}`, idx);
  const tupleMod = {
    name: "M",
    bindings: [
      {
        recursive: false,
        bindings: [
          new Tuple(
            "runTup",
            new Syn.LetRec(
              0,
              [
                new Tuple(
                  "go",
                  new Syn.Typed(
                    new CF.Func([CF.Int.value, tupleTy], CF.Int.value),
                    new Syn.Abs(
                      [new Tuple(new Just("i"), 1), new Tuple(new Just("acc"), 2)],
                      new Syn.Branch(
                        [
                          new Syn.Pair(
                            new Syn.PrimOp(
                              new Syn.Op2(
                                new Syn.OpIntOrd(Syn.OpGte.value),
                                loc("i", 1),
                                new Syn.Lit(new CF.LitInt(10)),
                              ),
                            ),
                            new Syn.Accessor(loc("acc", 2), getTuple(1)),
                          ),
                        ],
                        new Syn.App(loc("go", 0), [
                          new Syn.PrimOp(
                            new Syn.Op2(new Syn.OpIntNum(Syn.OpAdd.value), loc("i", 1), new Syn.Lit(new CF.LitInt(1))),
                          ),
                          mkTuple(
                            new Syn.App(gvar("Mu.Pure", "pushBuf"), [new Syn.Accessor(loc("acc", 2), getTuple(0))]),
                            new Syn.PrimOp(
                              new Syn.Op2(
                                new Syn.OpIntNum(Syn.OpAdd.value),
                                new Syn.Accessor(loc("acc", 2), getTuple(1)),
                                loc("i", 1),
                              ),
                            ),
                          ),
                        ]),
                      ),
                    ),
                  ),
                ),
              ],
              new Syn.App(loc("go", 0), [
                new Syn.Lit(new CF.LitInt(0)),
                mkTuple(gvar("Mu.Pure", "emptyBuf"), new Syn.Lit(new CF.LitInt(0))),
              ]),
            ),
          ),
        ],
      },
    ],
  };
  const unboxedTupleMod = LetRecProductUnbox.optimize(tupleMod);
  const unboxedTupleGo = unboxedTupleMod.bindings[0].bindings[0].value1.value1[0].value1;
  assert.equal(unboxedTupleGo.value1.value0.length, 3, "Tuple parameter must unbox to 3 params");
  assert.equal(
    unboxedTupleGo.value0.value0[1].value0,
    "Mu.Pure.ChunkList",
    "ADT leaf type must be preserved (never downgraded to Any)",
  );
  assert.equal(unboxedTupleGo.value0.value0[2], CF.Int.value, "Int leaf must remain Int");

  // 4. Specialized non-Tuple ProductCtor (e.g. CatQueue { match :: String, pos :: Int })
  //    whose leaf cannot be concretely inferred (e.g. polymorphic Nil) must fail closed
  //    rather than downgrading leaves to Any (which triggers O(N) Rebox_* per iteration).
  const itemRecTy = new CF.Record(
    new CF.Row([new Tuple("match", CF.String.value), new Tuple("pos", CF.Int.value)], Nothing.value),
  );
  const catQueueTy = new CF.ADT("Data.CatQueue.CatQueue", ["Data", "CatQueue", "CatQueue"], [itemRecTy]);
  const listRecTy = new CF.ADT("Data.List.Types.List", ["Data", "List", "Types", "List"], [itemRecTy]);
  const cqQual = new CF.Qualified(new Just("Data.CatQueue"), "CatQueue");
  const mkCQ = (f, r) =>
    new Syn.CtorSaturated(cqQual, CF.ProductType.value, "CatQueue", "CatQueue", [
      new Tuple("value0", f),
      new Tuple("value1", r),
    ]);
  const getCQ = (idx) => new Syn.GetCtorField(cqQual, CF.ProductType.value, "CatQueue", "CatQueue", `value${idx}`, idx);
  const buildCQMod = (accParamTy, wrapCtorTyped) => {
    const stepCtor = mkCQ(
      new Syn.Accessor(loc("acc", 2), getCQ(0)),
      new Syn.Typed(
        listRecTy,
        new Syn.App(gvar("Data.List.Types", "Cons"), [loc("i", 1), new Syn.Accessor(loc("acc", 2), getCQ(1))]),
      ),
    );
    const taggedStep = wrapCtorTyped ? new Syn.Typed(catQueueTy, stepCtor) : stepCtor;
    const goAbs = new Syn.Abs(
      [new Tuple(new Just("i"), 1), new Tuple(new Just("acc"), 2)],
      new Syn.Branch(
        [
          new Syn.Pair(
            new Syn.PrimOp(new Syn.Op2(new Syn.OpIntOrd(Syn.OpGte.value), loc("i", 1), new Syn.Lit(new CF.LitInt(10)))),
            loc("acc", 2),
          ),
        ],
        new Syn.Let(
          new Just("next"),
          3,
          taggedStep,
          new Syn.App(loc("go", 0), [
            new Syn.PrimOp(new Syn.Op2(new Syn.OpIntNum(Syn.OpAdd.value), loc("i", 1), new Syn.Lit(new CF.LitInt(1)))),
            loc("next", 3),
          ]),
        ),
      ),
    );
    const goRhs = accParamTy ? new Syn.Typed(new CF.Func([CF.Int.value, accParamTy], catQueueTy), goAbs) : goAbs;
    return {
      name: "M",
      bindings: [
        {
          recursive: false,
          bindings: [
            new Tuple(
              "runCQ",
              new Syn.LetRec(
                0,
                [new Tuple("go", goRhs)],
                new Syn.App(loc("go", 0), [
                  new Syn.Lit(new CF.LitInt(0)),
                  mkCQ(gvar("Data.List.Types", "Nil"), gvar("Data.List.Types", "Nil")),
                ]),
              ),
            ),
          ],
        },
      ],
    };
  };
  const keptCQTyped = LetRecProductUnbox.optimize(buildCQMod(catQueueTy, false));
  assert.equal(
    keptCQTyped.bindings[0].bindings[0].value1.value1[0].value1.value1.value0.length,
    2,
    "specialized CatQueue with uninferred Nil leaf must NOT unbox into Any leaves",
  );
  const keptCQUntypedAbs = LetRecProductUnbox.optimize(buildCQMod(null, true));
  assert.equal(
    keptCQUntypedAbs.bindings[0].bindings[0].value1.value1[0].value1.value0.length,
    2,
    "untyped LetRec carrying Typed CatQueue at call sites must also fail closed when a leaf is Any",
  );

  // 5. Custom ProductCtor (Point Int Number) passed through Let bindings with all concrete leaves MUST still unbox.
  const pointTy = new CF.ADT("M.Point", ["M", "Point"], []);
  const ptQual = new CF.Qualified(new Just("M"), "Point");
  const mkPt = (x, y) =>
    new Syn.CtorSaturated(ptQual, CF.ProductType.value, "Point", "Point", [
      new Tuple("value0", x),
      new Tuple("value1", y),
    ]);
  const getPt = (idx) => new Syn.GetCtorField(ptQual, CF.ProductType.value, "Point", "Point", `value${idx}`, idx);
  const pointMod = {
    name: "M",
    bindings: [
      {
        recursive: false,
        bindings: [
          new Tuple(
            "runPt",
            new Syn.LetRec(
              0,
              [
                new Tuple(
                  "go",
                  new Syn.Typed(
                    new CF.Func([CF.Int.value, pointTy], CF.Number.value),
                    new Syn.Abs(
                      [new Tuple(new Just("i"), 1), new Tuple(new Just("p"), 2)],
                      new Syn.Branch(
                        [
                          new Syn.Pair(
                            new Syn.PrimOp(
                              new Syn.Op2(
                                new Syn.OpIntOrd(Syn.OpGte.value),
                                loc("i", 1),
                                new Syn.Lit(new CF.LitInt(5)),
                              ),
                            ),
                            new Syn.Accessor(loc("p", 2), getPt(1)),
                          ),
                        ],
                        new Syn.Let(
                          new Just("next"),
                          3,
                          mkPt(
                            new Syn.PrimOp(
                              new Syn.Op2(
                                new Syn.OpIntNum(Syn.OpAdd.value),
                                new Syn.Accessor(loc("p", 2), getPt(0)),
                                loc("i", 1),
                              ),
                            ),
                            new Syn.PrimOp(
                              new Syn.Op2(
                                new Syn.OpNumberNum(Syn.OpAdd.value),
                                new Syn.Accessor(loc("p", 2), getPt(1)),
                                new Syn.Lit(new CF.LitNumber(0.5)),
                              ),
                            ),
                          ),
                          new Syn.App(loc("go", 0), [
                            new Syn.PrimOp(
                              new Syn.Op2(
                                new Syn.OpIntNum(Syn.OpAdd.value),
                                loc("i", 1),
                                new Syn.Lit(new CF.LitInt(1)),
                              ),
                            ),
                            loc("next", 3),
                          ]),
                        ),
                      ),
                    ),
                  ),
                ),
              ],
              new Syn.Let(
                new Just("p0"),
                4,
                mkPt(new Syn.Lit(new CF.LitInt(0)), new Syn.Lit(new CF.LitNumber(0.0))),
                new Syn.App(loc("go", 0), [new Syn.Lit(new CF.LitInt(0)), loc("p0", 4)]),
              ),
            ),
          ),
        ],
      },
    ],
  };
  const unboxedPtMod = LetRecProductUnbox.optimize(pointMod);
  const unboxedPtGo = unboxedPtMod.bindings[0].bindings[0].value1.value1[0].value1;
  assert.equal(unboxedPtGo.value1.value0.length, 3, "concrete custom ProductCtor via Let must unbox to 3 params");
  assert.equal(unboxedPtGo.value0.value0[1], CF.Int.value, "Point leaf 0 must infer Int through Let");
  assert.equal(unboxedPtGo.value0.value0[2], CF.Number.value, "Point leaf 1 must infer Number through Let");
});
