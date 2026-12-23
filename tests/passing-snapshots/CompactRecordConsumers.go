package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_261802157 = struct {
	P_flag   bool
	P_number float64
}

type GRec_Main_3234768449 = struct {
	P_child  GRec_Main_3554445535
	P_values []int64
}

type GRec_Main_3554445535 = struct {
	P_count int64
	P_label string
}

var cache_Main__dollar_cse_1 gopurs_runtime.Value
var once_Main__dollar_cse_1 sync.Once

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	once_Main__dollar_cse_1.Do(func() {
		cache_Main__dollar_cse_1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main__dollar_cse_1
}

var cache_Main__dollar_cse_2 gopurs_runtime.Value
var once_Main__dollar_cse_2 sync.Once

func Get_Main__dollar_cse_2() gopurs_runtime.Value {
	once_Main__dollar_cse_2.Do(func() {
		cache_Main__dollar_cse_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main__dollar_cse_2
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main__dollar_dict_2
}

func Get_Main_inspectProduced() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_inspectProduced)
}

//go:noinline
func Get_Main_inspectProduced__1003637247() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__1003637247(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3234768449) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_child struct {
					P_count int64
					P_label string
				}
				P_values []int64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3234768449) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3234768449(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_unused_1_box)
	})
}

//go:noinline
func Get_Main_inspectProduced__1784222911() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__1784222911(func(boxedFn gopurs_runtime.Value) func(GRec_Main_261802157) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_flag   bool
				P_number float64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_261802157) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_261802157(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_unused_1_box)
	})
}

//go:noinline
func Get_Main_inspectProduced__1824334758() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__1824334758(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_1_box)
	})
}

//go:noinline
func Get_Main_inspectProduced__2901793856() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__2901793856(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3554445535) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_count int64
				P_label string
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3554445535) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3554445535(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_1_box)
	})
}

//go:noinline
func Get_Main_inspectProduced__354691939() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__354691939(func(boxedFn gopurs_runtime.Value) func(GRec_Main_3234768449) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_child struct {
					P_count int64
					P_label string
				}
				P_values []int64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_3234768449) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_3234768449(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_unused_1_box)
	})
}

