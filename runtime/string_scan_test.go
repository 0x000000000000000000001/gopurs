package gopurs_runtime

import (
	"strings"
	"sync"
	"testing"
)

func TestASCIIWordScanRetainsUnicodeAndMalformedBoundaries(t *testing.T) {
	markers := []string{
		"", "é", "漢", "😀", "\xed\xa0\x80", "\xed\xbf\xbf",
		"\xed\xa0\x80\xed\xb0\x80", "\xff", "\xe0\x9f\xbf", "\xf0\x9f", "\xf4\x90\x80\x80",
	}
	for prefix := 0; prefix <= 512; prefix++ {
		for _, marker := range markers {
			// Slices at each alignment also exercise word loads on unaligned
			// backing storage. No scan may skip the first non-ASCII byte.
			text := strings.Repeat("a", 16+prefix) + marker + strings.Repeat("b", 257)
			for offset := 0; offset < 16; offset++ {
				view := text[offset:]
				wantPrefix := 0
				for wantPrefix < len(view) && view[wantPrefix] < 128 {
					wantPrefix++
				}
				if got := stringASCIIUnitPrefix(view); got != wantPrefix {
					t.Fatalf("prefix=%d offset=%d marker=%x: ASCII prefix %d, want %d", prefix, offset, marker, got, wantPrefix)
				}
				if got, want := CountStringCodeUnits(view), referenceCodeUnits(view); got != want {
					t.Fatalf("prefix=%d offset=%d marker=%x: UTF-16 length %d, want %d", prefix, offset, marker, got, want)
				}
			}
		}
	}
}

func TestASCIIWordScanExactSliceLengthsAndHighBytes(t *testing.T) {
	for _, length := range []int{0, 1, 7, 8, 9, 31, 32, 33, 127, 128, 129, 255, 256, 257, 511, 512, 513, 1024} {
		ascii := strings.Repeat("a", length)
		if stringASCIIUnitPrefix(ascii) != length || CountStringCodeUnits(ascii) != length {
			t.Fatalf("ASCII slice length %d", length)
		}
		for _, position := range []int{0, 7, 8, 31, 32, 127, 128, 255, 256, length / 2, length - 1} {
			if position < 0 || position >= length {
				continue
			}
			for byteValue := 128; byteValue < 256; byteValue++ {
				bytes := []byte(ascii)
				bytes[position] = byte(byteValue)
				view := string(bytes)
				if got := stringASCIIUnitPrefix(view); got != position {
					t.Fatalf("length=%d position=%d byte=%x: ASCII prefix %d", length, position, byteValue, got)
				}
				if got, want := CountStringCodeUnits(view), referenceCodeUnits(view); got != want {
					t.Fatalf("length=%d position=%d byte=%x: UTF-16 length %d, want %d", length, position, byteValue, got, want)
				}
			}
		}
	}
}

var scannedStringUnits int

func BenchmarkCountStringCodeUnitsRunWidths(b *testing.B) {
	for _, input := range []struct{ name, text string }{
		{"ASCII", strings.Repeat("a", 10000)},
		{"Unicode", strings.Repeat("a😀é", 1000)},
		{"ShortASCII", strings.Repeat("aaaaaé", 1000)},
		{"MediumASCII", strings.Repeat(strings.Repeat("a", 40)+"é", 1000)},
		{"Mixed", strings.Repeat("a", 5000) + "😀" + strings.Repeat("a", 5000)},
	} {
		b.Run(input.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				scannedStringUnits = CountStringCodeUnits(input.text)
			}
		})
	}
}

