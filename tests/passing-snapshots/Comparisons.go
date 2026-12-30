package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_268117838 = struct {
	P_actual   uint32
	P_expected uint32
}

func Get_Main_checkOrdering__156833608() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value, __eta2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__156833608(__eta0_0_box.StrVal(), __eta1_1_box.StrVal(), uint32(__eta2_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__337716003() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value, __eta2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__337716003(__eta0_0_box.StrVal(), __eta1_1_box.StrVal(), uint32(__eta2_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__390735183() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value, __eta2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__390735183(__eta0_0_box.StrVal(), __eta1_1_box.StrVal(), uint32(__eta2_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__311727631() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value, __eta2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__311727631(__eta0_0_box.StrVal(), __eta1_1_box.StrVal(), uint32(__eta2_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__1380916360() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value, __eta2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__1380916360(__eta0_0_box.StrVal(), __eta1_1_box.StrVal(), uint32(__eta2_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__4136366307() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value, __eta2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__4136366307(__eta0_0_box.StrVal(), __eta1_1_box.StrVal(), uint32(__eta2_2_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused4_1_1 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused4_1_1
		_unused9_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused9_2_2
		_unused14_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused14_3_3
		_unused19_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused19_4_4
		_unused24_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused24_5_5
		_unused29_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused29_6_6
		_unused34_7_7 := Exec_Main_checkOrdering__4136366307("a", "b", uint32(1527465420))
		_ = _unused34_7_7
		_unused39_8_8 := Exec_Main_checkOrdering__311727631("é", "é", uint32(902936544))
		_ = _unused39_8_8
		_unused44_9_9 := Exec_Main_checkOrdering__1380916360("Ā", "ÿ", uint32(380165415))
		_ = _unused44_9_9
		_unused49_10_10 := Exec_Main_checkOrdering__4136366307("ÿ", "Ā", uint32(1527465420))
		_ = _unused49_10_10
		_unused54_11_11 := Exec_Main_checkOrdering__337716003("a", "b", uint32(1527465420))
		_ = _unused54_11_11
		_unused59_12_12 := Exec_Main_checkOrdering__390735183("é", "é", uint32(902936544))
		_ = _unused59_12_12
		_unused64_13_13 := Exec_Main_checkOrdering__156833608("éa", "é", uint32(380165415))
		_ = _unused64_13_13
		_unused69_14_14 := Exec_Main_checkOrdering__337716003("é", "éa", uint32(1527465420))
		_ = _unused69_14_14
		_unused74_15_15 := Exec_Main_checkOrdering__337716003("😀", "😁", uint32(1527465420))
		_ = _unused74_15_15
		_unused79_16_16 := Exec_Main_checkOrdering__156833608("😁", "😀", uint32(380165415))
		_ = _unused79_16_16
		__ffi_effect_arg_18 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
	})
}

func Exec_Main_checkOrdering__156833608(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta0_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_unused21_8_6 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(380165415)})
	_ = _unused21_8_6
	__local_var_9_8 := (x_6_2.StrVal()) < (y_7_4.StrVal())
	_ = __local_var_9_8
	var __t10 string
	{
		if __local_var_9_8 {
			__t10 = "Expected: false\x0aActual:   true"
			goto end_branch_10
		}
	}
	{
		__t10 = "Expected: false\x0aActual:   false"
	}
end_branch_10:
	message_10_9 := __t10
	result_11_11 := (__local_var_9_8) != (true)
	_ = result_11_11
	__local_var_12_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_9))
	_ = __local_var_12_12
	var __t15 gopurs_runtime.Value
	if (result_11_11) != (true) {
		__t15 = gopurs_runtime.Apply(__local_var_12_12, gopurs_runtime.Value{})
	} else {
		__t15 = Get_Data_Unit_unit()
	}
	_unused21_13_14 := __t15
	_ = _unused21_13_14
	__ffi_effect_arg_17 := message_10_9
	__ffi_effect_arg_18 := result_11_11
	_unused28_13_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
	_ = _unused28_13_13
	__local_var_14_19 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
	_ = __local_var_14_19
	var __t21 string
	{
		if __local_var_14_19 {
			__t21 = "Expected: false\x0aActual:   true"
			goto end_branch_21
		}
	}
	{
		__t21 = "Expected: false\x0aActual:   false"
	}
end_branch_21:
	message_15_20 := __t21
	result_16_22 := (__local_var_14_19) != (true)
	_ = result_16_22
	__local_var_17_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_20))
	_ = __local_var_17_23
	var __t26 gopurs_runtime.Value
	if (result_16_22) != (true) {
		__t26 = gopurs_runtime.Apply(__local_var_17_23, gopurs_runtime.Value{})
	} else {
		__t26 = Get_Data_Unit_unit()
	}
	_unused21_18_25 := __t26
	_ = _unused21_18_25
	__ffi_effect_arg_28 := message_15_20
	__ffi_effect_arg_29 := result_16_22
	_unused35_18_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
	_ = _unused35_18_24
	__local_var_19_30 := (x_6_2.StrVal()) == (y_7_4.StrVal())
	_ = __local_var_19_30
	var __t32 string
	{
		if __local_var_19_30 {
			__t32 = "Expected: false\x0aActual:   true"
			goto end_branch_32
		}
	}
	{
		__t32 = "Expected: false\x0aActual:   false"
	}
end_branch_32:
	message_20_31 := __t32
	result_21_33 := (__local_var_19_30) != (true)
	_ = result_21_33
	__local_var_22_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_31))
	_ = __local_var_22_34
	var __t37 gopurs_runtime.Value
	if (result_21_33) != (true) {
		__t37 = gopurs_runtime.Apply(__local_var_22_34, gopurs_runtime.Value{})
	} else {
		__t37 = Get_Data_Unit_unit()
	}
	_unused21_23_36 := __t37
	_ = _unused21_23_36
	__ffi_effect_arg_39 := message_20_31
	__ffi_effect_arg_40 := result_21_33
	_unused42_23_35 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_39, __ffi_effect_arg_40)
	_ = _unused42_23_35
	__local_var_24_41 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
	_ = __local_var_24_41
	var __t43 string
	{
		if __local_var_24_41 {
			__t43 = "Expected: true\x0aActual:   true"
			goto end_branch_43
		}
	}
	{
		__t43 = "Expected: true\x0aActual:   false"
	}
end_branch_43:
	message_25_42 := __t43
	__local_var_26_44 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_42))
	_ = __local_var_26_44
	var __t47 gopurs_runtime.Value
	if (__local_var_24_41) != (true) {
		__t47 = gopurs_runtime.Apply(__local_var_26_44, gopurs_runtime.Value{})
	} else {
		__t47 = Get_Data_Unit_unit()
	}
	_unused21_27_46 := __t47
	_ = _unused21_27_46
	__ffi_effect_arg_49 := message_25_42
	__ffi_effect_arg_50 := __local_var_24_41
	_unused49_27_45 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_49, __ffi_effect_arg_50)
	_ = _unused49_27_45
	__local_var_28_51 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
	_ = __local_var_28_51
	var __t53 string
	{
		if __local_var_28_51 {
			__t53 = "Expected: true\x0aActual:   true"
			goto end_branch_53
		}
	}
	{
		__t53 = "Expected: true\x0aActual:   false"
	}
end_branch_53:
	message_29_52 := __t53
	__local_var_30_54 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_52))
	_ = __local_var_30_54
	var __t57 gopurs_runtime.Value
	if (__local_var_28_51) != (true) {
		__t57 = gopurs_runtime.Apply(__local_var_30_54, gopurs_runtime.Value{})
	} else {
		__t57 = Get_Data_Unit_unit()
	}
	_unused21_31_56 := __t57
	_ = _unused21_31_56
	__ffi_effect_arg_59 := message_29_52
	__ffi_effect_arg_60 := __local_var_28_51
	_unused56_31_55 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_59, __ffi_effect_arg_60)
	_ = _unused56_31_55
	__local_var_32_61 := (x_6_2.StrVal()) > (y_7_4.StrVal())
	_ = __local_var_32_61
	var __t63 string
	{
		if __local_var_32_61 {
			__t63 = "Expected: true\x0aActual:   true"
			goto end_branch_63
		}
	}
	{
		__t63 = "Expected: true\x0aActual:   false"
	}
