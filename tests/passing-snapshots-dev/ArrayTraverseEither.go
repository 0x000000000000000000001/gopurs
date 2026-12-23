package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))))
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_8 gopurs_runtime.Value
var once_Main__dollar_dict_8 sync.Once

func Get_Main__dollar_dict_8() gopurs_runtime.Value {
	once_Main__dollar_dict_8.Do(func() {
		cache_Main__dollar_dict_8 = Call_Data_Either_showEither(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}, Call_Data_Show_showArray(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main__dollar_dict_8
}

var cache_Main__dollar_dict_10 gopurs_runtime.Value
var once_Main__dollar_dict_10 sync.Once

func Get_Main__dollar_dict_10() gopurs_runtime.Value {
	once_Main__dollar_dict_10.Do(func() {
		cache_Main__dollar_dict_10 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main__dollar_dict_10
}

var cache_Main__dollar_dict_11 gopurs_runtime.Value
var once_Main__dollar_dict_11 sync.Once

func Get_Main__dollar_dict_11() gopurs_runtime.Value {
	once_Main__dollar_dict_11.Do(func() {
		cache_Main__dollar_dict_11 = Call_Data_Maybe_eqMaybe(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main__dollar_dict_11
}

var cache_Main__dollar_dict_12 gopurs_runtime.Value
var once_Main__dollar_dict_12 sync.Once

func Get_Main__dollar_dict_12() gopurs_runtime.Value {
	once_Main__dollar_dict_12.Do(func() {
		cache_Main__dollar_dict_12 = Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_10()))})
	})
	return cache_Main__dollar_dict_12
}

func Get_Main_track() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(calls_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_track(calls_0_box, value_1_box.IntVal))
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

var cache_Main_worker gopurs_runtime.Value
var once_Main_worker sync.Once

func Get_Main_worker() gopurs_runtime.Value {
	once_Main_worker.Do(func() {
		cache_Main_worker = func() gopurs_runtime.Value {
			traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
			_ = traverseEither_arg_0
			traverseEither_arg_1 := Get_Data_Either_applicativeEither()
			_ = traverseEither_arg_1
			return gopurs_runtime.Func2(func(traverseEither_callback_2 gopurs_runtime.Value, traverseEither_input_2 gopurs_runtime.Value) gopurs_runtime.Value {
				traverseEither_values_2 := gopurs_runtime.ArrayValues(traverseEither_input_2)
				traverseEither_output_2 := make([]gopurs_runtime.Value, len(traverseEither_values_2))
				traverseEither_firstError_2 := gopurs_runtime.Value{}
				traverseEither_failed_2 := false
				for traverseEither_index_2, traverseEither_value_2 := range traverseEither_values_2 {
					traverseEither_result_2 := gopurs_runtime.Apply(traverseEither_callback_2, traverseEither_value_2)
					if traverseEither_result_2.Type == 9 && traverseEither_result_2.IntVal == 2465973597 {
						traverseEither_output_2[traverseEither_index_2] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_2.UnsafePtr).V0
					} else {
						if traverseEither_result_2.Type == 9 && traverseEither_result_2.IntVal == 3711209382 {
							if !(traverseEither_failed_2) {
								traverseEither_firstError_2 = traverseEither_result_2
								traverseEither_failed_2 = true
							}
						} else {
							panic("Failed pattern match")
						}
					}
				}
				if traverseEither_failed_2 {
					return traverseEither_firstError_2
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_2)}))}
			})
		}()
	})
	return cache_Main_worker
}

func Get_Main_produced() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_produced)
}

func Get_Main_input() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(calls_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.IntArray(Call_Main_input(calls_0_box))
	})
}

