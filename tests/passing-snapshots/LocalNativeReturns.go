package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2044994929 = struct {
	P_keep  bool
	P_value int64
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRec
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

var cache_Main_keepIsSymbol gopurs_runtime.Value
var once_Main_keepIsSymbol sync.Once

func Get_Main_keepIsSymbol() gopurs_runtime.Value {
	once_Main_keepIsSymbol.Do(func() {
		cache_Main_keepIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("keep", 4)
		}))
	})
	return cache_Main_keepIsSymbol
}

var cache_Main_eqRowCons gopurs_runtime.Value
var once_Main_eqRowCons sync.Once

func Get_Main_eqRowCons() gopurs_runtime.Value {
	once_Main_eqRowCons.Do(func() {
		cache_Main_eqRowCons = func() gopurs_runtime.Value {
			orig := struct {
				P_eqRecord gopurs_runtime.Value
			}{gopurs_runtime.Func3(func(v_0 gopurs_runtime.Value, ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "keep").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "keep").IntVal) != (0))) && ((gopurs_runtime.RecordGet(ra_1, "value").IntVal) == (gopurs_runtime.RecordGet(rb_2, "value").IntVal)))
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_eqRecord)
		}()
	})
	return cache_Main_eqRowCons
}

func Call_Main_eqRec1___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (((gopurs_runtime.RecordGet(ra_0, "keep").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_1, "keep").IntVal) != (0))) && ((gopurs_runtime.RecordGet(ra_0, "value").IntVal) == (gopurs_runtime.RecordGet(rb_1, "value").IntVal))
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqRec1___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqRec1
}

var cache_Main_showRecord gopurs_runtime.Value
var once_Main_showRecord sync.Once

func Get_Main_showRecord() gopurs_runtime.Value {
	once_Main_showRecord.Do(func() {
		cache_Main_showRecord = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main_showRecord
}

var cache_Main_showRecordFieldsCons gopurs_runtime.Value
var once_Main_showRecordFieldsCons sync.Once

func Get_Main_showRecordFieldsCons() gopurs_runtime.Value {
	once_Main_showRecordFieldsCons.Do(func() {
		cache_Main_showRecordFieldsCons = Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main_showRecordFieldsCons
}

var cache_Main_showRecord1 gopurs_runtime.Value
var once_Main_showRecord1 sync.Once

func Get_Main_showRecord1() gopurs_runtime.Value {
	once_Main_showRecord1.Do(func() {
		cache_Main_showRecord1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main_showRecord1
}

func Call_Main_eqList___eq(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) bool {
	return Call_Main___gopurs_localrec_1(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_1), true)
}

var cache_Main_eqList gopurs_runtime.Value
var once_Main_eqList sync.Once

func Get_Main_eqList() gopurs_runtime.Value {
	once_Main_eqList.Do(func() {
		cache_Main_eqList = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqList___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqList
}

var cache_Main_showList gopurs_runtime.Value
var once_Main_showList sync.Once

func Get_Main_showList() gopurs_runtime.Value {
	once_Main_showList.Do(func() {
		cache_Main_showList = func() gopurs_runtime.Value {
			show_0_0 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
			_ = show_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_4223843644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[GRec_Main_2044994929]]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 1358893437 && v_1.UnsafePtr == nil {
						__t1 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
						goto end_branch_1
					}
				}
				__t1 = Call_Main___gopurs_cold_branch_2(show_0_0, v_1)
			end_branch_1:
				return __t1
			})})))}
		}()
	})
	return cache_Main_showList
}

func Get_Main_keepItems() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(Call_Main_keepItems(Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_0_3_box)))))}
	})
}

