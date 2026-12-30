package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1189197899 = struct {
	P_index int64
	P_value int64
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("value", 5)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("index", 5)
		})}))}
	})
	return cache_Main__dollar_dict_2
}

func Get_Main_track() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(calls_0_box gopurs_runtime.Value, marker_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_track(calls_0_box, marker_1_box.IntVal, value_2_box.IntVal))
	})
}

func Get_Main_run() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(calls_0_box gopurs_runtime.Value, values_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_0_box, gopurs_runtime.UnboxIntArray(values_1_box))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}()
	})
}

func Get_Main_partial() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(calls_0_box gopurs_runtime.Value, offset_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_partial(calls_0_box, offset_1_box.IntVal)
	})
}

func Get_Main_staged() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(calls_0_box gopurs_runtime.Value, values_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_staged(calls_0_box, gopurs_runtime.UnboxIntArray(values_1_box))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}()
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		calls_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		__local_var_2_1 := Call_Main_run(calls_1_0, []int64{int64(3), int64(7)})
		_ = __local_var_2_1
		var __local_var_3_2 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_0())
		_ = __local_var_3_2
		var __t4 string
		if !(__local_var_2_1.V2) {
			__t4 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_2_1.V0), ")")
		} else {
			__t4 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_3_2.V0, __local_var_2_1.V1).StrVal(), ")")
		}
		message_4_3 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(3)}, struct {
			P_index int64
			P_value int64
		}{int64(1), int64(7)}}, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t4)
		_ = message_4_3
		var __local_var_5_5 *Constructor_Data_Eq_Eq[[]struct {
			P_index int64
			P_value int64
		}] = Rebox_Main_3790796878_526969228(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
		_ = __local_var_5_5
		var __t7 bool
		{
			if !(__local_var_2_1.V2) {
				__t7 = false
				goto end_branch_7
			}
		}
		__t7 = Call_Main___gopurs_cold_branch_0(__local_var_2_1, __local_var_5_5)
	end_branch_7:
		result_6_6 := __t7
		_ = result_6_6
		__local_var_7_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_3))
		_ = __local_var_7_8
		var __t11 gopurs_runtime.Value
		if (result_6_6) != (true) {
			__t11 = gopurs_runtime.Apply(__local_var_7_8, gopurs_runtime.Value{})
		} else {
			__t11 = Get_Data_Unit_unit()
		}
		_unused21_8_10 := __t11
		_ = _unused21_8_10
		__ffi_effect_arg_13 := message_4_3
		__ffi_effect_arg_14 := result_6_6
		_unused13_8_9 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_14)
		_ = _unused13_8_9
		refRd_st_16 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		actual_9_15 := refRd_val_16
		message_10_17 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(0), int64(1)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_9_15).StrVal())
		arrayEq_arg_19 := actual_9_15
		_ = arrayEq_arg_19
		arrayEq_arg_20 := []int64{int64(0), int64(1)}
		_ = arrayEq_arg_20
		result_11_18 := func() bool {
			arrayEq_leftValue := arrayEq_arg_19
			arrayEq_rightValue := arrayEq_arg_20
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_11_18
		__local_var_12_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_17))
		_ = __local_var_12_21
		var __t24 gopurs_runtime.Value
		if (result_11_18) != (true) {
			__t24 = gopurs_runtime.Apply(__local_var_12_21, gopurs_runtime.Value{})
		} else {
			__t24 = Get_Data_Unit_unit()
		}
		_unused21_13_23 := __t24
		_ = _unused21_13_23
		__ffi_effect_arg_26 := message_10_17
		__ffi_effect_arg_27 := result_11_18
		_unused23_13_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		_ = _unused23_13_22
		refWr_st_29 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_29.Mu.Lock()
		refWr_st_29.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_29.Mu.Unlock()
		__local_var_15_30 := Call_Main_run(calls_1_0, []int64{int64(-1), int64(8), int64(-2)})
		_ = __local_var_15_30
		var __local_var_16_31 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_2())
		_ = __local_var_16_31
		var __t33 string
		if !(__local_var_15_30.V2) {
			__t33 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_15_30.V0), ")")
		} else {
			__t33 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_16_31.V0, __local_var_15_30.V1).StrVal(), ")")
		}
		message_17_32 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl("0"), ")\x0aActual:   ", __t33)
		result_18_34 := (!(__local_var_15_30.V2)) && ((__local_var_15_30.V0) == ("0"))
		_ = result_18_34
		__local_var_19_35 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_32))
		_ = __local_var_19_35
		var __t38 gopurs_runtime.Value
		if (result_18_34) != (true) {
			__t38 = gopurs_runtime.Apply(__local_var_19_35, gopurs_runtime.Value{})
		} else {
			__t38 = Get_Data_Unit_unit()
		}
		_unused21_20_37 := __t38
		_ = _unused21_20_37
		__ffi_effect_arg_40 := message_17_32
		__ffi_effect_arg_41 := result_18_34
		_unused37_20_36 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_40, __ffi_effect_arg_41)
		_ = _unused37_20_36
		refRd_st_43 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		actual_21_42 := refRd_val_43
		message_22_44 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(0), int64(1), int64(2)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_21_42).StrVal())
		arrayEq_arg_46 := actual_21_42
		_ = arrayEq_arg_46
		arrayEq_arg_47 := []int64{int64(0), int64(1), int64(2)}
		_ = arrayEq_arg_47
		result_23_45 := func() bool {
			arrayEq_leftValue := arrayEq_arg_46
			arrayEq_rightValue := arrayEq_arg_47
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_23_45
		__local_var_24_48 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_44))
		_ = __local_var_24_48
		var __t51 gopurs_runtime.Value
		if (result_23_45) != (true) {
			__t51 = gopurs_runtime.Apply(__local_var_24_48, gopurs_runtime.Value{})
		} else {
			__t51 = Get_Data_Unit_unit()
		}
		_unused21_25_50 := __t51
		_ = _unused21_25_50
		__ffi_effect_arg_53 := message_22_44
		__ffi_effect_arg_54 := result_23_45
		_unused47_25_49 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_53, __ffi_effect_arg_54)
		_ = _unused47_25_49
		refWr_st_56 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_56.Mu.Lock()
		refWr_st_56.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_56.Mu.Unlock()
		__local_var_27_57 := Call_Main_run(calls_1_0, []int64{})
		_ = __local_var_27_57
		var __local_var_28_58 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_3())
		_ = __local_var_28_58
		var __t60 string
		if !(__local_var_27_57.V2) {
			__t60 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_27_57.V0), ")")
		} else {
			__t60 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_28_58.V0, __local_var_27_57.V1).StrVal(), ")")
		}
		message_29_59 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_index int64
			P_value int64
		}{}, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t60)
		_ = message_29_59
		var __local_var_30_61 *Constructor_Data_Eq_Eq[[]struct {
			P_index int64
			P_value int64
		}] = Rebox_Main_3790796878_526969228(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
		_ = __local_var_30_61
		var __t63 bool
		{
			if !(__local_var_27_57.V2) {
				__t63 = false
				goto end_branch_63
			}
		}
		__t63 = Call_Main___gopurs_cold_branch_1(__local_var_27_57, __local_var_30_61)
	end_branch_63:
		result_31_62 := __t63
		_ = result_31_62
		__local_var_32_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_59))
		_ = __local_var_32_64
		var __t67 gopurs_runtime.Value
		if (result_31_62) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_32_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_unused21_33_66 := __t67
		_ = _unused21_33_66
		__ffi_effect_arg_69 := message_29_59
		__ffi_effect_arg_70 := result_31_62
		_unused62_33_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _unused62_33_65
		refRd_st_72 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_72.Mu.Lock()
		refRd_val_72 := refRd_st_72.Val
		refRd_st_72.Mu.Unlock()
		actual_34_71 := refRd_val_72
		message_35_73 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_34_71).StrVal())
		arrayEq_arg_75 := actual_34_71
		_ = arrayEq_arg_75
		arrayEq_arg_76 := []int64{}
		_ = arrayEq_arg_76
		result_36_74 := func() bool {
			arrayEq_leftValue := arrayEq_arg_75
			arrayEq_rightValue := arrayEq_arg_76
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_36_74
		__local_var_37_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_73))
		_ = __local_var_37_77
		var __t80 gopurs_runtime.Value
		if (result_36_74) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_37_77, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_unused21_38_79 := __t80
		_ = _unused21_38_79
		__ffi_effect_arg_82 := message_35_73
		__ffi_effect_arg_83 := result_36_74
		_unused72_38_78 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_82, __ffi_effect_arg_83)
		_ = _unused72_38_78
		held_39_84 := gopurs_runtime.NewEffectRef(Call_Main_partial(calls_1_0, int64(10)))
		_ = held_39_84
		refRd_st_86 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_86.Mu.Lock()
		refRd_val_86 := refRd_st_86.Val
		refRd_st_86.Mu.Unlock()
		actual_40_85 := refRd_val_86
		message_41_87 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(100)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_40_85).StrVal())
		arrayEq_arg_89 := actual_40_85
		_ = arrayEq_arg_89
		arrayEq_arg_90 := []int64{int64(100)}
		_ = arrayEq_arg_90
		result_42_88 := func() bool {
			arrayEq_leftValue := arrayEq_arg_89
			arrayEq_rightValue := arrayEq_arg_90
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_42_88
		__local_var_43_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_87))
		_ = __local_var_43_91
		var __t94 gopurs_runtime.Value
		if (result_42_88) != (true) {
			__t94 = gopurs_runtime.Apply(__local_var_43_91, gopurs_runtime.Value{})
		} else {
			__t94 = Get_Data_Unit_unit()
		}
		_unused21_44_93 := __t94
		_ = _unused21_44_93
		__ffi_effect_arg_96 := message_41_87
		__ffi_effect_arg_97 := result_42_88
		_unused86_44_92 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_96, __ffi_effect_arg_97)
		_ = _unused86_44_92
		refRd_st_99 := gopurs_runtime.AsEffectRef(held_39_84)
		refRd_st_99.Mu.Lock()
		refRd_val_99 := refRd_st_99.Val
		refRd_st_99.Mu.Unlock()
		callback_45_98 := refRd_val_99
		__local_var_46_100 := gopurs_runtime.Apply(callback_45_98, gopurs_runtime.IntArray([]int64{int64(3)}))
		_ = __local_var_46_100
		var __local_var_47_101 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_5())
		_ = __local_var_47_101
		var __t103 string
		{
			if __local_var_46_100.Type == 9 && __local_var_46_100.IntVal == 3711209382 {
				__t103 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_46_100.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_103
			}
		}
		{
			if __local_var_46_100.Type == 9 && __local_var_46_100.IntVal == 2465973597 {
				__t103 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_47_101.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_46_100.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_103
			}
		}
		{
			__t103 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_103:
		message_48_102 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(13)}}, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t103)
		_ = message_48_102
		var __local_var_49_104 *Constructor_Data_Eq_Eq[[]struct {
			P_index int64
			P_value int64
		}] = Rebox_Main_3790796878_526969228(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
		_ = __local_var_49_104
		var __t106 bool
		{
			if __local_var_46_100.Type == 9 && __local_var_46_100.IntVal == 3711209382 {
				__t106 = false
				goto end_branch_106
			}
		}
		__t106 = Call_Main___gopurs_cold_branch_2(__local_var_46_100, __local_var_49_104)
	end_branch_106:
		result_50_105 := __t106
		_ = result_50_105
		__local_var_51_107 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_102))
		_ = __local_var_51_107
		var __t110 gopurs_runtime.Value
		if (result_50_105) != (true) {
			__t110 = gopurs_runtime.Apply(__local_var_51_107, gopurs_runtime.Value{})
		} else {
			__t110 = Get_Data_Unit_unit()
		}
		_unused21_52_109 := __t110
		_ = _unused21_52_109
		__ffi_effect_arg_112 := message_48_102
		__ffi_effect_arg_113 := result_50_105
		_unused99_52_108 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_112, __ffi_effect_arg_113)
		_ = _unused99_52_108
		__local_var_53_114 := gopurs_runtime.Apply(callback_45_98, gopurs_runtime.IntArray([]int64{int64(7)}))
		_ = __local_var_53_114
		var __local_var_54_115 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_7())
		_ = __local_var_54_115
		var __t117 string
		{
			if __local_var_53_114.Type == 9 && __local_var_53_114.IntVal == 3711209382 {
				__t117 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_53_114.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_117
			}
		}
		{
			if __local_var_53_114.Type == 9 && __local_var_53_114.IntVal == 2465973597 {
				__t117 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_54_115.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_53_114.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_117
			}
		}
		{
			__t117 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_117:
		message_55_116 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(17)}}, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t117)
		_ = message_55_116
		var __local_var_56_118 *Constructor_Data_Eq_Eq[[]struct {
			P_index int64
			P_value int64
		}] = Rebox_Main_3790796878_526969228(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_8()))
		_ = __local_var_56_118
		var __t120 bool
		{
			if __local_var_53_114.Type == 9 && __local_var_53_114.IntVal == 3711209382 {
				__t120 = false
				goto end_branch_120
			}
		}
		__t120 = Call_Main___gopurs_cold_branch_3(__local_var_53_114, __local_var_56_118)
	end_branch_120:
		result_57_119 := __t120
		_ = result_57_119
		__local_var_58_121 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_55_116))
		_ = __local_var_58_121
		var __t124 gopurs_runtime.Value
		if (result_57_119) != (true) {
			__t124 = gopurs_runtime.Apply(__local_var_58_121, gopurs_runtime.Value{})
		} else {
			__t124 = Get_Data_Unit_unit()
		}
		_unused21_59_123 := __t124
		_ = _unused21_59_123
		__ffi_effect_arg_126 := message_55_116
		__ffi_effect_arg_127 := result_57_119
		_unused108_59_122 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_126, __ffi_effect_arg_127)
		_ = _unused108_59_122
		refRd_st_129 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_129.Mu.Lock()
		refRd_val_129 := refRd_st_129.Val
		refRd_st_129.Mu.Unlock()
		actual_60_128 := refRd_val_129
		message_61_130 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(100)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_60_128).StrVal())
		arrayEq_arg_132 := actual_60_128
		_ = arrayEq_arg_132
		arrayEq_arg_133 := []int64{int64(100)}
		_ = arrayEq_arg_133
		result_62_131 := func() bool {
			arrayEq_leftValue := arrayEq_arg_132
			arrayEq_rightValue := arrayEq_arg_133
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_62_131
		__local_var_63_134 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_130))
		_ = __local_var_63_134
		var __t137 gopurs_runtime.Value
		if (result_62_131) != (true) {
			__t137 = gopurs_runtime.Apply(__local_var_63_134, gopurs_runtime.Value{})
		} else {
			__t137 = Get_Data_Unit_unit()
		}
		_unused21_64_136 := __t137
		_ = _unused21_64_136
		__ffi_effect_arg_139 := message_61_130
		__ffi_effect_arg_140 := result_62_131
		_unused118_64_135 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_139, __ffi_effect_arg_140)
		_ = _unused118_64_135
		refWr_st_142 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_142.Mu.Lock()
		refWr_st_142.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_142.Mu.Unlock()
		__local_var_66_143 := Call_Main_staged(calls_1_0, []int64{int64(3), int64(-1), int64(-2)})
		_ = __local_var_66_143
		var __local_var_67_144 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_9())
		_ = __local_var_67_144
		var __t146 string
		if !(__local_var_66_143.V2) {
			__t146 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_66_143.V0), ")")
		} else {
			__t146 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_67_144.V0, __local_var_66_143.V1).StrVal(), ")")
		}
		message_68_145 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl("1"), ")\x0aActual:   ", __t146)
		result_69_147 := (!(__local_var_66_143.V2)) && ((__local_var_66_143.V0) == ("1"))
		_ = result_69_147
		__local_var_70_148 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_68_145))
		_ = __local_var_70_148
		var __t151 gopurs_runtime.Value
		if (result_69_147) != (true) {
			__t151 = gopurs_runtime.Apply(__local_var_70_148, gopurs_runtime.Value{})
		} else {
			__t151 = Get_Data_Unit_unit()
		}
		_unused21_71_150 := __t151
		_ = _unused21_71_150
		__ffi_effect_arg_153 := message_68_145
		__ffi_effect_arg_154 := result_69_147
		_unused132_71_149 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_153, __ffi_effect_arg_154)
		_ = _unused132_71_149
		refRd_st_156 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_156.Mu.Lock()
		refRd_val_156 := refRd_st_156.Val
		refRd_st_156.Mu.Unlock()
		actual_72_155 := refRd_val_156
		message_73_157 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(100), int64(101), int64(102)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_72_155).StrVal())
		arrayEq_arg_159 := actual_72_155
		_ = arrayEq_arg_159
		arrayEq_arg_160 := []int64{int64(100), int64(101), int64(102)}
		_ = arrayEq_arg_160
		result_74_158 := func() bool {
			arrayEq_leftValue := arrayEq_arg_159
			arrayEq_rightValue := arrayEq_arg_160
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_74_158
		__local_var_75_161 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_73_157))
		_ = __local_var_75_161
		var __t164 gopurs_runtime.Value
		if (result_74_158) != (true) {
			__t164 = gopurs_runtime.Apply(__local_var_75_161, gopurs_runtime.Value{})
		} else {
			__t164 = Get_Data_Unit_unit()
		}
		_unused21_76_163 := __t164
		_ = _unused21_76_163
		__ffi_effect_arg_166 := message_73_157
		__ffi_effect_arg_167 := result_74_158
		_unused142_76_162 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_166, __ffi_effect_arg_167)
		_ = _unused142_76_162
		__ffi_effect_arg_169 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_169)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1207132650_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1189197899]{1, gopurs_runtime.Func2(func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_5, "index").IntVal) == (gopurs_runtime.RecordGet(rb_6, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_5, "value").IntVal) == (gopurs_runtime.RecordGet(rb_6, "value").IntVal)))
		})})))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1207132650_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1189197899]{1, gopurs_runtime.Func2(func(ra_30 gopurs_runtime.Value, rb_31 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_30, "index").IntVal) == (gopurs_runtime.RecordGet(rb_31, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_30, "value").IntVal) == (gopurs_runtime.RecordGet(rb_31, "value").IntVal)))
		})})))})
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1207132650_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1189197899]{1, gopurs_runtime.Func2(func(ra_49 gopurs_runtime.Value, rb_50 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_49, "index").IntVal) == (gopurs_runtime.RecordGet(rb_50, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_49, "value").IntVal) == (gopurs_runtime.RecordGet(rb_50, "value").IntVal)))
		})})))})
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_7
}

