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

func Call_Main__dollar_dict_4___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return ((gopurs_runtime.RecordGet(ra_0, "left").IntVal) == (gopurs_runtime.RecordGet(rb_1, "left").IntVal)) && ((gopurs_runtime.RecordGet(ra_0, "right").IntVal) == (gopurs_runtime.RecordGet(rb_1, "right").IntVal))
}

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_4___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_7 gopurs_runtime.Value
var once_Main__dollar_dict_7 sync.Once

func Get_Main__dollar_dict_7() gopurs_runtime.Value {
	once_Main__dollar_dict_7.Do(func() {
		cache_Main__dollar_dict_7 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_0())
	})
	return cache_Main__dollar_dict_7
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

func Get_Main_makeThree() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value, b_3_box gopurs_runtime.Value, c_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_makeThree(count_0_box.IntVal, a_2_box.IntVal, b_3_box.IntVal, c_4_box.IntVal))
	})
}

func Get_Main_makeSix() gopurs_runtime.Value {
	return gopurs_runtime.Func7(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value, b_3_box gopurs_runtime.Value, c_4_box gopurs_runtime.Value, d_5_box gopurs_runtime.Value, e_6_box gopurs_runtime.Value, f_7_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_makeSix(count_0_box.IntVal, a_2_box.IntVal, b_3_box.IntVal, c_4_box.IntVal, d_5_box.IntVal, e_6_box.IntVal, f_7_box.IntVal))
	})
}

func Get_Main_checkArities() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkArities(count_0_box.IntVal)
	})
}

func Get_Main_makeLetBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeLetBoundary(count_0_box.IntVal, a_2_box.IntVal)
	})
}

func Get_Main_makeBranchBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeBranchBoundary(count_0_box.IntVal, a_2_box.IntVal)
	})
}

func Get_Main_makeRecursiveBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeRecursiveBoundary(count_0_box.IntVal, a_2_box.IntVal)
	})
}

func Get_Main_makeCallBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(count_0_box gopurs_runtime.Value, factory_1_box gopurs_runtime.Value, a_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeCallBoundary(count_0_box.IntVal, factory_1_box, a_3_box.IntVal)
	})
}

func Get_Main_makeUncurriedBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value, b_3_box gopurs_runtime.Value, c_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeUncurriedBoundary(count_0_box.IntVal, a_2_box.IntVal, b_3_box, c_4_box)
	})
}

func Get_Main_makeTypeAppBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value, b_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2487333797(Call_Main_makeTypeAppBoundary(count_0_box.IntVal, a_2_box.IntVal, b_3_box.IntVal))
	})
}

func Get_Main_checkBoundaries() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkBoundaries(count_0_box.IntVal)
	})
}

func Get_Main_makeEffectBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(count_0_box gopurs_runtime.Value, state_1_box gopurs_runtime.Value, a_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeEffectBoundary(count_0_box.IntVal, state_1_box, a_3_box.IntVal)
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
		_unused27_7_9 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(0), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _unused27_7_9
		_unused31_8_10 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(1), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _unused31_8_10
		_unused35_9_11 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(2), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _unused35_9_11
		_unused39_10_12 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_3.IntVal, step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _unused39_10_12
		_unused43_11_13 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_3.IntVal, int64(0), seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _unused43_11_13
		_unused47_12_14 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_3.IntVal, int64(2), int64(0)), gopurs_runtime.Value{})
		_ = _unused47_12_14
		_unused51_13_15 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(3), int64(2), int64(-4)), gopurs_runtime.Value{})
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
		_unused78_27_40 := gopurs_runtime.Apply(Call_Main_checkPartialApplications(smallDepth_26_38.IntVal), gopurs_runtime.Value{})
		_ = _unused78_27_40
		_unused82_28_41 := gopurs_runtime.Apply(Call_Main_checkEffectOrder(smallDepth_26_38.IntVal), gopurs_runtime.Value{})
		_ = _unused82_28_41
		_unused86_29_42 := gopurs_runtime.Apply(Call_Main_checkArities(smallDepth_26_38.IntVal), gopurs_runtime.Value{})
		_ = _unused86_29_42
		_unused90_30_43 := gopurs_runtime.Apply(Call_Main_checkBoundaries(smallDepth_26_38.IntVal), gopurs_runtime.Value{})
		_ = _unused90_30_43
		_unused94_31_44 := gopurs_runtime.Apply(Call_Main_checkEffectBoundary(smallDepth_26_38.IntVal), gopurs_runtime.Value{})
		_ = _unused94_31_44
		__ffi_effect_arg_46 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_46)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main___cached_dict_0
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

func Call_Main_checkRepeat(count_0 int64, step_1 int64, seed_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
	})
}

func Call_Main_squarePlusOne(value_0 int64) int64 {
	return gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_0, value_0), int64(1))
}

//go:noinline
func Call_Main_checkPartialApplications(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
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
	})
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
			return gopurs_runtime.FuncCapInt(Cap1_Main_0, __eta_1_7)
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

//go:noinline
func Call_Main_checkEffectOrder(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		trace_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StrWithCodeUnits("", 0))
		var Call_local_Main_step_3_1 func(int64) gopurs_runtime.Value = func(value_3 int64) gopurs_runtime.Value {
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
		}
		_ = Call_local_Main_step_3_1
		var step_3_1 gopurs_runtime.Value
		_ = step_3_1
		step_3_1 = gopurs_runtime.Func(func(value_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_step_3_1(value_3_loop_val.IntVal)
		})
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
	})
}

