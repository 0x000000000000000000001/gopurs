import assert from "node:assert/strict";
import test from "node:test";
import * as DataTuple from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";

const { Tuple } = DataTuple;

function rtCall(name, args) {
  return new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name), args);
}

function sym(name) {
  return GoSymbol.generated("TestMod")(name);
}

function makeDecl(name, params, result, body) {
  return new Go.GoFunctionDecl({ name: sym(name), params, result, body });
}

function makeTypedIntLookup(resVar, keyExpr, mapExpr, valTy) {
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
        new Go.TypeStructValue("Data.Maybe.Maybe", [valTy, Go.TypeBool.value]),
      ),
      [keyExpr, mapExpr],
    ),
  );
}

test("Wave H2: LinearOrdMapOwned fuses lookup + guarded early-return + multi-field record-state insert, and fails closed after mutating branch", () => {
  const itemTy = new Go.TypeRecord([new Tuple("qty", Go.TypeInt64.value), new Tuple("price", Go.TypeInt64.value)]);
  const mapField = new Go.GoSelector(new Go.GoVar("st"), "P_items");
  const skuExpr = new Go.GoVar("sku");

  // Positive: `if sold <= 0 { return }` does not fall through when taken, so subsequent
  // `__lrm_0 := OrdMapInsertIntTyped(sku, clone, st.P_items, BoxRec)` fuses to slot update!
  const posDecl = makeDecl(
    "Call_Test_sellMut",
    [new Tuple("st", Go.TypeValue.value), new Tuple("sku", Go.TypeInt64.value), new Tuple("delta", Go.TypeInt64.value)],
    Go.TypeValue.value,
    new Go.GoBlock([
      makeTypedIntLookup("lk", skuExpr, mapField, itemTy),
      new Go.GoIfElse(
        new Go.GoPrefixOp("!", new Go.GoStructAccess(new Go.GoVar("lk"), "V1")),
        [new Go.GoReturn(Go.rawGo(""))],
        [
          new Go.GoAssign(
            "sold",
            new Go.GoCall(new Go.GoVar("min"), [
              new Go.GoStructAccess(new Go.GoStructAccess(new Go.GoVar("lk"), "V0"), "P_qty"),
              new Go.GoVar("delta"),
            ]),
          ),
          Go.rawGo("{"),
          new Go.GoIfElse(
            new Go.GoBinOp("<=", new Go.GoVar("sold"), new Go.GoInt(0)),
            [new Go.GoMutate("__t6", new Go.GoVar("st")), Go.rawGo("goto end_branch_6")],
            [],
          ),
          Go.rawGo("}"),
          Go.rawGo("{"),
          new Go.GoAssign(
            "__lrm_0",
            rtCall("OrdMapInsertIntTyped", [
              skuExpr,
              new Go.GoRecordUpdateNative(itemTy, new Go.GoStructAccess(new Go.GoVar("lk"), "V0"), [
                new Tuple(
                  "qty",
                  rtCall("IntSub", [
                    new Go.GoStructAccess(new Go.GoStructAccess(new Go.GoVar("lk"), "V0"), "P_qty"),
                    new Go.GoVar("sold"),
                  ]),
                ),
              ]),
              mapField,
              new Go.GoVar("BoxRec_Item"),
            ]),
          ),
          new Go.GoMutate("st.P_items", new Go.GoVar("__lrm_0")),
          new Go.GoReturn(Go.rawGo("")),
          Go.rawGo("}"),
        ],
      ),
    ]),
  );

  const posOut = printGoDecl(LinearOrdMapOwned.optimizeDecls("TestMod")([posDecl])[0]);
  assert.match(posOut, /OrdMapLookupSlotInt(Ptr|Typed)/);
  assert.match(posOut, /lk\.V[02]\.P_qty = /);

  // Negative: fall-through branch mutates `st.P_items` before insert -> MUST fail closed!
  const negDecl = makeDecl(
    "Call_Test_mutatingGuard",
    [new Tuple("st", Go.TypeValue.value), new Tuple("sku", Go.TypeInt64.value), new Tuple("flag", Go.TypeBool.value)],
    Go.TypeValue.value,
    new Go.GoBlock([
      makeTypedIntLookup("lk", skuExpr, mapField, itemTy),
      new Go.GoIfElse(
        new Go.GoPrefixOp("!", new Go.GoStructAccess(new Go.GoVar("lk"), "V1")),
        [new Go.GoReturn(Go.rawGo(""))],
        [
          new Go.GoIfElse(
            new Go.GoVar("flag"),
            [new Go.GoMutate("st.P_items", rtCall("OrdMapDeleteInt", [new Go.GoInt(999), mapField]))],
            [],
          ),
          new Go.GoAssign(
            "__lrm_0",
            rtCall("OrdMapInsertIntTyped", [
              skuExpr,
              new Go.GoRecordUpdateNative(itemTy, new Go.GoStructAccess(new Go.GoVar("lk"), "V0"), [
                new Tuple("qty", new Go.GoInt(0)),
              ]),
              mapField,
              new Go.GoVar("BoxRec_Item"),
            ]),
          ),
          new Go.GoMutate("st.P_items", new Go.GoVar("__lrm_0")),
          new Go.GoReturn(Go.rawGo("")),
        ],
      ),
    ]),
  );

  const negOut = printGoDecl(LinearOrdMapOwned.optimizeDecls("TestMod")([negDecl])[0]);
  assert.doesNotMatch(negOut, /OrdMapLookupSlotIntTyped/);
});

