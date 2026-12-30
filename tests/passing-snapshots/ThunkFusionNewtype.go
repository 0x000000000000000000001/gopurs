package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_wrapIncrements__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_wrapIncrements__gopurs_strict_thunk_0(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_wrapIncrements() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapIncrements(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_wrapAdds__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_wrapAdds__gopurs_strict_thunk_0(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box.IntVal))
	})
}

func Get_Main_wrapAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapAdds(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box)
	})
}

func Get_Main_checkAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal)
	})
}

func Get_Main_wrapOrder__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_wrapOrder__gopurs_strict_thunk_0(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_wrapOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapOrder(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_wrapEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapEffects(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		depthRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(1000)))
		seedRef_2_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(7)))
		stepRef_3_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-3)))
		refRd_st_4 := gopurs_runtime.AsEffectRef(depthRef_1_0)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		depth_4_3 := refRd_val_4
		_ = depth_4_3
		refRd_st_6 := gopurs_runtime.AsEffectRef(seedRef_2_1)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		seed_5_5 := refRd_val_6
		refRd_st_8 := gopurs_runtime.AsEffectRef(stepRef_3_2)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		step_6_7 := refRd_val_8
		_ = step_6_7
		__local_var_7_9 := Call_Main_wrapIncrements__gopurs_strict_thunk_0(int64(0), seed_5_5.IntVal)
		message_8_10 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_7_9))
		result_9_11 := (__local_var_7_9) == (seed_5_5.IntVal)
		_ = result_9_11
		__local_var_10_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_10))
		_ = __local_var_10_12
		var __t15 gopurs_runtime.Value
		if (result_9_11) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_10_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_unused21_11_14 := __t15
		_ = _unused21_11_14
		__ffi_effect_arg_17 := message_8_10
		__ffi_effect_arg_18 := result_9_11
		_unused28_11_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _unused28_11_13
		__local_var_12_19 := gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(1))
		__local_var_13_20 := Call_Main_wrapIncrements__gopurs_strict_thunk_0(int64(1), seed_5_5.IntVal)
		message_14_21 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_12_19), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_13_20))
		result_15_22 := (__local_var_13_20) == (__local_var_12_19)
		_ = result_15_22
		__local_var_16_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_21))
		_ = __local_var_16_23
		var __t26 gopurs_runtime.Value
		if (result_15_22) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_16_23, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_unused21_17_25 := __t26
		_ = _unused21_17_25
		__ffi_effect_arg_28 := message_14_21
		__ffi_effect_arg_29 := result_15_22
		_unused34_17_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _unused34_17_24
		__local_var_18_30 := gopurs_runtime.IntAdd(seed_5_5.IntVal, depth_4_3.IntVal)
		__local_var_19_31 := Call_Main_wrapIncrements__gopurs_strict_thunk_0(depth_4_3.IntVal, seed_5_5.IntVal)
		message_20_32 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_18_30), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_19_31))
		result_21_33 := (__local_var_19_31) == (__local_var_18_30)
		_ = result_21_33
		__local_var_22_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_32))
		_ = __local_var_22_34
		var __t37 gopurs_runtime.Value
		if (result_21_33) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_22_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_unused21_23_36 := __t37
		_ = _unused21_23_36
		__ffi_effect_arg_39 := message_20_32
		__ffi_effect_arg_40 := result_21_33
		_unused40_23_35 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_39, __ffi_effect_arg_40)
		_ = _unused40_23_35
		__inlEff_depth_0_42 := int64(0)
		__inlEff_seed_1_43 := seed_5_5.IntVal
		__inlEff_step_2_44 := step_6_7.IntVal
		__local_var_3_45 := gopurs_runtime.IntAdd(__inlEff_seed_1_43, gopurs_runtime.IntMul(__inlEff_depth_0_42, __inlEff_step_2_44))
		__local_var_4_46 := Call_Main_wrapAdds__gopurs_strict_thunk_0(__inlEff_depth_0_42, __inlEff_step_2_44, __inlEff_seed_1_43)
		message_5_47 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_45), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_46))
		result_6_48 := (__local_var_4_46) == (__local_var_3_45)
		_ = result_6_48
		__local_var_7_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_47))
		_ = __local_var_7_49
		var __t51 gopurs_runtime.Value
		if (result_6_48) != (true) {
			__t51 = gopurs_runtime.Apply(__local_var_7_49, gopurs_runtime.Value{})
		} else {
			__t51 = Get_Data_Unit_unit()
		}
		_unused21_9_50 := __t51
		_ = _unused21_9_50
		__ffi_effect_arg_53 := message_5_47
		__ffi_effect_arg_54 := result_6_48
		_unused44_24_41 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_53, __ffi_effect_arg_54)
		_ = _unused44_24_41
		__inlEff_depth_0_56 := int64(1)
		__inlEff_seed_1_57 := seed_5_5.IntVal
		__inlEff_step_2_58 := step_6_7.IntVal
		__local_var_3_59 := gopurs_runtime.IntAdd(__inlEff_seed_1_57, gopurs_runtime.IntMul(__inlEff_depth_0_56, __inlEff_step_2_58))
		__local_var_4_60 := Call_Main_wrapAdds__gopurs_strict_thunk_0(__inlEff_depth_0_56, __inlEff_step_2_58, __inlEff_seed_1_57)
		message_5_61 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_59), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_60))
		result_6_62 := (__local_var_4_60) == (__local_var_3_59)
		_ = result_6_62
		__local_var_7_63 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_61))
		_ = __local_var_7_63
		var __t65 gopurs_runtime.Value
		if (result_6_62) != (true) {
			__t65 = gopurs_runtime.Apply(__local_var_7_63, gopurs_runtime.Value{})
		} else {
			__t65 = Get_Data_Unit_unit()
		}
		_unused21_9_64 := __t65
		_ = _unused21_9_64
		__ffi_effect_arg_67 := message_5_61
		__ffi_effect_arg_68 := result_6_62
		_unused48_25_55 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_67, __ffi_effect_arg_68)
		_ = _unused48_25_55
		__inlEff_depth_0_70 := int64(7)
		__inlEff_seed_1_71 := seed_5_5.IntVal
		__inlEff_step_2_72 := step_6_7.IntVal
		__local_var_3_73 := gopurs_runtime.IntAdd(__inlEff_seed_1_71, gopurs_runtime.IntMul(__inlEff_depth_0_70, __inlEff_step_2_72))
		__local_var_4_74 := Call_Main_wrapAdds__gopurs_strict_thunk_0(__inlEff_depth_0_70, __inlEff_step_2_72, __inlEff_seed_1_71)
		message_5_75 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_73), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_74))
		result_6_76 := (__local_var_4_74) == (__local_var_3_73)
		_ = result_6_76
		__local_var_7_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_75))
		_ = __local_var_7_77
		var __t79 gopurs_runtime.Value
		if (result_6_76) != (true) {
			__t79 = gopurs_runtime.Apply(__local_var_7_77, gopurs_runtime.Value{})
		} else {
			__t79 = Get_Data_Unit_unit()
		}
		_unused21_9_78 := __t79
		_ = _unused21_9_78
		__ffi_effect_arg_81 := message_5_75
		__ffi_effect_arg_82 := result_6_76
		_unused52_26_69 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_81, __ffi_effect_arg_82)
		_ = _unused52_26_69
		__inlEff_depth_0_84 := depth_4_3.IntVal
		__inlEff_seed_1_85 := seed_5_5.IntVal
		__inlEff_step_2_86 := step_6_7.IntVal
		__local_var_3_87 := gopurs_runtime.IntAdd(__inlEff_seed_1_85, gopurs_runtime.IntMul(__inlEff_depth_0_84, __inlEff_step_2_86))
		__local_var_4_88 := Call_Main_wrapAdds__gopurs_strict_thunk_0(__inlEff_depth_0_84, __inlEff_step_2_86, __inlEff_seed_1_85)
		message_5_89 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_87), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_88))
		result_6_90 := (__local_var_4_88) == (__local_var_3_87)
		_ = result_6_90
		__local_var_7_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_89))
		_ = __local_var_7_91
		var __t93 gopurs_runtime.Value
		if (result_6_90) != (true) {
			__t93 = gopurs_runtime.Apply(__local_var_7_91, gopurs_runtime.Value{})
		} else {
			__t93 = Get_Data_Unit_unit()
		}
		_unused21_9_92 := __t93
		_ = _unused21_9_92
		__ffi_effect_arg_95 := message_5_89
		__ffi_effect_arg_96 := result_6_90
		_unused56_27_83 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_95, __ffi_effect_arg_96)
		_ = _unused56_27_83
		__inlEff_depth_0_98 := int64(7)
		__inlEff_seed_1_99 := step_6_7.IntVal
		__inlEff_step_2_100 := seed_5_5.IntVal
		__local_var_3_101 := gopurs_runtime.IntAdd(__inlEff_seed_1_99, gopurs_runtime.IntMul(__inlEff_depth_0_98, __inlEff_step_2_100))
		__local_var_4_102 := Call_Main_wrapAdds__gopurs_strict_thunk_0(__inlEff_depth_0_98, __inlEff_step_2_100, __inlEff_seed_1_99)
		message_5_103 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_101), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_102))
		result_6_104 := (__local_var_4_102) == (__local_var_3_101)
		_ = result_6_104
		__local_var_7_105 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_103))
		_ = __local_var_7_105
		var __t107 gopurs_runtime.Value
		if (result_6_104) != (true) {
			__t107 = gopurs_runtime.Apply(__local_var_7_105, gopurs_runtime.Value{})
		} else {
			__t107 = Get_Data_Unit_unit()
		}
		_unused21_9_106 := __t107
		_ = _unused21_9_106
		__ffi_effect_arg_109 := message_5_103
		__ffi_effect_arg_110 := result_6_104
		_unused60_28_97 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_109, __ffi_effect_arg_110)
		_ = _unused60_28_97
		__local_var_29_111 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(0), seed_5_5.IntVal)
		message_30_112 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_29_111))
		result_31_113 := (__local_var_29_111) == (seed_5_5.IntVal)
		_ = result_31_113
		__local_var_32_114 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_112))
		_ = __local_var_32_114
		var __t117 gopurs_runtime.Value
		if (result_31_113) != (true) {
			__t117 = gopurs_runtime.Apply(__local_var_32_114, gopurs_runtime.Value{})
		} else {
			__t117 = Get_Data_Unit_unit()
		}
		_unused21_33_116 := __t117
		_ = _unused21_33_116
		__ffi_effect_arg_119 := message_30_112
		__ffi_effect_arg_120 := result_31_113
		_unused65_33_115 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_119, __ffi_effect_arg_120)
		_ = _unused65_33_115
		__local_var_34_121 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(1), seed_5_5.IntVal)
		message_35_122 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_34_121))
		result_36_123 := (__local_var_34_121) == (int64(15))
		_ = result_36_123
		__local_var_37_124 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_122))
		_ = __local_var_37_124
		var __t127 gopurs_runtime.Value
		if (result_36_123) != (true) {
			__t127 = gopurs_runtime.Apply(__local_var_37_124, gopurs_runtime.Value{})
		} else {
			__t127 = Get_Data_Unit_unit()
		}
		_unused21_38_126 := __t127
		_ = _unused21_38_126
		__ffi_effect_arg_129 := message_35_122
		__ffi_effect_arg_130 := result_36_123
		_unused70_38_125 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_129, __ffi_effect_arg_130)
		_ = _unused70_38_125
		__local_var_39_131 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(3), seed_5_5.IntVal)
		message_40_132 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(73)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_39_131))
		result_41_133 := (__local_var_39_131) == (int64(73))
		_ = result_41_133
		__local_var_42_134 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_40_132))
		_ = __local_var_42_134
		var __t137 gopurs_runtime.Value
		if (result_41_133) != (true) {
			__t137 = gopurs_runtime.Apply(__local_var_42_134, gopurs_runtime.Value{})
		} else {
			__t137 = Get_Data_Unit_unit()
		}
		_unused21_43_136 := __t137
		_ = _unused21_43_136
		__ffi_effect_arg_139 := message_40_132
		__ffi_effect_arg_140 := result_41_133
		_unused75_43_135 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_139, __ffi_effect_arg_140)
		_ = _unused75_43_135
		escapedRef_44_141 := gopurs_runtime.NewEffectRef(Call_Main_wrapIncrements(depth_4_3.IntVal, gopurs_runtime.Func(func(_unused1_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})))
		refRd_st_143 := gopurs_runtime.AsEffectRef(escapedRef_44_141)
		refRd_st_143.Mu.Lock()
		refRd_val_143 := refRd_st_143.Val
		refRd_st_143.Mu.Unlock()
		escaped_45_142 := refRd_val_143
		__local_var_46_144 := int64(int32((int64(2)) * (gopurs_runtime.IntAdd(seed_5_5.IntVal, depth_4_3.IntVal))))
		__local_var_47_145 := gopurs_runtime.IntAdd(gopurs_runtime.Apply(escaped_45_142, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(escaped_45_142, Get_Data_Unit_unit()).IntVal)
		message_48_146 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_46_144), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_47_145))
		result_49_147 := (__local_var_47_145) == (__local_var_46_144)
		_ = result_49_147
		__local_var_50_148 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_146))
		_ = __local_var_50_148
		var __t151 gopurs_runtime.Value
		if (result_49_147) != (true) {
			__t151 = gopurs_runtime.Apply(__local_var_50_148, gopurs_runtime.Value{})
		} else {
			__t151 = Get_Data_Unit_unit()
		}
		_unused21_51_150 := __t151
		_ = _unused21_51_150
		__ffi_effect_arg_153 := message_48_146
		__ffi_effect_arg_154 := result_49_147
		_unused93_51_149 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_153, __ffi_effect_arg_154)
		_ = _unused93_51_149
		calls_52_155 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending_53_156 := Call_Main_wrapEffects(int64(3), gopurs_runtime.Func(func(_unused100_53 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_158 := calls_52_155
				refMod_st_158 := gopurs_runtime.AsEffectRef(refMod_ref_158)
				refMod_st_158.Mu.Lock()
				refMod_cur_158 := refMod_st_158.Val
				refMod_st_158.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(refMod_cur_158.IntVal, int64(1)))
				refMod_val_158 := gopurs_runtime.Value{}
				_ = refMod_val_158
				refMod_st_158.Mu.Unlock()
				return seed_5_5
			})
		}))
		_ = pending_53_156
		refRd_st_160 := gopurs_runtime.AsEffectRef(calls_52_155)
		refRd_st_160.Mu.Lock()
		refRd_val_160 := refRd_st_160.Val
		refRd_st_160.Mu.Unlock()
		before_54_159 := refRd_val_160
		message_55_161 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(before_54_159.IntVal))
		result_56_162 := (before_54_159.IntVal) == (int64(0))
		_ = result_56_162
		__local_var_57_163 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_55_161))
		_ = __local_var_57_163
		var __t166 gopurs_runtime.Value
		if (result_56_162) != (true) {
			__t166 = gopurs_runtime.Apply(__local_var_57_163, gopurs_runtime.Value{})
		} else {
			__t166 = Get_Data_Unit_unit()
		}
		_unused21_58_165 := __t166
		_ = _unused21_58_165
		__ffi_effect_arg_168 := message_55_161
		__ffi_effect_arg_169 := result_56_162
		_unused117_58_164 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_168, __ffi_effect_arg_169)
		_ = _unused117_58_164
		first_59_170 := gopurs_runtime.Apply2(pending_53_156, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		second_60_171 := gopurs_runtime.Apply2(pending_53_156, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		_ = second_60_171
		refRd_st_173 := gopurs_runtime.AsEffectRef(calls_52_155)
		refRd_st_173.Mu.Lock()
		refRd_val_173 := refRd_st_173.Val
		refRd_st_173.Mu.Unlock()
		after_61_172 := refRd_val_173
		_ = after_61_172
		message_62_174 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_59_170.IntVal))
		result_63_175 := (first_59_170.IntVal) == (int64(10))
		_ = result_63_175
		__local_var_64_176 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_62_174))
		_ = __local_var_64_176
		var __t179 gopurs_runtime.Value
		if (result_63_175) != (true) {
			__t179 = gopurs_runtime.Apply(__local_var_64_176, gopurs_runtime.Value{})
		} else {
			__t179 = Get_Data_Unit_unit()
		}
		_unused21_65_178 := __t179
		_ = _unused21_65_178
		__ffi_effect_arg_181 := message_62_174
		__ffi_effect_arg_182 := result_63_175
		_unused134_65_177 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_181, __ffi_effect_arg_182)
		_ = _unused134_65_177
		message_66_183 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(second_60_171.IntVal))
		result_67_184 := (second_60_171.IntVal) == (int64(10))
		_ = result_67_184
		__local_var_68_185 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_183))
		_ = __local_var_68_185
		var __t188 gopurs_runtime.Value
		if (result_67_184) != (true) {
			__t188 = gopurs_runtime.Apply(__local_var_68_185, gopurs_runtime.Value{})
		} else {
			__t188 = Get_Data_Unit_unit()
		}
		_unused21_69_187 := __t188
		_ = _unused21_69_187
		__ffi_effect_arg_190 := message_66_183
		__ffi_effect_arg_191 := result_67_184
		_unused139_69_186 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_190, __ffi_effect_arg_191)
		_ = _unused139_69_186
		message_70_192 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(after_61_172.IntVal))
		result_71_193 := (after_61_172.IntVal) == (int64(2))
		_ = result_71_193
		__local_var_72_194 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_192))
		_ = __local_var_72_194
		var __t197 gopurs_runtime.Value
		if (result_71_193) != (true) {
			__t197 = gopurs_runtime.Apply(__local_var_72_194, gopurs_runtime.Value{})
		} else {
			__t197 = Get_Data_Unit_unit()
		}
		_unused21_73_196 := __t197
		_ = _unused21_73_196
		__ffi_effect_arg_199 := message_70_192
		__ffi_effect_arg_200 := result_71_193
		_unused144_73_195 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_199, __ffi_effect_arg_200)
		_ = _unused144_73_195
		__ffi_effect_arg_202 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_202)
	})
}

