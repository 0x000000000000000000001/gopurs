package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	slices "slices"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1861316532 = struct {
	P_label    string
	P_position GRec_Main_3162655302
	P_values   []int64
}

type GRec_Main_3141075777 = struct {
	P_cell  gopurs_runtime.Value
	P_label string
}

type GRec_Main_3162655302 = struct {
	P_column int64
	P_line   int64
}

type GRec_Main_462672526 = struct {
	P_arrays    [][]int64
	P_booleans  []bool
	P_entry     GRec_Main_1861316532
	P_functions []gopurs_runtime.Value
	P_ints      []int64
	P_lists     []*Constructor_Data_List_Types_Cons[int64]
	P_numbers   []float64
	P_strings   []string
}

var cache_Main_Empty gopurs_runtime.Value
var once_Main_Empty sync.Once

func Get_Main_Empty() gopurs_runtime.Value {
	once_Main_Empty.Do(func() {
		cache_Main_Empty = gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((*Constructor_Main_Item)(nil))}
	})
	return cache_Main_Empty
}

//go:noinline
func Get_Main_Item() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((&Constructor_Main_Item{1, UnboxRec_Main_1861316532(value0), Rebox_Main_849153993_3704040722(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](value1))}))}
		})
	})
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("column", 6)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("line", 4)
		})}))}
	})
	return cache_Main__dollar_dict_1
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_dict_19 gopurs_runtime.Value
var once_Main__dollar_dict_19 sync.Once

func Get_Main__dollar_dict_19() gopurs_runtime.Value {
	once_Main__dollar_dict_19.Do(func() {
		cache_Main__dollar_dict_19 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("values", 6)
		})}))}
	})
	return cache_Main__dollar_dict_19
}

var cache_Main__dollar_dict_21 gopurs_runtime.Value
var once_Main__dollar_dict_21 sync.Once

func Get_Main__dollar_dict_21() gopurs_runtime.Value {
	once_Main__dollar_dict_21.Do(func() {
		cache_Main__dollar_dict_21 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("position", 8)
		})}))}
	})
	return cache_Main__dollar_dict_21
}

var cache_Main__dollar_dict_26 gopurs_runtime.Value
var once_Main__dollar_dict_26 sync.Once

func Get_Main__dollar_dict_26() gopurs_runtime.Value {
	once_Main__dollar_dict_26.Do(func() {
		cache_Main__dollar_dict_26 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("label", 5)
		})}))}
	})
	return cache_Main__dollar_dict_26
}

func Get_Main_describe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](_dollar_clause0_0_box)))
	})
}

func Get_Main_appendInt() gopurs_runtime.Value {
	return Get_Data_Array_snoc()
}

func Get_Main_appendItem() gopurs_runtime.Value {
	return Get_Data_Array_snoc()
}

