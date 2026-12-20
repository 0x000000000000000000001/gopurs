package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1112261219 = struct {
	P_after  []int64
	P_before []int64
}

type GRec_Main_1397936957 = struct {
	P_failed bool
	P_next   int64
	P_values []gopurs_runtime.Value
}

type GRec_Main_1700619174 = struct {
	P_failed bool
	P_next   int64
	P_values []int64
}

type GRec_Main_677406272 = struct {
	P_failed bool
	P_next   int64
	P_values [][]int64
}

type GRec_Main_681564162 = struct {
	P_failed bool
	P_next   int64
	P_values []string
}

var cache_Main__dollar_cse_1 gopurs_runtime.Value
var once_Main__dollar_cse_1 sync.Once

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	once_Main__dollar_cse_1.Do(func() {
		cache_Main__dollar_cse_1 = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_1
}

var cache_Main__dollar_cse_17 gopurs_runtime.Value
var once_Main__dollar_cse_17 sync.Once

func Get_Main__dollar_cse_17() gopurs_runtime.Value {
	once_Main__dollar_cse_17.Do(func() {
		cache_Main__dollar_cse_17 = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_17
}

//go:noinline
func Get_Main_Emit() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 621001451, UnsafePtr: unsafe.Pointer((&Constructor_Main_Emit[gopurs_runtime.Value]{1, value0, value1.IntVal}))}
		})
	})
}

func Get_Main_Stop() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 325197958, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stop[gopurs_runtime.Value]{1, value0.IntVal}))}
	})
}

func Get_Main_Failed() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 270449853, UnsafePtr: unsafe.Pointer((&Constructor_Main_Failed[gopurs_runtime.Value]{1, value0.IntVal}))}
	})
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("values", 6)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_cse_20 gopurs_runtime.Value
var once_Main__dollar_cse_20 sync.Once

func Get_Main__dollar_cse_20() gopurs_runtime.Value {
	once_Main__dollar_cse_20.Do(func() {
		cache_Main__dollar_cse_20 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsConsNil(), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))})
	})
	return cache_Main__dollar_cse_20
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main__dollar_dict_1
}

var cache_Main__dollar_dict_3 gopurs_runtime.Value
var once_Main__dollar_dict_3 sync.Once

func Get_Main__dollar_dict_3() gopurs_runtime.Value {
	once_Main__dollar_dict_3.Do(func() {
		cache_Main__dollar_dict_3 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("next", 4)
		})}))}
	})
	return cache_Main__dollar_dict_3
}

var cache_Main__dollar_cse_19 gopurs_runtime.Value
var once_Main__dollar_cse_19 sync.Once

func Get_Main__dollar_cse_19() gopurs_runtime.Value {
	once_Main__dollar_cse_19.Do(func() {
		cache_Main__dollar_cse_19 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))})
	})
	return cache_Main__dollar_cse_19
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("failed", 6)
		})}))}
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_cse_18 gopurs_runtime.Value
var once_Main__dollar_cse_18 sync.Once

func Get_Main__dollar_cse_18() gopurs_runtime.Value {
	once_Main__dollar_cse_18.Do(func() {
		cache_Main__dollar_cse_18 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))})
	})
	return cache_Main__dollar_cse_18
}

var cache_Main__dollar_cse_40 gopurs_runtime.Value
var once_Main__dollar_cse_40 sync.Once

func Get_Main__dollar_cse_40() gopurs_runtime.Value {
	once_Main__dollar_cse_40.Do(func() {
		cache_Main__dollar_cse_40 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3029796611_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_681564162]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "failed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "failed").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_1, "next").IntVal) == (gopurs_runtime.RecordGet(rb_2, "next").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_1, "values"), gopurs_runtime.RecordGet(rb_2, "values")).IntVal) != (0))))
			})})))}
		}()
	})
	return cache_Main__dollar_cse_40
}

var cache_Main__dollar_cse_47 gopurs_runtime.Value
var once_Main__dollar_cse_47 sync.Once

func Get_Main__dollar_cse_47() gopurs_runtime.Value {
	once_Main__dollar_cse_47.Do(func() {
		cache_Main__dollar_cse_47 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_1())
	})
	return cache_Main__dollar_cse_47
}

var cache_Main__dollar_cse_61 gopurs_runtime.Value
var once_Main__dollar_cse_61 sync.Once

func Get_Main__dollar_cse_61() gopurs_runtime.Value {
	once_Main__dollar_cse_61.Do(func() {
		cache_Main__dollar_cse_61 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[][]int64] = Rebox_Main_3790796878_228085653(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2321845281_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_677406272]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "failed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "failed").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_1, "next").IntVal) == (gopurs_runtime.RecordGet(rb_2, "next").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_1, "values"), gopurs_runtime.RecordGet(rb_2, "values")).IntVal) != (0))))
			})})))}
		}()
	})
	return cache_Main__dollar_cse_61
}

var cache_Main__dollar_dict_7 gopurs_runtime.Value
var once_Main__dollar_dict_7 sync.Once

func Get_Main__dollar_dict_7() gopurs_runtime.Value {
	once_Main__dollar_dict_7.Do(func() {
		cache_Main__dollar_dict_7 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3343078663_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1700619174]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "failed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "failed").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_1, "next").IntVal) == (gopurs_runtime.RecordGet(rb_2, "next").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_1, "values"), gopurs_runtime.RecordGet(rb_2, "values")).IntVal) != (0))))
			})})))}
		}()
	})
	return cache_Main__dollar_dict_7
}

var cache_Main__dollar_dict_8 gopurs_runtime.Value
var once_Main__dollar_dict_8 sync.Once

func Get_Main__dollar_dict_8() gopurs_runtime.Value {
	once_Main__dollar_dict_8.Do(func() {
		cache_Main__dollar_dict_8 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main__dollar_dict_8
}

var cache_Main__dollar_cse_68 gopurs_runtime.Value
var once_Main__dollar_cse_68 sync.Once

func Get_Main__dollar_cse_68() gopurs_runtime.Value {
	once_Main__dollar_cse_68.Do(func() {
		cache_Main__dollar_cse_68 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_4())
	})
	return cache_Main__dollar_cse_68
}

var cache_Main__dollar_dict_12 gopurs_runtime.Value
var once_Main__dollar_dict_12 sync.Once

func Get_Main__dollar_dict_12() gopurs_runtime.Value {
	once_Main__dollar_dict_12.Do(func() {
		cache_Main__dollar_dict_12 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_5())
	})
	return cache_Main__dollar_dict_12
}

var cache_Main__dollar_dict_33 gopurs_runtime.Value
var once_Main__dollar_dict_33 sync.Once

func Get_Main__dollar_dict_33() gopurs_runtime.Value {
	once_Main__dollar_dict_33.Do(func() {
		cache_Main__dollar_dict_33 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("before", 6)
		})}))}
	})
	return cache_Main__dollar_dict_33
}

var cache_Main__dollar_dict_35 gopurs_runtime.Value
var once_Main__dollar_dict_35 sync.Once

