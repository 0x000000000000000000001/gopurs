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

func Get_Main_runAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal))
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

func Get_Main_runOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOrder(depth_0_box.IntVal, seed_1_box.IntVal))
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

func Get_Main_runVary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runVary(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal))
	})
}

func Get_Main_suspendClash_prime___gopurs_strict_thunk_1() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendClash_prime___gopurs_strict_thunk_1(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_suspendClash_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendClash_prime_(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_suspendClash_prime___gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendClash_prime___gopurs_strict_thunk_0(x_0_box.IntVal))
	})
}

func Get_Main_runClash() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runClash(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_keepSuspended() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_keepSuspended(depth_0_box.IntVal, seed_1_box.IntVal)
	})
}

func Get_Main_suspendConditional() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendConditional(_dollar_clause0_0_box.IntVal, (_dollar_clause1_1_box.IntVal) != (0), _dollar_clause2_2_box)
	})
}

func Get_Main_runConditional() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, demand_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runConditional(depth_0_box.IntVal, (demand_1_box.IntVal) != (0)))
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

func Get_Main_runConditionalInt() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runConditionalInt(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runOverwriteTotal() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOverwriteTotal(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_suspendTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendTwice(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_runTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runTwice(depth_0_box.IntVal, seed_1_box.IntVal))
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
		_unused27_7_9 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(0), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused27_7_9
		_unused31_8_10 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(1), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused31_8_10
		_unused35_9_11 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(2), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused35_9_11
		_unused39_10_12 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused39_10_12
		_unused43_11_13 := gopurs_runtime.Apply(Call_Main_checkAdds(depth_4_3.IntVal, seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused43_11_13
		_unused47_12_14 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _unused47_12_14
		__local_var_13_15 := Call_Main_suspendOrder__gopurs_strict_thunk_0(int64(0), seed_5_5.IntVal)
		message_14_16 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_13_15))
		result_15_17 := (__local_var_13_15) == (seed_5_5.IntVal)
		_ = result_15_17
		__local_var_16_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_16))
		_ = __local_var_16_18
		var __t21 gopurs_runtime.Value
		if (result_15_17) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_16_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_unused21_17_20 := __t21
		_ = _unused21_17_20
		__ffi_effect_arg_23 := message_14_16
		__ffi_effect_arg_24 := result_15_17
		_unused52_17_19 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_23, __ffi_effect_arg_24)
		_ = _unused52_17_19
		__local_var_18_25 := Call_Main_suspendOrder__gopurs_strict_thunk_0(int64(3), seed_5_5.IntVal)
		message_19_26 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(73)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_18_25))
		result_20_27 := (__local_var_18_25) == (int64(73))
		_ = result_20_27
		__local_var_21_28 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_26))
		_ = __local_var_21_28
		var __t31 gopurs_runtime.Value
		if (result_20_27) != (true) {
			__t31 = gopurs_runtime.Apply(__local_var_21_28, gopurs_runtime.Value{})
		} else {
			__t31 = Get_Data_Unit_unit()
		}
		_unused21_22_30 := __t31
		_ = _unused21_22_30
		__ffi_effect_arg_33 := message_19_26
		__ffi_effect_arg_34 := result_20_27
		_unused57_22_29 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_33, __ffi_effect_arg_34)
		_ = _unused57_22_29
		__local_var_23_35 := Call_Main_suspendVary__gopurs_strict_thunk_0(int64(3), int64(2), seed_5_5.IntVal)
		message_24_36 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(30)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_23_35))
		result_25_37 := (__local_var_23_35) == (int64(30))
		_ = result_25_37
		__local_var_26_38 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_36))
		_ = __local_var_26_38
		var __t41 gopurs_runtime.Value
		if (result_25_37) != (true) {
			__t41 = gopurs_runtime.Apply(__local_var_26_38, gopurs_runtime.Value{})
		} else {
			__t41 = Get_Data_Unit_unit()
		}
		_unused21_27_40 := __t41
		_ = _unused21_27_40
		__ffi_effect_arg_43 := message_24_36
		__ffi_effect_arg_44 := result_25_37
		_unused62_27_39 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_43, __ffi_effect_arg_44)
		_ = _unused62_27_39
		__local_var_28_45 := gopurs_runtime.Apply2(Get_Main_suspendClash_prime___gopurs_strict_thunk_1(), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(seed_5_5.IntVal)).IntVal
		message_29_46 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_28_45))
		result_30_47 := (__local_var_28_45) == (int64(10))
		_ = result_30_47
		__local_var_31_48 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_46))
		_ = __local_var_31_48
		var __t51 gopurs_runtime.Value
		if (result_30_47) != (true) {
			__t51 = gopurs_runtime.Apply(__local_var_31_48, gopurs_runtime.Value{})
		} else {
			__t51 = Get_Data_Unit_unit()
		}
		_unused21_32_50 := __t51
		_ = _unused21_32_50
		__ffi_effect_arg_53 := message_29_46
		__ffi_effect_arg_54 := result_30_47
		_unused67_32_49 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_53, __ffi_effect_arg_54)
		_ = _unused67_32_49
		__local_var_33_55 := gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(100))
		message_34_56 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(107)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_33_55))
		result_35_57 := (__local_var_33_55) == (int64(107))
		_ = result_35_57
		__local_var_36_58 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_56))
		_ = __local_var_36_58
		var __t61 gopurs_runtime.Value
		if (result_35_57) != (true) {
			__t61 = gopurs_runtime.Apply(__local_var_36_58, gopurs_runtime.Value{})
		} else {
			__t61 = Get_Data_Unit_unit()
		}
		_unused21_37_60 := __t61
		_ = _unused21_37_60
		__ffi_effect_arg_63 := message_34_56
		__ffi_effect_arg_64 := result_35_57
		_unused72_37_59 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_63, __ffi_effect_arg_64)
		_ = _unused72_37_59
		escaped_38_65 := Call_Main_suspendAdds(int64(7), int64(2), gopurs_runtime.Func(func(_unused0_38 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		}))
		__local_var_39_66 := gopurs_runtime.IntAdd(gopurs_runtime.Apply(escaped_38_65, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(escaped_38_65, Get_Data_Unit_unit()).IntVal)
		message_40_67 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_39_66))
		result_41_68 := (__local_var_39_66) == (int64(42))
		_ = result_41_68
		__local_var_42_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_40_67))
		_ = __local_var_42_69
		var __t72 gopurs_runtime.Value
		if (result_41_68) != (true) {
			__t72 = gopurs_runtime.Apply(__local_var_42_69, gopurs_runtime.Value{})
		} else {
			__t72 = Get_Data_Unit_unit()
		}
		_unused21_43_71 := __t72
		_ = _unused21_43_71
		__ffi_effect_arg_74 := message_40_67
		__ffi_effect_arg_75 := result_41_68
		_unused79_43_70 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_74, __ffi_effect_arg_75)
		_ = _unused79_43_70
		__local_var_44_76 := gopurs_runtime.Apply(Call_Main_suspendConditional(int64(3), false, gopurs_runtime.Func(func(_unused0_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Unused seed was forced", 22))
		})), Get_Data_Unit_unit()).IntVal
		message_45_77 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_44_76))
		result_46_78 := (__local_var_44_76) == (int64(1))
		_ = result_46_78
		__local_var_47_79 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_77))
		_ = __local_var_47_79
		var __t82 gopurs_runtime.Value
		if (result_46_78) != (true) {
			__t82 = gopurs_runtime.Apply(__local_var_47_79, gopurs_runtime.Value{})
		} else {
			__t82 = Get_Data_Unit_unit()
		}
		_unused21_48_81 := __t82
		_ = _unused21_48_81
		__ffi_effect_arg_84 := message_45_77
		__ffi_effect_arg_85 := result_46_78
		_unused84_48_80 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_84, __ffi_effect_arg_85)
		_ = _unused84_48_80
		__local_var_49_86 := Call_Main_runOverwrite(int64(3))
		message_50_87 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_49_86))
		result_51_88 := (__local_var_49_86) == (int64(1))
		_ = result_51_88
		__local_var_52_89 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_87))
		_ = __local_var_52_89
		var __t92 gopurs_runtime.Value
		if (result_51_88) != (true) {
			__t92 = gopurs_runtime.Apply(__local_var_52_89, gopurs_runtime.Value{})
		} else {
			__t92 = Get_Data_Unit_unit()
		}
		_unused21_53_91 := __t92
		_ = _unused21_53_91
		__ffi_effect_arg_94 := message_50_87
		__ffi_effect_arg_95 := result_51_88
		_unused89_53_90 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_94, __ffi_effect_arg_95)
		_ = _unused89_53_90
		__local_var_54_96 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(0), gopurs_runtime.Func(func(_unused0_54 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		message_55_97 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_54_96))
		result_56_98 := (__local_var_54_96) == (seed_5_5.IntVal)
		_ = result_56_98
		__local_var_57_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_55_97))
		_ = __local_var_57_99
		var __t102 gopurs_runtime.Value
		if (result_56_98) != (true) {
			__t102 = gopurs_runtime.Apply(__local_var_57_99, gopurs_runtime.Value{})
		} else {
			__t102 = Get_Data_Unit_unit()
		}
		_unused21_58_101 := __t102
		_ = _unused21_58_101
		__ffi_effect_arg_104 := message_55_97
		__ffi_effect_arg_105 := result_56_98
		_unused94_58_100 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
		_ = _unused94_58_100
		__local_var_59_106 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(1), gopurs_runtime.Func(func(_unused0_59 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		message_60_107 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_59_106))
		result_61_108 := (__local_var_59_106) == (int64(8))
		_ = result_61_108
		__local_var_62_109 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_107))
		_ = __local_var_62_109
		var __t112 gopurs_runtime.Value
		if (result_61_108) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_62_109, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_unused21_63_111 := __t112
		_ = _unused21_63_111
		__ffi_effect_arg_114 := message_60_107
		__ffi_effect_arg_115 := result_61_108
		_unused99_63_110 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
		_ = _unused99_63_110
		__local_var_64_116 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(3), gopurs_runtime.Func(func(_unused0_64 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		message_65_117 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(3)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_64_116))
		result_66_118 := (__local_var_64_116) == (int64(3))
		_ = result_66_118
		__local_var_67_119 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_65_117))
		_ = __local_var_67_119
		var __t122 gopurs_runtime.Value
		if (result_66_118) != (true) {
			__t122 = gopurs_runtime.Apply(__local_var_67_119, gopurs_runtime.Value{})
		} else {
			__t122 = Get_Data_Unit_unit()
		}
		_unused21_68_121 := __t122
		_ = _unused21_68_121
		__ffi_effect_arg_124 := message_65_117
		__ffi_effect_arg_125 := result_66_118
		_unused104_68_120 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_124, __ffi_effect_arg_125)
		_ = _unused104_68_120
		message_69_126 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(seed_5_5.IntVal))
		result_70_127 := (seed_5_5.IntVal) == (seed_5_5.IntVal)
		_ = result_70_127
		__local_var_71_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_69_126))
		_ = __local_var_71_128
		var __t131 gopurs_runtime.Value
		if (result_70_127) != (true) {
			__t131 = gopurs_runtime.Apply(__local_var_71_128, gopurs_runtime.Value{})
		} else {
			__t131 = Get_Data_Unit_unit()
		}
		_unused21_72_130 := __t131
		_ = _unused21_72_130
		__ffi_effect_arg_133 := message_69_126
		__ffi_effect_arg_134 := result_70_127
		_unused109_72_129 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_133, __ffi_effect_arg_134)
		_ = _unused109_72_129
		__local_var_73_135 := gopurs_runtime.Apply(Call_Main_suspendOverwrite(int64(1), gopurs_runtime.Func(func(_unused2_73 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(2))
		})), Get_Data_Unit_unit()).IntVal
		message_74_136 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_73_135))
		result_75_137 := (__local_var_73_135) == (int64(1))
		_ = result_75_137
		__local_var_76_138 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_74_136))
		_ = __local_var_76_138
		var __t141 gopurs_runtime.Value
		if (result_75_137) != (true) {
			__t141 = gopurs_runtime.Apply(__local_var_76_138, gopurs_runtime.Value{})
		} else {
			__t141 = Get_Data_Unit_unit()
		}
		_unused21_77_140 := __t141
		_ = _unused21_77_140
		__ffi_effect_arg_143 := message_74_136
		__ffi_effect_arg_144 := result_75_137
		_unused114_77_139 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_143, __ffi_effect_arg_144)
		_ = _unused114_77_139
		__local_var_78_145 := gopurs_runtime.Apply(Call_Main_suspendTwice(int64(0), gopurs_runtime.Func(func(_unused0_78 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		message_79_146 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_78_145))
		result_80_147 := (__local_var_78_145) == (seed_5_5.IntVal)
		_ = result_80_147
		__local_var_81_148 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_79_146))
		_ = __local_var_81_148
		var __t151 gopurs_runtime.Value
		if (result_80_147) != (true) {
			__t151 = gopurs_runtime.Apply(__local_var_81_148, gopurs_runtime.Value{})
		} else {
			__t151 = Get_Data_Unit_unit()
		}
		_unused21_82_150 := __t151
		_ = _unused21_82_150
		__ffi_effect_arg_153 := message_79_146
		__ffi_effect_arg_154 := result_80_147
		_unused119_82_149 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_153, __ffi_effect_arg_154)
		_ = _unused119_82_149
		__local_var_83_155 := gopurs_runtime.Apply(Call_Main_suspendTwice(int64(3), gopurs_runtime.Func(func(_unused0_83 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		message_84_156 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(56)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_83_155))
		result_85_157 := (__local_var_83_155) == (int64(56))
		_ = result_85_157
		__local_var_86_158 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_84_156))
		_ = __local_var_86_158
		var __t161 gopurs_runtime.Value
		if (result_85_157) != (true) {
			__t161 = gopurs_runtime.Apply(__local_var_86_158, gopurs_runtime.Value{})
		} else {
			__t161 = Get_Data_Unit_unit()
		}
		_unused21_87_160 := __t161
		_ = _unused21_87_160
		__ffi_effect_arg_163 := message_84_156
		__ffi_effect_arg_164 := result_85_157
		_unused124_87_159 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_163, __ffi_effect_arg_164)
		_ = _unused124_87_159
		__local_var_88_165 := Call_Main_runRecursiveBinding(int64(0), seed_5_5.IntVal)
		message_89_166 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_88_165))
		result_90_167 := (__local_var_88_165) == (seed_5_5.IntVal)
		_ = result_90_167
		__local_var_91_168 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_89_166))
		_ = __local_var_91_168
		var __t171 gopurs_runtime.Value
		if (result_90_167) != (true) {
			__t171 = gopurs_runtime.Apply(__local_var_91_168, gopurs_runtime.Value{})
		} else {
			__t171 = Get_Data_Unit_unit()
		}
		_unused21_92_170 := __t171
		_ = _unused21_92_170
		__ffi_effect_arg_173 := message_89_166
		__ffi_effect_arg_174 := result_90_167
		_unused129_92_169 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_173, __ffi_effect_arg_174)
		_ = _unused129_92_169
		__local_var_93_175 := Call_Main_runRecursiveBinding(int64(3), seed_5_5.IntVal)
		message_94_176 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(16)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_93_175))
		result_95_177 := (__local_var_93_175) == (int64(16))
		_ = result_95_177
		__local_var_96_178 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_94_176))
		_ = __local_var_96_178
		var __t181 gopurs_runtime.Value
		if (result_95_177) != (true) {
			__t181 = gopurs_runtime.Apply(__local_var_96_178, gopurs_runtime.Value{})
		} else {
			__t181 = Get_Data_Unit_unit()
		}
		_unused21_97_180 := __t181
		_ = _unused21_97_180
		__ffi_effect_arg_183 := message_94_176
		__ffi_effect_arg_184 := result_95_177
		_unused134_97_179 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_183, __ffi_effect_arg_184)
		_ = _unused134_97_179
		__local_var_98_185 := gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(3000))
		__local_var_99_186 := Call_Main_runRecursiveBinding(depth_4_3.IntVal, seed_5_5.IntVal)
		message_100_187 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_98_185), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_99_186))
		result_101_188 := (__local_var_99_186) == (__local_var_98_185)
		_ = result_101_188
		__local_var_102_189 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_100_187))
		_ = __local_var_102_189
		var __t192 gopurs_runtime.Value
		if (result_101_188) != (true) {
			__t192 = gopurs_runtime.Apply(__local_var_102_189, gopurs_runtime.Value{})
		} else {
			__t192 = Get_Data_Unit_unit()
		}
		_unused21_103_191 := __t192
		_ = _unused21_103_191
		__ffi_effect_arg_194 := message_100_187
		__ffi_effect_arg_195 := result_101_188
		_unused140_103_190 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_194, __ffi_effect_arg_195)
		_ = _unused140_103_190
		__local_var_104_196 := func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(int64(2), seed_5_5.IntVal)
		__local_var_105_197 := Call_Main_runRecursiveBody(int64(0), seed_5_5.IntVal)
		message_106_198 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_104_196), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_105_197))
		result_107_199 := (__local_var_105_197) == (__local_var_104_196)
		_ = result_107_199
		__local_var_108_200 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_106_198))
		_ = __local_var_108_200
		var __t203 gopurs_runtime.Value
		if (result_107_199) != (true) {
			__t203 = gopurs_runtime.Apply(__local_var_108_200, gopurs_runtime.Value{})
		} else {
			__t203 = Get_Data_Unit_unit()
		}
		_unused21_109_202 := __t203
		_ = _unused21_109_202
		__ffi_effect_arg_205 := message_106_198
		__ffi_effect_arg_206 := result_107_199
		_unused146_109_201 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_205, __ffi_effect_arg_206)
		_ = _unused146_109_201
		__local_var_110_207 := Call_Main_runRecursiveBody(int64(3), seed_5_5.IntVal)
		message_111_208 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(23)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_110_207))
		result_112_209 := (__local_var_110_207) == (int64(23))
		_ = result_112_209
		__local_var_113_210 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_111_208))
		_ = __local_var_113_210
		var __t213 gopurs_runtime.Value
		if (result_112_209) != (true) {
			__t213 = gopurs_runtime.Apply(__local_var_113_210, gopurs_runtime.Value{})
		} else {
			__t213 = Get_Data_Unit_unit()
		}
		_unused21_114_212 := __t213
		_ = _unused21_114_212
		__ffi_effect_arg_215 := message_111_208
		__ffi_effect_arg_216 := result_112_209
		_unused151_114_211 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_215, __ffi_effect_arg_216)
		_ = _unused151_114_211
		__local_var_115_217 := gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(int64(2), seed_5_5.IntVal), int64(3000))
		__local_var_116_218 := Call_Main_runRecursiveBody(depth_4_3.IntVal, seed_5_5.IntVal)
		message_117_219 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_115_217), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_116_218))
		result_118_220 := (__local_var_116_218) == (__local_var_115_217)
		_ = result_118_220
		__local_var_119_221 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_117_219))
		_ = __local_var_119_221
		var __t224 gopurs_runtime.Value
		if (result_118_220) != (true) {
			__t224 = gopurs_runtime.Apply(__local_var_119_221, gopurs_runtime.Value{})
		} else {
			__t224 = Get_Data_Unit_unit()
		}
		_unused21_120_223 := __t224
		_ = _unused21_120_223
		__ffi_effect_arg_226 := message_117_219
		__ffi_effect_arg_227 := result_118_220
		_unused158_120_222 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_226, __ffi_effect_arg_227)
		_ = _unused158_120_222
		calls_121_228 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending_122_229 := Call_Main_scheduleEffects(int64(3), gopurs_runtime.Func(func(_unused164_122 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_231 := calls_121_228
				refMod_st_231 := gopurs_runtime.AsEffectRef(refMod_ref_231)
				refMod_st_231.Mu.Lock()
				refMod_cur_231 := refMod_st_231.Val
				refMod_st_231.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(refMod_cur_231.IntVal, int64(1)))
				refMod_val_231 := gopurs_runtime.Value{}
				_ = refMod_val_231
				refMod_st_231.Mu.Unlock()
				return seed_5_5
			})
		}))
		_ = pending_122_229
		refRd_st_233 := gopurs_runtime.AsEffectRef(calls_121_228)
		refRd_st_233.Mu.Lock()
		refRd_val_233 := refRd_st_233.Val
		refRd_st_233.Mu.Unlock()
		before_123_232 := refRd_val_233
		message_124_234 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(before_123_232.IntVal))
		result_125_235 := (before_123_232.IntVal) == (int64(0))
		_ = result_125_235
		__local_var_126_236 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_124_234))
		_ = __local_var_126_236
		var __t239 gopurs_runtime.Value
		if (result_125_235) != (true) {
			__t239 = gopurs_runtime.Apply(__local_var_126_236, gopurs_runtime.Value{})
		} else {
			__t239 = Get_Data_Unit_unit()
		}
		_unused21_127_238 := __t239
		_ = _unused21_127_238
		__ffi_effect_arg_241 := message_124_234
		__ffi_effect_arg_242 := result_125_235
		_unused181_127_237 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_241, __ffi_effect_arg_242)
		_ = _unused181_127_237
		first_128_243 := gopurs_runtime.Apply2(pending_122_229, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		second_129_244 := gopurs_runtime.Apply2(pending_122_229, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		_ = second_129_244
		refRd_st_246 := gopurs_runtime.AsEffectRef(calls_121_228)
		refRd_st_246.Mu.Lock()
		refRd_val_246 := refRd_st_246.Val
		refRd_st_246.Mu.Unlock()
		after_130_245 := refRd_val_246
		_ = after_130_245
		message_131_247 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_128_243.IntVal))
		result_132_248 := (first_128_243.IntVal) == (int64(10))
		_ = result_132_248
		__local_var_133_249 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_131_247))
		_ = __local_var_133_249
		var __t252 gopurs_runtime.Value
		if (result_132_248) != (true) {
			__t252 = gopurs_runtime.Apply(__local_var_133_249, gopurs_runtime.Value{})
		} else {
			__t252 = Get_Data_Unit_unit()
		}
		_unused21_134_251 := __t252
		_ = _unused21_134_251
		__ffi_effect_arg_254 := message_131_247
		__ffi_effect_arg_255 := result_132_248
		_unused196_134_250 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_254, __ffi_effect_arg_255)
		_ = _unused196_134_250
		message_135_256 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(second_129_244.IntVal))
		result_136_257 := (second_129_244.IntVal) == (int64(10))
		_ = result_136_257
		__local_var_137_258 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_135_256))
		_ = __local_var_137_258
		var __t261 gopurs_runtime.Value
		if (result_136_257) != (true) {
			__t261 = gopurs_runtime.Apply(__local_var_137_258, gopurs_runtime.Value{})
		} else {
			__t261 = Get_Data_Unit_unit()
		}
		_unused21_138_260 := __t261
		_ = _unused21_138_260
		__ffi_effect_arg_263 := message_135_256
		__ffi_effect_arg_264 := result_136_257
		_unused201_138_259 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_263, __ffi_effect_arg_264)
		_ = _unused201_138_259
		message_139_265 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(after_130_245.IntVal))
		result_140_266 := (after_130_245.IntVal) == (int64(2))
		_ = result_140_266
		__local_var_141_267 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_139_265))
		_ = __local_var_141_267
		var __t270 gopurs_runtime.Value
		if (result_140_266) != (true) {
			__t270 = gopurs_runtime.Apply(__local_var_141_267, gopurs_runtime.Value{})
		} else {
			__t270 = Get_Data_Unit_unit()
		}
		_unused21_142_269 := __t270
		_ = _unused21_142_269
		__ffi_effect_arg_272 := message_139_265
		__ffi_effect_arg_273 := result_140_266
		_unused206_142_268 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_272, __ffi_effect_arg_273)
		_ = _unused206_142_268
		__ffi_effect_arg_275 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_275)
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

