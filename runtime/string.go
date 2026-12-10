package gopurs_runtime

import (
	"bytes"
	"math"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode/utf8"
	"unsafe"
)

// ---- Fast ASCII-first String/Char helpers ----

func CharCode(c string) int64 {
	if len(c) == 1 && c[0] < 0x80 {
		return int64(c[0])
	}
	return charCodeSlow(c)
}

func ShowIntLength(n int64) int64 {
	var u uint64
	l := int64(1)
	if n < 0 {
		l = 2
		u = uint64(-n)
	} else {
		u = uint64(n)
	}
	for u >= 10000 {
		u /= 10000
		l += 4
	}
	if u >= 100 {
		u /= 100
		l += 2
	}
	if u >= 10 {
		l++
	}
	return l
}

func ShowNumberLength(n float64) int64 {
	if n == 0 {
		return 3
	}
	if math.IsNaN(n) {
		return 3
	}
	if math.IsInf(n, 1) {
		return 8
	}
	if math.IsInf(n, -1) {
		return 9
	}
	absN := math.Abs(n)
	if absN < 1e14 {
		q := absN * 4
		if math.Trunc(q) == q {
			qi := uint64(q)
			whole := qi >> 2
			frac := qi & 3
			l := int64(2)
			if frac == 1 || frac == 3 {
				l = 3
			}
			if n < 0 {
				l++
			}
			if whole < 10 {
				return l + 1
			}
			if whole < 100 {
				return l + 2
			}
			if whole < 1000 {
				return l + 3
			}
			return l + ShowIntLength(int64(whole))
		}
	}
	return showNumberLengthSlow(n, absN)
}

//go:noinline
func showNumberLengthSlow(n, absN float64) int64 {
	var buf [32]byte
	if absN >= 1e21 || absN < 1e-6 {
		b := strconv.AppendFloat(buf[:0], n, 'e', -1, 64)
		expIdx := bytes.IndexByte(b, 'e')
		j := expIdx + 2
		for j < len(b) && b[j] == '0' {
			j++
		}
		return int64(expIdx + 2 + (len(b) - j))
	}
	b := strconv.AppendFloat(buf[:0], n, 'f', -1, 64)
	if bytes.IndexByte(b, '.') < 0 {
		return int64(len(b) + 2)
	}
	return int64(len(b))
}

//go:noinline
func charCodeSlow(c string) int64 {
	if len(c) == 0 {
		return 0
	}
	if len(c) >= 3 && c[0] == 0xed && c[1] >= 0xa0 && c[1] <= 0xbf && c[2]&0xc0 == 0x80 {
		return int64(rune(c[0]&0x0f)<<12 | rune(c[1]&0x3f)<<6 | rune(c[2]&0x3f))
	}
	r, _ := utf8.DecodeRuneInString(c)
	if r > 0xffff {
		return int64(0xd800 + ((r - 0x10000) >> 10))
	}
	return int64(r)
}

func firstNonASCIIPrefix(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return i
		}
	}
	return len(s)
}

func stringUnitBoundaryCU(s string, index int64) (int, bool) {
	if index <= 0 {
		return 0, false
	}
	limit := int(index)
	if limit > len(s) {
		limit = len(s)
	}
	ascii := firstNonASCIIPrefix(s[:limit])
	if ascii >= int(index) {
		return int(index), false
	}
	for i, unit := ascii, int64(ascii); i < len(s); {
		if unit == index {
			return i, false
		}
		var r rune
		var size int
		if len(s)-i >= 3 && s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			r, size = rune(s[i]&0x0f)<<12|rune(s[i+1]&0x3f)<<6|rune(s[i+2]&0x3f), 3
		} else {
			r, size = utf8.DecodeRuneInString(s[i:])
		}
		if r > 0xffff {
			if unit+1 == index {
				return i, true
			}
			unit++
		}
		unit++
		i += size
	}
	return len(s), false
}

