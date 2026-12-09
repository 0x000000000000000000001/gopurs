import assert from "node:assert/strict";
import test from "node:test";
import { empty as emptyMap } from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import { optimize } from "../../../output/Gopurs.Opt.Fusion.CatamorphismFusion/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";

const int = C.Int.value;
const bool = C.Boolean.value;
const str = C.String.value;
const modName = "CataProbe";
const exprTy = new C.ADT(`${modName}.Expr`, [modName, "Expr"], []);
const eitherInt = (a) => new C.ADT("Data.Either.Either", ["Data", "Either", "Either"], [int, a]);
const tupleInt = (a) => new C.ADT("Data.Tuple.Tuple", ["Data", "Tuple", "Tuple"], [int, a]);
const maybeOf = (a) => new C.ADT("Data.Maybe.Maybe", ["Data", "Maybe", "Maybe"], [a]);

const expr = (syntax) => new NeutralExpr(syntax);
const typed = (ty, value) => expr(new S.Typed(ty, value));
const integer = (n) => typed(int, expr(new S.Lit(new C.LitInt(n))));
const local = (name, level, ty) => typed(ty, expr(new S.Local(new Just(name), level)));
const qualified = (module, name) => new C.Qualified(new Just(module), name);
const variable = (module, name, ty) =>
  ty ? typed(ty, expr(new S.Var(qualified(module, name)))) : expr(new S.Var(qualified(module, name)));
const apply = (ty, fn, ...args) => typed(ty, expr(new S.App(fn, args)));
const lambda = (ty, args, body) =>
  typed(
    ty,
    expr(
      new S.Abs(
        args.map(([name, level]) => new Tuple(new Just(name), level)),
        body,
      ),
    ),
  );
const numOp = (op, a, b) => typed(int, expr(new S.PrimOp(new S.Op2(new S.OpIntNum(op), a, b))));
const ordOp = (op, a, b) => typed(bool, expr(new S.PrimOp(new S.Op2(new S.OpIntOrd(op), a, b))));
const isTag = (mod, ctor, src) => typed(bool, expr(new S.PrimOp(new S.Op1(new S.OpIsTag(qualified(mod, ctor)), src))));
const getField = (ty, mod, kind, typeName, ctor, idx, src) =>
  typed(
    ty,
    expr(new S.Accessor(src, new S.GetCtorField(qualified(mod, ctor), kind, typeName, ctor, `value${idx}`, idx))),
  );

const litCtor = (n) =>
  typed(
    exprTy,
    expr(new S.CtorSaturated(qualified(modName, "Lit"), C.SumType.value, "Expr", "Lit", [new Tuple("value0", n)])),
  );
const addCtor = (l, r) =>
  typed(
    exprTy,
    expr(
      new S.CtorSaturated(qualified(modName, "Add"), C.SumType.value, "Expr", "Add", [
        new Tuple("value0", l),
        new Tuple("value1", r),
      ]),
    ),
  );
const rightCtor = (ty, v) =>
  typed(
    ty,
    expr(
      new S.CtorSaturated(qualified("Data.Either", "Right"), C.SumType.value, "Either", "Right", [
        new Tuple("value0", v),
      ]),
    ),
  );
const leftCtor = (ty, v) =>
  typed(
    ty,
    expr(
      new S.CtorSaturated(qualified("Data.Either", "Left"), C.SumType.value, "Either", "Left", [
        new Tuple("value0", v),
      ]),
    ),
  );
const tupleCtor = (ty, a, b) =>
  typed(
    ty,
    expr(
      new S.CtorSaturated(qualified("Data.Tuple", "Tuple"), C.ProductType.value, "Tuple", "Tuple", [
        new Tuple("value0", a),
        new Tuple("value1", b),
      ]),
    ),
  );

function containsQualified(node, targetMod, targetName) {
  if (!node || typeof node !== "object") return false;
  if (node instanceof NeutralExpr) return containsQualified(node.value0, targetMod, targetName);
  if (node instanceof S.Var) {
    const q = node.value0;
    return q.value0 instanceof Just && q.value0.value0 === targetMod && q.value1 === targetName;
  }
  if (node instanceof S.CtorSaturated) {
    const q = node.value0;
    if (q.value0 instanceof Just && q.value0.value0 === targetMod && q.value1 === targetName) return true;
  }
  if (Array.isArray(node)) return node.some((x) => containsQualified(x, targetMod, targetName));
  return Object.values(node).some((v) => containsQualified(v, targetMod, targetName));
}

