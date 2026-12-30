package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main__dollar_dict_2
}

func Get_Main_inspectProduced() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_inspectProduced)
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.StrVal(), actual_2_box.StrVal())
	})
}

func Get_Main_checkEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(reverse_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkEntry((reverse_0_box.IntVal) != (0))
	})
}

func Get_Main_checkPayload() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		payload_0_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		retained_1_1 := gopurs_runtime.NewEffectRef(payload_0_0)
		actualKeys_2_2 := Exec_Main_inspectProduced(Get_Main_compactKeys(), Get_Main_compactPayload())
		__inlEff_label_0_4 := "payload compact keys"
		__inlEff_expected_1_5 := "values|child"
		__inlEff_actual_2_6 := actualKeys_2_2
		__local_var_3_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_6), gopurs_runtime.Str(__inlEff_expected_1_5)))
		_unused4_4_8 := gopurs_runtime.Apply(__local_var_3_7, gopurs_runtime.Value{})
		_ = _unused4_4_8
		__ffi_effect_arg_10 := gopurs_runtime.ConcatString3(__inlEff_label_0_4, ": ", __inlEff_actual_2_6)
		_unused15_3_3 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_10)
		_ = _unused15_3_3
		__inlEff_label_0_12 := "nested count access"
		__inlEff_expected_1_13 := "2"
		__inlEff_actual_2_14 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "count").IntVal)
		__local_var_3_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_14), gopurs_runtime.Str(__inlEff_expected_1_13)))
		_unused4_4_16 := gopurs_runtime.Apply(__local_var_3_15, gopurs_runtime.Value{})
		_ = _unused4_4_16
		__ffi_effect_arg_18 := gopurs_runtime.ConcatString3(__inlEff_label_0_12, ": ", __inlEff_actual_2_14)
		_unused24_4_11 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
		_ = _unused24_4_11
		__inlEff_label_0_20 := "nested label access"
		__inlEff_expected_1_21 := "nested"
		__inlEff_actual_2_22 := gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "label").StrVal()
		__local_var_3_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_22), gopurs_runtime.Str(__inlEff_expected_1_21)))
		_unused4_4_24 := gopurs_runtime.Apply(__local_var_3_23, gopurs_runtime.Value{})
		_ = _unused4_4_24
		__ffi_effect_arg_26 := gopurs_runtime.ConcatString3(__inlEff_label_0_20, ": ", __inlEff_actual_2_22)
		_unused32_5_19 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_26)
		_ = _unused32_5_19
		__inlEff_label_0_28 := "array access"
		__inlEff_expected_1_29 := "[-3,0,7]"
		__inlEff_actual_2_30 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), gopurs_runtime.RecordGet(payload_0_0, "values")).StrVal()
		__local_var_3_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_30), gopurs_runtime.Str(__inlEff_expected_1_29)))
		_unused4_4_32 := gopurs_runtime.Apply(__local_var_3_31, gopurs_runtime.Value{})
		_ = _unused4_4_32
		__ffi_effect_arg_34 := gopurs_runtime.ConcatString3(__inlEff_label_0_28, ": ", __inlEff_actual_2_30)
		_unused39_6_27 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_34)
		_ = _unused39_6_27
		__inlEff_label_0_36 := "payload FFI map"
		__inlEff_expected_1_37 := "2:nested:[-3 0 7]"
		__inlEff_actual_2_38 := gopurs_runtime.Apply(Get_Main_describePayloadMap(), payload_0_0).StrVal()
		__local_var_3_39 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_38), gopurs_runtime.Str(__inlEff_expected_1_37)))
		_unused4_4_40 := gopurs_runtime.Apply(__local_var_3_39, gopurs_runtime.Value{})
		_ = _unused4_4_40
		__ffi_effect_arg_42 := gopurs_runtime.ConcatString3(__inlEff_label_0_36, ": ", __inlEff_actual_2_38)
		_unused43_7_35 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_42)
		_ = _unused43_7_35
		directMap_8_43 := Exec_Main_inspectProduced(Get_Main_describePayloadMap(), Get_Main_compactPayload())
		__inlEff_label_0_45 := "compact payload FFI map"
		__inlEff_expected_1_46 := "2:nested:[-3 0 7]"
		__inlEff_actual_2_47 := directMap_8_43
		__local_var_3_48 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_47), gopurs_runtime.Str(__inlEff_expected_1_46)))
		_unused4_4_49 := gopurs_runtime.Apply(__local_var_3_48, gopurs_runtime.Value{})
		_ = _unused4_4_49
		__ffi_effect_arg_51 := gopurs_runtime.ConcatString3(__inlEff_label_0_45, ": ", __inlEff_actual_2_47)
		_unused51_9_44 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_51)
		_ = _unused51_9_44
		__inlEff_label_0_53 := "empty array update"
		__inlEff_expected_1_54 := "2:nested:[]"
		__inlEff_actual_2_55 := gopurs_runtime.Apply(Get_Main_describePayloadMap(), gopurs_runtime.RecordUpdate1(payload_0_0, "values", gopurs_runtime.IntArray([]int64{}))).StrVal()
		__local_var_3_56 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_55), gopurs_runtime.Str(__inlEff_expected_1_54)))
		_unused4_4_57 := gopurs_runtime.Apply(__local_var_3_56, gopurs_runtime.Value{})
		_ = _unused4_4_57
		__ffi_effect_arg_59 := gopurs_runtime.ConcatString3(__inlEff_label_0_53, ": ", __inlEff_actual_2_55)
		_unused69_10_52 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_59)
		_ = _unused69_10_52
		__inlEff_label_0_61 := "child update"
		__inlEff_expected_1_62 := "9:replacement:[-3 0 7]"
		__inlEff_actual_2_63 := gopurs_runtime.Apply(Get_Main_describePayloadMap(), gopurs_runtime.RecordUpdate1(payload_0_0, "child", gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(int64(9)), gopurs_runtime.StrWithCodeUnits("replacement", 11)))).StrVal()
		__local_var_3_64 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_63), gopurs_runtime.Str(__inlEff_expected_1_62)))
		_unused4_4_65 := gopurs_runtime.Apply(__local_var_3_64, gopurs_runtime.Value{})
		_ = _unused4_4_65
		__ffi_effect_arg_67 := gopurs_runtime.ConcatString3(__inlEff_label_0_61, ": ", __inlEff_actual_2_63)
		_unused73_11_60 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_67)
		_ = _unused73_11_60
		__inlEff_label_0_69 := "nested field update"
		__inlEff_expected_1_70 := "2:updated:[-3 0 7]"
		__inlEff_actual_2_71 := gopurs_runtime.Apply(Get_Main_describePayloadMap(), gopurs_runtime.RecordUpdate1(payload_0_0, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(payload_0_0, "child"), "label", gopurs_runtime.StrWithCodeUnits("updated", 7)))).StrVal()
		__local_var_3_72 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_71), gopurs_runtime.Str(__inlEff_expected_1_70)))
		_unused4_4_73 := gopurs_runtime.Apply(__local_var_3_72, gopurs_runtime.Value{})
		_ = _unused4_4_73
		__ffi_effect_arg_75 := gopurs_runtime.ConcatString3(__inlEff_label_0_69, ": ", __inlEff_actual_2_71)
		_unused77_12_68 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_75)
		_ = _unused77_12_68
		__inlEff_label_0_77 := "payload after updates"
		__inlEff_expected_1_78 := "2:nested:[-3 0 7]"
		__inlEff_actual_2_79 := gopurs_runtime.Apply(Get_Main_describePayloadMap(), payload_0_0).StrVal()
		__local_var_3_80 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_79), gopurs_runtime.Str(__inlEff_expected_1_78)))
		_unused4_4_81 := gopurs_runtime.Apply(__local_var_3_80, gopurs_runtime.Value{})
		_ = _unused4_4_81
		__ffi_effect_arg_83 := gopurs_runtime.ConcatString3(__inlEff_label_0_77, ": ", __inlEff_actual_2_79)
		_unused81_13_76 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_83)
		_ = _unused81_13_76
		refRd_st_85 := gopurs_runtime.AsEffectRef(retained_1_1)
		refRd_st_85.Mu.Lock()
		refRd_val_85 := refRd_st_85.Val
		refRd_st_85.Mu.Unlock()
		originalAgain_14_84 := refRd_val_85
		__inlEff_label_0_86 := "retained payload"
		__inlEff_expected_1_87 := "2:nested:[-3 0 7]"
		__inlEff_actual_2_88 := gopurs_runtime.Apply(Get_Main_describePayloadMap(), originalAgain_14_84).StrVal()
		__local_var_3_89 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_88), gopurs_runtime.Str(__inlEff_expected_1_87)))
		_unused4_4_90 := gopurs_runtime.Apply(__local_var_3_89, gopurs_runtime.Value{})
		_ = _unused4_4_90
		__ffi_effect_arg_92 := gopurs_runtime.ConcatString3(__inlEff_label_0_86, ": ", __inlEff_actual_2_88)
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_92)
	})
}

