package gopurs_runtime

import (
	"bytes"
	"encoding/binary"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"unsafe"
)

type arrayBox1 struct {
	hdr   []Value
	elems [1]Value
}

type arrayBox2 struct {
	hdr   []Value
	elems [2]Value
}

type arrayBox3 struct {
	hdr   []Value
	elems [3]Value
}

type arrayBox4 struct {
	hdr   []Value
	elems [4]Value
}

func Array1(a Value) Value {
	box := new(arrayBox1)
	box.elems[0] = a
	box.hdr = box.elems[:]
	return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&box.hdr)}
}

func Array2(a, b Value) Value {
	box := new(arrayBox2)
	box.elems[0] = a
	box.elems[1] = b
	box.hdr = box.elems[:]
	return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&box.hdr)}
}

func Array3(a, b, c Value) Value {
	box := new(arrayBox3)
	box.elems[0] = a
	box.elems[1] = b
	box.elems[2] = c
	box.hdr = box.elems[:]
	return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&box.hdr)}
}

func Array4(a, b, c, d Value) Value {
	box := new(arrayBox4)
	box.elems[0] = a
	box.elems[1] = b
	box.elems[2] = c
	box.elems[3] = d
	box.hdr = box.elems[:]
	return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&box.hdr)}
}

func Array(v []Value) Value {
	if len(v) == 0 {
		return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&emptyValueSlice)}
	}
	ptr := new([]Value)
	*ptr = v
	return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(ptr)}
}

func ByteArray(v []byte) Value {
	if len(v) == 0 {
		return Value{Type: TypeByteArray, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyByteSlice)}
	}
	return Value{Type: TypeByteArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

func Int32Array(v []int32) Value {
	if len(v) == 0 {
		return Value{Type: TypeInt32Array, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyInt32Slice)}
	}
	return Value{Type: TypeInt32Array, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

func StringArray(v []string) Value {
	if len(v) == 0 {
		return Value{Type: TypeStringArray, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyStringSlice)}
	}
	return Value{Type: TypeStringArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

func FloatArray(v []float64) Value {
	if len(v) == 0 {
		return Value{Type: TypeFloatArray, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyFloat64Slice)}
	}
	return Value{Type: TypeFloatArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

// IntArrayRaw boxes an owned []int64 slice directly as TypeIntArray in O(1)
// without scanning or reallocating to int32.
func IntArrayRaw(v []int64) Value {
	if len(v) == 0 {
		return Value{Type: TypeIntArray, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyInt64Slice)}
	}
	return Value{Type: TypeIntArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

func UnaryFunc(v Value) (func(Value) Value, bool) {
	if v.Type == TypeFunc {
		return *(*func(Value) Value)(unsafe.Pointer(&v.UnsafePtr)), true
	}
	return nil, false
}

// IntArray boxes an owned []int64 slice directly as TypeIntArray in O(1)
// without compacting to TypeInt32Array, preventing O(N) compaction/widening
// ping-pong across BoxRec/UnboxRec and BorrowIntArray boundaries.
func IntArray(v []int64) Value {
	if len(v) == 0 {
		return Value{Type: TypeIntArray, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyInt64Slice)}
	}
	return Value{Type: TypeIntArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

// Int64Array boxes an owned []int64 slice directly as TypeIntArray without
// reallocating or compacting to int32, keeping subsequent BorrowIntArray calls
// zero-copy.
func Int64Array(v []int64) Value {
	if len(v) == 0 {
		return Value{Type: TypeIntArray, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyInt64Slice)}
	}
	return Value{Type: TypeIntArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

func EqualByteArray(a, b []byte) bool {
	return bytes.Equal(a, b)
}

func EqualInt32Array(a, b []int32) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	return bytes.Equal(
		unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(a))), len(a)*4),
		unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(b))), len(b)*4),
	)
}

func EqualIntArray(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	return bytes.Equal(
		unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(a))), len(a)*8),
		unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(b))), len(b)*8),
	)
}

func EqualIntArrayWithValue(native []int64, boxed Value) bool {
	switch boxed.Type {
	case TypeByteArray:
		rhs := ByteSlice(boxed)
		if len(native) != len(rhs) {
			return false
		}
		for i, v := range rhs {
			if native[i] != int64(v) {
				return false
			}
		}
		return true
	case TypeInt32Array:
		rhs := Int32Slice(boxed)
		if len(native) != len(rhs) {
			return false
		}
		for i, v := range rhs {
			if native[i] != int64(v) {
				return false
			}
		}
		return true
	case TypeIntArray:
		return EqualIntArray(native, Int64Slice(boxed))
	default:
		rhs := ValueSlice(boxed)
		if len(native) != len(rhs) {
			return false
		}
		for i, v := range rhs {
			if native[i] != v.IntVal {
				return false
			}
		}
		return true
	}
}

