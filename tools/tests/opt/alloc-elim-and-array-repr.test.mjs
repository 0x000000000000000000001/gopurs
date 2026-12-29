// Multi-type regression & codegen contract test for:
// - BoxedHelpers (Branch UnboxRec/BoxRec elimination & boxed-only local closures)
// - ClosedCallHoist (pure closed closure CAF hoisting, zero collision, Effect safety)
// - DominatedBranchCse (pure total Branch/Update CSE, shadowing & partial-op guards)
// - RegexMatchProjection through Let/EffectBind
// - Boxed TypeArray multi-type & STArray thaw/freeze regression coverage (Int, Number IEEE-754, String, Bool, Record, ADT, newtype)
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { delimiter, join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { SymbolReference, generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { optimizeDecls as hoistClosedCalls } from "../../../output/Gopurs.Opt.Calls.ClosedCallHoist/index.js";
import { optimize as cseDominatedBranches } from "../../../output/Gopurs.Opt.Calls.DominatedBranchCse/index.js";
import * as Core from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as Syntax from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { NeutralExpr } from "../../../output/PureScript.Backend.Optimizer.Semantics/index.js";
import { corePackages, createWorkspace, prepareFixture } from "../../harness/test-workspace.mjs";
import { buildFixtureFrontend } from "../../harness/test-mu.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));

test("ClosedCallHoist deduplicates equal calls, separates distinct GoRaw/Bool/Float args, and never hoists Effect calls", () => {
  const mkRef = (name) => new Go.GoRef(new SymbolReference(generated("M")(name)));
  const rtSel = (fn) => new Go.GoSelector(new Go.GoVar("gopurs_runtime"), fn);
  const raw = (text) => new Go.GoRaw({ text, imports: [] });
  const pureBuilder = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_mk"),
    params: [new Tuple("x", Go.TypeValue.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoCall(rtSel("Func"), [
          new Go.GoFuncBlock(
            [new Tuple("y", Go.TypeValue.value)],
            [new Go.GoReturn(new Go.GoVar("y"))],
            Go.TypeValue.value,
          ),
        ]),
      ),
    ]),
  });
  const callMk = (arg) => new Go.GoCall(mkRef("Call_M_mk"), [arg]);
  const userFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_use"),
    params: [new Tuple("p", Go.TypeBool.value)],
    result: Go.TypeValue.value,
    body: new Go.GoBlock([
      // Two identical calls + distinct bools + distinct signed zero / NaN literals
      new Go.GoAssign("a1", callMk(new Go.GoCall(rtSel("Bool"), [raw("true")]))),
      new Go.GoAssign("a2", callMk(new Go.GoCall(rtSel("Bool"), [raw("true")]))),
      new Go.GoAssign("b1", callMk(new Go.GoCall(rtSel("Bool"), [raw("false")]))),
      new Go.GoAssign("z1", callMk(new Go.GoCall(rtSel("Float"), [raw("0.0")]))),
      new Go.GoAssign("z2", callMk(new Go.GoCall(rtSel("NegativeZero"), []))),
      // Under-saturated Apply4 on Func8 symbol-ref getter (remaining arity 4 >= 1): MUST hoist
      new Go.GoAssign(
        "c1",
        new Go.GoCall(rtSel("Apply4"), [
          new Go.GoCall(mkRef("Get_M_comb8"), []),
          new Go.GoInt(1),
          new Go.GoInt(2),
          new Go.GoInt(3),
          new Go.GoInt(4),
        ]),
      ),
      // Saturated 1-arg Apply on Func(Call_M_eff) (remaining arity 0): MUST NOT hoist
      new Go.GoAssign("eff", new Go.GoCall(rtSel("Apply"), [new Go.GoCall(mkRef("Get_M_eff"), []), raw("nil")])),
      new Go.GoReturn(new Go.GoVar("eff")),
    ]),
  });
  const effGetter = new Go.GoCachedValue({
    identifier: generated("M")("M_eff"),
    goType: Go.TypeValue.value,
    expression: new Go.GoCall(rtSel("Func"), [mkRef("Call_M_eff")]),
  });
  const combGetter = new Go.GoCachedValue({
    identifier: generated("M")("M_comb8"),
    goType: Go.TypeValue.value,
    expression: new Go.GoCall(rtSel("Func8"), [mkRef("Call_M_comb8")]),
  });

  const out = hoistClosedCalls("M")([pureBuilder, effGetter, combGetter, userFn]);
  const cafs = out.filter((d) => d instanceof Go.GoCachedValue && d.value0.identifier.name.includes("___caf_call_"));
  // a1 & a2 share 1 CAF; b1, z1, z2, c1 each get distinct CAFs => exactly 5 CAFs, and eff is never hoisted.
  assert.equal(cafs.length, 5, `expected 5 deduplicated distinct CAFs, got ${cafs.length}`);
  const rewrittenUser = out.find((d) => d instanceof Go.GoFunctionDecl && d.value0.name.name === "Call_M_use");
  const encodedUser = JSON.stringify(rewrittenUser);
  assert.match(encodedUser, /Get_M___caf_call_0.*Get_M___caf_call_0/, "identical calls must share the same CAF");
  assert.match(encodedUser, /Get_M___caf_call_4/, "under-saturated Apply4 on Func8 symbol-ref must hoist");
  assert.match(encodedUser, /Get_M_eff/, "saturated 1-arg Apply must stay unhoisted");
});

