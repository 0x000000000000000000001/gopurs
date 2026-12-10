import assert from "node:assert/strict";
import test from "node:test";
import * as DataTuple from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as LinearArraySnoc from "../../../output/Gopurs.Opt.Linear.LinearArraySnoc/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";
import * as SpanFastScan from "../../../output/Gopurs.Opt.Linear.OwnedListLoops.SpanFastScan/index.js";

const { Tuple } = DataTuple;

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

test("Wave F1: ShortStrHoist hoists read-only OrdMapBorrowStrShort and OrdStrShortPrep3 out of nested loops and fails closed on mutation", () => {
  const mkMember3If = (dictName) =>
    new Go.GoIfElse(
      Go.rawGo(`cand, __omk_ok := gopurs_runtime.OrdMapMemberStr3Key(pre, ch, suf, ${dictName}); __omk_ok`),
      [
        new Go.GoMutate("_", new Go.GoVar("cand")),
        new Go.GoMutate("hits", rtCall("IntAdd", [new Go.GoVar("hits"), new Go.GoInt(1)])),
      ],
      [],
    );

  // Positive: dict copied via single-copy alias inside IIFE, pre/suf loop-invariant in inner loop.
  const posDecl = makeDecl(
    "Call_Test_scanWords",
    [new Tuple("dict", Go.TypeValue.value), new Tuple("words", new Go.TypeNativeArray(Go.TypeString.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("hits", new Go.GoInt(0)),
      new Go.GoForRange("_, w := range words", [
        new Go.GoCall(
          new Go.GoFuncBlock(
            [],
            [
              new Go.GoAssign("dictAlias", new Go.GoVar("dict")),
              new Go.GoAssign("pre", rtCall("SliceTakeASCII", [new Go.GoInt(1), new Go.GoVar("w")])),
              new Go.GoAssign("suf", rtCall("SliceDropASCII", [new Go.GoInt(2), new Go.GoVar("w")])),
              new Go.GoForRange("_, ch := range alpha", [mkMember3If("dictAlias")]),
              new Go.GoReturn(new Go.GoInt(0)),
            ],
            Go.TypeInt64.value,
          ),
          [],
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("hits")),
    ]),
  );

  const posOut = printGoDecl(LinearOrdMapOwned.hoistShortStrMemberDecls([posDecl])[0]);
  assert.match(posOut, /__om_ss_0, __om_ss_ok_0 := gopurs_runtime\.OrdMapBorrowStrShort\(dict\)/);
  assert.match(posOut, /__om_pk_1, __om_sh_1, __om_pk_ok_1 := gopurs_runtime\.OrdStrShortPrep3\(pre, suf\)/);
  assert.match(posOut, /__om_ss_0\.LookupPacked\(__om_pk_1 \| \(uint64\(ch\[0\]\) << __om_sh_1\)\)/);
  assert.match(posOut, /gopurs_runtime\.OrdMapMemberStr3Key\(pre, ch, suf, dictAlias\)/);
  // Borrow must appear before the outer loop; prep3 before the inner loop.
  assert.ok(posOut.indexOf("OrdMapBorrowStrShort(dict)") < posOut.indexOf("for _, w := range words"));
  assert.ok(posOut.indexOf("OrdStrShortPrep3(pre, suf)") < posOut.indexOf("for _, ch := range alpha"));

  // Negative 1a: dict is mutated in outer loop -> MUST NOT hoist outside outer loop (only before read-only inner loop).
  const negMutDictOuter = makeDecl(
    "Call_Test_mutDictOuter",
    [new Tuple("dict", Go.TypeValue.value), new Tuple("words", new Go.TypeNativeArray(Go.TypeString.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("hits", new Go.GoInt(0)),
      new Go.GoForRange("_, w := range words", [
        new Go.GoMutate(
          "dict",
          rtCall("OrdMapInsertStr", [new Go.GoVar("w"), new Go.GoVar("dict"), new Go.GoVar("dict")]),
        ),
        new Go.GoAssign("pre", new Go.GoString("a")),
        new Go.GoAssign("suf", new Go.GoString("b")),
        new Go.GoForRange("_, ch := range alpha", [mkMember3If("dict")]),
      ]),
      new Go.GoReturn(new Go.GoVar("hits")),
    ]),
  );
  const negDictOuterOut = printGoDecl(LinearOrdMapOwned.hoistShortStrMemberDecls([negMutDictOuter])[0]);
  assert.ok(negDictOuterOut.indexOf("for _, w := range words") < negDictOuterOut.indexOf("OrdMapBorrowStrShort(dict)"));

  // Negative 1b: dict is mutated inside the inner loop itself -> fail closed completely.
  const negMutDictInner = makeDecl(
    "Call_Test_mutDictInner",
    [new Tuple("dict", Go.TypeValue.value), new Tuple("alpha", new Go.TypeNativeArray(Go.TypeString.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("hits", new Go.GoInt(0)),
      new Go.GoAssign("pre", new Go.GoString("a")),
      new Go.GoAssign("suf", new Go.GoString("b")),
      new Go.GoForRange("_, ch := range alpha", [
        new Go.GoMutate(
          "dict",
          rtCall("OrdMapInsertStr", [new Go.GoVar("ch"), new Go.GoVar("dict"), new Go.GoVar("dict")]),
        ),
        mkMember3If("dict"),
      ]),
      new Go.GoReturn(new Go.GoVar("hits")),
    ]),
  );
  const negDictInnerOut = printGoDecl(LinearOrdMapOwned.hoistShortStrMemberDecls([negMutDictInner])[0]);
  assert.doesNotMatch(negDictInnerOut, /OrdMapBorrowStrShort/);
  assert.doesNotMatch(negDictInnerOut, /LookupPacked/);

  // Negative 2: pre is mutated inside the inner loop -> fail closed on prep3/LookupPacked.
  const negMutPre = makeDecl(
    "Call_Test_mutPre",
    [new Tuple("dict", Go.TypeValue.value), new Tuple("alpha", new Go.TypeNativeArray(Go.TypeString.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("hits", new Go.GoInt(0)),
      new Go.GoAssign("pre", new Go.GoString("a")),
      new Go.GoAssign("suf", new Go.GoString("b")),
      new Go.GoForRange("_, ch := range alpha", [new Go.GoMutate("pre", new Go.GoVar("ch")), mkMember3If("dict")]),
      new Go.GoReturn(new Go.GoVar("hits")),
    ]),
  );
  const negPreOut = printGoDecl(LinearOrdMapOwned.hoistShortStrMemberDecls([negMutPre])[0]);
  assert.doesNotMatch(negPreOut, /OrdStrShortPrep3/);
  assert.doesNotMatch(negPreOut, /LookupPacked/);
});

test("Wave F2: SpanFastScan emits bounded delimiter fast-scan for ASCII span loops and fails closed on range guards or state mutation", () => {
  const mkSpanAppend = () =>
    new Go.GoIfElse(
      Go.rawGo("cur__sb_lo == -1 && uint64(__cu_i) < uint64(len(line))"),
      [
        new Go.GoMutate("cur__sb_lo", Go.rawGo("int(__cu_i)")),
        new Go.GoMutate("cur__sb_hi", Go.rawGo("int(__cu_i) + 1")),
      ],
      [
        new Go.GoIfElse(
          Go.rawGo("cur__sb_lo >= 0 && int(__cu_i) == cur__sb_hi && cur__sb_hi < len(line)"),
          [Go.rawGo("cur__sb_hi++")],
          [
            new Go.GoIfElse(
              Go.rawGo("cur__sb_lo >= 0"),
              [new Go.GoMutate("cur__sb", Go.rawGo("append(cur__sb[:0], line[cur__sb_lo:cur__sb_hi]...)"))],
              [],
            ),
            new Go.GoMutate("cur__sb_lo", Go.rawGo("-2")),
            new Go.GoMutate(
              "cur__sb",
              new Go.GoCall(new Go.GoVar("append"), [new Go.GoVar("cur__sb"), new Go.GoVar("__cu_c")]),
            ),
          ],
        ),
      ],
    );

  const mkLoop = (guards, extraDefaultStmts) =>
    new Go.GoFor("scan_loop", [
      Go.rawGo("if false { continue scan_loop }"),
      new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
      new Go.GoMutate("var n int64", new Go.GoVar("n_loop")),
      new Go.GoMutate("var inQ bool", new Go.GoVar("inQ_loop")),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
        [new Go.GoReturn(new Go.GoVar("acc"))],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoAssign("__cu_i", new Go.GoVar("i")),
      new Go.GoAssign("__cu_s", new Go.GoVar("line")),
      Go.rawGo("var __cu_c byte"),
      Go.rawGo("var __cu_ok bool"),
      Go.rawGo("if uint64(__cu_i) < uint64(len(__cu_s)) { __cu_c = __cu_s[__cu_i]; __cu_ok = true }"),
      new Go.GoIfElse(
        new Go.GoVar("__cu_ok"),
        [
          Go.rawGo("var __t0 []string"),
          ...guards,
          Go.rawGo("{"),
          new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
          new Go.GoMutate("n_loop", new Go.GoVar("n")),
          new Go.GoMutate("inQ_loop", new Go.GoVar("inQ")),
          ...extraDefaultStmts,
          mkSpanAppend(),
          new Go.GoContinue("scan_loop"),
          Go.rawGo("}"),
          new Go.GoReturn(new Go.GoVar("__t0")),
        ],
        [new Go.GoReturn(new Go.GoVar("acc"))],
      ),
      Go.rawGo("}"),
    ]);

  // Positive: 2 exact byte-delimiter guards (`"` and `, && !inQ`).
  const posLoop = mkLoop(
    [
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp("==", new Go.GoVar("__cu_c"), new Go.GoCall(new Go.GoVar("byte"), [new Go.GoInt(34)])),
        [
          new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
          new Go.GoContinue("scan_loop"),
        ],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(
          "&&",
          new Go.GoBinOp("==", new Go.GoVar("__cu_c"), new Go.GoCall(new Go.GoVar("byte"), [new Go.GoInt(44)])),
          new Go.GoBinOp("!=", new Go.GoVar("inQ"), Go.rawGo("true")),
        ),
        [
          new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
          new Go.GoContinue("scan_loop"),
        ],
        [],
      ),
      Go.rawGo("}"),
    ],
    [],
  );

  const posOut = printGoExpr(SpanFastScan.optimizeExpr(posLoop));
  assert.match(posOut, /__sfs_lim := int64\(len\(line\)\)/);
  assert.match(posOut, /if n < __sfs_lim \{ __sfs_lim = n \}/);
  assert.match(posOut, /for __sfs_j < __sfs_lim && line\[__sfs_j\] != byte\(34\) && line\[__sfs_j\] != byte\(44\)/);
  assert.match(posOut, /cur__sb_hi = int\(__sfs_j\)/);
  assert.match(posOut, /append\(cur__sb, line\[i:__sfs_j\]\.\.\.\)/);

  // Negative 1: range guard (`__cu_c >= byte(48)`) -> fail closed.
  const negRange = mkLoop(
    [
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("__cu_c"), new Go.GoCall(new Go.GoVar("byte"), [new Go.GoInt(48)])),
        [new Go.GoContinue("scan_loop")],
        [],
      ),
      Go.rawGo("}"),
    ],
    [],
  );
  assert.doesNotMatch(printGoExpr(SpanFastScan.optimizeExpr(negRange)), /__sfs_lim/);

  // Negative 2: default arm mutates another state variable (`inQ_loop = true`) -> fail closed.
  const negState = mkLoop(
    [
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp("==", new Go.GoVar("__cu_c"), new Go.GoCall(new Go.GoVar("byte"), [new Go.GoInt(44)])),
        [new Go.GoContinue("scan_loop")],
        [],
      ),
      Go.rawGo("}"),
    ],
    [new Go.GoMutate("inQ_loop", Go.rawGo("true"))],
  );
  assert.doesNotMatch(printGoExpr(SpanFastScan.optimizeExpr(negState)), /__sfs_lim/);
});

test("Wave F3: LinearArraySnoc TailDrain rewrites absorbing slice drains to capped subslices/bulk appends and fails closed when non-absorbing", () => {
  const snocRef = new Go.GoRef(
    new GoSymbol.SymbolReference(GoSymbol.generated("Data_Array")("Call_Data_Array_snoc__int")),
  );
  const resRecTy = new Go.TypeRecord([
    new Tuple("filled", Go.TypeInt64.value),
    new Tuple("rem", Go.TypeInt64.value),
    new Tuple("rest", new Go.TypeNativeArray(Go.TypeInt64.value)),
  ]);
  const retRec = new Go.GoRecordDict(resRecTy, [
    new Tuple("filled", new Go.GoVar("filled")),
    new Tuple("rem", new Go.GoVar("rem")),
    new Tuple("rest", new Go.GoVar("kept")),
  ]);

  const mkDrainFn = (remNextExpr, filledNextExpr) =>
    makeDecl(
      "Call_Test_drain",
      [new Tuple("qty", Go.TypeInt64.value), new Tuple("queue", new Go.TypeNativeArray(Go.TypeInt64.value))],
      resRecTy,
      new Go.GoBlock([
        new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
        new Go.GoMutate(
          "var n_loop int64",
          new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("queue")])]),
        ),
        new Go.GoMutate("var rem_loop int64", new Go.GoVar("qty")),
        new Go.GoMutate("var filled_loop int64", new Go.GoInt(0)),
        new Go.GoMutate("var kept_loop []int64", Go.rawGo("[]int64{}")),
        new Go.GoFor("drain_loop", [
          Go.rawGo("if false { continue drain_loop }"),
          new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
          new Go.GoMutate("var n int64", new Go.GoVar("n_loop")),
          new Go.GoMutate("var rem int64", new Go.GoVar("rem_loop")),
          new Go.GoMutate("var filled int64", new Go.GoVar("filled_loop")),
          new Go.GoMutate("var kept []int64", new Go.GoVar("kept_loop")),
          Go.rawGo("{"),
          new Go.GoIfElse(new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")), [new Go.GoReturn(retRec)], []),
          Go.rawGo("}"),
          Go.rawGo("{"),
          new Go.GoAssign("a_arg", new Go.GoVar("queue")),
          new Go.GoAssign("i_arg", new Go.GoVar("i")),
          new Go.GoAssign(
            "idx_res",
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [Go.TypeInt64.value, Go.TypeBool.value],
              [new Go.GoInt(0), Go.rawGo("false")],
            ),
          ),
          new Go.GoIfElse(
            new Go.GoBinOp(
              "<",
              new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar("i_arg")]),
              new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("a_arg")])]),
            ),
            [
              new Go.GoMutate(
                "idx_res",
                new Go.GoStructValue(
                  "Data.Maybe.Maybe",
                  [Go.TypeInt64.value, Go.TypeBool.value],
                  [new Go.GoIndex(new Go.GoVar("a_arg"), new Go.GoVar("i_arg")), Go.rawGo("true")],
                ),
              ),
            ],
            [],
          ),
          new Go.GoAssign("mb", new Go.GoVar("idx_res")),
          new Go.GoIfElse(
            Go.rawGo("(!mb.V1)"),
            [new Go.GoReturn(retRec)],
            [
              Go.rawGo("{"),
              new Go.GoIfElse(
                new Go.GoBinOp("<=", new Go.GoVar("rem"), new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)])),
                [
                  new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
                  new Go.GoMutate("n_loop", new Go.GoVar("n")),
                  new Go.GoMutate("rem_loop", remNextExpr),
                  new Go.GoMutate("filled_loop", filledNextExpr),
                  new Go.GoMutate(
                    "kept_loop",
                    new Go.GoCall(snocRef, [new Go.GoVar("kept"), new Go.GoStructAccess(new Go.GoVar("mb"), "V0")]),
                  ),
                  new Go.GoContinue("drain_loop"),
                ],
                [],
              ),
              Go.rawGo("}"),
              new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
              new Go.GoMutate("n_loop", new Go.GoVar("n")),
              new Go.GoMutate("rem_loop", new Go.GoInt(0)),
              new Go.GoMutate("filled_loop", rtCall("IntAdd", [new Go.GoVar("filled"), new Go.GoVar("rem")])),
              new Go.GoMutate("kept_loop", new Go.GoVar("kept")),
              new Go.GoContinue("drain_loop"),
            ],
          ),
          Go.rawGo("}"),
        ]),
      ]),
    );

  // Positive: rem <= 0 sets rem_loop = int64(0) (still satisfies rem <= 0) and preserves filled.
  const posFn = mkDrainFn(new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)]), new Go.GoVar("filled"));
  const posDecls = LinearArraySnoc.optimizeDecls("TestMod")([posFn]);
  const posOut = printGoDecl(posDecls[0]);
  assert.match(posOut, /if len\(kept\) == 0/);
  assert.match(posOut, /kept = queue\[i:n:n\]/);
  assert.match(posOut, /kept = append\(kept, queue\[i:n\]\.\.\.\)/);
  assert.match(posOut, /return struct\{[\s\S]*?\}\{filled, int64\(0\), kept\}/);

  // Negative 1: rem_loop = int64(1) breaks absorbing invariant (`1 <= 0` is false) -> fail closed.
  const negNonAbsorb = mkDrainFn(new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(1)]), new Go.GoVar("filled"));
  const negNonAbsorbOut = printGoDecl(LinearArraySnoc.optimizeDecls("TestMod")([negNonAbsorb])[0]);
  assert.doesNotMatch(negNonAbsorbOut, /queue\[i:n:n\]/);

  // Negative 2: filled_loop is mutated (`IntAdd(filled, 1)`) -> fail closed.
  const negMutFilled = mkDrainFn(
    new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)]),
    rtCall("IntAdd", [new Go.GoVar("filled"), new Go.GoInt(1)]),
  );
  const negMutFilledOut = printGoDecl(LinearArraySnoc.optimizeDecls("TestMod")([negMutFilled])[0]);
  assert.doesNotMatch(negMutFilledOut, /queue\[i:n:n\]/);

  // Pre-TailReturnPass form: GoRaw header copies, int64(1) increment, and end_branch goto exit
  // also verify LinearOrdMapOwned preserves fresh-slice AppendGrow eligibility on capped 3-index slice.
  const preTrFn = makeDecl(
    "Call_Test_drainPreTr",
    [new Tuple("qty", Go.TypeInt64.value), new Tuple("queue", new Go.TypeNativeArray(Go.TypeInt64.value))],
    resRecTy,
    new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate(
        "var n_loop int64",
        new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("queue")])]),
      ),
      new Go.GoMutate("var rem_loop int64", new Go.GoVar("qty")),
      new Go.GoMutate("var filled_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var kept_loop []int64", Go.rawGo("[]int64{}")),
      Go.rawGo("var __loop_res_9 struct{ P_filled int64; P_rem int64; P_rest []int64 }"),
      new Go.GoFor("drain_pre", [
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("_ = i"),
        Go.rawGo("var n int64 = n_loop"),
        Go.rawGo("_ = n"),
        Go.rawGo("var rem int64 = rem_loop"),
        Go.rawGo("_ = rem"),
        Go.rawGo("var filled int64 = filled_loop"),
        Go.rawGo("_ = filled"),
        Go.rawGo("var kept []int64 = kept_loop"),
        Go.rawGo("_ = kept"),
        Go.rawGo("var __t8 struct{ P_filled int64; P_rem int64; P_rest []int64 }"),
        Go.rawGo("{"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoMutate("__t8", retRec), Go.rawGo("goto end_branch_8")],
          [],
        ),
        Go.rawGo("}"),
        Go.rawGo("{"),
        new Go.GoAssign("a_arg", new Go.GoVar("queue")),
        new Go.GoAssign("i_arg", new Go.GoVar("i")),
        new Go.GoAssign(
          "idx_res",
          new Go.GoStructValue(
            "Data.Maybe.Maybe",
            [Go.TypeInt64.value, Go.TypeBool.value],
            [new Go.GoInt(0), Go.rawGo("false")],
          ),
        ),
        new Go.GoIfElse(
          new Go.GoBinOp(
            "<",
            new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar("i_arg")]),
            new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("a_arg")])]),
          ),
          [
            new Go.GoMutate(
              "idx_res",
              new Go.GoStructValue(
                "Data.Maybe.Maybe",
                [Go.TypeInt64.value, Go.TypeBool.value],
                [new Go.GoIndex(new Go.GoVar("a_arg"), new Go.GoVar("i_arg")), Go.rawGo("true")],
              ),
            ),
          ],
          [],
        ),
        new Go.GoAssign("mb", new Go.GoVar("idx_res")),
        Go.rawGo("var __t7 struct{ P_filled int64; P_rem int64; P_rest []int64 }"),
        new Go.GoIfElse(
          Go.rawGo("(!mb.V1)"),
          [new Go.GoMutate("__t7", retRec)],
          [
            Go.rawGo("var __t6 struct{ P_filled int64; P_rem int64; P_rest []int64 }"),
            Go.rawGo("{"),
            new Go.GoIfElse(
              new Go.GoBinOp("<=", new Go.GoVar("rem"), new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)])),
              [
                new Go.GoMutate(
                  "i_loop",
                  rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(1)])]),
                ),
                new Go.GoMutate("n_loop", new Go.GoVar("n")),
                new Go.GoMutate("rem_loop", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(0)])),
                new Go.GoMutate("filled_loop", new Go.GoVar("filled")),
                new Go.GoMutate(
                  "kept_loop",
                  new Go.GoCall(snocRef, [new Go.GoVar("kept"), new Go.GoStructAccess(new Go.GoVar("mb"), "V0")]),
                ),
                new Go.GoContinue("drain_pre"),
              ],
              [],
            ),
            Go.rawGo("}"),
            new Go.GoMutate(
              "i_loop",
              rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(1)])]),
            ),
            new Go.GoMutate("n_loop", new Go.GoVar("n")),
            new Go.GoMutate("rem_loop", new Go.GoInt(0)),
            new Go.GoMutate("filled_loop", rtCall("IntAdd", [new Go.GoVar("filled"), new Go.GoVar("rem")])),
            new Go.GoMutate("kept_loop", new Go.GoVar("kept")),
            new Go.GoContinue("drain_pre"),
          ],
        ),
        new Go.GoMutate("__t8", new Go.GoVar("__t7")),
        Go.rawGo("}"),
        Go.rawGo("end_branch_8:"),
        new Go.GoMutate("__loop_res_9", new Go.GoVar("__t8")),
        Go.rawGo("goto __loop_done_9"),
      ]),
      Go.rawGo("__loop_done_9:"),
      new Go.GoReturn(new Go.GoVar("__loop_res_9")),
    ]),
  );
  const preTrOut = printGoDecl(LinearArraySnoc.optimizeDecls("TestMod")([preTrFn])[0]);
  assert.match(preTrOut, /kept = queue\[i:n:n\]/);
  assert.match(preTrOut, /kept = append\(kept, queue\[i:n\]\.\.\.\)/);
});
