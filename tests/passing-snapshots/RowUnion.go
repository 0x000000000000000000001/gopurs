package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

type GRec_Main_1035769376 = struct {
	P_x int64
	P_y bool
}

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

type GRec_Main_2432556600 = struct {
	P_x int64
	P_y int64
	P_z int64
}

type GRec_Main_4248693533 = struct {
	P_y int64
	P_z int64
}

type GRec_Main_492968965 = struct {
	P_y bool
}

func Get_Main_Subrow_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Subrow_dollar_Dict(func() struct {
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
			}{}

			return clone
		}())
	})
}

func Get_Main_subrow() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_subrow)
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = func() gopurs_runtime.Value {
			orig := struct{}{}
			_ = orig
			return gopurs_runtime.RecordDict0()
		}()
	})
	return cache_Main__dollar_dict_0
}

func Get_Main_merge() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_merge)
}

func Get_Main_merge__1491593848() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2432556600(Call_Main_merge__1491593848(UnboxRec_Main_2095945983(__eta_norm_1_0_box), UnboxRec_Main_4248693533(__eta_norm_0_1_box)))
	})
}

func Get_Main_merge__3377232248() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1035769376(Call_Main_merge__3377232248(func() struct {
			P_x int64
		} {
			orig := __eta_norm_1_0_box
			_ = orig
			clone := struct {
				P_x int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
					clone.P_x = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_x = gopurs_runtime.RecordGet(orig, "x").IntVal
			return clone
		}(), func() struct {
			P_y bool
		} {
			orig := __eta_norm_0_1_box
			_ = orig
			clone := struct {
				P_y bool
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "y" {
					clone.P_y = (recordProjection_data.V0.IntVal) != (0)
					return clone
				}
			}
			clone.P_y = (gopurs_runtime.RecordGet(orig, "y").IntVal) != (0)
			return clone
		}()))
	})
}

func Get_Main_merge__3852545688() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2432556600(Call_Main_merge__3852545688(func() struct {
			P_x int64
		} {
			orig := __eta_norm_1_0_box
			_ = orig
			clone := struct {
				P_x int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
					clone.P_x = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_x = gopurs_runtime.RecordGet(orig, "x").IntVal
			return clone
		}(), UnboxRec_Main_4248693533(__eta_norm_0_1_box)))
	})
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
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
				}(), func() gopurs_runtime.Value {
					orig := __callback_arg_2
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Bool(orig.P_y))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_492968965) gopurs_runtime.Value](__callback_fn_0))
		}()
	})
	return cache_Main_test1
}

func Get_Main_mergeWithExtras() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_mergeWithExtras)
}

func Get_Main_mergeWithExtras__4233076402() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1990794148(Call_Main_mergeWithExtras__4233076402(func() struct {
			P_x int64
		} {
			orig := __eta_norm_1_0_box
			_ = orig
			clone := struct {
				P_x int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
					clone.P_x = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_x = gopurs_runtime.RecordGet(orig, "x").IntVal
			return clone
		}(), UnboxRec_Main_1990794148(__eta_norm_0_1_box)))
	})
}

func Get_Main_withDefaults() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_withDefaults)
}

func Get_Main_withDefaults__2003225508() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2432556600(Call_Main_withDefaults__2003225508(UnboxRec_Main_2095945983(p_0_box)))
	})
}

func Get_Main_withDefaults__2150179108() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2432556600(Call_Main_withDefaults__2150179108(func() struct {
			P_x int64
		} {
			orig := p_0_box
			_ = orig
			clone := struct {
				P_x int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
					clone.P_x = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_x = gopurs_runtime.RecordGet(orig, "x").IntVal
			return clone
		}()))
	})
}

func Get_Main_withDefaultsClosed() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_withDefaultsClosed)
}

