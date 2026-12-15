package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_suspendVary__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendVary__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box.IntVal))
	})
}

func Get_Main_suspendVary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendVary(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box)
	})
}

func Get_Main_suspendTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendTwice(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_suspendOverwrite() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendOverwrite(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_suspendOrder__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendOrder__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_suspendOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendOrder(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_suspendConditionalInt() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendConditionalInt(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_suspendConditional() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendConditional(v_0_box.IntVal, (v1_1_box.IntVal) != (0), v2_2_box)
	})
}

func Get_Main_suspendClash_prime___gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendClash_prime___gopurs_strict_thunk_0(x_0_box.IntVal))
	})
}

func Get_Main_suspendClash_prime___gopurs_strict_thunk_1() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendClash_prime___gopurs_strict_thunk_1(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_suspendClash_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendClash_prime_(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_suspendAdds__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendAdds__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box.IntVal))
	})
}

func Get_Main_suspendAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendAdds(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box)
	})
}

func Get_Main_scheduleEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_scheduleEffects(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_runVary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runVary(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal))
	})
}

func Get_Main_runTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runTwice(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runRecursiveBody() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runRecursiveBody(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runRecursiveBinding() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runRecursiveBinding(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runOverwriteTotal() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOverwriteTotal(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runOverwrite() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(depth_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOverwrite(depth_0_box.IntVal))
	})
}

func Get_Main_runOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOrder(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runConditionalInt() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runConditionalInt(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runConditional() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, demand_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runConditional(depth_0_box.IntVal, (demand_1_box.IntVal) != (0)))
	})
}

func Get_Main_runClash() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runClash(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal))
	})
}

func Get_Main_keepSuspended() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_keepSuspended(depth_0_box.IntVal, seed_1_box.IntVal)
	})
}

