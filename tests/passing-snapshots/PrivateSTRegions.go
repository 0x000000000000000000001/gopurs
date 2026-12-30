package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1112261219 = struct {
	P_after  []int64
	P_before []int64
}

type GRec_Main_1700619174 = struct {
	P_failed bool
	P_next   int64
	P_values []int64
}

type GRec_Main_677406272 = struct {
	P_failed bool
	P_next   int64
	P_values [][]int64
}

type GRec_Main_681564162 = struct {
	P_failed bool
	P_next   int64
	P_values []string
}

//go:noinline
func Get_Main_Emit() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 621001451, UnsafePtr: unsafe.Pointer((&Constructor_Main_Emit[gopurs_runtime.Value]{1, value0, value1.IntVal}))}
		})
	})
}

func Get_Main_Stop() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 325197958, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stop[gopurs_runtime.Value]{1, value0.IntVal}))}
	})
}

func Get_Main_Failed() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 270449853, UnsafePtr: unsafe.Pointer((&Constructor_Main_Failed[gopurs_runtime.Value]{1, value0.IntVal}))}
	})
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("values", 6)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_3 gopurs_runtime.Value
var once_Main__dollar_dict_3 sync.Once

func Get_Main__dollar_dict_3() gopurs_runtime.Value {
	once_Main__dollar_dict_3.Do(func() {
		cache_Main__dollar_dict_3 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("next", 4)
		})}))}
	})
	return cache_Main__dollar_dict_3
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("failed", 6)
		})}))}
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_dict_8 gopurs_runtime.Value
var once_Main__dollar_dict_8 sync.Once

func Get_Main__dollar_dict_8() gopurs_runtime.Value {
	once_Main__dollar_dict_8.Do(func() {
		cache_Main__dollar_dict_8 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main__dollar_dict_8
}

var cache_Main__dollar_dict_33 gopurs_runtime.Value
var once_Main__dollar_dict_33 sync.Once

func Get_Main__dollar_dict_33() gopurs_runtime.Value {
	once_Main__dollar_dict_33.Do(func() {
		cache_Main__dollar_dict_33 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("before", 6)
		})}))}
	})
	return cache_Main__dollar_dict_33
}

var cache_Main__dollar_dict_35 gopurs_runtime.Value
var once_Main__dollar_dict_35 sync.Once

func Get_Main__dollar_dict_35() gopurs_runtime.Value {
	once_Main__dollar_dict_35.Do(func() {
		cache_Main__dollar_dict_35 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("after", 5)
		})}))}
	})
	return cache_Main__dollar_dict_35
}

func Get_Main_collect__110832033() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(step_0_box gopurs_runtime.Value, start_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1700619174(Call_Main_collect__110832033(step_0_box, start_1_box.IntVal))
	})
}

func Get_Main_operationResults() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.IntArray(Call_Main_operationResults(initial_0_box.IntVal))
	})
}

func Get_Main_skipLoop() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_skipLoop(initial_0_box.IntVal))
	})
}

func Get_Main_freezeSnapshot() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1112261219(Call_Main_freezeSnapshot(initial_0_box.IntVal))
	})
}

func Get_Main_aliasRead() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_aliasRead(initial_0_box.IntVal))
	})
}

