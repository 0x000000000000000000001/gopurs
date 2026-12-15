package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_268117838 = struct {
	P_actual   uint32
	P_expected uint32
}

func Get_Main_checkOrdering() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box))
	})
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
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply(Call_Main_checkOrdering__4136366307("a", "b", uint32(1527465420)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply(Call_Main_checkOrdering__311727631("é", "é", uint32(902936544)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply(Call_Main_checkOrdering__1380916360("Ā", "ÿ", uint32(380165415)), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply(Call_Main_checkOrdering__4136366307("ÿ", "Ā", uint32(1527465420)), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply(Call_Main_checkOrdering__337716003("a", "b", uint32(1527465420)), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply(Call_Main_checkOrdering__390735183("é", "é", uint32(902936544)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := gopurs_runtime.Apply(Call_Main_checkOrdering__156833608("éa", "é", uint32(380165415)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		_dollar___unused_14_14 := gopurs_runtime.Apply(Call_Main_checkOrdering__337716003("é", "éa", uint32(1527465420)), gopurs_runtime.Value{})
		_ = _dollar___unused_14_14
		_dollar___unused_15_15 := gopurs_runtime.Apply(Call_Main_checkOrdering__337716003("😀", "😁", uint32(1527465420)), gopurs_runtime.Value{})
		_ = _dollar___unused_15_15
		_dollar___unused_16_16 := gopurs_runtime.Apply(Call_Main_checkOrdering__156833608("😁", "😀", uint32(380165415)), gopurs_runtime.Value{})
		_ = _dollar___unused_16_16
		__ffi_effect_arg_18 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
	})
}

func Call_Main_checkOrdering(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Eq0_1_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](gopurs_runtime.Apply(dictOrd_0.V0, gopurs_runtime.Value{}))
	_ = Eq0_1_0
	return gopurs_runtime.Func3(func(left_2 gopurs_runtime.Value, right_3 gopurs_runtime.Value, expected_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			leftRef_6_1 := gopurs_runtime.NewEffectRef(left_2)
			rightRef_7_2 := gopurs_runtime.NewEffectRef(right_3)
			refRd_st_4 := gopurs_runtime.AsEffectRef(leftRef_6_1)
			refRd_st_4.Mu.Lock()
			refRd_val_4 := refRd_st_4.Val
			refRd_st_4.Mu.Unlock()
			x_8_3 := refRd_val_4
			_ = x_8_3
			refRd_st_6 := gopurs_runtime.AsEffectRef(rightRef_7_2)
			refRd_st_6.Mu.Lock()
			refRd_val_6 := refRd_st_6.Val
			refRd_st_6.Mu.Unlock()
			y_9_5 := refRd_val_6
			_ = y_9_5
			_dollar___unused_10_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_10_7
			var __t_tag_9 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_9
			__local_var_11_8 := (uint32(__t_tag_9) == 1527465420)
			_ = __local_var_11_8
			var __t_tag_11 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_11
			__local_var_12_10 := (uint32(__t_tag_11.IntVal) == 1527465420)
			result_13_12 := (__local_var_12_10) == (__local_var_11_8)
			_ = result_13_12
			var __t14 string
			{
				if __local_var_11_8 {
					__t14 = "Expected: true"
					goto end_branch_14
				}
			}
			{
				__t14 = "Expected: false"
			}
		end_branch_14:
			var __t15 string
			{
				if __local_var_12_10 {
					__t15 = "\x0aActual:   true"
					goto end_branch_15
				}
			}
			{
				__t15 = "\x0aActual:   false"
			}
		end_branch_15:
			message_14_13 := gopurs_runtime.ConcatString(__t14, __t15)
			__local_var_15_16 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_13))
			_ = __local_var_15_16
			var __t19 gopurs_runtime.Value
			if (result_13_12) != (true) {
				__t19 = gopurs_runtime.Apply(__local_var_15_16, gopurs_runtime.Value{})
			} else {
				__t19 = Get_Data_Unit_unit()
			}
			_dollar___unused_16_18 := __t19
			_ = _dollar___unused_16_18
			__ffi_effect_arg_21 := message_14_13
			__ffi_effect_arg_22 := result_13_12
			_dollar___unused_16_17 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_21, __ffi_effect_arg_22)
			_ = _dollar___unused_16_17
			var __t_tag_24 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_24
			var __t_or_26 bool = true
			if !(uint32(__t_tag_24) == 1527465420) {
				var __t_tag_25 uint32 = uint32(expected_4.IntVal)
				_ = __t_tag_25
				__t_or_26 = (uint32(__t_tag_25) == 380165415) != (true)
			}
			__local_var_17_23 := __t_or_26
			_ = __local_var_17_23
			var __t_tag_28 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_28
			__local_var_18_27 := (uint32(__t_tag_28.IntVal) == 380165415) != (true)
			result_19_29 := (__local_var_18_27) == (__local_var_17_23)
			_ = result_19_29
			var __t31 string
			{
				if __local_var_17_23 {
					__t31 = "Expected: true"
					goto end_branch_31
				}
			}
			{
				__t31 = "Expected: false"
			}
		end_branch_31:
			var __t32 string
			{
				if __local_var_18_27 {
					__t32 = "\x0aActual:   true"
					goto end_branch_32
				}
			}
			{
				__t32 = "\x0aActual:   false"
			}
		end_branch_32:
			message_20_30 := gopurs_runtime.ConcatString(__t31, __t32)
			__local_var_21_33 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_30))
			_ = __local_var_21_33
			var __t36 gopurs_runtime.Value
			if (result_19_29) != (true) {
				__t36 = gopurs_runtime.Apply(__local_var_21_33, gopurs_runtime.Value{})
			} else {
				__t36 = Get_Data_Unit_unit()
			}
			_dollar___unused_22_35 := __t36
			_ = _dollar___unused_22_35
			__ffi_effect_arg_38 := message_20_30
			__ffi_effect_arg_39 := result_19_29
			_dollar___unused_22_34 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_38, __ffi_effect_arg_39)
			_ = _dollar___unused_22_34
			var __t_tag_41 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_41
			__local_var_23_40 := (uint32(__t_tag_41) == 902936544)
			__local_var_24_42 := (gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_3, y_9_5).IntVal) != (0)
			result_25_43 := (__local_var_24_42) == (__local_var_23_40)
			_ = result_25_43
			var __t45 string
			{
				if __local_var_23_40 {
					__t45 = "Expected: true"
					goto end_branch_45
				}
			}
			{
				__t45 = "Expected: false"
			}
		end_branch_45:
			var __t46 string
			{
				if __local_var_24_42 {
					__t46 = "\x0aActual:   true"
					goto end_branch_46
				}
			}
			{
				__t46 = "\x0aActual:   false"
			}
		end_branch_46:
			message_26_44 := gopurs_runtime.ConcatString(__t45, __t46)
			__local_var_27_47 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_44))
			_ = __local_var_27_47
			var __t50 gopurs_runtime.Value
			if (result_25_43) != (true) {
				__t50 = gopurs_runtime.Apply(__local_var_27_47, gopurs_runtime.Value{})
			} else {
				__t50 = Get_Data_Unit_unit()
			}
			_dollar___unused_28_49 := __t50
			_ = _dollar___unused_28_49
			__ffi_effect_arg_52 := message_26_44
			__ffi_effect_arg_53 := result_25_43
			_dollar___unused_28_48 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_52, __ffi_effect_arg_53)
			_ = _dollar___unused_28_48
			var __t_tag_55 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_55
			var __t_or_59 bool = true
			if !(uint32(__t_tag_55) == 1527465420) {
				var __t_tag_56 uint32 = uint32(expected_4.IntVal)
				_ = __t_tag_56
				var __t_or_58 bool = true
				if !(uint32(__t_tag_56) == 380165415) {
					var __t_tag_57 uint32 = uint32(expected_4.IntVal)
					_ = __t_tag_57
					__t_or_58 = (uint32(__t_tag_57) == 902936544) != (true)
				}
				__t_or_59 = __t_or_58
			}
			__local_var_29_54 := __t_or_59
			__local_var_30_60 := ((gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_3, y_9_5).IntVal) != (0)) != (true)
			result_31_61 := (__local_var_30_60) == (__local_var_29_54)
			_ = result_31_61
			var __t63 string
			{
				if __local_var_29_54 {
					__t63 = "Expected: true"
					goto end_branch_63
				}
			}
			{
				__t63 = "Expected: false"
			}
		end_branch_63:
			var __t64 string
			{
				if __local_var_30_60 {
					__t64 = "\x0aActual:   true"
					goto end_branch_64
				}
			}
			{
				__t64 = "\x0aActual:   false"
			}
		end_branch_64:
			message_32_62 := gopurs_runtime.ConcatString(__t63, __t64)
			__local_var_33_65 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_62))
			_ = __local_var_33_65
			var __t68 gopurs_runtime.Value
			if (result_31_61) != (true) {
				__t68 = gopurs_runtime.Apply(__local_var_33_65, gopurs_runtime.Value{})
			} else {
				__t68 = Get_Data_Unit_unit()
			}
			_dollar___unused_34_67 := __t68
			_ = _dollar___unused_34_67
			__ffi_effect_arg_70 := message_32_62
			__ffi_effect_arg_71 := result_31_61
			_dollar___unused_34_66 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_70, __ffi_effect_arg_71)
			_ = _dollar___unused_34_66
			var __t_tag_73 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_73
			__local_var_35_72 := (uint32(__t_tag_73) == 1527465420) != (true)
			_ = __local_var_35_72
			var __t_tag_75 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_75
			__local_var_36_74 := (uint32(__t_tag_75.IntVal) == 1527465420) != (true)
			result_37_76 := (__local_var_36_74) == (__local_var_35_72)
			_ = result_37_76
			var __t78 string
			{
				if __local_var_35_72 {
					__t78 = "Expected: true"
					goto end_branch_78
				}
			}
			{
				__t78 = "Expected: false"
			}
		end_branch_78:
			var __t79 string
			{
				if __local_var_36_74 {
					__t79 = "\x0aActual:   true"
					goto end_branch_79
				}
			}
			{
				__t79 = "\x0aActual:   false"
			}
		end_branch_79:
			message_38_77 := gopurs_runtime.ConcatString(__t78, __t79)
			__local_var_39_80 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_77))
			_ = __local_var_39_80
			var __t83 gopurs_runtime.Value
			if (result_37_76) != (true) {
				__t83 = gopurs_runtime.Apply(__local_var_39_80, gopurs_runtime.Value{})
			} else {
				__t83 = Get_Data_Unit_unit()
			}
			_dollar___unused_40_82 := __t83
			_ = _dollar___unused_40_82
			__ffi_effect_arg_85 := message_38_77
			__ffi_effect_arg_86 := result_37_76
			_dollar___unused_40_81 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_85, __ffi_effect_arg_86)
			_ = _dollar___unused_40_81
			var __t_tag_88 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_88
			__local_var_41_87 := (uint32(__t_tag_88) == 380165415)
			_ = __local_var_41_87
			var __t_tag_90 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_90
			__local_var_42_89 := (uint32(__t_tag_90.IntVal) == 380165415)
			result_43_91 := (__local_var_42_89) == (__local_var_41_87)
			_ = result_43_91
			var __t93 string
			{
				if __local_var_41_87 {
					__t93 = "Expected: true"
					goto end_branch_93
				}
			}
			{
				__t93 = "Expected: false"
			}
		end_branch_93:
			var __t94 string
			{
				if __local_var_42_89 {
					__t94 = "\x0aActual:   true"
					goto end_branch_94
				}
			}
			{
				__t94 = "\x0aActual:   false"
			}
		end_branch_94:
			message_44_92 := gopurs_runtime.ConcatString(__t93, __t94)
			__local_var_45_95 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_92))
			_ = __local_var_45_95
			var __t98 gopurs_runtime.Value
			if (result_43_91) != (true) {
				__t98 = gopurs_runtime.Apply(__local_var_45_95, gopurs_runtime.Value{})
			} else {
				__t98 = Get_Data_Unit_unit()
			}
			_dollar___unused_46_97 := __t98
			_ = _dollar___unused_46_97
			__ffi_effect_arg_100 := message_44_92
			__ffi_effect_arg_101 := result_43_91
			_dollar___unused_46_96 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_100, __ffi_effect_arg_101)
			_ = _dollar___unused_46_96
			comparatorRef_47_102 := gopurs_runtime.NewEffectRef(dictOrd_0.V1)
			refRd_st_104 := gopurs_runtime.AsEffectRef(comparatorRef_47_102)
			refRd_st_104.Mu.Lock()
			refRd_val_104 := refRd_st_104.Val
			refRd_st_104.Mu.Unlock()
			comparator_48_103 := refRd_val_104
			_dollar___unused_49_105 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_48_103, x_8_3, y_9_5).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_49_105
			partialRef_50_106 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_48_103, x_8_3))
			refRd_st_108 := gopurs_runtime.AsEffectRef(partialRef_50_106)
			refRd_st_108.Mu.Lock()
			refRd_val_108 := refRd_st_108.Val
			refRd_st_108.Mu.Unlock()
			partial_51_107 := refRd_val_108
			_ = partial_51_107
			_dollar___unused_52_109 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_51_107, y_9_5).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_52_109
			_dollar___unused_53_110 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_51_107, x_8_3).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
			_ = _dollar___unused_53_110
			_dollar___unused_54_111 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_51_107, y_9_5).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_54_111
			lessThanRef_55_112 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_55 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t_tag_113 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, a2_55)
				_ = __t_tag_113
				return gopurs_runtime.Bool((uint32(__t_tag_113.IntVal) == 1527465420))
			}))
			refRd_st_115 := gopurs_runtime.AsEffectRef(lessThanRef_55_112)
			refRd_st_115.Mu.Lock()
			refRd_val_115 := refRd_st_115.Val
			refRd_st_115.Mu.Unlock()
			lessThan_56_114 := refRd_val_115
			_ = lessThan_56_114
			var __t_tag_117 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_117
			__local_var_57_116 := (uint32(__t_tag_117) == 1527465420)
			__local_var_58_118 := (gopurs_runtime.Apply(lessThan_56_114, y_9_5).IntVal) != (0)
			result_59_119 := (__local_var_58_118) == (__local_var_57_116)
			_ = result_59_119
			var __t121 string
			{
				if __local_var_57_116 {
					__t121 = "Expected: true"
					goto end_branch_121
				}
			}
			{
				__t121 = "Expected: false"
			}
		end_branch_121:
			var __t122 string
			{
				if __local_var_58_118 {
					__t122 = "\x0aActual:   true"
					goto end_branch_122
				}
			}
			{
				__t122 = "\x0aActual:   false"
			}
		end_branch_122:
			message_60_120 := gopurs_runtime.ConcatString(__t121, __t122)
			__local_var_61_123 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_120))
			_ = __local_var_61_123
			var __t126 gopurs_runtime.Value
			if (result_59_119) != (true) {
				__t126 = gopurs_runtime.Apply(__local_var_61_123, gopurs_runtime.Value{})
			} else {
				__t126 = Get_Data_Unit_unit()
			}
			_dollar___unused_62_125 := __t126
			_ = _dollar___unused_62_125
			__ffi_effect_arg_128 := message_60_120
			__ffi_effect_arg_129 := result_59_119
			_dollar___unused_62_124 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_128, __ffi_effect_arg_129)
			_ = _dollar___unused_62_124
			__local_var_63_130 := (gopurs_runtime.Apply(lessThan_56_114, x_8_3).IntVal) != (0)
			result_64_131 := (__local_var_63_130) != (true)
			_ = result_64_131
			var __t133 string
			{
				if __local_var_63_130 {
					__t133 = "Expected: false\x0aActual:   true"
					goto end_branch_133
				}
			}
			{
				__t133 = "Expected: false\x0aActual:   false"
			}
		end_branch_133:
			message_65_132 := __t133
			__local_var_66_134 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_65_132))
			_ = __local_var_66_134
			var __t137 gopurs_runtime.Value
			if (result_64_131) != (true) {
				__t137 = gopurs_runtime.Apply(__local_var_66_134, gopurs_runtime.Value{})
			} else {
				__t137 = Get_Data_Unit_unit()
			}
			_dollar___unused_67_136 := __t137
			_ = _dollar___unused_67_136
			__ffi_effect_arg_139 := message_65_132
			__ffi_effect_arg_140 := result_64_131
			_dollar___unused_67_135 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_139, __ffi_effect_arg_140)
			_ = _dollar___unused_67_135
			var __t_tag_142 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_142
			__local_var_68_141 := (uint32(__t_tag_142) == 1527465420)
			__local_var_69_143 := (gopurs_runtime.Apply(lessThan_56_114, y_9_5).IntVal) != (0)
			result_70_144 := (__local_var_69_143) == (__local_var_68_141)
			_ = result_70_144
			var __t146 string
			{
				if __local_var_68_141 {
					__t146 = "Expected: true"
					goto end_branch_146
				}
			}
			{
				__t146 = "Expected: false"
			}
		end_branch_146:
			var __t147 string
			{
				if __local_var_69_143 {
					__t147 = "\x0aActual:   true"
					goto end_branch_147
				}
			}
			{
				__t147 = "\x0aActual:   false"
			}
		end_branch_147:
			message_71_145 := gopurs_runtime.ConcatString(__t146, __t147)
			__local_var_72_148 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_71_145))
			_ = __local_var_72_148
			var __t150 gopurs_runtime.Value
			if (result_70_144) != (true) {
				__t150 = gopurs_runtime.Apply(__local_var_72_148, gopurs_runtime.Value{})
			} else {
				__t150 = Get_Data_Unit_unit()
			}
			_dollar___unused_73_149 := __t150
			_ = _dollar___unused_73_149
			__ffi_effect_arg_152 := message_71_145
			__ffi_effect_arg_153 := result_70_144
			return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_152, __ffi_effect_arg_153)
		})
	})
}

