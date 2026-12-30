import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import * as Map from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { empty as emptySet, fromFoldable as setFromFoldable } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import { foldableArray } from "../../../output/Data.Foldable/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoConversions from "../../../output/Gopurs.Ast.GoConversions/index.js";
import * as Rebox from "../../../output/Gopurs.Ast.GoConversions.Rebox/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { exprTypeToGoType, exprTypeToGenericGoType } from "../../../output/Gopurs.Ast.GoTypes/index.js";
import { StmtEmpty, flattenStmts } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import * as ListOpsFoldl from "../../../output/Gopurs.Intrinsics.ListOps.Foldl/index.js";
import { buildPointerAdtMetadata, buildEnumAdtMetadata } from "../../../output/Gopurs.Metadata.AdtMetadata/index.js";
import {
  buildConstructorTypes,
  collectElidedConstructors,
} from "../../../output/Gopurs.Metadata.ConstructorMetadata/index.js";
import {
  collectSharedRecordShapes,
  isListFieldShared,
} from "../../../output/Gopurs.Metadata.SharedRecordLayout/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const adt = (name, args = []) => new C.ADT(name, name.split("."), args);
const variable = (name) => new C.TypeVar(name);
const list = (element) => adt("Data.List.Types.List", [element]);
const row = (fields, tail = Nothing.value) =>
  new C.Record(
    new C.Row(
      fields.map(([k, v]) => new Tuple(k, v)),
      tail,
    ),
  );
const ann = (type) => ({ span: C.emptySpan, meta: Nothing.value, sourceUsage: Nothing.value, type: new Just(type) });

const baseModules = [
  {
    name: "Data.List.Types",
    dataDecls: [
      {
        name: "List",
        vars: ["a"],
        constructors: [
          { name: "Nil", fields: [] },
          { name: "Cons", fields: [variable("a"), list(variable("a"))] },
        ],
      },
    ],
  },
  {
    name: "Data.Tuple",
    dataDecls: [
      { name: "Tuple", vars: ["a", "b"], constructors: [{ name: "Tuple", fields: [variable("a"), variable("b")] }] },
    ],
  },
  {
    name: "Acme",
    dataDecls: [
      { name: "Box", vars: ["a"], constructors: [{ name: "Box", fields: [variable("a")] }] },
      {
        name: "Tag",
        vars: [],
        constructors: [
          { name: "T0", fields: [] },
          { name: "T1", fields: [] },
        ],
      },
    ],
  },
].map((m) => ({ ...m, decls: [], foreign: Map.empty, classDecls: [] }));

const baseMeta = withReboxFields({
  ctorTypes: buildConstructorTypes(baseModules),
  elidedCtors: collectElidedConstructors(baseModules),
  ...buildPointerAdtMetadata(baseModules),
  ...buildEnumAdtMetadata(baseModules),
  classDeclsFields: Map.empty,
  globalTypes: Map.empty,
  globalFunctions: Map.empty,
});

const mkStateRef = () =>
  Ref.new({
    declarations: [],
    globalId: 0,
    reboxPairs: emptySet,
    recordUnboxers: Map.empty,
    recordBoxers: Map.empty,
    flatSumAdts: Map.empty,
  })();

