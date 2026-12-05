package purescript

import "gopurs/output/gopurs_runtime"

func Effect_Unsafe_UnsafePerformEffect(f gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(f, gopurs_runtime.Value{})
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Effect_Unsafe_UnsafePerformEffect = // TAST: (ForAll [a] (Func [(ADT ["Effect","Effect"] [(TypeVar a)])] (TypeVar a)))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Effect_Unsafe_UnsafePerformEffect(go_arg0)
	return go_res
})
