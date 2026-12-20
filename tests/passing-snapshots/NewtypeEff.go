package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_T() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_T)
}

var cache_Main_functorT gopurs_runtime.Value
var once_Main_functorT sync.Once

func Get_Main_functorT() gopurs_runtime.Value {
	once_Main_functorT.Do(func() {
		cache_Main_functorT = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, _arg0_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				a_prime__2_0 := gopurs_runtime.Apply(_arg0_1, gopurs_runtime.Value{})
				return gopurs_runtime.Apply(f_0, a_prime__2_0)
			})
		})}))}
	})
	return cache_Main_functorT
}

var cache_Main_applyT gopurs_runtime.Value
var once_Main_applyT sync.Once

func Get_Main_applyT() gopurs_runtime.Value {
	once_Main_applyT.Do(func() {
		cache_Main_applyT = gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorT()))}
		}), gopurs_runtime.Func2(func(_arg0_0 gopurs_runtime.Value, _arg2_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				f_prime__2_0 := gopurs_runtime.Apply(_arg0_0, gopurs_runtime.Value{})
				a_prime__3_1 := gopurs_runtime.Apply(_arg2_1, gopurs_runtime.Value{})
				return gopurs_runtime.Apply(f_prime__2_0, a_prime__3_1)
			})
		})}))}
	})
	return cache_Main_applyT
}

func Get_Main_runT() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runT)
}

func Get_Main_runT__3985564026() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runT__3985564026)
}

var cache_Main_bindT gopurs_runtime.Value
var once_Main_bindT sync.Once

func Get_Main_bindT() gopurs_runtime.Value {
	once_Main_bindT.Do(func() {
		cache_Main_bindT = gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main_applyT()))}
		}), gopurs_runtime.Func2(func(_arg0_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				x_2_0 := gopurs_runtime.Apply(_arg0_0, gopurs_runtime.Value{})
				return gopurs_runtime.Apply2(f_1, x_2_0, gopurs_runtime.Value{})
			})
		})}))}
	})
	return cache_Main_bindT
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Done"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		__ffi_effect_arg_5 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
	})
}

func Call_Main_T(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_runT(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return _arg0_0
}

func Call_Main_runT__3985564026(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return _arg0_0
}
