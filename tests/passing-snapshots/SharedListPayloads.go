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
		originalRef_3_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})}))})
		_ = originalRef_3_3
		callbackRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_shift(), gopurs_runtime.Int(int64(10))))
		refRd_st_6 := gopurs_runtime.AsEffectRef(callbackRef_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		callback_5_5 := refRd_val_6
		changed_6_7 := Call_Worker_invoke__19185737(callback_5_5, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})}))
		__local_var_7_8 := Call_Worker_summarize(changed_6_7)
		message_8_9 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("15:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_7_8))
		result_9_10 := (__local_var_7_8) == ("15:2:B;-4:7:M;9:-3:E;")
		_ = result_9_10
		__local_var_10_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_9))
		_ = __local_var_10_11
		var __t14 gopurs_runtime.Value
		if (result_9_10) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_10_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_unused21_11_13 := __t14
		_ = _unused21_11_13
		__ffi_effect_arg_16 := message_8_9
		__ffi_effect_arg_17 := result_9_10
		_unused36_11_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		_ = _unused36_11_12
		__local_var_12_18 := Call_Worker_summarize((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})}))
		message_13_19 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("5:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_12_18))
		result_14_20 := (__local_var_12_18) == ("5:2:B;-4:7:M;9:-3:E;")
		_ = result_14_20
		__local_var_15_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_19))
		_ = __local_var_15_21
		var __t24 gopurs_runtime.Value
		if (result_14_20) != (true) {
			__t24 = gopurs_runtime.Apply(__local_var_15_21, gopurs_runtime.Value{})
		} else {
			__t24 = Get_Data_Unit_unit()
		}
		_unused21_16_23 := __t24
		_ = _unused21_16_23
		__ffi_effect_arg_26 := message_13_19
		__ffi_effect_arg_27 := result_14_20
		_unused41_16_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		_ = _unused41_16_22
		__local_var_17_28 := Call_Worker_summarize(Call_Worker_invoke__813425978(callback_5_5, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)))
		message_18_29 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(""), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_17_28))
		result_19_30 := (__local_var_17_28) == ("")
		_ = result_19_30
		__local_var_20_31 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_29))
		_ = __local_var_20_31
		var __t34 gopurs_runtime.Value
		if (result_19_30) != (true) {
			__t34 = gopurs_runtime.Apply(__local_var_20_31, gopurs_runtime.Value{})
		} else {
			__t34 = Get_Data_Unit_unit()
		}
		_unused21_21_33 := __t34
		_ = _unused21_21_33
		__ffi_effect_arg_36 := message_18_29
		__ffi_effect_arg_37 := result_19_30
		_unused47_21_32 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_36, __ffi_effect_arg_37)
		_ = _unused47_21_32
		echoed_22_38 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(changed_6_7)})
		_ = echoed_22_38
		var __local_var_23_39 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_0())
		_ = __local_var_23_39
		var __local_var_24_40 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_1())
		_ = __local_var_24_40
		var __t42 string
		{
			if changed_6_7 == nil {
				__t42 = "Expected: Nil\x0aActual:   "
				goto end_branch_42
			}
		}
		__t42 = Call_Main___gopurs_cold_branch_0(__local_var_23_39, changed_6_7)
	end_branch_42:
		var __t43 string
		{
			if echoed_22_38.Type == 9 && echoed_22_38.IntVal == 1358893437 && echoed_22_38.UnsafePtr == nil {
				__t43 = "Nil"
				goto end_branch_43
			}
		}
		__t43 = Call_Main___gopurs_cold_branch_1(__local_var_24_40, echoed_22_38)
	end_branch_43:
		message_25_41 := gopurs_runtime.ConcatString(__t42, __t43)
		result_27_58 := Call_Main___gopurs_localrec_3(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](echoed_22_38), changed_6_7, true)
		_ = result_27_58
		__local_var_28_59 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_41))
		_ = __local_var_28_59
		var __t62 gopurs_runtime.Value
		if (result_27_58) != (true) {
			__t62 = gopurs_runtime.Apply(__local_var_28_59, gopurs_runtime.Value{})
		} else {
			__t62 = Get_Data_Unit_unit()
		}
		_unused21_29_61 := __t62
		_ = _unused21_29_61
		__ffi_effect_arg_64 := message_25_41
		__ffi_effect_arg_65 := result_27_58
		_unused54_29_60 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_64, __ffi_effect_arg_65)
		_ = _unused54_29_60
		__local_var_30_66 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
		_ = __local_var_30_66
		var __local_var_31_67 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_2())
		_ = __local_var_31_67
		var __t74 string
		{
			if __local_var_30_66.Type == 9 && __local_var_30_66.IntVal == 1358893437 && __local_var_30_66.UnsafePtr == nil {
				__t74 = "Expected: Nil\x0aActual:   Nil"
				goto end_branch_74
			}
		}
		{
			__t74 = gopurs_runtime.ConcatString3("Expected: Nil\x0aActual:   (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_69_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_30_66)
				_ = listMap_69_cur
				var listMap_69_head *Constructor_Data_List_Types_Cons[string]
				var listMap_69_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_69_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_69_sidx int
				listMap_69_scap := 64
				for ; listMap_69_cur != nil; listMap_69_cur = listMap_69_cur.V1 {
					listMap_69_x := listMap_69_cur.V0
					_ = listMap_69_x
					var __t73 string
					{
						var __t_tag_70 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_69_x.UnsafePtr).V1
						_ = __t_tag_70
						if uint32(__t_tag_70.IntVal) == 2187435972 {
							__t73 = "B"
							goto end_branch_73
						}
					}
					{
						var __t_tag_71 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_69_x.UnsafePtr).V1
						_ = __t_tag_71
						if uint32(__t_tag_71.IntVal) == 277954537 {
							__t73 = "M"
							goto end_branch_73
						}
					}
					{
						var __t_tag_72 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_69_x.UnsafePtr).V1
						_ = __t_tag_72
						if uint32(__t_tag_72.IntVal) == 2859257932 {
							__t73 = "E"
							goto end_branch_73
						}
					}
					{
						__t73 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_73:
					var listMap_69_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_69_sidx) < (len(listMap_69_slab)) {
						listMap_69_node = &listMap_69_slab[listMap_69_sidx]
						listMap_69_sidx++
					} else {
						listMap_69_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_69_scap)
						listMap_69_node = &listMap_69_slab[0]
						listMap_69_sidx = 1
						if listMap_69_scap < 4096 {
							listMap_69_scap <<= 1
						}
					}
					listMap_69_node.Rc = 1
					listMap_69_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(__local_var_31_67.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_69_x.UnsafePtr).V0).StrVal(), " ", __t73), ")")
					if listMap_69_tail == nil {
						listMap_69_head = listMap_69_node
						listMap_69_tail = listMap_69_node
					} else {
						listMap_69_tail.V1 = listMap_69_node
						listMap_69_tail = listMap_69_node
					}
				}
				return listMap_69_head
			}()), " : Nil)")
		}
	end_branch_74:
		message_32_68 := __t74
		result_34_89 := Call_Main___gopurs_localrec_5(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_30_66), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), true)
		_ = result_34_89
		__local_var_35_90 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_68))
		_ = __local_var_35_90
		var __t93 gopurs_runtime.Value
		if (result_34_89) != (true) {
			__t93 = gopurs_runtime.Apply(__local_var_35_90, gopurs_runtime.Value{})
		} else {
			__t93 = Get_Data_Unit_unit()
		}
		_unused21_36_92 := __t93
		_ = _unused21_36_92
		__ffi_effect_arg_95 := message_32_68
		__ffi_effect_arg_96 := result_34_89
		_unused62_36_91 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_95, __ffi_effect_arg_96)
		_ = _unused62_36_91
		mappedRef_37_97 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_mapStack(), gopurs_runtime.Func(func(_arg67_37 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg67_37.UnsafePtr).V0, "rowIndex", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg67_37.UnsafePtr).V0, "rowIndex").IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg67_37.UnsafePtr).V1}))}
		})))
		refRd_st_99 := gopurs_runtime.AsEffectRef(mappedRef_37_97)
		refRd_st_99.Mu.Lock()
		refRd_val_99 := refRd_st_99.Val
		refRd_st_99.Mu.Unlock()
		mapped_38_98 := refRd_val_99
		moved_39_100 := Call_Worker_invoke__19185737(mapped_38_98, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](echoed_22_38))
		__local_var_40_101 := Call_Worker_summarize(moved_39_100)
		message_41_102 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("15:3:B;-4:8:M;9:-2:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_40_101))
		result_42_103 := (__local_var_40_101) == ("15:3:B;-4:8:M;9:-2:E;")
		_ = result_42_103
		__local_var_43_104 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_102))
		_ = __local_var_43_104
		var __t107 gopurs_runtime.Value
		if (result_42_103) != (true) {
			__t107 = gopurs_runtime.Apply(__local_var_43_104, gopurs_runtime.Value{})
		} else {
			__t107 = Get_Data_Unit_unit()
		}
		_unused21_44_106 := __t107
		_ = _unused21_44_106
		__ffi_effect_arg_109 := message_41_102
		__ffi_effect_arg_110 := result_42_103
		_unused86_44_105 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_109, __ffi_effect_arg_110)
		_ = _unused86_44_105
		savedRef_45_111 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep__558011587(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(moved_39_100)}))
		refRd_st_113 := gopurs_runtime.AsEffectRef(savedRef_45_111)
		refRd_st_113.Mu.Lock()
		refRd_val_113 := refRd_st_113.Val
		refRd_st_113.Mu.Unlock()
		saved_46_112 := refRd_val_113
		__local_var_47_114 := gopurs_runtime.Apply(saved_46_112, Get_Data_Unit_unit())
		_ = __local_var_47_114
		var __local_var_48_115 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_3())
		_ = __local_var_48_115
		var __local_var_49_116 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_4())
		_ = __local_var_49_116
		var __t123 string
		{
			if moved_39_100 == nil {
				__t123 = "Expected: Nil\x0aActual:   "
				goto end_branch_123
			}
		}
		{
			__t123 = gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_118_cur := moved_39_100
				_ = listMap_118_cur
				var listMap_118_head *Constructor_Data_List_Types_Cons[string]
				var listMap_118_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_118_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_118_sidx int
				listMap_118_scap := 64
				for ; listMap_118_cur != nil; listMap_118_cur = listMap_118_cur.V1 {
					listMap_118_x := listMap_118_cur.V0
					_ = listMap_118_x
					var __t122 string
					{
						var __t_tag_119 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_118_x.UnsafePtr).V1
						_ = __t_tag_119
						if uint32(__t_tag_119.IntVal) == 2187435972 {
							__t122 = "B"
							goto end_branch_122
						}
					}
					{
						var __t_tag_120 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_118_x.UnsafePtr).V1
						_ = __t_tag_120
						if uint32(__t_tag_120.IntVal) == 277954537 {
							__t122 = "M"
							goto end_branch_122
						}
					}
					{
						var __t_tag_121 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_118_x.UnsafePtr).V1
						_ = __t_tag_121
						if uint32(__t_tag_121.IntVal) == 2859257932 {
							__t122 = "E"
							goto end_branch_122
						}
					}
					{
						__t122 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_122:
					var listMap_118_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_118_sidx) < (len(listMap_118_slab)) {
						listMap_118_node = &listMap_118_slab[listMap_118_sidx]
						listMap_118_sidx++
					} else {
						listMap_118_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_118_scap)
						listMap_118_node = &listMap_118_slab[0]
						listMap_118_sidx = 1
						if listMap_118_scap < 4096 {
							listMap_118_scap <<= 1
						}
					}
					listMap_118_node.Rc = 1
					listMap_118_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(__local_var_48_115.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_118_x.UnsafePtr).V0).StrVal(), " ", __t122), ")")
					if listMap_118_tail == nil {
						listMap_118_head = listMap_118_node
						listMap_118_tail = listMap_118_node
					} else {
						listMap_118_tail.V1 = listMap_118_node
						listMap_118_tail = listMap_118_node
					}
				}
				return listMap_118_head
			}()), " : Nil)\x0aActual:   ")
		}
	end_branch_123:
		var __t129 string
		{
			if __local_var_47_114.Type == 9 && __local_var_47_114.IntVal == 1358893437 && __local_var_47_114.UnsafePtr == nil {
				__t129 = "Nil"
				goto end_branch_129
			}
		}
		{
			__t129 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_124_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_47_114)
				_ = listMap_124_cur
				var listMap_124_head *Constructor_Data_List_Types_Cons[string]
				var listMap_124_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_124_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_124_sidx int
				listMap_124_scap := 64
				for ; listMap_124_cur != nil; listMap_124_cur = listMap_124_cur.V1 {
					listMap_124_x := listMap_124_cur.V0
					_ = listMap_124_x
					var __t128 string
					{
						var __t_tag_125 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_124_x.UnsafePtr).V1
						_ = __t_tag_125
						if uint32(__t_tag_125.IntVal) == 2187435972 {
							__t128 = "B"
							goto end_branch_128
						}
					}
					{
						var __t_tag_126 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_124_x.UnsafePtr).V1
						_ = __t_tag_126
						if uint32(__t_tag_126.IntVal) == 277954537 {
							__t128 = "M"
							goto end_branch_128
						}
					}
					{
						var __t_tag_127 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_124_x.UnsafePtr).V1
						_ = __t_tag_127
						if uint32(__t_tag_127.IntVal) == 2859257932 {
							__t128 = "E"
							goto end_branch_128
						}
					}
					{
						__t128 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_128:
					var listMap_124_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_124_sidx) < (len(listMap_124_slab)) {
						listMap_124_node = &listMap_124_slab[listMap_124_sidx]
						listMap_124_sidx++
					} else {
						listMap_124_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_124_scap)
						listMap_124_node = &listMap_124_slab[0]
						listMap_124_sidx = 1
						if listMap_124_scap < 4096 {
							listMap_124_scap <<= 1
						}
					}
					listMap_124_node.Rc = 1
					listMap_124_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(__local_var_49_116.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_124_x.UnsafePtr).V0).StrVal(), " ", __t128), ")")
					if listMap_124_tail == nil {
						listMap_124_head = listMap_124_node
						listMap_124_tail = listMap_124_node
					} else {
						listMap_124_tail.V1 = listMap_124_node
						listMap_124_tail = listMap_124_node
					}
				}
				return listMap_124_head
			}()), " : Nil)")
		}
	end_branch_129:
		message_50_117 := gopurs_runtime.ConcatString(__t123, __t129)
		result_52_144 := Call_Main___gopurs_localrec_7(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_47_114), moved_39_100, true)
		_ = result_52_144
		__local_var_53_145 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_117))
		_ = __local_var_53_145
		var __t148 gopurs_runtime.Value
		if (result_52_144) != (true) {
			__t148 = gopurs_runtime.Apply(__local_var_53_145, gopurs_runtime.Value{})
		} else {
			__t148 = Get_Data_Unit_unit()
		}
		_unused21_54_147 := __t148
		_ = _unused21_54_147
		__ffi_effect_arg_150 := message_50_117
		__ffi_effect_arg_151 := result_52_144
		_unused100_54_146 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_150, __ffi_effect_arg_151)
		_ = _unused100_54_146
		__local_var_55_152 := Call_Worker_summarize(Call_Worker_prepend(GRec_Main_3586402829{int64(-8), int64(12)}, uint32(2859257932), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})))
		message_56_153 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("-8:12:E;5:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_55_152))
		result_57_154 := (__local_var_55_152) == ("-8:12:E;5:2:B;-4:7:M;9:-3:E;")
		_ = result_57_154
		__local_var_58_155 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_153))
		_ = __local_var_58_155
		var __t158 gopurs_runtime.Value
		if (result_57_154) != (true) {
			__t158 = gopurs_runtime.Apply(__local_var_58_155, gopurs_runtime.Value{})
		} else {
			__t158 = Get_Data_Unit_unit()
		}
		_unused21_59_157 := __t158
		_ = _unused21_59_157
		__ffi_effect_arg_160 := message_56_153
		__ffi_effect_arg_161 := result_57_154
		_unused107_59_156 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_160, __ffi_effect_arg_161)
		_ = _unused107_59_156
		__local_var_60_162 := Call_Worker_summarize(Call_Worker_prepend(GRec_Main_3586402829{int64(0), int64(0)}, uint32(277954537), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})))
		message_61_163 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("0:0:M;5:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_60_162))
		result_62_164 := (__local_var_60_162) == ("0:0:M;5:2:B;-4:7:M;9:-3:E;")
		_ = result_62_164
		__local_var_63_165 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_163))
		_ = __local_var_63_165
		var __t168 gopurs_runtime.Value
		if (result_62_164) != (true) {
			__t168 = gopurs_runtime.Apply(__local_var_63_165, gopurs_runtime.Value{})
		} else {
			__t168 = Get_Data_Unit_unit()
		}
		_unused21_64_167 := __t168
		_ = _unused21_64_167
		__ffi_effect_arg_170 := message_61_163
		__ffi_effect_arg_171 := result_62_164
		_unused112_64_166 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_170, __ffi_effect_arg_171)
		_ = _unused112_64_166
		refRd_st_173 := gopurs_runtime.AsEffectRef(originalRef_3_3)
		refRd_st_173.Mu.Lock()
		refRd_val_173 := refRd_st_173.Val
		refRd_st_173.Mu.Unlock()
		preserved_65_172 := refRd_val_173
		_ = preserved_65_172
		var __local_var_66_174 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_5())
		_ = __local_var_66_174
		var __local_var_67_175 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_6())
		_ = __local_var_67_175
		var __t187 string
		{
			if preserved_65_172.Type == 9 && preserved_65_172.IntVal == 1358893437 && preserved_65_172.UnsafePtr == nil {
				__t187 = "Nil"
				goto end_branch_187
			}
		}
		{
			__t187 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_182_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_65_172)
				_ = listMap_182_cur
				var listMap_182_head *Constructor_Data_List_Types_Cons[string]
				var listMap_182_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_182_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_182_sidx int
				listMap_182_scap := 64
				for ; listMap_182_cur != nil; listMap_182_cur = listMap_182_cur.V1 {
					listMap_182_x := listMap_182_cur.V0
					_ = listMap_182_x
					var __t186 string
					{
						var __t_tag_183 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_182_x.UnsafePtr).V1
						_ = __t_tag_183
						if uint32(__t_tag_183.IntVal) == 2187435972 {
							__t186 = "B"
							goto end_branch_186
						}
					}
					{
						var __t_tag_184 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_182_x.UnsafePtr).V1
						_ = __t_tag_184
						if uint32(__t_tag_184.IntVal) == 277954537 {
							__t186 = "M"
							goto end_branch_186
						}
					}
					{
						var __t_tag_185 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_182_x.UnsafePtr).V1
						_ = __t_tag_185
						if uint32(__t_tag_185.IntVal) == 2859257932 {
							__t186 = "E"
							goto end_branch_186
						}
					}
					{
						__t186 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_186:
					var listMap_182_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_182_sidx) < (len(listMap_182_slab)) {
						listMap_182_node = &listMap_182_slab[listMap_182_sidx]
						listMap_182_sidx++
					} else {
						listMap_182_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_182_scap)
						listMap_182_node = &listMap_182_slab[0]
						listMap_182_sidx = 1
						if listMap_182_scap < 4096 {
							listMap_182_scap <<= 1
						}
					}
					listMap_182_node.Rc = 1
					listMap_182_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(__local_var_67_175.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_182_x.UnsafePtr).V0).StrVal(), " ", __t186), ")")
					if listMap_182_tail == nil {
						listMap_182_head = listMap_182_node
						listMap_182_tail = listMap_182_node
					} else {
						listMap_182_tail.V1 = listMap_182_node
						listMap_182_tail = listMap_182_node
					}
				}
				return listMap_182_head
			}()), " : Nil)")
		}
	end_branch_187:
		message_68_176 := gopurs_runtime.ConcatString4("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
			listMap_177_cur := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})
			_ = listMap_177_cur
			var listMap_177_head *Constructor_Data_List_Types_Cons[string]
			var listMap_177_tail *Constructor_Data_List_Types_Cons[string]
			var listMap_177_slab []Constructor_Data_List_Types_Cons[string]
			var listMap_177_sidx int
			listMap_177_scap := 64
			for ; listMap_177_cur != nil; listMap_177_cur = listMap_177_cur.V1 {
				listMap_177_x := listMap_177_cur.V0
				_ = listMap_177_x
				var __t181 string
				{
					var __t_tag_178 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_177_x.UnsafePtr).V1
					_ = __t_tag_178
					if uint32(__t_tag_178.IntVal) == 2187435972 {
						__t181 = "B"
						goto end_branch_181
					}
				}
				{
					var __t_tag_179 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_177_x.UnsafePtr).V1
					_ = __t_tag_179
					if uint32(__t_tag_179.IntVal) == 277954537 {
						__t181 = "M"
						goto end_branch_181
					}
				}
				{
					var __t_tag_180 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_177_x.UnsafePtr).V1
					_ = __t_tag_180
					if uint32(__t_tag_180.IntVal) == 2859257932 {
						__t181 = "E"
						goto end_branch_181
					}
				}
				{
					__t181 = gopurs_runtime.Fail[string]("Failed pattern match")
				}
			end_branch_181:
				var listMap_177_node *Constructor_Data_List_Types_Cons[string]
				if (listMap_177_sidx) < (len(listMap_177_slab)) {
					listMap_177_node = &listMap_177_slab[listMap_177_sidx]
					listMap_177_sidx++
				} else {
					listMap_177_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_177_scap)
					listMap_177_node = &listMap_177_slab[0]
					listMap_177_sidx = 1
					if listMap_177_scap < 4096 {
						listMap_177_scap <<= 1
					}
				}
				listMap_177_node.Rc = 1
				listMap_177_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(__local_var_66_174.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_177_x.UnsafePtr).V0).StrVal(), " ", __t181), ")")
				if listMap_177_tail == nil {
					listMap_177_head = listMap_177_node
					listMap_177_tail = listMap_177_node
				} else {
					listMap_177_tail.V1 = listMap_177_node
					listMap_177_tail = listMap_177_node
				}
			}
			return listMap_177_head
		}()), " : Nil)\x0aActual:   ", __t187)
		result_70_202 := Call_Main___gopurs_localrec_9(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_65_172), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})}), true)
		_ = result_70_202
		__local_var_71_203 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_68_176))
		_ = __local_var_71_203
		var __t206 gopurs_runtime.Value
		if (result_70_202) != (true) {
			__t206 = gopurs_runtime.Apply(__local_var_71_203, gopurs_runtime.Value{})
		} else {
			__t206 = Get_Data_Unit_unit()
		}
		_unused21_72_205 := __t206
		_ = _unused21_72_205
		__ffi_effect_arg_208 := message_68_176
		__ffi_effect_arg_209 := result_70_202
		_unused121_72_204 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_208, __ffi_effect_arg_209)
		_ = _unused121_72_204
		cell_73_210 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		widerRef_74_211 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, BoxRec_Main_374725042(GRec_Main_374725042{int64(4), cell_73_210, "retained", int64(8)}), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, BoxRec_Main_374725042(GRec_Main_374725042{int64(4), cell_73_210, "retained", int64(8)}), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, Rebox_Main_2561692500_849153993((*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_byteOffset int64
			P_cell       gopurs_runtime.Value
			P_label      string
			P_rowIndex   int64
		}, uint32]])(nil))})}))})
		refRd_st_213 := gopurs_runtime.AsEffectRef(widerRef_74_211)
		refRd_st_213.Mu.Lock()
		refRd_val_213 := refRd_st_213.Val
		refRd_st_213.Mu.Unlock()
		wider_75_212 := refRd_val_213
		genericRef_76_214 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(x_76 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_76
		}))
		refRd_st_216 := gopurs_runtime.AsEffectRef(genericRef_76_214)
		refRd_st_216.Mu.Lock()
		refRd_val_216 := refRd_st_216.Val
		refRd_st_216.Mu.Unlock()
		generic_77_215 := refRd_val_216
		roundtrip_78_217 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_2561692500_849153993(Call_Worker_invoke__1103497609(generic_77_215, Rebox_Main_849153993_2561692500(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](wider_75_212)))))})
		_ = roundtrip_78_217
		var __t259 gopurs_runtime.Value
		{
			var __t_and_222 bool = false
			if roundtrip_78_217.Type == 9 && roundtrip_78_217.IntVal == 1358893437 && roundtrip_78_217.UnsafePtr != nil {
				var __t_tag_219 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_78_217.UnsafePtr).V1
				_ = __t_tag_219
				var __t_and_221 bool = false
				if __t_tag_219 != nil {
					var __t_tag_220 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_78_217.UnsafePtr).V1).V1
					_ = __t_tag_220
					__t_and_221 = (__t_tag_220 == nil)
				}
				__t_and_222 = __t_and_221
			}
			if __t_and_222 {
				refWr_st_224 := gopurs_runtime.AsEffectRef(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_10()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "cell")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_78_217.UnsafePtr).V0.UnsafePtr).V0))
				refWr_st_224.Mu.Lock()
				refWr_st_224.Val = gopurs_runtime.Int(int64(19))
				refWr_st_224.Mu.Unlock()
				refRd_st_226 := gopurs_runtime.AsEffectRef(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_10()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "cell")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_78_217.UnsafePtr).V1).V0.UnsafePtr).V0))
				refRd_st_226.Mu.Lock()
				refRd_val_226 := refRd_st_226.Val
				refRd_st_226.Mu.Unlock()
				observed_80_225 := refRd_val_226
				message_81_227 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(19)), "\x0aActual:   ", Data_Show_ShowIntImpl(observed_80_225.IntVal))
				result_82_228 := (observed_80_225.IntVal) == (int64(19))
				_ = result_82_228
				__local_var_83_229 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_81_227))
				_ = __local_var_83_229
				var __t232 gopurs_runtime.Value
				if (result_82_228) != (true) {
					__t232 = gopurs_runtime.Apply(__local_var_83_229, gopurs_runtime.Value{})
				} else {
					__t232 = Get_Data_Unit_unit()
				}
				_unused21_84_231 := __t232
				_ = _unused21_84_231
				__ffi_effect_arg_234 := message_81_227
				__ffi_effect_arg_235 := result_82_228
				_unused184_84_230 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_234, __ffi_effect_arg_235)
				_ = _unused184_84_230
				message_85_236 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("retained"), "\x0aActual:   ", Data_Show_ShowStringImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_10()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "label")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_78_217.UnsafePtr).V0.UnsafePtr).V0).StrVal()))
				result_86_237 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_10()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "label")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_78_217.UnsafePtr).V0.UnsafePtr).V0).StrVal()) == ("retained")
				_ = result_86_237
				__local_var_87_238 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_85_236))
				_ = __local_var_87_238
				var __t241 gopurs_runtime.Value
				if (result_86_237) != (true) {
					__t241 = gopurs_runtime.Apply(__local_var_87_238, gopurs_runtime.Value{})
				} else {
					__t241 = Get_Data_Unit_unit()
				}
				_unused21_88_240 := __t241
				_ = _unused21_88_240
				__ffi_effect_arg_243 := message_85_236
				__ffi_effect_arg_244 := result_86_237
				_unused191_88_239 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_243, __ffi_effect_arg_244)
				_ = _unused191_88_239
				__local_var_89_245 := Call_Main_coordinateSum(UnboxRec_Main_3586402829((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_78_217.UnsafePtr).V1).V0.UnsafePtr).V0))
				message_90_246 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(12)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_89_245))
				result_91_247 := (__local_var_89_245) == (int64(12))
				_ = result_91_247
				__local_var_92_248 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_90_246))
				_ = __local_var_92_248
				var __t250 gopurs_runtime.Value
				if (result_91_247) != (true) {
					__t250 = gopurs_runtime.Apply(__local_var_92_248, gopurs_runtime.Value{})
				} else {
					__t250 = Get_Data_Unit_unit()
				}
				_unused21_93_249 := __t250
				_ = _unused21_93_249
				__ffi_effect_arg_252 := message_90_246
				__ffi_effect_arg_253 := result_91_247
				__t259 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_252, __ffi_effect_arg_253)
				goto end_branch_259
			}
		}
		{
			__ffi_effect_arg_255 := "Expected: true\x0aActual:   false"
			_ = Effect_Console_Error_runEffectWorker(__ffi_effect_arg_255)
			__ffi_effect_arg_257 := "Expected: true\x0aActual:   false"
			__ffi_effect_arg_258 := false
			__t259 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_257, __ffi_effect_arg_258)
		}
	end_branch_259:
		_unused195_79_218 := __t259
		_ = _unused195_79_218
		refRd_st_261 := gopurs_runtime.AsEffectRef(cell_73_210)
		refRd_st_261.Mu.Lock()
		refRd_val_261 := refRd_st_261.Val
		refRd_st_261.Mu.Unlock()
		originalCell_80_260 := refRd_val_261
		message_81_262 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(19)), "\x0aActual:   ", Data_Show_ShowIntImpl(originalCell_80_260.IntVal))
		result_82_263 := (originalCell_80_260.IntVal) == (int64(19))
		_ = result_82_263
		__local_var_83_264 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_81_262))
		_ = __local_var_83_264
		var __t267 gopurs_runtime.Value
		if (result_82_263) != (true) {
			__t267 = gopurs_runtime.Apply(__local_var_83_264, gopurs_runtime.Value{})
		} else {
			__t267 = Get_Data_Unit_unit()
		}
		_unused21_84_266 := __t267
		_ = _unused21_84_266
		__ffi_effect_arg_269 := message_81_262
		__ffi_effect_arg_270 := result_82_263
		_unused204_84_265 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_269, __ffi_effect_arg_270)
		_ = _unused204_84_265
		__ffi_effect_arg_272 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_272)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_6
}

