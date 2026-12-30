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

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("retained", 8)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

func Get_Main_runA() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runA(n_0_box.IntVal))
	})
}

func Get_Main_runB() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runB(n_0_box.IntVal))
	})
}

func Get_Main_runC() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runC(n_0_box.IntVal))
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

func Get_Main_firstSummary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1632667294(Call_Main_firstSummary(n_0_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_runA(int64(5))
		message_1_1 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(25)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_0_0))
		result_2_2 := (__local_var_0_0) == (int64(25))
		_ = result_2_2
		__local_var_3_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_1_1))
		_ = __local_var_3_3
		var __t5 gopurs_runtime.Value
		if (result_2_2) != (true) {
			__t5 = __local_var_3_3
		} else {
			__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_4_4 := __t5
		_unused21_5_7 := gopurs_runtime.Apply(__local_var_4_4, gopurs_runtime.Value{})
		_ = _unused21_5_7
		__ffi_effect_arg_9 := message_1_1
		__ffi_effect_arg_10 := result_2_2
		_unused4_5_6 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_10)
		_ = _unused4_5_6
		__local_var_6_11 := Call_Main_runB(int64(5))
		message_7_12 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(18)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_11))
		result_8_13 := (__local_var_6_11) == (int64(18))
		_ = result_8_13
		__local_var_9_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_12))
		_ = __local_var_9_14
		var __t17 gopurs_runtime.Value
		if (result_8_13) != (true) {
			__t17 = gopurs_runtime.Apply(__local_var_9_14, gopurs_runtime.Value{})
		} else {
			__t17 = Get_Data_Unit_unit()
		}
		_unused21_10_16 := __t17
		_ = _unused21_10_16
		__ffi_effect_arg_19 := message_7_12
		__ffi_effect_arg_20 := result_8_13
		_unused9_10_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_ = _unused9_10_15
		__local_var_11_21 := Call_Main_runC(int64(5))
		message_12_22 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(25)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_11_21))
		result_13_23 := (__local_var_11_21) == (int64(25))
		_ = result_13_23
		__local_var_14_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_22))
		_ = __local_var_14_24
		var __t27 gopurs_runtime.Value
		if (result_13_23) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_14_24, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_unused21_15_26 := __t27
		_ = _unused21_15_26
		__ffi_effect_arg_29 := message_12_22
		__ffi_effect_arg_30 := result_13_23
		_unused14_15_25 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
		_ = _unused14_15_25
		__local_var_16_31 := Call_Main_runA(int64(-1))
		message_17_32 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_16_31))
		result_18_33 := (__local_var_16_31) == (int64(-1))
		_ = result_18_33
		__local_var_19_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_32))
		_ = __local_var_19_34
		var __t37 gopurs_runtime.Value
		if (result_18_33) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_19_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_unused21_20_36 := __t37
		_ = _unused21_20_36
		__ffi_effect_arg_39 := message_17_32
		__ffi_effect_arg_40 := result_18_33
		_unused19_20_35 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_39, __ffi_effect_arg_40)
		_ = _unused19_20_35
		__local_var_21_41 := Call_Main_runB(int64(-1))
		message_22_42 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_21_41))
		result_23_43 := (__local_var_21_41) == (int64(-1))
		_ = result_23_43
		__local_var_24_44 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_42))
		_ = __local_var_24_44
		var __t47 gopurs_runtime.Value
		if (result_23_43) != (true) {
			__t47 = gopurs_runtime.Apply(__local_var_24_44, gopurs_runtime.Value{})
		} else {
			__t47 = Get_Data_Unit_unit()
		}
		_unused21_25_46 := __t47
		_ = _unused21_25_46
		__ffi_effect_arg_49 := message_22_42
		__ffi_effect_arg_50 := result_23_43
		_unused24_25_45 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_49, __ffi_effect_arg_50)
		_ = _unused24_25_45
		__local_var_26_51 := Call_Main_runC(int64(-1))
		message_27_52 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_26_51))
		result_28_53 := (__local_var_26_51) == (int64(-1))
		_ = result_28_53
		__local_var_29_54 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_52))
		_ = __local_var_29_54
		var __t57 gopurs_runtime.Value
		if (result_28_53) != (true) {
			__t57 = gopurs_runtime.Apply(__local_var_29_54, gopurs_runtime.Value{})
		} else {
			__t57 = Get_Data_Unit_unit()
		}
		_unused21_30_56 := __t57
		_ = _unused21_30_56
		__ffi_effect_arg_59 := message_27_52
		__ffi_effect_arg_60 := result_28_53
		_unused29_30_55 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_59, __ffi_effect_arg_60)
		_ = _unused29_30_55
		__local_var_31_61 := Call_Main_runA(int64(9))
		message_32_62 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(37)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_31_61))
		result_33_63 := (__local_var_31_61) == (int64(37))
		_ = result_33_63
		__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_62))
		_ = __local_var_34_64
		var __t67 gopurs_runtime.Value
		if (result_33_63) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_unused21_35_66 := __t67
		_ = _unused21_35_66
		__ffi_effect_arg_69 := message_32_62
		__ffi_effect_arg_70 := result_33_63
		_unused46_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _unused46_35_65
		__local_var_36_71 := Call_Main_runB(int64(5))
		message_37_72 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(18)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_36_71))
		result_38_73 := (__local_var_36_71) == (int64(18))
		_ = result_38_73
		__local_var_39_74 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_37_72))
		_ = __local_var_39_74
		var __t77 gopurs_runtime.Value
		if (result_38_73) != (true) {
			__t77 = gopurs_runtime.Apply(__local_var_39_74, gopurs_runtime.Value{})
		} else {
			__t77 = Get_Data_Unit_unit()
		}
		_unused21_40_76 := __t77
		_ = _unused21_40_76
		__ffi_effect_arg_79 := message_37_72
		__ffi_effect_arg_80 := result_38_73
		_unused51_40_75 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_79, __ffi_effect_arg_80)
		_ = _unused51_40_75
		__local_var_41_81 := Call_Main_runC(int64(10))
		message_42_82 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(40)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_41_81))
		result_43_83 := (__local_var_41_81) == (int64(40))
		_ = result_43_83
		__local_var_44_84 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_82))
		_ = __local_var_44_84
		var __t87 gopurs_runtime.Value
		if (result_43_83) != (true) {
			__t87 = gopurs_runtime.Apply(__local_var_44_84, gopurs_runtime.Value{})
		} else {
			__t87 = Get_Data_Unit_unit()
		}
		_unused21_45_86 := __t87
		_ = _unused21_45_86
		__ffi_effect_arg_89 := message_42_82
		__ffi_effect_arg_90 := result_43_83
		_unused56_45_85 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_89, __ffi_effect_arg_90)
		_ = _unused56_45_85
		__ffi_effect_arg_92 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(42)))
		__ffi_effect_arg_93 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
		__callback_fn_95 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show")
		__callback_arg_96 := GRec_Main_1761247651{"keep"}
		__callback_fn_97 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show")
		__callback_arg_98 := GRec_Main_1761247651{"keep"}
		__ffi_effect_arg_99 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1761247651) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_96)
			}
			return gopurs_runtime.Apply(__callback_fn_95, func() gopurs_runtime.Value {
				orig := __callback_arg_96
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_retained))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_1761247651) gopurs_runtime.Value](__callback_fn_95)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1761247651) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_98)
			}
			return gopurs_runtime.Apply(__callback_fn_97, func() gopurs_runtime.Value {
				orig := __callback_arg_98
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_retained))
			}())
		}(gopurs_runtime.FunctionData[func(GRec_Main_1761247651) gopurs_runtime.Value](__callback_fn_97)).StrVal())
		__ffi_effect_arg_100 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_99, __ffi_effect_arg_100)
		message_48_101 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)})).StrVal())
		arrayEq_arg_103 := []int64{int64(1), int64(2), int64(3)}
		_ = arrayEq_arg_103
		arrayEq_arg_104 := []int64{int64(1), int64(2), int64(3)}
		_ = arrayEq_arg_104
		result_49_102 := func() bool {
			arrayEq_leftValue := arrayEq_arg_103
			arrayEq_rightValue := arrayEq_arg_104
			arrayEq_left_105 := arrayEq_leftValue
			_ = arrayEq_left_105
			arrayEq_right_105 := arrayEq_rightValue
			_ = arrayEq_right_105
			return gopurs_runtime.EqualIntArray(arrayEq_left_105, arrayEq_right_105)
			return true
		}()
		_ = result_49_102
		__local_var_50_105 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_101))
		_ = __local_var_50_105
		var __t108 gopurs_runtime.Value
		if (result_49_102) != (true) {
			__t108 = gopurs_runtime.Apply(__local_var_50_105, gopurs_runtime.Value{})
		} else {
			__t108 = Get_Data_Unit_unit()
		}
		_unused21_51_107 := __t108
		_ = _unused21_51_107
		__ffi_effect_arg_110 := message_48_101
		__ffi_effect_arg_111 := result_49_102
		_unused78_51_106 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_110, __ffi_effect_arg_111)
		_ = _unused78_51_106
		__ffi_effect_arg_113 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("alpha"), "\x0aActual:   ", Data_Show_ShowStringImpl("alpha"))
		__ffi_effect_arg_114 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_113, __ffi_effect_arg_114)
		__local_var_53_115 := Call_Main_callDynamic__1974792538(nil, GRec_Main_2767016185{true, int64(42), int64(-3), "alpha"})
		message_54_116 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("negative"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_53_115))
		result_55_117 := (__local_var_53_115) == ("negative")
		_ = result_55_117
		__local_var_56_118 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_116))
		_ = __local_var_56_118
		var __t121 gopurs_runtime.Value
		if (result_55_117) != (true) {
			__t121 = gopurs_runtime.Apply(__local_var_56_118, gopurs_runtime.Value{})
		} else {
			__t121 = Get_Data_Unit_unit()
		}
		_unused21_57_120 := __t121
		_ = _unused21_57_120
		__ffi_effect_arg_123 := message_54_116
		__ffi_effect_arg_124 := result_55_117
		_unused92_57_119 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_123, __ffi_effect_arg_124)
		_ = _unused92_57_119
		__local_var_58_125 := Call_Main_callDynamic__1326697050(nil, GRec_Main_2694069982{false, 1.25, int64(3), "beta", GRec_Main_1761247651{"keep"}})
		message_59_126 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("beta"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_58_125))
		result_60_127 := (__local_var_58_125) == ("beta")
		_ = result_60_127
		__local_var_61_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_59_126))
		_ = __local_var_61_128
		var __t131 gopurs_runtime.Value
		if (result_60_127) != (true) {
			__t131 = gopurs_runtime.Apply(__local_var_61_128, gopurs_runtime.Value{})
		} else {
			__t131 = Get_Data_Unit_unit()
		}
		_unused21_62_130 := __t131
		_ = _unused21_62_130
		__ffi_effect_arg_133 := message_59_126
		__ffi_effect_arg_134 := result_60_127
		_unused99_62_129 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_133, __ffi_effect_arg_134)
		_ = _unused99_62_129
		saved_63_135 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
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
		refRd_st_137 := gopurs_runtime.AsEffectRef(saved_63_135)
		refRd_st_137.Mu.Lock()
		refRd_val_137 := refRd_st_137.Val
		refRd_st_137.Mu.Unlock()
		held_64_136 := refRd_val_137
		_ = held_64_136
		var __t139 string
		{
			if held_64_136.Type == 9 && held_64_136.IntVal == 2465973597 {
				__t139 = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(held_64_136.UnsafePtr).V0, "name").StrVal()
				goto end_branch_139
			}
		}
		{
			if held_64_136.Type == 9 && held_64_136.IntVal == 3711209382 {
				__t139 = ""
				goto end_branch_139
			}
		}
		{
			__t139 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_139:
		__local_var_65_138 := __t139
		message_66_140 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("alpha"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_65_138))
		result_67_141 := (__local_var_65_138) == ("alpha")
		_ = result_67_141
		__local_var_68_142 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_140))
		_ = __local_var_68_142
		var __t145 gopurs_runtime.Value
		if (result_67_141) != (true) {
			__t145 = gopurs_runtime.Apply(__local_var_68_142, gopurs_runtime.Value{})
		} else {
			__t145 = Get_Data_Unit_unit()
		}
		_unused21_69_144 := __t145
		_ = _unused21_69_144
		__ffi_effect_arg_147 := message_66_140
		__ffi_effect_arg_148 := result_67_141
		_unused121_69_143 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_147, __ffi_effect_arg_148)
		_ = _unused121_69_143
		first_70_149 := Call_Main_firstSummary(int64(7))
		message_71_150 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_70_149.P_id))
		result_72_151 := (first_70_149.P_id) == (int64(8))
		_ = result_72_151
		__local_var_73_152 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_71_150))
		_ = __local_var_73_152
		var __t155 gopurs_runtime.Value
		if (result_72_151) != (true) {
			__t155 = gopurs_runtime.Apply(__local_var_73_152, gopurs_runtime.Value{})
		} else {
			__t155 = Get_Data_Unit_unit()
		}
		_unused21_74_154 := __t155
		_ = _unused21_74_154
		__ffi_effect_arg_157 := message_71_150
		__ffi_effect_arg_158 := result_72_151
		_unused129_74_153 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_157, __ffi_effect_arg_158)
		_ = _unused129_74_153
		message_75_159 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("alpha"), "\x0aActual:   ", Data_Show_ShowStringImpl(first_70_149.P_name))
		result_76_160 := (first_70_149.P_name) == ("alpha")
		_ = result_76_160
		__local_var_77_161 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_159))
		_ = __local_var_77_161
		var __t164 gopurs_runtime.Value
		if (result_76_160) != (true) {
			__t164 = gopurs_runtime.Apply(__local_var_77_161, gopurs_runtime.Value{})
		} else {
			__t164 = Get_Data_Unit_unit()
		}
		_unused21_78_163 := __t164
		_ = _unused21_78_163
		__ffi_effect_arg_166 := message_75_159
		__ffi_effect_arg_167 := result_76_160
		_unused136_78_162 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_166, __ffi_effect_arg_167)
		_ = _unused136_78_162
		var __t169 string
		{
			if first_70_149.P_active {
				__t169 = "Expected: true\x0aActual:   true"
				goto end_branch_169
			}
		}
		{
			__t169 = "Expected: true\x0aActual:   false"
		}
	end_branch_169:
		message_79_168 := __t169
		__local_var_80_170 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_79_168))
		_ = __local_var_80_170
		var __t173 gopurs_runtime.Value
		if (first_70_149.P_active) != (true) {
			__t173 = gopurs_runtime.Apply(__local_var_80_170, gopurs_runtime.Value{})
		} else {
			__t173 = Get_Data_Unit_unit()
		}
		_unused21_81_172 := __t173
		_ = _unused21_81_172
		__ffi_effect_arg_175 := message_79_168
		__ffi_effect_arg_176 := first_70_149.P_active
		_unused143_81_171 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_175, __ffi_effect_arg_176)
		_ = _unused143_81_171
		missing_82_177 := Call_Main_firstSummary(int64(-1))
		message_83_178 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(missing_82_177.P_id))
		result_84_179 := (missing_82_177.P_id) == (int64(-1))
		_ = result_84_179
		__local_var_85_180 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_83_178))
		_ = __local_var_85_180
		var __t183 gopurs_runtime.Value
		if (result_84_179) != (true) {
			__t183 = gopurs_runtime.Apply(__local_var_85_180, gopurs_runtime.Value{})
		} else {
			__t183 = Get_Data_Unit_unit()
		}
		_unused21_86_182 := __t183
		_ = _unused21_86_182
		__ffi_effect_arg_185 := message_83_178
		__ffi_effect_arg_186 := result_84_179
		_unused151_86_181 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_185, __ffi_effect_arg_186)
		_ = _unused151_86_181
		var __t188 string
		{
			if missing_82_177.P_active {
				__t188 = "Expected: false\x0aActual:   true"
				goto end_branch_188
			}
		}
		{
			__t188 = "Expected: false\x0aActual:   false"
		}
	end_branch_188:
		message_87_187 := __t188
		result_88_189 := (missing_82_177.P_active) != (true)
		_ = result_88_189
		__local_var_89_190 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_87_187))
		_ = __local_var_89_190
		var __t193 gopurs_runtime.Value
		if (result_88_189) != (true) {
			__t193 = gopurs_runtime.Apply(__local_var_89_190, gopurs_runtime.Value{})
		} else {
			__t193 = Get_Data_Unit_unit()
		}
		_unused21_90_192 := __t193
		_ = _unused21_90_192
		__ffi_effect_arg_195 := message_87_187
		__ffi_effect_arg_196 := result_88_189
		_unused158_90_191 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_195, __ffi_effect_arg_196)
		_ = _unused158_90_191
		__ffi_effect_arg_198 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_198)
	})
}

