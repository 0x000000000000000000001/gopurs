package gopurs_runtime

import (
	"math"
	"testing"
)

func TestMakeAndCloneSlices(t *testing.T) {
	if s := MakeSliceInt32(0, 7); len(s) != 0 {
		t.Fatalf("expected empty slice for count=0, got %v", s)
	}
	if s := MakeSliceInt32(-5, 7); len(s) != 0 {
		t.Fatalf("expected empty slice for count=-5, got %v", s)
	}
	s32 := MakeSliceInt32(5, -1)
	if len(s32) != 5 || s32[0] != -1 || s32[4] != -1 {
		t.Fatalf("unexpected MakeSliceInt32: %v", s32)
	}
	big := int64(1) << 40
	s64 := MakeSliceInt64(4, big)
	if len(s64) != 4 || s64[0] != big || s64[3] != big {
		t.Fatalf("unexpected MakeSliceInt64: %v", s64)
	}
	negZero := math.Copysign(0, -1)
	sf := MakeSliceFloat64(3, negZero)
	if len(sf) != 3 || !math.Signbit(sf[0]) || !math.Signbit(sf[2]) {
		t.Fatalf("expected -0.0 preservation, got %v", sf)
	}
	sb := MakeSliceBool(5, true)
	if len(sb) != 5 || !sb[0] || !sb[4] {
		t.Fatalf("unexpected MakeSliceBool(true): %v", sb)
	}
	if sb0 := MakeSliceBool(3, false); len(sb0) != 3 || sb0[0] || sb0[2] {
		t.Fatalf("unexpected MakeSliceBool(false): %v", sb0)
	}

	orig := []int64{10, 20, 30}
	cp := CloneSliceInt64(orig)
	cp[1] = 99
	if orig[1] != 20 {
		t.Fatalf("CloneSliceInt64 aliased source slice")
	}
	if cpEmpty := CloneSliceInt64(nil); len(cpEmpty) != 0 {
		t.Fatalf("expected nil/empty for empty clone")
	}

	rAsc := MakeRangeSliceInt32(2, 5)
	if len(rAsc) != 4 || rAsc[0] != 2 || rAsc[3] != 5 {
		t.Fatalf("unexpected MakeRangeSliceInt32 asc: %v", rAsc)
	}
	rDesc := MakeRangeSliceInt64(5, 2)
	if len(rDesc) != 4 || rDesc[0] != 5 || rDesc[3] != 2 {
		t.Fatalf("unexpected MakeRangeSliceInt64 desc: %v", rDesc)
	}
}

func TestSTArrayPartialPeekAndStrings(t *testing.T) {
	// String thaw, replicate, push, aliasing, peek, poke, and OOB fallback.
	orig := []string{"a", "b", "c"}
	stStr := STArrayThawStrings(orig)
	if s := STArrayStrs(stStr); len(s) != 3 || s[1] != "b" {
		t.Fatalf("unexpected STArrayStrs: %v", s)
	}
	if !STArrayPokeStringSlow(stStr, 1, "B") {
		t.Fatal("STArrayPokeStringSlow failed")
	}
	if orig[1] != "b" {
		t.Fatal("STArrayThawStrings aliased source slice")
	}
	if got := STArrayPartialPeekStringSlow(stStr, 1); got != "B" {
		t.Fatalf("STArrayPartialPeekStringSlow got %q, want %q", got, "B")
	}
	if got := STArrayPartialPeekStringSlow(stStr, 99); got != "" {
		t.Fatalf("STArrayPartialPeekStringSlow OOB got %q, want empty", got)
	}
	if n := STArrayPushString(stStr, "d"); n != 4 {
		t.Fatalf("STArrayPushString len=%d, want 4", n)
	}
	repStr := STArrayReplicateString(5, "hi")
	if s := STArrayStrs(repStr); len(s) != 5 || s[0] != "hi" || s[4] != "hi" {
		t.Fatalf("unexpected STArrayReplicateString: %v", s)
	}

	// Int32 promotion on wide int64 poke + partial peek.
	stInt := STArrayReplicateInt(stArrayInt32MinLen, 7)
	wide := int64(1) << 40
	if !STArrayPokeIntSlow(stInt, 3, wide) {
		t.Fatal("STArrayPokeIntSlow wide failed")
	}
	if got := STArrayPartialPeekIntSlow(stInt, 3); got != wide {
		t.Fatalf("STArrayPartialPeekIntSlow wide got %d, want %d", got, wide)
	}
	if got := STArrayPartialPeekIntSlow(stInt, -1); got != 0 {
		t.Fatalf("STArrayPartialPeekIntSlow OOB got %d, want 0", got)
	}

	// Float IEEE-754 NaN / -0.0 / +/-Inf preservation.
	negZero := math.Copysign(0, -1)
	stF := STArrayThawFloats([]float64{math.NaN(), negZero, math.Inf(1), math.Inf(-1)})
	if !math.IsNaN(STArrayPartialPeekFloatSlow(stF, 0)) {
		t.Fatal("expected NaN")
	}
	if f1 := STArrayPartialPeekFloatSlow(stF, 1); f1 != 0 || !math.Signbit(f1) {
		t.Fatalf("expected -0.0, got %v", f1)
	}
	if !math.IsInf(STArrayPartialPeekFloatSlow(stF, 2), 1) || !math.IsInf(STArrayPartialPeekFloatSlow(stF, 3), -1) {
		t.Fatal("expected +/-Inf")
	}

	// Bool & Value fallback.
	stB := STArrayThawBools([]bool{true, false})
	if !STArrayPartialPeekBoolSlow(stB, 0) || STArrayPartialPeekBoolSlow(stB, 1) || STArrayPartialPeekBoolSlow(stB, 9) {
		t.Fatal("unexpected STArrayPartialPeekBoolSlow result")
	}
	stV := STArrayThaw(Array([]Value{Int(10), Str("ok")}))
	if v := STArrayPartialPeekValueSlow(stV, 1); StrValue(v) != "ok" {
		t.Fatalf("unexpected STArrayPartialPeekValueSlow: %v", v)
	}
}

