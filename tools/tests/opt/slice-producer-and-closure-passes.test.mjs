import assert from "node:assert/strict";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { LocalReference, SymbolReference, generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as ClosureCoalesce from "../../../output/Gopurs.Opt.Calls.ClosureCoalesce/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";
import * as LinearStringBuilder from "../../../output/Gopurs.Opt.Linear.LinearStringBuilder/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as SliceProducerFusion from "../../../output/Gopurs.Opt.Fusion.SliceProducerFusion/index.js";
import * as TailReturnPass from "../../../output/Gopurs.Opt.Calls.TailReturnPass/index.js";

const rt = (m) => new Go.GoSelector(new Go.GoVar("gopurs_runtime"), m);
const printAll = (decls) => decls.map(printGoDecl).join("\n");

test("LinearOrdMapOwned promotes inline GoFor loops exiting via __loop_done_N and fails closed when exit returns untracked map", () => {
  const fn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_inlineLoopMap"),
    params: [new Tuple("m0", Go.TypeValue.value), new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoMutate("var m_loop gopurs_runtime.Value", new Go.GoVar("m0")),
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      Go.rawGo("var __loop_res_1 int64"),
      new Go.GoFor("inline_loop_1", [
        Go.rawGo("var m gopurs_runtime.Value = m_loop"),
        Go.rawGo("_ = m"),
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("_ = i"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [
            new Go.GoMutate("__loop_res_1", new Go.GoCall(rt("OrdMapSize"), [new Go.GoVar("m")])),
            Go.rawGo("goto __loop_done_1"),
          ],
          [],
        ),
        new Go.GoAssign(
          "mNext",
          new Go.GoCall(rt("OrdMapInsertInt"), [
            new Go.GoVar("i"),
            new Go.GoCall(rt("Int"), [new Go.GoVar("i")]),
            new Go.GoVar("m"),
          ]),
        ),
        new Go.GoMutate("m_loop", new Go.GoVar("mNext")),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoContinue("inline_loop_1"),
      ]),
      Go.rawGo("__loop_done_1: ;"),
      new Go.GoReturn(new Go.GoBinOp("+", new Go.GoVar("__loop_res_1"), new Go.GoInt(1))),
    ]),
  });

  const out = printAll(LinearOrdMapOwned.optimizeDecls("M")([fn]));
  assert.match(
    out,
    /m_loop = gopurs_runtime\.OrdMapEnterOwned\(m_loop\)/,
    "must hoist OrdMapEnterOwned before inline GoFor loop exiting via __loop_done_N",
  );
});

