package gopurs_runtime

import (
	"math"
	"strings"
	"testing"
)

func TestByteArrayOperationsAndPromotionLadder(t *testing.T) {
	// 1. Empty and non-empty ByteArray construction, length, access, borrow, unbox, equality.
	empty := ByteArray(nil)
	if empty.Type != TypeByteArray || ArrayLength(empty) != 0 || len(ByteSlice(empty)) != 0 {
		t.Fatalf("empty ByteArray mismatch: %+v", empty)
	}
	bs := []byte{0, 1, 65, 127, 128, 255}
	ba := ByteArray(bs)
	if ba.Type != TypeByteArray || ArrayLength(ba) != 6 {
		t.Fatalf("ByteArray header mismatch: %+v", ba)
	}
	if ArrayAccess(ba, 5).IntVal != 255 || ArrayAccessInt(ba, 0) != 0 || ArrayAccessInt(ba, 4) != 128 {
		t.Fatalf("ByteArray access mismatch")
	}
	if got, ok := BorrowByteSlice(ba); !ok || len(got) != 6 || got[2] != 65 {
		t.Fatalf("BorrowByteSlice failed: ok=%v got=%v", ok, got)
	}
	unboxed := UnboxIntArray(ba)
	if len(unboxed) != 6 || unboxed[0] != 0 || unboxed[4] != 128 || unboxed[5] != 255 {
		t.Fatalf("UnboxIntArray(ByteArray) = %v", unboxed)
	}
	borrowed := BorrowIntArray(ba)
	if len(borrowed) != 6 || borrowed[5] != 255 {
		t.Fatalf("BorrowIntArray(ByteArray) = %v", borrowed)
	}

	// Cross-representation equality (ByteArray vs ByteArray, Int32Array, IntArray, Array).
	i32 := Int32Array([]int32{0, 1, 65, 127, 128, 255})
	i64 := IntArray([]int64{0, 1, 65, 127, 128, 255})
	boxed := Array([]Value{Int(0), Int(1), Int(65), Int(127), Int(128), Int(255)})
	diff := ByteArray([]byte{0, 1, 65, 127, 128, 254})
	for _, other := range []Value{ba, i32, i64, boxed} {
		if !EqualIntArrayValues(ba, other) || !EqualIntArrayValues(other, ba) {
			t.Fatalf("EqualIntArrayValues(ba, type=%d) = false", other.Type)
		}
	}
	if EqualIntArrayValues(ba, diff) || !EqualIntArrayWithValue(unboxed, ba) {
		t.Fatalf("EqualIntArray diff/native mismatch")
	}
	if !EqualArrayWith(Func2(func(a, b Value) Value { return Bool(a.IntVal == b.IntVal) }), ba, ba) {
		t.Fatal("EqualArrayWith(ba, ba) = false")
	}

	// ConcatArrayPair, ConcatArrays, SliceArrayCap preserve TypeByteArray.
	cat2 := ConcatArrayPair(ByteArray([]byte{1, 2}), ByteArray([]byte{3, 255}))
	if cat2.Type != TypeByteArray || !EqualByteArray(ByteSlice(cat2), []byte{1, 2, 3, 255}) {
		t.Fatalf("ConcatArrayPair ByteArray mismatch: %+v", cat2)
	}
	catMany := ConcatArrays([]Value{ByteArray([]byte{10}), ByteArray(nil), ByteArray([]byte{20, 30})})
	if catMany.Type != TypeByteArray || !EqualByteArray(ByteSlice(catMany), []byte{10, 20, 30}) {
		t.Fatalf("ConcatArrays ByteArray mismatch: %+v", catMany)
	}
	catMixed := ConcatArrays([]Value{ByteArray([]byte{10}), Int32Array([]int32{-5})})
	if catMixed.Type != TypeInt32Array || !EqualInt32Array(Int32Slice(catMixed), []int32{10, -5}) {
		t.Fatalf("ConcatArrays Byte+Int32 mismatch: %+v", catMixed)
	}
	capped := SliceArrayCap(ba, 3)
	if capped.Type != TypeByteArray || !EqualByteArray(ByteSlice(capped), []byte{0, 1, 65}) {
		t.Fatalf("SliceArrayCap(ba, 3) mismatch: %+v", capped)
	}

	// 2. Full STArray promotion ladder: u8 -> i32 -> i64 -> boxed Value.
	st := STArrayReplicateInt(600, 12)
	if asSTArray(st).Kind != stArrayBytes || STArrayIntLen(st) != 600 {
		t.Fatalf("expected stArrayBytes, got kind=%d len=%d", asSTArray(st).Kind, STArrayIntLen(st))
	}
	// In-range byte poke keeps stArrayBytes.
	if !STArrayPokeIntSlow(st, 5, 255) || asSTArray(st).Kind != stArrayBytes {
		t.Fatalf("byte poke should stay stArrayBytes, got kind=%d", asSTArray(st).Kind)
	}
	// O(1) freeze/unsafeFreeze and thaw/unsafeThaw preserve TypeByteArray and aliasing contracts.
	fCopy := STArrayFreeze(st)
	if fCopy.Type != TypeByteArray || ByteSlice(fCopy)[5] != 255 {
		t.Fatalf("STArrayFreeze byte mismatch: %+v", fCopy)
	}
	STArrayPokeIntSlow(st, 5, 99)
	if ByteSlice(fCopy)[5] != 255 {
		t.Fatal("STArrayFreeze aliased stArrayBytes")
	}
	fZero := STArrayUnsafeFreeze(st)
	if fZero.Type != TypeByteArray || ByteSlice(fZero)[5] != 99 {
		t.Fatalf("STArrayUnsafeFreeze byte mismatch: %+v", fZero)
	}
	thawCopy := STArrayThaw(fCopy)
	STArrayPokeIntSlow(thawCopy, 0, 77)
	if ByteSlice(fCopy)[0] != 12 {
		t.Fatal("STArrayThaw aliased TypeByteArray")
	}
	thawAlias := STArrayUnsafeThaw(ByteArray([]byte{1, 2, 3, 4}))
	if asSTArray(thawAlias).Kind != stArrayBytes {
		t.Fatalf("STArrayUnsafeThaw(TypeByteArray) kind=%d", asSTArray(thawAlias).Kind)
	}

	// Promote u8 -> i32 via negative value.
	if !STArrayPokeIntSlow(st, 10, -42) || asSTArray(st).Kind != stArrayInt32s {
		t.Fatalf("expected promotion u8->i32, got kind=%d", asSTArray(st).Kind)
	}
	if STArrayBytes(st) != nil || STArrayInt32s(st)[5] != 99 || STArrayInt32s(st)[10] != -42 || STArrayInt32s(st)[599] != 12 {
		t.Fatal("u8->i32 promotion corrupted values")
	}
	// Promote i32 -> i64 via >2^31 value.
	wide := int64(1) << 40
	if !STArrayPokeIntSlow(st, 11, wide) || asSTArray(st).Kind != stArrayInts {
		t.Fatalf("expected promotion i32->i64, got kind=%d", asSTArray(st).Kind)
	}
	if STArrayInts(st)[10] != -42 || STArrayInts(st)[11] != wide {
		t.Fatal("i32->i64 promotion corrupted values")
	}
	// Promote u8 directly -> i64 via wide poke, and u8 -> boxed Value via string poke.
	stDirect64 := STArrayReplicateInt(600, 0)
	if !STArrayPokeIntSlow(stDirect64, 1, wide) || asSTArray(stDirect64).Kind != stArrayInts || STArrayInts(stDirect64)[1] != wide {
		t.Fatal("direct u8->i64 promotion failed")
	}
	stDirectBox := STArrayReplicateInt(600, 3)
	if !STArrayPoke(stDirectBox, 2, Str("hi")) || asSTArray(stDirectBox).Kind != stArrayVals || STArrayVals(stDirectBox)[2].StrVal() != "hi" || STArrayVals(stDirectBox)[0].IntVal != 3 {
		t.Fatal("direct u8->vals promotion failed")
	}

	// Pop, Shift, Sort, Splice on stArrayBytes.
	stOps := STArrayNew()
	STArrayPushInt(stOps, 30)
	STArrayPushInt(stOps, 10)
	STArrayPushInt(stOps, 20)
	STArraySortInt(stOps)
	if asSTArray(stOps).Kind != stArrayBytes || !EqualByteArray(STArrayBytes(stOps), []byte{10, 20, 30}) {
		t.Fatalf("STArraySortInt on stArrayBytes failed: %v", STArrayBytes(stOps))
	}
	if popped := STArrayPopIntMaybe(stOps); !popped.V1 || popped.V0 != 30 {
		t.Fatalf("STArrayPopIntMaybe(byte) = %+v", popped)
	}
	if shifted, ok := STArrayShift(stOps); !ok || shifted.IntVal != 10 {
		t.Fatalf("STArrayShift(byte) = %+v, %v", shifted, ok)
	}
	rem := STArraySplice(0, 1, ByteArray([]byte{5, 6}), stOps)
	if rem.Type != TypeByteArray || !EqualByteArray(ByteSlice(rem), []byte{20}) || !EqualByteArray(STArrayBytes(stOps), []byte{5, 6}) {
		t.Fatalf("STArraySplice(byte) mismatch")
	}

	// AllByte helper across edge values.
	if !AllByte([]int64{0, 1, 127, 255}) || !AllByte(nil) {
		t.Fatal("AllByte false negative")
	}
	if AllByte([]int64{0, 256}) || AllByte([]int64{-1, 0}) || AllByte([]int64{0, 1, 2, 3, 1 << 40}) {
		t.Fatal("AllByte false positive")
	}
}

