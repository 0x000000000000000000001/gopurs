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
			return gopurs_runtime.StrWithCodeUnits("keep", 4)
		})}))}
	})
	return cache_Main__dollar_dict_2
}

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}))
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = Call_Data_List_Types_eqList(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))})
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_dict_9 gopurs_runtime.Value
var once_Main__dollar_dict_9 sync.Once

func Get_Main__dollar_dict_9() gopurs_runtime.Value {
	once_Main__dollar_dict_9.Do(func() {
		cache_Main__dollar_dict_9 = Call_Data_List_Types_showList(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))
	})
	return cache_Main__dollar_dict_9
}

func Get_Main_keepItems() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Main_keepItems(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_0_3_box)))}
	})
}

func Get_Main_checkItems() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, original_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkItems(label_0_box.StrVal(), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](expected_1_box), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](original_2_box))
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
		_unused15_3_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_1.IntVal, int64(2)))), gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(42)))), gopurs_runtime.Value{})
		_ = _unused15_3_3
		makerRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(offset_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool((offset_4.IntVal) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_1.IntVal, offset_4.IntVal)))
		}))
		refRd_st_6 := gopurs_runtime.AsEffectRef(makerRef_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		maker_5_5 := refRd_val_6
		_unused28_6_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(maker_5_5, gopurs_runtime.Int(int64(5))), gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(45)))), gopurs_runtime.Value{})
		_ = _unused28_6_7
		_unused33_7_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(maker_5_5, gopurs_runtime.Int(int64(-1))), gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(39)))), gopurs_runtime.Value{})
		_ = _unused33_7_8
		partialRef_8_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(second_8 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_9_10 := gopurs_runtime.IntAdd(int64(2), second_8.IntVal)
			return gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool((__local_var_9_10) >= (int64(0))), gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_2_1.IntVal, __local_var_9_10)))
		}))
		refRd_st_12 := gopurs_runtime.AsEffectRef(partialRef_8_9)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		partial_9_11 := refRd_val_12
		_unused46_10_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_9_11, gopurs_runtime.Int(int64(3))), gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(45)))), gopurs_runtime.Value{})
		_ = _unused46_10_13
		__ffi_effect_arg_15 := "local record returns"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_15)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__inlEff_label_0_1 := "guarded list preserves order"
		__inlEff_expected_1_2 := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(7))), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(3))), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})
		__inlEff_original_2_3 := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0))), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(7))), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(2))), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(3))), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})})
		inputRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__inlEff_original_2_3)})
		refRd_st_6 := gopurs_runtime.AsEffectRef(inputRef_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		input_5_5 := refRd_val_6
		_unused12_6_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_5()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_9())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Main_keepItems(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](input_5_5)))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__inlEff_expected_1_2)}), gopurs_runtime.Value{})
		_ = _unused12_6_7
		refRd_st_9 := gopurs_runtime.AsEffectRef(inputRef_4_4)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		preserved_7_8 := refRd_val_9
		_unused21_8_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_5()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_9())), gopurs_runtime.RecordDict2("actual", "expected", preserved_7_8, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__inlEff_original_2_3)}), gopurs_runtime.Value{})
		_ = _unused21_8_10
		__ffi_effect_arg_12 := __inlEff_label_0_1
		_unused11_1_0 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_12)
		_ = _unused11_1_0
		__inlEff_label_0_14 := "empty list"
		__inlEff_expected_1_15 := (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
		__inlEff_original_2_16 := (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
		inputRef_4_17 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__inlEff_original_2_16)})
		refRd_st_19 := gopurs_runtime.AsEffectRef(inputRef_4_17)
		refRd_st_19.Mu.Lock()
		refRd_val_19 := refRd_st_19.Val
		refRd_st_19.Mu.Unlock()
		input_5_18 := refRd_val_19
		_unused12_6_20 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_5()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_9())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Main_keepItems(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](input_5_18)))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__inlEff_expected_1_15)}), gopurs_runtime.Value{})
		_ = _unused12_6_20
		refRd_st_22 := gopurs_runtime.AsEffectRef(inputRef_4_17)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		preserved_7_21 := refRd_val_22
		_unused21_8_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_5()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_9())), gopurs_runtime.RecordDict2("actual", "expected", preserved_7_21, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__inlEff_original_2_16)}), gopurs_runtime.Value{})
		_ = _unused21_8_23
		__ffi_effect_arg_25 := __inlEff_label_0_14
		_unused17_2_13 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_25)
		_ = _unused17_2_13
		__inlEff_label_0_27 := "all rejected"
		__inlEff_expected_1_28 := (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
		__inlEff_original_2_29 := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(4))), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("keep", "value", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(8))), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})
		inputRef_4_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__inlEff_original_2_29)})
		refRd_st_32 := gopurs_runtime.AsEffectRef(inputRef_4_30)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		input_5_31 := refRd_val_32
		_unused12_6_33 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_5()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_9())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Main_keepItems(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](input_5_31)))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__inlEff_expected_1_28)}), gopurs_runtime.Value{})
		_ = _unused12_6_33
		refRd_st_35 := gopurs_runtime.AsEffectRef(inputRef_4_30)
		refRd_st_35.Mu.Lock()
		refRd_val_35 := refRd_st_35.Val
		refRd_st_35.Mu.Unlock()
		preserved_7_34 := refRd_val_35
		_unused21_8_36 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_5()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_9())), gopurs_runtime.RecordDict2("actual", "expected", preserved_7_34, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(__inlEff_original_2_29)}), gopurs_runtime.Value{})
		_ = _unused21_8_36
		__ffi_effect_arg_38 := __inlEff_label_0_27
		_unused25_3_26 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_38)
		_ = _unused25_3_26
		_unused29_4_39 := gopurs_runtime.Apply(Get_Main_checkRecordReturns(), gopurs_runtime.Value{})
		_ = _unused29_4_39
		__ffi_effect_arg_41 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_41)
	})
}

