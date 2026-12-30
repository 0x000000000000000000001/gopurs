package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	math "math"
)

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(str_0_box gopurs_runtime.Value, num_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(str_0_box.StrVal(), num_1_box.FloatVal())
	})
}

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(str_0_box gopurs_runtime.Value, num_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_test(str_0_box.StrVal(), num_1_box.FloatVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__inlEff_str_0_1 := "0.17"
		__inlEff_num_1_2 := 0.17
		__inlEff_str_0_4 := __inlEff_str_0_1
		_ = __inlEff_str_0_4
		__inlEff_num_1_5 := __inlEff_num_1_2
		_ = __inlEff_num_1_5
		var __t6 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_5)) == (__inlEff_str_0_4) {
				__t6 = Get_Data_Unit_unit()
				goto end_branch_6
			}
		}
		{
			__t6 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_4), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_5))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_6:
		_unused3_3_3 := __t6
		_ = _unused3_3_3
		ref_4_7 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_2))
		refRd_st_9 := gopurs_runtime.AsEffectRef(ref_4_7)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		dynamic_5_8 := refRd_val_9
		__inlEff_str_0_10 := __inlEff_str_0_1
		_ = __inlEff_str_0_10
		__inlEff_num_1_11 := dynamic_5_8.FloatVal()
		_ = __inlEff_num_1_11
		var __t12 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_11)) == (__inlEff_str_0_10) {
				__t12 = Get_Data_Unit_unit()
				goto end_branch_12
			}
		}
		{
			__t12 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_10), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_11))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_12:
		_unused3_1_0 := __t12
		_ = _unused3_1_0
		__inlEff_str_0_14 := "0.25996181067141905"
		__inlEff_num_1_15 := 0.25996181067141905
		__inlEff_str_0_17 := __inlEff_str_0_14
		_ = __inlEff_str_0_17
		__inlEff_num_1_18 := __inlEff_num_1_15
		_ = __inlEff_num_1_18
		var __t19 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_18)) == (__inlEff_str_0_17) {
				__t19 = Get_Data_Unit_unit()
				goto end_branch_19
			}
		}
		{
			__t19 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_17), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_18))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_19:
		_unused3_3_16 := __t19
		_ = _unused3_3_16
		ref_4_20 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_15))
		refRd_st_22 := gopurs_runtime.AsEffectRef(ref_4_20)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		dynamic_5_21 := refRd_val_22
		__inlEff_str_0_23 := __inlEff_str_0_14
		_ = __inlEff_str_0_23
		__inlEff_num_1_24 := dynamic_5_21.FloatVal()
		_ = __inlEff_num_1_24
		var __t25 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_24)) == (__inlEff_str_0_23) {
				__t25 = Get_Data_Unit_unit()
				goto end_branch_25
			}
		}
		{
			__t25 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_23), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_24))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_25:
		_unused7_2_13 := __t25
		_ = _unused7_2_13
		__inlEff_str_0_27 := "0.3572019862807257"
		__inlEff_num_1_28 := 0.3572019862807257
		__inlEff_str_0_30 := __inlEff_str_0_27
		_ = __inlEff_str_0_30
		__inlEff_num_1_31 := __inlEff_num_1_28
		_ = __inlEff_num_1_31
		var __t32 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_31)) == (__inlEff_str_0_30) {
				__t32 = Get_Data_Unit_unit()
				goto end_branch_32
			}
		}
		{
			__t32 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_30), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_31))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_32:
		_unused3_3_29 := __t32
		_ = _unused3_3_29
		ref_4_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_28))
		refRd_st_35 := gopurs_runtime.AsEffectRef(ref_4_33)
		refRd_st_35.Mu.Lock()
		refRd_val_35 := refRd_st_35.Val
		refRd_st_35.Mu.Unlock()
		dynamic_5_34 := refRd_val_35
		__inlEff_str_0_36 := __inlEff_str_0_27
		_ = __inlEff_str_0_36
		__inlEff_num_1_37 := dynamic_5_34.FloatVal()
		_ = __inlEff_num_1_37
		var __t38 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_37)) == (__inlEff_str_0_36) {
				__t38 = Get_Data_Unit_unit()
				goto end_branch_38
			}
		}
		{
			__t38 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_36), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_37))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_38:
		_unused11_3_26 := __t38
		_ = _unused11_3_26
		__inlEff_str_0_40 := "0.46817723004874223"
		__inlEff_num_1_41 := 0.46817723004874223
		__inlEff_str_0_43 := __inlEff_str_0_40
		_ = __inlEff_str_0_43
		__inlEff_num_1_44 := __inlEff_num_1_41
		_ = __inlEff_num_1_44
		var __t45 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_44)) == (__inlEff_str_0_43) {
				__t45 = Get_Data_Unit_unit()
				goto end_branch_45
			}
		}
		{
			__t45 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_43), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_44))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_45:
		_unused3_3_42 := __t45
		_ = _unused3_3_42
		ref_4_46 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_41))
		refRd_st_48 := gopurs_runtime.AsEffectRef(ref_4_46)
		refRd_st_48.Mu.Lock()
		refRd_val_48 := refRd_st_48.Val
		refRd_st_48.Mu.Unlock()
		dynamic_5_47 := refRd_val_48
		__inlEff_str_0_49 := __inlEff_str_0_40
		_ = __inlEff_str_0_49
		__inlEff_num_1_50 := dynamic_5_47.FloatVal()
		_ = __inlEff_num_1_50
		var __t51 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_50)) == (__inlEff_str_0_49) {
				__t51 = Get_Data_Unit_unit()
				goto end_branch_51
			}
		}
		{
			__t51 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_49), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_50))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_51:
		_unused15_4_39 := __t51
		_ = _unused15_4_39
		__inlEff_str_0_53 := "0.9640035681058178"
		__inlEff_num_1_54 := 0.9640035681058178
		__inlEff_str_0_56 := __inlEff_str_0_53
		_ = __inlEff_str_0_56
		__inlEff_num_1_57 := __inlEff_num_1_54
		_ = __inlEff_num_1_57
		var __t58 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_57)) == (__inlEff_str_0_56) {
				__t58 = Get_Data_Unit_unit()
				goto end_branch_58
			}
		}
		{
			__t58 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_56), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_57))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_58:
		_unused3_3_55 := __t58
		_ = _unused3_3_55
		ref_4_59 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_54))
		refRd_st_61 := gopurs_runtime.AsEffectRef(ref_4_59)
		refRd_st_61.Mu.Lock()
		refRd_val_61 := refRd_st_61.Val
		refRd_st_61.Mu.Unlock()
		dynamic_5_60 := refRd_val_61
		__inlEff_str_0_62 := __inlEff_str_0_53
		_ = __inlEff_str_0_62
		__inlEff_num_1_63 := dynamic_5_60.FloatVal()
		_ = __inlEff_num_1_63
		var __t64 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_63)) == (__inlEff_str_0_62) {
				__t64 = Get_Data_Unit_unit()
				goto end_branch_64
			}
		}
		{
			__t64 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_62), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_63))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_64:
		_unused19_5_52 := __t64
		_ = _unused19_5_52
		__inlEff_str_0_66 := "4.23808622486133"
		__inlEff_num_1_67 := 4.23808622486133
		__inlEff_str_0_69 := __inlEff_str_0_66
		_ = __inlEff_str_0_69
		__inlEff_num_1_70 := __inlEff_num_1_67
		_ = __inlEff_num_1_70
		var __t71 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_70)) == (__inlEff_str_0_69) {
				__t71 = Get_Data_Unit_unit()
				goto end_branch_71
			}
		}
		{
			__t71 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_69), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_70))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_71:
		_unused3_3_68 := __t71
		_ = _unused3_3_68
		ref_4_72 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_67))
		refRd_st_74 := gopurs_runtime.AsEffectRef(ref_4_72)
		refRd_st_74.Mu.Lock()
		refRd_val_74 := refRd_st_74.Val
		refRd_st_74.Mu.Unlock()
		dynamic_5_73 := refRd_val_74
		__inlEff_str_0_75 := __inlEff_str_0_66
		_ = __inlEff_str_0_75
		__inlEff_num_1_76 := dynamic_5_73.FloatVal()
		_ = __inlEff_num_1_76
		var __t77 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_76)) == (__inlEff_str_0_75) {
				__t77 = Get_Data_Unit_unit()
				goto end_branch_77
			}
		}
		{
			__t77 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_75), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_76))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_77:
		_unused23_6_65 := __t77
		_ = _unused23_6_65
		__inlEff_str_0_79 := "4.540362294799751"
		__inlEff_num_1_80 := 4.540362294799751
		__inlEff_str_0_82 := __inlEff_str_0_79
		_ = __inlEff_str_0_82
		__inlEff_num_1_83 := __inlEff_num_1_80
		_ = __inlEff_num_1_83
		var __t84 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_83)) == (__inlEff_str_0_82) {
				__t84 = Get_Data_Unit_unit()
				goto end_branch_84
			}
		}
		{
			__t84 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_82), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_83))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_84:
		_unused3_3_81 := __t84
		_ = _unused3_3_81
		ref_4_85 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_80))
		refRd_st_87 := gopurs_runtime.AsEffectRef(ref_4_85)
		refRd_st_87.Mu.Lock()
		refRd_val_87 := refRd_st_87.Val
		refRd_st_87.Mu.Unlock()
		dynamic_5_86 := refRd_val_87
		__inlEff_str_0_88 := __inlEff_str_0_79
		_ = __inlEff_str_0_88
		__inlEff_num_1_89 := dynamic_5_86.FloatVal()
		_ = __inlEff_num_1_89
		var __t90 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_89)) == (__inlEff_str_0_88) {
				__t90 = Get_Data_Unit_unit()
				goto end_branch_90
			}
		}
		{
			__t90 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_88), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_89))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_90:
		_unused27_7_78 := __t90
		_ = _unused27_7_78
		__inlEff_str_0_92 := "5.212384849884261"
		__inlEff_num_1_93 := 5.212384849884261
		__inlEff_str_0_95 := __inlEff_str_0_92
		_ = __inlEff_str_0_95
		__inlEff_num_1_96 := __inlEff_num_1_93
		_ = __inlEff_num_1_96
		var __t97 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_96)) == (__inlEff_str_0_95) {
				__t97 = Get_Data_Unit_unit()
				goto end_branch_97
			}
		}
		{
			__t97 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_95), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_96))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_97:
		_unused3_3_94 := __t97
		_ = _unused3_3_94
		ref_4_98 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_93))
		refRd_st_100 := gopurs_runtime.AsEffectRef(ref_4_98)
		refRd_st_100.Mu.Lock()
		refRd_val_100 := refRd_st_100.Val
		refRd_st_100.Mu.Unlock()
		dynamic_5_99 := refRd_val_100
		__inlEff_str_0_101 := __inlEff_str_0_92
		_ = __inlEff_str_0_101
		__inlEff_num_1_102 := dynamic_5_99.FloatVal()
		_ = __inlEff_num_1_102
		var __t103 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_102)) == (__inlEff_str_0_101) {
				__t103 = Get_Data_Unit_unit()
				goto end_branch_103
			}
		}
		{
			__t103 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_101), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_102))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_103:
		_unused31_8_91 := __t103
		_ = _unused31_8_91
		__inlEff_str_0_105 := "13.958257048123212"
		__inlEff_num_1_106 := 13.958257048123212
		__inlEff_str_0_108 := __inlEff_str_0_105
		_ = __inlEff_str_0_108
		__inlEff_num_1_109 := __inlEff_num_1_106
		_ = __inlEff_num_1_109
		var __t110 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_109)) == (__inlEff_str_0_108) {
				__t110 = Get_Data_Unit_unit()
				goto end_branch_110
			}
		}
		{
			__t110 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_108), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_109))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_110:
		_unused3_3_107 := __t110
		_ = _unused3_3_107
		ref_4_111 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_106))
		refRd_st_113 := gopurs_runtime.AsEffectRef(ref_4_111)
		refRd_st_113.Mu.Lock()
		refRd_val_113 := refRd_st_113.Val
		refRd_st_113.Mu.Unlock()
		dynamic_5_112 := refRd_val_113
		__inlEff_str_0_114 := __inlEff_str_0_105
		_ = __inlEff_str_0_114
		__inlEff_num_1_115 := dynamic_5_112.FloatVal()
		_ = __inlEff_num_1_115
		var __t116 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_115)) == (__inlEff_str_0_114) {
				__t116 = Get_Data_Unit_unit()
				goto end_branch_116
			}
		}
		{
			__t116 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_114), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_115))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_116:
		_unused35_9_104 := __t116
		_ = _unused35_9_104
		__inlEff_str_0_118 := "32.96176575630599"
		__inlEff_num_1_119 := 32.96176575630599
		__inlEff_str_0_121 := __inlEff_str_0_118
		_ = __inlEff_str_0_121
		__inlEff_num_1_122 := __inlEff_num_1_119
		_ = __inlEff_num_1_122
		var __t123 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_122)) == (__inlEff_str_0_121) {
				__t123 = Get_Data_Unit_unit()
				goto end_branch_123
			}
		}
		{
			__t123 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_121), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_122))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_123:
		_unused3_3_120 := __t123
		_ = _unused3_3_120
		ref_4_124 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_119))
		refRd_st_126 := gopurs_runtime.AsEffectRef(ref_4_124)
		refRd_st_126.Mu.Lock()
		refRd_val_126 := refRd_st_126.Val
		refRd_st_126.Mu.Unlock()
		dynamic_5_125 := refRd_val_126
		__inlEff_str_0_127 := __inlEff_str_0_118
		_ = __inlEff_str_0_127
		__inlEff_num_1_128 := dynamic_5_125.FloatVal()
		_ = __inlEff_num_1_128
		var __t129 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_128)) == (__inlEff_str_0_127) {
				__t129 = Get_Data_Unit_unit()
				goto end_branch_129
			}
		}
		{
			__t129 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_127), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_128))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_129:
		_unused39_10_117 := __t129
		_ = _unused39_10_117
		__inlEff_str_0_131 := "38.47735512322269"
		__inlEff_num_1_132 := 38.47735512322269
		__inlEff_str_0_134 := __inlEff_str_0_131
		_ = __inlEff_str_0_134
		__inlEff_num_1_135 := __inlEff_num_1_132
		_ = __inlEff_num_1_135
		var __t136 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_135)) == (__inlEff_str_0_134) {
				__t136 = Get_Data_Unit_unit()
				goto end_branch_136
			}
		}
		{
			__t136 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_134), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_135))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_136:
		_unused3_3_133 := __t136
		_ = _unused3_3_133
		ref_4_137 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_132))
		refRd_st_139 := gopurs_runtime.AsEffectRef(ref_4_137)
		refRd_st_139.Mu.Lock()
		refRd_val_139 := refRd_st_139.Val
		refRd_st_139.Mu.Unlock()
		dynamic_5_138 := refRd_val_139
		__inlEff_str_0_140 := __inlEff_str_0_131
		_ = __inlEff_str_0_140
		__inlEff_num_1_141 := dynamic_5_138.FloatVal()
		_ = __inlEff_num_1_141
		var __t142 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_141)) == (__inlEff_str_0_140) {
				__t142 = Get_Data_Unit_unit()
				goto end_branch_142
			}
		}
		{
			__t142 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_140), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_141))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_142:
		_unused43_11_130 := __t142
		_ = _unused43_11_130
		__inlEff_str_0_144 := "10000000000.0"
		__inlEff_num_1_145 := 10000000000.0
		__inlEff_str_0_147 := __inlEff_str_0_144
		_ = __inlEff_str_0_147
		__inlEff_num_1_148 := __inlEff_num_1_145
		_ = __inlEff_num_1_148
		var __t149 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_148)) == (__inlEff_str_0_147) {
				__t149 = Get_Data_Unit_unit()
				goto end_branch_149
			}
		}
		{
			__t149 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_147), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_148))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_149:
		_unused3_3_146 := __t149
		_ = _unused3_3_146
		ref_4_150 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_145))
		refRd_st_152 := gopurs_runtime.AsEffectRef(ref_4_150)
		refRd_st_152.Mu.Lock()
		refRd_val_152 := refRd_st_152.Val
		refRd_st_152.Mu.Unlock()
		dynamic_5_151 := refRd_val_152
		__inlEff_str_0_153 := __inlEff_str_0_144
		_ = __inlEff_str_0_153
		__inlEff_num_1_154 := dynamic_5_151.FloatVal()
		_ = __inlEff_num_1_154
		var __t155 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_154)) == (__inlEff_str_0_153) {
				__t155 = Get_Data_Unit_unit()
				goto end_branch_155
			}
		}
		{
			__t155 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_153), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_154))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_155:
		_unused47_12_143 := __t155
		_ = _unused47_12_143
		__inlEff_str_0_157 := "10000000000.0"
		__inlEff_num_1_158 := 10000000000.0
		__inlEff_str_0_160 := __inlEff_str_0_157
		_ = __inlEff_str_0_160
		__inlEff_num_1_161 := __inlEff_num_1_158
		_ = __inlEff_num_1_161
		var __t162 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_161)) == (__inlEff_str_0_160) {
				__t162 = Get_Data_Unit_unit()
				goto end_branch_162
			}
		}
		{
			__t162 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_160), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_161))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_162:
		_unused3_3_159 := __t162
		_ = _unused3_3_159
		ref_4_163 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_158))
		refRd_st_165 := gopurs_runtime.AsEffectRef(ref_4_163)
		refRd_st_165.Mu.Lock()
		refRd_val_165 := refRd_st_165.Val
		refRd_st_165.Mu.Unlock()
		dynamic_5_164 := refRd_val_165
		__inlEff_str_0_166 := __inlEff_str_0_157
		_ = __inlEff_str_0_166
		__inlEff_num_1_167 := dynamic_5_164.FloatVal()
		_ = __inlEff_num_1_167
		var __t168 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_167)) == (__inlEff_str_0_166) {
				__t168 = Get_Data_Unit_unit()
				goto end_branch_168
			}
		}
		{
			__t168 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_166), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_167))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_168:
		_unused51_13_156 := __t168
		_ = _unused51_13_156
		__inlEff_str_0_170 := "0.00001"
		__inlEff_num_1_171 := 0.00001
		__inlEff_str_0_173 := __inlEff_str_0_170
		_ = __inlEff_str_0_173
		__inlEff_num_1_174 := __inlEff_num_1_171
		_ = __inlEff_num_1_174
		var __t175 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_174)) == (__inlEff_str_0_173) {
				__t175 = Get_Data_Unit_unit()
				goto end_branch_175
			}
		}
		{
			__t175 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_173), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_174))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_175:
		_unused3_3_172 := __t175
		_ = _unused3_3_172
		ref_4_176 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_171))
		refRd_st_178 := gopurs_runtime.AsEffectRef(ref_4_176)
		refRd_st_178.Mu.Lock()
		refRd_val_178 := refRd_st_178.Val
		refRd_st_178.Mu.Unlock()
		dynamic_5_177 := refRd_val_178
		__inlEff_str_0_179 := __inlEff_str_0_170
		_ = __inlEff_str_0_179
		__inlEff_num_1_180 := dynamic_5_177.FloatVal()
		_ = __inlEff_num_1_180
		var __t181 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_180)) == (__inlEff_str_0_179) {
				__t181 = Get_Data_Unit_unit()
				goto end_branch_181
			}
		}
		{
			__t181 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_179), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_180))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_181:
		_unused55_14_169 := __t181
		_ = _unused55_14_169
		__inlEff_str_0_183 := "0.00001"
		__inlEff_num_1_184 := 0.00001
		__inlEff_str_0_186 := __inlEff_str_0_183
		_ = __inlEff_str_0_186
		__inlEff_num_1_187 := __inlEff_num_1_184
		_ = __inlEff_num_1_187
		var __t188 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_187)) == (__inlEff_str_0_186) {
				__t188 = Get_Data_Unit_unit()
				goto end_branch_188
			}
		}
		{
			__t188 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_186), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_187))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_188:
		_unused3_3_185 := __t188
		_ = _unused3_3_185
		ref_4_189 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_184))
		refRd_st_191 := gopurs_runtime.AsEffectRef(ref_4_189)
		refRd_st_191.Mu.Lock()
		refRd_val_191 := refRd_st_191.Val
		refRd_st_191.Mu.Unlock()
		dynamic_5_190 := refRd_val_191
		__inlEff_str_0_192 := __inlEff_str_0_183
		_ = __inlEff_str_0_192
		__inlEff_num_1_193 := dynamic_5_190.FloatVal()
		_ = __inlEff_num_1_193
		var __t194 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_193)) == (__inlEff_str_0_192) {
				__t194 = Get_Data_Unit_unit()
				goto end_branch_194
			}
		}
		{
			__t194 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_192), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_193))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_194:
		_unused59_15_182 := __t194
		_ = _unused59_15_182
		__inlEff_str_0_196 := "1.5339794352098402e-118"
		__inlEff_num_1_197 := 1.5339794352098402e-118
		__inlEff_str_0_199 := __inlEff_str_0_196
		_ = __inlEff_str_0_199
		__inlEff_num_1_200 := __inlEff_num_1_197
		_ = __inlEff_num_1_200
		var __t201 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_200)) == (__inlEff_str_0_199) {
				__t201 = Get_Data_Unit_unit()
				goto end_branch_201
			}
		}
		{
			__t201 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_199), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_200))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_201:
		_unused3_3_198 := __t201
		_ = _unused3_3_198
		ref_4_202 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_197))
		refRd_st_204 := gopurs_runtime.AsEffectRef(ref_4_202)
		refRd_st_204.Mu.Lock()
		refRd_val_204 := refRd_st_204.Val
		refRd_st_204.Mu.Unlock()
		dynamic_5_203 := refRd_val_204
		__inlEff_str_0_205 := __inlEff_str_0_196
		_ = __inlEff_str_0_205
		__inlEff_num_1_206 := dynamic_5_203.FloatVal()
		_ = __inlEff_num_1_206
		var __t207 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_206)) == (__inlEff_str_0_205) {
				__t207 = Get_Data_Unit_unit()
				goto end_branch_207
			}
		}
		{
			__t207 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_205), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_206))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_207:
		_unused63_16_195 := __t207
		_ = _unused63_16_195
		__inlEff_str_0_209 := "2.108934760892056e-59"
		__inlEff_num_1_210 := 2.108934760892056e-59
		__inlEff_str_0_212 := __inlEff_str_0_209
		_ = __inlEff_str_0_212
		__inlEff_num_1_213 := __inlEff_num_1_210
		_ = __inlEff_num_1_213
		var __t214 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_213)) == (__inlEff_str_0_212) {
				__t214 = Get_Data_Unit_unit()
				goto end_branch_214
			}
		}
		{
			__t214 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_212), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_213))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_214:
		_unused3_3_211 := __t214
		_ = _unused3_3_211
		ref_4_215 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_210))
		refRd_st_217 := gopurs_runtime.AsEffectRef(ref_4_215)
		refRd_st_217.Mu.Lock()
		refRd_val_217 := refRd_st_217.Val
		refRd_st_217.Mu.Unlock()
		dynamic_5_216 := refRd_val_217
		__inlEff_str_0_218 := __inlEff_str_0_209
		_ = __inlEff_str_0_218
		__inlEff_num_1_219 := dynamic_5_216.FloatVal()
		_ = __inlEff_num_1_219
		var __t220 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_219)) == (__inlEff_str_0_218) {
				__t220 = Get_Data_Unit_unit()
				goto end_branch_220
			}
		}
		{
			__t220 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_218), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_219))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_220:
		_unused67_17_208 := __t220
		_ = _unused67_17_208
		__inlEff_str_0_222 := "2.250634744599241e-19"
		__inlEff_num_1_223 := 2.250634744599241e-19
		__inlEff_str_0_225 := __inlEff_str_0_222
		_ = __inlEff_str_0_225
		__inlEff_num_1_226 := __inlEff_num_1_223
		_ = __inlEff_num_1_226
		var __t227 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_226)) == (__inlEff_str_0_225) {
				__t227 = Get_Data_Unit_unit()
				goto end_branch_227
			}
		}
		{
			__t227 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_225), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_226))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_227:
		_unused3_3_224 := __t227
		_ = _unused3_3_224
		ref_4_228 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_223))
		refRd_st_230 := gopurs_runtime.AsEffectRef(ref_4_228)
		refRd_st_230.Mu.Lock()
		refRd_val_230 := refRd_st_230.Val
		refRd_st_230.Mu.Unlock()
		dynamic_5_229 := refRd_val_230
		__inlEff_str_0_231 := __inlEff_str_0_222
		_ = __inlEff_str_0_231
		__inlEff_num_1_232 := dynamic_5_229.FloatVal()
		_ = __inlEff_num_1_232
		var __t233 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_232)) == (__inlEff_str_0_231) {
				__t233 = Get_Data_Unit_unit()
				goto end_branch_233
			}
		}
		{
			__t233 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_231), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_232))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_233:
		_unused71_18_221 := __t233
		_ = _unused71_18_221
		__inlEff_str_0_235 := "5.960464477539063e-8"
		__inlEff_num_1_236 := 5.960464477539063e-8
		__inlEff_str_0_238 := __inlEff_str_0_235
		_ = __inlEff_str_0_238
		__inlEff_num_1_239 := __inlEff_num_1_236
		_ = __inlEff_num_1_239
		var __t240 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_239)) == (__inlEff_str_0_238) {
				__t240 = Get_Data_Unit_unit()
				goto end_branch_240
			}
		}
		{
			__t240 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_238), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_239))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_240:
		_unused3_3_237 := __t240
		_ = _unused3_3_237
		ref_4_241 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_236))
		refRd_st_243 := gopurs_runtime.AsEffectRef(ref_4_241)
		refRd_st_243.Mu.Lock()
		refRd_val_243 := refRd_st_243.Val
		refRd_st_243.Mu.Unlock()
		dynamic_5_242 := refRd_val_243
		__inlEff_str_0_244 := __inlEff_str_0_235
		_ = __inlEff_str_0_244
		__inlEff_num_1_245 := dynamic_5_242.FloatVal()
		_ = __inlEff_num_1_245
		var __t246 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_245)) == (__inlEff_str_0_244) {
				__t246 = Get_Data_Unit_unit()
				goto end_branch_246
			}
		}
		{
			__t246 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_244), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_245))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_246:
		_unused75_19_234 := __t246
		_ = _unused75_19_234
		__inlEff_str_0_248 := "5e-324"
		__inlEff_num_1_249 := 5e-324
		__inlEff_str_0_251 := __inlEff_str_0_248
		_ = __inlEff_str_0_251
		__inlEff_num_1_252 := __inlEff_num_1_249
		_ = __inlEff_num_1_252
		var __t253 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_252)) == (__inlEff_str_0_251) {
				__t253 = Get_Data_Unit_unit()
				goto end_branch_253
			}
		}
		{
			__t253 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_251), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_252))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_253:
		_unused3_3_250 := __t253
		_ = _unused3_3_250
		ref_4_254 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_249))
		refRd_st_256 := gopurs_runtime.AsEffectRef(ref_4_254)
		refRd_st_256.Mu.Lock()
		refRd_val_256 := refRd_st_256.Val
		refRd_st_256.Mu.Unlock()
		dynamic_5_255 := refRd_val_256
		__inlEff_str_0_257 := __inlEff_str_0_248
		_ = __inlEff_str_0_257
		__inlEff_num_1_258 := dynamic_5_255.FloatVal()
		_ = __inlEff_num_1_258
		var __t259 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_258)) == (__inlEff_str_0_257) {
				__t259 = Get_Data_Unit_unit()
				goto end_branch_259
			}
		}
		{
			__t259 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_257), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_258))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_259:
		_unused79_20_247 := __t259
		_ = _unused79_20_247
		__inlEff_str_0_261 := "5e-324"
		__inlEff_num_1_262 := 5e-324
		__inlEff_str_0_264 := __inlEff_str_0_261
		_ = __inlEff_str_0_264
		__inlEff_num_1_265 := __inlEff_num_1_262
		_ = __inlEff_num_1_265
		var __t266 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_265)) == (__inlEff_str_0_264) {
				__t266 = Get_Data_Unit_unit()
				goto end_branch_266
			}
		}
		{
			__t266 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_264), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_265))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_266:
		_unused3_3_263 := __t266
		_ = _unused3_3_263
		ref_4_267 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_262))
		refRd_st_269 := gopurs_runtime.AsEffectRef(ref_4_267)
		refRd_st_269.Mu.Lock()
		refRd_val_269 := refRd_st_269.Val
		refRd_st_269.Mu.Unlock()
		dynamic_5_268 := refRd_val_269
		__inlEff_str_0_270 := __inlEff_str_0_261
		_ = __inlEff_str_0_270
		__inlEff_num_1_271 := dynamic_5_268.FloatVal()
		_ = __inlEff_num_1_271
		var __t272 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_271)) == (__inlEff_str_0_270) {
				__t272 = Get_Data_Unit_unit()
				goto end_branch_272
			}
		}
		{
			__t272 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_270), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_271))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_272:
		_unused83_21_260 := __t272
		_ = _unused83_21_260
		__inlEff_str_0_274 := "0.0"
		__inlEff_num_1_275 := 0.0
		__inlEff_str_0_277 := __inlEff_str_0_274
		_ = __inlEff_str_0_277
		__inlEff_num_1_278 := __inlEff_num_1_275
		_ = __inlEff_num_1_278
		var __t279 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_278)) == (__inlEff_str_0_277) {
				__t279 = Get_Data_Unit_unit()
				goto end_branch_279
			}
		}
		{
			__t279 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_277), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_278))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_279:
		_unused3_3_276 := __t279
		_ = _unused3_3_276
		ref_4_280 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_275))
		refRd_st_282 := gopurs_runtime.AsEffectRef(ref_4_280)
		refRd_st_282.Mu.Lock()
		refRd_val_282 := refRd_st_282.Val
		refRd_st_282.Mu.Unlock()
		dynamic_5_281 := refRd_val_282
		__inlEff_str_0_283 := __inlEff_str_0_274
		_ = __inlEff_str_0_283
		__inlEff_num_1_284 := dynamic_5_281.FloatVal()
		_ = __inlEff_num_1_284
		var __t285 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_284)) == (__inlEff_str_0_283) {
				__t285 = Get_Data_Unit_unit()
				goto end_branch_285
			}
		}
		{
			__t285 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_283), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_284))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_285:
		_unused87_22_273 := __t285
		_ = _unused87_22_273
		__inlEff_str_0_287 := "0.0"
		__inlEff_num_1_288 := gopurs_runtime.NegativeZero()
		__inlEff_str_0_290 := __inlEff_str_0_287
		_ = __inlEff_str_0_290
		__inlEff_num_1_291 := __inlEff_num_1_288
		_ = __inlEff_num_1_291
		var __t292 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_291)) == (__inlEff_str_0_290) {
				__t292 = Get_Data_Unit_unit()
				goto end_branch_292
			}
		}
		{
			__t292 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_290), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_291))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_292:
		_unused3_3_289 := __t292
		_ = _unused3_3_289
		ref_4_293 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_288))
		refRd_st_295 := gopurs_runtime.AsEffectRef(ref_4_293)
		refRd_st_295.Mu.Lock()
		refRd_val_295 := refRd_st_295.Val
		refRd_st_295.Mu.Unlock()
		dynamic_5_294 := refRd_val_295
		__inlEff_str_0_296 := __inlEff_str_0_287
		_ = __inlEff_str_0_296
		__inlEff_num_1_297 := dynamic_5_294.FloatVal()
		_ = __inlEff_num_1_297
		var __t298 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_297)) == (__inlEff_str_0_296) {
				__t298 = Get_Data_Unit_unit()
				goto end_branch_298
			}
		}
		{
			__t298 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_296), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_297))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_298:
		_unused91_23_286 := __t298
		_ = _unused91_23_286
		__inlEff_str_0_300 := "-5e-324"
		__inlEff_num_1_301 := -5e-324
		__inlEff_str_0_303 := __inlEff_str_0_300
		_ = __inlEff_str_0_303
		__inlEff_num_1_304 := __inlEff_num_1_301
		_ = __inlEff_num_1_304
		var __t305 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_304)) == (__inlEff_str_0_303) {
				__t305 = Get_Data_Unit_unit()
				goto end_branch_305
			}
		}
		{
			__t305 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_303), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_304))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_305:
		_unused3_3_302 := __t305
		_ = _unused3_3_302
		ref_4_306 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_301))
		refRd_st_308 := gopurs_runtime.AsEffectRef(ref_4_306)
		refRd_st_308.Mu.Lock()
		refRd_val_308 := refRd_st_308.Val
		refRd_st_308.Mu.Unlock()
		dynamic_5_307 := refRd_val_308
		__inlEff_str_0_309 := __inlEff_str_0_300
		_ = __inlEff_str_0_309
		__inlEff_num_1_310 := dynamic_5_307.FloatVal()
		_ = __inlEff_num_1_310
		var __t311 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_310)) == (__inlEff_str_0_309) {
				__t311 = Get_Data_Unit_unit()
				goto end_branch_311
			}
		}
		{
			__t311 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_309), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_310))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_311:
		_unused95_24_299 := __t311
		_ = _unused95_24_299
		__inlEff_str_0_313 := "1e-7"
		__inlEff_num_1_314 := 1e-7
		__inlEff_str_0_316 := __inlEff_str_0_313
		_ = __inlEff_str_0_316
		__inlEff_num_1_317 := __inlEff_num_1_314
		_ = __inlEff_num_1_317
		var __t318 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_317)) == (__inlEff_str_0_316) {
				__t318 = Get_Data_Unit_unit()
				goto end_branch_318
			}
		}
		{
			__t318 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_316), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_317))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_318:
		_unused3_3_315 := __t318
		_ = _unused3_3_315
		ref_4_319 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_314))
		refRd_st_321 := gopurs_runtime.AsEffectRef(ref_4_319)
		refRd_st_321.Mu.Lock()
		refRd_val_321 := refRd_st_321.Val
		refRd_st_321.Mu.Unlock()
		dynamic_5_320 := refRd_val_321
		__inlEff_str_0_322 := __inlEff_str_0_313
		_ = __inlEff_str_0_322
		__inlEff_num_1_323 := dynamic_5_320.FloatVal()
		_ = __inlEff_num_1_323
		var __t324 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_323)) == (__inlEff_str_0_322) {
				__t324 = Get_Data_Unit_unit()
				goto end_branch_324
			}
		}
		{
			__t324 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_322), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_323))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_324:
		_unused99_25_312 := __t324
		_ = _unused99_25_312
		__inlEff_str_0_326 := "-1e-7"
		__inlEff_num_1_327 := -1e-7
		__inlEff_str_0_329 := __inlEff_str_0_326
		_ = __inlEff_str_0_329
		__inlEff_num_1_330 := __inlEff_num_1_327
		_ = __inlEff_num_1_330
		var __t331 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_330)) == (__inlEff_str_0_329) {
				__t331 = Get_Data_Unit_unit()
				goto end_branch_331
			}
		}
		{
			__t331 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_329), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_330))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_331:
		_unused3_3_328 := __t331
		_ = _unused3_3_328
		ref_4_332 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_327))
		refRd_st_334 := gopurs_runtime.AsEffectRef(ref_4_332)
		refRd_st_334.Mu.Lock()
		refRd_val_334 := refRd_st_334.Val
		refRd_st_334.Mu.Unlock()
		dynamic_5_333 := refRd_val_334
		__inlEff_str_0_335 := __inlEff_str_0_326
		_ = __inlEff_str_0_335
		__inlEff_num_1_336 := dynamic_5_333.FloatVal()
		_ = __inlEff_num_1_336
		var __t337 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_336)) == (__inlEff_str_0_335) {
				__t337 = Get_Data_Unit_unit()
				goto end_branch_337
			}
		}
		{
			__t337 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_335), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_336))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_337:
		_unused103_26_325 := __t337
		_ = _unused103_26_325
		__inlEff_str_0_339 := "1e-8"
		__inlEff_num_1_340 := 1e-8
		__inlEff_str_0_342 := __inlEff_str_0_339
		_ = __inlEff_str_0_342
		__inlEff_num_1_343 := __inlEff_num_1_340
		_ = __inlEff_num_1_343
		var __t344 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_343)) == (__inlEff_str_0_342) {
				__t344 = Get_Data_Unit_unit()
				goto end_branch_344
			}
		}
		{
			__t344 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_342), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_343))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_344:
		_unused3_3_341 := __t344
		_ = _unused3_3_341
		ref_4_345 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_340))
		refRd_st_347 := gopurs_runtime.AsEffectRef(ref_4_345)
		refRd_st_347.Mu.Lock()
		refRd_val_347 := refRd_st_347.Val
		refRd_st_347.Mu.Unlock()
		dynamic_5_346 := refRd_val_347
		__inlEff_str_0_348 := __inlEff_str_0_339
		_ = __inlEff_str_0_348
		__inlEff_num_1_349 := dynamic_5_346.FloatVal()
		_ = __inlEff_num_1_349
		var __t350 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_349)) == (__inlEff_str_0_348) {
				__t350 = Get_Data_Unit_unit()
				goto end_branch_350
			}
		}
		{
			__t350 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_348), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_349))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_350:
		_unused107_27_338 := __t350
		_ = _unused107_27_338
		__inlEff_str_0_352 := "1e-9"
		__inlEff_num_1_353 := 1e-9
		__inlEff_str_0_355 := __inlEff_str_0_352
		_ = __inlEff_str_0_355
		__inlEff_num_1_356 := __inlEff_num_1_353
		_ = __inlEff_num_1_356
		var __t357 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_356)) == (__inlEff_str_0_355) {
				__t357 = Get_Data_Unit_unit()
				goto end_branch_357
			}
		}
		{
			__t357 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_355), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_356))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_357:
		_unused3_3_354 := __t357
		_ = _unused3_3_354
		ref_4_358 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_353))
		refRd_st_360 := gopurs_runtime.AsEffectRef(ref_4_358)
		refRd_st_360.Mu.Lock()
		refRd_val_360 := refRd_st_360.Val
		refRd_st_360.Mu.Unlock()
		dynamic_5_359 := refRd_val_360
		__inlEff_str_0_361 := __inlEff_str_0_352
		_ = __inlEff_str_0_361
		__inlEff_num_1_362 := dynamic_5_359.FloatVal()
		_ = __inlEff_num_1_362
		var __t363 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_362)) == (__inlEff_str_0_361) {
				__t363 = Get_Data_Unit_unit()
				goto end_branch_363
			}
		}
		{
			__t363 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_361), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_362))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_363:
		_unused111_28_351 := __t363
		_ = _unused111_28_351
		__inlEff_str_0_365 := "0.000001"
		__inlEff_num_1_366 := 0.000001
		__inlEff_str_0_368 := __inlEff_str_0_365
		_ = __inlEff_str_0_368
		__inlEff_num_1_369 := __inlEff_num_1_366
		_ = __inlEff_num_1_369
		var __t370 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_369)) == (__inlEff_str_0_368) {
				__t370 = Get_Data_Unit_unit()
				goto end_branch_370
			}
		}
		{
			__t370 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_368), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_369))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_370:
		_unused3_3_367 := __t370
		_ = _unused3_3_367
		ref_4_371 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_366))
		refRd_st_373 := gopurs_runtime.AsEffectRef(ref_4_371)
		refRd_st_373.Mu.Lock()
		refRd_val_373 := refRd_st_373.Val
		refRd_st_373.Mu.Unlock()
		dynamic_5_372 := refRd_val_373
		__inlEff_str_0_374 := __inlEff_str_0_365
		_ = __inlEff_str_0_374
		__inlEff_num_1_375 := dynamic_5_372.FloatVal()
		_ = __inlEff_num_1_375
		var __t376 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_375)) == (__inlEff_str_0_374) {
				__t376 = Get_Data_Unit_unit()
				goto end_branch_376
			}
		}
		{
			__t376 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_374), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_375))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_376:
		_unused115_29_364 := __t376
		_ = _unused115_29_364
		__inlEff_str_0_378 := "9.999999999999997e-7"
		__inlEff_num_1_379 := 9.999999999999997e-7
		__inlEff_str_0_381 := __inlEff_str_0_378
		_ = __inlEff_str_0_381
		__inlEff_num_1_382 := __inlEff_num_1_379
		_ = __inlEff_num_1_382
		var __t383 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_382)) == (__inlEff_str_0_381) {
				__t383 = Get_Data_Unit_unit()
				goto end_branch_383
			}
		}
		{
			__t383 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_381), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_382))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_383:
		_unused3_3_380 := __t383
		_ = _unused3_3_380
		ref_4_384 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_379))
		refRd_st_386 := gopurs_runtime.AsEffectRef(ref_4_384)
		refRd_st_386.Mu.Lock()
		refRd_val_386 := refRd_st_386.Val
		refRd_st_386.Mu.Unlock()
		dynamic_5_385 := refRd_val_386
		__inlEff_str_0_387 := __inlEff_str_0_378
		_ = __inlEff_str_0_387
		__inlEff_num_1_388 := dynamic_5_385.FloatVal()
		_ = __inlEff_num_1_388
		var __t389 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_388)) == (__inlEff_str_0_387) {
				__t389 = Get_Data_Unit_unit()
				goto end_branch_389
			}
		}
		{
			__t389 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_387), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_388))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_389:
		_unused119_30_377 := __t389
		_ = _unused119_30_377
		__inlEff_str_0_391 := "100000000000000000000.0"
		__inlEff_num_1_392 := 100000000000000000000.0
		__inlEff_str_0_394 := __inlEff_str_0_391
		_ = __inlEff_str_0_394
		__inlEff_num_1_395 := __inlEff_num_1_392
		_ = __inlEff_num_1_395
		var __t396 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_395)) == (__inlEff_str_0_394) {
				__t396 = Get_Data_Unit_unit()
				goto end_branch_396
			}
		}
		{
			__t396 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_394), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_395))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_396:
		_unused3_3_393 := __t396
		_ = _unused3_3_393
		ref_4_397 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_392))
		refRd_st_399 := gopurs_runtime.AsEffectRef(ref_4_397)
		refRd_st_399.Mu.Lock()
		refRd_val_399 := refRd_st_399.Val
		refRd_st_399.Mu.Unlock()
		dynamic_5_398 := refRd_val_399
		__inlEff_str_0_400 := __inlEff_str_0_391
		_ = __inlEff_str_0_400
		__inlEff_num_1_401 := dynamic_5_398.FloatVal()
		_ = __inlEff_num_1_401
		var __t402 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_401)) == (__inlEff_str_0_400) {
				__t402 = Get_Data_Unit_unit()
				goto end_branch_402
			}
		}
		{
			__t402 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_400), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_401))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_402:
		_unused123_31_390 := __t402
		_ = _unused123_31_390
		__inlEff_str_0_404 := "999999999999999900000.0"
		__inlEff_num_1_405 := 999999999999999900000.0
		__inlEff_str_0_407 := __inlEff_str_0_404
		_ = __inlEff_str_0_407
		__inlEff_num_1_408 := __inlEff_num_1_405
		_ = __inlEff_num_1_408
		var __t409 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_408)) == (__inlEff_str_0_407) {
				__t409 = Get_Data_Unit_unit()
				goto end_branch_409
			}
		}
		{
			__t409 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_407), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_408))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_409:
		_unused3_3_406 := __t409
		_ = _unused3_3_406
		ref_4_410 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_405))
		refRd_st_412 := gopurs_runtime.AsEffectRef(ref_4_410)
		refRd_st_412.Mu.Lock()
		refRd_val_412 := refRd_st_412.Val
		refRd_st_412.Mu.Unlock()
		dynamic_5_411 := refRd_val_412
		__inlEff_str_0_413 := __inlEff_str_0_404
		_ = __inlEff_str_0_413
		__inlEff_num_1_414 := dynamic_5_411.FloatVal()
		_ = __inlEff_num_1_414
		var __t415 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_414)) == (__inlEff_str_0_413) {
				__t415 = Get_Data_Unit_unit()
				goto end_branch_415
			}
		}
		{
			__t415 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_413), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_414))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_415:
		_unused127_32_403 := __t415
		_ = _unused127_32_403
		__inlEff_str_0_417 := "1e+21"
		__inlEff_num_1_418 := 1e+21
		__inlEff_str_0_420 := __inlEff_str_0_417
		_ = __inlEff_str_0_420
		__inlEff_num_1_421 := __inlEff_num_1_418
		_ = __inlEff_num_1_421
		var __t422 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_421)) == (__inlEff_str_0_420) {
				__t422 = Get_Data_Unit_unit()
				goto end_branch_422
			}
		}
		{
			__t422 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_420), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_421))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_422:
		_unused3_3_419 := __t422
		_ = _unused3_3_419
		ref_4_423 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_418))
		refRd_st_425 := gopurs_runtime.AsEffectRef(ref_4_423)
		refRd_st_425.Mu.Lock()
		refRd_val_425 := refRd_st_425.Val
		refRd_st_425.Mu.Unlock()
		dynamic_5_424 := refRd_val_425
		__inlEff_str_0_426 := __inlEff_str_0_417
		_ = __inlEff_str_0_426
		__inlEff_num_1_427 := dynamic_5_424.FloatVal()
		_ = __inlEff_num_1_427
		var __t428 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_427)) == (__inlEff_str_0_426) {
				__t428 = Get_Data_Unit_unit()
				goto end_branch_428
			}
		}
		{
			__t428 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_426), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_427))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_428:
		_unused131_33_416 := __t428
		_ = _unused131_33_416
		__inlEff_str_0_430 := "-1e+21"
		__inlEff_num_1_431 := -1e+21
		__inlEff_str_0_433 := __inlEff_str_0_430
		_ = __inlEff_str_0_433
		__inlEff_num_1_434 := __inlEff_num_1_431
		_ = __inlEff_num_1_434
		var __t435 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_434)) == (__inlEff_str_0_433) {
				__t435 = Get_Data_Unit_unit()
				goto end_branch_435
			}
		}
		{
			__t435 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_433), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_434))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_435:
		_unused3_3_432 := __t435
		_ = _unused3_3_432
		ref_4_436 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_431))
		refRd_st_438 := gopurs_runtime.AsEffectRef(ref_4_436)
		refRd_st_438.Mu.Lock()
		refRd_val_438 := refRd_st_438.Val
		refRd_st_438.Mu.Unlock()
		dynamic_5_437 := refRd_val_438
		__inlEff_str_0_439 := __inlEff_str_0_430
		_ = __inlEff_str_0_439
		__inlEff_num_1_440 := dynamic_5_437.FloatVal()
		_ = __inlEff_num_1_440
		var __t441 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_440)) == (__inlEff_str_0_439) {
				__t441 = Get_Data_Unit_unit()
				goto end_branch_441
			}
		}
		{
			__t441 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_439), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_440))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_441:
		_unused135_34_429 := __t441
		_ = _unused135_34_429
		__inlEff_str_0_443 := "9007199254740991.0"
		__inlEff_num_1_444 := 9007199254740991.0
		__inlEff_str_0_446 := __inlEff_str_0_443
		_ = __inlEff_str_0_446
		__inlEff_num_1_447 := __inlEff_num_1_444
		_ = __inlEff_num_1_447
		var __t448 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_447)) == (__inlEff_str_0_446) {
				__t448 = Get_Data_Unit_unit()
				goto end_branch_448
			}
		}
		{
			__t448 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_446), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_447))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_448:
		_unused3_3_445 := __t448
		_ = _unused3_3_445
		ref_4_449 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_444))
		refRd_st_451 := gopurs_runtime.AsEffectRef(ref_4_449)
		refRd_st_451.Mu.Lock()
		refRd_val_451 := refRd_st_451.Val
		refRd_st_451.Mu.Unlock()
		dynamic_5_450 := refRd_val_451
		__inlEff_str_0_452 := __inlEff_str_0_443
		_ = __inlEff_str_0_452
		__inlEff_num_1_453 := dynamic_5_450.FloatVal()
		_ = __inlEff_num_1_453
		var __t454 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_453)) == (__inlEff_str_0_452) {
				__t454 = Get_Data_Unit_unit()
				goto end_branch_454
			}
		}
		{
			__t454 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_452), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_453))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_454:
		_unused139_35_442 := __t454
		_ = _unused139_35_442
		__inlEff_str_0_456 := "1000000000000000100.0"
		__inlEff_num_1_457 := 1000000000000000100.0
		__inlEff_str_0_459 := __inlEff_str_0_456
		_ = __inlEff_str_0_459
		__inlEff_num_1_460 := __inlEff_num_1_457
		_ = __inlEff_num_1_460
		var __t461 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_460)) == (__inlEff_str_0_459) {
				__t461 = Get_Data_Unit_unit()
				goto end_branch_461
			}
		}
		{
			__t461 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_459), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_460))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_461:
		_unused3_3_458 := __t461
		_ = _unused3_3_458
		ref_4_462 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_457))
		refRd_st_464 := gopurs_runtime.AsEffectRef(ref_4_462)
		refRd_st_464.Mu.Lock()
		refRd_val_464 := refRd_st_464.Val
		refRd_st_464.Mu.Unlock()
		dynamic_5_463 := refRd_val_464
		__inlEff_str_0_465 := __inlEff_str_0_456
		_ = __inlEff_str_0_465
		__inlEff_num_1_466 := dynamic_5_463.FloatVal()
		_ = __inlEff_num_1_466
		var __t467 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_466)) == (__inlEff_str_0_465) {
				__t467 = Get_Data_Unit_unit()
				goto end_branch_467
			}
		}
		{
			__t467 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_465), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_466))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_467:
		_unused143_36_455 := __t467
		_ = _unused143_36_455
		__inlEff_str_0_469 := "2.2250738585072014e-308"
		__inlEff_num_1_470 := 2.2250738585072014e-308
		__inlEff_str_0_472 := __inlEff_str_0_469
		_ = __inlEff_str_0_472
		__inlEff_num_1_473 := __inlEff_num_1_470
		_ = __inlEff_num_1_473
		var __t474 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_473)) == (__inlEff_str_0_472) {
				__t474 = Get_Data_Unit_unit()
				goto end_branch_474
			}
		}
		{
			__t474 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_472), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_473))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_474:
		_unused3_3_471 := __t474
		_ = _unused3_3_471
		ref_4_475 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_470))
		refRd_st_477 := gopurs_runtime.AsEffectRef(ref_4_475)
		refRd_st_477.Mu.Lock()
		refRd_val_477 := refRd_st_477.Val
		refRd_st_477.Mu.Unlock()
		dynamic_5_476 := refRd_val_477
		__inlEff_str_0_478 := __inlEff_str_0_469
		_ = __inlEff_str_0_478
		__inlEff_num_1_479 := dynamic_5_476.FloatVal()
		_ = __inlEff_num_1_479
		var __t480 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_479)) == (__inlEff_str_0_478) {
				__t480 = Get_Data_Unit_unit()
				goto end_branch_480
			}
		}
		{
			__t480 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_478), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_479))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_480:
		_unused147_37_468 := __t480
		_ = _unused147_37_468
		__inlEff_str_0_482 := "1.7976931348623157e+308"
		__inlEff_num_1_483 := 1.7976931348623157e+308
		__inlEff_str_0_485 := __inlEff_str_0_482
		_ = __inlEff_str_0_485
		__inlEff_num_1_486 := __inlEff_num_1_483
		_ = __inlEff_num_1_486
		var __t487 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_486)) == (__inlEff_str_0_485) {
				__t487 = Get_Data_Unit_unit()
				goto end_branch_487
			}
		}
		{
			__t487 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_485), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_486))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_487:
		_unused3_3_484 := __t487
		_ = _unused3_3_484
		ref_4_488 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_483))
		refRd_st_490 := gopurs_runtime.AsEffectRef(ref_4_488)
		refRd_st_490.Mu.Lock()
		refRd_val_490 := refRd_st_490.Val
		refRd_st_490.Mu.Unlock()
		dynamic_5_489 := refRd_val_490
		__inlEff_str_0_491 := __inlEff_str_0_482
		_ = __inlEff_str_0_491
		__inlEff_num_1_492 := dynamic_5_489.FloatVal()
		_ = __inlEff_num_1_492
		var __t493 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_492)) == (__inlEff_str_0_491) {
				__t493 = Get_Data_Unit_unit()
				goto end_branch_493
			}
		}
		{
			__t493 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_491), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_492))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_493:
		_unused151_38_481 := __t493
		_ = _unused151_38_481
		__inlEff_str_0_495 := "Infinity"
		__inlEff_num_1_496 := math.Inf(1)
		__inlEff_str_0_498 := __inlEff_str_0_495
		_ = __inlEff_str_0_498
		__inlEff_num_1_499 := __inlEff_num_1_496
		_ = __inlEff_num_1_499
		var __t500 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_499)) == (__inlEff_str_0_498) {
				__t500 = Get_Data_Unit_unit()
				goto end_branch_500
			}
		}
		{
			__t500 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_498), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_499))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_500:
		_unused3_3_497 := __t500
		_ = _unused3_3_497
		ref_4_501 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_496))
		refRd_st_503 := gopurs_runtime.AsEffectRef(ref_4_501)
		refRd_st_503.Mu.Lock()
		refRd_val_503 := refRd_st_503.Val
		refRd_st_503.Mu.Unlock()
		dynamic_5_502 := refRd_val_503
		__inlEff_str_0_504 := __inlEff_str_0_495
		_ = __inlEff_str_0_504
		__inlEff_num_1_505 := dynamic_5_502.FloatVal()
		_ = __inlEff_num_1_505
		var __t506 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_505)) == (__inlEff_str_0_504) {
				__t506 = Get_Data_Unit_unit()
				goto end_branch_506
			}
		}
		{
			__t506 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_504), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_505))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_506:
		_unused156_39_494 := __t506
		_ = _unused156_39_494
		__inlEff_str_0_508 := "-Infinity"
		__inlEff_num_1_509 := math.Inf(-1)
		__inlEff_str_0_511 := __inlEff_str_0_508
		_ = __inlEff_str_0_511
		__inlEff_num_1_512 := __inlEff_num_1_509
		_ = __inlEff_num_1_512
		var __t513 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_512)) == (__inlEff_str_0_511) {
				__t513 = Get_Data_Unit_unit()
				goto end_branch_513
			}
		}
		{
			__t513 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_511), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_512))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_513:
		_unused3_3_510 := __t513
		_ = _unused3_3_510
		ref_4_514 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_509))
		refRd_st_516 := gopurs_runtime.AsEffectRef(ref_4_514)
		refRd_st_516.Mu.Lock()
		refRd_val_516 := refRd_st_516.Val
		refRd_st_516.Mu.Unlock()
		dynamic_5_515 := refRd_val_516
		__inlEff_str_0_517 := __inlEff_str_0_508
		_ = __inlEff_str_0_517
		__inlEff_num_1_518 := dynamic_5_515.FloatVal()
		_ = __inlEff_num_1_518
		var __t519 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_518)) == (__inlEff_str_0_517) {
				__t519 = Get_Data_Unit_unit()
				goto end_branch_519
			}
		}
		{
			__t519 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_517), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_518))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_519:
		_unused161_40_507 := __t519
		_ = _unused161_40_507
		__inlEff_str_0_521 := "NaN"
		__inlEff_num_1_522 := math.NaN()
		__inlEff_str_0_524 := __inlEff_str_0_521
		_ = __inlEff_str_0_524
		__inlEff_num_1_525 := __inlEff_num_1_522
		_ = __inlEff_num_1_525
		var __t526 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_525)) == (__inlEff_str_0_524) {
				__t526 = Get_Data_Unit_unit()
				goto end_branch_526
			}
		}
		{
			__t526 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_524), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_525))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_526:
		_unused3_3_523 := __t526
		_ = _unused3_3_523
		ref_4_527 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_522))
		refRd_st_529 := gopurs_runtime.AsEffectRef(ref_4_527)
		refRd_st_529.Mu.Lock()
		refRd_val_529 := refRd_st_529.Val
		refRd_st_529.Mu.Unlock()
		dynamic_5_528 := refRd_val_529
		__inlEff_str_0_530 := __inlEff_str_0_521
		_ = __inlEff_str_0_530
		__inlEff_num_1_531 := dynamic_5_528.FloatVal()
		_ = __inlEff_num_1_531
		var __t532 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_531)) == (__inlEff_str_0_530) {
				__t532 = Get_Data_Unit_unit()
				goto end_branch_532
			}
		}
		{
			__t532 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_530), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_531))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		}
	end_branch_532:
		_unused166_41_520 := __t532
		_ = _unused166_41_520
		__ffi_effect_arg_534 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_534)
	})
}

