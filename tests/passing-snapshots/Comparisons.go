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
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__156833608(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__337716003() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__337716003(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__390735183() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__390735183(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__311727631() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__311727631(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__1380916360() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__1380916360(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__4136366307() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__4136366307(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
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
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
			_dollar___unused_16_17 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_14_13), gopurs_runtime.Bool(result_13_12), gopurs_runtime.Value{})
			_ = _dollar___unused_16_17
			var __t_tag_21 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_21
			var __t_or_23 bool = true
			if !(uint32(__t_tag_21) == 1527465420) {
				var __t_tag_22 uint32 = uint32(expected_4.IntVal)
				_ = __t_tag_22
				__t_or_23 = (uint32(__t_tag_22) == 380165415) != (true)
			}
			__local_var_17_20 := __t_or_23
			_ = __local_var_17_20
			var __t_tag_25 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_25
			__local_var_18_24 := (uint32(__t_tag_25.IntVal) == 380165415) != (true)
			result_19_26 := (__local_var_18_24) == (__local_var_17_20)
			_ = result_19_26
			var __t28 string
			{
				if __local_var_17_20 {
					__t28 = "Expected: true"
					goto end_branch_28
				}
			}
			{
				__t28 = "Expected: false"
			}
		end_branch_28:
			var __t29 string
			{
				if __local_var_18_24 {
					__t29 = "\x0aActual:   true"
					goto end_branch_29
				}
			}
			{
				__t29 = "\x0aActual:   false"
			}
		end_branch_29:
			message_20_27 := gopurs_runtime.ConcatString(__t28, __t29)
			__local_var_21_30 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_27))
			_ = __local_var_21_30
			var __t33 gopurs_runtime.Value
			if (result_19_26) != (true) {
				__t33 = gopurs_runtime.Apply(__local_var_21_30, gopurs_runtime.Value{})
			} else {
				__t33 = Get_Data_Unit_unit()
			}
			_dollar___unused_22_32 := __t33
			_ = _dollar___unused_22_32
			_dollar___unused_22_31 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_20_27), gopurs_runtime.Bool(result_19_26), gopurs_runtime.Value{})
			_ = _dollar___unused_22_31
			var __t_tag_35 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_35
			__local_var_23_34 := (uint32(__t_tag_35) == 902936544)
			__local_var_24_36 := (gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_3, y_9_5).IntVal) != (0)
			result_25_37 := (__local_var_24_36) == (__local_var_23_34)
			_ = result_25_37
			var __t39 string
			{
				if __local_var_23_34 {
					__t39 = "Expected: true"
					goto end_branch_39
				}
			}
			{
				__t39 = "Expected: false"
			}
		end_branch_39:
			var __t40 string
			{
				if __local_var_24_36 {
					__t40 = "\x0aActual:   true"
					goto end_branch_40
				}
			}
			{
				__t40 = "\x0aActual:   false"
			}
		end_branch_40:
			message_26_38 := gopurs_runtime.ConcatString(__t39, __t40)
			__local_var_27_41 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_38))
			_ = __local_var_27_41
			var __t44 gopurs_runtime.Value
			if (result_25_37) != (true) {
				__t44 = gopurs_runtime.Apply(__local_var_27_41, gopurs_runtime.Value{})
			} else {
				__t44 = Get_Data_Unit_unit()
			}
			_dollar___unused_28_43 := __t44
			_ = _dollar___unused_28_43
			_dollar___unused_28_42 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_26_38), gopurs_runtime.Bool(result_25_37), gopurs_runtime.Value{})
			_ = _dollar___unused_28_42
			var __t_tag_46 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_46
			var __t_or_50 bool = true
			if !(uint32(__t_tag_46) == 1527465420) {
				var __t_tag_47 uint32 = uint32(expected_4.IntVal)
				_ = __t_tag_47
				var __t_or_49 bool = true
				if !(uint32(__t_tag_47) == 380165415) {
					var __t_tag_48 uint32 = uint32(expected_4.IntVal)
					_ = __t_tag_48
					__t_or_49 = (uint32(__t_tag_48) == 902936544) != (true)
				}
				__t_or_50 = __t_or_49
			}
			__local_var_29_45 := __t_or_50
			__local_var_30_51 := ((gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_3, y_9_5).IntVal) != (0)) != (true)
			result_31_52 := (__local_var_30_51) == (__local_var_29_45)
			_ = result_31_52
			var __t54 string
			{
				if __local_var_29_45 {
					__t54 = "Expected: true"
					goto end_branch_54
				}
			}
			{
				__t54 = "Expected: false"
			}
		end_branch_54:
			var __t55 string
			{
				if __local_var_30_51 {
					__t55 = "\x0aActual:   true"
					goto end_branch_55
				}
			}
			{
				__t55 = "\x0aActual:   false"
			}
		end_branch_55:
			message_32_53 := gopurs_runtime.ConcatString(__t54, __t55)
			__local_var_33_56 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_53))
			_ = __local_var_33_56
			var __t59 gopurs_runtime.Value
			if (result_31_52) != (true) {
				__t59 = gopurs_runtime.Apply(__local_var_33_56, gopurs_runtime.Value{})
			} else {
				__t59 = Get_Data_Unit_unit()
			}
			_dollar___unused_34_58 := __t59
			_ = _dollar___unused_34_58
			_dollar___unused_34_57 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_32_53), gopurs_runtime.Bool(result_31_52), gopurs_runtime.Value{})
			_ = _dollar___unused_34_57
			var __t_tag_61 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_61
			__local_var_35_60 := (uint32(__t_tag_61) == 1527465420) != (true)
			_ = __local_var_35_60
			var __t_tag_63 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_63
			__local_var_36_62 := (uint32(__t_tag_63.IntVal) == 1527465420) != (true)
			result_37_64 := (__local_var_36_62) == (__local_var_35_60)
			_ = result_37_64
			var __t66 string
			{
				if __local_var_35_60 {
					__t66 = "Expected: true"
					goto end_branch_66
				}
			}
			{
				__t66 = "Expected: false"
			}
		end_branch_66:
			var __t67 string
			{
				if __local_var_36_62 {
					__t67 = "\x0aActual:   true"
					goto end_branch_67
				}
			}
			{
				__t67 = "\x0aActual:   false"
			}
		end_branch_67:
			message_38_65 := gopurs_runtime.ConcatString(__t66, __t67)
			__local_var_39_68 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_65))
			_ = __local_var_39_68
			var __t71 gopurs_runtime.Value
			if (result_37_64) != (true) {
				__t71 = gopurs_runtime.Apply(__local_var_39_68, gopurs_runtime.Value{})
			} else {
				__t71 = Get_Data_Unit_unit()
			}
			_dollar___unused_40_70 := __t71
			_ = _dollar___unused_40_70
			_dollar___unused_40_69 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_38_65), gopurs_runtime.Bool(result_37_64), gopurs_runtime.Value{})
			_ = _dollar___unused_40_69
			var __t_tag_73 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_73
			__local_var_41_72 := (uint32(__t_tag_73) == 380165415)
			_ = __local_var_41_72
			var __t_tag_75 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_75
			__local_var_42_74 := (uint32(__t_tag_75.IntVal) == 380165415)
			result_43_76 := (__local_var_42_74) == (__local_var_41_72)
			_ = result_43_76
			var __t78 string
			{
				if __local_var_41_72 {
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
				if __local_var_42_74 {
					__t79 = "\x0aActual:   true"
					goto end_branch_79
				}
			}
			{
				__t79 = "\x0aActual:   false"
			}
		end_branch_79:
			message_44_77 := gopurs_runtime.ConcatString(__t78, __t79)
			__local_var_45_80 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_77))
			_ = __local_var_45_80
			var __t83 gopurs_runtime.Value
			if (result_43_76) != (true) {
				__t83 = gopurs_runtime.Apply(__local_var_45_80, gopurs_runtime.Value{})
			} else {
				__t83 = Get_Data_Unit_unit()
			}
			_dollar___unused_46_82 := __t83
			_ = _dollar___unused_46_82
			_dollar___unused_46_81 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_44_77), gopurs_runtime.Bool(result_43_76), gopurs_runtime.Value{})
			_ = _dollar___unused_46_81
			comparatorRef_47_84 := gopurs_runtime.NewEffectRef(dictOrd_0.V1)
			refRd_st_86 := gopurs_runtime.AsEffectRef(comparatorRef_47_84)
			refRd_st_86.Mu.Lock()
			refRd_val_86 := refRd_st_86.Val
			refRd_st_86.Mu.Unlock()
			comparator_48_85 := refRd_val_86
			_dollar___unused_49_87 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_48_85, x_8_3, y_9_5).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_49_87
			partialRef_50_88 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_48_85, x_8_3))
			refRd_st_90 := gopurs_runtime.AsEffectRef(partialRef_50_88)
			refRd_st_90.Mu.Lock()
			refRd_val_90 := refRd_st_90.Val
			refRd_st_90.Mu.Unlock()
			partial_51_89 := refRd_val_90
			_ = partial_51_89
			_dollar___unused_52_91 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_51_89, y_9_5).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_52_91
			_dollar___unused_53_92 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_51_89, x_8_3).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
			_ = _dollar___unused_53_92
			_dollar___unused_54_93 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_51_89, y_9_5).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_54_93
			lessThanRef_55_94 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_55 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t_tag_95 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, a2_55)
				_ = __t_tag_95
				return gopurs_runtime.Bool((uint32(__t_tag_95.IntVal) == 1527465420))
			}))
			refRd_st_97 := gopurs_runtime.AsEffectRef(lessThanRef_55_94)
			refRd_st_97.Mu.Lock()
			refRd_val_97 := refRd_st_97.Val
			refRd_st_97.Mu.Unlock()
			lessThan_56_96 := refRd_val_97
			_ = lessThan_56_96
			var __t_tag_99 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_99
			__local_var_57_98 := (uint32(__t_tag_99) == 1527465420)
			__local_var_58_100 := (gopurs_runtime.Apply(lessThan_56_96, y_9_5).IntVal) != (0)
			result_59_101 := (__local_var_58_100) == (__local_var_57_98)
			_ = result_59_101
			var __t103 string
			{
				if __local_var_57_98 {
					__t103 = "Expected: true"
					goto end_branch_103
				}
			}
			{
				__t103 = "Expected: false"
			}
		end_branch_103:
			var __t104 string
			{
				if __local_var_58_100 {
					__t104 = "\x0aActual:   true"
					goto end_branch_104
				}
			}
			{
				__t104 = "\x0aActual:   false"
			}
		end_branch_104:
			message_60_102 := gopurs_runtime.ConcatString(__t103, __t104)
			__local_var_61_105 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_102))
			_ = __local_var_61_105
			var __t108 gopurs_runtime.Value
			if (result_59_101) != (true) {
				__t108 = gopurs_runtime.Apply(__local_var_61_105, gopurs_runtime.Value{})
			} else {
				__t108 = Get_Data_Unit_unit()
			}
			_dollar___unused_62_107 := __t108
			_ = _dollar___unused_62_107
			_dollar___unused_62_106 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_60_102), gopurs_runtime.Bool(result_59_101), gopurs_runtime.Value{})
			_ = _dollar___unused_62_106
			__local_var_63_109 := (gopurs_runtime.Apply(lessThan_56_96, x_8_3).IntVal) != (0)
			result_64_110 := (__local_var_63_109) != (true)
			_ = result_64_110
			var __t112 string
			{
				if __local_var_63_109 {
					__t112 = "Expected: false\x0aActual:   true"
					goto end_branch_112
				}
			}
			{
				__t112 = "Expected: false\x0aActual:   false"
			}
		end_branch_112:
			message_65_111 := __t112
			__local_var_66_113 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_65_111))
			_ = __local_var_66_113
			var __t116 gopurs_runtime.Value
			if (result_64_110) != (true) {
				__t116 = gopurs_runtime.Apply(__local_var_66_113, gopurs_runtime.Value{})
			} else {
				__t116 = Get_Data_Unit_unit()
			}
			_dollar___unused_67_115 := __t116
			_ = _dollar___unused_67_115
			_dollar___unused_67_114 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_65_111), gopurs_runtime.Bool(result_64_110), gopurs_runtime.Value{})
			_ = _dollar___unused_67_114
			var __t_tag_118 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_118
			__local_var_68_117 := (uint32(__t_tag_118) == 1527465420)
			__local_var_69_119 := (gopurs_runtime.Apply(lessThan_56_96, y_9_5).IntVal) != (0)
			result_70_120 := (__local_var_69_119) == (__local_var_68_117)
			_ = result_70_120
			var __t122 string
			{
				if __local_var_68_117 {
					__t122 = "Expected: true"
					goto end_branch_122
				}
			}
			{
				__t122 = "Expected: false"
			}
		end_branch_122:
			var __t123 string
			{
				if __local_var_69_119 {
					__t123 = "\x0aActual:   true"
					goto end_branch_123
				}
			}
			{
				__t123 = "\x0aActual:   false"
			}
		end_branch_123:
			message_71_121 := gopurs_runtime.ConcatString(__t122, __t123)
			__local_var_72_124 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_71_121))
			_ = __local_var_72_124
			var __t126 gopurs_runtime.Value
			if (result_70_120) != (true) {
				__t126 = gopurs_runtime.Apply(__local_var_72_124, gopurs_runtime.Value{})
			} else {
				__t126 = Get_Data_Unit_unit()
			}
			_dollar___unused_73_125 := __t126
			_ = _dollar___unused_73_125
			return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_71_121), gopurs_runtime.Bool(result_70_120), gopurs_runtime.Value{})
		})
	})
}