//go:noinline
func Call_Main___gopurs_cold_affine_wrapIncrements__gopurs_strict_thunk_0(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
	if (((_dollar_clause0_0_loop) > (int64(0))) && ((_dollar_clause0_0_loop) <= (int64(2147483647)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop)))) {
		if (int64(1)) > (_dollar_clause0_0_loop) {
			return _dollar_clause1_1_loop
		}
		scev_cnt := (uint64((_dollar_clause0_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(_dollar_clause1_1_loop)) + (scev_cnt)))
	}
	if ((_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop)))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
		_dollar_clause1_1_loop := int32(_dollar_clause1_1_loop)
	wrapIncrements__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue wrapIncrements__gopurs_strict_thunk_0__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			_dollar_clause1_1 := _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			{
				if (_dollar_clause0_0) == (int32(0)) {
					return int64(_dollar_clause1_1)
				}
			}
			{
				_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
				_dollar_clause1_1_loop = (_dollar_clause1_1) + (int32(1))
				continue wrapIncrements__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	wrapIncrements__gopurs_strict_thunk_0:
		for {
			if false {
				continue wrapIncrements__gopurs_strict_thunk_0
			}
			var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			{
				if (_dollar_clause0_0) == (int64(0)) {
					return _dollar_clause1_1
				}
			}
			{
				_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, int64(1))
				continue wrapIncrements__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_wrapIncrements__gopurs_strict_thunk_0(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
	if (uint64((_dollar_clause0_0_loop) - (1))) < (2147483647) {
		return int64(int32((uint64(_dollar_clause1_1_loop)) + (uint64(_dollar_clause0_0_loop))))
	}
	return Call_Main___gopurs_cold_affine_wrapIncrements__gopurs_strict_thunk_0(_dollar_clause0_0_loop, _dollar_clause1_1_loop)
}

func Call_Main_wrapIncrements(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapIncrements:
	for {
		if false {
			continue wrapIncrements
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 gopurs_runtime.Value = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal, int64(1)))
			})
			continue wrapIncrements
		}
	}
}

