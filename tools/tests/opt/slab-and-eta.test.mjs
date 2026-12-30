import assert from "node:assert/strict";
import test from "node:test";
import { empty as emptyMap, lookup as mapLookup } from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as LinearOrdMapLoops from "../../../output/Gopurs.Opt.Linear.LinearOrdMapLoops/index.js";
import * as ModuleBindings from "../../../output/Gopurs.Codegen.ModuleBindings/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as SlabLoops from "../../../output/Gopurs.Opt.Linear.SlabLoops/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const metadata = withReboxFields({
  elidedCtors: emptySet,
  ctorTypes: emptyMap,
  pointerAdtPaths: emptyMap,
  pointerAdtNodes: emptySet,
  pointerAdtLeaves: emptyMap,
  enumAdts: emptySet,
  enumCtors: emptySet,
  globalTypes: emptyMap,
  globalFunctions: emptyMap,
  classDeclsFields: emptyMap,
});

test("ModuleBindings.prepare eta-expands pure LetRec worker-wrapper partial apps and rejects impure or Effect ones", () => {
  const e = (syn) => new NeutralExpr(syn);
  const typed = (ty, x) => e(new S.Typed(ty, x));
  const local = (name, lvl) => e(new S.Local(new Just(name), lvl));
  const intLit = (n) => e(new S.Lit(new C.LitInt(n)));
  const nilCtor = e(
    new S.CtorSaturated(new C.Qualified(new Just("Data.List.Types"), "Nil"), C.SumType.value, "List", "Nil", []),
  );
  const goAbs = e(
    new S.Abs(
      [new Tuple(new Just("acc"), 1), new Tuple(new Just("x"), 2), new Tuple(new Just("y"), 3)],
      local("acc", 1),
    ),
  );

  // 1. Pure partial application `let rec go = \acc x y -> ... in go Nil` with Func [Int, Int] Int -> arity 2!
  const pureType = new C.Func([C.Int.value, C.Int.value], C.Int.value);
  const pureWrapper = typed(
    pureType,
    e(new S.LetRec(0, [new Tuple("go", goAbs)], e(new S.App(local("go", 0), [nilCtor])))),
  );

  // 2. Non-trivial applied arg `go (expensive 1)` must NOT be eta-expanded (would duplicate work)
  const impureArg = e(new S.App(e(new S.Var(new C.Qualified(new Just("Probe"), "expensive"))), [intLit(1)]));
  const nonTrivialWrapper = typed(
    pureType,
    e(new S.LetRec(0, [new Tuple("go", goAbs)], e(new S.App(local("go", 0), [impureArg])))),
  );

  // 3. Effect-returning partial app with declared arity 0 (`Effect Int`) must NOT eta-expand past declared arity
  const effectType = new C.ADT("Effect.Effect", ["Effect", "Effect"], [C.Int.value]);
  const goEff = e(new S.Abs([new Tuple(new Just("acc"), 1), new Tuple(new Just("u"), 2)], local("acc", 1)));
  const effWrapper = typed(
    effectType,
    e(new S.LetRec(0, [new Tuple("go", goEff)], e(new S.App(local("go", 0), [intLit(0)])))),
  );

  const mod = {
    name: "EtaFixture",
    bindings: [
      {
        recursive: false,
        bindings: [
          new Tuple("pureWrap", pureWrapper),
          new Tuple("nonTrivial", nonTrivialWrapper),
          new Tuple("effWrap", effWrapper),
        ],
      },
    ],
    comments: [],
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    dataTypes: emptyMap,
    dataDecls: [],
    classDecls: [],
    foreign: emptyMap,
    implementations: emptyMap,
    directives: emptyMap,
  };
  const prepared = ModuleBindings.prepare(metadata)("EtaFixture")(mod);
  const findFn = (target) => mapLookup(ordString)(target)(prepared.functions).value0;
  assert.equal(findFn("pureWrap").arity, 2, "pure LetRec partial application must expose arity-2 native worker");
  assert.equal(findFn("nonTrivial").arity, 0, "non-trivial applied argument must stay a CAF");
  assert.equal(findFn("effWrap").arity, 0, "Effect-typed partial application must not eta-expand past declared arity");
});

