package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main__dollar_dict_2
}

func Get_Main_inspectProduced() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_inspectProduced)
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, actual_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(label_0_box.StrVal(), expected_1_box.StrVal(), actual_2_box.StrVal())
	})
}

func Get_Main_checkEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(reverse_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkEntry((reverse_0_box.IntVal) != (0))
	})
}

func Get_Main_checkPayload() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		payload_0_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		retained_1_1 := gopurs_runtime.NewEffectRef(payload_0_0)
		actualKeys_2_2 := gopurs_runtime.Apply(Call_Main_inspectProduced(Get_Main_compactKeys(), Get_Main_compactPayload()), gopurs_runtime.Value{})
		_unused15_3_3 := gopurs_runtime.Apply(Call_Main_check("payload compact keys", "values|child", actualKeys_2_2.StrVal()), gopurs_runtime.Value{})
		_ = _unused15_3_3
		_unused24_4_4 := gopurs_runtime.Apply(Call_Main_check("nested count access", "2", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "count").IntVal)), gopurs_runtime.Value{})
		_ = _unused24_4_4
		_unused32_5_5 := gopurs_runtime.Apply(Call_Main_check("nested label access", "nested", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "label").StrVal()), gopurs_runtime.Value{})
		_ = _unused32_5_5
		_unused39_6_6 := gopurs_runtime.Apply(Call_Main_check("array access", "[-3,0,7]", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), gopurs_runtime.RecordGet(payload_0_0, "values")).StrVal()), gopurs_runtime.Value{})
		_ = _unused39_6_6
		_unused43_7_7 := gopurs_runtime.Apply(Call_Main_check("payload FFI map", "2:nested:[-3 0 7]", gopurs_runtime.Apply(Get_Main_describePayloadMap(), payload_0_0).StrVal()), gopurs_runtime.Value{})
		_ = _unused43_7_7
		directMap_8_8 := gopurs_runtime.Apply(Call_Main_inspectProduced(Get_Main_describePayloadMap(), Get_Main_compactPayload()), gopurs_runtime.Value{})
		_unused51_9_9 := gopurs_runtime.Apply(Call_Main_check("compact payload FFI map", "2:nested:[-3 0 7]", directMap_8_8.StrVal()), gopurs_runtime.Value{})
		_ = _unused51_9_9
		_unused70_10_10 := gopurs_runtime.Apply(Call_Main_check("empty array update", "2:nested:[]", gopurs_runtime.Apply(Get_Main_describePayloadMap(), gopurs_runtime.RecordUpdate1(payload_0_0, "values", gopurs_runtime.Array(nil))).StrVal()), gopurs_runtime.Value{})
		_ = _unused70_10_10
		_unused74_11_11 := gopurs_runtime.Apply(Call_Main_check("child update", "9:replacement:[-3 0 7]", gopurs_runtime.Apply(Get_Main_describePayloadMap(), gopurs_runtime.RecordUpdate1(payload_0_0, "child", gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(int64(9)), gopurs_runtime.StrWithCodeUnits("replacement", 11)))).StrVal()), gopurs_runtime.Value{})
		_ = _unused74_11_11
		_unused78_12_12 := gopurs_runtime.Apply(Call_Main_check("nested field update", "2:updated:[-3 0 7]", gopurs_runtime.Apply(Get_Main_describePayloadMap(), gopurs_runtime.RecordUpdate1(payload_0_0, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(payload_0_0, "child"), "label", gopurs_runtime.StrWithCodeUnits("updated", 7)))).StrVal()), gopurs_runtime.Value{})
		_ = _unused78_12_12
		_unused82_13_13 := gopurs_runtime.Apply(Call_Main_check("payload after updates", "2:nested:[-3 0 7]", gopurs_runtime.Apply(Get_Main_describePayloadMap(), payload_0_0).StrVal()), gopurs_runtime.Value{})
		_ = _unused82_13_13
		refRd_st_15 := gopurs_runtime.AsEffectRef(retained_1_1)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		originalAgain_14_14 := refRd_val_15
		return gopurs_runtime.Apply(Call_Main_check("retained payload", "2:nested:[-3 0 7]", gopurs_runtime.Apply(Get_Main_describePayloadMap(), originalAgain_14_14).StrVal()), gopurs_runtime.Value{})
	})
}