func TestSumCaseAndShowASCII(t *testing.T) {
	refLower := func(s string) (int64, bool) {
		var sum int64
		for i := 0; i < len(s); i++ {
			b := s[i]
			if b >= 0x80 {
				return 0, false
			}
			if b >= 'A' && b <= 'Z' {
				b += 32
			}
			sum += int64(b)
		}
		return sum, true
	}
	refUpper := func(s string) (int64, bool) {
		var sum int64
		for i := 0; i < len(s); i++ {
			b := s[i]
			if b >= 0x80 {
				return 0, false
			}
			if b >= 'a' && b <= 'z' {
				b -= 32
			}
			sum += int64(b)
		}
		return sum, true
	}
	cases := []string{
		"",
		"a", "A", "@", "[", "`", "{", "Z", "z", "\x00", "\x7f", "\x80",
		"Hello, World! 12345",
		strings.Repeat("@AZ[az{09!\"\\\n\r\t ", 1),
		strings.Repeat("@AZ[az{09!\"\\\n\r\t ", 7),
		strings.Repeat("AbCdEfGhIjKlMnOpQrStUvWxYz0123456789", 30),
		strings.Repeat("ABCDEFGHIJKLMNOPQRSTUVWXYZ", 200), // > 4032 bytes (tests outer 60-chunk block!)
		strings.Repeat("a", 5000) + "é",
		"é" + strings.Repeat("A", 100),
		strings.Repeat("A", 63) + "\x80" + strings.Repeat("A", 64),
		strings.Repeat("A", 64) + "\x80",
		strings.Repeat("A", 80) + "\x80",
		strings.Repeat("line\"a\\b\tc\n123456789", 50),
	}
	for _, s := range cases {
		gotL, okL := SumLowerASCII(s)
		wantL, wantOkL := refLower(s)
		if gotL != wantL || okL != wantOkL {
			t.Fatalf("SumLowerASCII(len=%d): got (%d,%v), want (%d,%v)", len(s), gotL, okL, wantL, wantOkL)
		}
		gotU, okU := SumUpperASCII(s)
		wantU, wantOkU := refUpper(s)
		if gotU != wantU || okU != wantOkU {
			t.Fatalf("SumUpperASCII(len=%d): got (%d,%v), want (%d,%v)", len(s), gotU, okU, wantU, wantOkU)
		}
	}
	// Check SumShowStringASCII on printable + standard escapes and rejection on \x00 / \x7f / non-ASCII
	showStr := strings.Repeat("line\"a\\b\tc\n\r123456789", 50)
	gotS, okS := SumShowStringASCII(showStr)
	if !okS {
		t.Fatalf("SumShowStringASCII rejected valid ASCII escapes")
	}
	// Compute reference from escaped string
	var wantS int64 = '"' + '"'
	for i := 0; i < len(showStr); i++ {
		switch showStr[i] {
		case '"':
			wantS += '\\' + '"'
		case '\\':
			wantS += '\\' + '\\'
		case '\n':
			wantS += '\\' + 'n'
		case '\r':
			wantS += '\\' + 'r'
		case '\t':
			wantS += '\\' + 't'
		default:
			wantS += int64(showStr[i])
		}
	}
	if gotS != wantS {
		t.Fatalf("SumShowStringASCII: got %d, want %d", gotS, wantS)
	}
	for _, bad := range []string{"\x00", "\x1f", "\x7f", "abcédef"} {
		if _, ok := SumShowStringASCII(bad); ok {
			t.Fatalf("SumShowStringASCII should reject %q", bad)
		}
	}
}

