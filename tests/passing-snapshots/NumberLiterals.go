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
		var __t9 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_5)) == (__inlEff_str_0_4) {
				__t9 = Get_Data_Unit_unit()
				goto end_branch_9
			}
		}
		{
			__ffi_effect_arg_7 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_4), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_5))), ".")
			__ffi_effect_arg_8 := false
			__t9 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_7, __ffi_effect_arg_8)
		}
	end_branch_9:
		_unused3_3_3 := __t9
		_ = _unused3_3_3
		ref_4_10 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_2))
		refRd_st_12 := gopurs_runtime.AsEffectRef(ref_4_10)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		dynamic_5_11 := refRd_val_12
		__inlEff_str_0_13 := __inlEff_str_0_1
		_ = __inlEff_str_0_13
		__inlEff_num_1_14 := dynamic_5_11.FloatVal()
		_ = __inlEff_num_1_14
		var __t18 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_14)) == (__inlEff_str_0_13) {
				__t18 = Get_Data_Unit_unit()
				goto end_branch_18
			}
		}
		{
			__ffi_effect_arg_16 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_13), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_14))), ".")
			__ffi_effect_arg_17 := false
			__t18 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		}
	end_branch_18:
		_unused3_1_0 := __t18
		_ = _unused3_1_0
		__inlEff_str_0_20 := "0.25996181067141905"
		__inlEff_num_1_21 := 0.25996181067141905
		__inlEff_str_0_23 := __inlEff_str_0_20
		_ = __inlEff_str_0_23
		__inlEff_num_1_24 := __inlEff_num_1_21
		_ = __inlEff_num_1_24
		var __t28 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_24)) == (__inlEff_str_0_23) {
				__t28 = Get_Data_Unit_unit()
				goto end_branch_28
			}
		}
		{
			__ffi_effect_arg_26 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_23), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_24))), ".")
			__ffi_effect_arg_27 := false
			__t28 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		}
	end_branch_28:
		_unused3_3_22 := __t28
		_ = _unused3_3_22
		ref_4_29 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_21))
		refRd_st_31 := gopurs_runtime.AsEffectRef(ref_4_29)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		dynamic_5_30 := refRd_val_31
		__inlEff_str_0_32 := __inlEff_str_0_20
		_ = __inlEff_str_0_32
		__inlEff_num_1_33 := dynamic_5_30.FloatVal()
		_ = __inlEff_num_1_33
		var __t37 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_33)) == (__inlEff_str_0_32) {
				__t37 = Get_Data_Unit_unit()
				goto end_branch_37
			}
		}
		{
			__ffi_effect_arg_35 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_32), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_33))), ".")
			__ffi_effect_arg_36 := false
			__t37 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_35, __ffi_effect_arg_36)
		}
	end_branch_37:
		_unused7_2_19 := __t37
		_ = _unused7_2_19
		__inlEff_str_0_39 := "0.3572019862807257"
		__inlEff_num_1_40 := 0.3572019862807257
		__inlEff_str_0_42 := __inlEff_str_0_39
		_ = __inlEff_str_0_42
		__inlEff_num_1_43 := __inlEff_num_1_40
		_ = __inlEff_num_1_43
		var __t47 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_43)) == (__inlEff_str_0_42) {
				__t47 = Get_Data_Unit_unit()
				goto end_branch_47
			}
		}
		{
			__ffi_effect_arg_45 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_42), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_43))), ".")
			__ffi_effect_arg_46 := false
			__t47 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_45, __ffi_effect_arg_46)
		}
	end_branch_47:
		_unused3_3_41 := __t47
		_ = _unused3_3_41
		ref_4_48 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_40))
		refRd_st_50 := gopurs_runtime.AsEffectRef(ref_4_48)
		refRd_st_50.Mu.Lock()
		refRd_val_50 := refRd_st_50.Val
		refRd_st_50.Mu.Unlock()
		dynamic_5_49 := refRd_val_50
		__inlEff_str_0_51 := __inlEff_str_0_39
		_ = __inlEff_str_0_51
		__inlEff_num_1_52 := dynamic_5_49.FloatVal()
		_ = __inlEff_num_1_52
		var __t56 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_52)) == (__inlEff_str_0_51) {
				__t56 = Get_Data_Unit_unit()
				goto end_branch_56
			}
		}
		{
			__ffi_effect_arg_54 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_51), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_52))), ".")
			__ffi_effect_arg_55 := false
			__t56 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_54, __ffi_effect_arg_55)
		}
	end_branch_56:
		_unused11_3_38 := __t56
		_ = _unused11_3_38
		__inlEff_str_0_58 := "0.46817723004874223"
		__inlEff_num_1_59 := 0.46817723004874223
		__inlEff_str_0_61 := __inlEff_str_0_58
		_ = __inlEff_str_0_61
		__inlEff_num_1_62 := __inlEff_num_1_59
		_ = __inlEff_num_1_62
		var __t66 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_62)) == (__inlEff_str_0_61) {
				__t66 = Get_Data_Unit_unit()
				goto end_branch_66
			}
		}
		{
			__ffi_effect_arg_64 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_61), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_62))), ".")
			__ffi_effect_arg_65 := false
			__t66 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_64, __ffi_effect_arg_65)
		}
	end_branch_66:
		_unused3_3_60 := __t66
		_ = _unused3_3_60
		ref_4_67 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_59))
		refRd_st_69 := gopurs_runtime.AsEffectRef(ref_4_67)
		refRd_st_69.Mu.Lock()
		refRd_val_69 := refRd_st_69.Val
		refRd_st_69.Mu.Unlock()
		dynamic_5_68 := refRd_val_69
		__inlEff_str_0_70 := __inlEff_str_0_58
		_ = __inlEff_str_0_70
		__inlEff_num_1_71 := dynamic_5_68.FloatVal()
		_ = __inlEff_num_1_71
		var __t75 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_71)) == (__inlEff_str_0_70) {
				__t75 = Get_Data_Unit_unit()
				goto end_branch_75
			}
		}
		{
			__ffi_effect_arg_73 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_70), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_71))), ".")
			__ffi_effect_arg_74 := false
			__t75 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_73, __ffi_effect_arg_74)
		}
	end_branch_75:
		_unused15_4_57 := __t75
		_ = _unused15_4_57
		__inlEff_str_0_77 := "0.9640035681058178"
		__inlEff_num_1_78 := 0.9640035681058178
		__inlEff_str_0_80 := __inlEff_str_0_77
		_ = __inlEff_str_0_80
		__inlEff_num_1_81 := __inlEff_num_1_78
		_ = __inlEff_num_1_81
		var __t85 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_81)) == (__inlEff_str_0_80) {
				__t85 = Get_Data_Unit_unit()
				goto end_branch_85
			}
		}
		{
			__ffi_effect_arg_83 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_80), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_81))), ".")
			__ffi_effect_arg_84 := false
			__t85 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_83, __ffi_effect_arg_84)
		}
	end_branch_85:
		_unused3_3_79 := __t85
		_ = _unused3_3_79
		ref_4_86 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_78))
		refRd_st_88 := gopurs_runtime.AsEffectRef(ref_4_86)
		refRd_st_88.Mu.Lock()
		refRd_val_88 := refRd_st_88.Val
		refRd_st_88.Mu.Unlock()
		dynamic_5_87 := refRd_val_88
		__inlEff_str_0_89 := __inlEff_str_0_77
		_ = __inlEff_str_0_89
		__inlEff_num_1_90 := dynamic_5_87.FloatVal()
		_ = __inlEff_num_1_90
		var __t94 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_90)) == (__inlEff_str_0_89) {
				__t94 = Get_Data_Unit_unit()
				goto end_branch_94
			}
		}
		{
			__ffi_effect_arg_92 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_89), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_90))), ".")
			__ffi_effect_arg_93 := false
			__t94 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
		}
	end_branch_94:
		_unused19_5_76 := __t94
		_ = _unused19_5_76
		__inlEff_str_0_96 := "4.23808622486133"
		__inlEff_num_1_97 := 4.23808622486133
		__inlEff_str_0_99 := __inlEff_str_0_96
		_ = __inlEff_str_0_99
		__inlEff_num_1_100 := __inlEff_num_1_97
		_ = __inlEff_num_1_100
		var __t104 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_100)) == (__inlEff_str_0_99) {
				__t104 = Get_Data_Unit_unit()
				goto end_branch_104
			}
		}
		{
			__ffi_effect_arg_102 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_99), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_100))), ".")
			__ffi_effect_arg_103 := false
			__t104 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_102, __ffi_effect_arg_103)
		}
	end_branch_104:
		_unused3_3_98 := __t104
		_ = _unused3_3_98
		ref_4_105 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_97))
		refRd_st_107 := gopurs_runtime.AsEffectRef(ref_4_105)
		refRd_st_107.Mu.Lock()
		refRd_val_107 := refRd_st_107.Val
		refRd_st_107.Mu.Unlock()
		dynamic_5_106 := refRd_val_107
		__inlEff_str_0_108 := __inlEff_str_0_96
		_ = __inlEff_str_0_108
		__inlEff_num_1_109 := dynamic_5_106.FloatVal()
		_ = __inlEff_num_1_109
		var __t113 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_109)) == (__inlEff_str_0_108) {
				__t113 = Get_Data_Unit_unit()
				goto end_branch_113
			}
		}
		{
			__ffi_effect_arg_111 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_108), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_109))), ".")
			__ffi_effect_arg_112 := false
			__t113 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_111, __ffi_effect_arg_112)
		}
	end_branch_113:
		_unused23_6_95 := __t113
		_ = _unused23_6_95
		__inlEff_str_0_115 := "4.540362294799751"
		__inlEff_num_1_116 := 4.540362294799751
		__inlEff_str_0_118 := __inlEff_str_0_115
		_ = __inlEff_str_0_118
		__inlEff_num_1_119 := __inlEff_num_1_116
		_ = __inlEff_num_1_119
		var __t123 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_119)) == (__inlEff_str_0_118) {
				__t123 = Get_Data_Unit_unit()
				goto end_branch_123
			}
		}
		{
			__ffi_effect_arg_121 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_118), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_119))), ".")
			__ffi_effect_arg_122 := false
			__t123 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_121, __ffi_effect_arg_122)
		}
	end_branch_123:
		_unused3_3_117 := __t123
		_ = _unused3_3_117
		ref_4_124 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_116))
		refRd_st_126 := gopurs_runtime.AsEffectRef(ref_4_124)
		refRd_st_126.Mu.Lock()
		refRd_val_126 := refRd_st_126.Val
		refRd_st_126.Mu.Unlock()
		dynamic_5_125 := refRd_val_126
		__inlEff_str_0_127 := __inlEff_str_0_115
		_ = __inlEff_str_0_127
		__inlEff_num_1_128 := dynamic_5_125.FloatVal()
		_ = __inlEff_num_1_128
		var __t132 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_128)) == (__inlEff_str_0_127) {
				__t132 = Get_Data_Unit_unit()
				goto end_branch_132
			}
		}
		{
			__ffi_effect_arg_130 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_127), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_128))), ".")
			__ffi_effect_arg_131 := false
			__t132 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_130, __ffi_effect_arg_131)
		}
	end_branch_132:
		_unused27_7_114 := __t132
		_ = _unused27_7_114
		__inlEff_str_0_134 := "5.212384849884261"
		__inlEff_num_1_135 := 5.212384849884261
		__inlEff_str_0_137 := __inlEff_str_0_134
		_ = __inlEff_str_0_137
		__inlEff_num_1_138 := __inlEff_num_1_135
		_ = __inlEff_num_1_138
		var __t142 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_138)) == (__inlEff_str_0_137) {
				__t142 = Get_Data_Unit_unit()
				goto end_branch_142
			}
		}
		{
			__ffi_effect_arg_140 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_137), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_138))), ".")
			__ffi_effect_arg_141 := false
			__t142 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_140, __ffi_effect_arg_141)
		}
	end_branch_142:
		_unused3_3_136 := __t142
		_ = _unused3_3_136
		ref_4_143 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_135))
		refRd_st_145 := gopurs_runtime.AsEffectRef(ref_4_143)
		refRd_st_145.Mu.Lock()
		refRd_val_145 := refRd_st_145.Val
		refRd_st_145.Mu.Unlock()
		dynamic_5_144 := refRd_val_145
		__inlEff_str_0_146 := __inlEff_str_0_134
		_ = __inlEff_str_0_146
		__inlEff_num_1_147 := dynamic_5_144.FloatVal()
		_ = __inlEff_num_1_147
		var __t151 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_147)) == (__inlEff_str_0_146) {
				__t151 = Get_Data_Unit_unit()
				goto end_branch_151
			}
		}
		{
			__ffi_effect_arg_149 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_146), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_147))), ".")
			__ffi_effect_arg_150 := false
			__t151 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_149, __ffi_effect_arg_150)
		}
	end_branch_151:
		_unused31_8_133 := __t151
		_ = _unused31_8_133
		__inlEff_str_0_153 := "13.958257048123212"
		__inlEff_num_1_154 := 13.958257048123212
		__inlEff_str_0_156 := __inlEff_str_0_153
		_ = __inlEff_str_0_156
		__inlEff_num_1_157 := __inlEff_num_1_154
		_ = __inlEff_num_1_157
		var __t161 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_157)) == (__inlEff_str_0_156) {
				__t161 = Get_Data_Unit_unit()
				goto end_branch_161
			}
		}
		{
			__ffi_effect_arg_159 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_156), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_157))), ".")
			__ffi_effect_arg_160 := false
			__t161 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_159, __ffi_effect_arg_160)
		}
	end_branch_161:
		_unused3_3_155 := __t161
		_ = _unused3_3_155
		ref_4_162 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_154))
		refRd_st_164 := gopurs_runtime.AsEffectRef(ref_4_162)
		refRd_st_164.Mu.Lock()
		refRd_val_164 := refRd_st_164.Val
		refRd_st_164.Mu.Unlock()
		dynamic_5_163 := refRd_val_164
		__inlEff_str_0_165 := __inlEff_str_0_153
		_ = __inlEff_str_0_165
		__inlEff_num_1_166 := dynamic_5_163.FloatVal()
		_ = __inlEff_num_1_166
		var __t170 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_166)) == (__inlEff_str_0_165) {
				__t170 = Get_Data_Unit_unit()
				goto end_branch_170
			}
		}
		{
			__ffi_effect_arg_168 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_165), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_166))), ".")
			__ffi_effect_arg_169 := false
			__t170 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_168, __ffi_effect_arg_169)
		}
	end_branch_170:
		_unused35_9_152 := __t170
		_ = _unused35_9_152
		__inlEff_str_0_172 := "32.96176575630599"
		__inlEff_num_1_173 := 32.96176575630599
		__inlEff_str_0_175 := __inlEff_str_0_172
		_ = __inlEff_str_0_175
		__inlEff_num_1_176 := __inlEff_num_1_173
		_ = __inlEff_num_1_176
		var __t180 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_176)) == (__inlEff_str_0_175) {
				__t180 = Get_Data_Unit_unit()
				goto end_branch_180
			}
		}
		{
			__ffi_effect_arg_178 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_175), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_176))), ".")
			__ffi_effect_arg_179 := false
			__t180 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_178, __ffi_effect_arg_179)
		}
	end_branch_180:
		_unused3_3_174 := __t180
		_ = _unused3_3_174
		ref_4_181 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_173))
		refRd_st_183 := gopurs_runtime.AsEffectRef(ref_4_181)
		refRd_st_183.Mu.Lock()
		refRd_val_183 := refRd_st_183.Val
		refRd_st_183.Mu.Unlock()
		dynamic_5_182 := refRd_val_183
		__inlEff_str_0_184 := __inlEff_str_0_172
		_ = __inlEff_str_0_184
		__inlEff_num_1_185 := dynamic_5_182.FloatVal()
		_ = __inlEff_num_1_185
		var __t189 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_185)) == (__inlEff_str_0_184) {
				__t189 = Get_Data_Unit_unit()
				goto end_branch_189
			}
		}
		{
			__ffi_effect_arg_187 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_184), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_185))), ".")
			__ffi_effect_arg_188 := false
			__t189 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_187, __ffi_effect_arg_188)
		}
	end_branch_189:
		_unused39_10_171 := __t189
		_ = _unused39_10_171
		__inlEff_str_0_191 := "38.47735512322269"
		__inlEff_num_1_192 := 38.47735512322269
		__inlEff_str_0_194 := __inlEff_str_0_191
		_ = __inlEff_str_0_194
		__inlEff_num_1_195 := __inlEff_num_1_192
		_ = __inlEff_num_1_195
		var __t199 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_195)) == (__inlEff_str_0_194) {
				__t199 = Get_Data_Unit_unit()
				goto end_branch_199
			}
		}
		{
			__ffi_effect_arg_197 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_194), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_195))), ".")
			__ffi_effect_arg_198 := false
			__t199 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_197, __ffi_effect_arg_198)
		}
	end_branch_199:
		_unused3_3_193 := __t199
		_ = _unused3_3_193
		ref_4_200 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_192))
		refRd_st_202 := gopurs_runtime.AsEffectRef(ref_4_200)
		refRd_st_202.Mu.Lock()
		refRd_val_202 := refRd_st_202.Val
		refRd_st_202.Mu.Unlock()
		dynamic_5_201 := refRd_val_202
		__inlEff_str_0_203 := __inlEff_str_0_191
		_ = __inlEff_str_0_203
		__inlEff_num_1_204 := dynamic_5_201.FloatVal()
		_ = __inlEff_num_1_204
		var __t208 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_204)) == (__inlEff_str_0_203) {
				__t208 = Get_Data_Unit_unit()
				goto end_branch_208
			}
		}
		{
			__ffi_effect_arg_206 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_203), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_204))), ".")
			__ffi_effect_arg_207 := false
			__t208 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_206, __ffi_effect_arg_207)
		}
	end_branch_208:
		_unused43_11_190 := __t208
		_ = _unused43_11_190
		__inlEff_str_0_210 := "10000000000.0"
		__inlEff_num_1_211 := 10000000000.0
		__inlEff_str_0_213 := __inlEff_str_0_210
		_ = __inlEff_str_0_213
		__inlEff_num_1_214 := __inlEff_num_1_211
		_ = __inlEff_num_1_214
		var __t218 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_214)) == (__inlEff_str_0_213) {
				__t218 = Get_Data_Unit_unit()
				goto end_branch_218
			}
		}
		{
			__ffi_effect_arg_216 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_213), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_214))), ".")
			__ffi_effect_arg_217 := false
			__t218 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_216, __ffi_effect_arg_217)
		}
	end_branch_218:
		_unused3_3_212 := __t218
		_ = _unused3_3_212
		ref_4_219 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_211))
		refRd_st_221 := gopurs_runtime.AsEffectRef(ref_4_219)
		refRd_st_221.Mu.Lock()
		refRd_val_221 := refRd_st_221.Val
		refRd_st_221.Mu.Unlock()
		dynamic_5_220 := refRd_val_221
		__inlEff_str_0_222 := __inlEff_str_0_210
		_ = __inlEff_str_0_222
		__inlEff_num_1_223 := dynamic_5_220.FloatVal()
		_ = __inlEff_num_1_223
		var __t227 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_223)) == (__inlEff_str_0_222) {
				__t227 = Get_Data_Unit_unit()
				goto end_branch_227
			}
		}
		{
			__ffi_effect_arg_225 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_222), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_223))), ".")
			__ffi_effect_arg_226 := false
			__t227 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_225, __ffi_effect_arg_226)
		}
	end_branch_227:
		_unused47_12_209 := __t227
		_ = _unused47_12_209
		__inlEff_str_0_229 := "10000000000.0"
		__inlEff_num_1_230 := 10000000000.0
		__inlEff_str_0_232 := __inlEff_str_0_229
		_ = __inlEff_str_0_232
		__inlEff_num_1_233 := __inlEff_num_1_230
		_ = __inlEff_num_1_233
		var __t237 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_233)) == (__inlEff_str_0_232) {
				__t237 = Get_Data_Unit_unit()
				goto end_branch_237
			}
		}
		{
			__ffi_effect_arg_235 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_232), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_233))), ".")
			__ffi_effect_arg_236 := false
			__t237 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_235, __ffi_effect_arg_236)
		}
	end_branch_237:
		_unused3_3_231 := __t237
		_ = _unused3_3_231
		ref_4_238 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_230))
		refRd_st_240 := gopurs_runtime.AsEffectRef(ref_4_238)
		refRd_st_240.Mu.Lock()
		refRd_val_240 := refRd_st_240.Val
		refRd_st_240.Mu.Unlock()
		dynamic_5_239 := refRd_val_240
		__inlEff_str_0_241 := __inlEff_str_0_229
		_ = __inlEff_str_0_241
		__inlEff_num_1_242 := dynamic_5_239.FloatVal()
		_ = __inlEff_num_1_242
		var __t246 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_242)) == (__inlEff_str_0_241) {
				__t246 = Get_Data_Unit_unit()
				goto end_branch_246
			}
		}
		{
			__ffi_effect_arg_244 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_241), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_242))), ".")
			__ffi_effect_arg_245 := false
			__t246 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_244, __ffi_effect_arg_245)
		}
	end_branch_246:
		_unused51_13_228 := __t246
		_ = _unused51_13_228
		__inlEff_str_0_248 := "0.00001"
		__inlEff_num_1_249 := 0.00001
		__inlEff_str_0_251 := __inlEff_str_0_248
		_ = __inlEff_str_0_251
		__inlEff_num_1_252 := __inlEff_num_1_249
		_ = __inlEff_num_1_252
		var __t256 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_252)) == (__inlEff_str_0_251) {
				__t256 = Get_Data_Unit_unit()
				goto end_branch_256
			}
		}
		{
			__ffi_effect_arg_254 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_251), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_252))), ".")
			__ffi_effect_arg_255 := false
			__t256 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_254, __ffi_effect_arg_255)
		}
	end_branch_256:
		_unused3_3_250 := __t256
		_ = _unused3_3_250
		ref_4_257 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_249))
		refRd_st_259 := gopurs_runtime.AsEffectRef(ref_4_257)
		refRd_st_259.Mu.Lock()
		refRd_val_259 := refRd_st_259.Val
		refRd_st_259.Mu.Unlock()
		dynamic_5_258 := refRd_val_259
		__inlEff_str_0_260 := __inlEff_str_0_248
		_ = __inlEff_str_0_260
		__inlEff_num_1_261 := dynamic_5_258.FloatVal()
		_ = __inlEff_num_1_261
		var __t265 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_261)) == (__inlEff_str_0_260) {
				__t265 = Get_Data_Unit_unit()
				goto end_branch_265
			}
		}
		{
			__ffi_effect_arg_263 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_260), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_261))), ".")
			__ffi_effect_arg_264 := false
			__t265 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_263, __ffi_effect_arg_264)
		}
	end_branch_265:
		_unused55_14_247 := __t265
		_ = _unused55_14_247
		__inlEff_str_0_267 := "0.00001"
		__inlEff_num_1_268 := 0.00001
		__inlEff_str_0_270 := __inlEff_str_0_267
		_ = __inlEff_str_0_270
		__inlEff_num_1_271 := __inlEff_num_1_268
		_ = __inlEff_num_1_271
		var __t275 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_271)) == (__inlEff_str_0_270) {
				__t275 = Get_Data_Unit_unit()
				goto end_branch_275
			}
		}
		{
			__ffi_effect_arg_273 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_270), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_271))), ".")
			__ffi_effect_arg_274 := false
			__t275 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_273, __ffi_effect_arg_274)
		}
	end_branch_275:
		_unused3_3_269 := __t275
		_ = _unused3_3_269
		ref_4_276 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_268))
		refRd_st_278 := gopurs_runtime.AsEffectRef(ref_4_276)
		refRd_st_278.Mu.Lock()
		refRd_val_278 := refRd_st_278.Val
		refRd_st_278.Mu.Unlock()
		dynamic_5_277 := refRd_val_278
		__inlEff_str_0_279 := __inlEff_str_0_267
		_ = __inlEff_str_0_279
		__inlEff_num_1_280 := dynamic_5_277.FloatVal()
		_ = __inlEff_num_1_280
		var __t284 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_280)) == (__inlEff_str_0_279) {
				__t284 = Get_Data_Unit_unit()
				goto end_branch_284
			}
		}
		{
			__ffi_effect_arg_282 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_279), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_280))), ".")
			__ffi_effect_arg_283 := false
			__t284 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_282, __ffi_effect_arg_283)
		}
	end_branch_284:
		_unused59_15_266 := __t284
		_ = _unused59_15_266
		__inlEff_str_0_286 := "1.5339794352098402e-118"
		__inlEff_num_1_287 := 1.5339794352098402e-118
		__inlEff_str_0_289 := __inlEff_str_0_286
		_ = __inlEff_str_0_289
		__inlEff_num_1_290 := __inlEff_num_1_287
		_ = __inlEff_num_1_290
		var __t294 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_290)) == (__inlEff_str_0_289) {
				__t294 = Get_Data_Unit_unit()
				goto end_branch_294
			}
		}
		{
			__ffi_effect_arg_292 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_289), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_290))), ".")
			__ffi_effect_arg_293 := false
			__t294 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_292, __ffi_effect_arg_293)
		}
	end_branch_294:
		_unused3_3_288 := __t294
		_ = _unused3_3_288
		ref_4_295 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_287))
		refRd_st_297 := gopurs_runtime.AsEffectRef(ref_4_295)
		refRd_st_297.Mu.Lock()
		refRd_val_297 := refRd_st_297.Val
		refRd_st_297.Mu.Unlock()
		dynamic_5_296 := refRd_val_297
		__inlEff_str_0_298 := __inlEff_str_0_286
		_ = __inlEff_str_0_298
		__inlEff_num_1_299 := dynamic_5_296.FloatVal()
		_ = __inlEff_num_1_299
		var __t303 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_299)) == (__inlEff_str_0_298) {
				__t303 = Get_Data_Unit_unit()
				goto end_branch_303
			}
		}
		{
			__ffi_effect_arg_301 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_298), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_299))), ".")
			__ffi_effect_arg_302 := false
			__t303 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_301, __ffi_effect_arg_302)
		}
	end_branch_303:
		_unused63_16_285 := __t303
		_ = _unused63_16_285
		__inlEff_str_0_305 := "2.108934760892056e-59"
		__inlEff_num_1_306 := 2.108934760892056e-59
		__inlEff_str_0_308 := __inlEff_str_0_305
		_ = __inlEff_str_0_308
		__inlEff_num_1_309 := __inlEff_num_1_306
		_ = __inlEff_num_1_309
		var __t313 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_309)) == (__inlEff_str_0_308) {
				__t313 = Get_Data_Unit_unit()
				goto end_branch_313
			}
		}
		{
			__ffi_effect_arg_311 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_308), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_309))), ".")
			__ffi_effect_arg_312 := false
			__t313 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_311, __ffi_effect_arg_312)
		}
	end_branch_313:
		_unused3_3_307 := __t313
		_ = _unused3_3_307
		ref_4_314 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_306))
		refRd_st_316 := gopurs_runtime.AsEffectRef(ref_4_314)
		refRd_st_316.Mu.Lock()
		refRd_val_316 := refRd_st_316.Val
		refRd_st_316.Mu.Unlock()
		dynamic_5_315 := refRd_val_316
		__inlEff_str_0_317 := __inlEff_str_0_305
		_ = __inlEff_str_0_317
		__inlEff_num_1_318 := dynamic_5_315.FloatVal()
		_ = __inlEff_num_1_318
		var __t322 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_318)) == (__inlEff_str_0_317) {
				__t322 = Get_Data_Unit_unit()
				goto end_branch_322
			}
		}
		{
			__ffi_effect_arg_320 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_317), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_318))), ".")
			__ffi_effect_arg_321 := false
			__t322 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_320, __ffi_effect_arg_321)
		}
	end_branch_322:
		_unused67_17_304 := __t322
		_ = _unused67_17_304
		__inlEff_str_0_324 := "2.250634744599241e-19"
		__inlEff_num_1_325 := 2.250634744599241e-19
		__inlEff_str_0_327 := __inlEff_str_0_324
		_ = __inlEff_str_0_327
		__inlEff_num_1_328 := __inlEff_num_1_325
		_ = __inlEff_num_1_328
		var __t332 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_328)) == (__inlEff_str_0_327) {
				__t332 = Get_Data_Unit_unit()
				goto end_branch_332
			}
		}
		{
			__ffi_effect_arg_330 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_327), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_328))), ".")
			__ffi_effect_arg_331 := false
			__t332 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_330, __ffi_effect_arg_331)
		}
	end_branch_332:
		_unused3_3_326 := __t332
		_ = _unused3_3_326
		ref_4_333 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_325))
		refRd_st_335 := gopurs_runtime.AsEffectRef(ref_4_333)
		refRd_st_335.Mu.Lock()
		refRd_val_335 := refRd_st_335.Val
		refRd_st_335.Mu.Unlock()
		dynamic_5_334 := refRd_val_335
		__inlEff_str_0_336 := __inlEff_str_0_324
		_ = __inlEff_str_0_336
		__inlEff_num_1_337 := dynamic_5_334.FloatVal()
		_ = __inlEff_num_1_337
		var __t341 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_337)) == (__inlEff_str_0_336) {
				__t341 = Get_Data_Unit_unit()
				goto end_branch_341
			}
		}
		{
			__ffi_effect_arg_339 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_336), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_337))), ".")
			__ffi_effect_arg_340 := false
			__t341 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_339, __ffi_effect_arg_340)
		}
	end_branch_341:
		_unused71_18_323 := __t341
		_ = _unused71_18_323
		__inlEff_str_0_343 := "5.960464477539063e-8"
		__inlEff_num_1_344 := 5.960464477539063e-8
		__inlEff_str_0_346 := __inlEff_str_0_343
		_ = __inlEff_str_0_346
		__inlEff_num_1_347 := __inlEff_num_1_344
		_ = __inlEff_num_1_347
		var __t351 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_347)) == (__inlEff_str_0_346) {
				__t351 = Get_Data_Unit_unit()
				goto end_branch_351
			}
		}
		{
			__ffi_effect_arg_349 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_346), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_347))), ".")
			__ffi_effect_arg_350 := false
			__t351 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_349, __ffi_effect_arg_350)
		}
	end_branch_351:
		_unused3_3_345 := __t351
		_ = _unused3_3_345
		ref_4_352 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_344))
		refRd_st_354 := gopurs_runtime.AsEffectRef(ref_4_352)
		refRd_st_354.Mu.Lock()
		refRd_val_354 := refRd_st_354.Val
		refRd_st_354.Mu.Unlock()
		dynamic_5_353 := refRd_val_354
		__inlEff_str_0_355 := __inlEff_str_0_343
		_ = __inlEff_str_0_355
		__inlEff_num_1_356 := dynamic_5_353.FloatVal()
		_ = __inlEff_num_1_356
		var __t360 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_356)) == (__inlEff_str_0_355) {
				__t360 = Get_Data_Unit_unit()
				goto end_branch_360
			}
		}
		{
			__ffi_effect_arg_358 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_355), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_356))), ".")
			__ffi_effect_arg_359 := false
			__t360 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_358, __ffi_effect_arg_359)
		}
	end_branch_360:
		_unused75_19_342 := __t360
		_ = _unused75_19_342
		__inlEff_str_0_362 := "5e-324"
		__inlEff_num_1_363 := 5e-324
		__inlEff_str_0_365 := __inlEff_str_0_362
		_ = __inlEff_str_0_365
		__inlEff_num_1_366 := __inlEff_num_1_363
		_ = __inlEff_num_1_366
		var __t370 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_366)) == (__inlEff_str_0_365) {
				__t370 = Get_Data_Unit_unit()
				goto end_branch_370
			}
		}
		{
			__ffi_effect_arg_368 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_365), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_366))), ".")
			__ffi_effect_arg_369 := false
			__t370 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_368, __ffi_effect_arg_369)
		}
	end_branch_370:
		_unused3_3_364 := __t370
		_ = _unused3_3_364
		ref_4_371 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_363))
		refRd_st_373 := gopurs_runtime.AsEffectRef(ref_4_371)
		refRd_st_373.Mu.Lock()
		refRd_val_373 := refRd_st_373.Val
		refRd_st_373.Mu.Unlock()
		dynamic_5_372 := refRd_val_373
		__inlEff_str_0_374 := __inlEff_str_0_362
		_ = __inlEff_str_0_374
		__inlEff_num_1_375 := dynamic_5_372.FloatVal()
		_ = __inlEff_num_1_375
		var __t379 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_375)) == (__inlEff_str_0_374) {
				__t379 = Get_Data_Unit_unit()
				goto end_branch_379
			}
		}
		{
			__ffi_effect_arg_377 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_374), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_375))), ".")
			__ffi_effect_arg_378 := false
			__t379 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_377, __ffi_effect_arg_378)
		}
	end_branch_379:
		_unused79_20_361 := __t379
		_ = _unused79_20_361
		__inlEff_str_0_381 := "5e-324"
		__inlEff_num_1_382 := 5e-324
		__inlEff_str_0_384 := __inlEff_str_0_381
		_ = __inlEff_str_0_384
		__inlEff_num_1_385 := __inlEff_num_1_382
		_ = __inlEff_num_1_385
		var __t389 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_385)) == (__inlEff_str_0_384) {
				__t389 = Get_Data_Unit_unit()
				goto end_branch_389
			}
		}
		{
			__ffi_effect_arg_387 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_384), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_385))), ".")
			__ffi_effect_arg_388 := false
			__t389 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_387, __ffi_effect_arg_388)
		}
	end_branch_389:
		_unused3_3_383 := __t389
		_ = _unused3_3_383
		ref_4_390 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_382))
		refRd_st_392 := gopurs_runtime.AsEffectRef(ref_4_390)
		refRd_st_392.Mu.Lock()
		refRd_val_392 := refRd_st_392.Val
		refRd_st_392.Mu.Unlock()
		dynamic_5_391 := refRd_val_392
		__inlEff_str_0_393 := __inlEff_str_0_381
		_ = __inlEff_str_0_393
		__inlEff_num_1_394 := dynamic_5_391.FloatVal()
		_ = __inlEff_num_1_394
		var __t398 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_394)) == (__inlEff_str_0_393) {
				__t398 = Get_Data_Unit_unit()
				goto end_branch_398
			}
		}
		{
			__ffi_effect_arg_396 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_393), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_394))), ".")
			__ffi_effect_arg_397 := false
			__t398 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_396, __ffi_effect_arg_397)
		}
	end_branch_398:
		_unused83_21_380 := __t398
		_ = _unused83_21_380
		__inlEff_str_0_400 := "0.0"
		__inlEff_num_1_401 := 0.0
		__inlEff_str_0_403 := __inlEff_str_0_400
		_ = __inlEff_str_0_403
		__inlEff_num_1_404 := __inlEff_num_1_401
		_ = __inlEff_num_1_404
		var __t408 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_404)) == (__inlEff_str_0_403) {
				__t408 = Get_Data_Unit_unit()
				goto end_branch_408
			}
		}
		{
			__ffi_effect_arg_406 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_403), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_404))), ".")
			__ffi_effect_arg_407 := false
			__t408 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_406, __ffi_effect_arg_407)
		}
	end_branch_408:
		_unused3_3_402 := __t408
		_ = _unused3_3_402
		ref_4_409 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_401))
		refRd_st_411 := gopurs_runtime.AsEffectRef(ref_4_409)
		refRd_st_411.Mu.Lock()
		refRd_val_411 := refRd_st_411.Val
		refRd_st_411.Mu.Unlock()
		dynamic_5_410 := refRd_val_411
		__inlEff_str_0_412 := __inlEff_str_0_400
		_ = __inlEff_str_0_412
		__inlEff_num_1_413 := dynamic_5_410.FloatVal()
		_ = __inlEff_num_1_413
		var __t417 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_413)) == (__inlEff_str_0_412) {
				__t417 = Get_Data_Unit_unit()
				goto end_branch_417
			}
		}
		{
			__ffi_effect_arg_415 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_412), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_413))), ".")
			__ffi_effect_arg_416 := false
			__t417 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_415, __ffi_effect_arg_416)
		}
	end_branch_417:
		_unused87_22_399 := __t417
		_ = _unused87_22_399
		__inlEff_str_0_419 := "0.0"
		__inlEff_num_1_420 := gopurs_runtime.NegativeZero()
		__inlEff_str_0_422 := __inlEff_str_0_419
		_ = __inlEff_str_0_422
		__inlEff_num_1_423 := __inlEff_num_1_420
		_ = __inlEff_num_1_423
		var __t427 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_423)) == (__inlEff_str_0_422) {
				__t427 = Get_Data_Unit_unit()
				goto end_branch_427
			}
		}
		{
			__ffi_effect_arg_425 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_422), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_423))), ".")
			__ffi_effect_arg_426 := false
			__t427 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_425, __ffi_effect_arg_426)
		}
	end_branch_427:
		_unused3_3_421 := __t427
		_ = _unused3_3_421
		ref_4_428 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_420))
		refRd_st_430 := gopurs_runtime.AsEffectRef(ref_4_428)
		refRd_st_430.Mu.Lock()
		refRd_val_430 := refRd_st_430.Val
		refRd_st_430.Mu.Unlock()
		dynamic_5_429 := refRd_val_430
		__inlEff_str_0_431 := __inlEff_str_0_419
		_ = __inlEff_str_0_431
		__inlEff_num_1_432 := dynamic_5_429.FloatVal()
		_ = __inlEff_num_1_432
		var __t436 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_432)) == (__inlEff_str_0_431) {
				__t436 = Get_Data_Unit_unit()
				goto end_branch_436
			}
		}
		{
			__ffi_effect_arg_434 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_431), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_432))), ".")
			__ffi_effect_arg_435 := false
			__t436 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_434, __ffi_effect_arg_435)
		}
	end_branch_436:
		_unused91_23_418 := __t436
		_ = _unused91_23_418
		__inlEff_str_0_438 := "-5e-324"
		__inlEff_num_1_439 := -5e-324
		__inlEff_str_0_441 := __inlEff_str_0_438
		_ = __inlEff_str_0_441
		__inlEff_num_1_442 := __inlEff_num_1_439
		_ = __inlEff_num_1_442
		var __t446 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_442)) == (__inlEff_str_0_441) {
				__t446 = Get_Data_Unit_unit()
				goto end_branch_446
			}
		}
		{
			__ffi_effect_arg_444 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_441), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_442))), ".")
			__ffi_effect_arg_445 := false
			__t446 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_444, __ffi_effect_arg_445)
		}
	end_branch_446:
		_unused3_3_440 := __t446
		_ = _unused3_3_440
		ref_4_447 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_439))
		refRd_st_449 := gopurs_runtime.AsEffectRef(ref_4_447)
		refRd_st_449.Mu.Lock()
		refRd_val_449 := refRd_st_449.Val
		refRd_st_449.Mu.Unlock()
		dynamic_5_448 := refRd_val_449
		__inlEff_str_0_450 := __inlEff_str_0_438
		_ = __inlEff_str_0_450
		__inlEff_num_1_451 := dynamic_5_448.FloatVal()
		_ = __inlEff_num_1_451
		var __t455 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_451)) == (__inlEff_str_0_450) {
				__t455 = Get_Data_Unit_unit()
				goto end_branch_455
			}
		}
		{
			__ffi_effect_arg_453 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_450), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_451))), ".")
			__ffi_effect_arg_454 := false
			__t455 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_453, __ffi_effect_arg_454)
		}
	end_branch_455:
		_unused95_24_437 := __t455
		_ = _unused95_24_437
		__inlEff_str_0_457 := "1e-7"
		__inlEff_num_1_458 := 1e-7
		__inlEff_str_0_460 := __inlEff_str_0_457
		_ = __inlEff_str_0_460
		__inlEff_num_1_461 := __inlEff_num_1_458
		_ = __inlEff_num_1_461
		var __t465 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_461)) == (__inlEff_str_0_460) {
				__t465 = Get_Data_Unit_unit()
				goto end_branch_465
			}
		}
		{
			__ffi_effect_arg_463 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_460), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_461))), ".")
			__ffi_effect_arg_464 := false
			__t465 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_463, __ffi_effect_arg_464)
		}
	end_branch_465:
		_unused3_3_459 := __t465
		_ = _unused3_3_459
		ref_4_466 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_458))
		refRd_st_468 := gopurs_runtime.AsEffectRef(ref_4_466)
		refRd_st_468.Mu.Lock()
		refRd_val_468 := refRd_st_468.Val
		refRd_st_468.Mu.Unlock()
		dynamic_5_467 := refRd_val_468
		__inlEff_str_0_469 := __inlEff_str_0_457
		_ = __inlEff_str_0_469
		__inlEff_num_1_470 := dynamic_5_467.FloatVal()
		_ = __inlEff_num_1_470
		var __t474 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_470)) == (__inlEff_str_0_469) {
				__t474 = Get_Data_Unit_unit()
				goto end_branch_474
			}
		}
		{
			__ffi_effect_arg_472 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_469), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_470))), ".")
			__ffi_effect_arg_473 := false
			__t474 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_472, __ffi_effect_arg_473)
		}
	end_branch_474:
		_unused99_25_456 := __t474
		_ = _unused99_25_456
		__inlEff_str_0_476 := "-1e-7"
		__inlEff_num_1_477 := -1e-7
		__inlEff_str_0_479 := __inlEff_str_0_476
		_ = __inlEff_str_0_479
		__inlEff_num_1_480 := __inlEff_num_1_477
		_ = __inlEff_num_1_480
		var __t484 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_480)) == (__inlEff_str_0_479) {
				__t484 = Get_Data_Unit_unit()
				goto end_branch_484
			}
		}
		{
			__ffi_effect_arg_482 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_479), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_480))), ".")
			__ffi_effect_arg_483 := false
			__t484 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_482, __ffi_effect_arg_483)
		}
	end_branch_484:
		_unused3_3_478 := __t484
		_ = _unused3_3_478
		ref_4_485 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_477))
		refRd_st_487 := gopurs_runtime.AsEffectRef(ref_4_485)
		refRd_st_487.Mu.Lock()
		refRd_val_487 := refRd_st_487.Val
		refRd_st_487.Mu.Unlock()
		dynamic_5_486 := refRd_val_487
		__inlEff_str_0_488 := __inlEff_str_0_476
		_ = __inlEff_str_0_488
		__inlEff_num_1_489 := dynamic_5_486.FloatVal()
		_ = __inlEff_num_1_489
		var __t493 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_489)) == (__inlEff_str_0_488) {
				__t493 = Get_Data_Unit_unit()
				goto end_branch_493
			}
		}
		{
			__ffi_effect_arg_491 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_488), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_489))), ".")
			__ffi_effect_arg_492 := false
			__t493 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_491, __ffi_effect_arg_492)
		}
	end_branch_493:
		_unused103_26_475 := __t493
		_ = _unused103_26_475
		__inlEff_str_0_495 := "1e-8"
		__inlEff_num_1_496 := 1e-8
		__inlEff_str_0_498 := __inlEff_str_0_495
		_ = __inlEff_str_0_498
		__inlEff_num_1_499 := __inlEff_num_1_496
		_ = __inlEff_num_1_499
		var __t503 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_499)) == (__inlEff_str_0_498) {
				__t503 = Get_Data_Unit_unit()
				goto end_branch_503
			}
		}
		{
			__ffi_effect_arg_501 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_498), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_499))), ".")
			__ffi_effect_arg_502 := false
			__t503 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_501, __ffi_effect_arg_502)
		}
	end_branch_503:
		_unused3_3_497 := __t503
		_ = _unused3_3_497
		ref_4_504 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_496))
		refRd_st_506 := gopurs_runtime.AsEffectRef(ref_4_504)
		refRd_st_506.Mu.Lock()
		refRd_val_506 := refRd_st_506.Val
		refRd_st_506.Mu.Unlock()
		dynamic_5_505 := refRd_val_506
		__inlEff_str_0_507 := __inlEff_str_0_495
		_ = __inlEff_str_0_507
		__inlEff_num_1_508 := dynamic_5_505.FloatVal()
		_ = __inlEff_num_1_508
		var __t512 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_508)) == (__inlEff_str_0_507) {
				__t512 = Get_Data_Unit_unit()
				goto end_branch_512
			}
		}
		{
			__ffi_effect_arg_510 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_507), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_508))), ".")
			__ffi_effect_arg_511 := false
			__t512 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_510, __ffi_effect_arg_511)
		}
	end_branch_512:
		_unused107_27_494 := __t512
		_ = _unused107_27_494
		__inlEff_str_0_514 := "1e-9"
		__inlEff_num_1_515 := 1e-9
		__inlEff_str_0_517 := __inlEff_str_0_514
		_ = __inlEff_str_0_517
		__inlEff_num_1_518 := __inlEff_num_1_515
		_ = __inlEff_num_1_518
		var __t522 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_518)) == (__inlEff_str_0_517) {
				__t522 = Get_Data_Unit_unit()
				goto end_branch_522
			}
		}
		{
			__ffi_effect_arg_520 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_517), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_518))), ".")
			__ffi_effect_arg_521 := false
			__t522 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_520, __ffi_effect_arg_521)
		}
	end_branch_522:
		_unused3_3_516 := __t522
		_ = _unused3_3_516
		ref_4_523 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_515))
		refRd_st_525 := gopurs_runtime.AsEffectRef(ref_4_523)
		refRd_st_525.Mu.Lock()
		refRd_val_525 := refRd_st_525.Val
		refRd_st_525.Mu.Unlock()
		dynamic_5_524 := refRd_val_525
		__inlEff_str_0_526 := __inlEff_str_0_514
		_ = __inlEff_str_0_526
		__inlEff_num_1_527 := dynamic_5_524.FloatVal()
		_ = __inlEff_num_1_527
		var __t531 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_527)) == (__inlEff_str_0_526) {
				__t531 = Get_Data_Unit_unit()
				goto end_branch_531
			}
		}
		{
			__ffi_effect_arg_529 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_526), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_527))), ".")
			__ffi_effect_arg_530 := false
			__t531 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_529, __ffi_effect_arg_530)
		}
	end_branch_531:
		_unused111_28_513 := __t531
		_ = _unused111_28_513
		__inlEff_str_0_533 := "0.000001"
		__inlEff_num_1_534 := 0.000001
		__inlEff_str_0_536 := __inlEff_str_0_533
		_ = __inlEff_str_0_536
		__inlEff_num_1_537 := __inlEff_num_1_534
		_ = __inlEff_num_1_537
		var __t541 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_537)) == (__inlEff_str_0_536) {
				__t541 = Get_Data_Unit_unit()
				goto end_branch_541
			}
		}
		{
			__ffi_effect_arg_539 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_536), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_537))), ".")
			__ffi_effect_arg_540 := false
			__t541 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_539, __ffi_effect_arg_540)
		}
	end_branch_541:
		_unused3_3_535 := __t541
		_ = _unused3_3_535
		ref_4_542 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_534))
		refRd_st_544 := gopurs_runtime.AsEffectRef(ref_4_542)
		refRd_st_544.Mu.Lock()
		refRd_val_544 := refRd_st_544.Val
		refRd_st_544.Mu.Unlock()
		dynamic_5_543 := refRd_val_544
		__inlEff_str_0_545 := __inlEff_str_0_533
		_ = __inlEff_str_0_545
		__inlEff_num_1_546 := dynamic_5_543.FloatVal()
		_ = __inlEff_num_1_546
		var __t550 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_546)) == (__inlEff_str_0_545) {
				__t550 = Get_Data_Unit_unit()
				goto end_branch_550
			}
		}
		{
			__ffi_effect_arg_548 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_545), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_546))), ".")
			__ffi_effect_arg_549 := false
			__t550 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_548, __ffi_effect_arg_549)
		}
	end_branch_550:
		_unused115_29_532 := __t550
		_ = _unused115_29_532
		__inlEff_str_0_552 := "9.999999999999997e-7"
		__inlEff_num_1_553 := 9.999999999999997e-7
		__inlEff_str_0_555 := __inlEff_str_0_552
		_ = __inlEff_str_0_555
		__inlEff_num_1_556 := __inlEff_num_1_553
		_ = __inlEff_num_1_556
		var __t560 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_556)) == (__inlEff_str_0_555) {
				__t560 = Get_Data_Unit_unit()
				goto end_branch_560
			}
		}
		{
			__ffi_effect_arg_558 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_555), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_556))), ".")
			__ffi_effect_arg_559 := false
			__t560 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_558, __ffi_effect_arg_559)
		}
	end_branch_560:
		_unused3_3_554 := __t560
		_ = _unused3_3_554
		ref_4_561 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_553))
		refRd_st_563 := gopurs_runtime.AsEffectRef(ref_4_561)
		refRd_st_563.Mu.Lock()
		refRd_val_563 := refRd_st_563.Val
		refRd_st_563.Mu.Unlock()
		dynamic_5_562 := refRd_val_563
		__inlEff_str_0_564 := __inlEff_str_0_552
		_ = __inlEff_str_0_564
		__inlEff_num_1_565 := dynamic_5_562.FloatVal()
		_ = __inlEff_num_1_565
		var __t569 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_565)) == (__inlEff_str_0_564) {
				__t569 = Get_Data_Unit_unit()
				goto end_branch_569
			}
		}
		{
			__ffi_effect_arg_567 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_564), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_565))), ".")
			__ffi_effect_arg_568 := false
			__t569 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_567, __ffi_effect_arg_568)
		}
	end_branch_569:
		_unused119_30_551 := __t569
		_ = _unused119_30_551
		__inlEff_str_0_571 := "100000000000000000000.0"
		__inlEff_num_1_572 := 100000000000000000000.0
		__inlEff_str_0_574 := __inlEff_str_0_571
		_ = __inlEff_str_0_574
		__inlEff_num_1_575 := __inlEff_num_1_572
		_ = __inlEff_num_1_575
		var __t579 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_575)) == (__inlEff_str_0_574) {
				__t579 = Get_Data_Unit_unit()
				goto end_branch_579
			}
		}
		{
			__ffi_effect_arg_577 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_574), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_575))), ".")
			__ffi_effect_arg_578 := false
			__t579 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_577, __ffi_effect_arg_578)
		}
	end_branch_579:
		_unused3_3_573 := __t579
		_ = _unused3_3_573
		ref_4_580 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_572))
		refRd_st_582 := gopurs_runtime.AsEffectRef(ref_4_580)
		refRd_st_582.Mu.Lock()
		refRd_val_582 := refRd_st_582.Val
		refRd_st_582.Mu.Unlock()
		dynamic_5_581 := refRd_val_582
		__inlEff_str_0_583 := __inlEff_str_0_571
		_ = __inlEff_str_0_583
		__inlEff_num_1_584 := dynamic_5_581.FloatVal()
		_ = __inlEff_num_1_584
		var __t588 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_584)) == (__inlEff_str_0_583) {
				__t588 = Get_Data_Unit_unit()
				goto end_branch_588
			}
		}
		{
			__ffi_effect_arg_586 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_583), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_584))), ".")
			__ffi_effect_arg_587 := false
			__t588 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_586, __ffi_effect_arg_587)
		}
	end_branch_588:
		_unused123_31_570 := __t588
		_ = _unused123_31_570
		__inlEff_str_0_590 := "999999999999999900000.0"
		__inlEff_num_1_591 := 999999999999999900000.0
		__inlEff_str_0_593 := __inlEff_str_0_590
		_ = __inlEff_str_0_593
		__inlEff_num_1_594 := __inlEff_num_1_591
		_ = __inlEff_num_1_594
		var __t598 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_594)) == (__inlEff_str_0_593) {
				__t598 = Get_Data_Unit_unit()
				goto end_branch_598
			}
		}
		{
			__ffi_effect_arg_596 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_593), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_594))), ".")
			__ffi_effect_arg_597 := false
			__t598 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_596, __ffi_effect_arg_597)
		}
	end_branch_598:
		_unused3_3_592 := __t598
		_ = _unused3_3_592
		ref_4_599 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_591))
		refRd_st_601 := gopurs_runtime.AsEffectRef(ref_4_599)
		refRd_st_601.Mu.Lock()
		refRd_val_601 := refRd_st_601.Val
		refRd_st_601.Mu.Unlock()
		dynamic_5_600 := refRd_val_601
		__inlEff_str_0_602 := __inlEff_str_0_590
		_ = __inlEff_str_0_602
		__inlEff_num_1_603 := dynamic_5_600.FloatVal()
		_ = __inlEff_num_1_603
		var __t607 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_603)) == (__inlEff_str_0_602) {
				__t607 = Get_Data_Unit_unit()
				goto end_branch_607
			}
		}
		{
			__ffi_effect_arg_605 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_602), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_603))), ".")
			__ffi_effect_arg_606 := false
			__t607 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_605, __ffi_effect_arg_606)
		}
	end_branch_607:
		_unused127_32_589 := __t607
		_ = _unused127_32_589
		__inlEff_str_0_609 := "1e+21"
		__inlEff_num_1_610 := 1e+21
		__inlEff_str_0_612 := __inlEff_str_0_609
		_ = __inlEff_str_0_612
		__inlEff_num_1_613 := __inlEff_num_1_610
		_ = __inlEff_num_1_613
		var __t617 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_613)) == (__inlEff_str_0_612) {
				__t617 = Get_Data_Unit_unit()
				goto end_branch_617
			}
		}
		{
			__ffi_effect_arg_615 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_612), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_613))), ".")
			__ffi_effect_arg_616 := false
			__t617 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_615, __ffi_effect_arg_616)
		}
	end_branch_617:
		_unused3_3_611 := __t617
		_ = _unused3_3_611
		ref_4_618 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_610))
		refRd_st_620 := gopurs_runtime.AsEffectRef(ref_4_618)
		refRd_st_620.Mu.Lock()
		refRd_val_620 := refRd_st_620.Val
		refRd_st_620.Mu.Unlock()
		dynamic_5_619 := refRd_val_620
		__inlEff_str_0_621 := __inlEff_str_0_609
		_ = __inlEff_str_0_621
		__inlEff_num_1_622 := dynamic_5_619.FloatVal()
		_ = __inlEff_num_1_622
		var __t626 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_622)) == (__inlEff_str_0_621) {
				__t626 = Get_Data_Unit_unit()
				goto end_branch_626
			}
		}
		{
			__ffi_effect_arg_624 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_621), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_622))), ".")
			__ffi_effect_arg_625 := false
			__t626 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_624, __ffi_effect_arg_625)
		}
	end_branch_626:
		_unused131_33_608 := __t626
		_ = _unused131_33_608
		__inlEff_str_0_628 := "-1e+21"
		__inlEff_num_1_629 := -1e+21
		__inlEff_str_0_631 := __inlEff_str_0_628
		_ = __inlEff_str_0_631
		__inlEff_num_1_632 := __inlEff_num_1_629
		_ = __inlEff_num_1_632
		var __t636 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_632)) == (__inlEff_str_0_631) {
				__t636 = Get_Data_Unit_unit()
				goto end_branch_636
			}
		}
		{
			__ffi_effect_arg_634 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_631), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_632))), ".")
			__ffi_effect_arg_635 := false
			__t636 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_634, __ffi_effect_arg_635)
		}
	end_branch_636:
		_unused3_3_630 := __t636
		_ = _unused3_3_630
		ref_4_637 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_629))
		refRd_st_639 := gopurs_runtime.AsEffectRef(ref_4_637)
		refRd_st_639.Mu.Lock()
		refRd_val_639 := refRd_st_639.Val
		refRd_st_639.Mu.Unlock()
		dynamic_5_638 := refRd_val_639
		__inlEff_str_0_640 := __inlEff_str_0_628
		_ = __inlEff_str_0_640
		__inlEff_num_1_641 := dynamic_5_638.FloatVal()
		_ = __inlEff_num_1_641
		var __t645 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_641)) == (__inlEff_str_0_640) {
				__t645 = Get_Data_Unit_unit()
				goto end_branch_645
			}
		}
		{
			__ffi_effect_arg_643 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_640), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_641))), ".")
			__ffi_effect_arg_644 := false
			__t645 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_643, __ffi_effect_arg_644)
		}
	end_branch_645:
		_unused135_34_627 := __t645
		_ = _unused135_34_627
		__inlEff_str_0_647 := "9007199254740991.0"
		__inlEff_num_1_648 := 9007199254740991.0
		__inlEff_str_0_650 := __inlEff_str_0_647
		_ = __inlEff_str_0_650
		__inlEff_num_1_651 := __inlEff_num_1_648
		_ = __inlEff_num_1_651
		var __t655 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_651)) == (__inlEff_str_0_650) {
				__t655 = Get_Data_Unit_unit()
				goto end_branch_655
			}
		}
		{
			__ffi_effect_arg_653 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_650), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_651))), ".")
			__ffi_effect_arg_654 := false
			__t655 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_653, __ffi_effect_arg_654)
		}
	end_branch_655:
		_unused3_3_649 := __t655
		_ = _unused3_3_649
		ref_4_656 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_648))
		refRd_st_658 := gopurs_runtime.AsEffectRef(ref_4_656)
		refRd_st_658.Mu.Lock()
		refRd_val_658 := refRd_st_658.Val
		refRd_st_658.Mu.Unlock()
		dynamic_5_657 := refRd_val_658
		__inlEff_str_0_659 := __inlEff_str_0_647
		_ = __inlEff_str_0_659
		__inlEff_num_1_660 := dynamic_5_657.FloatVal()
		_ = __inlEff_num_1_660
		var __t664 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_660)) == (__inlEff_str_0_659) {
				__t664 = Get_Data_Unit_unit()
				goto end_branch_664
			}
		}
		{
			__ffi_effect_arg_662 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_659), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_660))), ".")
			__ffi_effect_arg_663 := false
			__t664 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_662, __ffi_effect_arg_663)
		}
	end_branch_664:
		_unused139_35_646 := __t664
		_ = _unused139_35_646
		__inlEff_str_0_666 := "1000000000000000100.0"
		__inlEff_num_1_667 := 1000000000000000100.0
		__inlEff_str_0_669 := __inlEff_str_0_666
		_ = __inlEff_str_0_669
		__inlEff_num_1_670 := __inlEff_num_1_667
		_ = __inlEff_num_1_670
		var __t674 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_670)) == (__inlEff_str_0_669) {
				__t674 = Get_Data_Unit_unit()
				goto end_branch_674
			}
		}
		{
			__ffi_effect_arg_672 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_669), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_670))), ".")
			__ffi_effect_arg_673 := false
			__t674 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_672, __ffi_effect_arg_673)
		}
	end_branch_674:
		_unused3_3_668 := __t674
		_ = _unused3_3_668
		ref_4_675 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_667))
		refRd_st_677 := gopurs_runtime.AsEffectRef(ref_4_675)
		refRd_st_677.Mu.Lock()
		refRd_val_677 := refRd_st_677.Val
		refRd_st_677.Mu.Unlock()
		dynamic_5_676 := refRd_val_677
		__inlEff_str_0_678 := __inlEff_str_0_666
		_ = __inlEff_str_0_678
		__inlEff_num_1_679 := dynamic_5_676.FloatVal()
		_ = __inlEff_num_1_679
		var __t683 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_679)) == (__inlEff_str_0_678) {
				__t683 = Get_Data_Unit_unit()
				goto end_branch_683
			}
		}
		{
			__ffi_effect_arg_681 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_678), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_679))), ".")
			__ffi_effect_arg_682 := false
			__t683 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_681, __ffi_effect_arg_682)
		}
	end_branch_683:
		_unused143_36_665 := __t683
		_ = _unused143_36_665
		__inlEff_str_0_685 := "2.2250738585072014e-308"
		__inlEff_num_1_686 := 2.2250738585072014e-308
		__inlEff_str_0_688 := __inlEff_str_0_685
		_ = __inlEff_str_0_688
		__inlEff_num_1_689 := __inlEff_num_1_686
		_ = __inlEff_num_1_689
		var __t693 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_689)) == (__inlEff_str_0_688) {
				__t693 = Get_Data_Unit_unit()
				goto end_branch_693
			}
		}
		{
			__ffi_effect_arg_691 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_688), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_689))), ".")
			__ffi_effect_arg_692 := false
			__t693 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_691, __ffi_effect_arg_692)
		}
	end_branch_693:
		_unused3_3_687 := __t693
		_ = _unused3_3_687
		ref_4_694 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_686))
		refRd_st_696 := gopurs_runtime.AsEffectRef(ref_4_694)
		refRd_st_696.Mu.Lock()
		refRd_val_696 := refRd_st_696.Val
		refRd_st_696.Mu.Unlock()
		dynamic_5_695 := refRd_val_696
		__inlEff_str_0_697 := __inlEff_str_0_685
		_ = __inlEff_str_0_697
		__inlEff_num_1_698 := dynamic_5_695.FloatVal()
		_ = __inlEff_num_1_698
		var __t702 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_698)) == (__inlEff_str_0_697) {
				__t702 = Get_Data_Unit_unit()
				goto end_branch_702
			}
		}
		{
			__ffi_effect_arg_700 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_697), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_698))), ".")
			__ffi_effect_arg_701 := false
			__t702 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_700, __ffi_effect_arg_701)
		}
	end_branch_702:
		_unused147_37_684 := __t702
		_ = _unused147_37_684
		__inlEff_str_0_704 := "1.7976931348623157e+308"
		__inlEff_num_1_705 := 1.7976931348623157e+308
		__inlEff_str_0_707 := __inlEff_str_0_704
		_ = __inlEff_str_0_707
		__inlEff_num_1_708 := __inlEff_num_1_705
		_ = __inlEff_num_1_708
		var __t712 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_708)) == (__inlEff_str_0_707) {
				__t712 = Get_Data_Unit_unit()
				goto end_branch_712
			}
		}
		{
			__ffi_effect_arg_710 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_707), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_708))), ".")
			__ffi_effect_arg_711 := false
			__t712 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_710, __ffi_effect_arg_711)
		}
	end_branch_712:
		_unused3_3_706 := __t712
		_ = _unused3_3_706
		ref_4_713 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_705))
		refRd_st_715 := gopurs_runtime.AsEffectRef(ref_4_713)
		refRd_st_715.Mu.Lock()
		refRd_val_715 := refRd_st_715.Val
		refRd_st_715.Mu.Unlock()
		dynamic_5_714 := refRd_val_715
		__inlEff_str_0_716 := __inlEff_str_0_704
		_ = __inlEff_str_0_716
		__inlEff_num_1_717 := dynamic_5_714.FloatVal()
		_ = __inlEff_num_1_717
		var __t721 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_717)) == (__inlEff_str_0_716) {
				__t721 = Get_Data_Unit_unit()
				goto end_branch_721
			}
		}
		{
			__ffi_effect_arg_719 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_716), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_717))), ".")
			__ffi_effect_arg_720 := false
			__t721 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_719, __ffi_effect_arg_720)
		}
	end_branch_721:
		_unused151_38_703 := __t721
		_ = _unused151_38_703
		__inlEff_str_0_723 := "Infinity"
		__inlEff_num_1_724 := math.Inf(1)
		__inlEff_str_0_726 := __inlEff_str_0_723
		_ = __inlEff_str_0_726
		__inlEff_num_1_727 := __inlEff_num_1_724
		_ = __inlEff_num_1_727
		var __t731 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_727)) == (__inlEff_str_0_726) {
				__t731 = Get_Data_Unit_unit()
				goto end_branch_731
			}
		}
		{
			__ffi_effect_arg_729 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_726), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_727))), ".")
			__ffi_effect_arg_730 := false
			__t731 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_729, __ffi_effect_arg_730)
		}
	end_branch_731:
		_unused3_3_725 := __t731
		_ = _unused3_3_725
		ref_4_732 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_724))
		refRd_st_734 := gopurs_runtime.AsEffectRef(ref_4_732)
		refRd_st_734.Mu.Lock()
		refRd_val_734 := refRd_st_734.Val
		refRd_st_734.Mu.Unlock()
		dynamic_5_733 := refRd_val_734
		__inlEff_str_0_735 := __inlEff_str_0_723
		_ = __inlEff_str_0_735
		__inlEff_num_1_736 := dynamic_5_733.FloatVal()
		_ = __inlEff_num_1_736
		var __t740 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_736)) == (__inlEff_str_0_735) {
				__t740 = Get_Data_Unit_unit()
				goto end_branch_740
			}
		}
		{
			__ffi_effect_arg_738 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_735), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_736))), ".")
			__ffi_effect_arg_739 := false
			__t740 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_738, __ffi_effect_arg_739)
		}
	end_branch_740:
		_unused156_39_722 := __t740
		_ = _unused156_39_722
		__inlEff_str_0_742 := "-Infinity"
		__inlEff_num_1_743 := math.Inf(-1)
		__inlEff_str_0_745 := __inlEff_str_0_742
		_ = __inlEff_str_0_745
		__inlEff_num_1_746 := __inlEff_num_1_743
		_ = __inlEff_num_1_746
		var __t750 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_746)) == (__inlEff_str_0_745) {
				__t750 = Get_Data_Unit_unit()
				goto end_branch_750
			}
		}
		{
			__ffi_effect_arg_748 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_745), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_746))), ".")
			__ffi_effect_arg_749 := false
			__t750 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_748, __ffi_effect_arg_749)
		}
	end_branch_750:
		_unused3_3_744 := __t750
		_ = _unused3_3_744
		ref_4_751 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_743))
		refRd_st_753 := gopurs_runtime.AsEffectRef(ref_4_751)
		refRd_st_753.Mu.Lock()
		refRd_val_753 := refRd_st_753.Val
		refRd_st_753.Mu.Unlock()
		dynamic_5_752 := refRd_val_753
		__inlEff_str_0_754 := __inlEff_str_0_742
		_ = __inlEff_str_0_754
		__inlEff_num_1_755 := dynamic_5_752.FloatVal()
		_ = __inlEff_num_1_755
		var __t759 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_755)) == (__inlEff_str_0_754) {
				__t759 = Get_Data_Unit_unit()
				goto end_branch_759
			}
		}
		{
			__ffi_effect_arg_757 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_754), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_755))), ".")
			__ffi_effect_arg_758 := false
			__t759 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_757, __ffi_effect_arg_758)
		}
	end_branch_759:
		_unused161_40_741 := __t759
		_ = _unused161_40_741
		__inlEff_str_0_761 := "NaN"
		__inlEff_num_1_762 := math.NaN()
		__inlEff_str_0_764 := __inlEff_str_0_761
		_ = __inlEff_str_0_764
		__inlEff_num_1_765 := __inlEff_num_1_762
		_ = __inlEff_num_1_765
		var __t769 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_765)) == (__inlEff_str_0_764) {
				__t769 = Get_Data_Unit_unit()
				goto end_branch_769
			}
		}
		{
			__ffi_effect_arg_767 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_764), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_765))), ".")
			__ffi_effect_arg_768 := false
			__t769 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_767, __ffi_effect_arg_768)
		}
	end_branch_769:
		_unused3_3_763 := __t769
		_ = _unused3_3_763
		ref_4_770 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(__inlEff_num_1_762))
		refRd_st_772 := gopurs_runtime.AsEffectRef(ref_4_770)
		refRd_st_772.Mu.Lock()
		refRd_val_772 := refRd_st_772.Val
		refRd_st_772.Mu.Unlock()
		dynamic_5_771 := refRd_val_772
		__inlEff_str_0_773 := __inlEff_str_0_761
		_ = __inlEff_str_0_773
		__inlEff_num_1_774 := dynamic_5_771.FloatVal()
		_ = __inlEff_num_1_774
		var __t778 gopurs_runtime.Value
		{
			if (Data_Show_ShowNumberImpl(__inlEff_num_1_774)) == (__inlEff_str_0_773) {
				__t778 = Get_Data_Unit_unit()
				goto end_branch_778
			}
		}
		{
			__ffi_effect_arg_776 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_773), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_774))), ".")
			__ffi_effect_arg_777 := false
			__t778 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_776, __ffi_effect_arg_777)
		}
	end_branch_778:
		_unused166_41_760 := __t778
		_ = _unused166_41_760
		__ffi_effect_arg_780 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_780)
	})
}

