package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2487333797 = struct {
	P_left  int64
	P_right int64
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("right", 5)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("left", 4)
		})}))}
	})
	return cache_Main__dollar_dict_2
}

func Get_Main_repeatApply__gopurs_counted_function_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(remaining_0_box gopurs_runtime.Value, callback_1_box gopurs_runtime.Value, result_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_counted_function_0(remaining_0_box.IntVal, callback_1_box, result_2_box.IntVal))
	})
}

func Get_Main_repeatApply__gopurs_eta_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, __eta_0_4_box gopurs_runtime.Value, __eta_1_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(_dollar_clause0_0_box.IntVal, __eta_0_4_box, __eta_1_5_box.IntVal))
	})
}

func Get_Main_repeatApply() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_6_box gopurs_runtime.Value, __eta_0_7_box gopurs_runtime.Value, __eta_1_8_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatApply(_dollar_clause0_6_box.IntVal, __eta_0_7_box, __eta_1_8_box.IntVal))
	})
}

//go:noinline
func Get_Main_composeRepeats() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(leftCount_0_box gopurs_runtime.Value, rightCount_1_box gopurs_runtime.Value, step_4_box gopurs_runtime.Value, seed_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_composeRepeats(leftCount_0_box.IntVal, rightCount_1_box.IntVal, func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}(step_4_box), seed_5_box.IntVal))
	})
}

func Get_Main_checkRepeat() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(count_0_box gopurs_runtime.Value, step_1_box gopurs_runtime.Value, seed_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkRepeat(count_0_box.IntVal, step_1_box.IntVal, seed_2_box.IntVal)
	})
}

func Get_Main_squarePlusOne() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_squarePlusOne(value_0_box.IntVal))
	})
}

func Get_Main_checkPartialApplications() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkPartialApplications(count_0_box.IntVal)
	})
}

func Get_Main_repeatEffects__gopurs_eta_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, __eta_0_6_box gopurs_runtime.Value, __eta_1_7_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatEffects__gopurs_eta_0(_dollar_clause0_0_box.IntVal, __eta_0_6_box, __eta_1_7_box.IntVal)
	})
}

func Get_Main_repeatEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_8_box gopurs_runtime.Value, __eta_0_9_box gopurs_runtime.Value, __eta_1_10_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatEffects(_dollar_clause0_8_box.IntVal, __eta_0_9_box, __eta_1_10_box.IntVal)
	})
}

func Get_Main_checkEffectOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkEffectOrder(count_0_box.IntVal)
	})
}

func Get_Main_checkArities() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkArities(count_0_box.IntVal)
	})
}

func Get_Main_makeRecursiveBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeRecursiveBoundary(count_0_box.IntVal, a_2_box.IntVal)
	})
}

func Get_Main_checkBoundaries() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkBoundaries(count_0_box.IntVal)
	})
}

func Get_Main_checkEffectBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkEffectBoundary(count_0_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		depthRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(5)))
		seedRef_2_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(7)))
		stepRef_3_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-3)))
		refRd_st_4 := gopurs_runtime.AsEffectRef(depthRef_1_0)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		depth_4_3 := refRd_val_4
		refRd_st_6 := gopurs_runtime.AsEffectRef(seedRef_2_1)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		seed_5_5 := refRd_val_6
		refRd_st_8 := gopurs_runtime.AsEffectRef(stepRef_3_2)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		step_6_7 := refRd_val_8
		_unused27_7_9 := Exec_Main_checkRepeat(int64(0), step_6_7.IntVal, seed_5_5.IntVal)
		_ = _unused27_7_9
		_unused31_8_10 := Exec_Main_checkRepeat(int64(1), step_6_7.IntVal, seed_5_5.IntVal)
		_ = _unused31_8_10
		_unused35_9_11 := Exec_Main_checkRepeat(int64(2), step_6_7.IntVal, seed_5_5.IntVal)
		_ = _unused35_9_11
		_unused39_10_12 := Exec_Main_checkRepeat(depth_4_3.IntVal, step_6_7.IntVal, seed_5_5.IntVal)
		_ = _unused39_10_12
		_unused43_11_13 := Exec_Main_checkRepeat(depth_4_3.IntVal, int64(0), seed_5_5.IntVal)
		_ = _unused43_11_13
		_unused47_12_14 := Exec_Main_checkRepeat(depth_4_3.IntVal, int64(2), int64(0))
		_ = _unused47_12_14
		_unused51_13_15 := Exec_Main_checkRepeat(int64(3), int64(2), int64(-4))
		_ = _unused51_13_15
		__local_var_14_16 := gopurs_runtime.IntAdd(seed_5_5.IntVal, gopurs_runtime.IntMul(gopurs_runtime.IntAdd(depth_4_3.IntVal, int64(2)), step_6_7.IntVal))
		__local_var_15_17 := Call_Main_composeRepeats(depth_4_3.IntVal, int64(2), func(value_15 int64) int64 {
			return gopurs_runtime.IntAdd(value_15, step_6_7.IntVal)
		}, seed_5_5.IntVal)
		message_16_18 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_14_16), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_15_17))
		result_17_19 := (__local_var_15_17) == (__local_var_14_16)
		_ = result_17_19
		__local_var_18_20 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_18))
		_ = __local_var_18_20
		var __t23 gopurs_runtime.Value
		if (result_17_19) != (true) {
			__t23 = gopurs_runtime.Apply(__local_var_18_20, gopurs_runtime.Value{})
		} else {
			__t23 = Get_Data_Unit_unit()
		}
		_unused21_19_22 := __t23
		_ = _unused21_19_22
		__ffi_effect_arg_25 := message_16_18
		__ffi_effect_arg_26 := result_17_19
		_unused60_19_21 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_25, __ffi_effect_arg_26)
		_ = _unused60_19_21
		__local_var_20_27 := Call_Main_composeRepeats(int64(0), int64(0), func(value_20 int64) int64 {
			return gopurs_runtime.IntAdd(value_20, step_6_7.IntVal)
		}, seed_5_5.IntVal)
		message_21_28 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_20_27))
		result_22_29 := (__local_var_20_27) == (seed_5_5.IntVal)
		_ = result_22_29
		__local_var_23_30 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_28))
		_ = __local_var_23_30
		var __t33 gopurs_runtime.Value
		if (result_22_29) != (true) {
			__t33 = gopurs_runtime.Apply(__local_var_23_30, gopurs_runtime.Value{})
		} else {
			__t33 = Get_Data_Unit_unit()
		}
		_unused21_24_32 := __t33
		_ = _unused21_24_32
		__ffi_effect_arg_35 := message_21_28
		__ffi_effect_arg_36 := result_22_29
		_unused66_24_31 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_35, __ffi_effect_arg_36)
		_ = _unused66_24_31
		smallDepthRef_25_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		refRd_st_39 := gopurs_runtime.AsEffectRef(smallDepthRef_25_37)
		refRd_st_39.Mu.Lock()
		refRd_val_39 := refRd_st_39.Val
		refRd_st_39.Mu.Unlock()
		smallDepth_26_38 := refRd_val_39
		_unused78_27_40 := Exec_Main_checkPartialApplications(smallDepth_26_38.IntVal)
		_ = _unused78_27_40
		_unused82_28_41 := Exec_Main_checkEffectOrder(smallDepth_26_38.IntVal)
		_ = _unused82_28_41
		_unused86_29_42 := Exec_Main_checkArities(smallDepth_26_38.IntVal)
		_ = _unused86_29_42
		_unused90_30_43 := Exec_Main_checkBoundaries(smallDepth_26_38.IntVal)
		_ = _unused90_30_43
		_unused94_31_44 := Exec_Main_checkEffectBoundary(smallDepth_26_38.IntVal)
		_ = _unused94_31_44
		__ffi_effect_arg_46 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_46)
	})
}

func Call_Main_repeatApply__gopurs_counted_function_0(remaining_0_loop int64, callback_1_loop gopurs_runtime.Value, result_2_loop int64) int64 {
	if (remaining_0_loop) >= (int64(0)) {
		return gopurs_runtime.CountedIntApply(remaining_0_loop, callback_1_loop, result_2_loop)
	}
	if (remaining_0_loop) == (int64(int32(remaining_0_loop))) {
		remaining_0_loop := int32(remaining_0_loop)
	repeatApply__gopurs_counted_function_0__i32:
		for {
			if false {
				continue repeatApply__gopurs_counted_function_0__i32
			}
			remaining_0 := remaining_0_loop
			_ = remaining_0
			var callback_1 gopurs_runtime.Value = callback_1_loop
			_ = callback_1
			var result_2 int64 = result_2_loop
			_ = result_2
			{
				if (remaining_0) == (int32(0)) {
					return result_2
				}
			}
			{
				remaining_0_loop = (remaining_0) - (int32(1))
				callback_1_loop = callback_1
				result_2_loop = gopurs_runtime.Apply(callback_1, gopurs_runtime.Int(result_2)).IntVal
				continue repeatApply__gopurs_counted_function_0__i32
			}
		}
	} else {
	repeatApply__gopurs_counted_function_0:
		for {
			if false {
				continue repeatApply__gopurs_counted_function_0
			}
			var remaining_0 int64 = remaining_0_loop
			_ = remaining_0
			var callback_1 gopurs_runtime.Value = callback_1_loop
			_ = callback_1
			var result_2 int64 = result_2_loop
			_ = result_2
			{
				if (remaining_0) == (int64(0)) {
					return result_2
				}
			}
			{
				remaining_0_loop = gopurs_runtime.IntSub(remaining_0, int64(1))
				callback_1_loop = callback_1
				result_2_loop = gopurs_runtime.Apply(callback_1, gopurs_runtime.Int(result_2)).IntVal
				continue repeatApply__gopurs_counted_function_0
			}
		}
	}
}

