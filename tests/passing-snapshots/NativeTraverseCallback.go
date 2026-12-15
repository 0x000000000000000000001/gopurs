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

var cache_Main_valueIsSymbol gopurs_runtime.Value
var once_Main_valueIsSymbol sync.Once

func Get_Main_valueIsSymbol() gopurs_runtime.Value {
	once_Main_valueIsSymbol.Do(func() {
		cache_Main_valueIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("value", 5)
		}))
	})
	return cache_Main_valueIsSymbol
}

var cache_Main_indexIsSymbol gopurs_runtime.Value
var once_Main_indexIsSymbol sync.Once

func Get_Main_indexIsSymbol() gopurs_runtime.Value {
	once_Main_indexIsSymbol.Do(func() {
		cache_Main_indexIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("index", 5)
		}))
	})
	return cache_Main_indexIsSymbol
}

var cache_Main_eqEither gopurs_runtime.Value
var once_Main_eqEither sync.Once

func Get_Main_eqEither() gopurs_runtime.Value {
	once_Main_eqEither.Do(func() {
		cache_Main_eqEither = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if x_1.Type == 9 && x_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Bool((y_2.Type == 9 && y_2.IntVal == 3711209382) && (((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.StrVal()) == ((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.StrVal())))
						goto end_branch_1
					}
				}
				__t1 = Call_Main___gopurs_cold_branch_0(__local_var_0_0, x_1, y_2)
			end_branch_1:
				return __t1
			})}))}
		}()
	})
	return cache_Main_eqEither
}

var cache_Main_showEither gopurs_runtime.Value
var once_Main_showEither sync.Once

func Get_Main_showEither() gopurs_runtime.Value {
	once_Main_showEither.Do(func() {
		cache_Main_showEither = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0.StrVal()), ")"))
						goto end_branch_1
					}
				}
				{
					if v_1.Type == 9 && v_1.IntVal == 2465973597 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_0_0, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})}))}
		}()
	})
	return cache_Main_showEither
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main_showArray
}

