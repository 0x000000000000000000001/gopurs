package gopurs_runtime

import (
	"math"
	"testing"
)

func TestSTArrayBoolAndTypedPrimitives(t *testing.T) {
	bArr := STArrayReplicateBool(5, true)
	bs := STArrayBools(bArr)
	if len(bs) != 5 || !bs[0] || !bs[4] {
		t.Fatalf("unexpected bool slice: %v", bs)
	}
	if !STArrayPokeBoolSlow(bArr, 2, false) {
		t.Fatal("expected in-bounds bool poke to succeed")
	}
	if STArrayPokeBoolSlow(bArr, -1, true) || STArrayPokeBoolSlow(bArr, 5, true) {
		t.Fatal("expected out-of-bounds bool poke to fail")
	}
	if pk := STArrayPeekBoolMaybeSlow(bArr, 2); !pk.V1 || pk.V0 {
		t.Fatalf("expected (false, true) at index 2, got %+v", pk)
	}
	if pk := STArrayPeekBoolMaybeSlow(bArr, 5); pk.V1 {
		t.Fatalf("expected out-of-bounds peek to return false, got %+v", pk)
	}
	if n := STArrayPushBool(bArr, false); n != 6 {
		t.Fatalf("expected length 6 after push, got %d", n)
	}

	type body struct {
		X float64
		Y int64
	}
	boxBody := func(b body) Value {
		return RecordDict2("X", "Y", Float(b.X), Int(b.Y))
	}
	unboxBody := func(v Value) body {
		return body{X: RecordGet(v, "X").FloatVal(), Y: RecordGet(v, "Y").IntVal}
	}
	orig := []body{{1.5, 10}, {2.5, 20}, {3.5, 30}}
	tArr := STArrayThawTyped(orig, boxBody)
	ts := STArrayTyped[body](tArr)
	if len(ts) != 3 || ts[1].Y != 20 {
		t.Fatalf("unexpected typed slice: %+v", ts)
	}
	ts[1].Y = 99
	if orig[1].Y != 20 {
		t.Fatalf("STArrayThawTyped aliased input slice: orig[1].Y=%d", orig[1].Y)
	}
	if !STArrayPokeTypedSlow(tArr, 0, body{9.0, 42}, boxBody) {
		t.Fatal("expected in-bounds typed poke to succeed")
	}
	if STArrayPokeTypedSlow(tArr, 9, body{}, boxBody) {
		t.Fatal("expected out-of-bounds typed poke to fail")
	}
	if pk := STArrayPeekTypedMaybeSlow(tArr, 0, unboxBody); !pk.V1 || pk.V0.Y != 42 {
		t.Fatalf("unexpected typed peek: %+v", pk)
	}
	if pk := STArrayPeekTypedMaybeSlow(tArr, 3, unboxBody); pk.V1 {
		t.Fatalf("expected out-of-bounds typed peek to fail: %+v", pk)
	}
}

func TestOrdMapOwnedTransactionPersistence(t *testing.T) {
	base := OrdMapEmptyVal
	base = OrdMapInsertInt(1, Int(10), base)
	base = OrdMapInsertInt(2, Int(20), base)

	owned := OrdMapEnterOwned(base)
	for i := int64(3); i <= 40; i++ {
		owned = OrdMapInsertInt(i, Int(i*10), owned)
	}
	owned = OrdMapDeleteInt(1, owned)
	sealed := OrdMapSealOwned(owned)

	// Caller's original map must remain completely untouched.
	if OrdMapSize(base) != 2 {
		t.Fatalf("caller base map mutated: size=%d", OrdMapSize(base))
	}
	if v, ok := OrdMapLookupInt(1, base); !ok || v.IntVal != 10 {
		t.Fatalf("caller base map lost key 1: ok=%v v=%+v", ok, v)
	}
	if _, ok := OrdMapLookupInt(3, base); ok {
		t.Fatal("caller base map saw owned insert key 3")
	}
	if OrdMapSize(sealed) != 39 {
		t.Fatalf("sealed map unexpected size=%d", OrdMapSize(sealed))
	}
	if _, ok := OrdMapLookupInt(1, sealed); ok {
		t.Fatal("sealed map still has deleted key 1")
	}

	// Empty-start and delete-to-empty-then-refill for string maps (strOA sortedIdx invalidation).
	sm := OrdMapEnterOwned(OrdMapEmptyVal)
	sm = OrdMapInsertStr("b", Int(2), sm)
	sm = OrdMapInsertStr("a", Int(1), sm)
	sm = OrdMapInsertStr("c", Int(3), sm)
	if k, v, ok := OrdMapFindMin(sm); !ok || k.StrVal() != "a" || v.IntVal != 1 {
		t.Fatalf("findMin before delete failed: ok=%v k=%q v=%d", ok, k.StrVal(), v.IntVal)
	}
	sm = OrdMapDeleteStr("a", sm)
	sm = OrdMapDeleteStr("b", sm)
	sm = OrdMapDeleteStr("c", sm)
	if !OrdMapIsEmpty(sm) {
		t.Fatalf("expected empty owned str map, size=%d", OrdMapSize(sm))
	}
	sm = OrdMapInsertStr("z", Int(26), sm)
	sm = OrdMapInsertStr("m", Int(13), sm)
	sm = OrdMapSealOwned(sm)
	if k, v, ok := OrdMapFindMin(sm); !ok || k.StrVal() != "m" || v.IntVal != 13 {
		t.Fatalf("findMin after refill failed: ok=%v k=%q v=%d", ok, k.StrVal(), v.IntVal)
	}
	if k, v, ok := OrdMapFindMax(sm); !ok || k.StrVal() != "z" || v.IntVal != 26 {
		t.Fatalf("findMax after refill failed: ok=%v k=%q v=%d", ok, k.StrVal(), v.IntVal)
	}
}

