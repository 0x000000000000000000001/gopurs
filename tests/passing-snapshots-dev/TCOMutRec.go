package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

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
			f_0_1_0__i32:
				for {
					if false {
						continue f_0_1_0__i32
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
						continue f_0_1_0__i32
					}
				end_branch_4__i32:
					__loop_res_5 = __t4
					goto __loop_done_5
				}
			} else {
			f_0_1_0:
				for {
					if false {
						continue f_0_1_0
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
						continue f_0_1_0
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
		_unused4_1_6 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused4_1_6
		var __loop_res_13 int64
		{
			var x_3_loop int64 = int64(0)
			_ = x_3_loop
			var y_4_loop int64 = int64(100000)
			_ = y_4_loop
			if ((x_3_loop) == (int64(int32(x_3_loop)))) && ((y_4_loop) == (int64(int32(y_4_loop)))) {
				x_3_loop := int32(x_3_loop)
				y_4_loop := int32(y_4_loop)
			f_2_8_1__i32:
				for {
					if false {
						continue f_2_8_1__i32
					}
					x_3 := x_3_loop
					y_4 := y_4_loop
					__local_var_5_9 := int64((x_3) + (int32(2)))
					_ = __local_var_5_9
					__local_var_6_10 := int64((y_4) - (int32(1)))
					__local_var_7_11 := (int32(__local_var_6_10)) <= (int32(0))
					_ = __local_var_7_11
					var __t12 int64
					if __local_var_7_11 {
						__t12 = __local_var_5_9
					} else {
						x_3_loop = int32(__local_var_5_9)
						y_4_loop = int32(__local_var_6_10)
						continue f_2_8_1__i32
					}
					__loop_res_13 = __t12
					goto __loop_done_13
				}
			} else {
			f_2_8_1:
				for {
					if false {
						continue f_2_8_1
					}
					var x_3 int64 = x_3_loop
					_ = x_3
					var y_4 int64 = y_4_loop
					_ = y_4
					__local_var_5_9 := gopurs_runtime.IntAdd(x_3, int64(2))
					_ = __local_var_5_9
					__local_var_6_10 := gopurs_runtime.IntSub(y_4, int64(1))
					__local_var_7_11 := (__local_var_6_10) <= (int64(0))
					_ = __local_var_7_11
					var __t12 int64
					if __local_var_7_11 {
						__t12 = __local_var_5_9
					} else {
						x_3_loop = __local_var_5_9
						y_4_loop = __local_var_6_10
						continue f_2_8_1
					}
					__loop_res_13 = __t12
					goto __loop_done_13
				}
			}
		}
	__loop_done_13:
		;
		_unused9_2_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_13), gopurs_runtime.Int(int64(200000))), gopurs_runtime.Value{})
		_ = _unused9_2_7
		var Call_local_Main_f_3_15_2 func(int64, int64) int64
		_ = Call_local_Main_f_3_15_2
		Call_local_Main_f_3_15_2 = func(x_4 int64, y_5 int64) int64 {
			var __loop_res_19 int64
			{
				var x_prime__7_loop int64 = x_4
				_ = x_prime__7_loop
				var y_prime__8_loop int64 = gopurs_runtime.IntSub(y_5, int64(1))
				_ = y_prime__8_loop
			g_6_16_3:
				for {
					if false {
						continue g_6_16_3
					}
					var x_prime__7 int64 = x_prime__7_loop
					_ = x_prime__7
					var y_prime__8 int64 = y_prime__8_loop
					_ = y_prime__8
					var __t18 int64
					{
						if (y_prime__8) <= (int64(0)) {
							__t18 = x_prime__7
							goto end_branch_18
						}
					}
					{
						var __t17 int64
						{
							if (y_prime__8) > (int64(50000)) {
								x_prime__7_loop = gopurs_runtime.IntAdd(x_prime__7, int64(3))
								y_prime__8_loop = gopurs_runtime.IntSub(y_prime__8, int64(1))
								continue g_6_16_3
							}
						}
						{
							__t17 = Call_local_Main_f_3_15_2(gopurs_runtime.IntAdd(x_prime__7, int64(2)), y_prime__8)
						}
						__t18 = __t17
					}
				end_branch_18:
					__loop_res_19 = __t18
					goto __loop_done_19
				}
			}
		__loop_done_19:
			;
			return __loop_res_19
		}
		_unused14_3_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_local_Main_f_3_15_2(int64(0), int64(100000))), gopurs_runtime.Int(int64(249997))), gopurs_runtime.Value{})
		_ = _unused14_3_14
		var __loop_res_23 int64
		{
			var x_5_loop int64 = int64(0)
			_ = x_5_loop
			var y_6_loop int64 = int64(100000)
			_ = y_6_loop
			if (y_6_loop) <= (int64(0)) {
				__loop_res_23 = x_5_loop
				goto __loop_done_23
			}
			if (((y_6_loop) > (int64(0))) && ((y_6_loop) <= (int64(2147483647)))) && ((x_5_loop) == (int64(int32(x_5_loop)))) {
				if (int64(1)) > (y_6_loop) {
					__loop_res_23 = x_5_loop
					goto __loop_done_23
				}
				scev_cnt := (uint64((y_6_loop) - (int64(1)))) + (uint64(1))
				__loop_res_23 = int64(int32((uint64(x_5_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_23
			}
			if ((x_5_loop) == (int64(int32(x_5_loop)))) && ((y_6_loop) == (int64(int32(y_6_loop)))) {
				x_5_loop := int32(x_5_loop)
				y_6_loop := int32(y_6_loop)
			f_4_21_4__i32:
				for {
					if false {
						continue f_4_21_4__i32
					}
					x_5 := x_5_loop
					_ = x_5
					y_6 := y_6_loop
					_ = y_6
					var __t22 int64
					{
						if (y_6) <= (int32(0)) {
							__t22 = int64(x_5)
							goto end_branch_22__i32
						}
					}
					{
						x_5_loop = (x_5) + (int32(2))
						y_6_loop = (y_6) - (int32(1))
						continue f_4_21_4__i32
					}
				end_branch_22__i32:
					__loop_res_23 = __t22
					goto __loop_done_23
				}
			} else {
			f_4_21_4:
				for {
					if false {
						continue f_4_21_4
					}
					var x_5 int64 = x_5_loop
					_ = x_5
					var y_6 int64 = y_6_loop
					_ = y_6
					var __t22 int64
					{
						if (y_6) <= (int64(0)) {
							__t22 = x_5
							goto end_branch_22
						}
					}
					{
						x_5_loop = gopurs_runtime.IntAdd(x_5, int64(2))
						y_6_loop = gopurs_runtime.IntSub(y_6, int64(1))
						continue f_4_21_4
					}
				end_branch_22:
					__loop_res_23 = __t22
					goto __loop_done_23
				}
			}
		}
	__loop_done_23:
		;
		_unused19_4_20 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_23), gopurs_runtime.Int(int64(200000))), gopurs_runtime.Value{})
		_ = _unused19_4_20
		_unused24_5_24 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main___gopurs_localrec_6(int64(0)), gopurs_runtime.Int(int64(100))), gopurs_runtime.Int(int64(1009))), gopurs_runtime.Value{})
		_ = _unused24_5_24
		var __loop_res_31 int64
		{
			var x_7_loop int64 = int64(0)
			_ = x_7_loop
			var y_8_loop int64 = int64(100)
			_ = y_8_loop
			if (y_8_loop) <= (int64(0)) {
				__loop_res_31 = x_7_loop
				goto __loop_done_31
			}
			if (((y_8_loop) > (int64(0))) && ((y_8_loop) <= (int64(2147483647)))) && ((x_7_loop) == (int64(int32(x_7_loop)))) {
				if (int64(1)) > (y_8_loop) {
					__loop_res_31 = x_7_loop
					goto __loop_done_31
				}
				scev_cnt := (uint64((y_8_loop) - (int64(1)))) + (uint64(1))
				__loop_res_31 = int64(int32((uint64(x_7_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_31
			}
			if ((x_7_loop) == (int64(int32(x_7_loop)))) && ((y_8_loop) == (int64(int32(y_8_loop)))) {
				x_7_loop := int32(x_7_loop)
				y_8_loop := int32(y_8_loop)
			f_6_29_7__i32:
				for {
					if false {
						continue f_6_29_7__i32
					}
					x_7 := x_7_loop
					_ = x_7
					y_8 := y_8_loop
					_ = y_8
					var __t30 int64
					{
						if (y_8) <= (int32(0)) {
							__t30 = int64(x_7)
							goto end_branch_30__i32
						}
					}
					{
						x_7_loop = (x_7) + (int32(2))
						y_8_loop = (y_8) - (int32(1))
						continue f_6_29_7__i32
					}
				end_branch_30__i32:
					__loop_res_31 = __t30
					goto __loop_done_31
				}
			} else {
			f_6_29_7:
				for {
					if false {
						continue f_6_29_7
					}
					var x_7 int64 = x_7_loop
					_ = x_7
					var y_8 int64 = y_8_loop
					_ = y_8
					var __t30 int64
					{
						if (y_8) <= (int64(0)) {
							__t30 = x_7
							goto end_branch_30
						}
					}
					{
						x_7_loop = gopurs_runtime.IntAdd(x_7, int64(2))
						y_8_loop = gopurs_runtime.IntSub(y_8, int64(1))
						continue f_6_29_7
					}
				end_branch_30:
					__loop_res_31 = __t30
					goto __loop_done_31
				}
			}
		}
	__loop_done_31:
		;
		_unused29_6_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_31), gopurs_runtime.Int(int64(200))), gopurs_runtime.Value{})
		_ = _unused29_6_28
		var Call_local_Main_f_7_33_8 func(int64, int64) int64
		_ = Call_local_Main_f_7_33_8
		var f_7_33_8 gopurs_runtime.Value
		_ = f_7_33_8
		Call_local_Main_f_7_33_8 = func(x_8 int64, y_9 int64) int64 {
			g_10_34 := gopurs_runtime.Apply(f_7_33_8, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_8, int64(2))))
			_ = g_10_34
			var __t35 int64
			{
				if (y_9) <= (int64(0)) {
					__t35 = x_8
					goto end_branch_35
				}
			}
			{
				__t35 = gopurs_runtime.Apply(g_10_34, gopurs_runtime.Int(gopurs_runtime.IntSub(y_9, int64(1)))).IntVal
			}
		end_branch_35:
			return __t35
		}
		f_7_33_8 = gopurs_runtime.Func2(func(x_8_loop_val gopurs_runtime.Value, y_9_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_local_Main_f_7_33_8(x_8_loop_val.IntVal, y_9_loop_val.IntVal))
		})
		_unused34_7_32 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_local_Main_f_7_33_8(int64(0), int64(100))), gopurs_runtime.Int(int64(200))), gopurs_runtime.Value{})
		_ = _unused34_7_32
		var __loop_res_39 int64
		{
			var x_9_loop int64 = int64(0)
			_ = x_9_loop
			var y_10_loop int64 = int64(100)
			_ = y_10_loop
			if (y_10_loop) <= (int64(0)) {
				__loop_res_39 = x_9_loop
				goto __loop_done_39
			}
			if (((y_10_loop) > (int64(0))) && ((y_10_loop) <= (int64(2147483647)))) && ((x_9_loop) == (int64(int32(x_9_loop)))) {
				if (int64(1)) > (y_10_loop) {
					__loop_res_39 = x_9_loop
					goto __loop_done_39
				}
				scev_cnt := (uint64((y_10_loop) - (int64(1)))) + (uint64(1))
				__loop_res_39 = int64(int32((uint64(x_9_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_39
			}
			if ((x_9_loop) == (int64(int32(x_9_loop)))) && ((y_10_loop) == (int64(int32(y_10_loop)))) {
				x_9_loop := int32(x_9_loop)
				y_10_loop := int32(y_10_loop)
			f_8_37_9__i32:
				for {
					if false {
						continue f_8_37_9__i32
					}
					x_9 := x_9_loop
					_ = x_9
					y_10 := y_10_loop
					_ = y_10
					var __t38 int64
					{
						if (y_10) <= (int32(0)) {
							__t38 = int64(x_9)
							goto end_branch_38__i32
						}
					}
					{
						x_9_loop = (x_9) + (int32(2))
						y_10_loop = (y_10) - (int32(1))
						continue f_8_37_9__i32
					}
				end_branch_38__i32:
					__loop_res_39 = __t38
					goto __loop_done_39
				}
			} else {
			f_8_37_9:
				for {
					if false {
						continue f_8_37_9
					}
					var x_9 int64 = x_9_loop
					_ = x_9
					var y_10 int64 = y_10_loop
					_ = y_10
					var __t38 int64
					{
						if (y_10) <= (int64(0)) {
							__t38 = x_9
							goto end_branch_38
						}
					}
					{
						x_9_loop = gopurs_runtime.IntAdd(x_9, int64(2))
						y_10_loop = gopurs_runtime.IntSub(y_10, int64(1))
						continue f_8_37_9
					}
				end_branch_38:
					__loop_res_39 = __t38
					goto __loop_done_39
				}
			}
		}
	__loop_done_39:
		;
		_unused39_8_36 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_39), gopurs_runtime.Int(int64(200))), gopurs_runtime.Value{})
		_ = _unused39_8_36
		__ffi_effect_arg_41 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_41)
	})
}

func Call_Main___gopurs_localrec_6(x_6 int64) gopurs_runtime.Value {
	{
		if (x_6) > (int64(1000)) {
			return gopurs_runtime.IntAddFunc(x_6)
		}
	}
	{
		__native_fn_26 := func(y_prime__7 int64) int64 {
			return gopurs_runtime.Apply(Call_Main___gopurs_localrec_6(gopurs_runtime.IntAdd(x_6, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__7, int64(1)))).IntVal
		}
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(y_prime__7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_26(y_prime__7.IntVal))
		}), __native_fn_26)
	}
}