test("LinearStringBuilder promotes resetting ASCII charAt loops to zero-copy substring span with stack-buffer spill", () => {
  const fn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_splitTokens"),
    params: [new Tuple("line", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      Go.rawGo("__ascii_line := gopurs_runtime.StringIsCachedASCII(line) || gopurs_runtime.StringIsASCIISlow(line)"),
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var cur_loop string", new Go.GoString("")),
      new Go.GoMutate("var acc_loop []string", Go.rawGo("[]string{}")),
      new Go.GoFor("tok_loop", [
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("var cur string = cur_loop"),
        Go.rawGo("var acc []string = acc_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp(
            ">=",
            new Go.GoVar("i"),
            new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("line")])]),
          ),
          [new Go.GoReturn(new Go.GoCall(new Go.GoVar("append"), [new Go.GoVar("acc"), new Go.GoVar("cur")]))],
          [],
        ),
        new Go.GoAssign("__cu_i_2", new Go.GoVar("i")),
        new Go.GoAssign("__cu_s_2", new Go.GoVar("line")),
        Go.rawGo("var __cu_c_2 string"),
        Go.rawGo("var __cu_ok_2 bool"),
        Go.rawGo(
          "if __ascii_line { if uint64(__cu_i_2) < uint64(len(__cu_s_2)) { __cu_c_2 = __cu_s_2[__cu_i_2:__cu_i_2+1]; __cu_ok_2 = true } } else { __cu_c_2, __cu_ok_2 = gopurs_runtime.StringCharAtCU(__cu_i_2, __cu_s_2) }",
        ),
        new Go.GoAssign(
          "ch",
          new Go.GoStructValue(
            "Data.Maybe.Maybe",
            [Go.TypeString.value, Go.TypeBool.value],
            [new Go.GoVar("__cu_c_2"), new Go.GoVar("__cu_ok_2")],
          ),
        ),
        new Go.GoIfElse(
          new Go.GoBinOp("==", new Go.GoSelector(new Go.GoVar("ch"), "V0"), new Go.GoString(",")),
          [
            new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
            new Go.GoMutate("cur_loop", new Go.GoString("")),
            new Go.GoMutate(
              "acc_loop",
              new Go.GoCall(new Go.GoVar("append"), [new Go.GoVar("acc"), new Go.GoVar("cur")]),
            ),
            new Go.GoContinue("tok_loop"),
          ],
          [],
        ),
        new Go.GoIfElse(
          new Go.GoBinOp("==", new Go.GoSelector(new Go.GoVar("ch"), "V0"), new Go.GoString('"')),
          [
            new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
            new Go.GoMutate("cur_loop", new Go.GoCall(rt("ConcatString"), [new Go.GoVar("cur"), new Go.GoString('"')])),
            new Go.GoMutate("acc_loop", new Go.GoVar("acc")),
            new Go.GoContinue("tok_loop"),
          ],
          [],
        ),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoMutate(
          "cur_loop",
          new Go.GoCall(rt("ConcatString"), [new Go.GoVar("cur"), new Go.GoSelector(new Go.GoVar("ch"), "V0")]),
        ),
        new Go.GoMutate("acc_loop", new Go.GoVar("acc")),
        new Go.GoContinue("tok_loop"),
      ]),
    ]),
  });

  const out = printAll(LinearStringBuilder.optimizeDecls("M")([fn]));
  assert.match(out, /cur_loop__sb_lo := -1/, "must initialize zero-copy span state");
  assert.match(out, /cur_loop__sb_hi\+\+/, "must extend contiguous ASCII span without copying");
  assert.match(
    out,
    /gopurs_runtime\.SpanOrBytesToString\(line, cur_loop__sb_lo, cur_loop__sb_hi, cur_loop__sb\)/,
    "must emit zero-copy span or spilled bytes",
  );
  assert.match(out, /cur_loop__sb_lo = -2/, "literal append must spill span to stack buffer");
});

