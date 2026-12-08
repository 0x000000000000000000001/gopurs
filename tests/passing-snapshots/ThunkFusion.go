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

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_mul() gopurs_runtime.Value {
	return Get_Data_Semiring_intMul()
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(a_0_box.IntVal))
	})
}

var cache_Main_bind2 gopurs_runtime.Value
var once_Main_bind2 sync.Once

func Get_Main_bind2() gopurs_runtime.Value {
	once_Main_bind2.Do(func() {
		cache_Main_bind2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind2
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

var cache_Main_discard1 gopurs_runtime.Value
var once_Main_discard1 sync.Once

func Get_Main_discard1() gopurs_runtime.Value {
	once_Main_discard1.Do(func() {
		cache_Main_discard1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard1
}

func Get_Main_suspendVary__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendVary__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box.IntVal))
	})
}

func Get_Main_suspendVary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendVary(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box)
	})
}

func Get_Main_suspendTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendTwice(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_suspendOverwrite() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendOverwrite(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_suspendOrder__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendOrder__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_suspendOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendOrder(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_suspendConditionalInt() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendConditionalInt(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_suspendConditional() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendConditional(v_0_box.IntVal, (v1_1_box.IntVal) != (0), v2_2_box)
	})
}

func Get_Main_suspendClash_prime___gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendClash_prime___gopurs_strict_thunk_0(x_0_box.IntVal))
	})
}

func Get_Main_suspendClash_prime___gopurs_strict_thunk_1() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendClash_prime___gopurs_strict_thunk_1(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_suspendClash_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendClash_prime_(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_suspendAdds__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_suspendAdds__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box.IntVal))
	})
}

func Get_Main_suspendAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_suspendAdds(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box)
	})
}

func Get_Main_scheduleEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_scheduleEffects(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_runVary() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runVary(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal))
	})
}

func Get_Main_runTwice() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runTwice(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runRecursiveBody() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runRecursiveBody(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runRecursiveBinding() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runRecursiveBinding(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runOverwriteTotal() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOverwriteTotal(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runOverwrite() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(depth_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOverwrite(depth_0_box.IntVal))
	})
}

func Get_Main_runOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOrder(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runConditionalInt() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runConditionalInt(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runConditional() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, demand_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runConditional(depth_0_box.IntVal, (demand_1_box.IntVal) != (0)))
	})
}

func Get_Main_runClash() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runClash(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_runAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal))
	})
}

func Get_Main_keepSuspended() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_keepSuspended(depth_0_box.IntVal, seed_1_box.IntVal)
	})
}

