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

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_logShow() gopurs_runtime.Value {
	return Get_Effect_Console_logShow__2985308633()
}

func Get_Main_logShow1() gopurs_runtime.Value {
	return Get_Effect_Console_logShow__2082991662()
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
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

func Get_Main_merge3() gopurs_runtime.Value {
	return Get_Main_mergeImpl()
}

func Get_Main_merge4() gopurs_runtime.Value {
	return Get_Main_mergeImpl()
}

func Get_Main_mergeWithExtras() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_mergeWithExtras)
}

var cache_Main_mergeWithExtras1 gopurs_runtime.Value
var once_Main_mergeWithExtras1 sync.Once

func Get_Main_mergeWithExtras1() gopurs_runtime.Value {
	once_Main_mergeWithExtras1.Do(func() {
		cache_Main_mergeWithExtras1 = Call_Main_merge(gopurs_runtime.Value{})
	})
	return cache_Main_mergeWithExtras1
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

var cache_Main_withDefaults1 gopurs_runtime.Value
var once_Main_withDefaults1 sync.Once

func Get_Main_withDefaults1() gopurs_runtime.Value {
	once_Main_withDefaults1.Do(func() {
		cache_Main_withDefaults1 = gopurs_runtime.Apply(Get_Main_withDefaults(), gopurs_runtime.Value{})
	})
	return cache_Main_withDefaults1
}

var cache_Main_withDefaults2 gopurs_runtime.Value
var once_Main_withDefaults2 sync.Once

func Get_Main_withDefaults2() gopurs_runtime.Value {
	once_Main_withDefaults2.Do(func() {
		cache_Main_withDefaults2 = gopurs_runtime.Apply(Get_Main_withDefaults(), gopurs_runtime.Value{})
	})
	return cache_Main_withDefaults2
}

func Get_Main_withDefaultsClosed() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_withDefaultsClosed)
}

var cache_Main_withDefaultsClosed1 gopurs_runtime.Value
var once_Main_withDefaultsClosed1 sync.Once

func Get_Main_withDefaultsClosed1() gopurs_runtime.Value {
	once_Main_withDefaultsClosed1.Do(func() {
		cache_Main_withDefaultsClosed1 = gopurs_runtime.Apply2(Get_Main_withDefaultsClosed(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main_withDefaultsClosed1
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(Get_Main_test1(), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		var __t2 string
		{
			if (gopurs_runtime.RecordGet(Get_Main_test1(), "y").IntVal) != (0) {
				__t2 = "true"
				goto end_branch_2
			}
		}
		{
			__t2 = "false"
		}
	end_branch_2:
		_dollar___unused_1_1 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t2), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		var __t4 string
		{
			if (gopurs_runtime.RecordGet(Get_Main_test1(), "x").IntVal) == (int64(1)) {
				__t4 = "true"
				goto end_branch_4
			}
		}
		{
			__t4 = "false"
		}
	end_branch_4:
		_dollar___unused_2_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t4), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		_dollar___unused_3_5 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Call_Main_merge(gopurs_runtime.Value{}), func() gopurs_runtime.Value {
			orig := struct {
				P_x int64
			}{int64(1)}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
		}(), BoxRec_Main_1990794148(GRec_Main_1990794148{int64(0), true, 42.0})), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_5
		__callback_fn_7 := Get_Main_mergeImpl()
		__callback_arg_8 := GRec_Main_1129169819{int64(1)}
		__callback_arg_9 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_4_6 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_8, __callback_arg_9)
			}
			return gopurs_runtime.Apply2(__callback_fn_7, func() gopurs_runtime.Value {
				orig := __callback_arg_8
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_9))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_7)), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_6
		__callback_fn_11 := Get_Main_mergeImpl()
		__callback_arg_12 := GRec_Main_1129169819{int64(1)}
		__callback_arg_13 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_5_10 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_12, __callback_arg_13)
			}
			return gopurs_runtime.Apply2(__callback_fn_11, func() gopurs_runtime.Value {
				orig := __callback_arg_12
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_13))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_11)), "y").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_10
		__callback_fn_15 := Get_Main_mergeImpl()
		__callback_arg_16 := GRec_Main_1129169819{int64(1)}
		__callback_arg_17 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_6_14 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_16, __callback_arg_17)
			}
			return gopurs_runtime.Apply2(__callback_fn_15, func() gopurs_runtime.Value {
				orig := __callback_arg_16
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_x))
			}(), BoxRec_Main_4248693533(__callback_arg_17))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1129169819, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_15)), "z").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_6_14
		__callback_fn_19 := Get_Main_mergeImpl()
		__callback_arg_20 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_21 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_7_18 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_20, __callback_arg_21)
			}
			return gopurs_runtime.Apply2(__callback_fn_19, BoxRec_Main_2095945983(__callback_arg_20), BoxRec_Main_4248693533(__callback_arg_21))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_19)), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_18
		__callback_fn_23 := Get_Main_mergeImpl()
		__callback_arg_24 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_25 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_8_22 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_24, __callback_arg_25)
			}
			return gopurs_runtime.Apply2(__callback_fn_23, BoxRec_Main_2095945983(__callback_arg_24), BoxRec_Main_4248693533(__callback_arg_25))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_23)), "y").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_22
		__callback_fn_27 := Get_Main_mergeImpl()
		__callback_arg_28 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_29 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_9_26 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_28, __callback_arg_29)
			}
			return gopurs_runtime.Apply2(__callback_fn_27, BoxRec_Main_2095945983(__callback_arg_28), BoxRec_Main_4248693533(__callback_arg_29))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_27)), "z").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_9_26
		__callback_fn_31 := Get_Main_mergeImpl()
		__callback_arg_32 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_33 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_10_30 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_32, __callback_arg_33)
			}
			return gopurs_runtime.Apply2(__callback_fn_31, BoxRec_Main_2095945983(__callback_arg_32), BoxRec_Main_4248693533(__callback_arg_33))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_31)), "x").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_10_30
		__callback_fn_35 := Get_Main_mergeImpl()
		__callback_arg_36 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_37 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_11_34 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_36, __callback_arg_37)
			}
			return gopurs_runtime.Apply2(__callback_fn_35, BoxRec_Main_2095945983(__callback_arg_36), BoxRec_Main_4248693533(__callback_arg_37))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_35)), "y").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_11_34
		__callback_fn_39 := Get_Main_mergeImpl()
		__callback_arg_40 := GRec_Main_2095945983{int64(1), int64(2)}
		__callback_arg_41 := GRec_Main_4248693533{int64(1), int64(1)}
		_dollar___unused_12_38 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_40, __callback_arg_41)
			}
			return gopurs_runtime.Apply2(__callback_fn_39, BoxRec_Main_2095945983(__callback_arg_40), BoxRec_Main_4248693533(__callback_arg_41))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2095945983, GRec_Main_4248693533) gopurs_runtime.Value](__callback_fn_39)), "z").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_38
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
