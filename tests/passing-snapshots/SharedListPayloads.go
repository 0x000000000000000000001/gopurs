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

func Call_Main__dollar_dict_6___eq(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) bool {
	return Call_Main___gopurs_localrec_1(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_1), true)
}

var cache_Main__dollar_dict_6 gopurs_runtime.Value
var once_Main__dollar_dict_6 sync.Once

func Get_Main__dollar_dict_6() gopurs_runtime.Value {
	once_Main__dollar_dict_6.Do(func() {
		cache_Main__dollar_dict_6 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_6___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_6
}

var cache_Main__dollar_dict_11 gopurs_runtime.Value
var once_Main__dollar_dict_11 sync.Once

func Get_Main__dollar_dict_11() gopurs_runtime.Value {
	once_Main__dollar_dict_11.Do(func() {
		cache_Main__dollar_dict_11 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_0())
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3351995458_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(_dollar_clause0_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 1358893437 && _dollar_clause0_1.UnsafePtr == nil {
						__t1 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
						goto end_branch_1
					}
				}
				__t1 = Call_Main___gopurs_cold_branch_2(__local_var_0_0, _dollar_clause0_1)
			end_branch_1:
				return __t1
			})})))}
		}()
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
		original_3_3 := (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, seed_2_1, gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2187435972)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(-4)), gopurs_runtime.Int(int64(7))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(277954537)), UnsafePtr: nil}}))}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(int64(9)), gopurs_runtime.Int(int64(-3))), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(2859257932)), UnsafePtr: nil}}))}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})})
		originalRef_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(original_3_3)})
		_ = originalRef_4_4
		callbackRef_5_5 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_shift(), gopurs_runtime.Int(int64(10))))
		refRd_st_7 := gopurs_runtime.AsEffectRef(callbackRef_5_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		callback_6_6 := refRd_val_7
		changed_7_8 := Call_Worker_invoke__19185737(callback_6_6, original_3_3)
		__local_var_8_9 := Call_Worker_summarize(changed_7_8)
		message_9_10 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("15:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_8_9))
		result_10_11 := (__local_var_8_9) == ("15:2:B;-4:7:M;9:-3:E;")
		_ = result_10_11
		__local_var_11_12 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_10))
		_ = __local_var_11_12
		var __t15 gopurs_runtime.Value
		if (result_10_11) != (true) {
			__t15 = gopurs_runtime.Apply(__local_var_11_12, gopurs_runtime.Value{})
		} else {
			__t15 = Get_Data_Unit_unit()
		}
		_unused21_12_14 := __t15
		_ = _unused21_12_14
		__ffi_effect_arg_17 := message_9_10
		__ffi_effect_arg_18 := result_10_11
		_unused36_12_13 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_17, __ffi_effect_arg_18)
		_ = _unused36_12_13
		__local_var_13_19 := Call_Worker_summarize(original_3_3)
		message_14_20 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("5:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_13_19))
		result_15_21 := (__local_var_13_19) == ("5:2:B;-4:7:M;9:-3:E;")
		_ = result_15_21
		__local_var_16_22 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_20))
		_ = __local_var_16_22
		var __t25 gopurs_runtime.Value
		if (result_15_21) != (true) {
			__t25 = gopurs_runtime.Apply(__local_var_16_22, gopurs_runtime.Value{})
		} else {
			__t25 = Get_Data_Unit_unit()
		}
		_unused21_17_24 := __t25
		_ = _unused21_17_24
		__ffi_effect_arg_27 := message_14_20
		__ffi_effect_arg_28 := result_15_21
		_unused41_17_23 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_27, __ffi_effect_arg_28)
		_ = _unused41_17_23
		__local_var_18_29 := Call_Worker_summarize(Call_Worker_invoke__813425978(callback_6_6, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)))
		message_19_30 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(""), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_18_29))
		result_20_31 := (__local_var_18_29) == ("")
		_ = result_20_31
		__local_var_21_32 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_30))
		_ = __local_var_21_32
		var __t35 gopurs_runtime.Value
		if (result_20_31) != (true) {
			__t35 = gopurs_runtime.Apply(__local_var_21_32, gopurs_runtime.Value{})
		} else {
			__t35 = Get_Data_Unit_unit()
		}
		_unused21_22_34 := __t35
		_ = _unused21_22_34
		__ffi_effect_arg_37 := message_19_30
		__ffi_effect_arg_38 := result_20_31
		_unused47_22_33 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_37, __ffi_effect_arg_38)
		_ = _unused47_22_33
		echoed_23_39 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(changed_7_8)})
		_ = echoed_23_39
		var __local_var_24_40 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_1())
		_ = __local_var_24_40
		var __local_var_25_41 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_2())
		_ = __local_var_25_41
		var __t43 string
		{
			if changed_7_8 == nil {
				__t43 = "Expected: Nil\x0aActual:   "
				goto end_branch_43
			}
		}
		__t43 = Call_Main___gopurs_cold_branch_3(__local_var_24_40, changed_7_8)
	end_branch_43:
		var __t44 string
		{
			if echoed_23_39.Type == 9 && echoed_23_39.IntVal == 1358893437 && echoed_23_39.UnsafePtr == nil {
				__t44 = "Nil"
				goto end_branch_44
			}
		}
		__t44 = Call_Main___gopurs_cold_branch_4(__local_var_25_41, echoed_23_39)
	end_branch_44:
		message_26_42 := gopurs_runtime.ConcatString(__t43, __t44)
		__local_var_28_59 := Call_Main___gopurs_localrec_6(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](echoed_23_39), changed_7_8, true)
		_ = __local_var_28_59
		__local_var_29_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_26_42))
		_ = __local_var_29_60
		var __t63 gopurs_runtime.Value
		if (__local_var_28_59) != (true) {
			__t63 = gopurs_runtime.Apply(__local_var_29_60, gopurs_runtime.Value{})
		} else {
			__t63 = Get_Data_Unit_unit()
		}
		_unused21_30_62 := __t63
		_ = _unused21_30_62
		__ffi_effect_arg_65 := message_26_42
		__ffi_effect_arg_66 := __local_var_28_59
		_unused54_30_61 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_65, __ffi_effect_arg_66)
		_ = _unused54_30_61
		__local_var_31_67 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
		_ = __local_var_31_67
		var __local_var_32_68 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_3())
		_ = __local_var_32_68
		var __t75 string
		{
			if __local_var_31_67.Type == 9 && __local_var_31_67.IntVal == 1358893437 && __local_var_31_67.UnsafePtr == nil {
				__t75 = "Expected: Nil\x0aActual:   Nil"
				goto end_branch_75
			}
		}
		{
			__t75 = gopurs_runtime.ConcatString3("Expected: Nil\x0aActual:   (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_70_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_31_67)
				_ = listMap_70_cur
				var listMap_70_head *Constructor_Data_List_Types_Cons[string]
				var listMap_70_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_70_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_70_sidx int
				listMap_70_scap := 64
				for ; listMap_70_cur != nil; listMap_70_cur = listMap_70_cur.V1 {
					listMap_70_x := listMap_70_cur.V0
					_ = listMap_70_x
					var __t74 string
					{
						var __t_tag_71 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_70_x.UnsafePtr).V1
						_ = __t_tag_71
						if uint32(__t_tag_71.IntVal) == 2187435972 {
							__t74 = "B"
							goto end_branch_74
						}
					}
					{
						var __t_tag_72 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_70_x.UnsafePtr).V1
						_ = __t_tag_72
						if uint32(__t_tag_72.IntVal) == 277954537 {
							__t74 = "M"
							goto end_branch_74
						}
					}
					{
						var __t_tag_73 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_70_x.UnsafePtr).V1
						_ = __t_tag_73
						if uint32(__t_tag_73.IntVal) == 2859257932 {
							__t74 = "E"
							goto end_branch_74
						}
					}
					{
						__t74 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_74:
					var listMap_70_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_70_sidx) < (len(listMap_70_slab)) {
						listMap_70_node = &listMap_70_slab[listMap_70_sidx]
						listMap_70_sidx++
					} else {
						listMap_70_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_70_scap)
						listMap_70_node = &listMap_70_slab[0]
						listMap_70_sidx = 1
						if listMap_70_scap < 4096 {
							listMap_70_scap <<= 1
						}
					}
					listMap_70_node.Rc = 1
					listMap_70_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(__local_var_32_68.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_70_x.UnsafePtr).V0).StrVal(), " ", __t74), ")")
					if listMap_70_tail == nil {
						listMap_70_head = listMap_70_node
						listMap_70_tail = listMap_70_node
					} else {
						listMap_70_tail.V1 = listMap_70_node
						listMap_70_tail = listMap_70_node
					}
				}
				return listMap_70_head
			}()), " : Nil)")
		}
	end_branch_75:
		message_33_69 := __t75
		__local_var_35_90 := Call_Main___gopurs_localrec_8(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_31_67), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), true)
		_ = __local_var_35_90
		__local_var_36_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_69))
		_ = __local_var_36_91
		var __t94 gopurs_runtime.Value
		if (__local_var_35_90) != (true) {
			__t94 = gopurs_runtime.Apply(__local_var_36_91, gopurs_runtime.Value{})
		} else {
			__t94 = Get_Data_Unit_unit()
		}
		_unused21_37_93 := __t94
		_ = _unused21_37_93
		__ffi_effect_arg_96 := message_33_69
		__ffi_effect_arg_97 := __local_var_35_90
		_unused62_37_92 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_96, __ffi_effect_arg_97)
		_ = _unused62_37_92
		mappedRef_38_98 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_mapStack(), gopurs_runtime.Func(func(_arg67_38 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordUpdate1((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg67_38.UnsafePtr).V0, "rowIndex", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg67_38.UnsafePtr).V0, "rowIndex").IntVal, int64(1)))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg67_38.UnsafePtr).V1}))}
		})))
		refRd_st_100 := gopurs_runtime.AsEffectRef(mappedRef_38_98)
		refRd_st_100.Mu.Lock()
		refRd_val_100 := refRd_st_100.Val
		refRd_st_100.Mu.Unlock()
		mapped_39_99 := refRd_val_100
		moved_40_101 := Call_Worker_invoke__19185737(mapped_39_99, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](echoed_23_39))
		__local_var_41_102 := Call_Worker_summarize(moved_40_101)
		message_42_103 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("15:3:B;-4:8:M;9:-2:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_41_102))
		result_43_104 := (__local_var_41_102) == ("15:3:B;-4:8:M;9:-2:E;")
		_ = result_43_104
		__local_var_44_105 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_103))
		_ = __local_var_44_105
		var __t108 gopurs_runtime.Value
		if (result_43_104) != (true) {
			__t108 = gopurs_runtime.Apply(__local_var_44_105, gopurs_runtime.Value{})
		} else {
			__t108 = Get_Data_Unit_unit()
		}
		_unused21_45_107 := __t108
		_ = _unused21_45_107
		__ffi_effect_arg_110 := message_42_103
		__ffi_effect_arg_111 := result_43_104
		_unused86_45_106 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_110, __ffi_effect_arg_111)
		_ = _unused86_45_106
		savedRef_46_112 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Worker_keep__558011587(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(moved_40_101)}))
		refRd_st_114 := gopurs_runtime.AsEffectRef(savedRef_46_112)
		refRd_st_114.Mu.Lock()
		refRd_val_114 := refRd_st_114.Val
		refRd_st_114.Mu.Unlock()
		saved_47_113 := refRd_val_114
		__local_var_48_115 := gopurs_runtime.Apply(saved_47_113, Get_Data_Unit_unit())
		_ = __local_var_48_115
		var __local_var_49_116 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_4())
		_ = __local_var_49_116
		var __local_var_50_117 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_5())
		_ = __local_var_50_117
		var __t124 string
		{
			if moved_40_101 == nil {
				__t124 = "Expected: Nil\x0aActual:   "
				goto end_branch_124
			}
		}
		{
			__t124 = gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_119_cur := moved_40_101
				_ = listMap_119_cur
				var listMap_119_head *Constructor_Data_List_Types_Cons[string]
				var listMap_119_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_119_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_119_sidx int
				listMap_119_scap := 64
				for ; listMap_119_cur != nil; listMap_119_cur = listMap_119_cur.V1 {
					listMap_119_x := listMap_119_cur.V0
					_ = listMap_119_x
					var __t123 string
					{
						var __t_tag_120 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_119_x.UnsafePtr).V1
						_ = __t_tag_120
						if uint32(__t_tag_120.IntVal) == 2187435972 {
							__t123 = "B"
							goto end_branch_123
						}
					}
					{
						var __t_tag_121 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_119_x.UnsafePtr).V1
						_ = __t_tag_121
						if uint32(__t_tag_121.IntVal) == 277954537 {
							__t123 = "M"
							goto end_branch_123
						}
					}
					{
						var __t_tag_122 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_119_x.UnsafePtr).V1
						_ = __t_tag_122
						if uint32(__t_tag_122.IntVal) == 2859257932 {
							__t123 = "E"
							goto end_branch_123
						}
					}
					{
						__t123 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_123:
					var listMap_119_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_119_sidx) < (len(listMap_119_slab)) {
						listMap_119_node = &listMap_119_slab[listMap_119_sidx]
						listMap_119_sidx++
					} else {
						listMap_119_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_119_scap)
						listMap_119_node = &listMap_119_slab[0]
						listMap_119_sidx = 1
						if listMap_119_scap < 4096 {
							listMap_119_scap <<= 1
						}
					}
					listMap_119_node.Rc = 1
					listMap_119_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(__local_var_49_116.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_119_x.UnsafePtr).V0).StrVal(), " ", __t123), ")")
					if listMap_119_tail == nil {
						listMap_119_head = listMap_119_node
						listMap_119_tail = listMap_119_node
					} else {
						listMap_119_tail.V1 = listMap_119_node
						listMap_119_tail = listMap_119_node
					}
				}
				return listMap_119_head
			}()), " : Nil)\x0aActual:   ")
		}
	end_branch_124:
		var __t130 string
		{
			if __local_var_48_115.Type == 9 && __local_var_48_115.IntVal == 1358893437 && __local_var_48_115.UnsafePtr == nil {
				__t130 = "Nil"
				goto end_branch_130
			}
		}
		{
			__t130 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_125_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_48_115)
				_ = listMap_125_cur
				var listMap_125_head *Constructor_Data_List_Types_Cons[string]
				var listMap_125_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_125_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_125_sidx int
				listMap_125_scap := 64
				for ; listMap_125_cur != nil; listMap_125_cur = listMap_125_cur.V1 {
					listMap_125_x := listMap_125_cur.V0
					_ = listMap_125_x
					var __t129 string
					{
						var __t_tag_126 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_125_x.UnsafePtr).V1
						_ = __t_tag_126
						if uint32(__t_tag_126.IntVal) == 2187435972 {
							__t129 = "B"
							goto end_branch_129
						}
					}
					{
						var __t_tag_127 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_125_x.UnsafePtr).V1
						_ = __t_tag_127
						if uint32(__t_tag_127.IntVal) == 277954537 {
							__t129 = "M"
							goto end_branch_129
						}
					}
					{
						var __t_tag_128 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_125_x.UnsafePtr).V1
						_ = __t_tag_128
						if uint32(__t_tag_128.IntVal) == 2859257932 {
							__t129 = "E"
							goto end_branch_129
						}
					}
					{
						__t129 = gopurs_runtime.Fail[string]("Failed pattern match")
					}
				end_branch_129:
					var listMap_125_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_125_sidx) < (len(listMap_125_slab)) {
						listMap_125_node = &listMap_125_slab[listMap_125_sidx]
						listMap_125_sidx++
					} else {
						listMap_125_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_125_scap)
						listMap_125_node = &listMap_125_slab[0]
						listMap_125_sidx = 1
						if listMap_125_scap < 4096 {
							listMap_125_scap <<= 1
						}
					}
					listMap_125_node.Rc = 1
					listMap_125_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(__local_var_50_117.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_125_x.UnsafePtr).V0).StrVal(), " ", __t129), ")")
					if listMap_125_tail == nil {
						listMap_125_head = listMap_125_node
						listMap_125_tail = listMap_125_node
					} else {
						listMap_125_tail.V1 = listMap_125_node
						listMap_125_tail = listMap_125_node
					}
				}
				return listMap_125_head
			}()), " : Nil)")
		}
	end_branch_130:
		message_51_118 := gopurs_runtime.ConcatString(__t124, __t130)
		__local_var_53_145 := Call_Main___gopurs_localrec_10(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_48_115), moved_40_101, true)
		_ = __local_var_53_145
		__local_var_54_146 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_118))
		_ = __local_var_54_146
		var __t149 gopurs_runtime.Value
		if (__local_var_53_145) != (true) {
			__t149 = gopurs_runtime.Apply(__local_var_54_146, gopurs_runtime.Value{})
		} else {
			__t149 = Get_Data_Unit_unit()
		}
		_unused21_55_148 := __t149
		_ = _unused21_55_148
		__ffi_effect_arg_151 := message_51_118
		__ffi_effect_arg_152 := __local_var_53_145
		_unused100_55_147 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_151, __ffi_effect_arg_152)
		_ = _unused100_55_147
		__local_var_56_153 := Call_Worker_summarize(Call_Worker_prepend(GRec_Main_3586402829{int64(-8), int64(12)}, uint32(2859257932), original_3_3))
		message_57_154 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("-8:12:E;5:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_56_153))
		result_58_155 := (__local_var_56_153) == ("-8:12:E;5:2:B;-4:7:M;9:-3:E;")
		_ = result_58_155
		__local_var_59_156 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_154))
		_ = __local_var_59_156
		var __t159 gopurs_runtime.Value
		if (result_58_155) != (true) {
			__t159 = gopurs_runtime.Apply(__local_var_59_156, gopurs_runtime.Value{})
		} else {
			__t159 = Get_Data_Unit_unit()
		}
		_unused21_60_158 := __t159
		_ = _unused21_60_158
		__ffi_effect_arg_161 := message_57_154
		__ffi_effect_arg_162 := result_58_155
		_unused107_60_157 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_161, __ffi_effect_arg_162)
		_ = _unused107_60_157
		__local_var_61_163 := Call_Worker_summarize(Call_Worker_prepend(GRec_Main_3586402829{int64(0), int64(0)}, uint32(277954537), original_3_3))
		message_62_164 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("0:0:M;5:2:B;-4:7:M;9:-3:E;"), "\x0aActual:   ", Data_Show_ShowStringImpl(__local_var_61_163))
		result_63_165 := (__local_var_61_163) == ("0:0:M;5:2:B;-4:7:M;9:-3:E;")
		_ = result_63_165
		__local_var_64_166 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_62_164))
		_ = __local_var_64_166
		var __t169 gopurs_runtime.Value
		if (result_63_165) != (true) {
			__t169 = gopurs_runtime.Apply(__local_var_64_166, gopurs_runtime.Value{})
		} else {
			__t169 = Get_Data_Unit_unit()
		}
		_unused21_65_168 := __t169
		_ = _unused21_65_168
		__ffi_effect_arg_171 := message_62_164
		__ffi_effect_arg_172 := result_63_165
		_unused112_65_167 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_171, __ffi_effect_arg_172)
		_ = _unused112_65_167
		refRd_st_174 := gopurs_runtime.AsEffectRef(originalRef_4_4)
		refRd_st_174.Mu.Lock()
		refRd_val_174 := refRd_st_174.Val
		refRd_st_174.Mu.Unlock()
		preserved_66_173 := refRd_val_174
		_ = preserved_66_173
		var __local_var_67_175 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_6())
		_ = __local_var_67_175
		var __local_var_68_176 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_7())
		_ = __local_var_68_176
		var __t188 string
		{
			if preserved_66_173.Type == 9 && preserved_66_173.IntVal == 1358893437 && preserved_66_173.UnsafePtr == nil {
				__t188 = "Nil"
				goto end_branch_188
			}
		}
		{
			__t188 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_183_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_66_173)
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
					listMap_183_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(__local_var_68_176.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_183_x.UnsafePtr).V0).StrVal(), " ", __t187), ")")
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
		message_69_177 := gopurs_runtime.ConcatString4("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
			listMap_178_cur := original_3_3
			_ = listMap_178_cur
			var listMap_178_head *Constructor_Data_List_Types_Cons[string]
			var listMap_178_tail *Constructor_Data_List_Types_Cons[string]
			var listMap_178_slab []Constructor_Data_List_Types_Cons[string]
			var listMap_178_sidx int
			listMap_178_scap := 64
			for ; listMap_178_cur != nil; listMap_178_cur = listMap_178_cur.V1 {
				listMap_178_x := listMap_178_cur.V0
				_ = listMap_178_x
				var __t182 string
				{
					var __t_tag_179 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_178_x.UnsafePtr).V1
					_ = __t_tag_179
					if uint32(__t_tag_179.IntVal) == 2187435972 {
						__t182 = "B"
						goto end_branch_182
					}
				}
				{
					var __t_tag_180 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_178_x.UnsafePtr).V1
					_ = __t_tag_180
					if uint32(__t_tag_180.IntVal) == 277954537 {
						__t182 = "M"
						goto end_branch_182
					}
				}
				{
					var __t_tag_181 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_178_x.UnsafePtr).V1
					_ = __t_tag_181
					if uint32(__t_tag_181.IntVal) == 2859257932 {
						__t182 = "E"
						goto end_branch_182
					}
				}
				{
					__t182 = gopurs_runtime.Fail[string]("Failed pattern match")
				}
			end_branch_182:
				var listMap_178_node *Constructor_Data_List_Types_Cons[string]
				if (listMap_178_sidx) < (len(listMap_178_slab)) {
					listMap_178_node = &listMap_178_slab[listMap_178_sidx]
					listMap_178_sidx++
				} else {
					listMap_178_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_178_scap)
					listMap_178_node = &listMap_178_slab[0]
					listMap_178_sidx = 1
					if listMap_178_scap < 4096 {
						listMap_178_scap <<= 1
					}
				}
				listMap_178_node.Rc = 1
				listMap_178_node.V0 = gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", gopurs_runtime.Apply(__local_var_67_175.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(listMap_178_x.UnsafePtr).V0).StrVal(), " ", __t182), ")")
				if listMap_178_tail == nil {
					listMap_178_head = listMap_178_node
					listMap_178_tail = listMap_178_node
				} else {
					listMap_178_tail.V1 = listMap_178_node
					listMap_178_tail = listMap_178_node
				}
			}
			return listMap_178_head
		}()), " : Nil)\x0aActual:   ", __t188)
		__local_var_71_203 := Call_Main___gopurs_localrec_12(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](preserved_66_173), original_3_3, true)
		_ = __local_var_71_203
		__local_var_72_204 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_69_177))
		_ = __local_var_72_204
		var __t207 gopurs_runtime.Value
		if (__local_var_71_203) != (true) {
			__t207 = gopurs_runtime.Apply(__local_var_72_204, gopurs_runtime.Value{})
		} else {
			__t207 = Get_Data_Unit_unit()
		}
		_unused21_73_206 := __t207
		_ = _unused21_73_206
		__ffi_effect_arg_209 := message_69_177
		__ffi_effect_arg_210 := __local_var_71_203
		_unused121_73_205 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_209, __ffi_effect_arg_210)
		_ = _unused121_73_205
		cell_74_211 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		shared_75_212 := GRec_Main_374725042{int64(4), cell_74_211, "retained", int64(8)}
		widerRef_76_213 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_2561692500_849153993((&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]]{1, (&Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]{1, shared_75_212, uint32(2187435972)}), (&Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]]{1, (&Constructor_Data_Tuple_Tuple[GRec_Main_374725042, uint32]{1, shared_75_212, uint32(2859257932)}), (*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_byteOffset int64
			P_cell       gopurs_runtime.Value
			P_label      string
			P_rowIndex   int64
		}, uint32]])(nil)})})))})
		refRd_st_215 := gopurs_runtime.AsEffectRef(widerRef_76_213)
		refRd_st_215.Mu.Lock()
		refRd_val_215 := refRd_st_215.Val
		refRd_st_215.Mu.Unlock()
		wider_77_214 := refRd_val_215
		genericRef_78_216 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(x_78 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_78
		}))
		refRd_st_218 := gopurs_runtime.AsEffectRef(genericRef_78_216)
		refRd_st_218.Mu.Lock()
		refRd_val_218 := refRd_st_218.Val
		refRd_st_218.Mu.Unlock()
		generic_79_217 := refRd_val_218
		roundtrip_80_219 := gopurs_runtime.Apply(Get_Main_echoPayload(), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_2561692500_849153993(Call_Worker_invoke__1103497609(generic_79_217, Rebox_Main_849153993_2561692500(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](wider_77_214)))))})
		_ = roundtrip_80_219
		var __t261 gopurs_runtime.Value
		{
			var __t_and_224 bool = false
			if roundtrip_80_219.Type == 9 && roundtrip_80_219.IntVal == 1358893437 && roundtrip_80_219.UnsafePtr != nil {
				var __t_tag_221 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_219.UnsafePtr).V1
				_ = __t_tag_221
				var __t_and_223 bool = false
				if __t_tag_221 != nil {
					var __t_tag_222 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_219.UnsafePtr).V1).V1
					_ = __t_tag_222
					__t_and_223 = (__t_tag_222 == nil)
				}
				__t_and_224 = __t_and_223
			}
			if __t_and_224 {
				refWr_st_226 := gopurs_runtime.AsEffectRef(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_13()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "cell")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_219.UnsafePtr).V0.UnsafePtr).V0))
				refWr_st_226.Mu.Lock()
				refWr_st_226.Val = gopurs_runtime.Int(int64(19))
				refWr_st_226.Mu.Unlock()
				refRd_st_228 := gopurs_runtime.AsEffectRef(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_13()) {
							return _d.V1
						}
					}
					return gopurs_runtime.RecordGet(_rec, "cell")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_219.UnsafePtr).V1).V0.UnsafePtr).V0))
				refRd_st_228.Mu.Lock()
				refRd_val_228 := refRd_st_228.Val
				refRd_st_228.Mu.Unlock()
				observed_82_227 := refRd_val_228
				message_83_229 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(19)), "\x0aActual:   ", Data_Show_ShowIntImpl(observed_82_227.IntVal))
				result_84_230 := (observed_82_227.IntVal) == (int64(19))
				_ = result_84_230
				__local_var_85_231 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_83_229))
				_ = __local_var_85_231
				var __t234 gopurs_runtime.Value
				if (result_84_230) != (true) {
					__t234 = gopurs_runtime.Apply(__local_var_85_231, gopurs_runtime.Value{})
				} else {
					__t234 = Get_Data_Unit_unit()
				}
				_unused21_86_233 := __t234
				_ = _unused21_86_233
				__ffi_effect_arg_236 := message_83_229
				__ffi_effect_arg_237 := result_84_230
				_unused184_86_232 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_236, __ffi_effect_arg_237)
				_ = _unused184_86_232
				message_87_238 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl("retained"), "\x0aActual:   ", Data_Show_ShowStringImpl(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_13()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "label")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_219.UnsafePtr).V0.UnsafePtr).V0).StrVal()))
				result_88_239 := (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord4 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData4)(_rec.UnsafePtr)
						if (_d.RecordKeys4) == (Get___gopurs_record_keys_Main_13()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "label")
				}((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_219.UnsafePtr).V0.UnsafePtr).V0).StrVal()) == ("retained")
				_ = result_88_239
				__local_var_89_240 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_87_238))
				_ = __local_var_89_240
				var __t243 gopurs_runtime.Value
				if (result_88_239) != (true) {
					__t243 = gopurs_runtime.Apply(__local_var_89_240, gopurs_runtime.Value{})
				} else {
					__t243 = Get_Data_Unit_unit()
				}
				_unused21_90_242 := __t243
				_ = _unused21_90_242
				__ffi_effect_arg_245 := message_87_238
				__ffi_effect_arg_246 := result_88_239
				_unused191_90_241 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_245, __ffi_effect_arg_246)
				_ = _unused191_90_241
				__local_var_91_247 := Call_Main_coordinateSum(UnboxRec_Main_3586402829((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(roundtrip_80_219.UnsafePtr).V1).V0.UnsafePtr).V0))
				message_92_248 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(12)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_91_247))
				result_93_249 := (__local_var_91_247) == (int64(12))
				_ = result_93_249
				__local_var_94_250 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_92_248))
				_ = __local_var_94_250
				var __t252 gopurs_runtime.Value
				if (result_93_249) != (true) {
					__t252 = gopurs_runtime.Apply(__local_var_94_250, gopurs_runtime.Value{})
				} else {
					__t252 = Get_Data_Unit_unit()
				}
				_unused21_95_251 := __t252
				_ = _unused21_95_251
				__ffi_effect_arg_254 := message_92_248
				__ffi_effect_arg_255 := result_93_249
				__t261 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_254, __ffi_effect_arg_255)
				goto end_branch_261
			}
		}
		{
			__ffi_effect_arg_257 := "Expected: true\x0aActual:   false"
			_ = Effect_Console_Error_runEffectWorker(__ffi_effect_arg_257)
			__ffi_effect_arg_259 := "Expected: true\x0aActual:   false"
			__ffi_effect_arg_260 := false
			__t261 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_259, __ffi_effect_arg_260)
		}
	end_branch_261:
		_unused195_81_220 := __t261
		_ = _unused195_81_220
		refRd_st_263 := gopurs_runtime.AsEffectRef(cell_74_211)
		refRd_st_263.Mu.Lock()
		refRd_val_263 := refRd_st_263.Val
		refRd_st_263.Mu.Unlock()
		originalCell_82_262 := refRd_val_263
		message_83_264 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(19)), "\x0aActual:   ", Data_Show_ShowIntImpl(originalCell_82_262.IntVal))
		result_84_265 := (originalCell_82_262.IntVal) == (int64(19))
		_ = result_84_265
		__local_var_85_266 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_83_264))
		_ = __local_var_85_266
		var __t269 gopurs_runtime.Value
		if (result_84_265) != (true) {
			__t269 = gopurs_runtime.Apply(__local_var_85_266, gopurs_runtime.Value{})
		} else {
			__t269 = Get_Data_Unit_unit()
		}
		_unused21_86_268 := __t269
		_ = _unused21_86_268
		__ffi_effect_arg_271 := message_83_264
		__ffi_effect_arg_272 := result_84_265
		_unused204_86_267 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_271, __ffi_effect_arg_272)
		_ = _unused204_86_267
		__ffi_effect_arg_274 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_274)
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

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_7
}

