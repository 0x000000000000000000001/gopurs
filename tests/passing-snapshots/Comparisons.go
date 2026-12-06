package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_268117838 = struct {
	P_actual   uint32
	P_expected uint32
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

func Get_Main_checkOrdering() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box))
	})
}

func Get_Main_checkOrdering__156833608() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__156833608(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__337716003() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__337716003(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__390735183() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__390735183(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__311727631() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__311727631(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__1380916360() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__1380916360(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__4136366307() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__4136366307(__eta_norm_2_0_box.StrVal(), __eta_norm_1_1_box.StrVal(), uint32(__eta_norm_0_unused_2_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t_tag_2 uint32 = func(ordCmp_x_1 float64, ordCmp_y_1 float64) uint32 {
			if (ordCmp_x_1) < (ordCmp_y_1) {
				return uint32(1527465420)
			}
			if (ordCmp_x_1) == (ordCmp_y_1) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(1.0, 2.0)
		_ = __t_tag_2
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool((uint32(__t_tag_2) == 1527465420)))
		__local_var_1_3 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_3
		__local_var_2_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_2_4
		var __t_tag_7 uint32 = func(ordCmp_x_6 float64, ordCmp_y_6 float64) uint32 {
			if (ordCmp_x_6) < (ordCmp_y_6) {
				return uint32(1527465420)
			}
			if (ordCmp_x_6) == (ordCmp_y_6) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(3.0, 1.0)
		_ = __t_tag_7
		__local_var_3_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((uint32(__t_tag_7) == 380165415)), gopurs_runtime.Value{})
		_ = __local_var_3_5
		var __t_tag_10 uint32 = func(ordCmp_x_9 string, ordCmp_y_9 string) uint32 {
			if (ordCmp_x_9) < (ordCmp_y_9) {
				return uint32(1527465420)
			}
			if (ordCmp_x_9) == (ordCmp_y_9) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}("a", "b")
		_ = __t_tag_10
		__local_var_4_8 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((uint32(__t_tag_10) == 1527465420)), gopurs_runtime.Value{})
		_ = __local_var_4_8
		__local_var_5_11 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_5_11
		var __t_tag_14 uint32 = func(ordCmp_x_13 string, ordCmp_y_13 string) uint32 {
			if (ordCmp_x_13) < (ordCmp_y_13) {
				return uint32(1527465420)
			}
			if (ordCmp_x_13) == (ordCmp_y_13) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}("z", "a")
		_ = __t_tag_14
		__local_var_6_12 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((uint32(__t_tag_14) == 380165415)), gopurs_runtime.Value{})
		_ = __local_var_6_12
		__local_var_7_15 := gopurs_runtime.Apply(Call_Main_checkOrdering__4136366307("a", "b", uint32(1527465420)), gopurs_runtime.Value{})
		_ = __local_var_7_15
		__local_var_8_16 := gopurs_runtime.Apply(Call_Main_checkOrdering__311727631("é", "é", uint32(902936544)), gopurs_runtime.Value{})
		_ = __local_var_8_16
		__local_var_9_17 := gopurs_runtime.Apply(Call_Main_checkOrdering__1380916360("Ā", "ÿ", uint32(380165415)), gopurs_runtime.Value{})
		_ = __local_var_9_17
		__local_var_10_18 := gopurs_runtime.Apply(Call_Main_checkOrdering__4136366307("ÿ", "Ā", uint32(1527465420)), gopurs_runtime.Value{})
		_ = __local_var_10_18
		__local_var_11_19 := gopurs_runtime.Apply(Call_Main_checkOrdering__337716003("a", "b", uint32(1527465420)), gopurs_runtime.Value{})
		_ = __local_var_11_19
		__local_var_12_20 := gopurs_runtime.Apply(Call_Main_checkOrdering__390735183("é", "é", uint32(902936544)), gopurs_runtime.Value{})
		_ = __local_var_12_20
		__local_var_13_21 := gopurs_runtime.Apply(Call_Main_checkOrdering__156833608("éa", "é", uint32(380165415)), gopurs_runtime.Value{})
		_ = __local_var_13_21
		__local_var_14_22 := gopurs_runtime.Apply(Call_Main_checkOrdering__337716003("é", "éa", uint32(1527465420)), gopurs_runtime.Value{})
		_ = __local_var_14_22
		__local_var_15_23 := gopurs_runtime.Apply(Call_Main_checkOrdering__337716003("😀", "😁", uint32(1527465420)), gopurs_runtime.Value{})
		_ = __local_var_15_23
		__local_var_16_24 := gopurs_runtime.Apply(Call_Main_checkOrdering__156833608("😁", "😀", uint32(380165415)), gopurs_runtime.Value{})
		_ = __local_var_16_24
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_checkOrdering(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Eq0_1_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](gopurs_runtime.Apply(dictOrd_0.V0, gopurs_runtime.Value{}))
	_ = Eq0_1_0
	return gopurs_runtime.Func3(func(left_2 gopurs_runtime.Value, right_3 gopurs_runtime.Value, expected_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_5_1 := gopurs_runtime.Apply(Get_Effect_Ref__new(), left_2)
			leftRef_6_2 := gopurs_runtime.Apply(__local_var_5_1, gopurs_runtime.Value{})
			rightRef_7_3 := gopurs_runtime.NewEffectRef(right_3)
			refRd_st_5 := gopurs_runtime.AsEffectRef(leftRef_6_2)
			refRd_st_5.Mu.Lock()
			refRd_val_5 := refRd_st_5.Val
			refRd_st_5.Mu.Unlock()
			x_8_4 := refRd_val_5
			_ = x_8_4
			refRd_st_7 := gopurs_runtime.AsEffectRef(rightRef_7_3)
			refRd_st_7.Mu.Lock()
			refRd_val_7 := refRd_st_7.Val
			refRd_st_7.Mu.Unlock()
			y_9_6 := refRd_val_7
			_ = y_9_6
			__local_var_10_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(dictOrd_0.V1, x_8_4, y_9_6).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = __local_var_10_8
			var __t_tag_10 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_4, y_9_6)
			_ = __t_tag_10
			var __t_tag_11 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_11
			__local_var_11_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_10.IntVal) == 1527465420), (uint32(__t_tag_11) == 1527465420)}), gopurs_runtime.Value{})
			_ = __local_var_11_9
			var __t_tag_13 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_4, y_9_6)
			_ = __t_tag_13
			var __t_tag_14 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_14
			__local_var_12_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_13.IntVal) == 380165415) != (true), (uint32(__t_tag_14) == 380165415) != (true)}), gopurs_runtime.Value{})
			_ = __local_var_12_12
			var __t_tag_16 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_16
			__local_var_13_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_4, y_9_6).IntVal) != (0), (uint32(__t_tag_16) == 902936544)}), gopurs_runtime.Value{})
			_ = __local_var_13_15
			var __t_tag_18 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_18
			__local_var_14_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_4, y_9_6).IntVal) != (0)) != (true), (uint32(__t_tag_18) == 902936544) != (true)}), gopurs_runtime.Value{})
			_ = __local_var_14_17
			var __t_tag_20 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_4, y_9_6)
			_ = __t_tag_20
			var __t_tag_21 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_21
			__local_var_15_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_20.IntVal) == 1527465420) != (true), (uint32(__t_tag_21) == 1527465420) != (true)}), gopurs_runtime.Value{})
			_ = __local_var_15_19
			var __t_tag_23 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_4, y_9_6)
			_ = __t_tag_23
			var __t_tag_24 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_24
			__local_var_16_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_23.IntVal) == 380165415), (uint32(__t_tag_24) == 380165415)}), gopurs_runtime.Value{})
			_ = __local_var_16_22
			comparatorRef_17_25 := gopurs_runtime.NewEffectRef(dictOrd_0.V1)
			refRd_st_27 := gopurs_runtime.AsEffectRef(comparatorRef_17_25)
			refRd_st_27.Mu.Lock()
			refRd_val_27 := refRd_st_27.Val
			refRd_st_27.Mu.Unlock()
			comparator_18_26 := refRd_val_27
			__local_var_19_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_18_26, x_8_4, y_9_6).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = __local_var_19_28
			partialRef_20_29 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_18_26, x_8_4))
			refRd_st_31 := gopurs_runtime.AsEffectRef(partialRef_20_29)
			refRd_st_31.Mu.Lock()
			refRd_val_31 := refRd_st_31.Val
			refRd_st_31.Mu.Unlock()
			partial_21_30 := refRd_val_31
			_ = partial_21_30
			__local_var_22_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_21_30, y_9_6).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = __local_var_22_32
			__local_var_23_33 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_21_30, x_8_4).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
			_ = __local_var_23_33
			__local_var_24_34 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_21_30, y_9_6).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = __local_var_24_34
			lessThanRef_25_35 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_25 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t_tag_36 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_4, a2_25)
				_ = __t_tag_36
				return gopurs_runtime.Bool((uint32(__t_tag_36.IntVal) == 1527465420))
			}))
			refRd_st_38 := gopurs_runtime.AsEffectRef(lessThanRef_25_35)
			refRd_st_38.Mu.Lock()
			refRd_val_38 := refRd_st_38.Val
			refRd_st_38.Mu.Unlock()
			lessThan_26_37 := refRd_val_38
			_ = lessThan_26_37
			var __t_tag_40 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_40
			__local_var_27_39 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_26_37, y_9_6).IntVal) != (0), (uint32(__t_tag_40) == 1527465420)}), gopurs_runtime.Value{})
			_ = __local_var_27_39
			__local_var_28_41 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_26_37, x_8_4).IntVal) != (0), false}), gopurs_runtime.Value{})
			_ = __local_var_28_41
			var __t_tag_42 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_42
			return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_26_37, y_9_6).IntVal) != (0), (uint32(__t_tag_42) == 1527465420)}), gopurs_runtime.Value{})
		})
	})
}