func Call_Main_makeThree(count_0 int64, a_2 int64, b_3 int64, c_4 int64) int64 {
	return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), int64(((int32(a_2))+(int32(func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
	}(int64(10), b_3))))+(int32(func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
	}(int64(100), c_4)))))
}

func Call_Main_makeSix(count_0 int64, a_2 int64, b_3 int64, c_4 int64, d_5 int64, e_6 int64, f_7 int64) int64 {
	return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), int64((((((int32(a_2))+(int32(func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
	}(int64(10), b_3))))+(int32(func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
	}(int64(100), c_4))))+(int32(func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (43)))) <= ((uint64(2)) << (43)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
	}(int64(1000), d_5))))+(int32(func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (39)))) <= ((uint64(2)) << (39)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
	}(int64(10000), e_6))))+(int32(func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (36)))) <= ((uint64(2)) << (36)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
	}(int64(100000), f_7)))))
}

func Call_Main_checkArities(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		threeRef_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeThree(), gopurs_runtime.Int(count_0)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(threeRef_2_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		three_3_1 := refRd_val_2
		__local_var_4_3 := gopurs_runtime.IntAdd(count_0, int64(321))
		__local_var_5_4 := gopurs_runtime.Apply3(three_3_1, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))).IntVal
		message_6_5 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_4_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_5_4))
		result_7_6 := (__local_var_5_4) == (__local_var_4_3)
		_ = result_7_6
		__local_var_8_7 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_5))
		_ = __local_var_8_7
		var __t10 gopurs_runtime.Value
		if (result_7_6) != (true) {
			__t10 = gopurs_runtime.Apply(__local_var_8_7, gopurs_runtime.Value{})
		} else {
			__t10 = Get_Data_Unit_unit()
		}
		_unused21_9_9 := __t10
		_ = _unused21_9_9
		__ffi_effect_arg_12 := message_6_5
		__ffi_effect_arg_13 := result_7_6
		_unused13_9_8 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_12, __ffi_effect_arg_13)
		_ = _unused13_9_8
		threePartialRef_10_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(three_3_1, gopurs_runtime.Int(int64(4))))
		refRd_st_16 := gopurs_runtime.AsEffectRef(threePartialRef_10_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		threePartial_11_15 := refRd_val_16
		__local_var_12_17 := gopurs_runtime.IntAdd(count_0, int64(654))
		__local_var_13_18 := gopurs_runtime.Apply2(threePartial_11_15, gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal
		message_14_19 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_12_17), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_13_18))
		result_15_20 := (__local_var_13_18) == (__local_var_12_17)
		_ = result_15_20
		__local_var_16_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_19))
		_ = __local_var_16_21
		var __t24 gopurs_runtime.Value
		if (result_15_20) != (true) {
			__t24 = gopurs_runtime.Apply(__local_var_16_21, gopurs_runtime.Value{})
		} else {
			__t24 = Get_Data_Unit_unit()
		}
		_unused21_17_23 := __t24
		_ = _unused21_17_23
		__ffi_effect_arg_26 := message_14_19
		__ffi_effect_arg_27 := result_15_20
		_unused27_17_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		_ = _unused27_17_22
		__local_var_18_28 := gopurs_runtime.IntAdd(count_0, int64(34))
		__local_var_19_29 := gopurs_runtime.Apply2(threePartial_11_15, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(0))).IntVal
		message_20_30 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_18_28), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_19_29))
		result_21_31 := (__local_var_19_29) == (__local_var_18_28)
		_ = result_21_31
		__local_var_22_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_30))
		_ = __local_var_22_32
		var __t35 gopurs_runtime.Value
		if (result_21_31) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_22_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_unused21_23_34 := __t35
		_ = _unused21_23_34
		__ffi_effect_arg_37 := message_20_30
		__ffi_effect_arg_38 := result_21_31
		_unused33_23_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		_ = _unused33_23_33
		sixRef_24_39 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeSix(), gopurs_runtime.Int(count_0)))
		refRd_st_41 := gopurs_runtime.AsEffectRef(sixRef_24_39)
		refRd_st_41.Mu.Lock()
		refRd_val_41 := refRd_st_41.Val
		refRd_st_41.Mu.Unlock()
		six_25_40 := refRd_val_41
		__local_var_26_42 := gopurs_runtime.IntAdd(count_0, int64(654321))
		__local_var_27_43 := gopurs_runtime.Apply6(six_25_40, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal
		message_28_44 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_26_42), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_27_43))
		result_29_45 := (__local_var_27_43) == (__local_var_26_42)
		_ = result_29_45
		__local_var_30_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_44))
		_ = __local_var_30_46
		var __t49 gopurs_runtime.Value
		if (result_29_45) != (true) {
			__t49 = gopurs_runtime.Apply(__local_var_30_46, gopurs_runtime.Value{})
		} else {
			__t49 = Get_Data_Unit_unit()
		}
		_unused21_31_48 := __t49
		_ = _unused21_31_48
		__ffi_effect_arg_51 := message_28_44
		__ffi_effect_arg_52 := result_29_45
		_unused47_31_47 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_51, __ffi_effect_arg_52)
		_ = _unused47_31_47
		twoRef_32_53 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(six_25_40, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))))
		refRd_st_55 := gopurs_runtime.AsEffectRef(twoRef_32_53)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		two_33_54 := refRd_val_55
		__local_var_34_56 := gopurs_runtime.IntAdd(count_0, int64(654321))
		__local_var_35_57 := gopurs_runtime.Apply4(two_33_54, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal
		message_36_58 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_34_56), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_35_57))
		result_37_59 := (__local_var_35_57) == (__local_var_34_56)
		_ = result_37_59
		__local_var_38_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_58))
		_ = __local_var_38_60
		var __t63 gopurs_runtime.Value
		if (result_37_59) != (true) {
			__t63 = gopurs_runtime.Apply(__local_var_38_60, gopurs_runtime.Value{})
		} else {
			__t63 = Get_Data_Unit_unit()
		}
		_unused21_39_62 := __t63
		_ = _unused21_39_62
		__ffi_effect_arg_65 := message_36_58
		__ffi_effect_arg_66 := result_37_59
		_unused61_39_61 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_65, __ffi_effect_arg_66)
		_ = _unused61_39_61
		__local_var_40_67 := gopurs_runtime.IntAdd(count_0, int64(345621))
		__local_var_41_68 := gopurs_runtime.Apply4(two_33_54, gopurs_runtime.Int(int64(6)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(3))).IntVal
		message_42_69 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_40_67), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_41_68))
		result_43_70 := (__local_var_41_68) == (__local_var_40_67)
		_ = result_43_70
		__local_var_44_71 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_69))
		_ = __local_var_44_71
		var __t74 gopurs_runtime.Value
		if (result_43_70) != (true) {
			__t74 = gopurs_runtime.Apply(__local_var_44_71, gopurs_runtime.Value{})
		} else {
			__t74 = Get_Data_Unit_unit()
		}
		_unused21_45_73 := __t74
		_ = _unused21_45_73
		__ffi_effect_arg_76 := message_42_69
		__ffi_effect_arg_77 := result_43_70
		_unused67_45_72 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_76, __ffi_effect_arg_77)
		_ = _unused67_45_72
		fiveRef_46_78 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply5(six_25_40, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5))))
		refRd_st_80 := gopurs_runtime.AsEffectRef(fiveRef_46_78)
		refRd_st_80.Mu.Lock()
		refRd_val_80 := refRd_st_80.Val
		refRd_st_80.Mu.Unlock()
		five_47_79 := refRd_val_80
		__local_var_48_81 := gopurs_runtime.IntAdd(count_0, int64(654321))
		__local_var_49_82 := gopurs_runtime.Apply(five_47_79, gopurs_runtime.Int(int64(6))).IntVal
		message_50_83 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_48_81), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_49_82))
		result_51_84 := (__local_var_49_82) == (__local_var_48_81)
		_ = result_51_84
		__local_var_52_85 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_83))
		_ = __local_var_52_85
		var __t88 gopurs_runtime.Value
		if (result_51_84) != (true) {
			__t88 = gopurs_runtime.Apply(__local_var_52_85, gopurs_runtime.Value{})
		} else {
			__t88 = Get_Data_Unit_unit()
		}
		_unused21_53_87 := __t88
		_ = _unused21_53_87
		__ffi_effect_arg_90 := message_50_83
		__ffi_effect_arg_91 := result_51_84
		_unused81_53_86 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_90, __ffi_effect_arg_91)
		_ = _unused81_53_86
		__local_var_54_92 := gopurs_runtime.IntAdd(count_0, int64(954321))
		__local_var_55_93 := gopurs_runtime.Apply(five_47_79, gopurs_runtime.Int(int64(9))).IntVal
		message_56_94 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_54_92), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_55_93))
		result_57_95 := (__local_var_55_93) == (__local_var_54_92)
		_ = result_57_95
		__local_var_58_96 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_94))
		_ = __local_var_58_96
		var __t98 gopurs_runtime.Value
		if (result_57_95) != (true) {
			__t98 = gopurs_runtime.Apply(__local_var_58_96, gopurs_runtime.Value{})
		} else {
			__t98 = Get_Data_Unit_unit()
		}
		_unused21_59_97 := __t98
		_ = _unused21_59_97
		__ffi_effect_arg_100 := message_56_94
		__ffi_effect_arg_101 := result_57_95
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_100, __ffi_effect_arg_101)
	})
}

