package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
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
				g__3466805691_3_1 := gopurs_runtime.Apply(f_0_0_6, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_1, int64(2))))
				_ = g__3466805691_3_1
				var __t2 int64
				{
					if (y_2) <= (int64(0)) {
						__t2 = x_1
						goto end_branch_2
					}
				}
				{
					__t2 = gopurs_runtime.Apply(g__3466805691_3_1, gopurs_runtime.Int(gopurs_runtime.IntSub(y_2, int64(1)))).IntVal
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
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_10(int64(0), int64(100000)), int64(200000)}), gopurs_runtime.Value{})
		_ = __local_var_0_0
		__local_var_1_5 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_12(int64(0), int64(100000)), int64(200000)}), gopurs_runtime.Value{})
		_ = __local_var_1_5
		__local_var_2_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_14(int64(0), int64(100000)), int64(249997)}), gopurs_runtime.Value{})
		_ = __local_var_2_10
		__local_var_3_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_18(int64(0), int64(100000)), int64(200000)}), gopurs_runtime.Value{})
		_ = __local_var_3_15
		__local_var_4_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_20(int64(0), int64(100)), int64(1009)}), gopurs_runtime.Value{})
		_ = __local_var_4_18
		__local_var_5_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_22(int64(0), int64(100)), int64(200)}), gopurs_runtime.Value{})
		_ = __local_var_5_21
		var Call_local_Main_f_6_25_23 func(int64, int64) int64
		_ = Call_local_Main_f_6_25_23
		var f_6_25_23 gopurs_runtime.Value
		_ = f_6_25_23
		Call_local_Main_f_6_25_23 = func(x_7 int64, y_8 int64) int64 {
			g__3466805691_9_26 := gopurs_runtime.Apply(f_6_25_23, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_7, int64(2))))
			_ = g__3466805691_9_26
			var __t27 int64
			{
				if (y_8) <= (int64(0)) {
					__t27 = x_7
					goto end_branch_27
				}
			}
			{
				__t27 = gopurs_runtime.Apply(g__3466805691_9_26, gopurs_runtime.Int(gopurs_runtime.IntSub(y_8, int64(1)))).IntVal
			}
		end_branch_27:
			return __t27
		}
		f_6_25_23 = gopurs_runtime.Func2(func(x_7_loop_val gopurs_runtime.Value, y_8_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_local_Main_f_6_25_23(x_7_loop_val.IntVal, y_8_loop_val.IntVal))
		})
		__local_var_6_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_local_Main_f_6_25_23(int64(0), int64(100)), int64(200)}), gopurs_runtime.Value{})
		_ = __local_var_6_24
		__local_var_7_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_25(int64(0), int64(100)), int64(200)}), gopurs_runtime.Value{})
		_ = __local_var_7_28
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
	var Call_local_Main_f_1_0_8 func(int64, int64) int64 = func(x_2_loop int64, __eta_loc_0_4_loop int64) int64 {
	f_1_0_8:
		for {
			if false {
				continue f_1_0_8
			}
			var x_2 int64 = x_2_loop
			_ = x_2
			var __eta_loc_0_4 int64 = __eta_loc_0_4_loop
			_ = __eta_loc_0_4
			var __t1 int64
			{
				if (x_2) > (func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
				}(int64(10), y0_0)) {
					__t1 = gopurs_runtime.IntAdd(x_2, __eta_loc_0_4)
					goto end_branch_1
				}
			}
			{
				x_2_loop = gopurs_runtime.IntAdd(x_2, int64(10))
				__eta_loc_0_4_loop = gopurs_runtime.IntSub(__eta_loc_0_4, int64(1))
				continue f_1_0_8
				__t1 = func() int64 { panic("unreachable") }()
			}
		end_branch_1:
			return __t1
		}
	}
	_ = Call_local_Main_f_1_0_8
	return Call_local_Main_f_1_0_8(int64(0), y0_0)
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

