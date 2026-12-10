import assert from "node:assert/strict";
import test from "node:test";
import { empty as emptyMap } from "../../../output/Data.Map/index.js";
import * as DataMaybe from "../../../output/Data.Maybe/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import * as DataTuple from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as CodeGen from "../../../output/Gopurs.Codegen.CodeGen/index.js";
import * as AdtMicroOpts from "../../../output/Gopurs.Opt.Calls.AdtMicroOpts/index.js";
import * as OwnedListLoops from "../../../output/Gopurs.Opt.Linear.OwnedListLoops/index.js";
import * as AsciiVersion from "../../../output/Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
import * as SlabLoops from "../../../output/Gopurs.Opt.Linear.SlabLoops/index.js";
import * as Int32Loops from "../../../output/Gopurs.Opt.Loops.Int32Loops/index.js";
import * as SimdLoops from "../../../output/Gopurs.Opt.Loops.SimdLoops/index.js";
import * as CoreFn from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as Syntax from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const { Just } = DataMaybe;
const { Tuple } = DataTuple;

const baseMetadata = withReboxFields({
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

function mkMod(name, bindings) {
  return {
    name,
    bindings,
    comments: [],
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    dataTypes: emptyMap,
    dataDecls: [],
    classDecls: [],
    foreign: emptyMap,
    implementations: emptyMap,
    directives: emptyMap,
  };
}

function rtCall(name, args) {
  return new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name), args);
}

function sym(name) {
  return GoSymbol.generated("TestMod")(name);
}

function symRef(name) {
  return new Go.GoRef(new GoSymbol.SymbolReference(sym(name)));
}

function makeDecl(name, params, result, body) {
  return new Go.GoFunctionDecl({ name: sym(name), params, result, body });
}

function e(syn) {
  return new NeutralExpr(syn);
}

function typed(ty, x) {
  return e(new Syntax.Typed(ty, x));
}

function local(name, lvl) {
  return e(new Syntax.Local(new Just(name), lvl));
}

function litInt(n) {
  return typed(CoreFn.Int.value, e(new Syntax.Lit(new CoreFn.LitInt(n))));
}

function ordOp(opCtor, ordCtor, a, b) {
  return typed(CoreFn.Boolean.value, e(new Syntax.PrimOp(new Syntax.Op2(new opCtor(ordCtor.value), a, b))));
}

