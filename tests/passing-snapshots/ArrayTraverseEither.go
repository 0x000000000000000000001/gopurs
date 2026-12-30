package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3065610408 = struct {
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

func Get_Main_track() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(calls_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_track(calls_0_box, value_1_box.IntVal))
	})
}

func Get_Main_run() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(calls_0_box gopurs_runtime.Value, values_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_run(calls_0_box, gopurs_runtime.UnboxIntArray(values_1_box))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}()
	})
}

var cache_Main_worker gopurs_runtime.Value
var once_Main_worker sync.Once

func Get_Main_worker() gopurs_runtime.Value {
	once_Main_worker.Do(func() {
		cache_Main_worker = func() gopurs_runtime.Value {
			traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
			_ = traverseEither_arg_0
			traverseEither_arg_1 := Get_Data_Either_applicativeEither()
			_ = traverseEither_arg_1
			return gopurs_runtime.Func2(func(traverseEither_callback_2 gopurs_runtime.Value, traverseEither_input_2 gopurs_runtime.Value) gopurs_runtime.Value {
				traverseEither_values_2 := gopurs_runtime.ArrayValues(traverseEither_input_2)
				traverseEither_output_2 := make([]gopurs_runtime.Value, len(traverseEither_values_2))
				traverseEither_firstError_2 := gopurs_runtime.Value{}
				traverseEither_failed_2 := false
				for traverseEither_index_2, traverseEither_value_2 := range traverseEither_values_2 {
					traverseEither_result_2 := gopurs_runtime.Apply(traverseEither_callback_2, traverseEither_value_2)
					if traverseEither_result_2.Type == 9 && traverseEither_result_2.IntVal == 2465973597 {
						traverseEither_output_2[traverseEither_index_2] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_2.UnsafePtr).V0
					} else {
						if traverseEither_result_2.Type == 9 && traverseEither_result_2.IntVal == 3711209382 {
							if !(traverseEither_failed_2) {
								traverseEither_firstError_2 = traverseEither_result_2
								traverseEither_failed_2 = true
							}
						} else {
							panic("Failed pattern match")
						}
					}
				}
				if traverseEither_failed_2 {
					return traverseEither_firstError_2
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_2)}))}
			})
		}()
	})
	return cache_Main_worker
}

func Get_Main_produced() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_produced)
}

func Get_Main_input() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(calls_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.IntArray(Call_Main_input(calls_0_box))
	})
}

