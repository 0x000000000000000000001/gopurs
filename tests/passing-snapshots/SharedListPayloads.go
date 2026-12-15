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
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 1358893437 && v_1.UnsafePtr == nil {
						__t1 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
						goto end_branch_1
					}
				}
				__t1 = Call_Main___gopurs_cold_branch_2(__local_var_0_0, v_1)
			end_branch_1:
				return __t1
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
		original_3_3 := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})
		originalRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_3_3)})
		_ = originalRef_4_4
		callbackRef_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_shift(), gopurs_runtime.Int(int64(10))))
		refRd_st_7 := gopurs_runtime.AsEffectRef(callbackRef_5_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		callback_6_6 := refRd_val_7
		changed_7_8 := Call_Worker_invoke(callback_6_6, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_3_3)})
		__local_var_8_9 := Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](changed_7_8))
		result_9_10 := (__local_var_8_9) == ("15:2:B;-4:7:M;9:-3:E;")
		_ = result_9_10
		message_10_11 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("15:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_8_9))
		__local_var_11_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_11))
		_ = __local_var_11_12
		var __t15 gopurs_runtime.Value
		if (result_9_10) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_11_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_dollar___unused_12_14 := __t15
		_ = _dollar___unused_12_14
		__ffi_effect_arg_17 := message_10_11
		__ffi_effect_arg_18 := result_9_10
		_dollar___unused_12_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _dollar___unused_12_13
		__local_var_13_19 := Call_Worker_summarize(original_3_3)
		result_14_20 := (__local_var_13_19) == ("5:2:B;-4:7:M;9:-3:E;")
		_ = result_14_20
		message_15_21 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("5:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_13_19))
		__local_var_16_22 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_21))
		_ = __local_var_16_22
		var __t25 gopurs_runtime.Value
		if (result_14_20) != (true) {
			__t25 = gopurs_runtime.Apply(__local_var_16_22, gopurs_runtime.Value{})
		} else {
			__t25 = Get_Data_Unit_unit()
		}
		_dollar___unused_17_24 := __t25
		_ = _dollar___unused_17_24
		__ffi_effect_arg_27 := message_15_21
		__ffi_effect_arg_28 := result_14_20
		_dollar___unused_17_23 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_27, __ffi_effect_arg_28)
		_ = _dollar___unused_17_23
		__local_var_18_29 := Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](Call_Worker_invoke(callback_6_6, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})))
		result_19_30 := (__local_var_18_29) == ("")
		_ = result_19_30
		message_20_31 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(""), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_18_29))
		__local_var_21_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_31))
		_ = __local_var_21_32
		var __t35 gopurs_runtime.Value
		if (result_19_30) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_21_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_dollar___unused_22_34 := __t35
		_ = _dollar___unused_22_34
		__ffi_effect_arg_37 := message_20_31
		__ffi_effect_arg_38 := result_19_30
		_dollar___unused_22_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		_ = _dollar___unused_22_33
		echoed_23_39 := gopurs_runtime.Apply(Get_Main_echoPayload(), changed_7_8)
		__local_var_25_54 := Call_Main___gopurs_localrec_4(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](echoed_23_39), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](changed_7_8), true)
		_ = __local_var_25_54
		__local_var_26_55 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_26_55
		__local_var_27_56 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_27_56
		var __t63 string
		{
			if changed_7_8.Type == 9 && changed_7_8.IntVal == 1358893437 && changed_7_8.UnsafePtr == nil {
				__t63 = "Expected: Nil\x0aActual:   "
				goto end_branch_63
			}
		}
		{
			__t63 = gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_58_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](changed_7_8)
				_ = listMap_58_cur
				var listMap_58_head *Constructor_Data_List_Types_Cons[string]
				var listMap_58_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_58_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_58_sidx int
				listMap_58_scap := 64
				for ; listMap_58_cur != nil; listMap_58_cur = listMap_58_cur.V1 {
					listMap_58_x := listMap_58_cur.V0
					_ = listMap_58_x
					var __t62 string
					{
						var __t_tag_59 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_58_x.UnsafePtr).V1
						_ = __t_tag_59
						if uint32(__t_tag_59.IntVal) == 2187435972 {
							__t62 = "B"
							goto end_branch_62
						}
					}
					{
						var __t_tag_60 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_58_x.UnsafePtr).V1
						_ = __t_tag_60
						if uint32(__t_tag_60.IntVal) == 277954537 {
							__t62 = "M"
							goto end_branch_62
						}
					}
					{
						var __t_tag_61 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_58_x.UnsafePtr).V1
						_ = __t_tag_61
						if uint32(__t_tag_61.IntVal) == 2859257932 {
							__t62 = "E"
							goto end_branch_62
						}
					}
					{
						__t62 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_62:
					var listMap_58_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_58_sidx) < (len(listMap_58_slab)) {
						listMap_58_node = &listMap_58_slab[listMap_58_sidx]
						listMap_58_sidx++
					} else {
						listMap_58_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_58_scap)
						listMap_58_node = &listMap_58_slab[0]
						listMap_58_sidx = 1
						if listMap_58_scap < 4096 {
							listMap_58_scap <<= 1
						}
					}
					listMap_58_node.Rc = 1
					listMap_58_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_26_55, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_58_x.UnsafePtr).V0).StrVal(), " ", __t62), ")")
					if listMap_58_tail == nil {
						listMap_58_head = listMap_58_node
						listMap_58_tail = listMap_58_node
					} else {
						listMap_58_tail.V1 = listMap_58_node
						listMap_58_tail = listMap_58_node
					}
				}
				return listMap_58_head
			}()), " : Nil)\x0aActual:   ")
		}
	end_branch_63:
		var __t69 string
		{
			if echoed_23_39.Type == 9 && echoed_23_39.IntVal == 1358893437 && echoed_23_39.UnsafePtr == nil {
				__t69 = "Nil"
				goto end_branch_69
			}
		}
		{
			__t69 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_64_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](echoed_23_39)
				_ = listMap_64_cur
				var listMap_64_head *Constructor_Data_List_Types_Cons[string]
				var listMap_64_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_64_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_64_sidx int
				listMap_64_scap := 64
				for ; listMap_64_cur != nil; listMap_64_cur = listMap_64_cur.V1 {
					listMap_64_x := listMap_64_cur.V0
					_ = listMap_64_x
					var __t68 string
					{
						var __t_tag_65 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_64_x.UnsafePtr).V1
						_ = __t_tag_65
						if uint32(__t_tag_65.IntVal) == 2187435972 {
							__t68 = "B"
							goto end_branch_68
						}
					}
					{
						var __t_tag_66 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_64_x.UnsafePtr).V1
						_ = __t_tag_66
						if uint32(__t_tag_66.IntVal) == 277954537 {
							__t68 = "M"
							goto end_branch_68
						}
					}
					{
						var __t_tag_67 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_64_x.UnsafePtr).V1
						_ = __t_tag_67
						if uint32(__t_tag_67.IntVal) == 2859257932 {
							__t68 = "E"
							goto end_branch_68
						}
					}
					{
						__t68 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_68:
					var listMap_64_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_64_sidx) < (len(listMap_64_slab)) {
						listMap_64_node = &listMap_64_slab[listMap_64_sidx]
						listMap_64_sidx++
					} else {
						listMap_64_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_64_scap)
						listMap_64_node = &listMap_64_slab[0]
						listMap_64_sidx = 1
						if listMap_64_scap < 4096 {
							listMap_64_scap <<= 1
						}
					}
					listMap_64_node.Rc = 1
					listMap_64_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_27_56, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_64_x.UnsafePtr).V0).StrVal(), " ", __t68), ")")
					if listMap_64_tail == nil {
						listMap_64_head = listMap_64_node
						listMap_64_tail = listMap_64_node
					} else {
						listMap_64_tail.V1 = listMap_64_node
						listMap_64_tail = listMap_64_node
					}
				}
				return listMap_64_head
			}()), " : Nil)")
		}
	end_branch_69:
		message_28_57 := gopurs_runtime.ConcatString(__t63, __t69)
		__local_var_29_70 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_57))
		_ = __local_var_29_70
		var __t73 gopurs_runtime.Value
		if (__local_var_25_54) != (true) {
			__t73 = gopurs_runtime.Apply(__local_var_29_70, gopurs_runtime.Value{})
		} else {
			__t73 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_72 := __t73
		_ = _dollar___unused_30_72
		__ffi_effect_arg_75 := message_28_57
		__ffi_effect_arg_76 := __local_var_25_54
		_dollar___unused_30_71 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_75, __ffi_effect_arg_76)
		_ = _dollar___unused_30_71
		__local_var_31_77 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
		__local_var_33_92 := Call_Main___gopurs_localrec_6(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_31_77), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), true)
		_ = __local_var_33_92
		__local_var_34_93 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_34_93
		__local_var_35_94 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_35_94
		var __t102 string
		{
			var __t_tag_96 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
			_ = __t_tag_96
			if __t_tag_96 == nil {
				__t102 = "Expected: Nil\x0aActual:   "
				goto end_branch_102
			}
		}
		{
			__t102 = gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_97_cur := (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
				_ = listMap_97_cur
				var listMap_97_head *Constructor_Data_List_Types_Cons[string]
				var listMap_97_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_97_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_97_sidx int
				listMap_97_scap := 64
				for ; listMap_97_cur != nil; listMap_97_cur = listMap_97_cur.V1 {
					listMap_97_x := listMap_97_cur.V0
					_ = listMap_97_x
					var __t101 string
					{
						var __t_tag_98 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_97_x.UnsafePtr).V1
						_ = __t_tag_98
						if uint32(__t_tag_98.IntVal) == 2187435972 {
							__t101 = "B"
							goto end_branch_101
						}
					}
					{
						var __t_tag_99 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_97_x.UnsafePtr).V1
						_ = __t_tag_99
						if uint32(__t_tag_99.IntVal) == 277954537 {
							__t101 = "M"
							goto end_branch_101
						}
					}
					{
						var __t_tag_100 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_97_x.UnsafePtr).V1
						_ = __t_tag_100
						if uint32(__t_tag_100.IntVal) == 2859257932 {
							__t101 = "E"
							goto end_branch_101
						}
					}
					{
						__t101 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_101:
					var listMap_97_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_97_sidx) < (len(listMap_97_slab)) {
						listMap_97_node = &listMap_97_slab[listMap_97_sidx]
						listMap_97_sidx++
					} else {
						listMap_97_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_97_scap)
						listMap_97_node = &listMap_97_slab[0]
						listMap_97_sidx = 1
						if listMap_97_scap < 4096 {
							listMap_97_scap <<= 1
						}
					}
					listMap_97_node.Rc = 1
					listMap_97_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_34_93, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_97_x.UnsafePtr).V0).StrVal(), " ", __t101), ")")
					if listMap_97_tail == nil {
						listMap_97_head = listMap_97_node
						listMap_97_tail = listMap_97_node
					} else {
						listMap_97_tail.V1 = listMap_97_node
						listMap_97_tail = listMap_97_node
					}
				}
				return listMap_97_head
			}()), " : Nil)\x0aActual:   ")
		}
	end_branch_102:
		var __t108 string
		{
			if __local_var_31_77.Type == 9 && __local_var_31_77.IntVal == 1358893437 && __local_var_31_77.UnsafePtr == nil {
				__t108 = "Nil"
				goto end_branch_108
			}
		}
		{
			__t108 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_103_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_31_77)
				_ = listMap_103_cur
				var listMap_103_head *Constructor_Data_List_Types_Cons[string]
				var listMap_103_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_103_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_103_sidx int
				listMap_103_scap := 64
				for ; listMap_103_cur != nil; listMap_103_cur = listMap_103_cur.V1 {
					listMap_103_x := listMap_103_cur.V0
					_ = listMap_103_x
					var __t107 string
					{
						var __t_tag_104 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_103_x.UnsafePtr).V1
						_ = __t_tag_104
						if uint32(__t_tag_104.IntVal) == 2187435972 {
							__t107 = "B"
							goto end_branch_107
						}
					}
					{
						var __t_tag_105 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_103_x.UnsafePtr).V1
						_ = __t_tag_105
						if uint32(__t_tag_105.IntVal) == 277954537 {
							__t107 = "M"
							goto end_branch_107
						}
					}
					{
						var __t_tag_106 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_103_x.UnsafePtr).V1
						_ = __t_tag_106
						if uint32(__t_tag_106.IntVal) == 2859257932 {
							__t107 = "E"
							goto end_branch_107
						}
					}
					{
						__t107 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_107:
					var listMap_103_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_103_sidx) < (len(listMap_103_slab)) {
						listMap_103_node = &listMap_103_slab[listMap_103_sidx]
						listMap_103_sidx++
					} else {
						listMap_103_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_103_scap)
						listMap_103_node = &listMap_103_slab[0]
						listMap_103_sidx = 1
						if listMap_103_scap < 4096 {
							listMap_103_scap <<= 1
						}
					}
					listMap_103_node.Rc = 1
					listMap_103_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_35_94, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_103_x.UnsafePtr).V0).StrVal(), " ", __t107), ")")
					if listMap_103_tail == nil {
						listMap_103_head = listMap_103_node
						listMap_103_tail = listMap_103_node
					} else {
						listMap_103_tail.V1 = listMap_103_node
						listMap_103_tail = listMap_103_node
					}
				}
				return listMap_103_head
			}()), " : Nil)")
		}
	end_branch_108:
		message_36_95 := gopurs_runtime.ConcatString(__t102, __t108)
		__local_var_37_109 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_95))
		_ = __local_var_37_109
		var __t112 gopurs_runtime.Value
		if (__local_var_33_92) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_37_109, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_dollar___unused_38_111 := __t112
		_ = _dollar___unused_38_111
		__ffi_effect_arg_114 := message_36_95
		__ffi_effect_arg_115 := __local_var_33_92
		_dollar___unused_38_110 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_114, __ffi_effect_arg_115)
		_ = _dollar___unused_38_110
		mappedRef_39_116 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_mapStack(), gopurs_runtime.Func(func(v_39 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_39.UnsafePtr).V0, "rowIndex", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_39.UnsafePtr).V0, "rowIndex").IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_39.UnsafePtr).V1}))}
		})))
		refRd_st_118 := gopurs_runtime.AsEffectRef(mappedRef_39_116)
		refRd_st_118.Mu.Lock()
		refRd_val_118 := refRd_st_118.Val
		refRd_st_118.Mu.Unlock()
		mapped_40_117 := refRd_val_118
		moved_41_119 := Call_Worker_invoke(mapped_40_117, echoed_23_39)
		__local_var_42_120 := Call_Worker_summarize(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](moved_41_119))
		result_43_121 := (__local_var_42_120) == ("15:3:B;-4:8:M;9:-2:E;")
		_ = result_43_121
		message_44_122 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("15:3:B;-4:8:M;9:-2:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_42_120))
		__local_var_45_123 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_122))
		_ = __local_var_45_123
		var __t126 gopurs_runtime.Value
		if (result_43_121) != (true) {
			__t126 = gopurs_runtime.Apply(__local_var_45_123, gopurs_runtime.Value{})
		} else {
			__t126 = Get_Data_Unit_unit()
		}
		_dollar___unused_46_125 := __t126
		_ = _dollar___unused_46_125
		__ffi_effect_arg_128 := message_44_122
		__ffi_effect_arg_129 := result_43_121
		_dollar___unused_46_124 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_128, __ffi_effect_arg_129)
		_ = _dollar___unused_46_124
		savedRef_47_130 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep__558011587(), moved_41_119))
		refRd_st_132 := gopurs_runtime.AsEffectRef(savedRef_47_130)
		refRd_st_132.Mu.Lock()
		refRd_val_132 := refRd_st_132.Val
		refRd_st_132.Mu.Unlock()
		saved_48_131 := refRd_val_132
		__local_var_49_133 := gopurs_runtime.Apply(saved_48_131, Get_Data_Unit_unit())
		__local_var_51_148 := Call_Main___gopurs_localrec_8(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_49_133), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](moved_41_119), true)
		_ = __local_var_51_148
		__local_var_52_149 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_52_149
		__local_var_53_150 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_53_150
		var __t157 string
		{
			if moved_41_119.Type == 9 && moved_41_119.IntVal == 1358893437 && moved_41_119.UnsafePtr == nil {
				__t157 = "Expected: Nil\x0aActual:   "
				goto end_branch_157
			}
		}
		{
			__t157 = gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_152_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](moved_41_119)
				_ = listMap_152_cur
				var listMap_152_head *Constructor_Data_List_Types_Cons[string]
				var listMap_152_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_152_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_152_sidx int
				listMap_152_scap := 64
				for ; listMap_152_cur != nil; listMap_152_cur = listMap_152_cur.V1 {
					listMap_152_x := listMap_152_cur.V0
					_ = listMap_152_x
					var __t156 string
					{
						var __t_tag_153 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_152_x.UnsafePtr).V1
						_ = __t_tag_153
						if uint32(__t_tag_153.IntVal) == 2187435972 {
							__t156 = "B"
							goto end_branch_156
						}
					}
					{
						var __t_tag_154 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_152_x.UnsafePtr).V1
						_ = __t_tag_154
						if uint32(__t_tag_154.IntVal) == 277954537 {
							__t156 = "M"
							goto end_branch_156
						}
					}
					{
						var __t_tag_155 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_152_x.UnsafePtr).V1
						_ = __t_tag_155
						if uint32(__t_tag_155.IntVal) == 2859257932 {
							__t156 = "E"
							goto end_branch_156
						}
					}
					{
						__t156 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_156:
					var listMap_152_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_152_sidx) < (len(listMap_152_slab)) {
						listMap_152_node = &listMap_152_slab[listMap_152_sidx]
						listMap_152_sidx++
					} else {
						listMap_152_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_152_scap)
						listMap_152_node = &listMap_152_slab[0]
						listMap_152_sidx = 1
						if listMap_152_scap < 4096 {
							listMap_152_scap <<= 1
						}
					}
					listMap_152_node.Rc = 1
					listMap_152_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_52_149, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_152_x.UnsafePtr).V0).StrVal(), " ", __t156), ")")
					if listMap_152_tail == nil {
						listMap_152_head = listMap_152_node
						listMap_152_tail = listMap_152_node
					} else {
						listMap_152_tail.V1 = listMap_152_node
						listMap_152_tail = listMap_152_node
					}
				}
				return listMap_152_head
			}()), " : Nil)\x0aActual:   ")
		}
	end_branch_157:
		var __t163 string
		{
			if __local_var_49_133.Type == 9 && __local_var_49_133.IntVal == 1358893437 && __local_var_49_133.UnsafePtr == nil {
				__t163 = "Nil"
				goto end_branch_163
			}
		}
		{
			__t163 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_158_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_49_133)
				_ = listMap_158_cur
				var listMap_158_head *Constructor_Data_List_Types_Cons[string]
				var listMap_158_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_158_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_158_sidx int
				listMap_158_scap := 64
				for ; listMap_158_cur != nil; listMap_158_cur = listMap_158_cur.V1 {
					listMap_158_x := listMap_158_cur.V0
					_ = listMap_158_x
					var __t162 string
					{
						var __t_tag_159 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_158_x.UnsafePtr).V1
						_ = __t_tag_159
						if uint32(__t_tag_159.IntVal) == 2187435972 {
							__t162 = "B"
							goto end_branch_162
						}
					}
					{
						var __t_tag_160 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_158_x.UnsafePtr).V1
						_ = __t_tag_160
						if uint32(__t_tag_160.IntVal) == 277954537 {
							__t162 = "M"
							goto end_branch_162
						}
					}
					{
						var __t_tag_161 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_158_x.UnsafePtr).V1
						_ = __t_tag_161
						if uint32(__t_tag_161.IntVal) == 2859257932 {
							__t162 = "E"
							goto end_branch_162
						}
					}
					{
						__t162 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_162:
					var listMap_158_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_158_sidx) < (len(listMap_158_slab)) {
						listMap_158_node = &listMap_158_slab[listMap_158_sidx]
						listMap_158_sidx++
					} else {
						listMap_158_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_158_scap)
						listMap_158_node = &listMap_158_slab[0]
						listMap_158_sidx = 1
						if listMap_158_scap < 4096 {
							listMap_158_scap <<= 1
						}
					}
					listMap_158_node.Rc = 1
					listMap_158_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_53_150, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_158_x.UnsafePtr).V0).StrVal(), " ", __t162), ")")
					if listMap_158_tail == nil {
						listMap_158_head = listMap_158_node
						listMap_158_tail = listMap_158_node
					} else {
						listMap_158_tail.V1 = listMap_158_node
						listMap_158_tail = listMap_158_node
					}
				}
				return listMap_158_head
			}()), " : Nil)")
		}
	end_branch_163:
		message_54_151 := gopurs_runtime.ConcatString(__t157, __t163)
		__local_var_55_164 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_151))
		_ = __local_var_55_164
		var __t167 gopurs_runtime.Value
		if (__local_var_51_148) != (true) {
			__t167 = gopurs_runtime.Apply(__local_var_55_164, gopurs_runtime.Value{})
		} else {
			__t167 = Get_Data_Unit_unit()
		}
		_dollar___unused_56_166 := __t167
		_ = _dollar___unused_56_166
		__ffi_effect_arg_169 := message_54_151
		__ffi_effect_arg_170 := __local_var_51_148
		_dollar___unused_56_165 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_169, __ffi_effect_arg_170)
		_ = _dollar___unused_56_165
		__local_var_57_171 := Call_Worker_summarize(Call_Worker_prepend(GRec_Main_3586402829{int64(-8), int64(12)}, uint32(2859257932), original_3_3))
		result_58_172 := (__local_var_57_171) == ("-8:12:E;5:2:B;-4:7:M;9:-3:E;")
		_ = result_58_172
		message_59_173 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("-8:12:E;5:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_57_171))
		__local_var_60_174 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_59_173))
		_ = __local_var_60_174
		var __t177 gopurs_runtime.Value
		if (result_58_172) != (true) {
			__t177 = gopurs_runtime.Apply(__local_var_60_174, gopurs_runtime.Value{})
		} else {
			__t177 = Get_Data_Unit_unit()
		}
		_dollar___unused_61_176 := __t177
		_ = _dollar___unused_61_176
		__ffi_effect_arg_179 := message_59_173
		__ffi_effect_arg_180 := result_58_172
		_dollar___unused_61_175 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_179, __ffi_effect_arg_180)
		_ = _dollar___unused_61_175
		__local_var_62_181 := Call_Worker_summarize(Call_Worker_prepend(GRec_Main_3586402829{int64(0), int64(0)}, uint32(277954537), original_3_3))
		result_63_182 := (__local_var_62_181) == ("0:0:M;5:2:B;-4:7:M;9:-3:E;")
		_ = result_63_182
		message_64_183 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("0:0:M;5:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_62_181))
		__local_var_65_184 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_64_183))
		_ = __local_var_65_184
		var __t187 gopurs_runtime.Value
		if (result_63_182) != (true) {
			__t187 = gopurs_runtime.Apply(__local_var_65_184, gopurs_runtime.Value{})
		} else {
			__t187 = Get_Data_Unit_unit()
		}
		_dollar___unused_66_186 := __t187
		_ = _dollar___unused_66_186
		__ffi_effect_arg_189 := message_64_183
		__ffi_effect_arg_190 := result_63_182
		_dollar___unused_66_185 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_189, __ffi_effect_arg_190)
		_ = _dollar___unused_66_185
		refRd_st_192 := gopurs_runtime.AsEffectRef(originalRef_4_4)
		refRd_st_192.Mu.Lock()
		refRd_val_192 := refRd_st_192.Val
		refRd_st_192.Mu.Unlock()
		preserved_67_191 := refRd_val_192
		__local_var_69_207 := Call_Main___gopurs_localrec_10(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_67_191), original_3_3, true)
		_ = __local_var_69_207
		__local_var_70_208 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_70_208
		__local_var_71_209 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_byteOffsetIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_rowIndexIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_71_209
		var __t221 string
		{
			if preserved_67_191.Type == 9 && preserved_67_191.IntVal == 1358893437 && preserved_67_191.UnsafePtr == nil {
				__t221 = "Nil"
				goto end_branch_221
			}
		}
		{
			__t221 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_216_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_67_191)
				_ = listMap_216_cur
				var listMap_216_head *Constructor_Data_List_Types_Cons[string]
				var listMap_216_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_216_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_216_sidx int
				listMap_216_scap := 64
				for ; listMap_216_cur != nil; listMap_216_cur = listMap_216_cur.V1 {
					listMap_216_x := listMap_216_cur.V0
					_ = listMap_216_x
					var __t220 string
					{
						var __t_tag_217 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_216_x.UnsafePtr).V1
						_ = __t_tag_217
						if uint32(__t_tag_217.IntVal) == 2187435972 {
							__t220 = "B"
							goto end_branch_220
						}
					}
					{
						var __t_tag_218 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_216_x.UnsafePtr).V1
						_ = __t_tag_218
						if uint32(__t_tag_218.IntVal) == 277954537 {
							__t220 = "M"
							goto end_branch_220
						}
					}
					{
						var __t_tag_219 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_216_x.UnsafePtr).V1
						_ = __t_tag_219
						if uint32(__t_tag_219.IntVal) == 2859257932 {
							__t220 = "E"
							goto end_branch_220
						}
					}
					{
						__t220 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_220:
					var listMap_216_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_216_sidx) < (len(listMap_216_slab)) {
						listMap_216_node = &listMap_216_slab[listMap_216_sidx]
						listMap_216_sidx++
					} else {
						listMap_216_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_216_scap)
						listMap_216_node = &listMap_216_slab[0]
						listMap_216_sidx = 1
						if listMap_216_scap < 4096 {
							listMap_216_scap <<= 1
						}
					}
					listMap_216_node.Rc = 1
					listMap_216_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_71_209, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_216_x.UnsafePtr).V0).StrVal(), " ", __t220), ")")
					if listMap_216_tail == nil {
						listMap_216_head = listMap_216_node
						listMap_216_tail = listMap_216_node
					} else {
						listMap_216_tail.V1 = listMap_216_node
						listMap_216_tail = listMap_216_node
					}
				}
				return listMap_216_head
			}()), " : Nil)")
		}
	end_branch_221:
		message_72_210 := gopurs_runtime.ConcatString4("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
			listMap_211_cur := original_3_3
			_ = listMap_211_cur
			var listMap_211_head *Constructor_Data_List_Types_Cons[string]
			var listMap_211_tail *Constructor_Data_List_Types_Cons[string]
			var listMap_211_slab []Constructor_Data_List_Types_Cons[string]
			var listMap_211_sidx int
			listMap_211_scap := 64
			for ; listMap_211_cur != nil; listMap_211_cur = listMap_211_cur.V1 {
				listMap_211_x := listMap_211_cur.V0
				_ = listMap_211_x
				var __t215 string
				{
					var __t_tag_212 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_211_x.UnsafePtr).V1
					_ = __t_tag_212
					if uint32(__t_tag_212.IntVal) == 2187435972 {
						__t215 = "B"
						goto end_branch_215
					}
				}
				{
					var __t_tag_213 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_211_x.UnsafePtr).V1
					_ = __t_tag_213
					if uint32(__t_tag_213.IntVal) == 277954537 {
						__t215 = "M"
						goto end_branch_215
					}
				}
				{
					var __t_tag_214 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_211_x.UnsafePtr).V1
					_ = __t_tag_214
					if uint32(__t_tag_214.IntVal) == 2859257932 {
						__t215 = "E"
						goto end_branch_215
					}
				}
				{
					__t215 = gopurs_runtime.Fail[string]("Failed pattern match")
				}
			end_branch_215:
				var listMap_211_node *Constructor_Data_List_Types_Cons[string]
				if (listMap_211_sidx) < (len(listMap_211_slab)) {
					listMap_211_node = &listMap_211_slab[listMap_211_sidx]
					listMap_211_sidx++
				} else {
					listMap_211_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_211_scap)
					listMap_211_node = &listMap_211_slab[0]
					listMap_211_sidx = 1
					if listMap_211_scap < 4096 {
						listMap_211_scap <<= 1
					}
				}
				listMap_211_node.Rc = 1
				listMap_211_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_70_208, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_211_x.UnsafePtr).V0).StrVal(), " ", __t215), ")")
				if listMap_211_tail == nil {
					listMap_211_head = listMap_211_node
					listMap_211_tail = listMap_211_node
				} else {
					listMap_211_tail.V1 = listMap_211_node
					listMap_211_tail = listMap_211_node
				}
			}
			return listMap_211_head
		}()), " : Nil)\x0aActual:   ", __t221)
		__local_var_73_222 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_72_210))
		_ = __local_var_73_222
		var __t225 gopurs_runtime.Value
		if (__local_var_69_207) != (true) {
			__t225 = gopurs_runtime.Apply(__local_var_73_222, gopurs_runtime.Value{})
		} else {
			__t225 = Get_Data_Unit_unit()
		}
		_dollar___unused_74_224 := __t225
		_ = _dollar___unused_74_224
		__ffi_effect_arg_227 := message_72_210
		__ffi_effect_arg_228 := __local_var_69_207
		_dollar___unused_74_223 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_227, __ffi_effect_arg_228)
		_ = _dollar___unused_74_223
		cell_75_229 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		widerRef_76_230 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_2561692500_849153993((&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]]{1, (&Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]{1, GRec_Main_374725042{int64(4), cell_75_229, "retained", int64(8)}, uint32(2187435972)}), (&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]]{1, (&Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]{1, GRec_Main_374725042{int64(4), cell_75_229, "retained", int64(8)}, uint32(2859257932)}), (*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_byteOffset int64
			P_cell       gopurs_runtime.Value
			P_label      string
			P_rowIndex   int64
		}, uint32]])(nil)})})))})
		refRd_st_232 := gopurs_runtime.AsEffectRef(widerRef_76_230)
		refRd_st_232.Mu.Lock()
		refRd_val_232 := refRd_st_232.Val
		refRd_st_232.Mu.Unlock()
		wider_77_231 := refRd_val_232
		genericRef_78_233 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(x_78 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_78
		}))
		refRd_st_235 := gopurs_runtime.AsEffectRef(genericRef_78_233)
		refRd_st_235.Mu.Lock()
		refRd_val_235 := refRd_st_235.Val
		refRd_st_235.Mu.Unlock()
		generic_79_234 := refRd_val_235
		roundtrip_80_236 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_2561692500_849153993(Call_Worker_invoke__1103497609(generic_79_234, Rebox_Main_849153993_2561692500(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](wider_77_231)))))})
		_ = roundtrip_80_236
		var __t278 gopurs_runtime.Value
		{
			var __t_and_241 bool = false
			if roundtrip_80_236.Type == 9 && roundtrip_80_236.IntVal == 1358893437 && roundtrip_80_236.UnsafePtr != nil {
				var __t_tag_238 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_236.UnsafePtr).V1
				_ = __t_tag_238
				var __t_and_240 bool = false
				if __t_tag_238 != nil {
					var __t_tag_239 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_236.UnsafePtr).V1).V1
					_ = __t_tag_239
					__t_and_240 = (__t_tag_239 == nil)
				}
				__t_and_241 = __t_and_240
			}
			if __t_and_241 {
				refWr_st_243 := gopurs_runtime.AsEffectRef(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_11()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "cell")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_236.UnsafePtr).V0.UnsafePtr).V0))
				refWr_st_243.Mu.Lock()
				refWr_st_243.Val = gopurs_runtime.Int(int64(19))
				refWr_st_243.Mu.Unlock()
				refRd_st_245 := gopurs_runtime.AsEffectRef(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_11()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "cell")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_236.UnsafePtr).V1).V0.UnsafePtr).V0))
				refRd_st_245.Mu.Lock()
				refRd_val_245 := refRd_st_245.Val
				refRd_st_245.Mu.Unlock()
				observed_82_244 := refRd_val_245
				result_83_246 := (observed_82_244.IntVal) == (int64(19))
				_ = result_83_246
				message_84_247 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(19)), "\x0aActual:   ", Data_Show_ShowIntImpl(observed_82_244.IntVal))
				__local_var_85_248 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_84_247))
				_ = __local_var_85_248
				var __t251 gopurs_runtime.Value
				if (result_83_246) != (true) {
					__t251 = gopurs_runtime.Apply(__local_var_85_248, gopurs_runtime.Value{})
				} else {
					__t251 = Get_Data_Unit_unit()
				}
				_dollar___unused_86_250 := __t251
				_ = _dollar___unused_86_250
				__ffi_effect_arg_253 := message_84_247
				__ffi_effect_arg_254 := result_83_246
				_dollar___unused_86_249 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_253, __ffi_effect_arg_254)
				_ = _dollar___unused_86_249
				result_87_255 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_11()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "label")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_236.UnsafePtr).V0.UnsafePtr).V0).StrVal()) == ("retained")
				_ = result_87_255
				message_88_256 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("retained"), "\x0aActual:   ", Data_Show_ShowStringImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_11()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "label")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_236.UnsafePtr).V0.UnsafePtr).V0).StrVal()))
				__local_var_89_257 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_88_256))
				_ = __local_var_89_257
				var __t260 gopurs_runtime.Value
				if (result_87_255) != (true) {
					__t260 = gopurs_runtime.Apply(__local_var_89_257, gopurs_runtime.Value{})
				} else {
					__t260 = Get_Data_Unit_unit()
				}
				_dollar___unused_90_259 := __t260
				_ = _dollar___unused_90_259
				__ffi_effect_arg_262 := message_88_256
				__ffi_effect_arg_263 := result_87_255
				_dollar___unused_90_258 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_262, __ffi_effect_arg_263)
				_ = _dollar___unused_90_258
				__local_var_91_264 := Call_Main_coordinateSum(UnboxRec_Main_3586402829((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_236.UnsafePtr).V1).V0.UnsafePtr).V0))
				result_92_265 := (__local_var_91_264) == (int64(12))
				_ = result_92_265
				message_93_266 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(12)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_91_264))
				__local_var_94_267 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_93_266))
				_ = __local_var_94_267
				var __t269 gopurs_runtime.Value
				if (result_92_265) != (true) {
					__t269 = gopurs_runtime.Apply(__local_var_94_267, gopurs_runtime.Value{})
				} else {
					__t269 = Get_Data_Unit_unit()
				}
				_dollar___unused_95_268 := __t269
				_ = _dollar___unused_95_268
				__ffi_effect_arg_271 := message_93_266
				__ffi_effect_arg_272 := result_92_265
				__t278 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_271, __ffi_effect_arg_272)
				goto end_branch_278
			}
		}
		{
			__ffi_effect_arg_274 := "Expected: true\x0aActual:   false"
			_ = Effect_Console_Error_runEffectWorker(__ffi_effect_arg_274)
			__ffi_effect_arg_276 := "Expected: true\x0aActual:   false"
			__ffi_effect_arg_277 := false
			__t278 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_276, __ffi_effect_arg_277)
		}
	end_branch_278:
		_dollar___unused_81_237 := __t278
		_ = _dollar___unused_81_237
		refRd_st_280 := gopurs_runtime.AsEffectRef(cell_75_229)
		refRd_st_280.Mu.Lock()
		refRd_val_280 := refRd_st_280.Val
		refRd_st_280.Mu.Unlock()
		originalCell_82_279 := refRd_val_280
		result_83_281 := (originalCell_82_279.IntVal) == (int64(19))
		_ = result_83_281
		message_84_282 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(19)), "\x0aActual:   ", Data_Show_ShowIntImpl(originalCell_82_279.IntVal))
		__local_var_85_283 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_84_282))
		_ = __local_var_85_283
		var __t286 gopurs_runtime.Value
		if (result_83_281) != (true) {
			__t286 = gopurs_runtime.Apply(__local_var_85_283, gopurs_runtime.Value{})
		} else {
			__t286 = Get_Data_Unit_unit()
		}
		_dollar___unused_86_285 := __t286
		_ = _dollar___unused_86_285
		__ffi_effect_arg_288 := message_84_282
		__ffi_effect_arg_289 := result_83_281
		_dollar___unused_86_284 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_288, __ffi_effect_arg_289)
		_ = _dollar___unused_86_284
		__ffi_effect_arg_291 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_291)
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
							var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_4).V0.UnsafePtr).V1
							_ = __t_tag_1
							if uint32(__t_tag_1.IntVal) == 2187435972 {
								var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_3).V0.UnsafePtr).V1
								_ = __t_tag_2
								__t8 = (uint32(__t_tag_2.IntVal) == 2187435972)
								goto end_branch_8
							}
						}
						{
							var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_4).V0.UnsafePtr).V1
							_ = __t_tag_3
							if uint32(__t_tag_3.IntVal) == 277954537 {
								var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_3).V0.UnsafePtr).V1
								_ = __t_tag_4
								__t8 = (uint32(__t_tag_4.IntVal) == 277954537)
								goto end_branch_8
							}
						}
						{
							var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_4).V0.UnsafePtr).V1
							_ = __t_tag_5
							var __t_and_7 bool = false
							if uint32(__t_tag_5.IntVal) == 2859257932 {
								var __t_tag_6 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_3).V0.UnsafePtr).V1
								_ = __t_tag_6
								__t_and_7 = (uint32(__t_tag_6.IntVal) == 2859257932)
							}
							__t8 = __t_and_7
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

