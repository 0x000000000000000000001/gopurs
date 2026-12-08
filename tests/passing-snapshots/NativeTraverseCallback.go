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

type GRec_Main_29701614 = struct {
	P_actual   gopurs_runtime.Value
	P_expected gopurs_runtime.Value
}

type GRec_Main_885756974 = struct {
	P_actual   []int64
	P_expected []int64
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
			__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_indexIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))))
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

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		calls_0_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		_dollar___unused_1_1 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3750305446("", GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_0_0, []int64{int64(3), int64(7)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.BoxTypedSlice([]struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(3)}, struct {
			P_index int64
			P_value int64
		}{int64(1), int64(7)}}, BoxRec_Main_1189197899)}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		refRd_st_4 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		actual_2_3 := refRd_val_4
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_2_3), []int64{int64(0), int64(1)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		refWr_st_6 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_6.Mu.Lock()
		refWr_st_6.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_6.Mu.Unlock()
		_dollar___unused_4_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3750305446("", GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_0_0, []int64{int64(-1), int64(8), int64(-2)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("0", 1)}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_7
		refRd_st_10 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		actual_5_9 := refRd_val_10
		_dollar___unused_5_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_5_9), []int64{int64(0), int64(1), int64(2)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_8
		refWr_st_12 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_12.Mu.Lock()
		refWr_st_12.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_12.Mu.Unlock()
		_dollar___unused_7_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3750305446("", GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_0_0, []int64{})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.BoxTypedSlice([]struct {
			P_index int64
			P_value int64
		}{}, BoxRec_Main_1189197899)}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_13
		refRd_st_16 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		actual_8_15 := refRd_val_16
		_dollar___unused_8_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_8_15), []int64{}}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_14
		held_9_17 := gopurs_runtime.NewEffectRef(Call_Main_partial(calls_0_0, int64(10)))
		refRd_st_20 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		actual_10_19 := refRd_val_20
		_dollar___unused_10_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_10_19), []int64{int64(100)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_18
		refRd_st_22 := gopurs_runtime.AsEffectRef(held_9_17)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		callback_11_21 := refRd_val_22
		_dollar___unused_12_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3750305446("", GRec_Main_29701614{gopurs_runtime.Apply(callback_11_21, gopurs_runtime.IntArray([]int64{int64(3)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.BoxTypedSlice([]struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(13)}}, BoxRec_Main_1189197899)}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_23
		_dollar___unused_13_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3750305446("", GRec_Main_29701614{gopurs_runtime.Apply(callback_11_21, gopurs_runtime.IntArray([]int64{int64(7)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.BoxTypedSlice([]struct {
			P_index int64
			P_value int64
		}{struct {
			P_index int64
			P_value int64
		}{int64(0), int64(17)}}, BoxRec_Main_1189197899)}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_24
		refRd_st_27 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_27.Mu.Lock()
		refRd_val_27 := refRd_st_27.Val
		refRd_st_27.Mu.Unlock()
		actual_14_26 := refRd_val_27
		_dollar___unused_14_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_14_26), []int64{int64(100)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_25
		refWr_st_29 := gopurs_runtime.AsEffectRef(calls_0_0)
		refWr_st_29.Mu.Lock()
		refWr_st_29.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_29.Mu.Unlock()
		_dollar___unused_16_30 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3750305446("", GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_staged(calls_0_0, []int64{int64(3), int64(-1), int64(-2)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("1", 1)}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_30
		refRd_st_33 := gopurs_runtime.AsEffectRef(calls_0_0)
		refRd_st_33.Mu.Lock()
		refRd_val_33 := refRd_st_33.Val
		refRd_st_33.Mu.Unlock()
		actual_17_32 := refRd_val_33
		_dollar___unused_17_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3927875206("", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_17_32), []int64{int64(100), int64(101), int64(102)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_31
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
		_ = captured_3_2
		return gopurs_runtime.Func(func(value_4 gopurs_runtime.Value) gopurs_runtime.Value {
			{
				if (value_4.IntVal) < (int64(0)) {
					return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(Data_Show_ShowIntImpl(captured_3_2))}))}
				}
			}
			{
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(captured_3_2), value_4)}))}
			}
		})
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
	} { observed_4_2 := Call_Main_track(calls_0, i_2, value_3); _ = observed_4_2; var __t3 struct {
		V0 string
		V1 struct {
			P_index int64
			P_value int64
		}
		V2 bool
	}; {
		if (observed_4_2) < (int64(0)) {
			__t3 = struct {
				V0 string
				V1 GRec_Main_1189197899
				V2 bool
			}{Data_Show_ShowIntImpl(i_2), struct {
				P_index int64
				P_value int64
			}{}, false}
			goto end_branch_3
		}
	}; {
		__t3 = struct {
			V0 string
			V1 GRec_Main_1189197899
			V2 bool
		}{"", GRec_Main_1189197899{i_2, observed_4_2}, true}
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
			traverseEither_result_6 := traverseEither_arg_4(int64(traverseEither_index_6), traverseEither_value_6)
			if traverseEither_result_6.V2 {
				traverseEither_output_6[traverseEither_index_6] = BoxRec_Main_1189197899(traverseEither_result_6.V1)
			} else {
				if !traverseEither_result_6.V2 {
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
				if !traverseEither_result_4.V2 {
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
