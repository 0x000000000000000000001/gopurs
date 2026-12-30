package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_3436753617 = struct {
	P_end   int64
	P_start int64
}

func Get_Main_sumEvens() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sumEvens(n_0_box.IntVal))
	})
}

func Get_Main_sumArrayEvens() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(values_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sumArrayEvens___gopurs_valarr_0(values_0_box))
	})
}

func Get_Main_sumRangeEvens() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(start_0_box gopurs_runtime.Value, end_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sumRangeEvens(start_0_box.IntVal, end_1_box.IntVal))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.IntVal, actual_2_box.IntVal)
	})
}

func Get_Main_checkArray() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, values_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkArray(label_0_box.StrVal(), expected_1_box.IntVal, gopurs_runtime.UnboxIntArray(values_2_box))
	})
}

func Get_Main_checkRange() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, start_2_box gopurs_runtime.Value, end_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkRange(label_0_box.StrVal(), expected_1_box.IntVal, start_2_box.IntVal, end_3_box.IntVal)
	})
}

func Get_Main_checkBenchmark() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, n_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkBenchmark(label_0_box.StrVal(), expected_1_box.IntVal, n_2_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__inlEff_label_0_1 := "empty"
		__inlEff_expected_1_2 := int64(0)
		__inlEff_values_2_3 := []int64{}
		inputRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_3))
		refRd_st_6 := gopurs_runtime.AsEffectRef(inputRef_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		input_5_5 := refRd_val_6
		nativeArray_arg_7 := input_5_5
		__inlEff_label_0_8 := __inlEff_label_0_1
		_ = __inlEff_label_0_8
		__inlEff_expected_1_9 := __inlEff_expected_1_2
		__inlEff_actual_2_10 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_7)
		message_3_11 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_9), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_10))
		result_4_12 := (__inlEff_actual_2_10) == (__inlEff_expected_1_9)
		_ = result_4_12
		__local_var_5_13 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_11))
		_ = __local_var_5_13
		var __t15 gopurs_runtime.Value
		if (result_4_12) != (true) {
			__t15 = __local_var_5_13
		} else {
			__t15 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_14 := __t15
		_unused21_7_17 := gopurs_runtime.Apply(__local_var_6_14, gopurs_runtime.Value{})
		_ = _unused21_7_17
		__ffi_effect_arg_19 := message_3_11
		__ffi_effect_arg_20 := result_4_12
		_unused4_7_16 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_ = _unused4_7_16
		__ffi_effect_arg_22 := gopurs_runtime.ConcatString3(__inlEff_label_0_8, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_10))
		_unused4_1_0 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_22)
		_ = _unused4_1_0
		__inlEff_label_0_24 := "singleton odd"
		__inlEff_expected_1_25 := int64(0)
		__inlEff_values_2_26 := []int64{int64(7)}
		inputRef_4_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_26))
		refRd_st_29 := gopurs_runtime.AsEffectRef(inputRef_4_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		input_5_28 := refRd_val_29
		nativeArray_arg_30 := input_5_28
		__inlEff_label_0_31 := __inlEff_label_0_24
		_ = __inlEff_label_0_31
		__inlEff_expected_1_32 := __inlEff_expected_1_25
		__inlEff_actual_2_33 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_30)
		message_3_34 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_32), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_33))
		result_4_35 := (__inlEff_actual_2_33) == (__inlEff_expected_1_32)
		_ = result_4_35
		__local_var_5_36 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_34))
		_ = __local_var_5_36
		var __t38 gopurs_runtime.Value
		if (result_4_35) != (true) {
			__t38 = __local_var_5_36
		} else {
			__t38 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_37 := __t38
		_unused21_7_40 := gopurs_runtime.Apply(__local_var_6_37, gopurs_runtime.Value{})
		_ = _unused21_7_40
		__ffi_effect_arg_42 := message_3_34
		__ffi_effect_arg_43 := result_4_35
		_unused4_7_39 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_42, __ffi_effect_arg_43)
		_ = _unused4_7_39
		__ffi_effect_arg_45 := gopurs_runtime.ConcatString3(__inlEff_label_0_31, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_33))
		_unused9_2_23 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_45)
		_ = _unused9_2_23
		__inlEff_label_0_47 := "singleton even"
		__inlEff_expected_1_48 := int64(8)
		__inlEff_values_2_49 := []int64{int64(8)}
		inputRef_4_50 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_49))
		refRd_st_52 := gopurs_runtime.AsEffectRef(inputRef_4_50)
		refRd_st_52.Mu.Lock()
		refRd_val_52 := refRd_st_52.Val
		refRd_st_52.Mu.Unlock()
		input_5_51 := refRd_val_52
		nativeArray_arg_53 := input_5_51
		__inlEff_label_0_54 := __inlEff_label_0_47
		_ = __inlEff_label_0_54
		__inlEff_expected_1_55 := __inlEff_expected_1_48
		__inlEff_actual_2_56 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_53)
		message_3_57 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_55), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_56))
		result_4_58 := (__inlEff_actual_2_56) == (__inlEff_expected_1_55)
		_ = result_4_58
		__local_var_5_59 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_57))
		_ = __local_var_5_59
		var __t61 gopurs_runtime.Value
		if (result_4_58) != (true) {
			__t61 = __local_var_5_59
		} else {
			__t61 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_60 := __t61
		_unused21_7_63 := gopurs_runtime.Apply(__local_var_6_60, gopurs_runtime.Value{})
		_ = _unused21_7_63
		__ffi_effect_arg_65 := message_3_57
		__ffi_effect_arg_66 := result_4_58
		_unused4_7_62 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_65, __ffi_effect_arg_66)
		_ = _unused4_7_62
		__ffi_effect_arg_68 := gopurs_runtime.ConcatString3(__inlEff_label_0_54, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_56))
		_unused14_3_46 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_68)
		_ = _unused14_3_46
		__inlEff_label_0_70 := "singleton zero"
		__inlEff_expected_1_71 := int64(0)
		__inlEff_values_2_72 := []int64{int64(0)}
		inputRef_4_73 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_72))
		refRd_st_75 := gopurs_runtime.AsEffectRef(inputRef_4_73)
		refRd_st_75.Mu.Lock()
		refRd_val_75 := refRd_st_75.Val
		refRd_st_75.Mu.Unlock()
		input_5_74 := refRd_val_75
		nativeArray_arg_76 := input_5_74
		__inlEff_label_0_77 := __inlEff_label_0_70
		_ = __inlEff_label_0_77
		__inlEff_expected_1_78 := __inlEff_expected_1_71
		__inlEff_actual_2_79 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_76)
		message_3_80 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_78), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_79))
		result_4_81 := (__inlEff_actual_2_79) == (__inlEff_expected_1_78)
		_ = result_4_81
		__local_var_5_82 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_80))
		_ = __local_var_5_82
		var __t84 gopurs_runtime.Value
		if (result_4_81) != (true) {
			__t84 = __local_var_5_82
		} else {
			__t84 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_83 := __t84
		_unused21_7_86 := gopurs_runtime.Apply(__local_var_6_83, gopurs_runtime.Value{})
		_ = _unused21_7_86
		__ffi_effect_arg_88 := message_3_80
		__ffi_effect_arg_89 := result_4_81
		_unused4_7_85 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_88, __ffi_effect_arg_89)
		_ = _unused4_7_85
		__ffi_effect_arg_91 := gopurs_runtime.ConcatString3(__inlEff_label_0_77, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_79))
		_unused19_4_69 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_91)
		_ = _unused19_4_69
		__inlEff_label_0_93 := "even only"
		__inlEff_expected_1_94 := int64(12)
		__inlEff_values_2_95 := []int64{int64(2), int64(4), int64(6)}
		inputRef_4_96 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_95))
		refRd_st_98 := gopurs_runtime.AsEffectRef(inputRef_4_96)
		refRd_st_98.Mu.Lock()
		refRd_val_98 := refRd_st_98.Val
		refRd_st_98.Mu.Unlock()
		input_5_97 := refRd_val_98
		nativeArray_arg_99 := input_5_97
		__inlEff_label_0_100 := __inlEff_label_0_93
		_ = __inlEff_label_0_100
		__inlEff_expected_1_101 := __inlEff_expected_1_94
		__inlEff_actual_2_102 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_99)
		message_3_103 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_101), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_102))
		result_4_104 := (__inlEff_actual_2_102) == (__inlEff_expected_1_101)
		_ = result_4_104
		__local_var_5_105 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_103))
		_ = __local_var_5_105
		var __t107 gopurs_runtime.Value
		if (result_4_104) != (true) {
			__t107 = __local_var_5_105
		} else {
			__t107 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_106 := __t107
		_unused21_7_109 := gopurs_runtime.Apply(__local_var_6_106, gopurs_runtime.Value{})
		_ = _unused21_7_109
		__ffi_effect_arg_111 := message_3_103
		__ffi_effect_arg_112 := result_4_104
		_unused4_7_108 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_111, __ffi_effect_arg_112)
		_ = _unused4_7_108
		__ffi_effect_arg_114 := gopurs_runtime.ConcatString3(__inlEff_label_0_100, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_102))
		_unused24_5_92 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_114)
		_ = _unused24_5_92
		__inlEff_label_0_116 := "odd only"
		__inlEff_expected_1_117 := int64(0)
		__inlEff_values_2_118 := []int64{int64(1), int64(3), int64(5)}
		inputRef_4_119 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_118))
		refRd_st_121 := gopurs_runtime.AsEffectRef(inputRef_4_119)
		refRd_st_121.Mu.Lock()
		refRd_val_121 := refRd_st_121.Val
		refRd_st_121.Mu.Unlock()
		input_5_120 := refRd_val_121
		nativeArray_arg_122 := input_5_120
		__inlEff_label_0_123 := __inlEff_label_0_116
		_ = __inlEff_label_0_123
		__inlEff_expected_1_124 := __inlEff_expected_1_117
		__inlEff_actual_2_125 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_122)
		message_3_126 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_124), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_125))
		result_4_127 := (__inlEff_actual_2_125) == (__inlEff_expected_1_124)
		_ = result_4_127
		__local_var_5_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_126))
		_ = __local_var_5_128
		var __t130 gopurs_runtime.Value
		if (result_4_127) != (true) {
			__t130 = __local_var_5_128
		} else {
			__t130 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_129 := __t130
		_unused21_7_132 := gopurs_runtime.Apply(__local_var_6_129, gopurs_runtime.Value{})
		_ = _unused21_7_132
		__ffi_effect_arg_134 := message_3_126
		__ffi_effect_arg_135 := result_4_127
		_unused4_7_131 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_134, __ffi_effect_arg_135)
		_ = _unused4_7_131
		__ffi_effect_arg_137 := gopurs_runtime.ConcatString3(__inlEff_label_0_123, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_125))
		_unused29_6_115 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_137)
		_ = _unused29_6_115
		__inlEff_label_0_139 := "mixed parity"
		__inlEff_expected_1_140 := int64(12)
		__inlEff_values_2_141 := []int64{int64(1), int64(2), int64(3), int64(4), int64(5), int64(6)}
		inputRef_4_142 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_141))
		refRd_st_144 := gopurs_runtime.AsEffectRef(inputRef_4_142)
		refRd_st_144.Mu.Lock()
		refRd_val_144 := refRd_st_144.Val
		refRd_st_144.Mu.Unlock()
		input_5_143 := refRd_val_144
		nativeArray_arg_145 := input_5_143
		__inlEff_label_0_146 := __inlEff_label_0_139
		_ = __inlEff_label_0_146
		__inlEff_expected_1_147 := __inlEff_expected_1_140
		__inlEff_actual_2_148 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_145)
		message_3_149 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_147), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_148))
		result_4_150 := (__inlEff_actual_2_148) == (__inlEff_expected_1_147)
		_ = result_4_150
		__local_var_5_151 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_149))
		_ = __local_var_5_151
		var __t153 gopurs_runtime.Value
		if (result_4_150) != (true) {
			__t153 = __local_var_5_151
		} else {
			__t153 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_152 := __t153
		_unused21_7_155 := gopurs_runtime.Apply(__local_var_6_152, gopurs_runtime.Value{})
		_ = _unused21_7_155
		__ffi_effect_arg_157 := message_3_149
		__ffi_effect_arg_158 := result_4_150
		_unused4_7_154 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_157, __ffi_effect_arg_158)
		_ = _unused4_7_154
		__ffi_effect_arg_160 := gopurs_runtime.ConcatString3(__inlEff_label_0_146, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_148))
		_unused34_7_138 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_160)
		_ = _unused34_7_138
		__inlEff_label_0_162 := "negative values"
		__inlEff_expected_1_163 := int64(-6)
		__inlEff_values_2_164 := []int64{int64(-5), int64(-4), int64(-3), int64(-2), int64(-1)}
		inputRef_4_165 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_164))
		refRd_st_167 := gopurs_runtime.AsEffectRef(inputRef_4_165)
		refRd_st_167.Mu.Lock()
		refRd_val_167 := refRd_st_167.Val
		refRd_st_167.Mu.Unlock()
		input_5_166 := refRd_val_167
		nativeArray_arg_168 := input_5_166
		__inlEff_label_0_169 := __inlEff_label_0_162
		_ = __inlEff_label_0_169
		__inlEff_expected_1_170 := __inlEff_expected_1_163
		__inlEff_actual_2_171 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_168)
		message_3_172 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_170), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_171))
		result_4_173 := (__inlEff_actual_2_171) == (__inlEff_expected_1_170)
		_ = result_4_173
		__local_var_5_174 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_172))
		_ = __local_var_5_174
		var __t176 gopurs_runtime.Value
		if (result_4_173) != (true) {
			__t176 = __local_var_5_174
		} else {
			__t176 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_175 := __t176
		_unused21_7_178 := gopurs_runtime.Apply(__local_var_6_175, gopurs_runtime.Value{})
		_ = _unused21_7_178
		__ffi_effect_arg_180 := message_3_172
		__ffi_effect_arg_181 := result_4_173
		_unused4_7_177 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_180, __ffi_effect_arg_181)
		_ = _unused4_7_177
		__ffi_effect_arg_183 := gopurs_runtime.ConcatString3(__inlEff_label_0_169, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_171))
		_unused39_8_161 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_183)
		_ = _unused39_8_161
		__inlEff_label_0_185 := "mixed signs"
		__inlEff_expected_1_186 := int64(-2)
		__inlEff_values_2_187 := []int64{int64(-5), int64(-4), int64(-1), int64(0), int64(2), int64(7)}
		inputRef_4_188 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_187))
		refRd_st_190 := gopurs_runtime.AsEffectRef(inputRef_4_188)
		refRd_st_190.Mu.Lock()
		refRd_val_190 := refRd_st_190.Val
		refRd_st_190.Mu.Unlock()
		input_5_189 := refRd_val_190
		nativeArray_arg_191 := input_5_189
		__inlEff_label_0_192 := __inlEff_label_0_185
		_ = __inlEff_label_0_192
		__inlEff_expected_1_193 := __inlEff_expected_1_186
		__inlEff_actual_2_194 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_191)
		message_3_195 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_193), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_194))
		result_4_196 := (__inlEff_actual_2_194) == (__inlEff_expected_1_193)
		_ = result_4_196
		__local_var_5_197 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_195))
		_ = __local_var_5_197
		var __t199 gopurs_runtime.Value
		if (result_4_196) != (true) {
			__t199 = __local_var_5_197
		} else {
			__t199 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_198 := __t199
		_unused21_7_201 := gopurs_runtime.Apply(__local_var_6_198, gopurs_runtime.Value{})
		_ = _unused21_7_201
		__ffi_effect_arg_203 := message_3_195
		__ffi_effect_arg_204 := result_4_196
		_unused4_7_200 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_203, __ffi_effect_arg_204)
		_ = _unused4_7_200
		__ffi_effect_arg_206 := gopurs_runtime.ConcatString3(__inlEff_label_0_192, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_194))
		_unused44_9_184 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_206)
		_ = _unused44_9_184
		__inlEff_label_0_208 := "duplicates"
		__inlEff_expected_1_209 := int64(-4)
		__inlEff_values_2_210 := []int64{int64(2), int64(-4), int64(2), int64(-4)}
		inputRef_4_211 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_210))
		refRd_st_213 := gopurs_runtime.AsEffectRef(inputRef_4_211)
		refRd_st_213.Mu.Lock()
		refRd_val_213 := refRd_st_213.Val
		refRd_st_213.Mu.Unlock()
		input_5_212 := refRd_val_213
		nativeArray_arg_214 := input_5_212
		__inlEff_label_0_215 := __inlEff_label_0_208
		_ = __inlEff_label_0_215
		__inlEff_expected_1_216 := __inlEff_expected_1_209
		__inlEff_actual_2_217 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_214)
		message_3_218 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_216), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_217))
		result_4_219 := (__inlEff_actual_2_217) == (__inlEff_expected_1_216)
		_ = result_4_219
		__local_var_5_220 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_218))
		_ = __local_var_5_220
		var __t222 gopurs_runtime.Value
		if (result_4_219) != (true) {
			__t222 = __local_var_5_220
		} else {
			__t222 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_221 := __t222
		_unused21_7_224 := gopurs_runtime.Apply(__local_var_6_221, gopurs_runtime.Value{})
		_ = _unused21_7_224
		__ffi_effect_arg_226 := message_3_218
		__ffi_effect_arg_227 := result_4_219
		_unused4_7_223 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_226, __ffi_effect_arg_227)
		_ = _unused4_7_223
		__ffi_effect_arg_229 := gopurs_runtime.ConcatString3(__inlEff_label_0_215, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_217))
		_unused49_10_207 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_229)
		_ = _unused49_10_207
		__inlEff_label_0_231 := "minimum int"
		__inlEff_expected_1_232 := int64(-2147483648)
		__inlEff_values_2_233 := []int64{int64(-2147483648)}
		inputRef_4_234 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_233))
		refRd_st_236 := gopurs_runtime.AsEffectRef(inputRef_4_234)
		refRd_st_236.Mu.Lock()
		refRd_val_236 := refRd_st_236.Val
		refRd_st_236.Mu.Unlock()
		input_5_235 := refRd_val_236
		nativeArray_arg_237 := input_5_235
		__inlEff_label_0_238 := __inlEff_label_0_231
		_ = __inlEff_label_0_238
		__inlEff_expected_1_239 := __inlEff_expected_1_232
		__inlEff_actual_2_240 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_237)
		message_3_241 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_239), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_240))
		result_4_242 := (__inlEff_actual_2_240) == (__inlEff_expected_1_239)
		_ = result_4_242
		__local_var_5_243 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_241))
		_ = __local_var_5_243
		var __t245 gopurs_runtime.Value
		if (result_4_242) != (true) {
			__t245 = __local_var_5_243
		} else {
			__t245 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_244 := __t245
		_unused21_7_247 := gopurs_runtime.Apply(__local_var_6_244, gopurs_runtime.Value{})
		_ = _unused21_7_247
		__ffi_effect_arg_249 := message_3_241
		__ffi_effect_arg_250 := result_4_242
		_unused4_7_246 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_249, __ffi_effect_arg_250)
		_ = _unused4_7_246
		__ffi_effect_arg_252 := gopurs_runtime.ConcatString3(__inlEff_label_0_238, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_240))
		_unused54_11_230 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_252)
		_ = _unused54_11_230
		__inlEff_label_0_254 := "maximum int is odd"
		__inlEff_expected_1_255 := int64(0)
		__inlEff_values_2_256 := []int64{int64(2147483647)}
		inputRef_4_257 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_256))
		refRd_st_259 := gopurs_runtime.AsEffectRef(inputRef_4_257)
		refRd_st_259.Mu.Lock()
		refRd_val_259 := refRd_st_259.Val
		refRd_st_259.Mu.Unlock()
		input_5_258 := refRd_val_259
		nativeArray_arg_260 := input_5_258
		__inlEff_label_0_261 := __inlEff_label_0_254
		_ = __inlEff_label_0_261
		__inlEff_expected_1_262 := __inlEff_expected_1_255
		__inlEff_actual_2_263 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_260)
		message_3_264 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_262), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_263))
		result_4_265 := (__inlEff_actual_2_263) == (__inlEff_expected_1_262)
		_ = result_4_265
		__local_var_5_266 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_264))
		_ = __local_var_5_266
		var __t268 gopurs_runtime.Value
		if (result_4_265) != (true) {
			__t268 = __local_var_5_266
		} else {
			__t268 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_267 := __t268
		_unused21_7_270 := gopurs_runtime.Apply(__local_var_6_267, gopurs_runtime.Value{})
		_ = _unused21_7_270
		__ffi_effect_arg_272 := message_3_264
		__ffi_effect_arg_273 := result_4_265
		_unused4_7_269 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_272, __ffi_effect_arg_273)
		_ = _unused4_7_269
		__ffi_effect_arg_275 := gopurs_runtime.ConcatString3(__inlEff_label_0_261, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_263))
		_unused59_12_253 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_275)
		_ = _unused59_12_253
		__inlEff_label_0_277 := "maximum even int"
		__inlEff_expected_1_278 := int64(2147483646)
		__inlEff_values_2_279 := []int64{int64(2147483646)}
		inputRef_4_280 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_279))
		refRd_st_282 := gopurs_runtime.AsEffectRef(inputRef_4_280)
		refRd_st_282.Mu.Lock()
		refRd_val_282 := refRd_st_282.Val
		refRd_st_282.Mu.Unlock()
		input_5_281 := refRd_val_282
		nativeArray_arg_283 := input_5_281
		__inlEff_label_0_284 := __inlEff_label_0_277
		_ = __inlEff_label_0_284
		__inlEff_expected_1_285 := __inlEff_expected_1_278
		__inlEff_actual_2_286 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_283)
		message_3_287 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_285), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_286))
		result_4_288 := (__inlEff_actual_2_286) == (__inlEff_expected_1_285)
		_ = result_4_288
		__local_var_5_289 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_287))
		_ = __local_var_5_289
		var __t291 gopurs_runtime.Value
		if (result_4_288) != (true) {
			__t291 = __local_var_5_289
		} else {
			__t291 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_290 := __t291
		_unused21_7_293 := gopurs_runtime.Apply(__local_var_6_290, gopurs_runtime.Value{})
		_ = _unused21_7_293
		__ffi_effect_arg_295 := message_3_287
		__ffi_effect_arg_296 := result_4_288
		_unused4_7_292 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_295, __ffi_effect_arg_296)
		_ = _unused4_7_292
		__ffi_effect_arg_298 := gopurs_runtime.ConcatString3(__inlEff_label_0_284, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_286))
		_unused64_13_276 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_298)
		_ = _unused64_13_276
		__inlEff_label_0_300 := "bounds with cancellation"
		__inlEff_expected_1_301 := int64(0)
		__inlEff_values_2_302 := []int64{int64(2147483646), int64(-2147483648), int64(2)}
		inputRef_4_303 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_302))
		refRd_st_305 := gopurs_runtime.AsEffectRef(inputRef_4_303)
		refRd_st_305.Mu.Lock()
		refRd_val_305 := refRd_st_305.Val
		refRd_st_305.Mu.Unlock()
		input_5_304 := refRd_val_305
		nativeArray_arg_306 := input_5_304
		__inlEff_label_0_307 := __inlEff_label_0_300
		_ = __inlEff_label_0_307
		__inlEff_expected_1_308 := __inlEff_expected_1_301
		__inlEff_actual_2_309 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_306)
		message_3_310 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_308), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_309))
		result_4_311 := (__inlEff_actual_2_309) == (__inlEff_expected_1_308)
		_ = result_4_311
		__local_var_5_312 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_310))
		_ = __local_var_5_312
		var __t314 gopurs_runtime.Value
		if (result_4_311) != (true) {
			__t314 = __local_var_5_312
		} else {
			__t314 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_313 := __t314
		_unused21_7_316 := gopurs_runtime.Apply(__local_var_6_313, gopurs_runtime.Value{})
		_ = _unused21_7_316
		__ffi_effect_arg_318 := message_3_310
		__ffi_effect_arg_319 := result_4_311
		_unused4_7_315 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_318, __ffi_effect_arg_319)
		_ = _unused4_7_315
		__ffi_effect_arg_321 := gopurs_runtime.ConcatString3(__inlEff_label_0_307, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_309))
		_unused69_14_299 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_321)
		_ = _unused69_14_299
		__inlEff_label_0_323 := "ascending range"
		__inlEff_expected_1_324 := int64(12)
		__inlEff_start_2_325 := int64(1)
		__inlEff_end_3_326 := int64(6)
		inputRef_5_327 := gopurs_runtime.NewEffectRef(BoxRec_Main_3436753617(GRec_Main_3436753617{__inlEff_end_3_326, __inlEff_start_2_325}))
		refRd_st_329 := gopurs_runtime.AsEffectRef(inputRef_5_327)
		refRd_st_329.Mu.Lock()
		refRd_val_329 := refRd_st_329.Val
		refRd_st_329.Mu.Unlock()
		input_6_328 := refRd_val_329
		__inlEff_label_0_330 := __inlEff_label_0_323
		_ = __inlEff_label_0_330
		__inlEff_expected_1_331 := __inlEff_expected_1_324
		__inlEff_actual_2_332 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_328, "start").IntVal, gopurs_runtime.RecordGet(input_6_328, "end").IntVal)
		message_3_333 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_331), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_332))
		result_4_334 := (__inlEff_actual_2_332) == (__inlEff_expected_1_331)
		_ = result_4_334
		__local_var_5_335 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_333))
		_ = __local_var_5_335
		var __t337 gopurs_runtime.Value
		if (result_4_334) != (true) {
			__t337 = __local_var_5_335
		} else {
			__t337 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_336 := __t337
		_unused21_7_339 := gopurs_runtime.Apply(__local_var_6_336, gopurs_runtime.Value{})
		_ = _unused21_7_339
		__ffi_effect_arg_341 := message_3_333
		__ffi_effect_arg_342 := result_4_334
		_unused4_7_338 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_341, __ffi_effect_arg_342)
		_ = _unused4_7_338
		__ffi_effect_arg_344 := gopurs_runtime.ConcatString3(__inlEff_label_0_330, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_332))
		_unused73_15_322 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_344)
		_ = _unused73_15_322
		__inlEff_label_0_346 := "descending range"
		__inlEff_expected_1_347 := int64(12)
		__inlEff_start_2_348 := int64(6)
		__inlEff_end_3_349 := int64(1)
		inputRef_5_350 := gopurs_runtime.NewEffectRef(BoxRec_Main_3436753617(GRec_Main_3436753617{__inlEff_end_3_349, __inlEff_start_2_348}))
		refRd_st_352 := gopurs_runtime.AsEffectRef(inputRef_5_350)
		refRd_st_352.Mu.Lock()
		refRd_val_352 := refRd_st_352.Val
		refRd_st_352.Mu.Unlock()
		input_6_351 := refRd_val_352
		__inlEff_label_0_353 := __inlEff_label_0_346
		_ = __inlEff_label_0_353
		__inlEff_expected_1_354 := __inlEff_expected_1_347
		__inlEff_actual_2_355 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_351, "start").IntVal, gopurs_runtime.RecordGet(input_6_351, "end").IntVal)
		message_3_356 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_354), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_355))
		result_4_357 := (__inlEff_actual_2_355) == (__inlEff_expected_1_354)
		_ = result_4_357
		__local_var_5_358 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_356))
		_ = __local_var_5_358
		var __t360 gopurs_runtime.Value
		if (result_4_357) != (true) {
			__t360 = __local_var_5_358
		} else {
			__t360 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_359 := __t360
		_unused21_7_362 := gopurs_runtime.Apply(__local_var_6_359, gopurs_runtime.Value{})
		_ = _unused21_7_362
		__ffi_effect_arg_364 := message_3_356
		__ffi_effect_arg_365 := result_4_357
		_unused4_7_361 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_364, __ffi_effect_arg_365)
		_ = _unused4_7_361
		__ffi_effect_arg_367 := gopurs_runtime.ConcatString3(__inlEff_label_0_353, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_355))
		_unused77_16_345 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_367)
		_ = _unused77_16_345
		__inlEff_label_0_369 := "negative ascending range"
		__inlEff_expected_1_370 := int64(-6)
		__inlEff_start_2_371 := int64(-5)
		__inlEff_end_3_372 := int64(-1)
		inputRef_5_373 := gopurs_runtime.NewEffectRef(BoxRec_Main_3436753617(GRec_Main_3436753617{__inlEff_end_3_372, __inlEff_start_2_371}))
		refRd_st_375 := gopurs_runtime.AsEffectRef(inputRef_5_373)
		refRd_st_375.Mu.Lock()
		refRd_val_375 := refRd_st_375.Val
		refRd_st_375.Mu.Unlock()
		input_6_374 := refRd_val_375
		__inlEff_label_0_376 := __inlEff_label_0_369
		_ = __inlEff_label_0_376
		__inlEff_expected_1_377 := __inlEff_expected_1_370
		__inlEff_actual_2_378 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_374, "start").IntVal, gopurs_runtime.RecordGet(input_6_374, "end").IntVal)
		message_3_379 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_377), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_378))
		result_4_380 := (__inlEff_actual_2_378) == (__inlEff_expected_1_377)
		_ = result_4_380
		__local_var_5_381 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_379))
		_ = __local_var_5_381
		var __t383 gopurs_runtime.Value
		if (result_4_380) != (true) {
			__t383 = __local_var_5_381
		} else {
			__t383 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_382 := __t383
		_unused21_7_385 := gopurs_runtime.Apply(__local_var_6_382, gopurs_runtime.Value{})
		_ = _unused21_7_385
		__ffi_effect_arg_387 := message_3_379
		__ffi_effect_arg_388 := result_4_380
		_unused4_7_384 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_387, __ffi_effect_arg_388)
		_ = _unused4_7_384
		__ffi_effect_arg_390 := gopurs_runtime.ConcatString3(__inlEff_label_0_376, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_378))
		_unused81_17_368 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_390)
		_ = _unused81_17_368
		__inlEff_label_0_392 := "negative descending range"
		__inlEff_expected_1_393 := int64(-6)
		__inlEff_start_2_394 := int64(-1)
		__inlEff_end_3_395 := int64(-5)
		inputRef_5_396 := gopurs_runtime.NewEffectRef(BoxRec_Main_3436753617(GRec_Main_3436753617{__inlEff_end_3_395, __inlEff_start_2_394}))
		refRd_st_398 := gopurs_runtime.AsEffectRef(inputRef_5_396)
		refRd_st_398.Mu.Lock()
		refRd_val_398 := refRd_st_398.Val
		refRd_st_398.Mu.Unlock()
		input_6_397 := refRd_val_398
		__inlEff_label_0_399 := __inlEff_label_0_392
		_ = __inlEff_label_0_399
		__inlEff_expected_1_400 := __inlEff_expected_1_393
		__inlEff_actual_2_401 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_397, "start").IntVal, gopurs_runtime.RecordGet(input_6_397, "end").IntVal)
		message_3_402 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_400), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_401))
		result_4_403 := (__inlEff_actual_2_401) == (__inlEff_expected_1_400)
		_ = result_4_403
		__local_var_5_404 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_402))
		_ = __local_var_5_404
		var __t406 gopurs_runtime.Value
		if (result_4_403) != (true) {
			__t406 = __local_var_5_404
		} else {
			__t406 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_405 := __t406
		_unused21_7_408 := gopurs_runtime.Apply(__local_var_6_405, gopurs_runtime.Value{})
		_ = _unused21_7_408
		__ffi_effect_arg_410 := message_3_402
		__ffi_effect_arg_411 := result_4_403
		_unused4_7_407 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_410, __ffi_effect_arg_411)
		_ = _unused4_7_407
		__ffi_effect_arg_413 := gopurs_runtime.ConcatString3(__inlEff_label_0_399, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_401))
		_unused85_18_391 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_413)
		_ = _unused85_18_391
		__inlEff_label_0_415 := "range crossing zero"
		__inlEff_expected_1_416 := int64(0)
		__inlEff_start_2_417 := int64(-3)
		__inlEff_end_3_418 := int64(3)
		inputRef_5_419 := gopurs_runtime.NewEffectRef(BoxRec_Main_3436753617(GRec_Main_3436753617{__inlEff_end_3_418, __inlEff_start_2_417}))
		refRd_st_421 := gopurs_runtime.AsEffectRef(inputRef_5_419)
		refRd_st_421.Mu.Lock()
		refRd_val_421 := refRd_st_421.Val
		refRd_st_421.Mu.Unlock()
		input_6_420 := refRd_val_421
		__inlEff_label_0_422 := __inlEff_label_0_415
		_ = __inlEff_label_0_422
		__inlEff_expected_1_423 := __inlEff_expected_1_416
		__inlEff_actual_2_424 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_420, "start").IntVal, gopurs_runtime.RecordGet(input_6_420, "end").IntVal)
		message_3_425 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_423), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_424))
		result_4_426 := (__inlEff_actual_2_424) == (__inlEff_expected_1_423)
		_ = result_4_426
		__local_var_5_427 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_425))
		_ = __local_var_5_427
		var __t429 gopurs_runtime.Value
		if (result_4_426) != (true) {
			__t429 = __local_var_5_427
		} else {
			__t429 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_428 := __t429
		_unused21_7_431 := gopurs_runtime.Apply(__local_var_6_428, gopurs_runtime.Value{})
		_ = _unused21_7_431
		__ffi_effect_arg_433 := message_3_425
		__ffi_effect_arg_434 := result_4_426
		_unused4_7_430 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_433, __ffi_effect_arg_434)
		_ = _unused4_7_430
		__ffi_effect_arg_436 := gopurs_runtime.ConcatString3(__inlEff_label_0_422, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_424))
		_unused89_19_414 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_436)
		_ = _unused89_19_414
		__inlEff_label_0_438 := "minimum boundary range"
		__inlEff_expected_1_439 := int64(-2147483648)
		__inlEff_start_2_440 := int64(-2147483648)
		__inlEff_end_3_441 := int64(-2147483647)
		inputRef_5_442 := gopurs_runtime.NewEffectRef(BoxRec_Main_3436753617(GRec_Main_3436753617{__inlEff_end_3_441, __inlEff_start_2_440}))
		refRd_st_444 := gopurs_runtime.AsEffectRef(inputRef_5_442)
		refRd_st_444.Mu.Lock()
		refRd_val_444 := refRd_st_444.Val
		refRd_st_444.Mu.Unlock()
		input_6_443 := refRd_val_444
		__inlEff_label_0_445 := __inlEff_label_0_438
		_ = __inlEff_label_0_445
		__inlEff_expected_1_446 := __inlEff_expected_1_439
		__inlEff_actual_2_447 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_443, "start").IntVal, gopurs_runtime.RecordGet(input_6_443, "end").IntVal)
		message_3_448 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_446), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_447))
		result_4_449 := (__inlEff_actual_2_447) == (__inlEff_expected_1_446)
		_ = result_4_449
		__local_var_5_450 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_448))
		_ = __local_var_5_450
		var __t452 gopurs_runtime.Value
		if (result_4_449) != (true) {
			__t452 = __local_var_5_450
		} else {
			__t452 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_451 := __t452
		_unused21_7_454 := gopurs_runtime.Apply(__local_var_6_451, gopurs_runtime.Value{})
		_ = _unused21_7_454
		__ffi_effect_arg_456 := message_3_448
		__ffi_effect_arg_457 := result_4_449
		_unused4_7_453 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_456, __ffi_effect_arg_457)
		_ = _unused4_7_453
		__ffi_effect_arg_459 := gopurs_runtime.ConcatString3(__inlEff_label_0_445, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_447))
		_unused93_20_437 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_459)
		_ = _unused93_20_437
		__inlEff_label_0_461 := "minimum boundary reversed"
		__inlEff_expected_1_462 := int64(-2147483648)
		__inlEff_start_2_463 := int64(-2147483647)
		__inlEff_end_3_464 := int64(-2147483648)
		inputRef_5_465 := gopurs_runtime.NewEffectRef(BoxRec_Main_3436753617(GRec_Main_3436753617{__inlEff_end_3_464, __inlEff_start_2_463}))
		refRd_st_467 := gopurs_runtime.AsEffectRef(inputRef_5_465)
		refRd_st_467.Mu.Lock()
		refRd_val_467 := refRd_st_467.Val
		refRd_st_467.Mu.Unlock()
		input_6_466 := refRd_val_467
		__inlEff_label_0_468 := __inlEff_label_0_461
		_ = __inlEff_label_0_468
		__inlEff_expected_1_469 := __inlEff_expected_1_462
		__inlEff_actual_2_470 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_466, "start").IntVal, gopurs_runtime.RecordGet(input_6_466, "end").IntVal)
		message_3_471 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_469), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_470))
		result_4_472 := (__inlEff_actual_2_470) == (__inlEff_expected_1_469)
		_ = result_4_472
		__local_var_5_473 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_471))
		_ = __local_var_5_473
		var __t475 gopurs_runtime.Value
		if (result_4_472) != (true) {
			__t475 = __local_var_5_473
		} else {
			__t475 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_474 := __t475
		_unused21_7_477 := gopurs_runtime.Apply(__local_var_6_474, gopurs_runtime.Value{})
		_ = _unused21_7_477
		__ffi_effect_arg_479 := message_3_471
		__ffi_effect_arg_480 := result_4_472
		_unused4_7_476 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_479, __ffi_effect_arg_480)
		_ = _unused4_7_476
		__ffi_effect_arg_482 := gopurs_runtime.ConcatString3(__inlEff_label_0_468, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_470))
		_unused97_21_460 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_482)
		_ = _unused97_21_460
		__inlEff_label_0_484 := "maximum boundary range"
		__inlEff_expected_1_485 := int64(2147483646)
		__inlEff_start_2_486 := int64(2147483646)
		__inlEff_end_3_487 := int64(2147483647)
		inputRef_5_488 := gopurs_runtime.NewEffectRef(BoxRec_Main_3436753617(GRec_Main_3436753617{__inlEff_end_3_487, __inlEff_start_2_486}))
		refRd_st_490 := gopurs_runtime.AsEffectRef(inputRef_5_488)
		refRd_st_490.Mu.Lock()
		refRd_val_490 := refRd_st_490.Val
		refRd_st_490.Mu.Unlock()
		input_6_489 := refRd_val_490
		__inlEff_label_0_491 := __inlEff_label_0_484
		_ = __inlEff_label_0_491
		__inlEff_expected_1_492 := __inlEff_expected_1_485
		__inlEff_actual_2_493 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_489, "start").IntVal, gopurs_runtime.RecordGet(input_6_489, "end").IntVal)
		message_3_494 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_492), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_493))
		result_4_495 := (__inlEff_actual_2_493) == (__inlEff_expected_1_492)
		_ = result_4_495
		__local_var_5_496 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_494))
		_ = __local_var_5_496
		var __t498 gopurs_runtime.Value
		if (result_4_495) != (true) {
			__t498 = __local_var_5_496
		} else {
			__t498 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_497 := __t498
		_unused21_7_500 := gopurs_runtime.Apply(__local_var_6_497, gopurs_runtime.Value{})
		_ = _unused21_7_500
		__ffi_effect_arg_502 := message_3_494
		__ffi_effect_arg_503 := result_4_495
		_unused4_7_499 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_502, __ffi_effect_arg_503)
		_ = _unused4_7_499
		__ffi_effect_arg_505 := gopurs_runtime.ConcatString3(__inlEff_label_0_491, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_493))
		_unused101_22_483 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_505)
		_ = _unused101_22_483
		__inlEff_label_0_507 := "maximum boundary reversed"
		__inlEff_expected_1_508 := int64(2147483646)
		__inlEff_start_2_509 := int64(2147483647)
		__inlEff_end_3_510 := int64(2147483646)
		inputRef_5_511 := gopurs_runtime.NewEffectRef(BoxRec_Main_3436753617(GRec_Main_3436753617{__inlEff_end_3_510, __inlEff_start_2_509}))
		refRd_st_513 := gopurs_runtime.AsEffectRef(inputRef_5_511)
		refRd_st_513.Mu.Lock()
		refRd_val_513 := refRd_st_513.Val
		refRd_st_513.Mu.Unlock()
		input_6_512 := refRd_val_513
		__inlEff_label_0_514 := __inlEff_label_0_507
		_ = __inlEff_label_0_514
		__inlEff_expected_1_515 := __inlEff_expected_1_508
		__inlEff_actual_2_516 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_512, "start").IntVal, gopurs_runtime.RecordGet(input_6_512, "end").IntVal)
		message_3_517 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_515), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_516))
		result_4_518 := (__inlEff_actual_2_516) == (__inlEff_expected_1_515)
		_ = result_4_518
		__local_var_5_519 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_517))
		_ = __local_var_5_519
		var __t521 gopurs_runtime.Value
		if (result_4_518) != (true) {
			__t521 = __local_var_5_519
		} else {
			__t521 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_520 := __t521
		_unused21_7_523 := gopurs_runtime.Apply(__local_var_6_520, gopurs_runtime.Value{})
		_ = _unused21_7_523
		__ffi_effect_arg_525 := message_3_517
		__ffi_effect_arg_526 := result_4_518
		_unused4_7_522 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_525, __ffi_effect_arg_526)
		_ = _unused4_7_522
		__ffi_effect_arg_528 := gopurs_runtime.ConcatString3(__inlEff_label_0_514, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_516))
		_unused105_23_506 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_528)
		_ = _unused105_23_506
		__inlEff_label_0_530 := "benchmark n=0 descends"
		__inlEff_expected_1_531 := int64(0)
		__inlEff_n_2_532 := int64(0)
		inputRef_4_533 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_n_2_532))
		refRd_st_535 := gopurs_runtime.AsEffectRef(inputRef_4_533)
		refRd_st_535.Mu.Lock()
		refRd_val_535 := refRd_st_535.Val
		refRd_st_535.Mu.Unlock()
		input_5_534 := refRd_val_535
		__inlEff_label_0_536 := __inlEff_label_0_530
		_ = __inlEff_label_0_536
		__inlEff_expected_1_537 := __inlEff_expected_1_531
		__inlEff_actual_2_538 := Call_Main_sumEvens(input_5_534.IntVal)
		message_3_539 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_537), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_538))
		result_4_540 := (__inlEff_actual_2_538) == (__inlEff_expected_1_537)
		_ = result_4_540
		__local_var_5_541 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_539))
		_ = __local_var_5_541
		var __t543 gopurs_runtime.Value
		if (result_4_540) != (true) {
			__t543 = __local_var_5_541
		} else {
			__t543 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_542 := __t543
		_unused21_7_545 := gopurs_runtime.Apply(__local_var_6_542, gopurs_runtime.Value{})
		_ = _unused21_7_545
		__ffi_effect_arg_547 := message_3_539
		__ffi_effect_arg_548 := result_4_540
		_unused4_7_544 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_547, __ffi_effect_arg_548)
		_ = _unused4_7_544
		__ffi_effect_arg_550 := gopurs_runtime.ConcatString3(__inlEff_label_0_536, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_538))
		_unused109_24_529 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_550)
		_ = _unused109_24_529
		__inlEff_label_0_552 := "benchmark n=1 filters to empty"
		__inlEff_expected_1_553 := int64(0)
		__inlEff_n_2_554 := int64(1)
		inputRef_4_555 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_n_2_554))
		refRd_st_557 := gopurs_runtime.AsEffectRef(inputRef_4_555)
		refRd_st_557.Mu.Lock()
		refRd_val_557 := refRd_st_557.Val
		refRd_st_557.Mu.Unlock()
		input_5_556 := refRd_val_557
		__inlEff_label_0_558 := __inlEff_label_0_552
		_ = __inlEff_label_0_558
		__inlEff_expected_1_559 := __inlEff_expected_1_553
		__inlEff_actual_2_560 := Call_Main_sumEvens(input_5_556.IntVal)
		message_3_561 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_559), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_560))
		result_4_562 := (__inlEff_actual_2_560) == (__inlEff_expected_1_559)
		_ = result_4_562
		__local_var_5_563 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_561))
		_ = __local_var_5_563
		var __t565 gopurs_runtime.Value
		if (result_4_562) != (true) {
			__t565 = __local_var_5_563
		} else {
			__t565 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_564 := __t565
		_unused21_7_567 := gopurs_runtime.Apply(__local_var_6_564, gopurs_runtime.Value{})
		_ = _unused21_7_567
		__ffi_effect_arg_569 := message_3_561
		__ffi_effect_arg_570 := result_4_562
		_unused4_7_566 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_569, __ffi_effect_arg_570)
		_ = _unused4_7_566
		__ffi_effect_arg_572 := gopurs_runtime.ConcatString3(__inlEff_label_0_558, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_560))
		_unused113_25_551 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_572)
		_ = _unused113_25_551
		__inlEff_label_0_574 := "benchmark n=2"
		__inlEff_expected_1_575 := int64(2)
		__inlEff_n_2_576 := int64(2)
		inputRef_4_577 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_n_2_576))
		refRd_st_579 := gopurs_runtime.AsEffectRef(inputRef_4_577)
		refRd_st_579.Mu.Lock()
		refRd_val_579 := refRd_st_579.Val
		refRd_st_579.Mu.Unlock()
		input_5_578 := refRd_val_579
		__inlEff_label_0_580 := __inlEff_label_0_574
		_ = __inlEff_label_0_580
		__inlEff_expected_1_581 := __inlEff_expected_1_575
		__inlEff_actual_2_582 := Call_Main_sumEvens(input_5_578.IntVal)
		message_3_583 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_581), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_582))
		result_4_584 := (__inlEff_actual_2_582) == (__inlEff_expected_1_581)
		_ = result_4_584
		__local_var_5_585 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_583))
		_ = __local_var_5_585
		var __t587 gopurs_runtime.Value
		if (result_4_584) != (true) {
			__t587 = __local_var_5_585
		} else {
			__t587 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_586 := __t587
		_unused21_7_589 := gopurs_runtime.Apply(__local_var_6_586, gopurs_runtime.Value{})
		_ = _unused21_7_589
		__ffi_effect_arg_591 := message_3_583
		__ffi_effect_arg_592 := result_4_584
		_unused4_7_588 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_591, __ffi_effect_arg_592)
		_ = _unused4_7_588
		__ffi_effect_arg_594 := gopurs_runtime.ConcatString3(__inlEff_label_0_580, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_582))
		_unused117_26_573 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_594)
		_ = _unused117_26_573
		__inlEff_label_0_596 := "benchmark negative n"
		__inlEff_expected_1_597 := int64(-6)
		__inlEff_n_2_598 := int64(-4)
		inputRef_4_599 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_n_2_598))
		refRd_st_601 := gopurs_runtime.AsEffectRef(inputRef_4_599)
		refRd_st_601.Mu.Lock()
		refRd_val_601 := refRd_st_601.Val
		refRd_st_601.Mu.Unlock()
		input_5_600 := refRd_val_601
		__inlEff_label_0_602 := __inlEff_label_0_596
		_ = __inlEff_label_0_602
		__inlEff_expected_1_603 := __inlEff_expected_1_597
		__inlEff_actual_2_604 := Call_Main_sumEvens(input_5_600.IntVal)
		message_3_605 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_603), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_604))
		result_4_606 := (__inlEff_actual_2_604) == (__inlEff_expected_1_603)
		_ = result_4_606
		__local_var_5_607 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_605))
		_ = __local_var_5_607
		var __t609 gopurs_runtime.Value
		if (result_4_606) != (true) {
			__t609 = __local_var_5_607
		} else {
			__t609 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_608 := __t609
		_unused21_7_611 := gopurs_runtime.Apply(__local_var_6_608, gopurs_runtime.Value{})
		_ = _unused21_7_611
		__ffi_effect_arg_613 := message_3_605
		__ffi_effect_arg_614 := result_4_606
		_unused4_7_610 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_613, __ffi_effect_arg_614)
		_ = _unused4_7_610
		__ffi_effect_arg_616 := gopurs_runtime.ConcatString3(__inlEff_label_0_602, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_604))
		_unused121_27_595 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_616)
		_ = _unused121_27_595
		__inlEff_label_0_618 := "benchmark n=900"
		__inlEff_expected_1_619 := int64(202950)
		__inlEff_n_2_620 := int64(900)
		inputRef_4_621 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_n_2_620))
		refRd_st_623 := gopurs_runtime.AsEffectRef(inputRef_4_621)
		refRd_st_623.Mu.Lock()
		refRd_val_623 := refRd_st_623.Val
		refRd_st_623.Mu.Unlock()
		input_5_622 := refRd_val_623
		__inlEff_label_0_624 := __inlEff_label_0_618
		_ = __inlEff_label_0_624
		__inlEff_expected_1_625 := __inlEff_expected_1_619
		__inlEff_actual_2_626 := Call_Main_sumEvens(input_5_622.IntVal)
		message_3_627 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_625), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_626))
		result_4_628 := (__inlEff_actual_2_626) == (__inlEff_expected_1_625)
		_ = result_4_628
		__local_var_5_629 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_627))
		_ = __local_var_5_629
		var __t631 gopurs_runtime.Value
		if (result_4_628) != (true) {
			__t631 = __local_var_5_629
		} else {
			__t631 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_630 := __t631
		_unused21_7_633 := gopurs_runtime.Apply(__local_var_6_630, gopurs_runtime.Value{})
		_ = _unused21_7_633
		__ffi_effect_arg_635 := message_3_627
		__ffi_effect_arg_636 := result_4_628
		_unused4_7_632 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_635, __ffi_effect_arg_636)
		_ = _unused4_7_632
		__ffi_effect_arg_638 := gopurs_runtime.ConcatString3(__inlEff_label_0_624, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_626))
		_unused125_28_617 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_638)
		_ = _unused125_28_617
		__ffi_effect_arg_640 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_640)
	})
}