func Call_Main___gopurs_localrec_4(v_25 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_26 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_27 bool) bool {
	{
		if (v2_27) != (true) {
			return false
		}
	}
	{
		if v_25 == nil {
			return (v1_26 == nil) && (v2_27)
		}
	}
	{
		var __t_and_52 bool = false
		if v_25 != nil {
			var __t_and_51 bool = false
			if v1_26 != nil {
				var __t_and_50 bool = false
				if v2_27 {
					var __t_and_49 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_26).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_25).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_26).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_25).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t48 bool
						{
							var __t_tag_41 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_26).V0.UnsafePtr).V1
							_ = __t_tag_41
							if uint32(__t_tag_41.IntVal) == 2187435972 {
								var __t_tag_42 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_25).V0.UnsafePtr).V1
								_ = __t_tag_42
								__t48 = (uint32(__t_tag_42.IntVal) == 2187435972)
								goto end_branch_48
							}
						}
						{
							var __t_tag_43 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_26).V0.UnsafePtr).V1
							_ = __t_tag_43
							if uint32(__t_tag_43.IntVal) == 277954537 {
								var __t_tag_44 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_25).V0.UnsafePtr).V1
								_ = __t_tag_44
								__t48 = (uint32(__t_tag_44.IntVal) == 277954537)
								goto end_branch_48
							}
						}
						{
							var __t_tag_45 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_26).V0.UnsafePtr).V1
							_ = __t_tag_45
							var __t_and_47 bool = false
							if uint32(__t_tag_45.IntVal) == 2859257932 {
								var __t_tag_46 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_25).V0.UnsafePtr).V1
								_ = __t_tag_46
								__t_and_47 = (uint32(__t_tag_46.IntVal) == 2859257932)
							}
							__t48 = __t_and_47
						}
					end_branch_48:
						__t_and_49 = __t48
					}
					__t_and_50 = __t_and_49
				}
				__t_and_51 = Call_Main___gopurs_localrec_4((v_25).V1, (v1_26).V1, __t_and_50)
			}
			__t_and_52 = __t_and_51
		}
		return __t_and_52
	}
}

