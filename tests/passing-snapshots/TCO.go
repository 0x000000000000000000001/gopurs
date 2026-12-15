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
	return gopurs_runtime.Func3(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value, __eta2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_applyN__1066644181(__eta0_0_box.IntVal, __eta1_1_box, __eta2_2_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__native_fn_4 := func(x_1 int64) int64 {
			return x_1
		}
		__ffi_effect_arg_5 := Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_4(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_4(x_1.IntVal))
		}), __native_fn_4), int64(0), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		__native_fn_10 := func(x_3 int64) int64 {
			return x_3
		}
		__ffi_effect_arg_11 := Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_6(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_10(x_3.IntVal))
		}), __native_fn_10), int64(1), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
		__native_fn_16 := func(x_4 int64) int64 {
			return x_4
		}
		__ffi_effect_arg_17 := Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_8(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_16(x_4.IntVal))
		}), __native_fn_16), int64(2), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_17)
		__native_fn_22 := func(x_5 int64) int64 {
			return x_5
		}
		__ffi_effect_arg_23 := Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_10(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_22(x_5.IntVal))
		}), __native_fn_22), int64(3), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_23)
		__native_fn_28 := func(x_6 int64) int64 {
			return x_6
		}
		__ffi_effect_arg_29 := Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_12(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_28(x_6.IntVal))
		}), __native_fn_28), int64(4), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_29)
		__local_var_6_30 := gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000)))
		__local_var_7_31 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), __local_var_6_30)
		_ = __local_var_7_31
		var __t34 int64
		{
			if __local_var_7_31.Type == 9 && __local_var_7_31.IntVal == 930809136 && __local_var_7_31.UnsafePtr != nil {
				var __t33 int64
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_7_31.UnsafePtr).V0.IntVal) == (int64(0)) {
						__t33 = int64(0)
						goto end_branch_33
					}
				}
				__t33 = Call_Main___gopurs_cold_branch_13(__local_var_6_30, __local_var_7_31)
			end_branch_33:
				__t34 = __t33
				goto end_branch_34
			}
		}
		{
			if __local_var_7_31.Type == 9 && __local_var_7_31.IntVal == 930809136 && __local_var_7_31.UnsafePtr == nil {
				__t34 = int64(gopurs_runtime.ArrayLength(__local_var_6_30))
				goto end_branch_34
			}
		}
		{
			__t34 = gopurs_runtime.Fail[int64]("Failed pattern match")
		}
	end_branch_34:
		__ffi_effect_arg_35 := Data_Show_ShowIntImpl(__t34)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_35)
		var __loop_res_39 int64
		{
			var v_10_loop gopurs_runtime.Value = gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1))}))}
			_ = v_10_loop
			var __slab_0 []Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]
			var __slab_idx_0 int
			__slab_cap_0 := 1
			var __slab_1 []Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]
			var __slab_idx_1 int
			__slab_cap_1 := 1
		go__go_9_36_14:
			for {
				if false {
					continue go__go_9_36_14
				}
				var v_10 gopurs_runtime.Value = v_10_loop
				_ = v_10
				var __t38 int64
				{
					if v_10.Type == 9 && v_10.IntVal == 525585346 {
						var __t37 gopurs_runtime.Value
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
								__t37 = gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer(__slab_ptr_0)}
								goto end_branch_37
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
							__t37 = gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer(__slab_ptr_1)}
						}
					end_branch_37:
						v_10_loop = __t37
						continue go__go_9_36_14
					}
				}
				{
					if v_10.Type == 9 && v_10.IntVal == 60402430 {
						__t38 = (*Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value])(v_10.UnsafePtr).V0.IntVal
						goto end_branch_38
					}
				}
				{
					__t38 = gopurs_runtime.Fail[int64]("Failed pattern match")
				}
			end_branch_38:
				__loop_res_39 = __t38
				goto __loop_done_39
			}
		}
	__loop_done_39:
		;
		__ffi_effect_arg_41 := Data_Show_ShowIntImpl(__loop_res_39)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_41)
		__ffi_effect_arg_43 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_43)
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
			__native_fn_1 := func(x_7 int64) int64 {
				return gopurs_runtime.Apply(v2_6, gopurs_runtime.Int(gopurs_runtime.Apply(v_4, gopurs_runtime.Int(x_7)).IntVal)).IntVal
			}
			v_4_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_1(x_7.IntVal))
			}), __native_fn_1)
			v1_5_loop = gopurs_runtime.IntSub(v1_5, int64(1))
			v2_6_loop = v2_6
			continue go__go_3_0_1
		}
	}
}

