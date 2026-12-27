package gopurs_runtime

import (
	"math"
	"unsafe"
)

// ---- Typed STArray runtime (zero interface{} boxing for Data.Array.ST) ----

const (
	stArrayEmpty  uint8 = 0
	stArrayInts   uint8 = 1
	stArrayStrs   uint8 = 2
	stArrayFloats uint8 = 3
	stArrayVals   uint8 = 4
	stArrayInt32s uint8 = 5
	stArrayBools  uint8 = 6
	stArrayTyped  uint8 = 7
	stArrayBytes  uint8 = 8

	STArrayEmptyKind  uint8 = stArrayEmpty
	STArrayIntsKind   uint8 = stArrayInts
	STArrayInt32sKind uint8 = stArrayInt32s
	STArrayBytesKind  uint8 = stArrayBytes
)

type stArrayTypedOps struct {
	lenFn   func() int
	getFn   func(int) Value
	valsFn  func() []Value
	cloneFn func() Value
	popFn   func() (Value, bool)
	shiftFn func() (Value, bool)
}

type STArray struct {
	Kind      uint8
	Bytes     []byte
	Ints32    []int32
	Ints      []int64
	Strs      []string
	Floats    []float64
	Bools     []bool
	Vals      []Value
	TypedData any
	TypedOps  *stArrayTypedOps
}

func asSTArray(v Value) *STArray {
	if v.Type == TypeSTArray && v.UnsafePtr != nil {
		return (*STArray)(v.UnsafePtr)
	}
	if v.Type == TypeAny && v.UnsafePtr != nil {
		if st, ok := (*(*any)(v.UnsafePtr)).(*STArray); ok {
			return st
		}
	}
	return &STArray{}
}

func wrapSTArray(st *STArray) Value {
	return Value{Type: TypeSTArray, UnsafePtr: unsafe.Pointer(st)}
}

func (st *STArray) Len() int {
	switch st.Kind {
	case stArrayBytes:
		return len(st.Bytes)
	case stArrayInt32s:
		return len(st.Ints32)
	case stArrayInts:
		return len(st.Ints)
	case stArrayStrs:
		return len(st.Strs)
	case stArrayFloats:
		return len(st.Floats)
	case stArrayBools:
		return len(st.Bools)
	case stArrayTyped:
		return st.TypedOps.lenFn()
	case stArrayVals:
		return len(st.Vals)
	default:
		return 0
	}
}

func (st *STArray) promoteBytesToInt32() {
	if st.Kind != stArrayBytes {
		return
	}
	ints32 := make([]int32, len(st.Bytes), cap(st.Bytes))
	for i, x := range st.Bytes {
		ints32[i] = int32(x)
	}
	st.Bytes = nil
	st.Ints32 = ints32
	st.Kind = stArrayInt32s
}

func (st *STArray) promoteBytesToInt64() {
	if st.Kind != stArrayBytes {
		return
	}
	ints := make([]int64, len(st.Bytes), cap(st.Bytes))
	widenByteToInt64Runtime(ints, st.Bytes)
	st.Bytes = nil
	st.Ints = ints
	st.Kind = stArrayInts
}

func (st *STArray) promoteInt32ToInt64() {
	if st.Kind != stArrayInt32s {
		return
	}
	ints := make([]int64, len(st.Ints32), cap(st.Ints32))
	widenInt32ToInt64Runtime(ints, st.Ints32)
	st.Ints32 = nil
	st.Ints = ints
	st.Kind = stArrayInts
}

// STArrayIntLen returns the length of an integer-backed STArray (stArrayBytes,
// stArrayInt32s, or stArrayInts), or 0 for empty or non-integer arrays, without
// mutating it.
func STArrayIntLen(v Value) int {
	if v.Type == TypeSTArray && v.UnsafePtr != nil {
		st := (*STArray)(v.UnsafePtr)
		if st.Kind == stArrayBytes {
			return len(st.Bytes)
		}
		if st.Kind == stArrayInt32s {
			return len(st.Ints32)
		}
		if st.Kind == stArrayInts {
			return len(st.Ints)
		}
	}
	return 0
}

