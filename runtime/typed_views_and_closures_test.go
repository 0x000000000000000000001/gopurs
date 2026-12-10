package gopurs_runtime

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

func TestWave6BorrowTypedSliceFastAndFallback(t *testing.T) {
	type order struct {
		ID    int64
		Price int64
		Qty   int64
	}
	boxOrder := func(o order) Value {
		return RecordDict3("ID", "Price", "Qty", Int(o.ID), Int(o.Price), Int(o.Qty))
	}
	unboxCalls := 0
	unboxOrder := func(v Value) order {
		unboxCalls++
		return order{
			ID:    RecordGet(v, "ID").IntVal,
			Price: RecordGet(v, "Price").IntVal,
			Qty:   RecordGet(v, "Qty").IntVal,
		}
	}

	orig := []order{{1, 100, 5}, {2, 102, 7}, {3, 99, 11}}
	typedVal := BoxTypedSlice(orig, boxOrder)
	got := BorrowTypedSlice(typedVal, unboxOrder)
	if unboxCalls != 0 {
		t.Fatalf("expected 0 unbox calls on TypeTypedArray fast path, got %d", unboxCalls)
	}
	if len(got) != 3 || got[0] != orig[0] || got[2] != orig[2] {
		t.Fatalf("BorrowTypedSlice fast path mismatch: %+v", got)
	}

	boxedVal := Array([]Value{boxOrder(orig[0]), boxOrder(orig[1])})
	gotBoxed := BorrowTypedSlice(boxedVal, unboxOrder)
	if unboxCalls != 2 || len(gotBoxed) != 2 || gotBoxed[1] != orig[1] {
		t.Fatalf("BorrowTypedSlice fallback mismatch: calls=%d got=%+v", unboxCalls, gotBoxed)
	}

	emptyGot := BorrowTypedSlice(Array(nil), unboxOrder)
	if len(emptyGot) != 0 || unboxCalls != 2 {
		t.Fatalf("BorrowTypedSlice empty mismatch: len=%d calls=%d", len(emptyGot), unboxCalls)
	}
}

