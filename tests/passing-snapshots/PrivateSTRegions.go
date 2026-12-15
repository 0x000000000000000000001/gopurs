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

var cache_Main_eqRowCons1 gopurs_runtime.Value
var once_Main_eqRowCons1 sync.Once

func Get_Main_eqRowCons1() gopurs_runtime.Value {
	once_Main_eqRowCons1.Do(func() {
		cache_Main_eqRowCons1 = gopurs_runtime.Apply(Get_Main_eqRowCons(), Get_Main_valuesIsSymbol())
	})
	return cache_Main_eqRowCons1
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
}

var cache_Main_nextIsSymbol gopurs_runtime.Value
var once_Main_nextIsSymbol sync.Once

func Get_Main_nextIsSymbol() gopurs_runtime.Value {
	once_Main_nextIsSymbol.Do(func() {
		cache_Main_nextIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("next", 4)
		}))
	})
	return cache_Main_nextIsSymbol
}

var cache_Main_failedIsSymbol gopurs_runtime.Value
var once_Main_failedIsSymbol sync.Once

func Get_Main_failedIsSymbol() gopurs_runtime.Value {
	once_Main_failedIsSymbol.Do(func() {
		cache_Main_failedIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("failed", 6)
		}))
	})
	return cache_Main_failedIsSymbol
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = func() gopurs_runtime.Value {
			__local_var_0_0 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray1()))
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3343078663_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1700619174]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "failed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "failed").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_1, "next").IntVal) == (gopurs_runtime.RecordGet(rb_2, "next").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_1, "values"), gopurs_runtime.RecordGet(rb_2, "values")).IntVal) != (0))))
			})})))}
		}()
	})
	return cache_Main_eqRec1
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
		cache_Main_showRecordFieldsCons = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), Get_Main_failedIsSymbol())
	})
	return cache_Main_showRecordFieldsCons
}

var cache_Main_showRecordFieldsCons1 gopurs_runtime.Value
var once_Main_showRecordFieldsCons1 sync.Once

func Get_Main_showRecordFieldsCons1() gopurs_runtime.Value {
	once_Main_showRecordFieldsCons1.Do(func() {
		cache_Main_showRecordFieldsCons1 = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), Get_Main_nextIsSymbol())
	})
	return cache_Main_showRecordFieldsCons1
}

var cache_Main_showRecordFieldsConsNil gopurs_runtime.Value
var once_Main_showRecordFieldsConsNil sync.Once

func Get_Main_showRecordFieldsConsNil() gopurs_runtime.Value {
	once_Main_showRecordFieldsConsNil.Do(func() {
		cache_Main_showRecordFieldsConsNil = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsConsNil(), Get_Main_valuesIsSymbol())
	})
	return cache_Main_showRecordFieldsConsNil
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = func() gopurs_runtime.Value {
			orig := struct {
				P_show gopurs_runtime.Value
			}{gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_show)
		}()
	})
	return cache_Main_showArray
}

var cache_Main_showRecord1 gopurs_runtime.Value
var once_Main_showRecord1 sync.Once

func Get_Main_showRecord1() gopurs_runtime.Value {
	once_Main_showRecord1.Do(func() {
		cache_Main_showRecord1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main_showRecord1
}

var cache_Main_eqRec2 gopurs_runtime.Value
var once_Main_eqRec2 sync.Once

func Get_Main_eqRec2() gopurs_runtime.Value {
	once_Main_eqRec2.Do(func() {
		cache_Main_eqRec2 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_3029796611_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_681564162]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "failed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "failed").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_1, "next").IntVal) == (gopurs_runtime.RecordGet(rb_2, "next").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_1, "values"), gopurs_runtime.RecordGet(rb_2, "values")).IntVal) != (0))))
			})})))}
		}()
	})
	return cache_Main_eqRec2
}

var cache_Main_showRecord2 gopurs_runtime.Value
var once_Main_showRecord2 sync.Once

func Get_Main_showRecord2() gopurs_runtime.Value {
	once_Main_showRecord2.Do(func() {
		cache_Main_showRecord2 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl()))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main_showRecord2
}

var cache_Main_eqRec3 gopurs_runtime.Value
var once_Main_eqRec3 sync.Once

func Get_Main_eqRec3() gopurs_runtime.Value {
	once_Main_eqRec3.Do(func() {
		cache_Main_eqRec3 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Eq_Eq[[][]int64] = Rebox_Main_3790796878_228085653(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2321845281_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_677406272]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(ra_1, "failed").IntVal) != (0)) == ((gopurs_runtime.RecordGet(rb_2, "failed").IntVal) != (0))) && (((gopurs_runtime.RecordGet(ra_1, "next").IntVal) == (gopurs_runtime.RecordGet(rb_2, "next").IntVal)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_1, "values"), gopurs_runtime.RecordGet(rb_2, "values")).IntVal) != (0))))
			})})))}
		}()
	})
	return cache_Main_eqRec3
}

