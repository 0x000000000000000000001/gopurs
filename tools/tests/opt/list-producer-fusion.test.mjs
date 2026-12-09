import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import * as ListProducerFusion from "../../../output/Gopurs.Opt.Fusion.ListProducerFusion/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";

function runGoProgram(t, mainSource) {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-lpf-"));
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

const consSym = generated("Data_List_Types")("Constructor_Data_List_Types_Cons");
const consIntPtrTy = new Go.TypeStructPointer({
  baseStructName: "Data_Data_List_Types_Cons",
  fullName: "Data.List.Types.List",
  structName: "Constructor_Data_List_Types_Cons",
  symbol: consSym,
  fullPath: "Constructor_Data_List_Types_Cons[int64]",
  typeArgs: [Go.TypeInt64.value],
});

const int64Lit = (n) => new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(n)]);
const intSub = (a, b) => new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "IntSub"), [a, b]);
const intAdd = (a, b) => new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "IntAdd"), [a, b]);
const consInt = (head, tail) => new Go.GoConstructor("1358893437", consSym, [Go.TypeInt64.value], [head, tail]);
const nilCons = Go.rawGo("(*Constructor_Data_List_Types_Cons[int64])(nil)");

function mkBuilder(name, cmpOp, stopExpr, isUp, step, elemExpr) {
  const nextK = isUp ? intAdd(new Go.GoVar("k"), int64Lit(step)) : intSub(new Go.GoVar("k"), int64Lit(step));
  return new Go.GoFunctionDecl({
    name: generated("TestMod")(name),
    params: [new Tuple("k_loop", Go.TypeInt64.value), new Tuple("acc_loop", consIntPtrTy)],
    result: consIntPtrTy,
    body: new Go.GoFor("build", [
      Go.rawGo("var k int64 = k_loop"),
      Go.rawGo("_ = k"),
      Go.rawGo("var acc *Constructor_Data_List_Types_Cons[int64] = acc_loop"),
      Go.rawGo("_ = acc"),
      Go.rawGo("{"),
      new Go.GoIfElse(new Go.GoBinOp(cmpOp, new Go.GoVar("k"), stopExpr), [new Go.GoReturn(new Go.GoVar("acc"))], []),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoMutate("k_loop", nextK),
      new Go.GoMutate("acc_loop", consInt(elemExpr, new Go.GoVar("acc"))),
      new Go.GoContinue("build"),
      Go.rawGo("}"),
    ]),
  });
}

