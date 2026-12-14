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

type GRec_Main_2218412215 = struct {
	P_consumed bool
	P_extra    string
}

type GRec_Main_3162655302 = struct {
	P_column int64
	P_line   int64
}

type GRec_Main_595601332 = struct {
	P_consumed bool
	P_errors   []GRec_Main_1050820681
	P_stream   *Constructor_Data_List_Types_Cons[int64]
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

var cache_Main_streamIsSymbol gopurs_runtime.Value
var once_Main_streamIsSymbol sync.Once

func Get_Main_streamIsSymbol() gopurs_runtime.Value {
	once_Main_streamIsSymbol.Do(func() {
		cache_Main_streamIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("stream", 6)
		}))
	})
	return cache_Main_streamIsSymbol
}

var cache_Main_eqList gopurs_runtime.Value
var once_Main_eqList sync.Once

func Get_Main_eqList() gopurs_runtime.Value {
	once_Main_eqList.Do(func() {
		cache_Main_eqList = func() gopurs_runtime.Value {
			orig := struct {
				P_eq gopurs_runtime.Value
			}{gopurs_runtime.Func2(func(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(Call_Main___gopurs_localrec_1(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_1), true))
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_eq)
		}()
	})
	return cache_Main_eqList
}

var cache_Main_errorsIsSymbol gopurs_runtime.Value
var once_Main_errorsIsSymbol sync.Once

func Get_Main_errorsIsSymbol() gopurs_runtime.Value {
	once_Main_errorsIsSymbol.Do(func() {
		cache_Main_errorsIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("errors", 6)
		}))
	})
	return cache_Main_errorsIsSymbol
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

var cache_Main_errorIsSymbol gopurs_runtime.Value
var once_Main_errorIsSymbol sync.Once

func Get_Main_errorIsSymbol() gopurs_runtime.Value {
	once_Main_errorIsSymbol.Do(func() {
		cache_Main_errorIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("error", 5)
		}))
	})
	return cache_Main_errorIsSymbol
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = func() gopurs_runtime.Value {
			orig := struct {
				P_eq gopurs_runtime.Value
			}{gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_0, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "line").IntVal))))
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_eq)
		}()
	})
	return cache_Main_eqRec1
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(Get_Main_eqRec1())
	})
	return cache_Main_eqArray
}

var cache_Main_consumedIsSymbol gopurs_runtime.Value
var once_Main_consumedIsSymbol sync.Once

func Get_Main_consumedIsSymbol() gopurs_runtime.Value {
	once_Main_consumedIsSymbol.Do(func() {
		cache_Main_consumedIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("consumed", 8)
		}))
	})
	return cache_Main_consumedIsSymbol
}

var cache_Main_eqRec2 gopurs_runtime.Value
var once_Main_eqRec2 sync.Once

func Get_Main_eqRec2() gopurs_runtime.Value {
	once_Main_eqRec2.Do(func() {
		cache_Main_eqRec2 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Eq_eqArray(Get_Main_eqRec1())
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1088884149_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_595601332]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "consumed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "consumed").IntVal) != (0))) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_0, "eq"), gopurs_runtime.RecordGet(ra_1, "errors"), gopurs_runtime.RecordGet(rb_2, "errors")).IntVal) != (0)) && (Call_Main___gopurs_localrec_3(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(ra_1, "stream")), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(rb_2, "stream")), true))))
			})})))}
		}()
	})
	return cache_Main_eqRec2
}

var cache_Main_showRecord gopurs_runtime.Value
var once_Main_showRecord sync.Once

func Get_Main_showRecord() gopurs_runtime.Value {
	once_Main_showRecord.Do(func() {
		cache_Main_showRecord = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main_showRecord
}

var cache_Main_showRecordFieldsCons gopurs_runtime.Value
var once_Main_showRecordFieldsCons sync.Once

func Get_Main_showRecordFieldsCons() gopurs_runtime.Value {
	once_Main_showRecordFieldsCons.Do(func() {
		cache_Main_showRecordFieldsCons = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), Get_Main_consumedIsSymbol())
	})
	return cache_Main_showRecordFieldsCons
}

var cache_Main_showList gopurs_runtime.Value
var once_Main_showList sync.Once

func Get_Main_showList() gopurs_runtime.Value {
	once_Main_showList.Do(func() {
		cache_Main_showList = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3351995458_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t2 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 1358893437 && v_0.UnsafePtr == nil {
					__t2 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_2
				}
			}
			__t2 = Call_Main___gopurs_cold_branch_4(v_0)
		end_branch_2:
			return __t2
		})})))}
	})
	return cache_Main_showList
}

