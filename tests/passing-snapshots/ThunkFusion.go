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
		_dollar___unused_17_19 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_15_17), gopurs_runtime.Bool(result_14_16), gopurs_runtime.Value{})
		_ = _dollar___unused_17_19
		__local_var_18_22 := Call_Main_suspendOrder__gopurs_strict_thunk_0(int64(3), seed_5_5.IntVal)
		result_19_23 := (__local_var_18_22) == (int64(73))
		_ = result_19_23
		message_20_24 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(73)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_18_22))
		__local_var_21_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_24))
		_ = __local_var_21_25
		var __t28 gopurs_runtime.Value
		if (result_19_23) != (true) {
			__t28 = gopurs_runtime.Apply(__local_var_21_25, gopurs_runtime.Value{})
		} else {
			__t28 = Get_Data_Unit_unit()
		}
		_dollar___unused_22_27 := __t28
		_ = _dollar___unused_22_27
		_dollar___unused_22_26 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_20_24), gopurs_runtime.Bool(result_19_23), gopurs_runtime.Value{})
		_ = _dollar___unused_22_26
		__local_var_23_29 := Call_Main_suspendVary__gopurs_strict_thunk_0(int64(3), int64(2), seed_5_5.IntVal)
		result_24_30 := (__local_var_23_29) == (int64(30))
		_ = result_24_30
		message_25_31 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(30)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_23_29))
		__local_var_26_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_31))
		_ = __local_var_26_32
		var __t35 gopurs_runtime.Value
		if (result_24_30) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_26_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_dollar___unused_27_34 := __t35
		_ = _dollar___unused_27_34
		_dollar___unused_27_33 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_25_31), gopurs_runtime.Bool(result_24_30), gopurs_runtime.Value{})
		_ = _dollar___unused_27_33
		__local_var_28_36 := gopurs_runtime.Apply2(Get_Main_suspendClash_prime___gopurs_strict_thunk_1(), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(seed_5_5.IntVal)).IntVal
		result_29_37 := (__local_var_28_36) == (int64(10))
		_ = result_29_37
		message_30_38 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_28_36))
		__local_var_31_39 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_38))
		_ = __local_var_31_39
		var __t42 gopurs_runtime.Value
		if (result_29_37) != (true) {
			__t42 = gopurs_runtime.Apply(__local_var_31_39, gopurs_runtime.Value{})
		} else {
			__t42 = Get_Data_Unit_unit()
		}
		_dollar___unused_32_41 := __t42
		_ = _dollar___unused_32_41
		_dollar___unused_32_40 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_30_38), gopurs_runtime.Bool(result_29_37), gopurs_runtime.Value{})
		_ = _dollar___unused_32_40
		__local_var_33_43 := gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(100))
		result_34_44 := (__local_var_33_43) == (int64(107))
		_ = result_34_44
		message_35_45 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(107)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_33_43))
		__local_var_36_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_45))
		_ = __local_var_36_46
		var __t49 gopurs_runtime.Value
		if (result_34_44) != (true) {
			__t49 = gopurs_runtime.Apply(__local_var_36_46, gopurs_runtime.Value{})
		} else {
			__t49 = Get_Data_Unit_unit()
		}
		_dollar___unused_37_48 := __t49
		_ = _dollar___unused_37_48
		_dollar___unused_37_47 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_35_45), gopurs_runtime.Bool(result_34_44), gopurs_runtime.Value{})
		_ = _dollar___unused_37_47
		escaped__3314126478_38_50 := Call_Main_suspendAdds(int64(7), int64(2), gopurs_runtime.Func(func(v_38 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		}))
		__local_var_39_51 := gopurs_runtime.IntAdd(gopurs_runtime.Apply(escaped__3314126478_38_50, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(escaped__3314126478_38_50, Get_Data_Unit_unit()).IntVal)
		result_40_52 := (__local_var_39_51) == (int64(42))
		_ = result_40_52
		message_41_53 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_39_51))
		__local_var_42_54 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_53))
		_ = __local_var_42_54
		var __t57 gopurs_runtime.Value
		if (result_40_52) != (true) {
			__t57 = gopurs_runtime.Apply(__local_var_42_54, gopurs_runtime.Value{})
		} else {
			__t57 = Get_Data_Unit_unit()
		}
		_dollar___unused_43_56 := __t57
		_ = _dollar___unused_43_56
		_dollar___unused_43_55 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_41_53), gopurs_runtime.Bool(result_40_52), gopurs_runtime.Value{})
		_ = _dollar___unused_43_55
		__local_var_44_58 := gopurs_runtime.Apply(Call_Main_suspendConditional(int64(3), false, gopurs_runtime.Func(func(v_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Unused seed was forced", 22))
		})), Get_Data_Unit_unit()).IntVal
		result_45_59 := (__local_var_44_58) == (int64(1))
		_ = result_45_59
		message_46_60 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_44_58))
		__local_var_47_61 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_46_60))
		_ = __local_var_47_61
		var __t64 gopurs_runtime.Value
		if (result_45_59) != (true) {
			__t64 = gopurs_runtime.Apply(__local_var_47_61, gopurs_runtime.Value{})
		} else {
			__t64 = Get_Data_Unit_unit()
		}
		_dollar___unused_48_63 := __t64
		_ = _dollar___unused_48_63
		_dollar___unused_48_62 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_46_60), gopurs_runtime.Bool(result_45_59), gopurs_runtime.Value{})
		_ = _dollar___unused_48_62
		__local_var_49_65 := Call_Main_runOverwrite(int64(3))
		result_50_66 := (__local_var_49_65) == (int64(1))
		_ = result_50_66
		message_51_67 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_49_65))
		__local_var_52_68 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_67))
		_ = __local_var_52_68
		var __t71 gopurs_runtime.Value
		if (result_50_66) != (true) {
			__t71 = gopurs_runtime.Apply(__local_var_52_68, gopurs_runtime.Value{})
		} else {
			__t71 = Get_Data_Unit_unit()
		}
		_dollar___unused_53_70 := __t71
		_ = _dollar___unused_53_70
		_dollar___unused_53_69 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_51_67), gopurs_runtime.Bool(result_50_66), gopurs_runtime.Value{})
		_ = _dollar___unused_53_69
		__local_var_54_72 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(0), gopurs_runtime.Func(func(v_54 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		result_55_73 := (__local_var_54_72) == (seed_5_5.IntVal)
		_ = result_55_73
		message_56_74 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_54_72))
		__local_var_57_75 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_74))
		_ = __local_var_57_75
		var __t78 gopurs_runtime.Value
		if (result_55_73) != (true) {
			__t78 = gopurs_runtime.Apply(__local_var_57_75, gopurs_runtime.Value{})
		} else {
			__t78 = Get_Data_Unit_unit()
		}
		_dollar___unused_58_77 := __t78
		_ = _dollar___unused_58_77
		_dollar___unused_58_76 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_56_74), gopurs_runtime.Bool(result_55_73), gopurs_runtime.Value{})
		_ = _dollar___unused_58_76
		__local_var_59_79 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(1), gopurs_runtime.Func(func(v_59 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		result_60_80 := (__local_var_59_79) == (int64(8))
		_ = result_60_80
		message_61_81 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(8)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_59_79))
		__local_var_62_82 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_81))
		_ = __local_var_62_82
		var __t85 gopurs_runtime.Value
		if (result_60_80) != (true) {
			__t85 = gopurs_runtime.Apply(__local_var_62_82, gopurs_runtime.Value{})
		} else {
			__t85 = Get_Data_Unit_unit()
		}
		_dollar___unused_63_84 := __t85
		_ = _dollar___unused_63_84
		_dollar___unused_63_83 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_61_81), gopurs_runtime.Bool(result_60_80), gopurs_runtime.Value{})
		_ = _dollar___unused_63_83
		__local_var_64_86 := gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(3), gopurs_runtime.Func(func(v_64 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		result_65_87 := (__local_var_64_86) == (int64(3))
		_ = result_65_87
		message_66_88 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(3)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_64_86))
		__local_var_67_89 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_88))
		_ = __local_var_67_89
		var __t92 gopurs_runtime.Value
		if (result_65_87) != (true) {
			__t92 = gopurs_runtime.Apply(__local_var_67_89, gopurs_runtime.Value{})
		} else {
			__t92 = Get_Data_Unit_unit()
		}
		_dollar___unused_68_91 := __t92
		_ = _dollar___unused_68_91
		_dollar___unused_68_90 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_66_88), gopurs_runtime.Bool(result_65_87), gopurs_runtime.Value{})
		_ = _dollar___unused_68_90
		result_69_93 := (seed_5_5.IntVal) == (seed_5_5.IntVal)
		_ = result_69_93
		message_70_94 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(seed_5_5.IntVal))
		__local_var_71_95 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_94))
		_ = __local_var_71_95
		var __t98 gopurs_runtime.Value
		if (result_69_93) != (true) {
			__t98 = gopurs_runtime.Apply(__local_var_71_95, gopurs_runtime.Value{})
		} else {
			__t98 = Get_Data_Unit_unit()
		}
		_dollar___unused_72_97 := __t98
		_ = _dollar___unused_72_97
		_dollar___unused_72_96 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_70_94), gopurs_runtime.Bool(result_69_93), gopurs_runtime.Value{})
		_ = _dollar___unused_72_96
		__local_var_73_99 := gopurs_runtime.Apply(Call_Main_suspendOverwrite(int64(1), gopurs_runtime.Func(func(v2_73 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(2))
		})), Get_Data_Unit_unit()).IntVal
		result_74_100 := (__local_var_73_99) == (int64(1))
		_ = result_74_100
		message_75_101 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_73_99))
		__local_var_76_102 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_101))
		_ = __local_var_76_102
		var __t105 gopurs_runtime.Value
		if (result_74_100) != (true) {
			__t105 = gopurs_runtime.Apply(__local_var_76_102, gopurs_runtime.Value{})
		} else {
			__t105 = Get_Data_Unit_unit()
		}
		_dollar___unused_77_104 := __t105
		_ = _dollar___unused_77_104
		_dollar___unused_77_103 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_75_101), gopurs_runtime.Bool(result_74_100), gopurs_runtime.Value{})
		_ = _dollar___unused_77_103
		__local_var_78_106 := gopurs_runtime.Apply(Call_Main_suspendTwice(int64(0), gopurs_runtime.Func(func(v_78 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		result_79_107 := (__local_var_78_106) == (seed_5_5.IntVal)
		_ = result_79_107
		message_80_108 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_78_106))
		__local_var_81_109 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_80_108))
		_ = __local_var_81_109
		var __t112 gopurs_runtime.Value
		if (result_79_107) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_81_109, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_dollar___unused_82_111 := __t112
		_ = _dollar___unused_82_111
		_dollar___unused_82_110 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_80_108), gopurs_runtime.Bool(result_79_107), gopurs_runtime.Value{})
		_ = _dollar___unused_82_110
		__local_var_83_113 := gopurs_runtime.Apply(Call_Main_suspendTwice(int64(3), gopurs_runtime.Func(func(v_83 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal
		result_84_114 := (__local_var_83_113) == (int64(56))
		_ = result_84_114
		message_85_115 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(56)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_83_113))
		__local_var_86_116 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_85_115))
		_ = __local_var_86_116
		var __t119 gopurs_runtime.Value
		if (result_84_114) != (true) {
			__t119 = gopurs_runtime.Apply(__local_var_86_116, gopurs_runtime.Value{})
		} else {
			__t119 = Get_Data_Unit_unit()
		}
		_dollar___unused_87_118 := __t119
		_ = _dollar___unused_87_118
		_dollar___unused_87_117 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_85_115), gopurs_runtime.Bool(result_84_114), gopurs_runtime.Value{})
		_ = _dollar___unused_87_117
		__local_var_88_120 := Call_Main_runRecursiveBinding(int64(0), seed_5_5.IntVal)
		result_89_121 := (__local_var_88_120) == (seed_5_5.IntVal)
		_ = result_89_121
		message_90_122 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_88_120))
		__local_var_91_123 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_90_122))
		_ = __local_var_91_123
		var __t126 gopurs_runtime.Value
		if (result_89_121) != (true) {
			__t126 = gopurs_runtime.Apply(__local_var_91_123, gopurs_runtime.Value{})
		} else {
			__t126 = Get_Data_Unit_unit()
		}
		_dollar___unused_92_125 := __t126
		_ = _dollar___unused_92_125
		_dollar___unused_92_124 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_90_122), gopurs_runtime.Bool(result_89_121), gopurs_runtime.Value{})
		_ = _dollar___unused_92_124
		__local_var_93_127 := Call_Main_runRecursiveBinding(int64(3), seed_5_5.IntVal)
		result_94_128 := (__local_var_93_127) == (int64(16))
		_ = result_94_128
		message_95_129 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(16)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_93_127))
		__local_var_96_130 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_95_129))
		_ = __local_var_96_130
		var __t133 gopurs_runtime.Value
		if (result_94_128) != (true) {
			__t133 = gopurs_runtime.Apply(__local_var_96_130, gopurs_runtime.Value{})
		} else {
			__t133 = Get_Data_Unit_unit()
		}
		_dollar___unused_97_132 := __t133
		_ = _dollar___unused_97_132
		_dollar___unused_97_131 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_95_129), gopurs_runtime.Bool(result_94_128), gopurs_runtime.Value{})
		_ = _dollar___unused_97_131
		__local_var_98_134 := gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(3000))
		__local_var_99_135 := Call_Main_runRecursiveBinding(depth_4_3.IntVal, seed_5_5.IntVal)
		result_100_136 := (__local_var_99_135) == (__local_var_98_134)
		_ = result_100_136
		message_101_137 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_98_134), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_99_135))
		__local_var_102_138 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_101_137))
		_ = __local_var_102_138
		var __t141 gopurs_runtime.Value
		if (result_100_136) != (true) {
			__t141 = gopurs_runtime.Apply(__local_var_102_138, gopurs_runtime.Value{})
		} else {
			__t141 = Get_Data_Unit_unit()
		}
		_dollar___unused_103_140 := __t141
		_ = _dollar___unused_103_140
		_dollar___unused_103_139 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_101_137), gopurs_runtime.Bool(result_100_136), gopurs_runtime.Value{})
		_ = _dollar___unused_103_139
		__local_var_104_142 := func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(int64(2), seed_5_5.IntVal)
		__local_var_105_143 := Call_Main_runRecursiveBody(int64(0), seed_5_5.IntVal)
		result_106_144 := (__local_var_105_143) == (__local_var_104_142)
		_ = result_106_144
		message_107_145 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_104_142), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_105_143))
		__local_var_108_146 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_107_145))
		_ = __local_var_108_146
		var __t149 gopurs_runtime.Value
		if (result_106_144) != (true) {
			__t149 = gopurs_runtime.Apply(__local_var_108_146, gopurs_runtime.Value{})
		} else {
			__t149 = Get_Data_Unit_unit()
		}
		_dollar___unused_109_148 := __t149
		_ = _dollar___unused_109_148
		_dollar___unused_109_147 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_107_145), gopurs_runtime.Bool(result_106_144), gopurs_runtime.Value{})
		_ = _dollar___unused_109_147
		__local_var_110_150 := Call_Main_runRecursiveBody(int64(3), seed_5_5.IntVal)
		result_111_151 := (__local_var_110_150) == (int64(23))
		_ = result_111_151
		message_112_152 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(23)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_110_150))
		__local_var_113_153 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_112_152))
		_ = __local_var_113_153
		var __t156 gopurs_runtime.Value
		if (result_111_151) != (true) {
			__t156 = gopurs_runtime.Apply(__local_var_113_153, gopurs_runtime.Value{})
		} else {
			__t156 = Get_Data_Unit_unit()
		}
		_dollar___unused_114_155 := __t156
		_ = _dollar___unused_114_155
		_dollar___unused_114_154 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_112_152), gopurs_runtime.Bool(result_111_151), gopurs_runtime.Value{})
		_ = _dollar___unused_114_154
		__local_var_115_157 := gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(int64(2), seed_5_5.IntVal), int64(3000))
		__local_var_116_158 := Call_Main_runRecursiveBody(depth_4_3.IntVal, seed_5_5.IntVal)
		result_117_159 := (__local_var_116_158) == (__local_var_115_157)
		_ = result_117_159
		message_118_160 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_115_157), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_116_158))
		__local_var_119_161 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_118_160))
		_ = __local_var_119_161
		var __t164 gopurs_runtime.Value
		if (result_117_159) != (true) {
			__t164 = gopurs_runtime.Apply(__local_var_119_161, gopurs_runtime.Value{})
		} else {
			__t164 = Get_Data_Unit_unit()
		}
		_dollar___unused_120_163 := __t164
		_ = _dollar___unused_120_163
		_dollar___unused_120_162 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_118_160), gopurs_runtime.Bool(result_117_159), gopurs_runtime.Value{})
		_ = _dollar___unused_120_162
		calls_121_165 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending__1854579232_122_166 := Call_Main_scheduleEffects(int64(3), gopurs_runtime.Func(func(v_122 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_168 := calls_121_165
				refMod_st_168 := gopurs_runtime.AsEffectRef(refMod_ref_168)
				refMod_st_168.Mu.Lock()
				refMod_cur_168 := refMod_st_168.Val
				refMod_st_168.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(refMod_cur_168.IntVal, int64(1)))
				refMod_val_168 := gopurs_runtime.Value{}
				_ = refMod_val_168
				refMod_st_168.Mu.Unlock()
				return seed_5_5
			})
		}))
		_ = pending__1854579232_122_166
		refRd_st_170 := gopurs_runtime.AsEffectRef(calls_121_165)
		refRd_st_170.Mu.Lock()
		refRd_val_170 := refRd_st_170.Val
		refRd_st_170.Mu.Unlock()
		before_123_169 := refRd_val_170
		result_124_171 := (before_123_169.IntVal) == (int64(0))
		_ = result_124_171
		message_125_172 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(before_123_169.IntVal))
		__local_var_126_173 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_125_172))
		_ = __local_var_126_173
		var __t176 gopurs_runtime.Value
		if (result_124_171) != (true) {
			__t176 = gopurs_runtime.Apply(__local_var_126_173, gopurs_runtime.Value{})
		} else {
			__t176 = Get_Data_Unit_unit()
		}
		_dollar___unused_127_175 := __t176
		_ = _dollar___unused_127_175
		_dollar___unused_127_174 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_125_172), gopurs_runtime.Bool(result_124_171), gopurs_runtime.Value{})
		_ = _dollar___unused_127_174
		first_128_177 := gopurs_runtime.Apply2(pending__1854579232_122_166, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		second_129_178 := gopurs_runtime.Apply2(pending__1854579232_122_166, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		_ = second_129_178
		refRd_st_180 := gopurs_runtime.AsEffectRef(calls_121_165)
		refRd_st_180.Mu.Lock()
		refRd_val_180 := refRd_st_180.Val
		refRd_st_180.Mu.Unlock()
		after_130_179 := refRd_val_180
		_ = after_130_179
		result_131_181 := (first_128_177.IntVal) == (int64(10))
		_ = result_131_181
		message_132_182 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_128_177.IntVal))
		__local_var_133_183 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_132_182))
		_ = __local_var_133_183
		var __t186 gopurs_runtime.Value
		if (result_131_181) != (true) {
			__t186 = gopurs_runtime.Apply(__local_var_133_183, gopurs_runtime.Value{})
		} else {
			__t186 = Get_Data_Unit_unit()
		}
		_dollar___unused_134_185 := __t186
		_ = _dollar___unused_134_185
		_dollar___unused_134_184 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_132_182), gopurs_runtime.Bool(result_131_181), gopurs_runtime.Value{})
		_ = _dollar___unused_134_184
		result_135_187 := (second_129_178.IntVal) == (int64(10))
		_ = result_135_187
		message_136_188 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(second_129_178.IntVal))
		__local_var_137_189 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_136_188))
		_ = __local_var_137_189
		var __t192 gopurs_runtime.Value
		if (result_135_187) != (true) {
			__t192 = gopurs_runtime.Apply(__local_var_137_189, gopurs_runtime.Value{})
		} else {
			__t192 = Get_Data_Unit_unit()
		}
		_dollar___unused_138_191 := __t192
		_ = _dollar___unused_138_191
		_dollar___unused_138_190 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_136_188), gopurs_runtime.Bool(result_135_187), gopurs_runtime.Value{})
		_ = _dollar___unused_138_190
		result_139_193 := (after_130_179.IntVal) == (int64(2))
		_ = result_139_193
		message_140_194 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(after_130_179.IntVal))
		__local_var_141_195 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_140_194))
		_ = __local_var_141_195
		var __t198 gopurs_runtime.Value
		if (result_139_193) != (true) {
			__t198 = gopurs_runtime.Apply(__local_var_141_195, gopurs_runtime.Value{})
		} else {
			__t198 = Get_Data_Unit_unit()
		}
		_dollar___unused_142_197 := __t198
		_ = _dollar___unused_142_197
		_dollar___unused_142_196 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_140_194), gopurs_runtime.Bool(result_139_193), gopurs_runtime.Value{})
		_ = _dollar___unused_142_196
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_6_3), gopurs_runtime.Bool(result_5_2), gopurs_runtime.Value{})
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
