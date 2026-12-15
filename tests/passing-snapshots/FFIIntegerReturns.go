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
		__ffi_effect_arg_9 := message_2_2
		__ffi_effect_arg_10 := result_1_1
		_dollar___unused_5_6 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_10)
		_ = _dollar___unused_5_6
		__local_var_6_11 := Main_ReturnInt64(int64(-7))
		result_7_12 := (__local_var_6_11) == (int64(-7))
		_ = result_7_12
		message_8_13 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-7)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_11))
		__local_var_9_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_13))
		_ = __local_var_9_14
		var __t17 gopurs_runtime.Value
		if (result_7_12) != (true) {
			__t17 = gopurs_runtime.Apply(__local_var_9_14, gopurs_runtime.Value{})
		} else {
			__t17 = Get_Data_Unit_unit()
		}
		_dollar___unused_10_16 := __t17
		_ = _dollar___unused_10_16
		__ffi_effect_arg_19 := message_8_13
		__ffi_effect_arg_20 := result_7_12
		_dollar___unused_10_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_ = _dollar___unused_10_15
		__local_var_11_21 := Main_ReturnInt64(int64(42))
		result_12_22 := (__local_var_11_21) == (int64(42))
		_ = result_12_22
		message_13_23 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_11_21))
		__local_var_14_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_23))
		_ = __local_var_14_24
		var __t27 gopurs_runtime.Value
		if (result_12_22) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_14_24, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_26 := __t27
		_ = _dollar___unused_15_26
		__ffi_effect_arg_29 := message_13_23
		__ffi_effect_arg_30 := result_12_22
		_dollar___unused_15_25 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
		_ = _dollar___unused_15_25
		__local_var_16_31 := Main_ReturnInt64(int64(-2147483648))
		result_17_32 := (__local_var_16_31) == (int64(-2147483648))
		_ = result_17_32
		message_18_33 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_16_31))
		__local_var_19_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_33))
		_ = __local_var_19_34
		var __t37 gopurs_runtime.Value
		if (result_17_32) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_19_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_dollar___unused_20_36 := __t37
		_ = _dollar___unused_20_36
		__ffi_effect_arg_39 := message_18_33
		__ffi_effect_arg_40 := result_17_32
		_dollar___unused_20_35 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_39, __ffi_effect_arg_40)
		_ = _dollar___unused_20_35
		__local_var_21_41 := Main_ReturnInt64(int64(2147483647))
		result_22_42 := (__local_var_21_41) == (int64(2147483647))
		_ = result_22_42
		message_23_43 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_21_41))
		__local_var_24_44 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_43))
		_ = __local_var_24_44
		var __t47 gopurs_runtime.Value
		if (result_22_42) != (true) {
			__t47 = gopurs_runtime.Apply(__local_var_24_44, gopurs_runtime.Value{})
		} else {
			__t47 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_46 := __t47
		_ = _dollar___unused_25_46
		__ffi_effect_arg_49 := message_23_43
		__ffi_effect_arg_50 := result_22_42
		_dollar___unused_25_45 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_49, __ffi_effect_arg_50)
		_ = _dollar___unused_25_45
		__local_var_26_51 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(0))).IntVal
		result_27_52 := (__local_var_26_51) == (int64(0))
		_ = result_27_52
		message_28_53 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_26_51))
		__local_var_29_54 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_53))
		_ = __local_var_29_54
		var __t57 gopurs_runtime.Value
		if (result_27_52) != (true) {
			__t57 = gopurs_runtime.Apply(__local_var_29_54, gopurs_runtime.Value{})
		} else {
			__t57 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_56 := __t57
		_ = _dollar___unused_30_56
		__ffi_effect_arg_59 := message_28_53
		__ffi_effect_arg_60 := result_27_52
		_dollar___unused_30_55 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_59, __ffi_effect_arg_60)
		_ = _dollar___unused_30_55
		__local_var_31_61 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(-7))).IntVal
		result_32_62 := (__local_var_31_61) == (int64(-7))
		_ = result_32_62
		message_33_63 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-7)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_31_61))
		__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_63))
		_ = __local_var_34_64
		var __t67 gopurs_runtime.Value
		if (result_32_62) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_66 := __t67
		_ = _dollar___unused_35_66
		__ffi_effect_arg_69 := message_33_63
		__ffi_effect_arg_70 := result_32_62
		_dollar___unused_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _dollar___unused_35_65
		__local_var_36_71 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(42))).IntVal
		result_37_72 := (__local_var_36_71) == (int64(42))
		_ = result_37_72
		message_38_73 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_36_71))
		__local_var_39_74 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_73))
		_ = __local_var_39_74
		var __t77 gopurs_runtime.Value
		if (result_37_72) != (true) {
			__t77 = gopurs_runtime.Apply(__local_var_39_74, gopurs_runtime.Value{})
		} else {
			__t77 = Get_Data_Unit_unit()
		}
		_dollar___unused_40_76 := __t77
		_ = _dollar___unused_40_76
		__ffi_effect_arg_79 := message_38_73
		__ffi_effect_arg_80 := result_37_72
		_dollar___unused_40_75 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_79, __ffi_effect_arg_80)
		_ = _dollar___unused_40_75
		__local_var_41_81 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(-2147483648))).IntVal
		result_42_82 := (__local_var_41_81) == (int64(-2147483648))
		_ = result_42_82
		message_43_83 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_41_81))
		__local_var_44_84 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_83))
		_ = __local_var_44_84
		var __t87 gopurs_runtime.Value
		if (result_42_82) != (true) {
			__t87 = gopurs_runtime.Apply(__local_var_44_84, gopurs_runtime.Value{})
		} else {
			__t87 = Get_Data_Unit_unit()
		}
		_dollar___unused_45_86 := __t87
		_ = _dollar___unused_45_86
		__ffi_effect_arg_89 := message_43_83
		__ffi_effect_arg_90 := result_42_82
		_dollar___unused_45_85 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_89, __ffi_effect_arg_90)
		_ = _dollar___unused_45_85
		__local_var_46_91 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(2147483647))).IntVal
		result_47_92 := (__local_var_46_91) == (int64(2147483647))
		_ = result_47_92
		message_48_93 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_46_91))
		__local_var_49_94 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_93))
		_ = __local_var_49_94
		var __t97 gopurs_runtime.Value
		if (result_47_92) != (true) {
			__t97 = gopurs_runtime.Apply(__local_var_49_94, gopurs_runtime.Value{})
		} else {
			__t97 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_96 := __t97
		_ = _dollar___unused_50_96
		__ffi_effect_arg_99 := message_48_93
		__ffi_effect_arg_100 := result_47_92
		_dollar___unused_50_95 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_99, __ffi_effect_arg_100)
		_ = _dollar___unused_50_95
		nativeArray_arg_102 := []int64{}
		__local_var_51_101 := Main_ReturnInt64Array(nativeArray_arg_102)
		arrayEq_arg_104 := __local_var_51_101
		_ = arrayEq_arg_104
		arrayEq_arg_105 := []int64{}
		_ = arrayEq_arg_105
		result_52_103 := func() bool {
			arrayEq_leftValue := arrayEq_arg_104
			arrayEq_rightValue := arrayEq_arg_105
			arrayEq_left_106 := arrayEq_leftValue
			_ = arrayEq_left_106
			arrayEq_right_106 := arrayEq_rightValue
			_ = arrayEq_right_106
			return gopurs_runtime.EqualIntArray(arrayEq_left_106, arrayEq_right_106)
			return true
		}()
		_ = result_52_103
		message_53_106 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_51_101)).StrVal())
		__local_var_54_107 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_106))
		_ = __local_var_54_107
		var __t110 gopurs_runtime.Value
		if (result_52_103) != (true) {
			__t110 = gopurs_runtime.Apply(__local_var_54_107, gopurs_runtime.Value{})
		} else {
			__t110 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_109 := __t110
		_ = _dollar___unused_55_109
		__ffi_effect_arg_112 := message_53_106
		__ffi_effect_arg_113 := result_52_103
		_dollar___unused_55_108 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_112, __ffi_effect_arg_113)
		_ = _dollar___unused_55_108
		__local_var_56_114 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		nativeArray_arg_116 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		__local_var_57_115 := Main_ReturnInt64Array(nativeArray_arg_116)
		arrayEq_arg_118 := __local_var_57_115
		_ = arrayEq_arg_118
		arrayEq_arg_119 := __local_var_56_114
		_ = arrayEq_arg_119
		result_58_117 := func() bool {
			arrayEq_leftValue := arrayEq_arg_118
			arrayEq_rightValue := arrayEq_arg_119
			arrayEq_left_120 := arrayEq_leftValue
			_ = arrayEq_left_120
			arrayEq_right_120 := arrayEq_rightValue
			_ = arrayEq_right_120
			return gopurs_runtime.EqualIntArray(arrayEq_left_120, arrayEq_right_120)
			return true
		}()
		_ = result_58_117
		message_59_120 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_56_114)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_57_115)).StrVal())
		__local_var_60_121 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_59_120))
		_ = __local_var_60_121
		var __t124 gopurs_runtime.Value
		if (result_58_117) != (true) {
			__t124 = gopurs_runtime.Apply(__local_var_60_121, gopurs_runtime.Value{})
		} else {
			__t124 = Get_Data_Unit_unit()
		}
		_dollar___unused_61_123 := __t124
		_ = _dollar___unused_61_123
		__ffi_effect_arg_126 := message_59_120
		__ffi_effect_arg_127 := result_58_117
		_dollar___unused_61_122 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_126, __ffi_effect_arg_127)
		_ = _dollar___unused_61_122
		__local_var_62_128 := gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{}))
		arrayEq_arg_130 := __local_var_62_128
		_ = arrayEq_arg_130
		arrayEq_arg_131 := []int64{}
		_ = arrayEq_arg_131
		result_63_129 := func() bool {
			arrayEq_leftValue := arrayEq_arg_130
			arrayEq_rightValue := arrayEq_arg_131
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_63_129
		message_64_132 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_62_128).StrVal())
		__local_var_65_133 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_64_132))
		_ = __local_var_65_133
		var __t136 gopurs_runtime.Value
		if (result_63_129) != (true) {
			__t136 = gopurs_runtime.Apply(__local_var_65_133, gopurs_runtime.Value{})
		} else {
			__t136 = Get_Data_Unit_unit()
		}
		_dollar___unused_66_135 := __t136
		_ = _dollar___unused_66_135
		__ffi_effect_arg_138 := message_64_132
		__ffi_effect_arg_139 := result_63_129
		_dollar___unused_66_134 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_138, __ffi_effect_arg_139)
		_ = _dollar___unused_66_134
		__local_var_67_140 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		__local_var_68_141 := gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}))
		arrayEq_arg_143 := __local_var_68_141
		_ = arrayEq_arg_143
		arrayEq_arg_144 := __local_var_67_140
		_ = arrayEq_arg_144
		result_69_142 := func() bool {
			arrayEq_leftValue := arrayEq_arg_143
			arrayEq_rightValue := arrayEq_arg_144
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_69_142
		message_70_145 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_67_140)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_68_141).StrVal())
		__local_var_71_146 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_145))
		_ = __local_var_71_146
		var __t149 gopurs_runtime.Value
		if (result_69_142) != (true) {
			__t149 = gopurs_runtime.Apply(__local_var_71_146, gopurs_runtime.Value{})
		} else {
			__t149 = Get_Data_Unit_unit()
		}
		_dollar___unused_72_148 := __t149
		_ = _dollar___unused_72_148
		__ffi_effect_arg_151 := message_70_145
		__ffi_effect_arg_152 := result_69_142
		_dollar___unused_72_147 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_151, __ffi_effect_arg_152)
		_ = _dollar___unused_72_147
		__local_var_73_153 := Main_DynamicInt64_nativeWorker(int64(0)).IntVal
		result_74_154 := (__local_var_73_153) == (int64(0))
		_ = result_74_154
		message_75_155 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_73_153))
		__local_var_76_156 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_155))
		_ = __local_var_76_156
		var __t159 gopurs_runtime.Value
		if (result_74_154) != (true) {
			__t159 = gopurs_runtime.Apply(__local_var_76_156, gopurs_runtime.Value{})
		} else {
			__t159 = Get_Data_Unit_unit()
		}
		_dollar___unused_77_158 := __t159
		_ = _dollar___unused_77_158
		__ffi_effect_arg_161 := message_75_155
		__ffi_effect_arg_162 := result_74_154
		_dollar___unused_77_157 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_161, __ffi_effect_arg_162)
		_ = _dollar___unused_77_157
		__local_var_78_163 := Main_DynamicInt64_nativeWorker(int64(-2147483648)).IntVal
		result_79_164 := (__local_var_78_163) == (int64(-2147483648))
		_ = result_79_164
		message_80_165 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_78_163))
		__local_var_81_166 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_80_165))
		_ = __local_var_81_166
		var __t169 gopurs_runtime.Value
		if (result_79_164) != (true) {
			__t169 = gopurs_runtime.Apply(__local_var_81_166, gopurs_runtime.Value{})
		} else {
			__t169 = Get_Data_Unit_unit()
		}
		_dollar___unused_82_168 := __t169
		_ = _dollar___unused_82_168
		__ffi_effect_arg_171 := message_80_165
		__ffi_effect_arg_172 := result_79_164
		_dollar___unused_82_167 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_171, __ffi_effect_arg_172)
		_ = _dollar___unused_82_167
		__local_var_83_173 := Main_DynamicInt64_nativeWorker(int64(2147483647)).IntVal
		result_84_174 := (__local_var_83_173) == (int64(2147483647))
		_ = result_84_174
		message_85_175 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_83_173))
		__local_var_86_176 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_85_175))
		_ = __local_var_86_176
		var __t179 gopurs_runtime.Value
		if (result_84_174) != (true) {
			__t179 = gopurs_runtime.Apply(__local_var_86_176, gopurs_runtime.Value{})
		} else {
			__t179 = Get_Data_Unit_unit()
		}
		_dollar___unused_87_178 := __t179
		_ = _dollar___unused_87_178
		__ffi_effect_arg_181 := message_85_175
		__ffi_effect_arg_182 := result_84_174
		_dollar___unused_87_177 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_181, __ffi_effect_arg_182)
		_ = _dollar___unused_87_177
		__local_var_88_183 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-7))).IntVal
		result_89_184 := (__local_var_88_183) == (int64(-7))
		_ = result_89_184
		message_90_185 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-7)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_88_183))
		__local_var_91_186 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_90_185))
		_ = __local_var_91_186
		var __t189 gopurs_runtime.Value
		if (result_89_184) != (true) {
			__t189 = gopurs_runtime.Apply(__local_var_91_186, gopurs_runtime.Value{})
		} else {
			__t189 = Get_Data_Unit_unit()
		}
		_dollar___unused_92_188 := __t189
		_ = _dollar___unused_92_188
		__ffi_effect_arg_191 := message_90_185
		__ffi_effect_arg_192 := result_89_184
		_dollar___unused_92_187 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_191, __ffi_effect_arg_192)
		_ = _dollar___unused_92_187
		__local_var_93_193 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-2147483648))).IntVal
		result_94_194 := (__local_var_93_193) == (int64(-2147483648))
		_ = result_94_194
		message_95_195 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_93_193))
		__local_var_96_196 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_95_195))
		_ = __local_var_96_196
		var __t199 gopurs_runtime.Value
		if (result_94_194) != (true) {
			__t199 = gopurs_runtime.Apply(__local_var_96_196, gopurs_runtime.Value{})
		} else {
			__t199 = Get_Data_Unit_unit()
		}
		_dollar___unused_97_198 := __t199
		_ = _dollar___unused_97_198
		__ffi_effect_arg_201 := message_95_195
		__ffi_effect_arg_202 := result_94_194
		_dollar___unused_97_197 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_201, __ffi_effect_arg_202)
		_ = _dollar___unused_97_197
		__local_var_98_203 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(2147483647))).IntVal
		result_99_204 := (__local_var_98_203) == (int64(2147483647))
		_ = result_99_204
		message_100_205 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_98_203))
		__local_var_101_206 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_100_205))
		_ = __local_var_101_206
		var __t209 gopurs_runtime.Value
		if (result_99_204) != (true) {
			__t209 = gopurs_runtime.Apply(__local_var_101_206, gopurs_runtime.Value{})
		} else {
			__t209 = Get_Data_Unit_unit()
		}
		_dollar___unused_102_208 := __t209
		_ = _dollar___unused_102_208
		__ffi_effect_arg_211 := message_100_205
		__ffi_effect_arg_212 := result_99_204
		_dollar___unused_102_207 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_211, __ffi_effect_arg_212)
		_ = _dollar___unused_102_207
		__local_var_103_213 := Main_DynamicString_nativeWorker("fallback").StrVal()
		result_104_214 := (__local_var_103_213) == ("fallback")
		_ = result_104_214
		message_105_215 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("fallback"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_103_213))
		__local_var_106_216 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_105_215))
		_ = __local_var_106_216
		var __t219 gopurs_runtime.Value
		if (result_104_214) != (true) {
			__t219 = gopurs_runtime.Apply(__local_var_106_216, gopurs_runtime.Value{})
		} else {
			__t219 = Get_Data_Unit_unit()
		}
		_dollar___unused_107_218 := __t219
		_ = _dollar___unused_107_218
		__ffi_effect_arg_221 := message_105_215
		__ffi_effect_arg_222 := result_104_214
		_dollar___unused_107_217 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_221, __ffi_effect_arg_222)
		_ = _dollar___unused_107_217
		__local_var_108_223 := (Main_DynamicBoolean_nativeWorker(false).IntVal) != (0)
		result_109_224 := (__local_var_108_223) != (true)
		_ = result_109_224
		var __t226 string
		{
			if __local_var_108_223 {
				__t226 = "Expected: false\x0aActual:   true"
				goto end_branch_226
			}
		}
		{
			__t226 = "Expected: false\x0aActual:   false"
		}
	end_branch_226:
		message_110_225 := __t226
		__local_var_111_227 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_110_225))
		_ = __local_var_111_227
		var __t230 gopurs_runtime.Value
		if (result_109_224) != (true) {
			__t230 = gopurs_runtime.Apply(__local_var_111_227, gopurs_runtime.Value{})
		} else {
			__t230 = Get_Data_Unit_unit()
		}
		_dollar___unused_112_229 := __t230
		_ = _dollar___unused_112_229
		__ffi_effect_arg_232 := message_110_225
		__ffi_effect_arg_233 := result_109_224
		_dollar___unused_112_228 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_232, __ffi_effect_arg_233)
		_ = _dollar___unused_112_228
		__local_var_113_234 := (Main_DynamicBoolean_nativeWorker(true).IntVal) != (0)
		_ = __local_var_113_234
		var __t236 string
		{
			if __local_var_113_234 {
				__t236 = "Expected: true\x0aActual:   true"
				goto end_branch_236
			}
		}
		{
			__t236 = "Expected: true\x0aActual:   false"
		}
	end_branch_236:
		message_114_235 := __t236
		__local_var_115_237 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_114_235))
		_ = __local_var_115_237
		var __t240 gopurs_runtime.Value
		if (__local_var_113_234) != (true) {
			__t240 = gopurs_runtime.Apply(__local_var_115_237, gopurs_runtime.Value{})
		} else {
			__t240 = Get_Data_Unit_unit()
		}
		_dollar___unused_116_239 := __t240
		_ = _dollar___unused_116_239
		__ffi_effect_arg_242 := message_114_235
		__ffi_effect_arg_243 := __local_var_113_234
		_dollar___unused_116_238 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_242, __ffi_effect_arg_243)
		_ = _dollar___unused_116_238
		__native_fn_245 := func(value_117 int64) int64 {
			return gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_117, value_117), int64(1))
		}
		consumerRef_117_244 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_117 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_245(value_117.IntVal))
		}), __native_fn_245))
		refRd_st_247 := gopurs_runtime.AsEffectRef(consumerRef_117_244)
		refRd_st_247.Mu.Lock()
		refRd_val_247 := refRd_st_247.Val
		refRd_st_247.Mu.Unlock()
		consumer_118_246 := refRd_val_247
		_dollar___unused_119_248 := gopurs_runtime.Apply(Call_Main_checkConsumer(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(consumer_118_246)), gopurs_runtime.Value{})
		_ = _dollar___unused_119_248
		__ffi_effect_arg_250 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_250)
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
		__ffi_effect_arg_9 := message_3_2
		__ffi_effect_arg_10 := result_2_1
		_dollar___unused_6_6 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_10)
		_ = _dollar___unused_6_6
		__local_var_7_11 := consume_0(gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(5))).IntVal)
		result_8_12 := (__local_var_7_11) == (int64(26))
		_ = result_8_12
		message_9_13 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_7_11))
		__local_var_10_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_13))
		_ = __local_var_10_14
		var __t17 gopurs_runtime.Value
		if (result_8_12) != (true) {
			__t17 = gopurs_runtime.Apply(__local_var_10_14, gopurs_runtime.Value{})
		} else {
			__t17 = Get_Data_Unit_unit()
		}
		_dollar___unused_11_16 := __t17
		_ = _dollar___unused_11_16
		__ffi_effect_arg_19 := message_9_13
		__ffi_effect_arg_20 := result_8_12
		_dollar___unused_11_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_ = _dollar___unused_11_15
		__local_var_12_21 := consume_0(Main_DynamicInt64_nativeWorker(int64(-3)).IntVal)
		result_13_22 := (__local_var_12_21) == (int64(10))
		_ = result_13_22
		message_14_23 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_12_21))
		__local_var_15_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_23))
		_ = __local_var_15_24
		var __t27 gopurs_runtime.Value
		if (result_13_22) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_15_24, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_26 := __t27
		_ = _dollar___unused_16_26
		__ffi_effect_arg_29 := message_14_23
		__ffi_effect_arg_30 := result_13_22
		_dollar___unused_16_25 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
		_ = _dollar___unused_16_25
		__local_var_17_31 := consume_0(gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(0))).IntVal)
		result_18_32 := (__local_var_17_31) == (int64(1))
		_ = result_18_32
		message_19_33 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_17_31))
		__local_var_20_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_33))
		_ = __local_var_20_34
		var __t36 gopurs_runtime.Value
		if (result_18_32) != (true) {
			__t36 = gopurs_runtime.Apply(__local_var_20_34, gopurs_runtime.Value{})
		} else {
			__t36 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_35 := __t36
		_ = _dollar___unused_21_35
		__ffi_effect_arg_38 := message_19_33
		__ffi_effect_arg_39 := result_18_32
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_38, __ffi_effect_arg_39)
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