func Call_Main_runAdds(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return Call_Main_suspendAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
}

func Call_Main_checkAdds(depth_0 int64, seed_1 int64, step_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
				_dollar_clause1_1_loop = gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
				}(int64(2), _dollar_clause1_1), _dollar_clause0_0)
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
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
				}(int64(2), gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal), _dollar_clause0_0))
			})
			continue suspendOrder
		}
	}
}

func Call_Main_runOrder(depth_0 int64, seed_1 int64) int64 {
	return Call_Main_suspendOrder__gopurs_strict_thunk_0(depth_0, seed_1)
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

func Call_Main_runVary(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return Call_Main_suspendVary__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
}

//go:noinline
func Call_Main___gopurs_cold_affine_suspendClash_prime___gopurs_strict_thunk_1(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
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
	suspendClash_prime___gopurs_strict_thunk_1__i32:
		for {
			if false {
				continue suspendClash_prime___gopurs_strict_thunk_1__i32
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
				continue suspendClash_prime___gopurs_strict_thunk_1__i32
			}
		}
	} else {
	suspendClash_prime___gopurs_strict_thunk_1:
		for {
			if false {
				continue suspendClash_prime___gopurs_strict_thunk_1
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
				continue suspendClash_prime___gopurs_strict_thunk_1
			}
		}
	}
}

