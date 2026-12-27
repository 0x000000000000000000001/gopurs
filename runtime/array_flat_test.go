package gopurs_runtime

import (
	"runtime"
	"testing"
)

func TestFlatTypeArrayConstructorsAndAccess(t *testing.T) {
	if v := Array(nil); v.Type != TypeArray || v.IntVal != 0 || ArrayLength(v) != 0 || len(ValueSlice(v)) != 0 {
		t.Fatalf("Array(nil): got %+v len=%d", v, ArrayLength(v))
	}
	if v := Array([]Value{}); v.Type != TypeArray || v.IntVal != 0 || ArrayLength(v) != 0 || len(ValueSlice(v)) != 0 {
		t.Fatalf("Array(empty): got %+v len=%d", v, ArrayLength(v))
	}
	if v := (Value{Type: TypeArray}); ArrayLength(v) != 0 || len(ValueSlice(v)) != 0 {
		t.Fatalf("zero TypeArray: len=%d", ArrayLength(v))
	}

	a1 := Array1(Int(10))
	if ArrayLength(a1) != 1 || ArrayAccess(a1, 0).IntVal != 10 {
		t.Fatalf("Array1 mismatch: len=%d v0=%+v", ArrayLength(a1), ArrayAccess(a1, 0))
	}
	a2 := Array2(Int(10), Str("hi"))
	if ArrayLength(a2) != 2 || ArrayAccess(a2, 0).IntVal != 10 || ArrayAccess(a2, 1).StrVal() != "hi" {
		t.Fatalf("Array2 mismatch")
	}
	a3 := Array3(Int(1), Int(2), Int(3))
	if ArrayLength(a3) != 3 || ArrayAccess(a3, 2).IntVal != 3 {
		t.Fatalf("Array3 mismatch")
	}
	a4 := Array4(Int(1), Int(2), Int(3), Int(4))
	if ArrayLength(a4) != 4 || ArrayAccess(a4, 3).IntVal != 4 {
		t.Fatalf("Array4 mismatch")
	}

	// Verify ArrayAccess panics cleanly on negative and out-of-range indices.
	for _, idx := range []int{-1, 4, 100} {
		panicked := false
		func() {
			defer func() {
				if recover() != nil {
					panicked = true
				}
			}()
			_ = ArrayAccess(a4, idx)
		}()
		if !panicked {
			t.Fatalf("ArrayAccess(a4, %d) did not panic", idx)
		}
	}

	// Verify TypeArray preserves the *[]Value ABI (IntVal == 0) expected by
	// external FFI (e.g. purescript-backend-optimizer) and Array(nil) is 0-alloc.
	backing := []Value{Int(1), Int(2), Int(3), Int(4)}
	boxed := Array(backing)
	if boxed.Type != TypeArray || boxed.IntVal != 0 || ArrayLength(boxed) != 4 || ArrayAccess(boxed, 2).IntVal != 3 {
		t.Fatalf("Array(backing) mismatch: %+v len=%d", boxed, ArrayLength(boxed))
	}
	if allocs := testing.AllocsPerRun(1000, func() {
		v := Array(nil)
		if ArrayLength(v) != 0 {
			t.Fatal("unexpected non-empty nil array")
		}
	}); allocs != 0 {
		t.Fatalf("Array(nil) allocated %.1f times/run, want 0", allocs)
	}
}

