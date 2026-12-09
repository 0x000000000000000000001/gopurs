import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { empty as emptyMap, insert } from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import { emit, analyzeLocalStateIdentityDicts } from "../../../output/Gopurs.Opt.Fusion.ArrayTraverseState/index.js";
import { StmtEmpty, flattenStmts } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { optimize as optimizeEta } from "../../../output/Gopurs.Opt.Calls.RecursiveEtaExpand/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const tco = (syn) => new TcoExpr(null, syn);
const ref = (mod, name) => tco(new S.Var(new C.Qualified(mod === null ? Nothing.value : new Just(mod), name)));
const app = (fn, args) => tco(new S.App(fn, args));
const typed = (ty, e) => tco(new S.Typed(ty, e));

const tupleCtorTypes = insert(ordString)("Data_Tuple.Tuple")({
  vars: ["a", "b"],
  fields: [new C.TypeVar("a"), new C.TypeVar("b")],
})(emptyMap);
const baseMeta = withReboxFields({
  pointerAdtPaths: emptyMap,
  pointerAdtNodes: emptySet,
  pointerAdtLeaves: emptyMap,
  enumAdts: emptySet,
  enumCtors: emptySet,
  elidedCtors: emptySet,
  ctorTypes: tupleCtorTypes,
  classDeclsFields: emptyMap,
  globalTypes: emptyMap,
  globalFunctions: emptyMap,
});
const mkCtx = (localStateIdentityDicts = emptyMap) => ({
  metadata: baseMeta,
  codegenStateRef: Ref.new({ declarations: [], globalId: 0, reboxPairs: emptySet })(),
  depth: 1,
  modNameStr: "Probe",
  recVars: [],
  moduleFunctions: emptyMap,
  localOrdKinds: emptyMap,
  localStateIdentityDicts,
  unusedModuleArgs: emptyMap,
  liftedLocals: emptyMap,
  inlineLoops: emptyMap,
  bound: emptyMap,
  tcoIdent: Nothing.value,
  loopCtx: [],
  options: { isTail: false, inEffectBlock: false },
  mbExpectedExprType: Nothing.value,
  mbExpectedGoType: Nothing.value,
});

