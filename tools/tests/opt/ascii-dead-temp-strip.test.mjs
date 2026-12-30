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
import { generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoFile } from "../../../output/Gopurs.Ast.Printer/index.js";
import { simplifyAsciiTrue } from "../../../output/Gopurs.Opt.Linear.OwnedListLoops.AsciiVersion.DominatedChars/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";

test("simplifyAsciiTrue strips unused Go temp declarations with non-empty imports after branch truncation", (t) => {
  // Reproduces the exact AST shape emitted for nested continue-only branches inside an
  // ASCII-specialized loop: `var __t37 gopurs_runtime.Value` has `imports: ["gopurs_runtime"]`,
  // and once dead code after `continue` and its unused `end_branch_37:` label are removed,
  // `var __t37 gopurs_runtime.Value` and unused `var __t32 gopurs_runtime.Value` must be stripped
  // so Go never fails with "declared and not used: __t37".
  const loopLabel = "exec_loop";
  const body = new Go.GoFor(loopLabel, [
    Go.rawGo("if false { continue exec_loop }"),
    Go.rawGo("if i >= n { return gopurs_runtime.Int(acc) }"),
    Go.rawGo("{"),
    Go.rawGo("var __t37 gopurs_runtime.Value"),
    Go.rawGo("{"),
    new Go.GoIfElse(
      new Go.GoBinOp("==", new Go.GoIndex(new Go.GoVar("s"), new Go.GoVar("i")), Go.rawGo("byte(92)")),
      [
        Go.rawGo("var __t32 gopurs_runtime.Value"),
        Go.rawGo("_ = __t32"),
        Go.rawGo("{"),
        new Go.GoIfElse(
          new Go.GoBinOp("<", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1)), new Go.GoVar("n")),
          [
            new Go.GoMutate("acc", new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoInt(2))),
            new Go.GoMutate("i", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(2))),
            new Go.GoContinue(loopLabel),
          ],
          [],
        ),
        Go.rawGo("}"),
        Go.rawGo("{"),
        new Go.GoMutate("acc", new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoInt(1))),
        new Go.GoMutate("i", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
        new Go.GoContinue(loopLabel),
        Go.rawGo("}"),
        new Go.GoMutate("__t37", new Go.GoVar("__t32")),
        Go.rawGo("goto end_branch_37"),
      ],
      [],
    ),
    Go.rawGo("}"),
    Go.rawGo("{"),
    new Go.GoMutate("acc", new Go.GoBinOp("+", new Go.GoVar("acc"), new Go.GoInt(3))),
    new Go.GoMutate("i", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
    new Go.GoContinue(loopLabel),
    Go.rawGo("}"),
    Go.rawGo("end_branch_37:"),
    new Go.GoMutate("__t38", new Go.GoVar("__t37")),
    Go.rawGo("}"),
    Go.rawGo("return gopurs_runtime.Int(acc)"),
  ]);

  const simplified = simplifyAsciiTrue(emptyMap)(emptySet)(body);
  // Running simplifyAsciiTrue a second time (matching propagateAsciiDecls + versionAsciiLoops) must be idempotent.
  const simplifiedTwice = simplifyAsciiTrue(emptyMap)(emptySet)(simplified);

  const rendered = printGoFile({
    packageName: "purescript",
    imports: ["gopurs/output/gopurs_runtime"],
    declarationGroups: [
      [
        new Go.GoFunctionDecl({
          name: generated("AsciiDeadTemp")("Exec_AsciiDeadTemp_scan___gopurs_ascii"),
          params: [
            new Tuple("s", Go.TypeString.value),
            new Tuple("n", Go.TypeInt64.value),
            new Tuple("i", Go.TypeInt64.value),
            new Tuple("acc", Go.TypeInt64.value),
          ],
          result: Go.TypeValue.value,
          body: simplifiedTwice,
        }),
      ],
    ],
  });

  assert.doesNotMatch(rendered, /var __t37\b/, "unused Value temp __t37 must be stripped");
  assert.doesNotMatch(rendered, /var __t32\b/, "unused Value temp __t32 must be stripped");
  assert.doesNotMatch(rendered, /end_branch_37:/, "unused label end_branch_37 must be stripped");

  const dir = mkdtempSync(join(tmpdir(), "gopurs-ascii-dead-temp-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  mkdirSync(join(dir, "gopurs_runtime"), { recursive: true });
  mkdirSync(join(dir, "purescript"), { recursive: true });
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.24.0\n");
  writeFileSync(join(dir, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(join(dir, "purescript/AsciiDeadTemp.go"), rendered);
  writeFileSync(
    join(dir, "purescript/ascii_dead_temp_test.go"),
    `package purescript

import "testing"

func TestAsciiDeadTempScan(t *testing.T) {
\t// "\\\\a" -> backslash branch (+2, i+=2), then "b" (+3, i+=1) => 5
\tgot := Exec_AsciiDeadTemp_scan___gopurs_ascii("\\\\ab", 3, 0, 0).IntVal
\tif got != 5 {
\t\tt.Fatalf("expected 5, got %d", got)
\t}
\t// trailing "\\" -> fallback inner branch (+1, i+=1) => 1
\tgot2 := Exec_AsciiDeadTemp_scan___gopurs_ascii("\\\\", 1, 0, 0).IntVal
\tif got2 != 1 {
\t\tt.Fatalf("expected 1, got %d", got2)
\t}
}
`,
  );

  const run = spawnSync("go", ["test", "-v", "./purescript"], {
    cwd: dir,
    encoding: "utf8",
    env: { ...process.env, GOWORK: "off", GOTOOLCHAIN: "local", GOFLAGS: "" },
  });
  assert.equal(run.status, 0, `go test failed:\n${run.stdout}\n${run.stderr}`);
});