func Call_Main_repeatApply__gopurs_eta_0(_dollar_clause0_0 int64, __eta_0_4 gopurs_runtime.Value, __eta_1_5 int64) int64 {
	{
		if (_dollar_clause0_0) >= (int64(0)) {
			return Call_Main_repeatApply__gopurs_counted_function_0(_dollar_clause0_0, __eta_0_4, __eta_1_5)
		}
	}
	{
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return __eta_1_5
			}
		}
		{
			__pfn_0_0 := gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			return gopurs_runtime.Apply(__eta_0_4, gopurs_runtime.Int(Call_Main_repeatApply(__pfn_0_0, __eta_0_4, __eta_1_5))).IntVal
		}
	}
}

func Call_Main_repeatApply(_dollar_clause0_6 int64, __eta_0_7 gopurs_runtime.Value, __eta_1_8 int64) int64 {
	return Call_Main_repeatApply__gopurs_eta_0(_dollar_clause0_6, __eta_0_7, __eta_1_8)
}

func Call_Main_composeRepeats(leftCount_0 int64, rightCount_1 int64, step_4 func(int64) int64, seed_5 int64) int64 {
	return Call_Main_repeatApply__gopurs_eta_0(leftCount_0, func(nativeFn func(int64) int64) gopurs_runtime.Value {
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(nativeFn(boxFnArg0.IntVal))
		}), nativeFn)
	}(step_4), Call_Main_repeatApply__gopurs_eta_0(rightCount_1, func(nativeFn func(int64) int64) gopurs_runtime.Value {
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(nativeFn(boxFnArg0.IntVal))
		}), nativeFn)
	}(step_4), seed_5))
}

func Exec_Main_checkRepeat(count_0 int64, step_1 int64, seed_2 int64) gopurs_runtime.Value {
	__local_var_3_0 := gopurs_runtime.IntAdd(seed_2, gopurs_runtime.IntMul(count_0, step_1))
	__local_var_4_1 := Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(step_1), seed_2)
	message_5_2 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_0), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_1))
	result_6_3 := (__local_var_4_1) == (__local_var_3_0)
	_ = result_6_3
	__local_var_7_4 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_2))
	_ = __local_var_7_4
	var __t6 gopurs_runtime.Value
	if (result_6_3) != (true) {
		__t6 = gopurs_runtime.Apply(__local_var_7_4, gopurs_runtime.Value{})
	} else {
		__t6 = Get_Data_Unit_unit()
	}
	_unused21_9_5 := __t6
	_ = _unused21_9_5
	__ffi_effect_arg_8 := message_5_2
	__ffi_effect_arg_9 := result_6_3
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_9)
}

func Call_Main_checkRepeat(count_0 int64, step_1 int64, seed_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkRepeat(count_0, step_1, seed_2)
	})
}

func Call_Main_squarePlusOne(value_0 int64) int64 {
	return gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_0, value_0), int64(1))
}

func Exec_Main_checkPartialApplications(count_0 int64) gopurs_runtime.Value {
	__local_var_1_0 := Call_Main_repeatApply__gopurs_eta_0(count_0, Get_Main_squarePlusOne(), int64(1))
	message_2_1 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_1_0))
	result_3_2 := (__local_var_1_0) == (int64(26))
	_ = result_3_2
	__local_var_4_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_2_1))
	_ = __local_var_4_3
	var __t5 gopurs_runtime.Value
	if (result_3_2) != (true) {
		__t5 = __local_var_4_3
	} else {
		__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		})
	}
	__local_var_5_4 := __t5
	_unused21_6_7 := gopurs_runtime.Apply(__local_var_5_4, gopurs_runtime.Value{})
	_ = _unused21_6_7
	__ffi_effect_arg_9 := message_2_1
	__ffi_effect_arg_10 := result_3_2
	_unused4_6_6 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_10)
	_ = _unused4_6_6
	__local_var_7_11 := Call_Main_repeatApply__gopurs_eta_0(count_0, Get_Main_squarePlusOne(), int64(2))
	message_8_12 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(677)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_7_11))
	result_9_13 := (__local_var_7_11) == (int64(677))
	_ = result_9_13
	__local_var_10_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_12))
	_ = __local_var_10_14
	var __t17 gopurs_runtime.Value
	if (result_9_13) != (true) {
		__t17 = gopurs_runtime.Apply(__local_var_10_14, gopurs_runtime.Value{})
	} else {
		__t17 = Get_Data_Unit_unit()
	}
	_unused21_11_16 := __t17
	_ = _unused21_11_16
	__ffi_effect_arg_19 := message_8_12
	__ffi_effect_arg_20 := result_9_13
	_unused9_11_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
	_ = _unused9_11_15
	partialRef_12_21 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_repeatApply(), gopurs_runtime.Int(count_0), Get_Main_squarePlusOne()))
	refRd_st_23 := gopurs_runtime.AsEffectRef(partialRef_12_21)
	refRd_st_23.Mu.Lock()
	refRd_val_23 := refRd_st_23.Val
	refRd_st_23.Mu.Unlock()
	partial_13_22 := refRd_val_23
	__local_var_14_24 := gopurs_runtime.Apply(partial_13_22, gopurs_runtime.Int(int64(1))).IntVal
	message_15_25 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_14_24))
	result_16_26 := (__local_var_14_24) == (int64(26))
	_ = result_16_26
	__local_var_17_27 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_25))
	_ = __local_var_17_27
	var __t30 gopurs_runtime.Value
	if (result_16_26) != (true) {
		__t30 = gopurs_runtime.Apply(__local_var_17_27, gopurs_runtime.Value{})
	} else {
		__t30 = Get_Data_Unit_unit()
	}
	_unused21_18_29 := __t30
	_ = _unused21_18_29
	__ffi_effect_arg_32 := message_15_25
	__ffi_effect_arg_33 := result_16_26
	_unused22_18_28 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_32, __ffi_effect_arg_33)
	_ = _unused22_18_28
	__local_var_19_34 := gopurs_runtime.Apply(partial_13_22, gopurs_runtime.Int(int64(2))).IntVal
	message_20_35 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(677)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_19_34))
	result_21_36 := (__local_var_19_34) == (int64(677))
	_ = result_21_36
	__local_var_22_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_35))
	_ = __local_var_22_37
	var __t40 gopurs_runtime.Value
	if (result_21_36) != (true) {
		__t40 = gopurs_runtime.Apply(__local_var_22_37, gopurs_runtime.Value{})
	} else {
		__t40 = Get_Data_Unit_unit()
	}
	_unused21_23_39 := __t40
	_ = _unused21_23_39
	__ffi_effect_arg_42 := message_20_35
	__ffi_effect_arg_43 := result_21_36
	_unused27_23_38 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_42, __ffi_effect_arg_43)
	_ = _unused27_23_38
	__local_var_24_44 := gopurs_runtime.Apply(partial_13_22, gopurs_runtime.Int(int64(0))).IntVal
	message_25_45 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(5)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_24_44))
	result_26_46 := (__local_var_24_44) == (int64(5))
	_ = result_26_46
	__local_var_27_47 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_45))
	_ = __local_var_27_47
	var __t49 gopurs_runtime.Value
	if (result_26_46) != (true) {
		__t49 = gopurs_runtime.Apply(__local_var_27_47, gopurs_runtime.Value{})
	} else {
		__t49 = Get_Data_Unit_unit()
	}
	_unused21_28_48 := __t49
	_ = _unused21_28_48
	__ffi_effect_arg_51 := message_25_45
	__ffi_effect_arg_52 := result_26_46
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_51, __ffi_effect_arg_52)
}

func Call_Main_checkPartialApplications(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.FuncCapInt(Cap1_Main_0, count_0)
}

func Exec_Main_repeatEffects__gopurs_eta_0(_dollar_clause0_0 int64, __eta_0_6 gopurs_runtime.Value, __eta_1_7 int64) int64 {
	{
		if (_dollar_clause0_0) == (int64(0)) {
			return __eta_1_7
		}
	}
	{
		__pfn_0_0 := gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
		__local_var_4_1 := Call_Main_repeatEffects(__pfn_0_0, __eta_0_6, __eta_1_7)
		__local_var_5_2 := gopurs_runtime.Apply(__local_var_4_1, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_0_6, __local_var_5_2, gopurs_runtime.Value{}).IntVal
	}
}

