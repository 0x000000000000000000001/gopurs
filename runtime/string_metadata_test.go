package gopurs_runtime

import (
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"
	"unsafe"
)

func referenceCodeUnits(s string) int {
	units := 0
	for len(s) > 0 {
		if len(s) >= 3 && s[0] == 0xed && s[1] >= 0xa0 && s[1] <= 0xbf && s[2]&0xc0 == 0x80 {
			units++
			s = s[3:]
			continue
		}
		r, n := utf8.DecodeRuneInString(s)
		units++
		if r > 0xffff {
			units++
		}
		s = s[n:]
	}
	return units
}
func TestOptionalStringMetadata(t *testing.T) {
	if unsafe.Sizeof(Value{}) != 24 {
		t.Fatal("Value grew")
	}
	inputs := []string{"", "a", "abc", "a😀é", "\xed\xa0\x80", "\xed\xbf\xbf", "\xff\xc0\xaf", "\xe0\x9f\xbf", "\xf0\x8f\xbf\xbf", "\xf4\x90\x80\x80", strings.Repeat("a😀é", 1000)}
	for _, s := range inputs {
		units := referenceCodeUnits(s)
		plain := Str(s)
		if plain.IntVal != int64(len(s)) {
			t.Fatal("ordinary Str gained metadata")
		}
		cached := StrWithCodeUnits(s, units)
		if got, known := CachedStringCodeUnits(cached); !known || got != units {
			t.Fatal("metadata inaccessible")
		}
		if len(s) > 0 {
			if _, known := CachedStringCodeUnits(plain); known {
				t.Fatal("ordinary nonempty string gained metadata")
			}
		}
		for _, value := range []Value{plain, cached, NormalizeStringValue(cached), Box(any(cached)), AnyToValue(any(cached))} {
			if value.StrVal() != s || StringCodeUnitsLength(value) != units {
				t.Fatalf("roundtrip %x", s)
			}
		}
		if cached != NormalizeStringValue(cached) {
			t.Fatal("normalization lost metadata")
		}
		if cached != Box(any(cached)) {
			t.Fatal("polymorphic FFI lost metadata")
		}
		if plain != NormalizeStringValue(plain) {
			t.Fatal("normalization changed plain representation")
		}
	}
	empty := StrWithCodeUnits("", 0)
	if empty.IntVal != 0 || empty.UnsafePtr != nil || StringCodeUnitsLength(empty) != 0 {
		t.Fatal("empty layout")
	}
	for _, value := range []Value{Value{}, Int(42), Bool(true)} {
		if _, known := CachedStringCodeUnits(value); known {
			t.Fatal("cached length on non-string")
		}
		if NormalizeStringValue(value) != Str(value.StrVal()) {
			t.Fatal("non-string normalization changed semantics")
		}
	}
}
func TestStringMetadataBounds(t *testing.T) {
	max := int(stringCodeUnitsMask)
	for _, pair := range [][2]int{{0, 0}, {1, 1}, {max, 0}, {max, max}} {
		packed, ok := packStringCodeUnits(pair[0], pair[1])
		if !ok || packed >= 0 || int((-1-packed)>>31) != pair[0] || int((-1-packed)&stringCodeUnitsMask) != pair[1] {
			t.Fatal(pair, packed, ok)
		}
	}
	for _, pair := range [][2]int{{-1, 0}, {1, -1}, {1, 2}, {max + 1, 0}, {max + 1, max + 1}} {
		if _, ok := packStringCodeUnits(pair[0], pair[1]); ok {
			t.Fatal("must fall back", pair)
		}
	}
	for _, units := range []int{-1, 4, max + 1} {
		plain := Str("abc")
		value := StrWithCodeUnits("abc", units)
		if value != plain || StringCodeUnitsLength(value) != 3 {
			t.Fatal("fallback", units)
		}
	}
}

