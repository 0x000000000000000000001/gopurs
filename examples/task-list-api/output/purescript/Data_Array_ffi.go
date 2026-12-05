package purescript

import (
	"gopurs/output/gopurs_runtime"
	"slices"
)

func Data_Array_RangeImpl(start int64, end int64) []int64 {
	step := int64(1)
	if start > end {
		step = -1
	}
	size := (end-start)*step + 1
	result := make([]int64, size)
	i := start
	n := 0
	for i != end {
		result[n] = i
		n++
		i += step
	}
	result[n] = i
	return result
}

func Data_Array_ReplicateImpl(count int64, value gopurs_runtime.Value) gopurs_runtime.Value {
	if count < 1 {
		return gopurs_runtime.Array(make([]gopurs_runtime.Value, 0))
	}
	if value.Type == gopurs_runtime.TypeString {
		s := gopurs_runtime.StrValue(value)
		result := make([]string, count)
		for i := range result {
			result[i] = s
		}
		return gopurs_runtime.StringArray(result)
	}
	if value.Type == gopurs_runtime.TypeInt {
		if n := int32(value.IntVal); int64(n) == value.IntVal {
			result := make([]int32, count)
			for i := range result {
				result[i] = n
			}
			return gopurs_runtime.Int32Array(result)
		}
		result := make([]int64, count)
		for i := range result {
			result[i] = value.IntVal
		}
		return gopurs_runtime.IntArray(result)
	}
	result := make([]gopurs_runtime.Value, count)
	for i := range result {
		result[i] = value
	}
	return gopurs_runtime.Array(result)
}

func Data_Array_Length(xs gopurs_runtime.Value) int64 {
	return int64(gopurs_runtime.ArrayLength(xs))
}

func sliceArrayCopy(xsVal gopurs_runtime.Value, s, e int) gopurs_runtime.Value {
	if s >= e {
		return gopurs_runtime.Array(nil)
	}
	switch xsVal.Type {
	case gopurs_runtime.TypeInt32Array:
		src := gopurs_runtime.Int32Slice(xsVal)
		out := make([]int32, e-s)
		copy(out, src[s:e])
		return gopurs_runtime.Int32Array(out)
	case gopurs_runtime.TypeIntArray:
		src := gopurs_runtime.Int64Slice(xsVal)
		out := make([]int64, e-s)
		copy(out, src[s:e])
		return gopurs_runtime.IntArrayRaw(out)
	case gopurs_runtime.TypeStringArray:
		src := gopurs_runtime.StringSlice(xsVal)
		out := make([]string, e-s)
		copy(out, src[s:e])
		return gopurs_runtime.StringArray(out)
	case gopurs_runtime.TypeFloatArray:
		src := gopurs_runtime.Float64Slice(xsVal)
		out := make([]float64, e-s)
		copy(out, src[s:e])
		return gopurs_runtime.FloatArray(out)
	default:
		src := gopurs_runtime.ValueSlice(xsVal)
		out := make([]gopurs_runtime.Value, e-s)
		copy(out, src[s:e])
		return gopurs_runtime.Array(out)
	}
}

func Data_Array_UnconsImpl(empty gopurs_runtime.Value, next gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if n == 0 {
		return gopurs_runtime.Apply(empty, gopurs_runtime.Value{})
	}
	head := gopurs_runtime.ArrayAccess(xsVal, 0)
	tail := sliceArrayCopy(xsVal, 1, n)
	return gopurs_runtime.Apply2(next, head, tail)
}

func Data_Array_IndexImpl(just gopurs_runtime.Value, nothing gopurs_runtime.Value, xsVal gopurs_runtime.Value, i int64) gopurs_runtime.Value {
	if i < 0 || int(i) >= gopurs_runtime.ArrayLength(xsVal) {
		return nothing
	}
	return gopurs_runtime.Apply(just, gopurs_runtime.ArrayAccess(xsVal, int(i)))
}

func Data_Array__UpdateAt(just gopurs_runtime.Value, nothing gopurs_runtime.Value, i int64, a gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if i < 0 || int(i) >= n {
		return nothing
	}
	xs := gopurs_runtime.ArrayValues(xsVal)
	l1 := make([]gopurs_runtime.Value, n)
	copy(l1, xs)
	l1[int(i)] = a
	return gopurs_runtime.Apply(just, gopurs_runtime.Array(l1))
}