func TestByteArrayStringFromCodePointArrayValue(t *testing.T) {
	// Pure ASCII fast path (single memcpy string(bs)) across short & >8-byte lengths.
	ascii := []byte("hello, world! 0123456789 ABCDEF")
	if got := StringFromCodePointArrayValue(ByteArray(ascii)); got != string(ascii) {
		t.Fatalf("ASCII ByteArray -> String = %q, want %q", got, string(ascii))
	}
	if got := StringFromCodePointArrayValue(ByteArray(nil)); got != "" {
		t.Fatalf("empty ByteArray -> String = %q", got)
	}
	// Latin-1 (0x80..0xFF) must encode as 2-byte UTF-8 code points (U+0080..U+00FF), NOT raw bytes!
	latin1 := []byte{'c', 'a', 'f', 0xE9, 0xFF, 0x80}
	want := "caf\u00e9\u00ff\u0080"
	if got := StringFromCodePointArrayValue(ByteArray(latin1)); got != want {
		t.Fatalf("Latin-1 ByteArray -> String = %x, want %x", got, want)
	}
}

func TestStringBuilderWriteNumberAndSurrogateJoining(t *testing.T) {
	// 1. WriteNumber must match exact Data.Show.showNumberImpl semantics across IEEE-754 edge values.
	cases := []struct {
		in   float64
		want string
	}{
		{0.0, "0.0"},
		{math.Copysign(0, -1), "0.0"},
		{math.NaN(), "NaN"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{1.0, "1.0"},
		{-42.0, "-42.0"},
		{3.141592653589793, "3.141592653589793"},
		{-65.613616999999977, "-65.61361699999998"},
		{1e-7, "1e-7"},
		{-2.5e-10, "-2.5e-10"},
		{1e21, "1e+21"},
		{1e20, "100000000000000000000.0"},
		{0.000001, "0.000001"},
	}
	for _, tc := range cases {
		var sb StringBuilder
		sb.WriteString("[")
		sb.WriteNumber(tc.in)
		sb.WriteByte(']')
		got := sb.Finish()
		want := "[" + tc.want + "]"
		if got != want {
			t.Fatalf("WriteNumber(%v) = %q, want %q", tc.in, got, want)
		}
		// Compare against AppendShowNumber on strings.Builder for exact parity.
		var ref strings.Builder
		ref.WriteByte('[')
		AppendShowNumber(&ref, tc.in)
		ref.WriteByte(']')
		if got != ref.String() {
			t.Fatalf("WriteNumber(%v) = %q != AppendShowNumber %q", tc.in, got, ref.String())
		}
	}

	// 2. WTF-8 isolated surrogate boundary pairing in StringBuilder and StringJoinWith*.
	hi := "\xed\xa0\xbd" // U+D83D (high surrogate for U+1F600)
	lo := "\xed\xb8\x80" // U+DE00 (low surrogate for U+1F600)
	emoji := "\U0001F600"

	// Direct pair (single -> writeSecondString)
	var b1 StringBuilder
	b1.WriteString(hi)
	b1.WriteString(lo)
	if got := b1.Finish(); got != emoji {
		t.Fatalf("StringBuilder(hi, lo) = %x, want %x", got, emoji)
	}
	// Empty fragment between high and low surrogates, plus surrounding ASCII/UTF-8
	var b2 StringBuilder
	b2.WriteString("a")
	b2.WriteString(hi)
	b2.WriteString("")
	b2.WriteString(lo)
	b2.WriteString("é")
	if got := b2.Finish(); got != "a"+emoji+"é" {
		t.Fatalf("StringBuilder(a, hi, '', lo, é) = %x, want %x", got, "a"+emoji+"é")
	}
	// Isolated surrogates separated by non-empty separator must NOT merge
	var b3 StringBuilder
	b3.WriteString(hi)
	b3.WriteString(",")
	b3.WriteString(lo)
	if got := b3.Finish(); got != hi+","+lo {
		t.Fatalf("StringBuilder(hi, ',', lo) = %x, want %x", got, hi+","+lo)
	}
	// StringJoinWith / StringJoinWithValue / WriteJoinWith / WriteJoinWithValue
	if got := StringJoinWith("", []string{"x", hi, "", lo, "y"}); got != "x"+emoji+"y" {
		t.Fatalf("StringJoinWith surrogate join = %x, want %x", got, "x"+emoji+"y")
	}
	if got := StringJoinWithValue("", StringArray([]string{hi, lo})); got != emoji {
		t.Fatalf("StringJoinWithValue(StringArray) surrogate join = %x, want %x", got, emoji)
	}
	if got := StringJoinWithValue("", Array([]Value{Str(hi), Str(lo)})); got != emoji {
		t.Fatalf("StringJoinWithValue(Array) surrogate join = %x, want %x", got, emoji)
	}
	var b4 StringBuilder
	b4.WriteJoinWith("", []string{hi, lo})
	if got := b4.Finish(); got != emoji {
		t.Fatalf("WriteJoinWith surrogate join = %x, want %x", got, emoji)
	}
}

func TestCodePointBuilderASCIIUTF8SurrogatesLongAndAllocs(t *testing.T) {
	// 1. Empty, 1-byte, short ASCII, stack boundary (127/128/129), and long strings.
	var empty CodePointBuilder
	if !empty.IsEmpty() || empty.String() != "" || empty.Finish() != "" {
		t.Fatalf("empty CodePointBuilder failed")
	}

	var one CodePointBuilder
	one.WriteCodePoint('Z')
	if one.IsEmpty() || one.String() != "Z" || one.Finish() != "Z" {
		t.Fatalf("1-byte CodePointBuilder failed")
	}

	for _, n := range []int{2, 16, 63, 64, 127, 128, 129, 255, 256, 1024} {
		var b CodePointBuilder
		cps := make([]int64, n)
		for i := 0; i < n; i++ {
			cp := int64('a' + (i % 26))
			cps[i] = cp
			b.WriteCodePoint(cp)
		}
		want := StringFromCodePointArray(cps)
		if b.IsEmpty() {
			t.Fatalf("len=%d reported IsEmpty=true", n)
		}
		if gotStr := b.String(); gotStr != want {
			t.Fatalf("len=%d String() mismatch: got len=%d want len=%d", n, len(gotStr), len(want))
		}
		if gotFin := b.Finish(); gotFin != want {
			t.Fatalf("len=%d Finish() mismatch: got len=%d want len=%d", n, len(gotFin), len(want))
		}
	}

	// 2. Non-ASCII UTF-8 (2-byte, 3-byte, 4-byte), isolated surrogates, and out-of-range code points.
	mixed := []int64{
		'A', 0x00E9, 0x00DF, 0x20AC, 0x4E2D, 0x1F600, 0x1D11E,
		0xD800, 0xD83D, 0xDC00, 0xDFFF,
		-1, 0x110000, int64(1) << 40,
		'z',
	}
	var mb CodePointBuilder
	for _, cp := range mixed {
		mb.WriteCodePoint(cp)
	}
	wantMixed := StringFromCodePointArray(mixed)
	if mb.IsEmpty() {
		t.Fatal("mixed CodePointBuilder reported IsEmpty=true")
	}
	if got := mb.String(); got != wantMixed {
		t.Fatalf("mixed String() = %x, want %x", got, wantMixed)
	}
	if got := mb.Finish(); got != wantMixed {
		t.Fatalf("mixed Finish() = %x, want %x", got, wantMixed)
	}

	// 3. Non-destructive String() followed by further pushes across stack -> heap spill.
	var grow CodePointBuilder
	for i := 0; i < 100; i++ {
		grow.WriteCodePoint('x')
	}
	snap1 := grow.String()
	for i := 0; i < 60; i++ {
		grow.WriteCodePoint('y')
	}
	snap2 := grow.Finish()
	if snap1 != strings.Repeat("x", 100) || snap2 != strings.Repeat("x", 100)+strings.Repeat("y", 60) {
		t.Fatalf("non-destructive String() + spill failed")
	}

	// 4. Short ASCII (<= 128 bytes) must stay on stack (<= 1 alloc for final string; 0 allocs for len <= 1).
	var sink string
	shortSrc := []int64{'c', 'r', 'e', 'a', 't', 'e', 'd', '_', 'a', 't'}
	if allocs := testing.AllocsPerRun(50, func() {
		var b CodePointBuilder
		for _, cp := range shortSrc {
			b.WriteCodePoint(cp)
		}
		sink = b.Finish()
	}); allocs > 1 {
		t.Fatalf("short ASCII CodePointBuilder allocated %v times, want <= 1", allocs)
	}
	if allocs := testing.AllocsPerRun(50, func() {
		var b CodePointBuilder
		b.WriteCodePoint('k')
		sink = b.Finish()
	}); allocs > 0 {
		t.Fatalf("1-byte ASCII CodePointBuilder allocated %v times, want 0", allocs)
	}
	_ = sink
}

func TestStringFromCodePointArraySliceAllTiers(t *testing.T) {
	asciiBytes := []byte("hello, world! 0123456789")
	ascii32 := make([]int32, len(asciiBytes))
	ascii64 := make([]int64, len(asciiBytes))
	asciiVals := make([]Value, len(asciiBytes))
	for i, c := range asciiBytes {
		ascii32[i] = int32(c)
		ascii64[i] = int64(c)
		asciiVals[i] = Int(int64(c))
	}

	bounds := [][2]int64{
		{0, int64(len(asciiBytes))},
		{0, 5},
		{7, 12},
		{14, 24},
		{-6, -1},
		{-100, 5},
		{5, 100},
		{10, 10},
		{12, 5},
		{math.MinInt64, 3},
		{20, math.MaxInt64},
	}
	for _, b := range bounds {
		lo, hi := b[0], b[1]
		s, e := normalizeSliceBounds(len(asciiBytes), lo, hi)
		want := string(asciiBytes[s:e])
		if got := StringFromCodePointArraySliceBytes(asciiBytes, lo, hi); got != want {
			t.Fatalf("SliceBytes(%d,%d) = %q, want %q", lo, hi, got, want)
		}
		if got := StringFromCodePointArraySliceInt32(ascii32, lo, hi); got != want {
			t.Fatalf("SliceInt32(%d,%d) = %q, want %q", lo, hi, got, want)
		}
		if got := StringFromCodePointArraySliceInt64(ascii64, lo, hi); got != want {
			t.Fatalf("SliceInt64(%d,%d) = %q, want %q", lo, hi, got, want)
		}
		if got := StringFromCodePointArraySliceValues(asciiVals, lo, hi); got != want {
			t.Fatalf("SliceValues(%d,%d) = %q, want %q", lo, hi, got, want)
		}
		for _, v := range []Value{ByteArray(asciiBytes), Int32Array(ascii32), IntArrayRaw(ascii64), Array(asciiVals)} {
			if got := StringFromCodePointArraySliceValue(v, lo, hi); got != want {
				t.Fatalf("SliceValue(type=%d, %d,%d) = %q, want %q", v.Type, lo, hi, got, want)
			}
		}
	}

	// Non-ASCII: Latin-1 ByteArray + supplementary/surrogate Int32/Int64/Values
	latin1 := []byte{'a', 'b', 0xE9, 0xFF, 'z'}
	if got := StringFromCodePointArraySliceValue(ByteArray(latin1), 1, 4); got != "b\u00e9\u00ff" {
		t.Fatalf("Latin-1 SliceValue = %x, want %x", got, "b\u00e9\u00ff")
	}
	uni := []int64{'X', 0x20AC, 0x1F600, 0xD83D, 'Y'}
	uni32 := []int32{'X', 0x20AC, 0x1F600, 0xD83D, 'Y'}
	wantUni := StringFromCodePointArray(uni[1:4])
	if got := StringFromCodePointArraySliceInt64(uni, 1, 4); got != wantUni {
		t.Fatalf("Unicode SliceInt64 = %x, want %x", got, wantUni)
	}
	if got := StringFromCodePointArraySliceInt32(uni32, 1, 4); got != wantUni {
		t.Fatalf("Unicode SliceInt32 = %x, want %x", got, wantUni)
	}
	if got := StringFromCodePointArraySliceValue(Int32Array(uni32), -4, -1); got != wantUni {
		t.Fatalf("Unicode SliceValue(-4,-1) = %x, want %x", got, wantUni)
	}
}

func TestArraySliceValueAllTiers(t *testing.T) {
	bSrc := []byte{10, 20, 30, 40, 50}
	bSl := ArraySliceValue(1, 4, ByteArray(bSrc))
	if bSl.Type != TypeByteArray || !EqualByteArray(ByteSlice(bSl), []byte{20, 30, 40}) {
		t.Fatalf("ArraySliceValue(ByteArray) = %+v", bSl)
	}
	bSrc[1] = 99
	if ByteSlice(bSl)[0] != 20 {
		t.Fatal("ArraySliceValue(ByteArray) aliased source")
	}

	i32Sl := ArraySliceValue(-3, -1, Int32Array([]int32{-5, 1000, 2000, 3000}))
	if i32Sl.Type != TypeInt32Array || !EqualInt32Array(Int32Slice(i32Sl), []int32{1000, 2000}) {
		t.Fatalf("ArraySliceValue(Int32Array) = %+v", i32Sl)
	}

	i64Sl := ArraySliceValue(0, 2, IntArrayRaw([]int64{1 << 40, 2 << 40, 3 << 40}))
	if i64Sl.Type != TypeIntArray || len(Int64Slice(i64Sl)) != 2 || Int64Slice(i64Sl)[1] != 2<<40 {
		t.Fatalf("ArraySliceValue(IntArray) = %+v", i64Sl)
	}

	sSl := ArraySliceValue(1, 3, StringArray([]string{"a", "b", "c", "d"}))
	if sSl.Type != TypeStringArray || len(StringSlice(sSl)) != 2 || StringSlice(sSl)[0] != "b" || StringSlice(sSl)[1] != "c" {
		t.Fatalf("ArraySliceValue(StringArray) = %+v", sSl)
	}

	fSl := ArraySliceValue(1, 3, FloatArray([]float64{1.5, 2.5, 3.5}))
	if fSl.Type != TypeFloatArray || len(Float64Slice(fSl)) != 2 || Float64Slice(fSl)[0] != 2.5 {
		t.Fatalf("ArraySliceValue(FloatArray) = %+v", fSl)
	}

	vSl := ArraySliceValue(1, 2, Array([]Value{Bool(true), Bool(false), Bool(true)}))
	if vSl.Type != TypeArray || ArrayLength(vSl) != 1 || ArrayAccess(vSl, 0).IntVal != 0 {
		t.Fatalf("ArraySliceValue(Array) = %+v", vSl)
	}

	emptyB := ArraySliceValue(3, 1, ByteArray([]byte{1, 2, 3}))
	if emptyB.Type != TypeByteArray || ArrayLength(emptyB) != 0 {
		t.Fatalf("empty ArraySliceValue(ByteArray) = %+v", emptyB)
	}
}

func TestWriteNumberIntegerAndBoundaryParity(t *testing.T) {
	vals := []float64{
		0.0, math.Copysign(0, -1), 1.0, -1.0, 42.0, -999999.0,
		1e14, -1e14, 999999999999999.0, 1e15, -1e15, 1e16, 1e20, -1e20, 1e21, -1e21,
		1e-6, -1e-6, 9.999999999999999e-7, 1e-7, 1.5, -0.25,
		-65.613616999999977, 43.420273000000009,
		math.NaN(), math.Inf(1), math.Inf(-1),
	}
	for _, v := range vals {
		var sb StringBuilder
		sb.WriteNumber(v)
		got := sb.Finish()
		var ref strings.Builder
		AppendShowNumber(&ref, v)
		if got != ref.String() {
			t.Fatalf("WriteNumber(%g) = %q, want %q", v, got, ref.String())
		}
	}
}

func TestStringBuilderWriteCodePointSliceAllTiers(t *testing.T) {
	asciiBytes := []byte("prefix-hello-world-suffix")
	ascii32 := make([]int32, len(asciiBytes))
	ascii64 := make([]int64, len(asciiBytes))
	asciiVals := make([]Value, len(asciiBytes))
	for i, c := range asciiBytes {
		ascii32[i] = int32(c)
		ascii64[i] = int64(c)
		asciiVals[i] = Int(int64(c))
	}

	bounds := [][2]int64{
		{0, int64(len(asciiBytes))},
		{7, 18},
		{-6, int64(len(asciiBytes))},
		{10, 10},
		{15, 5},
		{-100, 6},
	}
	for _, b := range bounds {
		lo, hi := b[0], b[1]
		want := "P:" + StringFromCodePointArraySliceInt64(ascii64, lo, hi) + ":S"

		runTier := func(label string, write func(*StringBuilder)) {
			var sb StringBuilder
			sb.WriteString("P:")
			write(&sb)
			sb.WriteString(":S")
			if got := sb.Finish(); got != want {
				t.Fatalf("%s(%d,%d) = %q, want %q", label, lo, hi, got, want)
			}
		}

		runTier("SliceInt64", func(sb *StringBuilder) { sb.WriteCodePointSliceInt64(ascii64, lo, hi) })
		runTier("SliceInt32", func(sb *StringBuilder) { sb.WriteCodePointSliceInt32(ascii32, lo, hi) })
		runTier("SliceBytes", func(sb *StringBuilder) { sb.WriteCodePointSliceBytes(asciiBytes, lo, hi) })
		runTier("SliceValues", func(sb *StringBuilder) { sb.WriteCodePointSliceValues(asciiVals, lo, hi) })
		runTier("SliceValue(Byte)", func(sb *StringBuilder) { sb.WriteCodePointSliceValue(ByteArray(asciiBytes), lo, hi) })
		runTier("SliceValue(Int32)", func(sb *StringBuilder) { sb.WriteCodePointSliceValue(Int32Array(ascii32), lo, hi) })
		runTier("SliceValue(Int64)", func(sb *StringBuilder) { sb.WriteCodePointSliceValue(IntArrayRaw(ascii64), lo, hi) })
		runTier("SliceValue(Array)", func(sb *StringBuilder) { sb.WriteCodePointSliceValue(Array(asciiVals), lo, hi) })
	}

	// Non-ASCII + Latin-1 + surrogates joining across writes!
	latin1 := []byte{'a', 0xE9, 0xFF, 'z'}
	var sbLatin StringBuilder
	sbLatin.WriteString("[")
	sbLatin.WriteCodePointSliceBytes(latin1, 0, 4)
	sbLatin.WriteByte(']')
	if got := sbLatin.Finish(); got != "[a\u00e9\u00ffz]" {
		t.Fatalf("Latin-1 WriteCodePointSliceBytes = %x", got)
	}

	uni64 := []int64{'X', 0x00E9, 0x20AC, 0x1F600, 0xD83D, 0xDE00, -1, 'Y'}
	uni32 := []int32{'X', 0x00E9, 0x20AC, 0x1F600, 0xD83D, 0xDE00, -1, 'Y'}
	uniVals := make([]Value, len(uni64))
	for i, c := range uni64 {
		uniVals[i] = Int(c)
	}
	var refSB StringBuilder
	refSB.WriteString("<")
	refSB.WriteString(StringFromCodePointArraySliceInt64(uni64, 1, 7))
	refSB.WriteString(">")
	wantUni := refSB.Finish()

	for _, tc := range []struct {
		name string
		fn   func(*StringBuilder)
	}{
		{"Int64", func(sb *StringBuilder) { sb.WriteCodePointSliceInt64(uni64, 1, 7) }},
		{"Int32", func(sb *StringBuilder) { sb.WriteCodePointSliceInt32(uni32, 1, 7) }},
		{"Values", func(sb *StringBuilder) { sb.WriteCodePointSliceValues(uniVals, 1, 7) }},
		{"ValueInt64", func(sb *StringBuilder) { sb.WriteCodePointSliceValue(IntArrayRaw(uni64), 1, 7) }},
		{"ValueInt32", func(sb *StringBuilder) { sb.WriteCodePointSliceValue(Int32Array(uni32), 1, 7) }},
		{"ValueArray", func(sb *StringBuilder) { sb.WriteCodePointSliceValue(Array(uniVals), 1, 7) }},
	} {
		var sb StringBuilder
		sb.WriteString("<")
		tc.fn(&sb)
		sb.WriteString(">")
		if got := sb.Finish(); got != wantUni {
			t.Fatalf("Unicode %s = %x, want %x", tc.name, got, wantUni)
		}
	}

	// Zero-allocation reuse of pre-grown StringBuilder when writing code-point slices.
	var reuse StringBuilder
	reuse.Grow(64)
	if allocs := testing.AllocsPerRun(50, func() {
		reuse.Reset()
		reuse.WriteByte('"')
		reuse.WriteCodePointSliceInt64(ascii64, 7, 18)
		reuse.WriteCodePointSliceBytes(asciiBytes, 0, 6)
		reuse.WriteByte('"')
	}); allocs > 0 {
		t.Fatalf("reused StringBuilder.WriteCodePointSlice allocated %v times, want 0", allocs)
	}
}