func TestStringCodeUnitsLengthsEqual(t *testing.T) {
	inputs := []string{
		"", "a", "ab", "\x00", "é", "中", "😀", "éé", "aé😀z",
		"\xed\xa0\x80", "\xed\xbf\xbf", "\xed\xa0\x80\xed\xb0\x80",
		"\xff\xc0\xaf", "\xe0\x9f\xbf", "\xf0\x8f\xbf\xbf", "\xf4\x90\x80\x80",
	}
	type fixture struct {
		value Value
		units int
	}
	var fixtures []fixture
	for _, input := range inputs {
		// Include shared prefixes/suffixes and slices inside UTF-8 sequences.
		// Equal byte lengths need not imply equal UTF-16 lengths, or vice versa.
		for start := 0; start <= len(input); start++ {
			for end := start; end <= len(input); end++ {
				view := input[start:end]
				units := referenceCodeUnits(view)
				copy := strings.Clone(view)
				for _, value := range []Value{Str(view), StrWithCodeUnits(view, units), Str(copy), StrWithCodeUnits(copy, units)} {
					fixtures = append(fixtures, fixture{value, units})
				}
			}
		}
	}
	for _, left := range fixtures {
		for _, right := range fixtures {
			if got, want := StringCodeUnitsLengthsEqual(left.value, right.value), left.units == right.units; got != want {
				t.Fatalf("length equality of %x and %x: got %v, want %v", left.value.StrVal(), right.value.StrVal(), got, want)
			}
		}
	}
}

var stringLengthComparisonSink bool

func TestStringCodeUnitsLengthComparisonDoesNotAllocate(t *testing.T) {
	text := strings.Repeat("a😀é", 1000)
	plain := Str(text)
	cachedCopy := StrWithCodeUnits(strings.Clone(text), referenceCodeUnits(text))
	for _, pair := range [][2]Value{{plain, plain}, {plain, cachedCopy}, {plain, Str("different")}} {
		if allocations := testing.AllocsPerRun(100, func() {
			stringLengthComparisonSink = StringCodeUnitsLengthsEqual(pair[0], pair[1])
		}); allocations != 0 {
			t.Fatalf("length comparison allocated: %v", allocations)
		}
	}
}

var stringMetadataSink Value

func TestStringBoxingRemainsAllocationFree(t *testing.T) {
	text := strings.Repeat("a😀é", 1000)
	units := referenceCodeUnits(text)
	for name, box := range map[string]func() Value{
		"ordinary":     func() Value { return Str(text) },
		"known length": func() Value { return StrWithCodeUnits(text, units) },
	} {
		if allocations := testing.AllocsPerRun(100, func() { stringMetadataSink = box() }); allocations != 0 {
			t.Fatalf("%s boxing allocated: %v", name, allocations)
		}
	}
}

//go:noinline
func retainedStringWithMetadata() Value {
	text := strings.Repeat("padding", 1024) + "é😀\xed\xa0\x80\x00"
	return StrWithCodeUnits(text[len("padding")*1024:], 5)
}

func TestStringMetadataRetainsBytes(t *testing.T) {
	value := retainedStringWithMetadata()
	runtime.GC()
	if value.StrVal() != "é😀\xed\xa0\x80\x00" || StringCodeUnitsLength(value) != 5 {
		t.Fatal("metadata string lost its backing storage")
	}
}

func TestStringIsASCIIAndCharAtCUCache(t *testing.T) {
	asciiCases := []string{
		"",
		"a",
		"hello",
		"0123456789abcde",     // 15 bytes (< 16 threshold)
		"0123456789abcdef",    // 16 bytes (exact threshold)
		"0123456789abcdefXYZ", // 19 bytes (2 SWAR words + 3 tail)
		strings.Repeat("1+2*3-4", 50),
		"\x00\x01\x7f",
	}
	for _, s := range asciiCases {
		if !StringIsASCII(s) || !StringIsASCIISlow(s) {
			t.Fatalf("expected ASCII for %q", s)
		}
		for i := 0; i < len(s); i++ {
			ch, ok := StringCharAtCU(int64(i), s)
			if !ok || ch != s[i:i+1] {
				t.Fatalf("StringCharAtCU(%d, %q) = (%q,%v)", i, s, ch, ok)
			}
		}
		if _, ok := StringCharAtCU(int64(len(s)), s); ok {
			t.Fatalf("out-of-bounds StringCharAtCU succeeded for %q", s)
		}
		if _, ok := StringCharAtCU(-1, s); ok {
			t.Fatalf("negative StringCharAtCU succeeded for %q", s)
		}
	}

	nonAsciiCases := []string{
		"\x80",
		"é",
		"aé",
		"01234567é",
		"0123456789abcdefé",
		"0123456789abcdef" + strings.Repeat("x", 32) + "\x80",
		"a😀b",
		strings.Repeat("ascii_prefix_", 4) + "😀" + "tail",
	}
	for _, s := range nonAsciiCases {
		if StringIsASCII(s) || StringIsASCIISlow(s) {
			t.Fatalf("expected non-ASCII for %q", s)
		}
		units := referenceCodeUnits(s)
		if ch, ok := StringCharAtCU(int64(units), s); ok || ch != "" {
			t.Fatalf("out-of-bounds non-ASCII StringCharAtCU = (%q,%v)", ch, ok)
		}
	}
	// Verify surrogate-pair indexing on emoji string
	if ch, ok := StringCharAtCU(0, "a😀b"); !ok || ch != "a" {
		t.Fatalf("a😀b[0] = (%q,%v)", ch, ok)
	}
	if ch, ok := StringCharAtCU(3, "a😀b"); !ok || ch != "b" {
		t.Fatalf("a😀b[3] = (%q,%v)", ch, ok)
	}
}

