package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1632667294 = struct {
	P_active bool
	P_id     int64
	P_name   string
}

type GRec_Main_1761247651 = struct {
	P_retained string
}

type GRec_Main_2694069982 = struct {
	P_active bool
	P_before float64
	P_id     int64
	P_name   string
	P_nested GRec_Main_1761247651
}

type GRec_Main_2767016185 = struct {
	P_active bool
	P_extra  int64
	P_id     int64
	P_name   string
}

type GRec_Main_2892032524 = struct {
	P_active bool
	P_id     int64
	P_name   string
	P_tail   bool
	P_values []int64
	P_z      string
}

var cache_Main_retainedIsSymbol gopurs_runtime.Value
var once_Main_retainedIsSymbol sync.Once

func Get_Main_retainedIsSymbol() gopurs_runtime.Value {
	once_Main_retainedIsSymbol.Do(func() {
		cache_Main_retainedIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("retained", 8)
		}))
	})
	return cache_Main_retainedIsSymbol
}

func Call_Main_eqRec___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (gopurs_runtime.RecordGet(ra_0, "retained").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "retained").StrVal())
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqRec___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqRec
}

var cache_Main_showRecord gopurs_runtime.Value
var once_Main_showRecord sync.Once

func Get_Main_showRecord() gopurs_runtime.Value {
	once_Main_showRecord.Do(func() {
		cache_Main_showRecord = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))
	})
	return cache_Main_showRecord
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main_showArray
}

func Get_Main_makeC() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2892032524(Call_Main_makeC(n_0_box.IntVal))
	})
}

func Get_Main_runC() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runC(n_0_box.IntVal))
	})
}

func Get_Main_makeB() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2694069982(Call_Main_makeB(n_0_box.IntVal))
	})
}

func Get_Main_runB() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runB(n_0_box.IntVal))
	})
}

func Get_Main_makeA() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2767016185(Call_Main_makeA(n_0_box.IntVal))
	})
}

func Get_Main_runA() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runA(n_0_box.IntVal))
	})
}

func Get_Main_firstSummary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1632667294(Call_Main_firstSummary(n_0_box.IntVal))
	})
}

func Get_Main_callDynamic() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_callDynamic(f_0_box, value_1_box))
	})
}

//go:noinline
func Get_Main_callDynamic__1326697050() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_callDynamic__1326697050(func(boxedFn gopurs_runtime.Value) func(GRec_Main_2694069982) struct {
			V0 string
			V1 GRec_Main_1632667294
			V2 bool
		} { if _native, _ok := gopurs_runtime.FunctionData[func(struct {
			P_active bool
			P_before float64
			P_id     int64
			P_name   string
			P_nested struct {
				P_retained string
			}
		}) struct {
			V0 string
			V1 struct {
				P_active bool
				P_id     int64
				P_name   string
			}
			V2 bool
		}](boxedFn); _ok {
			return _native
		}; return func(fnArg0 GRec_Main_2694069982) struct {
			V0 string
			V1 GRec_Main_1632667294
			V2 bool
		} { return func() struct {
			V0 string
			V1 struct {
				P_active bool
				P_id     int64
				P_name   string
			}
			V2 bool
		} {
			_v := gopurs_runtime.Apply(boxedFn, BoxRec_Main_2694069982(fnArg0))
			if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
				return struct {
					V0 string
					V1 struct {
						P_active bool
						P_id     int64
						P_name   string
					}
					V2 bool
				}{V0: "", V1: UnboxRec_Main_1632667294((*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0), V2: true}
			}
			if _v.UnsafePtr == nil {
				return struct {
					V0 string
					V1 struct {
						P_active bool
						P_id     int64
						P_name   string
					}
					V2 bool
				}{}
			}
			return struct {
				V0 string
				V1 struct {
					P_active bool
					P_id     int64
					P_name   string
				}
				V2 bool
			}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0.StrVal(), V1: struct {
				P_active bool
				P_id     int64
				P_name   string
			}{}, V2: false}
		}() } }(f_unused_0_box), UnboxRec_Main_2694069982(value_1_box)))
	})
}

