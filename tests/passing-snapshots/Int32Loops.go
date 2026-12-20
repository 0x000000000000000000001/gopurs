package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

type GRec_Main_3885697700 = struct {
	P_count    int64
	P_high     int64
	P_low      int64
	P_negative int64
}

var cache_Main__dollar_cse_0 gopurs_runtime.Value
var once_Main__dollar_cse_0 sync.Once

func Get_Main__dollar_cse_0() gopurs_runtime.Value {
	once_Main__dollar_cse_0.Do(func() {
		cache_Main__dollar_cse_0 = gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal)
	})
	return cache_Main__dollar_cse_0
}

func Get_Main_accumulate() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_accumulate(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box.IntVal))
	})
}

func Get_Main_choose() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_choose(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box.IntVal))
	})
}

func Get_Main_shiftState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_shiftState(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_divideState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_divideState(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_literalState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalState(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_literalStep() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalStep(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_literalCompare() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalCompare(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_localLoop() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, initial_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_localLoop(count_0_box.IntVal, initial_1_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_1_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_3885697700(GRec_Main_3885697700{int64(3), Get_Data_Bounded_topInt().IntVal, Get_Data_Bounded_bottomInt().IntVal, int64(-1)}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		_arg10_2_1 := refRd_val_2
		unsigned_3_3 := gopurs_runtime.IntZshr(gopurs_runtime.RecordGet(_arg10_2_1, "negative").IntVal, int64(0))
		_ = unsigned_3_3
		quotient_4_4 := func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "low" && recordReadGroup_keys.K1 == "negative" {
					return gopurs_runtime.IntDiv(recordReadGroup_value0, recordReadGroup_value1)
				}
			}
			return gopurs_runtime.IntDiv(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "negative").IntVal)
		}(_arg10_2_1)
		_ = quotient_4_4
		__local_var_5_5 := gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, int64(2))
		__local_var_6_6 := Call_Main_accumulate(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal, int64(1))
		message_7_7 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_5_5), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_6))
		result_8_8 := (__local_var_6_6) == (__local_var_5_5)
		_ = result_8_8
		__local_var_9_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_7))
		_ = __local_var_9_9
		var __t12 gopurs_runtime.Value
		if (result_8_8) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_9_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_unused21_10_11 := __t12
		_ = _unused21_10_11
		__ffi_effect_arg_14 := message_7_7
		__ffi_effect_arg_15 := result_8_8
		_unused24_10_10 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _unused24_10_10
		__local_var_11_16 := gopurs_runtime.IntSub(gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal, int64(2))
		__local_var_12_17 := Call_Main_accumulate(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "negative").IntVal)
		message_13_18 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_11_16), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_12_17))
		result_14_19 := (__local_var_12_17) == (__local_var_11_16)
		_ = result_14_19
		__local_var_15_20 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_18))
		_ = __local_var_15_20
		var __t23 gopurs_runtime.Value
		if (result_14_19) != (true) {
			__t23 = gopurs_runtime.Apply(__local_var_15_20, gopurs_runtime.Value{})
		} else {
			__t23 = Get_Data_Unit_unit()
		}
		_unused21_16_22 := __t23
		_ = _unused21_16_22
		__ffi_effect_arg_25 := message_13_18
		__ffi_effect_arg_26 := result_14_19
		_unused30_16_21 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_25, __ffi_effect_arg_26)
		_ = _unused30_16_21
		__local_var_17_27 := Call_Main_accumulate(int64(0), unsigned_3_3, int64(1))
		message_18_28 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(unsigned_3_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_17_27))
		result_19_29 := (__local_var_17_27) == (unsigned_3_3)
		_ = result_19_29
		__local_var_20_30 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_28))
		_ = __local_var_20_30
		var __t33 gopurs_runtime.Value
		if (result_19_29) != (true) {
			__t33 = gopurs_runtime.Apply(__local_var_20_30, gopurs_runtime.Value{})
		} else {
			__t33 = Get_Data_Unit_unit()
		}
		_unused21_21_32 := __t33
		_ = _unused21_21_32
		__ffi_effect_arg_35 := message_18_28
		__ffi_effect_arg_36 := result_19_29
		_unused35_21_31 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_35, __ffi_effect_arg_36)
		_ = _unused35_21_31
		__local_var_22_37 := Call_Main_accumulate(int64(0), quotient_4_4, int64(1))
		message_23_38 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(quotient_4_4), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_22_37))
		result_24_39 := (__local_var_22_37) == (quotient_4_4)
		_ = result_24_39
		__local_var_25_40 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_38))
		_ = __local_var_25_40
		var __t43 gopurs_runtime.Value
		if (result_24_39) != (true) {
			__t43 = gopurs_runtime.Apply(__local_var_25_40, gopurs_runtime.Value{})
		} else {
			__t43 = Get_Data_Unit_unit()
		}
		_unused21_26_42 := __t43
		_ = _unused21_26_42
		__ffi_effect_arg_45 := message_23_38
		__ffi_effect_arg_46 := result_24_39
		_unused40_26_41 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_45, __ffi_effect_arg_46)
		_ = _unused40_26_41
		__local_var_27_47 := Call_Main_accumulate(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, unsigned_3_3, int64(1))
		message_28_48 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_27_47))
		result_29_49 := (__local_var_27_47) == (int64(2))
		_ = result_29_49
		__local_var_30_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_48))
		_ = __local_var_30_50
		var __t53 gopurs_runtime.Value
		if (result_29_49) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_30_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_unused21_31_52 := __t53
		_ = _unused21_31_52
		__ffi_effect_arg_55 := message_28_48
		__ffi_effect_arg_56 := result_29_49
		_unused45_31_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _unused45_31_51
		__local_var_32_57 := func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "count" && recordReadGroup_keys.K1 == "low" {
					return int64(int32((recordReadGroup_value1) + (recordReadGroup_value0)))
				}
			}
			return gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal)
		}(_arg10_2_1)
		__local_var_33_58 := Call_Main_accumulate(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, quotient_4_4, int64(1))
		message_34_59 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_32_57), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_33_58))
		result_35_60 := (__local_var_33_58) == (__local_var_32_57)
		_ = result_35_60
		__local_var_36_61 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_59))
		_ = __local_var_36_61
		var __t64 gopurs_runtime.Value
		if (result_35_60) != (true) {
			__t64 = gopurs_runtime.Apply(__local_var_36_61, gopurs_runtime.Value{})
		} else {
			__t64 = Get_Data_Unit_unit()
		}
		_unused21_37_63 := __t64
		_ = _unused21_37_63
		__ffi_effect_arg_66 := message_34_59
		__ffi_effect_arg_67 := result_35_60
		_unused51_37_62 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_66, __ffi_effect_arg_67)
		_ = _unused51_37_62
		__local_var_38_68 := Call_Main_accumulate(int64(1), int64(1), unsigned_3_3)
		message_39_69 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_38_68))
		result_40_70 := (__local_var_38_68) == (int64(0))
		_ = result_40_70
		__local_var_41_71 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_39_69))
		_ = __local_var_41_71
		var __t74 gopurs_runtime.Value
		if (result_40_70) != (true) {
			__t74 = gopurs_runtime.Apply(__local_var_41_71, gopurs_runtime.Value{})
		} else {
			__t74 = Get_Data_Unit_unit()
		}
		_unused21_42_73 := __t74
		_ = _unused21_42_73
		__ffi_effect_arg_76 := message_39_69
		__ffi_effect_arg_77 := result_40_70
		_unused56_42_72 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_76, __ffi_effect_arg_77)
		_ = _unused56_42_72
		__local_var_43_78 := Call_Main_choose(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal, int64(1))
		message_44_79 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_43_78))
		result_45_80 := (__local_var_43_78) == (gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal)
		_ = result_45_80
		__local_var_46_81 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_79))
		_ = __local_var_46_81
		var __t84 gopurs_runtime.Value
		if (result_45_80) != (true) {
			__t84 = gopurs_runtime.Apply(__local_var_46_81, gopurs_runtime.Value{})
		} else {
			__t84 = Get_Data_Unit_unit()
		}
		_unused21_47_83 := __t84
		_ = _unused21_47_83
		__ffi_effect_arg_86 := message_44_79
		__ffi_effect_arg_87 := result_45_80
		_unused61_47_82 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_86, __ffi_effect_arg_87)
		_ = _unused61_47_82
		__local_var_48_88 := Call_Main_shiftState(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "negative").IntVal)
		message_49_89 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(unsigned_3_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_48_88))
		result_50_90 := (__local_var_48_88) == (unsigned_3_3)
		_ = result_50_90
		__local_var_51_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_89))
		_ = __local_var_51_91
		var __t94 gopurs_runtime.Value
		if (result_50_90) != (true) {
			__t94 = gopurs_runtime.Apply(__local_var_51_91, gopurs_runtime.Value{})
		} else {
			__t94 = Get_Data_Unit_unit()
		}
		_unused21_52_93 := __t94
		_ = _unused21_52_93
		__ffi_effect_arg_96 := message_49_89
		__ffi_effect_arg_97 := result_50_90
		_unused66_52_92 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_96, __ffi_effect_arg_97)
		_ = _unused66_52_92
		__local_var_53_98 := Call_Main_divideState(int64(1), gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal)
		message_54_99 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(quotient_4_4), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_53_98))
		result_55_100 := (__local_var_53_98) == (quotient_4_4)
		_ = result_55_100
		__local_var_56_101 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_99))
		_ = __local_var_56_101
		var __t104 gopurs_runtime.Value
		if (result_55_100) != (true) {
			__t104 = gopurs_runtime.Apply(__local_var_56_101, gopurs_runtime.Value{})
		} else {
			__t104 = Get_Data_Unit_unit()
		}
		_unused21_57_103 := __t104
		_ = _unused21_57_103
		__ffi_effect_arg_106 := message_54_99
		__ffi_effect_arg_107 := result_55_100
		_unused71_57_102 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_106, __ffi_effect_arg_107)
		_ = _unused71_57_102
		__local_var_58_108 := Call_Main_divideState(int64(2), gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal)
		message_59_109 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_58_108))
		result_60_110 := (__local_var_58_108) == (gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal)
		_ = result_60_110
		__local_var_61_111 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_59_109))
		_ = __local_var_61_111
		var __t114 gopurs_runtime.Value
		if (result_60_110) != (true) {
			__t114 = gopurs_runtime.Apply(__local_var_61_111, gopurs_runtime.Value{})
		} else {
			__t114 = Get_Data_Unit_unit()
		}
		_unused21_62_113 := __t114
		_ = _unused21_62_113
		__ffi_effect_arg_116 := message_59_109
		__ffi_effect_arg_117 := result_60_110
		_unused76_62_112 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_116, __ffi_effect_arg_117)
		_ = _unused76_62_112
		__local_var_63_118 := Call_Main_literalState(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, int64(0))
		message_64_119 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(quotient_4_4), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_63_118))
		result_65_120 := (__local_var_63_118) == (quotient_4_4)
		_ = result_65_120
		__local_var_66_121 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_64_119))
		_ = __local_var_66_121
		var __t124 gopurs_runtime.Value
		if (result_65_120) != (true) {
			__t124 = gopurs_runtime.Apply(__local_var_66_121, gopurs_runtime.Value{})
		} else {
			__t124 = Get_Data_Unit_unit()
		}
		_unused21_67_123 := __t124
		_ = _unused21_67_123
		__ffi_effect_arg_126 := message_64_119
		__ffi_effect_arg_127 := result_65_120
		_unused81_67_122 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_126, __ffi_effect_arg_127)
		_ = _unused81_67_122
		__local_var_68_128 := Call_Main_literalStep(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal)
		message_69_129 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_68_128))
		result_70_130 := (__local_var_68_128) == (int64(-1))
		_ = result_70_130
		__local_var_71_131 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_69_129))
		_ = __local_var_71_131
		var __t134 gopurs_runtime.Value
		if (result_70_130) != (true) {
			__t134 = gopurs_runtime.Apply(__local_var_71_131, gopurs_runtime.Value{})
		} else {
			__t134 = Get_Data_Unit_unit()
		}
		_unused21_72_133 := __t134
		_ = _unused21_72_133
		__ffi_effect_arg_136 := message_69_129
		__ffi_effect_arg_137 := result_70_130
		_unused86_72_132 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_136, __ffi_effect_arg_137)
		_ = _unused86_72_132
		__local_var_73_138 := gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, int64(2))
		__local_var_74_139 := Call_Main_literalCompare(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal)
		message_75_140 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_73_138), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_74_139))
		result_76_141 := (__local_var_74_139) == (__local_var_73_138)
		_ = result_76_141
		__local_var_77_142 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_140))
		_ = __local_var_77_142
		var __t145 gopurs_runtime.Value
		if (result_76_141) != (true) {
			__t145 = gopurs_runtime.Apply(__local_var_77_142, gopurs_runtime.Value{})
		} else {
			__t145 = Get_Data_Unit_unit()
		}
		_unused21_78_144 := __t145
		_ = _unused21_78_144
		__ffi_effect_arg_147 := message_75_140
		__ffi_effect_arg_148 := result_76_141
		_unused92_78_143 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_147, __ffi_effect_arg_148)
		_ = _unused92_78_143
		__local_var_79_149 := gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, int64(5))
		_ = __local_var_79_149
		var __loop_res_152 int64
		{
			var _dollar_clause0_81_loop int64 = gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal
			_ = _dollar_clause0_81_loop
			var _dollar_clause1_82_loop int64 = gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal
			_ = _dollar_clause1_82_loop
			if (((_dollar_clause0_81_loop) > (int64(0))) && ((_dollar_clause0_81_loop) <= (int64(2147483647)))) && ((_dollar_clause1_82_loop) == (int64(int32(_dollar_clause1_82_loop)))) {
				if (int64(1)) > (_dollar_clause0_81_loop) {
					__loop_res_152 = _dollar_clause1_82_loop
					goto __loop_done_152
				}
				scev_cnt := (uint64((_dollar_clause0_81_loop) - (int64(1)))) + (uint64(1))
				__loop_res_152 = int64(int32((uint64(_dollar_clause1_82_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_152
			}
			if ((_dollar_clause0_81_loop) == (int64(int32(_dollar_clause0_81_loop)))) && ((_dollar_clause1_82_loop) == (int64(int32(_dollar_clause1_82_loop)))) {
				_dollar_clause0_81_loop := int32(_dollar_clause0_81_loop)
				_dollar_clause1_82_loop := int32(_dollar_clause1_82_loop)
			go__go_80_150_1__i32:
				for {
					if false {
						continue go__go_80_150_1__i32
					}
					_dollar_clause0_81 := _dollar_clause0_81_loop
					_ = _dollar_clause0_81
					_dollar_clause1_82 := _dollar_clause1_82_loop
					_ = _dollar_clause1_82
					var __t151 int64
					{
						if (_dollar_clause0_81) == (int32(0)) {
							__t151 = int64(_dollar_clause1_82)
							goto end_branch_151__i32
						}
					}
					{
						_dollar_clause0_81_loop = (_dollar_clause0_81) - (int32(1))
						_dollar_clause1_82_loop = (_dollar_clause1_82) + (_dollar_clause0_81)
						continue go__go_80_150_1__i32
					}
				end_branch_151__i32:
					__loop_res_152 = __t151
					goto __loop_done_152
				}
			} else {
			go__go_80_150_1:
				for {
					if false {
						continue go__go_80_150_1
					}
					var _dollar_clause0_81 int64 = _dollar_clause0_81_loop
					_ = _dollar_clause0_81
					var _dollar_clause1_82 int64 = _dollar_clause1_82_loop
					_ = _dollar_clause1_82
					var __t151 int64
					{
						if (_dollar_clause0_81) == (int64(0)) {
							__t151 = _dollar_clause1_82
							goto end_branch_151
						}
					}
					{
						_dollar_clause0_81_loop = gopurs_runtime.IntSub(_dollar_clause0_81, int64(1))
						_dollar_clause1_82_loop = gopurs_runtime.IntAdd(_dollar_clause1_82, _dollar_clause0_81)
						continue go__go_80_150_1
					}
				end_branch_151:
					__loop_res_152 = __t151
					goto __loop_done_152
				}
			}
		}
	__loop_done_152:
		;
		__local_var_81_153 := __loop_res_152
		message_82_154 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_79_149), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_81_153))
		result_83_155 := (__local_var_81_153) == (__local_var_79_149)
		_ = result_83_155
		__local_var_84_156 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_82_154))
		_ = __local_var_84_156
		var __t159 gopurs_runtime.Value
		if (result_83_155) != (true) {
			__t159 = gopurs_runtime.Apply(__local_var_84_156, gopurs_runtime.Value{})
		} else {
			__t159 = Get_Data_Unit_unit()
		}
		_unused21_85_158 := __t159
		_ = _unused21_85_158
		__ffi_effect_arg_161 := message_82_154
		__ffi_effect_arg_162 := result_83_155
		_unused98_85_157 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_161, __ffi_effect_arg_162)
		_ = _unused98_85_157
		var __loop_res_165 int64
		{
			var _dollar_clause0_87_loop int64 = int64(0)
			_ = _dollar_clause0_87_loop
			var _dollar_clause1_88_loop int64 = unsigned_3_3
			_ = _dollar_clause1_88_loop
			if (((_dollar_clause0_87_loop) > (int64(0))) && ((_dollar_clause0_87_loop) <= (int64(2147483647)))) && ((_dollar_clause1_88_loop) == (int64(int32(_dollar_clause1_88_loop)))) {
				if (int64(1)) > (_dollar_clause0_87_loop) {
					__loop_res_165 = _dollar_clause1_88_loop
					goto __loop_done_165
				}
				scev_cnt := (uint64((_dollar_clause0_87_loop) - (int64(1)))) + (uint64(1))
				__loop_res_165 = int64(int32((uint64(_dollar_clause1_88_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_165
			}
			if ((_dollar_clause0_87_loop) == (int64(int32(_dollar_clause0_87_loop)))) && ((_dollar_clause1_88_loop) == (int64(int32(_dollar_clause1_88_loop)))) {
				_dollar_clause0_87_loop := int32(_dollar_clause0_87_loop)
				_dollar_clause1_88_loop := int32(_dollar_clause1_88_loop)
			go__go_86_163_2__i32:
				for {
					if false {
						continue go__go_86_163_2__i32
					}
					_dollar_clause0_87 := _dollar_clause0_87_loop
					_ = _dollar_clause0_87
					_dollar_clause1_88 := _dollar_clause1_88_loop
					_ = _dollar_clause1_88
					var __t164 int64
					{
						if (_dollar_clause0_87) == (int32(0)) {
							__t164 = int64(_dollar_clause1_88)
							goto end_branch_164__i32
						}
					}
					{
						_dollar_clause0_87_loop = (_dollar_clause0_87) - (int32(1))
						_dollar_clause1_88_loop = (_dollar_clause1_88) + (_dollar_clause0_87)
						continue go__go_86_163_2__i32
					}
				end_branch_164__i32:
					__loop_res_165 = __t164
					goto __loop_done_165
				}
			} else {
			go__go_86_163_2:
				for {
					if false {
						continue go__go_86_163_2
					}
					var _dollar_clause0_87 int64 = _dollar_clause0_87_loop
					_ = _dollar_clause0_87
					var _dollar_clause1_88 int64 = _dollar_clause1_88_loop
					_ = _dollar_clause1_88
					var __t164 int64
					{
						if (_dollar_clause0_87) == (int64(0)) {
							__t164 = _dollar_clause1_88
							goto end_branch_164
						}
					}
					{
						_dollar_clause0_87_loop = gopurs_runtime.IntSub(_dollar_clause0_87, int64(1))
						_dollar_clause1_88_loop = gopurs_runtime.IntAdd(_dollar_clause1_88, _dollar_clause0_87)
						continue go__go_86_163_2
					}
				end_branch_164:
					__loop_res_165 = __t164
					goto __loop_done_165
				}
			}
		}
	__loop_done_165:
		;
		__local_var_87_166 := __loop_res_165
		message_88_167 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(unsigned_3_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_87_166))
		result_89_168 := (__local_var_87_166) == (unsigned_3_3)
		_ = result_89_168
		__local_var_90_169 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_88_167))
		_ = __local_var_90_169
		var __t172 gopurs_runtime.Value
		if (result_89_168) != (true) {
			__t172 = gopurs_runtime.Apply(__local_var_90_169, gopurs_runtime.Value{})
		} else {
			__t172 = Get_Data_Unit_unit()
		}
		_unused21_91_171 := __t172
		_ = _unused21_91_171
		__ffi_effect_arg_174 := message_88_167
		__ffi_effect_arg_175 := result_89_168
		_unused103_91_170 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_174, __ffi_effect_arg_175)
		_ = _unused103_91_170
		__ffi_effect_arg_177 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_177)
	})
}

