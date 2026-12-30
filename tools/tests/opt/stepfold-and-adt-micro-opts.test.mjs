import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import * as DataTuple from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as AdtMicroOpts from "../../../output/Gopurs.Opt.Calls.AdtMicroOpts/index.js";
import * as InterpreterArena from "../../../output/Gopurs.Opt.Linear.InterpreterArena/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";
import * as LinearStringBuilder from "../../../output/Gopurs.Opt.Linear.LinearStringBuilder/index.js";
import * as Int32Loops from "../../../output/Gopurs.Opt.Loops.Int32Loops/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";

function rtCall(name, args) {
  return new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name), args);
}

function sym(name) {
  return GoSymbol.generated("TestMod")(name);
}

function symRef(name) {
  return new Go.GoRef(new GoSymbol.SymbolReference(sym(name)));
}

test("AdtMicroOpts adds Eq pointer-identity fast path for reflexive ADTs and fails closed on FloatVal", () => {
  const eqPure = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_eqTree___eq"),
    params: [new DataTuple.Tuple("x", Go.TypeValue.value), new DataTuple.Tuple("y", Go.TypeValue.value)],
    result: Go.TypeBool.value,
    body: new Go.GoBlock([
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
  });

  const eqFloat = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_eqNum___eq"),
    params: [new DataTuple.Tuple("x", Go.TypeValue.value), new DataTuple.Tuple("y", Go.TypeValue.value)],
    result: Go.TypeBool.value,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoBinOp(
          "&&",
          Go.rawGo("(x.Type == 9 && x.IntVal == 333)"),
          new Go.GoBinOp(
            "==",
            new Go.GoSelector(new Go.GoVar("x"), "FloatVal"),
            new Go.GoSelector(new Go.GoVar("y"), "FloatVal"),
          ),
        ),
      ),
    ]),
  });

  const out = AdtMicroOpts.optimizeDecls("TestMod")([eqPure, eqFloat]);
  const pureText = printGoDecl(out[0]);
  const floatText = printGoDecl(out[1]);

  assert.match(pureText, /x\.Type == 9 && y\.Type == 9 && x\.IntVal == y\.IntVal && x\.UnsafePtr == y\.UnsafePtr/);
  assert.doesNotMatch(floatText, /UnsafePtr ==/, "must fail closed when FloatVal is compared (NaN != NaN)");
});

test("AdtMicroOpts collapses common-prefix sum-type field projections and fails closed on mismatched prefixes", () => {
  const leafStruct = new Go.GoStructDecl({
    name: sym("Constructor_TestMod_Leaf"),
    typeParams: [],
    fields: [
      new DataTuple.Tuple("Rc", Go.TypeUint32.value),
      new DataTuple.Tuple("V0", Go.TypeInt64.value),
      new DataTuple.Tuple("V1", Go.TypeInt64.value),
    ],
  });
  const nodeStruct = new Go.GoStructDecl({
    name: sym("Constructor_TestMod_Node"),
    typeParams: [],
    fields: [
      new DataTuple.Tuple("Rc", Go.TypeUint32.value),
      new DataTuple.Tuple("V0", Go.TypeInt64.value),
      new DataTuple.Tuple("V1", Go.TypeValue.value),
    ],
  });
  const strStruct = new Go.GoStructDecl({
    name: sym("Constructor_TestMod_Bad"),
    typeParams: [],
    fields: [new DataTuple.Tuple("Rc", Go.TypeUint32.value), new DataTuple.Tuple("V0", Go.TypeString.value)],
  });

  const compatFn = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_weight"),
    params: [new DataTuple.Tuple("v", Go.TypeValue.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      Go.rawGo("var __t1 int64"),
      Go.rawGo("{"),
      Go.rawGo("var __t_tag_0 gopurs_runtime.Value = v"),
      Go.rawGo("_ = __t_tag_0"),
      new Go.GoIfElse(
        Go.rawGo("(__t_tag_0.Type == 9 && __t_tag_0.IntVal == 1001)"),
        [
          new Go.GoMutate(
            "__t1",
            new Go.GoConstructorAccess(new Go.GoVar("v"), sym("Constructor_TestMod_Leaf"), [], 0, true),
          ),
          Go.rawGo("goto end_1"),
        ],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      Go.rawGo("var __t_tag_1 gopurs_runtime.Value = v"),
      Go.rawGo("_ = __t_tag_1"),
      new Go.GoIfElse(
        Go.rawGo("(__t_tag_1.Type == 9 && __t_tag_1.IntVal == 1002)"),
        [
          new Go.GoMutate(
            "__t1",
            new Go.GoConstructorAccess(new Go.GoVar("v"), sym("Constructor_TestMod_Node"), [], 0, true),
          ),
          Go.rawGo("goto end_1"),
        ],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoMutate("__t1", Go.rawGo('gopurs_runtime.Fail[int64]("Failed pattern match")')),
      Go.rawGo("}"),
      Go.rawGo("end_1:"),
      new Go.GoReturn(new Go.GoVar("__t1")),
    ]),
  });

  const incompatFn = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_incompat"),
    params: [new DataTuple.Tuple("v", Go.TypeValue.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      Go.rawGo("{"),
      new Go.GoIfElse(
        Go.rawGo("(v.Type == 9 && v.IntVal == 1001)"),
        [new Go.GoReturn(new Go.GoConstructorAccess(new Go.GoVar("v"), sym("Constructor_TestMod_Leaf"), [], 0, true))],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        Go.rawGo("(v.Type == 9 && v.IntVal == 1003)"),
        [new Go.GoReturn(new Go.GoConstructorAccess(new Go.GoVar("v"), sym("Constructor_TestMod_Bad"), [], 0, true))],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoReturn(Go.rawGo('gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")')),
      Go.rawGo("}"),
    ]),
  });

  const out = AdtMicroOpts.optimizeDecls("TestMod")([leafStruct, nodeStruct, strStruct, compatFn, incompatFn]);
  const compatText = printGoDecl(out[3]);
  const incompatText = printGoDecl(out[4]);

  assert.match(compatText, /__cp_scrut := v/);
  assert.match(compatText, /__cp_scrut\.IntVal == 1001 \|\| __cp_scrut\.IntVal == 1002/);
  assert.doesNotMatch(compatText, /goto end_1/);
  assert.doesNotMatch(incompatText, /__cp_scrut/, "must fail closed when V0 types differ");
});

