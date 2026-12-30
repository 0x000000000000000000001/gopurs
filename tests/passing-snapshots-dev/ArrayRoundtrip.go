package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_sumEvens() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sumEvens(n_0_box.IntVal))
	})
}

func Get_Main_sumArrayEvens() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(values_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sumArrayEvens(gopurs_runtime.UnboxIntArray(values_0_box)))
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
		__inlEff_expected_1_9 := __inlEff_expected_1_2
		__inlEff_actual_2_10 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_7))
		__local_var_3_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_10), gopurs_runtime.Int(__inlEff_expected_1_9)))
		_unused4_4_12 := gopurs_runtime.Apply(__local_var_3_11, gopurs_runtime.Value{})
		_ = _unused4_4_12
		__ffi_effect_arg_14 := gopurs_runtime.ConcatString3(__inlEff_label_0_8, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_10))
		_unused4_1_0 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
		_ = _unused4_1_0
		__inlEff_label_0_16 := "singleton odd"
		__inlEff_expected_1_17 := int64(0)
		__inlEff_values_2_18 := []int64{int64(7)}
		inputRef_4_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_18))
		refRd_st_21 := gopurs_runtime.AsEffectRef(inputRef_4_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		input_5_20 := refRd_val_21
		nativeArray_arg_22 := input_5_20
		__inlEff_label_0_23 := __inlEff_label_0_16
		__inlEff_expected_1_24 := __inlEff_expected_1_17
		__inlEff_actual_2_25 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_22))
		__local_var_3_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_25), gopurs_runtime.Int(__inlEff_expected_1_24)))
		_unused4_4_27 := gopurs_runtime.Apply(__local_var_3_26, gopurs_runtime.Value{})
		_ = _unused4_4_27
		__ffi_effect_arg_29 := gopurs_runtime.ConcatString3(__inlEff_label_0_23, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_25))
		_unused9_2_15 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_29)
		_ = _unused9_2_15
		__inlEff_label_0_31 := "singleton even"
		__inlEff_expected_1_32 := int64(8)
		__inlEff_values_2_33 := []int64{int64(8)}
		inputRef_4_34 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_33))
		refRd_st_36 := gopurs_runtime.AsEffectRef(inputRef_4_34)
		refRd_st_36.Mu.Lock()
		refRd_val_36 := refRd_st_36.Val
		refRd_st_36.Mu.Unlock()
		input_5_35 := refRd_val_36
		nativeArray_arg_37 := input_5_35
		__inlEff_label_0_38 := __inlEff_label_0_31
		__inlEff_expected_1_39 := __inlEff_expected_1_32
		__inlEff_actual_2_40 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_37))
		__local_var_3_41 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_40), gopurs_runtime.Int(__inlEff_expected_1_39)))
		_unused4_4_42 := gopurs_runtime.Apply(__local_var_3_41, gopurs_runtime.Value{})
		_ = _unused4_4_42
		__ffi_effect_arg_44 := gopurs_runtime.ConcatString3(__inlEff_label_0_38, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_40))
		_unused14_3_30 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_44)
		_ = _unused14_3_30
		__inlEff_label_0_46 := "singleton zero"
		__inlEff_expected_1_47 := int64(0)
		__inlEff_values_2_48 := []int64{int64(0)}
		inputRef_4_49 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_48))
		refRd_st_51 := gopurs_runtime.AsEffectRef(inputRef_4_49)
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		input_5_50 := refRd_val_51
		nativeArray_arg_52 := input_5_50
		__inlEff_label_0_53 := __inlEff_label_0_46
		__inlEff_expected_1_54 := __inlEff_expected_1_47
		__inlEff_actual_2_55 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_52))
		__local_var_3_56 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_55), gopurs_runtime.Int(__inlEff_expected_1_54)))
		_unused4_4_57 := gopurs_runtime.Apply(__local_var_3_56, gopurs_runtime.Value{})
		_ = _unused4_4_57
		__ffi_effect_arg_59 := gopurs_runtime.ConcatString3(__inlEff_label_0_53, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_55))
		_unused19_4_45 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_59)
		_ = _unused19_4_45
		__inlEff_label_0_61 := "even only"
		__inlEff_expected_1_62 := int64(12)
		__inlEff_values_2_63 := []int64{int64(2), int64(4), int64(6)}
		inputRef_4_64 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_63))
		refRd_st_66 := gopurs_runtime.AsEffectRef(inputRef_4_64)
		refRd_st_66.Mu.Lock()
		refRd_val_66 := refRd_st_66.Val
		refRd_st_66.Mu.Unlock()
		input_5_65 := refRd_val_66
		nativeArray_arg_67 := input_5_65
		__inlEff_label_0_68 := __inlEff_label_0_61
		__inlEff_expected_1_69 := __inlEff_expected_1_62
		__inlEff_actual_2_70 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_67))
		__local_var_3_71 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_70), gopurs_runtime.Int(__inlEff_expected_1_69)))
		_unused4_4_72 := gopurs_runtime.Apply(__local_var_3_71, gopurs_runtime.Value{})
		_ = _unused4_4_72
		__ffi_effect_arg_74 := gopurs_runtime.ConcatString3(__inlEff_label_0_68, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_70))
		_unused24_5_60 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_74)
		_ = _unused24_5_60
		__inlEff_label_0_76 := "odd only"
		__inlEff_expected_1_77 := int64(0)
		__inlEff_values_2_78 := []int64{int64(1), int64(3), int64(5)}
		inputRef_4_79 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_78))
		refRd_st_81 := gopurs_runtime.AsEffectRef(inputRef_4_79)
		refRd_st_81.Mu.Lock()
		refRd_val_81 := refRd_st_81.Val
		refRd_st_81.Mu.Unlock()
		input_5_80 := refRd_val_81
		nativeArray_arg_82 := input_5_80
		__inlEff_label_0_83 := __inlEff_label_0_76
		__inlEff_expected_1_84 := __inlEff_expected_1_77
		__inlEff_actual_2_85 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_82))
		__local_var_3_86 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_85), gopurs_runtime.Int(__inlEff_expected_1_84)))
		_unused4_4_87 := gopurs_runtime.Apply(__local_var_3_86, gopurs_runtime.Value{})
		_ = _unused4_4_87
		__ffi_effect_arg_89 := gopurs_runtime.ConcatString3(__inlEff_label_0_83, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_85))
		_unused29_6_75 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_89)
		_ = _unused29_6_75
		__inlEff_label_0_91 := "mixed parity"
		__inlEff_expected_1_92 := int64(12)
		__inlEff_values_2_93 := []int64{int64(1), int64(2), int64(3), int64(4), int64(5), int64(6)}
		inputRef_4_94 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_93))
		refRd_st_96 := gopurs_runtime.AsEffectRef(inputRef_4_94)
		refRd_st_96.Mu.Lock()
		refRd_val_96 := refRd_st_96.Val
		refRd_st_96.Mu.Unlock()
		input_5_95 := refRd_val_96
		nativeArray_arg_97 := input_5_95
		__inlEff_label_0_98 := __inlEff_label_0_91
		__inlEff_expected_1_99 := __inlEff_expected_1_92
		__inlEff_actual_2_100 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_97))
		__local_var_3_101 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_100), gopurs_runtime.Int(__inlEff_expected_1_99)))
		_unused4_4_102 := gopurs_runtime.Apply(__local_var_3_101, gopurs_runtime.Value{})
		_ = _unused4_4_102
		__ffi_effect_arg_104 := gopurs_runtime.ConcatString3(__inlEff_label_0_98, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_100))
		_unused34_7_90 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_104)
		_ = _unused34_7_90
		__inlEff_label_0_106 := "negative values"
		__inlEff_expected_1_107 := int64(-6)
		__inlEff_values_2_108 := []int64{int64(-5), int64(-4), int64(-3), int64(-2), int64(-1)}
		inputRef_4_109 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_108))
		refRd_st_111 := gopurs_runtime.AsEffectRef(inputRef_4_109)
		refRd_st_111.Mu.Lock()
		refRd_val_111 := refRd_st_111.Val
		refRd_st_111.Mu.Unlock()
		input_5_110 := refRd_val_111
		nativeArray_arg_112 := input_5_110
		__inlEff_label_0_113 := __inlEff_label_0_106
		__inlEff_expected_1_114 := __inlEff_expected_1_107
		__inlEff_actual_2_115 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_112))
		__local_var_3_116 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_115), gopurs_runtime.Int(__inlEff_expected_1_114)))
		_unused4_4_117 := gopurs_runtime.Apply(__local_var_3_116, gopurs_runtime.Value{})
		_ = _unused4_4_117
		__ffi_effect_arg_119 := gopurs_runtime.ConcatString3(__inlEff_label_0_113, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_115))
		_unused39_8_105 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_119)
		_ = _unused39_8_105
		__inlEff_label_0_121 := "mixed signs"
		__inlEff_expected_1_122 := int64(-2)
		__inlEff_values_2_123 := []int64{int64(-5), int64(-4), int64(-1), int64(0), int64(2), int64(7)}
		inputRef_4_124 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_123))
		refRd_st_126 := gopurs_runtime.AsEffectRef(inputRef_4_124)
		refRd_st_126.Mu.Lock()
		refRd_val_126 := refRd_st_126.Val
		refRd_st_126.Mu.Unlock()
		input_5_125 := refRd_val_126
		nativeArray_arg_127 := input_5_125
		__inlEff_label_0_128 := __inlEff_label_0_121
		__inlEff_expected_1_129 := __inlEff_expected_1_122
		__inlEff_actual_2_130 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_127))
		__local_var_3_131 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_130), gopurs_runtime.Int(__inlEff_expected_1_129)))
		_unused4_4_132 := gopurs_runtime.Apply(__local_var_3_131, gopurs_runtime.Value{})
		_ = _unused4_4_132
		__ffi_effect_arg_134 := gopurs_runtime.ConcatString3(__inlEff_label_0_128, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_130))
		_unused44_9_120 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_134)
		_ = _unused44_9_120
		__inlEff_label_0_136 := "duplicates"
		__inlEff_expected_1_137 := int64(-4)
		__inlEff_values_2_138 := []int64{int64(2), int64(-4), int64(2), int64(-4)}
		inputRef_4_139 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_138))
		refRd_st_141 := gopurs_runtime.AsEffectRef(inputRef_4_139)
		refRd_st_141.Mu.Lock()
		refRd_val_141 := refRd_st_141.Val
		refRd_st_141.Mu.Unlock()
		input_5_140 := refRd_val_141
		nativeArray_arg_142 := input_5_140
		__inlEff_label_0_143 := __inlEff_label_0_136
		__inlEff_expected_1_144 := __inlEff_expected_1_137
		__inlEff_actual_2_145 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_142))
		__local_var_3_146 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_145), gopurs_runtime.Int(__inlEff_expected_1_144)))
		_unused4_4_147 := gopurs_runtime.Apply(__local_var_3_146, gopurs_runtime.Value{})
		_ = _unused4_4_147
		__ffi_effect_arg_149 := gopurs_runtime.ConcatString3(__inlEff_label_0_143, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_145))
		_unused49_10_135 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_149)
		_ = _unused49_10_135
		__inlEff_label_0_151 := "minimum int"
		__inlEff_expected_1_152 := int64(-2147483648)
		__inlEff_values_2_153 := []int64{int64(-2147483648)}
		inputRef_4_154 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_153))
		refRd_st_156 := gopurs_runtime.AsEffectRef(inputRef_4_154)
		refRd_st_156.Mu.Lock()
		refRd_val_156 := refRd_st_156.Val
		refRd_st_156.Mu.Unlock()
		input_5_155 := refRd_val_156
		nativeArray_arg_157 := input_5_155
		__inlEff_label_0_158 := __inlEff_label_0_151
		__inlEff_expected_1_159 := __inlEff_expected_1_152
		__inlEff_actual_2_160 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_157))
		__local_var_3_161 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_160), gopurs_runtime.Int(__inlEff_expected_1_159)))
		_unused4_4_162 := gopurs_runtime.Apply(__local_var_3_161, gopurs_runtime.Value{})
		_ = _unused4_4_162
		__ffi_effect_arg_164 := gopurs_runtime.ConcatString3(__inlEff_label_0_158, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_160))
		_unused54_11_150 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_164)
		_ = _unused54_11_150
		__inlEff_label_0_166 := "maximum int is odd"
		__inlEff_expected_1_167 := int64(0)
		__inlEff_values_2_168 := []int64{int64(2147483647)}
		inputRef_4_169 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_168))
		refRd_st_171 := gopurs_runtime.AsEffectRef(inputRef_4_169)
		refRd_st_171.Mu.Lock()
		refRd_val_171 := refRd_st_171.Val
		refRd_st_171.Mu.Unlock()
		input_5_170 := refRd_val_171
		nativeArray_arg_172 := input_5_170
		__inlEff_label_0_173 := __inlEff_label_0_166
		__inlEff_expected_1_174 := __inlEff_expected_1_167
		__inlEff_actual_2_175 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_172))
		__local_var_3_176 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_175), gopurs_runtime.Int(__inlEff_expected_1_174)))
		_unused4_4_177 := gopurs_runtime.Apply(__local_var_3_176, gopurs_runtime.Value{})
		_ = _unused4_4_177
		__ffi_effect_arg_179 := gopurs_runtime.ConcatString3(__inlEff_label_0_173, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_175))
		_unused59_12_165 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_179)
		_ = _unused59_12_165
		__inlEff_label_0_181 := "maximum even int"
		__inlEff_expected_1_182 := int64(2147483646)
		__inlEff_values_2_183 := []int64{int64(2147483646)}
		inputRef_4_184 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_183))
		refRd_st_186 := gopurs_runtime.AsEffectRef(inputRef_4_184)
		refRd_st_186.Mu.Lock()
		refRd_val_186 := refRd_st_186.Val
		refRd_st_186.Mu.Unlock()
		input_5_185 := refRd_val_186
		nativeArray_arg_187 := input_5_185
		__inlEff_label_0_188 := __inlEff_label_0_181
		__inlEff_expected_1_189 := __inlEff_expected_1_182
		__inlEff_actual_2_190 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_187))
		__local_var_3_191 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_190), gopurs_runtime.Int(__inlEff_expected_1_189)))
		_unused4_4_192 := gopurs_runtime.Apply(__local_var_3_191, gopurs_runtime.Value{})
		_ = _unused4_4_192
		__ffi_effect_arg_194 := gopurs_runtime.ConcatString3(__inlEff_label_0_188, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_190))
		_unused64_13_180 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_194)
		_ = _unused64_13_180
		__inlEff_label_0_196 := "bounds with cancellation"
		__inlEff_expected_1_197 := int64(0)
		__inlEff_values_2_198 := []int64{int64(2147483646), int64(-2147483648), int64(2)}
		inputRef_4_199 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(__inlEff_values_2_198))
		refRd_st_201 := gopurs_runtime.AsEffectRef(inputRef_4_199)
		refRd_st_201.Mu.Lock()
		refRd_val_201 := refRd_st_201.Val
		refRd_st_201.Mu.Unlock()
		input_5_200 := refRd_val_201
		nativeArray_arg_202 := input_5_200
		__inlEff_label_0_203 := __inlEff_label_0_196
		__inlEff_expected_1_204 := __inlEff_expected_1_197
		__inlEff_actual_2_205 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_202))
		__local_var_3_206 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_205), gopurs_runtime.Int(__inlEff_expected_1_204)))
		_unused4_4_207 := gopurs_runtime.Apply(__local_var_3_206, gopurs_runtime.Value{})
		_ = _unused4_4_207
		__ffi_effect_arg_209 := gopurs_runtime.ConcatString3(__inlEff_label_0_203, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_205))
		_unused69_14_195 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_209)
		_ = _unused69_14_195
		__inlEff_label_0_211 := "ascending range"
		__inlEff_expected_1_212 := int64(12)
		__inlEff_start_2_213 := int64(1)
		__inlEff_end_3_214 := int64(6)
		inputRef_5_215 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("end", "start", gopurs_runtime.Int(__inlEff_end_3_214), gopurs_runtime.Int(__inlEff_start_2_213)))
		refRd_st_217 := gopurs_runtime.AsEffectRef(inputRef_5_215)
		refRd_st_217.Mu.Lock()
		refRd_val_217 := refRd_st_217.Val
		refRd_st_217.Mu.Unlock()
		input_6_216 := refRd_val_217
		__inlEff_label_0_218 := __inlEff_label_0_211
		__inlEff_expected_1_219 := __inlEff_expected_1_212
		__inlEff_actual_2_220 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_216, "start").IntVal, gopurs_runtime.RecordGet(input_6_216, "end").IntVal)
		__local_var_3_221 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_220), gopurs_runtime.Int(__inlEff_expected_1_219)))
		_unused4_4_222 := gopurs_runtime.Apply(__local_var_3_221, gopurs_runtime.Value{})
		_ = _unused4_4_222
		__ffi_effect_arg_224 := gopurs_runtime.ConcatString3(__inlEff_label_0_218, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_220))
		_unused73_15_210 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_224)
		_ = _unused73_15_210
		__inlEff_label_0_226 := "descending range"
		__inlEff_expected_1_227 := int64(12)
		__inlEff_start_2_228 := int64(6)
		__inlEff_end_3_229 := int64(1)
		inputRef_5_230 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("end", "start", gopurs_runtime.Int(__inlEff_end_3_229), gopurs_runtime.Int(__inlEff_start_2_228)))
		refRd_st_232 := gopurs_runtime.AsEffectRef(inputRef_5_230)
		refRd_st_232.Mu.Lock()
		refRd_val_232 := refRd_st_232.Val
		refRd_st_232.Mu.Unlock()
		input_6_231 := refRd_val_232
		__inlEff_label_0_233 := __inlEff_label_0_226
		__inlEff_expected_1_234 := __inlEff_expected_1_227
		__inlEff_actual_2_235 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_231, "start").IntVal, gopurs_runtime.RecordGet(input_6_231, "end").IntVal)
		__local_var_3_236 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_235), gopurs_runtime.Int(__inlEff_expected_1_234)))
		_unused4_4_237 := gopurs_runtime.Apply(__local_var_3_236, gopurs_runtime.Value{})
		_ = _unused4_4_237
		__ffi_effect_arg_239 := gopurs_runtime.ConcatString3(__inlEff_label_0_233, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_235))
		_unused77_16_225 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_239)
		_ = _unused77_16_225
		__inlEff_label_0_241 := "negative ascending range"
		__inlEff_expected_1_242 := int64(-6)
		__inlEff_start_2_243 := int64(-5)
		__inlEff_end_3_244 := int64(-1)
		inputRef_5_245 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("end", "start", gopurs_runtime.Int(__inlEff_end_3_244), gopurs_runtime.Int(__inlEff_start_2_243)))
		refRd_st_247 := gopurs_runtime.AsEffectRef(inputRef_5_245)
		refRd_st_247.Mu.Lock()
		refRd_val_247 := refRd_st_247.Val
		refRd_st_247.Mu.Unlock()
		input_6_246 := refRd_val_247
		__inlEff_label_0_248 := __inlEff_label_0_241
		__inlEff_expected_1_249 := __inlEff_expected_1_242
		__inlEff_actual_2_250 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_246, "start").IntVal, gopurs_runtime.RecordGet(input_6_246, "end").IntVal)
		__local_var_3_251 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_250), gopurs_runtime.Int(__inlEff_expected_1_249)))
		_unused4_4_252 := gopurs_runtime.Apply(__local_var_3_251, gopurs_runtime.Value{})
		_ = _unused4_4_252
		__ffi_effect_arg_254 := gopurs_runtime.ConcatString3(__inlEff_label_0_248, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_250))
		_unused81_17_240 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_254)
		_ = _unused81_17_240
		__inlEff_label_0_256 := "negative descending range"
		__inlEff_expected_1_257 := int64(-6)
		__inlEff_start_2_258 := int64(-1)
		__inlEff_end_3_259 := int64(-5)
		inputRef_5_260 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("end", "start", gopurs_runtime.Int(__inlEff_end_3_259), gopurs_runtime.Int(__inlEff_start_2_258)))
		refRd_st_262 := gopurs_runtime.AsEffectRef(inputRef_5_260)
		refRd_st_262.Mu.Lock()
		refRd_val_262 := refRd_st_262.Val
		refRd_st_262.Mu.Unlock()
		input_6_261 := refRd_val_262
		__inlEff_label_0_263 := __inlEff_label_0_256
		__inlEff_expected_1_264 := __inlEff_expected_1_257
		__inlEff_actual_2_265 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_261, "start").IntVal, gopurs_runtime.RecordGet(input_6_261, "end").IntVal)
		__local_var_3_266 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_265), gopurs_runtime.Int(__inlEff_expected_1_264)))
		_unused4_4_267 := gopurs_runtime.Apply(__local_var_3_266, gopurs_runtime.Value{})
		_ = _unused4_4_267
		__ffi_effect_arg_269 := gopurs_runtime.ConcatString3(__inlEff_label_0_263, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_265))
		_unused85_18_255 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_269)
		_ = _unused85_18_255
		__inlEff_label_0_271 := "range crossing zero"
		__inlEff_expected_1_272 := int64(0)
		__inlEff_start_2_273 := int64(-3)
		__inlEff_end_3_274 := int64(3)
		inputRef_5_275 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("end", "start", gopurs_runtime.Int(__inlEff_end_3_274), gopurs_runtime.Int(__inlEff_start_2_273)))
		refRd_st_277 := gopurs_runtime.AsEffectRef(inputRef_5_275)
		refRd_st_277.Mu.Lock()
		refRd_val_277 := refRd_st_277.Val
		refRd_st_277.Mu.Unlock()
		input_6_276 := refRd_val_277
		__inlEff_label_0_278 := __inlEff_label_0_271
		__inlEff_expected_1_279 := __inlEff_expected_1_272
		__inlEff_actual_2_280 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_276, "start").IntVal, gopurs_runtime.RecordGet(input_6_276, "end").IntVal)
		__local_var_3_281 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_280), gopurs_runtime.Int(__inlEff_expected_1_279)))
		_unused4_4_282 := gopurs_runtime.Apply(__local_var_3_281, gopurs_runtime.Value{})
		_ = _unused4_4_282
		__ffi_effect_arg_284 := gopurs_runtime.ConcatString3(__inlEff_label_0_278, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_280))
		_unused89_19_270 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_284)
		_ = _unused89_19_270
		__inlEff_label_0_286 := "minimum boundary range"
		__inlEff_expected_1_287 := int64(-2147483648)
		__inlEff_start_2_288 := int64(-2147483648)
		__inlEff_end_3_289 := int64(-2147483647)
		inputRef_5_290 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("end", "start", gopurs_runtime.Int(__inlEff_end_3_289), gopurs_runtime.Int(__inlEff_start_2_288)))
		refRd_st_292 := gopurs_runtime.AsEffectRef(inputRef_5_290)
		refRd_st_292.Mu.Lock()
		refRd_val_292 := refRd_st_292.Val
		refRd_st_292.Mu.Unlock()
		input_6_291 := refRd_val_292
		__inlEff_label_0_293 := __inlEff_label_0_286
		__inlEff_expected_1_294 := __inlEff_expected_1_287
		__inlEff_actual_2_295 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_291, "start").IntVal, gopurs_runtime.RecordGet(input_6_291, "end").IntVal)
		__local_var_3_296 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_295), gopurs_runtime.Int(__inlEff_expected_1_294)))
		_unused4_4_297 := gopurs_runtime.Apply(__local_var_3_296, gopurs_runtime.Value{})
		_ = _unused4_4_297
		__ffi_effect_arg_299 := gopurs_runtime.ConcatString3(__inlEff_label_0_293, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_295))
		_unused93_20_285 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_299)
		_ = _unused93_20_285
		__inlEff_label_0_301 := "minimum boundary reversed"
		__inlEff_expected_1_302 := int64(-2147483648)
		__inlEff_start_2_303 := int64(-2147483647)
		__inlEff_end_3_304 := int64(-2147483648)
		inputRef_5_305 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("end", "start", gopurs_runtime.Int(__inlEff_end_3_304), gopurs_runtime.Int(__inlEff_start_2_303)))
		refRd_st_307 := gopurs_runtime.AsEffectRef(inputRef_5_305)
		refRd_st_307.Mu.Lock()
		refRd_val_307 := refRd_st_307.Val
		refRd_st_307.Mu.Unlock()
		input_6_306 := refRd_val_307
		__inlEff_label_0_308 := __inlEff_label_0_301
		__inlEff_expected_1_309 := __inlEff_expected_1_302
		__inlEff_actual_2_310 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_306, "start").IntVal, gopurs_runtime.RecordGet(input_6_306, "end").IntVal)
		__local_var_3_311 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_310), gopurs_runtime.Int(__inlEff_expected_1_309)))
		_unused4_4_312 := gopurs_runtime.Apply(__local_var_3_311, gopurs_runtime.Value{})
		_ = _unused4_4_312
		__ffi_effect_arg_314 := gopurs_runtime.ConcatString3(__inlEff_label_0_308, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_310))
		_unused97_21_300 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_314)
		_ = _unused97_21_300
		__inlEff_label_0_316 := "maximum boundary range"
		__inlEff_expected_1_317 := int64(2147483646)
		__inlEff_start_2_318 := int64(2147483646)
		__inlEff_end_3_319 := int64(2147483647)
		inputRef_5_320 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("end", "start", gopurs_runtime.Int(__inlEff_end_3_319), gopurs_runtime.Int(__inlEff_start_2_318)))
		refRd_st_322 := gopurs_runtime.AsEffectRef(inputRef_5_320)
		refRd_st_322.Mu.Lock()
		refRd_val_322 := refRd_st_322.Val
		refRd_st_322.Mu.Unlock()
		input_6_321 := refRd_val_322
		__inlEff_label_0_323 := __inlEff_label_0_316
		__inlEff_expected_1_324 := __inlEff_expected_1_317
		__inlEff_actual_2_325 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_321, "start").IntVal, gopurs_runtime.RecordGet(input_6_321, "end").IntVal)
		__local_var_3_326 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_325), gopurs_runtime.Int(__inlEff_expected_1_324)))
		_unused4_4_327 := gopurs_runtime.Apply(__local_var_3_326, gopurs_runtime.Value{})
		_ = _unused4_4_327
		__ffi_effect_arg_329 := gopurs_runtime.ConcatString3(__inlEff_label_0_323, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_325))
		_unused101_22_315 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_329)
		_ = _unused101_22_315
		__inlEff_label_0_331 := "maximum boundary reversed"
		__inlEff_expected_1_332 := int64(2147483646)
		__inlEff_start_2_333 := int64(2147483647)
		__inlEff_end_3_334 := int64(2147483646)
		inputRef_5_335 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("end", "start", gopurs_runtime.Int(__inlEff_end_3_334), gopurs_runtime.Int(__inlEff_start_2_333)))
		refRd_st_337 := gopurs_runtime.AsEffectRef(inputRef_5_335)
		refRd_st_337.Mu.Lock()
		refRd_val_337 := refRd_st_337.Val
		refRd_st_337.Mu.Unlock()
		input_6_336 := refRd_val_337
		__inlEff_label_0_338 := __inlEff_label_0_331
		__inlEff_expected_1_339 := __inlEff_expected_1_332
		__inlEff_actual_2_340 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_336, "start").IntVal, gopurs_runtime.RecordGet(input_6_336, "end").IntVal)
		__local_var_3_341 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_340), gopurs_runtime.Int(__inlEff_expected_1_339)))
		_unused4_4_342 := gopurs_runtime.Apply(__local_var_3_341, gopurs_runtime.Value{})
		_ = _unused4_4_342
		__ffi_effect_arg_344 := gopurs_runtime.ConcatString3(__inlEff_label_0_338, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_340))
		_unused105_23_330 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_344)
		_ = _unused105_23_330
		__inlEff_label_0_346 := "benchmark n=0 descends"
		__inlEff_expected_1_347 := int64(0)
		__inlEff_n_2_348 := int64(0)
		inputRef_4_349 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_n_2_348))
		refRd_st_351 := gopurs_runtime.AsEffectRef(inputRef_4_349)
		refRd_st_351.Mu.Lock()
		refRd_val_351 := refRd_st_351.Val
		refRd_st_351.Mu.Unlock()
		input_5_350 := refRd_val_351
		__inlEff_label_0_352 := __inlEff_label_0_346
		__inlEff_expected_1_353 := __inlEff_expected_1_347
		__inlEff_actual_2_354 := Call_Main_sumEvens(input_5_350.IntVal)
		__local_var_3_355 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_354), gopurs_runtime.Int(__inlEff_expected_1_353)))
		_unused4_4_356 := gopurs_runtime.Apply(__local_var_3_355, gopurs_runtime.Value{})
		_ = _unused4_4_356
		__ffi_effect_arg_358 := gopurs_runtime.ConcatString3(__inlEff_label_0_352, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_354))
		_unused109_24_345 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_358)
		_ = _unused109_24_345
		__inlEff_label_0_360 := "benchmark n=1 filters to empty"
		__inlEff_expected_1_361 := int64(0)
		__inlEff_n_2_362 := int64(1)
		inputRef_4_363 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_n_2_362))
		refRd_st_365 := gopurs_runtime.AsEffectRef(inputRef_4_363)
		refRd_st_365.Mu.Lock()
		refRd_val_365 := refRd_st_365.Val
		refRd_st_365.Mu.Unlock()
		input_5_364 := refRd_val_365
		__inlEff_label_0_366 := __inlEff_label_0_360
		__inlEff_expected_1_367 := __inlEff_expected_1_361
		__inlEff_actual_2_368 := Call_Main_sumEvens(input_5_364.IntVal)
		__local_var_3_369 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_368), gopurs_runtime.Int(__inlEff_expected_1_367)))
		_unused4_4_370 := gopurs_runtime.Apply(__local_var_3_369, gopurs_runtime.Value{})
		_ = _unused4_4_370
		__ffi_effect_arg_372 := gopurs_runtime.ConcatString3(__inlEff_label_0_366, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_368))
		_unused113_25_359 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_372)
		_ = _unused113_25_359
		__inlEff_label_0_374 := "benchmark n=2"
		__inlEff_expected_1_375 := int64(2)
		__inlEff_n_2_376 := int64(2)
		inputRef_4_377 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_n_2_376))
		refRd_st_379 := gopurs_runtime.AsEffectRef(inputRef_4_377)
		refRd_st_379.Mu.Lock()
		refRd_val_379 := refRd_st_379.Val
		refRd_st_379.Mu.Unlock()
		input_5_378 := refRd_val_379
		__inlEff_label_0_380 := __inlEff_label_0_374
		__inlEff_expected_1_381 := __inlEff_expected_1_375
		__inlEff_actual_2_382 := Call_Main_sumEvens(input_5_378.IntVal)
		__local_var_3_383 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_382), gopurs_runtime.Int(__inlEff_expected_1_381)))
		_unused4_4_384 := gopurs_runtime.Apply(__local_var_3_383, gopurs_runtime.Value{})
		_ = _unused4_4_384
		__ffi_effect_arg_386 := gopurs_runtime.ConcatString3(__inlEff_label_0_380, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_382))
		_unused117_26_373 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_386)
		_ = _unused117_26_373
		__inlEff_label_0_388 := "benchmark negative n"
		__inlEff_expected_1_389 := int64(-6)
		__inlEff_n_2_390 := int64(-4)
		inputRef_4_391 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_n_2_390))
		refRd_st_393 := gopurs_runtime.AsEffectRef(inputRef_4_391)
		refRd_st_393.Mu.Lock()
		refRd_val_393 := refRd_st_393.Val
		refRd_st_393.Mu.Unlock()
		input_5_392 := refRd_val_393
		__inlEff_label_0_394 := __inlEff_label_0_388
		__inlEff_expected_1_395 := __inlEff_expected_1_389
		__inlEff_actual_2_396 := Call_Main_sumEvens(input_5_392.IntVal)
		__local_var_3_397 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_396), gopurs_runtime.Int(__inlEff_expected_1_395)))
		_unused4_4_398 := gopurs_runtime.Apply(__local_var_3_397, gopurs_runtime.Value{})
		_ = _unused4_4_398
		__ffi_effect_arg_400 := gopurs_runtime.ConcatString3(__inlEff_label_0_394, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_396))
		_unused121_27_387 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_400)
		_ = _unused121_27_387
		__inlEff_label_0_402 := "benchmark n=900"
		__inlEff_expected_1_403 := int64(202950)
		__inlEff_n_2_404 := int64(900)
		inputRef_4_405 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(__inlEff_n_2_404))
		refRd_st_407 := gopurs_runtime.AsEffectRef(inputRef_4_405)
		refRd_st_407.Mu.Lock()
		refRd_val_407 := refRd_st_407.Val
		refRd_st_407.Mu.Unlock()
		input_5_406 := refRd_val_407
		__inlEff_label_0_408 := __inlEff_label_0_402
		__inlEff_expected_1_409 := __inlEff_expected_1_403
		__inlEff_actual_2_410 := Call_Main_sumEvens(input_5_406.IntVal)
		__local_var_3_411 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_410), gopurs_runtime.Int(__inlEff_expected_1_409)))
		_unused4_4_412 := gopurs_runtime.Apply(__local_var_3_411, gopurs_runtime.Value{})
		_ = _unused4_4_412
		__ffi_effect_arg_414 := gopurs_runtime.ConcatString3(__inlEff_label_0_408, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_410))
		_unused125_28_401 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_414)
		_ = _unused125_28_401
		__ffi_effect_arg_416 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_416)
	})
}

