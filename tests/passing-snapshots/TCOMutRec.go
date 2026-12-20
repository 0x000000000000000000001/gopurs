package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_tco1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_tco1(__eta_0_5_box.IntVal))
	})
}

func Get_Main_tco2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_6_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_tco2(__eta_0_6_box.IntVal))
	})
}

func Get_Main_tco3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(y0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_tco3(y0_0_box.IntVal))
	})
}

func Get_Main_tco4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_tco4(__eta_0_3_box.IntVal))
	})
}

func Get_Main_ntco1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(y0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_ntco1(y0_0_box.IntVal))
	})
}

func Get_Main_ntco2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_ntco2(__eta_0_3_box.IntVal))
	})
}

func Get_Main_ntco3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_ntco3(__eta_0_4_box.IntVal))
	})
}

func Get_Main_ntco4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_ntco4(__eta_0_3_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __loop_res_4 int64
		{
			var x_1_loop int64 = int64(0)
			_ = x_1_loop
			var y_2_loop int64 = int64(100000)
			_ = y_2_loop
			if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
				x_1_loop := int32(x_1_loop)
				y_2_loop := int32(y_2_loop)
			f_0_0_9__i32:
				for {
					if false {
						continue f_0_0_9__i32
					}
					x_1 := x_1_loop
					y_2 := y_2_loop
					__local_var_3_1 := int64((x_1) + (int32(2)))
					_ = __local_var_3_1
					__local_var_4_2 := int64((y_2) - (int32(1)))
					_ = __local_var_4_2
					var __t3 int64
					{
						if (int32(__local_var_4_2)) <= (int32(0)) {
							__t3 = __local_var_3_1
							goto end_branch_3__i32
						}
					}
					{
						x_1_loop = int32(__local_var_3_1)
						y_2_loop = int32(__local_var_4_2)
						continue f_0_0_9__i32
					}
				end_branch_3__i32:
					__loop_res_4 = __t3
					goto __loop_done_4
				}
			} else {
			f_0_0_9:
				for {
					if false {
						continue f_0_0_9
					}
					var x_1 int64 = x_1_loop
					_ = x_1
					var y_2 int64 = y_2_loop
					_ = y_2
					__local_var_3_1 := gopurs_runtime.IntAdd(x_1, int64(2))
					_ = __local_var_3_1
					__local_var_4_2 := gopurs_runtime.IntSub(y_2, int64(1))
					_ = __local_var_4_2
					var __t3 int64
					{
						if (__local_var_4_2) <= (int64(0)) {
							__t3 = __local_var_3_1
							goto end_branch_3
						}
					}
					{
						x_1_loop = __local_var_3_1
						y_2_loop = __local_var_4_2
						continue f_0_0_9
					}
				end_branch_3:
					__loop_res_4 = __t3
					goto __loop_done_4
				}
			}
		}
	__loop_done_4:
		;
		__local_var_1_5 := __loop_res_4
		message_2_6 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_1_5))
		result_3_7 := (__local_var_1_5) == (int64(200000))
		_ = result_3_7
		__local_var_4_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_2_6))
		_ = __local_var_4_8
		var __t10 gopurs_runtime.Value
		if (result_3_7) != (true) {
			__t10 = __local_var_4_8
		} else {
			__t10 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_5_9 := __t10
		_unused21_6_12 := gopurs_runtime.Apply(__local_var_5_9, gopurs_runtime.Value{})
		_ = _unused21_6_12
		__ffi_effect_arg_14 := message_2_6
		__ffi_effect_arg_15 := result_3_7
		_unused4_6_11 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _unused4_6_11
		var __loop_res_21 int64
		{
			var x_8_loop int64 = int64(0)
			_ = x_8_loop
			var y_9_loop int64 = int64(100000)
			_ = y_9_loop
			if ((x_8_loop) == (int64(int32(x_8_loop)))) && ((y_9_loop) == (int64(int32(y_9_loop)))) {
				x_8_loop := int32(x_8_loop)
				y_9_loop := int32(y_9_loop)
			f_7_16_10__i32:
				for {
					if false {
						continue f_7_16_10__i32
					}
					x_8 := x_8_loop
					y_9 := y_9_loop
					__local_var_10_17 := int64((x_8) + (int32(2)))
					_ = __local_var_10_17
					__local_var_11_18 := int64((y_9) - (int32(1)))
					__local_var_12_19 := (int32(__local_var_11_18)) <= (int32(0))
					_ = __local_var_12_19
					var __t20 int64
					if __local_var_12_19 {
						__t20 = __local_var_10_17
					} else {
						x_8_loop = int32(__local_var_10_17)
						y_9_loop = int32(__local_var_11_18)
						continue f_7_16_10__i32
					}
					__loop_res_21 = __t20
					goto __loop_done_21
				}
			} else {
			f_7_16_10:
				for {
					if false {
						continue f_7_16_10
					}
					var x_8 int64 = x_8_loop
					_ = x_8
					var y_9 int64 = y_9_loop
					_ = y_9
					__local_var_10_17 := gopurs_runtime.IntAdd(x_8, int64(2))
					_ = __local_var_10_17
					__local_var_11_18 := gopurs_runtime.IntSub(y_9, int64(1))
					__local_var_12_19 := (__local_var_11_18) <= (int64(0))
					_ = __local_var_12_19
					var __t20 int64
					if __local_var_12_19 {
						__t20 = __local_var_10_17
					} else {
						x_8_loop = __local_var_10_17
						y_9_loop = __local_var_11_18
						continue f_7_16_10
					}
					__loop_res_21 = __t20
					goto __loop_done_21
				}
			}
		}
	__loop_done_21:
		;
		__local_var_8_22 := __loop_res_21
		message_9_23 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_8_22))
		result_10_24 := (__local_var_8_22) == (int64(200000))
		_ = result_10_24
		__local_var_11_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_23))
		_ = __local_var_11_25
		var __t28 gopurs_runtime.Value
		if (result_10_24) != (true) {
			__t28 = gopurs_runtime.Apply(__local_var_11_25, gopurs_runtime.Value{})
		} else {
			__t28 = Get_Data_Unit_unit()
		}
		_unused21_12_27 := __t28
		_ = _unused21_12_27
		__ffi_effect_arg_30 := message_9_23
		__ffi_effect_arg_31 := result_10_24
		_unused9_12_26 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_30, __ffi_effect_arg_31)
		_ = _unused9_12_26
		var Call_local_Main_f_13_32_11 func(int64, int64) int64
		_ = Call_local_Main_f_13_32_11
		Call_local_Main_f_13_32_11 = func(x_14 int64, y_15 int64) int64 {
			var __loop_res_36 int64
			{
				var x_prime__17_loop int64 = x_14
				_ = x_prime__17_loop
				var y_prime__18_loop int64 = gopurs_runtime.IntSub(y_15, int64(1))
				_ = y_prime__18_loop
			g_16_33_12:
				for {
					if false {
						continue g_16_33_12
					}
					var x_prime__17 int64 = x_prime__17_loop
					_ = x_prime__17
					var y_prime__18 int64 = y_prime__18_loop
					_ = y_prime__18
					var __t35 int64
					{
						if (y_prime__18) <= (int64(0)) {
							__t35 = x_prime__17
							goto end_branch_35
						}
					}
					{
						var __t34 int64
						{
							if (y_prime__18) > (int64(50000)) {
								x_prime__17_loop = gopurs_runtime.IntAdd(x_prime__17, int64(3))
								y_prime__18_loop = gopurs_runtime.IntSub(y_prime__18, int64(1))
								continue g_16_33_12
							}
						}
						{
							__t34 = Call_local_Main_f_13_32_11(gopurs_runtime.IntAdd(x_prime__17, int64(2)), y_prime__18)
						}
						__t35 = __t34
					}
				end_branch_35:
					__loop_res_36 = __t35
					goto __loop_done_36
				}
			}
		__loop_done_36:
			;
			return __loop_res_36
		}
		__local_var_14_37 := Call_local_Main_f_13_32_11(int64(0), int64(100000))
		message_15_38 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(249997)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_14_37))
		result_16_39 := (__local_var_14_37) == (int64(249997))
		_ = result_16_39
		__local_var_17_40 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_38))
		_ = __local_var_17_40
		var __t43 gopurs_runtime.Value
		if (result_16_39) != (true) {
			__t43 = gopurs_runtime.Apply(__local_var_17_40, gopurs_runtime.Value{})
		} else {
			__t43 = Get_Data_Unit_unit()
		}
		_unused21_18_42 := __t43
		_ = _unused21_18_42
		__ffi_effect_arg_45 := message_15_38
		__ffi_effect_arg_46 := result_16_39
		_unused14_18_41 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_45, __ffi_effect_arg_46)
		_ = _unused14_18_41
		var __loop_res_49 int64
		{
			var x_20_loop int64 = int64(0)
			_ = x_20_loop
			var y_21_loop int64 = int64(100000)
			_ = y_21_loop
			if (y_21_loop) <= (int64(0)) {
				__loop_res_49 = x_20_loop
				goto __loop_done_49
			}
			if (((y_21_loop) > (int64(0))) && ((y_21_loop) <= (int64(2147483647)))) && ((x_20_loop) == (int64(int32(x_20_loop)))) {
				if (int64(1)) > (y_21_loop) {
					__loop_res_49 = x_20_loop
					goto __loop_done_49
				}
				scev_cnt := (uint64((y_21_loop) - (int64(1)))) + (uint64(1))
				__loop_res_49 = int64(int32((uint64(x_20_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_49
			}
			if ((x_20_loop) == (int64(int32(x_20_loop)))) && ((y_21_loop) == (int64(int32(y_21_loop)))) {
				x_20_loop := int32(x_20_loop)
				y_21_loop := int32(y_21_loop)
			f_19_47_13__i32:
				for {
					if false {
						continue f_19_47_13__i32
					}
					x_20 := x_20_loop
					_ = x_20
					y_21 := y_21_loop
					_ = y_21
					var __t48 int64
					{
						if (y_21) <= (int32(0)) {
							__t48 = int64(x_20)
							goto end_branch_48__i32
						}
					}
					{
						x_20_loop = (x_20) + (int32(2))
						y_21_loop = (y_21) - (int32(1))
						continue f_19_47_13__i32
					}
				end_branch_48__i32:
					__loop_res_49 = __t48
					goto __loop_done_49
				}
			} else {
			f_19_47_13:
				for {
					if false {
						continue f_19_47_13
					}
					var x_20 int64 = x_20_loop
					_ = x_20
					var y_21 int64 = y_21_loop
					_ = y_21
					var __t48 int64
					{
						if (y_21) <= (int64(0)) {
							__t48 = x_20
							goto end_branch_48
						}
					}
					{
						x_20_loop = gopurs_runtime.IntAdd(x_20, int64(2))
						y_21_loop = gopurs_runtime.IntSub(y_21, int64(1))
						continue f_19_47_13
					}
				end_branch_48:
					__loop_res_49 = __t48
					goto __loop_done_49
				}
			}
		}
	__loop_done_49:
		;
		__local_var_20_50 := __loop_res_49
		message_21_51 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_20_50))
		result_22_52 := (__local_var_20_50) == (int64(200000))
		_ = result_22_52
		__local_var_23_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_51))
		_ = __local_var_23_53
		var __t56 gopurs_runtime.Value
		if (result_22_52) != (true) {
			__t56 = gopurs_runtime.Apply(__local_var_23_53, gopurs_runtime.Value{})
		} else {
			__t56 = Get_Data_Unit_unit()
		}
		_unused21_24_55 := __t56
		_ = _unused21_24_55
		__ffi_effect_arg_58 := message_21_51
		__ffi_effect_arg_59 := result_22_52
		_unused19_24_54 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_58, __ffi_effect_arg_59)
		_ = _unused19_24_54
		var __loop_res_62 int64
		{
			var x_26_loop int64 = int64(0)
			_ = x_26_loop
			var __eta_loc_0_49_loop int64 = int64(100)
			_ = __eta_loc_0_49_loop
			if ((x_26_loop) == (int64(int32(x_26_loop)))) && ((__eta_loc_0_49_loop) == (int64(int32(__eta_loc_0_49_loop)))) {
				x_26_loop := int32(x_26_loop)
				__eta_loc_0_49_loop := int32(__eta_loc_0_49_loop)
			f_25_60_14__i32:
				for {
					if false {
						continue f_25_60_14__i32
					}
					x_26 := x_26_loop
					_ = x_26
					__eta_loc_0_49 := __eta_loc_0_49_loop
					_ = __eta_loc_0_49
					var __t61 int64
					{
						if (x_26) > (int32(1000)) {
							__t61 = int64((x_26) + (__eta_loc_0_49))
							goto end_branch_61__i32
						}
					}
					{
						x_26_loop = (x_26) + (int32(10))
						__eta_loc_0_49_loop = (__eta_loc_0_49) - (int32(1))
						continue f_25_60_14__i32
					}
				end_branch_61__i32:
					__loop_res_62 = __t61
					goto __loop_done_62
				}
			} else {
			f_25_60_14:
				for {
					if false {
						continue f_25_60_14
					}
					var x_26 int64 = x_26_loop
					_ = x_26
					var __eta_loc_0_49 int64 = __eta_loc_0_49_loop
					_ = __eta_loc_0_49
					var __t61 int64
					{
						if (x_26) > (int64(1000)) {
							__t61 = gopurs_runtime.IntAdd(x_26, __eta_loc_0_49)
							goto end_branch_61
						}
					}
					{
						x_26_loop = gopurs_runtime.IntAdd(x_26, int64(10))
						__eta_loc_0_49_loop = gopurs_runtime.IntSub(__eta_loc_0_49, int64(1))
						continue f_25_60_14
					}
				end_branch_61:
					__loop_res_62 = __t61
					goto __loop_done_62
				}
			}
		}
	__loop_done_62:
		;
		__local_var_26_63 := __loop_res_62
		message_27_64 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1009)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_26_63))
		result_28_65 := (__local_var_26_63) == (int64(1009))
		_ = result_28_65
		__local_var_29_66 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_64))
		_ = __local_var_29_66
		var __t69 gopurs_runtime.Value
		if (result_28_65) != (true) {
			__t69 = gopurs_runtime.Apply(__local_var_29_66, gopurs_runtime.Value{})
		} else {
			__t69 = Get_Data_Unit_unit()
		}
		_unused21_30_68 := __t69
		_ = _unused21_30_68
		__ffi_effect_arg_71 := message_27_64
		__ffi_effect_arg_72 := result_28_65
		_unused24_30_67 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_71, __ffi_effect_arg_72)
		_ = _unused24_30_67
		var __loop_res_75 int64
		{
			var x_32_loop int64 = int64(0)
			_ = x_32_loop
			var y_33_loop int64 = int64(100)
			_ = y_33_loop
			if (y_33_loop) <= (int64(0)) {
				__loop_res_75 = x_32_loop
				goto __loop_done_75
			}
			if (((y_33_loop) > (int64(0))) && ((y_33_loop) <= (int64(2147483647)))) && ((x_32_loop) == (int64(int32(x_32_loop)))) {
				if (int64(1)) > (y_33_loop) {
					__loop_res_75 = x_32_loop
					goto __loop_done_75
				}
				scev_cnt := (uint64((y_33_loop) - (int64(1)))) + (uint64(1))
				__loop_res_75 = int64(int32((uint64(x_32_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_75
			}
			if ((x_32_loop) == (int64(int32(x_32_loop)))) && ((y_33_loop) == (int64(int32(y_33_loop)))) {
				x_32_loop := int32(x_32_loop)
				y_33_loop := int32(y_33_loop)
			f_31_73_15__i32:
				for {
					if false {
						continue f_31_73_15__i32
					}
					x_32 := x_32_loop
					_ = x_32
					y_33 := y_33_loop
					_ = y_33
					var __t74 int64
					{
						if (y_33) <= (int32(0)) {
							__t74 = int64(x_32)
							goto end_branch_74__i32
						}
					}
					{
						x_32_loop = (x_32) + (int32(2))
						y_33_loop = (y_33) - (int32(1))
						continue f_31_73_15__i32
					}
				end_branch_74__i32:
					__loop_res_75 = __t74
					goto __loop_done_75
				}
			} else {
			f_31_73_15:
				for {
					if false {
						continue f_31_73_15
					}
					var x_32 int64 = x_32_loop
					_ = x_32
					var y_33 int64 = y_33_loop
					_ = y_33
					var __t74 int64
					{
						if (y_33) <= (int64(0)) {
							__t74 = x_32
							goto end_branch_74
						}
					}
					{
						x_32_loop = gopurs_runtime.IntAdd(x_32, int64(2))
						y_33_loop = gopurs_runtime.IntSub(y_33, int64(1))
						continue f_31_73_15
					}
				end_branch_74:
					__loop_res_75 = __t74
					goto __loop_done_75
				}
			}
		}
	__loop_done_75:
		;
		__local_var_32_76 := __loop_res_75
		message_33_77 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_32_76))
		result_34_78 := (__local_var_32_76) == (int64(200))
		_ = result_34_78
		__local_var_35_79 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_77))
		_ = __local_var_35_79
		var __t82 gopurs_runtime.Value
		if (result_34_78) != (true) {
			__t82 = gopurs_runtime.Apply(__local_var_35_79, gopurs_runtime.Value{})
		} else {
			__t82 = Get_Data_Unit_unit()
		}
		_unused21_36_81 := __t82
		_ = _unused21_36_81
		__ffi_effect_arg_84 := message_33_77
		__ffi_effect_arg_85 := result_34_78
		_unused29_36_80 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_84, __ffi_effect_arg_85)
		_ = _unused29_36_80
		var Call_local_Main_f_37_86_16 func(int64, int64) int64
		_ = Call_local_Main_f_37_86_16
		var f_37_86_16 gopurs_runtime.Value
		_ = f_37_86_16
		Call_local_Main_f_37_86_16 = func(x_38 int64, y_39 int64) int64 {
			g_40_87 := gopurs_runtime.Apply(f_37_86_16, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_38, int64(2))))
			_ = g_40_87
			var __t88 int64
			{
				if (y_39) <= (int64(0)) {
					__t88 = x_38
					goto end_branch_88
				}
			}
			{
				__t88 = gopurs_runtime.Apply(g_40_87, gopurs_runtime.Int(gopurs_runtime.IntSub(y_39, int64(1)))).IntVal
			}
		end_branch_88:
			return __t88
		}
		f_37_86_16 = gopurs_runtime.Func2(func(x_38_loop_val gopurs_runtime.Value, y_39_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_local_Main_f_37_86_16(x_38_loop_val.IntVal, y_39_loop_val.IntVal))
		})
		__local_var_38_89 := Call_local_Main_f_37_86_16(int64(0), int64(100))
		message_39_90 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_38_89))
		result_40_91 := (__local_var_38_89) == (int64(200))
		_ = result_40_91
		__local_var_41_92 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_39_90))
		_ = __local_var_41_92
		var __t95 gopurs_runtime.Value
		if (result_40_91) != (true) {
			__t95 = gopurs_runtime.Apply(__local_var_41_92, gopurs_runtime.Value{})
		} else {
			__t95 = Get_Data_Unit_unit()
		}
		_unused21_42_94 := __t95
		_ = _unused21_42_94
		__ffi_effect_arg_97 := message_39_90
		__ffi_effect_arg_98 := result_40_91
		_unused34_42_93 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_97, __ffi_effect_arg_98)
		_ = _unused34_42_93
		var __loop_res_101 int64
		{
			var x_44_loop int64 = int64(0)
			_ = x_44_loop
			var y_45_loop int64 = int64(100)
			_ = y_45_loop
			if (y_45_loop) <= (int64(0)) {
				__loop_res_101 = x_44_loop
				goto __loop_done_101
			}
			if (((y_45_loop) > (int64(0))) && ((y_45_loop) <= (int64(2147483647)))) && ((x_44_loop) == (int64(int32(x_44_loop)))) {
				if (int64(1)) > (y_45_loop) {
					__loop_res_101 = x_44_loop
					goto __loop_done_101
				}
				scev_cnt := (uint64((y_45_loop) - (int64(1)))) + (uint64(1))
				__loop_res_101 = int64(int32((uint64(x_44_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_101
			}
			if ((x_44_loop) == (int64(int32(x_44_loop)))) && ((y_45_loop) == (int64(int32(y_45_loop)))) {
				x_44_loop := int32(x_44_loop)
				y_45_loop := int32(y_45_loop)
			f_43_99_17__i32:
				for {
					if false {
						continue f_43_99_17__i32
					}
					x_44 := x_44_loop
					_ = x_44
					y_45 := y_45_loop
					_ = y_45
					var __t100 int64
					{
						if (y_45) <= (int32(0)) {
							__t100 = int64(x_44)
							goto end_branch_100__i32
						}
					}
					{
						x_44_loop = (x_44) + (int32(2))
						y_45_loop = (y_45) - (int32(1))
						continue f_43_99_17__i32
					}
				end_branch_100__i32:
					__loop_res_101 = __t100
					goto __loop_done_101
				}
			} else {
			f_43_99_17:
				for {
					if false {
						continue f_43_99_17
					}
					var x_44 int64 = x_44_loop
					_ = x_44
					var y_45 int64 = y_45_loop
					_ = y_45
					var __t100 int64
					{
						if (y_45) <= (int64(0)) {
							__t100 = x_44
							goto end_branch_100
						}
					}
					{
						x_44_loop = gopurs_runtime.IntAdd(x_44, int64(2))
						y_45_loop = gopurs_runtime.IntSub(y_45, int64(1))
						continue f_43_99_17
					}
				end_branch_100:
					__loop_res_101 = __t100
					goto __loop_done_101
				}
			}
		}
	__loop_done_101:
		;
		__local_var_44_102 := __loop_res_101
		message_45_103 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_44_102))
		result_46_104 := (__local_var_44_102) == (int64(200))
		_ = result_46_104
		__local_var_47_105 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_103))
		_ = __local_var_47_105
		var __t108 gopurs_runtime.Value
		if (result_46_104) != (true) {
			__t108 = gopurs_runtime.Apply(__local_var_47_105, gopurs_runtime.Value{})
		} else {
			__t108 = Get_Data_Unit_unit()
		}
		_unused21_48_107 := __t108
		_ = _unused21_48_107
		__ffi_effect_arg_110 := message_45_103
		__ffi_effect_arg_111 := result_46_104
		_unused39_48_106 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_110, __ffi_effect_arg_111)
		_ = _unused39_48_106
		__ffi_effect_arg_113 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_113)
	})
}