//go:noinline
func Call_Main_checkOrdering__156833608(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		__local_var_9_8 := (x_6_2.StrVal()) < (y_7_4.StrVal())
		result_10_9 := (__local_var_9_8) != (true)
		_ = result_10_9
		var __t11 string
		{
			if __local_var_9_8 {
				__t11 = "Expected: false\x0aActual:   true"
				goto end_branch_11
			}
		}
		{
			__t11 = "Expected: false\x0aActual:   false"
		}
	end_branch_11:
		message_11_10 := __t11
		__local_var_12_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_10))
		_ = __local_var_12_12
		var __t15 gopurs_runtime.Value
		if (result_10_9) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_12_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_dollar___unused_13_14 := __t15
		_ = _dollar___unused_13_14
		__ffi_effect_arg_17 := message_11_10
		__ffi_effect_arg_18 := result_10_9
		_dollar___unused_13_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _dollar___unused_13_13
		__local_var_14_19 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
		result_15_20 := (__local_var_14_19) != (true)
		_ = result_15_20
		var __t22 string
		{
			if __local_var_14_19 {
				__t22 = "Expected: false\x0aActual:   true"
				goto end_branch_22
			}
		}
		{
			__t22 = "Expected: false\x0aActual:   false"
		}
	end_branch_22:
		message_16_21 := __t22
		__local_var_17_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_21))
		_ = __local_var_17_23
		var __t26 gopurs_runtime.Value
		if (result_15_20) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_17_23, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_dollar___unused_18_25 := __t26
		_ = _dollar___unused_18_25
		__ffi_effect_arg_28 := message_16_21
		__ffi_effect_arg_29 := result_15_20
		_dollar___unused_18_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _dollar___unused_18_24
		__local_var_19_30 := (x_6_2.StrVal()) == (y_7_4.StrVal())
		result_20_31 := (__local_var_19_30) != (true)
		_ = result_20_31
		var __t33 string
		{
			if __local_var_19_30 {
				__t33 = "Expected: false\x0aActual:   true"
				goto end_branch_33
			}
		}
		{
			__t33 = "Expected: false\x0aActual:   false"
		}
	end_branch_33:
		message_21_32 := __t33
		__local_var_22_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_32))
		_ = __local_var_22_34
		var __t37 gopurs_runtime.Value
		if (result_20_31) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_22_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_dollar___unused_23_36 := __t37
		_ = _dollar___unused_23_36
		__ffi_effect_arg_39 := message_21_32
		__ffi_effect_arg_40 := result_20_31
		_dollar___unused_23_35 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_39, __ffi_effect_arg_40)
		_ = _dollar___unused_23_35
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
		_dollar___unused_27_46 := __t47
		_ = _dollar___unused_27_46
		__ffi_effect_arg_49 := message_25_42
		__ffi_effect_arg_50 := __local_var_24_41
		_dollar___unused_27_45 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_49, __ffi_effect_arg_50)
		_ = _dollar___unused_27_45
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
		_dollar___unused_31_56 := __t57
		_ = _dollar___unused_31_56
		__ffi_effect_arg_59 := message_29_52
		__ffi_effect_arg_60 := __local_var_28_51
		_dollar___unused_31_55 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_59, __ffi_effect_arg_60)
		_ = _dollar___unused_31_55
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
		_dollar___unused_35_66 := __t67
		_ = _dollar___unused_35_66
		__ffi_effect_arg_69 := message_33_62
		__ffi_effect_arg_70 := __local_var_32_61
		_dollar___unused_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _dollar___unused_35_65
		comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		comparator_37_72 := refRd_val_73
		_dollar___unused_38_74 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_74
		partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
		refRd_st_77.Mu.Lock()
		refRd_val_77 := refRd_st_77.Val
		refRd_st_77.Mu.Unlock()
		partial_40_76 := refRd_val_77
		_ = partial_40_76
		_dollar___unused_41_78 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_78
		_dollar___unused_42_79 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_79
		_dollar___unused_43_80 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_80
		lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
		}))
		refRd_st_83 := gopurs_runtime.AsEffectRef(lessThanRef_44_81)
		refRd_st_83.Mu.Lock()
		refRd_val_83 := refRd_st_83.Val
		refRd_st_83.Mu.Unlock()
		lessThan_45_82 := refRd_val_83
		__local_var_46_84 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_47_85 := (__local_var_46_84) != (true)
		_ = result_47_85
		var __t87 string
		{
			if __local_var_46_84 {
				__t87 = "Expected: false\x0aActual:   true"
				goto end_branch_87
			}
		}
		{
			__t87 = "Expected: false\x0aActual:   false"
		}
	end_branch_87:
		message_48_86 := __t87
		__local_var_49_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_86))
		_ = __local_var_49_88
		var __t91 gopurs_runtime.Value
		if (result_47_85) != (true) {
			__t91 = gopurs_runtime.Apply(__local_var_49_88, gopurs_runtime.Value{})
		} else {
			__t91 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_90 := __t91
		_ = _dollar___unused_50_90
		__ffi_effect_arg_93 := message_48_86
		__ffi_effect_arg_94 := result_47_85
		_dollar___unused_50_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
		_ = _dollar___unused_50_89
		__local_var_51_95 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_52_96 := (__local_var_51_95) != (true)
		_ = result_52_96
		var __t98 string
		{
			if __local_var_51_95 {
				__t98 = "Expected: false\x0aActual:   true"
				goto end_branch_98
			}
		}
		{
			__t98 = "Expected: false\x0aActual:   false"
		}
	end_branch_98:
		message_53_97 := __t98
		__local_var_54_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_97))
		_ = __local_var_54_99
		var __t102 gopurs_runtime.Value
		if (result_52_96) != (true) {
			__t102 = gopurs_runtime.Apply(__local_var_54_99, gopurs_runtime.Value{})
		} else {
			__t102 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_101 := __t102
		_ = _dollar___unused_55_101
		__ffi_effect_arg_104 := message_53_97
		__ffi_effect_arg_105 := result_52_96
		_dollar___unused_55_100 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
		_ = _dollar___unused_55_100
		__local_var_56_106 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_57_107 := (__local_var_56_106) != (true)
		_ = result_57_107
		var __t109 string
		{
			if __local_var_56_106 {
				__t109 = "Expected: false\x0aActual:   true"
				goto end_branch_109
			}
		}
		{
			__t109 = "Expected: false\x0aActual:   false"
		}
	end_branch_109:
		message_58_108 := __t109
		__local_var_59_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_108))
		_ = __local_var_59_110
		var __t112 gopurs_runtime.Value
		if (result_57_107) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_59_110, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_111 := __t112
		_ = _dollar___unused_60_111
		__ffi_effect_arg_114 := message_58_108
		__ffi_effect_arg_115 := result_57_107
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
	})
}