test("ControlExprs collapses total-order trichotomy to min/max, 2-way, or 3-way without Fail, and fails closed on Float64", () => {
  const x = local("x", 0);
  const y = local("y", 1);

  const minFn = typed(
    new CoreFn.Func([CoreFn.Int.value, CoreFn.Int.value], CoreFn.Int.value),
    e(
      new Syntax.Abs(
        [new Tuple(new Just("x"), 0), new Tuple(new Just("y"), 1)],
        e(
          new Syntax.Branch(
            [
              new Syntax.Pair(ordOp(Syntax.OpIntOrd, Syntax.OpLt, x, y), x),
              new Syntax.Pair(ordOp(Syntax.OpIntOrd, Syntax.OpEq, x, y), x),
              new Syntax.Pair(ordOp(Syntax.OpIntOrd, Syntax.OpGt, x, y), y),
            ],
            e(new Syntax.Fail("Failed pattern match")),
          ),
        ),
      ),
    ),
  );

  const cmp3Fn = typed(
    new CoreFn.Func([CoreFn.Int.value, CoreFn.Int.value], CoreFn.Int.value),
    e(
      new Syntax.Abs(
        [new Tuple(new Just("x"), 0), new Tuple(new Just("y"), 1)],
        e(
          new Syntax.Branch(
            [
              new Syntax.Pair(ordOp(Syntax.OpIntOrd, Syntax.OpLt, x, y), litInt(-1)),
              new Syntax.Pair(ordOp(Syntax.OpIntOrd, Syntax.OpEq, x, y), litInt(0)),
              new Syntax.Pair(ordOp(Syntax.OpIntOrd, Syntax.OpGt, x, y), litInt(1)),
            ],
            e(new Syntax.Fail("Failed pattern match")),
          ),
        ),
      ),
    ),
  );

  const floatMinFn = typed(
    new CoreFn.Func([CoreFn.Number.value, CoreFn.Number.value], CoreFn.Number.value),
    e(
      new Syntax.Abs(
        [new Tuple(new Just("x"), 0), new Tuple(new Just("y"), 1)],
        e(
          new Syntax.Branch(
            [
              new Syntax.Pair(ordOp(Syntax.OpNumberOrd, Syntax.OpLt, x, y), x),
              new Syntax.Pair(ordOp(Syntax.OpNumberOrd, Syntax.OpEq, x, y), x),
              new Syntax.Pair(ordOp(Syntax.OpNumberOrd, Syntax.OpGt, x, y), y),
            ],
            e(new Syntax.Fail("Failed pattern match")),
          ),
        ),
      ),
    ),
  );

  const minPlusOneFn = typed(
    new CoreFn.Func([CoreFn.Int.value, CoreFn.Int.value], CoreFn.Int.value),
    e(
      new Syntax.Abs(
        [new Tuple(new Just("x"), 0), new Tuple(new Just("y"), 1)],
        e(
          new Syntax.Branch(
            [
              new Syntax.Pair(
                ordOp(Syntax.OpIntOrd, Syntax.OpLt, x, y),
                typed(
                  CoreFn.Int.value,
                  e(new Syntax.PrimOp(new Syntax.Op2(new Syntax.OpIntNum(Syntax.OpAdd.value), litInt(1), x))),
                ),
              ),
              new Syntax.Pair(
                ordOp(Syntax.OpIntOrd, Syntax.OpEq, x, y),
                typed(
                  CoreFn.Int.value,
                  e(new Syntax.PrimOp(new Syntax.Op2(new Syntax.OpIntNum(Syntax.OpAdd.value), litInt(1), x))),
                ),
              ),
              new Syntax.Pair(
                ordOp(Syntax.OpIntOrd, Syntax.OpGt, x, y),
                typed(
                  CoreFn.Int.value,
                  e(new Syntax.PrimOp(new Syntax.Op2(new Syntax.OpIntNum(Syntax.OpAdd.value), litInt(1), y))),
                ),
              ),
            ],
            e(new Syntax.Fail("Failed pattern match")),
          ),
        ),
      ),
    ),
  );

  const code = CodeGen.translate(baseMetadata)(
    mkMod("TriOrd", [
      { recursive: false, bindings: [new Tuple("myMin", minFn)] },
      { recursive: false, bindings: [new Tuple("myMinPlus1", minPlusOneFn)] },
      { recursive: false, bindings: [new Tuple("myCmp", cmp3Fn)] },
      { recursive: false, bindings: [new Tuple("myFMin", floatMinFn)] },
    ]),
  );

  const minDecl = code.slice(code.indexOf("func Call_TriOrd_myMin("), code.indexOf("func Call_TriOrd_myMinPlus1("));
  const minPlus1Decl = code.slice(
    code.indexOf("func Call_TriOrd_myMinPlus1("),
    code.indexOf("func Call_TriOrd_myCmp("),
  );
  const cmpDecl = code.slice(code.indexOf("func Call_TriOrd_myCmp("), code.indexOf("func Call_TriOrd_myFMin("));
  const fMinDecl = code.slice(code.indexOf("func Call_TriOrd_myFMin("));

  assert.match(minDecl, /return min\(x_0, y_1\)/, "Int trichotomy min must emit Go builtin min(x, y)");
  assert.match(
    minPlus1Decl,
    /return gopurs_runtime\.IntAdd\(int64\(1\), min\(x_0, y_1\)\)/,
    "shared pure wrapper around trichotomy min must lift to branchless IntAdd(1, min(x, y))",
  );
  assert.doesNotMatch(minDecl, /gopurs_runtime\.Fail/, "Int trichotomy min must omit unreachable Fail");
  assert.doesNotMatch(cmpDecl, /gopurs_runtime\.Fail/, "Int 3-way trichotomy must omit unreachable Fail");
  assert.doesNotMatch(cmpDecl, />/, "Int 3-way trichotomy must eliminate 3rd comparison");
  assert.match(fMinDecl, /gopurs_runtime\.Fail/, "Float64 trichotomy must fail closed due to NaN");
});