// STArrayEnsureInt32s returns the backing []int32 slice for a byte- or
// int32-backed STArray, promoting stArrayBytes to stArrayInt32s in place once
// when non-empty.
func STArrayEnsureInt32s(v Value) []int32 {
	if v.Type == TypeSTArray && v.UnsafePtr != nil {
		st := (*STArray)(v.UnsafePtr)
		if st.Kind == stArrayInt32s {
			return st.Ints32
		}
		if st.Kind == stArrayBytes && len(st.Bytes) > 0 {
			st.promoteBytesToInt32()
			return st.Ints32
		}
	}
	return nil
}

// STArrayEnsureInt64s returns the backing []int64 slice for an integer STArray,
// promoting stArrayBytes or stArrayInt32s to stArrayInts in place once when
// non-empty.
func STArrayEnsureInt64s(v Value) []int64 {
	if v.Type == TypeSTArray && v.UnsafePtr != nil {
		st := (*STArray)(v.UnsafePtr)
		if st.Kind == stArrayInts {
			return st.Ints
		}
		if st.Kind == stArrayInt32s && len(st.Ints32) > 0 {
			st.promoteInt32ToInt64()
			return st.Ints
		}
		if st.Kind == stArrayBytes && len(st.Bytes) > 0 {
			st.promoteBytesToInt64()
			return st.Ints
		}
	}
	return nil
}

func (st *STArray) promoteToVals() {
	switch st.Kind {
	case stArrayVals:
		return
	case stArrayBytes:
		vals := make([]Value, len(st.Bytes))
		for i, x := range st.Bytes {
			vals[i] = Int(int64(x))
		}
		st.Bytes = nil
		st.Vals = vals
	case stArrayInt32s:
		vals := make([]Value, len(st.Ints32))
		for i, x := range st.Ints32 {
			vals[i] = Int(int64(x))
		}
		st.Ints32 = nil
		st.Vals = vals
	case stArrayInts:
		vals := make([]Value, len(st.Ints))
		for i, x := range st.Ints {
			vals[i] = Int(x)
		}
		st.Ints = nil
		st.Vals = vals
	case stArrayStrs:
		vals := make([]Value, len(st.Strs))
		for i, s := range st.Strs {
			vals[i] = Str(s)
		}
		st.Strs = nil
		st.Vals = vals
	case stArrayFloats:
		vals := make([]Value, len(st.Floats))
		for i, f := range st.Floats {
			vals[i] = Float(f)
		}
		st.Floats = nil
		st.Vals = vals
	case stArrayBools:
		vals := make([]Value, len(st.Bools))
		for i, b := range st.Bools {
			vals[i] = Bool(b)
		}
		st.Bools = nil
		st.Vals = vals
	case stArrayTyped:
		st.Vals = st.TypedOps.valsFn()
		st.TypedData = nil
		st.TypedOps = nil
	default:
		st.Vals = make([]Value, 0)
	}
	st.Kind = stArrayVals
}

func STArrayNew() Value {
	return wrapSTArray(&STArray{})
}

const stArrayInt32MinLen = 512

func STArrayReplicateInt(count int64, x int64) Value {
	if count < 1 {
		return wrapSTArray(&STArray{})
	}
	if count >= stArrayInt32MinLen {
		if uint64(x) <= 255 {
			buf := make([]byte, count)
			if x != 0 {
				fillByteRuntime(buf, byte(x))
			}
			return wrapSTArray(&STArray{Kind: stArrayBytes, Bytes: buf})
		}
		if int64(int32(x)) == x {
			buf := make([]int32, count)
			if x != 0 {
				fillInt32Runtime(buf, int32(x))
			}
			return wrapSTArray(&STArray{Kind: stArrayInt32s, Ints32: buf})
		}
	}
	buf := make([]int64, count)
	if x != 0 {
		fillInt64Runtime(buf, x)
	}
	return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf})
}

