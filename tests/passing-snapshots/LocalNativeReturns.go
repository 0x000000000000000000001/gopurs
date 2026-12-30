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
			return gopurs_runtime.StrWithCodeUnits("keep", 4)
		})}))}
	})
	return cache_Main__dollar_dict_2
}

func Get_Main_keepItems() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(Call_Main_keepItems(Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_0_3_box)))))}
	})
}

func Get_Main_checkItems() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, original_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkItems(label_0_box.StrVal(), Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](expected_1_box)), Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](original_2_box)))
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
		__local_var_3_3 := GRec_Main_2044994929{true, gopurs_runtime.IntAdd(seed_2_1.IntVal, int64(2))}
		__callback_fn_5 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_6 := GRec_Main_2044994929{true, int64(42)}
		__callback_fn_7 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_8 := __local_var_3_3
		message_4_4 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2044994929) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_6)
			}
			return gopurs_runtime.Apply(__callback_fn_5, BoxRec_Main_2044994929(__callback_arg_6))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2044994929) gopurs_runtime.Value](__callback_fn_5)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_2044994929) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_8)
			}
			return gopurs_runtime.Apply(__callback_fn_7, BoxRec_Main_2044994929(__callback_arg_8))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2044994929) gopurs_runtime.Value](__callback_fn_7)).StrVal())
		result_5_9 := (__local_var_3_3.P_value) == (int64(42))
		_ = result_5_9
		__local_var_6_10 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_4))
		_ = __local_var_6_10
		var __t13 gopurs_runtime.Value
		if (result_5_9) != (true) {
			__t13 = gopurs_runtime.Apply(__local_var_6_10, gopurs_runtime.Value{})
		} else {
			__t13 = Get_Data_Unit_unit()
		}
		_unused21_7_12 := __t13
		_ = _unused21_7_12
		__ffi_effect_arg_15 := message_4_4
		__ffi_effect_arg_16 := result_5_9
		_unused15_7_11 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_15, __ffi_effect_arg_16)
		_ = _unused15_7_11
		__unboxed_fn_18 := func(offset_8 gopurs_runtime.Value) GRec_Main_2044994929 {
			return GRec_Main_2044994929{(offset_8.IntVal) >= (int64(0)), gopurs_runtime.IntAdd(seed_2_1.IntVal, offset_8.IntVal)}
		}
		makerRef_8_17 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(offset_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return BoxRec_Main_2044994929(__unboxed_fn_18(offset_8))
		}), __unboxed_fn_18))
		refRd_st_20 := gopurs_runtime.AsEffectRef(makerRef_8_17)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		maker_9_19 := refRd_val_20
		__local_var_10_21 := gopurs_runtime.Apply(maker_9_19, gopurs_runtime.Int(int64(5)))
		__callback_fn_23 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_24 := GRec_Main_2044994929{true, int64(45)}
		__callback_fn_25 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_26 := __local_var_10_21
		message_11_22 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2044994929) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_24)
			}
			return gopurs_runtime.Apply(__callback_fn_23, BoxRec_Main_2044994929(__callback_arg_24))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2044994929) gopurs_runtime.Value](__callback_fn_23)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_25, __callback_arg_26).StrVal())
		result_12_27 := ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_8()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "keep")
		}(__local_var_10_21).IntVal) != (0)) && ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_8()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "value")
		}(__local_var_10_21).IntVal) == (int64(45)))
		_ = result_12_27
		__local_var_13_28 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_22))
		_ = __local_var_13_28
		var __t31 gopurs_runtime.Value
		if (result_12_27) != (true) {
			__t31 = gopurs_runtime.Apply(__local_var_13_28, gopurs_runtime.Value{})
		} else {
			__t31 = Get_Data_Unit_unit()
		}
		_unused21_14_30 := __t31
		_ = _unused21_14_30
		__ffi_effect_arg_33 := message_11_22
		__ffi_effect_arg_34 := result_12_27
		_unused28_14_29 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_33, __ffi_effect_arg_34)
		_ = _unused28_14_29
		__local_var_15_35 := gopurs_runtime.Apply(maker_9_19, gopurs_runtime.Int(int64(-1)))
		__callback_fn_37 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_38 := GRec_Main_2044994929{false, int64(39)}
		__callback_fn_39 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_40 := __local_var_15_35
		message_16_36 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2044994929) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_38)
			}
			return gopurs_runtime.Apply(__callback_fn_37, BoxRec_Main_2044994929(__callback_arg_38))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2044994929) gopurs_runtime.Value](__callback_fn_37)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_39, __callback_arg_40).StrVal())
		result_17_41 := (((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_8()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "keep")
		}(__local_var_15_35).IntVal) != (0)) != (true)) && ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_8()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "value")
		}(__local_var_15_35).IntVal) == (int64(39)))
		_ = result_17_41
		__local_var_18_42 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_36))
		_ = __local_var_18_42
		var __t45 gopurs_runtime.Value
		if (result_17_41) != (true) {
			__t45 = gopurs_runtime.Apply(__local_var_18_42, gopurs_runtime.Value{})
		} else {
			__t45 = Get_Data_Unit_unit()
		}
		_unused21_19_44 := __t45
		_ = _unused21_19_44
		__ffi_effect_arg_47 := message_16_36
		__ffi_effect_arg_48 := result_17_41
		_unused33_19_43 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_47, __ffi_effect_arg_48)
		_ = _unused33_19_43
		__unboxed_fn_51 := func(second_20 gopurs_runtime.Value) GRec_Main_2044994929 {
			__local_var_21_50 := gopurs_runtime.IntAdd(int64(2), second_20.IntVal)
			return GRec_Main_2044994929{(__local_var_21_50) >= (int64(0)), gopurs_runtime.IntAdd(seed_2_1.IntVal, __local_var_21_50)}
		}
		partialRef_20_49 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(second_20 gopurs_runtime.Value) gopurs_runtime.Value {
			return BoxRec_Main_2044994929(__unboxed_fn_51(second_20))
		}), __unboxed_fn_51))
		refRd_st_53 := gopurs_runtime.AsEffectRef(partialRef_20_49)
		refRd_st_53.Mu.Lock()
		refRd_val_53 := refRd_st_53.Val
		refRd_st_53.Mu.Unlock()
		partial_21_52 := refRd_val_53
		__local_var_22_54 := gopurs_runtime.Apply(partial_21_52, gopurs_runtime.Int(int64(3)))
		__callback_fn_56 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_57 := GRec_Main_2044994929{true, int64(45)}
		__callback_fn_58 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_59 := __local_var_22_54
		message_23_55 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2044994929) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_57)
			}
			return gopurs_runtime.Apply(__callback_fn_56, BoxRec_Main_2044994929(__callback_arg_57))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2044994929) gopurs_runtime.Value](__callback_fn_56)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_58, __callback_arg_59).StrVal())
		result_24_60 := ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_8()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "keep")
		}(__local_var_22_54).IntVal) != (0)) && ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_8()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "value")
		}(__local_var_22_54).IntVal) == (int64(45)))
		_ = result_24_60
		__local_var_25_61 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_55))
		_ = __local_var_25_61
		var __t64 gopurs_runtime.Value
		if (result_24_60) != (true) {
			__t64 = gopurs_runtime.Apply(__local_var_25_61, gopurs_runtime.Value{})
		} else {
			__t64 = Get_Data_Unit_unit()
		}
		_unused21_26_63 := __t64
		_ = _unused21_26_63
		__ffi_effect_arg_66 := message_23_55
		__ffi_effect_arg_67 := result_24_60
		_unused46_26_62 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_66, __ffi_effect_arg_67)
		_ = _unused46_26_62
		__ffi_effect_arg_69 := "local record returns"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_69)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused11_1_0 := Exec_Main_checkItems("guarded list preserves order", (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(7)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(3)}, (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)})}), (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(0)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(7)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(2)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{true, int64(3)}, (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)})})})}))
		_ = _unused11_1_0
		_unused17_2_1 := Exec_Main_checkItems("empty list", (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil), (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil))
		_ = _unused17_2_1
		_unused25_3_2 := Exec_Main_checkItems("all rejected", (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil), (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(4)}, (&Constructor_Data_List_Types_Cons[GRec_Main_2044994929]{1, GRec_Main_2044994929{false, int64(8)}, (*Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}])(nil)})}))
		_ = _unused25_3_2
		_unused29_4_3 := gopurs_runtime.Apply(Get_Main_checkRecordReturns(), gopurs_runtime.Value{})
		_ = _unused29_4_3
		__ffi_effect_arg_5 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main___cached_dict_3
}

