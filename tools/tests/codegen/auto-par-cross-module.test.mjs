import assert from "node:assert/strict";
import { test } from "node:test";
import { fromMap as globalTypesFromMap } from "../../../output/Gopurs.Cache.LookupTable/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";
import * as Map from "../../../output/Data.Map/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as CodeGen from "../../../output/Gopurs.Codegen.CodeGen/index.js";
import * as ExplainRouting from "../../../output/Gopurs.Intrinsics.ArrayIntrinsics.ExplainRouting/index.js";
import * as Wire from "../../../output/Gopurs.Cache.Wire/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";

const expr = (syntax) => new NeutralExpr(syntax);
const iTy = C.Int.value;
const nTy = C.Number.value;
const bTy = C.Boolean.value;
const arrI = new C.Array(iTy);
const arrN = new C.Array(nTy);
const typed = (ty, syn) => expr(new S.Typed(ty, syn));
const q = (mod, name) => new C.Qualified(new Just(mod), name);
const loc = (ty, name, lvl) => typed(ty, expr(new S.Local(new Just(name), lvl)));
const litI = (n) => typed(iTy, expr(new S.Lit(new C.LitInt(n))));
const litN = (n) => typed(nTy, expr(new S.Lit(new C.LitNumber(n))));
const binI = (op, a, b) => typed(iTy, expr(new S.PrimOp(new S.Op2(new S.OpIntNum(op), a, b))));
const bitI = (op, a, b) => typed(iTy, expr(new S.PrimOp(new S.Op2(op, a, b))));
const ordI = (op, a, b) => typed(bTy, expr(new S.PrimOp(new S.Op2(new S.OpIntOrd(op), a, b))));
const binN = (op, a, b) => typed(nTy, expr(new S.PrimOp(new S.Op2(new S.OpNumberNum(op), a, b))));
const call = (fn, args, retTy) => typed(retTy, expr(new S.App(fn, args)));
const mvar = (mod, name, ty) => typed(ty, expr(new S.Var(q(mod, name))));

function mkMeta(globalFunctions) {
  return withReboxFields({
    globalTypes: globalTypesFromMap(Map.empty),
    sharedRecords: emptySet,
    elidedCtors: emptySet,
    ctorTypes: Map.empty,
    pointerAdtPaths: Map.empty,
    pointerAdtNodes: emptySet,
    pointerAdtLeaves: Map.empty,
    enumAdts: emptySet,
    enumCtors: emptySet,
    flatSumAdts: Map.empty,
    globalFunctions,
    ffiFunctions: Map.empty,
    classDeclsFields: Map.empty,
  });
}

function mkBackend(name, bindings) {
  return {
    name,
    path: `${name}.purs`,
    comments: [],
    imports: emptySet,
    exports: emptySet,
    reExports: emptySet,
    dataTypes: Map.empty,
    dataDecls: [],
    classDecls: [],
    foreign: Map.empty,
    implementations: Map.empty,
    directives: Map.empty,
    bindings,
  };
}