//go:noinline
func Get_Main_generic__3775999052() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_1495236409_3094389156(Call_Main_generic__3775999052___gopurs_valarr_1(func(boxedFn gopurs_runtime.Value) func(int64) struct {
			V0 int64
			V1 bool
		} { if _native, _ok := gopurs_runtime.FunctionData[func(int64) struct {
			V0 int64
			V1 bool
		}](boxedFn); _ok {
			return _native
		}; return func(fnArg0 int64) struct {
			V0 int64
			V1 bool
		} { return func() struct {
			V0 int64
			V1 bool
		} { _v := gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)); if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
			return struct {
				V0 int64
				V1 bool
			}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0.IntVal, V1: true}
		}; return struct {
			V0 int64
			V1 bool
		}{V0: int64(0), V1: false} }() } }(__eta_norm_1_0_box), __eta_norm_0_1_box)))}
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		calls_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		__local_var_2_1 := Call_Main_run(calls_1_0, []int64{int64(3), int64(7), int64(2), int64(9)})
		_ = __local_var_2_1
		var __local_var_3_2 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_0())
		_ = __local_var_3_2
		var __t4 string
		if !(__local_var_2_1.V2) {
			__t4 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_2_1.V0), ")")
		} else {
			__t4 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_3_2.V0, __local_var_2_1.V1).StrVal(), ")")
		}
		message_4_3 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{struct {
				P_value int64
			}{int64(6)}, struct {
				P_value int64
			}{int64(14)}, struct {
				P_value int64
			}{int64(4)}, struct {
				P_value int64
			}{int64(18)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t4)
		_ = message_4_3
		var __local_var_5_5 *Constructor_Data_Eq_Eq[[]struct {
			P_value int64
		}] = Rebox_Main_3790796878_625336239(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
		_ = __local_var_5_5
		var __t7 bool
		{
			if !(__local_var_2_1.V2) {
				__t7 = false
				goto end_branch_7
			}
		}
		__t7 = Call_Main___gopurs_cold_branch_0(__local_var_2_1, __local_var_5_5)
	end_branch_7:
		result_6_6 := __t7
		_ = result_6_6
		__local_var_7_8 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_3))
		_ = __local_var_7_8
		var __t11 gopurs_runtime.Value
		if (result_6_6) != (true) {
			__t11 = gopurs_runtime.Apply(__local_var_7_8, gopurs_runtime.Value{})
		} else {
			__t11 = Get_Data_Unit_unit()
		}
		_unused21_8_10 := __t11
		_ = _unused21_8_10
		__ffi_effect_arg_13 := message_4_3
		__ffi_effect_arg_14 := result_6_6
		_unused13_8_9 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_14)
		_ = _unused13_8_9
		refRd_st_16 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		actual_9_15 := refRd_val_16
		message_10_17 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(3), int64(7), int64(2), int64(9)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_9_15).StrVal())
		arrayEq_arg_19 := actual_9_15
		_ = arrayEq_arg_19
		arrayEq_arg_20 := []int64{int64(3), int64(7), int64(2), int64(9)}
		_ = arrayEq_arg_20
		result_11_18 := func() bool {
			arrayEq_leftValue := arrayEq_arg_19
			arrayEq_rightValue := arrayEq_arg_20
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_11_18
		__local_var_12_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_17))
		_ = __local_var_12_21
		var __t24 gopurs_runtime.Value
		if (result_11_18) != (true) {
			__t24 = gopurs_runtime.Apply(__local_var_12_21, gopurs_runtime.Value{})
		} else {
			__t24 = Get_Data_Unit_unit()
		}
		_unused21_13_23 := __t24
		_ = _unused21_13_23
		__ffi_effect_arg_26 := message_10_17
		__ffi_effect_arg_27 := result_11_18
		_unused23_13_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		_ = _unused23_13_22
		refWr_st_29 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_29.Mu.Lock()
		refWr_st_29.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_29.Mu.Unlock()
		__local_var_15_30 := Call_Main_run(calls_1_0, []int64{int64(3), int64(-1), int64(8), int64(-2), int64(9)})
		_ = __local_var_15_30
		var __local_var_16_31 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_2())
		_ = __local_var_16_31
		var __t33 string
		if !(__local_var_15_30.V2) {
			__t33 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_15_30.V0), ")")
		} else {
			__t33 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_16_31.V0, __local_var_15_30.V1).StrVal(), ")")
		}
		message_17_32 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl("-1"), ")\x0aActual:   ", __t33)
		result_18_34 := (!(__local_var_15_30.V2)) && ((__local_var_15_30.V0) == ("-1"))
		_ = result_18_34
		__local_var_19_35 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_32))
		_ = __local_var_19_35
		var __t38 gopurs_runtime.Value
		if (result_18_34) != (true) {
			__t38 = gopurs_runtime.Apply(__local_var_19_35, gopurs_runtime.Value{})
		} else {
			__t38 = Get_Data_Unit_unit()
		}
		_unused21_20_37 := __t38
		_ = _unused21_20_37
		__ffi_effect_arg_40 := message_17_32
		__ffi_effect_arg_41 := result_18_34
		_unused37_20_36 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_40, __ffi_effect_arg_41)
		_ = _unused37_20_36
		refRd_st_43 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		actual_21_42 := refRd_val_43
		message_22_44 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(3), int64(-1), int64(8), int64(-2), int64(9)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_21_42).StrVal())
		arrayEq_arg_46 := actual_21_42
		_ = arrayEq_arg_46
		arrayEq_arg_47 := []int64{int64(3), int64(-1), int64(8), int64(-2), int64(9)}
		_ = arrayEq_arg_47
		result_23_45 := func() bool {
			arrayEq_leftValue := arrayEq_arg_46
			arrayEq_rightValue := arrayEq_arg_47
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_23_45
		__local_var_24_48 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_44))
		_ = __local_var_24_48
		var __t51 gopurs_runtime.Value
		if (result_23_45) != (true) {
			__t51 = gopurs_runtime.Apply(__local_var_24_48, gopurs_runtime.Value{})
		} else {
			__t51 = Get_Data_Unit_unit()
		}
		_unused21_25_50 := __t51
		_ = _unused21_25_50
		__ffi_effect_arg_53 := message_22_44
		__ffi_effect_arg_54 := result_23_45
		_unused47_25_49 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_53, __ffi_effect_arg_54)
		_ = _unused47_25_49
		refWr_st_56 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_56.Mu.Lock()
		refWr_st_56.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_56.Mu.Unlock()
		__local_var_27_57 := Call_Main_run(calls_1_0, []int64{})
		_ = __local_var_27_57
		var __local_var_28_58 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_3())
		_ = __local_var_28_58
		var __t60 string
		if !(__local_var_27_57.V2) {
			__t60 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_27_57.V0), ")")
		} else {
			__t60 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_28_58.V0, __local_var_27_57.V1).StrVal(), ")")
		}
		message_29_59 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t60)
		_ = message_29_59
		var __local_var_30_61 *Constructor_Data_Eq_Eq[[]struct {
			P_value int64
		}] = Rebox_Main_3790796878_625336239(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
		_ = __local_var_30_61
		var __t63 bool
		{
			if !(__local_var_27_57.V2) {
				__t63 = false
				goto end_branch_63
			}
		}
		__t63 = Call_Main___gopurs_cold_branch_1(__local_var_27_57, __local_var_30_61)
	end_branch_63:
		result_31_62 := __t63
		_ = result_31_62
		__local_var_32_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_59))
		_ = __local_var_32_64
		var __t67 gopurs_runtime.Value
		if (result_31_62) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_32_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_unused21_33_66 := __t67
		_ = _unused21_33_66
		__ffi_effect_arg_69 := message_29_59
		__ffi_effect_arg_70 := result_31_62
		_unused62_33_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _unused62_33_65
		refRd_st_72 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_72.Mu.Lock()
		refRd_val_72 := refRd_st_72.Val
		refRd_st_72.Mu.Unlock()
		actual_34_71 := refRd_val_72
		message_35_73 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_34_71).StrVal())
		arrayEq_arg_75 := actual_34_71
		_ = arrayEq_arg_75
		arrayEq_arg_76 := []int64{}
		_ = arrayEq_arg_76
		result_36_74 := func() bool {
			arrayEq_leftValue := arrayEq_arg_75
			arrayEq_rightValue := arrayEq_arg_76
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_36_74
		__local_var_37_77 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_73))
		_ = __local_var_37_77
		var __t80 gopurs_runtime.Value
		if (result_36_74) != (true) {
			__t80 = gopurs_runtime.Apply(__local_var_37_77, gopurs_runtime.Value{})
		} else {
			__t80 = Get_Data_Unit_unit()
		}
		_unused21_38_79 := __t80
		_ = _unused21_38_79
		__ffi_effect_arg_82 := message_35_73
		__ffi_effect_arg_83 := result_36_74
		_unused72_38_78 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_82, __ffi_effect_arg_83)
		_ = _unused72_38_78
		traverseEither_arg_85 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
		_ = traverseEither_arg_85
		traverseEither_arg_86 := Get_Data_Either_applicativeEither()
		_ = traverseEither_arg_86
		traverseEither_arg_87 := Call_Main_produced(calls_1_0)
		_ = traverseEither_arg_87
		held_39_84 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(traverseEither_input_88 gopurs_runtime.Value) gopurs_runtime.Value {
			traverseEither_values_88 := gopurs_runtime.ArrayValues(traverseEither_input_88)
			traverseEither_output_88 := make([]gopurs_runtime.Value, len(traverseEither_values_88))
			traverseEither_firstError_88 := gopurs_runtime.Value{}
			traverseEither_failed_88 := false
			for traverseEither_index_88, traverseEither_value_88 := range traverseEither_values_88 {
				traverseEither_result_88 := gopurs_runtime.Apply(traverseEither_arg_87, traverseEither_value_88)
				if traverseEither_result_88.Type == 9 && traverseEither_result_88.IntVal == 2465973597 {
					traverseEither_output_88[traverseEither_index_88] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_88.UnsafePtr).V0
				} else {
					if traverseEither_result_88.Type == 9 && traverseEither_result_88.IntVal == 3711209382 {
						if !(traverseEither_failed_88) {
							traverseEither_firstError_88 = traverseEither_result_88
							traverseEither_failed_88 = true
						}
					} else {
						panic("Failed pattern match")
					}
				}
			}
			if traverseEither_failed_88 {
				return traverseEither_firstError_88
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_88)}))}
		}))
		_ = held_39_84
		refRd_st_90 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_90.Mu.Lock()
		refRd_val_90 := refRd_st_90.Val
		refRd_st_90.Mu.Unlock()
		actual_40_89 := refRd_val_90
		message_41_91 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(200)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_40_89).StrVal())
		arrayEq_arg_93 := actual_40_89
		_ = arrayEq_arg_93
		arrayEq_arg_94 := []int64{int64(200)}
		_ = arrayEq_arg_94
		result_42_92 := func() bool {
			arrayEq_leftValue := arrayEq_arg_93
			arrayEq_rightValue := arrayEq_arg_94
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_42_92
		__local_var_43_95 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_91))
		_ = __local_var_43_95
		var __t98 gopurs_runtime.Value
		if (result_42_92) != (true) {
			__t98 = gopurs_runtime.Apply(__local_var_43_95, gopurs_runtime.Value{})
		} else {
			__t98 = Get_Data_Unit_unit()
		}
		_unused21_44_97 := __t98
		_ = _unused21_44_97
		__ffi_effect_arg_100 := message_41_91
		__ffi_effect_arg_101 := result_42_92
		_unused90_44_96 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_100, __ffi_effect_arg_101)
		_ = _unused90_44_96
		refRd_st_103 := gopurs_runtime.AsEffectRef(held_39_84)
		refRd_st_103.Mu.Lock()
		refRd_val_103 := refRd_st_103.Val
		refRd_st_103.Mu.Unlock()
		callback_45_102 := refRd_val_103
		__local_var_46_104 := gopurs_runtime.Apply(callback_45_102, gopurs_runtime.IntArray([]int64{int64(6)}))
		_ = __local_var_46_104
		var __local_var_47_105 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_5())
		_ = __local_var_47_105
		var __t107 string
		{
			if __local_var_46_104.Type == 9 && __local_var_46_104.IntVal == 3711209382 {
				__t107 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_46_104.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_107
			}
		}
		{
			if __local_var_46_104.Type == 9 && __local_var_46_104.IntVal == 2465973597 {
				__t107 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_47_105.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_46_104.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_107
			}
		}
		{
			__t107 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_107:
		message_48_106 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{struct {
				P_value int64
			}{int64(6)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t107)
		_ = message_48_106
		var __local_var_49_108 *Constructor_Data_Eq_Eq[[]struct {
			P_value int64
		}] = Rebox_Main_3790796878_625336239(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
		_ = __local_var_49_108
		var __t110 bool
		{
			if __local_var_46_104.Type == 9 && __local_var_46_104.IntVal == 3711209382 {
				__t110 = false
				goto end_branch_110
			}
		}
		__t110 = Call_Main___gopurs_cold_branch_2(__local_var_46_104, __local_var_49_108)
	end_branch_110:
		result_50_109 := __t110
		_ = result_50_109
		__local_var_51_111 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_106))
		_ = __local_var_51_111
		var __t114 gopurs_runtime.Value
		if (result_50_109) != (true) {
			__t114 = gopurs_runtime.Apply(__local_var_51_111, gopurs_runtime.Value{})
		} else {
			__t114 = Get_Data_Unit_unit()
		}
		_unused21_52_113 := __t114
		_ = _unused21_52_113
		__ffi_effect_arg_116 := message_48_106
		__ffi_effect_arg_117 := result_50_109
		_unused103_52_112 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_116, __ffi_effect_arg_117)
		_ = _unused103_52_112
		__local_var_53_118 := gopurs_runtime.Apply(callback_45_102, gopurs_runtime.IntArray([]int64{int64(7)}))
		_ = __local_var_53_118
		var __local_var_54_119 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_7())
		_ = __local_var_54_119
		var __t121 string
		{
			if __local_var_53_118.Type == 9 && __local_var_53_118.IntVal == 3711209382 {
				__t121 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_53_118.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_121
			}
		}
		{
			if __local_var_53_118.Type == 9 && __local_var_53_118.IntVal == 2465973597 {
				__t121 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_54_119.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_53_118.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_121
			}
		}
		{
			__t121 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_121:
		message_55_120 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{struct {
				P_value int64
			}{int64(7)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t121)
		_ = message_55_120
		var __local_var_56_122 *Constructor_Data_Eq_Eq[[]struct {
			P_value int64
		}] = Rebox_Main_3790796878_625336239(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_8()))
		_ = __local_var_56_122
		var __t124 bool
		{
			if __local_var_53_118.Type == 9 && __local_var_53_118.IntVal == 3711209382 {
				__t124 = false
				goto end_branch_124
			}
		}
		__t124 = Call_Main___gopurs_cold_branch_3(__local_var_53_118, __local_var_56_122)
	end_branch_124:
		result_57_123 := __t124
		_ = result_57_123
		__local_var_58_125 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_55_120))
		_ = __local_var_58_125
		var __t128 gopurs_runtime.Value
		if (result_57_123) != (true) {
			__t128 = gopurs_runtime.Apply(__local_var_58_125, gopurs_runtime.Value{})
		} else {
			__t128 = Get_Data_Unit_unit()
		}
		_unused21_59_127 := __t128
		_ = _unused21_59_127
		__ffi_effect_arg_130 := message_55_120
		__ffi_effect_arg_131 := result_57_123
		_unused112_59_126 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_130, __ffi_effect_arg_131)
		_ = _unused112_59_126
		refRd_st_133 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_133.Mu.Lock()
		refRd_val_133 := refRd_st_133.Val
		refRd_st_133.Mu.Unlock()
		actual_60_132 := refRd_val_133
		message_61_134 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(200), int64(6), int64(7)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_60_132).StrVal())
		arrayEq_arg_136 := actual_60_132
		_ = arrayEq_arg_136
		arrayEq_arg_137 := []int64{int64(200), int64(6), int64(7)}
		_ = arrayEq_arg_137
		result_62_135 := func() bool {
			arrayEq_leftValue := arrayEq_arg_136
			arrayEq_rightValue := arrayEq_arg_137
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_62_135
		__local_var_63_138 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_134))
		_ = __local_var_63_138
		var __t141 gopurs_runtime.Value
		if (result_62_135) != (true) {
			__t141 = gopurs_runtime.Apply(__local_var_63_138, gopurs_runtime.Value{})
		} else {
			__t141 = Get_Data_Unit_unit()
		}
		_unused21_64_140 := __t141
		_ = _unused21_64_140
		__ffi_effect_arg_143 := message_61_134
		__ffi_effect_arg_144 := result_62_135
		_unused122_64_139 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_143, __ffi_effect_arg_144)
		_ = _unused122_64_139
		refWr_st_146 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_146.Mu.Lock()
		refWr_st_146.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_146.Mu.Unlock()
		traverseEither_arg_148 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
		_ = traverseEither_arg_148
		traverseEither_arg_149 := Get_Data_Either_applicativeEither()
		_ = traverseEither_arg_149
		traverseEither_arg_150 := Call_Main_produced(calls_1_0)
		_ = traverseEither_arg_150
		traverseEither_arg_151 := Call_Main_input(calls_1_0)
		_ = traverseEither_arg_151
		__local_var_66_147 := func() gopurs_runtime.Value {
			traverseEither_values_152 := traverseEither_arg_151
			traverseEither_output_152 := make([]gopurs_runtime.Value, len(traverseEither_values_152))
			traverseEither_firstError_152 := gopurs_runtime.Value{}
			traverseEither_failed_152 := false
			for traverseEither_index_152, traverseEither_value_152 := range traverseEither_values_152 {
				traverseEither_result_152 := gopurs_runtime.Apply(traverseEither_arg_150, gopurs_runtime.Int(traverseEither_value_152))
				if traverseEither_result_152.Type == 9 && traverseEither_result_152.IntVal == 2465973597 {
					traverseEither_output_152[traverseEither_index_152] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_152.UnsafePtr).V0
				} else {
					if traverseEither_result_152.Type == 9 && traverseEither_result_152.IntVal == 3711209382 {
						if !(traverseEither_failed_152) {
							traverseEither_firstError_152 = traverseEither_result_152
							traverseEither_failed_152 = true
						}
					} else {
						panic("Failed pattern match")
					}
				}
			}
			if traverseEither_failed_152 {
				return traverseEither_firstError_152
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_152)}))}
		}()
		_ = __local_var_66_147
		var __local_var_67_153 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_9())
		_ = __local_var_67_153
		var __t155 string
		{
			if __local_var_66_147.Type == 9 && __local_var_66_147.IntVal == 3711209382 {
				__t155 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_66_147.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_155
			}
		}
		{
			if __local_var_66_147.Type == 9 && __local_var_66_147.IntVal == 2465973597 {
				__t155 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_67_153.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_66_147.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_155
			}
		}
		{
			__t155 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_155:
		message_68_154 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{struct {
				P_value int64
			}{int64(4)}, struct {
				P_value int64
			}{int64(5)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t155)
		_ = message_68_154
		var __local_var_69_156 *Constructor_Data_Eq_Eq[[]struct {
			P_value int64
		}] = Rebox_Main_3790796878_625336239(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_10()))
		_ = __local_var_69_156
		var __t158 bool
		{
			if __local_var_66_147.Type == 9 && __local_var_66_147.IntVal == 3711209382 {
				__t158 = false
				goto end_branch_158
			}
		}
		__t158 = Call_Main___gopurs_cold_branch_4(__local_var_66_147, __local_var_69_156)
	end_branch_158:
		result_70_157 := __t158
		_ = result_70_157
		__local_var_71_159 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_68_154))
		_ = __local_var_71_159
		var __t162 gopurs_runtime.Value
		if (result_70_157) != (true) {
			__t162 = gopurs_runtime.Apply(__local_var_71_159, gopurs_runtime.Value{})
		} else {
			__t162 = Get_Data_Unit_unit()
		}
		_unused21_72_161 := __t162
		_ = _unused21_72_161
		__ffi_effect_arg_164 := message_68_154
		__ffi_effect_arg_165 := result_70_157
		_unused140_72_160 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_164, __ffi_effect_arg_165)
		_ = _unused140_72_160
		refRd_st_167 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_167.Mu.Lock()
		refRd_val_167 := refRd_st_167.Val
		refRd_st_167.Mu.Unlock()
		actual_73_166 := refRd_val_167
		message_74_168 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(200), int64(300), int64(4), int64(5)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_73_166).StrVal())
		arrayEq_arg_170 := actual_73_166
		_ = arrayEq_arg_170
		arrayEq_arg_171 := []int64{int64(200), int64(300), int64(4), int64(5)}
		_ = arrayEq_arg_171
		result_75_169 := func() bool {
			arrayEq_leftValue := arrayEq_arg_170
			arrayEq_rightValue := arrayEq_arg_171
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_75_169
		__local_var_76_172 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_74_168))
		_ = __local_var_76_172
		var __t175 gopurs_runtime.Value
		if (result_75_169) != (true) {
			__t175 = gopurs_runtime.Apply(__local_var_76_172, gopurs_runtime.Value{})
		} else {
			__t175 = Get_Data_Unit_unit()
		}
		_unused21_77_174 := __t175
		_ = _unused21_77_174
		__ffi_effect_arg_177 := message_74_168
		__ffi_effect_arg_178 := result_75_169
		_unused150_77_173 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_177, __ffi_effect_arg_178)
		_ = _unused150_77_173
		savedWorker_78_179 := gopurs_runtime.NewEffectRef(Get_Main_worker())
		refRd_st_181 := gopurs_runtime.AsEffectRef(savedWorker_78_179)
		refRd_st_181.Mu.Lock()
		refRd_val_181 := refRd_st_181.Val
		refRd_st_181.Mu.Unlock()
		useWorker_79_180 := refRd_val_181
		__local_var_80_182 := gopurs_runtime.Apply2(useWorker_79_180, gopurs_runtime.Func(func(value_80 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, value_80)}))}
		}), gopurs_runtime.IntArray([]int64{int64(10)}))
		_ = __local_var_80_182
		var __local_var_81_183 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_11())
		_ = __local_var_81_183
		var __t185 string
		{
			if __local_var_80_182.Type == 9 && __local_var_80_182.IntVal == 3711209382 {
				__t185 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_80_182.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_185
			}
		}
		{
			if __local_var_80_182.Type == 9 && __local_var_80_182.IntVal == 2465973597 {
				__t185 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), __local_var_81_183.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_80_182.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_185
			}
		}
		{
			__t185 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_185:
		message_82_184 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{struct {
				P_value int64
			}{int64(10)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t185)
		_ = message_82_184
		var __local_var_83_186 *Constructor_Data_Eq_Eq[[]struct {
			P_value int64
		}] = Rebox_Main_3790796878_625336239(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_12()))
		_ = __local_var_83_186
		var __t188 bool
		{
			if __local_var_80_182.Type == 9 && __local_var_80_182.IntVal == 3711209382 {
				__t188 = false
				goto end_branch_188
			}
		}
		__t188 = Call_Main___gopurs_cold_branch_5(__local_var_80_182, __local_var_83_186)
	end_branch_188:
		result_84_187 := __t188
		_ = result_84_187
		__local_var_85_189 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_82_184))
		_ = __local_var_85_189
		var __t192 gopurs_runtime.Value
		if (result_84_187) != (true) {
			__t192 = gopurs_runtime.Apply(__local_var_85_189, gopurs_runtime.Value{})
		} else {
			__t192 = Get_Data_Unit_unit()
		}
		_unused21_86_191 := __t192
		_ = _unused21_86_191
		__ffi_effect_arg_194 := message_82_184
		__ffi_effect_arg_195 := result_84_187
		_unused169_86_190 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_194, __ffi_effect_arg_195)
		_ = _unused169_86_190
		__local_var_87_196 := Call_Main_generic__3775999052(func(value_87 int64) struct {
			V0 int64
			V1 bool
		} { return struct {
			V0 int64
			V1 bool
		}{gopurs_runtime.IntAdd(value_87, int64(1)), true} }, []int64{int64(1), int64(2)})
		_ = __local_var_87_196
		var __t198 string
		if __local_var_87_196 != nil {
			__t198 = gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray((__local_var_87_196).V0)).StrVal(), ")")
		} else {
			__t198 = "Nothing"
		}
		message_88_197 := gopurs_runtime.ConcatString4("Expected: (Just ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(2), int64(3)})).StrVal(), ")\x0aActual:   ", __t198)
		_ = message_88_197
		var __local_var_89_199 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_13()))
		_ = __local_var_89_199
		var __t201 bool
		{
			if __local_var_87_196 == nil {
				__t201 = false
				goto end_branch_201
			}
		}
		__t201 = Call_Main___gopurs_cold_branch_6(__local_var_87_196, __local_var_89_199)
	end_branch_201:
		result_90_200 := __t201
		_ = result_90_200
		__local_var_91_202 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_88_197))
		_ = __local_var_91_202
		var __t205 gopurs_runtime.Value
		if (result_90_200) != (true) {
			__t205 = gopurs_runtime.Apply(__local_var_91_202, gopurs_runtime.Value{})
		} else {
			__t205 = Get_Data_Unit_unit()
		}
		_unused21_92_204 := __t205
		_ = _unused21_92_204
		__ffi_effect_arg_207 := message_88_197
		__ffi_effect_arg_208 := result_90_200
		_unused180_92_203 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_207, __ffi_effect_arg_208)
		_ = _unused180_92_203
		__local_var_93_209 := Call_Main_generic__3775999052(func(value_93 int64) struct {
			V0 int64
			V1 bool
		} { var __t210 struct {
			V0 int64
			V1 bool
		}; {
			if (value_93) < (int64(0)) {
				__t210 = struct {
					V0 int64
					V1 bool
				}{int64(0), false}
				goto end_branch_210
			}
		}; {
			__t210 = struct {
				V0 int64
				V1 bool
			}{value_93, true}
		}; end_branch_210:
		return __t210 }, []int64{int64(1), int64(-1), int64(2)})
		_ = __local_var_93_209
		var __t212 string
		if __local_var_93_209 != nil {
			__t212 = gopurs_runtime.ConcatString3("Expected: Nothing\x0aActual:   (Just ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray((__local_var_93_209).V0)).StrVal(), ")")
		} else {
			__t212 = "Expected: Nothing\x0aActual:   Nothing"
		}
		message_94_211 := __t212
		result_95_213 := (__local_var_93_209 == nil)
		_ = result_95_213
		__local_var_96_214 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_94_211))
		_ = __local_var_96_214
		var __t217 gopurs_runtime.Value
		if (result_95_213) != (true) {
			__t217 = gopurs_runtime.Apply(__local_var_96_214, gopurs_runtime.Value{})
		} else {
			__t217 = Get_Data_Unit_unit()
		}
		_unused21_97_216 := __t217
		_ = _unused21_97_216
		__ffi_effect_arg_219 := message_94_211
		__ffi_effect_arg_220 := result_95_213
		_unused191_97_215 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_219, __ffi_effect_arg_220)
		_ = _unused191_97_215
		__ffi_effect_arg_222 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_222)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2327969801_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_3065610408]{1, gopurs_runtime.Func2(func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_5, "value").IntVal) == (gopurs_runtime.RecordGet(rb_6, "value").IntVal))
		})})))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2327969801_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_3065610408]{1, gopurs_runtime.Func2(func(ra_30 gopurs_runtime.Value, rb_31 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_30, "value").IntVal) == (gopurs_runtime.RecordGet(rb_31, "value").IntVal))
		})})))})
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2327969801_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_3065610408]{1, gopurs_runtime.Func2(func(ra_49 gopurs_runtime.Value, rb_50 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_49, "value").IntVal) == (gopurs_runtime.RecordGet(rb_50, "value").IntVal))
		})})))})
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_7
}