test("SlabLoops descends into GoForRange, synchronous IIFEs, and pure GoCall args, handling empty-tag ctors without Rc", () => {
  const consSym = generated("Data_List_Types")("Constructor_Data_List_Types_Cons");
  const rightSym = generated("Data_Either")("Constructor_Data_Either_Right");
  const tupleSym = generated("Data_Tuple")("Constructor_Data_Tuple_Tuple");
  const rightCtor = new Go.GoBoxStructPointer(
    "2465973597",
    new Go.GoConstructor("", rightSym, [Go.TypeValue.value, Go.TypeValue.value], [new Go.GoVar("v")]),
  );
  const consCtor = new Go.GoConstructor("1358893437", consSym, [Go.TypeValue.value], [rightCtor, new Go.GoVar("acc")]);
  const tupleCtor = new Go.GoBoxStructPointer(
    "2339352186",
    new Go.GoConstructor(
      "2339352186",
      tupleSym,
      [Go.TypeValue.value, Go.TypeValue.value],
      [new Go.GoInt(1), new Go.GoInt(2)],
    ),
  );

  const iife = new Go.GoCall(
    new Go.GoFuncLit(
      [],
      [new Go.GoForRange("i := 0; i < 3; i++", [new Go.GoMutate("acc", consCtor)])],
      new Go.GoVar("acc"),
      Go.TypeValue.value,
    ),
    [],
  );
  const txInsert = new Go.GoCall(
    new Go.GoFuncBlock(
      [],
      [
        new Go.GoCall(new Go.GoSelector(new Go.GoVar("__ordTx_m"), "Insert"), [new Go.GoInt(1), tupleCtor]),
        new Go.GoReturn(Go.rawGo("gopurs_runtime.Value{}")),
      ],
      Go.TypeValue.value,
    ),
    [],
  );
  // Escaping closure must NOT share the loop's goroutine-local slab!
  const escaping = new Go.GoAssign("fn", new Go.GoFuncLit([], [], consCtor, Go.TypeValue.value));

  const loop = new Go.GoFor("loop0", [
    new Go.GoMutate("m_loop", txInsert),
    new Go.GoMutate("stk_loop", iife),
    escaping,
    new Go.GoContinue("loop0"),
  ]);
  const printed = printGoExpr(SlabLoops.optimize(loop));
  assert.match(printed, /var __slab_0 \[\]Constructor_Data_Tuple_Tuple/);
  assert.match(printed, /var __slab_1 \[\]Constructor_Data_Either_Right/);
  assert.match(printed, /var __slab_2 \[\]Constructor_Data_List_Types_Cons/);
  // Empty-tag Right ctor must NOT emit `.Rc = 1`, while Rc-tagged Cons/Tuple must
  assert.doesNotMatch(printed, /__slab_ptr_1\.Rc = 1/);
  assert.match(printed, /__slab_ptr_0\.Rc = 1/);
  assert.match(printed, /__slab_ptr_2\.Rc = 1/);
  // Escaping closure body keeps ordinary constructor allocation (no __slab_ptr inside closure return)
  assert.match(printed, /fn := func\(\) gopurs_runtime\.Value \{\nreturn \(&Constructor_Data_List_Types_Cons/);
});

test("LinearOrdMapLoops uses word-boundary matching so __slab_idx_2 does not falsely match idx_2", () => {
  const params = [new Tuple("idx_2", Go.TypeValue.value)];
  const loop = new Go.GoFor("go0", [
    Go.rawGo("var idx_2 gopurs_runtime.Value = idx_2_loop"),
    Go.rawGo("var __slab_idx_2 int"),
    Go.rawGo("__slab_idx_2++"),
    new Go.GoMutate(
      "idx_2_loop",
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapInsertInt"), [
        new Go.GoInt(1),
        new Go.GoInt(2),
        new Go.GoVar("idx_2"),
      ]),
    ),
    new Go.GoContinue("go0"),
  ]);
  const promoted = printGoExpr(LinearOrdMapLoops.optimize(params)(loop));
  assert.match(
    promoted,
    /OrdMapBeginInt\(idx_2_loop\)/,
    "substring __slab_idx_2 must not block linear promotion of idx_2",
  );

  // Genuine raw escape of idx_2 must still be rejected!
  const escapingLoop = new Go.GoFor("go0", [
    Go.rawGo("var idx_2 gopurs_runtime.Value = idx_2_loop"),
    Go.rawGo("sink(idx_2)"),
    new Go.GoMutate(
      "idx_2_loop",
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapInsertInt"), [
        new Go.GoInt(1),
        new Go.GoInt(2),
        new Go.GoVar("idx_2"),
      ]),
    ),
    new Go.GoContinue("go0"),
  ]);
  const rejected = printGoExpr(LinearOrdMapLoops.optimize(params)(escapingLoop));
  assert.doesNotMatch(rejected, /OrdMapBeginInt/, "real raw use of idx_2 must still reject linear promotion");
});

