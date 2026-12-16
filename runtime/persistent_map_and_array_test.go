package gopurs_runtime

import (
	"math"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
	"unsafe"
)

func TestOrdMapEnterOwnedPersistentPromotionAndConcurrency(t *testing.T) {
	// Build a 128-entry persistent strOA map from empty.
	tx := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := 0; i < 128; i++ {
		tx = OrdMapInsertStr("long_key_prefix_"+strconv.Itoa(i), Int(int64(i)), tx)
	}
	snap := OrdMapSealOwned(tx)
	if OrdMapSize(snap) != 128 {
		t.Fatalf("snap size = %d, want 128", OrdMapSize(snap))
	}

	// Concurrent persistent extensions from the exact same snapshot must be
	// race-free and preserve snap untouched.
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		g := g
		wg.Add(1)
		go func() {
			defer wg.Done()
			for iter := 0; iter < 20; iter++ {
				owned := OrdMapEnterOwned(snap)
				k := "extra_" + strconv.Itoa(g) + "_" + strconv.Itoa(iter)
				owned = OrdMapInsertStr(k, Int(int64(g*100+iter)), owned)
				res := OrdMapSealOwned(owned)
				if OrdMapSize(res) != 129 {
					t.Errorf("extended size = %d, want 129", OrdMapSize(res))
				}
				v, ok := OrdMapLookupStr(k, res)
				if !ok || v.IntVal != int64(g*100+iter) {
					t.Errorf("lookup(%s) = (%v,%v)", k, v, ok)
				}
				if _, ok := OrdMapLookupStr(k, snap); ok {
					t.Errorf("snapshot mutated with key %s", k)
				}
			}
		}()
	}
	wg.Wait()

	// Verify subsequent extensions on an already-promoted map do not copy all entries.
	cur := snap
	for i := 0; i < 50; i++ {
		owned := OrdMapEnterOwned(cur)
		owned = OrdMapInsertStr("chain_"+strconv.Itoa(i), Int(int64(i)), owned)
		cur = OrdMapSealOwned(owned)
	}
	if OrdMapSize(cur) != 178 || OrdMapSize(snap) != 128 {
		t.Fatalf("sizes = (%d,%d), want (178,128)", OrdMapSize(cur), OrdMapSize(snap))
	}
	for i := 0; i < 128; i++ {
		v, ok := OrdMapLookupStr("long_key_prefix_"+strconv.Itoa(i), cur)
		if !ok || v.IntVal != int64(i) {
			t.Fatalf("missing original key %d", i)
		}
	}

	// Same check for intOA maps >= 32 entries.
	itx := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := 0; i < 64; i++ {
		itx = OrdMapInsertInt(int64(i*3), Int(int64(i)), itx)
	}
	isnap := OrdMapSealOwned(itx)
	iowned := OrdMapEnterOwned(isnap)
	iowned = OrdMapInsertInt(999, Int(42), iowned)
	ires := OrdMapSealOwned(iowned)
	if OrdMapSize(isnap) != 64 || OrdMapSize(ires) != 65 {
		t.Fatalf("int map sizes = (%d,%d), want (64,65)", OrdMapSize(isnap), OrdMapSize(ires))
	}
	if v, ok := OrdMapLookupInt(999, ires); !ok || v.IntVal != 42 {
		t.Fatalf("lookup int 999 = (%v,%v)", v, ok)
	}
	if _, ok := OrdMapLookupInt(999, isnap); ok {
		t.Fatalf("int snapshot mutated")
	}
}

