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
		__native_fn_3 := func(x_1 int64) int64 {
			return x_1
		}
		x_1_2 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_6(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_3(x_1.IntVal))
		}), __native_fn_3), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		__native_fn_7 := func(x_3 int64) int64 {
			return x_3
		}
		y_3_6 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_8(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_7(x_3.IntVal))
		}), __native_fn_7), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		nativePredicate_arg_9 := func(_dollar_w0_4 int64) bool {
			return (_dollar_w0_4) > (int64(0))
		}
		nativePredicate_arg_10 := []int64{int64(-1), int64(0), int64(1)}
		z_4_8 := gopurs_runtime.Apply(Call_Main_count__3963975448(nativePredicate_arg_9), gopurs_runtime.IntArray(nativePredicate_arg_10)).IntVal
		__ffi_effect_arg_12 := Data_Show_ShowIntImpl(x_1_2)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_12)
		__ffi_effect_arg_14 := Data_Show_ShowIntImpl(y_3_6)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
		__ffi_effect_arg_16 := Data_Show_ShowIntImpl(z_4_8)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_16)
		var __t21 gopurs_runtime.Value
		{
			if ((x_1_2) == (int64(10))) && (((y_3_6) == (int64(10))) && ((z_4_8) == (int64(1)))) {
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

func Call_Main_count(p_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var Call_local_Main_count_prime___1086705844_1_0_2 func(int64, []gopurs_runtime.Value) int64 = func(_dollar_clause0_2_loop int64, _dollar_clause1_3_loop []gopurs_runtime.Value) int64 {
	count_prime___1086705844_1_0_2:
		for {
			if false {
				continue count_prime___1086705844_1_0_2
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
				var __t3 int64
				{
					arrayUnsafe_value_1 := _dollar_clause1_3
					arrayUnsafe_source_1 := arrayUnsafe_value_1
					_ = arrayUnsafe_source_1
					arrayUnsafe_index_2 := int64(0)
					if (gopurs_runtime.Apply(p_0, (arrayUnsafe_source_1)[arrayUnsafe_index_2]).IntVal) != (0) {
						__t3 = gopurs_runtime.IntAdd(_dollar_clause0_2, int64(1))
						goto end_branch_3
					}
				}
				{
					__t3 = gopurs_runtime.IntAdd(_dollar_clause0_2, int64(0))
				}
			end_branch_3:
				_dollar_clause0_2_loop = __t3
				_dollar_clause1_3_loop = func() []gopurs_runtime.Value {
					sliceNat_src_4 := _dollar_clause1_3
					sliceNat_n_4 := len(sliceNat_src_4)
					sliceNat_s_4 := int(int64(1))
					_ = sliceNat_s_4
					sliceNat_e_4 := int(int64(len(_dollar_clause1_3)))
					_ = sliceNat_e_4
					if sliceNat_s_4 < 0 {
						sliceNat_s_4 = sliceNat_n_4 + sliceNat_s_4
					}
					if sliceNat_e_4 < 0 {
						sliceNat_e_4 = sliceNat_n_4 + sliceNat_e_4
					}
					if sliceNat_s_4 < 0 {
						sliceNat_s_4 = 0
					}
					if sliceNat_e_4 < 0 {
						sliceNat_e_4 = 0
					}
					if sliceNat_s_4 > sliceNat_n_4 {
						sliceNat_s_4 = sliceNat_n_4
					}
					if sliceNat_e_4 > sliceNat_n_4 {
						sliceNat_e_4 = sliceNat_n_4
					}
					if sliceNat_s_4 >= sliceNat_e_4 {
						return []gopurs_runtime.Value{}
					}
					sliceNat_out_4 := make([]gopurs_runtime.Value, sliceNat_e_4-sliceNat_s_4)
					copy(sliceNat_out_4, sliceNat_src_4[sliceNat_s_4:sliceNat_e_4])
					return sliceNat_out_4
				}()
				continue count_prime___1086705844_1_0_2
			}
		}
	}
	_ = Call_local_Main_count_prime___1086705844_1_0_2
	var count_prime___1086705844_1_0_2 gopurs_runtime.Value
	_ = count_prime___1086705844_1_0_2
	count_prime___1086705844_1_0_2 = gopurs_runtime.Func2(func(_dollar_clause0_2_loop_val gopurs_runtime.Value, _dollar_clause1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_local_Main_count_prime___1086705844_1_0_2(_dollar_clause0_2_loop_val.IntVal, gopurs_runtime.ArrayValues(_dollar_clause1_3_loop_val)))
	})
	return gopurs_runtime.Apply(count_prime___1086705844_1_0_2, gopurs_runtime.Int(int64(0)))
}

func Call_Main___gopurs_localrec_4(__cap_0 func(int64) bool, _dollar_clause0_2_loop int64, _dollar_clause1_3_loop []int64) int64 {
count_prime__1_0_3:
	for {
		if false {
			continue count_prime__1_0_3
		}
		var _dollar_clause0_2 int64 = _dollar_clause0_2_loop
		_ = _dollar_clause0_2
		var _dollar_clause1_3 []int64 = _dollar_clause1_3_loop
		_ = _dollar_clause1_3
		{
			if (int64(len(_dollar_clause1_3))) == (int64(0)) {
				return _dollar_clause0_2
			}
		}
		{
			var __t3 int64
			{
				arrayUnsafe_value_1 := _dollar_clause1_3
				arrayUnsafe_source_1 := arrayUnsafe_value_1
				_ = arrayUnsafe_source_1
				arrayUnsafe_index_2 := int64(0)
				if __cap_0((arrayUnsafe_source_1)[arrayUnsafe_index_2]) {
					__t3 = gopurs_runtime.IntAdd(_dollar_clause0_2, int64(1))
					goto end_branch_3
				}
			}
			{
				__t3 = gopurs_runtime.IntAdd(_dollar_clause0_2, int64(0))
			}
		end_branch_3:
			_dollar_clause0_2_loop = __t3
			_dollar_clause1_3_loop = func() []int64 {
				sliceNat_src_4 := _dollar_clause1_3
				sliceNat_n_4 := len(sliceNat_src_4)
				sliceNat_s_4 := int(int64(1))
				_ = sliceNat_s_4
				sliceNat_e_4 := int(int64(len(_dollar_clause1_3)))
				_ = sliceNat_e_4
				if sliceNat_s_4 < 0 {
					sliceNat_s_4 = sliceNat_n_4 + sliceNat_s_4
				}
				if sliceNat_e_4 < 0 {
					sliceNat_e_4 = sliceNat_n_4 + sliceNat_e_4
				}
				if sliceNat_s_4 < 0 {
					sliceNat_s_4 = 0
				}
				if sliceNat_e_4 < 0 {
					sliceNat_e_4 = 0
				}
				if sliceNat_s_4 > sliceNat_n_4 {
					sliceNat_s_4 = sliceNat_n_4
				}
				if sliceNat_e_4 > sliceNat_n_4 {
					sliceNat_e_4 = sliceNat_n_4
				}
				if sliceNat_s_4 >= sliceNat_e_4 {
					return []int64{}
				}
				sliceNat_out_4 := make([]int64, sliceNat_e_4-sliceNat_s_4)
				copy(sliceNat_out_4, sliceNat_src_4[sliceNat_s_4:sliceNat_e_4])
				return sliceNat_out_4
			}()
			continue count_prime__1_0_3
		}
	}
}

func Call_Main_count__3963975448(p_0 func(int64) bool) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main___gopurs_localrec_4(p_0, int64(0), gopurs_runtime.BorrowIntArray(__eta_norm_0_2)))
	})
}

func Call_Main___gopurs_localrec_6(_dollar_clause0_1_loop gopurs_runtime.Value, _dollar_clause1_2_loop int64) gopurs_runtime.Value {
go__go_0_0_5:
	for {
		if false {
			continue go__go_0_0_5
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
			continue go__go_0_0_5
		}
	}
}

func Call_Main___gopurs_localrec_8(_dollar_clause0_3_loop gopurs_runtime.Value, _dollar_clause1_4_loop int64) gopurs_runtime.Value {
go__go_2_4_7:
	for {
		if false {
			continue go__go_2_4_7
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
			continue go__go_2_4_7
		}
	}
}
