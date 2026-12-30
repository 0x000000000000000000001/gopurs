import assert from "node:assert/strict";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as LinearOrdMapOwned from "../../../output/Gopurs.Opt.Linear.LinearOrdMapOwned/index.js";

const sym = (name) => generated("PackedMap")(name);
const ref = (name) => new Go.GoRef(new SymbolReference(sym(name)));
const rtCall = (name, args) => new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name), args);
const recField = (v, f) => new Go.GoRecordFieldAccess(new Go.GoVar(v), f);
const ctorSym = generated("Data_Tuple")("Constructor_Data_Tuple_Tuple");
const tupleCtor = (a, b) =>
  new Go.GoConstructor("2339352186", ctorSym, [Go.TypeValue.value, Go.TypeValue.value], [a, b]);
const tupleGet = (v, idx) =>
  new Go.GoConstructorAccess(new Go.GoVar(v), ctorSym, [Go.TypeValue.value, Go.TypeValue.value], idx, true);

const stateType = new Go.TypeRecord([
  new Tuple("byKey", Go.TypeValue.value),
  new Tuple("byTick", Go.TypeValue.value),
  new Tuple("tick", Go.TypeInt64.value),
]);

function buildDriverDecl(stepSymName) {
  return new Go.GoFunctionDecl({
    name: sym("Call_PackedMap_run"),
    params: [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
    result: stateType,
    body: new Go.GoReturn(
      new Go.GoCall(
        new Go.GoFuncLit(
          [],
          [
            new Go.GoAssign(
              "res",
              new Go.GoRecordDict(stateType, [
                new Tuple("byKey", new Go.GoCall(ref("Get_Data_Map_Internal_empty"), [])),
                new Tuple("byTick", new Go.GoCall(ref("Get_Data_Map_Internal_empty"), [])),
                new Tuple("tick", new Go.GoInt(0)),
              ]),
            ),
            new Go.GoForRange("_, v := range xs", [
              new Go.GoMutate("res", new Go.GoCall(ref(stepSymName), [new Go.GoVar("res"), new Go.GoVar("v")])),
            ]),
          ],
          new Go.GoVar("res"),
          stateType,
        ),
        [],
      ),
    ),
  });
}

test("LinearOrdMapOwned preserves linear ownership across Tuple-packed branch merges for multi-map updates", () => {
  const stepDecl = new Go.GoFunctionDecl({
    name: sym("Call_PackedMap_step"),
    params: [new Tuple("st", stateType), new Tuple("k", Go.TypeInt64.value)],
    result: stateType,
    body: new Go.GoBlock([
      Go.rawGo("var __t5 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(">=", rtCall("OrdMapSize", [recField("st", "byKey")]), new Go.GoInt(8)),
        [
          Go.rawGo("var __t4 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]"),
          new Go.GoIfElse(
            new Go.GoBinOp(">", new Go.GoVar("k"), new Go.GoInt(0)),
            [
              new Go.GoMutate(
                "__t4",
                tupleCtor(
                  rtCall("OrdMapDeleteInt", [new Go.GoVar("k"), recField("st", "byKey")]),
                  rtCall("OrdMapDeleteInt", [recField("st", "tick"), recField("st", "byTick")]),
                ),
              ),
            ],
            [new Go.GoMutate("__t4", tupleCtor(recField("st", "byKey"), recField("st", "byTick")))],
          ),
          new Go.GoMutate("__t5", new Go.GoVar("__t4")),
          Go.rawGo("goto end_branch_5"),
        ],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoMutate("__t5", tupleCtor(recField("st", "byKey"), recField("st", "byTick"))),
      Go.rawGo("}"),
      Go.rawGo("end_branch_5:"),
      new Go.GoAssign("pair", new Go.GoVar("__t5")),
      new Go.GoReturn(
        new Go.GoRecordUpdateNative(stateType, new Go.GoVar("st"), [
          new Tuple(
            "byKey",
            rtCall("OrdMapInsertInt", [new Go.GoVar("k"), rtCall("Int", [new Go.GoVar("k")]), tupleGet("pair", 0)]),
          ),
          new Tuple(
            "byTick",
            rtCall("OrdMapInsertInt", [
              recField("st", "tick"),
              rtCall("Int", [new Go.GoVar("k")]),
              tupleGet("pair", 1),
            ]),
          ),
          new Tuple("tick", new Go.GoBinOp("+", recField("st", "tick"), new Go.GoInt(1))),
        ]),
      ),
    ]),
  });

  const optimized = LinearOrdMapOwned.optimizeDecls("PackedMap")([stepDecl, buildDriverDecl("Call_PackedMap_step")]);
  const code = optimized.map(printGoDecl).join("\n\n");
  assert.match(code, /res\.P_byKey = gopurs_runtime\.OrdMapEnterOwned\(res\.P_byKey\)/);
  assert.match(code, /res\.P_byTick = gopurs_runtime\.OrdMapEnterOwned\(res\.P_byTick\)/);
  assert.match(code, /res\.P_byKey = gopurs_runtime\.OrdMapSealOwned\(res\.P_byKey\)/);
  assert.match(code, /res\.P_byTick = gopurs_runtime\.OrdMapSealOwned\(res\.P_byTick\)/);
});

test("LinearOrdMapOwned rejects aliasing when the same map slot is packed into two constructor fields", () => {
  const aliasDecl = new Go.GoFunctionDecl({
    name: sym("Call_PackedMap_alias"),
    params: [new Tuple("st", stateType), new Tuple("k", Go.TypeInt64.value)],
    result: stateType,
    body: new Go.GoBlock([
      new Go.GoAssign("pair", tupleCtor(recField("st", "byKey"), recField("st", "byKey"))),
      new Go.GoReturn(
        new Go.GoRecordUpdateNative(stateType, new Go.GoVar("st"), [
          new Tuple(
            "byKey",
            rtCall("OrdMapInsertInt", [new Go.GoVar("k"), rtCall("Int", [new Go.GoVar("k")]), tupleGet("pair", 0)]),
          ),
          new Tuple("byTick", tupleGet("pair", 1)),
        ]),
      ),
    ]),
  });

  const optimized = LinearOrdMapOwned.optimizeDecls("PackedMap")([aliasDecl, buildDriverDecl("Call_PackedMap_alias")]);
  const code = optimized.map(printGoDecl).join("\n\n");
  assert.doesNotMatch(code, /OrdMapEnterOwned\(res\.P_byKey\)/, "aliased Tuple packing must never enter owned mode");
});
