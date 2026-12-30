import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { empty as emptyMap } from "../../../output/Data.Map/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import { applyBoxed } from "../../../output/Gopurs.Codegen.CallArguments/index.js";
import { executeIfOpaque } from "../../../output/Gopurs.Codegen.ExprAnalysis/index.js";
import { StmtEmpty, StmtLeaf, flattenStmts } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { emit } from "../../../output/Gopurs.Opt.Effects.ImmediateEffectBranches/index.js";
import { translateLet } from "../../../output/Gopurs.Opt.Effects.ImmediateEffectCombinators/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";

const e = (s) => new TcoExpr(null, s);
const qvar = (mod, name) => e(new S.Var(new C.Qualified(new Just(mod), name)));
const app = (fn, args) => e(new S.App(fn, args));
const str = (s) => e(new S.Lit(new C.LitString(s)));
const num = (n) => e(new S.Lit(new C.LitInt(n)));
const boolLit = (b) => e(new S.Lit(new C.LitBoolean(b)));
const pureInt = (n) => e(new S.EffectPure(num(n)));
const pushEff = (k) => e(new S.UncurriedEffectApp(str(`push:${k}`), []));
const defer = (inner) => e(new S.EffectDefer(inner));
const local = (name, lvl) => e(new S.Local(new Just(name), lvl));

const dictFunctorST = qvar("Control.Monad.ST.Internal", "functorST");
const dictFunctorEff = qvar("Effect", "functorEffect");
const dictApplyEff = qvar("Effect", "applyEffect");
const dictApplicativeEff = qvar("Effect", "applicativeEffect");
const dictForeign = qvar("Data.Maybe", "functorMaybe");

const context = () => ({
  modNameStr: "CombinatorTest",
  metadata: { globalFunctions: emptyMap, ffiFunctions: emptyMap },
  depth: 0,
  bound: emptyMap,
  directEffects: emptyMap,
  tcoIdent: Nothing.value,
  loopCtx: [],
  options: { isTail: false, inEffectBlock: true },
  mbExpectedExprType: Nothing.value,
  mbExpectedGoType: Nothing.value,
  codegenStateRef: { value: { declarations: [], globalId: 0, reboxPairs: emptySet } },
});

const translate = (ctx) => (id) => (expression) => {
  const node = expression.value1;
  if (node instanceof S.EffectPure) {
    assert.equal(ctx.options.inEffectBlock, true);
    const n = node.value0.value1.value0.value0;
    return {
      stmts: new StmtLeaf(Go.rawGo(`trace = append(trace, "pure:${n}")`)),
      expr: Go.rawGo(`int64(${n})`),
      exprType: Go.TypeInt64.value,
      nextId: id + 1,
    };
  }
  if (node instanceof S.UncurriedEffectApp) {
    assert.equal(ctx.options.inEffectBlock, true);
    const label = node.value0.value1.value0.value0;
    const k = label.slice(5);
    return {
      stmts: new StmtLeaf(Go.rawGo(`trace = append(trace, "push:${k}")`)),
      expr: Go.rawGo(`int64(1)`),
      exprType: Go.TypeInt64.value,
      nextId: id + 1,
    };
  }
  if (node instanceof S.Lit && node.value0 instanceof C.LitBoolean) {
    return {
      stmts: StmtEmpty.value,
      expr: Go.rawGo(node.value0.value0 ? "true" : "false"),
      exprType: Go.TypeBool.value,
      nextId: id + 1,
    };
  }
  if (node instanceof S.Lit && node.value0 instanceof C.LitInt) {
    const n = node.value0.value0;
    return {
      stmts: StmtEmpty.value,
      expr: Go.rawGo(`int64(${n})`),
      exprType: Go.TypeInt64.value,
      nextId: id + 1,
    };
  }
  if (node instanceof S.Lit && node.value0 instanceof C.LitString) {
    const label = node.value0.value0;
    if (label.startsWith("cond:")) {
      const k = label.slice(5);
      return {
        stmts: StmtEmpty.value,
        expr: Go.rawGo(`cond("${k}")`),
        exprType: Go.TypeBool.value,
        nextId: id + 1,
      };
    }
    if (label.startsWith("fn:")) {
      const k = label.slice(3);
      return {
        stmts: new StmtLeaf(Go.rawGo(`trace = append(trace, "evalfn:${k}")`)),
        expr: Go.rawGo(
          `gopurs_runtime.Func(func(v gopurs_runtime.Value) gopurs_runtime.Value { trace = append(trace, "callfn:${k}"); return gopurs_runtime.Int(v.IntVal + 100) })`,
        ),
        exprType: Go.TypeValue.value,
        nextId: id + 1,
      };
    }
    if (label.startsWith("val:")) {
      const k = label.slice(4);
      return {
        stmts: new StmtLeaf(Go.rawGo(`trace = append(trace, "evalval:${k}")`)),
        expr: Go.rawGo(`gopurs_runtime.Str("${k}")`),
        exprType: Go.TypeValue.value,
        nextId: id + 1,
      };
    }
    return {
      stmts: StmtEmpty.value,
      expr: Go.rawGo(`mkAction("${label}")`),
      exprType: Go.TypeValue.value,
      nextId: id + 1,
    };
  }
  if (node instanceof S.Let) {
    assert.equal(ctx.options.inEffectBlock, false, "non-repeatable/non-inert Let effect must translate as a thunk");
    const label = node.value2.value1.value0.value0;
    return {
      stmts: new StmtLeaf(Go.rawGo(`trace = append(trace, "let-setup:${label}")`)),
      expr: Go.rawGo(`mkAction("${label}")`),
      exprType: Go.TypeValue.value,
      nextId: id + 1,
    };
  }
  throw new Error(`Unexpected node in test translator: ${node.constructor.name}`);
};

