import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import * as Map from "../../../output/Data.Map/index.js";
import { Just, Nothing } from "../../../output/Data.Maybe/index.js";
import { empty as emptySet } from "../../../output/Data.Set/index.js";
import { Tuple } from "../../../output/Data.Tuple/index.js";
import * as Ref from "../../../output/Effect.Ref/index.js";
import * as Go from "../../../output/Gopurs.Ast.GoAst/index.js";
import { printGoExpr } from "../../../output/Gopurs.Ast.Printer/index.js";
import { StmtEmpty, flattenStmts } from "../../../output/Gopurs.Codegen.ExprContext/index.js";
import * as STArray from "../../../output/Gopurs.Intrinsics.ArrayOps.STArray/index.js";
import * as PrivateSTRegions from "../../../output/Gopurs.Opt.Linear.PrivateSTRegions/index.js";
import { runtimeGoCode } from "../../../output/Gopurs.Runtime.Source/index.js";
import { TcoExpr } from "../../../output/PureScript.Backend.Optimizer.Codegen.Tco/index.js";
import * as C from "../../../output/PureScript.Backend.Optimizer.CoreFn/index.js";
import * as S from "../../../output/PureScript.Backend.Optimizer.Syntax/index.js";
import { withReboxFields } from "../../harness/codegen-metadata.mjs";

const te = (syn) => new TcoExpr({}, syn);
const tloc = (name, lvl) => te(new S.Local(name ? new Just(name) : Nothing.value, lvl));
const tqvar = (m, n) => te(new S.Var(new C.Qualified(new Just(m), n)));

const mkCtx = (expectedGo) => ({
  metadata: withReboxFields({
    pointerAdtPaths: Map.empty,
    pointerAdtNodes: emptySet,
    pointerAdtLeaves: emptySet,
    enumAdts: emptySet,
    enumCtors: emptySet,
    elidedCtors: emptySet,
    ctorTypes: Map.empty,
    classDeclsFields: Map.empty,
    globalTypes: Map.empty,
    globalFunctions: Map.empty,
    ffiFunctions: Map.empty,
  }),
  codegenStateRef: Ref.new({
    declarations: [],
    globalId: 0,
    reboxPairs: emptySet,
    recordUnboxers: Map.empty,
    recordBoxers: Map.empty,
  })(),
  depth: 0,
  modNameStr: "Wave6DProbe",
  recVars: [],
  moduleFunctions: Map.empty,
  liftedLocals: Map.empty,
  inlineLoops: Map.empty,
  directEffects: Map.empty,
  bound: Map.empty,
  localExprTypes: Map.empty,
  tcoIdent: Nothing.value,
  loopCtx: [],
  options: { isTail: false, inEffectBlock: true },
  mbExpectedExprType: Nothing.value,
  mbExpectedGoType: expectedGo ? new Just(expectedGo) : Nothing.value,
});