func Exec_Main_check(str_0 string, num_1 float64) gopurs_runtime.Value {
	{
		if (Data_Show_ShowNumberImpl(num_1)) == (str_0) {
			return Get_Data_Unit_unit()
		}
	}
	{
		__ffi_effect_arg_1 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(str_0), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(num_1))), ".")
		__ffi_effect_arg_2 := false
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_2)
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
		return gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(str_0), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(num_1))), ".")), gopurs_runtime.Bool(false))
	}
}

func Exec_Main_test(str_0 string, num_1 float64) gopurs_runtime.Value {
	__inlEff_str_0_1 := str_0
	_ = __inlEff_str_0_1
	__inlEff_num_1_2 := num_1
	_ = __inlEff_num_1_2
	var __t6 gopurs_runtime.Value
	{
		if (Data_Show_ShowNumberImpl(__inlEff_num_1_2)) == (__inlEff_str_0_1) {
			__t6 = Get_Data_Unit_unit()
			goto end_branch_6
		}
	}
	{
		__ffi_effect_arg_4 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_1), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_2))), ".")
		__ffi_effect_arg_5 := false
		__t6 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_5)
	}
end_branch_6:
	_unused3_3_0 := __t6
	_ = _unused3_3_0
	ref_4_7 := gopurs_runtime.NewEffectRef(gopurs_runtime.Float(num_1))
	refRd_st_9 := gopurs_runtime.AsEffectRef(ref_4_7)
	refRd_st_9.Mu.Lock()
	refRd_val_9 := refRd_st_9.Val
	refRd_st_9.Mu.Unlock()
	dynamic_5_8 := refRd_val_9
	__inlEff_str_0_10 := str_0
	_ = __inlEff_str_0_10
	__inlEff_num_1_11 := dynamic_5_8.FloatVal()
	_ = __inlEff_num_1_11
	{
		if (Data_Show_ShowNumberImpl(__inlEff_num_1_11)) == (__inlEff_str_0_10) {
			return Get_Data_Unit_unit()
		}
	}
	{
		__ffi_effect_arg_13 := gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Expected ", Data_Show_ShowStringImpl(__inlEff_str_0_10), ", got ", Data_Show_ShowStringImpl(Data_Show_ShowNumberImpl(__inlEff_num_1_11))), ".")
		__ffi_effect_arg_14 := false
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_14)
	}
}

func Call_Main_test(str_0 string, num_1 float64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_test(str_0, num_1)
	})
}
