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
			__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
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
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_0_0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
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
		cache_Main_showMaybe = func() gopurs_runtime.Value {
			__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2682098930_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[[]int64]]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 930809136 && v_1.UnsafePtr != nil {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(__local_var_0_0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if v_1.Type == 9 && v_1.IntVal == 930809136 && v_1.UnsafePtr == nil {
						__t1 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})})))}
		}()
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
		calls_0_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		__local_var_1_1 := struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		}{"", func() gopurs_runtime.Value {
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
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}()
			}
			return gopurs_runtime.Array(boxed)
		}(), true}
		_ = __local_var_1_1
		__local_var_2_2 := Call_Main_run(calls_0_0, []int64{int64(3), int64(7), int64(2), int64(9)})
		_ = __local_var_2_2
		var __local_var_3_3 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
		_ = __local_var_3_3
		__local_var_4_4 := __local_var_2_2
		_ = __local_var_4_4
		__local_var_5_5 := __local_var_1_1
		_ = __local_var_5_5
		var __t7 bool
		{
			if !(__local_var_4_4.V2) {
				__t7 = false
				goto end_branch_7
			}
		}
		__t7 = Call_Main___gopurs_cold_branch_2(__local_var_3_3, __local_var_4_4, __local_var_5_5)
	end_branch_7:
		result_6_6 := __t7
		_ = result_6_6
		__local_var_7_8 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
		_ = __local_var_7_8
		__local_var_8_9 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
		_ = __local_var_8_9
		__local_var_9_10 := __local_var_1_1
		_ = __local_var_9_10
		__local_var_10_11 := __local_var_2_2
		_ = __local_var_10_11
		var __t13 string
		if !(__local_var_10_11.V2) {
			__t13 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_10_11.V0), ")")
		} else {
			__t13 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_8_9, __local_var_10_11.V1).StrVal(), ")")
		}
		message_11_12 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(__local_var_7_8, __local_var_9_10.V1).StrVal(), ")\x0aActual:   ", __t13)
		__local_var_12_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_12))
		_ = __local_var_12_14
		var __t16 gopurs_runtime.Value
		if (result_6_6) != (true) {
			__t16 = __local_var_12_14
		} else {
			__t16 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_13_15 := __t16
		__local_var_14_17 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			_dollar___unused_14_18 := gopurs_runtime.Apply(__local_var_13_15, gopurs_runtime.Value{})
			_ = _dollar___unused_14_18
			return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_11_12), gopurs_runtime.Bool(result_6_6), gopurs_runtime.Value{})
		}
		__local_var_15_19 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			_dollar___unused_15_20 := __local_var_14_17(gopurs_runtime.Value{})
			_ = _dollar___unused_15_20
			__local_var_16_21 := gopurs_runtime.Apply(Get_Effect_Ref_read(), calls_0_0)
			__local_var_17_22 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				actual_17_23 := gopurs_runtime.Apply(__local_var_16_21, gopurs_runtime.Value{})
				__local_var_18_24 := []int64{int64(3), int64(7), int64(2), int64(9)}
				__local_var_19_25 := actual_17_23
				arrayEq_arg_27 := __local_var_19_25
				_ = arrayEq_arg_27
				arrayEq_arg_28 := __local_var_18_24
				_ = arrayEq_arg_28
				result_20_26 := func() bool {
					arrayEq_leftValue := arrayEq_arg_27
					arrayEq_rightValue := arrayEq_arg_28
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
				_ = result_20_26
				message_21_29 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_18_24)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_19_25).StrVal())
				__local_var_22_30 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_21_29))
				_ = __local_var_22_30
				var __t32 gopurs_runtime.Value
				if (result_20_26) != (true) {
					__t32 = gopurs_runtime.Apply(__local_var_22_30, gopurs_runtime.Value{})
				} else {
					__t32 = Get_Data_Unit_unit()
				}
				_dollar___unused_24_31 := __t32
				_ = _dollar___unused_24_31
				return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_21_29), gopurs_runtime.Bool(result_20_26), gopurs_runtime.Value{})
			}
			__local_var_18_33 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_dollar___unused_18_34 := __local_var_17_22(gopurs_runtime.Value{})
				_ = _dollar___unused_18_34
				__local_var_19_35 := gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.IntArray([]int64{}), calls_0_0)
				__local_var_20_36 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_dollar___unused_20_37 := gopurs_runtime.Apply(__local_var_19_35, gopurs_runtime.Value{})
					_ = _dollar___unused_20_37
					__local_var_21_38 := struct {
						V0 string
						V1 gopurs_runtime.Value
						V2 bool
					}{"-1", gopurs_runtime.Value{}, false}
					_ = __local_var_21_38
					__local_var_22_40 := gopurs_runtime.Value{}
					_ = __local_var_22_40
					Semiring0_23_41 := Rebox_Main_2826095630_348932501(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))
					__local_var_24_42 := int64(1)
					__local_var_25_43 := gopurs_runtime.Int(Semiring0_23_41.V3)
					_ = __local_var_25_43
					__local_var_26_44 := __local_var_24_42
					_ = __local_var_26_44
					__local_var_27_45 := int64(-1)
					_ = __local_var_27_45
					__local_var_22_46 := gopurs_runtime.Value{}
					_ = __local_var_22_46
					Semiring0_23_47 := Rebox_Main_2826095630_348932501(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))
					__local_var_24_48 := int64(2)
					__local_var_25_49 := gopurs_runtime.Int(Semiring0_23_47.V3)
					_ = __local_var_25_49
					__local_var_26_50 := __local_var_24_48
					_ = __local_var_26_50
					__local_var_27_51 := int64(-2)
					_ = __local_var_27_51
					__local_var_22_39 := Call_Main_run(calls_0_0, []int64{int64(3), __local_var_27_45, int64(8), __local_var_27_51, int64(9)})
					_ = __local_var_22_39
					var __local_var_23_52 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
					_ = __local_var_23_52
					__local_var_24_53 := __local_var_22_39
					__local_var_25_54 := __local_var_21_38
					result_26_55 := (!(__local_var_24_53.V2)) && ((__local_var_24_53.V0) == (__local_var_25_54.V0))
					_ = result_26_55
					__local_var_27_56 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
					_ = __local_var_27_56
					__local_var_28_57 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
					_ = __local_var_28_57
					__local_var_29_58 := __local_var_21_38
					_ = __local_var_29_58
					__local_var_30_59 := __local_var_22_39
					_ = __local_var_30_59
					var __t61 string
					if !(__local_var_30_59.V2) {
						__t61 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_30_59.V0), ")")
					} else {
						__t61 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_28_57, __local_var_30_59.V1).StrVal(), ")")
					}
					message_31_60 := gopurs_runtime.ConcatString4("Expected: (Left ", Data_Show_ShowStringImpl(__local_var_29_58.V0), ")\x0aActual:   ", __t61)
					__local_var_32_62 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_60))
					_ = __local_var_32_62
					var __t64 gopurs_runtime.Value
					if (result_26_55) != (true) {
						__t64 = __local_var_32_62
					} else {
						__t64 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							return Get_Data_Unit_unit()
						})
					}
					__local_var_33_63 := __t64
					__local_var_34_65 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_dollar___unused_34_66 := gopurs_runtime.Apply(__local_var_33_63, gopurs_runtime.Value{})
						_ = _dollar___unused_34_66
						return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_31_60), gopurs_runtime.Bool(result_26_55), gopurs_runtime.Value{})
					}
					__local_var_35_67 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_dollar___unused_35_68 := __local_var_34_65(gopurs_runtime.Value{})
						_ = _dollar___unused_35_68
						__local_var_36_69 := gopurs_runtime.Apply(Get_Effect_Ref_read(), calls_0_0)
						__local_var_37_70 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							actual_37_71 := gopurs_runtime.Apply(__local_var_36_69, gopurs_runtime.Value{})
							__local_var_38_73 := gopurs_runtime.Value{}
							_ = __local_var_38_73
							Semiring0_39_74 := Rebox_Main_2826095630_348932501(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))
							__local_var_40_75 := int64(1)
							__local_var_41_76 := gopurs_runtime.Int(Semiring0_39_74.V3)
							_ = __local_var_41_76
							__local_var_42_77 := __local_var_40_75
							_ = __local_var_42_77
							__local_var_43_78 := int64(-1)
							_ = __local_var_43_78
							__local_var_38_79 := gopurs_runtime.Value{}
							_ = __local_var_38_79
							Semiring0_39_80 := Rebox_Main_2826095630_348932501(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))
							__local_var_40_81 := int64(2)
							__local_var_41_82 := gopurs_runtime.Int(Semiring0_39_80.V3)
							_ = __local_var_41_82
							__local_var_42_83 := __local_var_40_81
							_ = __local_var_42_83
							__local_var_43_84 := int64(-2)
							_ = __local_var_43_84
							__local_var_38_72 := []int64{int64(3), __local_var_43_78, int64(8), __local_var_43_84, int64(9)}
							__local_var_39_85 := actual_37_71
							arrayEq_arg_87 := __local_var_39_85
							_ = arrayEq_arg_87
							arrayEq_arg_88 := __local_var_38_72
							_ = arrayEq_arg_88
							result_40_86 := func() bool {
								arrayEq_leftValue := arrayEq_arg_87
								arrayEq_rightValue := arrayEq_arg_88
								return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
								return true
							}()
							_ = result_40_86
							message_41_89 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_38_72)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_39_85).StrVal())
							__local_var_42_90 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_89))
							_ = __local_var_42_90
							var __t92 gopurs_runtime.Value
							if (result_40_86) != (true) {
								__t92 = gopurs_runtime.Apply(__local_var_42_90, gopurs_runtime.Value{})
							} else {
								__t92 = Get_Data_Unit_unit()
							}
							_dollar___unused_44_91 := __t92
							_ = _dollar___unused_44_91
							return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_41_89), gopurs_runtime.Bool(result_40_86), gopurs_runtime.Value{})
						})
						__local_var_38_93 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							_dollar___unused_38_94 := gopurs_runtime.Apply(__local_var_37_70, gopurs_runtime.Value{})
							_ = _dollar___unused_38_94
							__local_var_39_95 := gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.IntArray([]int64{}), calls_0_0)
							__local_var_40_96 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_dollar___unused_40_97 := gopurs_runtime.Apply(__local_var_39_95, gopurs_runtime.Value{})
								_ = _dollar___unused_40_97
								__local_var_41_98 := struct {
									V0 string
									V1 gopurs_runtime.Value
									V2 bool
								}{"", func() gopurs_runtime.Value {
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
								}(), true}
								_ = __local_var_41_98
								__local_var_42_99 := Call_Main_run(calls_0_0, []int64{})
								_ = __local_var_42_99
								var __local_var_43_100 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
								_ = __local_var_43_100
								__local_var_44_101 := __local_var_42_99
								_ = __local_var_44_101
								__local_var_45_102 := __local_var_41_98
								_ = __local_var_45_102
								var __t104 bool
								{
									if !(__local_var_44_101.V2) {
										__t104 = false
										goto end_branch_104
									}
								}
								__t104 = Call_Main___gopurs_cold_branch_3(__local_var_43_100, __local_var_44_101, __local_var_45_102)
							end_branch_104:
								result_46_103 := __t104
								_ = result_46_103
								__local_var_47_105 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
								_ = __local_var_47_105
								__local_var_48_106 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
								_ = __local_var_48_106
								__local_var_49_107 := __local_var_41_98
								_ = __local_var_49_107
								__local_var_50_108 := __local_var_42_99
								_ = __local_var_50_108
								var __t110 string
								if !(__local_var_50_108.V2) {
									__t110 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl(__local_var_50_108.V0), ")")
								} else {
									__t110 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_48_106, __local_var_50_108.V1).StrVal(), ")")
								}
								message_51_109 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(__local_var_47_105, __local_var_49_107.V1).StrVal(), ")\x0aActual:   ", __t110)
								__local_var_52_111 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_109))
								_ = __local_var_52_111
								var __t113 gopurs_runtime.Value
								if (result_46_103) != (true) {
									__t113 = __local_var_52_111
								} else {
									__t113 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										return Get_Data_Unit_unit()
									})
								}
								__local_var_53_112 := __t113
								__local_var_54_114 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_dollar___unused_54_115 := gopurs_runtime.Apply(__local_var_53_112, gopurs_runtime.Value{})
									_ = _dollar___unused_54_115
									return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_51_109), gopurs_runtime.Bool(result_46_103), gopurs_runtime.Value{})
								})
								__local_var_55_116 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_dollar___unused_55_117 := gopurs_runtime.Apply(__local_var_54_114, gopurs_runtime.Value{})
									_ = _dollar___unused_55_117
									__local_var_56_118 := gopurs_runtime.Apply(Get_Effect_Ref_read(), calls_0_0)
									__local_var_57_119 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										actual_57_120 := gopurs_runtime.Apply(__local_var_56_118, gopurs_runtime.Value{})
										__local_var_58_121 := []int64{}
										__local_var_59_122 := actual_57_120
										arrayEq_arg_124 := __local_var_59_122
										_ = arrayEq_arg_124
										arrayEq_arg_125 := __local_var_58_121
										_ = arrayEq_arg_125
										result_60_123 := func() bool {
											arrayEq_leftValue := arrayEq_arg_124
											arrayEq_rightValue := arrayEq_arg_125
											return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
											return true
										}()
										_ = result_60_123
										message_61_126 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_58_121)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_59_122).StrVal())
										__local_var_62_127 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_126))
										_ = __local_var_62_127
										var __t129 gopurs_runtime.Value
										if (result_60_123) != (true) {
											__t129 = gopurs_runtime.Apply(__local_var_62_127, gopurs_runtime.Value{})
										} else {
											__t129 = Get_Data_Unit_unit()
										}
										_dollar___unused_64_128 := __t129
										_ = _dollar___unused_64_128
										return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_61_126), gopurs_runtime.Bool(result_60_123), gopurs_runtime.Value{})
									})
									__local_var_58_130 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										_dollar___unused_58_131 := gopurs_runtime.Apply(__local_var_57_119, gopurs_runtime.Value{})
										_ = _dollar___unused_58_131
										traverseEither_arg_133 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
										_ = traverseEither_arg_133
										traverseEither_arg_134 := Get_Data_Either_applicativeEither()
										_ = traverseEither_arg_134
										traverseEither_arg_135 := Call_Main_produced(calls_0_0)
										_ = traverseEither_arg_135
										held_59_132 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(traverseEither_input_136 gopurs_runtime.Value) gopurs_runtime.Value {
											traverseEither_values_136 := gopurs_runtime.ArrayValues(traverseEither_input_136)
											traverseEither_output_136 := make([]gopurs_runtime.Value, len(traverseEither_values_136))
											traverseEither_firstError_136 := gopurs_runtime.Value{}
											traverseEither_failed_136 := false
											for traverseEither_index_136, traverseEither_value_136 := range traverseEither_values_136 {
												traverseEither_result_136 := gopurs_runtime.Apply(traverseEither_arg_135, traverseEither_value_136)
												if traverseEither_result_136.Type == 9 && traverseEither_result_136.IntVal == 2465973597 {
													traverseEither_output_136[traverseEither_index_136] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_136.UnsafePtr).V0
												} else {
													if traverseEither_result_136.Type == 9 && traverseEither_result_136.IntVal == 3711209382 {
														if !(traverseEither_failed_136) {
															traverseEither_firstError_136 = traverseEither_result_136
															traverseEither_failed_136 = true
														}
													} else {
														panic("Failed pattern match")
													}
												}
											}
											if traverseEither_failed_136 {
												return traverseEither_firstError_136
											}
											return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_136)}))}
										}))
										__local_var_60_137 := gopurs_runtime.Apply(Get_Effect_Ref_read(), calls_0_0)
										__local_var_61_138 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											actual_61_139 := gopurs_runtime.Apply(__local_var_60_137, gopurs_runtime.Value{})
											__local_var_62_140 := []int64{int64(200)}
											__local_var_63_141 := actual_61_139
											arrayEq_arg_143 := __local_var_63_141
											_ = arrayEq_arg_143
											arrayEq_arg_144 := __local_var_62_140
											_ = arrayEq_arg_144
											result_64_142 := func() bool {
												arrayEq_leftValue := arrayEq_arg_143
												arrayEq_rightValue := arrayEq_arg_144
												return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
												return true
											}()
											_ = result_64_142
											message_65_145 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_62_140)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_63_141).StrVal())
											__local_var_66_146 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_65_145))
											_ = __local_var_66_146
											var __t148 gopurs_runtime.Value
											if (result_64_142) != (true) {
												__t148 = gopurs_runtime.Apply(__local_var_66_146, gopurs_runtime.Value{})
											} else {
												__t148 = Get_Data_Unit_unit()
											}
											_dollar___unused_68_147 := __t148
											_ = _dollar___unused_68_147
											return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_65_145), gopurs_runtime.Bool(result_64_142), gopurs_runtime.Value{})
										})
										__local_var_62_149 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											_dollar___unused_62_150 := gopurs_runtime.Apply(__local_var_61_138, gopurs_runtime.Value{})
											_ = _dollar___unused_62_150
											refRd_st_152 := gopurs_runtime.AsEffectRef(held_59_132)
											refRd_st_152.Mu.Lock()
											refRd_val_152 := refRd_st_152.Val
											refRd_st_152.Mu.Unlock()
											callback_64_151 := refRd_val_152
											__local_var_65_153 := struct {
												V0 string
												V1 gopurs_runtime.Value
												V2 bool
											}{"", func() gopurs_runtime.Value {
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
														return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
													}()
												}
												return gopurs_runtime.Array(boxed)
											}(), true}
											_ = __local_var_65_153
											__local_var_66_154 := gopurs_runtime.Apply(callback_64_151, gopurs_runtime.IntArray([]int64{int64(6)}))
											_ = __local_var_66_154
											var __local_var_67_155 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
											_ = __local_var_67_155
											__local_var_68_156 := __local_var_66_154
											_ = __local_var_68_156
											__local_var_69_157 := __local_var_65_153
											_ = __local_var_69_157
											var __t159 bool
											{
												if __local_var_68_156.Type == 9 && __local_var_68_156.IntVal == 3711209382 {
													__t159 = false
													goto end_branch_159
												}
											}
											__t159 = Call_Main___gopurs_cold_branch_4(__local_var_67_155, __local_var_68_156, __local_var_69_157)
										end_branch_159:
											result_70_158 := __t159
											_ = result_70_158
											__local_var_71_160 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
											_ = __local_var_71_160
											__local_var_72_161 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
											_ = __local_var_72_161
											__local_var_73_162 := __local_var_65_153
											_ = __local_var_73_162
											__local_var_74_163 := __local_var_66_154
											_ = __local_var_74_163
											var __t165 string
											{
												if __local_var_74_163.Type == 9 && __local_var_74_163.IntVal == 3711209382 {
													__t165 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_74_163.UnsafePtr).V0.StrVal()), ")")
													goto end_branch_165
												}
											}
											{
												if __local_var_74_163.Type == 9 && __local_var_74_163.IntVal == 2465973597 {
													__t165 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_72_161, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_74_163.UnsafePtr).V0).StrVal(), ")")
													goto end_branch_165
												}
											}
											{
												__t165 = gopurs_runtime.Fail[string]("Failed pattern match")
											}
										end_branch_165:
											message_75_164 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(__local_var_71_160, __local_var_73_162.V1).StrVal(), ")\x0aActual:   ", __t165)
											__local_var_76_166 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_164))
											_ = __local_var_76_166
											var __t168 gopurs_runtime.Value
											if (result_70_158) != (true) {
												__t168 = __local_var_76_166
											} else {
												__t168 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													return Get_Data_Unit_unit()
												})
											}
											__local_var_77_167 := __t168
											__local_var_78_169 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												_dollar___unused_78_170 := gopurs_runtime.Apply(__local_var_77_167, gopurs_runtime.Value{})
												_ = _dollar___unused_78_170
												return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_75_164), gopurs_runtime.Bool(result_70_158), gopurs_runtime.Value{})
											})
											__local_var_79_171 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												_dollar___unused_79_172 := gopurs_runtime.Apply(__local_var_78_169, gopurs_runtime.Value{})
												_ = _dollar___unused_79_172
												__local_var_80_173 := struct {
													V0 string
													V1 gopurs_runtime.Value
													V2 bool
												}{"", func() gopurs_runtime.Value {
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
															return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
														}()
													}
													return gopurs_runtime.Array(boxed)
												}(), true}
												_ = __local_var_80_173
												__local_var_81_174 := gopurs_runtime.Apply(callback_64_151, gopurs_runtime.IntArray([]int64{int64(7)}))
												_ = __local_var_81_174
												var __local_var_82_175 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_5()))
												_ = __local_var_82_175
												__local_var_83_176 := __local_var_81_174
												_ = __local_var_83_176
												__local_var_84_177 := __local_var_80_173
												_ = __local_var_84_177
												var __t179 bool
												{
													if __local_var_83_176.Type == 9 && __local_var_83_176.IntVal == 3711209382 {
														__t179 = false
														goto end_branch_179
													}
												}
												__t179 = Call_Main___gopurs_cold_branch_5(__local_var_82_175, __local_var_83_176, __local_var_84_177)
											end_branch_179:
												result_85_178 := __t179
												_ = result_85_178
												__local_var_86_180 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
												_ = __local_var_86_180
												__local_var_87_181 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
												_ = __local_var_87_181
												__local_var_88_182 := __local_var_80_173
												_ = __local_var_88_182
												__local_var_89_183 := __local_var_81_174
												_ = __local_var_89_183
												var __t185 string
												{
													if __local_var_89_183.Type == 9 && __local_var_89_183.IntVal == 3711209382 {
														__t185 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_89_183.UnsafePtr).V0.StrVal()), ")")
														goto end_branch_185
													}
												}
												{
													if __local_var_89_183.Type == 9 && __local_var_89_183.IntVal == 2465973597 {
														__t185 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_87_181, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_89_183.UnsafePtr).V0).StrVal(), ")")
														goto end_branch_185
													}
												}
												{
													__t185 = gopurs_runtime.Fail[string]("Failed pattern match")
												}
											end_branch_185:
												message_90_184 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(__local_var_86_180, __local_var_88_182.V1).StrVal(), ")\x0aActual:   ", __t185)
												__local_var_91_186 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_90_184))
												_ = __local_var_91_186
												var __t188 gopurs_runtime.Value
												if (result_85_178) != (true) {
													__t188 = __local_var_91_186
												} else {
													__t188 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														return Get_Data_Unit_unit()
													})
												}
												__local_var_92_187 := __t188
												__local_var_93_189 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													_dollar___unused_93_190 := gopurs_runtime.Apply(__local_var_92_187, gopurs_runtime.Value{})
													_ = _dollar___unused_93_190
													return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_90_184), gopurs_runtime.Bool(result_85_178), gopurs_runtime.Value{})
												})
												__local_var_94_191 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													_dollar___unused_94_192 := gopurs_runtime.Apply(__local_var_93_189, gopurs_runtime.Value{})
													_ = _dollar___unused_94_192
													__local_var_95_193 := gopurs_runtime.Apply(Get_Effect_Ref_read(), calls_0_0)
													__local_var_96_194 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														actual_96_195 := gopurs_runtime.Apply(__local_var_95_193, gopurs_runtime.Value{})
														__local_var_97_196 := []int64{int64(200), int64(6), int64(7)}
														__local_var_98_197 := actual_96_195
														arrayEq_arg_199 := __local_var_98_197
														_ = arrayEq_arg_199
														arrayEq_arg_200 := __local_var_97_196
														_ = arrayEq_arg_200
														result_99_198 := func() bool {
															arrayEq_leftValue := arrayEq_arg_199
															arrayEq_rightValue := arrayEq_arg_200
															return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
															return true
														}()
														_ = result_99_198
														message_100_201 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_97_196)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_98_197).StrVal())
														__local_var_101_202 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_100_201))
														_ = __local_var_101_202
														var __t204 gopurs_runtime.Value
														if (result_99_198) != (true) {
															__t204 = gopurs_runtime.Apply(__local_var_101_202, gopurs_runtime.Value{})
														} else {
															__t204 = Get_Data_Unit_unit()
														}
														_dollar___unused_103_203 := __t204
														_ = _dollar___unused_103_203
														return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_100_201), gopurs_runtime.Bool(result_99_198), gopurs_runtime.Value{})
													})
													__local_var_97_205 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														_dollar___unused_97_206 := gopurs_runtime.Apply(__local_var_96_194, gopurs_runtime.Value{})
														_ = _dollar___unused_97_206
														__local_var_98_207 := gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.IntArray([]int64{}), calls_0_0)
														__local_var_99_208 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
															_dollar___unused_99_209 := gopurs_runtime.Apply(__local_var_98_207, gopurs_runtime.Value{})
															_ = _dollar___unused_99_209
															__local_var_100_210 := struct {
																V0 string
																V1 gopurs_runtime.Value
																V2 bool
															}{"", func() gopurs_runtime.Value {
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
																		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
																	}()
																}
																return gopurs_runtime.Array(boxed)
															}(), true}
															_ = __local_var_100_210
															traverseEither_arg_212 := gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray())
															_ = traverseEither_arg_212
															traverseEither_arg_213 := Get_Data_Either_applicativeEither()
															_ = traverseEither_arg_213
															traverseEither_arg_214 := Call_Main_produced(calls_0_0)
															_ = traverseEither_arg_214
															traverseEither_arg_215 := Call_Main_input(calls_0_0)
															_ = traverseEither_arg_215
															__local_var_101_211 := func() gopurs_runtime.Value {
																traverseEither_values_216 := traverseEither_arg_215
																traverseEither_output_216 := make([]gopurs_runtime.Value, len(traverseEither_values_216))
																traverseEither_firstError_216 := gopurs_runtime.Value{}
																traverseEither_failed_216 := false
																for traverseEither_index_216, traverseEither_value_216 := range traverseEither_values_216 {
																	traverseEither_result_216 := gopurs_runtime.Apply(traverseEither_arg_214, gopurs_runtime.Int(traverseEither_value_216))
																	if traverseEither_result_216.Type == 9 && traverseEither_result_216.IntVal == 2465973597 {
																		traverseEither_output_216[traverseEither_index_216] = (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(traverseEither_result_216.UnsafePtr).V0
																	} else {
																		if traverseEither_result_216.Type == 9 && traverseEither_result_216.IntVal == 3711209382 {
																			if !(traverseEither_failed_216) {
																				traverseEither_firstError_216 = traverseEither_result_216
																				traverseEither_failed_216 = true
																			}
																		} else {
																			panic("Failed pattern match")
																		}
																	}
																}
																if traverseEither_failed_216 {
																	return traverseEither_firstError_216
																}
																return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Array(traverseEither_output_216)}))}
															}()
															_ = __local_var_101_211
															var __local_var_102_217 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
															_ = __local_var_102_217
															__local_var_103_218 := __local_var_101_211
															_ = __local_var_103_218
															__local_var_104_219 := __local_var_100_210
															_ = __local_var_104_219
															var __t221 bool
															{
																if __local_var_103_218.Type == 9 && __local_var_103_218.IntVal == 3711209382 {
																	__t221 = false
																	goto end_branch_221
																}
															}
															__t221 = Call_Main___gopurs_cold_branch_6(__local_var_102_217, __local_var_103_218, __local_var_104_219)
														end_branch_221:
															result_105_220 := __t221
															_ = result_105_220
															__local_var_106_222 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
															_ = __local_var_106_222
															__local_var_107_223 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
															_ = __local_var_107_223
															__local_var_108_224 := __local_var_100_210
															_ = __local_var_108_224
															__local_var_109_225 := __local_var_101_211
															_ = __local_var_109_225
															var __t227 string
															{
																if __local_var_109_225.Type == 9 && __local_var_109_225.IntVal == 3711209382 {
																	__t227 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_109_225.UnsafePtr).V0.StrVal()), ")")
																	goto end_branch_227
																}
															}
															{
																if __local_var_109_225.Type == 9 && __local_var_109_225.IntVal == 2465973597 {
																	__t227 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_107_223, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_109_225.UnsafePtr).V0).StrVal(), ")")
																	goto end_branch_227
																}
															}
															{
																__t227 = gopurs_runtime.Fail[string]("Failed pattern match")
															}
														end_branch_227:
															message_110_226 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(__local_var_106_222, __local_var_108_224.V1).StrVal(), ")\x0aActual:   ", __t227)
															__local_var_111_228 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_110_226))
															_ = __local_var_111_228
															var __t230 gopurs_runtime.Value
															if (result_105_220) != (true) {
																__t230 = __local_var_111_228
															} else {
																__t230 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	return Get_Data_Unit_unit()
																})
															}
															__local_var_112_229 := __t230
															__local_var_113_231 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																_dollar___unused_113_232 := gopurs_runtime.Apply(__local_var_112_229, gopurs_runtime.Value{})
																_ = _dollar___unused_113_232
																return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_110_226), gopurs_runtime.Bool(result_105_220), gopurs_runtime.Value{})
															})
															__local_var_114_233 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																_dollar___unused_114_234 := gopurs_runtime.Apply(__local_var_113_231, gopurs_runtime.Value{})
																_ = _dollar___unused_114_234
																__local_var_115_235 := gopurs_runtime.Apply(Get_Effect_Ref_read(), calls_0_0)
																__local_var_116_236 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	actual_116_237 := gopurs_runtime.Apply(__local_var_115_235, gopurs_runtime.Value{})
																	__local_var_117_238 := []int64{int64(200), int64(300), int64(4), int64(5)}
																	__local_var_118_239 := actual_116_237
																	arrayEq_arg_241 := __local_var_118_239
																	_ = arrayEq_arg_241
																	arrayEq_arg_242 := __local_var_117_238
																	_ = arrayEq_arg_242
																	result_119_240 := func() bool {
																		arrayEq_leftValue := arrayEq_arg_241
																		arrayEq_rightValue := arrayEq_arg_242
																		return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
																		return true
																	}()
																	_ = result_119_240
																	message_120_243 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_117_238)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_118_239).StrVal())
																	__local_var_121_244 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_120_243))
																	_ = __local_var_121_244
																	var __t246 gopurs_runtime.Value
																	if (result_119_240) != (true) {
																		__t246 = gopurs_runtime.Apply(__local_var_121_244, gopurs_runtime.Value{})
																	} else {
																		__t246 = Get_Data_Unit_unit()
																	}
																	_dollar___unused_123_245 := __t246
																	_ = _dollar___unused_123_245
																	return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_120_243), gopurs_runtime.Bool(result_119_240), gopurs_runtime.Value{})
																})
																__local_var_117_247 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	_dollar___unused_117_248 := gopurs_runtime.Apply(__local_var_116_236, gopurs_runtime.Value{})
																	_ = _dollar___unused_117_248
																	savedWorker_119_249 := gopurs_runtime.NewEffectRef(Get_Main_worker())
																	refRd_st_251 := gopurs_runtime.AsEffectRef(savedWorker_119_249)
																	refRd_st_251.Mu.Lock()
																	refRd_val_251 := refRd_st_251.Val
																	refRd_st_251.Mu.Unlock()
																	useWorker_121_250 := refRd_val_251
																	__local_var_122_252 := struct {
																		V0 string
																		V1 gopurs_runtime.Value
																		V2 bool
																	}{"", func() gopurs_runtime.Value {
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
																				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
																			}()
																		}
																		return gopurs_runtime.Array(boxed)
																	}(), true}
																	_ = __local_var_122_252
																	__local_var_123_253 := gopurs_runtime.Apply2(useWorker_121_250, gopurs_runtime.Func(func(value_123 gopurs_runtime.Value) gopurs_runtime.Value {
																		return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, value_123)}))}
																	}), gopurs_runtime.IntArray([]int64{int64(10)}))
																	_ = __local_var_123_253
																	var __local_var_124_254 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_7()))
																	_ = __local_var_124_254
																	__local_var_125_255 := __local_var_123_253
																	_ = __local_var_125_255
																	__local_var_126_256 := __local_var_122_252
																	_ = __local_var_126_256
																	var __t258 bool
																	{
																		if __local_var_125_255.Type == 9 && __local_var_125_255.IntVal == 3711209382 {
																			__t258 = false
																			goto end_branch_258
																		}
																	}
																	__t258 = Call_Main___gopurs_cold_branch_7(__local_var_124_254, __local_var_125_255, __local_var_126_256)
																end_branch_258:
																	result_127_257 := __t258
																	_ = result_127_257
																	__local_var_128_259 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
																	_ = __local_var_128_259
																	__local_var_129_260 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show"))
																	_ = __local_var_129_260
																	__local_var_130_261 := __local_var_122_252
																	_ = __local_var_130_261
																	__local_var_131_262 := __local_var_123_253
																	_ = __local_var_131_262
																	var __t264 string
																	{
																		if __local_var_131_262.Type == 9 && __local_var_131_262.IntVal == 3711209382 {
																			__t264 = gopurs_runtime.ConcatString3("(Left ", Data_Show_ShowStringImpl((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_131_262.UnsafePtr).V0.StrVal()), ")")
																			goto end_branch_264
																		}
																	}
																	{
																		if __local_var_131_262.Type == 9 && __local_var_131_262.IntVal == 2465973597 {
																			__t264 = gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(__local_var_129_260, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_131_262.UnsafePtr).V0).StrVal(), ")")
																			goto end_branch_264
																		}
																	}
																	{
																		__t264 = gopurs_runtime.Fail[string]("Failed pattern match")
																	}
																end_branch_264:
																	message_132_263 := gopurs_runtime.ConcatString4("Expected: (Right ", gopurs_runtime.Apply(__local_var_128_259, __local_var_130_261.V1).StrVal(), ")\x0aActual:   ", __t264)
																	__local_var_133_265 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_132_263))
																	_ = __local_var_133_265
																	var __t267 gopurs_runtime.Value
																	if (result_127_257) != (true) {
																		__t267 = __local_var_133_265
																	} else {
																		__t267 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																			return Get_Data_Unit_unit()
																		})
																	}
																	__local_var_134_266 := __t267
																	__local_var_135_268 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																		_dollar___unused_135_269 := gopurs_runtime.Apply(__local_var_134_266, gopurs_runtime.Value{})
																		_ = _dollar___unused_135_269
																		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_132_263), gopurs_runtime.Bool(result_127_257), gopurs_runtime.Value{})
																	})
																	__local_var_136_270 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																		_dollar___unused_136_271 := gopurs_runtime.Apply(__local_var_135_268, gopurs_runtime.Value{})
																		_ = _dollar___unused_136_271
																		__local_var_137_272 := struct {
																			V0 gopurs_runtime.Value
																			V1 bool
																		}{gopurs_runtime.IntArray([]int64{int64(2), int64(3)}), true}
																		__local_var_138_273 := Call_Main_generic__3775999052(func(value_138 int64) struct {
																			V0 int64
																			V1 bool
																		} { __local_var_139_274 := int64(1); return struct {
																			V0 int64
																			V1 bool
																		}{gopurs_runtime.IntAdd(value_138, __local_var_139_274), true} }, []int64{int64(1), int64(2)})
																		__local_var_139_275 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																		_ = __local_var_139_275
																		__local_var_140_276 := __local_var_138_273
																		_ = __local_var_140_276
																		__local_var_141_277 := __local_var_137_272
																		_ = __local_var_141_277
																		var __t279 bool
																		{
																			if __local_var_140_276 == nil {
																				__t279 = false
																				goto end_branch_279
																			}
																		}
																		__t279 = Call_Main___gopurs_cold_branch_8(__local_var_139_275, __local_var_140_276, __local_var_141_277)
																	end_branch_279:
																		result_142_278 := __t279
																		_ = result_142_278
																		__local_var_143_280 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())
																		_ = __local_var_143_280
																		__local_var_144_281 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())
																		_ = __local_var_144_281
																		__local_var_145_282 := __local_var_137_272
																		_ = __local_var_145_282
																		__local_var_146_283 := __local_var_138_273
																		_ = __local_var_146_283
																		var __t285 string
																		if __local_var_146_283 != nil {
																			__t285 = gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(__local_var_144_281, gopurs_runtime.IntArray((__local_var_146_283).V0)).StrVal(), ")")
																		} else {
																			__t285 = "Nothing"
																		}
																		message_147_284 := gopurs_runtime.ConcatString4("Expected: (Just ", gopurs_runtime.Apply(__local_var_143_280, __local_var_145_282.V0).StrVal(), ")\x0aActual:   ", __t285)
																		__local_var_148_286 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_147_284))
																		_ = __local_var_148_286
																		var __t288 gopurs_runtime.Value
																		if (result_142_278) != (true) {
																			__t288 = __local_var_148_286
																		} else {
																			__t288 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																				return Get_Data_Unit_unit()
																			})
																		}
																		__local_var_149_287 := __t288
																		__local_var_150_289 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																			_dollar___unused_150_290 := gopurs_runtime.Apply(__local_var_149_287, gopurs_runtime.Value{})
																			_ = _dollar___unused_150_290
																			return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_147_284), gopurs_runtime.Bool(result_142_278), gopurs_runtime.Value{})
																		})
																		__local_var_151_291 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																			_dollar___unused_151_292 := gopurs_runtime.Apply(__local_var_150_289, gopurs_runtime.Value{})
																			_ = _dollar___unused_151_292
																			__local_var_152_293 := struct {
																				V0 gopurs_runtime.Value
																				V1 bool
																			}{gopurs_runtime.Value{}, false}
																			__local_var_153_297 := gopurs_runtime.Value{}
																			_ = __local_var_153_297
																			Semiring0_154_298 := Rebox_Main_2826095630_348932501(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))
																			__local_var_155_299 := int64(1)
																			__local_var_156_300 := gopurs_runtime.Int(Semiring0_154_298.V3)
																			_ = __local_var_156_300
																			__local_var_157_301 := __local_var_155_299
																			_ = __local_var_157_301
																			__local_var_158_302 := int64(-1)
																			_ = __local_var_158_302
																			__local_var_153_294 := Call_Main_generic__3775999052(func(value_153 int64) struct {
																				V0 int64
																				V1 bool
																			} { var __t296 struct {
																				V0 int64
																				V1 bool
																			}; {
																				__local_var_154_295 := value_153
																				if (__local_var_154_295) < (int64(0)) {
																					__t296 = struct {
																						V0 int64
																						V1 bool
																					}{int64(0), false}
																					goto end_branch_296
																				}
																			}; {
																				__t296 = struct {
																					V0 int64
																					V1 bool
																				}{value_153, true}
																			}; end_branch_296:
																			return __t296 }, []int64{int64(1), __local_var_158_302, int64(2)})
																			__local_var_154_303 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
																			_ = __local_var_154_303
																			__local_var_155_304 := __local_var_153_294
																			_ = __local_var_155_304
																			__local_var_156_305 := __local_var_152_293
																			_ = __local_var_156_305
																			var __t307 bool
																			{
																				if __local_var_155_304 == nil {
																					__t307 = !(__local_var_156_305.V1)
																					goto end_branch_307
																				}
																			}
																			__t307 = Call_Main___gopurs_cold_branch_9(__local_var_154_303, __local_var_155_304, __local_var_156_305)
																		end_branch_307:
																			result_157_306 := __t307
																			_ = result_157_306
																			__local_var_158_308 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())
																			_ = __local_var_158_308
																			__local_var_159_309 := gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())
																			_ = __local_var_159_309
																			__local_var_160_310 := __local_var_152_293
																			_ = __local_var_160_310
																			__local_var_161_311 := __local_var_153_294
																			_ = __local_var_161_311
																			var __t313 string
																			if __local_var_160_310.V1 {
																				__t313 = gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(__local_var_158_308, __local_var_160_310.V0).StrVal(), ")")
																			} else {
																				__t313 = "Nothing"
																			}
																			var __t314 string
																			if __local_var_161_311 != nil {
																				__t314 = gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(__local_var_159_309, gopurs_runtime.IntArray((__local_var_161_311).V0)).StrVal(), ")")
																			} else {
																				__t314 = "Nothing"
																			}
																			message_162_312 := gopurs_runtime.ConcatString4("Expected: ", __t313, "\x0aActual:   ", __t314)
																			__local_var_163_315 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_162_312))
																			_ = __local_var_163_315
																			var __t317 gopurs_runtime.Value
																			if (result_157_306) != (true) {
																				__t317 = __local_var_163_315
																			} else {
																				__t317 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																					return Get_Data_Unit_unit()
																				})
																			}
																			__local_var_164_316 := __t317
																			__local_var_165_318 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																				_dollar___unused_165_319 := gopurs_runtime.Apply(__local_var_164_316, gopurs_runtime.Value{})
																				_ = _dollar___unused_165_319
																				return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_162_312), gopurs_runtime.Bool(result_157_306), gopurs_runtime.Value{})
																			})
																			__local_var_166_320 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																				_dollar___unused_166_321 := gopurs_runtime.Apply(__local_var_165_318, gopurs_runtime.Value{})
																				_ = _dollar___unused_166_321
																				return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
																			})
																			__local_var_167_322 := __local_var_166_320
																			return gopurs_runtime.Apply(__local_var_167_322, gopurs_runtime.Value{})
																		})
																		__local_var_152_323 := __local_var_151_291
																		return gopurs_runtime.Apply(__local_var_152_323, gopurs_runtime.Value{})
																	})
																	__local_var_137_324 := __local_var_136_270
																	return gopurs_runtime.Apply(__local_var_137_324, gopurs_runtime.Value{})
																})
																__local_var_118_325 := __local_var_117_247
																return gopurs_runtime.Apply(__local_var_118_325, gopurs_runtime.Value{})
															})
															__local_var_115_326 := __local_var_114_233
															return gopurs_runtime.Apply(__local_var_115_326, gopurs_runtime.Value{})
														})
														__local_var_100_327 := __local_var_99_208
														return gopurs_runtime.Apply(__local_var_100_327, gopurs_runtime.Value{})
													})
													__local_var_98_328 := __local_var_97_205
													return gopurs_runtime.Apply(__local_var_98_328, gopurs_runtime.Value{})
												})
												__local_var_95_329 := __local_var_94_191
												return gopurs_runtime.Apply(__local_var_95_329, gopurs_runtime.Value{})
											})
											__local_var_80_330 := __local_var_79_171
											return gopurs_runtime.Apply(__local_var_80_330, gopurs_runtime.Value{})
										})
										__local_var_63_331 := __local_var_62_149
										return gopurs_runtime.Apply(__local_var_63_331, gopurs_runtime.Value{})
									})
									__local_var_59_332 := __local_var_58_130
									return gopurs_runtime.Apply(__local_var_59_332, gopurs_runtime.Value{})
								})
								__local_var_56_333 := __local_var_55_116
								return gopurs_runtime.Apply(__local_var_56_333, gopurs_runtime.Value{})
							})
							__local_var_41_334 := __local_var_40_96
							return gopurs_runtime.Apply(__local_var_41_334, gopurs_runtime.Value{})
						})
						__local_var_39_335 := __local_var_38_93
						return gopurs_runtime.Apply(__local_var_39_335, gopurs_runtime.Value{})
					}
					__local_var_36_336 := __local_var_35_67
					return __local_var_36_336(gopurs_runtime.Value{})
				}
				__local_var_21_337 := __local_var_20_36
				return __local_var_21_337(gopurs_runtime.Value{})
			}
			__local_var_19_338 := __local_var_18_33
			return __local_var_19_338(gopurs_runtime.Value{})
		}
		__local_var_16_339 := __local_var_15_19
		return __local_var_16_339(gopurs_runtime.Value{})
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
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_3 gopurs_runtime.Value, rb_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_3, "value").IntVal) == (gopurs_runtime.RecordGet(rb_4, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_23 gopurs_runtime.Value, rb_24 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_23, "value").IntVal) == (gopurs_runtime.RecordGet(rb_24, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_43 gopurs_runtime.Value, rb_44 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_43, "value").IntVal) == (gopurs_runtime.RecordGet(rb_44, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_67 gopurs_runtime.Value, rb_68 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_67, "value").IntVal) == (gopurs_runtime.RecordGet(rb_68, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_82 gopurs_runtime.Value, rb_83 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_82, "value").IntVal) == (gopurs_runtime.RecordGet(rb_83, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_102 gopurs_runtime.Value, rb_103 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_102, "value").IntVal) == (gopurs_runtime.RecordGet(rb_103, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_124 gopurs_runtime.Value, rb_125 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_124, "value").IntVal) == (gopurs_runtime.RecordGet(rb_125, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_7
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
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{value_1}))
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
			}{Data_Show_ShowIntImpl(observed_3_2), struct {
				P_value int64
			}{}, false}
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
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{int64(200)}))
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return gopurs_runtime.Func(func(value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(Call_Main_track(calls_0, value_3.IntVal)))}))}
		})
	}))
}

