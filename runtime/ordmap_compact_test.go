package gopurs_runtime

import (
	"slices"
	"sync"
	"testing"
)

func TestOrdMapCompactShortStringSetAndMap(t *testing.T) {
	// Test all short key lengths 0..7 including NUL bytes and empty string.
	keys := []string{
		"", "\x00", "a", "a\x00", "a\x00\x00", "a\x00b", "aa", "ab",
		"abc", "abcd", "abcde", "abcdef", "abcdefg", "aaaaaa\x00", "aaaaaaa",
	}
	setVal := OrdMapFromStrArraySet(append(append([]string(nil), keys...), "a", "abcd", ""))
	if OrdMapSize(setVal) != int64(len(keys)) {
		t.Fatalf("set size = %d, want %d", OrdMapSize(setVal), len(keys))
	}
	om := (*OrdMap)(setVal.UnsafePtr)
	if om.strShort == nil {
		t.Fatal("expected short-string set to use strShort representation")
	}
	for _, k := range keys {
		if !OrdMapMemberStr(k, setVal) {
			t.Fatalf("missing key %q in short set", k)
		}
	}
	for _, absent := range []string{"z", "abcdefgh", "a\x00c", "abcdefh"} {
		if OrdMapMemberStr(absent, setVal) {
			t.Fatalf("unexpected key %q in short set", absent)
		}
	}
	// OrdMapMemberStr2Key / OrdMapMemberStr3Key on short set
	if got, ok := OrdMapMemberStr2Key("ab", "cd", setVal); !ok || got != "abcd" {
		t.Fatalf("Str2Key(ab, cd) = (%q, %v), want (abcd, true)", got, ok)
	}
	if got, ok := OrdMapMemberStr3Key("a", "bc", "defg", setVal); !ok || got != "abcdefg" {
		t.Fatalf("Str3Key(a, bc, defg) = (%q, %v), want (abcdefg, true)", got, ok)
	}
	if _, ok := OrdMapMemberStr3Key("abcd", "e", "fgh", setVal); ok {
		t.Fatal("Str3Key > 7 bytes must miss short set")
	}

	// Test owned String -> Int map (intSlots fast path), exact sorted fold order,
	// delete churn, insertIfAbsent, and spill to boxed/long keys.
	m := OrdMapEnterOwned(OrdMapEmptyVal)
	for i, k := range keys {
		var inserted bool
		m, inserted = OrdMapInsertStrIfAbsent(k, Int(int64(i+1)), m)
		if !inserted {
			t.Fatalf("expected insertIfAbsent(%q) to insert", k)
		}
		m, inserted = OrdMapInsertStrIfAbsent(k, Int(999), m)
		if inserted {
			t.Fatalf("expected duplicate insertIfAbsent(%q) to return false", k)
		}
	}
	om = (*OrdMap)(m.UnsafePtr)
	if om.strShort == nil || om.strShort.intSlots == nil {
		t.Fatal("expected String->Int map with len<=7 keys to use strShort intSlots")
	}
	// Verify OrdMapFoldlInt visits keys in exact Go lexicographical order.
	sortedKeys := append([]string(nil), keys...)
	slices.Sort(sortedKeys)
	wantByKey := make(map[string]int64, len(keys))
	for i, k := range keys {
		wantByKey[k] = int64(i + 1)
	}
	var gotOrder []int64
	OrdMapFoldlInt(m, 0, func(acc int64, v Value) int64 {
		gotOrder = append(gotOrder, v.IntVal)
		return acc + v.IntVal
	})
	if len(gotOrder) != len(sortedKeys) {
		t.Fatalf("fold visited %d items, want %d", len(gotOrder), len(sortedKeys))
	}
	for i, k := range sortedKeys {
		if gotOrder[i] != wantByKey[k] {
			t.Fatalf("fold order[%d] for %q: got val %d, want %d", i, k, gotOrder[i], wantByKey[k])
		}
	}

	// Delete and re-insert keys in short intSlots mode.
	m = OrdMapDeleteStr("a\x00", m)
	if OrdMapMemberStr("a\x00", m) {
		t.Fatal("deleted key a\\x00 still present")
	}
	m = OrdMapInsertStr("a\x00", Int(77), m)
	if v, ok := OrdMapLookupStr("a\x00", m); !ok || v.IntVal != 77 {
		t.Fatalf("re-inserted a\\x00 = (%d, %v), want (77, true)", v.IntVal, ok)
	}

	// Concurrent sealed reads + materialization under -race.
	sealed := OrdMapSealOwned(m)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, k := range keys {
				if !OrdMapMemberStr(k, sealed) {
					t.Errorf("concurrent member(%q) = false", k)
				}
			}
			items := OrdMapItems(sealed)
			if len(items) != len(keys) {
				t.Errorf("concurrent OrdMapItems len = %d, want %d", len(items), len(keys))
			}
		}()
	}
	wg.Wait()

	// Spill on > 7 byte key and non-Int value.
	m2 := OrdMapEnterOwned(sealed)
	m2 = OrdMapInsertStr("long_key_exceeds_7", Int(555), m2)
	if v, ok := OrdMapLookupStr("long_key_exceeds_7", m2); !ok || v.IntVal != 555 {
		t.Fatalf("long key lookup = (%d, %v), want (555, true)", v.IntVal, ok)
	}
	if v, ok := OrdMapLookupStr("abcdefg", m2); !ok || v.IntVal != wantByKey["abcdefg"] {
		t.Fatalf("post-spill short key lookup = (%d, %v), want (%d, true)", v.IntVal, ok, wantByKey["abcdefg"])
	}
	m3 := OrdMapEnterOwned(OrdMapEmptyVal)
	m3 = OrdMapInsertStr("x", Int(1), m3)
	m3 = OrdMapInsertStr("y", Str("non-int"), m3)
	if v, ok := OrdMapLookupStr("x", m3); !ok || v.IntVal != 1 {
		t.Fatalf("post-box-upgrade x = (%d, %v), want (1, true)", v.IntVal, ok)
	}
	if v, ok := OrdMapLookupStr("y", m3); !ok || v.StrVal() != "non-int" {
		t.Fatalf("post-box-upgrade y = (%q, %v), want (non-int, true)", v.StrVal(), ok)
	}
}