func TestOrdMapFindMinMaxAndTupleIntInt(t *testing.T) {
	if _, _, ok := OrdMapFindMinInt(OrdMapEmptyVal); ok {
		t.Fatal("expected empty findMinInt to be false")
	}
	if _, _, ok := OrdMapFindMaxInt(OrdMapEmptyVal); ok {
		t.Fatal("expected empty findMaxInt to be false")
	}
	m := OrdMapEmptyVal
	for _, k := range []int64{50, 10, 90, -5, 42, 7} {
		m = OrdMapInsertInt(k, Int(k*2), m)
	}
	if k, v, ok := OrdMapFindMinInt(m); !ok || k != -5 || v.IntVal != -10 {
		t.Fatalf("findMinInt got (%d, %d, %v)", k, v.IntVal, ok)
	}
	if k, v, ok := OrdMapFindMaxInt(m); !ok || k != 90 || v.IntVal != 180 {
		t.Fatalf("findMaxInt got (%d, %d, %v)", k, v.IntVal, ok)
	}

	// Tuple (Int, Int) composite key operations.
	extract := func(v Value) (int64, int64) {
		return RecordGet(v, "a").IntVal, RecordGet(v, "b").IntVal
	}
	mkKey := func(a, b int64) Value {
		return RecordDict2("a", "b", Int(a), Int(b))
	}
	tm := OrdMapEmptyVal
	tm = OrdMapInsertTupleIntInt(2, 5, mkKey(2, 5), Int(25), tm, extract)
	tm = OrdMapInsertTupleIntInt(1, 9, mkKey(1, 9), Int(19), tm, extract)
	tm = OrdMapInsertTupleIntInt(2, 1, mkKey(2, 1), Int(21), tm, extract)
	if v, ok := OrdMapLookupTupleIntInt(2, 1, tm, extract); !ok || v.IntVal != 21 {
		t.Fatalf("tuple lookup (2,1) got (%+v, %v)", v, ok)
	}
	tm = OrdMapDeleteTupleIntInt(2, 1, tm, extract)
	if _, ok := OrdMapLookupTupleIntInt(2, 1, tm, extract); ok {
		t.Fatal("tuple delete (2,1) did not remove entry")
	}
	if OrdMapSize(tm) != 2 {
		t.Fatalf("tuple map size=%d want 2", OrdMapSize(tm))
	}
}

func TestOrdMapEqIncludingNonReflexiveNaN(t *testing.T) {
	eqFloat := Func(func(a Value) Value {
		return Func(func(b Value) Value {
			return Bool(a.FloatVal() == b.FloatVal())
		})
	})
	eqInt := Func(func(a Value) Value {
		return Func(func(b Value) Value {
			return Bool(a.IntVal == b.IntVal)
		})
	})
	eqStr := Func(func(a Value) Value {
		return Func(func(b Value) Value {
			return Bool(a.StrVal() == b.StrVal())
		})
	})

	// Equal int maps built in different insertion orders.
	m1 := OrdMapInsertInt(1, Int(10), OrdMapInsertInt(2, Int(20), OrdMapEmptyVal))
	m2 := OrdMapInsertInt(2, Int(20), OrdMapInsertInt(1, Int(10), OrdMapEmptyVal))
	if !OrdMapEqInt(eqInt, m1, m2) || !OrdMapEq(eqInt, eqInt, m1, m2) {
		t.Fatal("expected equal int maps to compare equal")
	}
	m3 := OrdMapInsertInt(2, Int(21), OrdMapInsertInt(1, Int(10), OrdMapEmptyVal))
	if OrdMapEqInt(eqInt, m1, m3) {
		t.Fatal("expected int maps with different values to compare unequal")
	}

	// String maps (small inline vs multi-entry).
	s1 := OrdMapInsertStr("a", Int(1), OrdMapInsertStr("b", Int(2), OrdMapEmptyVal))
	s2 := OrdMapInsertStr("b", Int(2), OrdMapInsertStr("a", Int(1), OrdMapEmptyVal))
	if !OrdMapEqStr(eqInt, s1, s2) || !OrdMapEq(eqStr, eqInt, s1, s2) {
		t.Fatal("expected equal str maps to compare equal")
	}

	// Non-reflexive Eq (NaN): m == m MUST be false even for the exact same map pointer!
	nanMapInt := OrdMapInsertInt(1, Float(math.NaN()), OrdMapEmptyVal)
	if OrdMapEqInt(eqFloat, nanMapInt, nanMapInt) {
		t.Fatal("OrdMapEqInt violated non-reflexive NaN Eq semantics")
	}
	nanMapStr := OrdMapInsertStr("k", Float(math.NaN()), OrdMapEmptyVal)
	if OrdMapEqStr(eqFloat, nanMapStr, nanMapStr) {
		t.Fatal("OrdMapEqStr violated non-reflexive NaN Eq semantics")
	}
	if OrdMapEq(eqStr, eqFloat, nanMapStr, nanMapStr) {
		t.Fatal("OrdMapEq violated non-reflexive NaN Eq semantics")
	}
}