func Get_Main_withDefaultsClosed__263075752() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2432556600(Call_Main_withDefaultsClosed__263075752(UnboxRec_Main_2095945983(p_0_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowIntImpl(UnboxRec_Main_1035769376(Get_Main_test1()).P_x)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		var __t3 string
		{
			if UnboxRec_Main_1035769376(Get_Main_test1()).P_y {
				__t3 = "true"
				goto end_branch_3
			}
		}
		{
			__t3 = "false"
		}
	end_branch_3:
		__ffi_effect_arg_4 := __t3
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
		var __t6 string
		{
			if (UnboxRec_Main_1035769376(Get_Main_test1()).P_x) == (int64(1)) {
				__t6 = "true"
				goto end_branch_6
			}
		}
		{
			__t6 = "false"
		}
	end_branch_6:
		__ffi_effect_arg_7 := __t6
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
		__callback_fn_9 := Get_Main_mergeImpl()
		__callback_arg_10 := GRec_Main_1129169819{int64(1)}
		__callback_arg_11 := GRec_Main_1990794148{int64(0), true, 42.0}
		__ffi_effect_arg_12 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_1990794148) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_10, __callback_arg_11)
			}
			return gopurs_runtime.Apply2(__callback_fn_9, func() gopurs_runtime.Value {
				orig := __callback_arg_10
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_1990794148(__callback_arg_11))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_1990794148) gopurs_runtime.Value](__callback_fn_9)), "x").IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_12)
		__callback_fn_14 := Get_Main_mergeImpl()
		__callback_arg_15 := GRec_Main_1129169819{int64(1)}
		__callback_arg_16 := GRec_Main_4248693533{int64(1), int64(1)}
		__ffi_effect_arg_17 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_15, __callback_arg_16)
			}
			return gopurs_runtime.Apply2(__callback_fn_14, func() gopurs_runtime.Value {
				orig := __callback_arg_15
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_16))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_14)), "x").IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_17)
		__callback_fn_19 := Get_Main_mergeImpl()
		__callback_arg_20 := GRec_Main_1129169819{int64(1)}
		__callback_arg_21 := GRec_Main_4248693533{int64(1), int64(1)}
		__ffi_effect_arg_22 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_20, __callback_arg_21)
			}
			return gopurs_runtime.Apply2(__callback_fn_19, func() gopurs_runtime.Value {
				orig := __callback_arg_20
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_21))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_19)), "y").IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_22)
		__callback_fn_24 := Get_Main_mergeImpl()
		__callback_arg_25 := GRec_Main_1129169819{int64(1)}
		__callback_arg_26 := GRec_Main_4248693533{int64(1), int64(1)}
		__ffi_effect_arg_27 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_25, __callback_arg_26)
			}
			return gopurs_runtime.Apply2(__callback_fn_24, func() gopurs_runtime.Value {
				orig := __callback_arg_25
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_26))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_24)), "z").IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_27)
		__callback_fn_29 := Get_Main_mergeImpl()
		__callback_arg_30 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_31 := GRec_Main_4248693533{int64(1), int64(1)}
		__ffi_effect_arg_32 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_30, __callback_arg_31)
			}
			return gopurs_runtime.Apply2(__callback_fn_29, BoxRec_Main_2095945983(__callback_arg_30), BoxRec_Main_4248693533(__callback_arg_31))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_29)), "x").IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_32)
		__callback_fn_34 := Get_Main_mergeImpl()
		__callback_arg_35 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_36 := GRec_Main_4248693533{int64(1), int64(1)}
		__ffi_effect_arg_37 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_35, __callback_arg_36)
			}
			return gopurs_runtime.Apply2(__callback_fn_34, BoxRec_Main_2095945983(__callback_arg_35), BoxRec_Main_4248693533(__callback_arg_36))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_34)), "y").IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_37)
		__callback_fn_39 := Get_Main_mergeImpl()
		__callback_arg_40 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_41 := GRec_Main_4248693533{int64(1), int64(1)}
		__ffi_effect_arg_42 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_40, __callback_arg_41)
			}
			return gopurs_runtime.Apply2(__callback_fn_39, BoxRec_Main_2095945983(__callback_arg_40), BoxRec_Main_4248693533(__callback_arg_41))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_39)), "z").IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_42)
		__callback_fn_44 := Get_Main_mergeImpl()
		__callback_arg_45 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_46 := GRec_Main_4248693533{int64(1), int64(1)}
		__ffi_effect_arg_47 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_45, __callback_arg_46)
			}
			return gopurs_runtime.Apply2(__callback_fn_44, BoxRec_Main_2095945983(__callback_arg_45), BoxRec_Main_4248693533(__callback_arg_46))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_44)), "x").IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_47)
		__callback_fn_49 := Get_Main_mergeImpl()
		__callback_arg_50 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_51 := GRec_Main_4248693533{int64(1), int64(1)}
		__ffi_effect_arg_52 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_50, __callback_arg_51)
			}
			return gopurs_runtime.Apply2(__callback_fn_49, BoxRec_Main_2095945983(__callback_arg_50), BoxRec_Main_4248693533(__callback_arg_51))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_49)), "y").IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_52)
		__callback_fn_54 := Get_Main_mergeImpl()
		__callback_arg_55 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_56 := GRec_Main_4248693533{int64(1), int64(1)}
		__ffi_effect_arg_57 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_55, __callback_arg_56)
			}
			return gopurs_runtime.Apply2(__callback_fn_54, BoxRec_Main_2095945983(__callback_arg_55), BoxRec_Main_4248693533(__callback_arg_56))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_54)), "z").IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_57)
		__ffi_effect_arg_59 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_59)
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