func TestOrdMapCompactIntIntZeroKeyAndSpill(t *testing.T) {
	m := OrdMapEnterOwned(OrdMapEmptyVal)
	for _, k := range []int64{-5, 0, 1, 42, -100} {
		m = OrdMapInsertInt(k, Int(k*3+1), m)
	}
	if v, ok := OrdMapLookupInt(0, m); !ok || v.IntVal != 1 {
		t.Fatalf("zero key lookup = (%d, %v), want (1, true)", v.IntVal, ok)
	}
	m = OrdMapInsertInt(0, Int(99), m)
	if v, ok := OrdMapLookupInt(0, m); !ok || v.IntVal != 99 {
		t.Fatalf("zero key update = (%d, %v), want (99, true)", v.IntVal, ok)
	}
	var got []int64
	OrdMapFoldlInt(m, 0, func(acc int64, v Value) int64 {
		got = append(got, v.IntVal)
		return acc + v.IntVal
	})
	want := []int64{-299, -14, 99, 4, 127}
	if !slices.Equal(got, want) {
		t.Fatalf("intIntOA foldlInt = %v, want %v", got, want)
	}
	m = OrdMapDeleteInt(0, m)
	if _, ok := OrdMapLookupInt(0, m); ok {
		t.Fatal("deleted key 0 still present")
	}
	if OrdMapSize(m) != 4 {
		t.Fatalf("size after deleting 0 = %d, want 4", OrdMapSize(m))
	}
	// Spill to boxed ordIntOAMap on non-Int value.
	m = OrdMapInsertInt(7, Str("hello"), m)
	if v, ok := OrdMapLookupInt(7, m); !ok || v.StrVal() != "hello" {
		t.Fatalf("spilled Str value = (%q, %v), want (hello, true)", v.StrVal(), ok)
	}
	if v, ok := OrdMapLookupInt(42, m); !ok || v.IntVal != 127 {
		t.Fatalf("post-spill key 42 = (%d, %v), want (127, true)", v.IntVal, ok)
	}
}