end_branch_63:
	message_33_62 := __t63
	__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_62))
	_ = __local_var_34_64
	var __t67 gopurs_runtime.Value
	if (__local_var_32_61) != (true) {
		__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
	} else {
		__t67 = Get_Data_Unit_unit()
	}
	_unused21_35_66 := __t67
	_ = _unused21_35_66
	__ffi_effect_arg_69 := message_33_62
	__ffi_effect_arg_70 := __local_var_32_61
	_unused63_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
	_ = _unused63_35_65
	comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
	refRd_st_73.Mu.Lock()
	refRd_val_73 := refRd_st_73.Val
	refRd_st_73.Mu.Unlock()
	comparator_37_72 := refRd_val_73
	_unused77_38_74 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)})
	_ = _unused77_38_74
	partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
	refRd_st_77.Mu.Lock()
	refRd_val_77 := refRd_st_77.Val
	refRd_st_77.Mu.Unlock()
	partial_40_76 := refRd_val_77
	_ = partial_40_76
	_unused90_41_78 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)})
	_ = _unused90_41_78
	_unused95_42_79 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)})
	_ = _unused95_42_79
	_unused100_43_80 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)})
	_ = _unused100_43_80
	lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(__local_var_44 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (__local_var_44.StrVal()))
	}))
	refRd_st_83 := gopurs_runtime.AsEffectRef(lessThanRef_44_81)
	refRd_st_83.Mu.Lock()
	refRd_val_83 := refRd_st_83.Val
	refRd_st_83.Mu.Unlock()
	lessThan_45_82 := refRd_val_83
	__local_var_46_84 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_46_84
	var __t86 string
	{
		if __local_var_46_84 {
			__t86 = "Expected: false\x0aActual:   true"
			goto end_branch_86
		}
	}
	{
		__t86 = "Expected: false\x0aActual:   false"
	}
end_branch_86:
	message_47_85 := __t86
	result_48_87 := (__local_var_46_84) != (true)
	_ = result_48_87
	__local_var_49_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_85))
	_ = __local_var_49_88
	var __t91 gopurs_runtime.Value
	if (result_48_87) != (true) {
		__t91 = gopurs_runtime.Apply(__local_var_49_88, gopurs_runtime.Value{})
	} else {
		__t91 = Get_Data_Unit_unit()
	}
	_unused21_50_90 := __t91
	_ = _unused21_50_90
	__ffi_effect_arg_93 := message_47_85
	__ffi_effect_arg_94 := result_48_87
	_unused115_50_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
	_ = _unused115_50_89
	__local_var_51_95 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
	_ = __local_var_51_95
	var __t97 string
	{
		if __local_var_51_95 {
			__t97 = "Expected: false\x0aActual:   true"
			goto end_branch_97
		}
	}
	{
		__t97 = "Expected: false\x0aActual:   false"
	}
end_branch_97:
	message_52_96 := __t97
	result_53_98 := (__local_var_51_95) != (true)
	_ = result_53_98
	__local_var_54_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_96))
	_ = __local_var_54_99
	var __t102 gopurs_runtime.Value
	if (result_53_98) != (true) {
		__t102 = gopurs_runtime.Apply(__local_var_54_99, gopurs_runtime.Value{})
	} else {
		__t102 = Get_Data_Unit_unit()
	}
	_unused21_55_101 := __t102
	_ = _unused21_55_101
	__ffi_effect_arg_104 := message_52_96
	__ffi_effect_arg_105 := result_53_98
	_unused120_55_100 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
	_ = _unused120_55_100
	__local_var_56_106 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_56_106
	var __t108 string
	{
		if __local_var_56_106 {
			__t108 = "Expected: false\x0aActual:   true"
			goto end_branch_108
		}
	}
	{
		__t108 = "Expected: false\x0aActual:   false"
	}
end_branch_108:
	message_57_107 := __t108
	result_58_109 := (__local_var_56_106) != (true)
	_ = result_58_109
	__local_var_59_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_107))
	_ = __local_var_59_110
	var __t112 gopurs_runtime.Value
	if (result_58_109) != (true) {
		__t112 = gopurs_runtime.Apply(__local_var_59_110, gopurs_runtime.Value{})
	} else {
		__t112 = Get_Data_Unit_unit()
	}
	_unused21_60_111 := __t112
	_ = _unused21_60_111
	__ffi_effect_arg_114 := message_57_107
	__ffi_effect_arg_115 := result_58_109
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
}

func Call_Main_checkOrdering__156833608(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkOrdering__156833608(__eta0_0, __eta1_1, __eta2_2)
	})
}

func Exec_Main_checkOrdering__337716003(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta0_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_unused21_8_6 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(1527465420)})
	_ = _unused21_8_6
	__local_var_9_8 := (x_6_2.StrVal()) < (y_7_4.StrVal())
	_ = __local_var_9_8
	var __t10 string
	{
		if __local_var_9_8 {
			__t10 = "Expected: true\x0aActual:   true"
			goto end_branch_10
		}
	}
	{
		__t10 = "Expected: true\x0aActual:   false"
	}
end_branch_10:
	message_10_9 := __t10
	__local_var_11_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_9))
	_ = __local_var_11_11
	var __t14 gopurs_runtime.Value
	if (__local_var_9_8) != (true) {
		__t14 = gopurs_runtime.Apply(__local_var_11_11, gopurs_runtime.Value{})
	} else {
		__t14 = Get_Data_Unit_unit()
	}
	_unused21_12_13 := __t14
	_ = _unused21_12_13
	__ffi_effect_arg_16 := message_10_9
	__ffi_effect_arg_17 := __local_var_9_8
	_unused28_12_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
	_ = _unused28_12_12
	__local_var_13_18 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
	_ = __local_var_13_18
	var __t20 string
	{
		if __local_var_13_18 {
			__t20 = "Expected: true\x0aActual:   true"
			goto end_branch_20
		}
	}
	{
		__t20 = "Expected: true\x0aActual:   false"
	}
end_branch_20:
	message_14_19 := __t20
	__local_var_15_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_19))
	_ = __local_var_15_21
	var __t24 gopurs_runtime.Value
	if (__local_var_13_18) != (true) {
		__t24 = gopurs_runtime.Apply(__local_var_15_21, gopurs_runtime.Value{})
	} else {
		__t24 = Get_Data_Unit_unit()
	}
	_unused21_16_23 := __t24
	_ = _unused21_16_23
	__ffi_effect_arg_26 := message_14_19
	__ffi_effect_arg_27 := __local_var_13_18
	_unused35_16_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
	_ = _unused35_16_22
	__local_var_17_28 := (x_6_2.StrVal()) == (y_7_4.StrVal())
	_ = __local_var_17_28
	var __t30 string
	{
		if __local_var_17_28 {
			__t30 = "Expected: false\x0aActual:   true"
			goto end_branch_30
		}
	}
	{
		__t30 = "Expected: false\x0aActual:   false"
	}
end_branch_30:
	message_18_29 := __t30
	result_19_31 := (__local_var_17_28) != (true)
	_ = result_19_31
	__local_var_20_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_29))
	_ = __local_var_20_32
	var __t35 gopurs_runtime.Value
	if (result_19_31) != (true) {
		__t35 = gopurs_runtime.Apply(__local_var_20_32, gopurs_runtime.Value{})
	} else {
		__t35 = Get_Data_Unit_unit()
	}
	_unused21_21_34 := __t35
	_ = _unused21_21_34
	__ffi_effect_arg_37 := message_18_29
	__ffi_effect_arg_38 := result_19_31
	_unused42_21_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
	_ = _unused42_21_33
	__local_var_22_39 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
	_ = __local_var_22_39
	var __t41 string
	{
		if __local_var_22_39 {
			__t41 = "Expected: true\x0aActual:   true"
			goto end_branch_41
		}
	}
	{
		__t41 = "Expected: true\x0aActual:   false"
	}