func Get_Main_checkScalars() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		scalars_0_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		_ = scalars_0_0
		actualKeys_1_1 := Exec_Main_inspectProduced(Get_Main_compactKeys(), Get_Main_compactScalars())
		__inlEff_label_0_3 := "scalar compact keys"
		__inlEff_expected_1_4 := "number|flag"
		__inlEff_actual_2_5 := actualKeys_1_1
		__local_var_3_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_5), gopurs_runtime.Str(__inlEff_expected_1_4)))
		_unused4_4_7 := gopurs_runtime.Apply(__local_var_3_6, gopurs_runtime.Value{})
		_ = _unused4_4_7
		__ffi_effect_arg_9 := gopurs_runtime.ConcatString3(__inlEff_label_0_3, ": ", __inlEff_actual_2_5)
		_unused11_2_2 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
		_ = _unused11_2_2
		var __t11 string
		{
			if (gopurs_runtime.RecordGet(scalars_0_0, "flag").IntVal) != (0) {
				__t11 = "true"
				goto end_branch_11
			}
		}
		{
			__t11 = "false"
		}
	end_branch_11:
		__inlEff_label_0_12 := "boolean access"
		__inlEff_expected_1_13 := "true"
		__inlEff_actual_2_14 := __t11
		__local_var_3_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_14), gopurs_runtime.Str(__inlEff_expected_1_13)))
		_unused4_4_16 := gopurs_runtime.Apply(__local_var_3_15, gopurs_runtime.Value{})
		_ = _unused4_4_16
		__ffi_effect_arg_18 := gopurs_runtime.ConcatString3(__inlEff_label_0_12, ": ", __inlEff_actual_2_14)
		_unused18_3_10 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
		_ = _unused18_3_10
		__inlEff_label_0_20 := "number access"
		__inlEff_expected_1_21 := "-1.25"
		__inlEff_actual_2_22 := Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(scalars_0_0, "number").FloatVal())
		__local_var_3_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_22), gopurs_runtime.Str(__inlEff_expected_1_21)))
		_unused4_4_24 := gopurs_runtime.Apply(__local_var_3_23, gopurs_runtime.Value{})
		_ = _unused4_4_24
		__ffi_effect_arg_26 := gopurs_runtime.ConcatString3(__inlEff_label_0_20, ": ", __inlEff_actual_2_22)
		_unused25_4_19 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_26)
		_ = _unused25_4_19
		__inlEff_label_0_28 := "scalar FFI map"
		__inlEff_expected_1_29 := "true:-1.25"
		__inlEff_actual_2_30 := gopurs_runtime.Apply(Get_Main_describeScalarsMap(), scalars_0_0).StrVal()
		__local_var_3_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_30), gopurs_runtime.Str(__inlEff_expected_1_29)))
		_unused4_4_32 := gopurs_runtime.Apply(__local_var_3_31, gopurs_runtime.Value{})
		_ = _unused4_4_32
		__ffi_effect_arg_34 := gopurs_runtime.ConcatString3(__inlEff_label_0_28, ": ", __inlEff_actual_2_30)
		_unused29_5_27 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_34)
		_ = _unused29_5_27
		directMap_6_35 := Exec_Main_inspectProduced(Get_Main_describeScalarsMap(), Get_Main_compactScalars())
		__inlEff_label_0_37 := "compact scalar FFI map"
		__inlEff_expected_1_38 := "true:-1.25"
		__inlEff_actual_2_39 := directMap_6_35
		__local_var_3_40 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_39), gopurs_runtime.Str(__inlEff_expected_1_38)))
		_unused4_4_41 := gopurs_runtime.Apply(__local_var_3_40, gopurs_runtime.Value{})
		_ = _unused4_4_41
		__ffi_effect_arg_43 := gopurs_runtime.ConcatString3(__inlEff_label_0_37, ": ", __inlEff_actual_2_39)
		_unused37_7_36 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_43)
		_ = _unused37_7_36
		__inlEff_label_0_45 := "scalar updates"
		__inlEff_expected_1_46 := "false:2.5"
		__inlEff_actual_2_47 := gopurs_runtime.Apply(Get_Main_describeScalarsMap(), gopurs_runtime.RecordUpdate2(scalars_0_0, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))).StrVal()
		__local_var_3_48 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_47), gopurs_runtime.Str(__inlEff_expected_1_46)))
		_unused4_4_49 := gopurs_runtime.Apply(__local_var_3_48, gopurs_runtime.Value{})
		_ = _unused4_4_49
		__ffi_effect_arg_51 := gopurs_runtime.ConcatString3(__inlEff_label_0_45, ": ", __inlEff_actual_2_47)
		_unused45_8_44 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_51)
		_ = _unused45_8_44
		__inlEff_label_0_52 := "retained scalars"
		__inlEff_expected_1_53 := "true:-1.25"
		__inlEff_actual_2_54 := gopurs_runtime.Apply(Get_Main_describeScalarsMap(), scalars_0_0).StrVal()
		__local_var_3_55 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_54), gopurs_runtime.Str(__inlEff_expected_1_53)))
		_unused4_4_56 := gopurs_runtime.Apply(__local_var_3_55, gopurs_runtime.Value{})
		_ = _unused4_4_56
		__ffi_effect_arg_58 := gopurs_runtime.ConcatString3(__inlEff_label_0_52, ": ", __inlEff_actual_2_54)
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_58)
	})
}

