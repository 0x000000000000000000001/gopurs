package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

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
			f_0_1_9__i32:
				for {
					if false {
						continue f_0_1_9__i32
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
						continue f_0_1_9__i32
					}
				end_branch_4__i32:
					__loop_res_5 = __t4
					goto __loop_done_5
				}
			} else {
			f_0_1_9:
				for {
					if false {
						continue f_0_1_9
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
						continue f_0_1_9
					}
				end_branch_4:
					__loop_res_5 = __t4
					goto __loop_done_5
				}
			}
		}
	__loop_done_5:
		;
		__local_var_0_0 := Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__loop_res_5, int64(200000)})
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
			f_2_8_10__i32:
				for {
					if false {
						continue f_2_8_10__i32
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
						continue f_2_8_10__i32
					}
				end_branch_11__i32:
					__loop_res_12 = __t11
					goto __loop_done_12
				}
			} else {
			f_2_8_10:
				for {
					if false {
						continue f_2_8_10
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
						continue f_2_8_10
					}
				end_branch_11:
					__loop_res_12 = __t11
					goto __loop_done_12
				}
			}
		}
	__loop_done_12:
		;
		_dollar___unused_2_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__loop_res_12, int64(200000)}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_7
		var Call_local_Main_f_3_14_11 func(int64, int64) int64
		_ = Call_local_Main_f_3_14_11
		Call_local_Main_f_3_14_11 = func(x_4 int64, y_5 int64) int64 {
			var __loop_res_18 int64
			{
				var x_prime__7_loop int64 = x_4
				_ = x_prime__7_loop
				var y_prime__8_loop int64 = gopurs_runtime.IntSub(y_5, int64(1))
				_ = y_prime__8_loop
			g_6_15_12:
				for {
					if false {
						continue g_6_15_12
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
								continue g_6_15_12
							}
						}
						{
							__t16 = Call_local_Main_f_3_14_11(gopurs_runtime.IntAdd(x_prime__7, int64(2)), y_prime__8)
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
		_dollar___unused_3_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_local_Main_f_3_14_11(int64(0), int64(100000)), int64(249997)}), gopurs_runtime.Value{})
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
			f_4_20_13__i32:
				for {
					if false {
						continue f_4_20_13__i32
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
						continue f_4_20_13__i32
					}
				end_branch_21__i32:
					__loop_res_22 = __t21
					goto __loop_done_22
				}
			} else {
			f_4_20_13:
				for {
					if false {
						continue f_4_20_13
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
						continue f_4_20_13
					}
				end_branch_21:
					__loop_res_22 = __t21
					goto __loop_done_22
				}
			}
		}
	__loop_done_22:
		;
		_dollar___unused_4_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__loop_res_22, int64(200000)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_19
		var __loop_res_26 int64
		{
			var x_6_loop int64 = int64(0)
			_ = x_6_loop
			var __eta_loc_0_11_loop int64 = int64(100)
			_ = __eta_loc_0_11_loop
			if ((x_6_loop) == (int64(int32(x_6_loop)))) && ((__eta_loc_0_11_loop) == (int64(int32(__eta_loc_0_11_loop)))) {
				x_6_loop := int32(x_6_loop)
				__eta_loc_0_11_loop := int32(__eta_loc_0_11_loop)
			f_5_24_14__i32:
				for {
					if false {
						continue f_5_24_14__i32
					}
					x_6 := x_6_loop
					_ = x_6
					__eta_loc_0_11 := __eta_loc_0_11_loop
					_ = __eta_loc_0_11
					var __t25 int64
					{
						if (x_6) > (int32(1000)) {
							__t25 = int64((x_6) + (__eta_loc_0_11))
							goto end_branch_25__i32
						}
					}
					{
						x_6_loop = (x_6) + (int32(10))
						__eta_loc_0_11_loop = (__eta_loc_0_11) - (int32(1))
						continue f_5_24_14__i32
					}
				end_branch_25__i32:
					__loop_res_26 = __t25
					goto __loop_done_26
				}
			} else {
			f_5_24_14:
				for {
					if false {
						continue f_5_24_14
					}
					var x_6 int64 = x_6_loop
					_ = x_6
					var __eta_loc_0_11 int64 = __eta_loc_0_11_loop
					_ = __eta_loc_0_11
					var __t25 int64
					{
						if (x_6) > (int64(1000)) {
							__t25 = gopurs_runtime.IntAdd(x_6, __eta_loc_0_11)
							goto end_branch_25
						}
					}
					{
						x_6_loop = gopurs_runtime.IntAdd(x_6, int64(10))
						__eta_loc_0_11_loop = gopurs_runtime.IntSub(__eta_loc_0_11, int64(1))
						continue f_5_24_14
					}
				end_branch_25:
					__loop_res_26 = __t25
					goto __loop_done_26
				}
			}
		}
	__loop_done_26:
		;
		_dollar___unused_5_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__loop_res_26, int64(1009)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_23
		var __loop_res_30 int64
		{
			var x_7_loop int64 = int64(0)
			_ = x_7_loop
			var y_8_loop int64 = int64(100)
			_ = y_8_loop
			if (y_8_loop) <= (int64(0)) {
				__loop_res_30 = x_7_loop
				goto __loop_done_30
			}
			if (((y_8_loop) > (int64(0))) && ((y_8_loop) <= (int64(2147483647)))) && ((x_7_loop) == (int64(int32(x_7_loop)))) {
				if (int64(1)) > (y_8_loop) {
					__loop_res_30 = x_7_loop
					goto __loop_done_30
				}
				scev_cnt := (uint64((y_8_loop) - (int64(1)))) + (uint64(1))
				__loop_res_30 = int64(int32((uint64(x_7_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_30
			}
			if ((x_7_loop) == (int64(int32(x_7_loop)))) && ((y_8_loop) == (int64(int32(y_8_loop)))) {
				x_7_loop := int32(x_7_loop)
				y_8_loop := int32(y_8_loop)
			f_6_28_15__i32:
				for {
					if false {
						continue f_6_28_15__i32
					}
					x_7 := x_7_loop
					_ = x_7
					y_8 := y_8_loop
					_ = y_8
					var __t29 int64
					{
						if (y_8) <= (int32(0)) {
							__t29 = int64(x_7)
							goto end_branch_29__i32
						}
					}
					{
						x_7_loop = (x_7) + (int32(2))
						y_8_loop = (y_8) - (int32(1))
						continue f_6_28_15__i32
					}
				end_branch_29__i32:
					__loop_res_30 = __t29
					goto __loop_done_30
				}
			} else {
			f_6_28_15:
				for {
					if false {
						continue f_6_28_15
					}
					var x_7 int64 = x_7_loop
					_ = x_7
					var y_8 int64 = y_8_loop
					_ = y_8
					var __t29 int64
					{
						if (y_8) <= (int64(0)) {
							__t29 = x_7
							goto end_branch_29
						}
					}
					{
						x_7_loop = gopurs_runtime.IntAdd(x_7, int64(2))
						y_8_loop = gopurs_runtime.IntSub(y_8, int64(1))
						continue f_6_28_15
					}
				end_branch_29:
					__loop_res_30 = __t29
					goto __loop_done_30
				}
			}
		}
	__loop_done_30:
		;
		_dollar___unused_6_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__loop_res_30, int64(200)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_27
		var Call_local_Main_f_7_32_16 func(int64, int64) int64
		_ = Call_local_Main_f_7_32_16
		var f_7_32_16 gopurs_runtime.Value
		_ = f_7_32_16
		Call_local_Main_f_7_32_16 = func(x_8 int64, y_9 int64) int64 {
			g__3466805691_10_33 := gopurs_runtime.Apply(f_7_32_16, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_8, int64(2))))
			_ = g__3466805691_10_33
			var __t34 int64
			{
				if (y_9) <= (int64(0)) {
					__t34 = x_8
					goto end_branch_34
				}
			}
			{
				__t34 = gopurs_runtime.Apply(g__3466805691_10_33, gopurs_runtime.Int(gopurs_runtime.IntSub(y_9, int64(1)))).IntVal
			}
		end_branch_34:
			return __t34
		}
		f_7_32_16 = gopurs_runtime.Func2(func(x_8_loop_val gopurs_runtime.Value, y_9_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_local_Main_f_7_32_16(x_8_loop_val.IntVal, y_9_loop_val.IntVal))
		})
		_dollar___unused_7_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_local_Main_f_7_32_16(int64(0), int64(100)), int64(200)}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_31
		var __loop_res_38 int64
		{
			var x_9_loop int64 = int64(0)
			_ = x_9_loop
			var y_10_loop int64 = int64(100)
			_ = y_10_loop
			if (y_10_loop) <= (int64(0)) {
				__loop_res_38 = x_9_loop
				goto __loop_done_38
			}
			if (((y_10_loop) > (int64(0))) && ((y_10_loop) <= (int64(2147483647)))) && ((x_9_loop) == (int64(int32(x_9_loop)))) {
				if (int64(1)) > (y_10_loop) {
					__loop_res_38 = x_9_loop
					goto __loop_done_38
				}
				scev_cnt := (uint64((y_10_loop) - (int64(1)))) + (uint64(1))
				__loop_res_38 = int64(int32((uint64(x_9_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_38
			}
			if ((x_9_loop) == (int64(int32(x_9_loop)))) && ((y_10_loop) == (int64(int32(y_10_loop)))) {
				x_9_loop := int32(x_9_loop)
				y_10_loop := int32(y_10_loop)
			f_8_36_17__i32:
				for {
					if false {
						continue f_8_36_17__i32
					}
					x_9 := x_9_loop
					_ = x_9
					y_10 := y_10_loop
					_ = y_10
					var __t37 int64
					{
						if (y_10) <= (int32(0)) {
							__t37 = int64(x_9)
							goto end_branch_37__i32
						}
					}
					{
						x_9_loop = (x_9) + (int32(2))
						y_10_loop = (y_10) - (int32(1))
						continue f_8_36_17__i32
					}
				end_branch_37__i32:
					__loop_res_38 = __t37
					goto __loop_done_38
				}
			} else {
			f_8_36_17:
				for {
					if false {
						continue f_8_36_17
					}
					var x_9 int64 = x_9_loop
					_ = x_9
					var y_10 int64 = y_10_loop
					_ = y_10
					var __t37 int64
					{
						if (y_10) <= (int64(0)) {
							__t37 = x_9
							goto end_branch_37
						}
					}
					{
						x_9_loop = gopurs_runtime.IntAdd(x_9, int64(2))
						y_10_loop = gopurs_runtime.IntSub(y_10, int64(1))
						continue f_8_36_17
					}
				end_branch_37:
					__loop_res_38 = __t37
					goto __loop_done_38
				}
			}
		}
	__loop_done_38:
		;
		_dollar___unused_8_35 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__loop_res_38, int64(200)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_35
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