//go:noinline
func Call_Main_checkOrdering__337716003(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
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
		_dollar___unused_12_13 := __t14
		_ = _dollar___unused_12_13
		__ffi_effect_arg_16 := message_10_9
		__ffi_effect_arg_17 := __local_var_9_8
		_dollar___unused_12_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		_ = _dollar___unused_12_12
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
		_dollar___unused_16_23 := __t24
		_ = _dollar___unused_16_23
		__ffi_effect_arg_26 := message_14_19
		__ffi_effect_arg_27 := __local_var_13_18
		_dollar___unused_16_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		_ = _dollar___unused_16_22
		__local_var_17_28 := (x_6_2.StrVal()) == (y_7_4.StrVal())
		result_18_29 := (__local_var_17_28) != (true)
		_ = result_18_29
		var __t31 string
		{
			if __local_var_17_28 {
				__t31 = "Expected: false\x0aActual:   true"
				goto end_branch_31
			}
		}
		{
			__t31 = "Expected: false\x0aActual:   false"
		}
	end_branch_31:
		message_19_30 := __t31
		__local_var_20_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_30))
		_ = __local_var_20_32
		var __t35 gopurs_runtime.Value
		if (result_18_29) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_20_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_34 := __t35
		_ = _dollar___unused_21_34
		__ffi_effect_arg_37 := message_19_30
		__ffi_effect_arg_38 := result_18_29
		_dollar___unused_21_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		_ = _dollar___unused_21_33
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
		_dollar___unused_25_44 := __t45
		_ = _dollar___unused_25_44
		__ffi_effect_arg_47 := message_23_40
		__ffi_effect_arg_48 := __local_var_22_39
		_dollar___unused_25_43 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_47, __ffi_effect_arg_48)
		_ = _dollar___unused_25_43
		__local_var_26_49 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
		result_27_50 := (__local_var_26_49) != (true)
		_ = result_27_50
		var __t52 string
		{
			if __local_var_26_49 {
				__t52 = "Expected: false\x0aActual:   true"
				goto end_branch_52
			}
		}
		{
			__t52 = "Expected: false\x0aActual:   false"
		}
	end_branch_52:
		message_28_51 := __t52
		__local_var_29_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_51))
		_ = __local_var_29_53
		var __t56 gopurs_runtime.Value
		if (result_27_50) != (true) {
			__t56 = gopurs_runtime.Apply(__local_var_29_53, gopurs_runtime.Value{})
		} else {
			__t56 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_55 := __t56
		_ = _dollar___unused_30_55
		__ffi_effect_arg_58 := message_28_51
		__ffi_effect_arg_59 := result_27_50
		_dollar___unused_30_54 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_58, __ffi_effect_arg_59)
		_ = _dollar___unused_30_54
		__local_var_31_60 := (x_6_2.StrVal()) > (y_7_4.StrVal())
		result_32_61 := (__local_var_31_60) != (true)
		_ = result_32_61
		var __t63 string
		{
			if __local_var_31_60 {
				__t63 = "Expected: false\x0aActual:   true"
				goto end_branch_63
			}
		}
		{
			__t63 = "Expected: false\x0aActual:   false"
		}
	end_branch_63:
		message_33_62 := __t63
		__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_62))
		_ = __local_var_34_64
		var __t67 gopurs_runtime.Value
		if (result_32_61) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_66 := __t67
		_ = _dollar___unused_35_66
		__ffi_effect_arg_69 := message_33_62
		__ffi_effect_arg_70 := result_32_61
		_dollar___unused_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _dollar___unused_35_65
		comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		comparator_37_72 := refRd_val_73
		_dollar___unused_38_74 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_74
		partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
		refRd_st_77.Mu.Lock()
		refRd_val_77 := refRd_st_77.Val
		refRd_st_77.Mu.Unlock()
		partial_40_76 := refRd_val_77
		_ = partial_40_76
		_dollar___unused_41_78 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_78
		_dollar___unused_42_79 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_79
		_dollar___unused_43_80 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_80
		lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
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
		_dollar___unused_49_89 := __t90
		_ = _dollar___unused_49_89
		__ffi_effect_arg_92 := message_47_85
		__ffi_effect_arg_93 := __local_var_46_84
		_dollar___unused_49_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
		_ = _dollar___unused_49_88
		__local_var_50_94 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_51_95 := (__local_var_50_94) != (true)
		_ = result_51_95
		var __t97 string
		{
			if __local_var_50_94 {
				__t97 = "Expected: false\x0aActual:   true"
				goto end_branch_97
			}
		}
		{
			__t97 = "Expected: false\x0aActual:   false"
		}
	end_branch_97:
		message_52_96 := __t97
		__local_var_53_98 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_96))
		_ = __local_var_53_98
		var __t101 gopurs_runtime.Value
		if (result_51_95) != (true) {
			__t101 = gopurs_runtime.Apply(__local_var_53_98, gopurs_runtime.Value{})
		} else {
			__t101 = Get_Data_Unit_unit()
		}
		_dollar___unused_54_100 := __t101
		_ = _dollar___unused_54_100
		__ffi_effect_arg_103 := message_52_96
		__ffi_effect_arg_104 := result_51_95
		_dollar___unused_54_99 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_103, __ffi_effect_arg_104)
		_ = _dollar___unused_54_99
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
		_dollar___unused_58_109 := __t110
		_ = _dollar___unused_58_109
		__ffi_effect_arg_112 := message_56_106
		__ffi_effect_arg_113 := __local_var_55_105
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_112, __ffi_effect_arg_113)
	})
}

