package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_suspendAdds__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendAdds__gopurs_strict_thunk_0(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box.IntVal))
	})
}

func Get_Main_suspendAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendAdds(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box)
	})
}

func Get_Main_checkAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal)
	})
}

func Get_Main_suspendOrder__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendOrder__gopurs_strict_thunk_0(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_suspendOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendOrder(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_suspendVary__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendVary__gopurs_strict_thunk_0(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box.IntVal))
	})
}

func Get_Main_suspendVary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendVary(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box)
	})
}

func Get_Main_suspendClash_prime___gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendClash_prime___gopurs_strict_thunk_0(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_suspendClash_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendClash_prime_(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_suspendConditional() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendConditional(_dollar_clause0_0_box.IntVal, (_dollar_clause1_1_box.IntVal) != (0), _dollar_clause2_2_box)
	})
}

func Get_Main_suspendOverwrite() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendOverwrite(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_runOverwrite() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(depth_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOverwrite(depth_0_box.IntVal))
	})
}

func Get_Main_suspendConditionalInt() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendConditionalInt(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_suspendTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendTwice(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_runRecursiveBinding() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runRecursiveBinding(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runRecursiveBody() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runRecursiveBody(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_scheduleEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_scheduleEffects(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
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
		__inlEff_depth_0_10 := int64(0)
		__inlEff_seed_1_11 := seed_5_5.IntVal
		__inlEff_step_2_12 := step_6_7.IntVal
		__local_var_3_13 := gopurs_runtime.IntAdd(__inlEff_seed_1_11, gopurs_runtime.IntMul(__inlEff_depth_0_10, __inlEff_step_2_12))
		__local_var_4_14 := Call_Main_suspendAdds__gopurs_strict_thunk_0(__inlEff_depth_0_10, __inlEff_step_2_12, __inlEff_seed_1_11)
		message_5_15 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_13), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_14))
		result_6_16 := (__local_var_4_14) == (__local_var_3_13)
		_ = result_6_16
		__local_var_7_17 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_15))
		_ = __local_var_7_17
		var __t19 gopurs_runtime.Value
		if (result_6_16) != (true) {
			__t19 = gopurs_runtime.Apply(__local_var_7_17, gopurs_runtime.Value{})
		} else {
			__t19 = Get_Data_Unit_unit()
		}
		_unused21_9_18 := __t19
		_ = _unused21_9_18
		__ffi_effect_arg_21 := message_5_15
		__ffi_effect_arg_22 := result_6_16
		_unused27_7_9 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_21, __ffi_effect_arg_22)
		_ = _unused27_7_9
		__inlEff_depth_0_24 := int64(1)
		__inlEff_seed_1_25 := seed_5_5.IntVal
		__inlEff_step_2_26 := step_6_7.IntVal
		__local_var_3_27 := gopurs_runtime.IntAdd(__inlEff_seed_1_25, gopurs_runtime.IntMul(__inlEff_depth_0_24, __inlEff_step_2_26))
		__local_var_4_28 := Call_Main_suspendAdds__gopurs_strict_thunk_0(__inlEff_depth_0_24, __inlEff_step_2_26, __inlEff_seed_1_25)
		message_5_29 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_27), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_28))
		result_6_30 := (__local_var_4_28) == (__local_var_3_27)
		_ = result_6_30
		__local_var_7_31 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_29))
		_ = __local_var_7_31
		var __t33 gopurs_runtime.Value
		if (result_6_30) != (true) {
			__t33 = gopurs_runtime.Apply(__local_var_7_31, gopurs_runtime.Value{})
		} else {
			__t33 = Get_Data_Unit_unit()
		}
		_unused21_9_32 := __t33
		_ = _unused21_9_32
		__ffi_effect_arg_35 := message_5_29
		__ffi_effect_arg_36 := result_6_30
		_unused31_8_23 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_35, __ffi_effect_arg_36)
		_ = _unused31_8_23
		__inlEff_depth_0_38 := int64(2)
		__inlEff_seed_1_39 := seed_5_5.IntVal
		__inlEff_step_2_40 := step_6_7.IntVal
		__local_var_3_41 := gopurs_runtime.IntAdd(__inlEff_seed_1_39, gopurs_runtime.IntMul(__inlEff_depth_0_38, __inlEff_step_2_40))
		__local_var_4_42 := Call_Main_suspendAdds__gopurs_strict_thunk_0(__inlEff_depth_0_38, __inlEff_step_2_40, __inlEff_seed_1_39)
		message_5_43 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_41), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_42))
		result_6_44 := (__local_var_4_42) == (__local_var_3_41)
		_ = result_6_44
		__local_var_7_45 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_43))
		_ = __local_var_7_45
		var __t47 gopurs_runtime.Value
		if (result_6_44) != (true) {
			__t47 = gopurs_runtime.Apply(__local_var_7_45, gopurs_runtime.Value{})
		} else {
			__t47 = Get_Data_Unit_unit()
		}
		_unused21_9_46 := __t47
		_ = _unused21_9_46
		__ffi_effect_arg_49 := message_5_43
		__ffi_effect_arg_50 := result_6_44
		_unused35_9_37 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_49, __ffi_effect_arg_50)
		_ = _unused35_9_37
		__inlEff_depth_0_52 := int64(7)
		__inlEff_seed_1_53 := seed_5_5.IntVal
		__inlEff_step_2_54 := step_6_7.IntVal
		__local_var_3_55 := gopurs_runtime.IntAdd(__inlEff_seed_1_53, gopurs_runtime.IntMul(__inlEff_depth_0_52, __inlEff_step_2_54))
		__local_var_4_56 := Call_Main_suspendAdds__gopurs_strict_thunk_0(__inlEff_depth_0_52, __inlEff_step_2_54, __inlEff_seed_1_53)
		message_5_57 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_55), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_56))
		result_6_58 := (__local_var_4_56) == (__local_var_3_55)
		_ = result_6_58
		__local_var_7_59 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_57))
		_ = __local_var_7_59
		var __t61 gopurs_runtime.Value
		if (result_6_58) != (true) {
			__t61 = gopurs_runtime.Apply(__local_var_7_59, gopurs_runtime.Value{})
		} else {
			__t61 = Get_Data_Unit_unit()
		}
		_unused21_9_60 := __t61
		_ = _unused21_9_60
		__ffi_effect_arg_63 := message_5_57
		__ffi_effect_arg_64 := result_6_58
		_unused39_10_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_63, __ffi_effect_arg_64)
		_ = _unused39_10_51
		__inlEff_depth_0_66 := depth_4_3.IntVal
		__inlEff_seed_1_67 := seed_5_5.IntVal
		__inlEff_step_2_68 := step_6_7.IntVal
		__local_var_3_69 := gopurs_runtime.IntAdd(__inlEff_seed_1_67, gopurs_runtime.IntMul(__inlEff_depth_0_66, __inlEff_step_2_68))
		__local_var_4_70 := Call_Main_suspendAdds__gopurs_strict_thunk_0(__inlEff_depth_0_66, __inlEff_step_2_68, __inlEff_seed_1_67)
		message_5_71 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_69), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_70))
		result_6_72 := (__local_var_4_70) == (__local_var_3_69)
		_ = result_6_72
		__local_var_7_73 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_71))
		_ = __local_var_7_73
		var __t75 gopurs_runtime.Value
		if (result_6_72) != (true) {
			__t75 = gopurs_runtime.Apply(__local_var_7_73, gopurs_runtime.Value{})
		} else {
			__t75 = Get_Data_Unit_unit()
		}
		_unused21_9_74 := __t75
		_ = _unused21_9_74
		__ffi_effect_arg_77 := message_5_71
		__ffi_effect_arg_78 := result_6_72
		_unused43_11_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_77, __ffi_effect_arg_78)
		_ = _unused43_11_65
		__inlEff_depth_0_80 := int64(7)
		__inlEff_seed_1_81 := step_6_7.IntVal
		__inlEff_step_2_82 := seed_5_5.IntVal
		__local_var_3_83 := gopurs_runtime.IntAdd(__inlEff_seed_1_81, gopurs_runtime.IntMul(__inlEff_depth_0_80, __inlEff_step_2_82))
		__local_var_4_84 := Call_Main_suspendAdds__gopurs_strict_thunk_0(__inlEff_depth_0_80, __inlEff_step_2_82, __inlEff_seed_1_81)
		message_5_85 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_83), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_84))
		result_6_86 := (__local_var_4_84) == (__local_var_3_83)
		_ = result_6_86
		__local_var_7_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_85))
		_ = __local_var_7_87
		var __t89 gopurs_runtime.Value
		if (result_6_86) != (true) {
			__t89 = gopurs_runtime.Apply(__local_var_7_87, gopurs_runtime.Value{})
		} else {
			__t89 = Get_Data_Unit_unit()
		}
		_unused21_9_88 := __t89
		_ = _unused21_9_88
		__ffi_effect_arg_91 := message_5_85
		__ffi_effect_arg_92 := result_6_86
		_unused47_12_79 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_91, __ffi_effect_arg_92)
		_ = _unused47_12_79
		__local_var_13_93 := Call_Main_suspendOrder__gopurs_strict_thunk_0(int64(0), seed_5_5.IntVal)
		message_14_94 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_13_93))
		result_15_95 := (__local_var_13_93) == (seed_5_5.IntVal)
		_ = result_15_95
		__local_var_16_96 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_94))
		_ = __local_var_16_96
		var __t99 gopurs_runtime.Value
		if (result_15_95) != (true) {
			__t99 = gopurs_runtime.Apply(__local_var_16_96, gopurs_runtime.Value{})
		} else {
			__t99 = Get_Data_Unit_unit()
		}
		_unused21_17_98 := __t99
		_ = _unused21_17_98
		__ffi_effect_arg_101 := message_14_94
		__ffi_effect_arg_102 := result_15_95
		_unused52_17_97 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_101, __ffi_effect_arg_102)
		_ = _unused52_17_97
		__local_var_18_103 := Call_Main_suspendOrder__gopurs_strict_thunk_0(int64(3), seed_5_5.IntVal)
		message_19_104 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(73)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_18_103))
		result_20_105 := (__local_var_18_103) == (int64(73))
		_ = result_20_105
		__local_var_21_106 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_104))
		_ = __local_var_21_106
		var __t109 gopurs_runtime.Value
		if (result_20_105) != (true) {
			__t109 = gopurs_runtime.Apply(__local_var_21_106, gopurs_runtime.Value{})
		} else {
			__t109 = Get_Data_Unit_unit()
		}
		_unused21_22_108 := __t109
		_ = _unused21_22_108
		__ffi_effect_arg_111 := message_19_104
		__ffi_effect_arg_112 := result_20_105
		_unused57_22_107 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_111, __ffi_effect_arg_112)
		_ = _unused57_22_107
		__local_var_23_113 := Call_Main_suspendVary__gopurs_strict_thunk_0(int64(3), int64(2), seed_5_5.IntVal)
		message_24_114 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(30)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_23_113))
		result_25_115 := (__local_var_23_113) == (int64(30))
		_ = result_25_115
		__local_var_26_116 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_114))
		_ = __local_var_26_116
		var __t119 gopurs_runtime.Value
		if (result_25_115) != (true) {
			__t119 = gopurs_runtime.Apply(__local_var_26_116, gopurs_runtime.Value{})
		} else {
			__t119 = Get_Data_Unit_unit()
		}
		_unused21_27_118 := __t119
		_ = _unused21_27_118
		__ffi_effect_arg_121 := message_24_114
		__ffi_effect_arg_122 := result_25_115
		_unused62_27_117 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_121, __ffi_effect_arg_122)
		_ = _unused62_27_117
		__local_var_28_123 := gopurs_runtime.Apply2(Get_Main_suspendClash_prime___gopurs_strict_thunk_0(), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(seed_5_5.IntVal)).IntVal
		message_29_124 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_28_123))
		result_30_125 := (__local_var_28_123) == (int64(10))
		_ = result_30_125
		__local_var_31_126 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_124))
		_ = __local_var_31_126
		var __t129 gopurs_runtime.Value
		if (result_30_125) != (true) {
			__t129 = gopurs_runtime.Apply(__local_var_31_126, gopurs_runtime.Value{})
		} else {
			__t129 = Get_Data_Unit_unit()
		}
		_unused21_32_128 := __t129
		_ = _unused21_32_128
		__ffi_effect_arg_131 := message_29_124
		__ffi_effect_arg_132 := result_30_125
		_unused67_32_127 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_131, __ffi_effect_arg_132)
		_ = _unused67_32_127
		__local_var_33_133 := gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(100))
		message_34_134 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(107)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_33_133))
		result_35_135 := (__local_var_33_133) == (int64(107))
		_ = result_35_135
		__local_var_36_136 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_134))
		_ = __local_var_36_136
		var __t139 gopurs_runtime.Value
		if (result_35_135) != (true) {
			__t139 = gopurs_runtime.Apply(__local_var_36_136, gopurs_runtime.Value{})
		} else {
			__t139 = Get_Data_Unit_unit()
		}
		_unused21_37_138 := __t139
		_ = _unused21_37_138
		__ffi_effect_arg_141 := message_34_134
		__ffi_effect_arg_142 := result_35_135
		_unused72_37_137 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_141, __ffi_effect_arg_142)
		_ = _unused72_37_137
		escaped_38_143 := Call_Main_suspendAdds(int64(7), int64(2), gopurs_runtime.Func(func(_unused0_38 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		}))
		__local_var_39_144 := gopurs_runtime.IntAdd(gopurs_runtime.Apply(escaped_38_143, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(escaped_38_143, Get_Data_Unit_unit()).IntVal)
		message_40_145 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_39_144))
		result_41_146 := (__local_var_39_144) == (int64(42))
		_ = result_41_146
		__local_var_42_147 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_40_145))
		_ = __local_var_42_147
		var __t150 gopurs_runtime.Value
		if (result_41_146) != (true) {
			__t150 = gopurs_runtime.Apply(__local_var_42_147, gopurs_runtime.Value{})
		} else {
			__t150 = Get_Data_Unit_unit()
		}
		_unused21_43_149 := __t150
		_ = _unused21_43_149
		__ffi_effect_arg_152 := message_40_145
		__ffi_effect_arg_153 := result_41_146
		_unused79_43_148 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_152, __ffi_effect_arg_153)
		_ = _unused79_43_148
		__local_var_44_154 := gopurs_runtime.Apply(Call_Main_suspendConditional(int64(3), false, gopurs_runtime.Func(func(_unused0_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Unused seed was forced", 22))
		})), Get_Data_Unit_unit()).IntVal
		message_45_155 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_44_154))
		result_46_156 := (__local_var_44_154) == (int64(1))
		_ = result_46_156
		__local_var_47_157 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_155))
		_ = __local_var_47_157
		var __t160 gopurs_runtime.Value
		if (result_46_156) != (true) {
			__t160 = gopurs_runtime.Apply(__local_var_47_157, gopurs_runtime.Value{})
		} else {
			__t160 = Get_Data_Unit_unit()
		}
		_unused21_48_159 := __t160
		_ = _unused21_48_159
		__ffi_effect_arg_162 := message_45_155
		__ffi_effect_arg_163 := result_46_156
		_unused84_48_158 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_162, __ffi_effect_arg_163)
		_ = _unused84_48_158
		__local_var_49_164 := Call_Main_runOverwrite(int64(3))
		message_50_165 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_49_164))
		result_51_166 := (__local_var_49_164) == (int64(1))
		_ = result_51_166
		__local_var_52_167 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_165))
		_ = __local_var_52_167
		var __t170 gopurs_runtime.Value
		if (result_51_166) != (true) {
			__t170 = gopurs_runtime.Apply(__local_var_52_167, gopurs_runtime.Value{})
		} else {
			__t170 = Get_Data_Unit_unit()
		}
		_unused21_53_169 := __t170
		_ = _unused21_53_169
		__ffi_effect_arg_172 := message_50_165
		__ffi_effect_arg_173 := result_51_166
		_unused89_53_168 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_172, __ffi_effect_arg_173)
		_ = _unused89_53_168
		__local_var_54_174 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(0), gopurs_runtime.Func(func(_unused0_54 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		message_55_175 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_54_174))
		result_56_176 := (__local_var_54_174) == (seed_5_5.IntVal)
		_ = result_56_176
		__local_var_57_177 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_55_175))
		_ = __local_var_57_177
		var __t180 gopurs_runtime.Value
		if (result_56_176) != (true) {
			__t180 = gopurs_runtime.Apply(__local_var_57_177, gopurs_runtime.Value{})
		} else {
			__t180 = Get_Data_Unit_unit()
		}
		_unused21_58_179 := __t180
		_ = _unused21_58_179
		__ffi_effect_arg_182 := message_55_175
		__ffi_effect_arg_183 := result_56_176
		_unused94_58_178 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_182, __ffi_effect_arg_183)
		_ = _unused94_58_178
		__local_var_59_184 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(1), gopurs_runtime.Func(func(_unused0_59 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		message_60_185 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_59_184))
		result_61_186 := (__local_var_59_184) == (int64(8))
		_ = result_61_186
		__local_var_62_187 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_185))
		_ = __local_var_62_187
		var __t190 gopurs_runtime.Value
		if (result_61_186) != (true) {
			__t190 = gopurs_runtime.Apply(__local_var_62_187, gopurs_runtime.Value{})
		} else {
			__t190 = Get_Data_Unit_unit()
		}
		_unused21_63_189 := __t190
		_ = _unused21_63_189
		__ffi_effect_arg_192 := message_60_185
		__ffi_effect_arg_193 := result_61_186
		_unused99_63_188 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_192, __ffi_effect_arg_193)
		_ = _unused99_63_188
		__local_var_64_194 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(3), gopurs_runtime.Func(func(_unused0_64 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		message_65_195 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(3)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_64_194))
		result_66_196 := (__local_var_64_194) == (int64(3))
		_ = result_66_196
		__local_var_67_197 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_65_195))
		_ = __local_var_67_197
		var __t200 gopurs_runtime.Value
		if (result_66_196) != (true) {
			__t200 = gopurs_runtime.Apply(__local_var_67_197, gopurs_runtime.Value{})
		} else {
			__t200 = Get_Data_Unit_unit()
		}
		_unused21_68_199 := __t200
		_ = _unused21_68_199
		__ffi_effect_arg_202 := message_65_195
		__ffi_effect_arg_203 := result_66_196
		_unused104_68_198 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_202, __ffi_effect_arg_203)
		_ = _unused104_68_198
		__ffi_effect_arg_205 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(seed_5_5.IntVal))
		__ffi_effect_arg_206 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_205, __ffi_effect_arg_206)
		__local_var_70_207 := gopurs_runtime.Apply(Call_Main_suspendOverwrite(int64(1), gopurs_runtime.Func(func(_unused2_70 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(2))
		})), Get_Data_Unit_unit()).IntVal
		message_71_208 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_70_207))
		result_72_209 := (__local_var_70_207) == (int64(1))
		_ = result_72_209
		__local_var_73_210 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_71_208))
		_ = __local_var_73_210
		var __t213 gopurs_runtime.Value
		if (result_72_209) != (true) {
			__t213 = gopurs_runtime.Apply(__local_var_73_210, gopurs_runtime.Value{})
		} else {
			__t213 = Get_Data_Unit_unit()
		}
		_unused21_74_212 := __t213
		_ = _unused21_74_212
		__ffi_effect_arg_215 := message_71_208
		__ffi_effect_arg_216 := result_72_209
		_unused114_74_211 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_215, __ffi_effect_arg_216)
		_ = _unused114_74_211
		__local_var_75_217 := gopurs_runtime.Apply(Call_Main_suspendTwice(int64(0), gopurs_runtime.Func(func(_unused0_75 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		message_76_218 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_75_217))
		result_77_219 := (__local_var_75_217) == (seed_5_5.IntVal)
		_ = result_77_219
		__local_var_78_220 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_76_218))
		_ = __local_var_78_220
		var __t223 gopurs_runtime.Value
		if (result_77_219) != (true) {
			__t223 = gopurs_runtime.Apply(__local_var_78_220, gopurs_runtime.Value{})
		} else {
			__t223 = Get_Data_Unit_unit()
		}
		_unused21_79_222 := __t223
		_ = _unused21_79_222
		__ffi_effect_arg_225 := message_76_218
		__ffi_effect_arg_226 := result_77_219
		_unused119_79_221 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_225, __ffi_effect_arg_226)
		_ = _unused119_79_221
		__local_var_80_227 := gopurs_runtime.Apply(Call_Main_suspendTwice(int64(3), gopurs_runtime.Func(func(_unused0_80 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		message_81_228 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(56)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_80_227))
		result_82_229 := (__local_var_80_227) == (int64(56))
		_ = result_82_229
		__local_var_83_230 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_81_228))
		_ = __local_var_83_230
		var __t233 gopurs_runtime.Value
		if (result_82_229) != (true) {
			__t233 = gopurs_runtime.Apply(__local_var_83_230, gopurs_runtime.Value{})
		} else {
			__t233 = Get_Data_Unit_unit()
		}
		_unused21_84_232 := __t233
		_ = _unused21_84_232
		__ffi_effect_arg_235 := message_81_228
		__ffi_effect_arg_236 := result_82_229
		_unused124_84_231 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_235, __ffi_effect_arg_236)
		_ = _unused124_84_231
		__local_var_85_237 := Call_Main_runRecursiveBinding(int64(0), seed_5_5.IntVal)
		message_86_238 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_85_237))
		result_87_239 := (__local_var_85_237) == (seed_5_5.IntVal)
		_ = result_87_239
		__local_var_88_240 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_86_238))
		_ = __local_var_88_240
		var __t243 gopurs_runtime.Value
		if (result_87_239) != (true) {
			__t243 = gopurs_runtime.Apply(__local_var_88_240, gopurs_runtime.Value{})
		} else {
			__t243 = Get_Data_Unit_unit()
		}
		_unused21_89_242 := __t243
		_ = _unused21_89_242
		__ffi_effect_arg_245 := message_86_238
		__ffi_effect_arg_246 := result_87_239
		_unused129_89_241 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_245, __ffi_effect_arg_246)
		_ = _unused129_89_241
		__local_var_90_247 := Call_Main_runRecursiveBinding(int64(3), seed_5_5.IntVal)
		message_91_248 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(16)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_90_247))
		result_92_249 := (__local_var_90_247) == (int64(16))
		_ = result_92_249
		__local_var_93_250 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_91_248))
		_ = __local_var_93_250
		var __t253 gopurs_runtime.Value
		if (result_92_249) != (true) {
			__t253 = gopurs_runtime.Apply(__local_var_93_250, gopurs_runtime.Value{})
		} else {
			__t253 = Get_Data_Unit_unit()
		}
		_unused21_94_252 := __t253
		_ = _unused21_94_252
		__ffi_effect_arg_255 := message_91_248
		__ffi_effect_arg_256 := result_92_249
		_unused134_94_251 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_255, __ffi_effect_arg_256)
		_ = _unused134_94_251
		__local_var_95_257 := gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(3000))
		__local_var_96_258 := Call_Main_runRecursiveBinding(depth_4_3.IntVal, seed_5_5.IntVal)
		message_97_259 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_95_257), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_96_258))
		result_98_260 := (__local_var_96_258) == (__local_var_95_257)
		_ = result_98_260
		__local_var_99_261 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_97_259))
		_ = __local_var_99_261
		var __t264 gopurs_runtime.Value
		if (result_98_260) != (true) {
			__t264 = gopurs_runtime.Apply(__local_var_99_261, gopurs_runtime.Value{})
		} else {
			__t264 = Get_Data_Unit_unit()
		}
		_unused21_100_263 := __t264
		_ = _unused21_100_263
		__ffi_effect_arg_266 := message_97_259
		__ffi_effect_arg_267 := result_98_260
		_unused140_100_262 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_266, __ffi_effect_arg_267)
		_ = _unused140_100_262
		__local_var_101_268 := gopurs_runtime.IntMulGuardedRight(int64(2), seed_5_5.IntVal, (int64(1))<<(52))
		__local_var_102_269 := Call_Main_runRecursiveBody(int64(0), seed_5_5.IntVal)
		message_103_270 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_101_268), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_102_269))
		result_104_271 := (__local_var_102_269) == (__local_var_101_268)
		_ = result_104_271
		__local_var_105_272 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_103_270))
		_ = __local_var_105_272
		var __t275 gopurs_runtime.Value
		if (result_104_271) != (true) {
			__t275 = gopurs_runtime.Apply(__local_var_105_272, gopurs_runtime.Value{})
		} else {
			__t275 = Get_Data_Unit_unit()
		}
		_unused21_106_274 := __t275
		_ = _unused21_106_274
		__ffi_effect_arg_277 := message_103_270
		__ffi_effect_arg_278 := result_104_271
		_unused146_106_273 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_277, __ffi_effect_arg_278)
		_ = _unused146_106_273
		__local_var_107_279 := Call_Main_runRecursiveBody(int64(3), seed_5_5.IntVal)
		message_108_280 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(23)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_107_279))
		result_109_281 := (__local_var_107_279) == (int64(23))
		_ = result_109_281
		__local_var_110_282 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_108_280))
		_ = __local_var_110_282
		var __t285 gopurs_runtime.Value
		if (result_109_281) != (true) {
			__t285 = gopurs_runtime.Apply(__local_var_110_282, gopurs_runtime.Value{})
		} else {
			__t285 = Get_Data_Unit_unit()
		}
		_unused21_111_284 := __t285
		_ = _unused21_111_284
		__ffi_effect_arg_287 := message_108_280
		__ffi_effect_arg_288 := result_109_281
		_unused151_111_283 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_287, __ffi_effect_arg_288)
		_ = _unused151_111_283
		__local_var_112_289 := gopurs_runtime.IntAdd(gopurs_runtime.IntMulGuardedRight(int64(2), seed_5_5.IntVal, (int64(1))<<(52)), int64(3000))
		__local_var_113_290 := Call_Main_runRecursiveBody(depth_4_3.IntVal, seed_5_5.IntVal)
		message_114_291 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_112_289), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_113_290))
		result_115_292 := (__local_var_113_290) == (__local_var_112_289)
		_ = result_115_292
		__local_var_116_293 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_114_291))
		_ = __local_var_116_293
		var __t296 gopurs_runtime.Value
		if (result_115_292) != (true) {
			__t296 = gopurs_runtime.Apply(__local_var_116_293, gopurs_runtime.Value{})
		} else {
			__t296 = Get_Data_Unit_unit()
		}
		_unused21_117_295 := __t296
		_ = _unused21_117_295
		__ffi_effect_arg_298 := message_114_291
		__ffi_effect_arg_299 := result_115_292
		_unused158_117_294 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_298, __ffi_effect_arg_299)
		_ = _unused158_117_294
		calls_118_300 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending_119_301 := Call_Main_scheduleEffects(int64(3), gopurs_runtime.Func(func(_unused164_119 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_303 := calls_118_300
				refMod_st_303 := gopurs_runtime.AsEffectRef(refMod_ref_303)
				refMod_st_303.Mu.Lock()
				refMod_cur_303 := refMod_st_303.Val
				refMod_st_303.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(refMod_cur_303.IntVal, int64(1)))
				refMod_val_303 := gopurs_runtime.Value{}
				_ = refMod_val_303
				refMod_st_303.Mu.Unlock()
				return seed_5_5
			})
		}))
		_ = pending_119_301
		refRd_st_305 := gopurs_runtime.AsEffectRef(calls_118_300)
		refRd_st_305.Mu.Lock()
		refRd_val_305 := refRd_st_305.Val
		refRd_st_305.Mu.Unlock()
		before_120_304 := refRd_val_305
		message_121_306 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(before_120_304.IntVal))
		result_122_307 := (before_120_304.IntVal) == (int64(0))
		_ = result_122_307
		__local_var_123_308 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_121_306))
		_ = __local_var_123_308
		var __t311 gopurs_runtime.Value
		if (result_122_307) != (true) {
			__t311 = gopurs_runtime.Apply(__local_var_123_308, gopurs_runtime.Value{})
		} else {
			__t311 = Get_Data_Unit_unit()
		}
		_unused21_124_310 := __t311
		_ = _unused21_124_310
		__ffi_effect_arg_313 := message_121_306
		__ffi_effect_arg_314 := result_122_307
		_unused181_124_309 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_313, __ffi_effect_arg_314)
		_ = _unused181_124_309
		first_125_315 := gopurs_runtime.Apply2(pending_119_301, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		second_126_316 := gopurs_runtime.Apply2(pending_119_301, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		_ = second_126_316
		refRd_st_318 := gopurs_runtime.AsEffectRef(calls_118_300)
		refRd_st_318.Mu.Lock()
		refRd_val_318 := refRd_st_318.Val
		refRd_st_318.Mu.Unlock()
		after_127_317 := refRd_val_318
		_ = after_127_317
		message_128_319 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_125_315.IntVal))
		result_129_320 := (first_125_315.IntVal) == (int64(10))
		_ = result_129_320
		__local_var_130_321 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_128_319))
		_ = __local_var_130_321
		var __t324 gopurs_runtime.Value
		if (result_129_320) != (true) {
			__t324 = gopurs_runtime.Apply(__local_var_130_321, gopurs_runtime.Value{})
		} else {
			__t324 = Get_Data_Unit_unit()
		}
		_unused21_131_323 := __t324
		_ = _unused21_131_323
		__ffi_effect_arg_326 := message_128_319
		__ffi_effect_arg_327 := result_129_320
		_unused196_131_322 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_326, __ffi_effect_arg_327)
		_ = _unused196_131_322
		message_132_328 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(second_126_316.IntVal))
		result_133_329 := (second_126_316.IntVal) == (int64(10))
		_ = result_133_329
		__local_var_134_330 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_132_328))
		_ = __local_var_134_330
		var __t333 gopurs_runtime.Value
		if (result_133_329) != (true) {
			__t333 = gopurs_runtime.Apply(__local_var_134_330, gopurs_runtime.Value{})
		} else {
			__t333 = Get_Data_Unit_unit()
		}
		_unused21_135_332 := __t333
		_ = _unused21_135_332
		__ffi_effect_arg_335 := message_132_328
		__ffi_effect_arg_336 := result_133_329
		_unused201_135_331 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_335, __ffi_effect_arg_336)
		_ = _unused201_135_331
		message_136_337 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(after_127_317.IntVal))
		result_137_338 := (after_127_317.IntVal) == (int64(2))
		_ = result_137_338
		__local_var_138_339 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_136_337))
		_ = __local_var_138_339
		var __t342 gopurs_runtime.Value
		if (result_137_338) != (true) {
			__t342 = gopurs_runtime.Apply(__local_var_138_339, gopurs_runtime.Value{})
		} else {
			__t342 = Get_Data_Unit_unit()
		}
		_unused21_139_341 := __t342
		_ = _unused21_139_341
		__ffi_effect_arg_344 := message_136_337
		__ffi_effect_arg_345 := result_137_338
		_unused206_139_340 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_344, __ffi_effect_arg_345)
		_ = _unused206_139_340
		__ffi_effect_arg_347 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_347)
	})
}