//go:noinline
func Get_Main_checkRecordReturns() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(40)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		__local_var_3_3 := GRec_Main_2044994929{true, int64(42)}
		__local_var_4_4 := GRec_Main_2044994929{true, gopurs_runtime.IntAdd(seed_2_1.IntVal, int64(2))}
		result_5_5 := (__local_var_4_4.P_value) == (__local_var_3_3.P_value)
		_ = result_5_5
		__callback_fn_7 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_8 := __local_var_3_3
		__callback_fn_9 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_10 := __local_var_4_4
		message_6_6 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2044994929) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_8)
			}
			return gopurs_runtime.Apply(__callback_fn_7, BoxRec_Main_2044994929(__callback_arg_8))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2044994929) gopurs_runtime.Value](__callback_fn_7)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_2044994929) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_10)
			}
			return gopurs_runtime.Apply(__callback_fn_9, BoxRec_Main_2044994929(__callback_arg_10))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2044994929) gopurs_runtime.Value](__callback_fn_9)).StrVal())
		__local_var_7_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_6))
		_ = __local_var_7_11
		var __t14 gopurs_runtime.Value
		if (result_5_5) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_7_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_dollar___unused_8_13 := __t14
		_ = _dollar___unused_8_13
		__ffi_effect_arg_16 := message_6_6
		__ffi_effect_arg_17 := result_5_5
		_dollar___unused_8_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		_ = _dollar___unused_8_12
		makerRef_9_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(offset_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool((offset_9.IntVal) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_1.IntVal, offset_9.IntVal)))
		}))
		refRd_st_20 := gopurs_runtime.AsEffectRef(makerRef_9_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		maker_10_19 := refRd_val_20
		__local_var_11_21 := GRec_Main_2044994929{true, int64(45)}
		__local_var_12_22 := gopurs_runtime.Apply(maker_10_19, gopurs_runtime.Int(int64(5)))
		result_13_23 := ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_5()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "keep")
		}(__local_var_12_22).IntVal) != (0)) && ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_5()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "value")
		}(__local_var_12_22).IntVal) == (__local_var_11_21.P_value))
		_ = result_13_23
		__callback_fn_25 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_26 := __local_var_11_21
		__callback_fn_27 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_28 := __local_var_12_22
		message_14_24 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2044994929) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_26)
			}
			return gopurs_runtime.Apply(__callback_fn_25, BoxRec_Main_2044994929(__callback_arg_26))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2044994929) gopurs_runtime.Value](__callback_fn_25)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_27, __callback_arg_28).StrVal())
		__local_var_15_29 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_24))
		_ = __local_var_15_29
		var __t32 gopurs_runtime.Value
		if (result_13_23) != (true) {
			__t32 = gopurs_runtime.Apply(__local_var_15_29, gopurs_runtime.Value{})
		} else {
			__t32 = Get_Data_Unit_unit()
		}
		_dollar___unused_16_31 := __t32
		_ = _dollar___unused_16_31
		__ffi_effect_arg_34 := message_14_24
		__ffi_effect_arg_35 := result_13_23
		_dollar___unused_16_30 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_34, __ffi_effect_arg_35)
		_ = _dollar___unused_16_30
		__local_var_17_36 := GRec_Main_2044994929{false, int64(39)}
		__local_var_18_37 := gopurs_runtime.Apply(maker_10_19, gopurs_runtime.Int(int64(-1)))
		result_19_38 := (((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_5()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "keep")
		}(__local_var_18_37).IntVal) != (0)) != (true)) && ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_5()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "value")
		}(__local_var_18_37).IntVal) == (__local_var_17_36.P_value))
		_ = result_19_38
		__callback_fn_40 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_41 := __local_var_17_36
		__callback_fn_42 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_43 := __local_var_18_37
		message_20_39 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2044994929) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_41)
			}
			return gopurs_runtime.Apply(__callback_fn_40, BoxRec_Main_2044994929(__callback_arg_41))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2044994929) gopurs_runtime.Value](__callback_fn_40)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_42, __callback_arg_43).StrVal())
		__local_var_21_44 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_39))
		_ = __local_var_21_44
		var __t47 gopurs_runtime.Value
		if (result_19_38) != (true) {
			__t47 = gopurs_runtime.Apply(__local_var_21_44, gopurs_runtime.Value{})
		} else {
			__t47 = Get_Data_Unit_unit()
		}
		_dollar___unused_22_46 := __t47
		_ = _dollar___unused_22_46
		__ffi_effect_arg_49 := message_20_39
		__ffi_effect_arg_50 := result_19_38
		_dollar___unused_22_45 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_49, __ffi_effect_arg_50)
		_ = _dollar___unused_22_45
		partialRef_23_51 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(second_23 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_24_52 := gopurs_runtime.IntAdd(int64(2), second_23.IntVal)
			return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool((__local_var_24_52) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_1.IntVal, __local_var_24_52)))
		}))
		refRd_st_54 := gopurs_runtime.AsEffectRef(partialRef_23_51)
		refRd_st_54.Mu.Lock()
		refRd_val_54 := refRd_st_54.Val
		refRd_st_54.Mu.Unlock()
		partial_24_53 := refRd_val_54
		__local_var_25_55 := GRec_Main_2044994929{true, int64(45)}
		__local_var_26_56 := gopurs_runtime.Apply(partial_24_53, gopurs_runtime.Int(int64(3)))
		result_27_57 := ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_5()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "keep")
		}(__local_var_26_56).IntVal) != (0)) && ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_5()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "value")
		}(__local_var_26_56).IntVal) == (__local_var_25_55.P_value))
		_ = result_27_57
		__callback_fn_59 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_60 := __local_var_25_55
		__callback_fn_61 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_62 := __local_var_26_56
		message_28_58 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2044994929) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_60)
			}
			return gopurs_runtime.Apply(__callback_fn_59, BoxRec_Main_2044994929(__callback_arg_60))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2044994929) gopurs_runtime.Value](__callback_fn_59)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_61, __callback_arg_62).StrVal())
		__local_var_29_63 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_58))
		_ = __local_var_29_63
		var __t66 gopurs_runtime.Value
		if (result_27_57) != (true) {
			__t66 = gopurs_runtime.Apply(__local_var_29_63, gopurs_runtime.Value{})
		} else {
			__t66 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_65 := __t66
		_ = _dollar___unused_30_65
		__ffi_effect_arg_68 := message_28_58
		__ffi_effect_arg_69 := result_27_57
		_dollar___unused_30_64 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_68, __ffi_effect_arg_69)
		_ = _dollar___unused_30_64
		__ffi_effect_arg_71 := "local record returns"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_71)
	})
}