test("SharedRecordLayout + GoTypes erase List fields on function-value records across multi-type payloads while preserving native non-boundary records", () => {
  const payloads = [
    ["Int", C.Int.value],
    ["Number", C.Number.value],
    ["String", C.String.value],
    ["Boolean", C.Boolean.value],
    [
      "FlatRecord",
      row([
        ["x", C.Int.value],
        ["y", C.Number.value],
      ]),
    ],
    ["EnumADT", adt("Acme.Tag")],
  ];

  for (const [label, elemTy] of payloads) {
    const recTy = row([
      ["items", list(elemTy)],
      ["count", C.Int.value],
    ]);
    const hofTy = new C.Func([recTy], C.Int.value);
    const mod = {
      name: "Caller",
      decls: [
        new C.NonRec(new C.Binding(ann(hofTy), "cb", new C.ExprVar(ann(hofTy), new C.Qualified(new Just("Ext"), "f")))),
      ],
      dataDecls: [],
      foreign: Map.empty,
      classDecls: [],
    };
    const shared = collectSharedRecordShapes(baseMeta.pointerAdtPaths)(baseMeta.enumAdts)([...baseModules, mod]);
    const fields = recTy.value0.value0;
    assert.equal(isListFieldShared(shared)(fields), true, `${label}: function-value list record should be selected`);

    const goTy = exprTypeToGoType(shared)(baseMeta.pointerAdtPaths)(baseMeta.enumAdts)(baseMeta.elidedCtors)("Caller")(
      recTy,
    );
    assert.ok(goTy instanceof Go.TypeRecord, `${label}: record itself stays a native Go struct`);
    const itemsField = goTy.value0.find((p) => p.value0 === "items");
    assert.deepEqual(
      itemsField.value1.value0.typeArgs,
      [Go.TypeValue.value],
      `${label}: List field erased to *Cons[Value]`,
    );

    // Generic declaration of the same shape must match concrete layout when instantiated.
    const polyRec = row([
      ["items", list(variable("a"))],
      ["count", C.Int.value],
    ]);
    const genGoTy = exprTypeToGenericGoType(shared)(baseMeta.pointerAdtPaths)(baseMeta.enumAdts)(baseMeta.elidedCtors)([
      "a",
    ])("Caller")(polyRec);
    const genItems = genGoTy.value0.find((p) => p.value0 === "items");
    assert.deepEqual(
      genItems.value1.value0.typeArgs,
      [Go.TypeValue.value],
      `${label}: generic record List field agrees with concrete layout`,
    );

    // Unselected record (not crossing a function-value boundary) retains native List elements for scalar payloads.
    if (["Int", "Number", "String", "Boolean", "EnumADT"].includes(label)) {
      const nativeGo = exprTypeToGoType(emptySet)(baseMeta.pointerAdtPaths)(baseMeta.enumAdts)(baseMeta.elidedCtors)(
        "Caller",
      )(recTy);
      const nativeItems = nativeGo.value0.find((p) => p.value0 === "items");
      assert.notDeepEqual(
        nativeItems.value1.value0.typeArgs,
        [Go.TypeValue.value],
        `${label}: non-boundary record keeps native List`,
      );
    }
  }
});

test("SharedContainerLayout canonicalizes deep-reboxing List payloads (composite records, typed pointers, typed slices)", () => {
  const compositeRec = row([
    ["inner", row([["a", C.Int.value]])],
    ["tag", C.String.value],
  ]);
  const typedBox = adt("Acme.Box", [C.String.value]);
  const arrRec = new C.Array(row([["k", C.String.value]]));
  for (const [label, elemTy] of [
    ["List composite record", compositeRec],
    ["List non-Tuple typed pointer", typedBox],
    ["List typed record slice", arrRec],
  ]) {
    const goTy = exprTypeToGoType(emptySet)(baseMeta.pointerAdtPaths)(baseMeta.enumAdts)(baseMeta.elidedCtors)("M")(
      list(elemTy),
    );
    assert.deepEqual(goTy.value0.typeArgs, [Go.TypeValue.value], `${label}: should canonicalize to *Cons[Value]`);
  }

  // List (List Int) must keep its native *Cons[*Cons[int64]] layout so nested list
  // constructors never deep-copy inner lists on cons/uncons.
  const nestedIntList = exprTypeToGoType(emptySet)(baseMeta.pointerAdtPaths)(baseMeta.enumAdts)(baseMeta.elidedCtors)(
    "M",
  )(list(list(C.Int.value)));
  assert.equal(nestedIntList.value0.typeArgs.length, 1);
  assert.equal(nestedIntList.value0.typeArgs[0].value0?.fullName, "Data.List.Types.List");
  assert.deepEqual(nestedIntList.value0.typeArgs[0].value0?.typeArgs, [Go.TypeInt64.value]);
});

