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
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool((1.0) < (2.0)))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		var __t_tag_5 uint32 = func(ordCmp_x_4 float64, ordCmp_y_4 float64) uint32 {
			if (ordCmp_x_4) < (ordCmp_y_4) {
				return uint32(1527465420)
			}
			if (ordCmp_x_4) == (ordCmp_y_4) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(3.0, 1.0)
		_ = __t_tag_5
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((uint32(__t_tag_5) == 380165415)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(("a") < ("b")), gopurs_runtime.Value{})
		_ = _dollar___unused_4_6
		_dollar___unused_5_7 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		_dollar___unused_6_8 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(("z") > ("a")), gopurs_runtime.Value{})
		_ = _dollar___unused_6_8
		_dollar___unused_7_9 := Exec_Main_checkOrdering__4136366307("a", "b", uint32(1527465420))
		_ = _dollar___unused_7_9
		_dollar___unused_8_10 := Exec_Main_checkOrdering__311727631("é", "é", uint32(902936544))
		_ = _dollar___unused_8_10
		_dollar___unused_9_11 := Exec_Main_checkOrdering__1380916360("Ā", "ÿ", uint32(380165415))
		_ = _dollar___unused_9_11
		_dollar___unused_10_12 := Exec_Main_checkOrdering__4136366307("ÿ", "Ā", uint32(1527465420))
		_ = _dollar___unused_10_12
		_dollar___unused_11_13 := Exec_Main_checkOrdering__337716003("a", "b", uint32(1527465420))
		_ = _dollar___unused_11_13
		_dollar___unused_12_14 := Exec_Main_checkOrdering__390735183("é", "é", uint32(902936544))
		_ = _dollar___unused_12_14
		_dollar___unused_13_15 := Exec_Main_checkOrdering__156833608("éa", "é", uint32(380165415))
		_ = _dollar___unused_13_15
		_dollar___unused_14_16 := Exec_Main_checkOrdering__337716003("é", "éa", uint32(1527465420))
		_ = _dollar___unused_14_16
		_dollar___unused_15_17 := Exec_Main_checkOrdering__337716003("😀", "😁", uint32(1527465420))
		_ = _dollar___unused_15_17
		_dollar___unused_16_18 := Exec_Main_checkOrdering__156833608("😁", "😀", uint32(380165415))
		_ = _dollar___unused_16_18
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_checkOrdering(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Eq0_1_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](gopurs_runtime.Apply(dictOrd_0.V0, gopurs_runtime.Value{}))
	_ = Eq0_1_0
	return gopurs_runtime.Func3(func(left_2 gopurs_runtime.Value, right_3 gopurs_runtime.Value, expected_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			leftRef_6_1 := gopurs_runtime.NewEffectRef(left_2)
			rightRef_7_2 := gopurs_runtime.NewEffectRef(right_3)
			refRd_st_4 := gopurs_runtime.AsEffectRef(leftRef_6_1)
			refRd_st_4.Mu.Lock()
			refRd_val_4 := refRd_st_4.Val
			refRd_st_4.Mu.Unlock()
			x_8_3 := refRd_val_4
			_ = x_8_3
			refRd_st_6 := gopurs_runtime.AsEffectRef(rightRef_7_2)
			refRd_st_6.Mu.Lock()
			refRd_val_6 := refRd_st_6.Val
			refRd_st_6.Mu.Unlock()
			y_9_5 := refRd_val_6
			_ = y_9_5
			_dollar___unused_10_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_10_7
			var __t_tag_9 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_9
			var __t_tag_10 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_10
			_dollar___unused_11_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_9.IntVal) == 1527465420), (uint32(__t_tag_10) == 1527465420)}), gopurs_runtime.Value{})
			_ = _dollar___unused_11_8
			var __t_tag_12 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_12
			var __t_tag_13 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_13
			_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_12.IntVal) == 380165415) != (true), (uint32(__t_tag_13) == 380165415) != (true)}), gopurs_runtime.Value{})
			_ = _dollar___unused_12_11
			var __t_tag_15 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_15
			_dollar___unused_13_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_3, y_9_5).IntVal) != (0), (uint32(__t_tag_15) == 902936544)}), gopurs_runtime.Value{})
			_ = _dollar___unused_13_14
			var __t_tag_17 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_17
			_dollar___unused_14_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_3, y_9_5).IntVal) != (0)) != (true), (uint32(__t_tag_17) == 902936544) != (true)}), gopurs_runtime.Value{})
			_ = _dollar___unused_14_16
			var __t_tag_19 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_19
			var __t_tag_20 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_20
			_dollar___unused_15_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_19.IntVal) == 1527465420) != (true), (uint32(__t_tag_20) == 1527465420) != (true)}), gopurs_runtime.Value{})
			_ = _dollar___unused_15_18
			var __t_tag_22 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_22
			var __t_tag_23 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_23
			_dollar___unused_16_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(uint32(__t_tag_22.IntVal) == 380165415), (uint32(__t_tag_23) == 380165415)}), gopurs_runtime.Value{})
			_ = _dollar___unused_16_21
			comparatorRef_17_24 := gopurs_runtime.NewEffectRef(dictOrd_0.V1)
			refRd_st_26 := gopurs_runtime.AsEffectRef(comparatorRef_17_24)
			refRd_st_26.Mu.Lock()
			refRd_val_26 := refRd_st_26.Val
			refRd_st_26.Mu.Unlock()
			comparator_18_25 := refRd_val_26
			_dollar___unused_19_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_18_25, x_8_3, y_9_5).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_19_27
			partialRef_20_28 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_18_25, x_8_3))
			refRd_st_30 := gopurs_runtime.AsEffectRef(partialRef_20_28)
			refRd_st_30.Mu.Lock()
			refRd_val_30 := refRd_st_30.Val
			refRd_st_30.Mu.Unlock()
			partial_21_29 := refRd_val_30
			_ = partial_21_29
			_dollar___unused_22_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_21_29, y_9_5).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_22_31
			_dollar___unused_23_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_21_29, x_8_3).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
			_ = _dollar___unused_23_32
			_dollar___unused_24_33 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_21_29, y_9_5).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_24_33
			lessThanRef_25_34 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_25 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t_tag_35 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, a2_25)
				_ = __t_tag_35
				return gopurs_runtime.Bool((uint32(__t_tag_35.IntVal) == 1527465420))
			}))
			refRd_st_37 := gopurs_runtime.AsEffectRef(lessThanRef_25_34)
			refRd_st_37.Mu.Lock()
			refRd_val_37 := refRd_st_37.Val
			refRd_st_37.Mu.Unlock()
			lessThan_26_36 := refRd_val_37
			_ = lessThan_26_36
			var __t_tag_39 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_39
			_dollar___unused_27_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_26_36, y_9_5).IntVal) != (0), (uint32(__t_tag_39) == 1527465420)}), gopurs_runtime.Value{})
			_ = _dollar___unused_27_38
			_dollar___unused_28_40 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_26_36, x_8_3).IntVal) != (0), false}), gopurs_runtime.Value{})
			_ = _dollar___unused_28_40
			var __t_tag_41 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_41
			return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_26_36, y_9_5).IntVal) != (0), (uint32(__t_tag_41) == 1527465420)}), gopurs_runtime.Value{})
		})
	})
}

