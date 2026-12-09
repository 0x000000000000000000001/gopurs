import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as CharCodeLoops from "../../../output/Gopurs.Opt.Loops.CharCodeLoops/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { generated, SymbolReference } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";

function runGoProgram(t, mainSource) {
  const dir = mkdtempSync(join(tmpdir(), "gopurs-charcode-"));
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

const int64Lit = (n) => new Go.GoCall(new Go.GoVar("int64"), [new Go.GoInt(n)]);

test("CharCodeLoops: synthesizes ___gopurs_charcode companion, folds goto chains, and matches UTF-16 DecodeCodeUnitInt parity", (t) => {
  const transformSym = generated("TestMod")("Call_TestMod_xform");
  const maybeValTy = new Go.TypeStructValue("Data.Maybe.Maybe", [Go.TypeValue.value, Go.TypeBool.value]);
  const transformDecl = new Go.GoFunctionDecl({
    name: transformSym,
    params: [new Tuple("c_0", Go.TypeString.value)],
    result: Go.TypeString.value,
    body: new Go.GoBlock([
      new Go.GoAssign(
        "code",
        new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "CharCode"), [new Go.GoVar("c_0")]),
      ),
      Go.rawGo("var __t2 int64"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp(
          "&&",
          new Go.GoBinOp(">=", new Go.GoVar("code"), int64Lit(97)),
          new Go.GoBinOp("<=", new Go.GoVar("code"), int64Lit(122)),
        ),
        [
          new Go.GoMutate("__t2", new Go.GoBinOp("-", new Go.GoVar("code"), int64Lit(32))),
          Go.rawGo("goto end_branch_2"),
        ],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoIfElse(
        new Go.GoBinOp("==", new Go.GoVar("code"), int64Lit(33)),
        // Force out-of-range toEnum (-1) to verify fallback to `c_0`!
        [new Go.GoMutate("__t2", int64Lit(-1)), Go.rawGo("goto end_branch_2")],
        [],
      ),
      Go.rawGo("}"),
      Go.rawGo("{"),
      new Go.GoMutate("__t2", new Go.GoVar("code")),
      Go.rawGo("}"),
      Go.rawGo("end_branch_2:"),
      new Go.GoAssign(
        "mb",
        new Go.GoCall(
          new Go.GoFuncBlock(
            [new Tuple("_n", Go.TypeInt64.value)],
            [
              Go.rawGo("_v, _ok := gopurs_runtime.CharToEnumValue(_n)"),
              new Go.GoReturn(
                new Go.GoStructValue(
                  "Data.Maybe.Maybe",
                  [Go.TypeValue.value, Go.TypeBool.value],
                  [new Go.GoVar("_v"), new Go.GoVar("_ok")],
                ),
              ),
            ],
            maybeValTy,
          ),
          [new Go.GoVar("__t2")],
        ),
      ),
      new Go.GoIfElse(
        Go.rawGo("(!mb.V1)"),
        [new Go.GoReturn(new Go.GoVar("c_0"))],
        [new Go.GoReturn(new Go.GoCall(new Go.GoSelector(new Go.GoSelector(new Go.GoVar("mb"), "V0"), "StrVal"), []))],
      ),
    ]),
  });

  const foldDecl = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_foldHash"),
    params: [new Tuple("s", Go.TypeString.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("acc", int64Lit(0)),
      new Go.GoForRange("_i := 0; _i < len(s);", [
        Go.rawGo("var c string"),
        Go.rawGo("var c2 string"),
        Go.rawGo("var has2 bool"),
        new Go.GoIfElse(
          Go.rawGo("s[_i] < 0x80"),
          [new Go.GoMutate("c", Go.rawGo("s[_i : _i+1]")), Go.rawGo("_i++")],
          [
            Go.rawGo("var sz int"),
            Go.rawGo("c, c2, sz, has2 = gopurs_runtime.DecodeCodeUnit(s[_i:])"),
            Go.rawGo("_i += sz"),
          ],
        ),
        new Go.GoForRange("", [
          new Go.GoAssign("mc", new Go.GoCall(new Go.GoRef(new SymbolReference(transformSym)), [new Go.GoVar("c")])),
          new Go.GoMutate(
            "acc",
            new Go.GoBinOp(
              "+",
              new Go.GoBinOp("*", new Go.GoVar("acc"), int64Lit(31)),
              new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "CharCode"), [new Go.GoVar("mc")]),
            ),
          ),
          new Go.GoIfElse(Go.rawGo("!has2"), [Go.rawGo("break")], []),
          new Go.GoMutate("c", new Go.GoVar("c2")),
          new Go.GoMutate("has2", Go.rawGo("false")),
        ]),
      ]),
      new Go.GoReturn(new Go.GoVar("acc")),
    ]),
  });

  const outDecls = CharCodeLoops.optimizeDecls("TestMod")([transformDecl, foldDecl]);
  const printed = outDecls.map(printGoDecl).join("\n");
  assert.match(printed, /Call_TestMod_xform___gopurs_charcode/, "must synthesize int64 charcode companion");
  assert.match(printed, /DecodeCodeUnitInt/, "must rewrite UTF-16 decode loop to DecodeCodeUnitInt");
  assert.doesNotMatch(
    printGoDecl(outDecls[2]),
    /goto end_branch_2/,
    "charcode companion must fold goto chain for Go inlining",
  );

  const out = runGoProgram(
    t,
    `package main
import (
	"fmt"
	gopurs_runtime "gopurs/output/gopurs_runtime"
)
${printed}
func refFold(s string) int64 {
	var acc int64
	for i := 0; i < len(s); {
		c, c2, sz, has2 := gopurs_runtime.DecodeCodeUnit(s[i:])
		i += sz
		for {
			acc = acc*31 + gopurs_runtime.CharCode(Call_TestMod_xform(c))
			if !has2 { break }
			c = c2
			has2 = false
		}
	}
	return acc
}
func main() {
	// Include ASCII, '!' (out-of-range toEnum fallback), 2-byte éàü, 3-byte €, isolated WTF-8 surrogate 0xD800, 4-byte emoji 😀, invalid byte 0xFF
	cases := []string{
		"",
		"abc!XYZ",
		"Hello_éàü_€_😀!",
		"a" + gopurs_runtime.FromCharCode(0xd800) + "b" + gopurs_runtime.FromCharCode(0xdfff) + "!",
		"x\xffy",
	}
	for _, s := range cases {
		got := Call_TestMod_foldHash(s)
		want := refFold(s)
		if got != want {
			panic(fmt.Sprintf("mismatch on %q: got %d want %d", s, got, want))
		}
		// Direct DecodeCodeUnitInt vs CharCode(DecodeCodeUnit) parity
		for i := 0; i < len(s); {
			u1, u2, sz1, h1 := gopurs_runtime.DecodeCodeUnitInt(s[i:])
			c1, c2, sz2, h2 := gopurs_runtime.DecodeCodeUnit(s[i:])
			if sz1 != sz2 || h1 != h2 || u1 != gopurs_runtime.CharCode(c1) || (h1 && u2 != gopurs_runtime.CharCode(c2)) {
				panic(fmt.Sprintf("DecodeCodeUnitInt parity mismatch at %d in %q", i, s))
			}
			i += sz1
		}
	}
	fmt.Println("charcode-ok")
}
`,
  );
  assert.equal(out, "charcode-ok");
});

