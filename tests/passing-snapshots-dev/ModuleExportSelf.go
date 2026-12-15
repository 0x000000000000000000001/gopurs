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
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()), gopurs_runtime.StrWithCodeUnits("true", 4))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}