func Call_Main_keepItems(__eta_0_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	{
		var acc_1_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
		_ = acc_1_loop
		var _dollar_case_arg_0_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = __eta_0_3
		_ = _dollar_case_arg_0_2_loop
	go__go_0_0_0:
		for {
			if false {
				continue go__go_0_0_0
			}
			var acc_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = acc_1_loop
			_ = acc_1
			var _dollar_case_arg_0_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = _dollar_case_arg_0_2_loop
			_ = _dollar_case_arg_0_2
			if _dollar_case_arg_0_2 != nil {
				{
					if (gopurs_runtime.RecordGet((_dollar_case_arg_0_2).V0, "keep").IntVal) != (0) {
						acc_1_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, (_dollar_case_arg_0_2).V0, acc_1})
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
				return Call_Data_List_reverse(acc_1)
			}
		}
	}
}

func Exec_Main_checkItems(label_0 string, expected_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], original_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	inputRef_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_2)})
	refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_4_0)
	refRd_st_2.Mu.Lock()
	refRd_val_2 := refRd_st_2.Val
	refRd_st_2.Mu.Unlock()
	input_5_1 := refRd_val_2
	_unused12_6_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_5()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_9())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Main_keepItems(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](input_5_1)))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(expected_1)}), gopurs_runtime.Value{})
	_ = _unused12_6_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(inputRef_4_0)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	preserved_7_4 := refRd_val_5
	_unused21_8_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_5()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_9())), gopurs_runtime.RecordDict2("actual", "expected", preserved_7_4, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_2)}), gopurs_runtime.Value{})
	_ = _unused21_8_6
	__ffi_effect_arg_8 := label_0
	return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_8)
}

func Call_Main_checkItems(label_0 string, expected_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], original_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_checkItems(label_0, expected_1, original_2)
	})
}
