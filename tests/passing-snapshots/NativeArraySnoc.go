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

var cache_Main__dollar_cse_1 gopurs_runtime.Value
var once_Main__dollar_cse_1 sync.Once

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	once_Main__dollar_cse_1.Do(func() {
		cache_Main__dollar_cse_1 = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_1
}

var cache_Main__dollar_cse_15 gopurs_runtime.Value
var once_Main__dollar_cse_15 sync.Once

func Get_Main__dollar_cse_15() gopurs_runtime.Value {
	once_Main__dollar_cse_15.Do(func() {
		cache_Main__dollar_cse_15 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqNumber()))})
	})
	return cache_Main__dollar_cse_15
}

var cache_Main__dollar_cse_16 gopurs_runtime.Value
var once_Main__dollar_cse_16 sync.Once

func Get_Main__dollar_cse_16() gopurs_runtime.Value {
	once_Main__dollar_cse_16.Do(func() {
		cache_Main__dollar_cse_16 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3467499472_1386611502((&Constructor_Data_Show_Show[[]float64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl())})))}
	})
	return cache_Main__dollar_cse_16
}

var cache_Main__dollar_cse_17 gopurs_runtime.Value
var once_Main__dollar_cse_17 sync.Once

func Get_Main__dollar_cse_17() gopurs_runtime.Value {
	once_Main__dollar_cse_17.Do(func() {
		cache_Main__dollar_cse_17 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))})
	})
	return cache_Main__dollar_cse_17
}

var cache_Main__dollar_cse_18 gopurs_runtime.Value
var once_Main__dollar_cse_18 sync.Once

func Get_Main__dollar_cse_18() gopurs_runtime.Value {
	once_Main__dollar_cse_18.Do(func() {
		cache_Main__dollar_cse_18 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_38358956_1386611502((&Constructor_Data_Show_Show[[]bool]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if (_dollar_clause0_0.IntVal) != (0) {
					__t0 = gopurs_runtime.StrWithCodeUnits("true", 4)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.StrWithCodeUnits("false", 5)
			}
		end_branch_0:
			return __t0
		}))})))}
	})
	return cache_Main__dollar_cse_18
}

var cache_Main__dollar_cse_20 gopurs_runtime.Value
var once_Main__dollar_cse_20 sync.Once

func Get_Main__dollar_cse_20() gopurs_runtime.Value {
	once_Main__dollar_cse_20.Do(func() {
		cache_Main__dollar_cse_20 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2058105753_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[int64]]{1, gopurs_runtime.Func2(func(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main___gopurs_localrec_1(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_1), true))
		})})))})
	})
	return cache_Main__dollar_cse_20
}

var cache_Main__dollar_cse_22 gopurs_runtime.Value
var once_Main__dollar_cse_22 sync.Once

func Get_Main__dollar_cse_22() gopurs_runtime.Value {
	once_Main__dollar_cse_22.Do(func() {
		cache_Main__dollar_cse_22 = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_22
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

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_0())
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_dict_6 gopurs_runtime.Value
var once_Main__dollar_dict_6 sync.Once

func Get_Main__dollar_dict_6() gopurs_runtime.Value {
	once_Main__dollar_dict_6.Do(func() {
		cache_Main__dollar_dict_6 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2622893113_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 1358893437 && _dollar_clause0_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_0
				}
			}
			__t0 = Call_Main___gopurs_cold_branch_2(_dollar_clause0_0)
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main__dollar_dict_6
}

var cache_Main__dollar_cse_21 gopurs_runtime.Value
var once_Main__dollar_cse_21 sync.Once

func Get_Main__dollar_cse_21() gopurs_runtime.Value {
	once_Main__dollar_cse_21.Do(func() {
		cache_Main__dollar_cse_21 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_927154015_1386611502((&Constructor_Data_Show_Show[[]*Constructor_Data_List_Types_Cons[int64]]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 1358893437 && _dollar_clause0_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_0
				}
			}
			__t0 = Call_Main___gopurs_cold_branch_3(_dollar_clause0_0)
		end_branch_0:
			return __t0
		}))})))}
	})
	return cache_Main__dollar_cse_21
}

var cache_Main__dollar_dict_7 gopurs_runtime.Value
var once_Main__dollar_dict_7 sync.Once

func Get_Main__dollar_dict_7() gopurs_runtime.Value {
	once_Main__dollar_dict_7.Do(func() {
		cache_Main__dollar_dict_7 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main__dollar_dict_7
}

var cache_Main__dollar_dict_10 gopurs_runtime.Value
var once_Main__dollar_dict_10 sync.Once

func Get_Main__dollar_dict_10() gopurs_runtime.Value {
	once_Main__dollar_dict_10.Do(func() {
		cache_Main__dollar_dict_10 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main__dollar_dict_10
}

var cache_Main__dollar_dict_11 gopurs_runtime.Value
var once_Main__dollar_dict_11 sync.Once

func Get_Main__dollar_dict_11() gopurs_runtime.Value {
	once_Main__dollar_dict_11.Do(func() {
		cache_Main__dollar_dict_11 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main__dollar_dict_11
}

var cache_Main__dollar_dict_14 gopurs_runtime.Value
var once_Main__dollar_dict_14 sync.Once

func Get_Main__dollar_dict_14() gopurs_runtime.Value {
	once_Main__dollar_dict_14.Do(func() {
		cache_Main__dollar_dict_14 = Call_Data_Eq_eqArray(Get_Main___cached_dict_1())
	})
	return cache_Main__dollar_dict_14
}

var cache_Main__dollar_dict_15 gopurs_runtime.Value
var once_Main__dollar_dict_15 sync.Once

func Get_Main__dollar_dict_15() gopurs_runtime.Value {
	once_Main__dollar_dict_15.Do(func() {
		cache_Main__dollar_dict_15 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_940452149_1386611502((&Constructor_Data_Show_Show[[][]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))})))}
	})
	return cache_Main__dollar_dict_15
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

var cache_Main__dollar_cse_45 gopurs_runtime.Value
var once_Main__dollar_cse_45 sync.Once

func Get_Main__dollar_cse_45() gopurs_runtime.Value {
	once_Main__dollar_cse_45.Do(func() {
		cache_Main__dollar_cse_45 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
			_ = __local_var_0_0
			return Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_534961397_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1861316532]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_1, "label").StrVal()) == (gopurs_runtime.RecordGet(rb_2, "label").StrVal())) && ((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_1, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_2, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_1, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_2, "position"), "line").IntVal))) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_1, "values"), gopurs_runtime.RecordGet(rb_2, "values")).IntVal) != (0))))
			})})))})
		}()
	})
	return cache_Main__dollar_cse_45
}

