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

var cache_Main_rightIsSymbol gopurs_runtime.Value
var once_Main_rightIsSymbol sync.Once

func Get_Main_rightIsSymbol() gopurs_runtime.Value {
	once_Main_rightIsSymbol.Do(func() {
		cache_Main_rightIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("right", 5)
		}))
	})
	return cache_Main_rightIsSymbol
}

var cache_Main_leftIsSymbol gopurs_runtime.Value
var once_Main_leftIsSymbol sync.Once

func Get_Main_leftIsSymbol() gopurs_runtime.Value {
	once_Main_leftIsSymbol.Do(func() {
		cache_Main_leftIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("left", 4)
		}))
	})
	return cache_Main_leftIsSymbol
}

func Call_Main_eqRec___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return ((gopurs_runtime.RecordGet(ra_0, "left").IntVal) == (gopurs_runtime.RecordGet(rb_1, "left").IntVal)) && ((gopurs_runtime.RecordGet(ra_0, "right").IntVal) == (gopurs_runtime.RecordGet(rb_1, "right").IntVal))
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqRec___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqRec
}

var cache_Main_showRecord gopurs_runtime.Value
var once_Main_showRecord sync.Once

func Get_Main_showRecord() gopurs_runtime.Value {
	once_Main_showRecord.Do(func() {
		cache_Main_showRecord = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_leftIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rightIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main_showRecord
}

func Get_Main_squarePlusOne() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_squarePlusOne(value_0_box.IntVal))
	})
}

func Get_Main_repeatEffects__gopurs_eta_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, __eta_0_6_box gopurs_runtime.Value, __eta_1_7_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatEffects__gopurs_eta_0(v_0_box.IntVal, __eta_0_6_box, __eta_1_7_box.IntVal)
	})
}

func Get_Main_repeatEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_8_box gopurs_runtime.Value, __eta_0_9_box gopurs_runtime.Value, __eta_1_10_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatEffects(v_8_box.IntVal, __eta_0_9_box, __eta_1_10_box.IntVal)
	})
}

func Get_Main_repeatApply__gopurs_counted_function_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(remaining_0_box gopurs_runtime.Value, callback_1_box gopurs_runtime.Value, result_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_counted_function_0(remaining_0_box.IntVal, callback_1_box, result_2_box.IntVal))
	})
}

func Get_Main_repeatApply__gopurs_eta_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, __eta_0_4_box gopurs_runtime.Value, __eta_1_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(v_0_box.IntVal, __eta_0_4_box, __eta_1_5_box.IntVal))
	})
}

func Get_Main_repeatApply() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_6_box gopurs_runtime.Value, __eta_0_7_box gopurs_runtime.Value, __eta_1_8_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatApply(v_6_box.IntVal, __eta_0_7_box, __eta_1_8_box.IntVal))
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

func Get_Main_makeRecursiveBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeRecursiveBoundary(count_0_box.IntVal, a_2_box.IntVal)
	})
}

func Get_Main_makeLetBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeLetBoundary(count_0_box.IntVal, a_2_box.IntVal)
	})
}

func Get_Main_makeEffectBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(count_0_box gopurs_runtime.Value, state_1_box gopurs_runtime.Value, a_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeEffectBoundary(count_0_box.IntVal, state_1_box, a_3_box.IntVal)
	})
}

func Get_Main_makeCallBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(count_0_box gopurs_runtime.Value, factory_1_box gopurs_runtime.Value, a_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeCallBoundary(count_0_box.IntVal, factory_1_box, a_3_box.IntVal)
	})
}

func Get_Main_makeBranchBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeBranchBoundary(count_0_box.IntVal, a_2_box.IntVal)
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

func Get_Main_checkPartialApplications() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkPartialApplications(count_0_box.IntVal)
	})
}

func Get_Main_checkEffectOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkEffectOrder(count_0_box.IntVal)
	})
}

func Get_Main_checkEffectBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkEffectBoundary(count_0_box.IntVal)
	})
}

func Get_Main_checkBoundaries() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkBoundaries(count_0_box.IntVal)
	})
}