func Exec_Main_checkOrdering__156833608(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(380165415)}), gopurs_runtime.Value{})
	_ = _dollar___unused_8_6
	_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_9_8
	_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_10_9
	_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_11_10
	_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_12_11
	_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_13_12
	_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_14_13
	comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
	refRd_st_16.Mu.Lock()
	refRd_val_16 := refRd_st_16.Val
	refRd_st_16.Mu.Unlock()
	comparator_16_15 := refRd_val_16
	_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
	_ = _dollar___unused_17_17
	partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
	refRd_st_20.Mu.Lock()
	refRd_val_20 := refRd_st_20.Val
	refRd_st_20.Mu.Unlock()
	partial_19_19 := refRd_val_20
	_ = partial_19_19
	_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
	_ = _dollar___unused_20_21
	_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_21_22
	_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
	_ = _dollar___unused_22_23
	lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
	}))
	refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
	refRd_st_26.Mu.Lock()
	refRd_val_26 := refRd_st_26.Val
	refRd_st_26.Mu.Unlock()
	lessThan_24_25 := refRd_val_26
	_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_25_27
	_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_26_28
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
}

//go:noinline
func Call_Main_checkOrdering__156833608(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		x_6_2 := refRd_val_3
		refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		y_7_4 := refRd_val_5
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_8
		_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_9
		_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_10
		_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_11
		_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_12
		_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_13
		comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		comparator_16_15 := refRd_val_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		partial_19_19 := refRd_val_20
		_ = partial_19_19
		_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_21
		_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_22
		_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_23
		lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
		}))
		refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		lessThan_24_25 := refRd_val_26
		_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_26_28
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
	})
}

