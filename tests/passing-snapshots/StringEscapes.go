package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_checkConcat() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(left_0_box gopurs_runtime.Value, right_1_box gopurs_runtime.Value, expected_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkConcat(left_0_box.StrVal(), right_1_box.StrVal(), expected_2_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "single-character escape sequences"
		__ffi_effect_arg_2 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_2)
		__ffi_effect_arg_4 := "hex escape sequences"
		__ffi_effect_arg_5 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_5)
		__ffi_effect_arg_7 := "astral code points are represented as a UTF-16 surrogate pair"
		__ffi_effect_arg_8 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_7, __ffi_effect_arg_8)
		__ffi_effect_arg_10 := "lone surrogates may be combined into a surrogate pair"
		__ffi_effect_arg_11 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_10, __ffi_effect_arg_11)
		__ffi_effect_arg_13 := "lone surrogates may be combined out of order to remain lone surrogates"
		__ffi_effect_arg_14 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_14)
		__ffi_effect_arg_16 := "lone surrogates are not replaced with the Unicode replacement character U+FFFD"
		__ffi_effect_arg_17 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		__inlEff_left_0_19 := "\xed\xa0\xb4"
		__inlEff_right_1_20 := "\xed\xbc\x86"
		__inlEff_expected_2_21 := "𝌆"
		leftRef_4_22 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_19))
		rightRef_5_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_20))
		refRd_st_25 := gopurs_runtime.AsEffectRef(leftRef_4_22)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		a_6_24 := refRd_val_25
		refRd_st_27 := gopurs_runtime.AsEffectRef(rightRef_5_23)
		refRd_st_27.Mu.Lock()
		refRd_val_27 := refRd_st_27.Val
		refRd_st_27.Mu.Unlock()
		b_7_26 := refRd_val_27
		__ffi_effect_arg_29 := "runtime UTF-16 concatenation"
		__ffi_effect_arg_30 := (gopurs_runtime.ConcatString(a_6_24.StrVal(), b_7_26.StrVal())) == (__inlEff_expected_2_21)
		_unused28_7_18 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
		_ = _unused28_7_18
		__inlEff_left_0_32 := "é\xed\xa0\xb4"
		__inlEff_right_1_33 := "\xed\xbc\x86z"
		__inlEff_expected_2_34 := "é𝌆z"
		leftRef_4_35 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_32))
		rightRef_5_36 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_33))
		refRd_st_38 := gopurs_runtime.AsEffectRef(leftRef_4_35)
		refRd_st_38.Mu.Lock()
		refRd_val_38 := refRd_st_38.Val
		refRd_st_38.Mu.Unlock()
		a_6_37 := refRd_val_38
		refRd_st_40 := gopurs_runtime.AsEffectRef(rightRef_5_36)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		b_7_39 := refRd_val_40
		__ffi_effect_arg_42 := "runtime UTF-16 concatenation"
		__ffi_effect_arg_43 := (gopurs_runtime.ConcatString(a_6_37.StrVal(), b_7_39.StrVal())) == (__inlEff_expected_2_34)
		_unused34_8_31 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_42, __ffi_effect_arg_43)
		_ = _unused34_8_31
		__inlEff_left_0_45 := "\xed\xbc\x86"
		__inlEff_right_1_46 := "\xed\xa0\xb4"
		__inlEff_expected_2_47 := "\xed\xbc\x86\xed\xa0\xb4"
		leftRef_4_48 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_45))
		rightRef_5_49 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_46))
		refRd_st_51 := gopurs_runtime.AsEffectRef(leftRef_4_48)
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		a_6_50 := refRd_val_51
		refRd_st_53 := gopurs_runtime.AsEffectRef(rightRef_5_49)
		refRd_st_53.Mu.Lock()
		refRd_val_53 := refRd_st_53.Val
		refRd_st_53.Mu.Unlock()
		b_7_52 := refRd_val_53
		__ffi_effect_arg_55 := "runtime UTF-16 concatenation"
		__ffi_effect_arg_56 := (gopurs_runtime.ConcatString(a_6_50.StrVal(), b_7_52.StrVal())) == (__inlEff_expected_2_47)
		_unused38_9_44 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _unused38_9_44
		__inlEff_left_0_58 := "\xed\xa0\xb4"
		__inlEff_right_1_59 := "\xed\xa0\xb4"
		__inlEff_expected_2_60 := "\xed\xa0\xb4\xed\xa0\xb4"
		leftRef_4_61 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_58))
		rightRef_5_62 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_59))
		refRd_st_64 := gopurs_runtime.AsEffectRef(leftRef_4_61)
		refRd_st_64.Mu.Lock()
		refRd_val_64 := refRd_st_64.Val
		refRd_st_64.Mu.Unlock()
		a_6_63 := refRd_val_64
		refRd_st_66 := gopurs_runtime.AsEffectRef(rightRef_5_62)
		refRd_st_66.Mu.Lock()
		refRd_val_66 := refRd_st_66.Val
		refRd_st_66.Mu.Unlock()
		b_7_65 := refRd_val_66
		__ffi_effect_arg_68 := "runtime UTF-16 concatenation"
		__ffi_effect_arg_69 := (gopurs_runtime.ConcatString(a_6_63.StrVal(), b_7_65.StrVal())) == (__inlEff_expected_2_60)
		_unused42_10_57 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_68, __ffi_effect_arg_69)
		_ = _unused42_10_57
		__inlEff_left_0_71 := "\xed\xa0\x80"
		__inlEff_right_1_72 := "\xed\xb0\x80"
		__inlEff_expected_2_73 := "𐀀"
		leftRef_4_74 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_71))
		rightRef_5_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_72))
		refRd_st_77 := gopurs_runtime.AsEffectRef(leftRef_4_74)
		refRd_st_77.Mu.Lock()
		refRd_val_77 := refRd_st_77.Val
		refRd_st_77.Mu.Unlock()
		a_6_76 := refRd_val_77
		refRd_st_79 := gopurs_runtime.AsEffectRef(rightRef_5_75)
		refRd_st_79.Mu.Lock()
		refRd_val_79 := refRd_st_79.Val
		refRd_st_79.Mu.Unlock()
		b_7_78 := refRd_val_79
		__ffi_effect_arg_81 := "runtime UTF-16 concatenation"
		__ffi_effect_arg_82 := (gopurs_runtime.ConcatString(a_6_76.StrVal(), b_7_78.StrVal())) == (__inlEff_expected_2_73)
		_unused46_11_70 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_81, __ffi_effect_arg_82)
		_ = _unused46_11_70
		__inlEff_left_0_84 := "\xed\xaf\xbf"
		__inlEff_right_1_85 := "\xed\xbf\xbf"
		__inlEff_expected_2_86 := "􏿿"
		leftRef_4_87 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_84))
		rightRef_5_88 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_85))
		refRd_st_90 := gopurs_runtime.AsEffectRef(leftRef_4_87)
		refRd_st_90.Mu.Lock()
		refRd_val_90 := refRd_st_90.Val
		refRd_st_90.Mu.Unlock()
		a_6_89 := refRd_val_90
		refRd_st_92 := gopurs_runtime.AsEffectRef(rightRef_5_88)
		refRd_st_92.Mu.Lock()
		refRd_val_92 := refRd_st_92.Val
		refRd_st_92.Mu.Unlock()
		b_7_91 := refRd_val_92
		__ffi_effect_arg_94 := "runtime UTF-16 concatenation"
		__ffi_effect_arg_95 := (gopurs_runtime.ConcatString(a_6_89.StrVal(), b_7_91.StrVal())) == (__inlEff_expected_2_86)
		_unused50_12_83 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_94, __ffi_effect_arg_95)
		_ = _unused50_12_83
		__inlEff_left_0_97 := "\xed\xa0\xb4"
		__inlEff_right_1_98 := ""
		__inlEff_expected_2_99 := "\xed\xa0\xb4"
		leftRef_4_100 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_97))
		rightRef_5_101 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_98))
		refRd_st_103 := gopurs_runtime.AsEffectRef(leftRef_4_100)
		refRd_st_103.Mu.Lock()
		refRd_val_103 := refRd_st_103.Val
		refRd_st_103.Mu.Unlock()
		a_6_102 := refRd_val_103
		refRd_st_105 := gopurs_runtime.AsEffectRef(rightRef_5_101)
		refRd_st_105.Mu.Lock()
		refRd_val_105 := refRd_st_105.Val
		refRd_st_105.Mu.Unlock()
		b_7_104 := refRd_val_105
		__ffi_effect_arg_107 := "runtime UTF-16 concatenation"
		__ffi_effect_arg_108 := (gopurs_runtime.ConcatString(a_6_102.StrVal(), b_7_104.StrVal())) == (__inlEff_expected_2_99)
		_unused54_13_96 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_107, __ffi_effect_arg_108)
		_ = _unused54_13_96
		__inlEff_left_0_110 := ""
		__inlEff_right_1_111 := "\xed\xbc\x86"
		__inlEff_expected_2_112 := "\xed\xbc\x86"
		leftRef_4_113 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_110))
		rightRef_5_114 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_111))
		refRd_st_116 := gopurs_runtime.AsEffectRef(leftRef_4_113)
		refRd_st_116.Mu.Lock()
		refRd_val_116 := refRd_st_116.Val
		refRd_st_116.Mu.Unlock()
		a_6_115 := refRd_val_116
		refRd_st_118 := gopurs_runtime.AsEffectRef(rightRef_5_114)
		refRd_st_118.Mu.Lock()
		refRd_val_118 := refRd_st_118.Val
		refRd_st_118.Mu.Unlock()
		b_7_117 := refRd_val_118
		__ffi_effect_arg_120 := "runtime UTF-16 concatenation"
		__ffi_effect_arg_121 := (gopurs_runtime.ConcatString(a_6_115.StrVal(), b_7_117.StrVal())) == (__inlEff_expected_2_112)
		_unused58_14_109 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_120, __ffi_effect_arg_121)
		_ = _unused58_14_109
		__ffi_effect_arg_123 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_123)
	})
}

func Exec_Main_checkConcat(left_0 string, right_1 string, expected_2 string) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(left_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(right_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	a_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	b_7_4 := refRd_val_5
	__ffi_effect_arg_7 := "runtime UTF-16 concatenation"
	__ffi_effect_arg_8 := (gopurs_runtime.ConcatString(a_6_2.StrVal(), b_7_4.StrVal())) == (expected_2)
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_7, __ffi_effect_arg_8)
}

func Call_Main_checkConcat(left_0 string, right_1 string, expected_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkConcat(left_0, right_1, expected_2)
	})
}
