import assert from "node:assert/strict";
import test from "node:test";
import * as DataTuple from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as StringWriterSpec from "../../../output/Gopurs.Opt.Fusion.StringWriterSpec/index.js";
import * as AsciiVersion from "../../../output/Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion/index.js";

function rtCall(name, args) {
  return new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name), args);
}

function symRef(owner, name) {
  return new Go.GoRef(new GoSymbol.SymbolReference(GoSymbol.generated(owner)(name)));
}

function makeDecl(name, params, result, body) {
  return new Go.GoFunctionDecl({
    name: GoSymbol.generated("TestMod")(name),
    params,
    result,
    body,
  });
}

test("AsciiVersion lowers dominated 1-byte ASCII comparisons, WriteString/AppendStr, SliceTake/DropASCII, and unboxes byte Maybe", () => {
  const takeIIFE = new Go.GoCall(
    new Go.GoFuncBlock(
      [new DataTuple.Tuple("_n", Go.TypeInt64.value), new DataTuple.Tuple("_s", Go.TypeString.value)],
      [
        new Go.GoIfElse(new Go.GoVar("__ascii_s"), [new Go.GoReturn(new Go.GoVar("_s"))], []),
        new Go.GoReturn(rtCall("StringTakeCU", [new Go.GoVar("_n"), new Go.GoVar("_s")])),
      ],
      Go.TypeString.value,
    ),
    [new Go.GoVar("i"), new Go.GoVar("s")],
  );

  const fn = makeDecl(
    "Call_TestMod_scan",
    [new DataTuple.Tuple("s", Go.TypeString.value), new DataTuple.Tuple("needle", Go.TypeString.value)],
    Go.TypeString.value,
    new Go.GoBlock([
      Go.rawGo("__ascii_s := gopurs_runtime.StringIsASCIIFast(s)"),
      Go.rawGo("_ = __ascii_s"),
      Go.rawGo("var sb gopurs_runtime.StringBuilder"),
      new Go.GoFor("lp", [
        new Go.GoAssign("pre", takeIIFE),
        new Go.GoMutate("_", new Go.GoVar("pre")),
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
        new Go.GoMutate("_", new Go.GoVar("ch")),
        new Go.GoIfElse(
          Go.rawGo("(!ch.V1)"),
          [new Go.GoReturn(new Go.GoCall(new Go.GoSelector(new Go.GoVar("sb"), "String"), []))],
          [],
        ),
        new Go.GoIfElse(
          new Go.GoBinOp(
            "&&",
            new Go.GoSelector(new Go.GoVar("ch"), "V1"),
            new Go.GoBinOp("==", new Go.GoSelector(new Go.GoVar("ch"), "V0"), new Go.GoString(",")),
          ),
          [new Go.GoCall(new Go.GoSelector(new Go.GoVar("sb"), "WriteString"), [new Go.GoString(";")])],
          [],
        ),
        new Go.GoIfElse(
          new Go.GoBinOp(
            "&&",
            new Go.GoSelector(new Go.GoVar("ch"), "V1"),
            new Go.GoBinOp("==", new Go.GoVar("needle"), new Go.GoSelector(new Go.GoVar("ch"), "V0")),
          ),
          [
            new Go.GoCall(new Go.GoSelector(new Go.GoVar("sb"), "WriteString"), [
              new Go.GoSelector(new Go.GoVar("ch"), "V0"),
            ]),
          ],
          [],
        ),
      ]),
    ]),
  );

  const out = AsciiVersion.versionAsciiLoops([fn]);
  const text = out.map(printGoDecl).join("\n");
  assert.match(text, /gopurs_runtime\.SliceTakeASCII\(i, s\)/);
  assert.match(text, /var __cu_c_1 byte/);
  assert.match(text, /__cu_c_1 = s\[i\]; __cu_ok_1 = true/);
  assert.match(text, /\(__cu_c_1\) == \(byte\(44\)\)/);
  assert.match(text, /sb\.WriteByte\(byte\(59\)\)/);
  assert.match(text, /sb\.WriteByte\(__cu_c_1\)/);
  assert.match(text, /\(len\(needle\)\) == \(1\)/);
  assert.match(text, /!\(__cu_ok_1\)/);
});

test("AsciiVersion fails closed on byte-Maybe unboxing when V0 escapes as string or non-ASCII literal is compared", () => {
  const fn = makeDecl(
    "Call_TestMod_escapeChar",
    [new DataTuple.Tuple("s", Go.TypeString.value)],
    Go.TypeString.value,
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
          new Go.GoSelector(new Go.GoVar("ch"), "V1"),
          [
            new Go.GoIfElse(
              new Go.GoBinOp("==", new Go.GoSelector(new Go.GoVar("ch"), "V0"), new Go.GoString("é")),
              [new Go.GoReturn(new Go.GoSelector(new Go.GoVar("ch"), "V0"))],
              [],
            ),
          ],
          [],
        ),
      ]),
    ]),
  );

  const out = AsciiVersion.versionAsciiLoops([fn]);
  const text = out.map(printGoDecl).join("\n");
  assert.doesNotMatch(text, /var __cu_c_1 byte/, "must not unbox when V0 escapes as a string");
  assert.match(text, /\(ch\.V0\) == \("é"\)/, "must not rewrite non-ASCII string literal to single byte");
});

