import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import * as Map from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { flattenStmts, StmtEmpty } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import * as STArray from "../../../output/Gopurs.Intrinsics.ArrayOps.STArray/index.js";
import * as StringOps from "../../../output/Gopurs.Intrinsics.StringOps/index.js";
import * as LocalSTRefs from "../../../output/Gopurs.Opt.Linear.LocalSTRefs/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
import * as ExprCollapse from "../../../output/Gopurs.Opt.Loops.Int32Loops.ExprCollapse/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { localId } from "../../../output/PureScript.Backend.Optimizer.FreeVars/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const expr = (syntax) => new TcoExpr(null, syntax);
const local = (name, level) => expr(new S.Local(new Just(name), level));
const qualVar = (modName, name) => expr(new S.Var(new C.Qualified(new Just(modName), name)));
const rt = (name) => new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name);
const rtCall = (name, args) => new Go.GoCall(rt(name), args);

const makeCtx = (localExprTypes, bound) => ({
  metadata: withReboxFields({
    pointerAdtPaths: Map.empty,
    pointerAdtNodes: emptySet,
    pointerAdtLeaves: emptySet,
    enumAdts: emptySet,
    enumCtors: emptySet,
    elidedCtors: emptySet,
    ctorTypes: Map.empty,
    classDeclsFields: Map.empty,
    globalTypes: Map.empty,
    globalFunctions: Map.empty,
  }),
  codegenStateRef: Ref.new({ declarations: [], globalId: 0, reboxPairs: emptySet })(),
  depth: 0,
  modNameStr: "W3OptProbe",
  recVars: [],
  moduleFunctions: Map.empty,
  liftedLocals: Map.empty,
  inlineLoops: Map.empty,
  directEffects: Map.empty,
  bound,
  localExprTypes,
  tcoIdent: Nothing.value,
  loopCtx: [],
  options: { isTail: false, inEffectBlock: true },
  mbExpectedExprType: Nothing.value,
  mbExpectedGoType: Nothing.value,
});

const mkTranslate = (varMap) => (_ctx) => (nextId) => (node) => {
  const syn = node.value1;
  if (syn instanceof S.Local) {
    const key = localId(syn.value0)(syn.value1);
    const entry = varMap[key];
    return { stmts: StmtEmpty.value, expr: new Go.GoVar(entry.name), exprType: entry.goType, nextId };
  }
  return { stmts: StmtEmpty.value, expr: new Go.GoInt(0), exprType: Go.TypeInt64.value, nextId };
};