test("ArrayTraverseState admits canonical applicativeStateT monadIdentity and proven local dicts, rejecting custom Applicatives", () => {
  const travArr = ref("Data.Traversable", "traversableArray");
  const travFn = ref("Data.Traversable", "traverse");
  const canonicalDict = app(ref("Control.Monad.State.Trans", "applicativeStateT"), [
    ref("Data.Identity", "monadIdentity"),
  ]);
  const customDict = ref("Probe", "customApplicative");
  const cb = ref("Probe", "step");
  const arr = ref("Probe", "xs");
  const initSt = tco(new S.Lit(new C.LitInt(0)));
  const translate = (_ctx) => (nextId) => (expr) => ({
    stmts: StmtEmpty.value,
    expr: expr === initSt ? Go.rawGo("int64(0)") : Go.rawGo("opaqueVal"),
    exprType: expr === initSt ? Go.TypeInt64.value : Go.TypeValue.value,
    nextId,
  });

  // Direct canonical dict succeeds (both saturated and unsaturated).
  const sat = emit(translate)(mkCtx())(0)(travFn)([travArr, canonicalDict, cb, arr, initSt]);
  assert.ok(sat instanceof Just, "direct canonical StateT Identity saturated traverse must fuse");
  assert.ok(sat.value0.exprType instanceof Go.TypeStructValue, "saturated State traverse returns unboxed Tuple struct");

  const unsat = emit(translate)(mkCtx())(0)(travFn)([travArr, canonicalDict, cb, arr]);
  assert.ok(unsat instanceof Just, "unsaturated StateT Identity traverse must fuse into Func");
  assert.deepEqual(unsat.value0.exprType, Go.TypeValue.value);

  // Custom user dictionary MUST be rejected.
  const rejectedCustom = emit(translate)(mkCtx())(0)(travFn)([travArr, customDict, cb, arr, initSt]);
  assert.deepEqual(
    rejectedCustom,
    Nothing.value,
    "custom Applicative dictionary must not be treated as StateT Identity",
  );

  // Non-Array Traversable MUST be rejected.
  const rejectedList = emit(translate)(mkCtx())(0)(travFn)([
    ref("Data.List.Types", "traversableList"),
    canonicalDict,
    cb,
    arr,
    initSt,
  ]);
  assert.deepEqual(rejectedList, Nothing.value, "non-Array Traversable must be rejected");

  // Local dictionary analyzer proves inlined { Apply0: \_ -> applyStateT monadIdentity, pure: \a s -> Tuple a s }
  // and rejects a custom record whose Apply0 is not applyStateT monadIdentity.
  const aLvl = 10,
    sLvl = 11;
  const pureFn = tco(
    new S.Abs(
      [new Tuple(new Just("a"), aLvl), new Tuple(new Just("s"), sLvl)],
      tco(
        new S.CtorSaturated(new C.Qualified(new Just("Data.Tuple"), "Tuple"), C.ProductType.value, "Tuple", "Tuple", [
          new Tuple("value0", tco(new S.Local(new Just("a"), aLvl))),
          new Tuple("value1", tco(new S.Local(new Just("s"), sLvl))),
        ]),
      ),
    ),
  );
  const applyState = app(ref("Control.Monad.State.Trans", "applyStateT"), [ref("Data.Identity", "monadIdentity")]);
  const validDictExpr = typed(
    new C.ADT(
      "Control.Applicative.Applicative",
      ["Control", "Applicative", "Applicative"],
      [
        new C.Func(
          [C.Int.value],
          new C.ADT("Data.Tuple.Tuple", ["Data", "Tuple", "Tuple"], [new C.TypeVar("a"), C.Int.value]),
        ),
      ],
    ),
    tco(
      new S.Lit(
        new C.LitRecord([
          new C.Prop("Apply0", tco(new S.Abs([new Tuple(Nothing.value, 9)], applyState))),
          new C.Prop("pure", pureFn),
        ]),
      ),
    ),
  );
  const bogusDictExpr = tco(
    new S.Lit(
      new C.LitRecord([
        new C.Prop("Apply0", tco(new S.Abs([new Tuple(Nothing.value, 9)], ref("Probe", "otherApply")))),
        new C.Prop("pure", pureFn),
      ]),
    ),
  );
  const analyzed = analyzeLocalStateIdentityDicts("Probe")([
    { bindings: [new Tuple("$dict_valid", validDictExpr), new Tuple("$dict_bogus", bogusDictExpr)] },
  ]);
  const hitLocal = emit(translate)(mkCtx(analyzed))(0)(travFn)([travArr, ref("Probe", "$dict_valid"), cb, arr, initSt]);
  assert.ok(hitLocal instanceof Just, "proven local StateT Identity dictionary must fuse");
  const missLocal = emit(translate)(mkCtx(analyzed))(0)(travFn)([
    travArr,
    ref("Probe", "$dict_bogus"),
    cb,
    arr,
    initSt,
  ]);
  assert.deepEqual(missLocal, Nothing.value, "unproven local dictionary must be rejected");
});