var cache_Main___cached_dict_8 gopurs_runtime.Value
var once_Main___cached_dict_8 sync.Once

func Get_Main___cached_dict_8() gopurs_runtime.Value {
	once_Main___cached_dict_8.Do(func() {
		cache_Main___cached_dict_8 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1207132650_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1189197899]{1, gopurs_runtime.Func2(func(ra_56 gopurs_runtime.Value, rb_57 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_56, "index").IntVal) == (gopurs_runtime.RecordGet(rb_57, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_56, "value").IntVal) == (gopurs_runtime.RecordGet(rb_57, "value").IntVal)))
		})})))})
	})
	return cache_Main___cached_dict_8
}

var cache_Main___cached_dict_9 gopurs_runtime.Value
var once_Main___cached_dict_9 sync.Once

func Get_Main___cached_dict_9() gopurs_runtime.Value {
	once_Main___cached_dict_9.Do(func() {
		cache_Main___cached_dict_9 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_9
}

func Call_Main_track(calls_0 gopurs_runtime.Value, marker_1 int64, value_2 int64) int64 {
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		concatArr_arg_2 := refMod_cur_1
		concatArr_arg_3 := []int64{marker_1}
		refMod_st_1.Val = gopurs_runtime.IntArray(func() []int64 {
			concatNat_l_4 := gopurs_runtime.BorrowIntArray(concatArr_arg_2)
			concatNat_r_4 := concatArr_arg_3
			if len(concatNat_l_4) == 0 {
				return concatNat_r_4
			}
			if len(concatNat_r_4) == 0 {
				return concatNat_l_4
			}
			concatNat_out_4 := make([]int64, len(concatNat_l_4)+len(concatNat_r_4))
			copy(concatNat_out_4, concatNat_l_4)
			copy(concatNat_out_4[len(concatNat_l_4):], concatNat_r_4)
			return concatNat_out_4
		}())
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return gopurs_runtime.Int(value_2)
	})).IntVal
}