func TestStringSliceCU(t *testing.T) {
	if got := StringSliceCU(1, 4, "abcdef"); got != "bcd" {
		t.Fatalf("ASCII slice got %q", got)
	}
	if got := StringSliceCU(-2, 100, "abc"); got != "bc" {
		t.Fatalf("negative-offset slice got %q, want %q", got, "bc")
	}
	if got := StringSliceCU(-100, 100, "abc"); got != "abc" {
		t.Fatalf("clamped negative slice got %q, want %q", got, "abc")
	}
	if got := StringSliceCU(4, 2, "abcdef"); got != "" {
		t.Fatalf("start > end slice got %q", got)
	}
	// Multi-byte BMP UTF-8: "αβγ" has 3 UTF-16 code units.
	if got := StringSliceCU(1, 2, "αβγ"); got != "β" {
		t.Fatalf("BMP slice got %q", got)
	}
	// Astral emoji "😀" = 2 UTF-16 code units; "a😀b" = 4 UTF-16 code units.
	if got := StringSliceCU(1, 3, "a😀b"); got != "😀" {
		t.Fatalf("astral slice got %q", got)
	}
	if got := StringSliceCU(3, 4, "a😀b"); got != "b" {
		t.Fatalf("post-astral slice got %q", got)
	}
}

func TestArraySnocValImmutability(t *testing.T) {
	a0 := Array([]Value{Int(1), Int(2)})
	a1 := ArraySnocVal(a0, Int(3))
	a2 := ArraySnocVal(a0, Int(4))
	v0 := ArrayValues(a0)
	v1 := ArrayValues(a1)
	v2 := ArrayValues(a2)
	if len(v0) != 2 || len(v1) != 3 || len(v2) != 3 {
		t.Fatalf("unexpected lengths: %d %d %d", len(v0), len(v1), len(v2))
	}
	if v1[2].IntVal != 3 || v2[2].IntVal != 4 {
		t.Fatalf("ArraySnocVal aliased backing array: v1[2]=%d v2[2]=%d", v1[2].IntVal, v2[2].IntVal)
	}
}

func TestRecordUpdate1And2Inline6To8Fields(t *testing.T) {
	shape7 := InternRecordShape("a", "b", "c", "d", "e", "f", "g")
	orig := RecordDictWithShape(shape7, []Value{Int(1), Int(2), Int(3), Int(4), Int(5), Int(6), Int(7)})
	u1 := RecordUpdate1(orig, "d", Int(40))
	u2 := RecordUpdate2(orig, "a", Int(10), "g", Int(70))

	if RecordGet(orig, "d").IntVal != 4 || RecordGet(orig, "a").IntVal != 1 {
		t.Fatal("RecordUpdate1/2 mutated original 7-field record")
	}
	if RecordGet(u1, "d").IntVal != 40 || RecordGet(u1, "e").IntVal != 5 {
		t.Fatalf("RecordUpdate1 bad values: d=%d e=%d", RecordGet(u1, "d").IntVal, RecordGet(u1, "e").IntVal)
	}
	if RecordGet(u2, "a").IntVal != 10 || RecordGet(u2, "g").IntVal != 70 || RecordGet(u2, "c").IntVal != 3 {
		t.Fatalf("RecordUpdate2 bad values: a=%d c=%d g=%d", RecordGet(u2, "a").IntVal, RecordGet(u2, "c").IntVal, RecordGet(u2, "g").IntVal)
	}
}

func TestStableSortSliceOrderAndStability(t *testing.T) {
	type item struct {
		key int64
		idx int
	}
	cmp := func(a, b item) int {
		if a.key < b.key {
			return -1
		}
		if a.key > b.key {
			return 1
		}
		return 0
	}
	for _, n := range []int{0, 1, 2, 17, 24, 25, 48, 97, 513} {
		xs := make([]item, n)
		x := int64(42)
		for i := 0; i < n; i++ {
			x = (x*1103515245 + 12345) & 0x7fffffff
			xs[i] = item{key: x % 11, idx: i}
		}
		StableSortSlice(xs, cmp)
		for i := 1; i < n; i++ {
			if xs[i-1].key > xs[i].key {
				t.Fatalf("n=%d: unsorted at %d: %+v > %+v", n, i, xs[i-1], xs[i])
			}
			if xs[i-1].key == xs[i].key && xs[i-1].idx >= xs[i].idx {
				t.Fatalf("n=%d: unstable at %d: %+v before %+v", n, i, xs[i-1], xs[i])
			}
		}
	}
}
