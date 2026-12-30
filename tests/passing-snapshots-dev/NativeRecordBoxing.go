package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_makeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, label_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeEntry(count_0_box.IntVal, label_1_box.StrVal())
	})
}

func Get_Main_consumeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(consume_0_box gopurs_runtime.Value, entry_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_consumeEntry(consume_0_box, entry_1_box))
	})
}

func Get_Main_describeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(entry_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_describeEntry(entry_0_box))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.StrVal(), actual_2_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		consumerRef_1_0 := gopurs_runtime.NewEffectRef(Get_Main_describeEntry())
		refRd_st_2 := gopurs_runtime.AsEffectRef(consumerRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		consume_2_1 := refRd_val_2
		originalRef_3_3 := gopurs_runtime.NewEffectRef(Call_Main_makeEntry(int64(5), "alpha"))
		refRd_st_5 := gopurs_runtime.AsEffectRef(originalRef_3_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		original_4_4 := refRd_val_5
		__inlEff_label_0_7 := "original"
		__inlEff_expected_1_8 := "5:alpha"
		__inlEff_actual_2_9 := Call_Main_consumeEntry(consume_2_1, original_4_4)
		__local_var_3_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_9), gopurs_runtime.Str(__inlEff_expected_1_8)))
		_unused4_4_11 := gopurs_runtime.Apply(__local_var_3_10, gopurs_runtime.Value{})
		_ = _unused4_4_11
		__ffi_effect_arg_13 := gopurs_runtime.ConcatString3(__inlEff_label_0_7, ": ", __inlEff_actual_2_9)
		_unused19_5_6 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_13)
		_ = _unused19_5_6
		changedCount_6_14 := gopurs_runtime.RecordUpdate1(original_4_4, "count", gopurs_runtime.Int(int64(-7)))
		countRef_7_15 := gopurs_runtime.NewEffectRef(changedCount_6_14)
		__inlEff_label_0_17 := "count updated"
		__inlEff_expected_1_18 := "-7:alpha"
		__inlEff_actual_2_19 := Call_Main_consumeEntry(consume_2_1, changedCount_6_14)
		__local_var_3_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_19), gopurs_runtime.Str(__inlEff_expected_1_18)))
		_unused4_4_21 := gopurs_runtime.Apply(__local_var_3_20, gopurs_runtime.Value{})
		_ = _unused4_4_21
		__ffi_effect_arg_23 := gopurs_runtime.ConcatString3(__inlEff_label_0_17, ": ", __inlEff_actual_2_19)
		_unused30_8_16 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_23)
		_ = _unused30_8_16
		__inlEff_label_0_25 := "original after count update"
		__inlEff_expected_1_26 := "5:alpha"
		__inlEff_actual_2_27 := Call_Main_consumeEntry(consume_2_1, original_4_4)
		__local_var_3_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_27), gopurs_runtime.Str(__inlEff_expected_1_26)))
		_unused4_4_29 := gopurs_runtime.Apply(__local_var_3_28, gopurs_runtime.Value{})
		_ = _unused4_4_29
		__ffi_effect_arg_31 := gopurs_runtime.ConcatString3(__inlEff_label_0_25, ": ", __inlEff_actual_2_27)
		_unused34_9_24 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_31)
		_ = _unused34_9_24
		changedLabel_10_32 := gopurs_runtime.RecordUpdate1(changedCount_6_14, "label", gopurs_runtime.StrWithCodeUnits("beta", 4))
		labelRef_11_33 := gopurs_runtime.NewEffectRef(changedLabel_10_32)
		__inlEff_label_0_35 := "label updated"
		__inlEff_expected_1_36 := "-7:beta"
		__inlEff_actual_2_37 := Call_Main_consumeEntry(consume_2_1, changedLabel_10_32)
		__local_var_3_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_37), gopurs_runtime.Str(__inlEff_expected_1_36)))
		_unused4_4_39 := gopurs_runtime.Apply(__local_var_3_38, gopurs_runtime.Value{})
		_ = _unused4_4_39
		__ffi_effect_arg_41 := gopurs_runtime.ConcatString3(__inlEff_label_0_35, ": ", __inlEff_actual_2_37)
		_unused45_12_34 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_41)
		_ = _unused45_12_34
		__inlEff_label_0_43 := "count version after label update"
		__inlEff_expected_1_44 := "-7:alpha"
		__inlEff_actual_2_45 := Call_Main_consumeEntry(consume_2_1, changedCount_6_14)
		__local_var_3_46 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_45), gopurs_runtime.Str(__inlEff_expected_1_44)))
		_unused4_4_47 := gopurs_runtime.Apply(__local_var_3_46, gopurs_runtime.Value{})
		_ = _unused4_4_47
		__ffi_effect_arg_49 := gopurs_runtime.ConcatString3(__inlEff_label_0_43, ": ", __inlEff_actual_2_45)
		_unused49_13_42 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_49)
		_ = _unused49_13_42
		__inlEff_label_0_51 := "both fields updated"
		__inlEff_expected_1_52 := "0:"
		__inlEff_actual_2_53 := Call_Main_consumeEntry(consume_2_1, gopurs_runtime.RecordUpdate2(changedLabel_10_32, "count", gopurs_runtime.Int(int64(0)), "label", gopurs_runtime.StrWithCodeUnits("", 0)))
		__local_var_3_54 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_53), gopurs_runtime.Str(__inlEff_expected_1_52)))
		_unused4_4_55 := gopurs_runtime.Apply(__local_var_3_54, gopurs_runtime.Value{})
		_ = _unused4_4_55
		__ffi_effect_arg_57 := gopurs_runtime.ConcatString3(__inlEff_label_0_51, ": ", __inlEff_actual_2_53)
		_unused57_14_50 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_57)
		_ = _unused57_14_50
		__inlEff_label_0_59 := "label version after both updates"
		__inlEff_expected_1_60 := "-7:beta"
		__inlEff_actual_2_61 := Call_Main_consumeEntry(consume_2_1, changedLabel_10_32)
		__local_var_3_62 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_61), gopurs_runtime.Str(__inlEff_expected_1_60)))
		_unused4_4_63 := gopurs_runtime.Apply(__local_var_3_62, gopurs_runtime.Value{})
		_ = _unused4_4_63
		__ffi_effect_arg_65 := gopurs_runtime.ConcatString3(__inlEff_label_0_59, ": ", __inlEff_actual_2_61)
		_unused61_15_58 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_65)
		_ = _unused61_15_58
		refRd_st_67 := gopurs_runtime.AsEffectRef(originalRef_3_3)
		refRd_st_67.Mu.Lock()
		refRd_val_67 := refRd_st_67.Val
		refRd_st_67.Mu.Unlock()
		savedOriginal_16_66 := refRd_val_67
		refRd_st_69 := gopurs_runtime.AsEffectRef(countRef_7_15)
		refRd_st_69.Mu.Lock()
		refRd_val_69 := refRd_st_69.Val
		refRd_st_69.Mu.Unlock()
		savedCount_17_68 := refRd_val_69
		refRd_st_71 := gopurs_runtime.AsEffectRef(labelRef_11_33)
		refRd_st_71.Mu.Lock()
		refRd_val_71 := refRd_st_71.Val
		refRd_st_71.Mu.Unlock()
		savedLabel_18_70 := refRd_val_71
		__inlEff_label_0_73 := "retained original"
		__inlEff_expected_1_74 := "5:alpha"
		__inlEff_actual_2_75 := Call_Main_consumeEntry(consume_2_1, savedOriginal_16_66)
		__local_var_3_76 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_75), gopurs_runtime.Str(__inlEff_expected_1_74)))
		_unused4_4_77 := gopurs_runtime.Apply(__local_var_3_76, gopurs_runtime.Value{})
		_ = _unused4_4_77
		__ffi_effect_arg_79 := gopurs_runtime.ConcatString3(__inlEff_label_0_73, ": ", __inlEff_actual_2_75)
		_unused77_19_72 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_79)
		_ = _unused77_19_72
		__inlEff_label_0_81 := "retained count version"
		__inlEff_expected_1_82 := "-7:alpha"
		__inlEff_actual_2_83 := Call_Main_consumeEntry(consume_2_1, savedCount_17_68)
		__local_var_3_84 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_83), gopurs_runtime.Str(__inlEff_expected_1_82)))
		_unused4_4_85 := gopurs_runtime.Apply(__local_var_3_84, gopurs_runtime.Value{})
		_ = _unused4_4_85
		__ffi_effect_arg_87 := gopurs_runtime.ConcatString3(__inlEff_label_0_81, ": ", __inlEff_actual_2_83)
		_unused81_20_80 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_87)
		_ = _unused81_20_80
		__inlEff_label_0_89 := "retained label version"
		__inlEff_expected_1_90 := "-7:beta"
		__inlEff_actual_2_91 := Call_Main_consumeEntry(consume_2_1, savedLabel_18_70)
		__local_var_3_92 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_91), gopurs_runtime.Str(__inlEff_expected_1_90)))
		_unused4_4_93 := gopurs_runtime.Apply(__local_var_3_92, gopurs_runtime.Value{})
		_ = _unused4_4_93
		__ffi_effect_arg_95 := gopurs_runtime.ConcatString3(__inlEff_label_0_89, ": ", __inlEff_actual_2_91)
		_unused85_21_88 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_95)
		_ = _unused85_21_88
		__ffi_effect_arg_97 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_97)
	})
}

func Call_Main_makeEntry(count_0 int64, label_1 string) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(count_0), gopurs_runtime.Str(label_1))
}

func Call_Main_consumeEntry(consume_0 gopurs_runtime.Value, entry_1 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(consume_0, entry_1).StrVal()
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("count", "label")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Call_Main_describeEntry(entry_0 gopurs_runtime.Value) string {
	return gopurs_runtime.ConcatString3(Data_Show_ShowIntImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
			_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
			if (_k) == (Get___gopurs_record_keys_Main_0()) {
				return _v
			}
		}
		return gopurs_runtime.RecordGet(_rec, "count")
	}(entry_0).IntVal), ":", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
			_k, _, _v := gopurs_runtime.RecordFields2(_rec)
			if (_k) == (Get___gopurs_record_keys_Main_0()) {
				return _v
			}
		}
		return gopurs_runtime.RecordGet(_rec, "label")
	}(entry_0).StrVal())
}

func Exec_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	__local_var_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(actual_2), gopurs_runtime.Str(expected_1)))
	_unused4_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
	_ = _unused4_4_1
	__ffi_effect_arg_3 := gopurs_runtime.ConcatString3(label_0, ": ", actual_2)
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
}

func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_check(label_0, expected_1, actual_2)
	})
}
