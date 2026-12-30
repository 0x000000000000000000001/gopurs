import assert from "node:assert/strict";
import test from "node:test";
import { empty as emptyMap } from "../../../output/Data.Map/index.js";
import { Nothing } from "../../../output/Data.Maybe/index.js";
import { empty as emptySet, toUnfoldable } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import { unfoldableArray } from "../../../output/Data.Unfoldable/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import { buildPointerAdtMetadata, buildEnumAdtMetadata } from "../../../output/Gopurs.Metadata.AdtMetadata/index.js";
import * as ConstructorLayout from "../../../output/Gopurs.Metadata.ConstructorLayout/index.js";
import {
  buildConstructorTypes,
  collectElidedConstructors,
} from "../../../output/Gopurs.Metadata.ConstructorMetadata/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { coerceGoExpr, unboxGoExpr } from "../../../output/Gopurs.Ast.GoConversions/index.js";
import { exprTypeToGoType, exprTypeToGenericGoType } from "../../../output/Gopurs.Ast.GoTypes/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { hashString } from "../../../output/PureScript.Backend.Optimizer.FfiSupport/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const adt = (name, args = []) => new C.ADT(name, name.split("."), args);
const variable = (name) => new C.TypeVar(name);
const row = (fields) =>
  new C.Record(
    new C.Row(
      fields.map(([name, type]) => new Tuple(name, type)),
      Nothing.value,
    ),
  );
const tuple = (a, b) => adt("Data.Tuple.Tuple", [a, b]);
const list = (a) => adt("Data.List.Types.List", [a]);

const modules = [
  {
    name: "Data.Tuple",
    dataDecls: [
      { name: "Tuple", vars: ["a", "b"], constructors: [{ name: "Tuple", fields: [variable("a"), variable("b")] }] },
    ],
    classDecls: [],
  },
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
    classDecls: [],
  },
  {
    name: "Data.Either",
    dataDecls: [
      {
        name: "Either",
        vars: ["a", "b"],
        constructors: [
          { name: "Left", fields: [variable("a")] },
          { name: "Right", fields: [variable("b")] },
        ],
      },
    ],
    classDecls: [],
  },
  {
    name: "Control.Monad.Rec.Class",
    dataDecls: [
      {
        name: "Step",
        vars: ["a", "b"],
        constructors: [
          { name: "Loop", fields: [variable("a")] },
          { name: "Done", fields: [variable("b")] },
        ],
      },
    ],
    classDecls: [],
  },
];
const metadata = withReboxFields({
  ctorTypes: buildConstructorTypes(modules),
  elidedCtors: collectElidedConstructors(modules),
  ...buildPointerAdtMetadata(modules),
  ...buildEnumAdtMetadata(modules),
  classDeclsFields: emptyMap,
  globalTypes: emptyMap,
  globalFunctions: emptyMap,
});

const valueType = (type) =>
  exprTypeToGoType(metadata.sharedRecords)(metadata.pointerAdtPaths)(metadata.enumAdts)(metadata.elidedCtors)("Test")(
    type,
  );
const genericType = (type, vars = []) =>
  exprTypeToGenericGoType(metadata.sharedRecords)(metadata.pointerAdtPaths)(metadata.enumAdts)(metadata.elidedCtors)(
    vars,
  )("Test")(type);
const argsOf = (type) => type.value0.typeArgs;

const pos = row([
  ["column", C.Int.value],
  ["line", C.Int.value],
]);
const range = row([
  ["start", pos],
  ["end", pos],
]);
const sourceToken = row([
  ["leadingComments", new C.Array(variable("c"))],
  ["range", range],
  ["trailingComments", new C.Array(variable("c"))],
  ["value", variable("t")],
]);

