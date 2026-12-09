//go:build (arm64 || amd64) && go1.27

package gopurs_runtime

import (
	"unicode/utf8"
	"unsafe"
)

//go:noescape
func sumInt32Asm(ptr *int32, n int) int32

//go:noescape
func isNonIncreasingInt32Asm(ptr *int32, n int) bool

//go:noescape
func isNonDecreasingInt32Asm(ptr *int32, n int) bool

//go:noescape
func indexOfInt32Asm(ptr *int32, n int, target int32) int

//go:noescape
func countUTF8Asm(ptr *byte, n int) (count int64, consumed int)

//go:noescape
func indexByteASCIIAsm(ptr *byte, n int, c byte) (idx int, prefixASCII bool)

//go:noescape
func firstNonASCIIAsm(ptr *byte, n int) int

//go:noescape
func sumLowerASCIIAsm(ptr *byte, n int) (sum int64, ok bool)

//go:noescape
func sumUpperASCIIAsm(ptr *byte, n int) (sum int64, ok bool)

//go:noescape
func axpyFloat64Asm(dst *float64, src *float64, n int, a float64)

//go:noescape
func sumInt64Wrap32Asm(ptr *int64, n int) int64

//go:noescape
func addConstInt64Wrap32Asm(ptr *int64, n int, delta int64)

//go:noescape
func addConstInt32Asm(ptr *int32, n int, delta int32)

//go:noescape
func widenInt32ToInt64Asm(dst *int64, src *int32, n int)

//go:noescape
func allInt32Asm(ptr *int64, n int) bool

//go:noescape
func allInt21Asm(ptr *int64, n int) bool

//go:noescape
func argMinDistSq2DFloat64Asm(px, py float64, cx, cy *float64, n int, bestC int64, bestD float64) int64

//go:noescape
func fillInt64Asm(ptr *int64, n int, val int64)

func init() {
	widenInt32ToInt64Hook = WidenInt32ToInt64
	fillInt64Hook = FillInt64
}

func SumInt32(xs []int32) int32 {
	if len(xs) == 0 {
		return 0
	}
	return sumInt32Asm(unsafe.SliceData(xs), len(xs))
}

func IsNonIncreasingInt32(xs []int32) bool {
	return isNonIncreasingInt32Asm(unsafe.SliceData(xs), len(xs))
}

func IsNonDecreasingInt32(xs []int32) bool {
	return isNonDecreasingInt32Asm(unsafe.SliceData(xs), len(xs))
}

func IndexOfInt32(xs []int32, target int32) int {
	if len(xs) == 0 {
		return -1
	}
	if xs[0] == target {
		return 0
	}
	return indexOfInt32Asm(unsafe.SliceData(xs), len(xs), target)
}

func ContainsInt32(xs []int32, target int32) bool {
	return IndexOfInt32(xs, target) >= 0
}

// FirstNonASCII returns the byte offset of the first byte >= 0x80 in s,
// or len(s) if every byte is ASCII.
func FirstNonASCII(s string) int {
	if len(s) == 0 {
		return 0
	}
	return firstNonASCIIAsm(unsafe.StringData(s), len(s))
}

func IsASCII(s string) bool {
	return FirstNonASCII(s) == len(s)
}

func SumLowerASCII(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, true
	}
	return sumLowerASCIIAsm(unsafe.StringData(s), len(s))
}

func SumUpperASCII(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, true
	}
	return sumUpperASCIIAsm(unsafe.StringData(s), len(s))
}

// IndexByteASCII locates the first occurrence of c in s and reports whether
// every byte strictly before that match is ASCII (< 0x80).
func IndexByteASCII(s string, c byte) (int, bool) {
	if len(s) == 0 {
		return -1, false
	}
	return indexByteASCIIAsm(unsafe.StringData(s), len(s), c)
}