//go:noinline
func Call_Main___gopurs_cold_affine_wrapAdds__gopurs_strict_thunk_0(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop int64) int64 {
	if ((((_dollar_clause0_0_loop) > (int64(0))) && ((_dollar_clause0_0_loop) <= (int64(2147483647)))) && ((_dollar_clause2_2_loop) == (int64(int32(_dollar_clause2_2_loop))))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop)))) {
		if (int64(1)) > (_dollar_clause0_0_loop) {
			return _dollar_clause2_2_loop
		}
		scev_cnt := (uint64((_dollar_clause0_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(_dollar_clause2_2_loop)) + ((scev_cnt) * (uint64(_dollar_clause1_1_loop)))))
	}
	if (((_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop))))) && ((_dollar_clause2_2_loop) == (int64(int32(_dollar_clause2_2_loop)))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
		_dollar_clause1_1_loop := int32(_dollar_clause1_1_loop)
		_dollar_clause2_2_loop := int32(_dollar_clause2_2_loop)
	wrapAdds__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue wrapAdds__gopurs_strict_thunk_0__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			_dollar_clause1_1 := _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			_dollar_clause2_2 := _dollar_clause2_2_loop
			_ = _dollar_clause2_2
			{
				if (_dollar_clause0_0) == (int32(0)) {
					return int64(_dollar_clause2_2)
				}
			}
			{
				_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
				_dollar_clause1_1_loop = _dollar_clause1_1
				_dollar_clause2_2_loop = (_dollar_clause2_2) + (_dollar_clause1_1)
				continue wrapAdds__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	wrapAdds__gopurs_strict_thunk_0:
		for {
			if false {
				continue wrapAdds__gopurs_strict_thunk_0
			}
			var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			var _dollar_clause2_2 int64 = _dollar_clause2_2_loop
			_ = _dollar_clause2_2
			{
				if (_dollar_clause0_0) == (int64(0)) {
					return _dollar_clause2_2
				}
			}
			{
				_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
				_dollar_clause1_1_loop = _dollar_clause1_1
				_dollar_clause2_2_loop = gopurs_runtime.IntAdd(_dollar_clause2_2, _dollar_clause1_1)
				continue wrapAdds__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_wrapAdds__gopurs_strict_thunk_0(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop int64) int64 {
	if ((uint64((_dollar_clause0_0_loop) - (1))) < (2147483647)) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop)))) {
		return int64(int32((uint64(_dollar_clause2_2_loop)) + ((uint64(_dollar_clause0_0_loop)) * (uint64(_dollar_clause1_1_loop)))))
	}
	return Call_Main___gopurs_cold_affine_wrapAdds__gopurs_strict_thunk_0(_dollar_clause0_0_loop, _dollar_clause1_1_loop, _dollar_clause2_2_loop)
}

