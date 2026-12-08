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

var cache_Main_traverse gopurs_runtime.Value
var once_Main_traverse sync.Once

func Get_Main_traverse() gopurs_runtime.Value {
	once_Main_traverse.Do(func() {
		cache_Main_traverse = gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3
	})
	return cache_Main_traverse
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
			__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))))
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

var cache_Main_eqMaybe gopurs_runtime.Value
var once_Main_eqMaybe sync.Once

func Get_Main_eqMaybe() gopurs_runtime.Value {
	once_Main_eqMaybe.Do(func() {
		cache_Main_eqMaybe = func() gopurs_runtime.Value {
			__local_var_0_0 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1888010770_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[[]int64]]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if x_1.Type == 9 && x_1.IntVal == 930809136 && x_1.UnsafePtr == nil {
						__t1 = gopurs_runtime.Bool((y_2.Type == 9 && y_2.IntVal == 930809136 && y_2.UnsafePtr == nil))
						goto end_branch_1
					}
				}
				__t1 = Call_Main___gopurs_cold_branch_1(__local_var_0_0, x_1, y_2)
			end_branch_1:
				return __t1
			})})))}
		}()
	})
	return cache_Main_eqMaybe
}

var cache_Main_showMaybe gopurs_runtime.Value
var once_Main_showMaybe sync.Once

func Get_Main_showMaybe() gopurs_runtime.Value {
	once_Main_showMaybe.Do(func() {
		cache_Main_showMaybe = func() gopurs_runtime.Value {
			__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2682098930_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[[]int64]]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 930809136 && v_1.UnsafePtr != nil {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(__local_var_0_0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if v_1.Type == 9 && v_1.IntVal == 930809136 && v_1.UnsafePtr == nil {
						__t1 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})})))}
		}()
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