func Get_Main_checkAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal)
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
		_dollar___unused_7_9 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(0), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_7_9
		_dollar___unused_8_10 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(1), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_8_10
		_dollar___unused_9_11 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(2), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_9_11
		_dollar___unused_10_12 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		_dollar___unused_11_13 := gopurs_runtime.Apply(Call_Main_checkAdds(depth_4_3.IntVal, seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_11_13
		_dollar___unused_12_14 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_12_14
		__local_var_13_15 := Call_Main_suspendOrder__gopurs_strict_thunk_0(int64(0), seed_5_5.IntVal)
		result_14_16 := (__local_var_13_15) == (seed_5_5.IntVal)
		_ = result_14_16
		message_15_17 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_13_15))
		__local_var_16_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_17))
		_ = __local_var_16_18
		var __t21 gopurs_runtime.Value
		if (result_14_16) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_16_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_dollar___unused_17_20 := __t21
		_ = _dollar___unused_17_20
		__ffi_effect_arg_23 := message_15_17
		__ffi_effect_arg_24 := result_14_16
		_dollar___unused_17_19 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_23, __ffi_effect_arg_24)
		_ = _dollar___unused_17_19
		__local_var_18_25 := Call_Main_suspendOrder__gopurs_strict_thunk_0(int64(3), seed_5_5.IntVal)
		result_19_26 := (__local_var_18_25) == (int64(73))
		_ = result_19_26
		message_20_27 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(73)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_18_25))
		__local_var_21_28 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_27))
		_ = __local_var_21_28
		var __t31 gopurs_runtime.Value
		if (result_19_26) != (true) {
			__t31 = gopurs_runtime.Apply(__local_var_21_28, gopurs_runtime.Value{})
		} else {
			__t31 = Get_Data_Unit_unit()
		}
		_dollar___unused_22_30 := __t31
		_ = _dollar___unused_22_30
		__ffi_effect_arg_33 := message_20_27
		__ffi_effect_arg_34 := result_19_26
		_dollar___unused_22_29 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_33, __ffi_effect_arg_34)
		_ = _dollar___unused_22_29
		__local_var_23_35 := Call_Main_suspendVary__gopurs_strict_thunk_0(int64(3), int64(2), seed_5_5.IntVal)
		result_24_36 := (__local_var_23_35) == (int64(30))
		_ = result_24_36
		message_25_37 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(30)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_23_35))
		__local_var_26_38 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_37))
		_ = __local_var_26_38
		var __t41 gopurs_runtime.Value
		if (result_24_36) != (true) {
			__t41 = gopurs_runtime.Apply(__local_var_26_38, gopurs_runtime.Value{})
		} else {
			__t41 = Get_Data_Unit_unit()
		}
		_dollar___unused_27_40 := __t41
		_ = _dollar___unused_27_40
		__ffi_effect_arg_43 := message_25_37
		__ffi_effect_arg_44 := result_24_36
		_dollar___unused_27_39 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_43, __ffi_effect_arg_44)
		_ = _dollar___unused_27_39
		__local_var_28_45 := gopurs_runtime.Apply2(Get_Main_suspendClash_prime___gopurs_strict_thunk_1(), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(seed_5_5.IntVal)).IntVal
		result_29_46 := (__local_var_28_45) == (int64(10))
		_ = result_29_46
		message_30_47 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_28_45))
		__local_var_31_48 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_47))
		_ = __local_var_31_48
		var __t51 gopurs_runtime.Value
		if (result_29_46) != (true) {
			__t51 = gopurs_runtime.Apply(__local_var_31_48, gopurs_runtime.Value{})
		} else {
			__t51 = Get_Data_Unit_unit()
		}
		_dollar___unused_32_50 := __t51
		_ = _dollar___unused_32_50
		__ffi_effect_arg_53 := message_30_47
		__ffi_effect_arg_54 := result_29_46
		_dollar___unused_32_49 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_53, __ffi_effect_arg_54)
		_ = _dollar___unused_32_49
		__local_var_33_55 := gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(100))
		result_34_56 := (__local_var_33_55) == (int64(107))
		_ = result_34_56
		message_35_57 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(107)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_33_55))
		__local_var_36_58 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_57))
		_ = __local_var_36_58
		var __t61 gopurs_runtime.Value
		if (result_34_56) != (true) {
			__t61 = gopurs_runtime.Apply(__local_var_36_58, gopurs_runtime.Value{})
		} else {
			__t61 = Get_Data_Unit_unit()
		}
		_dollar___unused_37_60 := __t61
		_ = _dollar___unused_37_60
		__ffi_effect_arg_63 := message_35_57
		__ffi_effect_arg_64 := result_34_56
		_dollar___unused_37_59 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_63, __ffi_effect_arg_64)
		_ = _dollar___unused_37_59
		escaped__3314126478_38_65 := Call_Main_suspendAdds(int64(7), int64(2), gopurs_runtime.Func(func(v_38 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		}))
		__local_var_39_66 := gopurs_runtime.IntAdd(gopurs_runtime.Apply(escaped__3314126478_38_65, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(escaped__3314126478_38_65, Get_Data_Unit_unit()).IntVal)
		result_40_67 := (__local_var_39_66) == (int64(42))
		_ = result_40_67
		message_41_68 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_39_66))
		__local_var_42_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_68))
		_ = __local_var_42_69
		var __t72 gopurs_runtime.Value
		if (result_40_67) != (true) {
			__t72 = gopurs_runtime.Apply(__local_var_42_69, gopurs_runtime.Value{})
		} else {
			__t72 = Get_Data_Unit_unit()
		}
		_dollar___unused_43_71 := __t72
		_ = _dollar___unused_43_71
		__ffi_effect_arg_74 := message_41_68
		__ffi_effect_arg_75 := result_40_67
		_dollar___unused_43_70 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_74, __ffi_effect_arg_75)
		_ = _dollar___unused_43_70
		__local_var_44_76 := gopurs_runtime.Apply(Call_Main_suspendConditional(int64(3), false, gopurs_runtime.Func(func(v_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Unused seed was forced", 22))
		})), Get_Data_Unit_unit()).IntVal
		result_45_77 := (__local_var_44_76) == (int64(1))
		_ = result_45_77
		message_46_78 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_44_76))
		__local_var_47_79 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_46_78))
		_ = __local_var_47_79
		var __t82 gopurs_runtime.Value
		if (result_45_77) != (true) {
			__t82 = gopurs_runtime.Apply(__local_var_47_79, gopurs_runtime.Value{})
		} else {
			__t82 = Get_Data_Unit_unit()
		}
		_dollar___unused_48_81 := __t82
		_ = _dollar___unused_48_81
		__ffi_effect_arg_84 := message_46_78
		__ffi_effect_arg_85 := result_45_77
		_dollar___unused_48_80 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_84, __ffi_effect_arg_85)
		_ = _dollar___unused_48_80
		__local_var_49_86 := Call_Main_runOverwrite(int64(3))
		result_50_87 := (__local_var_49_86) == (int64(1))
		_ = result_50_87
		message_51_88 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_49_86))
		__local_var_52_89 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_88))
		_ = __local_var_52_89
		var __t92 gopurs_runtime.Value
		if (result_50_87) != (true) {
			__t92 = gopurs_runtime.Apply(__local_var_52_89, gopurs_runtime.Value{})
		} else {
			__t92 = Get_Data_Unit_unit()
		}
		_dollar___unused_53_91 := __t92
		_ = _dollar___unused_53_91
		__ffi_effect_arg_94 := message_51_88
		__ffi_effect_arg_95 := result_50_87
		_dollar___unused_53_90 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_94, __ffi_effect_arg_95)
		_ = _dollar___unused_53_90
		__local_var_54_96 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(0), gopurs_runtime.Func(func(v_54 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		result_55_97 := (__local_var_54_96) == (seed_5_5.IntVal)
		_ = result_55_97
		message_56_98 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_54_96))
		__local_var_57_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_98))
		_ = __local_var_57_99
		var __t102 gopurs_runtime.Value
		if (result_55_97) != (true) {
			__t102 = gopurs_runtime.Apply(__local_var_57_99, gopurs_runtime.Value{})
		} else {
			__t102 = Get_Data_Unit_unit()
		}
		_dollar___unused_58_101 := __t102
		_ = _dollar___unused_58_101
		__ffi_effect_arg_104 := message_56_98
		__ffi_effect_arg_105 := result_55_97
		_dollar___unused_58_100 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
		_ = _dollar___unused_58_100
		__local_var_59_106 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(1), gopurs_runtime.Func(func(v_59 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		result_60_107 := (__local_var_59_106) == (int64(8))
		_ = result_60_107
		message_61_108 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_59_106))
		__local_var_62_109 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_108))
		_ = __local_var_62_109
		var __t112 gopurs_runtime.Value
		if (result_60_107) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_62_109, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_dollar___unused_63_111 := __t112
		_ = _dollar___unused_63_111
		__ffi_effect_arg_114 := message_61_108
		__ffi_effect_arg_115 := result_60_107
		_dollar___unused_63_110 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
		_ = _dollar___unused_63_110
		__local_var_64_116 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(3), gopurs_runtime.Func(func(v_64 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		result_65_117 := (__local_var_64_116) == (int64(3))
		_ = result_65_117
		message_66_118 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(3)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_64_116))
		__local_var_67_119 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_118))
		_ = __local_var_67_119
		var __t122 gopurs_runtime.Value
		if (result_65_117) != (true) {
			__t122 = gopurs_runtime.Apply(__local_var_67_119, gopurs_runtime.Value{})
		} else {
			__t122 = Get_Data_Unit_unit()
		}
		_dollar___unused_68_121 := __t122
		_ = _dollar___unused_68_121
		__ffi_effect_arg_124 := message_66_118
		__ffi_effect_arg_125 := result_65_117
		_dollar___unused_68_120 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_124, __ffi_effect_arg_125)
		_ = _dollar___unused_68_120
		result_69_126 := (seed_5_5.IntVal) == (seed_5_5.IntVal)
		_ = result_69_126
		message_70_127 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(seed_5_5.IntVal))
		__local_var_71_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_127))
		_ = __local_var_71_128
		var __t131 gopurs_runtime.Value
		if (result_69_126) != (true) {
			__t131 = gopurs_runtime.Apply(__local_var_71_128, gopurs_runtime.Value{})
		} else {
			__t131 = Get_Data_Unit_unit()
		}
		_dollar___unused_72_130 := __t131
		_ = _dollar___unused_72_130
		__ffi_effect_arg_133 := message_70_127
		__ffi_effect_arg_134 := result_69_126
		_dollar___unused_72_129 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_133, __ffi_effect_arg_134)
		_ = _dollar___unused_72_129
		__local_var_73_135 := gopurs_runtime.Apply(Call_Main_suspendOverwrite(int64(1), gopurs_runtime.Func(func(v2_73 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(2))
		})), Get_Data_Unit_unit()).IntVal
		result_74_136 := (__local_var_73_135) == (int64(1))
		_ = result_74_136
		message_75_137 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_73_135))
		__local_var_76_138 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_137))
		_ = __local_var_76_138
		var __t141 gopurs_runtime.Value
		if (result_74_136) != (true) {
			__t141 = gopurs_runtime.Apply(__local_var_76_138, gopurs_runtime.Value{})
		} else {
			__t141 = Get_Data_Unit_unit()
		}
		_dollar___unused_77_140 := __t141
		_ = _dollar___unused_77_140
		__ffi_effect_arg_143 := message_75_137
		__ffi_effect_arg_144 := result_74_136
		_dollar___unused_77_139 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_143, __ffi_effect_arg_144)
		_ = _dollar___unused_77_139
		__local_var_78_145 := gopurs_runtime.Apply(Call_Main_suspendTwice(int64(0), gopurs_runtime.Func(func(v_78 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		result_79_146 := (__local_var_78_145) == (seed_5_5.IntVal)
		_ = result_79_146
		message_80_147 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_78_145))
		__local_var_81_148 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_80_147))
		_ = __local_var_81_148
		var __t151 gopurs_runtime.Value
		if (result_79_146) != (true) {
			__t151 = gopurs_runtime.Apply(__local_var_81_148, gopurs_runtime.Value{})
		} else {
			__t151 = Get_Data_Unit_unit()
		}
		_dollar___unused_82_150 := __t151
		_ = _dollar___unused_82_150
		__ffi_effect_arg_153 := message_80_147
		__ffi_effect_arg_154 := result_79_146
		_dollar___unused_82_149 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_153, __ffi_effect_arg_154)
		_ = _dollar___unused_82_149
		__local_var_83_155 := gopurs_runtime.Apply(Call_Main_suspendTwice(int64(3), gopurs_runtime.Func(func(v_83 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		result_84_156 := (__local_var_83_155) == (int64(56))
		_ = result_84_156
		message_85_157 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(56)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_83_155))
		__local_var_86_158 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_85_157))
		_ = __local_var_86_158
		var __t161 gopurs_runtime.Value
		if (result_84_156) != (true) {
			__t161 = gopurs_runtime.Apply(__local_var_86_158, gopurs_runtime.Value{})
		} else {
			__t161 = Get_Data_Unit_unit()
		}
		_dollar___unused_87_160 := __t161
		_ = _dollar___unused_87_160
		__ffi_effect_arg_163 := message_85_157
		__ffi_effect_arg_164 := result_84_156
		_dollar___unused_87_159 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_163, __ffi_effect_arg_164)
		_ = _dollar___unused_87_159
		__local_var_88_165 := Call_Main_runRecursiveBinding(int64(0), seed_5_5.IntVal)
		result_89_166 := (__local_var_88_165) == (seed_5_5.IntVal)
		_ = result_89_166
		message_90_167 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_88_165))
		__local_var_91_168 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_90_167))
		_ = __local_var_91_168
		var __t171 gopurs_runtime.Value
		if (result_89_166) != (true) {
			__t171 = gopurs_runtime.Apply(__local_var_91_168, gopurs_runtime.Value{})
		} else {
			__t171 = Get_Data_Unit_unit()
		}
		_dollar___unused_92_170 := __t171
		_ = _dollar___unused_92_170
		__ffi_effect_arg_173 := message_90_167
		__ffi_effect_arg_174 := result_89_166
		_dollar___unused_92_169 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_173, __ffi_effect_arg_174)
		_ = _dollar___unused_92_169
		__local_var_93_175 := Call_Main_runRecursiveBinding(int64(3), seed_5_5.IntVal)
		result_94_176 := (__local_var_93_175) == (int64(16))
		_ = result_94_176
		message_95_177 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(16)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_93_175))
		__local_var_96_178 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_95_177))
		_ = __local_var_96_178
		var __t181 gopurs_runtime.Value
		if (result_94_176) != (true) {
			__t181 = gopurs_runtime.Apply(__local_var_96_178, gopurs_runtime.Value{})
		} else {
			__t181 = Get_Data_Unit_unit()
		}
		_dollar___unused_97_180 := __t181
		_ = _dollar___unused_97_180
		__ffi_effect_arg_183 := message_95_177
		__ffi_effect_arg_184 := result_94_176
		_dollar___unused_97_179 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_183, __ffi_effect_arg_184)
		_ = _dollar___unused_97_179
		__local_var_98_185 := gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(3000))
		__local_var_99_186 := Call_Main_runRecursiveBinding(depth_4_3.IntVal, seed_5_5.IntVal)
		result_100_187 := (__local_var_99_186) == (__local_var_98_185)
		_ = result_100_187
		message_101_188 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_98_185), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_99_186))
		__local_var_102_189 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_101_188))
		_ = __local_var_102_189
		var __t192 gopurs_runtime.Value
		if (result_100_187) != (true) {
			__t192 = gopurs_runtime.Apply(__local_var_102_189, gopurs_runtime.Value{})
		} else {
			__t192 = Get_Data_Unit_unit()
		}
		_dollar___unused_103_191 := __t192
		_ = _dollar___unused_103_191
		__ffi_effect_arg_194 := message_101_188
		__ffi_effect_arg_195 := result_100_187
		_dollar___unused_103_190 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_194, __ffi_effect_arg_195)
		_ = _dollar___unused_103_190
		__local_var_104_196 := func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(int64(2), seed_5_5.IntVal)
		__local_var_105_197 := Call_Main_runRecursiveBody(int64(0), seed_5_5.IntVal)
		result_106_198 := (__local_var_105_197) == (__local_var_104_196)
		_ = result_106_198
		message_107_199 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_104_196), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_105_197))
		__local_var_108_200 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_107_199))
		_ = __local_var_108_200
		var __t203 gopurs_runtime.Value
		if (result_106_198) != (true) {
			__t203 = gopurs_runtime.Apply(__local_var_108_200, gopurs_runtime.Value{})
		} else {
			__t203 = Get_Data_Unit_unit()
		}
		_dollar___unused_109_202 := __t203
		_ = _dollar___unused_109_202
		__ffi_effect_arg_205 := message_107_199
		__ffi_effect_arg_206 := result_106_198
		_dollar___unused_109_201 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_205, __ffi_effect_arg_206)
		_ = _dollar___unused_109_201
		__local_var_110_207 := Call_Main_runRecursiveBody(int64(3), seed_5_5.IntVal)
		result_111_208 := (__local_var_110_207) == (int64(23))
		_ = result_111_208
		message_112_209 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(23)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_110_207))
		__local_var_113_210 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_112_209))
		_ = __local_var_113_210
		var __t213 gopurs_runtime.Value
		if (result_111_208) != (true) {
			__t213 = gopurs_runtime.Apply(__local_var_113_210, gopurs_runtime.Value{})
		} else {
			__t213 = Get_Data_Unit_unit()
		}
		_dollar___unused_114_212 := __t213
		_ = _dollar___unused_114_212
		__ffi_effect_arg_215 := message_112_209
		__ffi_effect_arg_216 := result_111_208
		_dollar___unused_114_211 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_215, __ffi_effect_arg_216)
		_ = _dollar___unused_114_211
		__local_var_115_217 := gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(int64(2), seed_5_5.IntVal), int64(3000))
		__local_var_116_218 := Call_Main_runRecursiveBody(depth_4_3.IntVal, seed_5_5.IntVal)
		result_117_219 := (__local_var_116_218) == (__local_var_115_217)
		_ = result_117_219
		message_118_220 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_115_217), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_116_218))
		__local_var_119_221 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_118_220))
		_ = __local_var_119_221
		var __t224 gopurs_runtime.Value
		if (result_117_219) != (true) {
			__t224 = gopurs_runtime.Apply(__local_var_119_221, gopurs_runtime.Value{})
		} else {
			__t224 = Get_Data_Unit_unit()
		}
		_dollar___unused_120_223 := __t224
		_ = _dollar___unused_120_223
		__ffi_effect_arg_226 := message_118_220
		__ffi_effect_arg_227 := result_117_219
		_dollar___unused_120_222 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_226, __ffi_effect_arg_227)
		_ = _dollar___unused_120_222
		calls_121_228 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending__1854579232_122_229 := Call_Main_scheduleEffects(int64(3), gopurs_runtime.Func(func(v_122 gopurs_runtime.Value) gopurs_runtime.Value {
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
		_ = pending__1854579232_122_229
		refRd_st_233 := gopurs_runtime.AsEffectRef(calls_121_228)
		refRd_st_233.Mu.Lock()
		refRd_val_233 := refRd_st_233.Val
		refRd_st_233.Mu.Unlock()
		before_123_232 := refRd_val_233
		result_124_234 := (before_123_232.IntVal) == (int64(0))
		_ = result_124_234
		message_125_235 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(before_123_232.IntVal))
		__local_var_126_236 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_125_235))
		_ = __local_var_126_236
		var __t239 gopurs_runtime.Value
		if (result_124_234) != (true) {
			__t239 = gopurs_runtime.Apply(__local_var_126_236, gopurs_runtime.Value{})
		} else {
			__t239 = Get_Data_Unit_unit()
		}
		_dollar___unused_127_238 := __t239
		_ = _dollar___unused_127_238
		__ffi_effect_arg_241 := message_125_235
		__ffi_effect_arg_242 := result_124_234
		_dollar___unused_127_237 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_241, __ffi_effect_arg_242)
		_ = _dollar___unused_127_237
		first_128_243 := gopurs_runtime.Apply2(pending__1854579232_122_229, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		second_129_244 := gopurs_runtime.Apply2(pending__1854579232_122_229, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		_ = second_129_244
		refRd_st_246 := gopurs_runtime.AsEffectRef(calls_121_228)
		refRd_st_246.Mu.Lock()
		refRd_val_246 := refRd_st_246.Val
		refRd_st_246.Mu.Unlock()
		after_130_245 := refRd_val_246
		_ = after_130_245
		result_131_247 := (first_128_243.IntVal) == (int64(10))
		_ = result_131_247
		message_132_248 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_128_243.IntVal))
		__local_var_133_249 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_132_248))
		_ = __local_var_133_249
		var __t252 gopurs_runtime.Value
		if (result_131_247) != (true) {
			__t252 = gopurs_runtime.Apply(__local_var_133_249, gopurs_runtime.Value{})
		} else {
			__t252 = Get_Data_Unit_unit()
		}
		_dollar___unused_134_251 := __t252
		_ = _dollar___unused_134_251
		__ffi_effect_arg_254 := message_132_248
		__ffi_effect_arg_255 := result_131_247
		_dollar___unused_134_250 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_254, __ffi_effect_arg_255)
		_ = _dollar___unused_134_250
		result_135_256 := (second_129_244.IntVal) == (int64(10))
		_ = result_135_256
		message_136_257 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(second_129_244.IntVal))
		__local_var_137_258 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_136_257))
		_ = __local_var_137_258
		var __t261 gopurs_runtime.Value
		if (result_135_256) != (true) {
			__t261 = gopurs_runtime.Apply(__local_var_137_258, gopurs_runtime.Value{})
		} else {
			__t261 = Get_Data_Unit_unit()
		}
		_dollar___unused_138_260 := __t261
		_ = _dollar___unused_138_260
		__ffi_effect_arg_263 := message_136_257
		__ffi_effect_arg_264 := result_135_256
		_dollar___unused_138_259 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_263, __ffi_effect_arg_264)
		_ = _dollar___unused_138_259
		result_139_265 := (after_130_245.IntVal) == (int64(2))
		_ = result_139_265
		message_140_266 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(after_130_245.IntVal))
		__local_var_141_267 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_140_266))
		_ = __local_var_141_267
		var __t270 gopurs_runtime.Value
		if (result_139_265) != (true) {
			__t270 = gopurs_runtime.Apply(__local_var_141_267, gopurs_runtime.Value{})
		} else {
			__t270 = Get_Data_Unit_unit()
		}
		_dollar___unused_142_269 := __t270
		_ = _dollar___unused_142_269
		__ffi_effect_arg_272 := message_140_266
		__ffi_effect_arg_273 := result_139_265
		_dollar___unused_142_268 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_272, __ffi_effect_arg_273)
		_ = _dollar___unused_142_268
		__ffi_effect_arg_275 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_275)
	})
}