func Call_Main_tco1(__eta_0_5 int64) int64 {
	{
		var x_1_loop int64 = int64(0)
		_ = x_1_loop
		var y_2_loop int64 = __eta_0_5
		_ = y_2_loop
		if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
			x_1_loop := int32(x_1_loop)
			y_2_loop := int32(y_2_loop)
		f_0_0_0__i32:
			for {
				if false {
					continue f_0_0_0__i32
				}
				x_1 := x_1_loop
				y_2 := y_2_loop
				__local_var_3_1 := int64((x_1) + (int32(2)))
				_ = __local_var_3_1
				__local_var_4_2 := int64((y_2) - (int32(1)))
				_ = __local_var_4_2
				{
					if (int32(__local_var_4_2)) <= (int32(0)) {
						return __local_var_3_1
					}
				}
				{
					x_1_loop = int32(__local_var_3_1)
					y_2_loop = int32(__local_var_4_2)
					continue f_0_0_0__i32
				}
			}
		} else {
		f_0_0_0:
			for {
				if false {
					continue f_0_0_0
				}
				var x_1 int64 = x_1_loop
				_ = x_1
				var y_2 int64 = y_2_loop
				_ = y_2
				__local_var_3_1 := gopurs_runtime.IntAdd(x_1, int64(2))
				_ = __local_var_3_1
				__local_var_4_2 := gopurs_runtime.IntSub(y_2, int64(1))
				_ = __local_var_4_2
				{
					if (__local_var_4_2) <= (int64(0)) {
						return __local_var_3_1
					}
				}
				{
					x_1_loop = __local_var_3_1
					y_2_loop = __local_var_4_2
					continue f_0_0_0
				}
			}
		}
	}
}

