package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main__dollar_dict_1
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
		message_1_1 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_0_0))
		result_2_2 := (__local_var_0_0) == (int64(0))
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
		__local_var_6_11 := Main_ReturnInt64(int64(-7))
		message_7_12 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-7)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_11))
		result_8_13 := (__local_var_6_11) == (int64(-7))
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
		__local_var_11_21 := Main_ReturnInt64(int64(42))
		message_12_22 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_11_21))
		result_13_23 := (__local_var_11_21) == (int64(42))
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
		__local_var_16_31 := Main_ReturnInt64(int64(-2147483648))
		message_17_32 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_16_31))
		result_18_33 := (__local_var_16_31) == (int64(-2147483648))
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
		__local_var_21_41 := Main_ReturnInt64(int64(2147483647))
		message_22_42 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_21_41))
		result_23_43 := (__local_var_21_41) == (int64(2147483647))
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
		__local_var_26_51 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(0))).IntVal
		message_27_52 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_26_51))
		result_28_53 := (__local_var_26_51) == (int64(0))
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
		__local_var_31_61 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(-7))).IntVal
		message_32_62 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-7)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_31_61))
		result_33_63 := (__local_var_31_61) == (int64(-7))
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
		_unused34_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _unused34_35_65
		__local_var_36_71 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(42))).IntVal
		message_37_72 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_36_71))
		result_38_73 := (__local_var_36_71) == (int64(42))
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
		_unused39_40_75 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_79, __ffi_effect_arg_80)
		_ = _unused39_40_75
		__local_var_41_81 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(-2147483648))).IntVal
		message_42_82 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_41_81))
		result_43_83 := (__local_var_41_81) == (int64(-2147483648))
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
		_unused44_45_85 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_89, __ffi_effect_arg_90)
		_ = _unused44_45_85
		__local_var_46_91 := gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(2147483647))).IntVal
		message_47_92 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_46_91))
		result_48_93 := (__local_var_46_91) == (int64(2147483647))
		_ = result_48_93
		__local_var_49_94 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_92))
		_ = __local_var_49_94
		var __t97 gopurs_runtime.Value
		if (result_48_93) != (true) {
			__t97 = gopurs_runtime.Apply(__local_var_49_94, gopurs_runtime.Value{})
		} else {
			__t97 = Get_Data_Unit_unit()
		}
		_unused21_50_96 := __t97
		_ = _unused21_50_96
		__ffi_effect_arg_99 := message_47_92
		__ffi_effect_arg_100 := result_48_93
		_unused49_50_95 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_99, __ffi_effect_arg_100)
		_ = _unused49_50_95
		nativeArray_arg_102 := []int64{}
		__local_var_51_101 := Main_ReturnInt64Array(nativeArray_arg_102)
		message_52_103 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_51_101)).StrVal())
		arrayEq_arg_105 := __local_var_51_101
		_ = arrayEq_arg_105
		arrayEq_arg_106 := []int64{}
		_ = arrayEq_arg_106
		result_53_104 := func() bool {
			arrayEq_leftValue := arrayEq_arg_105
			arrayEq_rightValue := arrayEq_arg_106
			arrayEq_left_107 := arrayEq_leftValue
			_ = arrayEq_left_107
			arrayEq_right_107 := arrayEq_rightValue
			_ = arrayEq_right_107
			return gopurs_runtime.EqualIntArray(arrayEq_left_107, arrayEq_right_107)
			return true
		}()
		_ = result_53_104
		__local_var_54_107 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_103))
		_ = __local_var_54_107
		var __t110 gopurs_runtime.Value
		if (result_53_104) != (true) {
			__t110 = gopurs_runtime.Apply(__local_var_54_107, gopurs_runtime.Value{})
		} else {
			__t110 = Get_Data_Unit_unit()
		}
		_unused21_55_109 := __t110
		_ = _unused21_55_109
		__ffi_effect_arg_112 := message_52_103
		__ffi_effect_arg_113 := result_53_104
		_unused56_55_108 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_112, __ffi_effect_arg_113)
		_ = _unused56_55_108
		__local_var_56_114 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		nativeArray_arg_116 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		__local_var_57_115 := Main_ReturnInt64Array(nativeArray_arg_116)
		message_58_117 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_56_114)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_57_115)).StrVal())
		arrayEq_arg_119 := __local_var_57_115
		_ = arrayEq_arg_119
		arrayEq_arg_120 := __local_var_56_114
		_ = arrayEq_arg_120
		result_59_118 := func() bool {
			arrayEq_leftValue := arrayEq_arg_119
			arrayEq_rightValue := arrayEq_arg_120
			arrayEq_left_121 := arrayEq_leftValue
			_ = arrayEq_left_121
			arrayEq_right_121 := arrayEq_rightValue
			_ = arrayEq_right_121
			return gopurs_runtime.EqualIntArray(arrayEq_left_121, arrayEq_right_121)
			return true
		}()
		_ = result_59_118
		__local_var_60_121 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_117))
		_ = __local_var_60_121
		var __t124 gopurs_runtime.Value
		if (result_59_118) != (true) {
			__t124 = gopurs_runtime.Apply(__local_var_60_121, gopurs_runtime.Value{})
		} else {
			__t124 = Get_Data_Unit_unit()
		}
		_unused21_61_123 := __t124
		_ = _unused21_61_123
		__ffi_effect_arg_126 := message_58_117
		__ffi_effect_arg_127 := result_59_118
		_unused63_61_122 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_126, __ffi_effect_arg_127)
		_ = _unused63_61_122
		__local_var_62_128 := gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{}))
		message_63_129 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_62_128).StrVal())
		arrayEq_arg_131 := __local_var_62_128
		_ = arrayEq_arg_131
		arrayEq_arg_132 := []int64{}
		_ = arrayEq_arg_132
		result_64_130 := func() bool {
			arrayEq_leftValue := arrayEq_arg_131
			arrayEq_rightValue := arrayEq_arg_132
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_64_130
		__local_var_65_133 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_63_129))
		_ = __local_var_65_133
		var __t136 gopurs_runtime.Value
		if (result_64_130) != (true) {
			__t136 = gopurs_runtime.Apply(__local_var_65_133, gopurs_runtime.Value{})
		} else {
			__t136 = Get_Data_Unit_unit()
		}
		_unused21_66_135 := __t136
		_ = _unused21_66_135
		__ffi_effect_arg_138 := message_63_129
		__ffi_effect_arg_139 := result_64_130
		_unused70_66_134 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_138, __ffi_effect_arg_139)
		_ = _unused70_66_134
		__local_var_67_140 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		__local_var_68_141 := gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}))
		message_69_142 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_67_140)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_68_141).StrVal())
		arrayEq_arg_144 := __local_var_68_141
		_ = arrayEq_arg_144
		arrayEq_arg_145 := __local_var_67_140
		_ = arrayEq_arg_145
		result_70_143 := func() bool {
			arrayEq_leftValue := arrayEq_arg_144
			arrayEq_rightValue := arrayEq_arg_145
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_70_143
		__local_var_71_146 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_69_142))
		_ = __local_var_71_146
		var __t149 gopurs_runtime.Value
		if (result_70_143) != (true) {
			__t149 = gopurs_runtime.Apply(__local_var_71_146, gopurs_runtime.Value{})
		} else {
			__t149 = Get_Data_Unit_unit()
		}
		_unused21_72_148 := __t149
		_ = _unused21_72_148
		__ffi_effect_arg_151 := message_69_142
		__ffi_effect_arg_152 := result_70_143
		_unused77_72_147 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_151, __ffi_effect_arg_152)
		_ = _unused77_72_147
		__local_var_73_153 := Main_DynamicInt64_nativeWorker(int64(0)).IntVal
		message_74_154 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_73_153))
		result_75_155 := (__local_var_73_153) == (int64(0))
		_ = result_75_155
		__local_var_76_156 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_74_154))
		_ = __local_var_76_156
		var __t159 gopurs_runtime.Value
		if (result_75_155) != (true) {
			__t159 = gopurs_runtime.Apply(__local_var_76_156, gopurs_runtime.Value{})
		} else {
			__t159 = Get_Data_Unit_unit()
		}
		_unused21_77_158 := __t159
		_ = _unused21_77_158
		__ffi_effect_arg_161 := message_74_154
		__ffi_effect_arg_162 := result_75_155
		_unused82_77_157 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_161, __ffi_effect_arg_162)
		_ = _unused82_77_157
		__local_var_78_163 := Main_DynamicInt64_nativeWorker(int64(-2147483648)).IntVal
		message_79_164 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_78_163))
		result_80_165 := (__local_var_78_163) == (int64(-2147483648))
		_ = result_80_165
		__local_var_81_166 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_79_164))
		_ = __local_var_81_166
		var __t169 gopurs_runtime.Value
		if (result_80_165) != (true) {
			__t169 = gopurs_runtime.Apply(__local_var_81_166, gopurs_runtime.Value{})
		} else {
			__t169 = Get_Data_Unit_unit()
		}
		_unused21_82_168 := __t169
		_ = _unused21_82_168
		__ffi_effect_arg_171 := message_79_164
		__ffi_effect_arg_172 := result_80_165
		_unused87_82_167 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_171, __ffi_effect_arg_172)
		_ = _unused87_82_167
		__local_var_83_173 := Main_DynamicInt64_nativeWorker(int64(2147483647)).IntVal
		message_84_174 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_83_173))
		result_85_175 := (__local_var_83_173) == (int64(2147483647))
		_ = result_85_175
		__local_var_86_176 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_84_174))
		_ = __local_var_86_176
		var __t179 gopurs_runtime.Value
		if (result_85_175) != (true) {
			__t179 = gopurs_runtime.Apply(__local_var_86_176, gopurs_runtime.Value{})
		} else {
			__t179 = Get_Data_Unit_unit()
		}
		_unused21_87_178 := __t179
		_ = _unused21_87_178
		__ffi_effect_arg_181 := message_84_174
		__ffi_effect_arg_182 := result_85_175
		_unused92_87_177 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_181, __ffi_effect_arg_182)
		_ = _unused92_87_177
		__local_var_88_183 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-7))).IntVal
		message_89_184 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-7)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_88_183))
		result_90_185 := (__local_var_88_183) == (int64(-7))
		_ = result_90_185
		__local_var_91_186 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_89_184))
		_ = __local_var_91_186
		var __t189 gopurs_runtime.Value
		if (result_90_185) != (true) {
			__t189 = gopurs_runtime.Apply(__local_var_91_186, gopurs_runtime.Value{})
		} else {
			__t189 = Get_Data_Unit_unit()
		}
		_unused21_92_188 := __t189
		_ = _unused21_92_188
		__ffi_effect_arg_191 := message_89_184
		__ffi_effect_arg_192 := result_90_185
		_unused97_92_187 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_191, __ffi_effect_arg_192)
		_ = _unused97_92_187
		__local_var_93_193 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-2147483648))).IntVal
		message_94_194 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_93_193))
		result_95_195 := (__local_var_93_193) == (int64(-2147483648))
		_ = result_95_195
		__local_var_96_196 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_94_194))
		_ = __local_var_96_196
		var __t199 gopurs_runtime.Value
		if (result_95_195) != (true) {
			__t199 = gopurs_runtime.Apply(__local_var_96_196, gopurs_runtime.Value{})
		} else {
			__t199 = Get_Data_Unit_unit()
		}
		_unused21_97_198 := __t199
		_ = _unused21_97_198
		__ffi_effect_arg_201 := message_94_194
		__ffi_effect_arg_202 := result_95_195
		_unused102_97_197 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_201, __ffi_effect_arg_202)
		_ = _unused102_97_197
		__local_var_98_203 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(2147483647))).IntVal
		message_99_204 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_98_203))
		result_100_205 := (__local_var_98_203) == (int64(2147483647))
		_ = result_100_205
		__local_var_101_206 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_99_204))
		_ = __local_var_101_206
		var __t209 gopurs_runtime.Value
		if (result_100_205) != (true) {
			__t209 = gopurs_runtime.Apply(__local_var_101_206, gopurs_runtime.Value{})
		} else {
			__t209 = Get_Data_Unit_unit()
		}
		_unused21_102_208 := __t209
		_ = _unused21_102_208
		__ffi_effect_arg_211 := message_99_204
		__ffi_effect_arg_212 := result_100_205
		_unused107_102_207 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_211, __ffi_effect_arg_212)
		_ = _unused107_102_207
		__local_var_103_213 := Main_DynamicString_nativeWorker("fallback").StrVal()
		message_104_214 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("fallback"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_103_213))
		result_105_215 := (__local_var_103_213) == ("fallback")
		_ = result_105_215
		__local_var_106_216 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_104_214))
		_ = __local_var_106_216
		var __t219 gopurs_runtime.Value
		if (result_105_215) != (true) {
			__t219 = gopurs_runtime.Apply(__local_var_106_216, gopurs_runtime.Value{})
		} else {
			__t219 = Get_Data_Unit_unit()
		}
		_unused21_107_218 := __t219
		_ = _unused21_107_218
		__ffi_effect_arg_221 := message_104_214
		__ffi_effect_arg_222 := result_105_215
		_unused112_107_217 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_221, __ffi_effect_arg_222)
		_ = _unused112_107_217
		__local_var_108_223 := (Main_DynamicBoolean_nativeWorker(false).IntVal) != (0)
		_ = __local_var_108_223
		var __t225 string
		{
			if __local_var_108_223 {
				__t225 = "Expected: false\x0aActual:   true"
				goto end_branch_225
			}
		}
		{
			__t225 = "Expected: false\x0aActual:   false"
		}
	end_branch_225:
		message_109_224 := __t225
		result_110_226 := (__local_var_108_223) != (true)
		_ = result_110_226
		__local_var_111_227 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_109_224))
		_ = __local_var_111_227
		var __t230 gopurs_runtime.Value
		if (result_110_226) != (true) {
			__t230 = gopurs_runtime.Apply(__local_var_111_227, gopurs_runtime.Value{})
		} else {
			__t230 = Get_Data_Unit_unit()
		}
		_unused21_112_229 := __t230
		_ = _unused21_112_229
		__ffi_effect_arg_232 := message_109_224
		__ffi_effect_arg_233 := result_110_226
		_unused117_112_228 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_232, __ffi_effect_arg_233)
		_ = _unused117_112_228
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
		_unused21_116_239 := __t240
		_ = _unused21_116_239
		__ffi_effect_arg_242 := message_114_235
		__ffi_effect_arg_243 := __local_var_113_234
		_unused122_116_238 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_242, __ffi_effect_arg_243)
		_ = _unused122_116_238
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
		_unused137_119_248 := gopurs_runtime.Apply(Call_Main_checkConsumer(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(consumer_118_246)), gopurs_runtime.Value{})
		_ = _unused137_119_248
		__ffi_effect_arg_250 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_250)
	})
}

