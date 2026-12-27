package gopurs_runtime

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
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

func TestOrdIntFlatBitsetNegativeAndExtremes(t *testing.T) {
	// Negative / offset ranges exercising 64-aligned bitset union/inter/diff.
	a := []int64{-130, -65, -64, -1, 0, 1, 63, 64, 127}
	b := []int64{-65, -2, -1, 63, 65, 200}
	ma := OrdMapFromIntArraySet(a)
	mb := OrdMapFromIntArraySet(b)
	setA := map[int64]bool{}
	setB := map[int64]bool{}
	for _, x := range a {
		setA[x] = true
	}
	for _, x := range b {
		setB[x] = true
	}
	mu := OrdMapUnionInt(ma, mb)
	mi := OrdMapIntersectionInt(ma, mb)
	md := OrdMapDifferenceInt(ma, mb)
	for x := int64(-150); x <= 220; x++ {
		if OrdMapMemberInt(x, mu) != (setA[x] || setB[x]) {
			t.Fatalf("neg union mismatch at %d", x)
		}
		if OrdMapMemberInt(x, mi) != (setA[x] && setB[x]) {
			t.Fatalf("neg inter mismatch at %d", x)
		}
		if OrdMapMemberInt(x, md) != (setA[x] && !setB[x]) {
			t.Fatalf("neg diff mismatch at %d", x)
		}
	}
	// Extreme int64 values must safely bypass bitset without signed overflow.
	extA := OrdMapFromIntArraySet([]int64{math.MinInt64, -1, 0, math.MaxInt64})
	extB := OrdMapFromIntArraySet([]int64{math.MinInt64, 1, math.MaxInt64})
	extU := OrdMapUnionInt(extA, extB)
	extI := OrdMapIntersectionInt(extA, extB)
	extD := OrdMapDifferenceInt(extA, extB)
	if OrdMapSize(extU) != 5 || OrdMapSize(extI) != 2 || OrdMapSize(extD) != 2 {
		t.Fatalf("extreme sizes got u=%d i=%d d=%d", OrdMapSize(extU), OrdMapSize(extI), OrdMapSize(extD))
	}
	if !OrdMapMemberInt(math.MinInt64, extI) || !OrdMapMemberInt(math.MaxInt64, extI) {
		t.Fatalf("extreme intersection missing MinInt64/MaxInt64")
	}
	if !OrdMapMemberInt(-1, extD) || !OrdMapMemberInt(0, extD) {
		t.Fatalf("extreme difference missing -1/0")
	}
}

func TestOrdMapIntTxModesAndSpills(t *testing.T) {
	unitVal := Any(nil) // matches Data.Unit.unit runtime representation
	start := OrdMapSingleton(Int(5), unitVal)
	tx := OrdMapBeginInt(start)
	if tx.mode != ordIntTxSmallBits {
		t.Fatalf("expected ordIntTxSmallBits for singleton unit Set, got mode=%d", tx.mode)
	}
	tx.Insert(0, unitVal)
	tx.Insert(511, unitVal)
	tx.Insert(5, unitVal) // duplicate
	if tx.Size() != 3 || !tx.Member(0) || !tx.Member(5) || !tx.Member(511) || tx.Member(6) {
		t.Fatalf("smallBits membership/size mismatch: size=%d", tx.Size())
	}
	tx.Delete(5)
	if tx.Size() != 2 || tx.Member(5) {
		t.Fatalf("smallBits delete failed")
	}
	// Spill on key >= 1024.
	tx.Insert(2048, unitVal)
	if tx.mode != ordIntTxTree || tx.Size() != 3 || !tx.Member(0) || !tx.Member(511) || !tx.Member(2048) {
		t.Fatalf("spill to tree failed: mode=%d size=%d", tx.mode, tx.Size())
	}
	res := tx.Finish()
	if OrdMapSize(res) != 3 || !OrdMapMemberInt(2048, res) || OrdMapMemberInt(5, res) {
		t.Fatalf("finished spilled map mismatch")
	}
	// Immutability: original singleton untouched.
	if OrdMapSize(start) != 1 || !OrdMapMemberInt(5, start) {
		t.Fatalf("original singleton mutated")
	}

	// Ascending bulk load -> dense intFlat.
	txAsc := OrdMapBeginInt(OrdMapEmptyVal)
	for i := int64(0); i < 64; i++ {
		txAsc.Insert(i, Int(i*10))
	}
	if txAsc.mode != ordIntTxAsc {
		t.Fatalf("expected ordIntTxAsc, got mode=%d", txAsc.mode)
	}
	denseVal := txAsc.Finish()
	if om := AsOrdMap(denseVal); om.intFlat == nil || !om.intFlat.dense {
		t.Fatalf("expected dense intFlat from ascending tx")
	}
	for i := int64(0); i < 64; i++ {
		if v, ok := OrdMapLookupInt(i, denseVal); !ok || v.IntVal != i*10 {
			t.Fatalf("dense lookup %d failed", i)
		}
	}
}