//go:noinline
func Call_Main___gopurs_cold_affine_accumulate(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop int64) int64 {
	if ((((_dollar_clause0_0_loop) > (int64(0))) && ((_dollar_clause0_0_loop) <= (int64(2147483647)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop))))) && ((_dollar_clause2_2_loop) == (int64(int32(_dollar_clause2_2_loop)))) {
		if (int64(1)) > (_dollar_clause0_0_loop) {
			return _dollar_clause1_1_loop
		}
		scev_cnt := (uint64((_dollar_clause0_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(_dollar_clause1_1_loop)) + ((scev_cnt) * (uint64(_dollar_clause2_2_loop)))))
	}
	if (((_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop))))) && ((_dollar_clause2_2_loop) == (int64(int32(_dollar_clause2_2_loop)))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
		_dollar_clause1_1_loop := int32(_dollar_clause1_1_loop)
		_dollar_clause2_2_loop := int32(_dollar_clause2_2_loop)
	accumulate__i32:
		for {
			if false {
				continue accumulate__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			_dollar_clause1_1 := _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			_dollar_clause2_2 := _dollar_clause2_2_loop
			_ = _dollar_clause2_2
			{
				if (_dollar_clause0_0) == (int32(0)) {
					return int64(_dollar_clause1_1)
				}
			}
			{
				_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
				_dollar_clause1_1_loop = (_dollar_clause1_1) + (_dollar_clause2_2)
				_dollar_clause2_2_loop = _dollar_clause2_2
				continue accumulate__i32
			}
		}
	} else {
	accumulate:
		for {
			if false {
				continue accumulate
			}
			var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			var _dollar_clause2_2 int64 = _dollar_clause2_2_loop
			_ = _dollar_clause2_2
			{
				if (_dollar_clause0_0) == (int64(0)) {
					return _dollar_clause1_1
				}
			}
			{
				_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, _dollar_clause2_2)
				_dollar_clause2_2_loop = _dollar_clause2_2
				continue accumulate
			}
		}
	}
}