func TestWave6TypedOAIntStrTupleMapsAndConcurrency(t *testing.T) {
	type item struct {
		Qty   int64
		Price int64
		Name  string
	}
	var boxCount, unboxCount atomic.Int64
	boxItem := func(it item) Value {
		boxCount.Add(1)
		return RecordDict3("Qty", "Price", "Name", Int(it.Qty), Int(it.Price), Str(it.Name))
	}
	unboxItem := func(v Value) item {
		unboxCount.Add(1)
		return item{
			Qty:   RecordGet(v, "Qty").IntVal,
			Price: RecordGet(v, "Price").IntVal,
			Name:  RecordGet(v, "Name").StrVal(),
		}
	}

	// 1. Owned Int typedOA: zero box/unbox across insert, lookup, backward-shift delete, MapValuesTyped, FindMin/Max
	m := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := int64(0); i < 60; i++ {
		m = OrdMapInsertIntTyped(i, item{Qty: i, Price: i * 10, Name: "ok"}, m, boxItem)
	}
	for step := int64(0); step < 200; step++ {
		m = OrdMapDeleteInt(step, m)
		ins := step + 60
		m = OrdMapInsertIntTyped(ins, item{Qty: ins, Price: ins * 10, Name: "ok"}, m, boxItem)
	}
	m = OrdMapMapValuesTyped(func(it item) item {
		it.Price += 5
		return it
	}, m, boxItem, unboxItem)
	if boxCount.Load() != 0 || unboxCount.Load() != 0 {
		t.Fatalf("expected 0 box/unbox calls during owned Int typedOA churn+mapValues, got box=%d unbox=%d", boxCount.Load(), unboxCount.Load())
	}
	if OrdMapSize(m) != 60 {
		t.Fatalf("expected size 60, got %d", OrdMapSize(m))
	}
	if got, ok := OrdMapLookupIntTyped(200, m, unboxItem); !ok || got.Qty != 200 || got.Price != 2005 {
		t.Fatalf("OrdMapLookupIntTyped(200) mismatch: (%+v, %v)", got, ok)
	}
	if minK, minV, ok := OrdMapFindMinIntTyped(m, unboxItem); !ok || minK != 200 || minV.Price != 2005 {
		t.Fatalf("OrdMapFindMinIntTyped mismatch: (%d, %+v, %v)", minK, minV, ok)
	}
	if maxK, maxV, ok := OrdMapFindMaxIntTyped(m, unboxItem); !ok || maxK != 259 || maxV.Price != 2595 {
		t.Fatalf("OrdMapFindMaxIntTyped mismatch: (%d, %+v, %v)", maxK, maxV, ok)
	}
	if boxCount.Load() != 0 || unboxCount.Load() != 0 {
		t.Fatalf("expected 0 box/unbox calls after FindMin/Max/Lookup, got box=%d unbox=%d", boxCount.Load(), unboxCount.Load())
	}

	// Seal and verify immutability + concurrent untyped reads under -race
	sealed := OrdMapSealOwned(m)
	mapped := OrdMapMapValuesTyped(func(it item) item {
		it.Qty += 1000
		return it
	}, sealed, boxItem, unboxItem)
	if got, ok := OrdMapLookupIntTyped(200, sealed, unboxItem); !ok || got.Qty != 200 {
		t.Fatalf("sealed map mutated by MapValuesTyped: %+v", got)
	}
	if got, ok := OrdMapLookupIntTyped(200, mapped, unboxItem); !ok || got.Qty != 1200 {
		t.Fatalf("mapped sealed map mismatch: %+v", got)
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := 0; it < 16; it++ {
				ks := OrdMapKeys(sealed)
				if len(ks) != 60 || ks[0].IntVal != 200 || ks[59].IntVal != 259 {
					t.Errorf("concurrent OrdMapKeys mismatch: len=%d", len(ks))
				}
				v, ok := OrdMapLookupInt(200, sealed)
				if !ok || RecordGet(v, "Price").IntVal != 2005 {
					t.Errorf("concurrent OrdMapLookupInt mismatch: ok=%v", ok)
				}
			}
		}()
	}
	wg.Wait()

	// 2. OrdMapBeginIntTyped batch builder
	boxCount.Store(0)
	unboxCount.Store(0)
	tx := OrdMapBeginIntTyped(OrdMapEmptyVal, 64, boxItem)
	for i := int64(1); i <= 40; i++ {
		tx.Insert(i, item{Qty: i, Price: i * 3, Name: "b"})
	}
	built := tx.Finish()
	if got, ok := OrdMapLookupIntTyped(25, built, unboxItem); !ok || got.Price != 75 {
		t.Fatalf("OrdMapBeginIntTyped lookup mismatch: (%+v,%v)", got, ok)
	}
	if boxCount.Load() != 0 || unboxCount.Load() != 0 {
		t.Fatalf("expected 0 box/unbox calls in BeginIntTyped, got box=%d unbox=%d", boxCount.Load(), unboxCount.Load())
	}

	// 3. String typedOA: insert, lookup, delete, MapValuesTyped, Keys
	ms := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := 0; i < 40; i++ {
		ms = OrdMapInsertStrTyped(fmt.Sprintf("k%02d", i), item{Qty: int64(i), Price: int64(i * 2), Name: "s"}, ms, boxItem)
	}
	for i := 0; i < 15; i++ {
		ms = OrdMapDeleteStr(fmt.Sprintf("k%02d", i), ms)
	}
	ms = OrdMapMapValuesTyped(func(it item) item { it.Qty += 10; return it }, ms, boxItem, unboxItem)
	if got, ok := OrdMapLookupStrTyped("k20", ms, unboxItem); !ok || got.Qty != 30 {
		t.Fatalf("OrdMapLookupStrTyped mismatch: (%+v, %v)", got, ok)
	}
	if _, ok := OrdMapLookupStrTyped("k05", ms, unboxItem); ok {
		t.Fatal("deleted string key still found")
	}
	if boxCount.Load() != 0 || unboxCount.Load() != 0 {
		t.Fatalf("expected 0 box/unbox calls in Str typedOA, got box=%d unbox=%d", boxCount.Load(), unboxCount.Load())
	}
	msSealed := OrdMapSealOwned(ms)
	if ks := OrdMapKeys(msSealed); len(ks) != 25 || ks[0].StrVal() != "k15" || ks[24].StrVal() != "k39" {
		t.Fatalf("OrdMapKeys on sealed Str typedOA mismatch: len=%d", len(ks))
	}

	// 4. Tuple(Int,Int) typedOA: insert, lookup, delete, MapValuesTyped, Keys
	boxCount.Store(0)
	unboxCount.Store(0)
	boxKey := func(a, b int64) Value { return RecordDict2("a", "b", Int(a), Int(b)) }
	extKey := func(v Value) (int64, int64) { return RecordGet(v, "a").IntVal, RecordGet(v, "b").IntVal }
	mt := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := int64(0); i < 30; i++ {
		mt = OrdMapInsertTupleIntIntTyped(i%5, i, item{Qty: i, Price: i * 7, Name: "t"}, mt, boxKey, extKey, boxItem)
	}
	mt = OrdMapDeleteTupleIntInt(0, 0, mt, extKey)
	if got, ok := OrdMapLookupTupleIntIntTyped(2, 12, mt, extKey, unboxItem); !ok || got.Price != 84 {
		t.Fatalf("OrdMapLookupTupleIntIntTyped mismatch: (%+v, %v)", got, ok)
	}
	if boxCount.Load() != 0 || unboxCount.Load() != 0 {
		t.Fatalf("expected 0 box/unbox calls in TupleII typedOA, got box=%d unbox=%d", boxCount.Load(), unboxCount.Load())
	}
	mtSealed := OrdMapSealOwned(mt)
	if vs := OrdMapValues(mtSealed); len(vs) != 29 {
		t.Fatalf("OrdMapValues on sealed TupleII typedOA mismatch: len=%d", len(vs))
	}
}