test("Wave 6D-A: PrivateSTRegions types NewArray across Int, Number, String, Boolean, and Record with zero-copy terminal unsafeFreeze and defensive copy on post-freeze mutation", () => {
  const recGo = new Go.TypeRecord([new Tuple("k", Go.TypeString.value), new Tuple("v", Go.TypeInt64.value)]);
  const cases = [
    { label: "Int", elemGo: Go.TypeInt64.value, lit: te(new S.Lit(new C.LitInt(7))), goExpr: new Go.GoInt(7) },
    {
      label: "Number",
      elemGo: Go.TypeFloat64.value,
      lit: te(new S.Lit(new C.LitNumber(-0.0))),
      goExpr: Go.rawGo("float64(1.5)"),
    },
    {
      label: "String",
      elemGo: Go.TypeString.value,
      lit: te(new S.Lit(new C.LitString("hi"))),
      goExpr: new Go.GoString("hi"),
    },
    {
      label: "Boolean",
      elemGo: Go.TypeBool.value,
      lit: te(new S.Lit(new C.LitBoolean(true))),
      goExpr: Go.rawGo("true"),
    },
    { label: "Record", elemGo: recGo, lit: tloc("rec", 99), goExpr: Go.rawGo("rec_99") },
  ];

  for (const tc of cases) {
    const tr = (_c) => (nextId) => (_node) => ({
      stmts: StmtEmpty.value,
      expr: tc.goExpr,
      exprType: tc.elemGo,
      nextId,
    });
    const ctx = mkCtx(new Go.TypeNativeArray(tc.elemGo));

    // Terminal unsafeFreeze: new -> push -> unsafeFreeze
    const terminalAction = te(
      new S.EffectBind(
        new Just("arr"),
        1,
        tqvar("Data.Array.ST", "new"),
        te(
          new S.EffectBind(
            Nothing.value,
            2,
            te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "pushImpl"), [tc.lit, tloc("arr", 1)])),
            te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "unsafeFreezeImpl"), [tloc("arr", 1)])),
          ),
        ),
      ),
    );
    const resTerm = PrivateSTRegions.emit(tr)(ctx)(1)(tqvar("Control.Monad.ST.Internal", "run"))([terminalAction]);
    assert.ok(resTerm instanceof Just, `${tc.label}: terminal PrivateSTRegions should emit`);
    const codeTerm =
      flattenStmts(resTerm.value0.stmts).map(printGoExpr).join("\n") + "\nRET=" + printGoExpr(resTerm.value0.expr);
    assert.match(codeTerm, /EmptySlice\[/, `${tc.label}: should allocate typed EmptySlice`);
    assert.doesNotMatch(codeTerm, /CopySlice/, `${tc.label}: terminal unsafeFreeze must be zero-copy`);
    assert.doesNotMatch(codeTerm, /\[\]gopurs_runtime\.Value/, `${tc.label}: must not fall back to []Value`);

    // Post-freeze mutation: new -> push -> snap <- unsafeFreeze -> push -> pure snap (MUST CopySlice!)
    const mutAfterAction = te(
      new S.EffectBind(
        new Just("arr"),
        1,
        tqvar("Data.Array.ST", "new"),
        te(
          new S.EffectBind(
            Nothing.value,
            2,
            te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "pushImpl"), [tc.lit, tloc("arr", 1)])),
            te(
              new S.EffectBind(
                new Just("snap"),
                3,
                te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "unsafeFreezeImpl"), [tloc("arr", 1)])),
                te(
                  new S.EffectBind(
                    Nothing.value,
                    4,
                    te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "pushImpl"), [tc.lit, tloc("arr", 1)])),
                    te(new S.EffectPure(tloc("snap", 3))),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
    const resMut = PrivateSTRegions.emit(tr)(ctx)(1)(tqvar("Control.Monad.ST.Internal", "run"))([mutAfterAction]);
    assert.ok(resMut instanceof Just, `${tc.label}: post-freeze mutation PrivateSTRegions should emit`);
    const codeMut = flattenStmts(resMut.value0.stmts).map(printGoExpr).join("\n");
    assert.match(codeMut, /CopySlice\[/, `${tc.label}: mutation after freeze must emit defensive CopySlice`);
  }
});