func Call_Main_suspendVary__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if (((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop))))) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		v_0_loop := int32(v_0_loop)
		v1_1_loop := int32(v1_1_loop)
		v2_2_loop := int32(v2_2_loop)
	suspendVary__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue suspendVary__gopurs_strict_thunk_0__i32
			}
			v_0 := v_0_loop
			_ = v_0
			v1_1 := v1_1_loop
			_ = v1_1
			v2_2 := v2_2_loop
			_ = v2_2
			{
				if (v_0) == (int32(0)) {
					return int64(v2_2)
				}
			}
			{
				v_0_loop = (v_0) - (int32(1))
				v1_1_loop = (v1_1) + (v_0)
				v2_2_loop = (v2_2) + (int32(gopurs_runtime.IntMulExact32(int64(v1_1), int64(v_0))))
				continue suspendVary__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	suspendVary__gopurs_strict_thunk_0:
		for {
			if false {
				continue suspendVary__gopurs_strict_thunk_0
			}
			var v_0 int64 = v_0_loop
			_ = v_0
			var v1_1 int64 = v1_1_loop
			_ = v1_1
			var v2_2 int64 = v2_2_loop
			_ = v2_2
			{
				if (v_0) == (int64(0)) {
					return v2_2
				}
			}
			{
				v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
				v1_1_loop = gopurs_runtime.IntAdd(v1_1, v_0)
				v2_2_loop = gopurs_runtime.IntAdd(v2_2, gopurs_runtime.IntMul(v1_1, v_0))
				continue suspendVary__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_suspendVary(v_0_loop int64, v1_1_loop int64, v2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendVary:
	for {
		if false {
			continue suspendVary
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var v2_2 gopurs_runtime.Value = v2_2_loop
		_ = v2_2
		{
			if (v_0) == (int64(0)) {
				return v2_2
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntAdd(v1_1, v_0)
			v2_2_loop = gopurs_runtime.Func(func(v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v2_2, Get_Data_Unit_unit()).IntVal, gopurs_runtime.IntMul(v1_1, v_0)))
			})
			continue suspendVary
		}
	}
}

func Call_Main_suspendTwice(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendTwice:
	for {
		if false {
			continue suspendTwice
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal))
			})
			continue suspendTwice
		}
	}
}

