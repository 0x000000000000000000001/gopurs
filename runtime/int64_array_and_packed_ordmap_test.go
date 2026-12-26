package gopurs_runtime

import (
	"fmt"
	"sync"
	"testing"
	"unsafe"
)

func TestInt64ArrayZeroCopy(t *testing.T) {
	empty := Int64Array(nil)
	if empty.Type != TypeIntArray || empty.IntVal != 0 {
		t.Fatalf("empty Int64Array expected TypeIntArray len 0, got Type=%d len=%d", empty.Type, empty.IntVal)
	}
	src := make([]int64, 256)
	for i := range src {
		src[i] = int64(i * 3)
	}
	v := Int64Array(src)
	if v.Type != TypeIntArray || v.IntVal != 256 {
		t.Fatalf("Int64Array(256) expected TypeIntArray len 256, got Type=%d len=%d", v.Type, v.IntVal)
	}
	borrowed := BorrowIntArray(v)
	if len(borrowed) != 256 || unsafe.SliceData(borrowed) != unsafe.SliceData(src) {
		t.Fatalf("BorrowIntArray(Int64Array(src)) must be zero-copy")
	}
}

func TestIntArrayBorrowZeroCopyNoPingPong(t *testing.T) {
	if empty := IntArray(nil); empty.Type != TypeIntArray || empty.IntVal != 0 {
		t.Fatalf("IntArray(nil) expected TypeIntArray len 0, got Type=%d len=%d", empty.Type, empty.IntVal)
	}
	if got := BorrowIntArray(IntArray(nil)); len(got) != 0 {
		t.Fatalf("BorrowIntArray(IntArray(nil)) expected empty, got len=%d", len(got))
	}
	for _, n := range []int{1, 16, 17, 256, 4096} {
		src := make([]int64, n)
		for i := range src {
			src[i] = int64(i - 5)
		}
		v := IntArray(src)
		if v.Type != TypeIntArray || v.IntVal != int64(n) {
			t.Fatalf("IntArray(%d) expected TypeIntArray, got Type=%d len=%d", n, v.Type, v.IntVal)
		}
		borrowed := BorrowIntArray(v)
		if len(borrowed) != n || unsafe.SliceData(borrowed) != unsafe.SliceData(src) {
			t.Fatalf("BorrowIntArray(IntArray(%d)) must be zero-copy", n)
		}
		var sink []int64
		allocs := testing.AllocsPerRun(50, func() {
			sink = BorrowIntArray(IntArray(src))
		})
		if allocs != 0 || len(sink) != n {
			t.Fatalf("BorrowIntArray(IntArray(%d)) allocated %.1f times/op, want 0", n, allocs)
		}
	}
	// Wide int64 values outside int32 range must also round-trip zero-copy.
	wide := make([]int64, 64)
	wide[0] = 1 << 40
	wide[63] = -(1 << 41)
	if borrowed := BorrowIntArray(IntArray(wide)); len(borrowed) != 64 || borrowed[0] != 1<<40 || borrowed[63] != -(1<<41) || unsafe.SliceData(borrowed) != unsafe.SliceData(wide) {
		t.Fatalf("wide IntArray/BorrowIntArray round-trip failed")
	}
}

