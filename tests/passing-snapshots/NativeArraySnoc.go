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
			return func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(n_0, int64(2))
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
		arrayIntrinsic_arg_99 := func(f_46 gopurs_runtime.Value) int64 {
			return gopurs_runtime.Apply(f_46, gopurs_runtime.Int(int64(10))).IntVal
		}
		_ = arrayIntrinsic_arg_99
		__local_var_46_100 := gopurs_runtime.RecordGet(input_2_2, "functions")
		result_47_101 := gopurs_runtime.STArrayThaw(__local_var_46_100)
		_unused8_48_102 := gopurs_runtime.STArrayPush(result_47_101, gopurs_runtime.IntAddFunc(int64(-3)))
		_ = _unused8_48_102
		arrayIntrinsic_arg_103 := gopurs_runtime.STArrayUnsafeFreeze(result_47_101)
		_ = arrayIntrinsic_arg_103
		__local_var_46_98 := func() []int64 {
			arr_val_arrayMap46 := arrayIntrinsic_arg_103
			_ = arr_val_arrayMap46
			arr_go_arrayMap46 := gopurs_runtime.ArrayValues(arr_val_arrayMap46)
			_ = arr_go_arrayMap46
			res_go_arrayMap46 := make([]int64, len(arr_go_arrayMap46))
			for i_arrayMap46, v_arrayMap46 := range arr_go_arrayMap46 {
				res_go_arrayMap46[i_arrayMap46] = arrayIntrinsic_arg_99(v_arrayMap46)
			}
			return res_go_arrayMap46
		}()
		message_47_104 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_45_97)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_46_98)).StrVal())
		arrayEq_arg_106 := __local_var_46_98
		_ = arrayEq_arg_106
		arrayEq_arg_107 := __local_var_45_97
		_ = arrayEq_arg_107
		result_48_105 := func() bool {
			arrayEq_leftValue := arrayEq_arg_106
			arrayEq_rightValue := arrayEq_arg_107
			arrayEq_left_108 := arrayEq_leftValue
			_ = arrayEq_left_108
			arrayEq_right_108 := arrayEq_rightValue
			_ = arrayEq_right_108
			return gopurs_runtime.EqualIntArray(arrayEq_left_108, arrayEq_right_108)
			return true
		}()
		_ = result_48_105
		__local_var_49_108 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_47_104))
		_ = __local_var_49_108
		var __t111 gopurs_runtime.Value
		if (result_48_105) != (true) {
			__t111 = gopurs_runtime.Apply(__local_var_49_108, gopurs_runtime.Value{})
		} else {
			__t111 = Get_Data_Unit_unit()
		}
		_unused21_50_110 := __t111
		_ = _unused21_50_110
		__ffi_effect_arg_113 := message_47_104
		__ffi_effect_arg_114 := result_48_105
		_unused111_50_109 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_113, __ffi_effect_arg_114)
		_ = _unused111_50_109
		extra_51_115 := GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}}
		__local_var_52_116 := gopurs_runtime.Array2(gopurs_runtime.RecordGet(input_2_2, "entry"), BoxRec_Main_1861316532(extra_51_115))
		result_53_118 := gopurs_runtime.STArrayThawTyped[GRec_Main_1861316532]([]struct {
			P_label    string
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_values []int64
		}{UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry"))}, func(_stElem GRec_Main_1861316532) gopurs_runtime.Value {
			return BoxRec_Main_1861316532(_stElem)
		})
		_unused8_54_119 := gopurs_runtime.STArrayPushTyped[GRec_Main_1861316532](result_53_118, extra_51_115, func(_stElem GRec_Main_1861316532) gopurs_runtime.Value {
			return BoxRec_Main_1861316532(_stElem)
		})
		_ = _unused8_54_119
		__local_var_53_117 := gopurs_runtime.STArrayUnsafeFreeze(result_53_118)
		message_54_120 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_26()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_52_116).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_26()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_53_117).StrVal())
		_ = message_54_120
		var __local_var_55_122 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()))
		_ = __local_var_55_122
		result_55_121 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_534961397_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1861316532]{1, gopurs_runtime.Func2(func(ra_56 gopurs_runtime.Value, rb_57 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_56, "label").StrVal()) == (gopurs_runtime.RecordGet(rb_57, "label").StrVal())) && ((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_56, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_57, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_56, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_57, "position"), "line").IntVal))) && ((gopurs_runtime.Apply2(__local_var_55_122.V0, gopurs_runtime.RecordGet(ra_56, "values"), gopurs_runtime.RecordGet(rb_57, "values")).IntVal) != (0))))
		})})))}), "eq"), __local_var_53_117, __local_var_52_116).IntVal) != (0)
		_ = result_55_121
		__local_var_56_123 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_120))
		_ = __local_var_56_123
		var __t126 gopurs_runtime.Value
		if (result_55_121) != (true) {
			__t126 = gopurs_runtime.Apply(__local_var_56_123, gopurs_runtime.Value{})
		} else {
			__t126 = Get_Data_Unit_unit()
		}
		_unused21_57_125 := __t126
		_ = _unused21_57_125
		__ffi_effect_arg_128 := message_54_120
		__ffi_effect_arg_129 := result_55_121
		_unused134_57_124 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_128, __ffi_effect_arg_129)
		_ = _unused134_57_124
		arrayIntrinsic_arg_131 := Get_Main_describe()
		_ = arrayIntrinsic_arg_131
		arrayIntrinsic_arg_132 := []*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})}), (&Constructor_Main_Item{1, extra_51_115, (*Constructor_Data_List_Types_Cons[int64])(nil)})}
		_ = arrayIntrinsic_arg_132
		__local_var_58_130 := func() []string {
			arr_val_arrayMap58 := arrayIntrinsic_arg_132
			_ = arr_val_arrayMap58
			arr_go_arrayMap58 := arr_val_arrayMap58
			_ = arr_go_arrayMap58
			res_go_arrayMap58 := make([]string, len(arr_go_arrayMap58))
			for i_arrayMap58, v_arrayMap58 := range arr_go_arrayMap58 {
				res_go_arrayMap58[i_arrayMap58] = Call_Main_describe(v_arrayMap58)
			}
			return res_go_arrayMap58
		}()
		arrayIntrinsic_arg_134 := Get_Main_describe()
		_ = arrayIntrinsic_arg_134
		arrayIntrinsic_arg_135 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})})}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((&Constructor_Main_Item{1, extra_51_115, (*Constructor_Data_List_Types_Cons[int64])(nil)}))})
		_ = arrayIntrinsic_arg_135
		__local_var_59_133 := func() []string {
			arr_val_arrayMap59 := arrayIntrinsic_arg_135
			_ = arr_val_arrayMap59
			arr_go_arrayMap59 := gopurs_runtime.ArrayValues(arr_val_arrayMap59)
			_ = arr_go_arrayMap59
			res_go_arrayMap59 := make([]string, len(arr_go_arrayMap59))
			for i_arrayMap59, v_arrayMap59 := range arr_go_arrayMap59 {
				res_go_arrayMap59[i_arrayMap59] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap59))
			}
			return res_go_arrayMap59
		}()
		message_60_136 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_58_130)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_59_133)).StrVal())
		arrayEq_arg_138 := __local_var_59_133
		_ = arrayEq_arg_138
		arrayEq_arg_139 := __local_var_58_130
		_ = arrayEq_arg_139
		result_61_137 := func() bool {
			arrayEq_leftValue := arrayEq_arg_138
			arrayEq_rightValue := arrayEq_arg_139
			arrayEq_left_140 := arrayEq_leftValue
			_ = arrayEq_left_140
			arrayEq_right_140 := arrayEq_rightValue
			_ = arrayEq_right_140
			return slices.Equal(arrayEq_left_140, arrayEq_right_140)
			return true
		}()
		_ = result_61_137
		__local_var_62_140 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_136))
		_ = __local_var_62_140
		var __t143 gopurs_runtime.Value
		if (result_61_137) != (true) {
			__t143 = gopurs_runtime.Apply(__local_var_62_140, gopurs_runtime.Value{})
		} else {
			__t143 = Get_Data_Unit_unit()
		}
		_unused21_63_142 := __t143
		_ = _unused21_63_142
		__ffi_effect_arg_145 := message_60_136
		__ffi_effect_arg_146 := result_61_137
		_unused151_63_141 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_145, __ffi_effect_arg_146)
		_ = _unused151_63_141
		__local_var_64_147 := []string{"empty"}
		arrayIntrinsic_arg_149 := Get_Main_describe()
		_ = arrayIntrinsic_arg_149
		arrayIntrinsic_arg_150 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((*Constructor_Main_Item)(nil))})
		_ = arrayIntrinsic_arg_150
		__local_var_65_148 := func() []string {
			arr_val_arrayMap65 := arrayIntrinsic_arg_150
			_ = arr_val_arrayMap65
			arr_go_arrayMap65 := gopurs_runtime.ArrayValues(arr_val_arrayMap65)
			_ = arr_go_arrayMap65
			res_go_arrayMap65 := make([]string, len(arr_go_arrayMap65))
			for i_arrayMap65, v_arrayMap65 := range arr_go_arrayMap65 {
				res_go_arrayMap65[i_arrayMap65] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap65))
			}
			return res_go_arrayMap65
		}()
		message_66_151 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_64_147)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_65_148)).StrVal())
		arrayEq_arg_153 := __local_var_65_148
		_ = arrayEq_arg_153
		arrayEq_arg_154 := __local_var_64_147
		_ = arrayEq_arg_154
		result_67_152 := func() bool {
			arrayEq_leftValue := arrayEq_arg_153
			arrayEq_rightValue := arrayEq_arg_154
			arrayEq_left_155 := arrayEq_leftValue
			_ = arrayEq_left_155
			arrayEq_right_155 := arrayEq_rightValue
			_ = arrayEq_right_155
			return slices.Equal(arrayEq_left_155, arrayEq_right_155)
			return true
		}()
		_ = result_67_152
		__local_var_68_155 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_151))
		_ = __local_var_68_155
		var __t158 gopurs_runtime.Value
		if (result_67_152) != (true) {
			__t158 = gopurs_runtime.Apply(__local_var_68_155, gopurs_runtime.Value{})
		} else {
			__t158 = Get_Data_Unit_unit()
		}
		_unused21_69_157 := __t158
		_ = _unused21_69_157
		__ffi_effect_arg_160 := message_66_151
		__ffi_effect_arg_161 := result_67_152
		_unused161_69_156 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_160, __ffi_effect_arg_161)
		_ = _unused161_69_156
		__ffi_effect_arg_163 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(2)))
		__ffi_effect_arg_164 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_163, __ffi_effect_arg_164)
		partialRef_71_165 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints")))
		refRd_st_167 := gopurs_runtime.AsEffectRef(partialRef_71_165)
		refRd_st_167.Mu.Lock()
		refRd_val_167 := refRd_st_167.Val
		refRd_st_167.Mu.Unlock()
		partial_72_166 := refRd_val_167
		__local_var_73_168 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}
		__local_var_74_169 := gopurs_runtime.Apply(partial_72_166, gopurs_runtime.Int(int64(5)))
		message_75_170 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_73_168)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_74_169).StrVal())
		arrayEq_arg_172 := __local_var_74_169
		_ = arrayEq_arg_172
		arrayEq_arg_173 := __local_var_73_168
		_ = arrayEq_arg_173
		result_76_171 := func() bool {
			arrayEq_leftValue := arrayEq_arg_172
			arrayEq_rightValue := arrayEq_arg_173
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_76_171
		__local_var_77_174 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_170))
		_ = __local_var_77_174
		var __t177 gopurs_runtime.Value
		if (result_76_171) != (true) {
			__t177 = gopurs_runtime.Apply(__local_var_77_174, gopurs_runtime.Value{})
		} else {
			__t177 = Get_Data_Unit_unit()
		}
		_unused21_78_176 := __t177
		_ = _unused21_78_176
		__ffi_effect_arg_179 := message_75_170
		__ffi_effect_arg_180 := result_76_171
		_unused183_78_175 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_179, __ffi_effect_arg_180)
		_ = _unused183_78_175
		__local_var_79_181 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(9)}
		__local_var_80_182 := gopurs_runtime.Apply(partial_72_166, gopurs_runtime.Int(int64(9)))
		message_81_183 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_79_181)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_80_182).StrVal())
		arrayEq_arg_185 := __local_var_80_182
		_ = arrayEq_arg_185
		arrayEq_arg_186 := __local_var_79_181
		_ = arrayEq_arg_186
		result_82_184 := func() bool {
			arrayEq_leftValue := arrayEq_arg_185
			arrayEq_rightValue := arrayEq_arg_186
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_82_184
		__local_var_83_187 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_81_183))
		_ = __local_var_83_187
		var __t190 gopurs_runtime.Value
		if (result_82_184) != (true) {
			__t190 = gopurs_runtime.Apply(__local_var_83_187, gopurs_runtime.Value{})
		} else {
			__t190 = Get_Data_Unit_unit()
		}
		_unused21_84_189 := __t190
		_ = _unused21_84_189
		__ffi_effect_arg_192 := message_81_183
		__ffi_effect_arg_193 := result_82_184
		_unused189_84_188 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_192, __ffi_effect_arg_193)
		_ = _unused189_84_188
		aliasRef_85_194 := gopurs_runtime.NewEffectRef(Get_Data_Array_snoc())
		refRd_st_196 := gopurs_runtime.AsEffectRef(aliasRef_85_194)
		refRd_st_196.Mu.Lock()
		refRd_val_196 := refRd_st_196.Val
		refRd_st_196.Mu.Unlock()
		alias_86_195 := refRd_val_196
		__local_var_87_197 := []string{"", "λ😀", "alias"}
		__local_var_88_198 := Call_Main_applyAppend__3199238329(alias_86_195, gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(input_2_2, "strings")), "alias")
		message_89_199 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_87_197)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_88_198)).StrVal())
		arrayEq_arg_201 := __local_var_88_198
		_ = arrayEq_arg_201
		arrayEq_arg_202 := __local_var_87_197
		_ = arrayEq_arg_202
		result_90_200 := func() bool {
			arrayEq_leftValue := arrayEq_arg_201
			arrayEq_rightValue := arrayEq_arg_202
			arrayEq_left_203 := arrayEq_leftValue
			_ = arrayEq_left_203
			arrayEq_right_203 := arrayEq_rightValue
			_ = arrayEq_right_203
			return slices.Equal(arrayEq_left_203, arrayEq_right_203)
			return true
		}()
		_ = result_90_200
		__local_var_91_203 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_89_199))
		_ = __local_var_91_203
		var __t206 gopurs_runtime.Value
		if (result_90_200) != (true) {
			__t206 = gopurs_runtime.Apply(__local_var_91_203, gopurs_runtime.Value{})
		} else {
			__t206 = Get_Data_Unit_unit()
		}
		_unused21_92_205 := __t206
		_ = _unused21_92_205
		__ffi_effect_arg_208 := message_89_199
		__ffi_effect_arg_209 := result_90_200
		_unused207_92_204 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_208, __ffi_effect_arg_209)
		_ = _unused207_92_204
		__local_var_93_210 := []string{"only"}
		__local_var_94_211 := Call_Main_applyAppend__3199238329(alias_86_195, []string{}, "only")
		message_95_212 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_93_210)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_94_211)).StrVal())
		arrayEq_arg_214 := __local_var_94_211
		_ = arrayEq_arg_214
		arrayEq_arg_215 := __local_var_93_210
		_ = arrayEq_arg_215
		result_96_213 := func() bool {
			arrayEq_leftValue := arrayEq_arg_214
			arrayEq_rightValue := arrayEq_arg_215
			arrayEq_left_216 := arrayEq_leftValue
			_ = arrayEq_left_216
			arrayEq_right_216 := arrayEq_rightValue
			_ = arrayEq_right_216
			return slices.Equal(arrayEq_left_216, arrayEq_right_216)
			return true
		}()
		_ = result_96_213
		__local_var_97_216 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_95_212))
		_ = __local_var_97_216
		var __t219 gopurs_runtime.Value
		if (result_96_213) != (true) {
			__t219 = gopurs_runtime.Apply(__local_var_97_216, gopurs_runtime.Value{})
		} else {
			__t219 = Get_Data_Unit_unit()
		}
		_unused21_98_218 := __t219
		_ = _unused21_98_218
		__ffi_effect_arg_221 := message_95_212
		__ffi_effect_arg_222 := result_96_213
		_unused215_98_217 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_221, __ffi_effect_arg_222)
		_ = _unused215_98_217
		firstRef_99_223 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints"), gopurs_runtime.Int(int64(5))))
		refRd_st_225 := gopurs_runtime.AsEffectRef(firstRef_99_223)
		refRd_st_225.Mu.Lock()
		refRd_val_225 := refRd_st_225.Val
		refRd_st_225.Mu.Unlock()
		first_100_224 := refRd_val_225
		__local_var_101_226 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(6)}
		__local_var_102_227 := gopurs_runtime.Apply2(Get_Main_appendInt(), first_100_224, gopurs_runtime.Int(int64(6)))
		message_103_228 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_101_226)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_102_227).StrVal())
		arrayEq_arg_230 := __local_var_102_227
		_ = arrayEq_arg_230
		arrayEq_arg_231 := __local_var_101_226
		_ = arrayEq_arg_231
		result_104_229 := func() bool {
			arrayEq_leftValue := arrayEq_arg_230
			arrayEq_rightValue := arrayEq_arg_231
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_104_229
		__local_var_105_232 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_103_228))
		_ = __local_var_105_232
		var __t235 gopurs_runtime.Value
		if (result_104_229) != (true) {
			__t235 = gopurs_runtime.Apply(__local_var_105_232, gopurs_runtime.Value{})
		} else {
			__t235 = Get_Data_Unit_unit()
		}
		_unused21_106_234 := __t235
		_ = _unused21_106_234
		__ffi_effect_arg_237 := message_103_228
		__ffi_effect_arg_238 := result_104_229
		_unused231_106_233 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_237, __ffi_effect_arg_238)
		_ = _unused231_106_233
		__local_var_107_239 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(8)}
		__local_var_108_240 := gopurs_runtime.Apply2(Get_Main_appendInt(), first_100_224, gopurs_runtime.Int(int64(8)))
		message_109_241 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_107_239)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_108_240).StrVal())
		arrayEq_arg_243 := __local_var_108_240
		_ = arrayEq_arg_243
		arrayEq_arg_244 := __local_var_107_239
		_ = arrayEq_arg_244
		result_110_242 := func() bool {
			arrayEq_leftValue := arrayEq_arg_243
			arrayEq_rightValue := arrayEq_arg_244
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_110_242
		__local_var_111_245 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_109_241))
		_ = __local_var_111_245
		var __t248 gopurs_runtime.Value
		if (result_110_242) != (true) {
			__t248 = gopurs_runtime.Apply(__local_var_111_245, gopurs_runtime.Value{})
		} else {
			__t248 = Get_Data_Unit_unit()
		}
		_unused21_112_247 := __t248
		_ = _unused21_112_247
		__ffi_effect_arg_250 := message_109_241
		__ffi_effect_arg_251 := result_110_242
		_unused237_112_246 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_250, __ffi_effect_arg_251)
		_ = _unused237_112_246
		__local_var_113_252 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}
		message_114_253 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_113_252)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), first_100_224).StrVal())
		arrayEq_arg_255 := first_100_224
		_ = arrayEq_arg_255
		arrayEq_arg_256 := __local_var_113_252
		_ = arrayEq_arg_256
		result_115_254 := func() bool {
			arrayEq_leftValue := arrayEq_arg_255
			arrayEq_rightValue := arrayEq_arg_256
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_115_254
		__local_var_116_257 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_114_253))
		_ = __local_var_116_257
		var __t260 gopurs_runtime.Value
		if (result_115_254) != (true) {
			__t260 = gopurs_runtime.Apply(__local_var_116_257, gopurs_runtime.Value{})
		} else {
			__t260 = Get_Data_Unit_unit()
		}
		_unused21_117_259 := __t260
		_ = _unused21_117_259
		__ffi_effect_arg_262 := message_114_253
		__ffi_effect_arg_263 := result_115_254
		_unused243_117_258 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_262, __ffi_effect_arg_263)
		_ = _unused243_117_258
		refRd_st_265 := gopurs_runtime.AsEffectRef(inputsRef_1_0)
		refRd_st_265.Mu.Lock()
		refRd_val_265 := refRd_st_265.Val
		refRd_st_265.Mu.Unlock()
		preserved_118_264 := refRd_val_265
		__local_var_119_266 := []int64{int64(-2147483648), int64(0), int64(2147483647)}
		message_120_267 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_119_266)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.RecordGet(preserved_118_264, "ints")).StrVal())
		arrayEq_arg_269 := gopurs_runtime.RecordGet(preserved_118_264, "ints")
		_ = arrayEq_arg_269
		arrayEq_arg_270 := __local_var_119_266
		_ = arrayEq_arg_270
		result_121_268 := func() bool {
			arrayEq_leftValue := arrayEq_arg_269
			arrayEq_rightValue := arrayEq_arg_270
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_121_268
		__local_var_122_271 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_120_267))
		_ = __local_var_122_271
		var __t274 gopurs_runtime.Value
		if (result_121_268) != (true) {
			__t274 = gopurs_runtime.Apply(__local_var_122_271, gopurs_runtime.Value{})
		} else {
			__t274 = Get_Data_Unit_unit()
		}
		_unused21_123_273 := __t274
		_ = _unused21_123_273
		__ffi_effect_arg_276 := message_120_267
		__ffi_effect_arg_277 := result_121_268
		_unused255_123_272 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_276, __ffi_effect_arg_277)
		_ = _unused255_123_272
		__local_var_124_278 := [][]int64{[]int64{}, []int64{int64(1), int64(2)}}
		_ = __local_var_124_278
		message_125_279 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
			arr := __local_var_124_278
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), gopurs_runtime.RecordGet(preserved_118_264, "arrays")).StrVal())
		result_126_280 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_5()).V0, gopurs_runtime.RecordGet(preserved_118_264, "arrays"), func() gopurs_runtime.Value {
			arr := __local_var_124_278
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).IntVal) != (0)
		_ = result_126_280
		__local_var_127_281 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_125_279))
		_ = __local_var_127_281
		var __t284 gopurs_runtime.Value
		if (result_126_280) != (true) {
			__t284 = gopurs_runtime.Apply(__local_var_127_281, gopurs_runtime.Value{})
		} else {
			__t284 = Get_Data_Unit_unit()
		}
		_unused21_128_283 := __t284
		_ = _unused21_128_283
		__ffi_effect_arg_286 := message_125_279
		__ffi_effect_arg_287 := result_126_280
		_unused265_128_282 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_286, __ffi_effect_arg_287)
		_ = _unused265_128_282
		__local_var_129_288 := []string{"", "λ😀"}
		message_130_289 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_129_288)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.RecordGet(preserved_118_264, "strings")).StrVal())
		arrayEq_arg_291 := gopurs_runtime.RecordGet(preserved_118_264, "strings")
		_ = arrayEq_arg_291
		arrayEq_arg_292 := __local_var_129_288
		_ = arrayEq_arg_292
		result_131_290 := func() bool {
			arrayEq_leftValue := arrayEq_arg_291
			arrayEq_rightValue := arrayEq_arg_292
			return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_131_290
		__local_var_132_293 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_130_289))
		_ = __local_var_132_293
		var __t296 gopurs_runtime.Value
		if (result_131_290) != (true) {
			__t296 = gopurs_runtime.Apply(__local_var_132_293, gopurs_runtime.Value{})
		} else {
			__t296 = Get_Data_Unit_unit()
		}
		_unused21_133_295 := __t296
		_ = _unused21_133_295
		__ffi_effect_arg_298 := message_130_289
		__ffi_effect_arg_299 := result_131_290
		_unused273_133_294 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_298, __ffi_effect_arg_299)
		_ = _unused273_133_294
		shared_134_300 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		_ = shared_134_300
		other_135_301 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(20)))
		cellsRef_136_302 := gopurs_runtime.NewEffectRef(gopurs_runtime.BoxTypedSlice([]struct {
			P_cell  gopurs_runtime.Value
			P_label string
		}{struct {
			P_cell  gopurs_runtime.Value
			P_label string
		}{shared_134_300, "shared"}}, BoxRec_Main_3141075777))
		refRd_st_304 := gopurs_runtime.AsEffectRef(cellsRef_136_302)
		refRd_st_304.Mu.Lock()
		refRd_val_304 := refRd_st_304.Val
		refRd_st_304.Mu.Unlock()
		cells_137_303 := refRd_val_304
		result_138_306 := gopurs_runtime.STArrayThaw(cells_137_303)
		_unused8_139_307 := gopurs_runtime.STArrayPushTyped[GRec_Main_3141075777](result_138_306, GRec_Main_3141075777{other_135_301, "other"}, func(_stElem GRec_Main_3141075777) gopurs_runtime.Value {
			return BoxRec_Main_3141075777(_stElem)
		})
		_ = _unused8_139_307
		__local_var_138_305 := gopurs_runtime.STArrayUnsafeFreeze(result_138_306)
		_ = __local_var_138_305
		var __t320 gopurs_runtime.Value
		{
			if (int64(gopurs_runtime.ArrayLength(__local_var_138_305))) == (int64(2)) {
				refWr_st_310 := gopurs_runtime.AsEffectRef(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(__local_var_138_305, 0), "cell"))
				refWr_st_310.Mu.Lock()
				refWr_st_310.Val = gopurs_runtime.Int(int64(41))
				refWr_st_310.Mu.Unlock()
				__t320 = gopurs_runtime.Apply3(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(42)), gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(__local_var_138_305, 1), "cell"), gopurs_runtime.Value{})
				goto end_branch_320
			}
		}
		{
			__local_var_139_311 := int64(gopurs_runtime.ArrayLength(__local_var_138_305))
			message_140_312 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_139_311))
			result_141_313 := (__local_var_139_311) == (int64(2))
			_ = result_141_313
			__local_var_142_314 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_140_312))
			_ = __local_var_142_314
			var __t316 gopurs_runtime.Value
			if (result_141_313) != (true) {
				__t316 = gopurs_runtime.Apply(__local_var_142_314, gopurs_runtime.Value{})
			} else {
				__t316 = Get_Data_Unit_unit()
			}
			_unused21_143_315 := __t316
			_ = _unused21_143_315
			__ffi_effect_arg_318 := message_140_312
			__ffi_effect_arg_319 := result_141_313
			__t320 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_318, __ffi_effect_arg_319)
		}
	end_branch_320:
		_unused310_139_308 := __t320
		_ = _unused310_139_308
		refRd_st_322 := gopurs_runtime.AsEffectRef(shared_134_300)
		refRd_st_322.Mu.Lock()
		refRd_val_322 := refRd_st_322.Val
		refRd_st_322.Mu.Unlock()
		sharedValue_140_321 := refRd_val_322
		refRd_st_324 := gopurs_runtime.AsEffectRef(other_135_301)
		refRd_st_324.Mu.Lock()
		refRd_val_324 := refRd_st_324.Val
		refRd_st_324.Mu.Unlock()
		otherValue_141_323 := refRd_val_324
		_ = otherValue_141_323
		message_142_325 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(41)), "\x0aActual:   ", Data_Show_ShowIntImpl(sharedValue_140_321.IntVal))
		result_143_326 := (sharedValue_140_321.IntVal) == (int64(41))
		_ = result_143_326
		__local_var_144_327 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_142_325))
		_ = __local_var_144_327
		var __t330 gopurs_runtime.Value
		if (result_143_326) != (true) {
			__t330 = gopurs_runtime.Apply(__local_var_144_327, gopurs_runtime.Value{})
		} else {
			__t330 = Get_Data_Unit_unit()
		}
		_unused21_145_329 := __t330
		_ = _unused21_145_329
		__ffi_effect_arg_332 := message_142_325
		__ffi_effect_arg_333 := result_143_326
		_unused323_145_328 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_332, __ffi_effect_arg_333)
		_ = _unused323_145_328
		message_146_334 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(otherValue_141_323.IntVal))
		result_147_335 := (otherValue_141_323.IntVal) == (int64(42))
		_ = result_147_335
		__local_var_148_336 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_146_334))
		_ = __local_var_148_336
		var __t339 gopurs_runtime.Value
		if (result_147_335) != (true) {
			__t339 = gopurs_runtime.Apply(__local_var_148_336, gopurs_runtime.Value{})
		} else {
			__t339 = Get_Data_Unit_unit()
		}
		_unused21_149_338 := __t339
		_ = _unused21_149_338
		__ffi_effect_arg_341 := message_146_334
		__ffi_effect_arg_342 := result_147_335
		_unused328_149_337 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_341, __ffi_effect_arg_342)
		_ = _unused328_149_337
		__local_var_150_343 := int64(gopurs_runtime.ArrayLength(cells_137_303))
		message_151_344 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_150_343))
		result_152_345 := (__local_var_150_343) == (int64(1))
		_ = result_152_345
		__local_var_153_346 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_151_344))
		_ = __local_var_153_346
		var __t349 gopurs_runtime.Value
		if (result_152_345) != (true) {
			__t349 = gopurs_runtime.Apply(__local_var_153_346, gopurs_runtime.Value{})
		} else {
			__t349 = Get_Data_Unit_unit()
		}
		_unused21_154_348 := __t349
		_ = _unused21_154_348
		__ffi_effect_arg_351 := message_151_344
		__ffi_effect_arg_352 := result_152_345
		_unused334_154_347 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_351, __ffi_effect_arg_352)
		_ = _unused334_154_347
		__ffi_effect_arg_354 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_354)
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