func StringTakeCU(idx int64, s string) string {
	if idx <= 0 {
		return ""
	}
	if idx <= int64(len(s)) {
		n := int(idx)
		for i := 0; i < n; i++ {
			if s[i] >= 0x80 {
				return stringTakeCUSlow(idx, s)
			}
		}
		return s[:n]
	}
	return stringTakeCUSlow(idx, s)
}

//go:noinline
func stringTakeCUSlow(idx int64, s string) string {
	end, split := stringUnitBoundaryCU(s, idx)
	if end >= len(s) {
		return s
	}
	if !split {
		return s[:end]
	}
	r, _ := utf8.DecodeRuneInString(s[end:])
	hi := uint16(0xD800 + ((r - 0x10000) >> 10))
	return s[:end] + string([]byte{0xed, 0x80 | byte(hi>>6&0x3f), 0x80 | byte(hi&0x3f)})
}

func StringDropCU(idx int64, s string) string {
	if idx <= 0 {
		return s
	}
	if idx <= int64(len(s)) {
		n := int(idx)
		for i := 0; i < n; i++ {
			if s[i] >= 0x80 {
				return stringDropCUSlow(idx, s)
			}
		}
		return s[n:]
	}
	return stringDropCUSlow(idx, s)
}

//go:noinline
func stringDropCUSlow(idx int64, s string) string {
	begin, split := stringUnitBoundaryCU(s, idx)
	if begin >= len(s) {
		return ""
	}
	if !split {
		return s[begin:]
	}
	r, size := utf8.DecodeRuneInString(s[begin:])
	lo := uint16(0xDC00 + ((r - 0x10000) & 0x3FF))
	return string([]byte{0xed, 0x80 | byte(lo>>6&0x3f), 0x80 | byte(lo&0x3f)}) + s[begin+size:]
}

var singleByteStrings = func() [256]string {
	var t [256]string
	for i := 0; i < 256; i++ {
		t[i] = string([]byte{byte(i)})
	}
	return t
}()

// StringBuilder accumulates linear strings in loops using a reusable []byte
// scratch buffer whose WriteString/Reset/String/Finish methods all inline cleanly.
// Reset keeps allocated capacity for subsequent fields; String returns a safe
// copy when the buffer may be reused; Finish transfers ownership with zero copy.
type StringBuilder struct {
	buf []byte
}

func AppendStr(b []byte, s string) []byte {
	return append(b, s...)
}

//go:noinline
func appendGrowSlow[T any](s []T, x T) []T {
	if cap(s) < 4 && unsafe.Sizeof(x) <= 32 {
		ns := make([]T, len(s)+1, 4)
		copy(ns, s)
		ns[len(s)] = x
		return ns
	}
	return append(s, x)
}

func AppendGrow[T any](s []T, x T) []T {
	if len(s) < cap(s) {
		n := len(s)
		s = s[:n+1]
		s[n] = x
		return s
	}
	return appendGrowSlow(s, x)
}

// PrependCopySlice allocates a single slice containing head followed by tail.
func PrependCopySlice[T any](head T, tail []T) []T {
	out := make([]T, 1+len(tail))
	out[0] = head
	copy(out[1:], tail)
	return out
}

func StringIndex(s, sep string) int {
	return strings.Index(s, sep)
}

func SpanOrBytesToString(src string, lo, hi int, b []byte) string {
	if lo >= 0 {
		return src[lo:hi]
	}
	if lo == -1 || len(b) == 0 {
		return ""
	}
	if len(b) == 1 {
		return singleByteStrings[b[0]]
	}
	return string(b)
}

func SpanOrBytesLen(lo, hi int, b []byte) int {
	if lo >= 0 {
		return hi - lo
	}
	if lo == -1 {
		return 0
	}
	return len(b)
}

func BytesToString(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	if len(b) == 1 {
		return singleByteStrings[b[0]]
	}
	return string(b)
}

func (b *StringBuilder) Len() int {
	return len(b.buf)
}

func (b *StringBuilder) Reset() {
	b.buf = b.buf[:0]
}

func (b *StringBuilder) WriteString(s string) (int, error) {
	b.buf = append(b.buf, s...)
	return len(s), nil
}

