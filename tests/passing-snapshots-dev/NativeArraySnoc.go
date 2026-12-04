package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1325180814 = struct {
	P_actual   []string
	P_expected []string
}

type GRec_Main_1477694574 = struct {
	P_actual   [][]int64
	P_expected [][]int64
}

type GRec_Main_1659944686 = struct {
	P_actual   []GRec_Main_1861316532
	P_expected []GRec_Main_1861316532
}

type GRec_Main_1679613358 = struct {
	P_actual   []float64
	P_expected []float64
}

type GRec_Main_1861316532 = struct {
	P_label    string
	P_position GRec_Main_3162655302
	P_values   []int64
}

type GRec_Main_2367801742 = struct {
	P_actual   []*Constructor_Data_List_Types_Cons[int64]
	P_expected []*Constructor_Data_List_Types_Cons[int64]
}

type GRec_Main_3141075777 = struct {
	P_cell  gopurs_runtime.Value
	P_label string
}

type GRec_Main_3162655302 = struct {
	P_column int64
	P_line   int64
}

type GRec_Main_3356010798 = struct {
	P_actual   []bool
	P_expected []bool
}

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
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

type GRec_Main_885756974 = struct {
	P_actual   []int64
	P_expected []int64
}

var cache_Main_columnIsSymbol gopurs_runtime.Value
var once_Main_columnIsSymbol sync.Once

func Get_Main_columnIsSymbol() gopurs_runtime.Value {
	once_Main_columnIsSymbol.Do(func() {
		cache_Main_columnIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("column", 6)
		}))
	})
	return cache_Main_columnIsSymbol
}

var cache_Main_lineIsSymbol gopurs_runtime.Value
var once_Main_lineIsSymbol sync.Once

func Get_Main_lineIsSymbol() gopurs_runtime.Value {
	once_Main_lineIsSymbol.Do(func() {
		cache_Main_lineIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("line", 4)
		}))
	})
	return cache_Main_lineIsSymbol
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main_showArray
}

var cache_Main_showArray1 gopurs_runtime.Value
var once_Main_showArray1 sync.Once

func Get_Main_showArray1() gopurs_runtime.Value {
	once_Main_showArray1.Do(func() {
		cache_Main_showArray1 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))})
	})
	return cache_Main_showArray1
}

var cache_Main_showArray2 gopurs_runtime.Value
var once_Main_showArray2 sync.Once

func Get_Main_showArray2() gopurs_runtime.Value {
	once_Main_showArray2.Do(func() {
		cache_Main_showArray2 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})
	})
	return cache_Main_showArray2
}

var cache_Main_showArray3 gopurs_runtime.Value
var once_Main_showArray3 sync.Once

func Get_Main_showArray3() gopurs_runtime.Value {
	once_Main_showArray3.Do(func() {
		cache_Main_showArray3 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main_showArray3
}

var cache_Main_showArray5 gopurs_runtime.Value
var once_Main_showArray5 sync.Once

func Get_Main_showArray5() gopurs_runtime.Value {
	once_Main_showArray5.Do(func() {
		cache_Main_showArray5 = Call_Data_Show_showArray(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main_showArray5
}

var cache_Main_showArray6 gopurs_runtime.Value
var once_Main_showArray6 sync.Once

func Get_Main_showArray6() gopurs_runtime.Value {
	once_Main_showArray6.Do(func() {
		cache_Main_showArray6 = Call_Data_Show_showArray(Call_Data_List_Types_showList(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main_showArray6
}

var cache_Main_valuesIsSymbol gopurs_runtime.Value
var once_Main_valuesIsSymbol sync.Once

func Get_Main_valuesIsSymbol() gopurs_runtime.Value {
	once_Main_valuesIsSymbol.Do(func() {
		cache_Main_valuesIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("values", 6)
		}))
	})
	return cache_Main_valuesIsSymbol
}

var cache_Main_positionIsSymbol gopurs_runtime.Value
var once_Main_positionIsSymbol sync.Once

func Get_Main_positionIsSymbol() gopurs_runtime.Value {
	once_Main_positionIsSymbol.Do(func() {
		cache_Main_positionIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("position", 8)
		}))
	})
	return cache_Main_positionIsSymbol
}

var cache_Main_labelIsSymbol gopurs_runtime.Value
var once_Main_labelIsSymbol sync.Once

func Get_Main_labelIsSymbol() gopurs_runtime.Value {
	once_Main_labelIsSymbol.Do(func() {
		cache_Main_labelIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("label", 5)
		}))
	})
	return cache_Main_labelIsSymbol
}

