package gopurs_runtime

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"sync"
	"testing"
	"unsafe"
)

func checkOrdStrTreeInvariants(t *testing.T, n *ordStrTreeNode) (count int, minK, maxK string, height uint8) {
	t.Helper()
	if n == nil {
		return 0, "", "", 0
	}
	lc, lmin, lmax, lh := checkOrdStrTreeInvariants(t, n.left)
	rc, rmin, rmax, rh := checkOrdStrTreeInvariants(t, n.right)
	if lc > 0 && !(lmax < n.key) {
		t.Fatalf("BST violation: left max %q >= node %q", lmax, n.key)
	}
	if rc > 0 && !(n.key < rmin) {
		t.Fatalf("BST violation: node %q >= right min %q", n.key, rmin)
	}
	diff := int(lh) - int(rh)
	if diff < -1 || diff > 1 {
		t.Fatalf("AVL balance violation at %q: lh=%d rh=%d", n.key, lh, rh)
	}
	wantH := lh
	if rh > wantH {
		wantH = rh
	}
	wantH++
	if n.h != wantH {
		t.Fatalf("height mismatch at %q: got %d want %d", n.key, n.h, wantH)
	}
	minK, maxK = n.key, n.key
	if lc > 0 {
		minK = lmin
	}
	if rc > 0 {
		maxK = rmax
	}
	return lc + rc + 1, minK, maxK, wantH
}

func TestOrdStrTreeSizeAndMultiTypeValues(t *testing.T) {
	if sz := unsafe.Sizeof(ordStrTreeNode{}); sz != 64 {
		t.Fatalf("ordStrTreeNode sizeof = %d, want 64", sz)
	}

	negZero := math.Copysign(0, -1)
	recVal := Record(map[string]Value{"a": Int(1), "b": Str("x")})
	m := OrdMapEmptyVal
	m = OrdMapInsertStr("k_int_long", Int(42), m)
	if m.Type != TypeOrdMapStrTree {
		t.Fatalf("expected TypeOrdMapStrTree, got %d", m.Type)
	}
	m = OrdMapInsertStr("k_negzero", Float(negZero), m)
	m = OrdMapInsertStr("k_nan", Float(math.NaN()), m)
	m = OrdMapInsertStr("k_posinf", Float(math.Inf(1)), m)
	m = OrdMapInsertStr("k_neginf", Float(math.Inf(-1)), m)
	m = OrdMapInsertStr("k_str", Str("hello"), m)
	m = OrdMapInsertStr("k_bool", Bool(true), m)
	m = OrdMapInsertStr("k_rec", recVal, m)
	m = OrdMapInsertStr("", Str("empty_key"), m)

	if OrdMapSize(m) != 9 || OrdMapIsEmpty(m) {
		t.Fatalf("size=%d empty=%v", OrdMapSize(m), OrdMapIsEmpty(m))
	}
	cnt, _, _, _ := checkOrdStrTreeInvariants(t, (*ordStrTreeNode)(m.UnsafePtr))
	if cnt != 9 {
		t.Fatalf("tree count=%d want 9", cnt)
	}

	if v, ok := OrdMapLookupStr("k_negzero", m); !ok || !math.Signbit(v.FloatVal()) || v.FloatVal() != 0 {
		t.Fatalf("negzero mismatch: %v %v", v, ok)
	}
	if v, ok := OrdMapLookupStr("k_nan", m); !ok || !math.IsNaN(v.FloatVal()) {
		t.Fatalf("nan mismatch: %v %v", v, ok)
	}
	if v, ok := OrdMapLookupStr("k_posinf", m); !ok || !math.IsInf(v.FloatVal(), 1) {
		t.Fatalf("+Inf mismatch: %v %v", v, ok)
	}
	if v, ok := OrdMapLookupStr("k_neginf", m); !ok || !math.IsInf(v.FloatVal(), -1) {
		t.Fatalf("-Inf mismatch: %v %v", v, ok)
	}
	if v, ok := OrdMapLookupStr("k_str", m); !ok || v.StrVal() != "hello" {
		t.Fatalf("str mismatch: %v %v", v, ok)
	}
	if v, ok := OrdMapLookupStr("k_bool", m); !ok || !v.BoolVal() {
		t.Fatalf("bool mismatch: %v %v", v, ok)
	}
	if v, ok := OrdMapLookupStr("", m); !ok || v.StrVal() != "empty_key" {
		t.Fatalf("empty key mismatch: %v %v", v, ok)
	}
	if !OrdMapMemberStr("k_rec", m) || OrdMapMemberStr("missing", m) {
		t.Fatalf("member mismatch")
	}

	// Verify OrdMapSingleton uses TypeOrdMapStrTree for non-Int/long-key String keys.
	s := OrdMapSingleton(Str("singleton_key"), Str("sv"))
	if s.Type != TypeOrdMapStrTree || OrdMapSize(s) != 1 {
		t.Fatalf("singleton type=%d size=%d", s.Type, OrdMapSize(s))
	}
}

