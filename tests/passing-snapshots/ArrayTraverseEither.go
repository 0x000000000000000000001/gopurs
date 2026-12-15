package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3065610408 = struct {
	P_value int64
}

var cache_Main_traverse gopurs_runtime.Value
var once_Main_traverse sync.Once

func Get_Main_traverse() gopurs_runtime.Value {
	once_Main_traverse.Do(func() {
		cache_Main_traverse = Call_Data_Traversable_traverse(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()))
	})
	return cache_Main_traverse
}

var cache_Main_valueIsSymbol gopurs_runtime.Value
var once_Main_valueIsSymbol sync.Once

func Get_Main_valueIsSymbol() gopurs_runtime.Value {
	once_Main_valueIsSymbol.Do(func() {
		cache_Main_valueIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("value", 5)
		}))
	})
	return cache_Main_valueIsSymbol
}

var cache_Main_eqEither gopurs_runtime.Value
var once_Main_eqEither sync.Once

func Get_Main_eqEither() gopurs_runtime.Value {
	once_Main_eqEither.Do(func() {
		cache_Main_eqEither = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if x_1.Type == 9 && x_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Bool((y_2.Type == 9 && y_2.IntVal == 3711209382) && (((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.StrVal()) == ((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.StrVal())))
						goto end_branch_1
					}
				}
				__t1 = Call_Main___gopurs_cold_branch_0(__local_var_0_0, x_1, y_2)
			end_branch_1:
				return __t1
			})}))}
		}()
	})
	return cache_Main_eqEither
}

var cache_Main_showEither gopurs_runtime.Value
var once_Main_showEither sync.Once

func Get_Main_showEither() gopurs_runtime.Value {
	once_Main_showEither.Do(func() {
		cache_Main_showEither = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 3711209382 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0.StrVal()), ")"))
						goto end_branch_1
					}
				}
				{
					if v_1.Type == 9 && v_1.IntVal == 2465973597 {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_0_0, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})}))}
		}()
	})
	return cache_Main_showEither
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main_showArray
}

var cache_Main_eqMaybe gopurs_runtime.Value
var once_Main_eqMaybe sync.Once

func Get_Main_eqMaybe() gopurs_runtime.Value {
	once_Main_eqMaybe.Do(func() {
		cache_Main_eqMaybe = func() gopurs_runtime.Value {
			__local_var_0_0 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1888010770_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[[]int64]]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if x_1.Type == 9 && x_1.IntVal == 930809136 && x_1.UnsafePtr == nil {
						__t1 = gopurs_runtime.Bool((y_2.Type == 9 && y_2.IntVal == 930809136 && y_2.UnsafePtr == nil))
						goto end_branch_1
					}
				}
				__t1 = Call_Main___gopurs_cold_branch_1(__local_var_0_0, x_1, y_2)
			end_branch_1:
				return __t1
			})})))}
		}()
	})
	return cache_Main_eqMaybe
}

var cache_Main_showMaybe gopurs_runtime.Value
var once_Main_showMaybe sync.Once

func Get_Main_showMaybe() gopurs_runtime.Value {
	once_Main_showMaybe.Do(func() {
		cache_Main_showMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2682098930_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[[]int64]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_0.UnsafePtr).V0).StrVal(), ")"))
					goto end_branch_0
				}
			}
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_showMaybe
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

func Get_Main_produced() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_produced)
}

func Get_Main_input() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(calls_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.IntArray(Call_Main_input(calls_0_box))
	})
}

func Get_Main_generic() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictApplicative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_generic(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box))
	})
}