var cache_Main_showRecord3 gopurs_runtime.Value
var once_Main_showRecord3 sync.Once

func Get_Main_showRecord3() gopurs_runtime.Value {
	once_Main_showRecord3.Do(func() {
		cache_Main_showRecord3 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}))
	})
	return cache_Main_showRecord3
}

var cache_Main_eqArray1 gopurs_runtime.Value
var once_Main_eqArray1 sync.Once

func Get_Main_eqArray1() gopurs_runtime.Value {
	once_Main_eqArray1.Do(func() {
		cache_Main_eqArray1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray1
}

var cache_Main_showArray1 gopurs_runtime.Value
var once_Main_showArray1 sync.Once

func Get_Main_showArray1() gopurs_runtime.Value {
	once_Main_showArray1.Do(func() {
		cache_Main_showArray1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1469227923_1386611502((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())})))}
	})
	return cache_Main_showArray1
}

var cache_Main_beforeIsSymbol gopurs_runtime.Value
var once_Main_beforeIsSymbol sync.Once

func Get_Main_beforeIsSymbol() gopurs_runtime.Value {
	once_Main_beforeIsSymbol.Do(func() {
		cache_Main_beforeIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("before", 6)
		}))
	})
	return cache_Main_beforeIsSymbol
}

var cache_Main_afterIsSymbol gopurs_runtime.Value
var once_Main_afterIsSymbol sync.Once

func Get_Main_afterIsSymbol() gopurs_runtime.Value {
	once_Main_afterIsSymbol.Do(func() {
		cache_Main_afterIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("after", 5)
		}))
	})
	return cache_Main_afterIsSymbol
}

var cache_Main_eqRec4 gopurs_runtime.Value
var once_Main_eqRec4 sync.Once

func Get_Main_eqRec4() gopurs_runtime.Value {
	once_Main_eqRec4.Do(func() {
		cache_Main_eqRec4 = func() gopurs_runtime.Value {
			__local_var_0_0 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray1()))
			__local_var_1_1 := Rebox_Main_3790796878_378698611(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqArray1()))
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2168779490_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_1112261219]{1, gopurs_runtime.Func2(func(ra_2 gopurs_runtime.Value, rb_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(((gopurs_runtime.Apply2(__local_var_1_1.V0, gopurs_runtime.RecordGet(ra_2, "after"), gopurs_runtime.RecordGet(rb_3, "after")).IntVal) != (0)) && ((gopurs_runtime.Apply2(__local_var_0_0.V0, gopurs_runtime.RecordGet(ra_2, "before"), gopurs_runtime.RecordGet(rb_3, "before")).IntVal) != (0)))
			})})))}
		}()
	})
	return cache_Main_eqRec4
}

var cache_Main_showRecord4 gopurs_runtime.Value
var once_Main_showRecord4 sync.Once

func Get_Main_showRecord4() gopurs_runtime.Value {
	once_Main_showRecord4.Do(func() {
		cache_Main_showRecord4 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_afterIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_beforeIsSymbol(), Get_Main_showArray()), Get_Main_showArray()))
	})
	return cache_Main_showRecord4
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

func Get_Main_snapshotRead() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_snapshotRead(initial_0_box.IntVal)
	})
}

func Get_Main_skipLoop() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_skipLoop(initial_0_box.IntVal))
	})
}

func Get_Main_operationResults() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.IntArray(Call_Main_operationResults(initial_0_box.IntVal))
	})
}

func Get_Main_freezeSnapshot() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1112261219(Call_Main_freezeSnapshot(initial_0_box.IntVal))
	})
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

