package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_220637390 = struct {
	P_actual   string
	P_expected string
}

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

type GRec_Main_347233646 = struct {
	P_actual   *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	P_expected *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
}

type GRec_Main_3586402829 = struct {
	P_byteOffset int64
	P_rowIndex   int64
}

type GRec_Main_374725042 = struct {
	P_byteOffset int64
	P_cell       gopurs_runtime.Value
	P_label      string
	P_rowIndex   int64
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(a_0_box.IntVal))
	})
}

var cache_Main_bind2 gopurs_runtime.Value
var once_Main_bind2 sync.Once

func Get_Main_bind2() gopurs_runtime.Value {
	once_Main_bind2.Do(func() {
		cache_Main_bind2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind2
}

var cache_Main_bind3 gopurs_runtime.Value
var once_Main_bind3 sync.Once

func Get_Main_bind3() gopurs_runtime.Value {
	once_Main_bind3.Do(func() {
		cache_Main_bind3 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind3
}

var cache_Main_bind4 gopurs_runtime.Value
var once_Main_bind4 sync.Once

func Get_Main_bind4() gopurs_runtime.Value {
	once_Main_bind4.Do(func() {
		cache_Main_bind4 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind4
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__1066131861()
}

var cache_Main_rowIndexIsSymbol gopurs_runtime.Value
var once_Main_rowIndexIsSymbol sync.Once

func Get_Main_rowIndexIsSymbol() gopurs_runtime.Value {
	once_Main_rowIndexIsSymbol.Do(func() {
		cache_Main_rowIndexIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("rowIndex", 8)
		}))
	})
	return cache_Main_rowIndexIsSymbol
}

var cache_Main_byteOffsetIsSymbol gopurs_runtime.Value
var once_Main_byteOffsetIsSymbol sync.Once

func Get_Main_byteOffsetIsSymbol() gopurs_runtime.Value {
	once_Main_byteOffsetIsSymbol.Do(func() {
		cache_Main_byteOffsetIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("byteOffset", 10)
		}))
	})
	return cache_Main_byteOffsetIsSymbol
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__1422072883()
}

var cache_Main_bind5 gopurs_runtime.Value
var once_Main_bind5 sync.Once