func TestWave6StringHelpersAndMemberKey(t *testing.T) {
	// 1. AppendGrow (small elem gets cap 4, large struct keeps standard append growth)
	var s []string
	s = AppendGrow(s, "a")
	if len(s) != 1 || cap(s) != 4 || s[0] != "a" {
		t.Fatalf("AppendGrow string initial cap mismatch: len=%d cap=%d", len(s), cap(s))
	}
	for i := 0; i < 10; i++ {
		s = AppendGrow(s, "x")
	}
	if len(s) != 11 {
		t.Fatalf("AppendGrow len mismatch: %d", len(s))
	}
	type bigStruct struct{ A, B, C, D, E int64 }
	var bs []bigStruct
	bs = AppendGrow(bs, bigStruct{A: 1})
	if len(bs) != 1 || cap(bs) != 1 {
		t.Fatalf("AppendGrow bigStruct should not over-allocate: len=%d cap=%d", len(bs), cap(bs))
	}
	if StringIndex("hello\nworld", "\n") != 5 || StringIndex("abc", ",") != -1 {
		t.Fatalf("StringIndex mismatch")
	}

	// 2. SpanOrBytesToString & SpanOrBytesLen
	src := "hello,world"
	var stackBuf [64]byte
	buf := stackBuf[:0]
	if got := SpanOrBytesToString(src, -1, 0, buf); got != "" {
		t.Fatalf("empty span expected empty, got %q", got)
	}
	if got := SpanOrBytesToString(src, 0, 5, buf); got != "hello" {
		t.Fatalf("active span expected hello, got %q", got)
	}
	if l := SpanOrBytesLen(6, 11, buf); l != 5 {
		t.Fatalf("active span len expected 5, got %d", l)
	}
	buf = AppendStr(buf, "a\"b")
	if got := SpanOrBytesToString(src, -2, 0, buf); got != "a\"b" || SpanOrBytesLen(-2, 0, buf) != 3 {
		t.Fatalf("spilled span mismatch: %q len=%d", got, SpanOrBytesLen(-2, 0, buf))
	}

	// 3. StringIsCachedASCII substring hit + non-ASCII rejection + no eviction by short string
	var b []byte
	for i := 0; i < 400; i++ {
		b = append(b, byte('a'+(i%26)))
	}
	doc := string(b)
	if !StringIsASCIISlow(doc) {
		t.Fatalf("expected doc to be ASCII")
	}
	if !stringInCachedASCII(doc[10:45]) || !StringIsASCII(doc[10:45]) {
		t.Fatalf("expected substring of cached ASCII doc to hit stringInCachedASCII")
	}
	if !stringInCachedASCII("") {
		t.Fatalf("expected empty string to hit stringInCachedASCII")
	}
	// Short ASCII string must not evict large cached doc
	shortStr := string([]byte("0123456789012345678901234567890123456789"))
	if !StringIsASCIISlow(shortStr) {
		t.Fatalf("shortStr should be ASCII")
	}
	if !stringInCachedASCII(doc[100:130]) {
		t.Fatalf("short string unexpectedly evicted large cached ASCII doc")
	}
	nonAscii := "hello café"
	if stringInCachedASCII(nonAscii) || StringIsASCIISlow(nonAscii) {
		t.Fatalf("non-ASCII string must not pass ASCII check")
	}

	// 4. OrdMapMemberStr / OrdMapMemberStr2Key / OrdMapMemberStr3Key
	m := OrdMapFromStrArraySet([]string{"aaaa", "aaab", "aaba", "longprefix_mid_longsuffix_1234567890"})
	if !OrdMapMemberStr("aaab", m) || OrdMapMemberStr("zzzz", m) {
		t.Fatalf("OrdMapMemberStr mismatch")
	}
	if k, ok := OrdMapMemberStr2Key("aa", "ba", m); !ok || k != "aaba" {
		t.Fatalf("OrdMapMemberStr2Key mismatch: (%q, %v)", k, ok)
	}
	if k, ok := OrdMapMemberStr3Key("aa", "a", "b", m); !ok || k != "aaab" {
		t.Fatalf("OrdMapMemberStr3Key short mismatch: (%q, %v)", k, ok)
	}
	if k, ok := OrdMapMemberStr3Key("longprefix_", "mid", "_longsuffix_1234567890", m); !ok || k != "longprefix_mid_longsuffix_1234567890" {
		t.Fatalf("OrdMapMemberStr3Key long mismatch: (%q, %v)", k, ok)
	}
	if _, ok := OrdMapMemberStr3Key("aa", "z", "b", m); ok {
		t.Fatalf("OrdMapMemberStr3Key expected miss")
	}
}