func Get_Main_applyAppend__3199238329() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(append_0_box gopurs_runtime.Value, values_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StringArray(Call_Main_applyAppend__3199238329(append_0_box, gopurs_runtime.BorrowStringArray(values_1_box), value_2_box.StrVal()))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__native_fn_1 := func(n_0 int64) int64 {
			return gopurs_runtime.IntMulGuardedLeft(n_0, int64(2), (int64(1))<<(52))
		}
		inputsRef_1_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_462672526(GRec_Main_462672526{[][]int64{[]int64{}, []int64{int64(1), int64(2)}}, []bool{true, false}, GRec_Main_1861316532{"kept", GRec_Main_3162655302{int64(7), int64(11)}, []int64{int64(13), int64(17)}}, gopurs_runtime.ArrayValues(gopurs_runtime.Array2(gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_1(n_0.IntVal))
		}), __native_fn_1))), []int64{int64(-2147483648), int64(0), int64(2147483647)}, []*Constructor_Data_List_Types_Cons[int64]{(*Constructor_Data_List_Types_Cons[int64])(nil), (&Constructor_Data_List_Types_Cons[int64]{1, int64(3), (&Constructor_Data_List_Types_Cons[int64]{1, int64(5), (*Constructor_Data_List_Types_Cons[int64])(nil)})})}, []float64{1.25, -2.5}, []string{"", "λ😀"}}))
		refRd_st_3 := gopurs_runtime.AsEffectRef(inputsRef_1_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		input_2_2 := refRd_val_3
		__local_var_3_4 := gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints"), gopurs_runtime.Int(int64(-7)))
		message_4_5 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(-7)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_3_4).StrVal())
		arrayEq_arg_7 := __local_var_3_4
		_ = arrayEq_arg_7
		arrayEq_arg_8 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(-7)}
		_ = arrayEq_arg_8
		result_5_6 := func() bool {
			arrayEq_leftValue := arrayEq_arg_7
			arrayEq_rightValue := arrayEq_arg_8
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_5_6
		__local_var_6_9 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_5))
		_ = __local_var_6_9
		var __t12 gopurs_runtime.Value
		if (result_5_6) != (true) {
			__t12 = gopurs_runtime.Apply(__local_var_6_9, gopurs_runtime.Value{})
		} else {
			__t12 = Get_Data_Unit_unit()
		}
		_unused21_7_11 := __t12
		_ = _unused21_7_11
		__ffi_effect_arg_14 := message_4_5
		__ffi_effect_arg_15 := result_5_6
		_unused33_7_10 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_14, __ffi_effect_arg_15)
		_ = _unused33_7_10
		__local_var_8_16 := gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.IntArray([]int64{}), gopurs_runtime.Int(int64(42)))
		message_9_17 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(42)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_8_16).StrVal())
		arrayEq_arg_19 := __local_var_8_16
		_ = arrayEq_arg_19
		arrayEq_arg_20 := []int64{int64(42)}
		_ = arrayEq_arg_20
		result_10_18 := func() bool {
			arrayEq_leftValue := arrayEq_arg_19
			arrayEq_rightValue := arrayEq_arg_20
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_10_18
		__local_var_11_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_17))
		_ = __local_var_11_21
		var __t24 gopurs_runtime.Value
		if (result_10_18) != (true) {
			__t24 = gopurs_runtime.Apply(__local_var_11_21, gopurs_runtime.Value{})
		} else {
			__t24 = Get_Data_Unit_unit()
		}
		_unused21_12_23 := __t24
		_ = _unused21_12_23
		__ffi_effect_arg_26 := message_9_17
		__ffi_effect_arg_27 := result_10_18
		_unused40_12_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		_ = _unused40_12_22
		__local_var_13_28 := Call_Data_Array_snoc__2031673812(gopurs_runtime.BorrowFloatArray(gopurs_runtime.RecordGet(input_2_2, "numbers")), 3.75)
		message_14_29 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{1.25, -2.5, 3.75})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray(__local_var_13_28)).StrVal())
		arrayEq_arg_31 := __local_var_13_28
		_ = arrayEq_arg_31
		arrayEq_arg_32 := []float64{1.25, -2.5, 3.75}
		_ = arrayEq_arg_32
		result_15_30 := func() bool {
			arrayEq_leftValue := arrayEq_arg_31
			arrayEq_rightValue := arrayEq_arg_32
			arrayEq_left_33 := arrayEq_leftValue
			_ = arrayEq_left_33
			arrayEq_right_33 := arrayEq_rightValue
			_ = arrayEq_right_33
			return slices.Equal(arrayEq_left_33, arrayEq_right_33)
			return true
		}()
		_ = result_15_30
		__local_var_16_33 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_29))
		_ = __local_var_16_33
		var __t36 gopurs_runtime.Value
		if (result_15_30) != (true) {
			__t36 = gopurs_runtime.Apply(__local_var_16_33, gopurs_runtime.Value{})
		} else {
			__t36 = Get_Data_Unit_unit()
		}
		_unused21_17_35 := __t36
		_ = _unused21_17_35
		__ffi_effect_arg_38 := message_14_29
		__ffi_effect_arg_39 := result_15_30
		_unused49_17_34 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_38, __ffi_effect_arg_39)
		_ = _unused49_17_34
		__local_var_18_40 := Call_Data_Array_snoc__2342910242(gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(input_2_2, "strings")), "last")
		message_19_41 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{"", "λ😀", "last"})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_18_40)).StrVal())
		arrayEq_arg_43 := __local_var_18_40
		_ = arrayEq_arg_43
		arrayEq_arg_44 := []string{"", "λ😀", "last"}
		_ = arrayEq_arg_44
		result_20_42 := func() bool {
			arrayEq_leftValue := arrayEq_arg_43
			arrayEq_rightValue := arrayEq_arg_44
			arrayEq_left_45 := arrayEq_leftValue
			_ = arrayEq_left_45
			arrayEq_right_45 := arrayEq_rightValue
			_ = arrayEq_right_45
			return slices.Equal(arrayEq_left_45, arrayEq_right_45)
			return true
		}()
		_ = result_20_42
		__local_var_21_45 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_41))
		_ = __local_var_21_45
		var __t48 gopurs_runtime.Value
		if (result_20_42) != (true) {
			__t48 = gopurs_runtime.Apply(__local_var_21_45, gopurs_runtime.Value{})
		} else {
			__t48 = Get_Data_Unit_unit()
		}
		_unused21_22_47 := __t48
		_ = _unused21_22_47
		__ffi_effect_arg_50 := message_19_41
		__ffi_effect_arg_51 := result_20_42
		_unused58_22_46 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_50, __ffi_effect_arg_51)
		_ = _unused58_22_46
		__local_var_23_52 := Call_Data_Array_snoc__1829638003(func() []bool {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "booleans"))
			unboxed := make([]bool, len(arr))
			for i, v := range arr {
				unboxed[i] = (v.IntVal) != (0)
			}
			return unboxed
		}(), true)
		message_24_53 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_dollar_clause0_24 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t54 gopurs_runtime.Value
			{
				if (_dollar_clause0_24.IntVal) != (0) {
					__t54 = gopurs_runtime.StrWithCodeUnits("true", 4)
					goto end_branch_54
				}
			}
			{
				__t54 = gopurs_runtime.StrWithCodeUnits("false", 5)
			}
		end_branch_54:
			return __t54
		}), func() gopurs_runtime.Value {
			arr := []bool{true, false, true}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.Bool(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_dollar_clause0_24 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t55 gopurs_runtime.Value
			{
				if (_dollar_clause0_24.IntVal) != (0) {
					__t55 = gopurs_runtime.StrWithCodeUnits("true", 4)
					goto end_branch_55
				}
			}
			{
				__t55 = gopurs_runtime.StrWithCodeUnits("false", 5)
			}
		end_branch_55:
			return __t55
		}), func() gopurs_runtime.Value {
			arr := __local_var_23_52
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.Bool(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal())
		arrayEq_arg_57 := __local_var_23_52
		_ = arrayEq_arg_57
		arrayEq_arg_58 := []bool{true, false, true}
		_ = arrayEq_arg_58
		result_25_56 := func() bool {
			arrayEq_leftValue := arrayEq_arg_57
			arrayEq_rightValue := arrayEq_arg_58
			arrayEq_left_59 := arrayEq_leftValue
			_ = arrayEq_left_59
			arrayEq_right_59 := arrayEq_rightValue
			_ = arrayEq_right_59
			return slices.Equal(arrayEq_left_59, arrayEq_right_59)
			return true
		}()
		_ = result_25_56
		__local_var_26_59 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_53))
		_ = __local_var_26_59
		var __t62 gopurs_runtime.Value
		if (result_25_56) != (true) {
			__t62 = gopurs_runtime.Apply(__local_var_26_59, gopurs_runtime.Value{})
		} else {
			__t62 = Get_Data_Unit_unit()
		}
		_unused21_27_61 := __t62
		_ = _unused21_27_61
		__ffi_effect_arg_64 := message_24_53
		__ffi_effect_arg_65 := result_25_56
		_unused67_27_60 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_64, __ffi_effect_arg_65)
		_ = _unused67_27_60
		__local_var_28_66 := Call_Data_Array_snoc__3649272514(func() [][]int64 {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "arrays"))
			unboxed := make([][]int64, len(arr))
			for i, v := range arr {
				unboxed[i] = gopurs_runtime.BorrowIntArray(v)
			}
			return unboxed
		}(), []int64{int64(3)})
		_ = __local_var_28_66
		message_29_67 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
			arr := [][]int64{[]int64{}, []int64{int64(1), int64(2)}, []int64{int64(3)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
			arr := __local_var_28_66
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal())
		result_30_68 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, func() gopurs_runtime.Value {
			arr := __local_var_28_66
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}(), func() gopurs_runtime.Value {
			arr := [][]int64{[]int64{}, []int64{int64(1), int64(2)}, []int64{int64(3)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).IntVal) != (0)
		_ = result_30_68
		__local_var_31_69 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_67))
		_ = __local_var_31_69
		var __t72 gopurs_runtime.Value
		if (result_30_68) != (true) {
			__t72 = gopurs_runtime.Apply(__local_var_31_69, gopurs_runtime.Value{})
		} else {
			__t72 = Get_Data_Unit_unit()
		}
		_unused21_32_71 := __t72
		_ = _unused21_32_71
		__ffi_effect_arg_74 := message_29_67
		__ffi_effect_arg_75 := result_30_68
		_unused80_32_70 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_74, __ffi_effect_arg_75)
		_ = _unused80_32_70
		__local_var_33_76 := Call_Data_Array_snoc__2640853809(gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.RecordGet(input_2_2, "lists"), Rebox_Main_849153993_3704040722), (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (*Constructor_Data_List_Types_Cons[int64])(nil)}))
		message_34_77 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_dollar_clause0_34 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t78 gopurs_runtime.Value
			{
				if _dollar_clause0_34.Type == 9 && _dollar_clause0_34.IntVal == 1358893437 && _dollar_clause0_34.UnsafePtr == nil {
					__t78 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_78
				}
			}
			__t78 = Call_Main___gopurs_cold_branch_1(_dollar_clause0_34)
		end_branch_78:
			return __t78
		}), gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Data_List_Types_Cons[int64]{(*Constructor_Data_List_Types_Cons[int64])(nil), (&Constructor_Data_List_Types_Cons[int64]{1, int64(3), (&Constructor_Data_List_Types_Cons[int64]{1, int64(5), (*Constructor_Data_List_Types_Cons[int64])(nil)})}), (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (*Constructor_Data_List_Types_Cons[int64])(nil)})}, 1358893437, Rebox_Main_3704040722_849153993)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_dollar_clause0_34 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t79 gopurs_runtime.Value
			{
				if _dollar_clause0_34.Type == 9 && _dollar_clause0_34.IntVal == 1358893437 && _dollar_clause0_34.UnsafePtr == nil {
					__t79 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_79
				}
			}
			__t79 = Call_Main___gopurs_cold_branch_2(_dollar_clause0_34)
		end_branch_79:
			return __t79
		}), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_33_76, 1358893437, Rebox_Main_3704040722_849153993)).StrVal())
		result_35_80 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2058105753_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[int64]]{1, gopurs_runtime.Func2(func(xs_35 gopurs_runtime.Value, ys_36 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main___gopurs_localrec_4(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_35), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_36), true))
		})})))}), "eq"), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_33_76, 1358893437, Rebox_Main_3704040722_849153993), gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Data_List_Types_Cons[int64]{(*Constructor_Data_List_Types_Cons[int64])(nil), (&Constructor_Data_List_Types_Cons[int64]{1, int64(3), (&Constructor_Data_List_Types_Cons[int64]{1, int64(5), (*Constructor_Data_List_Types_Cons[int64])(nil)})}), (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (*Constructor_Data_List_Types_Cons[int64])(nil)})}, 1358893437, Rebox_Main_3704040722_849153993)).IntVal) != (0)
		_ = result_35_80
		__local_var_36_83 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_77))
		_ = __local_var_36_83
		var __t86 gopurs_runtime.Value
		if (result_35_80) != (true) {
			__t86 = gopurs_runtime.Apply(__local_var_36_83, gopurs_runtime.Value{})
		} else {
			__t86 = Get_Data_Unit_unit()
		}
		_unused21_37_85 := __t86
		_ = _unused21_37_85
		__ffi_effect_arg_88 := message_34_77
		__ffi_effect_arg_89 := result_35_80
		_unused97_37_84 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_88, __ffi_effect_arg_89)
		_ = _unused97_37_84
		__local_var_38_91 := gopurs_runtime.RecordGet(input_2_2, "functions")
		__st_array92 := gopurs_runtime.CopySliceExtra[gopurs_runtime.Value](gopurs_runtime.ArrayValues(__local_var_38_91), 1)
		__st_array92 = append(__st_array92, gopurs_runtime.IntAddFunc(int64(-3)))
		__st_value93 := int64(int64(len(__st_array92)))
		_ = __st_value93
		__local_var_38_90 := func() []int64 {
			arr_val_arrayMap38 := __st_array92
			_ = arr_val_arrayMap38
			arr_go_arrayMap38 := arr_val_arrayMap38
			_ = arr_go_arrayMap38
			res_go_arrayMap38 := make([]int64, len(arr_go_arrayMap38))
			for i_arrayMap38, v_arrayMap38 := range arr_go_arrayMap38 {
				_ = v_arrayMap38
				res_go_arrayMap38[i_arrayMap38] = gopurs_runtime.Apply(v_arrayMap38, gopurs_runtime.Int(int64(10))).IntVal
			}
			return res_go_arrayMap38
		}()
		message_39_95 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(11), int64(20), int64(7)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_38_90)).StrVal())
		arrayEq_arg_97 := __local_var_38_90
		_ = arrayEq_arg_97
		arrayEq_arg_98 := []int64{int64(11), int64(20), int64(7)}
		_ = arrayEq_arg_98
		result_40_96 := func() bool {
			arrayEq_leftValue := arrayEq_arg_97
			arrayEq_rightValue := arrayEq_arg_98
			arrayEq_left_99 := arrayEq_leftValue
			_ = arrayEq_left_99
			arrayEq_right_99 := arrayEq_rightValue
			_ = arrayEq_right_99
			return gopurs_runtime.EqualIntArray(arrayEq_left_99, arrayEq_right_99)
			return true
		}()
		_ = result_40_96
		__local_var_41_99 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_39_95))
		_ = __local_var_41_99
		var __t102 gopurs_runtime.Value
		if (result_40_96) != (true) {
			__t102 = gopurs_runtime.Apply(__local_var_41_99, gopurs_runtime.Value{})
		} else {
			__t102 = Get_Data_Unit_unit()
		}
		_unused21_42_101 := __t102
		_ = _unused21_42_101
		__ffi_effect_arg_104 := message_39_95
		__ffi_effect_arg_105 := result_40_96
		_unused111_42_100 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_105)
		_ = _unused111_42_100
		__local_var_43_106 := gopurs_runtime.Array2(gopurs_runtime.RecordGet(input_2_2, "entry"), BoxRec_Main_1861316532(GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}}))
		__st_array108 := gopurs_runtime.CopySliceExtra[GRec_Main_1861316532]([]struct {
			P_label    string
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_values []int64
		}{UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry"))}, 1)
		__st_array108 = append(__st_array108, GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}})
		__st_value109 := int64(int64(len(__st_array108)))
		_ = __st_value109
		__local_var_44_107 := __st_array108
		message_45_110 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_26()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_43_106).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_26()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice(__local_var_44_107, BoxRec_Main_1861316532)).StrVal())
		_ = message_45_110
		var __local_var_46_112 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
		_ = __local_var_46_112
		result_46_111 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_534961397_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1861316532]{1, gopurs_runtime.Func2(func(ra_47 gopurs_runtime.Value, rb_48 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_47, "label").StrVal()) == (gopurs_runtime.RecordGet(rb_48, "label").StrVal())) && ((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_47, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_48, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_47, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_48, "position"), "line").IntVal))) && ((gopurs_runtime.Apply2(__local_var_46_112.V0, gopurs_runtime.RecordGet(ra_47, "values"), gopurs_runtime.RecordGet(rb_48, "values")).IntVal) != (0))))
		})})))}), "eq"), gopurs_runtime.BoxTypedSlice(__local_var_44_107, BoxRec_Main_1861316532), __local_var_43_106).IntVal) != (0)
		_ = result_46_111
		__local_var_47_113 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_110))
		_ = __local_var_47_113
		var __t116 gopurs_runtime.Value
		if (result_46_111) != (true) {
			__t116 = gopurs_runtime.Apply(__local_var_47_113, gopurs_runtime.Value{})
		} else {
			__t116 = Get_Data_Unit_unit()
		}
		_unused21_48_115 := __t116
		_ = _unused21_48_115
		__ffi_effect_arg_118 := message_45_110
		__ffi_effect_arg_119 := result_46_111
		_unused134_48_114 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_118, __ffi_effect_arg_119)
		_ = _unused134_48_114
		arrayIntrinsic_arg_121 := Get_Main_describe()
		_ = arrayIntrinsic_arg_121
		arrayIntrinsic_arg_122 := []*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})}), (&Constructor_Main_Item{1, struct {
			P_label    string
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_values []int64
		}{"new", struct {
			P_column int64
			P_line   int64
		}{int64(19), int64(23)}, []int64{int64(29)}}, (*Constructor_Data_List_Types_Cons[int64])(nil)})}
		_ = arrayIntrinsic_arg_122
		__local_var_49_120 := func() []string {
			arr_val_arrayMap49 := arrayIntrinsic_arg_122
			_ = arr_val_arrayMap49
			arr_go_arrayMap49 := arr_val_arrayMap49
			_ = arr_go_arrayMap49
			res_go_arrayMap49 := make([]string, len(arr_go_arrayMap49))
			for i_arrayMap49, v_arrayMap49 := range arr_go_arrayMap49 {
				res_go_arrayMap49[i_arrayMap49] = Call_Main_describe(v_arrayMap49)
			}
			return res_go_arrayMap49
		}()
		arrayIntrinsic_arg_124 := Get_Main_describe()
		_ = arrayIntrinsic_arg_124
		arrayIntrinsic_arg_125 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})})}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((&Constructor_Main_Item{1, GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}}, (*Constructor_Data_List_Types_Cons[int64])(nil)}))})
		_ = arrayIntrinsic_arg_125
		__local_var_50_123 := func() []string {
			arr_val_arrayMap50 := arrayIntrinsic_arg_125
			_ = arr_val_arrayMap50
			arr_go_arrayMap50 := gopurs_runtime.ArrayValues(arr_val_arrayMap50)
			_ = arr_go_arrayMap50
			res_go_arrayMap50 := make([]string, len(arr_go_arrayMap50))
			for i_arrayMap50, v_arrayMap50 := range arr_go_arrayMap50 {
				res_go_arrayMap50[i_arrayMap50] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap50))
			}
			return res_go_arrayMap50
		}()
		message_51_126 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_49_120)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_50_123)).StrVal())
		arrayEq_arg_128 := __local_var_50_123
		_ = arrayEq_arg_128
		arrayEq_arg_129 := __local_var_49_120
		_ = arrayEq_arg_129
		result_52_127 := func() bool {
			arrayEq_leftValue := arrayEq_arg_128
			arrayEq_rightValue := arrayEq_arg_129
			arrayEq_left_130 := arrayEq_leftValue
			_ = arrayEq_left_130
			arrayEq_right_130 := arrayEq_rightValue
			_ = arrayEq_right_130
			return slices.Equal(arrayEq_left_130, arrayEq_right_130)
			return true
		}()
		_ = result_52_127
		__local_var_53_130 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_126))
		_ = __local_var_53_130
		var __t133 gopurs_runtime.Value
		if (result_52_127) != (true) {
			__t133 = gopurs_runtime.Apply(__local_var_53_130, gopurs_runtime.Value{})
		} else {
			__t133 = Get_Data_Unit_unit()
		}
		_unused21_54_132 := __t133
		_ = _unused21_54_132
		__ffi_effect_arg_135 := message_51_126
		__ffi_effect_arg_136 := result_52_127
		_unused151_54_131 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_135, __ffi_effect_arg_136)
		_ = _unused151_54_131
		arrayIntrinsic_arg_138 := Get_Main_describe()
		_ = arrayIntrinsic_arg_138
		arrayIntrinsic_arg_139 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((*Constructor_Main_Item)(nil))})
		_ = arrayIntrinsic_arg_139
		__local_var_55_137 := func() []string {
			arr_val_arrayMap55 := arrayIntrinsic_arg_139
			_ = arr_val_arrayMap55
			arr_go_arrayMap55 := gopurs_runtime.ArrayValues(arr_val_arrayMap55)
			_ = arr_go_arrayMap55
			res_go_arrayMap55 := make([]string, len(arr_go_arrayMap55))
			for i_arrayMap55, v_arrayMap55 := range arr_go_arrayMap55 {
				res_go_arrayMap55[i_arrayMap55] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap55))
			}
			return res_go_arrayMap55
		}()
		message_56_140 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{"empty"})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_55_137)).StrVal())
		arrayEq_arg_142 := __local_var_55_137
		_ = arrayEq_arg_142
		arrayEq_arg_143 := []string{"empty"}
		_ = arrayEq_arg_143
		result_57_141 := func() bool {
			arrayEq_leftValue := arrayEq_arg_142
			arrayEq_rightValue := arrayEq_arg_143
			arrayEq_left_144 := arrayEq_leftValue
			_ = arrayEq_left_144
			arrayEq_right_144 := arrayEq_rightValue
			_ = arrayEq_right_144
			return slices.Equal(arrayEq_left_144, arrayEq_right_144)
			return true
		}()
		_ = result_57_141
		__local_var_58_144 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_56_140))
		_ = __local_var_58_144
		var __t147 gopurs_runtime.Value
		if (result_57_141) != (true) {
			__t147 = gopurs_runtime.Apply(__local_var_58_144, gopurs_runtime.Value{})
		} else {
			__t147 = Get_Data_Unit_unit()
		}
		_unused21_59_146 := __t147
		_ = _unused21_59_146
		__ffi_effect_arg_149 := message_56_140
		__ffi_effect_arg_150 := result_57_141
		_unused161_59_145 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_149, __ffi_effect_arg_150)
		_ = _unused161_59_145
		__ffi_effect_arg_152 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(2)))
		__ffi_effect_arg_153 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_152, __ffi_effect_arg_153)
		partialRef_61_154 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints")))
		refRd_st_156 := gopurs_runtime.AsEffectRef(partialRef_61_154)
		refRd_st_156.Mu.Lock()
		refRd_val_156 := refRd_st_156.Val
		refRd_st_156.Mu.Unlock()
		partial_62_155 := refRd_val_156
		__local_var_63_157 := gopurs_runtime.Apply(partial_62_155, gopurs_runtime.Int(int64(5)))
		message_64_158 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_63_157).StrVal())
		arrayEq_arg_160 := __local_var_63_157
		_ = arrayEq_arg_160
		arrayEq_arg_161 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}
		_ = arrayEq_arg_161
		result_65_159 := func() bool {
			arrayEq_leftValue := arrayEq_arg_160
			arrayEq_rightValue := arrayEq_arg_161
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_65_159
		__local_var_66_162 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_64_158))
		_ = __local_var_66_162
		var __t165 gopurs_runtime.Value
		if (result_65_159) != (true) {
			__t165 = gopurs_runtime.Apply(__local_var_66_162, gopurs_runtime.Value{})
		} else {
			__t165 = Get_Data_Unit_unit()
		}
		_unused21_67_164 := __t165
		_ = _unused21_67_164
		__ffi_effect_arg_167 := message_64_158
		__ffi_effect_arg_168 := result_65_159
		_unused183_67_163 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_167, __ffi_effect_arg_168)
		_ = _unused183_67_163
		__local_var_68_169 := gopurs_runtime.Apply(partial_62_155, gopurs_runtime.Int(int64(9)))
		message_69_170 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(9)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_68_169).StrVal())
		arrayEq_arg_172 := __local_var_68_169
		_ = arrayEq_arg_172
		arrayEq_arg_173 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(9)}
		_ = arrayEq_arg_173
		result_70_171 := func() bool {
			arrayEq_leftValue := arrayEq_arg_172
			arrayEq_rightValue := arrayEq_arg_173
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_70_171
		__local_var_71_174 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_69_170))
		_ = __local_var_71_174
		var __t177 gopurs_runtime.Value
		if (result_70_171) != (true) {
			__t177 = gopurs_runtime.Apply(__local_var_71_174, gopurs_runtime.Value{})
		} else {
			__t177 = Get_Data_Unit_unit()
		}
		_unused21_72_176 := __t177
		_ = _unused21_72_176
		__ffi_effect_arg_179 := message_69_170
		__ffi_effect_arg_180 := result_70_171
		_unused189_72_175 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_179, __ffi_effect_arg_180)
		_ = _unused189_72_175
		aliasRef_73_181 := gopurs_runtime.NewEffectRef(Get_Data_Array_snoc())
		refRd_st_183 := gopurs_runtime.AsEffectRef(aliasRef_73_181)
		refRd_st_183.Mu.Lock()
		refRd_val_183 := refRd_st_183.Val
		refRd_st_183.Mu.Unlock()
		alias_74_182 := refRd_val_183
		__local_var_75_184 := Call_Main_applyAppend__3199238329(alias_74_182, gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(input_2_2, "strings")), "alias")
		message_76_185 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{"", "λ😀", "alias"})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_75_184)).StrVal())
		arrayEq_arg_187 := __local_var_75_184
		_ = arrayEq_arg_187
		arrayEq_arg_188 := []string{"", "λ😀", "alias"}
		_ = arrayEq_arg_188
		result_77_186 := func() bool {
			arrayEq_leftValue := arrayEq_arg_187
			arrayEq_rightValue := arrayEq_arg_188
			arrayEq_left_189 := arrayEq_leftValue
			_ = arrayEq_left_189
			arrayEq_right_189 := arrayEq_rightValue
			_ = arrayEq_right_189
			return slices.Equal(arrayEq_left_189, arrayEq_right_189)
			return true
		}()
		_ = result_77_186
		__local_var_78_189 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_76_185))
		_ = __local_var_78_189
		var __t192 gopurs_runtime.Value
		if (result_77_186) != (true) {
			__t192 = gopurs_runtime.Apply(__local_var_78_189, gopurs_runtime.Value{})
		} else {
			__t192 = Get_Data_Unit_unit()
		}
		_unused21_79_191 := __t192
		_ = _unused21_79_191
		__ffi_effect_arg_194 := message_76_185
		__ffi_effect_arg_195 := result_77_186
		_unused207_79_190 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_194, __ffi_effect_arg_195)
		_ = _unused207_79_190
		__local_var_80_196 := Call_Main_applyAppend__3199238329(alias_74_182, []string{}, "only")
		message_81_197 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{"only"})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_80_196)).StrVal())
		arrayEq_arg_199 := __local_var_80_196
		_ = arrayEq_arg_199
		arrayEq_arg_200 := []string{"only"}
		_ = arrayEq_arg_200
		result_82_198 := func() bool {
			arrayEq_leftValue := arrayEq_arg_199
			arrayEq_rightValue := arrayEq_arg_200
			arrayEq_left_201 := arrayEq_leftValue
			_ = arrayEq_left_201
			arrayEq_right_201 := arrayEq_rightValue
			_ = arrayEq_right_201
			return slices.Equal(arrayEq_left_201, arrayEq_right_201)
			return true
		}()
		_ = result_82_198
		__local_var_83_201 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_81_197))
		_ = __local_var_83_201
		var __t204 gopurs_runtime.Value
		if (result_82_198) != (true) {
			__t204 = gopurs_runtime.Apply(__local_var_83_201, gopurs_runtime.Value{})
		} else {
			__t204 = Get_Data_Unit_unit()
		}
		_unused21_84_203 := __t204
		_ = _unused21_84_203
		__ffi_effect_arg_206 := message_81_197
		__ffi_effect_arg_207 := result_82_198
		_unused215_84_202 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_206, __ffi_effect_arg_207)
		_ = _unused215_84_202
		firstRef_85_208 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints"), gopurs_runtime.Int(int64(5))))
		refRd_st_210 := gopurs_runtime.AsEffectRef(firstRef_85_208)
		refRd_st_210.Mu.Lock()
		refRd_val_210 := refRd_st_210.Val
		refRd_st_210.Mu.Unlock()
		first_86_209 := refRd_val_210
		__local_var_87_211 := gopurs_runtime.Apply2(Get_Main_appendInt(), first_86_209, gopurs_runtime.Int(int64(6)))
		message_88_212 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(6)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_87_211).StrVal())
		arrayEq_arg_214 := __local_var_87_211
		_ = arrayEq_arg_214
		arrayEq_arg_215 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(6)}
		_ = arrayEq_arg_215
		result_89_213 := func() bool {
			arrayEq_leftValue := arrayEq_arg_214
			arrayEq_rightValue := arrayEq_arg_215
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_89_213
		__local_var_90_216 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_88_212))
		_ = __local_var_90_216
		var __t219 gopurs_runtime.Value
		if (result_89_213) != (true) {
			__t219 = gopurs_runtime.Apply(__local_var_90_216, gopurs_runtime.Value{})
		} else {
			__t219 = Get_Data_Unit_unit()
		}
		_unused21_91_218 := __t219
		_ = _unused21_91_218
		__ffi_effect_arg_221 := message_88_212
		__ffi_effect_arg_222 := result_89_213
		_unused231_91_217 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_221, __ffi_effect_arg_222)
		_ = _unused231_91_217
		__local_var_92_223 := gopurs_runtime.Apply2(Get_Main_appendInt(), first_86_209, gopurs_runtime.Int(int64(8)))
		message_93_224 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(8)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_92_223).StrVal())
		arrayEq_arg_226 := __local_var_92_223
		_ = arrayEq_arg_226
		arrayEq_arg_227 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(8)}
		_ = arrayEq_arg_227
		result_94_225 := func() bool {
			arrayEq_leftValue := arrayEq_arg_226
			arrayEq_rightValue := arrayEq_arg_227
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_94_225
		__local_var_95_228 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_93_224))
		_ = __local_var_95_228
		var __t231 gopurs_runtime.Value
		if (result_94_225) != (true) {
			__t231 = gopurs_runtime.Apply(__local_var_95_228, gopurs_runtime.Value{})
		} else {
			__t231 = Get_Data_Unit_unit()
		}
		_unused21_96_230 := __t231
		_ = _unused21_96_230
		__ffi_effect_arg_233 := message_93_224
		__ffi_effect_arg_234 := result_94_225
		_unused237_96_229 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_233, __ffi_effect_arg_234)
		_ = _unused237_96_229
		message_97_235 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), first_86_209).StrVal())
		arrayEq_arg_237 := first_86_209
		_ = arrayEq_arg_237
		arrayEq_arg_238 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}
		_ = arrayEq_arg_238
		result_98_236 := func() bool {
			arrayEq_leftValue := arrayEq_arg_237
			arrayEq_rightValue := arrayEq_arg_238
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_98_236
		__local_var_99_239 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_97_235))
		_ = __local_var_99_239
		var __t242 gopurs_runtime.Value
		if (result_98_236) != (true) {
			__t242 = gopurs_runtime.Apply(__local_var_99_239, gopurs_runtime.Value{})
		} else {
			__t242 = Get_Data_Unit_unit()
		}
		_unused21_100_241 := __t242
		_ = _unused21_100_241
		__ffi_effect_arg_244 := message_97_235
		__ffi_effect_arg_245 := result_98_236
		_unused243_100_240 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_244, __ffi_effect_arg_245)
		_ = _unused243_100_240
		refRd_st_247 := gopurs_runtime.AsEffectRef(inputsRef_1_0)
		refRd_st_247.Mu.Lock()
		refRd_val_247 := refRd_st_247.Val
		refRd_st_247.Mu.Unlock()
		preserved_101_246 := refRd_val_247
		message_102_248 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647)})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.RecordGet(preserved_101_246, "ints")).StrVal())
		arrayEq_arg_250 := gopurs_runtime.RecordGet(preserved_101_246, "ints")
		_ = arrayEq_arg_250
		arrayEq_arg_251 := []int64{int64(-2147483648), int64(0), int64(2147483647)}
		_ = arrayEq_arg_251
		result_103_249 := func() bool {
			arrayEq_leftValue := arrayEq_arg_250
			arrayEq_rightValue := arrayEq_arg_251
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_103_249
		__local_var_104_252 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_102_248))
		_ = __local_var_104_252
		var __t255 gopurs_runtime.Value
		if (result_103_249) != (true) {
			__t255 = gopurs_runtime.Apply(__local_var_104_252, gopurs_runtime.Value{})
		} else {
			__t255 = Get_Data_Unit_unit()
		}
		_unused21_105_254 := __t255
		_ = _unused21_105_254
		__ffi_effect_arg_257 := message_102_248
		__ffi_effect_arg_258 := result_103_249
		_unused255_105_253 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_257, __ffi_effect_arg_258)
		_ = _unused255_105_253
		message_106_259 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
			arr := [][]int64{[]int64{}, []int64{int64(1), int64(2)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), gopurs_runtime.RecordGet(preserved_101_246, "arrays")).StrVal())
		result_107_260 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()).V0, gopurs_runtime.RecordGet(preserved_101_246, "arrays"), func() gopurs_runtime.Value {
			arr := [][]int64{[]int64{}, []int64{int64(1), int64(2)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).IntVal) != (0)
		_ = result_107_260
		__local_var_108_261 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_106_259))
		_ = __local_var_108_261
		var __t264 gopurs_runtime.Value
		if (result_107_260) != (true) {
			__t264 = gopurs_runtime.Apply(__local_var_108_261, gopurs_runtime.Value{})
		} else {
			__t264 = Get_Data_Unit_unit()
		}
		_unused21_109_263 := __t264
		_ = _unused21_109_263
		__ffi_effect_arg_266 := message_106_259
		__ffi_effect_arg_267 := result_107_260
		_unused265_109_262 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_266, __ffi_effect_arg_267)
		_ = _unused265_109_262
		message_110_268 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray([]string{"", "λ😀"})).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.RecordGet(preserved_101_246, "strings")).StrVal())
		arrayEq_arg_270 := gopurs_runtime.RecordGet(preserved_101_246, "strings")
		_ = arrayEq_arg_270
		arrayEq_arg_271 := []string{"", "λ😀"}
		_ = arrayEq_arg_271
		result_111_269 := func() bool {
			arrayEq_leftValue := arrayEq_arg_270
			arrayEq_rightValue := arrayEq_arg_271
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_111_269
		__local_var_112_272 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_110_268))
		_ = __local_var_112_272
		var __t275 gopurs_runtime.Value
		if (result_111_269) != (true) {
			__t275 = gopurs_runtime.Apply(__local_var_112_272, gopurs_runtime.Value{})
		} else {
			__t275 = Get_Data_Unit_unit()
		}
		_unused21_113_274 := __t275
		_ = _unused21_113_274
		__ffi_effect_arg_277 := message_110_268
		__ffi_effect_arg_278 := result_111_269
		_unused273_113_273 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_277, __ffi_effect_arg_278)
		_ = _unused273_113_273
		shared_114_279 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		_ = shared_114_279
		other_115_280 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(20)))
		cellsRef_116_281 := gopurs_runtime.NewEffectRef(gopurs_runtime.BoxTypedSlice([]struct {
			P_cell  gopurs_runtime.Value
			P_label string
		}{struct {
			P_cell  gopurs_runtime.Value
			P_label string
		}{shared_114_279, "shared"}}, BoxRec_Main_3141075777))
		refRd_st_283 := gopurs_runtime.AsEffectRef(cellsRef_116_281)
		refRd_st_283.Mu.Lock()
		refRd_val_283 := refRd_st_283.Val
		refRd_st_283.Mu.Unlock()
		cells_117_282 := refRd_val_283
		__st_array285 := gopurs_runtime.CopySliceExtra[GRec_Main_3141075777](func() []GRec_Main_3141075777 {
			_ua_src := cells_117_282
			_ = _ua_src
			if _ua_typed, _ua_ok := gopurs_runtime.TryUnboxTypedSlice[struct {
				P_cell  gopurs_runtime.Value
				P_label string
			}](_ua_src); _ua_ok {
				return _ua_typed
			}
			_ua_arr := gopurs_runtime.ArrayValues(_ua_src)
			_ = _ua_arr
			_ua_out := make([]struct {
				P_cell  gopurs_runtime.Value
				P_label string
			}, len(_ua_arr))
			if len(_ua_arr) > 0 && _ua_arr[0].Type == gopurs_runtime.TypeRecord2 && _ua_arr[0].IntVal == 0 && _ua_arr[0].UnsafePtr != nil {
				_keys0 := (*gopurs_runtime.RecordData2)(_ua_arr[0].UnsafePtr).RecordKeys2
				if _keys0 != nil && _keys0.K0 == "cell" && _keys0.K1 == "label" {
					for _ua_i, _ua_v := range _ua_arr {
						if _ua_v.Type == gopurs_runtime.TypeRecord2 && _ua_v.IntVal == 0 && _ua_v.UnsafePtr != nil {
							_d := (*gopurs_runtime.RecordData2)(_ua_v.UnsafePtr)
							if _d.RecordKeys2 == _keys0 {
								_ua_out[_ua_i] = struct {
									P_cell  gopurs_runtime.Value
									P_label string
								}{_d.V0, _d.V1.StrVal()}
								continue
							}
						}
						_ua_out[_ua_i] = UnboxRec_Main_3141075777(_ua_v)
					}
					return _ua_out
				}
			}

			for _ua_i, _ua_v := range _ua_arr {
				_ua_out[_ua_i] = UnboxRec_Main_3141075777(_ua_v)
			}
			return _ua_out
		}(), 1)
		__st_array285 = append(__st_array285, GRec_Main_3141075777{other_115_280, "other"})
		__st_value286 := int64(int64(len(__st_array285)))
		_ = __st_value286
		withOther_118_284 := __st_array285
		_ = withOther_118_284
		var __t299 gopurs_runtime.Value
		{
			if (int64(len(withOther_118_284))) == (int64(2)) {
				refWr_st_289 := gopurs_runtime.AsEffectRef(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(gopurs_runtime.BoxTypedSlice(withOther_118_284, BoxRec_Main_3141075777), 0), "cell"))
				refWr_st_289.Mu.Lock()
				refWr_st_289.Val = gopurs_runtime.Int(int64(41))
				refWr_st_289.Mu.Unlock()
				__t299 = gopurs_runtime.Apply3(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(42)), gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(gopurs_runtime.BoxTypedSlice(withOther_118_284, BoxRec_Main_3141075777), 1), "cell"), gopurs_runtime.Value{})
				goto end_branch_299
			}
		}
		{
			__local_var_119_290 := int64(len(withOther_118_284))
			message_120_291 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_119_290))
			result_121_292 := (__local_var_119_290) == (int64(2))
			_ = result_121_292
			__local_var_122_293 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_120_291))
			_ = __local_var_122_293
			var __t295 gopurs_runtime.Value
			if (result_121_292) != (true) {
				__t295 = gopurs_runtime.Apply(__local_var_122_293, gopurs_runtime.Value{})
			} else {
				__t295 = Get_Data_Unit_unit()
			}
			_unused21_123_294 := __t295
			_ = _unused21_123_294
			__ffi_effect_arg_297 := message_120_291
			__ffi_effect_arg_298 := result_121_292
			__t299 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_297, __ffi_effect_arg_298)
		}
	end_branch_299:
		_unused310_119_287 := __t299
		_ = _unused310_119_287
		refRd_st_301 := gopurs_runtime.AsEffectRef(shared_114_279)
		refRd_st_301.Mu.Lock()
		refRd_val_301 := refRd_st_301.Val
		refRd_st_301.Mu.Unlock()
		sharedValue_120_300 := refRd_val_301
		refRd_st_303 := gopurs_runtime.AsEffectRef(other_115_280)
		refRd_st_303.Mu.Lock()
		refRd_val_303 := refRd_st_303.Val
		refRd_st_303.Mu.Unlock()
		otherValue_121_302 := refRd_val_303
		_ = otherValue_121_302
		message_122_304 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(41)), "\x0aActual:   ", Data_Show_ShowIntImpl(sharedValue_120_300.IntVal))
		result_123_305 := (sharedValue_120_300.IntVal) == (int64(41))
		_ = result_123_305
		__local_var_124_306 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_122_304))
		_ = __local_var_124_306
		var __t309 gopurs_runtime.Value
		if (result_123_305) != (true) {
			__t309 = gopurs_runtime.Apply(__local_var_124_306, gopurs_runtime.Value{})
		} else {
			__t309 = Get_Data_Unit_unit()
		}
		_unused21_125_308 := __t309
		_ = _unused21_125_308
		__ffi_effect_arg_311 := message_122_304
		__ffi_effect_arg_312 := result_123_305
		_unused323_125_307 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_311, __ffi_effect_arg_312)
		_ = _unused323_125_307
		message_126_313 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(otherValue_121_302.IntVal))
		result_127_314 := (otherValue_121_302.IntVal) == (int64(42))
		_ = result_127_314
		__local_var_128_315 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_126_313))
		_ = __local_var_128_315
		var __t318 gopurs_runtime.Value
		if (result_127_314) != (true) {
			__t318 = gopurs_runtime.Apply(__local_var_128_315, gopurs_runtime.Value{})
		} else {
			__t318 = Get_Data_Unit_unit()
		}
		_unused21_129_317 := __t318
		_ = _unused21_129_317
		__ffi_effect_arg_320 := message_126_313
		__ffi_effect_arg_321 := result_127_314
		_unused328_129_316 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_320, __ffi_effect_arg_321)
		_ = _unused328_129_316
		__local_var_130_322 := int64(gopurs_runtime.ArrayLength(cells_117_282))
		message_131_323 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_130_322))
		result_132_324 := (__local_var_130_322) == (int64(1))
		_ = result_132_324
		__local_var_133_325 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_131_323))
		_ = __local_var_133_325
		var __t328 gopurs_runtime.Value
		if (result_132_324) != (true) {
			__t328 = gopurs_runtime.Apply(__local_var_133_325, gopurs_runtime.Value{})
		} else {
			__t328 = Get_Data_Unit_unit()
		}
		_unused21_134_327 := __t328
		_ = _unused21_134_327
		__ffi_effect_arg_330 := message_131_323
		__ffi_effect_arg_331 := result_132_324
		_unused334_134_326 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_330, __ffi_effect_arg_331)
		_ = _unused334_134_326
		__ffi_effect_arg_333 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_333)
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

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main___cached_dict_2
}