test("Wave 6D-A: emitSTUnsafeThaw dispatches typed Go slices directly without boxing and runtime helpers pass go test -race", () => {
  const ctx = mkCtx(null);
  const trFor = (goTy) => (_c) => (nextId) => (_node) => ({
    stmts: StmtEmpty.value,
    expr: new Go.GoVar("xs"),
    exprType: new Go.TypeNativeArray(goTy),
    nextId,
  });

  const checks = [
    [Go.TypeInt64.value, "STArrayUnsafeThawInts"],
    [Go.TypeFloat64.value, "STArrayUnsafeThawFloats"],
    [Go.TypeBool.value, "STArrayUnsafeThawBools"],
    [Go.TypeString.value, "STArrayUnsafeThawStrings"],
    [new Go.TypeRecord([new Tuple("a", Go.TypeInt64.value)]), "STArrayUnsafeThawTyped"],
  ];
  for (const [elemTy, expectedFn] of checks) {
    const res = STArray.emitEffectST(trFor(elemTy))(ctx)(1)(tqvar("Data.Array.ST", "unsafeThawImpl"))([tloc("xs", 1)]);
    assert.ok(res instanceof Just, `${expectedFn}: unsafeThawImpl should lower`);
    const printed = printGoExpr(res.value0.expr);
    assert.match(printed, new RegExp(expectedFn), `expected ${expectedFn}, got ${printed}`);
  }

  // Live Go -race execution of STArrayUnsafeThaw* + UnboxIntArraySlice + EmptySlice/CopySlice/Zero
  const dir = mkdtempSync(join(tmpdir(), "gopurs-wave6da-"));
  try {
    writeFileSync(join(dir, "go.mod"), "module wave6da\n\ngo 1.24\n");
    writeFileSync(join(dir, "runtime.go"), runtimeGoCode);
    writeFileSync(
      join(dir, "wave6da_test.go"),
      `package gopurs_runtime

import (
	"math"
	"testing"
)

func TestWave6DAHelpers(t *testing.T) {
	// 1. STArrayUnsafeThawBools protects spare cap and stays bool-backed
	backing := make([]bool, 2, 8)
	backing[0], backing[1] = true, false
	backing[:3][2] = true
	stB := STArrayUnsafeThawBools(backing[:2])
	STArrayPushBool(stB, false)
	if !backing[:3][2] {
		t.Fatal("STArrayUnsafeThawBools overwrote spare capacity beyond slice len")
	}
	// 2. STArrayUnsafeThawFloats preserves NaN, -0.0, +/-Inf
	fs := []float64{math.Copysign(0, -1), math.NaN(), math.Inf(1), math.Inf(-1)}
	stF := STArrayUnsafeThawFloats(fs)
	fr := STArrayUnsafeFreeze(stF)
	outF := Float64Slice(fr)
	if !math.Signbit(outF[0]) || !math.IsNaN(outF[1]) || !math.IsInf(outF[2], 1) || !math.IsInf(outF[3], -1) {
		t.Fatalf("float edge cases not preserved: %v", outF)
	}
	// 3. STArrayUnsafeThawStrings and STArrayUnsafeThawInts
	stS := STArrayUnsafeThawStrings([]string{"a", "b"})
	if STArrayLength(stS) != 2 {
		t.Fatalf("unexpected string len %d", STArrayLength(stS))
	}
	stI := STArrayUnsafeThawInts([]int64{10, 20, 30})
	if STArrayLength(stI) != 3 {
		t.Fatalf("unexpected int len %d", STArrayLength(stI))
	}
	// 4. UnboxIntArraySlice across TypeByteArray, TypeInt32Array, TypeIntArray, TypeArray
	bSlice := UnboxIntArraySlice(1, 3, ByteArray([]byte{5, 6, 7, 8}))
	if len(bSlice) != 2 || bSlice[0] != 6 || bSlice[1] != 7 {
		t.Fatalf("byte slice mismatch: %v", bSlice)
	}
	i32Slice := UnboxIntArraySlice(1, 4, Int32Array([]int32{-1, 100, 200, 300}))
	if len(i32Slice) != 3 || i32Slice[0] != 100 || i32Slice[2] != 300 {
		t.Fatalf("int32 slice mismatch: %v", i32Slice)
	}
	i64Slice := UnboxIntArraySlice(0, 2, IntArrayRaw([]int64{9, 8, 7}))
	if len(i64Slice) != 2 || i64Slice[0] != 9 || i64Slice[1] != 8 {
		t.Fatalf("int64 slice mismatch: %v", i64Slice)
	}
	// 5. EmptySlice / CopySlice / Zero on struct type
	type rec struct { K string; V int64 }
	s := EmptySlice[rec]()
	s = append(s, rec{"x", 1})
	cp := CopySlice(s)
	s[0].V = 99
	if cp[0].V != 1 {
		t.Fatalf("CopySlice aliased source: %v", cp)
	}
	z := Zero[rec]()
	if z.K != "" || z.V != 0 {
		t.Fatalf("Zero mismatch: %v", z)
	}
	// 6. CopySliceExtra: pre-sized copy with zero aliasing, negative extra clamped, float edge cases preserved
	orig := []float64{math.Copysign(0, -1), math.NaN(), math.Inf(1), math.Inf(-1)}
	ext := CopySliceExtra(orig, 1)
	if len(ext) != 4 || cap(ext) < 5 {
		t.Fatalf("CopySliceExtra len/cap mismatch: len=%d cap=%d", len(ext), cap(ext))
	}
	ext = append(ext, 42.5)
	ext[0] = 999.0
	if !math.Signbit(orig[0]) || orig[0] != 0 || !math.IsNaN(orig[1]) {
		t.Fatalf("CopySliceExtra aliased source: %v", orig)
	}
	if !math.IsNaN(ext[1]) || !math.IsInf(ext[2], 1) || !math.IsInf(ext[3], -1) || ext[4] != 42.5 {
		t.Fatalf("CopySliceExtra lost float edge cases: %v", ext)
	}
	emptyExt := CopySliceExtra([]string{}, -5)
	if len(emptyExt) != 0 {
		t.Fatalf("CopySliceExtra negative extra failed: %v", emptyExt)
	}
	// 7. UnsafeThawSlice: shares backing storage for in-place writes, clamps cap so append does not overwrite spare slots
	base := make([]int64, 2, 6)
	base[0], base[1] = 10, 20
	base[:3][2] = 777
	thawed := UnsafeThawSlice(base[:2])
	if cap(thawed) != 2 {
		t.Fatalf("UnsafeThawSlice did not clamp cap: got %d", cap(thawed))
	}
	thawed[0] = 11
	if base[0] != 11 {
		t.Fatalf("UnsafeThawSlice should share backing storage for in-place poke")
	}
	thawed = append(thawed, 30)
	if base[:3][2] != 777 {
		t.Fatalf("UnsafeThawSlice append overwrote spare capacity beyond slice len: got %d", base[:3][2])
	}
	// 8. MakeSliceCap: negative/zero/positive capacity across float64 and struct types
	if got := MakeSliceCap[int64](-10); len(got) != 0 {
		t.Fatalf("MakeSliceCap(-10) len=%d", len(got))
	}
	if got := MakeSliceCap[string](0); len(got) != 0 {
		t.Fatalf("MakeSliceCap(0) len=%d", len(got))
	}
	mcF := MakeSliceCap[float64](4)
	if len(mcF) != 0 || cap(mcF) < 4 {
		t.Fatalf("MakeSliceCap(4) len=%d cap=%d", len(mcF), cap(mcF))
	}
	mcF = append(mcF, math.Copysign(0, -1), math.NaN(), math.Inf(1), math.Inf(-1))
	if !math.Signbit(mcF[0]) || !math.IsNaN(mcF[1]) || !math.IsInf(mcF[2], 1) || !math.IsInf(mcF[3], -1) {
		t.Fatalf("MakeSliceCap float edge cases lost: %v", mcF)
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

test("Wave 6F-3: PrivateSTRegions lowers thawImpl/unsafeThawImpl across Int, Number, String, Boolean, Record, and ADT", () => {
  const recGo = new Go.TypeRecord([new Tuple("k", Go.TypeString.value), new Tuple("v", Go.TypeInt64.value)]);
  const cases = [
    { label: "Int", elemGo: Go.TypeInt64.value, lit: te(new S.Lit(new C.LitInt(7))), goExpr: new Go.GoInt(7) },
    {
      label: "Number",
      elemGo: Go.TypeFloat64.value,
      lit: te(new S.Lit(new C.LitNumber(-0.0))),
      goExpr: Go.rawGo("float64(-0.0)"),
    },
    {
      label: "String",
      elemGo: Go.TypeString.value,
      lit: te(new S.Lit(new C.LitString("ok"))),
      goExpr: new Go.GoString("ok"),
    },
    {
      label: "Boolean",
      elemGo: Go.TypeBool.value,
      lit: te(new S.Lit(new C.LitBoolean(false))),
      goExpr: Go.rawGo("false"),
    },
    { label: "Record", elemGo: recGo, lit: tloc("rec", 99), goExpr: Go.rawGo("rec_99") },
    { label: "ADT", elemGo: Go.TypeValue.value, lit: tloc("adt", 98), goExpr: Go.rawGo("adt_98") },
  ];

  for (const tc of cases) {
    const tr = (_c) => (nextId) => (node) => {
      if (node.value1 instanceof S.Local && node.value1.value1 === 50) {
        return {
          stmts: StmtEmpty.value,
          expr: new Go.GoVar("src_50"),
          exprType: new Go.TypeNativeArray(tc.elemGo),
          nextId,
        };
      }
      if (node.value1 instanceof S.Lit && node.value1.value0 instanceof C.LitInt && node.value1.value0.value0 === 0) {
        return { stmts: StmtEmpty.value, expr: new Go.GoInt(0), exprType: Go.TypeInt64.value, nextId };
      }
      return { stmts: StmtEmpty.value, expr: tc.goExpr, exprType: tc.elemGo, nextId };
    };
    const ctx = mkCtx(new Go.TypeNativeArray(tc.elemGo));

    // 1. thaw + push + unsafeFreeze -> CopySliceExtra(src, 1) and zero-copy terminal freeze
    const thawSnoc = te(
      new S.EffectBind(
        new Just("arr"),
        1,
        te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "thawImpl"), [tloc("src", 50)])),
        te(
          new S.EffectBind(
            Nothing.value,
            2,
            te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "pushImpl"), [tc.lit, tloc("arr", 1)])),
            te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "unsafeFreezeImpl"), [tloc("arr", 1)])),
          ),
        ),
      ),
    );
    const resSnoc = PrivateSTRegions.emit(tr)(ctx)(1)(tqvar("Control.Monad.ST.Internal", "run"))([thawSnoc]);
    assert.ok(resSnoc instanceof Just, `${tc.label}: thaw+push should emit`);
    const codeSnoc = flattenStmts(resSnoc.value0.stmts).map(printGoExpr).join("\n");
    assert.match(codeSnoc, /CopySliceExtra\[/, `${tc.label}: thaw+push should emit CopySliceExtra`);
    assert.doesNotMatch(codeSnoc, /CopySlice\[/, `${tc.label}: terminal unsafeFreeze must not add extra CopySlice`);

    // 2. thaw + poke (no push) + unsafeFreeze -> CopySlice(src) (not CopySliceExtra)
    const thawPoke = te(
      new S.EffectBind(
        new Just("arr"),
        1,
        te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "thawImpl"), [tloc("src", 50)])),
        te(
          new S.EffectBind(
            Nothing.value,
            2,
            te(
              new S.UncurriedEffectApp(tqvar("Data.Array.ST", "pokeImpl"), [
                te(new S.Lit(new C.LitInt(0))),
                tc.lit,
                tloc("arr", 1),
              ]),
            ),
            te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "unsafeFreezeImpl"), [tloc("arr", 1)])),
          ),
        ),
      ),
    );
    const resPoke = PrivateSTRegions.emit(tr)(ctx)(1)(tqvar("Control.Monad.ST.Internal", "run"))([thawPoke]);
    assert.ok(resPoke instanceof Just, `${tc.label}: thaw+poke should emit`);
    const codePoke = flattenStmts(resPoke.value0.stmts).map(printGoExpr).join("\n");
    assert.match(codePoke, /CopySlice\[/, `${tc.label}: thaw+poke should emit CopySlice`);
    assert.doesNotMatch(
      codePoke,
      /CopySliceExtra\[/,
      `${tc.label}: thaw+poke without push should not allocate extra cap`,
    );

    // 3. unsafeThaw + poke + unsafeFreeze -> UnsafeThawSlice(src)
    const unsafeThawPoke = te(
      new S.EffectBind(
        new Just("arr"),
        1,
        te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "unsafeThawImpl"), [tloc("src", 50)])),
        te(
          new S.EffectBind(
            Nothing.value,
            2,
            te(
              new S.UncurriedEffectApp(tqvar("Data.Array.ST", "pokeImpl"), [
                te(new S.Lit(new C.LitInt(0))),
                tc.lit,
                tloc("arr", 1),
              ]),
            ),
            te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "unsafeFreezeImpl"), [tloc("arr", 1)])),
          ),
        ),
      ),
    );
    const resUnsafe = PrivateSTRegions.emit(tr)(ctx)(1)(tqvar("Control.Monad.ST.Internal", "run"))([unsafeThawPoke]);
    assert.ok(resUnsafe instanceof Just, `${tc.label}: unsafeThaw+poke should emit`);
    const codeUnsafe = flattenStmts(resUnsafe.value0.stmts).map(printGoExpr).join("\n");
    assert.match(codeUnsafe, /UnsafeThawSlice\[/, `${tc.label}: unsafeThaw should emit UnsafeThawSlice`);
  }
});

test("Wave 6F-5: PrivateSTRegions pre-sizes NewArray with MakeSliceCap for For and Array.length-bounded While loops across types", () => {
  const recGo = new Go.TypeRecord([new Tuple("k", Go.TypeString.value), new Tuple("v", Go.TypeInt64.value)]);
  const cases = [
    { label: "Int", elemGo: Go.TypeInt64.value, goExpr: new Go.GoInt(1) },
    { label: "Number", elemGo: Go.TypeFloat64.value, goExpr: Go.rawGo("float64(-0.0)") },
    { label: "String", elemGo: Go.TypeString.value, goExpr: new Go.GoString("s") },
    { label: "Boolean", elemGo: Go.TypeBool.value, goExpr: Go.rawGo("true") },
    { label: "Record", elemGo: recGo, goExpr: Go.rawGo("rec_99") },
    { label: "ADT", elemGo: Go.TypeValue.value, goExpr: Go.rawGo("adt_98") },
  ];

  for (const tc of cases) {
    const tr = (_c) => (nextId) => (node) => {
      if (node.value1 instanceof S.PrimOp && node.value1.value0 instanceof S.Op1) {
        const arg = node.value1.value0.value1;
        const nm = arg.value1 instanceof S.Local && arg.value1.value1 === 50 ? "a_50" : "b_51";
        return { stmts: StmtEmpty.value, expr: Go.rawGo(`int64(len(${nm}))`), exprType: Go.TypeInt64.value, nextId };
      }
      if (node.value1 instanceof S.Lit && node.value1.value0 instanceof C.LitInt) {
        return {
          stmts: StmtEmpty.value,
          expr: new Go.GoInt(node.value1.value0.value0),
          exprType: Go.TypeInt64.value,
          nextId,
        };
      }
      if (node.value1 instanceof S.PrimOp && node.value1.value0 instanceof S.Op2) {
        return { stmts: StmtEmpty.value, expr: Go.rawGo("true"), exprType: Go.TypeBool.value, nextId };
      }
      return { stmts: StmtEmpty.value, expr: tc.goExpr, exprType: tc.elemGo, nextId };
    };
    const ctx = mkCtx(new Go.TypeNativeArray(tc.elemGo));

    // While (i < len(a) || j < len(b)) { push x arr } -> MakeSliceCap[T](int64(len(a)) + int64(len(b)))
    const lenA = te(new S.PrimOp(new S.Op1(S.OpArrayLength.value, tloc("a", 50))));
    const lenB = te(new S.PrimOp(new S.Op1(S.OpArrayLength.value, tloc("b", 51))));
    const cond = te(
      new S.EffectBind(
        new Just("iv"),
        10,
        te(new S.PrimEffect(new S.EffectRefRead(tloc("iRef", 4)))),
        te(
          new S.EffectBind(
            new Just("jv"),
            11,
            te(new S.PrimEffect(new S.EffectRefRead(tloc("jRef", 5)))),
            te(
              new S.EffectPure(
                te(
                  new S.PrimOp(
                    new S.Op2(
                      S.OpBooleanOr.value,
                      te(new S.PrimOp(new S.Op2(new S.OpIntOrd(S.OpLt.value), tloc("iv", 10), tloc("nA", 2)))),
                      te(new S.PrimOp(new S.Op2(new S.OpIntOrd(S.OpLt.value), tloc("jv", 11), tloc("nB", 3)))),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
    const loopBody = te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "pushImpl"), [tloc("x", 99), tloc("arr", 1)]));
    const whileAction = te(
      new S.EffectBind(
        new Just("arr"),
        1,
        tqvar("Data.Array.ST", "new"),
        te(
          new S.Let(
            new Just("nA"),
            2,
            lenA,
            te(
              new S.Let(
                new Just("nB"),
                3,
                lenB,
                te(
                  new S.EffectBind(
                    new Just("iRef"),
                    4,
                    te(new S.PrimEffect(new S.EffectRefNew(te(new S.Lit(new C.LitInt(0)))))),
                    te(
                      new S.EffectBind(
                        new Just("jRef"),
                        5,
                        te(new S.PrimEffect(new S.EffectRefNew(te(new S.Lit(new C.LitInt(0)))))),
                        te(
                          new S.EffectBind(
                            Nothing.value,
                            6,
                            te(new S.App(tqvar("Control.Monad.ST.Internal", "while"), [cond, loopBody])),
                            te(new S.UncurriedEffectApp(tqvar("Data.Array.ST", "unsafeFreezeImpl"), [tloc("arr", 1)])),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
    const res = PrivateSTRegions.emit(tr)(ctx)(1)(tqvar("Control.Monad.ST.Internal", "run"))([whileAction]);
    assert.ok(res instanceof Just, `${tc.label}: bounded while NewArray should emit`);
    const code = flattenStmts(res.value0.stmts).map(printGoExpr).join("\n");
    assert.match(code, /MakeSliceCap\[/, `${tc.label}: bounded while should emit MakeSliceCap`);
    assert.match(
      code,
      /\(int64\(len\(a_50\)\)\) \+ \(int64\(len\(b_51\)\)\)/,
      `${tc.label}: cap should sum both array lengths`,
    );
  }
});