func (b *StringBuilder) WriteByte(c byte) error {
	b.buf = append(b.buf, c)
	return nil
}

func (b *StringBuilder) WriteInt(n int64) {
	if uint64(n) < 10 {
		b.buf = append(b.buf, byte('0'+n))
		return
	}
	if uint64(n) < 100 {
		b.buf = append(b.buf, byte('0'+n/10), byte('0'+n%10))
		return
	}
	b.buf = strconv.AppendInt(b.buf, n, 10)
}

func (b *StringBuilder) Write(p []byte) (int, error) {
	b.buf = append(b.buf, p...)
	return len(p), nil
}

func (b *StringBuilder) Grow(n int) {
	if n < 0 {
		panic("gopurs_runtime.StringBuilder.Grow: negative count")
	}
	if cap(b.buf)-len(b.buf) < n {
		buf := make([]byte, len(b.buf), 2*cap(b.buf)+n)
		copy(buf, b.buf)
		b.buf = buf
	}
}

func (b *StringBuilder) String() string {
	if len(b.buf) == 0 {
		return ""
	}
	if len(b.buf) == 1 {
		return singleByteStrings[b.buf[0]]
	}
	return string(b.buf)
}

func (b *StringBuilder) Finish() string {
	if len(b.buf) == 0 {
		return ""
	}
	s := unsafe.String(unsafe.SliceData(b.buf), len(b.buf))
	b.buf = nil
	return s
}

func SliceTakeASCII(n int64, s string) string {
	if n <= 0 {
		return ""
	}
	if n < int64(len(s)) {
		return s[:int(n)]
	}
	return s
}

func SliceDropASCII(n int64, s string) string {
	if n <= 0 {
		return s
	}
	if n < int64(len(s)) {
		return s[int(n):]
	}
	return ""
}

func SliceRangeASCII(a, b int64, s string) string {
	if a >= 0 && b >= a && b <= int64(len(s)) {
		return s[a:b]
	}
	return StringSliceCU(a, b, s)
}

func StringSliceCU(start, end int64, s string) string {
	if start >= 0 && end >= 0 {
		if start >= end {
			return ""
		}
		n := int64(len(s))
		if end <= n && (StringIsCachedASCII(s) || isASCIIPrefix(s, int(end))) {
			return s[start:end]
		}
	}
	return stringSliceCUSlow(start, end, s)
}

//go:noinline
func stringSliceCUSlow(start, end int64, s string) string {
	length := int64(CountStringCodeUnits(s))
	if start < 0 {
		start += length
	}
	if end < 0 {
		end += length
	}
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = 0
	}
	if start > length {
		start = length
	}
	if end > length {
		end = length
	}
	if start >= end {
		return ""
	}
	begin, splitBegin := stringUnitBoundaryCU(s, start)
	finish, splitEnd := stringUnitBoundaryCU(s, end)
	if !splitBegin && !splitEnd {
		return s[begin:finish]
	}
	var b strings.Builder
	if splitBegin {
		r, size := utf8.DecodeRuneInString(s[begin:])
		lo := uint16(0xDC00 + ((r - 0x10000) & 0x3FF))
		b.Write([]byte{0xed, 0x80 | byte(lo>>6&0x3f), 0x80 | byte(lo&0x3f)})
		begin += size
	}
	b.WriteString(s[begin:finish])
	if splitEnd {
		r, _ := utf8.DecodeRuneInString(s[finish:])
		hi := uint16(0xD800 + ((r - 0x10000) >> 10))
		b.Write([]byte{0xed, 0x80 | byte(hi>>6&0x3f), 0x80 | byte(hi&0x3f)})
	}
	return b.String()
}

var lastDocASCII atomic.Pointer[string]
var lastRecentASCII atomic.Pointer[string]