func STArrayThawInts(xs []int64) Value {
	n := len(xs)
	if n == 0 {
		return wrapSTArray(&STArray{})
	}
	if n < stArrayInt32MinLen {
		buf := make([]int64, n)
		copy(buf, xs)
		return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf})
	}
	buf32 := make([]int32, n)
	for i, v := range xs {
		if int64(int32(v)) != v {
			buf := make([]int64, n)
			copy(buf, xs)
			return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf})
		}
		buf32[i] = int32(v)
	}
	return wrapSTArray(&STArray{Kind: stArrayInt32s, Ints32: buf32})
}

func STArrayThawFloats(xs []float64) Value {
	if len(xs) == 0 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]float64, len(xs))
	copy(buf, xs)
	return wrapSTArray(&STArray{Kind: stArrayFloats, Floats: buf})
}

func STArrayThawBools(xs []bool) Value {
	if len(xs) == 0 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]bool, len(xs))
	copy(buf, xs)
	return wrapSTArray(&STArray{Kind: stArrayBools, Bools: buf})
}

func STArrayThawStrings(xs []string) Value {
	if len(xs) == 0 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]string, len(xs))
	copy(buf, xs)
	return wrapSTArray(&STArray{Kind: stArrayStrs, Strs: buf})
}

func STArrayUnsafeThawInts(xs []int64) Value {
	if len(xs) == 0 {
		return wrapSTArray(&STArray{})
	}
	return wrapSTArray(&STArray{Kind: stArrayInts, Ints: xs[:len(xs):len(xs)]})
}

func STArrayUnsafeThawFloats(xs []float64) Value {
	if len(xs) == 0 {
		return wrapSTArray(&STArray{})
	}
	return wrapSTArray(&STArray{Kind: stArrayFloats, Floats: xs[:len(xs):len(xs)]})
}

func STArrayUnsafeThawBools(xs []bool) Value {
	if len(xs) == 0 {
		return wrapSTArray(&STArray{})
	}
	return wrapSTArray(&STArray{Kind: stArrayBools, Bools: xs[:len(xs):len(xs)]})
}

func STArrayUnsafeThawStrings(xs []string) Value {
	if len(xs) == 0 {
		return wrapSTArray(&STArray{})
	}
	return wrapSTArray(&STArray{Kind: stArrayStrs, Strs: xs[:len(xs):len(xs)]})
}

func STArrayUnsafeThawTyped[T any](xs []T, boxElem func(T) Value) Value {
	if len(xs) == 0 {
		return wrapSTArray(&STArray{})
	}
	return makeTypedSTArray(xs[:len(xs):len(xs)], boxElem)
}

func STArrayReplicateString(count int64, x string) Value {
	if count < 1 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]string, count)
	if x != "" {
		buf[0] = x
		for bp := 1; bp < len(buf); bp *= 2 {
			copy(buf[bp:], buf[:bp])
		}
	}
	return wrapSTArray(&STArray{Kind: stArrayStrs, Strs: buf})
}

func STArrayReplicateBool(count int64, x bool) Value {
	if count < 1 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]bool, count)
	if x {
		buf[0] = true
		for bp := 1; bp < len(buf); bp *= 2 {
			copy(buf[bp:], buf[:bp])
		}
	}
	return wrapSTArray(&STArray{Kind: stArrayBools, Bools: buf})
}

// Direct fixed-size slice constructors used by SliceParams specialization when
// an STArray never resizes, never changes kind, and never escapes.
func MakeSliceByte(count int64, x int64) []byte {
	if count < 1 {
		return nil
	}
	buf := make([]byte, count)
	if x != 0 {
		fillByteRuntime(buf, byte(x))
	}
	return buf
}

