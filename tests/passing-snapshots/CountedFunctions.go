package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_identityStep gopurs_runtime.Value
var once_Main_identityStep sync.Once

func Get_Main_identityStep() gopurs_runtime.Value {
	once_Main_identityStep.Do(func() {
		cache_Main_identityStep = gopurs_runtime.CountedIntIteratorValue(int64(0))
	})
	return cache_Main_identityStep
}

func Get_Main_repeatStep__gopurs_counted_function_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(remaining_0_box gopurs_runtime.Value, callback_1_box gopurs_runtime.Value, result_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatStep__gopurs_counted_function_0(remaining_0_box.IntVal, callback_1_box, result_2_box.IntVal))
	})
}

func Get_Main_repeatStep() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatStep(_dollar_clause0_0_box.IntVal)
	})
}

func Get_Main_repeatWithCounter() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatWithCounter(_dollar_clause0_0_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		countRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(4)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(countRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		count_2_1 := refRd_val_2
		saved_3_3 := Call_Main_repeatStep(count_2_1.IntVal)
		__native_fn_5 := func(value_4 int64) int64 {
			return gopurs_runtime.IntSub(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(value_4, int64(3)), int64(7))
		}
		applied_4_4 := gopurs_runtime.Apply(saved_3_3, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_5(value_4.IntVal))
		}), __native_fn_5))
		__local_var_5_6 := gopurs_runtime.Apply(applied_4_4, gopurs_runtime.Int(int64(11))).IntVal
		message_6_7 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(611)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_5_6))
		result_7_8 := (__local_var_5_6) == (int64(611))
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
		_unused16_9_10 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _unused16_9_10
		__local_var_10_16 := gopurs_runtime.Apply(applied_4_4, gopurs_runtime.Int(int64(11))).IntVal
		message_11_17 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(611)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_10_16))
		result_12_18 := (__local_var_10_16) == (int64(611))
		_ = result_12_18
		__local_var_13_19 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_17))
		_ = __local_var_13_19
		var __t22 gopurs_runtime.Value
		if (result_12_18) != (true) {
			__t22 = gopurs_runtime.Apply(__local_var_13_19, gopurs_runtime.Value{})
		} else {
			__t22 = Get_Data_Unit_unit()
		}
		_unused21_14_21 := __t22
		_ = _unused21_14_21
		__ffi_effect_arg_24 := message_11_17
		__ffi_effect_arg_25 := result_12_18
		_unused21_14_20 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_24, __ffi_effect_arg_25)
		_ = _unused21_14_20
		__local_var_15_26 := gopurs_runtime.Apply(applied_4_4, gopurs_runtime.Int(int64(15))).IntVal
		message_16_27 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(935)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_15_26))
		result_17_28 := (__local_var_15_26) == (int64(935))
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
		_unused26_19_30 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_34, __ffi_effect_arg_35)
		_ = _unused26_19_30
		__local_var_20_36 := func() gopurs_runtime.Value {
			__fn := saved_3_3
			__delta := int64(2)
			__seed := gopurs_runtime.Int(int64(11))
			if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
				if (__fn.IntVal) == (int64(0)) {
					return __seed
				}
				return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
			}
			return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
		}().IntVal
		message_21_37 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(19)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_20_36))
		result_22_38 := (__local_var_20_36) == (int64(19))
		_ = result_22_38
		__local_var_23_39 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_37))
		_ = __local_var_23_39
		var __t42 gopurs_runtime.Value
		if (result_22_38) != (true) {
			__t42 = gopurs_runtime.Apply(__local_var_23_39, gopurs_runtime.Value{})
		} else {
			__t42 = Get_Data_Unit_unit()
		}
		_unused21_24_41 := __t42
		_ = _unused21_24_41
		__ffi_effect_arg_44 := message_21_37
		__ffi_effect_arg_45 := result_22_38
		_unused32_24_40 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_44, __ffi_effect_arg_45)
		_ = _unused32_24_40
		__native_fn_47 := func(_unused38_25 int64) int64 {
			return int64(999)
		}
		__local_var_25_46 := gopurs_runtime.Apply2(Call_Main_repeatStep(gopurs_runtime.IntSub(count_2_1.IntVal, int64(4))), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_unused38_25 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_47(_unused38_25.IntVal))
		}), __native_fn_47), gopurs_runtime.Int(int64(11))).IntVal
		message_26_48 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(11)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_25_46))
		result_27_49 := (__local_var_25_46) == (int64(11))
		_ = result_27_49
		__local_var_28_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_48))
		_ = __local_var_28_50
		var __t53 gopurs_runtime.Value
		if (result_27_49) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_28_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_unused21_29_52 := __t53
		_ = _unused21_29_52
		__ffi_effect_arg_55 := message_26_48
		__ffi_effect_arg_56 := result_27_49
		_unused39_29_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _unused39_29_51
		__native_fn_58 := func(value_30 int64) int64 {
			return gopurs_runtime.IntNegate(value_30)
		}
		__local_var_30_57 := gopurs_runtime.Apply2(Call_Main_repeatStep(count_2_1.IntVal), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_30 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_58(value_30.IntVal))
		}), __native_fn_58), gopurs_runtime.Int(int64(0))).IntVal
		message_31_59 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_30_57))
		result_32_60 := (__local_var_30_57) == (int64(0))
		_ = result_32_60
		__local_var_33_61 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_59))
		_ = __local_var_33_61
		var __t64 gopurs_runtime.Value
		if (result_32_60) != (true) {
			__t64 = gopurs_runtime.Apply(__local_var_33_61, gopurs_runtime.Value{})
		} else {
			__t64 = Get_Data_Unit_unit()
		}
		_unused21_34_63 := __t64
		_ = _unused21_34_63
		__ffi_effect_arg_66 := message_31_59
		__ffi_effect_arg_67 := result_32_60
		_unused45_34_62 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_66, __ffi_effect_arg_67)
		_ = _unused45_34_62
		__local_var_35_68 := func() gopurs_runtime.Value {
			__fn := Call_Main_repeatWithCounter(count_2_1.IntVal)
			__delta := int64(2)
			__seed := gopurs_runtime.Int(int64(11))
			if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
				if (__fn.IntVal) == (int64(0)) {
					return __seed
				}
				return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
			}
			return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
		}().IntVal
		message_36_69 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(29)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_35_68))
		result_37_70 := (__local_var_35_68) == (int64(29))
		_ = result_37_70
		__local_var_38_71 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_69))
		_ = __local_var_38_71
		var __t74 gopurs_runtime.Value
		if (result_37_70) != (true) {
			__t74 = gopurs_runtime.Apply(__local_var_38_71, gopurs_runtime.Value{})
		} else {
			__t74 = Get_Data_Unit_unit()
		}
		_unused21_39_73 := __t74
		_ = _unused21_39_73
		__ffi_effect_arg_76 := message_36_69
		__ffi_effect_arg_77 := result_37_70
		_unused51_39_72 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_76, __ffi_effect_arg_77)
		_ = _unused51_39_72
		__ffi_effect_arg_79 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_79)
	})
}

