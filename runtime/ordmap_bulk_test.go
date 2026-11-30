package gopurs_runtime

import (
	"math/rand"
	"testing"
)

func checkIntNode(t *testing.T, n *ordIntNode, isRoot bool, minDepth *int, depth int, prev *int64, hasPrev *bool) int {
	t.Helper()
	if n == nil {
		return 0
	}
	cnt := int(n.n)
	if cnt == 0 || cnt > ordMaxItems {
		t.Fatalf("invalid int node count %d", cnt)
	}
	if !isRoot && cnt < ordMinItems {
		t.Fatalf("non-root int node underflow: %d < %d", cnt, ordMinItems)
	}
	if n.leaf {
		if *minDepth == -1 {
			*minDepth = depth
		} else if *minDepth != depth {
			t.Fatalf("leaf depth mismatch: %d != %d", depth, *minDepth)
		}
		for i := 0; i < cnt; i++ {
			if *hasPrev && n.keys[i] <= *prev {
				t.Fatalf("int keys not strictly ascending: %d <= %d", n.keys[i], *prev)
			}
			*prev = n.keys[i]
			*hasPrev = true
		}
		return cnt
	}
	total := 0
	for i := 0; i < cnt; i++ {
		total += checkIntNode(t, n.children[i], false, minDepth, depth+1, prev, hasPrev)
		if *hasPrev && n.keys[i] <= *prev {
			t.Fatalf("int internal key not strictly ascending: %d <= %d", n.keys[i], *prev)
		}
		*prev = n.keys[i]
		*hasPrev = true
		total++
	}
	total += checkIntNode(t, n.children[cnt], false, minDepth, depth+1, prev, hasPrev)
	return total
}

func TestOrdIntBulkLoadAllSizes(t *testing.T) {
	for n := 0; n <= 600; n++ {
		ks := make([]int64, n)
		vs := make([]Value, n)
		for i := 0; i < n; i++ {
			ks[i] = int64(i * 3)
			vs[i] = Int(int64(i * 7))
		}
		m := ordIntBulkLoad(ks, vs)
		if m.size != n {
			t.Fatalf("n=%d: size=%d", n, m.size)
		}
		if n > 0 {
			d := -1
			var prev int64
			hasPrev := false
			got := checkIntNode(t, m.intRoot, true, &d, 0, &prev, &hasPrev)
			if got != n {
				t.Fatalf("n=%d: counted %d items", n, got)
			}
		}
		mv := OrdMapVal(m)
		for i := 0; i < n; i += 17 {
			v, ok := OrdMapLookupInt(int64(i*3), mv)
			if !ok || v.IntVal != int64(i*7) {
				t.Fatalf("n=%d: lookup %d got (%v,%v)", n, i*3, v, ok)
			}
		}
		// Verify subsequent insert & delete preserve invariants.
		mv2 := OrdMapInsertInt(999999, Int(42), mv)
		if OrdMapSize(mv2) != int64(n+1) {
			t.Fatalf("n=%d: post-insert size %d", n, OrdMapSize(mv2))
		}
		mv3 := OrdMapDeleteInt(999999, mv2)
		if OrdMapSize(mv3) != int64(n) {
			t.Fatalf("n=%d: post-delete size %d", n, OrdMapSize(mv3))
		}
	}
}