func Call_Main_repeatEffects__gopurs_eta_0(_dollar_clause0_0 int64, __eta_0_6 gopurs_runtime.Value, __eta_1_7 int64) gopurs_runtime.Value {
	{
		if (_dollar_clause0_0) == (int64(0)) {
			return gopurs_runtime.FuncCapInt(Cap1_Main_1, __eta_1_7)
		}
	}
	{
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__pfn_0_0 := gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			__local_var_4_1 := Call_Main_repeatEffects(__pfn_0_0, __eta_0_6, __eta_1_7)
			__local_var_5_2 := gopurs_runtime.Apply(__local_var_4_1, gopurs_runtime.Value{})
			return gopurs_runtime.Apply2(__eta_0_6, __local_var_5_2, gopurs_runtime.Value{})
		})
	}
}

func Call_Main_repeatEffects(_dollar_clause0_8 int64, __eta_0_9 gopurs_runtime.Value, __eta_1_10 int64) gopurs_runtime.Value {
	return Call_Main_repeatEffects__gopurs_eta_0(_dollar_clause0_8, __eta_0_9, __eta_1_10)
}

func Exec_Main_checkEffectOrder(count_0 int64) gopurs_runtime.Value {
	trace_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StrWithCodeUnits("", 0))
	step_3_1 := gopurs_runtime.Func(func(value_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
		value_3 := value_3_loop_val.IntVal
		_ = value_3
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			refMod_ref_3 := trace_2_0
			refMod_st_3 := gopurs_runtime.AsEffectRef(refMod_ref_3)
			refMod_st_3.Mu.Lock()
			refMod_cur_3 := refMod_st_3.Val
			refMod_st_3.Val = gopurs_runtime.Str(gopurs_runtime.ConcatString3(refMod_cur_3.StrVal(), Data_Show_ShowIntImpl(value_3), ","))
			refMod_val_3 := gopurs_runtime.Value{}
			_ = refMod_val_3
			refMod_st_3.Mu.Unlock()
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_3, value_3), int64(1)))
		})
	})
	_ = step_3_1
	saturated_4_4 := Exec_Main_repeatEffects__gopurs_eta_0(count_0, step_3_1, int64(1))
	refRd_st_6 := gopurs_runtime.AsEffectRef(trace_2_0)
	refRd_st_6.Mu.Lock()
	refRd_val_6 := refRd_st_6.Val
	refRd_st_6.Mu.Unlock()
	saturatedTrace_5_5 := refRd_val_6
	_ = saturatedTrace_5_5
	message_6_7 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(saturated_4_4))
	result_7_8 := (saturated_4_4) == (int64(26))
	_ = result_7_8
	__local_var_8_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_7))
	_ = __local_var_8_9
	var __t12 gopurs_runtime.Value
	if (result_7_8) != (true) {
		__t12 = gopurs_runtime.Apply(__local_var_8_9, gopurs_runtime.Value{})
	} else {
		__t12 = Get_Data_Unit_unit()
	}
	_unused21_9_11 := __t12
	_ = _unused21_9_11
	__ffi_effect_arg_14 := message_6_7
	__ffi_effect_arg_15 := result_7_8
	_unused27_9_10 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
	_ = _unused27_9_10
	message_10_16 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("1,2,5,"), "\x0aActual:   ", Data_Show_ShowStringImpl(saturatedTrace_5_5.StrVal()))
	result_11_17 := (saturatedTrace_5_5.StrVal()) == ("1,2,5,")
	_ = result_11_17
	__local_var_12_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_16))
	_ = __local_var_12_18
	var __t21 gopurs_runtime.Value
	if (result_11_17) != (true) {
		__t21 = gopurs_runtime.Apply(__local_var_12_18, gopurs_runtime.Value{})
	} else {
		__t21 = Get_Data_Unit_unit()
	}
	_unused21_13_20 := __t21
	_ = _unused21_13_20
	__ffi_effect_arg_23 := message_10_16
	__ffi_effect_arg_24 := result_11_17
	_unused32_13_19 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_23, __ffi_effect_arg_24)
	_ = _unused32_13_19
	refWr_st_26 := gopurs_runtime.AsEffectRef(trace_2_0)
	refWr_st_26.Mu.Lock()
	refWr_st_26.Val = gopurs_runtime.StrWithCodeUnits("", 0)
	refWr_st_26.Mu.Unlock()
	partialRef_15_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_repeatEffects(), gopurs_runtime.Int(count_0), step_3_1))
	refRd_st_29 := gopurs_runtime.AsEffectRef(partialRef_15_27)
	refRd_st_29.Mu.Lock()
	refRd_val_29 := refRd_st_29.Val
	refRd_st_29.Mu.Unlock()
	partial_16_28 := refRd_val_29
	_ = partial_16_28
	refRd_st_31 := gopurs_runtime.AsEffectRef(trace_2_0)
	refRd_st_31.Mu.Lock()
	refRd_val_31 := refRd_st_31.Val
	refRd_st_31.Mu.Unlock()
	before_17_30 := refRd_val_31
	message_18_32 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(""), "\x0aActual:   ", Data_Show_ShowStringImpl(before_17_30.StrVal()))
	result_19_33 := (before_17_30.StrVal()) == ("")
	_ = result_19_33
	__local_var_20_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_32))
	_ = __local_var_20_34
	var __t37 gopurs_runtime.Value
	if (result_19_33) != (true) {
		__t37 = gopurs_runtime.Apply(__local_var_20_34, gopurs_runtime.Value{})
	} else {
		__t37 = Get_Data_Unit_unit()
	}
	_unused21_21_36 := __t37
	_ = _unused21_21_36
	__ffi_effect_arg_39 := message_18_32
	__ffi_effect_arg_40 := result_19_33
	_unused54_21_35 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_39, __ffi_effect_arg_40)
	_ = _unused54_21_35
	pendingRef_22_41 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(partial_16_28, gopurs_runtime.Int(int64(1))))
	refRd_st_43 := gopurs_runtime.AsEffectRef(pendingRef_22_41)
	refRd_st_43.Mu.Lock()
	refRd_val_43 := refRd_st_43.Val
	refRd_st_43.Mu.Unlock()
	pending_23_42 := refRd_val_43
	_ = pending_23_42
	refRd_st_45 := gopurs_runtime.AsEffectRef(trace_2_0)
	refRd_st_45.Mu.Lock()
	refRd_val_45 := refRd_st_45.Val
	refRd_st_45.Mu.Unlock()
	beforeRun_24_44 := refRd_val_45
	message_25_46 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(""), "\x0aActual:   ", Data_Show_ShowStringImpl(beforeRun_24_44.StrVal()))
	result_26_47 := (beforeRun_24_44.StrVal()) == ("")
	_ = result_26_47
	__local_var_27_48 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_46))
	_ = __local_var_27_48
	var __t51 gopurs_runtime.Value
	if (result_26_47) != (true) {
		__t51 = gopurs_runtime.Apply(__local_var_27_48, gopurs_runtime.Value{})
	} else {
		__t51 = Get_Data_Unit_unit()
	}
	_unused21_28_50 := __t51
	_ = _unused21_28_50
	__ffi_effect_arg_53 := message_25_46
	__ffi_effect_arg_54 := result_26_47
	_unused71_28_49 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_53, __ffi_effect_arg_54)
	_ = _unused71_28_49
	first_29_55 := gopurs_runtime.Apply(pending_23_42, gopurs_runtime.Value{})
	refRd_st_57 := gopurs_runtime.AsEffectRef(trace_2_0)
	refRd_st_57.Mu.Lock()
	refRd_val_57 := refRd_st_57.Val
	refRd_st_57.Mu.Unlock()
	firstTrace_30_56 := refRd_val_57
	_ = firstTrace_30_56
	message_31_58 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_29_55.IntVal))
	result_32_59 := (first_29_55.IntVal) == (int64(26))
	_ = result_32_59
	__local_var_33_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_58))
	_ = __local_var_33_60
	var __t63 gopurs_runtime.Value
	if (result_32_59) != (true) {
		__t63 = gopurs_runtime.Apply(__local_var_33_60, gopurs_runtime.Value{})
	} else {
		__t63 = Get_Data_Unit_unit()
	}
	_unused21_34_62 := __t63
	_ = _unused21_34_62
	__ffi_effect_arg_65 := message_31_58
	__ffi_effect_arg_66 := result_32_59
	_unused83_34_61 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_65, __ffi_effect_arg_66)
	_ = _unused83_34_61
	message_35_67 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("1,2,5,"), "\x0aActual:   ", Data_Show_ShowStringImpl(firstTrace_30_56.StrVal()))
	result_36_68 := (firstTrace_30_56.StrVal()) == ("1,2,5,")
	_ = result_36_68
	__local_var_37_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_67))
	_ = __local_var_37_69
	var __t72 gopurs_runtime.Value
	if (result_36_68) != (true) {
		__t72 = gopurs_runtime.Apply(__local_var_37_69, gopurs_runtime.Value{})
	} else {
		__t72 = Get_Data_Unit_unit()
	}
	_unused21_38_71 := __t72
	_ = _unused21_38_71
	__ffi_effect_arg_74 := message_35_67
	__ffi_effect_arg_75 := result_36_68
	_unused88_38_70 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_74, __ffi_effect_arg_75)
	_ = _unused88_38_70
	second_39_76 := gopurs_runtime.Apply2(partial_16_28, gopurs_runtime.Int(int64(2)), gopurs_runtime.Value{})
	refRd_st_78 := gopurs_runtime.AsEffectRef(trace_2_0)
	refRd_st_78.Mu.Lock()
	refRd_val_78 := refRd_st_78.Val
	refRd_st_78.Mu.Unlock()
	secondTrace_40_77 := refRd_val_78
	_ = secondTrace_40_77
	message_41_79 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(677)), "\x0aActual:   ", Data_Show_ShowIntImpl(second_39_76.IntVal))
	result_42_80 := (second_39_76.IntVal) == (int64(677))
	_ = result_42_80
	__local_var_43_81 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_79))
	_ = __local_var_43_81
	var __t84 gopurs_runtime.Value
	if (result_42_80) != (true) {
		__t84 = gopurs_runtime.Apply(__local_var_43_81, gopurs_runtime.Value{})
	} else {
		__t84 = Get_Data_Unit_unit()
	}
	_unused21_44_83 := __t84
	_ = _unused21_44_83
	__ffi_effect_arg_86 := message_41_79
	__ffi_effect_arg_87 := result_42_80
	_unused100_44_82 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_86, __ffi_effect_arg_87)
	_ = _unused100_44_82
	message_45_88 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("1,2,5,2,5,26,"), "\x0aActual:   ", Data_Show_ShowStringImpl(secondTrace_40_77.StrVal()))
	result_46_89 := (secondTrace_40_77.StrVal()) == ("1,2,5,2,5,26,")
	_ = result_46_89
	__local_var_47_90 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_88))
	_ = __local_var_47_90
	var __t92 gopurs_runtime.Value
	if (result_46_89) != (true) {
		__t92 = gopurs_runtime.Apply(__local_var_47_90, gopurs_runtime.Value{})
	} else {
		__t92 = Get_Data_Unit_unit()
	}
	_unused21_48_91 := __t92
	_ = _unused21_48_91
	__ffi_effect_arg_94 := message_45_88
	__ffi_effect_arg_95 := result_46_89
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_94, __ffi_effect_arg_95)
}