func Call_Main___gopurs_localrec_6(v_33 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_34 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_35 bool) bool {
	{
		if (v2_35) != (true) {
			return false
		}
	}
	{
		if v_33 == nil {
			return (v1_34 == nil) && (v2_35)
		}
	}
	{
		var __t_and_90 bool = false
		if v_33 != nil {
			var __t_and_89 bool = false
			if v1_34 != nil {
				var __t_and_88 bool = false
				if v2_35 {
					var __t_and_87 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_34).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_33).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_34).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_33).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t86 bool
						{
							var __t_tag_79 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_34).V0.UnsafePtr).V1
							_ = __t_tag_79
							if uint32(__t_tag_79.IntVal) == 2187435972 {
								var __t_tag_80 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_33).V0.UnsafePtr).V1
								_ = __t_tag_80
								__t86 = (uint32(__t_tag_80.IntVal) == 2187435972)
								goto end_branch_86
							}
						}
						{
							var __t_tag_81 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_34).V0.UnsafePtr).V1
							_ = __t_tag_81
							if uint32(__t_tag_81.IntVal) == 277954537 {
								var __t_tag_82 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_33).V0.UnsafePtr).V1
								_ = __t_tag_82
								__t86 = (uint32(__t_tag_82.IntVal) == 277954537)
								goto end_branch_86
							}
						}
						{
							var __t_tag_83 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_34).V0.UnsafePtr).V1
							_ = __t_tag_83
							var __t_and_85 bool = false
							if uint32(__t_tag_83.IntVal) == 2859257932 {
								var __t_tag_84 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_33).V0.UnsafePtr).V1
								_ = __t_tag_84
								__t_and_85 = (uint32(__t_tag_84.IntVal) == 2859257932)
							}
							__t86 = __t_and_85
						}
					end_branch_86:
						__t_and_87 = __t86
					}
					__t_and_88 = __t_and_87
				}
				__t_and_89 = Call_Main___gopurs_localrec_6((v_33).V1, (v1_34).V1, __t_and_88)
			}
			__t_and_90 = __t_and_89
		}
		return __t_and_90
	}
}