func Call_Main_tco2(__eta_0_6 int64) int64 {
	{
		var x_1_loop int64 = int64(0)
		_ = x_1_loop
		var y_2_loop int64 = __eta_0_6
		_ = y_2_loop
		if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
			x_1_loop := int32(x_1_loop)
			y_2_loop := int32(y_2_loop)
		f_0_0_1__i32:
			for {
				if false {
					continue f_0_0_1__i32
				}
				x_1 := x_1_loop
				y_2 := y_2_loop
				__local_var_3_1 := int64((x_1) + (int32(2)))
				__local_var_4_2 := int64((y_2) - (int32(1)))
				__local_var_5_3 := (int32(__local_var_4_2)) <= (int32(0))
				if __local_var_5_3 {
					return __local_var_3_1
				} else {
					x_1_loop = int32(__local_var_3_1)
					y_2_loop = int32(__local_var_4_2)
					continue f_0_0_1__i32
				}
			}
		} else {
		f_0_0_1:
			for {
				if false {
					continue f_0_0_1
				}
				var x_1 int64 = x_1_loop
				_ = x_1
				var y_2 int64 = y_2_loop
				_ = y_2
				__local_var_3_1 := gopurs_runtime.IntAdd(x_1, int64(2))
				__local_var_4_2 := gopurs_runtime.IntSub(y_2, int64(1))
				__local_var_5_3 := (__local_var_4_2) <= (int64(0))
				if __local_var_5_3 {
					return __local_var_3_1
				} else {
					x_1_loop = __local_var_3_1
					y_2_loop = __local_var_4_2
					continue f_0_0_1
				}
			}
		}
	}
}

