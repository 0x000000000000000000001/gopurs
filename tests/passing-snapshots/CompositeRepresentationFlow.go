package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1050820681 = struct {
	P_error    string
	P_position GRec_Main_3162655302
}

type GRec_Main_1900339215 = struct {
	P_consumed bool
	P_errors   []GRec_Main_1050820681
	P_stream   *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
}

type GRec_Main_2218412215 = struct {
	P_consumed bool
	P_extra    string
}

type GRec_Main_3162655302 = struct {
	P_column int64
	P_line   int64
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("stream", 6)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_3 gopurs_runtime.Value
var once_Main__dollar_dict_3 sync.Once

func Get_Main__dollar_dict_3() gopurs_runtime.Value {
	once_Main__dollar_dict_3.Do(func() {
		cache_Main__dollar_dict_3 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("errors", 6)
		})}))}
	})
	return cache_Main__dollar_dict_3
}

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("position", 8)
		})}))}
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("line", 4)
		})}))}
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_dict_7 gopurs_runtime.Value
var once_Main__dollar_dict_7 sync.Once

func Get_Main__dollar_dict_7() gopurs_runtime.Value {
	once_Main__dollar_dict_7.Do(func() {
		cache_Main__dollar_dict_7 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("column", 6)
		})}))}
	})
	return cache_Main__dollar_dict_7
}

var cache_Main__dollar_dict_11 gopurs_runtime.Value
var once_Main__dollar_dict_11 sync.Once

func Get_Main__dollar_dict_11() gopurs_runtime.Value {
	once_Main__dollar_dict_11.Do(func() {
		cache_Main__dollar_dict_11 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("error", 5)
		})}))}
	})
	return cache_Main__dollar_dict_11
}

var cache_Main__dollar_dict_16 gopurs_runtime.Value
var once_Main__dollar_dict_16 sync.Once

func Get_Main__dollar_dict_16() gopurs_runtime.Value {
	once_Main__dollar_dict_16.Do(func() {
		cache_Main__dollar_dict_16 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("consumed", 8)
		})}))}
	})
	return cache_Main__dollar_dict_16
}

var cache_Main__dollar_dict_19 gopurs_runtime.Value
var once_Main__dollar_dict_19 sync.Once

func Get_Main__dollar_dict_19() gopurs_runtime.Value {
	once_Main__dollar_dict_19.Do(func() {
		cache_Main__dollar_dict_19 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2622893113_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 1358893437 && _dollar_clause0_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_0
				}
			}
			__t0 = Call_Main___gopurs_cold_branch_0(_dollar_clause0_0)
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main__dollar_dict_19
}

var cache_Main__dollar_dict_27 gopurs_runtime.Value
var once_Main__dollar_dict_27 sync.Once

func Get_Main__dollar_dict_27() gopurs_runtime.Value {
	once_Main__dollar_dict_27.Do(func() {
		cache_Main__dollar_dict_27 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3440745262_1386611502((&Constructor_Data_Show_Show[[]GRec_Main_1050820681]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"))})))}
	})
	return cache_Main__dollar_dict_27
}

var cache_Main__dollar_dict_33 gopurs_runtime.Value
var once_Main__dollar_dict_33 sync.Once

func Get_Main__dollar_dict_33() gopurs_runtime.Value {
	once_Main__dollar_dict_33.Do(func() {
		cache_Main__dollar_dict_33 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("extra", 5)
		})}))}
	})
	return cache_Main__dollar_dict_33
}

//go:noinline
func Get_Main_throughCallback() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(transform_0_box gopurs_runtime.Value, original_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1900339215(Call_Main_throughCallback(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1900339215) GRec_Main_1900339215 {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_consumed bool
				P_errors   []struct {
					P_error    string
					P_position struct {
						P_column int64
						P_line   int64
					}
				}
				P_stream *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			}) struct {
				P_consumed bool
				P_errors   []struct {
					P_error    string
					P_position struct {
						P_column int64
						P_line   int64
					}
				}
				P_stream *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			}](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_1900339215) GRec_Main_1900339215 {
				return UnboxRec_Main_1900339215(gopurs_runtime.Apply(boxedFn, BoxRec_Main_1900339215(fnArg0)))
			}
		}(transform_0_box), UnboxRec_Main_1900339215(original_1_box)))
	})
}