test("AdtMicroOpts collapses single-use flat fromMaybe safe-index and fails closed on multi-use or impure default", () => {
  const mkBody = (extraUse, defExpr) =>
    new Go.GoBlock([
      new Go.GoAssign(
        "res",
        new Go.GoStructValue(
          "Data.Maybe.Maybe",
          [Go.TypeInt64.value, Go.TypeBool.value],
          [new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)]), Go.rawGo("false")],
        ),
      ),
      new Go.GoIfElse(
        new Go.GoBinOp(
          "<",
          new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar("i")]),
          new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("xs")])]),
        ),
        [
          new Go.GoMutate(
            "res",
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [Go.TypeInt64.value, Go.TypeBool.value],
              [new Go.GoIndex(new Go.GoVar("xs"), new Go.GoVar("i")), Go.rawGo("true")],
            ),
          ),
        ],
        [],
      ),
      new Go.GoAssign("mb", new Go.GoVar("res")),
      new Go.GoMutate("_", new Go.GoVar("mb")),
      Go.rawGo("var dst int64"),
      new Go.GoIfElse(
        Go.rawGo("(!mb.V1)"),
        [new Go.GoMutate("dst", defExpr)],
        [new Go.GoMutate("dst", new Go.GoStructAccess(new Go.GoVar("mb"), "V0"))],
      ),
      ...(extraUse ? [new Go.GoMutate("_", new Go.GoVar("mb"))] : []),
      new Go.GoReturn(new Go.GoVar("dst")),
    ]);

  const fnParams = [
    new DataTuple.Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value)),
    new DataTuple.Tuple("i", Go.TypeInt64.value),
  ];
  const posDecl = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_pos"),
    params: fnParams,
    result: Go.TypeInt64.value,
    body: mkBody(false, new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(-1)])),
  });
  const negMultiDecl = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_negMulti"),
    params: fnParams,
    result: Go.TypeInt64.value,
    body: mkBody(true, new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(-1)])),
  });
  const negImpureDecl = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_negImpure"),
    params: fnParams,
    result: Go.TypeInt64.value,
    body: mkBody(false, new Go.GoCall(new Go.GoVar("sideEffect"), [])),
  });

  const out = AdtMicroOpts.optimizeDecls("TestMod")([posDecl, negMultiDecl, negImpureDecl]);
  const posText = printGoDecl(out[0]);
  const negMultiText = printGoDecl(out[1]);
  const negImpureText = printGoDecl(out[2]);

  assert.doesNotMatch(posText, /struct\{V0 int64; V1 bool\}/, "single-use flat Maybe must collapse");
  assert.match(posText, /dst = int64\(-1\)/);
  assert.match(posText, /dst = \(xs\)\[i\]/);
  assert.match(negMultiText, /struct\{V0 int64; V1 bool\}/, "multi-use Maybe must fail closed");
  assert.match(
    negImpureText,
    /\} else \{\ndst = sideEffect\(\)\n\}/,
    "impure default must stay conditional in else branch (never hoisted before bounds check)",
  );
});