test("STArray.push and STArray.Partial.poke resolve element types from arr even when val is boxed TypeValue, and emit inlineable Push*Fast paths", () => {
  const arrKey = localId(new Just("arr"))(1);
  const idxKey = localId(new Just("idx"))(2);
  const valKey = localId(new Just("val"))(3);
  const pushFn = qualVar("Data.Array.ST", "pushImpl");
  const pokeFn = qualVar("Data.Array.ST.Partial", "pokeImpl");

  const cases = [
    {
      label: "Int",
      elemTy: C.Int.value,
      pushRe: /STArrayPushIntFast[\s\S]*STArrayPushInt\(/,
      pokeRe: /STArrayInt32s[\s\S]*STArrayInts[\s\S]*STArrayPokeIntSlow/,
    },
    {
      label: "Number",
      elemTy: C.Number.value,
      pushRe: /STArrayPushFloatFast[\s\S]*STArrayPushFloat\(/,
      pokeRe: /STArrayFloats[\s\S]*STArrayPokeFloatSlow/,
    },
    {
      label: "Boolean",
      elemTy: C.Boolean.value,
      pushRe: /STArrayPushBoolFast[\s\S]*STArrayPushBool\(/,
      pokeRe: /STArrayBools[\s\S]*STArrayPokeBoolSlow/,
    },
    {
      label: "String",
      elemTy: C.String.value,
      pushRe: /STArrayPushStringFast[\s\S]*STArrayPushString\(/,
      pokeRe: /STArrayStrs[\s\S]*STArrayPokeStringSlow/,
    },
  ];

  for (const tc of cases) {
    const localExprTypes = Map.insert(ordString)(arrKey)(
      new C.ADT("Data.Array.ST.STArray", [], [C.Any.value, tc.elemTy]),
    )(Map.empty);
    const bound = Map.insert(ordString)(arrKey)({ name: "arr_1", goType: Go.TypeValue.value })(
      Map.insert(ordString)(idxKey)({ name: "idx_2", goType: Go.TypeInt64.value })(
        // Deliberately pass val as boxed TypeValue to verify STArray element-type fallback!
        Map.insert(ordString)(valKey)({ name: "val_3", goType: Go.TypeValue.value })(Map.empty),
      ),
    );
    const ctx = makeCtx(localExprTypes, bound);
    const tr = mkTranslate({
      [arrKey]: { name: "arr_1", goType: Go.TypeValue.value },
      [idxKey]: { name: "idx_2", goType: Go.TypeInt64.value },
      [valKey]: { name: "val_3", goType: Go.TypeValue.value },
    });

    const pushRes = STArray.emitEffectST(tr)(ctx)(10)(pushFn)([local("val", 3), local("arr", 1)]);
    assert.ok(pushRes instanceof Just, `${tc.label}: pushImpl must lower directly`);
    const pushCode = flattenStmts(pushRes.value0.stmts).map(printGoExpr).join("\n");
    assert.match(pushCode, tc.pushRe, `${tc.label}: unexpected push code:\n${pushCode}`);
    assert.doesNotMatch(pushCode, /STArrayPushFast\(/, `${tc.label}: must not fall back to generic STArrayPushFast`);

    const pokeRes = STArray.emitEffectST(tr)(ctx)(30)(pokeFn)([local("idx", 2), local("val", 3), local("arr", 1)]);
    assert.ok(pokeRes instanceof Just, `${tc.label}: Partial.pokeImpl must lower directly`);
    const pokeCode = flattenStmts(pokeRes.value0.stmts).map(printGoExpr).join("\n");
    assert.match(pokeCode, tc.pokeRe, `${tc.label}: unexpected poke code:\n${pokeCode}`);
    assert.doesNotMatch(pokeCode, /STArrayPokeValueSlow/, `${tc.label}: must not fall back to STArrayPokeValueSlow`);
  }
});

test("LocalSTRefs propagates ref types across read-aliases used in WriteSTRef, ST.while hoists STArray slices with IntZshr bounds elimination, and executes live under go test -race", (t) => {
  // 1. LocalSTRefs: r1 := NewSTRef(Int(x)); r2 := NewSTRef(Int(-1)); cur := ReadSTRef(r1); WriteSTRef(r2, cur)
  // Both r1 and r2 must scalarize to int64, and cur must unbox to int64!
  const refChainFn = new Go.GoFunctionDecl({
    name: generated("W3OptProbe")("RefAliasChain"),
    params: [new Tuple("x0", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("r1", rtCall("NewSTRef", [rtCall("Int", [new Go.GoVar("x0")])])),
      new Go.GoAssign("r2", rtCall("NewSTRef", [rtCall("Int", [new Go.GoInt(-1)])])),
      new Go.GoAssign("cur", rtCall("ReadSTRef", [new Go.GoVar("r1")])),
      new Go.GoMutate("_", rtCall("WriteSTRef", [new Go.GoVar("r2"), new Go.GoVar("cur")])),
      new Go.GoReturn(new Go.GoSelector(rtCall("ReadSTRef", [new Go.GoVar("r2")]), "IntVal")),
    ]),
  });
  const [optRefChain] = LocalSTRefs.optimizeDecls([refChainFn]);
  const refChainCode = printGoDecl(optRefChain);
  assert.doesNotMatch(refChainCode, /NewSTRef|ReadSTRef|WriteSTRef/, `expected full scalarization:\n${refChainCode}`);
  assert.doesNotMatch(refChainCode, /gopurs_runtime\.Int\(/, `expected cur and r2 fully unboxed:\n${refChainCode}`);

  // 2. ST.while (GoFor "") hoisting + IntZshr(_, 20) bounds elimination + pre-loop int32 guard soundness!
  const arrKey = localId(new Just("tbl"))(1);
  const idxKey = localId(new Just("h"))(2);
  const valKey = localId(new Just("cur"))(3);
  const localExprTypes = Map.insert(ordString)(arrKey)(
    new C.ADT("Data.Array.ST.STArray", [], [C.Any.value, C.Int.value]),
  )(Map.empty);
  const bound = Map.insert(ordString)(arrKey)({ name: "tbl", goType: Go.TypeValue.value })(
    Map.insert(ordString)(idxKey)({ name: "h", goType: Go.TypeInt64.value })(
      Map.insert(ordString)(valKey)({ name: "cur", goType: Go.TypeInt64.value })(Map.empty),
    ),
  );
  const ctx = makeCtx(localExprTypes, bound);
  const tr = mkTranslate({
    [arrKey]: { name: "tbl", goType: Go.TypeValue.value },
    [idxKey]: { name: "h", goType: Go.TypeInt64.value },
    [valKey]: { name: "cur", goType: Go.TypeInt64.value },
  });
  const peekRes = STArray.emitEffectST(tr)(ctx)(1)(qualVar("Data.Array.ST.Partial", "peekImpl"))([
    local("h", 2),
    local("tbl", 1),
  ]).value0;
  const pokeRes = STArray.emitEffectST(tr)(ctx)(10)(qualVar("Data.Array.ST.Partial", "pokeImpl"))([
    local("h", 2),
    local("cur", 3),
    local("tbl", 1),
  ]).value0;

  const whileProbeFn = new Go.GoFunctionDecl({
    name: generated("W3OptProbe")("WhileHashProbe"),
    params: [
      new Tuple("tbl", Go.TypeValue.value),
      new Tuple("start", Go.TypeInt64.value),
      new Tuple("steps", Go.TypeInt64.value),
    ],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("posRef", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoVar("start")])),
      new Go.GoAssign("remRef", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoVar("steps")])),
      Go.rawGo("var acc int64"),
      new Go.GoFor("", [
        new Go.GoIfElse(new Go.GoBinOp("<=", new Go.GoVar("remRef"), new Go.GoInt(0)), [Go.rawGo("break")], []),
        new Go.GoAssign("cur", new Go.GoCall(new Go.GoVar("int64"), [new Go.GoVar("posRef")])),
        new Go.GoMutate("posRef", rtCall("IntAdd", [new Go.GoVar("cur"), new Go.GoInt(1)])),
        new Go.GoMutate("remRef", rtCall("IntSub", [new Go.GoVar("remRef"), new Go.GoInt(1)])),
        new Go.GoAssign(
          "h",
          rtCall("IntZshr", [rtCall("IntMul", [new Go.GoVar("cur"), new Go.GoInt(506832829)]), new Go.GoInt(20)]),
        ),
        ...flattenStmts(peekRes.stmts),
        new Go.GoMutate("acc", rtCall("IntAdd", [new Go.GoVar("acc"), peekRes.expr])),
        ...flattenStmts(pokeRes.stmts),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  });

  const [optWhile] = STArrayLoops.optimizeDecls("W3OptProbe")([whileProbeFn]);
  const whileCode = printGoDecl(optWhile);
  assert.match(whileCode, /STArrayInt32s\(tbl\)/, `expected hoisted STArrayInt32s before GoFor "":\n${whileCode}`);
  assert.match(whileCode, /len\(__st_h_[^)]+\) > 4095/, `expected IntZshr(_, 20) masked bound > 4095:\n${whileCode}`);
  assert.match(
    whileCode,
    /int64\(int32\(posRef\)\) == posRef/,
    `expected sound pre-loop int32 guard on posRef:\n${whileCode}`,
  );

  // 3. ExprCollapse rewrites residual ArrayAccess(...).{IntVal,FloatVal(),StrVal()} to typed inlineable accessors.
  const accessFn = new Go.GoFunctionDecl({
    name: generated("W3OptProbe")("TypedAccessors"),
    params: [
      new Tuple("ai", Go.TypeValue.value),
      new Tuple("af", Go.TypeValue.value),
      new Tuple("as", Go.TypeValue.value),
    ],
    result: Go.TypeBool.value,
    body: new Go.GoBlock([
      new Go.GoAssign("vi", new Go.GoSelector(rtCall("ArrayAccess", [new Go.GoVar("ai"), new Go.GoInt(0)]), "IntVal")),
      new Go.GoAssign(
        "vf",
        new Go.GoCall(new Go.GoSelector(rtCall("ArrayAccess", [new Go.GoVar("af"), new Go.GoInt(0)]), "FloatVal"), []),
      ),
      new Go.GoAssign(
        "vs",
        new Go.GoCall(new Go.GoSelector(rtCall("ArrayAccess", [new Go.GoVar("as"), new Go.GoInt(0)]), "StrVal"), []),
      ),
      new Go.GoReturn(Go.rawGo(`vi == 42 && vf == -0.0 && vs == "ok"`)),
    ]),
  });
  const [optAccess] = ExprCollapse.collapseDecls([accessFn]);
  const accessCode = printGoDecl(optAccess);
  assert.match(accessCode, /gopurs_runtime\.ArrayAccessInt\(/);
  assert.match(accessCode, /gopurs_runtime\.ArrayAccessFloat\(/);
  assert.match(accessCode, /gopurs_runtime\.ArrayAccessString\(/);

  // 4. StringOps lowers fromCharArray, toCodePointArray, and contains directly.
  const strCtx = makeCtx(Map.empty, Map.empty);
  const strTr = mkTranslate({
    [localId(new Just("cs"))(1)]: { name: "cs", goType: new Go.TypeNativeArray(Go.TypeString.value) },
    [localId(new Just("s"))(2)]: { name: "s", goType: Go.TypeString.value },
    [localId(new Just("p"))(3)]: { name: "p", goType: Go.TypeString.value },
  });
  const fromRes = StringOps.emit(strTr)(strCtx)(1)(expr(new S.Lit(new C.LitInt(0))))(
    qualVar("Data.String.CodeUnits", "fromCharArray"),
  )([local("cs", 1)]);
  assert.ok(fromRes instanceof Just);
  assert.match(printGoExpr(fromRes.value0.expr), /gopurs_runtime\.StringFromCharArray\(cs\)/);
  const cpRes = StringOps.emit(strTr)(strCtx)(1)(expr(new S.Lit(new C.LitInt(0))))(
    qualVar("Data.String.CodePoints", "toCodePointArray"),
  )([local("s", 2)]);
  assert.ok(cpRes instanceof Just);
  assert.match(printGoExpr(cpRes.value0.expr), /gopurs_runtime\.StringToCodePointArray\(s\)/);
  const cntRes = StringOps.emit(strTr)(strCtx)(1)(expr(new S.Lit(new C.LitInt(0))))(
    qualVar("Data.String.CodeUnits", "contains"),
  )([local("p", 3), local("s", 2)]);
  assert.ok(cntRes instanceof Just);
  assert.match(printGoExpr(cntRes.value0.expr), /gopurs_runtime\.StringContainsCU\(p, s\)/);

  // 5. Compile and execute generated Go code live under `go test -race`,
  // including int32 fast path AND wide int64 pre-loop fallback (soundness check!).
  const dir = mkdtempSync(join(tmpdir(), "gopurs-w3-opt-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module w3test\n\ngo 1.24\n");
  writeFileSync(join(dir, "gopurs_runtime", "runtime.go"), runtimeGoCode);
  writeFileSync(
    join(dir, "probe_test.go"),
    `package main

import (
\t"math"
\t"testing"
\tgopurs_runtime "w3test/gopurs_runtime"
)

${refChainCode}

${whileCode}

${accessCode}

func TestW3OptLive(t *testing.T) {
\tif got := RefAliasChain(12345); got != 12345 {
\t\tt.Fatalf("RefAliasChain(12345) = %d", got)
\t}

\t// Fast path: 4096-entry int32 table with int32 start
\ttbl := gopurs_runtime.STArrayReplicateInt(4096, 1)
\tif got := WhileHashProbe(tbl, 10, 5); got != 5 {
\t\tt.Fatalf("WhileHashProbe fast = %d, want 5", got)
\t}
\t// Second run sees updated slots
\tif got := WhileHashProbe(tbl, 10, 5); got != 10+11+12+13+14 {
\t\tt.Fatalf("WhileHashProbe second = %d, want %d", got, 10+11+12+13+14)
\t}

\t// Soundness: wide int64 start must take slow path and promote table to int64 without truncation!
\twide := int64(1) << 40
\ttblWide := gopurs_runtime.STArrayReplicateInt(4096, 0)
\t_ = WhileHashProbe(tblWide, wide, 1)
\th := gopurs_runtime.IntZshr(gopurs_runtime.IntMul(wide, 506832829), 20)
\tif got := gopurs_runtime.STArrayPartialPeekIntSlow(tblWide, h); got != wide {
\t\tt.Fatalf("wide int64 poke truncated: got %d, want %d", got, wide)
\t}

\t// Typed accessors with IEEE-754 -0.0
\tnegZero := math.Copysign(0, -1)
\tif !TypedAccessors(gopurs_runtime.IntArray([]int64{42}), gopurs_runtime.FloatArray([]float64{negZero}), gopurs_runtime.StringArray([]string{"ok"})) {
\t\tt.Fatal("TypedAccessors failed")
\t}
}
`,
  );

  const res = spawnSync("go", ["test", "-race", "-count=1", "-v", "."], {
    cwd: dir,
    encoding: "utf8",
    timeout: 60_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.ifError(res.error);
  assert.equal(res.status, 0, res.stdout + res.stderr);
});
