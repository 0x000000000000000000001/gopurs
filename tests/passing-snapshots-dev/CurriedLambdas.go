package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
}

type GRec_Main_2360408558 = struct {
	P_actual   GRec_Main_2487333797
	P_expected GRec_Main_2487333797
}

type GRec_Main_2487333797 = struct {
	P_left  int64
	P_right int64
}

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

var cache_Main_rightIsSymbol gopurs_runtime.Value
var once_Main_rightIsSymbol sync.Once

func Get_Main_rightIsSymbol() gopurs_runtime.Value {
	once_Main_rightIsSymbol.Do(func() {
		cache_Main_rightIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("right", 5)
		}))
	})
	return cache_Main_rightIsSymbol
}

var cache_Main_leftIsSymbol gopurs_runtime.Value
var once_Main_leftIsSymbol sync.Once

func Get_Main_leftIsSymbol() gopurs_runtime.Value {
	once_Main_leftIsSymbol.Do(func() {
		cache_Main_leftIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("left", 4)
		}))
	})
	return cache_Main_leftIsSymbol
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_rightIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_leftIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main_eqRec
}

func Get_Main_squarePlusOne() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_squarePlusOne(value_0_box.IntVal))
	})
}

func Get_Main_repeatEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatEffects(v_0_box.IntVal)
	})
}

func Get_Main_repeatApply() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatApply(v_0_box.IntVal)
	})
}

func Get_Main_makeUncurriedBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeUncurriedBoundary(count_0_box.IntVal)
	})
}

func Get_Main_makeTypeAppBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeTypeAppBoundary(count_0_box.IntVal)
	})
}

func Get_Main_makeThree() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeThree(count_0_box.IntVal)
	})
}

func Get_Main_makeSix() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeSix(count_0_box.IntVal)
	})
}

func Get_Main_makeRecursiveBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeRecursiveBoundary(count_0_box.IntVal)
	})
}

func Get_Main_makeLetBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeLetBoundary(count_0_box.IntVal)
	})
}

func Get_Main_makeEffectBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, state_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeEffectBoundary(count_0_box.IntVal, state_1_box)
	})
}

func Get_Main_makeCallBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, factory_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeCallBoundary(count_0_box.IntVal, factory_1_box)
	})
}

func Get_Main_makeBranchBoundary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(count_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeBranchBoundary(count_0_box.IntVal)
	})
}

