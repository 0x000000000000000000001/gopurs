package gopurs_runtime

func STArrayPushBoolFast(arr Value, x bool) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayBools {
			st.Bools = append(st.Bools, x)
			return int64(len(st.Bools))
		}
	}
	return -1
}

func STArrayPushBool(arr Value, x bool) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayBools {
			st.Bools = append(st.Bools, x)
			return int64(len(st.Bools))
		}
	}
	return stArrayPushBoolSlow(arr, x)
}

//go:noinline
func stArrayPushBoolSlow(arr Value, x bool) int64 {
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

func STArrayPushStringFast(arr Value, x string) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayStrs {
			st.Strs = append(st.Strs, x)
			return int64(len(st.Strs))
		}
	}
	return -1
}

func STArrayPushString(arr Value, x string) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayStrs {
			st.Strs = append(st.Strs, x)
			return int64(len(st.Strs))
		}
	}
	return stArrayPushStringSlow(arr, x)
}

//go:noinline
func stArrayPushStringSlow(arr Value, x string) int64 {
	st := asSTArray(arr)
	if st.Kind == stArrayStrs {
		st.Strs = append(st.Strs, x)
		return int64(len(st.Strs))
	}
	if st.Kind == stArrayEmpty {
		st.Kind = stArrayStrs
		st.Strs = make([]string, 1, 16)
		st.Strs[0] = x
		return 1
	}
	st.promoteToVals()
	st.Vals = append(st.Vals, Str(x))
	return int64(len(st.Vals))
}

func STArrayPushTypedFast[T any](arr Value, x T) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayTyped {
			if p, ok := st.TypedData.(*[]T); ok {
				*p = append(*p, x)
				return int64(len(*p))
			}
		}
	}
	return -1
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

func STArrayPushFloatFast(arr Value, x float64) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayFloats {
			st.Floats = append(st.Floats, x)
			return int64(len(st.Floats))
		}
	}
	return -1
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

func STArrayPushIntFast(arr Value, x int64) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayBytes && uint64(x) <= 255 {
			st.Bytes = append(st.Bytes, byte(x))
			return int64(len(st.Bytes))
		}
		if st.Kind == stArrayInt32s && int64(int32(x)) == x {
			st.Ints32 = append(st.Ints32, int32(x))
			return int64(len(st.Ints32))
		}
		if st.Kind == stArrayInts {
			st.Ints = append(st.Ints, x)
			return int64(len(st.Ints))
		}
	}
	return -1
}

func STArrayPushInt(arr Value, x int64) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayBytes && uint64(x) <= 255 {
			st.Bytes = append(st.Bytes, byte(x))
			return int64(len(st.Bytes))
		}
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
	if st.Kind == stArrayBytes {
		if uint64(x) <= 255 {
			st.Bytes = append(st.Bytes, byte(x))
			return int64(len(st.Bytes))
		}
		if int64(int32(x)) == x {
			st.promoteBytesToInt32()
			st.Ints32 = append(st.Ints32, int32(x))
			return int64(len(st.Ints32))
		}
		st.promoteBytesToInt64()
		st.Ints = append(st.Ints, x)
		return int64(len(st.Ints))
	}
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
		if uint64(x) <= 255 {
			st.Kind = stArrayBytes
			st.Bytes = make([]byte, 1, 64)
			st.Bytes[0] = byte(x)
			return 1
		}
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

func STArrayPushFast(arr Value, x Value) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayVals {
			st.Vals = append(st.Vals, x)
			return int64(len(st.Vals))
		}
	}
	return -1
}

func STArrayPush(arr Value, x Value) int64 {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayVals {
			st.Vals = append(st.Vals, x)
			return int64(len(st.Vals))
		}
	}
	return stArrayPushSlow(arr, x)
}