func EqualIntArrayValues(left, right Value) bool {
	switch left.Type {
	case TypeByteArray:
		lhs := ByteSlice(left)
		switch right.Type {
		case TypeByteArray:
			return bytes.Equal(lhs, ByteSlice(right))
		case TypeInt32Array:
			rhs := Int32Slice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range lhs {
				if int32(v) != rhs[i] {
					return false
				}
			}
			return true
		case TypeIntArray:
			rhs := Int64Slice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range lhs {
				if int64(v) != rhs[i] {
					return false
				}
			}
			return true
		default:
			rhs := ValueSlice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range lhs {
				if int64(v) != rhs[i].IntVal {
					return false
				}
			}
			return true
		}
	case TypeInt32Array:
		lhs := Int32Slice(left)
		switch right.Type {
		case TypeByteArray:
			rhs := ByteSlice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range lhs {
				if v != int32(rhs[i]) {
					return false
				}
			}
			return true
		case TypeInt32Array:
			return EqualInt32Array(lhs, Int32Slice(right))
		case TypeIntArray:
			rhs := Int64Slice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range lhs {
				if int64(v) != rhs[i] {
					return false
				}
			}
			return true
		default:
			rhs := ValueSlice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range lhs {
				if int64(v) != rhs[i].IntVal {
					return false
				}
			}
			return true
		}
	case TypeIntArray:
		return EqualIntArrayWithValue(Int64Slice(left), right)
	default:
		lhs := ValueSlice(left)
		switch right.Type {
		case TypeByteArray:
			rhs := ByteSlice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range rhs {
				if lhs[i].IntVal != int64(v) {
					return false
				}
			}
			return true
		case TypeInt32Array:
			rhs := Int32Slice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range rhs {
				if lhs[i].IntVal != int64(v) {
					return false
				}
			}
			return true
		case TypeIntArray:
			rhs := Int64Slice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i, v := range rhs {
				if lhs[i].IntVal != v {
					return false
				}
			}
			return true
		default:
			rhs := ValueSlice(right)
			if len(lhs) != len(rhs) {
				return false
			}
			for i := range lhs {
				if lhs[i].IntVal != rhs[i].IntVal {
					return false
				}
			}
			return true
		}
	}
}

func EqualStrArrayWithValue(native []string, boxed Value) bool {
	if boxed.Type == TypeStringArray {
		return slices.Equal(native, StringSlice(boxed))
	}
	rhs := ValueSlice(boxed)
	if len(native) != len(rhs) {
		return false
	}
	for i, v := range rhs {
		if native[i] != StrValue(v) {
			return false
		}
	}
	return true
}

func EqualStrArrayValues(left, right Value) bool {
	if left.Type == TypeStringArray {
		return EqualStrArrayWithValue(StringSlice(left), right)
	}
	if right.Type == TypeStringArray {
		return EqualStrArrayWithValue(StringSlice(right), left)
	}
	lhs := ValueSlice(left)
	rhs := ValueSlice(right)
	if len(lhs) != len(rhs) {
		return false
	}
	for i := range lhs {
		if StrValue(lhs[i]) != StrValue(rhs[i]) {
			return false
		}
	}
	return true
}

func EqualFloatArrayWithValue(native []float64, boxed Value) bool {
	if boxed.Type == TypeFloatArray {
		rhs := Float64Slice(boxed)
		if len(native) != len(rhs) {
			return false
		}
		for i, v := range native {
			if v != rhs[i] {
				return false
			}
		}
		return true
	}
	rhs := ValueSlice(boxed)
	if len(native) != len(rhs) {
		return false
	}
	for i, v := range rhs {
		if native[i] != v.FloatVal() {
			return false
		}
	}
	return true
}

func EqualFloatArrayValues(left, right Value) bool {
	if left.Type == TypeFloatArray {
		return EqualFloatArrayWithValue(Float64Slice(left), right)
	}
	if right.Type == TypeFloatArray {
		return EqualFloatArrayWithValue(Float64Slice(right), left)
	}
	lhs := ValueSlice(left)
	rhs := ValueSlice(right)
	if len(lhs) != len(rhs) {
		return false
	}
	for i := range lhs {
		if lhs[i].FloatVal() != rhs[i].FloatVal() {
			return false
		}
	}
	return true
}

var (
	EqualStrArrayFunc   = Func2(func(a, b Value) Value { return Bool(EqualStrArrayValues(a, b)) })
	EqualIntArrayFunc   = Func2(func(a, b Value) Value { return Bool(EqualIntArrayValues(a, b)) })
	EqualFloatArrayFunc = Func2(func(a, b Value) Value { return Bool(EqualFloatArrayValues(a, b)) })
)

func EqualArrayFunc(eqFn Value) Value {
	return Func2(func(a, b Value) Value { return Bool(EqualArrayWith(eqFn, a, b)) })
}

