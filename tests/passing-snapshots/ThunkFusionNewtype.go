package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_Lazy() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Lazy)
}

func Get_Main_go__defer() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_go__defer)
}

func Get_Main_defer__609131035() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_defer__609131035)
}

func Get_Main_defer__3873826587() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_defer__3873826587)
}

func Get_Main_force() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_force)
}

func Get_Main_force__421792098() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_force__421792098)
}

func Get_Main_force__3600449186() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_arg0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_force__3600449186(_arg0_0_box))
	})
}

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

func Get_Main_runIncrements() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runIncrements(depth_0_box.IntVal, seed_1_box.IntVal))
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

func Get_Main_runOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOrder(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_keepWrapped() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_keepWrapped(depth_0_box.IntVal, seed_1_box.IntVal)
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
		_unused44_24_41 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(0), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused44_24_41
		_unused48_25_42 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(1), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused48_25_42
		_unused52_26_43 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused52_26_43
		_unused56_27_44 := gopurs_runtime.Apply(Call_Main_checkAdds(depth_4_3.IntVal, seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused56_27_44
		_unused60_28_45 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _unused60_28_45
		__local_var_29_46 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(0), seed_5_5.IntVal)
		message_30_47 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_29_46))
		result_31_48 := (__local_var_29_46) == (seed_5_5.IntVal)
		_ = result_31_48
		__local_var_32_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_47))
		_ = __local_var_32_49
		var __t52 gopurs_runtime.Value
		if (result_31_48) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_32_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_unused21_33_51 := __t52
		_ = _unused21_33_51
		__ffi_effect_arg_54 := message_30_47
		__ffi_effect_arg_55 := result_31_48
		_unused65_33_50 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_54, __ffi_effect_arg_55)
		_ = _unused65_33_50
		__local_var_34_56 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(1), seed_5_5.IntVal)
		message_35_57 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_34_56))
		result_36_58 := (__local_var_34_56) == (int64(15))
		_ = result_36_58
		__local_var_37_59 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_57))
		_ = __local_var_37_59
		var __t62 gopurs_runtime.Value
		if (result_36_58) != (true) {
			__t62 = gopurs_runtime.Apply(__local_var_37_59, gopurs_runtime.Value{})
		} else {
			__t62 = Get_Data_Unit_unit()
		}
		_unused21_38_61 := __t62
		_ = _unused21_38_61
		__ffi_effect_arg_64 := message_35_57
		__ffi_effect_arg_65 := result_36_58
		_unused70_38_60 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_64, __ffi_effect_arg_65)
		_ = _unused70_38_60
		__local_var_39_66 := Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(3), seed_5_5.IntVal)
		message_40_67 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(73)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_39_66))
		result_41_68 := (__local_var_39_66) == (int64(73))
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
		_unused75_43_70 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_74, __ffi_effect_arg_75)
		_ = _unused75_43_70
		escapedRef_44_76 := gopurs_runtime.NewEffectRef(Call_Main_wrapIncrements(depth_4_3.IntVal, gopurs_runtime.Func(func(_unused1_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})))
		refRd_st_78 := gopurs_runtime.AsEffectRef(escapedRef_44_76)
		refRd_st_78.Mu.Lock()
		refRd_val_78 := refRd_st_78.Val
		refRd_st_78.Mu.Unlock()
		escaped_45_77 := refRd_val_78
		__local_var_46_79 := int64(int32((int64(2)) * (gopurs_runtime.IntAdd(seed_5_5.IntVal, depth_4_3.IntVal))))
		__local_var_47_80 := gopurs_runtime.IntAdd(gopurs_runtime.Apply(escaped_45_77, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(escaped_45_77, Get_Data_Unit_unit()).IntVal)
		message_48_81 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_46_79), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_47_80))
		result_49_82 := (__local_var_47_80) == (__local_var_46_79)
		_ = result_49_82
		__local_var_50_83 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_81))
		_ = __local_var_50_83
		var __t86 gopurs_runtime.Value
		if (result_49_82) != (true) {
			__t86 = gopurs_runtime.Apply(__local_var_50_83, gopurs_runtime.Value{})
		} else {
			__t86 = Get_Data_Unit_unit()
		}
		_unused21_51_85 := __t86
		_ = _unused21_51_85
		__ffi_effect_arg_88 := message_48_81
		__ffi_effect_arg_89 := result_49_82
		_unused93_51_84 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_88, __ffi_effect_arg_89)
		_ = _unused93_51_84
		calls_52_90 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending_53_91 := Call_Main_wrapEffects(int64(3), gopurs_runtime.Func(func(_unused100_53 gopurs_runtime.Value) gopurs_runtime.Value {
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
		message_55_96 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(before_54_94.IntVal))
		result_56_97 := (before_54_94.IntVal) == (int64(0))
		_ = result_56_97
		__local_var_57_98 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_55_96))
		_ = __local_var_57_98
		var __t101 gopurs_runtime.Value
		if (result_56_97) != (true) {
			__t101 = gopurs_runtime.Apply(__local_var_57_98, gopurs_runtime.Value{})
		} else {
			__t101 = Get_Data_Unit_unit()
		}
		_unused21_58_100 := __t101
		_ = _unused21_58_100
		__ffi_effect_arg_103 := message_55_96
		__ffi_effect_arg_104 := result_56_97
		_unused117_58_99 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_103, __ffi_effect_arg_104)
		_ = _unused117_58_99
		first_59_105 := gopurs_runtime.Apply2(pending_53_91, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		second_60_106 := gopurs_runtime.Apply2(pending_53_91, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		_ = second_60_106
		refRd_st_108 := gopurs_runtime.AsEffectRef(calls_52_90)
		refRd_st_108.Mu.Lock()
		refRd_val_108 := refRd_st_108.Val
		refRd_st_108.Mu.Unlock()
		after_61_107 := refRd_val_108
		_ = after_61_107
		message_62_109 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_59_105.IntVal))
		result_63_110 := (first_59_105.IntVal) == (int64(10))
		_ = result_63_110
		__local_var_64_111 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_62_109))
		_ = __local_var_64_111
		var __t114 gopurs_runtime.Value
		if (result_63_110) != (true) {
			__t114 = gopurs_runtime.Apply(__local_var_64_111, gopurs_runtime.Value{})
		} else {
			__t114 = Get_Data_Unit_unit()
		}
		_unused21_65_113 := __t114
		_ = _unused21_65_113
		__ffi_effect_arg_116 := message_62_109
		__ffi_effect_arg_117 := result_63_110
		_unused134_65_112 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_116, __ffi_effect_arg_117)
		_ = _unused134_65_112
		message_66_118 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(second_60_106.IntVal))
		result_67_119 := (second_60_106.IntVal) == (int64(10))
		_ = result_67_119
		__local_var_68_120 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_118))
		_ = __local_var_68_120
		var __t123 gopurs_runtime.Value
		if (result_67_119) != (true) {
			__t123 = gopurs_runtime.Apply(__local_var_68_120, gopurs_runtime.Value{})
		} else {
			__t123 = Get_Data_Unit_unit()
		}
		_unused21_69_122 := __t123
		_ = _unused21_69_122
		__ffi_effect_arg_125 := message_66_118
		__ffi_effect_arg_126 := result_67_119
		_unused139_69_121 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_125, __ffi_effect_arg_126)
		_ = _unused139_69_121
		message_70_127 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(after_61_107.IntVal))
		result_71_128 := (after_61_107.IntVal) == (int64(2))
		_ = result_71_128
		__local_var_72_129 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_127))
		_ = __local_var_72_129
		var __t132 gopurs_runtime.Value
		if (result_71_128) != (true) {
			__t132 = gopurs_runtime.Apply(__local_var_72_129, gopurs_runtime.Value{})
		} else {
			__t132 = Get_Data_Unit_unit()
		}
		_unused21_73_131 := __t132
		_ = _unused21_73_131
		__ffi_effect_arg_134 := message_70_127
		__ffi_effect_arg_135 := result_71_128
		_unused144_73_130 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_134, __ffi_effect_arg_135)
		_ = _unused144_73_130
		__ffi_effect_arg_137 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_137)
	})
}

