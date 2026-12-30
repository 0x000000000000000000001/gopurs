package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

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
		nativeArray_arg_115 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		__local_var_56_114 := Main_ReturnInt64Array(nativeArray_arg_115)
		message_57_116 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_56_114)).StrVal())
		arrayEq_arg_118 := __local_var_56_114
		_ = arrayEq_arg_118
		arrayEq_arg_119 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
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
		__local_var_59_120 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_116))
		_ = __local_var_59_120
		var __t123 gopurs_runtime.Value
		if (result_58_117) != (true) {
			__t123 = gopurs_runtime.Apply(__local_var_59_120, gopurs_runtime.Value{})
		} else {
			__t123 = Get_Data_Unit_unit()
		}
		_unused21_60_122 := __t123
		_ = _unused21_60_122
		__ffi_effect_arg_125 := message_57_116
		__ffi_effect_arg_126 := result_58_117
		_unused63_60_121 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_125, __ffi_effect_arg_126)
		_ = _unused63_60_121
		__local_var_61_127 := gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{}))
		message_62_128 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_61_127).StrVal())
		arrayEq_arg_130 := __local_var_61_127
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
		__local_var_64_132 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_62_128))
		_ = __local_var_64_132
		var __t135 gopurs_runtime.Value
		if (result_63_129) != (true) {
			__t135 = gopurs_runtime.Apply(__local_var_64_132, gopurs_runtime.Value{})
		} else {
			__t135 = Get_Data_Unit_unit()
		}
		_unused21_65_134 := __t135
		_ = _unused21_65_134
		__ffi_effect_arg_137 := message_62_128
		__ffi_effect_arg_138 := result_63_129
		_unused70_65_133 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_137, __ffi_effect_arg_138)
		_ = _unused70_65_133
		__local_var_66_139 := gopurs_runtime.Apply(Get_Main_returnIntArray(), gopurs_runtime.IntArray([]int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}))
		message_67_140 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_66_139).StrVal())
		arrayEq_arg_142 := __local_var_66_139
		_ = arrayEq_arg_142
		arrayEq_arg_143 := []int64{int64(0), int64(-7), int64(42), int64(-2147483648), int64(2147483647)}
		_ = arrayEq_arg_143
		result_68_141 := func() bool {
			arrayEq_leftValue := arrayEq_arg_142
			arrayEq_rightValue := arrayEq_arg_143
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_68_141
		__local_var_69_144 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_67_140))
		_ = __local_var_69_144
		var __t147 gopurs_runtime.Value
		if (result_68_141) != (true) {
			__t147 = gopurs_runtime.Apply(__local_var_69_144, gopurs_runtime.Value{})
		} else {
			__t147 = Get_Data_Unit_unit()
		}
		_unused21_70_146 := __t147
		_ = _unused21_70_146
		__ffi_effect_arg_149 := message_67_140
		__ffi_effect_arg_150 := result_68_141
		_unused77_70_145 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_149, __ffi_effect_arg_150)
		_ = _unused77_70_145
		__local_var_71_151 := Main_DynamicInt64_nativeWorker(int64(0)).IntVal
		message_72_152 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_71_151))
		result_73_153 := (__local_var_71_151) == (int64(0))
		_ = result_73_153
		__local_var_74_154 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_72_152))
		_ = __local_var_74_154
		var __t157 gopurs_runtime.Value
		if (result_73_153) != (true) {
			__t157 = gopurs_runtime.Apply(__local_var_74_154, gopurs_runtime.Value{})
		} else {
			__t157 = Get_Data_Unit_unit()
		}
		_unused21_75_156 := __t157
		_ = _unused21_75_156
		__ffi_effect_arg_159 := message_72_152
		__ffi_effect_arg_160 := result_73_153
		_unused82_75_155 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_159, __ffi_effect_arg_160)
		_ = _unused82_75_155
		__local_var_76_161 := Main_DynamicInt64_nativeWorker(int64(-2147483648)).IntVal
		message_77_162 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_76_161))
		result_78_163 := (__local_var_76_161) == (int64(-2147483648))
		_ = result_78_163
		__local_var_79_164 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_77_162))
		_ = __local_var_79_164
		var __t167 gopurs_runtime.Value
		if (result_78_163) != (true) {
			__t167 = gopurs_runtime.Apply(__local_var_79_164, gopurs_runtime.Value{})
		} else {
			__t167 = Get_Data_Unit_unit()
		}
		_unused21_80_166 := __t167
		_ = _unused21_80_166
		__ffi_effect_arg_169 := message_77_162
		__ffi_effect_arg_170 := result_78_163
		_unused87_80_165 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_169, __ffi_effect_arg_170)
		_ = _unused87_80_165
		__local_var_81_171 := Main_DynamicInt64_nativeWorker(int64(2147483647)).IntVal
		message_82_172 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_81_171))
		result_83_173 := (__local_var_81_171) == (int64(2147483647))
		_ = result_83_173
		__local_var_84_174 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_82_172))
		_ = __local_var_84_174
		var __t177 gopurs_runtime.Value
		if (result_83_173) != (true) {
			__t177 = gopurs_runtime.Apply(__local_var_84_174, gopurs_runtime.Value{})
		} else {
			__t177 = Get_Data_Unit_unit()
		}
		_unused21_85_176 := __t177
		_ = _unused21_85_176
		__ffi_effect_arg_179 := message_82_172
		__ffi_effect_arg_180 := result_83_173
		_unused92_85_175 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_179, __ffi_effect_arg_180)
		_ = _unused92_85_175
		__local_var_86_181 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-7))).IntVal
		message_87_182 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-7)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_86_181))
		result_88_183 := (__local_var_86_181) == (int64(-7))
		_ = result_88_183
		__local_var_89_184 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_87_182))
		_ = __local_var_89_184
		var __t187 gopurs_runtime.Value
		if (result_88_183) != (true) {
			__t187 = gopurs_runtime.Apply(__local_var_89_184, gopurs_runtime.Value{})
		} else {
			__t187 = Get_Data_Unit_unit()
		}
		_unused21_90_186 := __t187
		_ = _unused21_90_186
		__ffi_effect_arg_189 := message_87_182
		__ffi_effect_arg_190 := result_88_183
		_unused97_90_185 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_189, __ffi_effect_arg_190)
		_ = _unused97_90_185
		__local_var_91_191 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(-2147483648))).IntVal
		message_92_192 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-2147483648)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_91_191))
		result_93_193 := (__local_var_91_191) == (int64(-2147483648))
		_ = result_93_193
		__local_var_94_194 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_92_192))
		_ = __local_var_94_194
		var __t197 gopurs_runtime.Value
		if (result_93_193) != (true) {
			__t197 = gopurs_runtime.Apply(__local_var_94_194, gopurs_runtime.Value{})
		} else {
			__t197 = Get_Data_Unit_unit()
		}
		_unused21_95_196 := __t197
		_ = _unused21_95_196
		__ffi_effect_arg_199 := message_92_192
		__ffi_effect_arg_200 := result_93_193
		_unused102_95_195 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_199, __ffi_effect_arg_200)
		_ = _unused102_95_195
		__local_var_96_201 := gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(2147483647))).IntVal
		message_97_202 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2147483647)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_96_201))
		result_98_203 := (__local_var_96_201) == (int64(2147483647))
		_ = result_98_203
		__local_var_99_204 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_97_202))
		_ = __local_var_99_204
		var __t207 gopurs_runtime.Value
		if (result_98_203) != (true) {
			__t207 = gopurs_runtime.Apply(__local_var_99_204, gopurs_runtime.Value{})
		} else {
			__t207 = Get_Data_Unit_unit()
		}
		_unused21_100_206 := __t207
		_ = _unused21_100_206
		__ffi_effect_arg_209 := message_97_202
		__ffi_effect_arg_210 := result_98_203
		_unused107_100_205 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_209, __ffi_effect_arg_210)
		_ = _unused107_100_205
		__local_var_101_211 := Main_DynamicString_nativeWorker("fallback").StrVal()
		message_102_212 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("fallback"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_101_211))
		result_103_213 := (__local_var_101_211) == ("fallback")
		_ = result_103_213
		__local_var_104_214 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_102_212))
		_ = __local_var_104_214
		var __t217 gopurs_runtime.Value
		if (result_103_213) != (true) {
			__t217 = gopurs_runtime.Apply(__local_var_104_214, gopurs_runtime.Value{})
		} else {
			__t217 = Get_Data_Unit_unit()
		}
		_unused21_105_216 := __t217
		_ = _unused21_105_216
		__ffi_effect_arg_219 := message_102_212
		__ffi_effect_arg_220 := result_103_213
		_unused112_105_215 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_219, __ffi_effect_arg_220)
		_ = _unused112_105_215
		__local_var_106_221 := (Main_DynamicBoolean_nativeWorker(false).IntVal) != (0)
		_ = __local_var_106_221
		var __t223 string
		{
			if __local_var_106_221 {
				__t223 = "Expected: false\x0aActual:   true"
				goto end_branch_223
			}
		}
		{
			__t223 = "Expected: false\x0aActual:   false"
		}
	end_branch_223:
		message_107_222 := __t223
		result_108_224 := (__local_var_106_221) != (true)
		_ = result_108_224
		__local_var_109_225 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_107_222))
		_ = __local_var_109_225
		var __t228 gopurs_runtime.Value
		if (result_108_224) != (true) {
			__t228 = gopurs_runtime.Apply(__local_var_109_225, gopurs_runtime.Value{})
		} else {
			__t228 = Get_Data_Unit_unit()
		}
		_unused21_110_227 := __t228
		_ = _unused21_110_227
		__ffi_effect_arg_230 := message_107_222
		__ffi_effect_arg_231 := result_108_224
		_unused117_110_226 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_230, __ffi_effect_arg_231)
		_ = _unused117_110_226
		__local_var_111_232 := (Main_DynamicBoolean_nativeWorker(true).IntVal) != (0)
		_ = __local_var_111_232
		var __t234 string
		{
			if __local_var_111_232 {
				__t234 = "Expected: true\x0aActual:   true"
				goto end_branch_234
			}
		}
		{
			__t234 = "Expected: true\x0aActual:   false"
		}
	end_branch_234:
		message_112_233 := __t234
		__local_var_113_235 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_112_233))
		_ = __local_var_113_235
		var __t238 gopurs_runtime.Value
		if (__local_var_111_232) != (true) {
			__t238 = gopurs_runtime.Apply(__local_var_113_235, gopurs_runtime.Value{})
		} else {
			__t238 = Get_Data_Unit_unit()
		}
		_unused21_114_237 := __t238
		_ = _unused21_114_237
		__ffi_effect_arg_240 := message_112_233
		__ffi_effect_arg_241 := __local_var_111_232
		_unused122_114_236 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_240, __ffi_effect_arg_241)
		_ = _unused122_114_236
		__native_fn_243 := func(value_115 int64) int64 {
			return gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_115, value_115), int64(1))
		}
		consumerRef_115_242 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_115 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_243(value_115.IntVal))
		}), __native_fn_243))
		refRd_st_245 := gopurs_runtime.AsEffectRef(consumerRef_115_242)
		refRd_st_245.Mu.Lock()
		refRd_val_245 := refRd_st_245.Val
		refRd_st_245.Mu.Unlock()
		consumer_116_244 := refRd_val_245
		__local_var_117_246 := gopurs_runtime.Apply(consumer_116_244, gopurs_runtime.Int(Main_ReturnInt64(int64(-7)))).IntVal
		message_118_247 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(50)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_117_246))
		result_119_248 := (__local_var_117_246) == (int64(50))
		_ = result_119_248
		__local_var_120_249 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_118_247))
		_ = __local_var_120_249
		var __t252 gopurs_runtime.Value
		if (result_119_248) != (true) {
			__t252 = gopurs_runtime.Apply(__local_var_120_249, gopurs_runtime.Value{})
		} else {
			__t252 = Get_Data_Unit_unit()
		}
		_unused21_121_251 := __t252
		_ = _unused21_121_251
		__ffi_effect_arg_254 := message_118_247
		__ffi_effect_arg_255 := result_119_248
		_unused4_121_250 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_254, __ffi_effect_arg_255)
		_ = _unused4_121_250
		__local_var_122_256 := gopurs_runtime.Apply(consumer_116_244, gopurs_runtime.Int(gopurs_runtime.Apply(Get_Main_returnInt(), gopurs_runtime.Int(int64(5))).IntVal)).IntVal
		message_123_257 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_122_256))
		result_124_258 := (__local_var_122_256) == (int64(26))
		_ = result_124_258
		__local_var_125_259 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_123_257))
		_ = __local_var_125_259
		var __t263 gopurs_runtime.Value
		if (result_124_258) != (true) {
			__t263 = gopurs_runtime.Apply(__local_var_125_259, gopurs_runtime.Value{})
		} else {
			__t263 = Get_Data_Unit_unit()
		}
		_unused21_126_262 := __t263
		_ = _unused21_126_262
		__ffi_effect_arg_265 := message_123_257
		__ffi_effect_arg_266 := result_124_258
		_unused9_126_261 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_265, __ffi_effect_arg_266)
		_ = _unused9_126_261
		__local_var_127_267 := gopurs_runtime.Apply(consumer_116_244, gopurs_runtime.Int(Main_DynamicInt64_nativeWorker(int64(-3)).IntVal)).IntVal
		message_128_268 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_127_267))
		result_129_269 := (__local_var_127_267) == (int64(10))
		_ = result_129_269
		__local_var_130_270 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_128_268))
		_ = __local_var_130_270
		var __t273 gopurs_runtime.Value
		if (result_129_269) != (true) {
			__t273 = gopurs_runtime.Apply(__local_var_130_270, gopurs_runtime.Value{})
		} else {
			__t273 = Get_Data_Unit_unit()
		}
		_unused21_131_272 := __t273
		_ = _unused21_131_272
		__ffi_effect_arg_275 := message_128_268
		__ffi_effect_arg_276 := result_129_269
		_unused14_131_271 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_275, __ffi_effect_arg_276)
		_ = _unused14_131_271
		__local_var_132_277 := gopurs_runtime.Apply(consumer_116_244, gopurs_runtime.Int(gopurs_runtime.Apply(Get_Main_dynamicInt(), gopurs_runtime.Int(int64(0))).IntVal)).IntVal
		message_133_278 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_132_277))
		result_134_279 := (__local_var_132_277) == (int64(1))
		_ = result_134_279
		__local_var_135_280 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_133_278))
		_ = __local_var_135_280
		var __t282 gopurs_runtime.Value
		if (result_134_279) != (true) {
			__t282 = gopurs_runtime.Apply(__local_var_135_280, gopurs_runtime.Value{})
		} else {
			__t282 = Get_Data_Unit_unit()
		}
		_unused21_136_281 := __t282
		_ = _unused21_136_281
		__ffi_effect_arg_284 := message_133_278
		__ffi_effect_arg_285 := result_134_279
		_unused137_126_260 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_284, __ffi_effect_arg_285)
		_ = _unused137_126_260
		__ffi_effect_arg_287 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_287)
	})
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
