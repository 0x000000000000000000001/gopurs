package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_Lazy() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Lazy)
}

func Get_Main_Lazy__609131035() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Lazy__609131035)
}

func Get_Main_Lazy__3873826587() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Lazy__3873826587)
}

func Get_Main_force() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_force)
}

func Get_Main_force__421792098() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_force__421792098)
}

func Get_Main_force__3600449186() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_force__3600449186(v_0_box))
	})
}

func Get_Main_go__defer() gopurs_runtime.Value {
	return Get_Main_Lazy()
}

func Get_Main_defer__609131035() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_defer__609131035)
}

func Get_Main_defer__3873826587() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_defer__3873826587)
}

func Get_Main_wrapAdds__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_wrapAdds__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box.IntVal))
	})
}

func Get_Main_wrapAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapAdds(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box)
	})
}

func Get_Main_runAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal))
	})
}

func Get_Main_wrapEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapEffects(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_wrapIncrements__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_wrapIncrements__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_wrapIncrements() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapIncrements(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_keepWrapped() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_keepWrapped(depth_0_box.IntVal, seed_1_box.IntVal)
	})
}

func Get_Main_runIncrements() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runIncrements(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_wrapOrder__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_wrapOrder__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_wrapOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapOrder(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_runOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOrder(depth_0_box.IntVal, seed_1_box.IntVal))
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
		result_8_10 := (__local_var_7_9) == (seed_5_5.IntVal)
		_ = result_8_10
		message_9_11 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_7_9))
		__local_var_10_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_11))
		_ = __local_var_10_12
		var __t15 gopurs_runtime.Value
		if (result_8_10) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_10_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_dollar___unused_11_14 := __t15
		_ = _dollar___unused_11_14
		_dollar___unused_11_13 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_9_11), gopurs_runtime.Bool(result_8_10), gopurs_runtime.Value{})
		_ = _dollar___unused_11_13
		__local_var_12_16 := gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(1))
		__local_var_13_17 := Call_Main_wrapIncrements__gopurs_strict_thunk_0(int64(1), seed_5_5.IntVal)
		result_14_18 := (__local_var_13_17) == (__local_var_12_16)
		_ = result_14_18
		message_15_19 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_12_16), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_13_17))
		__local_var_16_20 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_19))
		_ = __local_var_16_20
		var __t23 gopurs_runtime.Value
		if (result_14_18) != (true) {
			__t23 = gopurs_runtime.Apply(__local_var_16_20, gopurs_runtime.Value{})
		} else {
			__t23 = Get_Data_Unit_unit()
		}
		_dollar___unused_17_22 := __t23
		_ = _dollar___unused_17_22
		_dollar___unused_17_21 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_15_19), gopurs_runtime.Bool(result_14_18), gopurs_runtime.Value{})
		_ = _dollar___unused_17_21
		__local_var_18_24 := gopurs_runtime.IntAdd(seed_5_5.IntVal, depth_4_3.IntVal)
		__local_var_19_25 := Call_Main_wrapIncrements__gopurs_strict_thunk_0(depth_4_3.IntVal, seed_5_5.IntVal)
		result_20_26 := (__local_var_19_25) == (__local_var_18_24)
		_ = result_20_26
		message_21_27 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_18_24), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_19_25))
		__local_var_22_28 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_27))
		_ = __local_var_22_28
		var __t31 gopurs_runtime.Value
		if (result_20_26) != (true) {
			__t31 = gopurs_runtime.Apply(__local_var_22_28, gopurs_runtime.Value{})
		} else {
			__t31 = Get_Data_Unit_unit()
		}
		_dollar___unused_23_30 := __t31
		_ = _dollar___unused_23_30
		_dollar___unused_23_29 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_21_27), gopurs_runtime.Bool(result_20_26), gopurs_runtime.Value{})
		_ = _dollar___unused_23_29
		_dollar___unused_24_32 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(0), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_24_32
		_dollar___unused_25_33 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(1), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_25_33
		_dollar___unused_26_34 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_26_34
		_dollar___unused_27_35 := gopurs_runtime.Apply(Call_Main_checkAdds(depth_4_3.IntVal, seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_27_35
		_dollar___unused_28_36 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_28_36
		__local_var_29_37 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(0), seed_5_5.IntVal)
		result_30_38 := (__local_var_29_37) == (seed_5_5.IntVal)
		_ = result_30_38
		message_31_39 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_29_37))
		__local_var_32_40 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_39))
		_ = __local_var_32_40
		var __t43 gopurs_runtime.Value
		if (result_30_38) != (true) {
			__t43 = gopurs_runtime.Apply(__local_var_32_40, gopurs_runtime.Value{})
		} else {
			__t43 = Get_Data_Unit_unit()
		}
		_dollar___unused_33_42 := __t43
		_ = _dollar___unused_33_42
		_dollar___unused_33_41 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_31_39), gopurs_runtime.Bool(result_30_38), gopurs_runtime.Value{})
		_ = _dollar___unused_33_41
		__local_var_34_44 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(1), seed_5_5.IntVal)
		result_35_45 := (__local_var_34_44) == (int64(15))
		_ = result_35_45
		message_36_46 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_34_44))
		__local_var_37_47 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_46))
		_ = __local_var_37_47
		var __t50 gopurs_runtime.Value
		if (result_35_45) != (true) {
			__t50 = gopurs_runtime.Apply(__local_var_37_47, gopurs_runtime.Value{})
		} else {
			__t50 = Get_Data_Unit_unit()
		}
		_dollar___unused_38_49 := __t50
		_ = _dollar___unused_38_49
		_dollar___unused_38_48 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_36_46), gopurs_runtime.Bool(result_35_45), gopurs_runtime.Value{})
		_ = _dollar___unused_38_48
		__local_var_39_51 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(3), seed_5_5.IntVal)
		result_40_52 := (__local_var_39_51) == (int64(73))
		_ = result_40_52
		message_41_53 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(73)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_39_51))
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
		escapedRef_44_58 := gopurs_runtime.NewEffectRef(Call_Main_wrapIncrements(depth_4_3.IntVal, gopurs_runtime.Func(func(v_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})))
		refRd_st_60 := gopurs_runtime.AsEffectRef(escapedRef_44_58)
		refRd_st_60.Mu.Lock()
		refRd_val_60 := refRd_st_60.Val
		refRd_st_60.Mu.Unlock()
		escaped_45_59 := refRd_val_60
		__local_var_46_61 := int64(int32((int64(2)) * (gopurs_runtime.IntAdd(seed_5_5.IntVal, depth_4_3.IntVal))))
		__local_var_47_62 := gopurs_runtime.IntAdd(gopurs_runtime.Apply(escaped_45_59, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(escaped_45_59, Get_Data_Unit_unit()).IntVal)
		result_48_63 := (__local_var_47_62) == (__local_var_46_61)
		_ = result_48_63
		message_49_64 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_46_61), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_47_62))
		__local_var_50_65 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_64))
		_ = __local_var_50_65
		var __t68 gopurs_runtime.Value
		if (result_48_63) != (true) {
			__t68 = gopurs_runtime.Apply(__local_var_50_65, gopurs_runtime.Value{})
		} else {
			__t68 = Get_Data_Unit_unit()
		}
		_dollar___unused_51_67 := __t68
		_ = _dollar___unused_51_67
		_dollar___unused_51_66 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_49_64), gopurs_runtime.Bool(result_48_63), gopurs_runtime.Value{})
		_ = _dollar___unused_51_66
		calls_52_69 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending_53_70 := Call_Main_wrapEffects(int64(3), gopurs_runtime.Func(func(v_53 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_72 := calls_52_69
				refMod_st_72 := gopurs_runtime.AsEffectRef(refMod_ref_72)
				refMod_st_72.Mu.Lock()
				refMod_cur_72 := refMod_st_72.Val
				refMod_st_72.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(refMod_cur_72.IntVal, int64(1)))
				refMod_val_72 := gopurs_runtime.Value{}
				_ = refMod_val_72
				refMod_st_72.Mu.Unlock()
				return seed_5_5
			})
		}))
		_ = pending_53_70
		refRd_st_74 := gopurs_runtime.AsEffectRef(calls_52_69)
		refRd_st_74.Mu.Lock()
		refRd_val_74 := refRd_st_74.Val
		refRd_st_74.Mu.Unlock()
		before_54_73 := refRd_val_74
		result_55_75 := (before_54_73.IntVal) == (int64(0))
		_ = result_55_75
		message_56_76 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(before_54_73.IntVal))
		__local_var_57_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_76))
		_ = __local_var_57_77
		var __t80 gopurs_runtime.Value
		if (result_55_75) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_57_77, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_dollar___unused_58_79 := __t80
		_ = _dollar___unused_58_79
		_dollar___unused_58_78 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_56_76), gopurs_runtime.Bool(result_55_75), gopurs_runtime.Value{})
		_ = _dollar___unused_58_78
		first_59_81 := gopurs_runtime.Apply2(pending_53_70, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		second_60_82 := gopurs_runtime.Apply2(pending_53_70, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		_ = second_60_82
		refRd_st_84 := gopurs_runtime.AsEffectRef(calls_52_69)
		refRd_st_84.Mu.Lock()
		refRd_val_84 := refRd_st_84.Val
		refRd_st_84.Mu.Unlock()
		after_61_83 := refRd_val_84
		_ = after_61_83
		result_62_85 := (first_59_81.IntVal) == (int64(10))
		_ = result_62_85
		message_63_86 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_59_81.IntVal))
		__local_var_64_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_63_86))
		_ = __local_var_64_87
		var __t90 gopurs_runtime.Value
		if (result_62_85) != (true) {
			__t90 = gopurs_runtime.Apply(__local_var_64_87, gopurs_runtime.Value{})
		} else {
			__t90 = Get_Data_Unit_unit()
		}
		_dollar___unused_65_89 := __t90
		_ = _dollar___unused_65_89
		_dollar___unused_65_88 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_63_86), gopurs_runtime.Bool(result_62_85), gopurs_runtime.Value{})
		_ = _dollar___unused_65_88
		result_66_91 := (second_60_82.IntVal) == (int64(10))
		_ = result_66_91
		message_67_92 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(second_60_82.IntVal))
		__local_var_68_93 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_67_92))
		_ = __local_var_68_93
		var __t96 gopurs_runtime.Value
		if (result_66_91) != (true) {
			__t96 = gopurs_runtime.Apply(__local_var_68_93, gopurs_runtime.Value{})
		} else {
			__t96 = Get_Data_Unit_unit()
		}
		_dollar___unused_69_95 := __t96
		_ = _dollar___unused_69_95
		_dollar___unused_69_94 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_67_92), gopurs_runtime.Bool(result_66_91), gopurs_runtime.Value{})
		_ = _dollar___unused_69_94
		result_70_97 := (after_61_83.IntVal) == (int64(2))
		_ = result_70_97
		message_71_98 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(after_61_83.IntVal))
		__local_var_72_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_71_98))
		_ = __local_var_72_99
		var __t102 gopurs_runtime.Value
		if (result_70_97) != (true) {
			__t102 = gopurs_runtime.Apply(__local_var_72_99, gopurs_runtime.Value{})
		} else {
			__t102 = Get_Data_Unit_unit()
		}
		_dollar___unused_73_101 := __t102
		_ = _dollar___unused_73_101
		_dollar___unused_73_100 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_71_98), gopurs_runtime.Bool(result_70_97), gopurs_runtime.Value{})
		_ = _dollar___unused_73_100
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_Lazy(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_Lazy__609131035(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_Lazy__3873826587(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_force(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(v_0, Get_Data_Unit_unit())
}

func Call_Main_force__421792098(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(v_0, Get_Data_Unit_unit())
}

func Call_Main_force__3600449186(v_0 gopurs_runtime.Value) int64 {
	return gopurs_runtime.Apply(v_0, Get_Data_Unit_unit()).IntVal
}

func Call_Main_defer__609131035(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return __eta_norm_0_0
}

func Call_Main_defer__3873826587(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return __eta_norm_0_0
}

//go:noinline
func Call_Main___gopurs_cold_affine_wrapAdds__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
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
	wrapAdds__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue wrapAdds__gopurs_strict_thunk_0__i32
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
				continue wrapAdds__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	wrapAdds__gopurs_strict_thunk_0:
		for {
			if false {
				continue wrapAdds__gopurs_strict_thunk_0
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
				continue wrapAdds__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_wrapAdds__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((uint64((v_0_loop) - (1))) < (2147483647)) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		return int64(int32((uint64(v2_2_loop)) + ((uint64(v_0_loop)) * (uint64(v1_1_loop)))))
	}
	return Call_Main___gopurs_cold_affine_wrapAdds__gopurs_strict_thunk_0(v_0_loop, v1_1_loop, v2_2_loop)
}

func Call_Main_wrapAdds(v_0_loop int64, v1_1_loop int64, v2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapAdds:
	for {
		if false {
			continue wrapAdds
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
			continue wrapAdds
		}
	}
}

func Call_Main_runAdds(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return Call_Main_wrapAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
}

func Call_Main_wrapEffects(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapEffects:
	for {
		if false {
			continue wrapEffects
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
			continue wrapEffects
		}
	}
}

//go:noinline
func Call_Main___gopurs_cold_affine_wrapIncrements__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64) int64 {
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
	wrapIncrements__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue wrapIncrements__gopurs_strict_thunk_0__i32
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
				continue wrapIncrements__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	wrapIncrements__gopurs_strict_thunk_0:
		for {
			if false {
				continue wrapIncrements__gopurs_strict_thunk_0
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
				continue wrapIncrements__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_wrapIncrements__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64) int64 {
	if (uint64((v_0_loop) - (1))) < (2147483647) {
		return int64(int32((uint64(v1_1_loop)) + (uint64(v_0_loop))))
	}
	return Call_Main___gopurs_cold_affine_wrapIncrements__gopurs_strict_thunk_0(v_0_loop, v1_1_loop)
}

func Call_Main_wrapIncrements(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapIncrements:
	for {
		if false {
			continue wrapIncrements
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
			continue wrapIncrements
		}
	}
}

func Call_Main_keepWrapped(depth_0 int64, seed_1 int64) gopurs_runtime.Value {
	return Call_Main_wrapIncrements(depth_0, gopurs_runtime.FuncCapInt(Cap1_Main_0, seed_1))
}

func Call_Main_runIncrements(depth_0 int64, seed_1 int64) int64 {
	return Call_Main_wrapIncrements__gopurs_strict_thunk_0(depth_0, seed_1)
}

func Call_Main_wrapOrder__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64) int64 {
	if ((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		v_0_loop := int32(v_0_loop)
		v1_1_loop := int32(v1_1_loop)
	wrapOrder__gopurs_strict_thunk_0__i32:
		for {
			if false {
				continue wrapOrder__gopurs_strict_thunk_0__i32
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
				continue wrapOrder__gopurs_strict_thunk_0__i32
			}
		}
	} else {
	wrapOrder__gopurs_strict_thunk_0:
		for {
			if false {
				continue wrapOrder__gopurs_strict_thunk_0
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
				continue wrapOrder__gopurs_strict_thunk_0
			}
		}
	}
}

func Call_Main_wrapOrder(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapOrder:
	for {
		if false {
			continue wrapOrder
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
			continue wrapOrder
		}
	}
}

func Call_Main_runOrder(depth_0 int64, seed_1 int64) int64 {
	return Call_Main_wrapOrder__gopurs_strict_thunk_0(depth_0, seed_1)
}

func Call_Main_checkAdds(depth_0 int64, seed_1 int64, step_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.IntAdd(seed_1, gopurs_runtime.IntMul(depth_0, step_2))
		__local_var_4_1 := Call_Main_wrapAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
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

func Cap1_Main_0(seed_1 int64, v_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}