//go:noinline
func stArrayPushSlow(arr Value, x Value) int64 {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayEmpty:
		switch x.Type {
		case TypeInt:
			if uint64(x.IntVal) <= 255 {
				st.Kind = stArrayBytes
				st.Bytes = make([]byte, 1, 16)
				st.Bytes[0] = byte(x.IntVal)
				return 1
			}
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
		case TypeBool:
			st.Kind = stArrayBools
			st.Bools = make([]bool, 1, 16)
			st.Bools[0] = x.IntVal != 0
			return 1
		default:
			st.Kind = stArrayVals
			st.Vals = make([]Value, 1, 16)
			st.Vals[0] = x
			return 1
		}
	case stArrayBytes:
		if x.Type == TypeInt {
			if uint64(x.IntVal) <= 255 {
				st.Bytes = append(st.Bytes, byte(x.IntVal))
				return int64(len(st.Bytes))
			}
			if int64(int32(x.IntVal)) == x.IntVal {
				st.promoteBytesToInt32()
				st.Ints32 = append(st.Ints32, int32(x.IntVal))
				return int64(len(st.Ints32))
			}
			st.promoteBytesToInt64()
			st.Ints = append(st.Ints, x.IntVal)
			return int64(len(st.Ints))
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
	case stArrayBools:
		if x.Type == TypeBool {
			st.Bools = append(st.Bools, x.IntVal != 0)
			return int64(len(st.Bools))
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
	case TypeByteArray:
		if xs.UnsafePtr != nil {
			src := ByteSlice(xs)
			if len(src) == 0 {
				return int64(st.Len())
			}
			if st.Kind == stArrayEmpty {
				st.Kind = stArrayBytes
			}
			if st.Kind == stArrayBytes {
				st.Bytes = append(st.Bytes, src...)
				return int64(len(st.Bytes))
			}
			if st.Kind == stArrayInt32s {
				base := len(st.Ints32)
				st.Ints32 = append(st.Ints32, make([]int32, len(src))...)
				for i, v := range src {
					st.Ints32[base+i] = int32(v)
				}
				return int64(len(st.Ints32))
			}
			if st.Kind == stArrayInts {
				base := len(st.Ints)
				st.Ints = append(st.Ints, make([]int64, len(src))...)
				widenByteToInt64Runtime(st.Ints[base:], src)
				return int64(len(st.Ints))
			}
		}
	case TypeInt32Array:
		if xs.UnsafePtr != nil {
			src := Int32Slice(xs)
			if len(src) == 0 {
				return int64(st.Len())
			}
			if st.Kind == stArrayEmpty {
				st.Kind = stArrayInt32s
			} else if st.Kind == stArrayBytes {
				st.promoteBytesToInt32()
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
				st.Kind = stArrayInts
			} else if st.Kind == stArrayBytes {
				st.promoteBytesToInt64()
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

func STArrayPop(arr Value) (Value, bool) {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayBytes:
		if n := len(st.Bytes); n > 0 {
			v := st.Bytes[n-1]
			st.Bytes = st.Bytes[:n-1]
			return Int(int64(v)), true
		}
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
		if st.Kind == stArrayBytes {
			if n := len(st.Bytes); n > 0 {
				v := int64(st.Bytes[n-1])
				st.Bytes = st.Bytes[:n-1]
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

func STArrayPopBoolMaybe(arr Value) struct {
	V0 bool
	V1 bool
} {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayBools {
			if n := len(st.Bools); n > 0 {
				v := st.Bools[n-1]
				st.Bools = st.Bools[:n-1]
				return struct {
					V0 bool
					V1 bool
				}{v, true}
			}
			return struct {
				V0 bool
				V1 bool
			}{false, false}
		}
	}
	v, ok := STArrayPop(arr)
	if !ok {
		return struct {
			V0 bool
			V1 bool
		}{false, false}
	}
	return struct {
		V0 bool
		V1 bool
	}{v.IntVal != 0, true}
}

func STArrayPopStringMaybe(arr Value) struct {
	V0 string
	V1 bool
} {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayStrs {
			if n := len(st.Strs); n > 0 {
				v := st.Strs[n-1]
				st.Strs[n-1] = ""
				st.Strs = st.Strs[:n-1]
				return struct {
					V0 string
					V1 bool
				}{v, true}
			}
			return struct {
				V0 string
				V1 bool
			}{"", false}
		}
	}
	v, ok := STArrayPop(arr)
	if !ok {
		return struct {
			V0 string
			V1 bool
		}{"", false}
	}
	return struct {
		V0 string
		V1 bool
	}{v.StrVal(), true}
}

func STArrayPopTypedMaybe[T any](arr Value, unbox func(Value) T) struct {
	V0 T
	V1 bool
} {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayTyped {
			if p, ok := st.TypedData.(*[]T); ok {
				sl := *p
				if n := len(sl); n > 0 {
					v := sl[n-1]
					var zero T
					sl[n-1] = zero
					*p = sl[:n-1]
					return struct {
						V0 T
						V1 bool
					}{v, true}
				}
				var zero T
				return struct {
					V0 T
					V1 bool
				}{zero, false}
			}
		}
	}
	v, ok := STArrayPop(arr)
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
	case stArrayBytes:
		if len(st.Bytes) > 0 {
			v := st.Bytes[0]
			st.Bytes = st.Bytes[1:]
			return Int(int64(v)), true
		}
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
	if st.Kind == stArrayBytes || st.Kind == stArrayInt32s || st.Kind == stArrayInts {
		xsEmpty := ArrayLength(xs) == 0
		if xsEmpty || xs.Type == TypeByteArray || xs.Type == TypeInt32Array || xs.Type == TypeIntArray {
			if st.Kind == stArrayBytes {
				canStayByte := xsEmpty || xs.Type == TypeByteArray
				if canStayByte {
					n := int64(len(st.Bytes))
					s, c := clamp(n)
					removed := make([]byte, c)
					copy(removed, st.Bytes[s:s+c])
					var insB []byte
					if xs.Type == TypeByteArray {
						insB = ByteSlice(xs)
					}
					insLen := len(insB)
					newLen := int(n-c) + insLen
					if newLen <= cap(st.Bytes) {
						tailLen := int(n - s - c)
						st.Bytes = st.Bytes[:newLen]
						if tailLen > 0 && int(s)+insLen != int(s+c) {
							copy(st.Bytes[int(s)+insLen:], st.Bytes[int(s+c):int(n)])
						}
						if insLen > 0 {
							copy(st.Bytes[s:], insB)
						}
					} else {
						newCap := cap(st.Bytes) * 2
						if newCap < newLen {
							newCap = newLen
						}
						newArr := make([]byte, newLen, newCap)
						copy(newArr, st.Bytes[:s])
						if insLen > 0 {
							copy(newArr[s:], insB)
						}
						copy(newArr[int(s)+insLen:], st.Bytes[s+c:])
						st.Bytes = newArr
					}
					return ByteArray(removed)
				}
				st.promoteBytesToInt32()
			}
			if st.Kind == stArrayInt32s {
				canStay32 := xsEmpty || xs.Type == TypeByteArray || xs.Type == TypeInt32Array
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
					var insB []byte
					if xs.Type == TypeInt32Array {
						ins32 = Int32Slice(xs)
						insLen = len(ins32)
					} else if xs.Type == TypeByteArray {
						insB = ByteSlice(xs)
						insLen = len(insB)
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
						} else if xs.Type == TypeByteArray {
							for i, v := range insB {
								st.Ints32[int(s)+i] = int32(v)
							}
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
						} else if xs.Type == TypeByteArray {
							for i, v := range insB {
								newArr[int(s)+i] = int32(v)
							}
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
			var insB []byte
			var insLen int
			if xs.Type == TypeIntArray {
				ins64 = Int64Slice(xs)
				insLen = len(ins64)
			} else if xs.Type == TypeInt32Array {
				ins32 = Int32Slice(xs)
				insLen = len(ins32)
			} else if xs.Type == TypeByteArray {
				insB = ByteSlice(xs)
				insLen = len(insB)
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
				} else if xs.Type == TypeInt32Array {
					for i, v := range ins32 {
						st.Ints[int(s)+i] = int64(v)
					}
				} else {
					for i, v := range insB {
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
				} else if xs.Type == TypeInt32Array {
					for i, v := range ins32 {
						newArr[int(s)+i] = int64(v)
					}
				} else {
					for i, v := range insB {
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