func Call_Main_suspendOverwrite(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendOverwrite:
	for {
		if false {
			continue suspendOverwrite
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.FuncCapInt(Cap1_Main_0, v_0)
			continue suspendOverwrite
		}
	}
}

func Call_Main_suspendOrder__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64) int64 {
	if ((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		v_0_loop := int32(v_0_loop)
		v1_1_loop := int32(v1_1_loop)
	suspendOrder__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue suspendOrder__gopurs_strict_thunk_0__i32
			}
			v_0 := v_0_loop
			_ = v_0
			v1_1 := v1_1_loop
			_ = v1_1
			{
				if (v_0) == (int32(0)) {
					return int64(v1_1)
				}
			}
			{
				v_0_loop = (v_0) - (int32(1))
				v1_1_loop = ((int32(2)) * (v1_1)) + (v_0)
				continue suspendOrder__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	suspendOrder__gopurs_strict_thunk_0:
		for {
			if false {
				continue suspendOrder__gopurs_strict_thunk_0
			}
			var v_0 int64 = v_0_loop
			_ = v_0
			var v1_1 int64 = v1_1_loop
			_ = v1_1
			{
				if (v_0) == (int64(0)) {
					return v1_1
				}
			}
			{
				v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
				v1_1_loop = gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
				}(int64(2), v1_1), v_0)
				continue suspendOrder__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_suspendOrder(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendOrder:
	for {
		if false {
			continue suspendOrder
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
				}(int64(2), gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal), v_0))
			})
			continue suspendOrder
		}
	}
}