var charAtCUSink string
var charAtCUOkSink bool

func TestStringCharAtCUShortASCIIFastPath(t *testing.T) {
	// Exercise pure ASCII lengths across the 8, 16, 31, 32, 33 boundaries and JSON floats.
	pureASCII := []string{
		"",
		"x",
		"12345678",
		"123456789",
		"-123.4567890123456789",
		strings.Repeat("a", 31),
		strings.Repeat("b", 32),
		strings.Repeat("c", 33),
		strings.Repeat("0123456789", 4),
	}
	for _, s := range pureASCII {
		for i := 0; i < len(s); i++ {
			ch, ok := StringCharAtCU(int64(i), s)
			if !ok || ch != s[i:i+1] {
				t.Fatalf("ASCII StringCharAtCU(%d, len=%d) = (%q, %v), want (%q, true)", i, len(s), ch, ok, s[i:i+1])
			}
		}
		for _, bad := range []int64{-1, int64(len(s)), int64(len(s) + 1)} {
			if ch, ok := StringCharAtCU(bad, s); ok || ch != "" {
				t.Fatalf("ASCII OOB StringCharAtCU(%d, len=%d) = (%q, %v)", bad, len(s), ch, ok)
			}
		}
	}

	// Non-ASCII byte at or before index n must never take the short-ASCII shortcut.
	for _, prefixLen := range []int{0, 1, 7, 8, 15, 20, 30, 31, 32} {
		prefix := strings.Repeat("p", prefixLen)
		// 2-byte UTF-8 rune (1 UTF-16 code unit) followed by ASCII 'z'.
		s2 := prefix + "é" + "z"
		for i := 0; i < prefixLen; i++ {
			if ch, ok := StringCharAtCU(int64(i), s2); !ok || ch != "p" {
				t.Fatalf("prefixLen=%d s2[%d] = (%q, %v), want p", prefixLen, i, ch, ok)
			}
		}
		if ch, ok := StringCharAtCU(int64(prefixLen), s2); !ok || ch != "é" {
			t.Fatalf("prefixLen=%d s2[%d] = (%q, %v), want é", prefixLen, prefixLen, ch, ok)
		}
		if ch, ok := StringCharAtCU(int64(prefixLen+1), s2); !ok || ch != "z" {
			t.Fatalf("prefixLen=%d s2[%d] = (%q, %v), want z", prefixLen, prefixLen+1, ch, ok)
		}
		if _, ok := StringCharAtCU(int64(prefixLen+2), s2); ok {
			t.Fatalf("prefixLen=%d s2 OOB should fail", prefixLen)
		}

		// 4-byte UTF-8 emoji (2 UTF-16 code units) followed by ASCII 'z'.
		s4 := prefix + "😀" + "z"
		if ch, ok := StringCharAtCU(int64(prefixLen+2), s4); !ok || ch != "z" {
			t.Fatalf("prefixLen=%d s4[%d] = (%q, %v), want z", prefixLen, prefixLen+2, ch, ok)
		}
		if _, ok := StringCharAtCU(int64(prefixLen+3), s4); ok {
			t.Fatalf("prefixLen=%d s4 OOB should fail", prefixLen)
		}
	}

	// Short-ASCII indexing on 21-byte JSON number must not allocate.
	jsonNum := "-123.4567890123456789"
	if allocs := testing.AllocsPerRun(100, func() {
		for i := int64(0); i < int64(len(jsonNum)); i++ {
			charAtCUSink, charAtCUOkSink = StringCharAtCU(i, jsonNum)
		}
	}); allocs != 0 {
		t.Fatalf("short ASCII StringCharAtCU allocated %v", allocs)
	}
}