func Get_Main_checkItems() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, original_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkItems(label_0_box.StrVal(), Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](expected_1_box)), Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](original_2_box)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_checkItems("guarded list preserves order", (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(7)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(3)}, (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)})}), (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(0)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(7)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(2)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(3)}, (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)})})})}))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_checkItems("empty list", (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil), (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_checkItems("all rejected", (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil), (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(4)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(8)}, (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)})})), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Get_Main_checkRecordReturns(), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		__ffi_effect_arg_6 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_6)
	})
}

func Call_Main___gopurs_localrec_1(v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_5 bool) bool {
	{
		if (v2_5) != (true) {
			return false
		}
	}
	{
		if v_3 == nil {
			return (v1_4 == nil) && (v2_5)
		}
	}
	{
		return (v_3 != nil) && ((v1_4 != nil) && (Call_Main___gopurs_localrec_1((v_3).V1, (v1_4).V1, (v2_5) && ((((gopurs_runtime.RecordGet((v1_4).V0, "keep").IntVal) != (0)) == ((gopurs_runtime.RecordGet((v_3).V0, "keep").IntVal) != (0))) && ((gopurs_runtime.RecordGet((v1_4).V0, "value").IntVal) == (gopurs_runtime.RecordGet((v_3).V0, "value").IntVal))))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) gopurs_runtime.Value {
	listMap_0_fn := cold_arg_0
	_ = listMap_0_fn
	return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](cold_arg_1)
		_ = listMap_0_cur
		var listMap_0_head *Constructor_Data_List_Types_Cons[string]
		var listMap_0_tail *Constructor_Data_List_Types_Cons[string]
		var listMap_0_slab []Constructor_Data_List_Types_Cons[string]
		var listMap_0_sidx int
		listMap_0_scap := 64
		for ; listMap_0_cur != nil; listMap_0_cur = listMap_0_cur.V1 {
			var listMap_0_node *Constructor_Data_List_Types_Cons[string]
			if (listMap_0_sidx) < (len(listMap_0_slab)) {
				listMap_0_node = &listMap_0_slab[listMap_0_sidx]
				listMap_0_sidx++
			} else {
				listMap_0_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_0_scap)
				listMap_0_node = &listMap_0_slab[0]
				listMap_0_sidx = 1
				if listMap_0_scap < 4096 {
					listMap_0_scap <<= 1
				}
			}
			listMap_0_node.Rc = 1
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, listMap_0_cur.V0).StrVal()
			if listMap_0_tail == nil {
				listMap_0_head = listMap_0_node
				listMap_0_tail = listMap_0_node
			} else {
				listMap_0_tail.V1 = listMap_0_node
				listMap_0_tail = listMap_0_node
			}
		}
		return listMap_0_head
	}()), " : Nil)"))
}

