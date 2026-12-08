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

var cache_Main_merge1 gopurs_runtime.Value
var once_Main_merge1 sync.Once

func Get_Main_merge1() gopurs_runtime.Value {
	once_Main_merge1.Do(func() {
		cache_Main_merge1 = Call_Main_merge(gopurs_runtime.Value{})
	})
	return cache_Main_merge1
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
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(Get_Main_test1(), "x").IntVal)))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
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
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t3), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		var __t5 string
		{
			if (gopurs_runtime.RecordGet(Get_Main_test1(), "x").IntVal) == (int64(1)) {
				__t5 = "true"
				goto end_branch_5
			}
		}
		{
			__t5 = "false"
		}
	end_branch_5:
		_dollar___unused_3_4 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t5), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
		_dollar___unused_4_6 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Call_Main_merge(gopurs_runtime.Value{}), func() gopurs_runtime.Value {
			orig := struct {
				P_x int64
			}{int64(1)}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
		}(), BoxRec_Main_1990794148(GRec_Main_1990794148{int64(0), true, 42.0})), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_6
		__callback_fn_8 := Get_Main_mergeImpl()
		__callback_arg_9 := GRec_Main_1129169819{int64(1)}
		__callback_arg_10 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_5_7 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_9, __callback_arg_10)
			}
			return gopurs_runtime.Apply2(__callback_fn_8, func() gopurs_runtime.Value {
				orig := __callback_arg_9
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_10))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_8)), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		__callback_fn_12 := Get_Main_mergeImpl()
		__callback_arg_13 := GRec_Main_1129169819{int64(1)}
		__callback_arg_14 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_6_11 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_13, __callback_arg_14)
			}
			return gopurs_runtime.Apply2(__callback_fn_12, func() gopurs_runtime.Value {
				orig := __callback_arg_13
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_14))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_12)), "y").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_6_11
		__callback_fn_16 := Get_Main_mergeImpl()
		__callback_arg_17 := GRec_Main_1129169819{int64(1)}
		__callback_arg_18 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_7_15 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_17, __callback_arg_18)
			}
			return gopurs_runtime.Apply2(__callback_fn_16, func() gopurs_runtime.Value {
				orig := __callback_arg_17
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_18))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_16)), "z").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_15
		__callback_fn_20 := Get_Main_mergeImpl()
		__callback_arg_21 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_22 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_8_19 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_21, __callback_arg_22)
			}
			return gopurs_runtime.Apply2(__callback_fn_20, BoxRec_Main_2095945983(__callback_arg_21), BoxRec_Main_4248693533(__callback_arg_22))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_20)), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_19
		__callback_fn_24 := Get_Main_mergeImpl()
		__callback_arg_25 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_26 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_9_23 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_25, __callback_arg_26)
			}
			return gopurs_runtime.Apply2(__callback_fn_24, BoxRec_Main_2095945983(__callback_arg_25), BoxRec_Main_4248693533(__callback_arg_26))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_24)), "y").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_9_23
		__callback_fn_28 := Get_Main_mergeImpl()
		__callback_arg_29 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_30 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_10_27 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_29, __callback_arg_30)
			}
			return gopurs_runtime.Apply2(__callback_fn_28, BoxRec_Main_2095945983(__callback_arg_29), BoxRec_Main_4248693533(__callback_arg_30))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_28)), "z").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_10_27
		__callback_fn_32 := Get_Main_mergeImpl()
		__callback_arg_33 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_34 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_11_31 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_33, __callback_arg_34)
			}
			return gopurs_runtime.Apply2(__callback_fn_32, BoxRec_Main_2095945983(__callback_arg_33), BoxRec_Main_4248693533(__callback_arg_34))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_32)), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_11_31
		__callback_fn_36 := Get_Main_mergeImpl()
		__callback_arg_37 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_38 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_12_35 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_37, __callback_arg_38)
			}
			return gopurs_runtime.Apply2(__callback_fn_36, BoxRec_Main_2095945983(__callback_arg_37), BoxRec_Main_4248693533(__callback_arg_38))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_36)), "y").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_35
		__callback_fn_40 := Get_Main_mergeImpl()
		__callback_arg_41 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_42 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_13_39 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_41, __callback_arg_42)
			}
			return gopurs_runtime.Apply2(__callback_fn_40, BoxRec_Main_2095945983(__callback_arg_41), BoxRec_Main_4248693533(__callback_arg_42))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_40)), "z").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_39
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
