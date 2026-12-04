package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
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
		_dollar___unused_1_3 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_3
		_dollar___unused_2_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_2_4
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
		_dollar___unused_3_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((uint32(__t_tag_7) == 380165415)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_5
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
		_dollar___unused_4_8 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((uint32(__t_tag_10) == 1527465420)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_8
		_dollar___unused_5_11 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_5_11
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
		_dollar___unused_6_12 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((uint32(__t_tag_14) == 380165415)), gopurs_runtime.Value{})
		_ = _dollar___unused_6_12
		_dollar___unused_7_15 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.StrWithCodeUnits("b", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_15
		_dollar___unused_8_16 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_16
		_dollar___unused_9_17 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("Ā", 1), gopurs_runtime.StrWithCodeUnits("ÿ", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_17
		_dollar___unused_10_18 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())), gopurs_runtime.StrWithCodeUnits("ÿ", 1), gopurs_runtime.StrWithCodeUnits("Ā", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_18
		_dollar___unused_11_19 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.StrWithCodeUnits("b", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_19
		_dollar___unused_12_20 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_20
		_dollar___unused_13_21 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("éa", 2), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_21
		_dollar___unused_14_22 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("é", 1), gopurs_runtime.StrWithCodeUnits("éa", 2), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_22
		_dollar___unused_15_23 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("😀", 2), gopurs_runtime.StrWithCodeUnits("😁", 2), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_23
		_dollar___unused_16_24 := gopurs_runtime.Apply(gopurs_runtime.Apply3(Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())), gopurs_runtime.StrWithCodeUnits("😁", 2), gopurs_runtime.StrWithCodeUnits("😀", 2), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_24
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_checkOrdering(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Eq0_1_0 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](gopurs_runtime.Apply(dictOrd_0.V0, gopurs_runtime.Value{}))
	_ = Eq0_1_0
	return gopurs_runtime.Func3(func(left_2 gopurs_runtime.Value, right_3 gopurs_runtime.Value, expected_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_5_1 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), left_2)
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
			_dollar___unused_10_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), BoxRec_Main_268117838(GRec_Main_268117838{uint32(gopurs_runtime.Apply2(dictOrd_0.V1, x_8_4, y_9_6).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_10_8
			var __t_tag_10 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_4, y_9_6)
			_ = __t_tag_10
			var __t_tag_11 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_11
			_dollar___unused_11_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{(uint32(__t_tag_10.IntVal) == 1527465420), (uint32(__t_tag_11) == 1527465420)}), gopurs_runtime.Value{})
			_ = _dollar___unused_11_9
			var __t_tag_13 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_4, y_9_6)
			_ = __t_tag_13
			var __t_tag_14 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_14
			_dollar___unused_12_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{(uint32(__t_tag_13.IntVal) == 380165415) != (true), (uint32(__t_tag_14) == 380165415) != (true)}), gopurs_runtime.Value{})
			_ = _dollar___unused_12_12
			var __t_tag_16 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_16
			_dollar___unused_13_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{(gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_4, y_9_6).IntVal) != (0), (uint32(__t_tag_16) == 902936544)}), gopurs_runtime.Value{})
			_ = _dollar___unused_13_15
			var __t_tag_18 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_18
			_dollar___unused_14_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{((gopurs_runtime.Apply2(Eq0_1_0.V0, x_8_4, y_9_6).IntVal) != (0)) != (true), (uint32(__t_tag_18) == 902936544) != (true)}), gopurs_runtime.Value{})
			_ = _dollar___unused_14_17
			var __t_tag_20 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_4, y_9_6)
			_ = __t_tag_20
			var __t_tag_21 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_21
			_dollar___unused_15_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{(uint32(__t_tag_20.IntVal) == 1527465420) != (true), (uint32(__t_tag_21) == 1527465420) != (true)}), gopurs_runtime.Value{})
			_ = _dollar___unused_15_19
			var __t_tag_23 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_8_4, y_9_6)
			_ = __t_tag_23
			var __t_tag_24 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_24
			_dollar___unused_16_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{(uint32(__t_tag_23.IntVal) == 380165415), (uint32(__t_tag_24) == 380165415)}), gopurs_runtime.Value{})
			_ = _dollar___unused_16_22
			comparatorRef_17_25 := gopurs_runtime.NewEffectRef(dictOrd_0.V1)
			refRd_st_27 := gopurs_runtime.AsEffectRef(comparatorRef_17_25)
			refRd_st_27.Mu.Lock()
			refRd_val_27 := refRd_st_27.Val
			refRd_st_27.Mu.Unlock()
			comparator_18_26 := refRd_val_27
			_dollar___unused_19_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), BoxRec_Main_268117838(GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_18_26, x_8_4, y_9_6).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_19_28
			partialRef_20_29 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_18_26, x_8_4))
			refRd_st_31 := gopurs_runtime.AsEffectRef(partialRef_20_29)
			refRd_st_31.Mu.Lock()
			refRd_val_31 := refRd_st_31.Val
			refRd_st_31.Mu.Unlock()
			partial_21_30 := refRd_val_31
			_ = partial_21_30
			_dollar___unused_22_32 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), BoxRec_Main_268117838(GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_21_30, y_9_6).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_22_32
			_dollar___unused_23_33 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), BoxRec_Main_268117838(GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_21_30, x_8_4).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
			_ = _dollar___unused_23_33
			_dollar___unused_24_34 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Ordering_eqOrdering()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), BoxRec_Main_268117838(GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_21_30, y_9_6).IntVal), uint32(expected_4.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_24_34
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
			_dollar___unused_27_39 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_26_37, y_9_6).IntVal) != (0), (uint32(__t_tag_40) == 1527465420)}), gopurs_runtime.Value{})
			_ = _dollar___unused_27_39
			_dollar___unused_28_41 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_26_37, x_8_4).IntVal) != (0), false}), gopurs_runtime.Value{})
			_ = _dollar___unused_28_41
			var __t_tag_42 uint32 = uint32(expected_4.IntVal)
			_ = __t_tag_42
			return gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan_26_37, y_9_6).IntVal) != (0), (uint32(__t_tag_42) == 1527465420)}), gopurs_runtime.Value{})
		})
	})
}

func Rebox_Main_1386611502_1209612131(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[uint32] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[uint32])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2737952170(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[bool])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_3768443459(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[uint32] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[uint32])(unsafe.Pointer(in))
}

func Rebox_Main_4177771502_2406510097(in *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) *Constructor_Data_Ord_Ord[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Ord_Ord[string])(unsafe.Pointer(in))
}

func BoxRec_Main_268117838(orig GRec_Main_268117838) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Value{Type: 9, IntVal: int64(orig.P_actual), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(orig.P_expected), UnsafePtr: nil})
}

func BoxRec_Main_4106090606(orig GRec_Main_4106090606) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(orig.P_actual), gopurs_runtime.Bool(orig.P_expected))
}