func Get_Main_bind5() gopurs_runtime.Value {
	once_Main_bind5.Do(func() {
		cache_Main_bind5 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind5
}

var cache_Main_bind6 gopurs_runtime.Value
var once_Main_bind6 sync.Once

func Get_Main_bind6() gopurs_runtime.Value {
	once_Main_bind6.Do(func() {
		cache_Main_bind6 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind6
}

var cache_Main_bind7 gopurs_runtime.Value
var once_Main_bind7 sync.Once

func Get_Main_bind7() gopurs_runtime.Value {
	once_Main_bind7.Do(func() {
		cache_Main_bind7 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind7
}

var cache_Main_bind8 gopurs_runtime.Value
var once_Main_bind8 sync.Once

func Get_Main_bind8() gopurs_runtime.Value {
	once_Main_bind8.Do(func() {
		cache_Main_bind8 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind8
}

var cache_Main_bind9 gopurs_runtime.Value
var once_Main_bind9 sync.Once

func Get_Main_bind9() gopurs_runtime.Value {
	once_Main_bind9.Do(func() {
		cache_Main_bind9 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind9
}

var cache_Main_bind10 gopurs_runtime.Value
var once_Main_bind10 sync.Once

func Get_Main_bind10() gopurs_runtime.Value {
	once_Main_bind10.Do(func() {
		cache_Main_bind10 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind10
}

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_2561692500_849153993(Call_Main_identity(Rebox_Main_849153993_2561692500(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](x_0_box)))))}
	})
}

var cache_Main_bind11 gopurs_runtime.Value
var once_Main_bind11 sync.Once

func Get_Main_bind11() gopurs_runtime.Value {
	once_Main_bind11.Do(func() {
		cache_Main_bind11 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind11
}

func Get_Main_assertEqual2() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
}

func Get_Main_assertEqual3() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2127306453()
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
		original_3_3 := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})
		originalRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_3_3)})
		callbackRef_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_shift(), gopurs_runtime.Int(int64(10))))
		refRd_st_7 := gopurs_runtime.AsEffectRef(callbackRef_5_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		callback_6_6 := refRd_val_7
		changed_7_8 := gopurs_runtime.Apply(callback_6_6, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_3_3)})
		_dollar___unused_8_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](changed_7_8)), "15:2:B;-4:7:M;9:-3:E;"}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		_dollar___unused_9_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{Call_Worker_summarize(original_3_3), "5:2:B;-4:7:M;9:-3:E;"}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		_dollar___unused_10_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(callback_6_6, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}))), ""}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_11
		echoed_11_12 := gopurs_runtime.Apply(Get_Main_echoPayload(), changed_7_8)
		_dollar___unused_12_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__1422072883(GRec_Main_347233646{gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](echoed_11_12), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](changed_7_8)}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_13
		_dollar___unused_13_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__1422072883(GRec_Main_347233646{gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_14
		mappedRef_14_15 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_mapStack(), gopurs_runtime.Func(func(v_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_14.UnsafePtr).V0, "rowIndex", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_14.UnsafePtr).V0, "rowIndex").IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_14.UnsafePtr).V1}))}
		})))
		refRd_st_17 := gopurs_runtime.AsEffectRef(mappedRef_14_15)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		mapped_15_16 := refRd_val_17
		moved_16_18 := gopurs_runtime.Apply(mapped_15_16, echoed_11_12)
		_dollar___unused_17_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](moved_16_18)), "15:3:B;-4:8:M;9:-2:E;"}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_19
		savedRef_18_20 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(v_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return moved_16_18
		}))
		refRd_st_22 := gopurs_runtime.AsEffectRef(savedRef_18_20)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		saved_19_21 := refRd_val_22
		_dollar___unused_20_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__1422072883(GRec_Main_347233646{gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(saved_19_21, Get_Data_Unit_unit())), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](moved_16_18)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_23
		_dollar___unused_21_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{Call_Worker_summarize(Call_Worker_prepend(GRec_Main_3586402829{int64(-8), int64(12)}, uint32(2859257932), original_3_3)), "-8:12:E;5:2:B;-4:7:M;9:-3:E;"}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_24
		_dollar___unused_22_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{Call_Worker_summarize(Call_Worker_prepend(GRec_Main_3586402829{int64(0), int64(0)}, uint32(277954537), original_3_3)), "0:0:M;5:2:B;-4:7:M;9:-3:E;"}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_25
		refRd_st_27 := gopurs_runtime.AsEffectRef(originalRef_4_4)
		refRd_st_27.Mu.Lock()
		refRd_val_27 := refRd_st_27.Val
		refRd_st_27.Mu.Unlock()
		preserved_23_26 := refRd_val_27
		_dollar___unused_24_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__1422072883(GRec_Main_347233646{gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_23_26), original_3_3}), gopurs_runtime.Value{})
		_ = _dollar___unused_24_28
		cell_25_29 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		widerRef_26_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_2561692500_849153993((&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]]{1, (&Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]{1, GRec_Main_374725042{int64(4), cell_25_29, "retained", int64(8)}, uint32(2187435972)}), (&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]]{1, (&Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]{1, GRec_Main_374725042{int64(4), cell_25_29, "retained", int64(8)}, uint32(2859257932)}), (*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_byteOffset int64
			P_cell       gopurs_runtime.Value
			P_label      string
			P_rowIndex   int64
		}, uint32]])(nil)})})))})
		refRd_st_32 := gopurs_runtime.AsEffectRef(widerRef_26_30)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		wider_27_31 := refRd_val_32
		genericRef_28_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(x_28 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_28
		}))
		refRd_st_35 := gopurs_runtime.AsEffectRef(genericRef_28_33)
		refRd_st_35.Mu.Lock()
		refRd_val_35 := refRd_st_35.Val
		refRd_st_35.Mu.Unlock()
		generic_29_34 := refRd_val_35
		roundtrip_30_36 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Apply(generic_29_34, wider_27_31))
		_ = roundtrip_30_36
		var __t48 gopurs_runtime.Value
		{
			var __t_and_41 bool = false
			if roundtrip_30_36.Type == 9 && roundtrip_30_36.IntVal == 1358893437 && roundtrip_30_36.UnsafePtr != nil {
				var __t_tag_38 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_36.UnsafePtr).V1
				_ = __t_tag_38
				var __t_and_40 bool = false
				if __t_tag_38 != nil {
					var __t_tag_39 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_36.UnsafePtr).V1).V1
					_ = __t_tag_39
					__t_and_40 = (__t_tag_39 == nil)
				}
				__t_and_41 = __t_and_40
			}
			if __t_and_41 {
				refWr_st_43 := gopurs_runtime.AsEffectRef(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "cell")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_36.UnsafePtr).V0.UnsafePtr).V0))
				refWr_st_43.Mu.Lock()
				refWr_st_43.Val = gopurs_runtime.Int(int64(19))
				refWr_st_43.Mu.Unlock()
				refRd_st_45 := gopurs_runtime.AsEffectRef(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "cell")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_36.UnsafePtr).V1).V0.UnsafePtr).V0))
				refRd_st_45.Mu.Lock()
				refRd_val_45 := refRd_st_45.Val
				refRd_st_45.Mu.Unlock()
				observed_32_44 := refRd_val_45
				_dollar___unused_33_46 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{observed_32_44.IntVal, int64(19)}), gopurs_runtime.Value{})
				_ = _dollar___unused_33_46
				_dollar___unused_34_47 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___895398247(Rebox_Main_1386611502_1514099793(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), "", GRec_Main_220637390{func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "label")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_36.UnsafePtr).V0.UnsafePtr).V0).StrVal(), "retained"}), gopurs_runtime.Value{})
				_ = _dollar___unused_34_47
				__t48 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_coordinateSum(UnboxRec_Main_3586402829((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_36.UnsafePtr).V1).V0.UnsafePtr).V0)), int64(12)}), gopurs_runtime.Value{})
				goto end_branch_48
			}
		}
		{
			__t48 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", struct {
				P_actual   bool
				P_expected bool
			}{false, true}), gopurs_runtime.Value{})
		}
	end_branch_48:
		_dollar___unused_31_37 := __t48
		_ = _dollar___unused_31_37
		refRd_st_50 := gopurs_runtime.AsEffectRef(cell_25_29)
		refRd_st_50.Mu.Lock()
		refRd_val_50 := refRd_st_50.Val
		refRd_st_50.Mu.Unlock()
		originalCell_32_49 := refRd_val_50
		_dollar___unused_33_51 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{originalCell_32_49.IntVal, int64(19)}), gopurs_runtime.Value{})
		_ = _dollar___unused_33_51
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_negate(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
}