var cache_Main___cached_dict_8 gopurs_runtime.Value
var once_Main___cached_dict_8 sync.Once

func Get_Main___cached_dict_8() gopurs_runtime.Value {
	once_Main___cached_dict_8.Do(func() {
		cache_Main___cached_dict_8 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2327969801_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_3065610408]{1, gopurs_runtime.Func2(func(ra_56 gopurs_runtime.Value, rb_57 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_56, "value").IntVal) == (gopurs_runtime.RecordGet(rb_57, "value").IntVal))
		})})))})
	})
	return cache_Main___cached_dict_8
}

var cache_Main___cached_dict_9 gopurs_runtime.Value
var once_Main___cached_dict_9 sync.Once

func Get_Main___cached_dict_9() gopurs_runtime.Value {
	once_Main___cached_dict_9.Do(func() {
		cache_Main___cached_dict_9 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_9
}

var cache_Main___cached_dict_10 gopurs_runtime.Value
var once_Main___cached_dict_10 sync.Once

func Get_Main___cached_dict_10() gopurs_runtime.Value {
	once_Main___cached_dict_10.Do(func() {
		cache_Main___cached_dict_10 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2327969801_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_3065610408]{1, gopurs_runtime.Func2(func(ra_69 gopurs_runtime.Value, rb_70 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_69, "value").IntVal) == (gopurs_runtime.RecordGet(rb_70, "value").IntVal))
		})})))})
	})
	return cache_Main___cached_dict_10
}