func Get_Main_makeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, label_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeEntry(count_0_box.IntVal, label_1_box.StrVal())
	})
}

func Get_Main_produceEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_produceEntry)
}

//go:noinline
func Get_Main_checkEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		trace_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		consumerRef_2_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(entry_2 gopurs_runtime.Value) gopurs_runtime.Value {
			refMod_ref_2 := trace_1_0
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_2 := gopurs_runtime.AsEffectRef(refMod_ref_2)
				refMod_st_2.Mu.Lock()
				refMod_cur_2 := refMod_st_2.Val
				concatArr_arg_3 := refMod_cur_2
				concatArr_arg_4 := []string{gopurs_runtime.ConcatString("consume:", gopurs_runtime.Apply(Get_Main_describeEntryMap(), entry_2).StrVal())}
				refMod_st_2.Val = gopurs_runtime.StringArray(func() []string {
					concatNat_l_5 := gopurs_runtime.BorrowStringArray(concatArr_arg_3)
					concatNat_r_5 := concatArr_arg_4
					if len(concatNat_l_5) == 0 {
						return concatNat_r_5
					}
					if len(concatNat_r_5) == 0 {
						return concatNat_l_5
					}
					concatNat_out_5 := make([]string, len(concatNat_l_5)+len(concatNat_r_5))
					copy(concatNat_out_5, concatNat_l_5)
					copy(concatNat_out_5[len(concatNat_l_5):], concatNat_r_5)
					return concatNat_out_5
				}())
				refMod_val_2 := gopurs_runtime.Value{}
				refMod_st_2.Mu.Unlock()
				return refMod_val_2
			})
		}))
		refRd_st_7 := gopurs_runtime.AsEffectRef(consumerRef_2_1)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		consume_3_6 := refRd_val_7
		refMod_ref_9 := trace_1_0
		refMod_st_9 := gopurs_runtime.AsEffectRef(refMod_ref_9)
		refMod_st_9.Mu.Lock()
		refMod_cur_9 := refMod_st_9.Val
		concatArr_arg_10 := refMod_cur_9
		concatArr_arg_11 := []string{"before"}
		refMod_st_9.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_12 := gopurs_runtime.BorrowStringArray(concatArr_arg_10)
			concatNat_r_12 := concatArr_arg_11
			if len(concatNat_l_12) == 0 {
				return concatNat_r_12
			}
			if len(concatNat_r_12) == 0 {
				return concatNat_l_12
			}
			concatNat_out_12 := make([]string, len(concatNat_l_12)+len(concatNat_r_12))
			copy(concatNat_out_12, concatNat_l_12)
			copy(concatNat_out_12[len(concatNat_l_12):], concatNat_r_12)
			return concatNat_out_12
		}())
		refMod_val_9 := gopurs_runtime.Value{}
		_ = refMod_val_9
		refMod_st_9.Mu.Unlock()
		entry_5_13 := Exec_Main_produceEntry(trace_1_0)
		_unused31_6_14 := gopurs_runtime.Apply2(consume_3_6, entry_5_13, gopurs_runtime.Value{})
		_ = _unused31_6_14
		refMod_ref_16 := trace_1_0
		refMod_st_16 := gopurs_runtime.AsEffectRef(refMod_ref_16)
		refMod_st_16.Mu.Lock()
		refMod_cur_16 := refMod_st_16.Val
		concatArr_arg_17 := refMod_cur_16
		concatArr_arg_18 := []string{"after"}
		refMod_st_16.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_19 := gopurs_runtime.BorrowStringArray(concatArr_arg_17)
			concatNat_r_19 := concatArr_arg_18
			if len(concatNat_l_19) == 0 {
				return concatNat_r_19
			}
			if len(concatNat_r_19) == 0 {
				return concatNat_l_19
			}
			concatNat_out_19 := make([]string, len(concatNat_l_19)+len(concatNat_r_19))
			copy(concatNat_out_19, concatNat_l_19)
			copy(concatNat_out_19[len(concatNat_l_19):], concatNat_r_19)
			return concatNat_out_19
		}())
		refMod_val_16 := gopurs_runtime.Value{}
		_ = refMod_val_16
		refMod_st_16.Mu.Unlock()
		refRd_st_21 := gopurs_runtime.AsEffectRef(trace_1_0)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		actual_8_20 := refRd_val_21
		_unused48_9_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", actual_8_20, gopurs_runtime.StringArray([]string{"before", "produce", "consume:9:created", "after"})), gopurs_runtime.Value{})
		_ = _unused48_9_22
		__ffi_effect_arg_24 := gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), "show"), actual_8_20).StrVal())
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_24)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused3_1_0 := Exec_Main_checkEntry(false)
		_ = _unused3_1_0
		_unused7_2_1 := Exec_Main_checkEntry(true)
		_ = _unused7_2_1
		_unused11_3_2 := gopurs_runtime.Apply(Get_Main_checkPayload(), gopurs_runtime.Value{})
		_ = _unused11_3_2
		_unused15_4_3 := gopurs_runtime.Apply(Get_Main_checkScalars(), gopurs_runtime.Value{})
		_ = _unused15_4_3
		_unused19_5_4 := gopurs_runtime.Apply(Get_Main_checkEffects(), gopurs_runtime.Value{})
		_ = _unused19_5_4
		__ffi_effect_arg_6 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_6)
	})
}

