package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply(Get_Records_main(), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		return gopurs_runtime.Apply(Get_Symbols_main(), gopurs_runtime.Value{})
	})
}
