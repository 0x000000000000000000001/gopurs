package gopurs_runtime

import (
	"encoding/binary"
	"strings"
	"sync/atomic"
	"unicode"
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

const (
	cuIndexMinBytes = 64
	cuIndexMaxBytes = 1 << 24 // 16 MiB: keeps bounded 8-slot cache memory modest; (byteOff << 1) fits in uint32
	cuIndexShift    = 8       // checkpoint every 256 UTF-16 code units
	cuIndexStride   = 1 << cuIndexShift
)

type stringCUIndex struct {
	s           string // keeps backing buffer valid without requiring Go 1.24 weak.Pointer
	ptr         *byte  // cached unsafe.StringData(s) for O(1) identity check
	byteLen     int
	cuLen       int64
	firstNonAS  int
	checkpoints []uint32 // (byteOffset << 1) | splitSurrogateBit at every 256 code units
}

var (
	cuIndexCache  [8]atomic.Pointer[stringCUIndex]
	cuIndexCursor atomic.Uint32
)

func cuIndexSlot(ptr *byte, byteLen int) uintptr {
	p := uintptr(unsafe.Pointer(ptr))
	return ((p >> 6) ^ (p >> 13) ^ (p >> 20) ^ uintptr(byteLen)) & 7
}

func lookupCUIndex(s string) *stringCUIndex {
	n := len(s)
	if n < cuIndexMinBytes || n > cuIndexMaxBytes {
		return nil
	}
	ptr := unsafe.StringData(s)
	h := cuIndexSlot(ptr, n)
	if idx := cuIndexCache[h].Load(); idx != nil && idx.byteLen == n && idx.ptr == ptr {
		return idx
	}
	for k := uintptr(1); k < 8; k++ {
		if idx := cuIndexCache[(h+k)&7].Load(); idx != nil && idx.byteLen == n && idx.ptr == ptr {
			return idx
		}
	}
	return nil
}

func storeCUIndex(h uintptr, idx *stringCUIndex) {
	if cuIndexCache[h].Load() == nil {
		cuIndexCache[h].Store(idx)
		return
	}
	for k := uintptr(1); k < 8; k++ {
		slot := (h + k) & 7
		if cuIndexCache[slot].Load() == nil {
			cuIndexCache[slot].Store(idx)
			return
		}
	}
	cuIndexCache[cuIndexCursor.Add(1)&7].Store(idx)
}

func getOrBuildCUIndex(s string) *stringCUIndex {
	n := len(s)
	if n < cuIndexMinBytes || n > cuIndexMaxBytes {
		return nil
	}
	if idx := lookupCUIndex(s); idx != nil {
		return idx
	}
	ptr := unsafe.StringData(s)
	h := cuIndexSlot(ptr, n)
	ascii := stringASCIIUnitPrefix(s)
	if ascii == n {
		cacheASCIIString(s)
		idx := &stringCUIndex{
			s:          s,
			ptr:        ptr,
			byteLen:    n,
			cuLen:      int64(n),
			firstNonAS: n,
		}
		storeCUIndex(h, idx)
		return idx
	}
	nASCII := (ascii >> cuIndexShift) + 1
	cps := make([]uint32, nASCII, (n>>cuIndexShift)+2)
	for k := 0; k < nASCII; k++ {
		cps[k] = uint32((k << cuIndexShift) << 1)
	}
	nextCP := int64(nASCII) << cuIndexShift
	unit := int64(ascii)
	for i := ascii; i < n; {
		if unit == nextCP {
			cps = append(cps, uint32(i<<1))
			nextCP += cuIndexStride
		}
		if s[i] < 0x80 {
			run := stringASCIIUnitPrefix(s[i:])
			endUnit := unit + int64(run)
			for nextCP <= endUnit {
				off := i + int(nextCP-unit)
				if off < n {
					cps = append(cps, uint32(off<<1))
				}
				nextCP += cuIndexStride
			}
			i += run
			unit = endUnit
			continue
		}
		var r rune
		var size int
		if n-i >= 3 && s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			r, size = rune(s[i]&0x0f)<<12|rune(s[i+1]&0x3f)<<6|rune(s[i+2]&0x3f), 3
		} else {
			r, size = utf8.DecodeRuneInString(s[i:])
		}
		if r > 0xffff {
			if unit+1 == nextCP {
				cps = append(cps, uint32(i<<1)|1)
				nextCP += cuIndexStride
			}
			unit += 2
		} else {
			unit++
		}
		i += size
	}
	idx := &stringCUIndex{
		s:           s,
		ptr:         ptr,
		byteLen:     n,
		cuLen:       unit,
		firstNonAS:  ascii,
		checkpoints: cps,
	}
	storeCUIndex(h, idx)
	return idx
}