func TestOrdMapSetAndMergeOps(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	a := make([]int64, 500)
	b := make([]int64, 500)
	setA := map[int64]bool{}
	setB := map[int64]bool{}
	for i := range a {
		a[i] = int64(rng.Intn(400))
		setA[a[i]] = true
		b[i] = int64(rng.Intn(400) + 150)
		setB[b[i]] = true
	}
	ma := OrdMapFromIntArraySet(a)
	mb := OrdMapFromIntArraySet(b)
	if int(OrdMapSize(ma)) != len(setA) || int(OrdMapSize(mb)) != len(setB) {
		t.Fatalf("set sizes mismatch")
	}
	mu := OrdMapUnionInt(ma, mb)
	mi := OrdMapIntersectionInt(ma, mb)
	md := OrdMapDifferenceInt(ma, mb)
	for x := int64(0); x < 600; x++ {
		if OrdMapMemberInt(x, mu) != (setA[x] || setB[x]) {
			t.Fatalf("union mismatch at %d", x)
		}
		if OrdMapMemberInt(x, mi) != (setA[x] && setB[x]) {
			t.Fatalf("inter mismatch at %d", x)
		}
		if OrdMapMemberInt(x, md) != (setA[x] && !setB[x]) {
			t.Fatalf("diff mismatch at %d", x)
		}
	}
	// Verify STArraySortInt preserves values in ascending order.
	st := STArrayThaw(IntArray([]int64{5, 1, 9, -3, 2, 2, 0}))
	STArraySortInt(st)
	arr := BorrowIntArray(STArrayUnsafeFreeze(st))
	want := []int64{-3, 0, 1, 2, 2, 5, 9}
	for i, w := range want {
		if arr[i] != w {
			t.Fatalf("STArraySortInt[%d] = %d, want %d", i, arr[i], w)
		}
	}

	// Verify unboxed STArraySplice preserves JS clamping and stays unboxed.
	st2 := STArrayThaw(IntArray([]int64{10, 20, 30, 40, 50}))
	rem1 := BorrowIntArray(STArraySplice(1, 2, IntArray([]int64{21, 22, 23}), st2))
	if len(rem1) != 2 || rem1[0] != 20 || rem1[1] != 30 {
		t.Fatalf("splice rem1 = %v", rem1)
	}
	rem2 := BorrowIntArray(STArraySplice(-2, 1, IntArray([]int64{99}), st2))
	if len(rem2) != 1 || rem2[0] != 40 {
		t.Fatalf("splice rem2 = %v", rem2)
	}
	rem3 := BorrowIntArray(STArraySplice(999, 5, IntArray([]int64{77}), st2))
	if len(rem3) != 0 {
		t.Fatalf("splice rem3 = %v", rem3)
	}
	if asSTArray(st2).Kind != stArrayInt32s && asSTArray(st2).Kind != stArrayInts {
		t.Fatalf("splice promoted int STArray unexpectedly: kind=%d", asSTArray(st2).Kind)
	}
	got2 := BorrowIntArray(STArrayUnsafeFreeze(st2))
	want2 := []int64{10, 21, 22, 23, 99, 50, 77}
	if len(got2) != len(want2) {
		t.Fatalf("splice len = %d, want %d (%v)", len(got2), len(want2), got2)
	}
	for i, w := range want2 {
		if got2[i] != w {
			t.Fatalf("splice[%d] = %d, want %d", i, got2[i], w)
		}
	}

	// Verify OrdMapFromPairsStrWith non-commutative combine order: f(new, old).
	type sp struct {
		k string
		v int64
	}
	pairs := []sp{{"b", 1}, {"a", 10}, {"b", 2}, {"b", 3}}
	ms := OrdMapFromPairsStrWith(len(pairs), func(i int) (string, Value) {
		return pairs[i].k, Int(pairs[i].v)
	}, func(newV, oldV Value) Value {
		// f(new, old) = new*10 + old: 1 -> 2*10+1=21 -> 3*10+21=51
		return Int(newV.IntVal*10 + oldV.IntVal)
	})
	vb, ok := OrdMapLookupStr("b", ms)
	if !ok || vb.IntVal != 51 {
		t.Fatalf("OrdMapFromPairsStrWith combine order got (%v,%v), want 51", vb, ok)
	}
	sumKeys := OrdMapFoldlKeysInt(OrdMapFromIntArraySet([]int64{3, 1, 2, 2}), 0, func(acc int64, k Value) int64 {
		return acc*10 + k.IntVal
	})
	if sumKeys != 123 {
		t.Fatalf("OrdMapFoldlKeysInt = %d, want 123", sumKeys)
	}
	sumWK := OrdMapFoldlWithKeyInt(ms, 0, func(k Value, acc int64, v Value) int64 {
		return acc + int64(len(k.StrVal())) + v.IntVal
	})
	if sumWK != (1+10)+(1+51) {
		t.Fatalf("OrdMapFoldlWithKeyInt = %d, want %d", sumWK, 63)
	}
}
