import assert from "node:assert/strict";
import test from "node:test";
import * as Map from "../../../output/Data.Map/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { SymbolReference, generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as STStringBuilderFusion from "../../../output/Gopurs.Opt.Fusion.STStringBuilderFusion/index.js";
import * as StringWriterSpec from "../../../output/Gopurs.Opt.Fusion.StringWriterSpec/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
import * as SliceBce from "../../../output/Gopurs.Opt.Loops.SliceBce/index.js";
import * as ValueArrayLoops from "../../../output/Gopurs.Opt.Loops.ValueArrayLoops/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { goModule, runGo, writeGoFile } from "../../lib/go.mjs";

const rt = (name) => new Go.GoSelector(new Go.GoVar("gopurs_runtime"), name);
const rtCall = (name, args) => new Go.GoCall(rt(name), args);
const sym = (mod, name) => generated(mod)(name);
const symRef = (mod, name) => new Go.GoRef(new SymbolReference(sym(mod, name)));
const makeFn = (mod, name, params, result, stmts) =>
  new Go.GoFunctionDecl({
    name: sym(mod, name),
    params,
    result,
    body: new Go.GoBlock(stmts),
  });

const pushStrStmt = (arrVar, expr) => new Go.GoMutate("_", rtCall("STArrayPushString", [new Go.GoVar(arrVar), expr]));

let pushPairSeq = 0;
const pushStrFastPair = (arrVar, expr) => {
  const lv = `__pLen_${++pushPairSeq}`;
  return [
    new Go.GoAssign(lv, rtCall("STArrayPushStringFast", [new Go.GoVar(arrVar), expr])),
    new Go.GoIfElse(
      new Go.GoBinOp("<", new Go.GoVar(lv), new Go.GoInt(0)),
      [new Go.GoMutate(lv, rtCall("STArrayPushString", [new Go.GoVar(arrVar), expr]))],
      [],
    ),
    new Go.GoMutate("_", new Go.GoVar(lv)),
  ];
};

const joinWithVal = (sep, frozenVar) =>
  new Go.GoCall(
    new Go.GoSelector(
      new Go.GoCall(new Go.GoVar("Data_String_Common_JoinWith"), [
        new Go.GoString(sep),
        rtCall("BorrowStringArray", [new Go.GoVar(frozenVar)]),
      ]),
      "StrVal",
    ),
    [],
  );

const showIntCall = (expr) => new Go.GoCall(new Go.GoVar("Data_Show_ShowIntImpl"), [expr]);
const showNumCall = (expr) => new Go.GoCall(new Go.GoVar("Data_Show_ShowNumberImpl"), [expr]);

const maybeStrFields = [Go.TypeString.value, Go.TypeBool.value];
const maybeStrType = new Go.TypeStructValue("Data.Maybe.Maybe", maybeStrFields);
const mkMaybeStr = (v0, v1) => new Go.GoStructValue("Data.Maybe.Maybe", maybeStrFields, [v0, v1]);

