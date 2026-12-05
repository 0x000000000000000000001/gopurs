package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

//go:noinline
func Get_Data_Tuple_Tuple() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

type Constructor_Data_Tuple_Tuple[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
	V1 T_b
}