func Call_Main___gopurs_localrec_8(v_51 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_52 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_53 bool) bool {
	{
		if (v2_53) != (true) {
			return false
		}
	}
	{
		if v_51 == nil {
			return (v1_52 == nil) && (v2_53)
		}
	}
	{
		var __t_and_146 bool = false
		if v_51 != nil {
			var __t_and_145 bool = false
			if v1_52 != nil {
				var __t_and_144 bool = false
				if v2_53 {
					var __t_and_143 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_52).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_51).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_52).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_51).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t142 bool
						{
							var __t_tag_135 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_52).V0.UnsafePtr).V1
							_ = __t_tag_135
							if uint32(__t_tag_135.IntVal) == 2187435972 {
								var __t_tag_136 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_51).V0.UnsafePtr).V1
								_ = __t_tag_136
								__t142 = (uint32(__t_tag_136.IntVal) == 2187435972)
								goto end_branch_142
							}
						}
						{
							var __t_tag_137 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_52).V0.UnsafePtr).V1
							_ = __t_tag_137
							if uint32(__t_tag_137.IntVal) == 277954537 {
								var __t_tag_138 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_51).V0.UnsafePtr).V1
								_ = __t_tag_138
								__t142 = (uint32(__t_tag_138.IntVal) == 277954537)
								goto end_branch_142
							}
						}
						{
							var __t_tag_139 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_52).V0.UnsafePtr).V1
							_ = __t_tag_139
							var __t_and_141 bool = false
							if uint32(__t_tag_139.IntVal) == 2859257932 {
								var __t_tag_140 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_51).V0.UnsafePtr).V1
								_ = __t_tag_140
								__t_and_141 = (uint32(__t_tag_140.IntVal) == 2859257932)
							}
							__t142 = __t_and_141
						}
					end_branch_142:
						__t_and_143 = __t142
					}
					__t_and_144 = __t_and_143
				}
				__t_and_145 = Call_Main___gopurs_localrec_8((v_51).V1, (v1_52).V1, __t_and_144)
			}
			__t_and_146 = __t_and_145
		}
		return __t_and_146
	}
}

