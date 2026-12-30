package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(expected_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(expected_0_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__inlEff_expected_0_1 := ""
		reference_2_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_1))
		refRd_st_4 := gopurs_runtime.AsEffectRef(reference_2_2)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		actual_3_3 := refRd_val_4
		message_4_5 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_1), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_3.StrVal()))
		result_5_6 := (actual_3_3.StrVal()) == (__inlEff_expected_0_1)
		_ = result_5_6
		__local_var_6_7 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_5))
		_ = __local_var_6_7
		var __t9 gopurs_runtime.Value
		if (result_5_6) != (true) {
			__t9 = gopurs_runtime.Apply(__local_var_6_7, gopurs_runtime.Value{})
		} else {
			__t9 = Get_Data_Unit_unit()
		}
		_unused21_7_8 := __t9
		_ = _unused21_7_8
		__ffi_effect_arg_11 := message_4_5
		__ffi_effect_arg_12 := result_5_6
		_unused3_1_0 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_11, __ffi_effect_arg_12)
		_ = _unused3_1_0
		__inlEff_expected_0_14 := "quotes\" slash\\"
		reference_2_15 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_14))
		refRd_st_17 := gopurs_runtime.AsEffectRef(reference_2_15)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		actual_3_16 := refRd_val_17
		message_4_18 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_14), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_16.StrVal()))
		result_5_19 := (actual_3_16.StrVal()) == (__inlEff_expected_0_14)
		_ = result_5_19
		__local_var_6_20 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_18))
		_ = __local_var_6_20
		var __t22 gopurs_runtime.Value
		if (result_5_19) != (true) {
			__t22 = gopurs_runtime.Apply(__local_var_6_20, gopurs_runtime.Value{})
		} else {
			__t22 = Get_Data_Unit_unit()
		}
		_unused21_7_21 := __t22
		_ = _unused21_7_21
		__ffi_effect_arg_24 := message_4_18
		__ffi_effect_arg_25 := result_5_19
		_unused7_2_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_24, __ffi_effect_arg_25)
		_ = _unused7_2_13
		__inlEff_expected_0_27 := "\x00\x08\x09\x0a\x0d\x1f\x7f"
		reference_2_28 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_27))
		refRd_st_30 := gopurs_runtime.AsEffectRef(reference_2_28)
		refRd_st_30.Mu.Lock()
		refRd_val_30 := refRd_st_30.Val
		refRd_st_30.Mu.Unlock()
		actual_3_29 := refRd_val_30
		message_4_31 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_27), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_29.StrVal()))
		result_5_32 := (actual_3_29.StrVal()) == (__inlEff_expected_0_27)
		_ = result_5_32
		__local_var_6_33 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_31))
		_ = __local_var_6_33
		var __t35 gopurs_runtime.Value
		if (result_5_32) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_6_33, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_unused21_7_34 := __t35
		_ = _unused21_7_34
		__ffi_effect_arg_37 := message_4_31
		__ffi_effect_arg_38 := result_5_32
		_unused11_3_26 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		_ = _unused11_3_26
		__inlEff_expected_0_40 := "é漢€💻𝄞  "
		reference_2_41 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_40))
		refRd_st_43 := gopurs_runtime.AsEffectRef(reference_2_41)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		actual_3_42 := refRd_val_43
		message_4_44 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_40), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_42.StrVal()))
		result_5_45 := (actual_3_42.StrVal()) == (__inlEff_expected_0_40)
		_ = result_5_45
		__local_var_6_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_44))
		_ = __local_var_6_46
		var __t48 gopurs_runtime.Value
		if (result_5_45) != (true) {
			__t48 = gopurs_runtime.Apply(__local_var_6_46, gopurs_runtime.Value{})
		} else {
			__t48 = Get_Data_Unit_unit()
		}
		_unused21_7_47 := __t48
		_ = _unused21_7_47
		__ffi_effect_arg_50 := message_4_44
		__ffi_effect_arg_51 := result_5_45
		_unused15_4_39 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_50, __ffi_effect_arg_51)
		_ = _unused15_4_39
		__inlEff_expected_0_53 := "𝌆"
		reference_2_54 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_53))
		refRd_st_56 := gopurs_runtime.AsEffectRef(reference_2_54)
		refRd_st_56.Mu.Lock()
		refRd_val_56 := refRd_st_56.Val
		refRd_st_56.Mu.Unlock()
		actual_3_55 := refRd_val_56
		message_4_57 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_53), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_55.StrVal()))
		result_5_58 := (actual_3_55.StrVal()) == (__inlEff_expected_0_53)
		_ = result_5_58
		__local_var_6_59 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_57))
		_ = __local_var_6_59
		var __t61 gopurs_runtime.Value
		if (result_5_58) != (true) {
			__t61 = gopurs_runtime.Apply(__local_var_6_59, gopurs_runtime.Value{})
		} else {
			__t61 = Get_Data_Unit_unit()
		}
		_unused21_7_60 := __t61
		_ = _unused21_7_60
		__ffi_effect_arg_63 := message_4_57
		__ffi_effect_arg_64 := result_5_58
		_unused19_5_52 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_63, __ffi_effect_arg_64)
		_ = _unused19_5_52
		__inlEff_expected_0_66 := "\xed\xa0\x80"
		reference_2_67 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_66))
		refRd_st_69 := gopurs_runtime.AsEffectRef(reference_2_67)
		refRd_st_69.Mu.Lock()
		refRd_val_69 := refRd_st_69.Val
		refRd_st_69.Mu.Unlock()
		actual_3_68 := refRd_val_69
		message_4_70 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_66), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_68.StrVal()))
		result_5_71 := (actual_3_68.StrVal()) == (__inlEff_expected_0_66)
		_ = result_5_71
		__local_var_6_72 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_70))
		_ = __local_var_6_72
		var __t74 gopurs_runtime.Value
		if (result_5_71) != (true) {
			__t74 = gopurs_runtime.Apply(__local_var_6_72, gopurs_runtime.Value{})
		} else {
			__t74 = Get_Data_Unit_unit()
		}
		_unused21_7_73 := __t74
		_ = _unused21_7_73
		__ffi_effect_arg_76 := message_4_70
		__ffi_effect_arg_77 := result_5_71
		_unused23_6_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_76, __ffi_effect_arg_77)
		_ = _unused23_6_65
		__inlEff_expected_0_79 := "\xed\xbf\xbf"
		reference_2_80 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_79))
		refRd_st_82 := gopurs_runtime.AsEffectRef(reference_2_80)
		refRd_st_82.Mu.Lock()
		refRd_val_82 := refRd_st_82.Val
		refRd_st_82.Mu.Unlock()
		actual_3_81 := refRd_val_82
		message_4_83 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_79), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_81.StrVal()))
		result_5_84 := (actual_3_81.StrVal()) == (__inlEff_expected_0_79)
		_ = result_5_84
		__local_var_6_85 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_83))
		_ = __local_var_6_85
		var __t87 gopurs_runtime.Value
		if (result_5_84) != (true) {
			__t87 = gopurs_runtime.Apply(__local_var_6_85, gopurs_runtime.Value{})
		} else {
			__t87 = Get_Data_Unit_unit()
		}
		_unused21_7_86 := __t87
		_ = _unused21_7_86
		__ffi_effect_arg_89 := message_4_83
		__ffi_effect_arg_90 := result_5_84
		_unused27_7_78 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_89, __ffi_effect_arg_90)
		_ = _unused27_7_78
		__inlEff_expected_0_92 := "a\xed\xa0\x80z"
		reference_2_93 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_92))
		refRd_st_95 := gopurs_runtime.AsEffectRef(reference_2_93)
		refRd_st_95.Mu.Lock()
		refRd_val_95 := refRd_st_95.Val
		refRd_st_95.Mu.Unlock()
		actual_3_94 := refRd_val_95
		message_4_96 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_92), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_94.StrVal()))
		result_5_97 := (actual_3_94.StrVal()) == (__inlEff_expected_0_92)
		_ = result_5_97
		__local_var_6_98 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_96))
		_ = __local_var_6_98
		var __t100 gopurs_runtime.Value
		if (result_5_97) != (true) {
			__t100 = gopurs_runtime.Apply(__local_var_6_98, gopurs_runtime.Value{})
		} else {
			__t100 = Get_Data_Unit_unit()
		}
		_unused21_7_99 := __t100
		_ = _unused21_7_99
		__ffi_effect_arg_102 := message_4_96
		__ffi_effect_arg_103 := result_5_97
		_unused31_8_91 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_102, __ffi_effect_arg_103)
		_ = _unused31_8_91
		__inlEff_expected_0_105 := "\xed\xa0\x80𐀀\xed\xbf\xbf"
		reference_2_106 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_105))
		refRd_st_108 := gopurs_runtime.AsEffectRef(reference_2_106)
		refRd_st_108.Mu.Lock()
		refRd_val_108 := refRd_st_108.Val
		refRd_st_108.Mu.Unlock()
		actual_3_107 := refRd_val_108
		message_4_109 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_105), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_107.StrVal()))
		result_5_110 := (actual_3_107.StrVal()) == (__inlEff_expected_0_105)
		_ = result_5_110
		__local_var_6_111 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_109))
		_ = __local_var_6_111
		var __t113 gopurs_runtime.Value
		if (result_5_110) != (true) {
			__t113 = gopurs_runtime.Apply(__local_var_6_111, gopurs_runtime.Value{})
		} else {
			__t113 = Get_Data_Unit_unit()
		}
		_unused21_7_112 := __t113
		_ = _unused21_7_112
		__ffi_effect_arg_115 := message_4_109
		__ffi_effect_arg_116 := result_5_110
		_unused35_9_104 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_115, __ffi_effect_arg_116)
		_ = _unused35_9_104
		__inlEff_expected_0_118 := "math.Abs(1); unsafe.Pointer(nil); sync.Once{}; gopurs_runtime.Value{}"
		reference_2_119 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_118))
		refRd_st_121 := gopurs_runtime.AsEffectRef(reference_2_119)
		refRd_st_121.Mu.Lock()
		refRd_val_121 := refRd_st_121.Val
		refRd_st_121.Mu.Unlock()
		actual_3_120 := refRd_val_121
		message_4_122 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_118), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_120.StrVal()))
		result_5_123 := (actual_3_120.StrVal()) == (__inlEff_expected_0_118)
		_ = result_5_123
		__local_var_6_124 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_122))
		_ = __local_var_6_124
		var __t126 gopurs_runtime.Value
		if (result_5_123) != (true) {
			__t126 = gopurs_runtime.Apply(__local_var_6_124, gopurs_runtime.Value{})
		} else {
			__t126 = Get_Data_Unit_unit()
		}
		_unused21_7_125 := __t126
		_ = _unused21_7_125
		__ffi_effect_arg_128 := message_4_122
		__ffi_effect_arg_129 := result_5_123
		_unused39_10_117 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_128, __ffi_effect_arg_129)
		_ = _unused39_10_117
		__inlEff_expected_0_131 := "/* sync.Once */ // unsafe.Pointer\x0a\"math.Abs\""
		reference_2_132 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_131))
		refRd_st_134 := gopurs_runtime.AsEffectRef(reference_2_132)
		refRd_st_134.Mu.Lock()
		refRd_val_134 := refRd_st_134.Val
		refRd_st_134.Mu.Unlock()
		actual_3_133 := refRd_val_134
		message_4_135 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__inlEff_expected_0_131), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_133.StrVal()))
		result_5_136 := (actual_3_133.StrVal()) == (__inlEff_expected_0_131)
		_ = result_5_136
		__local_var_6_137 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_135))
		_ = __local_var_6_137
		var __t139 gopurs_runtime.Value
		if (result_5_136) != (true) {
			__t139 = gopurs_runtime.Apply(__local_var_6_137, gopurs_runtime.Value{})
		} else {
			__t139 = Get_Data_Unit_unit()
		}
		_unused21_7_138 := __t139
		_ = _unused21_7_138
		__ffi_effect_arg_141 := message_4_135
		__ffi_effect_arg_142 := result_5_136
		_unused43_11_130 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_141, __ffi_effect_arg_142)
		_ = _unused43_11_130
		__ffi_effect_arg_144 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_144)
	})
}

func Exec_Main_check(expected_0 string) gopurs_runtime.Value {
	reference_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(expected_0))
	refRd_st_2 := gopurs_runtime.AsEffectRef(reference_2_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	actual_3_1 := refRd_val_2
	message_4_3 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_0), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_1.StrVal()))
	result_5_4 := (actual_3_1.StrVal()) == (expected_0)
	_ = result_5_4
	__local_var_6_5 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_3))
	_ = __local_var_6_5
	var __t7 gopurs_runtime.Value
	if (result_5_4) != (true) {
		__t7 = gopurs_runtime.Apply(__local_var_6_5, gopurs_runtime.Value{})
	} else {
		__t7 = Get_Data_Unit_unit()
	}
	_unused21_7_6 := __t7
	_ = _unused21_7_6
	__ffi_effect_arg_9 := message_4_3
	__ffi_effect_arg_10 := result_5_4
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_10)
}

func Call_Main_check(expected_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_check(expected_0)
	})
}
