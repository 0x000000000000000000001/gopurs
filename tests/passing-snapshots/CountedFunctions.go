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
		applied__3466805691_4_4 := gopurs_runtime.Apply(saved__4066693242_3_3, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntSub(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(value_4.IntVal, int64(3)), int64(7)))
		}), func(value_4 int64) int64 {
			return gopurs_runtime.IntSub(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(value_4, int64(3)), int64(7))
		}))
		__local_var_5_5 := gopurs_runtime.Apply(applied__3466805691_4_4, gopurs_runtime.Int(int64(11))).IntVal
		result_6_6 := (__local_var_5_5) == (int64(611))
		_ = result_6_6
		message_7_7 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(611)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_5_5))
		__local_var_8_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_7))
		_ = __local_var_8_8
		var __t11 gopurs_runtime.Value
		if (result_6_6) != (true) {
			__t11 = gopurs_runtime.Apply(__local_var_8_8, gopurs_runtime.Value{})
		} else {
			__t11 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_10 := __t11
		_ = _dollar___unused_9_10
		_dollar___unused_9_9 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_7_7), gopurs_runtime.Bool(result_6_6), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		__local_var_10_12 := gopurs_runtime.Apply(applied__3466805691_4_4, gopurs_runtime.Int(int64(11))).IntVal
		result_11_13 := (__local_var_10_12) == (int64(611))
		_ = result_11_13
		message_12_14 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(611)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_10_12))
		__local_var_13_15 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_14))
		_ = __local_var_13_15
		var __t18 gopurs_runtime.Value
		if (result_11_13) != (true) {
			__t18 = gopurs_runtime.Apply(__local_var_13_15, gopurs_runtime.Value{})
		} else {
			__t18 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_17 := __t18
		_ = _dollar___unused_14_17
		_dollar___unused_14_16 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_12_14), gopurs_runtime.Bool(result_11_13), gopurs_runtime.Value{})
		_ = _dollar___unused_14_16
		__local_var_15_19 := gopurs_runtime.Apply(applied__3466805691_4_4, gopurs_runtime.Int(int64(15))).IntVal
		result_16_20 := (__local_var_15_19) == (int64(935))
		_ = result_16_20
		message_17_21 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(935)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_15_19))
		__local_var_18_22 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_21))
		_ = __local_var_18_22
		var __t25 gopurs_runtime.Value
		if (result_16_20) != (true) {
			__t25 = gopurs_runtime.Apply(__local_var_18_22, gopurs_runtime.Value{})
		} else {
			__t25 = Get_Data_Unit_unit()
		}
		_dollar___unused_19_24 := __t25
		_ = _dollar___unused_19_24
		_dollar___unused_19_23 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_17_21), gopurs_runtime.Bool(result_16_20), gopurs_runtime.Value{})
		_ = _dollar___unused_19_23
		__local_var_20_26 := func() gopurs_runtime.Value {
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
		result_21_27 := (__local_var_20_26) == (int64(19))
		_ = result_21_27
		message_22_28 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(19)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_20_26))
		__local_var_23_29 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_28))
		_ = __local_var_23_29
		var __t32 gopurs_runtime.Value
		if (result_21_27) != (true) {
			__t32 = gopurs_runtime.Apply(__local_var_23_29, gopurs_runtime.Value{})
		} else {
			__t32 = Get_Data_Unit_unit()
		}
		_dollar___unused_24_31 := __t32
		_ = _dollar___unused_24_31
		_dollar___unused_24_30 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_22_28), gopurs_runtime.Bool(result_21_27), gopurs_runtime.Value{})
		_ = _dollar___unused_24_30
		__local_var_25_33 := gopurs_runtime.Apply2(Call_Main_repeatStep(gopurs_runtime.IntSub(count_2_1.IntVal, int64(4))), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_25 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(999))
		}), func(v_25 int64) int64 {
			return int64(999)
		}), gopurs_runtime.Int(int64(11))).IntVal
		result_26_34 := (__local_var_25_33) == (int64(11))
		_ = result_26_34
		message_27_35 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(11)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_25_33))
		__local_var_28_36 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_35))
		_ = __local_var_28_36
		var __t39 gopurs_runtime.Value
		if (result_26_34) != (true) {
			__t39 = gopurs_runtime.Apply(__local_var_28_36, gopurs_runtime.Value{})
		} else {
			__t39 = Get_Data_Unit_unit()
		}
		_dollar___unused_29_38 := __t39
		_ = _dollar___unused_29_38
		_dollar___unused_29_37 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_27_35), gopurs_runtime.Bool(result_26_34), gopurs_runtime.Value{})
		_ = _dollar___unused_29_37
		__local_var_30_40 := gopurs_runtime.Apply2(Call_Main_repeatStep(count_2_1.IntVal), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_30 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntNegate(value_30.IntVal))
		}), func(value_30 int64) int64 {
			return gopurs_runtime.IntNegate(value_30)
		}), gopurs_runtime.Int(int64(0))).IntVal
		result_31_41 := (__local_var_30_40) == (int64(0))
		_ = result_31_41
		message_32_42 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_30_40))
		__local_var_33_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_42))
		_ = __local_var_33_43
		var __t46 gopurs_runtime.Value
		if (result_31_41) != (true) {
			__t46 = gopurs_runtime.Apply(__local_var_33_43, gopurs_runtime.Value{})
		} else {
			__t46 = Get_Data_Unit_unit()
		}
		_dollar___unused_34_45 := __t46
		_ = _dollar___unused_34_45
		_dollar___unused_34_44 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_32_42), gopurs_runtime.Bool(result_31_41), gopurs_runtime.Value{})
		_ = _dollar___unused_34_44
		__local_var_35_47 := func() gopurs_runtime.Value {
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
		result_36_48 := (__local_var_35_47) == (int64(29))
		_ = result_36_48
		message_37_49 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(29)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_35_47))
		__local_var_38_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_37_49))
		_ = __local_var_38_50
		var __t53 gopurs_runtime.Value
		if (result_36_48) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_38_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_dollar___unused_39_52 := __t53
		_ = _dollar___unused_39_52
		_dollar___unused_39_51 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_37_49), gopurs_runtime.Bool(result_36_48), gopurs_runtime.Value{})
		_ = _dollar___unused_39_51
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