test("SimdLoops follows flat safeIndex local aliases for AXPY float64 vectorization", () => {
  const axpyLoop = new Go.GoFor("axpy_f0", [
    Go.rawGo("var j int64 = j_loop"),
    Go.rawGo("var n int64 = n_loop"),
    Go.rawGo("var a float64 = a_loop"),
    Go.rawGo("{"),
    new Go.GoIfElse(
      new Go.GoBinOp(">=", new Go.GoVar("j"), new Go.GoVar("n")),
      [new Go.GoReturn(new Go.GoCall(symRef("Get_Data_Unit_unit"), []))],
      [],
    ),
    Go.rawGo("}"),
    Go.rawGo("{"),
    Go.rawGo("var old float64"),
    new Go.GoMutate("old", Go.rawGo("dst[j]")),
    new Go.GoAssign(
      "arrayIndex_res_1",
      new Go.GoStructValue(
        "Data.Maybe.Maybe",
        [Go.TypeFloat64.value, Go.TypeBool.value],
        [new Go.GoIndex(new Go.GoVar("src"), new Go.GoVar("j")), Go.rawGo("true")],
      ),
    ),
    new Go.GoAssign("__local_var_1", new Go.GoVar("arrayIndex_res_1")),
    Go.rawGo("var t float64"),
    new Go.GoMutate(
      "t",
      new Go.GoBinOp(
        "+",
        new Go.GoVar("old"),
        new Go.GoBinOp("*", new Go.GoVar("a"), new Go.GoStructAccess(new Go.GoVar("__local_var_1"), "V0")),
      ),
    ),
    new Go.GoMutate("dst[j]", new Go.GoVar("t")),
    new Go.GoMutate("j_loop", new Go.GoBinOp("+", new Go.GoVar("j"), new Go.GoInt(1))),
    new Go.GoMutate("n_loop", new Go.GoVar("n")),
    new Go.GoMutate("a_loop", new Go.GoVar("a")),
    new Go.GoContinue("axpy_f0"),
    Go.rawGo("}"),
  ]);

  const fn = makeDecl(
    "Exec_TestMod_axpyAlias",
    [
      new DataTuple.Tuple("src", new Go.TypeNativeArray(Go.TypeFloat64.value)),
      new DataTuple.Tuple("dst", new Go.TypeNativeArray(Go.TypeFloat64.value)),
      new DataTuple.Tuple("a_loop", Go.TypeFloat64.value),
      new DataTuple.Tuple("n_loop", Go.TypeInt64.value),
      new DataTuple.Tuple("j_loop", Go.TypeInt64.value),
    ],
    Go.TypeValue.value,
    axpyLoop,
  );

  const [out] = SimdLoops.optimizeDecls("TestMod")([fn]);
  const text = printGoDecl(out);
  assert.match(text, /gopurs_runtime\.AxpyFloat64/, "SimdLoops must follow __local_var_1 := arrayIndex_res_1 alias");
});