func Call_Main_run(calls_0 gopurs_runtime.Value, values_1 []int64) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	traverseEither_arg_1 := Get_Data_Either_applicativeEither()
	_ = traverseEither_arg_1
	traverseEither_arg_4 := func(i_2 int64, value_3 int64) struct {
		V0 string
		V1 GRec_Main_1189197899
		V2 bool
	} { observed_4_2 := Call_Main_track(calls_0, i_2, value_3); _ = observed_4_2; {
		if (observed_4_2) < (int64(0)) {
			return struct {
				V0 string
				V1 GRec_Main_1189197899
				V2 bool
			}{Data_Show_ShowIntImpl(i_2), GRec_Main_1189197899{}, false}
		}
	}; {
		return struct {
			V0 string
			V1 GRec_Main_1189197899
			V2 bool
		}{"", GRec_Main_1189197899{i_2, observed_4_2}, true}
	} }
	_ = traverseEither_arg_4
	traverseEither_arg_5 := values_1
	_ = traverseEither_arg_5
	return func() struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	} { _v := func() gopurs_runtime.Value {
		traverseEither_values_6 := traverseEither_arg_5
		traverseEither_output_6 := make([]gopurs_runtime.Value, len(traverseEither_values_6))
		traverseEither_firstError_6 := gopurs_runtime.Value{}
		traverseEither_failed_6 := false
		for traverseEither_index_6, traverseEither_value_6 := range traverseEither_values_6 {
			traverseEither_result_6 := traverseEither_arg_4(int64(traverseEither_index_6), traverseEither_value_6)
			if traverseEither_result_6.V2 {
				traverseEither_output_6[traverseEither_index_6] = BoxRec_Main_1189197899(traverseEither_result_6.V1)
			} else {
				if !(traverseEither_result_6.V2) {
					if !(traverseEither_failed_6) {
						traverseEither_firstError_6 = func() gopurs_runtime.Value {
							_v := traverseEither_result_6
							if _v.V2 {
								return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_1189197899(_v.V1)})}
							}
							return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
						}()
						traverseEither_failed_6 = true
					}
				} else {
					panic("Failed pattern match")
				}
			}
		}
		if traverseEither_failed_6 {
			return traverseEither_firstError_6
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_6)}))}
	}(); if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
		return struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		}{V0: "", V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
	}; if _v.UnsafePtr == nil {
		return struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		}{}
	}; return struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0.StrVal(), V1: gopurs_runtime.Value{}, V2: false} }()
}