end_branch_41:
	message_23_40 := __t41
	__local_var_24_42 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_40))
	_ = __local_var_24_42
	var __t45 gopurs_runtime.Value
	if (__local_var_22_39) != (true) {
		__t45 = gopurs_runtime.Apply(__local_var_24_42, gopurs_runtime.Value{})
	} else {
		__t45 = Get_Data_Unit_unit()
	}
	_unused21_25_44 := __t45
	_ = _unused21_25_44
	__ffi_effect_arg_47 := message_23_40
	__ffi_effect_arg_48 := __local_var_22_39
	_unused49_25_43 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_47, __ffi_effect_arg_48)
	_ = _unused49_25_43
	__local_var_26_49 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
	_ = __local_var_26_49
	var __t51 string
	{
		if __local_var_26_49 {
			__t51 = "Expected: false\x0aActual:   true"
			goto end_branch_51
		}
	}
	{
		__t51 = "Expected: false\x0aActual:   false"
	}
end_branch_51:
	message_27_50 := __t51
	result_28_52 := (__local_var_26_49) != (true)
	_ = result_28_52
	__local_var_29_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_50))
	_ = __local_var_29_53
	var __t56 gopurs_runtime.Value
	if (result_28_52) != (true) {
		__t56 = gopurs_runtime.Apply(__local_var_29_53, gopurs_runtime.Value{})
	} else {
		__t56 = Get_Data_Unit_unit()
	}
	_unused21_30_55 := __t56
	_ = _unused21_30_55
	__ffi_effect_arg_58 := message_27_50
	__ffi_effect_arg_59 := result_28_52
	_unused56_30_54 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_58, __ffi_effect_arg_59)
	_ = _unused56_30_54
	__local_var_31_60 := (x_6_2.StrVal()) > (y_7_4.StrVal())
	_ = __local_var_31_60
	var __t62 string
	{
		if __local_var_31_60 {
			__t62 = "Expected: false\x0aActual:   true"
			goto end_branch_62
		}
	}
	{
		__t62 = "Expected: false\x0aActual:   false"
	}
end_branch_62:
	message_32_61 := __t62
	result_33_63 := (__local_var_31_60) != (true)
	_ = result_33_63
	__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_61))
	_ = __local_var_34_64
	var __t67 gopurs_runtime.Value
	if (result_33_63) != (true) {
		__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
	} else {
		__t67 = Get_Data_Unit_unit()
	}
	_unused21_35_66 := __t67
	_ = _unused21_35_66
	__ffi_effect_arg_69 := message_32_61
	__ffi_effect_arg_70 := result_33_63
	_unused63_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
	_ = _unused63_35_65
	comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
	refRd_st_73.Mu.Lock()
	refRd_val_73 := refRd_st_73.Val
	refRd_st_73.Mu.Unlock()
	comparator_37_72 := refRd_val_73
	_unused77_38_74 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)})
	_ = _unused77_38_74
	partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
	refRd_st_77.Mu.Lock()
	refRd_val_77 := refRd_st_77.Val
	refRd_st_77.Mu.Unlock()
	partial_40_76 := refRd_val_77
	_ = partial_40_76
	_unused90_41_78 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)})
	_ = _unused90_41_78
	_unused95_42_79 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)})
	_ = _unused95_42_79
	_unused100_43_80 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)})
	_ = _unused100_43_80
	lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(__local_var_44 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (__local_var_44.StrVal()))
	}))
	refRd_st_83 := gopurs_runtime.AsEffectRef(lessThanRef_44_81)
	refRd_st_83.Mu.Lock()
	refRd_val_83 := refRd_st_83.Val
	refRd_st_83.Mu.Unlock()
	lessThan_45_82 := refRd_val_83
	__local_var_46_84 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_46_84
	var __t86 string
	{
		if __local_var_46_84 {
			__t86 = "Expected: true\x0aActual:   true"
			goto end_branch_86
		}
	}
	{
		__t86 = "Expected: true\x0aActual:   false"
	}
end_branch_86:
	message_47_85 := __t86
	__local_var_48_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_85))
	_ = __local_var_48_87
	var __t90 gopurs_runtime.Value
	if (__local_var_46_84) != (true) {
		__t90 = gopurs_runtime.Apply(__local_var_48_87, gopurs_runtime.Value{})
	} else {
		__t90 = Get_Data_Unit_unit()
	}
	_unused21_49_89 := __t90
	_ = _unused21_49_89
	__ffi_effect_arg_92 := message_47_85
	__ffi_effect_arg_93 := __local_var_46_84
	_unused115_49_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
	_ = _unused115_49_88
	__local_var_50_94 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
	_ = __local_var_50_94
	var __t96 string
	{
		if __local_var_50_94 {
			__t96 = "Expected: false\x0aActual:   true"
			goto end_branch_96
		}
	}
	{
		__t96 = "Expected: false\x0aActual:   false"
	}
end_branch_96:
	message_51_95 := __t96
	result_52_97 := (__local_var_50_94) != (true)
	_ = result_52_97
	__local_var_53_98 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_95))
	_ = __local_var_53_98
	var __t101 gopurs_runtime.Value
	if (result_52_97) != (true) {
		__t101 = gopurs_runtime.Apply(__local_var_53_98, gopurs_runtime.Value{})
	} else {
		__t101 = Get_Data_Unit_unit()
	}
	_unused21_54_100 := __t101
	_ = _unused21_54_100
	__ffi_effect_arg_103 := message_51_95
	__ffi_effect_arg_104 := result_52_97
	_unused120_54_99 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_103, __ffi_effect_arg_104)
	_ = _unused120_54_99
	__local_var_55_105 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_55_105
	var __t107 string
	{
		if __local_var_55_105 {
			__t107 = "Expected: true\x0aActual:   true"
			goto end_branch_107
		}
	}
	{
		__t107 = "Expected: true\x0aActual:   false"
	}
end_branch_107:
	message_56_106 := __t107
	__local_var_57_108 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_106))
	_ = __local_var_57_108
	var __t110 gopurs_runtime.Value
	if (__local_var_55_105) != (true) {
		__t110 = gopurs_runtime.Apply(__local_var_57_108, gopurs_runtime.Value{})
	} else {
		__t110 = Get_Data_Unit_unit()
	}
	_unused21_58_109 := __t110
	_ = _unused21_58_109
	__ffi_effect_arg_112 := message_56_106
	__ffi_effect_arg_113 := __local_var_55_105
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_112, __ffi_effect_arg_113)
}

func Call_Main_checkOrdering__337716003(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkOrdering__337716003(__eta0_0, __eta1_1, __eta2_2)
	})
}

func Exec_Main_checkOrdering__390735183(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta0_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_unused21_8_6 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(902936544)})
	_ = _unused21_8_6
	__local_var_9_8 := (x_6_2.StrVal()) < (y_7_4.StrVal())
	_ = __local_var_9_8
	var __t10 string
	{
		if __local_var_9_8 {
			__t10 = "Expected: false\x0aActual:   true"
			goto end_branch_10
		}
	}
	{
		__t10 = "Expected: false\x0aActual:   false"
	}