func Get_Main_snapshotRead() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_snapshotRead(initial_0_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		stepRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t1 gopurs_runtime.Value
			{
				if (n_0.IntVal) < (int64(4)) {
					__t1 = gopurs_runtime.Value{Type: 9, IntVal: 621001451, UnsafePtr: unsafe.Pointer((&Constructor_Main_Emit[gopurs_runtime.Value]{1, gopurs_runtime.Int(gopurs_runtime.IntMulGuardedLeft(n_0.IntVal, int64(3), (int64(1))<<(51))), gopurs_runtime.IntAdd(n_0.IntVal, int64(1))}))}
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Value{Type: 9, IntVal: 325197958, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stop[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd(n_0.IntVal, int64(7))}))}
			}
		end_branch_1:
			return __t1
		}))
		refRd_st_3 := gopurs_runtime.AsEffectRef(stepRef_1_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		step_2_2 := refRd_val_3
		keptRef_3_4 := gopurs_runtime.NewEffectRef(BoxRec_Main_1700619174(Call_Main_collect__110832033(step_2_2, int64(1))))
		refRd_st_6 := gopurs_runtime.AsEffectRef(keptRef_3_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		first_4_5 := refRd_val_6
		__callback_fn_8 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_9 := GRec_Main_1700619174{false, int64(11), []int64{int64(3), int64(6), int64(9)}}
		__callback_fn_10 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_11 := first_4_5
		message_5_7 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_9)
			}
			return gopurs_runtime.Apply(__callback_fn_8, BoxRec_Main_1700619174(__callback_arg_9))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_8)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_10, __callback_arg_11).StrVal())
		_ = message_5_7
		var __t_and_16 bool = false
		if ((gopurs_runtime.RecordGet(first_4_5, "failed").IntVal) != (0)) != (true) {
			var __t_and_15 bool = false
			if (gopurs_runtime.RecordGet(first_4_5, "next").IntVal) == (int64(11)) {
				arrayEq_arg_13 := gopurs_runtime.RecordGet(first_4_5, "values")
				_ = arrayEq_arg_13
				arrayEq_arg_14 := []int64{int64(3), int64(6), int64(9)}
				_ = arrayEq_arg_14
				__t_and_15 = func() bool {
					arrayEq_leftValue := arrayEq_arg_13
					arrayEq_rightValue := arrayEq_arg_14
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_16 = __t_and_15
		}
		result_6_12 := __t_and_16
		_ = result_6_12
		__local_var_7_17 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_7))
		_ = __local_var_7_17
		var __t20 gopurs_runtime.Value
		if (result_6_12) != (true) {
			__t20 = gopurs_runtime.Apply(__local_var_7_17, gopurs_runtime.Value{})
		} else {
			__t20 = Get_Data_Unit_unit()
		}
		_unused21_8_19 := __t20
		_ = _unused21_8_19
		__ffi_effect_arg_22 := message_5_7
		__ffi_effect_arg_23 := result_6_12
		_unused29_8_18 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_22, __ffi_effect_arg_23)
		_ = _unused29_8_18
		__local_var_9_24 := Call_Main_collect__110832033(step_2_2, int64(3))
		__callback_fn_26 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_27 := GRec_Main_1700619174{false, int64(11), []int64{int64(9)}}
		__callback_fn_28 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_29 := __local_var_9_24
		message_10_25 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_27)
			}
			return gopurs_runtime.Apply(__callback_fn_26, BoxRec_Main_1700619174(__callback_arg_27))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_26)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_29)
			}
			return gopurs_runtime.Apply(__callback_fn_28, BoxRec_Main_1700619174(__callback_arg_29))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_28)).StrVal())
		_ = message_10_25
		var __t_and_34 bool = false
		if (__local_var_9_24.P_failed) != (true) {
			var __t_and_33 bool = false
			if (__local_var_9_24.P_next) == (int64(11)) {
				arrayEq_arg_31 := __local_var_9_24.P_values
				_ = arrayEq_arg_31
				arrayEq_arg_32 := []int64{int64(9)}
				_ = arrayEq_arg_32
				__t_and_33 = func() bool {
					arrayEq_leftValue := arrayEq_arg_31
					arrayEq_rightValue := arrayEq_arg_32
					arrayEq_left_33 := arrayEq_leftValue
					_ = arrayEq_left_33
					arrayEq_right_33 := arrayEq_rightValue
					_ = arrayEq_right_33
					return gopurs_runtime.EqualIntArray(arrayEq_left_33, arrayEq_right_33)
					return true
				}()
			}
			__t_and_34 = __t_and_33
		}
		result_11_30 := __t_and_34
		_ = result_11_30
		__local_var_12_35 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_25))
		_ = __local_var_12_35
		var __t38 gopurs_runtime.Value
		if (result_11_30) != (true) {
			__t38 = gopurs_runtime.Apply(__local_var_12_35, gopurs_runtime.Value{})
		} else {
			__t38 = Get_Data_Unit_unit()
		}
		_unused21_13_37 := __t38
		_ = _unused21_13_37
		__ffi_effect_arg_40 := message_10_25
		__ffi_effect_arg_41 := result_11_30
		_unused36_13_36 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_40, __ffi_effect_arg_41)
		_ = _unused36_13_36
		__local_var_14_42 := Call_Main_collect__110832033(step_2_2, int64(5))
		__callback_fn_44 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_45 := GRec_Main_1700619174{false, int64(12), []int64{}}
		__callback_fn_46 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_47 := __local_var_14_42
		message_15_43 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_45)
			}
			return gopurs_runtime.Apply(__callback_fn_44, BoxRec_Main_1700619174(__callback_arg_45))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_44)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_47)
			}
			return gopurs_runtime.Apply(__callback_fn_46, BoxRec_Main_1700619174(__callback_arg_47))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_46)).StrVal())
		_ = message_15_43
		var __t_and_52 bool = false
		if (__local_var_14_42.P_failed) != (true) {
			var __t_and_51 bool = false
			if (__local_var_14_42.P_next) == (int64(12)) {
				arrayEq_arg_49 := __local_var_14_42.P_values
				_ = arrayEq_arg_49
				arrayEq_arg_50 := []int64{}
				_ = arrayEq_arg_50
				__t_and_51 = func() bool {
					arrayEq_leftValue := arrayEq_arg_49
					arrayEq_rightValue := arrayEq_arg_50
					arrayEq_left_51 := arrayEq_leftValue
					_ = arrayEq_left_51
					arrayEq_right_51 := arrayEq_rightValue
					_ = arrayEq_right_51
					return gopurs_runtime.EqualIntArray(arrayEq_left_51, arrayEq_right_51)
					return true
				}()
			}
			__t_and_52 = __t_and_51
		}
		result_16_48 := __t_and_52
		_ = result_16_48
		__local_var_17_53 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_43))
		_ = __local_var_17_53
		var __t56 gopurs_runtime.Value
		if (result_16_48) != (true) {
			__t56 = gopurs_runtime.Apply(__local_var_17_53, gopurs_runtime.Value{})
		} else {
			__t56 = Get_Data_Unit_unit()
		}
		_unused21_18_55 := __t56
		_ = _unused21_18_55
		__ffi_effect_arg_58 := message_15_43
		__ffi_effect_arg_59 := result_16_48
		_unused43_18_54 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_58, __ffi_effect_arg_59)
		_ = _unused43_18_54
		refRd_st_61 := gopurs_runtime.AsEffectRef(keptRef_3_4)
		refRd_st_61.Mu.Lock()
		refRd_val_61 := refRd_st_61.Val
		refRd_st_61.Mu.Unlock()
		preserved_19_60 := refRd_val_61
		__callback_fn_63 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_64 := GRec_Main_1700619174{false, int64(11), []int64{int64(3), int64(6), int64(9)}}
		__callback_fn_65 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_66 := preserved_19_60
		message_20_62 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_64)
			}
			return gopurs_runtime.Apply(__callback_fn_63, BoxRec_Main_1700619174(__callback_arg_64))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_63)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_65, __callback_arg_66).StrVal())
		_ = message_20_62
		var __t_and_71 bool = false
		if ((gopurs_runtime.RecordGet(preserved_19_60, "failed").IntVal) != (0)) != (true) {
			var __t_and_70 bool = false
			if (gopurs_runtime.RecordGet(preserved_19_60, "next").IntVal) == (int64(11)) {
				arrayEq_arg_68 := gopurs_runtime.RecordGet(preserved_19_60, "values")
				_ = arrayEq_arg_68
				arrayEq_arg_69 := []int64{int64(3), int64(6), int64(9)}
				_ = arrayEq_arg_69
				__t_and_70 = func() bool {
					arrayEq_leftValue := arrayEq_arg_68
					arrayEq_rightValue := arrayEq_arg_69
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_71 = __t_and_70
		}
		result_21_67 := __t_and_71
		_ = result_21_67
		__local_var_22_72 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_62))
		_ = __local_var_22_72
		var __t75 gopurs_runtime.Value
		if (result_21_67) != (true) {
			__t75 = gopurs_runtime.Apply(__local_var_22_72, gopurs_runtime.Value{})
		} else {
			__t75 = Get_Data_Unit_unit()
		}
		_unused21_23_74 := __t75
		_ = _unused21_23_74
		__ffi_effect_arg_77 := message_20_62
		__ffi_effect_arg_78 := result_21_67
		_unused53_23_73 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_77, __ffi_effect_arg_78)
		_ = _unused53_23_73
		__st_array80 := gopurs_runtime.EmptySlice[int64]()
		_ = __st_array80
		__st_ref81 := int64(int64(0))
		__st_ref82 := true
		__st_ref83 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), gopurs_runtime.IntArray([]int64{}))
		for {
			if !(__st_ref82) {
				break
			}
			__st_value84 := int64(__st_ref81)
			_ = __st_value84
			var __st_branch85 gopurs_runtime.Value
			if (__st_value84) < (int64(2)) {
				__st_array80 = append(__st_array80, __st_value84)
				__st_value88 := int64(int64(len(__st_array80)))
				_ = __st_value88
				__st_ref81 = gopurs_runtime.IntAdd(__st_value84, int64(1))
				__st_value89 := int64(__st_ref81)
				_ = __st_value89
				__st_branch85 = Get_Data_Unit_unit()
			} else {
				__st_ref83 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(91)), gopurs_runtime.IntArray([]int64{}))
				__st_value86 := __st_ref83
				_ = __st_value86
				__st_ref82 = false
				__st_value87 := __st_ref82
				_ = __st_value87
				__st_branch85 = Get_Data_Unit_unit()
			}
			_ = __st_branch85
		}
		__st_value90 := gopurs_runtime.Value{}
		_ = __st_value90
		__local_var_24_79 := __st_ref83
		__callback_fn_92 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_93 := GRec_Main_1700619174{true, int64(91), []int64{}}
		__callback_fn_94 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_95 := __local_var_24_79
		message_25_91 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_93)
			}
			return gopurs_runtime.Apply(__callback_fn_92, BoxRec_Main_1700619174(__callback_arg_93))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_92)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_94, __callback_arg_95).StrVal())
		_ = message_25_91
		var __t_and_100 bool = false
		if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "failed")
		}(__local_var_24_79).IntVal) != (0) {
			var __t_and_99 bool = false
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "next")
			}(__local_var_24_79).IntVal) == (int64(91)) {
				arrayEq_arg_97 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
						if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "values")
				}(__local_var_24_79)
				_ = arrayEq_arg_97
				arrayEq_arg_98 := []int64{}
				_ = arrayEq_arg_98
				__t_and_99 = func() bool {
					arrayEq_leftValue := arrayEq_arg_97
					arrayEq_rightValue := arrayEq_arg_98
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_100 = __t_and_99
		}
		result_26_96 := __t_and_100
		_ = result_26_96
		__local_var_27_101 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_91))
		_ = __local_var_27_101
		var __t104 gopurs_runtime.Value
		if (result_26_96) != (true) {
			__t104 = gopurs_runtime.Apply(__local_var_27_101, gopurs_runtime.Value{})
		} else {
			__t104 = Get_Data_Unit_unit()
		}
		_unused21_28_103 := __t104
		_ = _unused21_28_103
		__ffi_effect_arg_106 := message_25_91
		__ffi_effect_arg_107 := result_26_96
		_unused64_28_102 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_106, __ffi_effect_arg_107)
		_ = _unused64_28_102
		__st_array109 := gopurs_runtime.EmptySlice[string]()
		_ = __st_array109
		__st_ref110 := int64(int64(0))
		__st_ref111 := true
		__st_ref112 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), gopurs_runtime.StringArray([]string{}))
		for {
			if !(__st_ref111) {
				break
			}
			__st_value113 := int64(__st_ref110)
			_ = __st_value113
			var __st_branch114 gopurs_runtime.Value
			if (__st_value113) < (int64(2)) {
				__st_array109 = append(__st_array109, "λ😀")
				__st_value119 := int64(int64(len(__st_array109)))
				_ = __st_value119
				__st_ref110 = gopurs_runtime.IntAdd(__st_value113, int64(1))
				__st_value120 := int64(__st_ref110)
				_ = __st_value120
				__st_branch114 = Get_Data_Unit_unit()
			} else {
				__st_frozen115 := gopurs_runtime.CopySlice[string](__st_array109)
				__st_value116 := __st_frozen115
				__st_ref112 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(__st_value113), gopurs_runtime.StringArray(__st_value116))
				__st_value117 := __st_ref112
				_ = __st_value117
				__st_ref111 = false
				__st_value118 := __st_ref111
				_ = __st_value118
				__st_branch114 = Get_Data_Unit_unit()
			}
			_ = __st_branch114
		}
		__st_value121 := gopurs_runtime.Value{}
		_ = __st_value121
		__local_var_29_108 := __st_ref112
		__callback_fn_123 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_124 := GRec_Main_681564162{false, int64(2), []string{"λ😀", "λ😀"}}
		__callback_fn_125 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_126 := __local_var_29_108
		message_30_122 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_681564162) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_124)
			}
			return gopurs_runtime.Apply(__callback_fn_123, BoxRec_Main_681564162(__callback_arg_124))
		}(gopurs_runtime.FunctionData[func(GRec_Main_681564162) gopurs_runtime.Value](__callback_fn_123)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_125, __callback_arg_126).StrVal())
		_ = message_30_122
		var __t_and_131 bool = false
		if ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "failed")
		}(__local_var_29_108).IntVal) != (0)) != (true) {
			var __t_and_130 bool = false
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "next")
			}(__local_var_29_108).IntVal) == (int64(2)) {
				arrayEq_arg_128 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
						if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "values")
				}(__local_var_29_108)
				_ = arrayEq_arg_128
				arrayEq_arg_129 := []string{"λ😀", "λ😀"}
				_ = arrayEq_arg_129
				__t_and_130 = func() bool {
					arrayEq_leftValue := arrayEq_arg_128
					arrayEq_rightValue := arrayEq_arg_129
					return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_131 = __t_and_130
		}
		result_31_127 := __t_and_131
		_ = result_31_127
		__local_var_32_132 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_122))
		_ = __local_var_32_132
		var __t135 gopurs_runtime.Value
		if (result_31_127) != (true) {
			__t135 = gopurs_runtime.Apply(__local_var_32_132, gopurs_runtime.Value{})
		} else {
			__t135 = Get_Data_Unit_unit()
		}
		_unused21_33_134 := __t135
		_ = _unused21_33_134
		__ffi_effect_arg_137 := message_30_122
		__ffi_effect_arg_138 := result_31_127
		_unused75_33_133 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_137, __ffi_effect_arg_138)
		_ = _unused75_33_133
		__st_array140 := gopurs_runtime.EmptySlice[[]int64]()
		_ = __st_array140
		__st_ref141 := int64(int64(0))
		__st_ref142 := true
		__st_ref143 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), func() gopurs_runtime.Value {
			arr := [][]int64{}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}())
		for {
			if !(__st_ref142) {
				break
			}
			__st_value144 := int64(__st_ref141)
			_ = __st_value144
			var __st_branch145 gopurs_runtime.Value
			if (__st_value144) < (int64(2)) {
				__st_array140 = append(__st_array140, []int64{__st_value144, gopurs_runtime.IntAdd(__st_value144, int64(1))})
				__st_value150 := int64(int64(len(__st_array140)))
				_ = __st_value150
				__st_ref141 = gopurs_runtime.IntAdd(__st_value144, int64(1))
				__st_value151 := int64(__st_ref141)
				_ = __st_value151
				__st_branch145 = Get_Data_Unit_unit()
			} else {
				__st_frozen146 := gopurs_runtime.CopySlice[[]int64](__st_array140)
				__st_value147 := __st_frozen146
				_ = __st_value147
				__st_ref143 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(__st_value144), func() gopurs_runtime.Value {
					arr := __st_value147
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						boxed[i] = gopurs_runtime.IntArray(v)
					}
					return gopurs_runtime.Array(boxed)
				}())
				__st_value148 := __st_ref143
				_ = __st_value148
				__st_ref142 = false
				__st_value149 := __st_ref142
				_ = __st_value149
				__st_branch145 = Get_Data_Unit_unit()
			}
			_ = __st_branch145
		}
		__st_value152 := gopurs_runtime.Value{}
		_ = __st_value152
		__local_var_34_139 := __st_ref143
		__callback_fn_154 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_940452149_1386611502((&Constructor_Data_Show_Show[[][]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_155 := GRec_Main_677406272{false, int64(2), [][]int64{[]int64{int64(0), int64(1)}, []int64{int64(1), int64(2)}}}
		__callback_fn_156 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_940452149_1386611502((&Constructor_Data_Show_Show[[][]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_157 := __local_var_34_139
		message_35_153 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_677406272) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_155)
			}
			return gopurs_runtime.Apply(__callback_fn_154, BoxRec_Main_677406272(__callback_arg_155))
		}(gopurs_runtime.FunctionData[func(GRec_Main_677406272) gopurs_runtime.Value](__callback_fn_154)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_156, __callback_arg_157).StrVal())
		result_36_158 := (((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "failed")
		}(__local_var_34_139).IntVal) != (0)) != (true)) && (((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "next")
		}(__local_var_34_139).IntVal) == (int64(2))) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "values")
		}(__local_var_34_139), func() gopurs_runtime.Value {
			arr := [][]int64{[]int64{int64(0), int64(1)}, []int64{int64(1), int64(2)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).IntVal) != (0)))
		_ = result_36_158
		__local_var_37_159 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_153))
		_ = __local_var_37_159
		var __t162 gopurs_runtime.Value
		if (result_36_158) != (true) {
			__t162 = gopurs_runtime.Apply(__local_var_37_159, gopurs_runtime.Value{})
		} else {
			__t162 = Get_Data_Unit_unit()
		}
		_unused21_38_161 := __t162
		_ = _unused21_38_161
		__ffi_effect_arg_164 := message_35_153
		__ffi_effect_arg_165 := result_36_158
		_unused90_38_160 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_164, __ffi_effect_arg_165)
		_ = _unused90_38_160
		__local_var_39_166 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		refRd_st_168 := gopurs_runtime.AsEffectRef(__local_var_39_166)
		refRd_st_168.Mu.Lock()
		refRd_val_168 := refRd_st_168.Val
		refRd_st_168.Mu.Unlock()
		input_40_167 := refRd_val_168
		__local_var_41_169 := Call_Main_operationResults(input_40_167.IntVal)
		message_42_170 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(11), int64(12)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_41_169)).StrVal())
		arrayEq_arg_172 := __local_var_41_169
		_ = arrayEq_arg_172
		arrayEq_arg_173 := []int64{int64(11), int64(12)}
		_ = arrayEq_arg_173
		result_43_171 := func() bool {
			arrayEq_leftValue := arrayEq_arg_172
			arrayEq_rightValue := arrayEq_arg_173
			arrayEq_left_174 := arrayEq_leftValue
			_ = arrayEq_left_174
			arrayEq_right_174 := arrayEq_rightValue
			_ = arrayEq_right_174
			return gopurs_runtime.EqualIntArray(arrayEq_left_174, arrayEq_right_174)
			return true
		}()
		_ = result_43_171
		__local_var_44_174 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_170))
		_ = __local_var_44_174
		var __t177 gopurs_runtime.Value
		if (result_43_171) != (true) {
			__t177 = gopurs_runtime.Apply(__local_var_44_174, gopurs_runtime.Value{})
		} else {
			__t177 = Get_Data_Unit_unit()
		}
		_unused21_45_176 := __t177
		_ = _unused21_45_176
		__ffi_effect_arg_179 := message_42_170
		__ffi_effect_arg_180 := result_43_171
		_unused104_45_175 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_179, __ffi_effect_arg_180)
		_ = _unused104_45_175
		__local_var_46_181 := Call_Main_skipLoop(input_40_167.IntVal)
		message_47_182 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_46_181))
		result_48_183 := (__local_var_46_181) == (int64(10))
		_ = result_48_183
		__local_var_49_184 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_182))
		_ = __local_var_49_184
		var __t187 gopurs_runtime.Value
		if (result_48_183) != (true) {
			__t187 = gopurs_runtime.Apply(__local_var_49_184, gopurs_runtime.Value{})
		} else {
			__t187 = Get_Data_Unit_unit()
		}
		_unused21_50_186 := __t187
		_ = _unused21_50_186
		__ffi_effect_arg_189 := message_47_182
		__ffi_effect_arg_190 := result_48_183
		_unused109_50_185 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_189, __ffi_effect_arg_190)
		_ = _unused109_50_185
		__local_var_51_191 := Call_Main_freezeSnapshot(input_40_167.IntVal)
		__callback_fn_193 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_35()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))})), "show")
		__callback_arg_194 := GRec_Main_1112261219{[]int64{int64(10), int64(11)}, []int64{int64(10)}}
		__callback_fn_195 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_35()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))})), "show")
		__callback_arg_196 := __local_var_51_191
		message_52_192 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1112261219) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_194)
			}
			return gopurs_runtime.Apply(__callback_fn_193, BoxRec_Main_1112261219(__callback_arg_194))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1112261219) gopurs_runtime.Value](__callback_fn_193)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1112261219) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_196)
			}
			return gopurs_runtime.Apply(__callback_fn_195, BoxRec_Main_1112261219(__callback_arg_196))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1112261219) gopurs_runtime.Value](__callback_fn_195)).StrVal())
		_ = message_52_192
		arrayEq_arg_198 := __local_var_51_191.P_after
		_ = arrayEq_arg_198
		arrayEq_arg_199 := []int64{int64(10), int64(11)}
		_ = arrayEq_arg_199
		var __t_and_202 bool = false
		if func() bool {
			arrayEq_leftValue := arrayEq_arg_198
			arrayEq_rightValue := arrayEq_arg_199
			arrayEq_left_200 := arrayEq_leftValue
			_ = arrayEq_left_200
			arrayEq_right_200 := arrayEq_rightValue
			_ = arrayEq_right_200
			return gopurs_runtime.EqualIntArray(arrayEq_left_200, arrayEq_right_200)
			return true
		}() {
			arrayEq_arg_200 := __local_var_51_191.P_before
			_ = arrayEq_arg_200
			arrayEq_arg_201 := []int64{int64(10)}
			_ = arrayEq_arg_201
			__t_and_202 = func() bool {
				arrayEq_leftValue := arrayEq_arg_200
				arrayEq_rightValue := arrayEq_arg_201
				arrayEq_left_202 := arrayEq_leftValue
				_ = arrayEq_left_202
				arrayEq_right_202 := arrayEq_rightValue
				_ = arrayEq_right_202
				return gopurs_runtime.EqualIntArray(arrayEq_left_202, arrayEq_right_202)
				return true
			}()
		}
		result_53_197 := __t_and_202
		_ = result_53_197
		__local_var_54_203 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_52_192))
		_ = __local_var_54_203
		var __t206 gopurs_runtime.Value
		if (result_53_197) != (true) {
			__t206 = gopurs_runtime.Apply(__local_var_54_203, gopurs_runtime.Value{})
		} else {
			__t206 = Get_Data_Unit_unit()
		}
		_unused21_55_205 := __t206
		_ = _unused21_55_205
		__ffi_effect_arg_208 := message_52_192
		__ffi_effect_arg_209 := result_53_197
		_unused116_55_204 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_208, __ffi_effect_arg_209)
		_ = _unused116_55_204
		__local_var_56_210 := Call_Main_aliasRead(input_40_167.IntVal)
		message_57_211 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(11)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_56_210))
		result_58_212 := (__local_var_56_210) == (int64(11))
		_ = result_58_212
		__local_var_59_213 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_57_211))
		_ = __local_var_59_213
		var __t216 gopurs_runtime.Value
		if (result_58_212) != (true) {
			__t216 = gopurs_runtime.Apply(__local_var_59_213, gopurs_runtime.Value{})
		} else {
			__t216 = Get_Data_Unit_unit()
		}
		_unused21_60_215 := __t216
		_ = _unused21_60_215
		__ffi_effect_arg_218 := message_57_211
		__ffi_effect_arg_219 := result_58_212
		_unused121_60_214 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_218, __ffi_effect_arg_219)
		_ = _unused121_60_214
		__local_var_61_220 := gopurs_runtime.Apply(Call_Main_snapshotRead(input_40_167.IntVal), gopurs_runtime.Int(int64(5))).IntVal
		message_62_221 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_61_220))
		result_63_222 := (__local_var_61_220) == (int64(15))
		_ = result_63_222
		__local_var_64_223 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_62_221))
		_ = __local_var_64_223
		var __t226 gopurs_runtime.Value
		if (result_63_222) != (true) {
			__t226 = gopurs_runtime.Apply(__local_var_64_223, gopurs_runtime.Value{})
		} else {
			__t226 = Get_Data_Unit_unit()
		}
		_unused21_65_225 := __t226
		_ = _unused21_65_225
		__ffi_effect_arg_228 := message_62_221
		__ffi_effect_arg_229 := result_63_222
		_unused126_65_224 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_228, __ffi_effect_arg_229)
		_ = _unused126_65_224
		__ffi_effect_arg_231 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_231)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main___cached_dict_0
}