func Call_Main_coordinateSum(row_0 GRec_Main_3586402829) int64 {
	return gopurs_runtime.IntAdd(row_0.P_byteOffset, row_0.P_rowIndex)
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 *Constructor_Data_Show_Show[gopurs_runtime.Value], cold_arg_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) string {
	return gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := cold_arg_1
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
			listMap_0_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(cold_arg_0.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_0_x.UnsafePtr).V0).StrVal(), " ", __t4), ")")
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
func Call_Main___gopurs_cold_branch_1(cold_arg_0 *Constructor_Data_Show_Show[gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value) string {
	return gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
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
			listMap_0_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(cold_arg_0.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_0_x.UnsafePtr).V0).StrVal(), " ", __t4), ")")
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

func Call_Main___gopurs_localrec_3(_dollar_clause0_27 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_28 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_29 bool) bool {
	{
		if (_dollar_clause2_29) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_27 == nil {
			return (_dollar_clause1_28 == nil) && (_dollar_clause2_29)
		}
	}
	{
		var __t_and_56 bool = false
		if _dollar_clause0_27 != nil {
			var __t_and_55 bool = false
			if _dollar_clause1_28 != nil {
				var __t_and_54 bool = false
				if _dollar_clause2_29 {
					var __t_and_53 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_28).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_27).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_28).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_27).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t52 bool
						{
							var __t_tag_45 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_28).V0.UnsafePtr).V1
							_ = __t_tag_45
							if uint32(__t_tag_45.IntVal) == 2187435972 {
								var __t_tag_46 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_27).V0.UnsafePtr).V1
								_ = __t_tag_46
								__t52 = (uint32(__t_tag_46.IntVal) == 2187435972)
								goto end_branch_52
							}
						}
						{
							var __t_tag_47 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_28).V0.UnsafePtr).V1
							_ = __t_tag_47
							if uint32(__t_tag_47.IntVal) == 277954537 {
								var __t_tag_48 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_27).V0.UnsafePtr).V1
								_ = __t_tag_48
								__t52 = (uint32(__t_tag_48.IntVal) == 277954537)
								goto end_branch_52
							}
						}
						{
							var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_28).V0.UnsafePtr).V1
							_ = __t_tag_49
							var __t_and_51 bool = false
							if uint32(__t_tag_49.IntVal) == 2859257932 {
								var __t_tag_50 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_27).V0.UnsafePtr).V1
								_ = __t_tag_50
								__t_and_51 = (uint32(__t_tag_50.IntVal) == 2859257932)
							}
							__t52 = __t_and_51
						}
					end_branch_52:
						__t_and_53 = __t52
					}
					__t_and_54 = __t_and_53
				}
				__t_and_55 = Call_Main___gopurs_localrec_3((_dollar_clause0_27).V1, (_dollar_clause1_28).V1, __t_and_54)
			}
			__t_and_56 = __t_and_55
		}
		return __t_and_56
	}
}

