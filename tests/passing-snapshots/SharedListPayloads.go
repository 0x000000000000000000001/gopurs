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
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3351995458_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t6 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 1358893437 && v_1.UnsafePtr == nil {
						__t6 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
						goto end_branch_6
					}
				}
				__t6 = Call_Main___gopurs_cold_branch_2(__local_var_0_0, v_1)
			end_branch_6:
				return __t6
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
		seed_3_1 := refRd_val_2
		__local_var_5_4 := gopurs_runtime.Value{}
		_ = __local_var_5_4
		Semiring0_6_5 := Rebox_Main_2826095630_348932501(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))
		__local_var_7_6 := int64(3)
		__local_var_8_7 := gopurs_runtime.Int(Semiring0_6_5.V3)
		_ = __local_var_8_7
		__local_var_9_8 := __local_var_7_6
		_ = __local_var_9_8
		__local_var_10_9 := gopurs_runtime.Int(int64(-3))
		__local_var_5_3 := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(int64(9)), __local_var_10_9), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})
		__local_var_6_11 := gopurs_runtime.Value{}
		_ = __local_var_6_11
		Semiring0_7_12 := Rebox_Main_2826095630_348932501(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))
		__local_var_8_13 := int64(4)
		__local_var_9_14 := gopurs_runtime.Int(Semiring0_7_12.V3)
		_ = __local_var_9_14
		__local_var_10_15 := __local_var_8_13
		_ = __local_var_10_15
		__local_var_11_16 := gopurs_runtime.Int(int64(-4))
		__local_var_6_10 := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, __local_var_11_16, gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, __local_var_5_3})
		original_7_17 := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, seed_3_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, __local_var_6_10})
		originalRef_9_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_7_17)})
		_ = originalRef_9_18
		callbackRef_10_19 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_shift(), gopurs_runtime.Int(int64(10))))
		refRd_st_21 := gopurs_runtime.AsEffectRef(callbackRef_10_19)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		callback_12_20 := refRd_val_21
		changed_13_22 := Call_Worker_invoke(callback_12_20, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_7_17)})
		__local_var_14_23 := "15:2:B;-4:7:M;9:-3:E;"
		__local_var_15_24 := Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](changed_13_22))
		result_16_25 := (__local_var_15_24) == (__local_var_14_23)
		_ = result_16_25
		message_17_26 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__local_var_14_23), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_15_24))
		__local_var_18_27 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_26))
		_ = __local_var_18_27
		var __t29 gopurs_runtime.Value
		if (result_16_25) != (true) {
			__t29 = __local_var_18_27
		} else {
			__t29 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_19_28 := __t29
		__local_var_20_30 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			_dollar___unused_20_31 := gopurs_runtime.Apply(__local_var_19_28, gopurs_runtime.Value{})
			_ = _dollar___unused_20_31
			return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_17_26), gopurs_runtime.Bool(result_16_25), gopurs_runtime.Value{})
		}
		__local_var_21_32 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			_dollar___unused_21_33 := __local_var_20_30(gopurs_runtime.Value{})
			_ = _dollar___unused_21_33
			__local_var_22_34 := "5:2:B;-4:7:M;9:-3:E;"
			__local_var_23_35 := Call_Worker_summarize(original_7_17)
			result_24_36 := (__local_var_23_35) == (__local_var_22_34)
			_ = result_24_36
			message_25_37 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__local_var_22_34), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_23_35))
			__local_var_26_38 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_37))
			_ = __local_var_26_38
			var __t40 gopurs_runtime.Value
			if (result_24_36) != (true) {
				__t40 = __local_var_26_38
			} else {
				__t40 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					return Get_Data_Unit_unit()
				})
			}
			__local_var_27_39 := __t40
			__local_var_28_41 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_dollar___unused_28_42 := gopurs_runtime.Apply(__local_var_27_39, gopurs_runtime.Value{})
				_ = _dollar___unused_28_42
				return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_25_37), gopurs_runtime.Bool(result_24_36), gopurs_runtime.Value{})
			}
			__local_var_29_43 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_dollar___unused_29_44 := __local_var_28_41(gopurs_runtime.Value{})
				_ = _dollar___unused_29_44
				__local_var_30_45 := ""
				__local_var_31_46 := Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](Call_Worker_invoke(callback_12_20, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})))
				result_32_47 := (__local_var_31_46) == (__local_var_30_45)
				_ = result_32_47
				message_33_48 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__local_var_30_45), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_31_46))
				__local_var_34_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_48))
				_ = __local_var_34_49
				var __t51 gopurs_runtime.Value
				if (result_32_47) != (true) {
					__t51 = __local_var_34_49
				} else {
					__t51 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						return Get_Data_Unit_unit()
					})
				}
				__local_var_35_50 := __t51
				__local_var_36_52 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_dollar___unused_36_53 := gopurs_runtime.Apply(__local_var_35_50, gopurs_runtime.Value{})
					_ = _dollar___unused_36_53
					return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_48), gopurs_runtime.Bool(result_32_47), gopurs_runtime.Value{})
				}
				__local_var_37_54 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_dollar___unused_37_55 := __local_var_36_52(gopurs_runtime.Value{})
					_ = _dollar___unused_37_55
					echoed_38_56 := gopurs_runtime.Apply(Get_Main_echoPayload(), changed_13_22)
					__local_var_39_57 := changed_13_22
					__local_var_40_58 := echoed_38_56
					__local_var_42_73 := Call_Main___gopurs_localrec_4(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_40_58), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_39_57), true)
					_ = __local_var_42_73
					__local_var_43_74 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
					_ = __local_var_43_74
					__local_var_44_75 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
					_ = __local_var_44_75
					__local_var_45_76 := __local_var_39_57
					_ = __local_var_45_76
					__local_var_46_77 := __local_var_40_58
					_ = __local_var_46_77
					var __t84 string
					{
						if __local_var_45_76.Type == 9 && __local_var_45_76.IntVal == 1358893437 && __local_var_45_76.UnsafePtr == nil {
							__t84 = "Nil"
							goto end_branch_84
						}
					}
					{
						__t84 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
							listMap_79_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_45_76)
							_ = listMap_79_cur
							var listMap_79_head *Constructor_Data_List_Types_Cons[string]
							var listMap_79_tail *Constructor_Data_List_Types_Cons[string]
							var listMap_79_slab []Constructor_Data_List_Types_Cons[string]
							var listMap_79_sidx int
							listMap_79_scap := 64
							for ; listMap_79_cur != nil; listMap_79_cur = listMap_79_cur.V1 {
								listMap_79_x := listMap_79_cur.V0
								_ = listMap_79_x
								var __t83 string
								{
									var __t_tag_80 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_79_x.UnsafePtr).V1
									_ = __t_tag_80
									if uint32(__t_tag_80.IntVal) == 2187435972 {
										__t83 = "B"
										goto end_branch_83
									}
								}
								{
									var __t_tag_81 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_79_x.UnsafePtr).V1
									_ = __t_tag_81
									if uint32(__t_tag_81.IntVal) == 277954537 {
										__t83 = "M"
										goto end_branch_83
									}
								}
								{
									var __t_tag_82 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_79_x.UnsafePtr).V1
									_ = __t_tag_82
									if uint32(__t_tag_82.IntVal) == 2859257932 {
										__t83 = "E"
										goto end_branch_83
									}
								}
								{
									__t83 = gopurs_runtime.Fail[string]("Failed pattern match")
								}
							end_branch_83:
								var listMap_79_node *Constructor_Data_List_Types_Cons[string]
								if (listMap_79_sidx) < (len(listMap_79_slab)) {
									listMap_79_node = &listMap_79_slab[listMap_79_sidx]
									listMap_79_sidx++
								} else {
									listMap_79_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_79_scap)
									listMap_79_node = &listMap_79_slab[0]
									listMap_79_sidx = 1
									if listMap_79_scap < 4096 {
										listMap_79_scap <<= 1
									}
								}
								listMap_79_node.Rc = 1
								listMap_79_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_43_74, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_79_x.UnsafePtr).V0).StrVal(), " ", __t83), ")")
								if listMap_79_tail == nil {
									listMap_79_head = listMap_79_node
									listMap_79_tail = listMap_79_node
								} else {
									listMap_79_tail.V1 = listMap_79_node
									listMap_79_tail = listMap_79_node
								}
							}
							return listMap_79_head
						}()), " : Nil)")
					}
				end_branch_84:
					var __t90 string
					{
						if __local_var_46_77.Type == 9 && __local_var_46_77.IntVal == 1358893437 && __local_var_46_77.UnsafePtr == nil {
							__t90 = "Nil"
							goto end_branch_90
						}
					}
					{
						__t90 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
							listMap_85_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_46_77)
							_ = listMap_85_cur
							var listMap_85_head *Constructor_Data_List_Types_Cons[string]
							var listMap_85_tail *Constructor_Data_List_Types_Cons[string]
							var listMap_85_slab []Constructor_Data_List_Types_Cons[string]
							var listMap_85_sidx int
							listMap_85_scap := 64
							for ; listMap_85_cur != nil; listMap_85_cur = listMap_85_cur.V1 {
								listMap_85_x := listMap_85_cur.V0
								_ = listMap_85_x
								var __t89 string
								{
									var __t_tag_86 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_85_x.UnsafePtr).V1
									_ = __t_tag_86
									if uint32(__t_tag_86.IntVal) == 2187435972 {
										__t89 = "B"
										goto end_branch_89
									}
								}
								{
									var __t_tag_87 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_85_x.UnsafePtr).V1
									_ = __t_tag_87
									if uint32(__t_tag_87.IntVal) == 277954537 {
										__t89 = "M"
										goto end_branch_89
									}
								}
								{
									var __t_tag_88 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_85_x.UnsafePtr).V1
									_ = __t_tag_88
									if uint32(__t_tag_88.IntVal) == 2859257932 {
										__t89 = "E"
										goto end_branch_89
									}
								}
								{
									__t89 = gopurs_runtime.Fail[string]("Failed pattern match")
								}
							end_branch_89:
								var listMap_85_node *Constructor_Data_List_Types_Cons[string]
								if (listMap_85_sidx) < (len(listMap_85_slab)) {
									listMap_85_node = &listMap_85_slab[listMap_85_sidx]
									listMap_85_sidx++
								} else {
									listMap_85_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_85_scap)
									listMap_85_node = &listMap_85_slab[0]
									listMap_85_sidx = 1
									if listMap_85_scap < 4096 {
										listMap_85_scap <<= 1
									}
								}
								listMap_85_node.Rc = 1
								listMap_85_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_44_75, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_85_x.UnsafePtr).V0).StrVal(), " ", __t89), ")")
								if listMap_85_tail == nil {
									listMap_85_head = listMap_85_node
									listMap_85_tail = listMap_85_node
								} else {
									listMap_85_tail.V1 = listMap_85_node
									listMap_85_tail = listMap_85_node
								}
							}
							return listMap_85_head
						}()), " : Nil)")
					}
				end_branch_90:
					message_47_78 := gopurs_runtime.ConcatString4("Expected: ", __t84, "\x0aActual:   ", __t90)
					__local_var_48_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_78))
					_ = __local_var_48_91
					var __t93 gopurs_runtime.Value
					if (__local_var_42_73) != (true) {
						__t93 = __local_var_48_91
					} else {
						__t93 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							return Get_Data_Unit_unit()
						})
					}
					__local_var_49_92 := __t93
					__local_var_50_94 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_dollar___unused_50_95 := gopurs_runtime.Apply(__local_var_49_92, gopurs_runtime.Value{})
						_ = _dollar___unused_50_95
						return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_47_78), gopurs_runtime.Bool(__local_var_42_73), gopurs_runtime.Value{})
					}
					__local_var_51_96 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_dollar___unused_51_97 := __local_var_50_94(gopurs_runtime.Value{})
						_ = _dollar___unused_51_97
						__local_var_52_98 := (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
						__local_var_53_99 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
						__local_var_55_114 := Call_Main___gopurs_localrec_6(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_53_99), __local_var_52_98, true)
						_ = __local_var_55_114
						__local_var_56_115 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
						_ = __local_var_56_115
						__local_var_57_116 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
						_ = __local_var_57_116
						__local_var_58_117 := __local_var_52_98
						_ = __local_var_58_117
						__local_var_59_118 := __local_var_53_99
						_ = __local_var_59_118
						var __t125 string
						{
							if __local_var_58_117 == nil {
								__t125 = "Nil"
								goto end_branch_125
							}
						}
						{
							__t125 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
								listMap_120_cur := __local_var_58_117
								_ = listMap_120_cur
								var listMap_120_head *Constructor_Data_List_Types_Cons[string]
								var listMap_120_tail *Constructor_Data_List_Types_Cons[string]
								var listMap_120_slab []Constructor_Data_List_Types_Cons[string]
								var listMap_120_sidx int
								listMap_120_scap := 64
								for ; listMap_120_cur != nil; listMap_120_cur = listMap_120_cur.V1 {
									listMap_120_x := listMap_120_cur.V0
									_ = listMap_120_x
									var __t124 string
									{
										var __t_tag_121 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_120_x.UnsafePtr).V1
										_ = __t_tag_121
										if uint32(__t_tag_121.IntVal) == 2187435972 {
											__t124 = "B"
											goto end_branch_124
										}
									}
									{
										var __t_tag_122 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_120_x.UnsafePtr).V1
										_ = __t_tag_122
										if uint32(__t_tag_122.IntVal) == 277954537 {
											__t124 = "M"
											goto end_branch_124
										}
									}
									{
										var __t_tag_123 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_120_x.UnsafePtr).V1
										_ = __t_tag_123
										if uint32(__t_tag_123.IntVal) == 2859257932 {
											__t124 = "E"
											goto end_branch_124
										}
									}
									{
										__t124 = gopurs_runtime.Fail[string]("Failed pattern match")
									}
								end_branch_124:
									var listMap_120_node *Constructor_Data_List_Types_Cons[string]
									if (listMap_120_sidx) < (len(listMap_120_slab)) {
										listMap_120_node = &listMap_120_slab[listMap_120_sidx]
										listMap_120_sidx++
									} else {
										listMap_120_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_120_scap)
										listMap_120_node = &listMap_120_slab[0]
										listMap_120_sidx = 1
										if listMap_120_scap < 4096 {
											listMap_120_scap <<= 1
										}
									}
									listMap_120_node.Rc = 1
									listMap_120_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_56_115, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_120_x.UnsafePtr).V0).StrVal(), " ", __t124), ")")
									if listMap_120_tail == nil {
										listMap_120_head = listMap_120_node
										listMap_120_tail = listMap_120_node
									} else {
										listMap_120_tail.V1 = listMap_120_node
										listMap_120_tail = listMap_120_node
									}
								}
								return listMap_120_head
							}()), " : Nil)")
						}
					end_branch_125:
						var __t131 string
						{
							if __local_var_59_118.Type == 9 && __local_var_59_118.IntVal == 1358893437 && __local_var_59_118.UnsafePtr == nil {
								__t131 = "Nil"
								goto end_branch_131
							}
						}
						{
							__t131 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
								listMap_126_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_59_118)
								_ = listMap_126_cur
								var listMap_126_head *Constructor_Data_List_Types_Cons[string]
								var listMap_126_tail *Constructor_Data_List_Types_Cons[string]
								var listMap_126_slab []Constructor_Data_List_Types_Cons[string]
								var listMap_126_sidx int
								listMap_126_scap := 64
								for ; listMap_126_cur != nil; listMap_126_cur = listMap_126_cur.V1 {
									listMap_126_x := listMap_126_cur.V0
									_ = listMap_126_x
									var __t130 string
									{
										var __t_tag_127 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_126_x.UnsafePtr).V1
										_ = __t_tag_127
										if uint32(__t_tag_127.IntVal) == 2187435972 {
											__t130 = "B"
											goto end_branch_130
										}
									}
									{
										var __t_tag_128 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_126_x.UnsafePtr).V1
										_ = __t_tag_128
										if uint32(__t_tag_128.IntVal) == 277954537 {
											__t130 = "M"
											goto end_branch_130
										}
									}
									{
										var __t_tag_129 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_126_x.UnsafePtr).V1
										_ = __t_tag_129
										if uint32(__t_tag_129.IntVal) == 2859257932 {
											__t130 = "E"
											goto end_branch_130
										}
									}
									{
										__t130 = gopurs_runtime.Fail[string]("Failed pattern match")
									}
								end_branch_130:
									var listMap_126_node *Constructor_Data_List_Types_Cons[string]
									if (listMap_126_sidx) < (len(listMap_126_slab)) {
										listMap_126_node = &listMap_126_slab[listMap_126_sidx]
										listMap_126_sidx++
									} else {
										listMap_126_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_126_scap)
										listMap_126_node = &listMap_126_slab[0]
										listMap_126_sidx = 1
										if listMap_126_scap < 4096 {
											listMap_126_scap <<= 1
										}
									}
									listMap_126_node.Rc = 1
									listMap_126_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_57_116, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_126_x.UnsafePtr).V0).StrVal(), " ", __t130), ")")
									if listMap_126_tail == nil {
										listMap_126_head = listMap_126_node
										listMap_126_tail = listMap_126_node
									} else {
										listMap_126_tail.V1 = listMap_126_node
										listMap_126_tail = listMap_126_node
									}
								}
								return listMap_126_head
							}()), " : Nil)")
						}
					end_branch_131:
						message_60_119 := gopurs_runtime.ConcatString4("Expected: ", __t125, "\x0aActual:   ", __t131)
						__local_var_61_132 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_119))
						_ = __local_var_61_132
						var __t134 gopurs_runtime.Value
						if (__local_var_55_114) != (true) {
							__t134 = __local_var_61_132
						} else {
							__t134 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								return Get_Data_Unit_unit()
							})
						}
						__local_var_62_133 := __t134
						__local_var_63_135 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							_dollar___unused_63_136 := gopurs_runtime.Apply(__local_var_62_133, gopurs_runtime.Value{})
							_ = _dollar___unused_63_136
							return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_60_119), gopurs_runtime.Bool(__local_var_55_114), gopurs_runtime.Value{})
						})
						__local_var_64_137 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							_dollar___unused_64_138 := gopurs_runtime.Apply(__local_var_63_135, gopurs_runtime.Value{})
							_ = _dollar___unused_64_138
							mappedRef_65_139 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_mapStack(), gopurs_runtime.Func(func(v_65 gopurs_runtime.Value) gopurs_runtime.Value {
								__local_var_66_141 := gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_65.UnsafePtr).V0, "rowIndex")
								__local_var_67_142 := int64(1)
								__local_var_66_140 := gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_65.UnsafePtr).V0, "rowIndex", gopurs_runtime.Int(gopurs_runtime.IntAdd(__local_var_66_141.IntVal, __local_var_67_142)))
								__local_var_67_143 := uint32((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_65.UnsafePtr).V1.IntVal)
								_ = __local_var_67_143
								return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __local_var_66_140, gopurs_runtime.Value{Type: 9, IntVal: int64(__local_var_67_143), UnsafePtr: nil}}))}
							})))
							refRd_st_145 := gopurs_runtime.AsEffectRef(mappedRef_65_139)
							refRd_st_145.Mu.Lock()
							refRd_val_145 := refRd_st_145.Val
							refRd_st_145.Mu.Unlock()
							mapped_67_144 := refRd_val_145
							moved_68_146 := Call_Worker_invoke(mapped_67_144, echoed_38_56)
							__local_var_69_147 := "15:3:B;-4:8:M;9:-2:E;"
							__local_var_70_148 := Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](moved_68_146))
							result_71_149 := (__local_var_70_148) == (__local_var_69_147)
							_ = result_71_149
							message_72_150 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__local_var_69_147), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_70_148))
							__local_var_73_151 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_72_150))
							_ = __local_var_73_151
							var __t153 gopurs_runtime.Value
							if (result_71_149) != (true) {
								__t153 = __local_var_73_151
							} else {
								__t153 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									return Get_Data_Unit_unit()
								})
							}
							__local_var_74_152 := __t153
							__local_var_75_154 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_dollar___unused_75_155 := gopurs_runtime.Apply(__local_var_74_152, gopurs_runtime.Value{})
								_ = _dollar___unused_75_155
								return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_72_150), gopurs_runtime.Bool(result_71_149), gopurs_runtime.Value{})
							})
							__local_var_76_156 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_dollar___unused_76_157 := gopurs_runtime.Apply(__local_var_75_154, gopurs_runtime.Value{})
								_ = _dollar___unused_76_157
								savedRef_77_158 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep__558011587(), moved_68_146))
								refRd_st_160 := gopurs_runtime.AsEffectRef(savedRef_77_158)
								refRd_st_160.Mu.Lock()
								refRd_val_160 := refRd_st_160.Val
								refRd_st_160.Mu.Unlock()
								saved_79_159 := refRd_val_160
								__local_var_80_161 := moved_68_146
								__local_var_81_162 := gopurs_runtime.Apply(saved_79_159, Get_Data_Unit_unit())
								__local_var_83_177 := Call_Main___gopurs_localrec_8(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_81_162), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_80_161), true)
								_ = __local_var_83_177
								__local_var_84_178 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
								_ = __local_var_84_178
								__local_var_85_179 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
								_ = __local_var_85_179
								__local_var_86_180 := __local_var_80_161
								_ = __local_var_86_180
								__local_var_87_181 := __local_var_81_162
								_ = __local_var_87_181
								var __t188 string
								{
									if __local_var_86_180.Type == 9 && __local_var_86_180.IntVal == 1358893437 && __local_var_86_180.UnsafePtr == nil {
										__t188 = "Nil"
										goto end_branch_188
									}
								}
								{
									__t188 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
										listMap_183_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_86_180)
										_ = listMap_183_cur
										var listMap_183_head *Constructor_Data_List_Types_Cons[string]
										var listMap_183_tail *Constructor_Data_List_Types_Cons[string]
										var listMap_183_slab []Constructor_Data_List_Types_Cons[string]
										var listMap_183_sidx int
										listMap_183_scap := 64
										for ; listMap_183_cur != nil; listMap_183_cur = listMap_183_cur.V1 {
											listMap_183_x := listMap_183_cur.V0
											_ = listMap_183_x
											var __t187 string
											{
												var __t_tag_184 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_183_x.UnsafePtr).V1
												_ = __t_tag_184
												if uint32(__t_tag_184.IntVal) == 2187435972 {
													__t187 = "B"
													goto end_branch_187
												}
											}
											{
												var __t_tag_185 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_183_x.UnsafePtr).V1
												_ = __t_tag_185
												if uint32(__t_tag_185.IntVal) == 277954537 {
													__t187 = "M"
													goto end_branch_187
												}
											}
											{
												var __t_tag_186 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_183_x.UnsafePtr).V1
												_ = __t_tag_186
												if uint32(__t_tag_186.IntVal) == 2859257932 {
													__t187 = "E"
													goto end_branch_187
												}
											}
											{
												__t187 = gopurs_runtime.Fail[string]("Failed pattern match")
											}
										end_branch_187:
											var listMap_183_node *Constructor_Data_List_Types_Cons[string]
											if (listMap_183_sidx) < (len(listMap_183_slab)) {
												listMap_183_node = &listMap_183_slab[listMap_183_sidx]
												listMap_183_sidx++
											} else {
												listMap_183_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_183_scap)
												listMap_183_node = &listMap_183_slab[0]
												listMap_183_sidx = 1
												if listMap_183_scap < 4096 {
													listMap_183_scap <<= 1
												}
											}
											listMap_183_node.Rc = 1
											listMap_183_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_84_178, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_183_x.UnsafePtr).V0).StrVal(), " ", __t187), ")")
											if listMap_183_tail == nil {
												listMap_183_head = listMap_183_node
												listMap_183_tail = listMap_183_node
											} else {
												listMap_183_tail.V1 = listMap_183_node
												listMap_183_tail = listMap_183_node
											}
										}
										return listMap_183_head
									}()), " : Nil)")
								}
							end_branch_188:
								var __t194 string
								{
									if __local_var_87_181.Type == 9 && __local_var_87_181.IntVal == 1358893437 && __local_var_87_181.UnsafePtr == nil {
										__t194 = "Nil"
										goto end_branch_194
									}
								}
								{
									__t194 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
										listMap_189_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_87_181)
										_ = listMap_189_cur
										var listMap_189_head *Constructor_Data_List_Types_Cons[string]
										var listMap_189_tail *Constructor_Data_List_Types_Cons[string]
										var listMap_189_slab []Constructor_Data_List_Types_Cons[string]
										var listMap_189_sidx int
										listMap_189_scap := 64
										for ; listMap_189_cur != nil; listMap_189_cur = listMap_189_cur.V1 {
											listMap_189_x := listMap_189_cur.V0
											_ = listMap_189_x
											var __t193 string
											{
												var __t_tag_190 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_189_x.UnsafePtr).V1
												_ = __t_tag_190
												if uint32(__t_tag_190.IntVal) == 2187435972 {
													__t193 = "B"
													goto end_branch_193
												}
											}
											{
												var __t_tag_191 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_189_x.UnsafePtr).V1
												_ = __t_tag_191
												if uint32(__t_tag_191.IntVal) == 277954537 {
													__t193 = "M"
													goto end_branch_193
												}
											}
											{
												var __t_tag_192 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_189_x.UnsafePtr).V1
												_ = __t_tag_192
												if uint32(__t_tag_192.IntVal) == 2859257932 {
													__t193 = "E"
													goto end_branch_193
												}
											}
											{
												__t193 = gopurs_runtime.Fail[string]("Failed pattern match")
											}
										end_branch_193:
											var listMap_189_node *Constructor_Data_List_Types_Cons[string]
											if (listMap_189_sidx) < (len(listMap_189_slab)) {
												listMap_189_node = &listMap_189_slab[listMap_189_sidx]
												listMap_189_sidx++
											} else {
												listMap_189_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_189_scap)
												listMap_189_node = &listMap_189_slab[0]
												listMap_189_sidx = 1
												if listMap_189_scap < 4096 {
													listMap_189_scap <<= 1
												}
											}
											listMap_189_node.Rc = 1
											listMap_189_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_85_179, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_189_x.UnsafePtr).V0).StrVal(), " ", __t193), ")")
											if listMap_189_tail == nil {
												listMap_189_head = listMap_189_node
												listMap_189_tail = listMap_189_node
											} else {
												listMap_189_tail.V1 = listMap_189_node
												listMap_189_tail = listMap_189_node
											}
										}
										return listMap_189_head
									}()), " : Nil)")
								}
							end_branch_194:
								message_88_182 := gopurs_runtime.ConcatString4("Expected: ", __t188, "\x0aActual:   ", __t194)
								__local_var_89_195 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_88_182))
								_ = __local_var_89_195
								var __t197 gopurs_runtime.Value
								if (__local_var_83_177) != (true) {
									__t197 = __local_var_89_195
								} else {
									__t197 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										return Get_Data_Unit_unit()
									})
								}
								__local_var_90_196 := __t197
								__local_var_91_198 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_dollar___unused_91_199 := gopurs_runtime.Apply(__local_var_90_196, gopurs_runtime.Value{})
									_ = _dollar___unused_91_199
									return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_88_182), gopurs_runtime.Bool(__local_var_83_177), gopurs_runtime.Value{})
								})
								__local_var_92_200 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_dollar___unused_92_201 := gopurs_runtime.Apply(__local_var_91_198, gopurs_runtime.Value{})
									_ = _dollar___unused_92_201
									second_93_202 := Call_Worker_prepend(GRec_Main_3586402829{int64(0), int64(0)}, uint32(277954537), original_7_17)
									_ = second_93_202
									__local_var_94_203 := "-8:12:E;5:2:B;-4:7:M;9:-3:E;"
									__local_var_95_205 := gopurs_runtime.Value{}
									_ = __local_var_95_205
									Semiring0_96_206 := Rebox_Main_2826095630_348932501(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))
									__local_var_97_207 := int64(8)
									__local_var_98_208 := gopurs_runtime.Int(Semiring0_96_206.V3)
									_ = __local_var_98_208
									__local_var_99_209 := __local_var_97_207
									_ = __local_var_99_209
									__local_var_100_210 := int64(-8)
									__local_var_95_204 := Call_Worker_summarize(Call_Worker_prepend(GRec_Main_3586402829{__local_var_100_210, int64(12)}, uint32(2859257932), original_7_17))
									result_96_211 := (__local_var_95_204) == (__local_var_94_203)
									_ = result_96_211
									message_97_212 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__local_var_94_203), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_95_204))
									__local_var_98_213 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_97_212))
									_ = __local_var_98_213
									var __t215 gopurs_runtime.Value
									if (result_96_211) != (true) {
										__t215 = __local_var_98_213
									} else {
										__t215 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											return Get_Data_Unit_unit()
										})
									}
									__local_var_99_214 := __t215
									__local_var_100_216 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										_dollar___unused_100_217 := gopurs_runtime.Apply(__local_var_99_214, gopurs_runtime.Value{})
										_ = _dollar___unused_100_217
										return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_97_212), gopurs_runtime.Bool(result_96_211), gopurs_runtime.Value{})
									})
									__local_var_101_218 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										_dollar___unused_101_219 := gopurs_runtime.Apply(__local_var_100_216, gopurs_runtime.Value{})
										_ = _dollar___unused_101_219
										__local_var_102_220 := "0:0:M;5:2:B;-4:7:M;9:-3:E;"
										__local_var_103_221 := Call_Worker_summarize(second_93_202)
										result_104_222 := (__local_var_103_221) == (__local_var_102_220)
										_ = result_104_222
										message_105_223 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__local_var_102_220), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_103_221))
										__local_var_106_224 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_105_223))
										_ = __local_var_106_224
										var __t226 gopurs_runtime.Value
										if (result_104_222) != (true) {
											__t226 = __local_var_106_224
										} else {
											__t226 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												return Get_Data_Unit_unit()
											})
										}
										__local_var_107_225 := __t226
										__local_var_108_227 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											_dollar___unused_108_228 := gopurs_runtime.Apply(__local_var_107_225, gopurs_runtime.Value{})
											_ = _dollar___unused_108_228
											return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_105_223), gopurs_runtime.Bool(result_104_222), gopurs_runtime.Value{})
										})
										__local_var_109_229 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											_dollar___unused_109_230 := gopurs_runtime.Apply(__local_var_108_227, gopurs_runtime.Value{})
											_ = _dollar___unused_109_230
											refRd_st_232 := gopurs_runtime.AsEffectRef(originalRef_9_18)
											refRd_st_232.Mu.Lock()
											refRd_val_232 := refRd_st_232.Val
											refRd_st_232.Mu.Unlock()
											preserved_111_231 := refRd_val_232
											__local_var_112_233 := original_7_17
											__local_var_113_234 := preserved_111_231
											__local_var_115_249 := Call_Main___gopurs_localrec_10(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_113_234), __local_var_112_233, true)
											_ = __local_var_115_249
											__local_var_116_250 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
											_ = __local_var_116_250
											__local_var_117_251 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
											_ = __local_var_117_251
											__local_var_118_252 := __local_var_112_233
											_ = __local_var_118_252
											__local_var_119_253 := __local_var_113_234
											_ = __local_var_119_253
											var __t265 string
											{
												if __local_var_119_253.Type == 9 && __local_var_119_253.IntVal == 1358893437 && __local_var_119_253.UnsafePtr == nil {
													__t265 = "Nil"
													goto end_branch_265
												}
											}
											{
												__t265 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
													listMap_260_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_119_253)
													_ = listMap_260_cur
													var listMap_260_head *Constructor_Data_List_Types_Cons[string]
													var listMap_260_tail *Constructor_Data_List_Types_Cons[string]
													var listMap_260_slab []Constructor_Data_List_Types_Cons[string]
													var listMap_260_sidx int
													listMap_260_scap := 64
													for ; listMap_260_cur != nil; listMap_260_cur = listMap_260_cur.V1 {
														listMap_260_x := listMap_260_cur.V0
														_ = listMap_260_x
														var __t264 string
														{
															var __t_tag_261 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_260_x.UnsafePtr).V1
															_ = __t_tag_261
															if uint32(__t_tag_261.IntVal) == 2187435972 {
																__t264 = "B"
																goto end_branch_264
															}
														}
														{
															var __t_tag_262 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_260_x.UnsafePtr).V1
															_ = __t_tag_262
															if uint32(__t_tag_262.IntVal) == 277954537 {
																__t264 = "M"
																goto end_branch_264
															}
														}
														{
															var __t_tag_263 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_260_x.UnsafePtr).V1
															_ = __t_tag_263
															if uint32(__t_tag_263.IntVal) == 2859257932 {
																__t264 = "E"
																goto end_branch_264
															}
														}
														{
															__t264 = gopurs_runtime.Fail[string]("Failed pattern match")
														}
													end_branch_264:
														var listMap_260_node *Constructor_Data_List_Types_Cons[string]
														if (listMap_260_sidx) < (len(listMap_260_slab)) {
															listMap_260_node = &listMap_260_slab[listMap_260_sidx]
															listMap_260_sidx++
														} else {
															listMap_260_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_260_scap)
															listMap_260_node = &listMap_260_slab[0]
															listMap_260_sidx = 1
															if listMap_260_scap < 4096 {
																listMap_260_scap <<= 1
															}
														}
														listMap_260_node.Rc = 1
														listMap_260_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_117_251, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_260_x.UnsafePtr).V0).StrVal(), " ", __t264), ")")
														if listMap_260_tail == nil {
															listMap_260_head = listMap_260_node
															listMap_260_tail = listMap_260_node
														} else {
															listMap_260_tail.V1 = listMap_260_node
															listMap_260_tail = listMap_260_node
														}
													}
													return listMap_260_head
												}()), " : Nil)")
											}
										end_branch_265:
											message_120_254 := gopurs_runtime.ConcatString4("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
												listMap_255_cur := __local_var_118_252
												_ = listMap_255_cur
												var listMap_255_head *Constructor_Data_List_Types_Cons[string]
												var listMap_255_tail *Constructor_Data_List_Types_Cons[string]
												var listMap_255_slab []Constructor_Data_List_Types_Cons[string]
												var listMap_255_sidx int
												listMap_255_scap := 64
												for ; listMap_255_cur != nil; listMap_255_cur = listMap_255_cur.V1 {
													listMap_255_x := listMap_255_cur.V0
													_ = listMap_255_x
													var __t259 string
													{
														var __t_tag_256 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_255_x.UnsafePtr).V1
														_ = __t_tag_256
														if uint32(__t_tag_256.IntVal) == 2187435972 {
															__t259 = "B"
															goto end_branch_259
														}
													}
													{
														var __t_tag_257 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_255_x.UnsafePtr).V1
														_ = __t_tag_257
														if uint32(__t_tag_257.IntVal) == 277954537 {
															__t259 = "M"
															goto end_branch_259
														}
													}
													{
														var __t_tag_258 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_255_x.UnsafePtr).V1
														_ = __t_tag_258
														if uint32(__t_tag_258.IntVal) == 2859257932 {
															__t259 = "E"
															goto end_branch_259
														}
													}
													{
														__t259 = gopurs_runtime.Fail[string]("Failed pattern match")
													}
												end_branch_259:
													var listMap_255_node *Constructor_Data_List_Types_Cons[string]
													if (listMap_255_sidx) < (len(listMap_255_slab)) {
														listMap_255_node = &listMap_255_slab[listMap_255_sidx]
														listMap_255_sidx++
													} else {
														listMap_255_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_255_scap)
														listMap_255_node = &listMap_255_slab[0]
														listMap_255_sidx = 1
														if listMap_255_scap < 4096 {
															listMap_255_scap <<= 1
														}
													}
													listMap_255_node.Rc = 1
													listMap_255_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_116_250, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_255_x.UnsafePtr).V0).StrVal(), " ", __t259), ")")
													if listMap_255_tail == nil {
														listMap_255_head = listMap_255_node
														listMap_255_tail = listMap_255_node
													} else {
														listMap_255_tail.V1 = listMap_255_node
														listMap_255_tail = listMap_255_node
													}
												}
												return listMap_255_head
											}()), " : Nil)\x0aActual:   ", __t265)
											__local_var_121_266 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_120_254))
											_ = __local_var_121_266
											var __t268 gopurs_runtime.Value
											if (__local_var_115_249) != (true) {
												__t268 = __local_var_121_266
											} else {
												__t268 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													return Get_Data_Unit_unit()
												})
											}
											__local_var_122_267 := __t268
											__local_var_123_269 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												_dollar___unused_123_270 := gopurs_runtime.Apply(__local_var_122_267, gopurs_runtime.Value{})
												_ = _dollar___unused_123_270
												return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_120_254), gopurs_runtime.Bool(__local_var_115_249), gopurs_runtime.Value{})
											})
											__local_var_124_271 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												_dollar___unused_124_272 := gopurs_runtime.Apply(__local_var_123_269, gopurs_runtime.Value{})
												_ = _dollar___unused_124_272
												cell_126_273 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
												__local_var_128_275 := (&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]]{1, (&Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]{1, GRec_Main_374725042{int64(4), cell_126_273, "retained", int64(8)}, uint32(2859257932)}), (*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
													P_byteOffset int64
													P_cell       gopurs_runtime.Value
													P_label      string
													P_rowIndex   int64
												}, uint32]])(nil)})
												widerRef_127_274 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_2561692500_849153993((&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]]{1, (&Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]{1, GRec_Main_374725042{int64(4), cell_126_273, "retained", int64(8)}, uint32(2187435972)}), __local_var_128_275})))})
												refRd_st_277 := gopurs_runtime.AsEffectRef(widerRef_127_274)
												refRd_st_277.Mu.Lock()
												refRd_val_277 := refRd_st_277.Val
												refRd_st_277.Mu.Unlock()
												wider_129_276 := refRd_val_277
												genericRef_130_278 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(x_130 gopurs_runtime.Value) gopurs_runtime.Value {
													return x_130
												}))
												refRd_st_280 := gopurs_runtime.AsEffectRef(genericRef_130_278)
												refRd_st_280.Mu.Lock()
												refRd_val_280 := refRd_st_280.Val
												refRd_st_280.Mu.Unlock()
												generic_132_279 := refRd_val_280
												roundtrip_133_281 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_2561692500_849153993(Call_Worker_invoke__1103497609(generic_132_279, Rebox_Main_849153993_2561692500(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](wider_129_276)))))})
												_ = roundtrip_133_281
												var __t328 gopurs_runtime.Value
												{
													var __t_and_288 bool = false
													if roundtrip_133_281.Type == 9 && roundtrip_133_281.IntVal == 1358893437 && roundtrip_133_281.UnsafePtr != nil {
														var __t_tag_285 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_133_281.UnsafePtr).V1
														_ = __t_tag_285
														var __t_and_287 bool = false
														if __t_tag_285 != nil {
															var __t_tag_286 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_133_281.UnsafePtr).V1).V1
															_ = __t_tag_286
															__t_and_287 = (__t_tag_286 == nil)
														}
														__t_and_288 = __t_and_287
													}
													if __t_and_288 {
														__local_var_134_289 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_133_281.UnsafePtr).V0.UnsafePtr).V0
														__local_var_135_290 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_133_281.UnsafePtr).V1).V0.UnsafePtr).V0
														__local_var_136_291 := gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(19)), gopurs_runtime.RecordGet(__local_var_134_289, "cell"))
														__local_var_137_292 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
															_dollar___unused_137_293 := gopurs_runtime.Apply(__local_var_136_291, gopurs_runtime.Value{})
															_ = _dollar___unused_137_293
															refRd_st_295 := gopurs_runtime.AsEffectRef(gopurs_runtime.RecordGet(__local_var_135_290, "cell"))
															refRd_st_295.Mu.Lock()
															refRd_val_295 := refRd_st_295.Val
															refRd_st_295.Mu.Unlock()
															observed_139_294 := refRd_val_295
															__local_var_140_296 := int64(19)
															__local_var_141_297 := observed_139_294.IntVal
															result_142_298 := (__local_var_141_297) == (__local_var_140_296)
															_ = result_142_298
															message_143_299 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_140_296), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_141_297))
															__local_var_144_300 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_143_299))
															_ = __local_var_144_300
															var __t302 gopurs_runtime.Value
															if (result_142_298) != (true) {
																__t302 = __local_var_144_300
															} else {
																__t302 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	return Get_Data_Unit_unit()
																})
															}
															__local_var_145_301 := __t302
															__local_var_146_303 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																_dollar___unused_146_304 := gopurs_runtime.Apply(__local_var_145_301, gopurs_runtime.Value{})
																_ = _dollar___unused_146_304
																return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_143_299), gopurs_runtime.Bool(result_142_298), gopurs_runtime.Value{})
															})
															__local_var_147_305 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																_dollar___unused_147_306 := gopurs_runtime.Apply(__local_var_146_303, gopurs_runtime.Value{})
																_ = _dollar___unused_147_306
																__local_var_148_307 := "retained"
																__local_var_149_308 := gopurs_runtime.RecordGet(__local_var_134_289, "label").StrVal()
																result_150_309 := (__local_var_149_308) == (__local_var_148_307)
																_ = result_150_309
																message_151_310 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(__local_var_148_307), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_149_308))
																__local_var_152_311 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_151_310))
																_ = __local_var_152_311
																var __t313 gopurs_runtime.Value
																if (result_150_309) != (true) {
																	__t313 = __local_var_152_311
																} else {
																	__t313 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																		return Get_Data_Unit_unit()
																	})
																}
																__local_var_153_312 := __t313
																__local_var_154_314 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	_dollar___unused_154_315 := gopurs_runtime.Apply(__local_var_153_312, gopurs_runtime.Value{})
																	_ = _dollar___unused_154_315
																	return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_151_310), gopurs_runtime.Bool(result_150_309), gopurs_runtime.Value{})
																})
																__local_var_155_316 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	_dollar___unused_155_317 := gopurs_runtime.Apply(__local_var_154_314, gopurs_runtime.Value{})
																	_ = _dollar___unused_155_317
																	__local_var_156_318 := int64(12)
																	__local_var_157_319 := Call_Main_coordinateSum(UnboxRec_Main_3586402829(__local_var_135_290))
																	result_158_320 := (__local_var_157_319) == (__local_var_156_318)
																	_ = result_158_320
																	message_159_321 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_156_318), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_157_319))
																	__local_var_160_322 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_159_321))
																	_ = __local_var_160_322
																	var __t324 gopurs_runtime.Value
																	if (result_158_320) != (true) {
																		__t324 = gopurs_runtime.Apply(__local_var_160_322, gopurs_runtime.Value{})
																	} else {
																		__t324 = Get_Data_Unit_unit()
																	}
																	_dollar___unused_162_323 := __t324
																	_ = _dollar___unused_162_323
																	return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_159_321), gopurs_runtime.Bool(result_158_320), gopurs_runtime.Value{})
																})
																__local_var_156_325 := __local_var_155_316
																return gopurs_runtime.Apply(__local_var_156_325, gopurs_runtime.Value{})
															})
															__local_var_148_326 := __local_var_147_305
															return gopurs_runtime.Apply(__local_var_148_326, gopurs_runtime.Value{})
														})
														__local_var_138_327 := __local_var_137_292
														__t328 = __local_var_138_327
														goto end_branch_328
													}
												}
												{
													__t328 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														message_134_283 := "Expected: true\x0aActual:   false"
														_dollar___unused_135_284 := gopurs_runtime.Apply2(Get_Effect_Console_error(), gopurs_runtime.Str(message_134_283), gopurs_runtime.Value{})
														_ = _dollar___unused_135_284
														return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_134_283), gopurs_runtime.Bool(false), gopurs_runtime.Value{})
													})
												}
											end_branch_328:
												__local_var_134_282 := __t328
												__local_var_135_329 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													_dollar___unused_135_330 := gopurs_runtime.Apply(__local_var_134_282, gopurs_runtime.Value{})
													_ = _dollar___unused_135_330
													refRd_st_332 := gopurs_runtime.AsEffectRef(cell_126_273)
													refRd_st_332.Mu.Lock()
													refRd_val_332 := refRd_st_332.Val
													refRd_st_332.Mu.Unlock()
													originalCell_137_331 := refRd_val_332
													__local_var_138_333 := int64(19)
													__local_var_139_334 := originalCell_137_331.IntVal
													result_140_335 := (__local_var_139_334) == (__local_var_138_333)
													_ = result_140_335
													message_141_336 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_138_333), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_139_334))
													__local_var_142_337 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_141_336))
													_ = __local_var_142_337
													var __t339 gopurs_runtime.Value
													if (result_140_335) != (true) {
														__t339 = __local_var_142_337
													} else {
														__t339 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
															return Get_Data_Unit_unit()
														})
													}
													__local_var_143_338 := __t339
													__local_var_144_340 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														_dollar___unused_144_341 := gopurs_runtime.Apply(__local_var_143_338, gopurs_runtime.Value{})
														_ = _dollar___unused_144_341
														return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_141_336), gopurs_runtime.Bool(result_140_335), gopurs_runtime.Value{})
													})
													__local_var_145_342 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														_dollar___unused_145_343 := gopurs_runtime.Apply(__local_var_144_340, gopurs_runtime.Value{})
														_ = _dollar___unused_145_343
														return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
													})
													__local_var_146_344 := __local_var_145_342
													return gopurs_runtime.Apply(__local_var_146_344, gopurs_runtime.Value{})
												})
												__local_var_136_345 := __local_var_135_329
												return gopurs_runtime.Apply(__local_var_136_345, gopurs_runtime.Value{})
											})
											__local_var_125_346 := __local_var_124_271
											return gopurs_runtime.Apply(__local_var_125_346, gopurs_runtime.Value{})
										})
										__local_var_110_347 := __local_var_109_229
										return gopurs_runtime.Apply(__local_var_110_347, gopurs_runtime.Value{})
									})
									__local_var_102_348 := __local_var_101_218
									return gopurs_runtime.Apply(__local_var_102_348, gopurs_runtime.Value{})
								})
								__local_var_93_349 := __local_var_92_200
								return gopurs_runtime.Apply(__local_var_93_349, gopurs_runtime.Value{})
							})
							__local_var_77_350 := __local_var_76_156
							return gopurs_runtime.Apply(__local_var_77_350, gopurs_runtime.Value{})
						})
						__local_var_65_351 := __local_var_64_137
						return gopurs_runtime.Apply(__local_var_65_351, gopurs_runtime.Value{})
					}
					__local_var_52_352 := __local_var_51_96
					return __local_var_52_352(gopurs_runtime.Value{})
				}
				__local_var_38_353 := __local_var_37_54
				return __local_var_38_353(gopurs_runtime.Value{})
			}
			__local_var_30_354 := __local_var_29_43
			return __local_var_30_354(gopurs_runtime.Value{})
		}
		__local_var_22_355 := __local_var_21_32
		return __local_var_22_355(gopurs_runtime.Value{})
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
	return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](cold_arg_1)
		_ = listMap_0_cur
		var listMap_0_head *Constructor_Data_List_Types_Cons[string]
		var listMap_0_tail *Constructor_Data_List_Types_Cons[string]
		var listMap_0_slab []Constructor_Data_List_Types_Cons[string]
		var listMap_0_sidx int
		listMap_0_scap := 64
		for ; listMap_0_cur != nil; listMap_0_cur = listMap_0_cur.V1 {
			listMap_0_x := listMap_0_cur.V0
			_ = listMap_0_x
			var __t4 string
			{
				var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_0_x.UnsafePtr).V1
				_ = __t_tag_1
				if uint32(__t_tag_1.IntVal) == 2187435972 {
					__t4 = "B"
					goto end_branch_4
				}
			}
			{
				var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_0_x.UnsafePtr).V1
				_ = __t_tag_2
				if uint32(__t_tag_2.IntVal) == 277954537 {
					__t4 = "M"
					goto end_branch_4
				}
			}
			{
				var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_0_x.UnsafePtr).V1
				_ = __t_tag_3
				if uint32(__t_tag_3.IntVal) == 2859257932 {
					__t4 = "E"
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Fail[string]("Failed pattern match")
			}
		end_branch_4:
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
			listMap_0_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(cold_arg_0, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_0_x.UnsafePtr).V0).StrVal(), " ", __t4), ")")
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