func Get_Main_nativeResult() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(state_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_nativeResult(UnboxRec_Main_1900339215(state_0_box))
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
		}()
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__unboxed_fn_4 := func(state_0 GRec_Main_1900339215) GRec_Main_1900339215 {
			__local_var_1_1 := state_0.P_errors
			__st_array2 := gopurs_runtime.CopySliceExtra[GRec_Main_1050820681](__local_var_1_1, 1)
			__st_array2 = append(__st_array2, GRec_Main_1050820681{"λ😀", GRec_Main_3162655302{int64(-2147483648), int64(2147483647)}})
			__st_value3 := int64(int64(len(__st_array2)))
			_ = __st_value3
			return func() GRec_Main_1900339215 {
				clone := state_0
				clone.P_consumed = true
				clone.P_errors = __st_array2
				return clone
			}()
		}
		__native_fn_5 := func(state_0 GRec_Main_1900339215) gopurs_runtime.Value {
			return BoxRec_Main_1900339215(__unboxed_fn_4(state_0))
		}
		transformRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionDataPair(gopurs_runtime.Func(func(state_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return __native_fn_5(UnboxRec_Main_1900339215(state_0))
		}), __native_fn_5, __unboxed_fn_4))
		refRd_st_7 := gopurs_runtime.AsEffectRef(transformRef_1_0)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		transform_2_6 := refRd_val_7
		originalRef_3_8 := gopurs_runtime.NewEffectRef(BoxRec_Main_1900339215(GRec_Main_1900339215{false, []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(7)), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(9)), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})}))
		refRd_st_10 := gopurs_runtime.AsEffectRef(originalRef_3_8)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		original_4_9 := refRd_val_10
		result_5_11 := Call_Main_throughCallback(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1900339215) GRec_Main_1900339215 {
			if _native, _ok := gopurs_runtime.FunctionData[func(struct {
				P_consumed bool
				P_errors   []struct {
					P_error    string
					P_position struct {
						P_column int64
						P_line   int64
					}
				}
				P_stream *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			}) struct {
				P_consumed bool
				P_errors   []struct {
					P_error    string
					P_position struct {
						P_column int64
						P_line   int64
					}
				}
				P_stream *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			}](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 GRec_Main_1900339215) GRec_Main_1900339215 {
				return UnboxRec_Main_1900339215(gopurs_runtime.Apply(boxedFn, BoxRec_Main_1900339215(fnArg0)))
			}
		}(transform_2_6), UnboxRec_Main_1900339215(original_4_9))
		__local_var_6_12 := int64(len(result_5_11.P_errors))
		message_7_13 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_12))
		result_8_14 := (__local_var_6_12) == (int64(2))
		_ = result_8_14
		__local_var_9_15 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_13))
		_ = __local_var_9_15
		var __t18 gopurs_runtime.Value
		if (result_8_14) != (true) {
			__t18 = gopurs_runtime.Apply(__local_var_9_15, gopurs_runtime.Value{})
		} else {
			__t18 = Get_Data_Unit_unit()
		}
		_unused21_10_17 := __t18
		_ = _unused21_10_17
		__ffi_effect_arg_20 := message_7_13
		__ffi_effect_arg_21 := result_8_14
		_unused36_10_16 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_20, __ffi_effect_arg_21)
		_ = _unused36_10_16
		var __t23 string
		{
			if result_5_11.P_consumed {
				__t23 = "Expected: true\x0aActual:   true"
				goto end_branch_23
			}
		}
		{
			__t23 = "Expected: true\x0aActual:   false"
		}
	end_branch_23:
		message_11_22 := __t23
		__local_var_12_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_22))
		_ = __local_var_12_24
		var __t27 gopurs_runtime.Value
		if (result_5_11.P_consumed) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_12_24, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_unused21_13_26 := __t27
		_ = _unused21_13_26
		__ffi_effect_arg_29 := message_11_22
		__ffi_effect_arg_30 := result_5_11.P_consumed
		_unused43_13_25 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
		_ = _unused43_13_25
		refRd_st_32 := gopurs_runtime.AsEffectRef(originalRef_3_8)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		preserved_14_31 := refRd_val_32
		__callback_fn_34 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_27()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_35 := original_4_9
		__callback_fn_36 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_27()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_37 := preserved_14_31
		message_15_33 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_34, __callback_arg_35).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_36, __callback_arg_37).StrVal())
		result_16_38 := (((gopurs_runtime.RecordGet(preserved_14_31, "consumed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(original_4_9, "consumed").IntVal) != (0))) && (((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.RecordGet(preserved_14_31, "errors"), gopurs_runtime.RecordGet(original_4_9, "errors")).IntVal) != (0)) && (Call_Main___gopurs_localrec_2(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(preserved_14_31, "stream")), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(original_4_9, "stream")), true)))
		_ = result_16_38
		__local_var_17_41 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_33))
		_ = __local_var_17_41
		var __t44 gopurs_runtime.Value
		if (result_16_38) != (true) {
			__t44 = gopurs_runtime.Apply(__local_var_17_41, gopurs_runtime.Value{})
		} else {
			__t44 = Get_Data_Unit_unit()
		}
		_unused21_18_43 := __t44
		_ = _unused21_18_43
		__ffi_effect_arg_46 := message_15_33
		__ffi_effect_arg_47 := result_16_38
		_unused52_18_42 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_46, __ffi_effect_arg_47)
		_ = _unused52_18_42
		var __t49 string
		{
			if (gopurs_runtime.RecordGet(original_4_9, "consumed").IntVal) != (0) {
				__t49 = "Expected: false\x0aActual:   true"
				goto end_branch_49
			}
		}
		{
			__t49 = "Expected: false\x0aActual:   false"
		}
	end_branch_49:
		message_19_48 := __t49
		result_20_50 := ((gopurs_runtime.RecordGet(original_4_9, "consumed").IntVal) != (0)) != (true)
		_ = result_20_50
		__local_var_21_51 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_48))
		_ = __local_var_21_51
		var __t54 gopurs_runtime.Value
		if (result_20_50) != (true) {
			__t54 = gopurs_runtime.Apply(__local_var_21_51, gopurs_runtime.Value{})
		} else {
			__t54 = Get_Data_Unit_unit()
		}
		_unused21_22_53 := __t54
		_ = _unused21_22_53
		__ffi_effect_arg_56 := message_19_48
		__ffi_effect_arg_57 := result_20_50
		_unused59_22_52 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_56, __ffi_effect_arg_57)
		_ = _unused59_22_52
		message_23_58 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.RecordGet(original_4_9, "errors")).StrVal())
		result_24_59 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()).V0, gopurs_runtime.RecordGet(original_4_9, "errors"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).IntVal) != (0)
		_ = result_24_59
		__local_var_25_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_58))
		_ = __local_var_25_60
		var __t63 gopurs_runtime.Value
		if (result_24_59) != (true) {
			__t63 = gopurs_runtime.Apply(__local_var_25_60, gopurs_runtime.Value{})
		} else {
			__t63 = Get_Data_Unit_unit()
		}
		_unused21_26_62 := __t63
		_ = _unused21_26_62
		__ffi_effect_arg_65 := message_23_58
		__ffi_effect_arg_66 := result_24_59
		_unused67_26_61 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_65, __ffi_effect_arg_66)
		_ = _unused67_26_61
		__local_var_27_67 := Call_Main_nativeResult(result_5_11)
		_ = __local_var_27_67
		var __t69 string
		{
			if result_5_11.P_stream == nil {
				__t69 = "Expected: (Tuple Nil "
				goto end_branch_69
			}
		}
		__t69 = Call_Main___gopurs_cold_branch_3(result_5_11)
	end_branch_69:
		var __t71 string
		{
			var __t_tag_70 gopurs_runtime.Value = __local_var_27_67.V0
			_ = __t_tag_70
			if __t_tag_70.Type == 9 && __t_tag_70.IntVal == 1358893437 && __t_tag_70.UnsafePtr == nil {
				__t71 = "(Tuple Nil "
				goto end_branch_71
			}
		}
		__t71 = Call_Main___gopurs_cold_branch_4(__local_var_27_67)
	end_branch_71:
		message_28_68 := gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(__t69, gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice(result_5_11.P_errors, BoxRec_Main_1050820681)).StrVal(), ")\x0aActual:   ", __t71), gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_27_67.V1).StrVal(), ")")
		result_29_72 := (Call_Main___gopurs_localrec_6(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_27_67.V0), result_5_11.P_stream, true)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, __local_var_27_67.V1, gopurs_runtime.BoxTypedSlice(result_5_11.P_errors, BoxRec_Main_1050820681)).IntVal) != (0))
		_ = result_29_72
		__local_var_30_75 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_68))
		_ = __local_var_30_75
		var __t78 gopurs_runtime.Value
		if (result_29_72) != (true) {
			__t78 = gopurs_runtime.Apply(__local_var_30_75, gopurs_runtime.Value{})
		} else {
			__t78 = Get_Data_Unit_unit()
		}
		_unused21_31_77 := __t78
		_ = _unused21_31_77
		__ffi_effect_arg_80 := message_28_68
		__ffi_effect_arg_81 := result_29_72
		_unused78_31_76 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_80, __ffi_effect_arg_81)
		_ = _unused78_31_76
		__local_var_32_82 := Call_Main_nativeResult(GRec_Main_1900339215{false, []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})
		_ = __local_var_32_82
		var __t85 string
		{
			var __t_tag_84 gopurs_runtime.Value = __local_var_32_82.V0
			_ = __t_tag_84
			if __t_tag_84.Type == 9 && __t_tag_84.IntVal == 1358893437 && __t_tag_84.UnsafePtr == nil {
				__t85 = "(Tuple Nil "
				goto end_branch_85
			}
		}
		__t85 = Call_Main___gopurs_cold_branch_7(__local_var_32_82)
	end_branch_85:
		message_33_83 := gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4("Expected: (Tuple Nil ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).StrVal(), ")\x0aActual:   ", __t85), gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_32_82.V1).StrVal(), ")")
		result_34_86 := (Call_Main___gopurs_localrec_9(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_32_82.V0), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), true)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()).V0, __local_var_32_82.V1, gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).IntVal) != (0))
		_ = result_34_86
		__local_var_35_89 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_83))
		_ = __local_var_35_89
		var __t92 gopurs_runtime.Value
		if (result_34_86) != (true) {
			__t92 = gopurs_runtime.Apply(__local_var_35_89, gopurs_runtime.Value{})
		} else {
			__t92 = Get_Data_Unit_unit()
		}
		_unused21_36_91 := __t92
		_ = _unused21_36_91
		__ffi_effect_arg_94 := message_33_83
		__ffi_effect_arg_95 := result_34_86
		_unused89_36_90 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_94, __ffi_effect_arg_95)
		_ = _unused89_36_90
		callbackRef_37_96 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(flag_37 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate1(original_4_9, "consumed", gopurs_runtime.Bool((flag_37.IntVal) != (0)))
		}))
		refRd_st_98 := gopurs_runtime.AsEffectRef(callbackRef_37_96)
		refRd_st_98.Mu.Lock()
		refRd_val_98 := refRd_st_98.Val
		refRd_st_98.Mu.Unlock()
		callback_38_97 := refRd_val_98
		__local_var_39_99 := (gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_38_97, gopurs_runtime.Bool(true)), "consumed").IntVal) != (0)
		_ = __local_var_39_99
		var __t101 string
		{
			if __local_var_39_99 {
				__t101 = "Expected: true\x0aActual:   true"
				goto end_branch_101
			}
		}
		{
			__t101 = "Expected: true\x0aActual:   false"
		}
	end_branch_101:
		message_40_100 := __t101
		__local_var_41_102 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_40_100))
		_ = __local_var_41_102
		var __t105 gopurs_runtime.Value
		if (__local_var_39_99) != (true) {
			__t105 = gopurs_runtime.Apply(__local_var_41_102, gopurs_runtime.Value{})
		} else {
			__t105 = Get_Data_Unit_unit()
		}
		_unused21_42_104 := __t105
		_ = _unused21_42_104
		__ffi_effect_arg_107 := message_40_100
		__ffi_effect_arg_108 := __local_var_39_99
		_unused108_42_103 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_107, __ffi_effect_arg_108)
		_ = _unused108_42_103
		__local_var_43_109 := (gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_38_97, gopurs_runtime.Bool(false)), "consumed").IntVal) != (0)
		_ = __local_var_43_109
		var __t111 string
		{
			if __local_var_43_109 {
				__t111 = "Expected: false\x0aActual:   true"
				goto end_branch_111
			}
		}
		{
			__t111 = "Expected: false\x0aActual:   false"
		}
	end_branch_111:
		message_44_110 := __t111
		result_45_112 := (__local_var_43_109) != (true)
		_ = result_45_112
		__local_var_46_113 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_110))
		_ = __local_var_46_113
		var __t116 gopurs_runtime.Value
		if (result_45_112) != (true) {
			__t116 = gopurs_runtime.Apply(__local_var_46_113, gopurs_runtime.Value{})
		} else {
			__t116 = Get_Data_Unit_unit()
		}
		_unused21_47_115 := __t116
		_ = _unused21_47_115
		__ffi_effect_arg_118 := message_44_110
		__ffi_effect_arg_119 := result_45_112
		_unused115_47_114 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_118, __ffi_effect_arg_119)
		_ = _unused115_47_114
		__local_var_48_120 := gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_38_97, gopurs_runtime.Bool(true)), "stream")
		_ = __local_var_48_120
		var __t123 string
		{
			var __t_tag_122 gopurs_runtime.Value = gopurs_runtime.RecordGet(original_4_9, "stream")
			_ = __t_tag_122
			if __t_tag_122.Type == 9 && __t_tag_122.IntVal == 1358893437 && __t_tag_122.UnsafePtr == nil {
				__t123 = "Expected: Nil\x0aActual:   "
				goto end_branch_123
			}
		}
		__t123 = Call_Main___gopurs_cold_branch_10(original_4_9)
	end_branch_123:
		var __t124 string
		{
			if __local_var_48_120.Type == 9 && __local_var_48_120.IntVal == 1358893437 && __local_var_48_120.UnsafePtr == nil {
				__t124 = "Nil"
				goto end_branch_124
			}
		}
		__t124 = Call_Main___gopurs_cold_branch_11(__local_var_48_120)
	end_branch_124:
		message_49_121 := gopurs_runtime.ConcatString(__t123, __t124)
		result_51_127 := Call_Main___gopurs_localrec_13(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_48_120), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(original_4_9, "stream")), true)
		_ = result_51_127
		__local_var_52_128 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_121))
		_ = __local_var_52_128
		var __t131 gopurs_runtime.Value
		if (result_51_127) != (true) {
			__t131 = gopurs_runtime.Apply(__local_var_52_128, gopurs_runtime.Value{})
		} else {
			__t131 = Get_Data_Unit_unit()
		}
		_unused21_53_130 := __t131
		_ = _unused21_53_130
		__ffi_effect_arg_133 := message_49_121
		__ffi_effect_arg_134 := result_51_127
		_unused124_53_129 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_133, __ffi_effect_arg_134)
		_ = _unused124_53_129
		__callback_fn_136 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_137 := GRec_Main_2218412215{true, "preserved"}
		__callback_fn_138 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_139 := GRec_Main_2218412215{true, "preserved"}
		__ffi_effect_arg_140 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2218412215) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_137)
			}
			return gopurs_runtime.Apply(__callback_fn_136, BoxRec_Main_2218412215(__callback_arg_137))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2218412215) gopurs_runtime.Value](__callback_fn_136)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_2218412215) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_139)
			}
			return gopurs_runtime.Apply(__callback_fn_138, BoxRec_Main_2218412215(__callback_arg_139))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2218412215) gopurs_runtime.Value](__callback_fn_138)).StrVal())
		__ffi_effect_arg_141 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_140, __ffi_effect_arg_141)
		__ffi_effect_arg_143 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_143)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1926656808_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1050820681]{1, gopurs_runtime.Func2(func(ra_16 gopurs_runtime.Value, rb_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_16, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_17, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "position"), "line").IntVal))))
		})})))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1926656808_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1050820681]{1, gopurs_runtime.Func2(func(ra_24 gopurs_runtime.Value, rb_25 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_24, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_25, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_24, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_25, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_24, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_25, "position"), "line").IntVal))))
		})})))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1926656808_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1050820681]{1, gopurs_runtime.Func2(func(ra_29 gopurs_runtime.Value, rb_30 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_29, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_30, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "position"), "line").IntVal))))
		})})))})
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1926656808_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1050820681]{1, gopurs_runtime.Func2(func(ra_34 gopurs_runtime.Value, rb_35 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_34, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_35, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_34, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_35, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_34, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_35, "position"), "line").IntVal))))
		})})))})
	})
	return cache_Main___cached_dict_3
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](cold_arg_0)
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