//go:noinline
func Call_Main_checkOrdering__156833608(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Str(__eta_norm_2_0))
		__local_var_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		__local_var_5_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_4 := gopurs_runtime.AsEffectRef(__local_var_4_1)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		__local_var_6_3 := refRd_val_4
		refRd_st_6 := gopurs_runtime.AsEffectRef(__local_var_5_2)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		__local_var_7_5 := refRd_val_6
		__local_var_8_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_8 string, ordCmp_y_8 string) uint32 {
			if (ordCmp_x_8) < (ordCmp_y_8) {
				return uint32(1527465420)
			}
			if (ordCmp_x_8) == (ordCmp_y_8) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal()), uint32(380165415)}), gopurs_runtime.Value{})
		_ = __local_var_8_7
		var __t_tag_11 uint32 = func(ordCmp_x_10 string, ordCmp_y_10 string) uint32 {
			if (ordCmp_x_10) < (ordCmp_y_10) {
				return uint32(1527465420)
			}
			if (ordCmp_x_10) == (ordCmp_y_10) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_11
		__local_var_9_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_11) == 1527465420), false}), gopurs_runtime.Value{})
		_ = __local_var_9_9
		var __t_tag_14 uint32 = func(ordCmp_x_13 string, ordCmp_y_13 string) uint32 {
			if (ordCmp_x_13) < (ordCmp_y_13) {
				return uint32(1527465420)
			}
			if (ordCmp_x_13) == (ordCmp_y_13) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_14
		__local_var_10_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_14) == 380165415) != (true), false}), gopurs_runtime.Value{})
		_ = __local_var_10_12
		__local_var_11_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal()), false}), gopurs_runtime.Value{})
		_ = __local_var_11_15
		__local_var_12_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_12_16
		var __t_tag_19 uint32 = func(ordCmp_x_18 string, ordCmp_y_18 string) uint32 {
			if (ordCmp_x_18) < (ordCmp_y_18) {
				return uint32(1527465420)
			}
			if (ordCmp_x_18) == (ordCmp_y_18) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_19
		__local_var_13_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_19) == 1527465420) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_13_17
		var __t_tag_22 uint32 = func(ordCmp_x_21 string, ordCmp_y_21 string) uint32 {
			if (ordCmp_x_21) < (ordCmp_y_21) {
				return uint32(1527465420)
			}
			if (ordCmp_x_21) == (ordCmp_y_21) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_22
		__local_var_14_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_22) == 380165415), true}), gopurs_runtime.Value{})
		_ = __local_var_14_20
		__local_var_15_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_25 := gopurs_runtime.AsEffectRef(__local_var_15_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		__local_var_16_24 := refRd_val_25
		__local_var_17_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3), gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = __local_var_17_26
		__local_var_18_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3)))
		refRd_st_29 := gopurs_runtime.AsEffectRef(__local_var_18_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		__local_var_19_28 := refRd_val_29
		_ = __local_var_19_28
		__local_var_20_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = __local_var_20_30
		__local_var_21_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_21_31
		__local_var_22_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = __local_var_22_32
		__local_var_23_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t_tag_35 uint32 = func(ordCmp_x_34 string, ordCmp_y_34 string) uint32 {
				if (ordCmp_x_34) < (ordCmp_y_34) {
					return uint32(1527465420)
				}
				if (ordCmp_x_34) == (ordCmp_y_34) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(__local_var_6_3.StrVal(), a2_23.StrVal())
			_ = __t_tag_35
			return gopurs_runtime.Bool((uint32(__t_tag_35) == 1527465420))
		}))
		refRd_st_37 := gopurs_runtime.AsEffectRef(__local_var_23_33)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		__local_var_24_36 := refRd_val_37
		__local_var_25_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_25_38
		__local_var_26_39 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_26_39
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), false}), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkOrdering__337716003(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Str(__eta_norm_2_0))
		__local_var_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		__local_var_5_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_4 := gopurs_runtime.AsEffectRef(__local_var_4_1)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		__local_var_6_3 := refRd_val_4
		refRd_st_6 := gopurs_runtime.AsEffectRef(__local_var_5_2)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		__local_var_7_5 := refRd_val_6
		__local_var_8_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_8 string, ordCmp_y_8 string) uint32 {
			if (ordCmp_x_8) < (ordCmp_y_8) {
				return uint32(1527465420)
			}
			if (ordCmp_x_8) == (ordCmp_y_8) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal()), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = __local_var_8_7
		var __t_tag_11 uint32 = func(ordCmp_x_10 string, ordCmp_y_10 string) uint32 {
			if (ordCmp_x_10) < (ordCmp_y_10) {
				return uint32(1527465420)
			}
			if (ordCmp_x_10) == (ordCmp_y_10) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_11
		__local_var_9_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_11) == 1527465420), true}), gopurs_runtime.Value{})
		_ = __local_var_9_9
		var __t_tag_14 uint32 = func(ordCmp_x_13 string, ordCmp_y_13 string) uint32 {
			if (ordCmp_x_13) < (ordCmp_y_13) {
				return uint32(1527465420)
			}
			if (ordCmp_x_13) == (ordCmp_y_13) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_14
		__local_var_10_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_14) == 380165415) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_10_12
		__local_var_11_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal()), false}), gopurs_runtime.Value{})
		_ = __local_var_11_15
		__local_var_12_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_12_16
		var __t_tag_19 uint32 = func(ordCmp_x_18 string, ordCmp_y_18 string) uint32 {
			if (ordCmp_x_18) < (ordCmp_y_18) {
				return uint32(1527465420)
			}
			if (ordCmp_x_18) == (ordCmp_y_18) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_19
		__local_var_13_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_19) == 1527465420) != (true), false}), gopurs_runtime.Value{})
		_ = __local_var_13_17
		var __t_tag_22 uint32 = func(ordCmp_x_21 string, ordCmp_y_21 string) uint32 {
			if (ordCmp_x_21) < (ordCmp_y_21) {
				return uint32(1527465420)
			}
			if (ordCmp_x_21) == (ordCmp_y_21) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_22
		__local_var_14_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_22) == 380165415), false}), gopurs_runtime.Value{})
		_ = __local_var_14_20
		__local_var_15_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_25 := gopurs_runtime.AsEffectRef(__local_var_15_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		__local_var_16_24 := refRd_val_25
		__local_var_17_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3), gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = __local_var_17_26
		__local_var_18_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3)))
		refRd_st_29 := gopurs_runtime.AsEffectRef(__local_var_18_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		__local_var_19_28 := refRd_val_29
		_ = __local_var_19_28
		__local_var_20_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = __local_var_20_30
		__local_var_21_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_21_31
		__local_var_22_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = __local_var_22_32
		__local_var_23_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t_tag_35 uint32 = func(ordCmp_x_34 string, ordCmp_y_34 string) uint32 {
				if (ordCmp_x_34) < (ordCmp_y_34) {
					return uint32(1527465420)
				}
				if (ordCmp_x_34) == (ordCmp_y_34) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(__local_var_6_3.StrVal(), a2_23.StrVal())
			_ = __t_tag_35
			return gopurs_runtime.Bool((uint32(__t_tag_35) == 1527465420))
		}))
		refRd_st_37 := gopurs_runtime.AsEffectRef(__local_var_23_33)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		__local_var_24_36 := refRd_val_37
		__local_var_25_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = __local_var_25_38
		__local_var_26_39 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_26_39
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), true}), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkOrdering__390735183(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Str(__eta_norm_2_0))
		__local_var_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		__local_var_5_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_4 := gopurs_runtime.AsEffectRef(__local_var_4_1)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		__local_var_6_3 := refRd_val_4
		refRd_st_6 := gopurs_runtime.AsEffectRef(__local_var_5_2)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		__local_var_7_5 := refRd_val_6
		__local_var_8_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_8 string, ordCmp_y_8 string) uint32 {
			if (ordCmp_x_8) < (ordCmp_y_8) {
				return uint32(1527465420)
			}
			if (ordCmp_x_8) == (ordCmp_y_8) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal()), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_8_7
		var __t_tag_11 uint32 = func(ordCmp_x_10 string, ordCmp_y_10 string) uint32 {
			if (ordCmp_x_10) < (ordCmp_y_10) {
				return uint32(1527465420)
			}
			if (ordCmp_x_10) == (ordCmp_y_10) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_11
		__local_var_9_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_11) == 1527465420), false}), gopurs_runtime.Value{})
		_ = __local_var_9_9
		var __t_tag_14 uint32 = func(ordCmp_x_13 string, ordCmp_y_13 string) uint32 {
			if (ordCmp_x_13) < (ordCmp_y_13) {
				return uint32(1527465420)
			}
			if (ordCmp_x_13) == (ordCmp_y_13) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_14
		__local_var_10_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_14) == 380165415) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_10_12
		__local_var_11_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal()), true}), gopurs_runtime.Value{})
		_ = __local_var_11_15
		__local_var_12_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal())) != (true), false}), gopurs_runtime.Value{})
		_ = __local_var_12_16
		var __t_tag_19 uint32 = func(ordCmp_x_18 string, ordCmp_y_18 string) uint32 {
			if (ordCmp_x_18) < (ordCmp_y_18) {
				return uint32(1527465420)
			}
			if (ordCmp_x_18) == (ordCmp_y_18) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_19
		__local_var_13_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_19) == 1527465420) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_13_17
		var __t_tag_22 uint32 = func(ordCmp_x_21 string, ordCmp_y_21 string) uint32 {
			if (ordCmp_x_21) < (ordCmp_y_21) {
				return uint32(1527465420)
			}
			if (ordCmp_x_21) == (ordCmp_y_21) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_22
		__local_var_14_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_22) == 380165415), false}), gopurs_runtime.Value{})
		_ = __local_var_14_20
		__local_var_15_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_25 := gopurs_runtime.AsEffectRef(__local_var_15_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		__local_var_16_24 := refRd_val_25
		__local_var_17_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3), gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_17_26
		__local_var_18_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3)))
		refRd_st_29 := gopurs_runtime.AsEffectRef(__local_var_18_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		__local_var_19_28 := refRd_val_29
		_ = __local_var_19_28
		__local_var_20_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_20_30
		__local_var_21_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_21_31
		__local_var_22_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_22_32
		__local_var_23_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t_tag_35 uint32 = func(ordCmp_x_34 string, ordCmp_y_34 string) uint32 {
				if (ordCmp_x_34) < (ordCmp_y_34) {
					return uint32(1527465420)
				}
				if (ordCmp_x_34) == (ordCmp_y_34) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(__local_var_6_3.StrVal(), a2_23.StrVal())
			_ = __t_tag_35
			return gopurs_runtime.Bool((uint32(__t_tag_35) == 1527465420))
		}))
		refRd_st_37 := gopurs_runtime.AsEffectRef(__local_var_23_33)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		__local_var_24_36 := refRd_val_37
		__local_var_25_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_25_38
		__local_var_26_39 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_26_39
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), false}), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkOrdering__311727631(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Str(__eta_norm_2_0))
		__local_var_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		__local_var_5_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_4 := gopurs_runtime.AsEffectRef(__local_var_4_1)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		__local_var_6_3 := refRd_val_4
		refRd_st_6 := gopurs_runtime.AsEffectRef(__local_var_5_2)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		__local_var_7_5 := refRd_val_6
		__local_var_8_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_8 string, ordCmp_y_8 string) uint32 {
			if (ordCmp_x_8) < (ordCmp_y_8) {
				return uint32(1527465420)
			}
			if (ordCmp_x_8) == (ordCmp_y_8) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal()), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_8_7
		var __t_tag_11 uint32 = func(ordCmp_x_10 string, ordCmp_y_10 string) uint32 {
			if (ordCmp_x_10) < (ordCmp_y_10) {
				return uint32(1527465420)
			}
			if (ordCmp_x_10) == (ordCmp_y_10) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_11
		__local_var_9_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_11) == 1527465420), false}), gopurs_runtime.Value{})
		_ = __local_var_9_9
		var __t_tag_14 uint32 = func(ordCmp_x_13 string, ordCmp_y_13 string) uint32 {
			if (ordCmp_x_13) < (ordCmp_y_13) {
				return uint32(1527465420)
			}
			if (ordCmp_x_13) == (ordCmp_y_13) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_14
		__local_var_10_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_14) == 380165415) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_10_12
		__local_var_11_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal()), true}), gopurs_runtime.Value{})
		_ = __local_var_11_15
		__local_var_12_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal())) != (true), false}), gopurs_runtime.Value{})
		_ = __local_var_12_16
		var __t_tag_19 uint32 = func(ordCmp_x_18 string, ordCmp_y_18 string) uint32 {
			if (ordCmp_x_18) < (ordCmp_y_18) {
				return uint32(1527465420)
			}
			if (ordCmp_x_18) == (ordCmp_y_18) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_19
		__local_var_13_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_19) == 1527465420) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_13_17
		var __t_tag_22 uint32 = func(ordCmp_x_21 string, ordCmp_y_21 string) uint32 {
			if (ordCmp_x_21) < (ordCmp_y_21) {
				return uint32(1527465420)
			}
			if (ordCmp_x_21) == (ordCmp_y_21) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_22
		__local_var_14_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_22) == 380165415), false}), gopurs_runtime.Value{})
		_ = __local_var_14_20
		__local_var_15_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_25 := gopurs_runtime.AsEffectRef(__local_var_15_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		__local_var_16_24 := refRd_val_25
		__local_var_17_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3), gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_17_26
		__local_var_18_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3)))
		refRd_st_29 := gopurs_runtime.AsEffectRef(__local_var_18_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		__local_var_19_28 := refRd_val_29
		_ = __local_var_19_28
		__local_var_20_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_20_30
		__local_var_21_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_21_31
		__local_var_22_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_22_32
		__local_var_23_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t_tag_35 uint32 = func(ordCmp_x_34 string, ordCmp_y_34 string) uint32 {
				if (ordCmp_x_34) < (ordCmp_y_34) {
					return uint32(1527465420)
				}
				if (ordCmp_x_34) == (ordCmp_y_34) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(__local_var_6_3.StrVal(), a2_23.StrVal())
			_ = __t_tag_35
			return gopurs_runtime.Bool((uint32(__t_tag_35) == 1527465420))
		}))
		refRd_st_37 := gopurs_runtime.AsEffectRef(__local_var_23_33)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		__local_var_24_36 := refRd_val_37
		__local_var_25_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_25_38
		__local_var_26_39 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_26_39
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), false}), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkOrdering__1380916360(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Str(__eta_norm_2_0))
		__local_var_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		__local_var_5_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_4 := gopurs_runtime.AsEffectRef(__local_var_4_1)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		__local_var_6_3 := refRd_val_4
		refRd_st_6 := gopurs_runtime.AsEffectRef(__local_var_5_2)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		__local_var_7_5 := refRd_val_6
		__local_var_8_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_8 string, ordCmp_y_8 string) uint32 {
			if (ordCmp_x_8) < (ordCmp_y_8) {
				return uint32(1527465420)
			}
			if (ordCmp_x_8) == (ordCmp_y_8) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal()), uint32(380165415)}), gopurs_runtime.Value{})
		_ = __local_var_8_7
		var __t_tag_11 uint32 = func(ordCmp_x_10 string, ordCmp_y_10 string) uint32 {
			if (ordCmp_x_10) < (ordCmp_y_10) {
				return uint32(1527465420)
			}
			if (ordCmp_x_10) == (ordCmp_y_10) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_11
		__local_var_9_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_11) == 1527465420), false}), gopurs_runtime.Value{})
		_ = __local_var_9_9
		var __t_tag_14 uint32 = func(ordCmp_x_13 string, ordCmp_y_13 string) uint32 {
			if (ordCmp_x_13) < (ordCmp_y_13) {
				return uint32(1527465420)
			}
			if (ordCmp_x_13) == (ordCmp_y_13) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_14
		__local_var_10_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_14) == 380165415) != (true), false}), gopurs_runtime.Value{})
		_ = __local_var_10_12
		__local_var_11_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal()), false}), gopurs_runtime.Value{})
		_ = __local_var_11_15
		__local_var_12_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_12_16
		var __t_tag_19 uint32 = func(ordCmp_x_18 string, ordCmp_y_18 string) uint32 {
			if (ordCmp_x_18) < (ordCmp_y_18) {
				return uint32(1527465420)
			}
			if (ordCmp_x_18) == (ordCmp_y_18) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_19
		__local_var_13_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_19) == 1527465420) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_13_17
		var __t_tag_22 uint32 = func(ordCmp_x_21 string, ordCmp_y_21 string) uint32 {
			if (ordCmp_x_21) < (ordCmp_y_21) {
				return uint32(1527465420)
			}
			if (ordCmp_x_21) == (ordCmp_y_21) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_22
		__local_var_14_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_22) == 380165415), true}), gopurs_runtime.Value{})
		_ = __local_var_14_20
		__local_var_15_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_25 := gopurs_runtime.AsEffectRef(__local_var_15_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		__local_var_16_24 := refRd_val_25
		__local_var_17_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3), gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = __local_var_17_26
		__local_var_18_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3)))
		refRd_st_29 := gopurs_runtime.AsEffectRef(__local_var_18_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		__local_var_19_28 := refRd_val_29
		_ = __local_var_19_28
		__local_var_20_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = __local_var_20_30
		__local_var_21_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_21_31
		__local_var_22_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = __local_var_22_32
		__local_var_23_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t_tag_35 uint32 = func(ordCmp_x_34 string, ordCmp_y_34 string) uint32 {
				if (ordCmp_x_34) < (ordCmp_y_34) {
					return uint32(1527465420)
				}
				if (ordCmp_x_34) == (ordCmp_y_34) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(__local_var_6_3.StrVal(), a2_23.StrVal())
			_ = __t_tag_35
			return gopurs_runtime.Bool((uint32(__t_tag_35) == 1527465420))
		}))
		refRd_st_37 := gopurs_runtime.AsEffectRef(__local_var_23_33)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		__local_var_24_36 := refRd_val_37
		__local_var_25_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_25_38
		__local_var_26_39 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_26_39
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), false}), gopurs_runtime.Value{})
	})
}