func Call_Main___gopurs_localrec_12(x_2_loop int64, y_3_loop int64) int64 {
	if ((x_2_loop) == (int64(int32(x_2_loop)))) && ((y_3_loop) == (int64(int32(y_3_loop)))) {
		return func() int64 {
			x_2_loop := int32(x_2_loop)
			y_3_loop := int32(y_3_loop)
		f_1_6_11:
			for {
				if false {
					continue f_1_6_11
				}
				x_2 := x_2_loop
				y_3 := y_3_loop
				__local_var_4_7 := int64((x_2) + (int32(2)))
				_ = __local_var_4_7
				__local_var_5_8 := int64((y_3) - (int32(1)))
				_ = __local_var_5_8
				var __t9 int64
				{
					if (int32(__local_var_5_8)) <= (int32(0)) {
						__t9 = __local_var_4_7
						goto end_branch_9
					}
				}
				{
					x_2_loop = int32(__local_var_4_7)
					y_3_loop = int32(__local_var_5_8)
					continue f_1_6_11
					__t9 = func() int64 { panic("unreachable") }()
				}
			end_branch_9:
				return __t9
			}
		}()
	}
f_1_6_11:
	for {
		if false {
			continue f_1_6_11
		}
		var x_2 int64 = x_2_loop
		_ = x_2
		var y_3 int64 = y_3_loop
		_ = y_3
		__local_var_4_7 := gopurs_runtime.IntAdd(x_2, int64(2))
		_ = __local_var_4_7
		__local_var_5_8 := gopurs_runtime.IntSub(y_3, int64(1))
		_ = __local_var_5_8
		var __t9 int64
		{
			if (__local_var_5_8) <= (int64(0)) {
				__t9 = __local_var_4_7
				goto end_branch_9
			}
		}
		{
			x_2_loop = __local_var_4_7
			y_3_loop = __local_var_5_8
			continue f_1_6_11
			__t9 = func() int64 { panic("unreachable") }()
		}
	end_branch_9:
		return __t9
	}
}

func Call_Main___gopurs_localrec_16(x_prime__6_loop int64, y_prime__7_loop int64) int64 {
g_5_12_15:
	for {
		if false {
			continue g_5_12_15
		}
		var x_prime__6 int64 = x_prime__6_loop
		_ = x_prime__6
		var y_prime__7 int64 = y_prime__7_loop
		_ = y_prime__7
		var __t14 int64
		{
			if (y_prime__7) <= (int64(0)) {
				__t14 = x_prime__6
				goto end_branch_14
			}
		}
		{
			var __t13 int64
			{
				if (y_prime__7) > (int64(50000)) {
					x_prime__6_loop = gopurs_runtime.IntAdd(x_prime__6, int64(3))
					y_prime__7_loop = gopurs_runtime.IntSub(y_prime__7, int64(1))
					continue g_5_12_15
					__t13 = func() int64 { panic("unreachable") }()
					goto end_branch_13
				}
			}
			{
				__t13 = Call_Main___gopurs_localrec_14(gopurs_runtime.IntAdd(x_prime__6, int64(2)), y_prime__7)
			}
		end_branch_13:
			__t14 = __t13
		}
	end_branch_14:
		return __t14
	}
}

func Call_Main___gopurs_localrec_14(x_3 int64, y_4 int64) int64 {
	return Call_Main___gopurs_localrec_16(x_3, gopurs_runtime.IntSub(y_4, int64(1)))
}

