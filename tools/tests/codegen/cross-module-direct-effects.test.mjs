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
import * as CodeGen from "../../../output/Gopurs.Codegen.CodeGen/index.js";
import * as DirectEffects from "../../../output/Gopurs.Opt.Effects.DirectEffects/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const expr = (syn) => new NeutralExpr(syn);
const typed = (ty, e) => expr(new S.Typed(ty, e));
const qvar = (mod, name) => expr(new S.Var(new C.Qualified(new Just(mod), name)));
const local = (name, lvl) => expr(new S.Local(new Just(name), lvl));
const app = (fn, ...args) => expr(new S.App(fn, args));
const abs = (params, body) => expr(new S.Abs(params, body));
const effDefer = (inner) => expr(new S.EffectDefer(inner));
const effPure = (val) => expr(new S.EffectPure(val));
const effBind = (name, lvl, act, cont) => expr(new S.EffectBind(new Just(name), lvl, act, cont));
const primNew = (v) => expr(new S.PrimEffect(new S.EffectRefNew(v)));
const primRead = (r) => expr(new S.PrimEffect(new S.EffectRefRead(r)));
const primWrite = (r, v) => expr(new S.PrimEffect(new S.EffectRefWrite(r, v)));
const litInt = (n) => expr(new S.Lit(new C.LitInt(n)));
const litNum = (n) => expr(new S.Lit(new C.LitNumber(n)));
const litStr = (s) => expr(new S.Lit(new C.LitString(s)));
const litBool = (b) => expr(new S.Lit(new C.LitBoolean(b)));
const litRec = (fields) => expr(new S.Lit(new C.LitRecord(fields.map(([k, v]) => new C.Prop(k, v)))));

const tInt = C.Int.value;
const tNum = C.Number.value;
const tStr = C.String.value;
const tBool = C.Boolean.value;
const tUnit = C.Unit.value;
const tEffect = (a) => new C.ADT("Effect.Effect", [], [a]);
const tST = (r, a) => new C.ADT("Control.Monad.ST.Internal.ST", [], [r, a]);
const tSTArray = (r, a) => new C.ADT("Data.Array.ST.STArray", [], [r, a]);
const tMaybe = (a) => new C.ADT("Data.Maybe.Maybe", [], [a]);
const tRecord = (fields) =>
  new C.Record(
    new C.Row(
      fields.map(([k, v]) => new Tuple(k, v)),
      Nothing.value,
    ),
  );
const tFunc = (args, ret) => new C.Func(args, ret);

const pointRecTy = tRecord([
  ["label", tStr],
  ["x", tInt],
  ["y", tNum],
]);

const insertStr = Map.insert(ordString);
const lookupStr = Map.lookup(ordString);
const unionStr = Map.union(ordString);

const baseMetadata = (globalFunctions = Map.empty, globalTypes = Map.empty) =>
  withReboxFields({
    elidedCtors: emptySet,
    ctorTypes: Map.empty,
    pointerAdtPaths: Map.empty,
    pointerAdtNodes: emptySet,
    pointerAdtLeaves: emptySet,
    enumAdts: emptySet,
    enumCtors: emptySet,
    globalTypes,
    globalFunctions,
    classDeclsFields: Map.empty,
    ffiFunctions: Map.empty,
  });

const mkModule = (name, bindings) => ({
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
});

