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
			var __t2 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 1358893437 && v_0.UnsafePtr == nil {
					__t2 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_2
				}
			}
			__t2 = Call_Main___gopurs_cold_branch_0(v_0)
		end_branch_2:
			return __t2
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
			var __t2 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 1358893437 && v_0.UnsafePtr == nil {
					__t2 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_2
				}
			}
			__t2 = Call_Main___gopurs_cold_branch_3(v_0)
		end_branch_2:
			return __t2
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
		__local_var_0_5 := gopurs_runtime.Value{}
		_ = __local_var_0_5
		Semiring0_1_6 := Rebox_Main_2826095630_602713622(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringNumber()))
		__local_var_2_7 := 2.5
		__local_var_3_8 := gopurs_runtime.Float(Semiring0_1_6.V3)
		_ = __local_var_3_8
		__local_var_4_9 := __local_var_2_7
		_ = __local_var_4_9
		__local_var_5_10 := -2.5
		_ = __local_var_5_10
		inputsRef_0_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_462672526(GRec_Main_462672526{[][]int64{[]int64{}, []int64{int64(1), int64(2)}}, []bool{true, false}, GRec_Main_1861316532{"kept", GRec_Main_3162655302{int64(7), int64(11)}, []int64{int64(13), int64(17)}}, gopurs_runtime.ArrayValues(gopurs_runtime.Array2(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_1_1 := int64(1)
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(n_0.IntVal, __local_var_1_1))
		}), func(n_0 int64) int64 {
			__local_var_1_2 := int64(1)
			return gopurs_runtime.IntAdd(n_0, __local_var_1_2)
		}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_1_3 := int64(2)
			return gopurs_runtime.Int(gopurs_runtime.IntMul(n_0.IntVal, __local_var_1_3))
		}), func(n_0 int64) int64 {
			__local_var_1_4 := int64(2)
			return gopurs_runtime.IntMul(n_0, __local_var_1_4)
		}))), []int64{int64(-2147483648), int64(0), int64(2147483647)}, []*Constructor_Data_List_Types_Cons[int64]{(*Constructor_Data_List_Types_Cons[int64])(nil), (&Constructor_Data_List_Types_Cons[int64]{1, int64(3), (&Constructor_Data_List_Types_Cons[int64]{1, int64(5), (*Constructor_Data_List_Types_Cons[int64])(nil)})})}, []float64{1.25, __local_var_5_10}, []string{"", "λ😀"}}))
		refRd_st_12 := gopurs_runtime.AsEffectRef(inputsRef_0_0)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		input_2_11 := refRd_val_12
		__local_var_3_14 := gopurs_runtime.Value{}
		_ = __local_var_3_14
		Semiring0_4_15 := Rebox_Main_2826095630_348932501(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))
		__local_var_5_16 := int64(7)
		__local_var_6_17 := gopurs_runtime.Int(Semiring0_4_15.V3)
		_ = __local_var_6_17
		__local_var_7_18 := __local_var_5_16
		_ = __local_var_7_18
		__local_var_8_19 := int64(-7)
		_ = __local_var_8_19
		__local_var_3_13 := []int64{int64(-2147483648), int64(0), int64(2147483647), __local_var_8_19}
		__local_var_4_21 := gopurs_runtime.Value{}
		_ = __local_var_4_21
		Semiring0_5_22 := Rebox_Main_2826095630_348932501(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringInt()))
		__local_var_6_23 := int64(7)
		__local_var_7_24 := gopurs_runtime.Int(Semiring0_5_22.V3)
		_ = __local_var_7_24
		__local_var_8_25 := __local_var_6_23
		_ = __local_var_8_25
		__local_var_9_26 := int64(-7)
		__local_var_4_20 := gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_11, "ints"), gopurs_runtime.Int(__local_var_9_26))
		arrayEq_arg_28 := __local_var_4_20
		_ = arrayEq_arg_28
		arrayEq_arg_29 := __local_var_3_13
		_ = arrayEq_arg_29
		result_5_27 := func() bool {
			arrayEq_leftValue := arrayEq_arg_28
			arrayEq_rightValue := arrayEq_arg_29
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = result_5_27
		message_6_30 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_3_13)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_4_20).StrVal())
		__local_var_7_31 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_30))
		_ = __local_var_7_31
		var __t33 gopurs_runtime.Value
		if (result_5_27) != (true) {
			__t33 = __local_var_7_31
		} else {
			__t33 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return Get_Data_Unit_unit()
			})
		}
		__local_var_8_32 := __t33
		__local_var_9_34 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			_dollar___unused_9_35 := gopurs_runtime.Apply(__local_var_8_32, gopurs_runtime.Value{})
			_ = _dollar___unused_9_35
			return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_6_30), gopurs_runtime.Bool(result_5_27), gopurs_runtime.Value{})
		}
		__local_var_10_36 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			_dollar___unused_10_37 := __local_var_9_34(gopurs_runtime.Value{})
			_ = _dollar___unused_10_37
			__local_var_11_38 := []int64{int64(42)}
			__local_var_12_39 := gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.IntArray([]int64{}), gopurs_runtime.Int(int64(42)))
			arrayEq_arg_41 := __local_var_12_39
			_ = arrayEq_arg_41
			arrayEq_arg_42 := __local_var_11_38
			_ = arrayEq_arg_42
			result_13_40 := func() bool {
				arrayEq_leftValue := arrayEq_arg_41
				arrayEq_rightValue := arrayEq_arg_42
				return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
				return true
			}()
			_ = result_13_40
			message_14_43 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_11_38)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_12_39).StrVal())
			__local_var_15_44 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_43))
			_ = __local_var_15_44
			var __t46 gopurs_runtime.Value
			if (result_13_40) != (true) {
				__t46 = __local_var_15_44
			} else {
				__t46 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					return Get_Data_Unit_unit()
				})
			}
			__local_var_16_45 := __t46
			__local_var_17_47 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_dollar___unused_17_48 := gopurs_runtime.Apply(__local_var_16_45, gopurs_runtime.Value{})
				_ = _dollar___unused_17_48
				return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_14_43), gopurs_runtime.Bool(result_13_40), gopurs_runtime.Value{})
			}
			__local_var_18_49 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				_dollar___unused_18_50 := __local_var_17_47(gopurs_runtime.Value{})
				_ = _dollar___unused_18_50
				__local_var_19_52 := gopurs_runtime.Value{}
				_ = __local_var_19_52
				Semiring0_20_53 := Rebox_Main_2826095630_602713622(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](Get_Data_Semiring_semiringNumber()))
				__local_var_21_54 := 2.5
				__local_var_22_55 := gopurs_runtime.Float(Semiring0_20_53.V3)
				_ = __local_var_22_55
				__local_var_23_56 := __local_var_21_54
				_ = __local_var_23_56
				__local_var_24_57 := -2.5
				_ = __local_var_24_57
				__local_var_19_51 := []float64{1.25, __local_var_24_57, 3.75}
				__local_var_20_58 := Call_Data_Array_snoc__2031673812(gopurs_runtime.BorrowFloatArray(gopurs_runtime.RecordGet(input_2_11, "numbers")), 3.75)
				arrayEq_arg_60 := __local_var_20_58
				_ = arrayEq_arg_60
				arrayEq_arg_61 := __local_var_19_51
				_ = arrayEq_arg_61
				result_21_59 := func() bool {
					arrayEq_leftValue := arrayEq_arg_60
					arrayEq_rightValue := arrayEq_arg_61
					arrayEq_left_62 := arrayEq_leftValue
					_ = arrayEq_left_62
					arrayEq_right_62 := arrayEq_rightValue
					_ = arrayEq_right_62
					return slices.Equal(arrayEq_left_62, arrayEq_right_62)
					return true
				}()
				_ = result_21_59
				message_22_62 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray(__local_var_19_51)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray(__local_var_20_58)).StrVal())
				__local_var_23_63 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_22_62))
				_ = __local_var_23_63
				var __t65 gopurs_runtime.Value
				if (result_21_59) != (true) {
					__t65 = __local_var_23_63
				} else {
					__t65 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						return Get_Data_Unit_unit()
					})
				}
				__local_var_24_64 := __t65
				__local_var_25_66 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_dollar___unused_25_67 := gopurs_runtime.Apply(__local_var_24_64, gopurs_runtime.Value{})
					_ = _dollar___unused_25_67
					return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_22_62), gopurs_runtime.Bool(result_21_59), gopurs_runtime.Value{})
				}
				__local_var_26_68 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					_dollar___unused_26_69 := __local_var_25_66(gopurs_runtime.Value{})
					_ = _dollar___unused_26_69
					__local_var_27_70 := []string{"", "λ😀", "last"}
					__local_var_28_71 := Call_Data_Array_snoc__2342910242(gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(input_2_11, "strings")), "last")
					arrayEq_arg_73 := __local_var_28_71
					_ = arrayEq_arg_73
					arrayEq_arg_74 := __local_var_27_70
					_ = arrayEq_arg_74
					result_29_72 := func() bool {
						arrayEq_leftValue := arrayEq_arg_73
						arrayEq_rightValue := arrayEq_arg_74
						arrayEq_left_75 := arrayEq_leftValue
						_ = arrayEq_left_75
						arrayEq_right_75 := arrayEq_rightValue
						_ = arrayEq_right_75
						return slices.Equal(arrayEq_left_75, arrayEq_right_75)
						return true
					}()
					_ = result_29_72
					message_30_75 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_27_70)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_28_71)).StrVal())
					__local_var_31_76 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_75))
					_ = __local_var_31_76
					var __t78 gopurs_runtime.Value
					if (result_29_72) != (true) {
						__t78 = __local_var_31_76
					} else {
						__t78 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							return Get_Data_Unit_unit()
						})
					}
					__local_var_32_77 := __t78
					__local_var_33_79 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_dollar___unused_33_80 := gopurs_runtime.Apply(__local_var_32_77, gopurs_runtime.Value{})
						_ = _dollar___unused_33_80
						return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_30_75), gopurs_runtime.Bool(result_29_72), gopurs_runtime.Value{})
					}
					__local_var_34_81 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						_dollar___unused_34_82 := __local_var_33_79(gopurs_runtime.Value{})
						_ = _dollar___unused_34_82
						__local_var_35_83 := []bool{true, false, true}
						__local_var_36_84 := Call_Data_Array_snoc__1829638003(func() []bool {
							arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_11, "booleans"))
							unboxed := make([]bool, len(arr))
							for i, v := range arr {
								unboxed[i] = (v.IntVal) != (0)
							}
							return unboxed
						}(), true)
						arrayEq_arg_86 := __local_var_36_84
						_ = arrayEq_arg_86
						arrayEq_arg_87 := __local_var_35_83
						_ = arrayEq_arg_87
						result_37_85 := func() bool {
							arrayEq_leftValue := arrayEq_arg_86
							arrayEq_rightValue := arrayEq_arg_87
							arrayEq_left_88 := arrayEq_leftValue
							_ = arrayEq_left_88
							arrayEq_right_88 := arrayEq_rightValue
							_ = arrayEq_right_88
							return slices.Equal(arrayEq_left_88, arrayEq_right_88)
							return true
						}()
						_ = result_37_85
						message_38_88 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_38 gopurs_runtime.Value) gopurs_runtime.Value {
							var __t89 gopurs_runtime.Value
							{
								if (v_38.IntVal) != (0) {
									__t89 = gopurs_runtime.StrWithCodeUnits("true", 4)
									goto end_branch_89
								}
							}
							{
								__t89 = gopurs_runtime.StrWithCodeUnits("false", 5)
							}
						end_branch_89:
							return __t89
						}), func() gopurs_runtime.Value {
							arr := __local_var_35_83
							boxed := make([]gopurs_runtime.Value, len(arr))
							for i, v := range arr {
								boxed[i] = gopurs_runtime.Bool(v)
							}
							return gopurs_runtime.Array(boxed)
						}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_38 gopurs_runtime.Value) gopurs_runtime.Value {
							var __t90 gopurs_runtime.Value
							{
								if (v_38.IntVal) != (0) {
									__t90 = gopurs_runtime.StrWithCodeUnits("true", 4)
									goto end_branch_90
								}
							}
							{
								__t90 = gopurs_runtime.StrWithCodeUnits("false", 5)
							}
						end_branch_90:
							return __t90
						}), func() gopurs_runtime.Value {
							arr := __local_var_36_84
							boxed := make([]gopurs_runtime.Value, len(arr))
							for i, v := range arr {
								boxed[i] = gopurs_runtime.Bool(v)
							}
							return gopurs_runtime.Array(boxed)
						}()).StrVal())
						__local_var_39_91 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_88))
						_ = __local_var_39_91
						var __t93 gopurs_runtime.Value
						if (result_37_85) != (true) {
							__t93 = __local_var_39_91
						} else {
							__t93 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								return Get_Data_Unit_unit()
							})
						}
						__local_var_40_92 := __t93
						__local_var_41_94 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							_dollar___unused_41_95 := gopurs_runtime.Apply(__local_var_40_92, gopurs_runtime.Value{})
							_ = _dollar___unused_41_95
							return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_38_88), gopurs_runtime.Bool(result_37_85), gopurs_runtime.Value{})
						})
						__local_var_42_96 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							_dollar___unused_42_97 := gopurs_runtime.Apply(__local_var_41_94, gopurs_runtime.Value{})
							_ = _dollar___unused_42_97
							__local_var_43_98 := [][]int64{[]int64{}, []int64{int64(1), int64(2)}, []int64{int64(3)}}
							_ = __local_var_43_98
							__local_var_44_99 := Call_Data_Array_snoc__3649272514(func() [][]int64 {
								arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(input_2_11, "arrays"))
								unboxed := make([][]int64, len(arr))
								for i, v := range arr {
									unboxed[i] = gopurs_runtime.BorrowIntArray(v)
								}
								return unboxed
							}(), []int64{int64(3)})
							_ = __local_var_44_99
							result_45_100 := (gopurs_runtime.Apply2(Rebox_Main_3790796878_228085653(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray5())).V0, func() gopurs_runtime.Value {
								arr := __local_var_44_99
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.IntArray(v)
								}
								return gopurs_runtime.Array(boxed)
							}(), func() gopurs_runtime.Value {
								arr := __local_var_43_98
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.IntArray(v)
								}
								return gopurs_runtime.Array(boxed)
							}()).IntVal) != (0)
							_ = result_45_100
							message_46_101 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
								arr := __local_var_43_98
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.IntArray(v)
								}
								return gopurs_runtime.Array(boxed)
							}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
								arr := __local_var_44_99
								boxed := make([]gopurs_runtime.Value, len(arr))
								for i, v := range arr {
									boxed[i] = gopurs_runtime.IntArray(v)
								}
								return gopurs_runtime.Array(boxed)
							}()).StrVal())
							__local_var_47_102 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_46_101))
							_ = __local_var_47_102
							var __t104 gopurs_runtime.Value
							if (result_45_100) != (true) {
								__t104 = __local_var_47_102
							} else {
								__t104 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									return Get_Data_Unit_unit()
								})
							}
							__local_var_48_103 := __t104
							__local_var_49_105 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_dollar___unused_49_106 := gopurs_runtime.Apply(__local_var_48_103, gopurs_runtime.Value{})
								_ = _dollar___unused_49_106
								return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_46_101), gopurs_runtime.Bool(result_45_100), gopurs_runtime.Value{})
							})
							__local_var_50_107 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
								_dollar___unused_50_108 := gopurs_runtime.Apply(__local_var_49_105, gopurs_runtime.Value{})
								_ = _dollar___unused_50_108
								__local_var_51_109 := []*Constructor_Data_List_Types_Cons[int64]{(*Constructor_Data_List_Types_Cons[int64])(nil), (&Constructor_Data_List_Types_Cons[int64]{1, int64(3), (&Constructor_Data_List_Types_Cons[int64]{1, int64(5), (*Constructor_Data_List_Types_Cons[int64])(nil)})}), (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (*Constructor_Data_List_Types_Cons[int64])(nil)})}
								__local_var_52_110 := Call_Data_Array_snoc__2640853809(gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.RecordGet(input_2_11, "lists"), Rebox_Main_849153993_3704040722), (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (*Constructor_Data_List_Types_Cons[int64])(nil)}))
								result_53_111 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(xs_53 gopurs_runtime.Value, ys_54 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Bool(Call_Main___gopurs_localrec_6(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_53), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_54), true))
								}))), "eq"), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_52_110, 1358893437, Rebox_Main_3704040722_849153993), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_51_109, 1358893437, Rebox_Main_3704040722_849153993)).IntVal) != (0)
								_ = result_53_111
								message_54_114 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_54 gopurs_runtime.Value) gopurs_runtime.Value {
									var __t117 gopurs_runtime.Value
									{
										if v_54.Type == 9 && v_54.IntVal == 1358893437 && v_54.UnsafePtr == nil {
											__t117 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
											goto end_branch_117
										}
									}
									__t117 = Call_Main___gopurs_cold_branch_7(v_54)
								end_branch_117:
									return __t117
								}), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_51_109, 1358893437, Rebox_Main_3704040722_849153993)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Func(func(v_54 gopurs_runtime.Value) gopurs_runtime.Value {
									var __t120 gopurs_runtime.Value
									{
										if v_54.Type == 9 && v_54.IntVal == 1358893437 && v_54.UnsafePtr == nil {
											__t120 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
											goto end_branch_120
										}
									}
									__t120 = Call_Main___gopurs_cold_branch_8(v_54)
								end_branch_120:
									return __t120
								}), gopurs_runtime.BoxReboxedStructPtrSlice(__local_var_52_110, 1358893437, Rebox_Main_3704040722_849153993)).StrVal())
								__local_var_55_121 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_114))
								_ = __local_var_55_121
								var __t123 gopurs_runtime.Value
								if (result_53_111) != (true) {
									__t123 = __local_var_55_121
								} else {
									__t123 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										return Get_Data_Unit_unit()
									})
								}
								__local_var_56_122 := __t123
								__local_var_57_124 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_dollar___unused_57_125 := gopurs_runtime.Apply(__local_var_56_122, gopurs_runtime.Value{})
									_ = _dollar___unused_57_125
									return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_54_114), gopurs_runtime.Bool(result_53_111), gopurs_runtime.Value{})
								})
								__local_var_58_126 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									_dollar___unused_58_127 := gopurs_runtime.Apply(__local_var_57_124, gopurs_runtime.Value{})
									_ = _dollar___unused_58_127
									__local_var_59_128 := []int64{int64(11), int64(20), int64(7)}
									arrayIntrinsic_arg_130 := func(f_60 gopurs_runtime.Value) int64 {
										return gopurs_runtime.Apply(f_60, gopurs_runtime.Int(int64(10))).IntVal
									}
									_ = arrayIntrinsic_arg_130
									__local_var_60_131 := gopurs_runtime.RecordGet(input_2_11, "functions")
									result_61_132 := gopurs_runtime.STArrayThaw(__local_var_60_131)
									_dollar___unused_62_133 := gopurs_runtime.STArrayPush(result_61_132, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(n_62 gopurs_runtime.Value) gopurs_runtime.Value {
										__local_var_63_134 := int64(3)
										return gopurs_runtime.Int(gopurs_runtime.IntSub(n_62.IntVal, __local_var_63_134))
									}), func(n_62 int64) int64 {
										__local_var_63_135 := int64(3)
										return gopurs_runtime.IntSub(n_62, __local_var_63_135)
									}))
									_ = _dollar___unused_62_133
									arrayIntrinsic_arg_136 := gopurs_runtime.STArrayUnsafeFreeze(result_61_132)
									_ = arrayIntrinsic_arg_136
									__local_var_60_129 := func() []int64 {
										arr_val_arrayMap67 := arrayIntrinsic_arg_136
										_ = arr_val_arrayMap67
										arr_go_arrayMap67 := gopurs_runtime.ArrayValues(arr_val_arrayMap67)
										_ = arr_go_arrayMap67
										res_go_arrayMap67 := make([]int64, len(arr_go_arrayMap67))
										for i_arrayMap67, v_arrayMap67 := range arr_go_arrayMap67 {
											res_go_arrayMap67[i_arrayMap67] = arrayIntrinsic_arg_130(v_arrayMap67)
										}
										return res_go_arrayMap67
									}()
									arrayEq_arg_138 := __local_var_60_129
									_ = arrayEq_arg_138
									arrayEq_arg_139 := __local_var_59_128
									_ = arrayEq_arg_139
									result_61_137 := func() bool {
										arrayEq_leftValue := arrayEq_arg_138
										arrayEq_rightValue := arrayEq_arg_139
										arrayEq_left_140 := arrayEq_leftValue
										_ = arrayEq_left_140
										arrayEq_right_140 := arrayEq_rightValue
										_ = arrayEq_right_140
										return gopurs_runtime.EqualIntArray(arrayEq_left_140, arrayEq_right_140)
										return true
									}()
									_ = result_61_137
									message_62_140 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_59_128)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_60_129)).StrVal())
									__local_var_63_141 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_62_140))
									_ = __local_var_63_141
									var __t143 gopurs_runtime.Value
									if (result_61_137) != (true) {
										__t143 = __local_var_63_141
									} else {
										__t143 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											return Get_Data_Unit_unit()
										})
									}
									__local_var_64_142 := __t143
									__local_var_65_144 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										_dollar___unused_65_145 := gopurs_runtime.Apply(__local_var_64_142, gopurs_runtime.Value{})
										_ = _dollar___unused_65_145
										return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_62_140), gopurs_runtime.Bool(result_61_137), gopurs_runtime.Value{})
									})
									__local_var_66_146 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
										_dollar___unused_66_147 := gopurs_runtime.Apply(__local_var_65_144, gopurs_runtime.Value{})
										_ = _dollar___unused_66_147
										appendedItems_67_148 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_11, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})})}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((&Constructor_Main_Item{1, GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}}, (*Constructor_Data_List_Types_Cons[int64])(nil)}))})
										_ = appendedItems_67_148
										__local_var_68_149 := gopurs_runtime.Array2(gopurs_runtime.RecordGet(input_2_11, "entry"), BoxRec_Main_1861316532(GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}}))
										__local_var_69_150 := Call_Data_Array_snoc__3664849448([]struct {
											P_label    string
											P_position struct {
												P_column int64
												P_line   int64
											}
											P_values []int64
										}{UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_11, "entry"))}, GRec_Main_1861316532{"new", GRec_Main_3162655302{int64(19), int64(23)}, []int64{int64(29)}})
										__local_var_70_152 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray()))
										_ = __local_var_70_152
										result_70_151 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(func() gopurs_runtime.Value {
											orig := struct {
												P_eq gopurs_runtime.Value
											}{gopurs_runtime.Func2(func(ra_71 gopurs_runtime.Value, rb_72 gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_71, "label").StrVal()) == (gopurs_runtime.RecordGet(rb_72, "label").StrVal())) && ((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_71, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_72, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_71, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_72, "position"), "line").IntVal))) && ((gopurs_runtime.Apply2(__local_var_70_152.V0, gopurs_runtime.RecordGet(ra_71, "values"), gopurs_runtime.RecordGet(rb_72, "values")).IntVal) != (0))))
											})}
											_ = orig
											return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, orig.P_eq)
										}()), "eq"), gopurs_runtime.BoxTypedSlice(__local_var_69_150, BoxRec_Main_1861316532), __local_var_68_149).IntVal) != (0)
										_ = result_70_151
										message_71_153 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_labelIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray4()), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_68_149).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_labelIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray4()), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice(__local_var_69_150, BoxRec_Main_1861316532)).StrVal())
										__local_var_72_154 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_71_153))
										_ = __local_var_72_154
										var __t156 gopurs_runtime.Value
										if (result_70_151) != (true) {
											__t156 = __local_var_72_154
										} else {
											__t156 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												return Get_Data_Unit_unit()
											})
										}
										__local_var_73_155 := __t156
										__local_var_74_157 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											_dollar___unused_74_158 := gopurs_runtime.Apply(__local_var_73_155, gopurs_runtime.Value{})
											_ = _dollar___unused_74_158
											return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_71_153), gopurs_runtime.Bool(result_70_151), gopurs_runtime.Value{})
										})
										__local_var_75_159 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
											_dollar___unused_75_160 := gopurs_runtime.Apply(__local_var_74_157, gopurs_runtime.Value{})
											_ = _dollar___unused_75_160
											arrayIntrinsic_arg_162 := Get_Main_describe()
											_ = arrayIntrinsic_arg_162
											arrayIntrinsic_arg_163 := []*Constructor_Main_Item{(*Constructor_Main_Item)(nil), (&Constructor_Main_Item{1, UnboxRec_Main_1861316532(gopurs_runtime.RecordGet(input_2_11, "entry")), (&Constructor_Data_List_Types_Cons[int64]{1, int64(31), (*Constructor_Data_List_Types_Cons[int64])(nil)})}), (&Constructor_Main_Item{1, struct {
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
											_ = arrayIntrinsic_arg_163
											__local_var_76_161 := func() []string {
												arr_val_arrayMap85 := arrayIntrinsic_arg_163
												_ = arr_val_arrayMap85
												arr_go_arrayMap85 := arr_val_arrayMap85
												_ = arr_go_arrayMap85
												res_go_arrayMap85 := make([]string, len(arr_go_arrayMap85))
												for i_arrayMap85, v_arrayMap85 := range arr_go_arrayMap85 {
													res_go_arrayMap85[i_arrayMap85] = Call_Main_describe(v_arrayMap85)
												}
												return res_go_arrayMap85
											}()
											arrayIntrinsic_arg_165 := Get_Main_describe()
											_ = arrayIntrinsic_arg_165
											arrayIntrinsic_arg_166 := appendedItems_67_148
											_ = arrayIntrinsic_arg_166
											__local_var_77_164 := func() []string {
												arr_val_arrayMap86 := arrayIntrinsic_arg_166
												_ = arr_val_arrayMap86
												arr_go_arrayMap86 := gopurs_runtime.ArrayValues(arr_val_arrayMap86)
												_ = arr_go_arrayMap86
												res_go_arrayMap86 := make([]string, len(arr_go_arrayMap86))
												for i_arrayMap86, v_arrayMap86 := range arr_go_arrayMap86 {
													res_go_arrayMap86[i_arrayMap86] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap86))
												}
												return res_go_arrayMap86
											}()
											arrayEq_arg_168 := __local_var_77_164
											_ = arrayEq_arg_168
											arrayEq_arg_169 := __local_var_76_161
											_ = arrayEq_arg_169
											result_78_167 := func() bool {
												arrayEq_leftValue := arrayEq_arg_168
												arrayEq_rightValue := arrayEq_arg_169
												arrayEq_left_170 := arrayEq_leftValue
												_ = arrayEq_left_170
												arrayEq_right_170 := arrayEq_rightValue
												_ = arrayEq_right_170
												return slices.Equal(arrayEq_left_170, arrayEq_right_170)
												return true
											}()
											_ = result_78_167
											message_79_170 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_76_161)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_77_164)).StrVal())
											__local_var_80_171 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_79_170))
											_ = __local_var_80_171
											var __t173 gopurs_runtime.Value
											if (result_78_167) != (true) {
												__t173 = __local_var_80_171
											} else {
												__t173 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													return Get_Data_Unit_unit()
												})
											}
											__local_var_81_172 := __t173
											__local_var_82_174 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												_dollar___unused_82_175 := gopurs_runtime.Apply(__local_var_81_172, gopurs_runtime.Value{})
												_ = _dollar___unused_82_175
												return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_79_170), gopurs_runtime.Bool(result_78_167), gopurs_runtime.Value{})
											})
											__local_var_83_176 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												_dollar___unused_83_177 := gopurs_runtime.Apply(__local_var_82_174, gopurs_runtime.Value{})
												_ = _dollar___unused_83_177
												__local_var_84_178 := []string{"empty"}
												arrayIntrinsic_arg_180 := Get_Main_describe()
												_ = arrayIntrinsic_arg_180
												arrayIntrinsic_arg_181 := gopurs_runtime.Apply2(Get_Main_appendItem(), gopurs_runtime.BoxStructPtrSlice([]*Constructor_Main_Item{}, 2860581675), gopurs_runtime.Value{Type: 9, IntVal: 2860581675, UnsafePtr: unsafe.Pointer((*Constructor_Main_Item)(nil))})
												_ = arrayIntrinsic_arg_181
												__local_var_85_179 := func() []string {
													arr_val_arrayMap95 := arrayIntrinsic_arg_181
													_ = arr_val_arrayMap95
													arr_go_arrayMap95 := gopurs_runtime.ArrayValues(arr_val_arrayMap95)
													_ = arr_go_arrayMap95
													res_go_arrayMap95 := make([]string, len(arr_go_arrayMap95))
													for i_arrayMap95, v_arrayMap95 := range arr_go_arrayMap95 {
														res_go_arrayMap95[i_arrayMap95] = Call_Main_describe(gopurs_runtime.CoerceToStruct[Constructor_Main_Item](v_arrayMap95))
													}
													return res_go_arrayMap95
												}()
												arrayEq_arg_183 := __local_var_85_179
												_ = arrayEq_arg_183
												arrayEq_arg_184 := __local_var_84_178
												_ = arrayEq_arg_184
												result_86_182 := func() bool {
													arrayEq_leftValue := arrayEq_arg_183
													arrayEq_rightValue := arrayEq_arg_184
													arrayEq_left_185 := arrayEq_leftValue
													_ = arrayEq_left_185
													arrayEq_right_185 := arrayEq_rightValue
													_ = arrayEq_right_185
													return slices.Equal(arrayEq_left_185, arrayEq_right_185)
													return true
												}()
												_ = result_86_182
												message_87_185 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_84_178)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_85_179)).StrVal())
												__local_var_88_186 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_87_185))
												_ = __local_var_88_186
												var __t188 gopurs_runtime.Value
												if (result_86_182) != (true) {
													__t188 = __local_var_88_186
												} else {
													__t188 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														return Get_Data_Unit_unit()
													})
												}
												__local_var_89_187 := __t188
												__local_var_90_189 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													_dollar___unused_90_190 := gopurs_runtime.Apply(__local_var_89_187, gopurs_runtime.Value{})
													_ = _dollar___unused_90_190
													return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_87_185), gopurs_runtime.Bool(result_86_182), gopurs_runtime.Value{})
												})
												__local_var_91_191 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
													_dollar___unused_91_192 := gopurs_runtime.Apply(__local_var_90_189, gopurs_runtime.Value{})
													_ = _dollar___unused_91_192
													__local_var_92_193 := int64(2)
													__local_var_93_194 := int64(2)
													message_94_195 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_92_193), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_93_194))
													__local_var_95_196 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														_dollar___unused_95_197 := Get_Data_Unit_unit()
														_ = _dollar___unused_95_197
														return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_94_195), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
													})
													__local_var_96_198 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
														_dollar___unused_96_199 := gopurs_runtime.Apply(__local_var_95_196, gopurs_runtime.Value{})
														_ = _dollar___unused_96_199
														partialRef_97_200 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_11, "ints")))
														refRd_st_202 := gopurs_runtime.AsEffectRef(partialRef_97_200)
														refRd_st_202.Mu.Lock()
														refRd_val_202 := refRd_st_202.Val
														refRd_st_202.Mu.Unlock()
														partial_99_201 := refRd_val_202
														__local_var_100_203 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}
														__local_var_101_204 := gopurs_runtime.Apply(partial_99_201, gopurs_runtime.Int(int64(5)))
														arrayEq_arg_206 := __local_var_101_204
														_ = arrayEq_arg_206
														arrayEq_arg_207 := __local_var_100_203
														_ = arrayEq_arg_207
														result_102_205 := func() bool {
															arrayEq_leftValue := arrayEq_arg_206
															arrayEq_rightValue := arrayEq_arg_207
															return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
															return true
														}()
														_ = result_102_205
														message_103_208 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_100_203)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_101_204).StrVal())
														__local_var_104_209 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_103_208))
														_ = __local_var_104_209
														var __t211 gopurs_runtime.Value
														if (result_102_205) != (true) {
															__t211 = __local_var_104_209
														} else {
															__t211 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																return Get_Data_Unit_unit()
															})
														}
														__local_var_105_210 := __t211
														__local_var_106_212 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
															_dollar___unused_106_213 := gopurs_runtime.Apply(__local_var_105_210, gopurs_runtime.Value{})
															_ = _dollar___unused_106_213
															return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_103_208), gopurs_runtime.Bool(result_102_205), gopurs_runtime.Value{})
														})
														__local_var_107_214 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
															_dollar___unused_107_215 := gopurs_runtime.Apply(__local_var_106_212, gopurs_runtime.Value{})
															_ = _dollar___unused_107_215
															__local_var_108_216 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(9)}
															__local_var_109_217 := gopurs_runtime.Apply(partial_99_201, gopurs_runtime.Int(int64(9)))
															arrayEq_arg_219 := __local_var_109_217
															_ = arrayEq_arg_219
															arrayEq_arg_220 := __local_var_108_216
															_ = arrayEq_arg_220
															result_110_218 := func() bool {
																arrayEq_leftValue := arrayEq_arg_219
																arrayEq_rightValue := arrayEq_arg_220
																return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
																return true
															}()
															_ = result_110_218
															message_111_221 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_108_216)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_109_217).StrVal())
															__local_var_112_222 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_111_221))
															_ = __local_var_112_222
															var __t224 gopurs_runtime.Value
															if (result_110_218) != (true) {
																__t224 = __local_var_112_222
															} else {
																__t224 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	return Get_Data_Unit_unit()
																})
															}
															__local_var_113_223 := __t224
															__local_var_114_225 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																_dollar___unused_114_226 := gopurs_runtime.Apply(__local_var_113_223, gopurs_runtime.Value{})
																_ = _dollar___unused_114_226
																return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_111_221), gopurs_runtime.Bool(result_110_218), gopurs_runtime.Value{})
															})
															__local_var_115_227 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																_dollar___unused_115_228 := gopurs_runtime.Apply(__local_var_114_225, gopurs_runtime.Value{})
																_ = _dollar___unused_115_228
																aliasRef_117_229 := gopurs_runtime.NewEffectRef(Get_Data_Array_snoc())
																refRd_st_231 := gopurs_runtime.AsEffectRef(aliasRef_117_229)
																refRd_st_231.Mu.Lock()
																refRd_val_231 := refRd_st_231.Val
																refRd_st_231.Mu.Unlock()
																alias_119_230 := refRd_val_231
																__local_var_120_232 := []string{"", "λ😀", "alias"}
																__local_var_121_233 := Call_Main_applyAppend__3199238329(alias_119_230, gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(input_2_11, "strings")), "alias")
																arrayEq_arg_235 := __local_var_121_233
																_ = arrayEq_arg_235
																arrayEq_arg_236 := __local_var_120_232
																_ = arrayEq_arg_236
																result_122_234 := func() bool {
																	arrayEq_leftValue := arrayEq_arg_235
																	arrayEq_rightValue := arrayEq_arg_236
																	arrayEq_left_237 := arrayEq_leftValue
																	_ = arrayEq_left_237
																	arrayEq_right_237 := arrayEq_rightValue
																	_ = arrayEq_right_237
																	return slices.Equal(arrayEq_left_237, arrayEq_right_237)
																	return true
																}()
																_ = result_122_234
																message_123_237 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_120_232)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_121_233)).StrVal())
																__local_var_124_238 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_123_237))
																_ = __local_var_124_238
																var __t240 gopurs_runtime.Value
																if (result_122_234) != (true) {
																	__t240 = __local_var_124_238
																} else {
																	__t240 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																		return Get_Data_Unit_unit()
																	})
																}
																__local_var_125_239 := __t240
																__local_var_126_241 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	_dollar___unused_126_242 := gopurs_runtime.Apply(__local_var_125_239, gopurs_runtime.Value{})
																	_ = _dollar___unused_126_242
																	return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_123_237), gopurs_runtime.Bool(result_122_234), gopurs_runtime.Value{})
																})
																__local_var_127_243 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																	_dollar___unused_127_244 := gopurs_runtime.Apply(__local_var_126_241, gopurs_runtime.Value{})
																	_ = _dollar___unused_127_244
																	__local_var_128_245 := []string{"only"}
																	__local_var_129_246 := Call_Main_applyAppend__3199238329(alias_119_230, []string{}, "only")
																	arrayEq_arg_248 := __local_var_129_246
																	_ = arrayEq_arg_248
																	arrayEq_arg_249 := __local_var_128_245
																	_ = arrayEq_arg_249
																	result_130_247 := func() bool {
																		arrayEq_leftValue := arrayEq_arg_248
																		arrayEq_rightValue := arrayEq_arg_249
																		arrayEq_left_250 := arrayEq_leftValue
																		_ = arrayEq_left_250
																		arrayEq_right_250 := arrayEq_rightValue
																		_ = arrayEq_right_250
																		return slices.Equal(arrayEq_left_250, arrayEq_right_250)
																		return true
																	}()
																	_ = result_130_247
																	message_131_250 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_128_245)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_129_246)).StrVal())
																	__local_var_132_251 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_131_250))
																	_ = __local_var_132_251
																	var __t253 gopurs_runtime.Value
																	if (result_130_247) != (true) {
																		__t253 = __local_var_132_251
																	} else {
																		__t253 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																			return Get_Data_Unit_unit()
																		})
																	}
																	__local_var_133_252 := __t253
																	__local_var_134_254 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																		_dollar___unused_134_255 := gopurs_runtime.Apply(__local_var_133_252, gopurs_runtime.Value{})
																		_ = _dollar___unused_134_255
																		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_131_250), gopurs_runtime.Bool(result_130_247), gopurs_runtime.Value{})
																	})
																	__local_var_135_256 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																		_dollar___unused_135_257 := gopurs_runtime.Apply(__local_var_134_254, gopurs_runtime.Value{})
																		_ = _dollar___unused_135_257
																		firstRef_136_258 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply2(Get_Main_appendInt(), gopurs_runtime.RecordGet(input_2_11, "ints"), gopurs_runtime.Int(int64(5))))
																		refRd_st_260 := gopurs_runtime.AsEffectRef(firstRef_136_258)
																		refRd_st_260.Mu.Lock()
																		refRd_val_260 := refRd_st_260.Val
																		refRd_st_260.Mu.Unlock()
																		first_138_259 := refRd_val_260
																		__local_var_139_261 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(6)}
																		__local_var_140_262 := gopurs_runtime.Apply2(Get_Main_appendInt(), first_138_259, gopurs_runtime.Int(int64(6)))
																		arrayEq_arg_264 := __local_var_140_262
																		_ = arrayEq_arg_264
																		arrayEq_arg_265 := __local_var_139_261
																		_ = arrayEq_arg_265
																		result_141_263 := func() bool {
																			arrayEq_leftValue := arrayEq_arg_264
																			arrayEq_rightValue := arrayEq_arg_265
																			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
																			return true
																		}()
																		_ = result_141_263
																		message_142_266 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_139_261)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_140_262).StrVal())
																		__local_var_143_267 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_142_266))
																		_ = __local_var_143_267
																		var __t269 gopurs_runtime.Value
																		if (result_141_263) != (true) {
																			__t269 = __local_var_143_267
																		} else {
																			__t269 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																				return Get_Data_Unit_unit()
																			})
																		}
																		__local_var_144_268 := __t269
																		__local_var_145_270 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																			_dollar___unused_145_271 := gopurs_runtime.Apply(__local_var_144_268, gopurs_runtime.Value{})
																			_ = _dollar___unused_145_271
																			return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_142_266), gopurs_runtime.Bool(result_141_263), gopurs_runtime.Value{})
																		})
																		__local_var_146_272 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																			_dollar___unused_146_273 := gopurs_runtime.Apply(__local_var_145_270, gopurs_runtime.Value{})
																			_ = _dollar___unused_146_273
																			__local_var_147_274 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5), int64(8)}
																			__local_var_148_275 := gopurs_runtime.Apply2(Get_Main_appendInt(), first_138_259, gopurs_runtime.Int(int64(8)))
																			arrayEq_arg_277 := __local_var_148_275
																			_ = arrayEq_arg_277
																			arrayEq_arg_278 := __local_var_147_274
																			_ = arrayEq_arg_278
																			result_149_276 := func() bool {
																				arrayEq_leftValue := arrayEq_arg_277
																				arrayEq_rightValue := arrayEq_arg_278
																				return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
																				return true
																			}()
																			_ = result_149_276
																			message_150_279 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_147_274)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_148_275).StrVal())
																			__local_var_151_280 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_150_279))
																			_ = __local_var_151_280
																			var __t282 gopurs_runtime.Value
																			if (result_149_276) != (true) {
																				__t282 = __local_var_151_280
																			} else {
																				__t282 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																					return Get_Data_Unit_unit()
																				})
																			}
																			__local_var_152_281 := __t282
																			__local_var_153_283 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																				_dollar___unused_153_284 := gopurs_runtime.Apply(__local_var_152_281, gopurs_runtime.Value{})
																				_ = _dollar___unused_153_284
																				return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_150_279), gopurs_runtime.Bool(result_149_276), gopurs_runtime.Value{})
																			})
																			__local_var_154_285 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																				_dollar___unused_154_286 := gopurs_runtime.Apply(__local_var_153_283, gopurs_runtime.Value{})
																				_ = _dollar___unused_154_286
																				__local_var_155_287 := []int64{int64(-2147483648), int64(0), int64(2147483647), int64(5)}
																				__local_var_156_288 := first_138_259
																				arrayEq_arg_290 := __local_var_156_288
																				_ = arrayEq_arg_290
																				arrayEq_arg_291 := __local_var_155_287
																				_ = arrayEq_arg_291
																				result_157_289 := func() bool {
																					arrayEq_leftValue := arrayEq_arg_290
																					arrayEq_rightValue := arrayEq_arg_291
																					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
																					return true
																				}()
																				_ = result_157_289
																				message_158_292 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_155_287)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_156_288).StrVal())
																				__local_var_159_293 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_158_292))
																				_ = __local_var_159_293
																				var __t295 gopurs_runtime.Value
																				if (result_157_289) != (true) {
																					__t295 = __local_var_159_293
																				} else {
																					__t295 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																						return Get_Data_Unit_unit()
																					})
																				}
																				__local_var_160_294 := __t295
																				__local_var_161_296 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																					_dollar___unused_161_297 := gopurs_runtime.Apply(__local_var_160_294, gopurs_runtime.Value{})
																					_ = _dollar___unused_161_297
																					return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_158_292), gopurs_runtime.Bool(result_157_289), gopurs_runtime.Value{})
																				})
																				__local_var_162_298 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																					_dollar___unused_162_299 := gopurs_runtime.Apply(__local_var_161_296, gopurs_runtime.Value{})
																					_ = _dollar___unused_162_299
																					refRd_st_301 := gopurs_runtime.AsEffectRef(inputsRef_0_0)
																					refRd_st_301.Mu.Lock()
																					refRd_val_301 := refRd_st_301.Val
																					refRd_st_301.Mu.Unlock()
																					preserved_164_300 := refRd_val_301
																					__local_var_165_302 := []int64{int64(-2147483648), int64(0), int64(2147483647)}
																					__local_var_166_303 := gopurs_runtime.RecordGet(preserved_164_300, "ints")
																					arrayEq_arg_305 := __local_var_166_303
																					_ = arrayEq_arg_305
																					arrayEq_arg_306 := __local_var_165_302
																					_ = arrayEq_arg_306
																					result_167_304 := func() bool {
																						arrayEq_leftValue := arrayEq_arg_305
																						arrayEq_rightValue := arrayEq_arg_306
																						return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
																						return true
																					}()
																					_ = result_167_304
																					message_168_307 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_165_302)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), __local_var_166_303).StrVal())
																					__local_var_169_308 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_168_307))
																					_ = __local_var_169_308
																					var __t310 gopurs_runtime.Value
																					if (result_167_304) != (true) {
																						__t310 = __local_var_169_308
																					} else {
																						__t310 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																							return Get_Data_Unit_unit()
																						})
																					}
																					__local_var_170_309 := __t310
																					__local_var_171_311 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																						_dollar___unused_171_312 := gopurs_runtime.Apply(__local_var_170_309, gopurs_runtime.Value{})
																						_ = _dollar___unused_171_312
																						return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_168_307), gopurs_runtime.Bool(result_167_304), gopurs_runtime.Value{})
																					})
																					__local_var_172_313 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																						_dollar___unused_172_314 := gopurs_runtime.Apply(__local_var_171_311, gopurs_runtime.Value{})
																						_ = _dollar___unused_172_314
																						__local_var_173_315 := [][]int64{[]int64{}, []int64{int64(1), int64(2)}}
																						_ = __local_var_173_315
																						__local_var_174_316 := gopurs_runtime.RecordGet(preserved_164_300, "arrays")
																						result_175_317 := (gopurs_runtime.Apply2(Rebox_Main_3790796878_228085653(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray5())).V0, __local_var_174_316, func() gopurs_runtime.Value {
																							arr := __local_var_173_315
																							boxed := make([]gopurs_runtime.Value, len(arr))
																							for i, v := range arr {
																								boxed[i] = gopurs_runtime.IntArray(v)
																							}
																							return gopurs_runtime.Array(boxed)
																						}()).IntVal) != (0)
																						_ = result_175_317
																						message_176_318 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), func() gopurs_runtime.Value {
																							arr := __local_var_173_315
																							boxed := make([]gopurs_runtime.Value, len(arr))
																							for i, v := range arr {
																								boxed[i] = gopurs_runtime.IntArray(v)
																							}
																							return gopurs_runtime.Array(boxed)
																						}()).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()), __local_var_174_316).StrVal())
																						__local_var_177_319 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_176_318))
																						_ = __local_var_177_319
																						var __t321 gopurs_runtime.Value
																						if (result_175_317) != (true) {
																							__t321 = __local_var_177_319
																						} else {
																							__t321 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																								return Get_Data_Unit_unit()
																							})
																						}
																						__local_var_178_320 := __t321
																						__local_var_179_322 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																							_dollar___unused_179_323 := gopurs_runtime.Apply(__local_var_178_320, gopurs_runtime.Value{})
																							_ = _dollar___unused_179_323
																							return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_176_318), gopurs_runtime.Bool(result_175_317), gopurs_runtime.Value{})
																						})
																						__local_var_180_324 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																							_dollar___unused_180_325 := gopurs_runtime.Apply(__local_var_179_322, gopurs_runtime.Value{})
																							_ = _dollar___unused_180_325
																							__local_var_181_326 := []string{"", "λ😀"}
																							__local_var_182_327 := gopurs_runtime.RecordGet(preserved_164_300, "strings")
																							arrayEq_arg_329 := __local_var_182_327
																							_ = arrayEq_arg_329
																							arrayEq_arg_330 := __local_var_181_326
																							_ = arrayEq_arg_330
																							result_183_328 := func() bool {
																								arrayEq_leftValue := arrayEq_arg_329
																								arrayEq_rightValue := arrayEq_arg_330
																								arrayEq_left_331 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
																								_ = arrayEq_left_331
																								arrayEq_right_331 := arrayEq_rightValue
																								_ = arrayEq_right_331
																								if (len(arrayEq_left_331)) != (len(arrayEq_right_331)) {
																									return false
																								}
																								for arrayEq_index_331 := range arrayEq_left_331 {
																									if ((arrayEq_left_331)[arrayEq_index_331].StrVal()) != ((arrayEq_right_331)[arrayEq_index_331]) {
																										return false
																									}
																								}
																								return true
																							}()
																							_ = result_183_328
																							message_184_331 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_181_326)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), __local_var_182_327).StrVal())
																							__local_var_185_332 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_184_331))
																							_ = __local_var_185_332
																							var __t334 gopurs_runtime.Value
																							if (result_183_328) != (true) {
																								__t334 = __local_var_185_332
																							} else {
																								__t334 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																									return Get_Data_Unit_unit()
																								})
																							}
																							__local_var_186_333 := __t334
																							__local_var_187_335 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																								_dollar___unused_187_336 := gopurs_runtime.Apply(__local_var_186_333, gopurs_runtime.Value{})
																								_ = _dollar___unused_187_336
																								return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_184_331), gopurs_runtime.Bool(result_183_328), gopurs_runtime.Value{})
																							})
																							__local_var_188_337 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																								_dollar___unused_188_338 := gopurs_runtime.Apply(__local_var_187_335, gopurs_runtime.Value{})
																								_ = _dollar___unused_188_338
																								shared_190_339 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
																								_ = shared_190_339
																								other_192_340 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(20)))
																								cellsRef_193_341 := gopurs_runtime.NewEffectRef(gopurs_runtime.BoxTypedSlice([]struct {
																									P_cell  gopurs_runtime.Value
																									P_label string
																								}{struct {
																									P_cell  gopurs_runtime.Value
																									P_label string
																								}{shared_190_339, "shared"}}, BoxRec_Main_3141075777))
																								refRd_st_343 := gopurs_runtime.AsEffectRef(cellsRef_193_341)
																								refRd_st_343.Mu.Lock()
																								refRd_val_343 := refRd_st_343.Val
																								refRd_st_343.Mu.Unlock()
																								cells_195_342 := refRd_val_343
																								withOther_196_344 := Call_Data_Array_snoc__3427008165(func() []GRec_Main_3141075777 {
																									_ua_src := cells_195_342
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
																								}(), GRec_Main_3141075777{other_192_340, "other"})
																								_ = withOther_196_344
																								var __t358 gopurs_runtime.Value
																								{
																									if (int64(len(withOther_196_344))) == (int64(2)) {
																										__local_var_197_353 := gopurs_runtime.ArrayAccess(gopurs_runtime.BoxTypedSlice(withOther_196_344, BoxRec_Main_3141075777), 1)
																										__local_var_198_354 := gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(41)), gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(gopurs_runtime.BoxTypedSlice(withOther_196_344, BoxRec_Main_3141075777), 0), "cell"))
																										__local_var_199_355 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																											_dollar___unused_199_356 := gopurs_runtime.Apply(__local_var_198_354, gopurs_runtime.Value{})
																											_ = _dollar___unused_199_356
																											return gopurs_runtime.Apply3(Get_Effect_Ref_write(), gopurs_runtime.Int(int64(42)), gopurs_runtime.RecordGet(__local_var_197_353, "cell"), gopurs_runtime.Value{})
																										})
																										__local_var_200_357 := __local_var_199_355
																										__t358 = __local_var_200_357
																										goto end_branch_358
																									}
																								}
																								{
																									__t358 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																										__local_var_197_346 := int64(2)
																										__local_var_198_347 := int64(len(withOther_196_344))
																										result_199_348 := (__local_var_198_347) == (__local_var_197_346)
																										_ = result_199_348
																										message_200_349 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_197_346), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_198_347))
																										__local_var_201_350 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_200_349))
																										_ = __local_var_201_350
																										var __t352 gopurs_runtime.Value
																										if (result_199_348) != (true) {
																											__t352 = gopurs_runtime.Apply(__local_var_201_350, gopurs_runtime.Value{})
																										} else {
																											__t352 = Get_Data_Unit_unit()
																										}
																										_dollar___unused_203_351 := __t352
																										_ = _dollar___unused_203_351
																										return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_200_349), gopurs_runtime.Bool(result_199_348), gopurs_runtime.Value{})
																									})
																								}
																							end_branch_358:
																								__local_var_197_345 := __t358
																								__local_var_198_359 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																									_dollar___unused_198_360 := gopurs_runtime.Apply(__local_var_197_345, gopurs_runtime.Value{})
																									_ = _dollar___unused_198_360
																									refRd_st_362 := gopurs_runtime.AsEffectRef(shared_190_339)
																									refRd_st_362.Mu.Lock()
																									refRd_val_362 := refRd_st_362.Val
																									refRd_st_362.Mu.Unlock()
																									sharedValue_200_361 := refRd_val_362
																									refRd_st_364 := gopurs_runtime.AsEffectRef(other_192_340)
																									refRd_st_364.Mu.Lock()
																									refRd_val_364 := refRd_st_364.Val
																									refRd_st_364.Mu.Unlock()
																									otherValue_202_363 := refRd_val_364
																									_ = otherValue_202_363
																									__local_var_203_365 := int64(41)
																									__local_var_204_366 := sharedValue_200_361.IntVal
																									result_205_367 := (__local_var_204_366) == (__local_var_203_365)
																									_ = result_205_367
																									message_206_368 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_203_365), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_204_366))
																									__local_var_207_369 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_206_368))
																									_ = __local_var_207_369
																									var __t371 gopurs_runtime.Value
																									if (result_205_367) != (true) {
																										__t371 = __local_var_207_369
																									} else {
																										__t371 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																											return Get_Data_Unit_unit()
																										})
																									}
																									__local_var_208_370 := __t371
																									__local_var_209_372 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																										_dollar___unused_209_373 := gopurs_runtime.Apply(__local_var_208_370, gopurs_runtime.Value{})
																										_ = _dollar___unused_209_373
																										return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_206_368), gopurs_runtime.Bool(result_205_367), gopurs_runtime.Value{})
																									})
																									__local_var_210_374 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																										_dollar___unused_210_375 := gopurs_runtime.Apply(__local_var_209_372, gopurs_runtime.Value{})
																										_ = _dollar___unused_210_375
																										__local_var_211_376 := int64(42)
																										__local_var_212_377 := otherValue_202_363.IntVal
																										result_213_378 := (__local_var_212_377) == (__local_var_211_376)
																										_ = result_213_378
																										message_214_379 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_211_376), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_212_377))
																										__local_var_215_380 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_214_379))
																										_ = __local_var_215_380
																										var __t382 gopurs_runtime.Value
																										if (result_213_378) != (true) {
																											__t382 = __local_var_215_380
																										} else {
																											__t382 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																												return Get_Data_Unit_unit()
																											})
																										}
																										__local_var_216_381 := __t382
																										__local_var_217_383 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																											_dollar___unused_217_384 := gopurs_runtime.Apply(__local_var_216_381, gopurs_runtime.Value{})
																											_ = _dollar___unused_217_384
																											return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_214_379), gopurs_runtime.Bool(result_213_378), gopurs_runtime.Value{})
																										})
																										__local_var_218_385 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																											_dollar___unused_218_386 := gopurs_runtime.Apply(__local_var_217_383, gopurs_runtime.Value{})
																											_ = _dollar___unused_218_386
																											__local_var_219_387 := int64(1)
																											__local_var_220_388 := int64(gopurs_runtime.ArrayLength(cells_195_342))
																											result_221_389 := (__local_var_220_388) == (__local_var_219_387)
																											_ = result_221_389
																											message_222_390 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(__local_var_219_387), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_220_388))
																											__local_var_223_391 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_222_390))
																											_ = __local_var_223_391
																											var __t393 gopurs_runtime.Value
																											if (result_221_389) != (true) {
																												__t393 = __local_var_223_391
																											} else {
																												__t393 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																													return Get_Data_Unit_unit()
																												})
																											}
																											__local_var_224_392 := __t393
																											__local_var_225_394 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																												_dollar___unused_225_395 := gopurs_runtime.Apply(__local_var_224_392, gopurs_runtime.Value{})
																												_ = _dollar___unused_225_395
																												return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_222_390), gopurs_runtime.Bool(result_221_389), gopurs_runtime.Value{})
																											})
																											__local_var_226_396 := gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
																												_dollar___unused_226_397 := gopurs_runtime.Apply(__local_var_225_394, gopurs_runtime.Value{})
																												_ = _dollar___unused_226_397
																												return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
																											})
																											__local_var_227_398 := __local_var_226_396
																											return gopurs_runtime.Apply(__local_var_227_398, gopurs_runtime.Value{})
																										})
																										__local_var_219_399 := __local_var_218_385
																										return gopurs_runtime.Apply(__local_var_219_399, gopurs_runtime.Value{})
																									})
																									__local_var_211_400 := __local_var_210_374
																									return gopurs_runtime.Apply(__local_var_211_400, gopurs_runtime.Value{})
																								})
																								__local_var_199_401 := __local_var_198_359
																								return gopurs_runtime.Apply(__local_var_199_401, gopurs_runtime.Value{})
																							})
																							__local_var_189_402 := __local_var_188_337
																							return gopurs_runtime.Apply(__local_var_189_402, gopurs_runtime.Value{})
																						})
																						__local_var_181_403 := __local_var_180_324
																						return gopurs_runtime.Apply(__local_var_181_403, gopurs_runtime.Value{})
																					})
																					__local_var_173_404 := __local_var_172_313
																					return gopurs_runtime.Apply(__local_var_173_404, gopurs_runtime.Value{})
																				})
																				__local_var_163_405 := __local_var_162_298
																				return gopurs_runtime.Apply(__local_var_163_405, gopurs_runtime.Value{})
																			})
																			__local_var_155_406 := __local_var_154_285
																			return gopurs_runtime.Apply(__local_var_155_406, gopurs_runtime.Value{})
																		})
																		__local_var_147_407 := __local_var_146_272
																		return gopurs_runtime.Apply(__local_var_147_407, gopurs_runtime.Value{})
																	})
																	__local_var_136_408 := __local_var_135_256
																	return gopurs_runtime.Apply(__local_var_136_408, gopurs_runtime.Value{})
																})
																__local_var_128_409 := __local_var_127_243
																return gopurs_runtime.Apply(__local_var_128_409, gopurs_runtime.Value{})
															})
															__local_var_116_410 := __local_var_115_227
															return gopurs_runtime.Apply(__local_var_116_410, gopurs_runtime.Value{})
														})
														__local_var_108_411 := __local_var_107_214
														return gopurs_runtime.Apply(__local_var_108_411, gopurs_runtime.Value{})
													})
													__local_var_97_412 := __local_var_96_198
													return gopurs_runtime.Apply(__local_var_97_412, gopurs_runtime.Value{})
												})
												__local_var_92_413 := __local_var_91_191
												return gopurs_runtime.Apply(__local_var_92_413, gopurs_runtime.Value{})
											})
											__local_var_84_414 := __local_var_83_176
											return gopurs_runtime.Apply(__local_var_84_414, gopurs_runtime.Value{})
										})
										__local_var_76_415 := __local_var_75_159
										return gopurs_runtime.Apply(__local_var_76_415, gopurs_runtime.Value{})
									})
									__local_var_67_416 := __local_var_66_146
									return gopurs_runtime.Apply(__local_var_67_416, gopurs_runtime.Value{})
								})
								__local_var_59_417 := __local_var_58_126
								return gopurs_runtime.Apply(__local_var_59_417, gopurs_runtime.Value{})
							})
							__local_var_51_418 := __local_var_50_107
							return gopurs_runtime.Apply(__local_var_51_418, gopurs_runtime.Value{})
						})
						__local_var_43_419 := __local_var_42_96
						return gopurs_runtime.Apply(__local_var_43_419, gopurs_runtime.Value{})
					}
					__local_var_35_420 := __local_var_34_81
					return __local_var_35_420(gopurs_runtime.Value{})
				}
				__local_var_27_421 := __local_var_26_68
				return __local_var_27_421(gopurs_runtime.Value{})
			}
			__local_var_19_422 := __local_var_18_49
			return __local_var_19_422(gopurs_runtime.Value{})
		}
		__local_var_11_423 := __local_var_10_36
		return __local_var_11_423(gopurs_runtime.Value{})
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
		var __t5 string
		{
			var __t_tag_4 *Constructor_Data_List_Types_Cons[int64] = (v_0).V1
			_ = __t_tag_4
			if __t_tag_4 == nil {
				__t5 = gopurs_runtime.ConcatString(":", "Nil")
				goto end_branch_5
			}
		}
		__t5 = Call_Main___gopurs_cold_branch_4(v_0)
	end_branch_5:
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
		__wsb.WriteString(__t5)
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

