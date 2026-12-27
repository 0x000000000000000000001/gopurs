package gopurs_runtime

import (
	"fmt"
	"sync"
	"testing"
)

func TestOrdIntTypedBTreePromotionOracleAndRace(t *testing.T) {
	type pair struct{ a, b int64 }
	boxP := func(p pair) Value { return Int(p.a*1000000 + p.b) }
	unboxP := func(v Value) pair { return pair{v.IntVal / 1000000, v.IntVal % 1000000} }

	m := OrdMapEnterOwned(OrdMapEmptyVal)
	ref := make(map[int64]pair)

	// Deterministic PRNG covering insert, overwrite, lookup, lookupSlot,
	// findMin, findMax, delete, empty-to-refill, and promotion from OA -> B-tree.
	state := uint64(0x9e3779b97f4a7c15)
	nextRand := func() uint64 {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		return state
	}

	// Prefill 180 sparse keys (span > 4096 -> spills from bitDense to ordIntTypedOA,
	// > 128 keys -> len(oa.slots) == 512 > 256) so findMin explicitly triggers adaptive
	// OA -> ordIntTypedBTree promotion before the randomized stress loop.
	for i := int64(0); i < 180; i++ {
		k := i*50 - 4500
		v := pair{i, k * 3}
		m = OrdMapInsertIntTyped(k, v, m, boxP)
		ref[k] = v
	}
	if mk, mv, ok := OrdMapFindMinIntTyped(m, unboxP); !ok || mk != -4500 || mv != ref[-4500] {
		t.Fatalf("prefill findMin = (%d,%v,%v), want (-4500,%v,true)", mk, mv, ok, ref[-4500])
	}
	if _, isBTree := (*OrdMap)(m.UnsafePtr).typedOA.(*ordIntTypedBTree[pair]); !isBTree {
		t.Fatalf("expected adaptive promotion to *ordIntTypedBTree after 180 keys + findMin, got %T", (*OrdMap)(m.UnsafePtr).typedOA)
	}

	for step := 0; step < 6000; step++ {
		op := nextRand() % 10
		k := int64(nextRand()%400) - 200
		switch {
		case op < 4: // insert / update
			v := pair{int64(step), k * 3}
			m = OrdMapInsertIntTyped(k, v, m, boxP)
			ref[k] = v
		case op == 4: // lookupSlot in-place update on hit
			ptr, got, ok := OrdMapLookupSlotIntTyped(k, m, unboxP)
			exp, eok := ref[k]
			if ok != eok || (ok && got != exp) {
				t.Fatalf("step %d lookupSlot(%d) = (%v,%v), want (%v,%v)", step, k, got, ok, exp, eok)
			}
			if ok {
				if ptr == nil {
					t.Fatalf("step %d expected non-nil slot pointer for owned map", step)
				}
				nv := pair{got.a + 1, got.b + 7}
				*ptr = nv
				ref[k] = nv
			}
		case op == 5: // delete
			m = OrdMapDeleteInt(k, m)
			delete(ref, k)
		case op == 6: // findMin + delete min (LRU/OrderBook pattern)
			mk, mv, ok := OrdMapFindMinIntTyped(m, unboxP)
			if len(ref) == 0 {
				if ok {
					t.Fatalf("step %d findMin on empty map returned ok", step)
				}
			} else {
				var bestK int64
				first := true
				for rk := range ref {
					if first || rk < bestK {
						bestK = rk
						first = false
					}
				}
				if !ok || mk != bestK || mv != ref[bestK] {
					t.Fatalf("step %d findMin = (%d,%v,%v), want (%d,%v,true)", step, mk, mv, ok, bestK, ref[bestK])
				}
				m = OrdMapDeleteInt(mk, m)
				delete(ref, mk)
			}
		case op == 7: // findMax + delete max
			mk, mv, ok := OrdMapFindMaxIntTyped(m, unboxP)
			if len(ref) == 0 {
				if ok {
					t.Fatalf("step %d findMax on empty map returned ok", step)
				}
			} else {
				var bestK int64
				first := true
				for rk := range ref {
					if first || rk > bestK {
						bestK = rk
						first = false
					}
				}
				if !ok || mk != bestK || mv != ref[bestK] {
					t.Fatalf("step %d findMax = (%d,%v,%v), want (%d,%v,true)", step, mk, mv, ok, bestK, ref[bestK])
				}
				m = OrdMapDeleteInt(mk, m)
				delete(ref, mk)
			}
		case op == 8: // mapValues in-place
			m = OrdMapMapValuesTyped(func(p pair) pair { return pair{p.a + 1, p.b} }, m, boxP, unboxP)
			for rk, rv := range ref {
				ref[rk] = pair{rv.a + 1, rv.b}
			}
		default: // size + lookup
			if int(OrdMapSize(m)) != len(ref) {
				t.Fatalf("step %d size=%d want %d", step, OrdMapSize(m), len(ref))
			}
			got, ok := OrdMapLookupIntTyped(k, m, unboxP)
			exp, eok := ref[k]
			if ok != eok || (ok && got != exp) {
				t.Fatalf("step %d lookup(%d) = (%v,%v), want (%v,%v)", step, k, got, ok, exp, eok)
			}
		}
	}

	// Verify ordered items & values match ref exactly.
	sealed := OrdMapSealOwned(m)
	items := OrdMapItemsIntTyped(sealed, unboxP)
	vals := OrdMapValuesTyped(sealed, unboxP)
	if len(items) != len(ref) || len(vals) != len(ref) {
		t.Fatalf("items/vals len = %d/%d want %d", len(items), len(vals), len(ref))
	}
	for i, it := range items {
		if i > 0 && items[i-1].Key >= it.Key {
			t.Fatalf("items not strictly sorted at %d: %d >= %d", i, items[i-1].Key, it.Key)
		}
		if ref[it.Key] != it.Val || vals[i] != it.Val {
			t.Fatalf("item mismatch at key %d: got %v/%v want %v", it.Key, it.Val, vals[i], ref[it.Key])
		}
	}

	// Persistence & -race safety on sealed B-tree:
	// LookupSlot on sealed map MUST return nil pointer; concurrent reads + boxedOrdMap + clone mutation must be race-free.
	if len(items) > 0 {
		ptr, got, ok := OrdMapLookupSlotIntTyped(items[0].Key, sealed, unboxP)
		if !ok || ptr != nil || got != items[0].Val {
			t.Fatalf("sealed lookupSlot must return nil ptr: (%p, %v, %v)", ptr, got, ok)
		}
	}

	var wg sync.WaitGroup
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				if _, _, ok := OrdMapFindMinIntTyped(sealed, unboxP); !ok && len(ref) > 0 {
					t.Errorf("concurrent findMin failed")
				}
				if _, _, ok := OrdMapFindMaxIntTyped(sealed, unboxP); !ok && len(ref) > 0 {
					t.Errorf("concurrent findMax failed")
				}
				_ = OrdMapItems(sealed)
			}
			// Mutate an owned clone independently without affecting sealed.
			owned := OrdMapEnterOwned(sealed)
			owned = OrdMapInsertIntTyped(99999+int64(id), pair{int64(id), 1}, owned, boxP)
			owned = OrdMapSealOwned(owned)
			if _, ok := OrdMapLookupIntTyped(99999+int64(id), sealed, unboxP); ok {
				t.Errorf("mutation of owned clone leaked into sealed map")
			}
			if _, ok := OrdMapLookupIntTyped(99999+int64(id), owned, unboxP); !ok {
				t.Errorf("owned clone missing inserted key")
			}
		}(g)
	}
	wg.Wait()
}