test("STArrayLoops proves int32 pokes through IntDivPos64, >>, and Fail, and fails closed on non-kind-stable calls", () => {
  const mkLoop = (valExpr, extraStmt = []) =>
    new Go.GoFor("lp", [
      Go.rawGo("var i int64 = i_loop"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
        [new Go.GoReturn(new Go.GoVar("i"))],
        [],
      ),
      ...extraStmt,
      new Go.GoAssign("cell", Go.rawGo("int64(__stPoSl_0[i])")),
      new Go.GoAssign("__stPoIdx_0", new Go.GoVar("i")),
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

  // Positive: IntDivPos64(IntAdd(i, 1), 9) is guaranteed int32 -> stays in int32 fast loop (no promotion).
  const divPosDecl = makeDecl(
    "divPos",
    [],
    Go.TypeInt64.value,
    new Go.GoBlock([
      mkLoop(rtCall("IntDivPos64", [rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)]), new Go.GoInt(9)])),
    ]),
  );
  // Negative: opaque external call inside loop fails bodyIsKindStable -> no fast loop at all.
  const opaqueDecl = makeDecl(
    "opaque",
    [],
    Go.TypeInt64.value,
    new Go.GoBlock([
      mkLoop(rtCall("IntDiv", [new Go.GoVar("i"), new Go.GoVar("d")]), [
        new Go.GoMutate("_", new Go.GoCall(new Go.GoVar("externalMutate"), [new Go.GoVar("arr")])),
      ]),
    ]),
  );

  // Negative: outer loop passing hoisted int32 array to helper call must NOT promote it to int64.
  const helperDecl = makeDecl(
    "Exec_TestMod_innerRead",
    [new Tuple("arr", Go.TypeValue.value)],
    Go.TypeInt64.value,
    new Go.GoBlock([new Go.GoReturn(new Go.GoInt(0))]),
  );
  const outerPassDecl = makeDecl(
    "outerPass",
    [],
    Go.TypeInt64.value,
    new Go.GoBlock([mkLoop(new Go.GoCall(symRef("Exec_TestMod_innerRead"), [new Go.GoVar("arr")]))]),
  );

  const [divOut, opaqueOut, , outerOut] = STArrayLoops.optimizeDecls("TestMod")([
    divPosDecl,
    opaqueDecl,
    helperDecl,
    outerPassDecl,
  ]);
  const divText = printGoExpr(divOut.value0.body);
  const opaqueText = printGoExpr(opaqueOut.value0.body);
  const outerText = printGoExpr(outerOut.value0.body);

  assert.match(divText, /if len\(__st_sl_lp_0\) > 0/, "IntDivPos64 of int32 stays in int32 fast loop");
  assert.doesNotMatch(divText, /STArrayEnsureInt64s/, "IntDivPos64 of int32 must not promote to int64");
  assert.doesNotMatch(
    opaqueText,
    /STArrayEnsureInt64s|if len\(__st_sl_lp_0\) > 0/,
    "loop with opaque call must fail closed",
  );
  assert.doesNotMatch(
    outerText,
    /STArrayEnsureInt64s/,
    "outer loop passing int32 STArray to inner helper must not promote it to int64",
  );
});