func Get_Main_checkAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal)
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
		_dollar___unused_7_9 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(0), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_7_9
		_dollar___unused_8_10 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(1), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_8_10
		_dollar___unused_9_11 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(2), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_9_11
		_dollar___unused_10_12 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		_dollar___unused_11_13 := gopurs_runtime.Apply(Call_Main_checkAdds(depth_4_3.IntVal, seed_5_5.IntVal, step_6_7.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_11_13
		_dollar___unused_12_14 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), step_6_7.IntVal, seed_5_5.IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_12_14
		_dollar___unused_13_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_suspendOrder__gopurs_strict_thunk_0(int64(0), seed_5_5.IntVal), seed_5_5.IntVal}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_15
		_dollar___unused_14_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_suspendOrder__gopurs_strict_thunk_0(int64(3), seed_5_5.IntVal), int64(73)}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_16
		_dollar___unused_15_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_suspendVary__gopurs_strict_thunk_0(int64(3), int64(2), seed_5_5.IntVal), int64(30)}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_17
		_dollar___unused_16_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply2(Get_Main_suspendClash_prime___gopurs_strict_thunk_1(), gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(seed_5_5.IntVal)).IntVal, int64(10)}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_18
		_dollar___unused_17_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(100)), int64(107)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_19
		escaped__3314126478_18_20 := Call_Main_suspendAdds(int64(7), int64(2), gopurs_runtime.Func(func(v_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		}))
		_dollar___unused_19_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.IntAdd(gopurs_runtime.Apply(escaped__3314126478_18_20, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(escaped__3314126478_18_20, Get_Data_Unit_unit()).IntVal), int64(42)}), gopurs_runtime.Value{})
		_ = _dollar___unused_19_21
		_dollar___unused_20_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(Call_Main_suspendConditional(int64(3), false, gopurs_runtime.Func(func(v_20 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Unused seed was forced", 22))
		})), Get_Data_Unit_unit()).IntVal, int64(1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_22
		_dollar___unused_21_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_runOverwrite(int64(3)), int64(1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_23
		_dollar___unused_22_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(0), gopurs_runtime.Func(func(v_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal, seed_5_5.IntVal}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_24
		_dollar___unused_23_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(1), gopurs_runtime.Func(func(v_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal, int64(8)}), gopurs_runtime.Value{})
		_ = _dollar___unused_23_25
		_dollar___unused_24_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(Call_Main_suspendConditionalInt(int64(3), gopurs_runtime.Func(func(v_24 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal, int64(3)}), gopurs_runtime.Value{})
		_ = _dollar___unused_24_26
		_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{seed_5_5.IntVal, seed_5_5.IntVal}), gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(Call_Main_suspendOverwrite(int64(1), gopurs_runtime.Func(func(v2_26 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(2))
		})), Get_Data_Unit_unit()).IntVal, int64(1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_26_28
		_dollar___unused_27_29 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(Call_Main_suspendTwice(int64(0), gopurs_runtime.Func(func(v_27 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal, seed_5_5.IntVal}), gopurs_runtime.Value{})
		_ = _dollar___unused_27_29
		_dollar___unused_28_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{gopurs_runtime.Apply(Call_Main_suspendTwice(int64(3), gopurs_runtime.Func(func(v_28 gopurs_runtime.Value) gopurs_runtime.Value {
			return seed_5_5
		})), Get_Data_Unit_unit()).IntVal, int64(56)}), gopurs_runtime.Value{})
		_ = _dollar___unused_28_30
		_dollar___unused_29_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_runRecursiveBinding(int64(0), seed_5_5.IntVal), seed_5_5.IntVal}), gopurs_runtime.Value{})
		_ = _dollar___unused_29_31
		_dollar___unused_30_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_runRecursiveBinding(int64(3), seed_5_5.IntVal), int64(16)}), gopurs_runtime.Value{})
		_ = _dollar___unused_30_32
		_dollar___unused_31_33 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_runRecursiveBinding(depth_4_3.IntVal, seed_5_5.IntVal), gopurs_runtime.IntAdd(seed_5_5.IntVal, int64(3000))}), gopurs_runtime.Value{})
		_ = _dollar___unused_31_33
		_dollar___unused_32_34 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_runRecursiveBody(int64(0), seed_5_5.IntVal), func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMul(guardedLeft, guardedRight)
		}(int64(2), seed_5_5.IntVal)}), gopurs_runtime.Value{})
		_ = _dollar___unused_32_34
		_dollar___unused_33_35 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_runRecursiveBody(int64(3), seed_5_5.IntVal), int64(23)}), gopurs_runtime.Value{})
		_ = _dollar___unused_33_35
		_dollar___unused_34_36 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_runRecursiveBody(depth_4_3.IntVal, seed_5_5.IntVal), gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMul(guardedLeft, guardedRight)
		}(int64(2), seed_5_5.IntVal), int64(3000))}), gopurs_runtime.Value{})
		_ = _dollar___unused_34_36
		calls_35_37 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending__1854579232_36_38 := Call_Main_scheduleEffects(int64(3), gopurs_runtime.Func(func(v_36 gopurs_runtime.Value) gopurs_runtime.Value {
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
		_dollar___unused_38_43 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{before_37_41.IntVal, int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_38_43
		first_39_44 := gopurs_runtime.Apply2(pending__1854579232_36_38, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		second_40_45 := gopurs_runtime.Apply2(pending__1854579232_36_38, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		refRd_st_47 := gopurs_runtime.AsEffectRef(calls_35_37)
		refRd_st_47.Mu.Lock()
		refRd_val_47 := refRd_st_47.Val
		refRd_st_47.Mu.Unlock()
		after_41_46 := refRd_val_47
		_dollar___unused_42_48 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{first_39_44.IntVal, int64(10)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_48
		_dollar___unused_43_49 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{second_40_45.IntVal, int64(10)}), gopurs_runtime.Value{})
		_ = _dollar___unused_43_49
		_dollar___unused_44_50 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{after_41_46.IntVal, int64(2)}), gopurs_runtime.Value{})
		_ = _dollar___unused_44_50
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_negate(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
}

func Call_Main_suspendVary__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if (((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop))))) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
			v1_1_loop := int32(v1_1_loop)
			v2_2_loop := int32(v2_2_loop)
		suspendVary__gopurs_strict_thunk_0:
			for {
				if false {
					continue suspendVary__gopurs_strict_thunk_0
				}
				v_0 := v_0_loop
				_ = v_0
				v1_1 := v1_1_loop
				_ = v1_1
				v2_2 := v2_2_loop
				_ = v2_2
				{
					if (v_0) == (int32(0)) {
						return int64(v2_2)
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = (v1_1) + (v_0)
					v2_2_loop = (v2_2) + (int32(gopurs_runtime.IntMul(int64(v1_1), int64(v_0))))
					continue suspendVary__gopurs_strict_thunk_0
				}
			}
		}()
	}