//go:noinline
func Get_Main_callDynamic__1974792538() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_unused_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_callDynamic__1974792538(func(boxedFn gopurs_runtime.Value) func(GRec_Main_2767016185) struct {
			V0 string
			V1 GRec_Main_1632667294
			V2 bool
		} { if _native, _ok := gopurs_runtime.FunctionData[func(struct {
			P_active bool
			P_extra  int64
			P_id     int64
			P_name   string
		}) struct {
			V0 string
			V1 struct {
				P_active bool
				P_id     int64
				P_name   string
			}
			V2 bool
		}](boxedFn); _ok {
			return _native
		}; return func(fnArg0 GRec_Main_2767016185) struct {
			V0 string
			V1 GRec_Main_1632667294
			V2 bool
		} { return func() struct {
			V0 string
			V1 struct {
				P_active bool
				P_id     int64
				P_name   string
			}
			V2 bool
		} {
			_v := gopurs_runtime.Apply(boxedFn, BoxRec_Main_2767016185(fnArg0))
			if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
				return struct {
					V0 string
					V1 struct {
						P_active bool
						P_id     int64
						P_name   string
					}
					V2 bool
				}{V0: "", V1: UnboxRec_Main_1632667294((*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0), V2: true}
			}
			if _v.UnsafePtr == nil {
				return struct {
					V0 string
					V1 struct {
						P_active bool
						P_id     int64
						P_name   string
					}
					V2 bool
				}{}
			}
			return struct {
				V0 string
				V1 struct {
					P_active bool
					P_id     int64
					P_name   string
				}
				V2 bool
			}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0.StrVal(), V1: struct {
				P_active bool
				P_id     int64
				P_name   string
			}{}, V2: false}
		}() } }(f_unused_0_box), UnboxRec_Main_2767016185(value_1_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_runA(int64(5))
		result_1_1 := (__local_var_0_0) == (int64(25))
		_ = result_1_1
		message_2_2 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(25)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_0_0))
		__local_var_3_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_2_2))
		_ = __local_var_3_3
		var __t5 gopurs_runtime.Value
		if (result_1_1) != (true) {
			__t5 = __local_var_3_3
		} else {
			__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_4_4 := __t5
		_dollar___unused_5_7 := gopurs_runtime.Apply(__local_var_4_4, gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		_dollar___unused_5_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_2_2), gopurs_runtime.Bool(result_1_1), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		__local_var_6_8 := Call_Main_runB(int64(5))
		result_7_9 := (__local_var_6_8) == (int64(18))
		_ = result_7_9
		message_8_10 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(18)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_8))
		__local_var_9_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_10))
		_ = __local_var_9_11
		var __t14 gopurs_runtime.Value
		if (result_7_9) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_9_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_dollar___unused_10_13 := __t14
		_ = _dollar___unused_10_13
		_dollar___unused_10_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_8_10), gopurs_runtime.Bool(result_7_9), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		__local_var_11_15 := Call_Main_runC(int64(5))
		result_12_16 := (__local_var_11_15) == (int64(25))
		_ = result_12_16
		message_13_17 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(25)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_11_15))
		__local_var_14_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_17))
		_ = __local_var_14_18
		var __t21 gopurs_runtime.Value
		if (result_12_16) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_14_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_20 := __t21
		_ = _dollar___unused_15_20
		_dollar___unused_15_19 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_13_17), gopurs_runtime.Bool(result_12_16), gopurs_runtime.Value{})
		_ = _dollar___unused_15_19
		__local_var_16_22 := Call_Main_runA(int64(-1))
		result_17_23 := (__local_var_16_22) == (int64(-1))
		_ = result_17_23
		message_18_24 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_16_22))
		__local_var_19_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_24))
		_ = __local_var_19_25
		var __t28 gopurs_runtime.Value
		if (result_17_23) != (true) {
			__t28 = gopurs_runtime.Apply(__local_var_19_25, gopurs_runtime.Value{})
		} else {
			__t28 = Get_Data_Unit_unit()
		}
		_dollar___unused_20_27 := __t28
		_ = _dollar___unused_20_27
		_dollar___unused_20_26 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_18_24), gopurs_runtime.Bool(result_17_23), gopurs_runtime.Value{})
		_ = _dollar___unused_20_26
		__local_var_21_29 := Call_Main_runB(int64(-1))
		result_22_30 := (__local_var_21_29) == (int64(-1))
		_ = result_22_30
		message_23_31 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_21_29))
		__local_var_24_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_31))
		_ = __local_var_24_32
		var __t35 gopurs_runtime.Value
		if (result_22_30) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_24_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_34 := __t35
		_ = _dollar___unused_25_34
		_dollar___unused_25_33 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_31), gopurs_runtime.Bool(result_22_30), gopurs_runtime.Value{})
		_ = _dollar___unused_25_33
		__local_var_26_36 := Call_Main_runC(int64(-1))
		result_27_37 := (__local_var_26_36) == (int64(-1))
		_ = result_27_37
		message_28_38 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_26_36))
		__local_var_29_39 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_38))
		_ = __local_var_29_39
		var __t42 gopurs_runtime.Value
		if (result_27_37) != (true) {
			__t42 = gopurs_runtime.Apply(__local_var_29_39, gopurs_runtime.Value{})
		} else {
			__t42 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_41 := __t42
		_ = _dollar___unused_30_41
		_dollar___unused_30_40 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_38), gopurs_runtime.Bool(result_27_37), gopurs_runtime.Value{})
		_ = _dollar___unused_30_40
		__local_var_31_43 := Call_Main_runA(int64(9))
		result_32_44 := (__local_var_31_43) == (int64(37))
		_ = result_32_44
		message_33_45 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(37)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_31_43))
		__local_var_34_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_45))
		_ = __local_var_34_46
		var __t49 gopurs_runtime.Value
		if (result_32_44) != (true) {
			__t49 = gopurs_runtime.Apply(__local_var_34_46, gopurs_runtime.Value{})
		} else {
			__t49 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_48 := __t49
		_ = _dollar___unused_35_48
		_dollar___unused_35_47 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_45), gopurs_runtime.Bool(result_32_44), gopurs_runtime.Value{})
		_ = _dollar___unused_35_47
		__local_var_36_50 := Call_Main_runB(int64(5))
		result_37_51 := (__local_var_36_50) == (int64(18))
		_ = result_37_51
		message_38_52 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(18)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_36_50))
		__local_var_39_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_52))
		_ = __local_var_39_53
		var __t56 gopurs_runtime.Value
		if (result_37_51) != (true) {
			__t56 = gopurs_runtime.Apply(__local_var_39_53, gopurs_runtime.Value{})
		} else {
			__t56 = Get_Data_Unit_unit()
		}
		_dollar___unused_40_55 := __t56
		_ = _dollar___unused_40_55
		_dollar___unused_40_54 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_38_52), gopurs_runtime.Bool(result_37_51), gopurs_runtime.Value{})
		_ = _dollar___unused_40_54
		__local_var_41_57 := Call_Main_runC(int64(10))
		result_42_58 := (__local_var_41_57) == (int64(40))
		_ = result_42_58
		message_43_59 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(40)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_41_57))
		__local_var_44_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_59))
		_ = __local_var_44_60
		var __t63 gopurs_runtime.Value
		if (result_42_58) != (true) {
			__t63 = gopurs_runtime.Apply(__local_var_44_60, gopurs_runtime.Value{})
		} else {
			__t63 = Get_Data_Unit_unit()
		}
		_dollar___unused_45_62 := __t63
		_ = _dollar___unused_45_62
		_dollar___unused_45_61 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_43_59), gopurs_runtime.Bool(result_42_58), gopurs_runtime.Value{})
		_ = _dollar___unused_45_61
		_dollar___unused_46_64 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(42)))), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_46_64
		__callback_fn_66 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show")
		__callback_arg_67 := GRec_Main_1761247651{"keep"}
		__callback_fn_68 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show")
		__callback_arg_69 := GRec_Main_1761247651{"keep"}
		_dollar___unused_47_65 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1761247651) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_67)
			}
			return gopurs_runtime.Apply(__callback_fn_66, func() gopurs_runtime.Value {
				orig := __callback_arg_67
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_retained))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_1761247651) gopurs_runtime.Value](__callback_fn_66)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1761247651) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_69)
			}
			return gopurs_runtime.Apply(__callback_fn_68, func() gopurs_runtime.Value {
				orig := __callback_arg_69
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_retained))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_1761247651) gopurs_runtime.Value](__callback_fn_68)).StrVal())), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_47_65
		__local_var_48_70 := []int64{int64(1), int64(2), int64(3)}
		__local_var_49_71 := []int64{int64(1), int64(2), int64(3)}
		arrayEq_arg_73 := __local_var_49_71
		_ = arrayEq_arg_73
		arrayEq_arg_74 := __local_var_48_70
		_ = arrayEq_arg_74
		result_50_72 := func() bool {
			arrayEq_leftValue := arrayEq_arg_73
			arrayEq_rightValue := arrayEq_arg_74
			arrayEq_left_75 := arrayEq_leftValue
			_ = arrayEq_left_75
			arrayEq_right_75 := arrayEq_rightValue
			_ = arrayEq_right_75
			return gopurs_runtime.EqualIntArray(arrayEq_left_75, arrayEq_right_75)
			return true
		}()
		_ = result_50_72
		message_51_75 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_48_70)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_49_71)).StrVal())
		__local_var_52_76 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_75))
		_ = __local_var_52_76
		var __t79 gopurs_runtime.Value
		if (result_50_72) != (true) {
			__t79 = gopurs_runtime.Apply(__local_var_52_76, gopurs_runtime.Value{})
		} else {
			__t79 = Get_Data_Unit_unit()
		}
		_dollar___unused_53_78 := __t79
		_ = _dollar___unused_53_78
		_dollar___unused_53_77 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_51_75), gopurs_runtime.Bool(result_50_72), gopurs_runtime.Value{})
		_ = _dollar___unused_53_77
		_dollar___unused_54_80 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("alpha"), "\x0aActual:   ", Data_Show_ShowStringImpl("alpha"))), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_54_80
		__local_var_55_81 := Call_Main_callDynamic__1974792538(nil, GRec_Main_2767016185{true, int64(42), int64(-3), "alpha"})
		result_56_82 := (__local_var_55_81) == ("negative")
		_ = result_56_82
		message_57_83 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("negative"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_55_81))
		__local_var_58_84 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_83))
		_ = __local_var_58_84
		var __t87 gopurs_runtime.Value
		if (result_56_82) != (true) {
			__t87 = gopurs_runtime.Apply(__local_var_58_84, gopurs_runtime.Value{})
		} else {
			__t87 = Get_Data_Unit_unit()
		}
		_dollar___unused_59_86 := __t87
		_ = _dollar___unused_59_86
		_dollar___unused_59_85 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_57_83), gopurs_runtime.Bool(result_56_82), gopurs_runtime.Value{})
		_ = _dollar___unused_59_85
		__local_var_60_88 := Call_Main_callDynamic__1326697050(nil, GRec_Main_2694069982{false, 1.25, int64(3), "beta", GRec_Main_1761247651{"keep"}})
		result_61_89 := (__local_var_60_88) == ("beta")
		_ = result_61_89
		message_62_90 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("beta"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_60_88))
		__local_var_63_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_62_90))
		_ = __local_var_63_91
		var __t94 gopurs_runtime.Value
		if (result_61_89) != (true) {
			__t94 = gopurs_runtime.Apply(__local_var_63_91, gopurs_runtime.Value{})
		} else {
			__t94 = Get_Data_Unit_unit()
		}
		_dollar___unused_64_93 := __t94
		_ = _dollar___unused_64_93
		_dollar___unused_64_92 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_62_90), gopurs_runtime.Bool(result_61_89), gopurs_runtime.Value{})
		_ = _dollar___unused_64_92
		saved_65_95 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Worker_decode(func(record struct {
				P_active bool
				P_extra  int64
				P_id     int64
				P_name   string
			}) struct {
				P_active bool
				P_id     int64
				P_name   string
			} {
				return struct {
					P_active bool
					P_id     int64
					P_name   string
				}{record.P_active, record.P_id, record.P_name}
			}(struct {
				P_active bool
				P_extra  int64
				P_id     int64
				P_name   string
			}{true, int64(42), int64(3), "alpha"}))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_1632667294(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}())
		refRd_st_97 := gopurs_runtime.AsEffectRef(saved_65_95)
		refRd_st_97.Mu.Lock()
		refRd_val_97 := refRd_st_97.Val
		refRd_st_97.Mu.Unlock()
		held_66_96 := refRd_val_97
		_ = held_66_96
		var __t99 string
		{
			if held_66_96.Type == 9 && held_66_96.IntVal == 2465973597 {
				__t99 = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(held_66_96.UnsafePtr).V0, "name").StrVal()
				goto end_branch_99
			}
		}
		{
			if held_66_96.Type == 9 && held_66_96.IntVal == 3711209382 {
				__t99 = ""
				goto end_branch_99
			}
		}
		{
			__t99 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_99:
		__local_var_67_98 := __t99
		result_68_100 := (__local_var_67_98) == ("alpha")
		_ = result_68_100
		message_69_101 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("alpha"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_67_98))
		__local_var_70_102 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_69_101))
		_ = __local_var_70_102
		var __t105 gopurs_runtime.Value
		if (result_68_100) != (true) {
			__t105 = gopurs_runtime.Apply(__local_var_70_102, gopurs_runtime.Value{})
		} else {
			__t105 = Get_Data_Unit_unit()
		}
		_dollar___unused_71_104 := __t105
		_ = _dollar___unused_71_104
		_dollar___unused_71_103 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_69_101), gopurs_runtime.Bool(result_68_100), gopurs_runtime.Value{})
		_ = _dollar___unused_71_103
		first_72_106 := Call_Main_firstSummary(int64(7))
		result_73_107 := (first_72_106.P_id) == (int64(8))
		_ = result_73_107
		message_74_108 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_72_106.P_id))
		__local_var_75_109 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_74_108))
		_ = __local_var_75_109
		var __t112 gopurs_runtime.Value
		if (result_73_107) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_75_109, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_dollar___unused_76_111 := __t112
		_ = _dollar___unused_76_111
		_dollar___unused_76_110 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_74_108), gopurs_runtime.Bool(result_73_107), gopurs_runtime.Value{})
		_ = _dollar___unused_76_110
		result_77_113 := (first_72_106.P_name) == ("alpha")
		_ = result_77_113
		message_78_114 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("alpha"), "\x0aActual:   ", Data_Show_ShowStringImpl(first_72_106.P_name))
		__local_var_79_115 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_78_114))
		_ = __local_var_79_115
		var __t118 gopurs_runtime.Value
		if (result_77_113) != (true) {
			__t118 = gopurs_runtime.Apply(__local_var_79_115, gopurs_runtime.Value{})
		} else {
			__t118 = Get_Data_Unit_unit()
		}
		_dollar___unused_80_117 := __t118
		_ = _dollar___unused_80_117
		_dollar___unused_80_116 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_78_114), gopurs_runtime.Bool(result_77_113), gopurs_runtime.Value{})
		_ = _dollar___unused_80_116
		var __t120 string
		{
			if first_72_106.P_active {
				__t120 = "Expected: true\x0aActual:   true"
				goto end_branch_120
			}
		}
		{
			__t120 = "Expected: true\x0aActual:   false"
		}
	end_branch_120:
		message_81_119 := __t120
		__local_var_82_121 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_81_119))
		_ = __local_var_82_121
		var __t124 gopurs_runtime.Value
		if (first_72_106.P_active) != (true) {
			__t124 = gopurs_runtime.Apply(__local_var_82_121, gopurs_runtime.Value{})
		} else {
			__t124 = Get_Data_Unit_unit()
		}
		_dollar___unused_83_123 := __t124
		_ = _dollar___unused_83_123
		_dollar___unused_83_122 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_81_119), gopurs_runtime.Bool(first_72_106.P_active), gopurs_runtime.Value{})
		_ = _dollar___unused_83_122
		missing_84_125 := Call_Main_firstSummary(int64(-1))
		result_85_126 := (missing_84_125.P_id) == (int64(-1))
		_ = result_85_126
		message_86_127 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(missing_84_125.P_id))
		__local_var_87_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_86_127))
		_ = __local_var_87_128
		var __t131 gopurs_runtime.Value
		if (result_85_126) != (true) {
			__t131 = gopurs_runtime.Apply(__local_var_87_128, gopurs_runtime.Value{})
		} else {
			__t131 = Get_Data_Unit_unit()
		}
		_dollar___unused_88_130 := __t131
		_ = _dollar___unused_88_130
		_dollar___unused_88_129 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_86_127), gopurs_runtime.Bool(result_85_126), gopurs_runtime.Value{})
		_ = _dollar___unused_88_129
		result_89_132 := (missing_84_125.P_active) != (true)
		_ = result_89_132
		var __t134 string
		{
			if missing_84_125.P_active {
				__t134 = "Expected: false\x0aActual:   true"
				goto end_branch_134
			}
		}
		{
			__t134 = "Expected: false\x0aActual:   false"
		}
	end_branch_134:
		message_90_133 := __t134
		__local_var_91_135 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_90_133))
		_ = __local_var_91_135
		var __t138 gopurs_runtime.Value
		if (result_89_132) != (true) {
			__t138 = gopurs_runtime.Apply(__local_var_91_135, gopurs_runtime.Value{})
		} else {
			__t138 = Get_Data_Unit_unit()
		}
		_dollar___unused_92_137 := __t138
		_ = _dollar___unused_92_137
		_dollar___unused_92_136 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_90_133), gopurs_runtime.Bool(result_89_132), gopurs_runtime.Value{})
		_ = _dollar___unused_92_136
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_makeC(n_0 int64) GRec_Main_2892032524 {
	return GRec_Main_2892032524{true, n_0, "alpha", false, []int64{int64(1), int64(2), int64(3)}, "last"}
}