test("GoConversions cancels Cons Rebox round-trips in O(1) and coerces TypeNativeArray directly without BoxTypedSlice", () => {
  const stateRef = mkStateRef();
  const consNames = Go.constructorNames("Data_List_Types")("Cons");
  const consPtr = (elemTy) =>
    Go.structPointer({
      baseStructName: consNames.baseStructName,
      fullName: "Data.List.Types.List",
      structName: consNames.structName,
      symbol: consNames.symbol,
    })([elemTy]);

  const strCons = consPtr(Go.TypeString.value);
  const valCons = consPtr(Go.TypeValue.value);
  const reboxValToStr = Rebox.request(stateRef)("TestMod")(new Go.GoVar("tailVal"))(valCons.value0)(strCons.value0);
  const consCtor = new Go.GoConstructor(
    "1358893437",
    consNames.symbol,
    [Go.TypeString.value],
    [new Go.GoVar("headStr"), reboxValToStr],
  );

  // Coercing Cons[string]{headStr, Rebox[Value->string](tailVal)} -> Cons[Value] must cancel Rebox!
  const coerced = GoConversions.coerceGoExpr(stateRef)("TestMod")(consCtor)(strCons)(valCons);
  const printed = printGoExpr(coerced);
  assert.doesNotMatch(printed, /Rebox_/, "Cons coercion must cancel nested Rebox in O(1)");
  assert.match(printed, /gopurs_runtime\.Str\(headStr\), tailVal/, "tail must stay tailVal directly");

  // Direct TypeNativeArray coercion between two record slices avoids BoxTypedSlice/ArrayValues round-trip.
  const recA = new Go.TypeRecord([new Tuple("a", Go.TypeInt64.value), new Tuple("b", Go.TypeString.value)]);
  const recB = new Go.TypeRecord([new Tuple("a", Go.TypeInt64.value), new Tuple("b", Go.TypeValue.value)]);
  const coercedSlice = GoConversions.coerceGoExpr(stateRef)("TestMod")(new Go.GoVar("xs"))(
    new Go.TypeNativeArray(recA),
  )(new Go.TypeNativeArray(recB));
  const slicePrinted = printGoExpr(coercedSlice);
  assert.doesNotMatch(
    slicePrinted,
    /BoxTypedSlice|ArrayValues|TryUnboxTypedSlice/,
    "slice coercion must convert elements directly",
  );
  assert.match(slicePrinted, /for _ca_i, _ca_v := range _ca_src/, "slice coercion must use direct range loop");
});