suspendVary__gopurs_strict_thunk_0:
	for {
		if false {
			continue suspendVary__gopurs_strict_thunk_0
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var v2_2 int64 = v2_2_loop
		_ = v2_2
		{
			if (v_0) == (int64(0)) {
				return v2_2
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntAdd(v1_1, v_0)
			v2_2_loop = gopurs_runtime.IntAdd(v2_2, gopurs_runtime.IntMul(v1_1, v_0))
			continue suspendVary__gopurs_strict_thunk_0
		}
	}
}

func Call_Main_suspendVary(v_0_loop int64, v1_1_loop int64, v2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendVary:
	for {
		if false {
			continue suspendVary
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var v2_2 gopurs_runtime.Value = v2_2_loop
		_ = v2_2
		{
			if (v_0) == (int64(0)) {
				return v2_2
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntAdd(v1_1, v_0)
			v2_2_loop = gopurs_runtime.Func(func(v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v2_2, Get_Data_Unit_unit()).IntVal, gopurs_runtime.IntMul(v1_1, v_0)))
			})
			continue suspendVary
		}
	}
}

func Call_Main_suspendTwice(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendTwice:
	for {
		if false {
			continue suspendTwice
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal))
			})
			continue suspendTwice
		}
	}
}

func Call_Main_suspendOverwrite(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendOverwrite:
	for {
		if false {
			continue suspendOverwrite
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(v_0)
			})
			continue suspendOverwrite
		}
	}
}

func Call_Main_suspendOrder__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64) int64 {
suspendOrder__gopurs_strict_thunk_0:
	for {
		if false {
			continue suspendOrder__gopurs_strict_thunk_0
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(int64(2), v1_1), v_0)
			continue suspendOrder__gopurs_strict_thunk_0
		}
	}
}

func Call_Main_suspendOrder(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendOrder:
	for {
		if false {
			continue suspendOrder
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
				}(int64(2), gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal), v_0))
			})
			continue suspendOrder
		}
	}
}

func Call_Main_suspendConditionalInt(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendConditionalInt:
	for {
		if false {
			continue suspendConditionalInt
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				{
					if (v_0) == (int64(2)) {
						return gopurs_runtime.Int(v_0)
					}
				}
				{
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal, int64(1)))
				}
			})
			continue suspendConditionalInt
		}
	}
}

func Call_Main_suspendConditional(v_0_loop int64, v1_1_loop bool, v2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendConditional:
	for {
		if false {
			continue suspendConditional
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 bool = v1_1_loop
		_ = v1_1
		var v2_2 gopurs_runtime.Value = v2_2_loop
		_ = v2_2
		{
			if (v_0) == (int64(0)) {
				return v2_2
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = v1_1
			v2_2_loop = gopurs_runtime.Func(func(v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				{
					if v1_1 {
						return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v2_2, Get_Data_Unit_unit()).IntVal, int64(1)))
					}
				}
				{
					return gopurs_runtime.Int(v_0)
				}
			})
			continue suspendConditional
		}
	}
}

func Call_Main_suspendClash_prime___gopurs_strict_thunk_0(x_0 int64) int64 {
	return gopurs_runtime.IntAdd(x_0, int64(100))
}

