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
			var Call_local_Main_f__467072791_0_0_0 func(int64, int64) int64 = func(x_1_loop int64, y_2_loop int64) int64 {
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
					f__467072791_0_0_0:
						for {
							if false {
								continue f__467072791_0_0_0
							}
							x_1 := x_1_loop
							_ = x_1
							y_2 := y_2_loop
							_ = y_2
							var __t2 int64
							{
								if (y_2) <= (int32(0)) {
									__t2 = int64(x_1)
									goto end_branch_2
								}
							}
							{
								x_1_loop = (x_1) + (int32(2))
								y_2_loop = (y_2) - (int32(1))
								continue f__467072791_0_0_0
								__t2 = func() int64 { panic("unreachable") }()
							}
						end_branch_2:
							return __t2
						}
					}()
				}
			f__467072791_0_0_0:
				for {
					if false {
						continue f__467072791_0_0_0
					}
					var x_1 int64 = x_1_loop
					_ = x_1
					var y_2 int64 = y_2_loop
					_ = y_2
					var __t2 int64
					{
						if (y_2) <= (int64(0)) {
							__t2 = x_1
							goto end_branch_2
						}
					}
					{
						x_1_loop = gopurs_runtime.IntAdd(x_1, int64(2))
						y_2_loop = gopurs_runtime.IntSub(y_2, int64(1))
						continue f__467072791_0_0_0
						__t2 = func() int64 { panic("unreachable") }()
					}
				end_branch_2:
					return __t2
				}
			}
			_ = Call_local_Main_f__467072791_0_0_0
			var f__467072791_0_0_0 gopurs_runtime.Value
			_ = f__467072791_0_0_0
			f__467072791_0_0_0 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f__467072791_0_0_0(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f__467072791_0_0_0, gopurs_runtime.Int(int64(0)))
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
			var Call_local_Main_f__467072791_0_0_6 func(int64, int64) int64 = func(x_1_loop int64, y_2_loop int64) int64 {
				if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
					return func() int64 {
						x_1_loop := int32(x_1_loop)
						y_2_loop := int32(y_2_loop)
					f__467072791_0_0_6:
						for {
							if false {
								continue f__467072791_0_0_6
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
								continue f__467072791_0_0_6
								__t4 = func() int64 { panic("unreachable") }()
							}
						end_branch_4:
							return __t4
						}
					}()
				}
			f__467072791_0_0_6:
				for {
					if false {
						continue f__467072791_0_0_6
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
						continue f__467072791_0_0_6
						__t4 = func() int64 { panic("unreachable") }()
					}
				end_branch_4:
					return __t4
				}
			}
			_ = Call_local_Main_f__467072791_0_0_6
			var f__467072791_0_0_6 gopurs_runtime.Value
			_ = f__467072791_0_0_6
			f__467072791_0_0_6 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f__467072791_0_0_6(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f__467072791_0_0_6, gopurs_runtime.Int(int64(0)))
		}()
	})
	return cache_Main_tco2
}

var cache_Main_tco1 gopurs_runtime.Value
var once_Main_tco1 sync.Once

func Get_Main_tco1() gopurs_runtime.Value {
	once_Main_tco1.Do(func() {
		cache_Main_tco1 = func() gopurs_runtime.Value {
			var Call_local_Main_f__467072791_0_0_8 func(int64, int64) int64 = func(x_1_loop int64, y_2_loop int64) int64 {
				if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
					return func() int64 {
						x_1_loop := int32(x_1_loop)
						y_2_loop := int32(y_2_loop)
					f__467072791_0_0_8:
						for {
							if false {
								continue f__467072791_0_0_8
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
								continue f__467072791_0_0_8
								__t4 = func() int64 { panic("unreachable") }()
							}
						end_branch_4:
							return __t4
						}
					}()
				}
			f__467072791_0_0_8:
				for {
					if false {
						continue f__467072791_0_0_8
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
						continue f__467072791_0_0_8
						__t4 = func() int64 { panic("unreachable") }()
					}
				end_branch_4:
					return __t4
				}
			}
			_ = Call_local_Main_f__467072791_0_0_8
			var f__467072791_0_0_8 gopurs_runtime.Value
			_ = f__467072791_0_0_8
			f__467072791_0_0_8 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f__467072791_0_0_8(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f__467072791_0_0_8, gopurs_runtime.Int(int64(0)))
		}()
	})
	return cache_Main_tco1
}