test("SliceProducerFusion deforests append-only local slice producers and streams Data_String_Common_Split without slice allocation", () => {
  const prodSym = generated("M")("Call_M_gen");
  const splitSym = generated("Data_String_Common")("Data_String_Common_Split");
  const getAlphaSym = generated("M")("Get_M_alpha");

  const prodFn = new Go.GoFunctionDecl({
    name: prodSym,
    params: [new Tuple("w", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      new Go.GoAssign("res", Go.rawGo("[]string{}")),
      new Go.GoForRange("_, pos := range []int64{0, 1}", [
        new Go.GoAssign(
          "al",
          new Go.GoCall(rt("BorrowStringArray"), [new Go.GoCall(new Go.GoRef(new SymbolReference(getAlphaSym)), [])]),
        ),
        new Go.GoForRange("_, c := range al", [
          new Go.GoMutate(
            "res",
            new Go.GoCall(new Go.GoVar("append"), [
              new Go.GoVar("res"),
              new Go.GoCall(rt("ConcatString"), [new Go.GoVar("w"), new Go.GoVar("c")]),
            ]),
          ),
        ]),
      ]),
      new Go.GoReturn(new Go.GoVar("res")),
    ]),
  });

  const consFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_consume"),
    params: [new Tuple("doc", Go.TypeString.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("total", new Go.GoInt(0)),
      new Go.GoAssign(
        "lines",
        new Go.GoCall(new Go.GoRef(new SymbolReference(splitSym)), [new Go.GoString("\n"), new Go.GoVar("doc")]),
      ),
      new Go.GoAssign("linesSrc", new Go.GoVar("lines")),
      new Go.GoForRange("_, line := range linesSrc", [
        new Go.GoAssign("xs", new Go.GoCall(new Go.GoRef(new SymbolReference(prodSym)), [new Go.GoVar("line")])),
        new Go.GoAssign("xsSrc", new Go.GoVar("xs")),
        new Go.GoForRange("_, item := range xsSrc", [
          new Go.GoMutate(
            "total",
            new Go.GoBinOp(
              "+",
              new Go.GoVar("total"),
              new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("item")])]),
            ),
          ),
        ]),
      ]),
      new Go.GoReturn(new Go.GoVar("total")),
    ]),
  });

  // Negative 1: producer whose result is read by len(xs) after the range loop must NOT deforest,
  // though stack-backed ___gopurs_into may safely apply since xs still never escapes the function.
  const negFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_escape"),
    params: [new Tuple("w", Go.TypeString.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("xs", new Go.GoCall(new Go.GoRef(new SymbolReference(prodSym)), [new Go.GoVar("w")])),
      new Go.GoForRange("_, item := range xs", [Go.rawGo("_ = item")]),
      new Go.GoReturn(new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("xs")])])),
    ]),
  });

  // Negative 2: truly escaping slice result (returned from caller) must keep Call_M_gen(w) untouched by both deforestation and stack-backing.
  const negRetFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_escapeRet"),
    params: [new Tuple("w", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      new Go.GoAssign("xs", new Go.GoCall(new Go.GoRef(new SymbolReference(prodSym)), [new Go.GoVar("w")])),
      new Go.GoReturn(new Go.GoVar("xs")),
    ]),
  });

  const out = printAll(SliceProducerFusion.optimizeDecls("M")([prodFn, consFn, negFn, negRetFn]));
  const consOut = out.split("func Call_M_consume")[1].split("func Call_M_escape(")[0];
  const negOut = out.split("func Call_M_escape(")[1].split("func Call_M_escapeRet(")[0];
  const negRetOut = out.split("func Call_M_escapeRet(")[1].split("func Call_M_gen___gopurs_into(")[0];
  assert.doesNotMatch(consOut, /Data_String_Common_Split/, "must fuse non-escaping Data_String_Common_Split loop");
  assert.match(consOut, /gopurs_runtime\.StringIndex/, "must stream split via StringIndex");
  assert.doesNotMatch(consOut, /Call_M_gen\(/, "must deforest non-escaping append-only producer call");
  assert.match(
    consOut,
    /al := gopurs_runtime\.BorrowStringArray\(Get_M_alpha\(\)\)[\s\S]*?for _, pos/,
    "must hoist pure BorrowStringArray(Get_*()) before outer range loop",
  );
  assert.match(negOut, /for _, item := range xs/, "post-loop len(xs) must fail closed on slice deforestation");
  assert.match(
    negRetOut,
    /Call_M_gen\(w\)/,
    "returned escaping slice must fail closed on both deforestation and stack-backing",
  );
});

