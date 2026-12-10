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
		var __loop_res_5 int64
		{
			var x_1_loop int64 = int64(0)
			_ = x_1_loop
			var y_2_loop int64 = int64(100000)
			_ = y_2_loop
			if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
				x_1_loop := int32(x_1_loop)
				y_2_loop := int32(y_2_loop)
			f_0_1_10__i32:
				for {
					if false {
						continue f_0_1_10__i32
					}
					x_1 := x_1_loop
					y_2 := y_2_loop
					__local_var_3_2 := int64((x_1) + (int32(2)))
					_ = __local_var_3_2
					__local_var_4_3 := int64((y_2) - (int32(1)))
					_ = __local_var_4_3
					var __t4 int64
					{
						if (int32(__local_var_4_3)) <= (int32(0)) {
							__t4 = __local_var_3_2
							goto end_branch_4__i32
						}
					}
					{
						x_1_loop = int32(__local_var_3_2)
						y_2_loop = int32(__local_var_4_3)
						continue f_0_1_10__i32
					}
				end_branch_4__i32:
					__loop_res_5 = __t4
					goto __loop_done_5
				}
			} else {
			f_0_1_10:
				for {
					if false {
						continue f_0_1_10
					}
					var x_1 int64 = x_1_loop
					_ = x_1
					var y_2 int64 = y_2_loop
					_ = y_2
					__local_var_3_2 := gopurs_runtime.IntAdd(x_1, int64(2))
					_ = __local_var_3_2
					__local_var_4_3 := gopurs_runtime.IntSub(y_2, int64(1))
					_ = __local_var_4_3
					var __t4 int64
					{
						if (__local_var_4_3) <= (int64(0)) {
							__t4 = __local_var_3_2
							goto end_branch_4
						}
					}
					{
						x_1_loop = __local_var_3_2
						y_2_loop = __local_var_4_3
						continue f_0_1_10
					}
				end_branch_4:
					__loop_res_5 = __t4
					goto __loop_done_5
				}
			}
		}
	__loop_done_5:
		;
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_5), gopurs_runtime.Int(int64(200000))))
		_dollar___unused_1_6 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_6
		var __loop_res_12 int64
		{
			var x_3_loop int64 = int64(0)
			_ = x_3_loop
			var y_4_loop int64 = int64(100000)
			_ = y_4_loop
			if ((x_3_loop) == (int64(int32(x_3_loop)))) && ((y_4_loop) == (int64(int32(y_4_loop)))) {
				x_3_loop := int32(x_3_loop)
				y_4_loop := int32(y_4_loop)
			f_2_8_11__i32:
				for {
					if false {
						continue f_2_8_11__i32
					}
					x_3 := x_3_loop
					y_4 := y_4_loop
					__local_var_5_9 := int64((x_3) + (int32(2)))
					_ = __local_var_5_9
					__local_var_6_10 := int64((y_4) - (int32(1)))
					_ = __local_var_6_10
					var __t11 int64
					{
						if (int32(__local_var_6_10)) <= (int32(0)) {
							__t11 = __local_var_5_9
							goto end_branch_11__i32
						}
					}
					{
						x_3_loop = int32(__local_var_5_9)
						y_4_loop = int32(__local_var_6_10)
						continue f_2_8_11__i32
					}
				end_branch_11__i32:
					__loop_res_12 = __t11
					goto __loop_done_12
				}
			} else {
			f_2_8_11:
				for {
					if false {
						continue f_2_8_11
					}
					var x_3 int64 = x_3_loop
					_ = x_3
					var y_4 int64 = y_4_loop
					_ = y_4
					__local_var_5_9 := gopurs_runtime.IntAdd(x_3, int64(2))
					_ = __local_var_5_9
					__local_var_6_10 := gopurs_runtime.IntSub(y_4, int64(1))
					_ = __local_var_6_10
					var __t11 int64
					{
						if (__local_var_6_10) <= (int64(0)) {
							__t11 = __local_var_5_9
							goto end_branch_11
						}
					}
					{
						x_3_loop = __local_var_5_9
						y_4_loop = __local_var_6_10
						continue f_2_8_11
					}
				end_branch_11:
					__loop_res_12 = __t11
					goto __loop_done_12
				}
			}
		}
	__loop_done_12:
		;
		_dollar___unused_2_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_12), gopurs_runtime.Int(int64(200000))), gopurs_runtime.Value{})
		_ = _dollar___unused_2_7
		var Call_local_Main_f_3_14_12 func(int64, int64) int64
		_ = Call_local_Main_f_3_14_12
		Call_local_Main_f_3_14_12 = func(x_4 int64, y_5 int64) int64 {
			var __loop_res_18 int64
			{
				var x_prime__7_loop int64 = x_4
				_ = x_prime__7_loop
				var y_prime__8_loop int64 = gopurs_runtime.IntSub(y_5, int64(1))
				_ = y_prime__8_loop
			g_6_15_13:
				for {
					if false {
						continue g_6_15_13
					}
					var x_prime__7 int64 = x_prime__7_loop
					_ = x_prime__7
					var y_prime__8 int64 = y_prime__8_loop
					_ = y_prime__8
					var __t17 int64
					{
						if (y_prime__8) <= (int64(0)) {
							__t17 = x_prime__7
							goto end_branch_17
						}
					}
					{
						var __t16 int64
						{
							if (y_prime__8) > (int64(50000)) {
								x_prime__7_loop = gopurs_runtime.IntAdd(x_prime__7, int64(3))
								y_prime__8_loop = gopurs_runtime.IntSub(y_prime__8, int64(1))
								continue g_6_15_13
							}
						}
						{
							__t16 = Call_local_Main_f_3_14_12(gopurs_runtime.IntAdd(x_prime__7, int64(2)), y_prime__8)
						}
						__t17 = __t16
					}
				end_branch_17:
					__loop_res_18 = __t17
					goto __loop_done_18
				}
			}
		__loop_done_18:
			;
			return __loop_res_18
		}
		_dollar___unused_3_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_local_Main_f_3_14_12(int64(0), int64(100000))), gopurs_runtime.Int(int64(249997))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_13
		var __loop_res_22 int64
		{
			var x_5_loop int64 = int64(0)
			_ = x_5_loop
			var y_6_loop int64 = int64(100000)
			_ = y_6_loop
			if (y_6_loop) <= (int64(0)) {
				__loop_res_22 = x_5_loop
				goto __loop_done_22
			}
			if (((y_6_loop) > (int64(0))) && ((y_6_loop) <= (int64(2147483647)))) && ((x_5_loop) == (int64(int32(x_5_loop)))) {
				if (int64(1)) > (y_6_loop) {
					__loop_res_22 = x_5_loop
					goto __loop_done_22
				}
				scev_cnt := (uint64((y_6_loop) - (int64(1)))) + (uint64(1))
				__loop_res_22 = int64(int32((uint64(x_5_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_22
			}
			if ((x_5_loop) == (int64(int32(x_5_loop)))) && ((y_6_loop) == (int64(int32(y_6_loop)))) {
				x_5_loop := int32(x_5_loop)
				y_6_loop := int32(y_6_loop)
			f_4_20_14__i32:
				for {
					if false {
						continue f_4_20_14__i32
					}
					x_5 := x_5_loop
					_ = x_5
					y_6 := y_6_loop
					_ = y_6
					var __t21 int64
					{
						if (y_6) <= (int32(0)) {
							__t21 = int64(x_5)
							goto end_branch_21__i32
						}
					}
					{
						x_5_loop = (x_5) + (int32(2))
						y_6_loop = (y_6) - (int32(1))
						continue f_4_20_14__i32
					}
				end_branch_21__i32:
					__loop_res_22 = __t21
					goto __loop_done_22
				}
			} else {
			f_4_20_14:
				for {
					if false {
						continue f_4_20_14
					}
					var x_5 int64 = x_5_loop
					_ = x_5
					var y_6 int64 = y_6_loop
					_ = y_6
					var __t21 int64
					{
						if (y_6) <= (int64(0)) {
							__t21 = x_5
							goto end_branch_21
						}
					}
					{
						x_5_loop = gopurs_runtime.IntAdd(x_5, int64(2))
						y_6_loop = gopurs_runtime.IntSub(y_6, int64(1))
						continue f_4_20_14
					}
				end_branch_21:
					__loop_res_22 = __t21
					goto __loop_done_22
				}
			}
		}
	__loop_done_22:
		;
		_dollar___unused_4_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_22), gopurs_runtime.Int(int64(200000))), gopurs_runtime.Value{})
		_ = _dollar___unused_4_19
		_dollar___unused_5_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main___gopurs_localrec_16(int64(0)), gopurs_runtime.Int(int64(100))), gopurs_runtime.Int(int64(1009))), gopurs_runtime.Value{})
		_ = _dollar___unused_5_23
		var __loop_res_29 int64
		{
			var x_7_loop int64 = int64(0)
			_ = x_7_loop
			var y_8_loop int64 = int64(100)
			_ = y_8_loop
			if (y_8_loop) <= (int64(0)) {
				__loop_res_29 = x_7_loop
				goto __loop_done_29
			}
			if (((y_8_loop) > (int64(0))) && ((y_8_loop) <= (int64(2147483647)))) && ((x_7_loop) == (int64(int32(x_7_loop)))) {
				if (int64(1)) > (y_8_loop) {
					__loop_res_29 = x_7_loop
					goto __loop_done_29
				}
				scev_cnt := (uint64((y_8_loop) - (int64(1)))) + (uint64(1))
				__loop_res_29 = int64(int32((uint64(x_7_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_29
			}
			if ((x_7_loop) == (int64(int32(x_7_loop)))) && ((y_8_loop) == (int64(int32(y_8_loop)))) {
				x_7_loop := int32(x_7_loop)
				y_8_loop := int32(y_8_loop)
			f_6_27_17__i32:
				for {
					if false {
						continue f_6_27_17__i32
					}
					x_7 := x_7_loop
					_ = x_7
					y_8 := y_8_loop
					_ = y_8
					var __t28 int64
					{
						if (y_8) <= (int32(0)) {
							__t28 = int64(x_7)
							goto end_branch_28__i32
						}
					}
					{
						x_7_loop = (x_7) + (int32(2))
						y_8_loop = (y_8) - (int32(1))
						continue f_6_27_17__i32
					}
				end_branch_28__i32:
					__loop_res_29 = __t28
					goto __loop_done_29
				}
			} else {
			f_6_27_17:
				for {
					if false {
						continue f_6_27_17
					}
					var x_7 int64 = x_7_loop
					_ = x_7
					var y_8 int64 = y_8_loop
					_ = y_8
					var __t28 int64
					{
						if (y_8) <= (int64(0)) {
							__t28 = x_7
							goto end_branch_28
						}
					}
					{
						x_7_loop = gopurs_runtime.IntAdd(x_7, int64(2))
						y_8_loop = gopurs_runtime.IntSub(y_8, int64(1))
						continue f_6_27_17
					}
				end_branch_28:
					__loop_res_29 = __t28
					goto __loop_done_29
				}
			}
		}
	__loop_done_29:
		;
		_dollar___unused_6_26 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_29), gopurs_runtime.Int(int64(200))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_26
		var Call_local_Main_f_7_31_18 func(int64, int64) int64
		_ = Call_local_Main_f_7_31_18
		var f_7_31_18 gopurs_runtime.Value
		_ = f_7_31_18
		Call_local_Main_f_7_31_18 = func(x_8 int64, y_9 int64) int64 {
			g_10_32 := gopurs_runtime.Apply(f_7_31_18, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_8, int64(2))))
			_ = g_10_32
			var __t33 int64
			{
				if (y_9) <= (int64(0)) {
					__t33 = x_8
					goto end_branch_33
				}
			}
			{
				__t33 = gopurs_runtime.Apply(g_10_32, gopurs_runtime.Int(gopurs_runtime.IntSub(y_9, int64(1)))).IntVal
			}
		end_branch_33:
			return __t33
		}
		f_7_31_18 = gopurs_runtime.Func2(func(x_8_loop_val gopurs_runtime.Value, y_9_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_local_Main_f_7_31_18(x_8_loop_val.IntVal, y_9_loop_val.IntVal))
		})
		_dollar___unused_7_30 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_local_Main_f_7_31_18(int64(0), int64(100))), gopurs_runtime.Int(int64(200))), gopurs_runtime.Value{})
		_ = _dollar___unused_7_30
		var __loop_res_37 int64
		{
			var x_9_loop int64 = int64(0)
			_ = x_9_loop
			var y_10_loop int64 = int64(100)
			_ = y_10_loop
			if (y_10_loop) <= (int64(0)) {
				__loop_res_37 = x_9_loop
				goto __loop_done_37
			}
			if (((y_10_loop) > (int64(0))) && ((y_10_loop) <= (int64(2147483647)))) && ((x_9_loop) == (int64(int32(x_9_loop)))) {
				if (int64(1)) > (y_10_loop) {
					__loop_res_37 = x_9_loop
					goto __loop_done_37
				}
				scev_cnt := (uint64((y_10_loop) - (int64(1)))) + (uint64(1))
				__loop_res_37 = int64(int32((uint64(x_9_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_37
			}
			if ((x_9_loop) == (int64(int32(x_9_loop)))) && ((y_10_loop) == (int64(int32(y_10_loop)))) {
				x_9_loop := int32(x_9_loop)
				y_10_loop := int32(y_10_loop)
			f_8_35_19__i32:
				for {
					if false {
						continue f_8_35_19__i32
					}
					x_9 := x_9_loop
					_ = x_9
					y_10 := y_10_loop
					_ = y_10
					var __t36 int64
					{
						if (y_10) <= (int32(0)) {
							__t36 = int64(x_9)
							goto end_branch_36__i32
						}
					}
					{
						x_9_loop = (x_9) + (int32(2))
						y_10_loop = (y_10) - (int32(1))
						continue f_8_35_19__i32
					}
				end_branch_36__i32:
					__loop_res_37 = __t36
					goto __loop_done_37
				}
			} else {
			f_8_35_19:
				for {
					if false {
						continue f_8_35_19
					}
					var x_9 int64 = x_9_loop
					_ = x_9
					var y_10 int64 = y_10_loop
					_ = y_10
					var __t36 int64
					{
						if (y_10) <= (int64(0)) {
							__t36 = x_9
							goto end_branch_36
						}
					}
					{
						x_9_loop = gopurs_runtime.IntAdd(x_9, int64(2))
						y_10_loop = gopurs_runtime.IntSub(y_10, int64(1))
						continue f_8_35_19
					}
				end_branch_36:
					__loop_res_37 = __t36
					goto __loop_done_37
				}
			}
		}
	__loop_done_37:
		;
		_dollar___unused_8_34 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_37), gopurs_runtime.Int(int64(200))), gopurs_runtime.Value{})
		_ = _dollar___unused_8_34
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
		g_3_1 := gopurs_runtime.Apply(f_0_0_6, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_1, int64(2))))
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