func Get_Main__dollar_dict_35() gopurs_runtime.Value {
	once_Main__dollar_dict_35.Do(func() {
		cache_Main__dollar_dict_35 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("after", 5)
		})}))}
	})
	return cache_Main__dollar_dict_35
}

var cache_Main__dollar_cse_77 gopurs_runtime.Value
var once_Main__dollar_cse_77 sync.Once

func Get_Main__dollar_cse_77() gopurs_runtime.Value {
	once_Main__dollar_cse_77.Do(func() {
		cache_Main__dollar_cse_77 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_6()))
			_ = __local_var_0_0
			var __local_var_1_1 *Constructor_Data_Eq_Eq[[]int64] = Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_7()))
			_ = __local_var_1_1
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2168779490_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1112261219]{1, gopurs_runtime.Func2(func(ra_2 gopurs_runtime.Value, rb_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.Apply2(__local_var_1_1.V0, gopurs_runtime.RecordGet(ra_2, "after"), gopurs_runtime.RecordGet(rb_3, "after")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_2, "before"), gopurs_runtime.RecordGet(rb_3, "before")).IntVal) != (0)))
			})})))}
		}()
	})
	return cache_Main__dollar_cse_77
}

var cache_Main__dollar_cse_83 gopurs_runtime.Value
var once_Main__dollar_cse_83 sync.Once

func Get_Main__dollar_cse_83() gopurs_runtime.Value {
	once_Main__dollar_cse_83.Do(func() {
		cache_Main__dollar_cse_83 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_8())
	})
	return cache_Main__dollar_cse_83
}

func Get_Main_collect() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(step_0_box gopurs_runtime.Value, start_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1397936957(Call_Main_collect(step_0_box, start_1_box.IntVal))
	})
}

func Get_Main_collect__2173325217() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(step_0_box gopurs_runtime.Value, start_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_677406272(Call_Main_collect__2173325217(step_0_box, start_1_box.IntVal))
	})
}

func Get_Main_collect__110832033() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(step_0_box gopurs_runtime.Value, start_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1700619174(Call_Main_collect__110832033(step_0_box, start_1_box.IntVal))
	})
}

func Get_Main_collect__1788204577() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(step_0_box gopurs_runtime.Value, start_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_681564162(Call_Main_collect__1788204577(step_0_box, start_1_box.IntVal))
	})
}

func Get_Main_operationResults() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.IntArray(Call_Main_operationResults(initial_0_box.IntVal))
	})
}

func Get_Main_skipLoop() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_skipLoop(initial_0_box.IntVal))
	})
}

func Get_Main_freezeSnapshot() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1112261219(Call_Main_freezeSnapshot(initial_0_box.IntVal))
	})
}

func Get_Main_aliasRead() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_aliasRead(initial_0_box.IntVal))
	})
}