func Call_Main___gopurs_localrec_1(_dollar_clause0_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_5 bool) bool {
	{
		if (_dollar_clause2_5) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_3 == nil {
			return (_dollar_clause1_4 == nil) && (_dollar_clause2_5)
		}
	}
	{
		var __t_and_12 bool = false
		if _dollar_clause0_3 != nil {
			var __t_and_11 bool = false
			if _dollar_clause1_4 != nil {
				var __t_and_10 bool = false
				if _dollar_clause2_5 {
					var __t_and_9 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_4).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_3).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_4).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_3).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t8 bool
						{
							var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_4).V0.UnsafePtr).V1
							_ = __t_tag_1
							if uint32(__t_tag_1.IntVal) == 2187435972 {
								var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_3).V0.UnsafePtr).V1
								_ = __t_tag_2
								__t8 = (uint32(__t_tag_2.IntVal) == 2187435972)
								goto end_branch_8
							}
						}
						{
							var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_4).V0.UnsafePtr).V1
							_ = __t_tag_3
							if uint32(__t_tag_3.IntVal) == 277954537 {
								var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_3).V0.UnsafePtr).V1
								_ = __t_tag_4
								__t8 = (uint32(__t_tag_4.IntVal) == 277954537)
								goto end_branch_8
							}
						}
						{
							var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_4).V0.UnsafePtr).V1
							_ = __t_tag_5
							var __t_and_7 bool = false
							if uint32(__t_tag_5.IntVal) == 2859257932 {
								var __t_tag_6 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_3).V0.UnsafePtr).V1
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
				__t_and_11 = Call_Main___gopurs_localrec_1((_dollar_clause0_3).V1, (_dollar_clause1_4).V1, __t_and_10)
			}
			__t_and_12 = __t_and_11
		}
		return __t_and_12
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 *Constructor_Data_Show_Show[gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value) gopurs_runtime.Value {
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
	}()), " : Nil)"))
}