func Call_Main_makeLetBoundary(count_0 int64, a_2 int64) gopurs_runtime.Value {
	cached_3_0 := Call_Main_repeatApply__gopurs_eta_0(count_0, Get_Main_squarePlusOne(), a_2)
	__native_fn_1 := func(b_4 int64) int64 {
		return int64(((int32(cached_3_0)) + (int32(cached_3_0))) + (int32(b_4)))
	}
	return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(__native_fn_1(b_4.IntVal))
	}), __native_fn_1)
}

func Call_Main_makeBranchBoundary(count_0 int64, a_2 int64) gopurs_runtime.Value {
	{
		if (a_2) < (int64(0)) {
			__native_fn_0 := func(b_3 int64) int64 {
				return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntSub(a_2, b_3))
			}
			return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_0(b_3.IntVal))
			}), __native_fn_0)
		}
	}
	{
		__native_fn_1 := func(b_3 int64) int64 {
			return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(a_2, func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(int64(2), b_3)))
		}
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_1(b_3.IntVal))
		}), __native_fn_1)
	}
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

func Call_Main_makeCallBoundary(count_0 int64, factory_1 gopurs_runtime.Value, a_3 int64) gopurs_runtime.Value {
	return gopurs_runtime.Apply(factory_1, gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), a_3)))
}

