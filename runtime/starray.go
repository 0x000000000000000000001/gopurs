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

	STArrayEmptyKind  uint8 = stArrayEmpty
	STArrayIntsKind   uint8 = stArrayInts
	STArrayInt32sKind uint8 = stArrayInt32s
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

func (st *STArray) promoteInt32ToInt64() {
	if st.Kind != stArrayInt32s {
		return
	}
	ints := make([]int64, len(st.Ints32), cap(st.Ints32))
	for i, x := range st.Ints32 {
		ints[i] = int64(x)
	}
	st.Ints32 = nil
	st.Ints = ints
	st.Kind = stArrayInts
}

// STArrayIntLen returns the length of an integer-backed STArray (stArrayInt32s
// or stArrayInts), or 0 for empty or non-integer arrays, without mutating it.
func STArrayIntLen(v Value) int {
	if v.Type == TypeSTArray && v.UnsafePtr != nil {
		st := (*STArray)(v.UnsafePtr)
		if st.Kind == stArrayInt32s {
			return len(st.Ints32)
		}
		if st.Kind == stArrayInts {
			return len(st.Ints)
		}
	}
	return 0
}

// STArrayEnsureInt64s returns the backing []int64 slice for an integer STArray,
// promoting stArrayInt32s to stArrayInts in place once when non-empty.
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
	}
	return nil
}