func Get_Main_generic() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_generic(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dict_0_0_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		calls_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		_unused13_2_1 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_1_0, []int64{int64(3), int64(7), int64(2), int64(9)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array4(gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(6))), gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(14))), gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(4))), gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(18))))}))}), gopurs_runtime.Value{})
		_ = _unused13_2_1
		refRd_st_4 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		actual_3_3 := refRd_val_4
		_unused23_3_2 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_10())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_3, gopurs_runtime.IntArray([]int64{int64(3), int64(7), int64(2), int64(9)})), gopurs_runtime.Value{})
		_ = _unused23_3_2
		refWr_st_6 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_6.Mu.Lock()
		refWr_st_6.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_6.Mu.Unlock()
		_unused37_5_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_1_0, []int64{int64(3), int64(-1), int64(8), int64(-2), int64(9)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("-1", 2)}))}), gopurs_runtime.Value{})
		_ = _unused37_5_7
		refRd_st_10 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		actual_6_9 := refRd_val_10
		_unused47_6_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_10())), gopurs_runtime.RecordDict2("actual", "expected", actual_6_9, gopurs_runtime.IntArray([]int64{int64(3), int64(-1), int64(8), int64(-2), int64(9)})), gopurs_runtime.Value{})
		_ = _unused47_6_8
		refWr_st_12 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_12.Mu.Lock()
		refWr_st_12.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_12.Mu.Unlock()
		_unused62_8_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_1_0, []int64{})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(nil)}))}), gopurs_runtime.Value{})
		_ = _unused62_8_13
		refRd_st_16 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		actual_9_15 := refRd_val_16
		_unused72_9_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_10())), gopurs_runtime.RecordDict2("actual", "expected", actual_9_15, gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _unused72_9_14
		traverseEither_arg_18 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
		_ = traverseEither_arg_18
		traverseEither_arg_19 := Get_Data_Either_applicativeEither()
		_ = traverseEither_arg_19
		traverseEither_arg_20 := Call_Main_produced(calls_1_0)
		_ = traverseEither_arg_20
		held_10_17 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(traverseEither_input_21 gopurs_runtime.Value) gopurs_runtime.Value {
			traverseEither_values_21 := gopurs_runtime.ArrayValues(traverseEither_input_21)
			traverseEither_output_21 := make([]gopurs_runtime.Value, len(traverseEither_values_21))
			traverseEither_firstError_21 := gopurs_runtime.Value{}
			traverseEither_failed_21 := false
			for traverseEither_index_21, traverseEither_value_21 := range traverseEither_values_21 {
				traverseEither_result_21 := gopurs_runtime.Apply(traverseEither_arg_20, traverseEither_value_21)
				if traverseEither_result_21.Type == 9 && traverseEither_result_21.IntVal == 2465973597 {
					traverseEither_output_21[traverseEither_index_21] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_21.UnsafePtr).V0
				} else {
					if traverseEither_result_21.Type == 9 && traverseEither_result_21.IntVal == 3711209382 {
						if !(traverseEither_failed_21) {
							traverseEither_firstError_21 = traverseEither_result_21
							traverseEither_failed_21 = true
						}
					} else {
						panic("Failed pattern match")
					}
				}
			}
			if traverseEither_failed_21 {
				return traverseEither_firstError_21
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_21)}))}
		}))
		refRd_st_24 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_24.Mu.Lock()
		refRd_val_24 := refRd_st_24.Val
		refRd_st_24.Mu.Unlock()
		actual_11_23 := refRd_val_24
		_unused90_11_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_10())), gopurs_runtime.RecordDict2("actual", "expected", actual_11_23, gopurs_runtime.IntArray([]int64{int64(200)})), gopurs_runtime.Value{})
		_ = _unused90_11_22
		refRd_st_26 := gopurs_runtime.AsEffectRef(held_10_17)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		callback_12_25 := refRd_val_26
		_unused103_13_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(callback_12_25, gopurs_runtime.IntArray([]int64{int64(6)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array1(gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(6))))}))}), gopurs_runtime.Value{})
		_ = _unused103_13_27
		_unused112_14_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(callback_12_25, gopurs_runtime.IntArray([]int64{int64(7)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array1(gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(7))))}))}), gopurs_runtime.Value{})
		_ = _unused112_14_28
		refRd_st_31 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		actual_15_30 := refRd_val_31
		_unused122_15_29 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_10())), gopurs_runtime.RecordDict2("actual", "expected", actual_15_30, gopurs_runtime.IntArray([]int64{int64(200), int64(6), int64(7)})), gopurs_runtime.Value{})
		_ = _unused122_15_29
		refWr_st_33 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_33.Mu.Lock()
		refWr_st_33.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_33.Mu.Unlock()
		traverseEither_arg_35 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
		_ = traverseEither_arg_35
		traverseEither_arg_36 := Get_Data_Either_applicativeEither()
		_ = traverseEither_arg_36
		traverseEither_arg_37 := Call_Main_produced(calls_1_0)
		_ = traverseEither_arg_37
		traverseEither_arg_38 := Call_Main_input(calls_1_0)
		_ = traverseEither_arg_38
		_unused140_17_34 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			traverseEither_values_39 := traverseEither_arg_38
			traverseEither_output_39 := make([]gopurs_runtime.Value, len(traverseEither_values_39))
			traverseEither_firstError_39 := gopurs_runtime.Value{}
			traverseEither_failed_39 := false
			for traverseEither_index_39, traverseEither_value_39 := range traverseEither_values_39 {
				traverseEither_result_39 := gopurs_runtime.Apply(traverseEither_arg_37, gopurs_runtime.Int(traverseEither_value_39))
				if traverseEither_result_39.Type == 9 && traverseEither_result_39.IntVal == 2465973597 {
					traverseEither_output_39[traverseEither_index_39] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_39.UnsafePtr).V0
				} else {
					if traverseEither_result_39.Type == 9 && traverseEither_result_39.IntVal == 3711209382 {
						if !(traverseEither_failed_39) {
							traverseEither_firstError_39 = traverseEither_result_39
							traverseEither_failed_39 = true
						}
					} else {
						panic("Failed pattern match")
					}
				}
			}
			if traverseEither_failed_39 {
				return traverseEither_firstError_39
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_39)}))}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array2(gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(4))), gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(5))))}))}), gopurs_runtime.Value{})
		_ = _unused140_17_34
		refRd_st_42 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_42.Mu.Lock()
		refRd_val_42 := refRd_st_42.Val
		refRd_st_42.Mu.Unlock()
		actual_18_41 := refRd_val_42
		_unused150_18_40 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_10())), gopurs_runtime.RecordDict2("actual", "expected", actual_18_41, gopurs_runtime.IntArray([]int64{int64(200), int64(300), int64(4), int64(5)})), gopurs_runtime.Value{})
		_ = _unused150_18_40
		savedWorker_19_43 := gopurs_runtime.NewEffectRef(Get_Main_worker())
		refRd_st_45 := gopurs_runtime.AsEffectRef(savedWorker_19_43)
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		useWorker_20_44 := refRd_val_45
		_unused169_21_46 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(useWorker_20_44, gopurs_runtime.Func(func(value_21 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict1("value", value_21)}))}
		}), gopurs_runtime.IntArray([]int64{int64(10)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array1(gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(10))))}))}), gopurs_runtime.Value{})
		_ = _unused169_21_46
		_unused180_22_47 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_11()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_12())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(Call_Main_generic(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe())), gopurs_runtime.Func(func(value_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(gopurs_runtime.IntAdd(value_22.IntVal, int64(1)))}))}
		}), gopurs_runtime.IntArray([]int64{int64(1), int64(2)})), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.IntArray([]int64{int64(2), int64(3)})}))}), gopurs_runtime.Value{})
		_ = _unused180_22_47
		_unused191_23_48 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_11()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_12())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(Call_Main_generic(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe())), gopurs_runtime.Func(func(value_23 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t49 gopurs_runtime.Value
			{
				if (value_23.IntVal) < (int64(0)) {
					__t49 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
					goto end_branch_49
				}
			}
			{
				__t49 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, value_23}))}
			}
		end_branch_49:
			return __t49
		}), gopurs_runtime.IntArray([]int64{int64(1), int64(-1), int64(2)})), gopurs_runtime.Value{Type: 9, IntVal: 930809136}), gopurs_runtime.Value{})
		_ = _unused191_23_48
		__ffi_effect_arg_51 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_51)
	})
}

