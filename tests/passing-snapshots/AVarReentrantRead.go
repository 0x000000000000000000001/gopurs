package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_AVar__newVar(), gopurs_runtime.Int(int64(42)))
		avar_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		__ffi_effect_arg_3 := avar_1_1
		delivered_2_2 := Main_ReadWhileDraining(__ffi_effect_arg_3)()
		_ = delivered_2_2
		var __t5 string
		{
			if delivered_2_2 {
				__t5 = "Expected: true\x0aActual:   true"
				goto end_branch_5
			}
		}
		{
			__t5 = "Expected: true\x0aActual:   false"
		}
	end_branch_5:
		message_3_4 := __t5
		__local_var_4_6 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_4))
		_ = __local_var_4_6
		var __t9 gopurs_runtime.Value
		if (delivered_2_2) != (true) {
			__t9 = gopurs_runtime.Apply(__local_var_4_6, gopurs_runtime.Value{})
		} else {
			__t9 = Get_Data_Unit_unit()
		}
		_dollar___unused_5_8 := __t9
		_ = _dollar___unused_5_8
		__ffi_effect_arg_11 := message_3_4
		__ffi_effect_arg_12 := delivered_2_2
		_dollar___unused_5_7 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_11, __ffi_effect_arg_12)
		_ = _dollar___unused_5_7
		__ffi_effect_arg_14 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
	})
}

func Get_Main_readWhileDraining() gopurs_runtime.Value {
	return _Gopurs_Main_ReadWhileDraining
}
