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
			refRd_st_6 := gopurs_runtime.AsEffectRef(rightRef_7_2)
			refRd_st_6.Mu.Lock()
			refRd_val_6 := refRd_st_6.Val
			refRd_st_6.Mu.Unlock()
			y_9_5 := refRd_val_6
			_dollar___unused_10_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5), expected_4), gopurs_runtime.Value{})
			_ = _dollar___unused_10_7
			var __t_tag_9 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_9
			var __t_tag_10 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_10
			_dollar___unused_11_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_9.IntVal) == 1527465420)), gopurs_runtime.Bool((uint32(__t_tag_10) == 1527465420))), gopurs_runtime.Value{})
			_ = _dollar___unused_11_8
			var __t_tag_12 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_12
			var __t_tag_13 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_13
			var __t_or_15 bool = true
			if !(uint32(__t_tag_13) == 1527465420) {
				var __t_tag_14 uint32 = uint32(expected_4.IntVal)
				_ = __t_tag_14
				__t_or_15 = (uint32(__t_tag_14) == 380165415) != (true)
			}
			_dollar___unused_12_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_12.IntVal) == 380165415) != (true)), gopurs_runtime.Bool(__t_or_15)), gopurs_runtime.Value{})
			_ = _dollar___unused_12_11
			var __t_tag_17 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_17
			_dollar___unused_13_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_3, y_9_5), gopurs_runtime.Bool((uint32(__t_tag_17) == 902936544))), gopurs_runtime.Value{})
			_ = _dollar___unused_13_16
			var __t_tag_19 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_19
			var __t_or_23 bool = true
			if !(uint32(__t_tag_19) == 1527465420) {
				var __t_tag_20 uint32 = uint32(expected_4.IntVal)
				_ = __t_tag_20
				var __t_or_22 bool = true
				if !(uint32(__t_tag_20) == 380165415) {
					var __t_tag_21 uint32 = uint32(expected_4.IntVal)
					_ = __t_tag_21
					__t_or_22 = (uint32(__t_tag_21) == 902936544) != (true)
				}
				__t_or_23 = __t_or_22
			}
			_dollar___unused_14_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(((gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_3, y_9_5).IntVal) != (0)) != (true)), gopurs_runtime.Bool(__t_or_23)), gopurs_runtime.Value{})
			_ = _dollar___unused_14_18
			var __t_tag_25 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_25
			var __t_tag_26 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_26
			_dollar___unused_15_24 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_25.IntVal) == 1527465420) != (true)), gopurs_runtime.Bool((uint32(__t_tag_26) == 1527465420) != (true))), gopurs_runtime.Value{})
			_ = _dollar___unused_15_24
			var __t_tag_28 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, y_9_5)
			_ = __t_tag_28
			var __t_tag_29 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_29
			_dollar___unused_16_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_28.IntVal) == 380165415)), gopurs_runtime.Bool((uint32(__t_tag_29) == 380165415))), gopurs_runtime.Value{})
			_ = _dollar___unused_16_27
			comparatorRef_17_30 := gopurs_runtime.NewEffectRef(dictOrd_0.V1)
			refRd_st_32 := gopurs_runtime.AsEffectRef(comparatorRef_17_30)
			refRd_st_32.Mu.Lock()
			refRd_val_32 := refRd_st_32.Val
			refRd_st_32.Mu.Unlock()
			comparator_18_31 := refRd_val_32
			_dollar___unused_19_33 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(comparator_18_31, x_8_3, y_9_5), expected_4), gopurs_runtime.Value{})
			_ = _dollar___unused_19_33
			partialRef_20_34 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_18_31, x_8_3))
			refRd_st_36 := gopurs_runtime.AsEffectRef(partialRef_20_34)
			refRd_st_36.Mu.Lock()
			refRd_val_36 := refRd_st_36.Val
			refRd_st_36.Mu.Unlock()
			partial_21_35 := refRd_val_36
			_dollar___unused_22_37 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_21_35, y_9_5), expected_4), gopurs_runtime.Value{})
			_ = _dollar___unused_22_37
			_dollar___unused_23_38 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_21_35, x_8_3), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}), gopurs_runtime.Value{})
			_ = _dollar___unused_23_38
			_dollar___unused_24_39 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_21_35, y_9_5), expected_4), gopurs_runtime.Value{})
			_ = _dollar___unused_24_39
			lessThanRef_25_40 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_25 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t_tag_41 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_3, a2_25)
				_ = __t_tag_41
				return gopurs_runtime.Bool((uint32(__t_tag_41.IntVal) == 1527465420))
			}))
			refRd_st_43 := gopurs_runtime.AsEffectRef(lessThanRef_25_40)
			refRd_st_43.Mu.Lock()
			refRd_val_43 := refRd_st_43.Val
			refRd_st_43.Mu.Unlock()
			lessThan_26_42 := refRd_val_43
			_ = lessThan_26_42
			var __t_tag_45 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_45
			_dollar___unused_27_44 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(lessThan_26_42, y_9_5), gopurs_runtime.Bool((uint32(__t_tag_45) == 1527465420))), gopurs_runtime.Value{})
			_ = _dollar___unused_27_44
			_dollar___unused_28_46 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(lessThan_26_42, x_8_3), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
			_ = _dollar___unused_28_46
			var __t_tag_47 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_47
			return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(lessThan_26_42, y_9_5), gopurs_runtime.Bool((uint32(__t_tag_47) == 1527465420))), gopurs_runtime.Value{})
		})
	})
}