func Call_Main_runA(n_0 int64) int64 {
	__local_var_1_0 := Call_Worker_decode(func(record GRec_Main_2767016185) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2767016185{true, int64(42), n_0, "alpha"}))
	if !(__local_var_1_0.V2) {
		return int64(-1)
	} else {
		var __t1 int64
		if __local_var_1_0.V1.P_active {
			__t1 = int64(7)
		} else {
			__t1 = int64(0)
		}
		return gopurs_runtime.IntAdd(gopurs_runtime.IntMulGuardedLeft(__local_var_1_0.V1.P_id, int64(3), (int64(1))<<(51)), __t1)
	}
}

func Call_Main_runB(n_0 int64) int64 {
	__local_var_1_0 := Call_Worker_decode(func(record GRec_Main_2694069982) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2694069982{false, 1.25, n_0, "beta", GRec_Main_1761247651{"keep"}}))
	if !(__local_var_1_0.V2) {
		return int64(-1)
	} else {
		var __t1 int64
		if __local_var_1_0.V1.P_active {
			__t1 = int64(7)
		} else {
			__t1 = int64(0)
		}
		return gopurs_runtime.IntAdd(gopurs_runtime.IntMulGuardedLeft(__local_var_1_0.V1.P_id, int64(3), (int64(1))<<(51)), __t1)
	}
}

