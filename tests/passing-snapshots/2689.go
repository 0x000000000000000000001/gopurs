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
			var Call_local_Main_go__go_0_0_0 func(gopurs_runtime.Value, int64) gopurs_runtime.Value = func(v_1_loop gopurs_runtime.Value, v1_2_loop int64) gopurs_runtime.Value {
			go__go_0_0_0:
				for {
					if false {
						continue go__go_0_0_0
					}
					var v_1 gopurs_runtime.Value = v_1_loop
					_ = v_1
					var v1_2 int64 = v1_2_loop
					_ = v1_2
					var __t1 gopurs_runtime.Value
					{
						if (v1_2) == (int64(0)) {
							__t1 = v_1
							goto end_branch_1
						}
					}
					{
						v_1_loop = gopurs_runtime.IntAddFunc(v1_2)
						v1_2_loop = int64(0)
						continue go__go_0_0_0
					}
				end_branch_1:
					return __t1
				}
			}
			_ = Call_local_Main_go__go_0_0_0
			var go__go_0_0_0 gopurs_runtime.Value
			_ = go__go_0_0_0
			go__go_0_0_0 = gopurs_runtime.Func2(func(v_1_loop_val gopurs_runtime.Value, v1_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Main_go__go_0_0_0(v_1_loop_val, v1_2_loop_val.IntVal)
			})
			__native_fn_2 := func(x_1 int64) int64 {
				return x_1
			}
			return gopurs_runtime.Apply(go__go_0_0_0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_2(x_1.IntVal))
			}), __native_fn_2))
		}()
	})
	return cache_Main_sumTCObug_prime_
}

var cache_Main_sumTCObug gopurs_runtime.Value
var once_Main_sumTCObug sync.Once

func Get_Main_sumTCObug() gopurs_runtime.Value {
	once_Main_sumTCObug.Do(func() {
		cache_Main_sumTCObug = func() gopurs_runtime.Value {
			var Call_local_Main_go__go_0_0_1 func(gopurs_runtime.Value, int64) gopurs_runtime.Value = func(v_1_loop gopurs_runtime.Value, v1_2_loop int64) gopurs_runtime.Value {
			go__go_0_0_1:
				for {
					if false {
						continue go__go_0_0_1
					}
					var v_1 gopurs_runtime.Value = v_1_loop
					_ = v_1
					var v1_2 int64 = v1_2_loop
					_ = v1_2
					var __t1 gopurs_runtime.Value
					{
						if (v1_2) == (int64(0)) {
							__t1 = v_1
							goto end_branch_1
						}
					}
					{
						v_1_loop = gopurs_runtime.IntAddFunc(v1_2)
						v1_2_loop = int64(0)
						continue go__go_0_0_1
					}
				end_branch_1:
					return __t1
				}
			}
			_ = Call_local_Main_go__go_0_0_1
			var go__go_0_0_1 gopurs_runtime.Value
			_ = go__go_0_0_1
			go__go_0_0_1 = gopurs_runtime.Func2(func(v_1_loop_val gopurs_runtime.Value, v1_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Main_go__go_0_0_1(v_1_loop_val, v1_2_loop_val.IntVal)
			})
			__native_fn_2 := func(x_1 int64) int64 {
				return x_1
			}
			return gopurs_runtime.Apply(go__go_0_0_1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_2(x_1.IntVal))
			}), __native_fn_2))
		}()
	})
	return cache_Main_sumTCObug
}

func Get_Main_count() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_count)
}

//go:noinline
func Get_Main_count__3963975448() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_count__3963975448(func(boxedFn gopurs_runtime.Value) func(int64) bool {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) bool](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) bool {
				return (gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal) != (0)
			}
		}(p_0_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		nativePredicate_arg_1 := func(v_0 int64) bool {
			return (v_0) > (int64(0))
		}
		nativePredicate_arg_2 := []int64{int64(-1), int64(0), int64(1)}
		z_0_0 := gopurs_runtime.Apply(Call_Main_count__3963975448(nativePredicate_arg_1), gopurs_runtime.IntArray(nativePredicate_arg_2)).IntVal
		__native_fn_6 := func(x_2 int64) int64 {
			return x_2
		}
		y_2_5 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_6(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_6(x_2.IntVal))
		}), __native_fn_6), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		__native_fn_10 := func(x_4 int64) int64 {
			return x_4
		}
		x_4_9 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_8(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_10(x_4.IntVal))
		}), __native_fn_10), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		__ffi_effect_arg_12 := Data_Show_ShowIntImpl(x_4_9)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_12)
		__ffi_effect_arg_14 := Data_Show_ShowIntImpl(y_2_5)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
		__ffi_effect_arg_16 := Data_Show_ShowIntImpl(z_0_0)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_16)
		var __t21 gopurs_runtime.Value
		{
			if ((x_4_9) == (int64(10))) && (((y_2_5) == (int64(10))) && ((z_0_0) == (int64(1)))) {
				__ffi_effect_arg_18 := "Done"
				__t21 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
				goto end_branch_21
			}
		}
		{
			__ffi_effect_arg_20 := "Fail"
			__t21 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_20)
		}
	end_branch_21:
		return __t21
	})
}

