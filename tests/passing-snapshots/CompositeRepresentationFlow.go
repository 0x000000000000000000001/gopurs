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

type GRec_Main_1986718638 = struct {
	P_actual   *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
	P_expected *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
}

type GRec_Main_2218412215 = struct {
	P_consumed bool
	P_extra    string
}

type GRec_Main_3162655302 = struct {
	P_column int64
	P_line   int64
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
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
			}{gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})))))}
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
		cache_Main_showArray1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3440745262_1386611502((&Constructor_Data_Show_Show[[]GRec_Main_1050820681]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})))))})))}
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
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(__t3, gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})))), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V1).StrVal(), ")"))
		})})))}
	})
	return cache_Main_showTuple
}

var cache_Main_eqList1 gopurs_runtime.Value
var once_Main_eqList1 sync.Once

func Get_Main_eqList1() gopurs_runtime.Value {
	once_Main_eqList1.Do(func() {
		cache_Main_eqList1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2058105753_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[int64]]{1, gopurs_runtime.Func2(func(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main___gopurs_localrec_9(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_1), true))
		})})))}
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

var cache_Main_eqRec3 gopurs_runtime.Value
var once_Main_eqRec3 sync.Once

func Get_Main_eqRec3() gopurs_runtime.Value {
	once_Main_eqRec3.Do(func() {
		cache_Main_eqRec3 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_4229310390_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_2218412215]{1, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_0, "consumed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_1, "consumed").IntVal) != (0))) && ((gopurs_runtime.RecordGet(ra_0, "extra").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "extra").StrVal())))
		})})))}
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
		__local_var_0_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(state_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate2(state_0, "consumed", gopurs_runtime.Bool(true), "errors", gopurs_runtime.MapBoxSlice(Call_Data_Array_snoc__1021931931(func() []struct {
				P_error    string
				P_position struct {
					P_column int64
					P_line   int64
				}
			} {
				arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(state_0, "errors"))
				unboxed := make([]struct {
					P_error    string
					P_position struct {
						P_column int64
						P_line   int64
					}
				}, len(arr))
				for i, v := range arr {
					unboxed[i] = UnboxRec_Main_1050820681(v)
				}
				return unboxed
			}(), GRec_Main_1050820681{"λ😀", GRec_Main_3162655302{int64(-2147483648), int64(2147483647)}}), BoxRec_Main_1050820681))
		}), func(state_0 GRec_Main_595601332) gopurs_runtime.Value {
			return BoxRec_Main_595601332(func() GRec_Main_595601332 {
				clone := state_0
				clone.P_consumed = true
				clone.P_errors = Call_Data_Array_snoc__1021931931(state_0.P_errors, GRec_Main_1050820681{"λ😀", GRec_Main_3162655302{int64(-2147483648), int64(2147483647)}})
				return clone
			}())
		}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(__local_var_0_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		__local_var_1_1 := refRd_val_2
		__local_var_2_3 := gopurs_runtime.NewEffectRef(BoxRec_Main_595601332(GRec_Main_595601332{false, []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, (&Constructor_Data_List_Types_Cons[int64]{1, int64(7), (&Constructor_Data_List_Types_Cons[int64]{1, int64(9), (*Constructor_Data_List_Types_Cons[int64])(nil)})})}))
		refRd_st_5 := gopurs_runtime.AsEffectRef(__local_var_2_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		__local_var_3_4 := refRd_val_5
		result_4_6 := Call_Main_throughCallback(__local_var_1_1, UnboxRec_Main_595601332(__local_var_3_4))
		__local_var_5_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", struct {
			P_actual   int64
			P_expected int64
		}{int64(len(result_4_6.P_errors)), int64(2)}), gopurs_runtime.Value{})
		_ = __local_var_5_7
		__local_var_6_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{result_4_6.P_consumed, true}), gopurs_runtime.Value{})
		_ = __local_var_6_8
		refRd_st_10 := gopurs_runtime.AsEffectRef(__local_var_2_3)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		__local_var_7_9 := refRd_val_10
		__local_var_8_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___653723199("", struct {
			P_actual   GRec_Main_595601332
			P_expected GRec_Main_595601332
		}{UnboxRec_Main_595601332(__local_var_7_9), UnboxRec_Main_595601332(__local_var_3_4)}), gopurs_runtime.Value{})
		_ = __local_var_8_11
		__local_var_9_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.RecordGet(__local_var_3_4, "consumed").IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_9_12
		__local_var_10_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___589516678("", struct {
			P_actual   []GRec_Main_1050820681
			P_expected []GRec_Main_1050820681
		}{func() []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		} {
			arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(__local_var_3_4, "errors"))
			unboxed := make([]struct {
				P_error    string
				P_position struct {
					P_column int64
					P_line   int64
				}
			}, len(arr))
			for i, v := range arr {
				unboxed[i] = UnboxRec_Main_1050820681(v)
			}
			return unboxed
		}(), []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}}), gopurs_runtime.Value{})
		_ = __local_var_10_13
		__local_var_11_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___52110342("", GRec_Main_1986718638{func() *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
			_v := Call_Main_nativeResult(result_4_6)
			return &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{Rc: 1, V0: _v.V0, V1: _v.V1}
		}(), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993(result_4_6.P_stream))}, gopurs_runtime.MapBoxSlice(result_4_6.P_errors, BoxRec_Main_1050820681)})}), gopurs_runtime.Value{})
		_ = __local_var_11_14
		__local_var_12_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___52110342("", GRec_Main_1986718638{func() *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
			_v := Call_Main_nativeResult(struct {
				P_consumed bool
				P_errors   []struct {
					P_error    string
					P_position struct {
						P_column int64
						P_line   int64
					}
				}
				P_stream *Constructor_Data_List_Types_Cons[int64]
			}{false, []struct {
				P_error    string
				P_position struct {
					P_column int64
					P_line   int64
				}
			}{}, (*Constructor_Data_List_Types_Cons[int64])(nil)})
			return &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{Rc: 1, V0: _v.V0, V1: _v.V1}
		}(), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}, gopurs_runtime.MapBoxSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)})}), gopurs_runtime.Value{})
		_ = __local_var_12_15
		__local_var_13_16 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(flag_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate1(__local_var_3_4, "consumed", gopurs_runtime.Bool((flag_13.IntVal) != (0)))
		}))
		refRd_st_18 := gopurs_runtime.AsEffectRef(__local_var_13_16)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		__local_var_14_17 := refRd_val_18
		__local_var_15_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.RecordGet(gopurs_runtime.Apply(__local_var_14_17, gopurs_runtime.Bool(true)), "consumed").IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = __local_var_15_19
		__local_var_16_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2660340401("", GRec_Main_4106090606{(gopurs_runtime.RecordGet(gopurs_runtime.Apply(__local_var_14_17, gopurs_runtime.Bool(false)), "consumed").IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = __local_var_16_20
		__local_var_17_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1708328774("", struct {
			P_actual   *Constructor_Data_List_Types_Cons[int64]
			P_expected *Constructor_Data_List_Types_Cons[int64]
		}{Rebox_Main_849153993_3704040722(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(gopurs_runtime.Apply(__local_var_14_17, gopurs_runtime.Bool(true)), "stream"))), Rebox_Main_849153993_3704040722(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(__local_var_3_4, "stream")))}), gopurs_runtime.Value{})
		_ = __local_var_17_21
		__local_var_18_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1820812159("", struct {
			P_actual   GRec_Main_2218412215
			P_expected GRec_Main_2218412215
		}{GRec_Main_2218412215{true, "preserved"}, GRec_Main_2218412215{true, "preserved"}}), gopurs_runtime.Value{})
		_ = __local_var_18_22
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main___gopurs_localrec_1(v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_5 bool) bool {
	var __t1 bool
	{
		if (v2_5) != (true) {
			__t1 = false
			goto end_branch_1
		}
	}
	{
		if v_3 == nil {
			__t1 = (v1_4 == nil) && (v2_5)
			goto end_branch_1
		}
	}
	{
		__t1 = (v_3 != nil) && ((v1_4 != nil) && (Call_Main___gopurs_localrec_1((v_3).V1, (v1_4).V1, (v2_5) && (((v1_4).V0.IntVal) == ((v_3).V0.IntVal)))))
	}
end_branch_1:
	return __t1
}