test("Wave H3: ShortStrHoist hoists OrdMapBorrowIntDense out of read-only loops and fails closed when map is mutated", () => {
  const valTy = Go.TypeInt64.value;
  // Positive: `prodMap` is read-only inside `for _, s := range sales`
  const posDecl = makeDecl(
    "Call_Test_joinLoop",
    [new Tuple("prodMap", Go.TypeValue.value), new Tuple("sales", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    new Go.GoBlock([
      new Go.GoAssign("acc", new Go.GoInt(0)),
      new Go.GoForRange("_, s := range sales", [
        makeTypedIntLookup("lk", new Go.GoVar("s"), new Go.GoVar("prodMap"), valTy),
        new Go.GoIfElse(
          new Go.GoStructAccess(new Go.GoVar("lk"), "V1"),
          [
            new Go.GoMutate(
              "acc",
              rtCall("IntAdd", [new Go.GoVar("acc"), new Go.GoStructAccess(new Go.GoVar("lk"), "V0")]),
            ),
          ],
          [],
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  );
  const posOut = printGoDecl(LinearOrdMapOwned.hoistShortStrMemberDecls([posDecl])[0]);
  assert.match(posOut, /gopurs_runtime\.OrdMapBorrowIntDense\[int64\]\(prodMap\)/);
  assert.match(posOut, /\.Ok/);
  assert.match(posOut, /\.Vals\)\[/);

  // Negative: `prodMap` is mutated inside the loop -> MUST NOT hoist OrdMapBorrowIntDense!
  const negDecl = makeDecl(
    "Call_Test_mutatingLoop",
    [new Tuple("prodMap", Go.TypeValue.value), new Tuple("sales", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeValue.value,
    new Go.GoBlock([
      new Go.GoForRange("_, s := range sales", [
        makeTypedIntLookup("lk", new Go.GoVar("s"), new Go.GoVar("prodMap"), valTy),
        new Go.GoMutate(
          "prodMap",
          rtCall("OrdMapInsertIntTyped", [
            new Go.GoVar("s"),
            new Go.GoInt(1),
            new Go.GoVar("prodMap"),
            new Go.GoVar("box"),
          ]),
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("prodMap")),
    ]),
  );
  const negOut = printGoDecl(LinearOrdMapOwned.hoistShortStrMemberDecls([negDecl])[0]);
  assert.doesNotMatch(negOut, /OrdMapBorrowIntDense/);
});