func (idx *stringCUIndex) unitBoundary(s string, index int64) (int, bool) {
	if index <= 0 {
		return 0, false
	}
	if index >= idx.cuLen {
		return len(s), false
	}
	if index <= int64(idx.firstNonAS) {
		return int(index), false
	}
	cp := idx.checkpoints[index>>cuIndexShift]
	i := int(cp >> 1)
	split := (cp & 1) != 0
	unit := index &^ (cuIndexStride - 1)
	if unit == index {
		return i, split
	}
	if split {
		_, size := utf8.DecodeRuneInString(s[i:])
		i += size
		unit++
	}
	for i < len(s) {
		if unit == index {
			return i, false
		}
		if s[i] < 0x80 {
			i++
			unit++
			continue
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

func stringUnitBoundaryCU(s string, index int64) (int, bool) {
	if index <= 0 {
		return 0, false
	}
	if idx := getOrBuildCUIndex(s); idx != nil {
		return idx.unitBoundary(s, index)
	}
	limit := int(index)
	if limit > len(s) {
		limit = len(s)
	}
	ascii := stringASCIIUnitPrefix(s[:limit])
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
		if stringInCachedASCII(s) {
			return s[:int(idx)]
		}
		n := int(idx)
		if n <= 64 {
			for i := 0; i < n; i++ {
				if s[i] >= 0x80 {
					return stringTakeCUSlow(idx, s)
				}
			}
			return s[:n]
		}
		if ci := lookupCUIndex(s); ci != nil && n <= ci.firstNonAS {
			return s[:n]
		}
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
		if stringInCachedASCII(s) {
			return s[int(idx):]
		}
		n := int(idx)
		if n <= 64 {
			for i := 0; i < n; i++ {
				if s[i] >= 0x80 {
					return stringDropCUSlow(idx, s)
				}
			}
			return s[n:]
		}
		if ci := lookupCUIndex(s); ci != nil && n <= ci.firstNonAS {
			return s[n:]
		}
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
		if end <= n {
			if stringInCachedASCII(s) {
				return s[start:end]
			}
			if ci := lookupCUIndex(s); ci != nil {
				if end <= int64(ci.firstNonAS) {
					return s[start:end]
				}
				return stringSliceCUIndexed(start, end, s, ci)
			}
			if end <= 64 && isASCIIPrefix(s, int(end)) {
				return s[start:end]
			}
		}
	}
	return stringSliceCUSlow(start, end, s)
}

func stringSliceCUIndexed(start, end int64, s string, ci *stringCUIndex) string {
	length := ci.cuLen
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
	begin, splitBegin := ci.unitBoundary(s, start)
	finish, splitEnd := ci.unitBoundary(s, end)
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

//go:noinline
func stringSliceCUSlow(start, end int64, s string) string {
	if ci := getOrBuildCUIndex(s); ci != nil {
		return stringSliceCUIndexed(start, end, s, ci)
	}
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
	} else if n >= 32 && n < 256 {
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
	if len(s) < 32 && isASCIIPrefix(s, n+1) {
		return s[n : n+1], true
	}
	return stringCharAtCUCacheMiss(n, s)
}

//go:noinline
func stringCharAtCUCacheMiss(n int, s string) (string, bool) {
	if len(s) >= cuIndexMinBytes && len(s) <= cuIndexMaxBytes {
		if idx := getOrBuildCUIndex(s); idx != nil {
			if n < idx.firstNonAS {
				return s[n : n+1], true
			}
			return stringCharAtCUIndexed(int64(n), s, idx)
		}
		// Pure ASCII string was just cached by getOrBuildCUIndex.
		return s[n : n+1], true
	}
	if len(s) >= 32 && len(s) < cuIndexMinBytes && isASCIIPrefix(s, len(s)) {
		cacheASCIIString(s)
		return s[n : n+1], true
	}
	if isASCIIPrefix(s, n+1) {
		return s[n : n+1], true
	}
	return stringCharAtCUSlow(int64(n), s)
}

func stringCharAtCUIndexed(idx int64, s string, ci *stringCUIndex) (string, bool) {
	offset, split := ci.unitBoundary(s, idx)
	if offset >= len(s) {
		return "", false
	}
	if !split && s[offset] < 0x80 {
		return s[offset : offset+1], true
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

// StringFromCharArray builds a string from a slice of single-code-unit strings
// with a single-pass ASCII byte buffer fast path (zero GC pointers) before
// falling back to general UTF-8 / WTF-8 surrogate joining.
func StringFromCharArray(a []string) string {
	n := len(a)
	if n == 0 {
		return ""
	}
	buf := make([]byte, n)
	for i, c := range a {
		if len(c) == 1 && c[0] < 0x80 {
			buf[i] = c[0]
			continue
		}
		return stringFromCharArraySlow(a, buf[:i], i)
	}
	return unsafe.String(unsafe.SliceData(buf), n)
}

//go:noinline
func stringFromCharArraySlow(a []string, asciiPrefix []byte, start int) string {
	totalBytes := len(asciiPrefix)
	hasSurrogate := false
	for i := start; i < len(a); i++ {
		c := a[i]
		totalBytes += len(c)
		if len(c) >= 3 && !hasSurrogate && HasIsolatedSurrogateWTF8(c) {
			hasSurrogate = true
		}
	}
	if !hasSurrogate {
		out := make([]byte, totalBytes)
		pos := copy(out, asciiPrefix)
		for i := start; i < len(a); i++ {
			pos += copy(out[pos:], a[i])
		}
		return unsafe.String(unsafe.SliceData(out), len(out))
	}
	units := make([]uint16, 0, totalBytes)
	for _, b := range asciiPrefix {
		units = append(units, uint16(b))
	}
	for i := start; i < len(a); i++ {
		c := a[i]
		for j := 0; j < len(c); {
			if c[j] < 0x80 {
				units = append(units, uint16(c[j]))
				j++
				continue
			}
			if j+2 < len(c) && c[j] == 0xed && c[j+1] >= 0xa0 && c[j+1] <= 0xbf && c[j+2]&0xc0 == 0x80 {
				r := uint16(rune(c[j]&0x0f)<<12 | rune(c[j+1]&0x3f)<<6 | rune(c[j+2]&0x3f))
				units = append(units, r)
				j += 3
				continue
			}
			r, size := utf8.DecodeRuneInString(c[j:])
			if r > 0xffff {
				u := r - 0x10000
				units = append(units, uint16(0xd800+(u>>10)), uint16(0xdc00+(u&0x3ff)))
			} else {
				units = append(units, uint16(r))
			}
			j += size
		}
	}
	var b strings.Builder
	b.Grow(totalBytes)
	for i := 0; i < len(units); i++ {
		u := units[i]
		if u >= 0xd800 && u <= 0xdbff && i+1 < len(units) && units[i+1] >= 0xdc00 && units[i+1] <= 0xdfff {
			r := 0x10000 + ((rune(u) - 0xd800) << 10) + (rune(units[i+1]) - 0xdc00)
			b.WriteRune(r)
			i++
		} else {
			b.WriteString(FromCharCode(int64(u)))
		}
	}
	return b.String()
}

// StringFromCharArrayValue converts a boxed Array Char Value directly to a
// string without allocating an intermediate []string slice.
func StringFromCharArrayValue(v Value) string {
	if v.Type == TypeStringArray {
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return ""
		}
		return StringFromCharArray(StringSlice(v))
	}
	vals := ArrayValues(v)
	n := len(vals)
	if n == 0 {
		return ""
	}
	buf := make([]byte, n)
	for i, elem := range vals {
		c := StrValue(elem)
		if len(c) == 1 && c[0] < 0x80 {
			buf[i] = c[0]
			continue
		}
		strs := make([]string, n-i)
		for j := i; j < n; j++ {
			strs[j-i] = StrValue(vals[j])
		}
		return stringFromCharArraySlow(strs, buf[:i], 0)
	}
	return unsafe.String(unsafe.SliceData(buf), n)
}

// StringToCodePointArray decodes a PureScript UTF-8 / WTF-8 string into an
// owned []int64 slice of Unicode code points, matching Data.String.CodePoints.toCodePointArray
// with a single-pass ASCII-first 8-byte SWAR fast path and single-allocation mixed UTF-8 fallback.
func StringToCodePointArray(s string) []int64 {
	n := len(s)
	if n == 0 {
		return []int64{}
	}
	out := make([]int64, n)
	bs := unsafe.Slice(unsafe.StringData(s), n)
	i := 0
	for i+8 <= n {
		u := binary.LittleEndian.Uint64(bs[i:])
		if u&0x8080808080808080 != 0 {
			return stringToCodePointArrayMixed(out, bs, i)
		}
		dst := out[i : i+8 : i+8]
		dst[0] = int64(u & 0xff)
		dst[1] = int64((u >> 8) & 0xff)
		dst[2] = int64((u >> 16) & 0xff)
		dst[3] = int64((u >> 24) & 0xff)
		dst[4] = int64((u >> 32) & 0xff)
		dst[5] = int64((u >> 40) & 0xff)
		dst[6] = int64((u >> 48) & 0xff)
		dst[7] = int64(u >> 56)
		i += 8
	}
	for ; i < n; i++ {
		b0 := bs[i]
		if b0 >= utf8.RuneSelf {
			return stringToCodePointArrayMixed(out, bs, i)
		}
		out[i] = int64(b0)
	}
	return out
}

//go:noinline
func stringToCodePointArrayMixed(out []int64, bs []byte, i int) []int64 {
	n := len(bs)
	w := i
	for i < n {
		for i+8 <= n && w+8 <= n {
			u := binary.LittleEndian.Uint64(bs[i:])
			if u&0x8080808080808080 != 0 {
				break
			}
			dst := out[w : w+8 : w+8]
			dst[0] = int64(u & 0xff)
			dst[1] = int64((u >> 8) & 0xff)
			dst[2] = int64((u >> 16) & 0xff)
			dst[3] = int64((u >> 24) & 0xff)
			dst[4] = int64((u >> 32) & 0xff)
			dst[5] = int64((u >> 40) & 0xff)
			dst[6] = int64((u >> 48) & 0xff)
			dst[7] = int64(u >> 56)
			i += 8
			w += 8
		}
		if i >= n {
			break
		}
		b0 := bs[i]
		if b0 < utf8.RuneSelf {
			out[w] = int64(b0)
			w++
			i++
			continue
		}
		cp, size := decodeCodePointAt(bs, i)
		out[w] = cp
		w++
		i += size
	}
	return out[:w]
}

//go:noinline
func decodeCodePointAt(bs []byte, i int) (int64, int) {
	n := len(bs)
	b0 := bs[i]
	if b0 < 0xC2 {
		return int64(utf8.RuneError), 1
	}
	if b0 < 0xE0 {
		if i+1 < n && bs[i+1]&0xC0 == 0x80 {
			return int64(rune(b0&0x1F)<<6 | rune(bs[i+1]&0x3F)), 2
		}
		return int64(utf8.RuneError), 1
	}
	if b0 < 0xF0 {
		if i+2 < n && bs[i+1]&0xC0 == 0x80 && bs[i+2]&0xC0 == 0x80 && (b0 != 0xE0 || bs[i+1] >= 0xA0) {
			r := rune(b0&0x0F)<<12 | rune(bs[i+1]&0x3F)<<6 | rune(bs[i+2]&0x3F)
			if b0 == 0xED && bs[i+1] >= 0xA0 && bs[i+1] <= 0xAF &&
				i+5 < n && bs[i+3] == 0xED && bs[i+4] >= 0xB0 && bs[i+4] <= 0xBF && bs[i+5]&0xC0 == 0x80 {
				low := rune(bs[i+3]&0x0F)<<12 | rune(bs[i+4]&0x3F)<<6 | rune(bs[i+5]&0x3F)
				return int64(0x10000 + (r-0xD800)*0x400 + low - 0xDC00), 6
			}
			return int64(r), 3
		}
		return int64(utf8.RuneError), 1
	}
	if b0 <= 0xF4 {
		if i+3 < n && bs[i+1]&0xC0 == 0x80 && bs[i+2]&0xC0 == 0x80 && bs[i+3]&0xC0 == 0x80 &&
			(b0 != 0xF0 || bs[i+1] >= 0x90) && (b0 != 0xF4 || bs[i+1] <= 0x8F) {
			r := rune(b0&0x07)<<18 | rune(bs[i+1]&0x3F)<<12 | rune(bs[i+2]&0x3F)<<6 | rune(bs[i+3]&0x3F)
			return int64(r), 4
		}
	}
	return int64(utf8.RuneError), 1
}

func appendCodePointUTF8(buf []byte, cp int64) []byte {
	if uint64(cp) < 0x80 {
		return append(buf, byte(cp))
	}
	if cp >= 0xD800 && cp <= 0xDFFF {
		return append(buf, 0xED, byte(0xA0|((cp>>6)&0x3F)), byte(0x80|(cp&0x3F)))
	}
	if cp < 0 || cp > utf8.MaxRune {
		return utf8.AppendRune(buf, utf8.RuneError)
	}
	return utf8.AppendRune(buf, rune(cp))
}

// StringFromCodePointArray encodes a []int64 slice of Unicode code points into
// a UTF-8 / WTF-8 string with a single-allocation 4-wide ASCII fast path.
func StringFromCodePointArray(cps []int64) string {
	n := len(cps)
	if n == 0 {
		return ""
	}
	buf := make([]byte, n)
	i := 0
	for ; i+4 <= n; i += 4 {
		c0, c1, c2, c3 := cps[i], cps[i+1], cps[i+2], cps[i+3]
		if uint64(c0|c1|c2|c3) >= 0x80 {
			return stringFromCodePointArrayInt64Slow(cps, buf[:i], i)
		}
		dst := buf[i : i+4 : i+4]
		dst[0] = byte(c0)
		dst[1] = byte(c1)
		dst[2] = byte(c2)
		dst[3] = byte(c3)
	}
	for ; i < n; i++ {
		c := cps[i]
		if uint64(c) >= 0x80 {
			return stringFromCodePointArrayInt64Slow(cps, buf[:i], i)
		}
		buf[i] = byte(c)
	}
	return unsafe.String(unsafe.SliceData(buf), n)
}

//go:noinline
func stringFromCodePointArrayInt64Slow(cps []int64, asciiPrefix []byte, start int) string {
	out := make([]byte, len(asciiPrefix), len(cps)+16)
	copy(out, asciiPrefix)
	for i := start; i < len(cps); i++ {
		out = appendCodePointUTF8(out, cps[i])
	}
	return unsafe.String(unsafe.SliceData(out), len(out))
}

func stringFromCodePointArrayInt32(cps []int32) string {
	n := len(cps)
	if n == 0 {
		return ""
	}
	buf := make([]byte, n)
	i := 0
	for ; i+4 <= n; i += 4 {
		c0, c1, c2, c3 := cps[i], cps[i+1], cps[i+2], cps[i+3]
		if uint32(c0|c1|c2|c3) >= 0x80 {
			return stringFromCodePointArrayInt32Slow(cps, buf[:i], i)
		}
		dst := buf[i : i+4 : i+4]
		dst[0] = byte(c0)
		dst[1] = byte(c1)
		dst[2] = byte(c2)
		dst[3] = byte(c3)
	}
	for ; i < n; i++ {
		c := cps[i]
		if uint32(c) >= 0x80 {
			return stringFromCodePointArrayInt32Slow(cps, buf[:i], i)
		}
		buf[i] = byte(c)
	}
	return unsafe.String(unsafe.SliceData(buf), n)
}

//go:noinline
func stringFromCodePointArrayInt32Slow(cps []int32, asciiPrefix []byte, start int) string {
	out := make([]byte, len(asciiPrefix), len(cps)+16)
	copy(out, asciiPrefix)
	for i := start; i < len(cps); i++ {
		out = appendCodePointUTF8(out, int64(cps[i]))
	}
	return unsafe.String(unsafe.SliceData(out), len(out))
}

func stringFromCodePointArrayBytes(cps []byte) string {
	n := len(cps)
	if n == 0 {
		return ""
	}
	// Check ASCII in 8-byte SWAR chunks: when all code points < 0x80,
	// string(cps) is a single allocation + memcpy!
	i := 0
	for ; i+8 <= n; i += 8 {
		if binary.LittleEndian.Uint64(cps[i:i+8])&0x8080808080808080 != 0 {
			return stringFromCodePointArrayBytesSlow(cps, i)
		}
	}
	for ; i < n; i++ {
		if cps[i] >= 0x80 {
			return stringFromCodePointArrayBytesSlow(cps, i)
		}
	}
	return string(cps)
}

//go:noinline
func stringFromCodePointArrayBytesSlow(cps []byte, start int) string {
	out := make([]byte, start, len(cps)+16)
	copy(out, cps[:start])
	for i := start; i < len(cps); i++ {
		b := cps[i]
		if b < 0x80 {
			out = append(out, b)
		} else {
			out = append(out, 0xC0|(b>>6), 0x80|(b&0x3F))
		}
	}
	return unsafe.String(unsafe.SliceData(out), len(out))
}

// StringFromCodePointArrayInt32 encodes a []int32 slice of Unicode code points.
func StringFromCodePointArrayInt32(cps []int32) string {
	return stringFromCodePointArrayInt32(cps)
}

// StringFromCodePointArrayBytes encodes a []byte slice of Unicode code points.
func StringFromCodePointArrayBytes(cps []byte) string {
	return stringFromCodePointArrayBytes(cps)
}

// StringFromCodePointArrayValues encodes a []Value slice of boxed CodePoints.
func StringFromCodePointArrayValues(vals []Value) string {
	n := len(vals)
	if n == 0 {
		return ""
	}
	buf := make([]byte, n)
	for i, elem := range vals {
		cp := elem.IntVal
		if uint64(cp) < 0x80 {
			buf[i] = byte(cp)
			continue
		}
		out := make([]byte, i, n+16)
		copy(out, buf[:i])
		for j := i; j < n; j++ {
			out = appendCodePointUTF8(out, vals[j].IntVal)
		}
		return unsafe.String(unsafe.SliceData(out), len(out))
	}
	return unsafe.String(unsafe.SliceData(buf), n)
}

// StringFromCodePointArrayValue encodes a boxed Array CodePoint directly to a
// Go string without widening TypeByteArray/TypeInt32Array to []int64 or
// allocating []int64 from boxed TypeArray.
func StringFromCodePointArrayValue(v Value) string {
	switch v.Type {
	case TypeByteArray:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return ""
		}
		return stringFromCodePointArrayBytes(ByteSlice(v))
	case TypeInt32Array:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return ""
		}
		return stringFromCodePointArrayInt32(Int32Slice(v))
	case TypeIntArray:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return ""
		}
		return StringFromCodePointArray(Int64Slice(v))
	}
	return StringFromCodePointArrayValues(ArrayValues(v))
}

func normalizeSliceBounds(n int, start, end int64) (int, int) {
	if n <= 0 {
		return 0, 0
	}
	n64 := int64(n)
	s := start
	if s < 0 {
		if s < -n64 {
			s = 0
		} else {
			s += n64
		}
	} else if s > n64 {
		s = n64
	}
	e := end
	if e < 0 {
		if e < -n64 {
			e = 0
		} else {
			e += n64
		}
	} else if e > n64 {
		e = n64
	}
	if s >= e {
		return 0, 0
	}
	return int(s), int(e)
}

// StringFromCodePointArraySliceInt64 fuses fromCodePointArray (Array.slice start end cps)
// without allocating an intermediate []int64 slice copy.
func StringFromCodePointArraySliceInt64(cps []int64, start, end int64) string {
	s, e := normalizeSliceBounds(len(cps), start, end)
	if s >= e {
		return ""
	}
	return StringFromCodePointArray(cps[s:e])
}

// StringFromCodePointArraySliceInt32 fuses fromCodePointArray (Array.slice start end cps)
// on compact []int32 slices with zero intermediate slice allocation.
func StringFromCodePointArraySliceInt32(cps []int32, start, end int64) string {
	s, e := normalizeSliceBounds(len(cps), start, end)
	if s >= e {
		return ""
	}
	return stringFromCodePointArrayInt32(cps[s:e])
}

// StringFromCodePointArraySliceBytes fuses fromCodePointArray (Array.slice start end cps)
// on compact []byte slices: pure ASCII slices compile to a single string(cps[s:e]) copy.
func StringFromCodePointArraySliceBytes(cps []byte, start, end int64) string {
	s, e := normalizeSliceBounds(len(cps), start, end)
	if s >= e {
		return ""
	}
	return stringFromCodePointArrayBytes(cps[s:e])
}

// StringFromCodePointArraySliceValues fuses fromCodePointArray (Array.slice start end vals)
// on boxed []Value slices with zero intermediate slice allocation.
func StringFromCodePointArraySliceValues(vals []Value, start, end int64) string {
	s, e := normalizeSliceBounds(len(vals), start, end)
	if s >= e {
		return ""
	}
	return StringFromCodePointArrayValues(vals[s:e])
}

// StringFromCodePointArraySliceValue fuses fromCodePointArray (Array.slice start end v)
// across TypeByteArray, TypeInt32Array, TypeIntArray, and boxed TypeArray with
// zero intermediate array allocation.
func StringFromCodePointArraySliceValue(v Value, start, end int64) string {
	switch v.Type {
	case TypeByteArray:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return ""
		}
		return StringFromCodePointArraySliceBytes(ByteSlice(v), start, end)
	case TypeInt32Array:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return ""
		}
		return StringFromCodePointArraySliceInt32(Int32Slice(v), start, end)
	case TypeIntArray:
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return ""
		}
		return StringFromCodePointArraySliceInt64(Int64Slice(v), start, end)
	}
	return StringFromCodePointArraySliceValues(ArrayValues(v), start, end)
}