func Call_Main___gopurs_list_reverse_1(cur *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) *Constructor_Data_List_Types_Cons[GRec_Main_2044994929] {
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
		var _dollar_case_arg_0_2_loop *Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}] = __eta_0_3
		_ = _dollar_case_arg_0_2_loop
		var __slab_0 []Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}]
		var __slab_idx_0 int
		__slab_cap_0 := 1
	go__go_0_0_0:
		for {
			if false {
				continue go__go_0_0_0
			}
			var acc_1 *Constructor_Data_List_Types_Cons[struct {
				P_keep  bool
				P_value int64
			}] = acc_1_loop
			_ = acc_1
			var _dollar_case_arg_0_2 *Constructor_Data_List_Types_Cons[struct {
				P_keep  bool
				P_value int64
			}] = _dollar_case_arg_0_2_loop
			_ = _dollar_case_arg_0_2
			if _dollar_case_arg_0_2 != nil {
				{
					if (_dollar_case_arg_0_2).V0.P_keep {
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
						__slab_ptr_0.V0 = (_dollar_case_arg_0_2).V0
						__slab_ptr_0.V1 = acc_1
						acc_1_loop = __slab_ptr_0
						_dollar_case_arg_0_2_loop = (_dollar_case_arg_0_2).V1
						continue go__go_0_0_0
					}
				}
				{
					acc_1_loop = acc_1
					_dollar_case_arg_0_2_loop = (_dollar_case_arg_0_2).V1
					continue go__go_0_0_0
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

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 *Constructor_Data_Show_Show[gopurs_runtime.Value], cold_arg_1 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) string {
	listMap_0_fn := cold_arg_0.V0
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := cold_arg_1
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
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, BoxRec_Main_2044994929(listMap_0_cur.V0)).StrVal()
			if listMap_0_tail == nil {
				listMap_0_head = listMap_0_node
				listMap_0_tail = listMap_0_node
			} else {
				listMap_0_tail.V1 = listMap_0_node
				listMap_0_tail = listMap_0_node
			}
		}
		return listMap_0_head
	}()), " : Nil)\x0aActual:   ")
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929], cold_arg_1 *Constructor_Data_Show_Show[gopurs_runtime.Value]) string {
	listMap_0_fn := cold_arg_1.V0
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := cold_arg_0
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
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, BoxRec_Main_2044994929(listMap_0_cur.V0)).StrVal()
			if listMap_0_tail == nil {
				listMap_0_head = listMap_0_node
				listMap_0_tail = listMap_0_node
			} else {
				listMap_0_tail.V1 = listMap_0_node
				listMap_0_tail = listMap_0_node
			}
		}
		return listMap_0_head
	}()), " : Nil)")
}