test("Tuple carrying nested/array-bearing records or boxed Value/[]Value slots shares Tuple[Value, Value]", () => {
  const layoutPair = tuple(sourceToken, list(variable("x")));
  assert.deepEqual(argsOf(valueType(layoutPair)), [Go.TypeValue.value, Go.TypeValue.value]);

  const nestedOnly = tuple(
    row([
      ["range", range],
      ["tag", C.Int.value],
    ]),
    C.Int.value,
  );
  assert.deepEqual(argsOf(valueType(nestedOnly)), [Go.TypeValue.value, Go.TypeValue.value]);

  const arrayFieldRecord = tuple(row([["items", new C.Array(C.Int.value)]]), C.String.value);
  assert.deepEqual(argsOf(valueType(arrayFieldRecord)), [Go.TypeValue.value, Go.TypeValue.value]);

  assert.deepEqual(argsOf(valueType(tuple(variable("a"), new C.Array(variable("b"))))), [
    Go.TypeValue.value,
    Go.TypeValue.value,
  ]);
  assert.deepEqual(argsOf(valueType(tuple(new C.Array(variable("a")), variable("b")))), [
    Go.TypeValue.value,
    Go.TypeValue.value,
  ]);
  assert.deepEqual(argsOf(valueType(tuple(new C.Array(variable("a")), new C.Array(variable("b"))))), [
    Go.TypeValue.value,
    Go.TypeValue.value,
  ]);
});

test("flat scalar records, scalar tuples, primitive array tuples and generic tuples stay native", () => {
  assert.deepEqual(argsOf(valueType(tuple(C.Int.value, C.Int.value))), [Go.TypeInt64.value, Go.TypeInt64.value]);
  assert.deepEqual(argsOf(valueType(tuple(C.String.value, C.String.value))), [
    Go.TypeString.value,
    Go.TypeString.value,
  ]);
  assert.deepEqual(argsOf(valueType(tuple(C.Int.value, new C.Array(C.Int.value)))), [
    Go.TypeInt64.value,
    new Go.TypeNativeArray(Go.TypeInt64.value),
  ]);
  assert.deepEqual(argsOf(valueType(tuple(pos, C.Int.value))), [valueType(pos), Go.TypeInt64.value]);
  assert.deepEqual(argsOf(genericType(tuple(variable("a"), variable("b")), ["a", "b"])), [
    new Go.TypeGenericParam("a"),
    new Go.TypeGenericParam("b"),
  ]);
  assert.deepEqual(argsOf(genericType(tuple(sourceToken, variable("b")), ["b"])), [
    valueType(sourceToken),
    new Go.TypeGenericParam("b"),
  ]);
});

test("nested List (List Value) shares Cons[Value] while List (List Int), List Int and flat-Tuple List stay native", () => {
  assert.deepEqual(argsOf(valueType(list(list(variable("a"))))), [Go.TypeValue.value]);
  assert.deepEqual(argsOf(valueType(list(C.Int.value))), [Go.TypeInt64.value]);
  const listOfIntListArgs = argsOf(valueType(list(list(C.Int.value))));
  assert.equal(listOfIntListArgs.length, 1);
  assert.equal(listOfIntListArgs[0].value0.fullName, "Data.List.Types.List");
  assert.deepEqual(listOfIntListArgs[0].value0.typeArgs, [Go.TypeInt64.value]);
  const listOfFlatTupleArgs = argsOf(valueType(list(tuple(C.Int.value, C.String.value))));
  assert.equal(listOfFlatTupleArgs.length, 1);
  assert.equal(listOfFlatTupleArgs[0].value0.fullName, "Data.Tuple.Tuple");
  assert.deepEqual(listOfFlatTupleArgs[0].value0.typeArgs, [Go.TypeInt64.value, Go.TypeString.value]);
});