test("generated StateT Identity traverse loops preserve left-to-right state order, empty arrays and replay", (t) => {
  const travArr = ref("Data.Traversable", "traversableArray");
  const travIdxArr = ref("Data.TraversableWithIndex", "traversableWithIndexArray");
  const canonicalDict = app(ref("Control.Monad.State.Trans", "applicativeStateT"), [
    ref("Data.Identity", "monadIdentity"),
  ]);
  const arrArg = typed(new C.Array(C.Int.value), ref("Probe", "xs"));
  const initSt = tco(new S.Lit(new C.LitInt(10)));
  const cbArg = ref("Probe", "step");
  const cbIdxArg = ref("Probe", "stepIdx");
  const translate = (_ctx) => (nextId) => (expr) => {
    if (expr === arrArg)
      return {
        stmts: StmtEmpty.value,
        expr: Go.rawGo("xs"),
        exprType: new Go.TypeNativeArray(Go.TypeInt64.value),
        nextId,
      };
    if (expr === initSt) return { stmts: StmtEmpty.value, expr: Go.rawGo("s0"), exprType: Go.TypeInt64.value, nextId };
    if (expr === cbArg)
      return { stmts: StmtEmpty.value, expr: Go.rawGo("cbStep"), exprType: Go.TypeValue.value, nextId };
    if (expr === cbIdxArg)
      return { stmts: StmtEmpty.value, expr: Go.rawGo("cbStepIdx"), exprType: Go.TypeValue.value, nextId };
    return { stmts: StmtEmpty.value, expr: Go.rawGo("gopurs_runtime.Value{}"), exprType: Go.TypeValue.value, nextId };
  };
  const ctx = mkCtx();
  const sat = emit(translate)(ctx)(1)(ref("Data.Traversable", "traverse"))([
    travArr,
    canonicalDict,
    cbArg,
    arrArg,
    initSt,
  ]).value0;
  const unsat = emit(translate)(ctx)(20)(ref("Data.Traversable", "traverse"))([
    travArr,
    canonicalDict,
    cbArg,
    arrArg,
  ]).value0;
  const idxSat = emit(translate)(ctx)(40)(ref("Data.TraversableWithIndex", "traverseWithIndex"))([
    travIdxArr,
    canonicalDict,
    cbIdxArg,
    arrArg,
    initSt,
  ]).value0;

  const dir = mkdtempSync(join(tmpdir(), "gopurs-traverse-state-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "gopurs_runtime"));
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(dir, "gopurs_runtime/runtime.go"), runtimeGoCode);
  const render = (r) => [...flattenStmts(r.stmts), new Go.GoReturn(r.expr)].map(printGoExpr).join("\n");
  writeFileSync(
    join(dir, "main.go"),
    `package main
import ("fmt"; "unsafe"; "gopurs/output/gopurs_runtime")
type Constructor_Data_Tuple_Tuple[A any, B any] struct { Rc uint32; V0 A; V1 B }
var cbStep = gopurs_runtime.Func2(func(x, s gopurs_runtime.Value) gopurs_runtime.Value {
    ns := s.IntVal*10 + x.IntVal
    return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(x.IntVal + s.IntVal), gopurs_runtime.Int(ns)})}
})
var cbStepIdx = gopurs_runtime.Func3(func(i, x, s gopurs_runtime.Value) gopurs_runtime.Value {
    ns := s.IntVal + i.IntVal*100 + x.IntVal
    return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(i.IntVal*10 + x.IntVal), gopurs_runtime.Int(ns)})}
})
func runSat(xs []int64, s0 int64) struct{V0 []gopurs_runtime.Value; V1 int64} {
${render(sat)}
}
func runUnsat(xs []int64) gopurs_runtime.Value {
${render(unsat)}
}
func runIdx(xs []int64, s0 int64) struct{V0 []gopurs_runtime.Value; V1 int64} {
${render(idxSat)}
}
func main() {
    r0 := runSat([]int64{}, 7)
    if len(r0.V0) != 0 || r0.V1 != 7 { panic("empty sat") }
    r1 := runSat([]int64{1, 2, 3}, 5)
    if r1.V1 != 5123 || len(r1.V0) != 3 || r1.V0[0].IntVal != 6 || r1.V0[1].IntVal != 53 || r1.V0[2].IntVal != 515 {
        panic(fmt.Sprintf("sat mismatch: %+v", r1))
    }
    fn := runUnsat([]int64{4, 5})
    u1 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(fn, gopurs_runtime.Int(1)).UnsafePtr)
    u2 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(gopurs_runtime.Apply(fn, gopurs_runtime.Int(2)).UnsafePtr)
    if u1.V1.IntVal != 145 || u2.V1.IntVal != 245 { panic("unsat replay mismatch") }
    ri := runIdx([]int64{7, 8, 9}, 1)
    if ri.V1 != 1+7+108+209 || ri.V0[0].IntVal != 7 || ri.V0[1].IntVal != 18 || ri.V0[2].IntVal != 29 {
        panic(fmt.Sprintf("idx mismatch: %+v", ri))
    }
    fmt.Println("state array traverse ok")
}
`,
  );
  const res = spawnSync("go", ["run", "."], {
    cwd: dir,
    encoding: "utf8",
    timeout: 30_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.ifError(res.error);
  assert.equal(res.status, 0, res.stdout + res.stderr);
  assert.match(res.stdout, /state array traverse ok/);
});

test("RecursiveEtaExpand eliminates product identity re-wrapping while rejecting swapped fields or SumType", () => {
  const neu = (syn) => new NeutralExpr(syn);
  const tupleQual = new C.Qualified(new Just("Data.Tuple"), "Tuple");
  const rhs = neu(new S.Var(new C.Qualified(new Just("Probe"), "pairExpr")));
  const getField = (lvl, ctor, idx) =>
    neu(
      new S.Accessor(
        neu(new S.Local(new Just("t"), lvl)),
        new S.GetCtorField(tupleQual, C.ProductType.value, "Tuple", ctor, `value${idx}`, idx),
      ),
    );
  const mkMod = (expr) => ({
    name: "Probe",
    exports: emptySet,
    foreign: emptySet,
    imports: emptySet,
    bindings: [{ recursive: false, bindings: [new Tuple("probe", expr)] }],
  });

  // Identity product re-wrap: let t = pairExpr in Tuple t.0 t.1 -> pairExpr
  const idWrap = neu(
    new S.Let(
      new Just("t"),
      1,
      rhs,
      neu(
        new S.CtorSaturated(tupleQual, C.ProductType.value, "Tuple", "Tuple", [
          new Tuple("value0", getField(1, "Tuple", 0)),
          new Tuple("value1", getField(1, "Tuple", 1)),
        ]),
      ),
    ),
  );
  const optId = optimizeEta(mkMod(idWrap)).bindings[0].bindings[0].value1;
  assert.ok(optId instanceof S.Var, "identity product re-wrap must collapse to rhs");

  // Swapped fields MUST NOT be eliminated!
  const swapWrap = neu(
    new S.Let(
      new Just("t"),
      1,
      rhs,
      neu(
        new S.CtorSaturated(tupleQual, C.ProductType.value, "Tuple", "Tuple", [
          new Tuple("value0", getField(1, "Tuple", 1)),
          new Tuple("value1", getField(1, "Tuple", 0)),
        ]),
      ),
    ),
  );
  const optSwap = optimizeEta(mkMod(swapWrap)).bindings[0].bindings[0].value1;
  assert.ok(optSwap instanceof S.Let, "swapped product fields must not be collapsed");

  // SumType MUST NOT be eliminated!
  const sumWrap = neu(
    new S.Let(
      new Just("t"),
      1,
      rhs,
      neu(
        new S.CtorSaturated(tupleQual, C.SumType.value, "Tuple", "Tuple", [
          new Tuple("value0", getField(1, "Tuple", 0)),
          new Tuple("value1", getField(1, "Tuple", 1)),
        ]),
      ),
    ),
  );
  const optSum = optimizeEta(mkMod(sumWrap)).bindings[0].bindings[0].value1;
  assert.ok(optSum instanceof S.Let, "SumType constructor must not be collapsed by product eta law");
});