func isASCIIPrefix(s string, limit int) bool {
	if limit <= 0 {
		return true
	}
	p := unsafe.Pointer(unsafe.StringData(s))
	if limit >= 8 {
		end := limit - 8
		for i := 0; i < end; i += 8 {
			if *(*uint64)(unsafe.Add(p, i))&0x8080808080808080 != 0 {
				return false
			}
		}
		return *(*uint64)(unsafe.Add(p, end))&0x8080808080808080 == 0
	}
	for i := 0; i < limit; i++ {
		if *(*byte)(unsafe.Add(p, i)) >= 0x80 {
			return false
		}
	}
	return true
}

// StringIsCachedASCII reports whether s is one of the most recently validated
// pure-ASCII strings (exact backing pointer and length match).
func StringIsCachedASCII(s string) bool {
	if c := lastRecentASCII.Load(); c != nil && len(*c) == len(s) && unsafe.StringData(*c) == unsafe.StringData(s) {
		return true
	}
	if c := lastDocASCII.Load(); c != nil && len(*c) == len(s) && unsafe.StringData(*c) == unsafe.StringData(s) {
		return true
	}
	return false
}

func stringInCachedASCII(s string) bool {
	n := len(s)
	if n == 0 {
		return true
	}
	if n <= 8 {
		var acc byte
		for i := 0; i < n; i++ {
			acc |= s[i]
		}
		return acc < 0x80
	}
	p := uintptr(unsafe.Pointer(unsafe.StringData(s)))
	if c := lastRecentASCII.Load(); c != nil && n <= len(*c) && p-uintptr(unsafe.Pointer(unsafe.StringData(*c))) <= uintptr(len(*c)-n) {
		return true
	}
	if c := lastDocASCII.Load(); c != nil && n <= len(*c) && p-uintptr(unsafe.Pointer(unsafe.StringData(*c))) <= uintptr(len(*c)-n) {
		return true
	}
	return false
}

func cacheASCIIString(s string) {
	n := len(s)
	if n >= 256 && n <= 1<<20 {
		cp := s
		lastDocASCII.Store(&cp)
	} else if n >= 128 && n < 256 {
		cp := s
		lastRecentASCII.Store(&cp)
	}
}

// BorrowSingleBytes packs a []string whose elements are all 1-byte ASCII/byte
// strings into a compact []byte (reusing scratch to avoid heap allocation when
// len(xs) <= cap(scratch)). Returns (nil, false) if any element has len != 1.
func BorrowSingleBytes(xs []string, scratch []byte) ([]byte, bool) {
	n := len(xs)
	if n <= cap(scratch) {
		scratch = scratch[:n]
	} else {
		scratch = make([]byte, n)
	}
	for i, s := range xs {
		if len(s) != 1 {
			return nil, false
		}
		scratch[i] = s[0]
	}
	return scratch, true
}

// StringIsASCIIFast reports whether s is pure ASCII (< 0x80) using an inlineable
// <=4-byte fast check and O(1) 2-slot substring cache before scanning longer strings.
func StringIsASCIIFast(s string) bool {
	n := len(s)
	if n == 0 {
		return true
	}
	if n <= 4 {
		var acc byte
		switch n {
		case 1:
			acc = s[0]
		case 2:
			acc = s[0] | s[1]
		case 3:
			acc = s[0] | s[1] | s[2]
		default:
			acc = s[0] | s[1] | s[2] | s[3]
		}
		return acc < 0x80
	}
	return stringIsASCIIFastLong(s)
}

//go:noinline
func stringIsASCIIFastLong(s string) bool {
	if stringInCachedASCII(s) {
		return true
	}
	if len(s) < 128 {
		return isASCIIPrefix(s, len(s))
	}
	return StringIsASCIISlow(s)
}

// StringIsASCII reports whether s is pure ASCII (< 0x80).
// Checks the 2-slot ASCII cache first and scans/caches on miss.
func StringIsASCII(s string) bool {
	if stringInCachedASCII(s) {
		return true
	}
	return StringIsASCIISlow(s)
}

//go:noinline
func StringIsASCIISlow(s string) bool {
	if stringInCachedASCII(s) {
		return true
	}
	if !isASCIIPrefix(s, len(s)) {
		return false
	}
	cacheASCIIString(s)
	return true
}

