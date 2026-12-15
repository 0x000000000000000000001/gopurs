package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_set() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dictIsSymbol_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, _dollar___unused_2_box gopurs_runtime.Value, l_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_set(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box), _dollar___unused_1_box, _dollar___unused_2_box, uint32(l_3_box.IntVal))
	})
}

var cache_Main_setFoo gopurs_runtime.Value
var once_Main_setFoo sync.Once

func Get_Main_setFoo() gopurs_runtime.Value {
	once_Main_setFoo.Do(func() {
		cache_Main_setFoo = gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
	})
	return cache_Main_setFoo
}

func Get_Main_get() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictIsSymbol_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, l_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box), _dollar___unused_1_box, uint32(l_2_box.IntVal))
	})
}

var cache_Main_getFoo gopurs_runtime.Value
var once_Main_getFoo sync.Once

func Get_Main_getFoo() gopurs_runtime.Value {
	once_Main_getFoo.Do(func() {
		cache_Main_getFoo = gopurs_runtime.Apply(Get_Main_unsafeGet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
	})
	return cache_Main_getFoo
}

func Get_Main_lens() gopurs_runtime.Value {
	return gopurs_runtime.Func7(func(dictIsSymbol_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, _dollar___unused_2_box gopurs_runtime.Value, dictFunctor_3_box gopurs_runtime.Value, l_4_box gopurs_runtime.Value, f_5_box gopurs_runtime.Value, r_6_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_lens(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box), _dollar___unused_1_box, _dollar___unused_2_box, gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_3_box), uint32(l_4_box.IntVal), f_5_box, r_6_box)
	})
}

func Get_Main_fooLens() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictFunctor_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, r_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_fooLens(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box), f_1_box, r_2_box)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(int64(1)))
		__local_var_1_2 := gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
		__local_var_1_1 := gopurs_runtime.Apply2(Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect())), gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(__local_var_1_2, a_2, __local_var_0_0)
		}), Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Apply2(Get_Main_unsafeGet(), gopurs_runtime.StrWithCodeUnits("foo", 3), __local_var_0_0)))
		_dollar___unused_2_3 := gopurs_runtime.Apply(__local_var_1_1, gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		__ffi_effect_arg_5 := gopurs_runtime.Apply(Get_Main_getFoo(), gopurs_runtime.Apply2(Get_Main_setFoo(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(int64(1))))).StrVal()
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
	})
}

func Call_Main_set(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], _dollar___unused_1 gopurs_runtime.Value, _dollar___unused_2 gopurs_runtime.Value, l_3 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(Call_Data_Symbol_reflectSymbol(dictIsSymbol_0), gopurs_runtime.Value{Type: 9, IntVal: int64(l_3), UnsafePtr: nil})))
}

func Call_Main_get(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], _dollar___unused_1 gopurs_runtime.Value, l_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Main_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(Call_Data_Symbol_reflectSymbol(dictIsSymbol_0), gopurs_runtime.Value{Type: 9, IntVal: int64(l_2), UnsafePtr: nil})))
}

func Call_Main_lens(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], _dollar___unused_1 gopurs_runtime.Value, _dollar___unused_2 gopurs_runtime.Value, dictFunctor_3 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], l_4 uint32, f_5 gopurs_runtime.Value, r_6 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_7_0 := gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(Call_Data_Symbol_reflectSymbol(dictIsSymbol_0), gopurs_runtime.Value{Type: 9, IntVal: int64(l_4), UnsafePtr: nil})))
	return gopurs_runtime.Apply2(Call_Data_Functor_go__map(dictFunctor_3), gopurs_runtime.Func(func(a_8 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(__local_var_7_0, a_8, r_6)
	}), gopurs_runtime.Apply(f_5, gopurs_runtime.Apply2(Get_Main_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(Call_Data_Symbol_reflectSymbol(dictIsSymbol_0), gopurs_runtime.Value{Type: 9, IntVal: int64(l_4), UnsafePtr: nil})), r_6)))
}

func Call_Main_fooLens(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value], f_1 gopurs_runtime.Value, r_2 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_3_0 := gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
	return gopurs_runtime.Apply2(Call_Data_Functor_go__map(dictFunctor_0), gopurs_runtime.Func(func(a_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(__local_var_3_0, a_4, r_2)
	}), gopurs_runtime.Apply(f_1, gopurs_runtime.Apply2(Get_Main_unsafeGet(), gopurs_runtime.StrWithCodeUnits("foo", 3), r_2)))
}

func Get_Main_unsafeGet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeGet
}

func Get_Main_unsafeSet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeSet
}