test("ListProducerFusion: fuses peeled cold-branch countdown, direct step-2 countdown, and countup producers with exact FIFO order", (t) => {
  const buildDownEq = mkBuilder("Call_TestMod_buildDownEq", "==", int64Lit(0), false, 1, new Go.GoVar("k"));
  const coldDecl = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod___gopurs_cold_branch_1"),
    params: [new Tuple("cold_arg_0", Go.TypeInt64.value)],
    result: consIntPtrTy,
    body: new Go.GoBlock([
      new Go.GoReturn(
        new Go.GoCall(new Go.GoRef(new SymbolReference(generated("TestMod")("Call_TestMod_buildDownEq"))), [
          intSub(new Go.GoVar("cold_arg_0"), int64Lit(1)),
          consInt(new Go.GoVar("cold_arg_0"), nilCons),
        ]),
      ),
    ]),
  });

  // Peeled consumer matching PBO + ControlExprs + ListOps.fuseLetZipReverse pattern
  const peeledConsumer = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_runPeeled"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      Go.rawGo("var __t6 *Constructor_Data_List_Types_Cons[int64]"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp("==", new Go.GoVar("n"), int64Lit(0)),
        [new Go.GoMutate("__t6", nilCons), Go.rawGo("goto end_branch_6")],
        [],
      ),
      Go.rawGo("}"),
      new Go.GoMutate(
        "__t6",
        new Go.GoCall(new Go.GoRef(new SymbolReference(generated("TestMod")("Call_TestMod___gopurs_cold_branch_1"))), [
          new Go.GoVar("n"),
        ]),
      ),
      Go.rawGo("end_branch_6:"),
      new Go.GoReturn(
        new Go.GoCall(
          new Go.GoFuncLit(
            [],
            [
              new Go.GoAssign("cur", new Go.GoVar("__t6")),
              new Go.GoAssign(
                "buf",
                new Go.GoCall(new Go.GoVar("make"), [Go.rawGo("[]int64"), new Go.GoInt(0), new Go.GoInt(256)]),
              ),
              new Go.GoForRange("; cur != nil; cur = cur.V1", [
                new Go.GoMutate(
                  "buf",
                  new Go.GoCall(new Go.GoVar("append"), [
                    new Go.GoVar("buf"),
                    new Go.GoSelector(new Go.GoVar("cur"), "V0"),
                  ]),
                ),
              ]),
              new Go.GoAssign("hash", int64Lit(0)),
              new Go.GoForRange("_, x := range buf", [
                new Go.GoMutate(
                  "hash",
                  new Go.GoBinOp("+", new Go.GoBinOp("*", new Go.GoVar("hash"), int64Lit(31)), new Go.GoVar("x")),
                ),
              ]),
            ],
            new Go.GoVar("hash"),
            Go.TypeInt64.value,
          ),
          [],
        ),
      ),
    ]),
  });

  // Direct call step-2 countdown (k <= 0, elem = k * 2)
  const buildStep2 = mkBuilder(
    "Call_TestMod_buildStep2",
    "<=",
    int64Lit(0),
    false,
    2,
    new Go.GoBinOp("*", new Go.GoVar("k"), int64Lit(2)),
  );
  const directStep2Consumer = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_runStep2"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "xs",
        new Go.GoCall(new Go.GoRef(new SymbolReference(generated("TestMod")("Call_TestMod_buildStep2"))), [
          new Go.GoVar("n"),
          nilCons,
        ]),
      ),
      new Go.GoAssign("cur", new Go.GoVar("xs")),
      new Go.GoAssign("hash", int64Lit(0)),
      new Go.GoForRange("; cur != nil; cur = cur.V1", [
        new Go.GoMutate(
          "hash",
          new Go.GoBinOp(
            "+",
            new Go.GoBinOp("*", new Go.GoVar("hash"), int64Lit(17)),
            new Go.GoSelector(new Go.GoVar("cur"), "V0"),
          ),
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("hash")),
    ]),
  });

  // Direct call countup (k >= 5, step 1)
  const buildUp = mkBuilder("Call_TestMod_buildUp", ">=", int64Lit(5), true, 1, new Go.GoVar("k"));
  const directUpConsumer = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_runUp"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "xs",
        new Go.GoCall(new Go.GoRef(new SymbolReference(generated("TestMod")("Call_TestMod_buildUp"))), [
          new Go.GoVar("n"),
          nilCons,
        ]),
      ),
      new Go.GoAssign("cur", new Go.GoVar("xs")),
      new Go.GoAssign("hash", int64Lit(0)),
      new Go.GoForRange("; cur != nil; cur = cur.V1", [
        new Go.GoMutate(
          "hash",
          new Go.GoBinOp(
            "+",
            new Go.GoBinOp("*", new Go.GoVar("hash"), int64Lit(13)),
            new Go.GoSelector(new Go.GoVar("cur"), "V0"),
          ),
        ),
      ]),
      new Go.GoReturn(new Go.GoVar("hash")),
    ]),
  });

  const outDecls = ListProducerFusion.optimizeDecls("TestMod")([
    buildDownEq,
    coldDecl,
    peeledConsumer,
    buildStep2,
    directStep2Consumer,
    buildUp,
    directUpConsumer,
  ]);
  const printed = outDecls.map(printGoDecl).join("\n");
  assert.match(printed, /__lp_cur_start/, "must emit fused counter loop");
  assert.match(printed, /__lp_cur_cap/, "must pre-size temp slice buffer from trip count");
  assert.doesNotMatch(
    printGoDecl(outDecls[2]),
    /Call_TestMod___gopurs_cold_branch_1/,
    "peeled cold wrapper must be eliminated from fused consumer",
  );

  const out = runGoProgram(
    t,
    `package main
import (
	"fmt"
	gopurs_runtime "gopurs/output/gopurs_runtime"
)
type Constructor_Data_List_Types_Cons[A any] struct { Rc uint32; V0 A; V1 *Constructor_Data_List_Types_Cons[A] }
${printed}
func refHash(xs *Constructor_Data_List_Types_Cons[int64], base int64) int64 {
	var h int64
	for p := xs; p != nil; p = p.V1 { h = h*base + p.V0 }
	return h
}
func main() {
	for _, n := range []int64{0, 1, 5, 10} {
		got := Call_TestMod_runPeeled(n)
		want := refHash(Call_TestMod_buildDownEq(n, nil), 31)
		if got != want { panic(fmt.Sprintf("peeled(%d): got %d want %d", n, got, want)) }
	}
	for _, n := range []int64{-3, 0, 1, 2, 5, 6, 9} {
		got := Call_TestMod_runStep2(n)
		want := refHash(Call_TestMod_buildStep2(n, nil), 17)
		if got != want { panic(fmt.Sprintf("step2(%d): got %d want %d", n, got, want)) }
	}
	for _, n := range []int64{0, 2, 4, 5, 8} {
		got := Call_TestMod_runUp(n)
		want := refHash(Call_TestMod_buildUp(n, nil), 13)
		if got != want { panic(fmt.Sprintf("up(%d): got %d want %d", n, got, want)) }
	}
	fmt.Println("all-matched")
}
`,
  );
  assert.equal(out, "all-matched");
});