func Call_Main___gopurs_localrec_5(_dollar_clause0_34 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_35 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_36 bool) bool {
	{
		if (_dollar_clause2_36) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_34 == nil {
			return (_dollar_clause1_35 == nil) && (_dollar_clause2_36)
		}
	}
	{
		var __t_and_87 bool = false
		if _dollar_clause0_34 != nil {
			var __t_and_86 bool = false
			if _dollar_clause1_35 != nil {
				var __t_and_85 bool = false
				if _dollar_clause2_36 {
					var __t_and_84 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_35).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_34).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_35).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_34).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t83 bool
						{
							var __t_tag_76 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_35).V0.UnsafePtr).V1
							_ = __t_tag_76
							if uint32(__t_tag_76.IntVal) == 2187435972 {
								var __t_tag_77 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_34).V0.UnsafePtr).V1
								_ = __t_tag_77
								__t83 = (uint32(__t_tag_77.IntVal) == 2187435972)
								goto end_branch_83
							}
						}
						{
							var __t_tag_78 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_35).V0.UnsafePtr).V1
							_ = __t_tag_78
							if uint32(__t_tag_78.IntVal) == 277954537 {
								var __t_tag_79 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_34).V0.UnsafePtr).V1
								_ = __t_tag_79
								__t83 = (uint32(__t_tag_79.IntVal) == 277954537)
								goto end_branch_83
							}
						}
						{
							var __t_tag_80 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_35).V0.UnsafePtr).V1
							_ = __t_tag_80
							var __t_and_82 bool = false
							if uint32(__t_tag_80.IntVal) == 2859257932 {
								var __t_tag_81 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_34).V0.UnsafePtr).V1
								_ = __t_tag_81
								__t_and_82 = (uint32(__t_tag_81.IntVal) == 2859257932)
							}
							__t83 = __t_and_82
						}
					end_branch_83:
						__t_and_84 = __t83
					}
					__t_and_85 = __t_and_84
				}
				__t_and_86 = Call_Main___gopurs_localrec_5((_dollar_clause0_34).V1, (_dollar_clause1_35).V1, __t_and_85)
			}
			__t_and_87 = __t_and_86
		}
		return __t_and_87
	}
}