func TestSTArrayPushAllIntArrayStaysUnboxed(t *testing.T) {
	// Empty IntArray into empty STArray leaves STArray empty without boxing.
	emptyST := STArrayNew()
	if n := STArrayPushAll(IntArray(nil), emptyST); n != 0 {
		t.Fatalf("STArrayPushAll(nil, empty) = %d, want 0", n)
	}
	if asSTArray(emptyST).Kind != stArrayEmpty {
		t.Fatalf("expected stArrayEmpty after empty pushAll, got kind=%d", asSTArray(emptyST).Kind)
	}

	// Pushing TypeIntArray of any length (including len > 16) into STArrayNew
	// must stay unboxed as stArrayInts / TypeIntArray and must not alias src.
	for _, length := range []int{1, 16, 17, 100, 1024} {
		src := make([]int64, length)
		for i := range src {
			src[i] = int64(i*3 - 10)
		}
		st := STArrayNew()
		if gotLen := STArrayPushAll(IntArray(src), st); gotLen != int64(length) {
			t.Fatalf("len=%d: STArrayPushAll returned %d, want %d", length, gotLen, length)
		}
		if raw := asSTArray(st); raw.Kind != stArrayInts {
			t.Fatalf("len=%d: expected stArrayInts, got kind=%d", length, raw.Kind)
		}
		// Mutate STArray and verify src is not aliased.
		if !STArrayPokeIntSlow(st, 0, 9876543210) {
			t.Fatalf("len=%d: STArrayPokeIntSlow(0) failed", length)
		}
		if src[0] != -10 {
			t.Fatalf("len=%d: STArrayPushAll aliased source slice (src[0]=%d)", length, src[0])
		}
		// Chained pushAll keeps stArrayInts and preserves wide int64s.
		wide := []int64{1 << 40, -(1 << 41)}
		if gotLen := STArrayPushAll(IntArray(wide), st); gotLen != int64(length+2) {
			t.Fatalf("len=%d: chained STArrayPushAll returned %d, want %d", length, gotLen, length+2)
		}
		frozen := STArrayUnsafeFreeze(st)
		if frozen.Type != TypeIntArray {
			t.Fatalf("len=%d: STArrayUnsafeFreeze Type=%d, want TypeIntArray (%d)", length, frozen.Type, TypeIntArray)
		}
		got := Int64Slice(frozen)
		if len(got) != length+2 || got[0] != 9876543210 || got[length] != 1<<40 || got[length+1] != -(1<<41) {
			t.Fatalf("len=%d: unexpected frozen slice values", length)
		}
	}

	// Pushing TypeIntArray into a byte-backed STArray promotes cleanly to stArrayInts.
	stB := STArrayReplicateInt(stArrayInt32MinLen, 5)
	if asSTArray(stB).Kind != stArrayBytes {
		t.Fatalf("expected stArrayBytes setup, got kind=%d", asSTArray(stB).Kind)
	}
	if n := STArrayPushAll(IntArray([]int64{10, 1 << 40}), stB); n != stArrayInt32MinLen+2 {
		t.Fatalf("pushAll into stArrayBytes len=%d, want %d", n, stArrayInt32MinLen+2)
	}
	frozenPromoted := STArrayUnsafeFreeze(stB)
	if frozenPromoted.Type != TypeIntArray {
		t.Fatalf("promoted STArrayUnsafeFreeze Type=%d, want TypeIntArray (%d)", frozenPromoted.Type, TypeIntArray)
	}
	if s := Int64Slice(frozenPromoted); s[0] != 5 || s[stArrayInt32MinLen] != 10 || s[stArrayInt32MinLen+1] != 1<<40 {
		t.Fatalf("unexpected promoted elements")
	}

	// Pushing TypeIntArray into an int32-backed STArray promotes cleanly to stArrayInts.
	st32 := STArrayReplicateInt(stArrayInt32MinLen, -5)
	if asSTArray(st32).Kind != stArrayInt32s {
		t.Fatalf("expected stArrayInt32s setup, got kind=%d", asSTArray(st32).Kind)
	}
	if n := STArrayPushAll(IntArray([]int64{10, 1 << 40}), st32); n != stArrayInt32MinLen+2 {
		t.Fatalf("pushAll into stArrayInt32s len=%d, want %d", n, stArrayInt32MinLen+2)
	}
	frozenPromoted32 := STArrayUnsafeFreeze(st32)
	if frozenPromoted32.Type != TypeIntArray {
		t.Fatalf("promoted32 STArrayUnsafeFreeze Type=%d, want TypeIntArray (%d)", frozenPromoted32.Type, TypeIntArray)
	}
	if s := Int64Slice(frozenPromoted32); s[0] != -5 || s[stArrayInt32MinLen] != 10 || s[stArrayInt32MinLen+1] != 1<<40 {
		t.Fatalf("unexpected promoted32 elements")
	}

	// Multi-type parity: StringArray and FloatArray (with IEEE-754 edge values) stay unboxed.
	stStr := STArrayNew()
	if n := STArrayPushAll(StringArray([]string{"\ufeffhi", "a\U0001F600b"}), stStr); n != 2 {
		t.Fatalf("StringArray pushAll len=%d, want 2", n)
	}
	if frozenStr := STArrayUnsafeFreeze(stStr); frozenStr.Type != TypeStringArray {
		t.Fatalf("StringArray STArrayUnsafeFreeze Type=%d, want TypeStringArray (%d)", frozenStr.Type, TypeStringArray)
	}

	negZero := math.Copysign(0, -1)
	stFlt := STArrayNew()
	if n := STArrayPushAll(FloatArray([]float64{math.NaN(), negZero, math.Inf(1), math.Inf(-1)}), stFlt); n != 4 {
		t.Fatalf("FloatArray pushAll len=%d, want 4", n)
	}
	frozenFlt := STArrayUnsafeFreeze(stFlt)
	if frozenFlt.Type != TypeFloatArray {
		t.Fatalf("FloatArray STArrayUnsafeFreeze Type=%d, want TypeFloatArray (%d)", frozenFlt.Type, TypeFloatArray)
	}
	fs := Float64Slice(frozenFlt)
	if !math.IsNaN(fs[0]) || fs[1] != 0 || !math.Signbit(fs[1]) || !math.IsInf(fs[2], 1) || !math.IsInf(fs[3], -1) {
		t.Fatalf("FloatArray pushAll failed to preserve IEEE-754 edge values: %v", fs)
	}
}