func Call_Main_Subrow_dollar_Dict(x_0 struct{}) gopurs_runtime.Value {
	return func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordDict0()
	}()
}

func Call_Main_subrow(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict0()
}

func Call_Main_merge(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Get_Main_mergeImpl()
}

func Call_Main_merge__1491593848(__eta_norm_1_0 GRec_Main_2095945983, __eta_norm_0_1 GRec_Main_4248693533) GRec_Main_2432556600 {
	__callback_fn_0 := Get_Main_mergeImpl()
	__callback_arg_1 := __eta_norm_1_0
	__callback_arg_2 := __eta_norm_0_1
	return UnboxRec_Main_2432556600(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, BoxRec_Main_2095945983(__callback_arg_1), BoxRec_Main_4248693533(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_0)))
}

func Call_Main_merge__3377232248(__eta_norm_1_0 GRec_Main_1129169819, __eta_norm_0_1 GRec_Main_492968965) GRec_Main_1035769376 {
	__callback_fn_0 := Get_Main_mergeImpl()
	__callback_arg_1 := __eta_norm_1_0
	__callback_arg_2 := __eta_norm_0_1
	return UnboxRec_Main_1035769376(func(__native_callback func(GRec_Main_1129169819, GRec_Main_492968965) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
			orig := __callback_arg_1
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
		}(), func() gopurs_runtime.Value {
			orig := __callback_arg_2
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Bool(orig.P_y))
		}())
	}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_492968965) gopurs_runtime.Value](__callback_fn_0)))
}

func Call_Main_merge__3852545688(__eta_norm_1_0 GRec_Main_1129169819, __eta_norm_0_1 GRec_Main_4248693533) GRec_Main_2432556600 {
	__callback_fn_0 := Get_Main_mergeImpl()
	__callback_arg_1 := __eta_norm_1_0
	__callback_arg_2 := __eta_norm_0_1
	return UnboxRec_Main_2432556600(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
			orig := __callback_arg_1
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
		}(), BoxRec_Main_4248693533(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_0)))
}

func Call_Main_mergeWithExtras(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Get_Main_mergeImpl()
}

func Call_Main_mergeWithExtras__4233076402(__eta_norm_1_0 GRec_Main_1129169819, __eta_norm_0_1 GRec_Main_1990794148) GRec_Main_1990794148 {
	__callback_fn_0 := Get_Main_mergeImpl()
	__callback_arg_1 := __eta_norm_1_0
	__callback_arg_2 := __eta_norm_0_1
	return UnboxRec_Main_1990794148(func(__native_callback func(GRec_Main_1129169819, GRec_Main_1990794148) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
			orig := __callback_arg_1
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
		}(), BoxRec_Main_1990794148(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_1990794148) gopurs_runtime.Value](__callback_fn_0)))
}

func Call_Main_withDefaults(dict_0_0 gopurs_runtime.Value, p_1 gopurs_runtime.Value) gopurs_runtime.Value {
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

func Call_Main_withDefaults__2003225508(p_0 GRec_Main_2095945983) GRec_Main_2432556600 {
	__callback_fn_0 := Get_Main_mergeImpl()
	__callback_arg_1 := p_0
	__callback_arg_2 := GRec_Main_4248693533{int64(1), int64(1)}
	return UnboxRec_Main_2432556600(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, BoxRec_Main_2095945983(__callback_arg_1), BoxRec_Main_4248693533(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_0)))
}

func Call_Main_withDefaults__2150179108(p_0 GRec_Main_1129169819) GRec_Main_2432556600 {
	__callback_fn_0 := Get_Main_mergeImpl()
	__callback_arg_1 := p_0
	__callback_arg_2 := GRec_Main_4248693533{int64(1), int64(1)}
	return UnboxRec_Main_2432556600(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
			orig := __callback_arg_1
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
		}(), BoxRec_Main_4248693533(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_0)))
}

func Call_Main_withDefaultsClosed(dict_0_0 gopurs_runtime.Value, dict_1_1 gopurs_runtime.Value, p_2 gopurs_runtime.Value) gopurs_runtime.Value {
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

func Call_Main_withDefaultsClosed__263075752(p_0 GRec_Main_2095945983) GRec_Main_2432556600 {
	__callback_fn_0 := Get_Main_mergeImpl()
	__callback_arg_1 := p_0
	__callback_arg_2 := GRec_Main_4248693533{int64(1), int64(1)}
	return UnboxRec_Main_2432556600(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, BoxRec_Main_2095945983(__callback_arg_1), BoxRec_Main_4248693533(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_0)))
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("x", "y")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("x", "y", "z")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_1
}

var cache___gopurs_record_keys_Main_2 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("y", "z")