//go:noinline
func Get_Main_inspectProduced__3949581232() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(inspect_unused_0_box gopurs_runtime.Value, produce_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_inspectProduced__3949581232(func(boxedFn gopurs_runtime.Value) func(GRec_Main_261802157) string {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_flag   bool
				P_number float64
			}) string](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_261802157) string {
				return gopurs_runtime.Apply(boxedFn, BoxRec_Main_261802157(fnArg0)).StrVal()
			}
		}(inspect_unused_0_box), produce_unused_1_box)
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
		actualKeys_2_2 := gopurs_runtime.Apply(Call_Main_inspectProduced__354691939(nil, gopurs_runtime.Value{}), gopurs_runtime.Value{})
		_unused15_3_3 := gopurs_runtime.Apply(Call_Main_check("payload compact keys", "values|child", actualKeys_2_2.StrVal()), gopurs_runtime.Value{})
		_ = _unused15_3_3
		_unused24_4_4 := gopurs_runtime.Apply(Call_Main_check("nested count access", "2", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "count").IntVal)), gopurs_runtime.Value{})
		_ = _unused24_4_4
		_unused32_5_5 := gopurs_runtime.Apply(Call_Main_check("nested label access", "nested", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "label").StrVal()), gopurs_runtime.Value{})
		_ = _unused32_5_5
		_unused39_6_6 := gopurs_runtime.Apply(Call_Main_check("array access", "[-3,0,7]", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.RecordGet(payload_0_0, "values")).StrVal()), gopurs_runtime.Value{})
		_ = _unused39_6_6
		__callback_fn_8 := Get_Main_describePayloadMap()
		__callback_arg_9 := payload_0_0
		_unused43_7_7 := gopurs_runtime.Apply(Call_Main_check("payload FFI map", "2:nested:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_8, __callback_arg_9).StrVal()), gopurs_runtime.Value{})
		_ = _unused43_7_7
		directMap_8_10 := gopurs_runtime.Apply(Call_Main_inspectProduced__1003637247(nil, gopurs_runtime.Value{}), gopurs_runtime.Value{})
		_unused51_9_11 := gopurs_runtime.Apply(Call_Main_check("compact payload FFI map", "2:nested:[-3 0 7]", directMap_8_10.StrVal()), gopurs_runtime.Value{})
		_ = _unused51_9_11
		__callback_fn_13 := Get_Main_describePayloadMap()
		__callback_arg_14 := gopurs_runtime.RecordUpdate1(payload_0_0, "values", gopurs_runtime.Array(nil))
		_unused70_10_12 := gopurs_runtime.Apply(Call_Main_check("empty array update", "2:nested:[]", gopurs_runtime.Apply(__callback_fn_13, __callback_arg_14).StrVal()), gopurs_runtime.Value{})
		_ = _unused70_10_12
		__callback_fn_16 := Get_Main_describePayloadMap()
		__callback_arg_17 := gopurs_runtime.RecordUpdate1(payload_0_0, "child", BoxRec_Main_3554445535(GRec_Main_3554445535{int64(9), "replacement"}))
		_unused74_11_15 := gopurs_runtime.Apply(Call_Main_check("child update", "9:replacement:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_16, __callback_arg_17).StrVal()), gopurs_runtime.Value{})
		_ = _unused74_11_15
		__callback_fn_19 := Get_Main_describePayloadMap()
		__callback_arg_20 := gopurs_runtime.RecordUpdate1(payload_0_0, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(payload_0_0, "child"), "label", gopurs_runtime.StrWithCodeUnits("updated", 7)))
		_unused78_12_18 := gopurs_runtime.Apply(Call_Main_check("nested field update", "2:updated:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_19, __callback_arg_20).StrVal()), gopurs_runtime.Value{})
		_ = _unused78_12_18
		__callback_fn_22 := Get_Main_describePayloadMap()
		__callback_arg_23 := payload_0_0
		_unused82_13_21 := gopurs_runtime.Apply(Call_Main_check("payload after updates", "2:nested:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_22, __callback_arg_23).StrVal()), gopurs_runtime.Value{})
		_ = _unused82_13_21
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
		actualKeys_1_1 := gopurs_runtime.Apply(Call_Main_inspectProduced__3949581232(nil, gopurs_runtime.Value{}), gopurs_runtime.Value{})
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
		__callback_fn_7 := Get_Main_describeScalarsMap()
		__callback_arg_8 := scalars_0_0
		_unused29_5_6 := gopurs_runtime.Apply(Call_Main_check("scalar FFI map", "true:-1.25", gopurs_runtime.Apply(__callback_fn_7, __callback_arg_8).StrVal()), gopurs_runtime.Value{})
		_ = _unused29_5_6
		directMap_6_9 := gopurs_runtime.Apply(Call_Main_inspectProduced__1784222911(nil, gopurs_runtime.Value{}), gopurs_runtime.Value{})
		_unused37_7_10 := gopurs_runtime.Apply(Call_Main_check("compact scalar FFI map", "true:-1.25", directMap_6_9.StrVal()), gopurs_runtime.Value{})
		_ = _unused37_7_10
		__callback_fn_12 := Get_Main_describeScalarsMap()
		__callback_arg_13 := gopurs_runtime.RecordUpdate2(scalars_0_0, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))
		_unused45_8_11 := gopurs_runtime.Apply(Call_Main_check("scalar updates", "false:2.5", gopurs_runtime.Apply(__callback_fn_12, __callback_arg_13).StrVal()), gopurs_runtime.Value{})
		_ = _unused45_8_11
		__callback_fn_14 := Get_Main_describeScalarsMap()
		__callback_arg_15 := scalars_0_0
		return gopurs_runtime.Apply(Call_Main_check("retained scalars", "true:-1.25", gopurs_runtime.Apply(__callback_fn_14, __callback_arg_15).StrVal()), gopurs_runtime.Value{})
	})
}

func Get_Main_makeEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, label_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_3554445535(Call_Main_makeEntry(count_0_box.IntVal, label_1_box.StrVal()))
	})
}

