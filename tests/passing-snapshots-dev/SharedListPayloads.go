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

var cache_Main_rowIndexIsSymbol gopurs_runtime.Value
var once_Main_rowIndexIsSymbol sync.Once

func Get_Main_rowIndexIsSymbol() gopurs_runtime.Value {
	once_Main_rowIndexIsSymbol.Do(func() {
		cache_Main_rowIndexIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("rowIndex", 8)
		}))
	})
	return cache_Main_rowIndexIsSymbol
}

var cache_Main_byteOffsetIsSymbol gopurs_runtime.Value
var once_Main_byteOffsetIsSymbol sync.Once

func Get_Main_byteOffsetIsSymbol() gopurs_runtime.Value {
	once_Main_byteOffsetIsSymbol.Do(func() {
		cache_Main_byteOffsetIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("byteOffset", 10)
		}))
	})
	return cache_Main_byteOffsetIsSymbol
}

var cache_Main_eqList gopurs_runtime.Value
var once_Main_eqList sync.Once

func Get_Main_eqList() gopurs_runtime.Value {
	once_Main_eqList.Do(func() {
		cache_Main_eqList = Call_Data_List_Types_eqList(Call_Data_Tuple_eqTuple(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_byteOffsetIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Worker_eqPhase()))}))
	})
	return cache_Main_eqList
}

var cache_Main_showList gopurs_runtime.Value
var once_Main_showList sync.Once

func Get_Main_showList() gopurs_runtime.Value {
	once_Main_showList.Do(func() {
		cache_Main_showList = Call_Data_List_Types_showList(Call_Data_Tuple_showTuple(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Worker_showPhase()))}))
	})
	return cache_Main_showList
}