//go:noinline
func Call_Main___gopurs_cold_range_0(seed_c int64, start_c int64, end_c int64) int64 {
	scalarFold_arg_0 := Get_Data_Semiring_intAdd()
	_ = scalarFold_arg_0
	scalarFold_arg_1 := seed_c
	_ = scalarFold_arg_1
	arrayIntrinsic_arg_2 := func(x_1 int64) bool {
		return ((x_1) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_2
	arrayIntrinsic_arg_3 := gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(start_c), gopurs_runtime.Int(end_c))
	_ = arrayIntrinsic_arg_3
	scalarFold_arg_4 := gopurs_runtime.IntArray(func() []int64 {
		arr_val_filterImpl2 := arrayIntrinsic_arg_3
		_ = arr_val_filterImpl2
		res_go_filterImpl2 := make([]int64, 0)
		if arr_go_filterImpl2_u8, arr_go_filterImpl2_ok8 := gopurs_runtime.BorrowByteSlice(arr_val_filterImpl2); arr_go_filterImpl2_ok8 {
			for _, v_filterImpl2_u8 := range arr_go_filterImpl2_u8 {
				v_filterImpl2 := int64(v_filterImpl2_u8)
				if arrayIntrinsic_arg_2(v_filterImpl2) {
					if (len(res_go_filterImpl2)) == (0) {
						res_go_filterImpl2 = make([]int64, 0, min(256, len(arr_go_filterImpl2_u8)))
					}
					res_go_filterImpl2 = append(res_go_filterImpl2, v_filterImpl2)
				}
			}
		} else {
			if arr_go_filterImpl2_i32, arr_go_filterImpl2_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_filterImpl2); arr_go_filterImpl2_ok32 {
				for _, v_filterImpl2_i32 := range arr_go_filterImpl2_i32 {
					v_filterImpl2 := int64(v_filterImpl2_i32)
					if arrayIntrinsic_arg_2(v_filterImpl2) {
						if (len(res_go_filterImpl2)) == (0) {
							res_go_filterImpl2 = make([]int64, 0, min(256, len(arr_go_filterImpl2_i32)))
						}
						res_go_filterImpl2 = append(res_go_filterImpl2, v_filterImpl2)
					}
				}
			} else {
				if arr_go_filterImpl2_i64, arr_go_filterImpl2_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_filterImpl2); arr_go_filterImpl2_ok64 {
					for _, v_filterImpl2 := range arr_go_filterImpl2_i64 {
						if arrayIntrinsic_arg_2(v_filterImpl2) {
							if (len(res_go_filterImpl2)) == (0) {
								res_go_filterImpl2 = make([]int64, 0, min(256, len(arr_go_filterImpl2_i64)))
							}
							res_go_filterImpl2 = append(res_go_filterImpl2, v_filterImpl2)
						}
					}
				} else {
					arr_go_filterImpl2_box := gopurs_runtime.ArrayValues(arr_val_filterImpl2)
					_ = arr_go_filterImpl2_box
					for _, v_filterImpl2_box := range arr_go_filterImpl2_box {
						v_filterImpl2 := v_filterImpl2_box.IntVal
						if arrayIntrinsic_arg_2(v_filterImpl2) {
							if (len(res_go_filterImpl2)) == (0) {
								res_go_filterImpl2 = make([]int64, 0, min(256, len(arr_go_filterImpl2_box)))
							}
							res_go_filterImpl2 = append(res_go_filterImpl2, v_filterImpl2)
						}
					}
				}
			}
		}
		return res_go_filterImpl2
	}())
	_ = scalarFold_arg_4
	return func() int64 {
		scalarFold_input := scalarFold_arg_4
		scalarFold_result := scalarFold_arg_1
		if scalarFold_input.Type == gopurs_runtime.TypeInt32Array {
			scalarFold_ints32 := gopurs_runtime.Int32Slice(scalarFold_input)
			if (len(scalarFold_ints32)) > (0) {
				scalarFold_result = int64((int32(scalarFold_result)) + (gopurs_runtime.SumInt32(scalarFold_ints32)))
			}
		} else {
			scalarFold_result = gopurs_runtime.SumIntArraySlow(scalarFold_input, scalarFold_result)
		}
		return scalarFold_result
	}()
}

