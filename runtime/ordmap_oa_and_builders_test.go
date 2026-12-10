package gopurs_runtime

import (
	"fmt"
	"sync"
	"testing"
)

func TestWave5TypedArrayBoxingAndImmutability(t *testing.T) {
	type pt struct {
		X int64
		Y float64
	}
	boxPt := func(p pt) Value {
		return RecordDict2("X", "Y", Int(p.X), Float(p.Y))
	}
	orig := []pt{{1, 1.5}, {2, 2.5}, {3, 3.5}}
	v := BoxTypedSlice(orig, boxPt)
	if v.Type != TypeTypedArray {
		t.Fatalf("expected TypeTypedArray, got %d", v.Type)
	}

	// Exact type round-trip
	got, ok := TryUnboxTypedSlice[pt](v)
	if !ok || len(got) != 3 || got[1].X != 2 || got[2].Y != 3.5 {
		t.Fatalf("TryUnboxTypedSlice round-trip failed: ok=%v got=%+v", ok, got)
	}
	// Mismatched type fails closed
	if _, ok := TryUnboxTypedSlice[int64](v); ok {
		t.Fatal("expected TryUnboxTypedSlice[int64] to fail closed on []pt")
	}

	// ArraySnocTyped preserves original slice immutably
	v2 := ArraySnocTyped(v, pt{4, 4.5}, boxPt)
	got2, ok := TryUnboxTypedSlice[pt](v2)
	if !ok || len(got2) != 4 || got2[3].X != 4 {
		t.Fatalf("ArraySnocTyped failed: ok=%v got2=%+v", ok, got2)
	}
	gotOrig, ok := TryUnboxTypedSlice[pt](v)
	if !ok || len(gotOrig) != 3 {
		t.Fatalf("ArraySnocTyped mutated original: len=%d", len(gotOrig))
	}

	// ValueSlice and ConcatArrays must handle TypeTypedArray safely (regression for Data.Array FFI default branch)
	vs := ValueSlice(v2)
	if len(vs) != 4 || RecordGet(vs[3], "X").IntVal != 4 {
		t.Fatalf("ValueSlice on TypeTypedArray failed: len=%d", len(vs))
	}
	cat := ConcatArrays([]Value{v, v2})
	if cvals := ArrayValues(cat); len(cvals) != 7 || RecordGet(cvals[0], "X").IntVal != 1 || RecordGet(cvals[6], "X").IntVal != 4 {
		t.Fatalf("ConcatArrays on TypeTypedArray failed: len=%d", len(cvals))
	}

	// ArrayAccess, SliceArrayCap, and concurrent ArrayValues caching under -race
	elem := ArrayAccess(v2, 3)
	if RecordGet(elem, "X").IntVal != 4 {
		t.Fatalf("ArrayAccess failed: elem=%+v", elem)
	}
	sliced := SliceArrayCap(v2, 2)
	if sl := ArrayValues(sliced); len(sl) != 2 || RecordGet(sl[0], "X").IntVal != 1 || RecordGet(sl[1], "X").IntVal != 2 {
		t.Fatalf("SliceArrayCap mismatch: %+v", sl)
	}

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 64; i++ {
				vals := ArrayValues(v2)
				if len(vals) != 4 || RecordGet(vals[0], "X").IntVal != 1 {
					t.Errorf("concurrent ArrayValues mismatch: len=%d", len(vals))
				}
			}
		}()
	}
	wg.Wait()
}

func TestWave5StringBuilderAndStackHelpers(t *testing.T) {
	var sb StringBuilder
	if sb.Len() != 0 || sb.String() != "" {
		t.Fatalf("empty builder mismatch: len=%d str=%q", sb.Len(), sb.String())
	}
	sb.WriteByte('a')
	if s := sb.String(); s != "a" {
		t.Fatalf("1-byte string mismatch: %q", s)
	}
	sb.WriteString("bc")
	sb.Write([]byte("def"))
	if sb.Len() != 6 || sb.String() != "abcdef" {
		t.Fatalf("multi-write mismatch: len=%d str=%q", sb.Len(), sb.String())
	}
	sb.Reset()
	if sb.Len() != 0 || sb.String() != "" {
		t.Fatalf("post-reset mismatch: len=%d str=%q", sb.Len(), sb.String())
	}
	sb.Grow(32)
	sb.WriteString("final-zero-copy")
	out := sb.Finish()
	if out != "final-zero-copy" || sb.Len() != 0 {
		t.Fatalf("Finish mismatch: out=%q len=%d", out, sb.Len())
	}

	// Stack-backed []byte helpers (AppendStr / BytesToString), including spill > 64 bytes
	var stackBuf [64]byte
	b := stackBuf[:0]
	if BytesToString(b) != "" {
		t.Fatal("empty BytesToString must be empty")
	}
	b = AppendStr(b, "z")
	if BytesToString(b) != "z" {
		t.Fatalf("1-byte BytesToString mismatch: %q", BytesToString(b))
	}
	b = b[:0]
	for i := 0; i < 20; i++ {
		b = AppendStr(b, "0123456789")
	}
	got := BytesToString(b)
	if len(got) != 200 || got[:10] != "0123456789" {
		t.Fatalf("spill AppendStr/BytesToString mismatch: len=%d", len(got))
	}
}

