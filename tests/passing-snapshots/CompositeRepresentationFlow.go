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

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

var cache_Main_bind2 gopurs_runtime.Value
var once_Main_bind2 sync.Once

func Get_Main_bind2() gopurs_runtime.Value {
	once_Main_bind2.Do(func() {
		cache_Main_bind2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind2
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2127306453()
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
			__t0 = Call_Main___gopurs_cold_branch_2(v_0)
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
			}{gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})))))}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, orig.P_show)
		}()
	})
	return cache_Main_showArray
}

func Get_Main_assertEqual2() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__3132330058()
}

func Get_Main_assertEqual3() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__1511484059()
}

func Get_Main_assertEqual4() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__1105254914()
}

var cache_Main_bind3 gopurs_runtime.Value
var once_Main_bind3 sync.Once

func Get_Main_bind3() gopurs_runtime.Value {
	once_Main_bind3.Do(func() {
		cache_Main_bind3 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind3
}

var cache_Main_bind4 gopurs_runtime.Value
var once_Main_bind4 sync.Once

func Get_Main_bind4() gopurs_runtime.Value {
	once_Main_bind4.Do(func() {
		cache_Main_bind4 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind4
}

func Get_Main_assertEqual5() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__1435614722()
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

func Get_Main_assertEqual6() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__3267767652()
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
		_dollar___unused_5_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", struct {
			P_actual   int64
			P_expected int64
		}{int64(len(result_4_6.P_errors)), int64(2)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		_dollar___unused_6_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{result_4_6.P_consumed, true}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_8
		refRd_st_10 := gopurs_runtime.AsEffectRef(originalRef_2_3)
		refRd_st_10.Mu.Lock()
		refRd_val_10 := refRd_st_10.Val
		refRd_st_10.Mu.Unlock()
		preserved_7_9 := refRd_val_10
		_dollar___unused_8_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__3132330058(struct {
			P_actual   GRec_Main_595601332
			P_expected GRec_Main_595601332
		}{UnboxRec_Main_595601332(preserved_7_9), UnboxRec_Main_595601332(original_3_4)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_11
		_dollar___unused_9_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.RecordGet(original_3_4, "consumed").IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_12
		_dollar___unused_10_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___678702677((&Constructor_Data_Show_Show[[]GRec_Main_1050820681]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_errorIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_positionIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"))}), "", struct {
			P_actual   []GRec_Main_1050820681
			P_expected []GRec_Main_1050820681
		}{func() []GRec_Main_1050820681 {
			_ua_src := gopurs_runtime.RecordGet(original_3_4, "errors")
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
		}(), []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_13
		_dollar___unused_11_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__1105254914(GRec_Main_1986718638{func() *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
			_v := Call_Main_nativeResult(result_4_6)
			return &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{Rc: 1, V0: _v.V0, V1: _v.V1}
		}(), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993(result_4_6.P_stream))}, gopurs_runtime.BoxTypedSlice(result_4_6.P_errors, BoxRec_Main_1050820681)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_14
		_dollar___unused_12_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__1105254914(GRec_Main_1986718638{func() *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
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
		}(), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}, gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)})}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_15
		callbackRef_13_16 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(flag_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate1(original_3_4, "consumed", gopurs_runtime.Bool((flag_13.IntVal) != (0)))
		}))
		refRd_st_18 := gopurs_runtime.AsEffectRef(callbackRef_13_16)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		callback_14_17 := refRd_val_18
		_dollar___unused_15_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_14_17, gopurs_runtime.Bool(true)), "consumed").IntVal) != (0), true}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_19
		_dollar___unused_16_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_14_17, gopurs_runtime.Bool(false)), "consumed").IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_20
		_dollar___unused_17_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__1435614722(struct {
			P_actual   *Constructor_Data_List_Types_Cons[int64]
			P_expected *Constructor_Data_List_Types_Cons[int64]
		}{Rebox_Main_849153993_3704040722(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_14_17, gopurs_runtime.Bool(true)), "stream"))), Rebox_Main_849153993_3704040722(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(original_3_4, "stream")))}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_21
		_dollar___unused_18_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__3267767652(struct {
			P_actual   GRec_Main_2218412215
			P_expected GRec_Main_2218412215
		}{GRec_Main_2218412215{true, "preserved"}, GRec_Main_2218412215{true, "preserved"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_18_22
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

//go:noinline
func Call_Main___gopurs_cold_branch_2(cold_arg_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__1888790244(" : ", Rebox_Main_849153993_128126966(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.Apply2(Get_Data_List_Types_go__map(), Get_Data_Show_showIntImpl(), cold_arg_0)))), " : Nil)"))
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

var cache___gopurs_record_keys_Main_3 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("error", "position")

func Get___gopurs_record_keys_Main_3() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_3
}

var cache___gopurs_record_keys_Main_4 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("consumed", "extra")

func Get___gopurs_record_keys_Main_4() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_4
}

var cache___gopurs_record_keys_Main_5 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("consumed", "errors", "stream")

func Get___gopurs_record_keys_Main_5() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_5
}

var cache___gopurs_record_keys_Main_6 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("column", "line")

func Get___gopurs_record_keys_Main_6() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_6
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

func Rebox_Main_3351995458_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_4() || (recordProjection_keys != nil && recordProjection_keys.K0 == "consumed" && recordProjection_keys.K1 == "extra") {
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_6() || (recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line") {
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