func TestOrdStrTreePersistenceBalanceAndOps(t *testing.T) {
	rng := rand.New(rand.NewSource(12345))
	ref := map[string]int64{}
	m := OrdMapEmptyVal
	snapshots := make([]struct {
		m   Value
		ref map[string]int64
	}, 0, 20)

	// Mix sequential, reverse, and random inserts/overwrites/deletes across 300 steps.
	for step := 0; step < 300; step++ {
		var k string
		switch step % 3 {
		case 0:
			k = fmt.Sprintf("seq_%04d", step)
		case 1:
			k = fmt.Sprintf("rev_%04d", 999-step)
		default:
			k = fmt.Sprintf("rnd_%03d", rng.Intn(80))
		}
		if step%5 == 4 && len(ref) > 0 {
			m = OrdMapDeleteStr(k, m)
			delete(ref, k)
		} else {
			v := int64(step * 7)
			m = OrdMapInsertStr(k, Int(v), m)
			ref[k] = v
		}
		if m.Type == TypeOrdMapStrTree {
			cnt, _, _, _ := checkOrdStrTreeInvariants(t, (*ordStrTreeNode)(m.UnsafePtr))
			if int64(cnt) != OrdMapSize(m) || cnt != len(ref) {
				t.Fatalf("step %d: tree count=%d OrdMapSize=%d ref=%d", step, cnt, OrdMapSize(m), len(ref))
			}
		} else if int(OrdMapSize(m)) != len(ref) {
			t.Fatalf("step %d: OrdMapSize=%d ref=%d", step, OrdMapSize(m), len(ref))
		}
		if step%25 == 0 {
			cp := make(map[string]int64, len(ref))
			for rk, rv := range ref {
				cp[rk] = rv
			}
			snapshots = append(snapshots, struct {
				m   Value
				ref map[string]int64
			}{m, cp})
		}
	}

	// Verify every historical snapshot remained completely untouched (strict persistence)
	// and supports concurrent reads cleanly under -race.
	var wg sync.WaitGroup
	for _, snap := range snapshots {
		snap := snap
		wg.Add(1)
		go func() {
			defer wg.Done()
			if int(OrdMapSize(snap.m)) != len(snap.ref) {
				t.Errorf("snapshot size=%d want %d", OrdMapSize(snap.m), len(snap.ref))
				return
			}
			keys := make([]string, 0, len(snap.ref))
			for k, want := range snap.ref {
				keys = append(keys, k)
				got, ok := OrdMapLookupStr(k, snap.m)
				if !ok || got.IntVal != want {
					t.Errorf("snapshot lookup(%q) = (%v, %v), want %d", k, got, ok, want)
				}
			}
			sort.Strings(keys)
			items := OrdMapItems(snap.m)
			if len(items) != len(keys) {
				t.Errorf("items len=%d want %d", len(items), len(keys))
				return
			}
			for i, k := range keys {
				if items[i].Key.StrVal() != k || items[i].Val.IntVal != snap.ref[k] {
					t.Errorf("items[%d]=(%q,%d) want (%q,%d)", i, items[i].Key.StrVal(), items[i].Val.IntVal, k, snap.ref[k])
				}
			}
		}()
	}
	wg.Wait()

	// Verify ItemsFill, ItemsStrValFill, Keys, Values, Folds, MapValues, EnterOwned, Union, Delete to empty.
	n := int(OrdMapSize(m))
	buf := make([]OrdMapItem, n)
	if filled := OrdMapItemsFill(m, buf); filled != n {
		t.Fatalf("OrdMapItemsFill=%d want %d", filled, n)
	}
	if tooSmall := OrdMapItemsFill(m, buf[:n-1]); tooSmall != -1 {
		t.Fatalf("OrdMapItemsFill tooSmall=%d want -1", tooSmall)
	}
	sbuf := make([]OrdMapTypedStrItem[Value], n)
	if filled := OrdMapItemsStrValFill(m, sbuf); filled != n {
		t.Fatalf("OrdMapItemsStrValFill=%d want %d", filled, n)
	}
	strItems := OrdMapItemsStrVal(m)
	if len(strItems) != n || strItems[0].Key != sbuf[0].Key || strItems[n-1].Key != sbuf[n-1].Key {
		t.Fatalf("OrdMapItemsStrVal mismatch")
	}

	var wantSum int64
	for _, v := range ref {
		wantSum += v
	}
	if got := OrdMapFoldlInt(m, 0, func(acc int64, v Value) int64 { return acc + v.IntVal }); got != wantSum {
		t.Fatalf("OrdMapFoldlInt=%d want %d", got, wantSum)
	}
	if got := OrdMapFoldlWithKeyStrInt(m, 0, func(_ string, acc int64, v Value) int64 { return acc + v.IntVal }); got != wantSum {
		t.Fatalf("OrdMapFoldlWithKeyStrInt=%d want %d", got, wantSum)
	}
	if ks := OrdMapKeys(m); len(ks) != n {
		t.Fatalf("OrdMapKeys len=%d want %d", len(ks), n)
	}
	if vs := OrdMapValues(m); len(vs) != n {
		t.Fatalf("OrdMapValues len=%d want %d", len(vs), n)
	}

	mapped := OrdMapMapValues(func(v Value) Value { return Int(v.IntVal + 1) }, m)
	if mapped.Type != TypeOrdMapStrTree || OrdMapSize(mapped) != int64(n) {
		t.Fatalf("mapped type=%d size=%d", mapped.Type, OrdMapSize(mapped))
	}
	if got := OrdMapFoldlInt(mapped, 0, func(acc int64, v Value) int64 { return acc + v.IntVal }); got != wantSum+int64(n) {
		t.Fatalf("mapped sum=%d want %d", got, wantSum+int64(n))
	}

	// EnterOwned + mutate must not affect persistent m.
	owned := OrdMapEnterOwned(m)
	owned = OrdMapInsertStr("owned_only_key", Int(9999), owned)
	sealed := OrdMapSealOwned(owned)
	if OrdMapMemberStr("owned_only_key", m) {
		t.Fatalf("EnterOwned leaked mutation into persistent snapshot")
	}
	if v, ok := OrdMapLookupStr("owned_only_key", sealed); !ok || v.IntVal != 9999 {
		t.Fatalf("sealed lookup failed: %v %v", v, ok)
	}

	// OrdMapStrTx.UnionStr + UnionWithStrIntAdd directly from TypeOrdMapStrTree.
	tx := OrdMapBeginStr(OrdMapEmptyVal)
	tx.UnionStr(m)
	tx.UnionWithStrIntAdd(m)
	uRes := tx.Finish()
	if got := OrdMapFoldlInt(uRes, 0, func(acc int64, v Value) int64 { return acc + v.IntVal }); got != wantSum*2 {
		t.Fatalf("UnionWithStrIntAdd sum=%d want %d", got, wantSum*2)
	}

	// Materialization (OrdMapMin / OrdMapEqStr) must match exactly.
	eqInt := Func2(func(a, b Value) Value { return Bool(a.IntVal == b.IntVal) })
	if !OrdMapEqStr(eqInt, m, OrdMapVal(materializeStrTree(m))) {
		t.Fatalf("OrdMapEqStr failed between TypeOrdMapStrTree and materialized OrdMap")
	}

	// Delete every key down to empty.
	cur := m
	for k := range ref {
		cur = OrdMapDeleteStr(k, cur)
	}
	if !OrdMapIsEmpty(cur) || OrdMapSize(cur) != 0 {
		t.Fatalf("delete to empty failed: size=%d", OrdMapSize(cur))
	}
}