func Call_Main___gopurs_localrec_7(_dollar_clause0_52 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_53 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_54 bool) bool {
	{
		if (_dollar_clause2_54) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_52 == nil {
			return (_dollar_clause1_53 == nil) && (_dollar_clause2_54)
		}
	}
	{
		var __t_and_142 bool = false
		if _dollar_clause0_52 != nil {
			var __t_and_141 bool = false
			if _dollar_clause1_53 != nil {
				var __t_and_140 bool = false
				if _dollar_clause2_54 {
					var __t_and_139 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_53).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_52).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_53).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_52).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t138 bool
						{
							var __t_tag_131 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_53).V0.UnsafePtr).V1
							_ = __t_tag_131
							if uint32(__t_tag_131.IntVal) == 2187435972 {
								var __t_tag_132 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_52).V0.UnsafePtr).V1
								_ = __t_tag_132
								__t138 = (uint32(__t_tag_132.IntVal) == 2187435972)
								goto end_branch_138
							}
						}
						{
							var __t_tag_133 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_53).V0.UnsafePtr).V1
							_ = __t_tag_133
							if uint32(__t_tag_133.IntVal) == 277954537 {
								var __t_tag_134 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_52).V0.UnsafePtr).V1
								_ = __t_tag_134
								__t138 = (uint32(__t_tag_134.IntVal) == 277954537)
								goto end_branch_138
							}
						}
						{
							var __t_tag_135 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_53).V0.UnsafePtr).V1
							_ = __t_tag_135
							var __t_and_137 bool = false
							if uint32(__t_tag_135.IntVal) == 2859257932 {
								var __t_tag_136 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_52).V0.UnsafePtr).V1
								_ = __t_tag_136
								__t_and_137 = (uint32(__t_tag_136.IntVal) == 2859257932)
							}
							__t138 = __t_and_137
						}
					end_branch_138:
						__t_and_139 = __t138
					}
					__t_and_140 = __t_and_139
				}
				__t_and_141 = Call_Main___gopurs_localrec_7((_dollar_clause0_52).V1, (_dollar_clause1_53).V1, __t_and_140)
			}
			__t_and_142 = __t_and_141
		}
		return __t_and_142
	}
}

