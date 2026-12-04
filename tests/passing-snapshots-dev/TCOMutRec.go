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

var cache_Main_tco4 gopurs_runtime.Value
var once_Main_tco4 sync.Once

func Get_Main_tco4() gopurs_runtime.Value {
	once_Main_tco4.Do(func() {
		cache_Main_tco4 = func() gopurs_runtime.Value {
			var Call_local_Main_f_0_0_0 func(int64, int64) int64 = func(x_1_loop int64, y_2_loop int64) int64 {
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
							var __t1 int64
							{
								if (y_2) <= (int32(0)) {
									__t1 = int64(x_1)
									goto end_branch_1
								}
							}
							{
								x_1_loop = (x_1) + (int32(2))
								y_2_loop = (y_2) - (int32(1))
								continue f_0_0_0
								__t1 = func() int64 { panic("unreachable") }()
							}
						end_branch_1:
							return __t1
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
					var __t1 int64
					{
						if (y_2) <= (int64(0)) {
							__t1 = x_1
							goto end_branch_1
						}
					}
					{
						x_1_loop = gopurs_runtime.IntAdd(x_1, int64(2))
						y_2_loop = gopurs_runtime.IntSub(y_2, int64(1))
						continue f_0_0_0
						__t1 = func() int64 { panic("unreachable") }()
					}
				end_branch_1:
					return __t1
				}
			}
			_ = Call_local_Main_f_0_0_0
			var f_0_0_0 gopurs_runtime.Value
			_ = f_0_0_0
			f_0_0_0 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f_0_0_0(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f_0_0_0, gopurs_runtime.Int(int64(0)))
		}()
	})
	return cache_Main_tco4
}

func Get_Main_tco3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(y0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_tco3(y0_0_box.IntVal))
	})
}

var cache_Main_tco2 gopurs_runtime.Value
var once_Main_tco2 sync.Once

func Get_Main_tco2() gopurs_runtime.Value {
	once_Main_tco2.Do(func() {
		cache_Main_tco2 = func() gopurs_runtime.Value {
			var Call_local_Main_f_0_0_3 func(int64, int64) int64 = func(x_1_loop int64, y_2_loop int64) int64 {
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
							var __t3 int64
							{
								if (int32(__local_var_4_2)) <= (int32(0)) {
									__t3 = __local_var_3_1
									goto end_branch_3
								}
							}
							{
								x_1_loop = int32(__local_var_3_1)
								y_2_loop = int32(__local_var_4_2)
								continue f_0_0_3
								__t3 = func() int64 { panic("unreachable") }()
							}
						end_branch_3:
							return __t3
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
						continue f_0_0_3
						__t3 = func() int64 { panic("unreachable") }()
					}
				end_branch_3:
					return __t3
				}
			}
			_ = Call_local_Main_f_0_0_3
			var f_0_0_3 gopurs_runtime.Value
			_ = f_0_0_3
			f_0_0_3 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f_0_0_3(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f_0_0_3, gopurs_runtime.Int(int64(0)))
		}()
	})
	return cache_Main_tco2
}

var cache_Main_tco1 gopurs_runtime.Value
var once_Main_tco1 sync.Once

func Get_Main_tco1() gopurs_runtime.Value {
	once_Main_tco1.Do(func() {
		cache_Main_tco1 = func() gopurs_runtime.Value {
			var Call_local_Main_f_0_0_4 func(int64, int64) int64 = func(x_1_loop int64, y_2_loop int64) int64 {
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
							var __t3 int64
							{
								if (int32(__local_var_4_2)) <= (int32(0)) {
									__t3 = __local_var_3_1
									goto end_branch_3
								}
							}
							{
								x_1_loop = int32(__local_var_3_1)
								y_2_loop = int32(__local_var_4_2)
								continue f_0_0_4
								__t3 = func() int64 { panic("unreachable") }()
							}
						end_branch_3:
							return __t3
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
						continue f_0_0_4
						__t3 = func() int64 { panic("unreachable") }()
					}
				end_branch_3:
					return __t3
				}
			}
			_ = Call_local_Main_f_0_0_4
			var f_0_0_4 gopurs_runtime.Value
			_ = f_0_0_4
			f_0_0_4 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f_0_0_4(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f_0_0_4, gopurs_runtime.Int(int64(0)))
		}()
	})
	return cache_Main_tco1
}