func Call_Main_checkEffectOrder(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.FuncCapInt(Cap1_Main_2, count_0)
}

func Exec_Main_checkArities(count_0 int64) gopurs_runtime.Value {
	threeRef_3_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func3(func(a_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value, c_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), int64(((int32(a_2.IntVal))+(int32(gopurs_runtime.IntMulGuardedRight(int64(10), b_3.IntVal, (int64(1))<<(49)))))+(int32(gopurs_runtime.IntMulGuardedRight(int64(100), c_4.IntVal, (int64(1))<<(46)))))))
	}))
	refRd_st_2 := gopurs_runtime.AsEffectRef(threeRef_3_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	three_4_1 := refRd_val_2
	__local_var_5_3 := gopurs_runtime.IntAdd(count_0, int64(321))
	__local_var_6_4 := gopurs_runtime.Apply3(three_4_1, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))).IntVal
	message_7_5 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_5_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_4))
	result_8_6 := (__local_var_6_4) == (__local_var_5_3)
	_ = result_8_6
	__local_var_9_7 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_5))
	_ = __local_var_9_7
	var __t10 gopurs_runtime.Value
	if (result_8_6) != (true) {
		__t10 = gopurs_runtime.Apply(__local_var_9_7, gopurs_runtime.Value{})
	} else {
		__t10 = Get_Data_Unit_unit()
	}
	_unused21_10_9 := __t10
	_ = _unused21_10_9
	__ffi_effect_arg_12 := message_7_5
	__ffi_effect_arg_13 := result_8_6
	_unused13_10_8 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_12, __ffi_effect_arg_13)
	_ = _unused13_10_8
	threePartialRef_11_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(three_4_1, gopurs_runtime.Int(int64(4))))
	refRd_st_16 := gopurs_runtime.AsEffectRef(threePartialRef_11_14)
	refRd_st_16.Mu.Lock()
	refRd_val_16 := refRd_st_16.Val
	refRd_st_16.Mu.Unlock()
	threePartial_12_15 := refRd_val_16
	__local_var_13_17 := gopurs_runtime.IntAdd(count_0, int64(654))
	__local_var_14_18 := gopurs_runtime.Apply2(threePartial_12_15, gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal
	message_15_19 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_13_17), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_14_18))
	result_16_20 := (__local_var_14_18) == (__local_var_13_17)
	_ = result_16_20
	__local_var_17_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_19))
	_ = __local_var_17_21
	var __t24 gopurs_runtime.Value
	if (result_16_20) != (true) {
		__t24 = gopurs_runtime.Apply(__local_var_17_21, gopurs_runtime.Value{})
	} else {
		__t24 = Get_Data_Unit_unit()
	}
	_unused21_18_23 := __t24
	_ = _unused21_18_23
	__ffi_effect_arg_26 := message_15_19
	__ffi_effect_arg_27 := result_16_20
	_unused27_18_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
	_ = _unused27_18_22
	__local_var_19_28 := gopurs_runtime.IntAdd(count_0, int64(34))
	__local_var_20_29 := gopurs_runtime.Apply2(threePartial_12_15, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(0))).IntVal
	message_21_30 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_19_28), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_20_29))
	result_22_31 := (__local_var_20_29) == (__local_var_19_28)
	_ = result_22_31
	__local_var_23_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_30))
	_ = __local_var_23_32
	var __t35 gopurs_runtime.Value
	if (result_22_31) != (true) {
		__t35 = gopurs_runtime.Apply(__local_var_23_32, gopurs_runtime.Value{})
	} else {
		__t35 = Get_Data_Unit_unit()
	}
	_unused21_24_34 := __t35
	_ = _unused21_24_34
	__ffi_effect_arg_37 := message_21_30
	__ffi_effect_arg_38 := result_22_31
	_unused33_24_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
	_ = _unused33_24_33
	sixRef_26_39 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func5(func(a_26 gopurs_runtime.Value, b_27 gopurs_runtime.Value, c_28 gopurs_runtime.Value, d_29 gopurs_runtime.Value, e_30 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(f_31 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), int64((((((int32(a_26.IntVal))+(int32(gopurs_runtime.IntMulGuardedRight(int64(10), b_27.IntVal, (int64(1))<<(49)))))+(int32(gopurs_runtime.IntMulGuardedRight(int64(100), c_28.IntVal, (int64(1))<<(46)))))+(int32(gopurs_runtime.IntMulGuardedRight(int64(1000), d_29.IntVal, (int64(1))<<(43)))))+(int32(gopurs_runtime.IntMulGuardedRight(int64(10000), e_30.IntVal, (int64(1))<<(39)))))+(int32(gopurs_runtime.IntMulGuardedRight(int64(100000), f_31.IntVal, (int64(1))<<(36)))))))
		})
	}))
	refRd_st_41 := gopurs_runtime.AsEffectRef(sixRef_26_39)
	refRd_st_41.Mu.Lock()
	refRd_val_41 := refRd_st_41.Val
	refRd_st_41.Mu.Unlock()
	six_27_40 := refRd_val_41
	__local_var_28_42 := gopurs_runtime.IntAdd(count_0, int64(654321))
	__local_var_29_43 := gopurs_runtime.Apply6(six_27_40, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal
	message_30_44 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_28_42), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_29_43))
	result_31_45 := (__local_var_29_43) == (__local_var_28_42)
	_ = result_31_45
	__local_var_32_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_44))
	_ = __local_var_32_46
	var __t49 gopurs_runtime.Value
	if (result_31_45) != (true) {
		__t49 = gopurs_runtime.Apply(__local_var_32_46, gopurs_runtime.Value{})
	} else {
		__t49 = Get_Data_Unit_unit()
	}
	_unused21_33_48 := __t49
	_ = _unused21_33_48
	__ffi_effect_arg_51 := message_30_44
	__ffi_effect_arg_52 := result_31_45
	_unused47_33_47 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_51, __ffi_effect_arg_52)
	_ = _unused47_33_47
	twoRef_34_53 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(six_27_40, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))))
	refRd_st_55 := gopurs_runtime.AsEffectRef(twoRef_34_53)
	refRd_st_55.Mu.Lock()
	refRd_val_55 := refRd_st_55.Val
	refRd_st_55.Mu.Unlock()
	two_35_54 := refRd_val_55
	__local_var_36_56 := gopurs_runtime.IntAdd(count_0, int64(654321))
	__local_var_37_57 := gopurs_runtime.Apply4(two_35_54, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal
	message_38_58 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_36_56), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_37_57))
	result_39_59 := (__local_var_37_57) == (__local_var_36_56)
	_ = result_39_59
	__local_var_40_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_58))
	_ = __local_var_40_60
	var __t63 gopurs_runtime.Value
	if (result_39_59) != (true) {
		__t63 = gopurs_runtime.Apply(__local_var_40_60, gopurs_runtime.Value{})
	} else {
		__t63 = Get_Data_Unit_unit()
	}
	_unused21_41_62 := __t63
	_ = _unused21_41_62
	__ffi_effect_arg_65 := message_38_58
	__ffi_effect_arg_66 := result_39_59
	_unused61_41_61 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_65, __ffi_effect_arg_66)
	_ = _unused61_41_61
	__local_var_42_67 := gopurs_runtime.IntAdd(count_0, int64(345621))
	__local_var_43_68 := gopurs_runtime.Apply4(two_35_54, gopurs_runtime.Int(int64(6)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(3))).IntVal
	message_44_69 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_42_67), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_43_68))
	result_45_70 := (__local_var_43_68) == (__local_var_42_67)
	_ = result_45_70
	__local_var_46_71 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_69))
	_ = __local_var_46_71
	var __t74 gopurs_runtime.Value
	if (result_45_70) != (true) {
		__t74 = gopurs_runtime.Apply(__local_var_46_71, gopurs_runtime.Value{})
	} else {
		__t74 = Get_Data_Unit_unit()
	}
	_unused21_47_73 := __t74
	_ = _unused21_47_73
	__ffi_effect_arg_76 := message_44_69
	__ffi_effect_arg_77 := result_45_70
	_unused67_47_72 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_76, __ffi_effect_arg_77)
	_ = _unused67_47_72
	fiveRef_48_78 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply5(six_27_40, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5))))
	refRd_st_80 := gopurs_runtime.AsEffectRef(fiveRef_48_78)
	refRd_st_80.Mu.Lock()
	refRd_val_80 := refRd_st_80.Val
	refRd_st_80.Mu.Unlock()
	five_49_79 := refRd_val_80
	__local_var_50_81 := gopurs_runtime.IntAdd(count_0, int64(654321))
	__local_var_51_82 := gopurs_runtime.Apply(five_49_79, gopurs_runtime.Int(int64(6))).IntVal
	message_52_83 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_50_81), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_51_82))
	result_53_84 := (__local_var_51_82) == (__local_var_50_81)
	_ = result_53_84
	__local_var_54_85 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_83))
	_ = __local_var_54_85
	var __t88 gopurs_runtime.Value
	if (result_53_84) != (true) {
		__t88 = gopurs_runtime.Apply(__local_var_54_85, gopurs_runtime.Value{})
	} else {
		__t88 = Get_Data_Unit_unit()
	}
	_unused21_55_87 := __t88
	_ = _unused21_55_87
	__ffi_effect_arg_90 := message_52_83
	__ffi_effect_arg_91 := result_53_84
	_unused81_55_86 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_90, __ffi_effect_arg_91)
	_ = _unused81_55_86
	__local_var_56_92 := gopurs_runtime.IntAdd(count_0, int64(954321))
	__local_var_57_93 := gopurs_runtime.Apply(five_49_79, gopurs_runtime.Int(int64(9))).IntVal
	message_58_94 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_56_92), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_57_93))
	result_59_95 := (__local_var_57_93) == (__local_var_56_92)
	_ = result_59_95
	__local_var_60_96 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_94))
	_ = __local_var_60_96
	var __t98 gopurs_runtime.Value
	if (result_59_95) != (true) {
		__t98 = gopurs_runtime.Apply(__local_var_60_96, gopurs_runtime.Value{})
	} else {
		__t98 = Get_Data_Unit_unit()
	}
	_unused21_61_97 := __t98
	_ = _unused21_61_97
	__ffi_effect_arg_100 := message_58_94
	__ffi_effect_arg_101 := result_59_95
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_100, __ffi_effect_arg_101)
}