test("DominatedBranchCse rejects partial ops (OpMod, OpArrayIndex, OpDivide) and preserves shadowing and Typed wrappers", () => {
  const expr = (s) => new NeutralExpr(s);
  const local = (name, lvl) => expr(new Syntax.Local(new Just(name), lvl));
  const intLit = (n) => expr(new Syntax.Lit(new Core.LitInt(n)));
  const runCse = (e) => {
    const mod = { bindings: [{ recursive: false, bindings: [new Tuple("probe", e)] }] };
    return cseDominatedBranches(mod).bindings[0].bindings[0].value1;
  };
  const mkBranch = (cond) => expr(new Syntax.Branch([new Syntax.Pair(cond, intLit(1))], intLit(2)));
  const mkCall = (a, b) => expr(new Syntax.UncurriedApp(local("fn", 0), [a, b]));

  // Partial ops MUST NOT be hoisted
  for (const [label, op2] of [
    ["OpIntNum OpDivide", new Syntax.OpIntNum(Syntax.OpDivide.value)],
    ["OpIntNum OpMod", new Syntax.OpIntNum(Syntax.OpMod.value)],
    ["OpArrayIndex", Syntax.OpArrayIndex.value],
    ["OpNumberNum OpAdd", new Syntax.OpNumberNum(Syntax.OpAdd.value)],
  ]) {
    const br = mkBranch(expr(new Syntax.PrimOp(new Syntax.Op2(op2, local("x", 1), local("y", 2)))));
    const out = runCse(mkCall(br, br));
    assert.doesNotMatch(JSON.stringify(out), /__cse_/, `${label} must not be hoisted`);
  }

  // Total Branch with Typed wrapper on second arg MUST hoist and preserve Typed wrapper,
  // while shadowed inner lambda MUST NOT be replaced.
  const totalCond = expr(
    new Syntax.PrimOp(new Syntax.Op2(new Syntax.OpIntOrd(Syntax.OpEq.value), local("x", 1), intLit(0))),
  );
  const br1 = mkBranch(totalCond);
  const brTyped = expr(new Syntax.Typed(Core.Int.value, br1));
  const shadowedLam = expr(new Syntax.Abs([new Tuple(new Just("x"), 1)], br1));
  const out = runCse(expr(new Syntax.UncurriedApp(local("fn", 0), [br1, brTyped, shadowedLam])));
  assert.ok(out instanceof Syntax.Let, "duplicated total Branch must hoist to Let");
  const args = out.value3.value1;
  assert.ok(args[1] instanceof Syntax.Typed, "Typed wrapper at replaced site must be preserved");
  assert.ok(args[1].value1 instanceof Syntax.Local, "Typed inner node must be replaced by CSE local");
  assert.ok(args[2].value1 instanceof Syntax.Branch, "shadowed lambda body must NOT be replaced");
});