func Call_Main___gopurs_list_reverse_4(cur *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) *Constructor_Data_List_Types_Cons[GRec_Main_2044994929] {
	if ((cur) == (nil)) || ((cur.V1) == (nil)) {
		return cur
	}
	n := 0
	for p := cur; p != nil; p = p.V1 {
		n++
	}
	slab := make([]Constructor_Data_List_Types_Cons[struct {
		P_keep  bool
		P_value int64
	}], n)
	var acc *Constructor_Data_List_Types_Cons[struct {
		P_keep  bool
		P_value int64
	}]
	for i := 0; cur != nil; i++ {
		node := &slab[i]
		node.Rc = 1
		node.V0 = cur.V0
		node.V1 = acc
		acc = node
		cur = cur.V1
	}
	return acc
}

func Call_Main_keepItems(__eta_0_3 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) *Constructor_Data_List_Types_Cons[GRec_Main_2044994929] {
	{
		var acc_1_loop *Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}] = (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)
		_ = acc_1_loop
		var v_2_loop *Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}] = __eta_0_3
		_ = v_2_loop
		var __slab_0 []Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}]
		var __slab_idx_0 int
		__slab_cap_0 := 1
	go__go_0_0_3:
		for {
			if false {
				continue go__go_0_0_3
			}
			var acc_1 *Constructor_Data_List_Types_Cons[struct {
				P_keep  bool
				P_value int64
			}] = acc_1_loop
			_ = acc_1
			var v_2 *Constructor_Data_List_Types_Cons[struct {
				P_keep  bool
				P_value int64
			}] = v_2_loop
			_ = v_2
			if v_2 != nil {
				{
					if (v_2).V0.P_keep {
						var __slab_ptr_0 *Constructor_Data_List_Types_Cons[struct {
							P_keep  bool
							P_value int64
						}]
						if (__slab_idx_0) < (len(__slab_0)) {
							__slab_ptr_0 = &__slab_0[__slab_idx_0]
							__slab_idx_0++
						} else {
							if (__slab_cap_0) == (1) {
								__slab_ptr_0 = new(Constructor_Data_List_Types_Cons[struct {
									P_keep  bool
									P_value int64
								}])
								__slab_cap_0 = 4
							} else {
								__slab_0 = make([]Constructor_Data_List_Types_Cons[struct {
									P_keep  bool
									P_value int64
								}], __slab_cap_0)
								__slab_ptr_0 = &__slab_0[0]
								__slab_idx_0 = 1
								if __slab_cap_0 < 4096 {
									__slab_cap_0 <<= 1
								}
							}
						}
						__slab_ptr_0.Rc = 1
						__slab_ptr_0.V0 = (v_2).V0
						__slab_ptr_0.V1 = acc_1
						acc_1_loop = __slab_ptr_0
						v_2_loop = (v_2).V1
						continue go__go_0_0_3
					}
				}
				{
					acc_1_loop = acc_1
					v_2_loop = (v_2).V1
					continue go__go_0_0_3
				}
			} else {
				return func(_cur *Constructor_Data_List_Types_Cons[struct {
					P_keep  bool
					P_value int64
				}]) *Constructor_Data_List_Types_Cons[struct {
					P_keep  bool
					P_value int64
				}] {
					var _prev *Constructor_Data_List_Types_Cons[struct {
						P_keep  bool
						P_value int64
					}]
					for _cur != nil {
						_next := _cur.V1
						_cur.V1 = _prev
						_prev = _cur
						_cur = _next
					}
					return _prev
				}(acc_1)
			}
		}
	}
}

