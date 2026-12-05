package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Partial_crashWith() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Partial_crashWith)
}

func Get_Partial_crashWith__188457060() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Partial_crashWith__188457060(__eta_norm_0_0_box.StrVal())
	})
}

func Get_Partial_crashWith__2135007008() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Partial_crashWith__2135007008(__eta_norm_0_0_box.StrVal())
	})
}

func Call_Partial_crashWith(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Get_Partial__crashWith()
}

func Call_Partial_crashWith__188457060(__eta_norm_0_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.Str(__eta_norm_0_0))
}

func Call_Partial_crashWith__2135007008(__eta_norm_0_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.Str(__eta_norm_0_0))
}

func Get_Partial__crashWith() gopurs_runtime.Value {
	return _Gopurs_Partial__CrashWith
}