func Exec_Main_check(str_0 string, num_1 float64) gopurs_runtime.Value {
	{
		if (Data_Show_ShowNumberImpl(num_1)) == (str_0) {
			return Get_Data_Unit_unit()
		}
	}
	{
		return gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(str_0), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(num_1))), ".")), gopurs_runtime.Bool(false), gopurs_runtime.Value{})
	}
}

func Call_Main_check(str_0 string, num_1 float64) gopurs_runtime.Value {
	{
		if (Data_Show_ShowNumberImpl(num_1)) == (str_0) {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
	}
	{
		return gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(str_0), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(num_1))), ".")), gopurs_runtime.Bool(false))
	}
}

func Exec_Main_test(str_0 string, num_1 float64) gopurs_runtime.Value {
	__inlEff_str_0_1 := str_0
	_ = __inlEff_str_0_1
	__inlEff_num_1_2 := num_1
	_ = __inlEff_num_1_2
	var __t3 gopurs_runtime.Value
	{
		if (Data_Show_ShowNumberImpl(__inlEff_num_1_2)) == (__inlEff_str_0_1) {
			__t3 = Get_Data_Unit_unit()
			goto end_branch_3
		}
	}
	{
		__t3 = gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_1), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_2))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
	}
end_branch_3:
	_unused3_3_0 := __t3
	_ = _unused3_3_0
	ref_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(num_1))
	refRd_st_6 := gopurs_runtime.AsEffectRef(ref_4_4)
	refRd_st_6.Mu.Lock()
	refRd_val_6 := refRd_st_6.Val
	refRd_st_6.Mu.Unlock()
	dynamic_5_5 := refRd_val_6
	__inlEff_str_0_7 := str_0
	_ = __inlEff_str_0_7
	__inlEff_num_1_8 := dynamic_5_5.FloatVal()
	_ = __inlEff_num_1_8
	{
		if (Data_Show_ShowNumberImpl(__inlEff_num_1_8)) == (__inlEff_str_0_7) {
			return Get_Data_Unit_unit()
		}
	}
	{
		return gopurs_runtime.Apply(gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_7), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_8))), ".")), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
	}
}

func Call_Main_test(str_0 string, num_1 float64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_test(str_0, num_1)
	})
}
