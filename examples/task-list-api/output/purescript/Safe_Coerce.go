package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Safe_Coerce_coerce() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Safe_Coerce_coerce)
}

func Call_Safe_Coerce_coerce(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Get_Unsafe_Coerce_unsafeCoerce()
}