// StringJoinWith joins a native []string with sep without computing UTF-16
// code-unit metadata or boxing a Value, preserving WTF-8 surrogate boundary
// normalization when isolated surrogates appear.
func StringJoinWith(sep string, xs []string) string {
	res := strings.Join(xs, sep)
	if len(res) >= 6 && strings.IndexByte(res, 0xed) >= 0 && HasIsolatedSurrogateWTF8(res) {
		return JoinCodeUnitSurrogates(res)
	}
	return res
}

// StringJoinWithValue joins a boxed Array String with sep into a single byte
// buffer without allocating an intermediate []string slice or scanning UTF-16
// code-unit lengths.
func StringJoinWithValue(sep string, v Value) string {
	if v.Type == TypeStringArray {
		if v.IntVal <= 0 || v.UnsafePtr == nil {
			return ""
		}
		return StringJoinWith(sep, StringSlice(v))
	}
	vals := ArrayValues(v)
	n := len(vals)
	if n == 0 {
		return ""
	}
	if n == 1 {
		return StrValue(vals[0])
	}
	total := len(sep) * (n - 1)
	for i := 0; i < n; i++ {
		total += len(StrValue(vals[i]))
	}
	if total == 0 {
		return ""
	}
	buf := make([]byte, total)
	pos := copy(buf, StrValue(vals[0]))
	for i := 1; i < n; i++ {
		pos += copy(buf[pos:], sep)
		pos += copy(buf[pos:], StrValue(vals[i]))
	}
	res := unsafe.String(unsafe.SliceData(buf), total)
	if total >= 6 && strings.IndexByte(res, 0xed) >= 0 && HasIsolatedSurrogateWTF8(res) {
		return JoinCodeUnitSurrogates(res)
	}
	return res
}

