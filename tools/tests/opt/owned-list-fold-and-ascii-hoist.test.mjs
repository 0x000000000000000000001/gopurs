import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { empty as emptyMap } from "../../../output/Data.Map/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as OwnedListLoops from "../../../output/Gopurs.Opt.Linear.OwnedListLoops/index.js";
import { printGoDecl, printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const baseMeta = withReboxFields({
  elidedCtors: emptySet,
  ctorTypes: emptyMap,
  pointerAdtPaths: emptyMap,
  pointerAdtNodes: emptySet,
  pointerAdtLeaves: emptyMap,
  enumAdts: emptySet,
  enumCtors: emptySet,
  globalTypes: emptyMap,
  globalFunctions: emptyMap,
  classDeclsFields: emptyMap,
});

function runGoProgram(t, mainSource) {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-owned-list-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "gopurs_runtime"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(dir, "gopurs_runtime/runtime.go"), runtimeGoCode);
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

test("OwnedListLoops fuses OrdMapBeginIntSingleton and eliminates dead record foldl accumulators safely", () => {
  const singletonSym = generated("Data_Map_Internal")("Get_Data_Map_Internal_singleton");
  const unitSym = generated("Data_Unit")("Get_Data_Unit_unit");
  const mkSingletonBlock = (midStmt, postStmt) =>
    new Go.GoBlock([
      new Go.GoMutate(
        "var vis_loop gopurs_runtime.Value",
        new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Apply2"), [
          new Go.GoCall(new Go.GoRef(new SymbolReference(singletonSym)), []),
          new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Int"), [new Go.GoVar("start")]),
          new Go.GoCall(new Go.GoRef(new SymbolReference(unitSym)), []),
        ]),
      ),
      ...(midStmt ? [midStmt] : []),
      new Go.GoBlock([
        new Go.GoAssign(
          "__ordTx_vis",
          new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapBeginInt"), [
            new Go.GoVar("vis_loop"),
          ]),
        ),
      ]),
      ...(postStmt ? [postStmt] : []),
    ]);

  // Positive: pure key + unit value + dead vis_loop after tx -> fused to OrdMapBeginIntSingleton
  const fused = printGoExpr(OwnedListLoops.optimizeExpr(baseMeta)(mkSingletonBlock(null, null)));
  assert.match(
    fused,
    /OrdMapBeginIntSingleton\(start, Get_Data_Unit_unit\(\)\)/,
    "must fuse Apply2(singleton) + OrdMapBeginInt",
  );
  assert.doesNotMatch(fused, /OrdMapBeginInt\(/, "must remove OrdMapBeginInt call");

  // Negative 1: key mutated before OrdMapBeginInt -> must NOT fuse
  const mutKey = printGoExpr(
    OwnedListLoops.optimizeExpr(baseMeta)(mkSingletonBlock(new Go.GoMutate("start", new Go.GoInt(99)), null)),
  );
  assert.doesNotMatch(
    mutKey,
    /OrdMapBeginIntSingleton/,
    "mutated key between decl and begin must prevent singleton fusion",
  );

  // Negative 2: vis_loop read after tx block -> must NOT fuse
  const liveAfter = printGoExpr(
    OwnedListLoops.optimizeExpr(baseMeta)(mkSingletonBlock(null, new Go.GoReturn(new Go.GoVar("vis_loop")))),
  );
  assert.doesNotMatch(liveAfter, /OrdMapBeginIntSingleton/, "post-tx read of vis_loop must prevent singleton fusion");

  // Dead record foldl accumulator elimination (positive + negative when a field is still live)
  const dummyRecTy = new Go.TypeRecord([new Tuple("a", Go.TypeValue.value), new Tuple("b", Go.TypeValue.value)]);
  const mkDeadFoldlLoop = (returnLiveField) =>
    new Go.GoFor("fl0", [
      Go.rawGo("var vis gopurs_runtime.Value = vis_loop"),
      Go.rawGo("_ = vis"),
      new Go.GoAssign(
        "res",
        new Go.GoCall(
          new Go.GoFuncLit(
            [],
            [
              new Go.GoAssign("arrV", new Go.GoVar("nbrs")),
              new Go.GoMutate("_", new Go.GoVar("arrV")),
              new Go.GoAssign(
                "acc",
                new Go.GoRecordDict(dummyRecTy, [
                  new Tuple("a", Go.rawGo("gopurs_runtime.Value{}")),
                  new Tuple("b", new Go.GoVar("vis")),
                ]),
              ),
              new Go.GoAssign("src", new Go.GoVar("arrV")),
              new Go.GoForRange("_, nb := range src", [
                new Go.GoAssign("snap", new Go.GoVar("acc")),
                new Go.GoMutate("_", new Go.GoVar("snap")),
                Go.rawGo("var tmp struct{ P_a gopurs_runtime.Value; P_b gopurs_runtime.Value }"),
                new Go.GoIfElse(
                  Go.rawGo("nb > 0"),
                  [
                    new Go.GoMutate(
                      "tmp",
                      new Go.GoRecordDict(dummyRecTy, [
                        new Tuple(
                          "a",
                          new Go.GoCall(
                            new Go.GoFuncLit(
                              [],
                              [Go.rawGo("tx.Insert(nb)")],
                              Go.rawGo("gopurs_runtime.Value{}"),
                              Go.TypeValue.value,
                            ),
                            [],
                          ),
                        ),
                        new Tuple("b", new Go.GoRecordFieldAccess(new Go.GoVar("snap"), "b")),
                      ]),
                    ),
                    Go.rawGo("goto end_b"),
                  ],
                  [new Go.GoMutate("tmp", new Go.GoVar("snap")), Go.rawGo("goto end_b")],
                ),
                Go.rawGo("end_b:"),
                new Go.GoMutate("acc", new Go.GoVar("tmp")),
              ]),
            ],
            new Go.GoVar("acc"),
            dummyRecTy,
          ),
          [],
        ),
      ),
      new Go.GoMutate("vis_loop", new Go.GoRecordFieldAccess(new Go.GoVar("res"), "b")),
      ...(returnLiveField
        ? [new Go.GoReturn(new Go.GoRecordFieldAccess(new Go.GoVar("res"), "a"))]
        : [new Go.GoContinue("fl0")]),
    ]);

  const optDead = printGoExpr(OwnedListLoops.optimizeExpr(baseMeta)(mkDeadFoldlLoop(false)));
  assert.doesNotMatch(
    optDead,
    /var vis gopurs_runtime\.Value = vis_loop/,
    "dead foldl accumulator and dummy record must be eliminated",
  );
  assert.match(optDead, /tx\.Insert\(nb\)/, "side-effecting statements inside dummy record foldl must be preserved");

  const optLive = printGoExpr(OwnedListLoops.optimizeExpr(baseMeta)(mkDeadFoldlLoop(true)));
  assert.match(
    optLive,
    /var vis gopurs_runtime\.Value = vis_loop/,
    "live read of res.P_a must reject dead foldl elimination",
  );
});

