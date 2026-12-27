package gopurs_runtime

import (
	"bytes"
	"math"
	"strconv"
	"strings"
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
func (b *StringBuilder) writeSecondString(s string) {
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
	if len(s) == 0 {
		return 0, nil
	}
	if len(b.buf) != 0 {
		b.buf = append(b.buf, s...)
		return len(s), nil
	}
	if len(b.single) == 0 {
		b.single = s
		return len(s), nil
	}
	b.writeSecondString(s)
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
	b.buf = append(b.buf, xs[0]...)
	for i := 1; i < n; i++ {
		if len(sep) > 0 {
			b.buf = append(b.buf, sep...)
		}
		b.buf = append(b.buf, xs[i]...)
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
	b.buf = append(b.buf, StrValue(vals[0])...)
	for i := 1; i < n; i++ {
		if len(sep) > 0 {
			b.buf = append(b.buf, sep...)
		}
		b.buf = append(b.buf, StrValue(vals[i])...)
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
	return string(b.buf)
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
	return s
}
