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
			var Call_local_Main_go__678889975_0_0_0 func(gopurs_runtime.Value, int64, gopurs_runtime.Value) gopurs_runtime.Value = func(_dollar_clause0_1_loop gopurs_runtime.Value, _dollar_clause1_2_loop int64, _dollar_clause2_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
			go__678889975_0_0_0:
				for {
					if false {
						continue go__678889975_0_0_0
					}
					var _dollar_clause0_1 gopurs_runtime.Value = _dollar_clause0_1_loop
					_ = _dollar_clause0_1
					var _dollar_clause1_2 int64 = _dollar_clause1_2_loop
					_ = _dollar_clause1_2
					var _dollar_clause2_3 gopurs_runtime.Value = _dollar_clause2_3_loop
					_ = _dollar_clause2_3
					var __t1 gopurs_runtime.Value
					{
						if (_dollar_clause1_2) <= (int64(0)) {
							__t1 = _dollar_clause0_1
							goto end_branch_1
						}
					}
					{
						_dollar_clause0_1_loop = gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(_dollar_clause2_3, gopurs_runtime.Apply(_dollar_clause0_1, x_4))
						})
						_dollar_clause1_2_loop = gopurs_runtime.IntSub(_dollar_clause1_2, int64(1))
						_dollar_clause2_3_loop = _dollar_clause2_3
						continue go__678889975_0_0_0
					}
				end_branch_1:
					return __t1
				}
			}
			_ = Call_local_Main_go__678889975_0_0_0
			var go__678889975_0_0_0 gopurs_runtime.Value
			_ = go__678889975_0_0_0
			go__678889975_0_0_0 = gopurs_runtime.Func3(func(_dollar_clause0_1_loop_val gopurs_runtime.Value, _dollar_clause1_2_loop_val gopurs_runtime.Value, _dollar_clause2_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Main_go__678889975_0_0_0(_dollar_clause0_1_loop_val, _dollar_clause1_2_loop_val.IntVal, _dollar_clause2_3_loop_val)
			})
			return gopurs_runtime.Apply(go__678889975_0_0_0, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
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
			var _dollar_clause0_10_loop gopurs_runtime.Value = gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1))}))}
			_ = _dollar_clause0_10_loop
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
				var _dollar_clause0_10 gopurs_runtime.Value = _dollar_clause0_10_loop
				_ = _dollar_clause0_10
				var __t38 int64
				{
					if _dollar_clause0_10.Type == 9 && _dollar_clause0_10.IntVal == 525585346 {
						var __t37 gopurs_runtime.Value
						{
							if ((*Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_10.UnsafePtr).V0.IntVal) < (int64(10000)) {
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
								__slab_ptr_0.V0 = gopurs_runtime.Int(gopurs_runtime.IntAdd((*Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_10.UnsafePtr).V0.IntVal, int64(1)))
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
						_dollar_clause0_10_loop = __t37
						continue go__go_9_36_14
					}
				}
				{
					if _dollar_clause0_10.Type == 9 && _dollar_clause0_10.IntVal == 60402430 {
						__t38 = (*Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_clause0_10.UnsafePtr).V0.IntVal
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

func Call_Main___gopurs_localrec_2(_dollar_clause0_4_loop gopurs_runtime.Value, _dollar_clause1_5_loop int64, _dollar_clause2_6_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_3_0_1:
	for {
		if false {
			continue go__1633702519_3_0_1
		}
		var _dollar_clause0_4 gopurs_runtime.Value = _dollar_clause0_4_loop
		_ = _dollar_clause0_4
		var _dollar_clause1_5 int64 = _dollar_clause1_5_loop
		_ = _dollar_clause1_5
		var _dollar_clause2_6 gopurs_runtime.Value = _dollar_clause2_6_loop
		_ = _dollar_clause2_6
		{
			if (_dollar_clause1_5) <= (int64(0)) {
				return _dollar_clause0_4
			}
		}
		{
			__native_fn_1 := func(x_7 int64) int64 {
				return gopurs_runtime.Apply(_dollar_clause2_6, gopurs_runtime.Int(gopurs_runtime.Apply(_dollar_clause0_4, gopurs_runtime.Int(x_7)).IntVal)).IntVal
			}
			_dollar_clause0_4_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_1(x_7.IntVal))
			}), __native_fn_1)
			_dollar_clause1_5_loop = gopurs_runtime.IntSub(_dollar_clause1_5, int64(1))
			_dollar_clause2_6_loop = _dollar_clause2_6
			continue go__1633702519_3_0_1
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

func Call_Main___gopurs_localrec_4(_dollar_clause0_1_loop gopurs_runtime.Value, _dollar_clause1_2_loop int64, _dollar_clause2_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_0_1_3:
	for {
		if false {
			continue go__1633702519_0_1_3
		}
		var _dollar_clause0_1 gopurs_runtime.Value = _dollar_clause0_1_loop
		_ = _dollar_clause0_1
		var _dollar_clause1_2 int64 = _dollar_clause1_2_loop
		_ = _dollar_clause1_2
		var _dollar_clause2_3 gopurs_runtime.Value = _dollar_clause2_3_loop
		_ = _dollar_clause2_3
		{
			if (_dollar_clause1_2) <= (int64(0)) {
				return _dollar_clause0_1
			}
		}
		{
			__native_fn_2 := func(x_4 int64) int64 {
				return gopurs_runtime.Apply(_dollar_clause2_3, gopurs_runtime.Int(gopurs_runtime.Apply(_dollar_clause0_1, gopurs_runtime.Int(x_4)).IntVal)).IntVal
			}
			_dollar_clause0_1_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_2(x_4.IntVal))
			}), __native_fn_2)
			_dollar_clause1_2_loop = gopurs_runtime.IntSub(_dollar_clause1_2, int64(1))
			_dollar_clause2_3_loop = _dollar_clause2_3
			continue go__1633702519_0_1_3
		}
	}
}