func Get_Main_snapshotRead() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_snapshotRead(initial_0_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		stepRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t1 gopurs_runtime.Value
			{
				if (n_0.IntVal) < (int64(4)) {
					__t1 = gopurs_runtime.Value{Type: 9, IntVal: 621001451, UnsafePtr: unsafe.Pointer((&Constructor_Main_Emit[gopurs_runtime.Value]{1, gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
						if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
							return int64(int32((guardedLeft) * (guardedRight)))
						}
						return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
					}(n_0.IntVal, int64(3))), gopurs_runtime.IntAdd(n_0.IntVal, int64(1))}))}
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Value{Type: 9, IntVal: 325197958, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stop[gopurs_runtime.Value]{1, gopurs_runtime.IntAdd(n_0.IntVal, int64(7))}))}
			}
		end_branch_1:
			return __t1
		}))
		refRd_st_3 := gopurs_runtime.AsEffectRef(stepRef_1_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		step_2_2 := refRd_val_3
		keptRef_3_4 := gopurs_runtime.NewEffectRef(BoxRec_Main_1700619174(Call_Main_collect__110832033(step_2_2, int64(1))))
		refRd_st_6 := gopurs_runtime.AsEffectRef(keptRef_3_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		first_4_5 := refRd_val_6
		__local_var_5_7 := GRec_Main_1700619174{false, int64(11), []int64{int64(3), int64(6), int64(9)}}
		__callback_fn_9 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_10 := __local_var_5_7
		__callback_fn_11 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_12 := first_4_5
		message_6_8 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_10)
			}
			return gopurs_runtime.Apply(__callback_fn_9, BoxRec_Main_1700619174(__callback_arg_10))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_9)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_11, __callback_arg_12).StrVal())
		_ = message_6_8
		var __t_and_17 bool = false
		if ((gopurs_runtime.RecordGet(first_4_5, "failed").IntVal) != (0)) != (true) {
			var __t_and_16 bool = false
			if (gopurs_runtime.RecordGet(first_4_5, "next").IntVal) == (__local_var_5_7.P_next) {
				arrayEq_arg_14 := gopurs_runtime.RecordGet(first_4_5, "values")
				_ = arrayEq_arg_14
				arrayEq_arg_15 := __local_var_5_7.P_values
				_ = arrayEq_arg_15
				__t_and_16 = func() bool {
					arrayEq_leftValue := arrayEq_arg_14
					arrayEq_rightValue := arrayEq_arg_15
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_17 = __t_and_16
		}
		result_7_13 := __t_and_17
		_ = result_7_13
		__local_var_8_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_8))
		_ = __local_var_8_18
		var __t21 gopurs_runtime.Value
		if (result_7_13) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_8_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_unused21_9_20 := __t21
		_ = _unused21_9_20
		__ffi_effect_arg_23 := message_6_8
		__ffi_effect_arg_24 := result_7_13
		_unused29_9_19 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_23, __ffi_effect_arg_24)
		_ = _unused29_9_19
		__local_var_10_25 := GRec_Main_1700619174{false, int64(11), []int64{int64(9)}}
		__local_var_11_26 := Call_Main_collect__110832033(step_2_2, int64(3))
		__callback_fn_28 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_29 := __local_var_10_25
		__callback_fn_30 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_31 := __local_var_11_26
		message_12_27 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_29)
			}
			return gopurs_runtime.Apply(__callback_fn_28, BoxRec_Main_1700619174(__callback_arg_29))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_28)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_31)
			}
			return gopurs_runtime.Apply(__callback_fn_30, BoxRec_Main_1700619174(__callback_arg_31))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_30)).StrVal())
		_ = message_12_27
		var __t_and_36 bool = false
		if (__local_var_11_26.P_failed) != (true) {
			var __t_and_35 bool = false
			if (__local_var_11_26.P_next) == (__local_var_10_25.P_next) {
				arrayEq_arg_33 := __local_var_11_26.P_values
				_ = arrayEq_arg_33
				arrayEq_arg_34 := __local_var_10_25.P_values
				_ = arrayEq_arg_34
				__t_and_35 = func() bool {
					arrayEq_leftValue := arrayEq_arg_33
					arrayEq_rightValue := arrayEq_arg_34
					arrayEq_left_35 := arrayEq_leftValue
					_ = arrayEq_left_35
					arrayEq_right_35 := arrayEq_rightValue
					_ = arrayEq_right_35
					return gopurs_runtime.EqualIntArray(arrayEq_left_35, arrayEq_right_35)
					return true
				}()
			}
			__t_and_36 = __t_and_35
		}
		result_13_32 := __t_and_36
		_ = result_13_32
		__local_var_14_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_27))
		_ = __local_var_14_37
		var __t40 gopurs_runtime.Value
		if (result_13_32) != (true) {
			__t40 = gopurs_runtime.Apply(__local_var_14_37, gopurs_runtime.Value{})
		} else {
			__t40 = Get_Data_Unit_unit()
		}
		_unused21_15_39 := __t40
		_ = _unused21_15_39
		__ffi_effect_arg_42 := message_12_27
		__ffi_effect_arg_43 := result_13_32
		_unused36_15_38 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_42, __ffi_effect_arg_43)
		_ = _unused36_15_38
		__local_var_16_44 := GRec_Main_1700619174{false, int64(12), []int64{}}
		__local_var_17_45 := Call_Main_collect__110832033(step_2_2, int64(5))
		__callback_fn_47 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_48 := __local_var_16_44
		__callback_fn_49 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_50 := __local_var_17_45
		message_18_46 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_48)
			}
			return gopurs_runtime.Apply(__callback_fn_47, BoxRec_Main_1700619174(__callback_arg_48))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_47)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_50)
			}
			return gopurs_runtime.Apply(__callback_fn_49, BoxRec_Main_1700619174(__callback_arg_50))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_49)).StrVal())
		_ = message_18_46
		var __t_and_55 bool = false
		if (__local_var_17_45.P_failed) != (true) {
			var __t_and_54 bool = false
			if (__local_var_17_45.P_next) == (__local_var_16_44.P_next) {
				arrayEq_arg_52 := __local_var_17_45.P_values
				_ = arrayEq_arg_52
				arrayEq_arg_53 := __local_var_16_44.P_values
				_ = arrayEq_arg_53
				__t_and_54 = func() bool {
					arrayEq_leftValue := arrayEq_arg_52
					arrayEq_rightValue := arrayEq_arg_53
					arrayEq_left_54 := arrayEq_leftValue
					_ = arrayEq_left_54
					arrayEq_right_54 := arrayEq_rightValue
					_ = arrayEq_right_54
					return gopurs_runtime.EqualIntArray(arrayEq_left_54, arrayEq_right_54)
					return true
				}()
			}
			__t_and_55 = __t_and_54
		}
		result_19_51 := __t_and_55
		_ = result_19_51
		__local_var_20_56 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_46))
		_ = __local_var_20_56
		var __t59 gopurs_runtime.Value
		if (result_19_51) != (true) {
			__t59 = gopurs_runtime.Apply(__local_var_20_56, gopurs_runtime.Value{})
		} else {
			__t59 = Get_Data_Unit_unit()
		}
		_unused21_21_58 := __t59
		_ = _unused21_21_58
		__ffi_effect_arg_61 := message_18_46
		__ffi_effect_arg_62 := result_19_51
		_unused43_21_57 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_61, __ffi_effect_arg_62)
		_ = _unused43_21_57
		refRd_st_64 := gopurs_runtime.AsEffectRef(keptRef_3_4)
		refRd_st_64.Mu.Lock()
		refRd_val_64 := refRd_st_64.Val
		refRd_st_64.Mu.Unlock()
		preserved_22_63 := refRd_val_64
		__local_var_23_65 := GRec_Main_1700619174{false, int64(11), []int64{int64(3), int64(6), int64(9)}}
		__callback_fn_67 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_68 := __local_var_23_65
		__callback_fn_69 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_70 := preserved_22_63
		message_24_66 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_68)
			}
			return gopurs_runtime.Apply(__callback_fn_67, BoxRec_Main_1700619174(__callback_arg_68))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_67)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_69, __callback_arg_70).StrVal())
		_ = message_24_66
		var __t_and_75 bool = false
		if ((gopurs_runtime.RecordGet(preserved_22_63, "failed").IntVal) != (0)) != (true) {
			var __t_and_74 bool = false
			if (gopurs_runtime.RecordGet(preserved_22_63, "next").IntVal) == (__local_var_23_65.P_next) {
				arrayEq_arg_72 := gopurs_runtime.RecordGet(preserved_22_63, "values")
				_ = arrayEq_arg_72
				arrayEq_arg_73 := __local_var_23_65.P_values
				_ = arrayEq_arg_73
				__t_and_74 = func() bool {
					arrayEq_leftValue := arrayEq_arg_72
					arrayEq_rightValue := arrayEq_arg_73
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_75 = __t_and_74
		}
		result_25_71 := __t_and_75
		_ = result_25_71
		__local_var_26_76 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_66))
		_ = __local_var_26_76
		var __t79 gopurs_runtime.Value
		if (result_25_71) != (true) {
			__t79 = gopurs_runtime.Apply(__local_var_26_76, gopurs_runtime.Value{})
		} else {
			__t79 = Get_Data_Unit_unit()
		}
		_unused21_27_78 := __t79
		_ = _unused21_27_78
		__ffi_effect_arg_81 := message_24_66
		__ffi_effect_arg_82 := result_25_71
		_unused53_27_77 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_81, __ffi_effect_arg_82)
		_ = _unused53_27_77
		__local_var_28_83 := GRec_Main_1700619174{true, int64(91), []int64{}}
		__st_array85 := []gopurs_runtime.Value{}
		_ = __st_array85
		__st_ref86 := int64(int64(0))
		__st_ref87 := true
		__st_ref88 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), gopurs_runtime.IntArray([]int64{}))
		for {
			if !(__st_ref87) {
				break
			}
			__st_value89 := int64(__st_ref86)
			_ = __st_value89
			var __st_branch90 gopurs_runtime.Value
			if (__st_value89) < (int64(2)) {
				__st_array85 = append(__st_array85, gopurs_runtime.Int(__st_value89))
				__st_value93 := int64(int64(len(__st_array85)))
				_ = __st_value93
				__st_ref86 = gopurs_runtime.IntAdd(__st_value89, int64(1))
				__st_value94 := int64(__st_ref86)
				_ = __st_value94
				__st_branch90 = Get_Data_Unit_unit()
			} else {
				__st_ref88 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(91)), gopurs_runtime.IntArray([]int64{}))
				__st_value91 := __st_ref88
				_ = __st_value91
				__st_ref87 = false
				__st_value92 := __st_ref87
				_ = __st_value92
				__st_branch90 = Get_Data_Unit_unit()
			}
			_ = __st_branch90
		}
		__st_value95 := gopurs_runtime.Value{}
		_ = __st_value95
		__local_var_29_84 := __st_ref88
		__callback_fn_97 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_98 := __local_var_28_83
		__callback_fn_99 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_100 := __local_var_29_84
		message_30_96 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_98)
			}
			return gopurs_runtime.Apply(__callback_fn_97, BoxRec_Main_1700619174(__callback_arg_98))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_97)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_99, __callback_arg_100).StrVal())
		_ = message_30_96
		var __t_and_105 bool = false
		if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "failed")
		}(__local_var_29_84).IntVal) != (0) {
			var __t_and_104 bool = false
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "next")
			}(__local_var_29_84).IntVal) == (__local_var_28_83.P_next) {
				arrayEq_arg_102 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
						if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "values")
				}(__local_var_29_84)
				_ = arrayEq_arg_102
				arrayEq_arg_103 := __local_var_28_83.P_values
				_ = arrayEq_arg_103
				__t_and_104 = func() bool {
					arrayEq_leftValue := arrayEq_arg_102
					arrayEq_rightValue := arrayEq_arg_103
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_105 = __t_and_104
		}
		result_31_101 := __t_and_105
		_ = result_31_101
		__local_var_32_106 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_96))
		_ = __local_var_32_106
		var __t109 gopurs_runtime.Value
		if (result_31_101) != (true) {
			__t109 = gopurs_runtime.Apply(__local_var_32_106, gopurs_runtime.Value{})
		} else {
			__t109 = Get_Data_Unit_unit()
		}
		_unused21_33_108 := __t109
		_ = _unused21_33_108
		__ffi_effect_arg_111 := message_30_96
		__ffi_effect_arg_112 := result_31_101
		_unused64_33_107 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_111, __ffi_effect_arg_112)
		_ = _unused64_33_107
		__local_var_34_113 := GRec_Main_681564162{false, int64(2), []string{"λ😀", "λ😀"}}
		__st_array115 := []gopurs_runtime.Value{}
		_ = __st_array115
		__st_ref116 := int64(int64(0))
		__st_ref117 := true
		__st_ref118 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), gopurs_runtime.StringArray([]string{}))
		for {
			if !(__st_ref117) {
				break
			}
			__st_value119 := int64(__st_ref116)
			_ = __st_value119
			var __st_branch120 gopurs_runtime.Value
			if (__st_value119) < (int64(2)) {
				__st_array115 = append(__st_array115, gopurs_runtime.StrWithCodeUnits("λ😀", 3))
				__st_value125 := int64(int64(len(__st_array115)))
				_ = __st_value125
				__st_ref116 = gopurs_runtime.IntAdd(__st_value119, int64(1))
				__st_value126 := int64(__st_ref116)
				_ = __st_value126
				__st_branch120 = Get_Data_Unit_unit()
			} else {
				__st_frozen121 := make([]gopurs_runtime.Value, len(__st_array115))
				copy(__st_frozen121, __st_array115)
				__st_value122 := __st_frozen121
				__st_ref118 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(__st_value119), gopurs_runtime.Array(__st_value122))
				__st_value123 := __st_ref118
				_ = __st_value123
				__st_ref117 = false
				__st_value124 := __st_ref117
				_ = __st_value124
				__st_branch120 = Get_Data_Unit_unit()
			}
			_ = __st_branch120
		}
		__st_value127 := gopurs_runtime.Value{}
		_ = __st_value127
		__local_var_35_114 := __st_ref118
		__callback_fn_129 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_130 := __local_var_34_113
		__callback_fn_131 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_132 := __local_var_35_114
		message_36_128 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_681564162) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_130)
			}
			return gopurs_runtime.Apply(__callback_fn_129, BoxRec_Main_681564162(__callback_arg_130))
		}(gopurs_runtime.FunctionData[func(GRec_Main_681564162) gopurs_runtime.Value](__callback_fn_129)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_131, __callback_arg_132).StrVal())
		_ = message_36_128
		var __t_and_137 bool = false
		if ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "failed")
		}(__local_var_35_114).IntVal) != (0)) != (true) {
			var __t_and_136 bool = false
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "next")
			}(__local_var_35_114).IntVal) == (__local_var_34_113.P_next) {
				arrayEq_arg_134 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
						if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "values")
				}(__local_var_35_114)
				_ = arrayEq_arg_134
				arrayEq_arg_135 := __local_var_34_113.P_values
				_ = arrayEq_arg_135
				__t_and_136 = func() bool {
					arrayEq_leftValue := arrayEq_arg_134
					arrayEq_rightValue := arrayEq_arg_135
					return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_137 = __t_and_136
		}
		result_37_133 := __t_and_137
		_ = result_37_133
		__local_var_38_138 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_128))
		_ = __local_var_38_138
		var __t141 gopurs_runtime.Value
		if (result_37_133) != (true) {
			__t141 = gopurs_runtime.Apply(__local_var_38_138, gopurs_runtime.Value{})
		} else {
			__t141 = Get_Data_Unit_unit()
		}
		_unused21_39_140 := __t141
		_ = _unused21_39_140
		__ffi_effect_arg_143 := message_36_128
		__ffi_effect_arg_144 := result_37_133
		_unused75_39_139 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_143, __ffi_effect_arg_144)
		_ = _unused75_39_139
		__local_var_40_145 := GRec_Main_677406272{false, int64(2), [][]int64{[]int64{int64(0), int64(1)}, []int64{int64(1), int64(2)}}}
		__st_array147 := []gopurs_runtime.Value{}
		_ = __st_array147
		__st_ref148 := int64(int64(0))
		__st_ref149 := true
		__st_ref150 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), func() gopurs_runtime.Value {
			arr := [][]int64{}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}())
		for {
			if !(__st_ref149) {
				break
			}
			__st_value151 := int64(__st_ref148)
			_ = __st_value151
			var __st_branch152 gopurs_runtime.Value
			if (__st_value151) < (int64(2)) {
				__st_array147 = append(__st_array147, gopurs_runtime.IntArray([]int64{__st_value151, gopurs_runtime.IntAdd(__st_value151, int64(1))}))
				__st_value157 := int64(int64(len(__st_array147)))
				_ = __st_value157
				__st_ref148 = gopurs_runtime.IntAdd(__st_value151, int64(1))
				__st_value158 := int64(__st_ref148)
				_ = __st_value158
				__st_branch152 = Get_Data_Unit_unit()
			} else {
				__st_frozen153 := make([]gopurs_runtime.Value, len(__st_array147))
				copy(__st_frozen153, __st_array147)
				__st_value154 := __st_frozen153
				__st_ref150 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(__st_value151), gopurs_runtime.Array(__st_value154))
				__st_value155 := __st_ref150
				_ = __st_value155
				__st_ref149 = false
				__st_value156 := __st_ref149
				_ = __st_value156
				__st_branch152 = Get_Data_Unit_unit()
			}
			_ = __st_branch152
		}
		__st_value159 := gopurs_runtime.Value{}
		_ = __st_value159
		__local_var_41_146 := __st_ref150
		__callback_fn_161 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_940452149_1386611502((&Constructor_Data_Show_Show[[][]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_162 := __local_var_40_145
		__callback_fn_163 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_940452149_1386611502((&Constructor_Data_Show_Show[[][]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_164 := __local_var_41_146
		message_42_160 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_677406272) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_162)
			}
			return gopurs_runtime.Apply(__callback_fn_161, BoxRec_Main_677406272(__callback_arg_162))
		}(gopurs_runtime.FunctionData[func(GRec_Main_677406272) gopurs_runtime.Value](__callback_fn_161)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_163, __callback_arg_164).StrVal())
		result_43_165 := (((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "failed")
		}(__local_var_41_146).IntVal) != (0)) != (true)) && (((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "next")
		}(__local_var_41_146).IntVal) == (__local_var_40_145.P_next)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_9()).V0, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "values")
		}(__local_var_41_146), func() gopurs_runtime.Value {
			arr := __local_var_40_145.P_values
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).IntVal) != (0)))
		_ = result_43_165
		__local_var_44_166 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_160))
		_ = __local_var_44_166
		var __t169 gopurs_runtime.Value
		if (result_43_165) != (true) {
			__t169 = gopurs_runtime.Apply(__local_var_44_166, gopurs_runtime.Value{})
		} else {
			__t169 = Get_Data_Unit_unit()
		}
		_unused21_45_168 := __t169
		_ = _unused21_45_168
		__ffi_effect_arg_171 := message_42_160
		__ffi_effect_arg_172 := result_43_165
		_unused90_45_167 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_171, __ffi_effect_arg_172)
		_ = _unused90_45_167
		__local_var_46_174 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		input_46_173 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_46_174, gopurs_runtime.Value{})
		__local_var_47_175 := []int64{int64(11), int64(12)}
		__local_var_48_176 := Call_Main_operationResults(input_46_173.IntVal)
		message_49_177 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_47_175)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_48_176)).StrVal())
		arrayEq_arg_179 := __local_var_48_176
		_ = arrayEq_arg_179
		arrayEq_arg_180 := __local_var_47_175
		_ = arrayEq_arg_180
		result_50_178 := func() bool {
			arrayEq_leftValue := arrayEq_arg_179
			arrayEq_rightValue := arrayEq_arg_180
			arrayEq_left_181 := arrayEq_leftValue
			_ = arrayEq_left_181
			arrayEq_right_181 := arrayEq_rightValue
			_ = arrayEq_right_181
			return gopurs_runtime.EqualIntArray(arrayEq_left_181, arrayEq_right_181)
			return true
		}()
		_ = result_50_178
		__local_var_51_181 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_177))
		_ = __local_var_51_181
		var __t184 gopurs_runtime.Value
		if (result_50_178) != (true) {
			__t184 = gopurs_runtime.Apply(__local_var_51_181, gopurs_runtime.Value{})
		} else {
			__t184 = Get_Data_Unit_unit()
		}
		_unused21_52_183 := __t184
		_ = _unused21_52_183
		__ffi_effect_arg_186 := message_49_177
		__ffi_effect_arg_187 := result_50_178
		_unused104_52_182 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_186, __ffi_effect_arg_187)
		_ = _unused104_52_182
		__local_var_53_188 := Call_Main_skipLoop(input_46_173.IntVal)
		message_54_189 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_53_188))
		result_55_190 := (__local_var_53_188) == (int64(10))
		_ = result_55_190
		__local_var_56_191 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_189))
		_ = __local_var_56_191
		var __t194 gopurs_runtime.Value
		if (result_55_190) != (true) {
			__t194 = gopurs_runtime.Apply(__local_var_56_191, gopurs_runtime.Value{})
		} else {
			__t194 = Get_Data_Unit_unit()
		}
		_unused21_57_193 := __t194
		_ = _unused21_57_193
		__ffi_effect_arg_196 := message_54_189
		__ffi_effect_arg_197 := result_55_190
		_unused109_57_192 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_196, __ffi_effect_arg_197)
		_ = _unused109_57_192
		__local_var_58_198 := GRec_Main_1112261219{[]int64{int64(10), int64(11)}, []int64{int64(10)}}
		__local_var_59_199 := Call_Main_freezeSnapshot(input_46_173.IntVal)
		__callback_fn_201 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_35()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))})), "show")
		__callback_arg_202 := __local_var_58_198
		__callback_fn_203 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_35()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))})), "show")
		__callback_arg_204 := __local_var_59_199
		message_60_200 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1112261219) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_202)
			}
			return gopurs_runtime.Apply(__callback_fn_201, BoxRec_Main_1112261219(__callback_arg_202))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1112261219) gopurs_runtime.Value](__callback_fn_201)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1112261219) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_204)
			}
			return gopurs_runtime.Apply(__callback_fn_203, BoxRec_Main_1112261219(__callback_arg_204))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1112261219) gopurs_runtime.Value](__callback_fn_203)).StrVal())
		_ = message_60_200
		arrayEq_arg_206 := __local_var_59_199.P_after
		_ = arrayEq_arg_206
		arrayEq_arg_207 := __local_var_58_198.P_after
		_ = arrayEq_arg_207
		var __t_and_210 bool = false
		if func() bool {
			arrayEq_leftValue := arrayEq_arg_206
			arrayEq_rightValue := arrayEq_arg_207
			arrayEq_left_208 := arrayEq_leftValue
			_ = arrayEq_left_208
			arrayEq_right_208 := arrayEq_rightValue
			_ = arrayEq_right_208
			return gopurs_runtime.EqualIntArray(arrayEq_left_208, arrayEq_right_208)
			return true
		}() {
			arrayEq_arg_208 := __local_var_59_199.P_before
			_ = arrayEq_arg_208
			arrayEq_arg_209 := __local_var_58_198.P_before
			_ = arrayEq_arg_209
			__t_and_210 = func() bool {
				arrayEq_leftValue := arrayEq_arg_208
				arrayEq_rightValue := arrayEq_arg_209
				arrayEq_left_210 := arrayEq_leftValue
				_ = arrayEq_left_210
				arrayEq_right_210 := arrayEq_rightValue
				_ = arrayEq_right_210
				return gopurs_runtime.EqualIntArray(arrayEq_left_210, arrayEq_right_210)
				return true
			}()
		}
		result_61_205 := __t_and_210
		_ = result_61_205
		__local_var_62_211 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_200))
		_ = __local_var_62_211
		var __t214 gopurs_runtime.Value
		if (result_61_205) != (true) {
			__t214 = gopurs_runtime.Apply(__local_var_62_211, gopurs_runtime.Value{})
		} else {
			__t214 = Get_Data_Unit_unit()
		}
		_unused21_63_213 := __t214
		_ = _unused21_63_213
		__ffi_effect_arg_216 := message_60_200
		__ffi_effect_arg_217 := result_61_205
		_unused116_63_212 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_216, __ffi_effect_arg_217)
		_ = _unused116_63_212
		__local_var_64_218 := Call_Main_aliasRead(input_46_173.IntVal)
		message_65_219 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(11)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_64_218))
		result_66_220 := (__local_var_64_218) == (int64(11))
		_ = result_66_220
		__local_var_67_221 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_65_219))
		_ = __local_var_67_221
		var __t224 gopurs_runtime.Value
		if (result_66_220) != (true) {
			__t224 = gopurs_runtime.Apply(__local_var_67_221, gopurs_runtime.Value{})
		} else {
			__t224 = Get_Data_Unit_unit()
		}
		_unused21_68_223 := __t224
		_ = _unused21_68_223
		__ffi_effect_arg_226 := message_65_219
		__ffi_effect_arg_227 := result_66_220
		_unused121_68_222 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_226, __ffi_effect_arg_227)
		_ = _unused121_68_222
		__local_var_69_228 := gopurs_runtime.Apply(Call_Main_snapshotRead(input_46_173.IntVal), gopurs_runtime.Int(int64(5))).IntVal
		message_70_229 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_69_228))
		result_71_230 := (__local_var_69_228) == (int64(15))
		_ = result_71_230
		__local_var_72_231 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_229))
		_ = __local_var_72_231
		var __t234 gopurs_runtime.Value
		if (result_71_230) != (true) {
			__t234 = gopurs_runtime.Apply(__local_var_72_231, gopurs_runtime.Value{})
		} else {
			__t234 = Get_Data_Unit_unit()
		}
		_unused21_73_233 := __t234
		_ = _unused21_73_233
		__ffi_effect_arg_236 := message_70_229
		__ffi_effect_arg_237 := result_71_230
		_unused126_73_232 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_236, __ffi_effect_arg_237)
		_ = _unused126_73_232
		__ffi_effect_arg_239 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_239)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_3
}