func Call_Main_suspendClash_prime___gopurs_strict_thunk_1(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
	if (uint64((_dollar_clause0_0_loop) - (1))) < (2147483647) {
		return int64(int32((uint64(_dollar_clause1_1_loop)) + (uint64(_dollar_clause0_0_loop))))
	}
	return Call_Main___gopurs_cold_affine_suspendClash_prime___gopurs_strict_thunk_1(_dollar_clause0_0_loop, _dollar_clause1_1_loop)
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

func Call_Main_suspendClash_prime___gopurs_strict_thunk_0(x_0 int64) int64 {
	return gopurs_runtime.IntAdd(x_0, int64(100))
}

func Call_Main_runClash(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply2(Get_Main_suspendClash_prime___gopurs_strict_thunk_1(), gopurs_runtime.Int(depth_0), gopurs_runtime.Int(seed_1)).IntVal
}

func Call_Main_keepSuspended(depth_0 int64, seed_1 int64) gopurs_runtime.Value {
	return Call_Main_suspendAdds(depth_0, int64(2), gopurs_runtime.FuncCapInt(Cap1_Main_0, seed_1))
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

func Call_Main_runConditional(depth_0 int64, demand_1 bool) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendConditional(depth_0, demand_1, gopurs_runtime.Func(func(_unused0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Unused seed was forced", 22))
	})), Get_Data_Unit_unit()).IntVal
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
			_dollar_clause1_1_loop = gopurs_runtime.FuncCapInt(Cap1_Main_1, _dollar_clause0_0)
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
		return gopurs_runtime.Apply(Call_Main_suspendOverwrite(gopurs_runtime.IntSub(depth_0, int64(1)), gopurs_runtime.FuncCapInt(Cap1_Main_2, depth_0)), Get_Data_Unit_unit()).IntVal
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

func Call_Main_runConditionalInt(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendConditionalInt(depth_0, gopurs_runtime.FuncCapInt(Cap1_Main_3, seed_1)), Get_Data_Unit_unit()).IntVal
}

