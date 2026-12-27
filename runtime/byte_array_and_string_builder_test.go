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