func Get_Main_aliasRead() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_aliasRead(initial_0_box.IntVal))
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
		_ = first_4_5
		__local_var_5_7 := GRec_Main_1700619174{false, int64(11), []int64{int64(3), int64(6), int64(9)}}
		_ = __local_var_5_7
		var __t_and_12 bool = false
		if ((gopurs_runtime.RecordGet(first_4_5, "failed").IntVal) != (0)) != (true) {
			var __t_and_11 bool = false
			if (gopurs_runtime.RecordGet(first_4_5, "next").IntVal) == (__local_var_5_7.P_next) {
				arrayEq_arg_9 := gopurs_runtime.RecordGet(first_4_5, "values")
				_ = arrayEq_arg_9
				arrayEq_arg_10 := __local_var_5_7.P_values
				_ = arrayEq_arg_10
				__t_and_11 = func() bool {
					arrayEq_leftValue := arrayEq_arg_9
					arrayEq_rightValue := arrayEq_arg_10
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_12 = __t_and_11
		}
		result_6_8 := __t_and_12
		_ = result_6_8
		__callback_fn_14 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_15 := __local_var_5_7
		__callback_fn_16 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_17 := first_4_5
		message_7_13 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_15)
			}
			return gopurs_runtime.Apply(__callback_fn_14, BoxRec_Main_1700619174(__callback_arg_15))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_14)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_16, __callback_arg_17).StrVal())
		__local_var_8_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_13))
		_ = __local_var_8_18
		var __t21 gopurs_runtime.Value
		if (result_6_8) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_8_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_20 := __t21
		_ = _dollar___unused_9_20
		__ffi_effect_arg_23 := message_7_13
		__ffi_effect_arg_24 := result_6_8
		_dollar___unused_9_19 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_23, __ffi_effect_arg_24)
		_ = _dollar___unused_9_19
		__local_var_10_25 := GRec_Main_1700619174{false, int64(11), []int64{int64(9)}}
		_ = __local_var_10_25
		__local_var_11_26 := Call_Main_collect__110832033(step_2_2, int64(3))
		_ = __local_var_11_26
		var __t_and_31 bool = false
		if (__local_var_11_26.P_failed) != (true) {
			var __t_and_30 bool = false
			if (__local_var_11_26.P_next) == (__local_var_10_25.P_next) {
				arrayEq_arg_28 := __local_var_11_26.P_values
				_ = arrayEq_arg_28
				arrayEq_arg_29 := __local_var_10_25.P_values
				_ = arrayEq_arg_29
				__t_and_30 = func() bool {
					arrayEq_leftValue := arrayEq_arg_28
					arrayEq_rightValue := arrayEq_arg_29
					arrayEq_left_30 := arrayEq_leftValue
					_ = arrayEq_left_30
					arrayEq_right_30 := arrayEq_rightValue
					_ = arrayEq_right_30
					return gopurs_runtime.EqualIntArray(arrayEq_left_30, arrayEq_right_30)
					return true
				}()
			}
			__t_and_31 = __t_and_30
		}
		result_12_27 := __t_and_31
		_ = result_12_27
		__callback_fn_33 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_34 := __local_var_10_25
		__callback_fn_35 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_36 := __local_var_11_26
		message_13_32 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_34)
			}
			return gopurs_runtime.Apply(__callback_fn_33, BoxRec_Main_1700619174(__callback_arg_34))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_33)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_36)
			}
			return gopurs_runtime.Apply(__callback_fn_35, BoxRec_Main_1700619174(__callback_arg_36))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_35)).StrVal())
		__local_var_14_37 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_13_32))
		_ = __local_var_14_37
		var __t40 gopurs_runtime.Value
		if (result_12_27) != (true) {
			__t40 = gopurs_runtime.Apply(__local_var_14_37, gopurs_runtime.Value{})
		} else {
			__t40 = Get_Data_Unit_unit()
		}
		_dollar___unused_15_39 := __t40
		_ = _dollar___unused_15_39
		__ffi_effect_arg_42 := message_13_32
		__ffi_effect_arg_43 := result_12_27
		_dollar___unused_15_38 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_42, __ffi_effect_arg_43)
		_ = _dollar___unused_15_38
		__local_var_16_44 := GRec_Main_1700619174{false, int64(12), []int64{}}
		_ = __local_var_16_44
		__local_var_17_45 := Call_Main_collect__110832033(step_2_2, int64(5))
		_ = __local_var_17_45
		var __t_and_50 bool = false
		if (__local_var_17_45.P_failed) != (true) {
			var __t_and_49 bool = false
			if (__local_var_17_45.P_next) == (__local_var_16_44.P_next) {
				arrayEq_arg_47 := __local_var_17_45.P_values
				_ = arrayEq_arg_47
				arrayEq_arg_48 := __local_var_16_44.P_values
				_ = arrayEq_arg_48
				__t_and_49 = func() bool {
					arrayEq_leftValue := arrayEq_arg_47
					arrayEq_rightValue := arrayEq_arg_48
					arrayEq_left_49 := arrayEq_leftValue
					_ = arrayEq_left_49
					arrayEq_right_49 := arrayEq_rightValue
					_ = arrayEq_right_49
					return gopurs_runtime.EqualIntArray(arrayEq_left_49, arrayEq_right_49)
					return true
				}()
			}
			__t_and_50 = __t_and_49
		}
		result_18_46 := __t_and_50
		_ = result_18_46
		__callback_fn_52 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_53 := __local_var_16_44
		__callback_fn_54 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_55 := __local_var_17_45
		message_19_51 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_53)
			}
			return gopurs_runtime.Apply(__callback_fn_52, BoxRec_Main_1700619174(__callback_arg_53))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_52)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_55)
			}
			return gopurs_runtime.Apply(__callback_fn_54, BoxRec_Main_1700619174(__callback_arg_55))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_54)).StrVal())
		__local_var_20_56 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_51))
		_ = __local_var_20_56
		var __t59 gopurs_runtime.Value
		if (result_18_46) != (true) {
			__t59 = gopurs_runtime.Apply(__local_var_20_56, gopurs_runtime.Value{})
		} else {
			__t59 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_58 := __t59
		_ = _dollar___unused_21_58
		__ffi_effect_arg_61 := message_19_51
		__ffi_effect_arg_62 := result_18_46
		_dollar___unused_21_57 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_61, __ffi_effect_arg_62)
		_ = _dollar___unused_21_57
		refRd_st_64 := gopurs_runtime.AsEffectRef(keptRef_3_4)
		refRd_st_64.Mu.Lock()
		refRd_val_64 := refRd_st_64.Val
		refRd_st_64.Mu.Unlock()
		preserved_22_63 := refRd_val_64
		_ = preserved_22_63
		__local_var_23_65 := GRec_Main_1700619174{false, int64(11), []int64{int64(3), int64(6), int64(9)}}
		_ = __local_var_23_65
		var __t_and_70 bool = false
		if ((gopurs_runtime.RecordGet(preserved_22_63, "failed").IntVal) != (0)) != (true) {
			var __t_and_69 bool = false
			if (gopurs_runtime.RecordGet(preserved_22_63, "next").IntVal) == (__local_var_23_65.P_next) {
				arrayEq_arg_67 := gopurs_runtime.RecordGet(preserved_22_63, "values")
				_ = arrayEq_arg_67
				arrayEq_arg_68 := __local_var_23_65.P_values
				_ = arrayEq_arg_68
				__t_and_69 = func() bool {
					arrayEq_leftValue := arrayEq_arg_67
					arrayEq_rightValue := arrayEq_arg_68
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_70 = __t_and_69
		}
		result_24_66 := __t_and_70
		_ = result_24_66
		__callback_fn_72 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_73 := __local_var_23_65
		__callback_fn_74 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_75 := preserved_22_63
		message_25_71 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_73)
			}
			return gopurs_runtime.Apply(__callback_fn_72, BoxRec_Main_1700619174(__callback_arg_73))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_72)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_74, __callback_arg_75).StrVal())
		__local_var_26_76 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_25_71))
		_ = __local_var_26_76
		var __t79 gopurs_runtime.Value
		if (result_24_66) != (true) {
			__t79 = gopurs_runtime.Apply(__local_var_26_76, gopurs_runtime.Value{})
		} else {
			__t79 = Get_Data_Unit_unit()
		}
		_dollar___unused_27_78 := __t79
		_ = _dollar___unused_27_78
		__ffi_effect_arg_81 := message_25_71
		__ffi_effect_arg_82 := result_24_66
		_dollar___unused_27_77 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_81, __ffi_effect_arg_82)
		_ = _dollar___unused_27_77
		__local_var_28_83 := GRec_Main_1700619174{true, int64(91), []int64{}}
		_ = __local_var_28_83
		__st_array85 := []gopurs_runtime.Value{}
		_ = __st_array85
		__st_ref86 := int64(int64(0))
		__st_ref87 := true
		__st_ref88 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), gopurs_runtime.IntArray([]int64{}))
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
				__st_ref88 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(91)), gopurs_runtime.IntArray([]int64{}))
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
		_ = __local_var_29_84
		var __t_and_100 bool = false
		if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "failed")
		}(__local_var_29_84).IntVal) != (0) {
			var __t_and_99 bool = false
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "next")
			}(__local_var_29_84).IntVal) == (__local_var_28_83.P_next) {
				arrayEq_arg_97 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
						if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "values")
				}(__local_var_29_84)
				_ = arrayEq_arg_97
				arrayEq_arg_98 := __local_var_28_83.P_values
				_ = arrayEq_arg_98
				__t_and_99 = func() bool {
					arrayEq_leftValue := arrayEq_arg_97
					arrayEq_rightValue := arrayEq_arg_98
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_100 = __t_and_99
		}
		result_30_96 := __t_and_100
		_ = result_30_96
		__callback_fn_102 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_103 := __local_var_28_83
		__callback_fn_104 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_105 := __local_var_29_84
		message_31_101 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_103)
			}
			return gopurs_runtime.Apply(__callback_fn_102, BoxRec_Main_1700619174(__callback_arg_103))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_102)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_104, __callback_arg_105).StrVal())
		__local_var_32_106 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_31_101))
		_ = __local_var_32_106
		var __t109 gopurs_runtime.Value
		if (result_30_96) != (true) {
			__t109 = gopurs_runtime.Apply(__local_var_32_106, gopurs_runtime.Value{})
		} else {
			__t109 = Get_Data_Unit_unit()
		}
		_dollar___unused_33_108 := __t109
		_ = _dollar___unused_33_108
		__ffi_effect_arg_111 := message_31_101
		__ffi_effect_arg_112 := result_30_96
		_dollar___unused_33_107 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_111, __ffi_effect_arg_112)
		_ = _dollar___unused_33_107
		__local_var_34_113 := GRec_Main_681564162{false, int64(2), []string{"λ😀", "λ😀"}}
		_ = __local_var_34_113
		__st_array115 := []gopurs_runtime.Value{}
		_ = __st_array115
		__st_ref116 := int64(int64(0))
		__st_ref117 := true
		__st_ref118 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), gopurs_runtime.StringArray([]string{}))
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
				__st_ref118 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(__st_value119), gopurs_runtime.Array(__st_value122))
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
		_ = __local_var_35_114
		var __t_and_132 bool = false
		if ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "failed")
		}(__local_var_35_114).IntVal) != (0)) != (true) {
			var __t_and_131 bool = false
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "next")
			}(__local_var_35_114).IntVal) == (__local_var_34_113.P_next) {
				arrayEq_arg_129 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
						if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "values")
				}(__local_var_35_114)
				_ = arrayEq_arg_129
				arrayEq_arg_130 := __local_var_34_113.P_values
				_ = arrayEq_arg_130
				__t_and_131 = func() bool {
					arrayEq_leftValue := arrayEq_arg_129
					arrayEq_rightValue := arrayEq_arg_130
					arrayEq_left_131 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
					_ = arrayEq_left_131
					arrayEq_right_131 := arrayEq_rightValue
					_ = arrayEq_right_131
					if (len(arrayEq_left_131)) != (len(arrayEq_right_131)) {
						return false
					}
					for arrayEq_index_131 := range arrayEq_left_131 {
						if ((arrayEq_left_131)[arrayEq_index_131].StrVal()) != ((arrayEq_right_131)[arrayEq_index_131]) {
							return false
						}
					}
					return true
				}()
			}
			__t_and_132 = __t_and_131
		}
		result_36_128 := __t_and_132
		_ = result_36_128
		__callback_fn_134 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl()))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_135 := __local_var_34_113
		__callback_fn_136 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl()))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_137 := __local_var_35_114
		message_37_133 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_681564162) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_135)
			}
			return gopurs_runtime.Apply(__callback_fn_134, BoxRec_Main_681564162(__callback_arg_135))
		}(gopurs_runtime.FunctionData[func(GRec_Main_681564162) gopurs_runtime.Value](__callback_fn_134)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_136, __callback_arg_137).StrVal())
		__local_var_38_138 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_37_133))
		_ = __local_var_38_138
		var __t141 gopurs_runtime.Value
		if (result_36_128) != (true) {
			__t141 = gopurs_runtime.Apply(__local_var_38_138, gopurs_runtime.Value{})
		} else {
			__t141 = Get_Data_Unit_unit()
		}
		_dollar___unused_39_140 := __t141
		_ = _dollar___unused_39_140
		__ffi_effect_arg_143 := message_37_133
		__ffi_effect_arg_144 := result_36_128
		_dollar___unused_39_139 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_143, __ffi_effect_arg_144)
		_ = _dollar___unused_39_139
		__local_var_40_145 := GRec_Main_677406272{false, int64(2), [][]int64{[]int64{int64(0), int64(1)}, []int64{int64(1), int64(2)}}}
		__st_array147 := []gopurs_runtime.Value{}
		_ = __st_array147
		__st_ref148 := int64(int64(0))
		__st_ref149 := true
		__st_ref150 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), func() gopurs_runtime.Value {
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
				__st_ref150 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(__st_value151), gopurs_runtime.Array(__st_value154))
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
		result_42_160 := (((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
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
		}(__local_var_41_146).IntVal) == (__local_var_40_145.P_next)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()).V0, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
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
		_ = result_42_160
		__callback_fn_162 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_163 := __local_var_40_145
		__callback_fn_164 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_165 := __local_var_41_146
		message_43_161 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_677406272) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_163)
			}
			return gopurs_runtime.Apply(__callback_fn_162, BoxRec_Main_677406272(__callback_arg_163))
		}(gopurs_runtime.FunctionData[func(GRec_Main_677406272) gopurs_runtime.Value](__callback_fn_162)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_164, __callback_arg_165).StrVal())
		__local_var_44_166 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_161))
		_ = __local_var_44_166
		var __t169 gopurs_runtime.Value
		if (result_42_160) != (true) {
			__t169 = gopurs_runtime.Apply(__local_var_44_166, gopurs_runtime.Value{})
		} else {
			__t169 = Get_Data_Unit_unit()
		}
		_dollar___unused_45_168 := __t169
		_ = _dollar___unused_45_168
		__ffi_effect_arg_171 := message_43_161
		__ffi_effect_arg_172 := result_42_160
		_dollar___unused_45_167 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_171, __ffi_effect_arg_172)
		_ = _dollar___unused_45_167
		__local_var_46_174 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		input_46_173 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_46_174, gopurs_runtime.Value{})
		__local_var_47_175 := []int64{int64(11), int64(12)}
		__local_var_48_176 := Call_Main_operationResults(input_46_173.IntVal)
		arrayEq_arg_178 := __local_var_48_176
		_ = arrayEq_arg_178
		arrayEq_arg_179 := __local_var_47_175
		_ = arrayEq_arg_179
		result_49_177 := func() bool {
			arrayEq_leftValue := arrayEq_arg_178
			arrayEq_rightValue := arrayEq_arg_179
			arrayEq_left_180 := arrayEq_leftValue
			_ = arrayEq_left_180
			arrayEq_right_180 := arrayEq_rightValue
			_ = arrayEq_right_180
			return gopurs_runtime.EqualIntArray(arrayEq_left_180, arrayEq_right_180)
			return true
		}()
		_ = result_49_177
		message_50_180 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_47_175)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_48_176)).StrVal())
		__local_var_51_181 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_50_180))
		_ = __local_var_51_181
		var __t184 gopurs_runtime.Value
		if (result_49_177) != (true) {
			__t184 = gopurs_runtime.Apply(__local_var_51_181, gopurs_runtime.Value{})
		} else {
			__t184 = Get_Data_Unit_unit()
		}
		_dollar___unused_52_183 := __t184
		_ = _dollar___unused_52_183
		__ffi_effect_arg_186 := message_50_180
		__ffi_effect_arg_187 := result_49_177
		_dollar___unused_52_182 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_186, __ffi_effect_arg_187)
		_ = _dollar___unused_52_182
		__local_var_53_188 := Call_Main_skipLoop(input_46_173.IntVal)
		result_54_189 := (__local_var_53_188) == (int64(10))
		_ = result_54_189
		message_55_190 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_53_188))
		__local_var_56_191 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_55_190))
		_ = __local_var_56_191
		var __t194 gopurs_runtime.Value
		if (result_54_189) != (true) {
			__t194 = gopurs_runtime.Apply(__local_var_56_191, gopurs_runtime.Value{})
		} else {
			__t194 = Get_Data_Unit_unit()
		}
		_dollar___unused_57_193 := __t194
		_ = _dollar___unused_57_193
		__ffi_effect_arg_196 := message_55_190
		__ffi_effect_arg_197 := result_54_189
		_dollar___unused_57_192 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_196, __ffi_effect_arg_197)
		_ = _dollar___unused_57_192
		__local_var_58_198 := GRec_Main_1112261219{[]int64{int64(10), int64(11)}, []int64{int64(10)}}
		__local_var_59_199 := Call_Main_freezeSnapshot(input_46_173.IntVal)
		arrayEq_arg_201 := __local_var_59_199.P_after
		_ = arrayEq_arg_201
		arrayEq_arg_202 := __local_var_58_198.P_after
		_ = arrayEq_arg_202
		var __t_and_205 bool = false
		if func() bool {
			arrayEq_leftValue := arrayEq_arg_201
			arrayEq_rightValue := arrayEq_arg_202
			arrayEq_left_203 := arrayEq_leftValue
			_ = arrayEq_left_203
			arrayEq_right_203 := arrayEq_rightValue
			_ = arrayEq_right_203
			return gopurs_runtime.EqualIntArray(arrayEq_left_203, arrayEq_right_203)
			return true
		}() {
			arrayEq_arg_203 := __local_var_59_199.P_before
			_ = arrayEq_arg_203
			arrayEq_arg_204 := __local_var_58_198.P_before
			_ = arrayEq_arg_204
			__t_and_205 = func() bool {
				arrayEq_leftValue := arrayEq_arg_203
				arrayEq_rightValue := arrayEq_arg_204
				arrayEq_left_205 := arrayEq_leftValue
				_ = arrayEq_left_205
				arrayEq_right_205 := arrayEq_rightValue
				_ = arrayEq_right_205
				return gopurs_runtime.EqualIntArray(arrayEq_left_205, arrayEq_right_205)
				return true
			}()
		}
		result_60_200 := __t_and_205
		_ = result_60_200
		__callback_fn_207 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_afterIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_beforeIsSymbol(), Get_Main_showArray()), Get_Main_showArray())), "show")
		__callback_arg_208 := __local_var_58_198
		__callback_fn_209 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_afterIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_beforeIsSymbol(), Get_Main_showArray()), Get_Main_showArray())), "show")
		__callback_arg_210 := __local_var_59_199
		message_61_206 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1112261219) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_208)
			}
			return gopurs_runtime.Apply(__callback_fn_207, BoxRec_Main_1112261219(__callback_arg_208))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1112261219) gopurs_runtime.Value](__callback_fn_207)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1112261219) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_210)
			}
			return gopurs_runtime.Apply(__callback_fn_209, BoxRec_Main_1112261219(__callback_arg_210))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1112261219) gopurs_runtime.Value](__callback_fn_209)).StrVal())
		__local_var_62_211 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_61_206))
		_ = __local_var_62_211
		var __t214 gopurs_runtime.Value
		if (result_60_200) != (true) {
			__t214 = gopurs_runtime.Apply(__local_var_62_211, gopurs_runtime.Value{})
		} else {
			__t214 = Get_Data_Unit_unit()
		}
		_dollar___unused_63_213 := __t214
		_ = _dollar___unused_63_213
		__ffi_effect_arg_216 := message_61_206
		__ffi_effect_arg_217 := result_60_200
		_dollar___unused_63_212 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_216, __ffi_effect_arg_217)
		_ = _dollar___unused_63_212
		__local_var_64_218 := Call_Main_aliasRead(input_46_173.IntVal)
		result_65_219 := (__local_var_64_218) == (int64(11))
		_ = result_65_219
		message_66_220 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(11)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_64_218))
		__local_var_67_221 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_66_220))
		_ = __local_var_67_221
		var __t224 gopurs_runtime.Value
		if (result_65_219) != (true) {
			__t224 = gopurs_runtime.Apply(__local_var_67_221, gopurs_runtime.Value{})
		} else {
			__t224 = Get_Data_Unit_unit()
		}
		_dollar___unused_68_223 := __t224
		_ = _dollar___unused_68_223
		__ffi_effect_arg_226 := message_66_220
		__ffi_effect_arg_227 := result_65_219
		_dollar___unused_68_222 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_226, __ffi_effect_arg_227)
		_ = _dollar___unused_68_222
		__local_var_69_228 := gopurs_runtime.Apply(Call_Main_snapshotRead(input_46_173.IntVal), gopurs_runtime.Int(int64(5))).IntVal
		result_70_229 := (__local_var_69_228) == (int64(15))
		_ = result_70_229
		message_71_230 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_69_228))
		__local_var_72_231 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_71_230))
		_ = __local_var_72_231
		var __t234 gopurs_runtime.Value
		if (result_70_229) != (true) {
			__t234 = gopurs_runtime.Apply(__local_var_72_231, gopurs_runtime.Value{})
		} else {
			__t234 = Get_Data_Unit_unit()
		}
		_dollar___unused_73_233 := __t234
		_ = _dollar___unused_73_233
		__ffi_effect_arg_236 := message_71_230
		__ffi_effect_arg_237 := result_70_229
		_dollar___unused_73_232 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_236, __ffi_effect_arg_237)
		_ = _dollar___unused_73_232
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
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main___cached_dict_1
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