func Get___gopurs_record_keys_Main_2() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_2
}

func UnboxRec_Main_1035769376(orig gopurs_runtime.Value) GRec_Main_1035769376 {
	_ = orig
	clone := struct {
		P_x int64
		P_y bool
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "x" && recordProjection_keys.K1 == "y") {
			clone.P_x = recordProjection_value0.IntVal
			clone.P_y = (recordProjection_value1.IntVal) != (0)
			return clone
		}
	}
	clone.P_x = gopurs_runtime.RecordGet(orig, "x").IntVal
	clone.P_y = (gopurs_runtime.RecordGet(orig, "y").IntVal) != (0)
	return clone
}

func UnboxRec_Main_1990794148(orig gopurs_runtime.Value) GRec_Main_1990794148 {
	_ = orig
	clone := struct {
		P_x int64
		P_y bool
		P_z float64
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 == Get___gopurs_record_keys_Main_1() || (recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "x" && recordProjection_data.RecordKeys3.K1 == "y" && recordProjection_data.RecordKeys3.K2 == "z") {
			clone.P_x = recordProjection_data.V0.IntVal
			clone.P_y = (recordProjection_data.V1.IntVal) != (0)
			clone.P_z = recordProjection_data.V2.FloatVal()
			return clone
		}
	}
	clone.P_x = gopurs_runtime.RecordGet(orig, "x").IntVal
	clone.P_y = (gopurs_runtime.RecordGet(orig, "y").IntVal) != (0)
	clone.P_z = gopurs_runtime.RecordGet(orig, "z").FloatVal()
	return clone
}

func UnboxRec_Main_2095945983(orig gopurs_runtime.Value) GRec_Main_2095945983 {
	_ = orig
	clone := struct {
		P_x int64
		P_y int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "x" && recordProjection_keys.K1 == "y") {
			clone.P_x = recordProjection_value0
			clone.P_y = recordProjection_value1
			return clone
		}
	}
	clone.P_x = gopurs_runtime.RecordGet(orig, "x").IntVal
	clone.P_y = gopurs_runtime.RecordGet(orig, "y").IntVal
	return clone
}

func UnboxRec_Main_2432556600(orig gopurs_runtime.Value) GRec_Main_2432556600 {
	_ = orig
	clone := struct {
		P_x int64
		P_y int64
		P_z int64
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 == Get___gopurs_record_keys_Main_1() || (recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "x" && recordProjection_data.RecordKeys3.K1 == "y" && recordProjection_data.RecordKeys3.K2 == "z") {
			clone.P_x = recordProjection_data.V0.IntVal
			clone.P_y = recordProjection_data.V1.IntVal
			clone.P_z = recordProjection_data.V2.IntVal
			return clone
		}
	}
	clone.P_x = gopurs_runtime.RecordGet(orig, "x").IntVal
	clone.P_y = gopurs_runtime.RecordGet(orig, "y").IntVal
	clone.P_z = gopurs_runtime.RecordGet(orig, "z").IntVal
	return clone
}

func UnboxRec_Main_4248693533(orig gopurs_runtime.Value) GRec_Main_4248693533 {
	_ = orig
	clone := struct {
		P_y int64
		P_z int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_2() || (recordProjection_keys != nil && recordProjection_keys.K0 == "y" && recordProjection_keys.K1 == "z") {
			clone.P_y = recordProjection_value0
			clone.P_z = recordProjection_value1
			return clone
		}
	}
	clone.P_y = gopurs_runtime.RecordGet(orig, "y").IntVal
	clone.P_z = gopurs_runtime.RecordGet(orig, "z").IntVal
	return clone
}

func BoxRec_Main_1035769376(orig GRec_Main_1035769376) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_x), gopurs_runtime.Bool(orig.P_y))
}

func BoxRec_Main_1990794148(orig GRec_Main_1990794148) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_x), gopurs_runtime.Bool(orig.P_y), gopurs_runtime.Float(orig.P_z))
}

func BoxRec_Main_2095945983(orig GRec_Main_2095945983) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_x), gopurs_runtime.Int(orig.P_y))
}

func BoxRec_Main_2432556600(orig GRec_Main_2432556600) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_x), gopurs_runtime.Int(orig.P_y), gopurs_runtime.Int(orig.P_z))
}

func BoxRec_Main_4248693533(orig GRec_Main_4248693533) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_4, gopurs_runtime.Int(orig.P_y), gopurs_runtime.Int(orig.P_z))
}

func Get_Main_mergeImpl() gopurs_runtime.Value {
	return _Gopurs_Main_MergeImpl
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("x")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("y")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("x", "y")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys3("x", "y", "z")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys2("y", "z")