func TestWave5OrdMapOwnedIntOAAndBackwardShiftDelete(t *testing.T) {
	m := OrdMapEnterOwned(OrdMapEmptyVal)
	ref := make(map[int64]int64, 64)
	for i := int64(0); i < 64; i++ {
		m = OrdMapInsertInt(i, Int(i*10), m)
		ref[i] = i * 10
	}
	om := (*OrdMap)(m.UnsafePtr)
	if om.intIntDense == nil && om.intIntOA == nil && om.intOA == nil {
		t.Fatal("expected owned Int map to start in intIntDense, intIntOA, or intOA representation")
	}
	// Churn 1,000 delete+insert pairs at constant size 64:
	// sliding-window dense or backward-shift OA deletion must prevent unbounded table growth.
	for step := int64(0); step < 1000; step++ {
		delK := step
		insK := step + 64
		m = OrdMapDeleteInt(delK, m)
		delete(ref, delK)
		m = OrdMapInsertInt(insK, Int(insK*10), m)
		ref[insK] = insK * 10
	}
	om = (*OrdMap)(m.UnsafePtr)
	if om.intIntDense != nil {
		if len(om.intIntDense.vals) > 256 {
			t.Fatalf("expected bounded intIntDense vals (<=256) under constant-size churn, got %d", len(om.intIntDense.vals))
		}
	} else if om.intIntOA != nil {
		if len(om.intIntOA.slots) > 256 {
			t.Fatalf("expected bounded intIntOA slots (<=256) under constant-size churn, got %d", len(om.intIntOA.slots))
		}
	} else if om.intOA != nil {
		if len(om.intOA.slots) > 256 {
			t.Fatalf("expected bounded intOA slots (<=256) under constant-size churn, got %d", len(om.intOA.slots))
		}
	} else {
		t.Fatal("expected intIntDense, intIntOA, or intOA to stay active before ordered operations")
	}
	if OrdMapSize(m) != 64 {
		t.Fatalf("expected size 64, got %d", OrdMapSize(m))
	}
	for k, want := range ref {
		got, ok := OrdMapLookupInt(k, m)
		if !ok || got.IntVal != want {
			t.Fatalf("lookup(%d) = (%d, %v), want (%d, true)", k, got.IntVal, ok, want)
		}
	}
	for k := int64(0); k < 1000; k++ {
		if _, ok := OrdMapLookupInt(k, m); ok {
			t.Fatalf("deleted key %d still present in intOA", k)
		}
	}

	// Seal FIRST, then verify immutable OrdMapMapValues on sealed intOA
	sealed := OrdMapSealOwned(m)
	doubled := OrdMapMapValues(func(v Value) Value { return Int(v.IntVal * 2) }, sealed)
	if v, ok := OrdMapLookupInt(1000, doubled); !ok || v.IntVal != 20000 {
		t.Fatalf("OrdMapMapValues on sealed intOA mismatch: got=(%d,%v)", v.IntVal, ok)
	}
	if v, ok := OrdMapLookupInt(1000, sealed); !ok || v.IntVal != 10000 {
		t.Fatalf("OrdMapMapValues mutated sealed source map: got=(%d,%v)", v.IntVal, ok)
	}
	// Owned OrdMapMapValues updates owned intOA in place
	ownedMap := OrdMapEnterOwned(OrdMapEmptyVal)
	ownedMap = OrdMapInsertInt(7, Int(21), ownedMap)
	ownedMap = OrdMapMapValues(func(v Value) Value { return Int(v.IntVal + 1) }, ownedMap)
	if v, ok := OrdMapLookupInt(7, ownedMap); !ok || v.IntVal != 22 {
		t.Fatalf("OrdMapMapValues on owned intOA mismatch: got=(%d,%v)", v.IntVal, ok)
	}
	_ = OrdMapSealOwned(ownedMap)

	// Hammer concurrent sorted readers on sealed intOA under -race
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			minK, _, okMin := OrdMapFindMinInt(sealed)
			maxK, _, okMax := OrdMapFindMaxInt(sealed)
			if !okMin || minK != 1000 || !okMax || maxK != 1063 {
				t.Errorf("concurrent FindMin/Max mismatch: min=(%d,%v) max=(%d,%v)", minK, okMin, maxK, okMax)
			}
			ks := OrdMapKeys(sealed)
			if len(ks) != 64 || ks[0].IntVal != 1000 || ks[63].IntVal != 1063 {
				t.Errorf("concurrent Keys mismatch: len=%d", len(ks))
			}
		}()
	}
	wg.Wait()

	// Owned FindMinInt on dense Int->Int stays fast in intIntDense; sparse/boxed
	// maps still promote to B-tree with orderedUsed=true, and OrdMapEqInt agrees across all tiers.
	mBTree := OrdMapEnterOwned(OrdMapEmptyVal)
	for k, v := range ref {
		mBTree = OrdMapInsertInt(k, Int(v), mBTree)
	}
	minK, _, ok := OrdMapFindMinInt(mBTree)
	if !ok || minK != 1000 {
		t.Fatalf("owned FindMinInt mismatch: (%d,%v)", minK, ok)
	}
	omBT := (*OrdMap)(mBTree.UnsafePtr)
	if omBT.intIntDense == nil && (omBT.intOA != nil || !omBT.orderedUsed) {
		t.Fatalf("expected owned FindMinInt to stay in intIntDense or promote intOA to B-tree with orderedUsed=true")
	}
	mBTree = OrdMapSealOwned(mBTree)
	eqInt := Func2(func(a, b Value) Value { return Bool(a.IntVal == b.IntVal) })
	if !OrdMapEqInt(eqInt, sealed, mBTree) || !OrdMapEqInt(eqInt, mBTree, sealed) {
		t.Fatal("expected OrdMapEqInt to agree across dense and sealed representations")
	}
	// Verify boxed intOA still promotes to B-tree with orderedUsed=true on FindMinInt.
	mBoxed := OrdMapEnterOwned(OrdMapEmptyVal)
	for k := int64(1000); k < 1010; k++ {
		mBoxed = OrdMapInsertInt(k, Str("v"), mBoxed)
	}
	if mk, _, ok := OrdMapFindMinInt(mBoxed); !ok || mk != 1000 {
		t.Fatalf("boxed owned FindMinInt mismatch: (%d,%v)", mk, ok)
	}
	if omBox := (*OrdMap)(mBoxed.UnsafePtr); omBox.intOA != nil || !omBox.orderedUsed {
		t.Fatalf("expected boxed owned FindMinInt to promote intOA to B-tree with orderedUsed=true")
	}
}

