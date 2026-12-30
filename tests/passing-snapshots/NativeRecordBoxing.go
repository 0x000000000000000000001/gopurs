package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_3554445535 = struct {
	P_count int64
	P_label string
}

func Get_Main_makeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, label_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_3554445535(Call_Main_makeEntry(count_0_box.IntVal, label_1_box.StrVal()))
	})
}

//go:noinline
func Get_Main_consumeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(consume_0_box gopurs_runtime.Value, entry_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_consumeEntry(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(consume_0_box), UnboxRec_Main_3554445535(entry_1_box)))
	})
}

func Get_Main_describeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(entry_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_describeEntry(UnboxRec_Main_3554445535(entry_0_box)))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.StrVal(), actual_2_box.StrVal())
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		consumerRef_1_0 := gopurs_runtime.NewEffectRef(Get_Main_describeEntry())
		refRd_st_2 := gopurs_runtime.AsEffectRef(consumerRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		consume_2_1 := refRd_val_2
		originalRef_3_3 := gopurs_runtime.NewEffectRef(BoxRec_Main_3554445535(Call_Main_makeEntry(int64(5), "alpha")))
		refRd_st_5 := gopurs_runtime.AsEffectRef(originalRef_3_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		original_4_4 := refRd_val_5
		__inlEff_label_0_7 := "original"
		_ = __inlEff_label_0_7
		__inlEff_expected_1_8 := "5:alpha"
		__inlEff_actual_2_9 := Call_Main_consumeEntry(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(consume_2_1), UnboxRec_Main_3554445535(original_4_4))
		message_3_10 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_8), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_9))
		result_4_11 := (__inlEff_actual_2_9) == (__inlEff_expected_1_8)
		_ = result_4_11
		__local_var_5_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_10))
		_ = __local_var_5_12
		var __t14 gopurs_runtime.Value
		if (result_4_11) != (true) {
			__t14 = __local_var_5_12
		} else {
			__t14 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_13 := __t14
		_unused21_7_16 := gopurs_runtime.Apply(__local_var_6_13, gopurs_runtime.Value{})
		_ = _unused21_7_16
		__ffi_effect_arg_18 := message_3_10
		__ffi_effect_arg_19 := result_4_11
		_unused4_7_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_18, __ffi_effect_arg_19)
		_ = _unused4_7_15
		__ffi_effect_arg_21 := gopurs_runtime.ConcatString3(__inlEff_label_0_7, ": ", __inlEff_actual_2_9)
		_unused19_5_6 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_21)
		_ = _unused19_5_6
		changedCount_6_22 := gopurs_runtime.RecordUpdate1(original_4_4, "count", gopurs_runtime.Int(int64(-7)))
		countRef_7_23 := gopurs_runtime.NewEffectRef(changedCount_6_22)
		_ = countRef_7_23
		__inlEff_label_0_25 := "count updated"
		_ = __inlEff_label_0_25
		__inlEff_expected_1_26 := "-7:alpha"
		__inlEff_actual_2_27 := Call_Main_consumeEntry(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(consume_2_1), UnboxRec_Main_3554445535(changedCount_6_22))
		message_3_28 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_26), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_27))
		result_4_29 := (__inlEff_actual_2_27) == (__inlEff_expected_1_26)
		_ = result_4_29
		__local_var_5_30 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_28))
		_ = __local_var_5_30
		var __t32 gopurs_runtime.Value
		if (result_4_29) != (true) {
			__t32 = __local_var_5_30
		} else {
			__t32 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_31 := __t32
		_unused21_7_34 := gopurs_runtime.Apply(__local_var_6_31, gopurs_runtime.Value{})
		_ = _unused21_7_34
		__ffi_effect_arg_36 := message_3_28
		__ffi_effect_arg_37 := result_4_29
		_unused4_7_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_36, __ffi_effect_arg_37)
		_ = _unused4_7_33
		__ffi_effect_arg_39 := gopurs_runtime.ConcatString3(__inlEff_label_0_25, ": ", __inlEff_actual_2_27)
		_unused30_8_24 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_39)
		_ = _unused30_8_24
		__inlEff_label_0_41 := "original after count update"
		_ = __inlEff_label_0_41
		__inlEff_expected_1_42 := "5:alpha"
		__inlEff_actual_2_43 := Call_Main_consumeEntry(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(consume_2_1), UnboxRec_Main_3554445535(original_4_4))
		message_3_44 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_42), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_43))
		result_4_45 := (__inlEff_actual_2_43) == (__inlEff_expected_1_42)
		_ = result_4_45
		__local_var_5_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_44))
		_ = __local_var_5_46
		var __t48 gopurs_runtime.Value
		if (result_4_45) != (true) {
			__t48 = __local_var_5_46
		} else {
			__t48 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_47 := __t48
		_unused21_7_50 := gopurs_runtime.Apply(__local_var_6_47, gopurs_runtime.Value{})
		_ = _unused21_7_50
		__ffi_effect_arg_52 := message_3_44
		__ffi_effect_arg_53 := result_4_45
		_unused4_7_49 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_52, __ffi_effect_arg_53)
		_ = _unused4_7_49
		__ffi_effect_arg_55 := gopurs_runtime.ConcatString3(__inlEff_label_0_41, ": ", __inlEff_actual_2_43)
		_unused34_9_40 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_55)
		_ = _unused34_9_40
		changedLabel_10_56 := gopurs_runtime.RecordUpdate1(changedCount_6_22, "label", gopurs_runtime.StrWithCodeUnits("beta", 4))
		labelRef_11_57 := gopurs_runtime.NewEffectRef(changedLabel_10_56)
		_ = labelRef_11_57
		__inlEff_label_0_59 := "label updated"
		_ = __inlEff_label_0_59
		__inlEff_expected_1_60 := "-7:beta"
		__inlEff_actual_2_61 := Call_Main_consumeEntry(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(consume_2_1), UnboxRec_Main_3554445535(changedLabel_10_56))
		message_3_62 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_60), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_61))
		result_4_63 := (__inlEff_actual_2_61) == (__inlEff_expected_1_60)
		_ = result_4_63
		__local_var_5_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_62))
		_ = __local_var_5_64
		var __t66 gopurs_runtime.Value
		if (result_4_63) != (true) {
			__t66 = __local_var_5_64
		} else {
			__t66 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_65 := __t66
		_unused21_7_68 := gopurs_runtime.Apply(__local_var_6_65, gopurs_runtime.Value{})
		_ = _unused21_7_68
		__ffi_effect_arg_70 := message_3_62
		__ffi_effect_arg_71 := result_4_63
		_unused4_7_67 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_70, __ffi_effect_arg_71)
		_ = _unused4_7_67
		__ffi_effect_arg_73 := gopurs_runtime.ConcatString3(__inlEff_label_0_59, ": ", __inlEff_actual_2_61)
		_unused45_12_58 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_73)
		_ = _unused45_12_58
		__inlEff_label_0_75 := "count version after label update"
		_ = __inlEff_label_0_75
		__inlEff_expected_1_76 := "-7:alpha"
		__inlEff_actual_2_77 := Call_Main_consumeEntry(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(consume_2_1), UnboxRec_Main_3554445535(changedCount_6_22))
		message_3_78 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_76), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_77))
		result_4_79 := (__inlEff_actual_2_77) == (__inlEff_expected_1_76)
		_ = result_4_79
		__local_var_5_80 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_78))
		_ = __local_var_5_80
		var __t82 gopurs_runtime.Value
		if (result_4_79) != (true) {
			__t82 = __local_var_5_80
		} else {
			__t82 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_81 := __t82
		_unused21_7_84 := gopurs_runtime.Apply(__local_var_6_81, gopurs_runtime.Value{})
		_ = _unused21_7_84
		__ffi_effect_arg_86 := message_3_78
		__ffi_effect_arg_87 := result_4_79
		_unused4_7_83 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_86, __ffi_effect_arg_87)
		_ = _unused4_7_83
		__ffi_effect_arg_89 := gopurs_runtime.ConcatString3(__inlEff_label_0_75, ": ", __inlEff_actual_2_77)
		_unused49_13_74 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_89)
		_ = _unused49_13_74
		__inlEff_label_0_91 := "both fields updated"
		_ = __inlEff_label_0_91
		__inlEff_expected_1_92 := "0:"
		__inlEff_actual_2_93 := Call_Main_consumeEntry(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(consume_2_1), UnboxRec_Main_3554445535(gopurs_runtime.RecordUpdate2(changedLabel_10_56, "count", gopurs_runtime.Int(int64(0)), "label", gopurs_runtime.StrWithCodeUnits("", 0))))
		message_3_94 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_92), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_93))
		result_4_95 := (__inlEff_actual_2_93) == (__inlEff_expected_1_92)
		_ = result_4_95
		__local_var_5_96 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_94))
		_ = __local_var_5_96
		var __t98 gopurs_runtime.Value
		if (result_4_95) != (true) {
			__t98 = __local_var_5_96
		} else {
			__t98 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_97 := __t98
		_unused21_7_100 := gopurs_runtime.Apply(__local_var_6_97, gopurs_runtime.Value{})
		_ = _unused21_7_100
		__ffi_effect_arg_102 := message_3_94
		__ffi_effect_arg_103 := result_4_95
		_unused4_7_99 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_102, __ffi_effect_arg_103)
		_ = _unused4_7_99
		__ffi_effect_arg_105 := gopurs_runtime.ConcatString3(__inlEff_label_0_91, ": ", __inlEff_actual_2_93)
		_unused57_14_90 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_105)
		_ = _unused57_14_90
		__inlEff_label_0_107 := "label version after both updates"
		_ = __inlEff_label_0_107
		__inlEff_expected_1_108 := "-7:beta"
		__inlEff_actual_2_109 := Call_Main_consumeEntry(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(consume_2_1), UnboxRec_Main_3554445535(changedLabel_10_56))
		message_3_110 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_108), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_109))
		result_4_111 := (__inlEff_actual_2_109) == (__inlEff_expected_1_108)
		_ = result_4_111
		__local_var_5_112 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_110))
		_ = __local_var_5_112
		var __t114 gopurs_runtime.Value
		if (result_4_111) != (true) {
			__t114 = __local_var_5_112
		} else {
			__t114 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_113 := __t114
		_unused21_7_116 := gopurs_runtime.Apply(__local_var_6_113, gopurs_runtime.Value{})
		_ = _unused21_7_116
		__ffi_effect_arg_118 := message_3_110
		__ffi_effect_arg_119 := result_4_111
		_unused4_7_115 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_118, __ffi_effect_arg_119)
		_ = _unused4_7_115
		__ffi_effect_arg_121 := gopurs_runtime.ConcatString3(__inlEff_label_0_107, ": ", __inlEff_actual_2_109)
		_unused61_15_106 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_121)
		_ = _unused61_15_106
		refRd_st_123 := gopurs_runtime.AsEffectRef(originalRef_3_3)
		refRd_st_123.Mu.Lock()
		refRd_val_123 := refRd_st_123.Val
		refRd_st_123.Mu.Unlock()
		savedOriginal_16_122 := refRd_val_123
		refRd_st_125 := gopurs_runtime.AsEffectRef(countRef_7_23)
		refRd_st_125.Mu.Lock()
		refRd_val_125 := refRd_st_125.Val
		refRd_st_125.Mu.Unlock()
		savedCount_17_124 := refRd_val_125
		_ = savedCount_17_124
		refRd_st_127 := gopurs_runtime.AsEffectRef(labelRef_11_57)
		refRd_st_127.Mu.Lock()
		refRd_val_127 := refRd_st_127.Val
		refRd_st_127.Mu.Unlock()
		savedLabel_18_126 := refRd_val_127
		_ = savedLabel_18_126
		__inlEff_label_0_129 := "retained original"
		_ = __inlEff_label_0_129
		__inlEff_expected_1_130 := "5:alpha"
		__inlEff_actual_2_131 := Call_Main_consumeEntry(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(consume_2_1), UnboxRec_Main_3554445535(savedOriginal_16_122))
		message_3_132 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_130), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_131))
		result_4_133 := (__inlEff_actual_2_131) == (__inlEff_expected_1_130)
		_ = result_4_133
		__local_var_5_134 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_132))
		_ = __local_var_5_134
		var __t136 gopurs_runtime.Value
		if (result_4_133) != (true) {
			__t136 = __local_var_5_134
		} else {
			__t136 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_135 := __t136
		_unused21_7_138 := gopurs_runtime.Apply(__local_var_6_135, gopurs_runtime.Value{})
		_ = _unused21_7_138
		__ffi_effect_arg_140 := message_3_132
		__ffi_effect_arg_141 := result_4_133
		_unused4_7_137 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_140, __ffi_effect_arg_141)
		_ = _unused4_7_137
		__ffi_effect_arg_143 := gopurs_runtime.ConcatString3(__inlEff_label_0_129, ": ", __inlEff_actual_2_131)
		_unused77_19_128 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_143)
		_ = _unused77_19_128
		__inlEff_label_0_145 := "retained count version"
		_ = __inlEff_label_0_145
		__inlEff_expected_1_146 := "-7:alpha"
		__inlEff_actual_2_147 := Call_Main_consumeEntry(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(consume_2_1), UnboxRec_Main_3554445535(savedCount_17_124))
		message_3_148 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_146), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_147))
		result_4_149 := (__inlEff_actual_2_147) == (__inlEff_expected_1_146)
		_ = result_4_149
		__local_var_5_150 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_148))
		_ = __local_var_5_150
		var __t152 gopurs_runtime.Value
		if (result_4_149) != (true) {
			__t152 = __local_var_5_150
		} else {
			__t152 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_151 := __t152
		_unused21_7_154 := gopurs_runtime.Apply(__local_var_6_151, gopurs_runtime.Value{})
		_ = _unused21_7_154
		__ffi_effect_arg_156 := message_3_148
		__ffi_effect_arg_157 := result_4_149
		_unused4_7_153 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_156, __ffi_effect_arg_157)
		_ = _unused4_7_153
		__ffi_effect_arg_159 := gopurs_runtime.ConcatString3(__inlEff_label_0_145, ": ", __inlEff_actual_2_147)
		_unused81_20_144 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_159)
		_ = _unused81_20_144
		__inlEff_label_0_161 := "retained label version"
		_ = __inlEff_label_0_161
		__inlEff_expected_1_162 := "-7:beta"
		__inlEff_actual_2_163 := Call_Main_consumeEntry(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(consume_2_1), UnboxRec_Main_3554445535(savedLabel_18_126))
		message_3_164 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_1_162), "\x0aActual:   ", Data_Show_ShowStringImpl(__inlEff_actual_2_163))
		result_4_165 := (__inlEff_actual_2_163) == (__inlEff_expected_1_162)
		_ = result_4_165
		__local_var_5_166 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_164))
		_ = __local_var_5_166
		var __t168 gopurs_runtime.Value
		if (result_4_165) != (true) {
			__t168 = __local_var_5_166
		} else {
			__t168 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_167 := __t168
		_unused21_7_170 := gopurs_runtime.Apply(__local_var_6_167, gopurs_runtime.Value{})
		_ = _unused21_7_170
		__ffi_effect_arg_172 := message_3_164
		__ffi_effect_arg_173 := result_4_165
		_unused4_7_169 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_172, __ffi_effect_arg_173)
		_ = _unused4_7_169
		__ffi_effect_arg_175 := gopurs_runtime.ConcatString3(__inlEff_label_0_161, ": ", __inlEff_actual_2_163)
		_unused85_21_160 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_175)
		_ = _unused85_21_160
		__ffi_effect_arg_177 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_177)
	})
}