func Call_Main_throughCallback(transform_0 func(GRec_Main_1900339215) GRec_Main_1900339215, original_1 GRec_Main_1900339215) GRec_Main_1900339215 {
	return transform_0(transform_0(original_1))
}

func Call_Main_nativeResult(state_0 GRec_Main_1900339215) struct {
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
} {
	return struct {
		V0 gopurs_runtime.Value
		V1 gopurs_runtime.Value
	}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(state_0.P_stream)}, gopurs_runtime.BoxTypedSlice(state_0.P_errors, BoxRec_Main_1050820681)}
}

func Call_Main___gopurs_localrec_2(_dollar_clause0_17 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_18 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_19 bool) bool {
	{
		if (_dollar_clause2_19) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_17 == nil {
			return (_dollar_clause1_18 == nil) && (_dollar_clause2_19)
		}
	}
	{
		return (_dollar_clause0_17 != nil) && ((_dollar_clause1_18 != nil) && (Call_Main___gopurs_localrec_2((_dollar_clause0_17).V1, (_dollar_clause1_18).V1, (_dollar_clause2_19) && (((_dollar_clause1_18).V0.IntVal) == ((_dollar_clause0_17).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 GRec_Main_1900339215) string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("Expected: (Tuple (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := cold_arg_0.P_stream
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
	}()), " : Nil) ")
}

//go:noinline
func Call_Main___gopurs_cold_branch_4(cold_arg_0 struct {
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}) string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("(Tuple (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](cold_arg_0.V0)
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
	}()), " : Nil) ")
}

