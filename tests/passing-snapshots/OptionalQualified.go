package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_bind() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_bind__863466554() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind__863466554)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
	})
}

func Call_Main_bind(dict_0_0 *Constructor_Control_Bind_Bind[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0_0.V1
}

func Call_Main_bind__863466554(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}
