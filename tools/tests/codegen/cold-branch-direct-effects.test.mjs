import assert from "node:assert/strict";
import test from "node:test";
import * as Map from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { LocalReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { branch } from "../../../output/Gopurs.Codegen.ControlExprs/index.js";
import { StmtEmpty, flattenStmts } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { localId } from "../../../output/PureScript.Backend.Optimizer.FreeVars/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const expr = (syntax) => new TcoExpr(null, syntax);
const local = (name, level) => expr(new S.Local(new Just(name), level));
const int = (n) => expr(new S.Lit(new C.LitInt(n)));
const bool = (b) => expr(new S.Lit(new C.LitBoolean(b)));

test("ControlExprs refuses to outline cold branches referencing local directEffects helpers", () => {
  const helperKey = localId(new Just("pushOne"))(7);
  const helperGoName = "pushOne__direct_7";
  const argKey = localId(new Just("x"))(2);
  const stateRef = Ref.new({ declarations: [], globalId: 0, reboxPairs: emptySet })();
  const context = {
    metadata: withReboxFields({
      pointerAdtPaths: Map.empty,
      pointerAdtNodes: emptySet,
      pointerAdtLeaves: Map.empty,
      enumAdts: emptySet,
      enumCtors: emptySet,
      elidedCtors: emptySet,
      ctorTypes: Map.empty,
      classDeclsFields: Map.empty,
      globalTypes: Map.empty,
      globalFunctions: Map.empty,
    }),
    codegenStateRef: stateRef,
    depth: 0,
    modNameStr: "Probe",
    recVars: [],
    moduleFunctions: Map.empty,
    liftedLocals: Map.empty,
    inlineLoops: Map.empty,
    directEffects: Map.insert(ordString)(helperGoName)({
      reference: new LocalReference("Exec_Probe_pushOne"),
      arity: 1,
      fArgs: [Go.TypeInt64.value],
      fRet: Go.TypeInt64.value,
      captures: [],
      captureKeys: [],
      inlineBody: Nothing.value,
    })(Map.empty),
    bound: Map.insert(ordString)(helperKey)({ name: helperGoName, goType: Go.TypeValue.value })(
      Map.insert(ordString)(argKey)({ name: "x_2", goType: Go.TypeInt64.value })(Map.empty),
    ),
    localExprTypes: Map.empty,
    tcoIdent: Nothing.value,
    loopCtx: [],
    options: { isTail: false, inEffectBlock: false },
    mbExpectedExprType: Nothing.value,
    mbExpectedGoType: Nothing.value,
  };

  const translate = (ctx) => (nextId) => (node) => {
    const syn = node.value1;
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitBoolean) {
      return { stmts: StmtEmpty.value, expr: Go.rawGo(String(syn.value0.value0)), exprType: Go.TypeBool.value, nextId };
    }
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitInt) {
      return { stmts: StmtEmpty.value, expr: new Go.GoInt(syn.value0.value0), exprType: Go.TypeInt64.value, nextId };
    }
    if (syn instanceof S.App) {
      return {
        stmts: StmtEmpty.value,
        expr: Go.rawGo("Exec_Probe_pushOne(x_2)"),
        exprType: Go.TypeInt64.value,
        nextId,
      };
    }
    return { stmts: StmtEmpty.value, expr: new Go.GoVar("x_2"), exprType: Go.TypeInt64.value, nextId };
  };

  const branches = [new S.Pair(bool(true), int(0))];
  const fallback = expr(new S.App(local("pushOne", 7), [local("x", 2)]));
  const res = branch(translate)(context)(0)(branches)(fallback);
  const state = Ref.read(stateRef)();
  assert.equal(state.declarations.length, 0, "branch capturing a directEffects helper must not be outlined");
  const rendered = flattenStmts(res.stmts).map(printGoExpr).join("\n");
  assert.doesNotMatch(
    rendered,
    /pushOne__direct_7/,
    "must never emit undefined boxed local var for directEffects helper",
  );
  assert.doesNotMatch(rendered, /___gopurs_cold_branch_/);
});