var cache_Main_showRecord1 gopurs_runtime.Value
var once_Main_showRecord1 sync.Once

func Get_Main_showRecord1() gopurs_runtime.Value {
	once_Main_showRecord1.Do(func() {
		cache_Main_showRecord1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))
	})
	return cache_Main_showRecord1
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = func() gopurs_runtime.Value {
			orig := struct {
				P_show gopurs_runtime.Value
			}{gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"))}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, orig.P_show)
		}()
	})
	return cache_Main_showArray
}

var cache_Main_showRecord2 gopurs_runtime.Value
var once_Main_showRecord2 sync.Once

func Get_Main_showRecord2() gopurs_runtime.Value {
	once_Main_showRecord2.Do(func() {
		cache_Main_showRecord2 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_consumedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_errorsIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_streamIsSymbol(), Get_Main_showList()), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main_showRecord2
}

var cache_Main_eqArray1 gopurs_runtime.Value
var once_Main_eqArray1 sync.Once

func Get_Main_eqArray1() gopurs_runtime.Value {
	once_Main_eqArray1.Do(func() {
		cache_Main_eqArray1 = Call_Data_Eq_eqArray(Get_Main_eqRec1())
	})
	return cache_Main_eqArray1
}

var cache_Main_showArray1 gopurs_runtime.Value
var once_Main_showArray1 sync.Once

func Get_Main_showArray1() gopurs_runtime.Value {
	once_Main_showArray1.Do(func() {
		cache_Main_showArray1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3440745262_1386611502((&Constructor_Data_Show_Show[[]GRec_Main_1050820681]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"))})))}
	})
	return cache_Main_showArray1
}

var cache_Main_eqTuple gopurs_runtime.Value
var once_Main_eqTuple sync.Once

func Get_Main_eqTuple() gopurs_runtime.Value {
	once_Main_eqTuple.Do(func() {
		cache_Main_eqTuple = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Eq_eqArray(Get_Main_eqRec1())
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2450374787_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((Call_Main___gopurs_localrec_6(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0), true)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_0_0, "eq"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V1).IntVal) != (0)))
			})})))}
		}()
	})
	return cache_Main_eqTuple
}

var cache_Main_showTuple gopurs_runtime.Value
var once_Main_showTuple sync.Once

func Get_Main_showTuple() gopurs_runtime.Value {
	once_Main_showTuple.Do(func() {
		cache_Main_showTuple = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1829442467_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t3 string
			{
				var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0
				_ = __t_tag_2
				if __t_tag_2.Type == 9 && __t_tag_2.IntVal == 1358893437 && __t_tag_2.UnsafePtr == nil {
					__t3 = "(Tuple Nil "
					goto end_branch_3
				}
			}
			__t3 = Call_Main___gopurs_cold_branch_7(v_0)
		end_branch_3:
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(__t3, gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V1).StrVal(), ")"))
		})})))}
	})
	return cache_Main_showTuple
}

func Call_Main_eqList1___eq(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) bool {
	return Call_Main___gopurs_localrec_9(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_1), true)
}

var cache_Main_eqList1 gopurs_runtime.Value
var once_Main_eqList1 sync.Once

func Get_Main_eqList1() gopurs_runtime.Value {
	once_Main_eqList1.Do(func() {
		cache_Main_eqList1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqList1___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqList1
}

var cache_Main_showList1 gopurs_runtime.Value
var once_Main_showList1 sync.Once

func Get_Main_showList1() gopurs_runtime.Value {
	once_Main_showList1.Do(func() {
		cache_Main_showList1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2622893113_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[int64]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t2 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 1358893437 && v_0.UnsafePtr == nil {
					__t2 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_2
				}
			}
			__t2 = Call_Main___gopurs_cold_branch_10(v_0)
		end_branch_2:
			return __t2
		})})))}
	})
	return cache_Main_showList1
}

var cache_Main_extraIsSymbol gopurs_runtime.Value
var once_Main_extraIsSymbol sync.Once

func Get_Main_extraIsSymbol() gopurs_runtime.Value {
	once_Main_extraIsSymbol.Do(func() {
		cache_Main_extraIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("extra", 5)
		}))
	})
	return cache_Main_extraIsSymbol
}