func Get_Main_track() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(calls_0_box gopurs_runtime.Value, marker_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_track(calls_0_box, marker_1_box.IntVal, value_2_box.IntVal))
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

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		calls_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		__local_var_2_1 := []struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(3)}, struct {
			P_index int64
			P_value int64
		}{int64(1), int64(7)}}
		_ = __local_var_2_1
		__local_var_3_2 := Call_Main_run(calls_1_0, []int64{int64(3), int64(7)})
		_ = __local_var_3_2
		var __local_var_4_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
		_ = __local_var_4_3
		var __t5 bool
		{
			if !(__local_var_3_2.V2) {
				__t5 = false
				goto end_branch_5
			}
		}
		__t5 = Call_Main___gopurs_cold_branch_1(__local_var_2_1, __local_var_3_2, __local_var_4_3)
	end_branch_5:
		result_5_4 := __t5
		_ = result_5_4
		__local_var_6_6 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_6_6
		var __t8 string
		if !(__local_var_3_2.V2) {
			__t8 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_3_2.V0), ")")
		} else {
			__t8 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_6_6, "show"), __local_var_3_2.V1).StrVal(), ")")
		}
		message_7_7 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice(__local_var_2_1, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t8)
		__local_var_8_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_7))
		_ = __local_var_8_9
		var __t12 gopurs_runtime.Value
		if (result_5_4) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_8_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_11 := __t12
		_ = _dollar___unused_9_11
		__ffi_effect_arg_14 := message_7_7
		__ffi_effect_arg_15 := result_5_4
		_dollar___unused_9_10 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _dollar___unused_9_10
		refRd_st_18 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		actual_10_17 := refRd_val_18
		__local_var_11_19 := []int64{int64(0), int64(1)}
		arrayEq_arg_21 := actual_10_17
		_ = arrayEq_arg_21
		arrayEq_arg_22 := __local_var_11_19
		_ = arrayEq_arg_22
		result_12_20 := func() bool {
			arrayEq_leftValue := arrayEq_arg_21
			arrayEq_rightValue := arrayEq_arg_22
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_12_20
		message_13_23 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_11_19)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_10_17).StrVal())
		__local_var_14_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_23))
		_ = __local_var_14_24
		var __t26 gopurs_runtime.Value
		if (result_12_20) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_14_24, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_25 := __t26
		_ = _dollar___unused_15_25
		__ffi_effect_arg_28 := message_13_23
		__ffi_effect_arg_29 := result_12_20
		_dollar___unused_10_16 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _dollar___unused_10_16
		refWr_st_31 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_31.Mu.Lock()
		refWr_st_31.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_31.Mu.Unlock()
		__local_var_12_32 := Call_Main_run(calls_1_0, []int64{int64(-1), int64(8), int64(-2)})
		result_13_33 := (!(__local_var_12_32.V2)) && ((__local_var_12_32.V0) == ("0"))
		_ = result_13_33
		__local_var_14_34 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_14_34
		var __t36 string
		if !(__local_var_12_32.V2) {
			__t36 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_12_32.V0), ")")
		} else {
			__t36 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_14_34, "show"), __local_var_12_32.V1).StrVal(), ")")
		}
		message_15_35 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl("0"), ")\x0aActual:   ", __t36)
		__local_var_16_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_35))
		_ = __local_var_16_37
		var __t40 gopurs_runtime.Value
		if (result_13_33) != (true) {
			__t40 = gopurs_runtime.Apply(__local_var_16_37, gopurs_runtime.Value{})
		} else {
			__t40 = Get_Data_Unit_unit()
		}
		_dollar___unused_17_39 := __t40
		_ = _dollar___unused_17_39
		__ffi_effect_arg_42 := message_15_35
		__ffi_effect_arg_43 := result_13_33
		_dollar___unused_17_38 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_42, __ffi_effect_arg_43)
		_ = _dollar___unused_17_38
		refRd_st_46 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_46.Mu.Lock()
		refRd_val_46 := refRd_st_46.Val
		refRd_st_46.Mu.Unlock()
		actual_18_45 := refRd_val_46
		__local_var_19_47 := []int64{int64(0), int64(1), int64(2)}
		arrayEq_arg_49 := actual_18_45
		_ = arrayEq_arg_49
		arrayEq_arg_50 := __local_var_19_47
		_ = arrayEq_arg_50
		result_20_48 := func() bool {
			arrayEq_leftValue := arrayEq_arg_49
			arrayEq_rightValue := arrayEq_arg_50
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_20_48
		message_21_51 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_19_47)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_18_45).StrVal())
		__local_var_22_52 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_51))
		_ = __local_var_22_52
		var __t54 gopurs_runtime.Value
		if (result_20_48) != (true) {
			__t54 = gopurs_runtime.Apply(__local_var_22_52, gopurs_runtime.Value{})
		} else {
			__t54 = Get_Data_Unit_unit()
		}
		_dollar___unused_23_53 := __t54
		_ = _dollar___unused_23_53
		__ffi_effect_arg_56 := message_21_51
		__ffi_effect_arg_57 := result_20_48
		_dollar___unused_18_44 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_56, __ffi_effect_arg_57)
		_ = _dollar___unused_18_44
		refWr_st_59 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_59.Mu.Lock()
		refWr_st_59.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_59.Mu.Unlock()
		__local_var_20_60 := Call_Main_run(calls_1_0, []int64{})
		_ = __local_var_20_60
		var __local_var_21_61 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_21_61
		var __t63 bool
		{
			if !(__local_var_20_60.V2) {
				__t63 = false
				goto end_branch_63
			}
		}
		__t63 = Call_Main___gopurs_cold_branch_2(__local_var_20_60, __local_var_21_61)
	end_branch_63:
		result_22_62 := __t63
		_ = result_22_62
		__local_var_23_64 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_23_64
		var __t66 string
		if !(__local_var_20_60.V2) {
			__t66 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_20_60.V0), ")")
		} else {
			__t66 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_23_64, "show"), __local_var_20_60.V1).StrVal(), ")")
		}
		message_24_65 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_index int64
			P_value int64
		}{}, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t66)
		__local_var_25_67 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_65))
		_ = __local_var_25_67
		var __t70 gopurs_runtime.Value
		if (result_22_62) != (true) {
			__t70 = gopurs_runtime.Apply(__local_var_25_67, gopurs_runtime.Value{})
		} else {
			__t70 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_69 := __t70
		_ = _dollar___unused_26_69
		__ffi_effect_arg_72 := message_24_65
		__ffi_effect_arg_73 := result_22_62
		_dollar___unused_26_68 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_72, __ffi_effect_arg_73)
		_ = _dollar___unused_26_68
		refRd_st_76 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_76.Mu.Lock()
		refRd_val_76 := refRd_st_76.Val
		refRd_st_76.Mu.Unlock()
		actual_27_75 := refRd_val_76
		arrayEq_arg_78 := actual_27_75
		_ = arrayEq_arg_78
		arrayEq_arg_79 := []int64{}
		_ = arrayEq_arg_79
		result_28_77 := func() bool {
			arrayEq_leftValue := arrayEq_arg_78
			arrayEq_rightValue := arrayEq_arg_79
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_28_77
		message_29_80 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_27_75).StrVal())
		__local_var_30_81 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_80))
		_ = __local_var_30_81
		var __t83 gopurs_runtime.Value
		if (result_28_77) != (true) {
			__t83 = gopurs_runtime.Apply(__local_var_30_81, gopurs_runtime.Value{})
		} else {
			__t83 = Get_Data_Unit_unit()
		}
		_dollar___unused_31_82 := __t83
		_ = _dollar___unused_31_82
		__ffi_effect_arg_85 := message_29_80
		__ffi_effect_arg_86 := result_28_77
		_dollar___unused_27_74 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_85, __ffi_effect_arg_86)
		_ = _dollar___unused_27_74
		held_28_87 := gopurs_runtime.NewEffectRef(Call_Main_partial(calls_1_0, int64(10)))
		_ = held_28_87
		refRd_st_90 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_90.Mu.Lock()
		refRd_val_90 := refRd_st_90.Val
		refRd_st_90.Mu.Unlock()
		actual_29_89 := refRd_val_90
		__local_var_30_91 := []int64{int64(100)}
		arrayEq_arg_93 := actual_29_89
		_ = arrayEq_arg_93
		arrayEq_arg_94 := __local_var_30_91
		_ = arrayEq_arg_94
		result_31_92 := func() bool {
			arrayEq_leftValue := arrayEq_arg_93
			arrayEq_rightValue := arrayEq_arg_94
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_31_92
		message_32_95 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_30_91)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_29_89).StrVal())
		__local_var_33_96 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_95))
		_ = __local_var_33_96
		var __t98 gopurs_runtime.Value
		if (result_31_92) != (true) {
			__t98 = gopurs_runtime.Apply(__local_var_33_96, gopurs_runtime.Value{})
		} else {
			__t98 = Get_Data_Unit_unit()
		}
		_dollar___unused_34_97 := __t98
		_ = _dollar___unused_34_97
		__ffi_effect_arg_100 := message_32_95
		__ffi_effect_arg_101 := result_31_92
		_dollar___unused_29_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_100, __ffi_effect_arg_101)
		_ = _dollar___unused_29_88
		refRd_st_103 := gopurs_runtime.AsEffectRef(held_28_87)
		refRd_st_103.Mu.Lock()
		refRd_val_103 := refRd_st_103.Val
		refRd_st_103.Mu.Unlock()
		callback_30_102 := refRd_val_103
		__local_var_31_104 := []struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(13)}}
		_ = __local_var_31_104
		__local_var_32_105 := gopurs_runtime.Apply(callback_30_102, gopurs_runtime.IntArray([]int64{int64(3)}))
		_ = __local_var_32_105
		var __local_var_33_106 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
		_ = __local_var_33_106
		var __t108 bool
		{
			if __local_var_32_105.Type == 9 && __local_var_32_105.IntVal == 3711209382 {
				__t108 = false
				goto end_branch_108
			}
		}
		__t108 = Call_Main___gopurs_cold_branch_3(__local_var_31_104, __local_var_32_105, __local_var_33_106)
	end_branch_108:
		result_34_107 := __t108
		_ = result_34_107
		__local_var_35_109 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_35_109
		var __t111 string
		{
			if __local_var_32_105.Type == 9 && __local_var_32_105.IntVal == 3711209382 {
				__t111 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_32_105.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_111
			}
		}
		{
			if __local_var_32_105.Type == 9 && __local_var_32_105.IntVal == 2465973597 {
				__t111 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_35_109, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_32_105.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_111
			}
		}
		{
			__t111 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_111:
		message_36_110 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice(__local_var_31_104, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t111)
		__local_var_37_112 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_110))
		_ = __local_var_37_112
		var __t115 gopurs_runtime.Value
		if (result_34_107) != (true) {
			__t115 = gopurs_runtime.Apply(__local_var_37_112, gopurs_runtime.Value{})
		} else {
			__t115 = Get_Data_Unit_unit()
		}
		_dollar___unused_38_114 := __t115
		_ = _dollar___unused_38_114
		__ffi_effect_arg_117 := message_36_110
		__ffi_effect_arg_118 := result_34_107
		_dollar___unused_38_113 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_117, __ffi_effect_arg_118)
		_ = _dollar___unused_38_113
		__local_var_39_119 := []struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(17)}}
		_ = __local_var_39_119
		__local_var_40_120 := gopurs_runtime.Apply(callback_30_102, gopurs_runtime.IntArray([]int64{int64(7)}))
		_ = __local_var_40_120
		var __local_var_41_121 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
		_ = __local_var_41_121
		var __t123 bool
		{
			if __local_var_40_120.Type == 9 && __local_var_40_120.IntVal == 3711209382 {
				__t123 = false
				goto end_branch_123
			}
		}
		__t123 = Call_Main___gopurs_cold_branch_4(__local_var_39_119, __local_var_40_120, __local_var_41_121)
	end_branch_123:
		result_42_122 := __t123
		_ = result_42_122
		__local_var_43_124 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_43_124
		var __t126 string
		{
			if __local_var_40_120.Type == 9 && __local_var_40_120.IntVal == 3711209382 {
				__t126 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_40_120.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_126
			}
		}
		{
			if __local_var_40_120.Type == 9 && __local_var_40_120.IntVal == 2465973597 {
				__t126 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_43_124, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_40_120.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_126
			}
		}
		{
			__t126 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_126:
		message_44_125 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice(__local_var_39_119, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t126)
		__local_var_45_127 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_125))
		_ = __local_var_45_127
		var __t130 gopurs_runtime.Value
		if (result_42_122) != (true) {
			__t130 = gopurs_runtime.Apply(__local_var_45_127, gopurs_runtime.Value{})
		} else {
			__t130 = Get_Data_Unit_unit()
		}
		_dollar___unused_46_129 := __t130
		_ = _dollar___unused_46_129
		__ffi_effect_arg_132 := message_44_125
		__ffi_effect_arg_133 := result_42_122
		_dollar___unused_46_128 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_132, __ffi_effect_arg_133)
		_ = _dollar___unused_46_128
		refRd_st_136 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_136.Mu.Lock()
		refRd_val_136 := refRd_st_136.Val
		refRd_st_136.Mu.Unlock()
		actual_47_135 := refRd_val_136
		__local_var_48_137 := []int64{int64(100)}
		arrayEq_arg_139 := actual_47_135
		_ = arrayEq_arg_139
		arrayEq_arg_140 := __local_var_48_137
		_ = arrayEq_arg_140
		result_49_138 := func() bool {
			arrayEq_leftValue := arrayEq_arg_139
			arrayEq_rightValue := arrayEq_arg_140
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_49_138
		message_50_141 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_48_137)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_47_135).StrVal())
		__local_var_51_142 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_141))
		_ = __local_var_51_142
		var __t144 gopurs_runtime.Value
		if (result_49_138) != (true) {
			__t144 = gopurs_runtime.Apply(__local_var_51_142, gopurs_runtime.Value{})
		} else {
			__t144 = Get_Data_Unit_unit()
		}
		_dollar___unused_52_143 := __t144
		_ = _dollar___unused_52_143
		__ffi_effect_arg_146 := message_50_141
		__ffi_effect_arg_147 := result_49_138
		_dollar___unused_47_134 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_146, __ffi_effect_arg_147)
		_ = _dollar___unused_47_134
		refWr_st_149 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_149.Mu.Lock()
		refWr_st_149.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_149.Mu.Unlock()
		__local_var_49_150 := Call_Main_staged(calls_1_0, []int64{int64(3), int64(-1), int64(-2)})
		result_50_151 := (!(__local_var_49_150.V2)) && ((__local_var_49_150.V0) == ("1"))
		_ = result_50_151
		__local_var_51_152 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_51_152
		var __t154 string
		if !(__local_var_49_150.V2) {
			__t154 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_49_150.V0), ")")
		} else {
			__t154 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_51_152, "show"), __local_var_49_150.V1).StrVal(), ")")
		}
		message_52_153 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl("1"), ")\x0aActual:   ", __t154)
		__local_var_53_155 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_153))
		_ = __local_var_53_155
		var __t158 gopurs_runtime.Value
		if (result_50_151) != (true) {
			__t158 = gopurs_runtime.Apply(__local_var_53_155, gopurs_runtime.Value{})
		} else {
			__t158 = Get_Data_Unit_unit()
		}
		_dollar___unused_54_157 := __t158
		_ = _dollar___unused_54_157
		__ffi_effect_arg_160 := message_52_153
		__ffi_effect_arg_161 := result_50_151
		_dollar___unused_54_156 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_160, __ffi_effect_arg_161)
		_ = _dollar___unused_54_156
		refRd_st_164 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_164.Mu.Lock()
		refRd_val_164 := refRd_st_164.Val
		refRd_st_164.Mu.Unlock()
		actual_55_163 := refRd_val_164
		__local_var_56_165 := []int64{int64(100), int64(101), int64(102)}
		arrayEq_arg_167 := actual_55_163
		_ = arrayEq_arg_167
		arrayEq_arg_168 := __local_var_56_165
		_ = arrayEq_arg_168
		result_57_166 := func() bool {
			arrayEq_leftValue := arrayEq_arg_167
			arrayEq_rightValue := arrayEq_arg_168
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_57_166
		message_58_169 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_56_165)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_55_163).StrVal())
		__local_var_59_170 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_58_169))
		_ = __local_var_59_170
		var __t172 gopurs_runtime.Value
		if (result_57_166) != (true) {
			__t172 = gopurs_runtime.Apply(__local_var_59_170, gopurs_runtime.Value{})
		} else {
			__t172 = Get_Data_Unit_unit()
		}
		_dollar___unused_60_171 := __t172
		_ = _dollar___unused_60_171
		__ffi_effect_arg_174 := message_58_169
		__ffi_effect_arg_175 := result_57_166
		_dollar___unused_55_162 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_174, __ffi_effect_arg_175)
		_ = _dollar___unused_55_162
		__ffi_effect_arg_177 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_177)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_0, "index").IntVal) == (gopurs_runtime.RecordGet(rb_1, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_0, "value").IntVal) == (gopurs_runtime.RecordGet(rb_1, "value").IntVal)))
		})))
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_4, "index").IntVal) == (gopurs_runtime.RecordGet(rb_5, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_4, "value").IntVal) == (gopurs_runtime.RecordGet(rb_5, "value").IntVal)))
		})))
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(ra_21 gopurs_runtime.Value, rb_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_21, "index").IntVal) == (gopurs_runtime.RecordGet(rb_22, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_21, "value").IntVal) == (gopurs_runtime.RecordGet(rb_22, "value").IntVal)))
		})))
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(ra_33 gopurs_runtime.Value, rb_34 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_33, "index").IntVal) == (gopurs_runtime.RecordGet(rb_34, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_33, "value").IntVal) == (gopurs_runtime.RecordGet(rb_34, "value").IntVal)))
		})))
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(ra_41 gopurs_runtime.Value, rb_42 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_41, "index").IntVal) == (gopurs_runtime.RecordGet(rb_42, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_41, "value").IntVal) == (gopurs_runtime.RecordGet(rb_42, "value").IntVal)))
		})))
	})
	return cache_Main___cached_dict_4
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value, cold_arg_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Bool((cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((cold_arg_2.Type == 9 && cold_arg_2.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_2.UnsafePtr).V0).IntVal) != (0))))
}