//go:noinline
func Call_Main___gopurs_cold_affine_suspendClash_prime___gopurs_strict_thunk_1(v_0_loop int64, v1_1_loop int64) int64 {
	if (((v_0_loop) > (int64(0))) && ((v_0_loop) <= (int64(2147483647)))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		if (int64(1)) > (v_0_loop) {
			return v1_1_loop
		}
		scev_cnt := (uint64((v_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(v1_1_loop)) + (scev_cnt)))
	}
	if ((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
			v1_1_loop := int32(v1_1_loop)
		suspendClash_prime___gopurs_strict_thunk_1:
			for {
				if false {
					continue suspendClash_prime___gopurs_strict_thunk_1
				}
				v_0 := v_0_loop
				_ = v_0
				v1_1 := v1_1_loop
				_ = v1_1
				{
					if (v_0) == (int32(0)) {
						return int64(v1_1)
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = (v1_1) + (int32(1))
					continue suspendClash_prime___gopurs_strict_thunk_1
				}
			}
		}()
	}
suspendClash_prime___gopurs_strict_thunk_1:
	for {
		if false {
			continue suspendClash_prime___gopurs_strict_thunk_1
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntAdd(v1_1, int64(1))
			continue suspendClash_prime___gopurs_strict_thunk_1
		}
	}
}

func Call_Main_suspendClash_prime___gopurs_strict_thunk_1(v_0_loop int64, v1_1_loop int64) int64 {
	if (uint64((v_0_loop) - (1))) < (2147483647) {
		return int64(int32((uint64(v1_1_loop)) + (uint64(v_0_loop))))
	}
	return Call_Main___gopurs_cold_affine_suspendClash_prime___gopurs_strict_thunk_1(v_0_loop, v1_1_loop)
}

func Call_Main_suspendClash_prime_(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendClash_prime_:
	for {
		if false {
			continue suspendClash_prime_
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal, int64(1)))
			})
			continue suspendClash_prime_
		}
	}
}

//go:noinline
func Call_Main___gopurs_cold_affine_suspendAdds__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((((v_0_loop) > (int64(0))) && ((v_0_loop) <= (int64(2147483647)))) && ((v2_2_loop) == (int64(int32(v2_2_loop))))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		if (int64(1)) > (v_0_loop) {
			return v2_2_loop
		}
		scev_cnt := (uint64((v_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(v2_2_loop)) + ((scev_cnt) * (uint64(v1_1_loop)))))
	}
	if (((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop))))) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
			v1_1_loop := int32(v1_1_loop)
			v2_2_loop := int32(v2_2_loop)
		suspendAdds__gopurs_strict_thunk_0:
			for {
				if false {
					continue suspendAdds__gopurs_strict_thunk_0
				}
				v_0 := v_0_loop
				_ = v_0
				v1_1 := v1_1_loop
				_ = v1_1
				v2_2 := v2_2_loop
				_ = v2_2
				{
					if (v_0) == (int32(0)) {
						return int64(v2_2)
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = v1_1
					v2_2_loop = (v2_2) + (v1_1)
					continue suspendAdds__gopurs_strict_thunk_0
				}
			}
		}()
	}
suspendAdds__gopurs_strict_thunk_0:
	for {
		if false {
			continue suspendAdds__gopurs_strict_thunk_0
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var v2_2 int64 = v2_2_loop
		_ = v2_2
		{
			if (v_0) == (int64(0)) {
				return v2_2
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = v1_1
			v2_2_loop = gopurs_runtime.IntAdd(v2_2, v1_1)
			continue suspendAdds__gopurs_strict_thunk_0
		}
	}
}

func Call_Main_suspendAdds__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((uint64((v_0_loop) - (1))) < (2147483647)) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		return int64(int32((uint64(v2_2_loop)) + ((uint64(v_0_loop)) * (uint64(v1_1_loop)))))
	}
	return Call_Main___gopurs_cold_affine_suspendAdds__gopurs_strict_thunk_0(v_0_loop, v1_1_loop, v2_2_loop)
}

func Call_Main_suspendAdds(v_0_loop int64, v1_1_loop int64, v2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
suspendAdds:
	for {
		if false {
			continue suspendAdds
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var v2_2 gopurs_runtime.Value = v2_2_loop
		_ = v2_2
		{
			if (v_0) == (int64(0)) {
				return v2_2
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = v1_1
			v2_2_loop = gopurs_runtime.Func(func(v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v2_2, Get_Data_Unit_unit()).IntVal, v1_1))
			})
			continue suspendAdds
		}
	}
}