//go:noinline
func Call_Main_checkOrdering__390735183(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		__local_var_9_8 := (x_6_2.StrVal()) < (y_7_4.StrVal())
		result_10_9 := (__local_var_9_8) != (true)
		_ = result_10_9
		var __t11 string
		{
			if __local_var_9_8 {
				__t11 = "Expected: false\x0aActual:   true"
				goto end_branch_11
			}
		}
		{
			__t11 = "Expected: false\x0aActual:   false"
		}
	end_branch_11:
		message_11_10 := __t11
		__local_var_12_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_10))
		_ = __local_var_12_12
		var __t15 gopurs_runtime.Value
		if (result_10_9) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_12_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_dollar___unused_13_14 := __t15
		_ = _dollar___unused_13_14
		__ffi_effect_arg_17 := message_11_10
		__ffi_effect_arg_18 := result_10_9
		_dollar___unused_13_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _dollar___unused_13_13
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
		_dollar___unused_17_24 := __t25
		_ = _dollar___unused_17_24
		__ffi_effect_arg_27 := message_15_20
		__ffi_effect_arg_28 := __local_var_14_19
		_dollar___unused_17_23 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_27, __ffi_effect_arg_28)
		_ = _dollar___unused_17_23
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
		_dollar___unused_21_34 := __t35
		_ = _dollar___unused_21_34
		__ffi_effect_arg_37 := message_19_30
		__ffi_effect_arg_38 := __local_var_18_29
		_dollar___unused_21_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		_ = _dollar___unused_21_33
		__local_var_22_39 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
		result_23_40 := (__local_var_22_39) != (true)
		_ = result_23_40
		var __t42 string
		{
			if __local_var_22_39 {
				__t42 = "Expected: false\x0aActual:   true"
				goto end_branch_42
			}
		}
		{
			__t42 = "Expected: false\x0aActual:   false"
		}
	end_branch_42:
		message_24_41 := __t42
		__local_var_25_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_41))
		_ = __local_var_25_43
		var __t46 gopurs_runtime.Value
		if (result_23_40) != (true) {
			__t46 = gopurs_runtime.Apply(__local_var_25_43, gopurs_runtime.Value{})
		} else {
			__t46 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_45 := __t46
		_ = _dollar___unused_26_45
		__ffi_effect_arg_48 := message_24_41
		__ffi_effect_arg_49 := result_23_40
		_dollar___unused_26_44 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_48, __ffi_effect_arg_49)
		_ = _dollar___unused_26_44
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
		_dollar___unused_30_55 := __t56
		_ = _dollar___unused_30_55
		__ffi_effect_arg_58 := message_28_51
		__ffi_effect_arg_59 := __local_var_27_50
		_dollar___unused_30_54 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_58, __ffi_effect_arg_59)
		_ = _dollar___unused_30_54
		__local_var_31_60 := (x_6_2.StrVal()) > (y_7_4.StrVal())
		result_32_61 := (__local_var_31_60) != (true)
		_ = result_32_61
		var __t63 string
		{
			if __local_var_31_60 {
				__t63 = "Expected: false\x0aActual:   true"
				goto end_branch_63
			}
		}
		{
			__t63 = "Expected: false\x0aActual:   false"
		}
	end_branch_63:
		message_33_62 := __t63
		__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_62))
		_ = __local_var_34_64
		var __t67 gopurs_runtime.Value
		if (result_32_61) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_66 := __t67
		_ = _dollar___unused_35_66
		__ffi_effect_arg_69 := message_33_62
		__ffi_effect_arg_70 := result_32_61
		_dollar___unused_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _dollar___unused_35_65
		comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		comparator_37_72 := refRd_val_73
		_dollar___unused_38_74 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_74
		partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
		refRd_st_77.Mu.Lock()
		refRd_val_77 := refRd_st_77.Val
		refRd_st_77.Mu.Unlock()
		partial_40_76 := refRd_val_77
		_ = partial_40_76
		_dollar___unused_41_78 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_78
		_dollar___unused_42_79 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_79
		_dollar___unused_43_80 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_80
		lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
		}))
		refRd_st_83 := gopurs_runtime.AsEffectRef(lessThanRef_44_81)
		refRd_st_83.Mu.Lock()
		refRd_val_83 := refRd_st_83.Val
		refRd_st_83.Mu.Unlock()
		lessThan_45_82 := refRd_val_83
		__local_var_46_84 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_47_85 := (__local_var_46_84) != (true)
		_ = result_47_85
		var __t87 string
		{
			if __local_var_46_84 {
				__t87 = "Expected: false\x0aActual:   true"
				goto end_branch_87
			}
		}
		{
			__t87 = "Expected: false\x0aActual:   false"
		}
	end_branch_87:
		message_48_86 := __t87
		__local_var_49_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_86))
		_ = __local_var_49_88
		var __t91 gopurs_runtime.Value
		if (result_47_85) != (true) {
			__t91 = gopurs_runtime.Apply(__local_var_49_88, gopurs_runtime.Value{})
		} else {
			__t91 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_90 := __t91
		_ = _dollar___unused_50_90
		__ffi_effect_arg_93 := message_48_86
		__ffi_effect_arg_94 := result_47_85
		_dollar___unused_50_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
		_ = _dollar___unused_50_89
		__local_var_51_95 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_52_96 := (__local_var_51_95) != (true)
		_ = result_52_96
		var __t98 string
		{
			if __local_var_51_95 {
				__t98 = "Expected: false\x0aActual:   true"
				goto end_branch_98
			}
		}
		{
			__t98 = "Expected: false\x0aActual:   false"
		}
	end_branch_98:
		message_53_97 := __t98
		__local_var_54_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_97))
		_ = __local_var_54_99
		var __t102 gopurs_runtime.Value
		if (result_52_96) != (true) {
			__t102 = gopurs_runtime.Apply(__local_var_54_99, gopurs_runtime.Value{})
		} else {
			__t102 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_101 := __t102
		_ = _dollar___unused_55_101
		__ffi_effect_arg_104 := message_53_97
		__ffi_effect_arg_105 := result_52_96
		_dollar___unused_55_100 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
		_ = _dollar___unused_55_100
		__local_var_56_106 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_57_107 := (__local_var_56_106) != (true)
		_ = result_57_107
		var __t109 string
		{
			if __local_var_56_106 {
				__t109 = "Expected: false\x0aActual:   true"
				goto end_branch_109
			}
		}
		{
			__t109 = "Expected: false\x0aActual:   false"
		}
	end_branch_109:
		message_58_108 := __t109
		__local_var_59_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_108))
		_ = __local_var_59_110
		var __t112 gopurs_runtime.Value
		if (result_57_107) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_59_110, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_111 := __t112
		_ = _dollar___unused_60_111
		__ffi_effect_arg_114 := message_58_108
		__ffi_effect_arg_115 := result_57_107
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
	})
}

