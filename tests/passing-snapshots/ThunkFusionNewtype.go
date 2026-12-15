package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_Lazy() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Lazy)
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
		__ffi_effect_arg_17 := message_9_11
		__ffi_effect_arg_18 := result_8_10
		_dollar___unused_11_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _dollar___unused_11_13
		__local_var_12_19 := gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(1))
		__local_var_13_20 := Call_Main_wrapIncrements__gopurs_strict_thunk_0(int64(1), seed_5_5.IntVal)
		result_14_21 := (__local_var_13_20) == (__local_var_12_19)
		_ = result_14_21
		message_15_22 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_12_19), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_13_20))
		__local_var_16_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_22))
		_ = __local_var_16_23
		var __t26 gopurs_runtime.Value
		if (result_14_21) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_16_23, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_dollar___unused_17_25 := __t26
		_ = _dollar___unused_17_25
		__ffi_effect_arg_28 := message_15_22
		__ffi_effect_arg_29 := result_14_21
		_dollar___unused_17_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _dollar___unused_17_24
		__local_var_18_30 := gopurs_runtime.IntAdd(seed_5_5.IntVal, depth_4_3.IntVal)
		__local_var_19_31 := Call_Main_wrapIncrements__gopurs_strict_thunk_0(depth_4_3.IntVal, seed_5_5.IntVal)
		result_20_32 := (__local_var_19_31) == (__local_var_18_30)
		_ = result_20_32
		message_21_33 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_18_30), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_19_31))
		__local_var_22_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_33))
		_ = __local_var_22_34
		var __t37 gopurs_runtime.Value
		if (result_20_32) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_22_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_dollar___unused_23_36 := __t37
		_ = _dollar___unused_23_36
		__ffi_effect_arg_39 := message_21_33
		__ffi_effect_arg_40 := result_20_32
		_dollar___unused_23_35 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_39, __ffi_effect_arg_40)
		_ = _dollar___unused_23_35
		_dollar___unused_24_41 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(0), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_24_41
		_dollar___unused_25_42 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(1), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_25_42
		_dollar___unused_26_43 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_26_43
		_dollar___unused_27_44 := gopurs_runtime.Apply(Call_Main_checkAdds(depth_4_3.IntVal, seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_27_44
		_dollar___unused_28_45 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_28_45
		__local_var_29_46 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(0), seed_5_5.IntVal)
		result_30_47 := (__local_var_29_46) == (seed_5_5.IntVal)
		_ = result_30_47
		message_31_48 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_29_46))
		__local_var_32_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_48))
		_ = __local_var_32_49
		var __t52 gopurs_runtime.Value
		if (result_30_47) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_32_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_dollar___unused_33_51 := __t52
		_ = _dollar___unused_33_51
		__ffi_effect_arg_54 := message_31_48
		__ffi_effect_arg_55 := result_30_47
		_dollar___unused_33_50 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_54, __ffi_effect_arg_55)
		_ = _dollar___unused_33_50
		__local_var_34_56 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(1), seed_5_5.IntVal)
		result_35_57 := (__local_var_34_56) == (int64(15))
		_ = result_35_57
		message_36_58 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_34_56))
		__local_var_37_59 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_58))
		_ = __local_var_37_59
		var __t62 gopurs_runtime.Value
		if (result_35_57) != (true) {
			__t62 = gopurs_runtime.Apply(__local_var_37_59, gopurs_runtime.Value{})
		} else {
			__t62 = Get_Data_Unit_unit()
		}
		_dollar___unused_38_61 := __t62
		_ = _dollar___unused_38_61
		__ffi_effect_arg_64 := message_36_58
		__ffi_effect_arg_65 := result_35_57
		_dollar___unused_38_60 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_64, __ffi_effect_arg_65)
		_ = _dollar___unused_38_60
		__local_var_39_66 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(3), seed_5_5.IntVal)
		result_40_67 := (__local_var_39_66) == (int64(73))
		_ = result_40_67
		message_41_68 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(73)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_39_66))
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
		escapedRef_44_76 := gopurs_runtime.NewEffectRef(Call_Main_wrapIncrements(depth_4_3.IntVal, gopurs_runtime.Func(func(v_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})))
		refRd_st_78 := gopurs_runtime.AsEffectRef(escapedRef_44_76)
		refRd_st_78.Mu.Lock()
		refRd_val_78 := refRd_st_78.Val
		refRd_st_78.Mu.Unlock()
		escaped_45_77 := refRd_val_78
		__local_var_46_79 := int64(int32((int64(2)) * (gopurs_runtime.IntAdd(seed_5_5.IntVal, depth_4_3.IntVal))))
		__local_var_47_80 := gopurs_runtime.IntAdd(gopurs_runtime.Apply(escaped_45_77, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(escaped_45_77, Get_Data_Unit_unit()).IntVal)
		result_48_81 := (__local_var_47_80) == (__local_var_46_79)
		_ = result_48_81
		message_49_82 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_46_79), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_47_80))
		__local_var_50_83 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_82))
		_ = __local_var_50_83
		var __t86 gopurs_runtime.Value
		if (result_48_81) != (true) {
			__t86 = gopurs_runtime.Apply(__local_var_50_83, gopurs_runtime.Value{})
		} else {
			__t86 = Get_Data_Unit_unit()
		}
		_dollar___unused_51_85 := __t86
		_ = _dollar___unused_51_85
		__ffi_effect_arg_88 := message_49_82
		__ffi_effect_arg_89 := result_48_81
		_dollar___unused_51_84 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_88, __ffi_effect_arg_89)
		_ = _dollar___unused_51_84
		calls_52_90 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending_53_91 := Call_Main_wrapEffects(int64(3), gopurs_runtime.Func(func(v_53 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_93 := calls_52_90
				refMod_st_93 := gopurs_runtime.AsEffectRef(refMod_ref_93)
				refMod_st_93.Mu.Lock()
				refMod_cur_93 := refMod_st_93.Val
				refMod_st_93.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(refMod_cur_93.IntVal, int64(1)))
				refMod_val_93 := gopurs_runtime.Value{}
				_ = refMod_val_93
				refMod_st_93.Mu.Unlock()
				return seed_5_5
			})
		}))
		_ = pending_53_91
		refRd_st_95 := gopurs_runtime.AsEffectRef(calls_52_90)
		refRd_st_95.Mu.Lock()
		refRd_val_95 := refRd_st_95.Val
		refRd_st_95.Mu.Unlock()
		before_54_94 := refRd_val_95
		result_55_96 := (before_54_94.IntVal) == (int64(0))
		_ = result_55_96
		message_56_97 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(before_54_94.IntVal))
		__local_var_57_98 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_97))
		_ = __local_var_57_98
		var __t101 gopurs_runtime.Value
		if (result_55_96) != (true) {
			__t101 = gopurs_runtime.Apply(__local_var_57_98, gopurs_runtime.Value{})
		} else {
			__t101 = Get_Data_Unit_unit()
		}
		_dollar___unused_58_100 := __t101
		_ = _dollar___unused_58_100
		__ffi_effect_arg_103 := message_56_97
		__ffi_effect_arg_104 := result_55_96
		_dollar___unused_58_99 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_103, __ffi_effect_arg_104)
		_ = _dollar___unused_58_99
		first_59_105 := gopurs_runtime.Apply2(pending_53_91, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		second_60_106 := gopurs_runtime.Apply2(pending_53_91, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		_ = second_60_106
		refRd_st_108 := gopurs_runtime.AsEffectRef(calls_52_90)
		refRd_st_108.Mu.Lock()
		refRd_val_108 := refRd_st_108.Val
		refRd_st_108.Mu.Unlock()
		after_61_107 := refRd_val_108
		_ = after_61_107
		result_62_109 := (first_59_105.IntVal) == (int64(10))
		_ = result_62_109
		message_63_110 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_59_105.IntVal))
		__local_var_64_111 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_63_110))
		_ = __local_var_64_111
		var __t114 gopurs_runtime.Value
		if (result_62_109) != (true) {
			__t114 = gopurs_runtime.Apply(__local_var_64_111, gopurs_runtime.Value{})
		} else {
			__t114 = Get_Data_Unit_unit()
		}
		_dollar___unused_65_113 := __t114
		_ = _dollar___unused_65_113
		__ffi_effect_arg_116 := message_63_110
		__ffi_effect_arg_117 := result_62_109
		_dollar___unused_65_112 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_116, __ffi_effect_arg_117)
		_ = _dollar___unused_65_112
		result_66_118 := (second_60_106.IntVal) == (int64(10))
		_ = result_66_118
		message_67_119 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(second_60_106.IntVal))
		__local_var_68_120 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_67_119))
		_ = __local_var_68_120
		var __t123 gopurs_runtime.Value
		if (result_66_118) != (true) {
			__t123 = gopurs_runtime.Apply(__local_var_68_120, gopurs_runtime.Value{})
		} else {
			__t123 = Get_Data_Unit_unit()
		}
		_dollar___unused_69_122 := __t123
		_ = _dollar___unused_69_122
		__ffi_effect_arg_125 := message_67_119
		__ffi_effect_arg_126 := result_66_118
		_dollar___unused_69_121 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_125, __ffi_effect_arg_126)
		_ = _dollar___unused_69_121
		result_70_127 := (after_61_107.IntVal) == (int64(2))
		_ = result_70_127
		message_71_128 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(after_61_107.IntVal))
		__local_var_72_129 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_71_128))
		_ = __local_var_72_129
		var __t132 gopurs_runtime.Value
		if (result_70_127) != (true) {
			__t132 = gopurs_runtime.Apply(__local_var_72_129, gopurs_runtime.Value{})
		} else {
			__t132 = Get_Data_Unit_unit()
		}
		_dollar___unused_73_131 := __t132
		_ = _dollar___unused_73_131
		__ffi_effect_arg_134 := message_71_128
		__ffi_effect_arg_135 := result_70_127
		_dollar___unused_73_130 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_134, __ffi_effect_arg_135)
		_ = _dollar___unused_73_130
		__ffi_effect_arg_137 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_137)
	})
}

func Call_Main_Lazy(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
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
		__ffi_effect_arg_8 := message_6_3
		__ffi_effect_arg_9 := result_5_2
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_9)
	})
}

func Cap1_Main_0(seed_1 int64, v_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}