func MakeSliceInt32(count int64, x int64) []int32 {
	if count < 1 {
		return nil
	}
	buf := make([]int32, count)
	if x != 0 {
		fillInt32Runtime(buf, int32(x))
	}
	return buf
}

func MakeSliceInt64(count int64, x int64) []int64 {
	if count < 1 {
		return nil
	}
	buf := make([]int64, count)
	if x != 0 {
		fillInt64Runtime(buf, x)
	}
	return buf
}

func MakeSliceFloat64(count int64, x float64) []float64 {
	if count < 1 {
		return nil
	}
	buf := make([]float64, count)
	if math.Float64bits(x) != 0 {
		buf[0] = x
		for bp := 1; bp < len(buf); bp *= 2 {
			copy(buf[bp:], buf[:bp])
		}
	}
	return buf
}

func MakeSliceBool(count int64, x bool) []bool {
	if count < 1 {
		return nil
	}
	buf := make([]bool, count)
	if x {
		buf[0] = true
		for bp := 1; bp < len(buf); bp *= 2 {
			copy(buf[bp:], buf[:bp])
		}
	}
	return buf
}

func CloneSliceInt64(xs []int64) []int64 {
	if len(xs) == 0 {
		return nil
	}
	buf := make([]int64, len(xs))
	copy(buf, xs)
	return buf
}

func CloneSliceFloat64(xs []float64) []float64 {
	if len(xs) == 0 {
		return nil
	}
	buf := make([]float64, len(xs))
	copy(buf, xs)
	return buf
}

func CloneSliceBool(xs []bool) []bool {
	if len(xs) == 0 {
		return nil
	}
	buf := make([]bool, len(xs))
	copy(buf, xs)
	return buf
}

func MakeRangeSliceInt32(start int64, end int64) []int32 {
	step := int64(1)
	if start > end {
		step = -1
	}
	size := (end-start)*step + 1
	buf := make([]int32, size)
	i := int32(start)
	s := int32(step)
	for n := range buf {
		buf[n] = i
		i += s
	}
	return buf
}

func MakeRangeSliceInt64(start int64, end int64) []int64 {
	step := int64(1)
	if start > end {
		step = -1
	}
	size := (end-start)*step + 1
	buf := make([]int64, size)
	i := start
	for n := range buf {
		buf[n] = i
		i += step
	}
	return buf
}

func makeTypedSTArray[T any](buf []T, boxElem func(T) Value) Value {
	holder := new([]T)
	*holder = buf
	ops := &stArrayTypedOps{
		lenFn: func() int { return len(*holder) },
		getFn: func(i int) Value {
			s := *holder
			return boxElem(s[i])
		},
		valsFn: func() []Value {
			s := *holder
			out := make([]Value, len(s))
			for i := range s {
				out[i] = boxElem(s[i])
			}
			return out
		},
		cloneFn: func() Value {
			s := *holder
			cp := make([]T, len(s))
			copy(cp, s)
			return makeTypedSTArray(cp, boxElem)
		},
		popFn: func() (Value, bool) {
			s := *holder
			if n := len(s); n > 0 {
				v := s[n-1]
				*holder = s[:n-1]
				return boxElem(v), true
			}
			return Value{}, false
		},
		shiftFn: func() (Value, bool) {
			s := *holder
			if len(s) > 0 {
				v := s[0]
				*holder = s[1:]
				return boxElem(v), true
			}
			return Value{}, false
		},
	}
	return wrapSTArray(&STArray{Kind: stArrayTyped, TypedData: holder, TypedOps: ops})
}

func STArrayThawTyped[T any](xs []T, boxElem func(T) Value) Value {
	buf := make([]T, len(xs))
	copy(buf, xs)
	return makeTypedSTArray(buf, boxElem)
}

func STArrayReplicateTyped[T any](count int64, x T, boxElem func(T) Value) Value {
	if count < 1 {
		return makeTypedSTArray([]T(nil), boxElem)
	}
	buf := make([]T, count)
	for i := range buf {
		buf[i] = x
	}
	return makeTypedSTArray(buf, boxElem)
}

