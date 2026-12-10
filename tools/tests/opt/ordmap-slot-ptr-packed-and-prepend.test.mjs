import test from "node:test";
import assert from "node:assert/strict";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as Printer from "../../../output/Gopurs.Ast.Printer/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";
import * as ShortStrHoist from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned.ShortStrHoist/index.js";
import * as LinearArraySnoc from "../../../output/Gopurs.Opt.Linear.LinearArraySnoc/index.js";
import * as ModifyOps from "../../../output/Gopurs.Intrinsics.MapOps.ModifyOps/index.js";

function printGoDecl(decl) {
  return Printer.printGoDecl(decl);
}

function makeDecl(name, params, result, body) {
  return new Go.GoFunctionDecl({
    name: GoSymbol.generated("TestMod")(name),
    params,
    result,
    body,
  });
}

function makeTypedIntLookup(resVar, keyExpr, mapExpr, valTy) {
  const resTy = new Go.TypeStructValue("Data.Maybe.Maybe", [valTy, Go.TypeBool.value]);
  return new Go.GoAssign(
    resVar,
    new Go.GoCall(
      new Go.GoFuncBlock(
        [new Tuple("_k", Go.TypeInt64.value), new Tuple("_m", Go.TypeValue.value)],
        [
          new Go.GoAssign("_unbox", new Go.GoVar("UnboxRec_Item")),
          Go.rawGo("_v, _ok := gopurs_runtime.OrdMapLookupIntTyped(_k, _m, _unbox)"),
          new Go.GoReturn(
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [valTy, Go.TypeBool.value],
              [new Go.GoVar("_v"), new Go.GoVar("_ok")],
            ),
          ),
        ],
        resTy,
      ),
      [keyExpr, mapExpr],
    ),
  );
}

