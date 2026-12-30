package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main__dollar_cse_16 gopurs_runtime.Value
var once_Main__dollar_cse_16 sync.Once

func Get_Main__dollar_cse_16() gopurs_runtime.Value {
	once_Main__dollar_cse_16.Do(func() {
		cache_Main__dollar_cse_16 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))})
	})
	return cache_Main__dollar_cse_16
}

var cache_Main__dollar_cse_18 gopurs_runtime.Value
var once_Main__dollar_cse_18 sync.Once

func Get_Main__dollar_cse_18() gopurs_runtime.Value {
	once_Main__dollar_cse_18.Do(func() {
		cache_Main__dollar_cse_18 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main__dollar_cse_18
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
			return gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((&Constructor_Main_Item{1, value0, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](value1)}))}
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
		cache_Main__dollar_dict_5 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_dict_6 gopurs_runtime.Value
var once_Main__dollar_dict_6 sync.Once

func Get_Main__dollar_dict_6() gopurs_runtime.Value {
	once_Main__dollar_dict_6.Do(func() {
		cache_Main__dollar_dict_6 = Call_Data_List_Types_showList(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main__dollar_dict_6
}

var cache_Main__dollar_cse_21 gopurs_runtime.Value
var once_Main__dollar_cse_21 sync.Once

func Get_Main__dollar_cse_21() gopurs_runtime.Value {
	once_Main__dollar_cse_21.Do(func() {
		cache_Main__dollar_cse_21 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_6()))})
	})
	return cache_Main__dollar_cse_21
}

var cache_Main__dollar_dict_11 gopurs_runtime.Value
var once_Main__dollar_dict_11 sync.Once

