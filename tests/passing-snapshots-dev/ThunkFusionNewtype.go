package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_Lazy() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Lazy)
}

func Get_Main_go__defer() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_go__defer)
}

func Get_Main_force() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_force)
}

func Get_Main_wrapIncrements() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapIncrements(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_runIncrements() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runIncrements(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_wrapAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapAdds(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box)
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

func Get_Main_wrapOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapOrder(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

func Get_Main_runOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOrder(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_keepWrapped() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_keepWrapped(depth_0_box.IntVal, seed_1_box.IntVal)
	})
}

func Get_Main_wrapEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapEffects(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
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
		_unused28_7_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_wrapIncrements(int64(0), gopurs_runtime.Func(func(_unused2_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), seed_5_5), gopurs_runtime.Value{})
		_ = _unused28_7_9
		_unused34_8_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_wrapIncrements(int64(1), gopurs_runtime.Func(func(_unused2_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(1)))), gopurs_runtime.Value{})
		_ = _unused34_8_10
		_unused40_9_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_wrapIncrements(depth_4_3.IntVal, gopurs_runtime.Func(func(_unused2_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_5_5.IntVal, depth_4_3.IntVal))), gopurs_runtime.Value{})
		_ = _unused40_9_11
		_unused44_10_12 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(0), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused44_10_12
		_unused48_11_13 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(1), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused48_11_13
		_unused52_12_14 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused52_12_14
		_unused56_13_15 := gopurs_runtime.Apply(Call_Main_checkAdds(depth_4_3.IntVal, seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _unused56_13_15
		_unused60_14_16 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _unused60_14_16
		_unused65_15_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_wrapOrder(int64(0), gopurs_runtime.Func(func(_unused2_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), seed_5_5), gopurs_runtime.Value{})
		_ = _unused65_15_17
		_unused70_16_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_wrapOrder(int64(1), gopurs_runtime.Func(func(_unused2_16 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), gopurs_runtime.Int(int64(15))), gopurs_runtime.Value{})
		_ = _unused70_16_18
		_unused75_17_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_wrapOrder(int64(3), gopurs_runtime.Func(func(_unused2_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()), gopurs_runtime.Int(int64(73))), gopurs_runtime.Value{})
		_ = _unused75_17_19
		escapedRef_18_20 := gopurs_runtime.NewEffectRef(Call_Main_wrapIncrements(depth_4_3.IntVal, gopurs_runtime.Func(func(_unused1_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})))
		refRd_st_22 := gopurs_runtime.AsEffectRef(escapedRef_18_20)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		escaped_19_21 := refRd_val_22
		_unused93_20_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(escaped_19_21, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(escaped_19_21, Get_Data_Unit_unit()).IntVal)), gopurs_runtime.Int(int64(int32((int64(2))*(gopurs_runtime.IntAdd(seed_5_5.IntVal, depth_4_3.IntVal)))))), gopurs_runtime.Value{})
		_ = _unused93_20_23
		calls_21_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending_22_25 := Call_Main_wrapEffects(int64(3), gopurs_runtime.Func(func(_unused100_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_27 := calls_21_24
				refMod_st_27 := gopurs_runtime.AsEffectRef(refMod_ref_27)
				refMod_st_27.Mu.Lock()
				refMod_cur_27 := refMod_st_27.Val
				refMod_st_27.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(refMod_cur_27.IntVal, int64(1)))
				refMod_val_27 := gopurs_runtime.Value{}
				_ = refMod_val_27
				refMod_st_27.Mu.Unlock()
				return seed_5_5
			})
		}))
		refRd_st_29 := gopurs_runtime.AsEffectRef(calls_21_24)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		before_23_28 := refRd_val_29
		_unused117_24_30 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", before_23_28, gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _unused117_24_30
		first_25_31 := gopurs_runtime.Apply2(pending_22_25, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		second_26_32 := gopurs_runtime.Apply2(pending_22_25, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		refRd_st_34 := gopurs_runtime.AsEffectRef(calls_21_24)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		after_27_33 := refRd_val_34
		_unused134_28_35 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", first_25_31, gopurs_runtime.Int(int64(10))), gopurs_runtime.Value{})
		_ = _unused134_28_35
		_unused139_29_36 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", second_26_32, gopurs_runtime.Int(int64(10))), gopurs_runtime.Value{})
		_ = _unused139_29_36
		_unused144_30_37 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", after_27_33, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{})
		_ = _unused144_30_37
		__ffi_effect_arg_39 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_39)
	})
}

func Call_Main_Lazy(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_go__defer(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_force(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(_arg0_0, Get_Data_Unit_unit())
}

func Call_Main_wrapIncrements(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapIncrements:
	for {
		if false {
			continue wrapIncrements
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
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal, int64(1)))
			})
			continue wrapIncrements
		}
	}
}

func Call_Main_runIncrements(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_wrapIncrements(depth_0, gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_wrapAdds(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapAdds:
	for {
		if false {
			continue wrapAdds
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
			_dollar_clause2_2_loop = gopurs_runtime.Func(func(_unused3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(_dollar_clause2_2, Get_Data_Unit_unit()).IntVal, _dollar_clause1_1))
			})
			continue wrapAdds
		}
	}
}

func Call_Main_runAdds(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_wrapAdds(depth_0, step_2, gopurs_runtime.Func(func(_unused2_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_checkAdds(depth_0 int64, seed_1 int64, step_2 int64) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_wrapAdds(depth_0, step_2, gopurs_runtime.Func(func(_unused2_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_1, gopurs_runtime.IntMul(depth_0, step_2)))))
}

func Call_Main_wrapOrder(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapOrder:
	for {
		if false {
			continue wrapOrder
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
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
				}(int64(2), gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit()).IntVal), _dollar_clause0_0))
			})
			continue wrapOrder
		}
	}
}

func Call_Main_runOrder(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_wrapOrder(depth_0, gopurs_runtime.Func(func(_unused2_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_keepWrapped(depth_0 int64, seed_1 int64) gopurs_runtime.Value {
	return Call_Main_wrapIncrements(depth_0, gopurs_runtime.Func(func(_unused1_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	}))
}

func Call_Main_wrapEffects(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapEffects:
	for {
		if false {
			continue wrapEffects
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
			_dollar_clause1_1_loop = gopurs_runtime.Func(func(_unused3_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					__local_var_3_0 := gopurs_runtime.Apply(_dollar_clause1_1, Get_Data_Unit_unit())
					value_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4_1.IntVal, int64(1)))
				})
			})
			continue wrapEffects
		}
	}
}