//go:noinline
func Call_Main_checkConsumer(consume_0 func(int64) int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := consume_0(Main_ReturnInt64(int64(-7)))
		message_2_1 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(50)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_1_0))
		result_3_2 := (__local_var_1_0) == (int64(50))
		_ = result_3_2
		__local_var_4_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_2_1))
		_ = __local_var_4_3
		var __t5 gopurs_runtime.Value
		if (result_3_2) != (true) {
			__t5 = __local_var_4_3
		} else {
			__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_5_4 := __t5
		_unused21_6_7 := gopurs_runtime.Apply(__local_var_5_4, gopurs_runtime.Value{})
		_ = _unused21_6_7
		__ffi_effect_arg_9 := message_2_1
		__ffi_effect_arg_10 := result_3_2
		_unused4_6_6 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_10)
		_ = _unused4_6_6
		__local_var_7_11 := consume_0(gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(5))).IntVal)
		message_8_12 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_7_11))
		result_9_13 := (__local_var_7_11) == (int64(26))
		_ = result_9_13
		__local_var_10_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_12))
		_ = __local_var_10_14
		var __t17 gopurs_runtime.Value
		if (result_9_13) != (true) {
			__t17 = gopurs_runtime.Apply(__local_var_10_14, gopurs_runtime.Value{})
		} else {
			__t17 = Get_Data_Unit_unit()
		}
		_unused21_11_16 := __t17
		_ = _unused21_11_16
		__ffi_effect_arg_19 := message_8_12
		__ffi_effect_arg_20 := result_9_13
		_unused9_11_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_ = _unused9_11_15
		__local_var_12_21 := consume_0(Main_DynamicInt64_nativeWorker(int64(-3)).IntVal)
		message_13_22 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_12_21))
		result_14_23 := (__local_var_12_21) == (int64(10))
		_ = result_14_23
		__local_var_15_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_22))
		_ = __local_var_15_24
		var __t27 gopurs_runtime.Value
		if (result_14_23) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_15_24, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_unused21_16_26 := __t27
		_ = _unused21_16_26
		__ffi_effect_arg_29 := message_13_22
		__ffi_effect_arg_30 := result_14_23
		_unused14_16_25 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
		_ = _unused14_16_25
		__local_var_17_31 := consume_0(gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(0))).IntVal)
		message_18_32 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_17_31))
		result_19_33 := (__local_var_17_31) == (int64(1))
		_ = result_19_33
		__local_var_20_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_32))
		_ = __local_var_20_34
		var __t36 gopurs_runtime.Value
		if (result_19_33) != (true) {
			__t36 = gopurs_runtime.Apply(__local_var_20_34, gopurs_runtime.Value{})
		} else {
			__t36 = Get_Data_Unit_unit()
		}
		_unused21_21_35 := __t36
		_ = _unused21_21_35
		__ffi_effect_arg_38 := message_18_32
		__ffi_effect_arg_39 := result_19_33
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