var cache_Main_ntco4 gopurs_runtime.Value
var once_Main_ntco4 sync.Once

func Get_Main_ntco4() gopurs_runtime.Value {
	once_Main_ntco4.Do(func() {
		cache_Main_ntco4 = func() gopurs_runtime.Value {
			var Call_local_Main_f_0_0_5 func(int64, int64) int64 = func(x_1_loop int64, y_2_loop int64) int64 {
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
							var __t1 int64
							{
								if (y_2) <= (int32(0)) {
									__t1 = int64(x_1)
									goto end_branch_1
								}
							}
							{
								x_1_loop = (x_1) + (int32(2))
								y_2_loop = (y_2) - (int32(1))
								continue f_0_0_5
								__t1 = func() int64 { panic("unreachable") }()
							}
						end_branch_1:
							return __t1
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
					var __t1 int64
					{
						if (y_2) <= (int64(0)) {
							__t1 = x_1
							goto end_branch_1
						}
					}
					{
						x_1_loop = gopurs_runtime.IntAdd(x_1, int64(2))
						y_2_loop = gopurs_runtime.IntSub(y_2, int64(1))
						continue f_0_0_5
						__t1 = func() int64 { panic("unreachable") }()
					}
				end_branch_1:
					return __t1
				}
			}
			_ = Call_local_Main_f_0_0_5
			var f_0_0_5 gopurs_runtime.Value
			_ = f_0_0_5
			f_0_0_5 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f_0_0_5(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f_0_0_5, gopurs_runtime.Int(int64(0)))
		}()
	})
	return cache_Main_ntco4
}

var cache_Main_ntco3 gopurs_runtime.Value
var once_Main_ntco3 sync.Once

func Get_Main_ntco3() gopurs_runtime.Value {
	once_Main_ntco3.Do(func() {
		cache_Main_ntco3 = func() gopurs_runtime.Value {
			var Call_local_Main_f_0_0_6 func(int64, int64) int64
			_ = Call_local_Main_f_0_0_6
			var f_0_0_6 gopurs_runtime.Value
			_ = f_0_0_6
			Call_local_Main_f_0_0_6 = func(x_1 int64, y_2 int64) int64 {
				g_3_1 := gopurs_runtime.Apply(f_0_0_6, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_1, int64(2))))
				_ = g_3_1
				var __t2 int64
				{
					if (y_2) <= (int64(0)) {
						__t2 = x_1
						goto end_branch_2
					}
				}
				{
					__t2 = gopurs_runtime.Apply(g_3_1, gopurs_runtime.Int(gopurs_runtime.IntSub(y_2, int64(1)))).IntVal
				}
			end_branch_2:
				return __t2
			}
			f_0_0_6 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f_0_0_6(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f_0_0_6, gopurs_runtime.Int(int64(0)))
		}()
	})
	return cache_Main_ntco3
}

var cache_Main_ntco2 gopurs_runtime.Value
var once_Main_ntco2 sync.Once

func Get_Main_ntco2() gopurs_runtime.Value {
	once_Main_ntco2.Do(func() {
		cache_Main_ntco2 = func() gopurs_runtime.Value {
			var Call_local_Main_f_0_0_7 func(int64, int64) int64 = func(x_1_loop int64, y_2_loop int64) int64 {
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
							var __t1 int64
							{
								if (y_2) <= (int32(0)) {
									__t1 = int64(x_1)
									goto end_branch_1
								}
							}
							{
								x_1_loop = (x_1) + (int32(2))
								y_2_loop = (y_2) - (int32(1))
								continue f_0_0_7
								__t1 = func() int64 { panic("unreachable") }()
							}
						end_branch_1:
							return __t1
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
					var __t1 int64
					{
						if (y_2) <= (int64(0)) {
							__t1 = x_1
							goto end_branch_1
						}
					}
					{
						x_1_loop = gopurs_runtime.IntAdd(x_1, int64(2))
						y_2_loop = gopurs_runtime.IntSub(y_2, int64(1))
						continue f_0_0_7
						__t1 = func() int64 { panic("unreachable") }()
					}
				end_branch_1:
					return __t1
				}
			}
			_ = Call_local_Main_f_0_0_7
			var f_0_0_7 gopurs_runtime.Value
			_ = f_0_0_7
			f_0_0_7 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f_0_0_7(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f_0_0_7, gopurs_runtime.Int(int64(0)))
		}()
	})
	return cache_Main_ntco2
}