func Call_Main_Lazy(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_go__defer(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_defer__609131035(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return __eta_norm_0_0
}

func Call_Main_defer__3873826587(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return __eta_norm_0_0
}

func Call_Main_force(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(_arg0_0, Get_Data_Unit_unit())
}

func Call_Main_force__421792098(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(_arg0_0, Get_Data_Unit_unit())
}

func Call_Main_force__3600449186(_arg0_0 gopurs_runtime.Value) int64 {
	return gopurs_runtime.Apply(_arg0_0, Get_Data_Unit_unit()).IntVal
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

func Call_Main_runIncrements(depth_0 int64, seed_1 int64) int64 {
	return Call_Main_wrapIncrements__gopurs_strict_thunk_0(depth_0, seed_1)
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

func Call_Main_runAdds(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return Call_Main_wrapAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
}

func Call_Main_checkAdds(depth_0 int64, seed_1 int64, step_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
				_dollar_clause1_1_loop = gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
				}(int64(2), _dollar_clause1_1), _dollar_clause0_0)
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
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
				}(int64(2), gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal), _dollar_clause0_0))
			})
			continue wrapOrder
		}
	}
}

func Call_Main_runOrder(depth_0 int64, seed_1 int64) int64 {
	return Call_Main_wrapOrder__gopurs_strict_thunk_0(depth_0, seed_1)
}

func Call_Main_keepWrapped(depth_0 int64, seed_1 int64) gopurs_runtime.Value {
	return Call_Main_wrapIncrements(depth_0, gopurs_runtime.FuncCapInt(Cap1_Main_0, seed_1))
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
					__local_var_3_0 := gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit())
					value_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4_1.IntVal, int64(1)))
				})
			})
			continue wrapEffects
		}
	}
}

func Cap1_Main_0(seed_1 int64, _unused1_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(seed_1)
}