test("ListProducerFusion: fail-closed when list escapes after loop, cur.V1 is read inside body, or elemExpr is impure", () => {
  const buildPure = mkBuilder("Call_TestMod_buildPure", "==", int64Lit(0), false, 1, new Go.GoVar("k"));
  const buildImpure = mkBuilder(
    "Call_TestMod_buildImpure",
    "==",
    int64Lit(0),
    false,
    1,
    new Go.GoCall(new Go.GoVar("sideEffect"), [new Go.GoVar("k")]),
  );

  // Negative 1: xs escapes after loop
  const escapingConsumer = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_escaping"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: consIntPtrTy,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "xs",
        new Go.GoCall(new Go.GoRef(new SymbolReference(generated("TestMod")("Call_TestMod_buildPure"))), [
          new Go.GoVar("n"),
          nilCons,
        ]),
      ),
      new Go.GoAssign("cur", new Go.GoVar("xs")),
      new Go.GoForRange("; cur != nil; cur = cur.V1", [
        new Go.GoMutate("_", new Go.GoSelector(new Go.GoVar("cur"), "V0")),
      ]),
      new Go.GoReturn(new Go.GoVar("xs")),
    ]),
  });

  // Negative 2: cur.V1 inspected inside loop body
  const tailReadConsumer = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_tailRead"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "xs",
        new Go.GoCall(new Go.GoRef(new SymbolReference(generated("TestMod")("Call_TestMod_buildPure"))), [
          new Go.GoVar("n"),
          nilCons,
        ]),
      ),
      new Go.GoAssign("cur", new Go.GoVar("xs")),
      new Go.GoForRange("; cur != nil; cur = cur.V1", [
        new Go.GoMutate("_", new Go.GoSelector(new Go.GoVar("cur"), "V1")),
      ]),
      new Go.GoReturn(int64Lit(0)),
    ]),
  });

  // Negative 3: impure producer
  const impureConsumer = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_impure"),
    params: [new Tuple("n", Go.TypeInt64.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "xs",
        new Go.GoCall(new Go.GoRef(new SymbolReference(generated("TestMod")("Call_TestMod_buildImpure"))), [
          new Go.GoVar("n"),
          nilCons,
        ]),
      ),
      new Go.GoAssign("cur", new Go.GoVar("xs")),
      new Go.GoForRange("; cur != nil; cur = cur.V1", [
        new Go.GoMutate("_", new Go.GoSelector(new Go.GoVar("cur"), "V0")),
      ]),
      new Go.GoReturn(int64Lit(0)),
    ]),
  });

  const outDecls = ListProducerFusion.optimizeDecls("TestMod")([
    buildPure,
    buildImpure,
    escapingConsumer,
    tailReadConsumer,
    impureConsumer,
  ]);
  const printed = outDecls.map(printGoDecl).join("\n");
  assert.doesNotMatch(printed, /__lp_/, "escaping, tail-inspecting, or impure consumers must fail closed");
});
