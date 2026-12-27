package gopurs_runtime

import (
	"bytes"
	"encoding/binary"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
	"unsafe"
)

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

// StringBuilder accumulates linear strings in loops using a reusable []byte
// scratch buffer whose WriteString/Reset/String/Finish methods all inline cleanly.
// Reset keeps allocated capacity for subsequent fields; String returns a safe
// copy when the buffer may be reused; Finish transfers ownership with zero copy.
type StringBuilder struct {
	buf    []byte
	single string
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
	return len(b.buf) + len(b.single)
}

func (b *StringBuilder) Truncate(n int) {
	if len(b.single) != 0 {
		if n < len(b.single) {
			b.single = b.single[:n]
		}
		return
	}
	if n < len(b.buf) {
		b.buf = b.buf[:n]
	}
}

func (b *StringBuilder) Reset() {
	b.buf = b.buf[:0]
	b.single = ""
}

//go:noinline
func (b *StringBuilder) flushSingle(extra int) {
	s := b.single
	b.single = ""
	need := len(s) + extra
	if cap(b.buf) < need {
		b.buf = make([]byte, len(s), need)
		copy(b.buf, s)
	} else {
		b.buf = append(b.buf[:0], s...)
	}
}

//go:noinline
func (b *StringBuilder) writeStringSlow(s string) {
	if len(s) == 0 {
		return
	}
	if len(b.single) == 0 {
		b.single = s
		return
	}
	first := b.single
	b.single = ""
	need := len(first) + len(s)
	if cap(b.buf) < need {
		buf := make([]byte, need)
		copy(buf, first)
		copy(buf[len(first):], s)
		b.buf = buf
		return
	}
	b.buf = append(b.buf[:0], first...)
	b.buf = append(b.buf, s...)
}

func (b *StringBuilder) WriteString(s string) (int, error) {
	if len(b.buf) != 0 {
		b.buf = append(b.buf, s...)
	} else {
		b.writeStringSlow(s)
	}
	return len(s), nil
}

// WriteJoinWith appends strings joined by sep directly into b with a single
// capacity growth and zero intermediate joined string allocation.
func (b *StringBuilder) WriteJoinWith(sep string, xs []string) {
	n := len(xs)
	if n == 0 {
		return
	}
	if n == 1 {
		b.WriteString(xs[0])
		return
	}
	total := len(sep) * (n - 1)
	for i := 0; i < n; i++ {
		total += len(xs[i])
	}
	if total == 0 {
		return
	}
	if len(b.single) != 0 {
		b.flushSingle(total)
	} else if cap(b.buf)-len(b.buf) < total {
		need := len(b.buf) + total
		nextCap := cap(b.buf) * 2
		if nextCap < need {
			nextCap = need
		}
		nb := make([]byte, len(b.buf), nextCap)
		copy(nb, b.buf)
		b.buf = nb
	}
	b.WriteString(xs[0])
	for i := 1; i < n; i++ {
		if len(sep) > 0 {
			b.WriteString(sep)
		}
		b.WriteString(xs[i])
	}
}

// WriteJoinWithValue appends a boxed Array String joined by sep directly into b
// without allocating an intermediate []string or joined string.
func (b *StringBuilder) WriteJoinWithValue(sep string, v Value) {
	if v.Type == TypeStringArray {
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return
		}
		b.WriteJoinWith(sep, StringSlice(v))
		return
	}
	vals := ArrayValues(v)
	n := len(vals)
	if n == 0 {
		return
	}
	if n == 1 {
		b.WriteString(StrValue(vals[0]))
		return
	}
	total := len(sep) * (n - 1)
	for i := 0; i < n; i++ {
		total += len(StrValue(vals[i]))
	}
	if total == 0 {
		return
	}
	if len(b.single) != 0 {
		b.flushSingle(total)
	} else if cap(b.buf)-len(b.buf) < total {
		need := len(b.buf) + total
		nextCap := cap(b.buf) * 2
		if nextCap < need {
			nextCap = need
		}
		nb := make([]byte, len(b.buf), nextCap)
		copy(nb, b.buf)
		b.buf = nb
	}
	b.WriteString(StrValue(vals[0]))
	for i := 1; i < n; i++ {
		if len(sep) > 0 {
			b.WriteString(sep)
		}
		b.WriteString(StrValue(vals[i]))
	}
}

func (b *StringBuilder) WriteByte(c byte) error {
	if len(b.single) != 0 {
		b.flushSingle(1)
	}
	b.buf = append(b.buf, c)
	return nil
}

