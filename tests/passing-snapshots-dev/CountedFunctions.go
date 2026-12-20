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
		_unused16_5_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(applied_4_4, gopurs_runtime.Int(int64(11))), gopurs_runtime.Int(int64(611))), gopurs_runtime.Value{})
		_ = _unused16_5_6
		_unused21_6_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(applied_4_4, gopurs_runtime.Int(int64(11))), gopurs_runtime.Int(int64(611))), gopurs_runtime.Value{})
		_ = _unused21_6_7
		_unused26_7_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(applied_4_4, gopurs_runtime.Int(int64(15))), gopurs_runtime.Int(int64(935))), gopurs_runtime.Value{})
		_ = _unused26_7_8
		_unused32_8_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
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
		}(), gopurs_runtime.Int(int64(19))), gopurs_runtime.Value{})
		_ = _unused32_8_9
		__native_fn_11 := func(_unused38_9 int64) int64 {
			return int64(999)
		}
		_unused39_9_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(Call_Main_repeatStep(gopurs_runtime.IntSub(count_2_1.IntVal, int64(4))), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_unused38_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_11(_unused38_9.IntVal))
		}), __native_fn_11), gopurs_runtime.Int(int64(11))), gopurs_runtime.Int(int64(11))), gopurs_runtime.Value{})
		_ = _unused39_9_10
		__native_fn_13 := func(value_10 int64) int64 {
			return gopurs_runtime.IntNegate(value_10)
		}
		_unused45_10_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(Call_Main_repeatStep(count_2_1.IntVal), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_10 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_13(value_10.IntVal))
		}), __native_fn_13), gopurs_runtime.Int(int64(0))), gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _unused45_10_12
		_unused51_11_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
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
		}(), gopurs_runtime.Int(int64(29))), gopurs_runtime.Value{})
		_ = _unused51_11_14
		__ffi_effect_arg_16 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_16)
	})
}

func Call_Main_identityStep(_unused0_0 func(int64) int64, value_1 int64) int64 {
	return value_1
}

func Call_Main_repeatStep(_dollar_clause0_0 int64) gopurs_runtime.Value {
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