var cache_Main__dollar_cse_55 gopurs_runtime.Value
var once_Main__dollar_cse_55 sync.Once

func Get_Main__dollar_cse_55() gopurs_runtime.Value {
	once_Main__dollar_cse_55.Do(func() {
		cache_Main__dollar_cse_55 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3188215475_1386611502((&Constructor_Data_Show_Show[[]GRec_Main_1861316532]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_26()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"))})))}
	})
	return cache_Main__dollar_cse_55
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

func Get_Main_applyAppend() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(append_0_box gopurs_runtime.Value, values_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_applyAppend(append_0_box, gopurs_runtime.ArrayValues(values_1_box), value_2_box))
	})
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
		__local_var_3_4 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(-7)}
		__local_var_4_5 := gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints"), gopurs_runtime.Int(int64(-7)))
		message_5_6 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_3_4)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_4_5).StrVal())
		arrayEq_arg_8 := __local_var_4_5
		_ = arrayEq_arg_8
		arrayEq_arg_9 := __local_var_3_4
		_ = arrayEq_arg_9
		result_6_7 := func() bool {
			arrayEq_leftValue := arrayEq_arg_8
			arrayEq_rightValue := arrayEq_arg_9
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_6_7
		__local_var_7_10 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_6))
		_ = __local_var_7_10
		var __t13 gopurs_runtime.Value
		if (result_6_7) != (true) {
			__t13 = gopurs_runtime.Apply(__local_var_7_10, gopurs_runtime.Value{})
		} else {
			__t13 = Get_Data_Unit_unit()
		}
		_unused21_8_12 := __t13
		_ = _unused21_8_12
		__ffi_effect_arg_15 := message_5_6
		__ffi_effect_arg_16 := result_6_7
		_unused33_8_11 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_15, __ffi_effect_arg_16)
		_ = _unused33_8_11
		__local_var_9_17 := []int64{int64(42)}
		__local_var_10_18 := gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.IntArray([]int64{}), gopurs_runtime.Int(int64(42)))
		message_11_19 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_9_17)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_10_18).StrVal())
		arrayEq_arg_21 := __local_var_10_18
		_ = arrayEq_arg_21
		arrayEq_arg_22 := __local_var_9_17
		_ = arrayEq_arg_22
		result_12_20 := func() bool {
			arrayEq_leftValue := arrayEq_arg_21
			arrayEq_rightValue := arrayEq_arg_22
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_12_20
		__local_var_13_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_19))
		_ = __local_var_13_23
		var __t26 gopurs_runtime.Value
		if (result_12_20) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_13_23, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_unused21_14_25 := __t26
		_ = _unused21_14_25
		__ffi_effect_arg_28 := message_11_19
		__ffi_effect_arg_29 := result_12_20
		_unused40_14_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _unused40_14_24
		__local_var_15_30 := []float64{1.25, -2.5, 3.75}
		__local_var_16_31 := Call_Data_Array_snoc__2031673812(gopurs_runtime.BorrowFloatArray(gopurs_runtime.RecordGet(input_2_2, "numbers")), 3.75)
		message_17_32 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray(__local_var_15_30)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray(__local_var_16_31)).StrVal())
		arrayEq_arg_34 := __local_var_16_31
		_ = arrayEq_arg_34
		arrayEq_arg_35 := __local_var_15_30
		_ = arrayEq_arg_35
		result_18_33 := func() bool {
			arrayEq_leftValue := arrayEq_arg_34
			arrayEq_rightValue := arrayEq_arg_35
			arrayEq_left_36 := arrayEq_leftValue
			_ = arrayEq_left_36
			arrayEq_right_36 := arrayEq_rightValue
			_ = arrayEq_right_36
			return slices.Equal(arrayEq_left_36, arrayEq_right_36)
			return true
		}()
		_ = result_18_33
		__local_var_19_36 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_17_32))
		_ = __local_var_19_36
		var __t39 gopurs_runtime.Value
		if (result_18_33) != (true) {
			__t39 = gopurs_runtime.Apply(__local_var_19_36, gopurs_runtime.Value{})
		} else {
			__t39 = Get_Data_Unit_unit()
		}
		_unused21_20_38 := __t39
		_ = _unused21_20_38
		__ffi_effect_arg_41 := message_17_32
		__ffi_effect_arg_42 := result_18_33
		_unused49_20_37 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_41, __ffi_effect_arg_42)
		_ = _unused49_20_37
		__local_var_21_43 := []string{"", "λ😀", "last"}
		__local_var_22_44 := Call_Data_Array_snoc__2342910242(gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(input_2_2, "strings")), "last")
		message_23_45 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_21_43)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_22_44)).StrVal())
		arrayEq_arg_47 := __local_var_22_44
		_ = arrayEq_arg_47
		arrayEq_arg_48 := __local_var_21_43
		_ = arrayEq_arg_48
		result_24_46 := func() bool {
			arrayEq_leftValue := arrayEq_arg_47
			arrayEq_rightValue := arrayEq_arg_48
			arrayEq_left_49 := arrayEq_leftValue
			_ = arrayEq_left_49
			arrayEq_right_49 := arrayEq_rightValue
			_ = arrayEq_right_49
			return slices.Equal(arrayEq_left_49, arrayEq_right_49)
			return true
		}()
		_ = result_24_46
		__local_var_25_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_45))
		_ = __local_var_25_49
		var __t52 gopurs_runtime.Value
		if (result_24_46) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_25_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_unused21_26_51 := __t52
		_ = _unused21_26_51
		__ffi_effect_arg_54 := message_23_45
		__ffi_effect_arg_55 := result_24_46
		_unused58_26_50 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_54, __ffi_effect_arg_55)
		_ = _unused58_26_50
		__local_var_27_56 := []bool{true, false, true}
		__local_var_28_57 := Call_Data_Array_snoc__1829638003(func() []bool {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "booleans"))
			unboxed := make([]bool, len(arr))
			for i, v := range arr {
				unboxed[i] = (v.IntVal) != (0)
			}
			return unboxed
		}(), true)
		message_29_58 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_dollar_clause0_29 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t59 gopurs_runtime.Value
			{
				if (_dollar_clause0_29.IntVal) != (0) {
					__t59 = gopurs_runtime.StrWithCodeUnits("true", 4)
					goto end_branch_59
				}
			}
			{
				__t59 = gopurs_runtime.StrWithCodeUnits("false", 5)
			}
		end_branch_59:
			return __t59
		}), func() gopurs_runtime.Value {
			arr := __local_var_27_56
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.Bool(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_dollar_clause0_29 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t60 gopurs_runtime.Value
			{
				if (_dollar_clause0_29.IntVal) != (0) {
					__t60 = gopurs_runtime.StrWithCodeUnits("true", 4)
					goto end_branch_60
				}
			}
			{
				__t60 = gopurs_runtime.StrWithCodeUnits("false", 5)
			}
		end_branch_60:
			return __t60
		}), func() gopurs_runtime.Value {
			arr := __local_var_28_57
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.Bool(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal())
		arrayEq_arg_62 := __local_var_28_57
		_ = arrayEq_arg_62
		arrayEq_arg_63 := __local_var_27_56
		_ = arrayEq_arg_63
		result_30_61 := func() bool {
			arrayEq_leftValue := arrayEq_arg_62
			arrayEq_rightValue := arrayEq_arg_63
			arrayEq_left_64 := arrayEq_leftValue
			_ = arrayEq_left_64
			arrayEq_right_64 := arrayEq_rightValue
			_ = arrayEq_right_64
			return slices.Equal(arrayEq_left_64, arrayEq_right_64)
			return true
		}()
		_ = result_30_61
		__local_var_31_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_58))
		_ = __local_var_31_64
		var __t67 gopurs_runtime.Value
		if (result_30_61) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_31_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_unused21_32_66 := __t67
		_ = _unused21_32_66
		__ffi_effect_arg_69 := message_29_58
		__ffi_effect_arg_70 := result_30_61
		_unused67_32_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _unused67_32_65
		__local_var_33_71 := [][]int64{[]int64{}, []int64{int64(1), int64(2)}, []int64{int64(3)}}
		_ = __local_var_33_71
		__local_var_34_72 := Call_Data_Array_snoc__3649272514(func() [][]int64 {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "arrays"))
			unboxed := make([][]int64, len(arr))
			for i, v := range arr {
				unboxed[i] = gopurs_runtime.BorrowIntArray(v)
			}
			return unboxed
		}(), []int64{int64(3)})
		_ = __local_var_34_72
		message_35_73 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
			arr := __local_var_33_71
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
			arr := __local_var_34_72
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal())
		result_36_74 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()).V0, func() gopurs_runtime.Value {
			arr := __local_var_34_72
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}(), func() gopurs_runtime.Value {
			arr := __local_var_33_71
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).IntVal) != (0)
		_ = result_36_74
		__local_var_37_75 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_35_73))
		_ = __local_var_37_75
		var __t78 gopurs_runtime.Value
		if (result_36_74) != (true) {
			__t78 = gopurs_runtime.Apply(__local_var_37_75, gopurs_runtime.Value{})
		} else {
			__t78 = Get_Data_Unit_unit()
		}
		_unused21_38_77 := __t78
		_ = _unused21_38_77
		__ffi_effect_arg_80 := message_35_73
		__ffi_effect_arg_81 := result_36_74
		_unused80_38_76 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_80, __ffi_effect_arg_81)
		_ = _unused80_38_76
		__local_var_39_82 := []*Constructor_Data_List_Types_Cons[int64]{(*Constructor_Data_List_Types_Cons[int64])(nil), (&Constructor_Data_List_Types_Cons[int64]{1, int64(3), (&Constructor_Data_List_Types_Cons[int64]{1, int64(5), (*Constructor_Data_List_Types_Cons[int64])(nil)})}), (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (*Constructor_Data_List_Types_Cons[int64])(nil)})}
		__local_var_40_83 := Call_Data_Array_snoc__2640853809(gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.RecordGet(input_2_2, "lists"), Rebox_Main_849153993_3704040722), (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (*Constructor_Data_List_Types_Cons[int64])(nil)}))
		message_41_84 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_dollar_clause0_41 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t85 gopurs_runtime.Value
			{
				if _dollar_clause0_41.Type == 9 && _dollar_clause0_41.IntVal == 1358893437 && _dollar_clause0_41.UnsafePtr == nil {
					__t85 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_85
				}
			}
			__t85 = Call_Main___gopurs_cold_branch_5(_dollar_clause0_41)
		end_branch_85:
			return __t85
		}), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_39_82, 1358893437, Rebox_Main_3704040722_849153993)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(_dollar_clause0_41 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t86 gopurs_runtime.Value
			{
				if _dollar_clause0_41.Type == 9 && _dollar_clause0_41.IntVal == 1358893437 && _dollar_clause0_41.UnsafePtr == nil {
					__t86 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_86
				}
			}
			__t86 = Call_Main___gopurs_cold_branch_6(_dollar_clause0_41)
		end_branch_86:
			return __t86
		}), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_40_83, 1358893437, Rebox_Main_3704040722_849153993)).StrVal())
		result_42_87 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2058105753_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[int64]]{1, gopurs_runtime.Func2(func(xs_42 gopurs_runtime.Value, ys_43 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main___gopurs_localrec_8(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_42), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_43), true))
		})})))}), "eq"), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_40_83, 1358893437, Rebox_Main_3704040722_849153993), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_39_82, 1358893437, Rebox_Main_3704040722_849153993)).IntVal) != (0)
		_ = result_42_87
		__local_var_43_90 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_84))
		_ = __local_var_43_90
		var __t93 gopurs_runtime.Value
		if (result_42_87) != (true) {
			__t93 = gopurs_runtime.Apply(__local_var_43_90, gopurs_runtime.Value{})
		} else {
			__t93 = Get_Data_Unit_unit()
		}
		_unused21_44_92 := __t93
		_ = _unused21_44_92
		__ffi_effect_arg_95 := message_41_84
		__ffi_effect_arg_96 := result_42_87
		_unused97_44_91 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_95, __ffi_effect_arg_96)
		_ = _unused97_44_91
		__local_var_45_97 := []int64{int64(11), int64(20), int64(7)}
		__local_var_46_99 := gopurs_runtime.RecordGet(input_2_2, "functions")
		result_47_100 := gopurs_runtime.STArrayThaw(__local_var_46_99)
		_unused8_48_101 := gopurs_runtime.STArrayPush(result_47_100, gopurs_runtime.IntAddFunc(int64(-3)))
		_ = _unused8_48_101
		__local_var_46_98 := func() []int64 {
			arr_val_arrayMap46 := gopurs_runtime.STArrayUnsafeFreeze(result_47_100)
			_ = arr_val_arrayMap46
			arr_go_arrayMap46 := gopurs_runtime.ArrayValues(arr_val_arrayMap46)
			_ = arr_go_arrayMap46
			res_go_arrayMap46 := make([]int64, len(arr_go_arrayMap46))
			for i_arrayMap46, v_arrayMap46 := range arr_go_arrayMap46 {
				_ = v_arrayMap46
				res_go_arrayMap46[i_arrayMap46] = gopurs_runtime.Apply(v_arrayMap46, gopurs_runtime.Int(int64(10))).IntVal
			}
			return res_go_arrayMap46
		}()
		message_47_103 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_45_97)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_46_98)).StrVal())
		arrayEq_arg_105 := __local_var_46_98
		_ = arrayEq_arg_105
		arrayEq_arg_106 := __local_var_45_97
		_ = arrayEq_arg_106
		result_48_104 := func() bool {
			arrayEq_leftValue := arrayEq_arg_105
			arrayEq_rightValue := arrayEq_arg_106
			arrayEq_left_107 := arrayEq_leftValue
			_ = arrayEq_left_107
			arrayEq_right_107 := arrayEq_rightValue
			_ = arrayEq_right_107
			return gopurs_runtime.EqualIntArray(arrayEq_left_107, arrayEq_right_107)
			return true
		}()
		_ = result_48_104
		__local_var_49_107 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_103))
		_ = __local_var_49_107
		var __t110 gopurs_runtime.Value
		if (result_48_104) != (true) {
			__t110 = gopurs_runtime.Apply(__local_var_49_107, gopurs_runtime.Value{})
		} else {
			__t110 = Get_Data_Unit_unit()
		}
		_unused21_50_109 := __t110
		_ = _unused21_50_109
		__ffi_effect_arg_112 := message_47_103
		__ffi_effect_arg_113 := result_48_104
		_unused111_50_108 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_112, __ffi_effect_arg_113)
		_ = _unused111_50_108
		extra_51_114 := GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}}
		__local_var_52_115 := gopurs_runtime.Array2(gopurs_runtime.RecordGet(input_2_2, "entry"), BoxRec_Main_1861316532(extra_51_114))
		result_53_117 := gopurs_runtime.STArrayThawTyped[GRec_Main_1861316532]([]struct {
			P_label    string
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_values []int64
		}{UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry"))}, func(_stElem GRec_Main_1861316532) gopurs_runtime.Value {
			return BoxRec_Main_1861316532(_stElem)
		})
		_unused8_54_118 := gopurs_runtime.STArrayPushTyped[GRec_Main_1861316532](result_53_117, extra_51_114, func(_stElem GRec_Main_1861316532) gopurs_runtime.Value {
			return BoxRec_Main_1861316532(_stElem)
		})
		_ = _unused8_54_118
		__local_var_53_116 := gopurs_runtime.STArrayUnsafeFreeze(result_53_117)
		message_54_119 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_26()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_52_115).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_26()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_53_116).StrVal())
		_ = message_54_119
		var __local_var_55_121 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
		_ = __local_var_55_121
		result_55_120 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_534961397_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1861316532]{1, gopurs_runtime.Func2(func(ra_56 gopurs_runtime.Value, rb_57 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_56, "label").StrVal()) == (gopurs_runtime.RecordGet(rb_57, "label").StrVal())) && ((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_56, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_57, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_56, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_57, "position"), "line").IntVal))) && ((gopurs_runtime.Apply2(__local_var_55_121.V0, gopurs_runtime.RecordGet(ra_56, "values"), gopurs_runtime.RecordGet(rb_57, "values")).IntVal) != (0))))
		})})))}), "eq"), __local_var_53_116, __local_var_52_115).IntVal) != (0)
		_ = result_55_120
		__local_var_56_122 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_119))
		_ = __local_var_56_122
		var __t125 gopurs_runtime.Value
		if (result_55_120) != (true) {
			__t125 = gopurs_runtime.Apply(__local_var_56_122, gopurs_runtime.Value{})
		} else {
			__t125 = Get_Data_Unit_unit()
		}
		_unused21_57_124 := __t125
		_ = _unused21_57_124
		__ffi_effect_arg_127 := message_54_119
		__ffi_effect_arg_128 := result_55_120
		_unused134_57_123 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_127, __ffi_effect_arg_128)
		_ = _unused134_57_123
		arrayIntrinsic_arg_130 := Get_Main_describe()
		_ = arrayIntrinsic_arg_130
		arrayIntrinsic_arg_131 := []*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})}), (&Constructor_Main_Item{1, extra_51_114, (*Constructor_Data_List_Types_Cons[int64])(nil)})}
		_ = arrayIntrinsic_arg_131
		__local_var_58_129 := func() []string {
			arr_val_arrayMap58 := arrayIntrinsic_arg_131
			_ = arr_val_arrayMap58
			arr_go_arrayMap58 := arr_val_arrayMap58
			_ = arr_go_arrayMap58
			res_go_arrayMap58 := make([]string, len(arr_go_arrayMap58))
			for i_arrayMap58, v_arrayMap58 := range arr_go_arrayMap58 {
				res_go_arrayMap58[i_arrayMap58] = Call_Main_describe(v_arrayMap58)
			}
			return res_go_arrayMap58
		}()
		arrayIntrinsic_arg_133 := Get_Main_describe()
		_ = arrayIntrinsic_arg_133
		arrayIntrinsic_arg_134 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})})}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((&Constructor_Main_Item{1, extra_51_114, (*Constructor_Data_List_Types_Cons[int64])(nil)}))})
		_ = arrayIntrinsic_arg_134
		__local_var_59_132 := func() []string {
			arr_val_arrayMap59 := arrayIntrinsic_arg_134
			_ = arr_val_arrayMap59
			arr_go_arrayMap59 := gopurs_runtime.ArrayValues(arr_val_arrayMap59)
			_ = arr_go_arrayMap59
			res_go_arrayMap59 := make([]string, len(arr_go_arrayMap59))
			for i_arrayMap59, v_arrayMap59 := range arr_go_arrayMap59 {
				res_go_arrayMap59[i_arrayMap59] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap59))
			}
			return res_go_arrayMap59
		}()
		message_60_135 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_58_129)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_59_132)).StrVal())
		arrayEq_arg_137 := __local_var_59_132
		_ = arrayEq_arg_137
		arrayEq_arg_138 := __local_var_58_129
		_ = arrayEq_arg_138
		result_61_136 := func() bool {
			arrayEq_leftValue := arrayEq_arg_137
			arrayEq_rightValue := arrayEq_arg_138
			arrayEq_left_139 := arrayEq_leftValue
			_ = arrayEq_left_139
			arrayEq_right_139 := arrayEq_rightValue
			_ = arrayEq_right_139
			return slices.Equal(arrayEq_left_139, arrayEq_right_139)
			return true
		}()
		_ = result_61_136
		__local_var_62_139 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_135))
		_ = __local_var_62_139
		var __t142 gopurs_runtime.Value
		if (result_61_136) != (true) {
			__t142 = gopurs_runtime.Apply(__local_var_62_139, gopurs_runtime.Value{})
		} else {
			__t142 = Get_Data_Unit_unit()
		}
		_unused21_63_141 := __t142
		_ = _unused21_63_141
		__ffi_effect_arg_144 := message_60_135
		__ffi_effect_arg_145 := result_61_136
		_unused151_63_140 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_144, __ffi_effect_arg_145)
		_ = _unused151_63_140
		__local_var_64_146 := []string{"empty"}
		arrayIntrinsic_arg_148 := Get_Main_describe()
		_ = arrayIntrinsic_arg_148
		arrayIntrinsic_arg_149 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((*Constructor_Main_Item)(nil))})
		_ = arrayIntrinsic_arg_149
		__local_var_65_147 := func() []string {
			arr_val_arrayMap65 := arrayIntrinsic_arg_149
			_ = arr_val_arrayMap65
			arr_go_arrayMap65 := gopurs_runtime.ArrayValues(arr_val_arrayMap65)
			_ = arr_go_arrayMap65
			res_go_arrayMap65 := make([]string, len(arr_go_arrayMap65))
			for i_arrayMap65, v_arrayMap65 := range arr_go_arrayMap65 {
				res_go_arrayMap65[i_arrayMap65] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap65))
			}
			return res_go_arrayMap65
		}()
		message_66_150 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_64_146)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_65_147)).StrVal())
		arrayEq_arg_152 := __local_var_65_147
		_ = arrayEq_arg_152
		arrayEq_arg_153 := __local_var_64_146
		_ = arrayEq_arg_153
		result_67_151 := func() bool {
			arrayEq_leftValue := arrayEq_arg_152
			arrayEq_rightValue := arrayEq_arg_153
			arrayEq_left_154 := arrayEq_leftValue
			_ = arrayEq_left_154
			arrayEq_right_154 := arrayEq_rightValue
			_ = arrayEq_right_154
			return slices.Equal(arrayEq_left_154, arrayEq_right_154)
			return true
		}()
		_ = result_67_151
		__local_var_68_154 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_150))
		_ = __local_var_68_154
		var __t157 gopurs_runtime.Value
		if (result_67_151) != (true) {
			__t157 = gopurs_runtime.Apply(__local_var_68_154, gopurs_runtime.Value{})
		} else {
			__t157 = Get_Data_Unit_unit()
		}
		_unused21_69_156 := __t157
		_ = _unused21_69_156
		__ffi_effect_arg_159 := message_66_150
		__ffi_effect_arg_160 := result_67_151
		_unused161_69_155 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_159, __ffi_effect_arg_160)
		_ = _unused161_69_155
		__ffi_effect_arg_162 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(2)))
		__ffi_effect_arg_163 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_162, __ffi_effect_arg_163)
		partialRef_71_164 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints")))
		refRd_st_166 := gopurs_runtime.AsEffectRef(partialRef_71_164)
		refRd_st_166.Mu.Lock()
		refRd_val_166 := refRd_st_166.Val
		refRd_st_166.Mu.Unlock()
		partial_72_165 := refRd_val_166
		__local_var_73_167 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}
		__local_var_74_168 := gopurs_runtime.Apply(partial_72_165, gopurs_runtime.Int(int64(5)))
		message_75_169 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_73_167)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_74_168).StrVal())
		arrayEq_arg_171 := __local_var_74_168
		_ = arrayEq_arg_171
		arrayEq_arg_172 := __local_var_73_167
		_ = arrayEq_arg_172
		result_76_170 := func() bool {
			arrayEq_leftValue := arrayEq_arg_171
			arrayEq_rightValue := arrayEq_arg_172
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_76_170
		__local_var_77_173 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_169))
		_ = __local_var_77_173
		var __t176 gopurs_runtime.Value
		if (result_76_170) != (true) {
			__t176 = gopurs_runtime.Apply(__local_var_77_173, gopurs_runtime.Value{})
		} else {
			__t176 = Get_Data_Unit_unit()
		}
		_unused21_78_175 := __t176
		_ = _unused21_78_175
		__ffi_effect_arg_178 := message_75_169
		__ffi_effect_arg_179 := result_76_170
		_unused183_78_174 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_178, __ffi_effect_arg_179)
		_ = _unused183_78_174
		__local_var_79_180 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(9)}
		__local_var_80_181 := gopurs_runtime.Apply(partial_72_165, gopurs_runtime.Int(int64(9)))
		message_81_182 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_79_180)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_80_181).StrVal())
		arrayEq_arg_184 := __local_var_80_181
		_ = arrayEq_arg_184
		arrayEq_arg_185 := __local_var_79_180
		_ = arrayEq_arg_185
		result_82_183 := func() bool {
			arrayEq_leftValue := arrayEq_arg_184
			arrayEq_rightValue := arrayEq_arg_185
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_82_183
		__local_var_83_186 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_81_182))
		_ = __local_var_83_186
		var __t189 gopurs_runtime.Value
		if (result_82_183) != (true) {
			__t189 = gopurs_runtime.Apply(__local_var_83_186, gopurs_runtime.Value{})
		} else {
			__t189 = Get_Data_Unit_unit()
		}
		_unused21_84_188 := __t189
		_ = _unused21_84_188
		__ffi_effect_arg_191 := message_81_182
		__ffi_effect_arg_192 := result_82_183
		_unused189_84_187 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_191, __ffi_effect_arg_192)
		_ = _unused189_84_187
		aliasRef_85_193 := gopurs_runtime.NewEffectRef(Get_Data_Array_snoc())
		refRd_st_195 := gopurs_runtime.AsEffectRef(aliasRef_85_193)
		refRd_st_195.Mu.Lock()
		refRd_val_195 := refRd_st_195.Val
		refRd_st_195.Mu.Unlock()
		alias_86_194 := refRd_val_195
		__local_var_87_196 := []string{"", "λ😀", "alias"}
		__local_var_88_197 := Call_Main_applyAppend__3199238329(alias_86_194, gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(input_2_2, "strings")), "alias")
		message_89_198 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_87_196)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_88_197)).StrVal())
		arrayEq_arg_200 := __local_var_88_197
		_ = arrayEq_arg_200
		arrayEq_arg_201 := __local_var_87_196
		_ = arrayEq_arg_201
		result_90_199 := func() bool {
			arrayEq_leftValue := arrayEq_arg_200
			arrayEq_rightValue := arrayEq_arg_201
			arrayEq_left_202 := arrayEq_leftValue
			_ = arrayEq_left_202
			arrayEq_right_202 := arrayEq_rightValue
			_ = arrayEq_right_202
			return slices.Equal(arrayEq_left_202, arrayEq_right_202)
			return true
		}()
		_ = result_90_199
		__local_var_91_202 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_89_198))
		_ = __local_var_91_202
		var __t205 gopurs_runtime.Value
		if (result_90_199) != (true) {
			__t205 = gopurs_runtime.Apply(__local_var_91_202, gopurs_runtime.Value{})
		} else {
			__t205 = Get_Data_Unit_unit()
		}
		_unused21_92_204 := __t205
		_ = _unused21_92_204
		__ffi_effect_arg_207 := message_89_198
		__ffi_effect_arg_208 := result_90_199
		_unused207_92_203 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_207, __ffi_effect_arg_208)
		_ = _unused207_92_203
		__local_var_93_209 := []string{"only"}
		__local_var_94_210 := Call_Main_applyAppend__3199238329(alias_86_194, []string{}, "only")
		message_95_211 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_93_209)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_94_210)).StrVal())
		arrayEq_arg_213 := __local_var_94_210
		_ = arrayEq_arg_213
		arrayEq_arg_214 := __local_var_93_209
		_ = arrayEq_arg_214
		result_96_212 := func() bool {
			arrayEq_leftValue := arrayEq_arg_213
			arrayEq_rightValue := arrayEq_arg_214
			arrayEq_left_215 := arrayEq_leftValue
			_ = arrayEq_left_215
			arrayEq_right_215 := arrayEq_rightValue
			_ = arrayEq_right_215
			return slices.Equal(arrayEq_left_215, arrayEq_right_215)
			return true
		}()
		_ = result_96_212
		__local_var_97_215 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_95_211))
		_ = __local_var_97_215
		var __t218 gopurs_runtime.Value
		if (result_96_212) != (true) {
			__t218 = gopurs_runtime.Apply(__local_var_97_215, gopurs_runtime.Value{})
		} else {
			__t218 = Get_Data_Unit_unit()
		}
		_unused21_98_217 := __t218
		_ = _unused21_98_217
		__ffi_effect_arg_220 := message_95_211
		__ffi_effect_arg_221 := result_96_212
		_unused215_98_216 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_220, __ffi_effect_arg_221)
		_ = _unused215_98_216
		firstRef_99_222 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints"), gopurs_runtime.Int(int64(5))))
		refRd_st_224 := gopurs_runtime.AsEffectRef(firstRef_99_222)
		refRd_st_224.Mu.Lock()
		refRd_val_224 := refRd_st_224.Val
		refRd_st_224.Mu.Unlock()
		first_100_223 := refRd_val_224
		__local_var_101_225 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(6)}
		__local_var_102_226 := gopurs_runtime.Apply2(Get_Main_appendInt(), first_100_223, gopurs_runtime.Int(int64(6)))
		message_103_227 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_101_225)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_102_226).StrVal())
		arrayEq_arg_229 := __local_var_102_226
		_ = arrayEq_arg_229
		arrayEq_arg_230 := __local_var_101_225
		_ = arrayEq_arg_230
		result_104_228 := func() bool {
			arrayEq_leftValue := arrayEq_arg_229
			arrayEq_rightValue := arrayEq_arg_230
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_104_228
		__local_var_105_231 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_103_227))
		_ = __local_var_105_231
		var __t234 gopurs_runtime.Value
		if (result_104_228) != (true) {
			__t234 = gopurs_runtime.Apply(__local_var_105_231, gopurs_runtime.Value{})
		} else {
			__t234 = Get_Data_Unit_unit()
		}
		_unused21_106_233 := __t234
		_ = _unused21_106_233
		__ffi_effect_arg_236 := message_103_227
		__ffi_effect_arg_237 := result_104_228
		_unused231_106_232 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_236, __ffi_effect_arg_237)
		_ = _unused231_106_232
		__local_var_107_238 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(8)}
		__local_var_108_239 := gopurs_runtime.Apply2(Get_Main_appendInt(), first_100_223, gopurs_runtime.Int(int64(8)))
		message_109_240 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_107_238)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_108_239).StrVal())
		arrayEq_arg_242 := __local_var_108_239
		_ = arrayEq_arg_242
		arrayEq_arg_243 := __local_var_107_238
		_ = arrayEq_arg_243
		result_110_241 := func() bool {
			arrayEq_leftValue := arrayEq_arg_242
			arrayEq_rightValue := arrayEq_arg_243
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_110_241
		__local_var_111_244 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_109_240))
		_ = __local_var_111_244
		var __t247 gopurs_runtime.Value
		if (result_110_241) != (true) {
			__t247 = gopurs_runtime.Apply(__local_var_111_244, gopurs_runtime.Value{})
		} else {
			__t247 = Get_Data_Unit_unit()
		}
		_unused21_112_246 := __t247
		_ = _unused21_112_246
		__ffi_effect_arg_249 := message_109_240
		__ffi_effect_arg_250 := result_110_241
		_unused237_112_245 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_249, __ffi_effect_arg_250)
		_ = _unused237_112_245
		__local_var_113_251 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}
		message_114_252 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_113_251)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), first_100_223).StrVal())
		arrayEq_arg_254 := first_100_223
		_ = arrayEq_arg_254
		arrayEq_arg_255 := __local_var_113_251
		_ = arrayEq_arg_255
		result_115_253 := func() bool {
			arrayEq_leftValue := arrayEq_arg_254
			arrayEq_rightValue := arrayEq_arg_255
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_115_253
		__local_var_116_256 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_114_252))
		_ = __local_var_116_256
		var __t259 gopurs_runtime.Value
		if (result_115_253) != (true) {
			__t259 = gopurs_runtime.Apply(__local_var_116_256, gopurs_runtime.Value{})
		} else {
			__t259 = Get_Data_Unit_unit()
		}
		_unused21_117_258 := __t259
		_ = _unused21_117_258
		__ffi_effect_arg_261 := message_114_252
		__ffi_effect_arg_262 := result_115_253
		_unused243_117_257 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_261, __ffi_effect_arg_262)
		_ = _unused243_117_257
		refRd_st_264 := gopurs_runtime.AsEffectRef(inputsRef_1_0)
		refRd_st_264.Mu.Lock()
		refRd_val_264 := refRd_st_264.Val
		refRd_st_264.Mu.Unlock()
		preserved_118_263 := refRd_val_264
		__local_var_119_265 := []int64{int64(-2147483648), int64(0), int64(2147483647)}
		message_120_266 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_119_265)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.RecordGet(preserved_118_263, "ints")).StrVal())
		arrayEq_arg_268 := gopurs_runtime.RecordGet(preserved_118_263, "ints")
		_ = arrayEq_arg_268
		arrayEq_arg_269 := __local_var_119_265
		_ = arrayEq_arg_269
		result_121_267 := func() bool {
			arrayEq_leftValue := arrayEq_arg_268
			arrayEq_rightValue := arrayEq_arg_269
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_121_267
		__local_var_122_270 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_120_266))
		_ = __local_var_122_270
		var __t273 gopurs_runtime.Value
		if (result_121_267) != (true) {
			__t273 = gopurs_runtime.Apply(__local_var_122_270, gopurs_runtime.Value{})
		} else {
			__t273 = Get_Data_Unit_unit()
		}
		_unused21_123_272 := __t273
		_ = _unused21_123_272
		__ffi_effect_arg_275 := message_120_266
		__ffi_effect_arg_276 := result_121_267
		_unused255_123_271 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_275, __ffi_effect_arg_276)
		_ = _unused255_123_271
		__local_var_124_277 := [][]int64{[]int64{}, []int64{int64(1), int64(2)}}
		_ = __local_var_124_277
		message_125_278 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
			arr := __local_var_124_277
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), gopurs_runtime.RecordGet(preserved_118_263, "arrays")).StrVal())
		result_126_279 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_5()).V0, gopurs_runtime.RecordGet(preserved_118_263, "arrays"), func() gopurs_runtime.Value {
			arr := __local_var_124_277
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).IntVal) != (0)
		_ = result_126_279
		__local_var_127_280 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_125_278))
		_ = __local_var_127_280
		var __t283 gopurs_runtime.Value
		if (result_126_279) != (true) {
			__t283 = gopurs_runtime.Apply(__local_var_127_280, gopurs_runtime.Value{})
		} else {
			__t283 = Get_Data_Unit_unit()
		}
		_unused21_128_282 := __t283
		_ = _unused21_128_282
		__ffi_effect_arg_285 := message_125_278
		__ffi_effect_arg_286 := result_126_279
		_unused265_128_281 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_285, __ffi_effect_arg_286)
		_ = _unused265_128_281
		__local_var_129_287 := []string{"", "λ😀"}
		message_130_288 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_129_287)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.RecordGet(preserved_118_263, "strings")).StrVal())
		arrayEq_arg_290 := gopurs_runtime.RecordGet(preserved_118_263, "strings")
		_ = arrayEq_arg_290
		arrayEq_arg_291 := __local_var_129_287
		_ = arrayEq_arg_291
		result_131_289 := func() bool {
			arrayEq_leftValue := arrayEq_arg_290
			arrayEq_rightValue := arrayEq_arg_291
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_131_289
		__local_var_132_292 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_130_288))
		_ = __local_var_132_292
		var __t295 gopurs_runtime.Value
		if (result_131_289) != (true) {
			__t295 = gopurs_runtime.Apply(__local_var_132_292, gopurs_runtime.Value{})
		} else {
			__t295 = Get_Data_Unit_unit()
		}
		_unused21_133_294 := __t295
		_ = _unused21_133_294
		__ffi_effect_arg_297 := message_130_288
		__ffi_effect_arg_298 := result_131_289
		_unused273_133_293 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_297, __ffi_effect_arg_298)
		_ = _unused273_133_293
		shared_134_299 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		_ = shared_134_299
		other_135_300 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(20)))
		cellsRef_136_301 := gopurs_runtime.NewEffectRef(gopurs_runtime.BoxTypedSlice([]struct {
			P_cell  gopurs_runtime.Value
			P_label string
		}{struct {
			P_cell  gopurs_runtime.Value
			P_label string
		}{shared_134_299, "shared"}}, BoxRec_Main_3141075777))
		refRd_st_303 := gopurs_runtime.AsEffectRef(cellsRef_136_301)
		refRd_st_303.Mu.Lock()
		refRd_val_303 := refRd_st_303.Val
		refRd_st_303.Mu.Unlock()
		cells_137_302 := refRd_val_303
		result_138_305 := gopurs_runtime.STArrayThaw(cells_137_302)
		_unused8_139_306 := gopurs_runtime.STArrayPushTyped[GRec_Main_3141075777](result_138_305, GRec_Main_3141075777{other_135_300, "other"}, func(_stElem GRec_Main_3141075777) gopurs_runtime.Value {
			return BoxRec_Main_3141075777(_stElem)
		})
		_ = _unused8_139_306
		__local_var_138_304 := gopurs_runtime.STArrayUnsafeFreeze(result_138_305)
		_ = __local_var_138_304
		var __t319 gopurs_runtime.Value
		{
			if (int64(gopurs_runtime.ArrayLength(__local_var_138_304))) == (int64(2)) {
				refWr_st_309 := gopurs_runtime.AsEffectRef(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(__local_var_138_304, 0), "cell"))
				refWr_st_309.Mu.Lock()
				refWr_st_309.Val = gopurs_runtime.Int(int64(41))
				refWr_st_309.Mu.Unlock()
				__t319 = gopurs_runtime.Apply3(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(42)), gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(__local_var_138_304, 1), "cell"), gopurs_runtime.Value{})
				goto end_branch_319
			}
		}
		{
			__local_var_139_310 := int64(gopurs_runtime.ArrayLength(__local_var_138_304))
			message_140_311 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_139_310))
			result_141_312 := (__local_var_139_310) == (int64(2))
			_ = result_141_312
			__local_var_142_313 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_140_311))
			_ = __local_var_142_313
			var __t315 gopurs_runtime.Value
			if (result_141_312) != (true) {
				__t315 = gopurs_runtime.Apply(__local_var_142_313, gopurs_runtime.Value{})
			} else {
				__t315 = Get_Data_Unit_unit()
			}
			_unused21_143_314 := __t315
			_ = _unused21_143_314
			__ffi_effect_arg_317 := message_140_311
			__ffi_effect_arg_318 := result_141_312
			__t319 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_317, __ffi_effect_arg_318)
		}
	end_branch_319:
		_unused310_139_307 := __t319
		_ = _unused310_139_307
		refRd_st_321 := gopurs_runtime.AsEffectRef(shared_134_299)
		refRd_st_321.Mu.Lock()
		refRd_val_321 := refRd_st_321.Val
		refRd_st_321.Mu.Unlock()
		sharedValue_140_320 := refRd_val_321
		refRd_st_323 := gopurs_runtime.AsEffectRef(other_135_300)
		refRd_st_323.Mu.Lock()
		refRd_val_323 := refRd_st_323.Val
		refRd_st_323.Mu.Unlock()
		otherValue_141_322 := refRd_val_323
		_ = otherValue_141_322
		message_142_324 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(41)), "\x0aActual:   ", Data_Show_ShowIntImpl(sharedValue_140_320.IntVal))
		result_143_325 := (sharedValue_140_320.IntVal) == (int64(41))
		_ = result_143_325
		__local_var_144_326 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_142_324))
		_ = __local_var_144_326
		var __t329 gopurs_runtime.Value
		if (result_143_325) != (true) {
			__t329 = gopurs_runtime.Apply(__local_var_144_326, gopurs_runtime.Value{})
		} else {
			__t329 = Get_Data_Unit_unit()
		}
		_unused21_145_328 := __t329
		_ = _unused21_145_328
		__ffi_effect_arg_331 := message_142_324
		__ffi_effect_arg_332 := result_143_325
		_unused323_145_327 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_331, __ffi_effect_arg_332)
		_ = _unused323_145_327
		message_146_333 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(otherValue_141_322.IntVal))
		result_147_334 := (otherValue_141_322.IntVal) == (int64(42))
		_ = result_147_334
		__local_var_148_335 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_146_333))
		_ = __local_var_148_335
		var __t338 gopurs_runtime.Value
		if (result_147_334) != (true) {
			__t338 = gopurs_runtime.Apply(__local_var_148_335, gopurs_runtime.Value{})
		} else {
			__t338 = Get_Data_Unit_unit()
		}
		_unused21_149_337 := __t338
		_ = _unused21_149_337
		__ffi_effect_arg_340 := message_146_333
		__ffi_effect_arg_341 := result_147_334
		_unused328_149_336 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_340, __ffi_effect_arg_341)
		_ = _unused328_149_336
		__local_var_150_342 := int64(gopurs_runtime.ArrayLength(cells_137_302))
		message_151_343 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_150_342))
		result_152_344 := (__local_var_150_342) == (int64(1))
		_ = result_152_344
		__local_var_153_345 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_151_343))
		_ = __local_var_153_345
		var __t348 gopurs_runtime.Value
		if (result_152_344) != (true) {
			__t348 = gopurs_runtime.Apply(__local_var_153_345, gopurs_runtime.Value{})
		} else {
			__t348 = Get_Data_Unit_unit()
		}
		_unused21_154_347 := __t348
		_ = _unused21_154_347
		__ffi_effect_arg_350 := message_151_343
		__ffi_effect_arg_351 := result_152_344
		_unused334_154_346 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_350, __ffi_effect_arg_351)
		_ = _unused334_154_346
		__ffi_effect_arg_353 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_353)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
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
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main___cached_dict_5
}