func Get_Main_composeRepeats() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(leftCount_0_box gopurs_runtime.Value, rightCount_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_composeRepeats(leftCount_0_box.IntVal, rightCount_1_box.IntVal)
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
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(5)))
		depthRef_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		seedRef_2_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(7)))
		stepRef_3_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-3)))
		refRd_st_5 := gopurs_runtime.AsEffectRef(depthRef_1_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		depth_4_4 := refRd_val_5
		refRd_st_7 := gopurs_runtime.AsEffectRef(seedRef_2_2)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		seed_5_6 := refRd_val_7
		refRd_st_9 := gopurs_runtime.AsEffectRef(stepRef_3_3)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		step_6_8 := refRd_val_9
		_dollar___unused_7_10 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(0), step_6_8.IntVal, seed_5_6.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_7_10
		_dollar___unused_8_11 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(1), step_6_8.IntVal, seed_5_6.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_8_11
		_dollar___unused_9_12 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(2), step_6_8.IntVal, seed_5_6.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_9_12
		_dollar___unused_10_13 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_4.IntVal, step_6_8.IntVal, seed_5_6.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_10_13
		_dollar___unused_11_14 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_4.IntVal, int64(0), seed_5_6.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_11_14
		_dollar___unused_12_15 := gopurs_runtime.Apply(Call_Main_checkRepeat(depth_4_4.IntVal, int64(2), int64(0)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_15
		_dollar___unused_13_16 := gopurs_runtime.Apply(Call_Main_checkRepeat(int64(3), int64(2), int64(-4)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_16
		_dollar___unused_14_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply2(Call_Main_composeRepeats(depth_4_4.IntVal, int64(2)), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_14.IntVal, step_6_8.IntVal))
		}), func(value_14 int64) int64 {
			return gopurs_runtime.IntAdd(value_14, step_6_8.IntVal)
		}), gopurs_runtime.Int(seed_5_6.IntVal)).IntVal, gopurs_runtime.IntAdd(seed_5_6.IntVal, gopurs_runtime.IntMul(gopurs_runtime.IntAdd(depth_4_4.IntVal, int64(2)), step_6_8.IntVal))}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_17
		_dollar___unused_15_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply2(Call_Main_composeRepeats(int64(0), int64(0)), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_15.IntVal, step_6_8.IntVal))
		}), func(value_15 int64) int64 {
			return gopurs_runtime.IntAdd(value_15, step_6_8.IntVal)
		}), gopurs_runtime.Int(seed_5_6.IntVal)).IntVal, seed_5_6.IntVal}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_18
		smallDepthRef_16_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		refRd_st_21 := gopurs_runtime.AsEffectRef(smallDepthRef_16_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		smallDepth_17_20 := refRd_val_21
		_dollar___unused_18_22 := gopurs_runtime.Apply(Call_Main_checkPartialApplications(smallDepth_17_20.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_18_22
		_dollar___unused_19_23 := gopurs_runtime.Apply(Call_Main_checkEffectOrder(smallDepth_17_20.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_19_23
		_dollar___unused_20_24 := gopurs_runtime.Apply(Call_Main_checkArities(smallDepth_17_20.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_20_24
		_dollar___unused_21_25 := gopurs_runtime.Apply(Call_Main_checkBoundaries(smallDepth_17_20.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_21_25
		_dollar___unused_22_26 := gopurs_runtime.Apply(Call_Main_checkEffectBoundary(smallDepth_17_20.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_22_26
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_squarePlusOne(value_0 int64) int64 {
	return gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_0, value_0), int64(1))
}

func Call_Main_repeatEffects(v_0 int64) gopurs_runtime.Value {
	var __t3 gopurs_runtime.Value
	{
		if (v_0) == (int64(0)) {
			__t3 = gopurs_runtime.Func2(func(v1_1 gopurs_runtime.Value, seed_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					return seed_2
				})
			})
			goto end_branch_3
		}
	}
	{
		previous_1_0 := Call_Main_repeatEffects(gopurs_runtime.IntSub(v_0, int64(1)))
		__t3 = gopurs_runtime.Func2(func(step_2 gopurs_runtime.Value, seed_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_4_1 := gopurs_runtime.Apply2(previous_1_0, step_2, gopurs_runtime.Int(seed_3.IntVal))
				__local_var_5_2 := gopurs_runtime.Apply(__local_var_4_1, gopurs_runtime.Value{})
				return gopurs_runtime.Apply2(step_2, __local_var_5_2, gopurs_runtime.Value{})
			})
		})
	}
end_branch_3:
	return __t3
}

func Call_Main_repeatApply(v_0 int64) gopurs_runtime.Value {
	var __t1 gopurs_runtime.Value
	{
		if (v_0) == (int64(0)) {
			__t1 = gopurs_runtime.CountedIntIteratorValue(int64(0))
			goto end_branch_1
		}
	}
	{
		previous_1_0 := Call_Main_repeatApply(gopurs_runtime.IntSub(v_0, int64(1)))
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

func Call_Main_makeUncurriedBoundary(count_0 int64) gopurs_runtime.Value {
	previous_1_0 := Call_Main_repeatApply(count_0)
	return gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func2(func(b_3 gopurs_runtime.Value, __local_var_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return func() gopurs_runtime.Value {
				__fn := previous_1_0
				__delta := int64(1)
				__seed := gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(a_2.IntVal, func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
				}(int64(10), b_3.IntVal)), func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
				}(int64(100), __local_var_4.IntVal)))
				if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
					if (__fn.IntVal) == (int64(0)) {
						return __seed
					}
					return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
				}
				return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
			}()
		})
	})
}

func Call_Main_makeTypeAppBoundary(count_0 int64) gopurs_runtime.Value {
	previous_1_0 := Call_Main_repeatApply(count_0)
	return gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(b_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict2("left", "right", func() gopurs_runtime.Value {
				__fn := previous_1_0
				__delta := int64(1)
				__seed := gopurs_runtime.Int(a_2.IntVal)
				if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
					if (__fn.IntVal) == (int64(0)) {
						return __seed
					}
					return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
				}
				return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
			}(), b_3)
		})
	})
}

func Call_Main_makeThree(count_0 int64) gopurs_runtime.Value {
	previous_1_0 := Call_Main_repeatApply(count_0)
	return gopurs_runtime.Func3(func(a_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value, c_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			__fn := previous_1_0
			__delta := int64(1)
			__seed := gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(a_2.IntVal, func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(int64(10), b_3.IntVal)), func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(int64(100), c_4.IntVal)))
			if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
				if (__fn.IntVal) == (int64(0)) {
					return __seed
				}
				return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
			}
			return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
		}()
	})
}