//go:noinline
func Call_Main_checkOrdering__4136366307(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Str(__eta_norm_2_0))
		__local_var_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		__local_var_5_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_4 := gopurs_runtime.AsEffectRef(__local_var_4_1)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		__local_var_6_3 := refRd_val_4
		refRd_st_6 := gopurs_runtime.AsEffectRef(__local_var_5_2)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		__local_var_7_5 := refRd_val_6
		__local_var_8_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_8 string, ordCmp_y_8 string) uint32 {
			if (ordCmp_x_8) < (ordCmp_y_8) {
				return uint32(1527465420)
			}
			if (ordCmp_x_8) == (ordCmp_y_8) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal()), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = __local_var_8_7
		var __t_tag_11 uint32 = func(ordCmp_x_10 string, ordCmp_y_10 string) uint32 {
			if (ordCmp_x_10) < (ordCmp_y_10) {
				return uint32(1527465420)
			}
			if (ordCmp_x_10) == (ordCmp_y_10) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_11
		__local_var_9_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_11) == 1527465420), true}), gopurs_runtime.Value{})
		_ = __local_var_9_9
		var __t_tag_14 uint32 = func(ordCmp_x_13 string, ordCmp_y_13 string) uint32 {
			if (ordCmp_x_13) < (ordCmp_y_13) {
				return uint32(1527465420)
			}
			if (ordCmp_x_13) == (ordCmp_y_13) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_14
		__local_var_10_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_14) == 380165415) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_10_12
		__local_var_11_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal()), false}), gopurs_runtime.Value{})
		_ = __local_var_11_15
		__local_var_12_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((__local_var_6_3.StrVal()) == (__local_var_7_5.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = __local_var_12_16
		var __t_tag_19 uint32 = func(ordCmp_x_18 string, ordCmp_y_18 string) uint32 {
			if (ordCmp_x_18) < (ordCmp_y_18) {
				return uint32(1527465420)
			}
			if (ordCmp_x_18) == (ordCmp_y_18) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_19
		__local_var_13_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_19) == 1527465420) != (true), false}), gopurs_runtime.Value{})
		_ = __local_var_13_17
		var __t_tag_22 uint32 = func(ordCmp_x_21 string, ordCmp_y_21 string) uint32 {
			if (ordCmp_x_21) < (ordCmp_y_21) {
				return uint32(1527465420)
			}
			if (ordCmp_x_21) == (ordCmp_y_21) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_3.StrVal(), __local_var_7_5.StrVal())
		_ = __t_tag_22
		__local_var_14_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_22) == 380165415), false}), gopurs_runtime.Value{})
		_ = __local_var_14_20
		__local_var_15_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_25 := gopurs_runtime.AsEffectRef(__local_var_15_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		__local_var_16_24 := refRd_val_25
		__local_var_17_26 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3), gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = __local_var_17_26
		__local_var_18_27 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(__local_var_16_24, gopurs_runtime.NormalizeStringValue(__local_var_6_3)))
		refRd_st_29 := gopurs_runtime.AsEffectRef(__local_var_18_27)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		__local_var_19_28 := refRd_val_29
		_ = __local_var_19_28
		__local_var_20_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = __local_var_20_30
		__local_var_21_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = __local_var_21_31
		__local_var_22_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = __local_var_22_32
		__local_var_23_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t_tag_35 uint32 = func(ordCmp_x_34 string, ordCmp_y_34 string) uint32 {
				if (ordCmp_x_34) < (ordCmp_y_34) {
					return uint32(1527465420)
				}
				if (ordCmp_x_34) == (ordCmp_y_34) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(__local_var_6_3.StrVal(), a2_23.StrVal())
			_ = __t_tag_35
			return gopurs_runtime.Bool((uint32(__t_tag_35) == 1527465420))
		}))
		refRd_st_37 := gopurs_runtime.AsEffectRef(__local_var_23_33)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		__local_var_24_36 := refRd_val_37
		__local_var_25_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = __local_var_25_38
		__local_var_26_39 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_6_3)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_26_39
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_36, gopurs_runtime.NormalizeStringValue(__local_var_7_5)).IntVal) != (0), true}), gopurs_runtime.Value{})
	})
}
