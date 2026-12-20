package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_suspendAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendAdds(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box)
	})
}

func Get_Main_runAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal))
	})
}

func Get_Main_checkAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal)
	})
}

func Get_Main_suspendOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendOrder(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_runOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOrder(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_suspendVary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendVary(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box)
	})
}

func Get_Main_runVary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runVary(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal))
	})
}

func Get_Main_suspendClash_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendClash_prime_(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_suspendClash_prime___gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendClash_prime___gopurs_strict_thunk_0(x_0_box.IntVal))
	})
}

func Get_Main_runClash() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runClash(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_keepSuspended() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_keepSuspended(depth_0_box.IntVal, seed_1_box.IntVal)
	})
}

func Get_Main_suspendConditional() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendConditional(_dollar_clause0_0_box.IntVal, (_dollar_clause1_1_box.IntVal) != (0), _dollar_clause2_2_box)
	})
}

func Get_Main_runConditional() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, demand_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runConditional(depth_0_box.IntVal, (demand_1_box.IntVal) != (0)))
	})
}

func Get_Main_suspendOverwrite() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendOverwrite(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_runOverwrite() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(depth_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOverwrite(depth_0_box.IntVal))
	})
}

func Get_Main_suspendConditionalInt() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendConditionalInt(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_runConditionalInt() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runConditionalInt(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runOverwriteTotal() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOverwriteTotal(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_suspendTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendTwice(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_runTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runTwice(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runRecursiveBinding() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runRecursiveBinding(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runRecursiveBody() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runRecursiveBody(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_scheduleEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_scheduleEffects(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		depthRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(1000)))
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
		_unused27_7_9 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(0), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused27_7_9
		_unused31_8_10 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(1), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused31_8_10
		_unused35_9_11 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(2), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused35_9_11
		_unused39_10_12 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused39_10_12
		_unused43_11_13 := gopurs_runtime.Apply(Call_Main_checkAdds(depth_4_3.IntVal, seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused43_11_13
		_unused47_12_14 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _unused47_12_14
		_unused52_13_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_suspendOrder(int64(0), gopurs_runtime.Func(func(_unused0_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), seed_5_5), gopurs_runtime.Value{})
		_ = _unused52_13_15
		_unused57_14_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_suspendOrder(int64(3), gopurs_runtime.Func(func(_unused0_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), gopurs_runtime.Int(int64(73))), gopurs_runtime.Value{})
		_ = _unused57_14_16
		_unused62_15_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_suspendVary(int64(3), int64(2), gopurs_runtime.Func(func(_unused0_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), gopurs_runtime.Int(int64(30))), gopurs_runtime.Value{})
		_ = _unused62_15_17
		_unused67_16_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply3(Get_Main_suspendClash_prime_(), gopurs_runtime.Int(int64(3)), gopurs_runtime.Func(func(_unused0_16 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		}), Get_Data_Unit_unit()), gopurs_runtime.Int(int64(10))), gopurs_runtime.Value{})
		_ = _unused67_16_18
		_unused72_17_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(100))), gopurs_runtime.Int(int64(107))), gopurs_runtime.Value{})
		_ = _unused72_17_19
		escaped_18_20 := Call_Main_suspendAdds(int64(7), int64(2), gopurs_runtime.Func(func(_unused0_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		}))
		_unused79_19_21 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(escaped_18_20, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(escaped_18_20, Get_Data_Unit_unit()).IntVal)), gopurs_runtime.Int(int64(42))), gopurs_runtime.Value{})
		_ = _unused79_19_21
		_unused84_20_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_suspendConditional(int64(3), false, gopurs_runtime.Func(func(_unused0_20 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Partial_Unsafe_unsafeCrashWith("Unused seed was forced")
		})), Get_Data_Unit_unit()), gopurs_runtime.Int(int64(1))), gopurs_runtime.Value{})
		_ = _unused84_20_22
		_unused89_21_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runOverwrite(int64(3))), gopurs_runtime.Int(int64(1))), gopurs_runtime.Value{})
		_ = _unused89_21_23
		_unused94_22_24 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(0), gopurs_runtime.Func(func(_unused0_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), seed_5_5), gopurs_runtime.Value{})
		_ = _unused94_22_24
		_unused99_23_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(1), gopurs_runtime.Func(func(_unused0_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), gopurs_runtime.Int(int64(8))), gopurs_runtime.Value{})
		_ = _unused99_23_25
		_unused104_24_26 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(3), gopurs_runtime.Func(func(_unused0_24 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), gopurs_runtime.Int(int64(3))), gopurs_runtime.Value{})
		_ = _unused104_24_26
		_unused109_25_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", seed_5_5, seed_5_5), gopurs_runtime.Value{})
		_ = _unused109_25_27
		_unused114_26_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_suspendOverwrite(int64(1), gopurs_runtime.Func(func(_unused2_26 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(2))
		})), Get_Data_Unit_unit()), gopurs_runtime.Int(int64(1))), gopurs_runtime.Value{})
		_ = _unused114_26_28
		_unused119_27_29 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_suspendTwice(int64(0), gopurs_runtime.Func(func(_unused0_27 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), seed_5_5), gopurs_runtime.Value{})
		_ = _unused119_27_29
		_unused124_28_30 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_suspendTwice(int64(3), gopurs_runtime.Func(func(_unused0_28 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), gopurs_runtime.Int(int64(56))), gopurs_runtime.Value{})
		_ = _unused124_28_30
		_unused129_29_31 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runRecursiveBinding(int64(0), seed_5_5.IntVal)), seed_5_5), gopurs_runtime.Value{})
		_ = _unused129_29_31
		_unused134_30_32 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runRecursiveBinding(int64(3), seed_5_5.IntVal)), gopurs_runtime.Int(int64(16))), gopurs_runtime.Value{})
		_ = _unused134_30_32
		_unused140_31_33 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runRecursiveBinding(depth_4_3.IntVal, seed_5_5.IntVal)), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(3000)))), gopurs_runtime.Value{})
		_ = _unused140_31_33
		_unused146_32_34 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runRecursiveBody(int64(0), seed_5_5.IntVal)), gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(int64(2), seed_5_5.IntVal))), gopurs_runtime.Value{})
		_ = _unused146_32_34
		_unused151_33_35 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runRecursiveBody(int64(3), seed_5_5.IntVal)), gopurs_runtime.Int(int64(23))), gopurs_runtime.Value{})
		_ = _unused151_33_35
		_unused158_34_36 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runRecursiveBody(depth_4_3.IntVal, seed_5_5.IntVal)), gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(int64(2), seed_5_5.IntVal), int64(3000)))), gopurs_runtime.Value{})
		_ = _unused158_34_36
		calls_35_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending_36_38 := Call_Main_scheduleEffects(int64(3), gopurs_runtime.Func(func(_unused164_36 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_40 := calls_35_37
				refMod_st_40 := gopurs_runtime.AsEffectRef(refMod_ref_40)
				refMod_st_40.Mu.Lock()
				refMod_cur_40 := refMod_st_40.Val
				refMod_st_40.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(refMod_cur_40.IntVal, int64(1)))
				refMod_val_40 := gopurs_runtime.Value{}
				_ = refMod_val_40
				refMod_st_40.Mu.Unlock()
				return seed_5_5
			})
		}))
		refRd_st_42 := gopurs_runtime.AsEffectRef(calls_35_37)
		refRd_st_42.Mu.Lock()
		refRd_val_42 := refRd_st_42.Val
		refRd_st_42.Mu.Unlock()
		before_37_41 := refRd_val_42
		_unused181_38_43 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", before_37_41, gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _unused181_38_43
		first_39_44 := gopurs_runtime.Apply2(pending_36_38, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		second_40_45 := gopurs_runtime.Apply2(pending_36_38, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		refRd_st_47 := gopurs_runtime.AsEffectRef(calls_35_37)
		refRd_st_47.Mu.Lock()
		refRd_val_47 := refRd_st_47.Val
		refRd_st_47.Mu.Unlock()
		after_41_46 := refRd_val_47
		_unused196_42_48 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", first_39_44, gopurs_runtime.Int(int64(10))), gopurs_runtime.Value{})
		_ = _unused196_42_48
		_unused201_43_49 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", second_40_45, gopurs_runtime.Int(int64(10))), gopurs_runtime.Value{})
		_ = _unused201_43_49
		_unused206_44_50 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", after_41_46, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{})
		_ = _unused206_44_50
		__ffi_effect_arg_52 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_52)
	})
}

