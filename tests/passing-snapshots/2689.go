package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_identity(x_0_box.IntVal))
	})
}

var cache_Main_sumTCObug_prime_ gopurs_runtime.Value
var once_Main_sumTCObug_prime_ sync.Once

func Get_Main_sumTCObug_prime_() gopurs_runtime.Value {
	once_Main_sumTCObug_prime_.Do(func() {
		cache_Main_sumTCObug_prime_ = func() gopurs_runtime.Value {
			var Call_local_Main_go__2680466838_0_0_0 func(gopurs_runtime.Value, int64) gopurs_runtime.Value = func(v_1_loop gopurs_runtime.Value, v1_2_loop int64) gopurs_runtime.Value {
			go__2680466838_0_0_0:
				for {
					if false {
						continue go__2680466838_0_0_0
					}
					var v_1 gopurs_runtime.Value = v_1_loop
					_ = v_1
					var v1_2 int64 = v1_2_loop
					_ = v1_2
					var __t2 gopurs_runtime.Value
					{
						if (v1_2) == (int64(0)) {
							__t2 = v_1
							goto end_branch_2
						}
					}
					{
						v_1_loop = gopurs_runtime.IntAddFunc(v1_2)
						v1_2_loop = int64(0)
						continue go__2680466838_0_0_0
						__t2 = func() gopurs_runtime.Value { panic("unreachable") }()
					}
				end_branch_2:
					return __t2
				}
			}
			_ = Call_local_Main_go__2680466838_0_0_0
			var go__2680466838_0_0_0 gopurs_runtime.Value
			_ = go__2680466838_0_0_0
			go__2680466838_0_0_0 = gopurs_runtime.Func2(func(v_1_loop_val gopurs_runtime.Value, v1_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Main_go__2680466838_0_0_0(v_1_loop_val, v1_2_loop_val.IntVal)
			})
			return gopurs_runtime.Apply(go__2680466838_0_0_0, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}))
		}()
	})
	return cache_Main_sumTCObug_prime_
}

var cache_Main_sumTCObug gopurs_runtime.Value
var once_Main_sumTCObug sync.Once

func Get_Main_sumTCObug() gopurs_runtime.Value {
	once_Main_sumTCObug.Do(func() {
		cache_Main_sumTCObug = func() gopurs_runtime.Value {
			var Call_local_Main_go__2680466838_0_0_2 func(gopurs_runtime.Value, int64) gopurs_runtime.Value = func(v_1_loop gopurs_runtime.Value, v1_2_loop int64) gopurs_runtime.Value {
			go__2680466838_0_0_2:
				for {
					if false {
						continue go__2680466838_0_0_2
					}
					var v_1 gopurs_runtime.Value = v_1_loop
					_ = v_1
					var v1_2 int64 = v1_2_loop
					_ = v1_2
					var __t2 gopurs_runtime.Value
					{
						if (v1_2) == (int64(0)) {
							__t2 = v_1
							goto end_branch_2
						}
					}
					{
						v_1_loop = gopurs_runtime.IntAddFunc(v1_2)
						v1_2_loop = int64(0)
						continue go__2680466838_0_0_2
						__t2 = func() gopurs_runtime.Value { panic("unreachable") }()
					}
				end_branch_2:
					return __t2
				}
			}
			_ = Call_local_Main_go__2680466838_0_0_2
			var go__2680466838_0_0_2 gopurs_runtime.Value
			_ = go__2680466838_0_0_2
			go__2680466838_0_0_2 = gopurs_runtime.Func2(func(v_1_loop_val gopurs_runtime.Value, v1_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Main_go__2680466838_0_0_2(v_1_loop_val, v1_2_loop_val.IntVal)
			})
			return gopurs_runtime.Apply(go__2680466838_0_0_2, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}))
		}()
	})
	return cache_Main_sumTCObug
}

func Get_Main_count() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_count)
}

//go:noinline
func Get_Main_count__3963975448() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(p_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_count__3963975448(func(boxedFn gopurs_runtime.Value) func(int64) bool {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) bool](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) bool {
				return (gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal) != (0)
			}
		}(p_0_box), gopurs_runtime.UnboxIntArray(__eta_norm_0_1_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		nativePredicate_arg_1 := func(v_0 int64) bool {
			return (v_0) > (int64(0))
		}
		nativePredicate_arg_2 := []int64{int64(-1), int64(0), int64(1)}
		z_0_0 := Call_Main_count__3963975448(nativePredicate_arg_1, nativePredicate_arg_2)
		y_2_6 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_10(gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_2
		}), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		x_4_10 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_13(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_4
		}), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		__local_var_5_11 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(x_4_10)))
		__local_var_6_12 := gopurs_runtime.Apply(__local_var_5_11, gopurs_runtime.Value{})
		_ = __local_var_6_12
		__local_var_7_13 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(y_2_6)), gopurs_runtime.Value{})
		_ = __local_var_7_13
		__local_var_8_14 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(z_0_0)), gopurs_runtime.Value{})
		_ = __local_var_8_14
		var __t15 gopurs_runtime.Value
		{
			if ((x_4_10) == (int64(10))) && (((y_2_6) == (int64(10))) && ((z_0_0) == (int64(1)))) {
				__t15 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
				goto end_branch_15
			}
		}
		{
			__t15 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Fail", 4))
		}
	end_branch_15:
		return gopurs_runtime.Apply(__t15, gopurs_runtime.Value{})
	})
}

func Call_Main_identity(x_0 int64) int64 {
	return x_0
}

