package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused9_0_0 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(3.0)), gopurs_runtime.Value{})
		_ = _unused9_0_0
		__ffi_effect_arg_2 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_2)
	})
}