func Data_Array__InsertAt(just gopurs_runtime.Value, nothing gopurs_runtime.Value, i int64, a gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if i < 0 || int(i) > n {
		return nothing
	}
	xs := gopurs_runtime.ArrayValues(xsVal)
	idx := int(i)
	l1 := make([]gopurs_runtime.Value, n+1)
	copy(l1[:idx], xs[:idx])
	l1[idx] = a
	copy(l1[idx+1:], xs[idx:])
	return gopurs_runtime.Apply(just, gopurs_runtime.Array(l1))
}

func Data_Array__DeleteAt(just gopurs_runtime.Value, nothing gopurs_runtime.Value, i int64, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if i < 0 || int(i) >= n {
		return nothing
	}
	xs := gopurs_runtime.ArrayValues(xsVal)
	idx := int(i)
	l1 := make([]gopurs_runtime.Value, n-1)
	copy(l1[:idx], xs[:idx])
	copy(l1[idx:], xs[idx+1:])
	return gopurs_runtime.Apply(just, gopurs_runtime.Array(l1))
}

func Data_Array_Reverse(xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if n == 0 {
		return gopurs_runtime.Array(nil)
	}
	switch xsVal.Type {
	case gopurs_runtime.TypeInt32Array:
		src := gopurs_runtime.Int32Slice(xsVal)
		out := make([]int32, n)
		for i := 0; i < n; i++ {
			out[i] = src[n-1-i]
		}
		return gopurs_runtime.Int32Array(out)
	case gopurs_runtime.TypeIntArray:
		src := gopurs_runtime.Int64Slice(xsVal)
		out := make([]int64, n)
		for i := 0; i < n; i++ {
			out[i] = src[n-1-i]
		}
		return gopurs_runtime.IntArrayRaw(out)
	case gopurs_runtime.TypeStringArray:
		src := gopurs_runtime.StringSlice(xsVal)
		out := make([]string, n)
		for i := 0; i < n; i++ {
			out[i] = src[n-1-i]
		}
		return gopurs_runtime.StringArray(out)
	case gopurs_runtime.TypeFloatArray:
		src := gopurs_runtime.Float64Slice(xsVal)
		out := make([]float64, n)
		for i := 0; i < n; i++ {
			out[i] = src[n-1-i]
		}
		return gopurs_runtime.FloatArray(out)
	default:
		src := gopurs_runtime.ValueSlice(xsVal)
		out := make([]gopurs_runtime.Value, n)
		for i := 0; i < n; i++ {
			out[i] = src[n-1-i]
		}
		return gopurs_runtime.Array(out)
	}
}

func Data_Array_Concat(xss gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.ConcatArrays(gopurs_runtime.ArrayValues(xss))
}

func Data_Array_FilterImpl(f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if n == 0 {
		return gopurs_runtime.Array(nil)
	}
	result := make([]gopurs_runtime.Value, 0, n)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for _, x := range xs {
			if gopurs_runtime.Apply(f, x).IntVal != 0 {
				result = append(result, x)
			}
		}
	} else {
		for i := 0; i < n; i++ {
			x := gopurs_runtime.ArrayAccess(xsVal, i)
			if gopurs_runtime.Apply(f, x).IntVal != 0 {
				result = append(result, x)
			}
		}
	}
	return gopurs_runtime.Array(result)
}

func Data_Array_SliceImpl(s int64, e int64, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	sInt := int(s)
	eInt := int(e)
	if sInt < 0 {
		sInt = n + sInt
	}
	if eInt < 0 {
		eInt = n + eInt
	}
	if sInt < 0 {
		sInt = 0
	}
	if eInt > n {
		eInt = n
	}
	if sInt > eInt {
		sInt = eInt
	}
	return sliceArrayCopy(xsVal, sInt, eInt)
}

