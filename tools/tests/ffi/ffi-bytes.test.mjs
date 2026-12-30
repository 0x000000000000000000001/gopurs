import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import * as Map from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { ordString } from "../../../output/Data.Ord/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { boxGoExpr, unboxGoExpr } from "../../../output/Gopurs.Ast.GoConversions/index.js";
import { exprTypeToGoType, isBytesExprType } from "../../../output/Gopurs.Ast.GoTypes/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import {
  ffiFunctionInfos,
  ffiProblems,
  ffiValueWorkers,
  generateFfiBridge,
} from "../../../output/Gopurs.FfiBridge/index.js";
import { prepareFfi } from "../../../output/Gopurs.FfiBridge.FfiSupport/index.js";
import { key as effectWorkerKey } from "../../../output/Gopurs.FfiBridge.ImmediateEffects/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import { canonicalRuntimeSource } from "../../lib/runtime-source.mjs";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const int = C.Int.value;
const str = C.String.value;
const unit = C.Unit.value;
const fn = (args, result) => new C.Func(args, result);
const effect = (result) => new C.ADT("Effect.Effect", ["Effect", "Effect"], [result]);
const aff = (result) =>
  new C.ADT("Effect.Aff.Compat.EffectFnAff", ["Effect", "Aff", "Compat", "EffectFnAff"], [result]);
const arrayBuffer = new C.ADT(
  "Data.ArrayBuffer.Types.ArrayBuffer",
  ["Data", "ArrayBuffer", "Types", "ArrayBuffer"],
  [],
);
const uint8Tag = new C.ADT("Data.ArrayBuffer.Types.Uint8", ["Data", "ArrayBuffer", "Types", "Uint8"], []);
const int32Tag = new C.ADT("Data.ArrayBuffer.Types.Int32", ["Data", "ArrayBuffer", "Types", "Int32"], []);
const uint8Array = new C.ADT(
  "Data.ArrayBuffer.Types.ArrayView",
  ["Data", "ArrayBuffer", "Types", "ArrayView"],
  [uint8Tag],
);
const uint8ArrayApp = new C.TypeApp(
  new C.ADT("Data.ArrayBuffer.Types.ArrayView", ["Data", "ArrayBuffer", "Types", "ArrayView"], []),
  [uint8Tag],
);
const int32Array = new C.ADT(
  "Data.ArrayBuffer.Types.ArrayView",
  ["Data", "ArrayBuffer", "Types", "ArrayView"],
  [int32Tag],
);
const handle = new C.ADT("BytesFixture.Handle", ["BytesFixture", "Handle"], []);
const packetRec = (payloadTy) =>
  new C.Record(new C.Row([new Tuple("tag", str), new Tuple("payload", payloadTy)], Nothing.value));

test("GoTypes and GoConversions map ArrayBuffer and Uint8Array canonically to []byte", () => {
  const toGo = exprTypeToGoType(emptySet)(Map.empty)(emptySet)(emptySet)("Mod");
  assert.equal(isBytesExprType(arrayBuffer), true);
  assert.equal(isBytesExprType(uint8Array), true);
  assert.equal(isBytesExprType(uint8ArrayApp), true);
  assert.equal(isBytesExprType(int32Array), false);

  assert.equal(toGo(arrayBuffer), Go.TypeBytes.value);
  assert.equal(toGo(uint8Array), Go.TypeBytes.value);
  assert.equal(toGo(uint8ArrayApp), Go.TypeBytes.value);
  assert.equal(toGo(int32Array), Go.TypeValue.value);
  assert.equal(Go.goTypeToStr(Go.TypeBytes.value), "[]byte");

  const stateRef = { value: { declarations: [], globalId: 0, reboxPairs: emptySet } };
  assert.equal(
    printGoExpr(boxGoExpr(stateRef)("Mod")(new Go.GoVar("buf"))(Go.TypeBytes.value)),
    "gopurs_runtime.Bytes(buf)",
  );
  assert.equal(
    printGoExpr(unboxGoExpr(stateRef)("Mod")(new Go.GoVar("v"))(Go.TypeValue.value)(Go.TypeBytes.value)),
    "gopurs_runtime.BytesValue(v)",
  );
});