func Exec_Main_inspectProduced(inspect_0 gopurs_runtime.Value, produce_1 gopurs_runtime.Value) string {
	value_2_0 := gopurs_runtime.Apply(produce_1, gopurs_runtime.Value{})
	return gopurs_runtime.Apply(inspect_0, value_2_0).StrVal()
}

func Call_Main_inspectProduced(inspect_0 gopurs_runtime.Value, produce_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Exec_Main_inspectProduced(inspect_0, produce_1))
	})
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

func Exec_Main_checkEntry(reverse_0 bool) gopurs_runtime.Value {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0))
	entry_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
	retained_3_2 := gopurs_runtime.NewEffectRef(entry_2_1)
	_ = retained_3_2
	var __t4 string
	{
		if reverse_0 {
			__t4 = "reversed "
			goto end_branch_4
		}
	}
	{
		__t4 = "ordered "
	}
end_branch_4:
	prefix_4_3 := __t4
	_ = prefix_4_3
	actualKeys_5_5 := Exec_Main_inspectProduced(Get_Main_compactKeys(), gopurs_runtime.Apply(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0)))
	_ = actualKeys_5_5
	var __t7 string
	{
		if reverse_0 {
			__t7 = "label|count"
			goto end_branch_7
		}
	}
	{
		__t7 = "count|label"
	}