func TestSTArraySpliceTypeArrayIntoIntSTArray(t *testing.T) {
	// Regression test: previously STArraySplice checked xs.Type == TypeArray && xs.IntVal == 0,
	// which was always true for TypeArray and silently dropped inserted elements.
	for _, tc := range []struct {
		name string
		init Value
	}{
		{"int32", Int32Array([]int32{1, 2, 3})},
		{"int64", IntArrayRaw([]int64{1, 1 << 40, 3})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st := STArrayThaw(tc.init)
			insert := Array([]Value{Int(42), Int(99)})
			removed := STArraySplice(1, 0, insert, st)
			if ArrayLength(removed) != 0 {
				t.Fatalf("removed len=%d, want 0", ArrayLength(removed))
			}
			got := ArrayValues(STArrayFreeze(st))
			if len(got) != 5 || got[0].IntVal != 1 || got[1].IntVal != 42 || got[2].IntVal != 99 || got[4].IntVal != 3 {
				t.Fatalf("unexpected splice result: len=%d vals=%+v", len(got), got)
			}

			// Splicing an empty TypeArray should keep the integer STArray unboxed.
			st2 := STArrayThaw(tc.init)
			rem2 := STArraySplice(1, 1, Array(nil), st2)
			if ArrayLength(rem2) != 1 || STArrayLength(st2) != 2 {
				t.Fatalf("empty splice failed: rem=%d len=%d", ArrayLength(rem2), STArrayLength(st2))
			}
			frozen2 := STArrayUnsafeFreeze(st2)
			if tc.name == "int32" && frozen2.Type != TypeIntArray && frozen2.Type != TypeInt32Array {
				t.Fatalf("expected int32 array to stay unboxed on empty TypeArray splice, got Type=%d", frozen2.Type)
			}
			if tc.name == "int64" && frozen2.Type != TypeIntArray {
				t.Fatalf("expected int64 array to stay unboxed on empty TypeArray splice, got Type=%d", frozen2.Type)
			}
			if tc.name == "int32" {
				st3 := STArrayUnsafeThaw(Int32Array([]int32{1, 2, 3}))
				rem3 := STArraySplice(1, 1, Array(nil), st3)
				if ArrayLength(rem3) != 1 || STArrayLength(st3) != 2 {
					t.Fatalf("empty unsafeThaw int32 splice failed: rem=%d len=%d", ArrayLength(rem3), STArrayLength(st3))
				}
				if gotType := STArrayUnsafeFreeze(st3).Type; gotType != TypeInt32Array {
					t.Fatalf("expected unsafeThaw int32 array to stay TypeInt32Array on empty TypeArray splice, got Type=%d", gotType)
				}
			}
		})
	}
}

func TestSTArrayUnsafeThawTypeArrayAliasesAndProtectsSpareCap(t *testing.T) {
	// Build a slice with spare capacity to verify flat TypeArray's cap==len prevents
	// STArrayPush from overwriting elements beyond the immutable slice length.
	full := []Value{Int(1), Int(2), Int(999)}
	prefix := full[:2]
	boxed := Array(prefix)

	st := STArrayUnsafeThaw(boxed)
	// In-place poke aliases backing storage (O(1) unsafeThaw contract).
	if !STArrayPoke(st, 0, Int(10)) {
		t.Fatal("STArrayPoke failed")
	}
	if ArrayAccess(boxed, 0).IntVal != 10 {
		t.Fatalf("expected unsafeThaw to alias backing array, got %d", ArrayAccess(boxed, 0).IntVal)
	}
	// Pushing must reallocate because ValueSlice has cap == len, protecting full[2].
	if n := STArrayPush(st, Int(30)); n != 3 {
		t.Fatalf("STArrayPush len=%d, want 3", n)
	}
	if full[2].IntVal != 999 {
		t.Fatalf("STArrayPush clobbered spare capacity beyond slice len: got %d, want 999", full[2].IntVal)
	}

	// Verify O(1) allocation on large TypeArray unsafeThaw (only the STArray struct + any box).
	big := make([]Value, 1000)
	for i := range big {
		big[i] = Int(int64(i))
	}
	boxedBig := Array(big)
	runtime.GC()
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	for i := 0; i < 100; i++ {
		_ = STArrayUnsafeThaw(boxedBig)
	}
	runtime.ReadMemStats(&m1)
	bytesPerOp := (m1.TotalAlloc - m0.TotalAlloc) / 100
	if bytesPerOp > 512 {
		t.Fatalf("STArrayUnsafeThaw(TypeArray len=1000) allocated %d B/op, expected O(1) (<=512 B/op)", bytesPerOp)
	}
}