func Call_Main_checkArities(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.FuncCapInt(Cap1_Main_3, count_0)
}

func Call_Main___gopurs_localrec_1(__cap_0 int64, __cap_1 int64, n_4 int64) int64 {
	{
		if (n_4) == (int64(0)) {
			return Call_Main_repeatApply__gopurs_eta_0(__cap_1, gopurs_runtime.IntAddFunc(int64(1)), __cap_0)
		}
	}
	{
		return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_1(__cap_0, __cap_1, gopurs_runtime.IntSub(n_4, int64(1))), int64(1))
	}
}

func Call_Main_makeRecursiveBoundary(count_0 int64, a_2 int64) gopurs_runtime.Value {
	__native_fn_2 := func(b_4 int64) int64 {
		return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_1(a_2, count_0, b_4), Call_Main___gopurs_localrec_1(a_2, count_0, gopurs_runtime.IntAdd(b_4, int64(1))))
	}
	return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(__native_fn_2(b_4.IntVal))
	}), __native_fn_2)
}

func Exec_Main_checkBoundaries(count_0 int64) gopurs_runtime.Value {
	letRef_3_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.FuncCapInt(Cap1_Main_4, count_0))
	refRd_st_4 := gopurs_runtime.AsEffectRef(letRef_3_0)
	refRd_st_4.Mu.Lock()
	refRd_val_4 := refRd_st_4.Val
	refRd_st_4.Mu.Unlock()
	withLet_4_3 := refRd_val_4
	cachedRef_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(withLet_4_3, gopurs_runtime.Int(int64(1))))
	refRd_st_7 := gopurs_runtime.AsEffectRef(cachedRef_5_5)
	refRd_st_7.Mu.Lock()
	refRd_val_7 := refRd_st_7.Val
	refRd_st_7.Mu.Unlock()
	cached_6_6 := refRd_val_7
	__local_var_7_8 := gopurs_runtime.Apply(cached_6_6, gopurs_runtime.Int(int64(2))).IntVal
	message_8_9 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(54)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_7_8))
	result_9_10 := (__local_var_7_8) == (int64(54))
	_ = result_9_10
	__local_var_10_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_9))
	_ = __local_var_10_11
	var __t14 gopurs_runtime.Value
	if (result_9_10) != (true) {
		__t14 = gopurs_runtime.Apply(__local_var_10_11, gopurs_runtime.Value{})
	} else {
		__t14 = Get_Data_Unit_unit()
	}
	_unused21_11_13 := __t14
	_ = _unused21_11_13
	__ffi_effect_arg_16 := message_8_9
	__ffi_effect_arg_17 := result_9_10
	_unused20_11_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
	_ = _unused20_11_12
	__local_var_12_18 := gopurs_runtime.Apply(cached_6_6, gopurs_runtime.Int(int64(7))).IntVal
	message_13_19 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(59)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_12_18))
	result_14_20 := (__local_var_12_18) == (int64(59))
	_ = result_14_20
	__local_var_15_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_19))
	_ = __local_var_15_21
	var __t24 gopurs_runtime.Value
	if (result_14_20) != (true) {
		__t24 = gopurs_runtime.Apply(__local_var_15_21, gopurs_runtime.Value{})
	} else {
		__t24 = Get_Data_Unit_unit()
	}
	_unused21_16_23 := __t24
	_ = _unused21_16_23
	__ffi_effect_arg_26 := message_13_19
	__ffi_effect_arg_27 := result_14_20
	_unused25_16_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
	_ = _unused25_16_22
	__local_var_17_28 := gopurs_runtime.Apply2(withLet_4_3, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(-1))).IntVal
	message_18_29 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1353)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_17_28))
	result_19_30 := (__local_var_17_28) == (int64(1353))
	_ = result_19_30
	__local_var_20_31 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_29))
	_ = __local_var_20_31
	var __t34 gopurs_runtime.Value
	if (result_19_30) != (true) {
		__t34 = gopurs_runtime.Apply(__local_var_20_31, gopurs_runtime.Value{})
	} else {
		__t34 = Get_Data_Unit_unit()
	}
	_unused21_21_33 := __t34
	_ = _unused21_21_33
	__ffi_effect_arg_36 := message_18_29
	__ffi_effect_arg_37 := result_19_30
	_unused30_21_32 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_36, __ffi_effect_arg_37)
	_ = _unused30_21_32
	branchRef_23_38 := gopurs_runtime.NewEffectRef(gopurs_runtime.FuncCapInt(Cap1_Main_5, count_0))
	refRd_st_43 := gopurs_runtime.AsEffectRef(branchRef_23_38)
	refRd_st_43.Mu.Lock()
	refRd_val_43 := refRd_st_43.Val
	refRd_st_43.Mu.Unlock()
	branch_24_42 := refRd_val_43
	negativeRef_25_44 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(branch_24_42, gopurs_runtime.Int(int64(-2))))
	refRd_st_46 := gopurs_runtime.AsEffectRef(negativeRef_25_44)
	refRd_st_46.Mu.Lock()
	refRd_val_46 := refRd_st_46.Val
	refRd_st_46.Mu.Unlock()
	negative_26_45 := refRd_val_46
	__local_var_27_47 := gopurs_runtime.Apply(negative_26_45, gopurs_runtime.Int(int64(5))).IntVal
	message_28_48 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-4)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_27_47))
	result_29_49 := (__local_var_27_47) == (int64(-4))
	_ = result_29_49
	__local_var_30_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_48))
	_ = __local_var_30_50
	var __t53 gopurs_runtime.Value
	if (result_29_49) != (true) {
		__t53 = gopurs_runtime.Apply(__local_var_30_50, gopurs_runtime.Value{})
	} else {
		__t53 = Get_Data_Unit_unit()
	}
	_unused21_31_52 := __t53
	_ = _unused21_31_52
	__ffi_effect_arg_55 := message_28_48
	__ffi_effect_arg_56 := result_29_49
	_unused51_31_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
	_ = _unused51_31_51
	__local_var_32_57 := gopurs_runtime.Apply(negative_26_45, gopurs_runtime.Int(int64(0))).IntVal
	message_33_58 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_32_57))
	result_34_59 := (__local_var_32_57) == (int64(1))
	_ = result_34_59
	__local_var_35_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_58))
	_ = __local_var_35_60
	var __t63 gopurs_runtime.Value
	if (result_34_59) != (true) {
		__t63 = gopurs_runtime.Apply(__local_var_35_60, gopurs_runtime.Value{})
	} else {
		__t63 = Get_Data_Unit_unit()
	}
	_unused21_36_62 := __t63
	_ = _unused21_36_62
	__ffi_effect_arg_65 := message_33_58
	__ffi_effect_arg_66 := result_34_59
	_unused56_36_61 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_65, __ffi_effect_arg_66)
	_ = _unused56_36_61
	__local_var_37_67 := gopurs_runtime.Apply2(branch_24_42, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(5))).IntVal
	message_38_68 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_37_67))
	result_39_69 := (__local_var_37_67) == (int64(15))
	_ = result_39_69
	__local_var_40_70 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_68))
	_ = __local_var_40_70
	var __t73 gopurs_runtime.Value
	if (result_39_69) != (true) {
		__t73 = gopurs_runtime.Apply(__local_var_40_70, gopurs_runtime.Value{})
	} else {
		__t73 = Get_Data_Unit_unit()
	}
	_unused21_41_72 := __t73
	_ = _unused21_41_72
	__ffi_effect_arg_75 := message_38_68
	__ffi_effect_arg_76 := result_39_69
	_unused61_41_71 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_75, __ffi_effect_arg_76)
	_ = _unused61_41_71
	recursiveRef_42_77 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeRecursiveBoundary(), gopurs_runtime.Int(count_0)))
	refRd_st_79 := gopurs_runtime.AsEffectRef(recursiveRef_42_77)
	refRd_st_79.Mu.Lock()
	refRd_val_79 := refRd_st_79.Val
	refRd_st_79.Mu.Unlock()
	recursive_43_78 := refRd_val_79
	visitRef_44_80 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(recursive_43_78, gopurs_runtime.Int(int64(7))))
	refRd_st_82 := gopurs_runtime.AsEffectRef(visitRef_44_80)
	refRd_st_82.Mu.Lock()
	refRd_val_82 := refRd_st_82.Val
	refRd_st_82.Mu.Unlock()
	visit_45_81 := refRd_val_82
	__local_var_46_83 := gopurs_runtime.Apply(visit_45_81, gopurs_runtime.Int(int64(2))).IntVal
	message_47_84 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(25)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_46_83))
	result_48_85 := (__local_var_46_83) == (int64(25))
	_ = result_48_85
	__local_var_49_86 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_84))
	_ = __local_var_49_86
	var __t89 gopurs_runtime.Value
	if (result_48_85) != (true) {
		__t89 = gopurs_runtime.Apply(__local_var_49_86, gopurs_runtime.Value{})
	} else {
		__t89 = Get_Data_Unit_unit()
	}
	_unused21_50_88 := __t89
	_ = _unused21_50_88
	__ffi_effect_arg_91 := message_47_84
	__ffi_effect_arg_92 := result_48_85
	_unused82_50_87 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_91, __ffi_effect_arg_92)
	_ = _unused82_50_87
	__local_var_51_93 := gopurs_runtime.Apply(visit_45_81, gopurs_runtime.Int(int64(0))).IntVal
	message_52_94 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(21)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_51_93))
	result_53_95 := (__local_var_51_93) == (int64(21))
	_ = result_53_95
	__local_var_54_96 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_94))
	_ = __local_var_54_96
	var __t99 gopurs_runtime.Value
	if (result_53_95) != (true) {
		__t99 = gopurs_runtime.Apply(__local_var_54_96, gopurs_runtime.Value{})
	} else {
		__t99 = Get_Data_Unit_unit()
	}
	_unused21_55_98 := __t99
	_ = _unused21_55_98
	__ffi_effect_arg_101 := message_52_94
	__ffi_effect_arg_102 := result_53_95
	_unused87_55_97 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_101, __ffi_effect_arg_102)
	_ = _unused87_55_97
	factoryRef_56_103 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func2(func(a_56 gopurs_runtime.Value, b_57 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntMulGuardedRight(int64(100), a_56.IntVal, (int64(1))<<(46)), b_57.IntVal))
	}))
	refRd_st_105 := gopurs_runtime.AsEffectRef(factoryRef_56_103)
	refRd_st_105.Mu.Lock()
	refRd_val_105 := refRd_st_105.Val
	refRd_st_105.Mu.Unlock()
	factory_57_104 := refRd_val_105
	callRef_59_106 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a_59 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(factory_57_104, gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), a_59.IntVal)))
	}))
	refRd_st_108 := gopurs_runtime.AsEffectRef(callRef_59_106)
	refRd_st_108.Mu.Lock()
	refRd_val_108 := refRd_st_108.Val
	refRd_st_108.Mu.Unlock()
	call_60_107 := refRd_val_108
	calledRef_61_109 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(call_60_107, gopurs_runtime.Int(int64(2))))
	refRd_st_111 := gopurs_runtime.AsEffectRef(calledRef_61_109)
	refRd_st_111.Mu.Lock()
	refRd_val_111 := refRd_st_111.Val
	refRd_st_111.Mu.Unlock()
	called_62_110 := refRd_val_111
	__local_var_63_112 := gopurs_runtime.Apply(called_62_110, gopurs_runtime.Int(int64(7))).IntVal
	message_64_113 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(507)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_63_112))
	result_65_114 := (__local_var_63_112) == (int64(507))
	_ = result_65_114
	__local_var_66_115 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_64_113))
	_ = __local_var_66_115
	var __t118 gopurs_runtime.Value
	if (result_65_114) != (true) {
		__t118 = gopurs_runtime.Apply(__local_var_66_115, gopurs_runtime.Value{})
	} else {
		__t118 = Get_Data_Unit_unit()
	}
	_unused21_67_117 := __t118
	_ = _unused21_67_117
	__ffi_effect_arg_120 := message_64_113
	__ffi_effect_arg_121 := result_65_114
	_unused120_67_116 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_120, __ffi_effect_arg_121)
	_ = _unused120_67_116
	__local_var_68_122 := gopurs_runtime.Apply(called_62_110, gopurs_runtime.Int(int64(-1))).IntVal
	message_69_123 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(499)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_68_122))
	result_70_124 := (__local_var_68_122) == (int64(499))
	_ = result_70_124
	__local_var_71_125 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_69_123))
	_ = __local_var_71_125
	var __t128 gopurs_runtime.Value
	if (result_70_124) != (true) {
		__t128 = gopurs_runtime.Apply(__local_var_71_125, gopurs_runtime.Value{})
	} else {
		__t128 = Get_Data_Unit_unit()
	}
	_unused21_72_127 := __t128
	_ = _unused21_72_127
	__ffi_effect_arg_130 := message_69_123
	__ffi_effect_arg_131 := result_70_124
	_unused125_72_126 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_130, __ffi_effect_arg_131)
	_ = _unused125_72_126
	uncurriedRef_74_132 := gopurs_runtime.NewEffectRef(gopurs_runtime.FuncCapInt(Cap1_Main_6, count_0))
	refRd_st_134 := gopurs_runtime.AsEffectRef(uncurriedRef_74_132)
	refRd_st_134.Mu.Lock()
	refRd_val_134 := refRd_st_134.Val
	refRd_st_134.Mu.Unlock()
	uncurried_75_133 := refRd_val_134
	pairRef_76_135 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(uncurried_75_133, gopurs_runtime.Int(int64(1))))
	refRd_st_137 := gopurs_runtime.AsEffectRef(pairRef_76_135)
	refRd_st_137.Mu.Lock()
	refRd_val_137 := refRd_st_137.Val
	refRd_st_137.Mu.Unlock()
	pair_77_136 := refRd_val_137
	__local_var_78_138 := gopurs_runtime.UncurriedApp2(pair_77_136, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))).IntVal
	message_79_139 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(324)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_78_138))
	result_80_140 := (__local_var_78_138) == (int64(324))
	_ = result_80_140
	__local_var_81_141 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_79_139))
	_ = __local_var_81_141
	var __t144 gopurs_runtime.Value
	if (result_80_140) != (true) {
		__t144 = gopurs_runtime.Apply(__local_var_81_141, gopurs_runtime.Value{})
	} else {
		__t144 = Get_Data_Unit_unit()
	}
	_unused21_82_143 := __t144
	_ = _unused21_82_143
	__ffi_effect_arg_146 := message_79_139
	__ffi_effect_arg_147 := result_80_140
	_unused149_82_142 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_146, __ffi_effect_arg_147)
	_ = _unused149_82_142
	__local_var_83_148 := gopurs_runtime.UncurriedApp2(pair_77_136, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(2))).IntVal
	message_84_149 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(234)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_83_148))
	result_85_150 := (__local_var_83_148) == (int64(234))
	_ = result_85_150
	__local_var_86_151 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_84_149))
	_ = __local_var_86_151
	var __t154 gopurs_runtime.Value
	if (result_85_150) != (true) {
		__t154 = gopurs_runtime.Apply(__local_var_86_151, gopurs_runtime.Value{})
	} else {
		__t154 = Get_Data_Unit_unit()
	}
	_unused21_87_153 := __t154
	_ = _unused21_87_153
	__ffi_effect_arg_156 := message_84_149
	__ffi_effect_arg_157 := result_85_150
	_unused157_87_152 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_156, __ffi_effect_arg_157)
	_ = _unused157_87_152
	__local_var_88_158 := gopurs_runtime.UncurriedApp2(gopurs_runtime.Apply(uncurried_75_133, gopurs_runtime.Int(int64(1))), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(-2))).IntVal
	message_89_159 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-176)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_88_158))
	result_90_160 := (__local_var_88_158) == (int64(-176))
	_ = result_90_160
	__local_var_91_161 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_89_159))
	_ = __local_var_91_161
	var __t164 gopurs_runtime.Value
	if (result_90_160) != (true) {
		__t164 = gopurs_runtime.Apply(__local_var_91_161, gopurs_runtime.Value{})
	} else {
		__t164 = Get_Data_Unit_unit()
	}
	_unused21_92_163 := __t164
	_ = _unused21_92_163
	__ffi_effect_arg_166 := message_89_159
	__ffi_effect_arg_167 := result_90_160
	_unused165_92_162 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_166, __ffi_effect_arg_167)
	_ = _unused165_92_162
	__unboxed_fn_169 := func(a_94 gopurs_runtime.Value, b_95 gopurs_runtime.Value) GRec_Main_2487333797 {
		return GRec_Main_2487333797{Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), a_94.IntVal), b_95.IntVal}
	}
	typeAppRef_94_168 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(a_94 gopurs_runtime.Value, b_95 gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2487333797(__unboxed_fn_169(a_94, b_95))
	}), __unboxed_fn_169))
	refRd_st_171 := gopurs_runtime.AsEffectRef(typeAppRef_94_168)
	refRd_st_171.Mu.Lock()
	refRd_val_171 := refRd_st_171.Val
	refRd_st_171.Mu.Unlock()
	typeApp_95_170 := refRd_val_171
	recordRef_96_172 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(typeApp_95_170, gopurs_runtime.Int(int64(7))))
	refRd_st_174 := gopurs_runtime.AsEffectRef(recordRef_96_172)
	refRd_st_174.Mu.Lock()
	refRd_val_174 := refRd_st_174.Val
	refRd_st_174.Mu.Unlock()
	record_97_173 := refRd_val_174
	__local_var_98_175 := gopurs_runtime.Apply(record_97_173, gopurs_runtime.Int(int64(2)))
	__callback_fn_177 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
	__callback_arg_178 := GRec_Main_2487333797{int64(10), int64(2)}
	__callback_fn_179 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
	__callback_arg_180 := __local_var_98_175
	message_99_176 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2487333797) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_178)
		}
		return gopurs_runtime.Apply(__callback_fn_177, BoxRec_Main_2487333797(__callback_arg_178))
	}(gopurs_runtime.FunctionData[func(GRec_Main_2487333797) gopurs_runtime.Value](__callback_fn_177)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_179, __callback_arg_180).StrVal())
	result_100_181 := ((gopurs_runtime.RecordGet(__local_var_98_175, "left").IntVal) == (int64(10))) && ((gopurs_runtime.RecordGet(__local_var_98_175, "right").IntVal) == (int64(2)))
	_ = result_100_181
	__local_var_101_182 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_99_176))
	_ = __local_var_101_182
	var __t185 gopurs_runtime.Value
	if (result_100_181) != (true) {
		__t185 = gopurs_runtime.Apply(__local_var_101_182, gopurs_runtime.Value{})
	} else {
		__t185 = Get_Data_Unit_unit()
	}
	_unused21_102_184 := __t185
	_ = _unused21_102_184
	__ffi_effect_arg_187 := message_99_176
	__ffi_effect_arg_188 := result_100_181
	_unused186_102_183 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_187, __ffi_effect_arg_188)
	_ = _unused186_102_183
	__local_var_103_189 := gopurs_runtime.Apply(record_97_173, gopurs_runtime.Int(int64(-5)))
	__callback_fn_191 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
	__callback_arg_192 := GRec_Main_2487333797{int64(10), int64(-5)}
	__callback_fn_193 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
	__callback_arg_194 := __local_var_103_189
	message_104_190 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2487333797) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_192)
		}
		return gopurs_runtime.Apply(__callback_fn_191, BoxRec_Main_2487333797(__callback_arg_192))
	}(gopurs_runtime.FunctionData[func(GRec_Main_2487333797) gopurs_runtime.Value](__callback_fn_191)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_193, __callback_arg_194).StrVal())
	result_105_195 := ((gopurs_runtime.RecordGet(__local_var_103_189, "left").IntVal) == (int64(10))) && ((gopurs_runtime.RecordGet(__local_var_103_189, "right").IntVal) == (int64(-5)))
	_ = result_105_195
	__local_var_106_196 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_104_190))
	_ = __local_var_106_196
	var __t198 gopurs_runtime.Value
	if (result_105_195) != (true) {
		__t198 = gopurs_runtime.Apply(__local_var_106_196, gopurs_runtime.Value{})
	} else {
		__t198 = Get_Data_Unit_unit()
	}
	_unused21_107_197 := __t198
	_ = _unused21_107_197
	__ffi_effect_arg_200 := message_104_190
	__ffi_effect_arg_201 := result_105_195
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_200, __ffi_effect_arg_201)
}