func Exec_Main_checkOrdering__337716003(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_8_6
	_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_9_8
	_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_10_9
	_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_11_10
	_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_12_11
	_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_13_12
	_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_14_13
	comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
	refRd_st_16.Mu.Lock()
	refRd_val_16 := refRd_st_16.Val
	refRd_st_16.Mu.Unlock()
	comparator_16_15 := refRd_val_16
	_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_17_17
	partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
	refRd_st_20.Mu.Lock()
	refRd_val_20 := refRd_st_20.Val
	refRd_st_20.Mu.Unlock()
	partial_19_19 := refRd_val_20
	_ = partial_19_19
	_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_20_21
	_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_21_22
	_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_22_23
	lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
	}))
	refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
	refRd_st_26.Mu.Lock()
	refRd_val_26 := refRd_st_26.Val
	refRd_st_26.Mu.Unlock()
	lessThan_24_25 := refRd_val_26
	_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_25_27
	_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_26_28
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), true}), gopurs_runtime.Value{})
}

//go:noinline
func Call_Main_checkOrdering__337716003(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		x_6_2 := refRd_val_3
		refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		y_7_4 := refRd_val_5
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_8
		_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_9
		_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_10
		_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_11
		_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_12
		_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_13
		comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		comparator_16_15 := refRd_val_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		partial_19_19 := refRd_val_20
		_ = partial_19_19
		_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_21
		_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_22
		_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_23
		lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
		}))
		refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		lessThan_24_25 := refRd_val_26
		_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_26_28
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), true}), gopurs_runtime.Value{})
	})
}

func Exec_Main_checkOrdering__390735183(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_8_6
	_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_9_8
	_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_10_9
	_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_11_10
	_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_12_11
	_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_13_12
	_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_14_13
	comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
	refRd_st_16.Mu.Lock()
	refRd_val_16 := refRd_st_16.Val
	refRd_st_16.Mu.Unlock()
	comparator_16_15 := refRd_val_16
	_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_17_17
	partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
	refRd_st_20.Mu.Lock()
	refRd_val_20 := refRd_st_20.Val
	refRd_st_20.Mu.Unlock()
	partial_19_19 := refRd_val_20
	_ = partial_19_19
	_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_20_21
	_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_21_22
	_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_22_23
	lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
	}))
	refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
	refRd_st_26.Mu.Lock()
	refRd_val_26 := refRd_st_26.Val
	refRd_st_26.Mu.Unlock()
	lessThan_24_25 := refRd_val_26
	_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_25_27
	_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_26_28
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
}

//go:noinline
func Call_Main_checkOrdering__390735183(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		x_6_2 := refRd_val_3
		refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		y_7_4 := refRd_val_5
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_8
		_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_9
		_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_10
		_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_11
		_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_12
		_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_13
		comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordStringImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		comparator_16_15 := refRd_val_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		partial_19_19 := refRd_val_20
		_ = partial_19_19
		_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_21
		_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_22
		_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_23
		lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
		}))
		refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		lessThan_24_25 := refRd_val_26
		_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_26_28
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
	})
}

func Exec_Main_checkOrdering__311727631(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_8_6
	_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_9_8
	_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_10_9
	_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_11_10
	_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_12_11
	_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_13_12
	_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_14_13
	comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
	refRd_st_16.Mu.Lock()
	refRd_val_16 := refRd_st_16.Val
	refRd_st_16.Mu.Unlock()
	comparator_16_15 := refRd_val_16
	_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_17_17
	partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
	refRd_st_20.Mu.Lock()
	refRd_val_20 := refRd_st_20.Val
	refRd_st_20.Mu.Unlock()
	partial_19_19 := refRd_val_20
	_ = partial_19_19
	_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_20_21
	_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_21_22
	_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_22_23
	lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
	}))
	refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
	refRd_st_26.Mu.Lock()
	refRd_val_26 := refRd_st_26.Val
	refRd_st_26.Mu.Unlock()
	lessThan_24_25 := refRd_val_26
	_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_25_27
	_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_26_28
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
}

//go:noinline
func Call_Main_checkOrdering__311727631(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		x_6_2 := refRd_val_3
		refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		y_7_4 := refRd_val_5
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_8
		_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_9
		_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_10
		_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_11
		_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_12
		_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_13
		comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		comparator_16_15 := refRd_val_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		partial_19_19 := refRd_val_20
		_ = partial_19_19
		_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_21
		_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_22
		_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_23
		lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
		}))
		refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		lessThan_24_25 := refRd_val_26
		_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_26_28
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
	})
}

