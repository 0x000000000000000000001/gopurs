package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_makeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, label_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeEntry(count_0_box.IntVal, label_1_box.StrVal())
	})
}

func Get_Main_describeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(entry_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_describeEntry(entry_0_box))
	})
}

func Get_Main_consumeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(consume_0_box gopurs_runtime.Value, entry_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_consumeEntry(consume_0_box, entry_1_box))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.StrVal(), actual_2_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		consumerRef_1_0 := gopurs_runtime.NewEffectRef(Get_Main_describeEntry())
		refRd_st_2 := gopurs_runtime.AsEffectRef(consumerRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		consume_2_1 := refRd_val_2
		originalRef_3_3 := gopurs_runtime.NewEffectRef(Call_Main_makeEntry(int64(5), "alpha"))
		refRd_st_5 := gopurs_runtime.AsEffectRef(originalRef_3_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		original_4_4 := refRd_val_5
		_dollar___unused_5_6 := gopurs_runtime.Apply(Call_Main_check("original", "5:alpha", Call_Main_consumeEntry(consume_2_1, original_4_4)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		changedCount_6_7 := gopurs_runtime.RecordUpdate1(original_4_4, "count", gopurs_runtime.Int(int64(-7)))
		countRef_7_8 := gopurs_runtime.NewEffectRef(changedCount_6_7)
		_dollar___unused_8_9 := gopurs_runtime.Apply(Call_Main_check("count updated", "-7:alpha", Call_Main_consumeEntry(consume_2_1, changedCount_6_7)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		_dollar___unused_9_10 := gopurs_runtime.Apply(Call_Main_check("original after count update", "5:alpha", Call_Main_consumeEntry(consume_2_1, original_4_4)), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		changedLabel_10_11 := gopurs_runtime.RecordUpdate1(changedCount_6_7, "label", gopurs_runtime.StrWithCodeUnits("beta", 4))
		labelRef_11_12 := gopurs_runtime.NewEffectRef(changedLabel_10_11)
		_dollar___unused_12_13 := gopurs_runtime.Apply(Call_Main_check("label updated", "-7:beta", Call_Main_consumeEntry(consume_2_1, changedLabel_10_11)), gopurs_runtime.Value{})
		_ = _dollar___unused_12_13
		_dollar___unused_13_14 := gopurs_runtime.Apply(Call_Main_check("count version after label update", "-7:alpha", Call_Main_consumeEntry(consume_2_1, changedCount_6_7)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_14
		_dollar___unused_14_15 := gopurs_runtime.Apply(Call_Main_check("both fields updated", "0:", Call_Main_consumeEntry(consume_2_1, gopurs_runtime.RecordUpdate2(changedLabel_10_11, "count", gopurs_runtime.Int(int64(0)), "label", gopurs_runtime.StrWithCodeUnits("", 0)))), gopurs_runtime.Value{})
		_ = _dollar___unused_14_15
		_dollar___unused_15_16 := gopurs_runtime.Apply(Call_Main_check("label version after both updates", "-7:beta", Call_Main_consumeEntry(consume_2_1, changedLabel_10_11)), gopurs_runtime.Value{})
		_ = _dollar___unused_15_16
		refRd_st_18 := gopurs_runtime.AsEffectRef(originalRef_3_3)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		savedOriginal_16_17 := refRd_val_18
		refRd_st_20 := gopurs_runtime.AsEffectRef(countRef_7_8)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		savedCount_17_19 := refRd_val_20
		refRd_st_22 := gopurs_runtime.AsEffectRef(labelRef_11_12)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		savedLabel_18_21 := refRd_val_22
		_dollar___unused_19_23 := gopurs_runtime.Apply(Call_Main_check("retained original", "5:alpha", Call_Main_consumeEntry(consume_2_1, savedOriginal_16_17)), gopurs_runtime.Value{})
		_ = _dollar___unused_19_23
		_dollar___unused_20_24 := gopurs_runtime.Apply(Call_Main_check("retained count version", "-7:alpha", Call_Main_consumeEntry(consume_2_1, savedCount_17_19)), gopurs_runtime.Value{})
		_ = _dollar___unused_20_24
		_dollar___unused_21_25 := gopurs_runtime.Apply(Call_Main_check("retained label version", "-7:beta", Call_Main_consumeEntry(consume_2_1, savedLabel_18_21)), gopurs_runtime.Value{})
		_ = _dollar___unused_21_25
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_makeEntry(count_0 int64, label_1 string) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(count_0), gopurs_runtime.Str(label_1))
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("count", "label")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Write_Main_describeEntry(__wsb *gopurs_runtime.StringBuilder, entry_0 gopurs_runtime.Value) {
	__wsb.WriteInt(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
			_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
			if (_k) == (Get___gopurs_record_keys_Main_0()) {
				return _v
			}
		}
		return gopurs_runtime.RecordGet(_rec, "count")
	}(entry_0).IntVal)
	__wsb.WriteByte(byte(58))
	__wsb.WriteString(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
			_k, _, _v := gopurs_runtime.RecordFields2(_rec)
			if (_k) == (Get___gopurs_record_keys_Main_0()) {
				return _v
			}
		}
		return gopurs_runtime.RecordGet(_rec, "label")
	}(entry_0).StrVal())
	return
}

func Call_Main_describeEntry(entry_0 gopurs_runtime.Value) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_describeEntry(&__wsb, entry_0)
	return __wsb.Finish()
}

func Call_Main_consumeEntry(consume_0 gopurs_runtime.Value, entry_1 gopurs_runtime.Value) string {
	return gopurs_runtime.Apply(consume_0, entry_1).StrVal()
}

func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(actual_2), gopurs_runtime.Str(expected_1)))
		_dollar___unused_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		_ = _dollar___unused_4_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString3(label_0, ": ", actual_2)), gopurs_runtime.Value{})
	})
}
