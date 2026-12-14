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
		input_0_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_3885697700(GRec_Main_3885697700{int64(3), Get_Data_Bounded_topInt().IntVal, Get_Data_Bounded_bottomInt().IntVal, int64(-1)}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_0_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		v_1_1 := refRd_val_2
		unsigned_2_3 := gopurs_runtime.IntZshr(gopurs_runtime.RecordGet(v_1_1, "negative").IntVal, int64(0))
		_ = unsigned_2_3
		quotient_3_4 := func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "low" && recordReadGroup_keys.K1 == "negative" {
					return gopurs_runtime.IntDiv(recordReadGroup_value0, recordReadGroup_value1)
				}
			}
			return gopurs_runtime.IntDiv(gopurs_runtime.RecordGet(v_1_1, "low").IntVal, gopurs_runtime.RecordGet(v_1_1, "negative").IntVal)
		}(v_1_1)
		_ = quotient_3_4
		__local_var_4_5 := gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_1_1, "low").IntVal, int64(2))
		__local_var_5_6 := Call_Main_accumulate(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "high").IntVal, int64(1))
		result_6_7 := (__local_var_5_6) == (__local_var_4_5)
		_ = result_6_7
		message_7_8 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_4_5), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_5_6))
		__local_var_8_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_8))
		_ = __local_var_8_9
		var __t12 gopurs_runtime.Value
		if (result_6_7) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_8_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_11 := __t12
		_ = _dollar___unused_9_11
		_dollar___unused_9_10 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_7_8), gopurs_runtime.Bool(result_6_7), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		__local_var_10_13 := gopurs_runtime.IntSub(gopurs_runtime.RecordGet(v_1_1, "high").IntVal, int64(2))
		__local_var_11_14 := Call_Main_accumulate(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "low").IntVal, gopurs_runtime.RecordGet(v_1_1, "negative").IntVal)
		result_12_15 := (__local_var_11_14) == (__local_var_10_13)
		_ = result_12_15
		message_13_16 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_10_13), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_11_14))
		__local_var_14_17 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_16))
		_ = __local_var_14_17
		var __t20 gopurs_runtime.Value
		if (result_12_15) != (true) {
			__t20 = gopurs_runtime.Apply(__local_var_14_17, gopurs_runtime.Value{})
		} else {
			__t20 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_19 := __t20
		_ = _dollar___unused_15_19
		_dollar___unused_15_18 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_13_16), gopurs_runtime.Bool(result_12_15), gopurs_runtime.Value{})
		_ = _dollar___unused_15_18
		__local_var_16_21 := Call_Main_accumulate(int64(0), unsigned_2_3, int64(1))
		result_17_22 := (__local_var_16_21) == (unsigned_2_3)
		_ = result_17_22
		message_18_23 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(unsigned_2_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_16_21))
		__local_var_19_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_23))
		_ = __local_var_19_24
		var __t27 gopurs_runtime.Value
		if (result_17_22) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_19_24, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_dollar___unused_20_26 := __t27
		_ = _dollar___unused_20_26
		_dollar___unused_20_25 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_18_23), gopurs_runtime.Bool(result_17_22), gopurs_runtime.Value{})
		_ = _dollar___unused_20_25
		__local_var_21_28 := Call_Main_accumulate(int64(0), quotient_3_4, int64(1))
		result_22_29 := (__local_var_21_28) == (quotient_3_4)
		_ = result_22_29
		message_23_30 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(quotient_3_4), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_21_28))
		__local_var_24_31 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_30))
		_ = __local_var_24_31
		var __t34 gopurs_runtime.Value
		if (result_22_29) != (true) {
			__t34 = gopurs_runtime.Apply(__local_var_24_31, gopurs_runtime.Value{})
		} else {
			__t34 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_33 := __t34
		_ = _dollar___unused_25_33
		_dollar___unused_25_32 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_30), gopurs_runtime.Bool(result_22_29), gopurs_runtime.Value{})
		_ = _dollar___unused_25_32
		__local_var_26_35 := Call_Main_accumulate(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, unsigned_2_3, int64(1))
		result_27_36 := (__local_var_26_35) == (int64(2))
		_ = result_27_36
		message_28_37 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_26_35))
		__local_var_29_38 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_37))
		_ = __local_var_29_38
		var __t41 gopurs_runtime.Value
		if (result_27_36) != (true) {
			__t41 = gopurs_runtime.Apply(__local_var_29_38, gopurs_runtime.Value{})
		} else {
			__t41 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_40 := __t41
		_ = _dollar___unused_30_40
		_dollar___unused_30_39 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_37), gopurs_runtime.Bool(result_27_36), gopurs_runtime.Value{})
		_ = _dollar___unused_30_39
		__local_var_31_42 := func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "count" && recordReadGroup_keys.K1 == "low" {
					return int64(int32((recordReadGroup_value1) + (recordReadGroup_value0)))
				}
			}
			return gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_1_1, "low").IntVal, gopurs_runtime.RecordGet(v_1_1, "count").IntVal)
		}(v_1_1)
		__local_var_32_43 := Call_Main_accumulate(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, quotient_3_4, int64(1))
		result_33_44 := (__local_var_32_43) == (__local_var_31_42)
		_ = result_33_44
		message_34_45 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_31_42), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_32_43))
		__local_var_35_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_45))
		_ = __local_var_35_46
		var __t49 gopurs_runtime.Value
		if (result_33_44) != (true) {
			__t49 = gopurs_runtime.Apply(__local_var_35_46, gopurs_runtime.Value{})
		} else {
			__t49 = Get_Data_Unit_unit()
		}
		_dollar___unused_36_48 := __t49
		_ = _dollar___unused_36_48
		_dollar___unused_36_47 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_34_45), gopurs_runtime.Bool(result_33_44), gopurs_runtime.Value{})
		_ = _dollar___unused_36_47
		__local_var_37_50 := Call_Main_accumulate(int64(1), int64(1), unsigned_2_3)
		result_38_51 := (__local_var_37_50) == (int64(0))
		_ = result_38_51
		message_39_52 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_37_50))
		__local_var_40_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_39_52))
		_ = __local_var_40_53
		var __t56 gopurs_runtime.Value
		if (result_38_51) != (true) {
			__t56 = gopurs_runtime.Apply(__local_var_40_53, gopurs_runtime.Value{})
		} else {
			__t56 = Get_Data_Unit_unit()
		}
		_dollar___unused_41_55 := __t56
		_ = _dollar___unused_41_55
		_dollar___unused_41_54 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_39_52), gopurs_runtime.Bool(result_38_51), gopurs_runtime.Value{})
		_ = _dollar___unused_41_54
		__local_var_42_57 := Call_Main_choose(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "high").IntVal, int64(1))
		result_43_58 := (__local_var_42_57) == (gopurs_runtime.RecordGet(v_1_1, "low").IntVal)
		_ = result_43_58
		message_44_59 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(v_1_1, "low").IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_42_57))
		__local_var_45_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_59))
		_ = __local_var_45_60
		var __t63 gopurs_runtime.Value
		if (result_43_58) != (true) {
			__t63 = gopurs_runtime.Apply(__local_var_45_60, gopurs_runtime.Value{})
		} else {
			__t63 = Get_Data_Unit_unit()
		}
		_dollar___unused_46_62 := __t63
		_ = _dollar___unused_46_62
		_dollar___unused_46_61 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_44_59), gopurs_runtime.Bool(result_43_58), gopurs_runtime.Value{})
		_ = _dollar___unused_46_61
		__local_var_47_64 := Call_Main_shiftState(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "negative").IntVal)
		result_48_65 := (__local_var_47_64) == (unsigned_2_3)
		_ = result_48_65
		message_49_66 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(unsigned_2_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_47_64))
		__local_var_50_67 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_66))
		_ = __local_var_50_67
		var __t70 gopurs_runtime.Value
		if (result_48_65) != (true) {
			__t70 = gopurs_runtime.Apply(__local_var_50_67, gopurs_runtime.Value{})
		} else {
			__t70 = Get_Data_Unit_unit()
		}
		_dollar___unused_51_69 := __t70
		_ = _dollar___unused_51_69
		_dollar___unused_51_68 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_49_66), gopurs_runtime.Bool(result_48_65), gopurs_runtime.Value{})
		_ = _dollar___unused_51_68
		__local_var_52_71 := Call_Main_divideState(int64(1), gopurs_runtime.RecordGet(v_1_1, "low").IntVal)
		result_53_72 := (__local_var_52_71) == (quotient_3_4)
		_ = result_53_72
		message_54_73 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(quotient_3_4), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_52_71))
		__local_var_55_74 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_73))
		_ = __local_var_55_74
		var __t77 gopurs_runtime.Value
		if (result_53_72) != (true) {
			__t77 = gopurs_runtime.Apply(__local_var_55_74, gopurs_runtime.Value{})
		} else {
			__t77 = Get_Data_Unit_unit()
		}
		_dollar___unused_56_76 := __t77
		_ = _dollar___unused_56_76
		_dollar___unused_56_75 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_54_73), gopurs_runtime.Bool(result_53_72), gopurs_runtime.Value{})
		_ = _dollar___unused_56_75
		__local_var_57_78 := Call_Main_divideState(int64(2), gopurs_runtime.RecordGet(v_1_1, "low").IntVal)
		result_58_79 := (__local_var_57_78) == (gopurs_runtime.RecordGet(v_1_1, "low").IntVal)
		_ = result_58_79
		message_59_80 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(v_1_1, "low").IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_57_78))
		__local_var_60_81 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_59_80))
		_ = __local_var_60_81
		var __t84 gopurs_runtime.Value
		if (result_58_79) != (true) {
			__t84 = gopurs_runtime.Apply(__local_var_60_81, gopurs_runtime.Value{})
		} else {
			__t84 = Get_Data_Unit_unit()
		}
		_dollar___unused_61_83 := __t84
		_ = _dollar___unused_61_83
		_dollar___unused_61_82 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_59_80), gopurs_runtime.Bool(result_58_79), gopurs_runtime.Value{})
		_ = _dollar___unused_61_82
		__local_var_62_85 := Call_Main_literalState(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, int64(0))
		result_63_86 := (__local_var_62_85) == (quotient_3_4)
		_ = result_63_86
		message_64_87 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(quotient_3_4), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_62_85))
		__local_var_65_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_64_87))
		_ = __local_var_65_88
		var __t91 gopurs_runtime.Value
		if (result_63_86) != (true) {
			__t91 = gopurs_runtime.Apply(__local_var_65_88, gopurs_runtime.Value{})
		} else {
			__t91 = Get_Data_Unit_unit()
		}
		_dollar___unused_66_90 := __t91
		_ = _dollar___unused_66_90
		_dollar___unused_66_89 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_64_87), gopurs_runtime.Bool(result_63_86), gopurs_runtime.Value{})
		_ = _dollar___unused_66_89
		__local_var_67_92 := Call_Main_literalStep(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "high").IntVal)
		result_68_93 := (__local_var_67_92) == (int64(-1))
		_ = result_68_93
		message_69_94 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_67_92))
		__local_var_70_95 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_69_94))
		_ = __local_var_70_95
		var __t98 gopurs_runtime.Value
		if (result_68_93) != (true) {
			__t98 = gopurs_runtime.Apply(__local_var_70_95, gopurs_runtime.Value{})
		} else {
			__t98 = Get_Data_Unit_unit()
		}
		_dollar___unused_71_97 := __t98
		_ = _dollar___unused_71_97
		_dollar___unused_71_96 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_69_94), gopurs_runtime.Bool(result_68_93), gopurs_runtime.Value{})
		_ = _dollar___unused_71_96
		__local_var_72_99 := gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_1_1, "low").IntVal, int64(2))
		__local_var_73_100 := Call_Main_literalCompare(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "high").IntVal)
		result_74_101 := (__local_var_73_100) == (__local_var_72_99)
		_ = result_74_101
		message_75_102 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_72_99), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_73_100))
		__local_var_76_103 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_102))
		_ = __local_var_76_103
		var __t106 gopurs_runtime.Value
		if (result_74_101) != (true) {
			__t106 = gopurs_runtime.Apply(__local_var_76_103, gopurs_runtime.Value{})
		} else {
			__t106 = Get_Data_Unit_unit()
		}
		_dollar___unused_77_105 := __t106
		_ = _dollar___unused_77_105
		_dollar___unused_77_104 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_75_102), gopurs_runtime.Bool(result_74_101), gopurs_runtime.Value{})
		_ = _dollar___unused_77_104
		__local_var_78_107 := gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_1_1, "low").IntVal, int64(5))
		_ = __local_var_78_107
		var __loop_res_110 int64
		{
			var v_80_loop int64 = gopurs_runtime.RecordGet(v_1_1, "count").IntVal
			_ = v_80_loop
			var v1_81_loop int64 = gopurs_runtime.RecordGet(v_1_1, "high").IntVal
			_ = v1_81_loop
			if (((v_80_loop) > (int64(0))) && ((v_80_loop) <= (int64(2147483647)))) && ((v1_81_loop) == (int64(int32(v1_81_loop)))) {
				if (int64(1)) > (v_80_loop) {
					__loop_res_110 = v1_81_loop
					goto __loop_done_110
				}
				scev_cnt := (uint64((v_80_loop) - (int64(1)))) + (uint64(1))
				__loop_res_110 = int64(int32((uint64(v1_81_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_110
			}
			if ((v_80_loop) == (int64(int32(v_80_loop)))) && ((v1_81_loop) == (int64(int32(v1_81_loop)))) {
				v_80_loop := int32(v_80_loop)
				v1_81_loop := int32(v1_81_loop)
			go__go_79_108_1__i32:
				for {
					if false {
						continue go__go_79_108_1__i32
					}
					v_80 := v_80_loop
					_ = v_80
					v1_81 := v1_81_loop
					_ = v1_81
					var __t109 int64
					{
						if (v_80) == (int32(0)) {
							__t109 = int64(v1_81)
							goto end_branch_109__i32
						}
					}
					{
						v_80_loop = (v_80) - (int32(1))
						v1_81_loop = (v1_81) + (v_80)
						continue go__go_79_108_1__i32
					}
				end_branch_109__i32:
					__loop_res_110 = __t109
					goto __loop_done_110
				}
			} else {
			go__go_79_108_1:
				for {
					if false {
						continue go__go_79_108_1
					}
					var v_80 int64 = v_80_loop
					_ = v_80
					var v1_81 int64 = v1_81_loop
					_ = v1_81
					var __t109 int64
					{
						if (v_80) == (int64(0)) {
							__t109 = v1_81
							goto end_branch_109
						}
					}
					{
						v_80_loop = gopurs_runtime.IntSub(v_80, int64(1))
						v1_81_loop = gopurs_runtime.IntAdd(v1_81, v_80)
						continue go__go_79_108_1
					}
				end_branch_109:
					__loop_res_110 = __t109
					goto __loop_done_110
				}
			}
		}
	__loop_done_110:
		;
		__local_var_80_111 := __loop_res_110
		result_81_112 := (__local_var_80_111) == (__local_var_78_107)
		_ = result_81_112
		message_82_113 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_78_107), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_80_111))
		__local_var_83_114 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_82_113))
		_ = __local_var_83_114
		var __t117 gopurs_runtime.Value
		if (result_81_112) != (true) {
			__t117 = gopurs_runtime.Apply(__local_var_83_114, gopurs_runtime.Value{})
		} else {
			__t117 = Get_Data_Unit_unit()
		}
		_dollar___unused_84_116 := __t117
		_ = _dollar___unused_84_116
		_dollar___unused_84_115 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_82_113), gopurs_runtime.Bool(result_81_112), gopurs_runtime.Value{})
		_ = _dollar___unused_84_115
		var __loop_res_120 int64
		{
			var v_86_loop int64 = int64(0)
			_ = v_86_loop
			var v1_87_loop int64 = unsigned_2_3
			_ = v1_87_loop
			if (((v_86_loop) > (int64(0))) && ((v_86_loop) <= (int64(2147483647)))) && ((v1_87_loop) == (int64(int32(v1_87_loop)))) {
				if (int64(1)) > (v_86_loop) {
					__loop_res_120 = v1_87_loop
					goto __loop_done_120
				}
				scev_cnt := (uint64((v_86_loop) - (int64(1)))) + (uint64(1))
				__loop_res_120 = int64(int32((uint64(v1_87_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_120
			}
			if ((v_86_loop) == (int64(int32(v_86_loop)))) && ((v1_87_loop) == (int64(int32(v1_87_loop)))) {
				v_86_loop := int32(v_86_loop)
				v1_87_loop := int32(v1_87_loop)
			go__go_85_118_2__i32:
				for {
					if false {
						continue go__go_85_118_2__i32
					}
					v_86 := v_86_loop
					_ = v_86
					v1_87 := v1_87_loop
					_ = v1_87
					var __t119 int64
					{
						if (v_86) == (int32(0)) {
							__t119 = int64(v1_87)
							goto end_branch_119__i32
						}
					}
					{
						v_86_loop = (v_86) - (int32(1))
						v1_87_loop = (v1_87) + (v_86)
						continue go__go_85_118_2__i32
					}
				end_branch_119__i32:
					__loop_res_120 = __t119
					goto __loop_done_120
				}
			} else {
			go__go_85_118_2:
				for {
					if false {
						continue go__go_85_118_2
					}
					var v_86 int64 = v_86_loop
					_ = v_86
					var v1_87 int64 = v1_87_loop
					_ = v1_87
					var __t119 int64
					{
						if (v_86) == (int64(0)) {
							__t119 = v1_87
							goto end_branch_119
						}
					}
					{
						v_86_loop = gopurs_runtime.IntSub(v_86, int64(1))
						v1_87_loop = gopurs_runtime.IntAdd(v1_87, v_86)
						continue go__go_85_118_2
					}
				end_branch_119:
					__loop_res_120 = __t119
					goto __loop_done_120
				}
			}
		}
	__loop_done_120:
		;
		__local_var_86_121 := __loop_res_120
		result_87_122 := (__local_var_86_121) == (unsigned_2_3)
		_ = result_87_122
		message_88_123 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(unsigned_2_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_86_121))
		__local_var_89_124 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_88_123))
		_ = __local_var_89_124
		var __t127 gopurs_runtime.Value
		if (result_87_122) != (true) {
			__t127 = gopurs_runtime.Apply(__local_var_89_124, gopurs_runtime.Value{})
		} else {
			__t127 = Get_Data_Unit_unit()
		}
		_dollar___unused_90_126 := __t127
		_ = _dollar___unused_90_126
		_dollar___unused_90_125 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_88_123), gopurs_runtime.Bool(result_87_122), gopurs_runtime.Value{})
		_ = _dollar___unused_90_125
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
