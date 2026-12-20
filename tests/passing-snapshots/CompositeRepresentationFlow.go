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

var cache_Main__dollar_cse_1 gopurs_runtime.Value
var once_Main__dollar_cse_1 sync.Once

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	once_Main__dollar_cse_1.Do(func() {
		cache_Main__dollar_cse_1 = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_1
}

var cache_Main__dollar_cse_23 gopurs_runtime.Value
var once_Main__dollar_cse_23 sync.Once

func Get_Main__dollar_cse_23() gopurs_runtime.Value {
	once_Main__dollar_cse_23.Do(func() {
		cache_Main__dollar_cse_23 = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_23
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("stream", 6)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

func Call_Main__dollar_dict_1___eq(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) bool {
	return Call_Main___gopurs_localrec_1(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](ys_1), true)
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_1___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_1
}

var cache_Main__dollar_dict_3 gopurs_runtime.Value
var once_Main__dollar_dict_3 sync.Once

func Get_Main__dollar_dict_3() gopurs_runtime.Value {
	once_Main__dollar_dict_3.Do(func() {
		cache_Main__dollar_dict_3 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("errors", 6)
		})}))}
	})
	return cache_Main__dollar_dict_3
}

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("position", 8)
		})}))}
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("line", 4)
		})}))}
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_dict_7 gopurs_runtime.Value
var once_Main__dollar_dict_7 sync.Once

func Get_Main__dollar_dict_7() gopurs_runtime.Value {
	once_Main__dollar_dict_7.Do(func() {
		cache_Main__dollar_dict_7 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("column", 6)
		})}))}
	})
	return cache_Main__dollar_dict_7
}

var cache_Main__dollar_dict_11 gopurs_runtime.Value
var once_Main__dollar_dict_11 sync.Once

func Get_Main__dollar_dict_11() gopurs_runtime.Value {
	once_Main__dollar_dict_11.Do(func() {
		cache_Main__dollar_dict_11 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("error", 5)
		})}))}
	})
	return cache_Main__dollar_dict_11
}

var cache_Main__dollar_dict_14 gopurs_runtime.Value
var once_Main__dollar_dict_14 sync.Once

func Get_Main__dollar_dict_14() gopurs_runtime.Value {
	once_Main__dollar_dict_14.Do(func() {
		cache_Main__dollar_dict_14 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1926656808_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1050820681]{1, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_0, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "line").IntVal))))
		})})))})
	})
	return cache_Main__dollar_dict_14
}

var cache_Main__dollar_dict_16 gopurs_runtime.Value
var once_Main__dollar_dict_16 sync.Once

func Get_Main__dollar_dict_16() gopurs_runtime.Value {
	once_Main__dollar_dict_16.Do(func() {
		cache_Main__dollar_dict_16 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("consumed", 8)
		})}))}
	})
	return cache_Main__dollar_dict_16
}

var cache_Main__dollar_cse_53 gopurs_runtime.Value
var once_Main__dollar_cse_53 sync.Once

func Get_Main__dollar_cse_53() gopurs_runtime.Value {
	once_Main__dollar_cse_53.Do(func() {
		cache_Main__dollar_cse_53 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1088884149_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_595601332]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "consumed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "consumed").IntVal) != (0))) && (((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_1, "errors"), gopurs_runtime.RecordGet(rb_2, "errors")).IntVal) != (0)) && (Call_Main___gopurs_localrec_3(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(ra_1, "stream")), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(rb_2, "stream")), true))))
			})})))}
		}()
	})
	return cache_Main__dollar_cse_53
}

var cache_Main__dollar_cse_54 gopurs_runtime.Value
var once_Main__dollar_cse_54 sync.Once

func Get_Main__dollar_cse_54() gopurs_runtime.Value {
	once_Main__dollar_cse_54.Do(func() {
		cache_Main__dollar_cse_54 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))})
	})
	return cache_Main__dollar_cse_54
}

