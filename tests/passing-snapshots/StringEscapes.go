package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

var cache_Main_surrogatePair gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_surrogatePair() gopurs_runtime.Value {
	return cache_Main_surrogatePair
}

var cache_Main_singleCharacter gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_singleCharacter() gopurs_runtime.Value {
	return cache_Main_singleCharacter
}

var cache_Main_replacement gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("�", 1)

func Get_Main_replacement() gopurs_runtime.Value {
	return cache_Main_replacement
}

var cache_Main_lowSurrogate gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("\xed\xbc\x86", 1)

func Get_Main_lowSurrogate() gopurs_runtime.Value {
	return cache_Main_lowSurrogate
}

var cache_Main_highSurrogate gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("\xed\xa0\xb4", 1)

func Get_Main_highSurrogate() gopurs_runtime.Value {
	return cache_Main_highSurrogate
}

var cache_Main_loneSurrogates gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_loneSurrogates() gopurs_runtime.Value {
	return cache_Main_loneSurrogates
}

var cache_Main_notReplacing gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_notReplacing() gopurs_runtime.Value {
	return cache_Main_notReplacing
}

var cache_Main_outOfOrderSurrogates gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_outOfOrderSurrogates() gopurs_runtime.Value {
	return cache_Main_outOfOrderSurrogates
}

var cache_Main_hex gopurs_runtime.Value = gopurs_runtime.Bool(true)

func Get_Main_hex() gopurs_runtime.Value {
	return cache_Main_hex
}

func Get_Main_checkConcat() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(left_0_box gopurs_runtime.Value, right_1_box gopurs_runtime.Value, expected_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkConcat(left_0_box.StrVal(), right_1_box.StrVal(), expected_2_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("single-character escape sequences", 33), gopurs_runtime.Bool(true))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("hex escape sequences", 20), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("astral code points are represented as a UTF-16 surrogate pair", 61), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("lone surrogates may be combined into a surrogate pair", 53), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_4_4
		__local_var_5_5 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("lone surrogates may be combined out of order to remain lone surrogates", 70), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_5_5
		__local_var_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("lone surrogates are not replaced with the Unicode replacement character U+FFFD", 78), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_6_6
		__local_var_7_7 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xa0\xb4", "\xed\xbc\x86", "𝌆"), gopurs_runtime.Value{})
		_ = __local_var_7_7
		__local_var_8_8 := gopurs_runtime.Apply(Call_Main_checkConcat("é\xed\xa0\xb4", "\xed\xbc\x86z", "é𝌆z"), gopurs_runtime.Value{})
		_ = __local_var_8_8
		__local_var_9_9 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xbc\x86", "\xed\xa0\xb4", "\xed\xbc\x86\xed\xa0\xb4"), gopurs_runtime.Value{})
		_ = __local_var_9_9
		__local_var_10_10 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xa0\xb4", "\xed\xa0\xb4", "\xed\xa0\xb4\xed\xa0\xb4"), gopurs_runtime.Value{})
		_ = __local_var_10_10
		__local_var_11_11 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xa0\x80", "\xed\xb0\x80", "𐀀"), gopurs_runtime.Value{})
		_ = __local_var_11_11
		__local_var_12_12 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xaf\xbf", "\xed\xbf\xbf", "􏿿"), gopurs_runtime.Value{})
		_ = __local_var_12_12
		__local_var_13_13 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xa0\xb4", "", "\xed\xa0\xb4"), gopurs_runtime.Value{})
		_ = __local_var_13_13
		__local_var_14_14 := gopurs_runtime.Apply(Call_Main_checkConcat("", "\xed\xbc\x86", "\xed\xbc\x86"), gopurs_runtime.Value{})
		_ = __local_var_14_14
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_checkConcat(left_0 string, right_1 string, expected_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Str(left_0))
		__local_var_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		__local_var_5_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(right_1))
		refRd_st_4 := gopurs_runtime.AsEffectRef(__local_var_4_1)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		__local_var_6_3 := refRd_val_4
		refRd_st_6 := gopurs_runtime.AsEffectRef(__local_var_5_2)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		__local_var_7_5 := refRd_val_6
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("runtime UTF-16 concatenation", 28), gopurs_runtime.Bool((gopurs_runtime.ConcatString(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())) == (expected_2)), gopurs_runtime.Value{})
	})
}