func Data_Array_ZipWithImpl(f gopurs_runtime.Value, xsVal gopurs_runtime.Value, ysVal gopurs_runtime.Value) gopurs_runtime.Value {
	xlen := gopurs_runtime.ArrayLength(xsVal)
	ylen := gopurs_runtime.ArrayLength(ysVal)
	length := xlen
	if ylen < length {
		length = ylen
	}
	if length == 0 {
		return gopurs_runtime.Array(nil)
	}
	result := make([]gopurs_runtime.Value, length)
	if xsVal.Type == gopurs_runtime.TypeArray && ysVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		ys := gopurs_runtime.ValueSlice(ysVal)
		for i := 0; i < length; i++ {
			result[i] = gopurs_runtime.Apply2(f, xs[i], ys[i])
		}
	} else {
		for i := 0; i < length; i++ {
			result[i] = gopurs_runtime.Apply2(f, gopurs_runtime.ArrayAccess(xsVal, i), gopurs_runtime.ArrayAccess(ysVal, i))
		}
	}
	return gopurs_runtime.Array(result)
}

func Data_Array_UnsafeIndexImpl(xsVal gopurs_runtime.Value, n int64) gopurs_runtime.Value {
	return gopurs_runtime.ArrayAccess(xsVal, int(n))
}

func Data_Array_SortByImpl(compare gopurs_runtime.Value, fromOrdering gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if n < 2 {
		return xsVal
	}
	xs := gopurs_runtime.ArrayValues(xsVal)
	out := make([]gopurs_runtime.Value, n)
	copy(out, xs)
	// Recognize a single monotone run before the general stable sort. A
	// decreasing run must be strict: reversing equal keys would lose stability.
	descending := gopurs_runtime.Apply(fromOrdering, gopurs_runtime.Apply2(compare, out[1], out[0])).IntVal < 0
	i := 2
	for ; i < len(out); i++ {
		order := gopurs_runtime.Apply(fromOrdering, gopurs_runtime.Apply2(compare, out[i], out[i-1])).IntVal
		if (descending && order >= 0) || (!descending && order < 0) {
			break
		}
	}
	if i == len(out) {
		if descending {
			slices.Reverse(out)
		}
		return gopurs_runtime.Array(out)
	}
	slices.SortStableFunc(out, func(a, b gopurs_runtime.Value) int {
		return int(gopurs_runtime.Apply(fromOrdering, gopurs_runtime.Apply2(compare, a, b)).IntVal)
	})
	return gopurs_runtime.Array(out)
}

func Data_Array_ScanrImpl(f gopurs_runtime.Value, b gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if n == 0 {
		return gopurs_runtime.Array(nil)
	}
	out := make([]gopurs_runtime.Value, n)
	acc := b
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i := n - 1; i >= 0; i-- {
			acc = gopurs_runtime.Apply2(f, xs[i], acc)
			out[i] = acc
		}
	} else {
		for i := n - 1; i >= 0; i-- {
			acc = gopurs_runtime.Apply2(f, gopurs_runtime.ArrayAccess(xsVal, i), acc)
			out[i] = acc
		}
	}
	return gopurs_runtime.Array(out)
}

func Data_Array_ScanlImpl(f gopurs_runtime.Value, b gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if n == 0 {
		return gopurs_runtime.Array(nil)
	}
	out := make([]gopurs_runtime.Value, n)
	acc := b
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i := 0; i < n; i++ {
			acc = gopurs_runtime.Apply2(f, acc, xs[i])
			out[i] = acc
		}
	} else {
		for i := 0; i < n; i++ {
			acc = gopurs_runtime.Apply2(f, acc, gopurs_runtime.ArrayAccess(xsVal, i))
			out[i] = acc
		}
	}
	return gopurs_runtime.Array(out)
}

var partitionRecordKeys = gopurs_runtime.InternRecordKeys2("no", "yes")

func Data_Array_PartitionImpl(f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	var yes []gopurs_runtime.Value
	var no []gopurs_runtime.Value
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for _, x := range xs {
			if gopurs_runtime.Apply(f, x).IntVal != 0 {
				yes = append(yes, x)
			} else {
				no = append(no, x)
			}
		}
	} else {
		for i := 0; i < n; i++ {
			x := gopurs_runtime.ArrayAccess(xsVal, i)
			if gopurs_runtime.Apply(f, x).IntVal != 0 {
				yes = append(yes, x)
			} else {
				no = append(no, x)
			}
		}
	}
	return gopurs_runtime.RecordShape2(partitionRecordKeys, gopurs_runtime.Array(no), gopurs_runtime.Array(yes))
}