var cache_Main___cached_dict_4 gopurs_runtime.Value
var once_Main___cached_dict_4 sync.Once

func Get_Main___cached_dict_4() gopurs_runtime.Value {
	once_Main___cached_dict_4.Do(func() {
		cache_Main___cached_dict_4 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_940452149_1386611502((&Constructor_Data_Show_Show[[][]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl()))})))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main___cached_dict_4
}

var cache_Main___cached_dict_5 gopurs_runtime.Value
var once_Main___cached_dict_5 sync.Once

func Get_Main___cached_dict_5() gopurs_runtime.Value {
	once_Main___cached_dict_5.Do(func() {
		cache_Main___cached_dict_5 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_0()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})
	})
	return cache_Main___cached_dict_5
}

var cache_Main___cached_dict_6 gopurs_runtime.Value
var once_Main___cached_dict_6 sync.Once

func Get_Main___cached_dict_6() gopurs_runtime.Value {
	once_Main___cached_dict_6.Do(func() {
		cache_Main___cached_dict_6 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_6
}

var cache_Main___cached_dict_7 gopurs_runtime.Value
var once_Main___cached_dict_7 sync.Once

func Get_Main___cached_dict_7() gopurs_runtime.Value {
	once_Main___cached_dict_7.Do(func() {
		cache_Main___cached_dict_7 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main___cached_dict_7
}

var cache_Main___cached_dict_8 gopurs_runtime.Value
var once_Main___cached_dict_8 sync.Once

func Get_Main___cached_dict_8() gopurs_runtime.Value {
	once_Main___cached_dict_8.Do(func() {
		cache_Main___cached_dict_8 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_35()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_33()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main__dollar_dict_8()))})
	})
	return cache_Main___cached_dict_8
}

