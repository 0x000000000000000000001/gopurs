package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

var cache_Main_bar gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_bar() gopurs_runtime.Value {
	return cache_Main_bar
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowStringImpl("true")
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}
