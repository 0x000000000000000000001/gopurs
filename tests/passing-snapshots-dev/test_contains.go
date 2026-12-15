package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Testing contains"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.Apply(Call_Data_String_CodeUnits_contains("interface conversion"), gopurs_runtime.StrWithCodeUnits("interface conversion: interface {} is nil, not map[string]gopurs_runtime.Value", 78)).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		__ffi_effect_arg_4 := "Success"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
	})
}