func Call_Main_applyN__1066644181(__eta0_0 int64, __eta1_1 gopurs_runtime.Value, __eta2_2 int64) int64 {
	__native_fn_3 := func(x_4 int64) int64 {
		return x_4
	}
	return gopurs_runtime.Apply(Call_Main___gopurs_localrec_2(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(__native_fn_3(x_4.IntVal))
	}), __native_fn_3), __eta0_0, __eta1_1), gopurs_runtime.Int(__eta2_2)).IntVal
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
			__native_fn_2 := func(x_4 int64) int64 {
				return gopurs_runtime.Apply(v2_3, gopurs_runtime.Int(gopurs_runtime.Apply(v_1, gopurs_runtime.Int(x_4)).IntVal)).IntVal
			}
			v_1_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_2(x_4.IntVal))
			}), __native_fn_2)
			v1_2_loop = gopurs_runtime.IntSub(v1_2, int64(1))
			v2_3_loop = v2_3
			continue go__go_0_1_3
		}
	}
}

func Call_Main___gopurs_localrec_6(v_3_loop gopurs_runtime.Value, v1_4_loop int64, v2_5_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_2_7_5:
	for {
		if false {
			continue go__go_2_7_5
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
			__native_fn_8 := func(x_6 int64) int64 {
				return gopurs_runtime.Apply(v2_5, gopurs_runtime.Int(gopurs_runtime.Apply(v_3, gopurs_runtime.Int(x_6)).IntVal)).IntVal
			}
			v_3_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_8(x_6.IntVal))
			}), __native_fn_8)
			v1_4_loop = gopurs_runtime.IntSub(v1_4, int64(1))
			v2_5_loop = v2_5
			continue go__go_2_7_5
		}
	}
}

func Call_Main___gopurs_localrec_8(v_4_loop gopurs_runtime.Value, v1_5_loop int64, v2_6_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_3_13_7:
	for {
		if false {
			continue go__go_3_13_7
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
			__native_fn_14 := func(x_7 int64) int64 {
				return gopurs_runtime.Apply(v2_6, gopurs_runtime.Int(gopurs_runtime.Apply(v_4, gopurs_runtime.Int(x_7)).IntVal)).IntVal
			}
			v_4_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_14(x_7.IntVal))
			}), __native_fn_14)
			v1_5_loop = gopurs_runtime.IntSub(v1_5, int64(1))
			v2_6_loop = v2_6
			continue go__go_3_13_7
		}
	}
}

func Call_Main___gopurs_localrec_10(v_5_loop gopurs_runtime.Value, v1_6_loop int64, v2_7_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_4_19_9:
	for {
		if false {
			continue go__go_4_19_9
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
			__native_fn_20 := func(x_8 int64) int64 {
				return gopurs_runtime.Apply(v2_7, gopurs_runtime.Int(gopurs_runtime.Apply(v_5, gopurs_runtime.Int(x_8)).IntVal)).IntVal
			}
			v_5_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_20(x_8.IntVal))
			}), __native_fn_20)
			v1_6_loop = gopurs_runtime.IntSub(v1_6, int64(1))
			v2_7_loop = v2_7
			continue go__go_4_19_9
		}
	}
}

func Call_Main___gopurs_localrec_12(v_6_loop gopurs_runtime.Value, v1_7_loop int64, v2_8_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_5_25_11:
	for {
		if false {
			continue go__go_5_25_11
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
			__native_fn_26 := func(x_9 int64) int64 {
				return gopurs_runtime.Apply(v2_8, gopurs_runtime.Int(gopurs_runtime.Apply(v_6, gopurs_runtime.Int(x_9)).IntVal)).IntVal
			}
			v_6_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_26(x_9.IntVal))
			}), __native_fn_26)
			v1_7_loop = gopurs_runtime.IntSub(v1_7, int64(1))
			v2_8_loop = v2_8
			continue go__go_5_25_11
		}
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_13(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) int64 {
	return int64(gopurs_runtime.ArrayLength(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0.IntVal), cold_arg_0)))
}