func Call_Main___gopurs_localrec_9(_dollar_clause0_70 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_71 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_72 bool) bool {
	{
		if (_dollar_clause2_72) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_70 == nil {
			return (_dollar_clause1_71 == nil) && (_dollar_clause2_72)
		}
	}
	{
		var __t_and_200 bool = false
		if _dollar_clause0_70 != nil {
			var __t_and_199 bool = false
			if _dollar_clause1_71 != nil {
				var __t_and_198 bool = false
				if _dollar_clause2_72 {
					var __t_and_197 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_71).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_70).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_71).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_70).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t196 bool
						{
							var __t_tag_189 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_71).V0.UnsafePtr).V1
							_ = __t_tag_189
							if uint32(__t_tag_189.IntVal) == 2187435972 {
								var __t_tag_190 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_70).V0.UnsafePtr).V1
								_ = __t_tag_190
								__t196 = (uint32(__t_tag_190.IntVal) == 2187435972)
								goto end_branch_196
							}
						}
						{
							var __t_tag_191 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_71).V0.UnsafePtr).V1
							_ = __t_tag_191
							if uint32(__t_tag_191.IntVal) == 277954537 {
								var __t_tag_192 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_70).V0.UnsafePtr).V1
								_ = __t_tag_192
								__t196 = (uint32(__t_tag_192.IntVal) == 277954537)
								goto end_branch_196
							}
						}
						{
							var __t_tag_193 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_71).V0.UnsafePtr).V1
							_ = __t_tag_193
							var __t_and_195 bool = false
							if uint32(__t_tag_193.IntVal) == 2859257932 {
								var __t_tag_194 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_70).V0.UnsafePtr).V1
								_ = __t_tag_194
								__t_and_195 = (uint32(__t_tag_194.IntVal) == 2859257932)
							}
							__t196 = __t_and_195
						}
					end_branch_196:
						__t_and_197 = __t196
					}
					__t_and_198 = __t_and_197
				}
				__t_and_199 = Call_Main___gopurs_localrec_9((_dollar_clause0_70).V1, (_dollar_clause1_71).V1, __t_and_198)
			}
			__t_and_200 = __t_and_199
		}
		return __t_and_200
	}
}

