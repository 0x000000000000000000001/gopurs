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

func Get_Main_shapeZero() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeZero(row_0_box))
	})
}

func Get_Main_shapeOne() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeOne(row_0_box))
	})
}

func Get_Main_shapeTwo() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeTwo(row_0_box))
	})
}

func Get_Main_shapeThree() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeThree(row_0_box))
	})
}

func Get_Main_shapeFour() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeFour(row_0_box))
	})
}

func Get_Main_shapeFive() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeFive(row_0_box))
	})
}

func Get_Main_shapeSix() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_shapeSix(row_0_box))
	})
}

func Get_Main_makeFour() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeFour(count_0_box.IntVal)
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.StrVal(), actual_2_box.StrVal())
	})
}

func Get_Main_produceFour() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(trace_0_box gopurs_runtime.Value, count_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_produceFour(trace_0_box, count_1_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(5)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		payload_3_3 := gopurs_runtime.Apply(Get_Main_opaqueValue(), gopurs_runtime.Value{})
		oneRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict1("count", seed_2_1))
		twoRef_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("count", "label", seed_2_1, gopurs_runtime.StrWithCodeUnits("alpha", 5)))
		threeRef_6_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict3("count", "flag", "number", seed_2_1, gopurs_runtime.Bool(true), gopurs_runtime.Float(-1.25)))
		fourRef_7_7 := gopurs_runtime.NewEffectRef(Call_Main_makeFour(seed_2_1.IntVal))
		fiveRef_8_8 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict5("child", "count", "flag", "label", "payload", gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("nested", 6)), seed_2_1, gopurs_runtime.Bool(true), gopurs_runtime.StrWithCodeUnits("five", 4), payload_3_3))
		sixRef_9_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDictInterned([]string{"child", "count", "flag", "label", "number", "values"}, []gopurs_runtime.Value{gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("nested", 6)), seed_2_1, gopurs_runtime.Bool(true), gopurs_runtime.StrWithCodeUnits("six", 3), gopurs_runtime.Float(-1.25), gopurs_runtime.IntArray([]int64{int64(-3), int64(0), int64(7)})}))
		refRd_st_11 := gopurs_runtime.AsEffectRef(oneRef_4_4)
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		one_10_10 := refRd_val_11
		refRd_st_13 := gopurs_runtime.AsEffectRef(twoRef_5_5)
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		two_11_12 := refRd_val_13
		refRd_st_15 := gopurs_runtime.AsEffectRef(threeRef_6_6)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		three_12_14 := refRd_val_15
		refRd_st_17 := gopurs_runtime.AsEffectRef(fourRef_7_7)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		four_13_16 := refRd_val_17
		refRd_st_19 := gopurs_runtime.AsEffectRef(fiveRef_8_8)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		five_14_18 := refRd_val_19
		refRd_st_21 := gopurs_runtime.AsEffectRef(sixRef_9_9)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		six_15_20 := refRd_val_21
		__inlEff_label_0_23 := "shape 0"
		__inlEff_expected_1_24 := "compact0:"
		__inlEff_actual_2_25 := Call_Main_shapeZero(gopurs_runtime.RecordDict0())
		__local_var_3_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_25), gopurs_runtime.Str(__inlEff_expected_1_24)))
		_unused4_4_27 := gopurs_runtime.Apply(__local_var_3_26, gopurs_runtime.Value{})
		_ = _unused4_4_27
		__ffi_effect_arg_29 := gopurs_runtime.ConcatString3(__inlEff_label_0_23, ": ", __inlEff_actual_2_25)
		_unused63_16_22 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_29)
		_ = _unused63_16_22
		__inlEff_label_0_31 := "shape 1"
		__inlEff_expected_1_32 := "compact1:count"
		__inlEff_actual_2_33 := Call_Main_shapeOne(one_10_10)
		__local_var_3_34 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_33), gopurs_runtime.Str(__inlEff_expected_1_32)))
		_unused4_4_35 := gopurs_runtime.Apply(__local_var_3_34, gopurs_runtime.Value{})
		_ = _unused4_4_35
		__ffi_effect_arg_37 := gopurs_runtime.ConcatString3(__inlEff_label_0_31, ": ", __inlEff_actual_2_33)
		_unused67_17_30 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_37)
		_ = _unused67_17_30
		__inlEff_label_0_39 := "shape 2"
		__inlEff_expected_1_40 := "compact2:count|label"
		__inlEff_actual_2_41 := Call_Main_shapeTwo(two_11_12)
		__local_var_3_42 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_41), gopurs_runtime.Str(__inlEff_expected_1_40)))
		_unused4_4_43 := gopurs_runtime.Apply(__local_var_3_42, gopurs_runtime.Value{})
		_ = _unused4_4_43
		__ffi_effect_arg_45 := gopurs_runtime.ConcatString3(__inlEff_label_0_39, ": ", __inlEff_actual_2_41)
		_unused71_18_38 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_45)
		_ = _unused71_18_38
		__inlEff_label_0_47 := "shape 3"
		__inlEff_expected_1_48 := "compact3:count|flag|number"
		__inlEff_actual_2_49 := Call_Main_shapeThree(three_12_14)
		__local_var_3_50 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_49), gopurs_runtime.Str(__inlEff_expected_1_48)))
		_unused4_4_51 := gopurs_runtime.Apply(__local_var_3_50, gopurs_runtime.Value{})
		_ = _unused4_4_51
		__ffi_effect_arg_53 := gopurs_runtime.ConcatString3(__inlEff_label_0_47, ": ", __inlEff_actual_2_49)
		_unused75_19_46 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_53)
		_ = _unused75_19_46
		__inlEff_label_0_55 := "shape 4"
		__inlEff_expected_1_56 := "compact4:child|count|label|values"
		__inlEff_actual_2_57 := Call_Main_shapeFour(four_13_16)
		__local_var_3_58 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_57), gopurs_runtime.Str(__inlEff_expected_1_56)))
		_unused4_4_59 := gopurs_runtime.Apply(__local_var_3_58, gopurs_runtime.Value{})
		_ = _unused4_4_59
		__ffi_effect_arg_61 := gopurs_runtime.ConcatString3(__inlEff_label_0_55, ": ", __inlEff_actual_2_57)
		_unused79_20_54 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_61)
		_ = _unused79_20_54
		__inlEff_label_0_63 := "shape 5"
		__inlEff_expected_1_64 := "compact5:child|count|flag|label|payload"
		__inlEff_actual_2_65 := Call_Main_shapeFive(five_14_18)
		__local_var_3_66 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_65), gopurs_runtime.Str(__inlEff_expected_1_64)))
		_unused4_4_67 := gopurs_runtime.Apply(__local_var_3_66, gopurs_runtime.Value{})
		_ = _unused4_4_67
		__ffi_effect_arg_69 := gopurs_runtime.ConcatString3(__inlEff_label_0_63, ": ", __inlEff_actual_2_65)
		_unused83_21_62 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_69)
		_ = _unused83_21_62
		__inlEff_label_0_71 := "shape 6"
		__inlEff_expected_1_72 := "generic6:child|count|flag|label|number|values"
		__inlEff_actual_2_73 := Call_Main_shapeSix(six_15_20)
		__local_var_3_74 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_73), gopurs_runtime.Str(__inlEff_expected_1_72)))
		_unused4_4_75 := gopurs_runtime.Apply(__local_var_3_74, gopurs_runtime.Value{})
		_ = _unused4_4_75
		__ffi_effect_arg_77 := gopurs_runtime.ConcatString3(__inlEff_label_0_71, ": ", __inlEff_actual_2_73)
		_unused87_22_70 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_77)
		_ = _unused87_22_70
		__inlEff_label_0_79 := "map 0"
		__inlEff_expected_1_80 := "{}"
		__inlEff_actual_2_81 := gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordDict0()).StrVal()
		__local_var_3_82 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_81), gopurs_runtime.Str(__inlEff_expected_1_80)))
		_unused4_4_83 := gopurs_runtime.Apply(__local_var_3_82, gopurs_runtime.Value{})
		_ = _unused4_4_83
		__ffi_effect_arg_85 := gopurs_runtime.ConcatString3(__inlEff_label_0_79, ": ", __inlEff_actual_2_81)
		_unused92_23_78 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_85)
		_ = _unused92_23_78
		__inlEff_label_0_87 := "map 1"
		__inlEff_expected_1_88 := "{count=i:5}"
		__inlEff_actual_2_89 := gopurs_runtime.Apply(Get_Main_nativeMap(), one_10_10).StrVal()
		__local_var_3_90 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_89), gopurs_runtime.Str(__inlEff_expected_1_88)))
		_unused4_4_91 := gopurs_runtime.Apply(__local_var_3_90, gopurs_runtime.Value{})
		_ = _unused4_4_91
		__ffi_effect_arg_93 := gopurs_runtime.ConcatString3(__inlEff_label_0_87, ": ", __inlEff_actual_2_89)
		_unused97_24_86 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_93)
		_ = _unused97_24_86
		__inlEff_label_0_95 := "map 2"
		__inlEff_expected_1_96 := "{count=i:5,label=s:alpha}"
		__inlEff_actual_2_97 := gopurs_runtime.Apply(Get_Main_nativeMap(), two_11_12).StrVal()
		__local_var_3_98 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_97), gopurs_runtime.Str(__inlEff_expected_1_96)))
		_unused4_4_99 := gopurs_runtime.Apply(__local_var_3_98, gopurs_runtime.Value{})
		_ = _unused4_4_99
		__ffi_effect_arg_101 := gopurs_runtime.ConcatString3(__inlEff_label_0_95, ": ", __inlEff_actual_2_97)
		_unused102_25_94 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_101)
		_ = _unused102_25_94
		__inlEff_label_0_103 := "map 3"
		__inlEff_expected_1_104 := "{count=i:5,flag=b:true,number=n:-1.25}"
		__inlEff_actual_2_105 := gopurs_runtime.Apply(Get_Main_nativeMap(), three_12_14).StrVal()
		__local_var_3_106 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_105), gopurs_runtime.Str(__inlEff_expected_1_104)))
		_unused4_4_107 := gopurs_runtime.Apply(__local_var_3_106, gopurs_runtime.Value{})
		_ = _unused4_4_107
		__ffi_effect_arg_109 := gopurs_runtime.ConcatString3(__inlEff_label_0_103, ": ", __inlEff_actual_2_105)
		_unused107_26_102 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_109)
		_ = _unused107_26_102
		__inlEff_label_0_111 := "map 4"
		__inlEff_expected_1_112 := "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_113 := gopurs_runtime.Apply(Get_Main_nativeMap(), four_13_16).StrVal()
		__local_var_3_114 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_113), gopurs_runtime.Str(__inlEff_expected_1_112)))
		_unused4_4_115 := gopurs_runtime.Apply(__local_var_3_114, gopurs_runtime.Value{})
		_ = _unused4_4_115
		__ffi_effect_arg_117 := gopurs_runtime.ConcatString3(__inlEff_label_0_111, ": ", __inlEff_actual_2_113)
		_unused112_27_110 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_117)
		_ = _unused112_27_110
		__inlEff_label_0_119 := "map 5"
		__inlEff_expected_1_120 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}"
		__inlEff_actual_2_121 := gopurs_runtime.Apply(Get_Main_nativeMap(), five_14_18).StrVal()
		__local_var_3_122 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_121), gopurs_runtime.Str(__inlEff_expected_1_120)))
		_unused4_4_123 := gopurs_runtime.Apply(__local_var_3_122, gopurs_runtime.Value{})
		_ = _unused4_4_123
		__ffi_effect_arg_125 := gopurs_runtime.ConcatString3(__inlEff_label_0_119, ": ", __inlEff_actual_2_121)
		_unused117_28_118 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_125)
		_ = _unused117_28_118
		__inlEff_label_0_127 := "map 6"
		__inlEff_expected_1_128 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_129 := gopurs_runtime.Apply(Get_Main_nativeMap(), six_15_20).StrVal()
		__local_var_3_130 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_129), gopurs_runtime.Str(__inlEff_expected_1_128)))
		_unused4_4_131 := gopurs_runtime.Apply(__local_var_3_130, gopurs_runtime.Value{})
		_ = _unused4_4_131
		__ffi_effect_arg_133 := gopurs_runtime.ConcatString3(__inlEff_label_0_127, ": ", __inlEff_actual_2_129)
		_unused122_29_126 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_133)
		_ = _unused122_29_126
		__inlEff_label_0_135 := "update 1"
		__inlEff_expected_1_136 := "{count=i:-7}"
		__inlEff_actual_2_137 := gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(one_10_10, "count", gopurs_runtime.Int(int64(-7)))).StrVal()
		__local_var_3_138 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_137), gopurs_runtime.Str(__inlEff_expected_1_136)))
		_unused4_4_139 := gopurs_runtime.Apply(__local_var_3_138, gopurs_runtime.Value{})
		_ = _unused4_4_139
		__ffi_effect_arg_141 := gopurs_runtime.ConcatString3(__inlEff_label_0_135, ": ", __inlEff_actual_2_137)
		_unused129_30_134 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_141)
		_ = _unused129_30_134
		__inlEff_label_0_143 := "update 2"
		__inlEff_expected_1_144 := "{count=i:5,label=s:}"
		__inlEff_actual_2_145 := gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(two_11_12, "label", gopurs_runtime.StrWithCodeUnits("", 0))).StrVal()
		__local_var_3_146 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_145), gopurs_runtime.Str(__inlEff_expected_1_144)))
		_unused4_4_147 := gopurs_runtime.Apply(__local_var_3_146, gopurs_runtime.Value{})
		_ = _unused4_4_147
		__ffi_effect_arg_149 := gopurs_runtime.ConcatString3(__inlEff_label_0_143, ": ", __inlEff_actual_2_145)
		_unused136_31_142 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_149)
		_ = _unused136_31_142
		__inlEff_label_0_151 := "update 3"
		__inlEff_expected_1_152 := "{count=i:5,flag=b:false,number=n:2.5}"
		__inlEff_actual_2_153 := gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate2(three_12_14, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))).StrVal()
		__local_var_3_154 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_153), gopurs_runtime.Str(__inlEff_expected_1_152)))
		_unused4_4_155 := gopurs_runtime.Apply(__local_var_3_154, gopurs_runtime.Value{})
		_ = _unused4_4_155
		__ffi_effect_arg_157 := gopurs_runtime.ConcatString3(__inlEff_label_0_151, ": ", __inlEff_actual_2_153)
		_unused144_32_150 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_157)
		_ = _unused144_32_150
		__inlEff_label_0_159 := "update 4"
		__inlEff_expected_1_160 := "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[]}"
		__inlEff_actual_2_161 := gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(four_13_16, "values", gopurs_runtime.Array(nil))).StrVal()
		__local_var_3_162 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_161), gopurs_runtime.Str(__inlEff_expected_1_160)))
		_unused4_4_163 := gopurs_runtime.Apply(__local_var_3_162, gopurs_runtime.Value{})
		_ = _unused4_4_163
		__ffi_effect_arg_165 := gopurs_runtime.ConcatString3(__inlEff_label_0_159, ": ", __inlEff_actual_2_161)
		_unused152_33_158 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_165)
		_ = _unused152_33_158
		__inlEff_label_0_167 := "update 5"
		__inlEff_expected_1_168 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:false,label=s:five,payload=s:opaque}"
		__inlEff_actual_2_169 := gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(five_14_18, "flag", gopurs_runtime.Bool(false))).StrVal()
		__local_var_3_170 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_169), gopurs_runtime.Str(__inlEff_expected_1_168)))
		_unused4_4_171 := gopurs_runtime.Apply(__local_var_3_170, gopurs_runtime.Value{})
		_ = _unused4_4_171
		__ffi_effect_arg_173 := gopurs_runtime.ConcatString3(__inlEff_label_0_167, ": ", __inlEff_actual_2_169)
		_unused159_34_166 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_173)
		_ = _unused159_34_166
		__inlEff_label_0_175 := "update 6"
		__inlEff_expected_1_176 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:,number=n:2.5,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_177 := gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate2(six_15_20, "label", gopurs_runtime.StrWithCodeUnits("", 0), "number", gopurs_runtime.Float(2.5))).StrVal()
		__local_var_3_178 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_177), gopurs_runtime.Str(__inlEff_expected_1_176)))
		_unused4_4_179 := gopurs_runtime.Apply(__local_var_3_178, gopurs_runtime.Value{})
		_ = _unused4_4_179
		__ffi_effect_arg_181 := gopurs_runtime.ConcatString3(__inlEff_label_0_175, ": ", __inlEff_actual_2_177)
		_unused167_35_174 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_181)
		_ = _unused167_35_174
		refRd_st_183 := gopurs_runtime.AsEffectRef(oneRef_4_4)
		refRd_st_183.Mu.Lock()
		refRd_val_183 := refRd_st_183.Val
		refRd_st_183.Mu.Unlock()
		savedOne_36_182 := refRd_val_183
		refRd_st_185 := gopurs_runtime.AsEffectRef(twoRef_5_5)
		refRd_st_185.Mu.Lock()
		refRd_val_185 := refRd_st_185.Val
		refRd_st_185.Mu.Unlock()
		savedTwo_37_184 := refRd_val_185
		refRd_st_187 := gopurs_runtime.AsEffectRef(threeRef_6_6)
		refRd_st_187.Mu.Lock()
		refRd_val_187 := refRd_st_187.Val
		refRd_st_187.Mu.Unlock()
		savedThree_38_186 := refRd_val_187
		refRd_st_189 := gopurs_runtime.AsEffectRef(fourRef_7_7)
		refRd_st_189.Mu.Lock()
		refRd_val_189 := refRd_st_189.Val
		refRd_st_189.Mu.Unlock()
		savedFour_39_188 := refRd_val_189
		refRd_st_191 := gopurs_runtime.AsEffectRef(fiveRef_8_8)
		refRd_st_191.Mu.Lock()
		refRd_val_191 := refRd_st_191.Val
		refRd_st_191.Mu.Unlock()
		savedFive_40_190 := refRd_val_191
		refRd_st_193 := gopurs_runtime.AsEffectRef(sixRef_9_9)
		refRd_st_193.Mu.Lock()
		refRd_val_193 := refRd_st_193.Val
		refRd_st_193.Mu.Unlock()
		savedSix_41_192 := refRd_val_193
		__inlEff_label_0_195 := "retained 1"
		__inlEff_expected_1_196 := "{count=i:5}"
		__inlEff_actual_2_197 := gopurs_runtime.Apply(Get_Main_nativeMap(), savedOne_36_182).StrVal()
		__local_var_3_198 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_197), gopurs_runtime.Str(__inlEff_expected_1_196)))
		_unused4_4_199 := gopurs_runtime.Apply(__local_var_3_198, gopurs_runtime.Value{})
		_ = _unused4_4_199
		__ffi_effect_arg_201 := gopurs_runtime.ConcatString3(__inlEff_label_0_195, ": ", __inlEff_actual_2_197)
		_unused196_42_194 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_201)
		_ = _unused196_42_194
		__inlEff_label_0_203 := "retained 2"
		__inlEff_expected_1_204 := "{count=i:5,label=s:alpha}"
		__inlEff_actual_2_205 := gopurs_runtime.Apply(Get_Main_nativeMap(), savedTwo_37_184).StrVal()
		__local_var_3_206 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_205), gopurs_runtime.Str(__inlEff_expected_1_204)))
		_unused4_4_207 := gopurs_runtime.Apply(__local_var_3_206, gopurs_runtime.Value{})
		_ = _unused4_4_207
		__ffi_effect_arg_209 := gopurs_runtime.ConcatString3(__inlEff_label_0_203, ": ", __inlEff_actual_2_205)
		_unused201_43_202 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_209)
		_ = _unused201_43_202
		__inlEff_label_0_211 := "retained 3"
		__inlEff_expected_1_212 := "{count=i:5,flag=b:true,number=n:-1.25}"
		__inlEff_actual_2_213 := gopurs_runtime.Apply(Get_Main_nativeMap(), savedThree_38_186).StrVal()
		__local_var_3_214 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_213), gopurs_runtime.Str(__inlEff_expected_1_212)))
		_unused4_4_215 := gopurs_runtime.Apply(__local_var_3_214, gopurs_runtime.Value{})
		_ = _unused4_4_215
		__ffi_effect_arg_217 := gopurs_runtime.ConcatString3(__inlEff_label_0_211, ": ", __inlEff_actual_2_213)
		_unused206_44_210 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_217)
		_ = _unused206_44_210
		__inlEff_label_0_219 := "retained 4"
		__inlEff_expected_1_220 := "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_221 := gopurs_runtime.Apply(Get_Main_nativeMap(), savedFour_39_188).StrVal()
		__local_var_3_222 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_221), gopurs_runtime.Str(__inlEff_expected_1_220)))
		_unused4_4_223 := gopurs_runtime.Apply(__local_var_3_222, gopurs_runtime.Value{})
		_ = _unused4_4_223
		__ffi_effect_arg_225 := gopurs_runtime.ConcatString3(__inlEff_label_0_219, ": ", __inlEff_actual_2_221)
		_unused211_45_218 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_225)
		_ = _unused211_45_218
		__inlEff_label_0_227 := "retained 5"
		__inlEff_expected_1_228 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:five,payload=s:opaque}"
		__inlEff_actual_2_229 := gopurs_runtime.Apply(Get_Main_nativeMap(), savedFive_40_190).StrVal()
		__local_var_3_230 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_229), gopurs_runtime.Str(__inlEff_expected_1_228)))
		_unused4_4_231 := gopurs_runtime.Apply(__local_var_3_230, gopurs_runtime.Value{})
		_ = _unused4_4_231
		__ffi_effect_arg_233 := gopurs_runtime.ConcatString3(__inlEff_label_0_227, ": ", __inlEff_actual_2_229)
		_unused216_46_226 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_233)
		_ = _unused216_46_226
		__inlEff_label_0_235 := "retained 6"
		__inlEff_expected_1_236 := "{child={count=i:2,label=s:nested},count=i:5,flag=b:true,label=s:six,number=n:-1.25,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_237 := gopurs_runtime.Apply(Get_Main_nativeMap(), savedSix_41_192).StrVal()
		__local_var_3_238 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_237), gopurs_runtime.Str(__inlEff_expected_1_236)))
		_unused4_4_239 := gopurs_runtime.Apply(__local_var_3_238, gopurs_runtime.Value{})
		_ = _unused4_4_239
		__ffi_effect_arg_241 := gopurs_runtime.ConcatString3(__inlEff_label_0_235, ": ", __inlEff_actual_2_237)
		_unused221_47_234 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_241)
		_ = _unused221_47_234
		var __t243 string
		{
			if (gopurs_runtime.RecordGet(three_12_14, "flag").IntVal) != (0) {
				__t243 = "true"
				goto end_branch_243
			}
		}
		{
			__t243 = "false"
		}
	end_branch_243:
		__inlEff_label_0_244 := "native field access"
		__inlEff_expected_1_245 := "5:true:-1.25:nested:[-3,0,7]"
		__inlEff_actual_2_246 := gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(three_12_14, "count").IntVal), ":", __t243, ":"), Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(three_12_14, "number").FloatVal()), ":", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(four_13_16, "child"), "label").StrVal()), ":", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), gopurs_runtime.RecordGet(four_13_16, "values")).StrVal())
		__local_var_3_247 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_246), gopurs_runtime.Str(__inlEff_expected_1_245)))
		_unused4_4_248 := gopurs_runtime.Apply(__local_var_3_247, gopurs_runtime.Value{})
		_ = _unused4_4_248
		__ffi_effect_arg_250 := gopurs_runtime.ConcatString3(__inlEff_label_0_244, ": ", __inlEff_actual_2_246)
		_unused249_48_242 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_250)
		_ = _unused249_48_242
		__inlEff_label_0_252 := "nested update"
		__inlEff_expected_1_253 := "{child={count=i:2,label=s:changed},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_254 := gopurs_runtime.Apply(Get_Main_nativeMap(), gopurs_runtime.RecordUpdate1(four_13_16, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(four_13_16, "child"), "label", gopurs_runtime.StrWithCodeUnits("changed", 7)))).StrVal()
		__local_var_3_255 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_254), gopurs_runtime.Str(__inlEff_expected_1_253)))
		_unused4_4_256 := gopurs_runtime.Apply(__local_var_3_255, gopurs_runtime.Value{})
		_ = _unused4_4_256
		__ffi_effect_arg_258 := gopurs_runtime.ConcatString3(__inlEff_label_0_252, ": ", __inlEff_actual_2_254)
		_unused260_49_251 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_258)
		_ = _unused260_49_251
		__inlEff_label_0_260 := "nested original"
		__inlEff_expected_1_261 := "{child={count=i:2,label=s:nested},count=i:5,label=s:four,values=[i:-3,i:0,i:7]}"
		__inlEff_actual_2_262 := gopurs_runtime.Apply(Get_Main_nativeMap(), four_13_16).StrVal()
		__local_var_3_263 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(__inlEff_actual_2_262), gopurs_runtime.Str(__inlEff_expected_1_261)))
		_unused4_4_264 := gopurs_runtime.Apply(__local_var_3_263, gopurs_runtime.Value{})
		_ = _unused4_4_264
		__ffi_effect_arg_266 := gopurs_runtime.ConcatString3(__inlEff_label_0_260, ": ", __inlEff_actual_2_262)
		_unused265_50_259 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_266)
		_ = _unused265_50_259
		trace_51_267 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		refMod_ref_269 := trace_51_267
		refMod_st_269 := gopurs_runtime.AsEffectRef(refMod_ref_269)
		refMod_st_269.Mu.Lock()
		refMod_cur_269 := refMod_st_269.Val
		concatArr_arg_270 := refMod_cur_269
		concatArr_arg_271 := []string{"before"}
		refMod_st_269.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_272 := gopurs_runtime.BorrowStringArray(concatArr_arg_270)
			concatNat_r_272 := concatArr_arg_271
			if len(concatNat_l_272) == 0 {
				return concatNat_r_272
			}
			if len(concatNat_r_272) == 0 {
				return concatNat_l_272
			}
			concatNat_out_272 := make([]string, len(concatNat_l_272)+len(concatNat_r_272))
			copy(concatNat_out_272, concatNat_l_272)
			copy(concatNat_out_272[len(concatNat_l_272):], concatNat_r_272)
			return concatNat_out_272
		}())
		refMod_val_269 := gopurs_runtime.Value{}
		_ = refMod_val_269
		refMod_st_269.Mu.Unlock()
		produced_53_273 := Exec_Main_produceFour(trace_51_267, seed_2_1.IntVal)
		_ = produced_53_273
		refMod_ref_275 := trace_51_267
		refMod_st_275 := gopurs_runtime.AsEffectRef(refMod_ref_275)
		refMod_st_275.Mu.Lock()
		refMod_cur_275 := refMod_st_275.Val
		concatArr_arg_276 := refMod_cur_275
		concatArr_arg_277 := []string{gopurs_runtime.ConcatString("consume:", Call_Main_shapeFour(produced_53_273))}
		refMod_st_275.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_278 := gopurs_runtime.BorrowStringArray(concatArr_arg_276)
			concatNat_r_278 := concatArr_arg_277
			if len(concatNat_l_278) == 0 {
				return concatNat_r_278
			}
			if len(concatNat_r_278) == 0 {
				return concatNat_l_278
			}
			concatNat_out_278 := make([]string, len(concatNat_l_278)+len(concatNat_r_278))
			copy(concatNat_out_278, concatNat_l_278)
			copy(concatNat_out_278[len(concatNat_l_278):], concatNat_r_278)
			return concatNat_out_278
		}())
		refMod_val_275 := gopurs_runtime.Value{}
		_ = refMod_val_275
		refMod_st_275.Mu.Unlock()
		refMod_ref_280 := trace_51_267
		refMod_st_280 := gopurs_runtime.AsEffectRef(refMod_ref_280)
		refMod_st_280.Mu.Lock()
		refMod_cur_280 := refMod_st_280.Val
		concatArr_arg_281 := refMod_cur_280
		concatArr_arg_282 := []string{"after"}
		refMod_st_280.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_283 := gopurs_runtime.BorrowStringArray(concatArr_arg_281)
			concatNat_r_283 := concatArr_arg_282
			if len(concatNat_l_283) == 0 {
				return concatNat_r_283
			}
			if len(concatNat_r_283) == 0 {
				return concatNat_l_283
			}
			concatNat_out_283 := make([]string, len(concatNat_l_283)+len(concatNat_r_283))
			copy(concatNat_out_283, concatNat_l_283)
			copy(concatNat_out_283[len(concatNat_l_283):], concatNat_r_283)
			return concatNat_out_283
		}())
		refMod_val_280 := gopurs_runtime.Value{}
		_ = refMod_val_280
		refMod_st_280.Mu.Unlock()
		refRd_st_285 := gopurs_runtime.AsEffectRef(trace_51_267)
		refRd_st_285.Mu.Lock()
		refRd_val_285 := refRd_st_285.Val
		refRd_st_285.Mu.Unlock()
		actualTrace_56_284 := refRd_val_285
		_unused305_57_286 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", actualTrace_56_284, gopurs_runtime.StringArray([]string{"before", "produce", "consume:compact4:child|count|label|values", "after"})), gopurs_runtime.Value{})
		_ = _unused305_57_286
		__ffi_effect_arg_288 := gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), "show"), actualTrace_56_284).StrVal())
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_288)
		__ffi_effect_arg_290 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_290)
	})
}

func Call_Main_shapeZero(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeOne(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeTwo(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeThree(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeFour(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeFive(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_shapeSix(row_0 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(Get_Main_nativeShape(), row_0).StrVal()
}

func Call_Main_makeFour(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict4("child", "count", "label", "values", gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(int64(2)), gopurs_runtime.StrWithCodeUnits("nested", 6)), gopurs_runtime.Int(count_0), gopurs_runtime.StrWithCodeUnits("four", 4), gopurs_runtime.IntArray([]int64{int64(-3), int64(0), int64(7)}))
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

func Exec_Main_produceFour(trace_0 gopurs_runtime.Value, count_1 int64) gopurs_runtime.Value {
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
	return Call_Main_makeFour(count_1)
}

func Call_Main_produceFour(trace_0 gopurs_runtime.Value, count_1 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_produceFour(trace_0, count_1)
	})
}

func Get_Main_nativeMap() gopurs_runtime.Value {
	return _Gopurs_Main_NativeMap
}

func Get_Main_nativeShape() gopurs_runtime.Value {
	return _Gopurs_Main_NativeShape
}

func Get_Main_opaqueValue() gopurs_runtime.Value {
	return _Gopurs_Main_OpaqueValue
}