func Call_Main_makeSix(count_0 int64) gopurs_runtime.Value {
	previous_1_0 := Call_Main_repeatApply(count_0)
	return gopurs_runtime.Func5(func(a_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value, c_4 gopurs_runtime.Value, d_5 gopurs_runtime.Value, e_6 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(f_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return func() gopurs_runtime.Value {
				__fn := previous_1_0
				__delta := int64(1)
				__seed := gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(a_2.IntVal, func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (49)))) <= ((uint64(2)) << (49)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
				}(int64(10), b_3.IntVal)), func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
				}(int64(100), c_4.IntVal)), func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (43)))) <= ((uint64(2)) << (43)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
				}(int64(1000), d_5.IntVal)), func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (39)))) <= ((uint64(2)) << (39)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
				}(int64(10000), e_6.IntVal)), func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (36)))) <= ((uint64(2)) << (36)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
				}(int64(100000), f_7.IntVal)))
				if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
					if (__fn.IntVal) == (int64(0)) {
						return __seed
					}
					return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
				}
				return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
			}()
		})
	})
}

func Call_Main_makeRecursiveBoundary(count_0 int64) gopurs_runtime.Value {
	previous_1_0 := Call_Main_repeatApply(count_0)
	_ = previous_1_0
	return gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
		var Call_local_Main_visit_3_1_0 func(int64) int64
		_ = Call_local_Main_visit_3_1_0
		Call_local_Main_visit_3_1_0 = func(n_4 int64) int64 {
			var __t2 int64
			{
				if (n_4) == (int64(0)) {
					__t2 = func() gopurs_runtime.Value {
						__fn := previous_1_0
						__delta := int64(1)
						__seed := gopurs_runtime.Int(a_2.IntVal)
						if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
							if (__fn.IntVal) == (int64(0)) {
								return __seed
							}
							return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
						}
						return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
					}().IntVal
					goto end_branch_2
				}
			}
			{
				__t2 = gopurs_runtime.IntAdd(Call_local_Main_visit_3_1_0(gopurs_runtime.IntSub(n_4, int64(1))), int64(1))
			}
		end_branch_2:
			return __t2
		}
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(Call_local_Main_visit_3_1_0(b_4.IntVal), Call_local_Main_visit_3_1_0(gopurs_runtime.IntAdd(b_4.IntVal, int64(1)))))
		}), func(b_4 int64) int64 {
			return gopurs_runtime.IntAdd(Call_local_Main_visit_3_1_0(b_4), Call_local_Main_visit_3_1_0(gopurs_runtime.IntAdd(b_4, int64(1))))
		})
	})
}

func Call_Main_makeLetBoundary(count_0 int64) gopurs_runtime.Value {
	previous_1_0 := Call_Main_repeatApply(count_0)
	return gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
		cached_3_1 := gopurs_runtime.Apply2(previous_1_0, Get_Main_squarePlusOne(), gopurs_runtime.Int(a_2.IntVal)).IntVal
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(cached_3_1, cached_3_1), b_4.IntVal))
		}), func(b_4 int64) int64 {
			return gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(cached_3_1, cached_3_1), b_4)
		})
	})
}

func Call_Main_makeEffectBoundary(count_0 int64, state_1 gopurs_runtime.Value) gopurs_runtime.Value {
	previous_2_0 := Call_Main_repeatApply(count_0)
	return gopurs_runtime.Func(func(a_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			refRd_st_2 := gopurs_runtime.AsEffectRef(state_1)
			refRd_st_2.Mu.Lock()
			refRd_val_2 := refRd_st_2.Val
			refRd_st_2.Mu.Unlock()
			offset_5_1 := refRd_val_2
			refWr_st_4 := gopurs_runtime.AsEffectRef(state_1)
			refWr_st_4.Mu.Lock()
			refWr_st_4.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(offset_5_1.IntVal, int64(1)))
			refWr_st_4.Mu.Unlock()
			return gopurs_runtime.Func(func(b_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(func() gopurs_runtime.Value {
					__fn := previous_2_0
					__delta := int64(1)
					__seed := gopurs_runtime.Int(gopurs_runtime.IntAdd(a_3.IntVal, offset_5_1.IntVal))
					if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
						if (__fn.IntVal) == (int64(0)) {
							return __seed
						}
						return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
					}
					return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
				}().IntVal, b_7.IntVal))
			})
		})
	})
}