func StringCharAtCU(idx int64, s string) (string, bool) {
	if uint64(idx) >= uint64(len(s)) {
		return "", false
	}
	n := int(idx)
	if n == 0 && s[0] < 0x80 {
		return s[:1], true
	}
	if stringInCachedASCII(s) {
		return s[n : n+1], true
	}
	return stringCharAtCUCacheMiss(n, s)
}

//go:noinline
func stringCharAtCUCacheMiss(n int, s string) (string, bool) {
	if n > 0 && len(s) >= 32 && len(s) <= 1<<20 && isASCIIPrefix(s, len(s)) {
		cacheASCIIString(s)
		return s[n : n+1], true
	}
	if isASCIIPrefix(s, n+1) {
		return s[n : n+1], true
	}
	return stringCharAtCUSlow(int64(n), s)
}

//go:noinline
func stringCharAtCUSlow(idx int64, s string) (string, bool) {
	offset, split := stringUnitBoundaryCU(s, idx)
	if offset >= len(s) {
		return "", false
	}
	var r rune
	var size int
	if len(s)-offset >= 3 && s[offset] == 0xed && s[offset+1] >= 0xa0 && s[offset+1] <= 0xbf && s[offset+2]&0xc0 == 0x80 {
		r, size = rune(s[offset]&0x0f)<<12|rune(s[offset+1]&0x3f)<<6|rune(s[offset+2]&0x3f), 3
	} else {
		r, size = utf8.DecodeRuneInString(s[offset:])
	}
	if r > 0xffff {
		u := r - 0x10000
		if split {
			lo := uint16(0xDC00 + (u & 0x3FF))
			return string([]byte{0xed, 0x80 | byte(lo>>6&0x3f), 0x80 | byte(lo&0x3f)}), true
		}
		hi := uint16(0xD800 + (u >> 10))
		return string([]byte{0xed, 0x80 | byte(hi>>6&0x3f), 0x80 | byte(hi&0x3f)}), true
	}
	return s[offset : offset+size], true
}

func StringUnconsCU(s string) (string, string, bool) {
	if len(s) == 0 {
		return "", "", false
	}
	if s[0] < 0x80 {
		return s[:1], s[1:], true
	}
	return stringUnconsCUSlow(s)
}

//go:noinline
func stringUnconsCUSlow(s string) (string, string, bool) {
	if len(s) >= 3 && s[0] == 0xed && s[1] >= 0xa0 && s[1] <= 0xbf && s[2]&0xc0 == 0x80 {
		return s[:3], s[3:], true
	}
	r, size := utf8.DecodeRuneInString(s)
	if r > 0xffff {
		u := r - 0x10000
		hi := uint16(0xD800 + (u >> 10))
		lo := uint16(0xDC00 + (u & 0x3FF))
		hStr := string([]byte{0xed, 0x80 | byte(hi>>6&0x3f), 0x80 | byte(hi&0x3f)})
		lStr := string([]byte{0xed, 0x80 | byte(lo>>6&0x3f), 0x80 | byte(lo&0x3f)})
		return hStr, lStr + s[size:], true
	}
	return s[:size], s[size:], true
}

// showASCIIWeight maps each byte to its code-point sum contribution under
// Data.Show.showStringImpl, or -1 for control/non-ASCII bytes that require
// strconv.Quote fallback.
var showASCIIWeight = func() [256]int16 {
	var t [256]int16
	for i := range t {
		t[i] = -1
	}
	for c := 0x20; c < 0x7f; c++ {
		t[c] = int16(c)
	}
	t['"'] = '\\' + '"'
	t['\\'] = '\\' + '\\'
	t['\n'] = '\\' + 'n'
	t['\r'] = '\\' + 'r'
	t['\t'] = '\\' + 't'
	return t
}()