function buildProducerModule() {
  const rVar = new C.TypeVar("r");
  // addEffect :: Int -> Effect Int (non-recursive EffectBind helper)
  const addEffectTy = tFunc([tInt], tEffect(tInt));
  const addEffect = typed(
    addEffectTy,
    abs(
      [new Tuple(new Just("n"), 0)],
      effDefer(
        effBind(
          "ref",
          1,
          primNew(typed(tInt, local("n", 0))),
          effBind(
            "cur",
            2,
            primRead(local("ref", 1)),
            effPure(
              typed(
                tInt,
                expr(new S.PrimOp(new S.Op2(new S.OpIntNum(S.OpAdd.value), typed(tInt, local("cur", 2)), litInt(10)))),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  // floatEcho :: Number -> Effect Number (preserves IEEE-754 NaN, -0.0, +/-Inf)
  const floatEchoTy = tFunc([tNum], tEffect(tNum));
  const floatEcho = typed(
    floatEchoTy,
    abs(
      [new Tuple(new Just("x"), 0)],
      effDefer(
        effBind(
          "r",
          1,
          primNew(typed(tNum, local("x", 0))),
          effBind("v", 2, primRead(local("r", 1)), effPure(typed(tNum, local("v", 2)))),
        ),
      ),
    ),
  );

  // greetEffect :: String -> Effect String
  const greetEffectTy = tFunc([tStr], tEffect(tStr));
  const greetEffect = typed(
    greetEffectTy,
    abs(
      [new Tuple(new Just("s"), 0)],
      effDefer(
        effBind(
          "r",
          1,
          primNew(typed(tStr, local("s", 0))),
          effBind(
            "v",
            2,
            primRead(local("r", 1)),
            effPure(
              typed(
                tStr,
                expr(new S.PrimOp(new S.Op2(S.OpStringAppend.value, litStr("hi:"), typed(tStr, local("v", 2))))),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  // negateEffect :: Boolean -> Effect Boolean
  const negateEffectTy = tFunc([tBool], tEffect(tBool));
  const negateEffect = typed(
    negateEffectTy,
    abs(
      [new Tuple(new Just("b"), 0)],
      effDefer(
        effBind(
          "r",
          1,
          primNew(typed(tBool, local("b", 0))),
          effBind(
            "v",
            2,
            primRead(local("r", 1)),
            effPure(typed(tBool, expr(new S.PrimOp(new S.Op1(S.OpBooleanNot.value, typed(tBool, local("v", 2))))))),
          ),
        ),
      ),
    ),
  );

  // mkPointEffect :: Int -> Effect { label :: String, x :: Int, y :: Number }
  const mkPointTy = tFunc([tInt], tEffect(pointRecTy));
  const mkPoint = typed(
    mkPointTy,
    abs(
      [new Tuple(new Just("n"), 0)],
      effDefer(
        effBind(
          "r",
          1,
          primNew(typed(tInt, local("n", 0))),
          effBind(
            "v",
            2,
            primRead(local("r", 1)),
            effPure(
              typed(
                pointRecTy,
                litRec([
                  ["label", litStr("pt")],
                  ["x", typed(tInt, local("v", 2))],
                  ["y", litNum(-0.0)],
                ]),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  // mkIntBuf :: Int -> ST r (STArray r Int)
  const mkIntBufTy = tFunc([tInt], tST(rVar, tSTArray(rVar, tInt)));
  const mkIntBuf = typed(
    mkIntBufTy,
    abs(
      [new Tuple(new Just("seed"), 0)],
      effDefer(
        effBind(
          "arr",
          1,
          typed(tST(rVar, tSTArray(rVar, tInt)), qvar("Data.Array.ST", "new")),
          effBind(
            "_u",
            2,
            expr(
              new S.UncurriedEffectApp(qvar("Data.Array.ST", "pushImpl"), [
                typed(tInt, local("seed", 0)),
                local("arr", 1),
              ]),
            ),
            effPure(typed(tSTArray(rVar, tInt), local("arr", 1))),
          ),
        ),
      ),
    ),
  );

  // sumUpTo :: Int -> ST r Int (uses ST.while combinator directly)
  const sumUpToTy = tFunc([tInt], tST(rVar, tInt));
  const sumUpTo = typed(
    sumUpToTy,
    abs(
      [new Tuple(new Just("limit"), 0)],
      effDefer(
        effBind(
          "iRef",
          1,
          primNew(litInt(0)),
          effBind(
            "accRef",
            2,
            primNew(litInt(0)),
            effBind(
              "_loop",
              3,
              app(
                qvar("Control.Monad.ST.Internal", "while"),
                effDefer(
                  effBind(
                    "i",
                    4,
                    primRead(local("iRef", 1)),
                    effPure(
                      typed(
                        tBool,
                        expr(
                          new S.PrimOp(
                            new S.Op2(
                              new S.OpIntOrd(S.OpLt.value),
                              typed(tInt, local("i", 4)),
                              typed(tInt, local("limit", 0)),
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
                effDefer(
                  effBind(
                    "i",
                    5,
                    primRead(local("iRef", 1)),
                    effBind(
                      "acc",
                      6,
                      primRead(local("accRef", 2)),
                      effBind(
                        "_w1",
                        7,
                        primWrite(
                          local("accRef", 2),
                          typed(
                            tInt,
                            expr(
                              new S.PrimOp(
                                new S.Op2(
                                  new S.OpIntNum(S.OpAdd.value),
                                  typed(tInt, local("acc", 6)),
                                  typed(tInt, local("i", 5)),
                                ),
                              ),
                            ),
                          ),
                        ),
                        primWrite(
                          local("iRef", 1),
                          typed(
                            tInt,
                            expr(
                              new S.PrimOp(
                                new S.Op2(new S.OpIntNum(S.OpAdd.value), typed(tInt, local("i", 5)), litInt(1)),
                              ),
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
              primRead(local("accRef", 2)),
            ),
          ),
        ),
      ),
    ),
  );

  // nestedAction :: Int -> Effect (Effect Int) (soundness: outer Exec must return a deferred Effect thunk, not execute inner!)
  const nestedActionTy = tFunc([tInt], tEffect(tEffect(tInt)));
  const nestedAction = typed(
    nestedActionTy,
    abs(
      [new Tuple(new Just("n"), 0)],
      effDefer(
        effBind(
          "r",
          1,
          primNew(typed(tInt, local("n", 0))),
          effPure(
            effDefer(
              effBind(
                "v",
                2,
                primRead(local("r", 1)),
                effBind(
                  "_w",
                  3,
                  primWrite(
                    local("r", 1),
                    typed(
                      tInt,
                      expr(
                        new S.PrimOp(new S.Op2(new S.OpIntNum(S.OpAdd.value), typed(tInt, local("v", 2)), litInt(1))),
                      ),
                    ),
                  ),
                  primRead(local("r", 1)),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  // Include a CAF constant in the same non-recursive group to verify CAF presence
  // does not suppress Exec_ generation for sibling helpers.
  const cafConst = typed(tInt, litInt(99));

  const mod = mkModule("Producer", [
    {
      recursive: false,
      bindings: [
        new Tuple("cafConst", cafConst),
        new Tuple("addEffect", addEffect),
        new Tuple("floatEcho", floatEcho),
        new Tuple("greetEffect", greetEffect),
        new Tuple("negateEffect", negateEffect),
        new Tuple("mkPoint", mkPoint),
        new Tuple("mkIntBuf", mkIntBuf),
        new Tuple("sumUpTo", sumUpTo),
        new Tuple("nestedAction", nestedAction),
      ],
    },
  ]);

  let globalTypes = Map.empty;
  for (const [k, ty] of [
    ["Producer.addEffect", addEffectTy],
    ["Producer.floatEcho", floatEchoTy],
    ["Producer.greetEffect", greetEffectTy],
    ["Producer.negateEffect", negateEffectTy],
    ["Producer.mkPoint", mkPointTy],
    ["Producer.mkIntBuf", mkIntBufTy],
    ["Producer.sumUpTo", sumUpToTy],
    ["Producer.nestedAction", nestedActionTy],
    ["Producer.cafConst", tInt],
  ]) {
    globalTypes = insertStr(k)(ty)(globalTypes);
  }

  return { mod, globalTypes };
}

function buildConsumerModule() {
  const rVar = new C.TypeVar("r");
  // runAll :: Int -> Number -> String -> Boolean -> Effect { sum :: Int, num :: Number, msg :: String, flag :: Boolean, ptX :: Int, bufElem :: Int, loopSum :: Int }
  const resRecTy = tRecord([
    ["bufElem", tInt],
    ["flag", tBool],
    ["loopSum", tInt],
    ["msg", tStr],
    ["num", tNum],
    ["ptX", tInt],
    ["sum", tInt],
  ]);

  // Deliberately omit Typed wrappers on some call nodes to verify globalTypes fallback too.
  const runAll = typed(
    tFunc([tInt, tNum, tStr, tBool], tEffect(resRecTy)),
    abs(
      [
        new Tuple(new Just("n"), 0),
        new Tuple(new Just("x"), 1),
        new Tuple(new Just("s"), 2),
        new Tuple(new Just("b"), 3),
      ],
      effDefer(
        effBind(
          "a",
          4,
          app(qvar("Producer", "addEffect"), typed(tInt, local("n", 0))),
          effBind(
            "f",
            5,
            app(qvar("Producer", "floatEcho"), typed(tNum, local("x", 1))),
            effBind(
              "g",
              6,
              app(qvar("Producer", "greetEffect"), typed(tStr, local("s", 2))),
              effBind(
                "fl",
                7,
                app(qvar("Producer", "negateEffect"), typed(tBool, local("b", 3))),
                effBind(
                  "pt",
                  8,
                  app(qvar("Producer", "mkPoint"), typed(tInt, local("a", 4))),
                  effBind(
                    "buf",
                    9,
                    app(qvar("Producer", "mkIntBuf"), typed(tInt, local("n", 0))),
                    effBind(
                      "v0",
                      10,
                      expr(
                        new S.UncurriedEffectApp(qvar("Data.Array.ST.Partial", "peekImpl"), [
                          litInt(0),
                          local("buf", 9),
                        ]),
                      ),
                      effBind(
                        "ls",
                        11,
                        app(qvar("Producer", "sumUpTo"), litInt(6)),
                        effPure(
                          typed(
                            resRecTy,
                            litRec([
                              ["bufElem", typed(tInt, local("v0", 10))],
                              ["flag", typed(tBool, local("fl", 7))],
                              ["loopSum", typed(tInt, local("ls", 11))],
                              ["msg", typed(tStr, local("g", 6))],
                              ["num", typed(tNum, local("f", 5))],
                              ["ptX", typed(tInt, expr(new S.Accessor(local("pt", 8), new S.GetProp("x"))))],
                              ["sum", typed(tInt, local("a", 4))],
                            ]),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  // savedThunk :: Int -> Effect Int (non-immediate pure function returning deferred Producer action!)
  const savedThunk = typed(
    tFunc([tInt], tEffect(tInt)),
    abs([new Tuple(new Just("n"), 0)], app(qvar("Producer", "addEffect"), typed(tInt, local("n", 0)))),
  );

  // invokeNestedTwice :: Int -> Effect Int (runs nestedAction once, then invokes returned inner Effect twice!)
  const invokeNestedTwice = typed(
    tFunc([tInt], tEffect(tInt)),
    abs(
      [new Tuple(new Just("n"), 0)],
      effDefer(
        effBind(
          "innerAct",
          1,
          app(qvar("Producer", "nestedAction"), typed(tInt, local("n", 0))),
          effBind(
            "first",
            2,
            local("innerAct", 1),
            effBind(
              "second",
              3,
              local("innerAct", 1),
              effPure(
                typed(
                  tInt,
                  expr(
                    new S.PrimOp(
                      new S.Op2(
                        new S.OpIntNum(S.OpAdd.value),
                        typed(tInt, local("first", 2)),
                        typed(tInt, local("second", 3)),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  return mkModule("Consumer", [
    {
      recursive: false,
      bindings: [
        new Tuple("runAll", runAll),
        new Tuple("savedThunk", savedThunk),
        new Tuple("invokeNestedTwice", invokeNestedTwice),
      ],
    },
  ]);
}

test("cross-module direct Exec_ dispatch eliminates closures across types, preserves deferred thunks, tracks cache keys, and executes identically in Go", (t) => {
  const { mod: producerMod, globalTypes } = buildProducerModule();
  const producerMeta = baseMetadata(Map.empty, globalTypes);
  const producerRes = CodeGen.translateWithFunctions(producerMeta)(producerMod);

  // Producer must export $gopursDirectExec$ entries for all non-nested direct helpers,
  // and must reject Effect (Effect Int) (`nestedAction`) for soundness.
  for (const name of ["addEffect", "floatEcho", "greetEffect", "negateEffect", "mkPoint", "mkIntBuf", "sumUpTo"]) {
    const k = `Producer.${DirectEffects.execKey(name)}`;
    assert.ok(lookupStr(k)(producerRes.functions) instanceof Just, `missing direct exec metadata key ${k}`);
    assert.match(producerRes.code, new RegExp(`func Exec_Producer_${name}\\(`), `missing Exec_Producer_${name}`);
  }
  assert.equal(
    lookupStr(`Producer.${DirectEffects.execKey("nestedAction")}`)(producerRes.functions),
    Nothing.value,
    "Effect (Effect a) must NOT be exported as a direct Exec_ worker",
  );
  // Verify LocalSTRefs scalarized the loop refs inside Producer.sumUpTo!
  assert.doesNotMatch(
    producerRes.code,
    /func Exec_Producer_sumUpTo[\s\S]*NewSTRef/,
    "Exec_Producer_sumUpTo should scalarize local STRefs",
  );

  const consumerMod = buildConsumerModule();
  const consumerMeta = baseMetadata(producerRes.functions, globalTypes);
  const consumerPrepared = CodeGen.prepareModule(consumerMeta)(consumerMod);
  const consumerRes = CodeGen.translatePreparedWithFunctions(consumerMeta)(consumerPrepared);

  // Helper to extract a full top-level Go function body (handles nested braces cleanly).
  const extractFunc = (code, header) => {
    const start = code.indexOf(header);
    assert.ok(start >= 0, `missing ${header}`);
    let depth = 0;
    let seenOpen = false;
    for (let i = start; i < code.length; i++) {
      if (code[i] === "{") {
        depth++;
        seenOpen = true;
      } else if (code[i] === "}") {
        depth--;
        if (seenOpen && depth === 0) return code.slice(start, i + 1);
      }
    }
    return code.slice(start);
  };

  // Consumer.runAll must call Exec_Producer_* directly with zero gopurs_runtime.Apply.
  const runAllGo = extractFunc(consumerRes.code, "func Exec_Consumer_runAll(");
  for (const name of ["addEffect", "floatEcho", "greetEffect", "negateEffect", "mkPoint", "mkIntBuf", "sumUpTo"]) {
    assert.match(
      runAllGo,
      new RegExp(`Exec_Producer_${name}\\(`),
      `Consumer.runAll should directly invoke Exec_Producer_${name}`,
    );
  }
  assert.doesNotMatch(runAllGo, /gopurs_runtime\.Apply/, "Consumer.runAll should have zero gopurs_runtime.Apply calls");
  // Propagated STArray element type across Exec_Producer_mkIntBuf should use unboxed Int peek path.
  assert.match(
    runAllGo,
    /STArrayPartialPeekIntSlow|STArrayInts/,
    "Consumer.runAll should retain STArray Int type across cross-module Exec_",
  );

  // Non-immediate savedThunk must preserve Call_Producer_addEffect thunk without eager Exec_.
  const savedGo = extractFunc(consumerRes.code, "func Call_Consumer_savedThunk(");
  assert.match(savedGo, /Call_Producer_addEffect\(/, "savedThunk must return deferred Call_ thunk");
  assert.doesNotMatch(savedGo, /Exec_Producer_addEffect\(/, "savedThunk must not eagerly invoke Exec_");

  // Incremental cache workerInputs must track $gopursDirectExec$ presence and absence.
  const withExecInputs = CodeGen.workerInputs(producerRes.functions)(consumerPrepared.module);
  const withoutExecInputs = CodeGen.workerInputs(Map.empty)(consumerPrepared.module);
  const addExecKey = `Producer.${DirectEffects.execKey("addEffect")}`;
  assert.ok(
    lookupStr(addExecKey)(withExecInputs) instanceof Just,
    "workerInputs should include $gopursDirectExec$ key",
  );
  assert.ok(lookupStr(addExecKey)(withExecInputs).value0 instanceof Just, "present Exec_ entry should be Just");
  assert.ok(
    lookupStr(addExecKey)(withoutExecInputs) instanceof Just,
    "absent Exec_ entry should still be tracked in workerInputs",
  );
  assert.equal(
    lookupStr(addExecKey)(withoutExecInputs).value0,
    Nothing.value,
    "absent Exec_ entry should record Nothing",
  );

  // Compile and execute both modules together in Go with -race!
  const dir = mkdtempSync(join(tmpdir(), "gopurs-cross-mod-exec-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "runtime"), { recursive: true });
  mkdirSync(join(dir, "purescript"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module crossmodtest\n\ngo 1.23\n");
  writeFileSync(join(dir, "runtime", "runtime.go"), runtimeGoCode);
  const fixImports = (code) =>
    code
      .replaceAll('"gopurs/output/gopurs_runtime"', '"crossmodtest/runtime"')
      .replaceAll('"gopurs/runtime"', '"crossmodtest/runtime"')
      .replace(/^package \w+/m, "package purescript");
  writeFileSync(join(dir, "purescript", "Producer.go"), fixImports(producerRes.code));
  writeFileSync(join(dir, "purescript", "Consumer.go"), fixImports(consumerRes.code));
  writeFileSync(
    join(dir, "purescript", "cross_mod_test.go"),
    `package purescript

import (
	"math"
	"testing"
	gopurs_runtime "crossmodtest/runtime"
)

func TestCrossModuleDirectEffects(t *testing.T) {
	// 1. Standard multi-type values
	res := Exec_Consumer_runAll(5, 2.5, "world", true)
	if res.P_sum != 15 || res.P_num != 2.5 || res.P_msg != "hi:world" || res.P_flag != false || res.P_ptX != 15 || res.P_bufElem != 5 || res.P_loopSum != 15 {
		t.Fatalf("unexpected runAll result: %+v", res)
	}

	// 2. IEEE-754 edge values: NaN, -0.0, +Inf, -Inf
	if r := Exec_Consumer_runAll(1, math.NaN(), "", false); !math.IsNaN(r.P_num) || r.P_flag != true {
		t.Fatalf("NaN not preserved: %+v", r)
	}
	negZero := math.Copysign(0, -1)
	if r := Exec_Consumer_runAll(1, negZero, "", false); r.P_num != 0 || !math.Signbit(r.P_num) {
		t.Fatalf("-0.0 not preserved: %+v", r)
	}
	if r := Exec_Consumer_runAll(1, math.Inf(1), "", false); !math.IsInf(r.P_num, 1) {
		t.Fatalf("+Inf not preserved: %+v", r)
	}
	if r := Exec_Consumer_runAll(1, math.Inf(-1), "", false); !math.IsInf(r.P_num, -1) {
		t.Fatalf("-Inf not preserved: %+v", r)
	}

	// 3. Saved thunk remains deferred until forced
	thunk := Call_Consumer_savedThunk(32)
	if got := gopurs_runtime.Apply(thunk, gopurs_runtime.Value{}).IntVal; got != 42 {
		t.Fatalf("savedThunk forced = %d, want 42", got)
	}

	// 4. Effect (Effect Int): outer executes once (creating ref=10), inner executes twice (11 + 12 = 23)
	if got := Exec_Consumer_invokeNestedTwice(10); got != 23 {
		t.Fatalf("invokeNestedTwice(10) = %d, want 23", got)
	}
}
`,
  );

  const goRes = spawnSync("go", ["test", "-race", "-count=1", "-v", "./purescript"], {
    cwd: dir,
    encoding: "utf8",
    env: { ...process.env, GOWORK: "off" },
    timeout: 120000,
  });
  assert.ifError(goRes.error);
  assert.equal(goRes.status, 0, goRes.stdout + goRes.stderr);
});