func Call_Main_sumEvens(n_0 int64) int64 {
	scalarFold_arg_0 := Get_Data_Semiring_intAdd()
	_ = scalarFold_arg_0
	scalarFold_arg_1 := int64(0)
	_ = scalarFold_arg_1
	arrayIntrinsic_arg_2 := func(x_1 int64) bool {
		return ((x_1) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_2
	arrayIntrinsic_arg_3 := Call_Data_Array_go__range(int64(1), n_0)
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

func Call_Main_sumRangeEvens(start_0 int64, end_1 int64) int64 {
	scalarFold_arg_0 := Get_Data_Semiring_intAdd()
	_ = scalarFold_arg_0
	scalarFold_arg_1 := int64(0)
	_ = scalarFold_arg_1
	arrayIntrinsic_arg_2 := func(x_2 int64) bool {
		return ((x_2) & (1)) == (0)
	}
	_ = arrayIntrinsic_arg_2
	arrayIntrinsic_arg_3 := Call_Data_Array_go__range(start_0, end_1)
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

func Exec_Main_check(label_0 string, expected_1 int64, actual_2 int64) gopurs_runtime.Value {
	__local_var_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(actual_2), gopurs_runtime.Int(expected_1)))
	_unused4_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
	_ = _unused4_4_1
	__ffi_effect_arg_3 := gopurs_runtime.ConcatString3(label_0, ": ", Data_Show_ShowIntImpl(actual_2))
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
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
	__inlEff_expected_1_5 := expected_1
	__inlEff_actual_2_6 := Call_Main_sumArrayEvens(gopurs_runtime.BorrowIntArray(nativeArray_arg_3))
	__local_var_3_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_6), gopurs_runtime.Int(__inlEff_expected_1_5)))
	_unused4_4_8 := gopurs_runtime.Apply(__local_var_3_7, gopurs_runtime.Value{})
	_ = _unused4_4_8
	__ffi_effect_arg_10 := gopurs_runtime.ConcatString3(__inlEff_label_0_4, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_6))
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_10)
}