test("Int32Loops skips ConcatString accumulator loops and LinearStringBuilder fails closed when acc_loop is read outside GoFor", () => {
  const params = [new DataTuple.Tuple("i", Go.TypeInt64.value), new DataTuple.Tuple("acc", Go.TypeString.value)];
  const stmts = [
    new Go.GoIfElse(
      new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoInt(10)),
      [new Go.GoReturn(new Go.GoVar("acc"))],
      [],
    ),
    new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
    new Go.GoMutate("acc_loop", rtCall("ConcatString", [new Go.GoVar("acc"), new Go.GoString("x")])),
    new Go.GoContinue("lp"),
  ];
  const loopText = printGoExpr(Int32Loops.loop("lp")(params)(Go.TypeString.value)(stmts));
  assert.doesNotMatch(loopText, /int32\(i_loop\)/, "must not duplicate ConcatString loop behind Int32Loops closure");

  // LinearStringBuilder must NOT delete `var acc_loop string = ""` if a sibling statement before `for` reads `acc_loop`
  const siblingDecl = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_sibling"),
    params: [new DataTuple.Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoMutate("var acc_loop string", new Go.GoString("")),
      new Go.GoIfElse(
        new Go.GoBinOp("==", new Go.GoVar("n"), new Go.GoInt(0)),
        [new Go.GoReturn(new Go.GoVar("acc_loop"))],
        [],
      ),
      new Go.GoFor("lp", [
        Go.rawGo("var acc string = acc_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp("==", new Go.GoVar("n"), new Go.GoInt(1)),
          [new Go.GoReturn(new Go.GoVar("acc"))],
          [],
        ),
        new Go.GoMutate("acc_loop", rtCall("ConcatString", [new Go.GoVar("acc"), new Go.GoString("a")])),
        new Go.GoContinue("lp"),
      ]),
    ]),
  });
  const sbOut = printGoDecl(LinearStringBuilder.optimizeDecls("TestMod")([siblingDecl])[0]);
  assert.match(
    sbOut,
    /var acc_loop string = ""/,
    "LinearStringBuilder must fail closed when acc_loop is referenced outside GoFor",
  );
});