end_branch_7:
	__inlEff_label_0_8 := gopurs_runtime.ConcatString(prefix_4_3, "compact keys")
	__inlEff_expected_1_9 := __t7
	__inlEff_actual_2_10 := actualKeys_5_5
	__local_var_3_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_10), gopurs_runtime.Str(__inlEff_expected_1_9)))
	_unused4_4_12 := gopurs_runtime.Apply(__local_var_3_11, gopurs_runtime.Value{})
	_ = _unused4_4_12
	__ffi_effect_arg_14 := gopurs_runtime.ConcatString3(__inlEff_label_0_8, ": ", __inlEff_actual_2_10)
	_unused18_6_6 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
	_ = _unused18_6_6
	__inlEff_label_0_16 := gopurs_runtime.ConcatString(prefix_4_3, "count access")
	__inlEff_expected_1_17 := "5"
	__inlEff_actual_2_18 := Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(entry_2_1, "count").IntVal)
	__local_var_3_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_18), gopurs_runtime.Str(__inlEff_expected_1_17)))
	_unused4_4_20 := gopurs_runtime.Apply(__local_var_3_19, gopurs_runtime.Value{})
	_ = _unused4_4_20
	__ffi_effect_arg_22 := gopurs_runtime.ConcatString3(__inlEff_label_0_16, ": ", __inlEff_actual_2_18)
	_unused26_7_15 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_22)
	_ = _unused26_7_15
	__inlEff_label_0_24 := gopurs_runtime.ConcatString(prefix_4_3, "label access")
	__inlEff_expected_1_25 := "alpha"
	__inlEff_actual_2_26 := gopurs_runtime.RecordGet(entry_2_1, "label").StrVal()
	__local_var_3_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_26), gopurs_runtime.Str(__inlEff_expected_1_25)))
	_unused4_4_28 := gopurs_runtime.Apply(__local_var_3_27, gopurs_runtime.Value{})
	_ = _unused4_4_28
	__ffi_effect_arg_30 := gopurs_runtime.ConcatString3(__inlEff_label_0_24, ": ", __inlEff_actual_2_26)
	_unused33_8_23 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_30)
	_ = _unused33_8_23
	__inlEff_label_0_32 := gopurs_runtime.ConcatString(prefix_4_3, "FFI map")
	__inlEff_expected_1_33 := "5:alpha"
	__inlEff_actual_2_34 := gopurs_runtime.Apply(Get_Main_describeEntryMap(), entry_2_1).StrVal()
	__local_var_3_35 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_34), gopurs_runtime.Str(__inlEff_expected_1_33)))
	_unused4_4_36 := gopurs_runtime.Apply(__local_var_3_35, gopurs_runtime.Value{})
	_ = _unused4_4_36
	__ffi_effect_arg_38 := gopurs_runtime.ConcatString3(__inlEff_label_0_32, ": ", __inlEff_actual_2_34)
	_unused38_9_31 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_38)
	_ = _unused38_9_31
	directMap_10_39 := Exec_Main_inspectProduced(Get_Main_describeEntryMap(), gopurs_runtime.Apply(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0)))
	__inlEff_label_0_41 := gopurs_runtime.ConcatString(prefix_4_3, "compact FFI map")
	__inlEff_expected_1_42 := "5:alpha"
	__inlEff_actual_2_43 := directMap_10_39
	__local_var_3_44 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_43), gopurs_runtime.Str(__inlEff_expected_1_42)))
	_unused4_4_45 := gopurs_runtime.Apply(__local_var_3_44, gopurs_runtime.Value{})
	_ = _unused4_4_45
	__ffi_effect_arg_47 := gopurs_runtime.ConcatString3(__inlEff_label_0_41, ": ", __inlEff_actual_2_43)
	_unused47_11_40 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_47)
	_ = _unused47_11_40
	changedCount_12_48 := gopurs_runtime.RecordUpdate1(entry_2_1, "count", gopurs_runtime.Int(int64(-7)))
	savedCount_13_49 := gopurs_runtime.NewEffectRef(changedCount_12_48)
	__inlEff_label_0_51 := gopurs_runtime.ConcatString(prefix_4_3, "count update")
	__inlEff_expected_1_52 := "-7:alpha"
	__inlEff_actual_2_53 := gopurs_runtime.Apply(Get_Main_describeEntryMap(), changedCount_12_48).StrVal()
	__local_var_3_54 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_53), gopurs_runtime.Str(__inlEff_expected_1_52)))
	_unused4_4_55 := gopurs_runtime.Apply(__local_var_3_54, gopurs_runtime.Value{})
	_ = _unused4_4_55
	__ffi_effect_arg_57 := gopurs_runtime.ConcatString3(__inlEff_label_0_51, ": ", __inlEff_actual_2_53)
	_unused66_14_50 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_57)
	_ = _unused66_14_50
	__inlEff_label_0_59 := gopurs_runtime.ConcatString(prefix_4_3, "label update")
	__inlEff_expected_1_60 := "5:beta"
	__inlEff_actual_2_61 := gopurs_runtime.Apply(Get_Main_describeEntryMap(), gopurs_runtime.RecordUpdate1(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("beta", 4))).StrVal()
	__local_var_3_62 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_61), gopurs_runtime.Str(__inlEff_expected_1_60)))
	_unused4_4_63 := gopurs_runtime.Apply(__local_var_3_62, gopurs_runtime.Value{})
	_ = _unused4_4_63
	__ffi_effect_arg_65 := gopurs_runtime.ConcatString3(__inlEff_label_0_59, ": ", __inlEff_actual_2_61)
	_unused71_15_58 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_65)
	_ = _unused71_15_58
	__inlEff_label_0_67 := gopurs_runtime.ConcatString(prefix_4_3, "both updates")
	__inlEff_expected_1_68 := "0:"
	__inlEff_actual_2_69 := gopurs_runtime.Apply(Get_Main_describeEntryMap(), gopurs_runtime.RecordUpdate2(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("", 0), "count", gopurs_runtime.Int(int64(0)))).StrVal()
	__local_var_3_70 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_69), gopurs_runtime.Str(__inlEff_expected_1_68)))
	_unused4_4_71 := gopurs_runtime.Apply(__local_var_3_70, gopurs_runtime.Value{})
	_ = _unused4_4_71
	__ffi_effect_arg_73 := gopurs_runtime.ConcatString3(__inlEff_label_0_67, ": ", __inlEff_actual_2_69)
	_unused76_16_66 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_73)
	_ = _unused76_16_66
	__inlEff_label_0_75 := gopurs_runtime.ConcatString(prefix_4_3, "original after updates")
	__inlEff_expected_1_76 := "5:alpha"
	__inlEff_actual_2_77 := gopurs_runtime.Apply(Get_Main_describeEntryMap(), entry_2_1).StrVal()
	__local_var_3_78 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_77), gopurs_runtime.Str(__inlEff_expected_1_76)))
	_unused4_4_79 := gopurs_runtime.Apply(__local_var_3_78, gopurs_runtime.Value{})
	_ = _unused4_4_79
	__ffi_effect_arg_81 := gopurs_runtime.ConcatString3(__inlEff_label_0_75, ": ", __inlEff_actual_2_77)
	_unused81_17_74 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_81)
	_ = _unused81_17_74
	refRd_st_83 := gopurs_runtime.AsEffectRef(retained_3_2)
	refRd_st_83.Mu.Lock()
	refRd_val_83 := refRd_st_83.Val
	refRd_st_83.Mu.Unlock()
	originalAgain_18_82 := refRd_val_83
	refRd_st_85 := gopurs_runtime.AsEffectRef(savedCount_13_49)
	refRd_st_85.Mu.Lock()
	refRd_val_85 := refRd_st_85.Val
	refRd_st_85.Mu.Unlock()
	countAgain_19_84 := refRd_val_85
	__inlEff_label_0_87 := gopurs_runtime.ConcatString(prefix_4_3, "retained original")
	__inlEff_expected_1_88 := "5:alpha"
	__inlEff_actual_2_89 := gopurs_runtime.Apply(Get_Main_describeEntryMap(), originalAgain_18_82).StrVal()
	__local_var_3_90 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_89), gopurs_runtime.Str(__inlEff_expected_1_88)))
	_unused4_4_91 := gopurs_runtime.Apply(__local_var_3_90, gopurs_runtime.Value{})
	_ = _unused4_4_91
	__ffi_effect_arg_93 := gopurs_runtime.ConcatString3(__inlEff_label_0_87, ": ", __inlEff_actual_2_89)
	_unused94_20_86 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_93)
	_ = _unused94_20_86
	__inlEff_label_0_94 := gopurs_runtime.ConcatString(prefix_4_3, "retained count update")
	__inlEff_expected_1_95 := "-7:alpha"
	__inlEff_actual_2_96 := gopurs_runtime.Apply(Get_Main_describeEntryMap(), countAgain_19_84).StrVal()
	__local_var_3_97 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_96), gopurs_runtime.Str(__inlEff_expected_1_95)))
	_unused4_4_98 := gopurs_runtime.Apply(__local_var_3_97, gopurs_runtime.Value{})
	_ = _unused4_4_98
	__ffi_effect_arg_100 := gopurs_runtime.ConcatString3(__inlEff_label_0_94, ": ", __inlEff_actual_2_96)
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_100)
}