end_branch_10:
	message_10_9 := __t10
	result_11_11 := (__local_var_9_8) != (true)
	_ = result_11_11
	__local_var_12_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_9))
	_ = __local_var_12_12
	var __t15 gopurs_runtime.Value
	if (result_11_11) != (true) {
		__t15 = gopurs_runtime.Apply(__local_var_12_12, gopurs_runtime.Value{})
	} else {
		__t15 = Get_Data_Unit_unit()
	}
	_unused21_13_14 := __t15
	_ = _unused21_13_14
	__ffi_effect_arg_17 := message_10_9
	__ffi_effect_arg_18 := result_11_11
	_unused28_13_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
	_ = _unused28_13_13
	__local_var_14_19 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
	_ = __local_var_14_19
	var __t21 string
	{
		if __local_var_14_19 {
			__t21 = "Expected: true\x0aActual:   true"
			goto end_branch_21
		}
	}
	{
		__t21 = "Expected: true\x0aActual:   false"
	}
end_branch_21:
	message_15_20 := __t21
	__local_var_16_22 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_20))
	_ = __local_var_16_22
	var __t25 gopurs_runtime.Value
	if (__local_var_14_19) != (true) {
		__t25 = gopurs_runtime.Apply(__local_var_16_22, gopurs_runtime.Value{})
	} else {
		__t25 = Get_Data_Unit_unit()
	}
	_unused21_17_24 := __t25
	_ = _unused21_17_24
	__ffi_effect_arg_27 := message_15_20
	__ffi_effect_arg_28 := __local_var_14_19
	_unused35_17_23 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_27, __ffi_effect_arg_28)
	_ = _unused35_17_23
	__local_var_18_29 := (x_6_2.StrVal()) == (y_7_4.StrVal())
	_ = __local_var_18_29
	var __t31 string
	{
		if __local_var_18_29 {
			__t31 = "Expected: true\x0aActual:   true"
			goto end_branch_31
		}
	}
	{
		__t31 = "Expected: true\x0aActual:   false"
	}
end_branch_31:
	message_19_30 := __t31
	__local_var_20_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_30))
	_ = __local_var_20_32
	var __t35 gopurs_runtime.Value
	if (__local_var_18_29) != (true) {
		__t35 = gopurs_runtime.Apply(__local_var_20_32, gopurs_runtime.Value{})
	} else {
		__t35 = Get_Data_Unit_unit()
	}
	_unused21_21_34 := __t35
	_ = _unused21_21_34
	__ffi_effect_arg_37 := message_19_30
	__ffi_effect_arg_38 := __local_var_18_29
	_unused42_21_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
	_ = _unused42_21_33
	__local_var_22_39 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
	_ = __local_var_22_39
	var __t41 string
	{
		if __local_var_22_39 {
			__t41 = "Expected: false\x0aActual:   true"
			goto end_branch_41
		}
	}
	{
		__t41 = "Expected: false\x0aActual:   false"
	}
end_branch_41:
	message_23_40 := __t41
	result_24_42 := (__local_var_22_39) != (true)
	_ = result_24_42
	__local_var_25_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_40))
	_ = __local_var_25_43
	var __t46 gopurs_runtime.Value
	if (result_24_42) != (true) {
		__t46 = gopurs_runtime.Apply(__local_var_25_43, gopurs_runtime.Value{})
	} else {
		__t46 = Get_Data_Unit_unit()
	}
	_unused21_26_45 := __t46
	_ = _unused21_26_45
	__ffi_effect_arg_48 := message_23_40
	__ffi_effect_arg_49 := result_24_42
	_unused49_26_44 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_48, __ffi_effect_arg_49)
	_ = _unused49_26_44
	__local_var_27_50 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
	_ = __local_var_27_50
	var __t52 string
	{
		if __local_var_27_50 {
			__t52 = "Expected: true\x0aActual:   true"
			goto end_branch_52
		}
	}
	{
		__t52 = "Expected: true\x0aActual:   false"
	}
end_branch_52:
	message_28_51 := __t52
	__local_var_29_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_51))
	_ = __local_var_29_53
	var __t56 gopurs_runtime.Value
	if (__local_var_27_50) != (true) {
		__t56 = gopurs_runtime.Apply(__local_var_29_53, gopurs_runtime.Value{})
	} else {
		__t56 = Get_Data_Unit_unit()
	}
	_unused21_30_55 := __t56
	_ = _unused21_30_55
	__ffi_effect_arg_58 := message_28_51
	__ffi_effect_arg_59 := __local_var_27_50
	_unused56_30_54 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_58, __ffi_effect_arg_59)
	_ = _unused56_30_54
	__local_var_31_60 := (x_6_2.StrVal()) > (y_7_4.StrVal())
	_ = __local_var_31_60
	var __t62 string
	{
		if __local_var_31_60 {
			__t62 = "Expected: false\x0aActual:   true"
			goto end_branch_62
		}
	}
	{
		__t62 = "Expected: false\x0aActual:   false"
	}
end_branch_62:
	message_32_61 := __t62
	result_33_63 := (__local_var_31_60) != (true)
	_ = result_33_63
	__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_61))
	_ = __local_var_34_64
	var __t67 gopurs_runtime.Value
	if (result_33_63) != (true) {
		__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
	} else {
		__t67 = Get_Data_Unit_unit()
	}
	_unused21_35_66 := __t67
	_ = _unused21_35_66
	__ffi_effect_arg_69 := message_32_61
	__ffi_effect_arg_70 := result_33_63
	_unused63_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
	_ = _unused63_35_65
	comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
	refRd_st_73.Mu.Lock()
	refRd_val_73 := refRd_st_73.Val
	refRd_st_73.Mu.Unlock()
	comparator_37_72 := refRd_val_73
	_unused77_38_74 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)})
	_ = _unused77_38_74
	partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
	refRd_st_77.Mu.Lock()
	refRd_val_77 := refRd_st_77.Val
	refRd_st_77.Mu.Unlock()
	partial_40_76 := refRd_val_77
	_ = partial_40_76
	_unused90_41_78 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)})
	_ = _unused90_41_78
	_unused95_42_79 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)})
	_ = _unused95_42_79
	_unused100_43_80 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)})
	_ = _unused100_43_80
	lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(__local_var_44 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (__local_var_44.StrVal()))
	}))
	refRd_st_83 := gopurs_runtime.AsEffectRef(lessThanRef_44_81)
	refRd_st_83.Mu.Lock()
	refRd_val_83 := refRd_st_83.Val
	refRd_st_83.Mu.Unlock()
	lessThan_45_82 := refRd_val_83
	__local_var_46_84 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_46_84
	var __t86 string
	{
		if __local_var_46_84 {
			__t86 = "Expected: false\x0aActual:   true"
			goto end_branch_86
		}
	}
	{
		__t86 = "Expected: false\x0aActual:   false"
	}
end_branch_86:
	message_47_85 := __t86
	result_48_87 := (__local_var_46_84) != (true)
	_ = result_48_87
	__local_var_49_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_85))
	_ = __local_var_49_88
	var __t91 gopurs_runtime.Value
	if (result_48_87) != (true) {
		__t91 = gopurs_runtime.Apply(__local_var_49_88, gopurs_runtime.Value{})
	} else {
		__t91 = Get_Data_Unit_unit()
	}
	_unused21_50_90 := __t91
	_ = _unused21_50_90
	__ffi_effect_arg_93 := message_47_85
	__ffi_effect_arg_94 := result_48_87
	_unused115_50_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
	_ = _unused115_50_89
	__local_var_51_95 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
	_ = __local_var_51_95
	var __t97 string
	{
		if __local_var_51_95 {
			__t97 = "Expected: false\x0aActual:   true"
			goto end_branch_97
		}
	}
	{
		__t97 = "Expected: false\x0aActual:   false"
	}