func TestWave5OrdMapOwnedTupleIIOAAndLazyKeys(t *testing.T) {
	boxCalls := 0
	boxKey := func(a, b int64) Value {
		boxCalls++
		return RecordDict2("a", "b", Int(a), Int(b))
	}
	extractKey := func(v Value) (int64, int64) {
		return RecordGet(v, "a").IntVal, RecordGet(v, "b").IntVal
	}

	m := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := int64(0); i < 40; i++ {
		m = OrdMapInsertTupleIntIntLazy(i, i*3, Int(i+100), m, boxKey, extractKey)
	}
	if boxCalls != 0 {
		t.Fatalf("expected 0 lazy key box calls during inserts, got %d", boxCalls)
	}
	// Churn 400 delete+insert pairs at constant size 40
	for step := int64(0); step < 400; step++ {
		m = OrdMapDeleteTupleIntInt(step, step*3, m, extractKey)
		ins := step + 40
		m = OrdMapInsertTupleIntIntLazy(ins, ins*3, Int(ins+100), m, boxKey, extractKey)
	}
	if boxCalls != 0 {
		t.Fatalf("expected 0 lazy key box calls during delete+insert churn, got %d", boxCalls)
	}
	om := (*OrdMap)(m.UnsafePtr)
	if om.tupleIIOA == nil || om.tupleIIOA.slotCount() > 128 {
		t.Fatalf("expected bounded tupleIIOA slots (<=128), got nil=%v len=%d", om.tupleIIOA == nil, om.tupleIIOA.slotCount())
	}
	if v, ok := OrdMapLookupTupleIntInt(400, 1200, m, extractKey); !ok || v.IntVal != 500 {
		t.Fatalf("tupleIIOA lookup failed: (%d,%v)", v.IntVal, ok)
	}

	// Materialize keys lazily via FindMin / Keys
	sealed := OrdMapSealOwned(m)
	minKey, minVal, ok := OrdMapFindMin(sealed)
	if !ok || RecordGet(minKey, "a").IntVal != 400 || minVal.IntVal != 500 {
		t.Fatalf("FindMin lazy key mismatch: ok=%v key=%+v val=%+v", ok, minKey, minVal)
	}
	if boxCalls == 0 {
		t.Fatal("expected FindMin to lazily invoke boxKey")
	}
	ks := OrdMapKeys(sealed)
	if len(ks) != 40 || RecordGet(ks[0], "a").IntVal != 400 || RecordGet(ks[39], "a").IntVal != 439 {
		t.Fatalf("OrdMapKeys tupleIIOA mismatch: len=%d", len(ks))
	}
}