func Call_Main_makeUncurriedBoundary(count_0 int64, a_2 int64, b_3 gopurs_runtime.Value, c_4 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), int64(((int32(a_2))+(int32(func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
	}(int64(10), b_3.IntVal))))+(int32(func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
	}(int64(100), c_4.IntVal))))))
}

func Call_Main_makeTypeAppBoundary(count_0 int64, a_2 int64, b_3 int64) GRec_Main_2487333797 {
	return GRec_Main_2487333797{Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), a_2), b_3}
}

//go:noinline
func Call_Main_checkBoundaries(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		letRef_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeLetBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(letRef_2_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		withLet_3_1 := refRd_val_2
		cachedRef_4_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(withLet_3_1, gopurs_runtime.Int(int64(1))))
		refRd_st_5 := gopurs_runtime.AsEffectRef(cachedRef_4_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		cached_5_4 := refRd_val_5
		__local_var_6_6 := gopurs_runtime.Apply(cached_5_4, gopurs_runtime.Int(int64(2))).IntVal
		message_7_7 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(54)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_6))
		result_8_8 := (__local_var_6_6) == (int64(54))
		_ = result_8_8
		__local_var_9_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_7))
		_ = __local_var_9_9
		var __t12 gopurs_runtime.Value
		if (result_8_8) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_9_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_unused21_10_11 := __t12
		_ = _unused21_10_11
		__ffi_effect_arg_14 := message_7_7
		__ffi_effect_arg_15 := result_8_8
		_unused20_10_10 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _unused20_10_10
		__local_var_11_16 := gopurs_runtime.Apply(cached_5_4, gopurs_runtime.Int(int64(7))).IntVal
		message_12_17 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(59)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_11_16))
		result_13_18 := (__local_var_11_16) == (int64(59))
		_ = result_13_18
		__local_var_14_19 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_17))
		_ = __local_var_14_19
		var __t22 gopurs_runtime.Value
		if (result_13_18) != (true) {
			__t22 = gopurs_runtime.Apply(__local_var_14_19, gopurs_runtime.Value{})
		} else {
			__t22 = Get_Data_Unit_unit()
		}
		_unused21_15_21 := __t22
		_ = _unused21_15_21
		__ffi_effect_arg_24 := message_12_17
		__ffi_effect_arg_25 := result_13_18
		_unused25_15_20 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_24, __ffi_effect_arg_25)
		_ = _unused25_15_20
		__local_var_16_26 := gopurs_runtime.Apply2(withLet_3_1, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(-1))).IntVal
		message_17_27 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1353)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_16_26))
		result_18_28 := (__local_var_16_26) == (int64(1353))
		_ = result_18_28
		__local_var_19_29 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_27))
		_ = __local_var_19_29
		var __t32 gopurs_runtime.Value
		if (result_18_28) != (true) {
			__t32 = gopurs_runtime.Apply(__local_var_19_29, gopurs_runtime.Value{})
		} else {
			__t32 = Get_Data_Unit_unit()
		}
		_unused21_20_31 := __t32
		_ = _unused21_20_31
		__ffi_effect_arg_34 := message_17_27
		__ffi_effect_arg_35 := result_18_28
		_unused30_20_30 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_34, __ffi_effect_arg_35)
		_ = _unused30_20_30
		branchRef_21_36 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeBranchBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_38 := gopurs_runtime.AsEffectRef(branchRef_21_36)
		refRd_st_38.Mu.Lock()
		refRd_val_38 := refRd_st_38.Val
		refRd_st_38.Mu.Unlock()
		branch_22_37 := refRd_val_38
		negativeRef_23_39 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(branch_22_37, gopurs_runtime.Int(int64(-2))))
		refRd_st_41 := gopurs_runtime.AsEffectRef(negativeRef_23_39)
		refRd_st_41.Mu.Lock()
		refRd_val_41 := refRd_st_41.Val
		refRd_st_41.Mu.Unlock()
		negative_24_40 := refRd_val_41
		__local_var_25_42 := gopurs_runtime.Apply(negative_24_40, gopurs_runtime.Int(int64(5))).IntVal
		message_26_43 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-4)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_25_42))
		result_27_44 := (__local_var_25_42) == (int64(-4))
		_ = result_27_44
		__local_var_28_45 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_43))
		_ = __local_var_28_45
		var __t48 gopurs_runtime.Value
		if (result_27_44) != (true) {
			__t48 = gopurs_runtime.Apply(__local_var_28_45, gopurs_runtime.Value{})
		} else {
			__t48 = Get_Data_Unit_unit()
		}
		_unused21_29_47 := __t48
		_ = _unused21_29_47
		__ffi_effect_arg_50 := message_26_43
		__ffi_effect_arg_51 := result_27_44
		_unused51_29_46 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_50, __ffi_effect_arg_51)
		_ = _unused51_29_46
		__local_var_30_52 := gopurs_runtime.Apply(negative_24_40, gopurs_runtime.Int(int64(0))).IntVal
		message_31_53 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_30_52))
		result_32_54 := (__local_var_30_52) == (int64(1))
		_ = result_32_54
		__local_var_33_55 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_53))
		_ = __local_var_33_55
		var __t58 gopurs_runtime.Value
		if (result_32_54) != (true) {
			__t58 = gopurs_runtime.Apply(__local_var_33_55, gopurs_runtime.Value{})
		} else {
			__t58 = Get_Data_Unit_unit()
		}
		_unused21_34_57 := __t58
		_ = _unused21_34_57
		__ffi_effect_arg_60 := message_31_53
		__ffi_effect_arg_61 := result_32_54
		_unused56_34_56 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_60, __ffi_effect_arg_61)
		_ = _unused56_34_56
		__local_var_35_62 := gopurs_runtime.Apply2(branch_22_37, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(5))).IntVal
		message_36_63 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_35_62))
		result_37_64 := (__local_var_35_62) == (int64(15))
		_ = result_37_64
		__local_var_38_65 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_63))
		_ = __local_var_38_65
		var __t68 gopurs_runtime.Value
		if (result_37_64) != (true) {
			__t68 = gopurs_runtime.Apply(__local_var_38_65, gopurs_runtime.Value{})
		} else {
			__t68 = Get_Data_Unit_unit()
		}
		_unused21_39_67 := __t68
		_ = _unused21_39_67
		__ffi_effect_arg_70 := message_36_63
		__ffi_effect_arg_71 := result_37_64
		_unused61_39_66 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_70, __ffi_effect_arg_71)
		_ = _unused61_39_66
		recursiveRef_40_72 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeRecursiveBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_74 := gopurs_runtime.AsEffectRef(recursiveRef_40_72)
		refRd_st_74.Mu.Lock()
		refRd_val_74 := refRd_st_74.Val
		refRd_st_74.Mu.Unlock()
		recursive_41_73 := refRd_val_74
		visitRef_42_75 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(recursive_41_73, gopurs_runtime.Int(int64(7))))
		refRd_st_77 := gopurs_runtime.AsEffectRef(visitRef_42_75)
		refRd_st_77.Mu.Lock()
		refRd_val_77 := refRd_st_77.Val
		refRd_st_77.Mu.Unlock()
		visit_43_76 := refRd_val_77
		__local_var_44_78 := gopurs_runtime.Apply(visit_43_76, gopurs_runtime.Int(int64(2))).IntVal
		message_45_79 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(25)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_44_78))
		result_46_80 := (__local_var_44_78) == (int64(25))
		_ = result_46_80
		__local_var_47_81 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_79))
		_ = __local_var_47_81
		var __t84 gopurs_runtime.Value
		if (result_46_80) != (true) {
			__t84 = gopurs_runtime.Apply(__local_var_47_81, gopurs_runtime.Value{})
		} else {
			__t84 = Get_Data_Unit_unit()
		}
		_unused21_48_83 := __t84
		_ = _unused21_48_83
		__ffi_effect_arg_86 := message_45_79
		__ffi_effect_arg_87 := result_46_80
		_unused82_48_82 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_86, __ffi_effect_arg_87)
		_ = _unused82_48_82
		__local_var_49_88 := gopurs_runtime.Apply(visit_43_76, gopurs_runtime.Int(int64(0))).IntVal
		message_50_89 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(21)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_49_88))
		result_51_90 := (__local_var_49_88) == (int64(21))
		_ = result_51_90
		__local_var_52_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_89))
		_ = __local_var_52_91
		var __t94 gopurs_runtime.Value
		if (result_51_90) != (true) {
			__t94 = gopurs_runtime.Apply(__local_var_52_91, gopurs_runtime.Value{})
		} else {
			__t94 = Get_Data_Unit_unit()
		}
		_unused21_53_93 := __t94
		_ = _unused21_53_93
		__ffi_effect_arg_96 := message_50_89
		__ffi_effect_arg_97 := result_51_90
		_unused87_53_92 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_96, __ffi_effect_arg_97)
		_ = _unused87_53_92
		factoryRef_54_98 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func2(func(a_54 gopurs_runtime.Value, b_55 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(int64(100), a_54.IntVal), b_55.IntVal))
		}))
		refRd_st_100 := gopurs_runtime.AsEffectRef(factoryRef_54_98)
		refRd_st_100.Mu.Lock()
		refRd_val_100 := refRd_st_100.Val
		refRd_st_100.Mu.Unlock()
		factory_55_99 := refRd_val_100
		callRef_56_101 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_makeCallBoundary(), gopurs_runtime.Int(count_0), factory_55_99))
		refRd_st_103 := gopurs_runtime.AsEffectRef(callRef_56_101)
		refRd_st_103.Mu.Lock()
		refRd_val_103 := refRd_st_103.Val
		refRd_st_103.Mu.Unlock()
		call_57_102 := refRd_val_103
		calledRef_58_104 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(call_57_102, gopurs_runtime.Int(int64(2))))
		refRd_st_106 := gopurs_runtime.AsEffectRef(calledRef_58_104)
		refRd_st_106.Mu.Lock()
		refRd_val_106 := refRd_st_106.Val
		refRd_st_106.Mu.Unlock()
		called_59_105 := refRd_val_106
		__local_var_60_107 := gopurs_runtime.Apply(called_59_105, gopurs_runtime.Int(int64(7))).IntVal
		message_61_108 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(507)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_60_107))
		result_62_109 := (__local_var_60_107) == (int64(507))
		_ = result_62_109
		__local_var_63_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_108))
		_ = __local_var_63_110
		var __t113 gopurs_runtime.Value
		if (result_62_109) != (true) {
			__t113 = gopurs_runtime.Apply(__local_var_63_110, gopurs_runtime.Value{})
		} else {
			__t113 = Get_Data_Unit_unit()
		}
		_unused21_64_112 := __t113
		_ = _unused21_64_112
		__ffi_effect_arg_115 := message_61_108
		__ffi_effect_arg_116 := result_62_109
		_unused120_64_111 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_115, __ffi_effect_arg_116)
		_ = _unused120_64_111
		__local_var_65_117 := gopurs_runtime.Apply(called_59_105, gopurs_runtime.Int(int64(-1))).IntVal
		message_66_118 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(499)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_65_117))
		result_67_119 := (__local_var_65_117) == (int64(499))
		_ = result_67_119
		__local_var_68_120 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_118))
		_ = __local_var_68_120
		var __t123 gopurs_runtime.Value
		if (result_67_119) != (true) {
			__t123 = gopurs_runtime.Apply(__local_var_68_120, gopurs_runtime.Value{})
		} else {
			__t123 = Get_Data_Unit_unit()
		}
		_unused21_69_122 := __t123
		_ = _unused21_69_122
		__ffi_effect_arg_125 := message_66_118
		__ffi_effect_arg_126 := result_67_119
		_unused125_69_121 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_125, __ffi_effect_arg_126)
		_ = _unused125_69_121
		uncurriedRef_70_127 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeUncurriedBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_129 := gopurs_runtime.AsEffectRef(uncurriedRef_70_127)
		refRd_st_129.Mu.Lock()
		refRd_val_129 := refRd_st_129.Val
		refRd_st_129.Mu.Unlock()
		uncurried_71_128 := refRd_val_129
		pairRef_72_130 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(uncurried_71_128, gopurs_runtime.Int(int64(1))))
		refRd_st_132 := gopurs_runtime.AsEffectRef(pairRef_72_130)
		refRd_st_132.Mu.Lock()
		refRd_val_132 := refRd_st_132.Val
		refRd_st_132.Mu.Unlock()
		pair_73_131 := refRd_val_132
		__local_var_74_133 := gopurs_runtime.UncurriedApp2(pair_73_131, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))).IntVal
		message_75_134 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(324)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_74_133))
		result_76_135 := (__local_var_74_133) == (int64(324))
		_ = result_76_135
		__local_var_77_136 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_134))
		_ = __local_var_77_136
		var __t139 gopurs_runtime.Value
		if (result_76_135) != (true) {
			__t139 = gopurs_runtime.Apply(__local_var_77_136, gopurs_runtime.Value{})
		} else {
			__t139 = Get_Data_Unit_unit()
		}
		_unused21_78_138 := __t139
		_ = _unused21_78_138
		__ffi_effect_arg_141 := message_75_134
		__ffi_effect_arg_142 := result_76_135
		_unused149_78_137 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_141, __ffi_effect_arg_142)
		_ = _unused149_78_137
		__local_var_79_143 := gopurs_runtime.UncurriedApp2(pair_73_131, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(2))).IntVal
		message_80_144 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(234)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_79_143))
		result_81_145 := (__local_var_79_143) == (int64(234))
		_ = result_81_145
		__local_var_82_146 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_80_144))
		_ = __local_var_82_146
		var __t149 gopurs_runtime.Value
		if (result_81_145) != (true) {
			__t149 = gopurs_runtime.Apply(__local_var_82_146, gopurs_runtime.Value{})
		} else {
			__t149 = Get_Data_Unit_unit()
		}
		_unused21_83_148 := __t149
		_ = _unused21_83_148
		__ffi_effect_arg_151 := message_80_144
		__ffi_effect_arg_152 := result_81_145
		_unused157_83_147 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_151, __ffi_effect_arg_152)
		_ = _unused157_83_147
		__local_var_84_153 := gopurs_runtime.UncurriedApp2(gopurs_runtime.Apply(uncurried_71_128, gopurs_runtime.Int(int64(1))), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(-2))).IntVal
		message_85_154 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-176)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_84_153))
		result_86_155 := (__local_var_84_153) == (int64(-176))
		_ = result_86_155
		__local_var_87_156 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_85_154))
		_ = __local_var_87_156
		var __t159 gopurs_runtime.Value
		if (result_86_155) != (true) {
			__t159 = gopurs_runtime.Apply(__local_var_87_156, gopurs_runtime.Value{})
		} else {
			__t159 = Get_Data_Unit_unit()
		}
		_unused21_88_158 := __t159
		_ = _unused21_88_158
		__ffi_effect_arg_161 := message_85_154
		__ffi_effect_arg_162 := result_86_155
		_unused165_88_157 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_161, __ffi_effect_arg_162)
		_ = _unused165_88_157
		typeAppRef_89_163 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeTypeAppBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_165 := gopurs_runtime.AsEffectRef(typeAppRef_89_163)
		refRd_st_165.Mu.Lock()
		refRd_val_165 := refRd_st_165.Val
		refRd_st_165.Mu.Unlock()
		typeApp_90_164 := refRd_val_165
		recordRef_91_166 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(typeApp_90_164, gopurs_runtime.Int(int64(7))))
		refRd_st_168 := gopurs_runtime.AsEffectRef(recordRef_91_166)
		refRd_st_168.Mu.Lock()
		refRd_val_168 := refRd_st_168.Val
		refRd_st_168.Mu.Unlock()
		record_92_167 := refRd_val_168
		__local_var_93_169 := GRec_Main_2487333797{int64(10), int64(2)}
		__local_var_94_170 := gopurs_runtime.Apply(record_92_167, gopurs_runtime.Int(int64(2)))
		__callback_fn_172 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_173 := __local_var_93_169
		__callback_fn_174 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_175 := __local_var_94_170
		message_95_171 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2487333797) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_173)
			}
			return gopurs_runtime.Apply(__callback_fn_172, BoxRec_Main_2487333797(__callback_arg_173))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2487333797) gopurs_runtime.Value](__callback_fn_172)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_174, __callback_arg_175).StrVal())
		result_96_176 := ((gopurs_runtime.RecordGet(__local_var_94_170, "left").IntVal) == (__local_var_93_169.P_left)) && ((gopurs_runtime.RecordGet(__local_var_94_170, "right").IntVal) == (__local_var_93_169.P_right))
		_ = result_96_176
		__local_var_97_177 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_95_171))
		_ = __local_var_97_177
		var __t180 gopurs_runtime.Value
		if (result_96_176) != (true) {
			__t180 = gopurs_runtime.Apply(__local_var_97_177, gopurs_runtime.Value{})
		} else {
			__t180 = Get_Data_Unit_unit()
		}
		_unused21_98_179 := __t180
		_ = _unused21_98_179
		__ffi_effect_arg_182 := message_95_171
		__ffi_effect_arg_183 := result_96_176
		_unused186_98_178 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_182, __ffi_effect_arg_183)
		_ = _unused186_98_178
		__local_var_99_184 := GRec_Main_2487333797{int64(10), int64(-5)}
		__local_var_100_185 := gopurs_runtime.Apply(record_92_167, gopurs_runtime.Int(int64(-5)))
		__callback_fn_187 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_188 := __local_var_99_184
		__callback_fn_189 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_190 := __local_var_100_185
		message_101_186 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2487333797) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_188)
			}
			return gopurs_runtime.Apply(__callback_fn_187, BoxRec_Main_2487333797(__callback_arg_188))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2487333797) gopurs_runtime.Value](__callback_fn_187)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_189, __callback_arg_190).StrVal())
		result_102_191 := ((gopurs_runtime.RecordGet(__local_var_100_185, "left").IntVal) == (__local_var_99_184.P_left)) && ((gopurs_runtime.RecordGet(__local_var_100_185, "right").IntVal) == (__local_var_99_184.P_right))
		_ = result_102_191
		__local_var_103_192 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_101_186))
		_ = __local_var_103_192
		var __t194 gopurs_runtime.Value
		if (result_102_191) != (true) {
			__t194 = gopurs_runtime.Apply(__local_var_103_192, gopurs_runtime.Value{})
		} else {
			__t194 = Get_Data_Unit_unit()
		}
		_unused21_104_193 := __t194
		_ = _unused21_104_193
		__ffi_effect_arg_196 := message_101_186
		__ffi_effect_arg_197 := result_102_191
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_196, __ffi_effect_arg_197)
	})
}