func Call_Main___gopurs_localrec_5(_dollar_clause0_11 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_12 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_13 bool) bool {
	{
		if (_dollar_clause2_13) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_11 == nil {
			return (_dollar_clause1_12 == nil) && (_dollar_clause2_13)
		}
	}
	{
		return (_dollar_clause0_11 != nil) && ((_dollar_clause1_12 != nil) && (Call_Main___gopurs_localrec_5((_dollar_clause0_11).V1, (_dollar_clause1_12).V1, (_dollar_clause2_13) && ((((gopurs_runtime.RecordGet((_dollar_clause1_12).V0, "keep").IntVal) != (0)) == ((gopurs_runtime.RecordGet((_dollar_clause0_11).V0, "keep").IntVal) != (0))) && ((gopurs_runtime.RecordGet((_dollar_clause1_12).V0, "value").IntVal) == (gopurs_runtime.RecordGet((_dollar_clause0_11).V0, "value").IntVal))))))
	}
}

func Call_Main___gopurs_localrec_7(_dollar_clause0_19 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_20 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_21 bool) bool {
	{
		if (_dollar_clause2_21) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_19 == nil {
			return (_dollar_clause1_20 == nil) && (_dollar_clause2_21)
		}
	}
	{
		return (_dollar_clause0_19 != nil) && ((_dollar_clause1_20 != nil) && (Call_Main___gopurs_localrec_7((_dollar_clause0_19).V1, (_dollar_clause1_20).V1, (_dollar_clause2_21) && ((((gopurs_runtime.RecordGet((_dollar_clause1_20).V0, "keep").IntVal) != (0)) == ((gopurs_runtime.RecordGet((_dollar_clause0_19).V0, "keep").IntVal) != (0))) && ((gopurs_runtime.RecordGet((_dollar_clause1_20).V0, "value").IntVal) == (gopurs_runtime.RecordGet((_dollar_clause0_19).V0, "value").IntVal))))))
	}
}

func Exec_Main_checkItems(label_0 string, expected_1 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929], original_2 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) gopurs_runtime.Value {
	inputRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_1278836311_849153993(original_2))})
	refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_4_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	input_5_1 := refRd_val_2
	__local_var_6_3 := Call_Main_keepItems(Rebox_Main_849153993_1278836311(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](input_5_1)))
	_ = __local_var_6_3
	var __local_var_7_4 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_0())
	_ = __local_var_7_4
	var __local_var_8_5 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_1())
	_ = __local_var_8_5
	var __t7 string
	{
		if expected_1 == nil {
			__t7 = "Expected: Nil\x0aActual:   "
			goto end_branch_7
		}
	}
	__t7 = Call_Main___gopurs_cold_branch_2(__local_var_7_4, expected_1)
