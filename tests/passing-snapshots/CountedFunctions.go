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
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatStep(v_0_box.IntVal)
	})
}

func Get_Main_repeatWithCounter() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatWithCounter(v_0_box.IntVal)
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
		saved__4066693242_3_3 := Call_Main_repeatStep(count_2_1.IntVal)
		__native_fn_5 := func(value_4 int64) int64 {
			return gopurs_runtime.IntSub(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(value_4, int64(3)), int64(7))
		}
		applied__3466805691_4_4 := gopurs_runtime.Apply(saved__4066693242_3_3, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_5(value_4.IntVal))
		}), __native_fn_5))
		__local_var_5_6 := gopurs_runtime.Apply(applied__3466805691_4_4, gopurs_runtime.Int(int64(11))).IntVal
		result_6_7 := (__local_var_5_6) == (int64(611))
		_ = result_6_7
		message_7_8 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(611)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_5_6))
		__local_var_8_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_8))
		_ = __local_var_8_9
		var __t12 gopurs_runtime.Value
		if (result_6_7) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_8_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_11 := __t12
		_ = _dollar___unused_9_11
		__ffi_effect_arg_14 := message_7_8
		__ffi_effect_arg_15 := result_6_7
		_dollar___unused_9_10 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _dollar___unused_9_10
		__local_var_10_16 := gopurs_runtime.Apply(applied__3466805691_4_4, gopurs_runtime.Int(int64(11))).IntVal
		result_11_17 := (__local_var_10_16) == (int64(611))
		_ = result_11_17
		message_12_18 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(611)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_10_16))
		__local_var_13_19 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_18))
		_ = __local_var_13_19
		var __t22 gopurs_runtime.Value
		if (result_11_17) != (true) {
			__t22 = gopurs_runtime.Apply(__local_var_13_19, gopurs_runtime.Value{})
		} else {
			__t22 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_21 := __t22
		_ = _dollar___unused_14_21
		__ffi_effect_arg_24 := message_12_18
		__ffi_effect_arg_25 := result_11_17
		_dollar___unused_14_20 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_24, __ffi_effect_arg_25)
		_ = _dollar___unused_14_20
		__local_var_15_26 := gopurs_runtime.Apply(applied__3466805691_4_4, gopurs_runtime.Int(int64(15))).IntVal
		result_16_27 := (__local_var_15_26) == (int64(935))
		_ = result_16_27
		message_17_28 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(935)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_15_26))
		__local_var_18_29 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_28))
		_ = __local_var_18_29
		var __t32 gopurs_runtime.Value
		if (result_16_27) != (true) {
			__t32 = gopurs_runtime.Apply(__local_var_18_29, gopurs_runtime.Value{})
		} else {
			__t32 = Get_Data_Unit_unit()
		}
		_dollar___unused_19_31 := __t32
		_ = _dollar___unused_19_31
		__ffi_effect_arg_34 := message_17_28
		__ffi_effect_arg_35 := result_16_27
		_dollar___unused_19_30 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_34, __ffi_effect_arg_35)
		_ = _dollar___unused_19_30
		__local_var_20_36 := func() gopurs_runtime.Value {
			__fn := saved__4066693242_3_3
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
		result_21_37 := (__local_var_20_36) == (int64(19))
		_ = result_21_37
		message_22_38 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(19)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_20_36))
		__local_var_23_39 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_38))
		_ = __local_var_23_39
		var __t42 gopurs_runtime.Value
		if (result_21_37) != (true) {
			__t42 = gopurs_runtime.Apply(__local_var_23_39, gopurs_runtime.Value{})
		} else {
			__t42 = Get_Data_Unit_unit()
		}
		_dollar___unused_24_41 := __t42
		_ = _dollar___unused_24_41
		__ffi_effect_arg_44 := message_22_38
		__ffi_effect_arg_45 := result_21_37
		_dollar___unused_24_40 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_44, __ffi_effect_arg_45)
		_ = _dollar___unused_24_40
		__native_fn_47 := func(v_25 int64) int64 {
			return int64(999)
		}
		__local_var_25_46 := gopurs_runtime.Apply2(Call_Main_repeatStep(gopurs_runtime.IntSub(count_2_1.IntVal, int64(4))), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_25 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_47(v_25.IntVal))
		}), __native_fn_47), gopurs_runtime.Int(int64(11))).IntVal
		result_26_48 := (__local_var_25_46) == (int64(11))
		_ = result_26_48
		message_27_49 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(11)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_25_46))
		__local_var_28_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_49))
		_ = __local_var_28_50
		var __t53 gopurs_runtime.Value
		if (result_26_48) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_28_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_dollar___unused_29_52 := __t53
		_ = _dollar___unused_29_52
		__ffi_effect_arg_55 := message_27_49
		__ffi_effect_arg_56 := result_26_48
		_dollar___unused_29_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _dollar___unused_29_51
		__native_fn_58 := func(value_30 int64) int64 {
			return gopurs_runtime.IntNegate(value_30)
		}
		__local_var_30_57 := gopurs_runtime.Apply2(Call_Main_repeatStep(count_2_1.IntVal), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_30 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_58(value_30.IntVal))
		}), __native_fn_58), gopurs_runtime.Int(int64(0))).IntVal
		result_31_59 := (__local_var_30_57) == (int64(0))
		_ = result_31_59
		message_32_60 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_30_57))
		__local_var_33_61 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_60))
		_ = __local_var_33_61
		var __t64 gopurs_runtime.Value
		if (result_31_59) != (true) {
			__t64 = gopurs_runtime.Apply(__local_var_33_61, gopurs_runtime.Value{})
		} else {
			__t64 = Get_Data_Unit_unit()
		}
		_dollar___unused_34_63 := __t64
		_ = _dollar___unused_34_63
		__ffi_effect_arg_66 := message_32_60
		__ffi_effect_arg_67 := result_31_59
		_dollar___unused_34_62 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_66, __ffi_effect_arg_67)
		_ = _dollar___unused_34_62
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
		result_36_69 := (__local_var_35_68) == (int64(29))
		_ = result_36_69
		message_37_70 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(29)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_35_68))
		__local_var_38_71 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_37_70))
		_ = __local_var_38_71
		var __t74 gopurs_runtime.Value
		if (result_36_69) != (true) {
			__t74 = gopurs_runtime.Apply(__local_var_38_71, gopurs_runtime.Value{})
		} else {
			__t74 = Get_Data_Unit_unit()
		}
		_dollar___unused_39_73 := __t74
		_ = _dollar___unused_39_73
		__ffi_effect_arg_76 := message_37_70
		__ffi_effect_arg_77 := result_36_69
		_dollar___unused_39_72 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_76, __ffi_effect_arg_77)
		_ = _dollar___unused_39_72
		__ffi_effect_arg_79 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_79)
	})
}