var cache_Main_ntco4 gopurs_runtime.Value
var once_Main_ntco4 sync.Once

func Get_Main_ntco4() gopurs_runtime.Value {
	once_Main_ntco4.Do(func() {
		cache_Main_ntco4 = func() gopurs_runtime.Value {
			var Call_local_Main_f__467072791_0_0_10 func(int64, int64) int64 = func(x_1_loop int64, y_2_loop int64) int64 {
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
					f__467072791_0_0_10:
						for {
							if false {
								continue f__467072791_0_0_10
							}
							x_1 := x_1_loop
							_ = x_1
							y_2 := y_2_loop
							_ = y_2
							var __t2 int64
							{
								if (y_2) <= (int32(0)) {
									__t2 = int64(x_1)
									goto end_branch_2
								}
							}
							{
								x_1_loop = (x_1) + (int32(2))
								y_2_loop = (y_2) - (int32(1))
								continue f__467072791_0_0_10
								__t2 = func() int64 { panic("unreachable") }()
							}
						end_branch_2:
							return __t2
						}
					}()
				}
			f__467072791_0_0_10:
				for {
					if false {
						continue f__467072791_0_0_10
					}
					var x_1 int64 = x_1_loop
					_ = x_1
					var y_2 int64 = y_2_loop
					_ = y_2
					var __t2 int64
					{
						if (y_2) <= (int64(0)) {
							__t2 = x_1
							goto end_branch_2
						}
					}
					{
						x_1_loop = gopurs_runtime.IntAdd(x_1, int64(2))
						y_2_loop = gopurs_runtime.IntSub(y_2, int64(1))
						continue f__467072791_0_0_10
						__t2 = func() int64 { panic("unreachable") }()
					}
				end_branch_2:
					return __t2
				}
			}
			_ = Call_local_Main_f__467072791_0_0_10
			var f__467072791_0_0_10 gopurs_runtime.Value
			_ = f__467072791_0_0_10
			f__467072791_0_0_10 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f__467072791_0_0_10(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f__467072791_0_0_10, gopurs_runtime.Int(int64(0)))
		}()
	})
	return cache_Main_ntco4
}

var cache_Main_ntco3 gopurs_runtime.Value
var once_Main_ntco3 sync.Once

func Get_Main_ntco3() gopurs_runtime.Value {
	once_Main_ntco3.Do(func() {
		cache_Main_ntco3 = func() gopurs_runtime.Value {
			var Call_local_Main_f__467072791_0_0_12 func(int64, int64) int64
			_ = Call_local_Main_f__467072791_0_0_12
			var f__467072791_0_0_12 gopurs_runtime.Value
			_ = f__467072791_0_0_12
			Call_local_Main_f__467072791_0_0_12 = func(x_1 int64, y_2 int64) int64 {
				g__3466805691_3_2 := gopurs_runtime.Apply(f__467072791_0_0_12, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_1, int64(2))))
				_ = g__3466805691_3_2
				var __t3 int64
				{
					if (y_2) <= (int64(0)) {
						__t3 = x_1
						goto end_branch_3
					}
				}
				{
					__t3 = gopurs_runtime.Apply(g__3466805691_3_2, gopurs_runtime.Int(gopurs_runtime.IntSub(y_2, int64(1)))).IntVal
				}
			end_branch_3:
				return __t3
			}
			f__467072791_0_0_12 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f__467072791_0_0_12(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f__467072791_0_0_12, gopurs_runtime.Int(int64(0)))
		}()
	})
	return cache_Main_ntco3
}

var cache_Main_ntco2 gopurs_runtime.Value
var once_Main_ntco2 sync.Once