func testCap1Add(c int64, arg Value) Value {
	return Int(c + arg.IntVal)
}

func testCap2Combine(c1, c2 int64, arg Value) Value {
	return Int(c1*1000 + c2*10 + arg.IntVal)
}

func testCap2Packed(p int64, arg Value) Value {
	return testCap2Combine(int64(int32(p)), p>>32, arg)
}

func testCap1Curried(c int64, a Value) Value {
	return FuncCapInt2(testCap2Packed, testCap2Combine, c, a.IntVal)
}

func TestWave6FuncCapIntZeroAllocAndSemantics(t *testing.T) {
	// 1. Single int64 capture including extremes and negative values.
	for _, c := range []int64{0, 1, -1, math.MinInt32, math.MaxInt32, math.MinInt64, math.MaxInt64, 1 << 50, -(1 << 50)} {
		fn := FuncCapInt(testCap1Add, c)
		if fn.Type != TypeFuncCapInt {
			t.Fatalf("expected TypeFuncCapInt, got %d", fn.Type)
		}
		got := Apply(fn, Int(7)).IntVal
		if got != c+7 {
			t.Fatalf("FuncCapInt(%d)(7) = %d, want %d", c, got, c+7)
		}
		if fn.AnyVal() != fn {
			t.Fatalf("AnyVal must preserve FuncCapInt Value")
		}
	}

	// 2. Two int32 captures pack into TypeFuncCapInt; wide 64-bit values fall back soundly.
	pairs := [][2]int64{
		{0, 0},
		{1, -1},
		{-1, 1},
		{-5, -123456},
		{math.MinInt32, math.MaxInt32},
		{math.MaxInt32, math.MinInt32},
		{math.MinInt32, math.MinInt32},
		{math.MaxInt32, math.MaxInt32},
		{int64(math.MaxInt32) + 1, 5},
		{5, int64(math.MinInt32) - 1},
		{1 << 45, -(1 << 44)},
		{math.MaxInt64, 0},
		{0, math.MinInt64},
		{math.MinInt64, math.MaxInt64},
	}
	for _, p := range pairs {
		c1, c2 := p[0], p[1]
		fn := FuncCapInt2(testCap2Packed, testCap2Combine, c1, c2)
		in32 := int64(int32(c1)) == c1 && int64(int32(c2)) == c2
		if in32 && fn.Type != TypeFuncCapInt {
			t.Fatalf("expected packed TypeFuncCapInt for (%d, %d), got %d", c1, c2, fn.Type)
		}
		if !in32 && fn.Type != TypeFunc {
			t.Fatalf("expected fallback TypeFunc for wide (%d, %d), got %d", c1, c2, fn.Type)
		}
		got := Apply(fn, Int(3)).IntVal
		want := c1*1000 + c2*10 + 3
		if got != want {
			t.Fatalf("FuncCapInt2(%d, %d)(3) = %d, want %d", c1, c2, got, want)
		}
	}

	// 3. Currying through Apply2, WithFunctionData, CountedIterApply, CountedIntApply.
	curried := FuncCapInt(testCap1Curried, 4)
	if got := Apply2(curried, Int(5), Int(6)).IntVal; got != 4*1000+5*10+6 {
		t.Fatalf("Apply2 on FuncCapInt = %d, want 4056", got)
	}
	withData := WithFunctionData(FuncCapInt(testCap1Add, 11), "meta")
	if got := Apply(withData, Int(31)).IntVal; got != 42 {
		t.Fatalf("Apply(WithFunctionData(FuncCapInt)) = %d, want 42", got)
	}
	if meta, ok := FunctionData[string](withData); !ok || meta != "meta" {
		t.Fatalf("FunctionData mismatch: %q %v", meta, ok)
	}
	if got := CountedIterApply(5, FuncCapInt(testCap1Add, 3), Int(10)).IntVal; got != 25 {
		t.Fatalf("CountedIterApply(FuncCapInt) = %d, want 25", got)
	}
	if got := CountedIntApply(5, FuncCapInt(testCap1Add, 3), 10); got != 25 {
		t.Fatalf("CountedIntApply(FuncCapInt) = %d, want 25", got)
	}

	// 4. GC survival & concurrency safety.
	var retained [16]Value
	for i := range retained {
		retained[i] = FuncCapInt2(testCap2Packed, testCap2Combine, int64(i), int64(-i))
	}
	runtime.GC()
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				k := (id + i) & 15
				if got := Apply(retained[k], Int(2)).IntVal; got != int64(k)*1000+int64(-k)*10+2 {
					t.Errorf("concurrent FuncCapInt2 mismatch at %d: %d", k, got)
				}
			}
		}(g)
	}
	wg.Wait()

	// 5. Verify zero heap allocations for FuncCapInt and packed FuncCapInt2.
	var sink Value
	a1 := testing.AllocsPerRun(100, func() {
		f := FuncCapInt(testCap1Add, 123456)
		sink = Apply(f, Int(7))
	})
	a2 := testing.AllocsPerRun(100, func() {
		f := FuncCapInt2(testCap2Packed, testCap2Combine, -42, 9999)
		sink = Apply(f, Int(3))
	})
	_ = sink
	if a1 != 0 || a2 != 0 {
		t.Fatalf("expected 0 allocs/run for FuncCapInt and packed FuncCapInt2, got a1=%.1f a2=%.1f", a1, a2)
	}
}