func (st *STArray) promoteToVals() {
	switch st.Kind {
	case stArrayVals:
		return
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
	if count >= stArrayInt32MinLen && int64(int32(x)) == x {
		buf := make([]int32, count)
		if x != 0 {
			fillInt32Runtime(buf, int32(x))
		}
		return wrapSTArray(&STArray{Kind: stArrayInt32s, Ints32: buf})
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

func STArrayRangeInt(start int64, end int64) Value {
	step := int64(1)
	if start > end {
		step = -1
	}
	size := (end-start)*step + 1
	if size >= stArrayInt32MinLen && int64(int32(start)) == start && int64(int32(end)) == end {
		buf := make([]int32, size)
		i := int32(start)
		s := int32(step)
		for n := range buf {
			buf[n] = i
			i += s
		}
		return wrapSTArray(&STArray{Kind: stArrayInt32s, Ints32: buf})
	}
	buf := make([]int64, size)
	i := start
	for n := range buf {
		buf[n] = i
		i += step
	}
	return wrapSTArray(&STArray{Kind: stArrayInts, Ints: buf})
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

func STArrayInts(arr Value) []int64 {
	if arr.Type == TypeSTArray {
		return (*STArray)(arr.UnsafePtr).Ints
	}
	return nil
}

func STArrayInt32s(arr Value) []int32 {
	if arr.Type == TypeSTArray {
		return (*STArray)(arr.UnsafePtr).Ints32
	}
	return nil
}

func STArrayFloats(arr Value) []float64 {
	if arr.Type == TypeSTArray {
		return (*STArray)(arr.UnsafePtr).Floats
	}
	return nil
}

func STArrayBools(arr Value) []bool {
	if arr.Type == TypeSTArray {
		return (*STArray)(arr.UnsafePtr).Bools
	}
	return nil
}

func STArrayTyped[T any](arr Value) []T {
	if arr.Type == TypeSTArray {
		if p, ok := (*STArray)(arr.UnsafePtr).TypedData.(*[]T); ok {
			return *p
		}
	}
	return nil
}

func STArrayVals(arr Value) []Value {
	if arr.Type == TypeSTArray {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayVals {
			return st.Vals
		}
	}
	return nil
}

//go:noinline
func STArrayPeekValueMaybeSlow(arr Value, i int64) struct {
	V0 Value
	V1 bool
} {
	return STArrayPeekValueMaybe(arr, i)
}

//go:noinline
func STArrayPokeValueSlow(arr Value, i int64, x Value) bool {
	return STArrayPoke(arr, i, x)
}

//go:noinline
func STArrayPeekIntMaybeSlow(arr Value, i int64) struct {
	V0 int64
	V1 bool
} {
	v, ok := stArrayPeekIntSlow(arr, i)
	return struct {
		V0 int64
		V1 bool
	}{v, ok}
}

//go:noinline
func STArrayPeekFloatMaybeSlow(arr Value, i int64) struct {
	V0 float64
	V1 bool
} {
	v, ok := stArrayPeekFloatSlow(arr, i)
	return struct {
		V0 float64
		V1 bool
	}{v, ok}
}

//go:noinline
func STArrayPeekBoolMaybeSlow(arr Value, i int64) struct {
	V0 bool
	V1 bool
} {
	st := asSTArray(arr)
	if st.Kind == stArrayBools {
		if uint64(i) < uint64(len(st.Bools)) {
			return struct {
				V0 bool
				V1 bool
			}{st.Bools[i], true}
		}
		return struct {
			V0 bool
			V1 bool
		}{}
	}
	if st.Kind == stArrayVals && uint64(i) < uint64(len(st.Vals)) {
		return struct {
			V0 bool
			V1 bool
		}{st.Vals[i].IntVal != 0, true}
	}
	return struct {
		V0 bool
		V1 bool
	}{}
}

//go:noinline
func STArrayPeekTypedMaybeSlow[T any](arr Value, i int64, unbox func(Value) T) struct {
	V0 T
	V1 bool
} {
	v, ok := STArrayPeek(arr, i)
	if !ok {
		var zero T
		return struct {
			V0 T
			V1 bool
		}{zero, false}
	}
	return struct {
		V0 T
		V1 bool
	}{unbox(v), true}
}

//go:noinline
func STArrayPokeIntSlow(arr Value, i int64, x int64) bool {
	return stArrayPokeIntSlow(arr, i, x)
}

//go:noinline
func STArrayPokeFloatSlow(arr Value, i int64, x float64) bool {
	return stArrayPokeFloatSlow(arr, i, x)
}

//go:noinline
func STArrayPokeBoolSlow(arr Value, i int64, x bool) bool {
	st := asSTArray(arr)
	if st.Kind == stArrayBools {
		if uint64(i) < uint64(len(st.Bools)) {
			st.Bools[i] = x
			return true
		}
		return false
	}
	if uint64(i) < uint64(st.Len()) {
		st.promoteToVals()
		st.Vals[i] = Bool(x)
		return true
	}
	return false
}

//go:noinline
func STArrayPokeTypedSlow[T any](arr Value, i int64, x T, box func(T) Value) bool {
	st := asSTArray(arr)
	if st.Kind == stArrayTyped {
		if p, ok := st.TypedData.(*[]T); ok {
			s := *p
			if uint64(i) < uint64(len(s)) {
				s[i] = x
				return true
			}
			return false
		}
	}
	if uint64(i) < uint64(st.Len()) {
		st.promoteToVals()
		st.Vals[i] = box(x)
		return true
	}
	return false
}

func STArrayPushBool(arr Value, x bool) int64 {
	st := asSTArray(arr)
	if st.Kind == stArrayBools {
		st.Bools = append(st.Bools, x)
		return int64(len(st.Bools))
	}
	if st.Kind == stArrayEmpty {
		st.Kind = stArrayBools
		st.Bools = make([]bool, 1, 16)
		st.Bools[0] = x
		return 1
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, Bool(x))
	return int64(len(st.Vals))
}

func STArrayPushTyped[T any](arr Value, x T, boxElem func(T) Value) int64 {
	st := asSTArray(arr)
	if st.Kind == stArrayTyped {
		if p, ok := st.TypedData.(*[]T); ok {
			*p = append(*p, x)
			return int64(len(*p))
		}
	}
	if st.Kind == stArrayEmpty {
		tmp := makeTypedSTArray([]T{x}, boxElem)
		*st = *(*STArray)(tmp.UnsafePtr)
		return 1
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, boxElem(x))
	return int64(len(st.Vals))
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

func STArrayPushIntFast(arr Value, x int64) (int64, bool) {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && len(st.Ints32) < cap(st.Ints32) && int64(int32(x)) == x {
			n := len(st.Ints32)
			st.Ints32 = st.Ints32[:n+1]
			st.Ints32[n] = int32(x)
			return int64(n + 1), true
		}
		if st.Kind == stArrayInts && len(st.Ints) < cap(st.Ints) {
			n := len(st.Ints)
			st.Ints = st.Ints[:n+1]
			st.Ints[n] = x
			return int64(n + 1), true
		}
	}
	return 0, false
}

func STArrayPeekIntFast(arr Value, i int64) (int64, bool) {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && uint64(i) < uint64(len(st.Ints32)) {
			return int64(st.Ints32[i]), true
		}
		if st.Kind == stArrayInts && uint64(i) < uint64(len(st.Ints)) {
			return st.Ints[i], true
		}
	}
	return 0, false
}

func STArrayPokeIntFast(arr Value, i int64, x int64) bool {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && uint64(i) < uint64(len(st.Ints32)) && int64(int32(x)) == x {
			st.Ints32[i] = int32(x)
			return true
		}
		if st.Kind == stArrayInts && uint64(i) < uint64(len(st.Ints)) {
			st.Ints[i] = x
			return true
		}
	}
	return false
}

func STArrayPushFloat(arr Value, x float64) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayFloats {
			st.Floats = append(st.Floats, x)
			return int64(len(st.Floats))
		}
	}
	return stArrayPushFloatSlow(arr, x)
}