function makeEval({ partialOp = false } = {}) {
  const e = local("e", 0, exprTy);
  const evalTy = new C.Func([exprTy], int);
  const evalVar = variable(modName, "evalExpr", evalTy);
  const litBranch = new S.Pair(isTag(modName, "Lit", e), getField(int, modName, C.SumType.value, "Expr", "Lit", 0, e));
  const lField = getField(exprTy, modName, C.SumType.value, "Expr", "Add", 0, e);
  const rField = getField(exprTy, modName, C.SumType.value, "Expr", "Add", 1, e);
  const addOp = partialOp ? S.OpDivide.value : S.OpAdd.value;
  const addBranch = new S.Pair(
    isTag(modName, "Add", e),
    numOp(addOp, apply(int, evalVar, lField), apply(int, evalVar, rField)),
  );
  return lambda(
    evalTy,
    [["e", 0]],
    typed(int, expr(new S.Branch([litBranch, addBranch], expr(new S.Fail("exhausted"))))),
  );
}

function buildModule({
  partialConsumer = false,
  inspectInProducer = false,
  effectInProducer = false,
  escapeAst = false,
  directComposition = false,
} = {}) {
  const evalExpr = makeEval({ partialOp: partialConsumer });
  const parserRet = eitherInt(tupleInt(exprTy));
  const parserFnTy = new C.Func([str, int], parserRet);

  // Mutually recursive pair: `exprP` <-> `atomP`, with a local `LetRec rest` in `exprP`,
  // wrapped by `runParser :: String -> Either Int Expr`.
  const sA = local("s", 1, str);
  const iA = local("i", 2, int);
  const exprPVar = variable(modName, "exprP", parserFnTy);
  const atomPVar = variable(modName, "atomP", parserFnTy);

  const atomCall = apply(parserRet, exprPVar, sA, numOp(S.OpAdd.value, iA, integer(1)));
  const litRet = rightCtor(parserRet, tupleCtor(tupleInt(exprTy), numOp(S.OpAdd.value, iA, integer(1)), litCtor(iA)));
  let atomBody = typed(
    parserRet,
    expr(new S.Branch([new S.Pair(ordOp(S.OpGt.value, iA, integer(0)), atomCall)], litRet)),
  );
  if (effectInProducer) {
    atomBody = typed(parserRet, expr(new S.EffectPure(atomBody)));
  }
  const atomP = lambda(
    parserFnTy,
    [
      ["s", 1],
      ["i", 2],
    ],
    atomBody,
  );

  const sE = local("s", 10, str);
  const iE = local("i", 11, int);
  const firstRes = local("r0", 12, parserRet);
  const restTy = new C.Func([exprTy, str, int], parserRet);
  const restRef = local("rest", 13, restTy);
  const lhs = local("lhs", 14, exprTy);
  const sR = local("s", 15, str);
  const iR = local("i", 16, int);
  const rhsRes = local("r1", 17, parserRet);

  const nextLhs = inspectInProducer
    ? typed(
        exprTy,
        expr(
          new S.Branch(
            [new S.Pair(isTag(modName, "Lit", lhs), lhs)],
            addCtor(
              lhs,
              getField(
                exprTy,
                "Data.Tuple",
                C.ProductType.value,
                "Tuple",
                "Tuple",
                1,
                getField(tupleInt(exprTy), "Data.Either", C.SumType.value, "Either", "Right", 0, rhsRes),
              ),
            ),
          ),
        ),
      )
    : addCtor(
        lhs,
        getField(
          exprTy,
          "Data.Tuple",
          C.ProductType.value,
          "Tuple",
          "Tuple",
          1,
          getField(tupleInt(exprTy), "Data.Either", C.SumType.value, "Either", "Right", 0, rhsRes),
        ),
      );

  const restBody = typed(
    parserRet,
    expr(
      new S.Branch(
        [
          new S.Pair(
            ordOp(S.OpLt.value, iR, integer(5)),
            typed(
              parserRet,
              expr(
                new S.Let(
                  new Just("r1"),
                  17,
                  apply(parserRet, atomPVar, sR, numOp(S.OpAdd.value, iR, integer(1))),
                  typed(
                    parserRet,
                    expr(
                      new S.Branch(
                        [
                          new S.Pair(
                            isTag("Data.Either", "Right", rhsRes),
                            apply(
                              parserRet,
                              restRef,
                              nextLhs,
                              sR,
                              getField(
                                int,
                                "Data.Tuple",
                                C.ProductType.value,
                                "Tuple",
                                "Tuple",
                                0,
                                getField(
                                  tupleInt(exprTy),
                                  "Data.Either",
                                  C.SumType.value,
                                  "Either",
                                  "Right",
                                  0,
                                  rhsRes,
                                ),
                              ),
                            ),
                          ),
                        ],
                        rightCtor(parserRet, tupleCtor(tupleInt(exprTy), iR, lhs)),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ],
        rightCtor(parserRet, tupleCtor(tupleInt(exprTy), iR, lhs)),
      ),
    ),
  );
  const restAbs = lambda(
    restTy,
    [
      ["lhs", 14],
      ["s", 15],
      ["i", 16],
    ],
    restBody,
  );
  const firstTuple = getField(tupleInt(exprTy), "Data.Either", C.SumType.value, "Either", "Right", 0, firstRes);
  const exprBody = typed(
    parserRet,
    expr(
      new S.Let(
        new Just("r0"),
        12,
        apply(parserRet, atomPVar, sE, iE),
        typed(
          parserRet,
          expr(
            new S.Branch(
              [
                new S.Pair(
                  isTag("Data.Either", "Right", firstRes),
                  typed(
                    parserRet,
                    expr(
                      new S.LetRec(
                        13,
                        [new Tuple("rest", restAbs)],
                        apply(
                          parserRet,
                          restRef,
                          getField(exprTy, "Data.Tuple", C.ProductType.value, "Tuple", "Tuple", 1, firstTuple),
                          sE,
                          getField(int, "Data.Tuple", C.ProductType.value, "Tuple", "Tuple", 0, firstTuple),
                        ),
                      ),
                    ),
                  ),
                ),
              ],
              firstRes,
            ),
          ),
        ),
      ),
    ),
  );
  const exprP = lambda(
    parserFnTy,
    [
      ["s", 10],
      ["i", 11],
    ],
    exprBody,
  );

  // Wrapper `runParser :: String -> Either Int Expr`
  const runRet = eitherInt(exprTy);
  const runTy = new C.Func([str], runRet);
  const sRun = local("s", 20, str);
  const pRes = local("p", 21, parserRet);
  const runBody = typed(
    runRet,
    expr(
      new S.Let(
        new Just("p"),
        21,
        apply(parserRet, exprPVar, sRun, integer(0)),
        typed(
          runRet,
          expr(
            new S.Branch(
              [
                new S.Pair(
                  isTag("Data.Either", "Right", pRes),
                  rightCtor(
                    runRet,
                    getField(
                      exprTy,
                      "Data.Tuple",
                      C.ProductType.value,
                      "Tuple",
                      "Tuple",
                      1,
                      getField(tupleInt(exprTy), "Data.Either", C.SumType.value, "Either", "Right", 0, pRes),
                    ),
                  ),
                ),
              ],
              leftCtor(runRet, getField(int, "Data.Either", C.SumType.value, "Either", "Left", 0, pRes)),
            ),
          ),
        ),
      ),
    ),
  );
  const runParser = lambda(runTy, [["s", 20]], runBody);

  // Direct tree builder `mkTree :: Int -> Expr`
  const mkTreeTy = new C.Func([int], exprTy);
  const nM = local("n", 25, int);
  const mkTreeVar = variable(modName, "mkTree", mkTreeTy);
  const mkTree = lambda(
    mkTreeTy,
    [["n", 25]],
    typed(
      exprTy,
      expr(
        new S.Branch(
          [new S.Pair(ordOp(S.OpLte.value, nM, integer(0)), litCtor(integer(1)))],
          addCtor(apply(exprTy, mkTreeVar, numOp(S.OpSubtract.value, nM, integer(1))), litCtor(nM)),
        ),
      ),
    ),
  );

  // Caller `main`
  const evalVar = variable(modName, "evalExpr", new C.Func([exprTy], int));
  const sMain = local("s", 30, str);
  const resMain = local("res", 31, runRet);
  const astMain = local("ast", 32, exprTy);
  let mainExpr;
  if (directComposition) {
    mainExpr = lambda(
      new C.Func([int], int),
      [["n", 30]],
      apply(int, evalVar, apply(exprTy, mkTreeVar, local("n", 30, int))),
    );
  } else {
    const rightArm = escapeAst
      ? typed(
          int,
          expr(
            new S.Let(
              new Just("ast"),
              32,
              getField(exprTy, "Data.Either", C.SumType.value, "Either", "Right", 0, resMain),
              numOp(S.OpAdd.value, apply(int, evalVar, astMain), apply(int, variable("Other", "inspect"), astMain)),
            ),
          ),
        )
      : typed(
          int,
          expr(
            new S.Let(
              new Just("ast"),
              32,
              getField(exprTy, "Data.Either", C.SumType.value, "Either", "Right", 0, resMain),
              numOp(S.OpAdd.value, apply(int, evalVar, astMain), integer(7)),
            ),
          ),
        );
    mainExpr = lambda(
      new C.Func([str], int),
      [["s", 30]],
      typed(
        int,
        expr(
          new S.Let(
            new Just("res"),
            31,
            apply(runRet, variable(modName, "runParser", runTy), sMain),
            typed(int, expr(new S.Branch([new S.Pair(isTag("Data.Either", "Right", resMain), rightArm)], integer(-1)))),
          ),
        ),
      ),
    );
  }

  return {
    name: modName,
    imports: emptySet,
    exports: emptySet,
    reexports: emptyMap,
    foreign: emptyMap,
    dataDecls: [
      {
        name: "Expr",
        vars: [],
        constructors: [
          { name: "Lit", fields: [int] },
          { name: "Add", fields: [exprTy, exprTy] },
        ],
      },
    ],
    bindings: [
      { recursive: true, bindings: [new Tuple("evalExpr", evalExpr)] },
      { recursive: true, bindings: [new Tuple("atomP", atomP), new Tuple("exprP", exprP)] },
      { recursive: false, bindings: [new Tuple("runParser", runParser)] },
      { recursive: true, bindings: [new Tuple("mkTree", mkTree)] },
      { recursive: false, bindings: [new Tuple("main", mainExpr)] },
    ],
  };
}

test("CatamorphismFusion deforests mutually recursive Either/Tuple wrapper producers and direct producers", () => {
  const mod = buildModule();
  const out = optimize(mod);
  const allBinds = out.bindings.flatMap((g) => g.bindings);
  const names = allBinds.map((b) => b.value0);

  assert.ok(
    names.some((n) => n.startsWith("runParser__gopurs_cata_")),
    `expected fused runParser worker, got ${names}`,
  );
  assert.ok(
    names.some((n) => n.startsWith("exprP__gopurs_cata_")),
    `expected fused exprP worker, got ${names}`,
  );
  assert.ok(
    names.some((n) => n.startsWith("atomP__gopurs_cata_")),
    `expected fused atomP worker, got ${names}`,
  );
  // Unreachable mkTree worker should not be emitted for wrapper call site
  assert.ok(
    !names.some((n) => n.startsWith("mkTree__gopurs_cata_")),
    "unreachable producer worker must not be emitted",
  );

  // Fused workers must construct zero Expr constructors and never call evalExpr
  for (const b of allBinds.filter((x) => x.value0.includes("__gopurs_cata_"))) {
    assert.equal(containsQualified(b.value1, modName, "Lit"), false, `${b.value0} must not allocate Lit`);
    assert.equal(containsQualified(b.value1, modName, "Add"), false, `${b.value0} must not allocate Add`);
    assert.equal(containsQualified(b.value1, modName, "evalExpr"), false, `${b.value0} must not call evalExpr`);
  }

  // `main` must call the fused runParser and no longer call evalExpr
  const mainBind = allBinds.find((b) => b.value0 === "main");
  assert.equal(containsQualified(mainBind.value1, modName, "evalExpr"), false, "main must drop evalExpr call");
  assert.equal(containsQualified(mainBind.value1, modName, "runParser"), false, "main must rewrite runParser call");

  // Direct composition `evalExpr (mkTree n)` also fuses
  const directOut = optimize(buildModule({ directComposition: true }));
  const directNames = directOut.bindings.flatMap((g) => g.bindings).map((b) => b.value0);
  assert.ok(
    directNames.some((n) => n.startsWith("mkTree__gopurs_cata_")),
    "direct composition must fuse mkTree",
  );
  const directMain = directOut.bindings.flatMap((g) => g.bindings).find((b) => b.value0 === "main");
  assert.equal(containsQualified(directMain.value1, modName, "evalExpr"), false);
});

test("CatamorphismFusion fails closed on partial consumer, producer inspection, effects, and escaping ADT payloads", () => {
  for (const opts of [
    { partialConsumer: true },
    { inspectInProducer: true },
    { effectInProducer: true },
    { escapeAst: true },
  ]) {
    const mod = buildModule(opts);
    const out = optimize(mod);
    const names = out.bindings.flatMap((g) => g.bindings).map((b) => b.value0);
    assert.ok(
      !names.some((n) => n.includes("__gopurs_cata_")),
      `must fail closed for ${JSON.stringify(opts)}, got ${names}`,
    );
  }
});

test("CatamorphismFusion strips dead params, refines polymorphic LetRec return types, collapses Right/Left identity lets, and inlines single-use Tuple-in-Right", () => {
  const evalExpr = makeEval();
  const parserRet = eitherInt(tupleInt(exprTy));
  const polyRet = eitherInt(tupleInt(new C.TypeVar("a")));
  const natRet = eitherInt(tupleInt(int));
  const natTy = new C.Func([str, int], natRet);
  const deadParamTy = new C.Func([str, int], parserRet); // unused param mentioning Expr!
  const workerTy = new C.Func([deadParamTy, str, int], parserRet);

  const sP = local("s", 1, str);
  const iP = local("i", 2, int);
  const vNat = local("v", 3, natRet);
  const natCall = apply(natRet, variable("Ext", "natP", natTy), sP, iP);
  const tupNat = getField(tupleInt(int), "Data.Either", C.SumType.value, "Either", "Right", 0, vNat);
  const rightIdentityArm = rightCtor(
    parserRet,
    tupleCtor(
      tupleInt(exprTy),
      getField(int, "Data.Tuple", C.ProductType.value, "Tuple", "Tuple", 0, tupNat),
      litCtor(getField(int, "Data.Tuple", C.ProductType.value, "Tuple", "Tuple", 1, tupNat)),
    ),
  );
  const leftIdentityArm = leftCtor(parserRet, getField(int, "Data.Either", C.SumType.value, "Either", "Left", 0, vNat));
  const identityLet = typed(
    parserRet,
    expr(
      new S.Let(
        new Just("v"),
        3,
        natCall,
        typed(
          parserRet,
          expr(new S.Branch([new S.Pair(isTag("Data.Either", "Right", vNat), rightIdentityArm)], leftIdentityArm)),
        ),
      ),
    ),
  );

  // Polymorphic LetRec `rest` whose return slot is TypeVar 'a' and tail-called from body,
  // plus single-use `let t = Tuple i lhs in Right t`.
  const restPolyTy = new C.Func([exprTy, str, int], polyRet);
  const restRef = local("rest", 4, restPolyTy);
  const lhs = local("lhs", 5, exprTy);
  const sR = local("s", 6, str);
  const iR = local("i", 7, int);
  const tRef = local("t", 8, tupleInt(exprTy));
  const inlineTupleLet = typed(
    polyRet,
    expr(new S.Let(new Just("t"), 8, tupleCtor(tupleInt(new C.TypeVar("a")), iR, lhs), rightCtor(polyRet, tRef))),
  );
  const restAbs = lambda(
    restPolyTy,
    [
      ["lhs", 5],
      ["s", 6],
      ["i", 7],
    ],
    typed(
      polyRet,
      expr(
        new S.Branch(
          [
            new S.Pair(
              ordOp(S.OpLt.value, iR, integer(2)),
              apply(polyRet, restRef, addCtor(lhs, litCtor(iR)), sR, numOp(S.OpAdd.value, iR, integer(1))),
            ),
          ],
          inlineTupleLet,
        ),
      ),
    ),
  );

  const workerBody = typed(
    parserRet,
    expr(
      new S.Branch(
        [new S.Pair(ordOp(S.OpEq.value, iP, integer(0)), identityLet)],
        typed(
          parserRet,
          expr(new S.LetRec(4, [new Tuple("rest", restAbs)], apply(parserRet, restRef, litCtor(iP), sP, iP))),
        ),
      ),
    ),
  );
  const parseExpr = lambda(
    workerTy,
    [
      ["_unused", 0],
      ["s", 1],
      ["i", 2],
    ],
    workerBody,
  );

  const evalVar = variable(modName, "evalExpr", new C.Func([exprTy], int));
  const sMain = local("s", 30, str);
  const resMain = local("res", 31, parserRet);
  const resTup = getField(tupleInt(exprTy), "Data.Either", C.SumType.value, "Either", "Right", 0, resMain);
  const astMain = local("ast", 32, exprTy);
  const mainExpr = lambda(
    new C.Func([str], int),
    [["s", 30]],
    typed(
      int,
      expr(
        new S.Let(
          new Just("res"),
          31,
          apply(
            parserRet,
            variable(modName, "parseExpr", workerTy),
            variable(modName, "dummy", deadParamTy),
            sMain,
            integer(0),
          ),
          typed(
            int,
            expr(
              new S.Branch(
                [
                  new S.Pair(
                    isTag("Data.Either", "Right", resMain),
                    typed(
                      int,
                      expr(
                        new S.Let(
                          new Just("ast"),
                          32,
                          getField(exprTy, "Data.Tuple", C.ProductType.value, "Tuple", "Tuple", 1, resTup),
                          apply(int, evalVar, astMain),
                        ),
                      ),
                    ),
                  ),
                ],
                integer(-1),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  const mod = {
    name: modName,
    imports: emptySet,
    exports: emptySet,
    reexports: emptyMap,
    foreign: emptyMap,
    dataDecls: [
      {
        name: "Expr",
        vars: [],
        constructors: [
          { name: "Lit", fields: [int] },
          { name: "Add", fields: [exprTy, exprTy] },
        ],
      },
    ],
    bindings: [
      { recursive: true, bindings: [new Tuple("evalExpr", evalExpr)] },
      { recursive: false, bindings: [new Tuple("parseExpr", parseExpr)] },
      { recursive: false, bindings: [new Tuple("main", mainExpr)] },
    ],
  };

  const out = optimize(mod);
  const allBinds = out.bindings.flatMap((g) => g.bindings);
  const worker = allBinds.find((b) => b.value0.startsWith("parseExpr__gopurs_cata_"));
  assert.ok(worker, "dead unused param referencing Expr must still fuse parseExpr");

  // Dead first param `_unused` must be stripped (arity 3 -> 2: [s, i])
  const stripTyped = (n) => (n instanceof S.Typed ? stripTyped(n.value1) : n);
  const absNode = stripTyped(worker.value1);
  assert.ok(absNode instanceof S.Abs);
  assert.equal(absNode.value0.length, 2, "dead unused param must be stripped from worker");

  // Verify no TypeVar remains anywhere inside the fused worker (LetRec + Tuple-in-Right refined to Int)
  const hasTypeVar = (node) => {
    if (!node || typeof node !== "object") return false;
    if (node instanceof C.TypeVar) return true;
    if (Array.isArray(node)) return node.some(hasTypeVar);
    return Object.values(node).some(hasTypeVar);
  };
  assert.equal(
    hasTypeVar(worker.value1),
    false,
    "polymorphic LetRec return and Tuple-in-Right must be refined to concrete Int",
  );

  // Verify `v` identity-let around `natP` and single-use `t` tuple-let were both collapsed
  const hasLetNamed = (node, target) => {
    if (!node || typeof node !== "object") return false;
    if (node instanceof NeutralExpr) return hasLetNamed(node.value0, target);
    if (node instanceof S.Let && node.value0 instanceof Just && node.value0.value0 === target) return true;
    if (Array.isArray(node)) return node.some((x) => hasLetNamed(x, target));
    return Object.values(node).some((x) => hasLetNamed(x, target));
  };
  assert.equal(
    hasLetNamed(worker.value1, "v"),
    false,
    "identity Right/Left let around natP must collapse directly to natP",
  );
  assert.equal(
    hasLetNamed(worker.value1, "t"),
    false,
    "single-use let t = Tuple ... in Right t must fold into Right (Tuple ...)",
  );
});