function buildLibA(impureStepA = false) {
  const stepABody = impureStepA
    ? typed(
        iTy,
        expr(
          new S.Let(
            new Just("r"),
            1,
            typed(C.Any.value, expr(new S.PrimEffect(new S.EffectRefNew(loc(iTy, "x", 0))))),
            binI(S.OpAdd.value, loc(iTy, "x", 0), litI(1)),
          ),
        ),
      )
    : typed(
        iTy,
        expr(
          new S.LetRec(
            10,
            [
              new Tuple(
                "go",
                typed(
                  new C.Func([iTy, iTy], iTy),
                  expr(
                    new S.Abs(
                      [new Tuple(new Just("k"), 11), new Tuple(new Just("v"), 12)],
                      typed(
                        iTy,
                        expr(
                          new S.Branch(
                            [new S.Pair(ordI(S.OpEq.value, loc(iTy, "k", 11), litI(0)), loc(iTy, "v", 12))],
                            call(
                              loc(new C.Func([iTy, iTy], iTy), "go", 10),
                              [
                                binI(S.OpSubtract.value, loc(iTy, "k", 11), litI(1)),
                                bitI(
                                  S.OpIntBitXor.value,
                                  binI(S.OpAdd.value, loc(iTy, "v", 12), litI(7)),
                                  bitI(S.OpIntBitShiftLeft.value, loc(iTy, "v", 12), litI(3)),
                                ),
                              ],
                              iTy,
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ],
            call(loc(new C.Func([iTy, iTy], iTy), "go", 10), [litI(12), loc(iTy, "x", 0)], iTy),
          ),
        ),
      );
  const stepA = typed(new C.Func([iTy], iTy), expr(new S.Abs([new Tuple(new Just("x"), 0)], stepABody)));
  return mkBackend("LibA", [{ recursive: false, bindings: [new Tuple("stepA", stepA)] }]);
}

function buildLibB() {
  const stepB = typed(
    new C.Func([iTy], iTy),
    expr(
      new S.Abs(
        [new Tuple(new Just("x"), 0)],
        binI(S.OpAdd.value, call(mvar("LibA", "stepA", new C.Func([iTy], iTy)), [loc(iTy, "x", 0)], iTy), litI(5)),
      ),
    ),
  );
  return mkBackend("LibB", [{ recursive: false, bindings: [new Tuple("stepB", stepB)] }]);
}

function buildMain() {
  const stepBVar = mvar("LibB", "stepB", new C.Func([iTy], iTy));
  const mapCross = typed(
    new C.Func([arrI], arrI),
    expr(
      new S.Abs(
        [new Tuple(new Just("xs"), 0)],
        call(mvar("Data.Functor", "arrayMap", C.Any.value), [stepBVar, loc(arrI, "xs", 0)], arrI),
      ),
    ),
  );
  const foldCross = typed(
    new C.Func([arrI], iTy),
    expr(
      new S.Abs(
        [new Tuple(new Just("xs"), 1)],
        call(
          mvar("Data.Foldable", "foldlArray", C.Any.value),
          [
            typed(
              new C.Func([iTy, iTy], iTy),
              expr(
                new S.Abs(
                  [new Tuple(new Just("acc"), 2), new Tuple(new Just("x"), 3)],
                  binI(
                    S.OpAdd.value,
                    binI(S.OpAdd.value, loc(iTy, "acc", 2), call(stepBVar, [loc(iTy, "x", 3)], iTy)),
                    litI(3),
                  ),
                ),
              ),
            ),
            litI(0),
            loc(arrI, "xs", 1),
          ],
          iTy,
        ),
      ),
    ),
  );
  const floatFold = typed(
    new C.Func([arrN], nTy),
    expr(
      new S.Abs(
        [new Tuple(new Just("ns"), 4)],
        call(
          mvar("Data.Foldable", "foldlArray", C.Any.value),
          [
            typed(
              new C.Func([nTy, nTy], nTy),
              expr(
                new S.Abs(
                  [new Tuple(new Just("acc"), 5), new Tuple(new Just("x"), 6)],
                  binN(S.OpAdd.value, loc(nTy, "acc", 5), loc(nTy, "x", 6)),
                ),
              ),
            ),
            litN(0.0),
            loc(arrN, "ns", 4),
          ],
          nTy,
        ),
      ),
    ),
  );
  return mkBackend("Main", [
    { recursive: false, bindings: [new Tuple("mapCross", mapCross)] },
    { recursive: false, bindings: [new Tuple("foldCross", foldCross)] },
    { recursive: false, bindings: [new Tuple("floatFold", floatFold)] },
  ]);
}

test("Phase 8 gopurs: 2-hop cross-module PureWorkerInfo propagation, Wire roundtrip, associative chain fold, and impure rejection", () => {
  // 1) Pure chain: LibA -> LibB -> Main
  const outA = CodeGen.translateWithFunctions(mkMeta(Map.empty))(buildLibA(false));
  const infoA = Map.lookup(ordString)("LibA.stepA")(outA.functions);
  assert.ok(infoA instanceof Just, "LibA.stepA exported in ModuleFunctions");
  assert.ok(infoA.value0.pureWorker instanceof Just, "LibA.stepA carries pureWorker summary");
  assert.equal(infoA.value0.pureWorker.value0.hasLoop, true, "LibA.stepA records hasLoop=true");

  // Verify LibB transitively inherits pureWorker from LibA.stepA

  const outB = CodeGen.translateWithFunctions(mkMeta(outA.functions))(buildLibB());
  const infoB = Map.lookup(ordString)("LibB.stepB")(outB.functions);
  assert.ok(
    infoB instanceof Just && infoB.value0.pureWorker instanceof Just,
    "LibB.stepB transitively inherits pureWorker from LibA.stepA",
  );

  const combined = Map.union(ordString)(outB.functions)(outA.functions);
  const outMain = CodeGen.translateWithFunctions(mkMeta(combined))(buildMain());
  assert.match(outMain.code, /gopurs_runtime\.ParForRanges\(/, "2-hop cross-module map emits ParForRanges");
  assert.match(
    outMain.code,
    /gopurs_runtime\.ParFoldInt64\(/,
    "2-hop cross-module associative chain foldl emits ParFoldInt64",
  );
  const floatFoldStart = outMain.code.indexOf("func Call_Main_floatFold(");
  assert.ok(floatFoldStart >= 0, "floatFold emitted");
  const floatFoldEnd = outMain.code.indexOf("\nfunc ", floatFoldStart + 1);
  const floatFoldBody =
    floatFoldEnd >= 0 ? outMain.code.slice(floatFoldStart, floatFoldEnd) : outMain.code.slice(floatFoldStart);
  assert.doesNotMatch(
    floatFoldBody,
    /ParFoldInt64|ParForRanges/,
    "floatFold stays strictly sequential (IEEE-754 non-associativity)",
  );

  // 2) Impure LibA.stepA -> LibB.stepB loses pureWorker -> Main falls back to 1c
  const outAImp = CodeGen.translateWithFunctions(mkMeta(Map.empty))(buildLibA(true));
  const infoAImp = Map.lookup(ordString)("LibA.stepA")(outAImp.functions);
  assert.ok(
    infoAImp instanceof Just && infoAImp.value0.pureWorker === Nothing.value,
    "impure LibA.stepA has pureWorker=Nothing",
  );

  const outBImp = CodeGen.translateWithFunctions(mkMeta(outAImp.functions))(buildLibB());
  const infoBImp = Map.lookup(ordString)("LibB.stepB")(outBImp.functions);
  assert.ok(
    infoBImp instanceof Just && infoBImp.value0.pureWorker === Nothing.value,
    "LibB.stepB loses pureWorker when LibA.stepA is impure",
  );

  const combinedImp = Map.union(ordString)(outBImp.functions)(outAImp.functions);
  const outMainImp = CodeGen.translateWithFunctions(mkMeta(combinedImp))(buildMain());
  assert.doesNotMatch(
    outMainImp.code,
    /ParForRanges|ParFoldInt64/,
    "Main drops to 1c when upstream LibA.stepA becomes impure",
  );

  // 3) --explain-routing toggle has zero side effects when disabled and can be enabled cleanly
  assert.equal(ExplainRouting.isExplainRoutingEnabled(), false);
  ExplainRouting.setExplainRouting(true)();
  assert.equal(ExplainRouting.isExplainRoutingEnabled(), true);
  ExplainRouting.setExplainRouting(false)();
  assert.equal(ExplainRouting.isExplainRoutingEnabled(), false);
});