//go:noinline
func stArrayPushFloatSlow(arr Value, x float64) int64 {
	st := asSTArray(arr)
	if st.Kind == stArrayFloats {
		st.Floats = append(st.Floats, x)
		return int64(len(st.Floats))
	}
	if st.Kind == stArrayEmpty {
		st.Kind = stArrayFloats
		st.Floats = make([]float64, 1, 16)
		st.Floats[0] = x
		return 1
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, Float(x))
	return int64(len(st.Vals))
}

func STArrayPeekFloat(arr Value, i int64) (float64, bool) {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayFloats && uint64(i) < uint64(len(st.Floats)) {
			return st.Floats[i], true
		}
	}
	return stArrayPeekFloatSlow(arr, i)
}

//go:noinline
func stArrayPeekFloatSlow(arr Value, i int64) (float64, bool) {
	st := asSTArray(arr)
	if st.Kind == stArrayFloats {
		if uint64(i) < uint64(len(st.Floats)) {
			return st.Floats[i], true
		}
		return 0, false
	}
	if st.Kind == stArrayVals {
		if uint64(i) < uint64(len(st.Vals)) {
			return st.Vals[i].FloatVal(), true
		}
	}
	return 0, false
}

func STArrayPokeFloat(arr Value, i int64, x float64) bool {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayFloats && uint64(i) < uint64(len(st.Floats)) {
			st.Floats[i] = x
			return true
		}
	}
	return stArrayPokeFloatSlow(arr, i, x)
}

//go:noinline
func stArrayPokeFloatSlow(arr Value, i int64, x float64) bool {
	st := asSTArray(arr)
	if st.Kind == stArrayFloats {
		if uint64(i) < uint64(len(st.Floats)) {
			st.Floats[i] = x
			return true
		}
		return false
	}
	if uint64(i) < uint64(st.Len()) {
		st.promoteToVals()
		st.Vals[i] = Float(x)
		return true
	}
	return false
}

func STArrayPeekIntMaybe(arr Value, i int64) struct {
	V0 int64
	V1 bool
} {
	v, ok := STArrayPeekInt(arr, i)
	return struct {
		V0 int64
		V1 bool
	}{v, ok}
}

func STArrayPeekFloatMaybe(arr Value, i int64) struct {
	V0 float64
	V1 bool
} {
	v, ok := STArrayPeekFloat(arr, i)
	return struct {
		V0 float64
		V1 bool
	}{v, ok}
}

func STArrayPeekValueMaybe(arr Value, i int64) struct {
	V0 Value
	V1 bool
} {
	v, ok := STArrayPeek(arr, i)
	return struct {
		V0 Value
		V1 bool
	}{v, ok}
}

func STArrayPushInt(arr Value, x int64) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && int64(int32(x)) == x {
			st.Ints32 = append(st.Ints32, int32(x))
			return int64(len(st.Ints32))
		}
		if st.Kind == stArrayInts {
			st.Ints = append(st.Ints, x)
			return int64(len(st.Ints))
		}
	}
	return stArrayPushIntSlow(arr, x)
}