func Call_Main___gopurs_localrec_3(v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_6 bool) bool {
	var __t2 bool
	{
		if (v2_6) != (true) {
			__t2 = false
			goto end_branch_2
		}
	}
	{
		if v_4 == nil {
			__t2 = (v1_5 == nil) && (v2_6)
			goto end_branch_2
		}
	}
	{
		__t2 = (v_4 != nil) && ((v1_5 != nil) && (Call_Main___gopurs_localrec_3((v_4).V1, (v1_5).V1, (v2_6) && (((v1_5).V0.IntVal) == ((v_4).V0.IntVal)))))
	}
end_branch_2:
	return __t2
}

//go:noinline
func Call_Main___gopurs_cold_branch_4(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", Rebox_Main_849153993_128126966(func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](cold_arg_0)
		_ = listMap_0_cur
		var listMap_0_head *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_slab []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_sidx int
		listMap_0_scap := 64
		for ; listMap_0_cur != nil; listMap_0_cur = listMap_0_cur.V1 {
			var listMap_0_node *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			if (listMap_0_sidx) < (len(listMap_0_slab)) {
				listMap_0_node = &listMap_0_slab[listMap_0_sidx]
				listMap_0_sidx++
			} else {
				listMap_0_slab = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], listMap_0_scap)
				listMap_0_node = &listMap_0_slab[0]
				listMap_0_sidx = 1
				if listMap_0_scap < 4096 {
					listMap_0_scap <<= 1
				}
			}
			listMap_0_node.Rc = 1
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, listMap_0_cur.V0)
			if listMap_0_tail == nil {
				listMap_0_head = listMap_0_node
				listMap_0_tail = listMap_0_node
			} else {
				listMap_0_tail.V1 = listMap_0_node
				listMap_0_tail = listMap_0_node
			}
		}
		return listMap_0_head
	}())), " : Nil)"))
}