func Get_Main_checkArities() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkArities(count_0_box.IntVal)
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
		_dollar___unused_7_9 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(0), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_7_9
		_dollar___unused_8_10 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(1), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_8_10
		_dollar___unused_9_11 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(2), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_9_11
		_dollar___unused_10_12 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_3.IntVal, step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		_dollar___unused_11_13 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_3.IntVal, int64(0), seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_11_13
		_dollar___unused_12_14 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_3.IntVal, int64(2), int64(0)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_14
		_dollar___unused_13_15 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(3), int64(2), int64(-4)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_15
		__local_var_14_16 := gopurs_runtime.IntAdd(seed_5_5.IntVal, gopurs_runtime.IntMul(gopurs_runtime.IntAdd(depth_4_3.IntVal, int64(2)), step_6_7.IntVal))
		__local_var_15_17 := Call_Main_composeRepeats(depth_4_3.IntVal, int64(2), func(value_15 int64) int64 {
			return gopurs_runtime.IntAdd(value_15, step_6_7.IntVal)
		}, seed_5_5.IntVal)
		result_16_18 := (__local_var_15_17) == (__local_var_14_16)
		_ = result_16_18
		message_17_19 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_14_16), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_15_17))
		__local_var_18_20 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_19))
		_ = __local_var_18_20
		var __t23 gopurs_runtime.Value
		if (result_16_18) != (true) {
			__t23 = gopurs_runtime.Apply(__local_var_18_20, gopurs_runtime.Value{})
		} else {
			__t23 = Get_Data_Unit_unit()
		}
		_dollar___unused_19_22 := __t23
		_ = _dollar___unused_19_22
		_dollar___unused_19_21 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_17_19), gopurs_runtime.Bool(result_16_18), gopurs_runtime.Value{})
		_ = _dollar___unused_19_21
		__local_var_20_24 := Call_Main_composeRepeats(int64(0), int64(0), func(value_20 int64) int64 {
			return gopurs_runtime.IntAdd(value_20, step_6_7.IntVal)
		}, seed_5_5.IntVal)
		result_21_25 := (__local_var_20_24) == (seed_5_5.IntVal)
		_ = result_21_25
		message_22_26 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(seed_5_5.IntVal), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_20_24))
		__local_var_23_27 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_26))
		_ = __local_var_23_27
		var __t30 gopurs_runtime.Value
		if (result_21_25) != (true) {
			__t30 = gopurs_runtime.Apply(__local_var_23_27, gopurs_runtime.Value{})
		} else {
			__t30 = Get_Data_Unit_unit()
		}
		_dollar___unused_24_29 := __t30
		_ = _dollar___unused_24_29
		_dollar___unused_24_28 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_22_26), gopurs_runtime.Bool(result_21_25), gopurs_runtime.Value{})
		_ = _dollar___unused_24_28
		smallDepthRef_25_31 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		refRd_st_33 := gopurs_runtime.AsEffectRef(smallDepthRef_25_31)
		refRd_st_33.Mu.Lock()
		refRd_val_33 := refRd_st_33.Val
		refRd_st_33.Mu.Unlock()
		smallDepth_26_32 := refRd_val_33
		_dollar___unused_27_34 := gopurs_runtime.Apply(Call_Main_checkPartialApplications(smallDepth_26_32.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_27_34
		_dollar___unused_28_35 := gopurs_runtime.Apply(Call_Main_checkEffectOrder(smallDepth_26_32.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_28_35
		_dollar___unused_29_36 := gopurs_runtime.Apply(Call_Main_checkArities(smallDepth_26_32.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_29_36
		_dollar___unused_30_37 := gopurs_runtime.Apply(Call_Main_checkBoundaries(smallDepth_26_32.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_30_37
		_dollar___unused_31_38 := gopurs_runtime.Apply(Call_Main_checkEffectBoundary(smallDepth_26_32.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_31_38
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_squarePlusOne(value_0 int64) int64 {
	return gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_0, value_0), int64(1))
}

func Exec_Main_repeatEffects__gopurs_eta_0(v_0 int64, __eta_0_6 gopurs_runtime.Value, __eta_1_7 int64) int64 {
	{
		if (v_0) == (int64(0)) {
			return __eta_1_7
		}
	}
	{
		__pfn_0_0 := gopurs_runtime.IntSub(v_0, int64(1))
		__local_var_4_1 := Call_Main_repeatEffects(__pfn_0_0, __eta_0_6, __eta_1_7)
		__local_var_5_2 := gopurs_runtime.Apply(__local_var_4_1, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_0_6, __local_var_5_2, gopurs_runtime.Value{}).IntVal
	}
}

func Call_Main_repeatEffects__gopurs_eta_0(v_0 int64, __eta_0_6 gopurs_runtime.Value, __eta_1_7 int64) gopurs_runtime.Value {
	{
		if (v_0) == (int64(0)) {
			return gopurs_runtime.FuncCapInt(Cap1_Main_0, __eta_1_7)
		}
	}
	{
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__pfn_0_0 := gopurs_runtime.IntSub(v_0, int64(1))
			__local_var_4_1 := Call_Main_repeatEffects(__pfn_0_0, __eta_0_6, __eta_1_7)
			__local_var_5_2 := gopurs_runtime.Apply(__local_var_4_1, gopurs_runtime.Value{})
			return gopurs_runtime.Apply2(__eta_0_6, __local_var_5_2, gopurs_runtime.Value{})
		})
	}
}

func Call_Main_repeatEffects(v_8 int64, __eta_0_9 gopurs_runtime.Value, __eta_1_10 int64) gopurs_runtime.Value {
	return Call_Main_repeatEffects__gopurs_eta_0(v_8, __eta_0_9, __eta_1_10)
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

func Call_Main_repeatApply__gopurs_eta_0(v_0 int64, __eta_0_4 gopurs_runtime.Value, __eta_1_5 int64) int64 {
	{
		if (v_0) >= (int64(0)) {
			return Call_Main_repeatApply__gopurs_counted_function_0(v_0, __eta_0_4, __eta_1_5)
		}
	}
	{
		{
			if (v_0) == (int64(0)) {
				return __eta_1_5
			}
		}
		{
			__pfn_0_0 := gopurs_runtime.IntSub(v_0, int64(1))
			return gopurs_runtime.Apply(__eta_0_4, gopurs_runtime.Int(Call_Main_repeatApply(__pfn_0_0, __eta_0_4, __eta_1_5))).IntVal
		}
	}
}

func Call_Main_repeatApply(v_6 int64, __eta_0_7 gopurs_runtime.Value, __eta_1_8 int64) int64 {
	return Call_Main_repeatApply__gopurs_eta_0(v_6, __eta_0_7, __eta_1_8)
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
	return gopurs_runtime.WithFunctionData(gopurs_runtime.FuncCapInt2(Cap2P_Main_1, Cap2_Main_1, a_2, count_0), func(b_4 int64) int64 {
		return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_1(a_2, count_0, b_4), Call_Main___gopurs_localrec_1(a_2, count_0, gopurs_runtime.IntAdd(b_4, int64(1))))
	})
}

func Call_Main_makeLetBoundary(count_0 int64, a_2 int64) gopurs_runtime.Value {
	cached_3_0 := Call_Main_repeatApply__gopurs_eta_0(count_0, Get_Main_squarePlusOne(), a_2)
	return gopurs_runtime.WithFunctionData(gopurs_runtime.FuncCapInt(Cap1_Main_2, cached_3_0), func(b_4 int64) int64 {
		return int64(((int32(cached_3_0)) + (int32(cached_3_0))) + (int32(b_4)))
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

func Call_Main_makeCallBoundary(count_0 int64, factory_1 gopurs_runtime.Value, a_3 int64) gopurs_runtime.Value {
	return gopurs_runtime.Apply(factory_1, gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), a_3)))
}

func Call_Main_makeBranchBoundary(count_0 int64, a_2 int64) gopurs_runtime.Value {
	{
		if (a_2) < (int64(0)) {
			return gopurs_runtime.WithFunctionData(gopurs_runtime.FuncCapInt2(Cap2P_Main_3, Cap2_Main_3, a_2, count_0), func(b_3 int64) int64 {
				return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntSub(a_2, b_3))
			})
		}
	}
	{
		return gopurs_runtime.WithFunctionData(gopurs_runtime.FuncCapInt2(Cap2P_Main_4, Cap2_Main_4, a_2, count_0), func(b_3 int64) int64 {
			return Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(a_2, func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(int64(2), b_3)))
		})
	}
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
		result_5_2 := (__local_var_4_1) == (__local_var_3_0)
		_ = result_5_2
		message_6_3 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_0), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_1))
		__local_var_7_4 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_3))
		_ = __local_var_7_4
		var __t6 gopurs_runtime.Value
		if (result_5_2) != (true) {
			__t6 = gopurs_runtime.Apply(__local_var_7_4, gopurs_runtime.Value{})
		} else {
			__t6 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_5 := __t6
		_ = _dollar___unused_9_5
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_6_3), gopurs_runtime.Bool(result_5_2), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkPartialApplications(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := Call_Main_repeatApply__gopurs_eta_0(count_0, Get_Main_squarePlusOne(), int64(1))
		result_2_1 := (__local_var_1_0) == (int64(26))
		_ = result_2_1
		message_3_2 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_1_0))
		__local_var_4_3 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_2))
		_ = __local_var_4_3
		var __t5 gopurs_runtime.Value
		if (result_2_1) != (true) {
			__t5 = __local_var_4_3
		} else {
			__t5 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_5_4 := __t5
		_dollar___unused_6_7 := gopurs_runtime.Apply(__local_var_5_4, gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_6_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_3_2), gopurs_runtime.Bool(result_2_1), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		__local_var_7_8 := Call_Main_repeatApply__gopurs_eta_0(count_0, Get_Main_squarePlusOne(), int64(2))
		result_8_9 := (__local_var_7_8) == (int64(677))
		_ = result_8_9
		message_9_10 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(677)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_7_8))
		__local_var_10_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_10))
		_ = __local_var_10_11
		var __t14 gopurs_runtime.Value
		if (result_8_9) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_10_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_dollar___unused_11_13 := __t14
		_ = _dollar___unused_11_13
		_dollar___unused_11_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_9_10), gopurs_runtime.Bool(result_8_9), gopurs_runtime.Value{})
		_ = _dollar___unused_11_12
		partialRef_12_15 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_repeatApply(), gopurs_runtime.Int(count_0), Get_Main_squarePlusOne()))
		refRd_st_17 := gopurs_runtime.AsEffectRef(partialRef_12_15)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		partial_13_16 := refRd_val_17
		__local_var_14_18 := gopurs_runtime.Apply(partial_13_16, gopurs_runtime.Int(int64(1))).IntVal
		result_15_19 := (__local_var_14_18) == (int64(26))
		_ = result_15_19
		message_16_20 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_14_18))
		__local_var_17_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_20))
		_ = __local_var_17_21
		var __t24 gopurs_runtime.Value
		if (result_15_19) != (true) {
			__t24 = gopurs_runtime.Apply(__local_var_17_21, gopurs_runtime.Value{})
		} else {
			__t24 = Get_Data_Unit_unit()
		}
		_dollar___unused_18_23 := __t24
		_ = _dollar___unused_18_23
		_dollar___unused_18_22 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_16_20), gopurs_runtime.Bool(result_15_19), gopurs_runtime.Value{})
		_ = _dollar___unused_18_22
		__local_var_19_25 := gopurs_runtime.Apply(partial_13_16, gopurs_runtime.Int(int64(2))).IntVal
		result_20_26 := (__local_var_19_25) == (int64(677))
		_ = result_20_26
		message_21_27 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(677)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_19_25))
		__local_var_22_28 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_27))
		_ = __local_var_22_28
		var __t31 gopurs_runtime.Value
		if (result_20_26) != (true) {
			__t31 = gopurs_runtime.Apply(__local_var_22_28, gopurs_runtime.Value{})
		} else {
			__t31 = Get_Data_Unit_unit()
		}
		_dollar___unused_23_30 := __t31
		_ = _dollar___unused_23_30
		_dollar___unused_23_29 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_21_27), gopurs_runtime.Bool(result_20_26), gopurs_runtime.Value{})
		_ = _dollar___unused_23_29
		__local_var_24_32 := gopurs_runtime.Apply(partial_13_16, gopurs_runtime.Int(int64(0))).IntVal
		result_25_33 := (__local_var_24_32) == (int64(5))
		_ = result_25_33
		message_26_34 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(5)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_24_32))
		__local_var_27_35 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_34))
		_ = __local_var_27_35
		var __t37 gopurs_runtime.Value
		if (result_25_33) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_27_35, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_dollar___unused_28_36 := __t37
		_ = _dollar___unused_28_36
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_26_34), gopurs_runtime.Bool(result_25_33), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkEffectOrder(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		trace_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StrWithCodeUnits("", 0))
		var Call_local_Main_step_3_1 func(gopurs_runtime.Value) gopurs_runtime.Value = func(value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_3 := trace_2_0
				refMod_st_3 := gopurs_runtime.AsEffectRef(refMod_ref_3)
				refMod_st_3.Mu.Lock()
				refMod_cur_3 := refMod_st_3.Val
				refMod_st_3.Val = gopurs_runtime.Str(gopurs_runtime.ConcatString3(refMod_cur_3.StrVal(), Data_Show_ShowIntImpl(value_3.IntVal), ","))
				refMod_val_3 := gopurs_runtime.Value{}
				_ = refMod_val_3
				refMod_st_3.Mu.Unlock()
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_3.IntVal, value_3.IntVal), int64(1)))
			})
		}
		_ = Call_local_Main_step_3_1
		var step_3_1 gopurs_runtime.Value
		_ = step_3_1
		step_3_1 = gopurs_runtime.Func(func(value_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_step_3_1(value_3_loop_val)
		})
		saturated_4_4 := Exec_Main_repeatEffects__gopurs_eta_0(count_0, step_3_1, int64(1))
		refRd_st_6 := gopurs_runtime.AsEffectRef(trace_2_0)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		saturatedTrace_5_5 := refRd_val_6
		_ = saturatedTrace_5_5
		result_6_7 := (saturated_4_4) == (int64(26))
		_ = result_6_7
		message_7_8 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(saturated_4_4))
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
		_dollar___unused_9_10 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_7_8), gopurs_runtime.Bool(result_6_7), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		result_10_13 := (saturatedTrace_5_5.StrVal()) == ("1,2,5,")
		_ = result_10_13
		message_11_14 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("1,2,5,"), "\x0aActual:   ", Data_Show_ShowStringImpl(saturatedTrace_5_5.StrVal()))
		__local_var_12_15 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_14))
		_ = __local_var_12_15
		var __t18 gopurs_runtime.Value
		if (result_10_13) != (true) {
			__t18 = gopurs_runtime.Apply(__local_var_12_15, gopurs_runtime.Value{})
		} else {
			__t18 = Get_Data_Unit_unit()
		}
		_dollar___unused_13_17 := __t18
		_ = _dollar___unused_13_17
		_dollar___unused_13_16 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_11_14), gopurs_runtime.Bool(result_10_13), gopurs_runtime.Value{})
		_ = _dollar___unused_13_16
		refWr_st_20 := gopurs_runtime.AsEffectRef(trace_2_0)
		refWr_st_20.Mu.Lock()
		refWr_st_20.Val = gopurs_runtime.StrWithCodeUnits("", 0)
		refWr_st_20.Mu.Unlock()
		partialRef_15_21 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_repeatEffects(), gopurs_runtime.Int(count_0), step_3_1))
		refRd_st_23 := gopurs_runtime.AsEffectRef(partialRef_15_21)
		refRd_st_23.Mu.Lock()
		refRd_val_23 := refRd_st_23.Val
		refRd_st_23.Mu.Unlock()
		partial_16_22 := refRd_val_23
		_ = partial_16_22
		refRd_st_25 := gopurs_runtime.AsEffectRef(trace_2_0)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		before_17_24 := refRd_val_25
		result_18_26 := (before_17_24.StrVal()) == ("")
		_ = result_18_26
		message_19_27 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(""), "\x0aActual:   ", Data_Show_ShowStringImpl(before_17_24.StrVal()))
		__local_var_20_28 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_27))
		_ = __local_var_20_28
		var __t31 gopurs_runtime.Value
		if (result_18_26) != (true) {
			__t31 = gopurs_runtime.Apply(__local_var_20_28, gopurs_runtime.Value{})
		} else {
			__t31 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_30 := __t31
		_ = _dollar___unused_21_30
		_dollar___unused_21_29 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_19_27), gopurs_runtime.Bool(result_18_26), gopurs_runtime.Value{})
		_ = _dollar___unused_21_29
		pendingRef_22_32 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(partial_16_22, gopurs_runtime.Int(int64(1))))
		refRd_st_34 := gopurs_runtime.AsEffectRef(pendingRef_22_32)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		pending_23_33 := refRd_val_34
		_ = pending_23_33
		refRd_st_36 := gopurs_runtime.AsEffectRef(trace_2_0)
		refRd_st_36.Mu.Lock()
		refRd_val_36 := refRd_st_36.Val
		refRd_st_36.Mu.Unlock()
		beforeRun_24_35 := refRd_val_36
		result_25_37 := (beforeRun_24_35.StrVal()) == ("")
		_ = result_25_37
		message_26_38 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(""), "\x0aActual:   ", Data_Show_ShowStringImpl(beforeRun_24_35.StrVal()))
		__local_var_27_39 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_38))
		_ = __local_var_27_39
		var __t42 gopurs_runtime.Value
		if (result_25_37) != (true) {
			__t42 = gopurs_runtime.Apply(__local_var_27_39, gopurs_runtime.Value{})
		} else {
			__t42 = Get_Data_Unit_unit()
		}
		_dollar___unused_28_41 := __t42
		_ = _dollar___unused_28_41
		_dollar___unused_28_40 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_26_38), gopurs_runtime.Bool(result_25_37), gopurs_runtime.Value{})
		_ = _dollar___unused_28_40
		first_29_43 := gopurs_runtime.Apply(pending_23_33, gopurs_runtime.Value{})
		refRd_st_45 := gopurs_runtime.AsEffectRef(trace_2_0)
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		firstTrace_30_44 := refRd_val_45
		_ = firstTrace_30_44
		result_31_46 := (first_29_43.IntVal) == (int64(26))
		_ = result_31_46
		message_32_47 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(first_29_43.IntVal))
		__local_var_33_48 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_47))
		_ = __local_var_33_48
		var __t51 gopurs_runtime.Value
		if (result_31_46) != (true) {
			__t51 = gopurs_runtime.Apply(__local_var_33_48, gopurs_runtime.Value{})
		} else {
			__t51 = Get_Data_Unit_unit()
		}
		_dollar___unused_34_50 := __t51
		_ = _dollar___unused_34_50
		_dollar___unused_34_49 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_32_47), gopurs_runtime.Bool(result_31_46), gopurs_runtime.Value{})
		_ = _dollar___unused_34_49
		result_35_52 := (firstTrace_30_44.StrVal()) == ("1,2,5,")
		_ = result_35_52
		message_36_53 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("1,2,5,"), "\x0aActual:   ", Data_Show_ShowStringImpl(firstTrace_30_44.StrVal()))
		__local_var_37_54 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_53))
		_ = __local_var_37_54
		var __t57 gopurs_runtime.Value
		if (result_35_52) != (true) {
			__t57 = gopurs_runtime.Apply(__local_var_37_54, gopurs_runtime.Value{})
		} else {
			__t57 = Get_Data_Unit_unit()
		}
		_dollar___unused_38_56 := __t57
		_ = _dollar___unused_38_56
		_dollar___unused_38_55 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_36_53), gopurs_runtime.Bool(result_35_52), gopurs_runtime.Value{})
		_ = _dollar___unused_38_55
		second_39_58 := gopurs_runtime.Apply2(partial_16_22, gopurs_runtime.Int(int64(2)), gopurs_runtime.Value{})
		refRd_st_60 := gopurs_runtime.AsEffectRef(trace_2_0)
		refRd_st_60.Mu.Lock()
		refRd_val_60 := refRd_st_60.Val
		refRd_st_60.Mu.Unlock()
		secondTrace_40_59 := refRd_val_60
		_ = secondTrace_40_59
		result_41_61 := (second_39_58.IntVal) == (int64(677))
		_ = result_41_61
		message_42_62 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(677)), "\x0aActual:   ", Data_Show_ShowIntImpl(second_39_58.IntVal))
		__local_var_43_63 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_62))
		_ = __local_var_43_63
		var __t66 gopurs_runtime.Value
		if (result_41_61) != (true) {
			__t66 = gopurs_runtime.Apply(__local_var_43_63, gopurs_runtime.Value{})
		} else {
			__t66 = Get_Data_Unit_unit()
		}
		_dollar___unused_44_65 := __t66
		_ = _dollar___unused_44_65
		_dollar___unused_44_64 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_42_62), gopurs_runtime.Bool(result_41_61), gopurs_runtime.Value{})
		_ = _dollar___unused_44_64
		result_45_67 := (secondTrace_40_59.StrVal()) == ("1,2,5,2,5,26,")
		_ = result_45_67
		message_46_68 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("1,2,5,2,5,26,"), "\x0aActual:   ", Data_Show_ShowStringImpl(secondTrace_40_59.StrVal()))
		__local_var_47_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_46_68))
		_ = __local_var_47_69
		var __t71 gopurs_runtime.Value
		if (result_45_67) != (true) {
			__t71 = gopurs_runtime.Apply(__local_var_47_69, gopurs_runtime.Value{})
		} else {
			__t71 = Get_Data_Unit_unit()
		}
		_dollar___unused_48_70 := __t71
		_ = _dollar___unused_48_70
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_46_68), gopurs_runtime.Bool(result_45_67), gopurs_runtime.Value{})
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
		result_8_9 := (beforeRun_7_7.IntVal) == (int64(10))
		_ = result_8_9
		message_9_10 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(beforeRun_7_7.IntVal))
		__local_var_10_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_10))
		_ = __local_var_10_11
		var __t14 gopurs_runtime.Value
		if (result_8_9) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_10_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_dollar___unused_11_13 := __t14
		_ = _dollar___unused_11_13
		_dollar___unused_11_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_9_10), gopurs_runtime.Bool(result_8_9), gopurs_runtime.Value{})
		_ = _dollar___unused_11_12
		refWr_st_16 := gopurs_runtime.AsEffectRef(state_2_0)
		refWr_st_16.Mu.Lock()
		refWr_st_16.Val = gopurs_runtime.Int(int64(20))
		refWr_st_16.Mu.Unlock()
		first_13_17 := gopurs_runtime.Apply(pending_6_5, gopurs_runtime.Value{})
		_ = first_13_17
		refRd_st_19 := gopurs_runtime.AsEffectRef(state_2_0)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		afterRun_14_18 := refRd_val_19
		result_15_20 := (afterRun_14_18.IntVal) == (int64(21))
		_ = result_15_20
		message_16_21 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(21)), "\x0aActual:   ", Data_Show_ShowIntImpl(afterRun_14_18.IntVal))
		__local_var_17_22 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_21))
		_ = __local_var_17_22
		var __t25 gopurs_runtime.Value
		if (result_15_20) != (true) {
			__t25 = gopurs_runtime.Apply(__local_var_17_22, gopurs_runtime.Value{})
		} else {
			__t25 = Get_Data_Unit_unit()
		}
		_dollar___unused_18_24 := __t25
		_ = _dollar___unused_18_24
		_dollar___unused_18_23 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_16_21), gopurs_runtime.Bool(result_15_20), gopurs_runtime.Value{})
		_ = _dollar___unused_18_23
		refWr_st_27 := gopurs_runtime.AsEffectRef(state_2_0)
		refWr_st_27.Mu.Lock()
		refWr_st_27.Val = gopurs_runtime.Int(int64(100))
		refWr_st_27.Mu.Unlock()
		__local_var_20_28 := gopurs_runtime.Apply(first_13_17, gopurs_runtime.Int(int64(2))).IntVal
		result_21_29 := (__local_var_20_28) == (int64(26))
		_ = result_21_29
		message_22_30 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(26)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_20_28))
		__local_var_23_31 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_30))
		_ = __local_var_23_31
		var __t34 gopurs_runtime.Value
		if (result_21_29) != (true) {
			__t34 = gopurs_runtime.Apply(__local_var_23_31, gopurs_runtime.Value{})
		} else {
			__t34 = Get_Data_Unit_unit()
		}
		_dollar___unused_24_33 := __t34
		_ = _dollar___unused_24_33
		_dollar___unused_24_32 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_22_30), gopurs_runtime.Bool(result_21_29), gopurs_runtime.Value{})
		_ = _dollar___unused_24_32
		__local_var_25_35 := gopurs_runtime.Apply(first_13_17, gopurs_runtime.Int(int64(5))).IntVal
		result_26_36 := (__local_var_25_35) == (int64(29))
		_ = result_26_36
		message_27_37 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(29)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_25_35))
		__local_var_28_38 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_27_37))
		_ = __local_var_28_38
		var __t41 gopurs_runtime.Value
		if (result_26_36) != (true) {
			__t41 = gopurs_runtime.Apply(__local_var_28_38, gopurs_runtime.Value{})
		} else {
			__t41 = Get_Data_Unit_unit()
		}
		_dollar___unused_29_40 := __t41
		_ = _dollar___unused_29_40
		_dollar___unused_29_39 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_27_37), gopurs_runtime.Bool(result_26_36), gopurs_runtime.Value{})
		_ = _dollar___unused_29_39
		refRd_st_43 := gopurs_runtime.AsEffectRef(state_2_0)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		afterCalls_30_42 := refRd_val_43
		result_31_44 := (afterCalls_30_42.IntVal) == (int64(100))
		_ = result_31_44
		message_32_45 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(100)), "\x0aActual:   ", Data_Show_ShowIntImpl(afterCalls_30_42.IntVal))
		__local_var_33_46 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_45))
		_ = __local_var_33_46
		var __t49 gopurs_runtime.Value
		if (result_31_44) != (true) {
			__t49 = gopurs_runtime.Apply(__local_var_33_46, gopurs_runtime.Value{})
		} else {
			__t49 = Get_Data_Unit_unit()
		}
		_dollar___unused_34_48 := __t49
		_ = _dollar___unused_34_48
		_dollar___unused_34_47 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_32_45), gopurs_runtime.Bool(result_31_44), gopurs_runtime.Value{})
		_ = _dollar___unused_34_47
		second_35_50 := gopurs_runtime.Apply(pending_6_5, gopurs_runtime.Value{})
		_ = second_35_50
		refRd_st_52 := gopurs_runtime.AsEffectRef(state_2_0)
		refRd_st_52.Mu.Lock()
		refRd_val_52 := refRd_st_52.Val
		refRd_st_52.Mu.Unlock()
		afterSecondRun_36_51 := refRd_val_52
		result_37_53 := (afterSecondRun_36_51.IntVal) == (int64(101))
		_ = result_37_53
		message_38_54 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(101)), "\x0aActual:   ", Data_Show_ShowIntImpl(afterSecondRun_36_51.IntVal))
		__local_var_39_55 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_54))
		_ = __local_var_39_55
		var __t58 gopurs_runtime.Value
		if (result_37_53) != (true) {
			__t58 = gopurs_runtime.Apply(__local_var_39_55, gopurs_runtime.Value{})
		} else {
			__t58 = Get_Data_Unit_unit()
		}
		_dollar___unused_40_57 := __t58
		_ = _dollar___unused_40_57
		_dollar___unused_40_56 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_38_54), gopurs_runtime.Bool(result_37_53), gopurs_runtime.Value{})
		_ = _dollar___unused_40_56
		__local_var_41_59 := gopurs_runtime.Apply(second_35_50, gopurs_runtime.Int(int64(2))).IntVal
		result_42_60 := (__local_var_41_59) == (int64(106))
		_ = result_42_60
		message_43_61 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(106)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_41_59))
		__local_var_44_62 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_61))
		_ = __local_var_44_62
		var __t64 gopurs_runtime.Value
		if (result_42_60) != (true) {
			__t64 = gopurs_runtime.Apply(__local_var_44_62, gopurs_runtime.Value{})
		} else {
			__t64 = Get_Data_Unit_unit()
		}
		_dollar___unused_45_63 := __t64
		_ = _dollar___unused_45_63
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_43_61), gopurs_runtime.Bool(result_42_60), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkBoundaries(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		letRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeLetBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(letRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		withLet_2_1 := refRd_val_2
		cachedRef_3_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(withLet_2_1, gopurs_runtime.Int(int64(1))))
		refRd_st_5 := gopurs_runtime.AsEffectRef(cachedRef_3_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		cached_4_4 := refRd_val_5
		__local_var_5_6 := gopurs_runtime.Apply(cached_4_4, gopurs_runtime.Int(int64(2))).IntVal
		result_6_7 := (__local_var_5_6) == (int64(54))
		_ = result_6_7
		message_7_8 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(54)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_5_6))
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
		_dollar___unused_9_10 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_7_8), gopurs_runtime.Bool(result_6_7), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		__local_var_10_13 := gopurs_runtime.Apply(cached_4_4, gopurs_runtime.Int(int64(7))).IntVal
		result_11_14 := (__local_var_10_13) == (int64(59))
		_ = result_11_14
		message_12_15 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(59)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_10_13))
		__local_var_13_16 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_15))
		_ = __local_var_13_16
		var __t19 gopurs_runtime.Value
		if (result_11_14) != (true) {
			__t19 = gopurs_runtime.Apply(__local_var_13_16, gopurs_runtime.Value{})
		} else {
			__t19 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_18 := __t19
		_ = _dollar___unused_14_18
		_dollar___unused_14_17 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_12_15), gopurs_runtime.Bool(result_11_14), gopurs_runtime.Value{})
		_ = _dollar___unused_14_17
		__local_var_15_20 := gopurs_runtime.Apply2(withLet_2_1, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(-1))).IntVal
		result_16_21 := (__local_var_15_20) == (int64(1353))
		_ = result_16_21
		message_17_22 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1353)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_15_20))
		__local_var_18_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_22))
		_ = __local_var_18_23
		var __t26 gopurs_runtime.Value
		if (result_16_21) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_18_23, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_dollar___unused_19_25 := __t26
		_ = _dollar___unused_19_25
		_dollar___unused_19_24 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_17_22), gopurs_runtime.Bool(result_16_21), gopurs_runtime.Value{})
		_ = _dollar___unused_19_24
		branchRef_20_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeBranchBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_29 := gopurs_runtime.AsEffectRef(branchRef_20_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		branch_21_28 := refRd_val_29
		negativeRef_22_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(branch_21_28, gopurs_runtime.Int(int64(-2))))
		refRd_st_32 := gopurs_runtime.AsEffectRef(negativeRef_22_30)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		negative_23_31 := refRd_val_32
		__local_var_24_33 := gopurs_runtime.Apply(negative_23_31, gopurs_runtime.Int(int64(5))).IntVal
		result_25_34 := (__local_var_24_33) == (int64(-4))
		_ = result_25_34
		message_26_35 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-4)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_24_33))
		__local_var_27_36 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_35))
		_ = __local_var_27_36
		var __t39 gopurs_runtime.Value
		if (result_25_34) != (true) {
			__t39 = gopurs_runtime.Apply(__local_var_27_36, gopurs_runtime.Value{})
		} else {
			__t39 = Get_Data_Unit_unit()
		}
		_dollar___unused_28_38 := __t39
		_ = _dollar___unused_28_38
		_dollar___unused_28_37 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_26_35), gopurs_runtime.Bool(result_25_34), gopurs_runtime.Value{})
		_ = _dollar___unused_28_37
		__local_var_29_40 := gopurs_runtime.Apply(negative_23_31, gopurs_runtime.Int(int64(0))).IntVal
		result_30_41 := (__local_var_29_40) == (int64(1))
		_ = result_30_41
		message_31_42 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_29_40))
		__local_var_32_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_42))
		_ = __local_var_32_43
		var __t46 gopurs_runtime.Value
		if (result_30_41) != (true) {
			__t46 = gopurs_runtime.Apply(__local_var_32_43, gopurs_runtime.Value{})
		} else {
			__t46 = Get_Data_Unit_unit()
		}
		_dollar___unused_33_45 := __t46
		_ = _dollar___unused_33_45
		_dollar___unused_33_44 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_31_42), gopurs_runtime.Bool(result_30_41), gopurs_runtime.Value{})
		_ = _dollar___unused_33_44
		__local_var_34_47 := gopurs_runtime.Apply2(branch_21_28, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(5))).IntVal
		result_35_48 := (__local_var_34_47) == (int64(15))
		_ = result_35_48
		message_36_49 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_34_47))
		__local_var_37_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_49))
		_ = __local_var_37_50
		var __t53 gopurs_runtime.Value
		if (result_35_48) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_37_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_dollar___unused_38_52 := __t53
		_ = _dollar___unused_38_52
		_dollar___unused_38_51 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_36_49), gopurs_runtime.Bool(result_35_48), gopurs_runtime.Value{})
		_ = _dollar___unused_38_51
		recursiveRef_39_54 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeRecursiveBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_56 := gopurs_runtime.AsEffectRef(recursiveRef_39_54)
		refRd_st_56.Mu.Lock()
		refRd_val_56 := refRd_st_56.Val
		refRd_st_56.Mu.Unlock()
		recursive_40_55 := refRd_val_56
		visitRef_41_57 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(recursive_40_55, gopurs_runtime.Int(int64(7))))
		refRd_st_59 := gopurs_runtime.AsEffectRef(visitRef_41_57)
		refRd_st_59.Mu.Lock()
		refRd_val_59 := refRd_st_59.Val
		refRd_st_59.Mu.Unlock()
		visit_42_58 := refRd_val_59
		__local_var_43_60 := gopurs_runtime.Apply(visit_42_58, gopurs_runtime.Int(int64(2))).IntVal
		result_44_61 := (__local_var_43_60) == (int64(25))
		_ = result_44_61
		message_45_62 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(25)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_43_60))
		__local_var_46_63 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_62))
		_ = __local_var_46_63
		var __t66 gopurs_runtime.Value
		if (result_44_61) != (true) {
			__t66 = gopurs_runtime.Apply(__local_var_46_63, gopurs_runtime.Value{})
		} else {
			__t66 = Get_Data_Unit_unit()
		}
		_dollar___unused_47_65 := __t66
		_ = _dollar___unused_47_65
		_dollar___unused_47_64 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_45_62), gopurs_runtime.Bool(result_44_61), gopurs_runtime.Value{})
		_ = _dollar___unused_47_64
		__local_var_48_67 := gopurs_runtime.Apply(visit_42_58, gopurs_runtime.Int(int64(0))).IntVal
		result_49_68 := (__local_var_48_67) == (int64(21))
		_ = result_49_68
		message_50_69 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(21)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_48_67))
		__local_var_51_70 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_69))
		_ = __local_var_51_70
		var __t73 gopurs_runtime.Value
		if (result_49_68) != (true) {
			__t73 = gopurs_runtime.Apply(__local_var_51_70, gopurs_runtime.Value{})
		} else {
			__t73 = Get_Data_Unit_unit()
		}
		_dollar___unused_52_72 := __t73
		_ = _dollar___unused_52_72
		_dollar___unused_52_71 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_50_69), gopurs_runtime.Bool(result_49_68), gopurs_runtime.Value{})
		_ = _dollar___unused_52_71
		factoryRef_53_74 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func2(func(a_53 gopurs_runtime.Value, b_54 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(int64(100), a_53.IntVal), b_54.IntVal))
		}))
		refRd_st_76 := gopurs_runtime.AsEffectRef(factoryRef_53_74)
		refRd_st_76.Mu.Lock()
		refRd_val_76 := refRd_st_76.Val
		refRd_st_76.Mu.Unlock()
		factory_54_75 := refRd_val_76
		callRef_55_77 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_makeCallBoundary(), gopurs_runtime.Int(count_0), factory_54_75))
		refRd_st_79 := gopurs_runtime.AsEffectRef(callRef_55_77)
		refRd_st_79.Mu.Lock()
		refRd_val_79 := refRd_st_79.Val
		refRd_st_79.Mu.Unlock()
		call_56_78 := refRd_val_79
		calledRef_57_80 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(call_56_78, gopurs_runtime.Int(int64(2))))
		refRd_st_82 := gopurs_runtime.AsEffectRef(calledRef_57_80)
		refRd_st_82.Mu.Lock()
		refRd_val_82 := refRd_st_82.Val
		refRd_st_82.Mu.Unlock()
		called_58_81 := refRd_val_82
		__local_var_59_83 := gopurs_runtime.Apply(called_58_81, gopurs_runtime.Int(int64(7))).IntVal
		result_60_84 := (__local_var_59_83) == (int64(507))
		_ = result_60_84
		message_61_85 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(507)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_59_83))
		__local_var_62_86 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_85))
		_ = __local_var_62_86
		var __t89 gopurs_runtime.Value
		if (result_60_84) != (true) {
			__t89 = gopurs_runtime.Apply(__local_var_62_86, gopurs_runtime.Value{})
		} else {
			__t89 = Get_Data_Unit_unit()
		}
		_dollar___unused_63_88 := __t89
		_ = _dollar___unused_63_88
		_dollar___unused_63_87 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_61_85), gopurs_runtime.Bool(result_60_84), gopurs_runtime.Value{})
		_ = _dollar___unused_63_87
		__local_var_64_90 := gopurs_runtime.Apply(called_58_81, gopurs_runtime.Int(int64(-1))).IntVal
		result_65_91 := (__local_var_64_90) == (int64(499))
		_ = result_65_91
		message_66_92 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(499)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_64_90))
		__local_var_67_93 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_92))
		_ = __local_var_67_93
		var __t96 gopurs_runtime.Value
		if (result_65_91) != (true) {
			__t96 = gopurs_runtime.Apply(__local_var_67_93, gopurs_runtime.Value{})
		} else {
			__t96 = Get_Data_Unit_unit()
		}
		_dollar___unused_68_95 := __t96
		_ = _dollar___unused_68_95
		_dollar___unused_68_94 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_66_92), gopurs_runtime.Bool(result_65_91), gopurs_runtime.Value{})
		_ = _dollar___unused_68_94
		uncurriedRef_69_97 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeUncurriedBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_99 := gopurs_runtime.AsEffectRef(uncurriedRef_69_97)
		refRd_st_99.Mu.Lock()
		refRd_val_99 := refRd_st_99.Val
		refRd_st_99.Mu.Unlock()
		uncurried_70_98 := refRd_val_99
		pairRef_71_100 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(uncurried_70_98, gopurs_runtime.Int(int64(1))))
		refRd_st_102 := gopurs_runtime.AsEffectRef(pairRef_71_100)
		refRd_st_102.Mu.Lock()
		refRd_val_102 := refRd_st_102.Val
		refRd_st_102.Mu.Unlock()
		pair_72_101 := refRd_val_102
		__local_var_73_103 := gopurs_runtime.UncurriedApp2(pair_72_101, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))).IntVal
		result_74_104 := (__local_var_73_103) == (int64(324))
		_ = result_74_104
		message_75_105 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(324)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_73_103))
		__local_var_76_106 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_105))
		_ = __local_var_76_106
		var __t109 gopurs_runtime.Value
		if (result_74_104) != (true) {
			__t109 = gopurs_runtime.Apply(__local_var_76_106, gopurs_runtime.Value{})
		} else {
			__t109 = Get_Data_Unit_unit()
		}
		_dollar___unused_77_108 := __t109
		_ = _dollar___unused_77_108
		_dollar___unused_77_107 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_75_105), gopurs_runtime.Bool(result_74_104), gopurs_runtime.Value{})
		_ = _dollar___unused_77_107
		__local_var_78_110 := gopurs_runtime.UncurriedApp2(pair_72_101, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(2))).IntVal
		result_79_111 := (__local_var_78_110) == (int64(234))
		_ = result_79_111
		message_80_112 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(234)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_78_110))
		__local_var_81_113 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_80_112))
		_ = __local_var_81_113
		var __t116 gopurs_runtime.Value
		if (result_79_111) != (true) {
			__t116 = gopurs_runtime.Apply(__local_var_81_113, gopurs_runtime.Value{})
		} else {
			__t116 = Get_Data_Unit_unit()
		}
		_dollar___unused_82_115 := __t116
		_ = _dollar___unused_82_115
		_dollar___unused_82_114 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_80_112), gopurs_runtime.Bool(result_79_111), gopurs_runtime.Value{})
		_ = _dollar___unused_82_114
		__local_var_83_117 := gopurs_runtime.UncurriedApp2(gopurs_runtime.Apply(uncurried_70_98, gopurs_runtime.Int(int64(1))), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(-2))).IntVal
		result_84_118 := (__local_var_83_117) == (int64(-176))
		_ = result_84_118
		message_85_119 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(-176)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_83_117))
		__local_var_86_120 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_85_119))
		_ = __local_var_86_120
		var __t123 gopurs_runtime.Value
		if (result_84_118) != (true) {
			__t123 = gopurs_runtime.Apply(__local_var_86_120, gopurs_runtime.Value{})
		} else {
			__t123 = Get_Data_Unit_unit()
		}
		_dollar___unused_87_122 := __t123
		_ = _dollar___unused_87_122
		_dollar___unused_87_121 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_85_119), gopurs_runtime.Bool(result_84_118), gopurs_runtime.Value{})
		_ = _dollar___unused_87_121
		typeAppRef_88_124 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeTypeAppBoundary(), gopurs_runtime.Int(count_0)))
		refRd_st_126 := gopurs_runtime.AsEffectRef(typeAppRef_88_124)
		refRd_st_126.Mu.Lock()
		refRd_val_126 := refRd_st_126.Val
		refRd_st_126.Mu.Unlock()
		typeApp_89_125 := refRd_val_126
		recordRef_90_127 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(typeApp_89_125, gopurs_runtime.Int(int64(7))))
		refRd_st_129 := gopurs_runtime.AsEffectRef(recordRef_90_127)
		refRd_st_129.Mu.Lock()
		refRd_val_129 := refRd_st_129.Val
		refRd_st_129.Mu.Unlock()
		record_91_128 := refRd_val_129
		__local_var_92_130 := GRec_Main_2487333797{int64(10), int64(2)}
		__local_var_93_131 := gopurs_runtime.Apply(record_91_128, gopurs_runtime.Int(int64(2)))
		result_94_132 := ((gopurs_runtime.RecordGet(__local_var_93_131, "left").IntVal) == (__local_var_92_130.P_left)) && ((gopurs_runtime.RecordGet(__local_var_93_131, "right").IntVal) == (__local_var_92_130.P_right))
		_ = result_94_132
		__callback_fn_134 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_leftIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rightIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_135 := __local_var_92_130
		__callback_fn_136 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_leftIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rightIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_137 := __local_var_93_131
		message_95_133 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2487333797) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_135)
			}
			return gopurs_runtime.Apply(__callback_fn_134, BoxRec_Main_2487333797(__callback_arg_135))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2487333797) gopurs_runtime.Value](__callback_fn_134)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_136, __callback_arg_137).StrVal())
		__local_var_96_138 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_95_133))
		_ = __local_var_96_138
		var __t141 gopurs_runtime.Value
		if (result_94_132) != (true) {
			__t141 = gopurs_runtime.Apply(__local_var_96_138, gopurs_runtime.Value{})
		} else {
			__t141 = Get_Data_Unit_unit()
		}
		_dollar___unused_97_140 := __t141
		_ = _dollar___unused_97_140
		_dollar___unused_97_139 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_95_133), gopurs_runtime.Bool(result_94_132), gopurs_runtime.Value{})
		_ = _dollar___unused_97_139
		__local_var_98_142 := GRec_Main_2487333797{int64(10), int64(-5)}
		__local_var_99_143 := gopurs_runtime.Apply(record_91_128, gopurs_runtime.Int(int64(-5)))
		result_100_144 := ((gopurs_runtime.RecordGet(__local_var_99_143, "left").IntVal) == (__local_var_98_142.P_left)) && ((gopurs_runtime.RecordGet(__local_var_99_143, "right").IntVal) == (__local_var_98_142.P_right))
		_ = result_100_144
		__callback_fn_146 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_leftIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rightIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_147 := __local_var_98_142
		__callback_fn_148 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_leftIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rightIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		__callback_arg_149 := __local_var_99_143
		message_101_145 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2487333797) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_147)
			}
			return gopurs_runtime.Apply(__callback_fn_146, BoxRec_Main_2487333797(__callback_arg_147))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2487333797) gopurs_runtime.Value](__callback_fn_146)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_148, __callback_arg_149).StrVal())
		__local_var_102_150 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_101_145))
		_ = __local_var_102_150
		var __t152 gopurs_runtime.Value
		if (result_100_144) != (true) {
			__t152 = gopurs_runtime.Apply(__local_var_102_150, gopurs_runtime.Value{})
		} else {
			__t152 = Get_Data_Unit_unit()
		}
		_dollar___unused_103_151 := __t152
		_ = _dollar___unused_103_151
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_101_145), gopurs_runtime.Bool(result_100_144), gopurs_runtime.Value{})
	})
}