// EqualArrayWith compares two arrays using eqFn without allocating intermediate
// []Value slices for homogeneous unboxed arrays (string, int32, int64, float64).
func EqualArrayWith(eqFn, left, right Value) bool {
	if left.Type == TypeStringArray && right.Type == TypeStringArray {
		lhs := StringSlice(left)
		rhs := StringSlice(right)
		if len(lhs) != len(rhs) {
			return false
		}
		for i := range lhs {
			if !Apply2(eqFn, Str(lhs[i]), Str(rhs[i])).BoolVal() {
				return false
			}
		}
		return true
	}
	if left.Type == TypeArray && right.Type == TypeArray {
		lhs := ArrayValues(left)
		rhs := ArrayValues(right)
		if len(lhs) != len(rhs) {
			return false
		}
		for i := range lhs {
			if !Apply2(eqFn, lhs[i], rhs[i]).BoolVal() {
				return false
			}
		}
		return true
	}
	if left.Type == TypeByteArray && right.Type == TypeByteArray {
		lhs := ByteSlice(left)
		rhs := ByteSlice(right)
		if len(lhs) != len(rhs) {
			return false
		}
		for i := range lhs {
			if !Apply2(eqFn, Int(int64(lhs[i])), Int(int64(rhs[i]))).BoolVal() {
				return false
			}
		}
		return true
	}
	if left.Type == TypeInt32Array && right.Type == TypeInt32Array {
		lhs := Int32Slice(left)
		rhs := Int32Slice(right)
		if len(lhs) != len(rhs) {
			return false
		}
		for i := range lhs {
			if !Apply2(eqFn, Int(int64(lhs[i])), Int(int64(rhs[i]))).BoolVal() {
				return false
			}
		}
		return true
	}
	if left.Type == TypeIntArray && right.Type == TypeIntArray {
		lhs := Int64Slice(left)
		rhs := Int64Slice(right)
		if len(lhs) != len(rhs) {
			return false
		}
		for i := range lhs {
			if !Apply2(eqFn, Int(lhs[i]), Int(rhs[i])).BoolVal() {
				return false
			}
		}
		return true
	}
	if left.Type == TypeFloatArray && right.Type == TypeFloatArray {
		lhs := Float64Slice(left)
		rhs := Float64Slice(right)
		if len(lhs) != len(rhs) {
			return false
		}
		for i := range lhs {
			if !Apply2(eqFn, Float(lhs[i]), Float(rhs[i])).BoolVal() {
				return false
			}
		}
		return true
	}
	n := ArrayLength(left)
	if n != ArrayLength(right) {
		return false
	}
	if n == 0 {
		return true
	}
	lhs := ArrayValues(left)
	rhs := ArrayValues(right)
	for i := range lhs {
		if !Apply2(eqFn, lhs[i], rhs[i]).BoolVal() {
			return false
		}
	}
	return true
}

// ConcatArrayPair concatenates two arrays while preserving homogeneous unboxed
// representations (string, int32, int64, float64) and returning in O(1) when
// either operand is empty.
func ConcatArrayPair(left, right Value) Value {
	ln := ArrayLength(left)
	if ln == 0 {
		return right
	}
	rn := ArrayLength(right)
	if rn == 0 {
		return left
	}
	if left.Type == TypeStringArray && right.Type == TypeStringArray {
		ls := StringSlice(left)
		rs := StringSlice(right)
		out := make([]string, len(ls)+len(rs))
		copy(out, ls)
		copy(out[len(ls):], rs)
		return StringArray(out)
	}
	if left.Type == TypeByteArray && right.Type == TypeByteArray {
		ls := ByteSlice(left)
		rs := ByteSlice(right)
		out := make([]byte, len(ls)+len(rs))
		copy(out, ls)
		copy(out[len(ls):], rs)
		return ByteArray(out)
	}
	if left.Type == TypeInt32Array && right.Type == TypeInt32Array {
		ls := Int32Slice(left)
		rs := Int32Slice(right)
		out := make([]int32, len(ls)+len(rs))
		copy(out, ls)
		copy(out[len(ls):], rs)
		return Int32Array(out)
	}
	if left.Type == TypeIntArray && right.Type == TypeIntArray {
		ls := Int64Slice(left)
		rs := Int64Slice(right)
		out := make([]int64, len(ls)+len(rs))
		copy(out, ls)
		copy(out[len(ls):], rs)
		return IntArray(out)
	}
	if left.Type == TypeFloatArray && right.Type == TypeFloatArray {
		ls := Float64Slice(left)
		rs := Float64Slice(right)
		out := make([]float64, len(ls)+len(rs))
		copy(out, ls)
		copy(out[len(ls):], rs)
		return FloatArray(out)
	}
	ls := ArrayValues(left)
	rs := ArrayValues(right)
	out := make([]Value, len(ls)+len(rs))
	copy(out, ls)
	copy(out[len(ls):], rs)
	return Array(out)
}

func ArrayValues(arr Value) []Value {
	if arr.Type == TypeArray {
		if arr.UnsafePtr == nil {
			return nil
		}
		return *(*[]Value)(arr.UnsafePtr)
	}
	return arrayValuesSlow(arr)
}

