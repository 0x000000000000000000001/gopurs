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
			return gopurs_runtime.StrWithCodeUnits("stream", 6)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = Call_Data_List_Types_eqList(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main__dollar_dict_1
}

var cache_Main__dollar_dict_3 gopurs_runtime.Value
var once_Main__dollar_dict_3 sync.Once

func Get_Main__dollar_dict_3() gopurs_runtime.Value {
	once_Main__dollar_dict_3.Do(func() {
		cache_Main__dollar_dict_3 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("errors", 6)
		})}))}
	})
	return cache_Main__dollar_dict_3
}

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("position", 8)
		})}))}
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("line", 4)
		})}))}
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_dict_7 gopurs_runtime.Value
var once_Main__dollar_dict_7 sync.Once

func Get_Main__dollar_dict_7() gopurs_runtime.Value {
	once_Main__dollar_dict_7.Do(func() {
		cache_Main__dollar_dict_7 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("column", 6)
		})}))}
	})
	return cache_Main__dollar_dict_7
}

var cache_Main__dollar_dict_11 gopurs_runtime.Value
var once_Main__dollar_dict_11 sync.Once

func Get_Main__dollar_dict_11() gopurs_runtime.Value {
	once_Main__dollar_dict_11.Do(func() {
		cache_Main__dollar_dict_11 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("error", 5)
		})}))}
	})
	return cache_Main__dollar_dict_11
}

var cache_Main__dollar_dict_16 gopurs_runtime.Value
var once_Main__dollar_dict_16 sync.Once

func Get_Main__dollar_dict_16() gopurs_runtime.Value {
	once_Main__dollar_dict_16.Do(func() {
		cache_Main__dollar_dict_16 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("consumed", 8)
		})}))}
	})
	return cache_Main__dollar_dict_16
}

var cache_Main__dollar_cse_53 gopurs_runtime.Value
var once_Main__dollar_cse_53 sync.Once

func Get_Main__dollar_cse_53() gopurs_runtime.Value {
	once_Main__dollar_cse_53.Do(func() {
		cache_Main__dollar_cse_53 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})))), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}))
	})
	return cache_Main__dollar_cse_53
}

var cache_Main__dollar_dict_19 gopurs_runtime.Value
var once_Main__dollar_dict_19 sync.Once

func Get_Main__dollar_dict_19() gopurs_runtime.Value {
	once_Main__dollar_dict_19.Do(func() {
		cache_Main__dollar_dict_19 = Call_Data_List_Types_showList(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main__dollar_dict_19
}

var cache_Main__dollar_dict_27 gopurs_runtime.Value
var once_Main__dollar_dict_27 sync.Once

func Get_Main__dollar_dict_27() gopurs_runtime.Value {
	once_Main__dollar_dict_27.Do(func() {
		cache_Main__dollar_dict_27 = Call_Data_Show_showArray(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})))
	})
	return cache_Main__dollar_dict_27
}

var cache_Main__dollar_dict_31 gopurs_runtime.Value
var once_Main__dollar_dict_31 sync.Once

func Get_Main__dollar_dict_31() gopurs_runtime.Value {
	once_Main__dollar_dict_31.Do(func() {
		cache_Main__dollar_dict_31 = Call_Data_Tuple_eqTuple(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}))))
	})
	return cache_Main__dollar_dict_31
}

var cache_Main__dollar_dict_32 gopurs_runtime.Value
var once_Main__dollar_dict_32 sync.Once

func Get_Main__dollar_dict_32() gopurs_runtime.Value {
	once_Main__dollar_dict_32.Do(func() {
		cache_Main__dollar_dict_32 = Call_Data_Tuple_showTuple(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_27()))})
	})
	return cache_Main__dollar_dict_32
}

var cache_Main__dollar_dict_33 gopurs_runtime.Value
var once_Main__dollar_dict_33 sync.Once

func Get_Main__dollar_dict_33() gopurs_runtime.Value {
	once_Main__dollar_dict_33.Do(func() {
		cache_Main__dollar_dict_33 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("extra", 5)
		})}))}
	})
	return cache_Main__dollar_dict_33
}

var cache_Main__dollar_cse_71 gopurs_runtime.Value
var once_Main__dollar_cse_71 sync.Once

func Get_Main__dollar_cse_71() gopurs_runtime.Value {
	once_Main__dollar_cse_71.Do(func() {
		cache_Main__dollar_cse_71 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}))
	})
	return cache_Main__dollar_cse_71
}