func Get_Main_ntco1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(y0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_ntco1(y0_0_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main___gopurs_localrec_10(int64(0), int64(100000)), int64(200000)}))
		_dollar___unused_1_5 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_5
		_dollar___unused_2_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main___gopurs_localrec_12(int64(0), int64(100000)), int64(200000)}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_6
		_dollar___unused_3_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main___gopurs_localrec_14(int64(0), int64(100000)), int64(249997)}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_11
		_dollar___unused_4_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main___gopurs_localrec_18(int64(0), int64(100000)), int64(200000)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_16
		_dollar___unused_5_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(Call_Main___gopurs_localrec_20(int64(0)), gopurs_runtime.Int(int64(100))).IntVal, int64(1009)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_19
		_dollar___unused_6_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main___gopurs_localrec_22(int64(0), int64(100)), int64(200)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_22
		var Call_local_Main_f_7_26_23 func(int64, int64) int64
		_ = Call_local_Main_f_7_26_23
		var f_7_26_23 gopurs_runtime.Value
		_ = f_7_26_23
		Call_local_Main_f_7_26_23 = func(x_8 int64, y_9 int64) int64 {
			g_10_27 := gopurs_runtime.Apply(f_7_26_23, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_8, int64(2))))
			_ = g_10_27
			var __t28 int64
			{
				if (y_9) <= (int64(0)) {
					__t28 = x_8
					goto end_branch_28
				}
			}
			{
				__t28 = gopurs_runtime.Apply(g_10_27, gopurs_runtime.Int(gopurs_runtime.IntSub(y_9, int64(1)))).IntVal
			}
		end_branch_28:
			return __t28
		}
		f_7_26_23 = gopurs_runtime.Func2(func(x_8_loop_val gopurs_runtime.Value, y_9_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_local_Main_f_7_26_23(x_8_loop_val.IntVal, y_9_loop_val.IntVal))
		})
		_dollar___unused_7_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_local_Main_f_7_26_23(int64(0), int64(100)), int64(200)}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_25
		_dollar___unused_8_29 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main___gopurs_localrec_25(int64(0), int64(100)), int64(200)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_29
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_tco3(y0_0 int64) int64 {
	var Call_local_Main_f_1_0_1 func(int64, int64) int64
	_ = Call_local_Main_f_1_0_1
	Call_local_Main_f_1_0_1 = func(x_2 int64, y_3 int64) int64 {
		var Call_local_Main_g_4_1_2 func(int64, int64) int64 = func(x_prime__5_loop int64, y_prime__6_loop int64) int64 {
		g_4_1_2:
			for {
				if false {
					continue g_4_1_2
				}
				var x_prime__5 int64 = x_prime__5_loop
				_ = x_prime__5
				var y_prime__6 int64 = y_prime__6_loop
				_ = y_prime__6
				var __t3 int64
				{
					if (y_prime__6) <= (int64(0)) {
						__t3 = x_prime__5
						goto end_branch_3
					}
				}
				{
					var __t2 int64
					{
						if (y_prime__6) > ((y0_0) >> (1)) {
							x_prime__5_loop = gopurs_runtime.IntAdd(x_prime__5, int64(3))
							y_prime__6_loop = gopurs_runtime.IntSub(y_prime__6, int64(1))
							continue g_4_1_2
							__t2 = func() int64 { panic("unreachable") }()
							goto end_branch_2
						}
					}
					{
						__t2 = Call_local_Main_f_1_0_1(gopurs_runtime.IntAdd(x_prime__5, int64(2)), y_prime__6)
					}
				end_branch_2:
					__t3 = __t2
				}
			end_branch_3:
				return __t3
			}
		}
		_ = Call_local_Main_g_4_1_2
		return Call_local_Main_g_4_1_2(x_2, gopurs_runtime.IntSub(y_3, int64(1)))
	}
	return Call_local_Main_f_1_0_1(int64(0), y0_0)
}

