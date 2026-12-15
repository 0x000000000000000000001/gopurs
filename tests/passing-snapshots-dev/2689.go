package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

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
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		z_0_0 := gopurs_runtime.Apply(Call_Main_count(gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v_0.IntVal) > (int64(0)))
		})), gopurs_runtime.IntArray([]int64{int64(-1), int64(0), int64(1)})).IntVal
		__native_fn_4 := func(x_2 int64) int64 {
			return x_2
		}
		y_2_3 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_4(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_4(x_2.IntVal))
		}), __native_fn_4), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		__native_fn_8 := func(x_4 int64) int64 {
			return x_4
		}
		x_4_7 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_6(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_8(x_4.IntVal))
		}), __native_fn_8), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		__local_var_5_9 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(x_4_7))
		_dollar___unused_6_10 := gopurs_runtime.Apply(__local_var_5_9, gopurs_runtime.Value{})
		_ = _dollar___unused_6_10
		_dollar___unused_7_11 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(y_2_3)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_11
		_dollar___unused_8_12 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(z_0_0)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_12
		var __t17 gopurs_runtime.Value
		{
			if ((x_4_7) == (int64(10))) && (((y_2_3) == (int64(10))) && ((z_0_0) == (int64(1)))) {
				__ffi_effect_arg_14 := "Done"
				__t17 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
				goto end_branch_17
			}
		}
		{
			__ffi_effect_arg_16 := "Fail"
			__t17 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_16)
		}
	end_branch_17:
		return __t17
	})
}

func Call_Main_count(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var Call_local_Main_count_prime__1_0_2 func(int64, []gopurs_runtime.Value) int64 = func(v_2_loop int64, v1_3_loop []gopurs_runtime.Value) int64 {
	count_prime__1_0_2:
		for {
			if false {
				continue count_prime__1_0_2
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
				var __t1 int64
				{
					if (gopurs_runtime.Apply(p_0, gopurs_runtime.Apply2(Get_Partial_Unsafe_unsafePartial(), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(Get_Data_Array_Partial_head(), gopurs_runtime.Value{})
					}), gopurs_runtime.Array(v1_3))).IntVal) != (0) {
						__t1 = gopurs_runtime.IntAdd(v_2, int64(1))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.IntAdd(v_2, int64(0))
				}
			end_branch_1:
				v_2_loop = __t1
				v1_3_loop = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Partial_Unsafe_unsafePartial(), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(Get_Data_Array_Partial_tail(), gopurs_runtime.Value{})
				}), gopurs_runtime.Array(v1_3)))
				continue count_prime__1_0_2
			}
		}
	}
	_ = Call_local_Main_count_prime__1_0_2
	var count_prime__1_0_2 gopurs_runtime.Value
	_ = count_prime__1_0_2
	count_prime__1_0_2 = gopurs_runtime.Func2(func(v_2_loop_val gopurs_runtime.Value, v1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_local_Main_count_prime__1_0_2(v_2_loop_val.IntVal, gopurs_runtime.ArrayValues(v1_3_loop_val)))
	})
	return gopurs_runtime.Apply(count_prime__1_0_2, gopurs_runtime.Int(int64(0)))
}

func Call_Main___gopurs_localrec_4(v_2_loop gopurs_runtime.Value, v1_3_loop int64) gopurs_runtime.Value {
go__go_1_1_3:
	for {
		if false {
			continue go__go_1_1_3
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
			continue go__go_1_1_3
		}
	}
}

func Call_Main___gopurs_localrec_6(v_4_loop gopurs_runtime.Value, v1_5_loop int64) gopurs_runtime.Value {
go__go_3_5_5:
	for {
		if false {
			continue go__go_3_5_5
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
			continue go__go_3_5_5
		}
	}
}
