package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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
		__local_var_6_16 := gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000)))
		__local_var_7_17 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), __local_var_6_16)
		_ = __local_var_7_17
		var __t20 int64
		{
			if __local_var_7_17.Type == 9 && __local_var_7_17.IntVal == 930809136 && __local_var_7_17.UnsafePtr != nil {
				var __t19 int64
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_7_17.UnsafePtr).V0.IntVal) == (int64(0)) {
						__t19 = int64(0)
						goto end_branch_19
					}
				}
				__t19 = Call_Main___gopurs_cold_branch_13(__local_var_6_16, __local_var_7_17)
			end_branch_19:
				__t20 = __t19
				goto end_branch_20
			}
		}
		{
			if __local_var_7_17.Type == 9 && __local_var_7_17.IntVal == 930809136 && __local_var_7_17.UnsafePtr == nil {
				__t20 = int64(gopurs_runtime.ArrayLength(__local_var_6_16))
				goto end_branch_20
			}
		}
		{
			__t20 = gopurs_runtime.Fail[int64]("Failed pattern match")
		}
	end_branch_20:
		_dollar___unused_8_18 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(__t20)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_18
		var __loop_res_25 int64
		{
			var v_10_loop gopurs_runtime.Value = gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1))}))}
			_ = v_10_loop
			var __slab_0 []Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]
			var __slab_idx_0 int
			__slab_cap_0 := 1
			var __slab_1 []Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]
			var __slab_idx_1 int
			__slab_cap_1 := 1
		go__go_9_22_14:
			for {
				if false {
					continue go__go_9_22_14
				}
				var v_10 gopurs_runtime.Value = v_10_loop
				_ = v_10
				var __t24 int64
				{
					if v_10.Type == 9 && v_10.IntVal == 525585346 {
						var __t23 gopurs_runtime.Value
						{
							if ((*Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value])(v_10.UnsafePtr).V0.IntVal) < (int64(10000)) {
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
								__slab_ptr_0.V0 = gopurs_runtime.Int(gopurs_runtime.IntAdd((*Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value])(v_10.UnsafePtr).V0.IntVal, int64(1)))
								__t23 = gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer(__slab_ptr_0)}
								goto end_branch_23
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
							__t23 = gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer(__slab_ptr_1)}
						}
					end_branch_23:
						v_10_loop = __t23
						continue go__go_9_22_14
					}
				}
				{
					if v_10.Type == 9 && v_10.IntVal == 60402430 {
						__t24 = (*Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value])(v_10.UnsafePtr).V0.IntVal
						goto end_branch_24
					}
				}
				{
					__t24 = gopurs_runtime.Fail[int64]("Failed pattern match")
				}
			end_branch_24:
				__loop_res_25 = __t24
				goto __loop_done_25
			}
		}
	__loop_done_25:
		;
		_dollar___unused_9_21 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(__loop_res_25)), gopurs_runtime.Value{})
		_ = _dollar___unused_9_21
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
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

//go:noinline
func Call_Main___gopurs_cold_branch_13(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) int64 {
	return int64(gopurs_runtime.ArrayLength(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0.IntVal), cold_arg_0)))
}
