package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_compose gopurs_runtime.Value
var once_Main_compose sync.Once

func Get_Main_compose() gopurs_runtime.Value {
	once_Main_compose.Do(func() {
		cache_Main_compose = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_compose
}

var cache_Main_compose1 gopurs_runtime.Value
var once_Main_compose1 sync.Once

func Get_Main_compose1() gopurs_runtime.Value {
	once_Main_compose1.Do(func() {
		cache_Main_compose1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](Get_Control_Semigroupoid_semigroupoidFn()).V0
	})
	return cache_Main_compose1
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

func Get_Main_shout() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictShow_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_shout(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dictShow_0_box))
	})
}

func Get_Main_shout__1418574979() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_shout__1418574979(__eta_norm_0_0_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowStringImpl("Test"), "!")))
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

func Exec_Main_shout__1418574979(__eta_norm_0_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowStringImpl(__eta_norm_0_0), "!")), gopurs_runtime.Value{})
}

func Call_Main_shout__1418574979(__eta_norm_0_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowStringImpl(__eta_norm_0_0), "!")))
}