test("ControlExprs does not outline effectful early-exit branches or STRef/STArray fallbacks", () => {
  const makeBaseCtx = (stateRef, bound, localExprTypes) => ({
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
    codegenStateRef: stateRef,
    depth: 0,
    modNameStr: "ProbeWhile",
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
    mbExpectedGoType: new Just(Go.TypeBool.value),
  });

  const translate = (_ctx) => (nextId) => (node) => {
    const syn = node.value1;
    if (syn instanceof S.Lit && syn.value0 instanceof C.LitBoolean) {
      return { stmts: StmtEmpty.value, expr: Go.rawGo(String(syn.value0.value0)), exprType: Go.TypeBool.value, nextId };
    }
    if (syn instanceof S.EffectPure) {
      return { stmts: StmtEmpty.value, expr: Go.rawGo("false"), exprType: Go.TypeBool.value, nextId };
    }
    return {
      stmts: StmtEmpty.value,
      expr: Go.rawGo("gopurs_runtime.ReadSTRef(posRef_4).IntVal < endPos_1"),
      exprType: Go.TypeBool.value,
      nextId,
    };
  };

  // Case 1: ST.while condition `if stopped then pure false else (p <- read posRef; pure (p < endPos))`
  {
    const posKey = localId(new Just("posRef"))(4);
    const endKey = localId(new Just("endPos"))(1);
    const stateRef = Ref.new({ declarations: [], globalId: 0, reboxPairs: emptySet })();
    const bound = Map.insert(ordString)(posKey)({ name: "posRef_4", goType: Go.TypeValue.value })(
      Map.insert(ordString)(endKey)({ name: "endPos_1", goType: Go.TypeInt64.value })(Map.empty),
    );
    const localExprTypes = Map.insert(ordString)(posKey)(
      new C.ADT("Control.Monad.ST.Internal.STRef", [], [C.Any.value, C.Int.value]),
    )(Map.empty);
    const ctx = makeBaseCtx(stateRef, bound, localExprTypes);
    const branches = [new S.Pair(bool(true), expr(new S.EffectPure(bool(false))))];
    const fallback = expr(
      new S.EffectBind(
        new Just("p"),
        7,
        expr(new S.PrimEffect(new S.EffectRefRead(local("posRef", 4)))),
        expr(new S.EffectPure(local("endPos", 1))),
      ),
    );
    const res = branch(translate)(ctx)(0)(branches)(fallback);
    const state = Ref.read(stateRef)();
    assert.equal(state.declarations.length, 0, "ST.while condition fallback must not be outlined");
    const rendered = flattenStmts(res.stmts).map(printGoExpr).join("\n");
    assert.doesNotMatch(rendered, /___gopurs_cold_branch_/);
  }

  // Case 2: Fallback capturing a mutable STArray handle (even without PrimEffect, via localExprTypes)
  {
    const arrKey = localId(new Just("buf"))(3);
    const stateRef = Ref.new({ declarations: [], globalId: 0, reboxPairs: emptySet })();
    const bound = Map.insert(ordString)(arrKey)({ name: "buf_3", goType: Go.TypeValue.value })(Map.empty);
    const localExprTypes = Map.insert(ordString)(arrKey)(
      new C.ADT("Data.Array.ST.STArray", [], [C.Any.value, C.Int.value]),
    )(Map.empty);
    const ctx = makeBaseCtx(stateRef, bound, localExprTypes);
    const branches = [new S.Pair(bool(true), bool(false))];
    const fallback = expr(
      new S.App(expr(new S.Var(new C.Qualified(new Just("Other"), "touchBuf"))), [local("buf", 3)]),
    );
    const res = branch(translate)(ctx)(0)(branches)(fallback);
    const state = Ref.read(stateRef)();
    assert.equal(state.declarations.length, 0, "branch capturing an STArray handle must not be outlined");
    const rendered = flattenStmts(res.stmts).map(printGoExpr).join("\n");
    assert.doesNotMatch(rendered, /___gopurs_cold_branch_/);
  }

  // Case 3: Pure cold branch with literal fast path and heavy pure fallback MUST still outline
  {
    const endKey = localId(new Just("endPos"))(1);
    const stateRef = Ref.new({ declarations: [], globalId: 0, reboxPairs: emptySet })();
    const bound = Map.insert(ordString)(endKey)({ name: "endPos_1", goType: Go.TypeInt64.value })(Map.empty);
    const ctx = makeBaseCtx(stateRef, bound, Map.empty);
    const branches = [new S.Pair(bool(true), bool(false))];
    const fallback = expr(
      new S.App(expr(new S.Var(new C.Qualified(new Just("Other"), "pureHeavy"))), [local("endPos", 1)]),
    );
    branch(translate)(ctx)(0)(branches)(fallback);
    const state = Ref.read(stateRef)();
    assert.equal(state.declarations.length, 1, "legitimate pure cold branch should still be outlined");
  }
});
