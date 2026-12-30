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
		_unused3_1_0 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_3, gopurs_runtime.Str(__inlEff_expected_0_1)), gopurs_runtime.Value{})
		_ = _unused3_1_0
		__inlEff_expected_0_6 := "quotes\" slash\\"
		reference_2_7 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_6))
		refRd_st_9 := gopurs_runtime.AsEffectRef(reference_2_7)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		actual_3_8 := refRd_val_9
		_unused7_2_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_8, gopurs_runtime.Str(__inlEff_expected_0_6)), gopurs_runtime.Value{})
		_ = _unused7_2_5
		__inlEff_expected_0_11 := "\x00\x08\x09\x0a\x0d\x1f\x7f"
		reference_2_12 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_11))
		refRd_st_14 := gopurs_runtime.AsEffectRef(reference_2_12)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		actual_3_13 := refRd_val_14
		_unused11_3_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_13, gopurs_runtime.Str(__inlEff_expected_0_11)), gopurs_runtime.Value{})
		_ = _unused11_3_10
		__inlEff_expected_0_16 := "é漢€💻𝄞  "
		reference_2_17 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_16))
		refRd_st_19 := gopurs_runtime.AsEffectRef(reference_2_17)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		actual_3_18 := refRd_val_19
		_unused15_4_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_18, gopurs_runtime.Str(__inlEff_expected_0_16)), gopurs_runtime.Value{})
		_ = _unused15_4_15
		__inlEff_expected_0_21 := "𝌆"
		reference_2_22 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_21))
		refRd_st_24 := gopurs_runtime.AsEffectRef(reference_2_22)
		refRd_st_24.Mu.Lock()
		refRd_val_24 := refRd_st_24.Val
		refRd_st_24.Mu.Unlock()
		actual_3_23 := refRd_val_24
		_unused19_5_20 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_23, gopurs_runtime.Str(__inlEff_expected_0_21)), gopurs_runtime.Value{})
		_ = _unused19_5_20
		__inlEff_expected_0_26 := "\xed\xa0\x80"
		reference_2_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_26))
		refRd_st_29 := gopurs_runtime.AsEffectRef(reference_2_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		actual_3_28 := refRd_val_29
		_unused23_6_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_28, gopurs_runtime.Str(__inlEff_expected_0_26)), gopurs_runtime.Value{})
		_ = _unused23_6_25
		__inlEff_expected_0_31 := "\xed\xbf\xbf"
		reference_2_32 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_31))
		refRd_st_34 := gopurs_runtime.AsEffectRef(reference_2_32)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		actual_3_33 := refRd_val_34
		_unused27_7_30 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_33, gopurs_runtime.Str(__inlEff_expected_0_31)), gopurs_runtime.Value{})
		_ = _unused27_7_30
		__inlEff_expected_0_36 := "a\xed\xa0\x80z"
		reference_2_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_36))
		refRd_st_39 := gopurs_runtime.AsEffectRef(reference_2_37)
		refRd_st_39.Mu.Lock()
		refRd_val_39 := refRd_st_39.Val
		refRd_st_39.Mu.Unlock()
		actual_3_38 := refRd_val_39
		_unused31_8_35 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_38, gopurs_runtime.Str(__inlEff_expected_0_36)), gopurs_runtime.Value{})
		_ = _unused31_8_35
		__inlEff_expected_0_41 := "\xed\xa0\x80𐀀\xed\xbf\xbf"
		reference_2_42 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_41))
		refRd_st_44 := gopurs_runtime.AsEffectRef(reference_2_42)
		refRd_st_44.Mu.Lock()
		refRd_val_44 := refRd_st_44.Val
		refRd_st_44.Mu.Unlock()
		actual_3_43 := refRd_val_44
		_unused35_9_40 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_43, gopurs_runtime.Str(__inlEff_expected_0_41)), gopurs_runtime.Value{})
		_ = _unused35_9_40
		__inlEff_expected_0_46 := "math.Abs(1); unsafe.Pointer(nil); sync.Once{}; gopurs_runtime.Value{}"
		reference_2_47 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_46))
		refRd_st_49 := gopurs_runtime.AsEffectRef(reference_2_47)
		refRd_st_49.Mu.Lock()
		refRd_val_49 := refRd_st_49.Val
		refRd_st_49.Mu.Unlock()
		actual_3_48 := refRd_val_49
		_unused39_10_45 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_48, gopurs_runtime.Str(__inlEff_expected_0_46)), gopurs_runtime.Value{})
		_ = _unused39_10_45
		__inlEff_expected_0_51 := "/* sync.Once */ // unsafe.Pointer\x0a\"math.Abs\""
		reference_2_52 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__inlEff_expected_0_51))
		refRd_st_54 := gopurs_runtime.AsEffectRef(reference_2_52)
		refRd_st_54.Mu.Lock()
		refRd_val_54 := refRd_st_54.Val
		refRd_st_54.Mu.Unlock()
		actual_3_53 := refRd_val_54
		_unused43_11_50 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_53, gopurs_runtime.Str(__inlEff_expected_0_51)), gopurs_runtime.Value{})
		_ = _unused43_11_50
		__ffi_effect_arg_56 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_56)
	})
}

func Exec_Main_check(expected_0 string) gopurs_runtime.Value {
	reference_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(expected_0))
	refRd_st_2 := gopurs_runtime.AsEffectRef(reference_2_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	actual_3_1 := refRd_val_2
	return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_1, gopurs_runtime.Str(expected_0)), gopurs_runtime.Value{})
}

func Call_Main_check(expected_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_check(expected_0)
	})
}