//go:noinline
func Call_Main_makeEffectBoundary(count_0 int64, state_1 gopurs_runtime.Value, a_3 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refRd_st_1 := gopurs_runtime.AsEffectRef(state_1)
		refRd_st_1.Mu.Lock()
		refRd_val_1 := refRd_st_1.Val
		refRd_st_1.Mu.Unlock()
		offset_5_0 := refRd_val_1
		refWr_st_3 := gopurs_runtime.AsEffectRef(state_1)
		refWr_st_3.Mu.Lock()
		refWr_st_3.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(offset_5_0.IntVal, int64(1)))
		refWr_st_3.Mu.Unlock()
		return gopurs_runtime.Func(func(b_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(a_3, offset_5_0.IntVal)), b_7.IntVal))
		})
	})
}

func Call_Main_checkEffectBoundary(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		state_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		makerRef_3_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_makeEffectBoundary(), gopurs_runtime.Int(count_0), state_2_0))
		refRd_st_3 := gopurs_runtime.AsEffectRef(makerRef_3_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		maker_4_2 := refRd_val_3
		pendingRef_5_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(maker_4_2, gopurs_runtime.Int(int64(1))))
		refRd_st_6 := gopurs_runtime.AsEffectRef(pendingRef_5_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		pending_6_5 := refRd_val_6
		_ = pending_6_5
		refRd_st_8 := gopurs_runtime.AsEffectRef(state_2_0)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		beforeRun_7_7 := refRd_val_8
		message_8_9 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(beforeRun_7_7.IntVal))
		result_9_10 := (beforeRun_7_7.IntVal) == (int64(10))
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
		_unused28_11_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		_ = _unused28_11_12
		refWr_st_19 := gopurs_runtime.AsEffectRef(state_2_0)
		refWr_st_19.Mu.Lock()
		refWr_st_19.Val = gopurs_runtime.Int(int64(20))
		refWr_st_19.Mu.Unlock()
		first_13_20 := gopurs_runtime.Apply(pending_6_5, gopurs_runtime.Value{})
		_ = first_13_20
		refRd_st_22 := gopurs_runtime.AsEffectRef(state_2_0)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		afterRun_14_21 := refRd_val_22
		message_15_23 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(21)), "\x0aActual:   ", Data_Show_ShowIntImpl(afterRun_14_21.IntVal))
		result_16_24 := (afterRun_14_21.IntVal) == (int64(21))
		_ = result_16_24
		__local_var_17_25 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_23))
		_ = __local_var_17_25
		var __t28 gopurs_runtime.Value
		if (result_16_24) != (true) {
			__t28 = gopurs_runtime.Apply(__local_var_17_25, gopurs_runtime.Value{})
		} else {
			__t28 = Get_Data_Unit_unit()
		}
		_unused21_18_27 := __t28
		_ = _unused21_18_27
		__ffi_effect_arg_30 := message_15_23
		__ffi_effect_arg_31 := result_16_24
		_unused45_18_26 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_30, __ffi_effect_arg_31)
		_ = _unused45_18_26
		refWr_st_33 := gopurs_runtime.AsEffectRef(state_2_0)
		refWr_st_33.Mu.Lock()
		refWr_st_33.Val = gopurs_runtime.Int(int64(100))
		refWr_st_33.Mu.Unlock()
		__local_var_20_34 := gopurs_runtime.Apply(first_13_20, gopurs_runtime.Int(int64(2))).IntVal
		message_21_35 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_20_34))
		result_22_36 := (__local_var_20_34) == (int64(26))
		_ = result_22_36
		__local_var_23_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_35))
		_ = __local_var_23_37
		var __t40 gopurs_runtime.Value
		if (result_22_36) != (true) {
			__t40 = gopurs_runtime.Apply(__local_var_23_37, gopurs_runtime.Value{})
		} else {
			__t40 = Get_Data_Unit_unit()
		}
		_unused21_24_39 := __t40
		_ = _unused21_24_39
		__ffi_effect_arg_42 := message_21_35
		__ffi_effect_arg_43 := result_22_36
		_unused55_24_38 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_42, __ffi_effect_arg_43)
		_ = _unused55_24_38
		__local_var_25_44 := gopurs_runtime.Apply(first_13_20, gopurs_runtime.Int(int64(5))).IntVal
		message_26_45 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(29)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_25_44))
		result_27_46 := (__local_var_25_44) == (int64(29))
		_ = result_27_46
		__local_var_28_47 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_45))
		_ = __local_var_28_47
		var __t50 gopurs_runtime.Value
		if (result_27_46) != (true) {
			__t50 = gopurs_runtime.Apply(__local_var_28_47, gopurs_runtime.Value{})
		} else {
			__t50 = Get_Data_Unit_unit()
		}
		_unused21_29_49 := __t50
		_ = _unused21_29_49
		__ffi_effect_arg_52 := message_26_45
		__ffi_effect_arg_53 := result_27_46
		_unused60_29_48 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_52, __ffi_effect_arg_53)
		_ = _unused60_29_48
		refRd_st_55 := gopurs_runtime.AsEffectRef(state_2_0)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		afterCalls_30_54 := refRd_val_55
		message_31_56 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(100)), "\x0aActual:   ", Data_Show_ShowIntImpl(afterCalls_30_54.IntVal))
		result_32_57 := (afterCalls_30_54.IntVal) == (int64(100))
		_ = result_32_57
		__local_var_33_58 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_56))
		_ = __local_var_33_58
		var __t61 gopurs_runtime.Value
		if (result_32_57) != (true) {
			__t61 = gopurs_runtime.Apply(__local_var_33_58, gopurs_runtime.Value{})
		} else {
			__t61 = Get_Data_Unit_unit()
		}
		_unused21_34_60 := __t61
		_ = _unused21_34_60
		__ffi_effect_arg_63 := message_31_56
		__ffi_effect_arg_64 := result_32_57
		_unused69_34_59 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_63, __ffi_effect_arg_64)
		_ = _unused69_34_59
		second_35_65 := gopurs_runtime.Apply(pending_6_5, gopurs_runtime.Value{})
		_ = second_35_65
		refRd_st_67 := gopurs_runtime.AsEffectRef(state_2_0)
		refRd_st_67.Mu.Lock()
		refRd_val_67 := refRd_st_67.Val
		refRd_st_67.Mu.Unlock()
		afterSecondRun_36_66 := refRd_val_67
		message_37_68 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(101)), "\x0aActual:   ", Data_Show_ShowIntImpl(afterSecondRun_36_66.IntVal))
		result_38_69 := (afterSecondRun_36_66.IntVal) == (int64(101))
		_ = result_38_69
		__local_var_39_70 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_37_68))
		_ = __local_var_39_70
		var __t73 gopurs_runtime.Value
		if (result_38_69) != (true) {
			__t73 = gopurs_runtime.Apply(__local_var_39_70, gopurs_runtime.Value{})
		} else {
			__t73 = Get_Data_Unit_unit()
		}
		_unused21_40_72 := __t73
		_ = _unused21_40_72
		__ffi_effect_arg_75 := message_37_68
		__ffi_effect_arg_76 := result_38_69
		_unused81_40_71 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_75, __ffi_effect_arg_76)
		_ = _unused81_40_71
		__local_var_41_77 := gopurs_runtime.Apply(second_35_65, gopurs_runtime.Int(int64(2))).IntVal
		message_42_78 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(106)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_41_77))
		result_43_79 := (__local_var_41_77) == (int64(106))
		_ = result_43_79
		__local_var_44_80 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_78))
		_ = __local_var_44_80
		var __t82 gopurs_runtime.Value
		if (result_43_79) != (true) {
			__t82 = gopurs_runtime.Apply(__local_var_44_80, gopurs_runtime.Value{})
		} else {
			__t82 = Get_Data_Unit_unit()
		}
		_unused21_45_81 := __t82
		_ = _unused21_45_81
		__ffi_effect_arg_84 := message_42_78
		__ffi_effect_arg_85 := result_43_79
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_84, __ffi_effect_arg_85)
	})
}

func Cap1_Main_0(__eta_1_7 int64, _ gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(__eta_1_7)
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
