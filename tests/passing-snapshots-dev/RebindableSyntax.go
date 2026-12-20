package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Const() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Const)
}

var cache_Main_functorConst gopurs_runtime.Value
var once_Main_functorConst sync.Once

func Get_Main_functorConst() gopurs_runtime.Value {
	once_Main_functorConst.Do(func() {
		cache_Main_functorConst = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_unused0_0 gopurs_runtime.Value, _arg1_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return _arg1_1
		})}))}
	})
	return cache_Main_functorConst
}

func Get_Main_applyConst() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_applyConst)
}

var cache_Main__dollar_cse_1 gopurs_runtime.Value
var once_Main__dollar_cse_1 sync.Once

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	once_Main__dollar_cse_1.Do(func() {
		cache_Main__dollar_cse_1 = Call_Main_applyConst(gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](Get_Data_Semigroup_semigroupString()))})
	})
	return cache_Main__dollar_cse_1
}

var cache_Main_example1 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("Do notation for Semigroup", 25)

func Get_Main_example1() gopurs_runtime.Value {
	return cache_Main_example1
}

func Get_Main_applySecond() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_applySecond(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_runConst() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runConst)
}

var cache_Main_example2 gopurs_runtime.Value
var once_Main_example2 sync.Once

func Get_Main_example2() gopurs_runtime.Value {
	once_Main_example2.Do(func() {
		cache_Main_example2 = gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Call_Main_applySecond(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main__dollar_cse_1())), gopurs_runtime.StrWithCodeUnits("Do", 2), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Call_Main_applySecond(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main__dollar_cse_1())), gopurs_runtime.StrWithCodeUnits(" notation", 9), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Call_Main_applySecond(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main__dollar_cse_1())), gopurs_runtime.StrWithCodeUnits(" for", 4), gopurs_runtime.StrWithCodeUnits(" Apply", 6)))))))
	})
	return cache_Main_example2
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Do notation for Semigroup"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := Get_Main_example2().StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		__ffi_effect_arg_5 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
	})
}

func Call_Main_Const(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_applyConst(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return Get_Main_functorConst()
	}), gopurs_runtime.Func2(func(_arg0_1 gopurs_runtime.Value, _arg3_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](dict_0_0)), _arg0_1, _arg3_2)
	})}))}
}

func Call_Main_applySecond(dict_0_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) gopurs_runtime.Value {
	var _dollar_cse_0_1_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(dict_0_0.V0, gopurs_runtime.Value{}))
	_ = _dollar_cse_0_1_0
	return gopurs_runtime.Func2(func(fa_2 gopurs_runtime.Value, fb_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Call_Control_Apply_apply(dict_0_0), gopurs_runtime.Apply2(Call_Data_Functor_go__map(_dollar_cse_0_1_0), gopurs_runtime.Apply(Get_Data_Function_go__const(), gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_4
		})), fa_2), fb_3)
	})
}

func Call_Main_runConst(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return _arg0_0
}