func STArrayReplicateFloat(count int64, x float64) Value {
	if count < 1 {
		return wrapSTArray(&STArray{})
	}
	buf := make([]float64, count)
	if math.Float64bits(x) != 0 {
		buf[0] = x
		for bp := 1; bp < len(buf); bp *= 2 {
			copy(buf[bp:], buf[:bp])
		}
	}
	return wrapSTArray(&STArray{Kind: stArrayFloats, Floats: buf})
}

func STArrayReplicate(count int64, x Value) Value {
	if count < 1 {
		return wrapSTArray(&STArray{})
	}
	switch x.Type {
	case TypeInt:
		return STArrayReplicateInt(count, x.IntVal)
	case TypeFloat:
		return STArrayReplicateFloat(count, x.FloatVal())
	case TypeString:
		s := StrValue(x)
		buf := make([]string, count)
		if s != "" {
			for i := range buf {
				buf[i] = s
			}
		}
		return wrapSTArray(&STArray{Kind: stArrayStrs, Strs: buf})
	default:
		buf := make([]Value, count)
		for i := range buf {
			buf[i] = x
		}
		return wrapSTArray(&STArray{Kind: stArrayVals, Vals: buf})
	}
}

func STArrayThaw(xs Value) Value {
	switch xs.Type {
	case TypeByteArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayBytes})
		}
		src := ByteSlice(xs)
		buf := make([]byte, len(src))
		copy(buf, src)
		return wrapSTArray(&STArray{Kind: stArrayBytes, Bytes: buf})
	case TypeInt32Array:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayInt32s})
		}
		src := Int32Slice(xs)
		buf := make([]int32, len(src))
		copy(buf, src)
		return wrapSTArray(&STArray{Kind: stArrayInt32s, Ints32: buf})
	case TypeIntArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayInts})
		}
		src := Int64Slice(xs)
		if len(src) < stArrayInt32MinLen {
			buf64 := make([]int64, len(src))
			copy(buf64, src)
			return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf64})
		}
		buf32 := make([]int32, len(src))
		for i, v := range src {
			v32 := int32(v)
			if int64(v32) != v {
				buf64 := make([]int64, len(src))
				copy(buf64, src)
				return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf64})
			}
			buf32[i] = v32
		}
		return wrapSTArray(&STArray{Kind: stArrayInt32s, Ints32: buf32})
	case TypeStringArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayStrs})
		}
		src := StringSlice(xs)
		buf := make([]string, len(src))
		copy(buf, src)
		return wrapSTArray(&STArray{Kind: stArrayStrs, Strs: buf})
	case TypeFloatArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayFloats})
		}
		src := Float64Slice(xs)
		buf := make([]float64, len(src))
		copy(buf, src)
		return wrapSTArray(&STArray{Kind: stArrayFloats, Floats: buf})
	default:
		src := ArrayValues(xs)
		buf := make([]Value, len(src))
		copy(buf, src)
		return wrapSTArray(&STArray{Kind: stArrayVals, Vals: buf})
	}
}

func STArrayUnsafeThaw(xs Value) Value {
	switch xs.Type {
	case TypeByteArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayBytes})
		}
		s := ByteSlice(xs)
		return wrapSTArray(&STArray{Kind: stArrayBytes, Bytes: s[:len(s):len(s)]})
	case TypeInt32Array:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayInt32s})
		}
		return wrapSTArray(&STArray{Kind: stArrayInt32s, Ints32: Int32Slice(xs)})
	case TypeIntArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayInts})
		}
		return wrapSTArray(&STArray{Kind: stArrayInts, Ints: Int64Slice(xs)})
	case TypeStringArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayStrs})
		}
		return wrapSTArray(&STArray{Kind: stArrayStrs, Strs: StringSlice(xs)})
	case TypeFloatArray:
		if xs.UnsafePtr == nil {
			return wrapSTArray(&STArray{Kind: stArrayFloats})
		}
		return wrapSTArray(&STArray{Kind: stArrayFloats, Floats: Float64Slice(xs)})
	case TypeArray:
		s := ValueSlice(xs)
		if len(s) == 0 {
			return wrapSTArray(&STArray{})
		}
		return wrapSTArray(&STArray{Kind: stArrayVals, Vals: s[:len(s):len(s)]})
	default:
		return STArrayThaw(xs)
	}
}