func Call_Main_coordinateSum(row_0 GRec_Main_3586402829) int64 {
	return gopurs_runtime.IntAdd(row_0.P_byteOffset, row_0.P_rowIndex)
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 *Constructor_Data_Show_Show[gopurs_runtime.Value], cold_arg_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) string {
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
func Call_Main___gopurs_cold_branch_4(cold_arg_0 *Constructor_Data_Show_Show[gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value) string {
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

func Call_Main___gopurs_localrec_6(_dollar_clause0_28 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_29 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_30 bool) bool {
	{
		if (_dollar_clause2_30) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_28 == nil {
			return (_dollar_clause1_29 == nil) && (_dollar_clause2_30)
		}
	}
	{
		var __t_and_57 bool = false
		if _dollar_clause0_28 != nil {
			var __t_and_56 bool = false
			if _dollar_clause1_29 != nil {
				var __t_and_55 bool = false
				if _dollar_clause2_30 {
					var __t_and_54 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_29).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_28).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_29).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_28).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t53 bool
						{
							var __t_tag_46 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_29).V0.UnsafePtr).V1
							_ = __t_tag_46
							if uint32(__t_tag_46.IntVal) == 2187435972 {
								var __t_tag_47 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_28).V0.UnsafePtr).V1
								_ = __t_tag_47
								__t53 = (uint32(__t_tag_47.IntVal) == 2187435972)
								goto end_branch_53
							}
						}
						{
							var __t_tag_48 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_29).V0.UnsafePtr).V1
							_ = __t_tag_48
							if uint32(__t_tag_48.IntVal) == 277954537 {
								var __t_tag_49 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_28).V0.UnsafePtr).V1
								_ = __t_tag_49
								__t53 = (uint32(__t_tag_49.IntVal) == 277954537)
								goto end_branch_53
							}
						}
						{
							var __t_tag_50 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_29).V0.UnsafePtr).V1
							_ = __t_tag_50
							var __t_and_52 bool = false
							if uint32(__t_tag_50.IntVal) == 2859257932 {
								var __t_tag_51 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_28).V0.UnsafePtr).V1
								_ = __t_tag_51
								__t_and_52 = (uint32(__t_tag_51.IntVal) == 2859257932)
							}
							__t53 = __t_and_52
						}
					end_branch_53:
						__t_and_54 = __t53
					}
					__t_and_55 = __t_and_54
				}
				__t_and_56 = Call_Main___gopurs_localrec_6((_dollar_clause0_28).V1, (_dollar_clause1_29).V1, __t_and_55)
			}
			__t_and_57 = __t_and_56
		}
		return __t_and_57
	}
}