func TestOrdMapLookupSlotStrAndInsertIfAbsent(t *testing.T) {
	boxI := func(v int64) Value { return Int(v) }
	unboxI := func(v Value) int64 { return v.IntVal }

	// 1. Insert-only rehash: 8 keys in 16-slot ordStrTypedOA must not rehash on updates.
	m := OrdMapEnterOwned(OrdMapEmptyVal)
	cats := []string{"books", "food", "games", "home", "music", "sport", "tech", "tools"}
	for i, c := range cats {
		m = OrdMapInsertStrTyped(c, int64(i+1), m, boxI)
	}
	for round := 0; round < 50; round++ {
		for _, c := range cats {
			ptr, cur, ok := OrdMapLookupSlotStrTyped(c, m, unboxI)
			if !ok || ptr == nil {
				t.Fatalf("expected slot ptr for %q", c)
			}
			*ptr = cur + 10
		}
	}
	sealed := OrdMapSealOwned(m)
	if ptr, cur, ok := OrdMapLookupSlotStrTyped("books", sealed, unboxI); !ok || ptr != nil || cur != 501 {
		t.Fatalf("sealed lookupSlotStr = (%p, %d, %v), want (nil, 501, true)", ptr, cur, ok)
	}

	// 2. OrdMapInsertStrIfAbsent on owned and persistent maps.
	visited := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := 0; i < 60; i++ {
		k := fmt.Sprintf("w%03d", i)
		var inserted bool
		visited, inserted = OrdMapInsertStrIfAbsent(k, Int(int64(i)), visited)
		if !inserted {
			t.Fatalf("first insert of %s returned inserted=false", k)
		}
		visited, inserted = OrdMapInsertStrIfAbsent(k, Int(999), visited)
		if inserted {
			t.Fatalf("duplicate insert of %s returned inserted=true", k)
		}
		if v, ok := OrdMapLookupStr(k, visited); !ok || v.IntVal != int64(i) {
			t.Fatalf("duplicate insert overwrote %s: got %v,%v", k, v, ok)
		}
	}
	sealedV := OrdMapSealOwned(visited)
	nextV, inserted := OrdMapInsertStrIfAbsent("brandnew", Int(42), sealedV)
	if !inserted {
		t.Fatalf("expected insert on sealed map")
	}
	if OrdMapMemberStr("brandnew", sealedV) {
		t.Fatalf("persistent map mutated by OrdMapInsertStrIfAbsent")
	}
	if !OrdMapMemberStr("brandnew", nextV) {
		t.Fatalf("new persistent map missing inserted key")
	}

	// 3. OrdMapLookupSlotTupleIntIntTyped on owned vs sealed maps.
	boxK := func(a, b int64) Value { return Int(a*1000 + b) }
	extK := func(v Value) (int64, int64) { return v.IntVal / 1000, v.IntVal % 1000 }
	tm := OrdMapEnterOwned(OrdMapEmptyVal)
	tm = OrdMapInsertTupleIntIntTyped(3, 7, int64(100), tm, boxK, extK, boxI)
	if ptr, cur, ok := OrdMapLookupSlotTupleIntIntTyped(3, 7, tm, extK, unboxI); !ok || ptr == nil || cur != 100 {
		t.Fatalf("owned lookupSlotTupleII = (%p, %d, %v), want (non-nil, 100, true)", ptr, cur, ok)
	} else {
		*ptr = cur + 55
	}
	sealedT := OrdMapSealOwned(tm)
	if ptr, cur, ok := OrdMapLookupSlotTupleIntIntTyped(3, 7, sealedT, extK, unboxI); !ok || ptr != nil || cur != 155 {
		t.Fatalf("sealed lookupSlotTupleII = (%p, %d, %v), want (nil, 155, true)", ptr, cur, ok)
	}

	// 4. FuncCapIntPtr & FuncPtr identity matches FuncCapInt / Func UnsafePtr.
	capFn := func(c int64, arg Value) Value { return Int(c + arg.IntVal) }
	vCap := FuncCapInt(capFn, 42)
	if vCap.Type != TypeFuncCapInt || vCap.UnsafePtr != FuncCapIntPtr(capFn) {
		t.Fatalf("FuncCapIntPtr mismatch: got %p want %p", vCap.UnsafePtr, FuncCapIntPtr(capFn))
	}
	uFn := func(arg Value) Value { return arg }
	vU := Func(uFn)
	if vU.Type != TypeFunc || vU.UnsafePtr != FuncPtr(uFn) {
		t.Fatalf("FuncPtr mismatch: got %p want %p", vU.UnsafePtr, FuncPtr(uFn))
	}
}

