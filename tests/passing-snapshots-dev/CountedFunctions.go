package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

var cache_Main_identityStep gopurs_runtime.Value
var once_Main_identityStep sync.Once

func Get_Main_identityStep() gopurs_runtime.Value {
	once_Main_identityStep.Do(func() {
		cache_Main_identityStep = gopurs_runtime.CountedIntIteratorValue(int64(0))
	})
	return cache_Main_identityStep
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
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(4)))
		countRef_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(countRef_1_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		count_2_2 := refRd_val_3
		saved_3_4 := Call_Main_repeatStep(count_2_2.IntVal)
		applied_4_5 := gopurs_runtime.Apply(saved_3_4, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntSub(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(value_4.IntVal, int64(3)), int64(7)))
		}), func(value_4 int64) int64 {
			return gopurs_runtime.IntSub(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(value_4, int64(3)), int64(7))
		}))
		_dollar___unused_5_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(applied_4_5, gopurs_runtime.Int(int64(11))).IntVal, int64(611)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		_dollar___unused_6_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(applied_4_5, gopurs_runtime.Int(int64(11))).IntVal, int64(611)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(applied_4_5, gopurs_runtime.Int(int64(15))).IntVal, int64(935)}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		_dollar___unused_8_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{func() gopurs_runtime.Value {
			__fn := saved_3_4
			__delta := int64(2)
			__seed := gopurs_runtime.Int(int64(11))
			if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
				if (__fn.IntVal) == (int64(0)) {
					return __seed
				}
				return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
			}
			return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
		}().IntVal, int64(19)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		_dollar___unused_9_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply2(Call_Main_repeatStep(gopurs_runtime.IntSub(count_2_2.IntVal, int64(4))), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(999))
		}), func(v_9 int64) int64 {
			return int64(999)
		}), gopurs_runtime.Int(int64(11))).IntVal, int64(11)}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		_dollar___unused_10_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply2(Call_Main_repeatStep(count_2_2.IntVal), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_10 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntNegate(value_10.IntVal))
		}), func(value_10 int64) int64 {
			return gopurs_runtime.IntNegate(value_10)
		}), gopurs_runtime.Int(int64(0))).IntVal, int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_11
		_dollar___unused_11_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{func() gopurs_runtime.Value {
			__fn := Call_Main_repeatWithCounter(count_2_2.IntVal)
			__delta := int64(2)
			__seed := gopurs_runtime.Int(int64(11))
			if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
				if (__fn.IntVal) == (int64(0)) {
					return __seed
				}
				return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
			}
			return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
		}().IntVal, int64(29)}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_12
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_identityStep(v_0 func(int64) int64, value_1 int64) int64 {
	return value_1
}

func Call_Main_repeatStep(v_0 int64) gopurs_runtime.Value {
	var __t1 gopurs_runtime.Value
	{
		if (v_0) == (int64(0)) {
			__t1 = Get_Main_identityStep()
			goto end_branch_1
		}
	}
	{
		previous_1_0 := Call_Main_repeatStep(gopurs_runtime.IntSub(v_0, int64(1)))
		__t1 = func() gopurs_runtime.Value {
			if ((previous_1_0.Type) == (gopurs_runtime.TypeCountedIntIter)) && ((uint64(previous_1_0.IntVal)) < ((1) << (62))) {
				return gopurs_runtime.CountedIntIteratorValue((previous_1_0.IntVal) + (int64(1)))
			}
			return gopurs_runtime.SuccCountedIterOuterSlow(previous_1_0)
		}()
	}
end_branch_1:
	return __t1
}

func Call_Main_repeatWithCounter(v_0 int64) gopurs_runtime.Value {
	var __t1 gopurs_runtime.Value
	{
		if (v_0) == (int64(0)) {
			__t1 = Get_Main_identityStep()
			goto end_branch_1
		}
	}
	{
		previous_1_0 := Call_Main_repeatWithCounter(gopurs_runtime.IntSub(v_0, int64(1)))
		__t1 = gopurs_runtime.Func2(func(step_2 gopurs_runtime.Value, value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(step_2, gopurs_runtime.Int(gopurs_runtime.Apply2(previous_1_0, step_2, gopurs_runtime.Int(value_3.IntVal)).IntVal)).IntVal, v_0))
		})
	}
end_branch_1:
	return __t1
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}
