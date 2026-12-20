package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Main_shout() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_shout(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_usesShowTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_0_box gopurs_runtime.Value, _dollar_clause0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_usesShowTwice(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dict_0_0_box), (_dollar_clause0_1_box.IntVal) != (0))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := gopurs_runtime.ConcatString(Data_Show_ShowStringImpl("Test"), "!")
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_shout(dict_0_0 *Constructor_Data_Show_Show[gopurs_runtime.Value]) gopurs_runtime.Value {
	__local_var_1_0 := Call_Data_Show_show(dict_0_0)
	return gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.Apply(__local_var_1_0, x_2).StrVal(), "!")))
	})
}

func Call_Main_usesShowTwice(dict_0_0 *Constructor_Data_Show_Show[gopurs_runtime.Value], _dollar_clause0_1 bool) gopurs_runtime.Value {
	{
		if _dollar_clause0_1 {
			return Call_Main_shout(dict_0_0)
		}
	}
	{
		return gopurs_runtime.Apply(Get_Effect_Console_logShow(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(dict_0_0)})
	}
}