func Call_Main_ntco1(y0_0 int64) int64 {
	var Call_local_Main_f_1_0_8 func(int64) gopurs_runtime.Value
	_ = Call_local_Main_f_1_0_8
	Call_local_Main_f_1_0_8 = func(x_2 int64) gopurs_runtime.Value {
		var __t1 gopurs_runtime.Value
		{
			if (x_2) > (func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(int64(10), y0_0)) {
				__t1 = gopurs_runtime.IntAddFunc(x_2)
				goto end_branch_1
			}
		}
		{
			__t1 = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(y_prime__3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(Call_local_Main_f_1_0_8(gopurs_runtime.IntAdd(x_2, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__3.IntVal, int64(1))))
			}), func(y_prime__3 int64) int64 {
				return gopurs_runtime.Apply(Call_local_Main_f_1_0_8(gopurs_runtime.IntAdd(x_2, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__3, int64(1)))).IntVal
			})
		}
	end_branch_1:
		return __t1
	}
	return gopurs_runtime.Apply(Call_local_Main_f_1_0_8(int64(0)), gopurs_runtime.Int(y0_0)).IntVal
}

func Call_Main___gopurs_localrec_10(x_1_loop int64, y_2_loop int64) int64 {
	if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
		return func() int64 {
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
					__t4 = func() int64 { panic("unreachable") }()
				}
			end_branch_4:
				return __t4
			}
		}()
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
			__t4 = func() int64 { panic("unreachable") }()
		}
	end_branch_4:
		return __t4
	}
}

func Call_Main___gopurs_localrec_12(x_3_loop int64, y_4_loop int64) int64 {
	if ((x_3_loop) == (int64(int32(x_3_loop)))) && ((y_4_loop) == (int64(int32(y_4_loop)))) {
		return func() int64 {
			x_3_loop := int32(x_3_loop)
			y_4_loop := int32(y_4_loop)
		f_2_7_11:
			for {
				if false {
					continue f_2_7_11
				}
				x_3 := x_3_loop
				y_4 := y_4_loop
				__local_var_5_8 := int64((x_3) + (int32(2)))
				_ = __local_var_5_8
				__local_var_6_9 := int64((y_4) - (int32(1)))
				_ = __local_var_6_9
				var __t10 int64
				{
					if (int32(__local_var_6_9)) <= (int32(0)) {
						__t10 = __local_var_5_8
						goto end_branch_10
					}
				}
				{
					x_3_loop = int32(__local_var_5_8)
					y_4_loop = int32(__local_var_6_9)
					continue f_2_7_11
					__t10 = func() int64 { panic("unreachable") }()
				}
			end_branch_10:
				return __t10
			}
		}()
	}
f_2_7_11:
	for {
		if false {
			continue f_2_7_11
		}
		var x_3 int64 = x_3_loop
		_ = x_3
		var y_4 int64 = y_4_loop
		_ = y_4
		__local_var_5_8 := gopurs_runtime.IntAdd(x_3, int64(2))
		_ = __local_var_5_8
		__local_var_6_9 := gopurs_runtime.IntSub(y_4, int64(1))
		_ = __local_var_6_9
		var __t10 int64
		{
			if (__local_var_6_9) <= (int64(0)) {
				__t10 = __local_var_5_8
				goto end_branch_10
			}
		}
		{
			x_3_loop = __local_var_5_8
			y_4_loop = __local_var_6_9
			continue f_2_7_11
			__t10 = func() int64 { panic("unreachable") }()
		}
	end_branch_10:
		return __t10
	}
}

