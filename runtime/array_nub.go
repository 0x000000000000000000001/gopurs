package gopurs_runtime

import (
	"math"
	"unsafe"
)

// ---- Homogeneous typed ConcatArrays ----

func ConcatArrays(xss []Value) Value {
	if len(xss) == 0 {
		return Array(nil)
	}
	total := 0
	allByte := true
	allInt32 := true
	allInt := true
	allStr := true
	allFloat := true
	for _, v := range xss {
		switch v.Type {
		case TypeByteArray:
			if v.UnsafePtr != nil {
				n := len(ByteSlice(v))
				if n > 0 {
					total += n
					allStr = false
					allFloat = false
				}
			}
		case TypeInt32Array:
			if v.UnsafePtr != nil {
				n := len(Int32Slice(v))
				if n > 0 {
					total += n
					allByte = false
					allStr = false
					allFloat = false
				}
			}
		case TypeIntArray:
			if v.UnsafePtr != nil {
				n := len(Int64Slice(v))
				if n > 0 {
					total += n
					allByte = false
					allInt32 = false
					allStr = false
					allFloat = false
				}
			}
		case TypeStringArray:
			if v.UnsafePtr != nil {
				n := len(StringSlice(v))
				if n > 0 {
					total += n
					allByte = false
					allInt32 = false
					allInt = false
					allFloat = false
				}
			}
		case TypeFloatArray:
			if v.UnsafePtr != nil {
				n := len(Float64Slice(v))
				if n > 0 {
					total += n
					allByte = false
					allInt32 = false
					allInt = false
					allStr = false
				}
			}
		case TypeArray:
			if v.UnsafePtr != nil {
				n := len(ValueSlice(v))
				if n > 0 {
					total += n
					allByte = false
					allInt32 = false
					allInt = false
					allStr = false
					allFloat = false
				}
			}
		case TypeTypedArray:
			if v.UnsafePtr != nil {
				n := int(v.IntVal)
				if n > 0 {
					total += n
					allByte = false
					allInt32 = false
					allInt = false
					allStr = false
					allFloat = false
				}
			}
		default:
			vs := ArrayValues(v)
			if len(vs) > 0 {
				total += len(vs)
				allByte = false
				allInt32 = false
				allInt = false
				allStr = false
				allFloat = false
			}
		}
	}
	if total == 0 {
		return Array(nil)
	}
	if allByte {
		out := make([]byte, total)
		off := 0
		for _, v := range xss {
			if v.Type == TypeByteArray && v.UnsafePtr != nil {
				off += copy(out[off:], ByteSlice(v))
			}
		}
		return ByteArray(out)
	}
	if allInt32 {
		out := make([]int32, total)
		off := 0
		for _, v := range xss {
			if v.UnsafePtr == nil {
				continue
			}
			if v.Type == TypeInt32Array {
				off += copy(out[off:], Int32Slice(v))
			} else if v.Type == TypeByteArray {
				for _, x := range ByteSlice(v) {
					out[off] = int32(x)
					off++
				}
			}
		}
		return Int32Array(out)
	}
	if allInt {
		out := make([]int64, total)
		off := 0
		for _, v := range xss {
			if v.UnsafePtr == nil {
				continue
			}
			if v.Type == TypeIntArray {
				off += copy(out[off:], Int64Slice(v))
			} else if v.Type == TypeInt32Array {
				for _, x := range Int32Slice(v) {
					out[off] = int64(x)
					off++
				}
			} else if v.Type == TypeByteArray {
				for _, x := range ByteSlice(v) {
					out[off] = int64(x)
					off++
				}
			}
		}
		return IntArrayRaw(out)
	}
	if allStr {
		out := make([]string, total)
		off := 0
		for _, v := range xss {
			if v.Type == TypeStringArray && v.UnsafePtr != nil {
				off += copy(out[off:], StringSlice(v))
			}
		}
		return StringArray(out)
	}
	if allFloat {
		out := make([]float64, total)
		off := 0
		for _, v := range xss {
			if v.Type == TypeFloatArray && v.UnsafePtr != nil {
				off += copy(out[off:], Float64Slice(v))
			}
		}
		return FloatArray(out)
	}
	out := make([]Value, 0, total)
	for _, v := range xss {
		out = append(out, ArrayValues(v)...)
	}
	return Array(out)
}

// ---- Order-preserving O(n) typed Nub helpers ----

//go:noinline
func nubInt32Tier64(xs []int32, dst []int32) int {
	var keys [64]int32
	var used uint64
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & 63
		for (used & (uint64(1) << idx)) != 0 {
			if keys[idx] == v {
				goto next64
			}
			idx = (idx + 1) & 63
		}
		used |= uint64(1) << idx
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next64:
	}
	return outLen
}

//go:noinline
func nubInt32Tier256(xs []int32, dst []int32) int {
	var keys [256]int32
	var used [4]uint64
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & 255
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next256
			}
			idx = (idx + 1) & 255
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next256:
	}
	return outLen
}

