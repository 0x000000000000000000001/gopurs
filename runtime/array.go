package gopurs_runtime

import (
	"bytes"
	"math"
	"strings"
	"sync"
	"unicode/utf8"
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
		return Value{Type: TypeInt32Array, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyInt32Slice)}
	}
	return Value{Type: TypeIntArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
}

func UnaryFunc(v Value) (func(Value) Value, bool) {
	if v.Type == TypeFunc {
		return *(*func(Value) Value)(unsafe.Pointer(&v.UnsafePtr)), true
	}
	return nil, false
}

func IntArray(v []int64) Value {
	if len(v) == 0 {
		return Value{Type: TypeInt32Array, IntVal: 0, UnsafePtr: unsafe.Pointer(&emptyInt32Slice)}
	}
	if len(v) <= 16 {
		return Value{Type: TypeIntArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
	}
	compact := make([]int32, len(v))
	for i, x := range v {
		n := int32(x)
		if int64(n) != x {
			return Value{Type: TypeIntArray, IntVal: int64(len(v)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(v))}
		}
		compact[i] = n
	}
	return Value{Type: TypeInt32Array, IntVal: int64(len(compact)), UnsafePtr: unsafe.Pointer(unsafe.SliceData(compact))}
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
	case TypeInt32Array:
		lhs := Int32Slice(left)
		switch right.Type {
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

func widenInt32ToInt64Runtime(dst []int64, src []int32) {
	if widenInt32ToInt64Hook != nil && len(src) >= 16 {
		widenInt32ToInt64Hook(dst, src)
		return
	}
	for i, v := range src {
		dst[i] = int64(v)
	}
}

func UnboxIntArray(arr Value) []int64 {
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
	if arr.Type == TypeIntArray && arr.UnsafePtr != nil {
		return unsafe.Slice((*int64)(arr.UnsafePtr), int(arr.IntVal))
	}
	return UnboxIntArray(arr)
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
	case TypeArray:
		return ValueSlice(v)
	case TypeIntArray, TypeInt32Array, TypeStringArray, TypeFloatArray, TypeTypedArray:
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
	case TypeOrdMap, TypeOrdMapTinyStrInt:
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

// RecordFieldName is the exported field ABI for native PureScript records.
// Native Go structs keep their own field contract; callers select this mapping
// explicitly when reflecting on a PureScript record.
func RecordFieldName(label string) string {
	ascii := len(label) != 0
	for i := 0; i < len(label); i++ {
		c := label[i]
		letter := c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		ascii = ascii && (letter || i > 0 && c >= '0' && c <= '9')
	}
	if ascii {
		return "P_" + label
	}
	const hex = "0123456789abcdef"
	var result strings.Builder
	result.WriteString("PX_")
	unit := func(value rune) {
		for shift := 12; shift >= 0; shift -= 4 {
			result.WriteByte(hex[(value>>shift)&15])
		}
	}
	for i := 0; i < len(label); {
		var char rune
		var width int
		if i+2 < len(label) && label[i] == 0xed && label[i+1] >= 0xa0 && label[i+1] <= 0xbf && label[i+2]&0xc0 == 0x80 {
			char, width = rune(label[i]&15)<<12|rune(label[i+1]&63)<<6|rune(label[i+2]&63), 3
		} else {
			char, width = utf8.DecodeRuneInString(label[i:])
		}
		i += width
		if char > 0xffff {
			char -= 0x10000
			unit(0xd800 + char>>10)
			unit(0xdc00 + char&0x3ff)
		} else {
			unit(char)
		}
	}
	return result.String()
}

// RecordFieldLabel reverses only canonical PureScript record field names.
// Preserve isolated surrogates as WTF-8, just like boxed record keys.
func RecordFieldLabel(name string) (string, bool) {
	if strings.HasPrefix(name, "P_") {
		label := name[2:]
		return label, RecordFieldName(label) == name
	}
	if !strings.HasPrefix(name, "PX_") || (len(name)-3)%4 != 0 {
		return "", false
	}
	units := make([]rune, 0, (len(name)-3)/4)
	for i := 3; i < len(name); i += 4 {
		var unit rune
		for _, digit := range name[i : i+4] {
			value := strings.IndexRune("0123456789abcdef", digit)
			if value < 0 {
				return "", false
			}
			unit = unit<<4 | rune(value)
		}
		units = append(units, unit)
	}
	var label strings.Builder
	for i := 0; i < len(units); i++ {
		unit := units[i]
		if unit >= 0xd800 && unit <= 0xdbff && i+1 < len(units) && units[i+1] >= 0xdc00 && units[i+1] <= 0xdfff {
			label.WriteRune(0x10000 + (unit-0xd800)<<10 + units[i+1] - 0xdc00)
			i++
		} else if unit >= 0xd800 && unit <= 0xdfff {
			label.WriteByte(0xe0 | byte(unit>>12))
			label.WriteByte(0x80 | byte(unit>>6&63))
			label.WriteByte(0x80 | byte(unit&63))
		} else {
			label.WriteRune(unit)
		}
	}
	text := label.String()
	return text, RecordFieldName(text) == name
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