func Call_Main_identity(x_0 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]] {
	return x_0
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

func Rebox_Main_1197287544_138441832(in *Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = BoxRec_Main_374725042(in.V0)
	out.V1 = gopurs_runtime.Value{Type: 9, IntVal: int64(in.V1), UnsafePtr: nil}
	return out
}

func Rebox_Main_138441832_1197287544(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[struct {
		P_byteOffset int64
		P_cell       gopurs_runtime.Value
		P_label      string
		P_rowIndex   int64
	}, uint32]{}
	out.V0 = UnboxRec_Main_374725042(in.V0)
	out.V1 = uint32(in.V1.IntVal)
	return out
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

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_2561692500_849153993(in *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_1197287544_138441832(in.V0))}
	out.V1 = Rebox_Main_2561692500_849153993(in.V1)
	return out
}

func Rebox_Main_849153993_2561692500(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
		P_byteOffset int64
		P_cell       gopurs_runtime.Value
		P_label      string
		P_rowIndex   int64
	}, uint32]]{}
	out.V0 = Rebox_Main_138441832_1197287544(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
	out.V1 = Rebox_Main_849153993_2561692500(in.V1)
	return out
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

func UnboxRec_Main_374725042(orig gopurs_runtime.Value) GRec_Main_374725042 {
	_ = orig
	clone := struct {
		P_byteOffset int64
		P_cell       gopurs_runtime.Value
		P_label      string
		P_rowIndex   int64
	}{}
	if orig.Type == gopurs_runtime.TypeRecord4 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData4)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys4 == Get___gopurs_record_keys_Main_0() || (recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "byteOffset" && recordProjection_data.RecordKeys4.K1 == "cell" && recordProjection_data.RecordKeys4.K2 == "label" && recordProjection_data.RecordKeys4.K3 == "rowIndex") {
			clone.P_byteOffset = recordProjection_data.V0.IntVal
			clone.P_cell = recordProjection_data.V1
			clone.P_label = recordProjection_data.V2.StrVal()
			clone.P_rowIndex = recordProjection_data.V3.IntVal
			return clone
		}
	}
	clone.P_byteOffset = gopurs_runtime.RecordGet(orig, "byteOffset").IntVal
	clone.P_cell = gopurs_runtime.RecordGet(orig, "cell")
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	clone.P_rowIndex = gopurs_runtime.RecordGet(orig, "rowIndex").IntVal
	return clone
}

func BoxRec_Main_374725042(orig GRec_Main_374725042) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_byteOffset), orig.P_cell, gopurs_runtime.Str(orig.P_label), gopurs_runtime.Int(orig.P_rowIndex))
}

func Get_Main_echoPayload() gopurs_runtime.Value {
	return _Gopurs_Main_EchoPayload
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("byteOffset", "rowIndex")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys4("byteOffset", "cell", "label", "rowIndex")