var cache_Main___cached_dict_11 gopurs_runtime.Value
var once_Main___cached_dict_11 sync.Once

func Get_Main___cached_dict_11() gopurs_runtime.Value {
	once_Main___cached_dict_11.Do(func() {
		cache_Main___cached_dict_11 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_11
}

var cache_Main___cached_dict_12 gopurs_runtime.Value
var once_Main___cached_dict_12 sync.Once

func Get_Main___cached_dict_12() gopurs_runtime.Value {
	once_Main___cached_dict_12.Do(func() {
		cache_Main___cached_dict_12 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2327969801_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_3065610408]{1, gopurs_runtime.Func2(func(ra_83 gopurs_runtime.Value, rb_84 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_83, "value").IntVal) == (gopurs_runtime.RecordGet(rb_84, "value").IntVal))
		})})))})
	})
	return cache_Main___cached_dict_12
}

var cache_Main___cached_dict_13 gopurs_runtime.Value
var once_Main___cached_dict_13 sync.Once

func Get_Main___cached_dict_13() gopurs_runtime.Value {
	once_Main___cached_dict_13.Do(func() {
		cache_Main___cached_dict_13 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_13
}

func Call_Main_track(calls_0 gopurs_runtime.Value, value_1 int64) int64 {
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		concatArr_arg_2 := refMod_cur_1
		concatArr_arg_3 := []int64{value_1}
		refMod_st_1.Val = gopurs_runtime.IntArray(func() []int64 {
			concatNat_l_4 := gopurs_runtime.BorrowIntArray(concatArr_arg_2)
			concatNat_r_4 := concatArr_arg_3
			if len(concatNat_l_4) == 0 {
				return concatNat_r_4
			}
			if len(concatNat_r_4) == 0 {
				return concatNat_l_4
			}
			concatNat_out_4 := make([]int64, len(concatNat_l_4)+len(concatNat_r_4))
			copy(concatNat_out_4, concatNat_l_4)
			copy(concatNat_out_4[len(concatNat_l_4):], concatNat_r_4)
			return concatNat_out_4
		}())
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return gopurs_runtime.Int(value_1)
	})).IntVal
}

