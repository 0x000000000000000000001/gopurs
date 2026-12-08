package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_fooIsSymbol gopurs_runtime.Value
var once_Main_fooIsSymbol sync.Once

func Get_Main_fooIsSymbol() gopurs_runtime.Value {
	once_Main_fooIsSymbol.Do(func() {
		cache_Main_fooIsSymbol = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("foo", 3)
		})}))}
	})
	return cache_Main_fooIsSymbol
}

func Get_Main_set() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictIsSymbol_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_set(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box))
	})
}

var cache_Main_setFoo gopurs_runtime.Value
var once_Main_setFoo sync.Once

func Get_Main_setFoo() gopurs_runtime.Value {
	once_Main_setFoo.Do(func() {
		cache_Main_setFoo = gopurs_runtime.Apply3(Call_Main_set(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main_fooIsSymbol())), gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})
	})
	return cache_Main_setFoo
}

func Get_Main_get() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictIsSymbol_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_get(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box))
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
	return gopurs_runtime.Func(func(dictIsSymbol_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_lens(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box))
	})
}

func Get_Main_fooLens() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictFunctor_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_fooLens(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_0_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply6(Call_Main_lens(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main_fooIsSymbol())), gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}, Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(int64(1))))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(Get_Main_getFoo(), gopurs_runtime.Apply2(Get_Main_setFoo(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(int64(1)))))), gopurs_runtime.Value{})
	})
}

func Call_Main_set(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]) gopurs_runtime.Value {
	reflectSymbol_1_0 := Call_Data_Symbol_reflectSymbol(dictIsSymbol_0)
	return gopurs_runtime.Func3(func(_dollar___unused_2 gopurs_runtime.Value, _dollar___unused_3 gopurs_runtime.Value, l_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(reflectSymbol_1_0, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(l_4.IntVal)), UnsafePtr: nil})))
	})
}

func Call_Main_get(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]) gopurs_runtime.Value {
	reflectSymbol_1_0 := Call_Data_Symbol_reflectSymbol(dictIsSymbol_0)
	return gopurs_runtime.Func2(func(_dollar___unused_2 gopurs_runtime.Value, l_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Main_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(reflectSymbol_1_0, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(l_3.IntVal)), UnsafePtr: nil})))
	})
}

func Call_Main_lens(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]) gopurs_runtime.Value {
	set1_1_0 := gopurs_runtime.Apply2(Call_Main_set(dictIsSymbol_0), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	reflectSymbol_2_1 := Call_Data_Symbol_reflectSymbol(dictIsSymbol_0)
	return gopurs_runtime.Func3(func(_dollar___unused_3 gopurs_runtime.Value, _dollar___unused_4 gopurs_runtime.Value, dictFunctor_5 gopurs_runtime.Value) gopurs_runtime.Value {
		go__map_6_2 := Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](dictFunctor_5))
		return gopurs_runtime.Func3(func(l_7 gopurs_runtime.Value, f_8 gopurs_runtime.Value, r_9 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_10_3 := gopurs_runtime.Apply(set1_1_0, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(l_7.IntVal)), UnsafePtr: nil})
			return gopurs_runtime.Apply2(go__map_6_2, gopurs_runtime.Func(func(a_11 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2(__local_var_10_3, a_11, r_9)
			}), gopurs_runtime.Apply(f_8, gopurs_runtime.Apply2(Get_Main_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(reflectSymbol_2_1, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(l_7.IntVal)), UnsafePtr: nil})), r_9)))
		})
	})
}

func Call_Main_fooLens(dictFunctor_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply4(Call_Main_lens(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main_fooIsSymbol())), gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(dictFunctor_0)}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})
}

func Get_Main_unsafeGet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeGet
}

func Get_Main_unsafeSet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeSet
}