func Call_Main_tco3(y0_0 int64) int64 {
	var Call_local_Main_f_1_0_2 func(int64, int64) int64
	_ = Call_local_Main_f_1_0_2
	Call_local_Main_f_1_0_2 = func(x_2 int64, y_3 int64) int64 {
		{
			var x_prime__5_loop int64 = x_2
			_ = x_prime__5_loop
			var y_prime__6_loop int64 = gopurs_runtime.IntSub(y_3, int64(1))
			_ = y_prime__6_loop
		g_4_1_3:
			for {
				if false {
					continue g_4_1_3
				}
				var x_prime__5 int64 = x_prime__5_loop
				_ = x_prime__5
				var y_prime__6 int64 = y_prime__6_loop
				_ = y_prime__6
				{
					if (y_prime__6) <= (int64(0)) {
						return x_prime__5
					}
				}
				{
					{
						if (y_prime__6) > ((y0_0) >> (1)) {
							x_prime__5_loop = gopurs_runtime.IntAdd(x_prime__5, int64(3))
							y_prime__6_loop = gopurs_runtime.IntSub(y_prime__6, int64(1))
							continue g_4_1_3
						}
					}
					{
						return Call_local_Main_f_1_0_2(gopurs_runtime.IntAdd(x_prime__5, int64(2)), y_prime__6)
					}
				}
			}
		}
	}
	return Call_local_Main_f_1_0_2(int64(0), y0_0)
}