func TestWave5OrdMapMemberStrKeyZeroAlloc(t *testing.T) {
	m := OrdMapEnterOwned(OrdMapEmptyVal)
	longKey := "prefix_" + fmt.Sprintf("%070d", 42) + "_suffix"
	m = OrdMapInsertStr("aabb", Int(1), m)
	m = OrdMapInsertStr("hello_world", Int(2), m)
	m = OrdMapInsertStr(longKey, Int(3), m)
	m = OrdMapSealOwned(m)

	if k, ok := OrdMapMemberStr2Key("hello_", "world", m); !ok || k != "hello_world" {
		t.Fatalf("OrdMapMemberStr2Key hit failed: (%q, %v)", k, ok)
	}
	if k, ok := OrdMapMemberStr2Key("hello_", "mars", m); ok || k != "" {
		t.Fatalf("OrdMapMemberStr2Key miss failed: (%q, %v)", k, ok)
	}
	if k, ok := OrdMapMemberStr3Key("a", "ab", "b", m); !ok || k != "aabb" {
		t.Fatalf("OrdMapMemberStr3Key stack hit failed: (%q, %v)", k, ok)
	}
	if k, ok := OrdMapMemberStr3Key("a", "zz", "b", m); ok || k != "" {
		t.Fatalf("OrdMapMemberStr3Key stack miss failed: (%q, %v)", k, ok)
	}
	// >64-byte fallback path
	if k, ok := OrdMapMemberStr3Key("prefix_", fmt.Sprintf("%070d", 42), "_suffix", m); !ok || k != longKey {
		t.Fatalf("OrdMapMemberStr3Key long hit failed: (%q, %v)", k, ok)
	}
	// Empty map fallback
	if k, ok := OrdMapMemberStr3Key("a", "b", "c", OrdMapEmptyVal); ok || k != "" {
		t.Fatalf("OrdMapMemberStr3Key empty map failed: (%q, %v)", k, ok)
	}
}

func TestWave5RecordUpdateShape1And2(t *testing.T) {
	for _, n := range []int{6, 7, 8, 10} {
		keys := make([]string, n)
		vals := make([]Value, n)
		for i := 0; i < n; i++ {
			keys[i] = fmt.Sprintf("f%02d", i)
			vals[i] = Int(int64(i))
		}
		shape := InternRecordShape(keys...)
		rec := RecordDictWithShape(shape, vals)

		// No-op same-value update returns original record
		same := RecordUpdateShape1(rec, shape, 2, "f02", Int(2))
		if same.UnsafePtr != rec.UnsafePtr {
			t.Fatalf("n=%d: expected no-op RecordUpdateShape1 to return original pointer", n)
		}
		// Distinct update is immutable
		u1 := RecordUpdateShape1(rec, shape, 2, "f02", Int(99))
		if RecordGet(u1, "f02").IntVal != 99 || RecordGet(rec, "f02").IntVal != 2 {
			t.Fatalf("n=%d: RecordUpdateShape1 immutability failed", n)
		}
		// Two-field update is immutable
		u2 := RecordUpdateShape2(rec, shape, 1, "f01", Int(111), n-1, keys[n-1], Int(222))
		if RecordGet(u2, "f01").IntVal != 111 || RecordGet(u2, keys[n-1]).IntVal != 222 || RecordGet(rec, "f01").IntVal != 1 {
			t.Fatalf("n=%d: RecordUpdateShape2 immutability failed", n)
		}
		// Mismatched shape falls back safely
		otherShape := InternRecordShape("x0", "x1", "x2", "x3", "x4", "x5")
		fb := RecordUpdateShape1(rec, otherShape, 0, "f03", Int(333))
		if RecordGet(fb, "f03").IntVal != 333 {
			t.Fatalf("n=%d: RecordUpdateShape1 shape-mismatch fallback failed", n)
		}
	}
}