func Call_Main_runC(n_0 int64) int64 {
	v_1_0 := Call_Worker_decode(func(record GRec_Main_2892032524) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2892032524{true, n_0, "alpha", false, []int64{int64(1), int64(2), int64(3)}, "last"}))
	if !(v_1_0.V2) {
		return int64(-1)
	} else {
		var __t1 int64
		{
			if v_1_0.V1.P_active {
				__t1 = int64(7)
				goto end_branch_1
			}
		}
		{
			__t1 = int64(0)
		}
	end_branch_1:
		return gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(v_1_0.V1.P_id, int64(3)), __t1)
	}
}

func Call_Main_makeB(n_0 int64) GRec_Main_2694069982 {
	return GRec_Main_2694069982{false, 1.25, n_0, "beta", GRec_Main_1761247651{"keep"}}
}

func Call_Main_runB(n_0 int64) int64 {
	v_1_0 := Call_Worker_decode(func(record GRec_Main_2694069982) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2694069982{false, 1.25, n_0, "beta", GRec_Main_1761247651{"keep"}}))
	if !(v_1_0.V2) {
		return int64(-1)
	} else {
		var __t1 int64
		{
			if v_1_0.V1.P_active {
				__t1 = int64(7)
				goto end_branch_1
			}
		}
		{
			__t1 = int64(0)
		}
	end_branch_1:
		return gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(v_1_0.V1.P_id, int64(3)), __t1)
	}
}