func Call_Main_runC(n_0 int64) int64 {
	__local_var_1_0 := Call_Worker_decode(func(record GRec_Main_2892032524) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2892032524{true, n_0, "alpha", false, []int64{int64(1), int64(2), int64(3)}, "last"}))
	if !(__local_var_1_0.V2) {
		return int64(-1)
	} else {
		var __t1 int64
		if __local_var_1_0.V1.P_active {
			__t1 = int64(7)
		} else {
			__t1 = int64(0)
		}
		return gopurs_runtime.IntAdd(gopurs_runtime.IntMulGuardedLeft(__local_var_1_0.V1.P_id, int64(3), (int64(1))<<(51)), __t1)
	}
}

func Call_Main_callDynamic__1326697050(f_unused_0 func(GRec_Main_2694069982) struct {
	V0 string
	V1 GRec_Main_1632667294
	V2 bool
}, value_1 GRec_Main_2694069982) string {
	__local_var_2_0 := Call_Worker_decode(func(record GRec_Main_2694069982) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(value_1))
	if !(__local_var_2_0.V2) {
		return __local_var_2_0.V0
	} else {
		return __local_var_2_0.V1.P_name
	}
}

func Call_Main_callDynamic__1974792538(f_unused_0 func(GRec_Main_2767016185) struct {
	V0 string
	V1 GRec_Main_1632667294
	V2 bool
}, value_1 GRec_Main_2767016185) string {
	__local_var_2_0 := Call_Worker_decode(func(record GRec_Main_2767016185) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(value_1))
	if !(__local_var_2_0.V2) {
		return __local_var_2_0.V0
	} else {
		return __local_var_2_0.V1.P_name
	}
}

func Call_Main_firstSummary(n_0 int64) GRec_Main_1632667294 {
	__local_var_1_0 := Call_Worker_decode(func(record GRec_Main_2767016185) GRec_Main_1632667294 {
		return GRec_Main_1632667294{record.P_active, record.P_id, record.P_name}
	}(GRec_Main_2767016185{true, int64(42), n_0, "alpha"}))
	if !(__local_var_1_0.V2) {
		return GRec_Main_1632667294{false, int64(-1), ""}
	} else {
		return __local_var_1_0.V1
	}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("active", "id", "name")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_0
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
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_1, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name))
}

func BoxRec_Main_2694069982(orig GRec_Main_2694069982) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape5(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Float(orig.P_before), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name), func() gopurs_runtime.Value {
		orig := orig.P_nested
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_retained))
	}())
}

func BoxRec_Main_2767016185(orig GRec_Main_2767016185) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_3, gopurs_runtime.Bool(orig.P_active), gopurs_runtime.Int(orig.P_extra), gopurs_runtime.Int(orig.P_id), gopurs_runtime.Str(orig.P_name))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("retained")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys3("active", "id", "name")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys5("active", "before", "id", "name", "nested")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys4("active", "extra", "id", "name")
