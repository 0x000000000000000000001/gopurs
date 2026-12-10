import assert from "node:assert/strict";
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