func Get_Main_throughCallback() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_throughCallback)
}

func Get_Main_nativeResult() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(state_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_nativeResult(state_0_box)
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
		}()
	})
}

func Get_Main_setConsumed() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_setConsumed)
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		transformRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(state_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate2(state_0, "consumed", gopurs_runtime.Bool(true), "errors", gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(state_0, "errors")), gopurs_runtime.RecordDict2("error", "position", gopurs_runtime.StrWithCodeUnits("λ😀", 3), gopurs_runtime.RecordDict2("column", "line", gopurs_runtime.Int(int64(-2147483648)), gopurs_runtime.Int(int64(2147483647)))))))
		}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(transformRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		transform_2_1 := refRd_val_2
		originalRef_3_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict3("consumed", "errors", "stream", gopurs_runtime.Bool(false), gopurs_runtime.Array(nil), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(7)), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(9)), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})}))}))
		refRd_st_5 := gopurs_runtime.AsEffectRef(originalRef_3_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		original_4_4 := refRd_val_5
		result_5_6 := Call_Main_throughCallback(transform_2_1, original_4_4)
		_unused36_6_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "errors")
		}(result_5_6)))), gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{})
		_ = _unused36_6_7
		_unused43_7_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "consumed")
		}(result_5_6), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _unused43_7_8
		refRd_st_10 := gopurs_runtime.AsEffectRef(originalRef_3_3)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		preserved_8_9 := refRd_val_10
		_unused52_9_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_cse_53()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_27()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", preserved_8_9, original_4_4), gopurs_runtime.Value{})
		_ = _unused52_9_11
		_unused59_10_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(original_4_4, "consumed"), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused59_10_12
		_unused67_11_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_27())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(original_4_4, "errors"), gopurs_runtime.Array(nil)), gopurs_runtime.Value{})
		_ = _unused67_11_13
		_unused78_12_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_31()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_32())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_nativeResult(result_5_6)
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "stream")
		}(result_5_6), func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "errors")
		}(result_5_6)}))}), gopurs_runtime.Value{})
		_ = _unused78_12_14
		_unused89_13_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_31()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_32())), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_nativeResult(gopurs_runtime.RecordDict3("consumed", "errors", "stream", gopurs_runtime.Bool(false), gopurs_runtime.Array(nil), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}))
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}, gopurs_runtime.Array(nil)}))}), gopurs_runtime.Value{})
		_ = _unused89_13_15
		callbackRef_14_16 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(flag_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate1(original_4_4, "consumed", flag_14)
		}))
		refRd_st_18 := gopurs_runtime.AsEffectRef(callbackRef_14_16)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		callback_15_17 := refRd_val_18
		_unused109_16_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_15_17, gopurs_runtime.Bool(true)), "consumed"), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _unused109_16_19
		_unused116_17_20 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_15_17, gopurs_runtime.Bool(false)), "consumed"), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _unused116_17_20
		_unused125_18_21 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_19())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_15_17, gopurs_runtime.Bool(true)), "stream"), gopurs_runtime.RecordGet(original_4_4, "stream")), gopurs_runtime.Value{})
		_ = _unused125_18_21
		_unused131_19_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_cse_71()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordDict2("consumed", "extra", gopurs_runtime.Bool(true), gopurs_runtime.StrWithCodeUnits("preserved", 9)), gopurs_runtime.RecordDict2("consumed", "extra", gopurs_runtime.Bool(true), gopurs_runtime.StrWithCodeUnits("preserved", 9))), gopurs_runtime.Value{})
		_ = _unused131_19_22
		__ffi_effect_arg_24 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_24)
	})
}

func Call_Main_throughCallback(transform_0 gopurs_runtime.Value, original_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(transform_0, gopurs_runtime.Apply(transform_0, original_1))
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("consumed", "errors", "stream")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_0
}

func Call_Main_nativeResult(state_0 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
} {
	return struct {
		V0 gopurs_runtime.Value
		V1 gopurs_runtime.Value
	}{func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
			_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
			if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
				return _d.V2
			}
		}
		return gopurs_runtime.RecordGet(_rec, "stream")
	}(state_0), func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
			_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
			if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
				return _d.V1
			}
		}
		return gopurs_runtime.RecordGet(_rec, "errors")
	}(state_0)}
}

func Call_Main_setConsumed(row_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordUpdate1(row_0, "consumed", gopurs_runtime.Bool(true))
}
