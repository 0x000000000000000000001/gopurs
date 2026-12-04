package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2206254958 = struct {
	P_actual   *Constructor_Data_Maybe_Just[[]int64]
	P_expected *Constructor_Data_Maybe_Just[[]int64]
}

type GRec_Main_29701614 = struct {
	P_actual   gopurs_runtime.Value
	P_expected gopurs_runtime.Value
}

type GRec_Main_3065610408 = struct {
	P_value int64
}

type GRec_Main_885756974 = struct {
	P_actual   []int64
	P_expected []int64
}

var cache_Main_valueIsSymbol gopurs_runtime.Value
var once_Main_valueIsSymbol sync.Once

func Get_Main_valueIsSymbol() gopurs_runtime.Value {
	once_Main_valueIsSymbol.Do(func() {
		cache_Main_valueIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("value", 5)
		}))
	})
	return cache_Main_valueIsSymbol
}

var cache_Main_eqEither gopurs_runtime.Value
var once_Main_eqEither sync.Once

func Get_Main_eqEither() gopurs_runtime.Value {
	once_Main_eqEither.Do(func() {
		cache_Main_eqEither = Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))))
	})
	return cache_Main_eqEither
}

var cache_Main_showEither gopurs_runtime.Value
var once_Main_showEither sync.Once

func Get_Main_showEither() gopurs_runtime.Value {
	once_Main_showEither.Do(func() {
		cache_Main_showEither = Call_Data_Either_showEither(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}, Call_Data_Show_showArray(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main_showEither
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main_showArray
}

var cache_Main_eqMaybe gopurs_runtime.Value
var once_Main_eqMaybe sync.Once

func Get_Main_eqMaybe() gopurs_runtime.Value {
	once_Main_eqMaybe.Do(func() {
		cache_Main_eqMaybe = Call_Data_Maybe_eqMaybe(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main_eqMaybe
}

var cache_Main_showMaybe gopurs_runtime.Value
var once_Main_showMaybe sync.Once

func Get_Main_showMaybe() gopurs_runtime.Value {
	once_Main_showMaybe.Do(func() {
		cache_Main_showMaybe = Call_Data_Maybe_showMaybe(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main_showMaybe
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
				_ = traverseEither_output_2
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
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_2)})}
			})
		}()
	})
	return cache_Main_worker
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

func Get_Main_produced() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_produced)
}

func Get_Main_input() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(calls_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.IntArray(Call_Main_input(calls_0_box))
	})
}

