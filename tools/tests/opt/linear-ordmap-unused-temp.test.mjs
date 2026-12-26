import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as LinearOrdMapLoops from "../../../output/Gopurs.Opt.Linear.LinearOrdMapLoops/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";

test("LinearOrdMapLoops marks dead branch-result carrier temporaries used after Finish rewrite", (t) => {
  const params = [new Tuple("j_3", Go.TypeInt64.value), new Tuple("acc_4", Go.TypeValue.value)];
  const loop = new Go.GoFor("go_loop", [
    Go.rawGo("var j_3 int64 = j_3_loop"),
    Go.rawGo("_ = j_3"),
    Go.rawGo("var acc_4 gopurs_runtime.Value = acc_4_loop"),
    Go.rawGo("_ = acc_4"),
    Go.rawGo("var __t5 gopurs_runtime.Value"),
    new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp(">=", new Go.GoVar("j_3"), new Go.GoVar("n")),
        [new Go.GoMutate("__t5", new Go.GoVar("acc_4")), Go.rawGo("goto end_branch_5")],
        [],
      ),
    ]),
    new Go.GoBlock([
      new Go.GoMutate("j_3_loop", new Go.GoBinOp("+", new Go.GoVar("j_3"), new Go.GoInt(1))),
      new Go.GoMutate(
        "acc_4_loop",
        new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "OrdMapInsertInt"), [
          new Go.GoVar("j_3"),
          new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Int"), [
            new Go.GoBinOp("*", new Go.GoVar("j_3"), new Go.GoInt(10)),
          ]),
          new Go.GoVar("acc_4"),
        ]),
      ),
      new Go.GoContinue("go_loop"),
    ]),
    Go.rawGo("end_branch_5:"),
    new Go.GoReturn(new Go.GoVar("__t5")),
  ]);

  const optimized = LinearOrdMapLoops.optimize(params)(loop);
  const code = printGoExpr(optimized);
  assert.match(code, /OrdMapBeginInt/);
  assert.match(code, /__ordTx_acc_4\.Finish\(\)/);
  assert.match(code, /_ = __t5/);

  const directory = mkdtempSync(join(tmpdir(), "gopurs-ordmap-unused-tmp-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(
    join(directory, "main.go"),
    `package main
import ("fmt"; "gopurs/output/gopurs_runtime")
func buildMap(n int64) gopurs_runtime.Value {
  var j_3_loop int64 = 0
  _ = j_3_loop
  var acc_4_loop gopurs_runtime.Value = gopurs_runtime.OrdMapEmptyVal
  _ = acc_4_loop
  ${code}
}
func main() {
  m := buildMap(5)
  v, ok := gopurs_runtime.OrdMapLookupInt(3, m)
  if !ok || v.IntVal != 30 || gopurs_runtime.OrdMapSize(m) != 5 {
    panic(fmt.Sprintf("unexpected map: ok=%v v=%v size=%d", ok, v.IntVal, gopurs_runtime.OrdMapSize(m)))
  }
  fmt.Println("ordmap unused temp ok")
}
`,
  );
  const result = spawnSync("go", ["run", "."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 60_000,
    env: { ...process.env, GOWORK: "off", GOTOOLCHAIN: "local" },
  });
  assert.ifError(result.error);
  assert.equal(result.status, 0, result.stdout + result.stderr);
  assert.equal(result.stdout.trim(), "ordmap unused temp ok");
});