func TestSTArraySpliceGeometricGrowth(t *testing.T) {
	st := STArrayThaw(IntArray([]int64{1 << 40, 2, 3, 4}))
	ins := IntArray([]int64{10, 20})
	for i := 0; i < 64; i++ {
		rem := STArraySplice(1, 1, ins, st)
		if ArrayLength(rem) != 1 {
			t.Fatalf("iter %d: removed len=%d, want 1", i, ArrayLength(rem))
		}
	}
	if got := STArrayLength(st); got != 68 {
		t.Fatalf("final len=%d, want 68", got)
	}
	raw := asSTArray(st)
	if raw.Kind != stArrayInts {
		t.Fatalf("expected stArrayInts kind, got %d", raw.Kind)
	}
	if cap(raw.Ints) <= len(raw.Ints) {
		t.Fatalf("expected geometric spare capacity > len (%d), got cap=%d", len(raw.Ints), cap(raw.Ints))
	}

	st32 := STArrayUnsafeThaw(Int32Array([]int32{1, 2, 3, 4}))
	ins32 := Int32Array([]int32{10, 20})
	for i := 0; i < 64; i++ {
		rem := STArraySplice(1, 1, ins32, st32)
		if ArrayLength(rem) != 1 {
			t.Fatalf("int32 iter %d: removed len=%d, want 1", i, ArrayLength(rem))
		}
	}
	raw32 := asSTArray(st32)
	if raw32.Kind != stArrayInt32s {
		t.Fatalf("expected stArrayInt32s kind, got %d", raw32.Kind)
	}
	if cap(raw32.Ints32) <= len(raw32.Ints32) {
		t.Fatalf("expected int32 geometric spare capacity > len (%d), got cap=%d", len(raw32.Ints32), cap(raw32.Ints32))
	}

	// Small ranges (< stArrayInt32MinLen) stay stArrayInts; large ranges (>= 512) pack into stArrayInt32s.
	rAsc := STArrayRangeInt(2, 5)
	if got := STArrayInts(rAsc); len(got) != 4 || got[0] != 2 || got[3] != 5 {
		t.Fatalf("STArrayRangeInt(2, 5) got %v", got)
	}
	rDesc := STArrayRangeInt(5, 2)
	if got := STArrayInts(rDesc); len(got) != 4 || got[0] != 5 || got[3] != 2 {
		t.Fatalf("STArrayRangeInt(5, 2) got %v", got)
	}
	rEq := STArrayRangeInt(-3, -3)
	if got := STArrayInts(rEq); len(got) != 1 || got[0] != -3 {
		t.Fatalf("STArrayRangeInt(-3, -3) got %v", got)
	}
	rLarge := STArrayRangeInt(0, 600)
	if got := STArrayInt32s(rLarge); len(got) != 601 || got[0] != 0 || got[600] != 600 {
		t.Fatalf("STArrayRangeInt(0, 600) got len=%d", len(got))
	}
	rWide := STArrayRangeInt(1<<31, (1<<31)+2)
	if got := STArrayInts(rWide); len(got) != 3 || got[0] != 1<<31 || got[2] != (1<<31)+2 {
		t.Fatalf("STArrayRangeInt(wide) got %v", got)
	}
}

