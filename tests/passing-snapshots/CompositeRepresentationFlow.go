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
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 1358893437 && v_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_0
				}
			}
			__t0 = Call_Main___gopurs_cold_branch_4(v_0)
		end_branch_0:
			return __t0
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
			var __t1 string
			{
				var __t_tag_0 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0
				_ = __t_tag_0
				if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 1358893437 && __t_tag_0.UnsafePtr == nil {
					__t1 = "(Tuple Nil "
					goto end_branch_1
				}
			}
			__t1 = Call_Main___gopurs_cold_branch_7(v_0)
		end_branch_1:
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(__t1, gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V1).StrVal(), ")"))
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
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 1358893437 && v_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_0
				}
			}
			__t0 = Call_Main___gopurs_cold_branch_10(v_0)
		end_branch_0:
			return __t0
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
		__native_fn_4 := func(state_0 GRec_Main_595601332) gopurs_runtime.Value {
			__local_var_1_1 := state_0.P_errors
			result_2_2 := gopurs_runtime.STArrayThawTyped[GRec_Main_1050820681](__local_var_1_1, func(_stElem GRec_Main_1050820681) gopurs_runtime.Value {
				return BoxRec_Main_1050820681(_stElem)
			})
			_dollar___unused_3_3 := gopurs_runtime.STArrayPushTyped[GRec_Main_1050820681](result_2_2, GRec_Main_1050820681{"λ😀", GRec_Main_3162655302{int64(-2147483648), int64(2147483647)}}, func(_stElem GRec_Main_1050820681) gopurs_runtime.Value {
				return BoxRec_Main_1050820681(_stElem)
			})
			_ = _dollar___unused_3_3
			return BoxRec_Main_595601332(func() GRec_Main_595601332 {
				clone := state_0
				clone.P_consumed = true
				clone.P_errors = func() []GRec_Main_1050820681 {
					_ua_src := gopurs_runtime.STArrayUnsafeFreeze(result_2_2)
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
				return clone
			}())
		}
		transformRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(state_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return __native_fn_4(UnboxRec_Main_595601332(state_0))
		}), __native_fn_4))
		refRd_st_6 := gopurs_runtime.AsEffectRef(transformRef_1_0)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		transform_2_5 := refRd_val_6
		originalRef_3_7 := gopurs_runtime.NewEffectRef(BoxRec_Main_595601332(GRec_Main_595601332{false, []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (&Constructor_Data_List_Types_Cons[int64]{1, int64(9), (*Constructor_Data_List_Types_Cons[int64])(nil)})})}))
		refRd_st_9 := gopurs_runtime.AsEffectRef(originalRef_3_7)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		original_4_8 := refRd_val_9
		result_5_10 := Call_Main_throughCallback(transform_2_5, UnboxRec_Main_595601332(original_4_8))
		__local_var_6_11 := int64(len(result_5_10.P_errors))
		result_7_12 := (__local_var_6_11) == (int64(2))
		_ = result_7_12
		message_8_13 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_11))
		__local_var_9_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_8_13))
		_ = __local_var_9_14
		var __t17 gopurs_runtime.Value
		if (result_7_12) != (true) {
			__t17 = gopurs_runtime.Apply(__local_var_9_14, gopurs_runtime.Value{})
		} else {
			__t17 = Get_Data_Unit_unit()
		}
		_dollar___unused_10_16 := __t17
		_ = _dollar___unused_10_16
		__ffi_effect_arg_19 := message_8_13
		__ffi_effect_arg_20 := result_7_12
		_dollar___unused_10_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_ = _dollar___unused_10_15
		var __t22 string
		{
			if result_5_10.P_consumed {
				__t22 = "Expected: true\x0aActual:   true"
				goto end_branch_22
			}
		}
		{
			__t22 = "Expected: true\x0aActual:   false"
		}
	end_branch_22:
		message_11_21 := __t22
		__local_var_12_23 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_21))
		_ = __local_var_12_23
		var __t26 gopurs_runtime.Value
		if (result_5_10.P_consumed) != (true) {
			__t26 = gopurs_runtime.Apply(__local_var_12_23, gopurs_runtime.Value{})
		} else {
			__t26 = Get_Data_Unit_unit()
		}
		_dollar___unused_13_25 := __t26
		_ = _dollar___unused_13_25
		__ffi_effect_arg_28 := message_11_21
		__ffi_effect_arg_29 := result_5_10.P_consumed
		_dollar___unused_13_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _dollar___unused_13_24
		refRd_st_31 := gopurs_runtime.AsEffectRef(originalRef_3_7)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		preserved_14_30 := refRd_val_31
		result_15_32 := (((gopurs_runtime.RecordGet(preserved_14_30, "consumed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(original_4_8, "consumed").IntVal) != (0))) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Get_Main_eqRec1()), "eq"), gopurs_runtime.RecordGet(preserved_14_30, "errors"), gopurs_runtime.RecordGet(original_4_8, "errors")).IntVal) != (0)) && (Call_Main___gopurs_localrec_12(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(preserved_14_30, "stream")), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(original_4_8, "stream")), true)))
		_ = result_15_32
		__callback_fn_36 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_consumedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_errorsIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_streamIsSymbol(), Get_Main_showList()), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_37 := original_4_8
		__callback_fn_38 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_consumedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_errorsIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_streamIsSymbol(), Get_Main_showList()), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_39 := preserved_14_30
		message_16_35 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_36, __callback_arg_37).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_38, __callback_arg_39).StrVal())
		__local_var_17_40 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_16_35))
		_ = __local_var_17_40
		var __t43 gopurs_runtime.Value
		if (result_15_32) != (true) {
			__t43 = gopurs_runtime.Apply(__local_var_17_40, gopurs_runtime.Value{})
		} else {
			__t43 = Get_Data_Unit_unit()
		}
		_dollar___unused_18_42 := __t43
		_ = _dollar___unused_18_42
		__ffi_effect_arg_45 := message_16_35
		__ffi_effect_arg_46 := result_15_32
		_dollar___unused_18_41 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_45, __ffi_effect_arg_46)
		_ = _dollar___unused_18_41
		result_19_47 := ((gopurs_runtime.RecordGet(original_4_8, "consumed").IntVal) != (0)) != (true)
		_ = result_19_47
		var __t49 string
		{
			if (gopurs_runtime.RecordGet(original_4_8, "consumed").IntVal) != (0) {
				__t49 = "Expected: false\x0aActual:   true"
				goto end_branch_49
			}
		}
		{
			__t49 = "Expected: false\x0aActual:   false"
		}
	end_branch_49:
		message_20_48 := __t49
		__local_var_21_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_48))
		_ = __local_var_21_50
		var __t53 gopurs_runtime.Value
		if (result_19_47) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_21_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_dollar___unused_22_52 := __t53
		_ = _dollar___unused_22_52
		__ffi_effect_arg_55 := message_20_48
		__ffi_effect_arg_56 := result_19_47
		_dollar___unused_22_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _dollar___unused_22_51
		result_23_57 := (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Get_Main_eqRec1()), "eq"), gopurs_runtime.RecordGet(original_4_8, "errors"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).IntVal) != (0)
		_ = result_23_57
		message_24_58 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.RecordGet(original_4_8, "errors")).StrVal())
		__local_var_25_59 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_58))
		_ = __local_var_25_59
		var __t62 gopurs_runtime.Value
		if (result_23_57) != (true) {
			__t62 = gopurs_runtime.Apply(__local_var_25_59, gopurs_runtime.Value{})
		} else {
			__t62 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_61 := __t62
		_ = _dollar___unused_26_61
		__ffi_effect_arg_64 := message_24_58
		__ffi_effect_arg_65 := result_23_57
		_dollar___unused_26_60 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_64, __ffi_effect_arg_65)
		_ = _dollar___unused_26_60
		__local_var_27_66 := Call_Main_nativeResult(result_5_10)
		result_28_67 := (Call_Main___gopurs_localrec_14(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_27_66.V0), Rebox_Main_3704040722_849153993(result_5_10.P_stream), true)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Get_Main_eqRec1()), "eq"), __local_var_27_66.V1, gopurs_runtime.BoxTypedSlice(result_5_10.P_errors, BoxRec_Main_1050820681)).IntVal) != (0))
		_ = result_28_67
		var __t71 string
		{
			if result_5_10.P_stream == nil {
				__t71 = "Expected: (Tuple Nil "
				goto end_branch_71
			}
		}
		__t71 = Call_Main___gopurs_cold_branch_15(result_5_10)
	end_branch_71:
		var __t73 string
		{
			var __t_tag_72 gopurs_runtime.Value = __local_var_27_66.V0
			_ = __t_tag_72
			if __t_tag_72.Type == 9 && __t_tag_72.IntVal == 1358893437 && __t_tag_72.UnsafePtr == nil {
				__t73 = "(Tuple Nil "
				goto end_branch_73
			}
		}
		__t73 = Call_Main___gopurs_cold_branch_16(__local_var_27_66)
	end_branch_73:
		message_29_70 := gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(__t71, gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice(result_5_10.P_errors, BoxRec_Main_1050820681)).StrVal(), ")\x0aActual:   ", __t73), gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_27_66.V1).StrVal(), ")")
		__local_var_30_74 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_70))
		_ = __local_var_30_74
		var __t77 gopurs_runtime.Value
		if (result_28_67) != (true) {
			__t77 = gopurs_runtime.Apply(__local_var_30_74, gopurs_runtime.Value{})
		} else {
			__t77 = Get_Data_Unit_unit()
		}
		_dollar___unused_31_76 := __t77
		_ = _dollar___unused_31_76
		__ffi_effect_arg_79 := message_29_70
		__ffi_effect_arg_80 := result_28_67
		_dollar___unused_31_75 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_79, __ffi_effect_arg_80)
		_ = _dollar___unused_31_75
		__local_var_32_81 := Call_Main_nativeResult(GRec_Main_595601332{false, []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, (*Constructor_Data_List_Types_Cons[int64])(nil)})
		result_33_82 := (Call_Main___gopurs_localrec_18(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_32_81.V0), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), true)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Get_Main_eqRec1()), "eq"), __local_var_32_81.V1, gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).IntVal) != (0))
		_ = result_33_82
		var __t87 string
		{
			var __t_tag_86 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
			_ = __t_tag_86
			if __t_tag_86 == nil {
				__t87 = "Expected: (Tuple Nil "
				goto end_branch_87
			}
		}
		__t87 = Call_Main___gopurs_cold_branch_19()
	end_branch_87:
		var __t89 string
		{
			var __t_tag_88 gopurs_runtime.Value = __local_var_32_81.V0
			_ = __t_tag_88
			if __t_tag_88.Type == 9 && __t_tag_88.IntVal == 1358893437 && __t_tag_88.UnsafePtr == nil {
				__t89 = "(Tuple Nil "
				goto end_branch_89
			}
		}
		__t89 = Call_Main___gopurs_cold_branch_20(__local_var_32_81)
	end_branch_89:
		message_34_85 := gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(__t87, gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).StrVal(), ")\x0aActual:   ", __t89), gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_32_81.V1).StrVal(), ")")
		__local_var_35_90 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_34_85))
		_ = __local_var_35_90
		var __t93 gopurs_runtime.Value
		if (result_33_82) != (true) {
			__t93 = gopurs_runtime.Apply(__local_var_35_90, gopurs_runtime.Value{})
		} else {
			__t93 = Get_Data_Unit_unit()
		}
		_dollar___unused_36_92 := __t93
		_ = _dollar___unused_36_92
		__ffi_effect_arg_95 := message_34_85
		__ffi_effect_arg_96 := result_33_82
		_dollar___unused_36_91 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_95, __ffi_effect_arg_96)
		_ = _dollar___unused_36_91
		callbackRef_37_97 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(flag_37 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate1(original_4_8, "consumed", gopurs_runtime.Bool((flag_37.IntVal) != (0)))
		}))
		refRd_st_99 := gopurs_runtime.AsEffectRef(callbackRef_37_97)
		refRd_st_99.Mu.Lock()
		refRd_val_99 := refRd_st_99.Val
		refRd_st_99.Mu.Unlock()
		callback_38_98 := refRd_val_99
		__local_var_39_100 := (gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_38_98, gopurs_runtime.Bool(true)), "consumed").IntVal) != (0)
		_ = __local_var_39_100
		var __t102 string
		{
			if __local_var_39_100 {
				__t102 = "Expected: true\x0aActual:   true"
				goto end_branch_102
			}
		}
		{
			__t102 = "Expected: true\x0aActual:   false"
		}
	end_branch_102:
		message_40_101 := __t102
		__local_var_41_103 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_40_101))
		_ = __local_var_41_103
		var __t106 gopurs_runtime.Value
		if (__local_var_39_100) != (true) {
			__t106 = gopurs_runtime.Apply(__local_var_41_103, gopurs_runtime.Value{})
		} else {
			__t106 = Get_Data_Unit_unit()
		}
		_dollar___unused_42_105 := __t106
		_ = _dollar___unused_42_105
		__ffi_effect_arg_108 := message_40_101
		__ffi_effect_arg_109 := __local_var_39_100
		_dollar___unused_42_104 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_108, __ffi_effect_arg_109)
		_ = _dollar___unused_42_104
		__local_var_43_110 := (gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_38_98, gopurs_runtime.Bool(false)), "consumed").IntVal) != (0)
		result_44_111 := (__local_var_43_110) != (true)
		_ = result_44_111
		var __t113 string
		{
			if __local_var_43_110 {
				__t113 = "Expected: false\x0aActual:   true"
				goto end_branch_113
			}
		}
		{
			__t113 = "Expected: false\x0aActual:   false"
		}
	end_branch_113:
		message_45_112 := __t113
		__local_var_46_114 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_112))
		_ = __local_var_46_114
		var __t117 gopurs_runtime.Value
		if (result_44_111) != (true) {
			__t117 = gopurs_runtime.Apply(__local_var_46_114, gopurs_runtime.Value{})
		} else {
			__t117 = Get_Data_Unit_unit()
		}
		_dollar___unused_47_116 := __t117
		_ = _dollar___unused_47_116
		__ffi_effect_arg_119 := message_45_112
		__ffi_effect_arg_120 := result_44_111
		_dollar___unused_47_115 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_119, __ffi_effect_arg_120)
		_ = _dollar___unused_47_115
		__local_var_48_121 := gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_38_98, gopurs_runtime.Bool(true)), "stream")
		__local_var_50_124 := Call_Main___gopurs_localrec_22(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_48_121), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(original_4_8, "stream")), true)
		_ = __local_var_50_124
		var __t129 string
		{
			var __t_tag_126 gopurs_runtime.Value = gopurs_runtime.RecordGet(original_4_8, "stream")
			_ = __t_tag_126
			if __t_tag_126.Type == 9 && __t_tag_126.IntVal == 1358893437 && __t_tag_126.UnsafePtr == nil {
				__t129 = "Expected: Nil\x0aActual:   "
				goto end_branch_129
			}
		}
		{
			listMap_127_fn := Get_Data_Show_showIntImpl()
			_ = listMap_127_fn
			__t129 = gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_127_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(original_4_8, "stream"))
				_ = listMap_127_cur
				var listMap_127_head *Constructor_Data_List_Types_Cons[string]
				var listMap_127_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_127_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_127_sidx int
				listMap_127_scap := 64
				for ; listMap_127_cur != nil; listMap_127_cur = listMap_127_cur.V1 {
					var listMap_127_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_127_sidx) < (len(listMap_127_slab)) {
						listMap_127_node = &listMap_127_slab[listMap_127_sidx]
						listMap_127_sidx++
					} else {
						listMap_127_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_127_scap)
						listMap_127_node = &listMap_127_slab[0]
						listMap_127_sidx = 1
						if listMap_127_scap < 4096 {
							listMap_127_scap <<= 1
						}
					}
					listMap_127_node.Rc = 1
					listMap_127_node.V0 = gopurs_runtime.Apply(listMap_127_fn, listMap_127_cur.V0).StrVal()
					if listMap_127_tail == nil {
						listMap_127_head = listMap_127_node
						listMap_127_tail = listMap_127_node
					} else {
						listMap_127_tail.V1 = listMap_127_node
						listMap_127_tail = listMap_127_node
					}
				}
				return listMap_127_head
			}()), " : Nil)\x0aActual:   ")
		}
	end_branch_129:
		var __t132 string
		{
			if __local_var_48_121.Type == 9 && __local_var_48_121.IntVal == 1358893437 && __local_var_48_121.UnsafePtr == nil {
				__t132 = "Nil"
				goto end_branch_132
			}
		}
		{
			listMap_130_fn := Get_Data_Show_showIntImpl()
			_ = listMap_130_fn
			__t132 = gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
				listMap_130_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_48_121)
				_ = listMap_130_cur
				var listMap_130_head *Constructor_Data_List_Types_Cons[string]
				var listMap_130_tail *Constructor_Data_List_Types_Cons[string]
				var listMap_130_slab []Constructor_Data_List_Types_Cons[string]
				var listMap_130_sidx int
				listMap_130_scap := 64
				for ; listMap_130_cur != nil; listMap_130_cur = listMap_130_cur.V1 {
					var listMap_130_node *Constructor_Data_List_Types_Cons[string]
					if (listMap_130_sidx) < (len(listMap_130_slab)) {
						listMap_130_node = &listMap_130_slab[listMap_130_sidx]
						listMap_130_sidx++
					} else {
						listMap_130_slab = make([]Constructor_Data_List_Types_Cons[string], listMap_130_scap)
						listMap_130_node = &listMap_130_slab[0]
						listMap_130_sidx = 1
						if listMap_130_scap < 4096 {
							listMap_130_scap <<= 1
						}
					}
					listMap_130_node.Rc = 1
					listMap_130_node.V0 = gopurs_runtime.Apply(listMap_130_fn, listMap_130_cur.V0).StrVal()
					if listMap_130_tail == nil {
						listMap_130_head = listMap_130_node
						listMap_130_tail = listMap_130_node
					} else {
						listMap_130_tail.V1 = listMap_130_node
						listMap_130_tail = listMap_130_node
					}
				}
				return listMap_130_head
			}()), " : Nil)")
		}
	end_branch_132:
		message_51_125 := gopurs_runtime.ConcatString(__t129, __t132)
		__local_var_52_133 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_51_125))
		_ = __local_var_52_133
		var __t136 gopurs_runtime.Value
		if (__local_var_50_124) != (true) {
			__t136 = gopurs_runtime.Apply(__local_var_52_133, gopurs_runtime.Value{})
		} else {
			__t136 = Get_Data_Unit_unit()
		}
		_dollar___unused_53_135 := __t136
		_ = _dollar___unused_53_135
		__ffi_effect_arg_138 := message_51_125
		__ffi_effect_arg_139 := __local_var_50_124
		_dollar___unused_53_134 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_138, __ffi_effect_arg_139)
		_ = _dollar___unused_53_134
		__callback_fn_141 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_consumedIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_extraIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_142 := GRec_Main_2218412215{true, "preserved"}
		__callback_fn_143 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_consumedIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_extraIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_144 := GRec_Main_2218412215{true, "preserved"}
		__ffi_effect_arg_145 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2218412215) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_142)
			}
			return gopurs_runtime.Apply(__callback_fn_141, BoxRec_Main_2218412215(__callback_arg_142))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2218412215) gopurs_runtime.Value](__callback_fn_141)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_2218412215) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_144)
			}
			return gopurs_runtime.Apply(__callback_fn_143, BoxRec_Main_2218412215(__callback_arg_144))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2218412215) gopurs_runtime.Value](__callback_fn_143)).StrVal())
		__ffi_effect_arg_146 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_145, __ffi_effect_arg_146)
		__ffi_effect_arg_148 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_148)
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