func Call_Main_suspendAdds(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendAdds:
	for {
		if false {
			continue suspendAdds
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		var _dollar_clause2_2 gopurs_runtime.Value = _dollar_clause2_2_loop
		_ = _dollar_clause2_2
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause2_2
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = _dollar_clause1_1
			_dollar_clause2_2_loop = gopurs_runtime.Func(func(_unused2_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause2_2, Get_Data_Unit_unit()).IntVal, _dollar_clause1_1))
			})
			continue suspendAdds
		}
	}
}

func Call_Main_runAdds(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendAdds(depth_0, step_2, gopurs_runtime.Func(func(_unused0_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_checkAdds(depth_0 int64, seed_1 int64, step_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_suspendAdds(depth_0, step_2, gopurs_runtime.Func(func(_unused0_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_1, gopurs_runtime.IntMul(depth_0, step_2)))))
}

func Call_Main_suspendOrder(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendOrder:
	for {
		if false {
			continue suspendOrder
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 gopurs_runtime.Value = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
				}(int64(2), gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal), _dollar_clause0_0))
			})
			continue suspendOrder
		}
	}
}

func Call_Main_runOrder(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendOrder(depth_0, gopurs_runtime.Func(func(_unused0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_suspendVary(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendVary:
	for {
		if false {
			continue suspendVary
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		var _dollar_clause2_2 gopurs_runtime.Value = _dollar_clause2_2_loop
		_ = _dollar_clause2_2
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause2_2
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, _dollar_clause0_0)
			_dollar_clause2_2_loop = gopurs_runtime.Func(func(_unused3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause2_2, Get_Data_Unit_unit()).IntVal, gopurs_runtime.IntMul(_dollar_clause1_1, _dollar_clause0_0)))
			})
			continue suspendVary
		}
	}
}