func Call_Main_suspendConditionalInt(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendConditionalInt:
	for {
		if false {
			continue suspendConditionalInt
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				{
					if (v_0) == (int64(2)) {
						return gopurs_runtime.Int(v_0)
					}
				}
				{
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal, int64(1)))
				}
			})
			continue suspendConditionalInt
		}
	}
}

func Call_Main_suspendConditional(v_0_loop int64, v1_1_loop bool, v2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendConditional:
	for {
		if false {
			continue suspendConditional
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 bool = v1_1_loop
		_ = v1_1
		var v2_2 gopurs_runtime.Value = v2_2_loop
		_ = v2_2
		{
			if (v_0) == (int64(0)) {
				return v2_2
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = v1_1
			v2_2_loop = gopurs_runtime.Func(func(v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				{
					if v1_1 {
						return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v2_2, Get_Data_Unit_unit()).IntVal, int64(1)))
					}
				}
				{
					return gopurs_runtime.Int(v_0)
				}
			})
			continue suspendConditional
		}
	}
}

func Call_Main_suspendClash_prime___gopurs_strict_thunk_0(x_0 int64) int64 {
	return gopurs_runtime.IntAdd(x_0, int64(100))
}

//go:noinline
func Call_Main___gopurs_cold_affine_suspendClash_prime___gopurs_strict_thunk_1(v_0_loop int64, v1_1_loop int64) int64 {
	if (((v_0_loop) > (int64(0))) && ((v_0_loop) <= (int64(2147483647)))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		if (int64(1)) > (v_0_loop) {
			return v1_1_loop
		}
		scev_cnt := (uint64((v_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(v1_1_loop)) + (scev_cnt)))
	}
	if ((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		v_0_loop := int32(v_0_loop)
		v1_1_loop := int32(v1_1_loop)
	suspendClash_prime___gopurs_strict_thunk_1__i32:
		for {
			if false {
				continue suspendClash_prime___gopurs_strict_thunk_1__i32
			}
			v_0 := v_0_loop
			_ = v_0
			v1_1 := v1_1_loop
			_ = v1_1
			{
				if (v_0) == (int32(0)) {
					return int64(v1_1)
				}
			}
			{
				v_0_loop = (v_0) - (int32(1))
				v1_1_loop = (v1_1) + (int32(1))
				continue suspendClash_prime___gopurs_strict_thunk_1__i32
			}
		}
	} else {
	suspendClash_prime___gopurs_strict_thunk_1:
		for {
			if false {
				continue suspendClash_prime___gopurs_strict_thunk_1
			}
			var v_0 int64 = v_0_loop
			_ = v_0
			var v1_1 int64 = v1_1_loop
			_ = v1_1
			{
				if (v_0) == (int64(0)) {
					return v1_1
				}
			}
			{
				v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
				v1_1_loop = gopurs_runtime.IntAdd(v1_1, int64(1))
				continue suspendClash_prime___gopurs_strict_thunk_1
			}
		}
	}
}

func Call_Main_suspendClash_prime___gopurs_strict_thunk_1(v_0_loop int64, v1_1_loop int64) int64 {
	if (uint64((v_0_loop) - (1))) < (2147483647) {
		return int64(int32((uint64(v1_1_loop)) + (uint64(v_0_loop))))
	}
	return Call_Main___gopurs_cold_affine_suspendClash_prime___gopurs_strict_thunk_1(v_0_loop, v1_1_loop)
}

func Call_Main_suspendClash_prime_(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendClash_prime_:
	for {
		if false {
			continue suspendClash_prime_
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal, int64(1)))
			})
			continue suspendClash_prime_
		}
	}
}