func TestStringCharAtCUAndIsCachedASCII(t *testing.T) {
	// Empty string and out-of-bounds indices.
	for _, idx := range []int64{-1, 0, 1} {
		if c, ok := StringCharAtCU(idx, ""); ok || c != "" {
			t.Fatalf("empty string idx=%d: got (%q, %v), want (\"\", false)", idx, c, ok)
		}
	}

	// Short ASCII (< 128 bytes) resolves all indices without heap-allocating a cache entry.
	short := "(12+34)*5-(6*7+8)+(9+10)*3"
	for i := 0; i < len(short); i++ {
		c, ok := StringCharAtCU(int64(i), short)
		if !ok || c != short[i:i+1] {
			t.Fatalf("short idx=%d: got (%q, %v), want (%q, true)", i, c, ok, short[i:i+1])
		}
	}
	if StringIsCachedASCII(short) {
		t.Fatalf("short ASCII string (< 128 bytes) must not allocate a cache entry")
	}
	if !StringIsASCII(short) {
		t.Fatalf("expected short ASCII string to report ASCII")
	}
	sub := short[:10]
	if c, ok := StringCharAtCU(10, sub); ok || c != "" {
		t.Fatalf("sub OOB idx=10: got (%q, %v)", c, ok)
	}
	if c, ok := StringCharAtCU(9, sub); !ok || c != sub[9:10] {
		t.Fatalf("sub idx=9: got (%q, %v)", c, ok)
	}

	// Medium/Long ASCII (128 bytes .. 1 MiB) caches and serves all indices.
	longASCII := strings.Repeat("abcd0123", 1024)
	if c, ok := StringCharAtCU(4095, longASCII); !ok || c != "3" {
		t.Fatalf("longASCII idx=4095: got (%q, %v)", c, ok)
	}
	if !StringIsCachedASCII(longASCII) {
		t.Fatalf("expected longASCII to be cached")
	}
	// Prefix slice sharing backing array has different length -> must not falsely match cache.
	longSub := longASCII[:128]
	if StringIsCachedASCII(longSub) {
		t.Fatalf("prefix slice must not match cached longer string")
	}
	if c, ok := StringCharAtCU(-1, longASCII); ok || c != "" {
		t.Fatalf("longASCII idx=-1: got (%q, %v)", c, ok)
	}
	if c, ok := StringCharAtCU(int64(len(longASCII)), longASCII); ok || c != "" {
		t.Fatalf("longASCII OOB: got (%q, %v)", c, ok)
	}

	// Huge ASCII (> 1 MiB) must not be pinned in lastASCIIString but still resolves accurately.
	huge := strings.Repeat("x", (1<<20)+17)
	if c, ok := StringCharAtCU(int64(len(huge)-1), huge); !ok || c != "x" {
		t.Fatalf("huge last char: got (%q, %v)", c, ok)
	}
	if StringIsCachedASCII(huge) {
		t.Fatalf("string > 1 MiB must not be pinned in cache")
	}

	// Non-ASCII UTF-8 and UTF-16 surrogate pairs must never be cached as ASCII.
	unicodeStr := "aé漢😀z" // UTF-16 code units: 0:'a', 1:'é', 2:'漢', 3:hi(😀), 4:lo(😀), 5:'z'
	wantCU := []string{"a", "é", "漢", "\xed\xa0\xbd", "\xed\xb8\x80", "z"}
	for i, want := range wantCU {
		got, ok := StringCharAtCU(int64(i), unicodeStr)
		if !ok || got != want {
			t.Fatalf("unicode idx=%d: got (%x, %v), want (%x, true)", i, got, ok, want)
		}
		if StringIsCachedASCII(unicodeStr) {
			t.Fatalf("non-ASCII string must never be cached as ASCII")
		}
	}
	if c, ok := StringCharAtCU(int64(len(wantCU)), unicodeStr); ok || c != "" {
		t.Fatalf("unicode OOB: got (%x, %v)", c, ok)
	}

	// Concurrent stress under -race mixing short ASCII, long ASCII, and non-ASCII.
	var wg sync.WaitGroup
	inputs := []string{short, sub, longASCII, unicodeStr}
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for iter := 0; iter < 200; iter++ {
				s := inputs[(id+iter)%len(inputs)]
				if StringIsCachedASCII(s) {
					if len(s) > 0 {
						_ = s[0:1]
					}
				} else {
					_, _ = StringCharAtCU(0, s)
				}
				if s == unicodeStr {
					got, ok := StringCharAtCU(5, s)
					if !ok || got != "z" {
						t.Errorf("concurrent unicode mismatch: %q %v", got, ok)
					}
				}
			}
		}(g)
	}
	wg.Wait()
}

func TestStringIsASCIIFastAndOrdMapDenseSlice(t *testing.T) {
	lengths := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 15, 16, 17, 35, 63, 64, 127, 128, 129, 200}
	for _, n := range lengths {
		ascii := strings.Repeat("a", n)
		if !StringIsASCIIFast(ascii) {
			t.Fatalf("StringIsASCIIFast failed on pure ASCII len=%d", n)
		}
		if !isASCIIPrefix(ascii, n) {
			t.Fatalf("isASCIIPrefix failed on pure ASCII len=%d", n)
		}
		if n == 0 {
			continue
		}
		positions := []int{0, n / 2, n - 1}
		if n <= 8 {
			positions = make([]int, n)
			for i := 0; i < n; i++ {
				positions[i] = i
			}
		}
		for _, pos := range positions {
			buf := []byte(ascii)
			buf[pos] = 0x80
			nonASCII := string(buf)
			if StringIsASCIIFast(nonASCII) {
				t.Fatalf("StringIsASCIIFast false positive at len=%d pos=%d", n, pos)
			}
			if isASCIIPrefix(nonASCII, n) {
				t.Fatalf("isASCIIPrefix false positive at len=%d pos=%d", n, pos)
			}
			if pos > 0 && !isASCIIPrefix(nonASCII, pos) {
				t.Fatalf("isASCIIPrefix false negative before non-ASCII byte at len=%d pos=%d", n, pos)
			}
		}
	}

	// Non-map / empty OrdMap must return nil slice
	if s, _ := OrdMapDenseSlice(Value{}); s != nil {
		t.Fatalf("expected nil dense slice for zero Value, got len=%d", len(s))
	}
	empty := OrdMapVal(nil)
	if s, _ := OrdMapDenseSlice(empty); s != nil {
		t.Fatalf("expected nil dense slice for empty OrdMap, got len=%d", len(s))
	}
	// Contiguous integer keys 0..63 should expose a dense slice matching OrdMapLookupInt
	dense := empty
	for k := int64(0); k < 64; k++ {
		dense = OrdMapInsertInt(k, Int(k*10+1), dense)
	}
	if s, base := OrdMapDenseSlice(dense); s != nil {
		for k := int64(0); k < 64; k++ {
			idx := k - base
			if idx < 0 || idx >= int64(len(s)) || s[idx].IntVal != k*10+1 {
				t.Fatalf("OrdMapDenseSlice mismatch at key=%d (base=%d)", k, base)
			}
		}
	}
	// Sparse negative/huge keys must stay safe (either nil or accurate entries)
	sparse := OrdMapInsertInt(-100000, Int(7), OrdMapInsertInt(100000, Int(9), empty))
	if s, _ := OrdMapDenseSlice(sparse); s != nil {
		t.Fatalf("expected nil dense slice for wide sparse OrdMap, got len=%d", len(s))
	}
}