func Call_Main_scheduleEffects(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
scheduleEffects:
	for {
		if false {
			continue scheduleEffects
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					__local_var_3_0 := gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit())
					value_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4_1.IntVal, int64(1)))
				})
			})
			continue scheduleEffects
		}
	}
}

func Call_Main_runVary(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return Call_Main_suspendVary__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
}

func Call_Main_runTwice(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendTwice(depth_0, gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_runRecursiveBody(depth_0 int64, seed_1 int64) int64 {
	var Call_local_Main_visit_2_0_0 func(int64) int64
	_ = Call_local_Main_visit_2_0_0
	Call_local_Main_visit_2_0_0 = func(n_3 int64) int64 {
		{
			if (n_3) == (int64(0)) {
				return seed_1
			}
		}
		{
			return gopurs_runtime.IntAdd(Call_local_Main_visit_2_0_0(gopurs_runtime.IntSub(n_3, int64(1))), int64(1))
		}
	}
	return gopurs_runtime.IntAdd(Call_local_Main_visit_2_0_0(depth_0), gopurs_runtime.Apply(Call_Main_suspendAdds(depth_0, int64(2), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal)
}

func Call_Main_runRecursiveBinding(depth_0 int64, seed_1 int64) int64 {
	var Call_local_Main_visit_2_0_1 func(int64) int64
	_ = Call_local_Main_visit_2_0_1
	Call_local_Main_visit_2_0_1 = func(n_3 int64) int64 {
		{
			if (n_3) == (int64(0)) {
				return gopurs_runtime.Apply(Call_Main_suspendAdds(depth_0, int64(2), gopurs_runtime.Func(func(v_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Int(seed_1)
				})), Get_Data_Unit_unit()).IntVal
			}
		}
		{
			return gopurs_runtime.IntAdd(Call_local_Main_visit_2_0_1(gopurs_runtime.IntSub(n_3, int64(1))), int64(1))
		}
	}
	return Call_local_Main_visit_2_0_1(depth_0)
}

func Call_Main_runOverwriteTotal(depth_0 int64, seed_1 int64) int64 {
	{
		if (depth_0) == (int64(0)) {
			return seed_1
		}
	}
	{
		return gopurs_runtime.Apply(Call_Main_suspendOverwrite(gopurs_runtime.IntSub(depth_0, int64(1)), gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(depth_0)
		})), Get_Data_Unit_unit()).IntVal
	}
}

func Call_Main_runOverwrite(depth_0 int64) int64 {
	{
		if (depth_0) == (int64(0)) {
			return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Discarded seed was forced", 25)).IntVal
		}
	}
	{
		return gopurs_runtime.Apply(Call_Main_suspendOverwrite(gopurs_runtime.IntSub(depth_0, int64(1)), gopurs_runtime.Func(func(v2_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(depth_0)
		})), Get_Data_Unit_unit()).IntVal
	}
}

func Call_Main_runOrder(depth_0 int64, seed_1 int64) int64 {
	return Call_Main_suspendOrder__gopurs_strict_thunk_0(depth_0, seed_1)
}

func Call_Main_runConditionalInt(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendConditionalInt(depth_0, gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_runConditional(depth_0 int64, demand_1 bool) int64 {
	return gopurs_runtime.Apply(Call_Main_suspendConditional(depth_0, demand_1, gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Unused seed was forced", 22))
	})), Get_Data_Unit_unit()).IntVal
}

func Call_Main_runClash(depth_0 int64, seed_1 int64) int64 {
	return gopurs_runtime.Apply2(Get_Main_suspendClash_prime___gopurs_strict_thunk_1(), gopurs_runtime.Int(depth_0), gopurs_runtime.Int(seed_1)).IntVal
}

func Call_Main_runAdds(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return Call_Main_suspendAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
}

func Call_Main_keepSuspended(depth_0 int64, seed_1 int64) gopurs_runtime.Value {
	return Call_Main_suspendAdds(depth_0, int64(2), gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	}))
}

func Call_Main_checkAdds(depth_0 int64, seed_1 int64, step_2 int64) gopurs_runtime.Value {
	return Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_suspendAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1), gopurs_runtime.IntAdd(seed_1, gopurs_runtime.IntMul(depth_0, step_2))})
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}