//go:noinline
func Call_Main_checkOrdering__311727631(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		__local_var_9_8 := (x_6_2.StrVal()) < (y_7_4.StrVal())
		result_10_9 := (__local_var_9_8) != (true)
		_ = result_10_9
		var __t11 string
		{
			if __local_var_9_8 {
				__t11 = "Expected: false\x0aActual:   true"
				goto end_branch_11
			}
		}
		{
			__t11 = "Expected: false\x0aActual:   false"
		}
	end_branch_11:
		message_11_10 := __t11
		__local_var_12_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_10))
		_ = __local_var_12_12
		var __t15 gopurs_runtime.Value
		if (result_10_9) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_12_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_dollar___unused_13_14 := __t15
		_ = _dollar___unused_13_14
		__ffi_effect_arg_17 := message_11_10
		__ffi_effect_arg_18 := result_10_9
		_dollar___unused_13_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _dollar___unused_13_13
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
		_dollar___unused_17_24 := __t25
		_ = _dollar___unused_17_24
		__ffi_effect_arg_27 := message_15_20
		__ffi_effect_arg_28 := __local_var_14_19
		_dollar___unused_17_23 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_27, __ffi_effect_arg_28)
		_ = _dollar___unused_17_23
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
		_dollar___unused_21_34 := __t35
		_ = _dollar___unused_21_34
		__ffi_effect_arg_37 := message_19_30
		__ffi_effect_arg_38 := __local_var_18_29
		_dollar___unused_21_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		_ = _dollar___unused_21_33
		__local_var_22_39 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
		result_23_40 := (__local_var_22_39) != (true)
		_ = result_23_40
		var __t42 string
		{
			if __local_var_22_39 {
				__t42 = "Expected: false\x0aActual:   true"
				goto end_branch_42
			}
		}
		{
			__t42 = "Expected: false\x0aActual:   false"
		}
	end_branch_42:
		message_24_41 := __t42
		__local_var_25_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_41))
		_ = __local_var_25_43
		var __t46 gopurs_runtime.Value
		if (result_23_40) != (true) {
			__t46 = gopurs_runtime.Apply(__local_var_25_43, gopurs_runtime.Value{})
		} else {
			__t46 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_45 := __t46
		_ = _dollar___unused_26_45
		__ffi_effect_arg_48 := message_24_41
		__ffi_effect_arg_49 := result_23_40
		_dollar___unused_26_44 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_48, __ffi_effect_arg_49)
		_ = _dollar___unused_26_44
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
		_dollar___unused_30_55 := __t56
		_ = _dollar___unused_30_55
		__ffi_effect_arg_58 := message_28_51
		__ffi_effect_arg_59 := __local_var_27_50
		_dollar___unused_30_54 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_58, __ffi_effect_arg_59)
		_ = _dollar___unused_30_54
		__local_var_31_60 := (x_6_2.StrVal()) > (y_7_4.StrVal())
		result_32_61 := (__local_var_31_60) != (true)
		_ = result_32_61
		var __t63 string
		{
			if __local_var_31_60 {
				__t63 = "Expected: false\x0aActual:   true"
				goto end_branch_63
			}
		}
		{
			__t63 = "Expected: false\x0aActual:   false"
		}
	end_branch_63:
		message_33_62 := __t63
		__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_62))
		_ = __local_var_34_64
		var __t67 gopurs_runtime.Value
		if (result_32_61) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_66 := __t67
		_ = _dollar___unused_35_66
		__ffi_effect_arg_69 := message_33_62
		__ffi_effect_arg_70 := result_32_61
		_dollar___unused_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _dollar___unused_35_65
		comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		comparator_37_72 := refRd_val_73
		_dollar___unused_38_74 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_74
		partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
		refRd_st_77.Mu.Lock()
		refRd_val_77 := refRd_st_77.Val
		refRd_st_77.Mu.Unlock()
		partial_40_76 := refRd_val_77
		_ = partial_40_76
		_dollar___unused_41_78 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_78
		_dollar___unused_42_79 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_79
		_dollar___unused_43_80 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_80
		lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
		}))
		refRd_st_83 := gopurs_runtime.AsEffectRef(lessThanRef_44_81)
		refRd_st_83.Mu.Lock()
		refRd_val_83 := refRd_st_83.Val
		refRd_st_83.Mu.Unlock()
		lessThan_45_82 := refRd_val_83
		__local_var_46_84 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_47_85 := (__local_var_46_84) != (true)
		_ = result_47_85
		var __t87 string
		{
			if __local_var_46_84 {
				__t87 = "Expected: false\x0aActual:   true"
				goto end_branch_87
			}
		}
		{
			__t87 = "Expected: false\x0aActual:   false"
		}
	end_branch_87:
		message_48_86 := __t87
		__local_var_49_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_86))
		_ = __local_var_49_88
		var __t91 gopurs_runtime.Value
		if (result_47_85) != (true) {
			__t91 = gopurs_runtime.Apply(__local_var_49_88, gopurs_runtime.Value{})
		} else {
			__t91 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_90 := __t91
		_ = _dollar___unused_50_90
		__ffi_effect_arg_93 := message_48_86
		__ffi_effect_arg_94 := result_47_85
		_dollar___unused_50_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
		_ = _dollar___unused_50_89
		__local_var_51_95 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_52_96 := (__local_var_51_95) != (true)
		_ = result_52_96
		var __t98 string
		{
			if __local_var_51_95 {
				__t98 = "Expected: false\x0aActual:   true"
				goto end_branch_98
			}
		}
		{
			__t98 = "Expected: false\x0aActual:   false"
		}
	end_branch_98:
		message_53_97 := __t98
		__local_var_54_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_97))
		_ = __local_var_54_99
		var __t102 gopurs_runtime.Value
		if (result_52_96) != (true) {
			__t102 = gopurs_runtime.Apply(__local_var_54_99, gopurs_runtime.Value{})
		} else {
			__t102 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_101 := __t102
		_ = _dollar___unused_55_101
		__ffi_effect_arg_104 := message_53_97
		__ffi_effect_arg_105 := result_52_96
		_dollar___unused_55_100 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
		_ = _dollar___unused_55_100
		__local_var_56_106 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_57_107 := (__local_var_56_106) != (true)
		_ = result_57_107
		var __t109 string
		{
			if __local_var_56_106 {
				__t109 = "Expected: false\x0aActual:   true"
				goto end_branch_109
			}
		}
		{
			__t109 = "Expected: false\x0aActual:   false"
		}
	end_branch_109:
		message_58_108 := __t109
		__local_var_59_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_108))
		_ = __local_var_59_110
		var __t112 gopurs_runtime.Value
		if (result_57_107) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_59_110, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_111 := __t112
		_ = _dollar___unused_60_111
		__ffi_effect_arg_114 := message_58_108
		__ffi_effect_arg_115 := result_57_107
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
	})
}