type Constructor_Main_Empty struct {
	Rc uint32
}

type Constructor_Main_Item struct {
	Rc uint32
	V0 GRec_Main_1861316532
	V1 *Constructor_Data_List_Types_Cons[int64]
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
		return (_dollar_clause0_3 != nil) && ((_dollar_clause1_4 != nil) && (Call_Main___gopurs_localrec_1((_dollar_clause0_3).V1, (_dollar_clause1_4).V1, (_dollar_clause2_5) && (((_dollar_clause1_4).V0.IntVal) == ((_dollar_clause0_3).V0.IntVal)))))
	}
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

//go:noinline
func Call_Main___gopurs_cold_branch_3(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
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
func Call_Main___gopurs_cold_branch_4(cold_arg_0 *Constructor_Main_Item) string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3(":(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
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
				__t3 = gopurs_runtime.ConcatString(":", "Nil")
				goto end_branch_3
			}
		}
		__t3 = Call_Main___gopurs_cold_branch_4(_dollar_clause0_0)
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
		__wsb.WriteString(__t3)
		return
	}
}

func Call_Main_describe(_dollar_clause0_0 *Constructor_Main_Item) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_describe(&__wsb, _dollar_clause0_0)
	return __wsb.Finish()
}

func Call_Main_applyAppend(append_0 gopurs_runtime.Value, values_1 []gopurs_runtime.Value, value_2 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(append_0, gopurs_runtime.Array(values_1), value_2))
}