func Call_Main___gopurs_localrec_6(_dollar_clause0_30 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_31 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_32 bool) bool {
	{
		if (_dollar_clause2_32) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_30 == nil {
			return (_dollar_clause1_31 == nil) && (_dollar_clause2_32)
		}
	}
	{
		return (_dollar_clause0_30 != nil) && ((_dollar_clause1_31 != nil) && (Call_Main___gopurs_localrec_6((_dollar_clause0_30).V1, (_dollar_clause1_31).V1, (_dollar_clause2_32) && (((_dollar_clause1_31).V0.IntVal) == ((_dollar_clause0_30).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_7(cold_arg_0 struct {
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}) string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("(Tuple (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](cold_arg_0.V0)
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
	}()), " : Nil) ")
}

func Call_Main___gopurs_localrec_9(_dollar_clause0_35 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_36 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_37 bool) bool {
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
		return (_dollar_clause0_35 != nil) && ((_dollar_clause1_36 != nil) && (Call_Main___gopurs_localrec_9((_dollar_clause0_35).V1, (_dollar_clause1_36).V1, (_dollar_clause2_37) && (((_dollar_clause1_36).V0.IntVal) == ((_dollar_clause0_35).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_10(cold_arg_0 gopurs_runtime.Value) string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(cold_arg_0, "stream"))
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
	}()), " : Nil)\x0aActual:   ")
}

//go:noinline
func Call_Main___gopurs_cold_branch_11(cold_arg_0 gopurs_runtime.Value) string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](cold_arg_0)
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
	}()), " : Nil)")
}

