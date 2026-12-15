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

var cache_Main_showRecord gopurs_runtime.Value
var once_Main_showRecord sync.Once

func Get_Main_showRecord() gopurs_runtime.Value {
	once_Main_showRecord.Do(func() {
		cache_Main_showRecord = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main_showRecord
}

var cache_Main_columnIsSymbol gopurs_runtime.Value
var once_Main_columnIsSymbol sync.Once

func Get_Main_columnIsSymbol() gopurs_runtime.Value {
	once_Main_columnIsSymbol.Do(func() {
		cache_Main_columnIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("column", 6)
		}))
	})
	return cache_Main_columnIsSymbol
}

var cache_Main_lineIsSymbol gopurs_runtime.Value
var once_Main_lineIsSymbol sync.Once

func Get_Main_lineIsSymbol() gopurs_runtime.Value {
	once_Main_lineIsSymbol.Do(func() {
		cache_Main_lineIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("line", 4)
		}))
	})
	return cache_Main_lineIsSymbol
}

var cache_Main_showRecordFieldsCons gopurs_runtime.Value
var once_Main_showRecordFieldsCons sync.Once

func Get_Main_showRecordFieldsCons() gopurs_runtime.Value {
	once_Main_showRecordFieldsCons.Do(func() {
		cache_Main_showRecordFieldsCons = Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main_showRecordFieldsCons
}

var cache_Main_showRecord1 gopurs_runtime.Value
var once_Main_showRecord1 sync.Once

func Get_Main_showRecord1() gopurs_runtime.Value {
	once_Main_showRecord1.Do(func() {
		cache_Main_showRecord1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main_showRecord1
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main_showArray
}

var cache_Main_showList gopurs_runtime.Value
var once_Main_showList sync.Once

func Get_Main_showList() gopurs_runtime.Value {
	once_Main_showList.Do(func() {
		cache_Main_showList = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2622893113_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[int64]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 1358893437 && v_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_0
				}
			}
			__t0 = Call_Main___gopurs_cold_branch_0(v_0)
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_showList
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
}

var cache_Main_eqArray1 gopurs_runtime.Value
var once_Main_eqArray1 sync.Once

func Get_Main_eqArray1() gopurs_runtime.Value {
	once_Main_eqArray1.Do(func() {
		cache_Main_eqArray1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqNumber()))})
	})
	return cache_Main_eqArray1
}

var cache_Main_showArray1 gopurs_runtime.Value
var once_Main_showArray1 sync.Once

func Get_Main_showArray1() gopurs_runtime.Value {
	once_Main_showArray1.Do(func() {
		cache_Main_showArray1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3467499472_1386611502((&Constructor_Data_Show_Show[[]float64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl())})))}
	})
	return cache_Main_showArray1
}

var cache_Main_eqArray2 gopurs_runtime.Value
var once_Main_eqArray2 sync.Once

func Get_Main_eqArray2() gopurs_runtime.Value {
	once_Main_eqArray2.Do(func() {
		cache_Main_eqArray2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main_eqArray2
}

var cache_Main_showArray2 gopurs_runtime.Value
var once_Main_showArray2 sync.Once

func Get_Main_showArray2() gopurs_runtime.Value {
	once_Main_showArray2.Do(func() {
		cache_Main_showArray2 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main_showArray2
}

var cache_Main_eqArray3 gopurs_runtime.Value
var once_Main_eqArray3 sync.Once

func Get_Main_eqArray3() gopurs_runtime.Value {
	once_Main_eqArray3.Do(func() {
		cache_Main_eqArray3 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))})
	})
	return cache_Main_eqArray3
}

var cache_Main_showArray3 gopurs_runtime.Value
var once_Main_showArray3 sync.Once

func Get_Main_showArray3() gopurs_runtime.Value {
	once_Main_showArray3.Do(func() {
		cache_Main_showArray3 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_38358956_1386611502((&Constructor_Data_Show_Show[[]bool]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if (v_0.IntVal) != (0) {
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
	return cache_Main_showArray3
}

var cache_Main_eqArray4 gopurs_runtime.Value
var once_Main_eqArray4 sync.Once

func Get_Main_eqArray4() gopurs_runtime.Value {
	once_Main_eqArray4.Do(func() {
		cache_Main_eqArray4 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray4
}

var cache_Main_eqArray5 gopurs_runtime.Value
var once_Main_eqArray5 sync.Once

func Get_Main_eqArray5() gopurs_runtime.Value {
	once_Main_eqArray5.Do(func() {
		cache_Main_eqArray5 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))})
	})
	return cache_Main_eqArray5
}

var cache_Main_showArray4 gopurs_runtime.Value
var once_Main_showArray4 sync.Once

func Get_Main_showArray4() gopurs_runtime.Value {
	once_Main_showArray4.Do(func() {
		cache_Main_showArray4 = func() gopurs_runtime.Value {
			orig := struct {
				P_show gopurs_runtime.Value
			}{gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_show)
		}()
	})
	return cache_Main_showArray4
}

var cache_Main_showArray5 gopurs_runtime.Value
var once_Main_showArray5 sync.Once

func Get_Main_showArray5() gopurs_runtime.Value {
	once_Main_showArray5.Do(func() {
		cache_Main_showArray5 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_940452149_1386611502((&Constructor_Data_Show_Show[[][]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))})))}
	})
	return cache_Main_showArray5
}

var cache_Main_eqArray6 gopurs_runtime.Value
var once_Main_eqArray6 sync.Once

func Get_Main_eqArray6() gopurs_runtime.Value {
	once_Main_eqArray6.Do(func() {
		cache_Main_eqArray6 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main___gopurs_localrec_2(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_1), true))
		})))
	})
	return cache_Main_eqArray6
}

var cache_Main_showArray6 gopurs_runtime.Value
var once_Main_showArray6 sync.Once

func Get_Main_showArray6() gopurs_runtime.Value {
	once_Main_showArray6.Do(func() {
		cache_Main_showArray6 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_927154015_1386611502((&Constructor_Data_Show_Show[[]*Constructor_Data_List_Types_Cons[int64]]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 1358893437 && v_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_0
				}
			}
			__t0 = Call_Main___gopurs_cold_branch_3(v_0)
		end_branch_0:
			return __t0
		}))})))}
	})
	return cache_Main_showArray6
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRec
}

var cache_Main_eqRowCons gopurs_runtime.Value
var once_Main_eqRowCons sync.Once

func Get_Main_eqRowCons() gopurs_runtime.Value {
	once_Main_eqRowCons.Do(func() {
		cache_Main_eqRowCons = gopurs_runtime.Apply2(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRowCons
}

var cache_Main_valuesIsSymbol gopurs_runtime.Value
var once_Main_valuesIsSymbol sync.Once

func Get_Main_valuesIsSymbol() gopurs_runtime.Value {
	once_Main_valuesIsSymbol.Do(func() {
		cache_Main_valuesIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("values", 6)
		}))
	})
	return cache_Main_valuesIsSymbol
}