func Call_Main___gopurs_localrec_18(x_4_loop int64, y_5_loop int64) int64 {
	if (y_5_loop) <= (int64(0)) {
		return x_4_loop
	}
	if (((y_5_loop) > (int64(0))) && ((y_5_loop) <= (int64(2147483647)))) && ((x_4_loop) == (int64(int32(x_4_loop)))) {
		if (int64(1)) > (y_5_loop) {
			return x_4_loop
		}
		scev_cnt := (uint64((y_5_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(x_4_loop)) + ((scev_cnt) * (uint64(2)))))
	}
	if ((x_4_loop) == (int64(int32(x_4_loop)))) && ((y_5_loop) == (int64(int32(y_5_loop)))) {
		return func() int64 {
			x_4_loop := int32(x_4_loop)
			y_5_loop := int32(y_5_loop)
		f_3_16_17:
			for {
				if false {
					continue f_3_16_17
				}
				x_4 := x_4_loop
				_ = x_4
				y_5 := y_5_loop
				_ = y_5
				var __t17 int64
				{
					if (y_5) <= (int32(0)) {
						__t17 = int64(x_4)
						goto end_branch_17
					}
				}
				{
					x_4_loop = (x_4) + (int32(2))
					y_5_loop = (y_5) - (int32(1))
					continue f_3_16_17
					__t17 = func() int64 { panic("unreachable") }()
				}
			end_branch_17:
				return __t17
			}
		}()
	}
f_3_16_17:
	for {
		if false {
			continue f_3_16_17
		}
		var x_4 int64 = x_4_loop
		_ = x_4
		var y_5 int64 = y_5_loop
		_ = y_5
		var __t17 int64
		{
			if (y_5) <= (int64(0)) {
				__t17 = x_4
				goto end_branch_17
			}
		}
		{
			x_4_loop = gopurs_runtime.IntAdd(x_4, int64(2))
			y_5_loop = gopurs_runtime.IntSub(y_5, int64(1))
			continue f_3_16_17
			__t17 = func() int64 { panic("unreachable") }()
		}
	end_branch_17:
		return __t17
	}
}

func Call_Main___gopurs_localrec_20(x_5_loop int64, __eta_loc_0_10_loop int64) int64 {
	if ((x_5_loop) == (int64(int32(x_5_loop)))) && ((__eta_loc_0_10_loop) == (int64(int32(__eta_loc_0_10_loop)))) {
		return func() int64 {
			x_5_loop := int32(x_5_loop)
			__eta_loc_0_10_loop := int32(__eta_loc_0_10_loop)
		f_4_19_19:
			for {
				if false {
					continue f_4_19_19
				}
				x_5 := x_5_loop
				_ = x_5
				__eta_loc_0_10 := __eta_loc_0_10_loop
				_ = __eta_loc_0_10
				var __t20 int64
				{
					if (x_5) > (int32(1000)) {
						__t20 = int64((x_5) + (__eta_loc_0_10))
						goto end_branch_20
					}
				}
				{
					x_5_loop = (x_5) + (int32(10))
					__eta_loc_0_10_loop = (__eta_loc_0_10) - (int32(1))
					continue f_4_19_19
					__t20 = func() int64 { panic("unreachable") }()
				}
			end_branch_20:
				return __t20
			}
		}()
	}
f_4_19_19:
	for {
		if false {
			continue f_4_19_19
		}
		var x_5 int64 = x_5_loop
		_ = x_5
		var __eta_loc_0_10 int64 = __eta_loc_0_10_loop
		_ = __eta_loc_0_10
		var __t20 int64
		{
			if (x_5) > (int64(1000)) {
				__t20 = gopurs_runtime.IntAdd(x_5, __eta_loc_0_10)
				goto end_branch_20
			}
		}
		{
			x_5_loop = gopurs_runtime.IntAdd(x_5, int64(10))
			__eta_loc_0_10_loop = gopurs_runtime.IntSub(__eta_loc_0_10, int64(1))
			continue f_4_19_19
			__t20 = func() int64 { panic("unreachable") }()
		}
	end_branch_20:
		return __t20
	}
}