func Get_Main_generic() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictApplicative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_generic(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.IntArray([]int64{}))
		calls_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither())), BoxRec_Main_29701614(GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_1_1, []int64{int64(3), int64(7), int64(2), int64(9)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{struct {
				P_value int64
			}{int64(6)}, struct {
				P_value int64
			}{int64(14)}, struct {
				P_value int64
			}{int64(4)}, struct {
				P_value int64
			}{int64(18)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		refRd_st_5 := gopurs_runtime.AsEffectRef(calls_1_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		actual_3_4 := refRd_val_5
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_3_4), []int64{int64(3), int64(7), int64(2), int64(9)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		refWr_st_7 := gopurs_runtime.AsEffectRef(calls_1_1)
		refWr_st_7.Mu.Lock()
		refWr_st_7.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_7.Mu.Unlock()
		_dollar___unused_5_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither())), BoxRec_Main_29701614(GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_1_1, []int64{int64(3), int64(-1), int64(8), int64(-2), int64(9)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("-1", 2)})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_8
		refRd_st_11 := gopurs_runtime.AsEffectRef(calls_1_1)
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		actual_6_10 := refRd_val_11
		_dollar___unused_6_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_6_10), []int64{int64(3), int64(-1), int64(8), int64(-2), int64(9)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_9
		refWr_st_13 := gopurs_runtime.AsEffectRef(calls_1_1)
		refWr_st_13.Mu.Lock()
		refWr_st_13.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_13.Mu.Unlock()
		_dollar___unused_8_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither())), BoxRec_Main_29701614(GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_1_1, []int64{})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(nil)})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_14
		refRd_st_17 := gopurs_runtime.AsEffectRef(calls_1_1)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		actual_9_16 := refRd_val_17
		_dollar___unused_9_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_9_16), []int64{}}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_15
		traverseEither_arg_19 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
		_ = traverseEither_arg_19
		traverseEither_arg_20 := Get_Data_Either_applicativeEither()
		_ = traverseEither_arg_20
		traverseEither_arg_21 := Call_Main_produced(calls_1_1)
		_ = traverseEither_arg_21
		held_10_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(traverseEither_input_22 gopurs_runtime.Value) gopurs_runtime.Value {
			traverseEither_values_22 := gopurs_runtime.ArrayValues(traverseEither_input_22)
			traverseEither_output_22 := make([]gopurs_runtime.Value, len(traverseEither_values_22))
			_ = traverseEither_output_22
			traverseEither_firstError_22 := gopurs_runtime.Value{}
			traverseEither_failed_22 := false
			for traverseEither_index_22, traverseEither_value_22 := range traverseEither_values_22 {
				traverseEither_result_22 := gopurs_runtime.Apply(traverseEither_arg_21, traverseEither_value_22)
				if traverseEither_result_22.Type == 9 && traverseEither_result_22.IntVal == 2465973597 {
					traverseEither_output_22[traverseEither_index_22] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_22.UnsafePtr).V0
				} else {
					if traverseEither_result_22.Type == 9 && traverseEither_result_22.IntVal == 3711209382 {
						if !(traverseEither_failed_22) {
							traverseEither_firstError_22 = traverseEither_result_22
							traverseEither_failed_22 = true
						}
					} else {
						panic("Failed pattern match")
					}
				}
			}
			if traverseEither_failed_22 {
				return traverseEither_firstError_22
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_22)})}
		}))
		refRd_st_25 := gopurs_runtime.AsEffectRef(calls_1_1)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		actual_11_24 := refRd_val_25
		_dollar___unused_11_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_11_24), []int64{int64(200)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_23
		refRd_st_27 := gopurs_runtime.AsEffectRef(held_10_18)
		refRd_st_27.Mu.Lock()
		refRd_val_27 := refRd_st_27.Val
		refRd_st_27.Mu.Unlock()
		callback_12_26 := refRd_val_27
		_dollar___unused_13_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither())), BoxRec_Main_29701614(GRec_Main_29701614{gopurs_runtime.Apply(callback_12_26, gopurs_runtime.IntArray([]int64{int64(6)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{struct {
				P_value int64
			}{int64(6)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_28
		_dollar___unused_14_29 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither())), BoxRec_Main_29701614(GRec_Main_29701614{gopurs_runtime.Apply(callback_12_26, gopurs_runtime.IntArray([]int64{int64(7)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{struct {
				P_value int64
			}{int64(7)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_29
		refRd_st_32 := gopurs_runtime.AsEffectRef(calls_1_1)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		actual_15_31 := refRd_val_32
		_dollar___unused_15_30 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_15_31), []int64{int64(200), int64(6), int64(7)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_30
		refWr_st_34 := gopurs_runtime.AsEffectRef(calls_1_1)
		refWr_st_34.Mu.Lock()
		refWr_st_34.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_34.Mu.Unlock()
		traverseEither_arg_36 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
		_ = traverseEither_arg_36
		traverseEither_arg_37 := Get_Data_Either_applicativeEither()
		_ = traverseEither_arg_37
		traverseEither_arg_38 := Call_Main_produced(calls_1_1)
		_ = traverseEither_arg_38
		traverseEither_arg_39 := Call_Main_input(calls_1_1)
		_ = traverseEither_arg_39
		_dollar___unused_17_35 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither())), BoxRec_Main_29701614(GRec_Main_29701614{func() gopurs_runtime.Value {
			traverseEither_values_40 := traverseEither_arg_39
			traverseEither_output_40 := make([]gopurs_runtime.Value, len(traverseEither_values_40))
			_ = traverseEither_output_40
			traverseEither_firstError_40 := gopurs_runtime.Value{}
			traverseEither_failed_40 := false
			for traverseEither_index_40, traverseEither_value_40 := range traverseEither_values_40 {
				traverseEither_result_40 := gopurs_runtime.Apply(traverseEither_arg_38, gopurs_runtime.Int(traverseEither_value_40))
				if traverseEither_result_40.Type == 9 && traverseEither_result_40.IntVal == 2465973597 {
					traverseEither_output_40[traverseEither_index_40] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_40.UnsafePtr).V0
				} else {
					if traverseEither_result_40.Type == 9 && traverseEither_result_40.IntVal == 3711209382 {
						if !(traverseEither_failed_40) {
							traverseEither_firstError_40 = traverseEither_result_40
							traverseEither_failed_40 = true
						}
					} else {
						panic("Failed pattern match")
					}
				}
			}
			if traverseEither_failed_40 {
				return traverseEither_firstError_40
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_40)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{struct {
				P_value int64
			}{int64(4)}, struct {
				P_value int64
			}{int64(5)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_35
		refRd_st_43 := gopurs_runtime.AsEffectRef(calls_1_1)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		actual_18_42 := refRd_val_43
		_dollar___unused_18_41 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_18_42), []int64{int64(200), int64(300), int64(4), int64(5)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_18_41
		savedWorker_19_44 := gopurs_runtime.NewEffectRef(Get_Main_worker())
		refRd_st_46 := gopurs_runtime.AsEffectRef(savedWorker_19_44)
		refRd_st_46.Mu.Lock()
		refRd_val_46 := refRd_st_46.Val
		refRd_st_46.Mu.Unlock()
		useWorker_20_45 := refRd_val_46
		_dollar___unused_21_47 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither())), BoxRec_Main_29701614(GRec_Main_29701614{gopurs_runtime.Apply2(useWorker_20_45, gopurs_runtime.Func(func(value_21 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict1("value", value_21)})}
		}), gopurs_runtime.IntArray([]int64{int64(10)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{struct {
				P_value int64
			}{int64(10)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_47
		_dollar___unused_22_48 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqMaybe()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showMaybe())), BoxRec_Main_2206254958(GRec_Main_2206254958{Rebox_Main_3094389156_1495236409(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply2(Call_Main_generic(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe())), gopurs_runtime.Func(func(value_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(gopurs_runtime.IntAdd(value_22.IntVal, int64(1)))})}
		}), gopurs_runtime.IntArray([]int64{int64(1), int64(2)})))), (&Constructor_Data_Maybe_Just[[]int64]{1, []int64{int64(2), int64(3)}})}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_48
		_dollar___unused_23_49 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqMaybe()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showMaybe())), BoxRec_Main_2206254958(GRec_Main_2206254958{Rebox_Main_3094389156_1495236409(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply2(Call_Main_generic(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe())), gopurs_runtime.Func(func(value_23 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t50 gopurs_runtime.Value
			{
				if (value_23.IntVal) < (int64(0)) {
					__t50 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
					goto end_branch_50
				}
			}
			{
				__t50 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: value_23})}
			}
		end_branch_50:
			return __t50
		}), gopurs_runtime.IntArray([]int64{int64(1), int64(-1), int64(2)})))), Rebox_Main_3094389156_1495236409(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_23_49
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_track(calls_0 gopurs_runtime.Value, value_1 int64) int64 {
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{value_1}))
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
		V1 GRec_Main_3065610408
		V2 bool
	} { observed_3_2 := Call_Main_track(calls_0, value_2); _ = observed_3_2; var __t3 struct {
		V0 string
		V1 struct {
			P_value int64
		}
		V2 bool
	}; {
		if (observed_3_2) < (int64(0)) {
			__t3 = struct {
				V0 string
				V1 GRec_Main_3065610408
				V2 bool
			}{Data_Show_ShowIntImpl(observed_3_2), struct {
				P_value int64
			}{}, false}
			goto end_branch_3
		}
	}; {
		__t3 = struct {
			V0 string
			V1 GRec_Main_3065610408
			V2 bool
		}{"", GRec_Main_3065610408{func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMul(guardedLeft, guardedRight)
		}(observed_3_2, int64(2))}, true}
	}; end_branch_3:
	return __t3 }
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
		_ = traverseEither_output_6
		traverseEither_firstError_6 := gopurs_runtime.Value{}
		traverseEither_failed_6 := false
		for traverseEither_index_6, traverseEither_value_6 := range traverseEither_values_6 {
			traverseEither_result_6 := traverseEither_arg_4(traverseEither_value_6)
			_ = traverseEither_result_6
			if traverseEither_result_6.V2 {
				traverseEither_output_6[traverseEither_index_6] = func() gopurs_runtime.Value {
					orig := traverseEither_result_6.V1
					_ = orig
					return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
				}()
			} else {
				if !traverseEither_result_6.V2 {
					if !(traverseEither_failed_6) {
						traverseEither_firstError_6 = func() gopurs_runtime.Value {
							_v := traverseEither_result_6
							if _v.V2 {
								return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
									orig := _v.V1
									_ = orig
									return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
								}()})}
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
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_6)})}
	}(); if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
		return struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		}{V0: "", V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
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
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{int64(200)}))
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return gopurs_runtime.Func(func(value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(Call_Main_track(calls_0, value_3.IntVal)))})}
		})
	}))
}