test("FfiBridge supports idiomatic []byte across pure, Effect, EffectFnAff, callbacks, pointers, and structs", (t) => {
  const owner = "BytesBridge";
  const goSource = `package bytesbridge

import (
	"bytes"
	"context"
	"errors"
)

type Packet struct {
	Tag     string
	Payload []byte
}

func XorBytes(mask int64, data []byte) []byte {
	out := make([]byte, len(data))
	m := byte(mask)
	for i, b := range data {
		out[i] = b ^ m
	}
	return out
}

func XorView(mask int64, data []byte) []byte {
	return XorBytes(mask, data)
}

func ConcatBytes(parts [][]byte) []byte {
	total := 0
	for _, p := range parts {
		total += len(p)
	}
	out := make([]byte, 0, total)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func Transform(f func([]byte) []byte, data []byte) []byte {
	return f(data)
}

func ReadHandle(h *bytes.Buffer) []byte {
	return h.Bytes()
}

func XorEffect(mask int64, data []byte) []byte {
	return XorBytes(mask, data)
}

func EmptyEffect() []byte {
	return []byte{}
}

func XorAff(ctx context.Context, mask int64, data []byte) ([]byte, error) {
	if ctx == nil {
		return nil, errors.New("nil context")
	}
	if mask < 0 {
		return nil, errors.New("negative mask")
	}
	return XorBytes(mask, data), nil
}

func EchoPacket(p Packet) Packet {
	return Packet{Tag: p.Tag + "!", Payload: XorBytes(0x55, p.Payload)}
}
`;

  const foreigns = [
    ["xorBytes", fn([int, arrayBuffer], arrayBuffer)],
    ["xorView", fn([int, uint8Array], uint8Array)],
    ["concatBytes", fn([new C.Array(arrayBuffer)], arrayBuffer)],
    ["transform", fn([fn([arrayBuffer], arrayBuffer), arrayBuffer], arrayBuffer)],
    ["readHandle", fn([handle], uint8Array)],
    ["xorEffect", fn([int, uint8Array], effect(uint8Array))],
    ["emptyEffect", effect(arrayBuffer)],
    ["xorAff", fn([int, arrayBuffer], aff(uint8Array))],
    ["echoPacket", fn([packetRec(arrayBuffer)], effect(packetRec(uint8Array)))],
  ].map(([name, type]) => new Tuple(name, new Just(type)));

  const parsed = prepareFfi({ moduleName: owner, path: `${owner}.go` })(`${owner}_`)(goSource)();
  assert.deepEqual(ffiProblems(owner)(parsed.decls)(foreigns), []);

  const infos = ffiFunctionInfos(owner)(foreigns)(parsed.decls);
  const wrappers = generateFfiBridge(owner)([])(parsed.decls)(foreigns);
  const workers = ffiValueWorkers(owner)([])(foreigns)(parsed.decls);
  const lookup = (name) => Map.lookup(ordString)(name)(infos);

  // Pure direct functions publish unboxed []byte signatures without a worker wrapper.
  for (const [name, expectedGo] of [
    ["xorBytes", `${owner}_XorBytes`],
    ["xorView", `${owner}_XorView`],
  ]) {
    const info = lookup(name);
    assert.ok(info instanceof Just, name);
    assert.equal(info.value0.reference.value0.name, expectedGo);
    assert.deepEqual(info.value0.fArgs, [Go.TypeInt64.value, Go.TypeBytes.value]);
    assert.equal(info.value0.fRet, Go.TypeBytes.value);
  }

  // Nested Array ArrayBuffer -> [][]byte publishes directly.
  const concatInfo = lookup("concatBytes");
  assert.ok(concatInfo instanceof Just);
  assert.equal(concatInfo.value0.reference.value0.name, `${owner}_ConcatBytes`);
  assert.deepEqual(concatInfo.value0.fArgs, [new Go.TypeNativeArray(Go.TypeBytes.value)]);
  assert.equal(concatInfo.value0.fRet, Go.TypeBytes.value);

  // Callback worker takes []byte directly and boxes return via gopurs_runtime.Bytes.
  const transformInfo = lookup("transform");
  assert.ok(transformInfo instanceof Just);
  assert.equal(transformInfo.value0.reference.value0.name, `${owner}_Transform_nativeWorker`);
  assert.deepEqual(transformInfo.value0.fArgs, [Go.TypeValue.value, Go.TypeBytes.value]);
  assert.equal(transformInfo.value0.fRet, Go.TypeValue.value);
  assert.match(
    workers,
    /func BytesBridge_Transform_nativeWorker\(arg0 gopurs_runtime\.Value, arg1 \[\]byte\) gopurs_runtime\.Value/,
  );
  assert.match(workers, /return gopurs_runtime\.Bytes\(go_res\)/);

  // Pointer handle worker returns []byte directly without boxing.
  const handleInfo = lookup("readHandle");
  assert.ok(handleInfo instanceof Just);
  assert.equal(handleInfo.value0.reference.value0.name, `${owner}_ReadHandle_nativeWorker`);
  assert.deepEqual(handleInfo.value0.fArgs, [Go.TypeValue.value]);
  assert.equal(handleInfo.value0.fRet, Go.TypeBytes.value);
  assert.match(workers, /func BytesBridge_ReadHandle_nativeWorker\(arg0 gopurs_runtime\.Value\) \[\]byte/);

  // Immediate Effect worker takes and returns []byte directly.
  const effectInfo = lookup(effectWorkerKey("xorEffect"));
  assert.ok(effectInfo instanceof Just);
  assert.deepEqual(effectInfo.value0.fArgs, [Go.TypeInt64.value, Go.TypeBytes.value]);
  assert.equal(effectInfo.value0.fRet, Go.TypeBytes.value);
  assert.match(workers, /func BytesBridge_XorEffect_runEffectWorker\(arg0 int64, arg1 \[\]byte\) \[\]byte/);

  // Reject mismatched Go types for ArrayBuffer/Uint8Array parameters and struct fields.
  const badParsed = prepareFfi({ moduleName: "BadBytes", path: "BadBytes.go" })("BadBytes_")(`
package badbytes
type BadPacket struct { Payload string }
func BadScalar(s string) []byte { return []byte(s) }
func BadStruct(p BadPacket) {}
`)();
  const badProblems = ffiProblems("BadBytes")(badParsed.decls)([
    new Tuple("badScalar", new Just(fn([arrayBuffer], effect(arrayBuffer)))),
    new Tuple(
      "badStruct",
      new Just(fn([new C.Record(new C.Row([new Tuple("payload", arrayBuffer)], Nothing.value))], effect(unit))),
    ),
  ]);
  assert.equal(badProblems.length, 2);
  assert.match(badProblems[0], /\[\]byte/);
  assert.match(badProblems[1], /\[\]byte/);

  // Compile and execute all generated wrappers and workers under `go test -race`.
  const directory = mkdtempSync(join(tmpdir(), "gopurs-ffi-bytes-"));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  mkdirSync(join(directory, "gopurs_runtime"));
  writeFileSync(join(directory, "gopurs_runtime/runtime.go"), canonicalRuntimeSource());
  writeFileSync(join(directory, "go.mod"), "module gopurs/output\n\ngo 1.27.0\n");
  writeFileSync(
    join(directory, "bridge.go"),
    'package main\nimport "gopurs/output/gopurs_runtime"\n' + parsed.content + "\n" + wrappers + "\n" + workers,
  );
  writeFileSync(
    join(directory, "bridge_test.go"),
    `package main

import (
	"bytes"
	"testing"
	"time"
	rt "gopurs/output/gopurs_runtime"
)

func runAff(t *testing.T, action rt.Value) (rt.Value, error) {
	t.Helper()
	type res struct {
		v   rt.Value
		err error
	}
	ch := make(chan res, 1)
	rt.Apply2(
		action,
		rt.Func(func(err rt.Value) rt.Value { ch <- res{err: rt.Unbox[error](err)}; return rt.Value{} }),
		rt.Func(func(val rt.Value) rt.Value { ch <- res{v: val}; return rt.Value{} }),
	)
	select {
	case r := <-ch:
		return r.v, r.err
	case <-time.After(time.Second):
		t.Fatal("aff timeout")
		return rt.Value{}, nil
	}
}

func TestBytesBridgeEndToEnd(t *testing.T) {
	samples := [][]byte{
		{},
		nil,
		{0x00},
		{0x00, 0x01, 0x00, 0xff, 0x00, 0x55},
	}
	for _, sample := range samples {
		want := BytesBridge_XorBytes(0x55, sample)

		// Boxed wrapper path (ArrayBuffer and Uint8Array)
		for _, fnVal := range []rt.Value{_Gopurs_BytesBridge_XorBytes, _Gopurs_BytesBridge_XorView} {
			gotVal := rt.Apply2(fnVal, rt.Int(0x55), rt.Bytes(sample))
			if gotVal.Type != rt.TypeBytes {
				t.Fatalf("expected TypeBytes, got %d", gotVal.Type)
			}
			if !bytes.Equal(rt.BytesValue(gotVal), want) {
				t.Fatalf("wrapper xor(%x) = %x, want %x", sample, rt.BytesValue(gotVal), want)
			}
		}

		// Callback worker path
		cb := rt.Func(func(v rt.Value) rt.Value {
			return rt.Apply2(_Gopurs_BytesBridge_XorBytes, rt.Int(0x55), v)
		})
		cbRes := BytesBridge_Transform_nativeWorker(cb, sample)
		if cbRes.Type != rt.TypeBytes || !bytes.Equal(rt.BytesValue(cbRes), want) {
			t.Fatalf("transform(%x) = %x, want %x", sample, rt.BytesValue(cbRes), want)
		}

		// Pointer handle worker path (direct []byte return)
		h := bytes.NewBuffer(sample)
		if gotH := BytesBridge_ReadHandle_nativeWorker(rt.Box(h)); !bytes.Equal(gotH, sample) {
			t.Fatalf("readHandle(%x) = %x", sample, gotH)
		}

		// Immediate Effect worker path (direct []byte return)
		if gotEff := BytesBridge_XorEffect_runEffectWorker(0x55, sample); !bytes.Equal(gotEff, want) {
			t.Fatalf("xorEffect(%x) = %x, want %x", sample, gotEff, want)
		}

		// EffectFnAff ([]byte, error) success path
		affVal, err := runAff(t, rt.Apply2(_Gopurs_BytesBridge_XorAff, rt.Int(0x55), rt.Bytes(sample)))
		if err != nil || affVal.Type != rt.TypeBytes || !bytes.Equal(rt.BytesValue(affVal), want) {
			t.Fatalf("xorAff(%x) = (%+v, %v), want %x", sample, affVal, err, want)
		}

		// Struct field with []byte
		rec := rt.RecordDict2("payload", "tag", rt.Bytes(sample), rt.Str("pkt"))
		pktAction := rt.Apply(_Gopurs_BytesBridge_EchoPacket, rec)
		pktRes := rt.Apply(pktAction, rt.Value{})
		gotTag := rt.RecordGet(pktRes, "tag").StrVal()
		gotPayload := rt.RecordGet(pktRes, "payload")
		if gotTag != "pkt!" || gotPayload.Type != rt.TypeBytes || !bytes.Equal(rt.BytesValue(gotPayload), want) {
			t.Fatalf("echoPacket(%x) = (%q, %+v), want %x", sample, gotTag, gotPayload, want)
		}
	}

	// EffectFnAff error propagation
	if _, err := runAff(t, rt.Apply2(_Gopurs_BytesBridge_XorAff, rt.Int(-1), rt.Bytes([]byte{1}))); err == nil {
		t.Fatal("expected error from negative mask")
	}

	// Empty 0-arg Effect
	emptyRes := rt.Apply(_Gopurs_BytesBridge_EmptyEffect, rt.Value{})
	if emptyRes.Type != rt.TypeBytes || len(rt.BytesValue(emptyRes)) != 0 {
		t.Fatalf("emptyEffect = %+v", emptyRes)
	}

	// ConcatBytes [][]byte
	concatVal := rt.Apply(_Gopurs_BytesBridge_ConcatBytes, rt.Array([]rt.Value{
		rt.Bytes([]byte{0x00, 0x01}),
		rt.Bytes([]byte{}),
		rt.Bytes([]byte{0x00, 0xff}),
	}))
	if !bytes.Equal(rt.BytesValue(concatVal), []byte{0x00, 0x01, 0x00, 0xff}) {
		t.Fatalf("concatBytes = %x", rt.BytesValue(concatVal))
	}
}
`,
  );

  const goTest = spawnSync("go", ["test", "-race", "-count=1", "-v", "./..."], {
    cwd: directory,
    encoding: "utf8",
    timeout: 60_000,
    env: { ...process.env, GOWORK: "off" },
  });
  assert.ifError(goTest.error);
  assert.equal(goTest.status, 0, goTest.stdout + goTest.stderr);
  assert.match(goTest.stdout, /--- PASS: TestBytesBridgeEndToEnd/);
});