func Call_Main_identityStep(_unused0_0 func(int64) int64, value_1 int64) int64 {
	return value_1
}

func Call_Main_repeatStep__gopurs_counted_function_0(remaining_0_loop int64, callback_1_loop gopurs_runtime.Value, result_2_loop int64) int64 {
	if (remaining_0_loop) >= (int64(0)) {
		return gopurs_runtime.CountedIntApply(remaining_0_loop, callback_1_loop, result_2_loop)
	}
	if (remaining_0_loop) == (int64(int32(remaining_0_loop))) {
		remaining_0_loop := int32(remaining_0_loop)
	repeatStep__gopurs_counted_function_0__i32:
		for {
			if false {
				continue repeatStep__gopurs_counted_function_0__i32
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
				continue repeatStep__gopurs_counted_function_0__i32
			}
		}
	} else {
	repeatStep__gopurs_counted_function_0:
		for {
			if false {
				continue repeatStep__gopurs_counted_function_0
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
				continue repeatStep__gopurs_counted_function_0
			}
		}
	}
}

//go:noinline
func Call_Main___gopurs_cold_counted_repeatStep(_dollar_clause0_0_loop int64) gopurs_runtime.Value {
	var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
	_ = _dollar_clause0_0
	{
		if (_dollar_clause0_0) >= (int64(0)) {
			return func() gopurs_runtime.Value {
				if (_dollar_clause0_0) >= (int64(0)) {
					return gopurs_runtime.CountedIntIteratorValue(_dollar_clause0_0)
				}
				return gopurs_runtime.Func2(func(step_2 gopurs_runtime.Value, value_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Int(Call_Main_repeatStep__gopurs_counted_function_0(_dollar_clause0_0, step_2, value_3.IntVal))
				})
			}()
		}
	}
	{
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return Get_Main_identityStep()
			}
		}
		{
			previous_1_0 := Call_Main_repeatStep(gopurs_runtime.IntSub(_dollar_clause0_0, int64(1)))
			return func() gopurs_runtime.Value {
				if ((previous_1_0.Type) == (gopurs_runtime.TypeCountedIntIter)) && ((uint64(previous_1_0.IntVal)) < ((1) << (62))) {
					return gopurs_runtime.CountedIntIteratorValue((previous_1_0.IntVal) + (int64(1)))
				}
				return gopurs_runtime.SuccCountedIterOuterSlow(previous_1_0)
			}()
		}
	}
}

func Call_Main_repeatStep(_dollar_clause0_0_loop int64) gopurs_runtime.Value {
	if (_dollar_clause0_0_loop) >= (int64(0)) {
		return gopurs_runtime.CountedIntIteratorValue(_dollar_clause0_0_loop)
	}
	return Call_Main___gopurs_cold_counted_repeatStep(_dollar_clause0_0_loop)
}

func Call_Main_repeatWithCounter(_dollar_clause0_0 int64) gopurs_runtime.Value {
	{
		if (_dollar_clause0_0) == (int64(0)) {
			return Get_Main_identityStep()
		}
	}
	{
		previous_1_0 := Call_Main_repeatWithCounter(gopurs_runtime.IntSub(_dollar_clause0_0, int64(1)))
		return gopurs_runtime.Func2(func(step_2 gopurs_runtime.Value, value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(step_2, gopurs_runtime.Int(gopurs_runtime.Apply2(previous_1_0, step_2, gopurs_runtime.Int(value_3.IntVal)).IntVal)).IntVal, _dollar_clause0_0))
		})
	}
}