func Call_Main___gopurs_localrec_4(v_42 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_43 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_44 bool) bool {
	{
		if (v2_44) != (true) {
			return false
		}
	}
	{
		if v_42 == nil {
			return (v1_43 == nil) && (v2_44)
		}
	}
	{
		var __t_and_71 bool = false
		if v_42 != nil {
			var __t_and_70 bool = false
			if v1_43 != nil {
				var __t_and_69 bool = false
				if v2_44 {
					var __t_and_68 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_43).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_42).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_43).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_42).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t67 bool
						{
							var __t_tag_63 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_43).V0.UnsafePtr).V1
							_ = __t_tag_63
							if uint32(__t_tag_63.IntVal) == 2187435972 {
								var __t_tag_64 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_42).V0.UnsafePtr).V1
								_ = __t_tag_64
								__t67 = (uint32(__t_tag_64.IntVal) == 2187435972)
								goto end_branch_67
							}
						}
						{
							var __t_tag_65 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_43).V0.UnsafePtr).V1
							_ = __t_tag_65
							if uint32(__t_tag_65.IntVal) == 277954537 {
								var __t_tag_66 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_42).V0.UnsafePtr).V1
								_ = __t_tag_66
								__t67 = (uint32(__t_tag_66.IntVal) == 277954537)
								goto end_branch_67
							}
						}
						{
							var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_43).V0.UnsafePtr).V1
							_ = __t_tag_60
							var __t_and_62 bool = false
							if uint32(__t_tag_60.IntVal) == 2859257932 {
								var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_42).V0.UnsafePtr).V1
								_ = __t_tag_61
								__t_and_62 = (uint32(__t_tag_61.IntVal) == 2859257932)
							}
							__t67 = __t_and_62
						}
					end_branch_67:
						__t_and_68 = __t67
					}
					__t_and_69 = __t_and_68
				}
				__t_and_70 = Call_Main___gopurs_localrec_4((v_42).V1, (v1_43).V1, __t_and_69)
			}
			__t_and_71 = __t_and_70
		}
		return __t_and_71
	}
}

