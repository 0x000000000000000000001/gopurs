import assert from "node:assert/strict";
import test from "node:test";
import * as Map from "../../../output/Data.Map/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { SymbolReference, generated } from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as STCodePointBuilderFusion from "../../../output/Gopurs.Opt.Fusion.STCodePointBuilderFusion/index.js";
import * as StringWriterSpec from "../../../output/Gopurs.Opt.Fusion.StringWriterSpec/index.js";
import * as STArrayLoops from "../../../output/Gopurs.Opt.Linear.STArrayLoops/index.js";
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

let pairSeq = 0;
const pushIntFastPair = (arrVar, expr) => {
  const lv = `__cpLen_${++pairSeq}`;
  return [
    new Go.GoAssign(lv, rtCall("STArrayPushIntFast", [new Go.GoVar(arrVar), expr])),
    new Go.GoIfElse(
      new Go.GoBinOp("<", new Go.GoVar(lv), new Go.GoInt(0)),
      [new Go.GoMutate(lv, rtCall("STArrayPushInt", [new Go.GoVar(arrVar), expr]))],
      [],
    ),
    new Go.GoMutate("_", new Go.GoVar(lv)),
  ];
};

test("Wave 5B: STCodePointBuilderFusion (STArrayNew, PrivateSTRegions, push helpers, ANF slice, soundness guards) + ValueArrayLoops + Hoist byte-range soundness (live go test -race)", (t) => {
  const mod = "W5B";

  // 1. Interprocedural push-only helper (ModeDiscardReturn) + local STArrayNew with early error exit
  const pushHelper = makeFn(
    mod,
    "Exec_W5B_pushRepeat",
    [new Tuple("cp", Go.TypeInt64.value), new Tuple("count", Go.TypeInt64.value), new Tuple("out", Go.TypeValue.value)],
    Go.TypeInt64.value,
    [
      new Go.GoForRange("i := int64(0); i < count; i++", [...pushIntFastPair("out", new Go.GoVar("cp"))]),
      new Go.GoAssign("__retLen", rtCall("STArrayPushInt", [new Go.GoVar("out"), new Go.GoInt(33)])),
      new Go.GoReturn(new Go.GoVar("__retLen")),
    ],
  );

  const buildWithHelperAndBranch = makeFn(
    mod,
    "Call_W5B_buildCpb",
    [new Tuple("cp", Go.TypeInt64.value), new Tuple("count", Go.TypeInt64.value), new Tuple("fail", Go.TypeBool.value)],
    Go.TypeString.value,
    [
      new Go.GoAssign("buf", rtCall("STArrayNew", [])),
      ...pushIntFastPair("buf", new Go.GoInt(91)),
      new Go.GoMutate(
        "_",
        new Go.GoCall(symRef(mod, "Exec_W5B_pushRepeat"), [
          new Go.GoVar("cp"),
          new Go.GoVar("count"),
          new Go.GoVar("buf"),
        ]),
      ),
      new Go.GoIfElse(new Go.GoVar("fail"), [new Go.GoReturn(new Go.GoString("ERR"))], []),
      ...pushIntFastPair("buf", new Go.GoInt(93)),
      new Go.GoAssign("frozen", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("buf")])),
      new Go.GoReturn(rtCall("StringFromCodePointArrayValue", [new Go.GoVar("frozen")])),
    ],
  );

  // 2. PrivateSTRegions []gopurs_runtime.Value{} + append(..., Int(cp)) + make/copy freeze
  const buildPrivateST = makeFn(
    mod,
    "Call_W5B_buildPriv",
    [new Tuple("cps", new Go.TypeNativeArray(Go.TypeInt64.value))],
    Go.TypeString.value,
    [
      new Go.GoAssign("__st_array0", Go.rawGo("[]gopurs_runtime.Value{}")),
      new Go.GoForRange("_, c := range cps", [
        new Go.GoMutate(
          "__st_array0",
          new Go.GoCall(new Go.GoVar("append"), [new Go.GoVar("__st_array0"), rtCall("Int", [new Go.GoVar("c")])]),
        ),
        new Go.GoAssign(
          "__st_len",
          new Go.GoCall(new Go.GoVar("int64"), [
            new Go.GoCall(new Go.GoVar("int64"), [new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("__st_array0")])]),
          ]),
        ),
        new Go.GoMutate("_", new Go.GoVar("__st_len")),
      ]),
      new Go.GoAssign(
        "__st_frozen1",
        new Go.GoCall(new Go.GoVar("make"), [
          Go.rawGo("[]gopurs_runtime.Value"),
          new Go.GoCall(new Go.GoVar("len"), [new Go.GoVar("__st_array0")]),
        ]),
      ),
      new Go.GoCall(new Go.GoVar("copy"), [new Go.GoVar("__st_frozen1"), new Go.GoVar("__st_array0")]),
      new Go.GoAssign("__st_val2", new Go.GoVar("__st_frozen1")),
      new Go.GoReturn(
        rtCall("StringFromCodePointArray", [rtCall("UnboxIntArray", [rtCall("Array", [new Go.GoVar("__st_val2")])])]),
      ),
    ],
  );

  // 3. ANF ArraySliceValue + StringFromCodePointArrayValue -> StringFromCodePointArraySliceValue
  const sliceAnf = makeFn(
    mod,
    "Call_W5B_sliceAnf",
    [new Tuple("arr", Go.TypeValue.value), new Tuple("lo", Go.TypeInt64.value), new Tuple("hi", Go.TypeInt64.value)],
    Go.TypeString.value,
    [
      new Go.GoAssign("sl", rtCall("ArraySliceValue", [new Go.GoVar("lo"), new Go.GoVar("hi"), new Go.GoVar("arr")])),
      new Go.GoReturn(rtCall("StringFromCodePointArrayValue", [new Go.GoVar("sl")])),
    ],
  );

  // 4. Negative soundness cases: must NOT fuse!
  // 4a. Push after freeze
  const negPushAfterFreeze = makeFn(
    mod,
    "Call_W5B_negPushAfterFreeze",
    [new Tuple("cp", Go.TypeInt64.value)],
    Go.TypeString.value,
    [
      new Go.GoAssign("buf", rtCall("STArrayNew", [])),
      ...pushIntFastPair("buf", new Go.GoVar("cp")),
      new Go.GoAssign("frz", rtCall("STArrayFreeze", [new Go.GoVar("buf")])),
      ...pushIntFastPair("buf", new Go.GoInt(88)),
      new Go.GoReturn(rtCall("StringFromCodePointArrayValue", [new Go.GoVar("frz")])),
    ],
  );

  // 4b. Live push length return
  const negLiveLen = makeFn(mod, "Call_W5B_negLiveLen", [new Tuple("cp", Go.TypeInt64.value)], Go.TypeInt64.value, [
    new Go.GoAssign("buf", rtCall("STArrayNew", [])),
    new Go.GoAssign("n", rtCall("STArrayPushInt", [new Go.GoVar("buf"), new Go.GoVar("cp")])),
    new Go.GoAssign("frz", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("buf")])),
    new Go.GoMutate("_", rtCall("StringFromCodePointArrayValue", [new Go.GoVar("frz")])),
    new Go.GoReturn(new Go.GoVar("n")),
  ]);

  // 4c. Escaping frozen array (also read by ArrayAccessInt)
  const negEscape = makeFn(mod, "Call_W5B_negEscape", [new Tuple("cp", Go.TypeInt64.value)], Go.TypeString.value, [
    new Go.GoAssign("buf", rtCall("STArrayNew", [])),
    ...pushIntFastPair("buf", new Go.GoVar("cp")),
    new Go.GoAssign("frz", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("buf")])),
    new Go.GoMutate("_", rtCall("ArrayAccessInt", [new Go.GoVar("frz"), new Go.GoInt(0)])),
    new Go.GoReturn(rtCall("StringFromCodePointArrayValue", [new Go.GoVar("frz")])),
  ]);

  // 5. ValueArrayLoops: StringFromCodePointArraySliceInt64 -> _u8/_i32/_val
  const sliceNative = makeFn(
    mod,
    "Call_W5B_sliceNative",
    [
      new Tuple("arr", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("lo", Go.TypeInt64.value),
      new Tuple("hi", Go.TypeInt64.value),
    ],
    Go.TypeString.value,
    [
      new Go.GoReturn(
        rtCall("StringFromCodePointArraySliceInt64", [new Go.GoVar("arr"), new Go.GoVar("lo"), new Go.GoVar("hi")]),
      ),
    ],
  );

  const sliceNativeCaller = makeFn(
    mod,
    "Call_W5B_sliceNativeCaller",
    [new Tuple("v", Go.TypeValue.value), new Tuple("lo", Go.TypeInt64.value), new Tuple("hi", Go.TypeInt64.value)],
    Go.TypeString.value,
    [
      new Go.GoReturn(
        new Go.GoCall(symRef(mod, "Call_W5B_sliceNative"), [
          rtCall("BorrowIntArray", [new Go.GoVar("v")]),
          new Go.GoVar("lo"),
          new Go.GoVar("hi"),
        ]),
      ),
    ],
  );

  // 6. Hoist byte-range soundness: nested loop poking val > 255 into stArrayBytes
  //    MUST preserve `uint64(v) <= 255` and promote to int32 instead of truncating!
  const nestedBytePoke = makeFn(
    mod,
    "Call_W5B_nestedBytePoke",
    [new Tuple("arr", Go.TypeValue.value), new Tuple("val", Go.TypeInt64.value)],
    Go.TypeInt64.value,
    [
      new Go.GoForRange("outer := int64(0); outer < 2; outer++", [
        new Go.GoForRange("inner := int64(0); inner < 2; inner++", [
          new Go.GoAssign("__stPoIdx_1", new Go.GoVar("inner")),
          new Go.GoAssign("__stPoVal_1", new Go.GoVar("val")),
          new Go.GoAssign("__stPoArr_1", new Go.GoVar("arr")),
          Go.rawGo("var __stPoOk_1 bool"),
          new Go.GoIfElse(
            Go.rawGo(
              "__stPoSl_1 := gopurs_runtime.STArrayInt32s(__stPoArr_1); uint64(__stPoIdx_1) < uint64(len(__stPoSl_1)) && int64(int32(__stPoVal_1)) == __stPoVal_1",
            ),
            [
              new Go.GoMutate(
                "__stPoSl_1[__stPoIdx_1]",
                new Go.GoCall(new Go.GoVar("int32"), [new Go.GoVar("__stPoVal_1")]),
              ),
              new Go.GoMutate("__stPoOk_1", Go.rawGo("true")),
            ],
            [
              new Go.GoIfElse(
                Go.rawGo(
                  "__stPoSlB_1 := gopurs_runtime.STArrayBytes(__stPoArr_1); uint64(__stPoIdx_1) < uint64(len(__stPoSlB_1)) && uint64(__stPoVal_1) <= 255",
                ),
                [
                  new Go.GoMutate(
                    "__stPoSlB_1[__stPoIdx_1]",
                    new Go.GoCall(new Go.GoVar("byte"), [new Go.GoVar("__stPoVal_1")]),
                  ),
                  new Go.GoMutate("__stPoOk_1", Go.rawGo("true")),
                ],
                [
                  new Go.GoIfElse(
                    Go.rawGo(
                      "__stPoSl64_1 := gopurs_runtime.STArrayInts(__stPoArr_1); uint64(__stPoIdx_1) < uint64(len(__stPoSl64_1))",
                    ),
                    [
                      new Go.GoMutate("__stPoSl64_1[__stPoIdx_1]", new Go.GoVar("__stPoVal_1")),
                      new Go.GoMutate("__stPoOk_1", Go.rawGo("true")),
                    ],
                    [
                      new Go.GoMutate(
                        "__stPoOk_1",
                        rtCall("STArrayPokeIntSlow", [
                          new Go.GoVar("__stPoArr_1"),
                          new Go.GoVar("__stPoIdx_1"),
                          new Go.GoVar("__stPoVal_1"),
                        ]),
                      ),
                    ],
                  ),
                ],
              ),
            ],
          ),
          new Go.GoMutate("_", new Go.GoVar("__stPoOk_1")),
        ]),
      ]),
      new Go.GoReturn(rtCall("STArrayPartialPeekIntSlow", [new Go.GoVar("arr"), new Go.GoInt(0)])),
    ],
  );

  // 7. StringWriterSpec: direct WriteCodePointSliceInt64 into StringBuilder
  const quoteSlice = makeFn(
    mod,
    "Call_W5B_quoteSlice",
    [
      new Tuple("cps", new Go.TypeNativeArray(Go.TypeInt64.value)),
      new Tuple("lo", Go.TypeInt64.value),
      new Tuple("hi", Go.TypeInt64.value),
    ],
    Go.TypeString.value,
    [
      Go.rawGo("var __sb gopurs_runtime.StringBuilder"),
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("__sb"), "WriteByte"), [
        new Go.GoCall(new Go.GoVar("byte"), [new Go.GoInt(34)]),
      ]),
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("__sb"), "WriteString"), [
        rtCall("StringFromCodePointArraySliceInt64", [new Go.GoVar("cps"), new Go.GoVar("lo"), new Go.GoVar("hi")]),
      ]),
      new Go.GoCall(new Go.GoSelector(new Go.GoVar("__sb"), "WriteByte"), [
        new Go.GoCall(new Go.GoVar("byte"), [new Go.GoInt(34)]),
      ]),
      new Go.GoReturn(new Go.GoCall(new Go.GoSelector(new Go.GoVar("__sb"), "Finish"), [])),
    ],
  );

  // 8. SliceParams non-CAF frozen int32 STArray stays compact MakeSliceInt32 + Int32Array
  const frozenInt32 = makeFn(mod, "Call_W5B_frozenInt32", [new Tuple("n", Go.TypeInt64.value)], Go.TypeValue.value, [
    new Go.GoAssign("buf", rtCall("STArrayReplicateInt", [new Go.GoVar("n"), new Go.GoInt(0)])),
    new Go.GoAssign("__stPoIdx_9", new Go.GoInt(1)),
    new Go.GoAssign("__stPoVal_9", new Go.GoInt(42)),
    new Go.GoAssign("__stPoArr_9", new Go.GoVar("buf")),
    Go.rawGo("var __stPoOk_9 bool"),
    new Go.GoIfElse(
      Go.rawGo(
        "__stPoSl_9 := gopurs_runtime.STArrayInt32s(__stPoArr_9); uint64(__stPoIdx_9) < uint64(len(__stPoSl_9)) && int64(int32(__stPoVal_9)) == __stPoVal_9",
      ),
      [
        new Go.GoMutate("__stPoSl_9[__stPoIdx_9]", new Go.GoCall(new Go.GoVar("int32"), [new Go.GoVar("__stPoVal_9")])),
        new Go.GoMutate("__stPoOk_9", Go.rawGo("true")),
      ],
      [
        new Go.GoIfElse(
          Go.rawGo(
            "__stPoSl64_9 := gopurs_runtime.STArrayInts(__stPoArr_9); uint64(__stPoIdx_9) < uint64(len(__stPoSl64_9))",
          ),
          [
            new Go.GoMutate("__stPoSl64_9[__stPoIdx_9]", new Go.GoVar("__stPoVal_9")),
            new Go.GoMutate("__stPoOk_9", Go.rawGo("true")),
          ],
          [
            new Go.GoMutate(
              "__stPoOk_9",
              rtCall("STArrayPokeIntSlow", [
                new Go.GoVar("__stPoArr_9"),
                new Go.GoVar("__stPoIdx_9"),
                new Go.GoVar("__stPoVal_9"),
              ]),
            ),
          ],
        ),
      ],
    ),
    new Go.GoMutate("_", new Go.GoVar("__stPoOk_9")),
    new Go.GoReturn(rtCall("STArrayUnsafeFreeze", [new Go.GoVar("buf")])),
  ]);

  const cpbDecls = STCodePointBuilderFusion.optimizeDecls(mod)([
    pushHelper,
    buildWithHelperAndBranch,
    buildPrivateST,
    sliceAnf,
    negPushAfterFreeze,
    negLiveLen,
    negEscape,
  ]);
  const valArrRes = ValueArrayLoops.optimizeDeclsWith(mod)(Map.empty)([sliceNative, sliceNativeCaller]);
  const hoistDecls = STArrayLoops.optimizeDecls(mod)([nestedBytePoke, frozenInt32]);
  const swDecls = StringWriterSpec.optimizeDecls(mod)([quoteSlice]);

  const cpbCode = cpbDecls.map(printGoDecl).join("\n\n");
  const valArrCode = valArrRes.decls.map(printGoDecl).join("\n\n");
  const hoistCode = hoistDecls.map(printGoDecl).join("\n\n");
  const swCode = swDecls.map(printGoDecl).join("\n\n");

  // Structural assertions
  assert.match(cpbCode, /var buf__cpb gopurs_runtime\.CodePointBuilder/);
  assert.match(cpbCode, /ExecCpbV_Exec_W5B_pushRepeat_p2/);
  assert.match(cpbCode, /buf__cpb\.WriteCodePoint/);
  assert.match(cpbCode, /buf__cpb\.Finish\(\)/);
  assert.match(cpbCode, /var __st_array0__cpb gopurs_runtime\.CodePointBuilder/);
  assert.match(cpbCode, /gopurs_runtime\.StringFromCodePointArraySliceValue\(arr, lo, hi\)/);

  // Negative cases must NOT use CodePointBuilder
  const negSection = cpbDecls
    .filter((d) => d.value0.name.name.startsWith("Call_W5B_neg"))
    .map(printGoDecl)
    .join("\n");
  assert.doesNotMatch(negSection, /CodePointBuilder/);

  // ValueArrayLoops must specialize sliceNative to _u8/_i32/_val
  assert.match(valArrCode, /Call_W5B_sliceNative___gopurs_valarr_0_u8/);
  assert.match(valArrCode, /StringFromCodePointArraySliceBytes/);
  assert.match(valArrCode, /StringFromCodePointArraySliceInt32/);
  assert.match(valArrCode, /StringFromCodePointArraySliceValues/);

  // Hoist soundness: NEVER emit `int64(int32(...)) == ...` guarding a `byte(...)` write!
  assert.doesNotMatch(hoistCode, /int64\(int32\(__stPoVal_1\)\) == __stPoVal_1\s*\{\s*[^\n]*byte\(/);
  // Non-CAF frozen proven-int32 STArray stays compact MakeSliceInt32 + Int32Array
  assert.match(hoistCode, /gopurs_runtime\.MakeSliceInt32\(n, 0\)/);
  assert.match(hoistCode, /gopurs_runtime\.Int32Array\(buf\)/);

  // StringWriterSpec must rewrite WriteString(StringFromCodePointArraySliceInt64(...)) -> WriteCodePointSliceInt64(...)
  assert.match(swCode, /__wsb\.WriteCodePointSliceInt64\(cps, lo, hi\)/);
  assert.doesNotMatch(swCode, /StringFromCodePointArraySliceInt64/);

  // Live go test -race execution!
  const dir = goModule(t, "w5b-live-", { module: "w5b_live", runtime: runtimeGoCode });
  writeGoFile(
    dir,
    "purescript/w5b.go",
    `package purescript

import gopurs_runtime "w5b_live/gopurs_runtime"

${cpbCode}

${valArrCode}

${hoistCode}

${swCode}
`,
  );
  writeGoFile(
    dir,
    "purescript/w5b_test.go",
    `package purescript

import (
	"strings"
	"testing"
	gopurs_runtime "w5b_live/gopurs_runtime"
)

func TestWave5BLive(t *testing.T) {
	// 1. Short ASCII + early exit + long ASCII (> 128 bytes) + UTF-8 + surrogates
	if got := Call_W5B_buildCpb('a', 5, false); got != "[aaaaa!]" {
		t.Fatalf("short ASCII: got %q", got)
	}
	if got := Call_W5B_buildCpb('a', 5, true); got != "ERR" {
		t.Fatalf("early error exit: got %q", got)
	}
	if got := Call_W5B_buildCpb('z', 200, false); got != "["+strings.Repeat("z", 200)+"!]" {
		t.Fatalf("long ASCII (>128): got len=%d", len(got))
	}
	if got := Call_W5B_buildCpb(0x1F600, 3, false); got != "[\\U0001F600\\U0001F600\\U0001F600!]" {
		t.Fatalf("emoji UTF-8: got %x", got)
	}
	if got := Call_W5B_buildCpb(0xD83D, 2, false); got != "[\\xed\\xa0\\xbd\\xed\\xa0\\xbd!]" {
		t.Fatalf("surrogate WTF-8: got %x", got)
	}

	// 2. PrivateSTRegions CodePointBuilder fusion
	cps := []int64{'h', 'i', ' ', 0x00E9, ' ', 0x20AC, ' ', 0x1F600, ' ', 0xD800, -5}
	wantPriv := gopurs_runtime.StringFromCodePointArray(cps)
	if got := Call_W5B_buildPriv(cps); got != wantPriv {
		t.Fatalf("buildPriv = %x, want %x", got, wantPriv)
	}

	// 3. ANF slice + ValueArrayLoops slice across ByteArray, Int32Array, IntArray, Array
	bArr := gopurs_runtime.ByteArray([]byte("prefix-hello-suffix"))
	if got := Call_W5B_sliceAnf(bArr, 7, 12); got != "hello" {
		t.Fatalf("sliceAnf ByteArray = %q", got)
	}
	if got := Call_W5B_sliceNativeCaller(bArr, 7, 12); got != "hello" {
		t.Fatalf("sliceNativeCaller ByteArray = %q", got)
	}
	i32Arr := gopurs_runtime.Int32Array([]int32{'A', 0x20AC, 0x1F600, 'Z'})
	if got := Call_W5B_sliceNativeCaller(i32Arr, 1, 3); got != "\\u20ac\\U0001F600" {
		t.Fatalf("sliceNativeCaller Int32Array = %x", got)
	}
	i64Arr := gopurs_runtime.IntArrayRaw([]int64{'X', 'Y', 'Z'})
	if got := Call_W5B_sliceNativeCaller(i64Arr, -2, 3); got != "YZ" {
		t.Fatalf("sliceNativeCaller IntArray = %q", got)
	}
	vArr := gopurs_runtime.Array([]gopurs_runtime.Value{gopurs_runtime.Int('p'), gopurs_runtime.Int('q'), gopurs_runtime.Int('r')})
	if got := Call_W5B_sliceNativeCaller(vArr, 0, 2); got != "pq" {
		t.Fatalf("sliceNativeCaller Array = %q", got)
	}

	// 4. Negative soundness cases still execute accurately
	if got := Call_W5B_negPushAfterFreeze('A'); got != "A" {
		t.Fatalf("negPushAfterFreeze = %q, want A", got)
	}
	if got := Call_W5B_negLiveLen('B'); got != 1 {
		t.Fatalf("negLiveLen = %d, want 1", got)
	}
	if got := Call_W5B_negEscape('C'); got != "C" {
		t.Fatalf("negEscape = %q, want C", got)
	}

	// 5. Hoist byte-range soundness: writing 300 (> 255) into a byte-backed STArray must promote, NEVER truncate to 44!
	stBytes := gopurs_runtime.STArrayReplicateInt(600, 7)
	if got := Call_W5B_nestedBytePoke(stBytes, 300); got != 300 {
		t.Fatalf("nestedBytePoke(stBytes, 300) = %d, want 300 (must not truncate to byte)", got)
	}
	stBytes2 := gopurs_runtime.STArrayReplicateInt(600, 7)
	if got := Call_W5B_nestedBytePoke(stBytes2, 200); got != 200 {
		t.Fatalf("nestedBytePoke(stBytes2, 200) = %d, want 200", got)
	}

	// 6. StringWriterSpec direct WriteCodePointSliceInt64
	if got := Call_W5B_quoteSlice([]int64{'[', 'o', 'k', 0x20AC, ']'}, 1, 4); got != "\\"ok\\u20ac\\"" {
		t.Fatalf("quoteSlice = %q", got)
	}

	// 7. Non-CAF frozen proven-int32 STArray stays compact TypeInt32Array
	frz32 := Call_W5B_frozenInt32(8)
	if frz32.Type != gopurs_runtime.TypeInt32Array || gopurs_runtime.ArrayAccessInt(frz32, 1) != 42 {
		t.Fatalf("frozenInt32 = type %d val[1]=%d", frz32.Type, gopurs_runtime.ArrayAccessInt(frz32, 1))
	}
}
`,
  );

  runGo(dir, ["test", "-race", "-v", "./purescript"]);
});