type consList struct {
	head gopurs_runtime.Value
	tail *consList
}

func Data_Array_FromFoldableImpl(foldr gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	emptyVal := gopurs_runtime.Any((*consList)(nil))
	curryCons := gopurs_runtime.Func2(func(head gopurs_runtime.Value, tail gopurs_runtime.Value) gopurs_runtime.Value {
		var next *consList
		if tail.Type == gopurs_runtime.TypeAny && tail.UnsafePtr != nil {
			next, _ = (*(*any)(tail.UnsafePtr)).(*consList)
		}
		return gopurs_runtime.Any(&consList{head: head, tail: next})
	})

	list := gopurs_runtime.Apply3(foldr, curryCons, emptyVal, xsVal)
	var curr *consList
	if list.Type == gopurs_runtime.TypeAny && list.UnsafePtr != nil {
		curr, _ = (*(*any)(list.UnsafePtr)).(*consList)
	}
	if curr == nil {
		return gopurs_runtime.Array(nil)
	}
	var result []gopurs_runtime.Value
	for curr != nil {
		result = append(result, curr.head)
		curr = curr.tail
	}
	return gopurs_runtime.Array(result)
}

func Data_Array_FindMapImpl(nothing gopurs_runtime.Value, isJust gopurs_runtime.Value, f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for _, x := range xs {
			res := gopurs_runtime.Apply(f, x)
			if gopurs_runtime.Apply(isJust, res).IntVal != 0 {
				return res
			}
		}
	} else {
		for i := 0; i < n; i++ {
			res := gopurs_runtime.Apply(f, gopurs_runtime.ArrayAccess(xsVal, i))
			if gopurs_runtime.Apply(isJust, res).IntVal != 0 {
				return res
			}
		}
	}
	return nothing
}

func Data_Array_FindLastIndexImpl(just gopurs_runtime.Value, nothing gopurs_runtime.Value, f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i := n - 1; i >= 0; i-- {
			if gopurs_runtime.Apply(f, xs[i]).IntVal != 0 {
				return gopurs_runtime.Apply(just, gopurs_runtime.Int(int64(i)))
			}
		}
	} else {
		for i := n - 1; i >= 0; i-- {
			if gopurs_runtime.Apply(f, gopurs_runtime.ArrayAccess(xsVal, i)).IntVal != 0 {
				return gopurs_runtime.Apply(just, gopurs_runtime.Int(int64(i)))
			}
		}
	}
	return nothing
}

func Data_Array_FindIndexImpl(just gopurs_runtime.Value, nothing gopurs_runtime.Value, f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i, x := range xs {
			if gopurs_runtime.Apply(f, x).IntVal != 0 {
				return gopurs_runtime.Apply(just, gopurs_runtime.Int(int64(i)))
			}
		}
	} else {
		for i := 0; i < n; i++ {
			if gopurs_runtime.Apply(f, gopurs_runtime.ArrayAccess(xsVal, i)).IntVal != 0 {
				return gopurs_runtime.Apply(just, gopurs_runtime.Int(int64(i)))
			}
		}
	}
	return nothing
}

func Data_Array_AnyImpl(p gopurs_runtime.Value, xsVal gopurs_runtime.Value) bool {
	n := gopurs_runtime.ArrayLength(xsVal)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for _, x := range xs {
			if gopurs_runtime.Apply(p, x).IntVal != 0 {
				return true
			}
		}
		return false
	}
	for i := 0; i < n; i++ {
		if gopurs_runtime.Apply(p, gopurs_runtime.ArrayAccess(xsVal, i)).IntVal != 0 {
			return true
		}
	}
	return false
}