func TestStringHasPrefixSuffixCUAndOrdStrTree(t *testing.T) {
	hiSurr := string([]byte{0xed, 0xa0, 0xbd}) // U+D83D (high surrogate of U+1F600)
	loSurr := string([]byte{0xed, 0xb8, 0x80}) // U+DE00 (low surrogate of U+1F600)
	badCont := string([]byte{0x80})
	truncLead := string([]byte{0xc3})
	samples := []string{
		"",
		"a",
		"FROM",
		"FROM alpine:3.19",
		"héllo",
		"😀",
		"a😀b",
		hiSurr,
		loSurr,
		"a" + hiSurr,
		loSurr + "b",
		hiSurr + loSurr,
		"prefix😀suffix",
		truncLead,
		"\xc3\xa9",
		badCont,
		"x" + badCont + "y",
		strings.Repeat("abc", 40) + "😀" + strings.Repeat("xyz", 40),
	}
	for _, s := range samples {
		for _, p := range samples {
			wantPfx := StringTakeCU(StringLengthCU(p), s) == p
			gotPfx := StringHasPrefixCU(s, p)
			if gotPfx != wantPfx {
				t.Fatalf("StringHasPrefixCU(%x, %x) = %v, want %v", s, p, gotPfx, wantPfx)
			}
			wantSfx := StringDropCU(StringLengthCU(s)-StringLengthCU(p), s) == p
			gotSfx := StringHasSuffixCU(s, p)
			if gotSfx != wantSfx {
				t.Fatalf("StringHasSuffixCU(%x, %x) = %v, want %v", s, p, gotSfx, wantSfx)
			}
		}
	}

	// Verify single-Compare ordStrTree operations across insert, lookup, update,
	// insertIfAbsent, insertWith, and delete.
	var root *ordStrTreeNode
	keys := []string{"delta", "alpha", "echo", "bravo", "charlie", "foxtrot", "", "a", "aa", "ab", "b"}
	for i, k := range keys {
		var ins bool
		root, ins = root.insert(k, Int(int64(i+1)))
		if !ins {
			t.Fatalf("expected fresh insert for %q", k)
		}
	}
	for i, k := range keys {
		v, ok := ordStrTreeLookup(root, k)
		if !ok || v.IntVal != int64(i+1) {
			t.Fatalf("lookup(%q) = (%v, %v), want %d", k, v, ok, i+1)
		}
	}
	if _, ok := ordStrTreeLookup(root, "missing"); ok {
		t.Fatalf("unexpected hit for missing key")
	}
	root2, ins := root.insertIfAbsent("alpha", Int(999))
	if ins || root2 != root {
		t.Fatalf("insertIfAbsent on existing key mutated tree")
	}
	root3, ins := root.insertWith("bravo", Int(100), func(a, b Value) Value { return Int(a.IntVal + b.IntVal) }, false)
	if ins {
		t.Fatalf("insertWith on existing key reported inserted=true")
	}
	if v, ok := ordStrTreeLookup(root3, "bravo"); !ok || v.IntVal != 104 {
		t.Fatalf("insertWith result = (%v, %v), want 104", v, ok)
	}
	// Original persistent root must be untouched
	if v, ok := ordStrTreeLookup(root, "bravo"); !ok || v.IntVal != 4 {
		t.Fatalf("original persistent root mutated: (%v, %v)", v, ok)
	}
	cur := root
	for _, k := range keys {
		var del bool
		cur, del = cur.delete(k)
		if !del {
			t.Fatalf("delete(%q) failed", k)
		}
		if _, ok := ordStrTreeLookup(cur, k); ok {
			t.Fatalf("key %q still present after delete", k)
		}
	}
	if cur != nil {
		t.Fatalf("expected empty tree after deleting all keys")
	}
}