// SumShowStringASCII returns the exact sum of Unicode code points of
// Data.Show.showStringImpl(s) for strings whose bytes all use the ASCII/standard
// escape fast path (\n, \r, \t, \\, \"). Returns (0, false) otherwise.
func SumShowStringASCII(s string) (int64, bool) {
	var s0, s1, s2, s3 int64
	s0 = '"' + '"'
	i := 0
	n := len(s)
	for ; i <= n-4; i += 4 {
		w0 := showASCIIWeight[s[i]]
		w1 := showASCIIWeight[s[i+1]]
		w2 := showASCIIWeight[s[i+2]]
		w3 := showASCIIWeight[s[i+3]]
		if (w0 | w1 | w2 | w3) < 0 {
			return 0, false
		}
		s0 += int64(w0)
		s1 += int64(w1)
		s2 += int64(w2)
		s3 += int64(w3)
	}
	sum := (s0 + s1) + (s2 + s3)
	for ; i < n; i++ {
		w := showASCIIWeight[s[i]]
		if w < 0 {
			return 0, false
		}
		sum += int64(w)
	}
	return sum, true
}

// Fail panics with msg out-of-line so pattern-match failure branches do not
// inflate callers' Go inline budgets with closure literals.
//
//go:noinline
func Fail[T any](msg string) T {
	panic(msg)
}

// WholeMatcher is implemented by native regex handles to return whole-match
// text without boxing arguments or allocating intermediate record/array values.
type WholeMatcher interface {
	MatchWhole(s string) (string, bool)
}

func RegexMatchWhole(re Value, s string) (string, bool, bool) {
	if re.Type == TypeAny && re.UnsafePtr != nil {
		if m, ok := (*(*any)(re.UnsafePtr)).(WholeMatcher); ok {
			t, matched := m.MatchWhole(s)
			return t, matched, true
		}
	}
	return "", false, false
}

// RegexReplacer is implemented by native regex handles to replace without
// boxing strings or indirect curried calls.
type RegexReplacer interface {
	ReplaceFast(replacement, s string) string
}

func RegexReplace(re Value, replacement, s string) (string, bool) {
	if re.Type == TypeAny && re.UnsafePtr != nil {
		if m, ok := (*(*any)(re.UnsafePtr)).(RegexReplacer); ok {
			return m.ReplaceFast(replacement, s), true
		}
	}
	return "", false
}

// RegexTester is implemented by native regex handles to test match existence
// without boxing strings or indirect curried calls.
type RegexTester interface {
	TestFast(s string) bool
}

func RegexTest(re Value, s string) (bool, bool) {
	if re.Type == TypeAny && re.UnsafePtr != nil {
		if m, ok := (*(*any)(re.UnsafePtr)).(RegexTester); ok {
			return m.TestFast(s), true
		}
	}
	return false, false
}

// RegexSpanReplacer is implemented by native regex handles to replace matches
// via a callback receiving the source string and submatch byte spans without
// bridging through []any or func(any) any.
type RegexSpanReplacer interface {
	ReplaceBySpan(s string, cb func(s string, spans []int) string) (string, bool)
}

func RegexReplaceBySpan(re Value, cb func(s string, spans []int) string, s string) (string, bool) {
	if re.Type == TypeAny && re.UnsafePtr != nil {
		if m, ok := (*(*any)(re.UnsafePtr)).(RegexSpanReplacer); ok {
			return m.ReplaceBySpan(s, cb)
		}
	}
	return "", false
}

var latin1CharStrings = func() [256]string {
	var t [256]string
	for i := 0; i < 128; i++ {
		t[i] = string([]byte{byte(i)})
	}
	for i := 128; i < 256; i++ {
		t[i] = string([]byte{0xc0 | byte(i>>6), 0x80 | byte(i&0x3f)})
	}
	return t
}()

var latin1CharValues = func() [256]Value {
	var t [256]Value
	for i := 0; i < 256; i++ {
		t[i] = StrWithCodeUnits(latin1CharStrings[i], 1)
	}
	return t
}()