func Call_Main___gopurs_localrec_22(x_6_loop int64, y_7_loop int64) int64 {
	if (y_7_loop) <= (int64(0)) {
		return x_6_loop
	}
	if (((y_7_loop) > (int64(0))) && ((y_7_loop) <= (int64(2147483647)))) && ((x_6_loop) == (int64(int32(x_6_loop)))) {
		if (int64(1)) > (y_7_loop) {
			return x_6_loop
		}
		scev_cnt := (uint64((y_7_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(x_6_loop)) + ((scev_cnt) * (uint64(2)))))
	}
	if ((x_6_loop) == (int64(int32(x_6_loop)))) && ((y_7_loop) == (int64(int32(y_7_loop)))) {
		return func() int64 {
			x_6_loop := int32(x_6_loop)
			y_7_loop := int32(y_7_loop)
		f_5_22_21:
			for {
				if false {
					continue f_5_22_21
				}
				x_6 := x_6_loop
				_ = x_6
				y_7 := y_7_loop
				_ = y_7
				var __t23 int64
				{
					if (y_7) <= (int32(0)) {
						__t23 = int64(x_6)
						goto end_branch_23
					}
				}
				{
					x_6_loop = (x_6) + (int32(2))
					y_7_loop = (y_7) - (int32(1))
					continue f_5_22_21
					__t23 = func() int64 { panic("unreachable") }()
				}
			end_branch_23:
				return __t23
			}
		}()
	}
f_5_22_21:
	for {
		if false {
			continue f_5_22_21
		}
		var x_6 int64 = x_6_loop
		_ = x_6
		var y_7 int64 = y_7_loop
		_ = y_7
		var __t23 int64
		{
			if (y_7) <= (int64(0)) {
				__t23 = x_6
				goto end_branch_23
			}
		}
		{
			x_6_loop = gopurs_runtime.IntAdd(x_6, int64(2))
			y_7_loop = gopurs_runtime.IntSub(y_7, int64(1))
			continue f_5_22_21
			__t23 = func() int64 { panic("unreachable") }()
		}
	end_branch_23:
		return __t23
	}
}

func Call_Main___gopurs_localrec_25(x_8_loop int64, y_9_loop int64) int64 {
	if (y_9_loop) <= (int64(0)) {
		return x_8_loop
	}
	if (((y_9_loop) > (int64(0))) && ((y_9_loop) <= (int64(2147483647)))) && ((x_8_loop) == (int64(int32(x_8_loop)))) {
		if (int64(1)) > (y_9_loop) {
			return x_8_loop
		}
		scev_cnt := (uint64((y_9_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(x_8_loop)) + ((scev_cnt) * (uint64(2)))))
	}
	if ((x_8_loop) == (int64(int32(x_8_loop)))) && ((y_9_loop) == (int64(int32(y_9_loop)))) {
		return func() int64 {
			x_8_loop := int32(x_8_loop)
			y_9_loop := int32(y_9_loop)
		f_7_29_24:
			for {
				if false {
					continue f_7_29_24
				}
				x_8 := x_8_loop
				_ = x_8
				y_9 := y_9_loop
				_ = y_9
				var __t30 int64
				{
					if (y_9) <= (int32(0)) {
						__t30 = int64(x_8)
						goto end_branch_30
					}
				}
				{
					x_8_loop = (x_8) + (int32(2))
					y_9_loop = (y_9) - (int32(1))
					continue f_7_29_24
					__t30 = func() int64 { panic("unreachable") }()
				}
			end_branch_30:
				return __t30
			}
		}()
	}
f_7_29_24:
	for {
		if false {
			continue f_7_29_24
		}
		var x_8 int64 = x_8_loop
		_ = x_8
		var y_9 int64 = y_9_loop
		_ = y_9
		var __t30 int64
		{
			if (y_9) <= (int64(0)) {
				__t30 = x_8
				goto end_branch_30
			}
		}
		{
			x_8_loop = gopurs_runtime.IntAdd(x_8, int64(2))
			y_9_loop = gopurs_runtime.IntSub(y_9, int64(1))
			continue f_7_29_24
			__t30 = func() int64 { panic("unreachable") }()
		}
	end_branch_30:
		return __t30
	}
}