func TestOrdMapDenseIntTypedAndTupleIIZeroKey(t *testing.T) {
	boxInt := func(x int64) Value { return Int(x) }
	unboxInt := func(v Value) int64 { return v.IntVal }
	tx := OrdMapBeginIntTyped[int64](OrdMapEmptyVal, 10, boxInt)
	for i := int64(-2); i < 8; i++ {
		tx.Insert(i, i*10)
	}
	m := tx.Finish()
	om := (*OrdMap)(m.UnsafePtr)
	if _, ok := om.typedOA.(*ordIntTypedDense[int64]); !ok {
		t.Fatalf("expected contiguous OrdMapBeginIntTyped to produce ordIntTypedDense, got %T", om.typedOA)
	}
	for i := int64(-2); i < 8; i++ {
		if v, ok := OrdMapLookupIntTyped(i, m, unboxInt); !ok || v != i*10 {
			t.Fatalf("dense lookup(%d) = (%d, %v)", i, v, ok)
		}
	}
	if k, v, ok := OrdMapFindMinIntTyped(m, unboxInt); !ok || k != -2 || v != -20 {
		t.Fatalf("dense findMin = (%d, %d, %v)", k, v, ok)
	}
	if k, v, ok := OrdMapFindMaxIntTyped(m, unboxInt); !ok || k != 7 || v != 70 {
		t.Fatalf("dense findMax = (%d, %d, %v)", k, v, ok)
	}
	// Owned interior delete must spill cleanly from dense to ordIntTypedOA.
	owned := OrdMapEnterOwned(m)
	owned = OrdMapDeleteInt(3, owned)
	if _, ok := OrdMapLookupIntTyped(3, owned, unboxInt); ok {
		t.Fatal("deleted interior key 3 still present")
	}
	if OrdMapSize(owned) != 9 {
		t.Fatalf("size after interior delete = %d, want 9", OrdMapSize(owned))
	}
	if v, ok := OrdMapLookupIntTyped(7, owned, unboxInt); !ok || v != 70 {
		t.Fatalf("lookup(7) after interior delete = (%d, %v)", v, ok)
	}
	// Sealed source map must remain untouched.
	if v, ok := OrdMapLookupIntTyped(3, m, unboxInt); !ok || v != 30 {
		t.Fatalf("sealed source map was mutated: lookup(3) = (%d, %v)", v, ok)
	}

	// Tuple(Int, Int) typed OA with (0, 0) key.
	boxKey := func(a, b int64) Value { return Int(a*1000 + b) }
	extract := func(v Value) (int64, int64) { return v.IntVal / 1000, v.IntVal % 1000 }
	tm := OrdMapEnterOwned(OrdMapEmptyVal)
	tm = OrdMapInsertTupleIntIntTyped(0, 0, int64(111), tm, boxKey, extract, boxInt)
	tm = OrdMapInsertTupleIntIntTyped(-1, 5, int64(222), tm, boxKey, extract, boxInt)
	tm = OrdMapInsertTupleIntIntTyped(0, 1, int64(333), tm, boxKey, extract, boxInt)
	if ptr, v, ok := OrdMapLookupSlotTupleIntIntTyped(0, 0, tm, extract, unboxInt); !ok || v != 111 || ptr == nil {
		t.Fatalf("tupleII lookupSlot(0,0) = (%v, %d, %v)", ptr, v, ok)
	} else {
		*ptr = 444
	}
	vals := OrdMapValuesTyped(tm, unboxInt)
	if !slices.Equal(vals, []int64{222, 444, 333}) {
		t.Fatalf("tupleII values = %v, want [222 444 333]", vals)
	}
	tm = OrdMapDeleteTupleIntInt(0, 0, tm, extract)
	if _, ok := OrdMapLookupTupleIntIntTyped(0, 0, tm, extract, unboxInt); ok {
		t.Fatal("deleted tupleII (0,0) still present")
	}
}