test("SlabLoops extracts constructors inside GoRecordDict, GoRecordUpdateNative, and GoStructValue while preserving left-to-right effect order", () => {
  const consSym = generated("Data_List_Types")("Constructor_Data_List_Types_Cons");
  const tupleSym = generated("Data_Tuple")("Constructor_Data_Tuple_Tuple");
  const tupleCtor = new Go.GoConstructor(
    "2339352186",
    tupleSym,
    [Go.TypeInt64.value, Go.TypeInt64.value],
    [new Go.GoVar("x"), new Go.GoInt(1)],
  );
  const consCtor = new Go.GoConstructor("1358893437", consSym, [Go.TypeValue.value], [tupleCtor, new Go.GoVar("back")]);
  const qRecTy = new Go.TypeRecord([new Tuple("back", Go.TypeValue.value), new Tuple("front", Go.TypeValue.value)]);
  const stateRecTy = new Go.TypeRecord([new Tuple("q", qRecTy), new Tuple("vis", Go.TypeValue.value)]);
  const sideEff = new Go.GoCall(new Go.GoVar("mutateSide"), [new Go.GoVar("x")]);

  // 1. Constructor inside GoRecordUpdateNative before an effectful sibling field
  const recUpdateBeforeEff = new Go.GoRecordDict(stateRecTy, [
    new Tuple(
      "q",
      new Go.GoRecordUpdateNative(qRecTy, new Go.GoRecordAccess(new Go.GoVar("st"), "q"), [
        new Tuple("back", consCtor),
      ]),
    ),
    new Tuple("vis", sideEff),
  ]);
  // 2. Effectful sibling field BEFORE a GoRecordUpdateNative: slab alloc must stay AFTER sideEff (inside the update's IIFE)
  const flippedRecTy = new Go.TypeRecord([new Tuple("a", Go.TypeValue.value), new Tuple("q", qRecTy)]);
  const recUpdateAfterEff = new Go.GoRecordDict(flippedRecTy, [
    new Tuple("a", sideEff),
    new Tuple(
      "q",
      new Go.GoRecordUpdateNative(qRecTy, new Go.GoRecordAccess(new Go.GoVar("st"), "q"), [
        new Tuple("back", consCtor),
      ]),
    ),
  ]);
  // 3. Negative order check: plain constructor AFTER an effectful sibling in GoStructValue must NOT hoist before sideEff
  const structAfterEff = new Go.GoStructValue("Pair", [Go.TypeValue.value, Go.TypeValue.value], [sideEff, consCtor]);

  const loop1 = new Go.GoFor("loop1", [new Go.GoMutate("res", recUpdateBeforeEff), new Go.GoContinue("loop1")]);
  const printed1 = printGoExpr(SlabLoops.optimize(loop1));
  assert.match(printed1, /var __slab_0 \[\]Constructor_Data_Tuple_Tuple/);
  assert.match(printed1, /var __slab_1 \[\]Constructor_Data_List_Types_Cons/);
  assert.ok(
    printed1.indexOf("__slab_ptr_1") < printed1.indexOf("mutateSide(x)"),
    "constructor before side effect hoists before record",
  );

  const loop2 = new Go.GoFor("loop2", [new Go.GoMutate("res", recUpdateAfterEff), new Go.GoContinue("loop2")]);
  const printed2 = printGoExpr(SlabLoops.optimize(loop2));
  assert.match(printed2, /var __slab_0 \[\]Constructor_Data_Tuple_Tuple/);
  assert.ok(
    printed2.indexOf("mutateSide(x)") < printed2.indexOf("__slab_ptr_0"),
    "record update after side effect keeps slab alloc strictly after side effect",
  );

  const loop3 = new Go.GoFor("loop3", [new Go.GoMutate("res", structAfterEff), new Go.GoContinue("loop3")]);
  const printed3 = printGoExpr(SlabLoops.optimize(loop3));
  assert.match(printed3, /__slab_0/, "constructor after effectful sibling uses in-place IIFE slab allocation");
  assert.ok(
    printed3.indexOf("mutateSide(x)") < printed3.indexOf("__slab_ptr_0"),
    "constructor after effectful sibling must evaluate strictly after side effect",
  );
});