//go:noinline
func stArrayPushIntSlow(arr Value, x int64) int64 {
	st := asSTArray(arr)
	if st.Kind == stArrayInt32s {
		if int64(int32(x)) == x {
			st.Ints32 = append(st.Ints32, int32(x))
			return int64(len(st.Ints32))
		}
		st.promoteInt32ToInt64()
		st.Ints = append(st.Ints, x)
		return int64(len(st.Ints))
	}
	if st.Kind == stArrayInts {
		st.Ints = append(st.Ints, x)
		return int64(len(st.Ints))
	}
	if st.Kind == stArrayEmpty {
		if int64(int32(x)) == x {
			st.Kind = stArrayInt32s
			st.Ints32 = make([]int32, 1, 64)
			st.Ints32[0] = int32(x)
			return 1
		}
		st.Kind = stArrayInts
		st.Ints = make([]int64, 1, 64)
		st.Ints[0] = x
		return 1
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, Int(x))
	return int64(len(st.Vals))
}

func STArrayPush(arr Value, x Value) int64 {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayEmpty:
		switch x.Type {
		case TypeInt:
			if int64(int32(x.IntVal)) == x.IntVal {
				st.Kind = stArrayInt32s
				st.Ints32 = make([]int32, 1, 16)
				st.Ints32[0] = int32(x.IntVal)
				return 1
			}
			st.Kind = stArrayInts
			st.Ints = make([]int64, 1, 16)
			st.Ints[0] = x.IntVal
			return 1
		case TypeString:
			st.Kind = stArrayStrs
			st.Strs = make([]string, 1, 16)
			st.Strs[0] = StrValue(x)
			return 1
		case TypeFloat:
			st.Kind = stArrayFloats
			st.Floats = make([]float64, 1, 16)
			st.Floats[0] = x.FloatVal()
			return 1
		default:
			st.Kind = stArrayVals
			st.Vals = make([]Value, 1, 16)
			st.Vals[0] = x
			return 1
		}
	case stArrayInt32s:
		if x.Type == TypeInt {
			if int64(int32(x.IntVal)) == x.IntVal {
				st.Ints32 = append(st.Ints32, int32(x.IntVal))
				return int64(len(st.Ints32))
			}
			st.promoteInt32ToInt64()
			st.Ints = append(st.Ints, x.IntVal)
			return int64(len(st.Ints))
		}
	case stArrayInts:
		if x.Type == TypeInt {
			st.Ints = append(st.Ints, x.IntVal)
			return int64(len(st.Ints))
		}
	case stArrayStrs:
		if x.Type == TypeString {
			st.Strs = append(st.Strs, StrValue(x))
			return int64(len(st.Strs))
		}
	case stArrayFloats:
		if x.Type == TypeFloat {
			st.Floats = append(st.Floats, x.FloatVal())
			return int64(len(st.Floats))
		}
	case stArrayVals:
		st.Vals = append(st.Vals, x)
		return int64(len(st.Vals))
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, x)
	return int64(len(st.Vals))
}