func Get_Main_checkScalars() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		scalars_0_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		_ = scalars_0_0
		actualKeys_1_1 := gopurs_runtime.Apply(Call_Main_inspectProduced(Get_Main_compactKeys(), Get_Main_compactScalars()), gopurs_runtime.Value{})
		_unused11_2_2 := gopurs_runtime.Apply(Call_Main_check("scalar compact keys", "number|flag", actualKeys_1_1.StrVal()), gopurs_runtime.Value{})
		_ = _unused11_2_2
		var __t4 string
		{
			if (gopurs_runtime.RecordGet(scalars_0_0, "flag").IntVal) != (0) {
				__t4 = "true"
				goto end_branch_4
			}
		}
		{
			__t4 = "false"
		}
	end_branch_4:
		_unused18_3_3 := gopurs_runtime.Apply(Call_Main_check("boolean access", "true", __t4), gopurs_runtime.Value{})
		_ = _unused18_3_3
		_unused25_4_5 := gopurs_runtime.Apply(Call_Main_check("number access", "-1.25", Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(scalars_0_0, "number").FloatVal())), gopurs_runtime.Value{})
		_ = _unused25_4_5
		_unused29_5_6 := gopurs_runtime.Apply(Call_Main_check("scalar FFI map", "true:-1.25", gopurs_runtime.Apply(Get_Main_describeScalarsMap(), scalars_0_0).StrVal()), gopurs_runtime.Value{})
		_ = _unused29_5_6
		directMap_6_7 := gopurs_runtime.Apply(Call_Main_inspectProduced(Get_Main_describeScalarsMap(), Get_Main_compactScalars()), gopurs_runtime.Value{})
		_unused37_7_8 := gopurs_runtime.Apply(Call_Main_check("compact scalar FFI map", "true:-1.25", directMap_6_7.StrVal()), gopurs_runtime.Value{})
		_ = _unused37_7_8
		_unused45_8_9 := gopurs_runtime.Apply(Call_Main_check("scalar updates", "false:2.5", gopurs_runtime.Apply(Get_Main_describeScalarsMap(), gopurs_runtime.RecordUpdate2(scalars_0_0, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))).StrVal()), gopurs_runtime.Value{})
		_ = _unused45_8_9
		return gopurs_runtime.Apply(Call_Main_check("retained scalars", "true:-1.25", gopurs_runtime.Apply(Get_Main_describeScalarsMap(), scalars_0_0).StrVal()), gopurs_runtime.Value{})
	})
}

func Get_Main_makeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, label_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeEntry(count_0_box.IntVal, label_1_box.StrVal())
	})
}

func Get_Main_produceEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_produceEntry)
}