func Call_Main_input(calls_0 gopurs_runtime.Value) []int64 {
	return gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := calls_0
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{int64(300)}))
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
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
func Call_Main___gopurs_cold_branch_2(cold_arg_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], cold_arg_1 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}, cold_arg_2 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}) bool {
	return (cold_arg_1.V2) && ((gopurs_runtime.Apply2(cold_arg_0.V0, cold_arg_1.V1, cold_arg_2.V1).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], cold_arg_1 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}, cold_arg_2 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}) bool {
	return (cold_arg_1.V2) && ((gopurs_runtime.Apply2(cold_arg_0.V0, cold_arg_1.V1, cold_arg_2.V1).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_4(cold_arg_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value, cold_arg_2 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}) bool {
	return (cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, cold_arg_2.V1).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_5(cold_arg_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value, cold_arg_2 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}) bool {
	return (cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, cold_arg_2.V1).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_6(cold_arg_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value, cold_arg_2 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}) bool {
	return (cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, cold_arg_2.V1).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_7(cold_arg_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value, cold_arg_2 struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
}) bool {
	return (cold_arg_1.Type == 9 && cold_arg_1.IntVal == 2465973597) && ((gopurs_runtime.Apply2(cold_arg_0.V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, cold_arg_2.V1).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_8(cold_arg_0 *Constructor_Data_Eq_Eq[[]int64], cold_arg_1 *Constructor_Data_Maybe_Just[[]int64], cold_arg_2 struct {
	V0 gopurs_runtime.Value
	V1 bool
}) bool {
	return (cold_arg_1 != nil) && ((gopurs_runtime.Apply2(cold_arg_0.V0, gopurs_runtime.IntArray((cold_arg_1).V0), cold_arg_2.V0).IntVal) != (0))
}

//go:noinline
func Call_Main___gopurs_cold_branch_9(cold_arg_0 *Constructor_Data_Eq_Eq[[]int64], cold_arg_1 *Constructor_Data_Maybe_Just[[]int64], cold_arg_2 struct {
	V0 gopurs_runtime.Value
	V1 bool
}) bool {
	return (cold_arg_1 != nil) && ((cold_arg_2.V1) && ((gopurs_runtime.Apply2(cold_arg_0.V0, gopurs_runtime.IntArray((cold_arg_1).V0), cold_arg_2.V0).IntVal) != (0)))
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
