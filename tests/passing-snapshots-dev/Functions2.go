package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_test)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("Not done", 8), gopurs_runtime.Bool(true))
		_unused10_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused10_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_test(go__const_0 gopurs_runtime.Value, _unused0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return go__const_0
}