func TestSTArrayPopBoolStringAndTypedMaybe(t *testing.T) {
	// 1. Bool pop: empty, LIFO, non-aliasing thaw, and boxed fallback.
	emptyB := STArrayNew()
	if r := STArrayPopBoolMaybe(emptyB); r.V1 || r.V0 {
		t.Fatalf("empty STArrayPopBoolMaybe = %+v, want {false false}", r)
	}
	origB := []bool{true, false, true}
	stB := STArrayThawBools(origB)
	if r := STArrayPopBoolMaybe(stB); !r.V1 || !r.V0 {
		t.Fatalf("pop1 bool = %+v, want {true true}", r)
	}
	if r := STArrayPopBoolMaybe(stB); !r.V1 || r.V0 {
		t.Fatalf("pop2 bool = %+v, want {false true}", r)
	}
	if len(origB) != 3 || !origB[2] {
		t.Fatal("STArrayPopBoolMaybe aliased source bool slice")
	}
	stBBoxed := STArrayThaw(Array([]Value{Bool(false), Bool(true)}))
	if r := STArrayPopBoolMaybe(stBBoxed); !r.V1 || !r.V0 {
		t.Fatalf("boxed STArrayPopBoolMaybe = %+v, want {true true}", r)
	}

	// 2. String pop: empty, UTF-8 / emoji LIFO, non-aliasing thaw, and boxed fallback.
	emptyS := STArrayNew()
	if r := STArrayPopStringMaybe(emptyS); r.V1 || r.V0 != "" {
		t.Fatalf("empty STArrayPopStringMaybe = %+v, want {\"\" false}", r)
	}
	origS := []string{"alpha", "héllo", "a😀b"}
	stS := STArrayThawStrings(origS)
	if r := STArrayPopStringMaybe(stS); !r.V1 || r.V0 != "a😀b" {
		t.Fatalf("pop1 string = %+v, want {\"a😀b\" true}", r)
	}
	if r := STArrayPopStringMaybe(stS); !r.V1 || r.V0 != "héllo" {
		t.Fatalf("pop2 string = %+v, want {\"héllo\" true}", r)
	}
	if origS[2] != "a😀b" {
		t.Fatal("STArrayPopStringMaybe aliased source string slice")
	}
	stSBoxed := STArrayThaw(Array([]Value{Str("one"), Str("two")}))
	if r := STArrayPopStringMaybe(stSBoxed); !r.V1 || r.V0 != "two" {
		t.Fatalf("boxed STArrayPopStringMaybe = %+v, want {\"two\" true}", r)
	}

	// 3. Typed struct pop: empty, LIFO, GC slot zeroing, and boxed fallback.
	type nodeRec struct {
		ID    int64
		Label string
		Score float64
		Child *int64
	}
	boxNode := func(n nodeRec) Value {
		return Int(n.ID)
	}
	unboxNode := func(v Value) nodeRec {
		return nodeRec{ID: v.IntVal, Label: "fallback"}
	}
	emptyT := STArrayNew()
	if r := STArrayPopTypedMaybe[nodeRec](emptyT, unboxNode); r.V1 || r.V0.ID != 0 || r.V0.Label != "" {
		t.Fatalf("empty STArrayPopTypedMaybe = %+v", r)
	}
	stT := STArrayNew()
	c1, c2 := int64(10), int64(20)
	negZero := math.Copysign(0, -1)
	STArrayPushTyped[nodeRec](stT, nodeRec{ID: 1, Label: "first", Score: negZero, Child: &c1}, boxNode)
	STArrayPushTyped[nodeRec](stT, nodeRec{ID: 2, Label: "second", Score: math.Inf(1), Child: &c2}, boxNode)
	backing := *asSTArray(stT).TypedData.(*[]nodeRec)
	if len(backing) != 2 {
		t.Fatalf("expected backing len 2, got %d", len(backing))
	}
	if r := STArrayPopTypedMaybe[nodeRec](stT, unboxNode); !r.V1 || r.V0.ID != 2 || r.V0.Label != "second" || !math.IsInf(r.V0.Score, 1) || r.V0.Child != &c2 {
		t.Fatalf("pop1 typed = %+v", r)
	}
	// Popped tail slot in backing array must be zeroed so pointers are not retained for GC.
	if backing[1].Child != nil || backing[1].Label != "" || backing[1].ID != 0 {
		t.Fatalf("popped typed slot was not zeroed: %+v", backing[1])
	}
	if r := STArrayPopTypedMaybe[nodeRec](stT, unboxNode); !r.V1 || r.V0.ID != 1 || r.V0.Label != "first" || !math.Signbit(r.V0.Score) || r.V0.Child != &c1 {
		t.Fatalf("pop2 typed = %+v", r)
	}
	if r := STArrayPopTypedMaybe[nodeRec](stT, unboxNode); r.V1 {
		t.Fatal("pop3 on drained typed STArray should return V1=false")
	}
	// Boxed fallback invokes unboxFn cleanly.
	stTBoxed := STArrayThaw(Array([]Value{Int(99)}))
	if r := STArrayPopTypedMaybe[nodeRec](stTBoxed, unboxNode); !r.V1 || r.V0.ID != 99 || r.V0.Label != "fallback" {
		t.Fatalf("boxed STArrayPopTypedMaybe = %+v", r)
	}
}