func Call_Main___gopurs_localrec_13(_dollar_clause0_51 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_52 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_53 bool) bool {
	{
		if (_dollar_clause2_53) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_51 == nil {
			return (_dollar_clause1_52 == nil) && (_dollar_clause2_53)
		}
	}
	{
		return (_dollar_clause0_51 != nil) && ((_dollar_clause1_52 != nil) && (Call_Main___gopurs_localrec_13((_dollar_clause0_51).V1, (_dollar_clause1_52).V1, (_dollar_clause2_53) && (((_dollar_clause1_52).V0.IntVal) == ((_dollar_clause0_51).V0.IntVal)))))
	}
}

var cache___gopurs_record_keys_Main_14 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("consumed", "errors", "stream")

func Get___gopurs_record_keys_Main_14() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_14
}

var cache___gopurs_record_keys_Main_15 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("error", "position")

func Get___gopurs_record_keys_Main_15() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_15
}

var cache___gopurs_record_keys_Main_16 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("column", "line")

func Get___gopurs_record_keys_Main_16() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_16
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

func Rebox_Main_1386611502_2622893113(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[int64]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[int64]])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_3440745262(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]GRec_Main_1050820681] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]struct {
		P_error    string
		P_position struct {
			P_column int64
			P_line   int64
		}
	}])(unsafe.Pointer(in))
}