func Call_Main_checkArities(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		threeRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeThree(), gopurs_runtime.Int(count_0)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(threeRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		three_2_1 := refRd_val_2
		__local_var_3_3 := gopurs_runtime.IntAdd(count_0, int64(321))
		__local_var_4_4 := gopurs_runtime.Apply3(three_2_1, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))).IntVal
		result_5_5 := (__local_var_4_4) == (__local_var_3_3)
		_ = result_5_5
		message_6_6 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_3_3), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_4_4))
		__local_var_7_7 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_6))
		_ = __local_var_7_7
		var __t10 gopurs_runtime.Value
		if (result_5_5) != (true) {
			__t10 = gopurs_runtime.Apply(__local_var_7_7, gopurs_runtime.Value{})
		} else {
			__t10 = Get_Data_Unit_unit()
		}
		_dollar___unused_8_9 := __t10
		_ = _dollar___unused_8_9
		_dollar___unused_8_8 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_6_6), gopurs_runtime.Bool(result_5_5), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		threePartialRef_9_11 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(three_2_1, gopurs_runtime.Int(int64(4))))
		refRd_st_13 := gopurs_runtime.AsEffectRef(threePartialRef_9_11)
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		threePartial_10_12 := refRd_val_13
		__local_var_11_14 := gopurs_runtime.IntAdd(count_0, int64(654))
		__local_var_12_15 := gopurs_runtime.Apply2(threePartial_10_12, gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal
		result_13_16 := (__local_var_12_15) == (__local_var_11_14)
		_ = result_13_16
		message_14_17 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_11_14), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_12_15))
		__local_var_15_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_17))
		_ = __local_var_15_18
		var __t21 gopurs_runtime.Value
		if (result_13_16) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_15_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_20 := __t21
		_ = _dollar___unused_16_20
		_dollar___unused_16_19 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_14_17), gopurs_runtime.Bool(result_13_16), gopurs_runtime.Value{})
		_ = _dollar___unused_16_19
		__local_var_17_22 := gopurs_runtime.IntAdd(count_0, int64(34))
		__local_var_18_23 := gopurs_runtime.Apply2(threePartial_10_12, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(0))).IntVal
		result_19_24 := (__local_var_18_23) == (__local_var_17_22)
		_ = result_19_24
		message_20_25 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_17_22), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_18_23))
		__local_var_21_26 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_25))
		_ = __local_var_21_26
		var __t29 gopurs_runtime.Value
		if (result_19_24) != (true) {
			__t29 = gopurs_runtime.Apply(__local_var_21_26, gopurs_runtime.Value{})
		} else {
			__t29 = Get_Data_Unit_unit()
		}
		_dollar___unused_22_28 := __t29
		_ = _dollar___unused_22_28
		_dollar___unused_22_27 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_20_25), gopurs_runtime.Bool(result_19_24), gopurs_runtime.Value{})
		_ = _dollar___unused_22_27
		sixRef_23_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_makeSix(), gopurs_runtime.Int(count_0)))
		refRd_st_32 := gopurs_runtime.AsEffectRef(sixRef_23_30)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		six_24_31 := refRd_val_32
		__local_var_25_33 := gopurs_runtime.IntAdd(count_0, int64(654321))
		__local_var_26_34 := gopurs_runtime.Apply6(six_24_31, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal
		result_27_35 := (__local_var_26_34) == (__local_var_25_33)
		_ = result_27_35
		message_28_36 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_25_33), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_26_34))
		__local_var_29_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_36))
		_ = __local_var_29_37
		var __t40 gopurs_runtime.Value
		if (result_27_35) != (true) {
			__t40 = gopurs_runtime.Apply(__local_var_29_37, gopurs_runtime.Value{})
		} else {
			__t40 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_39 := __t40
		_ = _dollar___unused_30_39
		_dollar___unused_30_38 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_36), gopurs_runtime.Bool(result_27_35), gopurs_runtime.Value{})
		_ = _dollar___unused_30_38
		twoRef_31_41 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(six_24_31, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))))
		refRd_st_43 := gopurs_runtime.AsEffectRef(twoRef_31_41)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		two_32_42 := refRd_val_43
		__local_var_33_44 := gopurs_runtime.IntAdd(count_0, int64(654321))
		__local_var_34_45 := gopurs_runtime.Apply4(two_32_42, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal
		result_35_46 := (__local_var_34_45) == (__local_var_33_44)
		_ = result_35_46
		message_36_47 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_33_44), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_34_45))
		__local_var_37_48 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_47))
		_ = __local_var_37_48
		var __t51 gopurs_runtime.Value
		if (result_35_46) != (true) {
			__t51 = gopurs_runtime.Apply(__local_var_37_48, gopurs_runtime.Value{})
		} else {
			__t51 = Get_Data_Unit_unit()
		}
		_dollar___unused_38_50 := __t51
		_ = _dollar___unused_38_50
		_dollar___unused_38_49 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_36_47), gopurs_runtime.Bool(result_35_46), gopurs_runtime.Value{})
		_ = _dollar___unused_38_49
		__local_var_39_52 := gopurs_runtime.IntAdd(count_0, int64(345621))
		__local_var_40_53 := gopurs_runtime.Apply4(two_32_42, gopurs_runtime.Int(int64(6)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(3))).IntVal
		result_41_54 := (__local_var_40_53) == (__local_var_39_52)
		_ = result_41_54
		message_42_55 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_39_52), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_40_53))
		__local_var_43_56 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_55))
		_ = __local_var_43_56
		var __t59 gopurs_runtime.Value
		if (result_41_54) != (true) {
			__t59 = gopurs_runtime.Apply(__local_var_43_56, gopurs_runtime.Value{})
		} else {
			__t59 = Get_Data_Unit_unit()
		}
		_dollar___unused_44_58 := __t59
		_ = _dollar___unused_44_58
		_dollar___unused_44_57 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_42_55), gopurs_runtime.Bool(result_41_54), gopurs_runtime.Value{})
		_ = _dollar___unused_44_57
		fiveRef_45_60 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply5(six_24_31, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5))))
		refRd_st_62 := gopurs_runtime.AsEffectRef(fiveRef_45_60)
		refRd_st_62.Mu.Lock()
		refRd_val_62 := refRd_st_62.Val
		refRd_st_62.Mu.Unlock()
		five_46_61 := refRd_val_62
		__local_var_47_63 := gopurs_runtime.IntAdd(count_0, int64(654321))
		__local_var_48_64 := gopurs_runtime.Apply(five_46_61, gopurs_runtime.Int(int64(6))).IntVal
		result_49_65 := (__local_var_48_64) == (__local_var_47_63)
		_ = result_49_65
		message_50_66 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_47_63), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_48_64))
		__local_var_51_67 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_66))
		_ = __local_var_51_67
		var __t70 gopurs_runtime.Value
		if (result_49_65) != (true) {
			__t70 = gopurs_runtime.Apply(__local_var_51_67, gopurs_runtime.Value{})
		} else {
			__t70 = Get_Data_Unit_unit()
		}
		_dollar___unused_52_69 := __t70
		_ = _dollar___unused_52_69
		_dollar___unused_52_68 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_50_66), gopurs_runtime.Bool(result_49_65), gopurs_runtime.Value{})
		_ = _dollar___unused_52_68
		__local_var_53_71 := gopurs_runtime.IntAdd(count_0, int64(954321))
		__local_var_54_72 := gopurs_runtime.Apply(five_46_61, gopurs_runtime.Int(int64(9))).IntVal
		result_55_73 := (__local_var_54_72) == (__local_var_53_71)
		_ = result_55_73
		message_56_74 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_53_71), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_54_72))
		__local_var_57_75 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_74))
		_ = __local_var_57_75
		var __t77 gopurs_runtime.Value
		if (result_55_73) != (true) {
			__t77 = gopurs_runtime.Apply(__local_var_57_75, gopurs_runtime.Value{})
		} else {
			__t77 = Get_Data_Unit_unit()
		}
		_dollar___unused_58_76 := __t77
		_ = _dollar___unused_58_76
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_56_74), gopurs_runtime.Bool(result_55_73), gopurs_runtime.Value{})
	})
}