func Call_Main_identityStep(v_0 func(int64) int64, value_1 int64) int64 {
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
func Call_Main___gopurs_cold_counted_repeatStep(v_0_loop int64) gopurs_runtime.Value {
	var v_0 int64 = v_0_loop
	_ = v_0
	{
		if (v_0) >= (int64(0)) {
			return func() gopurs_runtime.Value {
				if (v_0) >= (int64(0)) {
					return gopurs_runtime.CountedIntIteratorValue(v_0)
				}
				return gopurs_runtime.Func2(func(step_2 gopurs_runtime.Value, value_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Int(Call_Main_repeatStep__gopurs_counted_function_0(v_0, step_2, value_3.IntVal))
				})
			}()
		}
	}
	{
		{
			if (v_0) == (int64(0)) {
				return Get_Main_identityStep()
			}
		}
		{
			previous__4066693242_1_0 := Call_Main_repeatStep(gopurs_runtime.IntSub(v_0, int64(1)))
			return func() gopurs_runtime.Value {
				if ((previous__4066693242_1_0.Type) == (gopurs_runtime.TypeCountedIntIter)) && ((uint64(previous__4066693242_1_0.IntVal)) < ((1) << (62))) {
					return gopurs_runtime.CountedIntIteratorValue((previous__4066693242_1_0.IntVal) + (int64(1)))
				}
				return gopurs_runtime.SuccCountedIterOuterSlow(previous__4066693242_1_0)
			}()
		}
	}
}

func Call_Main_repeatStep(v_0_loop int64) gopurs_runtime.Value {
	if (v_0_loop) >= (int64(0)) {
		return gopurs_runtime.CountedIntIteratorValue(v_0_loop)
	}
	return Call_Main___gopurs_cold_counted_repeatStep(v_0_loop)
}

func Call_Main_repeatWithCounter(v_0 int64) gopurs_runtime.Value {
	{
		if (v_0) == (int64(0)) {
			return Get_Main_identityStep()
		}
	}
	{
		previous__4066693242_1_0 := Call_Main_repeatWithCounter(gopurs_runtime.IntSub(v_0, int64(1)))
		return gopurs_runtime.Func2(func(step_2 gopurs_runtime.Value, value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(step_2, gopurs_runtime.Int(gopurs_runtime.Apply2(previous__4066693242_1_0, step_2, gopurs_runtime.Int(value_3.IntVal)).IntVal)).IntVal, v_0))
		})
	}
}
