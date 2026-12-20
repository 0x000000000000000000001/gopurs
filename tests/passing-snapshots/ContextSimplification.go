package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Main_shout() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_shout(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dict_0_0_box), x_1_box)
	})
}

func Get_Main_shout__1490460831() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_shout__1490460831(__eta0_0_box.StrVal())
	})
}

func Get_Main_usesShowTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_0_box gopurs_runtime.Value, _dollar_clause0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_usesShowTwice(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dict_0_0_box), (_dollar_clause0_1_box.IntVal) != (0))
	})
}

func Get_Main_usesShowTwice__1840873002() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_usesShowTwice__1840873002((_dollar_clause0_0_box.IntVal) != (0), __eta_norm_0_1_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_usesShowTwice__1840873002(true, "Test")
		_unused5_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused5_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_shout(dict_0_0 *Constructor_Data_Show_Show[gopurs_runtime.Value], x_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.Apply(dict_0_0.V0, x_1).StrVal(), "!")))
}

func Call_Main_shout__1490460831(__eta0_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowStringImpl(__eta0_0), "!")))
}

func Call_Main_usesShowTwice(dict_0_0 *Constructor_Data_Show_Show[gopurs_runtime.Value], _dollar_clause0_1 bool) gopurs_runtime.Value {
	{
		if _dollar_clause0_1 {
			return gopurs_runtime.Apply(Get_Main_shout(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(dict_0_0)})
		}
	}
	{
		return gopurs_runtime.Apply(Get_Effect_Console_logShow(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(dict_0_0)})
	}
}

func Call_Main_usesShowTwice__1840873002(_dollar_clause0_0 bool, __eta_norm_0_1 string) gopurs_runtime.Value {
	{
		if _dollar_clause0_0 {
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowStringImpl(__eta_norm_0_1), "!")))
		}
	}
	{
		return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowStringImpl(__eta_norm_0_1)))
	}
}