var cache___gopurs_record_keys_Main_5 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("keep", "value")

func Get___gopurs_record_keys_Main_5() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_5
}

func Call_Main___gopurs_localrec_7(v_8 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_9 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_10 bool) bool {
	{
		if (v2_10) != (true) {
			return false
		}
	}
	{
		if v_8 == nil {
			return (v1_9 == nil) && (v2_10)
		}
	}
	{
		return (v_8 != nil) && ((v1_9 != nil) && (Call_Main___gopurs_localrec_7((v_8).V1, (v1_9).V1, (v2_10) && ((((gopurs_runtime.RecordGet((v1_9).V0, "keep").IntVal) != (0)) == ((gopurs_runtime.RecordGet((v_8).V0, "keep").IntVal) != (0))) && ((gopurs_runtime.RecordGet((v1_9).V0, "value").IntVal) == (gopurs_runtime.RecordGet((v_8).V0, "value").IntVal))))))
	}
}

func Call_Main___gopurs_localrec_9(v_16 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_17 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_18 bool) bool {
	{
		if (v2_18) != (true) {
			return false
		}
	}
	{
		if v_16 == nil {
			return (v1_17 == nil) && (v2_18)
		}
	}
	{
		return (v_16 != nil) && ((v1_17 != nil) && (Call_Main___gopurs_localrec_9((v_16).V1, (v1_17).V1, (v2_18) && ((((gopurs_runtime.RecordGet((v1_17).V0, "keep").IntVal) != (0)) == ((gopurs_runtime.RecordGet((v_16).V0, "keep").IntVal) != (0))) && ((gopurs_runtime.RecordGet((v1_17).V0, "value").IntVal) == (gopurs_runtime.RecordGet((v_16).V0, "value").IntVal))))))
	}
}

