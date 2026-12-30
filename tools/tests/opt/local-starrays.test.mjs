import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import * as GoSym from "../../../output/Gopurs.Ast.GoSymbol/index.js";
import { printGoDecl } from "../../../output/Gopurs.Ast.Printer/index.js";
import * as LocalSTArrays from "../../../output/Gopurs.Opt.Linear.LocalSTArrays/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";

const rtCall = (fn, args) => new Go.GoCall(new Go.GoSelector(new Go.GoVar("gopurs_runtime"), fn), args);

const pushPair = (arrVar, lenVar, fastFn, slowFn, valExpr) => [
  new Go.GoAssign(lenVar, rtCall(fastFn, [new Go.GoVar(arrVar), valExpr])),
  new Go.GoIfElse(
    new Go.GoBinOp("<", new Go.GoVar(lenVar), new Go.GoInt(0)),
    [new Go.GoMutate(lenVar, rtCall(slowFn, [new Go.GoVar(arrVar), valExpr]))],
    [],
  ),
  new Go.GoMutate("_", new Go.GoVar(lenVar)),
];

const mkFn = (name, params, result, stmts) =>
  new Go.GoFunctionDecl({
    name: GoSym.generated("LocalSTProbe")(name),
    params,
    result,
    body: new Go.GoBlock(stmts),
  });