func Call_Main___gopurs_localrec_6(_dollar_clause0_3_loop gopurs_runtime.Value, _dollar_clause1_4_loop int64, _dollar_clause2_5_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_2_7_5:
	for {
		if false {
			continue go__1633702519_2_7_5
		}
		var _dollar_clause0_3 gopurs_runtime.Value = _dollar_clause0_3_loop
		_ = _dollar_clause0_3
		var _dollar_clause1_4 int64 = _dollar_clause1_4_loop
		_ = _dollar_clause1_4
		var _dollar_clause2_5 gopurs_runtime.Value = _dollar_clause2_5_loop
		_ = _dollar_clause2_5
		{
			if (_dollar_clause1_4) <= (int64(0)) {
				return _dollar_clause0_3
			}
		}
		{
			__native_fn_8 := func(x_6 int64) int64 {
				return gopurs_runtime.Apply(_dollar_clause2_5, gopurs_runtime.Int(gopurs_runtime.Apply(_dollar_clause0_3, gopurs_runtime.Int(x_6)).IntVal)).IntVal
			}
			_dollar_clause0_3_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_8(x_6.IntVal))
			}), __native_fn_8)
			_dollar_clause1_4_loop = gopurs_runtime.IntSub(_dollar_clause1_4, int64(1))
			_dollar_clause2_5_loop = _dollar_clause2_5
			continue go__1633702519_2_7_5
		}
	}
}