func (b *StringBuilder) WriteInt(n int64) {
	if len(b.single) != 0 {
		b.flushSingle(20)
	}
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

//go:noinline
func (b *StringBuilder) writeNumberRare(n, absN float64) {
	if n == 0 {
		b.buf = append(b.buf, '0', '.', '0')
		return
	}
	if absN >= 1e15 && absN < 1e21 {
		start := len(b.buf)
		b.buf = strconv.AppendFloat(b.buf, n, 'f', -1, 64)
		if bytes.IndexByte(b.buf[start:], '.') < 0 {
			b.buf = append(b.buf, '.', '0')
		}
		return
	}
	if math.IsNaN(n) {
		b.buf = append(b.buf, 'N', 'a', 'N')
		return
	}
	if math.IsInf(n, 1) {
		b.buf = append(b.buf, 'I', 'n', 'f', 'i', 'n', 'i', 't', 'y')
		return
	}
	if math.IsInf(n, -1) {
		b.buf = append(b.buf, '-', 'I', 'n', 'f', 'i', 'n', 'i', 't', 'y')
		return
	}
	var buf [32]byte
	out := strconv.AppendFloat(buf[:0], n, 'e', -1, 64)
	idx := bytes.IndexByte(out, 'e')
	b.buf = append(b.buf, out[:idx+2]...)
	exp := out[idx+2:]
	for len(exp) > 0 && exp[0] == '0' {
		exp = exp[1:]
	}
	b.buf = append(b.buf, exp...)
}

// WriteNumber formats n with exact Data.Show.showNumberImpl semantics directly
// into b.buf without allocating an intermediate Go string.
func (b *StringBuilder) WriteNumber(n float64) {
	if len(b.single) != 0 {
		b.flushSingle(32)
	}
	absN := math.Abs(n)
	if absN >= 1e-6 && absN < 1e15 {
		if math.Trunc(n) == n {
			b.buf = strconv.AppendInt(b.buf, int64(n), 10)
			b.buf = append(b.buf, '.', '0')
			return
		}
		b.buf = strconv.AppendFloat(b.buf, n, 'f', -1, 64)
		return
	}
	b.writeNumberRare(n, absN)
}

// WriteCodePointArray encodes a []int64 slice of Unicode code points directly
// into b.buf with a 4-wide ASCII fast path and zero intermediate string copy.
func (b *StringBuilder) WriteCodePointArray(cps []int64) {
	n := len(cps)
	if n == 0 {
		return
	}
	if len(b.single) != 0 {
		b.flushSingle(n)
	} else if cap(b.buf)-len(b.buf) < n {
		b.Grow(n)
	}
	base := len(b.buf)
	dst := b.buf[base : base+n]
	i := 0
	for ; i+4 <= n; i += 4 {
		c0, c1, c2, c3 := cps[i], cps[i+1], cps[i+2], cps[i+3]
		if uint64(c0|c1|c2|c3) >= 0x80 {
			b.buf = b.buf[:base+i]
			b.writeCodePointArrayInt64Slow(cps, i)
			return
		}
		d := dst[i : i+4 : i+4]
		d[0] = byte(c0)
		d[1] = byte(c1)
		d[2] = byte(c2)
		d[3] = byte(c3)
	}
	for ; i < n; i++ {
		c := cps[i]
		if uint64(c) >= 0x80 {
			b.buf = b.buf[:base+i]
			b.writeCodePointArrayInt64Slow(cps, i)
			return
		}
		dst[i] = byte(c)
	}
	b.buf = b.buf[:base+n]
}

//go:noinline
func (b *StringBuilder) writeCodePointArrayInt64Slow(cps []int64, start int) {
	for i := start; i < len(cps); i++ {
		b.buf = appendCodePointUTF8(b.buf, cps[i])
	}
}

// WriteCodePointArrayInt32 encodes a []int32 slice of Unicode code points
// directly into b.buf with a 4-wide ASCII fast path.
func (b *StringBuilder) WriteCodePointArrayInt32(cps []int32) {
	n := len(cps)
	if n == 0 {
		return
	}
	if len(b.single) != 0 {
		b.flushSingle(n)
	} else if cap(b.buf)-len(b.buf) < n {
		b.Grow(n)
	}
	base := len(b.buf)
	dst := b.buf[base : base+n]
	i := 0
	for ; i+4 <= n; i += 4 {
		c0, c1, c2, c3 := cps[i], cps[i+1], cps[i+2], cps[i+3]
		if uint32(c0|c1|c2|c3) >= 0x80 {
			b.buf = b.buf[:base+i]
			b.writeCodePointArrayInt32Slow(cps, i)
			return
		}
		d := dst[i : i+4 : i+4]
		d[0] = byte(c0)
		d[1] = byte(c1)
		d[2] = byte(c2)
		d[3] = byte(c3)
	}
	for ; i < n; i++ {
		c := cps[i]
		if uint32(c) >= 0x80 {
			b.buf = b.buf[:base+i]
			b.writeCodePointArrayInt32Slow(cps, i)
			return
		}
		dst[i] = byte(c)
	}
	b.buf = b.buf[:base+n]
}

//go:noinline
func (b *StringBuilder) writeCodePointArrayInt32Slow(cps []int32, start int) {
	for i := start; i < len(cps); i++ {
		b.buf = appendCodePointUTF8(b.buf, int64(cps[i]))
	}
}

// WriteCodePointArrayBytes encodes a []byte slice of Latin-1/ASCII code points
// directly into b.buf with an 8-byte SWAR ASCII fast path.
func (b *StringBuilder) WriteCodePointArrayBytes(cps []byte) {
	n := len(cps)
	if n == 0 {
		return
	}
	if len(b.single) != 0 {
		b.flushSingle(n)
	}
	i := 0
	for ; i+8 <= n; i += 8 {
		if binary.LittleEndian.Uint64(cps[i:i+8])&0x8080808080808080 != 0 {
			b.buf = append(b.buf, cps[:i]...)
			b.writeCodePointArrayBytesSlow(cps, i)
			return
		}
	}
	for ; i < n; i++ {
		if cps[i] >= 0x80 {
			b.buf = append(b.buf, cps[:i]...)
			b.writeCodePointArrayBytesSlow(cps, i)
			return
		}
	}
	b.buf = append(b.buf, cps...)
}

//go:noinline
func (b *StringBuilder) writeCodePointArrayBytesSlow(cps []byte, start int) {
	for i := start; i < len(cps); i++ {
		c := cps[i]
		if c < 0x80 {
			b.buf = append(b.buf, c)
		} else {
			b.buf = append(b.buf, 0xC0|(c>>6), 0x80|(c&0x3F))
		}
	}
}

// WriteCodePointArrayValues encodes a []Value slice of boxed CodePoints
// directly into b.buf with zero intermediate string copy.
func (b *StringBuilder) WriteCodePointArrayValues(vals []Value) {
	n := len(vals)
	if n == 0 {
		return
	}
	if len(b.single) != 0 {
		b.flushSingle(n)
	} else if cap(b.buf)-len(b.buf) < n {
		b.Grow(n)
	}
	base := len(b.buf)
	dst := b.buf[base : base+n]
	for i, elem := range vals {
		cp := elem.IntVal
		if uint64(cp) >= 0x80 {
			b.buf = b.buf[:base+i]
			for j := i; j < n; j++ {
				b.buf = appendCodePointUTF8(b.buf, vals[j].IntVal)
			}
			return
		}
		dst[i] = byte(cp)
	}
	b.buf = b.buf[:base+n]
}

// WriteCodePointArrayValue encodes a boxed Array CodePoint directly into b.buf.
func (b *StringBuilder) WriteCodePointArrayValue(v Value) {
	switch v.Type {
	case TypeByteArray:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return
		}
		b.WriteCodePointArrayBytes(ByteSlice(v))
	case TypeInt32Array:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return
		}
		b.WriteCodePointArrayInt32(Int32Slice(v))
	case TypeIntArray:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return
		}
		b.WriteCodePointArray(Int64Slice(v))
	default:
		b.WriteCodePointArrayValues(ArrayValues(v))
	}
}