func Get_Main_coordinateSum() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_coordinateSum(UnboxRec_Main_3586402829(row_0_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(5)))
		seedRef_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(seedRef_1_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		seed_2_2 := refRd_val_3
		_ = seed_2_2
		original_3_4 := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict2("byteOffset", "rowIndex", seed_2_2, gopurs_runtime.Int(int64(2))), V1: gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}})}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), V1: gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}})}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), V1: gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}})}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})
		originalRef_4_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_3_4)})
		callbackRef_5_6 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_shift(), gopurs_runtime.Int(int64(10))))
		refRd_st_8 := gopurs_runtime.AsEffectRef(callbackRef_5_6)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		callback_6_7 := refRd_val_8
		changed_7_9 := Call_Worker_invoke(callback_6_7, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_3_4)})
		_dollar___unused_8_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](changed_7_9))), gopurs_runtime.StrWithCodeUnits("15:2:B;-4:7:M;9:-3:E;", 21)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_10
		_dollar___unused_9_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize(original_3_4)), gopurs_runtime.StrWithCodeUnits("5:2:B;-4:7:M;9:-3:E;", 20)), gopurs_runtime.Value{})
		_ = _dollar___unused_9_11
		_dollar___unused_10_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](Call_Worker_invoke(callback_6_7, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})))), gopurs_runtime.StrWithCodeUnits("", 0)), gopurs_runtime.Value{})
		_ = _dollar___unused_10_12
		echoed_11_13 := gopurs_runtime.Apply(Get_Main_echoPayload(), changed_7_9)
		_dollar___unused_12_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqList()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showList())), gopurs_runtime.RecordDict2("actual", "expected", echoed_11_13, changed_7_9), gopurs_runtime.Value{})
		_ = _dollar___unused_12_14
		_dollar___unused_13_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqList()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showList())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_15
		mappedRef_14_16 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_mapStack(), gopurs_runtime.Func(func(v_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_14.UnsafePtr).V0, "rowIndex", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_14.UnsafePtr).V0, "rowIndex").IntVal, int64(1)))), V1: (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_14.UnsafePtr).V1})}
		})))
		refRd_st_18 := gopurs_runtime.AsEffectRef(mappedRef_14_16)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		mapped_15_17 := refRd_val_18
		moved_16_19 := Call_Worker_invoke(mapped_15_17, echoed_11_13)
		_dollar___unused_17_20 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](moved_16_19))), gopurs_runtime.StrWithCodeUnits("15:3:B;-4:8:M;9:-2:E;", 21)), gopurs_runtime.Value{})
		_ = _dollar___unused_17_20
		savedRef_18_21 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep(), moved_16_19))
		refRd_st_23 := gopurs_runtime.AsEffectRef(savedRef_18_21)
		refRd_st_23.Mu.Lock()
		refRd_val_23 := refRd_st_23.Val
		refRd_st_23.Mu.Unlock()
		saved_19_22 := refRd_val_23
		_dollar___unused_20_24 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqList()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showList())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(saved_19_22, Get_Data_Unit_unit()), moved_16_19), gopurs_runtime.Value{})
		_ = _dollar___unused_20_24
		_dollar___unused_21_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize(Call_Worker_prepend(gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(-8)), gopurs_runtime.Int(int64(12))), uint32(2859257932), original_3_4))), gopurs_runtime.StrWithCodeUnits("-8:12:E;5:2:B;-4:7:M;9:-3:E;", 28)), gopurs_runtime.Value{})
		_ = _dollar___unused_21_25
		_dollar___unused_22_26 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Worker_summarize(Call_Worker_prepend(gopurs_runtime.RecordDict2("byteOffset", "rowIndex", gopurs_runtime.Int(int64(0)), gopurs_runtime.Int(int64(0))), uint32(277954537), original_3_4))), gopurs_runtime.StrWithCodeUnits("0:0:M;5:2:B;-4:7:M;9:-3:E;", 26)), gopurs_runtime.Value{})
		_ = _dollar___unused_22_26
		refRd_st_28 := gopurs_runtime.AsEffectRef(originalRef_4_5)
		refRd_st_28.Mu.Lock()
		refRd_val_28 := refRd_st_28.Val
		refRd_st_28.Mu.Unlock()
		preserved_23_27 := refRd_val_28
		_dollar___unused_24_29 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqList()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showList())), gopurs_runtime.RecordDict2("actual", "expected", preserved_23_27, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_3_4)}), gopurs_runtime.Value{})
		_ = _dollar___unused_24_29
		cell_25_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		_ = cell_25_30
		widerRef_26_31 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict4("byteOffset", "cell", "label", "rowIndex", gopurs_runtime.Int(int64(4)), cell_25_30, gopurs_runtime.StrWithCodeUnits("retained", 8), gopurs_runtime.Int(int64(8))), V1: gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}})}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict4("byteOffset", "cell", "label", "rowIndex", gopurs_runtime.Int(int64(4)), cell_25_30, gopurs_runtime.StrWithCodeUnits("retained", 8), gopurs_runtime.Int(int64(8))), V1: gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}})}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})}))})
		refRd_st_33 := gopurs_runtime.AsEffectRef(widerRef_26_31)
		refRd_st_33.Mu.Lock()
		refRd_val_33 := refRd_st_33.Val
		refRd_st_33.Mu.Unlock()
		wider_27_32 := refRd_val_33
		genericRef_28_34 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(x_28 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_28
		}))
		refRd_st_36 := gopurs_runtime.AsEffectRef(genericRef_28_34)
		refRd_st_36.Mu.Lock()
		refRd_val_36 := refRd_st_36.Val
		refRd_st_36.Mu.Unlock()
		generic_29_35 := refRd_val_36
		roundtrip_30_37 := gopurs_runtime.Apply(Get_Main_echoPayload(), Call_Worker_invoke(generic_29_35, wider_27_32))
		_ = roundtrip_30_37
		var __t49 gopurs_runtime.Value
		{
			var __t_and_42 bool = false
			if roundtrip_30_37.Type == 9 && roundtrip_30_37.IntVal == 1358893437 && roundtrip_30_37.UnsafePtr != nil {
				var __t_tag_39 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_37.UnsafePtr).V1
				_ = __t_tag_39
				var __t_and_41 bool = false
				if __t_tag_39 != nil {
					var __t_tag_40 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_37.UnsafePtr).V1).V1
					_ = __t_tag_40
					__t_and_41 = (__t_tag_40 == nil)
				}
				__t_and_42 = __t_and_41
			}
			if __t_and_42 {
				refWr_st_44 := gopurs_runtime.AsEffectRef(gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_37.UnsafePtr).V0.UnsafePtr).V0, "cell"))
				refWr_st_44.Mu.Lock()
				refWr_st_44.Val = gopurs_runtime.Int(int64(19))
				refWr_st_44.Mu.Unlock()
				refRd_st_46 := gopurs_runtime.AsEffectRef(gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_37.UnsafePtr).V1).V0.UnsafePtr).V0, "cell"))
				refRd_st_46.Mu.Lock()
				refRd_val_46 := refRd_st_46.Val
				refRd_st_46.Mu.Unlock()
				observed_32_45 := refRd_val_46
				_dollar___unused_33_47 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", observed_32_45, gopurs_runtime.Int(int64(19))), gopurs_runtime.Value{})
				_ = _dollar___unused_33_47
				_dollar___unused_34_48 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_37.UnsafePtr).V0.UnsafePtr).V0, "label"), gopurs_runtime.StrWithCodeUnits("retained", 8)), gopurs_runtime.Value{})
				_ = _dollar___unused_34_48
				__t49 = gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_coordinateSum(UnboxRec_Main_3586402829((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_37.UnsafePtr).V1).V0.UnsafePtr).V0))), gopurs_runtime.Int(int64(12))), gopurs_runtime.Value{})
				goto end_branch_49
			}
		}
		{
			__t49 = gopurs_runtime.Apply(gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(false), gopurs_runtime.Bool(true))), gopurs_runtime.Value{})
		}
	end_branch_49:
		_dollar___unused_31_38 := __t49
		_ = _dollar___unused_31_38
		refRd_st_51 := gopurs_runtime.AsEffectRef(cell_25_30)
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		originalCell_32_50 := refRd_val_51
		_dollar___unused_33_52 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", originalCell_32_50, gopurs_runtime.Int(int64(19))), gopurs_runtime.Value{})
		_ = _dollar___unused_33_52
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_coordinateSum(row_0 GRec_Main_3586402829) int64 {
	return gopurs_runtime.IntAdd(row_0.P_byteOffset, row_0.P_rowIndex)
}

func UnboxRec_Main_3586402829(orig gopurs_runtime.Value) GRec_Main_3586402829 {
	_ = orig
	clone := struct {
		P_byteOffset int64
		P_rowIndex   int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "byteOffset" && recordProjection_keys.K1 == "rowIndex" {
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
