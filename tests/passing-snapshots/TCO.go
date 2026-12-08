package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_lessThanOrEq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThanOrEq(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

func Get_Main_composeFlipped() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_composeFlipped)
}

//go:noinline
func Get_Main_composeFlipped__593040264() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_composeFlipped__593040264(func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(__eta_norm_1_0_box), func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(__eta_norm_0_1_box), x_2_box.IntVal))
	})
}

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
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

func Get_Main_lessThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThan(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

var cache_Main_applyN gopurs_runtime.Value
var once_Main_applyN sync.Once

func Get_Main_applyN() gopurs_runtime.Value {
	once_Main_applyN.Do(func() {
		cache_Main_applyN = func() gopurs_runtime.Value {
			var Call_local_Main_go__go_0_0_0 func(gopurs_runtime.Value, int64, gopurs_runtime.Value) gopurs_runtime.Value = func(v_1_loop gopurs_runtime.Value, v1_2_loop int64, v2_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
			go__go_0_0_0:
				for {
					if false {
						continue go__go_0_0_0
					}
					var v_1 gopurs_runtime.Value = v_1_loop
					_ = v_1
					var v1_2 int64 = v1_2_loop
					_ = v1_2
					var v2_3 gopurs_runtime.Value = v2_3_loop
					_ = v2_3
					var __t1 gopurs_runtime.Value
					{
						if (v1_2) <= (int64(0)) {
							__t1 = v_1
							goto end_branch_1
						}
					}
					{
						v_1_loop = gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(v2_3, gopurs_runtime.Apply(v_1, x_4))
						})
						v1_2_loop = gopurs_runtime.IntSub(v1_2, int64(1))
						v2_3_loop = v2_3
						continue go__go_0_0_0
					}
				end_branch_1:
					return __t1
				}
			}
			_ = Call_local_Main_go__go_0_0_0
			var go__go_0_0_0 gopurs_runtime.Value
			_ = go__go_0_0_0
			go__go_0_0_0 = gopurs_runtime.Func3(func(v_1_loop_val gopurs_runtime.Value, v1_2_loop_val gopurs_runtime.Value, v2_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Main_go__go_0_0_0(v_1_loop_val, v1_2_loop_val.IntVal, v2_3_loop_val)
			})
			return gopurs_runtime.Apply(go__go_0_0_0, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}))
		}()
	})
	return cache_Main_applyN
}

func Get_Main_applyN__1066644181() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_applyN__1066644181(__eta_norm_2_0_box.IntVal, __eta_norm_1_1_box, __eta_norm_0_2_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_4(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_1
		}), func(x_1 int64) int64 {
			return x_1
		}), int64(0), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)))
		_dollar___unused_1_3 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_3
		_dollar___unused_2_4 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_6(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_3
		}), func(x_3 int64) int64 {
			return x_3
		}), int64(1), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_4
		_dollar___unused_3_7 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_8(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_4
		}), func(x_4 int64) int64 {
			return x_4
		}), int64(2), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_7
		_dollar___unused_4_10 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_10(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_5
		}), func(x_5 int64) int64 {
			return x_5
		}), int64(3), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_10
		_dollar___unused_5_13 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_12(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_6
		}), func(x_6 int64) int64 {
			return x_6
		}), int64(4), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_13
		nativePredicate_arg_17 := func(v1_6 int64) bool {
			return true
		}
		nativePredicate_arg_18 := gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000)))
		_dollar___unused_6_16 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(int64(len(Call_Data_Array_span__2676604243(nativePredicate_arg_17, gopurs_runtime.BorrowIntArray(nativePredicate_arg_18)).P_init)))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_16
		var __loop_res_23 int64
		{
			var v_8_loop gopurs_runtime.Value = gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1))}))}
			_ = v_8_loop
			var __slab_0 []Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]
			var __slab_idx_0 int
			__slab_cap_0 := 1
			var __slab_1 []Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]
			var __slab_idx_1 int
			__slab_cap_1 := 1
		go__go_7_20_13:
			for {
				if false {
					continue go__go_7_20_13
				}
				var v_8 gopurs_runtime.Value = v_8_loop
				_ = v_8
				var __t22 int64
				{
					if v_8.Type == 9 && v_8.IntVal == 525585346 {
						var __t21 gopurs_runtime.Value
						{
							if ((*Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value])(v_8.UnsafePtr).V0.IntVal) < (int64(10000)) {
								var __slab_ptr_0 *Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]
								if (__slab_idx_0) < (len(__slab_0)) {
									__slab_ptr_0 = &__slab_0[__slab_idx_0]
									__slab_idx_0++
								} else {
									if (__slab_cap_0) == (1) {
										__slab_ptr_0 = new(Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value])
										__slab_cap_0 = 4
									} else {
										__slab_0 = make([]Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value], __slab_cap_0)
										__slab_ptr_0 = &__slab_0[0]
										__slab_idx_0 = 1
										if __slab_cap_0 < 4096 {
											__slab_cap_0 <<= 1
										}
									}
								}
								__slab_ptr_0.Rc = 1
								__slab_ptr_0.V0 = gopurs_runtime.Int(gopurs_runtime.IntAdd((*Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value])(v_8.UnsafePtr).V0.IntVal, int64(1)))
								__t21 = gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer(__slab_ptr_0)}
								goto end_branch_21
							}
						}
						{
							var __slab_ptr_1 *Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]
							if (__slab_idx_1) < (len(__slab_1)) {
								__slab_ptr_1 = &__slab_1[__slab_idx_1]
								__slab_idx_1++
							} else {
								if (__slab_cap_1) == (1) {
									__slab_ptr_1 = new(Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value])
									__slab_cap_1 = 4
								} else {
									__slab_1 = make([]Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value], __slab_cap_1)
									__slab_ptr_1 = &__slab_1[0]
									__slab_idx_1 = 1
									if __slab_cap_1 < 4096 {
										__slab_cap_1 <<= 1
									}
								}
							}
							__slab_ptr_1.Rc = 1
							__slab_ptr_1.V0 = gopurs_runtime.Int(int64(42))
							__t21 = gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer(__slab_ptr_1)}
						}
					end_branch_21:
						v_8_loop = __t21
						continue go__go_7_20_13
					}
				}
				{
					if v_8.Type == 9 && v_8.IntVal == 60402430 {
						__t22 = (*Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value])(v_8.UnsafePtr).V0.IntVal
						goto end_branch_22
					}
				}
				{
					__t22 = gopurs_runtime.Fail[int64]("Failed pattern match")
				}
			end_branch_22:
				__loop_res_23 = __t22
				goto __loop_done_23
			}
		}
	__loop_done_23:
		;
		_dollar___unused_7_19 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(__loop_res_23)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_19
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_lessThanOrEq(a1_0 int64, a2_1 int64) bool {
	return (a1_0) <= (a2_1)
}