func Rebox_Main_1926656808_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_1050820681]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2622893113_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3440745262_1386611502(in *Constructor_Data_Show_Show[[]GRec_Main_1050820681]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_1050820681(orig gopurs_runtime.Value) GRec_Main_1050820681 {
	_ = orig
	clone := struct {
		P_error    string
		P_position struct {
			P_column int64
			P_line   int64
		}
	}{}
	clone.P_error = gopurs_runtime.RecordGet(orig, "error").StrVal()
	clone.P_position = UnboxRec_Main_3162655302(gopurs_runtime.RecordGet(orig, "position"))
	return clone
}

func UnboxRec_Main_1900339215(orig gopurs_runtime.Value) GRec_Main_1900339215 {
	_ = orig
	clone := struct {
		P_consumed bool
		P_errors   []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}
		P_stream *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	}{}
	clone.P_consumed = (gopurs_runtime.RecordGet(orig, "consumed").IntVal) != (0)
	clone.P_errors = func() []struct {
		P_error    string
		P_position struct {
			P_column int64
			P_line   int64
		}
	} {
		_ua_src := gopurs_runtime.RecordGet(orig, "errors")
		_ = _ua_src
		if _ua_typed, _ua_ok := gopurs_runtime.TryUnboxTypedSlice[struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}](_ua_src); _ua_ok {
			return _ua_typed
		}
		_ua_arr := gopurs_runtime.ArrayValues(_ua_src)
		_ = _ua_arr
		_ua_out := make([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}, len(_ua_arr))
		for _ua_i, _ua_v := range _ua_arr {
			_ua_out[_ua_i] = UnboxRec_Main_1050820681(_ua_v)
		}
		return _ua_out
	}()
	clone.P_stream = gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "stream"))
	return clone
}

func UnboxRec_Main_3162655302(orig gopurs_runtime.Value) GRec_Main_3162655302 {
	_ = orig
	clone := struct {
		P_column int64
		P_line   int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_16() || (recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line") {
			clone.P_column = recordProjection_value0
			clone.P_line = recordProjection_value1
			return clone
		}
	}
	clone.P_column = gopurs_runtime.RecordGet(orig, "column").IntVal
	clone.P_line = gopurs_runtime.RecordGet(orig, "line").IntVal
	return clone
}

func BoxRec_Main_1050820681(orig GRec_Main_1050820681) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_error), BoxRec_Main_3162655302(orig.P_position))
}

func BoxRec_Main_1900339215(orig GRec_Main_1900339215) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_1, gopurs_runtime.Bool(orig.P_consumed), gopurs_runtime.BoxTypedSlice(orig.P_errors, BoxRec_Main_1050820681), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(orig.P_stream)})
}

func BoxRec_Main_2218412215(orig GRec_Main_2218412215) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_consumed), gopurs_runtime.Str(orig.P_extra))
}

func BoxRec_Main_3162655302(orig GRec_Main_3162655302) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("error", "position")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys3("consumed", "errors", "stream")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("consumed", "extra")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys2("column", "line")