func TestOrdMapItemsIntoAndSTArrayReplicateInt(t *testing.T) {
	boxI := func(v int64) Value { return Int(v) }
	unboxI := func(v Value) int64 { return v.IntVal }

	for _, n := range []int{0, 1, 5, 16, 17, 40, 200} {
		// Boxed Int map
		mi := OrdMapEnterOwned(OrdMapEmptyVal)
		// Boxed Str map
		ms := OrdMapEnterOwned(OrdMapEmptyVal)
		// Typed Int map
		mti := OrdMapEnterOwned(OrdMapEmptyVal)
		// Typed Str map
		mts := OrdMapEnterOwned(OrdMapEmptyVal)

		for i := n - 1; i >= 0; i-- {
			k := int64((i*7)%max(1, n) - n/2)
			sk := fmt.Sprintf("k%04d", (i*13)%max(1, n))
			mi = OrdMapInsertInt(k, Int(int64(i)*3+1), mi)
			ms = OrdMapInsertStr(sk, Int(int64(i)*5+2), ms)
			mti = OrdMapInsertIntTyped(k, int64(i)*7+3, mti, boxI)
			mts = OrdMapInsertStrTyped(sk, int64(i)*11+4, mts, boxI)
		}
		// Trigger B-tree promotion on large mti via findMin
		if n >= 180 {
			_, _, _ = OrdMapFindMinIntTyped(mti, unboxI)
		}

		for _, sealed := range []bool{false, true} {
			if sealed {
				mi = OrdMapSealOwned(mi)
				ms = OrdMapSealOwned(ms)
				mti = OrdMapSealOwned(mti)
				mts = OrdMapSealOwned(mts)
			}
			var buf [16]OrdMapItem
			var gotI []OrdMapItem
			if k := OrdMapItemsFill(mi, buf[:]); k >= 0 {
				gotI = buf[:k]
			} else {
				gotI = OrdMapItems(mi)
			}
			wantI := OrdMapItems(mi)
			if len(gotI) != len(wantI) {
				t.Fatalf("n=%d sealed=%v OrdMapItemsFill(int) len=%d want %d", n, sealed, len(gotI), len(wantI))
			}
			for j := range wantI {
				if gotI[j].Key.IntVal != wantI[j].Key.IntVal || gotI[j].Val.IntVal != wantI[j].Val.IntVal {
					t.Fatalf("n=%d sealed=%v int item %d mismatch", n, sealed, j)
				}
			}

			var bufSV [16]OrdMapTypedStrItem[Value]
			var gotS []OrdMapTypedStrItem[Value]
			if k := OrdMapItemsStrValFill(ms, bufSV[:]); k >= 0 {
				gotS = bufSV[:k]
			} else {
				gotS = OrdMapItemsStrVal(ms)
			}
			wantS := OrdMapItems(ms)
			if len(gotS) != len(wantS) {
				t.Fatalf("n=%d sealed=%v OrdMapItemsStrValFill(str) len=%d want %d", n, sealed, len(gotS), len(wantS))
			}
			for j := range wantS {
				if gotS[j].Key != wantS[j].Key.StrVal() || gotS[j].Val.IntVal != wantS[j].Val.IntVal {
					t.Fatalf("n=%d sealed=%v str item %d mismatch", n, sealed, j)
				}
			}

			var bufTI [16]OrdMapTypedIntItem[int64]
			var gotTI []OrdMapTypedIntItem[int64]
			if k := OrdMapItemsIntTypedFill(mti, bufTI[:]); k >= 0 {
				gotTI = bufTI[:k]
			} else {
				gotTI = OrdMapItemsIntTyped(mti, unboxI)
			}
			wantTI := OrdMapItemsIntTyped(mti, unboxI)
			if len(gotTI) != len(wantTI) {
				t.Fatalf("n=%d sealed=%v OrdMapItemsIntTypedFill len=%d want %d", n, sealed, len(gotTI), len(wantTI))
			}
			for j := range wantTI {
				if gotTI[j] != wantTI[j] {
					t.Fatalf("n=%d sealed=%v typed int item %d mismatch: %v vs %v", n, sealed, j, gotTI[j], wantTI[j])
				}
			}

			var bufTS [16]OrdMapTypedStrItem[int64]
			var gotTS []OrdMapTypedStrItem[int64]
			if k := OrdMapItemsStrTypedFill(mts, bufTS[:]); k >= 0 {
				gotTS = bufTS[:k]
			} else {
				gotTS = OrdMapItemsStrTyped(mts, unboxI)
			}
			wantTS := OrdMapItemsStrTyped(mts, unboxI)
			if len(gotTS) != len(wantTS) {
				t.Fatalf("n=%d sealed=%v OrdMapItemsStrTypedFill len=%d want %d", n, sealed, len(gotTS), len(wantTS))
			}
			for j := range wantTS {
				if gotTS[j] != wantTS[j] {
					t.Fatalf("n=%d sealed=%v typed str item %d mismatch: %v vs %v", n, sealed, j, gotTS[j], wantTS[j])
				}
			}
		}

		// Concurrent -race safety on sealed small and large maps
		var wg sync.WaitGroup
		for g := 0; g < 4; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				var b1 [16]OrdMapItem
				var b1s [16]OrdMapTypedStrItem[Value]
				var b2 [16]OrdMapTypedIntItem[int64]
				var b3 [16]OrdMapTypedStrItem[int64]
				for r := 0; r < 20; r++ {
					_ = OrdMapItemsFill(mi, b1[:])
					_ = OrdMapItemsFill(ms, b1[:])
					_ = OrdMapItemsStrValFill(ms, b1s[:])
					_ = OrdMapItemsIntTypedFill(mti, b2[:])
					_ = OrdMapItemsStrTypedFill(mts, b3[:])
				}
			}()
		}
		wg.Wait()
	}

	// STArrayReplicateInt across SIMD/tail/zero boundaries (wide int64 for small, compact byte/int32 for large >= stArrayInt32MinLen)
	for _, n := range []int64{0, 1, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 500, 512, 600} {
		for _, val := range []int64{0, -1, 42, 300, -9876543210} {
			arr := STArrayReplicateInt(n, val)
			if n >= stArrayInt32MinLen && uint64(val) <= 255 {
				xs := STArrayBytes(arr)
				if int64(len(xs)) != n {
					t.Fatalf("STArrayReplicateInt(%d, %d) byte len=%d", n, val, len(xs))
				}
				for i, got := range xs {
					if int64(got) != val {
						t.Fatalf("STArrayReplicateInt(%d, %d)[%d] = %d", n, val, i, got)
					}
				}
			} else if n >= stArrayInt32MinLen && int64(int32(val)) == val {
				xs := STArrayInt32s(arr)
				if int64(len(xs)) != n {
					t.Fatalf("STArrayReplicateInt(%d, %d) int32 len=%d", n, val, len(xs))
				}
				for i, got := range xs {
					if int64(got) != val {
						t.Fatalf("STArrayReplicateInt(%d, %d)[%d] = %d", n, val, i, got)
					}
				}
			} else {
				xs := STArrayInts(arr)
				if int64(len(xs)) != n {
					t.Fatalf("STArrayReplicateInt(%d, %d) int64 len=%d", n, val, len(xs))
				}
				for i, got := range xs {
					if got != val {
						t.Fatalf("STArrayReplicateInt(%d, %d)[%d] = %d", n, val, i, got)
					}
				}
			}
		}
	}
	// Promoting a large int32 STArray via wide poke preserves all prior elements
	promo := STArrayReplicateInt(stArrayInt32MinLen, -7)
	if STArrayInt32s(promo) == nil {
		t.Fatal("expected large STArrayReplicateInt to start as int32")
	}
	if !STArrayPokeIntSlow(promo, 2, 1<<31) {
		t.Fatal("STArrayPokeIntSlow wide promotion failed")
	}
	if STArrayInt32s(promo) != nil {
		t.Fatal("expected Ints32 to be nil after int64 promotion")
	}
	if got := STArrayInts(promo); len(got) != stArrayInt32MinLen || got[0] != -7 || got[2] != 1<<31 || got[stArrayInt32MinLen-1] != -7 {
		t.Fatalf("promoted STArrayInts mismatch: len=%d", len(got))
	}
}