test("InterpreterArena StepFold partially evaluates known-tag Push+State+Pop transitions into straight-line code", () => {
  // Minimal 2-tag Free-like interpreter: Bind(v0, v1) pushes v1; Put(n, next) updates st_loop = n; Pure(x) pops k(x).
  // Cap1_0(i, _): returns Bind(Put(i, Pure(Int(i))), FuncCapInt(Cap1_1, i)) -> StepFold collapses Bind + Put + Pure + Cap1_1!
  const putSym = sym("Constructor_TestMod_Put");
  const pureSym = sym("Constructor_TestMod_Pure");
  const bindSym = sym("Constructor_TestMod_Bind");

  const cap1_1 = new Go.GoFunctionDecl({
    name: sym("Cap1_TestMod_1"),
    params: [new DataTuple.Tuple("x", Go.TypeInt64.value), new DataTuple.Tuple("arg", Go.TypeValue.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoBoxStructPointer(
          "1001",
          new Go.GoConstructor(
            "Pure",
            pureSym,
            [],
            [rtCall("Int", [rtCall("IntAdd", [new Go.GoVar("x"), new Go.GoSelector(new Go.GoVar("arg"), "IntVal")])])],
          ),
        ),
      ),
    ]),
  });

  const cap1_0 = new Go.GoFunctionDecl({
    name: sym("Cap1_TestMod_0"),
    params: [new DataTuple.Tuple("i", Go.TypeInt64.value), new DataTuple.Tuple("_u", Go.TypeValue.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      Go.rawGo(
        "__adt_pack_0 := new(struct{ F0 Constructor_TestMod_Bind; F1 Constructor_TestMod_Put; F2 Constructor_TestMod_Pure })",
      ),
      Go.rawGo("__adt_pack_0.F0.Rc = 1"),
      Go.rawGo("__adt_pack_0.F1.Rc = 1"),
      new Go.GoMutate("__adt_pack_0.F1.V0", new Go.GoVar("i")),
      Go.rawGo("__adt_pack_0.F2.Rc = 1"),
      new Go.GoMutate("__adt_pack_0.F2.V0", rtCall("Int", [new Go.GoVar("i")])),
      new Go.GoMutate("__adt_pack_0.F1.V1", new Go.GoBoxStructPointer("1001", Go.rawGo("&__adt_pack_0.F2"))),
      new Go.GoMutate("__adt_pack_0.F0.V0", new Go.GoBoxStructPointer("1002", Go.rawGo("&__adt_pack_0.F1"))),
      new Go.GoMutate("__adt_pack_0.F0.V1", rtCall("FuncCapInt", [symRef("Cap1_TestMod_1"), new Go.GoVar("i")])),
      new Go.GoReturn(new Go.GoBoxStructPointer("1003", Go.rawGo("&__adt_pack_0.F0"))),
    ]),
  });

  const runDecl = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_run"),
    params: [new DataTuple.Tuple("st0", Go.TypeInt64.value), new DataTuple.Tuple("p0", Go.TypeValue.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      Go.rawGo("var st_loop int64 = st0"),
      Go.rawGo("var prog_loop gopurs_runtime.Value = p0"),
      Go.rawGo("var __ov_buf_stk [64]gopurs_runtime.Value"),
      Go.rawGo("__ov_stk := __ov_buf_stk[:0]"),
      new Go.GoFor("lp", [
        Go.rawGo("var st int64 = st_loop"),
        Go.rawGo("var prog gopurs_runtime.Value = prog_loop"),
        Go.rawGo("if prog.Type == 9 {"),
        Go.rawGo("switch prog.IntVal {"),
        Go.rawGo("case 1001:"),
        new Go.GoIfElse(
          Go.rawGo("(len(__ov_stk) == 0)"),
          [new Go.GoReturn(new Go.GoVar("st"))],
          [
            new Go.GoMutate("st_loop", new Go.GoVar("st")),
            new Go.GoMutate(
              "prog_loop",
              rtCall("Apply", [
                Go.rawGo("__ov_stk[len(__ov_stk)-1]"),
                rtCall("Int", [
                  new Go.GoSelector(new Go.GoConstructorAccess(new Go.GoVar("prog"), pureSym, [], 0, true), "IntVal"),
                ]),
              ]),
            ),
            Go.rawGo("__ov_stk = __ov_stk[:len(__ov_stk)-1]"),
            new Go.GoContinue("lp"),
          ],
        ),
        Go.rawGo("case 1002:"),
        new Go.GoMutate("st_loop", new Go.GoConstructorAccess(new Go.GoVar("prog"), putSym, [], 0, true)),
        new Go.GoMutate("prog_loop", new Go.GoConstructorAccess(new Go.GoVar("prog"), putSym, [], 1, true)),
        new Go.GoContinue("lp"),
        Go.rawGo("case 1003:"),
        new Go.GoMutate("st_loop", new Go.GoVar("st")),
        new Go.GoMutate("prog_loop", new Go.GoConstructorAccess(new Go.GoVar("prog"), bindSym, [], 0, true)),
        new Go.GoMutate(
          "__ov_stk",
          new Go.GoCall(new Go.GoVar("append"), [
            new Go.GoVar("__ov_stk"),
            new Go.GoConstructorAccess(new Go.GoVar("prog"), bindSym, [], 1, true),
          ]),
        ),
        new Go.GoContinue("lp"),
        Go.rawGo("} }"),
        new Go.GoReturn(new Go.GoVar("st")),
      ]),
    ]),
  });

  const out = InterpreterArena.optimizeDecls("TestMod")([cap1_1, cap1_0, runDecl]);
  const runText = out.map(printGoDecl).join("\n");
  const runSection = runText.slice(runText.indexOf("func Call_TestMod_run"));
  assert.match(runSection, /(?:st|st_loop) = __sf_st_/);
  assert.match(runSection, /continue __ia_pop_0/);
  assert.match(runSection, /if !\(prog\.Type == 9 && prog\.IntVal == 1003\)/);
  assert.doesNotMatch(
    runSection,
    /FuncCapInt\(Cap1_TestMod_1/,
    "StepFold must eliminate intermediate FuncCapInt(Cap1_1) allocation",
  );
  assert.match(runSection, /gopurs_runtime\.Apply\(__ia_k_0, __ia_arg_0\)/, "must keep open-world Apply fallback");
});