func Call_Main_runVary(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendVary(depth_0, step_2, gopurs_runtime.Func(func(_unused0_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_suspendClash_prime_(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendClash_prime_:
	for {
		if false {
			continue suspendClash_prime_
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 gopurs_runtime.Value = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal, int64(1)))
			})
			continue suspendClash_prime_
		}
	}
}

func Call_Main_suspendClash_prime___gopurs_strict_thunk_0(x_0 int64) int64 {
	return gopurs_runtime.IntAdd(x_0, int64(100))
}

func Call_Main_runClash(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply3(Get_Main_suspendClash_prime_(), gopurs_runtime.Int(depth_0), gopurs_runtime.Func(func(_unused0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	}), Get_Data_Unit_unit()).IntVal
}

func Call_Main_keepSuspended(depth_0 int64, seed_1 int64) gopurs_runtime.Value {
	return Call_Main_suspendAdds(depth_0, int64(2), gopurs_runtime.Func(func(_unused0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	}))
}

func Call_Main_suspendConditional(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop bool, _dollar_clause2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendConditional:
	for {
		if false {
			continue suspendConditional
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 bool = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		var _dollar_clause2_2 gopurs_runtime.Value = _dollar_clause2_2_loop
		_ = _dollar_clause2_2
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause2_2
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = _dollar_clause1_1
			_dollar_clause2_2_loop = gopurs_runtime.Func(func(_unused2_3 gopurs_runtime.Value) gopurs_runtime.Value {
				if _dollar_clause1_1 {
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause2_2, Get_Data_Unit_unit()).IntVal, int64(1)))
				} else {
					return gopurs_runtime.Int(_dollar_clause0_0)
				}
			})
			continue suspendConditional
		}
	}
}