func Call_Main_wrapAdds(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapAdds:
	for {
		if false {
			continue wrapAdds
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		var _dollar_clause2_2 gopurs_runtime.Value = _dollar_clause2_2_loop
		_ = _dollar_clause2_2
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause2_2
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = _dollar_clause1_1
			_dollar_clause2_2_loop = gopurs_runtime.Func(func(_unused3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause2_2, Get_Data_Unit_unit()).IntVal, _dollar_clause1_1))
			})
			continue wrapAdds
		}
	}
}

func Exec_Main_checkAdds(depth_0 int64, seed_1 int64, step_2 int64) gopurs_runtime.Value {
	__local_var_3_0 := gopurs_runtime.IntAdd(seed_1, gopurs_runtime.IntMul(depth_0, step_2))
	__local_var_4_1 := Call_Main_wrapAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
	message_5_2 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_0), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_1))
	result_6_3 := (__local_var_4_1) == (__local_var_3_0)
	_ = result_6_3
	__local_var_7_4 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_2))
	_ = __local_var_7_4
	var __t6 gopurs_runtime.Value
	if (result_6_3) != (true) {
		__t6 = gopurs_runtime.Apply(__local_var_7_4, gopurs_runtime.Value{})
	} else {
		__t6 = Get_Data_Unit_unit()
	}
	_unused21_9_5 := __t6
	_ = _unused21_9_5
	__ffi_effect_arg_8 := message_5_2
	__ffi_effect_arg_9 := result_6_3
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_9)
}