func Data_Array_AllImpl(p gopurs_runtime.Value, xsVal gopurs_runtime.Value) bool {
	n := gopurs_runtime.ArrayLength(xsVal)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for _, x := range xs {
			if gopurs_runtime.Apply(p, x).IntVal == 0 {
				return false
			}
		}
		return true
	}
	for i := 0; i < n; i++ {
		if gopurs_runtime.Apply(p, gopurs_runtime.ArrayAccess(xsVal, i)).IntVal == 0 {
			return false
		}
	}
	return true
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_Array__DeleteAt = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn4"] [(ForAll [b] (Func [(TypeVar b)] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)]))), (ForAll [b] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)])), Int, (Array (TypeVar a)), (ADT ["Data","Maybe","Maybe"] [(Array (TypeVar a))])]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := gopurs_runtime.Unbox[int64](arg2)
	go_arg3 := arg3
	go_res := Data_Array__DeleteAt(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_Data_Array__InsertAt = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn5"] [(ForAll [b] (Func [(TypeVar b)] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)]))), (ForAll [b] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)])), Int, (TypeVar a), (Array (TypeVar a)), (ADT ["Data","Maybe","Maybe"] [(Array (TypeVar a))])]))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := gopurs_runtime.Unbox[int64](arg2)
	go_arg3 := arg3
	go_arg4 := arg4
	go_res := Data_Array__InsertAt(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})
var _Gopurs_Data_Array__UpdateAt = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn5"] [(ForAll [b] (Func [(TypeVar b)] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)]))), (ForAll [b] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)])), Int, (TypeVar a), (Array (TypeVar a)), (ADT ["Data","Maybe","Maybe"] [(Array (TypeVar a))])]))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := gopurs_runtime.Unbox[int64](arg2)
	go_arg3 := arg3
	go_arg4 := arg4
	go_res := Data_Array__UpdateAt(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})