func Call_Main_eqRec3___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (((gopurs_runtime.RecordGet(ra_0, "consumed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_1, "consumed").IntVal) != (0))) && ((gopurs_runtime.RecordGet(ra_0, "extra").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "extra").StrVal()))
}

var cache_Main_eqRec3 gopurs_runtime.Value
var once_Main_eqRec3 sync.Once

func Get_Main_eqRec3() gopurs_runtime.Value {
	once_Main_eqRec3.Do(func() {
		cache_Main_eqRec3 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqRec3___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqRec3
}

var cache_Main_showRecord3 gopurs_runtime.Value
var once_Main_showRecord3 sync.Once

func Get_Main_showRecord3() gopurs_runtime.Value {
	once_Main_showRecord3.Do(func() {
		cache_Main_showRecord3 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_consumedIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_extraIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main_showRecord3
}

func Get_Main_throughCallback() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(transform_0_box gopurs_runtime.Value, original_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_595601332(Call_Main_throughCallback(transform_0_box, UnboxRec_Main_595601332(original_1_box)))
	})
}

func Get_Main_setConsumed() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_setConsumed)
}

func Get_Main_setConsumed__1062648954() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2218412215(Call_Main_setConsumed__1062648954(UnboxRec_Main_2218412215(row_0_box)))
	})
}