func Call_Main_makeCallBoundary(count_0 int64, factory_1 gopurs_runtime.Value) gopurs_runtime.Value {
	previous_2_0 := Call_Main_repeatApply(count_0)
	return gopurs_runtime.Func(func(a_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(factory_1, gopurs_runtime.Int(func() gopurs_runtime.Value {
			__fn := previous_2_0
			__delta := int64(1)
			__seed := gopurs_runtime.Int(a_3.IntVal)
			if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
				if (__fn.IntVal) == (int64(0)) {
					return __seed
				}
				return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
			}
			return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
		}().IntVal))
	})
}

func Call_Main_makeBranchBoundary(count_0 int64) gopurs_runtime.Value {
	previous_1_0 := Call_Main_repeatApply(count_0)
	_ = previous_1_0
	return gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t1 gopurs_runtime.Value
		{
			if (a_2.IntVal) < (int64(0)) {
				__t1 = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return func() gopurs_runtime.Value {
						__fn := previous_1_0
						__delta := int64(1)
						__seed := gopurs_runtime.Int(gopurs_runtime.IntSub(a_2.IntVal, b_3.IntVal))
						if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
							if (__fn.IntVal) == (int64(0)) {
								return __seed
							}
							return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
						}
						return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
					}()
				}), func(b_3 int64) int64 {
					return func() gopurs_runtime.Value {
						__fn := previous_1_0
						__delta := int64(1)
						__seed := gopurs_runtime.Int(gopurs_runtime.IntSub(a_2.IntVal, b_3))
						if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
							if (__fn.IntVal) == (int64(0)) {
								return __seed
							}
							return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
						}
						return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
					}().IntVal
				})
				goto end_branch_1
			}
		}
		{
			__t1 = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(b_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return func() gopurs_runtime.Value {
					__fn := previous_1_0
					__delta := int64(1)
					__seed := gopurs_runtime.Int(gopurs_runtime.IntAdd(a_2.IntVal, func(guardedLeft int64, guardedRight int64) int64 {
						if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
							return int64(int32((guardedLeft) * (guardedRight)))
						}
						return gopurs_runtime.IntMul(guardedLeft, guardedRight)
					}(int64(2), b_3.IntVal)))
					if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
						if (__fn.IntVal) == (int64(0)) {
							return __seed
						}
						return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
					}
					return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
				}()
			}), func(b_3 int64) int64 {
				return func() gopurs_runtime.Value {
					__fn := previous_1_0
					__delta := int64(1)
					__seed := gopurs_runtime.Int(gopurs_runtime.IntAdd(a_2.IntVal, func(guardedLeft int64, guardedRight int64) int64 {
						if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
							return int64(int32((guardedLeft) * (guardedRight)))
						}
						return gopurs_runtime.IntMul(guardedLeft, guardedRight)
					}(int64(2), b_3)))
					if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
						if (__fn.IntVal) == (int64(0)) {
							return __seed
						}
						return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
					}
					return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
				}().IntVal
			})
		}
	end_branch_1:
		return __t1
	})
}

func Call_Main_composeRepeats(leftCount_0 int64, rightCount_1 int64) gopurs_runtime.Value {
	right_2_0 := Call_Main_repeatApply(rightCount_1)
	left_3_1 := Call_Main_repeatApply(leftCount_0)
	if (((left_3_1.Type) == (gopurs_runtime.TypeCountedIntIter)) && ((right_2_0.Type) == (gopurs_runtime.TypeCountedIntIter))) && ((uint64((left_3_1.IntVal) | (right_2_0.IntVal))) < ((1) << (62))) {
		return gopurs_runtime.CountedIntIteratorValue((left_3_1.IntVal) + (right_2_0.IntVal))
	}
	return gopurs_runtime.AddCountedIntIteratorsSlow(left_3_1, right_2_0)
}

func Call_Main_checkRepeat(count_0 int64, step_1 int64, seed_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{func() gopurs_runtime.Value {
		__fn := Call_Main_repeatApply(count_0)
		__delta := step_1
		__seed := gopurs_runtime.Int(seed_2)
		if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
			if (__fn.IntVal) == (int64(0)) {
				return __seed
			}
			return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
		}
		return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
	}().IntVal, gopurs_runtime.IntAdd(seed_2, gopurs_runtime.IntMul(count_0, step_1))}))
}