func Call_Main_tco4(__eta_0_3 int64) int64 {
	{
		var x_1_loop int64 = int64(0)
		_ = x_1_loop
		var y_2_loop int64 = __eta_0_3
		_ = y_2_loop
		if (y_2_loop) <= (int64(0)) {
			return x_1_loop
		}
		if (((y_2_loop) > (int64(0))) && ((y_2_loop) <= (int64(2147483647)))) && ((x_1_loop) == (int64(int32(x_1_loop)))) {
			if (int64(1)) > (y_2_loop) {
				return x_1_loop
			}
			scev_cnt := (uint64((y_2_loop) - (int64(1)))) + (uint64(1))
			return int64(int32((uint64(x_1_loop)) + ((scev_cnt) * (uint64(2)))))
		}
		if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
			x_1_loop := int32(x_1_loop)
			y_2_loop := int32(y_2_loop)
		f_0_0_4__i32:
			for {
				if false {
					continue f_0_0_4__i32
				}
				x_1 := x_1_loop
				_ = x_1
				y_2 := y_2_loop
				_ = y_2
				{
					if (y_2) <= (int32(0)) {
						return int64(x_1)
					}
				}
				{
					x_1_loop = (x_1) + (int32(2))
					y_2_loop = (y_2) - (int32(1))
					continue f_0_0_4__i32
				}
			}
		} else {
		f_0_0_4:
			for {
				if false {
					continue f_0_0_4
				}
				var x_1 int64 = x_1_loop
				_ = x_1
				var y_2 int64 = y_2_loop
				_ = y_2
				{
					if (y_2) <= (int64(0)) {
						return x_1
					}
				}
				{
					x_1_loop = gopurs_runtime.IntAdd(x_1, int64(2))
					y_2_loop = gopurs_runtime.IntSub(y_2, int64(1))
					continue f_0_0_4
				}
			}
		}
	}
}

