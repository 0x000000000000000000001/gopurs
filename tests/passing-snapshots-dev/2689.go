package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_sumTCObug gopurs_runtime.Value
var once_Main_sumTCObug sync.Once

func Get_Main_sumTCObug() gopurs_runtime.Value {
	once_Main_sumTCObug.Do(func() {
		cache_Main_sumTCObug = func() gopurs_runtime.Value {
			var Call_local_Main_go__go_0_0_0 func(gopurs_runtime.Value, int64) gopurs_runtime.Value = func(_dollar_clause0_1_loop gopurs_runtime.Value, _dollar_clause1_2_loop int64) gopurs_runtime.Value {
			go__go_0_0_0:
				for {
					if false {
						continue go__go_0_0_0
					}
					var _dollar_clause0_1 gopurs_runtime.Value = _dollar_clause0_1_loop
					_ = _dollar_clause0_1
					var _dollar_clause1_2 int64 = _dollar_clause1_2_loop
					_ = _dollar_clause1_2
					var __t1 gopurs_runtime.Value
					{
						if (_dollar_clause1_2) == (int64(0)) {
							__t1 = _dollar_clause0_1
							goto end_branch_1
						}
					}
					{
						_dollar_clause0_1_loop = gopurs_runtime.IntAddFunc(_dollar_clause1_2)
						_dollar_clause1_2_loop = int64(0)
						continue go__go_0_0_0
					}
				end_branch_1:
					return __t1
				}
			}
			_ = Call_local_Main_go__go_0_0_0
			var go__go_0_0_0 gopurs_runtime.Value
			_ = go__go_0_0_0
			go__go_0_0_0 = gopurs_runtime.Func2(func(_dollar_clause0_1_loop_val gopurs_runtime.Value, _dollar_clause1_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Main_go__go_0_0_0(_dollar_clause0_1_loop_val, _dollar_clause1_2_loop_val.IntVal)
			})
			__native_fn_2 := func(x_1 int64) int64 {
				return x_1
			}
			return gopurs_runtime.Apply(go__go_0_0_0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_2(x_1.IntVal))
			}), __native_fn_2))
		}()
	})
	return cache_Main_sumTCObug
}

var cache_Main_sumTCObug_prime_ gopurs_runtime.Value
var once_Main_sumTCObug_prime_ sync.Once

func Get_Main_sumTCObug_prime_() gopurs_runtime.Value {
	once_Main_sumTCObug_prime_.Do(func() {
		cache_Main_sumTCObug_prime_ = func() gopurs_runtime.Value {
			var Call_local_Main_go__go_0_0_1 func(gopurs_runtime.Value, int64) gopurs_runtime.Value = func(_dollar_clause0_1_loop gopurs_runtime.Value, _dollar_clause1_2_loop int64) gopurs_runtime.Value {
			go__go_0_0_1:
				for {
					if false {
						continue go__go_0_0_1
					}
					var _dollar_clause0_1 gopurs_runtime.Value = _dollar_clause0_1_loop
					_ = _dollar_clause0_1
					var _dollar_clause1_2 int64 = _dollar_clause1_2_loop
					_ = _dollar_clause1_2
					var __t1 gopurs_runtime.Value
					{
						if (_dollar_clause1_2) == (int64(0)) {
							__t1 = _dollar_clause0_1
							goto end_branch_1
						}
					}
					{
						_dollar_clause0_1_loop = gopurs_runtime.IntAddFunc(_dollar_clause1_2)
						_dollar_clause1_2_loop = int64(0)
						continue go__go_0_0_1
					}
				end_branch_1:
					return __t1
				}
			}
			_ = Call_local_Main_go__go_0_0_1
			var go__go_0_0_1 gopurs_runtime.Value
			_ = go__go_0_0_1
			go__go_0_0_1 = gopurs_runtime.Func2(func(_dollar_clause0_1_loop_val gopurs_runtime.Value, _dollar_clause1_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Main_go__go_0_0_1(_dollar_clause0_1_loop_val, _dollar_clause1_2_loop_val.IntVal)
			})
			__native_fn_2 := func(x_1 int64) int64 {
				return x_1
			}
			return gopurs_runtime.Apply(go__go_0_0_1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_2(x_1.IntVal))
			}), __native_fn_2))
		}()
	})
	return cache_Main_sumTCObug_prime_
}