func Call_Main_accumulate(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop int64) int64 {
	if ((uint64((_dollar_clause0_0_loop) - (1))) < (2147483647)) && ((_dollar_clause2_2_loop) == (int64(int32(_dollar_clause2_2_loop)))) {
		return int64(int32((uint64(_dollar_clause1_1_loop)) + ((uint64(_dollar_clause0_0_loop)) * (uint64(_dollar_clause2_2_loop)))))
	}
	return Call_Main___gopurs_cold_affine_accumulate(_dollar_clause0_0_loop, _dollar_clause1_1_loop, _dollar_clause2_2_loop)
}

func Call_Main_choose(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop int64) int64 {
	if (((_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop))))) && ((_dollar_clause2_2_loop) == (int64(int32(_dollar_clause2_2_loop)))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
		_dollar_clause1_1_loop := int32(_dollar_clause1_1_loop)
		_dollar_clause2_2_loop := int32(_dollar_clause2_2_loop)
	choose__i32:
		for {
			if false {
				continue choose__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			_dollar_clause1_1 := _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			_dollar_clause2_2 := _dollar_clause2_2_loop
			_ = _dollar_clause2_2
			{
				if (_dollar_clause0_0) == (int32(0)) {
					return int64(_dollar_clause1_1)
				}
			}
			{
				{
					if (_dollar_clause1_1) < (int32(0)) {
						_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
						_dollar_clause1_1_loop = (_dollar_clause1_1) - (_dollar_clause2_2)
						_dollar_clause2_2_loop = _dollar_clause2_2
						continue choose__i32
					}
				}
				{
					_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
					_dollar_clause1_1_loop = (_dollar_clause1_1) + (_dollar_clause2_2)
					_dollar_clause2_2_loop = _dollar_clause2_2
					continue choose__i32
				}
			}
		}
	} else {
	choose:
		for {
			if false {
				continue choose
			}
			var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			var _dollar_clause2_2 int64 = _dollar_clause2_2_loop
			_ = _dollar_clause2_2
			{
				if (_dollar_clause0_0) == (int64(0)) {
					return _dollar_clause1_1
				}
			}
			{
				{
					if (_dollar_clause1_1) < (int64(0)) {
						_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
						_dollar_clause1_1_loop = gopurs_runtime.IntSub(_dollar_clause1_1, _dollar_clause2_2)
						_dollar_clause2_2_loop = _dollar_clause2_2
						continue choose
					}
				}
				{
					_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
					_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, _dollar_clause2_2)
					_dollar_clause2_2_loop = _dollar_clause2_2
					continue choose
				}
			}
		}
	}
}

