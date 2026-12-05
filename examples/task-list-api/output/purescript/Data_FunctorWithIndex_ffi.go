package purescript

import "gopurs/output/gopurs_runtime"

func Data_FunctorWithIndex_MapWithIndexArray(f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if n == 0 {
		return gopurs_runtime.Array(nil)
	}
	result := make([]gopurs_runtime.Value, n)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i, x := range xs {
			result[i] = gopurs_runtime.Apply2(f, gopurs_runtime.Int(int64(i)), x)
		}
	} else {
		for i := 0; i < n; i++ {
			result[i] = gopurs_runtime.Apply2(f, gopurs_runtime.Int(int64(i)), gopurs_runtime.ArrayAccess(xsVal, i))
		}
	}
	return gopurs_runtime.Array(result)
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_FunctorWithIndex_MapWithIndexArray = // TAST: (ForAll [a, b] (Func [(Func [Int, (TypeVar a)] (TypeVar b)), (Array (TypeVar a))] (Array (TypeVar b))))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_FunctorWithIndex_MapWithIndexArray(go_arg0, go_arg1)
	return go_res
})