//go:noinline
func Call_Main___gopurs_cold_affine_suspendAdds__gopurs_strict_thunk_0(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop int64) int64 {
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
	suspendAdds__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue suspendAdds__gopurs_strict_thunk_0__i32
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
				continue suspendAdds__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	suspendAdds__gopurs_strict_thunk_0:
		for {
			if false {
				continue suspendAdds__gopurs_strict_thunk_0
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
				continue suspendAdds__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_suspendAdds__gopurs_strict_thunk_0(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop int64) int64 {
	if ((uint64((_dollar_clause0_0_loop) - (1))) < (2147483647)) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop)))) {
		return int64(int32((uint64(_dollar_clause2_2_loop)) + ((uint64(_dollar_clause0_0_loop)) * (uint64(_dollar_clause1_1_loop)))))
	}
	return Call_Main___gopurs_cold_affine_suspendAdds__gopurs_strict_thunk_0(_dollar_clause0_0_loop, _dollar_clause1_1_loop, _dollar_clause2_2_loop)
}

func Call_Main_suspendAdds(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendAdds:
	for {
		if false {
			continue suspendAdds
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
			_dollar_clause2_2_loop = gopurs_runtime.Func(func(_unused2_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause2_2, Get_Data_Unit_unit()).IntVal, _dollar_clause1_1))
			})
			continue suspendAdds
		}
	}
}