var cache_Main__dollar_dict_19 gopurs_runtime.Value
var once_Main__dollar_dict_19 sync.Once

func Get_Main__dollar_dict_19() gopurs_runtime.Value {
	once_Main__dollar_dict_19.Do(func() {
		cache_Main__dollar_dict_19 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2622893113_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 1358893437 && _dollar_clause0_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
					goto end_branch_0
				}
			}
			__t0 = Call_Main___gopurs_cold_branch_4(_dollar_clause0_0)
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main__dollar_dict_19
}

var cache_Main__dollar_dict_27 gopurs_runtime.Value
var once_Main__dollar_dict_27 sync.Once

func Get_Main__dollar_dict_27() gopurs_runtime.Value {
	once_Main__dollar_dict_27.Do(func() {
		cache_Main__dollar_dict_27 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3440745262_1386611502((&Constructor_Data_Show_Show[[]GRec_Main_1050820681]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"))})))}
	})
	return cache_Main__dollar_dict_27
}

var cache_Main__dollar_cse_62 gopurs_runtime.Value
var once_Main__dollar_cse_62 sync.Once

func Get_Main__dollar_cse_62() gopurs_runtime.Value {
	once_Main__dollar_cse_62.Do(func() {
		cache_Main__dollar_cse_62 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_1())
	})
	return cache_Main__dollar_cse_62
}

var cache_Main__dollar_dict_31 gopurs_runtime.Value
var once_Main__dollar_dict_31 sync.Once

func Get_Main__dollar_dict_31() gopurs_runtime.Value {
	once_Main__dollar_dict_31.Do(func() {
		cache_Main__dollar_dict_31 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]struct {
				P_error    string
				P_position struct {
					P_column int64
					P_line   int64
				}
			}] = Rebox_Main_3790796878_609652814(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2450374787_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_1 gopurs_runtime.Value, _dollar_y_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((Call_Main___gopurs_localrec_6(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0), true)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V1, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V1).IntVal) != (0)))
			})})))}
		}()
	})
	return cache_Main__dollar_dict_31
}

var cache_Main__dollar_dict_32 gopurs_runtime.Value
var once_Main__dollar_dict_32 sync.Once

func Get_Main__dollar_dict_32() gopurs_runtime.Value {
	once_Main__dollar_dict_32.Do(func() {
		cache_Main__dollar_dict_32 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1829442467_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t1 string
			{
				var __t_tag_0 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_0.UnsafePtr).V0
				_ = __t_tag_0
				if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 1358893437 && __t_tag_0.UnsafePtr == nil {
					__t1 = "(Tuple Nil "
					goto end_branch_1
				}
			}
			__t1 = Call_Main___gopurs_cold_branch_7(_arg0_0)
		end_branch_1:
			return gopurs_runtime.Str(gopurs_runtime.ConcatString3(__t1, gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_0.UnsafePtr).V1).StrVal(), ")"))
		})})))}
	})
	return cache_Main__dollar_dict_32
}

var cache_Main__dollar_dict_33 gopurs_runtime.Value
var once_Main__dollar_dict_33 sync.Once

func Get_Main__dollar_dict_33() gopurs_runtime.Value {
	once_Main__dollar_dict_33.Do(func() {
		cache_Main__dollar_dict_33 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("extra", 5)
		})}))}
	})
	return cache_Main__dollar_dict_33
}