test("ClosureCoalesce lifts 1- and 2-int64 immutable closures, coalesces nested ADTs in exact order, and fails closed on mutation/3-captures/raw/single-node", () => {
  const pureSym = generated("M")("Constructor_M_Pure");
  const putSym = generated("M")("Constructor_M_Put");
  const impSym = generated("M")("Constructor_M_Impure");
  const consSym = generated("M")("Constructor_M_Cons");
  const tupSym = generated("M")("Constructor_M_Tuple");
  const stepSym = generated("M")("Call_M_step");

  const mkBox = (hash, sym, args) =>
    new Go.GoBoxStructPointer(hash, new Go.GoConstructor("1", sym, [Go.TypeValue.value], args));

  // 1. Nested closures: outer captures x (int64), inner captures x and s2 (assigned from IntModPos64)
  //    AND inner returns a 3-node nested boxed ADT tree, while else branch returns a 1-node ADT.
  const nestedFn = new Go.GoFunctionDecl({
    name: stepSym,
    params: [new Tuple("x", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("s", Go.TypeValue.value)],
            [
              new Go.GoAssign(
                "s2",
                new Go.GoCall(rt("IntModPos64"), [
                  new Go.GoStructAccess(new Go.GoVar("s"), "IntVal"),
                  new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(97)]),
                ]),
              ),
              new Go.GoReturn(
                new Go.GoCall(rt("Func"), [
                  new Go.GoFuncBlock(
                    [new Tuple("_", Go.TypeValue.value)],
                    [
                      Go.rawGo("var __t_branch_0 gopurs_runtime.Value"),
                      Go.rawGo("{"),
                      new Go.GoIfElse(
                        new Go.GoBinOp("==", new Go.GoBinOp("&", new Go.GoVar("x"), new Go.GoInt(3)), new Go.GoInt(0)),
                        [
                          new Go.GoMutate(
                            "__t_branch_0",
                            mkBox("100", impSym, [
                              mkBox("200", putSym, [
                                new Go.GoVar("s2"),
                                mkBox("300", pureSym, [new Go.GoCall(rt("Int"), [new Go.GoVar("s2")])]),
                              ]),
                            ]),
                          ),
                          Go.rawGo("goto end_branch_0"),
                        ],
                        [],
                      ),
                      Go.rawGo("}"),
                      Go.rawGo("{"),
                      new Go.GoMutate(
                        "__t_branch_0",
                        mkBox("300", pureSym, [new Go.GoCall(rt("Int"), [new Go.GoVar("s2")])]),
                      ),
                      Go.rawGo("}"),
                      Go.rawGo("end_branch_0:"),
                      new Go.GoReturn(new Go.GoVar("__t_branch_0")),
                    ],
                    Go.TypeValue.value,
                  ),
                ]),
              ),
            ],
            Go.TypeValue.value,
          ),
        ]),
      ),
    ]),
  });

  // 2. Loop-local immutable int64 `var i int64 = i_loop` captured by 1-arg closure
  const loopCapFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_loopCap"),
    params: [new Tuple("i_loop", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoFor("lp", [
      Go.rawGo("var i int64 = i_loop"),
      new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
      new Go.GoReturn(
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("_u", Go.TypeValue.value)],
            [new Go.GoReturn(new Go.GoCall(new Go.GoRef(new SymbolReference(stepSym)), [new Go.GoVar("i")]))],
            Go.TypeValue.value,
          ),
        ]),
      ),
    ]),
  });

  // 3. Unboxed 2-node ADT coalescing: Cons(Tuple(a, b), nil)
  const unboxedAdtFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_unboxed"),
    params: [new Tuple("a", Go.TypeInt64.value), new Tuple("b", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "xs",
        new Go.GoConstructor(
          "1",
          consSym,
          [Go.TypeValue.value],
          [
            new Go.GoConstructor(
              "1",
              tupSym,
              [Go.TypeInt64.value, Go.TypeInt64.value],
              [new Go.GoVar("a"), new Go.GoVar("b")],
            ),
            new Go.GoConstructor("1", consSym, [Go.TypeValue.value], []),
          ],
        ),
      ),
      new Go.GoReturn(new Go.GoCall(rt("Box"), [new Go.GoVar("xs")])),
    ]),
  });

  // 4. Negative: mutated captured int64 MUST NOT lift
  const mutNegFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_mutNeg"),
    params: [new Tuple("m", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "f",
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("a", Go.TypeValue.value)],
            [
              new Go.GoReturn(
                new Go.GoCall(rt("Int"), [
                  new Go.GoBinOp("+", new Go.GoVar("m"), new Go.GoStructAccess(new Go.GoVar("a"), "IntVal")),
                ]),
              ),
            ],
            Go.TypeValue.value,
          ),
        ]),
      ),
      new Go.GoMutate("m", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(99)])),
      new Go.GoReturn(new Go.GoVar("f")),
    ]),
  });

  // 5. Negative: 3 int64 captures, non-int64 capture, or unanalyzed GoRaw MUST NOT lift
  const negMiscFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_negMisc"),
    params: [
      new Tuple("a", Go.TypeInt64.value),
      new Tuple("b", Go.TypeInt64.value),
      new Tuple("c", Go.TypeInt64.value),
      new Tuple("s", Go.TypeString.value),
    ],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "f3",
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("_", Go.TypeValue.value)],
            [
              new Go.GoReturn(
                new Go.GoCall(rt("Int"), [
                  new Go.GoBinOp("+", new Go.GoVar("a"), new Go.GoBinOp("+", new Go.GoVar("b"), new Go.GoVar("c"))),
                ]),
              ),
            ],
            Go.TypeValue.value,
          ),
        ]),
      ),
      new Go.GoAssign(
        "fStr",
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("_", Go.TypeValue.value)],
            [new Go.GoReturn(new Go.GoCall(rt("Str"), [new Go.GoVar("s")]))],
            Go.TypeValue.value,
          ),
        ]),
      ),
      new Go.GoAssign(
        "fRaw",
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("_", Go.TypeValue.value)],
            [new Go.GoReturn(new Go.GoCall(rt("Int"), [Go.rawGo("a + 1")]))],
            Go.TypeValue.value,
          ),
        ]),
      ),
      new Go.GoReturn(new Go.GoVar("f3")),
    ]),
  });

  const out = printAll(ClosureCoalesce.optimizeDecls("M")([nestedFn, loopCapFn, unboxedAdtFn, mutNegFn, negMiscFn]));
  const stepOut = out.split("func Call_M_step(")[1].split("func Call_M_loopCap(")[0];
  const loopOut = out.split("func Call_M_loopCap(")[1].split("func Call_M_unboxed(")[0];
  const unboxedOut = out.split("func Call_M_unboxed(")[1].split("func Call_M_mutNeg(")[0];
  const mutOut = out.split("func Call_M_mutNeg(")[1].split("func Call_M_negMisc(")[0];
  const negMiscOut = out.split("func Call_M_negMisc(")[1].split("func Cap")[0];
  const capOut = "func Cap" + out.split("func Cap").slice(1).join("func Cap");

  assert.match(stepOut, /gopurs_runtime\.FuncCapInt\(Cap1_M_/, "outer 1-int64 closure must lift to FuncCapInt");
  assert.match(
    capOut,
    /gopurs_runtime\.FuncCapInt2\(Cap2P_M_\d+, Cap2_M_\d+, s2, x\)/,
    "inner 2-int64 closure must lift to FuncCapInt2",
  );
  assert.match(
    loopOut,
    /gopurs_runtime\.FuncCapInt\(Cap1_M_\d+, i\)/,
    "immutable loop-local var i int64 must lift to FuncCapInt",
  );
  assert.match(
    capOut,
    /__adt_pack_0 := new\(struct\{ F0 Constructor_M_Impure\[gopurs_runtime\.Value\]; F1 Constructor_M_Put\[gopurs_runtime\.Value\]; F2 Constructor_M_Pure\[gopurs_runtime\.Value\] \}\)/,
    "3-node nested boxed ADT must coalesce into single pack struct",
  );
  assert.match(
    capOut,
    /&Constructor_M_Pure\[gopurs_runtime\.Value\]\{1, gopurs_runtime\.Int\(s2\)\}/,
    "single-node ADT branch must stay uncoalesced",
  );
  assert.match(
    unboxedOut,
    /__adt_pack_0 := new\(struct\{ F0 Constructor_M_Cons\[gopurs_runtime\.Value\]; F1 Constructor_M_Tuple\[int64, int64\] \}\)/,
    "unboxed 2-node ADT must coalesce into single pack struct",
  );
  assert.doesNotMatch(mutOut, /FuncCapInt/, "mutated int64 capture must fail closed");
  assert.doesNotMatch(negMiscOut, /FuncCapInt/, "3-int64, string, and raw-expr captures must fail closed");

  // 6. Non-escaping Apply-only local closure MUST stay unlifted so native_local_functions unboxes it,
  //    while an escaping inner closure inside it STILL lifts to FuncCapInt2.
  const applyOnlyFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_applyOnly"),
    params: [new Tuple("a", Go.TypeInt64.value), new Tuple("b", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "localThunk",
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("_", Go.TypeValue.value)],
            [
              new Go.GoReturn(
                new Go.GoCall(rt("Func"), [
                  new Go.GoFuncBlock(
                    [new Tuple("z", Go.TypeValue.value)],
                    [
                      new Go.GoReturn(
                        new Go.GoCall(rt("Int"), [
                          new Go.GoBinOp(
                            "+",
                            new Go.GoVar("a"),
                            new Go.GoBinOp("+", new Go.GoVar("b"), new Go.GoStructAccess(new Go.GoVar("z"), "IntVal")),
                          ),
                        ]),
                      ),
                    ],
                    Go.TypeValue.value,
                  ),
                ]),
              ),
            ],
            Go.TypeValue.value,
          ),
        ]),
      ),
      new Go.GoAssign(
        "res",
        new Go.GoCall(rt("Apply"), [new Go.GoVar("localThunk"), Go.rawGo("gopurs_runtime.Value{}")]),
      ),
      new Go.GoReturn(new Go.GoVar("res")),
    ]),
  });
  const applyOnlyOut = printAll(ClosureCoalesce.optimizeDecls("M")([applyOnlyFn]));
  const applyOnlyBody = applyOnlyOut.split("func Call_M_applyOnly(")[1].split("func Cap")[0];
  assert.match(
    applyOnlyBody,
    /localThunk := gopurs_runtime\.Func\(func\(_ gopurs_runtime\.Value\) gopurs_runtime\.Value/,
    "non-escaping Apply-only local closure must remain plain gopurs_runtime.Func",
  );
  assert.match(
    applyOnlyBody,
    /return gopurs_runtime\.FuncCapInt2\(Cap2P_M_\d+, Cap2_M_\d+, a, b\)/,
    "escaping inner closure returned from non-escaping local closure must still lift to FuncCapInt2",
  );

  // LocalReference (e.g. Call_local_* / Exec_local_*) inside a 1-int64 closure
  // captures a local Go function variable and MUST NOT be hoisted to top-level Cap1_*,
  // whereas a top-level SymbolReference inside the same closure shape MUST still lift.
  const localRefFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_localRefClosure"),
    params: [new Tuple("retries", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      Go.rawGo("var Call_local_M_go func(int64) gopurs_runtime.Value"),
      Go.rawGo("_ = Call_local_M_go"),
      new Go.GoMutate(
        "Call_local_M_go",
        new Go.GoFuncBlock(
          [new Tuple("n", Go.TypeInt64.value)],
          [
            new Go.GoReturn(
              new Go.GoCall(rt("Func"), [
                new Go.GoFuncBlock(
                  [new Tuple("_", Go.TypeValue.value)],
                  [
                    new Go.GoReturn(
                      new Go.GoCall(new Go.GoRef(new LocalReference("Call_local_M_go")), [
                        new Go.GoBinOp("-", new Go.GoVar("n"), new Go.GoInt(1)),
                      ]),
                    ),
                  ],
                  Go.TypeValue.value,
                ),
              ]),
            ),
          ],
          Go.TypeValue.value,
        ),
      ),
      new Go.GoReturn(
        new Go.GoCall(rt("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("_", Go.TypeValue.value)],
            [
              new Go.GoReturn(
                new Go.GoCall(new Go.GoRef(new SymbolReference(generated("M")("Call_M_topHelper"))), [
                  new Go.GoVar("retries"),
                ]),
              ),
            ],
            Go.TypeValue.value,
          ),
        ]),
      ),
    ]),
  });
  const localRefOut = printAll(ClosureCoalesce.optimizeDecls("M")([localRefFn]));
  assert.doesNotMatch(
    localRefOut,
    /func Cap\d+_M_\d+\([\s\S]*Call_local_M_go/,
    "closure calling GoRef (LocalReference) must never be hoisted into top-level Cap1_/Cap2_",
  );
  assert.match(
    localRefOut,
    /func Cap1_M_\d+\(retries int64, _ gopurs_runtime\.Value\) gopurs_runtime\.Value \{[\s\S]*Call_M_topHelper\(retries\)/,
    "closure calling top-level GoRef (SymbolReference) with 1 int64 capture must still lift to Cap1_",
  );
});