test("OwnedListLoops hoists StringIsASCII for immutable looped/multi-use string params and rejects mutated or single-use params", () => {
  const mkFn = (name, body) =>
    new Go.GoFunctionDecl({
      name: generated("StrMod")(name),
      params: [new Tuple("src", Go.TypeString.value)],
      result: Go.TypeInt64.value,
      body,
    });

  // Positive 1: immutable string param used inside a loop -> hoisted once at entry
  const loopedFn = mkFn(
    "Call_StrMod_looped",
    new Go.GoBlock([
      new Go.GoForRange("i := 0; i < len(src); i++", [
        new Go.GoAssign("__cu_s_1", new Go.GoVar("src")),
        Go.rawGo("if uint64(i) < uint64(len(__cu_s_1)) && gopurs_runtime.StringIsCachedASCII(__cu_s_1) { _ = i }"),
      ]),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  );

  // Positive 2: immutable string param used >= 2 times outside loop -> hoisted
  const multiFn = mkFn(
    "Call_StrMod_multi",
    new Go.GoBlock([
      new Go.GoAssign("__cu_s_1", new Go.GoVar("src")),
      Go.rawGo("if gopurs_runtime.StringIsCachedASCII(__cu_s_1) { _ = 1 }"),
      new Go.GoAssign("__cu_s_2", new Go.GoVar("src")),
      Go.rawGo("if gopurs_runtime.StringIsCachedASCII(__cu_s_2) { _ = 2 }"),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  );

  // Negative 1: mutated string param -> must NOT hoist
  const mutatedFn = mkFn(
    "Call_StrMod_mutated",
    new Go.GoBlock([
      new Go.GoForRange("i := 0; i < 2; i++", [
        new Go.GoMutate("src", Go.rawGo("src[1:]")),
        new Go.GoAssign("__cu_s_1", new Go.GoVar("src")),
        Go.rawGo("if gopurs_runtime.StringIsCachedASCII(__cu_s_1) { _ = i }"),
      ]),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  );

  // Negative 2: single non-loop use -> must NOT hoist (avoids O(n) scan for single O(1) index)
  const singleFn = mkFn(
    "Call_StrMod_single",
    new Go.GoBlock([
      new Go.GoAssign("__cu_s_1", new Go.GoVar("src")),
      Go.rawGo("if gopurs_runtime.StringIsCachedASCII(__cu_s_1) { _ = 1 }"),
      new Go.GoReturn(new Go.GoInt(0)),
    ]),
  );

  const [optLooped, optMulti, optMutated, optSingle] = OwnedListLoops.optimizeDecls(baseMeta)([
    loopedFn,
    multiFn,
    mutatedFn,
    singleFn,
  ]).map(printGoDecl);
  assert.match(optLooped, /__ascii_src := gopurs_runtime\.StringIsASCIIFast\(src\)/);
  assert.match(optLooped, /&& __ascii_src \{/);
  assert.match(optMulti, /__ascii_src := gopurs_runtime\.StringIsASCIIFast\(src\)/);
  assert.doesNotMatch(optMutated, /__ascii_src/, "mutated string parameter must not hoist ASCII check");
  assert.doesNotMatch(optSingle, /__ascii_src/, "single non-loop use must not hoist ASCII check");
});

test("OwnedListLoops propagates __ascii inter-procedurally, fuses ASCII byte comparisons and CharCode, and preserves UTF-16 fallback", (t) => {
  const symLeaf = generated("AscMod")("Call_AscMod_peek");
  const symTop = generated("AscMod")("Call_AscMod_run");
  const refLeaf = new Go.GoRef(new SymbolReference(symLeaf));

  const charAtStmts = (id, vName, sName, iExpr) => [
    new Go.GoAssign(`__cu_i_${id}`, iExpr),
    new Go.GoAssign(`__cu_s_${id}`, new Go.GoVar(sName)),
    Go.rawGo(`var __cu_c_${id} string`),
    Go.rawGo(`var __cu_ok_${id} bool`),
    Go.rawGo(
      `if uint64(__cu_i_${id}) < uint64(len(__cu_s_${id})) && gopurs_runtime.StringIsCachedASCII(__cu_s_${id}) { __cu_c_${id} = __cu_s_${id}[__cu_i_${id}:__cu_i_${id}+1]; __cu_ok_${id} = true } else { __cu_c_${id}, __cu_ok_${id} = gopurs_runtime.StringCharAtCU(__cu_i_${id}, __cu_s_${id}) }`,
    ),
    new Go.GoAssign(
      vName,
      new Go.GoStructValue(
        "Data.Maybe.Maybe",
        [Go.TypeString.value, Go.TypeBool.value],
        [new Go.GoVar(`__cu_c_${id}`), new Go.GoVar(`__cu_ok_${id}`)],
      ),
    ),
    new Go.GoMutate("_", new Go.GoVar(vName)),
  ];

  // Leaf uses charAt + ASCII byte match ('+') and charAt + CharCode
  const declLeaf = new Go.GoFunctionDecl({
    name: symLeaf,
    params: [new Tuple("src", Go.TypeString.value), new Tuple("pos", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      ...charAtStmts(1, "c1", "src", new Go.GoVar("pos")),
      Go.rawGo("var __t0 int64"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(
          "&&",
          Go.rawGo("c1.V1"),
          new Go.GoBinOp("==", new Go.GoSelector(new Go.GoVar("c1"), "V0"), new Go.GoString("+")),
        ),
        [new Go.GoReturn(new Go.GoInt(1000))],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("_ = __t0"),
      ...charAtStmts(2, "c2", "src", new Go.GoVar("pos")),
      new Go.GoIfElse(
        Go.rawGo("c2.V1"),
        [
          new Go.GoAssign(
            "code",
            new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "CharCode"), [
              new Go.GoSelector(new Go.GoVar("c2"), "V0"),
            ]),
          ),
          new Go.GoReturn(new Go.GoVar("code")),
        ],
        [],
      ),
      new Go.GoReturn(new Go.GoInt(-1)),
    ]),
  });

  // Top-level hoists __ascii_s (loop over s) and forwards to Call_AscMod_peek___gopurs_ascii
  const declTop = new Go.GoFunctionDecl({
    name: symTop,
    params: [new Tuple("s", Go.TypeString.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      Go.rawGo("var sum int64 = 0"),
      new Go.GoForRange("i := int64(0); i < 3; i++", [
        new Go.GoAssign("__cu_s_9", new Go.GoVar("s")),
        Go.rawGo("if uint64(i) < uint64(len(__cu_s_9)) && gopurs_runtime.StringIsCachedASCII(__cu_s_9) { _ = i }"),
        new Go.GoMutate(
          "sum",
          new Go.GoBinOp("+", new Go.GoVar("sum"), new Go.GoCall(refLeaf, [new Go.GoVar("s"), new Go.GoVar("i")])),
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("sum")),
    ]),
  });

  const optDecls = OwnedListLoops.optimizeDecls(baseMeta)([declLeaf, declTop]);
  const fullGo = optDecls.map(printGoDecl).join("\n\n");
  assert.match(
    fullGo,
    /func Call_AscMod_peek___gopurs_ascii\(src string, pos int64\) int64/,
    "must synthesize pure-ASCII ___gopurs_ascii worker without bool flag",
  );
  assert.match(
    fullGo,
    /Call_AscMod_peek___gopurs_ascii\(s, i\)/,
    "ASCII fast branch must call pure-ASCII worker directly",
  );
  assert.match(fullGo, /gopurs_runtime\.StringIsASCIIFast\(s\)/, "entry wrapper must dispatch via StringIsASCIIFast");
  assert.match(fullGo, /== \(byte\(43\)\)/, 'ASCII charAt + == "+" must lower to direct byte comparison (43)');
  assert.match(
    fullGo,
    /int64\(\(__cu_s_2\)\[__cu_i_2\]\)/,
    "ASCII charAt + CharCode must lower to direct byte int64 load",
  );

  // E2E Go execution checking ASCII ("+a"), EOF ("+"), and non-ASCII UTF-8 ("é+")!
  const out = runGoProgram(
    t,
    `package main
import (
	"fmt"
	"gopurs/output/gopurs_runtime"
)
${fullGo}
func main() {
	// "+a": pos 0 -> 1000 ('+'), pos 1 -> 97 ('a'), pos 2 -> -1 (EOF) => 1096
	// "é+": pos 0 -> 233 ('é'), pos 1 -> 1000 ('+'), pos 2 -> -1 (EOF) => 1232
	fmt.Printf("%d %d\\n", Call_AscMod_run("+a"), Call_AscMod_run("é+"))
}
`,
  );
  assert.equal(out, "1096 1232");
});