func Call_Main_checkAdds(depth_0 int64, seed_1 int64, step_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkAdds(depth_0, seed_1, step_2)
	})
}

func Call_Main_wrapOrder__gopurs_strict_thunk_0(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
	if ((_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop)))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
		_dollar_clause1_1_loop := int32(_dollar_clause1_1_loop)
	wrapOrder__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue wrapOrder__gopurs_strict_thunk_0__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			_dollar_clause1_1 := _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			{
				if (_dollar_clause0_0) == (int32(0)) {
					return int64(_dollar_clause1_1)
				}
			}
			{
				_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
				_dollar_clause1_1_loop = ((int32(2)) * (_dollar_clause1_1)) + (_dollar_clause0_0)
				continue wrapOrder__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	wrapOrder__gopurs_strict_thunk_0:
		for {
			if false {
				continue wrapOrder__gopurs_strict_thunk_0
			}
			var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			{
				if (_dollar_clause0_0) == (int64(0)) {
					return _dollar_clause1_1
				}
			}
			{
				_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntAdd(gopurs_runtime.IntMulGuardedRight(int64(2), _dollar_clause1_1, (int64(1))<<(52)), _dollar_clause0_0)
				continue wrapOrder__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_wrapOrder(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapOrder:
	for {
		if false {
			continue wrapOrder
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 gopurs_runtime.Value = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntMulGuardedRight(int64(2), gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal, (int64(1))<<(52)), _dollar_clause0_0))
			})
			continue wrapOrder
		}
	}
}

func Call_Main_wrapEffects(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapEffects:
	for {
		if false {
			continue wrapEffects
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 gopurs_runtime.Value = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					value_4_1 := gopurs_runtime.Apply2(_dollar_clause1_1, Get_Data_Unit_unit(), gopurs_runtime.Value{})
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4_1.IntVal, int64(1)))
				})
			})
			continue wrapEffects
		}
	}
}