func TestEqualArrayAndConcatArrayPairMultiType(t *testing.T) {
	// Strings (homogeneous + mixed boxed)
	sa := StringArray([]string{"alpha", "beta", "γδ"})
	sb := StringArray([]string{"alpha", "beta", "γδ"})
	sc := StringArray([]string{"alpha", "diff", "γδ"})
	sBoxed := Array([]Value{Str("alpha"), Str("beta"), Str("γδ")})
	if !EqualStrArrayValues(sa, sb) || EqualStrArrayValues(sa, sc) || !EqualStrArrayValues(sa, sBoxed) {
		t.Fatalf("EqualStrArrayValues failed")
	}

	eqStr := Func2(func(a, b Value) Value { return Bool(StrValue(a) == StrValue(b)) })
	if !EqualArrayWith(eqStr, sa, sb) || EqualArrayWith(eqStr, sa, sc) || !EqualArrayWith(eqStr, sa, sBoxed) {
		t.Fatalf("EqualArrayWith(string) failed")
	}
	// Verify zero-alloc EqualArrayWith on TypeStringArray.
	allocs := testing.AllocsPerRun(50, func() {
		if !EqualArrayWith(eqStr, sa, sb) {
			t.Fatal("mismatch")
		}
	})
	if allocs != 0 {
		t.Fatalf("EqualArrayWith(TypeStringArray) allocs = %v, want 0", allocs)
	}

	// Numbers: IEEE-754 NaN != NaN, -0.0 == +0.0, +/-Inf
	negZero := math.Copysign(0, -1)
	fa := FloatArray([]float64{negZero, 1.5, math.Inf(1), math.Inf(-1)})
	fb := FloatArray([]float64{0.0, 1.5, math.Inf(1), math.Inf(-1)})
	fnan := FloatArray([]float64{math.NaN()})
	if !EqualFloatArrayValues(fa, fb) {
		t.Fatalf("EqualFloatArrayValues failed for -0.0 == +0.0 and +/-Inf")
	}
	if EqualFloatArrayValues(fnan, fnan) {
		t.Fatalf("EqualFloatArrayValues must treat NaN != NaN")
	}
	eqNum := Func2(func(a, b Value) Value { return Bool(a.FloatVal() == b.FloatVal()) })
	if !EqualArrayWith(eqNum, fa, fb) || EqualArrayWith(eqNum, fnan, fnan) {
		t.Fatalf("EqualArrayWith(float) failed")
	}

	// Int32 / Int64 + mixed
	i32a := Int32Array([]int32{1, -2, 3})
	i32b := Int32Array([]int32{1, -2, 3})
	i64a := IntArray([]int64{1, -2, 3})
	eqInt := Func2(func(a, b Value) Value { return Bool(a.IntVal == b.IntVal) })
	if !EqualArrayWith(eqInt, i32a, i32b) || !EqualArrayWith(eqInt, i32a, i64a) {
		t.Fatalf("EqualArrayWith(int) failed")
	}

	// ConcatArrayPair preserves homogeneous unboxed types and O(1) empty fast-path
	sCat := ConcatArrayPair(sa, StringArray([]string{"omega"}))
	if sCat.Type != TypeStringArray || len(StringSlice(sCat)) != 4 || StringSlice(sCat)[3] != "omega" {
		t.Fatalf("ConcatArrayPair(string) type=%d vals=%v", sCat.Type, StringSlice(sCat))
	}
	iCat := ConcatArrayPair(i32a, Int32Array([]int32{9}))
	if iCat.Type != TypeInt32Array || len(Int32Slice(iCat)) != 4 || Int32Slice(iCat)[3] != 9 {
		t.Fatalf("ConcatArrayPair(int32) type=%d", iCat.Type)
	}
	fCat := ConcatArrayPair(fa, FloatArray([]float64{2.5}))
	if fCat.Type != TypeFloatArray || len(Float64Slice(fCat)) != 5 || Float64Slice(fCat)[4] != 2.5 {
		t.Fatalf("ConcatArrayPair(float) type=%d", fCat.Type)
	}
	empty := Array(nil)
	if ConcatArrayPair(empty, sa) != sa || ConcatArrayPair(sa, empty) != sa {
		t.Fatalf("ConcatArrayPair empty fast-path failed")
	}
	mixedCat := ConcatArrayPair(sa, Array([]Value{Str("z")}))
	if len(ArrayValues(mixedCat)) != 4 || StrValue(ArrayValues(mixedCat)[3]) != "z" {
		t.Fatalf("ConcatArrayPair mixed failed")
	}
}