end_branch_97:
	message_52_96 := __t97
	result_53_98 := (__local_var_51_95) != (true)
	_ = result_53_98
	__local_var_54_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_96))
	_ = __local_var_54_99
	var __t102 gopurs_runtime.Value
	if (result_53_98) != (true) {
		__t102 = gopurs_runtime.Apply(__local_var_54_99, gopurs_runtime.Value{})
	} else {
		__t102 = Get_Data_Unit_unit()
	}
	_unused21_55_101 := __t102
	_ = _unused21_55_101
	__ffi_effect_arg_104 := message_52_96
	__ffi_effect_arg_105 := result_53_98
	_unused120_55_100 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
	_ = _unused120_55_100
	__local_var_56_106 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_56_106
	var __t108 string
	{
		if __local_var_56_106 {
			__t108 = "Expected: false\x0aActual:   true"
			goto end_branch_108
		}
	}
	{
		__t108 = "Expected: false\x0aActual:   false"
	}
end_branch_108:
	message_57_107 := __t108
	result_58_109 := (__local_var_56_106) != (true)
	_ = result_58_109
	__local_var_59_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_107))
	_ = __local_var_59_110
	var __t112 gopurs_runtime.Value
	if (result_58_109) != (true) {
		__t112 = gopurs_runtime.Apply(__local_var_59_110, gopurs_runtime.Value{})
	} else {
		__t112 = Get_Data_Unit_unit()
	}
	_unused21_60_111 := __t112
	_ = _unused21_60_111
	__ffi_effect_arg_114 := message_57_107
	__ffi_effect_arg_115 := result_58_109
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
}

func Call_Main_checkOrdering__390735183(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkOrdering__390735183(__eta0_0, __eta1_1, __eta2_2)
	})
}

func Exec_Main_checkOrdering__311727631(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta0_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_unused21_8_6 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(902936544)})
	_ = _unused21_8_6
	__local_var_9_8 := (x_6_2.StrVal()) < (y_7_4.StrVal())
	_ = __local_var_9_8
	var __t10 string
	{
		if __local_var_9_8 {
			__t10 = "Expected: false\x0aActual:   true"
			goto end_branch_10
		}
	}
	{
		__t10 = "Expected: false\x0aActual:   false"
	}
end_branch_10:
	message_10_9 := __t10
	result_11_11 := (__local_var_9_8) != (true)
	_ = result_11_11
	__local_var_12_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_9))
	_ = __local_var_12_12
	var __t15 gopurs_runtime.Value
	if (result_11_11) != (true) {
		__t15 = gopurs_runtime.Apply(__local_var_12_12, gopurs_runtime.Value{})
	} else {
		__t15 = Get_Data_Unit_unit()
	}
	_unused21_13_14 := __t15
	_ = _unused21_13_14
	__ffi_effect_arg_17 := message_10_9
	__ffi_effect_arg_18 := result_11_11
	_unused28_13_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
	_ = _unused28_13_13
	__local_var_14_19 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
	_ = __local_var_14_19
	var __t21 string
	{
		if __local_var_14_19 {
			__t21 = "Expected: true\x0aActual:   true"
			goto end_branch_21
		}
	}
	{
		__t21 = "Expected: true\x0aActual:   false"
	}
end_branch_21:
	message_15_20 := __t21
	__local_var_16_22 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_20))
	_ = __local_var_16_22
	var __t25 gopurs_runtime.Value
	if (__local_var_14_19) != (true) {
		__t25 = gopurs_runtime.Apply(__local_var_16_22, gopurs_runtime.Value{})
	} else {
		__t25 = Get_Data_Unit_unit()
	}
	_unused21_17_24 := __t25
	_ = _unused21_17_24
	__ffi_effect_arg_27 := message_15_20
	__ffi_effect_arg_28 := __local_var_14_19
	_unused35_17_23 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_27, __ffi_effect_arg_28)
	_ = _unused35_17_23
	__local_var_18_29 := (x_6_2.StrVal()) == (y_7_4.StrVal())
	_ = __local_var_18_29
	var __t31 string
	{
		if __local_var_18_29 {
			__t31 = "Expected: true\x0aActual:   true"
			goto end_branch_31
		}
	}
	{
		__t31 = "Expected: true\x0aActual:   false"
	}
end_branch_31:
	message_19_30 := __t31
	__local_var_20_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_30))
	_ = __local_var_20_32
	var __t35 gopurs_runtime.Value
	if (__local_var_18_29) != (true) {
		__t35 = gopurs_runtime.Apply(__local_var_20_32, gopurs_runtime.Value{})
	} else {
		__t35 = Get_Data_Unit_unit()
	}
	_unused21_21_34 := __t35
	_ = _unused21_21_34
	__ffi_effect_arg_37 := message_19_30
	__ffi_effect_arg_38 := __local_var_18_29
	_unused42_21_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
	_ = _unused42_21_33
	__local_var_22_39 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
	_ = __local_var_22_39
	var __t41 string
	{
		if __local_var_22_39 {
			__t41 = "Expected: false\x0aActual:   true"
			goto end_branch_41
		}
	}
	{
		__t41 = "Expected: false\x0aActual:   false"
	}
end_branch_41:
	message_23_40 := __t41
	result_24_42 := (__local_var_22_39) != (true)
	_ = result_24_42
	__local_var_25_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_40))
	_ = __local_var_25_43
	var __t46 gopurs_runtime.Value
	if (result_24_42) != (true) {
		__t46 = gopurs_runtime.Apply(__local_var_25_43, gopurs_runtime.Value{})
	} else {
		__t46 = Get_Data_Unit_unit()
	}
	_unused21_26_45 := __t46
	_ = _unused21_26_45
	__ffi_effect_arg_48 := message_23_40
	__ffi_effect_arg_49 := result_24_42
	_unused49_26_44 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_48, __ffi_effect_arg_49)
	_ = _unused49_26_44
	__local_var_27_50 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
	_ = __local_var_27_50
	var __t52 string
	{
		if __local_var_27_50 {
			__t52 = "Expected: true\x0aActual:   true"
			goto end_branch_52
		}
	}
	{
		__t52 = "Expected: true\x0aActual:   false"
	}
end_branch_52:
	message_28_51 := __t52
	__local_var_29_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_51))
	_ = __local_var_29_53
	var __t56 gopurs_runtime.Value
	if (__local_var_27_50) != (true) {
		__t56 = gopurs_runtime.Apply(__local_var_29_53, gopurs_runtime.Value{})
	} else {
		__t56 = Get_Data_Unit_unit()
	}
	_unused21_30_55 := __t56
	_ = _unused21_30_55
	__ffi_effect_arg_58 := message_28_51
	__ffi_effect_arg_59 := __local_var_27_50
	_unused56_30_54 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_58, __ffi_effect_arg_59)
	_ = _unused56_30_54
	__local_var_31_60 := (x_6_2.StrVal()) > (y_7_4.StrVal())
	_ = __local_var_31_60
	var __t62 string
	{
		if __local_var_31_60 {
			__t62 = "Expected: false\x0aActual:   true"
			goto end_branch_62
		}
	}
	{
		__t62 = "Expected: false\x0aActual:   false"
	}
end_branch_62:
	message_32_61 := __t62
	result_33_63 := (__local_var_31_60) != (true)
	_ = result_33_63
	__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_61))
	_ = __local_var_34_64
	var __t67 gopurs_runtime.Value
	if (result_33_63) != (true) {
		__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
	} else {
		__t67 = Get_Data_Unit_unit()
	}
	_unused21_35_66 := __t67
	_ = _unused21_35_66
	__ffi_effect_arg_69 := message_32_61
	__ffi_effect_arg_70 := result_33_63
	_unused63_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
	_ = _unused63_35_65
	comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
	refRd_st_73.Mu.Lock()
	refRd_val_73 := refRd_st_73.Val
	refRd_st_73.Mu.Unlock()
	comparator_37_72 := refRd_val_73
	_unused77_38_74 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)})
	_ = _unused77_38_74
	partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
	refRd_st_77.Mu.Lock()
	refRd_val_77 := refRd_st_77.Val
	refRd_st_77.Mu.Unlock()
	partial_40_76 := refRd_val_77
	_ = partial_40_76
	_unused90_41_78 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)})
	_ = _unused90_41_78
	_unused95_42_79 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)})
	_ = _unused95_42_79
	_unused100_43_80 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)})
	_ = _unused100_43_80
	lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(__local_var_44 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (__local_var_44.StrVal()))
	}))
	refRd_st_83 := gopurs_runtime.AsEffectRef(lessThanRef_44_81)
	refRd_st_83.Mu.Lock()
	refRd_val_83 := refRd_st_83.Val
	refRd_st_83.Mu.Unlock()
	lessThan_45_82 := refRd_val_83
	__local_var_46_84 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_46_84
	var __t86 string
	{
		if __local_var_46_84 {
			__t86 = "Expected: false\x0aActual:   true"
			goto end_branch_86
		}
	}
	{
		__t86 = "Expected: false\x0aActual:   false"
	}