func TestOrdStrTinyIntPersistentTier(t *testing.T) {
	// Persistent 1..8 entries with <= 7B keys and Int values stay in TypeOrdMapTinyStrInt.
	m1 := OrdMapInsertStr("x", Int(10), OrdMapEmptyVal)
	if m1.Type != TypeOrdMapTinyStrInt || OrdMapSize(m1) != 1 || OrdMapIsEmpty(m1) {
		t.Fatalf("m1 type=%d size=%d empty=%v", m1.Type, OrdMapSize(m1), OrdMapIsEmpty(m1))
	}
	m2 := OrdMapInsertStr("y", Int(20), m1)
	m3 := OrdMapInsertStr("z", Int(30), m2)
	// Head overwrite and deep shadowing must preserve older persistent snapshots.
	m3Head := OrdMapInsertStr("z", Int(300), m3)
	m3Deep := OrdMapInsertStr("x", Int(100), m3)
	if m3Head.Type != TypeOrdMapTinyStrInt || OrdMapSize(m3Head) != 3 {
		t.Fatalf("m3Head type=%d size=%d", m3Head.Type, OrdMapSize(m3Head))
	}
	if m3Deep.Type != TypeOrdMapTinyStrInt || OrdMapSize(m3Deep) != 3 {
		t.Fatalf("m3Deep type=%d size=%d", m3Deep.Type, OrdMapSize(m3Deep))
	}
	if v, ok := OrdMapLookupStr("x", m3); !ok || v.IntVal != 10 {
		t.Fatalf("m3 snapshot mutated: x=(%v, %v)", v, ok)
	}
	if v, ok := OrdMapLookupStr("x", m3Deep); !ok || v.IntVal != 100 {
		t.Fatalf("m3Deep shadowed x=(%v, %v)", v, ok)
	}
	if v, ok := OrdMapLookupStr("z", m3Head); !ok || v.IntVal != 300 {
		t.Fatalf("m3Head updated z=(%v, %v)", v, ok)
	}
	if !OrdMapMemberStr("y", m3Deep) || OrdMapMemberStr("missing", m3Deep) || OrdMapMemberStr("toolongkey", m3Deep) {
		t.Fatalf("OrdMapMemberStr mismatch on tiny map")
	}

	// Verify canonical sorted ordering on materialization (OrdMapItems / OrdMapFoldlInt).
	items := OrdMapItems(m3Deep)
	if len(items) != 3 || items[0].Key.StrVal() != "x" || items[0].Val.IntVal != 100 || items[1].Key.StrVal() != "y" || items[2].Key.StrVal() != "z" {
		t.Fatalf("materialized items = %+v", items)
	}
	sum := OrdMapFoldlInt(m3Deep, 0, func(acc int64, v Value) int64 { return acc + v.IntVal })
	if sum != 150 {
		t.Fatalf("OrdMapFoldlInt = %d, want 150", sum)
	}

	// Growing past 8 entries promotes seamlessly to TypeOrdMapStrTree.
	m := OrdMapEmptyVal
	keys := []string{"k1", "k2", "k3", "k4", "k5", "k6", "k7", "k8", "k9"}
	for i, k := range keys {
		m = OrdMapInsertStr(k, Int(int64(i+1)), m)
		if i < 8 && m.Type != TypeOrdMapTinyStrInt {
			t.Fatalf("entry %d promoted early: type=%d", i+1, m.Type)
		}
	}
	if m.Type != TypeOrdMapStrTree || OrdMapSize(m) != 9 {
		t.Fatalf("9th entry type=%d size=%d", m.Type, OrdMapSize(m))
	}
	for i, k := range keys {
		if v, ok := OrdMapLookupStr(k, m); !ok || v.IntVal != int64(i+1) {
			t.Fatalf("promoted lookup(%q) = (%v, %v)", k, v, ok)
		}
	}

	// Non-Int value, >7B key, Delete, EnterOwned, and OrdMapStrTx.UnionStr all promote cleanly.
	mStrVal := OrdMapInsertStr("a", Str("hello"), m2)
	if mStrVal.Type != TypeOrdMapStrTree || OrdMapSize(mStrVal) != 3 {
		t.Fatalf("non-Int promotion failed: type=%d size=%d", mStrVal.Type, OrdMapSize(mStrVal))
	}
	mLongKey := OrdMapInsertStr("abcdefgh", Int(99), m2)
	if mLongKey.Type != TypeOrdMapStrTree || OrdMapSize(mLongKey) != 3 {
		t.Fatalf("long-key promotion failed: type=%d size=%d", mLongKey.Type, OrdMapSize(mLongKey))
	}
	mDel := OrdMapDeleteStr("x", m3)
	if OrdMapSize(mDel) != 2 || OrdMapMemberStr("x", mDel) || !OrdMapMemberStr("y", mDel) {
		t.Fatalf("delete on tiny map failed: size=%d", OrdMapSize(mDel))
	}
	owned := OrdMapEnterOwned(m2)
	owned = OrdMapInsertStr("w", Int(40), owned)
	sealed := OrdMapSealOwned(owned)
	if OrdMapSize(sealed) != 3 || OrdMapSize(m2) != 2 {
		t.Fatalf("enterOwned on tiny map failed: sealed=%d orig=%d", OrdMapSize(sealed), OrdMapSize(m2))
	}
	tx := OrdMapBeginStr(OrdMapEmptyVal)
	tx.UnionStr(m3)
	tx.UnionWithStrIntAdd(m2)
	uRes := tx.Finish()
	if v, ok := OrdMapLookupStr("x", uRes); !ok || v.IntVal != 20 {
		t.Fatalf("UnionWithStrIntAdd(tiny) x=(%v, %v), want 20", v, ok)
	}
}