func CountUTF8CodePoints(s string) int64 {
	n := len(s)
	if n == 0 {
		return 0
	}
	count, i := countUTF8Asm(unsafe.StringData(s), n)
	if i > 0 {
		if s[i-1] >= 0xC0 {
			count--
			i -= 1
		} else if i >= 2 && s[i-2] >= 0xE0 {
			count--
			i -= 2
		} else if i >= 3 && s[i-3] >= 0xF0 {
			count--
			i -= 3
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
	total := len(s)
	if n <= 0 || total == 0 {
		return 0, false
	}
	off := firstNonASCIIAsm(unsafe.StringData(s), total)
	if int64(off) >= n {
		return int(n), false
	}
	count := int64(off)
	base := unsafe.Pointer(unsafe.StringData(s))
	// In any strict RFC 3629 UTF-8 span, k bytes contain at most k code points.
	// Passing min(remainingBytes, remainingCodePoints) to countUTF8Asm therefore
	// never overshoots n, scans each byte once at SIMD speed, and guarantees
	// malformed == false for everything it consumes.
	for {
		remCP := n - count
		remBytes := total - off
		if remCP < 16 || remBytes < 16 {
			break
		}
		budget := remBytes
		if int64(budget) > remCP {
			budget = int(remCP)
		}
		c, consumed := countUTF8Asm((*byte)(unsafe.Add(base, off)), budget)
		if consumed == 0 {
			break
		}
		end := off + consumed
		if s[end-1] >= 0xC0 {
			c--
			consumed -= 1
		} else if consumed >= 2 && s[end-2] >= 0xE0 {
			c--
			consumed -= 2
		} else if consumed >= 3 && s[end-3] >= 0xF0 {
			c--
			consumed -= 3
		}
		if consumed <= 0 {
			break
		}
		off += consumed
		count += c
	}
	malformed := false
	for count < n && off < total {
		r, w := DecodeStringCodePoint(s[off:])
		if r == utf8.RuneError && w == 1 {
			malformed = true
		}
		off += w
		count++
	}
	return off, malformed
}

// AxpyFloat64 computes dst[i] += a * src[i] for 0 <= i < min(len(dst), len(src)).
// Exact sequential semantics are preserved even if dst and src partially overlap.
func AxpyFloat64(dst, src []float64, a float64) {
	n := len(dst)
	if len(src) < n {
		n = len(src)
	}
	if n == 0 {
		return
	}
	dp := unsafe.SliceData(dst)
	sp := unsafe.SliceData(src)
	dAddr := uintptr(unsafe.Pointer(dp))
	sAddr := uintptr(unsafe.Pointer(sp))
	span := uintptr(n) * 8
	if dAddr != sAddr && dAddr < sAddr+span && sAddr < dAddr+span {
		for i := 0; i < n; i++ {
			dst[i] += a * src[i]
		}
		return
	}
	axpyFloat64Asm(dp, sp, n, a)
}

// SumInt64Wrap32 returns int64(int32(sum(xs))) using exact wrapping int32 addition.
func SumInt64Wrap32(xs []int64) int64 {
	if len(xs) == 0 {
		return 0
	}
	return sumInt64Wrap32Asm(unsafe.SliceData(xs), len(xs))
}

// AddConstInt64Wrap32InPlace sets xs[i] = int64(int32(xs[i] + delta)) in place.
func AddConstInt64Wrap32InPlace(xs []int64, delta int64) {
	if len(xs) == 0 {
		return
	}
	addConstInt64Wrap32Asm(unsafe.SliceData(xs), len(xs), delta)
}

// AddConstInt32InPlace sets xs[i] += delta in place (wrapping int32).
func AddConstInt32InPlace(xs []int32, delta int32) {
	if len(xs) == 0 {
		return
	}
	addConstInt32Asm(unsafe.SliceData(xs), len(xs), delta)
}

// WidenInt32ToInt64 widens src[0:n] into dst[0:n] where n = min(len(dst), len(src)).
func WidenInt32ToInt64(dst []int64, src []int32) {
	n := len(dst)
	if len(src) < n {
		n = len(src)
	}
	if n == 0 {
		return
	}
	widenInt32ToInt64Asm(unsafe.SliceData(dst), unsafe.SliceData(src), n)
}

// AllInt32 reports whether every element x of xs satisfies int64(int32(x)) == x.
func AllInt32(xs []int64) bool {
	if len(xs) == 0 {
		return true
	}
	return allInt32Asm(unsafe.SliceData(xs), len(xs))
}

// AllInt21 reports whether every element x of xs lies in [-2^21, 2^21 - 1],
// ensuring any int32 * x fits strictly within IEEE-754 float64's exact integer range.
func AllInt21(xs []int64) bool {
	if len(xs) == 0 {
		return true
	}
	return allInt21Asm(unsafe.SliceData(xs), len(xs))
}

// ArgMinDistSq2DFloat64 returns the index of the first point (cx[i], cy[i])
// minimizing (px-cx[i])^2 + (py-cy[i])^2 strictly below bestD, or bestC if none.
func ArgMinDistSq2DFloat64(px, py float64, cx, cy []float64, bestC int64, bestD float64) int64 {
	n := len(cx)
	if len(cy) < n {
		n = len(cy)
	}
	if n == 0 {
		return bestC
	}
	return argMinDistSq2DFloat64Asm(px, py, unsafe.SliceData(cx), unsafe.SliceData(cy), n, bestC, bestD)
}

// FillInt64 fills every element of dst with val using SIMD vector stores.
func FillInt64(dst []int64, val int64) {
	if len(dst) == 0 {
		return
	}
	fillInt64Asm(unsafe.SliceData(dst), len(dst), val)
}
