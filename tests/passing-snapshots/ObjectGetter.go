package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowNumberImpl(1.0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "OK"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		__ffi_effect_arg_5 := "Nested"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
	})
}
