package gopurs_runtime

import (
	"fmt"
	"sync"
	"testing"
)

func TestWaveLOrdMapFromStrArraySetCompactSidx(t *testing.T) {
	keys := []string{"", "a", "hot", "dot", "dog", "lot", "log", "cog", "hot", "1234567"}
	m := OrdMapFromStrArraySet(keys)
	om := (*OrdMap)(m.UnsafePtr)
	if om.strShort == nil {
		t.Fatalf("expected strShort representation for short-string set")
	}
	if om.strShort.sidx == nil || len(om.strShort.skeys) != len(keys) || len(om.strShort.sidx) != len(om.strShort.pkeys) {
		t.Fatalf("expected compact sidx storage (len(skeys)=%d want %d, len(sidx)=%d)", len(om.strShort.skeys), len(keys), len(om.strShort.sidx))
	}
	if OrdMapSize(m) != 9 {
		t.Fatalf("expected deduplicated size 9, got %d", OrdMapSize(m))
	}

	view, ok := OrdMapBorrowStrShort(m)
	if !ok {
		t.Fatalf("expected OrdMapBorrowStrShort to succeed")
	}
	for _, k := range []string{"", "a", "hot", "dot", "dog", "lot", "log", "cog", "1234567"} {
		pk := packStr7(k)
		if pk == 0 {
			t.Fatalf("packStr7(%q) failed", k)
		}
		if _, found := view.LookupPacked(pk); !found {
			t.Fatalf("LookupPacked(%q) missed on compact sidx map", k)
		}
		if !OrdMapMemberStr(k, m) {
			t.Fatalf("OrdMapMemberStr(%q) missed on compact sidx map", k)
		}
	}
	for _, miss := range []string{"hit", "cat", "zzzzzzz", "longer_than_7"} {
		if pk := packStr7(miss); pk != 0 {
			if _, found := view.LookupPacked(pk); found {
				t.Fatalf("LookupPacked(%q) unexpectedly hit", miss)
			}
		}
		if OrdMapMemberStr(miss, m) {
			t.Fatalf("OrdMapMemberStr(%q) unexpectedly hit", miss)
		}
	}

	// Concurrent reads and AsOrdMap materialization under -race must stay safe.
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 40; i++ {
				if !OrdMapMemberStr("cog", m) {
					t.Errorf("concurrent member miss for cog")
				}
				if AsOrdMap(m).Size() != 9 {
					t.Errorf("concurrent AsOrdMap size mismatch")
				}
			}
		}()
	}
	wg.Wait()

	// Mutation on cloned/owned copy must materialize skeys cleanly without corrupting m.
	m2 := OrdMapInsertStr("new", Value{}, m)
	if OrdMapMemberStr("new", m) {
		t.Fatalf("persistent original map m mutated by insert on m2")
	}
	if !OrdMapMemberStr("new", m2) || OrdMapSize(m2) != 10 {
		t.Fatalf("insert on compact sidx map failed: size=%d", OrdMapSize(m2))
	}
	m3 := OrdMapDeleteStr("hot", m2)
	if OrdMapMemberStr("hot", m3) || !OrdMapMemberStr("hot", m) {
		t.Fatalf("delete on materialized copy failed")
	}
	// Inserting a >7B key must upgrade cleanly to general string map.
	m4 := OrdMapInsertStr("overflow_key_8plus", Int(42), m3)
	if v, found := OrdMapLookupStr("overflow_key_8plus", m4); !found || v.IntVal != 42 {
		t.Fatalf("upgrade to >7B key failed: found=%v v=%v", found, v)
	}
	if !OrdMapMemberStr("1234567", m4) || OrdMapSize(m4) != 10 {
		t.Fatalf("post-upgrade integrity failed: size=%d", OrdMapSize(m4))
	}
}