//go:noinline
func arrayValuesSlow(arr Value) []Value {
	if arr.UnsafePtr == nil {
		return nil
	}
	if arr.Type == TypeTypedArray {
		return (*(*typedArrayOps)(arr.UnsafePtr)).vals()
	}
	if arr.Type == TypeByteArray {
		src := ByteSlice(arr)
		out := make([]Value, len(src))
		for i, v := range src {
			out[i] = Int(int64(v))
		}
		return out
	}
	if arr.Type == TypeInt32Array {
		src := Int32Slice(arr)
		out := make([]Value, len(src))
		for i, v := range src {
			out[i] = Int(int64(v))
		}
		return out
	}
	if arr.Type == TypeStringArray {
		src := StringSlice(arr)
		out := make([]Value, len(src))
		for i, v := range src {
			out[i] = Str(v)
		}
		return out
	}
	if arr.Type == TypeFloatArray {
		src := Float64Slice(arr)
		out := make([]Value, len(src))
		for i, v := range src {
			out[i] = Float(v)
		}
		return out
	}
	if arr.Type == TypeIntArray {
		src := Int64Slice(arr)
		out := make([]Value, len(src))
		for i, v := range src {
			out[i] = Int(v)
		}
		return out
	}
	return *(*[]Value)(arr.UnsafePtr)
}

func UnboxFloatArray(arr Value) []float64 {
	if arr.Type == TypeFloatArray {
		if arr.UnsafePtr == nil {
			return make([]float64, 0)
		}
		src := Float64Slice(arr)
		out := make([]float64, len(src))
		copy(out, src)
		return out
	}
	src := ArrayValues(arr)
	out := make([]float64, len(src))
	for i, v := range src {
		out[i] = v.FloatVal()
	}
	return out
}

func UnboxStringArray(arr Value) []string {
	if arr.Type == TypeStringArray {
		if arr.UnsafePtr == nil {
			return make([]string, 0)
		}
		src := StringSlice(arr)
		out := make([]string, len(src))
		copy(out, src)
		return out
	}
	src := ArrayValues(arr)
	out := make([]string, len(src))
	for i, v := range src {
		out[i] = StrValue(v)
	}
	return out
}

var widenInt32ToInt64Hook func(dst []int64, src []int32)

var fillInt64Hook func(dst []int64, val int64)

func fillInt64Runtime(dst []int64, val int64) {
	if fillInt64Hook != nil && len(dst) >= 16 {
		fillInt64Hook(dst, val)
		return
	}
	if len(dst) == 0 {
		return
	}
	dst[0] = val
	for bp := 1; bp < len(dst); bp *= 2 {
		copy(dst[bp:], dst[:bp])
	}
}

func fillInt32Runtime(dst []int32, val int32) {
	n := len(dst)
	if n == 0 {
		return
	}
	if fillInt64Hook != nil && n >= 32 {
		u := uint64(uint32(val))
		pair := int64(u | (u << 32))
		pairs := unsafe.Slice((*int64)(unsafe.Pointer(unsafe.SliceData(dst))), n>>1)
		fillInt64Hook(pairs, pair)
		if n&1 != 0 {
			dst[n-1] = val
		}
		return
	}
	dst[0] = val
	for bp := 1; bp < n; bp *= 2 {
		copy(dst[bp:], dst[:bp])
	}
}

func fillByteRuntime(dst []byte, val byte) {
	n := len(dst)
	if n == 0 {
		return
	}
	dst[0] = val
	for bp := 1; bp < n; bp *= 2 {
		copy(dst[bp:], dst[:bp])
	}
}

func widenByteToInt64Runtime(dst []int64, src []byte) {
	n := len(src)
	i := 0
	for ; i+8 <= n; i += 8 {
		u := binary.LittleEndian.Uint64(src[i : i+8])
		d := dst[i : i+8 : i+8]
		d[0] = int64(u & 0xff)
		d[1] = int64((u >> 8) & 0xff)
		d[2] = int64((u >> 16) & 0xff)
		d[3] = int64((u >> 24) & 0xff)
		d[4] = int64((u >> 32) & 0xff)
		d[5] = int64((u >> 40) & 0xff)
		d[6] = int64((u >> 48) & 0xff)
		d[7] = int64(u >> 56)
	}
	for ; i < n; i++ {
		dst[i] = int64(src[i])
	}
}

// ArraySliceValue implements Data.Array.slice on boxed Value arrays while
// preserving compact representations (TypeByteArray, TypeInt32Array,
// TypeIntArray, TypeStringArray, TypeFloatArray) with exact ECMAScript bounds.
func ArraySliceValue(start, end int64, arr Value) Value {
	n := ArrayLength(arr)
	s, e := normalizeSliceBounds(n, start, end)
	if s >= e {
		if arr.Type == TypeByteArray {
			return ByteArray(nil)
		}
		return Array(nil)
	}
	switch arr.Type {
	case TypeByteArray:
		src := ByteSlice(arr)
		out := make([]byte, e-s)
		copy(out, src[s:e])
		return ByteArray(out)
	case TypeInt32Array:
		src := Int32Slice(arr)
		out := make([]int32, e-s)
		copy(out, src[s:e])
		return Int32Array(out)
	case TypeIntArray:
		src := Int64Slice(arr)
		out := make([]int64, e-s)
		copy(out, src[s:e])
		return IntArrayRaw(out)
	case TypeStringArray:
		src := StringSlice(arr)
		out := make([]string, e-s)
		copy(out, src[s:e])
		return StringArray(out)
	case TypeFloatArray:
		src := Float64Slice(arr)
		out := make([]float64, e-s)
		copy(out, src[s:e])
		return FloatArray(out)
	default:
		src := ArrayValues(arr)
		out := make([]Value, e-s)
		copy(out, src[s:e])
		return Array(out)
	}
}