test("LinearOrdMapLoops emits inline MemberFast, LookupFast, InsertSmallBitsFast, and InsertDenseFast and matches OrdMapLookupIntFast IIFEs", () => {
  const unitSym = generated("Data_Unit")("Get_Data_Unit_unit");
  const lookupIife = new Go.GoCall(
    new Go.GoFuncBlock(
      [new Tuple("_k", Go.TypeInt64.value), new Tuple("_m", Go.TypeValue.value)],
      [
        Go.rawGo("_v, _ok, _done := gopurs_runtime.OrdMapLookupIntFast(_k, _m)"),
        Go.rawGo("if !_done { _v, _ok = gopurs_runtime.OrdMapLookupInt(_k, _m) }"),
        new Go.GoReturn(
          new Go.GoStructValue(
            "Data.Maybe.Maybe",
            [Go.TypeValue.value, Go.TypeBool.value],
            [new Go.GoVar("_v"), new Go.GoVar("_ok")],
          ),
        ),
      ],
      new Go.TypeStructValue("Data.Maybe.Maybe", [Go.TypeValue.value, Go.TypeBool.value]),
    ),
    [new Go.GoInt(5), new Go.GoVar("m")],
  );
  const params = [new Tuple("vis", Go.TypeValue.value), new Tuple("m", Go.TypeValue.value)];
  const loop = new Go.GoFor("go0", [
    Go.rawGo("var vis gopurs_runtime.Value = vis_loop"),
    Go.rawGo("var m gopurs_runtime.Value = m_loop"),
    new Go.GoAssign(
      "seen",
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapMemberInt"), [
        new Go.GoInt(1),
        new Go.GoVar("vis"),
      ]),
    ),
    new Go.GoAssign("lu", lookupIife),
    new Go.GoMutate(
      "vis_loop",
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapInsertInt"), [
        new Go.GoInt(1),
        new Go.GoCall(new Go.GoRef(new SymbolReference(unitSym)), []),
        new Go.GoVar("vis"),
      ]),
    ),
    new Go.GoMutate(
      "m_loop",
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapInsertInt"), [
        new Go.GoInt(2),
        new Go.GoInt(42),
        new Go.GoVar("m"),
      ]),
    ),
    new Go.GoContinue("go0"),
  ]);
  const promoted = printGoExpr(LinearOrdMapLoops.optimize(params)(loop));
  assert.match(promoted, /__ordTx_vis\.MemberFast\(/, "linear Int Set member must use MemberFast inline fast path");
  assert.match(
    promoted,
    /__ordTx_vis\.InsertSmallBitsFast\(/,
    "linear unit-valued Int Set insert must use InsertSmallBitsFast",
  );
  assert.match(promoted, /__ordTx_m\.LookupFast\(/, "OrdMapLookupIntFast IIFE must promote to LookupFast");
  assert.match(promoted, /__ordTx_m\.InsertDenseFast\(/, "linear general Int Map insert must use InsertDenseFast");
});

test("LinearOrdMapLoops marks tracked branch-temp and assigned carriers as used when rewriting returns to Finish()", () => {
  const unitSym = generated("Data_Unit")("Get_Data_Unit_unit");
  const params = [new Tuple("m", Go.TypeInt64.value), new Tuple("acc", Go.TypeValue.value)];
  const loop = new Go.GoFor("go_loop", [
    Go.rawGo("var m int64 = m_loop"),
    Go.rawGo("var acc gopurs_runtime.Value = acc_loop"),
    Go.rawGo("var __t91 gopurs_runtime.Value"),
    new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("m"), new Go.GoInt(10)),
        [new Go.GoMutate("__t91", new Go.GoVar("acc")), Go.rawGo("goto end_branch_91")],
        [],
      ),
    ]),
    new Go.GoBlock([
      new Go.GoAssign(
        "nextAcc",
        new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapInsertInt"), [
          new Go.GoVar("m"),
          new Go.GoCall(new Go.GoRef(new SymbolReference(unitSym)), []),
          new Go.GoVar("acc"),
        ]),
      ),
      new Go.GoMutate("m_loop", new Go.GoBinOp("+", new Go.GoVar("m"), new Go.GoInt(1))),
      new Go.GoMutate("acc_loop", new Go.GoVar("nextAcc")),
      new Go.GoContinue("go_loop"),
    ]),
    Go.rawGo("end_branch_91:"),
    new Go.GoReturn(new Go.GoVar("__t91")),
  ]);
  const promoted = printGoExpr(LinearOrdMapLoops.optimize(params)(loop));
  assert.match(promoted, /OrdMapBeginInt\(acc_loop\)/, "loop must promote to OrdMapBeginInt transaction");
  assert.match(promoted, /__ordTx_acc\.Finish\(\)/, "exit return must rewrite to tx.Finish()");
  assert.match(
    promoted,
    /var __t91 gopurs_runtime\.Value\n_ = __t91/,
    "branch temp must be marked used after var decl",
  );
  assert.match(promoted, /_ = nextAcc/, "tracked assigned carrier must be marked used");
});