func TestOrdIntTypedOAMinMaxCacheAndFreshOwnedAndStrSet(t *testing.T) {
	boxI := func(v int64) Value { return Int(v) }
	unboxI := func(v Value) int64 { return v.IntVal }

	// 1. OrdMapIsFreshOwned is true ONLY for empty-started owned maps, false on sealed or cloned non-empty maps.
	fresh := OrdMapEnterOwned(OrdMapEmptyVal)
	if !OrdMapIsFreshOwned(fresh) {
		t.Fatalf("expected OrdMapIsFreshOwned(EnterOwned(Empty)) == true")
	}
	if OrdMapIsFreshOwned(OrdMapEmptyVal) {
		t.Fatalf("expected OrdMapIsFreshOwned(Empty) == false")
	}

	// 2. Small ordIntTypedOA (<= 128 keys -> stays OA, never promotes to B-tree):
	// stress insert/overwrite/delete-min/delete-max/delete-middle/rehash/empty-refill
	// verifying O(1) minSlot/maxSlot cache matches oracle on every single step.
	ref := make(map[int64]int64)
	state := uint64(0x123456789abcdef1)
	nextRand := func() uint64 {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		return state
	}
	for step := 0; step < 3000; step++ {
		op := nextRand() % 8
		k := int64(nextRand()%64) - 32
		switch {
		case op < 3:
			v := int64(step*3 + 1)
			fresh = OrdMapInsertIntTyped(k, v, fresh, boxI)
			ref[k] = v
		case op == 3:
			fresh = OrdMapDeleteInt(k, fresh)
			delete(ref, k)
		case op == 4:
			mk, mv, ok := OrdMapFindMinIntTyped(fresh, unboxI)
			if len(ref) == 0 {
				if ok {
					t.Fatalf("step %d findMin on empty OA returned ok", step)
				}
			} else {
				var bestK int64
				first := true
				for rk := range ref {
					if first || rk < bestK {
						bestK = rk
						first = false
					}
				}
				if !ok || mk != bestK || mv != ref[bestK] {
					t.Fatalf("step %d OA findMin = (%d,%d,%v), want (%d,%d,true)", step, mk, mv, ok, bestK, ref[bestK])
				}
				// Delete current min to force backward shift + cache invalidation
				fresh = OrdMapDeleteInt(mk, fresh)
				delete(ref, mk)
			}
		case op == 5:
			mk, mv, ok := OrdMapFindMaxIntTyped(fresh, unboxI)
			if len(ref) == 0 {
				if ok {
					t.Fatalf("step %d findMax on empty OA returned ok", step)
				}
			} else {
				var bestK int64
				first := true
				for rk := range ref {
					if first || rk > bestK {
						bestK = rk
						first = false
					}
				}
				if !ok || mk != bestK || mv != ref[bestK] {
					t.Fatalf("step %d OA findMax = (%d,%d,%v), want (%d,%d,true)", step, mk, mv, ok, bestK, ref[bestK])
				}
				fresh = OrdMapDeleteInt(mk, fresh)
				delete(ref, mk)
			}
		default:
			if ptr, got, ok := OrdMapLookupSlotIntTyped(k, fresh, unboxI); ok {
				if ptr == nil || got != ref[k] {
					t.Fatalf("step %d lookupSlot(%d) = (%p,%d,%v) want %d", step, k, ptr, got, ok, ref[k])
				}
				*ptr = got + 5
				ref[k] = got + 5
			} else if _, eok := ref[k]; eok {
				t.Fatalf("step %d missing key %d", step, k)
			}
		}
	}

	// Ensure map has entries before sealing & testing clone non-freshness + concurrent -race reads.
	fresh = OrdMapInsertIntTyped(-100, 11, fresh, boxI)
	fresh = OrdMapInsertIntTyped(200, 22, fresh, boxI)
	sealed := OrdMapSealOwned(fresh)
	if OrdMapIsFreshOwned(sealed) {
		t.Fatalf("sealed map must not report OrdMapIsFreshOwned")
	}
	cloned := OrdMapEnterOwned(sealed)
	if OrdMapIsFreshOwned(cloned) {
		t.Fatalf("cloned non-empty map must not report OrdMapIsFreshOwned")
	}
	_ = OrdMapSealOwned(cloned)

	// Concurrent -race reads on sealed OA map (including after invalidating min/max via delete before seal)
	m2 := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := int64(0); i < 30; i++ {
		m2 = OrdMapInsertIntTyped(i*3, i, m2, boxI)
	}
	m2 = OrdMapDeleteInt(0, m2)  // invalidates minSlot
	m2 = OrdMapDeleteInt(87, m2) // invalidates maxSlot
	sealedInvalid := OrdMapSealOwned(m2)
	var wg sync.WaitGroup
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := 0; r < 100; r++ {
				if mk, _, ok := OrdMapFindMinIntTyped(sealedInvalid, unboxI); !ok || mk != 3 {
					t.Errorf("concurrent findMin = (%d,%v) want (3,true)", mk, ok)
				}
				if mk, _, ok := OrdMapFindMaxIntTyped(sealedInvalid, unboxI); !ok || mk != 84 {
					t.Errorf("concurrent findMax = (%d,%v) want (84,true)", mk, ok)
				}
			}
		}()
	}
	wg.Wait()

	// 3. OrdMapFromStrArraySet (mixed 4..8-byte and short/long keys + duplicates) + cloneForOwned + atomic ensureSorted race test.
	words := []string{"a", "ab", "abcd", "abce", "efgh1234", "longstringkey_01", "abcd", "xyzw", "mnop"}
	smap := OrdMapFromStrArraySet(words)
	if OrdMapSize(smap) != 8 {
		t.Fatalf("OrdMapFromStrArraySet size = %d want 8", OrdMapSize(smap))
	}
	for _, w := range words {
		if !OrdMapMemberStr(w, smap) {
			t.Fatalf("OrdMapFromStrArraySet missing %q", w)
		}
	}
	if OrdMapMemberStr("zzzz", smap) {
		t.Fatalf("OrdMapFromStrArraySet false positive for zzzz")
	}

	// Small 1-key persistent map cloned into owned via cloneForOwned and grown across >100 entries.
	sm1 := OrdMapInsertStr("aaaa", Int(0), OrdMapEmptyVal)
	smOwned := OrdMapEnterOwned(sm1)
	for i := 1; i <= 120; i++ {
		smOwned = OrdMapInsertStr(fmt.Sprintf("k%03d", i), Int(int64(i)), smOwned)
	}
	smSealed := OrdMapSealOwned(smOwned)
	if OrdMapSize(sm1) != 1 || OrdMapSize(smSealed) != 121 {
		t.Fatalf("small cloneForOwned sizes = (%d,%d) want (1,121)", OrdMapSize(sm1), OrdMapSize(smSealed))
	}
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := 0; r < 50; r++ {
				its := OrdMapItems(smSealed)
				if len(its) != 121 || its[0].Key.StrVal() != "aaaa" {
					t.Errorf("concurrent OrdMapItems mismatch: len=%d", len(its))
				}
			}
		}()
	}
	wg.Wait()
}