//go:noinline
func Get_Main_generic__3775999052() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_1495236409_3094389156(Call_Main_generic__3775999052(func(boxedFn gopurs_runtime.Value) func(int64) struct {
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
		}{V0: int64(0), V1: false} }() } }(__eta_norm_1_0_box), gopurs_runtime.UnboxIntArray(__eta_norm_0_1_box))))}
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		calls_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		__local_var_2_1 := []struct {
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
		_ = __local_var_2_1
		__local_var_3_2 := Call_Main_run(calls_1_0, []int64{int64(3), int64(7), int64(2), int64(9)})
		_ = __local_var_3_2
		var __local_var_4_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
		_ = __local_var_4_3
		var __t5 bool
		{
			if !(__local_var_3_2.V2) {
				__t5 = false
				goto end_branch_5
			}
		}
		__t5 = Call_Main___gopurs_cold_branch_2(__local_var_2_1, __local_var_3_2, __local_var_4_3)
	end_branch_5:
		result_5_4 := __t5
		_ = result_5_4
		__local_var_6_6 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_6_6
		var __t8 string
		if !(__local_var_3_2.V2) {
			__t8 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_3_2.V0), ")")
		} else {
			__t8 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_6_6, "show"), __local_var_3_2.V1).StrVal(), ")")
		}
		message_7_7 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := __local_var_2_1
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t8)
		__local_var_8_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_7))
		_ = __local_var_8_9
		var __t12 gopurs_runtime.Value
		if (result_5_4) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_8_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_11 := __t12
		_ = _dollar___unused_9_11
		__ffi_effect_arg_14 := message_7_7
		__ffi_effect_arg_15 := result_5_4
		_dollar___unused_9_10 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _dollar___unused_9_10
		refRd_st_18 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		actual_10_17 := refRd_val_18
		__local_var_11_19 := []int64{int64(3), int64(7), int64(2), int64(9)}
		arrayEq_arg_21 := actual_10_17
		_ = arrayEq_arg_21
		arrayEq_arg_22 := __local_var_11_19
		_ = arrayEq_arg_22
		result_12_20 := func() bool {
			arrayEq_leftValue := arrayEq_arg_21
			arrayEq_rightValue := arrayEq_arg_22
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_12_20
		message_13_23 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_11_19)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_10_17).StrVal())
		__local_var_14_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_23))
		_ = __local_var_14_24
		var __t26 gopurs_runtime.Value
		if (result_12_20) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_14_24, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_25 := __t26
		_ = _dollar___unused_15_25
		__ffi_effect_arg_28 := message_13_23
		__ffi_effect_arg_29 := result_12_20
		_dollar___unused_10_16 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _dollar___unused_10_16
		refWr_st_31 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_31.Mu.Lock()
		refWr_st_31.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_31.Mu.Unlock()
		__local_var_12_32 := Call_Main_run(calls_1_0, []int64{int64(3), int64(-1), int64(8), int64(-2), int64(9)})
		result_13_33 := (!(__local_var_12_32.V2)) && ((__local_var_12_32.V0) == ("-1"))
		_ = result_13_33
		__local_var_14_34 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_14_34
		var __t36 string
		if !(__local_var_12_32.V2) {
			__t36 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_12_32.V0), ")")
		} else {
			__t36 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_14_34, "show"), __local_var_12_32.V1).StrVal(), ")")
		}
		message_15_35 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl("-1"), ")\x0aActual:   ", __t36)
		__local_var_16_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_35))
		_ = __local_var_16_37
		var __t40 gopurs_runtime.Value
		if (result_13_33) != (true) {
			__t40 = gopurs_runtime.Apply(__local_var_16_37, gopurs_runtime.Value{})
		} else {
			__t40 = Get_Data_Unit_unit()
		}
		_dollar___unused_17_39 := __t40
		_ = _dollar___unused_17_39
		__ffi_effect_arg_42 := message_15_35
		__ffi_effect_arg_43 := result_13_33
		_dollar___unused_17_38 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_42, __ffi_effect_arg_43)
		_ = _dollar___unused_17_38
		refRd_st_46 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_46.Mu.Lock()
		refRd_val_46 := refRd_st_46.Val
		refRd_st_46.Mu.Unlock()
		actual_18_45 := refRd_val_46
		__local_var_19_47 := []int64{int64(3), int64(-1), int64(8), int64(-2), int64(9)}
		arrayEq_arg_49 := actual_18_45
		_ = arrayEq_arg_49
		arrayEq_arg_50 := __local_var_19_47
		_ = arrayEq_arg_50
		result_20_48 := func() bool {
			arrayEq_leftValue := arrayEq_arg_49
			arrayEq_rightValue := arrayEq_arg_50
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_20_48
		message_21_51 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_19_47)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_18_45).StrVal())
		__local_var_22_52 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_51))
		_ = __local_var_22_52
		var __t54 gopurs_runtime.Value
		if (result_20_48) != (true) {
			__t54 = gopurs_runtime.Apply(__local_var_22_52, gopurs_runtime.Value{})
		} else {
			__t54 = Get_Data_Unit_unit()
		}
		_dollar___unused_23_53 := __t54
		_ = _dollar___unused_23_53
		__ffi_effect_arg_56 := message_21_51
		__ffi_effect_arg_57 := result_20_48
		_dollar___unused_18_44 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_56, __ffi_effect_arg_57)
		_ = _dollar___unused_18_44
		refWr_st_59 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_59.Mu.Lock()
		refWr_st_59.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_59.Mu.Unlock()
		__local_var_20_60 := Call_Main_run(calls_1_0, []int64{})
		_ = __local_var_20_60
		var __local_var_21_61 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = __local_var_21_61
		var __t63 bool
		{
			if !(__local_var_20_60.V2) {
				__t63 = false
				goto end_branch_63
			}
		}
		__t63 = Call_Main___gopurs_cold_branch_3(__local_var_20_60, __local_var_21_61)
	end_branch_63:
		result_22_62 := __t63
		_ = result_22_62
		__local_var_23_64 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_23_64
		var __t66 string
		if !(__local_var_20_60.V2) {
			__t66 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_20_60.V0), ")")
		} else {
			__t66 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_23_64, "show"), __local_var_20_60.V1).StrVal(), ")")
		}
		message_24_65 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := []struct {
				P_value int64
			}{}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t66)
		__local_var_25_67 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_65))
		_ = __local_var_25_67
		var __t70 gopurs_runtime.Value
		if (result_22_62) != (true) {
			__t70 = gopurs_runtime.Apply(__local_var_25_67, gopurs_runtime.Value{})
		} else {
			__t70 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_69 := __t70
		_ = _dollar___unused_26_69
		__ffi_effect_arg_72 := message_24_65
		__ffi_effect_arg_73 := result_22_62
		_dollar___unused_26_68 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_72, __ffi_effect_arg_73)
		_ = _dollar___unused_26_68
		refRd_st_76 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_76.Mu.Lock()
		refRd_val_76 := refRd_st_76.Val
		refRd_st_76.Mu.Unlock()
		actual_27_75 := refRd_val_76
		arrayEq_arg_78 := actual_27_75
		_ = arrayEq_arg_78
		arrayEq_arg_79 := []int64{}
		_ = arrayEq_arg_79
		result_28_77 := func() bool {
			arrayEq_leftValue := arrayEq_arg_78
			arrayEq_rightValue := arrayEq_arg_79
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_28_77
		message_29_80 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_27_75).StrVal())
		__local_var_30_81 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_80))
		_ = __local_var_30_81
		var __t83 gopurs_runtime.Value
		if (result_28_77) != (true) {
			__t83 = gopurs_runtime.Apply(__local_var_30_81, gopurs_runtime.Value{})
		} else {
			__t83 = Get_Data_Unit_unit()
		}
		_dollar___unused_31_82 := __t83
		_ = _dollar___unused_31_82
		__ffi_effect_arg_85 := message_29_80
		__ffi_effect_arg_86 := result_28_77
		_dollar___unused_27_74 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_85, __ffi_effect_arg_86)
		_ = _dollar___unused_27_74
		traverseEither_arg_88 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
		_ = traverseEither_arg_88
		traverseEither_arg_89 := Get_Data_Either_applicativeEither()
		_ = traverseEither_arg_89
		traverseEither_arg_90 := Call_Main_produced(calls_1_0)
		_ = traverseEither_arg_90
		held_28_87 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(traverseEither_input_91 gopurs_runtime.Value) gopurs_runtime.Value {
			traverseEither_values_91 := gopurs_runtime.ArrayValues(traverseEither_input_91)
			traverseEither_output_91 := make([]gopurs_runtime.Value, len(traverseEither_values_91))
			traverseEither_firstError_91 := gopurs_runtime.Value{}
			traverseEither_failed_91 := false
			for traverseEither_index_91, traverseEither_value_91 := range traverseEither_values_91 {
				traverseEither_result_91 := gopurs_runtime.Apply(traverseEither_arg_90, traverseEither_value_91)
				if traverseEither_result_91.Type == 9 && traverseEither_result_91.IntVal == 2465973597 {
					traverseEither_output_91[traverseEither_index_91] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_91.UnsafePtr).V0
				} else {
					if traverseEither_result_91.Type == 9 && traverseEither_result_91.IntVal == 3711209382 {
						if !(traverseEither_failed_91) {
							traverseEither_firstError_91 = traverseEither_result_91
							traverseEither_failed_91 = true
						}
					} else {
						panic("Failed pattern match")
					}
				}
			}
			if traverseEither_failed_91 {
				return traverseEither_firstError_91
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_91)}))}
		}))
		_ = held_28_87
		refRd_st_94 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_94.Mu.Lock()
		refRd_val_94 := refRd_st_94.Val
		refRd_st_94.Mu.Unlock()
		actual_29_93 := refRd_val_94
		__local_var_30_95 := []int64{int64(200)}
		arrayEq_arg_97 := actual_29_93
		_ = arrayEq_arg_97
		arrayEq_arg_98 := __local_var_30_95
		_ = arrayEq_arg_98
		result_31_96 := func() bool {
			arrayEq_leftValue := arrayEq_arg_97
			arrayEq_rightValue := arrayEq_arg_98
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_31_96
		message_32_99 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_30_95)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_29_93).StrVal())
		__local_var_33_100 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_32_99))
		_ = __local_var_33_100
		var __t102 gopurs_runtime.Value
		if (result_31_96) != (true) {
			__t102 = gopurs_runtime.Apply(__local_var_33_100, gopurs_runtime.Value{})
		} else {
			__t102 = Get_Data_Unit_unit()
		}
		_dollar___unused_34_101 := __t102
		_ = _dollar___unused_34_101
		__ffi_effect_arg_104 := message_32_99
		__ffi_effect_arg_105 := result_31_96
		_dollar___unused_29_92 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
		_ = _dollar___unused_29_92
		refRd_st_107 := gopurs_runtime.AsEffectRef(held_28_87)
		refRd_st_107.Mu.Lock()
		refRd_val_107 := refRd_st_107.Val
		refRd_st_107.Mu.Unlock()
		callback_30_106 := refRd_val_107
		__local_var_31_108 := []struct {
			P_value int64
		}{struct {
			P_value int64
		}{int64(6)}}
		_ = __local_var_31_108
		__local_var_32_109 := gopurs_runtime.Apply(callback_30_106, gopurs_runtime.IntArray([]int64{int64(6)}))
		_ = __local_var_32_109
		var __local_var_33_110 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
		_ = __local_var_33_110
		var __t112 bool
		{
			if __local_var_32_109.Type == 9 && __local_var_32_109.IntVal == 3711209382 {
				__t112 = false
				goto end_branch_112
			}
		}
		__t112 = Call_Main___gopurs_cold_branch_4(__local_var_31_108, __local_var_32_109, __local_var_33_110)
	end_branch_112:
		result_34_111 := __t112
		_ = result_34_111
		__local_var_35_113 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_35_113
		var __t115 string
		{
			if __local_var_32_109.Type == 9 && __local_var_32_109.IntVal == 3711209382 {
				__t115 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_32_109.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_115
			}
		}
		{
			if __local_var_32_109.Type == 9 && __local_var_32_109.IntVal == 2465973597 {
				__t115 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_35_113, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_32_109.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_115
			}
		}
		{
			__t115 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_115:
		message_36_114 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := __local_var_31_108
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t115)
		__local_var_37_116 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_114))
		_ = __local_var_37_116
		var __t119 gopurs_runtime.Value
		if (result_34_111) != (true) {
			__t119 = gopurs_runtime.Apply(__local_var_37_116, gopurs_runtime.Value{})
		} else {
			__t119 = Get_Data_Unit_unit()
		}
		_dollar___unused_38_118 := __t119
		_ = _dollar___unused_38_118
		__ffi_effect_arg_121 := message_36_114
		__ffi_effect_arg_122 := result_34_111
		_dollar___unused_38_117 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_121, __ffi_effect_arg_122)
		_ = _dollar___unused_38_117
		__local_var_39_123 := []struct {
			P_value int64
		}{struct {
			P_value int64
		}{int64(7)}}
		_ = __local_var_39_123
		__local_var_40_124 := gopurs_runtime.Apply(callback_30_106, gopurs_runtime.IntArray([]int64{int64(7)}))
		_ = __local_var_40_124
		var __local_var_41_125 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
		_ = __local_var_41_125
		var __t127 bool
		{
			if __local_var_40_124.Type == 9 && __local_var_40_124.IntVal == 3711209382 {
				__t127 = false
				goto end_branch_127
			}
		}
		__t127 = Call_Main___gopurs_cold_branch_5(__local_var_39_123, __local_var_40_124, __local_var_41_125)
	end_branch_127:
		result_42_126 := __t127
		_ = result_42_126
		__local_var_43_128 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_43_128
		var __t130 string
		{
			if __local_var_40_124.Type == 9 && __local_var_40_124.IntVal == 3711209382 {
				__t130 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_40_124.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_130
			}
		}
		{
			if __local_var_40_124.Type == 9 && __local_var_40_124.IntVal == 2465973597 {
				__t130 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_43_128, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_40_124.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_130
			}
		}
		{
			__t130 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_130:
		message_44_129 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := __local_var_39_123
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t130)
		__local_var_45_131 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_129))
		_ = __local_var_45_131
		var __t134 gopurs_runtime.Value
		if (result_42_126) != (true) {
			__t134 = gopurs_runtime.Apply(__local_var_45_131, gopurs_runtime.Value{})
		} else {
			__t134 = Get_Data_Unit_unit()
		}
		_dollar___unused_46_133 := __t134
		_ = _dollar___unused_46_133
		__ffi_effect_arg_136 := message_44_129
		__ffi_effect_arg_137 := result_42_126
		_dollar___unused_46_132 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_136, __ffi_effect_arg_137)
		_ = _dollar___unused_46_132
		refRd_st_140 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_140.Mu.Lock()
		refRd_val_140 := refRd_st_140.Val
		refRd_st_140.Mu.Unlock()
		actual_47_139 := refRd_val_140
		__local_var_48_141 := []int64{int64(200), int64(6), int64(7)}
		arrayEq_arg_143 := actual_47_139
		_ = arrayEq_arg_143
		arrayEq_arg_144 := __local_var_48_141
		_ = arrayEq_arg_144
		result_49_142 := func() bool {
			arrayEq_leftValue := arrayEq_arg_143
			arrayEq_rightValue := arrayEq_arg_144
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_49_142
		message_50_145 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_48_141)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_47_139).StrVal())
		__local_var_51_146 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_145))
		_ = __local_var_51_146
		var __t148 gopurs_runtime.Value
		if (result_49_142) != (true) {
			__t148 = gopurs_runtime.Apply(__local_var_51_146, gopurs_runtime.Value{})
		} else {
			__t148 = Get_Data_Unit_unit()
		}
		_dollar___unused_52_147 := __t148
		_ = _dollar___unused_52_147
		__ffi_effect_arg_150 := message_50_145
		__ffi_effect_arg_151 := result_49_142
		_dollar___unused_47_138 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_150, __ffi_effect_arg_151)
		_ = _dollar___unused_47_138
		refWr_st_153 := gopurs_runtime.AsEffectRef(calls_1_0)
		refWr_st_153.Mu.Lock()
		refWr_st_153.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_153.Mu.Unlock()
		__local_var_49_154 := []struct {
			P_value int64
		}{struct {
			P_value int64
		}{int64(4)}, struct {
			P_value int64
		}{int64(5)}}
		_ = __local_var_49_154
		traverseEither_arg_156 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
		_ = traverseEither_arg_156
		traverseEither_arg_157 := Get_Data_Either_applicativeEither()
		_ = traverseEither_arg_157
		traverseEither_arg_158 := Call_Main_produced(calls_1_0)
		_ = traverseEither_arg_158
		traverseEither_arg_159 := Call_Main_input(calls_1_0)
		_ = traverseEither_arg_159
		__local_var_50_155 := func() gopurs_runtime.Value {
			traverseEither_values_160 := traverseEither_arg_159
			traverseEither_output_160 := make([]gopurs_runtime.Value, len(traverseEither_values_160))
			traverseEither_firstError_160 := gopurs_runtime.Value{}
			traverseEither_failed_160 := false
			for traverseEither_index_160, traverseEither_value_160 := range traverseEither_values_160 {
				traverseEither_result_160 := gopurs_runtime.Apply(traverseEither_arg_158, gopurs_runtime.Int(traverseEither_value_160))
				if traverseEither_result_160.Type == 9 && traverseEither_result_160.IntVal == 2465973597 {
					traverseEither_output_160[traverseEither_index_160] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_160.UnsafePtr).V0
				} else {
					if traverseEither_result_160.Type == 9 && traverseEither_result_160.IntVal == 3711209382 {
						if !(traverseEither_failed_160) {
							traverseEither_firstError_160 = traverseEither_result_160
							traverseEither_failed_160 = true
						}
					} else {
						panic("Failed pattern match")
					}
				}
			}
			if traverseEither_failed_160 {
				return traverseEither_firstError_160
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_160)}))}
		}()
		_ = __local_var_50_155
		var __local_var_51_161 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_5()))
		_ = __local_var_51_161
		var __t163 bool
		{
			if __local_var_50_155.Type == 9 && __local_var_50_155.IntVal == 3711209382 {
				__t163 = false
				goto end_branch_163
			}
		}
		__t163 = Call_Main___gopurs_cold_branch_6(__local_var_49_154, __local_var_50_155, __local_var_51_161)
	end_branch_163:
		result_52_162 := __t163
		_ = result_52_162
		__local_var_53_164 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_53_164
		var __t166 string
		{
			if __local_var_50_155.Type == 9 && __local_var_50_155.IntVal == 3711209382 {
				__t166 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_50_155.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_166
			}
		}
		{
			if __local_var_50_155.Type == 9 && __local_var_50_155.IntVal == 2465973597 {
				__t166 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_53_164, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_50_155.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_166
			}
		}
		{
			__t166 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_166:
		message_54_165 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := __local_var_49_154
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t166)
		__local_var_55_167 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_165))
		_ = __local_var_55_167
		var __t170 gopurs_runtime.Value
		if (result_52_162) != (true) {
			__t170 = gopurs_runtime.Apply(__local_var_55_167, gopurs_runtime.Value{})
		} else {
			__t170 = Get_Data_Unit_unit()
		}
		_dollar___unused_56_169 := __t170
		_ = _dollar___unused_56_169
		__ffi_effect_arg_172 := message_54_165
		__ffi_effect_arg_173 := result_52_162
		_dollar___unused_56_168 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_172, __ffi_effect_arg_173)
		_ = _dollar___unused_56_168
		refRd_st_176 := gopurs_runtime.AsEffectRef(calls_1_0)
		refRd_st_176.Mu.Lock()
		refRd_val_176 := refRd_st_176.Val
		refRd_st_176.Mu.Unlock()
		actual_57_175 := refRd_val_176
		__local_var_58_177 := []int64{int64(200), int64(300), int64(4), int64(5)}
		arrayEq_arg_179 := actual_57_175
		_ = arrayEq_arg_179
		arrayEq_arg_180 := __local_var_58_177
		_ = arrayEq_arg_180
		result_59_178 := func() bool {
			arrayEq_leftValue := arrayEq_arg_179
			arrayEq_rightValue := arrayEq_arg_180
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_59_178
		message_60_181 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_58_177)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), actual_57_175).StrVal())
		__local_var_61_182 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_181))
		_ = __local_var_61_182
		var __t184 gopurs_runtime.Value
		if (result_59_178) != (true) {
			__t184 = gopurs_runtime.Apply(__local_var_61_182, gopurs_runtime.Value{})
		} else {
			__t184 = Get_Data_Unit_unit()
		}
		_dollar___unused_62_183 := __t184
		_ = _dollar___unused_62_183
		__ffi_effect_arg_186 := message_60_181
		__ffi_effect_arg_187 := result_59_178
		_dollar___unused_57_174 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_186, __ffi_effect_arg_187)
		_ = _dollar___unused_57_174
		savedWorker_58_188 := gopurs_runtime.NewEffectRef(Get_Main_worker())
		refRd_st_190 := gopurs_runtime.AsEffectRef(savedWorker_58_188)
		refRd_st_190.Mu.Lock()
		refRd_val_190 := refRd_st_190.Val
		refRd_st_190.Mu.Unlock()
		useWorker_59_189 := refRd_val_190
		__local_var_60_191 := []struct {
			P_value int64
		}{struct {
			P_value int64
		}{int64(10)}}
		_ = __local_var_60_191
		__local_var_61_192 := gopurs_runtime.Apply2(useWorker_59_189, gopurs_runtime.Func(func(value_61 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, value_61)}))}
		}), gopurs_runtime.IntArray([]int64{int64(10)}))
		_ = __local_var_61_192
		var __local_var_62_193 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
		_ = __local_var_62_193
		var __t195 bool
		{
			if __local_var_61_192.Type == 9 && __local_var_61_192.IntVal == 3711209382 {
				__t195 = false
				goto end_branch_195
			}
		}
		__t195 = Call_Main___gopurs_cold_branch_7(__local_var_60_191, __local_var_61_192, __local_var_62_193)
	end_branch_195:
		result_63_194 := __t195
		_ = result_63_194
		__local_var_64_196 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
		_ = __local_var_64_196
		var __t198 string
		{
			if __local_var_61_192.Type == 9 && __local_var_61_192.IntVal == 3711209382 {
				__t198 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_61_192.UnsafePtr).V0.StrVal()), ")")
				goto end_branch_198
			}
		}
		{
			if __local_var_61_192.Type == 9 && __local_var_61_192.IntVal == 2465973597 {
				__t198 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(__local_var_64_196, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_61_192.UnsafePtr).V0).StrVal(), ")")
				goto end_branch_198
			}
		}
		{
			__t198 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_198:
		message_65_197 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"), func() gopurs_runtime.Value {
			arr := __local_var_60_191
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = func() gopurs_runtime.Value {
					orig := v
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), ")\x0aActual:   ", __t198)
		__local_var_66_199 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_65_197))
		_ = __local_var_66_199
		var __t202 gopurs_runtime.Value
		if (result_63_194) != (true) {
			__t202 = gopurs_runtime.Apply(__local_var_66_199, gopurs_runtime.Value{})
		} else {
			__t202 = Get_Data_Unit_unit()
		}
		_dollar___unused_67_201 := __t202
		_ = _dollar___unused_67_201
		__ffi_effect_arg_204 := message_65_197
		__ffi_effect_arg_205 := result_63_194
		_dollar___unused_67_200 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_204, __ffi_effect_arg_205)
		_ = _dollar___unused_67_200
		__local_var_68_206 := []int64{int64(2), int64(3)}
		_ = __local_var_68_206
		__local_var_69_207 := Call_Main_generic__3775999052(func(value_69 int64) struct {
			V0 int64
			V1 bool
		} { return struct {
			V0 int64
			V1 bool
		}{gopurs_runtime.IntAdd(value_69, int64(1)), true} }, []int64{int64(1), int64(2)})
		_ = __local_var_69_207
		__local_var_70_208 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
		_ = __local_var_70_208
		var __t210 bool
		{
			if __local_var_69_207 == nil {
				__t210 = false
				goto end_branch_210
			}
		}
		__t210 = Call_Main___gopurs_cold_branch_8(__local_var_68_206, __local_var_69_207, __local_var_70_208)
	end_branch_210:
		result_71_209 := __t210
		_ = result_71_209
		var __t212 string
		if __local_var_69_207 != nil {
			__t212 = gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray((__local_var_69_207).V0)).StrVal(), ")")
		} else {
			__t212 = "Nothing"
		}
		message_72_211 := gopurs_runtime.ConcatString4("Expected: (Just ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_68_206)).StrVal(), ")\x0aActual:   ", __t212)
		__local_var_73_213 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_72_211))
		_ = __local_var_73_213
		var __t216 gopurs_runtime.Value
		if (result_71_209) != (true) {
			__t216 = gopurs_runtime.Apply(__local_var_73_213, gopurs_runtime.Value{})
		} else {
			__t216 = Get_Data_Unit_unit()
		}
		_dollar___unused_74_215 := __t216
		_ = _dollar___unused_74_215
		__ffi_effect_arg_218 := message_72_211
		__ffi_effect_arg_219 := result_71_209
		_dollar___unused_74_214 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_218, __ffi_effect_arg_219)
		_ = _dollar___unused_74_214
		__local_var_75_220 := Call_Main_generic__3775999052(func(value_75 int64) struct {
			V0 int64
			V1 bool
		} { var __t221 struct {
			V0 int64
			V1 bool
		}; {
			if (value_75) < (int64(0)) {
				__t221 = struct {
					V0 int64
					V1 bool
				}{int64(0), false}
				goto end_branch_221
			}
		}; {
			__t221 = struct {
				V0 int64
				V1 bool
			}{value_75, true}
		}; end_branch_221:
		return __t221 }, []int64{int64(1), int64(-1), int64(2)})
		_ = __local_var_75_220
		__local_var_76_222 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
		_ = __local_var_76_222
		var __t225 bool
		{
			if __local_var_75_220 == nil {
				var __t_tag_224 struct {
					V0 gopurs_runtime.Value
					V1 bool
				} = struct {
					V0 gopurs_runtime.Value
					V1 bool
				}{gopurs_runtime.Value{}, false}
				_ = __t_tag_224
				__t225 = !(__t_tag_224.V1)
				goto end_branch_225
			}
		}
		__t225 = Call_Main___gopurs_cold_branch_9(__local_var_75_220, __local_var_76_222)
	end_branch_225:
		result_77_223 := __t225
		_ = result_77_223
		var __t229 string
		{
			var __t_tag_227 struct {
				V0 gopurs_runtime.Value
				V1 bool
			} = struct {
				V0 gopurs_runtime.Value
				V1 bool
			}{gopurs_runtime.Value{}, false}
			_ = __t_tag_227
			if __t_tag_227.V1 {
				__t229 = gopurs_runtime.ConcatString3("Expected: (Just ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), struct {
					V0 gopurs_runtime.Value
					V1 bool
				}{gopurs_runtime.Value{}, false}.V0).StrVal(), ")\x0aActual:   ")
				goto end_branch_229
			}
		}
		{
			var __t_tag_228 struct {
				V0 gopurs_runtime.Value
				V1 bool
			} = struct {
				V0 gopurs_runtime.Value
				V1 bool
			}{gopurs_runtime.Value{}, false}
			_ = __t_tag_228
			if !(__t_tag_228.V1) {
				__t229 = "Expected: Nothing\x0aActual:   "
				goto end_branch_229
			}
		}
		{
			__t229 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").StrVal()
		}
	end_branch_229:
		var __t230 string
		if __local_var_75_220 != nil {
			__t230 = gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray((__local_var_75_220).V0)).StrVal(), ")")
		} else {
			__t230 = "Nothing"
		}
		message_78_226 := gopurs_runtime.ConcatString(__t229, __t230)
		__local_var_79_231 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_78_226))
		_ = __local_var_79_231
		var __t234 gopurs_runtime.Value
		if (result_77_223) != (true) {
			__t234 = gopurs_runtime.Apply(__local_var_79_231, gopurs_runtime.Value{})
		} else {
			__t234 = Get_Data_Unit_unit()
		}
		_dollar___unused_80_233 := __t234
		_ = _dollar___unused_80_233
		__ffi_effect_arg_236 := message_78_226
		__ffi_effect_arg_237 := result_77_223
		_dollar___unused_80_232 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_236, __ffi_effect_arg_237)
		_ = _dollar___unused_80_232
		__ffi_effect_arg_239 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_239)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_0, "value").IntVal) == (gopurs_runtime.RecordGet(rb_1, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_4, "value").IntVal) == (gopurs_runtime.RecordGet(rb_5, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_21 gopurs_runtime.Value, rb_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_21, "value").IntVal) == (gopurs_runtime.RecordGet(rb_22, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_33 gopurs_runtime.Value, rb_34 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_33, "value").IntVal) == (gopurs_runtime.RecordGet(rb_34, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_41 gopurs_runtime.Value, rb_42 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_41, "value").IntVal) == (gopurs_runtime.RecordGet(rb_42, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_51 gopurs_runtime.Value, rb_52 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_51, "value").IntVal) == (gopurs_runtime.RecordGet(rb_52, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_62 gopurs_runtime.Value, rb_63 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_62, "value").IntVal) == (gopurs_runtime.RecordGet(rb_63, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_6
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value, cold_arg_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Bool((cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((cold_arg_2.Type == 9 && cold_arg_2.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_2.UnsafePtr).V0).IntVal) != (0))))
}