func Call_Main_checkPartialApplications(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply2(Call_Main_repeatApply(count_0), Get_Main_squarePlusOne(), gopurs_runtime.Int(int64(1))).IntVal, int64(26)}))
		_dollar___unused_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		_ = _dollar___unused_2_1
		_dollar___unused_3_2 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply2(Call_Main_repeatApply(count_0), Get_Main_squarePlusOne(), gopurs_runtime.Int(int64(2))).IntVal, int64(677)}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_2
		partialRef_4_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Call_Main_repeatApply(count_0), Get_Main_squarePlusOne()))
		refRd_st_5 := gopurs_runtime.AsEffectRef(partialRef_4_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		partial_5_4 := refRd_val_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(partial_5_4, gopurs_runtime.Int(int64(1))).IntVal, int64(26)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(partial_5_4, gopurs_runtime.Int(int64(2))).IntVal, int64(677)}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(partial_5_4, gopurs_runtime.Int(int64(0))).IntVal, int64(5)}), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkEffectOrder(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.StrWithCodeUnits("", 0))
		trace_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		var Call_local_Main_step_3_2 func(gopurs_runtime.Value) gopurs_runtime.Value = func(value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_4 := trace_2_1
				refMod_st_4 := gopurs_runtime.AsEffectRef(refMod_ref_4)
				refMod_st_4.Mu.Lock()
				refMod_cur_4 := refMod_st_4.Val
				refMod_st_4.Val = gopurs_runtime.Str(gopurs_runtime.ConcatString3(refMod_cur_4.StrVal(), Data_Show_ShowIntImpl(value_3.IntVal), ","))
				refMod_val_4 := gopurs_runtime.Value{}
				_ = refMod_val_4
				refMod_st_4.Mu.Unlock()
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntMul(value_3.IntVal, value_3.IntVal), int64(1)))
			})
		}
		_ = Call_local_Main_step_3_2
		var step_3_2 gopurs_runtime.Value
		_ = step_3_2
		step_3_2 = gopurs_runtime.Func(func(value_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_step_3_2(value_3_loop_val)
		})
		saturated_4_5 := gopurs_runtime.Apply3(Call_Main_repeatEffects(count_0), step_3_2, gopurs_runtime.Int(int64(1)), gopurs_runtime.Value{})
		refRd_st_7 := gopurs_runtime.AsEffectRef(trace_2_1)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		saturatedTrace_5_6 := refRd_val_7
		_dollar___unused_6_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{saturated_4_5.IntVal, int64(26)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_8
		_dollar___unused_7_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), BoxRec_Main_220637390(GRec_Main_220637390{saturatedTrace_5_6.StrVal(), "1,2,5,"}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_9
		refWr_st_11 := gopurs_runtime.AsEffectRef(trace_2_1)
		refWr_st_11.Mu.Lock()
		refWr_st_11.Val = gopurs_runtime.StrWithCodeUnits("", 0)
		refWr_st_11.Mu.Unlock()
		partialRef_9_12 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Call_Main_repeatEffects(count_0), step_3_2))
		refRd_st_14 := gopurs_runtime.AsEffectRef(partialRef_9_12)
		refRd_st_14.Mu.Lock()
		refRd_val_14 := refRd_st_14.Val
		refRd_st_14.Mu.Unlock()
		partial_10_13 := refRd_val_14
		refRd_st_16 := gopurs_runtime.AsEffectRef(trace_2_1)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		before_11_15 := refRd_val_16
		_dollar___unused_12_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), BoxRec_Main_220637390(GRec_Main_220637390{before_11_15.StrVal(), ""}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_17
		pendingRef_13_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(partial_10_13, gopurs_runtime.Int(int64(1))))
		refRd_st_20 := gopurs_runtime.AsEffectRef(pendingRef_13_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		pending_14_19 := refRd_val_20
		refRd_st_22 := gopurs_runtime.AsEffectRef(trace_2_1)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		beforeRun_15_21 := refRd_val_22
		_dollar___unused_16_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), BoxRec_Main_220637390(GRec_Main_220637390{beforeRun_15_21.StrVal(), ""}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_23
		first_17_24 := gopurs_runtime.Apply(pending_14_19, gopurs_runtime.Value{})
		refRd_st_26 := gopurs_runtime.AsEffectRef(trace_2_1)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		firstTrace_18_25 := refRd_val_26
		_dollar___unused_19_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{first_17_24.IntVal, int64(26)}), gopurs_runtime.Value{})
		_ = _dollar___unused_19_27
		_dollar___unused_20_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), BoxRec_Main_220637390(GRec_Main_220637390{firstTrace_18_25.StrVal(), "1,2,5,"}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_28
		second_21_29 := gopurs_runtime.Apply2(partial_10_13, gopurs_runtime.Int(int64(2)), gopurs_runtime.Value{})
		refRd_st_31 := gopurs_runtime.AsEffectRef(trace_2_1)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		secondTrace_22_30 := refRd_val_31
		_dollar___unused_23_32 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{second_21_29.IntVal, int64(677)}), gopurs_runtime.Value{})
		_ = _dollar___unused_23_32
		return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), BoxRec_Main_220637390(GRec_Main_220637390{secondTrace_22_30.StrVal(), "1,2,5,2,5,26,"}), gopurs_runtime.Value{})
	})
}