func Cap1_Main_0(__eta_1_7 int64, _ gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(__eta_1_7)
}

func Cap2_Main_1(a_2 int64, count_0 int64, b_4 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_1(a_2, count_0, b_4.IntVal), Call_Main___gopurs_localrec_1(a_2, count_0, gopurs_runtime.IntAdd(b_4.IntVal, int64(1)))))
}

func Cap2P_Main_1(__gopurs_cap int64, __gopurs_arg gopurs_runtime.Value) gopurs_runtime.Value {
	return Cap2_Main_1(int64(int32(__gopurs_cap)), (__gopurs_cap)>>(32), __gopurs_arg)
}

func Cap1_Main_2(cached_3_0 int64, b_4 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(int64(((int32(cached_3_0)) + (int32(cached_3_0))) + (int32(b_4.IntVal))))
}

func Cap2_Main_3(a_2 int64, count_0 int64, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntSub(a_2, b_3.IntVal)))
}

func Cap2P_Main_3(__gopurs_cap int64, __gopurs_arg gopurs_runtime.Value) gopurs_runtime.Value {
	return Cap2_Main_3(int64(int32(__gopurs_cap)), (__gopurs_cap)>>(32), __gopurs_arg)
}

func Cap2_Main_4(a_2 int64, count_0 int64, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(Call_Main_repeatApply__gopurs_eta_0(count_0, gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAdd(a_2, func(guardedLeft int64, guardedRight int64) int64 {
		if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
			return int64(int32((guardedLeft) * (guardedRight)))
		}
		return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
	}(int64(2), b_3.IntVal))))
}

func Cap2P_Main_4(__gopurs_cap int64, __gopurs_arg gopurs_runtime.Value) gopurs_runtime.Value {
	return Cap2_Main_4(int64(int32(__gopurs_cap)), (__gopurs_cap)>>(32), __gopurs_arg)
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func BoxRec_Main_2487333797(orig GRec_Main_2487333797) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_left), gopurs_runtime.Int(orig.P_right))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("left", "right")