func Call_Main___gopurs_localrec_16(x_prime__7_loop int64, y_prime__8_loop int64) int64 {
g_6_13_15:
	for {
		if false {
			continue g_6_13_15
		}
		var x_prime__7 int64 = x_prime__7_loop
		_ = x_prime__7
		var y_prime__8 int64 = y_prime__8_loop
		_ = y_prime__8
		var __t15 int64
		{
			if (y_prime__8) <= (int64(0)) {
				__t15 = x_prime__7
				goto end_branch_15
			}
		}
		{
			var __t14 int64
			{
				if (y_prime__8) > (int64(50000)) {
					x_prime__7_loop = gopurs_runtime.IntAdd(x_prime__7, int64(3))
					y_prime__8_loop = gopurs_runtime.IntSub(y_prime__8, int64(1))
					continue g_6_13_15
					__t14 = func() int64 { panic("unreachable") }()
					goto end_branch_14
				}
			}
			{
				__t14 = Call_Main___gopurs_localrec_14(gopurs_runtime.IntAdd(x_prime__7, int64(2)), y_prime__8)
			}
		end_branch_14:
			__t15 = __t14
		}
	end_branch_15:
		return __t15
	}
}

func Call_Main___gopurs_localrec_14(x_4 int64, y_5 int64) int64 {
	return Call_Main___gopurs_localrec_16(x_4, gopurs_runtime.IntSub(y_5, int64(1)))
}

func Call_Main___gopurs_localrec_18(x_5_loop int64, y_6_loop int64) int64 {
	if (y_6_loop) <= (int64(0)) {
		return x_5_loop
	}
	if (((y_6_loop) > (int64(0))) && ((y_6_loop) <= (int64(2147483647)))) && ((x_5_loop) == (int64(int32(x_5_loop)))) {
		if (int64(1)) > (y_6_loop) {
			return x_5_loop
		}
		scev_cnt := (uint64((y_6_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(x_5_loop)) + ((scev_cnt) * (uint64(2)))))
	}
	if ((x_5_loop) == (int64(int32(x_5_loop)))) && ((y_6_loop) == (int64(int32(y_6_loop)))) {
		return func() int64 {
			x_5_loop := int32(x_5_loop)
			y_6_loop := int32(y_6_loop)
		f_4_17_17:
			for {
				if false {
					continue f_4_17_17
				}
				x_5 := x_5_loop
				_ = x_5
				y_6 := y_6_loop
				_ = y_6
				var __t18 int64
				{
					if (y_6) <= (int32(0)) {
						__t18 = int64(x_5)
						goto end_branch_18
					}
				}
				{
					x_5_loop = (x_5) + (int32(2))
					y_6_loop = (y_6) - (int32(1))
					continue f_4_17_17
					__t18 = func() int64 { panic("unreachable") }()
				}
			end_branch_18:
				return __t18
			}
		}()
	}
f_4_17_17:
	for {
		if false {
			continue f_4_17_17
		}
		var x_5 int64 = x_5_loop
		_ = x_5
		var y_6 int64 = y_6_loop
		_ = y_6
		var __t18 int64
		{
			if (y_6) <= (int64(0)) {
				__t18 = x_5
				goto end_branch_18
			}
		}
		{
			x_5_loop = gopurs_runtime.IntAdd(x_5, int64(2))
			y_6_loop = gopurs_runtime.IntSub(y_6, int64(1))
			continue f_4_17_17
			__t18 = func() int64 { panic("unreachable") }()
		}
	end_branch_18:
		return __t18
	}
}

func Call_Main___gopurs_localrec_20(x_6 int64) gopurs_runtime.Value {
	var __t21 gopurs_runtime.Value
	{
		if (x_6) > (int64(1000)) {
			__t21 = gopurs_runtime.IntAddFunc(x_6)
			goto end_branch_21
		}
	}
	{
		__t21 = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(y_prime__7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Call_Main___gopurs_localrec_20(gopurs_runtime.IntAdd(x_6, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__7.IntVal, int64(1))))
		}), func(y_prime__7 int64) int64 {
			return gopurs_runtime.Apply(Call_Main___gopurs_localrec_20(gopurs_runtime.IntAdd(x_6, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__7, int64(1)))).IntVal
		})
	}
end_branch_21:
	return __t21
}

