package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_identity(x_0_box.IntVal))
	})
}

func Get_Main_head() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(xs_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_head(gopurs_runtime.ArrayValues(xs_0_box))
	})
}

var cache_Main_tail gopurs_runtime.Value
var once_Main_tail sync.Once

func Get_Main_tail() gopurs_runtime.Value {
	once_Main_tail.Do(func() {
		cache_Main_tail = gopurs_runtime.Apply(Get_Data_Array_Partial_tail(), gopurs_runtime.Value{})
	})
	return cache_Main_tail
}

func Get_Main_greaterThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_greaterThan(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_logShow() gopurs_runtime.Value {
	return Get_Effect_Console_logShow__2985308633()
}

func Get_Main_conj() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolConj()
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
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
			return gopurs_runtime.Apply(go__go_0_0_0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), func(x_1 int64) int64 {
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
			return gopurs_runtime.Apply(go__go_0_0_1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}), func(x_1 int64) int64 {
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
		y_2_5 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_6(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_2
		}), func(x_2 int64) int64 {
			return x_2
		}), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		x_4_8 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_8(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_4
		}), func(x_4 int64) int64 {
			return x_4
		}), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		__local_var_5_9 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(x_4_8)))
		_dollar___unused_6_10 := gopurs_runtime.Apply(__local_var_5_9, gopurs_runtime.Value{})
		_ = _dollar___unused_6_10
		_dollar___unused_7_11 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(y_2_5)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_11
		_dollar___unused_8_12 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(z_0_0)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_12
		var __t13 gopurs_runtime.Value
		{
			if ((x_4_8) == (int64(10))) && (((y_2_5) == (int64(10))) && ((z_0_0) == (int64(1)))) {
				__t13 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
				goto end_branch_13
			}
		}
		{
			__t13 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Fail", 4))
		}
	end_branch_13:
		return gopurs_runtime.Apply(__t13, gopurs_runtime.Value{})
	})
}

func Call_Main_identity(x_0 int64) int64 {
	return x_0
}

func Call_Main_head(xs_0 []gopurs_runtime.Value) gopurs_runtime.Value {
	arrayUnsafe_value_0 := xs_0
	arrayUnsafe_source_0 := arrayUnsafe_value_0
	_ = arrayUnsafe_source_0
	arrayUnsafe_index_1 := int64(0)
	return (arrayUnsafe_source_0)[arrayUnsafe_index_1]
}

func Call_Main_greaterThan(a1_0 int64, a2_1 int64) bool {
	return (a1_0) > (a2_1)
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

func Call_Main_count__3963975448(p_0 func(int64) bool, __eta_norm_0_1 []int64) int64 {
	{
		var v_3_loop int64 = int64(0)
		_ = v_3_loop
		var v1_4_loop []int64 = __eta_norm_0_1
		_ = v1_4_loop
	count_prime__2_0_4:
		for {
			if false {
				continue count_prime__2_0_4
			}
			var v_3 int64 = v_3_loop
			_ = v_3
			var v1_4 []int64 = v1_4_loop
			_ = v1_4
			{
				if (int64(len(v1_4))) == (int64(0)) {
					return v_3
				}
			}
			{
				var __t3 int64
				{
					arrayUnsafe_value_1 := v1_4
					arrayUnsafe_source_1 := arrayUnsafe_value_1
					_ = arrayUnsafe_source_1
					arrayUnsafe_index_2 := int64(0)
					if p_0(gopurs_runtime.Int((arrayUnsafe_source_1)[arrayUnsafe_index_2]).IntVal) {
						__t3 = gopurs_runtime.IntAdd(v_3, int64(1))
						goto end_branch_3
					}
				}
				{
					__t3 = gopurs_runtime.IntAdd(v_3, int64(0))
				}
			end_branch_3:
				v_3_loop = __t3
				v1_4_loop = gopurs_runtime.UnboxIntArray(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(len(v1_4))), gopurs_runtime.IntArray(v1_4)))
				continue count_prime__2_0_4
			}
		}
	}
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
go__go_3_6_7:
	for {
		if false {
			continue go__go_3_6_7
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
			continue go__go_3_6_7
		}
	}
}