func Call_Main_makeA(n_0 int64) GRec_Main_2767016185 {
	return GRec_Main_2767016185{true, int64(42), n_0, "alpha"}
}

func Call_Main_runA(n_0 int64) int64 {
	v_1_0 := Call_Worker_decode(func(record GRec_Main_2767016185) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2767016185{true, int64(42), n_0, "alpha"}))
	if !(v_1_0.V2) {
		return int64(-1)
	} else {
		var __t1 int64
		{
			if v_1_0.V1.P_active {
				__t1 = int64(7)
				goto end_branch_1
			}
		}
		{
			__t1 = int64(0)
		}
	end_branch_1:
		return gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(v_1_0.V1.P_id, int64(3)), __t1)
	}
}

func Call_Main_firstSummary(n_0 int64) GRec_Main_1632667294 {
	v_1_0 := Call_Worker_decode(func(record GRec_Main_2767016185) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2767016185{true, int64(42), n_0, "alpha"}))
	if !(v_1_0.V2) {
		return GRec_Main_1632667294{false, int64(-1), ""}
	} else {
		return v_1_0.V1
	}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("active", "id", "name")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_0
}

func Call_Main_callDynamic(f_0 gopurs_runtime.Value, value_1 gopurs_runtime.Value) string {
	v_2_0 := gopurs_runtime.Apply(f_0, value_1)
	_ = v_2_0
	{
		if v_2_0.Type == 9 && v_2_0.IntVal == 3711209382 {
			return (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0.StrVal()
		}
	}
	{
		if v_2_0.Type == 9 && v_2_0.IntVal == 2465973597 {
			return func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V2
					}
				}
				return gopurs_runtime.RecordGet(_rec, "name")
			}((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0).StrVal()
		}
	}
	{
		return gopurs_runtime.Fail[string]("Failed pattern match")
	}
}