func STArrayPushAll(xs Value, arr Value) int64 {
	st := asSTArray(arr)
	switch xs.Type {
	case TypeInt32Array:
		if xs.UnsafePtr != nil {
			src := Int32Slice(xs)
			if len(src) == 0 {
				return int64(st.Len())
			}
			if st.Kind == stArrayEmpty {
				st.Kind = stArrayInt32s
			}
			if st.Kind == stArrayInt32s {
				st.Ints32 = append(st.Ints32, src...)
				return int64(len(st.Ints32))
			}
			if st.Kind == stArrayInts {
				base := len(st.Ints)
				st.Ints = append(st.Ints, make([]int64, len(src))...)
				for i, v := range src {
					st.Ints[base+i] = int64(v)
				}
				return int64(len(st.Ints))
			}
		}
	case TypeIntArray:
		if xs.UnsafePtr != nil {
			src := Int64Slice(xs)
			if len(src) == 0 {
				return int64(st.Len())
			}
			if st.Kind == stArrayEmpty {
				st.Kind = stArrayInt32s
			} else if st.Kind == stArrayInt32s {
				st.promoteInt32ToInt64()
			}
			if st.Kind == stArrayInts {
				st.Ints = append(st.Ints, src...)
				return int64(len(st.Ints))
			}
		}
	case TypeStringArray:
		if xs.UnsafePtr != nil {
			src := StringSlice(xs)
			if len(src) == 0 {
				return int64(st.Len())
			}
			if st.Kind == stArrayEmpty {
				st.Kind = stArrayStrs
			}
			if st.Kind == stArrayStrs {
				st.Strs = append(st.Strs, src...)
				return int64(len(st.Strs))
			}
		}
	case TypeFloatArray:
		if xs.UnsafePtr != nil {
			src := Float64Slice(xs)
			if len(src) == 0 {
				return int64(st.Len())
			}
			if st.Kind == stArrayEmpty {
				st.Kind = stArrayFloats
			}
			if st.Kind == stArrayFloats {
				st.Floats = append(st.Floats, src...)
				return int64(len(st.Floats))
			}
		}
	}
	vals := ArrayValues(xs)
	if len(vals) == 0 {
		return int64(st.Len())
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, vals...)
	return int64(len(st.Vals))
}

func STArrayPeekInt(arr Value, i int64) (int64, bool) {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && uint64(i) < uint64(len(st.Ints32)) {
			return int64(st.Ints32[i]), true
		}
		if st.Kind == stArrayInts && uint64(i) < uint64(len(st.Ints)) {
			return st.Ints[i], true
		}
	}
	return stArrayPeekIntSlow(arr, i)
}

//go:noinline
func stArrayPeekIntSlow(arr Value, i int64) (int64, bool) {
	st := asSTArray(arr)
	if st.Kind == stArrayInt32s {
		if uint64(i) < uint64(len(st.Ints32)) {
			return int64(st.Ints32[i]), true
		}
		return 0, false
	}
	if st.Kind == stArrayInts {
		if uint64(i) < uint64(len(st.Ints)) {
			return st.Ints[i], true
		}
		return 0, false
	}
	if st.Kind == stArrayVals {
		if uint64(i) < uint64(len(st.Vals)) {
			return st.Vals[i].IntVal, true
		}
	}
	return 0, false
}

func STArrayPeek(arr Value, i int64) (Value, bool) {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && uint64(i) < uint64(len(st.Ints32)) {
			return Value{Type: TypeInt, IntVal: int64(st.Ints32[i])}, true
		}
		if st.Kind == stArrayInts && uint64(i) < uint64(len(st.Ints)) {
			return Value{Type: TypeInt, IntVal: st.Ints[i]}, true
		}
	}
	return stArrayPeekSlow(arr, i)
}

//go:noinline
func stArrayPeekSlow(arr Value, i int64) (Value, bool) {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayInt32s:
		if uint64(i) < uint64(len(st.Ints32)) {
			return Int(int64(st.Ints32[i])), true
		}
	case stArrayInts:
		if uint64(i) < uint64(len(st.Ints)) {
			return Int(st.Ints[i]), true
		}
	case stArrayStrs:
		if uint64(i) < uint64(len(st.Strs)) {
			return Str(st.Strs[i]), true
		}
	case stArrayFloats:
		if uint64(i) < uint64(len(st.Floats)) {
			return Float(st.Floats[i]), true
		}
	case stArrayBools:
		if uint64(i) < uint64(len(st.Bools)) {
			return Bool(st.Bools[i]), true
		}
	case stArrayTyped:
		if uint64(i) < uint64(st.TypedOps.lenFn()) {
			return st.TypedOps.getFn(int(i)), true
		}
	case stArrayVals:
		if uint64(i) < uint64(len(st.Vals)) {
			return st.Vals[i], true
		}
	}
	return Value{}, false
}

func STArrayPartialPeek(i int64, arr Value) Value {
	v, _ := STArrayPeek(arr, i)
	return v
}

func STArrayPokeInt(arr Value, i int64, x int64) bool {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s && uint64(i) < uint64(len(st.Ints32)) && int64(int32(x)) == x {
			st.Ints32[i] = int32(x)
			return true
		}
		if st.Kind == stArrayInts && uint64(i) < uint64(len(st.Ints)) {
			st.Ints[i] = x
			return true
		}
	}
	return stArrayPokeIntSlow(arr, i, x)
}

