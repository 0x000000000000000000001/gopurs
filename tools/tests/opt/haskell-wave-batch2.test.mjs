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
import * as GoSymbol from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { StmtEmpty, flattenStmts } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import * as PrimitiveExprs from "../../../output/Gopurs.Codegen.PrimitiveExprs/index.js";
import * as ArrayIntrinsics from "../../../output/Gopurs.Intrinsics.ArrayIntrinsics/index.js";
import * as StringOps from "../../../output/Gopurs.Intrinsics.StringOps/index.js";
import * as TailReturnPass from "../../../output/Gopurs.Opt.Calls.TailReturnPass/index.js";
import * as AsciiVersion from "../../../output/Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion/index.js";
import * as CharCodeLoops from "../../../output/Gopurs.Opt.Loops.CharCodeLoops/index.js";
import { buildPointerAdtMetadata, buildEnumAdtMetadata } from "../../../output/Gopurs.Metadata.AdtMetadata/index.js";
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
  classDeclsFields: Map.empty,
  globalTypes: Map.singleton("Data.String.CodeUnits.length")(new C.Func([C.String.value], C.Int.value)),
  globalFunctions: Map.empty,
});

const mkContext = (bound = Map.empty) => ({
  metadata: baseMeta,
  backendModule: {
    name: "Test.Batch2",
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
  modNameStr: "Test_Batch2",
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
});

const runGoTest = (testBody) => {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-batch2-"));
  try {
    writeFileSync(join(dir, "go.mod"), "module batch2test\n\ngo 1.24\n");
    writeFileSync(join(dir, "runtime.go"), runtimeGoCode.replace(/^package gopurs_runtime/m, "package batch2test"));
    writeFileSync(
      join(dir, "batch2_test.go"),
      `package batch2test\n\nimport (\n\t"math"\n\t"strings"\n\t"testing"\n)\n\n` +
        `var _ = math.IsNaN\nvar _ = strings.Repeat\n\n` +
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

test("stringPrefixSuffixComparison lowers dynamic and constant prefix/suffix checks and rejects impure repeats", () => {
  const bound = Map.insert("s_0")({ name: "s_0", goType: Go.TypeString.value })(
    Map.singleton("pfx_1")({ name: "pfx_1", goType: Go.TypeString.value }),
  );
  const ctx = mkContext(bound);
  const translate = (_ctx) => (nextId) => (expr) => {
    const syn = expr.value1;
    if (syn instanceof S.Local) {
      const name = syn.value0.value0 + "_" + syn.value1;
      return { stmts: StmtEmpty.value, expr: new Go.GoVar(name), exprType: Go.TypeString.value, nextId };
    }
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitString) {
      return {
        stmts: StmtEmpty.value,
        expr: new Go.GoString(syn.value0.value0),
        exprType: Go.TypeString.value,
        nextId,
      };
    }
    throw new Error("unexpected expr in mini translator");
  };

  const cuTake = qvar("Data.String.CodeUnits", "take");
  const cuDrop = qvar("Data.String.CodeUnits", "drop");
  const cuLen = qvar("Data.String.CodeUnits", "length", new C.Func([C.String.value], C.Int.value));
  const sLocal = lvar("s", 0, C.String.value);
  const pLocal = lvar("pfx", 1, C.String.value);

  // 1. Dynamic prefix: CU.take (CU.length pfx) s == pfx
  const dynPfx = PrimitiveExprs.stringPrefixSuffixComparison(translate)(ctx)(0)(new S.OpStringOrd(S.OpEq.value))(
    app(cuTake, [app(cuLen, [pLocal], C.Int.value), sLocal], C.String.value),
  )(pLocal);
  assert.ok(dynPfx instanceof Just, "dynamic prefix should lower");
  assert.equal(printGoExpr(dynPfx.value0.expr), "gopurs_runtime.StringHasPrefixCU(s_0, pfx_1)");

  // 2. Constant-folded prefix with !=: CU.take 4 s /= "FROM"
  const constPfx = PrimitiveExprs.stringPrefixSuffixComparison(translate)(ctx)(0)(new S.OpStringOrd(S.OpNotEq.value))(
    app(cuTake, [litInt(4), sLocal], C.String.value),
  )(litStr("FROM"));
  assert.ok(constPfx instanceof Just, "constant prefix != should lower");
  assert.equal(printGoExpr(constPfx.value0.expr), '!(gopurs_runtime.StringHasPrefixCU(s_0, "FROM"))');

  // 3. Mismatched constant length must NOT lower
  const badLen = PrimitiveExprs.stringPrefixSuffixComparison(translate)(ctx)(0)(new S.OpStringOrd(S.OpEq.value))(
    app(cuTake, [litInt(3), sLocal], C.String.value),
  )(litStr("FROM"));
  assert.ok(badLen instanceof Nothing, "mismatched take length must reject");

  // 4. Dynamic suffix: CU.drop (CU.length s - CU.length pfx) s == pfx
  const subLen = new TcoExpr(
    ann(C.Int.value),
    new S.PrimOp(
      new S.Op2(
        new S.OpIntNum(S.OpSubtract.value),
        app(cuLen, [sLocal], C.Int.value),
        app(cuLen, [pLocal], C.Int.value),
      ),
    ),
  );
  const dynSfx = PrimitiveExprs.stringPrefixSuffixComparison(translate)(ctx)(0)(new S.OpStringOrd(S.OpEq.value))(
    app(cuDrop, [subLen, sLocal], C.String.value),
  )(pLocal);
  assert.ok(dynSfx instanceof Just, "dynamic suffix should lower");
  assert.equal(printGoExpr(dynSfx.value0.expr), "gopurs_runtime.StringHasSuffixCU(s_0, pfx_1)");

  // 5. Impure repeated pattern (e.g. Var call) must NOT lower
  const impure = app(qvar("Acme", "getPfx"), [sLocal], C.String.value);
  const rejImpure = PrimitiveExprs.stringPrefixSuffixComparison(translate)(ctx)(0)(new S.OpStringOrd(S.OpEq.value))(
    app(cuTake, [app(cuLen, [impure], C.Int.value), sLocal], C.String.value),
  )(impure);
  assert.ok(rejImpure instanceof Nothing, "impure repeated pattern must reject");
});

test("StringOps.emitDrop/emitTakeCU check StringIsCachedASCII and cap inline scan at 64", () => {
  const ctx = mkContext();
  const translate = (_ctx) => (nextId) => (expr) => {
    const syn = expr.value1;
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitInt) {
      return { stmts: StmtEmpty.value, expr: new Go.GoInt(syn.value0.value0), exprType: Go.TypeInt64.value, nextId };
    }
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitString) {
      return {
        stmts: StmtEmpty.value,
        expr: new Go.GoString(syn.value0.value0),
        exprType: Go.TypeString.value,
        nextId,
      };
    }
    throw new Error("unexpected expr");
  };
  const dropRes = StringOps.emit(translate)(ctx)(0)(litStr(""))(qvar("Data.String.CodeUnits", "drop"))([
    litInt(100),
    litStr("hello"),
  ]);
  const takeRes = StringOps.emit(translate)(ctx)(0)(litStr(""))(qvar("Data.String.CodeUnits", "take"))([
    litInt(100),
    litStr("hello"),
  ]);
  assert.ok(dropRes instanceof Just && takeRes instanceof Just);
  const dropGo = printGoExpr(dropRes.value0.expr);
  const takeGo = printGoExpr(takeRes.value0.expr);
  assert.ok(dropGo.includes("StringIsCachedASCII(_s)"), "drop must check cached ASCII");
  assert.ok(dropGo.includes("_n <= 64"), "drop inline loop must cap at 64");
  assert.ok(takeGo.includes("StringIsCachedASCII(_s)"), "take must check cached ASCII");
  assert.ok(takeGo.includes("_n <= 64"), "take inline loop must cap at 64");
});

test("TailReturnPass.optimizeSelfTailDecls lowers self-tail calls safely across multi-types and preserves closure captures", () => {
  const selfSym = GoSymbol.generated("Test_Batch2")("Call_Test_countdownRec");
  const recTy = new Go.TypeRecord([
    new Tuple("pos", Go.TypeInt64.value),
    new Tuple("acc", Go.TypeFloat64.value),
    new Tuple("tag", Go.TypeString.value),
    new Tuple("flag", Go.TypeBool.value),
  ]);
  const decl = new Go.GoFunctionDecl({
    name: selfSym,
    params: [new Tuple("st", recTy)],
    result: recTy,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp("<=", new Go.GoSelector(new Go.GoVar("st"), "P_pos"), new Go.GoInt(0)),
        [new Go.GoReturn(new Go.GoVar("st"))],
        [],
      ),
      new Go.GoReturn(
        new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(selfSym)), [
          new Go.GoCall(
            new Go.GoFuncBlock(
              [],
              [
                new Go.GoAssign("next", new Go.GoVar("st")),
                new Go.GoMutate(
                  "next.P_pos",
                  new Go.GoBinOp("-", new Go.GoSelector(new Go.GoVar("st"), "P_pos"), new Go.GoInt(1)),
                ),
                new Go.GoMutate(
                  "next.P_acc",
                  new Go.GoBinOp("+", new Go.GoSelector(new Go.GoVar("st"), "P_acc"), Go.rawGo("0.5")),
                ),
                new Go.GoMutate("next.P_flag", new Go.GoPrefixOp("!", new Go.GoSelector(new Go.GoVar("st"), "P_flag"))),
                new Go.GoReturn(new Go.GoVar("next")),
              ],
              recTy,
            ),
            [],
          ),
        ]),
      ),
    ]),
  });

  // Closure capture test: each iteration's closure must capture that iteration's `n`, not the mutated `n_loop`
  const capSym = GoSymbol.generated("Test_Batch2")("Call_Test_captureLoop");
  const capDecl = new Go.GoFunctionDecl({
    name: capSym,
    params: [
      new Tuple("n", Go.TypeInt64.value),
      new Tuple("fns", new Go.TypeNativeArray(new Go.TypeFunc([], Go.TypeInt64.value))),
    ],
    result: new Go.TypeNativeArray(new Go.TypeFunc([], Go.TypeInt64.value)),
    body: new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)),
        [new Go.GoReturn(new Go.GoVar("fns"))],
        [],
      ),
      new Go.GoAssign("f", new Go.GoFuncLit([], [], new Go.GoVar("n"), Go.TypeInt64.value)),
      new Go.GoReturn(
        new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(capSym)), [
          new Go.GoBinOp("-", new Go.GoVar("n"), new Go.GoInt(1)),
          new Go.GoCall(new Go.GoVar("append"), [new Go.GoVar("fns"), new Go.GoVar("f")]),
        ]),
      ),
    ]),
  });

  // Defer rejection test
  const deferSym = GoSymbol.generated("Test_Batch2")("Call_Test_withDefer");
  const deferDecl = new Go.GoFunctionDecl({
    name: deferSym,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      Go.rawGo("defer func(){}()"),
      new Go.GoIfElse(new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)), [new Go.GoReturn(new Go.GoInt(0))], []),
      new Go.GoReturn(
        new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(deferSym)), [
          new Go.GoBinOp("-", new Go.GoVar("n"), new Go.GoInt(1)),
        ]),
      ),
    ]),
  });

  const out = TailReturnPass.optimizeSelfTailDecls([decl, capDecl, deferDecl]);
  const code0 = printGoDecl(out[0]);
  const code1 = printGoDecl(out[1]);
  const code2 = printGoDecl(out[2]);
  assert.ok(
    code0.includes("__self_tco_0:") && code0.includes("continue __self_tco_0"),
    "self-tail record fn must lower to GoFor",
  );
  assert.ok(
    code1.includes("continue __self_tco_0") && code1.includes("n := n_loop"),
    "closure capture fn must rebind per-iteration n",
  );
  assert.ok(!code2.includes("__self_tco_0"), "function with defer must NOT be converted to loop");

  runGoTest(`
${code0}
${code1}

func TestSelfTailExec(t *testing.T) {
	// Deep tail recursion (200k steps) with Record (Int, Number incl. -0.0/NaN/Inf, String, Bool)
	r := Call_Test_countdownRec(struct{ P_pos int64; P_acc float64; P_tag string; P_flag bool }{200000, math.Copysign(0, -1), "ok", false})
	if r.P_pos != 0 || r.P_acc != 100000.0 || r.P_tag != "ok" || r.P_flag != false {
		t.Fatalf("unexpected record result: %+v", r)
	}
	rNaN := Call_Test_countdownRec(struct{ P_pos int64; P_acc float64; P_tag string; P_flag bool }{3, math.NaN(), "nan", true})
	if !math.IsNaN(rNaN.P_acc) || rNaN.P_flag != false {
		t.Fatalf("NaN/Bool mismatch: %+v", rNaN)
	}
	rInf := Call_Test_countdownRec(struct{ P_pos int64; P_acc float64; P_tag string; P_flag bool }{2, math.Inf(1), "inf", false})
	if !math.IsInf(rInf.P_acc, 1) {
		t.Fatalf("+Inf mismatch: %+v", rInf)
	}
	// Closure capture soundness: fns[i]() must return 5-i, NOT 0!
	fns := Call_Test_captureLoop(5, nil)
	for i, fn := range fns {
		want := int64(5 - i)
		if got := fn(); got != want {
			t.Fatalf("closure %d returned %d, want %d", i, got, want)
		}
	}
}
`);
});