test("LinearOrdMapOwned does not wrap non-Value struct returns with OrdMapSealOwned in inline GoFor loops", () => {
  const fn = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_walk"),
    params: [new DataTuple.Tuple("m0", Go.TypeValue.value), new DataTuple.Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", Go.rawGo("int64(0)")),
      new Go.GoMutate("var m_loop gopurs_runtime.Value", new Go.GoVar("m0")),
      new Go.GoFor("walk_lp", [
        new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
        new Go.GoMutate("var m gopurs_runtime.Value", new Go.GoVar("m_loop")),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("i"))],
          [
            new Go.GoAssign(
              "m2",
              rtCall("OrdMapInsertInt", [new Go.GoVar("i"), rtCall("Int", [new Go.GoVar("i")]), new Go.GoVar("m")]),
            ),
            new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), Go.rawGo("int64(1)")])),
            new Go.GoMutate("m_loop", new Go.GoVar("m2")),
            new Go.GoContinue("walk_lp"),
          ],
        ),
      ]),
    ]),
  });

  const out = LinearOrdMapOwned.optimizeDecls("TestMod")([fn]);
  const text = out.map(printGoDecl).join("\n");
  assert.match(text, /OrdMapEnterOwned\(m_loop\)/, "must still promote dead-on-exit owned map loop");
  assert.doesNotMatch(text, /OrdMapSealOwned\(/, "must not wrap non-Value return with OrdMapSealOwned");
});