//go:noinline
func stArrayPokeIntSlow(arr Value, i int64, x int64) bool {
	st := asSTArray(arr)
	if st.Kind == stArrayInt32s {
		if uint64(i) < uint64(len(st.Ints32)) {
			if int64(int32(x)) == x {
				st.Ints32[i] = int32(x)
				return true
			}
			st.promoteInt32ToInt64()
			st.Ints[i] = x
			return true
		}
		return false
	}
	if st.Kind == stArrayInts {
		if uint64(i) < uint64(len(st.Ints)) {
			st.Ints[i] = x
			return true
		}
		return false
	}
	if uint64(i) < uint64(st.Len()) {
		st.promoteToVals()
		st.Vals[i] = Int(x)
		return true
	}
	return false
}

func STArrayPoke(arr Value, i int64, x Value) bool {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayInt32s:
		if uint64(i) >= uint64(len(st.Ints32)) {
			return false
		}
		if x.Type == TypeInt {
			if int64(int32(x.IntVal)) == x.IntVal {
				st.Ints32[i] = int32(x.IntVal)
				return true
			}
			st.promoteInt32ToInt64()
			st.Ints[i] = x.IntVal
			return true
		}
	case stArrayInts:
		if uint64(i) >= uint64(len(st.Ints)) {
			return false
		}
		if x.Type == TypeInt {
			st.Ints[i] = x.IntVal
			return true
		}
	case stArrayStrs:
		if uint64(i) >= uint64(len(st.Strs)) {
			return false
		}
		if x.Type == TypeString {
			st.Strs[i] = StrValue(x)
			return true
		}
	case stArrayFloats:
		if uint64(i) >= uint64(len(st.Floats)) {
			return false
		}
		if x.Type == TypeFloat {
			st.Floats[i] = x.FloatVal()
			return true
		}
	case stArrayBools:
		if uint64(i) >= uint64(len(st.Bools)) {
			return false
		}
		if x.Type == TypeBool {
			st.Bools[i] = x.IntVal != 0
			return true
		}
	case stArrayTyped:
		if uint64(i) >= uint64(st.TypedOps.lenFn()) {
			return false
		}
	case stArrayVals:
		if uint64(i) >= uint64(len(st.Vals)) {
			return false
		}
		st.Vals[i] = x
		return true
	default:
		return false
	}
	st.promoteToVals()
	st.Vals[i] = x
	return true
}

func STArrayPop(arr Value) (Value, bool) {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayInt32s:
		if n := len(st.Ints32); n > 0 {
			v := st.Ints32[n-1]
			st.Ints32 = st.Ints32[:n-1]
			return Int(int64(v)), true
		}
	case stArrayInts:
		if n := len(st.Ints); n > 0 {
			v := st.Ints[n-1]
			st.Ints = st.Ints[:n-1]
			return Int(v), true
		}
	case stArrayStrs:
		if n := len(st.Strs); n > 0 {
			v := st.Strs[n-1]
			st.Strs = st.Strs[:n-1]
			return Str(v), true
		}
	case stArrayFloats:
		if n := len(st.Floats); n > 0 {
			v := st.Floats[n-1]
			st.Floats = st.Floats[:n-1]
			return Float(v), true
		}
	case stArrayBools:
		if n := len(st.Bools); n > 0 {
			v := st.Bools[n-1]
			st.Bools = st.Bools[:n-1]
			return Bool(v), true
		}
	case stArrayTyped:
		return st.TypedOps.popFn()
	case stArrayVals:
		if n := len(st.Vals); n > 0 {
			v := st.Vals[n-1]
			st.Vals = st.Vals[:n-1]
			return v, true
		}
	}
	return Value{}, false
}