test("AdtMicroOpts injects O(1) pointer-identity fast path before inlined reflexive ADT Eq switches and fails closed on non-Eq", () => {
  const eqTree = makeDecl(
    "Call_TestMod_eqTree___eq",
    [new Tuple("x", Go.TypeValue.value), new Tuple("y", Go.TypeValue.value)],
    Go.TypeBool.value,
    new Go.GoBlock([
      new Go.GoIfElse(
        Go.rawGo("(x.Type == 9 && x.IntVal == 111)"),
        [new Go.GoReturn(Go.rawGo("(y.Type == 9 && y.IntVal == 111)"))],
        [],
      ),
      new Go.GoReturn(
        new Go.GoBinOp(
          "&&",
          Go.rawGo("(x.Type == 9 && x.IntVal == 222)"),
          new Go.GoCall(symRef("Call_TestMod_eqTree___eq"), [
            new Go.GoConstructorAccess(new Go.GoVar("x"), sym("Constructor_TestMod_Node"), [], 0, true),
            new Go.GoConstructorAccess(new Go.GoVar("y"), sym("Constructor_TestMod_Node"), [], 0, true),
          ]),
        ),
      ),
    ]),
  );

  const inlinedCaller = makeDecl(
    "Call_TestMod_mkAlt",
    [new Tuple("a", Go.TypeValue.value), new Tuple("b", Go.TypeValue.value)],
    Go.TypeBool.value,
    new Go.GoBlock([
      Go.rawGo("var __t1 bool"),
      Go.rawGo("if a.Type == 9 {"),
      Go.rawGo("switch a.IntVal {"),
      Go.rawGo("case 111:"),
      new Go.GoMutate("__t1", Go.rawGo("(b.Type == 9 && b.IntVal == 111)")),
      Go.rawGo("goto end_branch_1"),
      Go.rawGo("case 222:"),
      new Go.GoMutate(
        "__t1",
        new Go.GoBinOp(
          "&&",
          Go.rawGo("(b.Type == 9 && b.IntVal == 222)"),
          new Go.GoCall(symRef("Call_TestMod_eqTree___eq"), [
            new Go.GoConstructorAccess(new Go.GoVar("a"), sym("Constructor_TestMod_Node"), [], 0, true),
            new Go.GoConstructorAccess(new Go.GoVar("b"), sym("Constructor_TestMod_Node"), [], 0, true),
          ]),
        ),
      ),
      Go.rawGo("goto end_branch_1"),
      Go.rawGo("} }"),
      Go.rawGo("{"),
      new Go.GoMutate(
        "__t1",
        new Go.GoBinOp(
          "&&",
          Go.rawGo("(a.Type == 9 && a.IntVal == 333)"),
          Go.rawGo("(b.Type == 9 && b.IntVal == 333)"),
        ),
      ),
      Go.rawGo("}"),
      Go.rawGo("end_branch_1:"),
      new Go.GoReturn(new Go.GoVar("__t1")),
    ]),
  );

  const nonEqCaller = makeDecl(
    "Call_TestMod_nonEq",
    [new Tuple("a", Go.TypeValue.value), new Tuple("b", Go.TypeValue.value)],
    Go.TypeBool.value,
    new Go.GoBlock([
      Go.rawGo("var __t2 bool"),
      Go.rawGo("if a.Type == 9 {"),
      Go.rawGo("switch a.IntVal {"),
      Go.rawGo("case 111:"),
      new Go.GoMutate("__t2", Go.rawGo("(b.Type == 9 && b.IntVal == 111)")),
      Go.rawGo("goto end_branch_2"),
      Go.rawGo("case 222:"),
      new Go.GoMutate("__t2", Go.rawGo("(b.Type == 9 && b.IntVal == 222)")),
      Go.rawGo("goto end_branch_2"),
      Go.rawGo("} }"),
      Go.rawGo("{"),
      new Go.GoMutate("__t2", Go.rawGo("true")),
      Go.rawGo("}"),
      Go.rawGo("end_branch_2:"),
      new Go.GoReturn(new Go.GoVar("__t2")),
    ]),
  );

  const out = AdtMicroOpts.optimizeDecls("TestMod")([eqTree, inlinedCaller, nonEqCaller]);
  const inlinedText = printGoDecl(out[1]);
  const nonEqText = printGoDecl(out[2]);

  assert.match(
    inlinedText,
    /a\.Type == 9 && b\.Type == 9 && a\.IntVal == b\.IntVal && a\.UnsafePtr == b\.UnsafePtr/,
    "inlined reflexive Eq switch must get pointer-identity fast path",
  );
  assert.doesNotMatch(nonEqText, /UnsafePtr ==/, "non-Eq branch must fail closed");
});

test("AsciiVersion lowers ordered 1-byte ASCII comparisons (<, <=, >, >=) to byte ops and unboxes byte Maybe", () => {
  const fn = makeDecl(
    "Call_TestMod_isDigitLoop",
    [new Tuple("s", Go.TypeString.value), new Tuple("i", Go.TypeInt64.value)],
    Go.TypeBool.value,
    new Go.GoBlock([
      Go.rawGo("__ascii_s := gopurs_runtime.StringIsASCIIFast(s)"),
      Go.rawGo("_ = __ascii_s"),
      new Go.GoFor("lp", [
        Go.rawGo("var __cu_c_1 string"),
        Go.rawGo("var __cu_ok_1 bool"),
        Go.rawGo(
          "if __ascii_s { if uint64(i) < uint64(len(s)) { __cu_c_1 = s[i:i+1]; __cu_ok_1 = true } } else { __cu_c_1, __cu_ok_1 = gopurs_runtime.StringCharAtCU(i, s) }",
        ),
        new Go.GoAssign(
          "ch",
          new Go.GoStructValue(
            "Data.Maybe.Maybe",
            [Go.TypeString.value, Go.TypeBool.value],
            [new Go.GoVar("__cu_c_1"), new Go.GoVar("__cu_ok_1")],
          ),
        ),
        new Go.GoIfElse(
          new Go.GoBinOp(
            "&&",
            new Go.GoSelector(new Go.GoVar("ch"), "V1"),
            new Go.GoBinOp(
              "&&",
              new Go.GoBinOp(">=", new Go.GoSelector(new Go.GoVar("ch"), "V0"), new Go.GoString("0")),
              new Go.GoBinOp("<=", new Go.GoSelector(new Go.GoVar("ch"), "V0"), new Go.GoString("9")),
            ),
          ),
          [new Go.GoReturn(Go.rawGo("true"))],
          [new Go.GoReturn(Go.rawGo("false"))],
        ),
      ]),
    ]),
  );

  const [out] = AsciiVersion.versionAsciiLoops([fn]);
  const text = printGoDecl(out);
  assert.match(text, /var __cu_c_1 byte/, "ordered ASCII comparisons must unlock byte Maybe unboxing");
  assert.match(text, /\(__cu_c_1\) >= \(byte\(48\)\)/, ">= '0' must lower to byte(48)");
  assert.match(text, /\(__cu_c_1\) <= \(byte\(57\)\)/, "<= '9' must lower to byte(57)");
});