//go:noinline
func Get_Main_checkEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		trace_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		consumerRef_2_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(entry_2 gopurs_runtime.Value) gopurs_runtime.Value {
			refMod_ref_2 := trace_1_0
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_2 := gopurs_runtime.AsEffectRef(refMod_ref_2)
				refMod_st_2.Mu.Lock()
				refMod_cur_2 := refMod_st_2.Val
				concatArr_arg_3 := refMod_cur_2
				concatArr_arg_4 := []string{gopurs_runtime.ConcatString("consume:", gopurs_runtime.Apply(Get_Main_describeEntryMap(), entry_2).StrVal())}
				refMod_st_2.Val = gopurs_runtime.StringArray(func() []string {
					concatNat_l_5 := gopurs_runtime.BorrowStringArray(concatArr_arg_3)
					concatNat_r_5 := concatArr_arg_4
					if len(concatNat_l_5) == 0 {
						return concatNat_r_5
					}
					if len(concatNat_r_5) == 0 {
						return concatNat_l_5
					}
					concatNat_out_5 := make([]string, len(concatNat_l_5)+len(concatNat_r_5))
					copy(concatNat_out_5, concatNat_l_5)
					copy(concatNat_out_5[len(concatNat_l_5):], concatNat_r_5)
					return concatNat_out_5
				}())
				refMod_val_2 := gopurs_runtime.Value{}
				refMod_st_2.Mu.Unlock()
				return refMod_val_2
			})
		}))
		refRd_st_7 := gopurs_runtime.AsEffectRef(consumerRef_2_1)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		consume_3_6 := refRd_val_7
		refMod_ref_9 := trace_1_0
		refMod_st_9 := gopurs_runtime.AsEffectRef(refMod_ref_9)
		refMod_st_9.Mu.Lock()
		refMod_cur_9 := refMod_st_9.Val
		concatArr_arg_10 := refMod_cur_9
		concatArr_arg_11 := []string{"before"}
		refMod_st_9.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_12 := gopurs_runtime.BorrowStringArray(concatArr_arg_10)
			concatNat_r_12 := concatArr_arg_11
			if len(concatNat_l_12) == 0 {
				return concatNat_r_12
			}
			if len(concatNat_r_12) == 0 {
				return concatNat_l_12
			}
			concatNat_out_12 := make([]string, len(concatNat_l_12)+len(concatNat_r_12))
			copy(concatNat_out_12, concatNat_l_12)
			copy(concatNat_out_12[len(concatNat_l_12):], concatNat_r_12)
			return concatNat_out_12
		}())
		refMod_val_9 := gopurs_runtime.Value{}
		_ = refMod_val_9
		refMod_st_9.Mu.Unlock()
		entry_5_13 := gopurs_runtime.Apply(Call_Main_produceEntry(trace_1_0), gopurs_runtime.Value{})
		_unused31_6_14 := gopurs_runtime.Apply2(consume_3_6, entry_5_13, gopurs_runtime.Value{})
		_ = _unused31_6_14
		refMod_ref_16 := trace_1_0
		refMod_st_16 := gopurs_runtime.AsEffectRef(refMod_ref_16)
		refMod_st_16.Mu.Lock()
		refMod_cur_16 := refMod_st_16.Val
		concatArr_arg_17 := refMod_cur_16
		concatArr_arg_18 := []string{"after"}
		refMod_st_16.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_19 := gopurs_runtime.BorrowStringArray(concatArr_arg_17)
			concatNat_r_19 := concatArr_arg_18
			if len(concatNat_l_19) == 0 {
				return concatNat_r_19
			}
			if len(concatNat_r_19) == 0 {
				return concatNat_l_19
			}
			concatNat_out_19 := make([]string, len(concatNat_l_19)+len(concatNat_r_19))
			copy(concatNat_out_19, concatNat_l_19)
			copy(concatNat_out_19[len(concatNat_l_19):], concatNat_r_19)
			return concatNat_out_19
		}())
		refMod_val_16 := gopurs_runtime.Value{}
		_ = refMod_val_16
		refMod_st_16.Mu.Unlock()
		refRd_st_21 := gopurs_runtime.AsEffectRef(trace_1_0)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		actual_8_20 := refRd_val_21
		_unused48_9_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_2())), gopurs_runtime.RecordDict2("actual", "expected", actual_8_20, gopurs_runtime.StringArray([]string{"before", "produce", "consume:9:created", "after"})), gopurs_runtime.Value{})
		_ = _unused48_9_22
		__ffi_effect_arg_24 := gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), "show"), actual_8_20).StrVal())
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_24)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_checkEntry(false)
		_unused3_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused3_1_1
		_unused7_2_2 := gopurs_runtime.Apply(Call_Main_checkEntry(true), gopurs_runtime.Value{})
		_ = _unused7_2_2
		_unused11_3_3 := gopurs_runtime.Apply(Get_Main_checkPayload(), gopurs_runtime.Value{})
		_ = _unused11_3_3
		_unused15_4_4 := gopurs_runtime.Apply(Get_Main_checkScalars(), gopurs_runtime.Value{})
		_ = _unused15_4_4
		_unused19_5_5 := gopurs_runtime.Apply(Get_Main_checkEffects(), gopurs_runtime.Value{})
		_ = _unused19_5_5
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
	})
}

func Call_Main_inspectProduced(inspect_0 gopurs_runtime.Value, produce_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		value_2_0 := gopurs_runtime.Apply(produce_1, gopurs_runtime.Value{})
		return gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(inspect_0, value_2_0))
	})
}