func Call_Main___gopurs_localrec_12(v_16 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_17 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_18 bool) bool {
	{
		if (v2_18) != (true) {
			return false
		}
	}
	{
		if v_16 == nil {
			return (v1_17 == nil) && (v2_18)
		}
	}
	{
		return (v_16 != nil) && ((v1_17 != nil) && (Call_Main___gopurs_localrec_12((v_16).V1, (v1_17).V1, (v2_18) && (((v1_17).V0.IntVal) == ((v_16).V0.IntVal)))))
	}
}

func Call_Main___gopurs_localrec_14(v_29 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_30 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_31 bool) bool {
	{
		if (v2_31) != (true) {
			return false
		}
	}
	{
		if v_29 == nil {
			return (v1_30 == nil) && (v2_31)
		}
	}
	{
		return (v_29 != nil) && ((v1_30 != nil) && (Call_Main___gopurs_localrec_14((v_29).V1, (v1_30).V1, (v2_31) && (((v1_30).V0.IntVal) == ((v_29).V0.IntVal)))))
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

func Call_Main___gopurs_localrec_18(v_34 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_35 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_36 bool) bool {
	{
		if (v2_36) != (true) {
			return false
		}
	}
	{
		if v_34 == nil {
			return (v1_35 == nil) && (v2_36)
		}
	}
	{
		return (v_34 != nil) && ((v1_35 != nil) && (Call_Main___gopurs_localrec_18((v_34).V1, (v1_35).V1, (v2_36) && (((v1_35).V0.IntVal) == ((v_34).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_19() string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("Expected: (Tuple (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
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

func Call_Main___gopurs_localrec_22(v_50 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_51 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_52 bool) bool {
	{
		if (v2_52) != (true) {
			return false
		}
	}
	{
		if v_50 == nil {
			return (v1_51 == nil) && (v2_52)
		}
	}
	{
		return (v_50 != nil) && ((v1_51 != nil) && (Call_Main___gopurs_localrec_22((v_50).V1, (v1_51).V1, (v2_52) && (((v1_51).V0.IntVal) == ((v_50).V0.IntVal)))))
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