func Exec_Main_checkAdds(depth_0 int64, seed_1 int64, step_2 int64) gopurs_runtime.Value {
	__local_var_3_0 := gopurs_runtime.IntAdd(seed_1, gopurs_runtime.IntMul(depth_0, step_2))
	__local_var_4_1 := Call_Main_suspendAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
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

func Call_Main_suspendOrder__gopurs_strict_thunk_0(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
	if ((_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop)))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
		_dollar_clause1_1_loop := int32(_dollar_clause1_1_loop)
	suspendOrder__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue suspendOrder__gopurs_strict_thunk_0__i32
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
				continue suspendOrder__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	suspendOrder__gopurs_strict_thunk_0:
		for {
			if false {
				continue suspendOrder__gopurs_strict_thunk_0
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
				continue suspendOrder__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_suspendOrder(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendOrder:
	for {
		if false {
			continue suspendOrder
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
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntMulGuardedRight(int64(2), gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal, (int64(1))<<(52)), _dollar_clause0_0))
			})
			continue suspendOrder
		}
	}
}

func Call_Main_suspendVary__gopurs_strict_thunk_0(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop int64) int64 {
	if (((_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop))))) && ((_dollar_clause2_2_loop) == (int64(int32(_dollar_clause2_2_loop)))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
		_dollar_clause1_1_loop := int32(_dollar_clause1_1_loop)
		_dollar_clause2_2_loop := int32(_dollar_clause2_2_loop)
	suspendVary__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue suspendVary__gopurs_strict_thunk_0__i32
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
				_dollar_clause1_1_loop = (_dollar_clause1_1) + (_dollar_clause0_0)
				_dollar_clause2_2_loop = (_dollar_clause2_2) + (int32(gopurs_runtime.IntMulExact32(int64(_dollar_clause1_1), int64(_dollar_clause0_0))))
				continue suspendVary__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	suspendVary__gopurs_strict_thunk_0:
		for {
			if false {
				continue suspendVary__gopurs_strict_thunk_0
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
				_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, _dollar_clause0_0)
				_dollar_clause2_2_loop = gopurs_runtime.IntAdd(_dollar_clause2_2, gopurs_runtime.IntMul(_dollar_clause1_1, _dollar_clause0_0))
				continue suspendVary__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_suspendVary(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendVary:
	for {
		if false {
			continue suspendVary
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
			_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, _dollar_clause0_0)
			_dollar_clause2_2_loop = gopurs_runtime.Func(func(_unused3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause2_2, Get_Data_Unit_unit()).IntVal, gopurs_runtime.IntMul(_dollar_clause1_1, _dollar_clause0_0)))
			})
			continue suspendVary
		}
	}
}