end_branch_86:
	message_47_85 := __t86
	result_48_87 := (__local_var_46_84) != (true)
	_ = result_48_87
	__local_var_49_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_85))
	_ = __local_var_49_88
	var __t91 gopurs_runtime.Value
	if (result_48_87) != (true) {
		__t91 = gopurs_runtime.Apply(__local_var_49_88, gopurs_runtime.Value{})
	} else {
		__t91 = Get_Data_Unit_unit()
	}
	_unused21_50_90 := __t91
	_ = _unused21_50_90
	__ffi_effect_arg_93 := message_47_85
	__ffi_effect_arg_94 := result_48_87
	_unused115_50_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
	_ = _unused115_50_89
	__local_var_51_95 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
	_ = __local_var_51_95
	var __t97 string
	{
		if __local_var_51_95 {
			__t97 = "Expected: false\x0aActual:   true"
			goto end_branch_97
		}
	}
	{
		__t97 = "Expected: false\x0aActual:   false"
	}
end_branch_97:
	message_52_96 := __t97
	result_53_98 := (__local_var_51_95) != (true)
	_ = result_53_98
	__local_var_54_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_96))
	_ = __local_var_54_99
	var __t102 gopurs_runtime.Value
	if (result_53_98) != (true) {
		__t102 = gopurs_runtime.Apply(__local_var_54_99, gopurs_runtime.Value{})
	} else {
		__t102 = Get_Data_Unit_unit()
	}
	_unused21_55_101 := __t102
	_ = _unused21_55_101
	__ffi_effect_arg_104 := message_52_96
	__ffi_effect_arg_105 := result_53_98
	_unused120_55_100 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
	_ = _unused120_55_100
	__local_var_56_106 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_56_106
	var __t108 string
	{
		if __local_var_56_106 {
			__t108 = "Expected: false\x0aActual:   true"
			goto end_branch_108
		}
	}
	{
		__t108 = "Expected: false\x0aActual:   false"
	}
end_branch_108:
	message_57_107 := __t108
	result_58_109 := (__local_var_56_106) != (true)
	_ = result_58_109
	__local_var_59_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_107))
	_ = __local_var_59_110
	var __t112 gopurs_runtime.Value
	if (result_58_109) != (true) {
		__t112 = gopurs_runtime.Apply(__local_var_59_110, gopurs_runtime.Value{})
	} else {
		__t112 = Get_Data_Unit_unit()
	}
	_unused21_60_111 := __t112
	_ = _unused21_60_111
	__ffi_effect_arg_114 := message_57_107
	__ffi_effect_arg_115 := result_58_109
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
}

func Call_Main_checkOrdering__311727631(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkOrdering__311727631(__eta0_0, __eta1_1, __eta2_2)
	})
}

func Exec_Main_checkOrdering__1380916360(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta0_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_unused21_8_6 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(380165415)})
	_ = _unused21_8_6
	__local_var_9_8 := (x_6_2.StrVal()) < (y_7_4.StrVal())
	_ = __local_var_9_8
	var __t10 string
	{
		if __local_var_9_8 {
			__t10 = "Expected: false\x0aActual:   true"
			goto end_branch_10
		}
	}
	{
		__t10 = "Expected: false\x0aActual:   false"
	}
end_branch_10:
	message_10_9 := __t10
	result_11_11 := (__local_var_9_8) != (true)
	_ = result_11_11
	__local_var_12_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_9))
	_ = __local_var_12_12
	var __t15 gopurs_runtime.Value
	if (result_11_11) != (true) {
		__t15 = gopurs_runtime.Apply(__local_var_12_12, gopurs_runtime.Value{})
	} else {
		__t15 = Get_Data_Unit_unit()
	}
	_unused21_13_14 := __t15
	_ = _unused21_13_14
	__ffi_effect_arg_17 := message_10_9
	__ffi_effect_arg_18 := result_11_11
	_unused28_13_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
	_ = _unused28_13_13
	__local_var_14_19 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
	_ = __local_var_14_19
	var __t21 string
	{
		if __local_var_14_19 {
			__t21 = "Expected: false\x0aActual:   true"
			goto end_branch_21
		}
	}
	{
		__t21 = "Expected: false\x0aActual:   false"
	}
end_branch_21:
	message_15_20 := __t21
	result_16_22 := (__local_var_14_19) != (true)
	_ = result_16_22
	__local_var_17_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_20))
	_ = __local_var_17_23
	var __t26 gopurs_runtime.Value
	if (result_16_22) != (true) {
		__t26 = gopurs_runtime.Apply(__local_var_17_23, gopurs_runtime.Value{})
	} else {
		__t26 = Get_Data_Unit_unit()
	}
	_unused21_18_25 := __t26
	_ = _unused21_18_25
	__ffi_effect_arg_28 := message_15_20
	__ffi_effect_arg_29 := result_16_22
	_unused35_18_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
	_ = _unused35_18_24
	__local_var_19_30 := (x_6_2.StrVal()) == (y_7_4.StrVal())
	_ = __local_var_19_30
	var __t32 string
	{
		if __local_var_19_30 {
			__t32 = "Expected: false\x0aActual:   true"
			goto end_branch_32
		}
	}
	{
		__t32 = "Expected: false\x0aActual:   false"
	}
end_branch_32:
	message_20_31 := __t32
	result_21_33 := (__local_var_19_30) != (true)
	_ = result_21_33
	__local_var_22_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_31))
	_ = __local_var_22_34
	var __t37 gopurs_runtime.Value
	if (result_21_33) != (true) {
		__t37 = gopurs_runtime.Apply(__local_var_22_34, gopurs_runtime.Value{})
	} else {
		__t37 = Get_Data_Unit_unit()
	}
	_unused21_23_36 := __t37
	_ = _unused21_23_36
	__ffi_effect_arg_39 := message_20_31
	__ffi_effect_arg_40 := result_21_33
	_unused42_23_35 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_39, __ffi_effect_arg_40)
	_ = _unused42_23_35
	__local_var_24_41 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
	_ = __local_var_24_41
	var __t43 string
	{
		if __local_var_24_41 {
			__t43 = "Expected: true\x0aActual:   true"
			goto end_branch_43
		}
	}
	{
		__t43 = "Expected: true\x0aActual:   false"
	}
end_branch_43:
	message_25_42 := __t43
	__local_var_26_44 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_42))
	_ = __local_var_26_44
	var __t47 gopurs_runtime.Value
	if (__local_var_24_41) != (true) {
		__t47 = gopurs_runtime.Apply(__local_var_26_44, gopurs_runtime.Value{})
	} else {
		__t47 = Get_Data_Unit_unit()
	}
	_unused21_27_46 := __t47
	_ = _unused21_27_46
	__ffi_effect_arg_49 := message_25_42
	__ffi_effect_arg_50 := __local_var_24_41
	_unused49_27_45 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_49, __ffi_effect_arg_50)
	_ = _unused49_27_45
	__local_var_28_51 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
	_ = __local_var_28_51
	var __t53 string
	{
		if __local_var_28_51 {
			__t53 = "Expected: true\x0aActual:   true"
			goto end_branch_53
		}
	}
	{
		__t53 = "Expected: true\x0aActual:   false"
	}
