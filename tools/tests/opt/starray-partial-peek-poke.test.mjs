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
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { localId } from "../../../output/PureScript.Backend.Optimizer.FreeVars/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const expr = (syntax) => new TcoExpr(null, syntax);
const local = (name, level) => expr(new S.Local(new Just(name), level));
const qualVar = (modName, name) => expr(new S.Var(new C.Qualified(new Just(modName), name)));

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
  modNameStr: "PartialProbe",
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

test("Data.Array.ST.Partial.peekImpl and pokeImpl lower directly across scalar, String, and Record STArrays and hoist in STArrayLoops", (t) => {
  const arrKey = localId(new Just("arr"))(1);
  const idxKey = localId(new Just("idx"))(2);
  const valKey = localId(new Just("val"))(3);
  const cases = [
    {
      label: "Int",
      elemTy: C.Int.value,
      goTy: Go.TypeInt64.value,
      peekRe: /STArrayInt32s[\s\S]*STArrayInts[\s\S]*STArrayPartialPeekIntSlow/,
      pokeRe: /STArrayInt32s[\s\S]*STArrayInts[\s\S]*STArrayPokeIntSlow/,
    },
    {
      label: "Number",
      elemTy: C.Number.value,
      goTy: Go.TypeFloat64.value,
      peekRe: /STArrayFloats[\s\S]*STArrayPartialPeekFloatSlow/,
      pokeRe: /STArrayFloats[\s\S]*STArrayPokeFloatSlow/,
    },
    {
      label: "Boolean",
      elemTy: C.Boolean.value,
      goTy: Go.TypeBool.value,
      peekRe: /STArrayBools[\s\S]*STArrayPartialPeekBoolSlow/,
      pokeRe: /STArrayBools[\s\S]*STArrayPokeBoolSlow/,
    },
    {
      label: "String",
      elemTy: C.String.value,
      goTy: Go.TypeString.value,
      peekRe: /STArrayStrs[\s\S]*STArrayPartialPeekStringSlow/,
      pokeRe: /STArrayStrs[\s\S]*STArrayPokeStringSlow/,
    },
  ];

  const peekFn = qualVar("Data.Array.ST.Partial", "peekImpl");
  const pokeFn = qualVar("Data.Array.ST.Partial", "pokeImpl");

  for (const tc of cases) {
    const localExprTypes = Map.insert(ordString)(arrKey)(
      new C.ADT("Data.Array.ST.STArray", [], [C.Any.value, tc.elemTy]),
    )(Map.empty);
    const bound = Map.insert(ordString)(arrKey)({ name: "arr_1", goType: Go.TypeValue.value })(
      Map.insert(ordString)(idxKey)({ name: "idx_2", goType: Go.TypeInt64.value })(
        Map.insert(ordString)(valKey)({ name: "val_3", goType: tc.goTy })(Map.empty),
      ),
    );
    const ctx = makeCtx(localExprTypes, bound);
    const tr = mkTranslate({
      [arrKey]: { name: "arr_1", goType: Go.TypeValue.value },
      [idxKey]: { name: "idx_2", goType: Go.TypeInt64.value },
      [valKey]: { name: "val_3", goType: tc.goTy },
    });

    const peekRes = STArray.emitEffectST(tr)(ctx)(10)(peekFn)([local("idx", 2), local("arr", 1)]);
    assert.ok(peekRes instanceof Just, `${tc.label}: peekImpl must lower directly`);
    assert.equal(Go.goTypeToStr(peekRes.value0.exprType), Go.goTypeToStr(tc.goTy));
    const peekCode = flattenStmts(peekRes.value0.stmts).map(printGoExpr).join("\n");
    assert.match(peekCode, tc.peekRe, `${tc.label}: peekImpl generated unexpected code:\n${peekCode}`);
    assert.doesNotMatch(peekCode, /UncurriedApp/);

    const pokeRes = STArray.emitEffectST(tr)(ctx)(20)(pokeFn)([local("idx", 2), local("val", 3), local("arr", 1)]);
    assert.ok(pokeRes instanceof Just, `${tc.label}: pokeImpl must lower directly`);
    const pokeCode = flattenStmts(pokeRes.value0.stmts).map(printGoExpr).join("\n");
    assert.match(pokeCode, tc.pokeRe, `${tc.label}: pokeImpl generated unexpected code:\n${pokeCode}`);
    assert.doesNotMatch(pokeCode, /UncurriedApp/);
  }

  // Verify STArrayLoops hoists and eliminates STArrayPartialPeekIntSlow inside a loop.
  const localExprTypesInt = Map.insert(ordString)(arrKey)(
    new C.ADT("Data.Array.ST.STArray", [], [C.Any.value, C.Int.value]),
  )(Map.empty);
  const boundInt = Map.insert(ordString)(arrKey)({ name: "tbl_0", goType: Go.TypeValue.value })(
    Map.insert(ordString)(idxKey)({ name: "i_loop", goType: Go.TypeInt64.value })(
      Map.insert(ordString)(valKey)({ name: "next_v", goType: Go.TypeInt64.value })(Map.empty),
    ),
  );
  const ctxInt = makeCtx(localExprTypesInt, boundInt);
  const trInt = mkTranslate({
    [arrKey]: { name: "tbl_0", goType: Go.TypeValue.value },
    [idxKey]: { name: "i_loop", goType: Go.TypeInt64.value },
    [valKey]: { name: "next_v", goType: Go.TypeInt64.value },
  });
  const peekInt = STArray.emitEffectST(trInt)(ctxInt)(1)(peekFn)([local("idx", 2), local("arr", 1)]).value0;
  const pokeInt = STArray.emitEffectST(trInt)(ctxInt)(10)(pokeFn)([
    local("idx", 2),
    local("val", 3),
    local("arr", 1),
  ]).value0;

  const loopFn = new Go.GoFunctionDecl({
    name: generated("PartialProbe")("Call_PartialProbe_bumpAll"),
    params: [new Tuple("n_0", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "tbl_0",
        new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "STArrayReplicateInt"), [
          new Go.GoVar("n_0"),
          new Go.GoInt(5),
        ]),
      ),
      Go.rawGo("var sum int64"),
      new Go.GoForRange("i_loop := int64(0); i_loop < n_0; i_loop++", [
        ...flattenStmts(peekInt.stmts),
        new Go.GoAssign("next_v", new Go.GoBinOp("+", peekInt.expr, new Go.GoInt(1))),
        ...flattenStmts(pokeInt.stmts),
        new Go.GoMutate("sum", new Go.GoBinOp("+", new Go.GoVar("sum"), new Go.GoVar("next_v"))),
      ]),
      new Go.GoReturn(new Go.GoVar("sum")),
    ]),
  });

  const optimized = STArrayLoops.optimizeDecls("PartialProbe")([loopFn]);
  const code = printGoDecl(optimized[0]);
  assert.match(code, /MakeSliceInt(32|64)/, `expected SliceParams specialization to raw int slice:\n${code}`);
  assert.doesNotMatch(
    code,
    /STArrayPartialPeekIntSlow/,
    `expected slow fallback stripped after specialization:\n${code}`,
  );
  assert.doesNotMatch(
    code,
    /STArrayPokeIntSlow/,
    `expected slow poke fallback stripped after specialization:\n${code}`,
  );

  const dir = mkdtempSync(join(tmpdir(), "gopurs-starray-partial-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module partialtest\n\ngo 1.24\n");
  writeFileSync(join(dir, "gopurs_runtime", "runtime.go"), runtimeGoCode);
  writeFileSync(
    join(dir, "main.go"),
    `package main

import (
\t"fmt"
\tgopurs_runtime "partialtest/gopurs_runtime"
)

${code}

func main() {
\tif got := Call_PartialProbe_bumpAll(16); got != 96 {
\t\tpanic(fmt.Sprintf("bumpAll(16) = %d, want 96", got))
\t}
\tfmt.Println("starray partial ok")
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
  assert.equal(res.stdout.trim(), "starray partial ok");
});