func TestOrdStrOAMapConcurrentAndOps(t *testing.T) {
	pairsA := make([]string, 200)
	for i := range pairsA {
		pairsA[i] = fmt.Sprintf("key_%03d", (i*37)%200)
	}
	ma := OrdMapFromPairsStrWith(len(pairsA), func(i int) (string, Value) {
		return pairsA[i], Int(int64(i))
	}, func(newV, oldV Value) Value {
		return Int(newV.IntVal + oldV.IntVal)
	})
	mb := OrdMapFromPairsStrWith(100, func(i int) (string, Value) {
		return fmt.Sprintf("key_%03d", i*2), Int(1000)
	}, func(newV, oldV Value) Value { return newV })
	mu := OrdMapUnionWithStr(ma, mb, func(a, b Value) Value { return Int(a.IntVal + b.IntVal) })
	mi := OrdMapIntersectionWithStr(ma, mb, func(a, b Value) Value { return Int(a.IntVal + b.IntVal) })
	md := OrdMapDifferenceStr(ma, mb)
	mf := OrdMapFilterWithKeyStr(mu, func(k string, v Value) bool { return len(k) == 7 && v.IntVal%2 == 0 })

	if OrdMapSize(mu) != 200 || OrdMapSize(mi) != 100 || OrdMapSize(md) != 100 {
		t.Fatalf("str OA set op sizes got u=%d i=%d d=%d", OrdMapSize(mu), OrdMapSize(mi), OrdMapSize(md))
	}

	// Concurrent lazy sorting under -race must yield identical strictly ascending order.
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			prev := ""
			count := int64(0)
			OrdMapFoldlWithKeyStrInt(mf, 0, func(k string, acc int64, v Value) int64 {
				if count > 0 && k <= prev {
					errs <- fmt.Errorf("out of order: %q <= %q", k, prev)
				}
				prev = k
				count++
				return acc + v.IntVal
			})
			if count != OrdMapSize(mf) {
				errs <- fmt.Errorf("count mismatch: %d != %d", count, OrdMapSize(mf))
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

func TestOrdTupleISOAMapBucketFallbackAndRace(t *testing.T) {
	type tk struct {
		k0 int64
		k1 string
	}
	mkKey := func(k0 int64, k1 string) Value {
		return Any(tk{k0: k0, k1: k1})
	}
	extract := func(v Value) (int64, string) {
		p := v.PtrVal().(tk)
		return p.k0, p.k1
	}

	// 1. Compact k0 range exercising bucket sizes 1, 2, <=8, and >16 plus deletions & immutability.
	tx := OrdMapBeginTupleIntStrCap(OrdMapEmptyVal, 128, true, extract)
	// Bucket 0: 1 item; Bucket 1: 2 items; Bucket 2: 6 items; Bucket 3: 25 items.
	tx.Insert(0, "solo", mkKey(0, "solo"), Int(1))
	tx.Insert(1, "zz", mkKey(1, "zz"), Int(2))
	tx.Insert(1, "aa", mkKey(1, "aa"), Int(3))
	for i := 5; i >= 0; i-- {
		s := fmt.Sprintf("m_%02d", i)
		tx.Insert(2, s, mkKey(2, s), Int(int64(i)))
	}
	for i := 0; i < 25; i++ {
		s := fmt.Sprintf("longprefix_%02d", (i*13)%25)
		tx.Alter(3, s, mkKey(3, s), func(oldV Value, ok bool) (Value, bool) {
			if !ok {
				return Int(1), true
			}
			return Int(oldV.IntVal + 1), true
		})
	}
	tx.Delete(2, "m_03")
	m1 := tx.Finish()

	// take=false must preserve m1 while mutating m2.
	tx2 := OrdMapBeginTupleIntStrCap(m1, 8, false, extract)
	tx2.Delete(0, "solo")
	m2 := tx2.Finish()
	if !OrdMapMemberTupleIntStr(0, "solo", m1, extract) || OrdMapMemberTupleIntStr(0, "solo", m2, extract) {
		t.Fatalf("take=false immutability violated")
	}

	// Concurrent lazy sort under -race.
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			hasPrev := false
			var prevK0 int64
			var prevK1 string
			count := int64(0)
			OrdMapFoldlWithKeyInt(m1, 0, func(k Value, acc int64, v Value) int64 {
				k0, k1 := extract(k)
				if hasPrev && (k0 < prevK0 || (k0 == prevK0 && k1 <= prevK1)) {
					errs <- fmt.Errorf("bucket sort order error: (%d,%q) <= (%d,%q)", k0, k1, prevK0, prevK1)
				}
				prevK0, prevK1, hasPrev = k0, k1, true
				count++
				return acc + v.IntVal
			})
			if count != OrdMapSize(m1) {
				errs <- fmt.Errorf("tuple fold count %d != %d", count, OrdMapSize(m1))
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}

	// 2. Wide/extreme k0 range exercising non-bucket fallback sort.
	txWide := OrdMapBeginTupleIntStrCap(OrdMapEmptyVal, 16, true, extract)
	wideKeys := []tk{
		{math.MaxInt64, "b"},
		{math.MinInt64, "z"},
		{math.MaxInt64, "a"},
		{0, "mid"},
		{100000, "big"},
		{-100000, "neg"},
	}
	for i, wk := range wideKeys {
		txWide.Insert(wk.k0, wk.k1, mkKey(wk.k0, wk.k1), Int(int64(i)))
	}
	mWide := txWide.Finish()
	hasPrev := false
	var prevK0 int64
	var prevK1 string
	OrdMapFoldlWithKeyInt(mWide, 0, func(k Value, acc int64, v Value) int64 {
		k0, k1 := extract(k)
		if hasPrev && (k0 < prevK0 || (k0 == prevK0 && k1 <= prevK1)) {
			t.Fatalf("wide fallback sort order error: (%d,%q) <= (%d,%q)", k0, k1, prevK0, prevK1)
		}
		prevK0, prevK1, hasPrev = k0, k1, true
		return acc + 1
	})
}

func TestOrdMapAsymmetricUnionStrAndCmp(t *testing.T) {
	// Build persistent B-tree string maps of various sizes (1..120) and test both
	// left-larger and right-larger unions with non-commutative combine.
	buildStr := func(keys []string, prefix string) Value {
		m := OrdMapEmptyVal
		for i, k := range keys {
			m = OrdMapInsertStr(k, Str(fmt.Sprintf("%s%d", prefix, i)), m)
		}
		return m
	}
	combine := func(a, b Value) Value {
		return Str(a.StrVal() + "+" + b.StrVal())
	}
	cmpStr := func(a, b Value) int {
		sa, sb := a.StrVal(), b.StrVal()
		if sa < sb {
			return -1
		}
		if sa > sb {
			return 1
		}
		return 0
	}

	largeKeys := make([]string, 100)
	for i := range largeKeys {
		largeKeys[i] = fmt.Sprintf("k_%03d", i)
	}
	smallKeys := []string{"k_000", "k_050", "k_099", "k_new1", "k_new2"}

	largeA := buildStr(largeKeys, "L")
	smallB := buildStr(smallKeys, "R")

	// 1. Left-larger OrdMapUnionWithStr
	u1 := OrdMapUnionWithStr(largeA, smallB, combine)
	if OrdMapSize(u1) != 102 {
		t.Fatalf("u1 size=%d want 102", OrdMapSize(u1))
	}
	if v, ok := OrdMapLookupStr("k_050", u1); !ok || v.StrVal() != "L50+R1" {
		t.Fatalf("u1 k_050=%q (%v) want L50+R1", v.StrVal(), ok)
	}
	if v, ok := OrdMapLookupStr("k_new1", u1); !ok || v.StrVal() != "R3" {
		t.Fatalf("u1 k_new1=%q (%v) want R3", v.StrVal(), ok)
	}
	// Persistence check: largeA and smallB must be untouched
	if v, ok := OrdMapLookupStr("k_050", largeA); !ok || v.StrVal() != "L50" {
		t.Fatalf("largeA mutated: %q", v.StrVal())
	}
	if _, ok := OrdMapLookupStr("k_new1", largeA); ok {
		t.Fatalf("largeA gained k_new1")
	}

	// 2. Right-larger OrdMapUnionWithStr (must keep combine(left, right) order!)
	u2 := OrdMapUnionWithStr(smallB, largeA, combine)
	if OrdMapSize(u2) != 102 {
		t.Fatalf("u2 size=%d want 102", OrdMapSize(u2))
	}
	if v, ok := OrdMapLookupStr("k_050", u2); !ok || v.StrVal() != "R1+L50" {
		t.Fatalf("u2 k_050=%q (%v) want R1+L50", v.StrVal(), ok)
	}
	if v, ok := OrdMapLookupStr("k_050", largeA); !ok || v.StrVal() != "L50" {
		t.Fatalf("largeA mutated by right-larger union: %q", v.StrVal())
	}

	// 3. Left-biased OrdMapUnionStr (both directions + zero-change fast path)
	us1 := OrdMapUnionStr(largeA, smallB)
	if v, ok := OrdMapLookupStr("k_050", us1); !ok || v.StrVal() != "L50" {
		t.Fatalf("us1 k_050=%q want L50", v.StrVal())
	}
	us2 := OrdMapUnionStr(smallB, largeA)
	if v, ok := OrdMapLookupStr("k_050", us2); !ok || v.StrVal() != "R1" {
		t.Fatalf("us2 k_050=%q want R1", v.StrVal())
	}
	subKeys := buildStr([]string{"k_010", "k_020"}, "S")
	usNoop := OrdMapUnionStr(largeA, subKeys)
	if largeA.Type == TypeOrdMapStrTree {
		if usNoop.Type != TypeOrdMapStrTree || usNoop.UnsafePtr != largeA.UnsafePtr {
			t.Fatalf("expected zero-alloc identity return when all right keys exist")
		}
	} else if AsOrdMap(usNoop).valRoot != AsOrdMap(largeA).valRoot {
		t.Fatalf("expected zero-alloc identity return when all right keys exist")
	}

	// 4. UnionWithCmp (both directions)
	uc1 := AsOrdMap(largeA).UnionWithCmp(AsOrdMap(smallB), cmpStr, combine, true)
	if v, ok := uc1.LookupCmp(Str("k_050"), cmpStr); !ok || v.StrVal() != "L50+R1" {
		t.Fatalf("uc1 k_050=%q want L50+R1", v.StrVal())
	}
	uc2 := AsOrdMap(smallB).UnionWithCmp(AsOrdMap(largeA), cmpStr, combine, true)
	if v, ok := uc2.LookupCmp(Str("k_050"), cmpStr); !ok || v.StrVal() != "R1+L50" {
		t.Fatalf("uc2 k_050=%q want R1+L50", v.StrVal())
	}
	if v, ok := AsOrdMap(largeA).LookupCmp(Str("k_050"), cmpStr); !ok || v.StrVal() != "L50" {
		t.Fatalf("largeA mutated after UnionWithCmp")
	}

	// 5. strOA-backed asymmetric OrdMapUnionWithStr / OrdMapUnionStr promotion + OrdMapStrTx.UnionWithStr
	oaLargeTx := OrdMapBeginStrCap(OrdMapEmptyVal, 64, true)
	for i := 0; i < 64; i++ {
		oaLargeTx.Insert(fmt.Sprintf("k_%03d", i), Int(int64(i)))
	}
	oaLarge := oaLargeTx.Finish()
	if AsOrdMap(oaLarge).strOA == nil {
		t.Fatalf("expected strOA backing for oaLarge")
	}
	oaSmallTx := OrdMapBeginStrCap(OrdMapEmptyVal, 4, true)
	oaSmallTx.Insert("k_010", Int(100))
	oaSmallTx.Insert("k_new", Int(7))
	oaSmall := oaSmallTx.Finish()
	addCombine := func(a, b Value) Value { return Int(a.IntVal + b.IntVal) }
	promoted := OrdMapUnionWithStr(oaLarge, oaSmall, addCombine)
	if AsOrdMap(promoted).valRoot == nil {
		t.Fatalf("expected strOA asymmetric union to promote to persistent valRoot")
	}
	if v, ok := OrdMapLookupStr("k_010", promoted); !ok || v.IntVal != 110 {
		t.Fatalf("promoted k_010=%v (%v) want 110", v, ok)
	}
	if v, ok := OrdMapLookupStr("k_new", promoted); !ok || v.IntVal != 7 {
		t.Fatalf("promoted k_new=%v (%v) want 7", v, ok)
	}
	// Original oaLarge must remain untouched
	if v, ok := OrdMapLookupStr("k_010", oaLarge); !ok || v.IntVal != 10 {
		t.Fatalf("oaLarge mutated: %v", v)
	}
	// Transactional UnionWithStr & UnionStr
	tx := OrdMapBeginStrCap(OrdMapEmptyVal, 16, true)
	tx.UnionWithStr(oaLarge, addCombine)
	tx.UnionWithStr(oaSmall, addCombine)
	tx.UnionStr(oaSmall)
	txRes := tx.Finish()
	if v, ok := OrdMapLookupStr("k_010", txRes); !ok || v.IntVal != 110 {
		t.Fatalf("txRes k_010=%v (%v) want 110", v, ok)
	}
	if OrdMapSize(txRes) != 65 {
		t.Fatalf("txRes size=%d want 65", OrdMapSize(txRes))
	}
}

func TestMemoSuperclassThunkConcurrent(t *testing.T) {
	calls := 0
	var mu sync.Mutex
	thunk := MemoSuperclassThunk(Func(func(_ Value) Value {
		mu.Lock()
		calls++
		mu.Unlock()
		return Int(42)
	}))
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if v := Apply(thunk, Value{}); v.IntVal != 42 {
					t.Errorf("got %v want 42", v)
				}
			}
		}()
	}
	wg.Wait()
	if calls == 0 || calls > 16 {
		t.Fatalf("unexpected call count %d", calls)
	}
	before := calls
	for i := 0; i < 50; i++ {
		if v := Apply(thunk, Value{}); v.IntVal != 42 {
			t.Fatalf("cached got %v want 42", v)
		}
	}
	if calls != before {
		t.Fatalf("expected cached calls to remain %d, got %d", before, calls)
	}
}