func Call_Main_snapshotRead(initial_0 int64) gopurs_runtime.Value {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Int(initial_0))
	cell_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
	value_3_2 := gopurs_runtime.ReadSTRef(cell_2_1)
	_dollar___unused_4_3 := gopurs_runtime.WriteSTRef(cell_2_1, gopurs_runtime.Int(gopurs_runtime.IntAdd(initial_0, int64(1)))).IntVal
	_ = _dollar___unused_4_3
	return gopurs_runtime.Func(func(offset_5 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(gopurs_runtime.IntAdd(value_3_2.IntVal, offset_5.IntVal))
	})
}

func Call_Main_skipLoop(initial_0 int64) int64 {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Int(initial_0))
	cell_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
	_dollar___unused_3_2 := gopurs_runtime.Apply3(Get_Control_Monad_ST_Internal_while(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(false)
	}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		current_3_3 := gopurs_runtime.ReadSTRef(cell_2_1)
		__local_var_4_4 := gopurs_runtime.WriteSTRef(cell_2_1, gopurs_runtime.Int(gopurs_runtime.IntAdd(current_3_3.IntVal, int64(1)))).IntVal
		_ = __local_var_4_4
		return Get_Data_Unit_unit()
	}), gopurs_runtime.Value{})
	_ = _dollar___unused_3_2
	return gopurs_runtime.ReadSTRef(cell_2_1).IntVal
}