// FromCharCode converts a UTF-16 code unit (0..65535) to a canonical UTF-8 /
// WTF-8 single-code-unit string matching JS String.fromCharCode.
func FromCharCode(c int64) string {
	u := uint16(c)
	if u < 256 {
		return latin1CharStrings[u]
	}
	if u < 0x800 {
		return string([]byte{0xc0 | byte(u>>6), 0x80 | byte(u&0x3f)})
	}
	return string([]byte{0xe0 | byte(u>>12), 0x80 | byte((u>>6)&0x3f), 0x80 | byte(u&0x3f)})
}

//go:noinline
func charToEnumValueSlow(n int64) (Value, bool) {
	if uint64(n) <= 65535 {
		return StrWithCodeUnits(FromCharCode(n), 1), true
	}
	return Value{}, false
}

// CharToEnumValue implements Data.Enum.charToEnum directly without sync.Once
// bounds lookups or UTF-16 length scanning.
func CharToEnumValue(n int64) (Value, bool) {
	if uint64(n) < 256 {
		return latin1CharValues[n], true
	}
	return charToEnumValueSlow(n)
}

// DecodeCodeUnit decodes the next UTF-8/WTF-8 sequence in s into one (BMP or
// isolated surrogate) or two (supplementary plane surrogate pair) 1-code-unit
// strings, returning (c1, c2, byteLen, hasSecond).
func DecodeCodeUnit(s string) (string, string, int, bool) {
	if len(s) >= 3 && s[0] == 0xed && s[1] >= 0xa0 && s[1] <= 0xbf && s[2]&0xc0 == 0x80 {
		return s[:3], "", 3, false
	}
	r, size := utf8.DecodeRuneInString(s)
	if r > 0xffff {
		u := r - 0x10000
		hi := uint16(0xd800 + (u >> 10))
		lo := uint16(0xdc00 + (u & 0x3ff))
		return FromCharCode(int64(hi)), FromCharCode(int64(lo)), size, true
	}
	return s[:size], "", size, false
}

// DecodeCodeUnitInt decodes the next UTF-8/WTF-8 sequence in s into one (BMP or
// isolated surrogate) or two (supplementary plane surrogate pair) UTF-16 code
// unit integers, returning (u1, u2, byteLen, hasSecond) with zero allocations.
func DecodeCodeUnitInt(s string) (int64, int64, int, bool) {
	if len(s) >= 2 && s[0] >= 0xc2 && s[0] <= 0xdf && s[1]&0xc0 == 0x80 {
		return int64(s[0]&0x1f)<<6 | int64(s[1]&0x3f), 0, 2, false
	}
	return decodeCodeUnitIntSlow(s)
}

//go:noinline
func decodeCodeUnitIntSlow(s string) (int64, int64, int, bool) {
	if len(s) >= 3 && s[0] == 0xed && s[1] >= 0xa0 && s[1] <= 0xbf && s[2]&0xc0 == 0x80 {
		r := int64(s[0]&0x0f)<<12 | int64(s[1]&0x3f)<<6 | int64(s[2]&0x3f)
		return r, 0, 3, false
	}
	r, size := utf8.DecodeRuneInString(s)
	if r > 0xffff {
		u := r - 0x10000
		return int64(0xd800 + (u >> 10)), int64(0xdc00 + (u & 0x3ff)), size, true
	}
	return int64(r), 0, size, false
}

// HasIsolatedSurrogateWTF8 reports whether s contains a 3-byte WTF-8 encoded
// UTF-16 surrogate (0xD800..0xDFFF).
func HasIsolatedSurrogateWTF8(s string) bool {
	for i := 0; i+2 < len(s); i++ {
		if s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			return true
		}
	}
	return false
}