func Call_Main_composeFlipped(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(g_1, gopurs_runtime.Apply(f_0, x_2))
}

func Call_Main_composeFlipped__593040264(__eta_norm_1_0 func(int64) int64, __eta_norm_0_1 func(int64) int64, x_2 int64) int64 {
	return __eta_norm_0_1(__eta_norm_1_0(x_2))
}

func Call_Main_lessThan(a1_0 int64, a2_1 int64) bool {
	return (a1_0) < (a2_1)
}

func Call_Main___gopurs_localrec_2(v_4_loop gopurs_runtime.Value, v1_5_loop int64, v2_6_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_3_0_1:
	for {
		if false {
			continue go__go_3_0_1
		}
		var v_4 gopurs_runtime.Value = v_4_loop
		_ = v_4
		var v1_5 int64 = v1_5_loop
		_ = v1_5
		var v2_6 gopurs_runtime.Value = v2_6_loop
		_ = v2_6
		{
			if (v1_5) <= (int64(0)) {
				return v_4
			}
		}
		{
			v_4_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_6, gopurs_runtime.Int(gopurs_runtime.Apply(v_4, x_7).IntVal))
			}), func(x_7 int64) int64 {
				return gopurs_runtime.Apply(v2_6, gopurs_runtime.Int(gopurs_runtime.Apply(v_4, gopurs_runtime.Int(x_7)).IntVal)).IntVal
			})
			v1_5_loop = gopurs_runtime.IntSub(v1_5, int64(1))
			v2_6_loop = v2_6
			continue go__go_3_0_1
		}
	}
}

func Call_Main_applyN__1066644181(__eta_norm_2_0 int64, __eta_norm_1_1 gopurs_runtime.Value, __eta_norm_0_2 int64) int64 {
	return gopurs_runtime.Apply(Call_Main___gopurs_localrec_2(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_4
	}), func(x_4 int64) int64 {
		return x_4
	}), __eta_norm_2_0, __eta_norm_1_1), gopurs_runtime.Int(__eta_norm_0_2)).IntVal
}

func Call_Main___gopurs_localrec_4(v_1_loop gopurs_runtime.Value, v1_2_loop int64, v2_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_0_1_3:
	for {
		if false {
			continue go__go_0_1_3
		}
		var v_1 gopurs_runtime.Value = v_1_loop
		_ = v_1
		var v1_2 int64 = v1_2_loop
		_ = v1_2
		var v2_3 gopurs_runtime.Value = v2_3_loop
		_ = v2_3
		{
			if (v1_2) <= (int64(0)) {
				return v_1
			}
		}
		{
			v_1_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_3, gopurs_runtime.Int(gopurs_runtime.Apply(v_1, x_4).IntVal))
			}), func(x_4 int64) int64 {
				return gopurs_runtime.Apply(v2_3, gopurs_runtime.Int(gopurs_runtime.Apply(v_1, gopurs_runtime.Int(x_4)).IntVal)).IntVal
			})
			v1_2_loop = gopurs_runtime.IntSub(v1_2, int64(1))
			v2_3_loop = v2_3
			continue go__go_0_1_3
		}
	}
}