var cache_Main_positionIsSymbol gopurs_runtime.Value
var once_Main_positionIsSymbol sync.Once

func Get_Main_positionIsSymbol() gopurs_runtime.Value {
	once_Main_positionIsSymbol.Do(func() {
		cache_Main_positionIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("position", 8)
		}))
	})
	return cache_Main_positionIsSymbol
}

var cache_Main_labelIsSymbol gopurs_runtime.Value
var once_Main_labelIsSymbol sync.Once

func Get_Main_labelIsSymbol() gopurs_runtime.Value {
	once_Main_labelIsSymbol.Do(func() {
		cache_Main_labelIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("label", 5)
		}))
	})
	return cache_Main_labelIsSymbol
}

var cache_Main_eqArray7 gopurs_runtime.Value
var once_Main_eqArray7 sync.Once

func Get_Main_eqArray7() gopurs_runtime.Value {
	once_Main_eqArray7.Do(func() {
		cache_Main_eqArray7 = func() gopurs_runtime.Value {
			__local_var_0_0 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
			_ = __local_var_0_0
			return Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
				orig := struct {
					P_eq gopurs_runtime.Value
				}{gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_1, "label").StrVal()) == (gopurs_runtime.RecordGet(rb_2, "label").StrVal())) && ((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_1, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_2, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_1, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_2, "position"), "line").IntVal))) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_1, "values"), gopurs_runtime.RecordGet(rb_2, "values")).IntVal) != (0))))
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, orig.P_eq)
			}())
		}()
	})
	return cache_Main_eqArray7
}

var cache_Main_showArray7 gopurs_runtime.Value
var once_Main_showArray7 sync.Once