//go:noinline
func Call_Main_checkOrdering__156833608(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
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
		_dollar___unused_13_13 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_11_10), gopurs_runtime.Bool(result_10_9), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		__local_var_14_16 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
		result_15_17 := (__local_var_14_16) != (true)
		_ = result_15_17
		var __t19 string
		{
			if __local_var_14_16 {
				__t19 = "Expected: false\x0aActual:   true"
				goto end_branch_19
			}
		}
		{
			__t19 = "Expected: false\x0aActual:   false"
		}
	end_branch_19:
		message_16_18 := __t19
		__local_var_17_20 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_18))
		_ = __local_var_17_20
		var __t23 gopurs_runtime.Value
		if (result_15_17) != (true) {
			__t23 = gopurs_runtime.Apply(__local_var_17_20, gopurs_runtime.Value{})
		} else {
			__t23 = Get_Data_Unit_unit()
		}
		_dollar___unused_18_22 := __t23
		_ = _dollar___unused_18_22
		_dollar___unused_18_21 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_16_18), gopurs_runtime.Bool(result_15_17), gopurs_runtime.Value{})
		_ = _dollar___unused_18_21
		__local_var_19_24 := (x_6_2.StrVal()) == (y_7_4.StrVal())
		result_20_25 := (__local_var_19_24) != (true)
		_ = result_20_25
		var __t27 string
		{
			if __local_var_19_24 {
				__t27 = "Expected: false\x0aActual:   true"
				goto end_branch_27
			}
		}
		{
			__t27 = "Expected: false\x0aActual:   false"
		}
	end_branch_27:
		message_21_26 := __t27
		__local_var_22_28 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_26))
		_ = __local_var_22_28
		var __t31 gopurs_runtime.Value
		if (result_20_25) != (true) {
			__t31 = gopurs_runtime.Apply(__local_var_22_28, gopurs_runtime.Value{})
		} else {
			__t31 = Get_Data_Unit_unit()
		}
		_dollar___unused_23_30 := __t31
		_ = _dollar___unused_23_30
		_dollar___unused_23_29 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_21_26), gopurs_runtime.Bool(result_20_25), gopurs_runtime.Value{})
		_ = _dollar___unused_23_29
		__local_var_24_32 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
		_ = __local_var_24_32
		var __t34 string
		{
			if __local_var_24_32 {
				__t34 = "Expected: true\x0aActual:   true"
				goto end_branch_34
			}
		}
		{
			__t34 = "Expected: true\x0aActual:   false"
		}
	end_branch_34:
		message_25_33 := __t34
		__local_var_26_35 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_33))
		_ = __local_var_26_35
		var __t38 gopurs_runtime.Value
		if (__local_var_24_32) != (true) {
			__t38 = gopurs_runtime.Apply(__local_var_26_35, gopurs_runtime.Value{})
		} else {
			__t38 = Get_Data_Unit_unit()
		}
		_dollar___unused_27_37 := __t38
		_ = _dollar___unused_27_37
		_dollar___unused_27_36 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_25_33), gopurs_runtime.Bool(__local_var_24_32), gopurs_runtime.Value{})
		_ = _dollar___unused_27_36
		__local_var_28_39 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
		_ = __local_var_28_39
		var __t41 string
		{
			if __local_var_28_39 {
				__t41 = "Expected: true\x0aActual:   true"
				goto end_branch_41
			}
		}
		{
			__t41 = "Expected: true\x0aActual:   false"
		}
	end_branch_41:
		message_29_40 := __t41
		__local_var_30_42 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_40))
		_ = __local_var_30_42
		var __t45 gopurs_runtime.Value
		if (__local_var_28_39) != (true) {
			__t45 = gopurs_runtime.Apply(__local_var_30_42, gopurs_runtime.Value{})
		} else {
			__t45 = Get_Data_Unit_unit()
		}
		_dollar___unused_31_44 := __t45
		_ = _dollar___unused_31_44
		_dollar___unused_31_43 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_29_40), gopurs_runtime.Bool(__local_var_28_39), gopurs_runtime.Value{})
		_ = _dollar___unused_31_43
		__local_var_32_46 := (x_6_2.StrVal()) > (y_7_4.StrVal())
		_ = __local_var_32_46
		var __t48 string
		{
			if __local_var_32_46 {
				__t48 = "Expected: true\x0aActual:   true"
				goto end_branch_48
			}
		}
		{
			__t48 = "Expected: true\x0aActual:   false"
		}
	end_branch_48:
		message_33_47 := __t48
		__local_var_34_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_47))
		_ = __local_var_34_49
		var __t52 gopurs_runtime.Value
		if (__local_var_32_46) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_34_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_51 := __t52
		_ = _dollar___unused_35_51
		_dollar___unused_35_50 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_47), gopurs_runtime.Bool(__local_var_32_46), gopurs_runtime.Value{})
		_ = _dollar___unused_35_50
		comparatorRef_36_53 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_55 := gopurs_runtime.AsEffectRef(comparatorRef_36_53)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		comparator_37_54 := refRd_val_55
		_dollar___unused_38_56 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_56
		partialRef_39_57 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_59 := gopurs_runtime.AsEffectRef(partialRef_39_57)
		refRd_st_59.Mu.Lock()
		refRd_val_59 := refRd_st_59.Val
		refRd_st_59.Mu.Unlock()
		partial_40_58 := refRd_val_59
		_ = partial_40_58
		_dollar___unused_41_60 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_60
		_dollar___unused_42_61 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_61
		_dollar___unused_43_62 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_62
		lessThanRef_44_63 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
		}))
		refRd_st_65 := gopurs_runtime.AsEffectRef(lessThanRef_44_63)
		refRd_st_65.Mu.Lock()
		refRd_val_65 := refRd_st_65.Val
		refRd_st_65.Mu.Unlock()
		lessThan_45_64 := refRd_val_65
		__local_var_46_66 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_47_67 := (__local_var_46_66) != (true)
		_ = result_47_67
		var __t69 string
		{
			if __local_var_46_66 {
				__t69 = "Expected: false\x0aActual:   true"
				goto end_branch_69
			}
		}
		{
			__t69 = "Expected: false\x0aActual:   false"
		}
	end_branch_69:
		message_48_68 := __t69
		__local_var_49_70 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_68))
		_ = __local_var_49_70
		var __t73 gopurs_runtime.Value
		if (result_47_67) != (true) {
			__t73 = gopurs_runtime.Apply(__local_var_49_70, gopurs_runtime.Value{})
		} else {
			__t73 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_72 := __t73
		_ = _dollar___unused_50_72
		_dollar___unused_50_71 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_48_68), gopurs_runtime.Bool(result_47_67), gopurs_runtime.Value{})
		_ = _dollar___unused_50_71
		__local_var_51_74 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_52_75 := (__local_var_51_74) != (true)
		_ = result_52_75
		var __t77 string
		{
			if __local_var_51_74 {
				__t77 = "Expected: false\x0aActual:   true"
				goto end_branch_77
			}
		}
		{
			__t77 = "Expected: false\x0aActual:   false"
		}
	end_branch_77:
		message_53_76 := __t77
		__local_var_54_78 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_76))
		_ = __local_var_54_78
		var __t81 gopurs_runtime.Value
		if (result_52_75) != (true) {
			__t81 = gopurs_runtime.Apply(__local_var_54_78, gopurs_runtime.Value{})
		} else {
			__t81 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_80 := __t81
		_ = _dollar___unused_55_80
		_dollar___unused_55_79 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_53_76), gopurs_runtime.Bool(result_52_75), gopurs_runtime.Value{})
		_ = _dollar___unused_55_79
		__local_var_56_82 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_57_83 := (__local_var_56_82) != (true)
		_ = result_57_83
		var __t85 string
		{
			if __local_var_56_82 {
				__t85 = "Expected: false\x0aActual:   true"
				goto end_branch_85
			}
		}
		{
			__t85 = "Expected: false\x0aActual:   false"
		}
	end_branch_85:
		message_58_84 := __t85
		__local_var_59_86 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_84))
		_ = __local_var_59_86
		var __t88 gopurs_runtime.Value
		if (result_57_83) != (true) {
			__t88 = gopurs_runtime.Apply(__local_var_59_86, gopurs_runtime.Value{})
		} else {
			__t88 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_87 := __t88
		_ = _dollar___unused_60_87
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_58_84), gopurs_runtime.Bool(result_57_83), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkOrdering__337716003(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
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
		_dollar___unused_12_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_10_9), gopurs_runtime.Bool(__local_var_9_8), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		__local_var_13_15 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
		_ = __local_var_13_15
		var __t17 string
		{
			if __local_var_13_15 {
				__t17 = "Expected: true\x0aActual:   true"
				goto end_branch_17
			}
		}
		{
			__t17 = "Expected: true\x0aActual:   false"
		}
	end_branch_17:
		message_14_16 := __t17
		__local_var_15_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_16))
		_ = __local_var_15_18
		var __t21 gopurs_runtime.Value
		if (__local_var_13_15) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_15_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_20 := __t21
		_ = _dollar___unused_16_20
		_dollar___unused_16_19 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_14_16), gopurs_runtime.Bool(__local_var_13_15), gopurs_runtime.Value{})
		_ = _dollar___unused_16_19
		__local_var_17_22 := (x_6_2.StrVal()) == (y_7_4.StrVal())
		result_18_23 := (__local_var_17_22) != (true)
		_ = result_18_23
		var __t25 string
		{
			if __local_var_17_22 {
				__t25 = "Expected: false\x0aActual:   true"
				goto end_branch_25
			}
		}
		{
			__t25 = "Expected: false\x0aActual:   false"
		}
	end_branch_25:
		message_19_24 := __t25
		__local_var_20_26 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_24))
		_ = __local_var_20_26
		var __t29 gopurs_runtime.Value
		if (result_18_23) != (true) {
			__t29 = gopurs_runtime.Apply(__local_var_20_26, gopurs_runtime.Value{})
		} else {
			__t29 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_28 := __t29
		_ = _dollar___unused_21_28
		_dollar___unused_21_27 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_19_24), gopurs_runtime.Bool(result_18_23), gopurs_runtime.Value{})
		_ = _dollar___unused_21_27
		__local_var_22_30 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
		_ = __local_var_22_30
		var __t32 string
		{
			if __local_var_22_30 {
				__t32 = "Expected: true\x0aActual:   true"
				goto end_branch_32
			}
		}
		{
			__t32 = "Expected: true\x0aActual:   false"
		}
	end_branch_32:
		message_23_31 := __t32
		__local_var_24_33 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_31))
		_ = __local_var_24_33
		var __t36 gopurs_runtime.Value
		if (__local_var_22_30) != (true) {
			__t36 = gopurs_runtime.Apply(__local_var_24_33, gopurs_runtime.Value{})
		} else {
			__t36 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_35 := __t36
		_ = _dollar___unused_25_35
		_dollar___unused_25_34 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_31), gopurs_runtime.Bool(__local_var_22_30), gopurs_runtime.Value{})
		_ = _dollar___unused_25_34
		__local_var_26_37 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
		result_27_38 := (__local_var_26_37) != (true)
		_ = result_27_38
		var __t40 string
		{
			if __local_var_26_37 {
				__t40 = "Expected: false\x0aActual:   true"
				goto end_branch_40
			}
		}
		{
			__t40 = "Expected: false\x0aActual:   false"
		}
	end_branch_40:
		message_28_39 := __t40
		__local_var_29_41 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_39))
		_ = __local_var_29_41
		var __t44 gopurs_runtime.Value
		if (result_27_38) != (true) {
			__t44 = gopurs_runtime.Apply(__local_var_29_41, gopurs_runtime.Value{})
		} else {
			__t44 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_43 := __t44
		_ = _dollar___unused_30_43
		_dollar___unused_30_42 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_39), gopurs_runtime.Bool(result_27_38), gopurs_runtime.Value{})
		_ = _dollar___unused_30_42
		__local_var_31_45 := (x_6_2.StrVal()) > (y_7_4.StrVal())
		result_32_46 := (__local_var_31_45) != (true)
		_ = result_32_46
		var __t48 string
		{
			if __local_var_31_45 {
				__t48 = "Expected: false\x0aActual:   true"
				goto end_branch_48
			}
		}
		{
			__t48 = "Expected: false\x0aActual:   false"
		}
	end_branch_48:
		message_33_47 := __t48
		__local_var_34_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_47))
		_ = __local_var_34_49
		var __t52 gopurs_runtime.Value
		if (result_32_46) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_34_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_51 := __t52
		_ = _dollar___unused_35_51
		_dollar___unused_35_50 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_47), gopurs_runtime.Bool(result_32_46), gopurs_runtime.Value{})
		_ = _dollar___unused_35_50
		comparatorRef_36_53 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_55 := gopurs_runtime.AsEffectRef(comparatorRef_36_53)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		comparator_37_54 := refRd_val_55
		_dollar___unused_38_56 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_56
		partialRef_39_57 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_59 := gopurs_runtime.AsEffectRef(partialRef_39_57)
		refRd_st_59.Mu.Lock()
		refRd_val_59 := refRd_st_59.Val
		refRd_st_59.Mu.Unlock()
		partial_40_58 := refRd_val_59
		_ = partial_40_58
		_dollar___unused_41_60 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_60
		_dollar___unused_42_61 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_61
		_dollar___unused_43_62 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_62
		lessThanRef_44_63 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
		}))
		refRd_st_65 := gopurs_runtime.AsEffectRef(lessThanRef_44_63)
		refRd_st_65.Mu.Lock()
		refRd_val_65 := refRd_st_65.Val
		refRd_st_65.Mu.Unlock()
		lessThan_45_64 := refRd_val_65
		__local_var_46_66 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		_ = __local_var_46_66
		var __t68 string
		{
			if __local_var_46_66 {
				__t68 = "Expected: true\x0aActual:   true"
				goto end_branch_68
			}
		}
		{
			__t68 = "Expected: true\x0aActual:   false"
		}
	end_branch_68:
		message_47_67 := __t68
		__local_var_48_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_67))
		_ = __local_var_48_69
		var __t72 gopurs_runtime.Value
		if (__local_var_46_66) != (true) {
			__t72 = gopurs_runtime.Apply(__local_var_48_69, gopurs_runtime.Value{})
		} else {
			__t72 = Get_Data_Unit_unit()
		}
		_dollar___unused_49_71 := __t72
		_ = _dollar___unused_49_71
		_dollar___unused_49_70 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_47_67), gopurs_runtime.Bool(__local_var_46_66), gopurs_runtime.Value{})
		_ = _dollar___unused_49_70
		__local_var_50_73 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_51_74 := (__local_var_50_73) != (true)
		_ = result_51_74
		var __t76 string
		{
			if __local_var_50_73 {
				__t76 = "Expected: false\x0aActual:   true"
				goto end_branch_76
			}
		}
		{
			__t76 = "Expected: false\x0aActual:   false"
		}
	end_branch_76:
		message_52_75 := __t76
		__local_var_53_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_75))
		_ = __local_var_53_77
		var __t80 gopurs_runtime.Value
		if (result_51_74) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_53_77, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_dollar___unused_54_79 := __t80
		_ = _dollar___unused_54_79
		_dollar___unused_54_78 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_52_75), gopurs_runtime.Bool(result_51_74), gopurs_runtime.Value{})
		_ = _dollar___unused_54_78
		__local_var_55_81 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		_ = __local_var_55_81
		var __t83 string
		{
			if __local_var_55_81 {
				__t83 = "Expected: true\x0aActual:   true"
				goto end_branch_83
			}
		}
		{
			__t83 = "Expected: true\x0aActual:   false"
		}
	end_branch_83:
		message_56_82 := __t83
		__local_var_57_84 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_82))
		_ = __local_var_57_84
		var __t86 gopurs_runtime.Value
		if (__local_var_55_81) != (true) {
			__t86 = gopurs_runtime.Apply(__local_var_57_84, gopurs_runtime.Value{})
		} else {
			__t86 = Get_Data_Unit_unit()
		}
		_dollar___unused_58_85 := __t86
		_ = _dollar___unused_58_85
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_56_82), gopurs_runtime.Bool(__local_var_55_81), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkOrdering__390735183(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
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
		_dollar___unused_13_13 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_11_10), gopurs_runtime.Bool(result_10_9), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		__local_var_14_16 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
		_ = __local_var_14_16
		var __t18 string
		{
			if __local_var_14_16 {
				__t18 = "Expected: true\x0aActual:   true"
				goto end_branch_18
			}
		}
		{
			__t18 = "Expected: true\x0aActual:   false"
		}
	end_branch_18:
		message_15_17 := __t18
		__local_var_16_19 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_17))
		_ = __local_var_16_19
		var __t22 gopurs_runtime.Value
		if (__local_var_14_16) != (true) {
			__t22 = gopurs_runtime.Apply(__local_var_16_19, gopurs_runtime.Value{})
		} else {
			__t22 = Get_Data_Unit_unit()
		}
		_dollar___unused_17_21 := __t22
		_ = _dollar___unused_17_21
		_dollar___unused_17_20 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_15_17), gopurs_runtime.Bool(__local_var_14_16), gopurs_runtime.Value{})
		_ = _dollar___unused_17_20
		__local_var_18_23 := (x_6_2.StrVal()) == (y_7_4.StrVal())
		_ = __local_var_18_23
		var __t25 string
		{
			if __local_var_18_23 {
				__t25 = "Expected: true\x0aActual:   true"
				goto end_branch_25
			}
		}
		{
			__t25 = "Expected: true\x0aActual:   false"
		}
	end_branch_25:
		message_19_24 := __t25
		__local_var_20_26 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_24))
		_ = __local_var_20_26
		var __t29 gopurs_runtime.Value
		if (__local_var_18_23) != (true) {
			__t29 = gopurs_runtime.Apply(__local_var_20_26, gopurs_runtime.Value{})
		} else {
			__t29 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_28 := __t29
		_ = _dollar___unused_21_28
		_dollar___unused_21_27 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_19_24), gopurs_runtime.Bool(__local_var_18_23), gopurs_runtime.Value{})
		_ = _dollar___unused_21_27
		__local_var_22_30 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
		result_23_31 := (__local_var_22_30) != (true)
		_ = result_23_31
		var __t33 string
		{
			if __local_var_22_30 {
				__t33 = "Expected: false\x0aActual:   true"
				goto end_branch_33
			}
		}
		{
			__t33 = "Expected: false\x0aActual:   false"
		}
	end_branch_33:
		message_24_32 := __t33
		__local_var_25_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_32))
		_ = __local_var_25_34
		var __t37 gopurs_runtime.Value
		if (result_23_31) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_25_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_36 := __t37
		_ = _dollar___unused_26_36
		_dollar___unused_26_35 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_24_32), gopurs_runtime.Bool(result_23_31), gopurs_runtime.Value{})
		_ = _dollar___unused_26_35
		__local_var_27_38 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
		_ = __local_var_27_38
		var __t40 string
		{
			if __local_var_27_38 {
				__t40 = "Expected: true\x0aActual:   true"
				goto end_branch_40
			}
		}
		{
			__t40 = "Expected: true\x0aActual:   false"
		}
	end_branch_40:
		message_28_39 := __t40
		__local_var_29_41 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_39))
		_ = __local_var_29_41
		var __t44 gopurs_runtime.Value
		if (__local_var_27_38) != (true) {
			__t44 = gopurs_runtime.Apply(__local_var_29_41, gopurs_runtime.Value{})
		} else {
			__t44 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_43 := __t44
		_ = _dollar___unused_30_43
		_dollar___unused_30_42 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_39), gopurs_runtime.Bool(__local_var_27_38), gopurs_runtime.Value{})
		_ = _dollar___unused_30_42
		__local_var_31_45 := (x_6_2.StrVal()) > (y_7_4.StrVal())
		result_32_46 := (__local_var_31_45) != (true)
		_ = result_32_46
		var __t48 string
		{
			if __local_var_31_45 {
				__t48 = "Expected: false\x0aActual:   true"
				goto end_branch_48
			}
		}
		{
			__t48 = "Expected: false\x0aActual:   false"
		}
	end_branch_48:
		message_33_47 := __t48
		__local_var_34_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_47))
		_ = __local_var_34_49
		var __t52 gopurs_runtime.Value
		if (result_32_46) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_34_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_51 := __t52
		_ = _dollar___unused_35_51
		_dollar___unused_35_50 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_47), gopurs_runtime.Bool(result_32_46), gopurs_runtime.Value{})
		_ = _dollar___unused_35_50
		comparatorRef_36_53 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_55 := gopurs_runtime.AsEffectRef(comparatorRef_36_53)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		comparator_37_54 := refRd_val_55
		_dollar___unused_38_56 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_56
		partialRef_39_57 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_59 := gopurs_runtime.AsEffectRef(partialRef_39_57)
		refRd_st_59.Mu.Lock()
		refRd_val_59 := refRd_st_59.Val
		refRd_st_59.Mu.Unlock()
		partial_40_58 := refRd_val_59
		_ = partial_40_58
		_dollar___unused_41_60 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_60
		_dollar___unused_42_61 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_61
		_dollar___unused_43_62 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_62
		lessThanRef_44_63 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
		}))
		refRd_st_65 := gopurs_runtime.AsEffectRef(lessThanRef_44_63)
		refRd_st_65.Mu.Lock()
		refRd_val_65 := refRd_st_65.Val
		refRd_st_65.Mu.Unlock()
		lessThan_45_64 := refRd_val_65
		__local_var_46_66 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_47_67 := (__local_var_46_66) != (true)
		_ = result_47_67
		var __t69 string
		{
			if __local_var_46_66 {
				__t69 = "Expected: false\x0aActual:   true"
				goto end_branch_69
			}
		}
		{
			__t69 = "Expected: false\x0aActual:   false"
		}
	end_branch_69:
		message_48_68 := __t69
		__local_var_49_70 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_68))
		_ = __local_var_49_70
		var __t73 gopurs_runtime.Value
		if (result_47_67) != (true) {
			__t73 = gopurs_runtime.Apply(__local_var_49_70, gopurs_runtime.Value{})
		} else {
			__t73 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_72 := __t73
		_ = _dollar___unused_50_72
		_dollar___unused_50_71 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_48_68), gopurs_runtime.Bool(result_47_67), gopurs_runtime.Value{})
		_ = _dollar___unused_50_71
		__local_var_51_74 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_52_75 := (__local_var_51_74) != (true)
		_ = result_52_75
		var __t77 string
		{
			if __local_var_51_74 {
				__t77 = "Expected: false\x0aActual:   true"
				goto end_branch_77
			}
		}
		{
			__t77 = "Expected: false\x0aActual:   false"
		}
	end_branch_77:
		message_53_76 := __t77
		__local_var_54_78 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_76))
		_ = __local_var_54_78
		var __t81 gopurs_runtime.Value
		if (result_52_75) != (true) {
			__t81 = gopurs_runtime.Apply(__local_var_54_78, gopurs_runtime.Value{})
		} else {
			__t81 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_80 := __t81
		_ = _dollar___unused_55_80
		_dollar___unused_55_79 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_53_76), gopurs_runtime.Bool(result_52_75), gopurs_runtime.Value{})
		_ = _dollar___unused_55_79
		__local_var_56_82 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_57_83 := (__local_var_56_82) != (true)
		_ = result_57_83
		var __t85 string
		{
			if __local_var_56_82 {
				__t85 = "Expected: false\x0aActual:   true"
				goto end_branch_85
			}
		}
		{
			__t85 = "Expected: false\x0aActual:   false"
		}
	end_branch_85:
		message_58_84 := __t85
		__local_var_59_86 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_84))
		_ = __local_var_59_86
		var __t88 gopurs_runtime.Value
		if (result_57_83) != (true) {
			__t88 = gopurs_runtime.Apply(__local_var_59_86, gopurs_runtime.Value{})
		} else {
			__t88 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_87 := __t88
		_ = _dollar___unused_60_87
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_58_84), gopurs_runtime.Bool(result_57_83), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkOrdering__311727631(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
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
		_dollar___unused_13_13 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_11_10), gopurs_runtime.Bool(result_10_9), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		__local_var_14_16 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
		_ = __local_var_14_16
		var __t18 string
		{
			if __local_var_14_16 {
				__t18 = "Expected: true\x0aActual:   true"
				goto end_branch_18
			}
		}
		{
			__t18 = "Expected: true\x0aActual:   false"
		}
	end_branch_18:
		message_15_17 := __t18
		__local_var_16_19 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_17))
		_ = __local_var_16_19
		var __t22 gopurs_runtime.Value
		if (__local_var_14_16) != (true) {
			__t22 = gopurs_runtime.Apply(__local_var_16_19, gopurs_runtime.Value{})
		} else {
			__t22 = Get_Data_Unit_unit()
		}
		_dollar___unused_17_21 := __t22
		_ = _dollar___unused_17_21
		_dollar___unused_17_20 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_15_17), gopurs_runtime.Bool(__local_var_14_16), gopurs_runtime.Value{})
		_ = _dollar___unused_17_20
		__local_var_18_23 := (x_6_2.StrVal()) == (y_7_4.StrVal())
		_ = __local_var_18_23
		var __t25 string
		{
			if __local_var_18_23 {
				__t25 = "Expected: true\x0aActual:   true"
				goto end_branch_25
			}
		}
		{
			__t25 = "Expected: true\x0aActual:   false"
		}
	end_branch_25:
		message_19_24 := __t25
		__local_var_20_26 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_24))
		_ = __local_var_20_26
		var __t29 gopurs_runtime.Value
		if (__local_var_18_23) != (true) {
			__t29 = gopurs_runtime.Apply(__local_var_20_26, gopurs_runtime.Value{})
		} else {
			__t29 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_28 := __t29
		_ = _dollar___unused_21_28
		_dollar___unused_21_27 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_19_24), gopurs_runtime.Bool(__local_var_18_23), gopurs_runtime.Value{})
		_ = _dollar___unused_21_27
		__local_var_22_30 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
		result_23_31 := (__local_var_22_30) != (true)
		_ = result_23_31
		var __t33 string
		{
			if __local_var_22_30 {
				__t33 = "Expected: false\x0aActual:   true"
				goto end_branch_33
			}
		}
		{
			__t33 = "Expected: false\x0aActual:   false"
		}
	end_branch_33:
		message_24_32 := __t33
		__local_var_25_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_32))
		_ = __local_var_25_34
		var __t37 gopurs_runtime.Value
		if (result_23_31) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_25_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_36 := __t37
		_ = _dollar___unused_26_36
		_dollar___unused_26_35 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_24_32), gopurs_runtime.Bool(result_23_31), gopurs_runtime.Value{})
		_ = _dollar___unused_26_35
		__local_var_27_38 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
		_ = __local_var_27_38
		var __t40 string
		{
			if __local_var_27_38 {
				__t40 = "Expected: true\x0aActual:   true"
				goto end_branch_40
			}
		}
		{
			__t40 = "Expected: true\x0aActual:   false"
		}
	end_branch_40:
		message_28_39 := __t40
		__local_var_29_41 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_39))
		_ = __local_var_29_41
		var __t44 gopurs_runtime.Value
		if (__local_var_27_38) != (true) {
			__t44 = gopurs_runtime.Apply(__local_var_29_41, gopurs_runtime.Value{})
		} else {
			__t44 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_43 := __t44
		_ = _dollar___unused_30_43
		_dollar___unused_30_42 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_39), gopurs_runtime.Bool(__local_var_27_38), gopurs_runtime.Value{})
		_ = _dollar___unused_30_42
		__local_var_31_45 := (x_6_2.StrVal()) > (y_7_4.StrVal())
		result_32_46 := (__local_var_31_45) != (true)
		_ = result_32_46
		var __t48 string
		{
			if __local_var_31_45 {
				__t48 = "Expected: false\x0aActual:   true"
				goto end_branch_48
			}
		}
		{
			__t48 = "Expected: false\x0aActual:   false"
		}
	end_branch_48:
		message_33_47 := __t48
		__local_var_34_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_47))
		_ = __local_var_34_49
		var __t52 gopurs_runtime.Value
		if (result_32_46) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_34_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_51 := __t52
		_ = _dollar___unused_35_51
		_dollar___unused_35_50 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_47), gopurs_runtime.Bool(result_32_46), gopurs_runtime.Value{})
		_ = _dollar___unused_35_50
		comparatorRef_36_53 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_55 := gopurs_runtime.AsEffectRef(comparatorRef_36_53)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		comparator_37_54 := refRd_val_55
		_dollar___unused_38_56 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_56
		partialRef_39_57 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_59 := gopurs_runtime.AsEffectRef(partialRef_39_57)
		refRd_st_59.Mu.Lock()
		refRd_val_59 := refRd_st_59.Val
		refRd_st_59.Mu.Unlock()
		partial_40_58 := refRd_val_59
		_ = partial_40_58
		_dollar___unused_41_60 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_60
		_dollar___unused_42_61 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_61
		_dollar___unused_43_62 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_62
		lessThanRef_44_63 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
		}))
		refRd_st_65 := gopurs_runtime.AsEffectRef(lessThanRef_44_63)
		refRd_st_65.Mu.Lock()
		refRd_val_65 := refRd_st_65.Val
		refRd_st_65.Mu.Unlock()
		lessThan_45_64 := refRd_val_65
		__local_var_46_66 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_47_67 := (__local_var_46_66) != (true)
		_ = result_47_67
		var __t69 string
		{
			if __local_var_46_66 {
				__t69 = "Expected: false\x0aActual:   true"
				goto end_branch_69
			}
		}
		{
			__t69 = "Expected: false\x0aActual:   false"
		}
	end_branch_69:
		message_48_68 := __t69
		__local_var_49_70 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_68))
		_ = __local_var_49_70
		var __t73 gopurs_runtime.Value
		if (result_47_67) != (true) {
			__t73 = gopurs_runtime.Apply(__local_var_49_70, gopurs_runtime.Value{})
		} else {
			__t73 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_72 := __t73
		_ = _dollar___unused_50_72
		_dollar___unused_50_71 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_48_68), gopurs_runtime.Bool(result_47_67), gopurs_runtime.Value{})
		_ = _dollar___unused_50_71
		__local_var_51_74 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_52_75 := (__local_var_51_74) != (true)
		_ = result_52_75
		var __t77 string
		{
			if __local_var_51_74 {
				__t77 = "Expected: false\x0aActual:   true"
				goto end_branch_77
			}
		}
		{
			__t77 = "Expected: false\x0aActual:   false"
		}
	end_branch_77:
		message_53_76 := __t77
		__local_var_54_78 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_76))
		_ = __local_var_54_78
		var __t81 gopurs_runtime.Value
		if (result_52_75) != (true) {
			__t81 = gopurs_runtime.Apply(__local_var_54_78, gopurs_runtime.Value{})
		} else {
			__t81 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_80 := __t81
		_ = _dollar___unused_55_80
		_dollar___unused_55_79 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_53_76), gopurs_runtime.Bool(result_52_75), gopurs_runtime.Value{})
		_ = _dollar___unused_55_79
		__local_var_56_82 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_57_83 := (__local_var_56_82) != (true)
		_ = result_57_83
		var __t85 string
		{
			if __local_var_56_82 {
				__t85 = "Expected: false\x0aActual:   true"
				goto end_branch_85
			}
		}
		{
			__t85 = "Expected: false\x0aActual:   false"
		}
	end_branch_85:
		message_58_84 := __t85
		__local_var_59_86 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_84))
		_ = __local_var_59_86
		var __t88 gopurs_runtime.Value
		if (result_57_83) != (true) {
			__t88 = gopurs_runtime.Apply(__local_var_59_86, gopurs_runtime.Value{})
		} else {
			__t88 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_87 := __t88
		_ = _dollar___unused_60_87
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_58_84), gopurs_runtime.Bool(result_57_83), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkOrdering__1380916360(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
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
		_dollar___unused_13_13 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_11_10), gopurs_runtime.Bool(result_10_9), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		__local_var_14_16 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
		result_15_17 := (__local_var_14_16) != (true)
		_ = result_15_17
		var __t19 string
		{
			if __local_var_14_16 {
				__t19 = "Expected: false\x0aActual:   true"
				goto end_branch_19
			}
		}
		{
			__t19 = "Expected: false\x0aActual:   false"
		}
	end_branch_19:
		message_16_18 := __t19
		__local_var_17_20 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_18))
		_ = __local_var_17_20
		var __t23 gopurs_runtime.Value
		if (result_15_17) != (true) {
			__t23 = gopurs_runtime.Apply(__local_var_17_20, gopurs_runtime.Value{})
		} else {
			__t23 = Get_Data_Unit_unit()
		}
		_dollar___unused_18_22 := __t23
		_ = _dollar___unused_18_22
		_dollar___unused_18_21 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_16_18), gopurs_runtime.Bool(result_15_17), gopurs_runtime.Value{})
		_ = _dollar___unused_18_21
		__local_var_19_24 := (x_6_2.StrVal()) == (y_7_4.StrVal())
		result_20_25 := (__local_var_19_24) != (true)
		_ = result_20_25
		var __t27 string
		{
			if __local_var_19_24 {
				__t27 = "Expected: false\x0aActual:   true"
				goto end_branch_27
			}
		}
		{
			__t27 = "Expected: false\x0aActual:   false"
		}
	end_branch_27:
		message_21_26 := __t27
		__local_var_22_28 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_26))
		_ = __local_var_22_28
		var __t31 gopurs_runtime.Value
		if (result_20_25) != (true) {
			__t31 = gopurs_runtime.Apply(__local_var_22_28, gopurs_runtime.Value{})
		} else {
			__t31 = Get_Data_Unit_unit()
		}
		_dollar___unused_23_30 := __t31
		_ = _dollar___unused_23_30
		_dollar___unused_23_29 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_21_26), gopurs_runtime.Bool(result_20_25), gopurs_runtime.Value{})
		_ = _dollar___unused_23_29
		__local_var_24_32 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
		_ = __local_var_24_32
		var __t34 string
		{
			if __local_var_24_32 {
				__t34 = "Expected: true\x0aActual:   true"
				goto end_branch_34
			}
		}
		{
			__t34 = "Expected: true\x0aActual:   false"
		}
	end_branch_34:
		message_25_33 := __t34
		__local_var_26_35 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_33))
		_ = __local_var_26_35
		var __t38 gopurs_runtime.Value
		if (__local_var_24_32) != (true) {
			__t38 = gopurs_runtime.Apply(__local_var_26_35, gopurs_runtime.Value{})
		} else {
			__t38 = Get_Data_Unit_unit()
		}
		_dollar___unused_27_37 := __t38
		_ = _dollar___unused_27_37
		_dollar___unused_27_36 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_25_33), gopurs_runtime.Bool(__local_var_24_32), gopurs_runtime.Value{})
		_ = _dollar___unused_27_36
		__local_var_28_39 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
		_ = __local_var_28_39
		var __t41 string
		{
			if __local_var_28_39 {
				__t41 = "Expected: true\x0aActual:   true"
				goto end_branch_41
			}
		}
		{
			__t41 = "Expected: true\x0aActual:   false"
		}
	end_branch_41:
		message_29_40 := __t41
		__local_var_30_42 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_40))
		_ = __local_var_30_42
		var __t45 gopurs_runtime.Value
		if (__local_var_28_39) != (true) {
			__t45 = gopurs_runtime.Apply(__local_var_30_42, gopurs_runtime.Value{})
		} else {
			__t45 = Get_Data_Unit_unit()
		}
		_dollar___unused_31_44 := __t45
		_ = _dollar___unused_31_44
		_dollar___unused_31_43 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_29_40), gopurs_runtime.Bool(__local_var_28_39), gopurs_runtime.Value{})
		_ = _dollar___unused_31_43
		__local_var_32_46 := (x_6_2.StrVal()) > (y_7_4.StrVal())
		_ = __local_var_32_46
		var __t48 string
		{
			if __local_var_32_46 {
				__t48 = "Expected: true\x0aActual:   true"
				goto end_branch_48
			}
		}
		{
			__t48 = "Expected: true\x0aActual:   false"
		}
	end_branch_48:
		message_33_47 := __t48
		__local_var_34_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_47))
		_ = __local_var_34_49
		var __t52 gopurs_runtime.Value
		if (__local_var_32_46) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_34_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_51 := __t52
		_ = _dollar___unused_35_51
		_dollar___unused_35_50 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_47), gopurs_runtime.Bool(__local_var_32_46), gopurs_runtime.Value{})
		_ = _dollar___unused_35_50
		comparatorRef_36_53 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_55 := gopurs_runtime.AsEffectRef(comparatorRef_36_53)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		comparator_37_54 := refRd_val_55
		_dollar___unused_38_56 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_56
		partialRef_39_57 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_59 := gopurs_runtime.AsEffectRef(partialRef_39_57)
		refRd_st_59.Mu.Lock()
		refRd_val_59 := refRd_st_59.Val
		refRd_st_59.Mu.Unlock()
		partial_40_58 := refRd_val_59
		_ = partial_40_58
		_dollar___unused_41_60 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_60
		_dollar___unused_42_61 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_61
		_dollar___unused_43_62 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_62
		lessThanRef_44_63 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
		}))
		refRd_st_65 := gopurs_runtime.AsEffectRef(lessThanRef_44_63)
		refRd_st_65.Mu.Lock()
		refRd_val_65 := refRd_st_65.Val
		refRd_st_65.Mu.Unlock()
		lessThan_45_64 := refRd_val_65
		__local_var_46_66 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_47_67 := (__local_var_46_66) != (true)
		_ = result_47_67
		var __t69 string
		{
			if __local_var_46_66 {
				__t69 = "Expected: false\x0aActual:   true"
				goto end_branch_69
			}
		}
		{
			__t69 = "Expected: false\x0aActual:   false"
		}
	end_branch_69:
		message_48_68 := __t69
		__local_var_49_70 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_68))
		_ = __local_var_49_70
		var __t73 gopurs_runtime.Value
		if (result_47_67) != (true) {
			__t73 = gopurs_runtime.Apply(__local_var_49_70, gopurs_runtime.Value{})
		} else {
			__t73 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_72 := __t73
		_ = _dollar___unused_50_72
		_dollar___unused_50_71 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_48_68), gopurs_runtime.Bool(result_47_67), gopurs_runtime.Value{})
		_ = _dollar___unused_50_71
		__local_var_51_74 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_52_75 := (__local_var_51_74) != (true)
		_ = result_52_75
		var __t77 string
		{
			if __local_var_51_74 {
				__t77 = "Expected: false\x0aActual:   true"
				goto end_branch_77
			}
		}
		{
			__t77 = "Expected: false\x0aActual:   false"
		}
	end_branch_77:
		message_53_76 := __t77
		__local_var_54_78 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_53_76))
		_ = __local_var_54_78
		var __t81 gopurs_runtime.Value
		if (result_52_75) != (true) {
			__t81 = gopurs_runtime.Apply(__local_var_54_78, gopurs_runtime.Value{})
		} else {
			__t81 = Get_Data_Unit_unit()
		}
		_dollar___unused_55_80 := __t81
		_ = _dollar___unused_55_80
		_dollar___unused_55_79 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_53_76), gopurs_runtime.Bool(result_52_75), gopurs_runtime.Value{})
		_ = _dollar___unused_55_79
		__local_var_56_82 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		result_57_83 := (__local_var_56_82) != (true)
		_ = result_57_83
		var __t85 string
		{
			if __local_var_56_82 {
				__t85 = "Expected: false\x0aActual:   true"
				goto end_branch_85
			}
		}
		{
			__t85 = "Expected: false\x0aActual:   false"
		}
	end_branch_85:
		message_58_84 := __t85
		__local_var_59_86 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_84))
		_ = __local_var_59_86
		var __t88 gopurs_runtime.Value
		if (result_57_83) != (true) {
			__t88 = gopurs_runtime.Apply(__local_var_59_86, gopurs_runtime.Value{})
		} else {
			__t88 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_87 := __t88
		_ = _dollar___unused_60_87
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_58_84), gopurs_runtime.Bool(result_57_83), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkOrdering__4136366307(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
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
		_dollar___unused_12_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_10_9), gopurs_runtime.Bool(__local_var_9_8), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		__local_var_13_15 := (x_6_2.StrVal()) <= (y_7_4.StrVal())
		_ = __local_var_13_15
		var __t17 string
		{
			if __local_var_13_15 {
				__t17 = "Expected: true\x0aActual:   true"
				goto end_branch_17
			}
		}
		{
			__t17 = "Expected: true\x0aActual:   false"
		}
	end_branch_17:
		message_14_16 := __t17
		__local_var_15_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_16))
		_ = __local_var_15_18
		var __t21 gopurs_runtime.Value
		if (__local_var_13_15) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_15_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_20 := __t21
		_ = _dollar___unused_16_20
		_dollar___unused_16_19 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_14_16), gopurs_runtime.Bool(__local_var_13_15), gopurs_runtime.Value{})
		_ = _dollar___unused_16_19
		__local_var_17_22 := (x_6_2.StrVal()) == (y_7_4.StrVal())
		result_18_23 := (__local_var_17_22) != (true)
		_ = result_18_23
		var __t25 string
		{
			if __local_var_17_22 {
				__t25 = "Expected: false\x0aActual:   true"
				goto end_branch_25
			}
		}
		{
			__t25 = "Expected: false\x0aActual:   false"
		}
	end_branch_25:
		message_19_24 := __t25
		__local_var_20_26 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_24))
		_ = __local_var_20_26
		var __t29 gopurs_runtime.Value
		if (result_18_23) != (true) {
			__t29 = gopurs_runtime.Apply(__local_var_20_26, gopurs_runtime.Value{})
		} else {
			__t29 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_28 := __t29
		_ = _dollar___unused_21_28
		_dollar___unused_21_27 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_19_24), gopurs_runtime.Bool(result_18_23), gopurs_runtime.Value{})
		_ = _dollar___unused_21_27
		__local_var_22_30 := ((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true)
		_ = __local_var_22_30
		var __t32 string
		{
			if __local_var_22_30 {
				__t32 = "Expected: true\x0aActual:   true"
				goto end_branch_32
			}
		}
		{
			__t32 = "Expected: true\x0aActual:   false"
		}
	end_branch_32:
		message_23_31 := __t32
		__local_var_24_33 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_31))
		_ = __local_var_24_33
		var __t36 gopurs_runtime.Value
		if (__local_var_22_30) != (true) {
			__t36 = gopurs_runtime.Apply(__local_var_24_33, gopurs_runtime.Value{})
		} else {
			__t36 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_35 := __t36
		_ = _dollar___unused_25_35
		_dollar___unused_25_34 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_31), gopurs_runtime.Bool(__local_var_22_30), gopurs_runtime.Value{})
		_ = _dollar___unused_25_34
		__local_var_26_37 := (x_6_2.StrVal()) >= (y_7_4.StrVal())
		result_27_38 := (__local_var_26_37) != (true)
		_ = result_27_38
		var __t40 string
		{
			if __local_var_26_37 {
				__t40 = "Expected: false\x0aActual:   true"
				goto end_branch_40
			}
		}
		{
			__t40 = "Expected: false\x0aActual:   false"
		}
	end_branch_40:
		message_28_39 := __t40
		__local_var_29_41 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_39))
		_ = __local_var_29_41
		var __t44 gopurs_runtime.Value
		if (result_27_38) != (true) {
			__t44 = gopurs_runtime.Apply(__local_var_29_41, gopurs_runtime.Value{})
		} else {
			__t44 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_43 := __t44
		_ = _dollar___unused_30_43
		_dollar___unused_30_42 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_39), gopurs_runtime.Bool(result_27_38), gopurs_runtime.Value{})
		_ = _dollar___unused_30_42
		__local_var_31_45 := (x_6_2.StrVal()) > (y_7_4.StrVal())
		result_32_46 := (__local_var_31_45) != (true)
		_ = result_32_46
		var __t48 string
		{
			if __local_var_31_45 {
				__t48 = "Expected: false\x0aActual:   true"
				goto end_branch_48
			}
		}
		{
			__t48 = "Expected: false\x0aActual:   false"
		}
	end_branch_48:
		message_33_47 := __t48
		__local_var_34_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_47))
		_ = __local_var_34_49
		var __t52 gopurs_runtime.Value
		if (result_32_46) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_34_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_51 := __t52
		_ = _dollar___unused_35_51
		_dollar___unused_35_50 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_47), gopurs_runtime.Bool(result_32_46), gopurs_runtime.Value{})
		_ = _dollar___unused_35_50
		comparatorRef_36_53 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_55 := gopurs_runtime.AsEffectRef(comparatorRef_36_53)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		comparator_37_54 := refRd_val_55
		_dollar___unused_38_56 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_56
		partialRef_39_57 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_37_54, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_59 := gopurs_runtime.AsEffectRef(partialRef_39_57)
		refRd_st_59.Mu.Lock()
		refRd_val_59 := refRd_st_59.Val
		refRd_st_59.Mu.Unlock()
		partial_40_58 := refRd_val_59
		_ = partial_40_58
		_dollar___unused_41_60 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_60
		_dollar___unused_42_61 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_61
		_dollar___unused_43_62 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_40_58, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_62
		lessThanRef_44_63 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_44.StrVal()))
		}))
		refRd_st_65 := gopurs_runtime.AsEffectRef(lessThanRef_44_63)
		refRd_st_65.Mu.Lock()
		refRd_val_65 := refRd_st_65.Val
		refRd_st_65.Mu.Unlock()
		lessThan_45_64 := refRd_val_65
		__local_var_46_66 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		_ = __local_var_46_66
		var __t68 string
		{
			if __local_var_46_66 {
				__t68 = "Expected: true\x0aActual:   true"
				goto end_branch_68
			}
		}
		{
			__t68 = "Expected: true\x0aActual:   false"
		}
	end_branch_68:
		message_47_67 := __t68
		__local_var_48_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_67))
		_ = __local_var_48_69
		var __t72 gopurs_runtime.Value
		if (__local_var_46_66) != (true) {
			__t72 = gopurs_runtime.Apply(__local_var_48_69, gopurs_runtime.Value{})
		} else {
			__t72 = Get_Data_Unit_unit()
		}
		_dollar___unused_49_71 := __t72
		_ = _dollar___unused_49_71
		_dollar___unused_49_70 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_47_67), gopurs_runtime.Bool(__local_var_46_66), gopurs_runtime.Value{})
		_ = _dollar___unused_49_70
		__local_var_50_73 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0)
		result_51_74 := (__local_var_50_73) != (true)
		_ = result_51_74
		var __t76 string
		{
			if __local_var_50_73 {
				__t76 = "Expected: false\x0aActual:   true"
				goto end_branch_76
			}
		}
		{
			__t76 = "Expected: false\x0aActual:   false"
		}
	end_branch_76:
		message_52_75 := __t76
		__local_var_53_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_75))
		_ = __local_var_53_77
		var __t80 gopurs_runtime.Value
		if (result_51_74) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_53_77, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_dollar___unused_54_79 := __t80
		_ = _dollar___unused_54_79
		_dollar___unused_54_78 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_52_75), gopurs_runtime.Bool(result_51_74), gopurs_runtime.Value{})
		_ = _dollar___unused_54_78
		__local_var_55_81 := (gopurs_runtime.Apply(lessThan_45_64, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0)
		_ = __local_var_55_81
		var __t83 string
		{
			if __local_var_55_81 {
				__t83 = "Expected: true\x0aActual:   true"
				goto end_branch_83
			}
		}
		{
			__t83 = "Expected: true\x0aActual:   false"
		}
	end_branch_83:
		message_56_82 := __t83
		__local_var_57_84 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_82))
		_ = __local_var_57_84
		var __t86 gopurs_runtime.Value
		if (__local_var_55_81) != (true) {
			__t86 = gopurs_runtime.Apply(__local_var_57_84, gopurs_runtime.Value{})
		} else {
			__t86 = Get_Data_Unit_unit()
		}
		_dollar___unused_58_85 := __t86
		_ = _dollar___unused_58_85
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_56_82), gopurs_runtime.Bool(__local_var_55_81), gopurs_runtime.Value{})
	})
}