//go:noinline
func Call_Main___gopurs_cold_affine_suspendAdds__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((((v_0_loop) > (int64(0))) && ((v_0_loop) <= (int64(2147483647)))) && ((v2_2_loop) == (int64(int32(v2_2_loop))))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		if (int64(1)) > (v_0_loop) {
			return v2_2_loop
		}
		scev_cnt := (uint64((v_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(v2_2_loop)) + ((scev_cnt) * (uint64(v1_1_loop)))))
	}
	if (((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop))))) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		v_0_loop := int32(v_0_loop)
		v1_1_loop := int32(v1_1_loop)
		v2_2_loop := int32(v2_2_loop)
	suspendAdds__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue suspendAdds__gopurs_strict_thunk_0__i32
			}
			v_0 := v_0_loop
			_ = v_0
			v1_1 := v1_1_loop
			_ = v1_1
			v2_2 := v2_2_loop
			_ = v2_2
			{
				if (v_0) == (int32(0)) {
					return int64(v2_2)
				}
			}
			{
				v_0_loop = (v_0) - (int32(1))
				v1_1_loop = v1_1
				v2_2_loop = (v2_2) + (v1_1)
				continue suspendAdds__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	suspendAdds__gopurs_strict_thunk_0:
		for {
			if false {
				continue suspendAdds__gopurs_strict_thunk_0
			}
			var v_0 int64 = v_0_loop
			_ = v_0
			var v1_1 int64 = v1_1_loop
			_ = v1_1
			var v2_2 int64 = v2_2_loop
			_ = v2_2
			{
				if (v_0) == (int64(0)) {
					return v2_2
				}
			}
			{
				v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
				v1_1_loop = v1_1
				v2_2_loop = gopurs_runtime.IntAdd(v2_2, v1_1)
				continue suspendAdds__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_suspendAdds__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((uint64((v_0_loop) - (1))) < (2147483647)) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		return int64(int32((uint64(v2_2_loop)) + ((uint64(v_0_loop)) * (uint64(v1_1_loop)))))
	}
	return Call_Main___gopurs_cold_affine_suspendAdds__gopurs_strict_thunk_0(v_0_loop, v1_1_loop, v2_2_loop)
}

func Call_Main_suspendAdds(v_0_loop int64, v1_1_loop int64, v2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendAdds:
	for {
		if false {
			continue suspendAdds
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var v2_2 gopurs_runtime.Value = v2_2_loop
		_ = v2_2
		{
			if (v_0) == (int64(0)) {
				return v2_2
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = v1_1
			v2_2_loop = gopurs_runtime.Func(func(v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v2_2, Get_Data_Unit_unit()).IntVal, v1_1))
			})
			continue suspendAdds
		}
	}
}