func Call_Main_ntco1(y0_0 int64) int64 {
	{
		var x_2_loop int64 = int64(0)
		_ = x_2_loop
		var __eta_loc_0_4_loop int64 = y0_0
		_ = __eta_loc_0_4_loop
		if ((x_2_loop) == (int64(int32(x_2_loop)))) && ((__eta_loc_0_4_loop) == (int64(int32(__eta_loc_0_4_loop)))) {
			x_2_loop := int32(x_2_loop)
			__eta_loc_0_4_loop := int32(__eta_loc_0_4_loop)
		f_1_0_5__i32:
			for {
				if false {
					continue f_1_0_5__i32
				}
				x_2 := x_2_loop
				_ = x_2
				__eta_loc_0_4 := __eta_loc_0_4_loop
				_ = __eta_loc_0_4
				{
					if (x_2) > (int32(func(guardedLeft int64, guardedRight int64) int64 {
						if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
							return int64(int32((guardedLeft) * (guardedRight)))
						}
						return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
					}(int64(10), y0_0))) {
						return int64((x_2) + (__eta_loc_0_4))
					}
				}
				{
					x_2_loop = (x_2) + (int32(10))
					__eta_loc_0_4_loop = (__eta_loc_0_4) - (int32(1))
					continue f_1_0_5__i32
				}
			}
		} else {
		f_1_0_5:
			for {
				if false {
					continue f_1_0_5
				}
				var x_2 int64 = x_2_loop
				_ = x_2
				var __eta_loc_0_4 int64 = __eta_loc_0_4_loop
				_ = __eta_loc_0_4
				{
					if (x_2) > (func(guardedLeft int64, guardedRight int64) int64 {
						if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
							return int64(int32((guardedLeft) * (guardedRight)))
						}
						return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
					}(int64(10), y0_0)) {
						return gopurs_runtime.IntAdd(x_2, __eta_loc_0_4)
					}
				}
				{
					x_2_loop = gopurs_runtime.IntAdd(x_2, int64(10))
					__eta_loc_0_4_loop = gopurs_runtime.IntSub(__eta_loc_0_4, int64(1))
					continue f_1_0_5
				}
			}
		}
	}
}