func Call_Main_callDynamic__1326697050(f_unused_0 func(GRec_Main_2694069982) struct {
	V0 string
	V1 GRec_Main_1632667294
	V2 bool
}, value_1 GRec_Main_2694069982) string {
	v_2_0 := Call_Worker_decode(func(record GRec_Main_2694069982) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(value_1))
	if !(v_2_0.V2) {
		return v_2_0.V0
	} else {
		return v_2_0.V1.P_name
	}
}

func Call_Main_callDynamic__1974792538(f_unused_0 func(GRec_Main_2767016185) struct {
	V0 string
	V1 GRec_Main_1632667294
	V2 bool
}, value_1 GRec_Main_2767016185) string {
	v_2_0 := Call_Worker_decode(func(record GRec_Main_2767016185) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(value_1))
	if !(v_2_0.V2) {
		return v_2_0.V0
	} else {
		return v_2_0.V1.P_name
	}
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys5 = gopurs_runtime.InternRecordKeys5("active", "before", "id", "name", "nested")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys5 {
	return cache___gopurs_record_keys_Main_1
}

var cache___gopurs_record_keys_Main_2 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("active", "extra", "id", "name")

func Get___gopurs_record_keys_Main_2() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_2
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func UnboxRec_Main_1632667294(orig gopurs_runtime.Value) GRec_Main_1632667294 {
	_ = orig
	clone := struct {
		P_active bool
		P_id     int64
		P_name   string
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 == Get___gopurs_record_keys_Main_0() || (recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "active" && recordProjection_data.RecordKeys3.K1 == "id" && recordProjection_data.RecordKeys3.K2 == "name") {
			clone.P_active = (recordProjection_data.V0.IntVal) != (0)
			clone.P_id = recordProjection_data.V1.IntVal
			clone.P_name = recordProjection_data.V2.StrVal()
			return clone
		}
	}
	clone.P_active = (gopurs_runtime.RecordGet(orig, "active").IntVal) != (0)
	clone.P_id = gopurs_runtime.RecordGet(orig, "id").IntVal
	clone.P_name = gopurs_runtime.RecordGet(orig, "name").StrVal()
	return clone
}

func UnboxRec_Main_2694069982(orig gopurs_runtime.Value) GRec_Main_2694069982 {
	_ = orig
	clone := struct {
		P_active bool
		P_before float64
		P_id     int64
		P_name   string
		P_nested struct {
			P_retained string
		}
	}{}
	clone.P_active = (gopurs_runtime.RecordGet(orig, "active").IntVal) != (0)
	clone.P_before = gopurs_runtime.RecordGet(orig, "before").FloatVal()
	clone.P_id = gopurs_runtime.RecordGet(orig, "id").IntVal
	clone.P_name = gopurs_runtime.RecordGet(orig, "name").StrVal()
	clone.P_nested = func() struct {
		P_retained string
	} {
		orig := gopurs_runtime.RecordGet(orig, "nested")
		_ = orig
		clone := struct {
			P_retained string
		}{}
		if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
			recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
			if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "retained" {
				clone.P_retained = recordProjection_data.V0.StrVal()
				return clone
			}
		}
		clone.P_retained = gopurs_runtime.RecordGet(orig, "retained").StrVal()
		return clone
	}()
	return clone
}