test("multi-type E2E contract matches Node.js JS in release/dev and GO_PACKAGES=0/1 with expected Go codegen", async (t) => {
  const workspace = createWorkspace();
  let completed = false;
  t.after(() => {
    if (completed && process.env.GOPURS_TEST_KEEP_WORKSPACE !== "1") {
      rmSync(workspace, { recursive: true, force: true });
    }
  });
  const baseEnv = {
    ...process.env,
    PATH: [join(root, "node_modules/.bin"), process.env.PATH].join(delimiter),
    GOWORK: "off",
    GOMAXPROCS: "2",
    GOPURS_DAEMON: "0",
    GOPURS_RESIDENT: "0",
    GOPURS_JS: "1",
    GOPURS_RUST: "0",
    GOPURS_PREPARE_JOBS: "2",
    GOPURS_PBO_JOBS: "2",
    GOPURS_EMIT_JOBS: "2",
    GOPURS_PIPELINE: "1",
    GOPURS_FORCE_BUILD: "1",
  };
  for (const key of ["GOPURS_ALLOC_PROFILE", "GOPURS_COMPILER_SNAPSHOT", "PPROF"]) delete baseEnv[key];

  const packages = corePackages(root);
  const { directory } = prepareFixture(
    root,
    workspace,
    join(root, "tools/fixtures/alloc-elim-contract.purs"),
    0,
    packages,
  );
  let seq = 0;
  const run = (label, command, args, env, cwd = directory) => {
    const res = spawnSync(command, args, {
      cwd,
      env,
      encoding: "utf8",
      timeout: 120000,
      maxBuffer: 16 * 1024 * 1024,
    });
    writeFileSync(join(directory, "logs", `${seq++}-${label}.log`), (res.stdout ?? "") + (res.stderr ?? ""));
    assert.ifError(res.error);
    assert.equal(res.status, 0, `${label}\n${res.stdout}\n${res.stderr}`);
    return res.stdout;
  };

  buildFixtureFrontend(root, directory, baseEnv);
  const jsOut = run(
    "javascript",
    "node",
    ["--input-type=module", "-e", 'import { main } from "./output/Main/index.js"; main();'],
    baseEnv,
  );
  assert.match(jsOut, /eff1:10,20,-3,20/);
  assert.match(jsOut, /eff2:-1,-2,100,100/);
  assert.match(jsOut, /closed1:true,false,true,false\|\+0\.0,-0\.0,NaN,\+Inf,-Inf,2/);
  assert.match(jsOut, /closed2:false,true,false,true\|-0\.0,\+0\.0,NaN,-Inf,\+Inf,-1/);
  assert.match(jsOut, /regexST:abc,123,def,45/);
  assert.match(jsOut, /regexLet:\[ok:hello\]\|\[none\]/);
  assert.match(jsOut, /cse1:st:false\/sh:false/);
  assert.match(jsOut, /cse2:st:false\/sh:false/);
  assert.match(jsOut, /arrays:\[0,1,2,3,4,5\]\|S:λ\|S:mutated\|4\|/);

  const configs = [
    { name: "release-pkg1", profile: "--release", pkg: "1" },
    { name: "dev-pkg1", profile: "--dev", pkg: "1" },
    { name: "release-pkg0", profile: "--release", pkg: "0" },
  ];
  for (const cfg of configs) {
    await t.test(cfg.name, () => {
      const outDir = join(directory, `go-${cfg.name}`);
      const env = {
        ...baseEnv,
        GOPURS_GO_PACKAGES: cfg.pkg,
        GOPURS_GO_PACKAGE_OVERLAY: cfg.pkg,
      };
      run(
        `compile-${cfg.name}`,
        process.execPath,
        [join(root, "bin/gopurs.js"), cfg.profile, "--main", "Main", "--output", outDir],
        env,
      );
      const goOut = run(`run-${cfg.name}`, "go", ["run", "./main"], env, outDir);
      assert.equal(goOut, jsOut, `${cfg.name} Go output must match Node.js JS output verbatim`);

      if (cfg.name === "release-pkg0") {
        // Inspect generated Main Go code for structural pass verification.
        const mainGoPath = join(outDir, "purescript", "Main.go");
        assert.ok(existsSync(mainGoPath), `expected generated ${mainGoPath}`);
        const mainGo = readFileSync(mainGoPath, "utf8");
        assert.match(mainGo, /Main___caf_call_/, "ClosedCallHoist should hoist pure closed closure calls");
        assert.match(
          mainGo,
          /RegexMatchWhole/,
          "RegexMatchProjection should project Let/EffectBind-wrapped Regex.match",
        );
        // Boxed-only local closures inside boxedOnlyLocalClosures must not allocate Call_local_*
        const boxedFnMatch = mainGo.match(/func Call_Main_boxedOnlyLocalClosures[\s\S]*?\n\}/);
        assert.ok(boxedFnMatch, "Call_Main_boxedOnlyLocalClosures should exist");
        assert.doesNotMatch(boxedFnMatch[0], /Call_local_/, "boxed-only local closures must not allocate Call_local_*");
        // Branch record passed to boxed Value consumer must not do UnboxRec -> BoxRec round-trip
        const branchFnMatch = mainGo.match(/func Call_Main_branchRecordToBoxed[\s\S]*?\n\}/);
        assert.ok(branchFnMatch, "Call_Main_branchRecordToBoxed should exist");
        assert.doesNotMatch(branchFnMatch[0], /UnboxRec_/, "branchRecordToBoxed must avoid UnboxRec/BoxRec round-trip");
      }
    });
  }
  completed = true;
});