//go:noinline
func nubInt32Tier1024(xs []int32, dst []int32) int {
	var keys [1024]int32
	var used [16]uint64
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & 1023
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next1024
			}
			idx = (idx + 1) & 1023
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next1024:
	}
	return outLen
}

//go:noinline
func nubInt32Tier2048(xs []int32, dst []int32) int {
	var keys [2048]int32
	var used [32]uint64
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & 2047
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next2048
			}
			idx = (idx + 1) & 2047
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next2048:
	}
	return outLen
}

//go:noinline
func nubInt32Tier4096(xs []int32, dst []int32) int {
	var keys [4096]int32
	var used [64]uint64
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & 4095
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next4096
			}
			idx = (idx + 1) & 4095
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next4096:
	}
	return outLen
}

// NubInt32DedupInto deduplicates xs into dst (which must have len(dst) >= len(xs))
// and returns the count of unique elements written, without escaping dst.
func NubInt32DedupInto(xs []int32, dst []int32) int {
	n := len(xs)
	if n == 0 {
		return 0
	}
	if n == 1 {
		dst[0] = xs[0]
		return 1
	}
	if n <= 32 {
		return nubInt32Tier64(xs, dst)
	}
	if n <= 128 {
		return nubInt32Tier256(xs, dst)
	}
	if n <= 512 {
		return nubInt32Tier1024(xs, dst)
	}
	if n <= 1024 {
		return nubInt32Tier2048(xs, dst)
	}
	if n <= 2048 {
		return nubInt32Tier4096(xs, dst)
	}
	capSize := 8192
	for capSize < n*2 {
		capSize <<= 1
	}
	mask := uint32(capSize - 1)
	keys := make([]int32, capSize)
	used := make([]uint64, capSize>>6)
	outLen := 0
	for _, v := range xs {
		h := uint32(v) * 2654435761
		idx := (h ^ (h >> 16)) & mask
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto nextHeap32
			}
			idx = (idx + 1) & mask
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	nextHeap32:
	}
	return outLen
}

//go:noinline
func nubInt64Tier64(xs []int64, dst []int64) int {
	var keys [64]int64
	var used uint64
	outLen := 0
	for _, v := range xs {
		idx := ((uint64(v) * 11400714819323198485) >> 58) & 63
		for (used & (uint64(1) << idx)) != 0 {
			if keys[idx] == v {
				goto next64
			}
			idx = (idx + 1) & 63
		}
		used |= uint64(1) << idx
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next64:
	}
	return outLen
}

//go:noinline
func nubInt64Tier256(xs []int64, dst []int64) int {
	var keys [256]int64
	var used [4]uint64
	outLen := 0
	for _, v := range xs {
		idx := ((uint64(v) * 11400714819323198485) >> 56) & 255
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next256
			}
			idx = (idx + 1) & 255
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next256:
	}
	return outLen
}

//go:noinline
func nubInt64Tier1024(xs []int64, dst []int64) int {
	var keys [1024]int64
	var used [16]uint64
	outLen := 0
	for _, v := range xs {
		idx := ((uint64(v) * 11400714819323198485) >> 54) & 1023
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next1024
			}
			idx = (idx + 1) & 1023
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next1024:
	}
	return outLen
}

//go:noinline
func nubInt64Tier2048(xs []int64, dst []int64) int {
	var keys [2048]int64
	var used [32]uint64
	outLen := 0
	for _, v := range xs {
		idx := ((uint64(v) * 11400714819323198485) >> 53) & 2047
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next2048
			}
			idx = (idx + 1) & 2047
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next2048:
	}
	return outLen
}

//go:noinline
func nubInt64Tier4096(xs []int64, dst []int64) int {
	var keys [4096]int64
	var used [64]uint64
	outLen := 0
	for _, v := range xs {
		idx := ((uint64(v) * 11400714819323198485) >> 52) & 4095
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto next4096
			}
			idx = (idx + 1) & 4095
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	next4096:
	}
	return outLen
}

// NubInt64DedupInto deduplicates xs into dst (which must have len(dst) >= len(xs))
// and returns the count of unique elements written, without escaping dst.
func NubInt64DedupInto(xs []int64, dst []int64) int {
	n := len(xs)
	if n == 0 {
		return 0
	}
	if n == 1 {
		dst[0] = xs[0]
		return 1
	}
	if n <= 32 {
		return nubInt64Tier64(xs, dst)
	}
	if n <= 128 {
		return nubInt64Tier256(xs, dst)
	}
	if n <= 512 {
		return nubInt64Tier1024(xs, dst)
	}
	if n <= 1024 {
		return nubInt64Tier2048(xs, dst)
	}
	if n <= 2048 {
		return nubInt64Tier4096(xs, dst)
	}
	capSize := 8192
	for capSize < n*2 {
		capSize <<= 1
	}
	mask := uint64(capSize - 1)
	keys := make([]int64, capSize)
	used := make([]uint64, capSize>>6)
	outLen := 0
	for _, v := range xs {
		idx := (uint64(v) * 11400714819323198485) & mask
		for (used[idx>>6] & (uint64(1) << (idx & 63))) != 0 {
			if keys[idx] == v {
				goto nextHeap64
			}
			idx = (idx + 1) & mask
		}
		used[idx>>6] |= uint64(1) << (idx & 63)
		keys[idx] = v
		dst[outLen] = v
		outLen++
	nextHeap64:
	}
	return outLen
}

