package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1129169819 = struct {
	P_x int64
}

type GRec_Main_1990794148 = struct {
	P_x int64
	P_y bool
	P_z float64
}

type GRec_Main_2095945983 = struct {
	P_x int64
	P_y int64
}

type GRec_Main_4248693533 = struct {
	P_y int64
	P_z int64
}

type GRec_Main_492968965 = struct {
	P_y bool
}

func Get_Main_merge() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_merge)
}

func Get_Main_mergeWithExtras() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_mergeWithExtras)
}

var cache_Main_test1 gopurs_runtime.Value
var once_Main_test1 sync.Once

func Get_Main_test1() gopurs_runtime.Value {
	once_Main_test1.Do(func() {
		cache_Main_test1 = func() gopurs_runtime.Value {
			__callback_fn_0 := Get_Main_mergeImpl()
			__callback_arg_1 := GRec_Main_1129169819{int64(1)}
			__callback_arg_2 := GRec_Main_492968965{true}
			return func(__native_callback func(GRec_Main_1129169819, GRec_Main_492968965) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_1, __callback_arg_2)
				}
				return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
					orig := __callback_arg_1
					_ = orig
					return gopurs_runtime.RecordDict1("x", gopurs_runtime.Int(orig.P_x))
				}(), func() gopurs_runtime.Value {
					orig := __callback_arg_2
					_ = orig
					return gopurs_runtime.RecordDict1("y", gopurs_runtime.Bool(orig.P_y))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_492968965) gopurs_runtime.Value](__callback_fn_0))
		}()
	})
	return cache_Main_test1
}

func Get_Main_withDefaults() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_withDefaults)
}