func Get_Main_count() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_count)
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__native_fn_3 := func(x_1 int64) int64 {
			return x_1
		}
		x_1_2 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_4(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_3(x_1.IntVal))
		}), __native_fn_3), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		__native_fn_7 := func(x_3 int64) int64 {
			return x_3
		}
		y_3_6 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_6(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_7(x_3.IntVal))
		}), __native_fn_7), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		z_4_8 := gopurs_runtime.Apply(Call_Main_count(gopurs_runtime.Func(func(_dollar_w0_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_4.IntVal) > (int64(0)))
		})), gopurs_runtime.IntArray([]int64{int64(-1), int64(0), int64(1)})).IntVal
		__local_var_5_9 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(x_1_2))
		_unused11_6_10 := gopurs_runtime.Apply(__local_var_5_9, gopurs_runtime.Value{})
		_ = _unused11_6_10
		_unused16_7_11 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(y_3_6)), gopurs_runtime.Value{})
		_ = _unused16_7_11
		_unused21_8_12 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(z_4_8)), gopurs_runtime.Value{})
		_ = _unused21_8_12
		var __t17 gopurs_runtime.Value
		{
			if ((x_1_2) == (int64(10))) && (((y_3_6) == (int64(10))) && ((z_4_8) == (int64(1)))) {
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
	var Call_local_Main_count_prime__1_0_2 func(int64, []gopurs_runtime.Value) int64 = func(_dollar_clause0_2_loop int64, _dollar_clause1_3_loop []gopurs_runtime.Value) int64 {
	count_prime__1_0_2:
		for {
			if false {
				continue count_prime__1_0_2
			}
			var _dollar_clause0_2 int64 = _dollar_clause0_2_loop
			_ = _dollar_clause0_2
			var _dollar_clause1_3 []gopurs_runtime.Value = _dollar_clause1_3_loop
			_ = _dollar_clause1_3
			{
				if (int64(len(_dollar_clause1_3))) == (int64(0)) {
					return _dollar_clause0_2
				}
			}
			{
				var __t1 int64
				{
					if (gopurs_runtime.Apply(p_0, gopurs_runtime.Apply2(Get_Partial_Unsafe_unsafePartial(), gopurs_runtime.Func(func(_dollar_rdict_0_0_4 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(Get_Data_Array_Partial_head(), _dollar_rdict_0_0_4)
					}), gopurs_runtime.Array(_dollar_clause1_3))).IntVal) != (0) {
						__t1 = gopurs_runtime.IntAdd(_dollar_clause0_2, int64(1))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.IntAdd(_dollar_clause0_2, int64(0))
				}
			end_branch_1:
				_dollar_clause0_2_loop = __t1
				_dollar_clause1_3_loop = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Partial_Unsafe_unsafePartial(), gopurs_runtime.Func(func(_dollar_rdict_0_0_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(Get_Data_Array_Partial_tail(), _dollar_rdict_0_0_4)
				}), gopurs_runtime.Array(_dollar_clause1_3)))
				continue count_prime__1_0_2
			}
		}
	}
	_ = Call_local_Main_count_prime__1_0_2
	var count_prime__1_0_2 gopurs_runtime.Value
	_ = count_prime__1_0_2
	count_prime__1_0_2 = gopurs_runtime.Func2(func(_dollar_clause0_2_loop_val gopurs_runtime.Value, _dollar_clause1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_local_Main_count_prime__1_0_2(_dollar_clause0_2_loop_val.IntVal, gopurs_runtime.ArrayValues(_dollar_clause1_3_loop_val)))
	})
	return gopurs_runtime.Apply(count_prime__1_0_2, gopurs_runtime.Int(int64(0)))
}

func Call_Main___gopurs_localrec_4(_dollar_clause0_1_loop gopurs_runtime.Value, _dollar_clause1_2_loop int64) gopurs_runtime.Value {
go__go_0_0_3:
	for {
		if false {
			continue go__go_0_0_3
		}
		var _dollar_clause0_1 gopurs_runtime.Value = _dollar_clause0_1_loop
		_ = _dollar_clause0_1
		var _dollar_clause1_2 int64 = _dollar_clause1_2_loop
		_ = _dollar_clause1_2
		{
			if (_dollar_clause1_2) == (int64(0)) {
				return _dollar_clause0_1
			}
		}
		{
			_dollar_clause0_1_loop = gopurs_runtime.IntAddFunc(_dollar_clause1_2)
			_dollar_clause1_2_loop = int64(0)
			continue go__go_0_0_3
		}
	}
}

func Call_Main___gopurs_localrec_6(_dollar_clause0_3_loop gopurs_runtime.Value, _dollar_clause1_4_loop int64) gopurs_runtime.Value {
go__go_2_4_5:
	for {
		if false {
			continue go__go_2_4_5
		}
		var _dollar_clause0_3 gopurs_runtime.Value = _dollar_clause0_3_loop
		_ = _dollar_clause0_3
		var _dollar_clause1_4 int64 = _dollar_clause1_4_loop
		_ = _dollar_clause1_4
		{
			if (_dollar_clause1_4) == (int64(0)) {
				return _dollar_clause0_3
			}
		}
		{
			_dollar_clause0_3_loop = gopurs_runtime.IntAddFunc(_dollar_clause1_4)
			_dollar_clause1_4_loop = int64(0)
			continue go__go_2_4_5
		}
	}
}