func TestStringFromCharArrayToCodePointArrayAndContainsCU(t *testing.T) {
	// 1. StringFromCharArray & StringFromCharArrayValue across ASCII, UTF-8, and WTF-8 surrogates.
	hiSurr := "\xed\xa0\xbd" // U+D83D
	loSurr := "\xed\xb8\x80" // U+DE00
	cases := []struct {
		chars []string
		want  string
	}{
		{nil, ""},
		{[]string{"a", "b", "c", "1", "2", "3"}, "abc123"},
		{[]string{"a", "é", "中", "z"}, "aé中z"},
		{[]string{"x", hiSurr, loSurr, "y"}, "x😀y"},
		{[]string{hiSurr}, hiSurr},
		{[]string{loSurr, hiSurr}, loSurr + hiSurr},
		{[]string{"a", "b", hiSurr, "c", hiSurr, loSurr}, "ab" + hiSurr + "c😀"},
	}
	for _, tc := range cases {
		if got := StringFromCharArray(tc.chars); got != tc.want {
			t.Fatalf("StringFromCharArray(%q) = %x, want %x", tc.chars, got, tc.want)
		}
		if got := StringFromCharArrayValue(StringArray(tc.chars)); got != tc.want {
			t.Fatalf("StringFromCharArrayValue(StringArray(%q)) = %x, want %x", tc.chars, got, tc.want)
		}
		boxed := make([]Value, len(tc.chars))
		for i, c := range tc.chars {
			boxed[i] = Str(c)
		}
		if got := StringFromCharArrayValue(Array(boxed)); got != tc.want {
			t.Fatalf("StringFromCharArrayValue(Array(%q)) = %x, want %x", tc.chars, got, tc.want)
		}
	}

	// 2. StringToCodePointArray across ASCII, UTF-8, WTF-8 surrogate pairs, isolated surrogates, and malformed UTF-8.
	cpCases := []struct {
		in   string
		want []int64
	}{
		{"", []int64{}},
		{"Hello, 0123!", []int64{'H', 'e', 'l', 'l', 'o', ',', ' ', '0', '1', '2', '3', '!'}},
		{"aé中😀z", []int64{'a', 0xe9, 0x4e2d, 0x1f600, 'z'}},
		{"x" + hiSurr + loSurr + "y", []int64{'x', 0x1f600, 'y'}},
		{"x" + hiSurr + "y", []int64{'x', 0xd83d, 'y'}},
		{"\xff\x80", []int64{0xfffd, 0xfffd}},
	}
	for _, tc := range cpCases {
		got := StringToCodePointArray(tc.in)
		if len(got) != len(tc.want) {
			t.Fatalf("StringToCodePointArray(%x) len=%d, want %d (%v)", tc.in, len(got), len(tc.want), got)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("StringToCodePointArray(%x)[%d] = 0x%x, want 0x%x", tc.in, i, got[i], tc.want[i])
			}
		}
	}

	// 3. StringContainsCU across ASCII, UTF-8, and WTF-8 surrogate half matching.
	if !StringContainsCU("", "abc") || !StringContainsCU("bc", "abcd") || StringContainsCU("\x00", "abcd") {
		t.Fatal("ASCII StringContainsCU mismatch")
	}
	if !StringContainsCU("\x00", "ab\x00cd") || !StringContainsCU("é", "aé😀z") || !StringContainsCU("😀", "aé😀z") {
		t.Fatal("UTF-8 StringContainsCU mismatch")
	}
	// Searching for a lone high or low WTF-8 surrogate inside a 4-byte UTF-8 emoji matches under UTF-16 semantics.
	if !StringContainsCU(hiSurr, "a😀b") || !StringContainsCU(loSurr, "a😀b") {
		t.Fatal("WTF-8 surrogate StringContainsCU mismatch")
	}
	if StringContainsCU(hiSurr, "abc") {
		t.Fatal("unexpected surrogate match in ASCII string")
	}

	// 4. Cached ASCII doc substring hits fast path in StringCharAtCU without rescanning.
	doc := strings.Repeat("key = \"value\"\n", 30) // > 256 bytes, caches in lastDocASCII
	if !StringIsASCII(doc) {
		t.Fatal("expected doc ASCII")
	}
	sub := doc[10:25]
	if allocs := testing.AllocsPerRun(100, func() {
		for i := int64(0); i < int64(len(sub)); i++ {
			charAtCUSink, charAtCUOkSink = StringCharAtCU(i, sub)
		}
	}); allocs != 0 {
		t.Fatalf("cached ASCII substring StringCharAtCU allocated %v", allocs)
	}
}