func Call_Main_track(calls_0 gopurs_runtime.Value, value_1 int64) int64 {
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		concatArr_arg_2 := refMod_cur_1
		concatArr_arg_3 := []int64{value_1}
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
		return gopurs_runtime.Int(value_1)
	})).IntVal
}

func Call_Main_run(calls_0 gopurs_runtime.Value, values_1 []int64) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
	_ = traverseEither_arg_0
	traverseEither_arg_1 := Get_Data_Either_applicativeEither()
	_ = traverseEither_arg_1
	traverseEither_arg_4 := func(value_2 int64) struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	} { observed_3_2 := Call_Main_track(calls_0, value_2); _ = observed_3_2; {
		if (observed_3_2) < (int64(0)) {
			return struct {
				V0 string
				V1 gopurs_runtime.Value
				V2 bool
			}{Data_Show_ShowIntImpl(observed_3_2), gopurs_runtime.Value{}, false}
		}
	}; {
		return struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		}{"", gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(gopurs_runtime.IntMulGuardedLeft(observed_3_2, int64(2), (int64(1))<<(52)))), true}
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
			traverseEither_result_6 := traverseEither_arg_4(traverseEither_value_6)
			if traverseEither_result_6.V2 {
				traverseEither_output_6[traverseEither_index_6] = traverseEither_result_6.V1
			} else {
				if !(traverseEither_result_6.V2) {
					if !(traverseEither_failed_6) {
						traverseEither_firstError_6 = func() gopurs_runtime.Value {
							_v := traverseEither_result_6
							if _v.V2 {
								return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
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

func Call_Main_produced(calls_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		concatArr_arg_2 := refMod_cur_1
		concatArr_arg_3 := []int64{int64(200)}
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
		return gopurs_runtime.Func(func(value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(Call_Main_track(calls_0, value_3.IntVal)))}))}
		})
	}))
}

func Call_Main_input(calls_0 gopurs_runtime.Value) []int64 {
	return gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		concatArr_arg_2 := refMod_cur_1
		concatArr_arg_3 := []int64{int64(300)}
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
		return gopurs_runtime.IntArray([]int64{int64(4), int64(5)})
	})))
}

func Call_Main_generic(dict_0_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(dict_0_0)})
}