func Call_Main_ntco2(__eta_0_3 int64) int64 {
	{
		var x_1_loop int64 = int64(0)
		_ = x_1_loop
		var y_2_loop int64 = __eta_0_3
		_ = y_2_loop
		if (y_2_loop) <= (int64(0)) {
			return x_1_loop
		}
		if (((y_2_loop) > (int64(0))) && ((y_2_loop) <= (int64(2147483647)))) && ((x_1_loop) == (int64(int32(x_1_loop)))) {
			if (int64(1)) > (y_2_loop) {
				return x_1_loop
			}
			scev_cnt := (uint64((y_2_loop) - (int64(1)))) + (uint64(1))
			return int64(int32((uint64(x_1_loop)) + ((scev_cnt) * (uint64(2)))))
		}
		if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
			x_1_loop := int32(x_1_loop)
			y_2_loop := int32(y_2_loop)
		f_0_0_6__i32:
			for {
				if false {
					continue f_0_0_6__i32
				}
				x_1 := x_1_loop
				_ = x_1
				y_2 := y_2_loop
				_ = y_2
				{
					if (y_2) <= (int32(0)) {
						return int64(x_1)
					}
				}
				{
					x_1_loop = (x_1) + (int32(2))
					y_2_loop = (y_2) - (int32(1))
					continue f_0_0_6__i32
				}
			}
		} else {
		f_0_0_6:
			for {
				if false {
					continue f_0_0_6
				}
				var x_1 int64 = x_1_loop
				_ = x_1
				var y_2 int64 = y_2_loop
				_ = y_2
				{
					if (y_2) <= (int64(0)) {
						return x_1
					}
				}
				{
					x_1_loop = gopurs_runtime.IntAdd(x_1, int64(2))
					y_2_loop = gopurs_runtime.IntSub(y_2, int64(1))
					continue f_0_0_6
				}
			}
		}
	}
}