// WriteCodePointSliceInt64 writes a bounded subslice of []int64 code points
// directly into b.buf without allocating an intermediate string or slice.
func (b *StringBuilder) WriteCodePointSliceInt64(cps []int64, start, end int64) {
	s, e := normalizeSliceBounds(len(cps), start, end)
	if s >= e {
		return
	}
	b.WriteCodePointArray(cps[s:e])
}

// WriteCodePointSliceInt32 writes a bounded subslice of []int32 code points
// directly into b.buf without allocating an intermediate string or slice.
func (b *StringBuilder) WriteCodePointSliceInt32(cps []int32, start, end int64) {
	s, e := normalizeSliceBounds(len(cps), start, end)
	if s >= e {
		return
	}
	b.WriteCodePointArrayInt32(cps[s:e])
}

// WriteCodePointSliceBytes writes a bounded subslice of []byte code points
// directly into b.buf without allocating an intermediate string or slice.
func (b *StringBuilder) WriteCodePointSliceBytes(cps []byte, start, end int64) {
	s, e := normalizeSliceBounds(len(cps), start, end)
	if s >= e {
		return
	}
	b.WriteCodePointArrayBytes(cps[s:e])
}

// WriteCodePointSliceValues writes a bounded subslice of []Value code points
// directly into b.buf without allocating an intermediate string or slice.
func (b *StringBuilder) WriteCodePointSliceValues(vals []Value, start, end int64) {
	s, e := normalizeSliceBounds(len(vals), start, end)
	if s >= e {
		return
	}
	b.WriteCodePointArrayValues(vals[s:e])
}