func Call_Main_partial(calls_0 gopurs_runtime.Value, offset_1 int64) gopurs_runtime.Value {
	captured_2_0 := Call_Main_track(calls_0, int64(100), offset_1)
	traverseEither_arg_2 := Get_Data_Either_applicativeEither()
	_ = traverseEither_arg_2
	traverseEither_arg_3 := func(i_3 int64, value_4 gopurs_runtime.Value) struct {
		V0 string
		V1 GRec_Main_1189197899
		V2 bool
	} { return struct {
		V0 string
		V1 GRec_Main_1189197899
		V2 bool
	}{"", GRec_Main_1189197899{i_3, gopurs_runtime.IntAdd(value_4.IntVal, captured_2_0)}, true} }
	_ = traverseEither_arg_3
	return gopurs_runtime.Func(func(traverseEither_input_4 gopurs_runtime.Value) gopurs_runtime.Value {
		traverseEither_values_4 := gopurs_runtime.ArrayValues(traverseEither_input_4)
		traverseEither_output_4 := make([]gopurs_runtime.Value, len(traverseEither_values_4))
		traverseEither_firstError_4 := gopurs_runtime.Value{}
		traverseEither_failed_4 := false
		for traverseEither_index_4, traverseEither_value_4 := range traverseEither_values_4 {
			traverseEither_result_4 := traverseEither_arg_3(int64(traverseEither_index_4), traverseEither_value_4)
			if traverseEither_result_4.V2 {
				traverseEither_output_4[traverseEither_index_4] = BoxRec_Main_1189197899(traverseEither_result_4.V1)
			} else {
				if !(traverseEither_result_4.V2) {
					if !(traverseEither_failed_4) {
						traverseEither_firstError_4 = func() gopurs_runtime.Value {
							_v := traverseEither_result_4
							if _v.V2 {
								return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_1189197899(_v.V1)})}
							}
							return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
						}()
						traverseEither_failed_4 = true
					}
				} else {
					panic("Failed pattern match")
				}
			}
		}
		if traverseEither_failed_4 {
			return traverseEither_firstError_4
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_4)}))}
	})
}