func Call_Main___gopurs_localrec_22(x_7_loop int64, y_8_loop int64) int64 {
	if (y_8_loop) <= (int64(0)) {
		return x_7_loop
	}
	if (((y_8_loop) > (int64(0))) && ((y_8_loop) <= (int64(2147483647)))) && ((x_7_loop) == (int64(int32(x_7_loop)))) {
		if (int64(1)) > (y_8_loop) {
			return x_7_loop
		}
		scev_cnt := (uint64((y_8_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(x_7_loop)) + ((scev_cnt) * (uint64(2)))))
	}
	if ((x_7_loop) == (int64(int32(x_7_loop)))) && ((y_8_loop) == (int64(int32(y_8_loop)))) {
		return func() int64 {
			x_7_loop := int32(x_7_loop)
			y_8_loop := int32(y_8_loop)
		f_6_23_21:
			for {
				if false {
					continue f_6_23_21
				}
				x_7 := x_7_loop
				_ = x_7
				y_8 := y_8_loop
				_ = y_8
				var __t24 int64
				{
					if (y_8) <= (int32(0)) {
						__t24 = int64(x_7)
						goto end_branch_24
					}
				}
				{
					x_7_loop = (x_7) + (int32(2))
					y_8_loop = (y_8) - (int32(1))
					continue f_6_23_21
					__t24 = func() int64 { panic("unreachable") }()
				}
			end_branch_24:
				return __t24
			}
		}()
	}
f_6_23_21:
	for {
		if false {
			continue f_6_23_21
		}
		var x_7 int64 = x_7_loop
		_ = x_7
		var y_8 int64 = y_8_loop
		_ = y_8
		var __t24 int64
		{
			if (y_8) <= (int64(0)) {
				__t24 = x_7
				goto end_branch_24
			}
		}
		{
			x_7_loop = gopurs_runtime.IntAdd(x_7, int64(2))
			y_8_loop = gopurs_runtime.IntSub(y_8, int64(1))
			continue f_6_23_21
			__t24 = func() int64 { panic("unreachable") }()
		}
	end_branch_24:
		return __t24
	}
}

func Call_Main___gopurs_localrec_25(x_9_loop int64, y_10_loop int64) int64 {
	if (y_10_loop) <= (int64(0)) {
		return x_9_loop
	}
	if (((y_10_loop) > (int64(0))) && ((y_10_loop) <= (int64(2147483647)))) && ((x_9_loop) == (int64(int32(x_9_loop)))) {
		if (int64(1)) > (y_10_loop) {
			return x_9_loop
		}
		scev_cnt := (uint64((y_10_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(x_9_loop)) + ((scev_cnt) * (uint64(2)))))
	}
	if ((x_9_loop) == (int64(int32(x_9_loop)))) && ((y_10_loop) == (int64(int32(y_10_loop)))) {
		return func() int64 {
			x_9_loop := int32(x_9_loop)
			y_10_loop := int32(y_10_loop)
		f_8_30_24:
			for {
				if false {
					continue f_8_30_24
				}
				x_9 := x_9_loop
				_ = x_9
				y_10 := y_10_loop
				_ = y_10
				var __t31 int64
				{
					if (y_10) <= (int32(0)) {
						__t31 = int64(x_9)
						goto end_branch_31
					}
				}
				{
					x_9_loop = (x_9) + (int32(2))
					y_10_loop = (y_10) - (int32(1))
					continue f_8_30_24
					__t31 = func() int64 { panic("unreachable") }()
				}
			end_branch_31:
				return __t31
			}
		}()
	}
f_8_30_24:
	for {
		if false {
			continue f_8_30_24
		}
		var x_9 int64 = x_9_loop
		_ = x_9
		var y_10 int64 = y_10_loop
		_ = y_10
		var __t31 int64
		{
			if (y_10) <= (int64(0)) {
				__t31 = x_9
				goto end_branch_31
			}
		}
		{
			x_9_loop = gopurs_runtime.IntAdd(x_9, int64(2))
			y_10_loop = gopurs_runtime.IntSub(y_10, int64(1))
			continue f_8_30_24
			__t31 = func() int64 { panic("unreachable") }()
		}
	end_branch_31:
		return __t31
	}
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}
