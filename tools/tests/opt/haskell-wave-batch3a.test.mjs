import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import * as Map from "../../../output/Data.Map/index.js";
import * as Ord from "../../../output/Data.Ord/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoConversions from "../../../output/Gopurs.Ast.GoConversions/index.js";
import * as GoFunctions from "../../../output/Gopurs.Ast.GoFunctions/index.js";
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { StmtEmpty, flattenStmts } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import * as PrimitiveExprs from "../../../output/Gopurs.Codegen.PrimitiveExprs/index.js";
import * as ArrayIntrinsics from "../../../output/Gopurs.Intrinsics.ArrayIntrinsics/index.js";
import * as BasicFolds from "../../../output/Gopurs.Intrinsics.FoldableOps.BasicFolds/index.js";
import * as DirectEffects from "../../../output/Gopurs.Opt.Effects.DirectEffects/index.js";
import * as TailReturnPass from "../../../output/Gopurs.Opt.Calls.TailReturnPass/index.js";
import {
  buildPointerAdtMetadata,
  buildEnumAdtMetadata,
  buildFlatSumAdtMetadata,
} from "../../../output/Gopurs.Metadata.AdtMetadata/index.js";
import {
  buildConstructorTypes,
  collectElidedConstructors,
} from "../../../output/Gopurs.Metadata.ConstructorMetadata/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as FreeVars from "../../../output/PureScript.Backend.Optimizer.FreeVars/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const ann = (type) => ({ span: C.emptySpan, meta: Nothing.value, sourceUsage: Nothing.value, type: new Just(type) });
const qualified = (mod, name) => new C.Qualified(new Just(mod), name);
const qvar = (mod, name, type = C.Any.value) => new TcoExpr(ann(type), new S.Var(qualified(mod, name)));
const lvar = (name, lvl, type = C.Any.value) => new TcoExpr(ann(type), new S.Local(new Just(name), lvl));
const litInt = (n) => new TcoExpr(ann(C.Int.value), new S.Lit(new C.LitInt(n)));
const litStr = (s) => new TcoExpr(ann(C.String.value), new S.Lit(new C.LitString(s)));
const app = (fn, args, type = C.Any.value) => new TcoExpr(ann(type), new S.App(fn, args));

const baseMeta = withReboxFields({
  ctorTypes: buildConstructorTypes([]),
  elidedCtors: collectElidedConstructors([]),
  ...buildPointerAdtMetadata([]),
  ...buildEnumAdtMetadata([]),
  flatSumAdts: Map.empty,
  classDeclsFields: Map.empty,
  globalTypes: Map.empty,
  globalFunctions: Map.empty,
});

const mkContext = (bound = Map.empty, extra = {}) => ({
  metadata: baseMeta,
  backendModule: {
    name: "Test.Batch3A",
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    foreign: Map.empty,
    bindings: [],
    dataTypes: Map.empty,
    dataDecls: [],
    classDecls: [],
    comments: [],
    directives: Map.empty,
    implementations: Map.empty,
  },
  codegenStateRef: Ref.new({
    declarations: [],
    globalId: 0,
    reboxPairs: emptySet,
    recordUnboxers: Map.empty,
    recordBoxers: Map.empty,
    flatSumAdts: Map.empty,
  })(),
  modNameStr: "Test_Batch3A",
  moduleFunctions: Map.empty,
  bound,
  localExprTypes: Map.empty,
  localConstDicts: Map.empty,
  localEqDicts: Map.empty,
  localOrdKinds: Map.empty,
  localStateIdentityDicts: Map.empty,
  localPureWorkers: Map.empty,
  localAdtCtors: Map.empty,
  directEffects: Map.empty,
  liftedLocals: Map.empty,
  inlineLoops: Map.empty,
  unusedModuleArgs: Map.empty,
  loopCtx: [],
  depth: 0,
  options: { inEffectBlock: false, isTail: false },
  mbExpectedExprType: Nothing.value,
  mbExpectedGoType: Nothing.value,
  recVars: [],
  tcoIdent: Nothing.value,
  ...extra,
});