func STArrayPopIntMaybe(arr Value) struct {
	V0 int64
	V1 bool
} {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayInt32s {
			if n := len(st.Ints32); n > 0 {
				v := int64(st.Ints32[n-1])
				st.Ints32 = st.Ints32[:n-1]
				return struct {
					V0 int64
					V1 bool
				}{v, true}
			}
			return struct {
				V0 int64
				V1 bool
			}{0, false}
		}
		if st.Kind == stArrayInts {
			if n := len(st.Ints); n > 0 {
				v := st.Ints[n-1]
				st.Ints = st.Ints[:n-1]
				return struct {
					V0 int64
					V1 bool
				}{v, true}
			}
			return struct {
				V0 int64
				V1 bool
			}{0, false}
		}
	}
	v, ok := STArrayPop(arr)
	if !ok {
		return struct {
			V0 int64
			V1 bool
		}{0, false}
	}
	return struct {
		V0 int64
		V1 bool
	}{v.IntVal, true}
}

func STArrayPopFloatMaybe(arr Value) struct {
	V0 float64
	V1 bool
} {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayFloats {
			if n := len(st.Floats); n > 0 {
				v := st.Floats[n-1]
				st.Floats = st.Floats[:n-1]
				return struct {
					V0 float64
					V1 bool
				}{v, true}
			}
			return struct {
				V0 float64
				V1 bool
			}{0, false}
		}
	}
	v, ok := STArrayPop(arr)
	if !ok {
		return struct {
			V0 float64
			V1 bool
		}{0, false}
	}
	return struct {
		V0 float64
		V1 bool
	}{v.FloatVal(), true}
}

func STArrayPopValueMaybe(arr Value) struct {
	V0 Value
	V1 bool
} {
	v, ok := STArrayPop(arr)
	return struct {
		V0 Value
		V1 bool
	}{v, ok}
}

func STArrayShift(arr Value) (Value, bool) {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayInt32s:
		if len(st.Ints32) > 0 {
			v := st.Ints32[0]
			st.Ints32 = st.Ints32[1:]
			return Int(int64(v)), true
		}
	case stArrayInts:
		if len(st.Ints) > 0 {
			v := st.Ints[0]
			st.Ints = st.Ints[1:]
			return Int(v), true
		}
	case stArrayStrs:
		if len(st.Strs) > 0 {
			v := st.Strs[0]
			st.Strs = st.Strs[1:]
			return Str(v), true
		}
	case stArrayFloats:
		if len(st.Floats) > 0 {
			v := st.Floats[0]
			st.Floats = st.Floats[1:]
			return Float(v), true
		}
	case stArrayBools:
		if len(st.Bools) > 0 {
			v := st.Bools[0]
			st.Bools = st.Bools[1:]
			return Bool(v), true
		}
	case stArrayTyped:
		return st.TypedOps.shiftFn()
	case stArrayVals:
		if len(st.Vals) > 0 {
			v := st.Vals[0]
			st.Vals = st.Vals[1:]
			return v, true
		}
	}
	return Value{}, false
}

func STArrayUnshift(arr Value, x Value) int64 {
	st := asSTArray(arr)
	if st.Kind == stArrayEmpty {
		return STArrayPush(arr, x)
	}
	st.promoteToVals()
	st.Vals = append([]Value{x}, st.Vals...)
	return int64(len(st.Vals))
}

func STArrayUnshiftAll(xs Value, arr Value) int64 {
	st := asSTArray(arr)
	vals := ArrayValues(xs)
	if len(vals) == 0 {
		return int64(st.Len())
	}
	st.promoteToVals()
	out := make([]Value, 0, len(vals)+len(st.Vals))
	out = append(out, vals...)
	out = append(out, st.Vals...)
	st.Vals = out
	return int64(len(st.Vals))
}

