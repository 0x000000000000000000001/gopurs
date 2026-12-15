import assert from "node:assert/strict";
import test from "node:test";
import * as DataTuple from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";
import * as OrdHelpers from "../../../output/Gopurs.Intrinsics.MapOps.OrdHelpers/index.js";
import * as ExprContext from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as Syn from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import * as Tco from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import * as DataMap from "../../../output/Data.Map/index.js";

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

test("LinearOrdMapOwned fuses lookup + guarded early-return + multi-field record-state insert, and fails closed after mutating branch", () => {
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

test("ShortStrHoist hoists OrdMapBorrowIntDense out of read-only loops and fails closed when map is mutated", () => {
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

test("OrdHelpers unwraps identity Ordering case branches for inline Tuple Int/Int and Tuple Int/String comparators, and rejects reversed Ordering", () => {
  const emptyTcoAn = new Tco.TcoAnalysis({
    usages: DataMap.empty,
    tailCalls: DataMap.empty,
    isTail: false,
  });
  const te = (syn) => new Tco.TcoExpr(emptyTcoAn, syn);
  const q = (mod, name) => new C.Qualified(new Just(mod), name);
  const orderingCtor = (name) =>
    te(new Syn.CtorSaturated(q("Data.Ordering", name), C.SumType.value, "Ordering", name, []));
  const isOrdTag = (name, lvl) =>
    te(new Syn.PrimOp(new Syn.Op1(new Syn.OpIsTag(q("Data.Ordering", name)), te(new Syn.Local(Nothing.value, lvl)))));
  const tupleField = (lvl, idx) =>
    te(
      new Syn.Accessor(
        te(new Syn.Local(Nothing.value, lvl)),
        new Syn.GetCtorField(q("Data.Tuple", "Tuple"), C.ProductType.value, "Tuple", "Tuple", `value${idx}`, idx),
      ),
    );
  const scalarCmp = (implName, idx, xLvl, yLvl) =>
    te(
      new Syn.App(te(new Syn.Var(q("Data.Ord", implName))), [
        orderingCtor("LT"),
        orderingCtor("EQ"),
        orderingCtor("GT"),
        tupleField(xLvl, idx),
        tupleField(yLvl, idx),
      ]),
    );
  const wrapOrdDict = (body) =>
    te(
      new Syn.Lit(
        new C.LitRecord([
          new C.Prop("compare", te(new Syn.Abs([new Tuple(new Just("a"), 0), new Tuple(new Just("b"), 1)], body))),
        ]),
      ),
    );
  const mkTupleCompare = (secondKindImpl, wrapSecond) =>
    wrapOrdDict(
      te(
        new Syn.Let(
          Nothing.value,
          2,
          scalarCmp("ordIntImpl", 0, 0, 1),
          te(
            new Syn.Branch(
              [new Syn.Pair(isOrdTag("EQ", 2), wrapSecond(scalarCmp(secondKindImpl, 1, 0, 1)))],
              te(new Syn.Local(Nothing.value, 2)),
            ),
          ),
        ),
      ),
    );

  // 1. Single-branch identity Ordering case: `let c = cmp1 in case c of EQ -> EQ; _ -> c`
  const wrapEqId = (cmp) =>
    te(
      new Syn.Let(
        Nothing.value,
        3,
        cmp,
        te(new Syn.Branch([new Syn.Pair(isOrdTag("EQ", 3), orderingCtor("EQ"))], te(new Syn.Local(Nothing.value, 3)))),
      ),
    );
  // 2. Two-branch identity Ordering case: `let c = cmp1 in case c of LT -> LT; GT -> GT; _ -> EQ`
  const wrapLtGtId = (cmp) =>
    te(
      new Syn.Let(
        Nothing.value,
        3,
        cmp,
        te(
          new Syn.Branch(
            [new Syn.Pair(isOrdTag("LT", 3), orderingCtor("LT")), new Syn.Pair(isOrdTag("GT", 3), orderingCtor("GT"))],
            orderingCtor("EQ"),
          ),
        ),
      ),
    );
  // 3. Three-branch exhaustive identity Ordering case: `LT -> LT; EQ -> EQ; GT -> GT; _ -> fail`
  const wrapThreeId = (cmp) =>
    te(
      new Syn.Let(
        Nothing.value,
        3,
        cmp,
        te(
          new Syn.Branch(
            [
              new Syn.Pair(isOrdTag("LT", 3), orderingCtor("LT")),
              new Syn.Pair(isOrdTag("EQ", 3), orderingCtor("EQ")),
              new Syn.Pair(isOrdTag("GT", 3), orderingCtor("GT")),
            ],
            te(new Syn.Fail("Failed pattern match")),
          ),
        ),
      ),
    );
  // 4. Negative: reversed Ordering (`LT -> GT; GT -> LT; _ -> EQ`) is NOT identity and MUST NOT match
  const wrapReversed = (cmp) =>
    te(
      new Syn.Let(
        Nothing.value,
        3,
        cmp,
        te(
          new Syn.Branch(
            [new Syn.Pair(isOrdTag("LT", 3), orderingCtor("GT")), new Syn.Pair(isOrdTag("GT", 3), orderingCtor("LT"))],
            orderingCtor("EQ"),
          ),
        ),
      ),
    );

  for (const [label, wrap] of [
    ["EQ->EQ; _->c", wrapEqId],
    ["LT->LT; GT->GT; _->EQ", wrapLtGtId],
    ["LT/EQ/GT exhaustive", wrapThreeId],
  ]) {
    const ii = OrdHelpers.extractOrdKind(mkTupleCompare("ordIntImpl", wrap));
    assert.ok(ii instanceof Just && ii.value0 === ExprContext.OrdTupleIntInt.value, `Tuple Int Int (${label})`);
    const is = OrdHelpers.extractOrdKind(mkTupleCompare("ordStringImpl", wrap));
    assert.ok(is instanceof Just && is.value0 === ExprContext.OrdTupleIntStr.value, `Tuple Int String (${label})`);
  }

  const revII = OrdHelpers.extractOrdKind(mkTupleCompare("ordIntImpl", wrapReversed));
  assert.equal(revII, Nothing.value, "reversed Tuple Int Int comparator must not match canonical OrdTupleIntInt");
  const revIS = OrdHelpers.extractOrdKind(mkTupleCompare("ordStringImpl", wrapReversed));
  assert.equal(revIS, Nothing.value, "reversed Tuple Int String comparator must not match canonical OrdTupleIntStr");
});
