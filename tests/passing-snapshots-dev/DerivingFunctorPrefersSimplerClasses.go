package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_MonoAndBi() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_MonoAndBi)
}

func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Test1)
}

func Get_Main_MonoAndPro() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_MonoAndPro)
}

func Get_Main_Test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Test3)
}

var cache_Main_derived_Functor_14 gopurs_runtime.Value
var once_Main_derived_Functor_14 sync.Once

func Get_Main_derived_Functor_14() gopurs_runtime.Value {
	once_Main_derived_Functor_14.Do(func() {
		cache_Main_derived_Functor_14 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return _dollar_m_1
		})}))}
	})
	return cache_Main_derived_Functor_14
}

var cache_Main_derived_Functor_19 gopurs_runtime.Value
var once_Main_derived_Functor_19 sync.Once

func Get_Main_derived_Functor_19() gopurs_runtime.Value {
	once_Main_derived_Functor_19.Do(func() {
		cache_Main_derived_Functor_19 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return _dollar_m_1
		})}))}
	})
	return cache_Main_derived_Functor_19
}

var cache_Main_derived_Functor_28 gopurs_runtime.Value
var once_Main_derived_Functor_28 sync.Once

func Get_Main_derived_Functor_28() gopurs_runtime.Value {
	once_Main_derived_Functor_28.Do(func() {
		cache_Main_derived_Functor_28 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return _dollar_m_1
		})}))}
	})
	return cache_Main_derived_Functor_28
}

var cache_Main_derived_Functor_33 gopurs_runtime.Value
var once_Main_derived_Functor_33 sync.Once

func Get_Main_derived_Functor_33() gopurs_runtime.Value {
	once_Main_derived_Functor_33.Do(func() {
		cache_Main_derived_Functor_33 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return _dollar_m_1
		})}))}
	})
	return cache_Main_derived_Functor_33
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
	})
}

func Call_Main_MonoAndBi(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_Test1(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_MonoAndPro(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_Test3(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}