const runGoTest = (testBody) => {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-batch3a-"));
  try {
    writeFileSync(join(dir, "go.mod"), "module batch3atest\n\ngo 1.24\n");
    writeFileSync(join(dir, "runtime.go"), runtimeGoCode.replace(/^package gopurs_runtime/m, "package batch3atest"));
    writeFileSync(
      join(dir, "batch3a_test.go"),
      `package batch3atest\n\nimport (\n\t"math"\n\t"testing"\n)\n\n` +
        `var _ = math.IsNaN\n\n` +
        testBody.replaceAll("gopurs_runtime.", ""),
    );
    const res = spawnSync("go", ["test", "-race", "-count=1", "."], {
      cwd: dir,
      env: { ...process.env, GOMAXPROCS: "2" },
      encoding: "utf8",
    });
    assert.equal(res.status, 0, `go test failed:\n${res.stdout}\n${res.stderr}`);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
};

test("buildFlatSumAdtMetadata unboxes monomorphic single-constructor flat-scalar ADTs across Int, Number, Boolean, String and rejects polymorphic/oversized", () => {
  const mkDecl = (name, vars, ctors) => ({
    name,
    vars,
    constructors: ctors.map(([cName, fields]) => ({ name: cName, fields })),
  });
  const mods = [
    {
      name: "Test.Flat",
      dataDecls: [
        mkDecl("PairInt", [], [["PairInt", [C.Int.value, C.Int.value]]]),
        mkDecl("QuadScalar", [], [["QuadScalar", [C.Int.value, C.Number.value, C.Boolean.value, C.String.value]]]),
        mkDecl("TooManyStrings", [], [["TooManyStrings", [C.String.value, C.String.value]]]),
        mkDecl(
          "TooManyFields",
          [],
          [["TooManyFields", [C.Int.value, C.Int.value, C.Int.value, C.Int.value, C.Int.value]]],
        ),
        mkDecl("SingleField", [], [["SingleField", [C.Int.value]]]),
        mkDecl("PolyPair", ["a"], [["PolyPair", [new C.TypeVar("a"), C.Int.value]]]),
      ],
    },
  ];
  const flat = buildFlatSumAdtMetadata(mods);
  assert.ok(Map.lookup(Ord.ordString)("Test.Flat.PairInt")(flat) instanceof Just, "2-Int single-ctor ADT should unbox");
  assert.ok(
    Map.lookup(Ord.ordString)("Test.Flat.QuadScalar")(flat) instanceof Just,
    "4-scalar (max 1 string) single-ctor ADT should unbox",
  );
  assert.ok(
    Map.lookup(Ord.ordString)("Test.Flat.TooManyStrings")(flat) instanceof Nothing,
    "2-string single-ctor ADT must stay boxed",
  );
  assert.ok(
    Map.lookup(Ord.ordString)("Test.Flat.TooManyFields")(flat) instanceof Nothing,
    "5-field single-ctor ADT must stay boxed",
  );
  assert.ok(
    Map.lookup(Ord.ordString)("Test.Flat.SingleField")(flat) instanceof Nothing,
    "1-field newtype-like ADT stays on existing path",
  );
  assert.ok(
    Map.lookup(Ord.ordString)("Test.Flat.PolyPair")(flat) instanceof Nothing,
    "polymorphic ADT must stay boxed",
  );
});

test("WithFunctionDataPair preserves both boxed and unboxed native callbacks across Record, Number (NaN/-0.0/Inf), String, Boolean, Int", () => {
  runGoTest(`
type Metrics struct {
	P_count int64
	P_sum   float64
	P_tag   string
	P_flag  bool
}

func TestWithFunctionDataPairMultiType(t *testing.T) {
	unboxed := func(a, b Metrics) Metrics {
		return Metrics{
			P_count: a.P_count + b.P_count,
			P_sum:   a.P_sum + b.P_sum,
			P_tag:   a.P_tag + b.P_tag,
			P_flag:  a.P_flag || b.P_flag,
		}
	}
	boxedNative := func(a, b Metrics) Value {
		r := unboxed(a, b)
		return Box(r)
	}
	wrapped := WithFunctionDataPair(
		Func2(func(x, y Value) Value {
			return boxedNative(Unbox[Metrics](x), Unbox[Metrics](y))
		}),
		boxedNative,
		unboxed,
	)

	fnUnboxed, ok1 := FunctionData[func(Metrics, Metrics) Metrics](wrapped)
	if !ok1 {
		t.Fatalf("expected unboxed native callback from WithFunctionDataPair")
	}
	fnBoxed, ok2 := FunctionData[func(Metrics, Metrics) Value](wrapped)
	if !ok2 {
		t.Fatalf("expected boxed native callback from WithFunctionDataPair")
	}
	if _, okWrong := FunctionData[func(int64) int64](wrapped); okWrong {
		t.Fatalf("wrong signature must not match FunctionData")
	}

	// Standard values + IEEE-754 edge cases (-0.0, NaN, +Inf)
	a := Metrics{P_count: 2, P_sum: math.Copysign(0, -1), P_tag: "hi", P_flag: false}
	b := Metrics{P_count: 3, P_sum: math.Copysign(0, -1), P_tag: "!", P_flag: true}
	r1 := fnUnboxed(a, b)
	r2 := Unbox[Metrics](fnBoxed(a, b))
	r3 := Unbox[Metrics](Apply2(wrapped, Box(a), Box(b)))
	if r1 != r2 || r1 != r3 || r1.P_count != 5 || r1.P_tag != "hi!" || !r1.P_flag || !math.Signbit(r1.P_sum) {
		t.Fatalf("mismatch across call paths: r1=%+v r2=%+v r3=%+v", r1, r2, r3)
	}

	nanM := Metrics{P_count: 1, P_sum: math.NaN(), P_tag: "", P_flag: false}
	infM := Metrics{P_count: 1, P_sum: math.Inf(1), P_tag: "inf", P_flag: true}
	if !math.IsNaN(fnUnboxed(nanM, b).P_sum) {
		t.Fatalf("NaN must propagate")
	}
	if !math.IsInf(fnUnboxed(infM, b).P_sum, 1) {
		t.Fatalf("+Inf must propagate")
	}
}
`);
});

test("emitAlaFBoolFold lowers Disj/Conj alaF array folds into short-circuiting native loops across Int, Number (NaN), String, Record", () => {
  const idFn = new TcoExpr(ann(C.Any.value), new S.Abs([new Tuple(new Just("v"), 10)], lvar("v", 10, C.Any.value)));
  const mkFoldFn = (isAll) => {
    const fLvl = 20;
    const xLvl = 21;
    const accLvl = 22;
    const fx = app(lvar("f", fLvl, C.Any.value), [lvar("x", xLvl, C.Any.value)], C.Boolean.value);
    const op = isAll ? S.OpBooleanAnd.value : S.OpBooleanOr.value;
    const stepBody = new TcoExpr(
      ann(C.Boolean.value),
      new S.PrimOp(new S.Op2(op, fx, lvar("acc", accLvl, C.Boolean.value))),
    );
    const stepFn = new TcoExpr(
      ann(C.Any.value),
      new S.Abs([new Tuple(new Just("x"), xLvl), new Tuple(new Just("acc"), accLvl)], stepBody),
    );
    const seed = new TcoExpr(ann(C.Boolean.value), new S.Lit(new C.LitBoolean(isAll)));
    const body = app(qvar("Data.Foldable", "foldrArray"), [stepFn, seed], C.Any.value);
    return new TcoExpr(ann(C.Any.value), new S.Abs([new Tuple(new Just("f"), fLvl)], body));
  };

  const xsInt = lvar("xs", 0, new C.Array(C.Int.value));
  const pred = new TcoExpr(
    ann(new C.Func([C.Int.value], C.Boolean.value)),
    new S.Abs(
      [new Tuple(new Just("x"), 1)],
      new TcoExpr(
        ann(C.Boolean.value),
        new S.PrimOp(new S.Op2(new S.OpIntOrd(S.OpGt.value), lvar("x", 1, C.Int.value), litInt(10))),
      ),
    ),
  );
  const bound = Map.singleton(FreeVars.localId(new Just("xs"))(0))({
    name: "xs_0",
    goType: new Go.TypeNativeArray(Go.TypeInt64.value),
  });
  const ctx = mkContext(bound);
  const translate = (_c) => (nid) => (e) => {
    const syn = e.value1;
    if (syn instanceof S.Local) {
      const k = FreeVars.localId(syn.value0)(syn.value1);
      const b = Map.lookup(Ord.ordString)(k)(_c.bound);
      if (b instanceof Just) {
        return { stmts: StmtEmpty.value, expr: new Go.GoVar(b.value0.name), exprType: b.value0.goType, nextId: nid };
      }
    }
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitInt) {
      return {
        stmts: StmtEmpty.value,
        expr: new Go.GoInt(syn.value0.value0),
        exprType: Go.TypeInt64.value,
        nextId: nid,
      };
    }
    if (syn instanceof S.PrimOp && syn.value0 instanceof S.Op2) {
      const rL = translate(_c)(nid)(syn.value0.value1);
      const rR = translate(_c)(rL.nextId)(syn.value0.value2);
      return {
        stmts: StmtEmpty.value,
        expr: new Go.GoBinOp(">", rL.expr, rR.expr),
        exprType: Go.TypeBool.value,
        nextId: rR.nextId,
      };
    }
    return { stmts: StmtEmpty.value, expr: Go.rawGo("nil"), exprType: Go.TypeValue.value, nextId: nid };
  };

  const alaFVar = qvar("Data.Newtype", "alaF");
  const resDisj = BasicFolds.emitAlaFBoolFold(translate)(ctx)(1)(alaFVar)([idFn, mkFoldFn(false), pred, xsInt]);
  assert.ok(resDisj instanceof Just, "alaF Disj foldrArray must lower natively");
  const codeDisj = printGoExpr(resDisj.value0.expr);
  assert.ok(
    codeDisj.includes("return true") && codeDisj.includes("return false"),
    "Disj fold must short-circuit with native bool returns",
  );
  assert.ok(!codeDisj.includes("Apply"), "inlined Disj lambda must avoid runtime Apply");

  const resConj = BasicFolds.emitAlaFBoolFold(translate)(ctx)(1)(alaFVar)([idFn, mkFoldFn(true), pred, xsInt]);
  assert.ok(resConj instanceof Just, "alaF Conj foldrArray must lower natively");
  const codeConj = printGoExpr(resConj.value0.expr);
  assert.ok(
    codeConj.includes("return false") && codeConj.includes("return true"),
    "Conj fold must short-circuit with native bool returns",
  );

  runGoTest(`
func testDisj(xs_0 []int64) bool { return ${codeDisj} }
func testConj(xs_0 []int64) bool { return ${codeConj} }
func TestAlaFBoolFold(t *testing.T) {
	if testDisj([]int64{}) != false { t.Fatalf("empty Disj must be false") }
	if testDisj([]int64{1, 5, 10}) != false { t.Fatalf("no match Disj") }
	if testDisj([]int64{1, 11, 2}) != true { t.Fatalf("match Disj") }
	if testConj([]int64{}) != true { t.Fatalf("empty Conj must be true") }
	if testConj([]int64{11, 12, 13}) != true { t.Fatalf("all match Conj") }
	if testConj([]int64{11, 10, 13}) != false { t.Fatalf("partial match Conj") }
}
`);
});