func NubIntArray(xs []int64) []int64 {
	n := len(xs)
	if n <= 1 {
		out := make([]int64, n)
		copy(out, xs)
		return out
	}
	out := make([]int64, n)
	m := NubInt64DedupInto(xs, out)
	return out[:m]
}

// SliceArrayCap returns a capacity-capped prefix view of length n preserving
// the array's compact backing representation without copying elements.
func SliceArrayCap(arr Value, n int) Value {
	if arr.UnsafePtr == nil {
		return arr
	}
	switch arr.Type {
	case TypeByteArray:
		s := ByteSlice(arr)
		if n <= 0 {
			return Value{Type: TypeByteArray, UnsafePtr: unsafe.Pointer(&emptyByteSlice)}
		}
		if n >= len(s) {
			if cap(s) == len(s) {
				return arr
			}
			n = len(s)
		}
		return ByteArray(s[:n:n])
	case TypeInt32Array:
		s := Int32Slice(arr)
		if n <= 0 {
			return Value{Type: TypeInt32Array, UnsafePtr: unsafe.Pointer(&emptyInt32Slice)}
		}
		if n >= len(s) {
			if cap(s) == len(s) {
				return arr
			}
			n = len(s)
		}
		return Int32Array(s[:n:n])
	case TypeIntArray:
		s := Int64Slice(arr)
		if n <= 0 {
			return Value{Type: TypeInt32Array, UnsafePtr: unsafe.Pointer(&emptyInt32Slice)}
		}
		if n >= len(s) {
			if cap(s) == len(s) {
				return arr
			}
			n = len(s)
		}
		return IntArrayRaw(s[:n:n])
	case TypeStringArray:
		s := StringSlice(arr)
		if n <= 0 {
			return Value{Type: TypeStringArray, UnsafePtr: unsafe.Pointer(&emptyStringSlice)}
		}
		if n >= len(s) {
			if cap(s) == len(s) {
				return arr
			}
			n = len(s)
		}
		return StringArray(s[:n:n])
	case TypeFloatArray:
		s := Float64Slice(arr)
		if n <= 0 {
			return Value{Type: TypeFloatArray, UnsafePtr: unsafe.Pointer(&emptyFloat64Slice)}
		}
		if n >= len(s) {
			if cap(s) == len(s) {
				return arr
			}
			n = len(s)
		}
		return FloatArray(s[:n:n])
	case TypeTypedArray:
		if arr.UnsafePtr == nil || n <= 0 {
			return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&emptyValueSlice)}
		}
		return (*(*typedArrayOps)(arr.UnsafePtr)).sliceCap(n)
	default:
		s := ArrayValues(arr)
		if n <= 0 {
			return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&emptyValueSlice)}
		}
		if n >= len(s) {
			if arr.Type == TypeArray && cap(s) == len(s) {
				return arr
			}
			n = len(s)
		}
		return Array(s[:n:n])
	}
}

func EnumFromToIntArray(from, to int64) []int64 {
	if from == to {
		return []int64{from}
	}
	if from < to {
		n := to - from + 1
		out := make([]int64, n)
		for i := int64(0); i < n; i++ {
			out[i] = from + i
		}
		return out
	}
	n := from - to + 1
	out := make([]int64, n)
	for i := int64(0); i < n; i++ {
		out[i] = from - i
	}
	return out
}

func NubStringArray(xs []string) []string {
	n := len(xs)
	if n <= 1 {
		out := make([]string, n)
		copy(out, xs)
		return out
	}
	seen := make(map[string]struct{}, n)
	out := make([]string, 0, n)
	for _, s := range xs {
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}

func NubFloatArray(xs []float64) []float64 {
	n := len(xs)
	if n <= 1 {
		out := make([]float64, n)
		copy(out, xs)
		return out
	}
	seen := make(map[float64]struct{}, n)
	seenNaN := false
	out := make([]float64, 0, n)
	for _, f := range xs {
		if math.IsNaN(f) {
			if !seenNaN {
				seenNaN = true
				out = append(out, f)
			}
			continue
		}
		if _, ok := seen[f]; !ok {
			seen[f] = struct{}{}
			out = append(out, f)
		}
	}
	return out
}