func Call_Main___gopurs_hot_range_1(seed_h int64, start_h int64, end_h int64) int64 {
	if ((start_h) == (int64(int32(start_h)))) && ((end_h) == (int64(int32(end_h)))) {
		if (start_h) > (end_h) {
			start_h, end_h = end_h, start_h
		}
		start_h = (start_h) + ((-start_h) & (int64(1)))
		if (start_h) > (end_h) {
			return seed_h
		}
		scev_cnt := ((uint64((end_h) - (start_h))) >> (1)) + (uint64(1))
		return int64(int32((uint64(seed_h)) + (((scev_cnt) * (uint64(start_h))) + ((uint64(2)) * (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1))))))
	}
	return Call_Main___gopurs_cold_range_0(seed_h, start_h, end_h)
}

func Call_Main_sumEvens(n_0 int64) int64 {
	rangeFold_arg_0 := int64(0)
	_ = rangeFold_arg_0
	rangeFold_arg_1 := int64(1)
	_ = rangeFold_arg_1
	rangeFold_arg_2 := n_0
	_ = rangeFold_arg_2
	return Call_Main___gopurs_hot_range_1(rangeFold_arg_0, rangeFold_arg_1, rangeFold_arg_2)
}

func Call_Main_sumArrayEvens___gopurs_valarr_0_u8(values_0 []byte) int64 {
	scalarFold_arg_0 := Get_Data_Semiring_intAdd()
	_ = scalarFold_arg_0
	scalarFold_arg_1 := int64(0)
	_ = scalarFold_arg_1
	arrayIntrinsic_arg_2 := func(x_1 int64) bool {
		return ((x_1) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_2
	arrayIntrinsic_arg_3 := values_0
	_ = arrayIntrinsic_arg_3
	scalarFold_arg_4 := gopurs_runtime.IntArray(func() []int64 {
		arr_val_filterImpl1 := arrayIntrinsic_arg_3
		_ = arr_val_filterImpl1
		arr_go_filterImpl1 := arr_val_filterImpl1
		_ = arr_go_filterImpl1
		res_go_filterImpl1 := make([]int64, 0)
		for _, _va_v8 := range arr_go_filterImpl1 {
			v_filterImpl1 := int64(_va_v8)
			if arrayIntrinsic_arg_2(v_filterImpl1) {
				if (len(res_go_filterImpl1)) == (0) {
					res_go_filterImpl1 = make([]int64, 0, min(256, len(arr_go_filterImpl1)))
				}
				res_go_filterImpl1 = append(res_go_filterImpl1, v_filterImpl1)
			}
		}
		return res_go_filterImpl1
	}())
	_ = scalarFold_arg_4
	return func() int64 {
		scalarFold_input := scalarFold_arg_4
		scalarFold_result := scalarFold_arg_1
		if scalarFold_input.Type == gopurs_runtime.TypeInt32Array {
			scalarFold_ints32 := gopurs_runtime.Int32Slice(scalarFold_input)
			if (len(scalarFold_ints32)) > (0) {
				scalarFold_result = int64((int32(scalarFold_result)) + (gopurs_runtime.SumInt32(scalarFold_ints32)))
			}
		} else {
			scalarFold_result = gopurs_runtime.SumIntArraySlow(scalarFold_input, scalarFold_result)
		}
		return scalarFold_result
	}()
}

func Call_Main_sumArrayEvens___gopurs_valarr_0_i32(values_0 []int32) int64 {
	scalarFold_arg_0 := Get_Data_Semiring_intAdd()
	_ = scalarFold_arg_0
	scalarFold_arg_1 := int64(0)
	_ = scalarFold_arg_1
	arrayIntrinsic_arg_2 := func(x_1 int64) bool {
		return ((x_1) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_2
	arrayIntrinsic_arg_3 := values_0
	_ = arrayIntrinsic_arg_3
	scalarFold_arg_4 := gopurs_runtime.IntArray(func() []int64 {
		arr_val_filterImpl1 := arrayIntrinsic_arg_3
		_ = arr_val_filterImpl1
		arr_go_filterImpl1 := arr_val_filterImpl1
		_ = arr_go_filterImpl1
		res_go_filterImpl1 := make([]int64, 0)
		for _, _va_v32 := range arr_go_filterImpl1 {
			v_filterImpl1 := int64(_va_v32)
			if arrayIntrinsic_arg_2(v_filterImpl1) {
				if (len(res_go_filterImpl1)) == (0) {
					res_go_filterImpl1 = make([]int64, 0, min(256, len(arr_go_filterImpl1)))
				}
				res_go_filterImpl1 = append(res_go_filterImpl1, v_filterImpl1)
			}
		}
		return res_go_filterImpl1
	}())
	_ = scalarFold_arg_4
	return func() int64 {
		scalarFold_input := scalarFold_arg_4
		scalarFold_result := scalarFold_arg_1
		if scalarFold_input.Type == gopurs_runtime.TypeInt32Array {
			scalarFold_ints32 := gopurs_runtime.Int32Slice(scalarFold_input)
			if (len(scalarFold_ints32)) > (0) {
				scalarFold_result = int64((int32(scalarFold_result)) + (gopurs_runtime.SumInt32(scalarFold_ints32)))
			}
		} else {
			scalarFold_result = gopurs_runtime.SumIntArraySlow(scalarFold_input, scalarFold_result)
		}
		return scalarFold_result
	}()
}

func Call_Main_sumArrayEvens___gopurs_valarr_0_val(values_0 []gopurs_runtime.Value) int64 {
	scalarFold_arg_0 := Get_Data_Semiring_intAdd()
	_ = scalarFold_arg_0
	scalarFold_arg_1 := int64(0)
	_ = scalarFold_arg_1
	arrayIntrinsic_arg_2 := func(x_1 int64) bool {
		return ((x_1) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_2
	arrayIntrinsic_arg_3 := values_0
	_ = arrayIntrinsic_arg_3
	scalarFold_arg_4 := gopurs_runtime.IntArray(func() []int64 {
		arr_val_filterImpl1 := arrayIntrinsic_arg_3
		_ = arr_val_filterImpl1
		arr_go_filterImpl1 := arr_val_filterImpl1
		_ = arr_go_filterImpl1
		res_go_filterImpl1 := make([]int64, 0)
		for _, _va_vv := range arr_go_filterImpl1 {
			v_filterImpl1 := _va_vv.IntVal
			if arrayIntrinsic_arg_2(v_filterImpl1) {
				if (len(res_go_filterImpl1)) == (0) {
					res_go_filterImpl1 = make([]int64, 0, min(256, len(arr_go_filterImpl1)))
				}
				res_go_filterImpl1 = append(res_go_filterImpl1, v_filterImpl1)
			}
		}
		return res_go_filterImpl1
	}())
	_ = scalarFold_arg_4
	return func() int64 {
		scalarFold_input := scalarFold_arg_4
		scalarFold_result := scalarFold_arg_1
		if scalarFold_input.Type == gopurs_runtime.TypeInt32Array {
			scalarFold_ints32 := gopurs_runtime.Int32Slice(scalarFold_input)
			if (len(scalarFold_ints32)) > (0) {
				scalarFold_result = int64((int32(scalarFold_result)) + (gopurs_runtime.SumInt32(scalarFold_ints32)))
			}
		} else {
			scalarFold_result = gopurs_runtime.SumIntArraySlow(scalarFold_input, scalarFold_result)
		}
		return scalarFold_result
	}()
}

func Call_Main_sumArrayEvens___gopurs_valarr_0(values_0 gopurs_runtime.Value) int64 {
	if values_0.Type == gopurs_runtime.TypeByteArray {
		return Call_Main_sumArrayEvens___gopurs_valarr_0_u8(gopurs_runtime.ByteSlice(values_0))
	}
	if values_0.Type == gopurs_runtime.TypeInt32Array {
		return Call_Main_sumArrayEvens___gopurs_valarr_0_i32(gopurs_runtime.Int32Slice(values_0))
	}
	if values_0.Type == gopurs_runtime.TypeIntArray {
		return Call_Main_sumArrayEvens(gopurs_runtime.Int64Slice(values_0))
	}
	return Call_Main_sumArrayEvens___gopurs_valarr_0_val(gopurs_runtime.ValueSlice(values_0))
}

func Call_Main_sumArrayEvens(values_0 []int64) int64 {
	scalarFold_arg_0 := Get_Data_Semiring_intAdd()
	_ = scalarFold_arg_0
	scalarFold_arg_1 := int64(0)
	_ = scalarFold_arg_1
	arrayIntrinsic_arg_2 := func(x_1 int64) bool {
		return ((x_1) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_2
	arrayIntrinsic_arg_3 := values_0
	_ = arrayIntrinsic_arg_3
	scalarFold_arg_4 := gopurs_runtime.IntArray(func() []int64 {
		arr_val_filterImpl1 := arrayIntrinsic_arg_3
		_ = arr_val_filterImpl1
		arr_go_filterImpl1 := arr_val_filterImpl1
		_ = arr_go_filterImpl1
		res_go_filterImpl1 := make([]int64, 0)
		for _, v_filterImpl1 := range arr_go_filterImpl1 {
			if arrayIntrinsic_arg_2(v_filterImpl1) {
				if (len(res_go_filterImpl1)) == (0) {
					res_go_filterImpl1 = make([]int64, 0, min(256, len(arr_go_filterImpl1)))
				}
				res_go_filterImpl1 = append(res_go_filterImpl1, v_filterImpl1)
			}
		}
		return res_go_filterImpl1
	}())
	_ = scalarFold_arg_4
	return func() int64 {
		scalarFold_input := scalarFold_arg_4
		scalarFold_result := scalarFold_arg_1
		if scalarFold_input.Type == gopurs_runtime.TypeInt32Array {
			scalarFold_ints32 := gopurs_runtime.Int32Slice(scalarFold_input)
			if (len(scalarFold_ints32)) > (0) {
				scalarFold_result = int64((int32(scalarFold_result)) + (gopurs_runtime.SumInt32(scalarFold_ints32)))
			}
		} else {
			scalarFold_result = gopurs_runtime.SumIntArraySlow(scalarFold_input, scalarFold_result)
		}
		return scalarFold_result
	}()
}

//go:noinline
func Call_Main___gopurs_cold_range_2(seed_c int64, start_c int64, end_c int64) int64 {
	scalarFold_arg_0 := Get_Data_Semiring_intAdd()
	_ = scalarFold_arg_0
	scalarFold_arg_1 := seed_c
	_ = scalarFold_arg_1
	arrayIntrinsic_arg_2 := func(x_2 int64) bool {
		return ((x_2) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_2
	arrayIntrinsic_arg_3 := gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(start_c), gopurs_runtime.Int(end_c))
	_ = arrayIntrinsic_arg_3
	scalarFold_arg_4 := gopurs_runtime.IntArray(func() []int64 {
		arr_val_filterImpl2 := arrayIntrinsic_arg_3
		_ = arr_val_filterImpl2
		res_go_filterImpl2 := make([]int64, 0)
		if arr_go_filterImpl2_u8, arr_go_filterImpl2_ok8 := gopurs_runtime.BorrowByteSlice(arr_val_filterImpl2); arr_go_filterImpl2_ok8 {
			for _, v_filterImpl2_u8 := range arr_go_filterImpl2_u8 {
				v_filterImpl2 := int64(v_filterImpl2_u8)
				if arrayIntrinsic_arg_2(v_filterImpl2) {
					if (len(res_go_filterImpl2)) == (0) {
						res_go_filterImpl2 = make([]int64, 0, min(256, len(arr_go_filterImpl2_u8)))
					}
					res_go_filterImpl2 = append(res_go_filterImpl2, v_filterImpl2)
				}
			}
		} else {
			if arr_go_filterImpl2_i32, arr_go_filterImpl2_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_filterImpl2); arr_go_filterImpl2_ok32 {
				for _, v_filterImpl2_i32 := range arr_go_filterImpl2_i32 {
					v_filterImpl2 := int64(v_filterImpl2_i32)
					if arrayIntrinsic_arg_2(v_filterImpl2) {
						if (len(res_go_filterImpl2)) == (0) {
							res_go_filterImpl2 = make([]int64, 0, min(256, len(arr_go_filterImpl2_i32)))
						}
						res_go_filterImpl2 = append(res_go_filterImpl2, v_filterImpl2)
					}
				}
			} else {
				if arr_go_filterImpl2_i64, arr_go_filterImpl2_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_filterImpl2); arr_go_filterImpl2_ok64 {
					for _, v_filterImpl2 := range arr_go_filterImpl2_i64 {
						if arrayIntrinsic_arg_2(v_filterImpl2) {
							if (len(res_go_filterImpl2)) == (0) {
								res_go_filterImpl2 = make([]int64, 0, min(256, len(arr_go_filterImpl2_i64)))
							}
							res_go_filterImpl2 = append(res_go_filterImpl2, v_filterImpl2)
						}
					}
				} else {
					arr_go_filterImpl2_box := gopurs_runtime.ArrayValues(arr_val_filterImpl2)
					_ = arr_go_filterImpl2_box
					for _, v_filterImpl2_box := range arr_go_filterImpl2_box {
						v_filterImpl2 := v_filterImpl2_box.IntVal
						if arrayIntrinsic_arg_2(v_filterImpl2) {
							if (len(res_go_filterImpl2)) == (0) {
								res_go_filterImpl2 = make([]int64, 0, min(256, len(arr_go_filterImpl2_box)))
							}
							res_go_filterImpl2 = append(res_go_filterImpl2, v_filterImpl2)
						}
					}
				}
			}
		}
		return res_go_filterImpl2
	}())
	_ = scalarFold_arg_4
	return func() int64 {
		scalarFold_input := scalarFold_arg_4
		scalarFold_result := scalarFold_arg_1
		if scalarFold_input.Type == gopurs_runtime.TypeInt32Array {
			scalarFold_ints32 := gopurs_runtime.Int32Slice(scalarFold_input)
			if (len(scalarFold_ints32)) > (0) {
				scalarFold_result = int64((int32(scalarFold_result)) + (gopurs_runtime.SumInt32(scalarFold_ints32)))
			}
		} else {
			scalarFold_result = gopurs_runtime.SumIntArraySlow(scalarFold_input, scalarFold_result)
		}
		return scalarFold_result
	}()
}

func Call_Main___gopurs_hot_range_3(seed_h int64, start_h int64, end_h int64) int64 {
	if ((start_h) == (int64(int32(start_h)))) && ((end_h) == (int64(int32(end_h)))) {
		if (start_h) > (end_h) {
			start_h, end_h = end_h, start_h
		}
		start_h = (start_h) + ((-start_h) & (int64(1)))
		if (start_h) > (end_h) {
			return seed_h
		}
		scev_cnt := ((uint64((end_h) - (start_h))) >> (1)) + (uint64(1))
		return int64(int32((uint64(seed_h)) + (((scev_cnt) * (uint64(start_h))) + ((uint64(2)) * (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1))))))
	}
	return Call_Main___gopurs_cold_range_2(seed_h, start_h, end_h)
}

func Call_Main_sumRangeEvens(start_0 int64, end_1 int64) int64 {
	rangeFold_arg_0 := int64(0)
	_ = rangeFold_arg_0
	rangeFold_arg_1 := start_0
	_ = rangeFold_arg_1
	rangeFold_arg_2 := end_1
	_ = rangeFold_arg_2
	return Call_Main___gopurs_hot_range_3(rangeFold_arg_0, rangeFold_arg_1, rangeFold_arg_2)
}

func Exec_Main_check(label_0 string, expected_1 int64, actual_2 int64) gopurs_runtime.Value {
	message_3_0 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(expected_1), "\x0aActual:   ", Data_Show_ShowIntImpl(actual_2))
	result_4_1 := (actual_2) == (expected_1)
	_ = result_4_1
	__local_var_5_2 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_0))
	_ = __local_var_5_2
	var __t4 gopurs_runtime.Value
	if (result_4_1) != (true) {
		__t4 = __local_var_5_2
	} else {
		__t4 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_3 := __t4
	_unused21_7_6 := gopurs_runtime.Apply(__local_var_6_3, gopurs_runtime.Value{})
	_ = _unused21_7_6
	__ffi_effect_arg_8 := message_3_0
	__ffi_effect_arg_9 := result_4_1
	_unused4_7_5 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_9)
	_ = _unused4_7_5
	__ffi_effect_arg_11 := gopurs_runtime.ConcatString3(label_0, ": ", Data_Show_ShowIntImpl(actual_2))
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
}

func Call_Main_check(label_0 string, expected_1 int64, actual_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_check(label_0, expected_1, actual_2)
	})
}

func Exec_Main_checkArray(label_0 string, expected_1 int64, values_2 []int64) gopurs_runtime.Value {
	inputRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(values_2))
	refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_4_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	input_5_1 := refRd_val_2
	nativeArray_arg_3 := input_5_1
	__inlEff_label_0_4 := label_0
	_ = __inlEff_label_0_4
	__inlEff_expected_1_5 := expected_1
	__inlEff_actual_2_6 := Call_Main_sumArrayEvens___gopurs_valarr_0(nativeArray_arg_3)
	message_3_7 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_5), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_6))
	result_4_8 := (__inlEff_actual_2_6) == (__inlEff_expected_1_5)
	_ = result_4_8
	__local_var_5_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_7))
	_ = __local_var_5_9
	var __t11 gopurs_runtime.Value
	if (result_4_8) != (true) {
		__t11 = __local_var_5_9
	} else {
		__t11 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_10 := __t11
	_unused21_7_13 := gopurs_runtime.Apply(__local_var_6_10, gopurs_runtime.Value{})
	_ = _unused21_7_13
	__ffi_effect_arg_15 := message_3_7
	__ffi_effect_arg_16 := result_4_8
	_unused4_7_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_15, __ffi_effect_arg_16)
	_ = _unused4_7_12
	__ffi_effect_arg_18 := gopurs_runtime.ConcatString3(__inlEff_label_0_4, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_6))
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
}