func Call_Main___gopurs_localrec_6(v_56 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_57 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_58 bool) bool {
	{
		if (v2_58) != (true) {
			return false
		}
	}
	{
		if v_56 == nil {
			return (v1_57 == nil) && (v2_58)
		}
	}
	{
		return (v_56 != nil) && ((v1_57 != nil) && (Call_Main___gopurs_localrec_6((v_56).V1, (v1_57).V1, (v2_58) && (((v1_57).V0.IntVal) == ((v_56).V0.IntVal)))))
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

var cache___gopurs_record_keys_Main_10 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("cell", "label")

func Get___gopurs_record_keys_Main_10() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_10
}

var cache___gopurs_record_keys_Main_11 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("column", "line")

func Get___gopurs_record_keys_Main_11() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_11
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

func Rebox_Main_2826095630_602713622(in *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]) *Constructor_Data_Semiring_Semiring[float64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Semiring_Semiring[float64]{}
	out.V0 = in.V0
	out.V1 = in.V1
	out.V2 = in.V2.FloatVal()
	out.V3 = in.V3.FloatVal()
	return out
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

func UnboxRec_Main_3141075777(orig gopurs_runtime.Value) GRec_Main_3141075777 {
	_ = orig
	clone := struct {
		P_cell  gopurs_runtime.Value
		P_label string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_10() || (recordProjection_keys != nil && recordProjection_keys.K0 == "cell" && recordProjection_keys.K1 == "label") {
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_11() || (recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line") {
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
