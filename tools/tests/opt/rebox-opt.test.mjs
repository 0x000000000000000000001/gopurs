import assert from "node:assert/strict";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { SymbolReference, generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as ReboxOpt from "../../../output/Gopurs.Opt.Calls.ReboxOpt/index.js";

const symRef = (mod, name) => new Go.GoRef(new SymbolReference(generated(mod)(name)));
const ctorPtrTy = (base, fullPath, typeArgs) =>
  new Go.TypeStructPointer({
    baseStructName: base,
    fullName: base,
    fullPath,
    structName: base,
    symbol: generated("Data_Semiring")(base),
    typeArgs,
  });

const coerceCall = (srcPath, inner) => new Go.GoCall(Go.rawGo(`gopurs_runtime.CoerceToStruct[${srcPath}]`), [inner]);

test("ReboxOpt eliminates dead CAF Rebox_* + field-projection chains and hoists live CAF Rebox_* across types", () => {
  const targetIntTy = ctorPtrTy("Constructor_Data_Semiring_Semiring", "Constructor_Data_Semiring_Semiring[int64]", [
    Go.TypeInt64.value,
  ]);
  const targetNumTy = ctorPtrTy("Constructor_Data_Eq_Eq", "Constructor_Data_Eq_Eq[float64]", [Go.TypeFloat64.value]);
  const targetStrTy = ctorPtrTy("Constructor_Data_Eq_Eq", "Constructor_Data_Eq_Eq[string]", [Go.TypeString.value]);

  const reboxDecls = [
    new Go.GoFunctionDecl({
      name: generated("TestMod")("Rebox_TestMod_semiringInt"),
      params: [new Tuple("in", Go.TypeValue.value)],
      result: targetIntTy,
      body: new Go.GoBlock([]),
    }),
    new Go.GoFunctionDecl({
      name: generated("TestMod")("Rebox_TestMod_eqNumber"),
      params: [new Tuple("in", Go.TypeValue.value)],
      result: targetNumTy,
      body: new Go.GoBlock([]),
    }),
    new Go.GoFunctionDecl({
      name: generated("TestMod")("Rebox_TestMod_eqString"),
      params: [new Tuple("in", Go.TypeValue.value)],
      result: targetStrTy,
      body: new Go.GoBlock([]),
    }),
  ];

  const deadRebox = new Go.GoCall(symRef("TestMod", "Rebox_TestMod_semiringInt"), [
    coerceCall(
      "Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]",
      new Go.GoCall(symRef("Data_Semiring", "Get_Data_Semiring_semiringInt"), []),
    ),
  ]);
  const liveNumRebox = new Go.GoCall(symRef("TestMod", "Rebox_TestMod_eqNumber"), [
    coerceCall(
      "Constructor_Data_Eq_Eq[gopurs_runtime.Value]",
      new Go.GoCall(symRef("Data_Eq", "Get_Data_Eq_eqNumber"), []),
    ),
  ]);
  const liveStrRebox = new Go.GoCall(symRef("TestMod", "Rebox_TestMod_eqString"), [
    coerceCall(
      "Constructor_Data_Eq_Eq[gopurs_runtime.Value]",
      new Go.GoCall(symRef("Data_Eq", "Get_Data_Eq_eqString"), []),
    ),
  ]);
  // Non-CAF Rebox (dynamic local argument) must NOT be dropped or hoisted!
  const dynRebox = new Go.GoCall(symRef("TestMod", "Rebox_TestMod_eqString"), [
    coerceCall("Constructor_Data_Eq_Eq[gopurs_runtime.Value]", new Go.GoVar("param_0")),
  ]);

  const fn = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_work"),
    params: [new Tuple("param_0", Go.TypeValue.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      // Dead dictionary rebox + dead field projection (must be eliminated!)
      new Go.GoAssign("d0", deadRebox),
      new Go.GoAssign("f0", new Go.GoSelector(new Go.GoVar("d0"), "V0")),
      new Go.GoMutate("_", new Go.GoVar("f0")),
      // Dead dynamic rebox (non-CAF argument: must NOT be dropped!)
      new Go.GoAssign("dyn0", dynRebox),
      new Go.GoMutate("_", new Go.GoVar("dyn0")),
      // Live CAF rebox used twice in a loop (must hoist & deduplicate to 1 cached getter!)
      new Go.GoFor("", [
        new Go.GoAssign("eqN1", liveNumRebox),
        new Go.GoAssign("eqN2", liveNumRebox),
        new Go.GoAssign("eqS", liveStrRebox),
        new Go.GoReturn(
          new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Apply3"), [
            new Go.GoSelector(new Go.GoVar("eqN1"), "V0"),
            new Go.GoSelector(new Go.GoVar("eqN2"), "V0"),
            new Go.GoSelector(new Go.GoVar("eqS"), "V0"),
          ]),
        ),
      ]),
    ]),
  });

  const outDecls = ReboxOpt.optimizeDecls("TestMod")(reboxDecls)([fn]);
  const printed = outDecls.map(printGoDecl).join("\n");

  // 1. Dead semiringInt rebox and its .V0 projection must be gone!
  assert.doesNotMatch(printed, /Rebox_TestMod_semiringInt/, "dead CAF Rebox_* must be eliminated");
  assert.doesNotMatch(printed, /\bd0\b|\bf0\b/, "dead projection vars must be removed");

  // 2. Dynamic non-CAF Rebox must stay untouched
  assert.match(printed, /dyn0 := Rebox_TestMod_eqString/, "non-CAF Rebox must not be dropped or hoisted");

  // 3. Live CAF Reboxes must be hoisted into deduplicated sync.Once cached getters
  assert.equal(
    (printed.match(/func Get_TestMod___const_rebox_/g) || []).length,
    2,
    "expected 2 deduplicated cached getters (eqNumber once, eqString once)",
  );
  assert.equal(
    (printed.match(/:= Get_TestMod___const_rebox_0\(\)/g) || []).length,
    2,
    "duplicate live CAF Rebox_*(eqNumber) calls must share one cached getter",
  );
  assert.match(printed, /sync\.Once/, "hoisted CAF Rebox getters must be race-safe via sync.Once");
});