func Call_Main___gopurs_localrec_6(v_3_loop gopurs_runtime.Value, v1_4_loop int64, v2_5_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_2_5_5:
	for {
		if false {
			continue go__go_2_5_5
		}
		var v_3 gopurs_runtime.Value = v_3_loop
		_ = v_3
		var v1_4 int64 = v1_4_loop
		_ = v1_4
		var v2_5 gopurs_runtime.Value = v2_5_loop
		_ = v2_5
		{
			if (v1_4) <= (int64(0)) {
				return v_3
			}
		}
		{
			v_3_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_5, gopurs_runtime.Int(gopurs_runtime.Apply(v_3, x_6).IntVal))
			}), func(x_6 int64) int64 {
				return gopurs_runtime.Apply(v2_5, gopurs_runtime.Int(gopurs_runtime.Apply(v_3, gopurs_runtime.Int(x_6)).IntVal)).IntVal
			})
			v1_4_loop = gopurs_runtime.IntSub(v1_4, int64(1))
			v2_5_loop = v2_5
			continue go__go_2_5_5
		}
	}
}

func Call_Main___gopurs_localrec_8(v_4_loop gopurs_runtime.Value, v1_5_loop int64, v2_6_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_3_8_7:
	for {
		if false {
			continue go__go_3_8_7
		}
		var v_4 gopurs_runtime.Value = v_4_loop
		_ = v_4
		var v1_5 int64 = v1_5_loop
		_ = v1_5
		var v2_6 gopurs_runtime.Value = v2_6_loop
		_ = v2_6
		{
			if (v1_5) <= (int64(0)) {
				return v_4
			}
		}
		{
			v_4_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_6, gopurs_runtime.Int(gopurs_runtime.Apply(v_4, x_7).IntVal))
			}), func(x_7 int64) int64 {
				return gopurs_runtime.Apply(v2_6, gopurs_runtime.Int(gopurs_runtime.Apply(v_4, gopurs_runtime.Int(x_7)).IntVal)).IntVal
			})
			v1_5_loop = gopurs_runtime.IntSub(v1_5, int64(1))
			v2_6_loop = v2_6
			continue go__go_3_8_7
		}
	}
}

func Call_Main___gopurs_localrec_10(v_5_loop gopurs_runtime.Value, v1_6_loop int64, v2_7_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_4_11_9:
	for {
		if false {
			continue go__go_4_11_9
		}
		var v_5 gopurs_runtime.Value = v_5_loop
		_ = v_5
		var v1_6 int64 = v1_6_loop
		_ = v1_6
		var v2_7 gopurs_runtime.Value = v2_7_loop
		_ = v2_7
		{
			if (v1_6) <= (int64(0)) {
				return v_5
			}
		}
		{
			v_5_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_7, gopurs_runtime.Int(gopurs_runtime.Apply(v_5, x_8).IntVal))
			}), func(x_8 int64) int64 {
				return gopurs_runtime.Apply(v2_7, gopurs_runtime.Int(gopurs_runtime.Apply(v_5, gopurs_runtime.Int(x_8)).IntVal)).IntVal
			})
			v1_6_loop = gopurs_runtime.IntSub(v1_6, int64(1))
			v2_7_loop = v2_7
			continue go__go_4_11_9
		}
	}
}

func Call_Main___gopurs_localrec_12(v_6_loop gopurs_runtime.Value, v1_7_loop int64, v2_8_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_5_14_11:
	for {
		if false {
			continue go__go_5_14_11
		}
		var v_6 gopurs_runtime.Value = v_6_loop
		_ = v_6
		var v1_7 int64 = v1_7_loop
		_ = v1_7
		var v2_8 gopurs_runtime.Value = v2_8_loop
		_ = v2_8
		{
			if (v1_7) <= (int64(0)) {
				return v_6
			}
		}
		{
			v_6_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_8, gopurs_runtime.Int(gopurs_runtime.Apply(v_6, x_9).IntVal))
			}), func(x_9 int64) int64 {
				return gopurs_runtime.Apply(v2_8, gopurs_runtime.Int(gopurs_runtime.Apply(v_6, gopurs_runtime.Int(x_9)).IntVal)).IntVal
			})
			v1_7_loop = gopurs_runtime.IntSub(v1_7, int64(1))
			v2_8_loop = v2_8
			continue go__go_5_14_11
		}
	}
}