func Get_Main_produceEntry() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_produceEntry)
}

//go:noinline
func Get_Main_checkEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		trace_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		__native_fn_8 := func(entry_2 GRec_Main_3554445535) gopurs_runtime.Value {
			refMod_ref_2 := trace_1_0
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_2 := gopurs_runtime.AsEffectRef(refMod_ref_2)
				refMod_st_2.Mu.Lock()
				refMod_cur_2 := refMod_st_2.Val
				concatArr_arg_3 := refMod_cur_2
				__callback_fn_4 := Get_Main_describeEntryMap()
				_ = __callback_fn_4
				__callback_arg_5 := entry_2
				_ = __callback_arg_5
				concatArr_arg_6 := []string{gopurs_runtime.ConcatString("consume:", func(__native_callback func(struct {
					P_count int64
					P_label string
				}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_5)
					}
					return gopurs_runtime.Apply(__callback_fn_4, BoxRec_Main_3554445535(__callback_arg_5))
				}(gopurs_runtime.FunctionData[func(struct {
					P_count int64
					P_label string
				}) gopurs_runtime.Value](__callback_fn_4)).StrVal())}
				refMod_st_2.Val = gopurs_runtime.StringArray(func() []string {
					concatNat_l_7 := gopurs_runtime.BorrowStringArray(concatArr_arg_3)
					concatNat_r_7 := concatArr_arg_6
					if len(concatNat_l_7) == 0 {
						return concatNat_r_7
					}
					if len(concatNat_r_7) == 0 {
						return concatNat_l_7
					}
					concatNat_out_7 := make([]string, len(concatNat_l_7)+len(concatNat_r_7))
					copy(concatNat_out_7, concatNat_l_7)
					copy(concatNat_out_7[len(concatNat_l_7):], concatNat_r_7)
					return concatNat_out_7
				}())
				refMod_val_2 := gopurs_runtime.Value{}
				refMod_st_2.Mu.Unlock()
				return refMod_val_2
			})
		}
		consumerRef_2_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(entry_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return __native_fn_8(UnboxRec_Main_3554445535(entry_2))
		}), __native_fn_8))
		refRd_st_10 := gopurs_runtime.AsEffectRef(consumerRef_2_1)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		consume_3_9 := refRd_val_10
		refMod_ref_12 := trace_1_0
		refMod_st_12 := gopurs_runtime.AsEffectRef(refMod_ref_12)
		refMod_st_12.Mu.Lock()
		refMod_cur_12 := refMod_st_12.Val
		concatArr_arg_13 := refMod_cur_12
		concatArr_arg_14 := []string{"before"}
		refMod_st_12.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_15 := gopurs_runtime.BorrowStringArray(concatArr_arg_13)
			concatNat_r_15 := concatArr_arg_14
			if len(concatNat_l_15) == 0 {
				return concatNat_r_15
			}
			if len(concatNat_r_15) == 0 {
				return concatNat_l_15
			}
			concatNat_out_15 := make([]string, len(concatNat_l_15)+len(concatNat_r_15))
			copy(concatNat_out_15, concatNat_l_15)
			copy(concatNat_out_15[len(concatNat_l_15):], concatNat_r_15)
			return concatNat_out_15
		}())
		refMod_val_12 := gopurs_runtime.Value{}
		_ = refMod_val_12
		refMod_st_12.Mu.Unlock()
		entry_5_16 := gopurs_runtime.Apply(Call_Main_produceEntry(trace_1_0), gopurs_runtime.Value{})
		__callback_fn_18 := consume_3_9
		__callback_arg_19 := entry_5_16
		_unused31_6_17 := gopurs_runtime.Apply2(__callback_fn_18, __callback_arg_19, gopurs_runtime.Value{})
		_ = _unused31_6_17
		refMod_ref_21 := trace_1_0
		refMod_st_21 := gopurs_runtime.AsEffectRef(refMod_ref_21)
		refMod_st_21.Mu.Lock()
		refMod_cur_21 := refMod_st_21.Val
		concatArr_arg_22 := refMod_cur_21
		concatArr_arg_23 := []string{"after"}
		refMod_st_21.Val = gopurs_runtime.StringArray(func() []string {
			concatNat_l_24 := gopurs_runtime.BorrowStringArray(concatArr_arg_22)
			concatNat_r_24 := concatArr_arg_23
			if len(concatNat_l_24) == 0 {
				return concatNat_r_24
			}
			if len(concatNat_r_24) == 0 {
				return concatNat_l_24
			}
			concatNat_out_24 := make([]string, len(concatNat_l_24)+len(concatNat_r_24))
			copy(concatNat_out_24, concatNat_l_24)
			copy(concatNat_out_24[len(concatNat_l_24):], concatNat_r_24)
			return concatNat_out_24
		}())
		refMod_val_21 := gopurs_runtime.Value{}
		_ = refMod_val_21
		refMod_st_21.Mu.Unlock()
		refRd_st_26 := gopurs_runtime.AsEffectRef(trace_1_0)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		actual_8_25 := refRd_val_26
		__local_var_9_27 := []string{"before", "produce", "consume:9:created", "after"}
		message_10_28 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_9_27)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_8_25).StrVal())
		arrayEq_arg_30 := actual_8_25
		_ = arrayEq_arg_30
		arrayEq_arg_31 := __local_var_9_27
		_ = arrayEq_arg_31
		result_11_29 := func() bool {
			arrayEq_leftValue := arrayEq_arg_30
			arrayEq_rightValue := arrayEq_arg_31
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_11_29
		__local_var_12_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_28))
		_ = __local_var_12_32
		var __t35 gopurs_runtime.Value
		if (result_11_29) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_12_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_unused21_13_34 := __t35
		_ = _unused21_13_34
		__ffi_effect_arg_37 := message_10_28
		__ffi_effect_arg_38 := result_11_29
		_unused48_13_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		_ = _unused48_13_33
		__ffi_effect_arg_40 := gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_8_25).StrVal())
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_40)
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