func Get_Main_ntco2() gopurs_runtime.Value {
	once_Main_ntco2.Do(func() {
		cache_Main_ntco2 = func() gopurs_runtime.Value {
			var Call_local_Main_f__467072791_0_0_14 func(int64, int64) int64 = func(x_1_loop int64, y_2_loop int64) int64 {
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
					f__467072791_0_0_14:
						for {
							if false {
								continue f__467072791_0_0_14
							}
							x_1 := x_1_loop
							_ = x_1
							y_2 := y_2_loop
							_ = y_2
							var __t2 int64
							{
								if (y_2) <= (int32(0)) {
									__t2 = int64(x_1)
									goto end_branch_2
								}
							}
							{
								x_1_loop = (x_1) + (int32(2))
								y_2_loop = (y_2) - (int32(1))
								continue f__467072791_0_0_14
								__t2 = func() int64 { panic("unreachable") }()
							}
						end_branch_2:
							return __t2
						}
					}()
				}
			f__467072791_0_0_14:
				for {
					if false {
						continue f__467072791_0_0_14
					}
					var x_1 int64 = x_1_loop
					_ = x_1
					var y_2 int64 = y_2_loop
					_ = y_2
					var __t2 int64
					{
						if (y_2) <= (int64(0)) {
							__t2 = x_1
							goto end_branch_2
						}
					}
					{
						x_1_loop = gopurs_runtime.IntAdd(x_1, int64(2))
						y_2_loop = gopurs_runtime.IntSub(y_2, int64(1))
						continue f__467072791_0_0_14
						__t2 = func() int64 { panic("unreachable") }()
					}
				end_branch_2:
					return __t2
				}
			}
			_ = Call_local_Main_f__467072791_0_0_14
			var f__467072791_0_0_14 gopurs_runtime.Value
			_ = f__467072791_0_0_14
			f__467072791_0_0_14 = gopurs_runtime.Func2(func(x_1_loop_val gopurs_runtime.Value, y_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_f__467072791_0_0_14(x_1_loop_val.IntVal, y_2_loop_val.IntVal))
			})
			return gopurs_runtime.Apply(f__467072791_0_0_14, gopurs_runtime.Int(int64(0)))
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
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_20(int64(0), int64(100000)), int64(200000)}), gopurs_runtime.Value{})
		_ = __local_var_0_0
		__local_var_1_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_23(int64(0), int64(100000)), int64(200000)}), gopurs_runtime.Value{})
		_ = __local_var_1_6
		__local_var_2_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_tco3(int64(100000)), int64(249997)}), gopurs_runtime.Value{})
		_ = __local_var_2_12
		__local_var_3_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_26(int64(0), int64(100000)), int64(200000)}), gopurs_runtime.Value{})
		_ = __local_var_3_13
		__local_var_4_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(Call_Main___gopurs_localrec_29(int64(0)), gopurs_runtime.Int(int64(100))).IntVal, int64(1009)}), gopurs_runtime.Value{})
		_ = __local_var_4_17
		__local_var_5_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_32(int64(0), int64(100)), int64(200)}), gopurs_runtime.Value{})
		_ = __local_var_5_21
		var Call_local_Main_f__467072791_6_26_33 func(int64, int64) int64
		_ = Call_local_Main_f__467072791_6_26_33
		var f__467072791_6_26_33 gopurs_runtime.Value
		_ = f__467072791_6_26_33
		Call_local_Main_f__467072791_6_26_33 = func(x_7 int64, y_8 int64) int64 {
			g__3466805691_9_28 := gopurs_runtime.Apply(f__467072791_6_26_33, gopurs_runtime.Int(gopurs_runtime.IntAdd(x_7, int64(2))))
			_ = g__3466805691_9_28
			var __t29 int64
			{
				if (y_8) <= (int64(0)) {
					__t29 = x_7
					goto end_branch_29
				}
			}
			{
				__t29 = gopurs_runtime.Apply(g__3466805691_9_28, gopurs_runtime.Int(gopurs_runtime.IntSub(y_8, int64(1)))).IntVal
			}
		end_branch_29:
			return __t29
		}
		f__467072791_6_26_33 = gopurs_runtime.Func2(func(x_7_loop_val gopurs_runtime.Value, y_8_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_local_Main_f__467072791_6_26_33(x_7_loop_val.IntVal, y_8_loop_val.IntVal))
		})
		__local_var_6_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_local_Main_f__467072791_6_26_33(int64(0), int64(100)), int64(200)}), gopurs_runtime.Value{})
		_ = __local_var_6_25
		__local_var_7_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main___gopurs_localrec_37(int64(0), int64(100)), int64(200)}), gopurs_runtime.Value{})
		_ = __local_var_7_30
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_tco3(y0_0 int64) int64 {
	var Call_local_Main_f__467072791_1_0_2 func(int64, int64) int64
	_ = Call_local_Main_f__467072791_1_0_2
	Call_local_Main_f__467072791_1_0_2 = func(x_2 int64, y_3 int64) int64 {
		var Call_local_Main_g__467072791_4_2_4 func(int64, int64) int64 = func(x_prime__5_loop int64, y_prime__6_loop int64) int64 {
		g__467072791_4_2_4:
			for {
				if false {
					continue g__467072791_4_2_4
				}
				var x_prime__5 int64 = x_prime__5_loop
				_ = x_prime__5
				var y_prime__6 int64 = y_prime__6_loop
				_ = y_prime__6
				var __t5 int64
				{
					if (y_prime__6) <= (int64(0)) {
						__t5 = x_prime__5
						goto end_branch_5
					}
				}
				{
					var __t4 int64
					{
						if (y_prime__6) > ((y0_0) >> (1)) {
							x_prime__5_loop = gopurs_runtime.IntAdd(x_prime__5, int64(3))
							y_prime__6_loop = gopurs_runtime.IntSub(y_prime__6, int64(1))
							continue g__467072791_4_2_4
							__t4 = func() int64 { panic("unreachable") }()
							goto end_branch_4
						}
					}
					{
						__t4 = Call_local_Main_f__467072791_1_0_2(gopurs_runtime.IntAdd(x_prime__5, int64(2)), y_prime__6)
					}
				end_branch_4:
					__t5 = __t4
				}
			end_branch_5:
				return __t5
			}
		}
		_ = Call_local_Main_g__467072791_4_2_4
		return Call_local_Main_g__467072791_4_2_4(x_2, gopurs_runtime.IntSub(y_3, int64(1)))
	}
	return Call_local_Main_f__467072791_1_0_2(int64(0), y0_0)
}

