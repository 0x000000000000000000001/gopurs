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

var cache_Main__dollar_dict_6 gopurs_runtime.Value
var once_Main__dollar_dict_6 sync.Once

func Get_Main__dollar_dict_6() gopurs_runtime.Value {
	once_Main__dollar_dict_6.Do(func() {
		cache_Main__dollar_dict_6 = Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))))
	})
	return cache_Main__dollar_dict_6
}

var cache_Main__dollar_dict_11 gopurs_runtime.Value
var once_Main__dollar_dict_11 sync.Once

func Get_Main__dollar_dict_11() gopurs_runtime.Value {
	once_Main__dollar_dict_11.Do(func() {
		cache_Main__dollar_dict_11 = Call_Data_Either_showEither(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}, Call_Data_Show_showArray(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main__dollar_dict_11
}

var cache_Main__dollar_dict_13 gopurs_runtime.Value
var once_Main__dollar_dict_13 sync.Once

func Get_Main__dollar_dict_13() gopurs_runtime.Value {
	once_Main__dollar_dict_13.Do(func() {
		cache_Main__dollar_dict_13 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main__dollar_dict_13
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

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		calls_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		_unused13_2_1 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_6()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_1_0, []int64{int64(3), int64(7)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array2(gopurs_runtime.RecordDict2("index", "value", gopurs_runtime.Int(int64(0)), gopurs_runtime.Int(int64(3))), gopurs_runtime.RecordDict2("index", "value", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(7))))}))}), gopurs_runtime.Value{})
		_ = _unused13_2_1
		refRd_st_3 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		actual_3_2 := refRd_val_3
		_unused23_4_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_13())), gopurs_runtime.RecordDict2("actual", "expected", actual_3_2, gopurs_runtime.IntArray([]int64{int64(0), int64(1)})), gopurs_runtime.Value{})
		_ = _unused23_4_4
		refWr_st_6 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_6.Mu.Lock()
		refWr_st_6.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_6.Mu.Unlock()
		_unused37_6_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_6()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_1_0, []int64{int64(-1), int64(8), int64(-2)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("0", 1)}))}), gopurs_runtime.Value{})
		_ = _unused37_6_7
		refRd_st_9 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		actual_7_8 := refRd_val_9
		_unused47_8_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_13())), gopurs_runtime.RecordDict2("actual", "expected", actual_7_8, gopurs_runtime.IntArray([]int64{int64(0), int64(1), int64(2)})), gopurs_runtime.Value{})
		_ = _unused47_8_10
		refWr_st_12 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_12.Mu.Lock()
		refWr_st_12.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_12.Mu.Unlock()
		_unused62_10_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_6()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_1_0, []int64{})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(nil)}))}), gopurs_runtime.Value{})
		_ = _unused62_10_13
		refRd_st_15 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		actual_11_14 := refRd_val_15
		_unused72_12_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_13())), gopurs_runtime.RecordDict2("actual", "expected", actual_11_14, gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _unused72_12_16
		held_13_17 := gopurs_runtime.NewEffectRef(Call_Main_partial(calls_1_0, int64(10)))
		refRd_st_19 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		actual_14_18 := refRd_val_19
		_unused86_15_20 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_13())), gopurs_runtime.RecordDict2("actual", "expected", actual_14_18, gopurs_runtime.IntArray([]int64{int64(100)})), gopurs_runtime.Value{})
		_ = _unused86_15_20
		refRd_st_22 := gopurs_runtime.AsEffectRef(held_13_17)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		callback_16_21 := refRd_val_22
		_unused99_17_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_6()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(callback_16_21, gopurs_runtime.IntArray([]int64{int64(3)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array1(gopurs_runtime.RecordDict2("index", "value", gopurs_runtime.Int(int64(0)), gopurs_runtime.Int(int64(13))))}))}), gopurs_runtime.Value{})
		_ = _unused99_17_23
		_unused108_18_24 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_6()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(callback_16_21, gopurs_runtime.IntArray([]int64{int64(7)})), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array1(gopurs_runtime.RecordDict2("index", "value", gopurs_runtime.Int(int64(0)), gopurs_runtime.Int(int64(17))))}))}), gopurs_runtime.Value{})
		_ = _unused108_18_24
		refRd_st_26 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		actual_19_25 := refRd_val_26
		_unused118_20_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_13())), gopurs_runtime.RecordDict2("actual", "expected", actual_19_25, gopurs_runtime.IntArray([]int64{int64(100)})), gopurs_runtime.Value{})
		_ = _unused118_20_27
		refWr_st_29 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_29.Mu.Lock()
		refWr_st_29.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_29.Mu.Unlock()
		_unused132_22_30 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_6()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_staged(calls_1_0, []int64{int64(3), int64(-1), int64(-2)})
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.StrWithCodeUnits("1", 1)}))}), gopurs_runtime.Value{})
		_ = _unused132_22_30
		refRd_st_32 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		actual_23_31 := refRd_val_32
		_unused142_24_33 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_13())), gopurs_runtime.RecordDict2("actual", "expected", actual_23_31, gopurs_runtime.IntArray([]int64{int64(100), int64(101), int64(102)})), gopurs_runtime.Value{})
		_ = _unused142_24_33
		__ffi_effect_arg_35 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_35)
	})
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
	traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_TraversableWithIndex_traversableWithIndexArray())
	_ = traverseEither_arg_0
	traverseEither_arg_1 := Get_Data_Either_applicativeEither()
	_ = traverseEither_arg_1
	traverseEither_arg_4 := func(i_2 int64, value_3 int64) struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	} { observed_4_2 := Call_Main_track(calls_0, i_2, value_3); _ = observed_4_2; {
		if (observed_4_2) < (int64(0)) {
			return struct {
				V0 string
				V1 gopurs_runtime.Value
				V2 bool
			}{Data_Show_ShowIntImpl(i_2), gopurs_runtime.Value{}, false}
		}
	}; {
		return struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		}{"", gopurs_runtime.RecordDict2("index", "value", gopurs_runtime.Int(i_2), gopurs_runtime.Int(observed_4_2)), true}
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

func Call_Main_partial(calls_0 gopurs_runtime.Value, offset_1 int64) gopurs_runtime.Value {
	captured_2_0 := Call_Main_track(calls_0, int64(100), offset_1)
	traverseEither_arg_1 := gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_TraversableWithIndex_traversableWithIndexArray())
	_ = traverseEither_arg_1
	traverseEither_arg_2 := Get_Data_Either_applicativeEither()
	_ = traverseEither_arg_2
	traverseEither_arg_3 := func(i_3 int64, value_4 gopurs_runtime.Value) struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	} { return struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	}{"", gopurs_runtime.RecordDict2("index", "value", gopurs_runtime.Int(i_3), gopurs_runtime.Int(gopurs_runtime.IntAdd(value_4.IntVal, captured_2_0))), true} }
	_ = traverseEither_arg_3
	return gopurs_runtime.Func(func(traverseEither_input_4 gopurs_runtime.Value) gopurs_runtime.Value {
		traverseEither_values_4 := gopurs_runtime.ArrayValues(traverseEither_input_4)
		traverseEither_output_4 := make([]gopurs_runtime.Value, len(traverseEither_values_4))
		traverseEither_firstError_4 := gopurs_runtime.Value{}
		traverseEither_failed_4 := false
		for traverseEither_index_4, traverseEither_value_4 := range traverseEither_values_4 {
			traverseEither_result_4 := traverseEither_arg_3(int64(traverseEither_index_4), traverseEither_value_4)
			if traverseEither_result_4.V2 {
				traverseEither_output_4[traverseEither_index_4] = traverseEither_result_4.V1
			} else {
				if !(traverseEither_result_4.V2) {
					if !(traverseEither_failed_4) {
						traverseEither_firstError_4 = func() gopurs_runtime.Value {
							_v := traverseEither_result_4
							if _v.V2 {
								return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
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
	traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_TraversableWithIndex_TraversableWithIndex[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_TraversableWithIndex_traversableWithIndexArray())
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
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict2("index", "value", gopurs_runtime.Int(captured_3_2), value_4)}))}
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
