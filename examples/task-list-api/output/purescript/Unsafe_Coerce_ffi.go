package purescript

import "gopurs/output/gopurs_runtime"

func Unsafe_Coerce_UnsafeCoerce(x gopurs_runtime.Value) gopurs_runtime.Value {
	return x
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Unsafe_Coerce_UnsafeCoerce = // TAST: (ForAll [a, b] (Func [(TypeVar a)] (TypeVar b)))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Unsafe_Coerce_UnsafeCoerce(go_arg0)
	return go_res
})