func TestOrdMapIntTxDenseAndFlat(t *testing.T) {
	// 1. Dense flat map: in-place updates, contiguous append, persistence of original, out-of-range spill & delete.
	baseKeys := []int64{-5, -4, -3, -2, -1, 0, 1, 2}
	baseVals := make([]Value, len(baseKeys))
	for i, k := range baseKeys {
		baseVals[i] = Int(k * 10)
	}
	origDense := OrdMapVal(ordIntFlatFromSorted(baseKeys, baseVals))

	tx1 := OrdMapBeginInt(origDense)
	if tx1.mode != ordIntTxDense {
		t.Fatalf("expected ordIntTxDense, got %d", tx1.mode)
	}
	// Update existing key and append contiguous next key
	tx1.Insert(-3, Int(333))
	tx1.Insert(3, Int(30))
	if tx1.mode != ordIntTxDense {
		t.Fatalf("expected to remain in ordIntTxDense after update+append, got %d", tx1.mode)
	}
	if v, ok := tx1.Lookup(-3); !ok || v.IntVal != 333 {
		t.Fatalf("dense lookup(-3) = (%v,%v), want 333", v, ok)
	}
	if _, ok := tx1.Lookup(-6); ok {
		t.Fatal("dense lookup(-6) unexpectedly found")
	}
	if _, ok := tx1.Lookup(4); ok {
		t.Fatal("dense lookup(4) unexpectedly found")
	}
	// Original map must stay completely immutable
	if v, ok := OrdMapLookupInt(-3, origDense); !ok || v.IntVal != -30 {
		t.Fatalf("origDense mutated: got (%v,%v), want -30", v, ok)
	}
	if _, ok := OrdMapLookupInt(3, origDense); ok {
		t.Fatal("origDense unexpectedly saw appended key 3")
	}
	fin1 := tx1.Finish()
	if AsOrdMap(fin1).size != 9 {
		t.Fatalf("fin1 size=%d, want 9", AsOrdMap(fin1).size)
	}
	if v, ok := OrdMapLookupInt(3, fin1); !ok || v.IntVal != 30 {
		t.Fatalf("fin1 lookup(3) = (%v,%v), want 30", v, ok)
	}

	// Out-of-range insert and delete spill cleanly from dense to tree
	tx2 := OrdMapBeginInt(origDense)
	tx2.Delete(999) // non-existent delete must not spill or corrupt
	if tx2.mode != ordIntTxDense || tx2.Size() != 8 {
		t.Fatalf("non-existent delete changed mode=%d size=%d", tx2.mode, tx2.Size())
	}
	tx2.Insert(100, Int(1000))
	if tx2.mode != ordIntTxTree || tx2.Size() != 9 {
		t.Fatalf("expected spill to tree on gap insert, mode=%d size=%d", tx2.mode, tx2.Size())
	}
	tx2.Delete(-2)
	fin2 := tx2.Finish()
	if AsOrdMap(fin2).size != 8 {
		t.Fatalf("fin2 size=%d, want 8", AsOrdMap(fin2).size)
	}
	if v, ok := OrdMapLookupInt(100, fin2); !ok || v.IntVal != 1000 {
		t.Fatalf("fin2 lookup(100) = (%v,%v), want 1000", v, ok)
	}
	if _, ok := OrdMapLookupInt(-2, fin2); ok {
		t.Fatal("fin2 still contains deleted key -2")
	}

	// 2. Sparse sorted flat map: in-place update without spill, new key spills cleanly.
	sparseKeys := []int64{10, 42, 100, 999}
	sparseVals := []Value{Int(1), Int(2), Int(3), Int(4)}
	origSparse := OrdMapVal(ordIntFlatFromSorted(sparseKeys, sparseVals))
	tx3 := OrdMapBeginInt(origSparse)
	if tx3.mode != ordIntTxFlat {
		t.Fatalf("expected ordIntTxFlat, got %d", tx3.mode)
	}
	tx3.Insert(42, Int(420))
	if tx3.mode != ordIntTxFlat {
		t.Fatalf("expected ordIntTxFlat after existing-key update, got %d", tx3.mode)
	}
	if v, ok := tx3.Lookup(42); !ok || v.IntVal != 420 {
		t.Fatalf("flat lookup(42) = (%v,%v), want 420", v, ok)
	}
	if v, ok := OrdMapLookupInt(42, origSparse); !ok || v.IntVal != 2 {
		t.Fatalf("origSparse mutated: got (%v,%v), want 2", v, ok)
	}
	tx3.Insert(50, Int(500))
	if tx3.mode != ordIntTxTree || tx3.Size() != 5 {
		t.Fatalf("expected spill on new sparse key, mode=%d size=%d", tx3.mode, tx3.Size())
	}
	fin3 := tx3.Finish()
	if v, ok := OrdMapLookupInt(50, fin3); !ok || v.IntVal != 500 {
		t.Fatalf("fin3 lookup(50) = (%v,%v), want 500", v, ok)
	}

	// 3. MaxInt64 boundary: appending past MaxInt64 must NOT wrap around into dense!
	maxKeys := []int64{math.MaxInt64 - 1, math.MaxInt64}
	maxVals := []Value{Int(1), Int(2)}
	origMax := OrdMapVal(ordIntFlatFromSorted(maxKeys, maxVals))
	tx4 := OrdMapBeginInt(origMax)
	if tx4.mode != ordIntTxDense {
		t.Fatalf("expected ordIntTxDense for MaxInt64-1..MaxInt64, got %d", tx4.mode)
	}
	tx4.Insert(math.MinInt64, Int(99))
	if tx4.mode != ordIntTxTree || tx4.Size() != 3 {
		t.Fatalf("MinInt64 wraparound did not spill to tree: mode=%d size=%d", tx4.mode, tx4.Size())
	}
	fin4 := tx4.Finish()
	if v, ok := OrdMapLookupInt(math.MinInt64, fin4); !ok || v.IntVal != 99 {
		t.Fatalf("fin4 lookup(MinInt64) = (%v,%v), want 99", v, ok)
	}

	// 4. Concurrent transactions starting from the same shared origDense map (-race check).
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			tx := OrdMapBeginInt(origDense)
			for i := int64(-5); i <= 2; i++ {
				tx.Insert(i, Int(id*100+i))
			}
			m := tx.Finish()
			if v, ok := OrdMapLookupInt(0, m); !ok || v.IntVal != id*100 {
				t.Errorf("goroutine %d got %v,%v", id, v, ok)
			}
		}(int64(g + 1))
	}
	wg.Wait()
}