func Call_Main_checkEntry(reverse_0 bool) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkEntry(reverse_0)
	})
}

func Call_Main_makeEntry(count_0 int64, label_1 string) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(count_0), gopurs_runtime.Str(label_1))
}

func Exec_Main_produceEntry(trace_0 gopurs_runtime.Value) gopurs_runtime.Value {
	refMod_ref_1 := trace_0
	refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
	refMod_st_1.Mu.Lock()
	refMod_cur_1 := refMod_st_1.Val
	concatArr_arg_2 := refMod_cur_1
	concatArr_arg_3 := []string{"produce"}
	refMod_st_1.Val = gopurs_runtime.StringArray(func() []string {
		concatNat_l_4 := gopurs_runtime.BorrowStringArray(concatArr_arg_2)
		concatNat_r_4 := concatArr_arg_3
		if len(concatNat_l_4) == 0 {
			return concatNat_r_4
		}
		if len(concatNat_r_4) == 0 {
			return concatNat_l_4
		}
		concatNat_out_4 := make([]string, len(concatNat_l_4)+len(concatNat_r_4))
		copy(concatNat_out_4, concatNat_l_4)
		copy(concatNat_out_4[len(concatNat_l_4):], concatNat_r_4)
		return concatNat_out_4
	}())
	refMod_val_1 := gopurs_runtime.Value{}
	_ = refMod_val_1
	refMod_st_1.Mu.Unlock()
	return Call_Main_makeEntry(int64(9), "created")
}

func Call_Main_produceEntry(trace_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_produceEntry(trace_0)
	})
}

func Get_Main_compactEntry() gopurs_runtime.Value {
	return _Gopurs_Main_CompactEntry
}

func Get_Main_compactKeys() gopurs_runtime.Value {
	return _Gopurs_Main_CompactKeys
}

func Get_Main_compactPayload() gopurs_runtime.Value {
	return _Gopurs_Main_CompactPayload
}

func Get_Main_compactScalars() gopurs_runtime.Value {
	return _Gopurs_Main_CompactScalars
}

func Get_Main_describeEntryMap() gopurs_runtime.Value {
	return _Gopurs_Main_DescribeEntryMap
}

func Get_Main_describePayloadMap() gopurs_runtime.Value {
	return _Gopurs_Main_DescribePayloadMap
}

func Get_Main_describeScalarsMap() gopurs_runtime.Value {
	return _Gopurs_Main_DescribeScalarsMap
}
