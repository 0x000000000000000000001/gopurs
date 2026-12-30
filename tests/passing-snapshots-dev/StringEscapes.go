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
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("single-character escape sequences", 33), gopurs_runtime.Bool(true))
		_unused4_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused4_1_1
		_unused8_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("hex escape sequences", 20), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused8_2_2
		_unused12_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("astral code points are represented as a UTF-16 surrogate pair", 61), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused12_3_3
		_unused16_4_4 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("lone surrogates may be combined into a surrogate pair", 53), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused16_4_4
		_unused20_5_5 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("lone surrogates may be combined out of order to remain lone surrogates", 70), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused20_5_5
		_unused24_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("lone surrogates are not replaced with the Unicode replacement character U+FFFD", 78), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused24_6_6
		__inlEff_left_0_8 := "\xed\xa0\xb4"
		__inlEff_right_1_9 := "\xed\xbc\x86"
		__inlEff_expected_2_10 := "𝌆"
		leftRef_4_11 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_8))
		rightRef_5_12 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_9))
		refRd_st_14 := gopurs_runtime.AsEffectRef(leftRef_4_11)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		a_6_13 := refRd_val_14
		refRd_st_16 := gopurs_runtime.AsEffectRef(rightRef_5_12)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		b_7_15 := refRd_val_16
		_unused28_7_7 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime UTF-16 concatenation", 28), gopurs_runtime.Bool((gopurs_runtime.ConcatString(a_6_13.StrVal(), b_7_15.StrVal())) == (__inlEff_expected_2_10)), gopurs_runtime.Value{})
		_ = _unused28_7_7
		__inlEff_left_0_18 := "é\xed\xa0\xb4"
		__inlEff_right_1_19 := "\xed\xbc\x86z"
		__inlEff_expected_2_20 := "é𝌆z"
		leftRef_4_21 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_18))
		rightRef_5_22 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_19))
		refRd_st_24 := gopurs_runtime.AsEffectRef(leftRef_4_21)
		refRd_st_24.Mu.Lock()
		refRd_val_24 := refRd_st_24.Val
		refRd_st_24.Mu.Unlock()
		a_6_23 := refRd_val_24
		refRd_st_26 := gopurs_runtime.AsEffectRef(rightRef_5_22)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		b_7_25 := refRd_val_26
		_unused34_8_17 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime UTF-16 concatenation", 28), gopurs_runtime.Bool((gopurs_runtime.ConcatString(a_6_23.StrVal(), b_7_25.StrVal())) == (__inlEff_expected_2_20)), gopurs_runtime.Value{})
		_ = _unused34_8_17
		__inlEff_left_0_28 := "\xed\xbc\x86"
		__inlEff_right_1_29 := "\xed\xa0\xb4"
		__inlEff_expected_2_30 := "\xed\xbc\x86\xed\xa0\xb4"
		leftRef_4_31 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_28))
		rightRef_5_32 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_29))
		refRd_st_34 := gopurs_runtime.AsEffectRef(leftRef_4_31)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		a_6_33 := refRd_val_34
		refRd_st_36 := gopurs_runtime.AsEffectRef(rightRef_5_32)
		refRd_st_36.Mu.Lock()
		refRd_val_36 := refRd_st_36.Val
		refRd_st_36.Mu.Unlock()
		b_7_35 := refRd_val_36
		_unused38_9_27 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime UTF-16 concatenation", 28), gopurs_runtime.Bool((gopurs_runtime.ConcatString(a_6_33.StrVal(), b_7_35.StrVal())) == (__inlEff_expected_2_30)), gopurs_runtime.Value{})
		_ = _unused38_9_27
		__inlEff_left_0_38 := "\xed\xa0\xb4"
		__inlEff_right_1_39 := "\xed\xa0\xb4"
		__inlEff_expected_2_40 := "\xed\xa0\xb4\xed\xa0\xb4"
		leftRef_4_41 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_38))
		rightRef_5_42 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_39))
		refRd_st_44 := gopurs_runtime.AsEffectRef(leftRef_4_41)
		refRd_st_44.Mu.Lock()
		refRd_val_44 := refRd_st_44.Val
		refRd_st_44.Mu.Unlock()
		a_6_43 := refRd_val_44
		refRd_st_46 := gopurs_runtime.AsEffectRef(rightRef_5_42)
		refRd_st_46.Mu.Lock()
		refRd_val_46 := refRd_st_46.Val
		refRd_st_46.Mu.Unlock()
		b_7_45 := refRd_val_46
		_unused42_10_37 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime UTF-16 concatenation", 28), gopurs_runtime.Bool((gopurs_runtime.ConcatString(a_6_43.StrVal(), b_7_45.StrVal())) == (__inlEff_expected_2_40)), gopurs_runtime.Value{})
		_ = _unused42_10_37
		__inlEff_left_0_48 := "\xed\xa0\x80"
		__inlEff_right_1_49 := "\xed\xb0\x80"
		__inlEff_expected_2_50 := "𐀀"
		leftRef_4_51 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_48))
		rightRef_5_52 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_49))
		refRd_st_54 := gopurs_runtime.AsEffectRef(leftRef_4_51)
		refRd_st_54.Mu.Lock()
		refRd_val_54 := refRd_st_54.Val
		refRd_st_54.Mu.Unlock()
		a_6_53 := refRd_val_54
		refRd_st_56 := gopurs_runtime.AsEffectRef(rightRef_5_52)
		refRd_st_56.Mu.Lock()
		refRd_val_56 := refRd_st_56.Val
		refRd_st_56.Mu.Unlock()
		b_7_55 := refRd_val_56
		_unused46_11_47 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime UTF-16 concatenation", 28), gopurs_runtime.Bool((gopurs_runtime.ConcatString(a_6_53.StrVal(), b_7_55.StrVal())) == (__inlEff_expected_2_50)), gopurs_runtime.Value{})
		_ = _unused46_11_47
		__inlEff_left_0_58 := "\xed\xaf\xbf"
		__inlEff_right_1_59 := "\xed\xbf\xbf"
		__inlEff_expected_2_60 := "􏿿"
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
		_unused50_12_57 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime UTF-16 concatenation", 28), gopurs_runtime.Bool((gopurs_runtime.ConcatString(a_6_63.StrVal(), b_7_65.StrVal())) == (__inlEff_expected_2_60)), gopurs_runtime.Value{})
		_ = _unused50_12_57
		__inlEff_left_0_68 := "\xed\xa0\xb4"
		__inlEff_right_1_69 := ""
		__inlEff_expected_2_70 := "\xed\xa0\xb4"
		leftRef_4_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_68))
		rightRef_5_72 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_69))
		refRd_st_74 := gopurs_runtime.AsEffectRef(leftRef_4_71)
		refRd_st_74.Mu.Lock()
		refRd_val_74 := refRd_st_74.Val
		refRd_st_74.Mu.Unlock()
		a_6_73 := refRd_val_74
		refRd_st_76 := gopurs_runtime.AsEffectRef(rightRef_5_72)
		refRd_st_76.Mu.Lock()
		refRd_val_76 := refRd_st_76.Val
		refRd_st_76.Mu.Unlock()
		b_7_75 := refRd_val_76
		_unused54_13_67 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime UTF-16 concatenation", 28), gopurs_runtime.Bool((gopurs_runtime.ConcatString(a_6_73.StrVal(), b_7_75.StrVal())) == (__inlEff_expected_2_70)), gopurs_runtime.Value{})
		_ = _unused54_13_67
		__inlEff_left_0_78 := ""
		__inlEff_right_1_79 := "\xed\xbc\x86"
		__inlEff_expected_2_80 := "\xed\xbc\x86"
		leftRef_4_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_left_0_78))
		rightRef_5_82 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_right_1_79))
		refRd_st_84 := gopurs_runtime.AsEffectRef(leftRef_4_81)
		refRd_st_84.Mu.Lock()
		refRd_val_84 := refRd_st_84.Val
		refRd_st_84.Mu.Unlock()
		a_6_83 := refRd_val_84
		refRd_st_86 := gopurs_runtime.AsEffectRef(rightRef_5_82)
		refRd_st_86.Mu.Lock()
		refRd_val_86 := refRd_st_86.Val
		refRd_st_86.Mu.Unlock()
		b_7_85 := refRd_val_86
		_unused58_14_77 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime UTF-16 concatenation", 28), gopurs_runtime.Bool((gopurs_runtime.ConcatString(a_6_83.StrVal(), b_7_85.StrVal())) == (__inlEff_expected_2_80)), gopurs_runtime.Value{})
		_ = _unused58_14_77
		__ffi_effect_arg_88 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_88)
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
	return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("runtime UTF-16 concatenation", 28), gopurs_runtime.Bool((gopurs_runtime.ConcatString(a_6_2.StrVal(), b_7_4.StrVal())) == (expected_2)), gopurs_runtime.Value{})
}

func Call_Main_checkConcat(left_0 string, right_1 string, expected_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkConcat(left_0, right_1, expected_2)
	})
}
