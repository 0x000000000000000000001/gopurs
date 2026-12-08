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
			__local_var_0_0 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
			_ = __local_var_0_0
			show_1_1 := Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				orig := struct {
					P_show gopurs_runtime.Value
				}{gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
					var __t5 string
					{
						var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V1
						_ = __t_tag_2
						if uint32(__t_tag_2.IntVal) == 2187435972 {
							__t5 = "B"
							goto end_branch_5
						}
					}
					{
						var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V1
						_ = __t_tag_3
						if uint32(__t_tag_3.IntVal) == 277954537 {
							__t5 = "M"
							goto end_branch_5
						}
					}
					{
						var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V1
						_ = __t_tag_4
						if uint32(__t_tag_4.IntVal) == 2859257932 {
							__t5 = "E"
							goto end_branch_5
						}
					}
					{
						__t5 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_5:
					return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), " ", __t5), ")"))
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_show)
			}()))
			_ = show_1_1
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3351995458_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t8 gopurs_runtime.Value
				{
					if v_2.Type == 9 && v_2.IntVal == 1358893437 && v_2.UnsafePtr == nil {
						__t8 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
						goto end_branch_8
					}
				}
				__t8 = Call_Main___gopurs_cold_branch_2(show_1_1, v_2)
			end_branch_8:
				return __t8
			})})))}
		}()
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
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(5)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		original_3_3 := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})
		originalRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_3_3)})
		callbackRef_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_shift(), gopurs_runtime.Int(int64(10))))
		refRd_st_7 := gopurs_runtime.AsEffectRef(callbackRef_5_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		callback_6_6 := refRd_val_7
		changed_7_8 := Call_Worker_invoke(callback_6_6, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_3_3)})
		_dollar___unused_8_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](changed_7_8)), "15:2:B;-4:7:M;9:-3:E;"}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		_dollar___unused_9_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Worker_summarize(original_3_3), "5:2:B;-4:7:M;9:-3:E;"}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		_dollar___unused_10_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](Call_Worker_invoke(callback_6_6, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}))), ""}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_11
		echoed_11_12 := gopurs_runtime.Apply(Get_Main_echoPayload(), changed_7_8)
		_dollar___unused_12_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4160920070("", GRec_Main_347233646{gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](echoed_11_12), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](changed_7_8)}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_13
		_dollar___unused_13_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4160920070("", GRec_Main_347233646{gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_14
		mappedRef_14_15 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_mapStack(), gopurs_runtime.Func(func(v_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_14.UnsafePtr).V0, "rowIndex", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_14.UnsafePtr).V0, "rowIndex").IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_14.UnsafePtr).V1}))}
		})))
		refRd_st_17 := gopurs_runtime.AsEffectRef(mappedRef_14_15)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		mapped_15_16 := refRd_val_17
		moved_16_18 := Call_Worker_invoke(mapped_15_16, echoed_11_12)
		_dollar___unused_17_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](moved_16_18)), "15:3:B;-4:8:M;9:-2:E;"}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_19
		savedRef_18_20 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(v_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return moved_16_18
		}))
		refRd_st_22 := gopurs_runtime.AsEffectRef(savedRef_18_20)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		saved_19_21 := refRd_val_22
		_dollar___unused_20_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4160920070("", GRec_Main_347233646{gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply(saved_19_21, Get_Data_Unit_unit())), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](moved_16_18)}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_23
		_dollar___unused_21_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Worker_summarize(Call_Worker_prepend(GRec_Main_3586402829{int64(-8), int64(12)}, uint32(2859257932), original_3_3)), "-8:12:E;5:2:B;-4:7:M;9:-3:E;"}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_24
		_dollar___unused_22_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{Call_Worker_summarize(Call_Worker_prepend(GRec_Main_3586402829{int64(0), int64(0)}, uint32(277954537), original_3_3)), "0:0:M;5:2:B;-4:7:M;9:-3:E;"}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_25
		refRd_st_27 := gopurs_runtime.AsEffectRef(originalRef_4_4)
		refRd_st_27.Mu.Lock()
		refRd_val_27 := refRd_st_27.Val
		refRd_st_27.Mu.Unlock()
		preserved_23_26 := refRd_val_27
		_dollar___unused_24_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___4160920070("", GRec_Main_347233646{gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_23_26), original_3_3}), gopurs_runtime.Value{})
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
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_3()) {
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
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_3()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "cell")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_36.UnsafePtr).V1).V0.UnsafePtr).V0))
				refRd_st_45.Mu.Lock()
				refRd_val_45 := refRd_st_45.Val
				refRd_st_45.Mu.Unlock()
				observed_32_44 := refRd_val_45
				_dollar___unused_33_46 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{observed_32_44.IntVal, int64(19)}), gopurs_runtime.Value{})
				_ = _dollar___unused_33_46
				_dollar___unused_34_47 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2399920497("", GRec_Main_220637390{func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_3()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "label")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_36.UnsafePtr).V0.UnsafePtr).V0).StrVal(), "retained"}), gopurs_runtime.Value{})
				_ = _dollar___unused_34_47
				__t48 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_coordinateSum(UnboxRec_Main_3586402829((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_30_36.UnsafePtr).V1).V0.UnsafePtr).V0)), int64(12)}), gopurs_runtime.Value{})
				goto end_branch_48
			}
		}
		{
			__t48 = gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", struct {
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
		_dollar___unused_33_51 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{originalCell_32_49.IntVal, int64(19)}), gopurs_runtime.Value{})
		_ = _dollar___unused_33_51
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
		var __t_and_12 bool = false
		if v_3 != nil {
			var __t_and_11 bool = false
			if v1_4 != nil {
				var __t_and_10 bool = false
				if v2_5 {
					var __t_and_9 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_4).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_3).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_4).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_3).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t8 bool
						{
							var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_4).V0.UnsafePtr).V1
							_ = __t_tag_4
							if uint32(__t_tag_4.IntVal) == 2187435972 {
								var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_3).V0.UnsafePtr).V1
								_ = __t_tag_5
								__t8 = (uint32(__t_tag_5.IntVal) == 2187435972)
								goto end_branch_8
							}
						}
						{
							var __t_tag_6 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_4).V0.UnsafePtr).V1
							_ = __t_tag_6
							if uint32(__t_tag_6.IntVal) == 277954537 {
								var __t_tag_7 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_3).V0.UnsafePtr).V1
								_ = __t_tag_7
								__t8 = (uint32(__t_tag_7.IntVal) == 277954537)
								goto end_branch_8
							}
						}
						{
							var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_4).V0.UnsafePtr).V1
							_ = __t_tag_1
							var __t_and_3 bool = false
							if uint32(__t_tag_1.IntVal) == 2859257932 {
								var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_3).V0.UnsafePtr).V1
								_ = __t_tag_2
								__t_and_3 = (uint32(__t_tag_2.IntVal) == 2859257932)
							}
							__t8 = __t_and_3
						}
					end_branch_8:
						__t_and_9 = __t8
					}
					__t_and_10 = __t_and_9
				}
				__t_and_11 = Call_Main___gopurs_localrec_1((v_3).V1, (v1_4).V1, __t_and_10)
			}
			__t_and_12 = __t_and_11
		}
		return __t_and_12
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