test("Zero-copy OrdMapLookupSlotIntPtr triggers on disjoint post-write reads and fails closed on overlapping reads", () => {
  const itemTy = new Go.TypeRecord([new Tuple("qty", Go.TypeInt64.value), new Tuple("price", Go.TypeInt64.value)]);
  const mapField = new Go.GoRecordFieldAccess(new Go.GoVar("st"), "items");
  const skuExpr = new Go.GoVar("sku");

  // Positive: mutates ONLY P_qty, then reads ONLY P_price (disjoint field!) -> zero-copy Ptr!
  const disjointDecl = makeDecl(
    "Call_Test_sellDisjoint",
    [new Tuple("st", Go.TypeValue.value), new Tuple("sku", Go.TypeInt64.value), new Tuple("delta", Go.TypeInt64.value)],
    Go.TypeValue.value,
    new Go.GoBlock([
      makeTypedIntLookup("lk", skuExpr, mapField, itemTy),
      new Go.GoIfElse(
        new Go.GoPrefixOp("!", new Go.GoStructAccess(new Go.GoVar("lk"), "V1")),
        [new Go.GoReturn(Go.rawGo(""))],
        [
          new Go.GoAssign(
            "__lrm_0",
            new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapInsertIntTyped"), [
              skuExpr,
              new Go.GoRecordUpdateNative(itemTy, new Go.GoStructAccess(new Go.GoVar("lk"), "V0"), [
                new Tuple(
                  "qty",
                  new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "IntSub"), [
                    new Go.GoRecordFieldAccess(new Go.GoStructAccess(new Go.GoVar("lk"), "V0"), "qty"),
                    new Go.GoVar("delta"),
                  ]),
                ),
              ]),
              mapField,
              new Go.GoVar("BoxRec_Item"),
            ]),
          ),
          new Go.GoAssign(
            "__lrm_1",
            new Go.GoRecordFieldAccess(new Go.GoStructAccess(new Go.GoVar("lk"), "V0"), "price"),
          ),
          new Go.GoMutate("st.P_items", new Go.GoVar("__lrm_0")),
          new Go.GoMutate("st.P_rev", new Go.GoVar("__lrm_1")),
          new Go.GoReturn(Go.rawGo("")),
        ],
      ),
    ]),
  );

  const disjointOut = printGoDecl(LinearOrdMapOwned.optimizeDecls("TestMod")([disjointDecl])[0]);
  assert.match(disjointOut, /OrdMapLookupSlotIntPtr/);
  assert.match(disjointOut, /lk\.V0\.P_qty = /);
  assert.match(disjointOut, /lk\.V0\.P_price/);

  // Negative 1: mutates P_qty, then reads P_qty afterward -> MUST fall back to value-copying SlotTyped!
  const overlapDecl = makeDecl(
    "Call_Test_sellOverlap",
    [new Tuple("st", Go.TypeValue.value), new Tuple("sku", Go.TypeInt64.value), new Tuple("delta", Go.TypeInt64.value)],
    Go.TypeValue.value,
    new Go.GoBlock([
      makeTypedIntLookup("lk", skuExpr, mapField, itemTy),
      new Go.GoIfElse(
        new Go.GoPrefixOp("!", new Go.GoStructAccess(new Go.GoVar("lk"), "V1")),
        [new Go.GoReturn(Go.rawGo(""))],
        [
          new Go.GoAssign(
            "__lrm_0",
            new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapInsertIntTyped"), [
              skuExpr,
              new Go.GoRecordUpdateNative(itemTy, new Go.GoStructAccess(new Go.GoVar("lk"), "V0"), [
                new Tuple(
                  "qty",
                  new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "IntSub"), [
                    new Go.GoRecordFieldAccess(new Go.GoStructAccess(new Go.GoVar("lk"), "V0"), "qty"),
                    new Go.GoVar("delta"),
                  ]),
                ),
              ]),
              mapField,
              new Go.GoVar("BoxRec_Item"),
            ]),
          ),
          new Go.GoAssign(
            "__lrm_1",
            new Go.GoRecordFieldAccess(new Go.GoStructAccess(new Go.GoVar("lk"), "V0"), "qty"),
          ),
          new Go.GoMutate("st.P_items", new Go.GoVar("__lrm_0")),
          new Go.GoMutate("st.P_oldQty", new Go.GoVar("__lrm_1")),
          new Go.GoReturn(Go.rawGo("")),
        ],
      ),
    ]),
  );

  const overlapOut = printGoDecl(LinearOrdMapOwned.optimizeDecls("TestMod")([overlapDecl])[0]);
  assert.match(overlapOut, /OrdMapLookupSlotIntTyped/);
  assert.doesNotMatch(overlapOut, /OrdMapLookupSlotIntPtr/);

  // Negative 2 (LFU pattern): whole-slot overwrite followed by reading lk.V0.P_qty -> MUST fall back to SlotTyped!
  const wholeOverwriteDecl = makeDecl(
    "Call_Test_lfuPattern",
    [new Tuple("st", Go.TypeValue.value), new Tuple("sku", Go.TypeInt64.value), new Tuple("nv", Go.TypeInt64.value)],
    Go.TypeValue.value,
    new Go.GoBlock([
      makeTypedIntLookup("lk", skuExpr, mapField, itemTy),
      new Go.GoIfElse(
        new Go.GoStructAccess(new Go.GoVar("lk"), "V1"),
        [
          new Go.GoAssign(
            "__lrm_0",
            new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapInsertIntTyped"), [
              skuExpr,
              new Go.GoRecordDict(itemTy, [
                new Tuple("qty", new Go.GoVar("nv")),
                new Tuple("price", new Go.GoVar("nv")),
              ]),
              mapField,
              new Go.GoVar("BoxRec_Item"),
            ]),
          ),
          new Go.GoAssign(
            "__lrm_1",
            new Go.GoRecordFieldAccess(new Go.GoStructAccess(new Go.GoVar("lk"), "V0"), "qty"),
          ),
          new Go.GoMutate("st.P_items", new Go.GoVar("__lrm_0")),
          new Go.GoMutate("st.P_oldQty", new Go.GoVar("__lrm_1")),
          new Go.GoReturn(Go.rawGo("")),
        ],
        [new Go.GoReturn(Go.rawGo(""))],
      ),
    ]),
  );

  const wholeOut = printGoDecl(LinearOrdMapOwned.optimizeDecls("TestMod")([wholeOverwriteDecl])[0]);
  assert.match(wholeOut, /OrdMapLookupSlotIntTyped/);
  assert.doesNotMatch(wholeOut, /OrdMapLookupSlotIntPtr/);
});