func Call_Main_count(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var Call_local_Main_count_prime___1086705844_1_0_4 func(int64, []gopurs_runtime.Value) int64 = func(v_2_loop int64, v1_3_loop []gopurs_runtime.Value) int64 {
	count_prime___1086705844_1_0_4:
		for {
			if false {
				continue count_prime___1086705844_1_0_4
			}
			var v_2 int64 = v_2_loop
			_ = v_2
			var v1_3 []gopurs_runtime.Value = v1_3_loop
			_ = v1_3
			var __t5 int64
			{
				if (int64(len(v1_3))) == (int64(0)) {
					__t5 = v_2
					goto end_branch_5
				}
			}
			{
				var __t4 int64
				{
					arrayUnsafe_value_2 := v1_3
					arrayUnsafe_source_2 := arrayUnsafe_value_2
					_ = arrayUnsafe_source_2
					arrayUnsafe_index_3 := int64(0)
					if (gopurs_runtime.Apply(p_0, (arrayUnsafe_source_2)[arrayUnsafe_index_3]).IntVal) != (0) {
						__t4 = gopurs_runtime.IntAdd(v_2, int64(1))
						goto end_branch_4
					}
				}
				{
					__t4 = gopurs_runtime.IntAdd(v_2, int64(0))
				}
			end_branch_4:
				v_2_loop = __t4
				v1_3_loop = gopurs_runtime.ArrayValues(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(len(v1_3))), gopurs_runtime.Array(v1_3)))
				continue count_prime___1086705844_1_0_4
				__t5 = func() int64 { panic("unreachable") }()
			}
		end_branch_5:
			return __t5
		}
	}
	_ = Call_local_Main_count_prime___1086705844_1_0_4
	var count_prime___1086705844_1_0_4 gopurs_runtime.Value
	_ = count_prime___1086705844_1_0_4
	count_prime___1086705844_1_0_4 = gopurs_runtime.Func2(func(v_2_loop_val gopurs_runtime.Value, v1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_local_Main_count_prime___1086705844_1_0_4(v_2_loop_val.IntVal, gopurs_runtime.ArrayValues(v1_3_loop_val)))
	})
	return gopurs_runtime.Apply(count_prime___1086705844_1_0_4, gopurs_runtime.Int(int64(0)))
}

func Call_Main_count__3963975448(p_0 func(int64) bool, __eta_norm_0_1 []int64) int64 {
	var Call_local_Main_count_prime___4172905617_2_0_6 func(int64, []int64) int64 = func(v_3_loop int64, v1_4_loop []int64) int64 {
	count_prime___4172905617_2_0_6:
		for {
			if false {
				continue count_prime___4172905617_2_0_6
			}
			var v_3 int64 = v_3_loop
			_ = v_3
			var v1_4 []int64 = v1_4_loop
			_ = v1_4
			var __t5 int64
			{
				if (int64(len(v1_4))) == (int64(0)) {
					__t5 = v_3
					goto end_branch_5
				}
			}
			{
				var __t4 int64
				{
					arrayUnsafe_value_2 := v1_4
					arrayUnsafe_source_2 := arrayUnsafe_value_2
					_ = arrayUnsafe_source_2
					arrayUnsafe_index_3 := int64(0)
					if p_0((arrayUnsafe_source_2)[arrayUnsafe_index_3]) {
						__t4 = gopurs_runtime.IntAdd(v_3, int64(1))
						goto end_branch_4
					}
				}
				{
					__t4 = gopurs_runtime.IntAdd(v_3, int64(0))
				}
			end_branch_4:
				v_3_loop = __t4
				v1_4_loop = gopurs_runtime.UnboxIntArray(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(len(v1_4))), gopurs_runtime.IntArray(v1_4)))
				continue count_prime___4172905617_2_0_6
				__t5 = func() int64 { panic("unreachable") }()
			}
		end_branch_5:
			return __t5
		}
	}
	_ = Call_local_Main_count_prime___4172905617_2_0_6
	return Call_local_Main_count_prime___4172905617_2_0_6(int64(0), __eta_norm_0_1)
}

func Call_Main___gopurs_localrec_10(v_2_loop gopurs_runtime.Value, v1_3_loop int64) gopurs_runtime.Value {
go__2680466838_1_3_8:
	for {
		if false {
			continue go__2680466838_1_3_8
		}
		var v_2 gopurs_runtime.Value = v_2_loop
		_ = v_2
		var v1_3 int64 = v1_3_loop
		_ = v1_3
		var __t5 gopurs_runtime.Value
		{
			if (v1_3) == (int64(0)) {
				__t5 = v_2
				goto end_branch_5
			}
		}
		{
			v_2_loop = gopurs_runtime.IntAddFunc(v1_3)
			v1_3_loop = int64(0)
			continue go__2680466838_1_3_8
			__t5 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_5:
		return __t5
	}
}

func Call_Main___gopurs_localrec_13(v_4_loop gopurs_runtime.Value, v1_5_loop int64) gopurs_runtime.Value {
go__2680466838_3_7_11:
	for {
		if false {
			continue go__2680466838_3_7_11
		}
		var v_4 gopurs_runtime.Value = v_4_loop
		_ = v_4
		var v1_5 int64 = v1_5_loop
		_ = v1_5
		var __t9 gopurs_runtime.Value
		{
			if (v1_5) == (int64(0)) {
				__t9 = v_4
				goto end_branch_9
			}
		}
		{
			v_4_loop = gopurs_runtime.IntAddFunc(v1_5)
			v1_5_loop = int64(0)
			continue go__2680466838_3_7_11
			__t9 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_9:
		return __t9
	}
}