func Call_Main___gopurs_localrec_6(v_55 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_56 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_57 bool) bool {
	{
		if (v2_57) != (true) {
			return false
		}
	}
	{
		if v_55 == nil {
			return (v1_56 == nil) && (v2_57)
		}
	}
	{
		var __t_and_112 bool = false
		if v_55 != nil {
			var __t_and_111 bool = false
			if v1_56 != nil {
				var __t_and_110 bool = false
				if v2_57 {
					var __t_and_109 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_56).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_55).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_56).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_55).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t108 bool
						{
							var __t_tag_104 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_56).V0.UnsafePtr).V1
							_ = __t_tag_104
							if uint32(__t_tag_104.IntVal) == 2187435972 {
								var __t_tag_105 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_55).V0.UnsafePtr).V1
								_ = __t_tag_105
								__t108 = (uint32(__t_tag_105.IntVal) == 2187435972)
								goto end_branch_108
							}
						}
						{
							var __t_tag_106 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_56).V0.UnsafePtr).V1
							_ = __t_tag_106
							if uint32(__t_tag_106.IntVal) == 277954537 {
								var __t_tag_107 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_55).V0.UnsafePtr).V1
								_ = __t_tag_107
								__t108 = (uint32(__t_tag_107.IntVal) == 277954537)
								goto end_branch_108
							}
						}
						{
							var __t_tag_101 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_56).V0.UnsafePtr).V1
							_ = __t_tag_101
							var __t_and_103 bool = false
							if uint32(__t_tag_101.IntVal) == 2859257932 {
								var __t_tag_102 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_55).V0.UnsafePtr).V1
								_ = __t_tag_102
								__t_and_103 = (uint32(__t_tag_102.IntVal) == 2859257932)
							}
							__t108 = __t_and_103
						}
					end_branch_108:
						__t_and_109 = __t108
					}
					__t_and_110 = __t_and_109
				}
				__t_and_111 = Call_Main___gopurs_localrec_6((v_55).V1, (v1_56).V1, __t_and_110)
			}
			__t_and_112 = __t_and_111
		}
		return __t_and_112
	}
}