func TestWave6TypedOrdMapItemsAndOwnedSlots(t *testing.T) {
	type item struct {
		cat   int64
		price int64
	}
	boxCalls := 0
	boxItem := func(it item) Value {
		boxCalls++
		return RecordDict2("cat", "price", Int(it.cat), Int(it.price))
	}
	unboxCalls := 0
	unboxItem := func(v Value) item {
		unboxCalls++
		return item{cat: RecordGet(v, "cat").IntVal, price: RecordGet(v, "price").IntVal}
	}

	// 1. Int-keyed typed OrdMap: owned bitDense and OA slots mutate in place, seal hides slots,
	//    OrdMapItemsIntTyped returns sorted items with 0 box/unbox calls.
	m := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := 150; i >= 1; i-- {
		m = OrdMapInsertIntTyped(int64(i*3), item{cat: int64(i % 4), price: int64(i * 10)}, m, boxItem)
	}
	if bits, vals, ok := OrdMapOwnedIntBitDense[item](m); ok {
		for wi, w := range bits {
			for w != 0 {
				idx := (wi << 6) + TrailingZeros64(w)
				w &= w - 1
				if vals[idx].cat == 0 {
					vals[idx].price += 1
				}
			}
		}
	} else if slots, ok := OrdMapOwnedIntTypedSlots[item](m); ok && len(slots) > 0 {
		for i := range slots {
			if slots[i].Used == 1 && slots[i].Val.cat == 0 {
				slots[i].Val.price += 1
			}
		}
	} else {
		t.Fatalf("expected owned int bitDense or typed slots")
	}
	m = OrdMapSealOwned(m)
	if _, _, ok := OrdMapOwnedIntBitDense[item](m); ok {
		t.Fatalf("sealed map must not expose owned bitDense slots")
	}
	if _, ok := OrdMapOwnedIntTypedSlots[item](m); ok {
		t.Fatalf("sealed map must not expose owned typed slots")
	}
	items := OrdMapItemsIntTyped(m, unboxItem)
	if len(items) != 150 || boxCalls != 0 || unboxCalls != 0 {
		t.Fatalf("expected 150 items with 0 box/unbox calls, got len=%d box=%d unbox=%d", len(items), boxCalls, unboxCalls)
	}
	for i := 0; i < len(items); i++ {
		wantK := int64((i + 1) * 3)
		wantP := int64((i + 1) * 10)
		if (i+1)%4 == 0 {
			wantP++
		}
		if items[i].Key != wantK || items[i].Val.price != wantP {
			t.Fatalf("int item[%d] = (%d, %+v), want (%d, price=%d)", i, items[i].Key, items[i].Val, wantK, wantP)
		}
	}

	// 2. String-keyed typed OrdMap: short-string tier + long-key spill to OA slots, sorted with 0 box/unbox.
	ms := OrdMapEnterOwned(OrdMapEmptyVal)
	keys := []string{"delta", "alpha", "charlie", "bravo", "echo"}
	for idx, k := range keys {
		ms = OrdMapInsertStrTyped(k, item{cat: int64(idx), price: int64(idx * 100)}, ms, boxItem)
	}
	if pks, svals, ok := OrdMapOwnedStrShortTyped[item](ms); ok && len(pks) > 0 {
		alphaPk := packStr7("alpha")
		for i, pk := range pks {
			if pk == alphaPk {
				svals[i].price = 777
			}
		}
	} else {
		sslots, ok := OrdMapOwnedStrTypedSlots[item](ms)
		if !ok || len(sslots) == 0 {
			t.Fatalf("expected owned str typed slots")
		}
		for i := range sslots {
			if sslots[i].Hash != 0 && sslots[i].Key == "alpha" {
				sslots[i].Val.price = 777
			}
		}
	}
	ms = OrdMapSealOwned(ms)
	if _, _, ok := OrdMapOwnedStrShortTyped[item](ms); ok {
		t.Fatalf("sealed str map must not expose owned short-str typed slots")
	}
	if _, ok := OrdMapOwnedStrTypedSlots[item](ms); ok {
		t.Fatalf("sealed str map must not expose owned typed slots")
	}
	sitems := OrdMapItemsStrTyped(ms, unboxItem)
	if len(sitems) != 5 || boxCalls != 0 || unboxCalls != 0 {
		t.Fatalf("expected 5 str items with 0 box/unbox, got len=%d box=%d unbox=%d", len(sitems), boxCalls, unboxCalls)
	}
	wantKeys := []string{"alpha", "bravo", "charlie", "delta", "echo"}
	for i, wk := range wantKeys {
		if sitems[i].Key != wk {
			t.Fatalf("str item[%d].Key = %q, want %q", i, sitems[i].Key, wk)
		}
	}
	if sitems[0].Val.price != 777 {
		t.Fatalf("expected mutated alpha price 777, got %d", sitems[0].Val.price)
	}

	// 3. Fallback when map is boxed intRoot (non-typed): OrdMapItemsIntTyped must still work via unboxItem.
	mb := OrdMapInsertInt(20, boxItem(item{cat: 2, price: 200}), OrdMapInsertInt(10, boxItem(item{cat: 1, price: 100}), OrdMapEmptyVal))
	fb := OrdMapItemsIntTyped(mb, unboxItem)
	if len(fb) != 2 || fb[0].Key != 10 || fb[0].Val.price != 100 || fb[1].Key != 20 || fb[1].Val.price != 200 {
		t.Fatalf("fallback OrdMapItemsIntTyped mismatch: %+v", fb)
	}

	// 4. OrdMapValuesTyped across Int-typed, Str-typed, TupleII-typed, and boxed fallback maps.
	boxCalls, unboxCalls = 0, 0
	vi := OrdMapValuesTyped(m, unboxItem)
	if len(vi) != 150 || vi[0].price != 10 || boxCalls != 0 || unboxCalls != 0 {
		t.Fatalf("OrdMapValuesTyped int mismatch: len=%d first=%+v box=%d unbox=%d", len(vi), vi[0], boxCalls, unboxCalls)
	}
	vs := OrdMapValuesTyped(ms, unboxItem)
	if len(vs) != 5 || vs[0].price != 777 || boxCalls != 0 || unboxCalls != 0 {
		t.Fatalf("OrdMapValuesTyped str mismatch: len=%d first=%+v box=%d unbox=%d", len(vs), vs[0], boxCalls, unboxCalls)
	}
	boxKey := func(a, b int64) Value { return Int(a*100 + b) }
	extKey := func(v Value) (int64, int64) { return v.IntVal / 100, v.IntVal % 100 }
	mt := OrdMapEnterOwned(OrdMapEmptyVal)
	mt = OrdMapInsertTupleIntIntTyped(2, 1, item{cat: 2, price: 21}, mt, boxKey, extKey, boxItem)
	mt = OrdMapInsertTupleIntIntTyped(1, 5, item{cat: 1, price: 15}, mt, boxKey, extKey, boxItem)
	mt = OrdMapInsertTupleIntIntTyped(1, 2, item{cat: 1, price: 12}, mt, boxKey, extKey, boxItem)
	mt = OrdMapSealOwned(mt)
	vt := OrdMapValuesTyped(mt, unboxItem)
	if len(vt) != 3 || vt[0].price != 12 || vt[1].price != 15 || vt[2].price != 21 || boxCalls != 0 || unboxCalls != 0 {
		t.Fatalf("OrdMapValuesTyped tupleII mismatch: %+v box=%d unbox=%d", vt, boxCalls, unboxCalls)
	}
	vfb := OrdMapValuesTyped(mb, unboxItem)
	if len(vfb) != 2 || vfb[0].price != 100 || vfb[1].price != 200 {
		t.Fatalf("OrdMapValuesTyped fallback mismatch: %+v", vfb)
	}

	// 5. Short-string hash/equality agreement for all lengths 0..12 + OrdMapMemberStr{2,3}Key.
	samples := []string{"", "a", "ab", "abc", "abcd", "abcde", "abcdef", "abcdefg", "abcdefgh", "abcdefghi", "abcdefghijkl"}
	setVal := OrdMapFromStrArraySet(samples)
	for _, s := range samples {
		if len(s) >= 4 && len(s) <= 8 {
			b := []byte(s)
			if h1, h2 := ordStrHash32(s), ordStrHash32_4to8(b); h1 != h2 {
				t.Fatalf("hash4to8 mismatch for %q: %d != %d", s, h1, h2)
			}
			if !ordStrEq4to8(s, b) {
				t.Fatalf("ordStrEq4to8 failed self-match for %q", s)
			}
		} else if len(s) > 0 && len(s) < 4 {
			b := []byte(s)
			if h1, h2 := ordStrHash32(s), ordStrHash32_1to3(b); h1 != h2 {
				t.Fatalf("hash1to3 mismatch for %q: %d != %d", s, h1, h2)
			}
			if !ordStrEq1to3(s, b) {
				t.Fatalf("ordStrEq1to3 failed self-match for %q", s)
			}
		}
		if !OrdMapMemberStr(s, setVal) {
			t.Fatalf("OrdMapMemberStr missed %q", s)
		}
		for split := 0; split <= len(s); split++ {
			k2, ok2 := OrdMapMemberStr2Key(s[:split], s[split:], setVal)
			if !ok2 || k2 != s {
				t.Fatalf("OrdMapMemberStr2Key(%q, %q) = (%q, %v)", s[:split], s[split:], k2, ok2)
			}
		}
		if len(s) >= 2 {
			k3, ok3 := OrdMapMemberStr3Key(s[:1], s[1:2], s[2:], setVal)
			if !ok3 || k3 != s {
				t.Fatalf("OrdMapMemberStr3Key mismatch for %q: (%q, %v)", s, k3, ok3)
			}
		}
	}
	if _, ok := OrdMapMemberStr3Key("a", "z", "cd", setVal); ok {
		t.Fatalf("OrdMapMemberStr3Key unexpectedly matched absent key")
	}
}