func Call_Main__dollar_cse_71___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (((gopurs_runtime.RecordGet(ra_0, "consumed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_1, "consumed").IntVal) != (0))) && ((gopurs_runtime.RecordGet(ra_0, "extra").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "extra").StrVal()))
}

var cache_Main__dollar_cse_71 gopurs_runtime.Value
var once_Main__dollar_cse_71 sync.Once

func Get_Main__dollar_cse_71() gopurs_runtime.Value {
	once_Main__dollar_cse_71.Do(func() {
		cache_Main__dollar_cse_71 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_cse_71___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_cse_71
}

var cache_Main__dollar_cse_76 gopurs_runtime.Value
var once_Main__dollar_cse_76 sync.Once

func Get_Main__dollar_cse_76() gopurs_runtime.Value {
	once_Main__dollar_cse_76.Do(func() {
		cache_Main__dollar_cse_76 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_3())
	})
	return cache_Main__dollar_cse_76
}

func Get_Main_throughCallback() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(transform_0_box gopurs_runtime.Value, original_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_595601332(Call_Main_throughCallback(transform_0_box, UnboxRec_Main_595601332(original_1_box)))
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

func Get_Main_setConsumed() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_setConsumed)
}

func Get_Main_setConsumed__1062648954() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(row_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2218412215(Call_Main_setConsumed__1062648954(UnboxRec_Main_2218412215(row_0_box)))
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
			_unused8_3_3 := gopurs_runtime.STArrayPushTyped[GRec_Main_1050820681](result_2_2, GRec_Main_1050820681{"λ😀", GRec_Main_3162655302{int64(-2147483648), int64(2147483647)}}, func(_stElem GRec_Main_1050820681) gopurs_runtime.Value {
				return BoxRec_Main_1050820681(_stElem)
			})
			_ = _unused8_3_3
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
		message_7_12 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(2)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_6_11))
		result_8_13 := (__local_var_6_11) == (int64(2))
		_ = result_8_13
		__local_var_9_14 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_12))
		_ = __local_var_9_14
		var __t17 gopurs_runtime.Value
		if (result_8_13) != (true) {
			__t17 = gopurs_runtime.Apply(__local_var_9_14, gopurs_runtime.Value{})
		} else {
			__t17 = Get_Data_Unit_unit()
		}
		_unused21_10_16 := __t17
		_ = _unused21_10_16
		__ffi_effect_arg_19 := message_7_12
		__ffi_effect_arg_20 := result_8_13
		_unused36_10_15 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_19, __ffi_effect_arg_20)
		_ = _unused36_10_15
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
		_unused21_13_25 := __t26
		_ = _unused21_13_25
		__ffi_effect_arg_28 := message_11_21
		__ffi_effect_arg_29 := result_5_10.P_consumed
		_unused43_13_24 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_29)
		_ = _unused43_13_24
		refRd_st_31 := gopurs_runtime.AsEffectRef(originalRef_3_7)
		refRd_st_31.Mu.Lock()
		refRd_val_31 := refRd_st_31.Val
		refRd_st_31.Mu.Unlock()
		preserved_14_30 := refRd_val_31
		__callback_fn_33 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_27()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_34 := original_4_8
		__callback_fn_35 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_27()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_36 := preserved_14_30
		message_15_32 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_33, __callback_arg_34).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_35, __callback_arg_36).StrVal())
		result_16_37 := (((gopurs_runtime.RecordGet(preserved_14_30, "consumed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(original_4_8, "consumed").IntVal) != (0))) && (((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_4()).V0, gopurs_runtime.RecordGet(preserved_14_30, "errors"), gopurs_runtime.RecordGet(original_4_8, "errors")).IntVal) != (0)) && (Call_Main___gopurs_localrec_9(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(preserved_14_30, "stream")), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(original_4_8, "stream")), true)))
		_ = result_16_37
		__local_var_17_40 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_15_32))
		_ = __local_var_17_40
		var __t43 gopurs_runtime.Value
		if (result_16_37) != (true) {
			__t43 = gopurs_runtime.Apply(__local_var_17_40, gopurs_runtime.Value{})
		} else {
			__t43 = Get_Data_Unit_unit()
		}
		_unused21_18_42 := __t43
		_ = _unused21_18_42
		__ffi_effect_arg_45 := message_15_32
		__ffi_effect_arg_46 := result_16_37
		_unused52_18_41 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_45, __ffi_effect_arg_46)
		_ = _unused52_18_41
		var __t48 string
		{
			if (gopurs_runtime.RecordGet(original_4_8, "consumed").IntVal) != (0) {
				__t48 = "Expected: false\x0aActual:   true"
				goto end_branch_48
			}
		}
		{
			__t48 = "Expected: false\x0aActual:   false"
		}
	end_branch_48:
		message_19_47 := __t48
		result_20_49 := ((gopurs_runtime.RecordGet(original_4_8, "consumed").IntVal) != (0)) != (true)
		_ = result_20_49
		__local_var_21_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_47))
		_ = __local_var_21_50
		var __t53 gopurs_runtime.Value
		if (result_20_49) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_21_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_unused21_22_52 := __t53
		_ = _unused21_22_52
		__ffi_effect_arg_55 := message_19_47
		__ffi_effect_arg_56 := result_20_49
		_unused59_22_51 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_55, __ffi_effect_arg_56)
		_ = _unused59_22_51
		message_23_57 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.RecordGet(original_4_8, "errors")).StrVal())
		result_24_58 := (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_5()).V0, gopurs_runtime.RecordGet(original_4_8, "errors"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).IntVal) != (0)
		_ = result_24_58
		__local_var_25_59 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_23_57))
		_ = __local_var_25_59
		var __t62 gopurs_runtime.Value
		if (result_24_58) != (true) {
			__t62 = gopurs_runtime.Apply(__local_var_25_59, gopurs_runtime.Value{})
		} else {
			__t62 = Get_Data_Unit_unit()
		}
		_unused21_26_61 := __t62
		_ = _unused21_26_61
		__ffi_effect_arg_64 := message_23_57
		__ffi_effect_arg_65 := result_24_58
		_unused67_26_60 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_64, __ffi_effect_arg_65)
		_ = _unused67_26_60
		__local_var_27_66 := Call_Main_nativeResult(result_5_10)
		_ = __local_var_27_66
		var __t68 string
		{
			if result_5_10.P_stream == nil {
				__t68 = "Expected: (Tuple Nil "
				goto end_branch_68
			}
		}
		__t68 = Call_Main___gopurs_cold_branch_10(result_5_10)
	end_branch_68:
		var __t70 string
		{
			var __t_tag_69 gopurs_runtime.Value = __local_var_27_66.V0
			_ = __t_tag_69
			if __t_tag_69.Type == 9 && __t_tag_69.IntVal == 1358893437 && __t_tag_69.UnsafePtr == nil {
				__t70 = "(Tuple Nil "
				goto end_branch_70
			}
		}
		__t70 = Call_Main___gopurs_cold_branch_11(__local_var_27_66)
	end_branch_70:
		message_28_67 := gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4(__t68, gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice(result_5_10.P_errors, BoxRec_Main_1050820681)).StrVal(), ")\x0aActual:   ", __t70), gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_27_66.V1).StrVal(), ")")
		result_29_71 := (Call_Main___gopurs_localrec_13(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_27_66.V0), Rebox_Main_3704040722_849153993(result_5_10.P_stream), true)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()).V0, __local_var_27_66.V1, gopurs_runtime.BoxTypedSlice(result_5_10.P_errors, BoxRec_Main_1050820681)).IntVal) != (0))
		_ = result_29_71
		__local_var_30_74 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_67))
		_ = __local_var_30_74
		var __t77 gopurs_runtime.Value
		if (result_29_71) != (true) {
			__t77 = gopurs_runtime.Apply(__local_var_30_74, gopurs_runtime.Value{})
		} else {
			__t77 = Get_Data_Unit_unit()
		}
		_unused21_31_76 := __t77
		_ = _unused21_31_76
		__ffi_effect_arg_79 := message_28_67
		__ffi_effect_arg_80 := result_29_71
		_unused78_31_75 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_79, __ffi_effect_arg_80)
		_ = _unused78_31_75
		__local_var_32_81 := Call_Main_nativeResult(GRec_Main_595601332{false, []struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, (*Constructor_Data_List_Types_Cons[int64])(nil)})
		_ = __local_var_32_81
		var __t84 string
		{
			var __t_tag_83 gopurs_runtime.Value = __local_var_32_81.V0
			_ = __t_tag_83
			if __t_tag_83.Type == 9 && __t_tag_83.IntVal == 1358893437 && __t_tag_83.UnsafePtr == nil {
				__t84 = "(Tuple Nil "
				goto end_branch_84
			}
		}
		__t84 = Call_Main___gopurs_cold_branch_14(__local_var_32_81)
	end_branch_84:
		message_33_82 := gopurs_runtime.ConcatString3(gopurs_runtime.ConcatString4("Expected: (Tuple Nil ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).StrVal(), ")\x0aActual:   ", __t84), gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_11()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), "show"), __local_var_32_81.V1).StrVal(), ")")
		result_34_85 := (Call_Main___gopurs_localrec_16(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_32_81.V0), (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), true)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_7()).V0, __local_var_32_81.V1, gopurs_runtime.BoxTypedSlice([]struct {
			P_error    string
			P_position struct {
				P_column int64
				P_line   int64
			}
		}{}, BoxRec_Main_1050820681)).IntVal) != (0))
		_ = result_34_85
		__local_var_35_88 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_33_82))
		_ = __local_var_35_88
		var __t91 gopurs_runtime.Value
		if (result_34_85) != (true) {
			__t91 = gopurs_runtime.Apply(__local_var_35_88, gopurs_runtime.Value{})
		} else {
			__t91 = Get_Data_Unit_unit()
		}
		_unused21_36_90 := __t91
		_ = _unused21_36_90
		__ffi_effect_arg_93 := message_33_82
		__ffi_effect_arg_94 := result_34_85
		_unused89_36_89 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_93, __ffi_effect_arg_94)
		_ = _unused89_36_89
		callbackRef_37_95 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(flag_37 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate1(original_4_8, "consumed", flag_37)
		}))
		refRd_st_97 := gopurs_runtime.AsEffectRef(callbackRef_37_95)
		refRd_st_97.Mu.Lock()
		refRd_val_97 := refRd_st_97.Val
		refRd_st_97.Mu.Unlock()
		callback_38_96 := refRd_val_97
		__local_var_39_98 := (gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_38_96, gopurs_runtime.Bool(true)), "consumed").IntVal) != (0)
		_ = __local_var_39_98
		var __t100 string
		{
			if __local_var_39_98 {
				__t100 = "Expected: true\x0aActual:   true"
				goto end_branch_100
			}
		}
		{
			__t100 = "Expected: true\x0aActual:   false"
		}
	end_branch_100:
		message_40_99 := __t100
		__local_var_41_101 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_40_99))
		_ = __local_var_41_101
		var __t104 gopurs_runtime.Value
		if (__local_var_39_98) != (true) {
			__t104 = gopurs_runtime.Apply(__local_var_41_101, gopurs_runtime.Value{})
		} else {
			__t104 = Get_Data_Unit_unit()
		}
		_unused21_42_103 := __t104
		_ = _unused21_42_103
		__ffi_effect_arg_106 := message_40_99
		__ffi_effect_arg_107 := __local_var_39_98
		_unused109_42_102 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_106, __ffi_effect_arg_107)
		_ = _unused109_42_102
		__local_var_43_108 := (gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_38_96, gopurs_runtime.Bool(false)), "consumed").IntVal) != (0)
		_ = __local_var_43_108
		var __t110 string
		{
			if __local_var_43_108 {
				__t110 = "Expected: false\x0aActual:   true"
				goto end_branch_110
			}
		}
		{
			__t110 = "Expected: false\x0aActual:   false"
		}
	end_branch_110:
		message_44_109 := __t110
		result_45_111 := (__local_var_43_108) != (true)
		_ = result_45_111
		__local_var_46_112 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_109))
		_ = __local_var_46_112
		var __t115 gopurs_runtime.Value
		if (result_45_111) != (true) {
			__t115 = gopurs_runtime.Apply(__local_var_46_112, gopurs_runtime.Value{})
		} else {
			__t115 = Get_Data_Unit_unit()
		}
		_unused21_47_114 := __t115
		_ = _unused21_47_114
		__ffi_effect_arg_117 := message_44_109
		__ffi_effect_arg_118 := result_45_111
		_unused116_47_113 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_117, __ffi_effect_arg_118)
		_ = _unused116_47_113
		__local_var_48_119 := gopurs_runtime.RecordGet(gopurs_runtime.Apply(callback_38_96, gopurs_runtime.Bool(true)), "stream")
		_ = __local_var_48_119
		var __t122 string
		{
			var __t_tag_121 gopurs_runtime.Value = gopurs_runtime.RecordGet(original_4_8, "stream")
			_ = __t_tag_121
			if __t_tag_121.Type == 9 && __t_tag_121.IntVal == 1358893437 && __t_tag_121.UnsafePtr == nil {
				__t122 = "Expected: Nil\x0aActual:   "
				goto end_branch_122
			}
		}
		__t122 = Call_Main___gopurs_cold_branch_17(original_4_8)
	end_branch_122:
		var __t123 string
		{
			if __local_var_48_119.Type == 9 && __local_var_48_119.IntVal == 1358893437 && __local_var_48_119.UnsafePtr == nil {
				__t123 = "Nil"
				goto end_branch_123
			}
		}
		__t123 = Call_Main___gopurs_cold_branch_18(__local_var_48_119)
	end_branch_123:
		message_49_120 := gopurs_runtime.ConcatString(__t122, __t123)
		__local_var_51_126 := Call_Main___gopurs_localrec_20(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__local_var_48_119), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(original_4_8, "stream")), true)
		_ = __local_var_51_126
		__local_var_52_127 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_120))
		_ = __local_var_52_127
		var __t130 gopurs_runtime.Value
		if (__local_var_51_126) != (true) {
			__t130 = gopurs_runtime.Apply(__local_var_52_127, gopurs_runtime.Value{})
		} else {
			__t130 = Get_Data_Unit_unit()
		}
		_unused21_53_129 := __t130
		_ = _unused21_53_129
		__ffi_effect_arg_132 := message_49_120
		__ffi_effect_arg_133 := __local_var_51_126
		_unused125_53_128 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_132, __ffi_effect_arg_133)
		_ = _unused125_53_128
		__callback_fn_135 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_136 := GRec_Main_2218412215{true, "preserved"}
		__callback_fn_137 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_138 := GRec_Main_2218412215{true, "preserved"}
		__ffi_effect_arg_139 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_2218412215) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_136)
			}
			return gopurs_runtime.Apply(__callback_fn_135, BoxRec_Main_2218412215(__callback_arg_136))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2218412215) gopurs_runtime.Value](__callback_fn_135)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_2218412215) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_138)
			}
			return gopurs_runtime.Apply(__callback_fn_137, BoxRec_Main_2218412215(__callback_arg_138))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2218412215) gopurs_runtime.Value](__callback_fn_137)).StrVal())
		__ffi_effect_arg_140 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_139, __ffi_effect_arg_140)
		__ffi_effect_arg_142 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_142)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1926656808_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1050820681]{1, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_0, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "line").IntVal))))
		})})))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_19()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_27()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1926656808_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1050820681]{1, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_0, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "line").IntVal))))
		})})))})
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_16()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1926656808_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1050820681]{1, gopurs_runtime.Func2(func(ra_16 gopurs_runtime.Value, rb_17 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_16, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_17, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_16, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_17, "position"), "line").IntVal))))
		})})))})
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1926656808_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1050820681]{1, gopurs_runtime.Func2(func(ra_24 gopurs_runtime.Value, rb_25 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_24, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_25, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_24, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_25, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_24, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_25, "position"), "line").IntVal))))
		})})))})
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1926656808_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1050820681]{1, gopurs_runtime.Func2(func(ra_29 gopurs_runtime.Value, rb_30 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_29, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_30, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_29, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_30, "position"), "line").IntVal))))
		})})))})
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1926656808_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1050820681]{1, gopurs_runtime.Func2(func(ra_34 gopurs_runtime.Value, rb_35 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(((gopurs_runtime.RecordGet(ra_34, "error").StrVal()) == (gopurs_runtime.RecordGet(rb_35, "error").StrVal())) && (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_34, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_35, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_34, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_35, "position"), "line").IntVal))))
		})})))})
	})
	return cache_Main___cached_dict_7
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