func Call_Main_shiftState(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
	if (_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
	shiftState__i32:
		for {
			if false {
				continue shiftState__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			{
				if (_dollar_clause0_0) == (int32(0)) {
					return _dollar_clause1_1
				}
			}
			{
				_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntZshr(_dollar_clause1_1, int64(0))
				continue shiftState__i32
			}
		}
	} else {
	shiftState:
		for {
			if false {
				continue shiftState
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
				_dollar_clause1_1_loop = gopurs_runtime.IntZshr(_dollar_clause1_1, int64(0))
				continue shiftState
			}
		}
	}
}

func Call_Main_divideState(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
	if (_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
	divideState__i32:
		for {
			if false {
				continue divideState__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			{
				if (_dollar_clause0_0) == (int32(0)) {
					return _dollar_clause1_1
				}
			}
			{
				_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntDiv(_dollar_clause1_1, int64(-1))
				continue divideState__i32
			}
		}
	} else {
	divideState:
		for {
			if false {
				continue divideState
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
				_dollar_clause1_1_loop = gopurs_runtime.IntDiv(_dollar_clause1_1, int64(-1))
				continue divideState
			}
		}
	}
}

func Call_Main_literalState(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
literalState:
	for {
		if false {
			continue literalState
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
			_dollar_clause1_1_loop = gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1))
			continue literalState
		}
	}
}