func Call_Main_runOverwriteTotal(depth_0 int64, seed_1 int64) int64 {
	{
		if (depth_0) == (int64(0)) {
			return seed_1
		}
	}
	{
		return gopurs_runtime.Apply(Call_Main_suspendOverwrite(gopurs_runtime.IntSub(depth_0, int64(1)), gopurs_runtime.FuncCapInt(Cap1_Main_4, depth_0)), Get_Data_Unit_unit()).IntVal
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

func Call_Main_runTwice(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendTwice(depth_0, gopurs_runtime.FuncCapInt(Cap1_Main_5, seed_1)), Get_Data_Unit_unit()).IntVal
}

func Call_Main___gopurs_localrec_1(__cap_0 int64, __cap_1 int64, n_3 int64) int64 {
	{
		if (n_3) == (int64(0)) {
			return gopurs_runtime.Apply(Call_Main_suspendAdds(__cap_0, int64(2), gopurs_runtime.FuncCapInt(Cap1_Main_6, __cap_1)), Get_Data_Unit_unit()).IntVal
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
	return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_3(seed_1, depth_0), gopurs_runtime.Apply(Call_Main_suspendAdds(depth_0, int64(2), gopurs_runtime.FuncCapInt(Cap1_Main_7, seed_1)), Get_Data_Unit_unit()).IntVal)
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
					__local_var_3_0 := gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit())
					value_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4_1.IntVal, int64(1)))
				})
			})
			continue scheduleEffects
		}
	}
}

func Cap1_Main_0(seed_1 int64, _unused0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}

func Cap1_Main_1(_dollar_clause0_0 int64, _unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(_dollar_clause0_0)
}

func Cap1_Main_2(depth_0 int64, _unused2_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(depth_0)
}

func Cap1_Main_3(seed_1 int64, _unused0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}

func Cap1_Main_4(depth_0 int64, _unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(depth_0)
}

func Cap1_Main_5(seed_1 int64, _unused0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}

func Cap1_Main_6(__cap_1 int64, _unused3_4 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(__cap_1)
}

func Cap1_Main_7(seed_1 int64, _unused7_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}