test("Iterative slabbed Rebox handles 50,000-element lists across Int, Number (NaN/-0.0/Inf), String, and Boolean without recursion", () => {
  const stateRef = mkStateRef();
  const consNames = Go.constructorNames("Data_List_Types")("Cons");
  const consPtr = (elemTy) =>
    Go.structPointer({
      baseStructName: consNames.baseStructName,
      fullName: "Data.List.Types.List",
      structName: consNames.structName,
      symbol: consNames.symbol,
    })([elemTy]);

  const pairs = [
    [Go.TypeInt64.value, "Int"],
    [Go.TypeFloat64.value, "Float"],
    [Go.TypeString.value, "Str"],
    [Go.TypeBool.value, "Bool"],
  ];
  for (const [ty] of pairs) {
    Rebox.request(stateRef)("IterRebox")(new Go.GoVar("x"))(consPtr(ty).value0)(consPtr(Go.TypeValue.value).value0);
    Rebox.request(stateRef)("IterRebox")(new Go.GoVar("x"))(consPtr(Go.TypeValue.value).value0)(consPtr(ty).value0);
  }
  const decls = GoConversions.generateReboxFunctions(baseMeta)(stateRef)("IterRebox")();
  assert.equal(decls.length, 8);
  const code = decls.map(printGoDecl).join("\n\n");
  assert.match(code, /for _cur := in; _cur != nil; _cur = _cur\.V1/, "Rebox on Cons must be iterative");
  assert.match(code, /_slab :?= make\(/, "Iterative Rebox must allocate nodes in a contiguous slab");

  // Compile and execute generated iterative Rebox functions in Go with special IEEE-754 values and 50,000 nodes.
  const dir = mkdtempSync(join(tmpdir(), "gopurs-iter-rebox-"));
  try {
    writeFileSync(join(dir, "go.mod"), "module iterrebox\n\ngo 1.24\n");
    const rtDir = join(dir, "gopurs_runtime");
    spawnSync("mkdir", ["-p", rtDir], { stdio: "inherit" });
    writeFileSync(join(rtDir, "runtime.go"), runtimeGoCode);

    const fnNames = decls.map((d) => d.value0.name.name);
    const findFn = (sub) =>
      fnNames.find((n) => code.includes(`func ${n}(in *Constructor_Data_List_Types_Cons[${sub}])`));
    const intToVal = findFn("int64");
    const fltToVal = findFn("float64");
    const strToVal = findFn("string");
    const boolToVal = findFn("bool");
    const valToInt = decls.find((d) => d.value0.result.value0.typeArgs[0] === Go.TypeInt64.value).value0.name.name;
    const valToFlt = decls.find((d) => d.value0.result.value0.typeArgs[0] === Go.TypeFloat64.value).value0.name.name;
    const valToStr = decls.find((d) => d.value0.result.value0.typeArgs[0] === Go.TypeString.value).value0.name.name;
    const valToBool = decls.find((d) => d.value0.result.value0.typeArgs[0] === Go.TypeBool.value).value0.name.name;

    const testGo = `package main

import (
	"math"
	"testing"
	gopurs_runtime "iterrebox/gopurs_runtime"
)

type Constructor_Data_List_Types_Cons[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Data_List_Types_Cons[T_a]
}

${code}

func TestIterativeReboxMultiType(t *testing.T) {
	if ${intToVal}(nil) != nil || ${valToInt}(nil) != nil {
		t.Fatal("nil must round-trip to nil")
	}
	// 50,000-element Int list
	var intHead *Constructor_Data_List_Types_Cons[int64]
	for i := int64(49999); i >= 0; i-- {
		intHead = &Constructor_Data_List_Types_Cons[int64]{Rc: 1, V0: i, V1: intHead}
	}
	intRt := ${valToInt}(${intToVal}(intHead))
	for i := int64(0); i < 50000; i++ {
		if intRt == nil || intRt.V0 != i {
			t.Fatalf("int mismatch at %d", i)
		}
		intRt = intRt.V1
	}
	if intRt != nil {
		t.Fatal("extra int tail")
	}

	// IEEE-754 edge cases: NaN, -0.0, +Inf, -Inf
	negZero := math.Copysign(0, -1)
	flts := []float64{math.NaN(), negZero, math.Inf(1), math.Inf(-1), 3.5}
	var fHead *Constructor_Data_List_Types_Cons[float64]
	for i := len(flts) - 1; i >= 0; i-- {
		fHead = &Constructor_Data_List_Types_Cons[float64]{Rc: 1, V0: flts[i], V1: fHead}
	}
	fRt := ${valToFlt}(${fltToVal}(fHead))
	if !math.IsNaN(fRt.V0) { t.Fatal("NaN lost") }
	fRt = fRt.V1
	if fRt.V0 != 0 || !math.Signbit(fRt.V0) { t.Fatal("-0.0 signbit lost") }
	fRt = fRt.V1
	if !math.IsInf(fRt.V0, 1) { t.Fatal("+Inf lost") }
	fRt = fRt.V1
	if !math.IsInf(fRt.V0, -1) { t.Fatal("-Inf lost") }
	fRt = fRt.V1
	if fRt.V0 != 3.5 || fRt.V1 != nil { t.Fatal("3.5 mismatch") }

	// String + Boolean round-trip
	sHead := &Constructor_Data_List_Types_Cons[string]{V0: "α", V1: &Constructor_Data_List_Types_Cons[string]{V0: ""}}
	sRt := ${valToStr}(${strToVal}(sHead))
	if sRt.V0 != "α" || sRt.V1.V0 != "" || sRt.V1.V1 != nil { t.Fatal("string mismatch") }

	bHead := &Constructor_Data_List_Types_Cons[bool]{V0: true, V1: &Constructor_Data_List_Types_Cons[bool]{V0: false}}
	bRt := ${valToBool}(${boolToVal}(bHead))
	if !bRt.V0 || bRt.V1.V0 || bRt.V1.V1 != nil { t.Fatal("bool mismatch") }
}
`;
    writeFileSync(join(dir, "rebox_test.go"), testGo);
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

test("ListOps.Foldl emits direct unboxed loops for non-lambda step functions and preserves strict step evaluation", () => {
  const te = (syn) => new TcoExpr({}, syn);
  const tqvar = (m, n) => te(new S.Var(new C.Qualified(new Just(m), n)));
  const tloc = (name, lvl) => te(new S.Local(new Just(name), lvl));
  const consNames = Go.constructorNames("Data_List_Types")("Cons");
  const strCons = Go.structPointer({
    baseStructName: consNames.baseStructName,
    fullName: "Data.List.Types.List",
    structName: consNames.structName,
    symbol: consNames.symbol,
  })([Go.TypeString.value]);

  const ctx = {
    metadata: baseMeta,
    codegenStateRef: mkStateRef(),
    depth: 0,
    modNameStr: "FoldProbe",
    recVars: [],
    moduleFunctions: Map.empty,
    liftedLocals: Map.empty,
    inlineLoops: Map.empty,
    directEffects: Map.empty,
    bound: Map.empty,
    localExprTypes: Map.empty,
    tcoIdent: Nothing.value,
    loopCtx: [],
    options: { isTail: false, inEffectBlock: false },
    mbExpectedExprType: new Just(C.Int.value),
    mbExpectedGoType: new Just(Go.TypeInt64.value),
  };

  let sawAppStep = false;
  const translate = (c) => (nextId) => (node) => {
    const syn = node.value1;
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitInt) {
      return { stmts: StmtEmpty.value, expr: new Go.GoInt(syn.value0.value0), exprType: Go.TypeInt64.value, nextId };
    }
    if (syn instanceof S.Local && syn.value0 instanceof Just && syn.value0.value0 === "xs") {
      return { stmts: StmtEmpty.value, expr: new Go.GoVar("xs_0"), exprType: strCons, nextId };
    }
    if (syn instanceof S.App) {
      sawAppStep = true;
      return { stmts: StmtEmpty.value, expr: Go.rawGo("stepCall(acc, elem)"), exprType: Go.TypeInt64.value, nextId };
    }
    return { stmts: StmtEmpty.value, expr: Go.rawGo("mkStep()"), exprType: Go.TypeValue.value, nextId };
  };

  // Case 1: direct local step function `foldl stepFn 0 xs`
  const dict = tqvar("Data.List.Types", "foldableList");
  const foldlAcc = te(new S.Accessor(dict, new S.GetProp("foldl")));
  const callDirect = ListOpsFoldl.emitListFoldl(translate)(ctx)(1)(te(new S.Lit(new C.LitInt(0))))(foldlAcc)([
    tloc("forward", 7),
    te(new S.Lit(new C.LitInt(0))),
    tloc("xs", 2),
  ]);
  assert.ok(callDirect instanceof Just, "direct local step function must be lowered by ListOps.Foldl");
  assert.equal(sawAppStep, true, "loop body must translate App(step, [acc, elem]) directly");
  const directCode = printGoExpr(callDirect.value0.expr);
  assert.match(directCode, /for ; listFold_.*_cur != nil;/, "must emit direct Cons traversal loop");
  assert.doesNotMatch(directCode, /listFold_step_/, "direct Local step must not be re-boxed into temporary");

  // Case 2: non-trivial step expression `foldl (mkStep x) 0 xs` must evaluate step ONCE before the loop!
  const nonTrivialStep = te(new S.PrimOp(new S.Op1(S.OpBooleanNot.value, tloc("flag", 9))));
  const callStrict = ListOpsFoldl.emitListFoldl(translate)(ctx)(10)(te(new S.Lit(new C.LitInt(0))))(foldlAcc)([
    nonTrivialStep,
    te(new S.Lit(new C.LitInt(0))),
    tloc("xs", 2),
  ]);
  assert.ok(callStrict instanceof Just, "complex step expression must also lower");
  const preStmts = flattenStmts(callStrict.value0.stmts).map(printGoExpr).join("\n");
  assert.match(
    preStmts,
    /listFold_step_.*:= mkStep\(\)/,
    "complex step expression must be evaluated once strictly before loop",
  );
});
