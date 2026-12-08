package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_lessThanOrEq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThanOrEq(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

func Get_Main_greaterThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_greaterThan(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

func Get_Main_div() gopurs_runtime.Value {
	return Get_Data_EuclideanRing_intDiv()
}

func Get_Main_mul() gopurs_runtime.Value {
	return Get_Data_Semiring_intMul()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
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
				__loop_res_5 = func() int64 {
					x_1_loop := int32(x_1_loop)
					y_2_loop := int32(y_2_loop)
				f_0_1_9:
					for {
						if false {
							continue f_0_1_9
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
								goto end_branch_4
							}
						}
						{
							x_1_loop = int32(__local_var_3_2)
							y_2_loop = int32(__local_var_4_3)
							continue f_0_1_9
						}
					end_branch_4:
						return __t4
					}
				}()
				goto __loop_done_5
			}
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
	__loop_done_5:
		;
		_dollar___unused_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{__loop_res_5, int64(200000)}), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		var __loop_res_11 int64
		{
			var x_2_loop int64 = int64(0)
			_ = x_2_loop
			var y_3_loop int64 = int64(100000)
			_ = y_3_loop
			if ((x_2_loop) == (int64(int32(x_2_loop)))) && ((y_3_loop) == (int64(int32(y_3_loop)))) {
				__loop_res_11 = func() int64 {
					x_2_loop := int32(x_2_loop)
					y_3_loop := int32(y_3_loop)
				f_1_7_10:
					for {
						if false {
							continue f_1_7_10
						}
						x_2 := x_2_loop
						y_3 := y_3_loop
						__local_var_4_8 := int64((x_2) + (int32(2)))
						_ = __local_var_4_8
						__local_var_5_9 := int64((y_3) - (int32(1)))
						_ = __local_var_5_9
						var __t10 int64
						{
							if (int32(__local_var_5_9)) <= (int32(0)) {
								__t10 = __local_var_4_8
								goto end_branch_10
							}
						}
						{
							x_2_loop = int32(__local_var_4_8)
							y_3_loop = int32(__local_var_5_9)
							continue f_1_7_10
						}
					end_branch_10:
						return __t10
					}
				}()
				goto __loop_done_11
			}
		f_1_7_10:
			for {
				if false {
					continue f_1_7_10
				}
				var x_2 int64 = x_2_loop
				_ = x_2
				var y_3 int64 = y_3_loop
				_ = y_3
				__local_var_4_8 := gopurs_runtime.IntAdd(x_2, int64(2))
				_ = __local_var_4_8
				__local_var_5_9 := gopurs_runtime.IntSub(y_3, int64(1))
				_ = __local_var_5_9
				var __t10 int64
				{
					if (__local_var_5_9) <= (int64(0)) {
						__t10 = __local_var_4_8
						goto end_branch_10
					}
				}
				{
					x_2_loop = __local_var_4_8
					y_3_loop = __local_var_5_9
					continue f_1_7_10
				}
			end_branch_10:
				__loop_res_11 = __t10
				goto __loop_done_11
			}
		}
	__loop_done_11:
		;
		_dollar___unused_1_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{__loop_res_11, int64(200000)}), gopurs_runtime.Value{})
		_ = _dollar___unused_1_6
		var Call_local_Main_f_2_13_11 func(int64, int64) int64
		_ = Call_local_Main_f_2_13_11
		Call_local_Main_f_2_13_11 = func(x_3 int64, y_4 int64) int64 {
			var __loop_res_17 int64
			{
				var x_prime__6_loop int64 = x_3
				_ = x_prime__6_loop
				var y_prime__7_loop int64 = gopurs_runtime.IntSub(y_4, int64(1))
				_ = y_prime__7_loop
			g_5_14_12:
				for {
					if false {
						continue g_5_14_12
					}
					var x_prime__6 int64 = x_prime__6_loop
					_ = x_prime__6
					var y_prime__7 int64 = y_prime__7_loop
					_ = y_prime__7
					var __t16 int64
					{
						if (y_prime__7) <= (int64(0)) {
							__t16 = x_prime__6
							goto end_branch_16
						}
					}
					{
						var __t15 int64
						{
							if (y_prime__7) > (int64(50000)) {
								x_prime__6_loop = gopurs_runtime.IntAdd(x_prime__6, int64(3))
								y_prime__7_loop = gopurs_runtime.IntSub(y_prime__7, int64(1))
								continue g_5_14_12
							}
						}
						{
							__t15 = Call_local_Main_f_2_13_11(gopurs_runtime.IntAdd(x_prime__6, int64(2)), y_prime__7)
						}
						__t16 = __t15
					}
				end_branch_16:
					__loop_res_17 = __t16
					goto __loop_done_17
				}
			}
		__loop_done_17:
			;
			return __loop_res_17
		}
		_dollar___unused_2_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_local_Main_f_2_13_11(int64(0), int64(100000)), int64(249997)}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_12
		var __loop_res_21 int64
		{
			var x_4_loop int64 = int64(0)
			_ = x_4_loop
			var y_5_loop int64 = int64(100000)
			_ = y_5_loop
			if (y_5_loop) <= (int64(0)) {
				__loop_res_21 = x_4_loop
				goto __loop_done_21
			}
			if (((y_5_loop) > (int64(0))) && ((y_5_loop) <= (int64(2147483647)))) && ((x_4_loop) == (int64(int32(x_4_loop)))) {
				if (int64(1)) > (y_5_loop) {
					__loop_res_21 = x_4_loop
					goto __loop_done_21
				}
				scev_cnt := (uint64((y_5_loop) - (int64(1)))) + (uint64(1))
				__loop_res_21 = int64(int32((uint64(x_4_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_21
			}
			if ((x_4_loop) == (int64(int32(x_4_loop)))) && ((y_5_loop) == (int64(int32(y_5_loop)))) {
				__loop_res_21 = func() int64 {
					x_4_loop := int32(x_4_loop)
					y_5_loop := int32(y_5_loop)
				f_3_19_13:
					for {
						if false {
							continue f_3_19_13
						}
						x_4 := x_4_loop
						_ = x_4
						y_5 := y_5_loop
						_ = y_5
						var __t20 int64
						{
							if (y_5) <= (int32(0)) {
								__t20 = int64(x_4)
								goto end_branch_20
							}
						}
						{
							x_4_loop = (x_4) + (int32(2))
							y_5_loop = (y_5) - (int32(1))
							continue f_3_19_13
						}
					end_branch_20:
						return __t20
					}
				}()
				goto __loop_done_21
			}
		f_3_19_13:
			for {
				if false {
					continue f_3_19_13
				}
				var x_4 int64 = x_4_loop
				_ = x_4
				var y_5 int64 = y_5_loop
				_ = y_5
				var __t20 int64
				{
					if (y_5) <= (int64(0)) {
						__t20 = x_4
						goto end_branch_20
					}
				}
				{
					x_4_loop = gopurs_runtime.IntAdd(x_4, int64(2))
					y_5_loop = gopurs_runtime.IntSub(y_5, int64(1))
					continue f_3_19_13
				}
			end_branch_20:
				__loop_res_21 = __t20
				goto __loop_done_21
			}
		}
	__loop_done_21:
		;
		_dollar___unused_3_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{__loop_res_21, int64(200000)}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_18
		var __loop_res_25 int64
		{
			var x_5_loop int64 = int64(0)
			_ = x_5_loop
			var __eta_loc_0_10_loop int64 = int64(100)
			_ = __eta_loc_0_10_loop
			if ((x_5_loop) == (int64(int32(x_5_loop)))) && ((__eta_loc_0_10_loop) == (int64(int32(__eta_loc_0_10_loop)))) {
				__loop_res_25 = func() int64 {
					x_5_loop := int32(x_5_loop)
					__eta_loc_0_10_loop := int32(__eta_loc_0_10_loop)
				f_4_23_14:
					for {
						if false {
							continue f_4_23_14
						}
						x_5 := x_5_loop
						_ = x_5
						__eta_loc_0_10 := __eta_loc_0_10_loop
						_ = __eta_loc_0_10
						var __t24 int64
						{
							if (x_5) > (int32(1000)) {
								__t24 = int64((x_5) + (__eta_loc_0_10))
								goto end_branch_24
							}
						}
						{
							x_5_loop = (x_5) + (int32(10))
							__eta_loc_0_10_loop = (__eta_loc_0_10) - (int32(1))
							continue f_4_23_14
						}
					end_branch_24:
						return __t24
					}
				}()
				goto __loop_done_25
			}
		f_4_23_14:
			for {
				if false {
					continue f_4_23_14
				}
				var x_5 int64 = x_5_loop
				_ = x_5
				var __eta_loc_0_10 int64 = __eta_loc_0_10_loop
				_ = __eta_loc_0_10
				var __t24 int64
				{
					if (x_5) > (int64(1000)) {
						__t24 = gopurs_runtime.IntAdd(x_5, __eta_loc_0_10)
						goto end_branch_24
					}
				}
				{
					x_5_loop = gopurs_runtime.IntAdd(x_5, int64(10))
					__eta_loc_0_10_loop = gopurs_runtime.IntSub(__eta_loc_0_10, int64(1))
					continue f_4_23_14
				}
			end_branch_24:
				__loop_res_25 = __t24
				goto __loop_done_25
			}
		}
	__loop_done_25:
		;
		_dollar___unused_4_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{__loop_res_25, int64(1009)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_22
		var __loop_res_29 int64
		{
			var x_6_loop int64 = int64(0)
			_ = x_6_loop
			var y_7_loop int64 = int64(100)
			_ = y_7_loop
			if (y_7_loop) <= (int64(0)) {
				__loop_res_29 = x_6_loop
				goto __loop_done_29
			}
			if (((y_7_loop) > (int64(0))) && ((y_7_loop) <= (int64(2147483647)))) && ((x_6_loop) == (int64(int32(x_6_loop)))) {
				if (int64(1)) > (y_7_loop) {
					__loop_res_29 = x_6_loop
					goto __loop_done_29
				}
				scev_cnt := (uint64((y_7_loop) - (int64(1)))) + (uint64(1))
				__loop_res_29 = int64(int32((uint64(x_6_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_29
			}
			if ((x_6_loop) == (int64(int32(x_6_loop)))) && ((y_7_loop) == (int64(int32(y_7_loop)))) {
				__loop_res_29 = func() int64 {
					x_6_loop := int32(x_6_loop)
					y_7_loop := int32(y_7_loop)
				f_5_27_15:
					for {
						if false {
							continue f_5_27_15
						}
						x_6 := x_6_loop
						_ = x_6
						y_7 := y_7_loop
						_ = y_7
						var __t28 int64
						{
							if (y_7) <= (int32(0)) {
								__t28 = int64(x_6)
								goto end_branch_28
							}
						}
						{
							x_6_loop = (x_6) + (int32(2))
							y_7_loop = (y_7) - (int32(1))
							continue f_5_27_15
						}
					end_branch_28:
						return __t28
					}
				}()
				goto __loop_done_29
			}
		f_5_27_15:
			for {
				if false {
					continue f_5_27_15
				}
				var x_6 int64 = x_6_loop
				_ = x_6
				var y_7 int64 = y_7_loop
				_ = y_7
				var __t28 int64
				{
					if (y_7) <= (int64(0)) {
						__t28 = x_6
						goto end_branch_28
					}
				}
				{
					x_6_loop = gopurs_runtime.IntAdd(x_6, int64(2))
					y_7_loop = gopurs_runtime.IntSub(y_7, int64(1))
					continue f_5_27_15
				}
			end_branch_28:
				__loop_res_29 = __t28
				goto __loop_done_29
			}
		}
	__loop_done_29:
		;
		_dollar___unused_5_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{__loop_res_29, int64(200)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_26
		var Call_local_Main_f_6_31_16 func(int64, int64) int64
		_ = Call_local_Main_f_6_31_16
		var f_6_31_16 gopurs_runtime.Value
		_ = f_6_31_16
		Call_local_Main_f_6_31_16 = func(x_7 int64, y_8 int64) int64 {
			g__3466805691_9_32 := gopurs_runtime.Apply(f_6_31_16, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_7, int64(2))))
			_ = g__3466805691_9_32
			var __t33 int64
			{
				if (y_8) <= (int64(0)) {
					__t33 = x_7
					goto end_branch_33
				}
			}
			{
				__t33 = gopurs_runtime.Apply(g__3466805691_9_32, gopurs_runtime.Int(gopurs_runtime.IntSub(y_8, int64(1)))).IntVal
			}
		end_branch_33:
			return __t33
		}
		f_6_31_16 = gopurs_runtime.Func2(func(x_7_loop_val gopurs_runtime.Value, y_8_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_local_Main_f_6_31_16(x_7_loop_val.IntVal, y_8_loop_val.IntVal))
		})
		_dollar___unused_6_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_local_Main_f_6_31_16(int64(0), int64(100)), int64(200)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_30
		var __loop_res_37 int64
		{
			var x_8_loop int64 = int64(0)
			_ = x_8_loop
			var y_9_loop int64 = int64(100)
			_ = y_9_loop
			if (y_9_loop) <= (int64(0)) {
				__loop_res_37 = x_8_loop
				goto __loop_done_37
			}
			if (((y_9_loop) > (int64(0))) && ((y_9_loop) <= (int64(2147483647)))) && ((x_8_loop) == (int64(int32(x_8_loop)))) {
				if (int64(1)) > (y_9_loop) {
					__loop_res_37 = x_8_loop
					goto __loop_done_37
				}
				scev_cnt := (uint64((y_9_loop) - (int64(1)))) + (uint64(1))
				__loop_res_37 = int64(int32((uint64(x_8_loop)) + ((scev_cnt) * (uint64(2)))))
				goto __loop_done_37
			}
			if ((x_8_loop) == (int64(int32(x_8_loop)))) && ((y_9_loop) == (int64(int32(y_9_loop)))) {
				__loop_res_37 = func() int64 {
					x_8_loop := int32(x_8_loop)
					y_9_loop := int32(y_9_loop)
				f_7_35_17:
					for {
						if false {
							continue f_7_35_17
						}
						x_8 := x_8_loop
						_ = x_8
						y_9 := y_9_loop
						_ = y_9
						var __t36 int64
						{
							if (y_9) <= (int32(0)) {
								__t36 = int64(x_8)
								goto end_branch_36
							}
						}
						{
							x_8_loop = (x_8) + (int32(2))
							y_9_loop = (y_9) - (int32(1))
							continue f_7_35_17
						}
					end_branch_36:
						return __t36
					}
				}()
				goto __loop_done_37
			}
		f_7_35_17:
			for {
				if false {
					continue f_7_35_17
				}
				var x_8 int64 = x_8_loop
				_ = x_8
				var y_9 int64 = y_9_loop
				_ = y_9
				var __t36 int64
				{
					if (y_9) <= (int64(0)) {
						__t36 = x_8
						goto end_branch_36
					}
				}
				{
					x_8_loop = gopurs_runtime.IntAdd(x_8, int64(2))
					y_9_loop = gopurs_runtime.IntSub(y_9, int64(1))
					continue f_7_35_17
				}
			end_branch_36:
				__loop_res_37 = __t36
				goto __loop_done_37
			}
		}
	__loop_done_37:
		;
		_dollar___unused_7_34 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{__loop_res_37, int64(200)}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_34
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_lessThanOrEq(a1_0 int64, a2_1 int64) bool {
	return (a1_0) <= (a2_1)
}

func Call_Main_greaterThan(a1_0 int64, a2_1 int64) bool {
	return (a1_0) > (a2_1)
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
			return func() int64 {
				x_1_loop := int32(x_1_loop)
				y_2_loop := int32(y_2_loop)
			f_0_0_0:
				for {
					if false {
						continue f_0_0_0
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
						continue f_0_0_0
					}
				}
			}()
		}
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
			return func() int64 {
				x_1_loop := int32(x_1_loop)
				y_2_loop := int32(y_2_loop)
			f_0_0_3:
				for {
					if false {
						continue f_0_0_3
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
						continue f_0_0_3
					}
				}
			}()
		}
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

func Call_Main_tco1(__eta_0_5 int64) int64 {
	{
		var x_1_loop int64 = int64(0)
		_ = x_1_loop
		var y_2_loop int64 = __eta_0_5
		_ = y_2_loop
		if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
			return func() int64 {
				x_1_loop := int32(x_1_loop)
				y_2_loop := int32(y_2_loop)
			f_0_0_4:
				for {
					if false {
						continue f_0_0_4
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
						continue f_0_0_4
					}
				}
			}()
		}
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
			return func() int64 {
				x_1_loop := int32(x_1_loop)
				y_2_loop := int32(y_2_loop)
			f_0_0_5:
				for {
					if false {
						continue f_0_0_5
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
						continue f_0_0_5
					}
				}
			}()
		}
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
			return func() int64 {
				x_1_loop := int32(x_1_loop)
				y_2_loop := int32(y_2_loop)
			f_0_0_7:
				for {
					if false {
						continue f_0_0_7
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
						continue f_0_0_7
					}
				}
			}()
		}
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

func Call_Main_ntco1(y0_0 int64) int64 {
	{
		var x_2_loop int64 = int64(0)
		_ = x_2_loop
		var __eta_loc_0_4_loop int64 = y0_0
		_ = __eta_loc_0_4_loop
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
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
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

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}
