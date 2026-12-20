package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Thing() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_Thing(x_0_box.StrVal()))
	})
}

func Get_Main_Box() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Box)
}

func Get_Main_showBox() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_showBox)
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = Call_Main_showBox(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))})
	})
	return cache_Main__dollar_dict_0
}

var cache_Main_showThing gopurs_runtime.Value
var once_Main_showThing sync.Once

func Get_Main_showThing() gopurs_runtime.Value {
	once_Main_showThing.Do(func() {
		cache_Main_showThing = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString("Thing ", Data_Show_ShowStringImpl(_arg0_0.StrVal())))
		})}))}
	})
	return cache_Main_showThing
}

func Get_Main_apply() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_apply)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showThing()), gopurs_runtime.StrWithCodeUnits("hello", 5))
		_unused7_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused7_1_1
		_unused15_2_2 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_0()), gopurs_runtime.Float(42.0)), gopurs_runtime.Value{})
		_ = _unused15_2_2
		_unused25_3_3 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_0()), gopurs_runtime.Float(9000.0)), gopurs_runtime.Value{})
		_ = _unused25_3_3
		__ffi_effect_arg_5 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
	})
}

func Call_Main_Thing(x_0 string) string {
	return x_0
}

func Call_Main_Box(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_showBox(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_arg0_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString("Box ", gopurs_runtime.Apply(Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dict_0_0)), _arg0_1).StrVal()))
	})}))}
}

func Call_Main_apply(f_0 gopurs_runtime.Value, x_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(f_0, x_1)
}