func TestStringToCodePointArrayMixedSWARAndAlignments(t *testing.T) {
	hiSurr := "\xed\xa0\xbd" // U+D83D
	loSurr := "\xed\xb8\x80" // U+DE00
	// Test non-ASCII runes at every byte alignment 0..16, with long ASCII runs before and after.
	for lead := 0; lead <= 16; lead++ {
		prefix := strings.Repeat("a", lead)
		for _, mid := range []struct {
			s   string
			cps []int64
		}{
			{"\u2014", []int64{0x2014}},
			{"\xc3\xa9", []int64{0xe9}},
			{"\xe4\xb8\xad", []int64{0x4e2d}},
			{"\xf0\x9f\x98\x80", []int64{0x1f600}},
			{hiSurr + loSurr, []int64{0x1f600}},
			{hiSurr, []int64{0xd83d}},
			{loSurr, []int64{0xde00}},
			{"\xff", []int64{0xfffd}},
		} {
			for trail := 0; trail <= 17; trail += 5 {
				suffix := strings.Repeat("z", trail)
				s := prefix + mid.s + suffix
				got := StringToCodePointArray(s)
				want := make([]int64, 0, lead+len(mid.cps)+trail)
				for i := 0; i < lead; i++ {
					want = append(want, 'a')
				}
				want = append(want, mid.cps...)
				for i := 0; i < trail; i++ {
					want = append(want, 'z')
				}
				if len(got) != len(want) {
					t.Fatalf("lead=%d trail=%d mid=%x: len=%d want=%d", lead, trail, mid.s, len(got), len(want))
				}
				for i := range want {
					if got[i] != want[i] {
						t.Fatalf("lead=%d trail=%d mid=%x [%d]: got=0x%x want=0x%x", lead, trail, mid.s, i, got[i], want[i])
					}
				}
			}
		}
	}

	// Single allocation on a large mixed ASCII + UTF-8 markdown-like document.
	mixedDoc := strings.Repeat("# Heading line with ASCII text 0123456789\n", 40) + "\u2014" + strings.Repeat("body text\n", 40)
	var cpSink []int64
	if allocs := testing.AllocsPerRun(50, func() {
		cpSink = StringToCodePointArray(mixedDoc)
	}); allocs != 1 {
		t.Fatalf("mixed ASCII+UTF-8 StringToCodePointArray allocated %v times, want 1", allocs)
	}
	if len(cpSink) != len(mixedDoc)-2 {
		t.Fatalf("unexpected mixedDoc code point count: got %d want %d", len(cpSink), len(mixedDoc)-2)
	}
}

