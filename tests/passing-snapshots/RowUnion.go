package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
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

func Get_Main_merge1() gopurs_runtime.Value {
	return Get_Main_mergeImpl()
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

func Get_Main_withDefaults() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_withDefaults)
}

func Get_Main_withDefaultsClosed() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_withDefaultsClosed)
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(Get_Main_test1(), "x").IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		var __t3 string
		{
			if (gopurs_runtime.RecordGet(Get_Main_test1(), "y").IntVal) != (0) {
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
			if (gopurs_runtime.RecordGet(Get_Main_test1(), "x").IntVal) == (int64(1)) {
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

func Call_Main_merge(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Get_Main_mergeImpl()
}

func Call_Main_mergeWithExtras(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Get_Main_mergeImpl()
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

func BoxRec_Main_1990794148(orig GRec_Main_1990794148) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_x), gopurs_runtime.Bool(orig.P_y), gopurs_runtime.Float(orig.P_z))
}

func BoxRec_Main_2095945983(orig GRec_Main_2095945983) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_x), gopurs_runtime.Int(orig.P_y))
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

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys3("x", "y", "z")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys2("x", "y")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys2("y", "z")