func Call_Main_operationResults(initial_0 int64) []int64 {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Int(initial_0))
	cell_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
	values_3_2 := gopurs_runtime.STArrayNew()
	assigned_4_3 := gopurs_runtime.WriteSTRef(cell_2_1, gopurs_runtime.Int(gopurs_runtime.IntAdd(initial_0, int64(1)))).IntVal
	count_5_4 := gopurs_runtime.STArrayPushInt(values_3_2, assigned_4_3)
	current_6_5 := gopurs_runtime.ReadSTRef(cell_2_1)
	_dollar___unused_7_6 := gopurs_runtime.STArrayPushInt(values_3_2, gopurs_runtime.IntAdd(current_6_5.IntVal, count_5_4))
	_ = _dollar___unused_7_6
	return gopurs_runtime.UnboxIntArray(gopurs_runtime.STArrayUnsafeFreeze(values_3_2))
}

func Call_Main_freezeSnapshot(initial_0 int64) GRec_Main_1112261219 {
	values_1_0 := gopurs_runtime.STArrayNew()
	_dollar___unused_2_1 := gopurs_runtime.STArrayPushInt(values_1_0, initial_0)
	_ = _dollar___unused_2_1
	before_3_2 := gopurs_runtime.STArrayFreeze(values_1_0)
	_dollar___unused_4_3 := gopurs_runtime.STArrayPushInt(values_1_0, gopurs_runtime.IntAdd(initial_0, int64(1)))
	_ = _dollar___unused_4_3
	after_5_4 := gopurs_runtime.STArrayUnsafeFreeze(values_1_0)
	return GRec_Main_1112261219{gopurs_runtime.UnboxIntArray(after_5_4), gopurs_runtime.UnboxIntArray(before_3_2)}
}