func Call_Main_checkBoundaries(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.FuncCapInt(Cap1_Main_7, count_0)
}

func Exec_Main_checkEffectBoundary(count_0 int64) gopurs_runtime.Value {
	state_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
	makerRef_4_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			refRd_st_3 := gopurs_runtime.AsEffectRef(state_2_0)
			refRd_st_3.Mu.Lock()
			refRd_val_3 := refRd_st_3.Val
			refRd_st_3.Mu.Unlock()
			offset_6_2 := refRd_val_3
			refWr_st_5 := gopurs_runtime.AsEffectRef(state_2_0)
			refWr_st_5.Mu.Lock()
			refWr_st_5.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(offset_6_2.IntVal, int64(1)))
			refWr_st_5.Mu.Unlock()
			return gopurs_runtime.Func(func(b_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(a_4.IntVal, offset_6_2.IntVal)), b_8.IntVal))
			})
		})
	}))
	refRd_st_7 := gopurs_runtime.AsEffectRef(makerRef_4_1)
	refRd_st_7.Mu.Lock()
	refRd_val_7 := refRd_st_7.Val
	refRd_st_7.Mu.Unlock()
	maker_5_6 := refRd_val_7
	pendingRef_6_8 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(maker_5_6, gopurs_runtime.Int(int64(1))))
	refRd_st_10 := gopurs_runtime.AsEffectRef(pendingRef_6_8)
	refRd_st_10.Mu.Lock()
	refRd_val_10 := refRd_st_10.Val
	refRd_st_10.Mu.Unlock()
	pending_7_9 := refRd_val_10
	_ = pending_7_9
	refRd_st_12 := gopurs_runtime.AsEffectRef(state_2_0)
	refRd_st_12.Mu.Lock()
	refRd_val_12 := refRd_st_12.Val
	refRd_st_12.Mu.Unlock()
	beforeRun_8_11 := refRd_val_12
	message_9_13 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(beforeRun_8_11.IntVal))
	result_10_14 := (beforeRun_8_11.IntVal) == (int64(10))
	_ = result_10_14
	__local_var_11_15 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_13))
	_ = __local_var_11_15
	var __t18 gopurs_runtime.Value
	if (result_10_14) != (true) {
		__t18 = gopurs_runtime.Apply(__local_var_11_15, gopurs_runtime.Value{})
	} else {
		__t18 = Get_Data_Unit_unit()
	}
	_unused21_12_17 := __t18
	_ = _unused21_12_17
	__ffi_effect_arg_20 := message_9_13
	__ffi_effect_arg_21 := result_10_14
	_unused28_12_16 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_20, __ffi_effect_arg_21)
	_ = _unused28_12_16
	refWr_st_23 := gopurs_runtime.AsEffectRef(state_2_0)
	refWr_st_23.Mu.Lock()
	refWr_st_23.Val = gopurs_runtime.Int(int64(20))
	refWr_st_23.Mu.Unlock()
	first_14_24 := gopurs_runtime.Apply(pending_7_9, gopurs_runtime.Value{})
	_ = first_14_24
	refRd_st_26 := gopurs_runtime.AsEffectRef(state_2_0)
	refRd_st_26.Mu.Lock()
	refRd_val_26 := refRd_st_26.Val
	refRd_st_26.Mu.Unlock()
	afterRun_15_25 := refRd_val_26
	message_16_27 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(21)), "\x0aActual:   ", Data_Show_ShowIntImpl(afterRun_15_25.IntVal))
	result_17_28 := (afterRun_15_25.IntVal) == (int64(21))
	_ = result_17_28
	__local_var_18_29 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_27))
	_ = __local_var_18_29
	var __t32 gopurs_runtime.Value
	if (result_17_28) != (true) {
		__t32 = gopurs_runtime.Apply(__local_var_18_29, gopurs_runtime.Value{})
	} else {
		__t32 = Get_Data_Unit_unit()
	}
	_unused21_19_31 := __t32
	_ = _unused21_19_31
	__ffi_effect_arg_34 := message_16_27
	__ffi_effect_arg_35 := result_17_28
	_unused45_19_30 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_34, __ffi_effect_arg_35)
	_ = _unused45_19_30
	refWr_st_37 := gopurs_runtime.AsEffectRef(state_2_0)
	refWr_st_37.Mu.Lock()
	refWr_st_37.Val = gopurs_runtime.Int(int64(100))
	refWr_st_37.Mu.Unlock()
	__local_var_21_38 := gopurs_runtime.Apply(first_14_24, gopurs_runtime.Int(int64(2))).IntVal
	message_22_39 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_21_38))
	result_23_40 := (__local_var_21_38) == (int64(26))
	_ = result_23_40
	__local_var_24_41 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_39))
	_ = __local_var_24_41
	var __t44 gopurs_runtime.Value
	if (result_23_40) != (true) {
		__t44 = gopurs_runtime.Apply(__local_var_24_41, gopurs_runtime.Value{})
	} else {
		__t44 = Get_Data_Unit_unit()
	}
	_unused21_25_43 := __t44
	_ = _unused21_25_43
	__ffi_effect_arg_46 := message_22_39
	__ffi_effect_arg_47 := result_23_40
	_unused55_25_42 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_46, __ffi_effect_arg_47)
	_ = _unused55_25_42
	__local_var_26_48 := gopurs_runtime.Apply(first_14_24, gopurs_runtime.Int(int64(5))).IntVal
	message_27_49 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(29)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_26_48))
	result_28_50 := (__local_var_26_48) == (int64(29))
	_ = result_28_50
	__local_var_29_51 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_49))
	_ = __local_var_29_51
	var __t54 gopurs_runtime.Value
	if (result_28_50) != (true) {
		__t54 = gopurs_runtime.Apply(__local_var_29_51, gopurs_runtime.Value{})
	} else {
		__t54 = Get_Data_Unit_unit()
	}
	_unused21_30_53 := __t54
	_ = _unused21_30_53
	__ffi_effect_arg_56 := message_27_49
	__ffi_effect_arg_57 := result_28_50
	_unused60_30_52 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_56, __ffi_effect_arg_57)
	_ = _unused60_30_52
	refRd_st_59 := gopurs_runtime.AsEffectRef(state_2_0)
	refRd_st_59.Mu.Lock()
	refRd_val_59 := refRd_st_59.Val
	refRd_st_59.Mu.Unlock()
	afterCalls_31_58 := refRd_val_59
	message_32_60 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(100)), "\x0aActual:   ", Data_Show_ShowIntImpl(afterCalls_31_58.IntVal))
	result_33_61 := (afterCalls_31_58.IntVal) == (int64(100))
	_ = result_33_61
	__local_var_34_62 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_60))
	_ = __local_var_34_62
	var __t65 gopurs_runtime.Value
	if (result_33_61) != (true) {
		__t65 = gopurs_runtime.Apply(__local_var_34_62, gopurs_runtime.Value{})
	} else {
		__t65 = Get_Data_Unit_unit()
	}
	_unused21_35_64 := __t65
	_ = _unused21_35_64
	__ffi_effect_arg_67 := message_32_60
	__ffi_effect_arg_68 := result_33_61
	_unused69_35_63 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_67, __ffi_effect_arg_68)
	_ = _unused69_35_63
	second_36_69 := gopurs_runtime.Apply(pending_7_9, gopurs_runtime.Value{})
	_ = second_36_69
	refRd_st_71 := gopurs_runtime.AsEffectRef(state_2_0)
	refRd_st_71.Mu.Lock()
	refRd_val_71 := refRd_st_71.Val
	refRd_st_71.Mu.Unlock()
	afterSecondRun_37_70 := refRd_val_71
	message_38_72 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(101)), "\x0aActual:   ", Data_Show_ShowIntImpl(afterSecondRun_37_70.IntVal))
	result_39_73 := (afterSecondRun_37_70.IntVal) == (int64(101))
	_ = result_39_73
	__local_var_40_74 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_72))
	_ = __local_var_40_74
	var __t77 gopurs_runtime.Value
	if (result_39_73) != (true) {
		__t77 = gopurs_runtime.Apply(__local_var_40_74, gopurs_runtime.Value{})
	} else {
		__t77 = Get_Data_Unit_unit()
	}
	_unused21_41_76 := __t77
	_ = _unused21_41_76
	__ffi_effect_arg_79 := message_38_72
	__ffi_effect_arg_80 := result_39_73
	_unused81_41_75 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_79, __ffi_effect_arg_80)
	_ = _unused81_41_75
	__local_var_42_81 := gopurs_runtime.Apply(second_36_69, gopurs_runtime.Int(int64(2))).IntVal
	message_43_82 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(106)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_42_81))
	result_44_83 := (__local_var_42_81) == (int64(106))
	_ = result_44_83
	__local_var_45_84 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_82))
	_ = __local_var_45_84
	var __t86 gopurs_runtime.Value
	if (result_44_83) != (true) {
		__t86 = gopurs_runtime.Apply(__local_var_45_84, gopurs_runtime.Value{})
	} else {
		__t86 = Get_Data_Unit_unit()
	}
	_unused21_46_85 := __t86
	_ = _unused21_46_85
	__ffi_effect_arg_88 := message_43_82
	__ffi_effect_arg_89 := result_44_83
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_88, __ffi_effect_arg_89)
}