// AllByte reports whether every element of xs lies in [0, 255].
func AllByte(xs []int64) bool {
	n := len(xs)
	i := 0
	for ; i+4 <= n; i += 4 {
		c := xs[i : i+4 : i+4]
		if uint64(c[0]|c[1]|c[2]|c[3]) > 255 {
			return false
		}
	}
	for ; i < n; i++ {
		if uint64(xs[i]) > 255 {
			return false
		}
	}
	return true
}

func widenInt32ToInt64Runtime(dst []int64, src []int32) {
	if widenInt32ToInt64Hook != nil && len(src) >= 16 {
		widenInt32ToInt64Hook(dst, src)
		return
	}
	for i, v := range src {
		dst[i] = int64(v)
	}
}

// EmptySlice returns a typed nil slice without raw type strings in generated Go.
func EmptySlice[T any]() []T {
	return nil
}

// CopySlice returns a freshly allocated snapshot copy of xs.
func CopySlice[T any](xs []T) []T {
	if len(xs) == 0 {
		return []T{}
	}
	out := make([]T, len(xs))
	copy(out, xs)
	return out
}

// CopySliceExtra returns a freshly allocated copy of xs with extra spare capacity
// so an immediate append/push avoids a second reallocation and copy.
func CopySliceExtra[T any](xs []T, extra int) []T {
	if extra < 0 {
		extra = 0
	}
	n := len(xs)
	if n == 0 && extra == 0 {
		return []T{}
	}
	out := make([]T, n, n+extra)
	copy(out, xs)
	return out
}

// UnsafeThawSlice returns a capacity-clamped view of xs in O(1) so in-place
// element updates share backing storage while appends allocate safely.
func UnsafeThawSlice[T any](xs []T) []T {
	return xs[:len(xs):len(xs)]
}

// MakeSliceCap returns an empty typed slice with pre-allocated capacity n (clamped to >= 0).
func MakeSliceCap[T any](n int64) []T {
	if n <= 0 {
		return []T{}
	}
	return make([]T, 0, int(n))
}

// Zero returns the zero value of T.
func Zero[T any]() (z T) {
	return
}

// UnboxIntArraySlice widens a bounded subslice of any integer/boxed array directly
// into a single []int64 slice without allocating an intermediate sliced Value array.
func UnboxIntArraySlice(start, end int64, arr Value) []int64 {
	n := ArrayLength(arr)
	s, e := normalizeSliceBounds(n, start, end)
	if s >= e {
		return make([]int64, 0)
	}
	out := make([]int64, e-s)
	switch arr.Type {
	case TypeByteArray:
		widenByteToInt64Runtime(out, ByteSlice(arr)[s:e])
	case TypeInt32Array:
		widenInt32ToInt64Runtime(out, Int32Slice(arr)[s:e])
	case TypeIntArray:
		copy(out, Int64Slice(arr)[s:e])
	default:
		src := ValueSlice(arr)[s:e]
		for i, v := range src {
			out[i] = v.IntVal
		}
	}
	return out
}

func UnboxIntArray(arr Value) []int64 {
	if arr.Type == TypeByteArray {
		if arr.UnsafePtr == nil {
			return make([]int64, 0)
		}
		src := ByteSlice(arr)
		out := make([]int64, len(src))
		widenByteToInt64Runtime(out, src)
		return out
	}
	if arr.Type == TypeInt32Array {
		if arr.UnsafePtr == nil {
			return make([]int64, 0)
		}
		src := Int32Slice(arr)
		out := make([]int64, len(src))
		widenInt32ToInt64Runtime(out, src)
		return out
	}
	if arr.Type == TypeIntArray {
		if arr.UnsafePtr == nil {
			return make([]int64, 0)
		}
		src := Int64Slice(arr)
		out := make([]int64, len(src))
		copy(out, src)
		return out
	}
	src := ValueSlice(arr)
	out := make([]int64, len(src))
	for i, v := range src {
		out[i] = v.IntVal
	}
	return out
}

// BorrowIntArray returns a read-only []int64 view for pure PureScript workers
// without copying when the boxed value already holds a []int64 backing slice.
func BorrowIntArray(arr Value) []int64 {
	if arr.Type == TypeIntArray {
		if arr.IntVal <= 0 || arr.UnsafePtr == nil {
			return emptyInt64Slice
		}
		return unsafe.Slice((*int64)(arr.UnsafePtr), int(arr.IntVal))
	}
	if (arr.Type == TypeInt32Array || arr.Type == TypeByteArray) && arr.IntVal <= 0 {
		return emptyInt64Slice
	}
	return UnboxIntArray(arr)
}

func BorrowByteSlice(arr Value) ([]byte, bool) {
	if arr.Type == TypeByteArray {
		if arr.IntVal <= 0 || arr.UnsafePtr == nil {
			return nil, true
		}
		return unsafe.Slice((*byte)(arr.UnsafePtr), int(arr.IntVal)), true
	}
	return nil, false
}

