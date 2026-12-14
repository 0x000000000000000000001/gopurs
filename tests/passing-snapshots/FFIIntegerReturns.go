package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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

//go:noinline
func Get_Main_checkConsumer() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(consume_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkConsumer(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(consume_0_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Main_ReturnInt64(int64(0))
		result_1_1 := (__local_var_0_0) == (int64(0))
		_ = result_1_1
		message_2_2 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_0_0))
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
		__local_var_6_8 := Main_ReturnInt64(int64(-7))
		result_7_9 := (__local_var_6_8) == (int64(-7))
		_ = result_7_9
		message_8_10 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-7)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_8))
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
		__local_var_11_15 := Main_ReturnInt64(int64(42))
		result_12_16 := (__local_var_11_15) == (int64(42))
		_ = result_12_16
		message_13_17 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_11_15))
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
		__local_var_16_22 := Main_ReturnInt64(int64(-2147483648))
		result_17_23 := (__local_var_16_22) == (int64(-2147483648))
		_ = result_17_23
		message_18_24 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_16_22))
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
		__local_var_21_29 := Main_ReturnInt64(int64(2147483647))
		result_22_30 := (__local_var_21_29) == (int64(2147483647))
		_ = result_22_30
		message_23_31 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_21_29))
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
		__local_var_26_36 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(0))).IntVal
		result_27_37 := (__local_var_26_36) == (int64(0))
		_ = result_27_37
		message_28_38 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_26_36))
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
		__local_var_31_43 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(-7))).IntVal
		result_32_44 := (__local_var_31_43) == (int64(-7))
		_ = result_32_44
		message_33_45 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-7)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_31_43))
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
		__local_var_36_50 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(42))).IntVal
		result_37_51 := (__local_var_36_50) == (int64(42))
		_ = result_37_51
		message_38_52 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_36_50))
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
		__local_var_41_57 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(-2147483648))).IntVal
		result_42_58 := (__local_var_41_57) == (int64(-2147483648))
		_ = result_42_58
		message_43_59 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_41_57))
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
		__local_var_46_64 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(2147483647))).IntVal
		result_47_65 := (__local_var_46_64) == (int64(2147483647))
		_ = result_47_65
		message_48_66 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_46_64))
		__local_var_49_67 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_66))
		_ = __local_var_49_67
		var __t70 gopurs_runtime.Value
		if (result_47_65) != (true) {
			__t70 = gopurs_runtime.Apply(__local_var_49_67, gopurs_runtime.Value{})
		} else {
			__t70 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_69 := __t70
		_ = _dollar___unused_50_69
		_dollar___unused_50_68 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_48_66), gopurs_runtime.Bool(result_47_65), gopurs_runtime.Value{})
		_ = _dollar___unused_50_68
		nativeArray_arg_72 := []int64{}
		__local_var_51_71 := Main_ReturnInt64Array(nativeArray_arg_72)
		arrayEq_arg_74 := __local_var_51_71
		_ = arrayEq_arg_74
		arrayEq_arg_75 := []int64{}
		_ = arrayEq_arg_75
		result_52_73 := func() bool {
			arrayEq_leftValue := arrayEq_arg_74
			arrayEq_rightValue := arrayEq_arg_75
			arrayEq_left_76 := arrayEq_leftValue
			_ = arrayEq_left_76
			arrayEq_right_76 := arrayEq_rightValue
			_ = arrayEq_right_76
			return gopurs_runtime.EqualIntArray(arrayEq_left_76, arrayEq_right_76)
			return true
		}()
		_ = result_52_73
		message_53_76 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_51_71)).StrVal())
		__local_var_54_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_76))
		_ = __local_var_54_77
		var __t80 gopurs_runtime.Value
		if (result_52_73) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_54_77, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_79 := __t80
		_ = _dollar___unused_55_79
		_dollar___unused_55_78 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_53_76), gopurs_runtime.Bool(result_52_73), gopurs_runtime.Value{})
		_ = _dollar___unused_55_78
		__local_var_56_81 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		nativeArray_arg_83 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		__local_var_57_82 := Main_ReturnInt64Array(nativeArray_arg_83)
		arrayEq_arg_85 := __local_var_57_82
		_ = arrayEq_arg_85
		arrayEq_arg_86 := __local_var_56_81
		_ = arrayEq_arg_86
		result_58_84 := func() bool {
			arrayEq_leftValue := arrayEq_arg_85
			arrayEq_rightValue := arrayEq_arg_86
			arrayEq_left_87 := arrayEq_leftValue
			_ = arrayEq_left_87
			arrayEq_right_87 := arrayEq_rightValue
			_ = arrayEq_right_87
			return gopurs_runtime.EqualIntArray(arrayEq_left_87, arrayEq_right_87)
			return true
		}()
		_ = result_58_84
		message_59_87 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_56_81)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_57_82)).StrVal())
		__local_var_60_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_59_87))
		_ = __local_var_60_88
		var __t91 gopurs_runtime.Value
		if (result_58_84) != (true) {
			__t91 = gopurs_runtime.Apply(__local_var_60_88, gopurs_runtime.Value{})
		} else {
			__t91 = Get_Data_Unit_unit()
		}
		_dollar___unused_61_90 := __t91
		_ = _dollar___unused_61_90
		_dollar___unused_61_89 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_59_87), gopurs_runtime.Bool(result_58_84), gopurs_runtime.Value{})
		_ = _dollar___unused_61_89
		__local_var_62_92 := gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{}))
		arrayEq_arg_94 := __local_var_62_92
		_ = arrayEq_arg_94
		arrayEq_arg_95 := []int64{}
		_ = arrayEq_arg_95
		result_63_93 := func() bool {
			arrayEq_leftValue := arrayEq_arg_94
			arrayEq_rightValue := arrayEq_arg_95
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_63_93
		message_64_96 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_62_92).StrVal())
		__local_var_65_97 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_64_96))
		_ = __local_var_65_97
		var __t100 gopurs_runtime.Value
		if (result_63_93) != (true) {
			__t100 = gopurs_runtime.Apply(__local_var_65_97, gopurs_runtime.Value{})
		} else {
			__t100 = Get_Data_Unit_unit()
		}
		_dollar___unused_66_99 := __t100
		_ = _dollar___unused_66_99
		_dollar___unused_66_98 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_64_96), gopurs_runtime.Bool(result_63_93), gopurs_runtime.Value{})
		_ = _dollar___unused_66_98
		__local_var_67_101 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		__local_var_68_102 := gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}))
		arrayEq_arg_104 := __local_var_68_102
		_ = arrayEq_arg_104
		arrayEq_arg_105 := __local_var_67_101
		_ = arrayEq_arg_105
		result_69_103 := func() bool {
			arrayEq_leftValue := arrayEq_arg_104
			arrayEq_rightValue := arrayEq_arg_105
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_69_103
		message_70_106 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_67_101)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_68_102).StrVal())
		__local_var_71_107 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_106))
		_ = __local_var_71_107
		var __t110 gopurs_runtime.Value
		if (result_69_103) != (true) {
			__t110 = gopurs_runtime.Apply(__local_var_71_107, gopurs_runtime.Value{})
		} else {
			__t110 = Get_Data_Unit_unit()
		}
		_dollar___unused_72_109 := __t110
		_ = _dollar___unused_72_109
		_dollar___unused_72_108 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_70_106), gopurs_runtime.Bool(result_69_103), gopurs_runtime.Value{})
		_ = _dollar___unused_72_108
		__local_var_73_111 := Main_DynamicInt64_nativeWorker(int64(0)).IntVal
		result_74_112 := (__local_var_73_111) == (int64(0))
		_ = result_74_112
		message_75_113 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_73_111))
		__local_var_76_114 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_113))
		_ = __local_var_76_114
		var __t117 gopurs_runtime.Value
		if (result_74_112) != (true) {
			__t117 = gopurs_runtime.Apply(__local_var_76_114, gopurs_runtime.Value{})
		} else {
			__t117 = Get_Data_Unit_unit()
		}
		_dollar___unused_77_116 := __t117
		_ = _dollar___unused_77_116
		_dollar___unused_77_115 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_75_113), gopurs_runtime.Bool(result_74_112), gopurs_runtime.Value{})
		_ = _dollar___unused_77_115
		__local_var_78_118 := Main_DynamicInt64_nativeWorker(int64(-2147483648)).IntVal
		result_79_119 := (__local_var_78_118) == (int64(-2147483648))
		_ = result_79_119
		message_80_120 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_78_118))
		__local_var_81_121 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_80_120))
		_ = __local_var_81_121
		var __t124 gopurs_runtime.Value
		if (result_79_119) != (true) {
			__t124 = gopurs_runtime.Apply(__local_var_81_121, gopurs_runtime.Value{})
		} else {
			__t124 = Get_Data_Unit_unit()
		}
		_dollar___unused_82_123 := __t124
		_ = _dollar___unused_82_123
		_dollar___unused_82_122 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_80_120), gopurs_runtime.Bool(result_79_119), gopurs_runtime.Value{})
		_ = _dollar___unused_82_122
		__local_var_83_125 := Main_DynamicInt64_nativeWorker(int64(2147483647)).IntVal
		result_84_126 := (__local_var_83_125) == (int64(2147483647))
		_ = result_84_126
		message_85_127 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_83_125))
		__local_var_86_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_85_127))
		_ = __local_var_86_128
		var __t131 gopurs_runtime.Value
		if (result_84_126) != (true) {
			__t131 = gopurs_runtime.Apply(__local_var_86_128, gopurs_runtime.Value{})
		} else {
			__t131 = Get_Data_Unit_unit()
		}
		_dollar___unused_87_130 := __t131
		_ = _dollar___unused_87_130
		_dollar___unused_87_129 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_85_127), gopurs_runtime.Bool(result_84_126), gopurs_runtime.Value{})
		_ = _dollar___unused_87_129
		__local_var_88_132 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-7))).IntVal
		result_89_133 := (__local_var_88_132) == (int64(-7))
		_ = result_89_133
		message_90_134 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-7)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_88_132))
		__local_var_91_135 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_90_134))
		_ = __local_var_91_135
		var __t138 gopurs_runtime.Value
		if (result_89_133) != (true) {
			__t138 = gopurs_runtime.Apply(__local_var_91_135, gopurs_runtime.Value{})
		} else {
			__t138 = Get_Data_Unit_unit()
		}
		_dollar___unused_92_137 := __t138
		_ = _dollar___unused_92_137
		_dollar___unused_92_136 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_90_134), gopurs_runtime.Bool(result_89_133), gopurs_runtime.Value{})
		_ = _dollar___unused_92_136
		__local_var_93_139 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-2147483648))).IntVal
		result_94_140 := (__local_var_93_139) == (int64(-2147483648))
		_ = result_94_140
		message_95_141 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_93_139))
		__local_var_96_142 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_95_141))
		_ = __local_var_96_142
		var __t145 gopurs_runtime.Value
		if (result_94_140) != (true) {
			__t145 = gopurs_runtime.Apply(__local_var_96_142, gopurs_runtime.Value{})
		} else {
			__t145 = Get_Data_Unit_unit()
		}
		_dollar___unused_97_144 := __t145
		_ = _dollar___unused_97_144
		_dollar___unused_97_143 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_95_141), gopurs_runtime.Bool(result_94_140), gopurs_runtime.Value{})
		_ = _dollar___unused_97_143
		__local_var_98_146 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(2147483647))).IntVal
		result_99_147 := (__local_var_98_146) == (int64(2147483647))
		_ = result_99_147
		message_100_148 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_98_146))
		__local_var_101_149 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_100_148))
		_ = __local_var_101_149
		var __t152 gopurs_runtime.Value
		if (result_99_147) != (true) {
			__t152 = gopurs_runtime.Apply(__local_var_101_149, gopurs_runtime.Value{})
		} else {
			__t152 = Get_Data_Unit_unit()
		}
		_dollar___unused_102_151 := __t152
		_ = _dollar___unused_102_151
		_dollar___unused_102_150 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_100_148), gopurs_runtime.Bool(result_99_147), gopurs_runtime.Value{})
		_ = _dollar___unused_102_150
		__local_var_103_153 := Main_DynamicString_nativeWorker("fallback").StrVal()
		result_104_154 := (__local_var_103_153) == ("fallback")
		_ = result_104_154
		message_105_155 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("fallback"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_103_153))
		__local_var_106_156 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_105_155))
		_ = __local_var_106_156
		var __t159 gopurs_runtime.Value
		if (result_104_154) != (true) {
			__t159 = gopurs_runtime.Apply(__local_var_106_156, gopurs_runtime.Value{})
		} else {
			__t159 = Get_Data_Unit_unit()
		}
		_dollar___unused_107_158 := __t159
		_ = _dollar___unused_107_158
		_dollar___unused_107_157 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_105_155), gopurs_runtime.Bool(result_104_154), gopurs_runtime.Value{})
		_ = _dollar___unused_107_157
		__local_var_108_160 := (Main_DynamicBoolean_nativeWorker(false).IntVal) != (0)
		result_109_161 := (__local_var_108_160) != (true)
		_ = result_109_161
		var __t163 string
		{
			if __local_var_108_160 {
				__t163 = "Expected: false\x0aActual:   true"
				goto end_branch_163
			}
		}
		{
			__t163 = "Expected: false\x0aActual:   false"
		}
	end_branch_163:
		message_110_162 := __t163
		__local_var_111_164 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_110_162))
		_ = __local_var_111_164
		var __t167 gopurs_runtime.Value
		if (result_109_161) != (true) {
			__t167 = gopurs_runtime.Apply(__local_var_111_164, gopurs_runtime.Value{})
		} else {
			__t167 = Get_Data_Unit_unit()
		}
		_dollar___unused_112_166 := __t167
		_ = _dollar___unused_112_166
		_dollar___unused_112_165 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_110_162), gopurs_runtime.Bool(result_109_161), gopurs_runtime.Value{})
		_ = _dollar___unused_112_165
		__local_var_113_168 := (Main_DynamicBoolean_nativeWorker(true).IntVal) != (0)
		_ = __local_var_113_168
		var __t170 string
		{
			if __local_var_113_168 {
				__t170 = "Expected: true\x0aActual:   true"
				goto end_branch_170
			}
		}
		{
			__t170 = "Expected: true\x0aActual:   false"
		}
	end_branch_170:
		message_114_169 := __t170
		__local_var_115_171 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_114_169))
		_ = __local_var_115_171
		var __t174 gopurs_runtime.Value
		if (__local_var_113_168) != (true) {
			__t174 = gopurs_runtime.Apply(__local_var_115_171, gopurs_runtime.Value{})
		} else {
			__t174 = Get_Data_Unit_unit()
		}
		_dollar___unused_116_173 := __t174
		_ = _dollar___unused_116_173
		_dollar___unused_116_172 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_114_169), gopurs_runtime.Bool(__local_var_113_168), gopurs_runtime.Value{})
		_ = _dollar___unused_116_172
		consumerRef_117_175 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_117 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_117.IntVal, value_117.IntVal), int64(1)))
		}), func(value_117 int64) int64 {
			return gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_117, value_117), int64(1))
		}))
		refRd_st_177 := gopurs_runtime.AsEffectRef(consumerRef_117_175)
		refRd_st_177.Mu.Lock()
		refRd_val_177 := refRd_st_177.Val
		refRd_st_177.Mu.Unlock()
		consumer_118_176 := refRd_val_177
		_dollar___unused_119_178 := gopurs_runtime.Apply(Call_Main_checkConsumer(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(consumer_118_176)), gopurs_runtime.Value{})
		_ = _dollar___unused_119_178
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkConsumer(consume_0 func(int64) int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := consume_0(Main_ReturnInt64(int64(-7)))
		result_2_1 := (__local_var_1_0) == (int64(50))
		_ = result_2_1
		message_3_2 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(50)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_1_0))
		__local_var_4_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_2))
		_ = __local_var_4_3
		var __t5 gopurs_runtime.Value
		if (result_2_1) != (true) {
			__t5 = __local_var_4_3
		} else {
			__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_5_4 := __t5
		_dollar___unused_6_7 := gopurs_runtime.Apply(__local_var_5_4, gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_3_2), gopurs_runtime.Bool(result_2_1), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		__local_var_7_8 := consume_0(gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(5))).IntVal)
		result_8_9 := (__local_var_7_8) == (int64(26))
		_ = result_8_9
		message_9_10 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_7_8))
		__local_var_10_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_10))
		_ = __local_var_10_11
		var __t14 gopurs_runtime.Value
		if (result_8_9) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_10_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_dollar___unused_11_13 := __t14
		_ = _dollar___unused_11_13
		_dollar___unused_11_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_9_10), gopurs_runtime.Bool(result_8_9), gopurs_runtime.Value{})
		_ = _dollar___unused_11_12
		__local_var_12_15 := consume_0(Main_DynamicInt64_nativeWorker(int64(-3)).IntVal)
		result_13_16 := (__local_var_12_15) == (int64(10))
		_ = result_13_16
		message_14_17 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_12_15))
		__local_var_15_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_17))
		_ = __local_var_15_18
		var __t21 gopurs_runtime.Value
		if (result_13_16) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_15_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_20 := __t21
		_ = _dollar___unused_16_20
		_dollar___unused_16_19 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_14_17), gopurs_runtime.Bool(result_13_16), gopurs_runtime.Value{})
		_ = _dollar___unused_16_19
		__local_var_17_22 := consume_0(gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(0))).IntVal)
		result_18_23 := (__local_var_17_22) == (int64(1))
		_ = result_18_23
		message_19_24 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_17_22))
		__local_var_20_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_24))
		_ = __local_var_20_25
		var __t27 gopurs_runtime.Value
		if (result_18_23) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_20_25, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_26 := __t27
		_ = _dollar___unused_21_26
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_19_24), gopurs_runtime.Bool(result_18_23), gopurs_runtime.Value{})
	})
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

func Get_Main_dynamicBoolean() gopurs_runtime.Value {
	return _Gopurs_Main_DynamicBoolean
}

func Get_Main_dynamicInt() gopurs_runtime.Value {
	return _Gopurs_Main_DynamicInt
}

func Get_Main_dynamicInt64() gopurs_runtime.Value {
	return _Gopurs_Main_DynamicInt64
}

func Get_Main_dynamicString() gopurs_runtime.Value {
	return _Gopurs_Main_DynamicString
}

func Get_Main_returnInt() gopurs_runtime.Value {
	return _Gopurs_Main_ReturnInt
}

func Get_Main_returnInt64() gopurs_runtime.Value {
	return _Gopurs_Main_ReturnInt64
}

func Get_Main_returnInt64Array() gopurs_runtime.Value {
	return _Gopurs_Main_ReturnInt64Array
}

func Get_Main_returnIntArray() gopurs_runtime.Value {
	return _Gopurs_Main_ReturnIntArray
}