test("OwnedListLoops FifoQueue inlines leading head and single-use queue aliases and fails closed on multi-use queue alias", () => {
  const consSym = GoSymbol.generated("Data_List_Types")("Constructor_Data_List_Types_Cons");
  const revRef = new Go.GoRef(
    new GoSymbol.SymbolReference(GoSymbol.generated("Data_List")("___gopurs_list_reverse_int64")),
  );
  const consIntTy = new Go.TypeStructPointer({
    baseStructName: "Constructor_Data_List_Types_Cons",
    fullName: "Constructor_Data_List_Types_Cons",
    structName: "Constructor_Data_List_Types_Cons",
    symbol: consSym,
    fullPath: Go.structTypeName("Constructor_Data_List_Types_Cons")([Go.TypeInt64.value]),
    typeArgs: [Go.TypeInt64.value],
  });
  const consIntPtr = "*Constructor_Data_List_Types_Cons[int64]";
  const qRecTy = new Go.TypeRecord([new Tuple("back", consIntTy), new Tuple("front", consIntTy)]);
  const stateRecTy = new Go.TypeRecord([new Tuple("acc", Go.TypeInt64.value), new Tuple("q", qRecTy)]);
  const qStructStr = Go.goTypeToStr(qRecTy);
  const qAliasMeta = { ...baseMetadata, sharedRecords: emptyMap };

  const mkArm = (headExpr, nextQExpr, multiUseQ) => [
    new Go.GoAssign("h", headExpr),
    new Go.GoMutate("_", new Go.GoVar("h")),
    new Go.GoAssign("q1", nextQExpr),
    new Go.GoMutate("_", new Go.GoVar("q1")),
    ...(multiUseQ ? [new Go.GoAssign("leak", new Go.GoVar("q1")), new Go.GoMutate("_", new Go.GoVar("leak"))] : []),
    new Go.GoAssign(
      "res",
      new Go.GoCall(
        new Go.GoFuncLit(
          [],
          [
            new Go.GoAssign(
              "st",
              new Go.GoRecordDict(stateRecTy, [
                new Tuple("acc", new Go.GoVar("acc")),
                new Tuple("q", new Go.GoVar("q1")),
              ]),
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
                        "back",
                        new Go.GoConstructor(
                          "1358893437",
                          consSym,
                          [Go.TypeInt64.value],
                          [
                            Go.rawGo("h + k + 1"),
                            new Go.GoRecordFieldAccess(new Go.GoRecordFieldAccess(new Go.GoVar("snap"), "q"), "back"),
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
      new Go.GoBinOp("+", new Go.GoRecordFieldAccess(new Go.GoVar("res"), "acc"), new Go.GoVar("h")),
    ),
    new Go.GoContinue("qloop"),
  ];

  const mkLoop = (multiUseQ) =>
    new Go.GoFor("qloop", [
      Go.rawGo(`var q ${qStructStr} = q_loop`),
      Go.rawGo("_ = q"),
      Go.rawGo("var rem int64 = rem_loop"),
      Go.rawGo("var acc int64 = acc_loop"),
      Go.rawGo("{"),
      Go.rawGo(`var __tag1 ${consIntPtr} = q.P_front`),
      Go.rawGo("_ = __tag1"),
      new Go.GoIfElse(
        Go.rawGo("(__tag1 != nil)"),
        mkArm(
          new Go.GoConstructorAccess(
            new Go.GoRecordFieldAccess(new Go.GoVar("q"), "front"),
            consSym,
            [Go.TypeInt64.value],
            0,
            true,
          ),
          new Go.GoRecordUpdateNative(qRecTy, new Go.GoVar("q"), [
            new Tuple(
              "front",
              new Go.GoConstructorAccess(
                new Go.GoRecordFieldAccess(new Go.GoVar("q"), "front"),
                consSym,
                [Go.TypeInt64.value],
                1,
                true,
              ),
            ),
          ]),
          multiUseQ,
        ),
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      Go.rawGo(`var __tag2 ${consIntPtr} = q.P_front`),
      Go.rawGo("_ = __tag2"),
      new Go.GoIfElse(
        Go.rawGo("(__tag2 == nil)"),
        [
          new Go.GoAssign("rev", new Go.GoCall(revRef, [new Go.GoRecordFieldAccess(new Go.GoVar("q"), "back")])),
          Go.rawGo("_ = rev"),
          new Go.GoIfElse(
            Go.rawGo("(rev != nil)"),
            mkArm(
              new Go.GoConstructorAccess(new Go.GoVar("rev"), consSym, [Go.TypeInt64.value], 0, true),
              new Go.GoRecordDict(qRecTy, [
                new Tuple("back", Go.rawGo("nil")),
                new Tuple(
                  "front",
                  new Go.GoConstructorAccess(new Go.GoVar("rev"), consSym, [Go.TypeInt64.value], 1, true),
                ),
              ]),
              multiUseQ,
            ),
            [new Go.GoReturn(new Go.GoVar("acc"))],
          ),
        ],
        [],
      ),
      Go.rawGo("}"),
    ]);

  const optOk = printGoExpr(OwnedListLoops.optimizeExpr(qAliasMeta)(mkLoop(false)));
  const optLeak = printGoExpr(OwnedListLoops.optimizeExpr(qAliasMeta)(mkLoop(true)));

  assert.match(
    optOk,
    /var __q_buf_q \[256\]int64/,
    "inlined popQ with local head/queue aliases must lower to ring buffer",
  );
  assert.doesNotMatch(optLeak, /var __q_buf_q/, "escaping queue alias must fail closed");
});

test("Int32Loops leaves native-slice GoIndex loops single-loop so CountedOpt and SimdLoops are not shadowed", () => {
  const params = [
    new Tuple("i", Go.TypeInt64.value),
    new Tuple("n", Go.TypeInt64.value),
    new Tuple("acc", Go.TypeFloat64.value),
  ];
  const stmts = [
    new Go.GoIfElse(
      new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
      [new Go.GoReturn(new Go.GoVar("acc"))],
      [],
    ),
    new Go.GoAssign("x", new Go.GoIndex(new Go.GoVar("xs"), new Go.GoVar("i"))),
    new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
    new Go.GoMutate("n_loop", new Go.GoVar("n")),
    new Go.GoMutate("acc_loop", new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoVar("x"))),
    new Go.GoContinue("lp"),
  ];
  const text = printGoExpr(Int32Loops.loop("lp")(params)(Go.TypeFloat64.value)(stmts));
  assert.doesNotMatch(text, /int32\(i_loop\)/, "must not shadow native GoIndex loop behind Int32Loops closure");
});

test("SlabLoops forwards and resets hoisted rslab across outer loops for scalar-returning loop wrappers and fails closed on escaping wrappers", () => {
  const nodeSym = sym("Constructor_TestMod_Node");
  const stepSym = sym("Call_TestMod_step");
  const checkSym = sym("Call_TestMod_checkLoop");
  const leakSym = sym("Call_TestMod_leakLoop");
  const driverSym = sym("Call_TestMod_driver");

  // Self-recursive allocating worker taking Value (self-slab-like) and returning Value.
  const stepDecl = makeDecl(
    "Call_TestMod_step",
    [new Tuple("n", Go.TypeInt64.value), new Tuple("cur", Go.TypeValue.value)],
    Go.TypeValue.value,
    new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)),
        [new Go.GoReturn(new Go.GoVar("cur"))],
        [],
      ),
      new Go.GoReturn(
        new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(stepSym)), [
          new Go.GoBinOp("-", new Go.GoVar("n"), new Go.GoInt(1)),
          new Go.GoConstructor("777", nodeSym, [], [new Go.GoVar("cur")]),
        ]),
      ),
    ]),
  );

  // Scalar-returning function with an internal GoFor loop calling step.
  const checkDecl = makeDecl(
    "Call_TestMod_checkLoop",
    [new Tuple("seed", Go.TypeValue.value), new Tuple("k", Go.TypeInt64.value)],
    Go.TypeBool.value,
    new Go.GoBlock([
      Go.rawGo("var r_loop gopurs_runtime.Value = seed"),
      Go.rawGo("var i_loop int64 = k"),
      new Go.GoFor("inner", [
        Go.rawGo("var r gopurs_runtime.Value = r_loop"),
        Go.rawGo("var i int64 = i_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp("<=", new Go.GoVar("i"), new Go.GoInt(0)),
          [new Go.GoReturn(new Go.GoBinOp("==", new Go.GoSelector(new Go.GoVar("r"), "IntVal"), new Go.GoInt(777)))],
          [],
        ),
        new Go.GoMutate(
          "r_loop",
          new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(stepSym)), [new Go.GoInt(2), new Go.GoVar("r")]),
        ),
        new Go.GoMutate("i_loop", new Go.GoBinOp("-", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoContinue("inner"),
      ]),
    ]),
  );

  // Non-scalar returning function with a GoFor loop calling step: must NOT get a forwarding wrapper.
  const leakDecl = makeDecl(
    "Call_TestMod_leakLoop",
    [new Tuple("seed", Go.TypeValue.value), new Tuple("k", Go.TypeInt64.value)],
    Go.TypeValue.value,
    new Go.GoBlock([
      Go.rawGo("var r_loop gopurs_runtime.Value = seed"),
      Go.rawGo("var i_loop int64 = k"),
      new Go.GoFor("innerLeak", [
        Go.rawGo("var r gopurs_runtime.Value = r_loop"),
        Go.rawGo("var i int64 = i_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp("<=", new Go.GoVar("i"), new Go.GoInt(0)),
          [new Go.GoReturn(new Go.GoVar("r"))],
          [],
        ),
        new Go.GoMutate(
          "r_loop",
          new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(stepSym)), [new Go.GoInt(2), new Go.GoVar("r")]),
        ),
        new Go.GoMutate("i_loop", new Go.GoBinOp("-", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoContinue("innerLeak"),
      ]),
    ]),
  );

  const driverDecl = makeDecl(
    "Call_TestMod_driver",
    [new Tuple("seed", Go.TypeValue.value), new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      Go.rawGo("var acc int64 = 0"),
      new Go.GoForRange("_, v := range xs", [
        new Go.GoIfElse(
          new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(checkSym)), [
            new Go.GoVar("seed"),
            new Go.GoVar("v"),
          ]),
          [new Go.GoMutate("acc", new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoInt(1)))],
          [],
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  );

  const out = SlabLoops.optimizeDecls("TestMod")([stepDecl, checkDecl, leakDecl, driverDecl]);
  const text = out.map(printGoDecl).join("\n");
  assert.match(
    text,
    /func Call_TestMod_checkLoop___gopurs_rslab\(/,
    "scalar loop wrapper must synthesize ___gopurs_rslab",
  );
  assert.doesNotMatch(
    text,
    /func Call_TestMod_leakLoop___gopurs_rslab\(/,
    "Value-returning loop wrapper must fail closed",
  );
  const driverText = printGoDecl(out.find((d) => d.value0?.name?.name === driverSym.name));
  assert.match(
    driverText,
    /Call_TestMod_checkLoop___gopurs_rslab\(seed, v, &__rslab_h_0\)/,
    "outer loop must hoist slab into checkLoop",
  );
  assert.match(driverText, /__rslab_h_0\.I0 = 0/, "outer loop must reset slab index between iterations");
});
