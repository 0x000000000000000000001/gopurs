package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1325180814 = struct {
	P_actual   []string
	P_expected []string
}

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
}

type GRec_Main_3554445535 = struct {
	P_count int64
	P_label string
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main_showArray
}

func Get_Main_makeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, label_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_3554445535(Call_Main_makeEntry(count_0_box.IntVal, label_1_box.StrVal()))
	})
}

func Get_Main_produceEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_produceEntry)
}

func Get_Main_inspectProduced() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_inspectProduced)
}

//go:noinline
func Get_Main_checkEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.StringArray([]string{}))
		trace_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		consumerRef_2_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(entry_2 gopurs_runtime.Value) gopurs_runtime.Value {
			refMod_ref_3 := trace_1_1
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_3 := gopurs_runtime.AsEffectRef(refMod_ref_3)
				refMod_st_3.Mu.Lock()
				refMod_cur_3 := refMod_st_3.Val
				__callback_fn_4 := Get_Main_describeEntryMap()
				_ = __callback_fn_4
				__callback_arg_5 := entry_2
				_ = __callback_arg_5
				refMod_st_3.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_3, gopurs_runtime.StringArray([]string{gopurs_runtime.ConcatString("consume:", gopurs_runtime.Apply(__callback_fn_4, __callback_arg_5).StrVal())}))
				refMod_val_3 := gopurs_runtime.Value{}
				refMod_st_3.Mu.Unlock()
				return refMod_val_3
			})
		}), func(entry_2 GRec_Main_3554445535) gopurs_runtime.Value {
			refMod_ref_6 := trace_1_1
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_6 := gopurs_runtime.AsEffectRef(refMod_ref_6)
				refMod_st_6.Mu.Lock()
				refMod_cur_6 := refMod_st_6.Val
				__callback_fn_7 := Get_Main_describeEntryMap()
				_ = __callback_fn_7
				__callback_arg_8 := entry_2
				_ = __callback_arg_8
				refMod_st_6.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_6, gopurs_runtime.StringArray([]string{gopurs_runtime.ConcatString("consume:", func(__native_callback func(struct {
					P_count int64
					P_label string
				}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_8)
					}
					return gopurs_runtime.Apply(__callback_fn_7, BoxRec_Main_3554445535(__callback_arg_8))
				}(gopurs_runtime.FunctionData[func(struct {
					P_count int64
					P_label string
				}) gopurs_runtime.Value](__callback_fn_7)).StrVal())}))
				refMod_val_6 := gopurs_runtime.Value{}
				refMod_st_6.Mu.Unlock()
				return refMod_val_6
			})
		}))
		refRd_st_10 := gopurs_runtime.AsEffectRef(consumerRef_2_2)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		consume_3_9 := refRd_val_10
		refMod_ref_12 := trace_1_1
		refMod_st_12 := gopurs_runtime.AsEffectRef(refMod_ref_12)
		refMod_st_12.Mu.Lock()
		refMod_cur_12 := refMod_st_12.Val
		refMod_st_12.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_12, gopurs_runtime.StringArray([]string{"before"}))
		refMod_val_12 := gopurs_runtime.Value{}
		_ = refMod_val_12
		refMod_st_12.Mu.Unlock()
		entry_5_13 := gopurs_runtime.Apply(Call_Main_produceEntry(trace_1_1), gopurs_runtime.Value{})
		__callback_fn_15 := consume_3_9
		__callback_arg_16 := entry_5_13
		_dollar___unused_6_14 := gopurs_runtime.Apply2(__callback_fn_15, __callback_arg_16, gopurs_runtime.Value{})
		_ = _dollar___unused_6_14
		refMod_ref_18 := trace_1_1
		refMod_st_18 := gopurs_runtime.AsEffectRef(refMod_ref_18)
		refMod_st_18.Mu.Lock()
		refMod_cur_18 := refMod_st_18.Val
		refMod_st_18.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_18, gopurs_runtime.StringArray([]string{"after"}))
		refMod_val_18 := gopurs_runtime.Value{}
		_ = refMod_val_18
		refMod_st_18.Mu.Unlock()
		refRd_st_20 := gopurs_runtime.AsEffectRef(trace_1_1)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		actual_8_19 := refRd_val_20
		_dollar___unused_9_21 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_1325180814(GRec_Main_1325180814{gopurs_runtime.UnboxStringArray(actual_8_19), []string{"before", "produce", "consume:9:created", "after"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_21
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), "show"), actual_8_19).StrVal())), gopurs_runtime.Value{})
	})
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
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_check("payload compact keys", "values|child", actualKeys_2_2.StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Call_Main_check("nested count access", "2", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "count").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply(Call_Main_check("nested label access", "nested", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "label").StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply(Call_Main_check("array access", "[-3,0,7]", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), gopurs_runtime.RecordGet(payload_0_0, "values")).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		__callback_fn_8 := Get_Main_describePayloadMap()
		__callback_arg_9 := payload_0_0
		_dollar___unused_7_7 := gopurs_runtime.Apply(Call_Main_check("payload FFI map", "2:nested:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_8, __callback_arg_9).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		directMap_8_10 := gopurs_runtime.Apply(Call_Main_inspectProduced(Get_Main_describePayloadMap(), Get_Main_compactPayload()), gopurs_runtime.Value{})
		_dollar___unused_9_11 := gopurs_runtime.Apply(Call_Main_check("compact payload FFI map", "2:nested:[-3 0 7]", directMap_8_10.StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_9_11
		__callback_fn_13 := Get_Main_describePayloadMap()
		__callback_arg_14 := gopurs_runtime.RecordUpdate1(payload_0_0, "values", gopurs_runtime.IntArray([]int64{}))
		_dollar___unused_10_12 := gopurs_runtime.Apply(Call_Main_check("empty array update", "2:nested:[]", gopurs_runtime.Apply(__callback_fn_13, __callback_arg_14).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		__callback_fn_16 := Get_Main_describePayloadMap()
		__callback_arg_17 := gopurs_runtime.RecordUpdate1(payload_0_0, "child", BoxRec_Main_3554445535(GRec_Main_3554445535{int64(9), "replacement"}))
		_dollar___unused_11_15 := gopurs_runtime.Apply(Call_Main_check("child update", "9:replacement:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_16, __callback_arg_17).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_11_15
		__callback_fn_19 := Get_Main_describePayloadMap()
		__callback_arg_20 := gopurs_runtime.RecordUpdate1(payload_0_0, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(payload_0_0, "child"), "label", gopurs_runtime.StrWithCodeUnits("updated", 7)))
		_dollar___unused_12_18 := gopurs_runtime.Apply(Call_Main_check("nested field update", "2:updated:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_19, __callback_arg_20).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_12_18
		__callback_fn_22 := Get_Main_describePayloadMap()
		__callback_arg_23 := payload_0_0
		_dollar___unused_13_21 := gopurs_runtime.Apply(Call_Main_check("payload after updates", "2:nested:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_22, __callback_arg_23).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_13_21
		refRd_st_25 := gopurs_runtime.AsEffectRef(retained_1_1)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		originalAgain_14_24 := refRd_val_25
		__callback_fn_26 := Get_Main_describePayloadMap()
		__callback_arg_27 := originalAgain_14_24
		return gopurs_runtime.Apply(Call_Main_check("retained payload", "2:nested:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_26, __callback_arg_27).StrVal()), gopurs_runtime.Value{})
	})
}

func Get_Main_checkScalars() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		scalars_0_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		_ = scalars_0_0
		actualKeys_1_1 := gopurs_runtime.Apply(Call_Main_inspectProduced(Get_Main_compactKeys(), Get_Main_compactScalars()), gopurs_runtime.Value{})
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_check("scalar compact keys", "number|flag", actualKeys_1_1.StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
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
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_check("boolean access", "true", __t4), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_5 := gopurs_runtime.Apply(Call_Main_check("number access", "-1.25", Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(scalars_0_0, "number").FloatVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_4_5
		__callback_fn_7 := Get_Main_describeScalarsMap()
		__callback_arg_8 := scalars_0_0
		_dollar___unused_5_6 := gopurs_runtime.Apply(Call_Main_check("scalar FFI map", "true:-1.25", gopurs_runtime.Apply(__callback_fn_7, __callback_arg_8).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		directMap_6_9 := gopurs_runtime.Apply(Call_Main_inspectProduced(Get_Main_describeScalarsMap(), Get_Main_compactScalars()), gopurs_runtime.Value{})
		_dollar___unused_7_10 := gopurs_runtime.Apply(Call_Main_check("compact scalar FFI map", "true:-1.25", directMap_6_9.StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_7_10
		__callback_fn_12 := Get_Main_describeScalarsMap()
		__callback_arg_13 := gopurs_runtime.RecordUpdate2(scalars_0_0, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))
		_dollar___unused_8_11 := gopurs_runtime.Apply(Call_Main_check("scalar updates", "false:2.5", gopurs_runtime.Apply(__callback_fn_12, __callback_arg_13).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_8_11
		__callback_fn_14 := Get_Main_describeScalarsMap()
		__callback_arg_15 := scalars_0_0
		return gopurs_runtime.Apply(Call_Main_check("retained scalars", "true:-1.25", gopurs_runtime.Apply(__callback_fn_14, __callback_arg_15).StrVal()), gopurs_runtime.Value{})
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_checkEntry(false)
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_checkEntry(true), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Get_Main_checkPayload(), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Get_Main_checkScalars(), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply(Get_Main_checkEffects(), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_makeEntry(count_0 int64, label_1 string) GRec_Main_3554445535 {
	return GRec_Main_3554445535{count_0, label_1}
}

func Call_Main_produceEntry(trace_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := trace_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.StringArray([]string{"produce"}))
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return BoxRec_Main_3554445535(Call_Main_makeEntry(int64(9), "created"))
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
		__local_var_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), BoxRec_Main_220637390(GRec_Main_220637390{actual_2, expected_1}))
		_dollar___unused_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
		_ = _dollar___unused_4_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString3(label_0, ": ", actual_2)), gopurs_runtime.Value{})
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
		_dollar___unused_6_6 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "compact keys"), __t7, actualKeys_5_5.StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_8 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "count access"), "5", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(entry_2_1, "count").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		_dollar___unused_8_9 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "label access"), "alpha", gopurs_runtime.RecordGet(entry_2_1, "label").StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		__callback_fn_11 := Get_Main_describeEntryMap()
		__callback_arg_12 := entry_2_1
		_dollar___unused_9_10 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "FFI map"), "5:alpha", gopurs_runtime.Apply(__callback_fn_11, __callback_arg_12).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		directMap_10_13 := gopurs_runtime.Apply(Call_Main_inspectProduced(Get_Main_describeEntryMap(), gopurs_runtime.Apply(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0))), gopurs_runtime.Value{})
		_dollar___unused_11_14 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "compact FFI map"), "5:alpha", directMap_10_13.StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_11_14
		changedCount_12_15 := gopurs_runtime.RecordUpdate1(entry_2_1, "count", gopurs_runtime.Int(int64(-7)))
		savedCount_13_16 := gopurs_runtime.NewEffectRef(changedCount_12_15)
		__callback_fn_18 := Get_Main_describeEntryMap()
		__callback_arg_19 := changedCount_12_15
		_dollar___unused_14_17 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "count update"), "-7:alpha", gopurs_runtime.Apply(__callback_fn_18, __callback_arg_19).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_14_17
		__callback_fn_21 := Get_Main_describeEntryMap()
		__callback_arg_22 := gopurs_runtime.RecordUpdate1(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("beta", 4))
		_dollar___unused_15_20 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "label update"), "5:beta", gopurs_runtime.Apply(__callback_fn_21, __callback_arg_22).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_15_20
		__callback_fn_24 := Get_Main_describeEntryMap()
		__callback_arg_25 := gopurs_runtime.RecordUpdate2(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("", 0), "count", gopurs_runtime.Int(int64(0)))
		_dollar___unused_16_23 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "both updates"), "0:", gopurs_runtime.Apply(__callback_fn_24, __callback_arg_25).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_16_23
		__callback_fn_27 := Get_Main_describeEntryMap()
		__callback_arg_28 := entry_2_1
		_dollar___unused_17_26 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "original after updates"), "5:alpha", gopurs_runtime.Apply(__callback_fn_27, __callback_arg_28).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_17_26
		refRd_st_30 := gopurs_runtime.AsEffectRef(retained_3_2)
		refRd_st_30.Mu.Lock()
		refRd_val_30 := refRd_st_30.Val
		refRd_st_30.Mu.Unlock()
		originalAgain_18_29 := refRd_val_30
		refRd_st_32 := gopurs_runtime.AsEffectRef(savedCount_13_16)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		countAgain_19_31 := refRd_val_32
		__callback_fn_34 := Get_Main_describeEntryMap()
		__callback_arg_35 := originalAgain_18_29
		_dollar___unused_20_33 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "retained original"), "5:alpha", gopurs_runtime.Apply(__callback_fn_34, __callback_arg_35).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_20_33
		__callback_fn_36 := Get_Main_describeEntryMap()
		__callback_arg_37 := countAgain_19_31
		return gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "retained count update"), "-7:alpha", gopurs_runtime.Apply(__callback_fn_36, __callback_arg_37).StrVal()), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1953100407(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]string])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func BoxRec_Main_1325180814(orig GRec_Main_1325180814) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.StringArray(orig.P_actual), gopurs_runtime.StringArray(orig.P_expected))
}

func BoxRec_Main_220637390(orig GRec_Main_220637390) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(orig.P_actual), gopurs_runtime.Str(orig.P_expected))
}

func BoxRec_Main_3554445535(orig GRec_Main_3554445535) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("count", "label", gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label))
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