func BorrowInt32Slice(arr Value) ([]int32, bool) {
	if arr.Type == TypeInt32Array {
		if arr.IntVal <= 0 || arr.UnsafePtr == nil {
			return nil, true
		}
		return unsafe.Slice((*int32)(arr.UnsafePtr), int(arr.IntVal)), true
	}
	return nil, false
}

func BorrowInt64Slice(arr Value) ([]int64, bool) {
	if arr.Type == TypeIntArray {
		if arr.IntVal <= 0 || arr.UnsafePtr == nil {
			return nil, true
		}
		return unsafe.Slice((*int64)(arr.UnsafePtr), int(arr.IntVal)), true
	}
	return nil, false
}

func (v Value) PtrVal() any {
	return *(*any)(v.UnsafePtr)
}

func (v Value) BoolVal() bool {
	return v.IntVal != 0
}

func (v Value) AnyVal() any {
	switch v.Type {
	case TypeInt:
		return v.IntVal
	case TypeFloat:
		return math.Float64frombits(uint64(v.IntVal))
	case TypeString:
		return StrValue(v)
	case TypeBool:
		return v.IntVal != 0
	case TypeBytes:
		return BytesValue(v)
	case TypeArray:
		return ValueSlice(v)
	case TypeIntArray, TypeInt32Array, TypeByteArray, TypeStringArray, TypeFloatArray, TypeTypedArray:
		return ArrayValues(v)
	case TypeRecord:
		return *(*map[string]Value)(v.UnsafePtr)
	case TypeAny:
		return v.PtrVal()
	case TypeSTArray:
		return (*STArray)(v.UnsafePtr)
	case TypeObject:
		if v.UnsafePtr == nil {
			return map[string]Value{}
		}
		return *(*map[string]Value)(v.UnsafePtr)
	case TypeObjectTable:
		return AsObjectMap(v)
	case TypeOrdMap, TypeOrdMapTinyStrInt, TypeOrdMapStrTree:
		return AsOrdMap(v)
	case TypeLazy:
		return (*LazyCell)(v.UnsafePtr)
	case TypeLazyStep:
		return (*LazyStepCell)(v.UnsafePtr)
	case TypeLazyInt, TypeLazyFloat, TypeLazyBool, TypeLazyString:
		return v
	case TypeConstructor:
		return v
	default:
		if (v.Type >= TypeRecord0 && v.Type <= TypeRecordData) || v.Type == TypeRecord2Int32 {
			return RecordToMap(v)
		}
		if (v.Type >= TypeFunc && v.Type <= TypeFunc5) || (v.Type >= TypeFunc6 && v.Type <= TypeFunc11) || v.Type == TypeCountedIntIter || v.Type == TypeIntAddFunc || v.Type == TypeIntFnChain || v.Type == TypeFuncCapInt {
			return v
		}
		if v.UnsafePtr != nil {
			return v
		}
		return nil
	}
}

var valueStackPool = sync.Pool{
	New: func() any {
		s := make([]Value, 0, 512)
		return &s
	},
}

// GrowValueStack grows a function-local LIFO Value stack using a pooled
// backing slice when its inline stack buffer overflows.
//
//go:noinline
func GrowValueStack(cur []Value, pooled **[]Value, elem Value) []Value {
	n := len(cur)
	if *pooled == nil {
		p := valueStackPool.Get().(*[]Value)
		buf := *p
		if cap(buf) < n+1 {
			newCap := cap(buf) * 2
			if newCap < n+1 {
				newCap = n + 1
			}
			buf = make([]Value, 0, newCap)
		}
		dst := append(buf[:0], cur...)
		dst = append(dst, elem)
		*p = dst
		*pooled = p
		return dst
	}
	newCap := cap(cur) * 2
	if newCap < n+1 {
		newCap = n + 1
	}
	dst := make([]Value, n+1, newCap)
	copy(dst, cur)
	dst[n] = elem
	**pooled = dst
	return dst
}

// PutValueStack clears any retained Value slots and returns the pooled slice.
//
//go:noinline
func PutValueStack(p *[]Value) {
	if p == nil {
		return
	}
	s := *p
	if cap(s) <= 65536 {
		full := s[:cap(s)]
		clear(full)
		*p = full[:0]
		valueStackPool.Put(p)
	}
}

func ArrayAccess(arr Value, index int) Value {
	if arr.Type == TypeArray {
		return (*(*[]Value)(arr.UnsafePtr))[index]
	}
	return arrayAccessSlow(arr, index)
}

//go:noinline
func arrayAccessSlow(arr Value, index int) Value {
	switch arr.Type {
	case TypeByteArray:
		return Int(int64(ByteSlice(arr)[index]))
	case TypeInt32Array:
		return Int(int64(Int32Slice(arr)[index]))
	case TypeIntArray:
		return Int(Int64Slice(arr)[index])
	case TypeStringArray:
		return Str(StringSlice(arr)[index])
	case TypeFloatArray:
		return Float(Float64Slice(arr)[index])
	case TypeTypedArray:
		return (*(*typedArrayOps)(arr.UnsafePtr)).get(index)
	default:
		return ValueSlice(arr)[index]
	}
}

func ArrayAccessInt(arr Value, index int) int64 {
	if arr.Type == TypeIntArray {
		return unsafe.Slice((*int64)(arr.UnsafePtr), int(arr.IntVal))[index]
	}
	return arrayAccessIntSlow(arr, index)
}