func Call_Main_literalStep(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
literalStep:
	for {
		if false {
			continue literalStep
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
			_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1)))
			continue literalStep
		}
	}
}

func Call_Main_literalCompare(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
literalCompare:
	for {
		if false {
			continue literalCompare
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
			{
				if (_dollar_clause1_1) < (gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1))) {
					_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
					_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, int64(1))
					continue literalCompare
				}
			}
			{
				_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntSub(_dollar_clause1_1, int64(1))
				continue literalCompare
			}
		}
	}
}

func Call_Main_localLoop(count_0 int64, initial_1 int64) int64 {
	{
		var _dollar_clause0_3_loop int64 = count_0
		_ = _dollar_clause0_3_loop
		var _dollar_clause1_4_loop int64 = initial_1
		_ = _dollar_clause1_4_loop
		if (((_dollar_clause0_3_loop) > (int64(0))) && ((_dollar_clause0_3_loop) <= (int64(2147483647)))) && ((_dollar_clause1_4_loop) == (int64(int32(_dollar_clause1_4_loop)))) {
			if (int64(1)) > (_dollar_clause0_3_loop) {
				return _dollar_clause1_4_loop
			}
			scev_cnt := (uint64((_dollar_clause0_3_loop) - (int64(1)))) + (uint64(1))
			return int64(int32((uint64(_dollar_clause1_4_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
		}
		if ((_dollar_clause0_3_loop) == (int64(int32(_dollar_clause0_3_loop)))) && ((_dollar_clause1_4_loop) == (int64(int32(_dollar_clause1_4_loop)))) {
			_dollar_clause0_3_loop := int32(_dollar_clause0_3_loop)
			_dollar_clause1_4_loop := int32(_dollar_clause1_4_loop)
		go__go_2_0_0__i32:
			for {
				if false {
					continue go__go_2_0_0__i32
				}
				_dollar_clause0_3 := _dollar_clause0_3_loop
				_ = _dollar_clause0_3
				_dollar_clause1_4 := _dollar_clause1_4_loop
				_ = _dollar_clause1_4
				{
					if (_dollar_clause0_3) == (int32(0)) {
						return int64(_dollar_clause1_4)
					}
				}
				{
					_dollar_clause0_3_loop = (_dollar_clause0_3) - (int32(1))
					_dollar_clause1_4_loop = (_dollar_clause1_4) + (_dollar_clause0_3)
					continue go__go_2_0_0__i32
				}
			}
		} else {
		go__go_2_0_0:
			for {
				if false {
					continue go__go_2_0_0
				}
				var _dollar_clause0_3 int64 = _dollar_clause0_3_loop
				_ = _dollar_clause0_3
				var _dollar_clause1_4 int64 = _dollar_clause1_4_loop
				_ = _dollar_clause1_4
				{
					if (_dollar_clause0_3) == (int64(0)) {
						return _dollar_clause1_4
					}
				}
				{
					_dollar_clause0_3_loop = gopurs_runtime.IntSub(_dollar_clause0_3, int64(1))
					_dollar_clause1_4_loop = gopurs_runtime.IntAdd(_dollar_clause1_4, _dollar_clause0_3)
					continue go__go_2_0_0
				}
			}
		}
	}
}

func BoxRec_Main_3885697700(orig GRec_Main_3885697700) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Int(orig.P_high), gopurs_runtime.Int(orig.P_low), gopurs_runtime.Int(orig.P_negative))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys4("count", "high", "low", "negative")