end_branch_7:
	var __t8 string
	{
		if __local_var_6_3 == nil {
			__t8 = "Nil"
			goto end_branch_8
		}
	}
	__t8 = Call_Main___gopurs_cold_branch_3(__local_var_6_3, __local_var_8_5)
end_branch_8:
	message_9_6 := gopurs_runtime.ConcatString(__t7, __t8)
	result_11_11 := Call_Main___gopurs_localrec_5(Rebox_Main_1278836311_849153993(__local_var_6_3), Rebox_Main_1278836311_849153993(expected_1), true)
	_ = result_11_11
	__local_var_12_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_6))
	_ = __local_var_12_12
	var __t15 gopurs_runtime.Value
	if (result_11_11) != (true) {
		__t15 = gopurs_runtime.Apply(__local_var_12_12, gopurs_runtime.Value{})
	} else {
		__t15 = Get_Data_Unit_unit()
	}
	_unused21_13_14 := __t15
	_ = _unused21_13_14
	__ffi_effect_arg_17 := message_9_6
	__ffi_effect_arg_18 := result_11_11
	_unused12_13_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
	_ = _unused12_13_13
	refRd_st_20 := gopurs_runtime.AsEffectRef(inputRef_4_0)
	refRd_st_20.Mu.Lock()
	refRd_val_20 := refRd_st_20.Val
	refRd_st_20.Mu.Unlock()
	preserved_14_19 := refRd_val_20
	_ = preserved_14_19
	var __local_var_15_21 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_2())
	_ = __local_var_15_21
	var __local_var_16_22 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_3())
	_ = __local_var_16_22
	var __t26 string
	{
		if original_2 == nil {
			__t26 = "Expected: Nil\x0aActual:   "
			goto end_branch_26
		}
	}
	{
		listMap_24_fn := __local_var_15_21.V0
		_ = listMap_24_fn
		__t26 = gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
			listMap_24_cur := original_2
			_ = listMap_24_cur
			var listMap_24_head *Constructor_Data_List_Types_Cons[string]
			var listMap_24_tail *Constructor_Data_List_Types_Cons[string]
			var listMap_24_slab []Constructor_Data_List_Types_Cons[string]
			var listMap_24_sidx int
			listMap_24_scap := 64
			for ; listMap_24_cur != nil; listMap_24_cur = listMap_24_cur.V1 {
				var listMap_24_node *Constructor_Data_List_Types_Cons[string]
				if (listMap_24_sidx) < (len(listMap_24_slab)) {
					listMap_24_node = &listMap_24_slab[listMap_24_sidx]
					listMap_24_sidx++
				} else {
					listMap_24_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_24_scap)
					listMap_24_node = &listMap_24_slab[0]
					listMap_24_sidx = 1
					if listMap_24_scap < 4096 {
						listMap_24_scap <<= 1
					}
				}
				listMap_24_node.Rc = 1
				listMap_24_node.V0 = gopurs_runtime.Apply(listMap_24_fn, BoxRec_Main_2044994929(listMap_24_cur.V0)).StrVal()
				if listMap_24_tail == nil {
					listMap_24_head = listMap_24_node
					listMap_24_tail = listMap_24_node
				} else {
					listMap_24_tail.V1 = listMap_24_node
					listMap_24_tail = listMap_24_node
				}
			}
			return listMap_24_head
		}()), " : Nil)\x0aActual:   ")
	}
