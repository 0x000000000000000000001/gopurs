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

	// Pushing TypeIntArray into an int32-backed STArray promotes cleanly to stArrayInts.
	st32 := STArrayReplicateInt(stArrayInt32MinLen, 5)
	if asSTArray(st32).Kind != stArrayInt32s {
		t.Fatalf("expected stArrayInt32s setup, got kind=%d", asSTArray(st32).Kind)
	}
	if n := STArrayPushAll(IntArray([]int64{10, 1 << 40}), st32); n != stArrayInt32MinLen+2 {
		t.Fatalf("pushAll into stArrayInt32s len=%d, want %d", n, stArrayInt32MinLen+2)
	}
	frozenPromoted := STArrayUnsafeFreeze(st32)
	if frozenPromoted.Type != TypeIntArray {
		t.Fatalf("promoted STArrayUnsafeFreeze Type=%d, want TypeIntArray (%d)", frozenPromoted.Type, TypeIntArray)
	}
	if s := Int64Slice(frozenPromoted); s[0] != 5 || s[stArrayInt32MinLen] != 10 || s[stArrayInt32MinLen+1] != 1<<40 {
		t.Fatalf("unexpected promoted elements")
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