func Get_Main_nativeResult() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(state_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_nativeResult(UnboxRec_Main_595601332(state_0_box))
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: _v.V1})}
		}()
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		transformRef_0_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(state_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate2(state_0, "consumed", gopurs_runtime.Bool(true), "errors", gopurs_runtime.ArraySnocTyped(gopurs_runtime.RecordGet(state_0, "errors"), GRec_Main_1050820681{"λ😀", GRec_Main_3162655302{int64(-2147483648), int64(2147483647)}}, BoxRec_Main_1050820681))
		}), func(state_0 GRec_Main_595601332) gopurs_runtime.Value {
			return BoxRec_Main_595601332(func() GRec_Main_595601332 {
				clone := state_0
				clone.P_consumed = true
				clone.P_errors = Call_Data_Array_snoc__1021931931(state_0.P_errors, GRec_Main_1050820681{"λ😀", GRec_Main_3162655302{int64(-2147483648), int64(2147483647)}})
				return clone
			}())
		}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(transformRef_0_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		transform_1_1 := refRd_val_2
		originalRef_2_3 := gopurs_runtime.NewEffectRef(BoxRec_Main_595601332(GRec_Main_595601332{false, []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (&Constructor_Data_List_Types_Cons[int64]{1, int64(9), (*Constructor_Data_List_Types_Cons[int64])(nil)})})}))
		refRd_st_5 := gopurs_runtime.AsEffectRef(originalRef_2_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		original_3_4 := refRd_val_5
		result_4_6 := Call_Main_throughCallback(transform_1_1, UnboxRec_Main_595601332(original_3_4))
		__local_var_5_7 := int64(len(result_4_6.P_errors))
		result_6_8 := (__local_var_5_7) == (int64(2))
		_ = result_6_8
		message_7_9 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_5_7))
		__local_var_8_10 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_9))
		_ = __local_var_8_10
		var __t13 gopurs_runtime.Value
		if (result_6_8) != (true) {
			__t13 = gopurs_runtime.Apply(__local_var_8_10, gopurs_runtime.Value{})
		} else {
			__t13 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_12 := __t13
		_ = _dollar___unused_9_12
		_dollar___unused_9_11 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_7_9), gopurs_runtime.Bool(result_6_8), gopurs_runtime.Value{})
		_ = _dollar___unused_9_11
		var __t15 string
		{
			if result_4_6.P_consumed {
				__t15 = "Expected: true\x0aActual:   true"
				goto end_branch_15
			}
		}
		{
			__t15 = "Expected: true\x0aActual:   false"
		}
	end_branch_15:
		message_10_14 := __t15
		__local_var_11_16 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_14))
		_ = __local_var_11_16
		var __t19 gopurs_runtime.Value
		if (result_4_6.P_consumed) != (true) {
			__t19 = gopurs_runtime.Apply(__local_var_11_16, gopurs_runtime.Value{})
		} else {
			__t19 = Get_Data_Unit_unit()
		}
		_dollar___unused_12_18 := __t19
		_ = _dollar___unused_12_18
		_dollar___unused_12_17 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_10_14), gopurs_runtime.Bool(result_4_6.P_consumed), gopurs_runtime.Value{})
		_ = _dollar___unused_12_17
		refRd_st_21 := gopurs_runtime.AsEffectRef(originalRef_2_3)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		preserved_13_20 := refRd_val_21
		result_14_22 := (((gopurs_runtime.RecordGet(preserved_13_20, "consumed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(original_3_4, "consumed").IntVal) != (0))) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Get_Main_eqRec1()), "eq"), gopurs_runtime.RecordGet(preserved_13_20, "errors"), gopurs_runtime.RecordGet(original_3_4, "errors")).IntVal) != (0)) && (Call_Main___gopurs_localrec_12(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(preserved_13_20, "stream")), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(original_3_4, "stream")), true)))
		_ = result_14_22
		__callback_fn_26 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_consumedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_errorsIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_streamIsSymbol(), Get_Main_showList()), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_27 := original_3_4
		__callback_fn_28 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_consumedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_errorsIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_streamIsSymbol(), Get_Main_showList()), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_29 := preserved_13_20
		message_15_25 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_26, __callback_arg_27).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_28, __callback_arg_29).StrVal())
		__local_var_16_30 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_25))
		_ = __local_var_16_30
		var __t33 gopurs_runtime.Value
		if (result_14_22) != (true) {
			__t33 = gopurs_runtime.Apply(__local_var_16_30, gopurs_runtime.Value{})
		} else {
			__t33 = Get_Data_Unit_unit()
		}
		_dollar___unused_17_32 := __t33
		_ = _dollar___unused_17_32
		_dollar___unused_17_31 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_15_25), gopurs_runtime.Bool(result_14_22), gopurs_runtime.Value{})
		_ = _dollar___unused_17_31
		result_18_34 := ((gopurs_runtime.RecordGet(original_3_4, "consumed").IntVal) != (0)) != (true)
		_ = result_18_34
		var __t36 string
		{
			if (gopurs_runtime.RecordGet(original_3_4, "consumed").IntVal) != (0) {
				__t36 = "Expected: false\x0aActual:   true"
				goto end_branch_36
			}
		}
		{
			__t36 = "Expected: false\x0aActual:   false"
		}
	end_branch_36:
		message_19_35 := __t36
		__local_var_20_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_35))
		_ = __local_var_20_37
		var __t40 gopurs_runtime.Value
		if (result_18_34) != (true) {
			__t40 = gopurs_runtime.Apply(__local_var_20_37, gopurs_runtime.Value{})
		} else {
			__t40 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_39 := __t40
		_ = _dollar___unused_21_39
		_dollar___unused_21_38 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_19_35), gopurs_runtime.Bool(result_18_34), gopurs_runtime.Value{})
		_ = _dollar___unused_21_38
		result_22_41 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Get_Main_eqRec1()), "eq"), gopurs_runtime.RecordGet(original_3_4, "errors"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).IntVal) != (0)
		_ = result_22_41
		message_23_42 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.RecordGet(original_3_4, "errors")).StrVal())
		__local_var_24_43 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_42))
		_ = __local_var_24_43
		var __t46 gopurs_runtime.Value
		if (result_22_41) != (true) {
			__t46 = gopurs_runtime.Apply(__local_var_24_43, gopurs_runtime.Value{})
		} else {
			__t46 = Get_Data_Unit_unit()
		}
		_dollar___unused_25_45 := __t46
		_ = _dollar___unused_25_45
		_dollar___unused_25_44 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_23_42), gopurs_runtime.Bool(result_22_41), gopurs_runtime.Value{})
		_ = _dollar___unused_25_44
		__local_var_26_47 := Call_Main_nativeResult(result_4_6)
		result_27_48 := (Call_Main___gopurs_localrec_14(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_26_47.V0), Rebox_Main_3704040722_849153993(result_4_6.P_stream), true)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Get_Main_eqRec1()), "eq"), __local_var_26_47.V1, gopurs_runtime.BoxTypedSlice(result_4_6.P_errors, BoxRec_Main_1050820681)).IntVal) != (0))
		_ = result_27_48
		var __t54 string
		{
			if result_4_6.P_stream == nil {
				__t54 = "Expected: (Tuple Nil "
				goto end_branch_54
			}
		}
		__t54 = Call_Main___gopurs_cold_branch_15(result_4_6)
	end_branch_54:
		var __t58 string
		{
			var __t_tag_57 gopurs_runtime.Value = __local_var_26_47.V0
			_ = __t_tag_57
			if __t_tag_57.Type == 9 && __t_tag_57.IntVal == 1358893437 && __t_tag_57.UnsafePtr == nil {
				__t58 = "(Tuple Nil "
				goto end_branch_58
			}
		}
		__t58 = Call_Main___gopurs_cold_branch_16(__local_var_26_47)
	end_branch_58:
		message_28_51 := gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(__t54, gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice(result_4_6.P_errors, BoxRec_Main_1050820681)).StrVal(), ")\x0aActual:   ", __t58), gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_26_47.V1).StrVal(), ")")
		__local_var_29_59 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_51))
		_ = __local_var_29_59
		var __t62 gopurs_runtime.Value
		if (result_27_48) != (true) {
			__t62 = gopurs_runtime.Apply(__local_var_29_59, gopurs_runtime.Value{})
		} else {
			__t62 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_61 := __t62
		_ = _dollar___unused_30_61
		_dollar___unused_30_60 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_51), gopurs_runtime.Bool(result_27_48), gopurs_runtime.Value{})
		_ = _dollar___unused_30_60
		__local_var_31_63 := Call_Main_nativeResult(GRec_Main_595601332{false, []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, (*Constructor_Data_List_Types_Cons[int64])(nil)})
		result_32_64 := (Call_Main___gopurs_localrec_18(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_31_63.V0), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), true)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Get_Main_eqRec1()), "eq"), __local_var_31_63.V1, gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).IntVal) != (0))
		_ = result_32_64
		var __t71 string
		{
			var __t_tag_70 *Constructor_Data_List_Types_Cons[int64] = (*Constructor_Data_List_Types_Cons[int64])(nil)
			_ = __t_tag_70
			if __t_tag_70 == nil {
				__t71 = "Expected: (Tuple Nil "
				goto end_branch_71
			}
		}
		__t71 = Call_Main___gopurs_cold_branch_19()
	end_branch_71:
		var __t75 string
		{
			var __t_tag_74 gopurs_runtime.Value = __local_var_31_63.V0
			_ = __t_tag_74
			if __t_tag_74.Type == 9 && __t_tag_74.IntVal == 1358893437 && __t_tag_74.UnsafePtr == nil {
				__t75 = "(Tuple Nil "
				goto end_branch_75
			}
		}
		__t75 = Call_Main___gopurs_cold_branch_20(__local_var_31_63)
	end_branch_75:
		message_33_67 := gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(__t71, gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).StrVal(), ")\x0aActual:   ", __t75), gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_31_63.V1).StrVal(), ")")
		__local_var_34_76 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_67))
		_ = __local_var_34_76
		var __t79 gopurs_runtime.Value
		if (result_32_64) != (true) {
			__t79 = gopurs_runtime.Apply(__local_var_34_76, gopurs_runtime.Value{})
		} else {
			__t79 = Get_Data_Unit_unit()
		}
		_dollar___unused_35_78 := __t79
		_ = _dollar___unused_35_78
		_dollar___unused_35_77 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_33_67), gopurs_runtime.Bool(result_32_64), gopurs_runtime.Value{})
		_ = _dollar___unused_35_77
		callbackRef_36_80 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(flag_36 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate1(original_3_4, "consumed", gopurs_runtime.Bool((flag_36.IntVal) != (0)))
		}))
		refRd_st_82 := gopurs_runtime.AsEffectRef(callbackRef_36_80)
		refRd_st_82.Mu.Lock()
		refRd_val_82 := refRd_st_82.Val
		refRd_st_82.Mu.Unlock()
		callback_37_81 := refRd_val_82
		__local_var_38_83 := (gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_37_81, gopurs_runtime.Bool(true)), "consumed").IntVal) != (0)
		_ = __local_var_38_83
		var __t85 string
		{
			if __local_var_38_83 {
				__t85 = "Expected: true\x0aActual:   true"
				goto end_branch_85
			}
		}
		{
			__t85 = "Expected: true\x0aActual:   false"
		}
	end_branch_85:
		message_39_84 := __t85
		__local_var_40_86 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_39_84))
		_ = __local_var_40_86
		var __t89 gopurs_runtime.Value
		if (__local_var_38_83) != (true) {
			__t89 = gopurs_runtime.Apply(__local_var_40_86, gopurs_runtime.Value{})
		} else {
			__t89 = Get_Data_Unit_unit()
		}
		_dollar___unused_41_88 := __t89
		_ = _dollar___unused_41_88
		_dollar___unused_41_87 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_39_84), gopurs_runtime.Bool(__local_var_38_83), gopurs_runtime.Value{})
		_ = _dollar___unused_41_87
		__local_var_42_90 := (gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_37_81, gopurs_runtime.Bool(false)), "consumed").IntVal) != (0)
		result_43_91 := (__local_var_42_90) != (true)
		_ = result_43_91
		var __t93 string
		{
			if __local_var_42_90 {
				__t93 = "Expected: false\x0aActual:   true"
				goto end_branch_93
			}
		}
		{
			__t93 = "Expected: false\x0aActual:   false"
		}
	end_branch_93:
		message_44_92 := __t93
		__local_var_45_94 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_92))
		_ = __local_var_45_94
		var __t97 gopurs_runtime.Value
		if (result_43_91) != (true) {
			__t97 = gopurs_runtime.Apply(__local_var_45_94, gopurs_runtime.Value{})
		} else {
			__t97 = Get_Data_Unit_unit()
		}
		_dollar___unused_46_96 := __t97
		_ = _dollar___unused_46_96
		_dollar___unused_46_95 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_44_92), gopurs_runtime.Bool(result_43_91), gopurs_runtime.Value{})
		_ = _dollar___unused_46_95
		__local_var_47_98 := gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_37_81, gopurs_runtime.Bool(true)), "stream")
		__local_var_49_101 := Call_Main___gopurs_localrec_22(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_47_98), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(original_3_4, "stream")), true)
		_ = __local_var_49_101
		var __t106 string
		{
			var __t_tag_105 gopurs_runtime.Value = gopurs_runtime.RecordGet(original_3_4, "stream")
			_ = __t_tag_105
			if __t_tag_105.Type == 9 && __t_tag_105.IntVal == 1358893437 && __t_tag_105.UnsafePtr == nil {
				__t106 = "Expected: Nil\x0aActual:   "
				goto end_branch_106
			}
		}
		{
			listMap_103_fn := Get_Data_Show_showIntImpl()
			_ = listMap_103_fn
			__t106 = gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_103_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(original_3_4, "stream"))
				_ = listMap_103_cur
				var listMap_103_head *Constructor_Data_List_Types_Cons[string]
				var listMap_103_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_103_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_103_sidx int
				listMap_103_scap := 64
				for ; listMap_103_cur != nil; listMap_103_cur = listMap_103_cur.V1 {
					var listMap_103_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_103_sidx) < (len(listMap_103_slab)) {
						listMap_103_node = &listMap_103_slab[listMap_103_sidx]
						listMap_103_sidx++
					} else {
						listMap_103_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_103_scap)
						listMap_103_node = &listMap_103_slab[0]
						listMap_103_sidx = 1
						if listMap_103_scap < 4096 {
							listMap_103_scap <<= 1
						}
					}
					listMap_103_node.Rc = 1
					listMap_103_node.V0 = gopurs_runtime.Apply(listMap_103_fn, listMap_103_cur.V0).StrVal()
					if listMap_103_tail == nil {
						listMap_103_head = listMap_103_node
						listMap_103_tail = listMap_103_node
					} else {
						listMap_103_tail.V1 = listMap_103_node
						listMap_103_tail = listMap_103_node
					}
				}
				return listMap_103_head
			}()), " : Nil)\x0aActual:   ")
		}
	end_branch_106:
		var __t109 string
		{
			if __local_var_47_98.Type == 9 && __local_var_47_98.IntVal == 1358893437 && __local_var_47_98.UnsafePtr == nil {
				__t109 = "Nil"
				goto end_branch_109
			}
		}
		{
			listMap_107_fn := Get_Data_Show_showIntImpl()
			_ = listMap_107_fn
			__t109 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_107_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_47_98)
				_ = listMap_107_cur
				var listMap_107_head *Constructor_Data_List_Types_Cons[string]
				var listMap_107_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_107_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_107_sidx int
				listMap_107_scap := 64
				for ; listMap_107_cur != nil; listMap_107_cur = listMap_107_cur.V1 {
					var listMap_107_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_107_sidx) < (len(listMap_107_slab)) {
						listMap_107_node = &listMap_107_slab[listMap_107_sidx]
						listMap_107_sidx++
					} else {
						listMap_107_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_107_scap)
						listMap_107_node = &listMap_107_slab[0]
						listMap_107_sidx = 1
						if listMap_107_scap < 4096 {
							listMap_107_scap <<= 1
						}
					}
					listMap_107_node.Rc = 1
					listMap_107_node.V0 = gopurs_runtime.Apply(listMap_107_fn, listMap_107_cur.V0).StrVal()
					if listMap_107_tail == nil {
						listMap_107_head = listMap_107_node
						listMap_107_tail = listMap_107_node
					} else {
						listMap_107_tail.V1 = listMap_107_node
						listMap_107_tail = listMap_107_node
					}
				}
				return listMap_107_head
			}()), " : Nil)")
		}
	end_branch_109:
		message_50_102 := gopurs_runtime.ConcatString(__t106, __t109)
		__local_var_51_110 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_102))
		_ = __local_var_51_110
		var __t113 gopurs_runtime.Value
		if (__local_var_49_101) != (true) {
			__t113 = gopurs_runtime.Apply(__local_var_51_110, gopurs_runtime.Value{})
		} else {
			__t113 = Get_Data_Unit_unit()
		}
		_dollar___unused_52_112 := __t113
		_ = _dollar___unused_52_112
		_dollar___unused_52_111 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_50_102), gopurs_runtime.Bool(__local_var_49_101), gopurs_runtime.Value{})
		_ = _dollar___unused_52_111
		__callback_fn_115 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_consumedIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_extraIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_116 := GRec_Main_2218412215{true, "preserved"}
		__callback_fn_117 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_consumedIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_extraIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_118 := GRec_Main_2218412215{true, "preserved"}
		_dollar___unused_53_114 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2218412215) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_116)
			}
			return gopurs_runtime.Apply(__callback_fn_115, BoxRec_Main_2218412215(__callback_arg_116))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2218412215) gopurs_runtime.Value](__callback_fn_115)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_2218412215) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_118)
			}
			return gopurs_runtime.Apply(__callback_fn_117, BoxRec_Main_2218412215(__callback_arg_118))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2218412215) gopurs_runtime.Value](__callback_fn_117)).StrVal())), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_53_114
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main___gopurs_localrec_1(v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_5 bool) bool {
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
		return (v_3 != nil) && ((v1_4 != nil) && (Call_Main___gopurs_localrec_1((v_3).V1, (v1_4).V1, (v2_5) && (((v1_4).V0.IntVal) == ((v_3).V0.IntVal)))))
	}
}