test("StringWriterSpec synthesizes Write_ companions for recursive concat/ShowInt/JoinWith+arrayMap and local StringBuilder loops", () => {
  const escapeFn = makeDecl(
    "Call_TestMod_esc",
    [new DataTuple.Tuple("s", Go.TypeString.value)],
    Go.TypeString.value,
    new Go.GoBlock([
      Go.rawGo("var __loop_res_1 string"),
      new Go.GoBlock([
        Go.rawGo("var acc__sb gopurs_runtime.StringBuilder"),
        Go.rawGo("_ = &acc__sb"),
        new Go.GoCall(new Go.GoSelector(new Go.GoVar("acc__sb"), "WriteString"), [new Go.GoVar("s")]),
        new Go.GoMutate("__loop_res_1", new Go.GoCall(new Go.GoSelector(new Go.GoVar("acc__sb"), "String"), [])),
      ]),
      new Go.GoReturn(
        rtCall("ConcatString3", [new Go.GoString('"'), new Go.GoVar("__loop_res_1"), new Go.GoString('"')]),
      ),
    ]),
  );

  const renderFn = makeDecl(
    "Call_TestMod_render",
    [new DataTuple.Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeString.value,
    new Go.GoBlock([
      new Go.GoAssign(
        "itemFn",
        new Go.GoFuncBlock(
          [new DataTuple.Tuple("x", Go.TypeInt64.value)],
          [
            new Go.GoReturn(
              rtCall("ConcatString3", [
                new Go.GoCall(symRef("TestMod", "Call_TestMod_esc"), [new Go.GoString("k")]),
                new Go.GoString(":"),
                new Go.GoCall(symRef("Data_Show", "Data_Show_ShowIntImpl"), [new Go.GoVar("x")]),
              ]),
            ),
          ],
          Go.TypeString.value,
        ),
      ),
      new Go.GoReturn(
        rtCall("ConcatString3", [
          new Go.GoString("["),
          new Go.GoCall(
            new Go.GoSelector(
              new Go.GoCall(symRef("Data_String_Common", "Data_String_Common_JoinWith"), [
                new Go.GoString(","),
                new Go.GoCall(
                  new Go.GoFuncLit(
                    [],
                    [
                      new Go.GoAssign(
                        "res_go_map",
                        new Go.GoCall(new Go.GoVar("make"), [
                          Go.rawGo("[]string"),
                          new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("xs")]),
                        ]),
                      ),
                      new Go.GoForRange("i, v := range xs", [
                        new Go.GoMutate("res_go_map[i]", new Go.GoCall(new Go.GoVar("itemFn"), [new Go.GoVar("v")])),
                      ]),
                    ],
                    new Go.GoVar("res_go_map"),
                    new Go.TypeNativeArray(Go.TypeString.value),
                  ),
                  [],
                ),
              ]),
              "StrVal",
            ),
            [],
          ),
          new Go.GoString("]"),
        ]),
      ),
    ]),
  );

  const out = StringWriterSpec.optimizeDecls("TestMod")([escapeFn, renderFn]);
  const text = out.map(printGoDecl).join("\n");

  assert.match(text, /func Write_TestMod_esc\(__wsb \*gopurs_runtime\.StringBuilder, s string\)/);
  assert.doesNotMatch(text, /var acc__sb gopurs_runtime\.StringBuilder/, "local StringBuilder must fuse into __wsb");
  const escBody = text.slice(text.indexOf("func Write_TestMod_esc"), text.indexOf("func Call_TestMod_esc"));
  const quoteWrites = escBody.match(/__wsb\.WriteByte\(byte\(34\)\)/g) || [];
  assert.equal(quoteWrites.length, 2, "must emit both opening prefix and closing suffix quotes around fused sb loop");
  assert.ok(
    escBody.indexOf("__wsb.WriteByte(byte(34))") < escBody.indexOf("__wsb.WriteString(s)"),
    "opening prefix quote must appear BEFORE the fused StringBuilder loop writes",
  );
  assert.match(text, /func Write_TestMod_render\(__wsb \*gopurs_runtime\.StringBuilder, xs \[\]int64\)/);
  assert.match(text, /Write_TestMod_esc\(__wsb, "k"\)/);
  assert.match(text, /__wsb\.WriteInt\(x\)/);
  assert.doesNotMatch(text, /Data_String_Common_JoinWith/, "JoinWith+arrayMap must stream into __wsb");
  assert.doesNotMatch(text, /make\(\[\]string/, "intermediate []string slice must be eliminated");
  assert.match(text, /return __wsb\.Finish\(\)/);
});