func Call_Main_collect(step_0 gopurs_runtime.Value, start_1 int64) GRec_Main_1397936957 {
	__st_array0 := []gopurs_runtime.Value{}
	_ = __st_array0
	__st_ref1 := int64(start_1)
	__st_ref2 := true
	__st_ref3 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(start_1), gopurs_runtime.Array(nil))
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
				__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int((*Constructor_Main_Stop[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(__st_value10))
				__st_value11 := __st_ref3
				_ = __st_value11
				__st_ref2 = false
				__st_value12 := __st_ref2
				_ = __st_value12
				__st_branch6 = Get_Data_Unit_unit()
			} else {
				if __st_value5.Type == 9 && __st_value5.IntVal == 270449853 {
					__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(true), gopurs_runtime.Int((*Constructor_Main_Failed[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(nil))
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
	__st_ref3 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(start_1), func() gopurs_runtime.Value {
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
				__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int((*Constructor_Main_Stop[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(__st_value10))
				__st_value11 := __st_ref3
				_ = __st_value11
				__st_ref2 = false
				__st_value12 := __st_ref2
				_ = __st_value12
				__st_branch6 = Get_Data_Unit_unit()
			} else {
				if __st_value5.Type == 9 && __st_value5.IntVal == 270449853 {
					__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(true), gopurs_runtime.Int((*Constructor_Main_Failed[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), func() gopurs_runtime.Value {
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
	__st_ref3 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(start_1), gopurs_runtime.IntArray([]int64{}))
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
				__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int((*Constructor_Main_Stop[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(__st_value10))
				__st_value11 := __st_ref3
				_ = __st_value11
				__st_ref2 = false
				__st_value12 := __st_ref2
				_ = __st_value12
				__st_branch6 = Get_Data_Unit_unit()
			} else {
				if __st_value5.Type == 9 && __st_value5.IntVal == 270449853 {
					__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(true), gopurs_runtime.Int((*Constructor_Main_Failed[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.IntArray([]int64{}))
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
	__st_ref3 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(start_1), gopurs_runtime.StringArray([]string{}))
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
				__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int((*Constructor_Main_Stop[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(__st_value10))
				__st_value11 := __st_ref3
				_ = __st_value11
				__st_ref2 = false
				__st_value12 := __st_ref2
				_ = __st_value12
				__st_branch6 = Get_Data_Unit_unit()
			} else {
				if __st_value5.Type == 9 && __st_value5.IntVal == 270449853 {
					__st_ref3 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(true), gopurs_runtime.Int((*Constructor_Main_Failed[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.StringArray([]string{}))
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

func Call_Main_aliasRead(initial_0 int64) int64 {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Int(initial_0))
	cell_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
	_dollar___unused_3_2 := gopurs_runtime.WriteSTRef(cell_2_1, gopurs_runtime.Int(gopurs_runtime.IntAdd(initial_0, int64(1)))).IntVal
	_ = _dollar___unused_3_2
	return gopurs_runtime.ReadSTRef(cell_2_1).IntVal
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("failed", "next", "values")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_0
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
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.IntArray(orig.P_after), gopurs_runtime.IntArray(orig.P_before))
}

func BoxRec_Main_1397936957(orig GRec_Main_1397936957) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), gopurs_runtime.Array(orig.P_values))
}

func BoxRec_Main_1700619174(orig GRec_Main_1700619174) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), gopurs_runtime.IntArray(orig.P_values))
}

func BoxRec_Main_677406272(orig GRec_Main_677406272) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), func() gopurs_runtime.Value {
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
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), gopurs_runtime.StringArray(orig.P_values))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("show")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys3("failed", "next", "values")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys2("after", "before")