func TestSTArrayPushFastPathsAndTypedArrayAccess(t *testing.T) {
	// 1. Int push fast path: empty returns -1, slow initializes stArrayBytes
	// for 0..255, fast handles byte pushes, negative/out-of-byte returns -1 and
	// promotes to stArrayInt32s, wide int64 returns -1 and promotes to stArrayInts.
	stI := STArrayNew()
	if n := STArrayPushIntFast(stI, 10); n != -1 {
		t.Fatalf("empty STArrayPushIntFast = %d, want -1", n)
	}
	if n := STArrayPushInt(stI, 10); n != 1 {
		t.Fatalf("STArrayPushInt(10) = %d, want 1", n)
	}
	if n := STArrayPushIntFast(stI, 255); n != 2 {
		t.Fatalf("STArrayPushIntFast(255) on stArrayBytes = %d, want 2", n)
	}
	if n := STArrayPushIntFast(stI, -20); n != -1 {
		t.Fatalf("negative int32 on stArrayBytes should return -1, got %d", n)
	}
	if n := STArrayPushInt(stI, -20); n != 3 {
		t.Fatalf("STArrayPushInt(-20) = %d, want 3", n)
	}
	if n := STArrayPushIntFast(stI, 300); n != 4 {
		t.Fatalf("STArrayPushIntFast(300) on stArrayInt32s = %d, want 4", n)
	}
	wide := int64(1) << 40
	if n := STArrayPushIntFast(stI, wide); n != -1 {
		t.Fatalf("wide int64 on stArrayInt32s should return -1, got %d", n)
	}
	if n := STArrayPushInt(stI, wide); n != 5 {
		t.Fatalf("STArrayPushInt(wide) = %d, want 5", n)
	}
	if n := STArrayPushIntFast(stI, wide+1); n != 6 {
		t.Fatalf("STArrayPushIntFast on stArrayInts = %d, want 6", n)
	}
	if got := Int64Slice(STArrayUnsafeFreeze(stI)); len(got) != 6 || got[0] != 10 || got[1] != 255 || got[2] != -20 || got[3] != 300 || got[4] != wide || got[5] != wide+1 {
		t.Fatalf("unexpected int STArray contents: %v", got)
	}
	if n := STArrayPushIntFast(Int(0), 1); n != -1 {
		t.Fatalf("non-STArray STArrayPushIntFast = %d, want -1", n)
	}

	// 2. Float push fast path with IEEE-754 edge values (NaN, -0.0, +/-Inf).
	negZero := math.Copysign(0, -1)
	stF := STArrayNew()
	if n := STArrayPushFloatFast(stF, math.NaN()); n != -1 {
		t.Fatalf("empty STArrayPushFloatFast = %d, want -1", n)
	}
	if n := STArrayPushFloat(stF, math.NaN()); n != 1 {
		t.Fatalf("STArrayPushFloat(NaN) = %d, want 1", n)
	}
	if n := STArrayPushFloatFast(stF, negZero); n != 2 {
		t.Fatalf("STArrayPushFloatFast(-0.0) = %d, want 2", n)
	}
	if n := STArrayPushFloatFast(stF, math.Inf(1)); n != 3 {
		t.Fatalf("STArrayPushFloatFast(+Inf) = %d, want 3", n)
	}
	if n := STArrayPushFloatFast(stF, math.Inf(-1)); n != 4 {
		t.Fatalf("STArrayPushFloatFast(-Inf) = %d, want 4", n)
	}
	fs := Float64Slice(STArrayUnsafeFreeze(stF))
	if len(fs) != 4 || !math.IsNaN(fs[0]) || fs[1] != 0 || !math.Signbit(fs[1]) || !math.IsInf(fs[2], 1) || !math.IsInf(fs[3], -1) {
		t.Fatalf("unexpected float STArray contents: %v", fs)
	}

	// 3. Bool and String push fast paths.
	stB := STArrayNew()
	if STArrayPushBoolFast(stB, true) != -1 || STArrayPushBool(stB, true) != 1 || STArrayPushBoolFast(stB, false) != 2 {
		t.Fatal("STArrayPushBool fast/slow mismatch")
	}
	if s := STArrayBools(stB); len(s) != 2 || !s[0] || s[1] {
		t.Fatalf("unexpected bool STArray contents: %v", s)
	}

	stS := STArrayNew()
	if STArrayPushStringFast(stS, "a") != -1 || STArrayPushString(stS, "a") != 1 || STArrayPushStringFast(stS, "é😀") != 2 {
		t.Fatal("STArrayPushString fast/slow mismatch")
	}
	if s := STArrayStrs(stS); len(s) != 2 || s[0] != "a" || s[1] != "é😀" {
		t.Fatalf("unexpected string STArray contents: %v", s)
	}

	// 4. Typed struct push fast path and generic Value push fast path.
	type pairRec struct {
		A int64
		B string
	}
	boxPair := func(p pairRec) Value { return Int(p.A) }
	stT := STArrayNew()
	if STArrayPushTypedFast[pairRec](stT, pairRec{A: 1, B: "x"}) != -1 {
		t.Fatal("empty STArrayPushTypedFast should return -1")
	}
	if STArrayPushTyped[pairRec](stT, pairRec{A: 1, B: "x"}, boxPair) != 1 {
		t.Fatal("STArrayPushTyped init failed")
	}
	if STArrayPushTypedFast[pairRec](stT, pairRec{A: 2, B: "y"}) != 2 {
		t.Fatal("STArrayPushTypedFast second push failed")
	}
	if ts := STArrayTyped[pairRec](stT); len(ts) != 2 || ts[0].B != "x" || ts[1].A != 2 || ts[1].B != "y" {
		t.Fatalf("unexpected typed STArray contents: %+v", ts)
	}

	stV := STArrayThaw(Array([]Value{Int(1), Str("two")}))
	if STArrayPushFast(stV, Bool(true)) != 3 {
		t.Fatal("STArrayPushFast on stArrayVals failed")
	}
	if vs := STArrayVals(stV); len(vs) != 3 || !vs[2].BoolVal() {
		t.Fatalf("unexpected vals STArray contents: %+v", vs)
	}

	// 5. Typed ArrayAccess / ArrayAccessInt / ArrayAccessFloat / ArrayAccessString across representations.
	aInt64 := IntArray([]int64{10, wide})
	aInt32 := Int32Array([]int32{-5, 42})
	aValsInt := Array([]Value{Int(7), Int(8)})
	if ArrayAccessInt(aInt64, 1) != wide || ArrayAccessInt(aInt32, 0) != -5 || ArrayAccessInt(aValsInt, 1) != 8 {
		t.Fatal("ArrayAccessInt mismatch")
	}
	aFlt := FloatArray([]float64{math.NaN(), negZero, math.Inf(-1)})
	aValsFlt := Array([]Value{Float(negZero), Float(math.Inf(1))})
	if !math.IsNaN(ArrayAccessFloat(aFlt, 0)) || !math.Signbit(ArrayAccessFloat(aFlt, 1)) || !math.IsInf(ArrayAccessFloat(aFlt, 2), -1) {
		t.Fatal("ArrayAccessFloat native mismatch")
	}
	if !math.Signbit(ArrayAccessFloat(aValsFlt, 0)) || !math.IsInf(ArrayAccessFloat(aValsFlt, 1), 1) {
		t.Fatal("ArrayAccessFloat boxed mismatch")
	}
	aStr := StringArray([]string{"ascii", "hé😀"})
	aValsStr := Array([]Value{Str("one"), Str("two")})
	if ArrayAccessString(aStr, 1) != "hé😀" || ArrayAccessString(aValsStr, 0) != "one" {
		t.Fatal("ArrayAccessString mismatch")
	}
	aTyped := BoxTypedSlice([]pairRec{{A: 11, B: "k"}}, boxPair)
	if ArrayAccess(aValsInt, 0).IntVal != 7 || ArrayAccess(aInt32, 1).IntVal != 42 || ArrayAccess(aInt64, 1).IntVal != wide || ArrayAccess(aStr, 0).StrVal() != "ascii" || !math.IsInf(ArrayAccess(aFlt, 2).FloatVal(), -1) || ArrayAccess(aTyped, 0).IntVal != 11 {
		t.Fatal("ArrayAccess multi-representation mismatch")
	}
}