func Call_Main_checkArray(label_0 string, expected_1 int64, values_2 []int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkArray(label_0, expected_1, values_2)
	})
}

func Exec_Main_checkRange(label_0 string, expected_1 int64, start_2 int64, end_3 int64) gopurs_runtime.Value {
	inputRef_5_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("end", "start", gopurs_runtime.Int(end_3), gopurs_runtime.Int(start_2)))
	refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_5_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	input_6_1 := refRd_val_2
	__inlEff_label_0_3 := label_0
	__inlEff_expected_1_4 := expected_1
	__inlEff_actual_2_5 := Call_Main_sumRangeEvens(gopurs_runtime.RecordGet(input_6_1, "start").IntVal, gopurs_runtime.RecordGet(input_6_1, "end").IntVal)
	__local_var_3_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_5), gopurs_runtime.Int(__inlEff_expected_1_4)))
	_unused4_4_7 := gopurs_runtime.Apply(__local_var_3_6, gopurs_runtime.Value{})
	_ = _unused4_4_7
	__ffi_effect_arg_9 := gopurs_runtime.ConcatString3(__inlEff_label_0_3, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_5))
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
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
	__inlEff_expected_1_4 := expected_1
	__inlEff_actual_2_5 := Call_Main_sumEvens(input_5_1.IntVal)
	__local_var_3_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__inlEff_actual_2_5), gopurs_runtime.Int(__inlEff_expected_1_4)))
	_unused4_4_7 := gopurs_runtime.Apply(__local_var_3_6, gopurs_runtime.Value{})
	_ = _unused4_4_7
	__ffi_effect_arg_9 := gopurs_runtime.ConcatString3(__inlEff_label_0_3, ": ", Data_Show_ShowIntImpl(__inlEff_actual_2_5))
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
}

func Call_Main_checkBenchmark(label_0 string, expected_1 int64, n_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkBenchmark(label_0, expected_1, n_2)
	})
}