func Call_Main_run(calls_0 gopurs_runtime.Value, values_1 []int64) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	traverseEither_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
	_ = traverseEither_arg_0
	traverseEither_arg_1 := Get_Data_Either_applicativeEither()
	_ = traverseEither_arg_1
	traverseEither_arg_4 := func(value_2 int64) struct {
		V0 string
		V1 GRec_Main_3065610408
		V2 bool
	} { observed_3_2 := Call_Main_track(calls_0, value_2); _ = observed_3_2; {
		if (observed_3_2) < (int64(0)) {
			return struct {
				V0 string
				V1 GRec_Main_3065610408
				V2 bool
			}{Data_Show_ShowIntImpl(observed_3_2), GRec_Main_3065610408{}, false}
		}
	}; {
		return struct {
			V0 string
			V1 GRec_Main_3065610408
			V2 bool
		}{"", GRec_Main_3065610408{gopurs_runtime.IntMulGuardedLeft(observed_3_2, int64(2), (int64(1))<<(52))}, true}
	} }
	_ = traverseEither_arg_4
	traverseEither_arg_5 := values_1
	_ = traverseEither_arg_5
	return func() struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	} { _v := func() gopurs_runtime.Value {
		traverseEither_values_6 := traverseEither_arg_5
		traverseEither_output_6 := make([]gopurs_runtime.Value, len(traverseEither_values_6))
		traverseEither_firstError_6 := gopurs_runtime.Value{}
		traverseEither_failed_6 := false
		for traverseEither_index_6, traverseEither_value_6 := range traverseEither_values_6 {
			traverseEither_result_6 := traverseEither_arg_4(traverseEither_value_6)
			if traverseEither_result_6.V2 {
				traverseEither_output_6[traverseEither_index_6] = func() gopurs_runtime.Value {
					orig := traverseEither_result_6.V1
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
				}()
			} else {
				if !(traverseEither_result_6.V2) {
					if !(traverseEither_failed_6) {
						traverseEither_firstError_6 = func() gopurs_runtime.Value {
							_v := traverseEither_result_6
							if _v.V2 {
								return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
									orig := _v.V1
									_ = orig
									return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
								}()})}
							}
							return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
						}()
						traverseEither_failed_6 = true
					}
				} else {
					panic("Failed pattern match")
				}
			}
		}
		if traverseEither_failed_6 {
			return traverseEither_firstError_6
		}
		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_6)}))}
	}(); if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
		return struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		}{V0: "", V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
	}; if _v.UnsafePtr == nil {
		return struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		}{}
	}; return struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0.StrVal(), V1: gopurs_runtime.Value{}, V2: false} }()
}