func Call_Main_checkEffectBoundary(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.FuncCapInt(Cap1_Main_8, count_0)
}

func Cap1_Main_0(count_0 int64, _ gopurs_runtime.Value) gopurs_runtime.Value {
	return Exec_Main_checkPartialApplications(count_0)
}

func Cap1_Main_1(__eta_1_7 int64, _ gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(__eta_1_7)
}

func Cap1_Main_2(count_0 int64, _ gopurs_runtime.Value) gopurs_runtime.Value {
	return Exec_Main_checkEffectOrder(count_0)
}

func Cap1_Main_3(count_0 int64, _ gopurs_runtime.Value) gopurs_runtime.Value {
	return Exec_Main_checkArities(count_0)
}

func Cap1_Main_4(count_0 int64, a_2 gopurs_runtime.Value) gopurs_runtime.Value {
	cached_3_1 := Call_Main_repeatApply__gopurs_eta_0(count_0, Get_Main_squarePlusOne(), a_2.IntVal)
	__native_fn_2 := func(b_4 int64) int64 {
		return int64(((int32(cached_3_1)) + (int32(cached_3_1))) + (int32(b_4)))
	}
	return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(__native_fn_2(b_4.IntVal))
	}), __native_fn_2)
}

func Cap1_Main_5(count_0 int64, a_23 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if (a_23.IntVal) < (int64(0)) {
			__native_fn_39 := func(b_24 int64) int64 {
				return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntSub(a_23.IntVal, b_24))
			}
			return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_24 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_39(b_24.IntVal))
			}), __native_fn_39)
		}
	}
	{
		__native_fn_40 := func(b_24 int64) int64 {
			return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(a_23.IntVal, gopurs_runtime.IntMulGuardedRight(int64(2), b_24, (int64(1))<<(52))))
		}
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_24 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_40(b_24.IntVal))
		}), __native_fn_40)
	}
}

func Cap1_Main_6(count_0 int64, a_74 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(b_75 gopurs_runtime.Value, c_76 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), int64(((int32(a_74.IntVal))+(int32(gopurs_runtime.IntMulGuardedRight(int64(10), b_75.IntVal, (int64(1))<<(49)))))+(int32(gopurs_runtime.IntMulGuardedRight(int64(100), c_76.IntVal, (int64(1))<<(46)))))))
	})
}

func Cap1_Main_7(count_0 int64, _ gopurs_runtime.Value) gopurs_runtime.Value {
	return Exec_Main_checkBoundaries(count_0)
}

func Cap1_Main_8(count_0 int64, _ gopurs_runtime.Value) gopurs_runtime.Value {
	return Exec_Main_checkEffectBoundary(count_0)
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func BoxRec_Main_2487333797(orig GRec_Main_2487333797) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_left), gopurs_runtime.Int(orig.P_right))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("left", "right")