func TestOrdStrOAMapAoSContracts(t *testing.T) {
	keys := []string{
		"", "a", "ab", "abc", "abcd", "abcde", "abcdef", "abcdefg", "abcdefgh",
		"abcdefghi", "prefix_00000001", "prefix_00000002", "prefix_00000010",
		"a\x00a", "a\x00b", "a\x00", "sym_0", "sym_1", "sym_10", "sym_2",
		"very_long_key_exceeding_sixteen_bytes_1", "very_long_key_exceeding_sixteen_bytes_2",
	}
	// Build via OrdMapBeginStrCap + UnionWithStr over small leaf valRoot maps and check exact sums & order.
	tx := OrdMapBeginStrCap(OrdMapEmptyVal, 512, true)
	addFn := func(a, b Value) Value { return Int(a.IntVal + b.IntVal) }
	for round := 0; round < 3; round++ {
		for i, k := range keys {
			leaf := OrdMapSingletonVal(Str(k), Int(int64(i+1)))
			if i+1 < len(keys) {
				leaf = OrdMapInsertStr(keys[i+1], Int(10), leaf)
			}
			tx.UnionWithStr(leaf, addFn)
		}
	}
	// Delete + re-insert + grow past tombstone threshold
	tx.Delete("abcde")
	if _, ok := tx.Lookup("abcde"); ok {
		t.Fatal("deleted key abcde still present")
	}
	tx.Insert("abcde", Int(777))
	for i := 0; i < 60; i++ {
		tx.Insert("extra_"+rtItoa(int64(i)), Int(int64(i)))
	}
	m := tx.Finish()
	if v, ok := OrdMapLookupStr("abcde", m); !ok || v.IntVal != 777 {
		t.Fatalf("re-inserted abcde = (%v,%v), want 777", v, ok)
	}
	if v, ok := OrdMapLookupStr("a\x00a", m); !ok || v.IntVal == 0 {
		t.Fatalf("NUL key a\\x00a missing: %v,%v", v, ok)
	}
	if v, ok := OrdMapLookupStr("a\x00b", m); !ok || v.IntVal == 0 {
		t.Fatalf("NUL key a\\x00b missing: %v,%v", v, ok)
	}

	// Verify strictly ascending lexicographic order under concurrent ensureSorted (-race check)
	var wg sync.WaitGroup
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			prev := ""
			first := true
			count := OrdMapFoldlWithKeyStrInt(m, 0, func(k string, acc int64, _ Value) int64 {
				if !first && !(prev < k) {
					t.Errorf("unsorted keys: %q >= %q", prev, k)
				}
				prev = k
				first = false
				return acc + 1
			})
			if int(count) != AsOrdMap(m).size {
				t.Errorf("fold count=%d, want %d", count, AsOrdMap(m).size)
			}
		}()
	}
	wg.Wait()

	// Intersection, Difference, FilterWithKeyStr
	other := OrdMapFromPairsStrWith(3, func(i int) (string, Value) {
		switch i {
		case 0:
			return "abcde", Int(100)
		case 1:
			return "a\x00b", Int(5)
		default:
			return "only_in_other", Int(9)
		}
	}, nil)
	inter := OrdMapIntersectionWithStr(m, other, addFn)
	if AsOrdMap(inter).size != 2 {
		t.Fatalf("intersection size=%d, want 2", AsOrdMap(inter).size)
	}
	if v, ok := OrdMapLookupStr("abcde", inter); !ok || v.IntVal != 877 {
		t.Fatalf("intersection abcde=%v,%v want 877", v, ok)
	}
	diff := OrdMapDifferenceStr(other, m)
	if AsOrdMap(diff).size != 1 {
		t.Fatalf("difference size=%d, want 1", AsOrdMap(diff).size)
	}
	if v, ok := OrdMapLookupStr("only_in_other", diff); !ok || v.IntVal != 9 {
		t.Fatalf("difference only_in_other=%v,%v want 9", v, ok)
	}
	filt := OrdMapFilterWithKeyStr(inter, func(k string, _ Value) bool { return k == "abcde" })
	if AsOrdMap(filt).size != 1 {
		t.Fatalf("filter size=%d, want 1", AsOrdMap(filt).size)
	}
}