func TestSTArrayIntLenAndEnsureInt64s(t *testing.T) {
	// Empty STArray: STArrayIntLen == 0, STArrayEnsureInt64s == nil (no mutation).
	empty := STArrayNew()
	if got := STArrayIntLen(empty); got != 0 {
		t.Fatalf("empty STArrayIntLen = %d, want 0", got)
	}
	if s := STArrayEnsureInt64s(empty); s != nil {
		t.Fatalf("empty STArrayEnsureInt64s = %v, want nil", s)
	}

	// Non-integer (float) STArray: STArrayIntLen == 0, STArrayEnsureInt64s == nil.
	flt := STArrayThaw(FloatArray([]float64{1.5, 2.5}))
	if got := STArrayIntLen(flt); got != 0 {
		t.Fatalf("float STArrayIntLen = %d, want 0", got)
	}
	if s := STArrayEnsureInt64s(flt); s != nil {
		t.Fatalf("float STArrayEnsureInt64s = %v, want nil", s)
	}

	// Large byte-backed STArray: promotes cleanly to []int32 / []int64 preserving values and aliasing.
	arrByte := STArrayReplicateInt(600, 7)
	if got := STArrayIntLen(arrByte); got != 600 {
		t.Fatalf("byte STArrayIntLen = %d, want 600", got)
	}
	if sB := STArrayBytes(arrByte); len(sB) != 600 || sB[0] != 7 || sB[599] != 7 {
		t.Fatalf("large byte replicate STArrayBytes len=%d", len(sB))
	}
	if s32 := STArrayEnsureInt32s(arrByte); len(s32) != 600 || s32[0] != 7 || s32[599] != 7 {
		t.Fatalf("promoted STArrayEnsureInt32s len=%d", len(s32))
	}
	if STArrayBytes(arrByte) != nil {
		t.Fatalf("promoted STArrayBytes must be nil after int32 promotion")
	}

	// Large int32-backed STArray: promotes once in place to []int64 preserving values and aliasing.
	arr := STArrayReplicateInt(600, -7)
	alias := arr
	if got := STArrayIntLen(arr); got != 600 {
		t.Fatalf("int32 STArrayIntLen = %d, want 600", got)
	}
	if s32 := STArrayInt32s(arr); len(s32) != 600 || s32[0] != -7 || s32[599] != -7 {
		t.Fatalf("large replicate STArrayInt32s len=%d", len(s32))
	}
	s64 := STArrayEnsureInt64s(arr)
	if len(s64) != 600 || s64[0] != -7 || s64[599] != -7 {
		t.Fatalf("promoted STArrayEnsureInt64s len=%d", len(s64))
	}
	// Already int64-backed: STArrayIntLen stays 600 and alias sees the exact same backing slice.
	if got := STArrayIntLen(alias); got != 600 {
		t.Fatalf("int64 STArrayIntLen = %d, want 600", got)
	}
	s64Alias := STArrayEnsureInt64s(alias)
	s64[2] = 1 << 40
	if s64Alias[2] != 1<<40 {
		t.Fatalf("aliased int64 slice mismatch: got %d, want %d", s64Alias[2], int64(1<<40))
	}
	if got := STArrayInt32s(arr); got != nil {
		t.Fatalf("promoted STArrayInt32s = %v, want nil", got)
	}

	// STArrayThaw on TypeIntArray keeps small slices int64, packs large int32-fitting slices into stArrayInt32s, and preserves wide int64s.
	thawSmall := STArrayThaw(IntArray([]int64{-10, 0, 42, 2147483647}))
	if s64s := STArrayInts(thawSmall); len(s64s) != 4 || s64s[0] != -10 || s64s[3] != 2147483647 {
		t.Fatalf("STArrayThaw(small) STArrayInts = %v", s64s)
	}
	largeSrc := make([]int64, 600)
	for i := range largeSrc {
		largeSrc[i] = int64(i) - 10
	}
	thaw32 := STArrayThaw(IntArray(largeSrc))
	if s32 := STArrayInt32s(thaw32); len(s32) != 600 || s32[0] != -10 || s32[599] != 589 {
		t.Fatalf("STArrayThaw(large int32-range) STArrayInt32s len=%d", len(s32))
	}
	largeSrc[500] = 1 << 40
	thaw64 := STArrayThaw(IntArray(largeSrc))
	if s32 := STArrayInt32s(thaw64); s32 != nil {
		t.Fatalf("STArrayThaw(large wide) must not truncate to int32, got len=%d", len(s32))
	}
	if s64w := STArrayEnsureInt64s(thaw64); len(s64w) != 600 || s64w[500] != 1<<40 {
		t.Fatalf("STArrayThaw(large wide) values[500] = %d", s64w[500])
	}
}
