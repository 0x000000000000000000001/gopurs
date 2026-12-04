package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
}

type GRec_Main_3554445535 = struct {
	P_count int64
	P_label string
}

func Get_Main_makeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, label_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_3554445535(Call_Main_makeEntry(count_0_box.IntVal, label_1_box.StrVal()))
	})
}

func Get_Main_describeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(entry_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_describeEntry(UnboxRec_Main_3554445535(entry_0_box)))
	})
}

func Get_Main_consumeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(consume_0_box gopurs_runtime.Value, entry_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_consumeEntry(consume_0_box, UnboxRec_Main_3554445535(entry_1_box)))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.StrVal(), actual_2_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), Get_Main_describeEntry())
		consumerRef_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(consumerRef_1_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		consume_2_2 := refRd_val_3
		originalRef_3_4 := gopurs_runtime.NewEffectRef(BoxRec_Main_3554445535(Call_Main_makeEntry(int64(5), "alpha")))
		refRd_st_6 := gopurs_runtime.AsEffectRef(originalRef_3_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		original_4_5 := refRd_val_6
		_dollar___unused_5_7 := gopurs_runtime.Apply(Call_Main_check("original", "5:alpha", Call_Main_consumeEntry(consume_2_2, UnboxRec_Main_3554445535(original_4_5))), gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		changedCount_6_8 := gopurs_runtime.RecordUpdate1(original_4_5, "count", gopurs_runtime.Int(int64(-7)))
		countRef_7_9 := gopurs_runtime.NewEffectRef(changedCount_6_8)
		_dollar___unused_8_10 := gopurs_runtime.Apply(Call_Main_check("count updated", "-7:alpha", Call_Main_consumeEntry(consume_2_2, UnboxRec_Main_3554445535(changedCount_6_8))), gopurs_runtime.Value{})
		_ = _dollar___unused_8_10
		_dollar___unused_9_11 := gopurs_runtime.Apply(Call_Main_check("original after count update", "5:alpha", Call_Main_consumeEntry(consume_2_2, UnboxRec_Main_3554445535(original_4_5))), gopurs_runtime.Value{})
		_ = _dollar___unused_9_11
		changedLabel_10_12 := gopurs_runtime.RecordUpdate1(changedCount_6_8, "label", gopurs_runtime.StrWithCodeUnits("beta", 4))
		labelRef_11_13 := gopurs_runtime.NewEffectRef(changedLabel_10_12)
		_dollar___unused_12_14 := gopurs_runtime.Apply(Call_Main_check("label updated", "-7:beta", Call_Main_consumeEntry(consume_2_2, UnboxRec_Main_3554445535(changedLabel_10_12))), gopurs_runtime.Value{})
		_ = _dollar___unused_12_14
		_dollar___unused_13_15 := gopurs_runtime.Apply(Call_Main_check("count version after label update", "-7:alpha", Call_Main_consumeEntry(consume_2_2, UnboxRec_Main_3554445535(changedCount_6_8))), gopurs_runtime.Value{})
		_ = _dollar___unused_13_15
		_dollar___unused_14_16 := gopurs_runtime.Apply(Call_Main_check("both fields updated", "0:", Call_Main_consumeEntry(consume_2_2, UnboxRec_Main_3554445535(gopurs_runtime.RecordUpdate2(changedLabel_10_12, "count", gopurs_runtime.Int(int64(0)), "label", gopurs_runtime.StrWithCodeUnits("", 0))))), gopurs_runtime.Value{})
		_ = _dollar___unused_14_16
		_dollar___unused_15_17 := gopurs_runtime.Apply(Call_Main_check("label version after both updates", "-7:beta", Call_Main_consumeEntry(consume_2_2, UnboxRec_Main_3554445535(changedLabel_10_12))), gopurs_runtime.Value{})
		_ = _dollar___unused_15_17
		refRd_st_19 := gopurs_runtime.AsEffectRef(originalRef_3_4)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		savedOriginal_16_18 := refRd_val_19
		refRd_st_21 := gopurs_runtime.AsEffectRef(countRef_7_9)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		savedCount_17_20 := refRd_val_21
		refRd_st_23 := gopurs_runtime.AsEffectRef(labelRef_11_13)
		refRd_st_23.Mu.Lock()
		refRd_val_23 := refRd_st_23.Val
		refRd_st_23.Mu.Unlock()
		savedLabel_18_22 := refRd_val_23
		_dollar___unused_19_24 := gopurs_runtime.Apply(Call_Main_check("retained original", "5:alpha", Call_Main_consumeEntry(consume_2_2, UnboxRec_Main_3554445535(savedOriginal_16_18))), gopurs_runtime.Value{})
		_ = _dollar___unused_19_24
		_dollar___unused_20_25 := gopurs_runtime.Apply(Call_Main_check("retained count version", "-7:alpha", Call_Main_consumeEntry(consume_2_2, UnboxRec_Main_3554445535(savedCount_17_20))), gopurs_runtime.Value{})
		_ = _dollar___unused_20_25
		_dollar___unused_21_26 := gopurs_runtime.Apply(Call_Main_check("retained label version", "-7:beta", Call_Main_consumeEntry(consume_2_2, UnboxRec_Main_3554445535(savedLabel_18_22))), gopurs_runtime.Value{})
		_ = _dollar___unused_21_26
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_makeEntry(count_0 int64, label_1 string) GRec_Main_3554445535 {
	return GRec_Main_3554445535{count_0, label_1}
}

func Call_Main_describeEntry(entry_0 GRec_Main_3554445535) string {
	return gopurs_runtime.ConcatString3(Data_Show_ShowIntImpl(entry_0.P_count), ":", entry_0.P_label)
}

func Call_Main_consumeEntry(consume_0 gopurs_runtime.Value, entry_1 GRec_Main_3554445535) string {
	__callback_fn_0 := consume_0
	__callback_arg_1 := entry_1
	return func(__native_callback func(GRec_Main_3554445535) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_3554445535(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(GRec_Main_3554445535) gopurs_runtime.Value](__callback_fn_0)).StrVal()
}

func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), BoxRec_Main_220637390(GRec_Main_220637390{actual_2, expected_1}))
		_dollar___unused_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		_ = _dollar___unused_4_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString3(label_0, ": ", actual_2)), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func UnboxRec_Main_3554445535(orig gopurs_runtime.Value) GRec_Main_3554445535 {
	_ = orig
	clone := struct {
		P_count int64
		P_label string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "count" && recordProjection_keys.K1 == "label" {
			clone.P_count = recordProjection_value0.IntVal
			clone.P_label = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	return clone
}

func BoxRec_Main_220637390(orig GRec_Main_220637390) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(orig.P_actual), gopurs_runtime.Str(orig.P_expected))
}

func BoxRec_Main_3554445535(orig GRec_Main_3554445535) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label))
}