//go:noinline
func Call_Main_checkItems(label_0 string, expected_1 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929], original_2 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		inputRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(original_2))})
		refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_4_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_5_1 := refRd_val_2
		__local_var_6_3 := Call_Main_keepItems(Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](input_5_1)))
		__local_var_8_6 := Call_Main___gopurs_localrec_7(Rebox_Main_1278836311_849153993(__local_var_6_3), Rebox_Main_1278836311_849153993(expected_1), true)
		_ = __local_var_8_6
		show_9_7 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		_ = show_9_7
		show_10_8 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		_ = show_10_8
		var __t12 string
		{
			if expected_1 == nil {
				__t12 = "Expected: Nil\x0aActual:   "
				goto end_branch_12
			}
		}
		{
			listMap_10_fn := show_9_7
			_ = listMap_10_fn
			__t12 = gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_10_cur := expected_1
				_ = listMap_10_cur
				var listMap_10_head *Constructor_Data_List_Types_Cons[string]
				var listMap_10_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_10_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_10_sidx int
				listMap_10_scap := 64
				for ; listMap_10_cur != nil; listMap_10_cur = listMap_10_cur.V1 {
					var listMap_10_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_10_sidx) < (len(listMap_10_slab)) {
						listMap_10_node = &listMap_10_slab[listMap_10_sidx]
						listMap_10_sidx++
					} else {
						listMap_10_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_10_scap)
						listMap_10_node = &listMap_10_slab[0]
						listMap_10_sidx = 1
						if listMap_10_scap < 4096 {
							listMap_10_scap <<= 1
						}
					}
					listMap_10_node.Rc = 1
					listMap_10_node.V0 = gopurs_runtime.Apply(listMap_10_fn, BoxRec_Main_2044994929(listMap_10_cur.V0)).StrVal()
					if listMap_10_tail == nil {
						listMap_10_head = listMap_10_node
						listMap_10_tail = listMap_10_node
					} else {
						listMap_10_tail.V1 = listMap_10_node
						listMap_10_tail = listMap_10_node
					}
				}
				return listMap_10_head
			}()), " : Nil)\x0aActual:   ")
		}
	end_branch_12:
		var __t15 string
		{
			if __local_var_6_3 == nil {
				__t15 = "Nil"
				goto end_branch_15
			}
		}
		{
			listMap_13_fn := show_10_8
			_ = listMap_13_fn
			__t15 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_13_cur := __local_var_6_3
				_ = listMap_13_cur
				var listMap_13_head *Constructor_Data_List_Types_Cons[string]
				var listMap_13_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_13_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_13_sidx int
				listMap_13_scap := 64
				for ; listMap_13_cur != nil; listMap_13_cur = listMap_13_cur.V1 {
					var listMap_13_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_13_sidx) < (len(listMap_13_slab)) {
						listMap_13_node = &listMap_13_slab[listMap_13_sidx]
						listMap_13_sidx++
					} else {
						listMap_13_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_13_scap)
						listMap_13_node = &listMap_13_slab[0]
						listMap_13_sidx = 1
						if listMap_13_scap < 4096 {
							listMap_13_scap <<= 1
						}
					}
					listMap_13_node.Rc = 1
					listMap_13_node.V0 = gopurs_runtime.Apply(listMap_13_fn, BoxRec_Main_2044994929(listMap_13_cur.V0)).StrVal()
					if listMap_13_tail == nil {
						listMap_13_head = listMap_13_node
						listMap_13_tail = listMap_13_node
					} else {
						listMap_13_tail.V1 = listMap_13_node
						listMap_13_tail = listMap_13_node
					}
				}
				return listMap_13_head
			}()), " : Nil)")
		}
	end_branch_15:
		message_11_9 := gopurs_runtime.ConcatString(__t12, __t15)
		__local_var_12_16 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_9))
		_ = __local_var_12_16
		var __t19 gopurs_runtime.Value
		if (__local_var_8_6) != (true) {
			__t19 = gopurs_runtime.Apply(__local_var_12_16, gopurs_runtime.Value{})
		} else {
			__t19 = Get_Data_Unit_unit()
		}
		_dollar___unused_13_18 := __t19
		_ = _dollar___unused_13_18
		__ffi_effect_arg_21 := message_11_9
		__ffi_effect_arg_22 := __local_var_8_6
		_dollar___unused_13_17 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_21, __ffi_effect_arg_22)
		_ = _dollar___unused_13_17
		refRd_st_24 := gopurs_runtime.AsEffectRef(inputRef_4_0)
		refRd_st_24.Mu.Lock()
		refRd_val_24 := refRd_st_24.Val
		refRd_st_24.Mu.Unlock()
		preserved_14_23 := refRd_val_24
		__local_var_16_27 := Call_Main___gopurs_localrec_9(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_14_23), Rebox_Main_1278836311_849153993(original_2), true)
		_ = __local_var_16_27
		show_17_28 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		_ = show_17_28
		show_18_29 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_keepIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		_ = show_18_29
		var __t33 string
		{
			if original_2 == nil {
				__t33 = "Expected: Nil\x0aActual:   "
				goto end_branch_33
			}
		}
		{
			listMap_31_fn := show_17_28
			_ = listMap_31_fn
			__t33 = gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_31_cur := original_2
				_ = listMap_31_cur
				var listMap_31_head *Constructor_Data_List_Types_Cons[string]
				var listMap_31_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_31_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_31_sidx int
				listMap_31_scap := 64
				for ; listMap_31_cur != nil; listMap_31_cur = listMap_31_cur.V1 {
					var listMap_31_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_31_sidx) < (len(listMap_31_slab)) {
						listMap_31_node = &listMap_31_slab[listMap_31_sidx]
						listMap_31_sidx++
					} else {
						listMap_31_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_31_scap)
						listMap_31_node = &listMap_31_slab[0]
						listMap_31_sidx = 1
						if listMap_31_scap < 4096 {
							listMap_31_scap <<= 1
						}
					}
					listMap_31_node.Rc = 1
					listMap_31_node.V0 = gopurs_runtime.Apply(listMap_31_fn, BoxRec_Main_2044994929(listMap_31_cur.V0)).StrVal()
					if listMap_31_tail == nil {
						listMap_31_head = listMap_31_node
						listMap_31_tail = listMap_31_node
					} else {
						listMap_31_tail.V1 = listMap_31_node
						listMap_31_tail = listMap_31_node
					}
				}
				return listMap_31_head
			}()), " : Nil)\x0aActual:   ")
		}
	end_branch_33:
		var __t36 string
		{
			if preserved_14_23.Type == 9 && preserved_14_23.IntVal == 1358893437 && preserved_14_23.UnsafePtr == nil {
				__t36 = "Nil"
				goto end_branch_36
			}
		}
		{
			listMap_34_fn := show_18_29
			_ = listMap_34_fn
			__t36 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_34_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_14_23)
				_ = listMap_34_cur
				var listMap_34_head *Constructor_Data_List_Types_Cons[string]
				var listMap_34_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_34_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_34_sidx int
				listMap_34_scap := 64
				for ; listMap_34_cur != nil; listMap_34_cur = listMap_34_cur.V1 {
					var listMap_34_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_34_sidx) < (len(listMap_34_slab)) {
						listMap_34_node = &listMap_34_slab[listMap_34_sidx]
						listMap_34_sidx++
					} else {
						listMap_34_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_34_scap)
						listMap_34_node = &listMap_34_slab[0]
						listMap_34_sidx = 1
						if listMap_34_scap < 4096 {
							listMap_34_scap <<= 1
						}
					}
					listMap_34_node.Rc = 1
					listMap_34_node.V0 = gopurs_runtime.Apply(listMap_34_fn, listMap_34_cur.V0).StrVal()
					if listMap_34_tail == nil {
						listMap_34_head = listMap_34_node
						listMap_34_tail = listMap_34_node
					} else {
						listMap_34_tail.V1 = listMap_34_node
						listMap_34_tail = listMap_34_node
					}
				}
				return listMap_34_head
			}()), " : Nil)")
		}
	end_branch_36:
		message_19_30 := gopurs_runtime.ConcatString(__t33, __t36)
		__local_var_20_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_30))
		_ = __local_var_20_37
		var __t40 gopurs_runtime.Value
		if (__local_var_16_27) != (true) {
			__t40 = gopurs_runtime.Apply(__local_var_20_37, gopurs_runtime.Value{})
		} else {
			__t40 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_39 := __t40
		_ = _dollar___unused_21_39
		__ffi_effect_arg_42 := message_19_30
		__ffi_effect_arg_43 := __local_var_16_27
		_dollar___unused_21_38 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_42, __ffi_effect_arg_43)
		_ = _dollar___unused_21_38
		__ffi_effect_arg_45 := label_0
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_45)
	})
}

