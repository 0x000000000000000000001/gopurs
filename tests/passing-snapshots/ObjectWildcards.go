package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "true"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		_unused31_1_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused31_1_2
		_unused40_2_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused40_2_3
		__ffi_effect_arg_5 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
	})
}