test("LocalSTArrays: fuses UnboxIntArray(ArraySliceValue(lo, hi, arr)) into UnboxIntArraySlice", () => {
  const decl = mkFn(
    "SliceUnbox",
    [new Tuple("arr", Go.TypeValue.value), new Tuple("lo", Go.TypeInt64.value), new Tuple("hi", Go.TypeInt64.value)],
    new Go.TypeNativeArray(Go.TypeInt64.value),
    [
      new Go.GoReturn(
        new Go.GoUnboxIntArray(
          rtCall("ArraySliceValue", [new Go.GoVar("lo"), new Go.GoVar("hi"), new Go.GoVar("arr")]),
        ),
      ),
    ],
  );
  const out = LocalSTArrays.optimizeDecls([decl]).map(printGoDecl).join("\n");
  assert.match(out, /gopurs_runtime\.UnboxIntArraySlice\(lo, hi, arr\)/);
  assert.doesNotMatch(out, /ArraySliceValue/);
  assert.doesNotMatch(out, /UnboxIntArray\(/);
});

test("LocalSTArrays: scalarizes non-escaping STArrayNew across Int, Float, String, and Value with zero-copy terminal unsafeFreeze", () => {
  const cases = [
    {
      label: "Int",
      fastFn: "STArrayPushIntFast",
      slowFn: "STArrayPushInt",
      valExpr: new Go.GoInt(42),
      unbox: (v) => new Go.GoUnboxIntArray(new Go.GoVar(v)),
      retType: new Go.TypeNativeArray(Go.TypeInt64.value),
      sliceInit: /\[\]int64\{\}/,
    },
    {
      label: "Float",
      fastFn: "STArrayPushFloatFast",
      slowFn: "STArrayPushFloat",
      valExpr: Go.rawGo("float64(-0.0)"),
      unbox: (v) => rtCall("Float64Slice", [new Go.GoVar(v)]),
      retType: new Go.TypeNativeArray(Go.TypeFloat64.value),
      sliceInit: /\[\]float64\{\}/,
    },
    {
      label: "String",
      fastFn: "STArrayPushStringFast",
      slowFn: "STArrayPushString",
      valExpr: new Go.GoString("hello"),
      unbox: (v) => rtCall("StringSlice", [new Go.GoVar(v)]),
      retType: new Go.TypeNativeArray(Go.TypeString.value),
      sliceInit: /\[\]string\{\}/,
    },
    {
      label: "Value",
      fastFn: "STArrayPushFast",
      slowFn: "STArrayPush",
      valExpr: Go.rawGo("gopurs_runtime.Bool(true)"),
      unbox: (v) => rtCall("ArrayValues", [new Go.GoVar(v)]),
      retType: new Go.TypeNativeArray(Go.TypeValue.value),
      sliceInit: /\[\]gopurs_runtime\.Value\{\}/,
    },
  ];

  for (const tc of cases) {
    const decl = mkFn("Build_" + tc.label, [], tc.retType, [
      new Go.GoAssign("arr", rtCall("STArrayNew", [])),
      ...pushPair("arr", "n1", tc.fastFn, tc.slowFn, tc.valExpr),
      new Go.GoAssign("curLen", rtCall("STArrayLength", [new Go.GoVar("arr")])),
      new Go.GoMutate("_", new Go.GoVar("curLen")),
      new Go.GoAssign("frozen", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr")])),
      new Go.GoReturn(tc.unbox("frozen")),
    ]);
    const out = LocalSTArrays.optimizeDecls([decl]).map(printGoDecl).join("\n");
    assert.match(out, tc.sliceInit, `${tc.label}: should init plain typed Go slice`);
    assert.match(out, /arr = append\(arr,/, `${tc.label}: should rewrite push pair to append`);
    assert.doesNotMatch(out, /STArrayPush/, `${tc.label}: no STArrayPush calls should remain`);
    assert.doesNotMatch(out, /STArrayUnsafeFreeze/, `${tc.label}: terminal unsafeFreeze should be eliminated`);
    assert.doesNotMatch(out, /CopySlice/, `${tc.label}: terminal unsafeFreeze must not copy`);
    assert.match(out, /int64\(len\(arr\)\)/, `${tc.label}: STArrayLength should lower to int64(len(arr))`);
  }
});

test("LocalSTArrays: preserves CopySlice on STArrayFreeze and post-freeze mutation, and fails closed on escaping/mixed/GoRaw handles", () => {
  // 1. Safe STArrayFreeze -> must box via CopySlice
  const safeFreezeDecl = mkFn("SafeFreeze", [], Go.TypeValue.value, [
    new Go.GoAssign("arr", rtCall("STArrayNew", [])),
    ...pushPair("arr", "n1", "STArrayPushIntFast", "STArrayPushInt", new Go.GoInt(1)),
    new Go.GoReturn(rtCall("STArrayFreeze", [new Go.GoVar("arr")])),
  ]);
  const safeOut = LocalSTArrays.optimizeDecls([safeFreezeDecl]).map(printGoDecl).join("\n");
  assert.match(safeOut, /gopurs_runtime\.IntArrayRaw\(gopurs_runtime\.CopySlice\[int64\]\(arr\)\)/);

  // 2. Post-freeze mutation after STArrayUnsafeFreeze -> must CopySlice
  const mutAfterDecl = mkFn("MutAfter", [], Go.TypeValue.value, [
    new Go.GoAssign("arr", rtCall("STArrayNew", [])),
    ...pushPair("arr", "n1", "STArrayPushIntFast", "STArrayPushInt", new Go.GoInt(1)),
    new Go.GoAssign("snap", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr")])),
    ...pushPair("arr", "n2", "STArrayPushIntFast", "STArrayPushInt", new Go.GoInt(2)),
    new Go.GoReturn(new Go.GoVar("snap")),
  ]);
  const mutOut = LocalSTArrays.optimizeDecls([mutAfterDecl]).map(printGoDecl).join("\n");
  assert.match(mutOut, /CopySlice\[int64\]\(arr\)/);

  // 3. Escaping into another call -> fail closed
  const escapingDecl = mkFn("Escaping", [], Go.TypeValue.value, [
    new Go.GoAssign("arr", rtCall("STArrayNew", [])),
    ...pushPair("arr", "n1", "STArrayPushIntFast", "STArrayPushInt", new Go.GoInt(1)),
    new Go.GoReturn(new Go.GoCall(new Go.GoVar("someHelper"), [new Go.GoVar("arr")])),
  ]);
  const escOut = LocalSTArrays.optimizeDecls([escapingDecl]).map(printGoDecl).join("\n");
  assert.match(escOut, /STArrayNew\(\)/);
  assert.match(escOut, /STArrayPushIntFast/);

  // 4. Escaping into closure -> fail closed
  const closureDecl = mkFn("InClosure", [], Go.TypeValue.value, [
    new Go.GoAssign("arr", rtCall("STArrayNew", [])),
    new Go.GoAssign(
      "fn",
      new Go.GoFuncBlock(
        [],
        [
          ...pushPair("arr", "n1", "STArrayPushIntFast", "STArrayPushInt", new Go.GoInt(5)),
          new Go.GoReturn(rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr")])),
        ],
        Go.TypeValue.value,
      ),
    ),
    new Go.GoReturn(new Go.GoCall(new Go.GoVar("fn"), [])),
  ]);
  const closOut = LocalSTArrays.optimizeDecls([closureDecl]).map(printGoDecl).join("\n");
  assert.match(closOut, /STArrayNew\(\)/);

  // 5. Mixed element push kinds -> fail closed
  const mixedDecl = mkFn("MixedKinds", [], Go.TypeValue.value, [
    new Go.GoAssign("arr", rtCall("STArrayNew", [])),
    ...pushPair("arr", "n1", "STArrayPushIntFast", "STArrayPushInt", new Go.GoInt(1)),
    ...pushPair("arr", "n2", "STArrayPushStringFast", "STArrayPushString", new Go.GoString("x")),
    new Go.GoReturn(rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr")])),
  ]);
  const mixOut = LocalSTArrays.optimizeDecls([mixedDecl]).map(printGoDecl).join("\n");
  assert.match(mixOut, /STArrayNew\(\)/);

  // 6. Referenced in GoRaw -> fail closed
  const rawDecl = mkFn("RawUse", [], Go.TypeValue.value, [
    new Go.GoAssign("arr", rtCall("STArrayNew", [])),
    ...pushPair("arr", "n1", "STArrayPushIntFast", "STArrayPushInt", new Go.GoInt(1)),
    new Go.GoReturn(Go.rawGo("gopurs_runtime.STArrayFreeze(arr)")),
  ]);
  const rawOut = LocalSTArrays.optimizeDecls([rawDecl]).map(printGoDecl).join("\n");
  assert.match(rawOut, /STArrayNew\(\)/);
});

test("LocalSTArrays: live go test -race verifies Int, Float (NaN/-0.0/+Inf), String, Value, mutation-after-freeze isolation, and UnboxIntArraySlice", () => {
  const decls = [
    mkFn("BuildInts", [new Tuple("n", Go.TypeInt64.value)], new Go.TypeNativeArray(Go.TypeInt64.value), [
      new Go.GoAssign("arr", rtCall("STArrayNew", [])),
      new Go.GoAssign("i", Go.rawGo("int64(0)")),
      new Go.GoFor("", [
        new Go.GoIfElse(new Go.GoBinOp(">=", new Go.GoVar("i"), new Go.GoVar("n")), [Go.rawGo("break")], []),
        ...pushPair(
          "arr",
          "l",
          "STArrayPushIntFast",
          "STArrayPushInt",
          new Go.GoBinOp("*", new Go.GoVar("i"), new Go.GoInt(3)),
        ),
        new Go.GoMutate("i", new Go.GoBinOp("+", new Go.GoVar("i"), new Go.GoInt(1))),
      ]),
      new Go.GoAssign("f", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr")])),
      new Go.GoReturn(new Go.GoUnboxIntArray(new Go.GoVar("f"))),
    ]),
    mkFn(
      "BuildFloats",
      [new Tuple("xs", new Go.TypeNativeArray(Go.TypeFloat64.value))],
      new Go.TypeNativeArray(Go.TypeFloat64.value),
      [
        new Go.GoAssign("arr", rtCall("STArrayNew", [])),
        new Go.GoForRange("_, v := range xs", [
          ...pushPair("arr", "l", "STArrayPushFloatFast", "STArrayPushFloat", new Go.GoVar("v")),
        ]),
        new Go.GoAssign("f", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr")])),
        new Go.GoReturn(rtCall("Float64Slice", [new Go.GoVar("f")])),
      ],
    ),
    mkFn(
      "BuildStrings",
      [new Tuple("xs", new Go.TypeNativeArray(Go.TypeString.value))],
      new Go.TypeNativeArray(Go.TypeString.value),
      [
        new Go.GoAssign("arr", rtCall("STArrayNew", [])),
        new Go.GoForRange("_, v := range xs", [
          ...pushPair("arr", "l", "STArrayPushStringFast", "STArrayPushString", new Go.GoVar("v")),
        ]),
        new Go.GoAssign("f", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr")])),
        new Go.GoReturn(rtCall("StringSlice", [new Go.GoVar("f")])),
      ],
    ),
    mkFn(
      "BuildValues",
      [new Tuple("xs", new Go.TypeNativeArray(Go.TypeValue.value))],
      new Go.TypeNativeArray(Go.TypeValue.value),
      [
        new Go.GoAssign("arr", rtCall("STArrayNew", [])),
        new Go.GoForRange("_, v := range xs", [
          ...pushPair("arr", "l", "STArrayPushFast", "STArrayPush", new Go.GoVar("v")),
        ]),
        new Go.GoAssign("f", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr")])),
        new Go.GoReturn(rtCall("ArrayValues", [new Go.GoVar("f")])),
      ],
    ),
    mkFn("MutateAfterFreezeIsolation", [], Go.TypeValue.value, [
      new Go.GoAssign("arr", rtCall("STArrayNew", [])),
      ...pushPair("arr", "l1", "STArrayPushIntFast", "STArrayPushInt", new Go.GoInt(10)),
      ...pushPair("arr", "l2", "STArrayPushIntFast", "STArrayPushInt", new Go.GoInt(20)),
      new Go.GoAssign("snap", rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr")])),
      ...pushPair("arr", "l3", "STArrayPushIntFast", "STArrayPushInt", new Go.GoInt(30)),
      new Go.GoReturn(new Go.GoVar("snap")),
    ]),
    mkFn(
      "SliceUnbox",
      [new Tuple("arr", Go.TypeValue.value), new Tuple("lo", Go.TypeInt64.value), new Tuple("hi", Go.TypeInt64.value)],
      new Go.TypeNativeArray(Go.TypeInt64.value),
      [
        new Go.GoReturn(
          new Go.GoUnboxIntArray(
            rtCall("ArraySliceValue", [new Go.GoVar("lo"), new Go.GoVar("hi"), new Go.GoVar("arr")]),
          ),
        ),
      ],
    ),
  ];

  const optimized = LocalSTArrays.optimizeDecls(decls).map(printGoDecl).join("\n\n");
  assert.doesNotMatch(optimized, /STArrayPush/);
  assert.match(optimized, /UnboxIntArraySlice/);

  const dir = mkdtempSync(join(tmpdir(), "gopurs-local-starrays-"));
  try {
    writeFileSync(join(dir, "go.mod"), "module localstprobe\n\ngo 1.24\n");
    writeFileSync(
      join(dir, "gopurs_runtime.go"),
      runtimeGoCode.replace(/^package gopurs_runtime/m, "package localstprobe"),
    );
    const rewritten = optimized.replaceAll("gopurs_runtime.", "");
    writeFileSync(join(dir, "gen.go"), `package localstprobe\n\n${rewritten}\n`);
    writeFileSync(
      join(dir, "gen_test.go"),
      `package localstprobe

import (
	"math"
	"testing"
)

func TestLocalSTArraysRuntime(t *testing.T) {
	ints := BuildInts(5)
	wantInts := []int64{0, 3, 6, 9, 12}
	if len(ints) != len(wantInts) {
		t.Fatalf("ints len=%d", len(ints))
	}
	for i := range wantInts {
		if ints[i] != wantInts[i] {
			t.Fatalf("ints[%d]=%d want %d", i, ints[i], wantInts[i])
		}
	}

	negZero := math.Copysign(0, -1)
	inFloats := []float64{negZero, math.NaN(), math.Inf(1), math.Inf(-1), 3.25}
	flts := BuildFloats(inFloats)
	if len(flts) != len(inFloats) {
		t.Fatalf("flts len=%d", len(flts))
	}
	if !math.Signbit(flts[0]) || flts[0] != 0 {
		t.Fatalf("expected -0.0 preserved, got %v", flts[0])
	}
	if !math.IsNaN(flts[1]) {
		t.Fatalf("expected NaN preserved")
	}
	if !math.IsInf(flts[2], 1) || !math.IsInf(flts[3], -1) || flts[4] != 3.25 {
		t.Fatalf("unexpected floats: %v", flts)
	}

	strs := BuildStrings([]string{"a", "", "café"})
	if len(strs) != 3 || strs[0] != "a" || strs[1] != "" || strs[2] != "café" {
		t.Fatalf("unexpected strings: %v", strs)
	}

	vals := BuildValues([]Value{Bool(true), Str("ok"), Int(9)})
	if len(vals) != 3 || !vals[0].BoolVal() || vals[1].StrVal() != "ok" || vals[2].IntVal != 9 {
		t.Fatalf("unexpected values: %v", vals)
	}

	snap := UnboxIntArray(MutateAfterFreezeIsolation())
	if len(snap) != 2 || snap[0] != 10 || snap[1] != 20 {
		t.Fatalf("mutation after freeze leaked into snap: %v", snap)
	}

	// Test UnboxIntArraySlice across byte, int32, int64, and boxed Value arrays + out-of-bounds clamping
	cases := []struct {
		name string
		arr  Value
	}{
		{"bytes", ByteArray([]byte{10, 20, 30, 40, 50})},
		{"int32", IntArray([]int64{10, 20, 30, 40, 50})},
		{"int64", IntArrayRaw([]int64{10, 20, 30, 40, 50})},
		{"boxed", Array([]Value{Int(10), Int(20), Int(30), Int(40), Int(50)})},
	}
	for _, tc := range cases {
		sl := SliceUnbox(tc.arr, 1, 4)
		if len(sl) != 3 || sl[0] != 20 || sl[1] != 30 || sl[2] != 40 {
			t.Fatalf("%s slice(1,4)=%v", tc.name, sl)
		}
		empty := SliceUnbox(tc.arr, 4, 2)
		if len(empty) != 0 {
			t.Fatalf("%s slice(4,2)=%v want empty", tc.name, empty)
		}
		neg := SliceUnbox(tc.arr, -2, 10)
		if len(neg) != 2 || neg[0] != 40 || neg[1] != 50 {
			t.Fatalf("%s slice(-2,10)=%v", tc.name, neg)
		}
	}
}
`,
    );
    const res = spawnSync("go", ["test", "-race", "-count=1", "."], {
      cwd: dir,
      env: { ...process.env, GOMAXPROCS: "2" },
      encoding: "utf8",
    });
    assert.equal(res.status, 0, `go test failed:\n${res.stdout}\n${res.stderr}`);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});

test("Wave 6F-5: LocalSTArrays promotes struct-pointer STArray to []*Struct without Value boxing or UnboxStructPtrSlice, and fails closed on mixed tags", () => {
  const leafSym = GoSym.generated("Probe")("Constructor_Probe_Leaf");
  const otherSym = GoSym.generated("Probe")("Constructor_Probe_Other");
  const unboxLeaf = (inner) =>
    new Go.GoCall(Go.rawGo("gopurs_runtime.UnboxStructPtrSlice[Constructor_Probe_Leaf]"), [inner]);

  const goodFn = mkFn(
    "BuildLeaves",
    [new Tuple("n", Go.TypeInt64.value)],
    new Go.TypeNativeArray(new Go.TypePointer(new Go.TypeNamed(leafSym))),
    [
      new Go.GoAssign("arr", rtCall("STArrayNew", [])),
      new Go.GoForRange("i := int64(0); i < n; i++", [
        new Go.GoAssign("leaf", new Go.GoConstructor("Leaf", leafSym, [], [new Go.GoVar("i")])),
        new Go.GoAssign("puVal", new Go.GoBoxStructPointer("3027946688", new Go.GoVar("leaf"))),
        ...pushPair("arr", "l", "STArrayPushFast", "STArrayPush", new Go.GoVar("puVal")),
      ]),
      new Go.GoReturn(unboxLeaf(rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr")]))),
    ],
  );

  const mixedTagFn = mkFn("MixedLeaves", [], new Go.TypeNativeArray(new Go.TypePointer(new Go.TypeNamed(leafSym))), [
    new Go.GoAssign("arr", rtCall("STArrayNew", [])),
    new Go.GoAssign(
      "p1",
      new Go.GoBoxStructPointer("3027946688", new Go.GoConstructor("Leaf", leafSym, [], [new Go.GoInt(1)])),
    ),
    ...pushPair("arr", "l1", "STArrayPushFast", "STArrayPush", new Go.GoVar("p1")),
    new Go.GoAssign(
      "p2",
      new Go.GoBoxStructPointer("9999999999", new Go.GoConstructor("Other", otherSym, [], [new Go.GoInt(2)])),
    ),
    ...pushPair("arr", "l2", "STArrayPushFast", "STArrayPush", new Go.GoVar("p2")),
    new Go.GoReturn(unboxLeaf(rtCall("STArrayUnsafeFreeze", [new Go.GoVar("arr")]))),
  ]);

  const out = LocalSTArrays.optimizeDecls([goodFn, mixedTagFn]).map(printGoDecl);
  const goodText = out[0];
  const mixedText = out[1];

  assert.match(
    goodText,
    /arr := \[\]\*Constructor_Probe_Leaf\{\}/,
    "uniform struct-ptr STArray should scalarize to []*Struct",
  );
  assert.match(goodText, /arr = append\(arr, leaf\)/, "push should append *Struct directly without GoBoxStructPointer");
  assert.doesNotMatch(
    goodText,
    /UnboxStructPtrSlice/,
    "terminal unsafeFreeze + UnboxStructPtrSlice should return slice directly",
  );
  assert.doesNotMatch(goodText, /puVal :=/, "dead box temp should be dropped");
  assert.match(mixedText, /arr := \[\]gopurs_runtime\.Value\{\}/, "mixed tags must stay []gopurs_runtime.Value");
  assert.match(mixedText, /UnboxStructPtrSlice/, "mixed tags must keep UnboxStructPtrSlice fallback");
});