//go:noinline
func arrayAccessIntSlow(arr Value, index int) int64 {
	switch arr.Type {
	case TypeByteArray:
		return int64(ByteSlice(arr)[index])
	case TypeInt32Array:
		return int64(Int32Slice(arr)[index])
	case TypeArray:
		return (*(*[]Value)(arr.UnsafePtr))[index].IntVal
	case TypeTypedArray:
		return (*(*typedArrayOps)(arr.UnsafePtr)).get(index).IntVal
	default:
		return ValueSlice(arr)[index].IntVal
	}
}

func ArrayAccessFloat(arr Value, index int) float64 {
	if arr.Type == TypeFloatArray {
		return unsafe.Slice((*float64)(arr.UnsafePtr), int(arr.IntVal))[index]
	}
	return arrayAccessFloatSlow(arr, index)
}

//go:noinline
func arrayAccessFloatSlow(arr Value, index int) float64 {
	switch arr.Type {
	case TypeArray:
		return (*(*[]Value)(arr.UnsafePtr))[index].FloatVal()
	case TypeTypedArray:
		return (*(*typedArrayOps)(arr.UnsafePtr)).get(index).FloatVal()
	default:
		return ValueSlice(arr)[index].FloatVal()
	}
}

func ArrayAccessString(arr Value, index int) string {
	if arr.Type == TypeStringArray {
		return unsafe.Slice((*string)(arr.UnsafePtr), int(arr.IntVal))[index]
	}
	return arrayAccessStringSlow(arr, index)
}

//go:noinline
func arrayAccessStringSlow(arr Value, index int) string {
	switch arr.Type {
	case TypeArray:
		return StrValue((*(*[]Value)(arr.UnsafePtr))[index])
	case TypeTypedArray:
		return StrValue((*(*typedArrayOps)(arr.UnsafePtr)).get(index))
	default:
		return StrValue(ValueSlice(arr)[index])
	}
}

func ArrayLength(arr Value) int {
	if arr.Type == TypeArray {
		if arr.UnsafePtr == nil {
			return 0
		}
		return len(*(*[]Value)(arr.UnsafePtr))
	}
	return int(arr.IntVal)
}

//go:noinline
func SumIntArraySlow(input Value, result int64) int64 {
	if input.Type == TypeByteArray {
		items := ByteSlice(input)
		var acc int64
		for _, v := range items {
			acc += int64(v)
		}
		return int64(int32(result + acc))
	}
	if input.Type == TypeIntArray {
		items := Int64Slice(input)
		if len(items) < 8 {
			for _, v := range items {
				result = IntAdd(result, v)
			}
			return result
		}
		var a0, a1, a2, a3, a4, a5, a6, a7 int64
		i := 0
		for ; i <= len(items)-8; i += 8 {
			c := items[i : i+8]
			a0 += c[0]
			a1 += c[1]
			a2 += c[2]
			a3 += c[3]
			a4 += c[4]
			a5 += c[5]
			a6 += c[6]
			a7 += c[7]
		}
		for ; i < len(items); i++ {
			a0 += items[i]
		}
		return int64(int32((((result + a0) + (a1 + a2)) + ((a3 + a4) + (a5 + a6))) + a7))
	}
	items := ValueSlice(input)
	if len(items) < 8 {
		for _, v := range items {
			result = IntAdd(result, v.IntVal)
		}
		return result
	}
	var a0, a1, a2, a3, a4, a5, a6, a7 int64
	i := 0
	for ; i <= len(items)-8; i += 8 {
		c := items[i : i+8]
		a0 += c[0].IntVal
		a1 += c[1].IntVal
		a2 += c[2].IntVal
		a3 += c[3].IntVal
		a4 += c[4].IntVal
		a5 += c[5].IntVal
		a6 += c[6].IntVal
		a7 += c[7].IntVal
	}
	for ; i < len(items); i++ {
		a0 += items[i].IntVal
	}
	return int64(int32((((result + a0) + (a1 + a2)) + ((a3 + a4) + (a5 + a6))) + a7))
}

// ============================================================================
// Zero-Copy Borrowed String/Float Arrays & Fast Exact Int/Number Parsers
// ============================================================================

func BorrowStringArray(arr Value) []string {
	if arr.Type == TypeStringArray {
		if arr.UnsafePtr == nil {
			return make([]string, 0)
		}
		return StringSlice(arr)
	}
	return UnboxStringArray(arr)
}

func BorrowFloatArray(arr Value) []float64 {
	if arr.Type == TypeFloatArray {
		if arr.UnsafePtr == nil {
			return make([]float64, 0)
		}
		return Float64Slice(arr)
	}
	return UnboxFloatArray(arr)
}

func BoxStructPtrSlice[T any](arr []*T, tag int64) Value {
	boxed := make([]Value, len(arr))
	for i, v := range arr {
		boxed[i] = Value{Type: TypeConstructor, IntVal: tag, UnsafePtr: unsafe.Pointer(v)}
	}
	return Array(boxed)
}