// JoinCodeUnitSurrogates combines any adjacent high+low WTF-8 surrogates into
// canonical 4-byte UTF-8, preserving exact Data.String.CodeUnits.fromCharArray semantics.
func JoinCodeUnitSurrogates(s string) string {
	var units []uint16
	for i := 0; i < len(s); {
		if s[i] < 0x80 {
			units = append(units, uint16(s[i]))
			i++
			continue
		}
		if i+2 < len(s) && s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			r := uint16(rune(s[i]&0x0f)<<12 | rune(s[i+1]&0x3f)<<6 | rune(s[i+2]&0x3f))
			units = append(units, r)
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r > 0xffff {
			u := r - 0x10000
			units = append(units, uint16(0xd800+(u>>10)), uint16(0xdc00+(u&0x3ff)))
		} else {
			units = append(units, uint16(r))
		}
		i += size
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(units); i++ {
		c := units[i]
		if c >= 0xd800 && c <= 0xdbff && i+1 < len(units) && units[i+1] >= 0xdc00 && units[i+1] <= 0xdfff {
			r := 0x10000 + ((rune(c) - 0xd800) << 10) + (rune(units[i+1]) - 0xdc00)
			b.WriteRune(r)
			i++
		} else {
			b.WriteString(FromCharCode(int64(c)))
		}
	}
	return b.String()
}

// StringSplitLength computes len(strings.Split(s, sep)) without allocating the
// intermediate []string slice.
func StringSplitLength(sep, s string) int64 {
	if len(sep) == 0 {
		return int64(utf8.RuneCountInString(s))
	}
	return int64(strings.Count(s, sep) + 1)
}

// StringTakeCPFast returns the first n code points of s without allocating a
// clone when the prefix is well-formed UTF-8 and does not pin a huge backing buffer.
func StringTakeCPFast(n int64, s string) (string, bool) {
	if n <= 0 || len(s) == 0 {
		return "", true
	}
	if n <= int64(len(s)) {
		k := int(n)
		ascii := true
		for i := 0; i < k; i++ {
			if s[i] >= 0x80 {
				ascii = false
				break
			}
		}
		if ascii {
			if len(s) > 256 && k*4 < len(s) {
				return strings.Clone(s[:k]), true
			}
			return s[:k], true
		}
	}
	offset := 0
	for rem := n; rem > 0 && offset < len(s); rem-- {
		if s[offset] < 0x80 {
			offset++
			continue
		}
		r, sz := utf8.DecodeRuneInString(s[offset:])
		if (r == utf8.RuneError && sz == 1) || (r >= 0xD800 && r <= 0xDFFF) {
			return "", false
		}
		offset += sz
	}
	if offset == len(s) {
		return s, true
	}
	if len(s) > 256 && offset*4 < len(s) {
		return strings.Clone(s[:offset]), true
	}
	return s[:offset], true
}

func StringCountPrefixAndDropCU(p func(string) bool, str string, base int64) struct {
	V0 int64
	V1 string
} {
	c := StringCountPrefixCU(p, str)
	return struct {
		V0 int64
		V1 string
	}{base + c, StringDropCU(c, str)}
}

func StringCountPrefixCU(p func(string) bool, str string) int64 {
	count := int64(0)
	for i := 0; i < len(str); {
		if str[i] < 0x80 {
			if !p(str[i : i+1]) {
				return count
			}
			count++
			i++
			continue
		}
		var r rune
		var size int
		if len(str)-i >= 3 && str[i] == 0xed && str[i+1] >= 0xa0 && str[i+1] <= 0xbf && str[i+2]&0xc0 == 0x80 {
			r, size = rune(str[i]&0x0f)<<12|rune(str[i+1]&0x3f)<<6|rune(str[i+2]&0x3f), 3
		} else {
			r, size = utf8.DecodeRuneInString(str[i:])
		}
		if r > 0xffff {
			u := r - 0x10000
			hi := uint16(0xD800 + (u >> 10))
			lo := uint16(0xDC00 + (u & 0x3FF))
			if !p(string([]byte{0xed, 0x80 | byte(hi>>6&0x3f), 0x80 | byte(hi&0x3f)})) {
				return count
			}
			count++
			if !p(string([]byte{0xed, 0x80 | byte(lo>>6&0x3f), 0x80 | byte(lo&0x3f)})) {
				return count
			}
		} else if !p(str[i : i+size]) {
			return count
		}
		count++
		i += size
	}
	return count
}
