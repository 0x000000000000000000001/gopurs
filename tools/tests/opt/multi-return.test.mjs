import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import * as MultiReturn from "../../../output/Gopurs.Opt.Calls.MultiReturn/index.js";

function runGoProgram(t, mainSource) {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-multi-return-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  writeFileSync(join(dir, "go.mod"), "module gopurs/output\n\ngo 1.22\n");
  const rtDir = join(dir, "gopurs_runtime");
  spawnSync("mkdir", ["-p", rtDir]);
  writeFileSync(join(rtDir, "runtime.go"), runtimeGoCode);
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

test("MultiReturn flattens nested Either/Tuple struct returns, preserves wrapper ABI, handles cold reassembly and tail calls", (t) => {
  const tupleTy = new Go.TypeStructValue("Data.Tuple.Tuple", [Go.TypeInt64.value, Go.TypeValue.value]);
  const eitherTy = new Go.TypeStructValue("Data.Either.Either", [Go.TypeInt64.value, tupleTy, Go.TypeBool.value]);

  const symStep = generated("M")("Call_M_step");
  const symTail = generated("M")("Call_M_tailWrap");
  const symDriver = generated("M")("Call_M_driver");
  const refStep = new Go.GoRef(new SymbolReference(symStep));
  const refTail = new Go.GoRef(new SymbolReference(symTail));

  // step(n): returns Right(Tuple(n+1, Int(n*2))) when n >= 0, else Left(-n)
  const declStep = new Go.GoFunctionDecl({
    name: symStep,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: eitherTy,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp("<", new Go.GoVar("n"), new Go.GoInt(0)),
        [
          new Go.GoReturn(
            new Go.GoStructValue(
              "Data.Either.Either",
              [Go.TypeInt64.value, tupleTy, Go.TypeBool.value],
              [
                new Go.GoPrefixOp("-", new Go.GoVar("n")),
                new Go.GoStructValue(
                  "Data.Tuple.Tuple",
                  [Go.TypeInt64.value, Go.TypeValue.value],
                  [new Go.GoInt(0), Go.rawGo("gopurs_runtime.Value{}")],
                ),
                Go.rawGo("false"),
              ],
            ),
          ),
        ],
        [],
      ),
      new Go.GoReturn(
        new Go.GoStructValue(
          "Data.Either.Either",
          [Go.TypeInt64.value, tupleTy, Go.TypeBool.value],
          [
            new Go.GoInt(0),
            new Go.GoStructValue(
              "Data.Tuple.Tuple",
              [Go.TypeInt64.value, Go.TypeValue.value],
              [
                new Go.GoBinOp("+", new Go.GoVar("n"), new Go.GoInt(1)),
                new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Int"), [
                  new Go.GoBinOp("*", new Go.GoVar("n"), new Go.GoInt(2)),
                ]),
              ],
            ),
            Go.rawGo("true"),
          ],
        ),
      ),
    ]),
  });

  // tailWrap(n): tail-calls step(n)
  const declTail = new Go.GoFunctionDecl({
    name: symTail,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: eitherTy,
    body: new Go.GoBlock([new Go.GoReturn(new Go.GoCall(refStep, [new Go.GoVar("n")]))]),
  });

  // driver(n): calls tailWrap(n), reads V2 via GoRaw and V1.V0 / V1.V1 via GoSelector, plus cold whole-struct read
  const declDriver = new Go.GoFunctionDecl({
    name: symDriver,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("res", new Go.GoCall(refTail, [new Go.GoVar("n")])),
      new Go.GoIfElse(
        Go.rawGo("res.V2"),
        [
          new Go.GoReturn(
            new Go.GoBinOp(
              "+",
              new Go.GoSelector(new Go.GoSelector(new Go.GoVar("res"), "V1"), "V0"),
              new Go.GoSelector(new Go.GoSelector(new Go.GoSelector(new Go.GoVar("res"), "V1"), "V1"), "IntVal"),
            ),
          ),
        ],
        [
          new Go.GoAssign("cold", new Go.GoVar("res")),
          new Go.GoReturn(new Go.GoPrefixOp("-", new Go.GoSelector(new Go.GoVar("cold"), "V0"))),
        ],
      ),
    ]),
  });

  const optDecls = MultiReturn.optimizeDecls("M")([declStep, declTail, declDriver]);
  const fullGo = optDecls.map(printGoDecl).join("\n\n");

  assert.match(fullGo, /func Call_M_step___gopurs_mret\(n int64\) \(int64, int64, gopurs_runtime\.Value, bool\)/);
  assert.match(fullGo, /func Call_M_tailWrap___gopurs_mret\(n int64\) \(int64, int64, gopurs_runtime\.Value, bool\)/);
  assert.match(fullGo, /return Call_M_step___gopurs_mret\(n\)/);
  assert.match(fullGo, /res__mr_0, res__mr_1, res__mr_2, res__mr_3 = Call_M_tailWrap___gopurs_mret\(n\)/);

  const out = runGoProgram(
    t,
    `package main
import (
	"fmt"
	"gopurs/output/gopurs_runtime"
)
${fullGo}
func main() {
	// driver(5): (5+1) + (5*2) = 16; driver(-7): -7
	// Also test wrapper ABI directly: Call_M_step(4) -> V1.V0=5, V1.V1.IntVal=8, V2=true
	w := Call_M_step(4)
	fmt.Printf("%d %d %d %d %v\\n", Call_M_driver(5), Call_M_driver(-7), w.V1.V0, w.V1.V1.IntVal, w.V2)
}
`,
  );
  assert.equal(out, "16 -7 5 8 true");
});