func Call_Main_track(calls_0 gopurs_runtime.Value, marker_1 int64, value_2 int64) int64 {
	refMod_ref_1 := calls_0
	__local_var_3_0 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{marker_1}))
		refMod_val_1 := gopurs_runtime.Value{}
		refMod_st_1.Mu.Unlock()
		return refMod_val_1
	}
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_4_2 := __local_var_3_0(gopurs_runtime.Value{})
		_ = _dollar___unused_4_2
		return gopurs_runtime.Int(value_2)
	})).IntVal
}

func Call_Main_staged(calls_0 gopurs_runtime.Value, values_1 []int64) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	traverseEither_arg_0 := Rebox_Main_1812164904_2955889203(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_TraversableWithIndex_traversableWithIndexArray()))
	_ = traverseEither_arg_0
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

func Call_Main_run(calls_0 gopurs_runtime.Value, values_1 []int64) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	traverseEither_arg_0 := Rebox_Main_1812164904_2955889203(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_TraversableWithIndex_traversableWithIndexArray()))
	_ = traverseEither_arg_0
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
	traverseEither_arg_1 := Rebox_Main_1812164904_2955889203(gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_TraversableWithIndex_traversableWithIndexArray()))
	_ = traverseEither_arg_1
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

//go:noinline
func Call_Main___gopurs_cold_branch_1(cold_arg_0 []GRec_Main_1189197899, cold_arg_1 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}, cold_arg_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value]) bool {
	return (cold_arg_1.V2) && ((gopurs_runtime.Apply2(cold_arg_2.V0, cold_arg_1.V1, gopurs_runtime.BoxTypedSlice(cold_arg_0, BoxRec_Main_1189197899)).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}, cold_arg_1 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value]) bool {
	return (cold_arg_0.V2) && ((gopurs_runtime.Apply2(cold_arg_1.V0, cold_arg_0.V1, gopurs_runtime.BoxTypedSlice([]struct {
		P_index int64
		P_value int64
	}{}, BoxRec_Main_1189197899)).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 []GRec_Main_1189197899, cold_arg_1 gopurs_runtime.Value, cold_arg_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value]) bool {
	return (cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_2.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, gopurs_runtime.BoxTypedSlice(cold_arg_0, BoxRec_Main_1189197899)).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_4(cold_arg_0 []GRec_Main_1189197899, cold_arg_1 gopurs_runtime.Value, cold_arg_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value]) bool {
	return (cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_2.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, gopurs_runtime.BoxTypedSlice(cold_arg_0, BoxRec_Main_1189197899)).IntVal) != (0))
}

func Cap1_Main_0(captured_3_2 int64, value_4 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if (value_4.IntVal) < (int64(0)) {
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(Data_Show_ShowIntImpl(captured_3_2))}))}
		}
	}
	{
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(captured_3_2), value_4)}))}
	}
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1812164904_2955889203(in *Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_TraversableWithIndex_TraversableWithIndex[int64, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_TraversableWithIndex_TraversableWithIndex[int64, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1939691112(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]gopurs_runtime.Value])(unsafe.Pointer(in))
}

func BoxRec_Main_1189197899(orig GRec_Main_1189197899) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_index), gopurs_runtime.Int(orig.P_value))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("eq")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("index", "value")