func UnboxRec_Main_2767016185(orig gopurs_runtime.Value) GRec_Main_2767016185 {
	_ = orig
	clone := struct {
		P_active bool
		P_extra  int64
		P_id     int64
		P_name   string
	}{}
	if orig.Type == gopurs_runtime.TypeRecord4 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData4)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys4 == Get___gopurs_record_keys_Main_2() || (recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "active" && recordProjection_data.RecordKeys4.K1 == "extra" && recordProjection_data.RecordKeys4.K2 == "id" && recordProjection_data.RecordKeys4.K3 == "name") {
			clone.P_active = (recordProjection_data.V0.IntVal) != (0)
			clone.P_extra = recordProjection_data.V1.IntVal
			clone.P_id = recordProjection_data.V2.IntVal
			clone.P_name = recordProjection_data.V3.StrVal()
			return clone
		}
	}
	clone.P_active = (gopurs_runtime.RecordGet(orig, "active").IntVal) != (0)
	clone.P_extra = gopurs_runtime.RecordGet(orig, "extra").IntVal
	clone.P_id = gopurs_runtime.RecordGet(orig, "id").IntVal
	clone.P_name = gopurs_runtime.RecordGet(orig, "name").StrVal()
	return clone
}

func BoxRec_Main_1632667294(orig GRec_Main_1632667294) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name))
}

func BoxRec_Main_2694069982(orig GRec_Main_2694069982) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape5(GopursRecordKeys_4d61696e_3, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Float(orig.P_before), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name), func() gopurs_runtime.Value {
		orig := orig.P_nested
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_retained))
	}())
}

func BoxRec_Main_2767016185(orig GRec_Main_2767016185) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_4, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_extra), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name))
}

func BoxRec_Main_2892032524(orig GRec_Main_2892032524) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name), gopurs_runtime.Bool(orig.P_tail), gopurs_runtime.IntArray(orig.P_values), gopurs_runtime.Str(orig.P_z)})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("retained")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys3("active", "id", "name")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys5("active", "before", "id", "name", "nested")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys4("active", "extra", "id", "name")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("active", "id", "name", "tail", "values", "z")