func Call_Main___gopurs_localrec_8(_dollar_clause0_35 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_36 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_37 bool) bool {
	{
		if (_dollar_clause2_37) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_35 == nil {
			return (_dollar_clause1_36 == nil) && (_dollar_clause2_37)
		}
	}
	{
		var __t_and_88 bool = false
		if _dollar_clause0_35 != nil {
			var __t_and_87 bool = false
			if _dollar_clause1_36 != nil {
				var __t_and_86 bool = false
				if _dollar_clause2_37 {
					var __t_and_85 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_36).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_35).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_36).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_35).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t84 bool
						{
							var __t_tag_77 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_36).V0.UnsafePtr).V1
							_ = __t_tag_77
							if uint32(__t_tag_77.IntVal) == 2187435972 {
								var __t_tag_78 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_35).V0.UnsafePtr).V1
								_ = __t_tag_78
								__t84 = (uint32(__t_tag_78.IntVal) == 2187435972)
								goto end_branch_84
							}
						}
						{
							var __t_tag_79 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_36).V0.UnsafePtr).V1
							_ = __t_tag_79
							if uint32(__t_tag_79.IntVal) == 277954537 {
								var __t_tag_80 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_35).V0.UnsafePtr).V1
								_ = __t_tag_80
								__t84 = (uint32(__t_tag_80.IntVal) == 277954537)
								goto end_branch_84
							}
						}
						{
							var __t_tag_81 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_36).V0.UnsafePtr).V1
							_ = __t_tag_81
							var __t_and_83 bool = false
							if uint32(__t_tag_81.IntVal) == 2859257932 {
								var __t_tag_82 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_35).V0.UnsafePtr).V1
								_ = __t_tag_82
								__t_and_83 = (uint32(__t_tag_82.IntVal) == 2859257932)
							}
							__t84 = __t_and_83
						}
					end_branch_84:
						__t_and_85 = __t84
					}
					__t_and_86 = __t_and_85
				}
				__t_and_87 = Call_Main___gopurs_localrec_8((_dollar_clause0_35).V1, (_dollar_clause1_36).V1, __t_and_86)
			}
			__t_and_88 = __t_and_87
		}
		return __t_and_88
	}
}