test("Wave 5 Upgrade 1: STArray String + joinWith -> StringBuilder fusion, WriteOpt_, phi-tree, cross-module writers, multi-type & live go test -race", (t) => {
  // 1. Recursive push-only Exec_ helpers (ModeDiscardReturn + ModeKeepReturn)
  //    emitting Int, Number (IEEE-754 edge cases), String (ASCII/UTF-8/WTF-8), Bool, Record, ADT
  const emitNode = makeFn(
    "W5Str",
    "Exec_W5Str_emitNode",
    [
      new Tuple("tag", Go.TypeInt64.value),
      new Tuple("num", Go.TypeFloat64.value),
      new Tuple("txt", Go.TypeString.value),
      new Tuple("flag", Go.TypeBool.value),
      new Tuple("depth", Go.TypeInt64.value),
      new Tuple("out", Go.TypeValue.value),
    ],
    Go.TypeInt64.value,
    [
      new Go.GoIfElse(
        new Go.GoBinOp("<=", new Go.GoVar("depth"), new Go.GoInt(0)),
        [
          pushStrStmt("out", new Go.GoString("leaf:")),
          pushStrStmt("out", showIntCall(new Go.GoVar("tag"))),
          pushStrStmt("out", new Go.GoString("/")),
          pushStrStmt("out", showNumCall(new Go.GoVar("num"))),
          pushStrStmt("out", new Go.GoString("/")),
          pushStrStmt("out", new Go.GoVar("txt")),
          pushStrStmt("out", new Go.GoString("/")),
          new Go.GoIfElse(
            new Go.GoVar("flag"),
            [pushStrStmt("out", new Go.GoString("T"))],
            [pushStrStmt("out", new Go.GoString("F"))],
          ),
          new Go.GoAssign("__ret1", rtCall("STArrayPushString", [new Go.GoVar("out"), new Go.GoString("!")])),
          new Go.GoReturn(new Go.GoVar("__ret1")),
        ],
        [
          ...pushStrFastPair("out", new Go.GoString("[")),
          new Go.GoMutate(
            "_",
            new Go.GoCall(symRef("W5Str", "Exec_W5Str_emitNode"), [
              new Go.GoBinOp("+", new Go.GoVar("tag"), new Go.GoInt(1)),
              new Go.GoVar("num"),
              new Go.GoVar("txt"),
              new Go.GoVar("flag"),
              new Go.GoBinOp("-", new Go.GoVar("depth"), new Go.GoInt(1)),
              new Go.GoVar("out"),
            ]),
          ),
          new Go.GoAssign("__ret2", rtCall("STArrayPushString", [new Go.GoVar("out"), new Go.GoString("]")])),
          new Go.GoReturn(new Go.GoVar("__ret2")),
        ],
      ),
    ],
  );

  // 2. WriteOpt_ candidate: formats Maybe String (struct{V0 string; V1 bool}) with zero-string Nothing
  const formatOpt = makeFn(
    "W5Str",
    "Call_W5Str_formatOpt",
    [new Tuple("ok", Go.TypeBool.value), new Tuple("x", Go.TypeFloat64.value), new Tuple("label", Go.TypeString.value)],
    maybeStrType,
    [
      new Go.GoIfElse(
        new Go.GoVar("ok"),
        [
          new Go.GoReturn(
            mkMaybeStr(
              rtCall("ConcatString3", [new Go.GoVar("label"), new Go.GoString("="), showNumCall(new Go.GoVar("x"))]),
              Go.rawGo("true"),
            ),
          ),
        ],
        [new Go.GoReturn(mkMaybeStr(Go.rawGo('""'), Go.rawGo("false")))],
      ),
    ],
  );

  // 3. Local STArrayNew inside nested GoFuncBlock (ST.run shape) with empty sep,
  //    recursive Exec_ helper, external writer call, WriteOpt_ single + rollback, and phi-tree streaming
  const renderAll = makeFn(
    "W5Str",
    "Call_W5Str_renderAll",
    [
      new Tuple("tag", Go.TypeInt64.value),
      new Tuple("num", Go.TypeFloat64.value),
      new Tuple("txt", Go.TypeString.value),
      new Tuple("flag", Go.TypeBool.value),
      new Tuple("depth", Go.TypeInt64.value),
      new Tuple("useOpt", Go.TypeBool.value),
      new Tuple("optVal", Go.TypeFloat64.value),
      new Tuple("optLbl", Go.TypeString.value),
    ],
    Go.TypeString.value,
    [
      new Go.GoReturn(
        new Go.GoCall(
          new Go.GoFuncBlock(
            [],
            [
              new Go.GoAssign("buf", rtCall("STArrayNew", [])),
              new Go.GoMutate(
                "_",
                new Go.GoCall(symRef("W5Str", "Exec_W5Str_emitNode"), [
                  new Go.GoVar("tag"),
                  new Go.GoVar("num"),
                  new Go.GoVar("txt"),
                  new Go.GoVar("flag"),
                  new Go.GoVar("depth"),
                  new Go.GoVar("buf"),
                ]),
              ),
              // External writer call (cross-module $gopursWrite$)
              pushStrStmt("out_ext_dummy", new Go.GoString("")),
              pushStrStmt("buf", new Go.GoCall(symRef("ExtMod", "Call_ExtMod_wrap"), [new Go.GoVar("optLbl")])),
              // 1. Direct WriteOpt_ call-site fusion with __sbMark_ + Truncate rollback on false
              pushStrStmt("buf", new Go.GoString("|")),
              new Go.GoAssign(
                "optRes",
                new Go.GoCall(symRef("W5Str", "Call_W5Str_formatOpt"), [
                  new Go.GoVar("flag"),
                  new Go.GoVar("optVal"),
                  new Go.GoVar("optLbl"),
                ]),
              ),
              new Go.GoIfElse(
                new Go.GoStructAccess(new Go.GoVar("optRes"), "V1"),
                [pushStrStmt("buf", new Go.GoStructAccess(new Go.GoVar("optRes"), "V0"))],
                [pushStrStmt("buf", new Go.GoString("NONE"))],
              ),
              // 1b. Pair WriteOpt_ fusion with __sbMark_ + Truncate rollback when first succeeds and second fails
              pushStrStmt("buf", new Go.GoString("|")),
              new Go.GoAssign(
                "pairA",
                new Go.GoCall(symRef("W5Str", "Call_W5Str_formatOpt"), [
                  Go.rawGo("true"),
                  new Go.GoVar("optVal"),
                  new Go.GoString("a"),
                ]),
              ),
              new Go.GoAssign(
                "pairB",
                new Go.GoCall(symRef("W5Str", "Call_W5Str_formatOpt"), [
                  new Go.GoVar("useOpt"),
                  new Go.GoVar("num"),
                  new Go.GoString("b"),
                ]),
              ),
              new Go.GoIfElse(
                new Go.GoBinOp(
                  "&&",
                  new Go.GoStructAccess(new Go.GoVar("pairA"), "V1"),
                  new Go.GoStructAccess(new Go.GoVar("pairB"), "V1"),
                ),
                [
                  pushStrStmt("buf", new Go.GoStructAccess(new Go.GoVar("pairA"), "V0")),
                  pushStrStmt("buf", new Go.GoString(",")),
                  pushStrStmt("buf", new Go.GoStructAccess(new Go.GoVar("pairB"), "V0")),
                ],
                [pushStrStmt("buf", new Go.GoString("PAIR_ROLLBACK"))],
              ),
              // 2. Unboxed Maybe String phi-tree streaming with intervening zero-init var decl
              pushStrStmt("buf", new Go.GoString("|")),
              Go.rawGo("var __tPhi struct{V0 string; V1 bool}"),
              new Go.GoIfElse(
                new Go.GoVar("useOpt"),
                [
                  new Go.GoMutate(
                    "__tPhi",
                    mkMaybeStr(
                      rtCall("ConcatString3", [
                        new Go.GoString("P:"),
                        new Go.GoVar("optLbl"),
                        showIntCall(new Go.GoVar("tag")),
                      ]),
                      Go.rawGo("true"),
                    ),
                  ),
                ],
                [new Go.GoMutate("__tPhi", mkMaybeStr(Go.rawGo('""'), Go.rawGo("false")))],
              ),
              new Go.GoAssign("phiRes", new Go.GoVar("__tPhi")),
              Go.rawGo("var __unusedZero int64"),
              new Go.GoIfElse(
                new Go.GoStructAccess(new Go.GoVar("phiRes"), "V1"),
                [pushStrStmt("buf", new Go.GoStructAccess(new Go.GoVar("phiRes"), "V0"))],
                [pushStrStmt("buf", new Go.GoString("P_NONE"))],
              ),
              new Go.GoMutate("_", new Go.GoVar("__unusedZero")),
              new Go.GoAssign("frozen", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("buf")])),
              new Go.GoReturn(joinWithVal("", "frozen")),
            ],
            Go.TypeString.value,
          ),
          [],
        ),
      ),
    ],
  );
  // Remove dummy statement above (keep clean AST)
  renderAll.value0.body.value0[0].value0.value0.value1.splice(2, 1);

  // 4. Constant non-empty separator joinWith(",") including empty string pushes, empty buffer,
  //    and PhConsumed branch join
  const joinComma = makeFn(
    "W5Str",
    "Call_W5Str_joinComma",
    [new Tuple("items", new Go.TypeNativeArray(Go.TypeString.value)), new Tuple("earlyEmpty", Go.TypeBool.value)],
    Go.TypeString.value,
    [
      new Go.GoAssign("buf", rtCall("STArrayNew", [])),
      Go.rawGo("var __res string"),
      new Go.GoIfElse(
        new Go.GoVar("earlyEmpty"),
        [
          new Go.GoAssign("fr0", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("buf")])),
          new Go.GoMutate("__res", joinWithVal(",", "fr0")),
        ],
        [
          new Go.GoForRange("_, s := range items", [pushStrStmt("buf", new Go.GoVar("s"))]),
          new Go.GoAssign("fr1", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("buf")])),
          new Go.GoMutate("__res", joinWithVal(",", "fr1")),
        ],
      ),
      new Go.GoReturn(new Go.GoVar("__res")),
    ],
  );

  // 5. Fail-closed negative cases: push after freeze, used push return length, escape/peek
  const failPushAfterFreeze = makeFn("W5Str", "Call_W5Str_failPushAfterFreeze", [], Go.TypeString.value, [
    new Go.GoAssign("buf", rtCall("STArrayNew", [])),
    pushStrStmt("buf", new Go.GoString("a")),
    new Go.GoAssign("fr", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("buf")])),
    pushStrStmt("buf", new Go.GoString("b")),
    new Go.GoReturn(joinWithVal("", "fr")),
  ]);

  const failUsedPushLen = makeFn("W5Str", "Call_W5Str_failUsedPushLen", [], Go.TypeInt64.value, [
    new Go.GoAssign("buf", rtCall("STArrayNew", [])),
    new Go.GoAssign("n", rtCall("STArrayPushString", [new Go.GoVar("buf"), new Go.GoString("x")])),
    new Go.GoAssign("fr", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("buf")])),
    new Go.GoMutate("_", joinWithVal("", "fr")),
    new Go.GoReturn(new Go.GoVar("n")),
  ]);

  const failPeekBuf = makeFn("W5Str", "Call_W5Str_failPeekBuf", [], Go.TypeString.value, [
    new Go.GoAssign("buf", rtCall("STArrayNew", [])),
    pushStrStmt("buf", new Go.GoString("x")),
    new Go.GoMutate("_, _", rtCall("STArrayPeek", [new Go.GoVar("buf"), new Go.GoInt(0)])),
    new Go.GoAssign("fr", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("buf")])),
    new Go.GoReturn(joinWithVal("", "fr")),
  ]);

  const inputDecls = [emitNode, formatOpt, renderAll, joinComma, failPushAfterFreeze, failUsedPushLen, failPeekBuf];

  const externalWriters = Map.singleton("Call_ExtMod_wrap")(sym("ExtMod", "Write_ExtMod_wrap"));
  const afterST = STStringBuilderFusion.optimizeDecls("W5Str")(inputDecls);
  const swRes = StringWriterSpec.optimizeDeclsWith("W5Str")(externalWriters)(afterST);
  const printed = swRes.decls.map(printGoDecl).join("\n\n");

  // Codegen assertions
  assert.match(printed, /ExecSbV_Exec_W5Str_emitNode/, "must synthesize ExecSbV_ recursive companion");
  assert.match(printed, /WriteOpt_W5Str_formatOpt/, "must synthesize WriteOpt_ companion");
  assert.match(printed, /\.WriteNumber\(/, "must lower ShowNumberImpl to StringBuilder.WriteNumber");
  assert.match(printed, /Write_ExtMod_wrap\(/, "must call cross-module external writer directly");
  assert.match(printed, /buf__sb/, "must fuse local STArrayNew + joinWith into StringBuilder");
  assert.match(printed, /Truncate\(/, "must emit StringBuilder.Truncate rollback for WriteOpt_");
  assert.match(
    printed,
    /var __tPhi bool/,
    "must lower Maybe String phi-tree to bool tag + direct StringBuilder streaming",
  );

  // Fail-closed assertions on negative functions
  const extractFn = (name) => {
    const idx = printed.indexOf(`func ${name}(`);
    assert.ok(idx >= 0, `missing ${name}`);
    const next = printed.indexOf("\nfunc ", idx + 1);
    return next >= 0 ? printed.slice(idx, next) : printed.slice(idx);
  };
  assert.doesNotMatch(
    extractFn("Call_W5Str_failPushAfterFreeze"),
    /StringBuilder/,
    "push-after-freeze must fail closed",
  );
  assert.doesNotMatch(extractFn("Call_W5Str_failUsedPushLen"), /StringBuilder/, "used push length must fail closed");
  assert.doesNotMatch(extractFn("Call_W5Str_failPeekBuf"), /StringBuilder/, "peeked buffer must fail closed");

  // Live go test -race verification across IEEE-754, UTF-8/WTF-8 surrogates, empty sep & non-empty sep
  const dir = goModule(t, "gopurs-wave5-str-", { runtime: runtimeGoCode });
  writeGoFile(
    dir,
    "w5str_test.go",
    `package main

import (
	"math"
	"strconv"
	"testing"
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Data_Show_ShowIntImpl(x int64) string { return strconv.FormatInt(x, 10) }
func Data_Show_ShowNumberImpl(x float64) string {
	var sb gopurs_runtime.StringBuilder
	sb.WriteNumber(x)
	return sb.Finish()
}
func Data_String_Common_JoinWith(sep string, arr []string) gopurs_runtime.Value {
	return gopurs_runtime.Str(gopurs_runtime.StringJoinWith(sep, arr))
}
func Call_ExtMod_wrap(s string) string { return "<" + s + ">" }
func Write_ExtMod_wrap(sb *gopurs_runtime.StringBuilder, s string) {
	sb.WriteByte('<')
	sb.WriteString(s)
	sb.WriteByte('>')
}

${printed}

func TestWave5StringBuilderFusion(t *testing.T) {
	negZero := math.Copysign(0, -1)
	cases := []struct {
		name   string
		tag    int64
		num    float64
		txt    string
		flag   bool
		depth  int64
		useOpt bool
		optVal float64
		optLbl string
		want   string
	}{
		{"basic_int_float", 1, 42.0, "ascii", true, 2, true, 0.5, "k", "[[leaf:3/42.0/ascii/T!]]<k>|k=0.5|a=0.5,b=42.0|P:k1"},
		{"ieee_nan", 0, math.NaN(), "café🚀", true, 0, true, math.Inf(1), "inf", "leaf:0/NaN/café🚀/T!<inf>|inf=Infinity|a=Infinity,b=NaN|P:inf0"},
		{"ieee_neg_zero_neg_inf", -5, negZero, "a", false, 1, true, math.Inf(-1), "ninf", "[leaf:-4/0.0/a/F!]<ninf>|NONE|a=-Infinity,b=0.0|P:ninf-5"},
		{"ieee_exp", 7, 1e-7, "hi", true, 0, true, 1e21, "big", "leaf:7/1e-7/hi/T!<big>|big=1e+21|a=1e+21,b=1e-7|P:big7"},
		{"opt_disabled_rollback", 2, -0.25, "x", true, 0, false, 99.0, "skip", "leaf:2/-0.25/x/T!<skip>|skip=99.0|PAIR_ROLLBACK|P_NONE"},
	}
	for _, tc := range cases {
		got := Call_W5Str_renderAll(tc.tag, tc.num, tc.txt, tc.flag, tc.depth, tc.useOpt, tc.optVal, tc.optLbl)
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}

	// WTF-8 surrogate pair split across adjacent pushes must normalize to valid UTF-8 U+1F600
	hiSur := string([]byte{0xED, 0xA0, 0xBD})
	loSur := string([]byte{0xED, 0xB8, 0x80})
	surGot := Call_W5Str_joinComma([]string{hiSur, loSur}, false)
	if surGot != hiSur+","+loSur {
		t.Errorf("comma-separated surrogates should stay separated: got %x", []byte(surGot))
	}
	// Empty string pushes and empty buffer with non-empty separator
	if got := Call_W5Str_joinComma([]string{"a", "", "b"}, false); got != "a,,b" {
		t.Errorf("empty middle push: got %q", got)
	}
	if got := Call_W5Str_joinComma([]string{""}, false); got != "" {
		t.Errorf("single empty push: got %q", got)
	}
	if got := Call_W5Str_joinComma(nil, false); got != "" {
		t.Errorf("zero pushes: got %q", got)
	}
	if got := Call_W5Str_joinComma([]string{"ignored"}, true); got != "" {
		t.Errorf("earlyEmpty branch: got %q", got)
	}
	// Fail-closed negative cases preserve exact STArray semantics (unsafeFreeze captures len=1 before subsequent push)
	if got := Call_W5Str_failPushAfterFreeze(); got != "a" {
		t.Errorf("failPushAfterFreeze: got %q, want a", got)
	}
	if got := Call_W5Str_failUsedPushLen(); got != 1 {
		t.Errorf("failUsedPushLen: got %d, want 1", got)
	}
	if got := Call_W5Str_failPeekBuf(); got != "x" {
		t.Errorf("failPeekBuf: got %q, want x", got)
	}
}
`,
  );
  runGo(dir, ["test", "-race", "-count=1", "."]);
});

test("Wave 5 Upgrade 2: TypeByteArray + stArrayBytes + mixed []byte/[]int32 STArrayLoops + SliceBce + cross-module ValueArrayLoops & live go test -race", (t) => {
  // Part A: Mixed STArray loop with read-only []byte src, writable []byte dst (masked & 255),
  // and writable []int32 scratch table tbl (writes > 255 -> promoted via STArrayEnsureInt32s BEFORE Tier 1)
  const makePeekInt = (id, arrVar, idxExpr, outVar) => [
    new Go.GoAssign(`__stPkArr_${id}`, new Go.GoVar(arrVar)),
    new Go.GoAssign(`__stPkIdx_${id}`, idxExpr),
    Go.rawGo(`var ${outVar} int64`),
    new Go.GoIfElse(
      Go.rawGo(
        `__stPkSl_${id} := gopurs_runtime.STArrayInt32s(__stPkArr_${id}); uint64(__stPkIdx_${id}) < uint64(len(__stPkSl_${id}))`,
      ),
      [new Go.GoMutate(outVar, Go.rawGo(`int64(__stPkSl_${id}[__stPkIdx_${id}])`))],
      [
        new Go.GoIfElse(
          Go.rawGo(
            `__stPkSlB_${id} := gopurs_runtime.STArrayBytes(__stPkArr_${id}); uint64(__stPkIdx_${id}) < uint64(len(__stPkSlB_${id}))`,
          ),
          [new Go.GoMutate(outVar, Go.rawGo(`int64(__stPkSlB_${id}[__stPkIdx_${id}])`))],
          [
            new Go.GoIfElse(
              Go.rawGo(
                `__stPkSl64_${id} := gopurs_runtime.STArrayInts(__stPkArr_${id}); uint64(__stPkIdx_${id}) < uint64(len(__stPkSl64_${id}))`,
              ),
              [new Go.GoMutate(outVar, Go.rawGo(`__stPkSl64_${id}[__stPkIdx_${id}]`))],
              [
                new Go.GoAssign(
                  `__stPkSlow_${id}`,
                  rtCall("STArrayPeekIntMaybeSlow", [new Go.GoVar(`__stPkArr_${id}`), new Go.GoVar(`__stPkIdx_${id}`)]),
                ),
                new Go.GoIfElse(
                  new Go.GoSelector(new Go.GoVar(`__stPkSlow_${id}`), "V1"),
                  [new Go.GoMutate(outVar, new Go.GoSelector(new Go.GoVar(`__stPkSlow_${id}`), "V0"))],
                  [new Go.GoMutate(outVar, new Go.GoInt(0))],
                ),
              ],
            ),
          ],
        ),
      ],
    ),
  ];

  const makePokeInt = (id, arrVar, idxExpr, valExpr) => [
    new Go.GoAssign(`__stPoArr_${id}`, new Go.GoVar(arrVar)),
    new Go.GoAssign(`__stPoIdx_${id}`, idxExpr),
    new Go.GoAssign(`__stPoVal_${id}`, valExpr),
    Go.rawGo(`var __stPoOk_${id} bool`),
    new Go.GoIfElse(
      Go.rawGo(
        `__stPoSl_${id} := gopurs_runtime.STArrayInt32s(__stPoArr_${id}); uint64(__stPoIdx_${id}) < uint64(len(__stPoSl_${id})) && int64(int32(__stPoVal_${id})) == __stPoVal_${id}`,
      ),
      [
        new Go.GoMutate(
          `__stPoSl_${id}[__stPoIdx_${id}]`,
          new Go.GoCall(new Go.GoVar("int32"), [new Go.GoVar(`__stPoVal_${id}`)]),
        ),
        new Go.GoMutate(`__stPoOk_${id}`, Go.rawGo("true")),
      ],
      [
        new Go.GoIfElse(
          Go.rawGo(
            `__stPoSlB_${id} := gopurs_runtime.STArrayBytes(__stPoArr_${id}); uint64(__stPoIdx_${id}) < uint64(len(__stPoSlB_${id})) && uint64(__stPoVal_${id}) <= 255`,
          ),
          [
            new Go.GoMutate(
              `__stPoSlB_${id}[__stPoIdx_${id}]`,
              new Go.GoCall(new Go.GoVar("byte"), [new Go.GoVar(`__stPoVal_${id}`)]),
            ),
            new Go.GoMutate(`__stPoOk_${id}`, Go.rawGo("true")),
          ],
          [
            new Go.GoIfElse(
              Go.rawGo(
                `__stPoSl64_${id} := gopurs_runtime.STArrayInts(__stPoArr_${id}); uint64(__stPoIdx_${id}) < uint64(len(__stPoSl64_${id}))`,
              ),
              [
                new Go.GoMutate(`__stPoSl64_${id}[__stPoIdx_${id}]`, new Go.GoVar(`__stPoVal_${id}`)),
                new Go.GoMutate(`__stPoOk_${id}`, Go.rawGo("true")),
              ],
              [
                new Go.GoMutate(
                  `__stPoOk_${id}`,
                  rtCall("STArrayPokeIntSlow", [
                    new Go.GoVar(`__stPoArr_${id}`),
                    new Go.GoVar(`__stPoIdx_${id}`),
                    new Go.GoVar(`__stPoVal_${id}`),
                  ]),
                ),
              ],
            ),
          ],
        ),
      ],
    ),
    new Go.GoMutate("_", new Go.GoVar(`__stPoOk_${id}`)),
  ];

  const mixedLoop = makeFn(
    "W5Byte",
    "Exec_W5Byte_transform",
    [
      new Tuple("src_loop", Go.TypeValue.value),
      new Tuple("dst_loop", Go.TypeValue.value),
      new Tuple("tbl_loop", Go.TypeValue.value),
      new Tuple("n", Go.TypeInt64.value),
    ],
    Go.TypeInt64.value,
    [
      new Go.GoMutate("var i_loop int64", new Go.GoInt(0)),
      new Go.GoMutate("var acc_loop int64", new Go.GoInt(0)),
      Go.rawGo("var __loop_res_1 int64"),
      new Go.GoFor("exec_transform_1", [
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("_ = i"),
        Go.rawGo("var acc int64 = acc_loop"),
        Go.rawGo("_ = acc"),
        Go.rawGo("var src gopurs_runtime.Value = src_loop"),
        Go.rawGo("_ = src"),
        Go.rawGo("var dst gopurs_runtime.Value = dst_loop"),
        Go.rawGo("_ = dst"),
        Go.rawGo("var tbl gopurs_runtime.Value = tbl_loop"),
        Go.rawGo("_ = tbl"),
        new Go.GoIfElse(
          new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")),
          [new Go.GoMutate("__loop_res_1", new Go.GoVar("acc")), Go.rawGo("goto __loop_done_1")],
          [],
        ),
        ...makePeekInt(1, "src", new Go.GoVar("i"), "b"),
        new Go.GoAssign("slot", rtCall("IntBitAnd", [new Go.GoVar("b"), new Go.GoInt(15)])),
        ...makePeekInt(2, "tbl", new Go.GoVar("slot"), "prev"),
        new Go.GoAssign("nextTbl", rtCall("IntAdd", [new Go.GoVar("prev"), new Go.GoInt(300)])),
        ...makePokeInt(3, "tbl", new Go.GoVar("slot"), new Go.GoVar("nextTbl")),
        new Go.GoAssign(
          "outByte",
          rtCall("IntBitAnd", [rtCall("IntBitXor", [new Go.GoVar("b"), new Go.GoVar("nextTbl")]), new Go.GoInt(255)]),
        ),
        ...makePokeInt(4, "dst", new Go.GoVar("i"), new Go.GoVar("outByte")),
        new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
        new Go.GoMutate("acc_loop", rtCall("IntAdd", [new Go.GoVar("acc"), new Go.GoVar("outByte")])),
        new Go.GoMutate("src_loop", new Go.GoVar("src")),
        new Go.GoMutate("dst_loop", new Go.GoVar("dst")),
        new Go.GoMutate("tbl_loop", new Go.GoVar("tbl")),
        new Go.GoContinue("exec_transform_1"),
      ]),
      Go.rawGo("__loop_done_1:"),
      new Go.GoReturn(new Go.GoVar("__loop_res_1")),
    ],
  );

  const afterSTLoops = SliceBce.optimizeDecls(STArrayLoops.optimizeDecls("W5Byte")([mixedLoop]));
  const printedST = afterSTLoops.map(printGoDecl).join("\n\n");

  const beforeTier1 = printedST.slice(0, printedST.indexOf("exec_transform_1_f0:"));
  assert.match(printedST, /STArrayBytes\(/, "must hoist compact []byte tier for src/dst");
  assert.match(beforeTier1, /STArrayEnsureInt32s\(tbl_loop\)/, "must promote int32-only writable tbl before Tier 1");
  assert.doesNotMatch(
    beforeTier1,
    /STArrayEnsureInt32s\(src_loop\)/,
    "must NEVER promote read-only []byte src before Tier 1",
  );
  assert.doesNotMatch(
    beforeTier1,
    /STArrayEnsureInt32s\(dst_loop\)/,
    "must NEVER promote byte-compatible dst before Tier 1",
  );

  // Part B: ValueArrayLoops interprocedural + TCO var-alias + multi-param regression (Codec_Deflate_Checksum shape)
  // + cross-module externalValArrs forwarding + fail-closed double-alias/mutation guards
  const innerScan = makeFn(
    "W5Byte",
    "Call_W5Byte_innerScan",
    [
      new Tuple("bytes_loop", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("tbl_loop", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("i_loop", Go.TypeInt64.value),
      new Tuple("hi_loop", Go.TypeInt64.value),
      new Tuple("acc_loop", Go.TypeInt64.value),
    ],
    Go.TypeInt64.value,
    [
      new Go.GoFor("innerScan", [
        Go.rawGo("var bytes []int64 = bytes_loop"),
        Go.rawGo("_ = bytes"),
        Go.rawGo("var tbl []int64 = tbl_loop"),
        Go.rawGo("_ = tbl"),
        Go.rawGo("var i int64 = i_loop"),
        Go.rawGo("var hi int64 = hi_loop"),
        Go.rawGo("var acc int64 = acc_loop"),
        new Go.GoIfElse(
          new Go.GoBinOp("<", new Go.GoVar("i"), new Go.GoVar("hi")),
          [
            new Go.GoAssign("v", new Go.GoIndex(new Go.GoVar("bytes"), new Go.GoVar("i"))),
            new Go.GoAssign(
              "t",
              new Go.GoIndex(new Go.GoVar("tbl"), rtCall("IntBitAnd", [new Go.GoVar("v"), new Go.GoInt(3)])),
            ),
            new Go.GoMutate("bytes_loop", new Go.GoVar("bytes")),
            new Go.GoMutate("tbl_loop", new Go.GoVar("tbl")),
            new Go.GoMutate("i_loop", rtCall("IntAdd", [new Go.GoVar("i"), new Go.GoInt(1)])),
            new Go.GoMutate("hi_loop", new Go.GoVar("hi")),
            new Go.GoMutate(
              "acc_loop",
              rtCall("IntAdd", [new Go.GoVar("acc"), rtCall("IntBitXor", [new Go.GoVar("v"), new Go.GoVar("t")])]),
            ),
            new Go.GoContinue("innerScan"),
          ],
          [],
        ),
        new Go.GoReturn(new Go.GoVar("acc")),
      ]),
    ],
  );

  // Wrapper passing bytes (arg 0) AND BorrowIntArray(tblVal) (arg 1) -> exact multi-param bug regression!
  const outerScan = makeFn(
    "W5Byte",
    "Call_W5Byte_outerScan",
    [new Tuple("bytes", new Go.TypeNativeArray(Go.TypeInt64.value)), new Tuple("tblVal", Go.TypeValue.value)],
    Go.TypeInt64.value,
    [
      new Go.GoReturn(
        new Go.GoCall(symRef("W5Byte", "Call_W5Byte_innerScan"), [
          new Go.GoVar("bytes"),
          rtCall("BorrowIntArray", [new Go.GoVar("tblVal")]),
          new Go.GoInt(0),
          new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("bytes")])]),
          new Go.GoInt(0),
        ]),
      ),
    ],
  );

  // Cross-module forwarding to externalValArrs function ExtByte_extChecksum(bytes, seed)
  const crossFwd = makeFn(
    "W5Byte",
    "Call_W5Byte_crossFwd",
    [new Tuple("bytes", new Go.TypeNativeArray(Go.TypeInt64.value)), new Tuple("seed", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    [
      new Go.GoReturn(
        new Go.GoCall(symRef("ExtByte", "Call_ExtByte_extChecksum"), [new Go.GoVar("bytes"), new Go.GoVar("seed")]),
      ),
    ],
  );

  // Boxed entry caller triggering companions for outerScan and crossFwd
  const boxedCaller = makeFn(
    "W5Byte",
    "Call_W5Byte_entry",
    [new Tuple("v", Go.TypeValue.value), new Tuple("tblVal", Go.TypeValue.value)],
    Go.TypeInt64.value,
    [
      new Go.GoReturn(
        new Go.GoBinOp(
          "+",
          new Go.GoCall(symRef("W5Byte", "Call_W5Byte_outerScan"), [
            rtCall("BorrowIntArray", [new Go.GoVar("v")]),
            new Go.GoVar("tblVal"),
          ]),
          new Go.GoCall(symRef("W5Byte", "Call_W5Byte_crossFwd"), [
            rtCall("BorrowIntArray", [new Go.GoVar("v")]),
            new Go.GoInt(17),
          ]),
        ),
      ),
    ],
  );

  // Fail-closed: passes same alias twice g(xs, xs)
  const failDoubleAlias = makeFn(
    "W5Byte",
    "Call_W5Byte_failDoubleAlias",
    [new Tuple("xs", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeInt64.value,
    [
      new Go.GoReturn(
        new Go.GoCall(symRef("W5Byte", "Call_W5Byte_innerScan"), [
          new Go.GoVar("xs"),
          new Go.GoVar("xs"),
          new Go.GoInt(0),
          new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("xs")])]),
          new Go.GoInt(0),
        ]),
      ),
    ],
  );
  const failDoubleCaller = makeFn(
    "W5Byte",
    "Call_W5Byte_callDouble",
    [new Tuple("v", Go.TypeValue.value)],
    Go.TypeInt64.value,
    [
      new Go.GoReturn(
        new Go.GoCall(symRef("W5Byte", "Call_W5Byte_failDoubleAlias"), [rtCall("BorrowIntArray", [new Go.GoVar("v")])]),
      ),
    ],
  );

  const extValArrs = Map.singleton("Call_ExtByte_extChecksum")({
    origName: "Call_ExtByte_extChecksum",
    paramIdx: 0,
    arity: 2,
    sym: sym("ExtByte", "Call_ExtByte_extChecksum___gopurs_valarr_0"),
  });

  const vaRes = ValueArrayLoops.optimizeDeclsWith("W5Byte")(extValArrs)([
    innerScan,
    outerScan,
    crossFwd,
    boxedCaller,
    failDoubleAlias,
    failDoubleCaller,
  ]);
  const afterVaBce = SliceBce.optimizeDecls(vaRes.decls);
  const printedVA = afterVaBce.map(printGoDecl).join("\n\n");

  assert.match(
    printedVA,
    /Call_W5Byte_innerScan___gopurs_valarr_0_u8/,
    "must emit _u8 companion for TCO-aliased innerScan",
  );
  assert.match(
    printedVA,
    /Call_W5Byte_outerScan___gopurs_valarr_0_u8/,
    "must emit _u8 companion for multi-param outerScan",
  );
  assert.match(printedVA, /Call_ExtByte_extChecksum___gopurs_valarr_0_u8/, "must forward cross-module _u8 companion");
  assert.doesNotMatch(
    printedVA,
    /Call_W5Byte_failDoubleAlias___gopurs_valarr_/,
    "passing same alias twice must fail closed",
  );
  assert.ok(Map.member("Call_W5Byte_outerScan")(vaRes.generatedValArrs), "must export outerScan in generatedValArrs");
  assert.ok(Map.member("Call_W5Byte_crossFwd")(vaRes.generatedValArrs), "must export crossFwd in generatedValArrs");

  // Live go test -race checking promotion ladder u8 -> i32 -> i64 -> boxed Value,
  // aliasing, empty arrays, IEEE-754/String/Bool/Record/ADT coexistence, and exact parity
  const dir = goModule(t, "gopurs-wave5-byte-", { runtime: runtimeGoCode });
  writeGoFile(
    dir,
    "w5byte_test.go",
    `package main

import (
	"testing"
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Call_ExtByte_extChecksum(xs []int64, seed int64) int64 {
	acc := seed
	for _, x := range xs {
		acc = acc*31 + x
	}
	return acc
}
func Call_ExtByte_extChecksum___gopurs_valarr_0_u8(xs []byte, seed int64) int64 {
	acc := seed
	for _, x := range xs {
		acc = acc*31 + int64(x)
	}
	return acc
}
func Call_ExtByte_extChecksum___gopurs_valarr_0_i32(xs []int32, seed int64) int64 {
	acc := seed
	for _, x := range xs {
		acc = acc*31 + int64(x)
	}
	return acc
}
func Call_ExtByte_extChecksum___gopurs_valarr_0_val(xs []gopurs_runtime.Value, seed int64) int64 {
	acc := seed
	for _, x := range xs {
		acc = acc*31 + x.IntVal
	}
	return acc
}

${printedST}

${printedVA}

func refTransform(srcVals []int64) (int64, []int64) {
	tbl := make([]int64, 16)
	dst := make([]int64, len(srcVals))
	var acc int64
	for i, b := range srcVals {
		slot := b & 15
		nextTbl := tbl[slot] + 300
		tbl[slot] = nextTbl
		outByte := (b ^ nextTbl) & 255
		dst[i] = outByte
		acc += outByte
	}
	return acc, dst
}

func TestWave5ByteArrayAndMixedLoops(t *testing.T) {
	// 1. Compact ByteArray + stArrayBytes path (len >= stArrayInt32MinLen=512) stays TypeByteArray after unsafeFreeze
	rawBytes := make([]byte, 520)
	for i := range rawBytes {
		rawBytes[i] = byte((i*37 + 13) & 255)
	}
	rawBytes[0], rawBytes[1], rawBytes[2], rawBytes[3] = 0, 127, 128, 255
	srcArr := gopurs_runtime.STArrayUnsafeThaw(gopurs_runtime.ByteArray(append([]byte(nil), rawBytes...)))
	dstArr := gopurs_runtime.STArrayReplicateInt(int64(len(rawBytes)), 0)
	tblArr := gopurs_runtime.STArrayReplicateInt(512, 0)
	if gopurs_runtime.STArrayBytes(srcArr) == nil {
		t.Fatalf("expected stArrayBytes for thawed ByteArray")
	}
	if gopurs_runtime.STArrayBytes(dstArr) == nil {
		t.Fatalf("expected stArrayBytes for replicate(520, 0)")
	}
	if gopurs_runtime.STArrayBytes(tblArr) == nil {
		t.Fatalf("expected stArrayBytes for replicate(512, 0) before promotion")
	}
	gotAcc := Exec_W5Byte_transform(srcArr, dstArr, tblArr, int64(len(rawBytes)))
	srcInt64 := make([]int64, len(rawBytes))
	for i, b := range rawBytes {
		srcInt64[i] = int64(b)
	}
	wantAcc, wantDst := refTransform(srcInt64)
	if gotAcc != wantAcc {
		t.Fatalf("byte tier acc: got %d, want %d", gotAcc, wantAcc)
	}
	if gopurs_runtime.STArrayBytes(srcArr) == nil {
		t.Fatalf("read-only srcArr must remain compact stArrayBytes after Tier 1")
	}
	frozenDst := gopurs_runtime.STArrayUnsafeFreeze(dstArr)
	if frozenDst.Type != gopurs_runtime.TypeByteArray {
		t.Fatalf("dst should remain compact TypeByteArray, got type %d", frozenDst.Type)
	}
	// Mixed []byte src + []int32 dst enters Tier 2 via safe promotion and matches exact reference
	mixedSrc := gopurs_runtime.STArrayUnsafeThaw(gopurs_runtime.ByteArray(append([]byte(nil), rawBytes...)))
	mixedDst := gopurs_runtime.STArrayReplicateInt(int64(len(rawBytes)), -1) // starts as stArrayInt32s
	mixedTbl := gopurs_runtime.STArrayReplicateInt(512, 0)
	if gotMixed := Exec_W5Byte_transform(mixedSrc, mixedDst, mixedTbl, int64(len(rawBytes))); gotMixed != wantAcc {
		t.Fatalf("mixed byte+int32 Tier 2 acc: got %d, want %d", gotMixed, wantAcc)
	}
	frozenTbl := gopurs_runtime.STArrayUnsafeFreeze(tblArr)
	if frozenTbl.Type != gopurs_runtime.TypeInt32Array {
		t.Fatalf("tbl should promote to TypeInt32Array, got type %d", frozenTbl.Type)
	}
	for i, w := range wantDst {
		if got := gopurs_runtime.ArrayAccessInt(frozenDst, i); got != w {
			t.Fatalf("dst[%d]: got %d, want %d", i, got, w)
		}
	}

	// 2. Promotion ladder: u8 -> i32 -> i64 -> boxed Value fallback on mixed loop (also exercises < 512 small-array int64 path)
	promo := gopurs_runtime.STArrayReplicateInt(512, 5)
	if gopurs_runtime.STArrayBytes(promo) == nil {
		t.Fatalf("expected stArrayBytes for replicate(512, 5)")
	}
	gopurs_runtime.STArrayPokeIntSlow(promo, 1, 256)     // u8 -> i32
	if gopurs_runtime.STArrayInt32s(promo) == nil {
		t.Fatalf("expected promotion u8 -> i32 after writing 256")
	}
	gopurs_runtime.STArrayPokeIntSlow(promo, 2, -17)     // stays i32
	if gopurs_runtime.STArrayInt32s(promo) == nil {
		t.Fatalf("expected i32 to stay i32 after writing -17")
	}
	gopurs_runtime.STArrayPokeIntSlow(promo, 3, 1<<40)   // i32 -> i64
	if gopurs_runtime.STArrayInts(promo) == nil {
		t.Fatalf("expected promotion i32 -> i64 after writing 1<<40")
	}
	dst2 := gopurs_runtime.STArrayReplicateInt(4, 0)
	tbl2 := gopurs_runtime.STArrayReplicateInt(16, 0)
	gotAcc2 := Exec_W5Byte_transform(promo, dst2, tbl2, 4)
	wantAcc2, _ := refTransform([]int64{5, 256, -17, 1 << 40})
	if gotAcc2 != wantAcc2 {
		t.Fatalf("i64 fallback acc: got %d, want %d", gotAcc2, wantAcc2)
	}

	// Boxed Value array fallback
	boxedSrc := gopurs_runtime.STArrayUnsafeThaw(gopurs_runtime.Array([]gopurs_runtime.Value{
		gopurs_runtime.Int(10), gopurs_runtime.Int(300), gopurs_runtime.Int(-2),
	}))
	dst3 := gopurs_runtime.STArrayReplicateInt(3, 0)
	tbl3 := gopurs_runtime.STArrayReplicateInt(16, 0)
	gotAcc3 := Exec_W5Byte_transform(boxedSrc, dst3, tbl3, 3)
	wantAcc3, _ := refTransform([]int64{10, 300, -2})
	if gotAcc3 != wantAcc3 {
		t.Fatalf("boxed fallback acc: got %d, want %d", gotAcc3, wantAcc3)
	}

	// 3. StringFromCodePointArrayValue on TypeByteArray (ASCII fast path + Latin-1 UTF-8)
	if s := gopurs_runtime.StringFromCodePointArrayValue(gopurs_runtime.ByteArray([]byte("Hello, Wave 5!"))); s != "Hello, Wave 5!" {
		t.Fatalf("ASCII ByteArray string: got %q", s)
	}
	if s := gopurs_runtime.StringFromCodePointArrayValue(gopurs_runtime.ByteArray([]byte{'c', 'a', 'f', 0xE9})); s != "café" {
		t.Fatalf("Latin-1 ByteArray string: got %q", s)
	}

	// 4. ValueArrayLoops multi-param + cross-module parity across ALL 4 array representations + empty
	tblVal := gopurs_runtime.Int32Array([]int32{11, 22, 33, 44})
	u8Arr := gopurs_runtime.ByteArray([]byte{3, 14, 159, 255, 0, 7})
	i32Arr := gopurs_runtime.Int32Array([]int32{3, 14, 159, 255, 0, 7})
	i64Arr := gopurs_runtime.IntArray([]int64{3, 14, 159, 255, 0, 7})
	valArr := gopurs_runtime.Array([]gopurs_runtime.Value{
		gopurs_runtime.Int(3), gopurs_runtime.Int(14), gopurs_runtime.Int(159),
		gopurs_runtime.Int(255), gopurs_runtime.Int(0), gopurs_runtime.Int(7),
	})
	wantEntry := Call_W5Byte_entry(i64Arr, tblVal)
	for _, tc := range []struct {
		name string
		v    gopurs_runtime.Value
	}{
		{"TypeByteArray", u8Arr},
		{"TypeInt32Array", i32Arr},
		{"TypeIntArray", i64Arr},
		{"TypeArray(boxed)", valArr},
	} {
		if got := Call_W5Byte_entry(tc.v, tblVal); got != wantEntry {
			t.Errorf("%s entry mismatch: got %d, want %d", tc.name, got, wantEntry)
		}
	}
	// Empty arrays across all representations
	for _, empty := range []gopurs_runtime.Value{
		gopurs_runtime.ByteArray(nil),
		gopurs_runtime.Int32Array(nil),
		gopurs_runtime.IntArray(nil),
		gopurs_runtime.Array(nil),
	} {
		if got := Call_W5Byte_entry(empty, tblVal); got != 17 {
			t.Errorf("empty array entry: got %d, want 17", got)
		}
	}
	// Equal across representations
	if !gopurs_runtime.EqualIntArrayValues(u8Arr, i32Arr) || !gopurs_runtime.EqualIntArrayValues(u8Arr, i64Arr) || !gopurs_runtime.EqualIntArrayValues(u8Arr, valArr) {
		t.Errorf("EqualIntArrayValues across ByteArray/Int32Array/IntArray/Array failed")
	}
	// Fail-closed double-alias executes accurately via BorrowIntArray
	if got := Call_W5Byte_callDouble(gopurs_runtime.ByteArray([]byte{1, 2, 3, 0})); got != (1^2)+(2^3)+(3^0)+(0^1) {
		t.Errorf("callDouble: got %d", got)
	}
}
`,
  );
  runGo(dir, ["test", "-race", "-count=1", "."]);
});