end_branch_53:
	message_29_52 := __t53
	__local_var_30_54 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_52))
	_ = __local_var_30_54
	var __t57 gopurs_runtime.Value
	if (__local_var_28_51) != (true) {
		__t57 = gopurs_runtime.Apply(__local_var_30_54, gopurs_runtime.Value{})
	} else {
		__t57 = Get_Data_Unit_unit()
	}
	_unused21_31_56 := __t57
	_ = _unused21_31_56
	__ffi_effect_arg_59 := message_29_52
	__ffi_effect_arg_60 := __local_var_28_51
	_unused56_31_55 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_59, __ffi_effect_arg_60)
	_ = _unused56_31_55
	__local_var_32_61 := (x_6_2.StrVal()) > (y_7_4.StrVal())
	_ = __local_var_32_61
	var __t63 string
	{
		if __local_var_32_61 {
			__t63 = "Expected: true\x0aActual:   true"
			goto end_branch_63
		}
	}
	{
		__t63 = "Expected: true\x0aActual:   false"
	}
end_branch_63:
	message_33_62 := __t63
	__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_62))
	_ = __local_var_34_64
	var __t67 gopurs_runtime.Value
	if (__local_var_32_61) != (true) {
		__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
	} else {
		__t67 = Get_Data_Unit_unit()
	}
	_unused21_35_66 := __t67
	_ = _unused21_35_66
	__ffi_effect_arg_69 := message_33_62
	__ffi_effect_arg_70 := __local_var_32_61
	_unused63_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
	_ = _unused63_35_65
	comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
	refRd_st_73.Mu.Lock()
	refRd_val_73 := refRd_st_73.Val
	refRd_st_73.Mu.Unlock()
	comparator_37_72 := refRd_val_73
	_unused77_38_74 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)})
	_ = _unused77_38_74
	partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
	refRd_st_77.Mu.Lock()
	refRd_val_77 := refRd_st_77.Val
	refRd_st_77.Mu.Unlock()
	partial_40_76 := refRd_val_77
	_ = partial_40_76
	_unused90_41_78 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)})
	_ = _unused90_41_78
	_unused95_42_79 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)})
	_ = _unused95_42_79
	_unused100_43_80 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)})
	_ = _unused100_43_80
	lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(__local_var_44 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (__local_var_44.StrVal()))
	}))
	refRd_st_83 := gopurs_runtime.AsEffectRef(lessThanRef_44_81)
	refRd_st_83.Mu.Lock()
	refRd_val_83 := refRd_st_83.Val
	refRd_st_83.Mu.Unlock()
	lessThan_45_82 := refRd_val_83
	__local_var_46_84 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_46_84
	var __t86 string
	{
		if __local_var_46_84 {
			__t86 = "Expected: false\x0aActual:   true"
			goto end_branch_86
		}
	}
	{
		__t86 = "Expected: false\x0aActual:   false"
	}
end_branch_86:
	message_47_85 := __t86
	result_48_87 := (__local_var_46_84) != (true)
	_ = result_48_87
	__local_var_49_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_85))
	_ = __local_var_49_88
	var __t91 gopurs_runtime.Value
	if (result_48_87) != (true) {
		__t91 = gopurs_runtime.Apply(__local_var_49_88, gopurs_runtime.Value{})
	} else {
		__t91 = Get_Data_Unit_unit()
	}
	_unused21_50_90 := __t91
	_ = _unused21_50_90
	__ffi_effect_arg_93 := message_47_85
	__ffi_effect_arg_94 := result_48_87
	_unused115_50_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
	_ = _unused115_50_89
	__local_var_51_95 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
	_ = __local_var_51_95
	var __t97 string
	{
		if __local_var_51_95 {
			__t97 = "Expected: false\x0aActual:   true"
			goto end_branch_97
		}
	}
	{
		__t97 = "Expected: false\x0aActual:   false"
	}
end_branch_97:
	message_52_96 := __t97
	result_53_98 := (__local_var_51_95) != (true)
	_ = result_53_98
	__local_var_54_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_96))
	_ = __local_var_54_99
	var __t102 gopurs_runtime.Value
	if (result_53_98) != (true) {
		__t102 = gopurs_runtime.Apply(__local_var_54_99, gopurs_runtime.Value{})
	} else {
		__t102 = Get_Data_Unit_unit()
	}
	_unused21_55_101 := __t102
	_ = _unused21_55_101
	__ffi_effect_arg_104 := message_52_96
	__ffi_effect_arg_105 := result_53_98
	_unused120_55_100 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
	_ = _unused120_55_100
	__local_var_56_106 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_56_106
	var __t108 string
	{
		if __local_var_56_106 {
			__t108 = "Expected: false\x0aActual:   true"
			goto end_branch_108
		}
	}
	{
		__t108 = "Expected: false\x0aActual:   false"
	}
end_branch_108:
	message_57_107 := __t108
	result_58_109 := (__local_var_56_106) != (true)
	_ = result_58_109
	__local_var_59_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_107))
	_ = __local_var_59_110
	var __t112 gopurs_runtime.Value
	if (result_58_109) != (true) {
		__t112 = gopurs_runtime.Apply(__local_var_59_110, gopurs_runtime.Value{})
	} else {
		__t112 = Get_Data_Unit_unit()
	}
	_unused21_60_111 := __t112
	_ = _unused21_60_111
	__ffi_effect_arg_114 := message_57_107
	__ffi_effect_arg_115 := result_58_109
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
}

func Call_Main_checkOrdering__1380916360(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkOrdering__1380916360(__eta0_0, __eta1_1, __eta2_2)
	})
}

func Exec_Main_checkOrdering__4136366307(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta0_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_unused21_8_6 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(1527465420)})
	_ = _unused21_8_6
	__local_var_9_8 := (x_6_2.StrVal()) < (y_7_4.StrVal())
	_ = __local_var_9_8
	var __t10 string
	{
		if __local_var_9_8 {
			__t10 = "Expected: true\x0aActual:   true"
			goto end_branch_10
		}
	}
	{
		__t10 = "Expected: true\x0aActual:   false"
	}
end_branch_10:
	message_10_9 := __t10
	__local_var_11_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_9))
	_ = __local_var_11_11
	var __t14 gopurs_runtime.Value
	if (__local_var_9_8) != (true) {
		__t14 = gopurs_runtime.Apply(__local_var_11_11, gopurs_runtime.Value{})
	} else {
		__t14 = Get_Data_Unit_unit()
	}
	_unused21_12_13 := __t14
	_ = _unused21_12_13
	__ffi_effect_arg_16 := message_10_9
	__ffi_effect_arg_17 := __local_var_9_8
	_unused28_12_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
	_ = _unused28_12_12
	__local_var_13_18 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
	_ = __local_var_13_18
	var __t20 string
	{
		if __local_var_13_18 {
			__t20 = "Expected: true\x0aActual:   true"
			goto end_branch_20
		}
	}
	{
		__t20 = "Expected: true\x0aActual:   false"
	}
end_branch_20:
	message_14_19 := __t20
	__local_var_15_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_19))
	_ = __local_var_15_21
	var __t24 gopurs_runtime.Value
	if (__local_var_13_18) != (true) {
		__t24 = gopurs_runtime.Apply(__local_var_15_21, gopurs_runtime.Value{})
	} else {
		__t24 = Get_Data_Unit_unit()
	}
	_unused21_16_23 := __t24
	_ = _unused21_16_23
	__ffi_effect_arg_26 := message_14_19
	__ffi_effect_arg_27 := __local_var_13_18
	_unused35_16_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
	_ = _unused35_16_22
	__local_var_17_28 := (x_6_2.StrVal()) == (y_7_4.StrVal())
	_ = __local_var_17_28
	var __t30 string
	{
		if __local_var_17_28 {
			__t30 = "Expected: false\x0aActual:   true"
			goto end_branch_30
		}
	}
	{
		__t30 = "Expected: false\x0aActual:   false"
	}