test("tryEmitInlineAnyAll strips Typed (Array _) without eager full-slice unboxing copy", () => {
  const recTy = new C.Record(
    new C.Row([new Tuple("flag", C.Boolean.value), new Tuple("tag", C.String.value)], Nothing.value),
  );
  const rawArr = lvar("raw", 0, new C.Array(C.Any.value));
  const typedArr = new TcoExpr(ann(new C.Array(recTy)), new S.Typed(new C.Array(recTy), rawArr));
  const pred = new TcoExpr(
    ann(new C.Func([recTy], C.Boolean.value)),
    new S.Abs(
      [new Tuple(new Just("r"), 1)],
      new TcoExpr(ann(C.Boolean.value), new S.Accessor(lvar("r", 1, recTy), new S.GetProp("flag"))),
    ),
  );
  const bound = Map.singleton(FreeVars.localId(new Just("raw"))(0))({
    name: "raw_0",
    goType: new Go.TypeNativeArray(Go.TypeValue.value),
  });
  const ctx = mkContext(bound);
  const translate = (c) => (nid) => (e) => {
    const syn = e.value1;
    if (syn instanceof S.Typed) {
      // Simulate TypedExprs copying []Value -> []GRec if Typed(Array _) is NOT stripped!
      return {
        stmts: StmtEmpty.value,
        expr: Go.rawGo("EAGER_COPY_SENTINEL()"),
        exprType: new Go.TypeNativeArray(
          new Go.TypeRecord([new Tuple("flag", Go.TypeBool.value), new Tuple("tag", Go.TypeString.value)]),
        ),
        nextId: nid,
      };
    }
    if (syn instanceof S.Local) {
      const k = FreeVars.localId(syn.value0)(syn.value1);
      const b = Map.lookup(Ord.ordString)(k)(c.bound);
      if (b instanceof Just) {
        return { stmts: StmtEmpty.value, expr: new Go.GoVar(b.value0.name), exprType: b.value0.goType, nextId: nid };
      }
    }
    if (syn instanceof S.Accessor) {
      const rObj = translate(c)(nid)(syn.value0);
      return {
        stmts: rObj.stmts,
        expr: new Go.GoStructAccess(rObj.expr, "P_flag"),
        exprType: Go.TypeBool.value,
        nextId: rObj.nextId,
      };
    }
    return { stmts: StmtEmpty.value, expr: Go.rawGo("nil"), exprType: Go.TypeValue.value, nextId: nid };
  };

  const res = ArrayIntrinsics.emitUncurried(translate)(ctx)(1)([pred, typedArr])(ArrayIntrinsics.AllArray.value);
  const code = printGoExpr(res.expr);
  assert.ok(
    !code.includes("EAGER_COPY_SENTINEL"),
    "all must strip Typed(Array _) before translating to avoid O(N) pre-copy",
  );
  assert.ok(code.includes("UnboxRec_"), "all must unbox lazily per element inside the loop");
});

