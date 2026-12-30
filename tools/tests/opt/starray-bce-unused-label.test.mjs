import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";

const maybeIntTy = new Go.TypeStructValue("Data.Maybe.Maybe", [Go.TypeInt64.value, Go.TypeBool.value]);

test("STArrayLoops prunes dead end_branch labels after known-Just folding in counted fast-path clones", (t) => {
  const skipFn = new Go.GoFunctionDecl({
    name: generated("M")("Call_M_skipUntilChar"),
    params: [
      new Tuple("u_0", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("len_1", Go.TypeInt64.value),
      new Tuple("start_2", Go.TypeInt64.value),
      new Tuple("target_3", Go.TypeInt64.value),
    ],
    result: maybeIntTy,
    body: new Go.GoBlock([
      new Go.GoMutate("var i_5_loop int64", new Go.GoVar("start_2")),
      Go.rawGo("_ = i_5_loop"),
      new Go.GoFor("go_loop_0", [
        Go.rawGo("var i_5 int64 = i_5_loop"),
        Go.rawGo("_ = i_5"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i_5"), new Go.GoVar("len_1")),
          [
            new Go.GoReturn(
              new Go.GoStructValue(
                "Data.Maybe.Maybe",
                [Go.TypeInt64.value, Go.TypeBool.value],
                [new Go.GoInt(0), Go.rawGo("false")],
              ),
            ),
          ],
          [],
        ),
        new Go.GoAssign("arrayIndex_arg_2", new Go.GoVar("u_0")),
        new Go.GoAssign("arrayIndex_arg_3", new Go.GoVar("i_5")),
        new Go.GoAssign(
          "arrayIndex_res_4",
          new Go.GoStructValue(
            "Data.Maybe.Maybe",
            [Go.TypeInt64.value, Go.TypeBool.value],
            [new Go.GoInt(0), Go.rawGo("false")],
          ),
        ),
        new Go.GoIfElse(
          new Go.GoBinOp(
            "<",
            new Go.GoCall(new Go.GoVar("uint64"), [new Go.GoVar("arrayIndex_arg_3")]),
            new Go.GoCall(new Go.GoVar("uint64"), [
              new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("arrayIndex_arg_2")]),
            ]),
          ),
          [
            new Go.GoMutate(
              "arrayIndex_res_4",
              new Go.GoStructValue(
                "Data.Maybe.Maybe",
                [Go.TypeInt64.value, Go.TypeBool.value],
                [new Go.GoIndex(new Go.GoVar("arrayIndex_arg_2"), new Go.GoVar("arrayIndex_arg_3")), Go.rawGo("true")],
              ),
            ),
          ],
          [],
        ),
        new Go.GoAssign("cur", new Go.GoVar("arrayIndex_res_4")),
        Go.rawGo("var __t5 bool"),
        new Go.GoBlock([
          new Go.GoIfElse(
            new Go.GoPrefixOp("!", new Go.GoSelector(new Go.GoVar("cur"), "V1")),
            [new Go.GoMutate("__t5", Go.rawGo("false")), Go.rawGo("goto end_branch_5")],
            [],
          ),
        ]),
        new Go.GoBlock([
          new Go.GoMutate(
            "__t5",
            new Go.GoBinOp(
              "&&",
              new Go.GoSelector(new Go.GoVar("cur"), "V1"),
              new Go.GoBinOp("==", new Go.GoSelector(new Go.GoVar("cur"), "V0"), new Go.GoVar("target_3")),
            ),
          ),
        ]),
        Go.rawGo("end_branch_5:"),
        new Go.GoIfElse(
          new Go.GoVar("__t5"),
          [
            new Go.GoReturn(
              new Go.GoStructValue(
                "Data.Maybe.Maybe",
                [Go.TypeInt64.value, Go.TypeBool.value],
                [new Go.GoBinOp("+", new Go.GoVar("i_5"), new Go.GoInt(1)), Go.rawGo("true")],
              ),
            ),
          ],
          [],
        ),
        new Go.GoMutate("i_5_loop", new Go.GoBinOp("+", new Go.GoVar("i_5"), new Go.GoInt(1))),
        new Go.GoContinue("go_loop_0"),
      ]),
    ]),
  });

  const optimized = STArrayLoops.optimizeDecls("M")([skipFn]);
  const code = optimized.map(printGoDecl).join("\n");
  assert.match(code, /__st_sub_go_loop_0_0/, "fast-path BCE sub-slice clone should still trigger");
  assert.doesNotMatch(code, /end_branch_5_f0:/, "dead fast-path label must be pruned");
  assert.match(code, /end_branch_5:/, "slow-path label with live goto must remain");

  const directory = mkdtempSync(join(tmpdir(), "gopurs-bce-dead-label-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), runtimeGoCode);
  writeFileSync(
    join(directory, "main.go"),
    `package main
import "fmt"
${code}
func main() {
  xs := []int64{10, 20, 30, 40}
  r1 := Call_M_skipUntilChar(xs, 4, 0, 30)
  r2 := Call_M_skipUntilChar(xs, 4, 0, 99)
  r3 := Call_M_skipUntilChar(xs, 10, 0, 40)
  if !r1.V1 || r1.V0 != 3 || r2.V1 || !r3.V1 || r3.V0 != 4 {
    panic(fmt.Sprintf("unexpected results: %v %v %v", r1, r2, r3))
  }
  fmt.Println("bce dead label pruned ok")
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
  assert.equal(result.stdout.trim(), "bce dead label pruned ok");
});