func Call_Main___gopurs_localrec_10(v_69 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_70 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_71 bool) bool {
	{
		if (v2_71) != (true) {
			return false
		}
	}
	{
		if v_69 == nil {
			return (v1_70 == nil) && (v2_71)
		}
	}
	{
		var __t_and_205 bool = false
		if v_69 != nil {
			var __t_and_204 bool = false
			if v1_70 != nil {
				var __t_and_203 bool = false
				if v2_71 {
					var __t_and_202 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_70).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_69).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_70).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_69).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t201 bool
						{
							var __t_tag_194 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_70).V0.UnsafePtr).V1
							_ = __t_tag_194
							if uint32(__t_tag_194.IntVal) == 2187435972 {
								var __t_tag_195 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_69).V0.UnsafePtr).V1
								_ = __t_tag_195
								__t201 = (uint32(__t_tag_195.IntVal) == 2187435972)
								goto end_branch_201
							}
						}
						{
							var __t_tag_196 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_70).V0.UnsafePtr).V1
							_ = __t_tag_196
							if uint32(__t_tag_196.IntVal) == 277954537 {
								var __t_tag_197 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_69).V0.UnsafePtr).V1
								_ = __t_tag_197
								__t201 = (uint32(__t_tag_197.IntVal) == 277954537)
								goto end_branch_201
							}
						}
						{
							var __t_tag_198 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v1_70).V0.UnsafePtr).V1
							_ = __t_tag_198
							var __t_and_200 bool = false
							if uint32(__t_tag_198.IntVal) == 2859257932 {
								var __t_tag_199 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((v_69).V0.UnsafePtr).V1
								_ = __t_tag_199
								__t_and_200 = (uint32(__t_tag_199.IntVal) == 2859257932)
							}
							__t201 = __t_and_200
						}
					end_branch_201:
						__t_and_202 = __t201
					}
					__t_and_203 = __t_and_202
				}
				__t_and_204 = Call_Main___gopurs_localrec_10((v_69).V1, (v1_70).V1, __t_and_203)
			}
			__t_and_205 = __t_and_204
		}
		return __t_and_205
	}
}

var cache___gopurs_record_keys_Main_11 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("byteOffset", "cell", "label", "rowIndex")

func Get___gopurs_record_keys_Main_11() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_11
}

var cache___gopurs_record_keys_Main_12 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("byteOffset", "rowIndex")

func Get___gopurs_record_keys_Main_12() *gopurs_runtime.RecordKeys2 {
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_12() || (recordProjection_keys != nil && recordProjection_keys.K0 == "byteOffset" && recordProjection_keys.K1 == "rowIndex") {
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
		if recordProjection_data.RecordKeys4 == Get___gopurs_record_keys_Main_11() || (recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "byteOffset" && recordProjection_data.RecordKeys4.K1 == "cell" && recordProjection_data.RecordKeys4.K2 == "label" && recordProjection_data.RecordKeys4.K3 == "rowIndex") {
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