type Constructor_Main_Empty struct {
	Rc uint32
}

type Constructor_Main_Item struct {
	Rc uint32
	V0 GRec_Main_1861316532
	V1 *Constructor_Data_List_Types_Cons[int64]
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 *Constructor_Main_Item) string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := (cold_arg_0).V1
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
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, gopurs_runtime.Int(listMap_0_cur.V0)).StrVal()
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

func Write_Main_describe(__wsb *gopurs_runtime.StringBuilder, _dollar_clause0_0 *Constructor_Main_Item) {
	if _dollar_clause0_0 == nil {
		__wsb.WriteString("empty")
		return
	} else {
		__callback_fn_0 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		_ = __callback_fn_0
		__callback_arg_1 := (_dollar_clause0_0).V0.P_position
		_ = __callback_arg_1
		var __t3 string
		{
			var __t_tag_2 *Constructor_Data_List_Types_Cons[int64] = (_dollar_clause0_0).V1
			_ = __t_tag_2
			if __t_tag_2 == nil {
				__t3 = "Nil"
				goto end_branch_3
			}
		}
		__t3 = Call_Main___gopurs_cold_branch_0(_dollar_clause0_0)
	end_branch_3:
		__wsb.WriteString((_dollar_clause0_0).V0.P_label)
		__wsb.WriteByte(byte(58))
		__wsb.WriteString(func(__native_callback func(GRec_Main_3162655302) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_1)
			}
			return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_3162655302(__callback_arg_1))
		}(gopurs_runtime.FunctionData[func(GRec_Main_3162655302) gopurs_runtime.Value](__callback_fn_0)).StrVal())
		__wsb.WriteByte(byte(58))
		__wsb.WriteString(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray((_dollar_clause0_0).V0.P_values)).StrVal())
		__wsb.WriteByte(byte(58))
		__wsb.WriteString(__t3)
		return
	}
}