test("Wave 6F-3: AdtMicroOpts collapses single & pair Maybe safe-index branches (with redundant !v.V1 guard and Zero init) across types", () => {
  const mkBoundsCond = (arr, idx) =>
    new Go.GoBinOp(
      "<",
      new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar(idx)]),
      new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar(arr)])]),
    );

  // 1. Single branch with redundant inner `if !mb.V1` + gopurs_runtime.Zero[Maybe] init
  const recTy = new Go.TypeRecord([
    new DataTuple.Tuple("order", Go.TypeInt64.value),
    new DataTuple.Tuple("name", Go.TypeString.value),
  ]);
  const singleFn = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_singleBranch"),
    params: [new DataTuple.Tuple("xs", new Go.TypeNativeArray(recTy)), new DataTuple.Tuple("i", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("a_arg", new Go.GoVar("xs")),
      new Go.GoAssign("i_arg", new Go.GoVar("i")),
      new Go.GoAssign(
        "res",
        new Go.GoCall(
          new Go.GoTypeApply(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Zero"), [
            new Go.TypeStructValue("Data.Maybe.Maybe", [recTy, Go.TypeBool.value]),
          ]),
          [],
        ),
      ),
      new Go.GoIfElse(
        mkBoundsCond("a_arg", "i_arg"),
        [
          new Go.GoMutate(
            "res",
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [recTy, Go.TypeBool.value],
              [new Go.GoIndex(new Go.GoVar("a_arg"), new Go.GoVar("i_arg")), Go.rawGo("true")],
            ),
          ),
        ],
        [],
      ),
      new Go.GoAssign("mb", new Go.GoVar("res")),
      new Go.GoMutate("_", new Go.GoVar("mb")),
      Go.rawGo("var out int64"),
      new Go.GoIfElse(
        new Go.GoSelector(new Go.GoVar("mb"), "V1"),
        [new Go.GoMutate("out", new Go.GoSelector(new Go.GoSelector(new Go.GoVar("mb"), "V0"), "P_order"))],
        [
          new Go.GoIfElse(
            new Go.GoPrefixOp("!", new Go.GoSelector(new Go.GoVar("mb"), "V1")),
            [new Go.GoMutate("out", new Go.GoInt(-1))],
            [new Go.GoMutate("out", Go.rawGo('gopurs_runtime.Fail[int64]("Failed pattern match")'))],
          ),
        ],
      ),
      new Go.GoReturn(new Go.GoVar("out")),
    ]),
  });

  // 2. Pair branch `if mb1.V1 && mb2.V1` with pure intervening bindings (Float64)
  const pairFn = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_pairBranch"),
    params: [
      new DataTuple.Tuple("a", new Go.TypeNativeArray(Go.TypeFloat64.value)),
      new DataTuple.Tuple("b", new Go.TypeNativeArray(Go.TypeFloat64.value)),
      new DataTuple.Tuple("i", Go.TypeInt64.value),
      new DataTuple.Tuple("j", Go.TypeInt64.value),
    ],
    result: Go.TypeFloat64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("a1", new Go.GoVar("a")),
      new Go.GoAssign("i1", new Go.GoVar("i")),
      new Go.GoAssign(
        "r1",
        new Go.GoStructValue(
          "Data.Maybe.Maybe",
          [Go.TypeFloat64.value, Go.TypeBool.value],
          [Go.rawGo("float64(0)"), Go.rawGo("false")],
        ),
      ),
      new Go.GoIfElse(
        mkBoundsCond("a1", "i1"),
        [
          new Go.GoMutate(
            "r1",
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [Go.TypeFloat64.value, Go.TypeBool.value],
              [new Go.GoIndex(new Go.GoVar("a1"), new Go.GoVar("i1")), Go.rawGo("true")],
            ),
          ),
        ],
        [],
      ),
      new Go.GoAssign("mb1", new Go.GoVar("r1")),
      new Go.GoMutate("_", new Go.GoVar("mb1")),
      new Go.GoAssign("b2", new Go.GoVar("b")),
      new Go.GoAssign("j2", new Go.GoVar("j")),
      new Go.GoAssign(
        "r2",
        new Go.GoStructValue(
          "Data.Maybe.Maybe",
          [Go.TypeFloat64.value, Go.TypeBool.value],
          [Go.rawGo("float64(0)"), Go.rawGo("false")],
        ),
      ),
      new Go.GoIfElse(
        mkBoundsCond("b2", "j2"),
        [
          new Go.GoMutate(
            "r2",
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [Go.TypeFloat64.value, Go.TypeBool.value],
              [new Go.GoIndex(new Go.GoVar("b2"), new Go.GoVar("j2")), Go.rawGo("true")],
            ),
          ),
        ],
        [],
      ),
      new Go.GoAssign("mb2", new Go.GoVar("r2")),
      new Go.GoMutate("_", new Go.GoVar("mb2")),
      Go.rawGo("var out float64"),
      new Go.GoIfElse(
        new Go.GoBinOp(
          "&&",
          new Go.GoSelector(new Go.GoVar("mb1"), "V1"),
          new Go.GoSelector(new Go.GoVar("mb2"), "V1"),
        ),
        [
          new Go.GoMutate(
            "out",
            new Go.GoBinOp(
              "+",
              new Go.GoSelector(new Go.GoVar("mb1"), "V0"),
              new Go.GoSelector(new Go.GoVar("mb2"), "V0"),
            ),
          ),
        ],
        [new Go.GoMutate("out", Go.rawGo("float64(-1)"))],
      ),
      new Go.GoReturn(new Go.GoVar("out")),
    ]),
  });

  // 3. Single branch with slice mutation inside justStmts must bind temp (not direct-sub arr[idx])
  const mutFn = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_mutBranch"),
    params: [
      new DataTuple.Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new DataTuple.Tuple("i", Go.TypeInt64.value),
    ],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("a_arg", new Go.GoVar("xs")),
      new Go.GoAssign("i_arg", new Go.GoVar("i")),
      new Go.GoAssign(
        "res",
        new Go.GoStructValue(
          "Data.Maybe.Maybe",
          [Go.TypeInt64.value, Go.TypeBool.value],
          [new Go.GoInt(0), Go.rawGo("false")],
        ),
      ),
      new Go.GoIfElse(
        mkBoundsCond("a_arg", "i_arg"),
        [
          new Go.GoMutate(
            "res",
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [Go.TypeInt64.value, Go.TypeBool.value],
              [new Go.GoIndex(new Go.GoVar("a_arg"), new Go.GoVar("i_arg")), Go.rawGo("true")],
            ),
          ),
        ],
        [],
      ),
      new Go.GoIfElse(
        new Go.GoSelector(new Go.GoVar("res"), "V1"),
        [new Go.GoMutate("xs[0]", new Go.GoInt(999)), new Go.GoReturn(new Go.GoSelector(new Go.GoVar("res"), "V0"))],
        [new Go.GoReturn(new Go.GoInt(-1))],
      ),
    ]),
  });

  const out = AdtMicroOpts.optimizeDecls("TestMod")([singleFn, pairFn, mutFn]);
  const singleText = printGoDecl(out[0]);
  const pairText = printGoDecl(out[1]);
  const mutText = printGoDecl(out[2]);

  assert.doesNotMatch(singleText, /Zero\[/, "single branch with Zero init and redundant !v.V1 must collapse");
  assert.doesNotMatch(singleText, /Failed pattern match/, "redundant !v.V1 guard must be unwrapped");
  assert.match(
    singleText,
    /\(a_arg\)\[i_arg\]\.P_order/,
    "pure read-only index must substitute directly without struct copy",
  );
  assert.doesNotMatch(pairText, /struct\{V0 float64; V1 bool\}/, "pair Maybe branch must eliminate both Maybe structs");
  assert.match(
    pairText,
    /\(\(a1\)\[i1\]\) \+ \(\(b2\)\[j2\]\)/,
    "pair Maybe branch must substitute both indices directly",
  );
  assert.doesNotMatch(mutText, /struct\{V0 int64; V1 bool\}/, "mutating branch must still collapse Maybe");
  assert.match(
    mutText,
    /res__v := \(a_arg\)\[i_arg\]/,
    "slice mutation in just branch must snapshot element before mutation",
  );
});