func TestOrdStrShortViewAndPrep3(t *testing.T) {
	words := []string{"cold", "cord", "card", "ward", "warm", "a", "abcdefg"}
	set := OrdMapFromStrArraySet(words)
	view, ok := OrdMapBorrowStrShort(set)
	if !ok {
		t.Fatal("OrdMapBorrowStrShort failed on immutable strShort set")
	}
	// Owned map must fail closed (cannot borrow read-only view across mutation).
	owned := OrdMapEnterOwned(set)
	if _, okOwned := OrdMapBorrowStrShort(owned); okOwned {
		t.Fatal("OrdMapBorrowStrShort must fail closed on owned map")
	}

	// Test every split position (pre, mid, suf) on 4-byte, 1-byte, and 7-byte words.
	for _, w := range words {
		for pos := 0; pos < len(w); pos++ {
			pre, mid, suf := w[:pos], w[pos:pos+1], w[pos+1:]
			basePk, sh, pok := OrdStrShortPrep3(pre, suf)
			if !pok {
				t.Fatalf("OrdStrShortPrep3(%q, %q) failed", pre, suf)
			}
			got, hit := view.LookupPacked(basePk | (uint64(mid[0]) << sh))
			if !hit || got != w {
				t.Fatalf("LookupPacked(%q+%q+%q) = (%q, %v), want (%q, true)", pre, mid, suf, got, hit, w)
			}
		}
	}
	// Miss check
	basePk, sh, pok := OrdStrShortPrep3("co", "d")
	if !pok {
		t.Fatal("OrdStrShortPrep3(co, d) failed")
	}
	if _, hit := view.LookupPacked(basePk | (uint64('z') << sh)); hit {
		t.Fatal("LookupPacked false positive for cozd")
	}
	// > 7 byte total must fail closed.
	if _, _, pokLong := OrdStrShortPrep3("abcd", "efg"); pokLong {
		t.Fatal("OrdStrShortPrep3 must reject total len > 7")
	}
}

func TestOrdIntTypedKindAndAdaptiveBTreePromotion(t *testing.T) {
	box := func(v int64) Value { return Int(v) }
	unbox := func(v Value) int64 { return v.IntVal }

	// 1. Dense typed map (OrdMapBeginIntTyped -> Finish) sets typedKind = ordTypedIntDense.
	tx := OrdMapBeginIntTyped(OrdMapEmptyVal, 16, box)
	for k := int64(10); k < 26; k++ {
		tx.Insert(k, k*3)
	}
	dense := tx.Finish()
	if om := (*OrdMap)(dense.UnsafePtr); om.typedKind != ordTypedIntDense {
		t.Fatalf("dense typedKind = %d, want %d", om.typedKind, ordTypedIntDense)
	}
	if v, ok := OrdMapLookupIntTyped(15, dense, unbox); !ok || v != 45 {
		t.Fatalf("dense lookup(15) = (%d, %v), want (45, true)", v, ok)
	}
	if _, ok := OrdMapLookupIntTyped(99, dense, unbox); ok {
		t.Fatalf("dense lookup(99) hit unexpectedly")
	}
	// Sealed dense slot lookup returns nil pointer and exact value.
	if ptr, v, ok := OrdMapLookupSlotIntTyped(20, dense, unbox); !ok || ptr != nil || v != 60 {
		t.Fatalf("sealed dense slot lookup = (%v, %d, %v)", ptr, v, ok)
	}
	// Owned dense slot lookup returns mutable pointer.
	ownedDense := OrdMapEnterOwned(dense)
	if ptr, v, ok := OrdMapLookupSlotIntTyped(20, ownedDense, unbox); !ok || ptr == nil || v != 60 {
		t.Fatalf("owned dense slot lookup = (%v, %d, %v)", ptr, v, ok)
	} else {
		*ptr = 600
	}
	if v, ok := OrdMapLookupIntTyped(20, ownedDense, unbox); !ok || v != 600 {
		t.Fatalf("mutated owned dense lookup(20) = (%d, %v), want (600, true)", v, ok)
	}

	// 2. Owned sparse ordIntTypedOA (span > 4096 -> spills from bitDense to OA)
	// with >= 32 slots promotes to ordIntTypedBTree after repeated findMin/findMax misses.
	m := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := int64(1); i <= 40; i++ {
		m = OrdMapInsertIntTyped(i*200, i*100, m, box)
	}
	if om := (*OrdMap)(m.UnsafePtr); om.typedKind != ordTypedIntOA {
		t.Fatalf("initial OA typedKind = %d, want %d", om.typedKind, ordTypedIntOA)
	}
	for round := 0; round < 6; round++ {
		minK, minV, ok := OrdMapFindMinIntTyped(m, unbox)
		if !ok || minK != int64(round+1)*200 || minV != int64(round+1)*100 {
			t.Fatalf("round %d findMin = (%d, %d, %v)", round, minK, minV, ok)
		}
		maxK, maxV, ok2 := OrdMapFindMaxIntTyped(m, unbox)
		if !ok2 || maxK != int64(40-round)*200 || maxV != int64(40-round)*100 {
			t.Fatalf("round %d findMax = (%d, %d, %v)", round, maxK, maxV, ok2)
		}
		m = OrdMapDeleteInt(minK, m)
		m = OrdMapDeleteInt(maxK, m)
	}
	if om := (*OrdMap)(m.UnsafePtr); om.typedKind != ordTypedIntBTree {
		t.Fatalf("expected adaptive promotion to ordTypedIntBTree (%d), got %d", ordTypedIntBTree, om.typedKind)
	}
	// Verify lookups, slot updates, and remaining extrema after BTree promotion.
	if ptr, v, ok := OrdMapLookupSlotIntTyped(20*200, m, unbox); !ok || ptr == nil || v != 2000 {
		t.Fatalf("btree slot lookup(4000) = (%v, %d, %v)", ptr, v, ok)
	} else {
		*ptr = 2222
	}
	if v, ok := OrdMapLookupIntTyped(20*200, m, unbox); !ok || v != 2222 {
		t.Fatalf("btree updated lookup(4000) = (%d, %v)", v, ok)
	}
	if minK, _, ok := OrdMapFindMinIntTyped(m, unbox); !ok || minK != 7*200 {
		t.Fatalf("post-promotion findMin = (%d, %v), want 1400", minK, ok)
	}
}