func Exec_Main_checkOrdering__1380916360(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(380165415)}), gopurs_runtime.Value{})
	_ = _dollar___unused_8_6
	_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_9_8
	_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_10_9
	_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_11_10
	_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_12_11
	_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_13_12
	_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_14_13
	comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
	refRd_st_16.Mu.Lock()
	refRd_val_16 := refRd_st_16.Val
	refRd_st_16.Mu.Unlock()
	comparator_16_15 := refRd_val_16
	_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
	_ = _dollar___unused_17_17
	partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
	refRd_st_20.Mu.Lock()
	refRd_val_20 := refRd_st_20.Val
	refRd_st_20.Mu.Unlock()
	partial_19_19 := refRd_val_20
	_ = partial_19_19
	_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
	_ = _dollar___unused_20_21
	_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_21_22
	_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
	_ = _dollar___unused_22_23
	lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
	}))
	refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
	refRd_st_26.Mu.Lock()
	refRd_val_26 := refRd_st_26.Val
	refRd_st_26.Mu.Unlock()
	lessThan_24_25 := refRd_val_26
	_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_25_27
	_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_26_28
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
}

//go:noinline
func Call_Main_checkOrdering__1380916360(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		x_6_2 := refRd_val_3
		refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		y_7_4 := refRd_val_5
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_8
		_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_9
		_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_10
		_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_11
		_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_12
		_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_13
		comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		comparator_16_15 := refRd_val_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		partial_19_19 := refRd_val_20
		_ = partial_19_19
		_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_21
		_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_22
		_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_23
		lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
		}))
		refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		lessThan_24_25 := refRd_val_26
		_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_26_28
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), false}), gopurs_runtime.Value{})
	})
}

func Exec_Main_checkOrdering__4136366307(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
	rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	x_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	y_7_4 := refRd_val_5
	_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_8_6
	_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_9_8
	_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_10_9
	_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_11_10
	_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_12_11
	_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_13_12
	_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_14_13
	comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
	refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
	refRd_st_16.Mu.Lock()
	refRd_val_16 := refRd_st_16.Val
	refRd_st_16.Mu.Unlock()
	comparator_16_15 := refRd_val_16
	_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_17_17
	partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
	refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
	refRd_st_20.Mu.Lock()
	refRd_val_20 := refRd_st_20.Val
	refRd_st_20.Mu.Unlock()
	partial_19_19 := refRd_val_20
	_ = partial_19_19
	_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_20_21
	_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_21_22
	_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_22_23
	lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
	}))
	refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
	refRd_st_26.Mu.Lock()
	refRd_val_26 := refRd_st_26.Val
	refRd_st_26.Mu.Unlock()
	lessThan_24_25 := refRd_val_26
	_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), true}), gopurs_runtime.Value{})
	_ = _dollar___unused_25_27
	_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_26_28
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), true}), gopurs_runtime.Value{})
}

//go:noinline
func Call_Main_checkOrdering__4136366307(__eta_norm_2_0 string, __eta_norm_1_1 string, __eta_norm_0_unused_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		leftRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_2_0))
		rightRef_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta_norm_1_1))
		refRd_st_3 := gopurs_runtime.AsEffectRef(leftRef_4_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		x_6_2 := refRd_val_3
		refRd_st_5 := gopurs_runtime.AsEffectRef(rightRef_5_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		y_7_4 := refRd_val_5
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(x_6_2.StrVal(), y_7_4.StrVal()), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) < (y_7_4.StrVal()), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_8
		_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) > (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_9
		_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) == (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_10
		_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) == (y_7_4.StrVal())) != (true), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_11
		_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{((x_6_2.StrVal()) < (y_7_4.StrVal())) != (true), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_12
		_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(x_6_2.StrVal()) > (y_7_4.StrVal()), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_13
		comparatorRef_15_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply3(Get_Data_Ord_ordCharImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}))
		refRd_st_16 := gopurs_runtime.AsEffectRef(comparatorRef_15_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		comparator_16_15 := refRd_val_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2), gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		partialRef_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_16_15, gopurs_runtime.NormalizeStringValue(x_6_2)))
		refRd_st_20 := gopurs_runtime.AsEffectRef(partialRef_18_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		partial_19_19 := refRd_val_20
		_ = partial_19_19
		_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_21
		_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_22
		_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3301479078("", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_19_19, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal), uint32(1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_23
		lessThanRef_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_6_2.StrVal()) < (a2_23.StrVal()))
		}))
		refRd_st_26 := gopurs_runtime.AsEffectRef(lessThanRef_23_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		lessThan_24_25 := refRd_val_26
		_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(x_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_26_28
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_24_25, gopurs_runtime.NormalizeStringValue(y_7_4)).IntVal) != (0), true}), gopurs_runtime.Value{})
	})
}
