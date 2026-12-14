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
			__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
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
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_0_0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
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
		calls_0_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		__local_var_1_1 := []struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(3)}, struct {
			P_index int64
			P_value int64
		}{int64(1), int64(7)}}
		_ = __local_var_1_1
		__local_var_2_2 := Call_Main_run(calls_0_0, []int64{int64(3), int64(7)})
		_ = __local_var_2_2
		var __local_var_3_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
		_ = __local_var_3_3
		var __t5 bool
		{
			if !(__local_var_2_2.V2) {
				__t5 = false
				goto end_branch_5
			}
		}
		__t5 = Call_Main___gopurs_cold_branch_1(__local_var_1_1, __local_var_2_2, __local_var_3_3)
	end_branch_5:
		result_4_4 := __t5
		_ = result_4_4
		__local_var_5_6 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
		_ = __local_var_5_6
		var __t8 string
		if !(__local_var_2_2.V2) {
			__t8 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_2_2.V0), ")")
		} else {
			__t8 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_5_6, __local_var_2_2.V1).StrVal(), ")")
		}
		message_6_7 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice(__local_var_1_1, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t8)
		__local_var_7_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_7))
		_ = __local_var_7_9
		var __t12 gopurs_runtime.Value
		if (result_4_4) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_7_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_dollar___unused_8_11 := __t12
		_ = _dollar___unused_8_11
		_dollar___unused_8_10 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_6_7), gopurs_runtime.Bool(result_4_4), gopurs_runtime.Value{})
		_ = _dollar___unused_8_10
		refRd_st_15 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		actual_9_14 := refRd_val_15
		__local_var_10_16 := []int64{int64(0), int64(1)}
		arrayEq_arg_18 := actual_9_14
		_ = arrayEq_arg_18
		arrayEq_arg_19 := __local_var_10_16
		_ = arrayEq_arg_19
		result_11_17 := func() bool {
			arrayEq_leftValue := arrayEq_arg_18
			arrayEq_rightValue := arrayEq_arg_19
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_11_17
		message_12_20 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_10_16)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_9_14).StrVal())
		__local_var_13_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_20))
		_ = __local_var_13_21
		var __t23 gopurs_runtime.Value
		if (result_11_17) != (true) {
			__t23 = gopurs_runtime.Apply(__local_var_13_21, gopurs_runtime.Value{})
		} else {
			__t23 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_22 := __t23
		_ = _dollar___unused_14_22
		_dollar___unused_9_13 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_12_20), gopurs_runtime.Bool(result_11_17), gopurs_runtime.Value{})
		_ = _dollar___unused_9_13
		refWr_st_25 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_25.Mu.Lock()
		refWr_st_25.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_25.Mu.Unlock()
		__local_var_11_26 := Call_Main_run(calls_0_0, []int64{int64(-1), int64(8), int64(-2)})
		result_12_27 := (!(__local_var_11_26.V2)) && ((__local_var_11_26.V0) == ("0"))
		_ = result_12_27
		__local_var_13_28 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
		_ = __local_var_13_28
		var __t30 string
		if !(__local_var_11_26.V2) {
			__t30 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_11_26.V0), ")")
		} else {
			__t30 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_13_28, __local_var_11_26.V1).StrVal(), ")")
		}
		message_14_29 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl("0"), ")\x0aActual:   ", __t30)
		__local_var_15_31 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_29))
		_ = __local_var_15_31
		var __t34 gopurs_runtime.Value
		if (result_12_27) != (true) {
			__t34 = gopurs_runtime.Apply(__local_var_15_31, gopurs_runtime.Value{})
		} else {
			__t34 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_33 := __t34
		_ = _dollar___unused_16_33
		_dollar___unused_16_32 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_14_29), gopurs_runtime.Bool(result_12_27), gopurs_runtime.Value{})
		_ = _dollar___unused_16_32
		refRd_st_37 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		actual_17_36 := refRd_val_37
		__local_var_18_38 := []int64{int64(0), int64(1), int64(2)}
		arrayEq_arg_40 := actual_17_36
		_ = arrayEq_arg_40
		arrayEq_arg_41 := __local_var_18_38
		_ = arrayEq_arg_41
		result_19_39 := func() bool {
			arrayEq_leftValue := arrayEq_arg_40
			arrayEq_rightValue := arrayEq_arg_41
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_19_39
		message_20_42 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_38)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_17_36).StrVal())
		__local_var_21_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_42))
		_ = __local_var_21_43
		var __t45 gopurs_runtime.Value
		if (result_19_39) != (true) {
			__t45 = gopurs_runtime.Apply(__local_var_21_43, gopurs_runtime.Value{})
		} else {
			__t45 = Get_Data_Unit_unit()
		}
		_dollar___unused_22_44 := __t45
		_ = _dollar___unused_22_44
		_dollar___unused_17_35 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_20_42), gopurs_runtime.Bool(result_19_39), gopurs_runtime.Value{})
		_ = _dollar___unused_17_35
		refWr_st_47 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_47.Mu.Lock()
		refWr_st_47.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_47.Mu.Unlock()
		__local_var_19_48 := Call_Main_run(calls_0_0, []int64{})
		_ = __local_var_19_48
		var __local_var_20_49 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_20_49
		var __t51 bool
		{
			if !(__local_var_19_48.V2) {
				__t51 = false
				goto end_branch_51
			}
		}
		__t51 = Call_Main___gopurs_cold_branch_2(__local_var_19_48, __local_var_20_49)
	end_branch_51:
		result_21_50 := __t51
		_ = result_21_50
		__local_var_22_52 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
		_ = __local_var_22_52
		var __t54 string
		if !(__local_var_19_48.V2) {
			__t54 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_19_48.V0), ")")
		} else {
			__t54 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_22_52, __local_var_19_48.V1).StrVal(), ")")
		}
		message_23_53 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_index int64
			P_value int64
		}{}, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t54)
		__local_var_24_55 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_53))
		_ = __local_var_24_55
		var __t58 gopurs_runtime.Value
		if (result_21_50) != (true) {
			__t58 = gopurs_runtime.Apply(__local_var_24_55, gopurs_runtime.Value{})
		} else {
			__t58 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_57 := __t58
		_ = _dollar___unused_25_57
		_dollar___unused_25_56 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_53), gopurs_runtime.Bool(result_21_50), gopurs_runtime.Value{})
		_ = _dollar___unused_25_56
		refRd_st_61 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_61.Mu.Lock()
		refRd_val_61 := refRd_st_61.Val
		refRd_st_61.Mu.Unlock()
		actual_26_60 := refRd_val_61
		arrayEq_arg_63 := actual_26_60
		_ = arrayEq_arg_63
		arrayEq_arg_64 := []int64{}
		_ = arrayEq_arg_64
		result_27_62 := func() bool {
			arrayEq_leftValue := arrayEq_arg_63
			arrayEq_rightValue := arrayEq_arg_64
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_27_62
		message_28_65 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_26_60).StrVal())
		__local_var_29_66 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_65))
		_ = __local_var_29_66
		var __t68 gopurs_runtime.Value
		if (result_27_62) != (true) {
			__t68 = gopurs_runtime.Apply(__local_var_29_66, gopurs_runtime.Value{})
		} else {
			__t68 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_67 := __t68
		_ = _dollar___unused_30_67
		_dollar___unused_26_59 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_65), gopurs_runtime.Bool(result_27_62), gopurs_runtime.Value{})
		_ = _dollar___unused_26_59
		held_27_69 := gopurs_runtime.NewEffectRef(Call_Main_partial(calls_0_0, int64(10)))
		_ = held_27_69
		refRd_st_72 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_72.Mu.Lock()
		refRd_val_72 := refRd_st_72.Val
		refRd_st_72.Mu.Unlock()
		actual_28_71 := refRd_val_72
		__local_var_29_73 := []int64{int64(100)}
		arrayEq_arg_75 := actual_28_71
		_ = arrayEq_arg_75
		arrayEq_arg_76 := __local_var_29_73
		_ = arrayEq_arg_76
		result_30_74 := func() bool {
			arrayEq_leftValue := arrayEq_arg_75
			arrayEq_rightValue := arrayEq_arg_76
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_30_74
		message_31_77 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_29_73)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_28_71).StrVal())
		__local_var_32_78 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_77))
		_ = __local_var_32_78
		var __t80 gopurs_runtime.Value
		if (result_30_74) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_32_78, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_dollar___unused_33_79 := __t80
		_ = _dollar___unused_33_79
		_dollar___unused_28_70 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_31_77), gopurs_runtime.Bool(result_30_74), gopurs_runtime.Value{})
		_ = _dollar___unused_28_70
		refRd_st_82 := gopurs_runtime.AsEffectRef(held_27_69)
		refRd_st_82.Mu.Lock()
		refRd_val_82 := refRd_st_82.Val
		refRd_st_82.Mu.Unlock()
		callback_29_81 := refRd_val_82
		__local_var_30_83 := []struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(13)}}
		_ = __local_var_30_83
		__local_var_31_84 := gopurs_runtime.Apply(callback_29_81, gopurs_runtime.IntArray([]int64{int64(3)}))
		_ = __local_var_31_84
		var __local_var_32_85 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
		_ = __local_var_32_85
		var __t87 bool
		{
			if __local_var_31_84.Type == 9 && __local_var_31_84.IntVal == 3711209382 {
				__t87 = false
				goto end_branch_87
			}
		}
		__t87 = Call_Main___gopurs_cold_branch_3(__local_var_30_83, __local_var_31_84, __local_var_32_85)
	end_branch_87:
		result_33_86 := __t87
		_ = result_33_86
		__local_var_34_88 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
		_ = __local_var_34_88
		var __t90 string
		{
			if __local_var_31_84.Type == 9 && __local_var_31_84.IntVal == 3711209382 {
				__t90 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_31_84.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_90
			}
		}
		{
			if __local_var_31_84.Type == 9 && __local_var_31_84.IntVal == 2465973597 {
				__t90 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_34_88, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_31_84.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_90
			}
		}
		{
			__t90 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_90:
		message_35_89 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice(__local_var_30_83, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t90)
		__local_var_36_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_89))
		_ = __local_var_36_91
		var __t94 gopurs_runtime.Value
		if (result_33_86) != (true) {
			__t94 = gopurs_runtime.Apply(__local_var_36_91, gopurs_runtime.Value{})
		} else {
			__t94 = Get_Data_Unit_unit()
		}
		_dollar___unused_37_93 := __t94
		_ = _dollar___unused_37_93
		_dollar___unused_37_92 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_35_89), gopurs_runtime.Bool(result_33_86), gopurs_runtime.Value{})
		_ = _dollar___unused_37_92
		__local_var_38_95 := []struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(17)}}
		_ = __local_var_38_95
		__local_var_39_96 := gopurs_runtime.Apply(callback_29_81, gopurs_runtime.IntArray([]int64{int64(7)}))
		_ = __local_var_39_96
		var __local_var_40_97 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
		_ = __local_var_40_97
		var __t99 bool
		{
			if __local_var_39_96.Type == 9 && __local_var_39_96.IntVal == 3711209382 {
				__t99 = false
				goto end_branch_99
			}
		}
		__t99 = Call_Main___gopurs_cold_branch_4(__local_var_38_95, __local_var_39_96, __local_var_40_97)
	end_branch_99:
		result_41_98 := __t99
		_ = result_41_98
		__local_var_42_100 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
		_ = __local_var_42_100
		var __t102 string
		{
			if __local_var_39_96.Type == 9 && __local_var_39_96.IntVal == 3711209382 {
				__t102 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_39_96.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_102
			}
		}
		{
			if __local_var_39_96.Type == 9 && __local_var_39_96.IntVal == 2465973597 {
				__t102 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_42_100, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_39_96.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_102
			}
		}
		{
			__t102 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_102:
		message_43_101 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), gopurs_runtime.BoxTypedSlice(__local_var_38_95, BoxRec_Main_1189197899)).StrVal(), ")\x0aActual:   ", __t102)
		__local_var_44_103 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_101))
		_ = __local_var_44_103
		var __t106 gopurs_runtime.Value
		if (result_41_98) != (true) {
			__t106 = gopurs_runtime.Apply(__local_var_44_103, gopurs_runtime.Value{})
		} else {
			__t106 = Get_Data_Unit_unit()
		}
		_dollar___unused_45_105 := __t106
		_ = _dollar___unused_45_105
		_dollar___unused_45_104 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_43_101), gopurs_runtime.Bool(result_41_98), gopurs_runtime.Value{})
		_ = _dollar___unused_45_104
		refRd_st_109 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_109.Mu.Lock()
		refRd_val_109 := refRd_st_109.Val
		refRd_st_109.Mu.Unlock()
		actual_46_108 := refRd_val_109
		__local_var_47_110 := []int64{int64(100)}
		arrayEq_arg_112 := actual_46_108
		_ = arrayEq_arg_112
		arrayEq_arg_113 := __local_var_47_110
		_ = arrayEq_arg_113
		result_48_111 := func() bool {
			arrayEq_leftValue := arrayEq_arg_112
			arrayEq_rightValue := arrayEq_arg_113
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_48_111
		message_49_114 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_47_110)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_46_108).StrVal())
		__local_var_50_115 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_114))
		_ = __local_var_50_115
		var __t117 gopurs_runtime.Value
		if (result_48_111) != (true) {
			__t117 = gopurs_runtime.Apply(__local_var_50_115, gopurs_runtime.Value{})
		} else {
			__t117 = Get_Data_Unit_unit()
		}
		_dollar___unused_51_116 := __t117
		_ = _dollar___unused_51_116
		_dollar___unused_46_107 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_49_114), gopurs_runtime.Bool(result_48_111), gopurs_runtime.Value{})
		_ = _dollar___unused_46_107
		refWr_st_119 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_119.Mu.Lock()
		refWr_st_119.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_119.Mu.Unlock()
		__local_var_48_120 := Call_Main_staged(calls_0_0, []int64{int64(3), int64(-1), int64(-2)})
		result_49_121 := (!(__local_var_48_120.V2)) && ((__local_var_48_120.V0) == ("1"))
		_ = result_49_121
		__local_var_50_122 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
		_ = __local_var_50_122
		var __t124 string
		if !(__local_var_48_120.V2) {
			__t124 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_48_120.V0), ")")
		} else {
			__t124 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_50_122, __local_var_48_120.V1).StrVal(), ")")
		}
		message_51_123 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl("1"), ")\x0aActual:   ", __t124)
		__local_var_52_125 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_123))
		_ = __local_var_52_125
		var __t128 gopurs_runtime.Value
		if (result_49_121) != (true) {
			__t128 = gopurs_runtime.Apply(__local_var_52_125, gopurs_runtime.Value{})
		} else {
			__t128 = Get_Data_Unit_unit()
		}
		_dollar___unused_53_127 := __t128
		_ = _dollar___unused_53_127
		_dollar___unused_53_126 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_51_123), gopurs_runtime.Bool(result_49_121), gopurs_runtime.Value{})
		_ = _dollar___unused_53_126
		refRd_st_131 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_131.Mu.Lock()
		refRd_val_131 := refRd_st_131.Val
		refRd_st_131.Mu.Unlock()
		actual_54_130 := refRd_val_131
		__local_var_55_132 := []int64{int64(100), int64(101), int64(102)}
		arrayEq_arg_134 := actual_54_130
		_ = arrayEq_arg_134
		arrayEq_arg_135 := __local_var_55_132
		_ = arrayEq_arg_135
		result_56_133 := func() bool {
			arrayEq_leftValue := arrayEq_arg_134
			arrayEq_rightValue := arrayEq_arg_135
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_56_133
		message_57_136 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_55_132)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_54_130).StrVal())
		__local_var_58_137 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_136))
		_ = __local_var_58_137
		var __t139 gopurs_runtime.Value
		if (result_56_133) != (true) {
			__t139 = gopurs_runtime.Apply(__local_var_58_137, gopurs_runtime.Value{})
		} else {
			__t139 = Get_Data_Unit_unit()
		}
		_dollar___unused_59_138 := __t139
		_ = _dollar___unused_59_138
		_dollar___unused_54_129 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_57_136), gopurs_runtime.Bool(result_56_133), gopurs_runtime.Value{})
		_ = _dollar___unused_54_129
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(ra_3 gopurs_runtime.Value, rb_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_3, "index").IntVal) == (gopurs_runtime.RecordGet(rb_4, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_3, "value").IntVal) == (gopurs_runtime.RecordGet(rb_4, "value").IntVal)))
		})))
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(ra_20 gopurs_runtime.Value, rb_21 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_20, "index").IntVal) == (gopurs_runtime.RecordGet(rb_21, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_20, "value").IntVal) == (gopurs_runtime.RecordGet(rb_21, "value").IntVal)))
		})))
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(ra_32 gopurs_runtime.Value, rb_33 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_32, "index").IntVal) == (gopurs_runtime.RecordGet(rb_33, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_32, "value").IntVal) == (gopurs_runtime.RecordGet(rb_33, "value").IntVal)))
		})))
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Func2(func(ra_40 gopurs_runtime.Value, rb_41 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_40, "index").IntVal) == (gopurs_runtime.RecordGet(rb_41, "index").IntVal)) && ((gopurs_runtime.RecordGet(ra_40, "value").IntVal) == (gopurs_runtime.RecordGet(rb_41, "value").IntVal)))
		})))
	})
	return cache_Main___cached_dict_4
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value, cold_arg_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Bool((cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((cold_arg_2.Type == 9 && cold_arg_2.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_2.UnsafePtr).V0).IntVal) != (0))))
}

func Call_Main_track(calls_0 gopurs_runtime.Value, marker_1 int64, value_2 int64) int64 {
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{marker_1}))
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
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
			}{Data_Show_ShowIntImpl(i_2), struct {
				P_index int64
				P_value int64
			}{}, false}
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