func Get_Main_showArray7() gopurs_runtime.Value {
	once_Main_showArray7.Do(func() {
		cache_Main_showArray7 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3188215475_1386611502((&Constructor_Data_Show_Show[[]GRec_Main_1861316532]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_labelIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray4()), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"))})))}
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

func Get_Main_applyAppend__3199238329() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(append_0_box gopurs_runtime.Value, values_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StringArray(Call_Main_applyAppend__3199238329(append_0_box, gopurs_runtime.BorrowStringArray(values_1_box), value_2_box.StrVal()))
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
		arrayEq_arg_7 := __local_var_4_5
		_ = arrayEq_arg_7
		arrayEq_arg_8 := __local_var_3_4
		_ = arrayEq_arg_8
		result_5_6 := func() bool {
			arrayEq_leftValue := arrayEq_arg_7
			arrayEq_rightValue := arrayEq_arg_8
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_5_6
		message_6_9 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_3_4)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_4_5).StrVal())
		__local_var_7_10 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_9))
		_ = __local_var_7_10
		var __t13 gopurs_runtime.Value
		if (result_5_6) != (true) {
			__t13 = gopurs_runtime.Apply(__local_var_7_10, gopurs_runtime.Value{})
		} else {
			__t13 = Get_Data_Unit_unit()
		}
		_dollar___unused_8_12 := __t13
		_ = _dollar___unused_8_12
		__ffi_effect_arg_15 := message_6_9
		__ffi_effect_arg_16 := result_5_6
		_dollar___unused_8_11 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_15, __ffi_effect_arg_16)
		_ = _dollar___unused_8_11
		__local_var_9_17 := []int64{int64(42)}
		__local_var_10_18 := gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.IntArray([]int64{}), gopurs_runtime.Int(int64(42)))
		arrayEq_arg_20 := __local_var_10_18
		_ = arrayEq_arg_20
		arrayEq_arg_21 := __local_var_9_17
		_ = arrayEq_arg_21
		result_11_19 := func() bool {
			arrayEq_leftValue := arrayEq_arg_20
			arrayEq_rightValue := arrayEq_arg_21
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_11_19
		message_12_22 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_9_17)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_10_18).StrVal())
		__local_var_13_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_22))
		_ = __local_var_13_23
		var __t26 gopurs_runtime.Value
		if (result_11_19) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_13_23, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_25 := __t26
		_ = _dollar___unused_14_25
		__ffi_effect_arg_28 := message_12_22
		__ffi_effect_arg_29 := result_11_19
		_dollar___unused_14_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _dollar___unused_14_24
		__local_var_15_30 := []float64{1.25, -2.5, 3.75}
		__local_var_16_31 := Call_Data_Array_snoc__2031673812(gopurs_runtime.BorrowFloatArray(gopurs_runtime.RecordGet(input_2_2, "numbers")), 3.75)
		arrayEq_arg_33 := __local_var_16_31
		_ = arrayEq_arg_33
		arrayEq_arg_34 := __local_var_15_30
		_ = arrayEq_arg_34
		result_17_32 := func() bool {
			arrayEq_leftValue := arrayEq_arg_33
			arrayEq_rightValue := arrayEq_arg_34
			arrayEq_left_35 := arrayEq_leftValue
			_ = arrayEq_left_35
			arrayEq_right_35 := arrayEq_rightValue
			_ = arrayEq_right_35
			return slices.Equal(arrayEq_left_35, arrayEq_right_35)
			return true
		}()
		_ = result_17_32
		message_18_35 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray(__local_var_15_30)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray(__local_var_16_31)).StrVal())
		__local_var_19_36 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_35))
		_ = __local_var_19_36
		var __t39 gopurs_runtime.Value
		if (result_17_32) != (true) {
			__t39 = gopurs_runtime.Apply(__local_var_19_36, gopurs_runtime.Value{})
		} else {
			__t39 = Get_Data_Unit_unit()
		}
		_dollar___unused_20_38 := __t39
		_ = _dollar___unused_20_38
		__ffi_effect_arg_41 := message_18_35
		__ffi_effect_arg_42 := result_17_32
		_dollar___unused_20_37 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_41, __ffi_effect_arg_42)
		_ = _dollar___unused_20_37
		__local_var_21_43 := []string{"", "λ😀", "last"}
		__local_var_22_44 := Call_Data_Array_snoc__2342910242(gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(input_2_2, "strings")), "last")
		arrayEq_arg_46 := __local_var_22_44
		_ = arrayEq_arg_46
		arrayEq_arg_47 := __local_var_21_43
		_ = arrayEq_arg_47
		result_23_45 := func() bool {
			arrayEq_leftValue := arrayEq_arg_46
			arrayEq_rightValue := arrayEq_arg_47
			arrayEq_left_48 := arrayEq_leftValue
			_ = arrayEq_left_48
			arrayEq_right_48 := arrayEq_rightValue
			_ = arrayEq_right_48
			return slices.Equal(arrayEq_left_48, arrayEq_right_48)
			return true
		}()
		_ = result_23_45
		message_24_48 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_21_43)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_22_44)).StrVal())
		__local_var_25_49 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_48))
		_ = __local_var_25_49
		var __t52 gopurs_runtime.Value
		if (result_23_45) != (true) {
			__t52 = gopurs_runtime.Apply(__local_var_25_49, gopurs_runtime.Value{})
		} else {
			__t52 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_51 := __t52
		_ = _dollar___unused_26_51
		__ffi_effect_arg_54 := message_24_48
		__ffi_effect_arg_55 := result_23_45
		_dollar___unused_26_50 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_54, __ffi_effect_arg_55)
		_ = _dollar___unused_26_50
		__local_var_27_56 := []bool{true, false, true}
		__local_var_28_57 := Call_Data_Array_snoc__1829638003(func() []bool {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_2, "booleans"))
			unboxed := make([]bool, len(arr))
			for i, v := range arr {
				unboxed[i] = (v.IntVal) != (0)
			}
			return unboxed
		}(), true)
		arrayEq_arg_59 := __local_var_28_57
		_ = arrayEq_arg_59
		arrayEq_arg_60 := __local_var_27_56
		_ = arrayEq_arg_60
		result_29_58 := func() bool {
			arrayEq_leftValue := arrayEq_arg_59
			arrayEq_rightValue := arrayEq_arg_60
			arrayEq_left_61 := arrayEq_leftValue
			_ = arrayEq_left_61
			arrayEq_right_61 := arrayEq_rightValue
			_ = arrayEq_right_61
			return slices.Equal(arrayEq_left_61, arrayEq_right_61)
			return true
		}()
		_ = result_29_58
		message_30_61 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_30 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t62 gopurs_runtime.Value
			{
				if (v_30.IntVal) != (0) {
					__t62 = gopurs_runtime.StrWithCodeUnits("true", 4)
					goto end_branch_62
				}
			}
			{
				__t62 = gopurs_runtime.StrWithCodeUnits("false", 5)
			}
		end_branch_62:
			return __t62
		}), func() gopurs_runtime.Value {
			arr := __local_var_27_56
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.Bool(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_30 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t63 gopurs_runtime.Value
			{
				if (v_30.IntVal) != (0) {
					__t63 = gopurs_runtime.StrWithCodeUnits("true", 4)
					goto end_branch_63
				}
			}
			{
				__t63 = gopurs_runtime.StrWithCodeUnits("false", 5)
			}
		end_branch_63:
			return __t63
		}), func() gopurs_runtime.Value {
			arr := __local_var_28_57
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.Bool(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal())
		__local_var_31_64 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_61))
		_ = __local_var_31_64
		var __t67 gopurs_runtime.Value
		if (result_29_58) != (true) {
			__t67 = gopurs_runtime.Apply(__local_var_31_64, gopurs_runtime.Value{})
		} else {
			__t67 = Get_Data_Unit_unit()
		}
		_dollar___unused_32_66 := __t67
		_ = _dollar___unused_32_66
		__ffi_effect_arg_69 := message_30_61
		__ffi_effect_arg_70 := result_29_58
		_dollar___unused_32_65 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_69, __ffi_effect_arg_70)
		_ = _dollar___unused_32_65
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
		result_35_73 := (gopurs_runtime.Apply2(Rebox_Main_3790796878_228085653(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray5())).V0, func() gopurs_runtime.Value {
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
		_ = result_35_73
		message_36_74 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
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
		__local_var_37_75 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_74))
		_ = __local_var_37_75
		var __t78 gopurs_runtime.Value
		if (result_35_73) != (true) {
			__t78 = gopurs_runtime.Apply(__local_var_37_75, gopurs_runtime.Value{})
		} else {
			__t78 = Get_Data_Unit_unit()
		}
		_dollar___unused_38_77 := __t78
		_ = _dollar___unused_38_77
		__ffi_effect_arg_80 := message_36_74
		__ffi_effect_arg_81 := result_35_73
		_dollar___unused_38_76 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_80, __ffi_effect_arg_81)
		_ = _dollar___unused_38_76
		__local_var_39_82 := []*Constructor_Data_List_Types_Cons[int64]{(*Constructor_Data_List_Types_Cons[int64])(nil), (&Constructor_Data_List_Types_Cons[int64]{1, int64(3), (&Constructor_Data_List_Types_Cons[int64]{1, int64(5), (*Constructor_Data_List_Types_Cons[int64])(nil)})}), (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (*Constructor_Data_List_Types_Cons[int64])(nil)})}
		__local_var_40_83 := Call_Data_Array_snoc__2640853809(gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.RecordGet(input_2_2, "lists"), Rebox_Main_849153993_3704040722), (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (*Constructor_Data_List_Types_Cons[int64])(nil)}))
		result_41_84 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(xs_41 gopurs_runtime.Value, ys_42 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main___gopurs_localrec_6(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_41), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_42), true))
		}))), "eq"), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_40_83, 1358893437, Rebox_Main_3704040722_849153993), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_39_82, 1358893437, Rebox_Main_3704040722_849153993)).IntVal) != (0)
		_ = result_41_84
		message_42_87 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_42 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t88 gopurs_runtime.Value
			{
				if v_42.Type == 9 && v_42.IntVal == 1358893437 && v_42.UnsafePtr == nil {
					__t88 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_88
				}
			}
			__t88 = Call_Main___gopurs_cold_branch_7(v_42)
		end_branch_88:
			return __t88
		}), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_39_82, 1358893437, Rebox_Main_3704040722_849153993)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_42 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t89 gopurs_runtime.Value
			{
				if v_42.Type == 9 && v_42.IntVal == 1358893437 && v_42.UnsafePtr == nil {
					__t89 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_89
				}
			}
			__t89 = Call_Main___gopurs_cold_branch_8(v_42)
		end_branch_89:
			return __t89
		}), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_40_83, 1358893437, Rebox_Main_3704040722_849153993)).StrVal())
		__local_var_43_90 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_87))
		_ = __local_var_43_90
		var __t93 gopurs_runtime.Value
		if (result_41_84) != (true) {
			__t93 = gopurs_runtime.Apply(__local_var_43_90, gopurs_runtime.Value{})
		} else {
			__t93 = Get_Data_Unit_unit()
		}
		_dollar___unused_44_92 := __t93
		_ = _dollar___unused_44_92
		__ffi_effect_arg_95 := message_42_87
		__ffi_effect_arg_96 := result_41_84
		_dollar___unused_44_91 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_95, __ffi_effect_arg_96)
		_ = _dollar___unused_44_91
		__local_var_45_97 := []int64{int64(11), int64(20), int64(7)}
		arrayIntrinsic_arg_99 := func(f_46 gopurs_runtime.Value) int64 {
			return gopurs_runtime.Apply(f_46, gopurs_runtime.Int(int64(10))).IntVal
		}
		_ = arrayIntrinsic_arg_99
		__local_var_46_100 := gopurs_runtime.RecordGet(input_2_2, "functions")
		result_47_101 := gopurs_runtime.STArrayThaw(__local_var_46_100)
		_dollar___unused_48_102 := gopurs_runtime.STArrayPush(result_47_101, gopurs_runtime.IntAddFunc(int64(-3)))
		_ = _dollar___unused_48_102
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
		arrayEq_arg_105 := __local_var_46_98
		_ = arrayEq_arg_105
		arrayEq_arg_106 := __local_var_45_97
		_ = arrayEq_arg_106
		result_47_104 := func() bool {
			arrayEq_leftValue := arrayEq_arg_105
			arrayEq_rightValue := arrayEq_arg_106
			arrayEq_left_107 := arrayEq_leftValue
			_ = arrayEq_left_107
			arrayEq_right_107 := arrayEq_rightValue
			_ = arrayEq_right_107
			return gopurs_runtime.EqualIntArray(arrayEq_left_107, arrayEq_right_107)
			return true
		}()
		_ = result_47_104
		message_48_107 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_45_97)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_46_98)).StrVal())
		__local_var_49_108 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_48_107))
		_ = __local_var_49_108
		var __t111 gopurs_runtime.Value
		if (result_47_104) != (true) {
			__t111 = gopurs_runtime.Apply(__local_var_49_108, gopurs_runtime.Value{})
		} else {
			__t111 = Get_Data_Unit_unit()
		}
		_dollar___unused_50_110 := __t111
		_ = _dollar___unused_50_110
		__ffi_effect_arg_113 := message_48_107
		__ffi_effect_arg_114 := result_47_104
		_dollar___unused_50_109 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_113, __ffi_effect_arg_114)
		_ = _dollar___unused_50_109
		__local_var_51_115 := gopurs_runtime.Array2(gopurs_runtime.RecordGet(input_2_2, "entry"), BoxRec_Main_1861316532(GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}}))
		result_52_117 := gopurs_runtime.STArrayThawTyped[GRec_Main_1861316532]([]struct {
			P_label    string
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_values []int64
		}{UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry"))}, func(_stElem GRec_Main_1861316532) gopurs_runtime.Value {
			return BoxRec_Main_1861316532(_stElem)
		})
		_dollar___unused_53_118 := gopurs_runtime.STArrayPushTyped[GRec_Main_1861316532](result_52_117, GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}}, func(_stElem GRec_Main_1861316532) gopurs_runtime.Value {
			return BoxRec_Main_1861316532(_stElem)
		})
		_ = _dollar___unused_53_118
		__local_var_52_116 := gopurs_runtime.STArrayUnsafeFreeze(result_52_117)
		__local_var_53_120 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
		_ = __local_var_53_120
		result_53_119 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
			orig := struct {
				P_eq gopurs_runtime.Value
			}{gopurs_runtime.Func2(func(ra_54 gopurs_runtime.Value, rb_55 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_54, "label").StrVal()) == (gopurs_runtime.RecordGet(rb_55, "label").StrVal())) && ((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_54, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_55, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_54, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_55, "position"), "line").IntVal))) && ((gopurs_runtime.Apply2(__local_var_53_120.V0, gopurs_runtime.RecordGet(ra_54, "values"), gopurs_runtime.RecordGet(rb_55, "values")).IntVal) != (0))))
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, orig.P_eq)
		}()), "eq"), __local_var_52_116, __local_var_51_115).IntVal) != (0)
		_ = result_53_119
		message_54_121 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_labelIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray4()), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_51_115).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_labelIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray4()), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_52_116).StrVal())
		__local_var_55_122 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_121))
		_ = __local_var_55_122
		var __t125 gopurs_runtime.Value
		if (result_53_119) != (true) {
			__t125 = gopurs_runtime.Apply(__local_var_55_122, gopurs_runtime.Value{})
		} else {
			__t125 = Get_Data_Unit_unit()
		}
		_dollar___unused_56_124 := __t125
		_ = _dollar___unused_56_124
		__ffi_effect_arg_127 := message_54_121
		__ffi_effect_arg_128 := result_53_119
		_dollar___unused_56_123 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_127, __ffi_effect_arg_128)
		_ = _dollar___unused_56_123
		arrayIntrinsic_arg_130 := Get_Main_describe()
		_ = arrayIntrinsic_arg_130
		arrayIntrinsic_arg_131 := []*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})}), (&Constructor_Main_Item{1, struct {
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
		_ = arrayIntrinsic_arg_131
		__local_var_57_129 := func() []string {
			arr_val_arrayMap57 := arrayIntrinsic_arg_131
			_ = arr_val_arrayMap57
			arr_go_arrayMap57 := arr_val_arrayMap57
			_ = arr_go_arrayMap57
			res_go_arrayMap57 := make([]string, len(arr_go_arrayMap57))
			for i_arrayMap57, v_arrayMap57 := range arr_go_arrayMap57 {
				res_go_arrayMap57[i_arrayMap57] = Call_Main_describe(v_arrayMap57)
			}
			return res_go_arrayMap57
		}()
		arrayIntrinsic_arg_133 := Get_Main_describe()
		_ = arrayIntrinsic_arg_133
		arrayIntrinsic_arg_134 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_2, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})})}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((&Constructor_Main_Item{1, GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}}, (*Constructor_Data_List_Types_Cons[int64])(nil)}))})
		_ = arrayIntrinsic_arg_134
		__local_var_58_132 := func() []string {
			arr_val_arrayMap58 := arrayIntrinsic_arg_134
			_ = arr_val_arrayMap58
			arr_go_arrayMap58 := gopurs_runtime.ArrayValues(arr_val_arrayMap58)
			_ = arr_go_arrayMap58
			res_go_arrayMap58 := make([]string, len(arr_go_arrayMap58))
			for i_arrayMap58, v_arrayMap58 := range arr_go_arrayMap58 {
				res_go_arrayMap58[i_arrayMap58] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap58))
			}
			return res_go_arrayMap58
		}()
		arrayEq_arg_136 := __local_var_58_132
		_ = arrayEq_arg_136
		arrayEq_arg_137 := __local_var_57_129
		_ = arrayEq_arg_137
		result_59_135 := func() bool {
			arrayEq_leftValue := arrayEq_arg_136
			arrayEq_rightValue := arrayEq_arg_137
			arrayEq_left_138 := arrayEq_leftValue
			_ = arrayEq_left_138
			arrayEq_right_138 := arrayEq_rightValue
			_ = arrayEq_right_138
			return slices.Equal(arrayEq_left_138, arrayEq_right_138)
			return true
		}()
		_ = result_59_135
		message_60_138 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_57_129)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_58_132)).StrVal())
		__local_var_61_139 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_138))
		_ = __local_var_61_139
		var __t142 gopurs_runtime.Value
		if (result_59_135) != (true) {
			__t142 = gopurs_runtime.Apply(__local_var_61_139, gopurs_runtime.Value{})
		} else {
			__t142 = Get_Data_Unit_unit()
		}
		_dollar___unused_62_141 := __t142
		_ = _dollar___unused_62_141
		__ffi_effect_arg_144 := message_60_138
		__ffi_effect_arg_145 := result_59_135
		_dollar___unused_62_140 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_144, __ffi_effect_arg_145)
		_ = _dollar___unused_62_140
		__local_var_63_146 := []string{"empty"}
		arrayIntrinsic_arg_148 := Get_Main_describe()
		_ = arrayIntrinsic_arg_148
		arrayIntrinsic_arg_149 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((*Constructor_Main_Item)(nil))})
		_ = arrayIntrinsic_arg_149
		__local_var_64_147 := func() []string {
			arr_val_arrayMap64 := arrayIntrinsic_arg_149
			_ = arr_val_arrayMap64
			arr_go_arrayMap64 := gopurs_runtime.ArrayValues(arr_val_arrayMap64)
			_ = arr_go_arrayMap64
			res_go_arrayMap64 := make([]string, len(arr_go_arrayMap64))
			for i_arrayMap64, v_arrayMap64 := range arr_go_arrayMap64 {
				res_go_arrayMap64[i_arrayMap64] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap64))
			}
			return res_go_arrayMap64
		}()
		arrayEq_arg_151 := __local_var_64_147
		_ = arrayEq_arg_151
		arrayEq_arg_152 := __local_var_63_146
		_ = arrayEq_arg_152
		result_65_150 := func() bool {
			arrayEq_leftValue := arrayEq_arg_151
			arrayEq_rightValue := arrayEq_arg_152
			arrayEq_left_153 := arrayEq_leftValue
			_ = arrayEq_left_153
			arrayEq_right_153 := arrayEq_rightValue
			_ = arrayEq_right_153
			return slices.Equal(arrayEq_left_153, arrayEq_right_153)
			return true
		}()
		_ = result_65_150
		message_66_153 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_63_146)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_64_147)).StrVal())
		__local_var_67_154 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_153))
		_ = __local_var_67_154
		var __t157 gopurs_runtime.Value
		if (result_65_150) != (true) {
			__t157 = gopurs_runtime.Apply(__local_var_67_154, gopurs_runtime.Value{})
		} else {
			__t157 = Get_Data_Unit_unit()
		}
		_dollar___unused_68_156 := __t157
		_ = _dollar___unused_68_156
		__ffi_effect_arg_159 := message_66_153
		__ffi_effect_arg_160 := result_65_150
		_dollar___unused_68_155 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_159, __ffi_effect_arg_160)
		_ = _dollar___unused_68_155
		__ffi_effect_arg_162 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(int64(2)))
		__ffi_effect_arg_163 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_162, __ffi_effect_arg_163)
		partialRef_70_164 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints")))
		refRd_st_166 := gopurs_runtime.AsEffectRef(partialRef_70_164)
		refRd_st_166.Mu.Lock()
		refRd_val_166 := refRd_st_166.Val
		refRd_st_166.Mu.Unlock()
		partial_71_165 := refRd_val_166
		__local_var_72_167 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}
		__local_var_73_168 := gopurs_runtime.Apply(partial_71_165, gopurs_runtime.Int(int64(5)))
		arrayEq_arg_170 := __local_var_73_168
		_ = arrayEq_arg_170
		arrayEq_arg_171 := __local_var_72_167
		_ = arrayEq_arg_171
		result_74_169 := func() bool {
			arrayEq_leftValue := arrayEq_arg_170
			arrayEq_rightValue := arrayEq_arg_171
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_74_169
		message_75_172 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_72_167)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_73_168).StrVal())
		__local_var_76_173 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_75_172))
		_ = __local_var_76_173
		var __t176 gopurs_runtime.Value
		if (result_74_169) != (true) {
			__t176 = gopurs_runtime.Apply(__local_var_76_173, gopurs_runtime.Value{})
		} else {
			__t176 = Get_Data_Unit_unit()
		}
		_dollar___unused_77_175 := __t176
		_ = _dollar___unused_77_175
		__ffi_effect_arg_178 := message_75_172
		__ffi_effect_arg_179 := result_74_169
		_dollar___unused_77_174 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_178, __ffi_effect_arg_179)
		_ = _dollar___unused_77_174
		__local_var_78_180 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(9)}
		__local_var_79_181 := gopurs_runtime.Apply(partial_71_165, gopurs_runtime.Int(int64(9)))
		arrayEq_arg_183 := __local_var_79_181
		_ = arrayEq_arg_183
		arrayEq_arg_184 := __local_var_78_180
		_ = arrayEq_arg_184
		result_80_182 := func() bool {
			arrayEq_leftValue := arrayEq_arg_183
			arrayEq_rightValue := arrayEq_arg_184
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_80_182
		message_81_185 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_78_180)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_79_181).StrVal())
		__local_var_82_186 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_81_185))
		_ = __local_var_82_186
		var __t189 gopurs_runtime.Value
		if (result_80_182) != (true) {
			__t189 = gopurs_runtime.Apply(__local_var_82_186, gopurs_runtime.Value{})
		} else {
			__t189 = Get_Data_Unit_unit()
		}
		_dollar___unused_83_188 := __t189
		_ = _dollar___unused_83_188
		__ffi_effect_arg_191 := message_81_185
		__ffi_effect_arg_192 := result_80_182
		_dollar___unused_83_187 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_191, __ffi_effect_arg_192)
		_ = _dollar___unused_83_187
		aliasRef_84_193 := gopurs_runtime.NewEffectRef(Get_Data_Array_snoc())
		refRd_st_195 := gopurs_runtime.AsEffectRef(aliasRef_84_193)
		refRd_st_195.Mu.Lock()
		refRd_val_195 := refRd_st_195.Val
		refRd_st_195.Mu.Unlock()
		alias_85_194 := refRd_val_195
		__local_var_86_196 := []string{"", "λ😀", "alias"}
		__local_var_87_197 := Call_Main_applyAppend__3199238329(alias_85_194, gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(input_2_2, "strings")), "alias")
		arrayEq_arg_199 := __local_var_87_197
		_ = arrayEq_arg_199
		arrayEq_arg_200 := __local_var_86_196
		_ = arrayEq_arg_200
		result_88_198 := func() bool {
			arrayEq_leftValue := arrayEq_arg_199
			arrayEq_rightValue := arrayEq_arg_200
			arrayEq_left_201 := arrayEq_leftValue
			_ = arrayEq_left_201
			arrayEq_right_201 := arrayEq_rightValue
			_ = arrayEq_right_201
			return slices.Equal(arrayEq_left_201, arrayEq_right_201)
			return true
		}()
		_ = result_88_198
		message_89_201 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_86_196)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_87_197)).StrVal())
		__local_var_90_202 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_89_201))
		_ = __local_var_90_202
		var __t205 gopurs_runtime.Value
		if (result_88_198) != (true) {
			__t205 = gopurs_runtime.Apply(__local_var_90_202, gopurs_runtime.Value{})
		} else {
			__t205 = Get_Data_Unit_unit()
		}
		_dollar___unused_91_204 := __t205
		_ = _dollar___unused_91_204
		__ffi_effect_arg_207 := message_89_201
		__ffi_effect_arg_208 := result_88_198
		_dollar___unused_91_203 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_207, __ffi_effect_arg_208)
		_ = _dollar___unused_91_203
		__local_var_92_209 := []string{"only"}
		__local_var_93_210 := Call_Main_applyAppend__3199238329(alias_85_194, []string{}, "only")
		arrayEq_arg_212 := __local_var_93_210
		_ = arrayEq_arg_212
		arrayEq_arg_213 := __local_var_92_209
		_ = arrayEq_arg_213
		result_94_211 := func() bool {
			arrayEq_leftValue := arrayEq_arg_212
			arrayEq_rightValue := arrayEq_arg_213
			arrayEq_left_214 := arrayEq_leftValue
			_ = arrayEq_left_214
			arrayEq_right_214 := arrayEq_rightValue
			_ = arrayEq_right_214
			return slices.Equal(arrayEq_left_214, arrayEq_right_214)
			return true
		}()
		_ = result_94_211
		message_95_214 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_92_209)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_93_210)).StrVal())
		__local_var_96_215 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_95_214))
		_ = __local_var_96_215
		var __t218 gopurs_runtime.Value
		if (result_94_211) != (true) {
			__t218 = gopurs_runtime.Apply(__local_var_96_215, gopurs_runtime.Value{})
		} else {
			__t218 = Get_Data_Unit_unit()
		}
		_dollar___unused_97_217 := __t218
		_ = _dollar___unused_97_217
		__ffi_effect_arg_220 := message_95_214
		__ffi_effect_arg_221 := result_94_211
		_dollar___unused_97_216 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_220, __ffi_effect_arg_221)
		_ = _dollar___unused_97_216
		firstRef_98_222 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_2, "ints"), gopurs_runtime.Int(int64(5))))
		refRd_st_224 := gopurs_runtime.AsEffectRef(firstRef_98_222)
		refRd_st_224.Mu.Lock()
		refRd_val_224 := refRd_st_224.Val
		refRd_st_224.Mu.Unlock()
		first_99_223 := refRd_val_224
		__local_var_100_225 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(6)}
		__local_var_101_226 := gopurs_runtime.Apply2(Get_Main_appendInt(), first_99_223, gopurs_runtime.Int(int64(6)))
		arrayEq_arg_228 := __local_var_101_226
		_ = arrayEq_arg_228
		arrayEq_arg_229 := __local_var_100_225
		_ = arrayEq_arg_229
		result_102_227 := func() bool {
			arrayEq_leftValue := arrayEq_arg_228
			arrayEq_rightValue := arrayEq_arg_229
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_102_227
		message_103_230 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_100_225)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_101_226).StrVal())
		__local_var_104_231 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_103_230))
		_ = __local_var_104_231
		var __t234 gopurs_runtime.Value
		if (result_102_227) != (true) {
			__t234 = gopurs_runtime.Apply(__local_var_104_231, gopurs_runtime.Value{})
		} else {
			__t234 = Get_Data_Unit_unit()
		}
		_dollar___unused_105_233 := __t234
		_ = _dollar___unused_105_233
		__ffi_effect_arg_236 := message_103_230
		__ffi_effect_arg_237 := result_102_227
		_dollar___unused_105_232 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_236, __ffi_effect_arg_237)
		_ = _dollar___unused_105_232
		__local_var_106_238 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(8)}
		__local_var_107_239 := gopurs_runtime.Apply2(Get_Main_appendInt(), first_99_223, gopurs_runtime.Int(int64(8)))
		arrayEq_arg_241 := __local_var_107_239
		_ = arrayEq_arg_241
		arrayEq_arg_242 := __local_var_106_238
		_ = arrayEq_arg_242
		result_108_240 := func() bool {
			arrayEq_leftValue := arrayEq_arg_241
			arrayEq_rightValue := arrayEq_arg_242
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_108_240
		message_109_243 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_106_238)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_107_239).StrVal())
		__local_var_110_244 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_109_243))
		_ = __local_var_110_244
		var __t247 gopurs_runtime.Value
		if (result_108_240) != (true) {
			__t247 = gopurs_runtime.Apply(__local_var_110_244, gopurs_runtime.Value{})
		} else {
			__t247 = Get_Data_Unit_unit()
		}
		_dollar___unused_111_246 := __t247
		_ = _dollar___unused_111_246
		__ffi_effect_arg_249 := message_109_243
		__ffi_effect_arg_250 := result_108_240
		_dollar___unused_111_245 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_249, __ffi_effect_arg_250)
		_ = _dollar___unused_111_245
		__local_var_112_251 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}
		arrayEq_arg_253 := first_99_223
		_ = arrayEq_arg_253
		arrayEq_arg_254 := __local_var_112_251
		_ = arrayEq_arg_254
		result_113_252 := func() bool {
			arrayEq_leftValue := arrayEq_arg_253
			arrayEq_rightValue := arrayEq_arg_254
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_113_252
		message_114_255 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_112_251)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), first_99_223).StrVal())
		__local_var_115_256 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_114_255))
		_ = __local_var_115_256
		var __t259 gopurs_runtime.Value
		if (result_113_252) != (true) {
			__t259 = gopurs_runtime.Apply(__local_var_115_256, gopurs_runtime.Value{})
		} else {
			__t259 = Get_Data_Unit_unit()
		}
		_dollar___unused_116_258 := __t259
		_ = _dollar___unused_116_258
		__ffi_effect_arg_261 := message_114_255
		__ffi_effect_arg_262 := result_113_252
		_dollar___unused_116_257 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_261, __ffi_effect_arg_262)
		_ = _dollar___unused_116_257
		refRd_st_264 := gopurs_runtime.AsEffectRef(inputsRef_1_0)
		refRd_st_264.Mu.Lock()
		refRd_val_264 := refRd_st_264.Val
		refRd_st_264.Mu.Unlock()
		preserved_117_263 := refRd_val_264
		__local_var_118_265 := []int64{int64(-2147483648), int64(0), int64(2147483647)}
		arrayEq_arg_267 := gopurs_runtime.RecordGet(preserved_117_263, "ints")
		_ = arrayEq_arg_267
		arrayEq_arg_268 := __local_var_118_265
		_ = arrayEq_arg_268
		result_119_266 := func() bool {
			arrayEq_leftValue := arrayEq_arg_267
			arrayEq_rightValue := arrayEq_arg_268
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_119_266
		message_120_269 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_118_265)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.RecordGet(preserved_117_263, "ints")).StrVal())
		__local_var_121_270 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_120_269))
		_ = __local_var_121_270
		var __t273 gopurs_runtime.Value
		if (result_119_266) != (true) {
			__t273 = gopurs_runtime.Apply(__local_var_121_270, gopurs_runtime.Value{})
		} else {
			__t273 = Get_Data_Unit_unit()
		}
		_dollar___unused_122_272 := __t273
		_ = _dollar___unused_122_272
		__ffi_effect_arg_275 := message_120_269
		__ffi_effect_arg_276 := result_119_266
		_dollar___unused_122_271 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_275, __ffi_effect_arg_276)
		_ = _dollar___unused_122_271
		__local_var_123_277 := [][]int64{[]int64{}, []int64{int64(1), int64(2)}}
		_ = __local_var_123_277
		result_124_278 := (gopurs_runtime.Apply2(Rebox_Main_3790796878_228085653(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray5())).V0, gopurs_runtime.RecordGet(preserved_117_263, "arrays"), func() gopurs_runtime.Value {
			arr := __local_var_123_277
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).IntVal) != (0)
		_ = result_124_278
		message_125_279 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
			arr := __local_var_123_277
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), gopurs_runtime.RecordGet(preserved_117_263, "arrays")).StrVal())
		__local_var_126_280 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_125_279))
		_ = __local_var_126_280
		var __t283 gopurs_runtime.Value
		if (result_124_278) != (true) {
			__t283 = gopurs_runtime.Apply(__local_var_126_280, gopurs_runtime.Value{})
		} else {
			__t283 = Get_Data_Unit_unit()
		}
		_dollar___unused_127_282 := __t283
		_ = _dollar___unused_127_282
		__ffi_effect_arg_285 := message_125_279
		__ffi_effect_arg_286 := result_124_278
		_dollar___unused_127_281 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_285, __ffi_effect_arg_286)
		_ = _dollar___unused_127_281
		__local_var_128_287 := []string{"", "λ😀"}
		arrayEq_arg_289 := gopurs_runtime.RecordGet(preserved_117_263, "strings")
		_ = arrayEq_arg_289
		arrayEq_arg_290 := __local_var_128_287
		_ = arrayEq_arg_290
		result_129_288 := func() bool {
			arrayEq_leftValue := arrayEq_arg_289
			arrayEq_rightValue := arrayEq_arg_290
			arrayEq_left_291 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
			_ = arrayEq_left_291
			arrayEq_right_291 := arrayEq_rightValue
			_ = arrayEq_right_291
			if (len(arrayEq_left_291)) != (len(arrayEq_right_291)) {
				return false
			}
			for arrayEq_index_291 := range arrayEq_left_291 {
				if ((arrayEq_left_291)[arrayEq_index_291].StrVal()) != ((arrayEq_right_291)[arrayEq_index_291]) {
					return false
				}
			}
			return true
		}()
		_ = result_129_288
		message_130_291 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_128_287)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.RecordGet(preserved_117_263, "strings")).StrVal())
		__local_var_131_292 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_130_291))
		_ = __local_var_131_292
		var __t295 gopurs_runtime.Value
		if (result_129_288) != (true) {
			__t295 = gopurs_runtime.Apply(__local_var_131_292, gopurs_runtime.Value{})
		} else {
			__t295 = Get_Data_Unit_unit()
		}
		_dollar___unused_132_294 := __t295
		_ = _dollar___unused_132_294
		__ffi_effect_arg_297 := message_130_291
		__ffi_effect_arg_298 := result_129_288
		_dollar___unused_132_293 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_297, __ffi_effect_arg_298)
		_ = _dollar___unused_132_293
		shared_133_299 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		_ = shared_133_299
		other_134_300 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(20)))
		cellsRef_135_301 := gopurs_runtime.NewEffectRef(gopurs_runtime.BoxTypedSlice([]struct {
			P_cell  gopurs_runtime.Value
			P_label string
		}{struct {
			P_cell  gopurs_runtime.Value
			P_label string
		}{shared_133_299, "shared"}}, BoxRec_Main_3141075777))
		refRd_st_303 := gopurs_runtime.AsEffectRef(cellsRef_135_301)
		refRd_st_303.Mu.Lock()
		refRd_val_303 := refRd_st_303.Val
		refRd_st_303.Mu.Unlock()
		cells_136_302 := refRd_val_303
		result_137_305 := gopurs_runtime.STArrayThaw(cells_136_302)
		_dollar___unused_138_306 := gopurs_runtime.STArrayPushTyped[GRec_Main_3141075777](result_137_305, GRec_Main_3141075777{other_134_300, "other"}, func(_stElem GRec_Main_3141075777) gopurs_runtime.Value {
			return BoxRec_Main_3141075777(_stElem)
		})
		_ = _dollar___unused_138_306
		__local_var_137_304 := gopurs_runtime.STArrayUnsafeFreeze(result_137_305)
		_ = __local_var_137_304
		var __t319 gopurs_runtime.Value
		{
			if (int64(gopurs_runtime.ArrayLength(__local_var_137_304))) == (int64(2)) {
				refWr_st_309 := gopurs_runtime.AsEffectRef(gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(__local_var_137_304, 0), "cell"))
				refWr_st_309.Mu.Lock()
				refWr_st_309.Val = gopurs_runtime.Int(int64(41))
				refWr_st_309.Mu.Unlock()
				__t319 = gopurs_runtime.Apply3(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(42)), gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(__local_var_137_304, 1), "cell"), gopurs_runtime.Value{})
				goto end_branch_319
			}
		}
		{
			__local_var_138_310 := int64(gopurs_runtime.ArrayLength(__local_var_137_304))
			result_139_311 := (__local_var_138_310) == (int64(2))
			_ = result_139_311
			message_140_312 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_138_310))
			__local_var_141_313 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_140_312))
			_ = __local_var_141_313
			var __t315 gopurs_runtime.Value
			if (result_139_311) != (true) {
				__t315 = gopurs_runtime.Apply(__local_var_141_313, gopurs_runtime.Value{})
			} else {
				__t315 = Get_Data_Unit_unit()
			}
			_dollar___unused_142_314 := __t315
			_ = _dollar___unused_142_314
			__ffi_effect_arg_317 := message_140_312
			__ffi_effect_arg_318 := result_139_311
			__t319 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_317, __ffi_effect_arg_318)
		}
	end_branch_319:
		_dollar___unused_138_307 := __t319
		_ = _dollar___unused_138_307
		refRd_st_321 := gopurs_runtime.AsEffectRef(shared_133_299)
		refRd_st_321.Mu.Lock()
		refRd_val_321 := refRd_st_321.Val
		refRd_st_321.Mu.Unlock()
		sharedValue_139_320 := refRd_val_321
		refRd_st_323 := gopurs_runtime.AsEffectRef(other_134_300)
		refRd_st_323.Mu.Lock()
		refRd_val_323 := refRd_st_323.Val
		refRd_st_323.Mu.Unlock()
		otherValue_140_322 := refRd_val_323
		_ = otherValue_140_322
		result_141_324 := (sharedValue_139_320.IntVal) == (int64(41))
		_ = result_141_324
		message_142_325 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(41)), "\x0aActual:   ", Data_Show_ShowIntImpl(sharedValue_139_320.IntVal))
		__local_var_143_326 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_142_325))
		_ = __local_var_143_326
		var __t329 gopurs_runtime.Value
		if (result_141_324) != (true) {
			__t329 = gopurs_runtime.Apply(__local_var_143_326, gopurs_runtime.Value{})
		} else {
			__t329 = Get_Data_Unit_unit()
		}
		_dollar___unused_144_328 := __t329
		_ = _dollar___unused_144_328
		__ffi_effect_arg_331 := message_142_325
		__ffi_effect_arg_332 := result_141_324
		_dollar___unused_144_327 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_331, __ffi_effect_arg_332)
		_ = _dollar___unused_144_327
		result_145_333 := (otherValue_140_322.IntVal) == (int64(42))
		_ = result_145_333
		message_146_334 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(42)), "\x0aActual:   ", Data_Show_ShowIntImpl(otherValue_140_322.IntVal))
		__local_var_147_335 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_146_334))
		_ = __local_var_147_335
		var __t338 gopurs_runtime.Value
		if (result_145_333) != (true) {
			__t338 = gopurs_runtime.Apply(__local_var_147_335, gopurs_runtime.Value{})
		} else {
			__t338 = Get_Data_Unit_unit()
		}
		_dollar___unused_148_337 := __t338
		_ = _dollar___unused_148_337
		__ffi_effect_arg_340 := message_146_334
		__ffi_effect_arg_341 := result_145_333
		_dollar___unused_148_336 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_340, __ffi_effect_arg_341)
		_ = _dollar___unused_148_336
		__local_var_149_342 := int64(gopurs_runtime.ArrayLength(cells_136_302))
		result_150_343 := (__local_var_149_342) == (int64(1))
		_ = result_150_343
		message_151_344 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(1)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_149_342))
		__local_var_152_345 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_151_344))
		_ = __local_var_152_345
		var __t348 gopurs_runtime.Value
		if (result_150_343) != (true) {
			__t348 = gopurs_runtime.Apply(__local_var_152_345, gopurs_runtime.Value{})
		} else {
			__t348 = Get_Data_Unit_unit()
		}
		_dollar___unused_153_347 := __t348
		_ = _dollar___unused_153_347
		__ffi_effect_arg_350 := message_151_344
		__ffi_effect_arg_351 := result_150_343
		_dollar___unused_153_346 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_350, __ffi_effect_arg_351)
		_ = _dollar___unused_153_346
		__ffi_effect_arg_353 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_353)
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

