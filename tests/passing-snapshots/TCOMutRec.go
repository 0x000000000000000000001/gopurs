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
		_dollar___unused_6_11 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_3_7), gopurs_runtime.Bool(result_2_6), gopurs_runtime.Value{})
		_ = _dollar___unused_6_11
		var __loop_res_17 int64
		{
			var x_8_loop int64 = int64(0)
			_ = x_8_loop
			var y_9_loop int64 = int64(100000)
			_ = y_9_loop
			if ((x_8_loop) == (int64(int32(x_8_loop)))) && ((y_9_loop) == (int64(int32(y_9_loop)))) {
				x_8_loop := int32(x_8_loop)
				y_9_loop := int32(y_9_loop)
			f_7_13_10__i32:
				for {
					if false {
						continue f_7_13_10__i32
					}
					x_8 := x_8_loop
					y_9 := y_9_loop
					__local_var_10_14 := int64((x_8) + (int32(2)))
					_ = __local_var_10_14
					__local_var_11_15 := int64((y_9) - (int32(1)))
					_ = __local_var_11_15
					var __t16 int64
					{
						if (int32(__local_var_11_15)) <= (int32(0)) {
							__t16 = __local_var_10_14
							goto end_branch_16__i32
						}
					}
					{
						x_8_loop = int32(__local_var_10_14)
						y_9_loop = int32(__local_var_11_15)
						continue f_7_13_10__i32
					}
				end_branch_16__i32:
					__loop_res_17 = __t16
					goto __loop_done_17
				}
			} else {
			f_7_13_10:
				for {
					if false {
						continue f_7_13_10
					}
					var x_8 int64 = x_8_loop
					_ = x_8
					var y_9 int64 = y_9_loop
					_ = y_9
					__local_var_10_14 := gopurs_runtime.IntAdd(x_8, int64(2))
					_ = __local_var_10_14
					__local_var_11_15 := gopurs_runtime.IntSub(y_9, int64(1))
					_ = __local_var_11_15
					var __t16 int64
					{
						if (__local_var_11_15) <= (int64(0)) {
							__t16 = __local_var_10_14
							goto end_branch_16
						}
					}
					{
						x_8_loop = __local_var_10_14
						y_9_loop = __local_var_11_15
						continue f_7_13_10
					}
				end_branch_16:
					__loop_res_17 = __t16
					goto __loop_done_17
				}
			}
		}
	__loop_done_17:
		;
		__local_var_8_18 := __loop_res_17
		result_9_19 := (__local_var_8_18) == (int64(200000))
		_ = result_9_19
		message_10_20 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_8_18))
		__local_var_11_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_20))
		_ = __local_var_11_21
		var __t24 gopurs_runtime.Value
		if (result_9_19) != (true) {
			__t24 = gopurs_runtime.Apply(__local_var_11_21, gopurs_runtime.Value{})
		} else {
			__t24 = Get_Data_Unit_unit()
		}
		_dollar___unused_12_23 := __t24
		_ = _dollar___unused_12_23
		_dollar___unused_12_22 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_10_20), gopurs_runtime.Bool(result_9_19), gopurs_runtime.Value{})
		_ = _dollar___unused_12_22
		var Call_local_Main_f_13_25_11 func(int64, int64) int64
		_ = Call_local_Main_f_13_25_11
		Call_local_Main_f_13_25_11 = func(x_14 int64, y_15 int64) int64 {
			var __loop_res_29 int64
			{
				var x_prime__17_loop int64 = x_14
				_ = x_prime__17_loop
				var y_prime__18_loop int64 = gopurs_runtime.IntSub(y_15, int64(1))
				_ = y_prime__18_loop
			g_16_26_12:
				for {
					if false {
						continue g_16_26_12
					}
					var x_prime__17 int64 = x_prime__17_loop
					_ = x_prime__17
					var y_prime__18 int64 = y_prime__18_loop
					_ = y_prime__18
					var __t28 int64
					{
						if (y_prime__18) <= (int64(0)) {
							__t28 = x_prime__17
							goto end_branch_28
						}
					}
					{
						var __t27 int64
						{
							if (y_prime__18) > (int64(50000)) {
								x_prime__17_loop = gopurs_runtime.IntAdd(x_prime__17, int64(3))
								y_prime__18_loop = gopurs_runtime.IntSub(y_prime__18, int64(1))
								continue g_16_26_12
							}
						}
						{
							__t27 = Call_local_Main_f_13_25_11(gopurs_runtime.IntAdd(x_prime__17, int64(2)), y_prime__18)
						}
						__t28 = __t27
					}
				end_branch_28:
					__loop_res_29 = __t28
					goto __loop_done_29
				}
			}
		__loop_done_29:
			;
			return __loop_res_29
		}
		__local_var_14_30 := Call_local_Main_f_13_25_11(int64(0), int64(100000))
		result_15_31 := (__local_var_14_30) == (int64(249997))
		_ = result_15_31
		message_16_32 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(249997)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_14_30))
		__local_var_17_33 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_32))
		_ = __local_var_17_33
		var __t36 gopurs_runtime.Value
		if (result_15_31) != (true) {
			__t36 = gopurs_runtime.Apply(__local_var_17_33, gopurs_runtime.Value{})
		} else {
			__t36 = Get_Data_Unit_unit()
		}
		_dollar___unused_18_35 := __t36
		_ = _dollar___unused_18_35
		_dollar___unused_18_34 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_16_32), gopurs_runtime.Bool(result_15_31), gopurs_runtime.Value{})
		_ = _dollar___unused_18_34
		var __loop_res_39 int64
		{
			var x_20_loop int64 = int64(0)
			_ = x_20_loop
			var y_21_loop int64 = int64(100000)
			_ = y_21_loop
			if (y_21_loop) <= (int64(0)) {
				__loop_res_39 = x_20_loop
				goto __loop_done_39
			}
			if (((y_21_loop) > (int64(0))) && ((y_21_loop) <= (int64(2147483647)))) && ((x_20_loop) == (int64(int32(x_20_loop)))) {
				if (int64(1)) > (y_21_loop) {
					__loop_res_39 = x_20_loop
					goto __loop_done_39
				}
				scev_cnt := (uint64((y_21_loop) - (int64(1)))) + (uint64(1))
				__loop_res_39 = int64(int32((uint64(x_20_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_39
			}
			if ((x_20_loop) == (int64(int32(x_20_loop)))) && ((y_21_loop) == (int64(int32(y_21_loop)))) {
				x_20_loop := int32(x_20_loop)
				y_21_loop := int32(y_21_loop)
			f_19_37_13__i32:
				for {
					if false {
						continue f_19_37_13__i32
					}
					x_20 := x_20_loop
					_ = x_20
					y_21 := y_21_loop
					_ = y_21
					var __t38 int64
					{
						if (y_21) <= (int32(0)) {
							__t38 = int64(x_20)
							goto end_branch_38__i32
						}
					}
					{
						x_20_loop = (x_20) + (int32(2))
						y_21_loop = (y_21) - (int32(1))
						continue f_19_37_13__i32
					}
				end_branch_38__i32:
					__loop_res_39 = __t38
					goto __loop_done_39
				}
			} else {
			f_19_37_13:
				for {
					if false {
						continue f_19_37_13
					}
					var x_20 int64 = x_20_loop
					_ = x_20
					var y_21 int64 = y_21_loop
					_ = y_21
					var __t38 int64
					{
						if (y_21) <= (int64(0)) {
							__t38 = x_20
							goto end_branch_38
						}
					}
					{
						x_20_loop = gopurs_runtime.IntAdd(x_20, int64(2))
						y_21_loop = gopurs_runtime.IntSub(y_21, int64(1))
						continue f_19_37_13
					}
				end_branch_38:
					__loop_res_39 = __t38
					goto __loop_done_39
				}
			}
		}
	__loop_done_39:
		;
		__local_var_20_40 := __loop_res_39
		result_21_41 := (__local_var_20_40) == (int64(200000))
		_ = result_21_41
		message_22_42 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200000)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_20_40))
		__local_var_23_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_42))
		_ = __local_var_23_43
		var __t46 gopurs_runtime.Value
		if (result_21_41) != (true) {
			__t46 = gopurs_runtime.Apply(__local_var_23_43, gopurs_runtime.Value{})
		} else {
			__t46 = Get_Data_Unit_unit()
		}
		_dollar___unused_24_45 := __t46
		_ = _dollar___unused_24_45
		_dollar___unused_24_44 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_22_42), gopurs_runtime.Bool(result_21_41), gopurs_runtime.Value{})
		_ = _dollar___unused_24_44
		var __loop_res_49 int64
		{
			var x_26_loop int64 = int64(0)
			_ = x_26_loop
			var __eta_loc_0_49_loop int64 = int64(100)
			_ = __eta_loc_0_49_loop
			if ((x_26_loop) == (int64(int32(x_26_loop)))) && ((__eta_loc_0_49_loop) == (int64(int32(__eta_loc_0_49_loop)))) {
				x_26_loop := int32(x_26_loop)
				__eta_loc_0_49_loop := int32(__eta_loc_0_49_loop)
			f_25_47_14__i32:
				for {
					if false {
						continue f_25_47_14__i32
					}
					x_26 := x_26_loop
					_ = x_26
					__eta_loc_0_49 := __eta_loc_0_49_loop
					_ = __eta_loc_0_49
					var __t48 int64
					{
						if (x_26) > (int32(1000)) {
							__t48 = int64((x_26) + (__eta_loc_0_49))
							goto end_branch_48__i32
						}
					}
					{
						x_26_loop = (x_26) + (int32(10))
						__eta_loc_0_49_loop = (__eta_loc_0_49) - (int32(1))
						continue f_25_47_14__i32
					}
				end_branch_48__i32:
					__loop_res_49 = __t48
					goto __loop_done_49
				}
			} else {
			f_25_47_14:
				for {
					if false {
						continue f_25_47_14
					}
					var x_26 int64 = x_26_loop
					_ = x_26
					var __eta_loc_0_49 int64 = __eta_loc_0_49_loop
					_ = __eta_loc_0_49
					var __t48 int64
					{
						if (x_26) > (int64(1000)) {
							__t48 = gopurs_runtime.IntAdd(x_26, __eta_loc_0_49)
							goto end_branch_48
						}
					}
					{
						x_26_loop = gopurs_runtime.IntAdd(x_26, int64(10))
						__eta_loc_0_49_loop = gopurs_runtime.IntSub(__eta_loc_0_49, int64(1))
						continue f_25_47_14
					}
				end_branch_48:
					__loop_res_49 = __t48
					goto __loop_done_49
				}
			}
		}
	__loop_done_49:
		;
		__local_var_26_50 := __loop_res_49
		result_27_51 := (__local_var_26_50) == (int64(1009))
		_ = result_27_51
		message_28_52 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1009)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_26_50))
		__local_var_29_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_52))
		_ = __local_var_29_53
		var __t56 gopurs_runtime.Value
		if (result_27_51) != (true) {
			__t56 = gopurs_runtime.Apply(__local_var_29_53, gopurs_runtime.Value{})
		} else {
			__t56 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_55 := __t56
		_ = _dollar___unused_30_55
		_dollar___unused_30_54 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_52), gopurs_runtime.Bool(result_27_51), gopurs_runtime.Value{})
		_ = _dollar___unused_30_54
		var __loop_res_59 int64
		{
			var x_32_loop int64 = int64(0)
			_ = x_32_loop
			var y_33_loop int64 = int64(100)
			_ = y_33_loop
			if (y_33_loop) <= (int64(0)) {
				__loop_res_59 = x_32_loop
				goto __loop_done_59
			}
			if (((y_33_loop) > (int64(0))) && ((y_33_loop) <= (int64(2147483647)))) && ((x_32_loop) == (int64(int32(x_32_loop)))) {
				if (int64(1)) > (y_33_loop) {
					__loop_res_59 = x_32_loop
					goto __loop_done_59
				}
				scev_cnt := (uint64((y_33_loop) - (int64(1)))) + (uint64(1))
				__loop_res_59 = int64(int32((uint64(x_32_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_59
			}
			if ((x_32_loop) == (int64(int32(x_32_loop)))) && ((y_33_loop) == (int64(int32(y_33_loop)))) {
				x_32_loop := int32(x_32_loop)
				y_33_loop := int32(y_33_loop)
			f_31_57_15__i32:
				for {
					if false {
						continue f_31_57_15__i32
					}
					x_32 := x_32_loop
					_ = x_32
					y_33 := y_33_loop
					_ = y_33
					var __t58 int64
					{
						if (y_33) <= (int32(0)) {
							__t58 = int64(x_32)
							goto end_branch_58__i32
						}
					}
					{
						x_32_loop = (x_32) + (int32(2))
						y_33_loop = (y_33) - (int32(1))
						continue f_31_57_15__i32
					}
				end_branch_58__i32:
					__loop_res_59 = __t58
					goto __loop_done_59
				}
			} else {
			f_31_57_15:
				for {
					if false {
						continue f_31_57_15
					}
					var x_32 int64 = x_32_loop
					_ = x_32
					var y_33 int64 = y_33_loop
					_ = y_33
					var __t58 int64
					{
						if (y_33) <= (int64(0)) {
							__t58 = x_32
							goto end_branch_58
						}
					}
					{
						x_32_loop = gopurs_runtime.IntAdd(x_32, int64(2))
						y_33_loop = gopurs_runtime.IntSub(y_33, int64(1))
						continue f_31_57_15
					}
				end_branch_58:
					__loop_res_59 = __t58
					goto __loop_done_59
				}
			}
		}
	__loop_done_59:
		;
		__local_var_32_60 := __loop_res_59
		result_33_61 := (__local_var_32_60) == (int64(200))
		_ = result_33_61
		message_34_62 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_32_60))
		__local_var_35_63 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_62))
		_ = __local_var_35_63
		var __t66 gopurs_runtime.Value
		if (result_33_61) != (true) {
			__t66 = gopurs_runtime.Apply(__local_var_35_63, gopurs_runtime.Value{})
		} else {
			__t66 = Get_Data_Unit_unit()
		}
		_dollar___unused_36_65 := __t66
		_ = _dollar___unused_36_65
		_dollar___unused_36_64 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_34_62), gopurs_runtime.Bool(result_33_61), gopurs_runtime.Value{})
		_ = _dollar___unused_36_64
		var Call_local_Main_f_37_67_16 func(int64, int64) int64
		_ = Call_local_Main_f_37_67_16
		var f_37_67_16 gopurs_runtime.Value
		_ = f_37_67_16
		Call_local_Main_f_37_67_16 = func(x_38 int64, y_39 int64) int64 {
			g__3466805691_40_68 := gopurs_runtime.Apply(f_37_67_16, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_38, int64(2))))
			_ = g__3466805691_40_68
			var __t69 int64
			{
				if (y_39) <= (int64(0)) {
					__t69 = x_38
					goto end_branch_69
				}
			}
			{
				__t69 = gopurs_runtime.Apply(g__3466805691_40_68, gopurs_runtime.Int(gopurs_runtime.IntSub(y_39, int64(1)))).IntVal
			}
		end_branch_69:
			return __t69
		}
		f_37_67_16 = gopurs_runtime.Func2(func(x_38_loop_val gopurs_runtime.Value, y_39_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_local_Main_f_37_67_16(x_38_loop_val.IntVal, y_39_loop_val.IntVal))
		})
		__local_var_38_70 := Call_local_Main_f_37_67_16(int64(0), int64(100))
		result_39_71 := (__local_var_38_70) == (int64(200))
		_ = result_39_71
		message_40_72 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_38_70))
		__local_var_41_73 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_40_72))
		_ = __local_var_41_73
		var __t76 gopurs_runtime.Value
		if (result_39_71) != (true) {
			__t76 = gopurs_runtime.Apply(__local_var_41_73, gopurs_runtime.Value{})
		} else {
			__t76 = Get_Data_Unit_unit()
		}
		_dollar___unused_42_75 := __t76
		_ = _dollar___unused_42_75
		_dollar___unused_42_74 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_40_72), gopurs_runtime.Bool(result_39_71), gopurs_runtime.Value{})
		_ = _dollar___unused_42_74
		var __loop_res_79 int64
		{
			var x_44_loop int64 = int64(0)
			_ = x_44_loop
			var y_45_loop int64 = int64(100)
			_ = y_45_loop
			if (y_45_loop) <= (int64(0)) {
				__loop_res_79 = x_44_loop
				goto __loop_done_79
			}
			if (((y_45_loop) > (int64(0))) && ((y_45_loop) <= (int64(2147483647)))) && ((x_44_loop) == (int64(int32(x_44_loop)))) {
				if (int64(1)) > (y_45_loop) {
					__loop_res_79 = x_44_loop
					goto __loop_done_79
				}
				scev_cnt := (uint64((y_45_loop) - (int64(1)))) + (uint64(1))
				__loop_res_79 = int64(int32((uint64(x_44_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_79
			}
			if ((x_44_loop) == (int64(int32(x_44_loop)))) && ((y_45_loop) == (int64(int32(y_45_loop)))) {
				x_44_loop := int32(x_44_loop)
				y_45_loop := int32(y_45_loop)
			f_43_77_17__i32:
				for {
					if false {
						continue f_43_77_17__i32
					}
					x_44 := x_44_loop
					_ = x_44
					y_45 := y_45_loop
					_ = y_45
					var __t78 int64
					{
						if (y_45) <= (int32(0)) {
							__t78 = int64(x_44)
							goto end_branch_78__i32
						}
					}
					{
						x_44_loop = (x_44) + (int32(2))
						y_45_loop = (y_45) - (int32(1))
						continue f_43_77_17__i32
					}
				end_branch_78__i32:
					__loop_res_79 = __t78
					goto __loop_done_79
				}
			} else {
			f_43_77_17:
				for {
					if false {
						continue f_43_77_17
					}
					var x_44 int64 = x_44_loop
					_ = x_44
					var y_45 int64 = y_45_loop
					_ = y_45
					var __t78 int64
					{
						if (y_45) <= (int64(0)) {
							__t78 = x_44
							goto end_branch_78
						}
					}
					{
						x_44_loop = gopurs_runtime.IntAdd(x_44, int64(2))
						y_45_loop = gopurs_runtime.IntSub(y_45, int64(1))
						continue f_43_77_17
					}
				end_branch_78:
					__loop_res_79 = __t78
					goto __loop_done_79
				}
			}
		}
	__loop_done_79:
		;
		__local_var_44_80 := __loop_res_79
		result_45_81 := (__local_var_44_80) == (int64(200))
		_ = result_45_81
		message_46_82 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(200)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_44_80))
		__local_var_47_83 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_46_82))
		_ = __local_var_47_83
		var __t86 gopurs_runtime.Value
		if (result_45_81) != (true) {
			__t86 = gopurs_runtime.Apply(__local_var_47_83, gopurs_runtime.Value{})
		} else {
			__t86 = Get_Data_Unit_unit()
		}
		_dollar___unused_48_85 := __t86
		_ = _dollar___unused_48_85
		_dollar___unused_48_84 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_46_82), gopurs_runtime.Bool(result_45_81), gopurs_runtime.Value{})
		_ = _dollar___unused_48_84
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