func Rebox_Main_1278836311_849153993(in *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
	out.V0 = BoxRec_Main_2044994929(in.V0)
	out.V1 = Rebox_Main_1278836311_849153993(in.V1)
	return out
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_4223843644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[GRec_Main_2044994929]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_849153993_1278836311(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[GRec_Main_2044994929] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[struct {
		P_keep  bool
		P_value int64
	}]{}
	out.V0 = UnboxRec_Main_2044994929(in.V0)
	out.V1 = Rebox_Main_849153993_1278836311(in.V1)
	return out
}

func UnboxRec_Main_2044994929(orig gopurs_runtime.Value) GRec_Main_2044994929 {
	_ = orig
	clone := struct {
		P_keep  bool
		P_value int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_5() || (recordProjection_keys != nil && recordProjection_keys.K0 == "keep" && recordProjection_keys.K1 == "value") {
			clone.P_keep = (recordProjection_value0.IntVal) != (0)
			clone.P_value = recordProjection_value1.IntVal
			return clone
		}
	}
	clone.P_keep = (gopurs_runtime.RecordGet(orig, "keep").IntVal) != (0)
	clone.P_value = gopurs_runtime.RecordGet(orig, "value").IntVal
	return clone
}

func BoxRec_Main_2044994929(orig GRec_Main_2044994929) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_keep), gopurs_runtime.Int(orig.P_value))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("eqRecord")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("keep", "value")