func Call_Main___gopurs_localrec_8(_dollar_clause0_4_loop gopurs_runtime.Value, _dollar_clause1_5_loop int64, _dollar_clause2_6_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_3_13_7:
	for {
		if false {
			continue go__1633702519_3_13_7
		}
		var _dollar_clause0_4 gopurs_runtime.Value = _dollar_clause0_4_loop
		_ = _dollar_clause0_4
		var _dollar_clause1_5 int64 = _dollar_clause1_5_loop
		_ = _dollar_clause1_5
		var _dollar_clause2_6 gopurs_runtime.Value = _dollar_clause2_6_loop
		_ = _dollar_clause2_6
		{
			if (_dollar_clause1_5) <= (int64(0)) {
				return _dollar_clause0_4
			}
		}
		{
			__native_fn_14 := func(x_7 int64) int64 {
				return gopurs_runtime.Apply(_dollar_clause2_6, gopurs_runtime.Int(gopurs_runtime.Apply(_dollar_clause0_4, gopurs_runtime.Int(x_7)).IntVal)).IntVal
			}
			_dollar_clause0_4_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_14(x_7.IntVal))
			}), __native_fn_14)
			_dollar_clause1_5_loop = gopurs_runtime.IntSub(_dollar_clause1_5, int64(1))
			_dollar_clause2_6_loop = _dollar_clause2_6
			continue go__1633702519_3_13_7
		}
	}
}

func Call_Main___gopurs_localrec_10(_dollar_clause0_5_loop gopurs_runtime.Value, _dollar_clause1_6_loop int64, _dollar_clause2_7_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_4_19_9:
	for {
		if false {
			continue go__1633702519_4_19_9
		}
		var _dollar_clause0_5 gopurs_runtime.Value = _dollar_clause0_5_loop
		_ = _dollar_clause0_5
		var _dollar_clause1_6 int64 = _dollar_clause1_6_loop
		_ = _dollar_clause1_6
		var _dollar_clause2_7 gopurs_runtime.Value = _dollar_clause2_7_loop
		_ = _dollar_clause2_7
		{
			if (_dollar_clause1_6) <= (int64(0)) {
				return _dollar_clause0_5
			}
		}
		{
			__native_fn_20 := func(x_8 int64) int64 {
				return gopurs_runtime.Apply(_dollar_clause2_7, gopurs_runtime.Int(gopurs_runtime.Apply(_dollar_clause0_5, gopurs_runtime.Int(x_8)).IntVal)).IntVal
			}
			_dollar_clause0_5_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_20(x_8.IntVal))
			}), __native_fn_20)
			_dollar_clause1_6_loop = gopurs_runtime.IntSub(_dollar_clause1_6, int64(1))
			_dollar_clause2_7_loop = _dollar_clause2_7
			continue go__1633702519_4_19_9
		}
	}
}

func Call_Main___gopurs_localrec_12(_dollar_clause0_6_loop gopurs_runtime.Value, _dollar_clause1_7_loop int64, _dollar_clause2_8_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_5_25_11:
	for {
		if false {
			continue go__1633702519_5_25_11
		}
		var _dollar_clause0_6 gopurs_runtime.Value = _dollar_clause0_6_loop
		_ = _dollar_clause0_6
		var _dollar_clause1_7 int64 = _dollar_clause1_7_loop
		_ = _dollar_clause1_7
		var _dollar_clause2_8 gopurs_runtime.Value = _dollar_clause2_8_loop
		_ = _dollar_clause2_8
		{
			if (_dollar_clause1_7) <= (int64(0)) {
				return _dollar_clause0_6
			}
		}
		{
			__native_fn_26 := func(x_9 int64) int64 {
				return gopurs_runtime.Apply(_dollar_clause2_8, gopurs_runtime.Int(gopurs_runtime.Apply(_dollar_clause0_6, gopurs_runtime.Int(x_9)).IntVal)).IntVal
			}
			_dollar_clause0_6_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_26(x_9.IntVal))
			}), __native_fn_26)
			_dollar_clause1_7_loop = gopurs_runtime.IntSub(_dollar_clause1_7, int64(1))
			_dollar_clause2_8_loop = _dollar_clause2_8
			continue go__1633702519_5_25_11
		}
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_13(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) int64 {
	return int64(gopurs_runtime.ArrayLength(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Int((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0.IntVal), cold_arg_0)))
}