func Call_Main_staged(calls_0 gopurs_runtime.Value, values_1 []int64) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	traverseEither_arg_1 := Get_Data_Either_applicativeEither()
	_ = traverseEither_arg_1
	traverseEither_arg_4 := gopurs_runtime.Func(func(i_2 gopurs_runtime.Value) gopurs_runtime.Value {
		captured_3_2 := Call_Main_track(calls_0, gopurs_runtime.IntAdd(int64(100), i_2.IntVal), i_2.IntVal)
		return gopurs_runtime.FuncCapInt(Cap1_Main_0, captured_3_2)
	})
	_ = traverseEither_arg_4
	traverseEither_arg_5 := values_1
	_ = traverseEither_arg_5
	return func() struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	} { _v := func() gopurs_runtime.Value {
		traverseEither_values_6 := traverseEither_arg_5
		traverseEither_output_6 := make([]gopurs_runtime.Value, len(traverseEither_values_6))
		traverseEither_firstError_6 := gopurs_runtime.Value{}
		traverseEither_failed_6 := false
		for traverseEither_index_6, traverseEither_value_6 := range traverseEither_values_6 {
			traverseEither_result_6 := gopurs_runtime.Apply2(traverseEither_arg_4, gopurs_runtime.Int(int64(traverseEither_index_6)), gopurs_runtime.Int(traverseEither_value_6))
			if traverseEither_result_6.Type == 9 && traverseEither_result_6.IntVal == 2465973597 {
				traverseEither_output_6[traverseEither_index_6] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_6.UnsafePtr).V0
			} else {
				if traverseEither_result_6.Type == 9 && traverseEither_result_6.IntVal == 3711209382 {
					if !(traverseEither_failed_6) {
						traverseEither_firstError_6 = traverseEither_result_6
						traverseEither_failed_6 = true
					}
				} else {
					panic("Failed pattern match")
				}
			}
		}
		if traverseEither_failed_6 {
			return traverseEither_firstError_6
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_6)}))}
	}(); if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
		return struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		}{V0: "", V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
	}; if _v.UnsafePtr == nil {
		return struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		}{}
	}; return struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0.StrVal(), V1: gopurs_runtime.Value{}, V2: false} }()
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}, cold_arg_1 *Constructor_Data_Eq_Eq[[]GRec_Main_1189197899]) bool {
	return (cold_arg_0.V2) && ((gopurs_runtime.Apply2(cold_arg_1.V0, cold_arg_0.V1, gopurs_runtime.BoxTypedSlice([]struct {
		P_index int64
		P_value int64
	}{struct {
		P_index int64
		P_value int64
	}{int64(0), int64(3)}, struct {
		P_index int64
		P_value int64
	}{int64(1), int64(7)}}, BoxRec_Main_1189197899)).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_1(cold_arg_0 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}, cold_arg_1 *Constructor_Data_Eq_Eq[[]GRec_Main_1189197899]) bool {
	return (cold_arg_0.V2) && ((gopurs_runtime.Apply2(cold_arg_1.V0, cold_arg_0.V1, gopurs_runtime.BoxTypedSlice([]struct {
		P_index int64
		P_value int64
	}{}, BoxRec_Main_1189197899)).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value, cold_arg_1 *Constructor_Data_Eq_Eq[[]GRec_Main_1189197899]) bool {
	return (cold_arg_0.Type == 9 && cold_arg_0.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_1.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0, gopurs_runtime.BoxTypedSlice([]struct {
		P_index int64
		P_value int64
	}{struct {
		P_index int64
		P_value int64
	}{int64(0), int64(13)}}, BoxRec_Main_1189197899)).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 gopurs_runtime.Value, cold_arg_1 *Constructor_Data_Eq_Eq[[]GRec_Main_1189197899]) bool {
	return (cold_arg_0.Type == 9 && cold_arg_0.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_1.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0, gopurs_runtime.BoxTypedSlice([]struct {
		P_index int64
		P_value int64
	}{struct {
		P_index int64
		P_value int64
	}{int64(0), int64(17)}}, BoxRec_Main_1189197899)).IntVal) != (0))
}

func Cap1_Main_0(captured_3_2 int64, value_4 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if (value_4.IntVal) < (int64(0)) {
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(Data_Show_ShowIntImpl(captured_3_2))}))}
		}
	}
	{
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(captured_3_2), value_4)}))}
	}
}

func Rebox_Main_1207132650_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_1189197899]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1812164904_2955889203(in *Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_TraversableWithIndex_TraversableWithIndex[int64, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_TraversableWithIndex_TraversableWithIndex[int64, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_526969228(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]GRec_Main_1189197899] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]struct {
		P_index int64
		P_value int64
	}])(unsafe.Pointer(in))
}

func BoxRec_Main_1189197899(orig GRec_Main_1189197899) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_index), gopurs_runtime.Int(orig.P_value))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("index", "value")