// WriteCodePointSliceValue writes a bounded subslice of a boxed Array CodePoint
// directly into b.buf without allocating an intermediate string or slice.
func (b *StringBuilder) WriteCodePointSliceValue(v Value, start, end int64) {
	switch v.Type {
	case TypeByteArray:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return
		}
		b.WriteCodePointSliceBytes(ByteSlice(v), start, end)
	case TypeInt32Array:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return
		}
		b.WriteCodePointSliceInt32(Int32Slice(v), start, end)
	case TypeIntArray:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return
		}
		b.WriteCodePointSliceInt64(Int64Slice(v), start, end)
	default:
		b.WriteCodePointSliceValues(ArrayValues(v), start, end)
	}
}

func (b *StringBuilder) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if len(b.single) != 0 {
		b.flushSingle(len(p))
	}
	b.buf = append(b.buf, p...)
	return len(p), nil
}

func (b *StringBuilder) Grow(n int) {
	if n < 0 {
		panic("gopurs_runtime.StringBuilder.Grow: negative count")
	}
	if len(b.single) != 0 {
		b.flushSingle(n)
		return
	}
	if cap(b.buf)-len(b.buf) < n {
		buf := make([]byte, len(b.buf), 2*cap(b.buf)+n)
		copy(buf, b.buf)
		b.buf = buf
	}
}

//go:noinline
func finishNormalizedString(s string) string {
	if HasIsolatedSurrogateWTF8(s) {
		return JoinCodeUnitSurrogates(s)
	}
	return s
}

func (b *StringBuilder) String() string {
	if len(b.single) != 0 {
		return b.single
	}
	if len(b.buf) == 0 {
		return ""
	}
	if len(b.buf) == 1 {
		return singleByteStrings[b.buf[0]]
	}
	s := string(b.buf)
	if len(s) >= 6 && strings.IndexByte(s, 0xed) >= 0 {
		return finishNormalizedString(s)
	}
	return s
}

func (b *StringBuilder) Finish() string {
	if len(b.single) != 0 {
		s := b.single
		b.single = ""
		return s
	}
	if len(b.buf) == 0 {
		return ""
	}
	s := unsafe.String(unsafe.SliceData(b.buf), len(b.buf))
	b.buf = nil
	if len(s) >= 6 && strings.IndexByte(s, 0xed) >= 0 {
		return finishNormalizedString(s)
	}
	return s
}

// CodePointBuilder accumulates Unicode code points directly into UTF-8/WTF-8
// bytes with a 128-byte non-escaping stack buffer for short ASCII strings and
// zero-copy ownership transfer on Finish() when spilled to heap.
type CodePointBuilder struct {
	heap []byte
	n    int64
	stk  [128]byte
}

func (b *CodePointBuilder) WriteCodePoint(cp int64) {
	if uint64(cp|b.n) < 128 {
		b.stk[b.n] = byte(cp)
		b.n++
	} else {
		b.writeCodePointSlow(cp)
	}
}

//go:noinline
func (b *CodePointBuilder) writeCodePointSlow(cp int64) {
	if b.heap == nil {
		b.heap = make([]byte, b.n, 256)
		copy(b.heap, b.stk[:b.n])
		b.n = 128
	}
	if uint64(cp) < 0x80 {
		b.heap = append(b.heap, byte(cp))
		return
	}
	if cp >= 0xD800 && cp <= 0xDFFF {
		b.heap = append(b.heap, 0xED, byte(0xA0|((cp>>6)&0x3F)), byte(0x80|(cp&0x3F)))
		return
	}
	if cp < 0 || cp > utf8.MaxRune {
		b.heap = utf8.AppendRune(b.heap, utf8.RuneError)
		return
	}
	b.heap = utf8.AppendRune(b.heap, rune(cp))
}

func (b *CodePointBuilder) IsEmpty() bool {
	return b.n == 0
}

func (b *CodePointBuilder) String() string {
	if b.heap != nil {
		if len(b.heap) == 0 {
			return ""
		}
		if len(b.heap) == 1 {
			return singleByteStrings[b.heap[0]]
		}
		return string(b.heap)
	}
	if b.n == 0 {
		return ""
	}
	if b.n == 1 {
		return singleByteStrings[b.stk[0]]
	}
	return string(b.stk[:b.n])
}

func (b *CodePointBuilder) Finish() string {
	if b.heap != nil {
		s := unsafe.String(unsafe.SliceData(b.heap), len(b.heap))
		b.heap = nil
		return s
	}
	if b.n == 0 {
		return ""
	}
	if b.n == 1 {
		return singleByteStrings[b.stk[0]]
	}
	return string(b.stk[:b.n])
}
