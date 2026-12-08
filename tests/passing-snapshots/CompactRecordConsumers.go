package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3554445535 = struct {
	P_count int64
	P_label string
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatArray()
}

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

func Get_Main_bind__3476489252() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind__3476489252)
}

func Get_Main_bind__3855746039() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind__3855746039)
}

func Get_Main_bind__3572808551() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind__3572808551)
}

var cache_Main_pure1 gopurs_runtime.Value
var once_Main_pure1 sync.Once

func Get_Main_pure1() gopurs_runtime.Value {
	once_Main_pure1.Do(func() {
		cache_Main_pure1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure1
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

func Get_Main_append1() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

var cache_Main_bind2 gopurs_runtime.Value
var once_Main_bind2 sync.Once

func Get_Main_bind2() gopurs_runtime.Value {
	once_Main_bind2.Do(func() {
		cache_Main_bind2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind2
}

var cache_Main_discard1 gopurs_runtime.Value
var once_Main_discard1 sync.Once

func Get_Main_discard1() gopurs_runtime.Value {
	once_Main_discard1.Do(func() {
		cache_Main_discard1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard1
}

var cache_Main_bind3 gopurs_runtime.Value
var once_Main_bind3 sync.Once

func Get_Main_bind3() gopurs_runtime.Value {
	once_Main_bind3.Do(func() {
		cache_Main_bind3 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind3
}

var cache_Main_bind4 gopurs_runtime.Value
var once_Main_bind4 sync.Once

func Get_Main_bind4() gopurs_runtime.Value {
	once_Main_bind4.Do(func() {
		cache_Main_bind4 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind4
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main_showArray
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__921217196()
}

var cache_Main_show gopurs_runtime.Value
var once_Main_show sync.Once

func Get_Main_show() gopurs_runtime.Value {
	once_Main_show.Do(func() {
		cache_Main_show = gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())
	})
	return cache_Main_show
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__1066131861()
}

var cache_Main_bind5 gopurs_runtime.Value
var once_Main_bind5 sync.Once

func Get_Main_bind5() gopurs_runtime.Value {
	once_Main_bind5.Do(func() {
		cache_Main_bind5 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind5
}

var cache_Main_bind6 gopurs_runtime.Value
var once_Main_bind6 sync.Once

func Get_Main_bind6() gopurs_runtime.Value {
	once_Main_bind6.Do(func() {
		cache_Main_bind6 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind6
}

func Get_Main_show1() gopurs_runtime.Value {
	return Get_Data_Show_showIntImpl()
}

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(a_0_box.IntVal))
	})
}

var cache_Main_bind7 gopurs_runtime.Value
var once_Main_bind7 sync.Once

func Get_Main_bind7() gopurs_runtime.Value {
	once_Main_bind7.Do(func() {
		cache_Main_bind7 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind7
}

var cache_Main_bind8 gopurs_runtime.Value
var once_Main_bind8 sync.Once

func Get_Main_bind8() gopurs_runtime.Value {
	once_Main_bind8.Do(func() {
		cache_Main_bind8 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind8
}

var cache_Main_show2 gopurs_runtime.Value
var once_Main_show2 sync.Once

func Get_Main_show2() gopurs_runtime.Value {
	once_Main_show2.Do(func() {
		cache_Main_show2 = gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())
	})
	return cache_Main_show2
}

var cache_Main_show3 gopurs_runtime.Value
var once_Main_show3 sync.Once

func Get_Main_show3() gopurs_runtime.Value {
	once_Main_show3.Do(func() {
		cache_Main_show3 = Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())).V0
	})
	return cache_Main_show3
}

func Get_Main_show4() gopurs_runtime.Value {
	return Get_Data_Show_showNumberImpl()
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

func Get_Main_inspectProduced__1003637247() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_inspectProduced__1003637247)
}

func Get_Main_inspectProduced__1784222911() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_inspectProduced__1784222911)
}

func Get_Main_inspectProduced__1824334758() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_inspectProduced__1824334758)
}

func Get_Main_inspectProduced__2901793856() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_inspectProduced__2901793856)
}

func Get_Main_inspectProduced__354691939() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_inspectProduced__354691939)
}

func Get_Main_inspectProduced__3949581232() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_inspectProduced__3949581232)
}