func Call_Main_makeEntry(count_0 int64, label_1 string) GRec_Main_3554445535 {
	return GRec_Main_3554445535{count_0, label_1}
}

func Call_Main_consumeEntry(consume_0 func(GRec_Main_3554445535) string, entry_1 GRec_Main_3554445535) string {
	return consume_0(entry_1)
}

func Write_Main_describeEntry(__wsb *gopurs_runtime.StringBuilder, entry_0 GRec_Main_3554445535) {
	__wsb.WriteInt(entry_0.P_count)
	__wsb.WriteByte(byte(58))
	__wsb.WriteString(entry_0.P_label)
	return
}

func Call_Main_describeEntry(entry_0 GRec_Main_3554445535) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_describeEntry(&__wsb, entry_0)
	return __wsb.Finish()
}

func Exec_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	message_3_0 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_1), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_2))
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
	__ffi_effect_arg_11 := gopurs_runtime.ConcatString3(label_0, ": ", actual_2)
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
}

func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_check(label_0, expected_1, actual_2)
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("count", "label")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func UnboxRec_Main_3554445535(orig gopurs_runtime.Value) GRec_Main_3554445535 {
	_ = orig
	clone := struct {
		P_count int64
		P_label string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "count" && recordProjection_keys.K1 == "label") {
			clone.P_count = recordProjection_value0.IntVal
			clone.P_label = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	return clone
}

func BoxRec_Main_3554445535(orig GRec_Main_3554445535) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("count", "label")