test("GoConversions cancels redundant ArrayValues(Array(_)) and Unbox*(Box*StructPtrSlice) roundtrips", () => {
  const newState = () =>
    Ref.new({
      declarations: [],
      globalId: 0,
      reboxPairs: emptySet,
      recordBoxers: emptyMap,
      recordUnboxers: emptyMap,
    })();

  const arrayNil = new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Array"), [Go.rawGo("nil")]);
  const unboxedNil = unboxGoExpr(newState())("Test")(arrayNil)(Go.TypeValue.value)(
    new Go.TypeNativeArray(Go.TypeValue.value),
  );
  assert.equal(printGoExpr(unboxedNil), "([]gopurs_runtime.Value)(nil)");

  const arrayXs = new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Array"), [new Go.GoVar("xs")]);
  const unboxedXs = unboxGoExpr(newState())("Test")(arrayXs)(Go.TypeValue.value)(
    new Go.TypeNativeArray(Go.TypeValue.value),
  );
  assert.equal(printGoExpr(unboxedXs), "xs");

  const boxedTuplePtr = Go.structPointer({
    baseStructName: "Data_Data_Tuple_Tuple",
    fullName: "Data.Tuple.Tuple",
    structName: "Constructor_Data_Tuple_Tuple",
    symbol: { owner: "generated/Data_Tuple", name: "Constructor_Data_Tuple_Tuple" },
  })([Go.TypeValue.value, Go.TypeValue.value]);
  const intTuplePtr = Go.structPointer({
    baseStructName: "Data_Data_Tuple_Tuple",
    fullName: "Data.Tuple.Tuple",
    structName: "Constructor_Data_Tuple_Tuple",
    symbol: { owner: "generated/Data_Tuple", name: "Constructor_Data_Tuple_Tuple" },
  })([Go.TypeInt64.value, Go.TypeInt64.value]);

  const tag = hashString("Data_Data_Tuple_Tuple");
  const boxedSlice = new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "BoxStructPtrSlice"), [
    new Go.GoVar("ptrs"),
    Go.rawGo(tag),
  ]);
  const unboxedSlice = unboxGoExpr(newState())("Test")(boxedSlice)(Go.TypeValue.value)(
    new Go.TypeNativeArray(boxedTuplePtr),
  );
  assert.equal(printGoExpr(unboxedSlice), "ptrs");

  const state = newState();
  const boxedTypedSlice = coerceGoExpr(state)("Test")(new Go.GoVar("typedPtrs"))(new Go.TypeNativeArray(intTuplePtr))(
    Go.TypeValue.value,
  );
  assert.match(printGoExpr(boxedTypedSlice), /^gopurs_runtime\.BoxReboxedStructPtrSlice\(typedPtrs,/);
  assert.equal(toUnfoldable(unfoldableArray)(Ref.read(state)().reboxPairs).length, 1);

  const roundTripped = coerceGoExpr(state)("Test")(boxedTypedSlice)(Go.TypeValue.value)(
    new Go.TypeNativeArray(intTuplePtr),
  );
  assert.equal(printGoExpr(roundTripped), "typedPtrs");
  assert.equal(
    toUnfoldable(unfoldableArray)(Ref.read(state)().reboxPairs).length,
    1,
    "cancelling UnboxReboxedStructPtrSlice(BoxReboxedStructPtrSlice(_)) must not register the reverse Rebox helper",
  );
});

test("saturated boxed-only sum constructors (e.g. Step) allocate erased Value payloads while Either and List stay specialized", () => {
  const stepTy = adt("Control.Monad.Rec.Class.Step", [
    row([
      ["count", C.Int.value],
      ["items", list(C.Int.value)],
    ]),
    list(C.Int.value),
  ]);
  const preparedLoop = ConstructorLayout.prepare(ConstructorLayout.Saturated.value)(metadata)("Test")(
    "Control.Monad.Rec.Class",
  )("Loop")(stepTy);
  assert.deepEqual(preparedLoop.typeArgs, [Go.TypeValue.value, Go.TypeValue.value]);

  const preparedDone = ConstructorLayout.prepare(ConstructorLayout.Saturated.value)(metadata)("Test")(
    "Control.Monad.Rec.Class",
  )("Done")(stepTy);
  assert.deepEqual(preparedDone.typeArgs, [Go.TypeValue.value, Go.TypeValue.value]);

  const eitherTy = adt("Data.Either.Either", [C.String.value, C.Int.value]);
  const preparedRight = ConstructorLayout.prepare(ConstructorLayout.Saturated.value)(metadata)("Test")("Data.Either")(
    "Right",
  )(eitherTy);
  assert.deepEqual(preparedRight.typeArgs, [Go.TypeString.value, Go.TypeInt64.value]);

  const preparedCons = ConstructorLayout.prepare(ConstructorLayout.Saturated.value)(metadata)("Test")(
    "Data.List.Types",
  )("Cons")(list(C.Int.value));
  assert.deepEqual(preparedCons.typeArgs, [Go.TypeInt64.value]);
});
