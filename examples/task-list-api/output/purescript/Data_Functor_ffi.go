package purescript

import "gopurs/output/gopurs_runtime"

func Data_Functor_ArrayMap(f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if n == 0 {
		return gopurs_runtime.Array(nil)
	}
	result := make([]gopurs_runtime.Value, n)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i, v := range xs {
			result[i] = gopurs_runtime.Apply(f, v)
		}
	} else {
		for i := 0; i < n; i++ {
			result[i] = gopurs_runtime.Apply(f, gopurs_runtime.ArrayAccess(xsVal, i))
		}
	}
	return gopurs_runtime.Array(result)
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_Functor_ArrayMap = // TAST: (ForAll [a, b] (Func [(Func [(TypeVar a)] (TypeVar b)), (Array (TypeVar a))] (Array (TypeVar b))))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Functor_ArrayMap(go_arg0, go_arg1)
	return go_res
})
