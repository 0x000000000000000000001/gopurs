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

var cache_Main_bottom gopurs_runtime.Value
var once_Main_bottom sync.Once

func Get_Main_bottom() gopurs_runtime.Value {
	once_Main_bottom.Do(func() {
		cache_Main_bottom = gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal)
	})
	return cache_Main_bottom
}

func Get_Main_shiftState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_shiftState(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_localLoop() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, initial_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_localLoop(count_0_box.IntVal, initial_1_box.IntVal))
	})
}

func Get_Main_literalStep() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalStep(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_literalState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalState(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_literalCompare() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalCompare(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_divideState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_divideState(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_choose() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_choose(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box.IntVal))
	})
}

func Get_Main_accumulate() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_accumulate(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box.IntVal))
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
		v_2_1 := refRd_val_2
		unsigned_3_3 := gopurs_runtime.IntZshr(gopurs_runtime.RecordGet(v_2_1, "negative").IntVal, int64(0))
		_ = unsigned_3_3
		quotient_4_4 := func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "low" && recordReadGroup_keys.K1 == "negative" {
					return gopurs_runtime.IntDiv(recordReadGroup_value0, recordReadGroup_value1)
				}
			}
			return gopurs_runtime.IntDiv(gopurs_runtime.RecordGet(v_2_1, "low").IntVal, gopurs_runtime.RecordGet(v_2_1, "negative").IntVal)
		}(v_2_1)
		_ = quotient_4_4
		__local_var_5_5 := gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_1, "low").IntVal, int64(2))
		__local_var_6_6 := Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "high").IntVal, int64(1))
		result_7_7 := (__local_var_6_6) == (__local_var_5_5)
		_ = result_7_7
		message_8_8 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_5_5), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_6))
		__local_var_9_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_8))
		_ = __local_var_9_9
		var __t12 gopurs_runtime.Value
		if (result_7_7) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_9_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_dollar___unused_10_11 := __t12
		_ = _dollar___unused_10_11
		__ffi_effect_arg_14 := message_8_8
		__ffi_effect_arg_15 := result_7_7
		_dollar___unused_10_10 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _dollar___unused_10_10
		__local_var_11_16 := gopurs_runtime.IntSub(gopurs_runtime.RecordGet(v_2_1, "high").IntVal, int64(2))
		__local_var_12_17 := Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "low").IntVal, gopurs_runtime.RecordGet(v_2_1, "negative").IntVal)
		result_13_18 := (__local_var_12_17) == (__local_var_11_16)
		_ = result_13_18
		message_14_19 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_11_16), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_12_17))
		__local_var_15_20 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_19))
		_ = __local_var_15_20
		var __t23 gopurs_runtime.Value
		if (result_13_18) != (true) {
			__t23 = gopurs_runtime.Apply(__local_var_15_20, gopurs_runtime.Value{})
		} else {
			__t23 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_22 := __t23
		_ = _dollar___unused_16_22
		__ffi_effect_arg_25 := message_14_19
		__ffi_effect_arg_26 := result_13_18
		_dollar___unused_16_21 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_25, __ffi_effect_arg_26)
		_ = _dollar___unused_16_21
		__local_var_17_27 := Call_Main_accumulate(int64(0), unsigned_3_3, int64(1))
		result_18_28 := (__local_var_17_27) == (unsigned_3_3)
		_ = result_18_28
		message_19_29 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(unsigned_3_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_17_27))
		__local_var_20_30 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_29))
		_ = __local_var_20_30
		var __t33 gopurs_runtime.Value
		if (result_18_28) != (true) {
			__t33 = gopurs_runtime.Apply(__local_var_20_30, gopurs_runtime.Value{})
		} else {
			__t33 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_32 := __t33
		_ = _dollar___unused_21_32
		__ffi_effect_arg_35 := message_19_29
		__ffi_effect_arg_36 := result_18_28
		_dollar___unused_21_31 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_35, __ffi_effect_arg_36)
		_ = _dollar___unused_21_31
		__local_var_22_37 := Call_Main_accumulate(int64(0), quotient_4_4, int64(1))
		result_23_38 := (__local_var_22_37) == (quotient_4_4)
		_ = result_23_38
		message_24_39 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(quotient_4_4), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_22_37))
		__local_var_25_40 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_39))
		_ = __local_var_25_40
		var __t43 gopurs_runtime.Value
		if (result_23_38) != (true) {
			__t43 = gopurs_runtime.Apply(__local_var_25_40, gopurs_runtime.Value{})
		} else {
			__t43 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_42 := __t43
		_ = _dollar___unused_26_42
		__ffi_effect_arg_45 := message_24_39
		__ffi_effect_arg_46 := result_23_38
		_dollar___unused_26_41 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_45, __ffi_effect_arg_46)
		_ = _dollar___unused_26_41
		__local_var_27_47 := Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, unsigned_3_3, int64(1))
		result_28_48 := (__local_var_27_47) == (int64(2))
		_ = result_28_48
		message_29_49 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_27_47))
		__local_var_30_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_49))
		_ = __local_var_30_50
		var __t53 gopurs_runtime.Value
		if (result_28_48) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_30_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_dollar___unused_31_52 := __t53
		_ = _dollar___unused_31_52
		__ffi_effect_arg_55 := message_29_49
		__ffi_effect_arg_56 := result_28_48
		_dollar___unused_31_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _dollar___unused_31_51
		__local_var_32_57 := func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "count" && recordReadGroup_keys.K1 == "low" {
					return int64(int32((recordReadGroup_value1) + (recordReadGroup_value0)))
				}
			}
			return gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_1, "low").IntVal, gopurs_runtime.RecordGet(v_2_1, "count").IntVal)
		}(v_2_1)
		__local_var_33_58 := Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, quotient_4_4, int64(1))
		result_34_59 := (__local_var_33_58) == (__local_var_32_57)
		_ = result_34_59
		message_35_60 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_32_57), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_33_58))
		__local_var_36_61 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_60))
		_ = __local_var_36_61
		var __t64 gopurs_runtime.Value
		if (result_34_59) != (true) {
			__t64 = gopurs_runtime.Apply(__local_var_36_61, gopurs_runtime.Value{})
		} else {
			__t64 = Get_Data_Unit_unit()
		}
		_dollar___unused_37_63 := __t64
		_ = _dollar___unused_37_63
		__ffi_effect_arg_66 := message_35_60
		__ffi_effect_arg_67 := result_34_59
		_dollar___unused_37_62 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_66, __ffi_effect_arg_67)
		_ = _dollar___unused_37_62
		__local_var_38_68 := Call_Main_accumulate(int64(1), int64(1), unsigned_3_3)
		result_39_69 := (__local_var_38_68) == (int64(0))
		_ = result_39_69
		message_40_70 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_38_68))
		__local_var_41_71 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_40_70))
		_ = __local_var_41_71
		var __t74 gopurs_runtime.Value
		if (result_39_69) != (true) {
			__t74 = gopurs_runtime.Apply(__local_var_41_71, gopurs_runtime.Value{})
		} else {
			__t74 = Get_Data_Unit_unit()
		}
		_dollar___unused_42_73 := __t74
		_ = _dollar___unused_42_73
		__ffi_effect_arg_76 := message_40_70
		__ffi_effect_arg_77 := result_39_69
		_dollar___unused_42_72 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_76, __ffi_effect_arg_77)
		_ = _dollar___unused_42_72
		__local_var_43_78 := Call_Main_choose(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "high").IntVal, int64(1))
		result_44_79 := (__local_var_43_78) == (gopurs_runtime.RecordGet(v_2_1, "low").IntVal)
		_ = result_44_79
		message_45_80 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(v_2_1, "low").IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_43_78))
		__local_var_46_81 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_80))
		_ = __local_var_46_81
		var __t84 gopurs_runtime.Value
		if (result_44_79) != (true) {
			__t84 = gopurs_runtime.Apply(__local_var_46_81, gopurs_runtime.Value{})
		} else {
			__t84 = Get_Data_Unit_unit()
		}
		_dollar___unused_47_83 := __t84
		_ = _dollar___unused_47_83
		__ffi_effect_arg_86 := message_45_80
		__ffi_effect_arg_87 := result_44_79
		_dollar___unused_47_82 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_86, __ffi_effect_arg_87)
		_ = _dollar___unused_47_82
		__local_var_48_88 := Call_Main_shiftState(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "negative").IntVal)
		result_49_89 := (__local_var_48_88) == (unsigned_3_3)
		_ = result_49_89
		message_50_90 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(unsigned_3_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_48_88))
		__local_var_51_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_90))
		_ = __local_var_51_91
		var __t94 gopurs_runtime.Value
		if (result_49_89) != (true) {
			__t94 = gopurs_runtime.Apply(__local_var_51_91, gopurs_runtime.Value{})
		} else {
			__t94 = Get_Data_Unit_unit()
		}
		_dollar___unused_52_93 := __t94
		_ = _dollar___unused_52_93
		__ffi_effect_arg_96 := message_50_90
		__ffi_effect_arg_97 := result_49_89
		_dollar___unused_52_92 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_96, __ffi_effect_arg_97)
		_ = _dollar___unused_52_92
		__local_var_53_98 := Call_Main_divideState(int64(1), gopurs_runtime.RecordGet(v_2_1, "low").IntVal)
		result_54_99 := (__local_var_53_98) == (quotient_4_4)
		_ = result_54_99
		message_55_100 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(quotient_4_4), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_53_98))
		__local_var_56_101 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_55_100))
		_ = __local_var_56_101
		var __t104 gopurs_runtime.Value
		if (result_54_99) != (true) {
			__t104 = gopurs_runtime.Apply(__local_var_56_101, gopurs_runtime.Value{})
		} else {
			__t104 = Get_Data_Unit_unit()
		}
		_dollar___unused_57_103 := __t104
		_ = _dollar___unused_57_103
		__ffi_effect_arg_106 := message_55_100
		__ffi_effect_arg_107 := result_54_99
		_dollar___unused_57_102 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_106, __ffi_effect_arg_107)
		_ = _dollar___unused_57_102
		__local_var_58_108 := Call_Main_divideState(int64(2), gopurs_runtime.RecordGet(v_2_1, "low").IntVal)
		result_59_109 := (__local_var_58_108) == (gopurs_runtime.RecordGet(v_2_1, "low").IntVal)
		_ = result_59_109
		message_60_110 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(v_2_1, "low").IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_58_108))
		__local_var_61_111 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_110))
		_ = __local_var_61_111
		var __t114 gopurs_runtime.Value
		if (result_59_109) != (true) {
			__t114 = gopurs_runtime.Apply(__local_var_61_111, gopurs_runtime.Value{})
		} else {
			__t114 = Get_Data_Unit_unit()
		}
		_dollar___unused_62_113 := __t114
		_ = _dollar___unused_62_113
		__ffi_effect_arg_116 := message_60_110
		__ffi_effect_arg_117 := result_59_109
		_dollar___unused_62_112 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_116, __ffi_effect_arg_117)
		_ = _dollar___unused_62_112
		__local_var_63_118 := Call_Main_literalState(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, int64(0))
		result_64_119 := (__local_var_63_118) == (quotient_4_4)
		_ = result_64_119
		message_65_120 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(quotient_4_4), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_63_118))
		__local_var_66_121 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_65_120))
		_ = __local_var_66_121
		var __t124 gopurs_runtime.Value
		if (result_64_119) != (true) {
			__t124 = gopurs_runtime.Apply(__local_var_66_121, gopurs_runtime.Value{})
		} else {
			__t124 = Get_Data_Unit_unit()
		}
		_dollar___unused_67_123 := __t124
		_ = _dollar___unused_67_123
		__ffi_effect_arg_126 := message_65_120
		__ffi_effect_arg_127 := result_64_119
		_dollar___unused_67_122 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_126, __ffi_effect_arg_127)
		_ = _dollar___unused_67_122
		__local_var_68_128 := Call_Main_literalStep(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "high").IntVal)
		result_69_129 := (__local_var_68_128) == (int64(-1))
		_ = result_69_129
		message_70_130 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_68_128))
		__local_var_71_131 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_130))
		_ = __local_var_71_131
		var __t134 gopurs_runtime.Value
		if (result_69_129) != (true) {
			__t134 = gopurs_runtime.Apply(__local_var_71_131, gopurs_runtime.Value{})
		} else {
			__t134 = Get_Data_Unit_unit()
		}
		_dollar___unused_72_133 := __t134
		_ = _dollar___unused_72_133
		__ffi_effect_arg_136 := message_70_130
		__ffi_effect_arg_137 := result_69_129
		_dollar___unused_72_132 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_136, __ffi_effect_arg_137)
		_ = _dollar___unused_72_132
		__local_var_73_138 := gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_1, "low").IntVal, int64(2))
		__local_var_74_139 := Call_Main_literalCompare(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "high").IntVal)
		result_75_140 := (__local_var_74_139) == (__local_var_73_138)
		_ = result_75_140
		message_76_141 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_73_138), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_74_139))
		__local_var_77_142 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_76_141))
		_ = __local_var_77_142
		var __t145 gopurs_runtime.Value
		if (result_75_140) != (true) {
			__t145 = gopurs_runtime.Apply(__local_var_77_142, gopurs_runtime.Value{})
		} else {
			__t145 = Get_Data_Unit_unit()
		}
		_dollar___unused_78_144 := __t145
		_ = _dollar___unused_78_144
		__ffi_effect_arg_147 := message_76_141
		__ffi_effect_arg_148 := result_75_140
		_dollar___unused_78_143 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_147, __ffi_effect_arg_148)
		_ = _dollar___unused_78_143
		__local_var_79_149 := gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_1, "low").IntVal, int64(5))
		_ = __local_var_79_149
		var __loop_res_152 int64
		{
			var v_81_loop int64 = gopurs_runtime.RecordGet(v_2_1, "count").IntVal
			_ = v_81_loop
			var v1_82_loop int64 = gopurs_runtime.RecordGet(v_2_1, "high").IntVal
			_ = v1_82_loop
			if (((v_81_loop) > (int64(0))) && ((v_81_loop) <= (int64(2147483647)))) && ((v1_82_loop) == (int64(int32(v1_82_loop)))) {
				if (int64(1)) > (v_81_loop) {
					__loop_res_152 = v1_82_loop
					goto __loop_done_152
				}
				scev_cnt := (uint64((v_81_loop) - (int64(1)))) + (uint64(1))
				__loop_res_152 = int64(int32((uint64(v1_82_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_152
			}
			if ((v_81_loop) == (int64(int32(v_81_loop)))) && ((v1_82_loop) == (int64(int32(v1_82_loop)))) {
				v_81_loop := int32(v_81_loop)
				v1_82_loop := int32(v1_82_loop)
			go__go_80_150_1__i32:
				for {
					if false {
						continue go__go_80_150_1__i32
					}
					v_81 := v_81_loop
					_ = v_81
					v1_82 := v1_82_loop
					_ = v1_82
					var __t151 int64
					{
						if (v_81) == (int32(0)) {
							__t151 = int64(v1_82)
							goto end_branch_151__i32
						}
					}
					{
						v_81_loop = (v_81) - (int32(1))
						v1_82_loop = (v1_82) + (v_81)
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
					var v_81 int64 = v_81_loop
					_ = v_81
					var v1_82 int64 = v1_82_loop
					_ = v1_82
					var __t151 int64
					{
						if (v_81) == (int64(0)) {
							__t151 = v1_82
							goto end_branch_151
						}
					}
					{
						v_81_loop = gopurs_runtime.IntSub(v_81, int64(1))
						v1_82_loop = gopurs_runtime.IntAdd(v1_82, v_81)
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
		result_82_154 := (__local_var_81_153) == (__local_var_79_149)
		_ = result_82_154
		message_83_155 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_79_149), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_81_153))
		__local_var_84_156 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_83_155))
		_ = __local_var_84_156
		var __t159 gopurs_runtime.Value
		if (result_82_154) != (true) {
			__t159 = gopurs_runtime.Apply(__local_var_84_156, gopurs_runtime.Value{})
		} else {
			__t159 = Get_Data_Unit_unit()
		}
		_dollar___unused_85_158 := __t159
		_ = _dollar___unused_85_158
		__ffi_effect_arg_161 := message_83_155
		__ffi_effect_arg_162 := result_82_154
		_dollar___unused_85_157 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_161, __ffi_effect_arg_162)
		_ = _dollar___unused_85_157
		var __loop_res_165 int64
		{
			var v_87_loop int64 = int64(0)
			_ = v_87_loop
			var v1_88_loop int64 = unsigned_3_3
			_ = v1_88_loop
			if (((v_87_loop) > (int64(0))) && ((v_87_loop) <= (int64(2147483647)))) && ((v1_88_loop) == (int64(int32(v1_88_loop)))) {
				if (int64(1)) > (v_87_loop) {
					__loop_res_165 = v1_88_loop
					goto __loop_done_165
				}
				scev_cnt := (uint64((v_87_loop) - (int64(1)))) + (uint64(1))
				__loop_res_165 = int64(int32((uint64(v1_88_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_165
			}
			if ((v_87_loop) == (int64(int32(v_87_loop)))) && ((v1_88_loop) == (int64(int32(v1_88_loop)))) {
				v_87_loop := int32(v_87_loop)
				v1_88_loop := int32(v1_88_loop)
			go__go_86_163_2__i32:
				for {
					if false {
						continue go__go_86_163_2__i32
					}
					v_87 := v_87_loop
					_ = v_87
					v1_88 := v1_88_loop
					_ = v1_88
					var __t164 int64
					{
						if (v_87) == (int32(0)) {
							__t164 = int64(v1_88)
							goto end_branch_164__i32
						}
					}
					{
						v_87_loop = (v_87) - (int32(1))
						v1_88_loop = (v1_88) + (v_87)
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
					var v_87 int64 = v_87_loop
					_ = v_87
					var v1_88 int64 = v1_88_loop
					_ = v1_88
					var __t164 int64
					{
						if (v_87) == (int64(0)) {
							__t164 = v1_88
							goto end_branch_164
						}
					}
					{
						v_87_loop = gopurs_runtime.IntSub(v_87, int64(1))
						v1_88_loop = gopurs_runtime.IntAdd(v1_88, v_87)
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
		result_88_167 := (__local_var_87_166) == (unsigned_3_3)
		_ = result_88_167
		message_89_168 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(unsigned_3_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_87_166))
		__local_var_90_169 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_89_168))
		_ = __local_var_90_169
		var __t172 gopurs_runtime.Value
		if (result_88_167) != (true) {
			__t172 = gopurs_runtime.Apply(__local_var_90_169, gopurs_runtime.Value{})
		} else {
			__t172 = Get_Data_Unit_unit()
		}
		_dollar___unused_91_171 := __t172
		_ = _dollar___unused_91_171
		__ffi_effect_arg_174 := message_89_168
		__ffi_effect_arg_175 := result_88_167
		_dollar___unused_91_170 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_174, __ffi_effect_arg_175)
		_ = _dollar___unused_91_170
		__ffi_effect_arg_177 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_177)
	})
}

func Call_Main_shiftState(v_0_loop int64, v1_1_loop int64) int64 {
	if (v_0_loop) == (int64(int32(v_0_loop))) {
		v_0_loop := int32(v_0_loop)
	shiftState__i32:
		for {
			if false {
				continue shiftState__i32
			}
			v_0 := v_0_loop
			_ = v_0
			var v1_1 int64 = v1_1_loop
			_ = v1_1
			{
				if (v_0) == (int32(0)) {
					return v1_1
				}
			}
			{
				v_0_loop = (v_0) - (int32(1))
				v1_1_loop = gopurs_runtime.IntZshr(v1_1, int64(0))
				continue shiftState__i32
			}
		}
	} else {
	shiftState:
		for {
			if false {
				continue shiftState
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
				v1_1_loop = gopurs_runtime.IntZshr(v1_1, int64(0))
				continue shiftState
			}
		}
	}
}

func Call_Main_localLoop(count_0 int64, initial_1 int64) int64 {
	{
		var v_3_loop int64 = count_0
		_ = v_3_loop
		var v1_4_loop int64 = initial_1
		_ = v1_4_loop
		if (((v_3_loop) > (int64(0))) && ((v_3_loop) <= (int64(2147483647)))) && ((v1_4_loop) == (int64(int32(v1_4_loop)))) {
			if (int64(1)) > (v_3_loop) {
				return v1_4_loop
			}
			scev_cnt := (uint64((v_3_loop) - (int64(1)))) + (uint64(1))
			return int64(int32((uint64(v1_4_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
		}
		if ((v_3_loop) == (int64(int32(v_3_loop)))) && ((v1_4_loop) == (int64(int32(v1_4_loop)))) {
			v_3_loop := int32(v_3_loop)
			v1_4_loop := int32(v1_4_loop)
		go__go_2_0_0__i32:
			for {
				if false {
					continue go__go_2_0_0__i32
				}
				v_3 := v_3_loop
				_ = v_3
				v1_4 := v1_4_loop
				_ = v1_4
				{
					if (v_3) == (int32(0)) {
						return int64(v1_4)
					}
				}
				{
					v_3_loop = (v_3) - (int32(1))
					v1_4_loop = (v1_4) + (v_3)
					continue go__go_2_0_0__i32
				}
			}
		} else {
		go__go_2_0_0:
			for {
				if false {
					continue go__go_2_0_0
				}
				var v_3 int64 = v_3_loop
				_ = v_3
				var v1_4 int64 = v1_4_loop
				_ = v1_4
				{
					if (v_3) == (int64(0)) {
						return v1_4
					}
				}
				{
					v_3_loop = gopurs_runtime.IntSub(v_3, int64(1))
					v1_4_loop = gopurs_runtime.IntAdd(v1_4, v_3)
					continue go__go_2_0_0
				}
			}
		}
	}
}

func Call_Main_literalStep(v_0_loop int64, v1_1_loop int64) int64 {
literalStep:
	for {
		if false {
			continue literalStep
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
			v1_1_loop = gopurs_runtime.IntAdd(v1_1, gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1)))
			continue literalStep
		}
	}
}

func Call_Main_literalState(v_0_loop int64, v1_1_loop int64) int64 {
literalState:
	for {
		if false {
			continue literalState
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
			v1_1_loop = gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1))
			continue literalState
		}
	}
}

func Call_Main_literalCompare(v_0_loop int64, v1_1_loop int64) int64 {
literalCompare:
	for {
		if false {
			continue literalCompare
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
			{
				if (v1_1) < (gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1))) {
					v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
					v1_1_loop = gopurs_runtime.IntAdd(v1_1, int64(1))
					continue literalCompare
				}
			}
			{
				v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
				v1_1_loop = gopurs_runtime.IntSub(v1_1, int64(1))
				continue literalCompare
			}
		}
	}
}

func Call_Main_divideState(v_0_loop int64, v1_1_loop int64) int64 {
	if (v_0_loop) == (int64(int32(v_0_loop))) {
		v_0_loop := int32(v_0_loop)
	divideState__i32:
		for {
			if false {
				continue divideState__i32
			}
			v_0 := v_0_loop
			_ = v_0
			var v1_1 int64 = v1_1_loop
			_ = v1_1
			{
				if (v_0) == (int32(0)) {
					return v1_1
				}
			}
			{
				v_0_loop = (v_0) - (int32(1))
				v1_1_loop = gopurs_runtime.IntDiv(v1_1, int64(-1))
				continue divideState__i32
			}
		}
	} else {
	divideState:
		for {
			if false {
				continue divideState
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
				v1_1_loop = gopurs_runtime.IntDiv(v1_1, int64(-1))
				continue divideState
			}
		}
	}
}

func Call_Main_choose(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if (((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop))))) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		v_0_loop := int32(v_0_loop)
		v1_1_loop := int32(v1_1_loop)
		v2_2_loop := int32(v2_2_loop)
	choose__i32:
		for {
			if false {
				continue choose__i32
			}
			v_0 := v_0_loop
			_ = v_0
			v1_1 := v1_1_loop
			_ = v1_1
			v2_2 := v2_2_loop
			_ = v2_2
			{
				if (v_0) == (int32(0)) {
					return int64(v1_1)
				}
			}
			{
				{
					if (v1_1) < (int32(0)) {
						v_0_loop = (v_0) - (int32(1))
						v1_1_loop = (v1_1) - (v2_2)
						v2_2_loop = v2_2
						continue choose__i32
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = (v1_1) + (v2_2)
					v2_2_loop = v2_2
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
			var v_0 int64 = v_0_loop
			_ = v_0
			var v1_1 int64 = v1_1_loop
			_ = v1_1
			var v2_2 int64 = v2_2_loop
			_ = v2_2
			{
				if (v_0) == (int64(0)) {
					return v1_1
				}
			}
			{
				{
					if (v1_1) < (int64(0)) {
						v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
						v1_1_loop = gopurs_runtime.IntSub(v1_1, v2_2)
						v2_2_loop = v2_2
						continue choose
					}
				}
				{
					v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
					v1_1_loop = gopurs_runtime.IntAdd(v1_1, v2_2)
					v2_2_loop = v2_2
					continue choose
				}
			}
		}
	}
}

//go:noinline
func Call_Main___gopurs_cold_affine_accumulate(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((((v_0_loop) > (int64(0))) && ((v_0_loop) <= (int64(2147483647)))) && ((v1_1_loop) == (int64(int32(v1_1_loop))))) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		if (int64(1)) > (v_0_loop) {
			return v1_1_loop
		}
		scev_cnt := (uint64((v_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(v1_1_loop)) + ((scev_cnt) * (uint64(v2_2_loop)))))
	}
	if (((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop))))) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		v_0_loop := int32(v_0_loop)
		v1_1_loop := int32(v1_1_loop)
		v2_2_loop := int32(v2_2_loop)
	accumulate__i32:
		for {
			if false {
				continue accumulate__i32
			}
			v_0 := v_0_loop
			_ = v_0
			v1_1 := v1_1_loop
			_ = v1_1
			v2_2 := v2_2_loop
			_ = v2_2
			{
				if (v_0) == (int32(0)) {
					return int64(v1_1)
				}
			}
			{
				v_0_loop = (v_0) - (int32(1))
				v1_1_loop = (v1_1) + (v2_2)
				v2_2_loop = v2_2
				continue accumulate__i32
			}
		}
	} else {
	accumulate:
		for {
			if false {
				continue accumulate
			}
			var v_0 int64 = v_0_loop
			_ = v_0
			var v1_1 int64 = v1_1_loop
			_ = v1_1
			var v2_2 int64 = v2_2_loop
			_ = v2_2
			{
				if (v_0) == (int64(0)) {
					return v1_1
				}
			}
			{
				v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
				v1_1_loop = gopurs_runtime.IntAdd(v1_1, v2_2)
				v2_2_loop = v2_2
				continue accumulate
			}
		}
	}
}

func Call_Main_accumulate(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((uint64((v_0_loop) - (1))) < (2147483647)) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		return int64(int32((uint64(v1_1_loop)) + ((uint64(v_0_loop)) * (uint64(v2_2_loop)))))
	}
	return Call_Main___gopurs_cold_affine_accumulate(v_0_loop, v1_1_loop, v2_2_loop)
}

func BoxRec_Main_3885697700(orig GRec_Main_3885697700) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Int(orig.P_high), gopurs_runtime.Int(orig.P_low), gopurs_runtime.Int(orig.P_negative))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys4("count", "high", "low", "negative")