//go:noinline
func Call_Main___gopurs_cold_branch_1(cold_arg_0 *Constructor_Data_Eq_Eq[[]int64], cold_arg_1 gopurs_runtime.Value, cold_arg_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Bool((cold_arg_1.Type == 9 && cold_arg_1.IntVal == 930809136 && cold_arg_1.UnsafePtr != nil) && ((cold_arg_2.Type == 9 && cold_arg_2.IntVal == 930809136 && cold_arg_2.UnsafePtr != nil) && ((gopurs_runtime.Apply2(cold_arg_0.V0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(cold_arg_2.UnsafePtr).V0).IntVal) != (0))))
}

func Call_Main_track(calls_0 gopurs_runtime.Value, value_1 int64) int64 {
	refMod_ref_1 := calls_0
	__local_var_2_0 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{value_1}))
		refMod_val_1 := gopurs_runtime.Value{}
		refMod_st_1.Mu.Unlock()
		return refMod_val_1
	}
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_3_2 := __local_var_2_0(gopurs_runtime.Value{})
		_ = _dollar___unused_3_2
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
		}{"", GRec_Main_3065610408{func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(observed_3_2, int64(2))}, true}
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
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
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
									return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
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
	refMod_ref_1 := calls_0
	__local_var_1_0 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{int64(200)}))
		refMod_val_1 := gopurs_runtime.Value{}
		refMod_st_1.Mu.Unlock()
		return refMod_val_1
	}
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_2_2 := __local_var_1_0(gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		return gopurs_runtime.Func(func(value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(Call_Main_track(calls_0, value_3.IntVal)))}))}
		})
	}))
}