var cache_Main___cached_dict_9 gopurs_runtime.Value
var once_Main___cached_dict_9 sync.Once

func Get_Main___cached_dict_9() gopurs_runtime.Value {
	once_Main___cached_dict_9.Do(func() {
		cache_Main___cached_dict_9 = Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main___cached_dict_9
}

type Constructor_Main_Emit[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 int64
}

type Constructor_Main_Stop[T_a any] struct {
	Rc uint32
	V0 int64
}

type Constructor_Main_Failed[T_a any] struct {
	Rc uint32
	V0 int64
}

func Call_Main_collect(step_0 gopurs_runtime.Value, start_1 int64) GRec_Main_1397936957 {
	__st_array0 := []gopurs_runtime.Value{}
	_ = __st_array0
	__st_ref1 := int64(start_1)
	__st_ref2 := true
	__st_ref3 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(start_1), gopurs_runtime.Array(nil))
	for {
		if !(__st_ref2) {
			break
		}
		__st_value4 := int64(__st_ref1)
		__st_value5 := gopurs_runtime.Apply(step_0, gopurs_runtime.Int(__st_value4))
		_ = __st_value5
		var __st_branch6 gopurs_runtime.Value
		if __st_value5.Type == 9 && __st_value5.IntVal == 621001451 {
			__st_array0 = append(__st_array0, (*Constructor_Main_Emit[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0)
			__st_value13 := int64(int64(len(__st_array0)))
			_ = __st_value13
			__st_ref1 = (*Constructor_Main_Emit[gopurs_runtime.Value])(__st_value5.UnsafePtr).V1
			__st_value14 := int64(__st_ref1)
			_ = __st_value14
			__st_branch6 = Get_Data_Unit_unit()
		} else {
			if __st_value5.Type == 9 && __st_value5.IntVal == 325197958 {
				__st_frozen9 := make([]gopurs_runtime.Value, len(__st_array0))
				copy(__st_frozen9, __st_array0)
				__st_value10 := __st_frozen9
				__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int((*Constructor_Main_Stop[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(__st_value10))
				__st_value11 := __st_ref3
				_ = __st_value11
				__st_ref2 = false
				__st_value12 := __st_ref2
				_ = __st_value12
				__st_branch6 = Get_Data_Unit_unit()
			} else {
				if __st_value5.Type == 9 && __st_value5.IntVal == 270449853 {
					__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(true), gopurs_runtime.Int((*Constructor_Main_Failed[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(nil))
					__st_value7 := __st_ref3
					_ = __st_value7
					__st_ref2 = false
					__st_value8 := __st_ref2
					_ = __st_value8
					__st_branch6 = Get_Data_Unit_unit()
				} else {
					__st_branch6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			}
		}
		_ = __st_branch6
	}
	__st_value15 := gopurs_runtime.Value{}
	_ = __st_value15
	return UnboxRec_Main_1397936957(__st_ref3)
}

func Call_Main_collect__2173325217(step_0 gopurs_runtime.Value, start_1 int64) GRec_Main_677406272 {
	__st_array0 := []gopurs_runtime.Value{}
	_ = __st_array0
	__st_ref1 := int64(start_1)
	__st_ref2 := true
	__st_ref3 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(start_1), func() gopurs_runtime.Value {
		arr := [][]int64{}
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.IntArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}())
	for {
		if !(__st_ref2) {
			break
		}
		__st_value4 := int64(__st_ref1)
		__st_value5 := gopurs_runtime.Apply(step_0, gopurs_runtime.Int(__st_value4))
		_ = __st_value5
		var __st_branch6 gopurs_runtime.Value
		if __st_value5.Type == 9 && __st_value5.IntVal == 621001451 {
			__st_array0 = append(__st_array0, (*Constructor_Main_Emit[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0)
			__st_value13 := int64(int64(len(__st_array0)))
			_ = __st_value13
			__st_ref1 = (*Constructor_Main_Emit[gopurs_runtime.Value])(__st_value5.UnsafePtr).V1
			__st_value14 := int64(__st_ref1)
			_ = __st_value14
			__st_branch6 = Get_Data_Unit_unit()
		} else {
			if __st_value5.Type == 9 && __st_value5.IntVal == 325197958 {
				__st_frozen9 := make([]gopurs_runtime.Value, len(__st_array0))
				copy(__st_frozen9, __st_array0)
				__st_value10 := __st_frozen9
				__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int((*Constructor_Main_Stop[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(__st_value10))
				__st_value11 := __st_ref3
				_ = __st_value11
				__st_ref2 = false
				__st_value12 := __st_ref2
				_ = __st_value12
				__st_branch6 = Get_Data_Unit_unit()
			} else {
				if __st_value5.Type == 9 && __st_value5.IntVal == 270449853 {
					__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(true), gopurs_runtime.Int((*Constructor_Main_Failed[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), func() gopurs_runtime.Value {
						arr := [][]int64{}
						boxed := make([]gopurs_runtime.Value, len(arr))
						for i, v := range arr {
							boxed[i] = gopurs_runtime.IntArray(v)
						}
						return gopurs_runtime.Array(boxed)
					}())
					__st_value7 := __st_ref3
					_ = __st_value7
					__st_ref2 = false
					__st_value8 := __st_ref2
					_ = __st_value8
					__st_branch6 = Get_Data_Unit_unit()
				} else {
					__st_branch6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			}
		}
		_ = __st_branch6
	}
	__st_value15 := gopurs_runtime.Value{}
	_ = __st_value15
	return UnboxRec_Main_677406272(__st_ref3)
}

func Call_Main_collect__110832033(step_0 gopurs_runtime.Value, start_1 int64) GRec_Main_1700619174 {
	__st_array0 := []gopurs_runtime.Value{}
	_ = __st_array0
	__st_ref1 := int64(start_1)
	__st_ref2 := true
	__st_ref3 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(start_1), gopurs_runtime.IntArray([]int64{}))
	for {
		if !(__st_ref2) {
			break
		}
		__st_value4 := int64(__st_ref1)
		__st_value5 := gopurs_runtime.Apply(step_0, gopurs_runtime.Int(__st_value4))
		_ = __st_value5
		var __st_branch6 gopurs_runtime.Value
		if __st_value5.Type == 9 && __st_value5.IntVal == 621001451 {
			__st_array0 = append(__st_array0, (*Constructor_Main_Emit[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0)
			__st_value13 := int64(int64(len(__st_array0)))
			_ = __st_value13
			__st_ref1 = (*Constructor_Main_Emit[gopurs_runtime.Value])(__st_value5.UnsafePtr).V1
			__st_value14 := int64(__st_ref1)
			_ = __st_value14
			__st_branch6 = Get_Data_Unit_unit()
		} else {
			if __st_value5.Type == 9 && __st_value5.IntVal == 325197958 {
				__st_frozen9 := make([]gopurs_runtime.Value, len(__st_array0))
				copy(__st_frozen9, __st_array0)
				__st_value10 := __st_frozen9
				__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int((*Constructor_Main_Stop[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(__st_value10))
				__st_value11 := __st_ref3
				_ = __st_value11
				__st_ref2 = false
				__st_value12 := __st_ref2
				_ = __st_value12
				__st_branch6 = Get_Data_Unit_unit()
			} else {
				if __st_value5.Type == 9 && __st_value5.IntVal == 270449853 {
					__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(true), gopurs_runtime.Int((*Constructor_Main_Failed[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.IntArray([]int64{}))
					__st_value7 := __st_ref3
					_ = __st_value7
					__st_ref2 = false
					__st_value8 := __st_ref2
					_ = __st_value8
					__st_branch6 = Get_Data_Unit_unit()
				} else {
					__st_branch6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			}
		}
		_ = __st_branch6
	}
	__st_value15 := gopurs_runtime.Value{}
	_ = __st_value15
	return UnboxRec_Main_1700619174(__st_ref3)
}

func Call_Main_collect__1788204577(step_0 gopurs_runtime.Value, start_1 int64) GRec_Main_681564162 {
	__st_array0 := []gopurs_runtime.Value{}
	_ = __st_array0
	__st_ref1 := int64(start_1)
	__st_ref2 := true
	__st_ref3 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int(start_1), gopurs_runtime.StringArray([]string{}))
	for {
		if !(__st_ref2) {
			break
		}
		__st_value4 := int64(__st_ref1)
		__st_value5 := gopurs_runtime.Apply(step_0, gopurs_runtime.Int(__st_value4))
		_ = __st_value5
		var __st_branch6 gopurs_runtime.Value
		if __st_value5.Type == 9 && __st_value5.IntVal == 621001451 {
			__st_array0 = append(__st_array0, (*Constructor_Main_Emit[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0)
			__st_value13 := int64(int64(len(__st_array0)))
			_ = __st_value13
			__st_ref1 = (*Constructor_Main_Emit[gopurs_runtime.Value])(__st_value5.UnsafePtr).V1
			__st_value14 := int64(__st_ref1)
			_ = __st_value14
			__st_branch6 = Get_Data_Unit_unit()
		} else {
			if __st_value5.Type == 9 && __st_value5.IntVal == 325197958 {
				__st_frozen9 := make([]gopurs_runtime.Value, len(__st_array0))
				copy(__st_frozen9, __st_array0)
				__st_value10 := __st_frozen9
				__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(false), gopurs_runtime.Int((*Constructor_Main_Stop[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(__st_value10))
				__st_value11 := __st_ref3
				_ = __st_value11
				__st_ref2 = false
				__st_value12 := __st_ref2
				_ = __st_value12
				__st_branch6 = Get_Data_Unit_unit()
			} else {
				if __st_value5.Type == 9 && __st_value5.IntVal == 270449853 {
					__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(true), gopurs_runtime.Int((*Constructor_Main_Failed[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.StringArray([]string{}))
					__st_value7 := __st_ref3
					_ = __st_value7
					__st_ref2 = false
					__st_value8 := __st_ref2
					_ = __st_value8
					__st_branch6 = Get_Data_Unit_unit()
				} else {
					__st_branch6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			}
		}
		_ = __st_branch6
	}
	__st_value15 := gopurs_runtime.Value{}
	_ = __st_value15
	return UnboxRec_Main_681564162(__st_ref3)
}

func Call_Main_operationResults(initial_0 int64) []int64 {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Int(initial_0))
	cell_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
	values_3_2 := gopurs_runtime.STArrayNew()
	assigned_4_3 := gopurs_runtime.WriteSTRef(cell_2_1, gopurs_runtime.Int(gopurs_runtime.IntAdd(initial_0, int64(1)))).IntVal
	count_5_4 := gopurs_runtime.STArrayPushInt(values_3_2, assigned_4_3)
	current_6_5 := gopurs_runtime.ReadSTRef(cell_2_1)
	_unused33_7_6 := gopurs_runtime.STArrayPushInt(values_3_2, gopurs_runtime.IntAdd(current_6_5.IntVal, count_5_4))
	_ = _unused33_7_6
	return gopurs_runtime.UnboxIntArray(gopurs_runtime.STArrayUnsafeFreeze(values_3_2))
}

func Call_Main_skipLoop(initial_0 int64) int64 {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Int(initial_0))
	cell_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
	_unused23_3_2 := gopurs_runtime.Apply3(Get_Control_Monad_ST_Internal_while(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(false)
	}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		current_3_3 := gopurs_runtime.ReadSTRef(cell_2_1)
		__local_var_4_4 := gopurs_runtime.WriteSTRef(cell_2_1, gopurs_runtime.Int(gopurs_runtime.IntAdd(current_3_3.IntVal, int64(1)))).IntVal
		_ = __local_var_4_4
		return Get_Data_Unit_unit()
	}), gopurs_runtime.Value{})
	_ = _unused23_3_2
	return gopurs_runtime.ReadSTRef(cell_2_1).IntVal
}

func Call_Main_freezeSnapshot(initial_0 int64) GRec_Main_1112261219 {
	values_1_0 := gopurs_runtime.STArrayNew()
	_unused11_2_1 := gopurs_runtime.STArrayPushInt(values_1_0, initial_0)
	_ = _unused11_2_1
	before_3_2 := gopurs_runtime.STArrayFreeze(values_1_0)
	_unused23_4_3 := gopurs_runtime.STArrayPushInt(values_1_0, gopurs_runtime.IntAdd(initial_0, int64(1)))
	_ = _unused23_4_3
	after_5_4 := gopurs_runtime.STArrayUnsafeFreeze(values_1_0)
	return GRec_Main_1112261219{gopurs_runtime.UnboxIntArray(after_5_4), gopurs_runtime.UnboxIntArray(before_3_2)}
}

func Call_Main_aliasRead(initial_0 int64) int64 {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Int(initial_0))
	cell_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
	_unused15_3_2 := gopurs_runtime.WriteSTRef(cell_2_1, gopurs_runtime.Int(gopurs_runtime.IntAdd(initial_0, int64(1)))).IntVal
	_ = _unused15_3_2
	return gopurs_runtime.ReadSTRef(cell_2_1).IntVal
}

func Call_Main_snapshotRead(initial_0 int64) gopurs_runtime.Value {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Int(initial_0))
	cell_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
	value_3_2 := gopurs_runtime.ReadSTRef(cell_2_1)
	_unused17_4_3 := gopurs_runtime.WriteSTRef(cell_2_1, gopurs_runtime.Int(gopurs_runtime.IntAdd(initial_0, int64(1)))).IntVal
	_ = _unused17_4_3
	return gopurs_runtime.Func(func(offset_5 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_3_2.IntVal, offset_5.IntVal))
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("failed", "next", "values")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_1386611502_1469227923(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]int64])(unsafe.Pointer(in))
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

func Rebox_Main_2168779490_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_1112261219]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2321845281_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_677406272]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3029796611_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_681564162]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3343078663_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_1700619174]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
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

func Rebox_Main_3790796878_131790935(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]string])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_228085653(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[][]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[][]int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_378698611(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]int64])(unsafe.Pointer(in))
}

func Rebox_Main_940452149_1386611502(in *Constructor_Data_Show_Show[[][]int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_1397936957(orig gopurs_runtime.Value) GRec_Main_1397936957 {
	_ = orig
	clone := struct {
		P_failed bool
		P_next   int64
		P_values []gopurs_runtime.Value
	}{}
	clone.P_failed = (gopurs_runtime.RecordGet(orig, "failed").IntVal) != (0)
	clone.P_next = gopurs_runtime.RecordGet(orig, "next").IntVal
	clone.P_values = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "values"))
	return clone
}

func UnboxRec_Main_1700619174(orig gopurs_runtime.Value) GRec_Main_1700619174 {
	_ = orig
	clone := struct {
		P_failed bool
		P_next   int64
		P_values []int64
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 == Get___gopurs_record_keys_Main_0() || (recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "failed" && recordProjection_data.RecordKeys3.K1 == "next" && recordProjection_data.RecordKeys3.K2 == "values") {
			clone.P_failed = (recordProjection_data.V0.IntVal) != (0)
			clone.P_next = recordProjection_data.V1.IntVal
			clone.P_values = gopurs_runtime.BorrowIntArray(recordProjection_data.V2)
			return clone
		}
	}
	clone.P_failed = (gopurs_runtime.RecordGet(orig, "failed").IntVal) != (0)
	clone.P_next = gopurs_runtime.RecordGet(orig, "next").IntVal
	clone.P_values = gopurs_runtime.BorrowIntArray(gopurs_runtime.RecordGet(orig, "values"))
	return clone
}

func UnboxRec_Main_677406272(orig gopurs_runtime.Value) GRec_Main_677406272 {
	_ = orig
	clone := struct {
		P_failed bool
		P_next   int64
		P_values [][]int64
	}{}
	clone.P_failed = (gopurs_runtime.RecordGet(orig, "failed").IntVal) != (0)
	clone.P_next = gopurs_runtime.RecordGet(orig, "next").IntVal
	clone.P_values = func() [][]int64 {
		arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "values"))
		unboxed := make([][]int64, len(arr))
		for i, v := range arr {
			unboxed[i] = gopurs_runtime.BorrowIntArray(v)
		}
		return unboxed
	}()
	return clone
}

func UnboxRec_Main_681564162(orig gopurs_runtime.Value) GRec_Main_681564162 {
	_ = orig
	clone := struct {
		P_failed bool
		P_next   int64
		P_values []string
	}{}
	clone.P_failed = (gopurs_runtime.RecordGet(orig, "failed").IntVal) != (0)
	clone.P_next = gopurs_runtime.RecordGet(orig, "next").IntVal
	clone.P_values = gopurs_runtime.BorrowStringArray(gopurs_runtime.RecordGet(orig, "values"))
	return clone
}

func BoxRec_Main_1112261219(orig GRec_Main_1112261219) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.IntArray(orig.P_after), gopurs_runtime.IntArray(orig.P_before))
}

func BoxRec_Main_1397936957(orig GRec_Main_1397936957) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), gopurs_runtime.Array(orig.P_values))
}

func BoxRec_Main_1700619174(orig GRec_Main_1700619174) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), gopurs_runtime.IntArray(orig.P_values))
}

func BoxRec_Main_677406272(orig GRec_Main_677406272) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), func() gopurs_runtime.Value {
		arr := orig.P_values
		boxed := make([]gopurs_runtime.Value, len(arr))
		for i, v := range arr {
			boxed[i] = gopurs_runtime.IntArray(v)
		}
		return gopurs_runtime.Array(boxed)
	}())
}

func BoxRec_Main_681564162(orig GRec_Main_681564162) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), gopurs_runtime.StringArray(orig.P_values))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys3("failed", "next", "values")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("after", "before")