test("Wave 6F-3: AdtMicroOpts fuses chained single-use Apply calls to Apply2..Apply3, fails closed on multi-use/impure args, and passes live go test -race", () => {
  // 1. Apply + Apply with wrapper -> Apply2
  const fuse2 = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_fuse2"),
    params: [new DataTuple.Tuple("f", Go.TypeValue.value), new DataTuple.Tuple("a", Go.TypeValue.value)],
    result: Go.TypeBool.value,
    body: new Go.GoBlock([
      new Go.GoAssign("t1", rtCall("Apply", [new Go.GoVar("f"), new Go.GoVar("a")])),
      new Go.GoAssign(
        "ok",
        new Go.GoBinOp(
          "!=",
          new Go.GoSelector(
            rtCall("Apply", [new Go.GoVar("t1"), Go.rawGo("gopurs_runtime.Value{Type: 9, IntVal: 930809136}")]),
            "IntVal",
          ),
          new Go.GoInt(0),
        ),
      ),
      new Go.GoReturn(new Go.GoVar("ok")),
    ]),
  });

  // 2. Apply + Apply + Apply -> Apply3
  const fuse3 = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_fuse3"),
    params: [
      new DataTuple.Tuple("f", Go.TypeValue.value),
      new DataTuple.Tuple("a", Go.TypeValue.value),
      new DataTuple.Tuple("b", Go.TypeValue.value),
      new DataTuple.Tuple("c", Go.TypeValue.value),
    ],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign("t1", rtCall("Apply", [new Go.GoVar("f"), new Go.GoVar("a")])),
      new Go.GoAssign("t2", rtCall("Apply", [new Go.GoVar("t1"), new Go.GoVar("b")])),
      new Go.GoReturn(rtCall("Apply", [new Go.GoVar("t2"), new Go.GoVar("c")])),
    ]),
  });

  // 3. Negative: multi-use t1 must NOT fuse
  const negMulti = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_negMulti"),
    params: [
      new DataTuple.Tuple("f", Go.TypeValue.value),
      new DataTuple.Tuple("a", Go.TypeValue.value),
      new DataTuple.Tuple("b", Go.TypeValue.value),
    ],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign("t1", rtCall("Apply", [new Go.GoVar("f"), new Go.GoVar("a")])),
      new Go.GoAssign("r", rtCall("Apply", [new Go.GoVar("t1"), new Go.GoVar("b")])),
      new Go.GoMutate("_", new Go.GoVar("t1")),
      new Go.GoReturn(new Go.GoVar("r")),
    ]),
  });

  // 4. Negative: impure second arg (function call) must NOT fuse (preserves evaluation order)
  const negImpure = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_negImpure"),
    params: [new DataTuple.Tuple("f", Go.TypeValue.value), new DataTuple.Tuple("a", Go.TypeValue.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign("t1", rtCall("Apply", [new Go.GoVar("f"), new Go.GoVar("a")])),
      new Go.GoReturn(rtCall("Apply", [new Go.GoVar("t1"), new Go.GoCall(new Go.GoVar("sideEffect"), [])])),
    ]),
  });

  // 5. Negative: self-use Apply(t1, t1) must NOT fuse
  const negSelf = new Go.GoFunctionDecl({
    name: sym("Call_TestMod_negSelf"),
    params: [new DataTuple.Tuple("f", Go.TypeValue.value), new DataTuple.Tuple("a", Go.TypeValue.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign("t1", rtCall("Apply", [new Go.GoVar("f"), new Go.GoVar("a")])),
      new Go.GoReturn(rtCall("Apply", [new Go.GoVar("t1"), new Go.GoVar("t1")])),
    ]),
  });

  const out = AdtMicroOpts.optimizeDecls("TestMod")([fuse2, fuse3, negMulti, negImpure, negSelf]);
  const t2 = printGoDecl(out[0]);
  const t3 = printGoDecl(out[1]);
  const tMulti = printGoDecl(out[2]);
  const tImpure = printGoDecl(out[3]);
  const tSelf = printGoDecl(out[4]);

  assert.match(t2, /gopurs_runtime\.Apply2\(f, a, gopurs_runtime\.Value\{Type: 9, IntVal: 930809136\}\)/);
  assert.doesNotMatch(t2, /t1 :=/);
  assert.match(t3, /gopurs_runtime\.Apply3\(f, a, b, c\)/);
  assert.doesNotMatch(t3, /t1 :=|t2 :=/);
  assert.doesNotMatch(tMulti, /Apply2\(/, "multi-use temp must fail closed");
  assert.doesNotMatch(tImpure, /Apply2\(/, "impure arg must fail closed");
  assert.doesNotMatch(tSelf, /Apply2\(/, "self-use Apply(t, t) must fail closed");

  // Live Go -race verification of fused code on Func, Func2, Func3, and IEEE-754 edge values
  const dir = mkdtempSync(join(tmpdir(), "gopurs-wave6f3-"));
  try {
    writeFileSync(join(dir, "go.mod"), "module wave6f3\n\ngo 1.24\n");
    writeFileSync(join(dir, "runtime.go"), runtimeGoCode);
    writeFileSync(
      join(dir, "wave6f3_test.go"),
      `package gopurs_runtime

import (
	"math"
	"testing"
)

func TestWave6F3ApplyFusionSemantics(t *testing.T) {
	// TypeFunc2 (zero-alloc fast path)
	f2 := Func2(func(a, b Value) Value {
		return Bool(a.Type == b.Type && a.IntVal == b.IntVal)
	})
	if Apply2(f2, Value{Type: 9, IntVal: 930809136}, Value{Type: 9, IntVal: 930809136}).IntVal == 0 {
		t.Fatal("Apply2 Func2 expected true")
	}
	// TypeFunc (1-arg curried fallback preserves exact behavior)
	f1 := Func(func(a Value) Value {
		return Func(func(b Value) Value {
			return Float(a.FloatVal() + b.FloatVal())
		})
	})
	rNaN := Apply2(f1, Float(math.NaN()), Float(1.0)).FloatVal()
	if !math.IsNaN(rNaN) {
		t.Fatalf("Apply2 curried Func lost NaN: %v", rNaN)
	}
	rNegZero := Apply2(f1, Float(math.Copysign(0, -1)), Float(math.Copysign(0, -1))).FloatVal()
	if !math.Signbit(rNegZero) || rNegZero != 0 {
		t.Fatalf("Apply2 curried Func lost -0.0: %v", rNegZero)
	}
	// TypeFunc3 (3-arg fused fast path)
	f3 := Func3(func(a, b, c Value) Value {
		return Str(a.StrVal() + b.StrVal() + c.StrVal())
	})
	if got := Apply3(f3, Str("a"), Str("b"), Str("c")).StrVal(); got != "abc" {
		t.Fatalf("Apply3 Func3 mismatch: %q", got)
	}
	// Verify zero allocs on TypeFunc2 fast path
	allocs := testing.AllocsPerRun(100, func() {
		_ = Apply2(f2, Value{Type: 9, IntVal: 1}, Value{Type: 9, IntVal: 1})
	})
	if allocs != 0 {
		t.Fatalf("Apply2 on TypeFunc2 allocated %.1f times", allocs)
	}
}
`,
    );
    const res = spawnSync("go", ["test", "-race", "-count=1", "."], {
      cwd: dir,
      env: { ...process.env, GOMAXPROCS: "2" },
      encoding: "utf8",
    });
    assert.equal(res.status, 0, `go test failed:\n${res.stdout}\n${res.stderr}`);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});
