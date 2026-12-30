package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_checkOrdering() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dict_0_0_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_unused4_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused4_1_1
		_unused9_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused9_2_2
		_unused14_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused14_3_3
		_unused19_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused19_4_4
		_unused24_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused24_5_5
		_unused29_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused29_6_6
		_unused34_7_7 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.StrWithCodeUnits("b", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _unused34_7_7
		_unused39_8_8 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _unused39_8_8
		_unused44_9_9 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("Ā", 1), gopurs_runtime.StrWithCodeUnits("ÿ", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _unused44_9_9
		_unused49_10_10 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("ÿ", 1), gopurs_runtime.StrWithCodeUnits("Ā", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _unused49_10_10
		_unused54_11_11 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.StrWithCodeUnits("b", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _unused54_11_11
		_unused59_12_12 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _unused59_12_12
		_unused64_13_13 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("éa", 2), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _unused64_13_13
		_unused69_14_14 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.StrWithCodeUnits("éa", 2), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _unused69_14_14
		_unused74_15_15 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("😀", 2), gopurs_runtime.StrWithCodeUnits("😁", 2), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _unused74_15_15
		_unused79_16_16 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("😁", 2), gopurs_runtime.StrWithCodeUnits("😀", 2), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _unused79_16_16
		__ffi_effect_arg_18 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
	})
}

func Call_Main_checkOrdering(dict_0_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
	var _dollar_cse_0_1_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](gopurs_runtime.Apply(dict_0_0.V0, gopurs_runtime.Value{}))
	_ = _dollar_cse_0_1_0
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
			_unused21_10_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(dict_0_0.V1, x_8_3, y_9_5), expected_4), gopurs_runtime.Value{})
			_ = _unused21_10_7
			var __t_tag_9 uint32 = uint32(gopurs_runtime.Apply2(dict_0_0.V1, x_8_3, y_9_5).IntVal)
			_ = __t_tag_9
			var __t_tag_10 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_10
			_unused28_11_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_9) == 1527465420)), gopurs_runtime.Bool((uint32(__t_tag_10) == 1527465420))), gopurs_runtime.Value{})
			_ = _unused28_11_8
			var __t_tag_12 uint32 = uint32(gopurs_runtime.Apply2(dict_0_0.V1, x_8_3, y_9_5).IntVal)
			_ = __t_tag_12
			var __t_tag_13 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_13
			_unused35_12_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_12) == 380165415) != (true)), gopurs_runtime.Bool((uint32(__t_tag_13) == 380165415) != (true))), gopurs_runtime.Value{})
			_ = _unused35_12_11
			var __t_tag_15 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_15
			_unused42_13_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(_dollar_cse_0_1_0.V0, x_8_3, y_9_5), gopurs_runtime.Bool((uint32(__t_tag_15) == 902936544))), gopurs_runtime.Value{})
			_ = _unused42_13_14
			var __t_tag_17 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_17
			_unused49_14_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(((gopurs_runtime.Apply2(_dollar_cse_0_1_0.V0, x_8_3, y_9_5).IntVal) != (0)) != (true)), gopurs_runtime.Bool((uint32(__t_tag_17) == 902936544) != (true))), gopurs_runtime.Value{})
			_ = _unused49_14_16
			var __t_tag_19 uint32 = uint32(gopurs_runtime.Apply2(dict_0_0.V1, x_8_3, y_9_5).IntVal)
			_ = __t_tag_19
			var __t_tag_20 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_20
			_unused56_15_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_19) == 1527465420) != (true)), gopurs_runtime.Bool((uint32(__t_tag_20) == 1527465420) != (true))), gopurs_runtime.Value{})
			_ = _unused56_15_18
			var __t_tag_22 uint32 = uint32(gopurs_runtime.Apply2(dict_0_0.V1, x_8_3, y_9_5).IntVal)
			_ = __t_tag_22
			var __t_tag_23 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_23
			_unused63_16_21 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool((uint32(__t_tag_22) == 380165415)), gopurs_runtime.Bool((uint32(__t_tag_23) == 380165415))), gopurs_runtime.Value{})
			_ = _unused63_16_21
			comparatorRef_17_24 := gopurs_runtime.NewEffectRef(dict_0_0.V1)
			refRd_st_26 := gopurs_runtime.AsEffectRef(comparatorRef_17_24)
			refRd_st_26.Mu.Lock()
			refRd_val_26 := refRd_st_26.Val
			refRd_st_26.Mu.Unlock()
			comparator_18_25 := refRd_val_26
			_unused77_19_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(comparator_18_25, x_8_3, y_9_5), expected_4), gopurs_runtime.Value{})
			_ = _unused77_19_27
			partialRef_20_28 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_18_25, x_8_3))
			refRd_st_30 := gopurs_runtime.AsEffectRef(partialRef_20_28)
			refRd_st_30.Mu.Lock()
			refRd_val_30 := refRd_st_30.Val
			refRd_st_30.Mu.Unlock()
			partial_21_29 := refRd_val_30
			_unused90_22_31 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_21_29, y_9_5), expected_4), gopurs_runtime.Value{})
			_ = _unused90_22_31
			_unused95_23_32 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_21_29, x_8_3), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}), gopurs_runtime.Value{})
			_ = _unused95_23_32
			_unused100_24_33 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_21_29, y_9_5), expected_4), gopurs_runtime.Value{})
			_ = _unused100_24_33
			lessThanRef_25_34 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_25 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t_tag_35 uint32 = uint32(gopurs_runtime.Apply2(dict_0_0.V1, x_8_3, a2_25).IntVal)
				_ = __t_tag_35
				return gopurs_runtime.Bool((uint32(__t_tag_35) == 1527465420))
			}))
			refRd_st_37 := gopurs_runtime.AsEffectRef(lessThanRef_25_34)
			refRd_st_37.Mu.Lock()
			refRd_val_37 := refRd_st_37.Val
			refRd_st_37.Mu.Unlock()
			lessThan_26_36 := refRd_val_37
			_ = lessThan_26_36
			var __t_tag_39 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_39
			_unused115_27_38 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(lessThan_26_36, y_9_5), gopurs_runtime.Bool((uint32(__t_tag_39) == 1527465420))), gopurs_runtime.Value{})
			_ = _unused115_27_38
			_unused120_28_40 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(lessThan_26_36, x_8_3), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
			_ = _unused120_28_40
			var __t_tag_41 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_41
			return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(lessThan_26_36, y_9_5), gopurs_runtime.Bool((uint32(__t_tag_41) == 1527465420))), gopurs_runtime.Value{})
		})
	})
}
