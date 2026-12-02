package purescript

import "gopurs/output/gopurs_runtime"

func Control_Apply_ArrayApply(fsVal gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	fn := gopurs_runtime.ArrayLength(fsVal)
	xn := gopurs_runtime.ArrayLength(xsVal)
	if fn == 0 || xn == 0 {
		return gopurs_runtime.Array(nil)
	}
	fs := gopurs_runtime.ArrayValues(fsVal)
	result := make([]gopurs_runtime.Value, 0, fn*xn)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for _, f := range fs {
			for _, x := range xs {
				result = append(result, gopurs_runtime.Apply(f, x))
			}
		}
	} else {
		for _, f := range fs {
			for i := 0; i < xn; i++ {
				result = append(result, gopurs_runtime.Apply(f, gopurs_runtime.ArrayAccess(xsVal, i)))
			}
		}
	}
	return gopurs_runtime.Array(result)
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Control_Apply_ArrayApply = // TAST: (ForAll [a, b] (Func [(Array (Func [(TypeVar a)] (TypeVar b))), (Array (TypeVar a))] (Array (TypeVar b))))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Control_Apply_ArrayApply(go_arg0, go_arg1)
	return go_res
})