func Call_Main_ntco3(__eta_0_4 int64) int64 {
	var Call_local_Main_f_0_0_7 func(int64, int64) int64
	_ = Call_local_Main_f_0_0_7
	var f_0_0_7 gopurs_runtime.Value
	_ = f_0_0_7
	Call_local_Main_f_0_0_7 = func(x_1 int64, y_2 int64) int64 {
		g_3_1 := gopurs_runtime.Apply(f_0_0_7, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_1, int64(2))))
		_ = g_3_1
		{
			if (y_2) <= (int64(0)) {
				return x_1
			}
		}
		{
			return gopurs_runtime.Apply(g_3_1, gopurs_runtime.Int(gopurs_runtime.IntSub(y_2, int64(1)))).IntVal
		}
	}
	f_0_0_7 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_local_Main_f_0_0_7(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
	})
	return Call_local_Main_f_0_0_7(int64(0), __eta_0_4)
}

func Call_Main_ntco4(__eta_0_3 int64) int64 {
	{
		var x_1_loop int64 = int64(0)
		_ = x_1_loop
		var y_2_loop int64 = __eta_0_3
		_ = y_2_loop
		if (y_2_loop) <= (int64(0)) {
			return x_1_loop
		}
		if (((y_2_loop) > (int64(0))) && ((y_2_loop) <= (int64(2147483647)))) && ((x_1_loop) == (int64(int32(x_1_loop)))) {
			if (int64(1)) > (y_2_loop) {
				return x_1_loop
			}
			scev_cnt := (uint64((y_2_loop) - (int64(1)))) + (uint64(1))
			return int64(int32((uint64(x_1_loop)) + ((scev_cnt) * (uint64(2)))))
		}
		if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
			x_1_loop := int32(x_1_loop)
			y_2_loop := int32(y_2_loop)
		f_0_0_8__i32:
			for {
				if false {
					continue f_0_0_8__i32
				}
				x_1 := x_1_loop
				_ = x_1
				y_2 := y_2_loop
				_ = y_2
				{
					if (y_2) <= (int32(0)) {
						return int64(x_1)
					}
				}
				{
					x_1_loop = (x_1) + (int32(2))
					y_2_loop = (y_2) - (int32(1))
					continue f_0_0_8__i32
				}
			}
		} else {
		f_0_0_8:
			for {
				if false {
					continue f_0_0_8
				}
				var x_1 int64 = x_1_loop
				_ = x_1
				var y_2 int64 = y_2_loop
				_ = y_2
				{
					if (y_2) <= (int64(0)) {
						return x_1
					}
				}
				{
					x_1_loop = gopurs_runtime.IntAdd(x_1, int64(2))
					y_2_loop = gopurs_runtime.IntSub(y_2, int64(1))
					continue f_0_0_8
				}
			}
		}
	}
}