func Call_Main_coordinateSum(row_0 GRec_Main_3586402829) int64 {
	return gopurs_runtime.IntAdd(row_0.P_byteOffset, row_0.P_rowIndex)
}

var cache___gopurs_record_keys_Main_3 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("byteOffset", "cell", "label", "rowIndex")

func Get___gopurs_record_keys_Main_3() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_3
}

var cache___gopurs_record_keys_Main_4 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("byteOffset", "rowIndex")

func Get___gopurs_record_keys_Main_4() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_4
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

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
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

func Rebox_Main_3351995458_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_3586402829(orig gopurs_runtime.Value) GRec_Main_3586402829 {
	_ = orig
	clone := struct {
		P_byteOffset int64
		P_rowIndex   int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_4() || (recordProjection_keys != nil && recordProjection_keys.K0 == "byteOffset" && recordProjection_keys.K1 == "rowIndex") {
			clone.P_byteOffset = recordProjection_value0
			clone.P_rowIndex = recordProjection_value1
			return clone
		}
	}
	clone.P_byteOffset = gopurs_runtime.RecordGet(orig, "byteOffset").IntVal
	clone.P_rowIndex = gopurs_runtime.RecordGet(orig, "rowIndex").IntVal
	return clone
}

func BoxRec_Main_374725042(orig GRec_Main_374725042) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_byteOffset), orig.P_cell, gopurs_runtime.Str(orig.P_label), gopurs_runtime.Int(orig.P_rowIndex))
}

func Get_Main_echoPayload() gopurs_runtime.Value {
	return _Gopurs_Main_EchoPayload
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("show")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("byteOffset", "rowIndex")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys4("byteOffset", "cell", "label", "rowIndex")