func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(actual_2), gopurs_runtime.Str(expected_1)))
		_unused4_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		_ = _unused4_4_1
		__ffi_effect_arg_3 := gopurs_runtime.ConcatString3(label_0, ": ", actual_2)
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_checkEntry(reverse_0 bool) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.Apply(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0))
		entry_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		retained_3_2 := gopurs_runtime.NewEffectRef(entry_2_1)
		_ = retained_3_2
		var __t4 string
		{
			if reverse_0 {
				__t4 = "reversed "
				goto end_branch_4
			}
		}
		{
			__t4 = "ordered "
		}
	end_branch_4:
		prefix_4_3 := __t4
		_ = prefix_4_3
		actualKeys_5_5 := gopurs_runtime.Apply(Call_Main_inspectProduced(Get_Main_compactKeys(), gopurs_runtime.Apply(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0))), gopurs_runtime.Value{})
		_ = actualKeys_5_5
		var __t7 string
		{
			if reverse_0 {
				__t7 = "label|count"
				goto end_branch_7
			}
		}
		{
			__t7 = "count|label"
		}
	end_branch_7:
		_unused18_6_6 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "compact keys"), __t7, actualKeys_5_5.StrVal()), gopurs_runtime.Value{})
		_ = _unused18_6_6
		_unused26_7_8 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "count access"), "5", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(entry_2_1, "count").IntVal)), gopurs_runtime.Value{})
		_ = _unused26_7_8
		_unused33_8_9 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "label access"), "alpha", gopurs_runtime.RecordGet(entry_2_1, "label").StrVal()), gopurs_runtime.Value{})
		_ = _unused33_8_9
		_unused38_9_10 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "FFI map"), "5:alpha", gopurs_runtime.Apply(Get_Main_describeEntryMap(), entry_2_1).StrVal()), gopurs_runtime.Value{})
		_ = _unused38_9_10
		directMap_10_11 := gopurs_runtime.Apply(Call_Main_inspectProduced(Get_Main_describeEntryMap(), gopurs_runtime.Apply(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0))), gopurs_runtime.Value{})
		_unused47_11_12 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "compact FFI map"), "5:alpha", directMap_10_11.StrVal()), gopurs_runtime.Value{})
		_ = _unused47_11_12
		changedCount_12_13 := gopurs_runtime.RecordUpdate1(entry_2_1, "count", gopurs_runtime.Int(int64(-7)))
		savedCount_13_14 := gopurs_runtime.NewEffectRef(changedCount_12_13)
		_unused66_14_15 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "count update"), "-7:alpha", gopurs_runtime.Apply(Get_Main_describeEntryMap(), changedCount_12_13).StrVal()), gopurs_runtime.Value{})
		_ = _unused66_14_15
		_unused71_15_16 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "label update"), "5:beta", gopurs_runtime.Apply(Get_Main_describeEntryMap(), gopurs_runtime.RecordUpdate1(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("beta", 4))).StrVal()), gopurs_runtime.Value{})
		_ = _unused71_15_16
		_unused76_16_17 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "both updates"), "0:", gopurs_runtime.Apply(Get_Main_describeEntryMap(), gopurs_runtime.RecordUpdate2(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("", 0), "count", gopurs_runtime.Int(int64(0)))).StrVal()), gopurs_runtime.Value{})
		_ = _unused76_16_17
		_unused81_17_18 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "original after updates"), "5:alpha", gopurs_runtime.Apply(Get_Main_describeEntryMap(), entry_2_1).StrVal()), gopurs_runtime.Value{})
		_ = _unused81_17_18
		refRd_st_20 := gopurs_runtime.AsEffectRef(retained_3_2)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		originalAgain_18_19 := refRd_val_20
		refRd_st_22 := gopurs_runtime.AsEffectRef(savedCount_13_14)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		countAgain_19_21 := refRd_val_22
		_unused94_20_23 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "retained original"), "5:alpha", gopurs_runtime.Apply(Get_Main_describeEntryMap(), originalAgain_18_19).StrVal()), gopurs_runtime.Value{})
		_ = _unused94_20_23
		return gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "retained count update"), "-7:alpha", gopurs_runtime.Apply(Get_Main_describeEntryMap(), countAgain_19_21).StrVal()), gopurs_runtime.Value{})
	})
}

func Call_Main_makeEntry(count_0 int64, label_1 string) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(count_0), gopurs_runtime.Str(label_1))
}

//go:noinline
func Call_Main_produceEntry(trace_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := trace_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		concatArr_arg_2 := refMod_cur_1
		concatArr_arg_3 := []string{"produce"}
		refMod_st_1.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_4 := gopurs_runtime.BorrowStringArray(concatArr_arg_2)
			concatNat_r_4 := concatArr_arg_3
			if len(concatNat_l_4) == 0 {
				return concatNat_r_4
			}
			if len(concatNat_r_4) == 0 {
				return concatNat_l_4
			}
			concatNat_out_4 := make([]string, len(concatNat_l_4)+len(concatNat_r_4))
			copy(concatNat_out_4, concatNat_l_4)
			copy(concatNat_out_4[len(concatNat_l_4):], concatNat_r_4)
			return concatNat_out_4
		}())
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return Call_Main_makeEntry(int64(9), "created")
	})
}

func Get_Main_compactEntry() gopurs_runtime.Value {
	return _Gopurs_Main_CompactEntry
}

func Get_Main_compactKeys() gopurs_runtime.Value {
	return _Gopurs_Main_CompactKeys
}

func Get_Main_compactPayload() gopurs_runtime.Value {
	return _Gopurs_Main_CompactPayload
}

func Get_Main_compactScalars() gopurs_runtime.Value {
	return _Gopurs_Main_CompactScalars
}

func Get_Main_describeEntryMap() gopurs_runtime.Value {
	return _Gopurs_Main_DescribeEntryMap
}

func Get_Main_describePayloadMap() gopurs_runtime.Value {
	return _Gopurs_Main_DescribePayloadMap
}

func Get_Main_describeScalarsMap() gopurs_runtime.Value {
	return _Gopurs_Main_DescribeScalarsMap
}