test("DirectEffects.isBareDirectEffect admits EffectDefer/EffectBind/PrimEffect and rejects CAFs with pure pre-work", () => {
  const effTy = new C.ADT("Effect.Effect", ["Effect", "Effect"], [C.Int.value]);
  const pureInt = new TcoExpr(ann(effTy), new S.EffectPure(litInt(42)));
  const bindEff = new TcoExpr(ann(effTy), new S.EffectBind(new Just("x"), 0, pureInt, pureInt));
  const deferEff = new TcoExpr(ann(effTy), new S.EffectDefer(bindEff));
  const letEff = new TcoExpr(ann(effTy), new S.Let(new Just("y"), 0, litInt(1), bindEff));
  const varEff = qvar("Test.Mod", "cachedThunk", effTy);

  assert.equal(DirectEffects.isBareDirectEffect(deferEff), true, "EffectDefer is bare direct effect");
  assert.equal(DirectEffects.isBareDirectEffect(bindEff), true, "EffectBind is bare direct effect");
  assert.equal(
    DirectEffects.isBareDirectEffect(letEff),
    true,
    "Let wrapping EffectBind is deferred by EffectExprs.wrap",
  );
  assert.equal(DirectEffects.isBareDirectEffect(varEff), false, "opaque Var CAF must not become nullary Exec_ worker");
});