func Get_Main_generic__3775999052() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_1495236409_3094389156(Call_Main_generic__3775999052(__eta_norm_1_0_box, gopurs_runtime.UnboxIntArray(__eta_norm_0_1_box))))}
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		calls_0_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		_dollar___unused_1_1 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3337305958("", GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_0_0, []int64{int64(3), int64(7), int64(2), int64(9)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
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
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		refRd_st_4 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		actual_2_3 := refRd_val_4
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_2_3), []int64{int64(3), int64(7), int64(2), int64(9)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		refWr_st_6 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_6.Mu.Lock()
		refWr_st_6.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_6.Mu.Unlock()
		_dollar___unused_4_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3337305958("", GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_0_0, []int64{int64(3), int64(-1), int64(8), int64(-2), int64(9)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("-1", 2)}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_7
		refRd_st_10 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		actual_5_9 := refRd_val_10
		_dollar___unused_5_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_5_9), []int64{int64(3), int64(-1), int64(8), int64(-2), int64(9)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_8
		refWr_st_12 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_12.Mu.Lock()
		refWr_st_12.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_12.Mu.Unlock()
		_dollar___unused_7_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3337305958("", GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_0_0, []int64{})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_13
		refRd_st_16 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		actual_8_15 := refRd_val_16
		_dollar___unused_8_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_8_15), []int64{}}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_14
		traverseEither_arg_18 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
		_ = traverseEither_arg_18
		traverseEither_arg_19 := Get_Data_Either_applicativeEither()
		_ = traverseEither_arg_19
		traverseEither_arg_20 := Call_Main_produced(calls_0_0)
		_ = traverseEither_arg_20
		held_9_17 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(traverseEither_input_21 gopurs_runtime.Value) gopurs_runtime.Value {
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
		refRd_st_24 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_24.Mu.Lock()
		refRd_val_24 := refRd_st_24.Val
		refRd_st_24.Mu.Unlock()
		actual_10_23 := refRd_val_24
		_dollar___unused_10_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_10_23), []int64{int64(200)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_22
		refRd_st_26 := gopurs_runtime.AsEffectRef(held_9_17)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		callback_11_25 := refRd_val_26
		_dollar___unused_12_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3337305958("", GRec_Main_29701614{gopurs_runtime.Apply(callback_11_25, gopurs_runtime.IntArray([]int64{int64(6)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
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
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_27
		_dollar___unused_13_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3337305958("", GRec_Main_29701614{gopurs_runtime.Apply(callback_11_25, gopurs_runtime.IntArray([]int64{int64(7)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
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
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_28
		refRd_st_31 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		actual_14_30 := refRd_val_31
		_dollar___unused_14_29 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_14_30), []int64{int64(200), int64(6), int64(7)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_29
		refWr_st_33 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_33.Mu.Lock()
		refWr_st_33.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_33.Mu.Unlock()
		traverseEither_arg_35 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
		_ = traverseEither_arg_35
		traverseEither_arg_36 := Get_Data_Either_applicativeEither()
		_ = traverseEither_arg_36
		traverseEither_arg_37 := Call_Main_produced(calls_0_0)
		_ = traverseEither_arg_37
		traverseEither_arg_38 := Call_Main_input(calls_0_0)
		_ = traverseEither_arg_38
		_dollar___unused_16_34 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3337305958("", GRec_Main_29701614{func() gopurs_runtime.Value {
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
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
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
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_34
		refRd_st_42 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_42.Mu.Lock()
		refRd_val_42 := refRd_st_42.Val
		refRd_st_42.Mu.Unlock()
		actual_17_41 := refRd_val_42
		_dollar___unused_17_40 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_17_41), []int64{int64(200), int64(300), int64(4), int64(5)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_40
		savedWorker_18_43 := gopurs_runtime.NewEffectRef(Get_Main_worker())
		refRd_st_45 := gopurs_runtime.AsEffectRef(savedWorker_18_43)
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		useWorker_19_44 := refRd_val_45
		_dollar___unused_20_46 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3337305958("", GRec_Main_29701614{gopurs_runtime.Apply2(useWorker_19_44, gopurs_runtime.Func(func(value_20 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, value_20)}))}
		}), gopurs_runtime.IntArray([]int64{int64(10)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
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
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_46
		traverseTotal_arg_48 := []int64{int64(1), int64(2)}
		_ = traverseTotal_arg_48
		_dollar___unused_21_47 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1926988870("", GRec_Main_2206254958{func() *Constructor_Data_Maybe_Just[[]int64] {
			traverseTotal_values_49 := traverseTotal_arg_48
			_ = traverseTotal_values_49
			traverseTotal_output_49 := []int64{}
			for traverseTotal_index_49, traverseTotal_value_49 := range traverseTotal_values_49 {
				_ = traverseTotal_index_49
				value_21 := traverseTotal_value_49
				if (traverseTotal_index_49) == (0) {
					traverseTotal_output_49 = make([]int64, len(traverseTotal_values_49))
				}
				traverseTotal_output_49[traverseTotal_index_49] = gopurs_runtime.IntAdd(value_21, int64(1))
			}
			return (&Constructor_Data_Maybe_Just[[]int64]{1, traverseTotal_output_49})
		}(), (&Constructor_Data_Maybe_Just[[]int64]{1, []int64{int64(2), int64(3)}})}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_47
		traverseTotal_arg_51 := []int64{int64(1), int64(-1), int64(2)}
		_ = traverseTotal_arg_51
		_dollar___unused_22_50 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1926988870("", GRec_Main_2206254958{func() *Constructor_Data_Maybe_Just[[]int64] {
			traverseTotal_values_52 := traverseTotal_arg_51
			_ = traverseTotal_values_52
			traverseTotal_output_52 := []int64{}
			for traverseTotal_index_52, traverseTotal_value_52 := range traverseTotal_values_52 {
				_ = traverseTotal_index_52
				value_22 := traverseTotal_value_52
				if (value_22) < (int64(0)) {
					return (*Constructor_Data_Maybe_Just[[]int64])(nil)
				} else {
					if (traverseTotal_index_52) == (0) {
						traverseTotal_output_52 = make([]int64, len(traverseTotal_values_52))
					}
					traverseTotal_output_52[traverseTotal_index_52] = value_22
				}
			}
			return (&Constructor_Data_Maybe_Just[[]int64]{1, traverseTotal_output_52})
		}(), Rebox_Main_3094389156_1495236409(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_50
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_0, "value").IntVal) == (gopurs_runtime.RecordGet(rb_1, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_0
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value, cold_arg_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Bool((cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((cold_arg_2.Type == 9 && cold_arg_2.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_2.UnsafePtr).V0).IntVal) != (0))))
}

//go:noinline
func Call_Main___gopurs_cold_branch_1(cold_arg_0 *Constructor_Data_Eq_Eq[[]int64], cold_arg_1 gopurs_runtime.Value, cold_arg_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Bool((cold_arg_1.Type == 9 && cold_arg_1.IntVal == 930809136 && cold_arg_1.UnsafePtr != nil) && ((cold_arg_2.Type == 9 && cold_arg_2.IntVal == 930809136 && cold_arg_2.UnsafePtr != nil) && ((gopurs_runtime.Apply2(cold_arg_0.V0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_2.UnsafePtr).V0).IntVal) != (0))))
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
		traverseEither_firstError_6 := gopurs_runtime.Value{}
		traverseEither_failed_6 := false
		for traverseEither_index_6, traverseEither_value_6 := range traverseEither_values_6 {
			traverseEither_result_6 := traverseEither_arg_4(traverseEither_value_6)
			_ = traverseEither_result_6
			if traverseEither_result_6.V2 {
				traverseEither_output_6[traverseEither_index_6] = func() gopurs_runtime.Value {
					orig := traverseEither_result_6.V1
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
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
									return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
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
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_6)}))}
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
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(Call_Main_track(calls_0, value_3.IntVal)))}))}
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

func Call_Main_generic__3775999052(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 []int64) *Constructor_Data_Maybe_Just[[]int64] {
	traverseMaybe_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
	_ = traverseMaybe_arg_0
	traverseMaybe_arg_1 := Rebox_Main_1439734649_649684152(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe()))
	_ = traverseMaybe_arg_1
	traverseMaybe_arg_2 := __eta_norm_1_0
	_ = traverseMaybe_arg_2
	traverseMaybe_arg_3 := __eta_norm_0_1
	_ = traverseMaybe_arg_3
	return Rebox_Main_3094389156_1495236409(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		traverseMaybe_values_4 := traverseMaybe_arg_3
		traverseMaybe_output_4 := make([]int64, len(traverseMaybe_values_4))
		traverseMaybe_firstError_4 := gopurs_runtime.Value{}
		traverseMaybe_failed_4 := false
		for traverseMaybe_index_4, traverseMaybe_value_4 := range traverseMaybe_values_4 {
			traverseMaybe_result_4 := gopurs_runtime.Apply(traverseMaybe_arg_2, gopurs_runtime.Int(traverseMaybe_value_4))
			if traverseMaybe_result_4.Type == 9 && traverseMaybe_result_4.IntVal == 930809136 && traverseMaybe_result_4.UnsafePtr != nil {
				traverseMaybe_output_4[traverseMaybe_index_4] = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(traverseMaybe_result_4.UnsafePtr).V0.IntVal
			} else {
				if traverseMaybe_result_4.Type == 9 && traverseMaybe_result_4.IntVal == 930809136 && traverseMaybe_result_4.UnsafePtr == nil {
					if !(traverseMaybe_failed_4) {
						traverseMaybe_firstError_4 = traverseMaybe_result_4
						traverseMaybe_failed_4 = true
					}
				} else {
					panic("Failed pattern match")
				}
			}
		}
		if traverseMaybe_failed_4 {
			return traverseMaybe_firstError_4
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.IntArrayRaw(traverseMaybe_output_4)}))}
	}()))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1439734649_649684152(in *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) *Constructor_Control_Applicative_Applicative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Control_Applicative_Applicative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1495236409_3094389156(in *Constructor_Data_Maybe_Just[[]int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.IntArray(in.V0)
	return out
}

func Rebox_Main_1888010770_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[[]int64]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2682098930_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[[]int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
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

func Rebox_Main_3790796878_1939691112(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_378698611(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]int64])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("value")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("eq")