func Call_Main_identity(x_0 int64) int64 {
	return x_0
}

func Call_Main_count(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var Call_local_Main_count_prime___1086705844_1_0_2 func(int64, []gopurs_runtime.Value) int64 = func(v_2_loop int64, v1_3_loop []gopurs_runtime.Value) int64 {
	count_prime___1086705844_1_0_2:
		for {
			if false {
				continue count_prime___1086705844_1_0_2
			}
			var v_2 int64 = v_2_loop
			_ = v_2
			var v1_3 []gopurs_runtime.Value = v1_3_loop
			_ = v1_3
			{
				if (int64(len(v1_3))) == (int64(0)) {
					return v_2
				}
			}
			{
				var __t3 int64
				{
					arrayUnsafe_value_1 := v1_3
					arrayUnsafe_source_1 := arrayUnsafe_value_1
					_ = arrayUnsafe_source_1
					arrayUnsafe_index_2 := int64(0)
					if (gopurs_runtime.Apply(p_0, (arrayUnsafe_source_1)[arrayUnsafe_index_2]).IntVal) != (0) {
						__t3 = gopurs_runtime.IntAdd(v_2, int64(1))
						goto end_branch_3
					}
				}
				{
					__t3 = gopurs_runtime.IntAdd(v_2, int64(0))
				}
			end_branch_3:
				v_2_loop = __t3
				v1_3_loop = gopurs_runtime.ArrayValues(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(len(v1_3))), gopurs_runtime.Array(v1_3)))
				continue count_prime___1086705844_1_0_2
			}
		}
	}
	_ = Call_local_Main_count_prime___1086705844_1_0_2
	var count_prime___1086705844_1_0_2 gopurs_runtime.Value
	_ = count_prime___1086705844_1_0_2
	count_prime___1086705844_1_0_2 = gopurs_runtime.Func2(func(v_2_loop_val gopurs_runtime.Value, v1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_local_Main_count_prime___1086705844_1_0_2(v_2_loop_val.IntVal, gopurs_runtime.ArrayValues(v1_3_loop_val)))
	})
	return gopurs_runtime.Apply(count_prime___1086705844_1_0_2, gopurs_runtime.Int(int64(0)))
}

func Call_Main___gopurs_localrec_4(__cap_0 func(int64) bool, v_2_loop int64, v1_3_loop []int64) int64 {
count_prime__1_0_3:
	for {
		if false {
			continue count_prime__1_0_3
		}
		var v_2 int64 = v_2_loop
		_ = v_2
		var v1_3 []int64 = v1_3_loop
		_ = v1_3
		{
			if (int64(len(v1_3))) == (int64(0)) {
				return v_2
			}
		}
		{
			var __t3 int64
			{
				arrayUnsafe_value_1 := v1_3
				arrayUnsafe_source_1 := arrayUnsafe_value_1
				_ = arrayUnsafe_source_1
				arrayUnsafe_index_2 := int64(0)
				if __cap_0((arrayUnsafe_source_1)[arrayUnsafe_index_2]) {
					__t3 = gopurs_runtime.IntAdd(v_2, int64(1))
					goto end_branch_3
				}
			}
			{
				__t3 = gopurs_runtime.IntAdd(v_2, int64(0))
			}
		end_branch_3:
			v_2_loop = __t3
			v1_3_loop = gopurs_runtime.UnboxIntArray(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(len(v1_3))), gopurs_runtime.IntArray(v1_3)))
			continue count_prime__1_0_3
		}
	}
}

func Call_Main_count__3963975448(p_0 func(int64) bool) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main___gopurs_localrec_4(p_0, int64(0), gopurs_runtime.BorrowIntArray(__eta_norm_0_2)))
	})
}

func Call_Main___gopurs_localrec_6(v_2_loop gopurs_runtime.Value, v1_3_loop int64) gopurs_runtime.Value {
go__go_1_3_5:
	for {
		if false {
			continue go__go_1_3_5
		}
		var v_2 gopurs_runtime.Value = v_2_loop
		_ = v_2
		var v1_3 int64 = v1_3_loop
		_ = v1_3
		{
			if (v1_3) == (int64(0)) {
				return v_2
			}
		}
		{
			v_2_loop = gopurs_runtime.IntAddFunc(v1_3)
			v1_3_loop = int64(0)
			continue go__go_1_3_5
		}
	}
}

func Call_Main___gopurs_localrec_8(v_4_loop gopurs_runtime.Value, v1_5_loop int64) gopurs_runtime.Value {
go__go_3_7_7:
	for {
		if false {
			continue go__go_3_7_7
		}
		var v_4 gopurs_runtime.Value = v_4_loop
		_ = v_4
		var v1_5 int64 = v1_5_loop
		_ = v1_5
		{
			if (v1_5) == (int64(0)) {
				return v_4
			}
		}
		{
			v_4_loop = gopurs_runtime.IntAddFunc(v1_5)
			v1_5_loop = int64(0)
			continue go__go_3_7_7
		}
	}
}