end_branch_26:
	var __t29 string
	{
		if preserved_14_19.Type == 9 && preserved_14_19.IntVal == 1358893437 && preserved_14_19.UnsafePtr == nil {
			__t29 = "Nil"
			goto end_branch_29
		}
	}
	{
		listMap_27_fn := __local_var_16_22.V0
		_ = listMap_27_fn
		__t29 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
			listMap_27_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_14_19)
			_ = listMap_27_cur
			var listMap_27_head *Constructor_Data_List_Types_Cons[string]
			var listMap_27_tail *Constructor_Data_List_Types_Cons[string]
			var listMap_27_slab []Constructor_Data_List_Types_Cons[string]
			var listMap_27_sidx int
			listMap_27_scap := 64
			for ; listMap_27_cur != nil; listMap_27_cur = listMap_27_cur.V1 {
				var listMap_27_node *Constructor_Data_List_Types_Cons[string]
				if (listMap_27_sidx) < (len(listMap_27_slab)) {
					listMap_27_node = &listMap_27_slab[listMap_27_sidx]
					listMap_27_sidx++
				} else {
					listMap_27_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_27_scap)
					listMap_27_node = &listMap_27_slab[0]
					listMap_27_sidx = 1
					if listMap_27_scap < 4096 {
						listMap_27_scap <<= 1
					}
				}
				listMap_27_node.Rc = 1
				listMap_27_node.V0 = gopurs_runtime.Apply(listMap_27_fn, listMap_27_cur.V0).StrVal()
				if listMap_27_tail == nil {
					listMap_27_head = listMap_27_node
					listMap_27_tail = listMap_27_node
				} else {
					listMap_27_tail.V1 = listMap_27_node
					listMap_27_tail = listMap_27_node
				}
			}
			return listMap_27_head
		}()), " : Nil)")
	}
end_branch_29:
	message_17_23 := gopurs_runtime.ConcatString(__t26, __t29)
	result_19_32 := Call_Main___gopurs_localrec_7(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_14_19), Rebox_Main_1278836311_849153993(original_2), true)
	_ = result_19_32
	__local_var_20_33 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_23))
	_ = __local_var_20_33
	var __t36 gopurs_runtime.Value
	if (result_19_32) != (true) {
		__t36 = gopurs_runtime.Apply(__local_var_20_33, gopurs_runtime.Value{})
	} else {
		__t36 = Get_Data_Unit_unit()
	}
	_unused21_21_35 := __t36
	_ = _unused21_21_35
	__ffi_effect_arg_38 := message_17_23
	__ffi_effect_arg_39 := result_19_32
	_unused21_21_34 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_38, __ffi_effect_arg_39)
	_ = _unused21_21_34
	__ffi_effect_arg_41 := label_0
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_41)
}

func Call_Main_checkItems(label_0 string, expected_1 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929], original_2 *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkItems(label_0, expected_1, original_2)
	})
}

var cache___gopurs_record_keys_Main_8 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("keep", "value")

func Get___gopurs_record_keys_Main_8() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_8
}

func Rebox_Main_1278836311_849153993(in *Constructor_Data_List_Types_Cons[GRec_Main_2044994929]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	var _head, _tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	var _slab []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	var _sidx int
	_scap := 64
	for _cur := in; _cur != nil; _cur = _cur.V1 {
		var _node *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		if _sidx < len(_slab) {
			_node = &_slab[_sidx]
			_sidx++
		} else {
			_slab = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _scap)
			_node = &_slab[0]
			_sidx = 1
			if _scap < 4096 {
				_scap <<= 1
			}
		}
		_node.V0 = BoxRec_Main_2044994929(_cur.V0)
		if _tail == nil {
			_head = _node
			_tail = _node
		} else {
			_tail.V1 = _node
			_tail = _node
		}
	}
	return _head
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

func Rebox_Main_849153993_1278836311(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[GRec_Main_2044994929] {
	if in == nil {
		return nil
	}
	var _head, _tail *Constructor_Data_List_Types_Cons[struct {
		P_keep  bool
		P_value int64
	}]
	var _slab []Constructor_Data_List_Types_Cons[struct {
		P_keep  bool
		P_value int64
	}]
	var _sidx int
	_scap := 64
	for _cur := in; _cur != nil; _cur = _cur.V1 {
		var _node *Constructor_Data_List_Types_Cons[struct {
			P_keep  bool
			P_value int64
		}]
		if _sidx < len(_slab) {
			_node = &_slab[_sidx]
			_sidx++
		} else {
			_slab = make([]Constructor_Data_List_Types_Cons[struct {
				P_keep  bool
				P_value int64
			}], _scap)
			_node = &_slab[0]
			_sidx = 1
			if _scap < 4096 {
				_scap <<= 1
			}
		}
		_node.V0 = UnboxRec_Main_2044994929(_cur.V0)
		if _tail == nil {
			_head = _node
			_tail = _node
		} else {
			_tail.V1 = _node
			_tail = _node
		}
	}
	return _head
}

func UnboxRec_Main_2044994929(orig gopurs_runtime.Value) GRec_Main_2044994929 {
	_ = orig
	clone := struct {
		P_keep  bool
		P_value int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_8() || (recordProjection_keys != nil && recordProjection_keys.K0 == "keep" && recordProjection_keys.K1 == "value") {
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
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_keep), gopurs_runtime.Int(orig.P_value))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("keep", "value")
