package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_tco4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_tco4(__eta_0_3_box.IntVal))
	})
}

func Get_Main_tco3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(y0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_tco3(y0_0_box.IntVal))
	})
}

func Get_Main_tco2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_tco2(__eta_0_5_box.IntVal))
	})
}

func Get_Main_tco1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_tco1(__eta_0_5_box.IntVal))
	})
}

func Get_Main_ntco4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_ntco4(__eta_0_3_box.IntVal))
	})
}

func Get_Main_ntco3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_ntco3(__eta_0_4_box.IntVal))
	})
}

func Get_Main_ntco2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_ntco2(__eta_0_3_box.IntVal))
	})
}

func Get_Main_ntco1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(y0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_ntco1(y0_0_box.IntVal))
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
		result_2_6 := (__local_var_1_5) == (int64(200000))
		_ = result_2_6
		message_3_7 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_1_5))
		__local_var_4_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_7))
		_ = __local_var_4_8
		var __t10 gopurs_runtime.Value
		if (result_2_6) != (true) {
			__t10 = __local_var_4_8
		} else {
			__t10 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_5_9 := __t10
		_dollar___unused_6_12 := gopurs_runtime.Apply(__local_var_5_9, gopurs_runtime.Value{})
		_ = _dollar___unused_6_12
		__ffi_effect_arg_14 := message_3_7
		__ffi_effect_arg_15 := result_2_6
		_dollar___unused_6_11 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _dollar___unused_6_11
		var __loop_res_20 int64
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
					_ = __local_var_11_18
					var __t19 int64
					{
						if (int32(__local_var_11_18)) <= (int32(0)) {
							__t19 = __local_var_10_17
							goto end_branch_19__i32
						}
					}
					{
						x_8_loop = int32(__local_var_10_17)
						y_9_loop = int32(__local_var_11_18)
						continue f_7_16_10__i32
					}
				end_branch_19__i32:
					__loop_res_20 = __t19
					goto __loop_done_20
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
					_ = __local_var_11_18
					var __t19 int64
					{
						if (__local_var_11_18) <= (int64(0)) {
							__t19 = __local_var_10_17
							goto end_branch_19
						}
					}
					{
						x_8_loop = __local_var_10_17
						y_9_loop = __local_var_11_18
						continue f_7_16_10
					}
				end_branch_19:
					__loop_res_20 = __t19
					goto __loop_done_20
				}
			}
		}
	__loop_done_20:
		;
		__local_var_8_21 := __loop_res_20
		result_9_22 := (__local_var_8_21) == (int64(200000))
		_ = result_9_22
		message_10_23 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_8_21))
		__local_var_11_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_23))
		_ = __local_var_11_24
		var __t27 gopurs_runtime.Value
		if (result_9_22) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_11_24, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_dollar___unused_12_26 := __t27
		_ = _dollar___unused_12_26
		__ffi_effect_arg_29 := message_10_23
		__ffi_effect_arg_30 := result_9_22
		_dollar___unused_12_25 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
		_ = _dollar___unused_12_25
		var Call_local_Main_f_13_31_11 func(int64, int64) int64
		_ = Call_local_Main_f_13_31_11
		Call_local_Main_f_13_31_11 = func(x_14 int64, y_15 int64) int64 {
			var __loop_res_35 int64
			{
				var x_prime__17_loop int64 = x_14
				_ = x_prime__17_loop
				var y_prime__18_loop int64 = gopurs_runtime.IntSub(y_15, int64(1))
				_ = y_prime__18_loop
			g_16_32_12:
				for {
					if false {
						continue g_16_32_12
					}
					var x_prime__17 int64 = x_prime__17_loop
					_ = x_prime__17
					var y_prime__18 int64 = y_prime__18_loop
					_ = y_prime__18
					var __t34 int64
					{
						if (y_prime__18) <= (int64(0)) {
							__t34 = x_prime__17
							goto end_branch_34
						}
					}
					{
						var __t33 int64
						{
							if (y_prime__18) > (int64(50000)) {
								x_prime__17_loop = gopurs_runtime.IntAdd(x_prime__17, int64(3))
								y_prime__18_loop = gopurs_runtime.IntSub(y_prime__18, int64(1))
								continue g_16_32_12
							}
						}
						{
							__t33 = Call_local_Main_f_13_31_11(gopurs_runtime.IntAdd(x_prime__17, int64(2)), y_prime__18)
						}
						__t34 = __t33
					}
				end_branch_34:
					__loop_res_35 = __t34
					goto __loop_done_35
				}
			}
		__loop_done_35:
			;
			return __loop_res_35
		}
		__local_var_14_36 := Call_local_Main_f_13_31_11(int64(0), int64(100000))
		result_15_37 := (__local_var_14_36) == (int64(249997))
		_ = result_15_37
		message_16_38 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(249997)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_14_36))
		__local_var_17_39 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_38))
		_ = __local_var_17_39
		var __t42 gopurs_runtime.Value
		if (result_15_37) != (true) {
			__t42 = gopurs_runtime.Apply(__local_var_17_39, gopurs_runtime.Value{})
		} else {
			__t42 = Get_Data_Unit_unit()
		}
		_dollar___unused_18_41 := __t42
		_ = _dollar___unused_18_41
		__ffi_effect_arg_44 := message_16_38
		__ffi_effect_arg_45 := result_15_37
		_dollar___unused_18_40 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_44, __ffi_effect_arg_45)
		_ = _dollar___unused_18_40
		var __loop_res_48 int64
		{
			var x_20_loop int64 = int64(0)
			_ = x_20_loop
			var y_21_loop int64 = int64(100000)
			_ = y_21_loop
			if (y_21_loop) <= (int64(0)) {
				__loop_res_48 = x_20_loop
				goto __loop_done_48
			}
			if (((y_21_loop) > (int64(0))) && ((y_21_loop) <= (int64(2147483647)))) && ((x_20_loop) == (int64(int32(x_20_loop)))) {
				if (int64(1)) > (y_21_loop) {
					__loop_res_48 = x_20_loop
					goto __loop_done_48
				}
				scev_cnt := (uint64((y_21_loop) - (int64(1)))) + (uint64(1))
				__loop_res_48 = int64(int32((uint64(x_20_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_48
			}
			if ((x_20_loop) == (int64(int32(x_20_loop)))) && ((y_21_loop) == (int64(int32(y_21_loop)))) {
				x_20_loop := int32(x_20_loop)
				y_21_loop := int32(y_21_loop)
			f_19_46_13__i32:
				for {
					if false {
						continue f_19_46_13__i32
					}
					x_20 := x_20_loop
					_ = x_20
					y_21 := y_21_loop
					_ = y_21
					var __t47 int64
					{
						if (y_21) <= (int32(0)) {
							__t47 = int64(x_20)
							goto end_branch_47__i32
						}
					}
					{
						x_20_loop = (x_20) + (int32(2))
						y_21_loop = (y_21) - (int32(1))
						continue f_19_46_13__i32
					}
				end_branch_47__i32:
					__loop_res_48 = __t47
					goto __loop_done_48
				}
			} else {
			f_19_46_13:
				for {
					if false {
						continue f_19_46_13
					}
					var x_20 int64 = x_20_loop
					_ = x_20
					var y_21 int64 = y_21_loop
					_ = y_21
					var __t47 int64
					{
						if (y_21) <= (int64(0)) {
							__t47 = x_20
							goto end_branch_47
						}
					}
					{
						x_20_loop = gopurs_runtime.IntAdd(x_20, int64(2))
						y_21_loop = gopurs_runtime.IntSub(y_21, int64(1))
						continue f_19_46_13
					}
				end_branch_47:
					__loop_res_48 = __t47
					goto __loop_done_48
				}
			}
		}
	__loop_done_48:
		;
		__local_var_20_49 := __loop_res_48
		result_21_50 := (__local_var_20_49) == (int64(200000))
		_ = result_21_50
		message_22_51 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_20_49))
		__local_var_23_52 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_51))
		_ = __local_var_23_52
		var __t55 gopurs_runtime.Value
		if (result_21_50) != (true) {
			__t55 = gopurs_runtime.Apply(__local_var_23_52, gopurs_runtime.Value{})
		} else {
			__t55 = Get_Data_Unit_unit()
		}
		_dollar___unused_24_54 := __t55
		_ = _dollar___unused_24_54
		__ffi_effect_arg_57 := message_22_51
		__ffi_effect_arg_58 := result_21_50
		_dollar___unused_24_53 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_57, __ffi_effect_arg_58)
		_ = _dollar___unused_24_53
		var __loop_res_61 int64
		{
			var x_26_loop int64 = int64(0)
			_ = x_26_loop
			var __eta_loc_0_49_loop int64 = int64(100)
			_ = __eta_loc_0_49_loop
			if ((x_26_loop) == (int64(int32(x_26_loop)))) && ((__eta_loc_0_49_loop) == (int64(int32(__eta_loc_0_49_loop)))) {
				x_26_loop := int32(x_26_loop)
				__eta_loc_0_49_loop := int32(__eta_loc_0_49_loop)
			f_25_59_14__i32:
				for {
					if false {
						continue f_25_59_14__i32
					}
					x_26 := x_26_loop
					_ = x_26
					__eta_loc_0_49 := __eta_loc_0_49_loop
					_ = __eta_loc_0_49
					var __t60 int64
					{
						if (x_26) > (int32(1000)) {
							__t60 = int64((x_26) + (__eta_loc_0_49))
							goto end_branch_60__i32
						}
					}
					{
						x_26_loop = (x_26) + (int32(10))
						__eta_loc_0_49_loop = (__eta_loc_0_49) - (int32(1))
						continue f_25_59_14__i32
					}
				end_branch_60__i32:
					__loop_res_61 = __t60
					goto __loop_done_61
				}
			} else {
			f_25_59_14:
				for {
					if false {
						continue f_25_59_14
					}
					var x_26 int64 = x_26_loop
					_ = x_26
					var __eta_loc_0_49 int64 = __eta_loc_0_49_loop
					_ = __eta_loc_0_49
					var __t60 int64
					{
						if (x_26) > (int64(1000)) {
							__t60 = gopurs_runtime.IntAdd(x_26, __eta_loc_0_49)
							goto end_branch_60
						}
					}
					{
						x_26_loop = gopurs_runtime.IntAdd(x_26, int64(10))
						__eta_loc_0_49_loop = gopurs_runtime.IntSub(__eta_loc_0_49, int64(1))
						continue f_25_59_14
					}
				end_branch_60:
					__loop_res_61 = __t60
					goto __loop_done_61
				}
			}
		}
	__loop_done_61:
		;
		__local_var_26_62 := __loop_res_61
		result_27_63 := (__local_var_26_62) == (int64(1009))
		_ = result_27_63
		message_28_64 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1009)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_26_62))
		__local_var_29_65 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_64))
		_ = __local_var_29_65
		var __t68 gopurs_runtime.Value
		if (result_27_63) != (true) {
			__t68 = gopurs_runtime.Apply(__local_var_29_65, gopurs_runtime.Value{})
		} else {
			__t68 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_67 := __t68
		_ = _dollar___unused_30_67
		__ffi_effect_arg_70 := message_28_64
		__ffi_effect_arg_71 := result_27_63
		_dollar___unused_30_66 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_70, __ffi_effect_arg_71)
		_ = _dollar___unused_30_66
		var __loop_res_74 int64
		{
			var x_32_loop int64 = int64(0)
			_ = x_32_loop
			var y_33_loop int64 = int64(100)
			_ = y_33_loop
			if (y_33_loop) <= (int64(0)) {
				__loop_res_74 = x_32_loop
				goto __loop_done_74
			}
			if (((y_33_loop) > (int64(0))) && ((y_33_loop) <= (int64(2147483647)))) && ((x_32_loop) == (int64(int32(x_32_loop)))) {
				if (int64(1)) > (y_33_loop) {
					__loop_res_74 = x_32_loop
					goto __loop_done_74
				}
				scev_cnt := (uint64((y_33_loop) - (int64(1)))) + (uint64(1))
				__loop_res_74 = int64(int32((uint64(x_32_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_74
			}
			if ((x_32_loop) == (int64(int32(x_32_loop)))) && ((y_33_loop) == (int64(int32(y_33_loop)))) {
				x_32_loop := int32(x_32_loop)
				y_33_loop := int32(y_33_loop)
			f_31_72_15__i32:
				for {
					if false {
						continue f_31_72_15__i32
					}
					x_32 := x_32_loop
					_ = x_32
					y_33 := y_33_loop
					_ = y_33
					var __t73 int64
					{
						if (y_33) <= (int32(0)) {
							__t73 = int64(x_32)
							goto end_branch_73__i32
						}
					}
					{
						x_32_loop = (x_32) + (int32(2))
						y_33_loop = (y_33) - (int32(1))
						continue f_31_72_15__i32
					}
				end_branch_73__i32:
					__loop_res_74 = __t73
					goto __loop_done_74
				}
			} else {
			f_31_72_15:
				for {
					if false {
						continue f_31_72_15
					}
					var x_32 int64 = x_32_loop
					_ = x_32
					var y_33 int64 = y_33_loop
					_ = y_33
					var __t73 int64
					{
						if (y_33) <= (int64(0)) {
							__t73 = x_32
							goto end_branch_73
						}
					}
					{
						x_32_loop = gopurs_runtime.IntAdd(x_32, int64(2))
						y_33_loop = gopurs_runtime.IntSub(y_33, int64(1))
						continue f_31_72_15
					}
				end_branch_73:
					__loop_res_74 = __t73
					goto __loop_done_74
				}
			}
		}
	__loop_done_74:
		;
		__local_var_32_75 := __loop_res_74
		result_33_76 := (__local_var_32_75) == (int64(200))
		_ = result_33_76
		message_34_77 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_32_75))
		__local_var_35_78 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_77))
		_ = __local_var_35_78
		var __t81 gopurs_runtime.Value
		if (result_33_76) != (true) {
			__t81 = gopurs_runtime.Apply(__local_var_35_78, gopurs_runtime.Value{})
		} else {
			__t81 = Get_Data_Unit_unit()
		}
		_dollar___unused_36_80 := __t81
		_ = _dollar___unused_36_80
		__ffi_effect_arg_83 := message_34_77
		__ffi_effect_arg_84 := result_33_76
		_dollar___unused_36_79 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_83, __ffi_effect_arg_84)
		_ = _dollar___unused_36_79
		var Call_local_Main_f_37_85_16 func(int64, int64) int64
		_ = Call_local_Main_f_37_85_16
		var f_37_85_16 gopurs_runtime.Value
		_ = f_37_85_16
		Call_local_Main_f_37_85_16 = func(x_38 int64, y_39 int64) int64 {
			g__3466805691_40_86 := gopurs_runtime.Apply(f_37_85_16, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_38, int64(2))))
			_ = g__3466805691_40_86
			var __t87 int64
			{
				if (y_39) <= (int64(0)) {
					__t87 = x_38
					goto end_branch_87
				}
			}
			{
				__t87 = gopurs_runtime.Apply(g__3466805691_40_86, gopurs_runtime.Int(gopurs_runtime.IntSub(y_39, int64(1)))).IntVal
			}
		end_branch_87:
			return __t87
		}
		f_37_85_16 = gopurs_runtime.Func2(func(x_38_loop_val gopurs_runtime.Value, y_39_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_local_Main_f_37_85_16(x_38_loop_val.IntVal, y_39_loop_val.IntVal))
		})
		__local_var_38_88 := Call_local_Main_f_37_85_16(int64(0), int64(100))
		result_39_89 := (__local_var_38_88) == (int64(200))
		_ = result_39_89
		message_40_90 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_38_88))
		__local_var_41_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_40_90))
		_ = __local_var_41_91
		var __t94 gopurs_runtime.Value
		if (result_39_89) != (true) {
			__t94 = gopurs_runtime.Apply(__local_var_41_91, gopurs_runtime.Value{})
		} else {
			__t94 = Get_Data_Unit_unit()
		}
		_dollar___unused_42_93 := __t94
		_ = _dollar___unused_42_93
		__ffi_effect_arg_96 := message_40_90
		__ffi_effect_arg_97 := result_39_89
		_dollar___unused_42_92 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_96, __ffi_effect_arg_97)
		_ = _dollar___unused_42_92
		var __loop_res_100 int64
		{
			var x_44_loop int64 = int64(0)
			_ = x_44_loop
			var y_45_loop int64 = int64(100)
			_ = y_45_loop
			if (y_45_loop) <= (int64(0)) {
				__loop_res_100 = x_44_loop
				goto __loop_done_100
			}
			if (((y_45_loop) > (int64(0))) && ((y_45_loop) <= (int64(2147483647)))) && ((x_44_loop) == (int64(int32(x_44_loop)))) {
				if (int64(1)) > (y_45_loop) {
					__loop_res_100 = x_44_loop
					goto __loop_done_100
				}
				scev_cnt := (uint64((y_45_loop) - (int64(1)))) + (uint64(1))
				__loop_res_100 = int64(int32((uint64(x_44_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_100
			}
			if ((x_44_loop) == (int64(int32(x_44_loop)))) && ((y_45_loop) == (int64(int32(y_45_loop)))) {
				x_44_loop := int32(x_44_loop)
				y_45_loop := int32(y_45_loop)
			f_43_98_17__i32:
				for {
					if false {
						continue f_43_98_17__i32
					}
					x_44 := x_44_loop
					_ = x_44
					y_45 := y_45_loop
					_ = y_45
					var __t99 int64
					{
						if (y_45) <= (int32(0)) {
							__t99 = int64(x_44)
							goto end_branch_99__i32
						}
					}
					{
						x_44_loop = (x_44) + (int32(2))
						y_45_loop = (y_45) - (int32(1))
						continue f_43_98_17__i32
					}
				end_branch_99__i32:
					__loop_res_100 = __t99
					goto __loop_done_100
				}
			} else {
			f_43_98_17:
				for {
					if false {
						continue f_43_98_17
					}
					var x_44 int64 = x_44_loop
					_ = x_44
					var y_45 int64 = y_45_loop
					_ = y_45
					var __t99 int64
					{
						if (y_45) <= (int64(0)) {
							__t99 = x_44
							goto end_branch_99
						}
					}
					{
						x_44_loop = gopurs_runtime.IntAdd(x_44, int64(2))
						y_45_loop = gopurs_runtime.IntSub(y_45, int64(1))
						continue f_43_98_17
					}
				end_branch_99:
					__loop_res_100 = __t99
					goto __loop_done_100
				}
			}
		}
	__loop_done_100:
		;
		__local_var_44_101 := __loop_res_100
		result_45_102 := (__local_var_44_101) == (int64(200))
		_ = result_45_102
		message_46_103 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_44_101))
		__local_var_47_104 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_46_103))
		_ = __local_var_47_104
		var __t107 gopurs_runtime.Value
		if (result_45_102) != (true) {
			__t107 = gopurs_runtime.Apply(__local_var_47_104, gopurs_runtime.Value{})
		} else {
			__t107 = Get_Data_Unit_unit()
		}
		_dollar___unused_48_106 := __t107
		_ = _dollar___unused_48_106
		__ffi_effect_arg_109 := message_46_103
		__ffi_effect_arg_110 := result_45_102
		_dollar___unused_48_105 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_109, __ffi_effect_arg_110)
		_ = _dollar___unused_48_105
		__ffi_effect_arg_112 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_112)
	})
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
		f_0_0_0__i32:
			for {
				if false {
					continue f_0_0_0__i32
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
				{
					if (y_2) <= (int64(0)) {
						return x_1
					}
				}
				{
					x_1_loop = gopurs_runtime.IntAdd(x_1, int64(2))
					y_2_loop = gopurs_runtime.IntSub(y_2, int64(1))
					continue f_0_0_0
				}
			}
		}
	}
}