func Call_Main_input(calls_0 gopurs_runtime.Value) []int64 {
	refMod_ref_1 := calls_0
	__local_var_1_0 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{int64(300)}))
		refMod_val_1 := gopurs_runtime.Value{}
		refMod_st_1.Mu.Unlock()
		return refMod_val_1
	}
	return gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_2_2 := __local_var_1_0(gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		return gopurs_runtime.IntArray([]int64{int64(4), int64(5)})
	})))
}

func Call_Main_generic(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(dictApplicative_0)})
}

func Call_Main_generic__3775999052(__eta_norm_1_0 func(int64) struct {
	V0 int64
	V1 bool
}, __eta_norm_0_1 []int64) *Constructor_Data_Maybe_Just[[]int64] {
	traverseMaybe_arg_0 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
	_ = traverseMaybe_arg_0
	traverseMaybe_arg_1 := Rebox_Main_1439734649_649684152(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Data_Maybe_applicativeMaybe()))
	_ = traverseMaybe_arg_1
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
func Call_Main___gopurs_cold_branch_2(cold_arg_0 []GRec_Main_3065610408, cold_arg_1 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}, cold_arg_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value]) bool {
	return (cold_arg_1.V2) && ((gopurs_runtime.Apply2(cold_arg_2.V0, cold_arg_1.V1, func() gopurs_runtime.Value {
		arr := cold_arg_0
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}, cold_arg_1 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value]) bool {
	return (cold_arg_0.V2) && ((gopurs_runtime.Apply2(cold_arg_1.V0, cold_arg_0.V1, func() gopurs_runtime.Value {
		arr := []struct {
			P_value int64
		}{}
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_4(cold_arg_0 []GRec_Main_3065610408, cold_arg_1 gopurs_runtime.Value, cold_arg_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value]) bool {
	return (cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_2.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, func() gopurs_runtime.Value {
		arr := cold_arg_0
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_5(cold_arg_0 []GRec_Main_3065610408, cold_arg_1 gopurs_runtime.Value, cold_arg_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value]) bool {
	return (cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_2.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, func() gopurs_runtime.Value {
		arr := cold_arg_0
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_6(cold_arg_0 []GRec_Main_3065610408, cold_arg_1 gopurs_runtime.Value, cold_arg_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value]) bool {
	return (cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_2.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, func() gopurs_runtime.Value {
		arr := cold_arg_0
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_7(cold_arg_0 []GRec_Main_3065610408, cold_arg_1 gopurs_runtime.Value, cold_arg_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value]) bool {
	return (cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_2.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, func() gopurs_runtime.Value {
		arr := cold_arg_0
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = func() gopurs_runtime.Value {
				orig := v
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
			}()
		}
		return gopurs_runtime.Array(boxed)
	}()).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_8(cold_arg_0 []int64, cold_arg_1 *Constructor_Data_Maybe_Just[[]int64], cold_arg_2 *Constructor_Data_Eq_Eq[[]int64]) bool {
	return (cold_arg_1 != nil) && ((gopurs_runtime.Apply2(cold_arg_2.V0, gopurs_runtime.IntArray((cold_arg_1).V0), gopurs_runtime.IntArray(cold_arg_0)).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_9(cold_arg_0 *Constructor_Data_Maybe_Just[[]int64], cold_arg_1 *Constructor_Data_Eq_Eq[[]int64]) bool {
	var __t_and_1 bool = false
	if cold_arg_0 != nil {
		var __t_tag_0 struct {
			V0 gopurs_runtime.Value
			V1 bool
		} = struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{gopurs_runtime.Value{}, false}
		_ = __t_tag_0
		__t_and_1 = (__t_tag_0.V1) && ((gopurs_runtime.Apply2(cold_arg_1.V0, gopurs_runtime.IntArray((cold_arg_0).V0), struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{gopurs_runtime.Value{}, false}.V0).IntVal) != (0))
	}
	return __t_and_1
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

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1495236409_3094389156(in *Constructor_Data_Maybe_Just[[]int64]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.IntArray(in.V0)
	return out
}

func Rebox_Main_1888010770_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_Maybe_Just[[]int64]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2682098930_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[[]int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1939691112(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_378698611(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]int64])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("value")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("eq")
