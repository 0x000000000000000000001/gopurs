package gopurs_runtime

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestOrdStrShortTypedAndSpill(t *testing.T) {
	type rec struct {
		count int64
		total int64
	}
	var boxCalls, unboxCalls atomic.Int64
	boxR := func(r rec) Value {
		boxCalls.Add(1)
		return Int(r.count*100000 + r.total)
	}
	unboxR := func(v Value) rec {
		unboxCalls.Add(1)
		return rec{count: v.IntVal / 100000, total: v.IntVal % 100000}
	}

	m := OrdMapEnterOwned(OrdMapEmptyVal)
	shortKeys := []string{"", "a", "books", "food", "tech", "home", "music", "games", "tools", "sport", "1234567"}
	for i, k := range shortKeys {
		m = OrdMapInsertStrTyped(k, rec{count: int64(i + 1), total: int64((i + 1) * 10)}, m, boxR)
	}
	om := (*OrdMap)(m.UnsafePtr)
	if om.typedKind != ordTypedStrShort {
		t.Fatalf("expected ordTypedStrShort, got %d", om.typedKind)
	}
	// Zero-copy slot-ptr mutation on owned short-str map
	ptr, mut, st := OrdMapLookupSlotStrPtr[rec]("books", m)
	if st != 1 || !mut || ptr == nil || ptr.total != 30 {
		t.Fatalf("slot ptr hit mismatch: st=%d mut=%v ptr=%v", st, mut, ptr)
	}
	ptr.total = 999
	if got, ok := OrdMapLookupStrTyped("books", m, unboxR); !ok || got.total != 999 {
		t.Fatalf("expected mutated total 999, got %+v ok=%v", got, ok)
	}
	// Miss on short and >7B key
	if p, _, st := OrdMapLookupSlotStrPtr[rec]("missing", m); st != 0 || p != nil {
		t.Fatalf("expected miss for missing, got st=%d p=%v", st, p)
	}
	if p, _, st := OrdMapLookupSlotStrPtr[rec]("longer_than_7", m); st != 0 || p != nil {
		t.Fatalf("expected miss for >7B key, got st=%d p=%v", st, p)
	}
	// Delete + backward-shift
	m = OrdMapDeleteStr("food", m)
	if OrdMapMemberStr("food", m) || OrdMapSize(m) != int64(len(shortKeys)-1) {
		t.Fatalf("delete food failed: member=%v size=%d", OrdMapMemberStr("food", m), OrdMapSize(m))
	}
	// Items sorted order via Fill & Alloc & Values
	var buf [16]OrdMapTypedStrItem[rec]
	n := OrdMapItemsStrTypedFill(m, buf[:])
	if n != len(shortKeys)-1 {
		t.Fatalf("Fill len=%d want %d", n, len(shortKeys)-1)
	}
	for i := 1; i < n; i++ {
		if buf[i-1].Key >= buf[i].Key {
			t.Fatalf("Fill not strictly sorted at %d: %q >= %q", i, buf[i-1].Key, buf[i].Key)
		}
	}
	vals := OrdMapValuesTyped(m, unboxR)
	if len(vals) != n {
		t.Fatalf("Values len=%d want %d", len(vals), n)
	}
	if boxCalls.Load() != 0 || unboxCalls.Load() != 0 {
		t.Fatalf("expected 0 box/unbox before materialization, got %d/%d", boxCalls.Load(), unboxCalls.Load())
	}

	// Seal + concurrent reads & AsOrdMap materialization under -race
	sealed := OrdMapSealOwned(m)
	pSealed, mutSealed, stSealed := OrdMapLookupSlotStrPtr[rec]("books", sealed)
	if stSealed != 1 || mutSealed || pSealed == nil || pSealed.total != 999 {
		t.Fatalf("sealed slot ptr mismatch: st=%d mut=%v p=%v", stSealed, mutSealed, pSealed)
	}
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				if v, ok := OrdMapLookupStr("books", sealed); !ok || v.IntVal != 300999 {
					t.Errorf("concurrent lookup mismatch: %v %v", v, ok)
				}
				if AsOrdMap(sealed).Size() != len(shortKeys)-1 {
					t.Errorf("concurrent AsOrdMap size mismatch")
				}
			}
		}()
	}
	wg.Wait()

	// Clone isolation + spill on >7B key to ordStrTypedOA
	m2 := OrdMapEnterOwned(sealed)
	m2 = OrdMapInsertStrTyped("long_key_triggers_spill", rec{count: 42, total: 420}, m2, boxR)
	om2 := (*OrdMap)(m2.UnsafePtr)
	if om2.typedKind != ordTypedStrOA {
		t.Fatalf("expected spill to ordTypedStrOA, got %d", om2.typedKind)
	}
	if p2, mut2, st2 := OrdMapLookupSlotStrPtr[rec]("long_key_triggers_spill", m2); st2 != 1 || !mut2 || p2 == nil || p2.total != 420 {
		t.Fatalf("post-spill slot ptr mismatch: st=%d mut=%v p=%v", st2, mut2, p2)
	}
	if OrdMapMemberStr("long_key_triggers_spill", sealed) {
		t.Fatal("spill mutated sealed snapshot")
	}
}