func Call_Main_scheduleEffects(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
scheduleEffects:
	for {
		if false {
			continue scheduleEffects
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					__local_var_3_0 := gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit())
					value_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4_1.IntVal, int64(1)))
				})
			})
			continue scheduleEffects
		}
	}
}

func Call_Main_runVary(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return Call_Main_suspendVary__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
}

func Call_Main_runTwice(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendTwice(depth_0, gopurs_runtime.FuncCapInt(Cap1_Main_1, seed_1)), Get_Data_Unit_unit()).IntVal
}

func Call_Main___gopurs_localrec_1(__cap_0 int64, n_3 int64) int64 {
	{
		if (n_3) == (int64(0)) {
			return __cap_0
		}
	}
	{
		return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_1(__cap_0, gopurs_runtime.IntSub(n_3, int64(1))), int64(1))
	}
}

func Call_Main_runRecursiveBody(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_1(seed_1, depth_0), gopurs_runtime.Apply(Call_Main_suspendAdds(depth_0, int64(2), gopurs_runtime.FuncCapInt(Cap1_Main_2, seed_1)), Get_Data_Unit_unit()).IntVal)
}

func Call_Main___gopurs_localrec_3(__cap_0 int64, __cap_1 int64, n_3 int64) int64 {
	{
		if (n_3) == (int64(0)) {
			return gopurs_runtime.Apply(Call_Main_suspendAdds(__cap_0, int64(2), gopurs_runtime.FuncCapInt(Cap1_Main_3, __cap_1)), Get_Data_Unit_unit()).IntVal
		}
	}
	{
		return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_3(__cap_0, __cap_1, gopurs_runtime.IntSub(n_3, int64(1))), int64(1))
	}
}