func Call_Main_ntco1(y0_0 int64) int64 {
	var Call_local_Main_f__467072791_1_0_16 func(int64) gopurs_runtime.Value
	_ = Call_local_Main_f__467072791_1_0_16
	Call_local_Main_f__467072791_1_0_16 = func(x_2 int64) gopurs_runtime.Value {
		var __t2 gopurs_runtime.Value
		{
			if (x_2) > (func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(int64(10), y0_0)) {
				__t2 = gopurs_runtime.IntAddFunc(x_2)
				goto end_branch_2
			}
		}
		{
			__t2 = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(y_prime__3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(Call_local_Main_f__467072791_1_0_16(gopurs_runtime.IntAdd(x_2, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__3.IntVal, int64(1))))
			}), func(y_prime__3 int64) int64 {
				return gopurs_runtime.Apply(Call_local_Main_f__467072791_1_0_16(gopurs_runtime.IntAdd(x_2, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__3, int64(1)))).IntVal
			})
		}
	end_branch_2:
		return __t2
	}
	return gopurs_runtime.Apply(Call_local_Main_f__467072791_1_0_16(int64(0)), gopurs_runtime.Int(y0_0)).IntVal
}

func Call_Main___gopurs_localrec_20(x_1_loop int64, y_2_loop int64) int64 {
	if ((x_1_loop) == (int64(int32(x_1_loop)))) && ((y_2_loop) == (int64(int32(y_2_loop)))) {
		return func() int64 {
			x_1_loop := int32(x_1_loop)
			y_2_loop := int32(y_2_loop)
		f__467072791_0_1_18:
			for {
				if false {
					continue f__467072791_0_1_18
				}
				x_1 := x_1_loop
				y_2 := y_2_loop
				__local_var_3_3 := int64((x_1) + (int32(2)))
				_ = __local_var_3_3
				__local_var_4_4 := int64((y_2) - (int32(1)))
				_ = __local_var_4_4
				var __t5 int64
				{
					if (int32(__local_var_4_4)) <= (int32(0)) {
						__t5 = __local_var_3_3
						goto end_branch_5
					}
				}
				{
					x_1_loop = int32(__local_var_3_3)
					y_2_loop = int32(__local_var_4_4)
					continue f__467072791_0_1_18
					__t5 = func() int64 { panic("unreachable") }()
				}
			end_branch_5:
				return __t5
			}
		}()
	}
f__467072791_0_1_18:
	for {
		if false {
			continue f__467072791_0_1_18
		}
		var x_1 int64 = x_1_loop
		_ = x_1
		var y_2 int64 = y_2_loop
		_ = y_2
		__local_var_3_3 := gopurs_runtime.IntAdd(x_1, int64(2))
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.IntSub(y_2, int64(1))
		_ = __local_var_4_4
		var __t5 int64
		{
			if (__local_var_4_4) <= (int64(0)) {
				__t5 = __local_var_3_3
				goto end_branch_5
			}
		}
		{
			x_1_loop = __local_var_3_3
			y_2_loop = __local_var_4_4
			continue f__467072791_0_1_18
			__t5 = func() int64 { panic("unreachable") }()
		}
	end_branch_5:
		return __t5
	}
}