func Get_Main_withDefaultsClosed() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_withDefaultsClosed)
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.RecordGet(Get_Main_test1(), "x").IntVal))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool((gopurs_runtime.RecordGet(Get_Main_test1(), "y").IntVal) != (0))), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool((gopurs_runtime.RecordGet(Get_Main_test1(), "x").IntVal) == (int64(1)))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Call_Main_merge(gopurs_runtime.Value{}), func() gopurs_runtime.Value {
			orig := struct {
				P_x int64
			}{int64(1)}
			_ = orig
			return gopurs_runtime.RecordDict1("x", gopurs_runtime.Int(orig.P_x))
		}(), BoxRec_Main_1990794148(GRec_Main_1990794148{int64(0), true, 42.0})), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		__callback_fn_6 := Get_Main_mergeImpl()
		__callback_arg_7 := GRec_Main_1129169819{int64(1)}
		__callback_arg_8 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_5_5 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_7, __callback_arg_8)
			}
			return gopurs_runtime.Apply2(__callback_fn_6, func() gopurs_runtime.Value {
				orig := __callback_arg_7
				_ = orig
				return gopurs_runtime.RecordDict1("x", gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_8))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_6)), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		__callback_fn_10 := Get_Main_mergeImpl()
		__callback_arg_11 := GRec_Main_1129169819{int64(1)}
		__callback_arg_12 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_6_9 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_11, __callback_arg_12)
			}
			return gopurs_runtime.Apply2(__callback_fn_10, func() gopurs_runtime.Value {
				orig := __callback_arg_11
				_ = orig
				return gopurs_runtime.RecordDict1("x", gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_12))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_10)), "y").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_6_9
		__callback_fn_14 := Get_Main_mergeImpl()
		__callback_arg_15 := GRec_Main_1129169819{int64(1)}
		__callback_arg_16 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_7_13 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_15, __callback_arg_16)
			}
			return gopurs_runtime.Apply2(__callback_fn_14, func() gopurs_runtime.Value {
				orig := __callback_arg_15
				_ = orig
				return gopurs_runtime.RecordDict1("x", gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_16))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_14)), "z").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_13
		__callback_fn_18 := Get_Main_mergeImpl()
		__callback_arg_19 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_20 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_8_17 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_19, __callback_arg_20)
			}
			return gopurs_runtime.Apply2(__callback_fn_18, BoxRec_Main_2095945983(__callback_arg_19), BoxRec_Main_4248693533(__callback_arg_20))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_18)), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_17
		__callback_fn_22 := Get_Main_mergeImpl()
		__callback_arg_23 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_24 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_9_21 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_23, __callback_arg_24)
			}
			return gopurs_runtime.Apply2(__callback_fn_22, BoxRec_Main_2095945983(__callback_arg_23), BoxRec_Main_4248693533(__callback_arg_24))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_22)), "y").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_9_21
		__callback_fn_26 := Get_Main_mergeImpl()
		__callback_arg_27 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_28 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_10_25 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_27, __callback_arg_28)
			}
			return gopurs_runtime.Apply2(__callback_fn_26, BoxRec_Main_2095945983(__callback_arg_27), BoxRec_Main_4248693533(__callback_arg_28))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_26)), "z").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_10_25
		__callback_fn_30 := Get_Main_mergeImpl()
		__callback_arg_31 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_32 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_11_29 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_31, __callback_arg_32)
			}
			return gopurs_runtime.Apply2(__callback_fn_30, BoxRec_Main_2095945983(__callback_arg_31), BoxRec_Main_4248693533(__callback_arg_32))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_30)), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_11_29
		__callback_fn_34 := Get_Main_mergeImpl()
		__callback_arg_35 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_36 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_12_33 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_35, __callback_arg_36)
			}
			return gopurs_runtime.Apply2(__callback_fn_34, BoxRec_Main_2095945983(__callback_arg_35), BoxRec_Main_4248693533(__callback_arg_36))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_34)), "y").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_33
		__callback_fn_38 := Get_Main_mergeImpl()
		__callback_arg_39 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_40 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_13_37 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_39, __callback_arg_40)
			}
			return gopurs_runtime.Apply2(__callback_fn_38, BoxRec_Main_2095945983(__callback_arg_39), BoxRec_Main_4248693533(__callback_arg_40))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_38)), "z").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_37
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Proxy[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Subrow[T_r any, T_s any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0053007500620072006f0077
func init() {
	gopurs_runtime.RegisterValueDict(3309093968, "Constructor_Main_Subrow")
}

func Call_Main_merge(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Get_Main_mergeImpl()
}

func Call_Main_mergeWithExtras(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Main_merge(gopurs_runtime.Value{})
}

func Call_Main_withDefaults(_dollar___unused_0 gopurs_runtime.Value, p_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__callback_fn_0 := Get_Main_mergeImpl()
	__callback_arg_1 := p_1
	__callback_arg_2 := GRec_Main_4248693533{int64(1), int64(1)}
	return func(__native_callback func(gopurs_runtime.Value, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, __callback_arg_1, BoxRec_Main_4248693533(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_0))
}

func Call_Main_withDefaultsClosed(_dollar___unused_0 gopurs_runtime.Value, _dollar___unused_1 gopurs_runtime.Value, p_2 gopurs_runtime.Value) gopurs_runtime.Value {
	__callback_fn_0 := Get_Main_mergeImpl()
	__callback_arg_1 := p_2
	__callback_arg_2 := GRec_Main_4248693533{int64(1), int64(1)}
	return func(__native_callback func(gopurs_runtime.Value, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, __callback_arg_1, BoxRec_Main_4248693533(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_0))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func BoxRec_Main_1990794148(orig GRec_Main_1990794148) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict3("x", "y", "z", gopurs_runtime.Int(orig.P_x), gopurs_runtime.Bool(orig.P_y), gopurs_runtime.Float(orig.P_z))
}

func BoxRec_Main_2095945983(orig GRec_Main_2095945983) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Int(orig.P_x), gopurs_runtime.Int(orig.P_y))
}

func BoxRec_Main_4248693533(orig GRec_Main_4248693533) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(orig.P_y), gopurs_runtime.Int(orig.P_z))
}

func Get_Main_mergeImpl() gopurs_runtime.Value {
	return _Gopurs_Main_MergeImpl
}