func Call_Main___gopurs_localrec_2(v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_5 bool) bool {
	{
		if (v2_5) != (true) {
			return false
		}
	}
	{
		if v_3 == nil {
			return (v1_4 == nil) && (v2_5)
		}
	}
	{
		return (v_3 != nil) && ((v1_4 != nil) && (Call_Main___gopurs_localrec_2((v_3).V1, (v1_4).V1, (v2_5) && (((v1_4).V0.IntVal) == ((v_3).V0.IntVal)))))
	}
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

func Write_Main_describe(__wsb *gopurs_runtime.StringBuilder, v_0 *Constructor_Main_Item) {
	if v_0 == nil {
		__wsb.WriteString("empty")
		return
	} else {
		__callback_fn_0 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), "show")
		_ = __callback_fn_0
		__callback_arg_1 := (v_0).V0.P_position
		_ = __callback_arg_1
		var __t3 string
		{
			var __t_tag_2 *Constructor_Data_List_Types_Cons[int64] = (v_0).V1
			_ = __t_tag_2
			if __t_tag_2 == nil {
				__t3 = gopurs_runtime.ConcatString(":", "Nil")
				goto end_branch_3
			}
		}
		__t3 = Call_Main___gopurs_cold_branch_4(v_0)
	end_branch_3:
		__wsb.WriteString((v_0).V0.P_label)
		__wsb.WriteByte(byte(58))
		__wsb.WriteString(func(__native_callback func(GRec_Main_3162655302) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_1)
			}
			return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_3162655302(__callback_arg_1))
		}(gopurs_runtime.FunctionData[func(GRec_Main_3162655302) gopurs_runtime.Value](__callback_fn_0)).StrVal())
		__wsb.WriteByte(byte(58))
		__wsb.WriteString(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray((v_0).V0.P_values)).StrVal())
		__wsb.WriteString(__t3)
		return
	}
}