func Call_Main___gopurs_localrec_23(x_2_loop int64, y_3_loop int64) int64 {
	if ((x_2_loop) == (int64(int32(x_2_loop)))) && ((y_3_loop) == (int64(int32(y_3_loop)))) {
		return func() int64 {
			x_2_loop := int32(x_2_loop)
			y_3_loop := int32(y_3_loop)
		f__467072791_1_7_21:
			for {
				if false {
					continue f__467072791_1_7_21
				}
				x_2 := x_2_loop
				y_3 := y_3_loop
				__local_var_4_9 := int64((x_2) + (int32(2)))
				_ = __local_var_4_9
				__local_var_5_10 := int64((y_3) - (int32(1)))
				_ = __local_var_5_10
				var __t11 int64
				{
					if (int32(__local_var_5_10)) <= (int32(0)) {
						__t11 = __local_var_4_9
						goto end_branch_11
					}
				}
				{
					x_2_loop = int32(__local_var_4_9)
					y_3_loop = int32(__local_var_5_10)
					continue f__467072791_1_7_21
					__t11 = func() int64 { panic("unreachable") }()
				}
			end_branch_11:
				return __t11
			}
		}()
	}
f__467072791_1_7_21:
	for {
		if false {
			continue f__467072791_1_7_21
		}
		var x_2 int64 = x_2_loop
		_ = x_2
		var y_3 int64 = y_3_loop
		_ = y_3
		__local_var_4_9 := gopurs_runtime.IntAdd(x_2, int64(2))
		_ = __local_var_4_9
		__local_var_5_10 := gopurs_runtime.IntSub(y_3, int64(1))
		_ = __local_var_5_10
		var __t11 int64
		{
			if (__local_var_5_10) <= (int64(0)) {
				__t11 = __local_var_4_9
				goto end_branch_11
			}
		}
		{
			x_2_loop = __local_var_4_9
			y_3_loop = __local_var_5_10
			continue f__467072791_1_7_21
			__t11 = func() int64 { panic("unreachable") }()
		}
	end_branch_11:
		return __t11
	}
}

func Call_Main___gopurs_localrec_26(x_4_loop int64, y_5_loop int64) int64 {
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
		f__467072791_3_14_24:
			for {
				if false {
					continue f__467072791_3_14_24
				}
				x_4 := x_4_loop
				_ = x_4
				y_5 := y_5_loop
				_ = y_5
				var __t16 int64
				{
					if (y_5) <= (int32(0)) {
						__t16 = int64(x_4)
						goto end_branch_16
					}
				}
				{
					x_4_loop = (x_4) + (int32(2))
					y_5_loop = (y_5) - (int32(1))
					continue f__467072791_3_14_24
					__t16 = func() int64 { panic("unreachable") }()
				}
			end_branch_16:
				return __t16
			}
		}()
	}