func Get_Main__dollar_dict_11() gopurs_runtime.Value {
	once_Main__dollar_dict_11.Do(func() {
		cache_Main__dollar_dict_11 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main__dollar_dict_11
}

var cache_Main__dollar_dict_15 gopurs_runtime.Value
var once_Main__dollar_dict_15 sync.Once

func Get_Main__dollar_dict_15() gopurs_runtime.Value {
	once_Main__dollar_dict_15.Do(func() {
		cache_Main__dollar_dict_15 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))})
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

var cache_Main__dollar_cse_55 gopurs_runtime.Value
var once_Main__dollar_cse_55 sync.Once

func Get_Main__dollar_cse_55() gopurs_runtime.Value {
	once_Main__dollar_cse_55.Do(func() {
		cache_Main__dollar_cse_55 = Call_Data_Show_showArray(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_26()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})))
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

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__native_fn_1 := func(n_0 int64) int64 {
			return gopurs_runtime.IntMulGuardedLeft(n_0, int64(2), (int64(1))<<(52))
		}
		inputsRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDictInterned([]string{"arrays", "booleans", "entry", "functions", "ints", "lists", "numbers", "strings"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
			arr := [][]int64{[]int64{}, []int64{int64(1), int64(2)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}(), func() gopurs_runtime.Value {
			arr := []bool{true, false}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.Bool(v)
			}
			return gopurs_runtime.Array(boxed)
		}(), gopurs_runtime.RecordDict3("label", "position", "values", gopurs_runtime.StrWithCodeUnits("kept", 4), gopurs_runtime.RecordDict2("column", "line", gopurs_runtime.Int(int64(7)), gopurs_runtime.Int(int64(11))), gopurs_runtime.IntArray([]int64{int64(13), int64(17)})), gopurs_runtime.Array2(gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_1(n_0.IntVal))
		}), __native_fn_1)), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647)}), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(3)), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(5)), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})}, 1358893437), gopurs_runtime.FloatArray([]float64{1.25, -2.5}), gopurs_runtime.StringArray([]string{"", "λ😀"})}))
		refRd_st_3 := gopurs_runtime.AsEffectRef(inputsRef_1_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		input_2_2 := refRd_val_3
		_unused33_3_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints"), gopurs_runtime.Int(int64(-7))), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(-7)})), gopurs_runtime.Value{})
		_ = _unused33_3_4
		_unused40_4_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.IntArray([]int64{}), gopurs_runtime.Int(int64(42))), gopurs_runtime.IntArray([]int64{int64(42)})), gopurs_runtime.Value{})
		_ = _unused40_4_5
		_unused49_5_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqNumber()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_cse_16())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "numbers")), gopurs_runtime.Float(3.75))), gopurs_runtime.FloatArray([]float64{1.25, -2.5, 3.75})), gopurs_runtime.Value{})
		_ = _unused49_5_6
		_unused58_6_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "strings")), gopurs_runtime.StrWithCodeUnits("last", 4))), gopurs_runtime.StringArray([]string{"", "λ😀", "last"})), gopurs_runtime.Value{})
		_ = _unused58_6_7
		_unused67_7_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_cse_18())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "booleans")), gopurs_runtime.Bool(true))), func() gopurs_runtime.Value {
			arr := []bool{true, false, true}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.Bool(v)
			}
			return gopurs_runtime.Array(boxed)
		}()), gopurs_runtime.Value{})
		_ = _unused67_7_8
		_unused80_8_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_15())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "arrays")), gopurs_runtime.IntArray([]int64{int64(3)}))), func() gopurs_runtime.Value {
			arr := [][]int64{[]int64{}, []int64{int64(1), int64(2)}, []int64{int64(3)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()), gopurs_runtime.Value{})
		_ = _unused80_8_9
		_unused97_9_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_List_Types_eqList(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_cse_21())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "lists")), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(7)), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)}))})), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(3)), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(5)), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})}), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(7)), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})}, 1358893437)), gopurs_runtime.Value{})
		_ = _unused97_9_10
		_unused111_10_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.IntArray(func() []int64 {
			arr_val_arrayMap12 := Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "functions")), gopurs_runtime.IntAddFunc(int64(-3)))
			_ = arr_val_arrayMap12
			arr_go_arrayMap12 := arr_val_arrayMap12
			_ = arr_go_arrayMap12
			res_go_arrayMap12 := make([]int64, len(arr_go_arrayMap12))
			for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
				_ = v_arrayMap12
				res_go_arrayMap12[i_arrayMap12] = gopurs_runtime.Apply(v_arrayMap12, gopurs_runtime.Int(int64(10))).IntVal
			}
			return res_go_arrayMap12
		}()), gopurs_runtime.IntArray([]int64{int64(11), int64(20), int64(7)})), gopurs_runtime.Value{})
		_ = _unused111_10_11
		_unused134_11_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}, Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_21()))}, Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_26()))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_cse_55())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.RecordGet(input_2_2, "entry"))), gopurs_runtime.RecordDict3("label", "position", "values", gopurs_runtime.StrWithCodeUnits("new", 3), gopurs_runtime.RecordDict2("column", "line", gopurs_runtime.Int(int64(19)), gopurs_runtime.Int(int64(23))), gopurs_runtime.IntArray([]int64{int64(29)})))), gopurs_runtime.Array2(gopurs_runtime.RecordGet(input_2_2, "entry"), gopurs_runtime.RecordDict3("label", "position", "values", gopurs_runtime.StrWithCodeUnits("new", 3), gopurs_runtime.RecordDict2("column", "line", gopurs_runtime.Int(int64(19)), gopurs_runtime.Int(int64(23))), gopurs_runtime.IntArray([]int64{int64(29)})))), gopurs_runtime.Value{})
		_ = _unused134_11_13
		arrayIntrinsic_arg_15 := Get_Main_describe()
		_ = arrayIntrinsic_arg_15
		arrayIntrinsic_arg_16 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, gopurs_runtime.RecordGet(input_2_2, "entry"), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(31)), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})})}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((&Constructor_Main_Item{1, gopurs_runtime.RecordDict3("label", "position", "values", gopurs_runtime.StrWithCodeUnits("new", 3), gopurs_runtime.RecordDict2("column", "line", gopurs_runtime.Int(int64(19)), gopurs_runtime.Int(int64(23))), gopurs_runtime.IntArray([]int64{int64(29)})), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)}))})
		_ = arrayIntrinsic_arg_16
		arrayIntrinsic_arg_17 := Get_Main_describe()
		_ = arrayIntrinsic_arg_17
		arrayIntrinsic_arg_18 := []*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, gopurs_runtime.RecordGet(input_2_2, "entry"), (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(31)), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})}), (&Constructor_Main_Item{1, gopurs_runtime.RecordDict3("label", "position", "values", gopurs_runtime.StrWithCodeUnits("new", 3), gopurs_runtime.RecordDict2("column", "line", gopurs_runtime.Int(int64(19)), gopurs_runtime.Int(int64(23))), gopurs_runtime.IntArray([]int64{int64(29)})), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)})}
		_ = arrayIntrinsic_arg_18
		_unused151_12_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.StringArray(func() []string {
			arr_val_arrayMap14 := arrayIntrinsic_arg_16
			_ = arr_val_arrayMap14
			arr_go_arrayMap14 := gopurs_runtime.ArrayValues(arr_val_arrayMap14)
			_ = arr_go_arrayMap14
			res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
			for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
				res_go_arrayMap14[i_arrayMap14] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap14))
			}
			return res_go_arrayMap14
		}()), gopurs_runtime.StringArray(func() []string {
			arr_val_arrayMap14 := arrayIntrinsic_arg_18
			_ = arr_val_arrayMap14
			arr_go_arrayMap14 := arr_val_arrayMap14
			_ = arr_go_arrayMap14
			res_go_arrayMap14 := make([]string, len(arr_go_arrayMap14))
			for i_arrayMap14, v_arrayMap14 := range arr_go_arrayMap14 {
				res_go_arrayMap14[i_arrayMap14] = Call_Main_describe(v_arrayMap14)
			}
			return res_go_arrayMap14
		}())), gopurs_runtime.Value{})
		_ = _unused151_12_14
		arrayIntrinsic_arg_20 := Get_Main_describe()
		_ = arrayIntrinsic_arg_20
		arrayIntrinsic_arg_21 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((*Constructor_Main_Item)(nil))})
		_ = arrayIntrinsic_arg_21
		_unused161_13_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.StringArray(func() []string {
			arr_val_arrayMap15 := arrayIntrinsic_arg_21
			_ = arr_val_arrayMap15
			arr_go_arrayMap15 := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
			_ = arr_go_arrayMap15
			res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
			for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
				res_go_arrayMap15[i_arrayMap15] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap15))
			}
			return res_go_arrayMap15
		}()), gopurs_runtime.StringArray([]string{"empty"})), gopurs_runtime.Value{})
		_ = _unused161_13_19
		_unused167_14_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{})
		_ = _unused167_14_22
		partialRef_15_23 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints")))
		refRd_st_25 := gopurs_runtime.AsEffectRef(partialRef_15_23)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		partial_16_24 := refRd_val_25
		_unused183_17_26 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_16_24, gopurs_runtime.Int(int64(5))), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)})), gopurs_runtime.Value{})
		_ = _unused183_17_26
		_unused189_18_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_16_24, gopurs_runtime.Int(int64(9))), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(9)})), gopurs_runtime.Value{})
		_ = _unused189_18_27
		aliasRef_19_28 := gopurs_runtime.NewEffectRef(Get_Data_Array_snoc())
		refRd_st_30 := gopurs_runtime.AsEffectRef(aliasRef_19_28)
		refRd_st_30.Mu.Lock()
		refRd_val_30 := refRd_st_30.Val
		refRd_st_30.Mu.Unlock()
		alias_20_29 := refRd_val_30
		_unused207_21_31 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Array(Call_Main_applyAppend(alias_20_29, gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "strings")), gopurs_runtime.StrWithCodeUnits("alias", 5))), gopurs_runtime.StringArray([]string{"", "λ😀", "alias"})), gopurs_runtime.Value{})
		_ = _unused207_21_31
		_unused215_22_32 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Array(Call_Main_applyAppend(alias_20_29, func(_ca_src []string) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
			}
			return _ca_out
		}([]string{}), gopurs_runtime.StrWithCodeUnits("only", 4))), gopurs_runtime.StringArray([]string{"only"})), gopurs_runtime.Value{})
		_ = _unused215_22_32
		firstRef_23_33 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints"), gopurs_runtime.Int(int64(5))))
		refRd_st_35 := gopurs_runtime.AsEffectRef(firstRef_23_33)
		refRd_st_35.Mu.Lock()
		refRd_val_35 := refRd_st_35.Val
		refRd_st_35.Mu.Unlock()
		first_24_34 := refRd_val_35
		_unused231_25_36 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(Get_Main_appendInt(), first_24_34, gopurs_runtime.Int(int64(6))), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(6)})), gopurs_runtime.Value{})
		_ = _unused231_25_36
		_unused237_26_37 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply2(Get_Main_appendInt(), first_24_34, gopurs_runtime.Int(int64(8))), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(8)})), gopurs_runtime.Value{})
		_ = _unused237_26_37
		_unused243_27_38 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5())), gopurs_runtime.RecordDict2("actual", "expected", first_24_34, gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)})), gopurs_runtime.Value{})
		_ = _unused243_27_38
		refRd_st_40 := gopurs_runtime.AsEffectRef(inputsRef_1_0)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		preserved_28_39 := refRd_val_40
		_unused255_29_41 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_5())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(preserved_28_39, "ints"), gopurs_runtime.IntArray([]int64{int64(-2147483648), int64(0), int64(2147483647)})), gopurs_runtime.Value{})
		_ = _unused255_29_41
		_unused265_30_42 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_15())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(preserved_28_39, "arrays"), func() gopurs_runtime.Value {
			arr := [][]int64{[]int64{}, []int64{int64(1), int64(2)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()), gopurs_runtime.Value{})
		_ = _unused265_30_42
		_unused273_31_43 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_11())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordGet(preserved_28_39, "strings"), gopurs_runtime.StringArray([]string{"", "λ😀"})), gopurs_runtime.Value{})
		_ = _unused273_31_43
		shared_32_44 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		other_33_45 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(20)))
		cellsRef_34_46 := gopurs_runtime.NewEffectRef(gopurs_runtime.Array1(gopurs_runtime.RecordDict2("cell", "label", shared_32_44, gopurs_runtime.StrWithCodeUnits("shared", 6))))
		refRd_st_48 := gopurs_runtime.AsEffectRef(cellsRef_34_46)
		refRd_st_48.Mu.Lock()
		refRd_val_48 := refRd_st_48.Val
		refRd_st_48.Mu.Unlock()
		cells_35_47 := refRd_val_48
		withOther_36_49 := Call_Data_Array_snoc(gopurs_runtime.ArrayValues(cells_35_47), gopurs_runtime.RecordDict2("cell", "label", other_33_45, gopurs_runtime.StrWithCodeUnits("other", 5)))
		_ = withOther_36_49
		var __t53 gopurs_runtime.Value
		{
			if (int64(len(withOther_36_49))) == (int64(2)) {
				refWr_st_52 := gopurs_runtime.AsEffectRef(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(gopurs_runtime.Array(withOther_36_49), 0), "cell"))
				refWr_st_52.Mu.Lock()
				refWr_st_52.Val = gopurs_runtime.Int(int64(41))
				refWr_st_52.Mu.Unlock()
				__t53 = gopurs_runtime.Apply3(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(42)), gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(gopurs_runtime.Array(withOther_36_49), 1), "cell"), gopurs_runtime.Value{})
				goto end_branch_53
			}
		}
		{
			__t53 = gopurs_runtime.Apply(gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(int64(len(withOther_36_49))), gopurs_runtime.Int(int64(2)))), gopurs_runtime.Value{})
		}
	end_branch_53:
		_unused310_37_50 := __t53
		_ = _unused310_37_50
		refRd_st_55 := gopurs_runtime.AsEffectRef(shared_32_44)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		sharedValue_38_54 := refRd_val_55
		refRd_st_57 := gopurs_runtime.AsEffectRef(other_33_45)
		refRd_st_57.Mu.Lock()
		refRd_val_57 := refRd_st_57.Val
		refRd_st_57.Mu.Unlock()
		otherValue_39_56 := refRd_val_57
		_unused323_40_58 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", sharedValue_38_54, gopurs_runtime.Int(int64(41))), gopurs_runtime.Value{})
		_ = _unused323_40_58
		_unused328_41_59 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", otherValue_39_56, gopurs_runtime.Int(int64(42))), gopurs_runtime.Value{})
		_ = _unused328_41_59
		_unused334_42_60 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(cells_35_47))), gopurs_runtime.Int(int64(1))), gopurs_runtime.Value{})
		_ = _unused334_42_60
		__ffi_effect_arg_62 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_62)
	})
}

type Constructor_Main_Empty struct {
	Rc uint32
}

type Constructor_Main_Item struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("label", "position", "values")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_0
}

func Call_Main_describe(_dollar_clause0_0 *Constructor_Main_Item) string {
	if _dollar_clause0_0 == nil {
		return "empty"
	} else {
		return gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "label")
		}((_dollar_clause0_0).V0).StrVal(), ":", gopurs_runtime.Apply(Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_1()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "position")
		}((_dollar_clause0_0).V0)).StrVal(), ":"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "values")
		}((_dollar_clause0_0).V0)).StrVal(), ":", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_List_Types_showList(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((_dollar_clause0_0).V1)}).StrVal())
	}
}

func Call_Main_applyAppend(append_0 gopurs_runtime.Value, values_1 []gopurs_runtime.Value, value_2 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(append_0, gopurs_runtime.Array(values_1), value_2))
}
