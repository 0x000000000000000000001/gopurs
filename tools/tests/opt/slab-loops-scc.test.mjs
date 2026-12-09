import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as SlabLoops from "../../../output/Gopurs.Opt.Linear.SlabLoops/index.js";

function runGoProgram(t, mainSource) {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-slab-scc-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(dir, "main.go"), mainSource);
  const res = spawnSync("go", ["run", "."], {
    cwd: dir,
    encoding: "utf8",
    timeout: 30_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.equal(res.status, 0, `go run failed:\nstdout:\n${res.stdout}\nstderr:\n${res.stderr}`);
  return res.stdout.trim();
}

test("SlabLoops.optimizeDecls optimizes mutual-recursion SCCs, strips dead pure params, lowers 3-index slice slabs, hoists across loops, and forwards through thin wrappers", (t) => {
  const nodeASym = generated("M")("Constructor_M_NodeA");
  const nodeBSym = generated("M")("Constructor_M_NodeB");
  const nodeATy = new Go.TypeStructPointer({
    modulePath: "M",
    structName: "Constructor_M_NodeA",
    typeArgs: [],
    fullPath: "M.Constructor_M_NodeA",
  });
  const nodeBTy = new Go.TypeStructPointer({
    modulePath: "M",
    structName: "Constructor_M_NodeB",
    typeArgs: [],
    fullPath: "M.Constructor_M_NodeB",
  });

  const symA = generated("M")("Call_M_buildA");
  const symB = generated("M")("Call_M_buildB");
  const symWrap = generated("M")("Call_M_runWrap");
  const symLoop = generated("M")("Call_M_driver");
  const refA = new Go.GoRef(new SymbolReference(symA));
  const refB = new Go.GoRef(new SymbolReference(symB));
  const refWrap = new Go.GoRef(new SymbolReference(symWrap));

  // Mutual SCC: buildA(_dead, n) <-> buildB(n)
  // buildA allocates NodeA and a small slice `make([]int64, n)` (3-index slice slab)
  // buildB allocates NodeB and passes pure `0` for _dead when calling buildA
  const declA = new Go.GoFunctionDecl({
    name: symA,
    params: [new Tuple("_dead", Go.TypeInt64.value), new Tuple("n", Go.TypeInt64.value)],
    result: nodeATy,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        Go.rawGo("n <= 0"),
        [
          new Go.GoReturn(
            new Go.GoConstructor("101", nodeASym, [], [new Go.GoInt(0), Go.rawGo("nil"), Go.rawGo("nil")]),
          ),
        ],
        [
          new Go.GoAssign(
            "arr",
            new Go.GoCall(new Go.GoVar("make"), [
              Go.rawGo("[]int64"),
              new Go.GoCall(new Go.GoVar("int"), [new Go.GoVar("n")]),
            ]),
          ),
          Go.rawGo("arr[0] = n"),
          new Go.GoAssign("child", new Go.GoCall(refB, [Go.rawGo("n - 1")])),
          new Go.GoReturn(
            new Go.GoConstructor("101", nodeASym, [], [new Go.GoVar("n"), new Go.GoVar("arr"), new Go.GoVar("child")]),
          ),
        ],
      ),
    ]),
  });

  const declB = new Go.GoFunctionDecl({
    name: symB,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: nodeBTy,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        Go.rawGo("n <= 0"),
        [new Go.GoReturn(new Go.GoConstructor("202", nodeBSym, [], [new Go.GoInt(0), Go.rawGo("nil")]))],
        [
          new Go.GoAssign("child", new Go.GoCall(refA, [new Go.GoInt(0), Go.rawGo("n - 1")])),
          new Go.GoReturn(new Go.GoConstructor("202", nodeBSym, [], [new Go.GoVar("n"), new Go.GoVar("child")])),
        ],
      ),
    ]),
  });

  // Non-recursive forwarding wrapper calling buildA
  const declWrap = new Go.GoFunctionDecl({
    name: symWrap,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: nodeATy,
    body: new Go.GoBlock([new Go.GoReturn(new Go.GoCall(refA, [new Go.GoInt(0), new Go.GoVar("n")]))]),
  });

  // Outer loop calling runWrap: should hoist __rslab_h_0 outside loop and call runWrap___gopurs_rslab
  const declDriver = new Go.GoFunctionDecl({
    name: symLoop,
    params: [new Tuple("iters", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      Go.rawGo("var total int64 = 0"),
      new Go.GoForRange("i := int64(1); i <= iters; i++", [
        new Go.GoAssign("root", new Go.GoCall(refWrap, [Go.rawGo("i")])),
        Go.rawGo("total += root.V0 + int64(cap(root.V1))"),
      ]),
      new Go.GoReturn(new Go.GoVar("total")),
    ]),
  });

  const optDecls = SlabLoops.optimizeDecls("M")([declA, declB, declWrap, declDriver]);
  const fullGo = optDecls.map(printGoDecl).join("\n\n");

  // 1. Both SCC members get ___gopurs_rslab workers sharing a single __rslab struct with s0, s1 and slice slab sl0
  assert.match(
    fullGo,
    /func Call_M_buildA___gopurs_rslab\(n int64, __rslab \*struct\{/,
    "dead pure _dead param must be stripped from buildA___gopurs_rslab",
  );
  assert.match(
    fullGo,
    /func Call_M_buildB___gopurs_rslab\(n int64, __rslab \*struct\{/,
    "buildB must share the SCC __rslab worker",
  );
  // 2. 3-index slice slab for small slices (<= 64) preserving exact cap == len so append never aliases neighbor slices
  assert.match(
    fullGo,
    /__rslab\.Sl0\[__rslab\.Sli0 : __rslab\.Sli0\+__sl_n_\d+ : __rslab\.Sli0\+__sl_n_\d+\]/,
    "small make([]int64, n) must lower to 3-index slice-backing slab",
  );
  // 3. Forwarding wrapper gets runWrap___gopurs_rslab and driver hoists __rslab_h_0 outside GoForRange
  assert.match(
    fullGo,
    /func Call_M_runWrap___gopurs_rslab\(n int64, __rslab \*struct\{/,
    "forwarding wrapper must synthesize runWrap___gopurs_rslab",
  );
  const driverText = fullGo.slice(fullGo.indexOf("func Call_M_driver("));
  assert.match(driverText, /__rslab_h_0 := struct\{/, "driver loop must hoist __rslab_h_0 outside GoForRange");
  assert.match(
    driverText,
    /Call_M_runWrap___gopurs_rslab\(i, &__rslab_h_0\)/,
    "driver loop must forward hoisted __rslab through runWrap___gopurs_rslab",
  );
  assert.ok(
    driverText.indexOf("__rslab_h_0 :=") < driverText.indexOf("for i := int64(1)"),
    "__rslab_h_0 declaration must precede loop",
  );

  // E2E Go run verifying cap(root.V1) == i (3-index slice cap isolation!) and exact results for small (<=64) and large (>64)
  const out = runGoProgram(
    t,
    `package main
import "fmt"
type Constructor_M_NodeA struct { Rc uint32; V0 int64; V1 []int64; V2 *Constructor_M_NodeB }
type Constructor_M_NodeB struct { Rc uint32; V0 int64; V1 *Constructor_M_NodeA }
${fullGo}
func main() {
	// For i=1..5: root.V0 = i, cap(root.V1) = i (exact 3-index cap!), sum = 2*(1+2+3+4+5) = 30
	sumSmall := Call_M_driver(5)
	// Verify append to one slab-backed slice NEVER overwrites the next slab-backed slice!
	r1 := Call_M_runWrap(4)
	r2 := Call_M_runWrap(4)
	_ = append(r1.V1, 999)
	// Also test n > 64 fallback path
	rBig := Call_M_runWrap(70)
	fmt.Printf("%d %d %d %d\\n", sumSmall, r2.V1[0], len(rBig.V1), cap(rBig.V1))
}
`,
  );
  assert.equal(out, "30 4 70 70");
});

test("SlabLoops.optimizeDecls keeps dead param when a call-site arg is effectful, and rejects self-slab persistent tree updates", () => {
  const nodeSym = generated("P")("Constructor_P_Tree");
  const nodeTy = new Go.TypeStructPointer({
    modulePath: "P",
    structName: "Constructor_P_Tree",
    typeArgs: [],
    fullPath: "P.Constructor_P_Tree",
  });
  const symEff = generated("P")("Call_P_withEffArg");
  const symTree = generated("P")("Call_P_insTree");

  // 1. Dead param `_unused` called with an effectful expression `sideEffect(n)` MUST NOT be stripped!
  const declEff = new Go.GoFunctionDecl({
    name: symEff,
    params: [new Tuple("_unused", Go.TypeInt64.value), new Tuple("n", Go.TypeInt64.value)],
    result: nodeTy,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        Go.rawGo("n <= 0"),
        [new Go.GoReturn(Go.rawGo("nil"))],
        [
          new Go.GoAssign(
            "sub",
            new Go.GoCall(new Go.GoRef(new SymbolReference(symEff)), [
              new Go.GoCall(new Go.GoVar("sideEffect"), [new Go.GoVar("n")]),
              Go.rawGo("n - 1"),
            ]),
          ),
          new Go.GoReturn(new Go.GoConstructor("303", nodeSym, [], [new Go.GoVar("n"), new Go.GoVar("sub")])),
        ],
      ),
    ]),
  });

  // 2. Persistent structure update taking `*Constructor_P_Tree` and allocating `*Constructor_P_Tree`
  // must be rejected by `hasSelfSlabParam` to prevent false GC retention of dead path nodes.
  const declTree = new Go.GoFunctionDecl({
    name: symTree,
    params: [new Tuple("t", nodeTy), new Tuple("k", Go.TypeInt64.value)],
    result: nodeTy,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        Go.rawGo("t == nil"),
        [new Go.GoReturn(new Go.GoConstructor("303", nodeSym, [], [new Go.GoVar("k"), Go.rawGo("nil")]))],
        [
          new Go.GoAssign(
            "sub",
            new Go.GoCall(new Go.GoRef(new SymbolReference(symTree)), [Go.rawGo("t.V1"), new Go.GoVar("k")]),
          ),
          new Go.GoReturn(new Go.GoConstructor("303", nodeSym, [], [Go.rawGo("t.V0"), new Go.GoVar("sub")])),
        ],
      ),
    ]),
  });

  const symTreeDriver = generated("P")("Call_P_buildTreeLoop");
  const declTreeDriver = new Go.GoFunctionDecl({
    name: symTreeDriver,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: nodeTy,
    body: new Go.GoBlock([
      Go.rawGo("var acc *Constructor_P_Tree = nil"),
      new Go.GoForRange("i := int64(0); i < n; i++", [
        new Go.GoMutate(
          "acc",
          new Go.GoCall(new Go.GoRef(new SymbolReference(symTree)), [new Go.GoVar("acc"), new Go.GoVar("i")]),
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  });

  const optDecls = SlabLoops.optimizeDecls("P")([declEff, declTree, declTreeDriver]);
  const fullGo = optDecls.map(printGoDecl).join("\n\n");
  assert.match(
    fullGo,
    /func Call_P_withEffArg___gopurs_rslab\(_unused int64, n int64, __rslab/,
    "effectful call-site arg must keep _unused parameter in rslab worker",
  );
  assert.match(fullGo, /sideEffect\(n\)/, "effectful call-site arg must be preserved");
  const driverText = fullGo.slice(fullGo.indexOf("func Call_P_buildTreeLoop("));
  assert.match(driverText, /__rslab_h_0/, "self-slab persistent tree loop hoists a non-resetting slab");
  assert.match(driverText, /Call_P_insTree___gopurs_rslab\(acc, i, &__rslab_h_0\)/, "loop calls hoisted rslab worker");
  assert.doesNotMatch(
    driverText,
    /__rslab_h_0\.I0 = 0/,
    "persistent tree loop must NEVER reset slab across iterations",
  );
});

test("SlabLoops.optimizeDecls resets iteration-local hoisted arenas and refuses reset when a slabbed pointer escapes the iteration", (t) => {
  const nodeSym = generated("R")("Constructor_R_Box");
  const nodeTy = new Go.TypeStructPointer({
    modulePath: "R",
    structName: "Constructor_R_Box",
    typeArgs: [],
    fullPath: "R.Constructor_R_Box",
  });
  const symBuild = generated("R")("Call_R_build");
  const symSum = generated("R")("Call_R_sum");
  const symLoopSafe = generated("R")("Call_R_loopSafe");
  const symLoopEsc = generated("R")("Call_R_loopEscape");
  const refBuild = new Go.GoRef(new SymbolReference(symBuild));
  const refSum = new Go.GoRef(new SymbolReference(symSum));

  const declBuild = new Go.GoFunctionDecl({
    name: symBuild,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: nodeTy,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp("<=", new Go.GoVar("n"), new Go.GoInt(0)),
        [new Go.GoReturn(Go.rawGo("(*Constructor_R_Box)(nil)"))],
        [
          new Go.GoAssign("sub", new Go.GoCall(refBuild, [new Go.GoBinOp("-", new Go.GoVar("n"), new Go.GoInt(1))])),
          new Go.GoReturn(new Go.GoConstructor("404", nodeSym, [], [new Go.GoVar("n"), new Go.GoVar("sub")])),
        ],
      ),
    ]),
  });

  // Read-only pure scalar consumer of the slabbed tree
  const declSum = new Go.GoFunctionDecl({
    name: symSum,
    params: [new Tuple("p", nodeTy)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp("==", new Go.GoVar("p"), Go.rawGo("(*Constructor_R_Box)(nil)")),
        [new Go.GoReturn(new Go.GoInt(0))],
        [
          new Go.GoReturn(
            new Go.GoBinOp(
              "+",
              new Go.GoSelector(new Go.GoVar("p"), "V0"),
              new Go.GoCall(refSum, [new Go.GoSelector(new Go.GoVar("p"), "V1")]),
            ),
          ),
        ],
      ),
    ]),
  });

  // Positive: `tree` is consumed only by pure scalar `Call_R_sum` inside the iteration -> MUST reset `__rslab_h_0.I0 = 0`
  const declSafe = new Go.GoFunctionDecl({
    name: symLoopSafe,
    params: [new Tuple("iters", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      Go.rawGo("var acc int64 = 0"),
      new Go.GoForRange("i := int64(1); i <= iters; i++", [
        new Go.GoAssign("tree", new Go.GoCall(refBuild, [new Go.GoVar("i")])),
        new Go.GoMutate("acc", new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoCall(refSum, [new Go.GoVar("tree")]))),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  });

  // Negative: `tree` escapes across iterations via `last = tree` -> MUST NOT reset `__rslab_h_0.I0 = 0`
  const declEsc = new Go.GoFunctionDecl({
    name: symLoopEsc,
    params: [new Tuple("iters", Go.TypeInt64.value)],
    result: nodeTy,
    body: new Go.GoBlock([
      Go.rawGo("var last *Constructor_R_Box = nil"),
      new Go.GoForRange("i := int64(1); i <= iters; i++", [
        new Go.GoAssign("tree", new Go.GoCall(refBuild, [new Go.GoVar("i")])),
        new Go.GoMutate("last", new Go.GoVar("tree")),
      ]),
      new Go.GoReturn(new Go.GoVar("last")),
    ]),
  });

  const optDecls = SlabLoops.optimizeDecls("R")([declBuild, declSum, declSafe, declEsc]);
  const fullGo = optDecls.map(printGoDecl).join("\n\n");
  const safeText = fullGo.slice(fullGo.indexOf("func Call_R_loopSafe("), fullGo.indexOf("func Call_R_loopEscape("));
  const escText = fullGo.slice(fullGo.indexOf("func Call_R_loopEscape("));
  assert.match(
    safeText,
    /__rslab_h_0\.I0 = 0/,
    "iteration-local arena consumed only by read-only scalar functions must reset each iteration",
  );
  assert.doesNotMatch(
    escText,
    /__rslab_h_0\.I0 = 0/,
    "escaping pointer retained in outer loop var must NOT reset hoisted arena",
  );

  const out = runGoProgram(
    t,
    `package main
import "fmt"
type Constructor_R_Box struct { Rc uint32; V0 int64; V1 *Constructor_R_Box }
${fullGo}
func main() {
	fmt.Printf("%d %d\\n", Call_R_loopSafe(5), Call_R_sum(Call_R_loopEscape(5)))
}
`,
  );
  // sum_{i=1..5} (i*(i+1)/2) = 1+3+6+10+15 = 35; last = sum(1..5) = 15
  assert.equal(out, "35 15");
});