func Call_Main___gopurs_localrec_10(_dollar_clause0_53 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_54 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_55 bool) bool {
	{
		if (_dollar_clause2_55) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_53 == nil {
			return (_dollar_clause1_54 == nil) && (_dollar_clause2_55)
		}
	}
	{
		var __t_and_143 bool = false
		if _dollar_clause0_53 != nil {
			var __t_and_142 bool = false
			if _dollar_clause1_54 != nil {
				var __t_and_141 bool = false
				if _dollar_clause2_55 {
					var __t_and_140 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_54).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_53).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_54).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_53).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t139 bool
						{
							var __t_tag_132 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_54).V0.UnsafePtr).V1
							_ = __t_tag_132
							if uint32(__t_tag_132.IntVal) == 2187435972 {
								var __t_tag_133 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_53).V0.UnsafePtr).V1
								_ = __t_tag_133
								__t139 = (uint32(__t_tag_133.IntVal) == 2187435972)
								goto end_branch_139
							}
						}
						{
							var __t_tag_134 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_54).V0.UnsafePtr).V1
							_ = __t_tag_134
							if uint32(__t_tag_134.IntVal) == 277954537 {
								var __t_tag_135 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_53).V0.UnsafePtr).V1
								_ = __t_tag_135
								__t139 = (uint32(__t_tag_135.IntVal) == 277954537)
								goto end_branch_139
							}
						}
						{
							var __t_tag_136 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_54).V0.UnsafePtr).V1
							_ = __t_tag_136
							var __t_and_138 bool = false
							if uint32(__t_tag_136.IntVal) == 2859257932 {
								var __t_tag_137 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_53).V0.UnsafePtr).V1
								_ = __t_tag_137
								__t_and_138 = (uint32(__t_tag_137.IntVal) == 2859257932)
							}
							__t139 = __t_and_138
						}
					end_branch_139:
						__t_and_140 = __t139
					}
					__t_and_141 = __t_and_140
				}
				__t_and_142 = Call_Main___gopurs_localrec_10((_dollar_clause0_53).V1, (_dollar_clause1_54).V1, __t_and_141)
			}
			__t_and_143 = __t_and_142
		}
		return __t_and_143
	}
}