const renderImmediate = (expression) => {
  const result = emit(translate)(context())(0)(expression);
  assert.ok(result instanceof Just, "expected ImmediateEffectCombinators to lower expression");
  return flattenStmts(result.value0.stmts).map(printGoExpr).join("\n") + "\nreturn " + printGoExpr(result.value0.expr);
};

test("applyBoxed and executeIfOpaque eliminate exact-arity immediate Func wrappers", () => {
  const fn1 = new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Func"), [
    new Go.GoFuncBlock(
      [new Tuple("x", Go.TypeValue.value)],
      [new Go.GoReturn(Go.rawGo("gopurs_runtime.Int(x.IntVal + 1)"))],
      Go.TypeValue.value,
    ),
  ]);
  const fn2 = new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Func2"), [
    new Go.GoFuncBlock(
      [new Tuple("a", Go.TypeValue.value), new Tuple("b", Go.TypeValue.value)],
      [new Go.GoReturn(Go.rawGo("gopurs_runtime.Int(a.IntVal + b.IntVal)"))],
      Go.TypeValue.value,
    ),
  ]);

  const direct1 = printGoExpr(applyBoxed(fn1)([Go.rawGo("gopurs_runtime.Int(41)")]));
  assert.doesNotMatch(direct1, /gopurs_runtime\.Apply\(/);
  assert.doesNotMatch(direct1, /gopurs_runtime\.Func\(/);
  assert.match(
    direct1,
    /^func\(x gopurs_runtime\.Value\) gopurs_runtime\.Value \{[\s\S]*\}\(gopurs_runtime\.Int\(41\)\)$/,
  );

  const direct2 = printGoExpr(
    applyBoxed(fn2)([Go.rawGo("gopurs_runtime.Int(20)"), Go.rawGo("gopurs_runtime.Int(22)")]),
  );
  assert.doesNotMatch(direct2, /gopurs_runtime\.Apply2\(/);
  assert.doesNotMatch(direct2, /gopurs_runtime\.Func2\(/);

  // Under-application and over-application must keep runtime Apply to preserve semantics.
  const partial = printGoExpr(applyBoxed(fn2)([Go.rawGo("gopurs_runtime.Int(1)")]));
  assert.match(partial, /gopurs_runtime\.Apply\(gopurs_runtime\.Func2\(/);
  const over = printGoExpr(applyBoxed(fn1)([Go.rawGo("gopurs_runtime.Int(1)"), Go.rawGo("gopurs_runtime.Int(2)")]));
  assert.match(over, /gopurs_runtime\.Apply2\(gopurs_runtime\.Func\(/);

  // executeIfOpaque on a direct Func(func(_) { ... }) unwraps it to an immediate call.
  const directOpaque = printGoExpr(executeIfOpaque(str("opaque"))(fn1));
  assert.doesNotMatch(directOpaque, /gopurs_runtime\.Apply\(/);
  assert.doesNotMatch(directOpaque, /gopurs_runtime\.Func\(/);
});

test("non-Effect/ST dictionaries and non-inert when actions are rejected safely", () => {
  assert.equal(
    emit(translate)(context())(0)(app(qvar("Data.Functor", "void"), [dictForeign, defer(pushEff("x"))])),
    Nothing.value,
  );
  // Strict PureScript: `when false (mkAction "boom")` must evaluate `mkAction "boom"`, so non-inert action is not elided.
  assert.equal(
    emit(translate)(context())(0)(
      app(qvar("Control.Applicative", "when"), [dictApplicativeEff, boolLit(false), str("boom")]),
    ),
    Nothing.value,
  );
});

test("generated direct-style Effect/ST combinators run with exact order and zero closure allocs", (t) => {
  const voidST = renderImmediate(app(qvar("Data.Functor", "void"), [dictFunctorST, defer(pushEff("a"))]));
  assert.doesNotMatch(voidST, /gopurs_runtime\.Func\(/);
  assert.doesNotMatch(voidST, /Call_Data_Functor_void/);

  const voidDeferredOpaque = renderImmediate(app(qvar("Data.Functor", "void"), [dictFunctorEff, defer(str("actD"))]));
  assert.doesNotMatch(voidDeferredOpaque, /gopurs_runtime\.Func\(/);

  const mapEff = renderImmediate(
    app(e(new S.Accessor(dictFunctorEff, new S.GetProp("map"))), [str("fn:inc"), pureInt(7)]),
  );
  assert.doesNotMatch(mapEff, /functorEffect/);

  const applyFirstInert = renderImmediate(
    app(qvar("Control.Apply", "applyFirst"), [dictApplyEff, pureInt(11), defer(pushEff("b"))]),
  );
  const applySecondOpaqueB = renderImmediate(
    app(qvar("Control.Apply", "applySecond"), [dictApplyEff, defer(pushEff("a")), str("actB")]),
  );
  const whenTrue = renderImmediate(
    app(qvar("Control.Applicative", "when"), [dictApplicativeEff, str("cond:t"), defer(pushEff("wt"))]),
  );
  const unlessTrue = renderImmediate(
    app(qvar("Control.Applicative", "unless"), [dictApplicativeEff, str("cond:t"), defer(pushEff("ut"))]),
  );
  const voidLeftOpaque = renderImmediate(
    app(qvar("Data.Functor", "voidLeft"), [dictFunctorEff, str("actL"), str("val:keep")]),
  );

  // Also test Let-bound void functorST consumed immediately by EffectBind (the Data.Array.unzip shape).
  const letBindVoid = translateLet(emit(translate))(translate)(context())(0)(new Just("tmp"))(1)(
    app(qvar("Data.Functor", "void"), [dictFunctorST, defer(pushEff("let1"))]),
  )(
    e(
      new S.EffectBind(
        new Just("_unused"),
        2,
        local("tmp", 1),
        app(qvar("Data.Functor", "void"), [dictFunctorST, defer(pushEff("let2"))]),
      ),
    ),
  );
  assert.ok(letBindVoid instanceof Just);
  const letBindCode =
    flattenStmts(letBindVoid.value0.stmts).map(printGoExpr).join("\n") +
    "\nreturn " +
    printGoExpr(letBindVoid.value0.expr);
  assert.doesNotMatch(letBindCode, /gopurs_runtime\.Func\(/);

  const directory = mkdtempSync(join(tmpdir(), "gopurs-effect-combinators-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.24\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(
    join(directory, "combinators_test.go"),
    `package combinators
import (
	"reflect"
	"testing"
	gopurs_runtime "gopurs/output/gopurs_runtime"
)
var trace []string
func cond(k string) bool { trace = append(trace, "cond:"+k); return k == "t" }
func mkAction(label string) gopurs_runtime.Value {
	trace = append(trace, "mk:"+label)
	return gopurs_runtime.Func(func(gopurs_runtime.Value) gopurs_runtime.Value {
		trace = append(trace, "run:"+label)
		return gopurs_runtime.Int(99)
	})
}
func runVoidST() gopurs_runtime.Value { ${voidST} }
func runVoidDeferredOpaque() gopurs_runtime.Value { ${voidDeferredOpaque} }
func runMapEff() gopurs_runtime.Value { ${mapEff} }
func runApplyFirst() gopurs_runtime.Value { ${applyFirstInert} }
func runApplySecondOpaqueB() gopurs_runtime.Value { ${applySecondOpaqueB} }
func runWhenTrue() gopurs_runtime.Value { ${whenTrue} }
func runUnlessTrue() gopurs_runtime.Value { ${unlessTrue} }
func runVoidLeftOpaque() gopurs_runtime.Value { ${voidLeftOpaque} }
func runLetBindVoid() gopurs_runtime.Value { ${letBindCode} }

func TestEffectCombinatorsDirect(t *testing.T) {
	trace = nil
	_ = runVoidST()
	if !reflect.DeepEqual(trace, []string{"push:a"}) { t.Fatalf("voidST trace=%v", trace) }

	trace = nil
	_ = runVoidDeferredOpaque()
	if !reflect.DeepEqual(trace, []string{"mk:actD", "run:actD"}) { t.Fatalf("voidDeferredOpaque trace=%v", trace) }

	trace = nil
	if got := runMapEff(); got.IntVal != 107 || !reflect.DeepEqual(trace, []string{"evalfn:inc", "pure:7", "callfn:inc"}) {
		t.Fatalf("mapEff got=%+v trace=%v", got, trace)
	}

	trace = nil
	if got := runApplyFirst(); got.IntVal != 11 || !reflect.DeepEqual(trace, []string{"pure:11", "push:b"}) {
		t.Fatalf("applyFirst got=%+v trace=%v", got, trace)
	}

	trace = nil
	if got := runApplySecondOpaqueB(); got.IntVal != 99 || !reflect.DeepEqual(trace, []string{"mk:actB", "push:a", "run:actB"}) {
		t.Fatalf("applySecondOpaqueB got=%+v trace=%v", got, trace)
	}

	trace = nil
	_ = runWhenTrue()
	if !reflect.DeepEqual(trace, []string{"cond:t", "push:wt"}) { t.Fatalf("whenTrue trace=%v", trace) }

	trace = nil
	_ = runUnlessTrue()
	if !reflect.DeepEqual(trace, []string{"cond:t"}) { t.Fatalf("unlessTrue trace=%v", trace) }

	trace = nil
	if got := runVoidLeftOpaque(); got.StrVal() != "keep" || !reflect.DeepEqual(trace, []string{"mk:actL", "evalval:keep", "run:actL"}) {
		t.Fatalf("voidLeftOpaque got=%+v trace=%v", got, trace)
	}

	trace = nil
	_ = runLetBindVoid()
	if !reflect.DeepEqual(trace, []string{"push:let1", "push:let2"}) { t.Fatalf("letBindVoid trace=%v", trace) }
}
`,
  );

  const result = spawnSync("go", ["test", "-race", "-v", "."], {
    cwd: directory,
    encoding: "utf8",
    env: { ...process.env, GOWORK: "off" },
    timeout: 120000,
  });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stdout + result.stderr);
});

test("Let-wrapped Effect/ST actions evaluate leading bindings once and always execute bodies or thunks", () => {
  const letEffect = (label) => e(new S.Let(new Just("setup"), 1, str(label), pureInt(1)));
  const letOpaqueEffect = (label) => e(new S.Let(new Just("setup"), 1, str(label), str(`opaque:${label}`)));

  // Repeatable EffectPure body peels leading Let once before the loop and runs inline.
  const stWhile = renderImmediate(
    app(qvar("Control.Monad.ST.Internal", "while"), [letEffect("wcond"), letEffect("wbody")]),
  );
  assert.match(
    stWhile,
    /setup_1_pre_\d+ := mkAction\("wcond"\)[\s\S]*setup_1_pre_\d+ := mkAction\("wbody"\)[\s\S]*for \{[\s\S]*trace = append\(trace, "pure:1"\)[\s\S]*trace = append\(trace, "pure:1"\)[\s\S]*\}/,
  );

  const stUntil = renderImmediate(app(qvar("Control.Monad.ST.Internal", "until"), [letEffect("ubody")]));
  assert.match(
    stUntil,
    /setup_1_pre_\d+ := mkAction\("ubody"\)[\s\S]*for \{[\s\S]*trace = append\(trace, "pure:1"\)[\s\S]*\}/,
  );

  // Opaque Let-wrapped actions are evaluated once in pure context and invoked as thunks each iteration.
  const stWhileOpaque = renderImmediate(
    app(qvar("Control.Monad.ST.Internal", "while"), [letOpaqueEffect("wcond"), letOpaqueEffect("wbody")]),
  );
  assert.match(
    stWhileOpaque,
    /for \{[\s\S]*gopurs_runtime\.Apply\(stWhile_c_\d+, gopurs_runtime\.Value\{\}\)[\s\S]*_ = gopurs_runtime\.Apply\(stWhile_b_\d+, gopurs_runtime\.Value\{\}\)[\s\S]*\}/,
  );

  const stUntilOpaque = renderImmediate(app(qvar("Control.Monad.ST.Internal", "until"), [letOpaqueEffect("ubody")]));
  assert.match(stUntilOpaque, /gopurs_runtime\.Apply\(stUntil_b_\d+, gopurs_runtime\.Value\{\}\)/);

  const voidLeftLet = renderImmediate(
    app(qvar("Data.Functor", "voidLeft"), [dictFunctorEff, letEffect("vl"), str("val:keep")]),
  );
  assert.match(voidLeftLet, /gopurs_runtime\.Apply\(__eff_vla_\d+, gopurs_runtime\.Value\{\}\)/);

  const applyFirstLetB = renderImmediate(
    app(qvar("Control.Apply", "applyFirst"), [dictApplyEff, defer(pushEff("a")), letEffect("apb")]),
  );
  assert.match(applyFirstLetB, /gopurs_runtime\.Apply\(__eff_apB_\d+, gopurs_runtime\.Value\{\}\)/);

  const applySecondLetB = renderImmediate(
    app(qvar("Control.Apply", "applySecond"), [dictApplyEff, defer(pushEff("a")), letEffect("apb2")]),
  );
  assert.match(applySecondLetB, /gopurs_runtime\.Apply\(__eff_apB_\d+, gopurs_runtime\.Value\{\}\)/);
});