// StringHasPrefixCU reports whether Data.String.CodeUnits.take (length pfx) s == pfx
// in O(len(pfx)) without scanning s for UTF-16 length or allocating.
// Falls back to exact code-unit slicing only when pfx ends with a lone WTF-8
// high surrogate or when the match lands on a UTF-8 continuation byte.
func StringHasPrefixCU(s, pfx string) bool {
	np := len(pfx)
	if np == 0 {
		return true
	}
	if np >= 3 && pfx[np-3] == 0xed && pfx[np-2] >= 0xa0 && pfx[np-2] <= 0xaf && (pfx[np-1]&0xc0) == 0x80 {
		return StringTakeCU(StringLengthCU(pfx), s) == pfx
	}
	if len(s) < np || s[:np] != pfx {
		return false
	}
	if len(s) == np || (s[np]&0xc0) != 0x80 {
		return true
	}
	return StringTakeCU(StringLengthCU(pfx), s) == pfx
}

// StringHasSuffixCU reports whether Data.String.CodeUnits.drop (length s - length sfx) s == sfx
// in O(len(sfx)) without scanning s for UTF-16 length or allocating.
// Falls back to exact code-unit slicing only when sfx starts with a lone WTF-8
// low surrogate or a bare UTF-8 continuation byte.
func StringHasSuffixCU(s, sfx string) bool {
	ns := len(sfx)
	if ns == 0 {
		return true
	}
	if ns >= 3 && sfx[0] == 0xed && sfx[1] >= 0xb0 && sfx[1] <= 0xbf && (sfx[2]&0xc0) == 0x80 {
		return StringDropCU(StringLengthCU(s)-StringLengthCU(sfx), s) == sfx
	}
	if len(s) < ns {
		return false
	}
	off := len(s) - ns
	if s[off:] != sfx {
		return false
	}
	if off == 0 || (s[off]&0xc0) != 0x80 {
		return true
	}
	return StringDropCU(StringLengthCU(s)-StringLengthCU(sfx), s) == sfx
}