func Call_Main___gopurs_localrec_9(__cap_0 int64, x_2 int64) gopurs_runtime.Value {
	{
		if (x_2) > (func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(int64(10), __cap_0)) {
			return gopurs_runtime.IntAddFunc(x_2)
		}
	}
	{
		return gopurs_runtime.WithFunctionData(gopurs_runtime.FuncCapInt2(Cap2P_Main_0, Cap2_Main_0, __cap_0, x_2), func(y_prime__3 int64) int64 {
			return gopurs_runtime.Apply(Call_Main___gopurs_localrec_9(__cap_0, gopurs_runtime.IntAdd(x_2, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__3, int64(1)))).IntVal
		})
	}
}

func Call_Main_ntco1(y0_0 int64) int64 {
	return gopurs_runtime.Apply(Call_Main___gopurs_localrec_9(y0_0, int64(0)), gopurs_runtime.Int(y0_0)).IntVal
}

func Call_Main___gopurs_localrec_16(x_6 int64) gopurs_runtime.Value {
	{
		if (x_6) > (int64(1000)) {
			return gopurs_runtime.IntAddFunc(x_6)
		}
	}
	{
		return gopurs_runtime.WithFunctionData(gopurs_runtime.FuncCapInt(Cap1_Main_1, x_6), func(y_prime__7 int64) int64 {
			return gopurs_runtime.Apply(Call_Main___gopurs_localrec_16(gopurs_runtime.IntAdd(x_6, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__7, int64(1)))).IntVal
		})
	}
}

func Cap2_Main_0(__cap_0 int64, x_2 int64, y_prime__3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Call_Main___gopurs_localrec_9(__cap_0, gopurs_runtime.IntAdd(x_2, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__3.IntVal, int64(1))))
}

func Cap2P_Main_0(__gopurs_cap int64, __gopurs_arg gopurs_runtime.Value) gopurs_runtime.Value {
	return Cap2_Main_0(int64(int32(__gopurs_cap)), (__gopurs_cap)>>(32), __gopurs_arg)
}

func Cap1_Main_1(x_6 int64, y_prime__7 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Call_Main___gopurs_localrec_16(gopurs_runtime.IntAdd(x_6, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__7.IntVal, int64(1))))
}