type Constructor_Main_Emit[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 int64
}

type Constructor_Main_Stop[T_a any] struct {
	Rc uint32
	V0 int64
}

type Constructor_Main_Failed[T_a any] struct {
	Rc uint32
	V0 int64
}

func Call_Main_collect__110832033(step_0 gopurs_runtime.Value, start_1 int64) GRec_Main_1700619174 {
	__st_array0 := []gopurs_runtime.Value{}
	_ = __st_array0
	__st_ref1 := int64(start_1)
	__st_ref2 := true
	__st_ref3 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(start_1), gopurs_runtime.IntArray([]int64{}))
	for {
		if !(__st_ref2) {
			break
		}
		__st_value4 := int64(__st_ref1)
		__st_value5 := gopurs_runtime.Apply(step_0, gopurs_runtime.Int(__st_value4))
		_ = __st_value5
		var __st_branch6 gopurs_runtime.Value
		if __st_value5.Type == 9 && __st_value5.IntVal == 621001451 {
			__st_array0 = append(__st_array0, (*Constructor_Main_Emit[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0)
			__st_value13 := int64(int64(len(__st_array0)))
			_ = __st_value13
			__st_ref1 = (*Constructor_Main_Emit[gopurs_runtime.Value])(__st_value5.UnsafePtr).V1
			__st_value14 := int64(__st_ref1)
			_ = __st_value14
			__st_branch6 = Get_Data_Unit_unit()
		} else {
			if __st_value5.Type == 9 && __st_value5.IntVal == 325197958 {
				__st_frozen9 := gopurs_runtime.CopySlice[gopurs_runtime.Value](__st_array0)
				__st_value10 := __st_frozen9
				__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int((*Constructor_Main_Stop[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(__st_value10))
				__st_value11 := __st_ref3
				_ = __st_value11
				__st_ref2 = false
				__st_value12 := __st_ref2
				_ = __st_value12
				__st_branch6 = Get_Data_Unit_unit()
			} else {
				if __st_value5.Type == 9 && __st_value5.IntVal == 270449853 {
					__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(true), gopurs_runtime.Int((*Constructor_Main_Failed[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.IntArray([]int64{}))
					__st_value7 := __st_ref3
					_ = __st_value7
					__st_ref2 = false
					__st_value8 := __st_ref2
					_ = __st_value8
					__st_branch6 = Get_Data_Unit_unit()
				} else {
					__st_branch6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			}
		}
		_ = __st_branch6
	}
	__st_value15 := gopurs_runtime.Value{}
	_ = __st_value15
	return UnboxRec_Main_1700619174(__st_ref3)
}

func Call_Main_operationResults(initial_0 int64) []int64 {
	cell_2_0 := int64(initial_0)
	_ = cell_2_0
	values_3_2 := []int64{}
	cell_2_0 = gopurs_runtime.IntAdd(initial_0, int64(1))
	assigned_4_3 := int64(cell_2_0)
	values_3_2 = append(values_3_2, assigned_4_3)
	__stPuN_5 := int64(len(values_3_2))
	count_5_4 := __stPuN_5
	current_6_6 := int64(cell_2_0)
	__stPuVal_8 := gopurs_runtime.IntAdd(current_6_6, count_5_4)
	values_3_2 = append(values_3_2, __stPuVal_8)
	__stPuN_8 := int64(len(values_3_2))
	_unused34_7_7 := __stPuN_8
	_ = _unused34_7_7
	return values_3_2
}

func Call_Main_skipLoop(initial_0 int64) int64 {
	__st_ref0 := int64(initial_0)
	for {
		if !(false) {
			break
		}
		__st_value1 := int64(__st_ref0)
		__st_ref0 = gopurs_runtime.IntAdd(__st_value1, int64(1))
		__st_value2 := int64(__st_ref0)
		_ = __st_value2
		_ = Get_Data_Unit_unit()
	}
	__st_value3 := gopurs_runtime.Value{}
	_ = __st_value3
	return __st_ref0
}

func Call_Main_freezeSnapshot(initial_0 int64) GRec_Main_1112261219 {
	__st_array0 := gopurs_runtime.EmptySlice[int64]()
	__st_array0 = append(__st_array0, initial_0)
	__st_value1 := int64(int64(len(__st_array0)))
	_ = __st_value1
	__st_frozen2 := gopurs_runtime.CopySlice[int64](__st_array0)
	__st_value3 := __st_frozen2
	__st_array0 = append(__st_array0, gopurs_runtime.IntAdd(initial_0, int64(1)))
	__st_value4 := int64(int64(len(__st_array0)))
	_ = __st_value4
	__st_frozen5 := gopurs_runtime.CopySlice[int64](__st_array0)
	__st_value6 := __st_frozen5
	return GRec_Main_1112261219{__st_value6, __st_value3}
}

func Call_Main_aliasRead(initial_0 int64) int64 {
	cell_2_0 := int64(initial_0)
	_ = cell_2_0
	cell_2_0 = gopurs_runtime.IntAdd(initial_0, int64(1))
	_unused16_3_2 := int64(cell_2_0)
	_ = _unused16_3_2
	return cell_2_0
}

func Call_Main_snapshotRead(initial_0 int64) gopurs_runtime.Value {
	cell_2_0 := int64(initial_0)
	_ = cell_2_0
	value_3_2 := int64(cell_2_0)
	cell_2_0 = gopurs_runtime.IntAdd(initial_0, int64(1))
	_unused18_4_3 := int64(cell_2_0)
	_ = _unused18_4_3
	return gopurs_runtime.Func(func(offset_5 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_3_2, offset_5.IntVal))
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("failed", "next", "values")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_1386611502_1469227923(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]int64])(unsafe.Pointer(in))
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

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1953100407_1386611502(in *Constructor_Data_Show_Show[[]string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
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

func Rebox_Main_940452149_1386611502(in *Constructor_Data_Show_Show[[][]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_1700619174(orig gopurs_runtime.Value) GRec_Main_1700619174 {
	_ = orig
	clone := struct {
		P_failed bool
		P_next   int64
		P_values []int64
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 == Get___gopurs_record_keys_Main_0() || (recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "failed" && recordProjection_data.RecordKeys3.K1 == "next" && recordProjection_data.RecordKeys3.K2 == "values") {
			clone.P_failed = (recordProjection_data.V0.IntVal) != (0)
			clone.P_next = recordProjection_data.V1.IntVal
			clone.P_values = gopurs_runtime.BorrowIntArray(recordProjection_data.V2)
			return clone
		}
	}
	clone.P_failed = (gopurs_runtime.RecordGet(orig, "failed").IntVal) != (0)
	clone.P_next = gopurs_runtime.RecordGet(orig, "next").IntVal
	clone.P_values = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "values"))
	return clone
}

func BoxRec_Main_1112261219(orig GRec_Main_1112261219) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.IntArray(orig.P_after), gopurs_runtime.IntArray(orig.P_before))
}

func BoxRec_Main_1700619174(orig GRec_Main_1700619174) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), gopurs_runtime.IntArray(orig.P_values))
}

func BoxRec_Main_677406272(orig GRec_Main_677406272) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), func() gopurs_runtime.Value {
		arr := orig.P_values
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.IntArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}())
}

func BoxRec_Main_681564162(orig GRec_Main_681564162) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), gopurs_runtime.StringArray(orig.P_values))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys3("failed", "next", "values")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("after", "before")