func TestLookupPackedAndInsertPackedBCEFree(t *testing.T) {
	// Empty view must safely return miss.
	var emptyView OrdStrShortView
	if _, ok := emptyView.LookupPacked(packStr7("a")); ok {
		t.Fatalf("empty OrdStrShortView unexpectedly hit")
	}

	keys := make([]string, 0, 200)
	for i := 0; i < 200; i++ {
		keys = append(keys, fmt.Sprintf("w%03d", i))
	}
	setMap := OrdMapFromStrArraySet(keys)
	view, ok := OrdMapBorrowStrShort(setMap)
	if !ok {
		t.Fatalf("OrdMapBorrowStrShort failed")
	}
	for _, k := range keys {
		got, found := view.LookupPacked(packStr7(k))
		if !found || got != k {
			t.Fatalf("LookupPacked(%q) = (%q, %v)", k, got, found)
		}
	}
	if _, found := view.LookupPacked(packStr7("zzzz")); found {
		t.Fatalf("LookupPacked unexpectedly hit missing key")
	}

	// Owned packed insert across multiple growth tiers (16 -> 64 -> 256 -> 512).
	m := OrdMapEnterOwned(OrdMapInsertStr("seed", Int(0), OrdMapEmptyVal))
	for i := 0; i < 300; i++ {
		pk := packStr7(fmt.Sprintf("k%03d", i))
		var inserted bool
		m, inserted = OrdMapInsertPackedStrIntIfAbsent(pk, int64(i+1), m)
		if !inserted {
			t.Fatalf("expected fresh insert for i=%d", i)
		}
		// Duplicate must report false and keep original value.
		m, inserted = OrdMapInsertPackedStrIntIfAbsent(pk, int64(999999), m)
		if inserted {
			t.Fatalf("expected duplicate insert false for i=%d", i)
		}
	}
	if OrdMapSize(m) != 301 {
		t.Fatalf("expected size 301, got %d", OrdMapSize(m))
	}
	for i := 0; i < 300; i++ {
		v, found := OrdMapLookupStr(fmt.Sprintf("k%03d", i), m)
		if !found || v.IntVal != int64(i+1) {
			t.Fatalf("lookup k%03d = (%v, %v), want %d", i, v, found, i+1)
		}
	}

	// Non-owned (sealed) fallback must still preserve persistence.
	sealed := OrdMapSealOwned(m)
	m2, ins := OrdMapInsertPackedStrIntIfAbsent(packStr7("extra"), 777, sealed)
	if !ins || OrdMapMemberStr("extra", sealed) {
		t.Fatalf("sealed fallback failed: ins=%v mutatedOrig=%v", ins, OrdMapMemberStr("extra", sealed))
	}
	if v, found := OrdMapLookupStr("extra", m2); !found || v.IntVal != 777 {
		t.Fatalf("sealed fallback lookup mismatch: %v %v", v, found)
	}
}

func TestValueStackPoolGrowAndClear(t *testing.T) {
	runOne := func(depth int) error {
		var inlineBuf [64]Value
		stk := inlineBuf[:0]
		var pool *[]Value
		for i := 0; i < depth; i++ {
			v := Int(int64(i * 7))
			if len(stk) < cap(stk) {
				stk = stk[:len(stk)+1]
				stk[len(stk)-1] = v
			} else {
				stk = GrowValueStack(stk, &pool, v)
			}
		}
		if len(stk) != depth {
			return fmt.Errorf("len=%d want %d", len(stk), depth)
		}
		for i := depth - 1; i >= 0; i-- {
			top := stk[len(stk)-1]
			stk = stk[:len(stk)-1]
			if top.IntVal != int64(i*7) {
				return fmt.Errorf("pop %d got %d want %d", i, top.IntVal, i*7)
			}
		}
		if pool != nil {
			PutValueStack(pool)
		}
		return nil
	}

	// Shallow stack stays inline (never allocates pool).
	if err := runOne(32); err != nil {
		t.Fatal(err)
	}
	// Deep stack exercises multiple growths (64 -> 512 -> 1024 -> 2048) and pool reuse.
	var wg sync.WaitGroup
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for r := 0; r < 20; r++ {
				if err := runOne(1200 + id*100); err != nil {
					t.Errorf("goroutine %d: %v", id, err)
				}
			}
		}(g)
	}
	wg.Wait()
}

func TestAppendGrowFastAndSlow(t *testing.T) {
	buf := make([]string, 0, 8)
	ptr0 := unsafe.SliceData(buf)
	for i := 0; i < 8; i++ {
		buf = AppendGrow(buf, "x")
	}
	if len(buf) != 8 || unsafe.SliceData(buf) != ptr0 {
		t.Fatalf("AppendGrow fast path reallocated when len < cap")
	}
	buf = AppendGrow(buf, "overflow")
	if len(buf) != 9 || buf[8] != "overflow" {
		t.Fatalf("AppendGrow slow path failed: len=%d last=%q", len(buf), buf[8])
	}
}