test("StringWriterSpec fails closed when local StringBuilder uses Reset/Len or result is duplicated", () => {
  const resetFn = makeDecl(
    "Call_TestMod_usesReset",
    [new DataTuple.Tuple("s", Go.TypeString.value)],
    Go.TypeString.value,
    new Go.GoBlock([
      Go.rawGo("var acc__sb gopurs_runtime.StringBuilder"),
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("acc__sb"), "Reset"), []),
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("acc__sb"), "WriteString"), [new Go.GoVar("s")]),
      new Go.GoReturn(new Go.GoCall(new Go.GoSelector(new Go.GoVar("acc__sb"), "String"), [])),
    ]),
  );

  const dupFn = makeDecl(
    "Call_TestMod_dupRes",
    [new DataTuple.Tuple("s", Go.TypeString.value)],
    Go.TypeString.value,
    new Go.GoBlock([
      Go.rawGo("var __loop_res_1 string"),
      new Go.GoBlock([
        Go.rawGo("var acc__sb gopurs_runtime.StringBuilder"),
        new Go.GoCall(new Go.GoSelector(new Go.GoVar("acc__sb"), "WriteString"), [new Go.GoVar("s")]),
        new Go.GoMutate("__loop_res_1", new Go.GoCall(new Go.GoSelector(new Go.GoVar("acc__sb"), "String"), [])),
      ]),
      new Go.GoReturn(rtCall("ConcatString", [new Go.GoVar("__loop_res_1"), new Go.GoVar("__loop_res_1")])),
    ]),
  );

  const out = StringWriterSpec.optimizeDecls("TestMod")([resetFn, dupFn]);
  const text = out.map(printGoDecl).join("\n");
  assert.doesNotMatch(text, /Write_TestMod_usesReset/, "Reset-using StringBuilder must not be specialized/fused");
  // dupFn still gets Write_ because of ConcatString, but MUST keep its local acc__sb instead of fusing it
  assert.match(text, /var acc__sb gopurs_runtime\.StringBuilder/, "duplicated loop result must not fuse local sb");
});

test("StringWriterSpec rewrites top-level GoFor TCO bodies and isolates colliding JoinWith arrayMap scopes", () => {
  const tcoFn = makeDecl(
    "Call_TestMod_tcoStr",
    [new DataTuple.Tuple("x_loop", Go.TypeString.value)],
    Go.TypeString.value,
    new Go.GoFor("tcoStr", [
      new Go.GoIfElse(
        new Go.GoBinOp("==", new Go.GoVar("x_loop"), new Go.GoString("")),
        [new Go.GoReturn(rtCall("ConcatString", [new Go.GoString("done:"), new Go.GoVar("x_loop")]))],
        [new Go.GoMutate("x_loop", new Go.GoString("")), new Go.GoContinue("tcoStr")],
      ),
    ]),
  );

  const mkJoinMap = (arrExpr) =>
    new Go.GoCall(
      new Go.GoSelector(
        new Go.GoCall(new Go.GoVar("Data_String_Common_JoinWith"), [
          new Go.GoString(", "),
          new Go.GoCall(
            new Go.GoFuncLit(
              [],
              [
                new Go.GoAssign("arr_val_arrayMap4", arrExpr),
                new Go.GoAssign("arr_go_arrayMap4", new Go.GoVar("arr_val_arrayMap4")),
                new Go.GoAssign("res_go_arrayMap4", Go.rawGo("make([]string, len(arr_go_arrayMap4))")),
                new Go.GoForRange("i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4", [
                  new Go.GoMutate("res_go_arrayMap4[i_arrayMap4]", new Go.GoVar("v_arrayMap4")),
                ]),
              ],
              new Go.GoVar("res_go_arrayMap4"),
              new Go.TypeNativeArray(Go.TypeString.value),
            ),
            [],
          ),
        ]),
        "StrVal",
      ),
      [],
    );

  const multiJoinFn = makeDecl(
    "Call_TestMod_multiJoin",
    [
      new DataTuple.Tuple("a", new Go.TypeNativeArray(Go.TypeString.value)),
      new DataTuple.Tuple("b", new Go.TypeNativeArray(Go.TypeString.value)),
    ],
    Go.TypeString.value,
    new Go.GoBlock([
      new Go.GoReturn(
        rtCall("ConcatString3", [mkJoinMap(new Go.GoVar("a")), new Go.GoString("|"), mkJoinMap(new Go.GoVar("b"))]),
      ),
    ]),
  );

  const out = StringWriterSpec.optimizeDecls("TestMod")([tcoFn, multiJoinFn]);
  const text = out.map(printGoDecl).join("\n");
  const tcoSection = text.slice(text.indexOf("func Write_TestMod_tcoStr"), text.indexOf("func Call_TestMod_tcoStr"));
  assert.doesNotMatch(tcoSection, /return gopurs_runtime\.ConcatString/, "GoFor TCO body must rewrite string returns");
  assert.match(tcoSection, /__wsb\.WriteString\("done:"\)/);

  const multiSection = text.slice(
    text.indexOf("func Write_TestMod_multiJoin"),
    text.indexOf("func Call_TestMod_multiJoin"),
  );
  const blockCount = (multiSection.match(/\{\narr_val_arrayMap4 :=/g) ?? []).length;
  assert.equal(blockCount, 2, "each fused JoinWith arrayMap loop must be isolated in its own GoBlock");
});