//go:noinline
func Call_Main___gopurs_cold_affine_suspendClash_prime___gopurs_strict_thunk_0(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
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
	suspendClash_prime___gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue suspendClash_prime___gopurs_strict_thunk_0__i32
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
				continue suspendClash_prime___gopurs_strict_thunk_0__i32
			}
		}
	} else {
	suspendClash_prime___gopurs_strict_thunk_0:
		for {
			if false {
				continue suspendClash_prime___gopurs_strict_thunk_0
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
				continue suspendClash_prime___gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_suspendClash_prime___gopurs_strict_thunk_0(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
	if (uint64((_dollar_clause0_0_loop) - (1))) < (2147483647) {
		return int64(int32((uint64(_dollar_clause1_1_loop)) + (uint64(_dollar_clause0_0_loop))))
	}
	return Call_Main___gopurs_cold_affine_suspendClash_prime___gopurs_strict_thunk_0(_dollar_clause0_0_loop, _dollar_clause1_1_loop)
}

func Call_Main_suspendClash_prime_(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendClash_prime_:
	for {
		if false {
			continue suspendClash_prime_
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
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal, int64(1)))
			})
			continue suspendClash_prime_
		}
	}
}

func Call_Main_suspendConditional(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop bool, _dollar_clause2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendConditional:
	for {
		if false {
			continue suspendConditional
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 bool = _dollar_clause1_1_loop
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
			_dollar_clause2_2_loop = gopurs_runtime.Func(func(_unused2_3 gopurs_runtime.Value) gopurs_runtime.Value {
				if _dollar_clause1_1 {
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause2_2, Get_Data_Unit_unit()).IntVal, int64(1)))
				} else {
					return gopurs_runtime.Int(_dollar_clause0_0)
				}
			})
			continue suspendConditional
		}
	}
}