func Call_Main_checkArray(label_0 string, expected_1 int64, values_2 []int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkArray(label_0, expected_1, values_2)
	})
}

func Exec_Main_checkRange(label_0 string, expected_1 int64, start_2 int64, end_3 int64) gopurs_runtime.Value {
	inputRef_5_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_3436753617(GRec_Main_3436753617{end_3, start_2}))
	refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_5_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	input_6_1 := refRd_val_2
	__inlEff_label_0_3 := label_0
	_ = __inlEff_label_0_3
	__inlEff_expected_1_4 := expected_1
	__inlEff_actual_2_5 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_1, "start").IntVal, gopurs_runtime.RecordGet(input_6_1, "end").IntVal)
	message_3_6 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_4), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_5))
	result_4_7 := (__inlEff_actual_2_5) == (__inlEff_expected_1_4)
	_ = result_4_7
	__local_var_5_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_6))
	_ = __local_var_5_8
	var __t10 gopurs_runtime.Value
	if (result_4_7) != (true) {
		__t10 = __local_var_5_8
	} else {
		__t10 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_9 := __t10
	_unused21_7_12 := gopurs_runtime.Apply(__local_var_6_9, gopurs_runtime.Value{})
	_ = _unused21_7_12
	__ffi_effect_arg_14 := message_3_6
	__ffi_effect_arg_15 := result_4_7
	_unused4_7_11 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
	_ = _unused4_7_11
	__ffi_effect_arg_17 := gopurs_runtime.ConcatString3(__inlEff_label_0_3, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_5))
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_17)
}