var cache_Main_showArray7 gopurs_runtime.Value
var once_Main_showArray7 sync.Once

func Get_Main_showArray7() gopurs_runtime.Value {
	once_Main_showArray7.Do(func() {
		cache_Main_showArray7 = Call_Data_Show_showArray(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_labelIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})))
	})
	return cache_Main_showArray7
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

func Get_Main_describe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_0_box)))
	})
}

func Get_Main_applyAppend() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(append_0_box gopurs_runtime.Value, values_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_applyAppend(append_0_box, gopurs_runtime.ArrayValues(values_1_box), value_2_box))
	})
}

func Get_Main_appendItem() gopurs_runtime.Value {
	return Get_Data_Array_snoc()
}

func Get_Main_appendInt() gopurs_runtime.Value {
	return Get_Data_Array_snoc()
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__callback_fn_1 := Get_Effect_Ref_go__new()
		__callback_arg_2 := GRec_Main_462672526{[][]int64{[]int64{}, []int64{int64(1), int64(2)}}, []bool{true, false}, GRec_Main_1861316532{"kept", GRec_Main_3162655302{int64(7), int64(11)}, []int64{int64(13), int64(17)}}, gopurs_runtime.ArrayValues(gopurs_runtime.Array2(gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(n_0.IntVal, int64(2)))
		}), func(n_0 int64) int64 {
			return func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(n_0, int64(2))
		}))), []int64{int64(-2147483648), int64(0), int64(2147483647)}, gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array2(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993((&Constructor_Data_List_Types_Cons[int64]{1, int64(3), (&Constructor_Data_List_Types_Cons[int64]{1, int64(5), (*Constructor_Data_List_Types_Cons[int64])(nil)})})))}), Rebox_Main_849153993_3704040722), []float64{1.25, -2.5}, []string{"", "λ😀"}}
		__local_var_0_0 := func(__native_callback func(GRec_Main_462672526) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_2)
			}
			return gopurs_runtime.Apply(__callback_fn_1, BoxRec_Main_462672526(__callback_arg_2))
		}(gopurs_runtime.FunctionData[func(GRec_Main_462672526) gopurs_runtime.Value](__callback_fn_1))
		inputsRef_1_3 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_5 := gopurs_runtime.AsEffectRef(inputsRef_1_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		input_2_4 := refRd_val_5
		_dollar___unused_3_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_4, "ints"), gopurs_runtime.Int(int64(-7)))), []int64{int64(-2147483648), int64(0), int64(2147483647), int64(-7)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_6
		_dollar___unused_4_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.IntArray([]int64{}), gopurs_runtime.Int(int64(42)))), []int64{int64(42)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_7
		_dollar___unused_5_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqNumber()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray1())), BoxRec_Main_1679613358(GRec_Main_1679613358{gopurs_runtime.UnboxFloatArray(gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_4, "numbers")), gopurs_runtime.Float(3.75)))), []float64{1.25, -2.5, 3.75}}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_8
		_dollar___unused_6_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray2())), BoxRec_Main_1325180814(GRec_Main_1325180814{gopurs_runtime.UnboxStringArray(gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_4, "strings")), gopurs_runtime.StrWithCodeUnits("last", 4)))), []string{"", "λ😀", "last"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_9
		_dollar___unused_7_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray3())), BoxRec_Main_3356010798(GRec_Main_3356010798{func() []bool {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_4, "booleans")), gopurs_runtime.Bool(true))))
			unboxed := make([]bool, len(arr))
			for i, v := range arr {
				unboxed[i] = (v.IntVal) != (0)
			}
			return unboxed
		}(), []bool{true, false, true}}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_10
		_dollar___unused_8_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray5())), BoxRec_Main_1477694574(GRec_Main_1477694574{func() [][]int64 {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_4, "arrays")), gopurs_runtime.IntArray([]int64{int64(3)}))))
			unboxed := make([][]int64, len(arr))
			for i, v := range arr {
				unboxed[i] = gopurs_runtime.UnboxIntArray(v)
			}
			return unboxed
		}(), [][]int64{[]int64{}, []int64{int64(1), int64(2)}, []int64{int64(3)}}}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_11
		_dollar___unused_9_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_List_Types_eqList(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray6())), BoxRec_Main_2367801742(GRec_Main_2367801742{gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_4, "lists")), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(7)), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)}))})), Rebox_Main_849153993_3704040722), gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.Array3(gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993((&Constructor_Data_List_Types_Cons[int64]{1, int64(3), (&Constructor_Data_List_Types_Cons[int64]{1, int64(5), (*Constructor_Data_List_Types_Cons[int64])(nil)})})))}, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993((&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (*Constructor_Data_List_Types_Cons[int64])(nil)})))}), Rebox_Main_849153993_3704040722)}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_12
		arrayIntrinsic_arg_14 := func(f_10 gopurs_runtime.Value) int64 {
			return gopurs_runtime.Apply(f_10, gopurs_runtime.Int(int64(10))).IntVal
		}
		_ = arrayIntrinsic_arg_14
		arrayIntrinsic_arg_15 := Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_4, "functions")), gopurs_runtime.IntAddFunc(int64(-3)))
		_ = arrayIntrinsic_arg_15
		_dollar___unused_10_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{func() []int64 {
			arr_val_arrayMap13 := arrayIntrinsic_arg_15
			_ = arr_val_arrayMap13
			arr_go_arrayMap13 := arr_val_arrayMap13
			_ = arr_go_arrayMap13
			res_go_arrayMap13 := make([]int64, len(arr_go_arrayMap13))
			for i_arrayMap13, v_arrayMap13 := range arr_go_arrayMap13 {
				res_go_arrayMap13[i_arrayMap13] = arrayIntrinsic_arg_14(v_arrayMap13)
			}
			return res_go_arrayMap13
		}(), []int64{int64(11), int64(20), int64(7)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_13
		_dollar___unused_11_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valuesIsSymbol(), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, Get_Main_positionIsSymbol(), Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_columnIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.Value{}, Get_Main_labelIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray7())), BoxRec_Main_1659944686(GRec_Main_1659944686{func() []struct {
			P_label    string
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_values []int64
		} {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(gopurs_runtime.MapBoxSlice([]struct {
				P_label    string
				P_position struct {
					P_column int64
					P_line   int64
				}
				P_values []int64
			}{UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_4, "entry"))}, BoxRec_Main_1861316532)), gopurs_runtime.RecordDict3("label", "position", "values", gopurs_runtime.StrWithCodeUnits("new", 3), gopurs_runtime.RecordDict2("column", "line", gopurs_runtime.Int(int64(19)), gopurs_runtime.Int(int64(23))), gopurs_runtime.IntArray([]int64{int64(29)})))))
			unboxed := make([]struct {
				P_label    string
				P_position struct {
					P_column int64
					P_line   int64
				}
				P_values []int64
			}, len(arr))
			for i, v := range arr {
				unboxed[i] = UnboxRec_Main_1861316532(v)
			}
			return unboxed
		}(), func() []struct {
			P_label    string
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_values []int64
		} {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array2(gopurs_runtime.RecordGet(input_2_4, "entry"), BoxRec_Main_1861316532(struct {
				P_label    string
				P_position struct {
					P_column int64
					P_line   int64
				}
				P_values []int64
			}{"new", struct {
				P_column int64
				P_line   int64
			}{int64(19), int64(23)}, []int64{int64(29)}})))
			unboxed := make([]struct {
				P_label    string
				P_position struct {
					P_column int64
					P_line   int64
				}
				P_values []int64
			}, len(arr))
			for i, v := range arr {
				unboxed[i] = UnboxRec_Main_1861316532(v)
			}
			return unboxed
		}()}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_16
		arrayIntrinsic_arg_18 := Get_Main_describe()
		_ = arrayIntrinsic_arg_18
		arrayIntrinsic_arg_19 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_4, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})})}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((&Constructor_Main_Item{1, GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}}, (*Constructor_Data_List_Types_Cons[int64])(nil)}))})
		_ = arrayIntrinsic_arg_19
		arrayIntrinsic_arg_20 := Get_Main_describe()
		_ = arrayIntrinsic_arg_20
		arrayIntrinsic_arg_21 := []*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_4, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})}), (&Constructor_Main_Item{1, struct {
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
		_ = arrayIntrinsic_arg_21
		_dollar___unused_12_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray2())), BoxRec_Main_1325180814(GRec_Main_1325180814{func() []string {
			arr_val_arrayMap15 := arrayIntrinsic_arg_19
			_ = arr_val_arrayMap15
			arr_go_arrayMap15 := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
			_ = arr_go_arrayMap15
			res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
			for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
				res_go_arrayMap15[i_arrayMap15] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap15))
			}
			return res_go_arrayMap15
		}(), func() []string {
			arr_val_arrayMap15 := arrayIntrinsic_arg_21
			_ = arr_val_arrayMap15
			arr_go_arrayMap15 := arr_val_arrayMap15
			_ = arr_go_arrayMap15
			res_go_arrayMap15 := make([]string, len(arr_go_arrayMap15))
			for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
				res_go_arrayMap15[i_arrayMap15] = Call_Main_describe(v_arrayMap15)
			}
			return res_go_arrayMap15
		}()}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_17
		arrayIntrinsic_arg_23 := Get_Main_describe()
		_ = arrayIntrinsic_arg_23
		arrayIntrinsic_arg_24 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((*Constructor_Main_Item)(nil))})
		_ = arrayIntrinsic_arg_24
		_dollar___unused_13_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray2())), BoxRec_Main_1325180814(GRec_Main_1325180814{func() []string {
			arr_val_arrayMap16 := arrayIntrinsic_arg_24
			_ = arr_val_arrayMap16
			arr_go_arrayMap16 := gopurs_runtime.ArrayValues(arr_val_arrayMap16)
			_ = arr_go_arrayMap16
			res_go_arrayMap16 := make([]string, len(arr_go_arrayMap16))
			for i_arrayMap16, v_arrayMap16 := range arr_go_arrayMap16 {
				res_go_arrayMap16[i_arrayMap16] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap16))
			}
			return res_go_arrayMap16
		}(), []string{"empty"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_22
		_dollar___unused_14_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{int64(2), int64(2)}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_25
		partialRef_15_26 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_4, "ints")))
		refRd_st_28 := gopurs_runtime.AsEffectRef(partialRef_15_26)
		refRd_st_28.Mu.Lock()
		refRd_val_28 := refRd_st_28.Val
		refRd_st_28.Mu.Unlock()
		partial_16_27 := refRd_val_28
		_dollar___unused_17_29 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply(partial_16_27, gopurs_runtime.Int(int64(5)))), []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_29
		_dollar___unused_18_30 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply(partial_16_27, gopurs_runtime.Int(int64(9)))), []int64{int64(-2147483648), int64(0), int64(2147483647), int64(9)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_18_30
		aliasRef_19_31 := gopurs_runtime.NewEffectRef(Get_Data_Array_snoc())
		refRd_st_33 := gopurs_runtime.AsEffectRef(aliasRef_19_31)
		refRd_st_33.Mu.Lock()
		refRd_val_33 := refRd_st_33.Val
		refRd_st_33.Mu.Unlock()
		alias_20_32 := refRd_val_33
		_dollar___unused_21_34 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray2())), BoxRec_Main_1325180814(GRec_Main_1325180814{gopurs_runtime.UnboxStringArray(gopurs_runtime.Array(Call_Main_applyAppend(alias_20_32, gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_4, "strings")), gopurs_runtime.StrWithCodeUnits("alias", 5)))), []string{"", "λ😀", "alias"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_34
		_dollar___unused_22_35 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray2())), BoxRec_Main_1325180814(GRec_Main_1325180814{gopurs_runtime.UnboxStringArray(gopurs_runtime.Array(Call_Main_applyAppend(alias_20_32, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{})), gopurs_runtime.StrWithCodeUnits("only", 4)))), []string{"only"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_35
		firstRef_23_36 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_4, "ints"), gopurs_runtime.Int(int64(5))))
		refRd_st_38 := gopurs_runtime.AsEffectRef(firstRef_23_36)
		refRd_st_38.Mu.Lock()
		refRd_val_38 := refRd_st_38.Val
		refRd_st_38.Mu.Unlock()
		first_24_37 := refRd_val_38
		_dollar___unused_25_39 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Main_appendInt(), first_24_37, gopurs_runtime.Int(int64(6)))), []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(6)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_25_39
		_dollar___unused_26_40 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Main_appendInt(), first_24_37, gopurs_runtime.Int(int64(8)))), []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(8)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_26_40
		_dollar___unused_27_41 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(first_24_37), []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_27_41
		refRd_st_43 := gopurs_runtime.AsEffectRef(inputsRef_1_3)
		refRd_st_43.Mu.Lock()
		refRd_val_43 := refRd_st_43.Val
		refRd_st_43.Mu.Unlock()
		preserved_28_42 := refRd_val_43
		_dollar___unused_29_44 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(preserved_28_42, "ints")), []int64{int64(-2147483648), int64(0), int64(2147483647)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_29_44
		_dollar___unused_30_45 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray5())), BoxRec_Main_1477694574(GRec_Main_1477694574{func() [][]int64 {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(preserved_28_42, "arrays"))
			unboxed := make([][]int64, len(arr))
			for i, v := range arr {
				unboxed[i] = gopurs_runtime.UnboxIntArray(v)
			}
			return unboxed
		}(), [][]int64{[]int64{}, []int64{int64(1), int64(2)}}}), gopurs_runtime.Value{})
		_ = _dollar___unused_30_45
		_dollar___unused_31_46 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray2())), BoxRec_Main_1325180814(GRec_Main_1325180814{gopurs_runtime.UnboxStringArray(gopurs_runtime.RecordGet(preserved_28_42, "strings")), []string{"", "λ😀"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_31_46
		shared_32_47 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		_ = shared_32_47
		other_33_48 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(20)))
		_ = other_33_48
		cellsRef_34_49 := gopurs_runtime.NewEffectRef(gopurs_runtime.MapBoxSlice([]struct {
			P_cell  gopurs_runtime.Value
			P_label string
		}{struct {
			P_cell  gopurs_runtime.Value
			P_label string
		}{shared_32_47, "shared"}}, BoxRec_Main_3141075777))
		refRd_st_51 := gopurs_runtime.AsEffectRef(cellsRef_34_49)
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		cells_35_50 := refRd_val_51
		_ = cells_35_50
		withOther_36_52 := func() []struct {
			P_cell  gopurs_runtime.Value
			P_label string
		} {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(Call_Data_Array_snoc(gopurs_runtime.ArrayValues(cells_35_50), gopurs_runtime.RecordDict2("cell", "label", other_33_48, gopurs_runtime.StrWithCodeUnits("other", 5)))))
			unboxed := make([]struct {
				P_cell  gopurs_runtime.Value
				P_label string
			}, len(arr))
			if len(arr) > 0 && arr[0].Type == gopurs_runtime.TypeRecord2 && arr[0].UnsafePtr != nil {
				_keys0 := (*gopurs_runtime.RecordData2)(arr[0].UnsafePtr).RecordKeys2
				if _keys0 != nil && _keys0.K0 == "cell" && _keys0.K1 == "label" {
					for i, v := range arr {
						if v.Type == gopurs_runtime.TypeRecord2 && v.UnsafePtr != nil {
							_d := (*gopurs_runtime.RecordData2)(v.UnsafePtr)
							if _d.RecordKeys2 == _keys0 {
								unboxed[i] = struct {
									P_cell  gopurs_runtime.Value
									P_label string
								}{_d.V0, _d.V1.StrVal()}
								continue
							}
						}
						unboxed[i] = UnboxRec_Main_3141075777(v)
					}
					return unboxed
				}
			}
			for i, v := range arr {
				unboxed[i] = UnboxRec_Main_3141075777(v)
			}
			return unboxed
		}()
		_ = withOther_36_52
		var __t56 gopurs_runtime.Value
		{
			if (int64(len(withOther_36_52))) == (int64(2)) {
				refWr_st_55 := gopurs_runtime.AsEffectRef(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(gopurs_runtime.MapBoxSlice(withOther_36_52, BoxRec_Main_3141075777), 0), "cell"))
				refWr_st_55.Mu.Lock()
				refWr_st_55.Val = gopurs_runtime.Int(int64(41))
				refWr_st_55.Mu.Unlock()
				__t56 = gopurs_runtime.Apply3(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(42)), gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(gopurs_runtime.MapBoxSlice(withOther_36_52, BoxRec_Main_3141075777), 1), "cell"), gopurs_runtime.Value{})
				goto end_branch_56
			}
		}
		{
			__t56 = gopurs_runtime.Apply(gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{int64(len(withOther_36_52)), int64(2)})), gopurs_runtime.Value{})
		}
	end_branch_56:
		_dollar___unused_37_53 := __t56
		_ = _dollar___unused_37_53
		refRd_st_58 := gopurs_runtime.AsEffectRef(shared_32_47)
		refRd_st_58.Mu.Lock()
		refRd_val_58 := refRd_st_58.Val
		refRd_st_58.Mu.Unlock()
		sharedValue_38_57 := refRd_val_58
		refRd_st_60 := gopurs_runtime.AsEffectRef(other_33_48)
		refRd_st_60.Mu.Lock()
		refRd_val_60 := refRd_st_60.Val
		refRd_st_60.Mu.Unlock()
		otherValue_39_59 := refRd_val_60
		_dollar___unused_40_61 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{sharedValue_38_57.IntVal, int64(41)}), gopurs_runtime.Value{})
		_ = _dollar___unused_40_61
		_dollar___unused_41_62 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{otherValue_39_59.IntVal, int64(42)}), gopurs_runtime.Value{})
		_ = _dollar___unused_41_62
		_dollar___unused_42_63 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{int64(gopurs_runtime.ArrayLength(cells_35_50)), int64(1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_42_63
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Empty struct {
	Rc uint32
}

type Constructor_Main_Item struct {
	Rc uint32
	V0 GRec_Main_1861316532
	V1 *Constructor_Data_List_Types_Cons[int64]
}

func Call_Main_describe(v_0 *Constructor_Main_Item) string {
	var __t0 string
	{
		if v_0 == nil {
			__t0 = "empty"
			goto end_branch_0
		}
	}
	{
		if v_0 != nil {
			__t0 = gopurs_runtime.ConcatString4(gopurs_runtime.ConcatString4((v_0).V0.P_label, ":", gopurs_runtime.Apply(Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), BoxRec_Main_3162655302((v_0).V0.P_position)).StrVal(), ":"), gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), gopurs_runtime.IntArray((v_0).V0.P_values)).StrVal(), ":", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_List_Types_showList(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993((v_0).V1))}).StrVal())
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Main_applyAppend(append_0 gopurs_runtime.Value, values_1 []gopurs_runtime.Value, value_2 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(append_0, gopurs_runtime.Array(values_1), value_2))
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