test("PureScript codegen compiles ArrayBuffer and Uint8Array directly to []byte with idiomatic XorBytes FFI", (t) => {
  const workspace = mkdtempSync(join(tmpdir(), "gopurs-bytes-e2e-"));
  t.after(() => rmSync(workspace, { recursive: true, force: true }));
  mkdirSync(join(workspace, "src/Data/ArrayBuffer"), { recursive: true });
  mkdirSync(join(workspace, "src/Effect"), { recursive: true });

  writeFileSync(
    join(workspace, "src/Data/ArrayBuffer/Types.purs"),
    `module Data.ArrayBuffer.Types
  ( ArrayBuffer
  , ArrayView
  , Uint8
  , Uint8Array
  ) where

foreign import data ArrayBuffer :: Type
foreign import data ArrayView :: Type -> Type
foreign import data Uint8 :: Type
type Uint8Array = ArrayView Uint8
`,
  );

  writeFileSync(
    join(workspace, "src/Effect.purs"),
    `module Effect (Effect, bindEffect, pureEffect) where

foreign import data Effect :: Type -> Type
foreign import pureEffect :: forall a. a -> Effect a
foreign import bindEffect :: forall a b. Effect a -> (a -> Effect b) -> Effect b
`,
  );
  writeFileSync(
    join(workspace, "src/Effect.go"),
    `package effect

func PureEffect[A any](x A) func() A {
	return func() A { return x }
}

func BindEffect[A any, B any](ma func() A, f func(A) func() B) func() B {
	return func() B { return f(ma())() }
}
`,
  );

  writeFileSync(
    join(workspace, "src/BytesFfi.purs"),
    `module BytesFfi
  ( makeBuffer
  , makeUint8
  , xorBuffer
  , xorUint8
  , xorUint8Effect
  , transformBuffer
  , echoPacket
  , hexBuffer
  , hexUint8
  , logLine
  ) where

import Data.ArrayBuffer.Types (ArrayBuffer, Uint8Array)
import Effect (Effect)

foreign import makeBuffer :: Array Int -> ArrayBuffer
foreign import makeUint8 :: Array Int -> Uint8Array
foreign import xorBuffer :: Int -> ArrayBuffer -> ArrayBuffer
foreign import xorUint8 :: Int -> Uint8Array -> Uint8Array
foreign import xorUint8Effect :: Int -> Uint8Array -> Effect Uint8Array
foreign import transformBuffer :: (ArrayBuffer -> ArrayBuffer) -> ArrayBuffer -> ArrayBuffer
foreign import echoPacket :: { tag :: String, data :: ArrayBuffer } -> Effect { tag :: String, data :: Uint8Array }
foreign import hexBuffer :: ArrayBuffer -> String
foreign import hexUint8 :: Uint8Array -> String
foreign import logLine :: String -> Effect Unit
`,
  );

  // Idiomatic Go FFI with zero gopurs_runtime import.
  writeFileSync(
    join(workspace, "src/BytesFfi.go"),
    `package bytesffi

import (
	"encoding/hex"
	"fmt"
)

type Packet struct {
	Tag  string
	Data []byte
}

func MakeBuffer(xs []int64) []byte {
	out := make([]byte, len(xs))
	for i, x := range xs {
		out[i] = byte(x)
	}
	return out
}

func MakeUint8(xs []int64) []byte {
	return MakeBuffer(xs)
}

func XorBuffer(mask int64, data []byte) []byte {
	out := make([]byte, len(data))
	m := byte(mask)
	for i, b := range data {
		out[i] = b ^ m
	}
	return out
}

func XorUint8(mask int64, data []byte) []byte {
	return XorBuffer(mask, data)
}

func XorUint8Effect(mask int64, data []byte) []byte {
	return XorBuffer(mask, data)
}

func TransformBuffer(f func([]byte) []byte, data []byte) []byte {
	return f(data)
}

func EchoPacket(p Packet) Packet {
	return Packet{Tag: p.Tag + ":ok", Data: XorBuffer(0x0f, p.Data)}
}

func HexBuffer(data []byte) string {
	return hex.EncodeToString(data)
}

func HexUint8(data []byte) string {
	return hex.EncodeToString(data)
}

func LogLine(s string) {
	fmt.Println(s)
}
`,
  );

  writeFileSync(
    join(workspace, "src/Main.purs"),
    `-- @inline Main.roundTripBuffer never
-- @inline Main.roundTripUint8 never
module Main (main, polyId, roundTripBuffer, roundTripUint8) where

import Data.ArrayBuffer.Types (ArrayBuffer, Uint8Array)
import Effect (Effect, bindEffect, pureEffect)
import BytesFfi (echoPacket, hexBuffer, hexUint8, logLine, makeBuffer, makeUint8, transformBuffer, xorBuffer, xorUint8, xorUint8Effect)

data Box a = Box a

unbox :: forall a. Box a -> a
unbox (Box x) = x

polyId :: forall a. a -> a
polyId x = x

roundTripBuffer :: Int -> ArrayBuffer -> ArrayBuffer
roundTripBuffer mask buf = xorBuffer mask (polyId (unbox (Box buf)))

roundTripUint8 :: Int -> Uint8Array -> Uint8Array
roundTripUint8 mask view = xorUint8 mask (polyId (unbox (Box view)))

main :: Effect Unit
main =
  let
    emptyBuf = makeBuffer []
    nullBuf = makeBuffer [0, 1, 0, 255, 0]
    emptyView = makeUint8 []
    nullView = makeUint8 [0, 85, 0, 170, 0]
    abOut = roundTripBuffer 85 nullBuf
    abEmpty = roundTripBuffer 85 emptyBuf
    u8Out = roundTripUint8 85 nullView
    u8Empty = roundTripUint8 85 emptyView
    cbOut = transformBuffer (\\b -> xorBuffer 255 b) nullBuf
  in
    bindEffect (logLine (hexBuffer abEmpty)) \\_ ->
    bindEffect (logLine (hexBuffer abOut)) \\_ ->
    bindEffect (logLine (hexUint8 u8Empty)) \\_ ->
    bindEffect (logLine (hexUint8 u8Out)) \\_ ->
    bindEffect (logLine (hexBuffer cbOut)) \\_ ->
    bindEffect (xorUint8Effect 15 nullView) \\effOut ->
    bindEffect (logLine (hexUint8 effOut)) \\_ ->
    bindEffect (echoPacket { tag: "bin", data: nullBuf }) \\pkt ->
    bindEffect (logLine pkt.tag) \\_ ->
    logLine (hexUint8 pkt.data)
`,
  );

  const env = {
    ...process.env,
    GOWORK: "off",
    GOPURS_JS: "1",
    GOPURS_DAEMON: "0",
    GOPURS_RESIDENT: "0",
  };
  const outBin = join(workspace, "app");
  const compile = spawnSync(
    process.execPath,
    [join(root, "bin/gopurs.js"), "--main", "Main", "--sources", "src/**/*.purs", "-o", outBin],
    {
      cwd: workspace,
      env,
      encoding: "utf8",
      timeout: 120_000,
    },
  );
  assert.ifError(compile.error);
  assert.equal(compile.status, 0, compile.stdout + compile.stderr);

  // Inspect generated Go code: verify direct []byte signatures and zero wrapper pointer structs.
  const goFiles = [];
  const walk = (dir) => {
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const full = join(dir, entry.name);
      if (entry.isDirectory()) walk(full);
      else if (entry.name.endsWith(".go") && !full.includes("gopurs_runtime")) goFiles.push(full);
    }
  };
  walk(join(workspace, "output"));
  const generatedGo = goFiles.map((f) => readFileSync(f, "utf8")).join("\n");
  assert.match(generatedGo, /Call_Main_roundTripBuffer\([^)]*\[\]byte\) \[\]byte/);
  assert.match(generatedGo, /Call_Main_roundTripUint8\([^)]*\[\]byte\) \[\]byte/);
  assert.match(generatedGo, /BytesFfi_XorBuffer\(/);
  assert.match(generatedGo, /BytesFfi_XorUint8\(/);
  assert.doesNotMatch(generatedGo, /\*Bytes/);

  // Execute the compiled Go binary and check every edge case (empty, \x00, polymorphic/boxed, Effect, callback, struct).
  const run = spawnSync(outBin, [], { cwd: workspace, encoding: "utf8", timeout: 30_000 });
  assert.ifError(run.error);
  assert.equal(run.status, 0, run.stdout + run.stderr);
  assert.equal(
    run.stdout,
    [
      "", // empty ArrayBuffer xor 0x55
      "555455aa55", // [0,1,0,255,0] xor 0x55
      "", // empty Uint8Array xor 0x55
      "550055ff55", // [0,85,0,170,0] xor 0x55
      "fffeff00ff", // callback [0,1,0,255,0] xor 0xff
      "0f5a0fa50f", // Effect [0,85,0,170,0] xor 0x0f
      "bin:ok", // struct Tag
      "0f0e0ff00f", // struct Data [0,1,0,255,0] xor 0x0f
      "",
    ].join("\n"),
  );
});