test("CharCodeLoops: lowers 256-byte LUT countPrefix/cpDrop and peels ASCII uncons while failing closed on escaping/goto cases", (t) => {
  const lutBytes = Array.from({ length: 256 }, (_, idx) => {
    const ok = (idx >= 97 && idx <= 122) || (idx >= 48 && idx <= 57);
    return ok ? "\\x01" : "\\x00";
  }).join("");
  const lutLit = `"${lutBytes}"`;
  const predSym = generated("TestMod")("Call_TestMod_isLowerOrDigit");
  const predDecl = new Go.GoFunctionDecl({
    name: predSym,
    params: [new Tuple("c_0", Go.TypeString.value)],
    result: Go.TypeBool.value,
    body: new Go.GoBlock([
      new Go.GoIfElse(
        Go.rawGo("len(c_0) == 1 && c_0[0] < 0x80"),
        [new Go.GoReturn(Go.rawGo(`${lutLit}[c_0[0]] != 0`))],
        [],
      ),
      new Go.GoIfElse(Go.rawGo("len(c_0) == 0"), [new Go.GoReturn(Go.rawGo("false"))], []),
      new Go.GoReturn(Go.rawGo("false")),
    ]),
  });

  const recTy = new Go.TypeRecord([new Tuple("head", Go.TypeString.value), new Tuple("tail", Go.TypeString.value)]);
  const maybeRecTy = new Go.TypeStructValue("Data.Maybe.Maybe", [recTy, Go.TypeBool.value]);
  const pairTy = new Go.TypeStructValue("Data.Tuple.Tuple", [Go.TypeInt64.value, Go.TypeString.value]);

  const unconsIife = (sExpr) =>
    new Go.GoCall(
      new Go.GoFuncBlock(
        [new Tuple("_s", Go.TypeString.value)],
        [
          new Go.GoIfElse(
            Go.rawGo("len(_s) == 0"),
            [
              new Go.GoReturn(
                new Go.GoStructValue(
                  "Data.Maybe.Maybe",
                  [recTy, Go.TypeBool.value],
                  [
                    new Go.GoRecordDict(recTy, [
                      new Tuple("head", new Go.GoString("")),
                      new Tuple("tail", new Go.GoString("")),
                    ]),
                    Go.rawGo("false"),
                  ],
                ),
              ),
            ],
            [],
          ),
          new Go.GoIfElse(
            Go.rawGo("_s[0] < 0x80"),
            [
              new Go.GoReturn(
                new Go.GoStructValue(
                  "Data.Maybe.Maybe",
                  [recTy, Go.TypeBool.value],
                  [
                    new Go.GoRecordDict(recTy, [
                      new Tuple("head", Go.rawGo("_s[:1]")),
                      new Tuple("tail", Go.rawGo("_s[1:]")),
                    ]),
                    Go.rawGo("true"),
                  ],
                ),
              ),
            ],
            [],
          ),
          Go.rawGo("_h, _t, _ok := gopurs_runtime.StringUnconsCU(_s)"),
          new Go.GoReturn(
            new Go.GoStructValue(
              "Data.Maybe.Maybe",
              [recTy, Go.TypeBool.value],
              [
                new Go.GoRecordDict(recTy, [
                  new Tuple("head", new Go.GoVar("_h")),
                  new Tuple("tail", new Go.GoVar("_t")),
                ]),
                new Go.GoVar("_ok"),
              ],
            ),
          ),
        ],
        maybeRecTy,
      ),
      [sExpr],
    );

  const cpDropIife = (sExpr) =>
    new Go.GoCall(
      new Go.GoFuncBlock(
        [new Tuple("_str", Go.TypeString.value)],
        [
          new Go.GoForRange("_i := 0; _i < len(_str); _i++", [
            new Go.GoIfElse(
              Go.rawGo("_str[_i] >= 0x80"),
              [
                new Go.GoReturn(
                  new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "StringCountPrefixAndDropCU"), [
                    new Go.GoRef(new SymbolReference(predSym)),
                    Go.rawGo("_str[_i:]"),
                    Go.rawGo("int64(_i)"),
                  ]),
                ),
              ],
              [],
            ),
            new Go.GoIfElse(
              new Go.GoPrefixOp(
                "!",
                new Go.GoCall(new Go.GoRef(new SymbolReference(predSym)), [Go.rawGo("_str[_i : _i+1]")]),
              ),
              [
                new Go.GoReturn(
                  new Go.GoStructValue(
                    "Data.Tuple.Tuple",
                    [Go.TypeInt64.value, Go.TypeString.value],
                    [Go.rawGo("int64(_i)"), Go.rawGo("_str[_i:]")],
                  ),
                ),
              ],
              [],
            ),
          ]),
          new Go.GoReturn(
            new Go.GoStructValue(
              "Data.Tuple.Tuple",
              [Go.TypeInt64.value, Go.TypeString.value],
              [Go.rawGo("int64(len(_str))"), new Go.GoString("")],
            ),
          ),
        ],
        pairTy,
      ),
      [sExpr],
    );

  const headField = new Go.GoRecordFieldAccess(new Go.GoSelector(new Go.GoVar("u"), "V0"), "head");
  const tailField = new Go.GoRecordFieldAccess(new Go.GoSelector(new Go.GoVar("u"), "V0"), "tail");

  const scanDecl = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_scan"),
    params: [new Tuple("rem_loop", Go.TypeString.value)],
    result: Go.TypeInt64.value,
    body: new Go.GoBlock([
      new Go.GoAssign("acc", int64Lit(0)),
      new Go.GoFor("scan", [
        new Go.GoAssign("u", unconsIife(new Go.GoVar("rem_loop"))),
        new Go.GoIfElse(
          Go.rawGo("(!u.V1)"),
          [new Go.GoReturn(new Go.GoVar("acc"))],
          [
            new Go.GoIfElse(
              new Go.GoCall(new Go.GoRef(new SymbolReference(predSym)), [headField]),
              [
                new Go.GoAssign("p", cpDropIife(tailField)),
                new Go.GoMutate(
                  "acc",
                  new Go.GoBinOp(
                    "+",
                    new Go.GoVar("acc"),
                    new Go.GoBinOp(
                      "+",
                      new Go.GoBinOp("+", int64Lit(1), new Go.GoSelector(new Go.GoVar("p"), "V0")),
                      new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "CharCode"), [headField]),
                    ),
                  ),
                ),
                new Go.GoMutate("rem_loop", new Go.GoSelector(new Go.GoVar("p"), "V1")),
                new Go.GoContinue("scan"),
              ],
              [
                new Go.GoMutate(
                  "acc",
                  new Go.GoBinOp(
                    "+",
                    new Go.GoVar("acc"),
                    new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), "CharCode"), [headField]),
                  ),
                ),
                new Go.GoMutate("rem_loop", tailField),
                new Go.GoContinue("scan"),
              ],
            ),
          ],
        ),
      ]),
    ]),
  });

  // Negative: escaping uncons record `u` must NOT peel
  const escUncons = new Go.GoFunctionDecl({
    name: generated("TestMod")("Call_TestMod_escUncons"),
    params: [new Tuple("s", Go.TypeString.value)],
    result: Go.TypeBool.value,
    body: new Go.GoBlock([
      new Go.GoAssign("u", unconsIife(new Go.GoVar("s"))),
      new Go.GoIfElse(
        Go.rawGo("(!u.V1)"),
        [new Go.GoReturn(Go.rawGo("false"))],
        [new Go.GoReturn(new Go.GoCall(new Go.GoVar("inspect"), [new Go.GoVar("u")]))],
      ),
    ]),
  });

  const outDecls = CharCodeLoops.optimizeDecls("TestMod")([predDecl, scanDecl, escUncons]);
  const scanPrinted = printGoDecl(outDecls[1]);
  const escPrinted = printGoDecl(outDecls[2]);
  assert.match(scanPrinted, /__uc_b_u/, "scan must peel ASCII uncons fast path");
  assert.match(scanPrinted, /_i < len\(_str\) && "/, "cpDrop must use 256-byte LUT loop");
  assert.doesNotMatch(escPrinted, /__uc_b_u/, "escaping uncons must fail closed");

  const out = runGoProgram(
    t,
    `package main
import (
	"fmt"
	gopurs_runtime "gopurs/output/gopurs_runtime"
)
${printGoDecl(outDecls[0])}
${scanPrinted}
func main() {
	// Test empty, ASCII, UTF-8 2-byte é, and 4-byte emoji 😀
	fmt.Printf("%d %d %d\\n",
		Call_TestMod_scan(""),
		Call_TestMod_scan("ab12!c3"),
		Call_TestMod_scan("a1é😀b2"))
}
`,
  );
  // "ab12!c3": 'a'(97)+4 + '!'(33) + 'c'(99)+2 = 101 + 33 + 101 = 235
  // "a1é😀b2": 'a'(97)+2 + 'é'(233) + 0xD83D(55357) + 0xDE00(56832) + 'b'(98)+2 = 99 + 233 + 55357 + 56832 + 100 = 112621
  assert.equal(out, "0 235 112621");
});