func Call_Main_checkEffectBoundary(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(10)))
		state_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		makerRef_3_2 := gopurs_runtime.NewEffectRef(Call_Main_makeEffectBoundary(count_0, state_2_1))
		refRd_st_4 := gopurs_runtime.AsEffectRef(makerRef_3_2)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		maker_4_3 := refRd_val_4
		pendingRef_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(maker_4_3, gopurs_runtime.Int(int64(1))))
		refRd_st_7 := gopurs_runtime.AsEffectRef(pendingRef_5_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		pending_6_6 := refRd_val_7
		refRd_st_9 := gopurs_runtime.AsEffectRef(state_2_1)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		beforeRun_7_8 := refRd_val_9
		_dollar___unused_8_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{beforeRun_7_8.IntVal, int64(10)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_10
		refWr_st_12 := gopurs_runtime.AsEffectRef(state_2_1)
		refWr_st_12.Mu.Lock()
		refWr_st_12.Val = gopurs_runtime.Int(int64(20))
		refWr_st_12.Mu.Unlock()
		first_10_13 := gopurs_runtime.Apply(pending_6_6, gopurs_runtime.Value{})
		refRd_st_15 := gopurs_runtime.AsEffectRef(state_2_1)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		afterRun_11_14 := refRd_val_15
		_dollar___unused_12_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{afterRun_11_14.IntVal, int64(21)}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_16
		refWr_st_18 := gopurs_runtime.AsEffectRef(state_2_1)
		refWr_st_18.Mu.Lock()
		refWr_st_18.Val = gopurs_runtime.Int(int64(100))
		refWr_st_18.Mu.Unlock()
		_dollar___unused_14_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(first_10_13, gopurs_runtime.Int(int64(2))).IntVal, int64(26)}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_19
		_dollar___unused_15_20 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(first_10_13, gopurs_runtime.Int(int64(5))).IntVal, int64(29)}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_20
		refRd_st_22 := gopurs_runtime.AsEffectRef(state_2_1)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		afterCalls_16_21 := refRd_val_22
		_dollar___unused_17_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{afterCalls_16_21.IntVal, int64(100)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_23
		second_18_24 := gopurs_runtime.Apply(pending_6_6, gopurs_runtime.Value{})
		refRd_st_26 := gopurs_runtime.AsEffectRef(state_2_1)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		afterSecondRun_19_25 := refRd_val_26
		_dollar___unused_20_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{afterSecondRun_19_25.IntVal, int64(101)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_27
		return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(second_18_24, gopurs_runtime.Int(int64(2))).IntVal, int64(106)}), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkBoundaries(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), Call_Main_makeLetBoundary(count_0))
		letRef_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(letRef_2_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		withLet_3_2 := refRd_val_3
		cachedRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(withLet_3_2, gopurs_runtime.Int(int64(1))))
		refRd_st_6 := gopurs_runtime.AsEffectRef(cachedRef_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		cached_5_5 := refRd_val_6
		_dollar___unused_6_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(cached_5_5, gopurs_runtime.Int(int64(2))).IntVal, int64(54)}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(cached_5_5, gopurs_runtime.Int(int64(7))).IntVal, int64(59)}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		_dollar___unused_8_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply2(withLet_3_2, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(-1))).IntVal, int64(1353)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		branchRef_9_10 := gopurs_runtime.NewEffectRef(Call_Main_makeBranchBoundary(count_0))
		refRd_st_12 := gopurs_runtime.AsEffectRef(branchRef_9_10)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		branch_10_11 := refRd_val_12
		negativeRef_11_13 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(branch_10_11, gopurs_runtime.Int(int64(-2))))
		refRd_st_15 := gopurs_runtime.AsEffectRef(negativeRef_11_13)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		negative_12_14 := refRd_val_15
		_dollar___unused_13_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(negative_12_14, gopurs_runtime.Int(int64(5))).IntVal, int64(-4)}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_16
		_dollar___unused_14_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(negative_12_14, gopurs_runtime.Int(int64(0))).IntVal, int64(1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_17
		_dollar___unused_15_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply2(branch_10_11, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(5))).IntVal, int64(15)}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_18
		recursiveRef_16_19 := gopurs_runtime.NewEffectRef(Call_Main_makeRecursiveBoundary(count_0))
		refRd_st_21 := gopurs_runtime.AsEffectRef(recursiveRef_16_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		recursive_17_20 := refRd_val_21
		visitRef_18_22 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(recursive_17_20, gopurs_runtime.Int(int64(7))))
		refRd_st_24 := gopurs_runtime.AsEffectRef(visitRef_18_22)
		refRd_st_24.Mu.Lock()
		refRd_val_24 := refRd_st_24.Val
		refRd_st_24.Mu.Unlock()
		visit_19_23 := refRd_val_24
		_dollar___unused_20_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(visit_19_23, gopurs_runtime.Int(int64(2))).IntVal, int64(25)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_25
		_dollar___unused_21_26 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(visit_19_23, gopurs_runtime.Int(int64(0))).IntVal, int64(21)}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_26
		factoryRef_22_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func2(func(a_22 gopurs_runtime.Value, b_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (46)))) <= ((uint64(2)) << (46)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(int64(100), a_22.IntVal), b_23.IntVal))
		}))
		refRd_st_29 := gopurs_runtime.AsEffectRef(factoryRef_22_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		factory_23_28 := refRd_val_29
		callRef_24_30 := gopurs_runtime.NewEffectRef(Call_Main_makeCallBoundary(count_0, factory_23_28))
		refRd_st_32 := gopurs_runtime.AsEffectRef(callRef_24_30)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		call_25_31 := refRd_val_32
		calledRef_26_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(call_25_31, gopurs_runtime.Int(int64(2))))
		refRd_st_35 := gopurs_runtime.AsEffectRef(calledRef_26_33)
		refRd_st_35.Mu.Lock()
		refRd_val_35 := refRd_st_35.Val
		refRd_st_35.Mu.Unlock()
		called_27_34 := refRd_val_35
		_dollar___unused_28_36 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(called_27_34, gopurs_runtime.Int(int64(7))).IntVal, int64(507)}), gopurs_runtime.Value{})
		_ = _dollar___unused_28_36
		_dollar___unused_29_37 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(called_27_34, gopurs_runtime.Int(int64(-1))).IntVal, int64(499)}), gopurs_runtime.Value{})
		_ = _dollar___unused_29_37
		uncurriedRef_30_38 := gopurs_runtime.NewEffectRef(Call_Main_makeUncurriedBoundary(count_0))
		refRd_st_40 := gopurs_runtime.AsEffectRef(uncurriedRef_30_38)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		uncurried_31_39 := refRd_val_40
		pairRef_32_41 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(uncurried_31_39, gopurs_runtime.Int(int64(1))))
		refRd_st_43 := gopurs_runtime.AsEffectRef(pairRef_32_41)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		pair_33_42 := refRd_val_43
		_dollar___unused_34_44 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.UncurriedApp2(pair_33_42, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))).IntVal, int64(324)}), gopurs_runtime.Value{})
		_ = _dollar___unused_34_44
		_dollar___unused_35_45 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.UncurriedApp2(pair_33_42, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(2))).IntVal, int64(234)}), gopurs_runtime.Value{})
		_ = _dollar___unused_35_45
		_dollar___unused_36_46 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.UncurriedApp2(gopurs_runtime.Apply(uncurried_31_39, gopurs_runtime.Int(int64(1))), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(-2))).IntVal, int64(-176)}), gopurs_runtime.Value{})
		_ = _dollar___unused_36_46
		typeAppRef_37_47 := gopurs_runtime.NewEffectRef(Call_Main_makeTypeAppBoundary(count_0))
		refRd_st_49 := gopurs_runtime.AsEffectRef(typeAppRef_37_47)
		refRd_st_49.Mu.Lock()
		refRd_val_49 := refRd_st_49.Val
		refRd_st_49.Mu.Unlock()
		typeApp_38_48 := refRd_val_49
		recordRef_39_50 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(typeApp_38_48, gopurs_runtime.Int(int64(7))))
		refRd_st_52 := gopurs_runtime.AsEffectRef(recordRef_39_50)
		refRd_st_52.Mu.Lock()
		refRd_val_52 := refRd_st_52.Val
		refRd_st_52.Mu.Unlock()
		record_40_51 := refRd_val_52
		_dollar___unused_41_53 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_leftIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rightIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), BoxRec_Main_2360408558(GRec_Main_2360408558{UnboxRec_Main_2487333797(gopurs_runtime.Apply(record_40_51, gopurs_runtime.Int(int64(2)))), GRec_Main_2487333797{int64(10), int64(2)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_53
		return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_leftIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rightIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), BoxRec_Main_2360408558(GRec_Main_2360408558{UnboxRec_Main_2487333797(gopurs_runtime.Apply(record_40_51, gopurs_runtime.Int(int64(-5)))), GRec_Main_2487333797{int64(10), int64(-5)}}), gopurs_runtime.Value{})
	})
}

