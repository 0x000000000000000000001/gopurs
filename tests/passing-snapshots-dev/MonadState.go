package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_get() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_get)
}

func Get_Main_put() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_put(gopurs_runtime.CoerceToStruct[Constructor_Main_MonadState[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

//go:noinline
func Get_Main_Tuple() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

func Get_Main_State() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_showTuple() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_showTuple)
}

func Get_Main_runState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(s_0_box gopurs_runtime.Value, _arg3_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer(Call_Main_runState(s_0_box, _arg3_1_box))}
	})
}

var cache_Main_bindState gopurs_runtime.Value
var once_Main_bindState sync.Once

func Get_Main_bindState() gopurs_runtime.Value {
	once_Main_bindState.Do(func() {
		cache_Main_bindState = gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Main_applyState()
		}), gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(s_2 gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_3_0 := gopurs_runtime.Apply(f_0, s_2)
				return gopurs_runtime.Apply(gopurs_runtime.Apply(g_1, (*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_0.UnsafePtr).V1), (*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_0.UnsafePtr).V0)
			})
		})}))}
	})
	return cache_Main_bindState
}

var cache_Main_applyState gopurs_runtime.Value
var once_Main_applyState sync.Once

func Get_Main_applyState() gopurs_runtime.Value {
	once_Main_applyState.Do(func() {
		cache_Main_applyState = gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Main_functorState()
		}), Call_Control_Monad_ap(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Main_monadState()))}))}
	})
	return cache_Main_applyState
}

var cache_Main_applicativeState gopurs_runtime.Value
var once_Main_applicativeState sync.Once

func Get_Main_applicativeState() gopurs_runtime.Value {
	once_Main_applicativeState.Do(func() {
		cache_Main_applicativeState = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Main_applyState()
		}), gopurs_runtime.Func(func(a_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(s_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, s_1, a_0}))}
			})
		})}))}
	})
	return cache_Main_applicativeState
}

var cache_Main_monadState gopurs_runtime.Value
var once_Main_monadState sync.Once

func Get_Main_monadState() gopurs_runtime.Value {
	once_Main_monadState.Do(func() {
		cache_Main_monadState = gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Monad[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Main_applicativeState()
		}), gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Main_bindState()
		})}))}
	})
	return cache_Main_monadState
}

var cache_Main_functorState gopurs_runtime.Value
var once_Main_functorState sync.Once

func Get_Main_functorState() gopurs_runtime.Value {
	once_Main_functorState.Do(func() {
		cache_Main_functorState = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, Call_Control_Monad_liftM1(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Main_monadState()))}))}
	})
	return cache_Main_functorState
}

var cache_Main_monadStateState gopurs_runtime.Value
var once_Main_monadStateState sync.Once

func Get_Main_monadStateState() gopurs_runtime.Value {
	once_Main_monadStateState.Do(func() {
		cache_Main_monadStateState = gopurs_runtime.Value{Type: 9, IntVal: 2980279296, UnsafePtr: unsafe.Pointer((&Constructor_Main_MonadState[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Main_monadState()
		}), gopurs_runtime.Func(func(s_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, s_0, s_0}))}
		}), gopurs_runtime.Func(func(s_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_unused2_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, s_0, Get_Data_Unit_unit()}))}
			})
		})}))}
	})
	return cache_Main_monadStateState
}

func Get_Main_modify() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_modify(gopurs_runtime.CoerceToStruct[Constructor_Main_MonadState[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Main_showTuple(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showUnit()))})), gopurs_runtime.Value{Type: 9, IntVal: 3562159846, UnsafePtr: unsafe.Pointer((&Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1)), Get_Data_Unit_unit()}))})
		_unused12_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused12_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

type Constructor_Main_Tuple[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
	V1 T_b
}

type Constructor_Main_State[T_s any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_MonadState[T_s any, T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d006f006e0061006400530074006100740065
func init() {
	gopurs_runtime.RegisterValueDict(2980279296, "Constructor_Main_MonadState", "Monad0", "get", "put")
}

func Call_Main_get(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "get")
}

func Call_Main_put(dict_0 *Constructor_Main_MonadState[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V2
}

func Call_Main_showTuple(dict_0_0 gopurs_runtime.Value, dict_1_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_arg0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(", gopurs_runtime.Apply(Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dict_0_0)), (*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_2.UnsafePtr).V0).StrVal(), ", ", gopurs_runtime.Apply(Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dict_1_1)), (*Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_2.UnsafePtr).V1).StrVal()), ")"))
	})}))}
}

func Call_Main_runState(s_0 gopurs_runtime.Value, _arg3_1 gopurs_runtime.Value) *Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply(_arg3_1, s_0))
}

func Call_Main_modify(dict_0_0 *Constructor_Main_MonadState[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	var _dollar_cse_1_1_0 *Constructor_Control_Bind_Bind[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dict_0_0.V0, gopurs_runtime.Value{}), "Bind1"), gopurs_runtime.Value{}))
	_ = _dollar_cse_1_1_0
	_dollar_cse_2_2_1 := dict_0_0.V1
	return gopurs_runtime.Func(func(f_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Call_Control_Bind_bind(_dollar_cse_1_1_0), _dollar_cse_2_2_1, gopurs_runtime.Func(func(s_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(dict_0_0.V2, gopurs_runtime.Apply(f_3, s_4))
		}))
	})
}