end_branch_30:
	message_18_29 := __t30
	result_19_31 := (__local_var_17_28) != (true)
	_ = result_19_31
	__local_var_20_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_29))
	_ = __local_var_20_32
	var __t35 gopurs_runtime.Value
	if (result_19_31) != (true) {
		__t35 = gopurs_runtime.Apply(__local_var_20_32, gopurs_runtime.Value{})
	} else {
		__t35 = Get_Data_Unit_unit()
	}
	_unused21_21_34 := __t35
	_ = _unused21_21_34
	__ffi_effect_arg_37 := message_18_29
	__ffi_effect_arg_38 := result_19_31
	_unused42_21_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
	_ = _unused42_21_33
	__local_var_22_39 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
	_ = __local_var_22_39
	var __t41 string
	{
		if __local_var_22_39 {
			__t41 = "Expected: true\x0aActual:   true"
			goto end_branch_41
		}
	}
	{
		__t41 = "Expected: true\x0aActual:   false"
	}
end_branch_41:
	message_23_40 := __t41
	__local_var_24_42 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_40))
	_ = __local_var_24_42
	var __t45 gopurs_runtime.Value
	if (__local_var_22_39) != (true) {
		__t45 = gopurs_runtime.Apply(__local_var_24_42, gopurs_runtime.Value{})
	} else {
		__t45 = Get_Data_Unit_unit()
	}
	_unused21_25_44 := __t45
	_ = _unused21_25_44
	__ffi_effect_arg_47 := message_23_40
	__ffi_effect_arg_48 := __local_var_22_39
	_unused49_25_43 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_47, __ffi_effect_arg_48)
	_ = _unused49_25_43
	__local_var_26_49 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
	_ = __local_var_26_49
	var __t51 string
	{
		if __local_var_26_49 {
			__t51 = "Expected: false\x0aActual:   true"
			goto end_branch_51
		}
	}
	{
		__t51 = "Expected: false\x0aActual:   false"
	}
end_branch_51:
	message_27_50 := __t51
	result_28_52 := (__local_var_26_49) != (true)
	_ = result_28_52
	__local_var_29_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_50))
	_ = __local_var_29_53
	var __t56 gopurs_runtime.Value
	if (result_28_52) != (true) {
		__t56 = gopurs_runtime.Apply(__local_var_29_53, gopurs_runtime.Value{})
	} else {
		__t56 = Get_Data_Unit_unit()
	}
	_unused21_30_55 := __t56
	_ = _unused21_30_55
	__ffi_effect_arg_58 := message_27_50
	__ffi_effect_arg_59 := result_28_52
	_unused56_30_54 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_58, __ffi_effect_arg_59)
	_ = _unused56_30_54
	__local_var_31_60 := (x_6_2.StrVal()) > (y_7_4.StrVal())
	_ = __local_var_31_60
	var __t62 string
	{
		if __local_var_31_60 {
			__t62 = "Expected: false\x0aActual:   true"
			goto end_branch_62
		}
	}
	{
		__t62 = "Expected: false\x0aActual:   false"
	}
end_branch_62:
	message_32_61 := __t62
	result_33_63 := (__local_var_31_60) != (true)
	_ = result_33_63
	__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_61))
	_ = __local_var_34_64
	var __t67 gopurs_runtime.Value
	if (result_33_63) != (true) {
		__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
	} else {
		__t67 = Get_Data_Unit_unit()
	}
	_unused21_35_66 := __t67
	_ = _unused21_35_66
	__ffi_effect_arg_69 := message_32_61
	__ffi_effect_arg_70 := result_33_63
	_unused63_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
	_ = _unused63_35_65
	comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
	refRd_st_73.Mu.Lock()
	refRd_val_73 := refRd_st_73.Val
	refRd_st_73.Mu.Unlock()
	comparator_37_72 := refRd_val_73
	_unused77_38_74 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)})
	_ = _unused77_38_74
	partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
	refRd_st_77.Mu.Lock()
	refRd_val_77 := refRd_st_77.Val
	refRd_st_77.Mu.Unlock()
	partial_40_76 := refRd_val_77
	_ = partial_40_76
	_unused90_41_78 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)})
	_ = _unused90_41_78
	_unused95_42_79 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)})
	_ = _unused95_42_79
	_unused100_43_80 := Exec_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)})
	_ = _unused100_43_80
	lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(__local_var_44 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (__local_var_44.StrVal()))
	}))
	refRd_st_83 := gopurs_runtime.AsEffectRef(lessThanRef_44_81)
	refRd_st_83.Mu.Lock()
	refRd_val_83 := refRd_st_83.Val
	refRd_st_83.Mu.Unlock()
	lessThan_45_82 := refRd_val_83
	__local_var_46_84 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_46_84
	var __t86 string
	{
		if __local_var_46_84 {
			__t86 = "Expected: true\x0aActual:   true"
			goto end_branch_86
		}
	}
	{
		__t86 = "Expected: true\x0aActual:   false"
	}
end_branch_86:
	message_47_85 := __t86
	__local_var_48_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_85))
	_ = __local_var_48_87
	var __t90 gopurs_runtime.Value
	if (__local_var_46_84) != (true) {
		__t90 = gopurs_runtime.Apply(__local_var_48_87, gopurs_runtime.Value{})
	} else {
		__t90 = Get_Data_Unit_unit()
	}
	_unused21_49_89 := __t90
	_ = _unused21_49_89
	__ffi_effect_arg_92 := message_47_85
	__ffi_effect_arg_93 := __local_var_46_84
	_unused115_49_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
	_ = _unused115_49_88
	__local_var_50_94 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
	_ = __local_var_50_94
	var __t96 string
	{
		if __local_var_50_94 {
			__t96 = "Expected: false\x0aActual:   true"
			goto end_branch_96
		}
	}
	{
		__t96 = "Expected: false\x0aActual:   false"
	}
end_branch_96:
	message_51_95 := __t96
	result_52_97 := (__local_var_50_94) != (true)
	_ = result_52_97
	__local_var_53_98 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_95))
	_ = __local_var_53_98
	var __t101 gopurs_runtime.Value
	if (result_52_97) != (true) {
		__t101 = gopurs_runtime.Apply(__local_var_53_98, gopurs_runtime.Value{})
	} else {
		__t101 = Get_Data_Unit_unit()
	}
	_unused21_54_100 := __t101
	_ = _unused21_54_100
	__ffi_effect_arg_103 := message_51_95
	__ffi_effect_arg_104 := result_52_97
	_unused120_54_99 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_103, __ffi_effect_arg_104)
	_ = _unused120_54_99
	__local_var_55_105 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
	_ = __local_var_55_105
	var __t107 string
	{
		if __local_var_55_105 {
			__t107 = "Expected: true\x0aActual:   true"
			goto end_branch_107
		}
	}
	{
		__t107 = "Expected: true\x0aActual:   false"
	}
end_branch_107:
	message_56_106 := __t107
	__local_var_57_108 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_106))
	_ = __local_var_57_108
	var __t110 gopurs_runtime.Value
	if (__local_var_55_105) != (true) {
		__t110 = gopurs_runtime.Apply(__local_var_57_108, gopurs_runtime.Value{})
	} else {
		__t110 = Get_Data_Unit_unit()
	}
	_unused21_58_109 := __t110
	_ = _unused21_58_109
	__ffi_effect_arg_112 := message_56_106
	__ffi_effect_arg_113 := __local_var_55_105
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_112, __ffi_effect_arg_113)
}

func Call_Main_checkOrdering__4136366307(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkOrdering__4136366307(__eta0_0, __eta1_1, __eta2_2)
	})
}