func TestStringCUIndexUnicodeSurrogatesAndLargeASCII(t *testing.T) {
	// 1. Non-ASCII string with BMP, astral (2-CU emoji) straddling 256-CU checkpoints,
	//    and isolated WTF-8 surrogates: verify StringCharAtCU, StringSliceCU, and
	//    CountStringCodeUnits match naive reference decoding at every index.
	var sb strings.Builder
	for i := 0; i < 255; i++ {
		sb.WriteByte(byte('a' + (i % 26)))
	}
	sb.WriteString("😀") // straddles CU 255 (hi) and CU 256 (lo)!
	for i := 0; i < 120; i++ {
		sb.WriteString("é")
	}
	sb.WriteString("🚀✨—αβγ")
	// Isolated WTF-8 high surrogate U+D800: 0xED 0xA0 0x80
	sb.Write([]byte{0xed, 0xa0, 0x80})
	for i := 0; i < 400; i++ {
		sb.WriteByte(byte('0' + (i % 10)))
	}
	sb.WriteString("🎉")
	s := sb.String()

	// Reference UTF-16 code units via uncached stringCharAtCUSlow on fresh copy?
	// Compute reference units directly.
	var refUnits []string
	for i := 0; i < len(s); {
		if len(s)-i >= 3 && s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			refUnits = append(refUnits, s[i:i+3])
			i += 3
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		if r > 0xffff {
			u := r - 0x10000
			hi := uint16(0xD800 + (u >> 10))
			lo := uint16(0xDC00 + (u & 0x3FF))
			refUnits = append(refUnits,
				string([]byte{0xed, 0x80 | byte(hi>>6&0x3f), 0x80 | byte(hi&0x3f)}),
				string([]byte{0xed, 0x80 | byte(lo>>6&0x3f), 0x80 | byte(lo&0x3f)}),
			)
		} else {
			refUnits = append(refUnits, s[i:i+sz])
		}
		i += sz
	}

	if gotLen := CountStringCodeUnits(s); gotLen != len(refUnits) {
		t.Fatalf("CountStringCodeUnits=%d, want %d", gotLen, len(refUnits))
	}
	for i, want := range refUnits {
		got, ok := StringCharAtCU(int64(i), s)
		if !ok || got != want {
			t.Fatalf("StringCharAtCU(%d) = (%q, %v), want (%q, true)", i, got, ok, want)
		}
	}
	if _, ok := StringCharAtCU(int64(len(refUnits)), s); ok {
		t.Fatalf("StringCharAtCU at cuLen must return false")
	}
	// Verify slicing across the split surrogate at CU 256.
	if got := StringSliceCU(255, 257, s); got != "😀" {
		t.Fatalf("StringSliceCU(255,257) = %q, want 😀", got)
	}
	if got := StringSliceCU(256, 258, s); got != refUnits[256]+refUnits[257] {
		t.Fatalf("StringSliceCU(256,258) = %q, want %q", got, refUnits[256]+refUnits[257])
	}

	// 2. Large (>1 MiB) pure ASCII and non-ASCII strings under concurrent readers (-race).
	bigASCII := strings.Repeat("abcdef0123456789", 80000) // 1.28 MiB
	bigUni := "/* — */\n" + bigASCII
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for k := 0; k < 2000; k++ {
				pos := int64((id*997 + k*503) % len(bigASCII))
				c1, ok1 := StringCharAtCU(pos, bigASCII)
				if !ok1 || len(c1) != 1 || c1[0] != bigASCII[pos] {
					t.Errorf("bigASCII mismatch at %d", pos)
					return
				}
				c2, ok2 := StringCharAtCU(pos+8, bigUni)
				if !ok2 || len(c2) != 1 || c2[0] != bigASCII[pos] {
					t.Errorf("bigUni mismatch at %d: got %q (%v)", pos+8, c2, ok2)
					return
				}
			}
		}(g)
	}
	wg.Wait()
}

func TestStringBuilderSingleStringZeroCopy(t *testing.T) {
	input := "Purust_CodeGen_TypeRepr_Names_localIdentOfPure"
	var sb StringBuilder
	sb.WriteString(input)
	if sb.Len() != len(input) {
		t.Fatalf("Len=%d, want %d", sb.Len(), len(input))
	}
	if sb.String() != input {
		t.Fatalf("String()=%q, want %q", sb.String(), input)
	}
	got := sb.Finish()
	if got != input {
		t.Fatalf("Finish()=%q, want %q", got, input)
	}
	if unsafe.StringData(got) != unsafe.StringData(input) {
		t.Fatalf("single WriteString+Finish must reuse backing pointer with zero copy")
	}
	allocs := testing.AllocsPerRun(100, func() {
		var b StringBuilder
		b.WriteString(input)
		if b.Finish() != input {
			t.Fatal("mismatch")
		}
	})
	if allocs != 0 {
		t.Fatalf("single WriteString+Finish allocs=%v, want 0", allocs)
	}

	// Transition from single string to multi-write via WriteString, WriteInt, WriteByte, Write, Grow, Reset.
	sb.Reset()
	sb.WriteString("hello")
	sb.WriteString(" ")
	sb.WriteString("world")
	if got := sb.Finish(); got != "hello world" {
		t.Fatalf("multi WriteString=%q", got)
	}

	sb.Reset()
	sb.WriteString("lvl_")
	sb.WriteInt(42)
	if got := sb.Finish(); got != "lvl_42" {
		t.Fatalf("WriteString+WriteInt=%q", got)
	}

	sb.Reset()
	sb.WriteString("abc")
	sb.WriteByte('!')
	sb.Write([]byte("?"))
	if sb.Len() != 5 || sb.String() != "abc!?" || sb.Finish() != "abc!?" {
		t.Fatalf("WriteByte+Write mismatch")
	}

	sb.Reset()
	sb.WriteString("pre")
	sb.Grow(16)
	sb.WriteString("_post")
	if got := sb.Finish(); got != "pre_post" {
		t.Fatalf("Grow after single=%q", got)
	}
}