func Call_Main_suspendOverwrite(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendOverwrite:
	for {
		if false {
			continue suspendOverwrite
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
			_dollar_clause1_1_loop = gopurs_runtime.FuncCapInt(Cap1_Main_0, _dollar_clause0_0)
			continue suspendOverwrite
		}
	}
}

func Call_Main_runOverwrite(depth_0 int64) int64 {
	{
		if (depth_0) == (int64(0)) {
			return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Discarded seed was forced", 25)).IntVal
		}
	}
	{
		return gopurs_runtime.Apply(Call_Main_suspendOverwrite(gopurs_runtime.IntSub(depth_0, int64(1)), gopurs_runtime.FuncCapInt(Cap1_Main_1, depth_0)), Get_Data_Unit_unit()).IntVal
	}
}

func Call_Main_suspendConditionalInt(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendConditionalInt:
	for {
		if false {
			continue suspendConditionalInt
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
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				{
					if (_dollar_clause0_0) == (int64(2)) {
						return gopurs_runtime.Int(_dollar_clause0_0)
					}
				}
				{
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal, int64(1)))
				}
			})
			continue suspendConditionalInt
		}
	}
}

func Call_Main_suspendTwice(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendTwice:
	for {
		if false {
			continue suspendTwice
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
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal))
			})
			continue suspendTwice
		}
	}
}