// ASCIIAt returns the 1-byte string slice at index i of a known-ASCII string s,
// evaluating i exactly once when used in scalarized ToCharArray fast paths.
func ASCIIAt(s string, i int64) string {
	return s[i : i+1]
}

// StringContainsCU reports whether s contains pat under UTF-16 code-unit
// semantics. Pure ASCII patterns (and non-surrogate UTF-8 strings) use
// strings.Contains directly in O(N) with zero allocation.
func StringContainsCU(pat, s string) bool {
	if len(pat) == 0 {
		return true
	}
	if isASCIIPrefix(pat, len(pat)) {
		return strings.Contains(s, pat)
	}
	return stringContainsCUSlow(pat, s)
}

//go:noinline
func stringContainsCUSlow(pat, s string) bool {
	if !HasIsolatedSurrogateWTF8(pat) && !HasIsolatedSurrogateWTF8(s) {
		return strings.Contains(s, pat)
	}
	toUnits := func(str string) []uint16 {
		units := make([]uint16, 0, len(str))
		for i := 0; i < len(str); {
			if str[i] < 0x80 {
				units = append(units, uint16(str[i]))
				i++
				continue
			}
			if i+2 < len(str) && str[i] == 0xed && str[i+1] >= 0xa0 && str[i+1] <= 0xbf && str[i+2]&0xc0 == 0x80 {
				units = append(units, uint16(rune(str[i]&0x0f)<<12|rune(str[i+1]&0x3f)<<6|rune(str[i+2]&0x3f)))
				i += 3
				continue
			}
			r, size := utf8.DecodeRuneInString(str[i:])
			if r > 0xffff {
				u := r - 0x10000
				units = append(units, uint16(0xd800+(u>>10)), uint16(0xdc00+(u&0x3ff)))
			} else {
				units = append(units, uint16(r))
			}
			i += size
		}
		return units
	}
	pu := toUnits(pat)
	su := toUnits(s)
	if len(pu) > len(su) {
		return false
	}
	limit := len(su) - len(pu)
	for i := 0; i <= limit; i++ {
		match := true
		for j := 0; j < len(pu); j++ {
			if su[i+j] != pu[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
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

// StringSplitLength computes len(Data.String.Common.split sep s) without
// allocating the intermediate []string slice. Empty separator splits by UTF-16
// code units, matching ECMAScript String.prototype.split("").
func StringSplitLength(sep, s string) int64 {
	if len(sep) == 0 {
		return int64(CountStringCodeUnits(s))
	}
	return int64(strings.Count(s, sep) + 1)
}

// specialUpperMap contains all 102 unconditional Unicode SpecialCasing.txt
// 1-to-many uppercase mappings so StringToUpperUnicode matches ECMAScript
// String.prototype.toUpperCase() (e.g. "ß" -> "SS", ligatures "ﬁ" -> "FI").
var specialUpperMap = map[rune]string{
	0x00DF: "\u0053\u0053",
	0x0149: "\u02bc\u004e",
	0x01F0: "\u004a\u030c",
	0x0390: "\u0399\u0308\u0301",
	0x03B0: "\u03a5\u0308\u0301",
	0x0587: "\u0535\u0552",
	0x1E96: "\u0048\u0331",
	0x1E97: "\u0054\u0308",
	0x1E98: "\u0057\u030a",
	0x1E99: "\u0059\u030a",
	0x1E9A: "\u0041\u02be",
	0x1F50: "\u03a5\u0313",
	0x1F52: "\u03a5\u0313\u0300",
	0x1F54: "\u03a5\u0313\u0301",
	0x1F56: "\u03a5\u0313\u0342",
	0x1F80: "\u1f08\u0399",
	0x1F81: "\u1f09\u0399",
	0x1F82: "\u1f0a\u0399",
	0x1F83: "\u1f0b\u0399",
	0x1F84: "\u1f0c\u0399",
	0x1F85: "\u1f0d\u0399",
	0x1F86: "\u1f0e\u0399",
	0x1F87: "\u1f0f\u0399",
	0x1F88: "\u1f08\u0399",
	0x1F89: "\u1f09\u0399",
	0x1F8A: "\u1f0a\u0399",
	0x1F8B: "\u1f0b\u0399",
	0x1F8C: "\u1f0c\u0399",
	0x1F8D: "\u1f0d\u0399",
	0x1F8E: "\u1f0e\u0399",
	0x1F8F: "\u1f0f\u0399",
	0x1F90: "\u1f28\u0399",
	0x1F91: "\u1f29\u0399",
	0x1F92: "\u1f2a\u0399",
	0x1F93: "\u1f2b\u0399",
	0x1F94: "\u1f2c\u0399",
	0x1F95: "\u1f2d\u0399",
	0x1F96: "\u1f2e\u0399",
	0x1F97: "\u1f2f\u0399",
	0x1F98: "\u1f28\u0399",
	0x1F99: "\u1f29\u0399",
	0x1F9A: "\u1f2a\u0399",
	0x1F9B: "\u1f2b\u0399",
	0x1F9C: "\u1f2c\u0399",
	0x1F9D: "\u1f2d\u0399",
	0x1F9E: "\u1f2e\u0399",
	0x1F9F: "\u1f2f\u0399",
	0x1FA0: "\u1f68\u0399",
	0x1FA1: "\u1f69\u0399",
	0x1FA2: "\u1f6a\u0399",
	0x1FA3: "\u1f6b\u0399",
	0x1FA4: "\u1f6c\u0399",
	0x1FA5: "\u1f6d\u0399",
	0x1FA6: "\u1f6e\u0399",
	0x1FA7: "\u1f6f\u0399",
	0x1FA8: "\u1f68\u0399",
	0x1FA9: "\u1f69\u0399",
	0x1FAA: "\u1f6a\u0399",
	0x1FAB: "\u1f6b\u0399",
	0x1FAC: "\u1f6c\u0399",
	0x1FAD: "\u1f6d\u0399",
	0x1FAE: "\u1f6e\u0399",
	0x1FAF: "\u1f6f\u0399",
	0x1FB2: "\u1fba\u0399",
	0x1FB3: "\u0391\u0399",
	0x1FB4: "\u0386\u0399",
	0x1FB6: "\u0391\u0342",
	0x1FB7: "\u0391\u0342\u0399",
	0x1FBC: "\u0391\u0399",
	0x1FC2: "\u1fca\u0399",
	0x1FC3: "\u0397\u0399",
	0x1FC4: "\u0389\u0399",
	0x1FC6: "\u0397\u0342",
	0x1FC7: "\u0397\u0342\u0399",
	0x1FCC: "\u0397\u0399",
	0x1FD2: "\u0399\u0308\u0300",
	0x1FD3: "\u0399\u0308\u0301",
	0x1FD6: "\u0399\u0342",
	0x1FD7: "\u0399\u0308\u0342",
	0x1FE2: "\u03a5\u0308\u0300",
	0x1FE3: "\u03a5\u0308\u0301",
	0x1FE4: "\u03a1\u0313",
	0x1FE6: "\u03a5\u0342",
	0x1FE7: "\u03a5\u0308\u0342",
	0x1FF2: "\u1ffa\u0399",
	0x1FF3: "\u03a9\u0399",
	0x1FF4: "\u038f\u0399",
	0x1FF6: "\u03a9\u0342",
	0x1FF7: "\u03a9\u0342\u0399",
	0x1FFC: "\u03a9\u0399",
	0xFB00: "\u0046\u0046",
	0xFB01: "\u0046\u0049",
	0xFB02: "\u0046\u004c",
	0xFB03: "\u0046\u0046\u0049",
	0xFB04: "\u0046\u0046\u004c",
	0xFB05: "\u0053\u0054",
	0xFB06: "\u0053\u0054",
	0xFB13: "\u0544\u0546",
	0xFB14: "\u0544\u0535",
	0xFB15: "\u0544\u053b",
	0xFB16: "\u054e\u0546",
	0xFB17: "\u0544\u053d",
}

// StringToUpperUnicode performs full Unicode uppercasing matching ECMAScript
// String.prototype.toUpperCase(), preserving WTF-8 lone surrogate bytes.
func StringToUpperUnicode(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		c := s[i]
		if c < 0x80 {
			if c >= 'a' && c <= 'z' {
				b.WriteByte(c - ('a' - 'A'))
			} else {
				b.WriteByte(c)
			}
			i++
			continue
		}
		if i+2 < len(s) && s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			b.WriteString(s[i : i+3])
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if mapped, ok := specialUpperMap[r]; ok {
			b.WriteString(mapped)
		} else {
			b.WriteRune(unicode.ToUpper(r))
		}
		i += size
	}
	return b.String()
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