test("MultiReturn rejects mutated vars, opaque GoRaw refs, and isolates sibling lexical blocks", () => {
  const tupleTy = new Go.TypeStructValue("Data.Tuple.Tuple", [Go.TypeInt64.value, Go.TypeValue.value]);
  const eitherTy = new Go.TypeStructValue("Data.Either.Either", [Go.TypeInt64.value, tupleTy, Go.TypeBool.value]);

  const symLeaf = generated("N")("Call_N_leaf");
  const symBad = generated("N")("Call_N_bad");
  const symSibling = generated("N")("Call_N_sibling");
  const refLeaf = new Go.GoRef(new SymbolReference(symLeaf));

  const declLeaf = new Go.GoFunctionDecl({
    name: symLeaf,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: eitherTy,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoStructValue(
          "Data.Either.Either",
          [Go.TypeInt64.value, tupleTy, Go.TypeBool.value],
          [
            new Go.GoVar("n"),
            new Go.GoStructValue(
              "Data.Tuple.Tuple",
              [Go.TypeInt64.value, Go.TypeValue.value],
              [new Go.GoInt(1), Go.rawGo("gopurs_runtime.Value{}")],
            ),
            Go.rawGo("true"),
          ],
        ),
      ),
    ]),
  });

  // Opaque GoRaw mention of `v` must prevent unpacking at this call site.
  const declBad = new Go.GoFunctionDecl({
    name: symBad,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("v", new Go.GoCall(refLeaf, [new Go.GoVar("n")])),
      Go.rawGo("return opaque(v)"),
    ]),
  });

  const optBad = MultiReturn.optimizeDecls("N")([declLeaf, declBad]).map(printGoDecl).join("\n\n");
  assert.doesNotMatch(optBad, /___gopurs_mret/, "opaque GoRaw consumer must not trigger mret");

  // Sibling `{ ... }` blocks reusing the same local name `v` must stay isolated and both unpack cleanly.
  const declSibling = new Go.GoFunctionDecl({
    name: symSibling,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      Go.rawGo("var sum int64"),
      Go.rawGo("{"),
      new Go.GoAssign("v", new Go.GoCall(refLeaf, [new Go.GoVar("n")])),
      new Go.GoMutate("sum", new Go.GoSelector(new Go.GoVar("v"), "V0")),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoAssign("v", new Go.GoCall(refLeaf, [new Go.GoBinOp("+", new Go.GoVar("n"), new Go.GoInt(1))])),
      new Go.GoMutate(
        "sum",
        new Go.GoBinOp("+", new Go.GoVar("sum"), new Go.GoSelector(new Go.GoSelector(new Go.GoVar("v"), "V1"), "V0")),
      ),
      Go.rawGo("}"),
      new Go.GoReturn(new Go.GoVar("sum")),
    ]),
  });

  const optSibling = MultiReturn.optimizeDecls("N")([declLeaf, declSibling]).map(printGoDecl).join("\n\n");
  assert.match(optSibling, /v__mr_0, _, _, _ = Call_N_leaf___gopurs_mret\(n\)/);
  assert.match(optSibling, /_, v__mr_1, _, _ = Call_N_leaf___gopurs_mret\(/);

  // GoFuncLit body binding `_sv := leaf(n)` whose only read is in the trailing return expr must unpack `_sv` inside ret.
  const symFuncLit = generated("N")("Call_N_funcLitWrap");
  const declFuncLit = new Go.GoFunctionDecl({
    name: symFuncLit,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoCall(
          new Go.GoFuncLit(
            [],
            [new Go.GoAssign("_sv", new Go.GoCall(refLeaf, [new Go.GoVar("n")]))],
            new Go.GoBinOp(
              "+",
              new Go.GoSelector(new Go.GoVar("_sv"), "V0"),
              new Go.GoSelector(new Go.GoSelector(new Go.GoVar("_sv"), "V1"), "V0"),
            ),
            Go.TypeInt64.value,
          ),
          [],
        ),
      ),
    ]),
  });

  const optFuncLit = MultiReturn.optimizeDecls("N")([declLeaf, declFuncLit]).map(printGoDecl).join("\n\n");
  assert.match(optFuncLit, /_sv__mr_0, _sv__mr_1, _, _ = Call_N_leaf___gopurs_mret\(n\)/);
  assert.doesNotMatch(optFuncLit, /_sv\.V/, "GoFuncLit return expression must not retain unpacked _sv references");
});