func Call_Main_checkArities(count_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), Call_Main_makeThree(count_0))
		threeRef_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(threeRef_2_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		three_3_2 := refRd_val_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply3(three_3_2, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))).IntVal, gopurs_runtime.IntAdd(count_0, int64(321))}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		threePartialRef_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(three_3_2, gopurs_runtime.Int(int64(4))))
		refRd_st_7 := gopurs_runtime.AsEffectRef(threePartialRef_5_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		threePartial_6_6 := refRd_val_7
		_dollar___unused_7_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply2(threePartial_6_6, gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal, gopurs_runtime.IntAdd(count_0, int64(654))}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		_dollar___unused_8_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply2(threePartial_6_6, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(0))).IntVal, gopurs_runtime.IntAdd(count_0, int64(34))}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		sixRef_9_10 := gopurs_runtime.NewEffectRef(Call_Main_makeSix(count_0))
		refRd_st_12 := gopurs_runtime.AsEffectRef(sixRef_9_10)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		six_10_11 := refRd_val_12
		_dollar___unused_11_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply6(six_10_11, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal, gopurs_runtime.IntAdd(count_0, int64(654321))}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_13
		twoRef_12_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(six_10_11, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))))
		refRd_st_16 := gopurs_runtime.AsEffectRef(twoRef_12_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		two_13_15 := refRd_val_16
		_dollar___unused_14_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply4(two_13_15, gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(6))).IntVal, gopurs_runtime.IntAdd(count_0, int64(654321))}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_17
		_dollar___unused_15_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply4(two_13_15, gopurs_runtime.Int(int64(6)), gopurs_runtime.Int(int64(5)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(3))).IntVal, gopurs_runtime.IntAdd(count_0, int64(345621))}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_18
		fiveRef_16_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply5(six_10_11, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(int64(4)), gopurs_runtime.Int(int64(5))))
		refRd_st_21 := gopurs_runtime.AsEffectRef(fiveRef_16_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		five_17_20 := refRd_val_21
		_dollar___unused_18_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(five_17_20, gopurs_runtime.Int(int64(6))).IntVal, gopurs_runtime.IntAdd(count_0, int64(654321))}), gopurs_runtime.Value{})
		_ = _dollar___unused_18_22
		return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(five_17_20, gopurs_runtime.Int(int64(9))).IntVal, gopurs_runtime.IntAdd(count_0, int64(954321))}), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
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

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_4112330084(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[GRec_Main_2487333797] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[struct {
		P_left  int64
		P_right int64
	}])(unsafe.Pointer(in))
}

func UnboxRec_Main_2487333797(orig gopurs_runtime.Value) GRec_Main_2487333797 {
	_ = orig
	clone := struct {
		P_left  int64
		P_right int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "left" && recordProjection_keys.K1 == "right" {
			clone.P_left = recordProjection_value0
			clone.P_right = recordProjection_value1
			return clone
		}
	}
	clone.P_left = gopurs_runtime.RecordGet(orig, "left").IntVal
	clone.P_right = gopurs_runtime.RecordGet(orig, "right").IntVal
	return clone
}

func BoxRec_Main_220637390(orig GRec_Main_220637390) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(orig.P_actual), gopurs_runtime.Str(orig.P_expected))
}

func BoxRec_Main_2360408558(orig GRec_Main_2360408558) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", BoxRec_Main_2487333797(orig.P_actual), BoxRec_Main_2487333797(orig.P_expected))
}

func BoxRec_Main_2487333797(orig GRec_Main_2487333797) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("left", "right", gopurs_runtime.Int(orig.P_left), gopurs_runtime.Int(orig.P_right))
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}