func Call_Main_tco3(y0_0 int64) int64 {
	var Call_local_Main_f_1_0_1 func(int64, int64) int64
	_ = Call_local_Main_f_1_0_1
	Call_local_Main_f_1_0_1 = func(x_2 int64, y_3 int64) int64 {
		{
			var x_prime__5_loop int64 = x_2
			_ = x_prime__5_loop
			var y_prime__6_loop int64 = gopurs_runtime.IntSub(y_3, int64(1))
			_ = y_prime__6_loop
		g_4_1_2:
			for {
				if false {
					continue g_4_1_2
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
							continue g_4_1_2
						}
					}
					{
						return Call_local_Main_f_1_0_1(gopurs_runtime.IntAdd(x_prime__5, int64(2)), y_prime__6)
					}
				}
			}
		}
	}
	return Call_local_Main_f_1_0_1(int64(0), y0_0)
}

func Call_Main_tco2(__eta_0_5 int64) int64 {
	{
		var x_1_loop int64 = int64(0)
		_ = x_1_loop
		var y_2_loop int64 = __eta_0_5
		_ = y_2_loop
		if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
			x_1_loop := int32(x_1_loop)
			y_2_loop := int32(y_2_loop)
		f_0_0_3__i32:
			for {
				if false {
					continue f_0_0_3__i32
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
					continue f_0_0_3__i32
				}
			}
		} else {
		f_0_0_3:
			for {
				if false {
					continue f_0_0_3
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
					continue f_0_0_3
				}
			}
		}
	}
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
		f_0_0_4__i32:
			for {
				if false {
					continue f_0_0_4__i32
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
					continue f_0_0_4
				}
			}
		}
	}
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
		f_0_0_5__i32:
			for {
				if false {
					continue f_0_0_5__i32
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
					continue f_0_0_5__i32
				}
			}
		} else {
		f_0_0_5:
			for {
				if false {
					continue f_0_0_5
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
					continue f_0_0_5
				}
			}
		}
	}
}