func Call_Main_checkRange(label_0 string, expected_1 int64, start_2 int64, end_3 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkRange(label_0, expected_1, start_2, end_3)
	})
}

func Exec_Main_checkBenchmark(label_0 string, expected_1 int64, n_2 int64) gopurs_runtime.Value {
	inputRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(n_2))
	refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_4_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	input_5_1 := refRd_val_2
	__inlEff_label_0_3 := label_0
	_ = __inlEff_label_0_3
	__inlEff_expected_1_4 := expected_1
	__inlEff_actual_2_5 := Call_Main_sumEvens(input_5_1.IntVal)
	message_3_6 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__inlEff_expected_1_4), "\x0aActual:   ", Data_Show_ShowIntImpl(__inlEff_actual_2_5))
	result_4_7 := (__inlEff_actual_2_5) == (__inlEff_expected_1_4)
	_ = result_4_7
	__local_var_5_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_6))
	_ = __local_var_5_8
	var __t10 gopurs_runtime.Value
	if (result_4_7) != (true) {
		__t10 = __local_var_5_8
	} else {
		__t10 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_6_9 := __t10
	_unused21_7_12 := gopurs_runtime.Apply(__local_var_6_9, gopurs_runtime.Value{})
	_ = _unused21_7_12
	__ffi_effect_arg_14 := message_3_6
	__ffi_effect_arg_15 := result_4_7
	_unused4_7_11 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
	_ = _unused4_7_11
	__ffi_effect_arg_17 := gopurs_runtime.ConcatString3(__inlEff_label_0_3, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_5))
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_17)
}

func Call_Main_checkBenchmark(label_0 string, expected_1 int64, n_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkBenchmark(label_0, expected_1, n_2)
	})
}

func BoxRec_Main_3436753617(orig GRec_Main_3436753617) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_end), gopurs_runtime.Int(orig.P_start))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("end", "start")