func TestPackStr7AndOrdMapBorrowIntDense(t *testing.T) {
	// 1. Branchless packStr7 roundtrips and preserves injectivity across all lengths 0..7.
	samples := []string{
		"",
		"a", "\x00", "\xff",
		"ab", "\x00\x01",
		"abc", "a\x00c",
		"abcd", "1234",
		"abcde", "a\x00c\x00e",
		"abcdef", "123456",
		"abcdefg", "\x01\x02\x03\x04\x05\x06\x07",
	}
	seen := make(map[uint64]string, len(samples))
	for _, s := range samples {
		pk := packStr7(s)
		if pk == 0 {
			t.Fatalf("packStr7(%q) returned reserved 0", s)
		}
		if prev, dup := seen[pk]; dup {
			t.Fatalf("packStr7 collision: %q and %q both packed to %x", prev, s, pk)
		}
		seen[pk] = s
		if got := unpackStr7(pk); got != s {
			t.Fatalf("unpackStr7(packStr7(%q)) = %q", s, got)
		}
	}

	// 2. OrdMapBorrowIntDense succeeds on immutable dense maps and fails closed on owned or sparse maps.
	box := func(v int64) Value { return Int(v) }
	tx := OrdMapBeginIntTyped(OrdMapEmptyVal, 8, box)
	for i := int64(5); i < 13; i++ {
		tx.Insert(i, i*10)
	}
	dense := tx.Finish()
	view := OrdMapBorrowIntDense[int64](dense)
	if !view.Ok || view.Base != 5 || len(view.Vals) != 8 || view.Vals[3] != 80 {
		t.Fatalf("OrdMapBorrowIntDense(dense) = %+v", view)
	}
	// Fail closed on owned map (om.tx != 0)
	owned := OrdMapEnterOwned(dense)
	if vOwned := OrdMapBorrowIntDense[int64](owned); vOwned.Ok {
		t.Fatalf("expected OrdMapBorrowIntDense to fail closed on owned map, got %+v", vOwned)
	}
	// Fail closed on sparse OA map
	sparseTx := OrdMapBeginIntTyped(OrdMapEmptyVal, 4, box)
	sparseTx.Insert(1, 10)
	sparseTx.Insert(1000, 20)
	sparse := sparseTx.Finish()
	if vSparse := OrdMapBorrowIntDense[int64](sparse); vSparse.Ok {
		t.Fatalf("expected OrdMapBorrowIntDense to fail closed on sparse map, got %+v", vSparse)
	}
}
