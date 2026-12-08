package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_checkOrdering() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.StrWithCodeUnits("b", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("Ā", 1), gopurs_runtime.StrWithCodeUnits("ÿ", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("ÿ", 1), gopurs_runtime.StrWithCodeUnits("Ā", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.StrWithCodeUnits("b", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("éa", 2), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		_dollar___unused_14_14 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.StrWithCodeUnits("éa", 2), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_14
		_dollar___unused_15_15 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("😀", 2), gopurs_runtime.StrWithCodeUnits("😁", 2), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_15
		_dollar___unused_16_16 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("😁", 2), gopurs_runtime.StrWithCodeUnits("😀", 2), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_16
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_checkOrdering(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
	compare_1_0 := dictOrd_0.V1
	_ = compare_1_0
	var Eq0_2_1 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](gopurs_runtime.Apply(dictOrd_0.V0, gopurs_runtime.Value{}))
	_ = Eq0_2_1
	return gopurs_runtime.Func3(func(left_3 gopurs_runtime.Value, right_4 gopurs_runtime.Value, expected_5 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			leftRef_7_2 := gopurs_runtime.NewEffectRef(left_3)
			rightRef_8_3 := gopurs_runtime.NewEffectRef(right_4)
			refRd_st_5 := gopurs_runtime.AsEffectRef(leftRef_7_2)
			refRd_st_5.Mu.Lock()
			refRd_val_5 := refRd_st_5.Val
			refRd_st_5.Mu.Unlock()
			x_9_4 := refRd_val_5
			refRd_st_7 := gopurs_runtime.AsEffectRef(rightRef_8_3)
			refRd_st_7.Mu.Lock()
			refRd_val_7 := refRd_st_7.Val
			refRd_st_7.Mu.Unlock()
			y_10_6 := refRd_val_7
			_dollar___unused_11_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(compare_1_0, x_9_4, y_10_6), expected_5), gopurs_runtime.Value{})
			_ = _dollar___unused_11_8
			var __t_tag_10 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_9_4, y_10_6)
			_ = __t_tag_10
			var __t_tag_11 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_11
			_dollar___unused_12_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_10.IntVal) == 1527465420)), gopurs_runtime.Bool((uint32(__t_tag_11) == 1527465420))), gopurs_runtime.Value{})
			_ = _dollar___unused_12_9
			var __t_tag_13 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_9_4, y_10_6)
			_ = __t_tag_13
			var __t_tag_14 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_14
			var __t_or_16 bool = true
			if !(uint32(__t_tag_14) == 1527465420) {
				var __t_tag_15 uint32 = uint32(expected_5.IntVal)
				_ = __t_tag_15
				__t_or_16 = (uint32(__t_tag_15) == 380165415) != (true)
			}
			_dollar___unused_13_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_13.IntVal) == 380165415) != (true)), gopurs_runtime.Bool(__t_or_16)), gopurs_runtime.Value{})
			_ = _dollar___unused_13_12
			var __t_tag_18 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_18
			_dollar___unused_14_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(Eq0_2_1.V0, x_9_4, y_10_6), gopurs_runtime.Bool((uint32(__t_tag_18) == 902936544))), gopurs_runtime.Value{})
			_ = _dollar___unused_14_17
			var __t_tag_20 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_20
			var __t_or_24 bool = true
			if !(uint32(__t_tag_20) == 1527465420) {
				var __t_tag_21 uint32 = uint32(expected_5.IntVal)
				_ = __t_tag_21
				var __t_or_23 bool = true
				if !(uint32(__t_tag_21) == 380165415) {
					var __t_tag_22 uint32 = uint32(expected_5.IntVal)
					_ = __t_tag_22
					__t_or_23 = (uint32(__t_tag_22) == 902936544) != (true)
				}
				__t_or_24 = __t_or_23
			}
			_dollar___unused_15_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(((gopurs_runtime.Apply2(Eq0_2_1.V0, x_9_4, y_10_6).IntVal) != (0)) != (true)), gopurs_runtime.Bool(__t_or_24)), gopurs_runtime.Value{})
			_ = _dollar___unused_15_19
			var __t_tag_26 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_9_4, y_10_6)
			_ = __t_tag_26
			var __t_tag_27 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_27
			_dollar___unused_16_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_26.IntVal) == 1527465420) != (true)), gopurs_runtime.Bool((uint32(__t_tag_27) == 1527465420) != (true))), gopurs_runtime.Value{})
			_ = _dollar___unused_16_25
			var __t_tag_29 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_9_4, y_10_6)
			_ = __t_tag_29
			var __t_tag_30 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_30
			_dollar___unused_17_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_29.IntVal) == 380165415)), gopurs_runtime.Bool((uint32(__t_tag_30) == 380165415))), gopurs_runtime.Value{})
			_ = _dollar___unused_17_28
			comparatorRef_18_31 := gopurs_runtime.NewEffectRef(compare_1_0)
			refRd_st_33 := gopurs_runtime.AsEffectRef(comparatorRef_18_31)
			refRd_st_33.Mu.Lock()
			refRd_val_33 := refRd_st_33.Val
			refRd_st_33.Mu.Unlock()
			comparator_19_32 := refRd_val_33
			_dollar___unused_20_34 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(comparator_19_32, x_9_4, y_10_6), expected_5), gopurs_runtime.Value{})
			_ = _dollar___unused_20_34
			partialRef_21_35 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_19_32, x_9_4))
			refRd_st_37 := gopurs_runtime.AsEffectRef(partialRef_21_35)
			refRd_st_37.Mu.Lock()
			refRd_val_37 := refRd_st_37.Val
			refRd_st_37.Mu.Unlock()
			partial_22_36 := refRd_val_37
			_dollar___unused_23_38 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_22_36, y_10_6), expected_5), gopurs_runtime.Value{})
			_ = _dollar___unused_23_38
			_dollar___unused_24_39 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_22_36, x_9_4), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}), gopurs_runtime.Value{})
			_ = _dollar___unused_24_39
			_dollar___unused_25_40 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_22_36, y_10_6), expected_5), gopurs_runtime.Value{})
			_ = _dollar___unused_25_40
			lessThanRef_26_41 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_26 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t_tag_42 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_9_4, a2_26)
				_ = __t_tag_42
				return gopurs_runtime.Bool((uint32(__t_tag_42.IntVal) == 1527465420))
			}))
			refRd_st_44 := gopurs_runtime.AsEffectRef(lessThanRef_26_41)
			refRd_st_44.Mu.Lock()
			refRd_val_44 := refRd_st_44.Val
			refRd_st_44.Mu.Unlock()
			lessThan2_27_43 := refRd_val_44
			_ = lessThan2_27_43
			var __t_tag_46 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_46
			_dollar___unused_28_45 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(lessThan2_27_43, y_10_6), gopurs_runtime.Bool((uint32(__t_tag_46) == 1527465420))), gopurs_runtime.Value{})
			_ = _dollar___unused_28_45
			_dollar___unused_29_47 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(lessThan2_27_43, x_9_4), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
			_ = _dollar___unused_29_47
			var __t_tag_48 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_48
			return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(lessThan2_27_43, y_10_6), gopurs_runtime.Bool((uint32(__t_tag_48) == 1527465420))), gopurs_runtime.Value{})
		})
	})
}