func Call_Main___gopurs_localrec_8(v_83 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_84 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_85 bool) bool {
	{
		if (v2_85) != (true) {
			return false
		}
	}
	{
		if v_83 == nil {
			return (v1_84 == nil) && (v2_85)
		}
	}
	{
		var __t_and_175 bool = false
		if v_83 != nil {
			var __t_and_174 bool = false
			if v1_84 != nil {
				var __t_and_173 bool = false
				if v2_85 {
					var __t_and_172 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_84).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_83).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_84).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_83).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t171 bool
						{
							var __t_tag_167 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_84).V0.UnsafePtr).V1
							_ = __t_tag_167
							if uint32(__t_tag_167.IntVal) == 2187435972 {
								var __t_tag_168 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_83).V0.UnsafePtr).V1
								_ = __t_tag_168
								__t171 = (uint32(__t_tag_168.IntVal) == 2187435972)
								goto end_branch_171
							}
						}
						{
							var __t_tag_169 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_84).V0.UnsafePtr).V1
							_ = __t_tag_169
							if uint32(__t_tag_169.IntVal) == 277954537 {
								var __t_tag_170 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_83).V0.UnsafePtr).V1
								_ = __t_tag_170
								__t171 = (uint32(__t_tag_170.IntVal) == 277954537)
								goto end_branch_171
							}
						}
						{
							var __t_tag_164 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_84).V0.UnsafePtr).V1
							_ = __t_tag_164
							var __t_and_166 bool = false
							if uint32(__t_tag_164.IntVal) == 2859257932 {
								var __t_tag_165 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_83).V0.UnsafePtr).V1
								_ = __t_tag_165
								__t_and_166 = (uint32(__t_tag_165.IntVal) == 2859257932)
							}
							__t171 = __t_and_166
						}
					end_branch_171:
						__t_and_172 = __t171
					}
					__t_and_173 = __t_and_172
				}
				__t_and_174 = Call_Main___gopurs_localrec_8((v_83).V1, (v1_84).V1, __t_and_173)
			}
			__t_and_175 = __t_and_174
		}
		return __t_and_175
	}
}