func TestOrdMapLookupSlotPtrAllTiersAndPackedInsert(t *testing.T) {
	type pair struct{ a, b int64 }
	boxP := func(p pair) Value { return Int(p.a*1000 + p.b) }
	boxK := func(a, b int64) Value { return Int(a*1000 + b) }
	extK := func(v Value) (int64, int64) { return v.IntVal / 1000, v.IntVal % 1000 }

	// 1. Int tiers: bitDense, OA (sparse spill), dense (builder), boxed fallback
	mi := OrdMapEnterOwned(OrdMapEmptyVal)
	mi = OrdMapInsertIntTyped(10, pair{1, 2}, mi, boxP)
	if p, mut, st := OrdMapLookupSlotIntPtr[pair](10, mi); st != 1 || !mut || p == nil || p.b != 2 {
		t.Fatalf("bitDense slot ptr mismatch: st=%d mut=%v p=%v", st, mut, p)
	}
	mi = OrdMapInsertIntTyped(100000, pair{3, 4}, mi, boxP)
	if p, mut, st := OrdMapLookupSlotIntPtr[pair](100000, mi); st != 1 || !mut || p == nil || p.b != 4 {
		t.Fatalf("OA slot ptr mismatch: st=%d mut=%v p=%v", st, mut, p)
	}
	// Boxed map returns status 2
	mb := OrdMapInsertInt(7, Int(77), OrdMapEmptyVal)
	if p, mut, st := OrdMapLookupSlotIntPtr[pair](7, mb); st != 2 || mut || p != nil {
		t.Fatalf("boxed map expected status 2, got st=%d mut=%v p=%v", st, mut, p)
	}

	// 2. TupleII typed slot ptr
	mt := OrdMapEnterOwned(OrdMapEmptyVal)
	mt = OrdMapInsertTupleIntIntTyped(0, 0, pair{9, 9}, mt, boxK, extK, boxP)
	mt = OrdMapInsertTupleIntIntTyped(3, 5, pair{3, 5}, mt, boxK, extK, boxP)
	if p, mut, st := OrdMapLookupSlotTupleIntIntPtr[pair](0, 0, mt); st != 1 || !mut || p == nil || p.a != 9 {
		t.Fatalf("tupleII (0,0) slot ptr mismatch")
	}
	if p, mut, st := OrdMapLookupSlotTupleIntIntPtr[pair](3, 5, mt); st != 1 || !mut || p == nil || p.b != 5 {
		t.Fatalf("tupleII (3,5) slot ptr mismatch")
	}
	if p, _, st := OrdMapLookupSlotTupleIntIntPtr[pair](9, 9, mt); st != 0 || p != nil {
		t.Fatalf("tupleII miss mismatch: st=%d", st)
	}

	// 3. OrdTupleIIOAMap noscan intSlots + upgrade to boxed
	ti := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := int64(0); i < 80; i++ {
		ti = OrdMapInsertTupleIntIntLazy(i/10, i%10, Int(i*7), ti, boxK, extK)
	}
	omTI := (*OrdMap)(ti.UnsafePtr)
	if omTI.tupleIIOA == nil || omTI.tupleIIOA.intSlots == nil {
		t.Fatalf("expected noscan intSlots on tupleIIOA")
	}
	for i := int64(0); i < 40; i++ {
		ti = OrdMapDeleteTupleIntInt(i/10, i%10, ti, extK)
	}
	if v, ok := OrdMapLookupTupleIntInt(5, 5, ti, extK); !ok || v.IntVal != 55*7 {
		t.Fatalf("tupleII intSlots lookup mismatch: %v %v", v, ok)
	}
	// Sealed FindMin / FindMax without sorting
	tiSealed := OrdMapSealOwned(ti)
	mk, mv, ok := OrdMapFindMin(tiSealed)
	if !ok || mk.IntVal != 4000 || mv.IntVal != 40*7 {
		t.Fatalf("tupleII intSlots FindMin mismatch: k=%v v=%v ok=%v", mk, mv, ok)
	}
	xk, xv, ok := OrdMapFindMax(tiSealed)
	if !ok || xk.IntVal != 7009 || xv.IntVal != 79*7 {
		t.Fatalf("tupleII intSlots FindMax mismatch: k=%v v=%v ok=%v", xk, xv, ok)
	}
	// Upgrade to boxed on non-Int value
	ti2 := OrdMapEnterOwned(tiSealed)
	ti2 = OrdMapInsertTupleIntIntLazy(9, 9, Str("hello"), ti2, boxK, extK)
	if v, ok := OrdMapLookupTupleIntInt(9, 9, ti2, extK); !ok || v.StrVal() != "hello" {
		t.Fatalf("tupleII upgrade lookup mismatch: %v %v", v, ok)
	}
	if v, ok := OrdMapLookupTupleIntInt(5, 5, ti2, extK); !ok || v.IntVal != 55*7 {
		t.Fatalf("tupleII upgrade preserved int mismatch: %v %v", v, ok)
	}

	// 4. OrdMapInsertPackedStrIntIfAbsent (owned + rehash + duplicate + fallback)
	ms := OrdMapEnterOwned(OrdMapInsertStr("aaaa", Int(0), OrdMapEmptyVal))
	for i := 0; i < 120; i++ {
		k := fmt.Sprintf("w%03d", i)
		pk := packStr7(k)
		var inserted bool
		ms, inserted = OrdMapInsertPackedStrIntIfAbsent(pk, int64(i+1), ms)
		if !inserted {
			t.Fatalf("expected insert for %q", k)
		}
		ms, inserted = OrdMapInsertPackedStrIntIfAbsent(pk, int64(999), ms)
		if inserted {
			t.Fatalf("expected duplicate reject for %q", k)
		}
	}
	if v, ok := OrdMapLookupStr("w077", ms); !ok || v.IntVal != 78 {
		t.Fatalf("packed insert lookup mismatch: %v %v", v, ok)
	}
}