test("AsciiVersion.hoistLoopInvariantBoxing lazily hoists invariant BoxRec/BoxTypedSlice and rejects mutated vars", () => {
  const boxRecSym = GoSymbol.generated("Test_Batch2")("BoxRec_Test_1");
  const fnSym = GoSymbol.generated("Test_Batch2")("Call_Test_licm");
  const mutSym = GoSymbol.generated("Test_Batch2")("Call_Test_licmMut");

  const decl = new Go.GoFunctionDecl({
    name: fnSym,
    params: [new Tuple("n", Go.TypeInt64.value), new Tuple("rec", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("acc", Go.rawGo("int64(0)")),
      new Go.GoForRange("i := int64(0); i < n; i++", [
        new Go.GoAssign(
          "v",
          new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(boxRecSym)), [new Go.GoVar("rec")]),
        ),
        new Go.GoMutate(
          "acc",
          new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoSelector(new Go.GoVar("v"), "IntVal")),
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  });

  // Mutated variable inside loop must NOT be hoisted!
  const mutDecl = new Go.GoFunctionDecl({
    name: mutSym,
    params: [new Tuple("n", Go.TypeInt64.value), new Tuple("rec", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("acc", Go.rawGo("int64(0)")),
      new Go.GoForRange("i := int64(0); i < n; i++", [
        new Go.GoMutate("rec", new Go.GoBinOp("+", new Go.GoVar("rec"), new Go.GoInt(1))),
        new Go.GoAssign(
          "v",
          new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(boxRecSym)), [new Go.GoVar("rec")]),
        ),
        new Go.GoMutate(
          "acc",
          new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoSelector(new Go.GoVar("v"), "IntVal")),
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  });

  const out = AsciiVersion.versionAsciiLoops([decl, mutDecl]);
  const code0 = printGoDecl(out[0]);
  const code1 = printGoDecl(out[1]);
  assert.ok(
    code0.includes("__licm_box_0") && code0.includes("__licm_box_ok_0"),
    "invariant BoxRec should hoist lazily",
  );
  assert.ok(!code1.includes("__licm_box_"), "mutated BoxRec arg must NOT hoist");

  runGoTest(`
var boxCalls int
func BoxRec_Test_1(x int64) Value {
	boxCalls++
	return Int(x * 2)
}
${code0}
${code1}

func TestLicmBoxingExec(t *testing.T) {
	// 0-trip loop: lazy hoist must NOT call BoxRec at all!
	boxCalls = 0
	if got := Call_Test_licm(0, 7); got != 0 || boxCalls != 0 {
		t.Fatalf("0-trip loop: got=%d boxCalls=%d", got, boxCalls)
	}
	// 100-trip loop: BoxRec called exactly ONCE!
	boxCalls = 0
	if got := Call_Test_licm(100, 7); got != 1400 || boxCalls != 1 {
		t.Fatalf("100-trip loop: got=%d boxCalls=%d", got, boxCalls)
	}
	// Mutated var: BoxRec called every iteration!
	boxCalls = 0
	if got := Call_Test_licmMut(5, 0); got != 30 || boxCalls != 5 {
		t.Fatalf("mutated loop: got=%d boxCalls=%d", got, boxCalls)
	}
}
`);
});

test("CharCodeLoops scalarizes non-escaping ToCharArray with ASCII fast path and rejects escaping slices", () => {
  const toCharSym = GoSymbol.foreignSymbol("Data_String_CodeUnits")("Data_String_CodeUnits_ToCharArray");
  const trimSym = GoSymbol.generated("Test_Batch2")("Call_Test_trimRight");
  const escSym = GoSymbol.generated("Test_Batch2")("Call_Test_escapeSlice");

  const trimDecl = new Go.GoFunctionDecl({
    name: trimSym,
    params: [new Tuple("s", Go.TypeString.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("cs", new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(toCharSym)), [new Go.GoVar("s")])),
      new Go.GoMutate("var cs_loop []string", new Go.GoVar("cs")),
      new Go.GoMutate(
        "var i_loop int64",
        new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("cs")])]),
      ),
      new Go.GoFor("trimLbl", [
        Go.rawGo("var cs_it []string = cs_loop"),
        Go.rawGo("var i_it int64 = i_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp("<=", new Go.GoVar("i_it"), new Go.GoInt(0)),
          [new Go.GoReturn(new Go.GoInt(0))],
          [],
        ),
        new Go.GoAssign("arr", new Go.GoVar("cs_it")),
        new Go.GoAssign("idx", new Go.GoBinOp("-", new Go.GoVar("i_it"), new Go.GoInt(1))),
        new Go.GoAssign("ch", new Go.GoIndex(Go.rawGo("(arr)"), new Go.GoVar("idx"))),
        new Go.GoIfElse(
          new Go.GoBinOp("==", new Go.GoVar("ch"), new Go.GoString(" ")),
          [
            new Go.GoMutate("cs_loop", new Go.GoVar("cs_it")),
            new Go.GoMutate("i_loop", new Go.GoVar("idx")),
            new Go.GoContinue("trimLbl"),
          ],
          [new Go.GoReturn(new Go.GoVar("i_it"))],
        ),
      ]),
    ]),
  });

  // Escaping slice returned directly must NOT be scalarized
  const escDecl = new Go.GoFunctionDecl({
    name: escSym,
    params: [new Tuple("s", Go.TypeString.value)],
    result: new Go.TypeNativeArray(Go.TypeString.value),
    body: new Go.GoBlock([
      new Go.GoAssign("cs", new Go.GoCall(new Go.GoRef(new GoSymbol.SymbolReference(toCharSym)), [new Go.GoVar("s")])),
      new Go.GoReturn(new Go.GoVar("cs")),
    ]),
  });

  const out = CharCodeLoops.optimizeDecls("Test_Batch2")([trimDecl, escDecl]);
  const codeTrim = printGoDecl(out[0]);
  const codeEsc = printGoDecl(out[1]);
  assert.ok(codeTrim.includes("StringIsASCIIFast(__tca_s_0)"), "non-escaping ToCharArray must get ASCII fast path");
  assert.ok(codeTrim.includes("__tca_s_0[idx:idx+1]"), "ASCII fast path must index string directly");
  assert.ok(!codeEsc.includes("__tca_s_"), "escaping ToCharArray must NOT be scalarized");

  runGoTest(`
var toCharCalls int
func Data_String_CodeUnits_ToCharArray(s string) []string {
	toCharCalls++
	var out []string
	for i := 0; i < len(s); {
		if s[i] < 0x80 {
			out = append(out, s[i:i+1])
			i++
			continue
		}
		c1, c2, sz, has2 := DecodeCodeUnit(s[i:])
		out = append(out, c1)
		if has2 {
			out = append(out, c2)
		}
		i += sz
	}
	return out
}
${codeTrim}

func TestToCharArrayScalarizeExec(t *testing.T) {
	// ASCII input: zero ToCharArray calls!
	toCharCalls = 0
	if got := Call_Test_trimRight("hello   "); got != 5 || toCharCalls != 0 {
		t.Fatalf("ASCII trimRight: got=%d toCharCalls=%d", got, toCharCalls)
	}
	if got := Call_Test_trimRight("   "); got != 0 || toCharCalls != 0 {
		t.Fatalf("ASCII all-spaces: got=%d toCharCalls=%d", got, toCharCalls)
	}
	// Non-ASCII input (BMP + emoji = 2 UTF-16 units): exact code-unit length via fallback
	toCharCalls = 0
	if got := Call_Test_trimRight("hé😀  "); got != 4 || toCharCalls != 1 {
		t.Fatalf("Unicode trimRight: got=%d toCharCalls=%d", got, toCharCalls)
	}
}
`);
});