func Call_Main___gopurs_localrec_3(_dollar_clause0_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_6 bool) bool {
	{
		if (_dollar_clause2_6) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_4 == nil {
			return (_dollar_clause1_5 == nil) && (_dollar_clause2_6)
		}
	}
	{
		return (_dollar_clause0_4 != nil) && ((_dollar_clause1_5 != nil) && (Call_Main___gopurs_localrec_3((_dollar_clause0_4).V1, (_dollar_clause1_5).V1, (_dollar_clause2_6) && (((_dollar_clause1_5).V0.IntVal) == ((_dollar_clause0_4).V0.IntVal)))))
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

func Call_Main___gopurs_localrec_6(_dollar_clause0_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_6 bool) bool {
	{
		if (_dollar_clause2_6) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_4 == nil {
			return (_dollar_clause1_5 == nil) && (_dollar_clause2_6)
		}
	}
	{
		return (_dollar_clause0_4 != nil) && ((_dollar_clause1_5 != nil) && (Call_Main___gopurs_localrec_6((_dollar_clause0_4).V1, (_dollar_clause1_5).V1, (_dollar_clause2_6) && (((_dollar_clause1_5).V0.IntVal) == ((_dollar_clause0_4).V0.IntVal)))))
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

func Call_Main_nativeResult(state_0 GRec_Main_595601332) struct {
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
} {
	return struct {
		V0 gopurs_runtime.Value
		V1 gopurs_runtime.Value
	}{gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993(state_0.P_stream))}, gopurs_runtime.BoxTypedSlice(state_0.P_errors, BoxRec_Main_1050820681)}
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

func Call_Main___gopurs_localrec_9(_dollar_clause0_17 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_18 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_19 bool) bool {
	{
		if (_dollar_clause2_19) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_17 == nil {
			return (_dollar_clause1_18 == nil) && (_dollar_clause2_19)
		}
	}
	{
		return (_dollar_clause0_17 != nil) && ((_dollar_clause1_18 != nil) && (Call_Main___gopurs_localrec_9((_dollar_clause0_17).V1, (_dollar_clause1_18).V1, (_dollar_clause2_19) && (((_dollar_clause1_18).V0.IntVal) == ((_dollar_clause0_17).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_10(cold_arg_0 GRec_Main_595601332) string {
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
func Call_Main___gopurs_cold_branch_11(cold_arg_0 struct {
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

func Call_Main___gopurs_localrec_13(_dollar_clause0_30 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_31 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_32 bool) bool {
	{
		if (_dollar_clause2_32) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_30 == nil {
			return (_dollar_clause1_31 == nil) && (_dollar_clause2_32)
		}
	}
	{
		return (_dollar_clause0_30 != nil) && ((_dollar_clause1_31 != nil) && (Call_Main___gopurs_localrec_13((_dollar_clause0_30).V1, (_dollar_clause1_31).V1, (_dollar_clause2_32) && (((_dollar_clause1_31).V0.IntVal) == ((_dollar_clause0_30).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_14(cold_arg_0 struct {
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

func Call_Main___gopurs_localrec_16(_dollar_clause0_35 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_36 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_37 bool) bool {
	{
		if (_dollar_clause2_37) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_35 == nil {
			return (_dollar_clause1_36 == nil) && (_dollar_clause2_37)
		}
	}
	{
		return (_dollar_clause0_35 != nil) && ((_dollar_clause1_36 != nil) && (Call_Main___gopurs_localrec_16((_dollar_clause0_35).V1, (_dollar_clause1_36).V1, (_dollar_clause2_37) && (((_dollar_clause1_36).V0.IntVal) == ((_dollar_clause0_35).V0.IntVal)))))
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_17(cold_arg_0 gopurs_runtime.Value) string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("Expected: (", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](gopurs_runtime.RecordGet(cold_arg_0, "stream"))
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
	}()), " : Nil)\x0aActual:   ")
}

//go:noinline
func Call_Main___gopurs_cold_branch_18(cold_arg_0 gopurs_runtime.Value) string {
	listMap_0_fn := Get_Data_Show_showIntImpl()
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", func() *Constructor_Data_List_Types_Cons[string] {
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
	}()), " : Nil)")
}

func Call_Main___gopurs_localrec_20(_dollar_clause0_51 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause1_52 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _dollar_clause2_53 bool) bool {
	{
		if (_dollar_clause2_53) != (true) {
			return false
		}
	}
	{
		if _dollar_clause0_51 == nil {
			return (_dollar_clause1_52 == nil) && (_dollar_clause2_53)
		}
	}
	{
		return (_dollar_clause0_51 != nil) && ((_dollar_clause1_52 != nil) && (Call_Main___gopurs_localrec_20((_dollar_clause0_51).V1, (_dollar_clause1_52).V1, (_dollar_clause2_53) && (((_dollar_clause1_52).V0.IntVal) == ((_dollar_clause0_51).V0.IntVal)))))
	}
}

var cache___gopurs_record_keys_Main_21 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("error", "position")

func Get___gopurs_record_keys_Main_21() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_21
}

var cache___gopurs_record_keys_Main_22 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("consumed", "extra")

func Get___gopurs_record_keys_Main_22() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_22
}

var cache___gopurs_record_keys_Main_23 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("consumed", "errors", "stream")

func Get___gopurs_record_keys_Main_23() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_23
}

var cache___gopurs_record_keys_Main_24 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("column", "line")

func Get___gopurs_record_keys_Main_24() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_24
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

func Rebox_Main_1386611502_2622893113(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[int64]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[int64]])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_3440745262(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]GRec_Main_1050820681] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]struct {
		P_error    string
		P_position struct {
			P_column int64
			P_line   int64
		}
	}])(unsafe.Pointer(in))
}

func Rebox_Main_1829442467_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1926656808_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_1050820681]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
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

func Rebox_Main_3790796878_1939691112(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_609652814(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]GRec_Main_1050820681] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]struct {
		P_error    string
		P_position struct {
			P_column int64
			P_line   int64
		}
	}])(unsafe.Pointer(in))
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_22() || (recordProjection_keys != nil && recordProjection_keys.K0 == "consumed" && recordProjection_keys.K1 == "extra") {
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_24() || (recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line") {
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
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_error), BoxRec_Main_3162655302(orig.P_position))
}

func BoxRec_Main_2218412215(orig GRec_Main_2218412215) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Bool(orig.P_consumed), gopurs_runtime.Str(orig.P_extra))
}

func BoxRec_Main_3162655302(orig GRec_Main_3162655302) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line))
}

func BoxRec_Main_595601332(orig GRec_Main_595601332) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_3, gopurs_runtime.Bool(orig.P_consumed), gopurs_runtime.BoxTypedSlice(orig.P_errors, BoxRec_Main_1050820681), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3704040722_849153993(orig.P_stream))})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("error", "position")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("consumed", "extra")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("column", "line")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys3("consumed", "errors", "stream")