func Call_Main_runRecursiveBinding(depth_0 int64, seed_1 int64) int64 {
	return Call_Main___gopurs_localrec_3(depth_0, seed_1, depth_0)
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

func Call_Main_runOverwrite(depth_0 int64) int64 {
	{
		if (depth_0) == (int64(0)) {
			return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Discarded seed was forced", 25)).IntVal
		}
	}
	{
		return gopurs_runtime.Apply(Call_Main_suspendOverwrite(gopurs_runtime.IntSub(depth_0, int64(1)), gopurs_runtime.FuncCapInt(Cap1_Main_5, depth_0)), Get_Data_Unit_unit()).IntVal
	}
}

func Call_Main_runOrder(depth_0 int64, seed_1 int64) int64 {
	return Call_Main_suspendOrder__gopurs_strict_thunk_0(depth_0, seed_1)
}

func Call_Main_runConditionalInt(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendConditionalInt(depth_0, gopurs_runtime.FuncCapInt(Cap1_Main_6, seed_1)), Get_Data_Unit_unit()).IntVal
}

func Call_Main_runConditional(depth_0 int64, demand_1 bool) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendConditional(depth_0, demand_1, gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Unused seed was forced", 22))
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_runClash(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply2(Get_Main_suspendClash_prime___gopurs_strict_thunk_1(), gopurs_runtime.Int(depth_0), gopurs_runtime.Int(seed_1)).IntVal
}

func Call_Main_runAdds(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return Call_Main_suspendAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
}

func Call_Main_keepSuspended(depth_0 int64, seed_1 int64) gopurs_runtime.Value {
	return Call_Main_suspendAdds(depth_0, int64(2), gopurs_runtime.FuncCapInt(Cap1_Main_7, seed_1))
}

func Call_Main_checkAdds(depth_0 int64, seed_1 int64, step_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.IntAdd(seed_1, gopurs_runtime.IntMul(depth_0, step_2))
		__local_var_4_1 := Call_Main_suspendAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
		result_5_2 := (__local_var_4_1) == (__local_var_3_0)
		_ = result_5_2
		message_6_3 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_0), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_1))
		__local_var_7_4 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_3))
		_ = __local_var_7_4
		var __t6 gopurs_runtime.Value
		if (result_5_2) != (true) {
			__t6 = gopurs_runtime.Apply(__local_var_7_4, gopurs_runtime.Value{})
		} else {
			__t6 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_5 := __t6
		_ = _dollar___unused_9_5
		__ffi_effect_arg_8 := message_6_3
		__ffi_effect_arg_9 := result_5_2
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_9)
	})
}

func Cap1_Main_0(v_0 int64, v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(v_0)
}

func Cap1_Main_1(seed_1 int64, v_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}

func Cap1_Main_2(seed_1 int64, v_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}

func Cap1_Main_3(__cap_1 int64, v_4 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(__cap_1)
}

func Cap1_Main_4(depth_0 int64, v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(depth_0)
}

func Cap1_Main_5(depth_0 int64, v2_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(depth_0)
}

func Cap1_Main_6(seed_1 int64, v_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}

func Cap1_Main_7(seed_1 int64, v_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}