test("SliceProducerFusion promotes linear loop slice producers to stack-backed ___gopurs_into at non-escaping sites and fails closed on escape or aliased producers", () => {
  const parseSym = generated("M")("Call_M_parseFields");
  const aliasProdSym = generated("M")("Call_M_aliasProd");

  // 1. Linear TCO-loop slice producer (mirrors parseCsvFields)
  const parseFn = new Go.GoFunctionDecl({
    name: parseSym,
    params: [new Tuple("line", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      Go.rawGo("{"),
      Go.rawGo("var i_loop int64 = int64(0)"),
      Go.rawGo("var acc_loop []string = []string{}"),
      new Go.GoFor("lp", [
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("var acc []string = acc_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoInt(5)),
          [new Go.GoReturn(new Go.GoCall(rt("AppendGrow"), [new Go.GoVar("acc"), new Go.GoVar("line")]))],
          [],
        ),
        new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoMutate("acc_loop", new Go.GoCall(rt("AppendGrow"), [new Go.GoVar("acc"), new Go.GoVar("line")])),
        new Go.GoContinue("lp"),
      ]),
      Go.rawGo("}"),
    ]),
  });

  // 2. Negative producer: aliases `acc` into a second slice before appending -> MUST NOT generate ___gopurs_into
  const aliasProdFn = new Go.GoFunctionDecl({
    name: aliasProdSym,
    params: [new Tuple("line", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      Go.rawGo("var acc []string = []string{}"),
      new Go.GoAssign("other", new Go.GoVar("acc")),
      new Go.GoMutate("acc", new Go.GoCall(rt("AppendGrow"), [new Go.GoVar("acc"), new Go.GoVar("line")])),
      new Go.GoReturn(new Go.GoVar("other")),
    ]),
  });

  // 3. Positive consumer: calls parseFields and only indexes via arrayIndex IIFE
  const goodConsumer = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_useNonEscaping"),
    params: [new Tuple("line", Go.TypeString.value)],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoAssign("cols", new Go.GoCall(new Go.GoRef(new SymbolReference(parseSym)), [new Go.GoVar("line")])),
      new Go.GoAssign("arg0", new Go.GoVar("cols")),
      new Go.GoAssign("idx", new Go.GoInt(1)),
      new Go.GoAssign(
        "mv",
        new Go.GoCall(
          new Go.GoFuncLit(
            [],
            [
              new Go.GoAssign("val", new Go.GoVar("arg0")),
              new Go.GoAssign("src", new Go.GoVar("val")),
              new Go.GoIfElse(
                new Go.GoBinOp(
                  "<",
                  new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar("idx")]),
                  new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoCall(new Go.GoVar("len"), [Go.rawGo("src")])]),
                ),
                [
                  new Go.GoReturn(
                    new Go.GoStructValue(
                      "Data.Maybe.Maybe",
                      [Go.TypeString.value, Go.TypeBool.value],
                      [new Go.GoIndex(Go.rawGo("(src)"), new Go.GoVar("idx")), Go.rawGo("true")],
                    ),
                  ),
                ],
                [],
              ),
            ],
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [Go.TypeString.value, Go.TypeBool.value],
              [new Go.GoString(""), Go.rawGo("false")],
            ),
            new Go.TypeStructValue("Data.Maybe.Maybe", [Go.TypeString.value, Go.TypeBool.value]),
          ),
          [],
        ),
      ),
      new Go.GoReturn(new Go.GoStructAccess(new Go.GoVar("mv"), "V0")),
    ]),
  });

  // 4. Negative consumer: returns `cols` (escaping!) + calls aliasProd (non-linear producer!)
  const badConsumer = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_useEscaping"),
    params: [new Tuple("line", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      new Go.GoAssign("a", new Go.GoCall(new Go.GoRef(new SymbolReference(aliasProdSym)), [new Go.GoVar("line")])),
      new Go.GoAssign("n", new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("a")])),
      Go.rawGo("_ = n"),
      new Go.GoAssign("cols", new Go.GoCall(new Go.GoRef(new SymbolReference(parseSym)), [new Go.GoVar("line")])),
      new Go.GoReturn(new Go.GoVar("cols")),
    ]),
  });

  const out = printAll(SliceProducerFusion.optimizeDecls("M")([parseFn, aliasProdFn, goodConsumer, badConsumer]));
  const goodOut = out.split("func Call_M_useNonEscaping(")[1].split("func Call_M_useEscaping(")[0];
  const badOut = out.split("func Call_M_useEscaping(")[1].split("func Call_M_parseFields___gopurs_into(")[0];
  const intoOut = out.split("func Call_M_parseFields___gopurs_into(")[1] || "";

  assert.match(goodOut, /var __sbuf_0 \[8\]string/, "non-escaping call must allocate stack [8]T scratch buffer");
  assert.match(
    goodOut,
    /cols := Call_M_parseFields___gopurs_into\(line, __sbuf_0\[:0\]\)/,
    "non-escaping call must invoke ___gopurs_into with stack slice",
  );
  assert.match(
    intoOut,
    /var acc_loop \[\]string = __gopurs_sbuf/,
    "___gopurs_into must seed accumulator from __gopurs_sbuf",
  );
  assert.doesNotMatch(badOut, /___gopurs_into/, "escaping slice and aliased producer must both fail closed");
  assert.doesNotMatch(out, /Call_M_aliasProd___gopurs_into/, "aliased producer must not generate ___gopurs_into");
});