func Call_Main___gopurs_localrec_12(_dollar_clause0_71 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_72 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_73 bool) bool {
	{
		if (_dollar_clause2_73) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_71 == nil {
			return (_dollar_clause1_72 == nil) && (_dollar_clause2_73)
		}
	}
	{
		var __t_and_201 bool = false
		if _dollar_clause0_71 != nil {
			var __t_and_200 bool = false
			if _dollar_clause1_72 != nil {
				var __t_and_199 bool = false
				if _dollar_clause2_73 {
					var __t_and_198 bool = false
					if ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_72).V0.UnsafePtr).V0, "byteOffset").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_71).V0.UnsafePtr).V0, "byteOffset").IntVal)) && ((gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_72).V0.UnsafePtr).V0, "rowIndex").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_71).V0.UnsafePtr).V0, "rowIndex").IntVal)) {
						var __t197 bool
						{
							var __t_tag_190 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_72).V0.UnsafePtr).V1
							_ = __t_tag_190
							if uint32(__t_tag_190.IntVal) == 2187435972 {
								var __t_tag_191 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_71).V0.UnsafePtr).V1
								_ = __t_tag_191
								__t197 = (uint32(__t_tag_191.IntVal) == 2187435972)
								goto end_branch_197
							}
						}
						{
							var __t_tag_192 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_72).V0.UnsafePtr).V1
							_ = __t_tag_192
							if uint32(__t_tag_192.IntVal) == 277954537 {
								var __t_tag_193 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_71).V0.UnsafePtr).V1
								_ = __t_tag_193
								__t197 = (uint32(__t_tag_193.IntVal) == 277954537)
								goto end_branch_197
							}
						}
						{
							var __t_tag_194 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause1_72).V0.UnsafePtr).V1
							_ = __t_tag_194
							var __t_and_196 bool = false
							if uint32(__t_tag_194.IntVal) == 2859257932 {
								var __t_tag_195 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_clause0_71).V0.UnsafePtr).V1
								_ = __t_tag_195
								__t_and_196 = (uint32(__t_tag_195.IntVal) == 2859257932)
							}
							__t197 = __t_and_196
						}
					end_branch_197:
						__t_and_198 = __t197
					}
					__t_and_199 = __t_and_198
				}
				__t_and_200 = Call_Main___gopurs_localrec_12((_dollar_clause0_71).V1, (_dollar_clause1_72).V1, __t_and_199)
			}
			__t_and_201 = __t_and_200
		}
		return __t_and_201
	}
}

var cache___gopurs_record_keys_Main_13 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("byteOffset", "cell", "label", "rowIndex")

func Get___gopurs_record_keys_Main_13() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_13
}

var cache___gopurs_record_keys_Main_14 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("byteOffset", "rowIndex")

func Get___gopurs_record_keys_Main_14() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_14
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_14() || (recordProjection_keys != nil && recordProjection_keys.K0 == "byteOffset" && recordProjection_keys.K1 == "rowIndex") {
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
		if recordProjection_data.RecordKeys4 == Get___gopurs_record_keys_Main_13() || (recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "byteOffset" && recordProjection_data.RecordKeys4.K1 == "cell" && recordProjection_data.RecordKeys4.K2 == "label" && recordProjection_data.RecordKeys4.K3 == "rowIndex") {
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