func Call_Main_describe(v_0 *Constructor_Main_Item) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_describe(&__wsb, v_0)
	return __wsb.Finish()
}

func Call_Main_applyAppend(append_0 gopurs_runtime.Value, values_1 []gopurs_runtime.Value, value_2 gopurs_runtime.Value) []gopurs_runtime.Value {
	return gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(append_0, gopurs_runtime.Array(values_1), value_2))
}

func Call_Main_applyAppend__3199238329(append_0 gopurs_runtime.Value, values_1 []string, value_2 string) []string {
	return gopurs_runtime.BorrowStringArray(gopurs_runtime.Apply2(append_0, gopurs_runtime.StringArray(values_1), gopurs_runtime.Str(value_2)))
}

func Call_Main___gopurs_localrec_6(v_44 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_45 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_46 bool) bool {
	{
		if (v2_46) != (true) {
			return false
		}
	}
	{
		if v_44 == nil {
			return (v1_45 == nil) && (v2_46)
		}
	}
	{
		return (v_44 != nil) && ((v1_45 != nil) && (Call_Main___gopurs_localrec_6((v_44).V1, (v1_45).V1, (v2_46) && (((v1_45).V0.IntVal) == ((v_44).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_7(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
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
func Call_Main___gopurs_cold_branch_8(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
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

var cache___gopurs_record_keys_Main_9 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("label", "position", "values")

func Get___gopurs_record_keys_Main_9() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_9
}

var cache___gopurs_record_keys_Main_10 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("column", "line")

func Get___gopurs_record_keys_Main_10() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_10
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

func Rebox_Main_3790796878_228085653(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[][]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[][]int64])(unsafe.Pointer(in))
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
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_3, gopurs_runtime.Str(orig.P_label), BoxRec_Main_3162655302(orig.P_position), gopurs_runtime.IntArray(orig.P_values))
}

func BoxRec_Main_3141075777(orig GRec_Main_3141075777) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_4, orig.P_cell, gopurs_runtime.Str(orig.P_label))
}

func BoxRec_Main_3162655302(orig GRec_Main_3162655302) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_5, gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line))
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

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("show")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("eq")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys3("label", "position", "values")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys2("cell", "label")

var GopursRecordKeys_4d61696e_5 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordShape_4d61696e_0 = gopurs_runtime.InternRecordShape("arrays", "booleans", "entry", "functions", "ints", "lists", "numbers", "strings")