func Call_Main_inspectProduced__1003637247(inspect_unused_0 func(GRec_Main_3234768449) string, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		value_2_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_describePayloadMap()
		__callback_arg_2 := value_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

func Call_Main_inspectProduced__1784222911(inspect_unused_0 func(GRec_Main_261802157) string, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		value_2_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_describeScalarsMap()
		__callback_arg_2 := value_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

func Call_Main_inspectProduced__1824334758(inspect_unused_0 func(GRec_Main_3554445535) string, produce_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		value_2_0 := gopurs_runtime.Apply(produce_1, gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_describeEntryMap()
		__callback_arg_2 := value_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

func Call_Main_inspectProduced__2901793856(inspect_unused_0 func(GRec_Main_3554445535) string, produce_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		value_2_0 := gopurs_runtime.Apply(produce_1, gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_compactKeys()
		__callback_arg_2 := value_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

func Call_Main_inspectProduced__354691939(inspect_unused_0 func(GRec_Main_3234768449) string, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		value_2_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_compactKeys()
		__callback_arg_2 := value_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

func Call_Main_inspectProduced__3949581232(inspect_unused_0 func(GRec_Main_261802157) string, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		value_2_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_compactKeys()
		__callback_arg_2 := value_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

//go:noinline
func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		message_3_0 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_1), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_2))
		result_4_1 := (actual_2) == (expected_1)
		_ = result_4_1
		__local_var_5_2 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_3_0))
		_ = __local_var_5_2
		var __t4 gopurs_runtime.Value
		if (result_4_1) != (true) {
			__t4 = __local_var_5_2
		} else {
			__t4 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_6_3 := __t4
		_unused21_7_6 := gopurs_runtime.Apply(__local_var_6_3, gopurs_runtime.Value{})
		_ = _unused21_7_6
		__ffi_effect_arg_8 := message_3_0
		__ffi_effect_arg_9 := result_4_1
		_unused4_7_5 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_9)
		_ = _unused4_7_5
		__ffi_effect_arg_11 := gopurs_runtime.ConcatString3(label_0, ": ", actual_2)
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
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
		actualKeys_5_5 := gopurs_runtime.Apply(Call_Main_inspectProduced__2901793856(nil, gopurs_runtime.Apply(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0))), gopurs_runtime.Value{})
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
		__callback_fn_11 := Get_Main_describeEntryMap()
		__callback_arg_12 := entry_2_1
		_unused38_9_10 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "FFI map"), "5:alpha", gopurs_runtime.Apply(__callback_fn_11, __callback_arg_12).StrVal()), gopurs_runtime.Value{})
		_ = _unused38_9_10
		directMap_10_13 := gopurs_runtime.Apply(Call_Main_inspectProduced__1824334758(nil, gopurs_runtime.Apply(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0))), gopurs_runtime.Value{})
		_unused47_11_14 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "compact FFI map"), "5:alpha", directMap_10_13.StrVal()), gopurs_runtime.Value{})
		_ = _unused47_11_14
		changedCount_12_15 := gopurs_runtime.RecordUpdate1(entry_2_1, "count", gopurs_runtime.Int(int64(-7)))
		savedCount_13_16 := gopurs_runtime.NewEffectRef(changedCount_12_15)
		__callback_fn_18 := Get_Main_describeEntryMap()
		__callback_arg_19 := changedCount_12_15
		_unused66_14_17 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "count update"), "-7:alpha", gopurs_runtime.Apply(__callback_fn_18, __callback_arg_19).StrVal()), gopurs_runtime.Value{})
		_ = _unused66_14_17
		__callback_fn_21 := Get_Main_describeEntryMap()
		__callback_arg_22 := gopurs_runtime.RecordUpdate1(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("beta", 4))
		_unused71_15_20 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "label update"), "5:beta", gopurs_runtime.Apply(__callback_fn_21, __callback_arg_22).StrVal()), gopurs_runtime.Value{})
		_ = _unused71_15_20
		__callback_fn_24 := Get_Main_describeEntryMap()
		__callback_arg_25 := gopurs_runtime.RecordUpdate2(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("", 0), "count", gopurs_runtime.Int(int64(0)))
		_unused76_16_23 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "both updates"), "0:", gopurs_runtime.Apply(__callback_fn_24, __callback_arg_25).StrVal()), gopurs_runtime.Value{})
		_ = _unused76_16_23
		__callback_fn_27 := Get_Main_describeEntryMap()
		__callback_arg_28 := entry_2_1
		_unused81_17_26 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "original after updates"), "5:alpha", gopurs_runtime.Apply(__callback_fn_27, __callback_arg_28).StrVal()), gopurs_runtime.Value{})
		_ = _unused81_17_26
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
		_unused94_20_33 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "retained original"), "5:alpha", gopurs_runtime.Apply(__callback_fn_34, __callback_arg_35).StrVal()), gopurs_runtime.Value{})
		_ = _unused94_20_33
		__callback_fn_36 := Get_Main_describeEntryMap()
		__callback_arg_37 := countAgain_19_31
		return gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "retained count update"), "-7:alpha", gopurs_runtime.Apply(__callback_fn_36, __callback_arg_37).StrVal()), gopurs_runtime.Value{})
	})
}

func Call_Main_makeEntry(count_0 int64, label_1 string) GRec_Main_3554445535 {
	return GRec_Main_3554445535{count_0, label_1}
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
		return BoxRec_Main_3554445535(Call_Main_makeEntry(int64(9), "created"))
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("count", "label")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1953100407_1386611502(in *Constructor_Data_Show_Show[[]string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "count" && recordProjection_keys.K1 == "label") {
			clone.P_count = recordProjection_value0.IntVal
			clone.P_label = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_count = gopurs_runtime.RecordGet(orig, "count").IntVal
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	return clone
}

func BoxRec_Main_261802157(orig GRec_Main_261802157) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_flag), gopurs_runtime.Float(orig.P_number))
}

func BoxRec_Main_3234768449(orig GRec_Main_3234768449) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, BoxRec_Main_3554445535(orig.P_child), gopurs_runtime.IntArray(orig.P_values))
}

func BoxRec_Main_3554445535(orig GRec_Main_3554445535) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label))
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

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("flag", "number")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("child", "values")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("count", "label")
