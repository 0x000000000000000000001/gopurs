package purescript

import "gopurs/output/gopurs_runtime"

func Data_Ord_OrdBooleanImpl[T any](lt T, eq T, gt T, x bool, y bool) T {
	if !x && y {
		return lt
	} else if x == y {
		return eq
	}
	return gt
}
func Data_Ord_OrdIntImpl[T any](lt T, eq T, gt T, x int64, y int64) T {
	if x < y {
		return lt
	}
	if x == y {
		return eq
	}
	return gt
}
func Data_Ord_OrdCharImpl[T any](lt T, eq T, gt T, x string, y string) T {
	if x < y {
		return lt
	}
	if x == y {
		return eq
	}
	return gt
}
func Data_Ord_OrdStringImpl[T any](lt T, eq T, gt T, x string, y string) T {
	if x < y {
		return lt
	}
	if x == y {
		return eq
	}
	return gt
}
func Data_Ord_OrdNumberImpl[T any](lt T, eq T, gt T, x float64, y float64) T {
	if x < y {
		return lt
	}
	if x == y {
		return eq
	}
	return gt
}
func Data_Ord_OrdArrayImpl(f gopurs_runtime.Value, xsVal gopurs_runtime.Value, ysVal gopurs_runtime.Value) int64 {
	xlen := gopurs_runtime.ArrayLength(xsVal)
	ylen := gopurs_runtime.ArrayLength(ysVal)
	limit := xlen
	if ylen < limit {
		limit = ylen
	}
	if xsVal.Type == gopurs_runtime.TypeArray && ysVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		ys := gopurs_runtime.ValueSlice(ysVal)
		for i := 0; i < limit; i++ {
			if o := gopurs_runtime.Apply2(f, xs[i], ys[i]).IntVal; o != 0 {
				return o
			}
		}
	} else {
		for i := 0; i < limit; i++ {
			if o := gopurs_runtime.Apply2(f, gopurs_runtime.ArrayAccess(xsVal, i), gopurs_runtime.ArrayAccess(ysVal, i)).IntVal; o != 0 {
				return o
			}
		}
	}
	if xlen == ylen {
		return 0
	} else if xlen > ylen {
		return -1
	}
	return 1
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_Ord_OrdArrayImpl = // TAST: (ForAll [a] (Func [(Func [(TypeVar a), (TypeVar a)] Int), (Array (TypeVar a)), (Array (TypeVar a))] Int))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Ord_OrdArrayImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Int(go_res)
})
var _Gopurs_Data_Ord_OrdBooleanImpl = // TAST: (Func [(ADT ["Data","Ordering","Ordering"] []), (ADT ["Data","Ordering","Ordering"] []), (ADT ["Data","Ordering","Ordering"] []), Boolean, Boolean] (ADT ["Data","Ordering","Ordering"] []))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := gopurs_runtime.Unbox[bool](arg3)
	go_arg4 := gopurs_runtime.Unbox[bool](arg4)
	go_res := Data_Ord_OrdBooleanImpl[gopurs_runtime.Value](go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})
var _Gopurs_Data_Ord_OrdCharImpl = // TAST: (Func [(ADT ["Data","Ordering","Ordering"] []), (ADT ["Data","Ordering","Ordering"] []), (ADT ["Data","Ordering","Ordering"] []), Char, Char] (ADT ["Data","Ordering","Ordering"] []))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := gopurs_runtime.Unbox[string](arg3)
	go_arg4 := gopurs_runtime.Unbox[string](arg4)
	go_res := Data_Ord_OrdCharImpl[gopurs_runtime.Value](go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})
var _Gopurs_Data_Ord_OrdIntImpl = // TAST: (Func [(ADT ["Data","Ordering","Ordering"] []), (ADT ["Data","Ordering","Ordering"] []), (ADT ["Data","Ordering","Ordering"] []), Int, Int] (ADT ["Data","Ordering","Ordering"] []))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := gopurs_runtime.Unbox[int64](arg3)
	go_arg4 := gopurs_runtime.Unbox[int64](arg4)
	go_res := Data_Ord_OrdIntImpl[gopurs_runtime.Value](go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})
var _Gopurs_Data_Ord_OrdNumberImpl = // TAST: (Func [(ADT ["Data","Ordering","Ordering"] []), (ADT ["Data","Ordering","Ordering"] []), (ADT ["Data","Ordering","Ordering"] []), Number, Number] (ADT ["Data","Ordering","Ordering"] []))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := gopurs_runtime.Unbox[float64](arg3)
	go_arg4 := gopurs_runtime.Unbox[float64](arg4)
	go_res := Data_Ord_OrdNumberImpl[gopurs_runtime.Value](go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})
var _Gopurs_Data_Ord_OrdStringImpl = // TAST: (Func [(ADT ["Data","Ordering","Ordering"] []), (ADT ["Data","Ordering","Ordering"] []), (ADT ["Data","Ordering","Ordering"] []), String, String] (ADT ["Data","Ordering","Ordering"] []))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := gopurs_runtime.Unbox[string](arg3)
	go_arg4 := gopurs_runtime.Unbox[string](arg4)
	go_res := Data_Ord_OrdStringImpl[gopurs_runtime.Value](go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})
