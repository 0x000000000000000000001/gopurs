package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_go__map gopurs_runtime.Value
var once_Main_go__map sync.Once

func Get_Main_go__map() gopurs_runtime.Value {
	once_Main_go__map.Do(func() {
		cache_Main_go__map = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()).V0
	})
	return cache_Main_go__map
}

var cache_Main_apply gopurs_runtime.Value
var once_Main_apply sync.Once

func Get_Main_apply() gopurs_runtime.Value {
	once_Main_apply.Do(func() {
		cache_Main_apply = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_applyEffect()).V1
	})
	return cache_Main_apply
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

func Get_Main_T() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_T)
}

func Get_Main_T__3985564026() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_T__3985564026)
}

func Get_Main_runT() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runT)
}

func Get_Main_runT__3985564026() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_runT__3985564026)
}

var cache_Main_functorT gopurs_runtime.Value
var once_Main_functorT sync.Once

func Get_Main_functorT() gopurs_runtime.Value {
	once_Main_functorT.Do(func() {
		cache_Main_functorT = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				a_prime__2_0 := gopurs_runtime.Apply(v_1, gopurs_runtime.Value{})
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
		cache_Main_applyT = gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorT()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorT()))}
		}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				f_prime__2_0 := gopurs_runtime.Apply(v_0, gopurs_runtime.Value{})
				a_prime__3_1 := gopurs_runtime.Apply(v1_1, gopurs_runtime.Value{})
				return gopurs_runtime.Apply(f_prime__2_0, a_prime__3_1)
			})
		})}))}
	})
	return cache_Main_applyT
}

var cache_Main_bindT gopurs_runtime.Value
var once_Main_bindT sync.Once

func Get_Main_bindT() gopurs_runtime.Value {
	once_Main_bindT.Do(func() {
		cache_Main_bindT = gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main_applyT()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Main_applyT()))}
		}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				x_2_0 := gopurs_runtime.Apply(v_0, gopurs_runtime.Value{})
				return gopurs_runtime.Apply2(f_1, x_2_0, gopurs_runtime.Value{})
			})
		})}))}
	})
	return cache_Main_bindT
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Main_bindT()).V1
	})
	return cache_Main_discard
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
		x_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = x_1_1
		x_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
		_ = x_2_2
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_T(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Exec_Main_T__3985564026(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(x_0, gopurs_runtime.Value{})
}

func Call_Main_T__3985564026(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_runT(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return v_0
}

func Exec_Main_runT__3985564026(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(v_0, gopurs_runtime.Value{})
}

func Call_Main_runT__3985564026(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return v_0
}