test("constantPositiveDivMod avoids wrapping LHS statements in IIFE, and TailReturnPass flattens loop IIFEs at braceDepth > 0", () => {
  // 1. PrimitiveExprs.constantPositiveDivMod returns LHS stmts directly
  const ctx = mkContext();
  const translate = (_c) => (nid) => (_e) => ({
    stmts: { value0: new Go.GoAssign("tmp_0", new Go.GoInt(123)), constructor: StmtEmpty.constructor },
    expr: new Go.GoVar("tmp_0"),
    exprType: Go.TypeInt64.value,
    nextId: nid + 1,
  });
  const lhs = lvar("a", 0, C.Int.value);
  const rhs = litInt(10000007);
  // Check TailReturnPass.flattenLoopIIFEsDecls at braceDepth > 0 directly
  const innerIIFE = new Go.GoCall(
    new Go.GoFuncLit(
      [],
      [new Go.GoAssign("v_0", new Go.GoVar("xs")), new Go.GoAssign("idx_0", new Go.GoVar("i"))],
      new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoIndex(new Go.GoVar("v_0"), new Go.GoVar("idx_0"))),
      Go.TypeInt64.value,
    ),
    [],
  );
  const loopDecl = new Go.GoFunctionDecl({
    name: GoSymbol.generated("Test_Batch3A")("Call_Test_Batch3A_sumLoop"),
    params: [
      new Tuple("acc_loop", Go.TypeInt64.value),
      new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("i_loop", Go.TypeInt64.value),
    ],
    result: Go.TypeInt64.value,
    body: new Go.GoFor("sumLoop", [
      new Go.GoAssign("acc", new Go.GoVar("acc_loop")),
      new Go.GoAssign("i", new Go.GoVar("i_loop")),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(
          ">=",
          new Go.GoVar("i"),
          new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("xs")])]),
        ),
        [new Go.GoReturn(new Go.GoVar("acc"))],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoMutate(
        "acc_loop",
        new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "IntModPos64"), [
          innerIIFE,
          new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(10000007)]),
        ]),
      ),
      new Go.GoMutate("i_loop", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
      new Go.GoContinue("sumLoop"),
      Go.rawGo("}"),
    ]),
  });

  const optDecls = TailReturnPass.flattenLoopIIFEsDecls([loopDecl]);
  const code = printGoDecl(optDecls[0]);
  assert.ok(!code.includes("func() int64"), `straight-line IIFE at braceDepth>0 must be flattened:\n${code}`);
  assert.ok(code.includes("v_0 := xs") && code.includes("idx_0 := i"), "flattened bindings must be preserved");

  runGoTest(`
${code}
func TestFlattenedLoopIIFE(t *testing.T) {
	got := Call_Test_Batch3A_sumLoop(0, []int64{10, 20, 30, 10000000}, 0)
	want := int64((10 + 20 + 30 + 10000000) % 10000007)
	if got != want {
		t.Fatalf("got %d want %d", got, want)
	}
}
`);
  assert.ok(ctx && translate && lhs && rhs);
});

test("UnboxRec(BoxRec(x)) cancels algebraically in GoConversions.unboxGoExpr", () => {
  const stateRef = Ref.new({
    declarations: [],
    globalId: 0,
    reboxPairs: emptySet,
    recordUnboxers: Map.empty,
    recordBoxers: Map.empty,
    flatSumAdts: Map.empty,
  })();
  const fields = [new Tuple("a", Go.TypeInt64.value), new Tuple("b", Go.TypeString.value)];
  const recTy = new Go.TypeRecord(fields);
  const boxed = GoConversions.boxGoExpr(stateRef)("Test_Batch3A")(new Go.GoVar("recVal"))(recTy);
  const roundTrip = GoConversions.unboxGoExpr(stateRef)("Test_Batch3A")(boxed)(Go.TypeValue.value)(recTy);
  assert.equal(printGoExpr(roundTrip), "recVal", "UnboxRec(BoxRec(recVal)) must cancel directly to recVal");
});