func STArrayUnsafeFreeze(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayBytes:
		return ByteArray(st.Bytes)
	case stArrayInt32s:
		return Int32Array(st.Ints32)
	case stArrayInts:
		return IntArrayRaw(st.Ints)
	case stArrayStrs:
		return StringArray(st.Strs)
	case stArrayFloats:
		return FloatArray(st.Floats)
	case stArrayBools:
		vals := make([]Value, len(st.Bools))
		for i, b := range st.Bools {
			vals[i] = Bool(b)
		}
		return Array(vals)
	case stArrayTyped:
		return Array(st.TypedOps.valsFn())
	case stArrayVals:
		return Array(st.Vals)
	default:
		return Array(nil)
	}
}

func STArrayFreeze(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayBytes:
		buf := make([]byte, len(st.Bytes))
		copy(buf, st.Bytes)
		return ByteArray(buf)
	case stArrayInt32s:
		buf := make([]int32, len(st.Ints32))
		copy(buf, st.Ints32)
		return Int32Array(buf)
	case stArrayInts:
		buf := make([]int64, len(st.Ints))
		copy(buf, st.Ints)
		return IntArrayRaw(buf)
	case stArrayStrs:
		buf := make([]string, len(st.Strs))
		copy(buf, st.Strs)
		return StringArray(buf)
	case stArrayFloats:
		buf := make([]float64, len(st.Floats))
		copy(buf, st.Floats)
		return FloatArray(buf)
	case stArrayBools:
		vals := make([]Value, len(st.Bools))
		for i, b := range st.Bools {
			vals[i] = Bool(b)
		}
		return Array(vals)
	case stArrayTyped:
		return Array(st.TypedOps.valsFn())
	case stArrayVals:
		buf := make([]Value, len(st.Vals))
		copy(buf, st.Vals)
		return Array(buf)
	default:
		return Array(nil)
	}
}

func STArrayClone(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayBytes:
		buf := make([]byte, len(st.Bytes))
		copy(buf, st.Bytes)
		return wrapSTArray(&STArray{Kind: stArrayBytes, Bytes: buf})
	case stArrayInt32s:
		buf := make([]int32, len(st.Ints32))
		copy(buf, st.Ints32)
		return wrapSTArray(&STArray{Kind: stArrayInt32s, Ints32: buf})
	case stArrayInts:
		buf := make([]int64, len(st.Ints))
		copy(buf, st.Ints)
		return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf})
	case stArrayStrs:
		buf := make([]string, len(st.Strs))
		copy(buf, st.Strs)
		return wrapSTArray(&STArray{Kind: stArrayStrs, Strs: buf})
	case stArrayFloats:
		buf := make([]float64, len(st.Floats))
		copy(buf, st.Floats)
		return wrapSTArray(&STArray{Kind: stArrayFloats, Floats: buf})
	case stArrayBools:
		buf := make([]bool, len(st.Bools))
		copy(buf, st.Bools)
		return wrapSTArray(&STArray{Kind: stArrayBools, Bools: buf})
	case stArrayTyped:
		return st.TypedOps.cloneFn()
	case stArrayVals:
		buf := make([]Value, len(st.Vals))
		copy(buf, st.Vals)
		return wrapSTArray(&STArray{Kind: stArrayVals, Vals: buf})
	default:
		return wrapSTArray(&STArray{})
	}
}

func STArrayLength(arr Value) int64 {
	return int64(asSTArray(arr).Len())
}
