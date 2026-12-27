package gopurs_runtime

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

func STArrayBytes(arr Value) []byte {
	if arr.Type == TypeSTArray {
		return (*STArray)(arr.UnsafePtr).Bytes
	}
	return nil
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

func STArrayStrs(arr Value) []string {
	if arr.Type == TypeSTArray {
		return (*STArray)(arr.UnsafePtr).Strs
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
	return stArrayPokeBody(arr, i, x)
}

//go:noinline
func STArrayPeekIntMaybeSlow(arr Value, i int64) struct {
	V0 int64
	V1 bool
} {
	st := asSTArray(arr)
	if st.Kind == stArrayBytes {
		if uint64(i) < uint64(len(st.Bytes)) {
			return struct {
				V0 int64
				V1 bool
			}{int64(st.Bytes[i]), true}
		}
		return struct {
			V0 int64
			V1 bool
		}{}
	}
	if st.Kind == stArrayInt32s {
		if uint64(i) < uint64(len(st.Ints32)) {
			return struct {
				V0 int64
				V1 bool
			}{int64(st.Ints32[i]), true}
		}
		return struct {
			V0 int64
			V1 bool
		}{}
	}
	if st.Kind == stArrayInts {
		if uint64(i) < uint64(len(st.Ints)) {
			return struct {
				V0 int64
				V1 bool
			}{st.Ints[i], true}
		}
		return struct {
			V0 int64
			V1 bool
		}{}
	}
	if st.Kind == stArrayVals && uint64(i) < uint64(len(st.Vals)) {
		return struct {
			V0 int64
			V1 bool
		}{st.Vals[i].IntVal, true}
	}
	return struct {
		V0 int64
		V1 bool
	}{}
}

//go:noinline
func STArrayPeekFloatMaybeSlow(arr Value, i int64) struct {
	V0 float64
	V1 bool
} {
	st := asSTArray(arr)
	if st.Kind == stArrayFloats {
		if uint64(i) < uint64(len(st.Floats)) {
			return struct {
				V0 float64
				V1 bool
			}{st.Floats[i], true}
		}
		return struct {
			V0 float64
			V1 bool
		}{}
	}
	if st.Kind == stArrayVals && uint64(i) < uint64(len(st.Vals)) {
		return struct {
			V0 float64
			V1 bool
		}{st.Vals[i].FloatVal(), true}
	}
	return struct {
		V0 float64
		V1 bool
	}{}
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
func STArrayPeekStringMaybeSlow(arr Value, i int64) struct {
	V0 string
	V1 bool
} {
	st := asSTArray(arr)
	if st.Kind == stArrayStrs {
		if uint64(i) < uint64(len(st.Strs)) {
			return struct {
				V0 string
				V1 bool
			}{st.Strs[i], true}
		}
		return struct {
			V0 string
			V1 bool
		}{}
	}
	if st.Kind == stArrayVals && uint64(i) < uint64(len(st.Vals)) {
		return struct {
			V0 string
			V1 bool
		}{StrValue(st.Vals[i]), true}
	}
	return struct {
		V0 string
		V1 bool
	}{}
}

//go:noinline
func STArrayPartialPeekIntSlow(arr Value, i int64) int64 {
	return STArrayPeekIntMaybeSlow(arr, i).V0
}

//go:noinline
func STArrayPartialPeekFloatSlow(arr Value, i int64) float64 {
	return STArrayPeekFloatMaybeSlow(arr, i).V0
}

//go:noinline
func STArrayPartialPeekBoolSlow(arr Value, i int64) bool {
	return STArrayPeekBoolMaybeSlow(arr, i).V0
}

//go:noinline
func STArrayPartialPeekStringSlow(arr Value, i int64) string {
	return STArrayPeekStringMaybeSlow(arr, i).V0
}

//go:noinline
func STArrayPartialPeekTypedSlow[T any](arr Value, i int64, unbox func(Value) T) T {
	return STArrayPeekTypedMaybeSlow(arr, i, unbox).V0
}

//go:noinline
func STArrayPartialPeekValueSlow(arr Value, i int64) Value {
	return STArrayPeekValueMaybeSlow(arr, i).V0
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
	st := asSTArray(arr)
	if st.Kind == stArrayBytes {
		if uint64(i) < uint64(len(st.Bytes)) {
			if uint64(x) <= 255 {
				st.Bytes[i] = byte(x)
				return true
			}
			if int64(int32(x)) == x {
				st.promoteBytesToInt32()
				st.Ints32[i] = int32(x)
				return true
			}
			st.promoteBytesToInt64()
			st.Ints[i] = x
			return true
		}
		return false
	}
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
func STArrayPokeStringSlow(arr Value, i int64, x string) bool {
	st := asSTArray(arr)
	if st.Kind == stArrayStrs {
		if uint64(i) < uint64(len(st.Strs)) {
			st.Strs[i] = x
			return true
		}
		return false
	}
	if uint64(i) < uint64(st.Len()) {
		st.promoteToVals()
		st.Vals[i] = Str(x)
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

func STArrayPeek(arr Value, i int64) (Value, bool) {
	if arr.Type == TypeSTArray && arr.UnsafePtr != nil {
		st := (*STArray)(arr.UnsafePtr)
		if st.Kind == stArrayBytes && uint64(i) < uint64(len(st.Bytes)) {
			return Value{Type: TypeInt, IntVal: int64(st.Bytes[i])}, true
		}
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
	case stArrayBytes:
		if uint64(i) < uint64(len(st.Bytes)) {
			return Int(int64(st.Bytes[i])), true
		}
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

func STArrayPoke(arr Value, i int64, x Value) bool {
	return stArrayPokeBody(arr, i, x)
}

func stArrayPokeBody(arr Value, i int64, x Value) bool {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayBytes:
		if uint64(i) >= uint64(len(st.Bytes)) {
			return false
		}
		if x.Type == TypeInt {
			if uint64(x.IntVal) <= 255 {
				st.Bytes[i] = byte(x.IntVal)
				return true
			}
			if int64(int32(x.IntVal)) == x.IntVal {
				st.promoteBytesToInt32()
				st.Ints32[i] = int32(x.IntVal)
				return true
			}
			st.promoteBytesToInt64()
			st.Ints[i] = x.IntVal
			return true
		}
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