func STArraySplice(start int64, count int64, xs Value, arr Value) Value {
	st := asSTArray(arr)
	clamp := func(n int64) (int64, int64) {
		s := start
		if s < 0 {
			s = n + s
			if s < 0 {
				s = 0
			}
		} else if s > n {
			s = n
		}
		c := count
		if c < 0 {
			c = 0
		}
		if s+c > n {
			c = n - s
		}
		return s, c
	}
	// Keep integer STArrays unboxed when inserting integer arrays or empty arrays.
	if st.Kind == stArrayInt32s || st.Kind == stArrayInts {
		xsEmpty := ArrayLength(xs) == 0
		if xsEmpty || xs.Type == TypeInt32Array || xs.Type == TypeIntArray {
			if st.Kind == stArrayInt32s {
				canStay32 := xsEmpty || xs.Type == TypeInt32Array
				var ins64 []int64
				if !canStay32 && xs.Type == TypeIntArray {
					ins64 = Int64Slice(xs)
					canStay32 = true
					for _, v := range ins64 {
						if int64(int32(v)) != v {
							canStay32 = false
							break
						}
					}
				}
				if canStay32 {
					n := int64(len(st.Ints32))
					s, c := clamp(n)
					removed := make([]int32, c)
					copy(removed, st.Ints32[s:s+c])
					var insLen int
					var ins32 []int32
					if xs.Type == TypeInt32Array {
						ins32 = Int32Slice(xs)
						insLen = len(ins32)
					} else if xs.Type == TypeIntArray {
						insLen = len(ins64)
					}
					newLen := int(n-c) + insLen
					if newLen <= cap(st.Ints32) {
						tailLen := int(n - s - c)
						st.Ints32 = st.Ints32[:newLen]
						if tailLen > 0 && int(s)+insLen != int(s+c) {
							copy(st.Ints32[int(s)+insLen:], st.Ints32[int(s+c):int(n)])
						}
						if xs.Type == TypeInt32Array {
							copy(st.Ints32[s:], ins32)
						} else {
							for i, v := range ins64 {
								st.Ints32[int(s)+i] = int32(v)
							}
						}
					} else {
						newCap := cap(st.Ints32) * 2
						if newCap < newLen {
							newCap = newLen
						}
						newArr := make([]int32, newLen, newCap)
						copy(newArr, st.Ints32[:s])
						if xs.Type == TypeInt32Array {
							copy(newArr[s:], ins32)
						} else {
							for i, v := range ins64 {
								newArr[int(s)+i] = int32(v)
							}
						}
						copy(newArr[int(s)+insLen:], st.Ints32[s+c:])
						st.Ints32 = newArr
					}
					return Int32Array(removed)
				}
				st.promoteInt32ToInt64()
			}
			// st.Kind == stArrayInts
			n := int64(len(st.Ints))
			s, c := clamp(n)
			removed := make([]int64, c)
			copy(removed, st.Ints[s:s+c])
			var ins64 []int64
			var ins32 []int32
			var insLen int
			if xs.Type == TypeIntArray {
				ins64 = Int64Slice(xs)
				insLen = len(ins64)
			} else if xs.Type == TypeInt32Array {
				ins32 = Int32Slice(xs)
				insLen = len(ins32)
			}
			newLen := int(n-c) + insLen
			if newLen <= cap(st.Ints) {
				tailLen := int(n - s - c)
				st.Ints = st.Ints[:newLen]
				if tailLen > 0 && int(s)+insLen != int(s+c) {
					copy(st.Ints[int(s)+insLen:], st.Ints[int(s+c):int(n)])
				}
				if xs.Type == TypeIntArray {
					copy(st.Ints[s:], ins64)
				} else {
					for i, v := range ins32 {
						st.Ints[int(s)+i] = int64(v)
					}
				}
			} else {
				newCap := cap(st.Ints) * 2
				if newCap < newLen {
					newCap = newLen
				}
				newArr := make([]int64, newLen, newCap)
				copy(newArr, st.Ints[:s])
				if xs.Type == TypeIntArray {
					copy(newArr[s:], ins64)
				} else {
					for i, v := range ins32 {
						newArr[int(s)+i] = int64(v)
					}
				}
				copy(newArr[int(s)+insLen:], st.Ints[s+c:])
				st.Ints = newArr
			}
			return IntArray(removed)
		}
	}
	st.promoteToVals()
	n := int64(len(st.Vals))
	s, c := clamp(n)
	removed := make([]Value, c)
	copy(removed, st.Vals[s:s+c])
	ins := ArrayValues(xs)
	newArr := make([]Value, 0, int(n-c)+len(ins))
	newArr = append(newArr, st.Vals[:s]...)
	newArr = append(newArr, ins...)
	newArr = append(newArr, st.Vals[s+c:]...)
	st.Vals = newArr
	return Array(removed)
}