func Call_Main_runConditional(depth_0 int64, demand_1 bool) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendConditional(depth_0, demand_1, gopurs_runtime.Func(func(_unused0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Partial_Unsafe_unsafeCrashWith("Unused seed was forced")
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_suspendOverwrite(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendOverwrite:
	for {
		if false {
			continue suspendOverwrite
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 gopurs_runtime.Value = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(_dollar_clause0_0)
			})
			continue suspendOverwrite
		}
	}
}

func Call_Main_runOverwrite(depth_0 int64) int64 {
	{
		if (depth_0) == (int64(0)) {
			return Call_Partial_Unsafe_unsafeCrashWith("Discarded seed was forced").IntVal
		}
	}
	{
		return gopurs_runtime.Apply(Call_Main_suspendOverwrite(gopurs_runtime.IntSub(depth_0, int64(1)), gopurs_runtime.Func(func(_unused2_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(depth_0)
		})), Get_Data_Unit_unit()).IntVal
	}
}

func Call_Main_suspendConditionalInt(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendConditionalInt:
	for {
		if false {
			continue suspendConditionalInt
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 gopurs_runtime.Value = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				{
					if (_dollar_clause0_0) == (int64(2)) {
						return gopurs_runtime.Int(_dollar_clause0_0)
					}
				}
				{
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal, int64(1)))
				}
			})
			continue suspendConditionalInt
		}
	}
}

func Call_Main_runConditionalInt(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendConditionalInt(depth_0, gopurs_runtime.Func(func(_unused0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_runOverwriteTotal(depth_0 int64, seed_1 int64) int64 {
	{
		if (depth_0) == (int64(0)) {
			return seed_1
		}
	}
	{
		return gopurs_runtime.Apply(Call_Main_suspendOverwrite(gopurs_runtime.IntSub(depth_0, int64(1)), gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(depth_0)
		})), Get_Data_Unit_unit()).IntVal
	}
}

func Call_Main_suspendTwice(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendTwice:
	for {
		if false {
			continue suspendTwice
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 gopurs_runtime.Value = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal))
			})
			continue suspendTwice
		}
	}
}

func Call_Main_runTwice(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendTwice(depth_0, gopurs_runtime.Func(func(_unused0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main___gopurs_localrec_1(__cap_0 int64, __cap_1 int64, n_3 int64) int64 {
	{
		if (n_3) == (int64(0)) {
			return gopurs_runtime.Apply(Call_Main_suspendAdds(__cap_0, int64(2), gopurs_runtime.Func(func(_unused3_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__cap_1)
			})), Get_Data_Unit_unit()).IntVal
		}
	}
	{
		return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_1(__cap_0, __cap_1, gopurs_runtime.IntSub(n_3, int64(1))), int64(1))
	}
}

func Call_Main_runRecursiveBinding(depth_0 int64, seed_1 int64) int64 {
	return Call_Main___gopurs_localrec_1(depth_0, seed_1, depth_0)
}

func Call_Main___gopurs_localrec_3(__cap_0 int64, n_3 int64) int64 {
	{
		if (n_3) == (int64(0)) {
			return __cap_0
		}
	}
	{
		return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_3(__cap_0, gopurs_runtime.IntSub(n_3, int64(1))), int64(1))
	}
}

func Call_Main_runRecursiveBody(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.IntAdd(Call_Main___gopurs_localrec_3(seed_1, depth_0), gopurs_runtime.Apply(Call_Main_suspendAdds(depth_0, int64(2), gopurs_runtime.Func(func(_unused7_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal)
}

func Call_Main_scheduleEffects(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
scheduleEffects:
	for {
		if false {
			continue scheduleEffects
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 gopurs_runtime.Value = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					__local_var_3_0 := gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit())
					value_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4_1.IntVal, int64(1)))
				})
			})
			continue scheduleEffects
		}
	}
}