func Call_Main___gopurs_localrec_10(v_115 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_116 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_117 bool) bool {
	{
		if (v2_117) != (true) {
			return false
		}
	}
	{
		if v_115 == nil {
			return (v1_116 == nil) && (v2_117)
		}
	}
	{
		var __t_and_247 bool = false
		if v_115 != nil {
			var __t_and_246 bool = false
			if v1_116 != nil {
				var __t_and_245 bool = false
				if v2_117 {
					var __t_and_244 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_116).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_115).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_116).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_115).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t243 bool
						{
							var __t_tag_239 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_116).V0.UnsafePtr).V1
							_ = __t_tag_239
							if uint32(__t_tag_239.IntVal) == 2187435972 {
								var __t_tag_240 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_115).V0.UnsafePtr).V1
								_ = __t_tag_240
								__t243 = (uint32(__t_tag_240.IntVal) == 2187435972)
								goto end_branch_243
							}
						}
						{
							var __t_tag_241 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_116).V0.UnsafePtr).V1
							_ = __t_tag_241
							if uint32(__t_tag_241.IntVal) == 277954537 {
								var __t_tag_242 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_115).V0.UnsafePtr).V1
								_ = __t_tag_242
								__t243 = (uint32(__t_tag_242.IntVal) == 277954537)
								goto end_branch_243
							}
						}
						{
							var __t_tag_236 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_116).V0.UnsafePtr).V1
							_ = __t_tag_236
							var __t_and_238 bool = false
							if uint32(__t_tag_236.IntVal) == 2859257932 {
								var __t_tag_237 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_115).V0.UnsafePtr).V1
								_ = __t_tag_237
								__t_and_238 = (uint32(__t_tag_237.IntVal) == 2859257932)
							}
							__t243 = __t_and_238
						}
					end_branch_243:
						__t_and_244 = __t243
					}
					__t_and_245 = __t_and_244
				}
				__t_and_246 = Call_Main___gopurs_localrec_10((v_115).V1, (v1_116).V1, __t_and_245)
			}
			__t_and_247 = __t_and_246
		}
		return __t_and_247
	}
}

var cache___gopurs_record_keys_Main_11 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("byteOffset", "rowIndex")

func Get___gopurs_record_keys_Main_11() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_11
}

var cache___gopurs_record_keys_Main_12 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("byteOffset", "cell", "label", "rowIndex")

func Get___gopurs_record_keys_Main_12() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_12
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

func Rebox_Main_2826095630_348932501(in *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]) *Constructor_Data_Semiring_Semiring[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Semiring_Semiring[int64]{}
	out.V0 = in.V0
	out.V1 = in.V1
	out.V2 = in.V2.IntVal
	out.V3 = in.V3.IntVal
	return out
}

func Rebox_Main_3351995458_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_11() || (recordProjection_keys != nil && recordProjection_keys.K0 == "byteOffset" && recordProjection_keys.K1 == "rowIndex") {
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
		if recordProjection_data.RecordKeys4 == Get___gopurs_record_keys_Main_12() || (recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "byteOffset" && recordProjection_data.RecordKeys4.K1 == "cell" && recordProjection_data.RecordKeys4.K2 == "label" && recordProjection_data.RecordKeys4.K3 == "rowIndex") {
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
