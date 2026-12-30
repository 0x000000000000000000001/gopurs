package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3586402829 = struct {
	P_byteOffset int64
	P_rowIndex   int64
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("rowIndex", 8)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("byteOffset", 10)
		})}))}
	})
	return cache_Main__dollar_dict_2
}

var cache_Main__dollar_dict_6 gopurs_runtime.Value
var once_Main__dollar_dict_6 sync.Once

func Get_Main__dollar_dict_6() gopurs_runtime.Value {
	once_Main__dollar_dict_6.Do(func() {
		cache_Main__dollar_dict_6 = Call_Data_List_Types_eqList(Call_Data_Tuple_eqTuple(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Worker_eqPhase()))}))
	})
	return cache_Main__dollar_dict_6
}

var cache_Main__dollar_dict_11 gopurs_runtime.Value
var once_Main__dollar_dict_11 sync.Once

func Get_Main__dollar_dict_11() gopurs_runtime.Value {
	once_Main__dollar_dict_11.Do(func() {
		cache_Main__dollar_dict_11 = Call_Data_List_Types_showList(Call_Data_Tuple_showTuple(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Worker_showPhase()))}))
	})
	return cache_Main__dollar_dict_11
}

func Get_Main_coordinateSum() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_coordinateSum(UnboxRec_Main_3586402829(row_0_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(5)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		originalRef_3_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})}))})
		callbackRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_shift(), gopurs_runtime.Int(int64(10))))
		refRd_st_6 := gopurs_runtime.AsEffectRef(callbackRef_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		callback_5_5 := refRd_val_6
		changed_6_7 := Call_Worker_invoke(callback_5_5, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})}))})
		_unused36_7_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](changed_6_7))), gopurs_runtime.StrWithCodeUnits("15:2:B;-4:7:M;9:-3:E;", 21)), gopurs_runtime.Value{})
		_ = _unused36_7_8
		_unused41_8_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})}))), gopurs_runtime.StrWithCodeUnits("5:2:B;-4:7:M;9:-3:E;", 20)), gopurs_runtime.Value{})
		_ = _unused41_8_9
		_unused47_9_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](Call_Worker_invoke(callback_5_5, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})))), gopurs_runtime.StrWithCodeUnits("", 0)), gopurs_runtime.Value{})
		_ = _unused47_9_10
		echoed_10_11 := gopurs_runtime.Apply(Get_Main_echoPayload(), changed_6_7)
		_unused54_11_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_6()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", echoed_10_11, changed_6_7), gopurs_runtime.Value{})
		_ = _unused54_11_12
		_unused62_12_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_6()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}), gopurs_runtime.Value{})
		_ = _unused62_12_13
		mappedRef_13_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_mapStack(), gopurs_runtime.Func(func(_arg67_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg67_13.UnsafePtr).V0, "rowIndex", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg67_13.UnsafePtr).V0, "rowIndex").IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg67_13.UnsafePtr).V1}))}
		})))
		refRd_st_16 := gopurs_runtime.AsEffectRef(mappedRef_13_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		mapped_14_15 := refRd_val_16
		moved_15_17 := Call_Worker_invoke(mapped_14_15, echoed_10_11)
		_unused86_16_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](moved_15_17))), gopurs_runtime.StrWithCodeUnits("15:3:B;-4:8:M;9:-2:E;", 21)), gopurs_runtime.Value{})
		_ = _unused86_16_18
		savedRef_17_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep(), moved_15_17))
		refRd_st_21 := gopurs_runtime.AsEffectRef(savedRef_17_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		saved_18_20 := refRd_val_21
		_unused100_19_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_6()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(saved_18_20, Get_Data_Unit_unit()), moved_15_17), gopurs_runtime.Value{})
		_ = _unused100_19_22
		_unused107_20_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize(Call_Worker_prepend(gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(-8)), gopurs_runtime.Int(int64(12))), uint32(2859257932), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})))), gopurs_runtime.StrWithCodeUnits("-8:12:E;5:2:B;-4:7:M;9:-3:E;", 28)), gopurs_runtime.Value{})
		_ = _unused107_20_23
		_unused112_21_24 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize(Call_Worker_prepend(gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(0)), gopurs_runtime.Int(int64(0))), uint32(277954537), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})))), gopurs_runtime.StrWithCodeUnits("0:0:M;5:2:B;-4:7:M;9:-3:E;", 26)), gopurs_runtime.Value{})
		_ = _unused112_21_24
		refRd_st_26 := gopurs_runtime.AsEffectRef(originalRef_3_3)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		preserved_22_25 := refRd_val_26
		_unused121_23_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main__dollar_dict_6()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", preserved_22_25, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})}))}), gopurs_runtime.Value{})
		_ = _unused121_23_27
		cell_24_28 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		widerRef_25_29 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict4("byteOffset", "cell", "label", "rowIndex", gopurs_runtime.Int(int64(4)), cell_24_28, gopurs_runtime.StrWithCodeUnits("retained", 8), gopurs_runtime.Int(int64(8))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict4("byteOffset", "cell", "label", "rowIndex", gopurs_runtime.Int(int64(4)), cell_24_28, gopurs_runtime.StrWithCodeUnits("retained", 8), gopurs_runtime.Int(int64(8))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})}))})
		refRd_st_31 := gopurs_runtime.AsEffectRef(widerRef_25_29)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		wider_26_30 := refRd_val_31
		genericRef_27_32 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(x_27 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_27
		}))
		refRd_st_34 := gopurs_runtime.AsEffectRef(genericRef_27_32)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		generic_28_33 := refRd_val_34
		roundtrip_29_35 := gopurs_runtime.Apply(Get_Main_echoPayload(), Call_Worker_invoke(generic_28_33, wider_26_30))
		_ = roundtrip_29_35
		var __t47 gopurs_runtime.Value
		{
			var __t_and_40 bool = false
			if roundtrip_29_35.Type == 9 && roundtrip_29_35.IntVal == 1358893437 && roundtrip_29_35.UnsafePtr != nil {
				var __t_tag_37 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_29_35.UnsafePtr).V1
				_ = __t_tag_37
				var __t_and_39 bool = false
				if __t_tag_37 != nil {
					var __t_tag_38 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_29_35.UnsafePtr).V1).V1
					_ = __t_tag_38
					__t_and_39 = (__t_tag_38 == nil)
				}
				__t_and_40 = __t_and_39
			}
			if __t_and_40 {
				refWr_st_42 := gopurs_runtime.AsEffectRef(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "cell")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_29_35.UnsafePtr).V0.UnsafePtr).V0))
				refWr_st_42.Mu.Lock()
				refWr_st_42.Val = gopurs_runtime.Int(int64(19))
				refWr_st_42.Mu.Unlock()
				refRd_st_44 := gopurs_runtime.AsEffectRef(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "cell")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_29_35.UnsafePtr).V1).V0.UnsafePtr).V0))
				refRd_st_44.Mu.Lock()
				refRd_val_44 := refRd_st_44.Val
				refRd_st_44.Mu.Unlock()
				observed_31_43 := refRd_val_44
				_unused184_32_45 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", observed_31_43, gopurs_runtime.Int(int64(19))), gopurs_runtime.Value{})
				_ = _unused184_32_45
				_unused191_33_46 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "label")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_29_35.UnsafePtr).V0.UnsafePtr).V0), gopurs_runtime.StrWithCodeUnits("retained", 8)), gopurs_runtime.Value{})
				_ = _unused191_33_46
				__t47 = gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_coordinateSum(UnboxRec_Main_3586402829((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_29_35.UnsafePtr).V1).V0.UnsafePtr).V0))), gopurs_runtime.Int(int64(12))), gopurs_runtime.Value{})
				goto end_branch_47
			}
		}
		{
			__t47 = gopurs_runtime.Apply(gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(false), gopurs_runtime.Bool(true))), gopurs_runtime.Value{})
		}
	end_branch_47:
		_unused195_30_36 := __t47
		_ = _unused195_30_36
		refRd_st_49 := gopurs_runtime.AsEffectRef(cell_24_28)
		refRd_st_49.Mu.Lock()
		refRd_val_49 := refRd_st_49.Val
		refRd_st_49.Mu.Unlock()
		originalCell_31_48 := refRd_val_49
		_unused204_32_50 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", originalCell_31_48, gopurs_runtime.Int(int64(19))), gopurs_runtime.Value{})
		_ = _unused204_32_50
		__ffi_effect_arg_52 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_52)
	})
}

func Call_Main_coordinateSum(row_0 GRec_Main_3586402829) int64 {
	return gopurs_runtime.IntAdd(row_0.P_byteOffset, row_0.P_rowIndex)
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("byteOffset", "cell", "label", "rowIndex")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("byteOffset", "rowIndex")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_1
}

func UnboxRec_Main_3586402829(orig gopurs_runtime.Value) GRec_Main_3586402829 {
	_ = orig
	clone := struct {
		P_byteOffset int64
		P_rowIndex   int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_1() || (recordProjection_keys != nil && recordProjection_keys.K0 == "byteOffset" && recordProjection_keys.K1 == "rowIndex") {
			clone.P_byteOffset = recordProjection_value0
			clone.P_rowIndex = recordProjection_value1
			return clone
		}
	}
	clone.P_byteOffset = gopurs_runtime.RecordGet(orig, "byteOffset").IntVal
	clone.P_rowIndex = gopurs_runtime.RecordGet(orig, "rowIndex").IntVal
	return clone
}

func Get_Main_echoPayload() gopurs_runtime.Value {
	return _Gopurs_Main_EchoPayload
}
