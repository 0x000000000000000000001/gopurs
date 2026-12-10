package gopurs_runtime

import (
	"math"
	"sync"
	"testing"
)

func TestOrdIntBitDenseSlidingWindowOverflowAndSpill(t *testing.T) {
	type rec struct {
		a int64
		b int64
	}
	boxR := func(r rec) Value { return RecordDict2("a", "b", Int(r.a), Int(r.b)) }
	unboxR := func(v Value) rec { return rec{a: RecordGet(v, "a").IntVal, b: RecordGet(v, "b").IntVal} }

	// 1. Sliding window monotonic progression on ordIntIntBitDense (e.g. LRU ticks):
	// capacity must remain bounded (<= 256) with exact findMin/findMax/lookup/delete.
	mi := OrdMapEnterOwned(OrdMapEmptyVal)
	refI := make(map[int64]int64)
	for tick := int64(1); tick <= 3000; tick++ {
		mi = OrdMapInsertInt(tick, Int(tick*7), mi)
		refI[tick] = tick * 7
		if len(refI) > 96 {
			minK, minV, ok := OrdMapFindMinInt(mi)
			if !ok || minK != tick-96 || minV.IntVal != (tick-96)*7 {
				t.Fatalf("tick %d findMin = (%d, %d, %v), want (%d, %d, true)",
					tick, minK, minV.IntVal, ok, tick-96, (tick-96)*7)
			}
			maxK, maxV, ok2 := OrdMapFindMaxInt(mi)
			if !ok2 || maxK != tick || maxV.IntVal != tick*7 {
				t.Fatalf("tick %d findMax = (%d, %d, %v)", tick, maxK, maxV.IntVal, ok2)
			}
			mi = OrdMapDeleteInt(minK, mi)
			delete(refI, minK)
		}
	}
	omI := (*OrdMap)(mi.UnsafePtr)
	if omI.intIntDense == nil || len(omI.intIntDense.vals) > 256 {
		t.Fatalf("expected bounded intIntDense (<=256), got dense=%v", omI.intIntDense)
	}
	if OrdMapSize(mi) != 96 {
		t.Fatalf("size = %d, want 96", OrdMapSize(mi))
	}
	// Verify sorted foldlInt matches ascending key order.
	var gotSum int64
	gotSum = OrdMapFoldlInt(mi, 0, func(acc int64, v Value) int64 { return acc*3 + v.IntVal })
	var wantSum int64
	for k := int64(3000 - 95); k <= 3000; k++ {
		wantSum = wantSum*3 + refI[k]
	}
	if gotSum != wantSum {
		t.Fatalf("foldlInt = %d, want %d", gotSum, wantSum)
	}
	// Sparse key spill from intIntDense -> intIntOA preserves all keys.
	mi = OrdMapInsertInt(1_000_000, Int(42), mi)
	refI[1_000_000] = 42
	if (*OrdMap)(mi.UnsafePtr).intIntDense != nil || (*OrdMap)(mi.UnsafePtr).intIntOA == nil {
		t.Fatalf("expected spill from intIntDense to intIntOA")
	}
	for k, want := range refI {
		if got, ok := OrdMapLookupInt(k, mi); !ok || got.IntVal != want {
			t.Fatalf("post-spill lookup(%d) = (%d, %v), want (%d, true)", k, got.IntVal, ok, want)
		}
	}

	// 2. Signed int64 extreme boundaries (MinInt64 and MaxInt64) must NEVER wrap or panic.
	edge := OrdMapEnterOwned(OrdMapEmptyVal)
	edge = OrdMapInsertIntTyped(math.MaxInt64-5, rec{1, 2}, edge, boxR)
	if _, ok := OrdMapLookupIntTyped(math.MinInt64, edge, unboxR); ok {
		t.Fatal("MinInt64 must not alias MaxInt64-5 via uint64 wraparound")
	}
	edge = OrdMapInsertIntTyped(math.MaxInt64, rec{3, 4}, edge, boxR)
	if k, v, ok := OrdMapFindMaxIntTyped(edge, unboxR); !ok || k != math.MaxInt64 || v != (rec{3, 4}) {
		t.Fatalf("MaxInt64 findMax = (%d, %+v, %v)", k, v, ok)
	}
	// Inserting MinInt64 triggers spill to OA cleanly with exact keys preserved.
	edge = OrdMapInsertIntTyped(math.MinInt64, rec{5, 6}, edge, boxR)
	if (*OrdMap)(edge.UnsafePtr).typedKind != ordTypedIntOA {
		t.Fatalf("expected spill to ordTypedIntOA on MinInt64+MaxInt64, got kind=%d", (*OrdMap)(edge.UnsafePtr).typedKind)
	}
	if v, ok := OrdMapLookupIntTyped(math.MinInt64, edge, unboxR); !ok || v != (rec{5, 6}) {
		t.Fatalf("MinInt64 lookup = (%+v, %v)", v, ok)
	}
	if v, ok := OrdMapLookupIntTyped(math.MaxInt64, edge, unboxR); !ok || v != (rec{3, 4}) {
		t.Fatalf("MaxInt64 lookup = (%+v, %v)", v, ok)
	}

	// 3. Negative keys, leftward growth, empty-then-refill, clone isolation, and concurrent reads after seal.
	mt := OrdMapEnterOwned(OrdMapEmptyVal)
	for _, k := range []int64{100, 90, -5, -70, 0, 127, -64} {
		mt = OrdMapInsertIntTyped(k, rec{k, k * 2}, mt, boxR)
	}
	if (*OrdMap)(mt.UnsafePtr).typedKind != ordTypedIntBitDense {
		t.Fatalf("expected ordTypedIntBitDense, got kind=%d", (*OrdMap)(mt.UnsafePtr).typedKind)
	}
	sealed := OrdMapSealOwned(mt)
	cloned := OrdMapEnterOwned(sealed)
	cloned = OrdMapInsertIntTyped(100, rec{999, 999}, cloned, boxR)
	cloned = OrdMapDeleteInt(-70, cloned)
	if v, ok := OrdMapLookupIntTyped(100, sealed, unboxR); !ok || v.a != 100 {
		t.Fatalf("sealed map mutated through clone: %+v", v)
	}
	if k, _, ok := OrdMapFindMinIntTyped(sealed, unboxR); !ok || k != -70 {
		t.Fatalf("sealed findMin = (%d, %v), want (-70, true)", k, ok)
	}
	if k, _, ok := OrdMapFindMinIntTyped(cloned, unboxR); !ok || k != -64 {
		t.Fatalf("cloned findMin = (%d, %v), want (-64, true)", k, ok)
	}

	// Concurrent reads + boxedOrdMap() materialization under -race.
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				if v, ok := OrdMapLookupIntTyped(-5, sealed, unboxR); !ok || v.a != -5 {
					t.Errorf("concurrent lookup(-5) = (%+v, %v)", v, ok)
				}
				if ptr, v, ok := OrdMapLookupSlotIntTyped(100, sealed, unboxR); !ok || ptr != nil || v.a != 100 {
					t.Errorf("concurrent sealed lookupSlot(100) = (%v, %+v, %v)", ptr, v, ok)
				}
				items := OrdMapItemsIntTyped(sealed, unboxR)
				if len(items) != 7 || items[0].Key != -70 || items[6].Key != 127 {
					t.Errorf("concurrent items len=%d", len(items))
				}
				if rawItems := OrdMapItems(sealed); len(rawItems) != 7 {
					t.Errorf("concurrent boxed items len=%d", len(rawItems))
				}
			}
		}()
	}
	wg.Wait()
}