func Call_Main_produced(calls_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		concatArr_arg_2 := refMod_cur_1
		concatArr_arg_3 := []int64{int64(200)}
		refMod_st_1.Val = gopurs_runtime.IntArray(func() []int64 {
			concatNat_l_4 := gopurs_runtime.BorrowIntArray(concatArr_arg_2)
			concatNat_r_4 := concatArr_arg_3
			if len(concatNat_l_4) == 0 {
				return concatNat_r_4
			}
			if len(concatNat_r_4) == 0 {
				return concatNat_l_4
			}
			concatNat_out_4 := make([]int64, len(concatNat_l_4)+len(concatNat_r_4))
			copy(concatNat_out_4, concatNat_l_4)
			copy(concatNat_out_4[len(concatNat_l_4):], concatNat_r_4)
			return concatNat_out_4
		}())
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return gopurs_runtime.Func(func(value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(Call_Main_track(calls_0, value_3.IntVal)))}))}
		})
	}))
}

func Call_Main_input(calls_0 gopurs_runtime.Value) []int64 {
	return gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		concatArr_arg_2 := refMod_cur_1
		concatArr_arg_3 := []int64{int64(300)}
		refMod_st_1.Val = gopurs_runtime.IntArray(func() []int64 {
			concatNat_l_4 := gopurs_runtime.BorrowIntArray(concatArr_arg_2)
			concatNat_r_4 := concatArr_arg_3
			if len(concatNat_l_4) == 0 {
				return concatNat_r_4
			}
			if len(concatNat_r_4) == 0 {
				return concatNat_l_4
			}
			concatNat_out_4 := make([]int64, len(concatNat_l_4)+len(concatNat_r_4))
			copy(concatNat_out_4, concatNat_l_4)
			copy(concatNat_out_4[len(concatNat_l_4):], concatNat_r_4)
			return concatNat_out_4
		}())
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return gopurs_runtime.IntArray([]int64{int64(4), int64(5)})
	})))
}