var _Gopurs_Data_Array_AllImpl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn2"] [(Func [(TypeVar a)] Boolean), (Array (TypeVar a)), Boolean]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Array_AllImpl(go_arg0, go_arg1)
	return gopurs_runtime.Bool(go_res)
})
var _Gopurs_Data_Array_AnyImpl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn2"] [(Func [(TypeVar a)] Boolean), (Array (TypeVar a)), Boolean]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Array_AnyImpl(go_arg0, go_arg1)
	return gopurs_runtime.Bool(go_res)
})
var _Gopurs_Data_Array_Concat = // TAST: (ForAll [a] (Func [(Array (Array (TypeVar a)))] (Array (TypeVar a))))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Array_Concat(go_arg0)
	return go_res
})
var _Gopurs_Data_Array_FilterImpl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn2"] [(Func [(TypeVar a)] Boolean), (Array (TypeVar a)), (Array (TypeVar a))]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Array_FilterImpl(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Data_Array_FindIndexImpl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn4"] [(ForAll [b] (Func [(TypeVar b)] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)]))), (ForAll [b] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)])), (Func [(TypeVar a)] Boolean), (Array (TypeVar a)), (ADT ["Data","Maybe","Maybe"] [Int])]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Data_Array_FindIndexImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_Data_Array_FindLastIndexImpl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn4"] [(ForAll [b] (Func [(TypeVar b)] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)]))), (ForAll [b] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)])), (Func [(TypeVar a)] Boolean), (Array (TypeVar a)), (ADT ["Data","Maybe","Maybe"] [Int])]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Data_Array_FindLastIndexImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_Data_Array_FindMapImpl = // TAST: (ForAll [a, b] (ADT ["Data","Function","Uncurried","Fn4"] [(ForAll [c] (ADT ["Data","Maybe","Maybe"] [(TypeVar c)])), (ForAll [c] (Func [(ADT ["Data","Maybe","Maybe"] [(TypeVar c)])] Boolean)), (Func [(TypeVar a)] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)])), (Array (TypeVar a)), (ADT ["Data","Maybe","Maybe"] [(TypeVar b)])]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Data_Array_FindMapImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_Data_Array_FromFoldableImpl = // TAST: (ForAll [f, a] (ADT ["Data","Function","Uncurried","Fn2"] [(ForAll [b] (Func [(Func [(TypeVar a), (TypeVar b)] (TypeVar b)), (TypeVar b), (TypeApp (TypeVar f) [(TypeVar a)])] (TypeVar b))), (TypeApp (TypeVar f) [(TypeVar a)]), (Array (TypeVar a))]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Array_FromFoldableImpl(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Data_Array_IndexImpl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn4"] [(ForAll [r] (Func [(TypeVar r)] (ADT ["Data","Maybe","Maybe"] [(TypeVar r)]))), (ForAll [r] (ADT ["Data","Maybe","Maybe"] [(TypeVar r)])), (Array (TypeVar a)), Int, (ADT ["Data","Maybe","Maybe"] [(TypeVar a)])]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := gopurs_runtime.Unbox[int64](arg3)
	go_res := Data_Array_IndexImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_Data_Array_Length = // TAST: (ForAll [a] (Func [(Array (TypeVar a))] Int))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Array_Length(go_arg0)
	return gopurs_runtime.Int(go_res)
})
var _Gopurs_Data_Array_PartitionImpl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn2"] [(Func [(TypeVar a)] Boolean), (Array (TypeVar a)), (Record (Row [yes: (Array (TypeVar a)), no: (Array (TypeVar a))] Empty))]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Array_PartitionImpl(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Data_Array_RangeImpl = // TAST: (ADT ["Data","Function","Uncurried","Fn2"] [Int, Int, (Array Int)])
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[int64](arg0)
	go_arg1 := gopurs_runtime.Unbox[int64](arg1)
	go_res := Data_Array_RangeImpl(go_arg0, go_arg1)
	return gopurs_runtime.IntArray(go_res)
})
var _Gopurs_Data_Array_ReplicateImpl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn2"] [Int, (TypeVar a), (Array (TypeVar a))]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[int64](arg0)
	go_arg1 := arg1
	go_res := Data_Array_ReplicateImpl(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Data_Array_Reverse = // TAST: (ForAll [a] (Func [(Array (TypeVar a))] (Array (TypeVar a))))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Array_Reverse(go_arg0)
	return go_res
})
var _Gopurs_Data_Array_ScanlImpl = // TAST: (ForAll [a, b] (ADT ["Data","Function","Uncurried","Fn3"] [(Func [(TypeVar b), (TypeVar a)] (TypeVar b)), (TypeVar b), (Array (TypeVar a)), (Array (TypeVar b))]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Array_ScanlImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_Array_ScanrImpl = // TAST: (ForAll [a, b] (ADT ["Data","Function","Uncurried","Fn3"] [(Func [(TypeVar a), (TypeVar b)] (TypeVar b)), (TypeVar b), (Array (TypeVar a)), (Array (TypeVar b))]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Array_ScanrImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_Array_SliceImpl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn3"] [Int, Int, (Array (TypeVar a)), (Array (TypeVar a))]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[int64](arg0)
	go_arg1 := gopurs_runtime.Unbox[int64](arg1)
	go_arg2 := arg2
	go_res := Data_Array_SliceImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_Array_SortByImpl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn3"] [(Func [(TypeVar a), (TypeVar a)] (ADT ["Data","Ordering","Ordering"] [])), (Func [(ADT ["Data","Ordering","Ordering"] [])] Int), (Array (TypeVar a)), (Array (TypeVar a))]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Array_SortByImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_Array_UnconsImpl = // TAST: (ForAll [a, b] (ADT ["Data","Function","Uncurried","Fn3"] [(Func [Unit] (TypeVar b)), (Func [(TypeVar a), (Array (TypeVar a))] (TypeVar b)), (Array (TypeVar a)), (TypeVar b)]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Array_UnconsImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_Array_UnsafeIndexImpl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn2"] [(Array (TypeVar a)), Int, (TypeVar a)]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := gopurs_runtime.Unbox[int64](arg1)
	go_res := Data_Array_UnsafeIndexImpl(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Data_Array_ZipWithImpl = // TAST: (ForAll [a, b, c] (ADT ["Data","Function","Uncurried","Fn3"] [(Func [(TypeVar a), (TypeVar b)] (TypeVar c)), (Array (TypeVar a)), (Array (TypeVar b)), (Array (TypeVar c))]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Array_ZipWithImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