test("ArrayIntrinsics recognizes Data.Array.any/all/anyImpl/allImpl including toCharArray fusion", () => {
  assert.ok(
    ArrayIntrinsics.recognize(ArrayIntrinsics.Curried.value)("Test_Batch2")(
      new Just({ mbMod: new Just("Data.Array"), name: "any" }),
    )(2) instanceof Just,
  );
  assert.ok(
    ArrayIntrinsics.recognize(ArrayIntrinsics.Uncurried.value)("Data_Array")(
      new Just({ mbMod: Nothing.value, name: "allImpl" }),
    )(2) instanceof Just,
  );

  // Verify toCharArray fusion emits DecodeCodeUnit loop without calling Data_String_CodeUnits_ToCharArray
  const ctx = mkContext(
    Map.singleton(FreeVars.localId(new Just("s"))(0))({ name: "s_0", goType: Go.TypeString.value }),
  );
  const translate = (_ctx) => (nextId) => (expr) => {
    const syn = expr.value1;
    if (syn instanceof S.Local) {
      const key = FreeVars.localId(syn.value0)(syn.value1);
      const boundEntry = Map.lookup(Ord.ordString)(key)(_ctx.bound);
      const name = boundEntry instanceof Just ? boundEntry.value0.name : key;
      return { stmts: StmtEmpty.value, expr: new Go.GoVar(name), exprType: Go.TypeString.value, nextId };
    }
    if (syn instanceof S.PrimOp && syn.value0 instanceof S.Op2) {
      const l = translate(_ctx)(nextId)(syn.value0.value1);
      const r = translate(_ctx)(l.nextId)(syn.value0.value2);
      return {
        stmts: StmtEmpty.value,
        expr: new Go.GoBinOp("==", l.expr, r.expr),
        exprType: Go.TypeBool.value,
        nextId: r.nextId,
      };
    }
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitString) {
      return {
        stmts: StmtEmpty.value,
        expr: new Go.GoString(syn.value0.value0),
        exprType: Go.TypeString.value,
        nextId,
      };
    }
    throw new Error("unexpected expr");
  };
  const predLam = new TcoExpr(
    ann(new C.Func([C.Char.value], C.Boolean.value)),
    new S.Abs(
      [new Tuple(new Just("c"), 1)],
      new TcoExpr(
        ann(C.Boolean.value),
        new S.PrimOp(new S.Op2(new S.OpCharOrd(S.OpEq.value), lvar("c", 1, C.Char.value), litStr("a"))),
      ),
    ),
  );
  const toCharCall = app(
    qvar("Data.String.CodeUnits", "toCharArray"),
    [lvar("s", 0, C.String.value)],
    new C.Array(C.Char.value),
  );
  const anyRes = ArrayIntrinsics.emitUncurried(translate)(ctx)(0)([predLam, toCharCall])(
    ArrayIntrinsics.AnyArray.value,
  );
  const allRes = ArrayIntrinsics.emitUncurried(translate)(ctx)(0)([predLam, toCharCall])(
    ArrayIntrinsics.AllArray.value,
  );
  const anyGo = printGoExpr(anyRes.expr);
  const allGo = printGoExpr(allRes.expr);
  assert.ok(
    !anyGo.includes("ToCharArray") && anyGo.includes("DecodeCodeUnit"),
    "any(toCharArray) must fuse to code-unit loop",
  );
  assert.ok(
    !allGo.includes("ToCharArray") && allGo.includes("DecodeCodeUnit"),
    "all(toCharArray) must fuse to code-unit loop",
  );

  runGoTest(`
func anyIsA(s_0 string) bool { return ${anyGo} }
func allIsA(s_0 string) bool { return ${allGo} }

func TestAnyAllToCharArrayExec(t *testing.T) {
	if anyIsA("") || !allIsA("") {
		t.Fatalf("empty string semantics failed")
	}
	if !anyIsA("xyz😀a") || anyIsA("xyz😀b") {
		t.Fatalf("anyIsA Unicode failed")
	}
	if !allIsA("aaa") || allIsA("aa😀") || allIsA("aab") {
		t.Fatalf("allIsA failed")
	}
}
`);
});