func Call_Main_generic__3775999052___gopurs_valarr_1_u8(__eta_norm_1_0 func(int64) struct {
	V0 int64
	V1 bool
}, __eta_norm_0_1 []byte) *Constructor_Data_Maybe_Just[[]int64] {
	traverseMaybe_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
	_ = traverseMaybe_arg_0
	traverseMaybe_arg_2 := __eta_norm_1_0
	_ = traverseMaybe_arg_2
	traverseMaybe_arg_3 := __eta_norm_0_1
	_ = traverseMaybe_arg_3
	traverseMaybe_values_4 := traverseMaybe_arg_3
	traverseMaybe_output_4 := make([]int64, len(traverseMaybe_values_4))
	traverseMaybe_failed_4 := false
	for traverseMaybe_index_4, _va_v8 := range traverseMaybe_values_4 {
		traverseMaybe_value_4 := int64(_va_v8)
		traverseMaybe_result_4 := traverseMaybe_arg_2(traverseMaybe_value_4)
		if traverseMaybe_result_4.V1 {
			traverseMaybe_output_4[traverseMaybe_index_4] = traverseMaybe_result_4.V0
		} else {
			if !(traverseMaybe_result_4.V1) {
				traverseMaybe_failed_4 = true
			} else {
				panic("Failed pattern match")
			}
		}
	}
	if traverseMaybe_failed_4 {
		return (*Constructor_Data_Maybe_Just[[]int64])(nil)
	}
	return (&Constructor_Data_Maybe_Just[[]int64]{1, traverseMaybe_output_4})
}

func Call_Main_generic__3775999052___gopurs_valarr_1_i32(__eta_norm_1_0 func(int64) struct {
	V0 int64
	V1 bool
}, __eta_norm_0_1 []int32) *Constructor_Data_Maybe_Just[[]int64] {
	traverseMaybe_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
	_ = traverseMaybe_arg_0
	traverseMaybe_arg_2 := __eta_norm_1_0
	_ = traverseMaybe_arg_2
	traverseMaybe_arg_3 := __eta_norm_0_1
	_ = traverseMaybe_arg_3
	traverseMaybe_values_4 := traverseMaybe_arg_3
	traverseMaybe_output_4 := make([]int64, len(traverseMaybe_values_4))
	traverseMaybe_failed_4 := false
	for traverseMaybe_index_4, _va_v32 := range traverseMaybe_values_4 {
		traverseMaybe_value_4 := int64(_va_v32)
		traverseMaybe_result_4 := traverseMaybe_arg_2(traverseMaybe_value_4)
		if traverseMaybe_result_4.V1 {
			traverseMaybe_output_4[traverseMaybe_index_4] = traverseMaybe_result_4.V0
		} else {
			if !(traverseMaybe_result_4.V1) {
				traverseMaybe_failed_4 = true
			} else {
				panic("Failed pattern match")
			}
		}
	}
	if traverseMaybe_failed_4 {
		return (*Constructor_Data_Maybe_Just[[]int64])(nil)
	}
	return (&Constructor_Data_Maybe_Just[[]int64]{1, traverseMaybe_output_4})
}

func Call_Main_generic__3775999052___gopurs_valarr_1_val(__eta_norm_1_0 func(int64) struct {
	V0 int64
	V1 bool
}, __eta_norm_0_1 []gopurs_runtime.Value) *Constructor_Data_Maybe_Just[[]int64] {
	traverseMaybe_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
	_ = traverseMaybe_arg_0
	traverseMaybe_arg_2 := __eta_norm_1_0
	_ = traverseMaybe_arg_2
	traverseMaybe_arg_3 := __eta_norm_0_1
	_ = traverseMaybe_arg_3
	traverseMaybe_values_4 := traverseMaybe_arg_3
	traverseMaybe_output_4 := make([]int64, len(traverseMaybe_values_4))
	traverseMaybe_failed_4 := false
	for traverseMaybe_index_4, _va_vv := range traverseMaybe_values_4 {
		traverseMaybe_value_4 := _va_vv.IntVal
		traverseMaybe_result_4 := traverseMaybe_arg_2(traverseMaybe_value_4)
		if traverseMaybe_result_4.V1 {
			traverseMaybe_output_4[traverseMaybe_index_4] = traverseMaybe_result_4.V0
		} else {
			if !(traverseMaybe_result_4.V1) {
				traverseMaybe_failed_4 = true
			} else {
				panic("Failed pattern match")
			}
		}
	}
	if traverseMaybe_failed_4 {
		return (*Constructor_Data_Maybe_Just[[]int64])(nil)
	}
	return (&Constructor_Data_Maybe_Just[[]int64]{1, traverseMaybe_output_4})
}