func Rebox_Main_1386611502_1953100407(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]string])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_3188215475(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]GRec_Main_1861316532] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]struct {
		P_label    string
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_values []int64
	}])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_3263178038(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[float64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_3467499472(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]float64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_38358956(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]bool])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_927154015(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]*Constructor_Data_List_Types_Cons[int64]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]*Constructor_Data_List_Types_Cons[int64]])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_940452149(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[][]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[][]int64])(unsafe.Pointer(in))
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

func Rebox_Main_3790796878_687527510(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[float64])(unsafe.Pointer(in))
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
	clone.P_values = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "values"))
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
		if recordProjection_keys != nil && recordProjection_keys.K0 == "cell" && recordProjection_keys.K1 == "label" {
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
		if recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line" {
			clone.P_column = recordProjection_value0
			clone.P_line = recordProjection_value1
			return clone
		}
	}
	clone.P_column = gopurs_runtime.RecordGet(orig, "column").IntVal
	clone.P_line = gopurs_runtime.RecordGet(orig, "line").IntVal
	return clone
}

func BoxRec_Main_1325180814(orig GRec_Main_1325180814) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.StringArray(orig.P_actual), gopurs_runtime.StringArray(orig.P_expected))
}

func BoxRec_Main_1477694574(orig GRec_Main_1477694574) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
		arr := orig.P_actual
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.IntArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}(), func() gopurs_runtime.Value {
		arr := orig.P_expected
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.IntArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}())
}