func TestStringFromCodePointArrayAndValue(t *testing.T) {
	hiSurr := "\xed\xa0\xbd" // U+D83D
	loSurr := "\xed\xb8\x80" // U+DE00
	cases := []struct {
		cps  []int64
		want string
	}{
		{nil, ""},
		{[]int64{}, ""},
		{[]int64{'a'}, "a"},
		{[]int64{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', 'a', 'b', 'c', 'd', 'e', 'f', 'g'}, "0123456789abcdefg"},
		{[]int64{0x00, 0x7f, 'A', 'Z'}, "\x00\x7fAZ"},
		{[]int64{'a', 0xe9, 0x4e2d, 0x1f600, 'z'}, "a\xc3\xa9\xe4\xb8\xad\xf0\x9f\x98\x80z"},
		{[]int64{'x', 0xd83d, 0xde00, 'y'}, "x" + hiSurr + loSurr + "y"},
		{[]int64{'a', -1, 0x110000, 'b'}, "a\xef\xbf\xbd\xef\xbf\xbdb"},
	}
	for _, tc := range cases {
		if got := StringFromCodePointArray(tc.cps); got != tc.want {
			t.Fatalf("StringFromCodePointArray(%v) = %x, want %x", tc.cps, got, tc.want)
		}
		// TypeIntArray
		if got := StringFromCodePointArrayValue(IntArrayRaw(tc.cps)); got != tc.want {
			t.Fatalf("StringFromCodePointArrayValue(IntArrayRaw %v) = %x, want %x", tc.cps, got, tc.want)
		}
		// TypeInt32Array
		i32 := make([]int32, len(tc.cps))
		for i, c := range tc.cps {
			i32[i] = int32(c)
		}
		if got := StringFromCodePointArrayValue(Int32Array(i32)); got != tc.want {
			t.Fatalf("StringFromCodePointArrayValue(Int32Array %v) = %x, want %x", tc.cps, got, tc.want)
		}
		// Boxed TypeArray
		boxed := make([]Value, len(tc.cps))
		for i, c := range tc.cps {
			boxed[i] = Int(c)
		}
		if got := StringFromCodePointArrayValue(Array(boxed)); got != tc.want {
			t.Fatalf("StringFromCodePointArrayValue(Array %v) = %x, want %x", tc.cps, got, tc.want)
		}
	}
}

func TestStringJoinWithAndStringBuilderWriteJoinWith(t *testing.T) {
	cases := []struct {
		sep  string
		xs   []string
		want string
	}{
		{",", nil, ""},
		{",", []string{}, ""},
		{",", []string{"only"}, "only"},
		{"", []string{"a", "bb", "ccc"}, "abbccc"},
		{", ", []string{"alpha", "beta", "gamma"}, "alpha, beta, gamma"},
		{"/", []string{"", "a", "", "b", ""}, "/a//b/"},
		{"\u2014", []string{"\xc3\xa9", "\xf0\x9f\x98\x80", "z"}, "\xc3\xa9\u2014\xf0\x9f\x98\x80\u2014z"},
	}
	for _, tc := range cases {
		if got := StringJoinWith(tc.sep, tc.xs); got != tc.want {
			t.Fatalf("StringJoinWith(%q, %q) = %q, want %q", tc.sep, tc.xs, got, tc.want)
		}
		if got := StringJoinWithValue(tc.sep, StringArray(tc.xs)); got != tc.want {
			t.Fatalf("StringJoinWithValue(StringArray) = %q, want %q", got, tc.want)
		}
		boxed := make([]Value, len(tc.xs))
		for i, s := range tc.xs {
			boxed[i] = Str(s)
		}
		if got := StringJoinWithValue(tc.sep, Array(boxed)); got != tc.want {
			t.Fatalf("StringJoinWithValue(Array) = %q, want %q", got, tc.want)
		}

		// Test StringBuilder.WriteJoinWith and WriteJoinWithValue across empty and pre-populated builders.
		for _, pfx := range []string{"", "[", "prefix:"} {
			var b1 StringBuilder
			if pfx != "" {
				b1.WriteString(pfx)
			}
			b1.WriteJoinWith(tc.sep, tc.xs)
			if got := b1.String(); got != pfx+tc.want {
				t.Fatalf("WriteJoinWith(pfx=%q) = %q, want %q", pfx, got, pfx+tc.want)
			}

			var b2 StringBuilder
			if pfx != "" {
				b2.WriteString(pfx)
			}
			b2.WriteJoinWithValue(tc.sep, StringArray(tc.xs))
			if got := b2.String(); got != pfx+tc.want {
				t.Fatalf("WriteJoinWithValue(StringArray, pfx=%q) = %q, want %q", pfx, got, pfx+tc.want)
			}

			var b3 StringBuilder
			if pfx != "" {
				b3.WriteString(pfx)
			}
			b3.WriteJoinWithValue(tc.sep, Array(boxed))
			if got := b3.String(); got != pfx+tc.want {
				t.Fatalf("WriteJoinWithValue(Array, pfx=%q) = %q, want %q", pfx, got, pfx+tc.want)
			}
		}
	}
}

func TestStringLengthCUSWARAndCache(t *testing.T) {
	hiSurr := "\xed\xa0\xbd"
	loSurr := "\xed\xb8\x80"
	cases := []string{
		"",
		"a",
		"01234567",
		"0123456789abcdef0123456789abcdef",
		strings.Repeat("json_key_value_1234", 30),
		"a\xc3\xa9\xe4\xb8\xad\xf0\x9f\x98\x80z",
		"x" + hiSurr + loSurr + "y",
		"x" + hiSurr + "y",
	}
	for _, s := range cases {
		want := int64(referenceCodeUnits(s))
		if got := StringLengthCU(s); got != want {
			t.Fatalf("StringLengthCU(%x) = %d, want %d", s, got, want)
		}
		// Second call exercises cache path for longer strings.
		if got := StringLengthCU(s); got != want {
			t.Fatalf("cached StringLengthCU(%x) = %d, want %d", s, got, want)
		}
	}
}