func Call_Main_describe(_dollar_clause0_0 *Constructor_Main_Item) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_describe(&__wsb, _dollar_clause0_0)
	return __wsb.Finish()
}

func Call_Main_applyAppend__3199238329(append_0 gopurs_runtime.Value, values_1 []string, value_2 string) []string {
	return gopurs_runtime.BorrowStringArray(gopurs_runtime.Apply2(append_0, gopurs_runtime.StringArray(values_1), gopurs_runtime.Str(value_2)))
}

//go:noinline
func Call_Main___gopurs_cold_branch_1(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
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

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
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

func Call_Main___gopurs_localrec_4(_dollar_clause0_38 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_39 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_40 bool) bool {
	{
		if (_dollar_clause2_40) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_38 == nil {
			return (_dollar_clause1_39 == nil) && (_dollar_clause2_40)
		}
	}
	{
		return (_dollar_clause0_38 != nil) && ((_dollar_clause1_39 != nil) && (Call_Main___gopurs_localrec_4((_dollar_clause0_38).V1, (_dollar_clause1_39).V1, (_dollar_clause2_40) && (((_dollar_clause1_39).V0.IntVal) == ((_dollar_clause0_38).V0.IntVal)))))
	}
}

var cache___gopurs_record_keys_Main_5 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("label", "position", "values")

func Get___gopurs_record_keys_Main_5() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_5
}