func Call_Main_generic__3775999052___gopurs_valarr_1(__eta_norm_1_0 func(int64) struct {
	V0 int64
	V1 bool
}, __eta_norm_0_1 gopurs_runtime.Value) *Constructor_Data_Maybe_Just[[]int64] {
	if __eta_norm_0_1.Type == gopurs_runtime.TypeByteArray {
		return Call_Main_generic__3775999052___gopurs_valarr_1_u8(__eta_norm_1_0, gopurs_runtime.ByteSlice(__eta_norm_0_1))
	}
	if __eta_norm_0_1.Type == gopurs_runtime.TypeInt32Array {
		return Call_Main_generic__3775999052___gopurs_valarr_1_i32(__eta_norm_1_0, gopurs_runtime.Int32Slice(__eta_norm_0_1))
	}
	if __eta_norm_0_1.Type == gopurs_runtime.TypeIntArray {
		return Call_Main_generic__3775999052(__eta_norm_1_0, gopurs_runtime.Int64Slice(__eta_norm_0_1))
	}
	return Call_Main_generic__3775999052___gopurs_valarr_1_val(__eta_norm_1_0, gopurs_runtime.ValueSlice(__eta_norm_0_1))
}

func Call_Main_generic__3775999052(__eta_norm_1_0 func(int64) struct {
	V0 int64
	V1 bool
}, __eta_norm_0_1 []int64) *Constructor_Data_Maybe_Just[[]int64] {
	traverseMaybe_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
	_ = traverseMaybe_arg_0
	traverseMaybe_arg_2 := __eta_norm_1_0
	_ = traverseMaybe_arg_2
	traverseMaybe_arg_3 := __eta_norm_0_1
	_ = traverseMaybe_arg_3
	traverseMaybe_values_4 := traverseMaybe_arg_3
	traverseMaybe_output_4 := make([]int64, len(traverseMaybe_values_4))
	traverseMaybe_failed_4 := false
	for traverseMaybe_index_4, traverseMaybe_value_4 := range traverseMaybe_values_4 {
		traverseMaybe_result_4 := traverseMaybe_arg_2(traverseMaybe_value_4)
		if traverseMaybe_result_4.V1 {
			traverseMaybe_output_4[traverseMaybe_index_4] = traverseMaybe_result_4.V0
		} else {
			if !(traverseMaybe_result_4.V1) {
				traverseMaybe_failed_4 = true
			} else {
				panic("Failed pattern match")
			}
		}
	}
	if traverseMaybe_failed_4 {
		return (*Constructor_Data_Maybe_Just[[]int64])(nil)
	}
	return (&Constructor_Data_Maybe_Just[[]int64]{1, traverseMaybe_output_4})
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}, cold_arg_1 *Constructor_Data_Eq_Eq[[]GRec_Main_3065610408]) bool {
	return (cold_arg_0.V2) && ((gopurs_runtime.Apply2(cold_arg_1.V0, cold_arg_0.V1, func() gopurs_runtime.Value {
		arr := []struct {
			P_value int64
		}{struct {
			P_value int64
		}{int64(6)}, struct {
			P_value int64
		}{int64(14)}, struct {
			P_value int64
		}{int64(4)}, struct {
			P_value int64
		}{int64(18)}}
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_1(cold_arg_0 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}, cold_arg_1 *Constructor_Data_Eq_Eq[[]GRec_Main_3065610408]) bool {
	return (cold_arg_0.V2) && ((gopurs_runtime.Apply2(cold_arg_1.V0, cold_arg_0.V1, func() gopurs_runtime.Value {
		arr := []struct {
			P_value int64
		}{}
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value, cold_arg_1 *Constructor_Data_Eq_Eq[[]GRec_Main_3065610408]) bool {
	return (cold_arg_0.Type == 9 && cold_arg_0.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_1.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0, func() gopurs_runtime.Value {
		arr := []struct {
			P_value int64
		}{struct {
			P_value int64
		}{int64(6)}}
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 gopurs_runtime.Value, cold_arg_1 *Constructor_Data_Eq_Eq[[]GRec_Main_3065610408]) bool {
	return (cold_arg_0.Type == 9 && cold_arg_0.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_1.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0, func() gopurs_runtime.Value {
		arr := []struct {
			P_value int64
		}{struct {
			P_value int64
		}{int64(7)}}
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_4(cold_arg_0 gopurs_runtime.Value, cold_arg_1 *Constructor_Data_Eq_Eq[[]GRec_Main_3065610408]) bool {
	return (cold_arg_0.Type == 9 && cold_arg_0.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_1.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0, func() gopurs_runtime.Value {
		arr := []struct {
			P_value int64
		}{struct {
			P_value int64
		}{int64(4)}, struct {
			P_value int64
		}{int64(5)}}
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_5(cold_arg_0 gopurs_runtime.Value, cold_arg_1 *Constructor_Data_Eq_Eq[[]GRec_Main_3065610408]) bool {
	return (cold_arg_0.Type == 9 && cold_arg_0.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_1.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0, func() gopurs_runtime.Value {
		arr := []struct {
			P_value int64
		}{struct {
			P_value int64
		}{int64(10)}}
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_6(cold_arg_0 *Constructor_Data_Maybe_Just[[]int64], cold_arg_1 *Constructor_Data_Eq_Eq[[]int64]) bool {
	return (cold_arg_0 != nil) && ((gopurs_runtime.Apply2(cold_arg_1.V0, gopurs_runtime.IntArray((cold_arg_0).V0), gopurs_runtime.IntArray([]int64{int64(2), int64(3)})).IntVal) != (0))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1439734649_649684152(in *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) *Constructor_Control_Applicative_Applicative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Control_Applicative_Applicative[*Constructor_Data_Maybe_Just[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Main_1495236409_3094389156(in *Constructor_Data_Maybe_Just[[]int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.IntArray(in.V0)
	return out
}

func Rebox_Main_2327969801_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_3065610408]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_378698611(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_625336239(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]GRec_Main_3065610408] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]struct {
		P_value int64
	}])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("value")