func Call_Main___gopurs_localrec_6(v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_6 bool) bool {
	var __t2 bool
	{
		if (v2_6) != (true) {
			__t2 = false
			goto end_branch_2
		}
	}
	{
		if v_4 == nil {
			__t2 = (v1_5 == nil) && (v2_6)
			goto end_branch_2
		}
	}
	{
		__t2 = (v_4 != nil) && ((v1_5 != nil) && (Call_Main___gopurs_localrec_6((v_4).V1, (v1_5).V1, (v2_6) && (((v1_5).V0.IntVal) == ((v_4).V0.IntVal)))))
	}
end_branch_2:
	return __t2
}

//go:noinline
func Call_Main___gopurs_cold_branch_7(cold_arg_0 gopurs_runtime.Value) string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("(Tuple (", Call_Data_Foldable_intercalate__211762506(" : ", Rebox_Main_849153993_128126966(func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0)
		_ = listMap_0_cur
		var listMap_0_head *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_slab []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_sidx int
		listMap_0_scap := 64
		for ; listMap_0_cur != nil; listMap_0_cur = listMap_0_cur.V1 {
			var listMap_0_node *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			if (listMap_0_sidx) < (len(listMap_0_slab)) {
				listMap_0_node = &listMap_0_slab[listMap_0_sidx]
				listMap_0_sidx++
			} else {
				listMap_0_slab = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], listMap_0_scap)
				listMap_0_node = &listMap_0_slab[0]
				listMap_0_sidx = 1
				if listMap_0_scap < 4096 {
					listMap_0_scap <<= 1
				}
			}
			listMap_0_node.Rc = 1
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, listMap_0_cur.V0)
			if listMap_0_tail == nil {
				listMap_0_head = listMap_0_node
				listMap_0_tail = listMap_0_node
			} else {
				listMap_0_tail.V1 = listMap_0_node
				listMap_0_tail = listMap_0_node
			}
		}
		return listMap_0_head
	}())), " : Nil) ")
}

func Call_Main___gopurs_localrec_9(v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v2_5 bool) bool {
	var __t1 bool
	{
		if (v2_5) != (true) {
			__t1 = false
			goto end_branch_1
		}
	}
	{
		if v_3 == nil {
			__t1 = (v1_4 == nil) && (v2_5)
			goto end_branch_1
		}
	}
	{
		__t1 = (v_3 != nil) && ((v1_4 != nil) && (Call_Main___gopurs_localrec_9((v_3).V1, (v1_4).V1, (v2_5) && (((v1_4).V0.IntVal) == ((v_3).V0.IntVal)))))
	}
end_branch_1:
	return __t1
}

//go:noinline
func Call_Main___gopurs_cold_branch_10(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", Rebox_Main_849153993_128126966(func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](cold_arg_0)
		_ = listMap_0_cur
		var listMap_0_head *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_slab []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_sidx int
		listMap_0_scap := 64
		for ; listMap_0_cur != nil; listMap_0_cur = listMap_0_cur.V1 {
			var listMap_0_node *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			if (listMap_0_sidx) < (len(listMap_0_slab)) {
				listMap_0_node = &listMap_0_slab[listMap_0_sidx]
				listMap_0_sidx++
			} else {
				listMap_0_slab = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], listMap_0_scap)
				listMap_0_node = &listMap_0_slab[0]
				listMap_0_sidx = 1
				if listMap_0_scap < 4096 {
					listMap_0_scap <<= 1
				}
			}
			listMap_0_node.Rc = 1
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, listMap_0_cur.V0)
			if listMap_0_tail == nil {
				listMap_0_head = listMap_0_node
				listMap_0_tail = listMap_0_node
			} else {
				listMap_0_tail.V1 = listMap_0_node
				listMap_0_tail = listMap_0_node
			}
		}
		return listMap_0_head
	}())), " : Nil)"))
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
	}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993(state_0.P_stream))}, gopurs_runtime.MapBoxSlice(state_0.P_errors, BoxRec_Main_1050820681)}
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

func Rebox_Main_2058105753_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Data_List_Types_Cons[int64]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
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

func Rebox_Main_4229310390_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_2218412215]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_849153993_128126966(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[string]{}
	out.V0 = in.V0.StrVal()
	out.V1 = Rebox_Main_849153993_128126966(in.V1)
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
		if recordProjection_keys != nil && recordProjection_keys.K0 == "consumed" && recordProjection_keys.K1 == "extra" {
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
		arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "errors"))
		unboxed := make([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}, len(arr))
		for i, v := range arr {
			unboxed[i] = UnboxRec_Main_1050820681(v)
		}
		return unboxed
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
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_6, gopurs_runtime.Bool(orig.P_consumed), gopurs_runtime.MapBoxSlice(orig.P_errors, BoxRec_Main_1050820681), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993(orig.P_stream))})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("eq")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("show")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys2("error", "position")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys2("consumed", "extra")

var GopursRecordKeys_4d61696e_5 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordKeys_4d61696e_6 = gopurs_runtime.InternRecordKeys3("consumed", "errors", "stream")