func TestOrdMapIntFastPathsAndSingletonZeroAlloc(t *testing.T) {
	// 1. OrdMapLookupIntFast across empty, dense flat, sparse flat, and multi-level tree.
	if v, ok, done := OrdMapLookupIntFast(0, OrdMapEmptyVal); done || ok || v != (Value{}) {
		t.Fatalf("empty OrdMapLookupIntFast = (%v,%v,%v)", v, ok, done)
	}
	denseKeys := []int64{10, 11, 12, 13, 14}
	denseVals := []Value{Int(100), Int(110), Int(120), Int(130), Int(140)}
	denseMap := OrdMapVal(ordIntFlatFromSorted(denseKeys, denseVals))
	for i, k := range denseKeys {
		v, ok, done := OrdMapLookupIntFast(k, denseMap)
		if !done || !ok || v.IntVal != denseVals[i].IntVal {
			t.Fatalf("dense fast lookup(%d) = (%v,%v,%v)", k, v, ok, done)
		}
	}
	if _, ok, done := OrdMapLookupIntFast(9, denseMap); !done || ok {
		t.Fatalf("dense out-of-range low fast lookup = (%v,%v)", ok, done)
	}
	if _, ok, done := OrdMapLookupIntFast(15, denseMap); !done || ok {
		t.Fatalf("dense out-of-range high fast lookup = (%v,%v)", ok, done)
	}

	// Large B-tree: fast path may return done=false and slow path must still return exact value.
	bigKeys := make([]int64, 300)
	bigVals := make([]Value, 300)
	for i := range bigKeys {
		bigKeys[i] = int64(i * 5)
		bigVals[i] = Int(int64(i*7 + 1))
	}
	bigMap := OrdMapVal(ordIntBulkLoad(bigKeys, bigVals))
	for _, k := range []int64{0, 250, 1495, 3, -1, 9999} {
		v, ok, done := OrdMapLookupIntFast(k, bigMap)
		if !done {
			v, ok = OrdMapLookupInt(k, bigMap)
		}
		wv, wok := OrdMapLookupInt(k, bigMap)
		if ok != wok || v != wv {
			t.Fatalf("bigMap fast+slow lookup(%d) = (%v,%v), want (%v,%v)", k, v, ok, wv, wok)
		}
	}

	// 2. OrdMapBeginIntSingleton (smallBits mode, 0 heap allocations) + InsertSmallBitsFast + MemberFast.
	unitVal := Any(nil)
	if allocs := testing.AllocsPerRun(100, func() {
		tx := OrdMapBeginIntSingleton(42, unitVal)
		if !tx.InsertSmallBitsFast(0, unitVal) || !tx.InsertSmallBitsFast(1023, unitVal) {
			t.Fatal("InsertSmallBitsFast failed in range")
		}
		m, done := tx.MemberFast(42)
		if !done || !m {
			t.Fatal("MemberFast(42) miss")
		}
	}); allocs != 0 {
		t.Fatalf("OrdMapBeginIntSingleton + InsertSmallBitsFast allocated %v, want 0", allocs)
	}

	txSB := OrdMapBeginIntSingleton(7, unitVal)
	if txSB.mode != ordIntTxSmallBits || txSB.Size() != 1 {
		t.Fatalf("expected smallBits mode size 1, got mode=%d size=%d", txSB.mode, txSB.Size())
	}
	if !txSB.InsertSmallBitsFast(7, unitVal) || txSB.Size() != 1 {
		t.Fatalf("duplicate InsertSmallBitsFast changed size to %d", txSB.Size())
	}
	if !txSB.InsertSmallBitsFast(512, unitVal) || txSB.Size() != 2 {
		t.Fatalf("new InsertSmallBitsFast failed, size=%d", txSB.Size())
	}
	if txSB.InsertSmallBitsFast(1024, unitVal) {
		t.Fatalf("InsertSmallBitsFast unexpectedly accepted out-of-range key 1024")
	}
	// Fallback Insert spills cleanly to tree.
	txSB.Insert(1024, unitVal)
	if txSB.mode != ordIntTxTree || txSB.Size() != 3 {
		t.Fatalf("spill after InsertSmallBitsFast miss: mode=%d size=%d", txSB.mode, txSB.Size())
	}
	if _, done := txSB.MemberFast(7); done {
		t.Fatalf("MemberFast should return done=false in tree mode")
	}
	if !txSB.Member(7) || !txSB.Member(512) || !txSB.Member(1024) || txSB.Member(8) {
		t.Fatalf("post-spill membership mismatch")
	}

	// Non-unit singleton or negative/large key must still work via OrdMapBeginIntSingleton.
	txVal := OrdMapBeginIntSingleton(5, Int(55))
	txVal.Insert(6, Int(66))
	finVal := txVal.Finish()
	if v, ok := OrdMapLookupInt(5, finVal); !ok || v.IntVal != 55 {
		t.Fatalf("non-unit singleton lookup(5) = (%v,%v)", v, ok)
	}
	if v, ok := OrdMapLookupInt(6, finVal); !ok || v.IntVal != 66 {
		t.Fatalf("non-unit singleton lookup(6) = (%v,%v)", v, ok)
	}
	txNeg := OrdMapBeginIntSingleton(-3, unitVal)
	if !txNeg.Member(-3) || txNeg.Size() != 1 {
		t.Fatalf("negative key singleton failed")
	}

	// 3. InsertDenseFast + LookupFast on dense tx.
	txDense := OrdMapBeginInt(denseMap)
	if !txDense.InsertDenseFast(12, Int(999)) {
		t.Fatal("InsertDenseFast(12) failed on existing dense key")
	}
	if v, ok, done := txDense.LookupFast(12); !done || !ok || v.IntVal != 999 {
		t.Fatalf("LookupFast(12) = (%v,%v,%v)", v, ok, done)
	}
	if _, ok, done := txDense.LookupFast(99); !done || ok {
		t.Fatalf("LookupFast(99) = (%v,%v)", ok, done)
	}
	if txDense.InsertDenseFast(99, Int(1)) {
		t.Fatal("InsertDenseFast(99) should decline out-of-range key")
	}
	// Original denseMap remains unchanged.
	if v, ok := OrdMapLookupInt(12, denseMap); !ok || v.IntVal != 120 {
		t.Fatalf("denseMap mutated: (%v,%v)", v, ok)
	}
}