func UnboxStructPtrSlice[T any](v Value) []*T {
	arr := ArrayValues(v)
	out := make([]*T, len(arr))
	for i, elem := range arr {
		out[i] = CoerceToStruct[T](elem)
	}
	return out
}

func BoxReboxedStructPtrSlice[Src any, Dst any](arr []*Src, tag int64, rebox func(*Src) *Dst) Value {
	boxed := make([]Value, len(arr))
	for i, v := range arr {
		boxed[i] = Value{Type: TypeConstructor, IntVal: tag, UnsafePtr: unsafe.Pointer(rebox(v))}
	}
	return Array(boxed)
}

func UnboxReboxedStructPtrSlice[Src any, Dst any](v Value, rebox func(*Src) *Dst) []*Dst {
	arr := ArrayValues(v)
	out := make([]*Dst, len(arr))
	for i, elem := range arr {
		out[i] = rebox(CoerceToStruct[Src](elem))
	}
	return out
}

func MapBoxSlice[T any](arr []T, fn func(T) Value) Value {
	boxed := make([]Value, len(arr))
	for i, v := range arr {
		boxed[i] = fn(v)
	}
	return Array(boxed)
}

// ArraySnocVal appends an already-boxed Value to a boxed array Value without
// unboxing or re-boxing the existing elements.
func ArraySnocVal(arrVal Value, elem Value) Value {
	src := ArrayValues(arrVal)
	n := len(src)
	out := make([]Value, n+1)
	copy(out, src)
	out[n] = elem
	return Array(out)
}

type typedArrayOps interface {
	get(i int) Value
	vals() []Value
	sliceCap(n int) Value
	ptr() unsafe.Pointer
}

type typedArrayBox[T any] struct {
	ops        typedArrayOps
	xs         []T
	boxElem    func(T) Value
	cachedVals atomic.Pointer[[]Value]
}

func (b *typedArrayBox[T]) get(i int) Value {
	return b.boxElem(b.xs[i])
}

func (b *typedArrayBox[T]) vals() []Value {
	if p := b.cachedVals.Load(); p != nil {
		return *p
	}
	out := make([]Value, len(b.xs))
	for i, v := range b.xs {
		out[i] = b.boxElem(v)
	}
	b.cachedVals.Store(&out)
	return out
}

func (b *typedArrayBox[T]) sliceCap(n int) Value {
	if n <= 0 {
		return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&emptyValueSlice)}
	}
	if n >= len(b.xs) {
		return Value{Type: TypeTypedArray, IntVal: int64(len(b.xs)), UnsafePtr: unsafe.Pointer(&b.ops)}
	}
	return BoxTypedSlice(b.xs[:n:n], b.boxElem)
}

func (b *typedArrayBox[T]) ptr() unsafe.Pointer {
	return unsafe.Pointer(unsafe.SliceData(b.xs))
}

func BoxTypedSlice[T any](xs []T, boxElem func(T) Value) Value {
	if len(xs) == 0 {
		return Value{Type: TypeArray, UnsafePtr: unsafe.Pointer(&emptyValueSlice)}
	}
	clipped := xs[:len(xs):len(xs)]
	b := &typedArrayBox[T]{xs: clipped, boxElem: boxElem}
	b.ops = b
	return Value{Type: TypeTypedArray, IntVal: int64(len(clipped)), UnsafePtr: unsafe.Pointer(&b.ops)}
}

func TryUnboxTypedSlice[T any](v Value) ([]T, bool) {
	if v.Type == TypeTypedArray && v.UnsafePtr != nil {
		if b, ok := (*(*typedArrayOps)(v.UnsafePtr)).(*typedArrayBox[T]); ok {
			return b.xs, true
		}
	}
	if v.Type == TypeArray && (v.UnsafePtr == nil || len(*(*[]Value)(v.UnsafePtr)) == 0) {
		return make([]T, 0), true
	}
	return nil, false
}

// BorrowTypedSlice returns a zero-copy []T view when v carries a TypeTypedArray
// of T, falling back to unboxing v's boxed []Value elements otherwise.
func BorrowTypedSlice[T any](v Value, unbox func(Value) T) []T {
	if s, ok := TryUnboxTypedSlice[T](v); ok {
		return s
	}
	arr := ArrayValues(v)
	if len(arr) == 0 {
		return nil
	}
	out := make([]T, len(arr))
	for i, elem := range arr {
		out[i] = unbox(elem)
	}
	return out
}

func ArraySnocTyped[T any](arrVal Value, elem T, boxElem func(T) Value) Value {
	if arrVal.Type == TypeTypedArray && arrVal.UnsafePtr != nil {
		if b, ok := (*(*typedArrayOps)(arrVal.UnsafePtr)).(*typedArrayBox[T]); ok {
			n := len(b.xs)
			out := make([]T, n+1)
			copy(out, b.xs)
			out[n] = elem
			return BoxTypedSlice(out, boxElem)
		}
	}
	if arrVal.Type == TypeArray && (arrVal.UnsafePtr == nil || len(*(*[]Value)(arrVal.UnsafePtr)) == 0) {
		return BoxTypedSlice([]T{elem}, boxElem)
	}
	return ArraySnocVal(arrVal, boxElem(elem))
}