test("MultiReturn eliminates dead-branch Either rebox IIFEs, unpacks zero-value structs, and prunes unused leaf declarations", (t) => {
  const innerTuple = new Go.TypeStructValue("Data.Tuple.Tuple", [Go.TypeInt64.value, Go.TypeInt64.value]);
  const srcEither = new Go.TypeStructValue("Data.Either.Either", [Go.TypeInt64.value, innerTuple, Go.TypeBool.value]);
  const dstEither = new Go.TypeStructValue("Data.Either.Either", [
    Go.TypeInt64.value,
    Go.TypeValue.value,
    Go.TypeBool.value,
  ]);

  const symSrc = generated("Z")("Call_Z_src");
  const symRelay = generated("Z")("Call_Z_relay");
  const symDriver = generated("Z")("Call_Z_driver");
  const refSrc = new Go.GoRef(new SymbolReference(symSrc));
  const refRelay = new Go.GoRef(new SymbolReference(symRelay));

  // src(n): returns zero-arg GoStructValue on Left, and concrete Right on n >= 0.
  const declSrc = new Go.GoFunctionDecl({
    name: symSrc,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: srcEither,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        new Go.GoBinOp("<", new Go.GoVar("n"), new Go.GoInt(0)),
        [
          new Go.GoReturn(
            new Go.GoStructValue(
              "Data.Either.Either",
              [Go.TypeInt64.value, innerTuple, Go.TypeBool.value],
              [
                new Go.GoPrefixOp("-", new Go.GoVar("n")),
                new Go.GoStructValue("Data.Tuple.Tuple", [Go.TypeInt64.value, Go.TypeInt64.value], []),
                Go.rawGo("false"),
              ],
            ),
          ),
        ],
        [],
      ),
      new Go.GoReturn(
        new Go.GoStructValue(
          "Data.Either.Either",
          [Go.TypeInt64.value, innerTuple, Go.TypeBool.value],
          [
            new Go.GoInt(0),
            new Go.GoStructValue(
              "Data.Tuple.Tuple",
              [Go.TypeInt64.value, Go.TypeInt64.value],
              [new Go.GoVar("n"), new Go.GoBinOp("*", new Go.GoVar("n"), new Go.GoInt(3))],
            ),
            Go.rawGo("true"),
          ],
        ),
      ),
    ]),
  });

  // relay(n): binds res := src(n); when !res.V2 returns a GoConversions-style Either rebox IIFE of res
  // (whose V2 branch is statically dead because res.V2 is known false!).
  const reboxIife = new Go.GoCall(
    new Go.GoFuncBlock(
      [],
      [
        new Go.GoAssign("_sv", new Go.GoVar("res")),
        new Go.GoIfElse(
          new Go.GoSelector(new Go.GoVar("_sv"), "V2"),
          [
            new Go.GoReturn(
              new Go.GoStructValue(
                "Data.Either.Either",
                [Go.TypeInt64.value, Go.TypeValue.value, Go.TypeBool.value],
                [
                  new Go.GoInt(0),
                  new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Int"), [
                    new Go.GoSelector(new Go.GoSelector(new Go.GoVar("_sv"), "V1"), "V1"),
                  ]),
                  Go.rawGo("true"),
                ],
              ),
            ),
          ],
          [],
        ),
        new Go.GoReturn(
          new Go.GoStructValue(
            "Data.Either.Either",
            [Go.TypeInt64.value, Go.TypeValue.value, Go.TypeBool.value],
            [new Go.GoSelector(new Go.GoVar("_sv"), "V0"), Go.rawGo("gopurs_runtime.Value{}"), Go.rawGo("false")],
          ),
        ),
      ],
      dstEither,
    ),
    [],
  );

  const declRelay = new Go.GoFunctionDecl({
    name: symRelay,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: dstEither,
    body: new Go.GoBlock([
      new Go.GoAssign("res", new Go.GoCall(refSrc, [new Go.GoVar("n")])),
      new Go.GoIfElse(
        new Go.GoPrefixOp("!", new Go.GoSelector(new Go.GoVar("res"), "V2")),
        [new Go.GoReturn(reboxIife)],
        [
          new Go.GoReturn(
            new Go.GoStructValue(
              "Data.Either.Either",
              [Go.TypeInt64.value, Go.TypeValue.value, Go.TypeBool.value],
              [
                new Go.GoInt(0),
                new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "Int"), [
                  new Go.GoSelector(new Go.GoSelector(new Go.GoVar("res"), "V1"), "V1"),
                ]),
                Go.rawGo("true"),
              ],
            ),
          ),
        ],
      ),
    ]),
  });

  // driver(n): calls relay(n) so relay also gets a ___gopurs_mret companion whose dead-branch rebox collapses.
  const declDriver = new Go.GoFunctionDecl({
    name: symDriver,
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("out", new Go.GoCall(refRelay, [new Go.GoVar("n")])),
      new Go.GoIfElse(
        new Go.GoSelector(new Go.GoVar("out"), "V2"),
        [new Go.GoReturn(new Go.GoSelector(new Go.GoSelector(new Go.GoVar("out"), "V1"), "IntVal"))],
        [new Go.GoReturn(new Go.GoPrefixOp("-", new Go.GoSelector(new Go.GoVar("out"), "V0")))],
      ),
    ]),
  });

  const optDecls = MultiReturn.optimizeDecls("Z")([declSrc, declRelay, declDriver]);
  const fullGo = optDecls.map(printGoDecl).join("\n\n");

  // Zero-arg struct must unpack directly to int64(0), int64(0) without __mr_slot_ temporary
  assert.doesNotMatch(fullGo, /__mr_slot_/, "zero-arg struct and dead-branch rebox must not emit __mr_slot_");
  // res__mr_1 (V1.V0) is never read anywhere once rebox IIFE collapses -> pruned to `_`
  assert.match(fullGo, /res__mr_0, _, res__mr_2, res__mr_3 = Call_Z_src___gopurs_mret\(n\)/);
  assert.doesNotMatch(fullGo, /var res__mr_1 /, "unused mret leaf declaration must be pruned");

  const out = runGoProgram(
    t,
    `package main
import (
	"fmt"
	"gopurs/output/gopurs_runtime"
)
${fullGo}
func main() {
	a := Call_Z_relay(4)
	b := Call_Z_relay(-9)
	fmt.Printf("%d %v %d %v %d %d\\n", a.V1.IntVal, a.V2, b.V0, b.V2, Call_Z_driver(4), Call_Z_driver(-9))
}
`,
  );
  assert.equal(out, "12 true 9 false 12 -9");
});