func TestOrdStrOAMapTinyCompactAndUnionWithStrIntAdd(t *testing.T) {
	// 1. Persistent tiny OrdMapInsertStr (size <= 4) keeps compact strOA (slots == nil)
	// and preserves immutability across updates, lookups, and growth past 4 entries.
	tiny1 := OrdMapInsertStr("b", Int(2), OrdMapEmptyVal)
	tiny2 := OrdMapInsertStr("a", Int(1), tiny1)
	tiny3 := OrdMapInsertStr("c", Int(3), tiny2)
	tinyVal := OrdMapInsertStr("b", Int(20), tiny3) // update existing key
	tinyOM := AsOrdMap(tinyVal)
	if tinyOM.strOA == nil || tinyOM.strOA.slots != nil || tinyOM.size != 3 {
		t.Fatalf("expected compact tiny strOA with nil slots and size 3, got strOA=%v size=%d", tinyOM.strOA, tinyOM.size)
	}
	if v, ok := OrdMapLookupStr("b", tinyVal); !ok || v.IntVal != 20 {
		t.Fatalf("tiny lookup b = (%v,%v), want 20", v, ok)
	}
	if v, ok := OrdMapLookupStr("b", tiny3); !ok || v.IntVal != 2 {
		t.Fatalf("tiny3 mutated by update: (%v,%v), want 2", v, ok)
	}
	if _, ok := OrdMapLookupStr("missing", tinyVal); ok {
		t.Fatal("tiny lookup found missing key")
	}

	// Grow past 4 entries via OrdMapBeginStrCap: allocates hash slots cleanly while keeping tinyVal immutable.
	txGrow := OrdMapBeginStrCap(tinyVal, 4, false)
	txGrow.Insert("d", Int(4))
	txGrow.Insert("e", Int(5))
	txGrow.Insert("f", Int(6))
	grownVal := txGrow.Finish()
	if AsOrdMap(grownVal).size != 6 || AsOrdMap(tinyVal).size != 3 {
		t.Fatalf("grown size=%d tiny size=%d", AsOrdMap(grownVal).size, AsOrdMap(tinyVal).size)
	}
	if AsOrdMap(grownVal).strOA == nil || AsOrdMap(grownVal).strOA.slots == nil {
		t.Fatalf("expected hash slots allocated once size > 4")
	}

	// 2. UnionWithStrIntAdd combining tiny strOA, larger strOA, valRoot, and empty maps.
	valRootMap := OrdMapEmptyVal
	for i := 0; i < 6; i++ {
		valRootMap = OrdMapInsertStr(fmt.Sprintf("v_%d", i), Int(1), valRootMap)
	}
	valRootMap = OrdMapInsertStr("a", Int(100), valRootMap)
	valRootMap = OrdMapInsertStr("z", Int(7), valRootMap)

	acc := OrdMapBeginStrCap(OrdMapEmptyVal, 512, true)
	acc.UnionWithStrIntAdd(OrdMapEmptyVal)
	acc.UnionWithStrIntAdd(tinyVal)    // a:1, b:20, c:3
	acc.UnionWithStrIntAdd(grownVal)   // a:2, b:40, c:6, d:4, e:5, f:6
	acc.UnionWithStrIntAdd(valRootMap) // a:102, b:40, c:6, d:4, e:5, f:6, z:7, v_0..v_5:1
	res := acc.Finish()

	want := map[string]int64{"a": 102, "b": 40, "c": 6, "d": 4, "e": 5, "f": 6, "z": 7}
	for i := 0; i < 6; i++ {
		want[fmt.Sprintf("v_%d", i)] = 1
	}
	if int(OrdMapSize(res)) != len(want) {
		t.Fatalf("UnionWithStrIntAdd size=%d, want %d", OrdMapSize(res), len(want))
	}
	for k, wv := range want {
		if v, ok := OrdMapLookupStr(k, res); !ok || v.IntVal != wv {
			t.Fatalf("UnionWithStrIntAdd[%q] = (%v,%v), want %d", k, v, ok, wv)
		}
	}
	// Verify inputs untouched
	if v, ok := OrdMapLookupStr("a", tinyVal); !ok || v.IntVal != 1 {
		t.Fatalf("tinyVal mutated: %v,%v", v, ok)
	}
	if v, ok := OrdMapLookupStr("a", valRootMap); !ok || v.IntVal != 100 {
		t.Fatalf("valRootMap mutated: %v,%v", v, ok)
	}
}