test("TailReturnPass eliminates multi-line anonymous record struct tail temporaries and rejects multi-statement raw declarations", () => {
  const multiLineDecl = "var __t0 struct{\n\tP_acc int64\n\tP_tick int64\n}";
  const body = new Go.GoBlock([
    Go.rawGo(multiLineDecl),
    new Go.GoIfElse(
      new Go.GoBinOp(">", new Go.GoVar("x"), new Go.GoInt(0)),
      [new Go.GoMutate("__t0", new Go.GoVar("a"))],
      [new Go.GoMutate("__t0", new Go.GoVar("b"))],
    ),
    new Go.GoReturn(new Go.GoVar("__t0")),
  ]);
  const fn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_recTail"),
    params: [new Tuple("x", Go.TypeInt64.value)],
    result: Go.TypeValue.value,
    body,
  });
  const printed = printGoDecl(fn);
  assert.doesNotMatch(printed, /var __t0/, "multi-line record struct tail temp must be eliminated");
  assert.match(printed, /return a[\s\S]*return b/, "both branches must return directly");

  // Negative: raw fragment with second statement after newline at depth 0 must NOT be treated as single var decl.
  const badBody = new Go.GoBlock([
    Go.rawGo("var __t1 int64\nx = 2"),
    new Go.GoIfElse(
      new Go.GoBinOp(">", new Go.GoVar("x"), new Go.GoInt(0)),
      [new Go.GoMutate("__t1", new Go.GoInt(1))],
      [new Go.GoMutate("__t1", new Go.GoInt(2))],
    ),
    new Go.GoReturn(new Go.GoVar("__t1")),
  ]);
  const badOpt = TailReturnPass.optimize(badBody);
  const badFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_badDecl"),
    params: [new Tuple("x", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: badOpt,
  });
  assert.match(printGoDecl(badFn), /var __t1 int64/, "multi-statement raw var decl must fail closed");
});