func Call_Main_input(calls_0 gopurs_runtime.Value) []int64 {
	return gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{int64(300)}))
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return gopurs_runtime.IntArray([]int64{int64(4), int64(5)})
	})))
}

func Call_Main_generic(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(dictApplicative_0)})
}

func Rebox_Main_1386611502_1469227923(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]int64])(unsafe.Pointer(in))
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

func Rebox_Main_1386611502_2682098930(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[[]int64]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[[]int64]])(unsafe.Pointer(in))
}

func Rebox_Main_1439734649_649684152(in *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) *Constructor_Control_Applicative_Applicative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Control_Applicative_Applicative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Main_1495236409_3094389156(in *Constructor_Data_Maybe_Just[[]int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.IntArray(in.V0)
	return out
}

func Rebox_Main_3094389156_1495236409(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[[]int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[[]int64]{}
	out.V0 = gopurs_runtime.UnboxIntArray(in.V0)
	return out
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1888010770(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[[]int64]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[[]int64]])(unsafe.Pointer(in))
}

func BoxRec_Main_2206254958(orig GRec_Main_2206254958) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_1495236409_3094389156(orig.P_actual))}, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_1495236409_3094389156(orig.P_expected))})
}

func BoxRec_Main_29701614(orig GRec_Main_29701614) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", orig.P_actual, orig.P_expected)
}

func BoxRec_Main_885756974(orig GRec_Main_885756974) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.IntArray(orig.P_actual), gopurs_runtime.IntArray(orig.P_expected))
}