//go:noinline
func Get_Main_checkEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		trace_0_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StringArray([]string{}))
		consumerRef_1_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(entry_1 gopurs_runtime.Value) gopurs_runtime.Value {
			refMod_ref_2 := trace_0_0
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_2 := gopurs_runtime.AsEffectRef(refMod_ref_2)
				refMod_st_2.Mu.Lock()
				refMod_cur_2 := refMod_st_2.Val
				__callback_fn_3 := Get_Main_describeEntryMap()
				_ = __callback_fn_3
				__callback_arg_4 := entry_1
				_ = __callback_arg_4
				refMod_st_2.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_2, gopurs_runtime.StringArray([]string{gopurs_runtime.ConcatString("consume:", gopurs_runtime.Apply(__callback_fn_3, __callback_arg_4).StrVal())}))
				refMod_val_2 := gopurs_runtime.Value{}
				refMod_st_2.Mu.Unlock()
				return refMod_val_2
			})
		}), func(entry_1 GRec_Main_3554445535) gopurs_runtime.Value {
			refMod_ref_5 := trace_0_0
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_5 := gopurs_runtime.AsEffectRef(refMod_ref_5)
				refMod_st_5.Mu.Lock()
				refMod_cur_5 := refMod_st_5.Val
				__callback_fn_6 := Get_Main_describeEntryMap()
				_ = __callback_fn_6
				__callback_arg_7 := entry_1
				_ = __callback_arg_7
				refMod_st_5.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_5, gopurs_runtime.StringArray([]string{gopurs_runtime.ConcatString("consume:", func(__native_callback func(struct {
					P_count int64
					P_label string
				}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_7)
					}
					return gopurs_runtime.Apply(__callback_fn_6, BoxRec_Main_3554445535(__callback_arg_7))
				}(gopurs_runtime.FunctionData[func(struct {
					P_count int64
					P_label string
				}) gopurs_runtime.Value](__callback_fn_6)).StrVal())}))
				refMod_val_5 := gopurs_runtime.Value{}
				refMod_st_5.Mu.Unlock()
				return refMod_val_5
			})
		}))
		refRd_st_9 := gopurs_runtime.AsEffectRef(consumerRef_1_1)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		consume_2_8 := refRd_val_9
		refMod_ref_11 := trace_0_0
		refMod_st_11 := gopurs_runtime.AsEffectRef(refMod_ref_11)
		refMod_st_11.Mu.Lock()
		refMod_cur_11 := refMod_st_11.Val
		refMod_st_11.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_11, gopurs_runtime.StringArray([]string{"before"}))
		refMod_val_11 := gopurs_runtime.Value{}
		_ = refMod_val_11
		refMod_st_11.Mu.Unlock()
		entry_4_12 := gopurs_runtime.Apply(Call_Main_produceEntry(trace_0_0), gopurs_runtime.Value{})
		__callback_fn_14 := consume_2_8
		__callback_arg_15 := entry_4_12
		_dollar___unused_5_13 := gopurs_runtime.Apply2(__callback_fn_14, __callback_arg_15, gopurs_runtime.Value{})
		_ = _dollar___unused_5_13
		refMod_ref_17 := trace_0_0
		refMod_st_17 := gopurs_runtime.AsEffectRef(refMod_ref_17)
		refMod_st_17.Mu.Lock()
		refMod_cur_17 := refMod_st_17.Val
		refMod_st_17.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_17, gopurs_runtime.StringArray([]string{"after"}))
		refMod_val_17 := gopurs_runtime.Value{}
		_ = refMod_val_17
		refMod_st_17.Mu.Unlock()
		refRd_st_19 := gopurs_runtime.AsEffectRef(trace_0_0)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		actual_7_18 := refRd_val_19
		_dollar___unused_8_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1268761764(Rebox_Main_1386611502_1953100407(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), "", struct {
			P_actual   []string
			P_expected []string
		}{gopurs_runtime.BorrowStringArray(actual_7_18), []string{"before", "produce", "consume:9:created", "after"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_20
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("effect order: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), actual_7_18).StrVal())), gopurs_runtime.Value{})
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
		__local_var_2_2 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		__callback_fn_4 := Get_Main_compactKeys()
		__callback_arg_5 := __local_var_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_check("payload compact keys", "values|child", gopurs_runtime.Apply(__callback_fn_4, __callback_arg_5).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_6 := gopurs_runtime.Apply(Call_Main_check("nested count access", "2", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "count").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_6
		_dollar___unused_5_7 := gopurs_runtime.Apply(Call_Main_check("nested label access", "nested", gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(payload_0_0, "child"), "label").StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		_dollar___unused_6_8 := gopurs_runtime.Apply(Call_Main_check("array access", "[-3,0,7]", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.RecordGet(payload_0_0, "values")).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_6_8
		__callback_fn_10 := Get_Main_describePayloadMap()
		__callback_arg_11 := payload_0_0
		_dollar___unused_7_9 := gopurs_runtime.Apply(Call_Main_check("payload FFI map", "2:nested:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_10, __callback_arg_11).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_7_9
		__local_var_8_12 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		__callback_fn_14 := Get_Main_describePayloadMap()
		__callback_arg_15 := __local_var_8_12
		_dollar___unused_9_13 := gopurs_runtime.Apply(Call_Main_check("compact payload FFI map", "2:nested:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_14, __callback_arg_15).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_9_13
		__callback_fn_17 := Get_Main_describePayloadMap()
		__callback_arg_18 := gopurs_runtime.RecordUpdate1(payload_0_0, "values", gopurs_runtime.IntArray([]int64{}))
		_dollar___unused_10_16 := gopurs_runtime.Apply(Call_Main_check("empty array update", "2:nested:[]", gopurs_runtime.Apply(__callback_fn_17, __callback_arg_18).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_10_16
		__callback_fn_20 := Get_Main_describePayloadMap()
		__callback_arg_21 := gopurs_runtime.RecordUpdate1(payload_0_0, "child", BoxRec_Main_3554445535(GRec_Main_3554445535{int64(9), "replacement"}))
		_dollar___unused_11_19 := gopurs_runtime.Apply(Call_Main_check("child update", "9:replacement:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_20, __callback_arg_21).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_11_19
		__callback_fn_23 := Get_Main_describePayloadMap()
		__callback_arg_24 := gopurs_runtime.RecordUpdate1(payload_0_0, "child", gopurs_runtime.RecordUpdate1(gopurs_runtime.RecordGet(payload_0_0, "child"), "label", gopurs_runtime.StrWithCodeUnits("updated", 7)))
		_dollar___unused_12_22 := gopurs_runtime.Apply(Call_Main_check("nested field update", "2:updated:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_23, __callback_arg_24).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_12_22
		__callback_fn_26 := Get_Main_describePayloadMap()
		__callback_arg_27 := payload_0_0
		_dollar___unused_13_25 := gopurs_runtime.Apply(Call_Main_check("payload after updates", "2:nested:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_26, __callback_arg_27).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_13_25
		refRd_st_29 := gopurs_runtime.AsEffectRef(retained_1_1)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		originalAgain_14_28 := refRd_val_29
		__callback_fn_30 := Get_Main_describePayloadMap()
		__callback_arg_31 := originalAgain_14_28
		return gopurs_runtime.Apply(Call_Main_check("retained payload", "2:nested:[-3 0 7]", gopurs_runtime.Apply(__callback_fn_30, __callback_arg_31).StrVal()), gopurs_runtime.Value{})
	})
}

func Get_Main_checkScalars() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		scalars_0_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		_ = scalars_0_0
		__local_var_1_1 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		__callback_fn_3 := Get_Main_compactKeys()
		__callback_arg_4 := __local_var_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_check("scalar compact keys", "number|flag", gopurs_runtime.Apply(__callback_fn_3, __callback_arg_4).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		var __t6 string
		{
			if (gopurs_runtime.RecordGet(scalars_0_0, "flag").IntVal) != (0) {
				__t6 = "true"
				goto end_branch_6
			}
		}
		{
			__t6 = "false"
		}
	end_branch_6:
		_dollar___unused_3_5 := gopurs_runtime.Apply(Call_Main_check("boolean access", "true", __t6), gopurs_runtime.Value{})
		_ = _dollar___unused_3_5
		_dollar___unused_4_7 := gopurs_runtime.Apply(Call_Main_check("number access", "-1.25", Data_Show_ShowNumberImpl(gopurs_runtime.RecordGet(scalars_0_0, "number").FloatVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_4_7
		__callback_fn_9 := Get_Main_describeScalarsMap()
		__callback_arg_10 := scalars_0_0
		_dollar___unused_5_8 := gopurs_runtime.Apply(Call_Main_check("scalar FFI map", "true:-1.25", gopurs_runtime.Apply(__callback_fn_9, __callback_arg_10).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_5_8
		__local_var_6_11 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		__callback_fn_13 := Get_Main_describeScalarsMap()
		__callback_arg_14 := __local_var_6_11
		_dollar___unused_7_12 := gopurs_runtime.Apply(Call_Main_check("compact scalar FFI map", "true:-1.25", gopurs_runtime.Apply(__callback_fn_13, __callback_arg_14).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_7_12
		__callback_fn_16 := Get_Main_describeScalarsMap()
		__callback_arg_17 := gopurs_runtime.RecordUpdate2(scalars_0_0, "flag", gopurs_runtime.Bool(false), "number", gopurs_runtime.Float(2.5))
		_dollar___unused_8_15 := gopurs_runtime.Apply(Call_Main_check("scalar updates", "false:2.5", gopurs_runtime.Apply(__callback_fn_16, __callback_arg_17).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_8_15
		__callback_fn_18 := Get_Main_describeScalarsMap()
		__callback_arg_19 := scalars_0_0
		return gopurs_runtime.Apply(Call_Main_check("retained scalars", "true:-1.25", gopurs_runtime.Apply(__callback_fn_18, __callback_arg_19).StrVal()), gopurs_runtime.Value{})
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

func Exec_Main_bind__3476489252(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) string {
	__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{}).StrVal()
}

func Call_Main_bind__3476489252(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind__3855746039(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) string {
	__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{}).StrVal()
}

func Call_Main_bind__3855746039(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind__3572808551(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) string {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{}).StrVal()
}

func Call_Main_bind__3572808551(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Call_Main_negate(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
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

func Exec_Main_inspectProduced__1003637247(inspect_unused_0 gopurs_runtime.Value, produce_unused_1 gopurs_runtime.Value) string {
	__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_describePayloadMap()
	__callback_arg_2 := __local_var_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__1003637247(inspect_unused_0 gopurs_runtime.Value, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_describePayloadMap()
		__callback_arg_2 := __local_var_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

func Exec_Main_inspectProduced__1784222911(inspect_unused_0 gopurs_runtime.Value, produce_unused_1 gopurs_runtime.Value) string {
	__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_describeScalarsMap()
	__callback_arg_2 := __local_var_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__1784222911(inspect_unused_0 gopurs_runtime.Value, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_describeScalarsMap()
		__callback_arg_2 := __local_var_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

func Exec_Main_inspectProduced__1824334758(inspect_unused_0 gopurs_runtime.Value, produce_1 gopurs_runtime.Value) string {
	__local_var_2_0 := gopurs_runtime.Apply(produce_1, gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_describeEntryMap()
	__callback_arg_2 := __local_var_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__1824334758(inspect_unused_0 gopurs_runtime.Value, produce_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(produce_1, gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_describeEntryMap()
		__callback_arg_2 := __local_var_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

func Exec_Main_inspectProduced__2901793856(inspect_unused_0 gopurs_runtime.Value, produce_1 gopurs_runtime.Value) string {
	__local_var_2_0 := gopurs_runtime.Apply(produce_1, gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_compactKeys()
	__callback_arg_2 := __local_var_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__2901793856(inspect_unused_0 gopurs_runtime.Value, produce_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(produce_1, gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_compactKeys()
		__callback_arg_2 := __local_var_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

func Exec_Main_inspectProduced__354691939(inspect_unused_0 gopurs_runtime.Value, produce_unused_1 gopurs_runtime.Value) string {
	__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_compactKeys()
	__callback_arg_2 := __local_var_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__354691939(inspect_unused_0 gopurs_runtime.Value, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactPayload(), gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_compactKeys()
		__callback_arg_2 := __local_var_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

func Exec_Main_inspectProduced__3949581232(inspect_unused_0 gopurs_runtime.Value, produce_unused_1 gopurs_runtime.Value) string {
	__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
	__callback_fn_1 := Get_Main_compactKeys()
	__callback_arg_2 := __local_var_2_0
	return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2).StrVal()
}

func Call_Main_inspectProduced__3949581232(inspect_unused_0 gopurs_runtime.Value, produce_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(Get_Main_compactScalars(), gopurs_runtime.Value{})
		__callback_fn_1 := Get_Main_compactKeys()
		__callback_arg_2 := __local_var_2_0
		return gopurs_runtime.Apply(__callback_fn_1, __callback_arg_2)
	})
}

func Call_Main_check(label_0 string, expected_1 string, actual_2 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_3_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", struct {
			P_actual   string
			P_expected string
		}{actual_2, expected_1}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_0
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
		__local_var_5_6 := gopurs_runtime.Apply2(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0), gopurs_runtime.Value{})
		__callback_fn_7 := Get_Main_compactKeys()
		__callback_arg_8 := __local_var_5_6
		actualKeys_5_5 := gopurs_runtime.Apply(__callback_fn_7, __callback_arg_8)
		_ = actualKeys_5_5
		var __t10 string
		{
			if reverse_0 {
				__t10 = "label|count"
				goto end_branch_10
			}
		}
		{
			__t10 = "count|label"
		}
	end_branch_10:
		_dollar___unused_6_9 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "compact keys"), __t10, actualKeys_5_5.StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_6_9
		_dollar___unused_7_11 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "count access"), "5", Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(entry_2_1, "count").IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_11
		_dollar___unused_8_12 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "label access"), "alpha", gopurs_runtime.RecordGet(entry_2_1, "label").StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_8_12
		__callback_fn_14 := Get_Main_describeEntryMap()
		__callback_arg_15 := entry_2_1
		_dollar___unused_9_13 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "FFI map"), "5:alpha", gopurs_runtime.Apply(__callback_fn_14, __callback_arg_15).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_9_13
		__local_var_10_17 := gopurs_runtime.Apply2(Get_Main_compactEntry(), gopurs_runtime.Bool(reverse_0), gopurs_runtime.Value{})
		__callback_fn_18 := Get_Main_describeEntryMap()
		__callback_arg_19 := __local_var_10_17
		directMap_10_16 := gopurs_runtime.Apply(__callback_fn_18, __callback_arg_19)
		_dollar___unused_11_20 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "compact FFI map"), "5:alpha", directMap_10_16.StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_11_20
		changedCount_12_21 := gopurs_runtime.RecordUpdate1(entry_2_1, "count", gopurs_runtime.Int(int64(-7)))
		savedCount_13_22 := gopurs_runtime.NewEffectRef(changedCount_12_21)
		__callback_fn_24 := Get_Main_describeEntryMap()
		__callback_arg_25 := changedCount_12_21
		_dollar___unused_14_23 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "count update"), "-7:alpha", gopurs_runtime.Apply(__callback_fn_24, __callback_arg_25).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_14_23
		__callback_fn_27 := Get_Main_describeEntryMap()
		__callback_arg_28 := gopurs_runtime.RecordUpdate1(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("beta", 4))
		_dollar___unused_15_26 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "label update"), "5:beta", gopurs_runtime.Apply(__callback_fn_27, __callback_arg_28).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_15_26
		__callback_fn_30 := Get_Main_describeEntryMap()
		__callback_arg_31 := gopurs_runtime.RecordUpdate2(entry_2_1, "label", gopurs_runtime.StrWithCodeUnits("", 0), "count", gopurs_runtime.Int(int64(0)))
		_dollar___unused_16_29 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "both updates"), "0:", gopurs_runtime.Apply(__callback_fn_30, __callback_arg_31).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_16_29
		__callback_fn_33 := Get_Main_describeEntryMap()
		__callback_arg_34 := entry_2_1
		_dollar___unused_17_32 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "original after updates"), "5:alpha", gopurs_runtime.Apply(__callback_fn_33, __callback_arg_34).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_17_32
		refRd_st_36 := gopurs_runtime.AsEffectRef(retained_3_2)
		refRd_st_36.Mu.Lock()
		refRd_val_36 := refRd_st_36.Val
		refRd_st_36.Mu.Unlock()
		originalAgain_18_35 := refRd_val_36
		refRd_st_38 := gopurs_runtime.AsEffectRef(savedCount_13_22)
		refRd_st_38.Mu.Lock()
		refRd_val_38 := refRd_st_38.Val
		refRd_st_38.Mu.Unlock()
		countAgain_19_37 := refRd_val_38
		__callback_fn_40 := Get_Main_describeEntryMap()
		__callback_arg_41 := originalAgain_18_35
		_dollar___unused_20_39 := gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "retained original"), "5:alpha", gopurs_runtime.Apply(__callback_fn_40, __callback_arg_41).StrVal()), gopurs_runtime.Value{})
		_ = _dollar___unused_20_39
		__callback_fn_42 := Get_Main_describeEntryMap()
		__callback_arg_43 := countAgain_19_37
		return gopurs_runtime.Apply(Call_Main_check(gopurs_runtime.ConcatString(prefix_4_3, "retained count update"), "-7:alpha", gopurs_runtime.Apply(__callback_fn_42, __callback_arg_43).StrVal()), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1953100407(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_1953100407_1386611502(in *Constructor_Data_Show_Show[[]string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func BoxRec_Main_3554445535(orig GRec_Main_3554445535) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Str(orig.P_label))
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

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("count", "label")