var cache___gopurs_record_keys_Main_6 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("cell", "label")

func Get___gopurs_record_keys_Main_6() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_6
}

var cache___gopurs_record_keys_Main_7 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("column", "line")

func Get___gopurs_record_keys_Main_7() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_7
}

func Rebox_Main_1386611502_1469227923(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]int64])(unsafe.Pointer(in))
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

func Rebox_Main_1469227923_1386611502(in *Constructor_Data_Show_Show[[]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2058105753_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[int64]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3704040722_849153993(in *Constructor_Data_List_Types_Cons[int64]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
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
		_node.V0 = gopurs_runtime.Int(_cur.V0)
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

func Rebox_Main_534961397_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_1861316532]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_849153993_3704040722(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[int64] {
	if in == nil {
		return nil
	}
	var _head, _tail *Constructor_Data_List_Types_Cons[int64]
	var _slab []Constructor_Data_List_Types_Cons[int64]
	var _sidx int
	_scap := 64
	for _cur := in; _cur != nil; _cur = _cur.V1 {
		var _node *Constructor_Data_List_Types_Cons[int64]
		if _sidx < len(_slab) {
			_node = &_slab[_sidx]
			_sidx++
		} else {
			_slab = make([]Constructor_Data_List_Types_Cons[int64], _scap)
			_node = &_slab[0]
			_sidx = 1
			if _scap < 4096 {
				_scap <<= 1
			}
		}
		_node.V0 = _cur.V0.IntVal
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

func UnboxRec_Main_1861316532(orig gopurs_runtime.Value) GRec_Main_1861316532 {
	_ = orig
	clone := struct {
		P_label    string
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_values []int64
	}{}
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	clone.P_position = UnboxRec_Main_3162655302(gopurs_runtime.RecordGet(orig, "position"))
	clone.P_values = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "values"))
	return clone
}

func UnboxRec_Main_3141075777(orig gopurs_runtime.Value) GRec_Main_3141075777 {
	_ = orig
	clone := struct {
		P_cell  gopurs_runtime.Value
		P_label string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_6() || (recordProjection_keys != nil && recordProjection_keys.K0 == "cell" && recordProjection_keys.K1 == "label") {
			clone.P_cell = recordProjection_value0
			clone.P_label = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_cell = gopurs_runtime.RecordGet(orig, "cell")
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_7() || (recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line") {
			clone.P_column = recordProjection_value0
			clone.P_line = recordProjection_value1
			return clone
		}
	}
	clone.P_column = gopurs_runtime.RecordGet(orig, "column").IntVal
	clone.P_line = gopurs_runtime.RecordGet(orig, "line").IntVal
	return clone
}

func BoxRec_Main_1861316532(orig GRec_Main_1861316532) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_label), BoxRec_Main_3162655302(orig.P_position), gopurs_runtime.IntArray(orig.P_values))
}

func BoxRec_Main_3141075777(orig GRec_Main_3141075777) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, orig.P_cell, gopurs_runtime.Str(orig.P_label))
}

func BoxRec_Main_3162655302(orig GRec_Main_3162655302) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line))
}

func BoxRec_Main_462672526(orig GRec_Main_462672526) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_4d61696e_0, []gopurs_runtime.Value{func() gopurs_runtime.Value {
		arr := orig.P_arrays
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.IntArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}(), func() gopurs_runtime.Value {
		arr := orig.P_booleans
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.Bool(v)
		}
		return gopurs_runtime.Array(boxed)
	}(), BoxRec_Main_1861316532(orig.P_entry), gopurs_runtime.Array(orig.P_functions), gopurs_runtime.IntArray(orig.P_ints), gopurs_runtime.BoxReboxedStructPtrSlice(orig.P_lists, 1358893437, Rebox_Main_3704040722_849153993), gopurs_runtime.FloatArray(orig.P_numbers), gopurs_runtime.StringArray(orig.P_strings)})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys3("label", "position", "values")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("cell", "label")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("arrays", "booleans", "entry", "functions", "ints", "lists", "numbers", "strings")