var cache___gopurs_record_keys_Main_10 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("byteOffset", "cell", "label", "rowIndex")

func Get___gopurs_record_keys_Main_10() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_10
}

var cache___gopurs_record_keys_Main_11 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("byteOffset", "rowIndex")

func Get___gopurs_record_keys_Main_11() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_11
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
		_node.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_1197287544_138441832(_cur.V0))}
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

func Rebox_Main_849153993_2561692500(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]] {
	if in == nil {
		return nil
	}
	var _head, _tail *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
		P_byteOffset int64
		P_cell       gopurs_runtime.Value
		P_label      string
		P_rowIndex   int64
	}, uint32]]
	var _slab []Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
		P_byteOffset int64
		P_cell       gopurs_runtime.Value
		P_label      string
		P_rowIndex   int64
	}, uint32]]
	var _sidx int
	_scap := 64
	for _cur := in; _cur != nil; _cur = _cur.V1 {
		var _node *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_byteOffset int64
			P_cell       gopurs_runtime.Value
			P_label      string
			P_rowIndex   int64
		}, uint32]]
		if _sidx < len(_slab) {
			_node = &_slab[_sidx]
			_sidx++
		} else {
			_slab = make([]Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
				P_byteOffset int64
				P_cell       gopurs_runtime.Value
				P_label      string
				P_rowIndex   int64
			}, uint32]], _scap)
			_node = &_slab[0]
			_sidx = 1
			if _scap < 4096 {
				_scap <<= 1
			}
		}
		_node.V0 = Rebox_Main_138441832_1197287544(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_cur.V0))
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
		if recordProjection_data.RecordKeys4 == Get___gopurs_record_keys_Main_10() || (recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "byteOffset" && recordProjection_data.RecordKeys4.K1 == "cell" && recordProjection_data.RecordKeys4.K2 == "label" && recordProjection_data.RecordKeys4.K3 == "rowIndex") {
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
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_byteOffset), orig.P_cell, gopurs_runtime.Str(orig.P_label), gopurs_runtime.Int(orig.P_rowIndex))
}

func Get_Main_echoPayload() gopurs_runtime.Value {
	return _Gopurs_Main_EchoPayload
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("byteOffset", "rowIndex")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys4("byteOffset", "cell", "label", "rowIndex")