func TestWave5STArrayThawReplicateAndVals(t *testing.T) {
	// ThawInts / ThawFloats / ThawBools must not alias input slices
	ints := []int64{10, 20, 30}
	stI := STArrayThawInts(ints)
	STArrayInts(stI)[1] = 999
	if ints[1] != 20 {
		t.Fatal("STArrayThawInts (small) aliased input slice")
	}
	bigInts := make([]int64, stArrayInt32MinLen)
	bigInts[1] = 20
	stBigI := STArrayThawInts(bigInts)
	STArrayInt32s(stBigI)[1] = 999
	if bigInts[1] != 20 {
		t.Fatal("STArrayThawInts (large int32) aliased input slice")
	}
	wideInts := []int64{10, 1 << 31, 30}
	stWide := STArrayThawInts(wideInts)
	if got := STArrayInts(stWide); len(got) != 3 || got[1] != 1<<31 {
		t.Fatalf("STArrayThawInts(wide) mismatch: %v", got)
	}

	floats := []float64{1.25, 2.5}
	stF := STArrayThawFloats(floats)
	STArrayFloats(stF)[0] = 9.5
	if floats[0] != 1.25 {
		t.Fatal("STArrayThawFloats aliased input slice")
	}

	bools := []bool{true, false, true}
	stB := STArrayThawBools(bools)
	STArrayBools(stB)[1] = true
	if bools[1] != false {
		t.Fatal("STArrayThawBools aliased input slice")
	}

	// Doubling-copy Replicate across sizes 0, 1, 7, 512, 1000
	for _, n := range []int64{0, 1, 7, 512, 1000} {
		repI := STArrayReplicateInt(n, 42)
		rf := STArrayFloats(STArrayReplicateFloat(n, 3.25))
		rb := STArrayBools(STArrayReplicateBool(n, true))
		if n >= stArrayInt32MinLen {
			ri := STArrayInt32s(repI)
			if int64(len(ri)) != n || int64(len(rf)) != n || int64(len(rb)) != n {
				t.Fatalf("replicate length mismatch for n=%d", n)
			}
			if ri[0] != 42 || ri[n-1] != 42 || rf[n-1] != 3.25 || !rb[n-1] {
				t.Fatalf("replicate content mismatch for n=%d", n)
			}
		} else {
			ri := STArrayInts(repI)
			if int64(len(ri)) != n || int64(len(rf)) != n || int64(len(rb)) != n {
				t.Fatalf("replicate length mismatch for n=%d", n)
			}
			if n > 0 && (ri[0] != 42 || ri[n-1] != 42 || rf[n-1] != 3.25 || !rb[n-1]) {
				t.Fatalf("replicate content mismatch for n=%d", n)
			}
		}
	}

	// STArrayVals + STArrayPeekValueMaybeSlow + STArrayPokeValueSlow
	valArr := STArrayThaw(Array([]Value{Int(1), Int(2), Int(3)}))
	vs := STArrayVals(valArr)
	if len(vs) != 3 || vs[2].IntVal != 3 {
		t.Fatalf("STArrayVals failed: %+v", vs)
	}
	if STArrayVals(stI) != nil {
		t.Fatal("expected STArrayVals to return nil for typed int STArray")
	}
	if !STArrayPokeValueSlow(valArr, 1, Int(77)) || STArrayPokeValueSlow(valArr, 5, Int(88)) {
		t.Fatal("STArrayPokeValueSlow bounds behavior mismatch")
	}
	if pk := STArrayPeekValueMaybeSlow(valArr, 1); !pk.V1 || pk.V0.IntVal != 77 {
		t.Fatalf("STArrayPeekValueMaybeSlow hit failed: %+v", pk)
	}
	if pk := STArrayPeekValueMaybeSlow(valArr, 9); pk.V1 {
		t.Fatalf("STArrayPeekValueMaybeSlow oob failed: %+v", pk)
	}
}