func BoxRec_Main_1659944686(orig GRec_Main_1659944686) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.MapBoxSlice(orig.P_actual, BoxRec_Main_1861316532), gopurs_runtime.MapBoxSlice(orig.P_expected, BoxRec_Main_1861316532))
}

func BoxRec_Main_1679613358(orig GRec_Main_1679613358) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.FloatArray(orig.P_actual), gopurs_runtime.FloatArray(orig.P_expected))
}

func BoxRec_Main_1861316532(orig GRec_Main_1861316532) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict3("label", "position", "values", gopurs_runtime.Str(orig.P_label), BoxRec_Main_3162655302(orig.P_position), gopurs_runtime.IntArray(orig.P_values))
}

func BoxRec_Main_2367801742(orig GRec_Main_2367801742) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.BoxReboxedStructPtrSlice(orig.P_actual, 1358893437, Rebox_Main_3704040722_849153993), gopurs_runtime.BoxReboxedStructPtrSlice(orig.P_expected, 1358893437, Rebox_Main_3704040722_849153993))
}

func BoxRec_Main_3141075777(orig GRec_Main_3141075777) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("cell", "label", orig.P_cell, gopurs_runtime.Str(orig.P_label))
}

func BoxRec_Main_3162655302(orig GRec_Main_3162655302) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("column", "line", gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line))
}

func BoxRec_Main_3356010798(orig GRec_Main_3356010798) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
		arr := orig.P_actual
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.Bool(v)
		}
		return gopurs_runtime.Array(boxed)
	}(), func() gopurs_runtime.Value {
		arr := orig.P_expected
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.Bool(v)
		}
		return gopurs_runtime.Array(boxed)
	}())
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}

func BoxRec_Main_462672526(orig GRec_Main_462672526) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictInterned([]string{"arrays", "booleans", "entry", "functions", "ints", "lists", "numbers", "strings"}, []gopurs_runtime.Value{func() gopurs_runtime.Value {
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

func BoxRec_Main_885756974(orig GRec_Main_885756974) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.IntArray(orig.P_actual), gopurs_runtime.IntArray(orig.P_expected))
}