//go:noinline
func Call_Main_checkOrdering__1380916360(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		__local_var_9_8 := (x_6_2.StrVal()) < (y_7_4.StrVal())
		result_10_9 := (__local_var_9_8) != (true)
		_ = result_10_9
		var __t11 string
		{
			if __local_var_9_8 {
				__t11 = "Expected: false\x0aActual:   true"
				goto end_branch_11
			}
		}
		{
			__t11 = "Expected: false\x0aActual:   false"
		}
	end_branch_11:
		message_11_10 := __t11
		__local_var_12_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_10))
		_ = __local_var_12_12
		var __t15 gopurs_runtime.Value
		if (result_10_9) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_12_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_dollar___unused_13_14 := __t15
		_ = _dollar___unused_13_14
		__ffi_effect_arg_17 := message_11_10
		__ffi_effect_arg_18 := result_10_9
		_dollar___unused_13_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _dollar___unused_13_13
		__local_var_14_19 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
		result_15_20 := (__local_var_14_19) != (true)
		_ = result_15_20
		var __t22 string
		{
			if __local_var_14_19 {
				__t22 = "Expected: false\x0aActual:   true"
				goto end_branch_22
			}
		}
		{
			__t22 = "Expected: false\x0aActual:   false"
		}
	end_branch_22:
		message_16_21 := __t22
		__local_var_17_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_21))
		_ = __local_var_17_23
		var __t26 gopurs_runtime.Value
		if (result_15_20) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_17_23, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_dollar___unused_18_25 := __t26
		_ = _dollar___unused_18_25
		__ffi_effect_arg_28 := message_16_21
		__ffi_effect_arg_29 := result_15_20
		_dollar___unused_18_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _dollar___unused_18_24
		__local_var_19_30 := (x_6_2.StrVal()) == (y_7_4.StrVal())
		result_20_31 := (__local_var_19_30) != (true)
		_ = result_20_31
		var __t33 string
		{
			if __local_var_19_30 {
				__t33 = "Expected: false\x0aActual:   true"
				goto end_branch_33
			}
		}
		{
			__t33 = "Expected: false\x0aActual:   false"
		}
	end_branch_33:
		message_21_32 := __t33
		__local_var_22_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_32))
		_ = __local_var_22_34
		var __t37 gopurs_runtime.Value
		if (result_20_31) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_22_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_dollar___unused_23_36 := __t37
		_ = _dollar___unused_23_36
		__ffi_effect_arg_39 := message_21_32
		__ffi_effect_arg_40 := result_20_31
		_dollar___unused_23_35 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_39, __ffi_effect_arg_40)
		_ = _dollar___unused_23_35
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
		_dollar___unused_27_46 := __t47
		_ = _dollar___unused_27_46
		__ffi_effect_arg_49 := message_25_42
		__ffi_effect_arg_50 := __local_var_24_41
		_dollar___unused_27_45 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_49, __ffi_effect_arg_50)
		_ = _dollar___unused_27_45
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
		_dollar___unused_31_56 := __t57
		_ = _dollar___unused_31_56
		__ffi_effect_arg_59 := message_29_52
		__ffi_effect_arg_60 := __local_var_28_51
		_dollar___unused_31_55 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_59, __ffi_effect_arg_60)
		_ = _dollar___unused_31_55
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
		_dollar___unused_35_66 := __t67
		_ = _dollar___unused_35_66
		__ffi_effect_arg_69 := message_33_62
		__ffi_effect_arg_70 := __local_var_32_61
		_dollar___unused_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _dollar___unused_35_65
		comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		comparator_37_72 := refRd_val_73
		_dollar___unused_38_74 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_74
		partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
		refRd_st_77.Mu.Lock()
		refRd_val_77 := refRd_st_77.Val
		refRd_st_77.Mu.Unlock()
		partial_40_76 := refRd_val_77
		_ = partial_40_76
		_dollar___unused_41_78 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_78
		_dollar___unused_42_79 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_79
		_dollar___unused_43_80 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_80
		lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
		}))
		refRd_st_83 := gopurs_runtime.AsEffectRef(lessThanRef_44_81)
		refRd_st_83.Mu.Lock()
		refRd_val_83 := refRd_st_83.Val
		refRd_st_83.Mu.Unlock()
		lessThan_45_82 := refRd_val_83
		__local_var_46_84 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_47_85 := (__local_var_46_84) != (true)
		_ = result_47_85
		var __t87 string
		{
			if __local_var_46_84 {
				__t87 = "Expected: false\x0aActual:   true"
				goto end_branch_87
			}
		}
		{
			__t87 = "Expected: false\x0aActual:   false"
		}
	end_branch_87:
		message_48_86 := __t87
		__local_var_49_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_86))
		_ = __local_var_49_88
		var __t91 gopurs_runtime.Value
		if (result_47_85) != (true) {
			__t91 = gopurs_runtime.Apply(__local_var_49_88, gopurs_runtime.Value{})
		} else {
			__t91 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_90 := __t91
		_ = _dollar___unused_50_90
		__ffi_effect_arg_93 := message_48_86
		__ffi_effect_arg_94 := result_47_85
		_dollar___unused_50_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
		_ = _dollar___unused_50_89
		__local_var_51_95 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_52_96 := (__local_var_51_95) != (true)
		_ = result_52_96
		var __t98 string
		{
			if __local_var_51_95 {
				__t98 = "Expected: false\x0aActual:   true"
				goto end_branch_98
			}
		}
		{
			__t98 = "Expected: false\x0aActual:   false"
		}
	end_branch_98:
		message_53_97 := __t98
		__local_var_54_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_97))
		_ = __local_var_54_99
		var __t102 gopurs_runtime.Value
		if (result_52_96) != (true) {
			__t102 = gopurs_runtime.Apply(__local_var_54_99, gopurs_runtime.Value{})
		} else {
			__t102 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_101 := __t102
		_ = _dollar___unused_55_101
		__ffi_effect_arg_104 := message_53_97
		__ffi_effect_arg_105 := result_52_96
		_dollar___unused_55_100 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
		_ = _dollar___unused_55_100
		__local_var_56_106 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_57_107 := (__local_var_56_106) != (true)
		_ = result_57_107
		var __t109 string
		{
			if __local_var_56_106 {
				__t109 = "Expected: false\x0aActual:   true"
				goto end_branch_109
			}
		}
		{
			__t109 = "Expected: false\x0aActual:   false"
		}
	end_branch_109:
		message_58_108 := __t109
		__local_var_59_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_108))
		_ = __local_var_59_110
		var __t112 gopurs_runtime.Value
		if (result_57_107) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_59_110, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_111 := __t112
		_ = _dollar___unused_60_111
		__ffi_effect_arg_114 := message_58_108
		__ffi_effect_arg_115 := result_57_107
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
	})
}

