package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Main_shout() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictShow_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_shout(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dictShow_0_box))
	})
}

func Get_Main_usesShowTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dictShow_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_usesShowTwice(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dictShow_0_box), (v_1_box.IntVal) != (0))
	})
}

func Get_Main_usesShowTwice__1840873002() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_usesShowTwice__1840873002((v_0_box.IntVal) != (0), __eta_norm_0_1_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Main_shout(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.StrWithCodeUnits("Test", 4))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_shout(dictShow_0 *Constructor_Data_Show_Show[gopurs_runtime.Value]) gopurs_runtime.Value {
	__local_var_1_0 := Call_Data_Show_show(dictShow_0)
	return gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.Apply(__local_var_1_0, x_2).StrVal(), "!")))
	})
}

func Call_Main_usesShowTwice(dictShow_0 *Constructor_Data_Show_Show[gopurs_runtime.Value], v_1 bool) gopurs_runtime.Value {
	{
		if v_1 {
			return Call_Main_shout(dictShow_0)
		}
	}
	{
		return gopurs_runtime.Apply(Get_Effect_Console_logShow(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(dictShow_0)})
	}
}

func Exec_Main_usesShowTwice__1840873002(v_0 bool, __eta_norm_0_1 string) gopurs_runtime.Value {
	{
		if v_0 {
			return gopurs_runtime.Apply2(Call_Main_shout(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.Str(__eta_norm_0_1), gopurs_runtime.Value{})
		}
	}
	{
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowStringImpl(__eta_norm_0_1)), gopurs_runtime.Value{})
	}
}

func Call_Main_usesShowTwice__1840873002(v_0 bool, __eta_norm_0_1 string) gopurs_runtime.Value {
	{
		if v_0 {
			return gopurs_runtime.Apply(Call_Main_shout(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.Str(__eta_norm_0_1))
		}
	}
	{
		return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowStringImpl(__eta_norm_0_1)))
	}
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}