func Call_Main_applyAppend__3199238329(append_0 gopurs_runtime.Value, values_1 []string, value_2 string) []string {
	return gopurs_runtime.BorrowStringArray(gopurs_runtime.Apply2(append_0, gopurs_runtime.StringArray(values_1), gopurs_runtime.Str(value_2)))
}

//go:noinline
func Call_Main___gopurs_cold_branch_5(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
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
func Call_Main___gopurs_cold_branch_6(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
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

func Call_Main___gopurs_localrec_8(_dollar_clause0_45 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_46 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_47 bool) bool {
	{
		if (_dollar_clause2_47) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_45 == nil {
			return (_dollar_clause1_46 == nil) && (_dollar_clause2_47)
		}
	}
	{
		return (_dollar_clause0_45 != nil) && ((_dollar_clause1_46 != nil) && (Call_Main___gopurs_localrec_8((_dollar_clause0_45).V1, (_dollar_clause1_46).V1, (_dollar_clause2_47) && (((_dollar_clause1_46).V0.IntVal) == ((_dollar_clause0_45).V0.IntVal)))))
	}
}

var cache___gopurs_record_keys_Main_9 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("label", "position", "values")

func Get___gopurs_record_keys_Main_9() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_9
}

var cache___gopurs_record_keys_Main_10 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("column", "line")

func Get___gopurs_record_keys_Main_10() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_10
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

func Rebox_Main_1953100407_1386611502(in *Constructor_Data_Show_Show[[]string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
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

func Rebox_Main_2622893113_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3188215475_1386611502(in *Constructor_Data_Show_Show[[]GRec_Main_1861316532]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3467499472_1386611502(in *Constructor_Data_Show_Show[[]float64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3704040722_849153993(in *Constructor_Data_List_Types_Cons[int64]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = Rebox_Main_3704040722_849153993(in.V1)
	return out
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2737952170(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[bool])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_378698611(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_687527510(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[float64])(unsafe.Pointer(in))
}

func Rebox_Main_38358956_1386611502(in *Constructor_Data_Show_Show[[]bool]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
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
	out := &Constructor_Data_List_Types_Cons[int64]{}
	out.V0 = in.V0.IntVal
	out.V1 = Rebox_Main_849153993_3704040722(in.V1)
	return out
}

func Rebox_Main_927154015_1386611502(in *Constructor_Data_Show_Show[[]*Constructor_Data_List_Types_Cons[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_940452149_1386611502(in *Constructor_Data_Show_Show[[][]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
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

func UnboxRec_Main_3162655302(orig gopurs_runtime.Value) GRec_Main_3162655302 {
	_ = orig
	clone := struct {
		P_column int64
		P_line   int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_10() || (recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line") {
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