f__467072791_3_14_24:
	for {
		if false {
			continue f__467072791_3_14_24
		}
		var x_4 int64 = x_4_loop
		_ = x_4
		var y_5 int64 = y_5_loop
		_ = y_5
		var __t16 int64
		{
			if (y_5) <= (int64(0)) {
				__t16 = x_4
				goto end_branch_16
			}
		}
		{
			x_4_loop = gopurs_runtime.IntAdd(x_4, int64(2))
			y_5_loop = gopurs_runtime.IntSub(y_5, int64(1))
			continue f__467072791_3_14_24
			__t16 = func() int64 { panic("unreachable") }()
		}
	end_branch_16:
		return __t16
	}
}

func Call_Main___gopurs_localrec_29(x_5 int64) gopurs_runtime.Value {
	var __t20 gopurs_runtime.Value
	{
		if (x_5) > (int64(1000)) {
			__t20 = gopurs_runtime.IntAddFunc(x_5)
			goto end_branch_20
		}
	}
	{
		__t20 = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(y_prime__6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Call_Main___gopurs_localrec_29(gopurs_runtime.IntAdd(x_5, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__6.IntVal, int64(1))))
		}), func(y_prime__6 int64) int64 {
			return gopurs_runtime.Apply(Call_Main___gopurs_localrec_29(gopurs_runtime.IntAdd(x_5, int64(10))), gopurs_runtime.Int(gopurs_runtime.IntSub(y_prime__6, int64(1)))).IntVal
		})
	}
end_branch_20:
	return __t20
}

func Call_Main___gopurs_localrec_32(x_6_loop int64, y_7_loop int64) int64 {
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
		f__467072791_5_22_30:
			for {
				if false {
					continue f__467072791_5_22_30
				}
				x_6 := x_6_loop
				_ = x_6
				y_7 := y_7_loop
				_ = y_7
				var __t24 int64
				{
					if (y_7) <= (int32(0)) {
						__t24 = int64(x_6)
						goto end_branch_24
					}
				}
				{
					x_6_loop = (x_6) + (int32(2))
					y_7_loop = (y_7) - (int32(1))
					continue f__467072791_5_22_30
					__t24 = func() int64 { panic("unreachable") }()
				}
			end_branch_24:
				return __t24
			}
		}()
	}
f__467072791_5_22_30:
	for {
		if false {
			continue f__467072791_5_22_30
		}
		var x_6 int64 = x_6_loop
		_ = x_6
		var y_7 int64 = y_7_loop
		_ = y_7
		var __t24 int64
		{
			if (y_7) <= (int64(0)) {
				__t24 = x_6
				goto end_branch_24
			}
		}
		{
			x_6_loop = gopurs_runtime.IntAdd(x_6, int64(2))
			y_7_loop = gopurs_runtime.IntSub(y_7, int64(1))
			continue f__467072791_5_22_30
			__t24 = func() int64 { panic("unreachable") }()
		}
	end_branch_24:
		return __t24
	}
}

func Call_Main___gopurs_localrec_37(x_8_loop int64, y_9_loop int64) int64 {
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
		f__467072791_7_31_35:
			for {
				if false {
					continue f__467072791_7_31_35
				}
				x_8 := x_8_loop
				_ = x_8
				y_9 := y_9_loop
				_ = y_9
				var __t33 int64
				{
					if (y_9) <= (int32(0)) {
						__t33 = int64(x_8)
						goto end_branch_33
					}
				}
				{
					x_8_loop = (x_8) + (int32(2))
					y_9_loop = (y_9) - (int32(1))
					continue f__467072791_7_31_35
					__t33 = func() int64 { panic("unreachable") }()
				}
			end_branch_33:
				return __t33
			}
		}()
	}
f__467072791_7_31_35:
	for {
		if false {
			continue f__467072791_7_31_35
		}
		var x_8 int64 = x_8_loop
		_ = x_8
		var y_9 int64 = y_9_loop
		_ = y_9
		var __t33 int64
		{
			if (y_9) <= (int64(0)) {
				__t33 = x_8
				goto end_branch_33
			}
		}
		{
			x_8_loop = gopurs_runtime.IntAdd(x_8, int64(2))
			y_9_loop = gopurs_runtime.IntSub(y_9, int64(1))
			continue f__467072791_7_31_35
			__t33 = func() int64 { panic("unreachable") }()
		}
	end_branch_33:
		return __t33
	}
}