func Call_Main___gopurs_localrec_3(v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_6 bool) bool {
	{
		if (v2_6) != (true) {
			return false
		}
	}
	{
		if v_4 == nil {
			return (v1_5 == nil) && (v2_6)
		}
	}
	{
		return (v_4 != nil) && ((v1_5 != nil) && (Call_Main___gopurs_localrec_3((v_4).V1, (v1_5).V1, (v2_6) && (((v1_5).V0.IntVal) == ((v_4).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_4(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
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

func Call_Main___gopurs_localrec_6(v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_6 bool) bool {
	{
		if (v2_6) != (true) {
			return false
		}
	}
	{
		if v_4 == nil {
			return (v1_5 == nil) && (v2_6)
		}
	}
	{
		return (v_4 != nil) && ((v1_5 != nil) && (Call_Main___gopurs_localrec_6((v_4).V1, (v1_5).V1, (v2_6) && (((v1_5).V0.IntVal) == ((v_4).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_7(cold_arg_0 gopurs_runtime.Value) string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("(Tuple (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0)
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

func Call_Main___gopurs_localrec_9(v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_5 bool) bool {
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
		return (v_3 != nil) && ((v1_4 != nil) && (Call_Main___gopurs_localrec_9((v_3).V1, (v1_4).V1, (v2_5) && (((v1_4).V0.IntVal) == ((v_3).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_10(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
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

func Call_Main_throughCallback(transform_0 gopurs_runtime.Value, original_1 GRec_Main_595601332) GRec_Main_595601332 {
	__callback_fn_0 := transform_0
	__callback_fn_1 := transform_0
	__callback_arg_2 := original_1
	__callback_arg_3 := func(__native_callback func(GRec_Main_595601332) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_2)
		}
		return gopurs_runtime.Apply(__callback_fn_1, BoxRec_Main_595601332(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(GRec_Main_595601332) gopurs_runtime.Value](__callback_fn_1))
	return UnboxRec_Main_595601332(gopurs_runtime.Apply(__callback_fn_0, __callback_arg_3))
}

func Call_Main_setConsumed(row_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordUpdate1(row_0, "consumed", gopurs_runtime.Bool(true))
}

func Call_Main_setConsumed__1062648954(row_0 GRec_Main_2218412215) GRec_Main_2218412215 {
	return func() GRec_Main_2218412215 {
		clone := row_0
		clone.P_consumed = true
		return clone
	}()
}

func Call_Main_nativeResult(state_0 GRec_Main_595601332) struct {
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
} {
	return struct {
		V0 gopurs_runtime.Value
		V1 gopurs_runtime.Value
	}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993(state_0.P_stream))}, gopurs_runtime.BoxTypedSlice(state_0.P_errors, BoxRec_Main_1050820681)}
}

func Call_Main___gopurs_localrec_12(v_15 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_16 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_17 bool) bool {
	{
		if (v2_17) != (true) {
			return false
		}
	}
	{
		if v_15 == nil {
			return (v1_16 == nil) && (v2_17)
		}
	}
	{
		return (v_15 != nil) && ((v1_16 != nil) && (Call_Main___gopurs_localrec_12((v_15).V1, (v1_16).V1, (v2_17) && (((v1_16).V0.IntVal) == ((v_15).V0.IntVal)))))
	}
}

func Call_Main___gopurs_localrec_14(v_28 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_29 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_30 bool) bool {
	{
		if (v2_30) != (true) {
			return false
		}
	}
	{
		if v_28 == nil {
			return (v1_29 == nil) && (v2_30)
		}
	}
	{
		return (v_28 != nil) && ((v1_29 != nil) && (Call_Main___gopurs_localrec_14((v_28).V1, (v1_29).V1, (v2_30) && (((v1_29).V0.IntVal) == ((v_28).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_15(cold_arg_0 GRec_Main_595601332) string {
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
	}()), " : Nil) ")
}

//go:noinline
func Call_Main___gopurs_cold_branch_16(cold_arg_0 struct {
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

func Call_Main___gopurs_localrec_18(v_33 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_34 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_35 bool) bool {
	{
		if (v2_35) != (true) {
			return false
		}
	}
	{
		if v_33 == nil {
			return (v1_34 == nil) && (v2_35)
		}
	}
	{
		return (v_33 != nil) && ((v1_34 != nil) && (Call_Main___gopurs_localrec_18((v_33).V1, (v1_34).V1, (v2_35) && (((v1_34).V0.IntVal) == ((v_33).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_19() string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("Expected: (Tuple (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := (*Constructor_Data_List_Types_Cons[int64])(nil)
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
	}()), " : Nil) ")
}

//go:noinline
func Call_Main___gopurs_cold_branch_20(cold_arg_0 struct {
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

func Call_Main___gopurs_localrec_22(v_49 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_50 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_51 bool) bool {
	{
		if (v2_51) != (true) {
			return false
		}
	}
	{
		if v_49 == nil {
			return (v1_50 == nil) && (v2_51)
		}
	}
	{
		return (v_49 != nil) && ((v1_50 != nil) && (Call_Main___gopurs_localrec_22((v_49).V1, (v1_50).V1, (v2_51) && (((v1_50).V0.IntVal) == ((v_49).V0.IntVal)))))
	}
}

var cache___gopurs_record_keys_Main_23 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("error", "position")

func Get___gopurs_record_keys_Main_23() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_23
}

var cache___gopurs_record_keys_Main_24 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("consumed", "extra")

func Get___gopurs_record_keys_Main_24() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_24
}

var cache___gopurs_record_keys_Main_25 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("consumed", "errors", "stream")

func Get___gopurs_record_keys_Main_25() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_25
}

var cache___gopurs_record_keys_Main_26 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("column", "line")

func Get___gopurs_record_keys_Main_26() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_26
}

func Rebox_Main_1088884149_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_595601332]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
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

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_1829442467_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2450374787_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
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

func Rebox_Main_3351995458_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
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

func Rebox_Main_3704040722_849153993(in *Constructor_Data_List_Types_Cons[int64]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = Rebox_Main_3704040722_849153993(in.V1)
	return out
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

func UnboxRec_Main_2218412215(orig gopurs_runtime.Value) GRec_Main_2218412215 {
	_ = orig
	clone := struct {
		P_consumed bool
		P_extra    string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_24() || (recordProjection_keys != nil && recordProjection_keys.K0 == "consumed" && recordProjection_keys.K1 == "extra") {
			clone.P_consumed = (recordProjection_value0.IntVal) != (0)
			clone.P_extra = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_consumed = (gopurs_runtime.RecordGet(orig, "consumed").IntVal) != (0)
	clone.P_extra = gopurs_runtime.RecordGet(orig, "extra").StrVal()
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_26() || (recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line") {
			clone.P_column = recordProjection_value0
			clone.P_line = recordProjection_value1
			return clone
		}
	}
	clone.P_column = gopurs_runtime.RecordGet(orig, "column").IntVal
	clone.P_line = gopurs_runtime.RecordGet(orig, "line").IntVal
	return clone
}

func UnboxRec_Main_595601332(orig gopurs_runtime.Value) GRec_Main_595601332 {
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
		P_stream *Constructor_Data_List_Types_Cons[int64]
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
	clone.P_stream = Rebox_Main_849153993_3704040722(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "stream")))
	return clone
}

func BoxRec_Main_1050820681(orig GRec_Main_1050820681) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Str(orig.P_error), BoxRec_Main_3162655302(orig.P_position))
}

func BoxRec_Main_2218412215(orig GRec_Main_2218412215) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_4, gopurs_runtime.Bool(orig.P_consumed), gopurs_runtime.Str(orig.P_extra))
}

func BoxRec_Main_3162655302(orig GRec_Main_3162655302) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_5, gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line))
}

func BoxRec_Main_595601332(orig GRec_Main_595601332) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_6, gopurs_runtime.Bool(orig.P_consumed), gopurs_runtime.BoxTypedSlice(orig.P_errors, BoxRec_Main_1050820681), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993(orig.P_stream))})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("eq")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("show")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys2("error", "position")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys2("consumed", "extra")

var GopursRecordKeys_4d61696e_5 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordKeys_4d61696e_6 = gopurs_runtime.InternRecordKeys3("consumed", "errors", "stream")