func TestWaveLOrdTupleISOAPackedSlotsAndSort(t *testing.T) {
	boxKey := func(k0 int64, k1 string) Value {
		return RecordDict2("k0", "k1", Int(k0), Str(k1))
	}
	extractKey := func(v Value) (int64, string) {
		return RecordGet(v, "k0").IntVal, RecordGet(v, "k1").StrVal()
	}

	m := OrdMapEnterOwned(OrdMapEmptyVal)
	// Insert 320 entries to exercise 4x growth (16 -> 64 -> 256 -> 512) and packed 64-bit hash tags.
	for i := int64(319); i >= 0; i-- {
		k0 := i % 17
		k1 := fmt.Sprintf("k%03d", i)
		m = OrdMapInsertTupleIntStr(k0, k1, boxKey(k0, k1), Int(i*10+3), m, extractKey)
	}
	if OrdMapSize(m) != 320 {
		t.Fatalf("expected size 320, got %d", OrdMapSize(m))
	}
	for i := int64(0); i < 320; i++ {
		k0 := i % 17
		k1 := fmt.Sprintf("k%03d", i)
		v, ok := OrdMapLookupTupleIntStr(k0, k1, m, extractKey)
		if !ok || v.IntVal != i*10+3 {
			t.Fatalf("lookup (%d,%q) = (%v,%v), want %d", k0, k1, v, ok, i*10+3)
		}
	}
	// Delete every 3rd key (creates tombstones), verify misses, then re-insert half.
	for i := int64(0); i < 320; i += 3 {
		k0 := i % 17
		k1 := fmt.Sprintf("k%03d", i)
		m = OrdMapDeleteTupleIntStr(k0, k1, boxKey(k0, k1), m, extractKey)
	}
	for i := int64(0); i < 320; i++ {
		_, ok := OrdMapLookupTupleIntStr(i%17, fmt.Sprintf("k%03d", i), m, extractKey)
		want := (i % 3) != 0
		if ok != want {
			t.Fatalf("post-delete lookup i=%d ok=%v want %v", i, ok, want)
		}
	}
	for i := int64(0); i < 320; i += 6 {
		k0 := i % 17
		k1 := fmt.Sprintf("k%03d", i)
		m = OrdMapInsertTupleIntStr(k0, k1, boxKey(k0, k1), Int(i*100), m, extractKey)
	}
	// Filter keeping only even values (exercises ordmap_bulk.go tupleIS 64-bit slot rebuild).
	sealed := OrdMapSealOwned(m)
	filtered := OrdMapFilterWithKey(sealed, func(_ Value, v Value) bool { return v.IntVal%2 == 0 })
	// Verify sorted iteration via OrdMapKeys (exercises sortOrdTupleISPkey).
	keys := OrdMapKeys(filtered)
	if len(keys) == 0 {
		t.Fatalf("expected non-empty filtered tupleIS map")
	}
	for idx := 1; idx < len(keys); idx++ {
		pk0, pk1 := extractKey(keys[idx-1])
		ck0, ck1 := extractKey(keys[idx])
		if pk0 > ck0 || (pk0 == ck0 && pk1 >= ck1) {
			t.Fatalf("tupleIS keys not strictly sorted at %d: (%d,%q) >= (%d,%q)", idx, pk0, pk1, ck0, ck1)
		}
	}
}

func TestWaveLOrdTupleIITypedGrowthAndSlotPtr(t *testing.T) {
	type cell struct {
		a int64
		b int64
	}
	boxKey := func(k0, k1 int64) Value {
		return RecordDict2("k0", "k1", Int(k0), Int(k1))
	}
	extractKey := func(v Value) (int64, int64) {
		return RecordGet(v, "k0").IntVal, RecordGet(v, "k1").IntVal
	}
	boxC := func(c cell) Value { return Int(c.a*1000 + c.b) }
	unboxC := func(v Value) cell { return cell{a: v.IntVal / 1000, b: v.IntVal % 1000} }

	m := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := int64(0); i < 300; i++ {
		m = OrdMapInsertTupleIntIntTyped(i/10, i%10, cell{a: i, b: i + 1}, m, boxKey, extractKey, boxC)
	}
	if OrdMapSize(m) != 300 {
		t.Fatalf("expected size 300, got %d", OrdMapSize(m))
	}
	// Mutate via inlined lookupPtr slot pointer on owned map.
	ptr, mut, st := OrdMapLookupSlotTupleIntIntPtr[cell](12, 7, m)
	if st != 1 || !mut || ptr == nil || ptr.a != 127 {
		t.Fatalf("slot ptr hit mismatch: st=%d mut=%v ptr=%v", st, mut, ptr)
	}
	ptr.b = 999
	got, ok := OrdMapLookupTupleIntIntTyped(12, 7, m, extractKey, unboxC)
	if !ok || got.a != 127 || got.b != 999 {
		t.Fatalf("post-mutation lookup mismatch: got=%+v ok=%v", got, ok)
	}
	if p, _, st := OrdMapLookupSlotTupleIntIntPtr[cell](999, 999, m); st != 0 || p != nil {
		t.Fatalf("expected miss for (999,999), got st=%d p=%v", st, p)
	}
	sealed := OrdMapSealOwned(m)
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 40; i++ {
				p, mutS, stS := OrdMapLookupSlotTupleIntIntPtr[cell](12, 7, sealed)
				if stS != 1 || mutS || p == nil || p.b != 999 {
					t.Errorf("sealed slot ptr mismatch: st=%d mut=%v p=%v", stS, mutS, p)
				}
			}
		}()
	}
	wg.Wait()
}

func TestWaveLAppendGrowSmallStructCap4(t *testing.T) {
	type order32 struct {
		id, price, qty, side int64
	}
	type big40 struct {
		a, b, c, d, e int64
	}
	s32 := AppendGrow([]order32(nil), order32{id: 1})
	if len(s32) != 1 || cap(s32) != 4 {
		t.Fatalf("32B struct AppendGrow expected len=1 cap=4, got len=%d cap=%d", len(s32), cap(s32))
	}
	s40 := AppendGrow([]big40(nil), big40{a: 1})
	if len(s40) != 1 || cap(s40) != 1 {
		t.Fatalf("40B struct AppendGrow expected len=1 cap=1, got len=%d cap=%d", len(s40), cap(s40))
	}
}