test("ShortStrHoist forwards packed uint64 key from LookupPacked into OrdMapInsertPackedStrIntIfAbsent", () => {
  const decl = makeDecl(
    "Call_Test_bfsStep",
    [
      new Tuple("dict", Go.TypeValue.value),
      new Tuple("pre", Go.TypeString.value),
      new Tuple("suf", Go.TypeString.value),
      new Tuple("alpha", new Go.TypeNativeArray(Go.TypeString.value)),
      new Tuple("dists", Go.TypeValue.value),
    ],
    Go.TypeValue.value,
    new Go.GoBlock([
      new Go.GoForRange("_, ch := range alpha", [
        new Go.GoIfElse(
          Go.rawGo("cand, __omk_ok := gopurs_runtime.OrdMapMemberStr3Key(pre, ch, suf, dict); __omk_ok"),
          [
            new Go.GoAssign("kAlias", new Go.GoVar("cand")),
            Go.rawGo("__omia_m, __omia_ok := gopurs_runtime.OrdMapInsertStrIntIfAbsent(kAlias, int64(1), dists)"),
            new Go.GoIfElse(new Go.GoVar("__omia_ok"), [new Go.GoMutate("dists", new Go.GoVar("__omia_m"))], []),
          ],
          [],
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("dists")),
    ]),
  );

  const out = printGoDecl(ShortStrHoist.hoistShortStrMemberDecls([decl])[0]);
  assert.match(out, /LookupPacked\(__omk_pk_/);
  assert.match(out, /OrdMapInsertPackedStrIntIfAbsent\(__omk_pk_\d+, int64\(1\), dists\)/);
  assert.match(out, /OrdMapInsertStrIntIfAbsent\(kAlias, int64\(1\), dists\)/);
});

test("TailDrain fuses single-element append transitioning into absorbing tail-drain into PrependCopySlice", () => {
  const elemTy = Go.TypeInt64.value;
  const sliceTy = new Go.TypeNativeArray(elemTy);
  const mbTy = new Go.TypeStructValue("Data.Maybe.Maybe", [elemTy, Go.TypeBool.value]);
  const decl = makeDecl(
    "Call_Test_partialDrain",
    [new Tuple("qty0", Go.TypeInt64.value), new Tuple("queue", sliceTy)],
    sliceTy,
    new Go.GoBlock([
      new Go.GoMutate("var i_loop int64", Go.rawGo("int64(0)")),
      new Go.GoMutate("var n_loop int64", Go.rawGo("int64(len(queue))")),
      new Go.GoMutate("var rem_loop int64", new Go.GoVar("qty0")),
      new Go.GoMutate("var kept_loop []int64", Go.rawGo("[]int64{}")),
      new Go.GoFor("go_loop", [
        new Go.GoMutate("var i int64", new Go.GoVar("i_loop")),
        new Go.GoMutate("var n int64", new Go.GoVar("n_loop")),
        new Go.GoMutate("var rem int64", new Go.GoVar("rem_loop")),
        new Go.GoMutate("var kept []int64", new Go.GoVar("kept_loop")),
        Go.rawGo("{"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoReturn(new Go.GoVar("kept"))],
          [],
        ),
        Go.rawGo("}"),
        Go.rawGo("{"),
        new Go.GoAssign("arr", new Go.GoVar("queue")),
        new Go.GoAssign("idx", new Go.GoVar("i")),
        new Go.GoAssign(
          "mb",
          new Go.GoStructValue("Data.Maybe.Maybe", [elemTy, Go.TypeBool.value], [Go.rawGo("0"), Go.rawGo("false")]),
        ),
        new Go.GoIfElse(
          new Go.GoBinOp(
            "<",
            new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar("idx")]),
            new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("arr")])]),
          ),
          [
            new Go.GoMutate(
              "mb",
              new Go.GoStructValue(
                "Data.Maybe.Maybe",
                [elemTy, Go.TypeBool.value],
                [new Go.GoIndex(new Go.GoVar("arr"), new Go.GoVar("idx")), Go.rawGo("true")],
              ),
            ),
          ],
          [],
        ),
        new Go.GoIfElse(
          new Go.GoPrefixOp("!", new Go.GoStructAccess(new Go.GoVar("mb"), "V1")),
          [new Go.GoReturn(new Go.GoVar("kept"))],
          [
            Go.rawGo("{"),
            new Go.GoIfElse(
              new Go.GoBinOp("<=", new Go.GoVar("rem"), new Go.GoInt(0)),
              [
                new Go.GoMutate(
                  "i_loop",
                  new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "IntAdd"), [
                    new Go.GoVar("i"),
                    new Go.GoInt(1),
                  ]),
                ),
                new Go.GoMutate("n_loop", new Go.GoVar("n")),
                new Go.GoMutate("rem_loop", new Go.GoInt(0)),
                new Go.GoMutate(
                  "kept_loop",
                  new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "AppendGrow"), [
                    new Go.GoVar("kept"),
                    new Go.GoStructAccess(new Go.GoVar("mb"), "V0"),
                  ]),
                ),
                new Go.GoContinue("go_loop"),
              ],
              [],
            ),
            Go.rawGo("}"),
            Go.rawGo("{"),
            new Go.GoMutate(
              "i_loop",
              new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "IntAdd"), [
                new Go.GoVar("i"),
                new Go.GoInt(1),
              ]),
            ),
            new Go.GoMutate("n_loop", new Go.GoVar("n")),
            new Go.GoMutate("rem_loop", new Go.GoInt(0)),
            new Go.GoMutate(
              "kept_loop",
              new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "AppendGrow"), [
                new Go.GoVar("kept"),
                new Go.GoBinOp("-", new Go.GoStructAccess(new Go.GoVar("mb"), "V0"), new Go.GoVar("rem")),
              ]),
            ),
            new Go.GoContinue("go_loop"),
            Go.rawGo("}"),
          ],
        ),
        Go.rawGo("}"),
      ]),
    ]),
  );

  const out = printGoDecl(LinearArraySnoc.optimizeDecls("TestMod")([decl])[0]);
  assert.match(out, /PrependCopySlice\(/);
  assert.match(out, /queue\[i\+1:n\]/);
  void mbTy;
});

test("suffixStmtLabels renames locally defined labels and matching gotos without touching outer labels", () => {
  const stmts = [
    new Go.GoIfElse(new Go.GoVar("cond1"), [Go.rawGo("goto end_branch_7")], [Go.rawGo("goto outer_done")]),
    new Go.GoBlock([Go.rawGo("goto end_branch_7")]),
    Go.rawGo("end_branch_7:"),
  ];
  const renamed = ModifyOps.suffixStmtLabels("_dense")(stmts);
  const printed = printGoDecl(makeDecl("Call_Test_labels", [], Go.TypeInt64.value, new Go.GoBlock(renamed)));
  assert.match(printed, /end_branch_7_dense:/);
  assert.doesNotMatch(printed, /\bend_branch_7:/);
  assert.match(printed, /goto end_branch_7_dense/);
  assert.doesNotMatch(printed, /goto end_branch_7\b/);
  assert.match(printed, /goto outer_done\b/);
});