func Call_Main_ntco3(__eta_0_4 int64) int64 {
	var Call_local_Main_f_0_0_6 func(int64, int64) int64
	_ = Call_local_Main_f_0_0_6
	var f_0_0_6 gopurs_runtime.Value
	_ = f_0_0_6
	Call_local_Main_f_0_0_6 = func(x_1 int64, y_2 int64) int64 {
		g__3466805691_3_1 := gopurs_runtime.Apply(f_0_0_6, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_1, int64(2))))
		_ = g__3466805691_3_1
		{
			if (y_2) <= (int64(0)) {
				return x_1
			}
		}
		{
			return gopurs_runtime.Apply(g__3466805691_3_1, gopurs_runtime.Int(gopurs_runtime.IntSub(y_2, int64(1)))).IntVal
		}
	}
	f_0_0_6 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_local_Main_f_0_0_6(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
	})
	return Call_local_Main_f_0_0_6(int64(0), __eta_0_4)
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
		f_0_0_7__i32:
			for {
				if false {
					continue f_0_0_7__i32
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
					continue f_0_0_7__i32
				}
			}
		} else {
		f_0_0_7:
			for {
				if false {
					continue f_0_0_7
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
					continue f_0_0_7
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
		f_1_0_8__i32:
			for {
				if false {
					continue f_1_0_8__i32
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
					continue f_1_0_8__i32
				}
			}
		} else {
		f_1_0_8:
			for {
				if false {
					continue f_1_0_8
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
					continue f_1_0_8
				}
			}
		}
	}
}
