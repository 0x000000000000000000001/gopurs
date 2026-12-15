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
		_dollar___unused_7_18 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xa0\xb4", "\xed\xbc\x86", "𝌆"), gopurs_runtime.Value{})
		_ = _dollar___unused_7_18
		_dollar___unused_8_19 := gopurs_runtime.Apply(Call_Main_checkConcat("é\xed\xa0\xb4", "\xed\xbc\x86z", "é𝌆z"), gopurs_runtime.Value{})
		_ = _dollar___unused_8_19
		_dollar___unused_9_20 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xbc\x86", "\xed\xa0\xb4", "\xed\xbc\x86\xed\xa0\xb4"), gopurs_runtime.Value{})
		_ = _dollar___unused_9_20
		_dollar___unused_10_21 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xa0\xb4", "\xed\xa0\xb4", "\xed\xa0\xb4\xed\xa0\xb4"), gopurs_runtime.Value{})
		_ = _dollar___unused_10_21
		_dollar___unused_11_22 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xa0\x80", "\xed\xb0\x80", "𐀀"), gopurs_runtime.Value{})
		_ = _dollar___unused_11_22
		_dollar___unused_12_23 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xaf\xbf", "\xed\xbf\xbf", "􏿿"), gopurs_runtime.Value{})
		_ = _dollar___unused_12_23
		_dollar___unused_13_24 := gopurs_runtime.Apply(Call_Main_checkConcat("\xed\xa0\xb4", "", "\xed\xa0\xb4"), gopurs_runtime.Value{})
		_ = _dollar___unused_13_24
		_dollar___unused_14_25 := gopurs_runtime.Apply(Call_Main_checkConcat("", "\xed\xbc\x86", "\xed\xbc\x86"), gopurs_runtime.Value{})
		_ = _dollar___unused_14_25
		__ffi_effect_arg_27 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_27)
	})
}

func Call_Main_checkConcat(left_0 string, right_1 string, expected_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
	})
}