//go:noinline
func Call_Main_checkOrdering__4136366307(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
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
		_dollar___unused_12_13 := __t14
		_ = _dollar___unused_12_13
		__ffi_effect_arg_16 := message_10_9
		__ffi_effect_arg_17 := __local_var_9_8
		_dollar___unused_12_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		_ = _dollar___unused_12_12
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
		_dollar___unused_16_23 := __t24
		_ = _dollar___unused_16_23
		__ffi_effect_arg_26 := message_14_19
		__ffi_effect_arg_27 := __local_var_13_18
		_dollar___unused_16_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		_ = _dollar___unused_16_22
		__local_var_17_28 := (x_6_2.StrVal()) == (y_7_4.StrVal())
		result_18_29 := (__local_var_17_28) != (true)
		_ = result_18_29
		var __t31 string
		{
			if __local_var_17_28 {
				__t31 = "Expected: false\x0aActual:   true"
				goto end_branch_31
			}
		}
		{
			__t31 = "Expected: false\x0aActual:   false"
		}
	end_branch_31:
		message_19_30 := __t31
		__local_var_20_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_30))
		_ = __local_var_20_32
		var __t35 gopurs_runtime.Value
		if (result_18_29) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_20_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_34 := __t35
		_ = _dollar___unused_21_34
		__ffi_effect_arg_37 := message_19_30
		__ffi_effect_arg_38 := result_18_29
		_dollar___unused_21_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		_ = _dollar___unused_21_33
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
		_dollar___unused_25_44 := __t45
		_ = _dollar___unused_25_44
		__ffi_effect_arg_47 := message_23_40
		__ffi_effect_arg_48 := __local_var_22_39
		_dollar___unused_25_43 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_47, __ffi_effect_arg_48)
		_ = _dollar___unused_25_43
		__local_var_26_49 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
		result_27_50 := (__local_var_26_49) != (true)
		_ = result_27_50
		var __t52 string
		{
			if __local_var_26_49 {
				__t52 = "Expected: false\x0aActual:   true"
				goto end_branch_52
			}
		}
		{
			__t52 = "Expected: false\x0aActual:   false"
		}
	end_branch_52:
		message_28_51 := __t52
		__local_var_29_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_51))
		_ = __local_var_29_53
		var __t56 gopurs_runtime.Value
		if (result_27_50) != (true) {
			__t56 = gopurs_runtime.Apply(__local_var_29_53, gopurs_runtime.Value{})
		} else {
			__t56 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_55 := __t56
		_ = _dollar___unused_30_55
		__ffi_effect_arg_58 := message_28_51
		__ffi_effect_arg_59 := result_27_50
		_dollar___unused_30_54 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_58, __ffi_effect_arg_59)
		_ = _dollar___unused_30_54
		__local_var_31_60 := (x_6_2.StrVal()) > (y_7_4.StrVal())
		result_32_61 := (__local_var_31_60) != (true)
		_ = result_32_61
		var __t63 string
		{
			if __local_var_31_60 {
				__t63 = "Expected: false\x0aActual:   true"
				goto end_branch_63
			}
		}
		{
			__t63 = "Expected: false\x0aActual:   false"
		}
	end_branch_63:
		message_33_62 := __t63
		__local_var_34_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_62))
		_ = __local_var_34_64
		var __t67 gopurs_runtime.Value
		if (result_32_61) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_34_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_66 := __t67
		_ = _dollar___unused_35_66
		__ffi_effect_arg_69 := message_33_62
		__ffi_effect_arg_70 := result_32_61
		_dollar___unused_35_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _dollar___unused_35_65
		comparatorRef_36_71 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_73 := gopurs_runtime.AsEffectRef(comparatorRef_36_71)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		comparator_37_72 := refRd_val_73
		_dollar___unused_38_74 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_74
		partialRef_39_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_72, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_77 := gopurs_runtime.AsEffectRef(partialRef_39_75)
		refRd_st_77.Mu.Lock()
		refRd_val_77 := refRd_st_77.Val
		refRd_st_77.Mu.Unlock()
		partial_40_76 := refRd_val_77
		_ = partial_40_76
		_dollar___unused_41_78 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_78
		_dollar___unused_42_79 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_79
		_dollar___unused_43_80 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_76, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_80
		lessThanRef_44_81 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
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
		_dollar___unused_49_89 := __t90
		_ = _dollar___unused_49_89
		__ffi_effect_arg_92 := message_47_85
		__ffi_effect_arg_93 := __local_var_46_84
		_dollar___unused_49_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
		_ = _dollar___unused_49_88
		__local_var_50_94 := (gopurs_runtime.Apply(lessThan_45_82, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_51_95 := (__local_var_50_94) != (true)
		_ = result_51_95
		var __t97 string
		{
			if __local_var_50_94 {
				__t97 = "Expected: false\x0aActual:   true"
				goto end_branch_97
			}
		}
		{
			__t97 = "Expected: false\x0aActual:   false"
		}
	end_branch_97:
		message_52_96 := __t97
		__local_var_53_98 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_96))
		_ = __local_var_53_98
		var __t101 gopurs_runtime.Value
		if (result_51_95) != (true) {
			__t101 = gopurs_runtime.Apply(__local_var_53_98, gopurs_runtime.Value{})
		} else {
			__t101 = Get_Data_Unit_unit()
		}
		_dollar___unused_54_100 := __t101
		_ = _dollar___unused_54_100
		__ffi_effect_arg_103 := message_52_96
		__ffi_effect_arg_104 := result_51_95
		_dollar___unused_54_99 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_103, __ffi_effect_arg_104)
		_ = _dollar___unused_54_99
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
		_dollar___unused_58_109 := __t110
		_ = _dollar___unused_58_109
		__ffi_effect_arg_112 := message_56_106
		__ffi_effect_arg_113 := __local_var_55_105
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_112, __ffi_effect_arg_113)
	})
}