func Call_Main___gopurs_localrec_1(__cap_0 int64, __cap_1 int64, n_3 int64) int64 {
	{
		if (n_3) == (int64(0)) {
			return gopurs_runtime.Apply(Call_Main_suspendAdds(__cap_0, int64(2), gopurs_runtime.FuncCapInt(Cap1_Main_2, __cap_1)), Get_Data_Unit_unit()).IntVal
		}
	}
	{
		return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_1(__cap_0, __cap_1, gopurs_runtime.IntSub(n_3, int64(1))), int64(1))
	}
}

func Call_Main_runRecursiveBinding(depth_0 int64, seed_1 int64) int64 {
	return Call_Main___gopurs_localrec_1(depth_0, seed_1, depth_0)
}

func Call_Main___gopurs_localrec_3(__cap_0 int64, n_3 int64) int64 {
	{
		if (n_3) == (int64(0)) {
			return __cap_0
		}
	}
	{
		return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_3(__cap_0, gopurs_runtime.IntSub(n_3, int64(1))), int64(1))
	}
}

func Call_Main_runRecursiveBody(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_3(seed_1, depth_0), gopurs_runtime.Apply(Call_Main_suspendAdds(depth_0, int64(2), gopurs_runtime.FuncCapInt(Cap1_Main_3, seed_1)), Get_Data_Unit_unit()).IntVal)
}

func Call_Main_scheduleEffects(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
scheduleEffects:
	for {
		if false {
			continue scheduleEffects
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
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					value_4_1 := gopurs_runtime.Apply2(_dollar_clause1_1, Get_Data_Unit_unit(), gopurs_runtime.Value{})
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4_1.IntVal, int64(1)))
				})
			})
			continue scheduleEffects
		}
	}
}

func Cap1_Main_0(_dollar_clause0_0 int64, _unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(_dollar_clause0_0)
}

func Cap1_Main_1(depth_0 int64, _unused2_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(depth_0)
}

func Cap1_Main_2(__cap_1 int64, _unused3_4 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(__cap_1)
}

func Cap1_Main_3(seed_1 int64, _unused7_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}
