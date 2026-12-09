//go:build !(arm64 || amd64) || !go1.27

package gopurs_runtime

import (
	"strings"
	"unicode/utf8"
)

func SumInt32(xs []int32) int32 {
	var s0, s1, s2, s3 int32
	i := 0
	for ; i <= len(xs)-4; i += 4 {
		c := xs[i : i+4]
		s0 += c[0]
		s1 += c[1]
		s2 += c[2]
		s3 += c[3]
	}
	sum := (s0 + s1) + (s2 + s3)
	for ; i < len(xs); i++ {
		sum += xs[i]
	}
	return sum
}

func IsNonIncreasingInt32(xs []int32) bool {
	for i := 1; i < len(xs); i++ {
		if xs[i] > xs[i-1] {
			return false
		}
	}
	return true
}

func IsNonDecreasingInt32(xs []int32) bool {
	for i := 1; i < len(xs); i++ {
		if xs[i] < xs[i-1] {
			return false
		}
	}
	return true
}

func IndexOfInt32(xs []int32, target int32) int {
	for i, x := range xs {
		if x == target {
			return i
		}
	}
	return -1
}

func ContainsInt32(xs []int32, target int32) bool {
	return IndexOfInt32(xs, target) >= 0
}

// FirstNonASCII returns the byte offset of the first byte >= 0x80 in s,
// or len(s) if every byte is ASCII.
func FirstNonASCII(s string) int {
	i := 0
	for ; i <= len(s)-8; i += 8 {
		if (s[i] | s[i+1] | s[i+2] | s[i+3] |
			s[i+4] | s[i+5] | s[i+6] | s[i+7]) >= 0x80 {
			for j := i; j < i+8; j++ {
				if s[j] >= 0x80 {
					return j
				}
			}
		}
	}
	for ; i < len(s); i++ {
		if s[i] >= 0x80 {
			return i
		}
	}
	return len(s)
}

func IsASCII(s string) bool {
	return FirstNonASCII(s) == len(s)
}

func SumLowerASCII(s string) (int64, bool) {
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

func SumUpperASCII(s string) (int64, bool) {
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

// IndexByteASCII locates the first occurrence of c in s and reports whether
// every byte strictly before that match is ASCII (< 0x80).
func IndexByteASCII(s string, c byte) (int, bool) {
	idx := strings.IndexByte(s, c)
	if idx < 0 {
		return -1, false
	}
	return idx, FirstNonASCII(s[:idx]) == idx
}

func CountUTF8CodePoints(s string) int64 {
	var count int64
	n := len(s)
	i := 0
	for i <= n-8 {
		if (s[i] | s[i+1] | s[i+2] | s[i+3] |
			s[i+4] | s[i+5] | s[i+6] | s[i+7]) < 0x80 {
			count += 8
			i += 8
			continue
		}
		b := s[i]
		count++
		if b < 0x80 {
			i++
		} else if b < 0xE0 {
			if b >= 0xC2 && s[i+1]&0xC0 == 0x80 {
				i += 2
			} else {
				i++
			}
		} else if b < 0xF0 {
			if b != 0xED && ((s[i+1]^0x80)|(s[i+2]^0x80)) < 0x40 && (b != 0xE0 || s[i+1] >= 0xA0) {
				i += 3
			} else {
				_, w := DecodeStringCodePoint(s[i:])
				i += w
			}
		} else if b <= 0xF4 && ((s[i+1]^0x80)|(s[i+2]^0x80)|(s[i+3]^0x80)) < 0x40 && (b != 0xF0 || s[i+1] >= 0x90) && (b != 0xF4 || s[i+1] <= 0x8F) {
			i += 4
		} else {
			i++
		}
	}
	for i < n {
		_, w := DecodeStringCodePoint(s[i:])
		count++
		i += w
	}
	return count
}

// AdvanceUTF8CodePoints returns the byte offset after n code points (clamped to
// [0, len(s)]) using exact UTF-8/WTF-8 semantics, and reports whether any
// malformed byte sequence was encountered inside that prefix.
func AdvanceUTF8CodePoints(s string, n int64) (int, bool) {
	if n <= 0 || len(s) == 0 {
		return 0, false
	}
	off := FirstNonASCII(s)
	if int64(off) >= n {
		return int(n), false
	}
	count := int64(off)
	malformed := false
	for count < n && off < len(s) {
		r, w := DecodeStringCodePoint(s[off:])
		if r == utf8.RuneError && w == 1 {
			malformed = true
		}
		off += w
		count++
	}
	return off, malformed
}

func AxpyFloat64(dst, src []float64, a float64) {
	n := len(dst)
	if len(src) < n {
		n = len(src)
	}
	for i := 0; i < n; i++ {
		dst[i] += a * src[i]
	}
}

func SumInt64Wrap32(xs []int64) int64 {
	var s0, s1, s2, s3 int64
	i := 0
	for ; i <= len(xs)-4; i += 4 {
		c := xs[i : i+4]
		s0 += c[0]
		s1 += c[1]
		s2 += c[2]
		s3 += c[3]
	}
	sum := (s0 + s1) + (s2 + s3)
	for ; i < len(xs); i++ {
		sum += xs[i]
	}
	return int64(int32(sum))
}

func AddConstInt64Wrap32InPlace(xs []int64, delta int64) {
	d := int32(delta)
	i := 0
	for ; i <= len(xs)-4; i += 4 {
		c := xs[i : i+4]
		c[0] = int64(int32(c[0]) + d)
		c[1] = int64(int32(c[1]) + d)
		c[2] = int64(int32(c[2]) + d)
		c[3] = int64(int32(c[3]) + d)
	}
	for ; i < len(xs); i++ {
		xs[i] = int64(int32(xs[i]) + d)
	}
}

func AddConstInt32InPlace(xs []int32, delta int32) {
	i := 0
	for ; i <= len(xs)-4; i += 4 {
		c := xs[i : i+4]
		c[0] += delta
		c[1] += delta
		c[2] += delta
		c[3] += delta
	}
	for ; i < len(xs); i++ {
		xs[i] += delta
	}
}

func WidenInt32ToInt64(dst []int64, src []int32) {
	n := len(dst)
	if len(src) < n {
		n = len(src)
	}
	i := 0
	for ; i <= n-4; i += 4 {
		s := src[i : i+4]
		d := dst[i : i+4]
		d[0] = int64(s[0])
		d[1] = int64(s[1])
		d[2] = int64(s[2])
		d[3] = int64(s[3])
	}
	for ; i < n; i++ {
		dst[i] = int64(src[i])
	}
}

func AllInt32(xs []int64) bool {
	for _, x := range xs {
		if uint64(x+(1<<31))>>32 != 0 {
			return false
		}
	}
	return true
}

func AllInt21(xs []int64) bool {
	for _, x := range xs {
		if uint64(x+(1<<21))>>22 != 0 {
			return false
		}
	}
	return true
}

func ArgMinDistSq2DFloat64(px, py float64, cx, cy []float64, bestC int64, bestD float64) int64 {
	n := len(cx)
	if len(cy) < n {
		n = len(cy)
	}
	for i := 0; i < n; i++ {
		dx := px - cx[i]
		dy := py - cy[i]
		d := dx*dx + dy*dy
		if d < bestD {
			bestD = d
			bestC = int64(i)
		}
	}
	return bestC
}

func FillInt64(dst []int64, val int64) {
	i := 0
	for ; i <= len(dst)-4; i += 4 {
		c := dst[i : i+4]
		c[0] = val
		c[1] = val
		c[2] = val
		c[3] = val
	}
	for ; i < len(dst); i++ {
		dst[i] = val
	}
}
