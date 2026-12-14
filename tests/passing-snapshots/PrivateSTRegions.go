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

func Get_Main_Emit__1834327443() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Emit__1834327443(gopurs_runtime.UnboxIntArray(__eta_norm_1_0_box), __eta_norm_0_1_box.IntVal)
	})
}

func Get_Main_Emit__1315694163() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Emit__1315694163(__eta_norm_1_0_box.IntVal, __eta_norm_0_1_box.IntVal)
	})
}

func Get_Main_Emit__203891187() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Emit__203891187(__eta_norm_1_0_box.StrVal(), __eta_norm_0_1_box.IntVal)
	})
}

func Get_Main_Stop() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 325197958, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stop[gopurs_runtime.Value]{1, value0.IntVal}))}
	})
}

func Get_Main_Stop__1606680011() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Stop__1606680011(__eta_norm_0_0_box.IntVal)
	})
}

func Get_Main_Stop__2802585741() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Stop__2802585741(__eta_norm_0_0_box.IntVal)
	})
}

func Get_Main_Stop__916476971() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Stop__916476971(__eta_norm_0_0_box.IntVal)
	})
}

func Get_Main_Failed() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 270449853, UnsafePtr: unsafe.Pointer((&Constructor_Main_Failed[gopurs_runtime.Value]{1, value0.IntVal}))}
	})
}

func Get_Main_Failed__2802585741() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Failed__2802585741(__eta_norm_0_0_box.IntVal)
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
		stepRef_0_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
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
		refRd_st_3 := gopurs_runtime.AsEffectRef(stepRef_0_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		step_1_2 := refRd_val_3
		keptRef_2_4 := gopurs_runtime.NewEffectRef(BoxRec_Main_1700619174(Call_Main_collect__110832033(step_1_2, int64(1))))
		refRd_st_6 := gopurs_runtime.AsEffectRef(keptRef_2_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		first_3_5 := refRd_val_6
		_ = first_3_5
		__local_var_4_7 := GRec_Main_1700619174{false, int64(11), []int64{int64(3), int64(6), int64(9)}}
		_ = __local_var_4_7
		var __t_and_12 bool = false
		if ((gopurs_runtime.RecordGet(first_3_5, "failed").IntVal) != (0)) != (true) {
			var __t_and_11 bool = false
			if (gopurs_runtime.RecordGet(first_3_5, "next").IntVal) == (__local_var_4_7.P_next) {
				arrayEq_arg_9 := gopurs_runtime.RecordGet(first_3_5, "values")
				_ = arrayEq_arg_9
				arrayEq_arg_10 := __local_var_4_7.P_values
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
		result_5_8 := __t_and_12
		_ = result_5_8
		__callback_fn_14 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_15 := __local_var_4_7
		__callback_fn_16 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_17 := first_3_5
		message_6_13 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_15)
			}
			return gopurs_runtime.Apply(__callback_fn_14, BoxRec_Main_1700619174(__callback_arg_15))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_14)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_16, __callback_arg_17).StrVal())
		__local_var_7_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_13))
		_ = __local_var_7_18
		var __t21 gopurs_runtime.Value
		if (result_5_8) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_7_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_dollar___unused_8_20 := __t21
		_ = _dollar___unused_8_20
		_dollar___unused_8_19 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_6_13), gopurs_runtime.Bool(result_5_8), gopurs_runtime.Value{})
		_ = _dollar___unused_8_19
		__local_var_9_22 := GRec_Main_1700619174{false, int64(11), []int64{int64(9)}}
		_ = __local_var_9_22
		__local_var_10_23 := Call_Main_collect__110832033(step_1_2, int64(3))
		_ = __local_var_10_23
		var __t_and_28 bool = false
		if (__local_var_10_23.P_failed) != (true) {
			var __t_and_27 bool = false
			if (__local_var_10_23.P_next) == (__local_var_9_22.P_next) {
				arrayEq_arg_25 := __local_var_10_23.P_values
				_ = arrayEq_arg_25
				arrayEq_arg_26 := __local_var_9_22.P_values
				_ = arrayEq_arg_26
				__t_and_27 = func() bool {
					arrayEq_leftValue := arrayEq_arg_25
					arrayEq_rightValue := arrayEq_arg_26
					arrayEq_left_27 := arrayEq_leftValue
					_ = arrayEq_left_27
					arrayEq_right_27 := arrayEq_rightValue
					_ = arrayEq_right_27
					return gopurs_runtime.EqualIntArray(arrayEq_left_27, arrayEq_right_27)
					return true
				}()
			}
			__t_and_28 = __t_and_27
		}
		result_11_24 := __t_and_28
		_ = result_11_24
		__callback_fn_30 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_31 := __local_var_9_22
		__callback_fn_32 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_33 := __local_var_10_23
		message_12_29 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_31)
			}
			return gopurs_runtime.Apply(__callback_fn_30, BoxRec_Main_1700619174(__callback_arg_31))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_30)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_33)
			}
			return gopurs_runtime.Apply(__callback_fn_32, BoxRec_Main_1700619174(__callback_arg_33))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_32)).StrVal())
		__local_var_13_34 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_29))
		_ = __local_var_13_34
		var __t37 gopurs_runtime.Value
		if (result_11_24) != (true) {
			__t37 = gopurs_runtime.Apply(__local_var_13_34, gopurs_runtime.Value{})
		} else {
			__t37 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_36 := __t37
		_ = _dollar___unused_14_36
		_dollar___unused_14_35 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_12_29), gopurs_runtime.Bool(result_11_24), gopurs_runtime.Value{})
		_ = _dollar___unused_14_35
		__local_var_15_38 := GRec_Main_1700619174{false, int64(12), []int64{}}
		_ = __local_var_15_38
		__local_var_16_39 := Call_Main_collect__110832033(step_1_2, int64(5))
		_ = __local_var_16_39
		var __t_and_44 bool = false
		if (__local_var_16_39.P_failed) != (true) {
			var __t_and_43 bool = false
			if (__local_var_16_39.P_next) == (__local_var_15_38.P_next) {
				arrayEq_arg_41 := __local_var_16_39.P_values
				_ = arrayEq_arg_41
				arrayEq_arg_42 := __local_var_15_38.P_values
				_ = arrayEq_arg_42
				__t_and_43 = func() bool {
					arrayEq_leftValue := arrayEq_arg_41
					arrayEq_rightValue := arrayEq_arg_42
					arrayEq_left_43 := arrayEq_leftValue
					_ = arrayEq_left_43
					arrayEq_right_43 := arrayEq_rightValue
					_ = arrayEq_right_43
					return gopurs_runtime.EqualIntArray(arrayEq_left_43, arrayEq_right_43)
					return true
				}()
			}
			__t_and_44 = __t_and_43
		}
		result_17_40 := __t_and_44
		_ = result_17_40
		__callback_fn_46 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_47 := __local_var_15_38
		__callback_fn_48 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_49 := __local_var_16_39
		message_18_45 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_47)
			}
			return gopurs_runtime.Apply(__callback_fn_46, BoxRec_Main_1700619174(__callback_arg_47))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_46)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_49)
			}
			return gopurs_runtime.Apply(__callback_fn_48, BoxRec_Main_1700619174(__callback_arg_49))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_48)).StrVal())
		__local_var_19_50 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_18_45))
		_ = __local_var_19_50
		var __t53 gopurs_runtime.Value
		if (result_17_40) != (true) {
			__t53 = gopurs_runtime.Apply(__local_var_19_50, gopurs_runtime.Value{})
		} else {
			__t53 = Get_Data_Unit_unit()
		}
		_dollar___unused_20_52 := __t53
		_ = _dollar___unused_20_52
		_dollar___unused_20_51 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_18_45), gopurs_runtime.Bool(result_17_40), gopurs_runtime.Value{})
		_ = _dollar___unused_20_51
		refRd_st_55 := gopurs_runtime.AsEffectRef(keptRef_2_4)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		preserved_21_54 := refRd_val_55
		_ = preserved_21_54
		__local_var_22_56 := GRec_Main_1700619174{false, int64(11), []int64{int64(3), int64(6), int64(9)}}
		_ = __local_var_22_56
		var __t_and_61 bool = false
		if ((gopurs_runtime.RecordGet(preserved_21_54, "failed").IntVal) != (0)) != (true) {
			var __t_and_60 bool = false
			if (gopurs_runtime.RecordGet(preserved_21_54, "next").IntVal) == (__local_var_22_56.P_next) {
				arrayEq_arg_58 := gopurs_runtime.RecordGet(preserved_21_54, "values")
				_ = arrayEq_arg_58
				arrayEq_arg_59 := __local_var_22_56.P_values
				_ = arrayEq_arg_59
				__t_and_60 = func() bool {
					arrayEq_leftValue := arrayEq_arg_58
					arrayEq_rightValue := arrayEq_arg_59
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_61 = __t_and_60
		}
		result_23_57 := __t_and_61
		_ = result_23_57
		__callback_fn_63 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_64 := __local_var_22_56
		__callback_fn_65 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_66 := preserved_21_54
		message_24_62 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_64)
			}
			return gopurs_runtime.Apply(__callback_fn_63, BoxRec_Main_1700619174(__callback_arg_64))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_63)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_65, __callback_arg_66).StrVal())
		__local_var_25_67 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_24_62))
		_ = __local_var_25_67
		var __t70 gopurs_runtime.Value
		if (result_23_57) != (true) {
			__t70 = gopurs_runtime.Apply(__local_var_25_67, gopurs_runtime.Value{})
		} else {
			__t70 = Get_Data_Unit_unit()
		}
		_dollar___unused_26_69 := __t70
		_ = _dollar___unused_26_69
		_dollar___unused_26_68 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_24_62), gopurs_runtime.Bool(result_23_57), gopurs_runtime.Value{})
		_ = _dollar___unused_26_68
		__local_var_27_71 := GRec_Main_1700619174{true, int64(91), []int64{}}
		_ = __local_var_27_71
		__st_array73 := []gopurs_runtime.Value{}
		_ = __st_array73
		__st_ref74 := int64(int64(0))
		__st_ref75 := true
		__st_ref76 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), gopurs_runtime.IntArray([]int64{}))
		for {
			if !(__st_ref75) {
				break
			}
			__st_value77 := int64(__st_ref74)
			_ = __st_value77
			var __st_branch78 gopurs_runtime.Value
			if (__st_value77) < (int64(2)) {
				__st_array73 = append(__st_array73, gopurs_runtime.Int(__st_value77))
				__st_value81 := int64(int64(len(__st_array73)))
				_ = __st_value81
				__st_ref74 = gopurs_runtime.IntAdd(__st_value77, int64(1))
				__st_value82 := int64(__st_ref74)
				_ = __st_value82
				__st_branch78 = Get_Data_Unit_unit()
			} else {
				__st_ref76 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(91)), gopurs_runtime.IntArray([]int64{}))
				__st_value79 := __st_ref76
				_ = __st_value79
				__st_ref75 = false
				__st_value80 := __st_ref75
				_ = __st_value80
				__st_branch78 = Get_Data_Unit_unit()
			}
			_ = __st_branch78
		}
		__st_value83 := gopurs_runtime.Value{}
		_ = __st_value83
		__local_var_28_72 := __st_ref76
		_ = __local_var_28_72
		var __t_and_88 bool = false
		if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "failed")
		}(__local_var_28_72).IntVal) != (0) {
			var __t_and_87 bool = false
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "next")
			}(__local_var_28_72).IntVal) == (__local_var_27_71.P_next) {
				arrayEq_arg_85 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
						if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "values")
				}(__local_var_28_72)
				_ = arrayEq_arg_85
				arrayEq_arg_86 := __local_var_27_71.P_values
				_ = arrayEq_arg_86
				__t_and_87 = func() bool {
					arrayEq_leftValue := arrayEq_arg_85
					arrayEq_rightValue := arrayEq_arg_86
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}()
			}
			__t_and_88 = __t_and_87
		}
		result_29_84 := __t_and_88
		_ = result_29_84
		__callback_fn_90 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_91 := __local_var_27_71
		__callback_fn_92 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Get_Main_showArray()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_93 := __local_var_28_72
		message_30_89 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1700619174) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_91)
			}
			return gopurs_runtime.Apply(__callback_fn_90, BoxRec_Main_1700619174(__callback_arg_91))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1700619174) gopurs_runtime.Value](__callback_fn_90)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_92, __callback_arg_93).StrVal())
		__local_var_31_94 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_30_89))
		_ = __local_var_31_94
		var __t97 gopurs_runtime.Value
		if (result_29_84) != (true) {
			__t97 = gopurs_runtime.Apply(__local_var_31_94, gopurs_runtime.Value{})
		} else {
			__t97 = Get_Data_Unit_unit()
		}
		_dollar___unused_32_96 := __t97
		_ = _dollar___unused_32_96
		_dollar___unused_32_95 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_30_89), gopurs_runtime.Bool(result_29_84), gopurs_runtime.Value{})
		_ = _dollar___unused_32_95
		__local_var_33_98 := GRec_Main_681564162{false, int64(2), []string{"λ😀", "λ😀"}}
		_ = __local_var_33_98
		__st_array100 := []gopurs_runtime.Value{}
		_ = __st_array100
		__st_ref101 := int64(int64(0))
		__st_ref102 := true
		__st_ref103 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), gopurs_runtime.StringArray([]string{}))
		for {
			if !(__st_ref102) {
				break
			}
			__st_value104 := int64(__st_ref101)
			_ = __st_value104
			var __st_branch105 gopurs_runtime.Value
			if (__st_value104) < (int64(2)) {
				__st_array100 = append(__st_array100, gopurs_runtime.StrWithCodeUnits("λ😀", 3))
				__st_value110 := int64(int64(len(__st_array100)))
				_ = __st_value110
				__st_ref101 = gopurs_runtime.IntAdd(__st_value104, int64(1))
				__st_value111 := int64(__st_ref101)
				_ = __st_value111
				__st_branch105 = Get_Data_Unit_unit()
			} else {
				__st_frozen106 := make([]gopurs_runtime.Value, len(__st_array100))
				copy(__st_frozen106, __st_array100)
				__st_value107 := __st_frozen106
				__st_ref103 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(__st_value104), gopurs_runtime.Array(__st_value107))
				__st_value108 := __st_ref103
				_ = __st_value108
				__st_ref102 = false
				__st_value109 := __st_ref102
				_ = __st_value109
				__st_branch105 = Get_Data_Unit_unit()
			}
			_ = __st_branch105
		}
		__st_value112 := gopurs_runtime.Value{}
		_ = __st_value112
		__local_var_34_99 := __st_ref103
		_ = __local_var_34_99
		var __t_and_117 bool = false
		if ((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "failed")
		}(__local_var_34_99).IntVal) != (0)) != (true) {
			var __t_and_116 bool = false
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V1
					}
				}
				return gopurs_runtime.RecordGet(_rec, "next")
			}(__local_var_34_99).IntVal) == (__local_var_33_98.P_next) {
				arrayEq_arg_114 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
					if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
						_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
						if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
							return _d.V2
						}
					}
					return gopurs_runtime.RecordGet(_rec, "values")
				}(__local_var_34_99)
				_ = arrayEq_arg_114
				arrayEq_arg_115 := __local_var_33_98.P_values
				_ = arrayEq_arg_115
				__t_and_116 = func() bool {
					arrayEq_leftValue := arrayEq_arg_114
					arrayEq_rightValue := arrayEq_arg_115
					arrayEq_left_116 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
					_ = arrayEq_left_116
					arrayEq_right_116 := arrayEq_rightValue
					_ = arrayEq_right_116
					if (len(arrayEq_left_116)) != (len(arrayEq_right_116)) {
						return false
					}
					for arrayEq_index_116 := range arrayEq_left_116 {
						if ((arrayEq_left_116)[arrayEq_index_116].StrVal()) != ((arrayEq_right_116)[arrayEq_index_116]) {
							return false
						}
					}
					return true
				}()
			}
			__t_and_117 = __t_and_116
		}
		result_35_113 := __t_and_117
		_ = result_35_113
		__callback_fn_119 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl()))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_120 := __local_var_33_98
		__callback_fn_121 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl()))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_122 := __local_var_34_99
		message_36_118 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_681564162) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_120)
			}
			return gopurs_runtime.Apply(__callback_fn_119, BoxRec_Main_681564162(__callback_arg_120))
		}(gopurs_runtime.FunctionData[func(GRec_Main_681564162) gopurs_runtime.Value](__callback_fn_119)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_121, __callback_arg_122).StrVal())
		__local_var_37_123 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_36_118))
		_ = __local_var_37_123
		var __t126 gopurs_runtime.Value
		if (result_35_113) != (true) {
			__t126 = gopurs_runtime.Apply(__local_var_37_123, gopurs_runtime.Value{})
		} else {
			__t126 = Get_Data_Unit_unit()
		}
		_dollar___unused_38_125 := __t126
		_ = _dollar___unused_38_125
		_dollar___unused_38_124 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_36_118), gopurs_runtime.Bool(result_35_113), gopurs_runtime.Value{})
		_ = _dollar___unused_38_124
		__local_var_39_127 := GRec_Main_677406272{false, int64(2), [][]int64{[]int64{int64(0), int64(1)}, []int64{int64(1), int64(2)}}}
		__st_array129 := []gopurs_runtime.Value{}
		_ = __st_array129
		__st_ref130 := int64(int64(0))
		__st_ref131 := true
		__st_ref132 := gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), func() gopurs_runtime.Value {
			arr := [][]int64{}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}())
		for {
			if !(__st_ref131) {
				break
			}
			__st_value133 := int64(__st_ref130)
			_ = __st_value133
			var __st_branch134 gopurs_runtime.Value
			if (__st_value133) < (int64(2)) {
				__st_array129 = append(__st_array129, gopurs_runtime.IntArray([]int64{__st_value133, gopurs_runtime.IntAdd(__st_value133, int64(1))}))
				__st_value139 := int64(int64(len(__st_array129)))
				_ = __st_value139
				__st_ref130 = gopurs_runtime.IntAdd(__st_value133, int64(1))
				__st_value140 := int64(__st_ref130)
				_ = __st_value140
				__st_branch134 = Get_Data_Unit_unit()
			} else {
				__st_frozen135 := make([]gopurs_runtime.Value, len(__st_array129))
				copy(__st_frozen135, __st_array129)
				__st_value136 := __st_frozen135
				__st_ref132 = gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.Int(__st_value133), gopurs_runtime.Array(__st_value136))
				__st_value137 := __st_ref132
				_ = __st_value137
				__st_ref131 = false
				__st_value138 := __st_ref131
				_ = __st_value138
				__st_branch134 = Get_Data_Unit_unit()
			}
			_ = __st_branch134
		}
		__st_value141 := gopurs_runtime.Value{}
		_ = __st_value141
		__local_var_40_128 := __st_ref132
		result_41_142 := (((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "failed")
		}(__local_var_40_128).IntVal) != (0)) != (true)) && (((func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "next")
		}(__local_var_40_128).IntVal) == (__local_var_39_127.P_next)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()).V0, func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "values")
		}(__local_var_40_128), func() gopurs_runtime.Value {
			arr := __local_var_39_127.P_values
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}()).IntVal) != (0)))
		_ = result_41_142
		__callback_fn_144 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_145 := __local_var_39_127
		__callback_fn_146 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})), "show")
		__callback_arg_147 := __local_var_40_128
		message_42_143 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_677406272) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_145)
			}
			return gopurs_runtime.Apply(__callback_fn_144, BoxRec_Main_677406272(__callback_arg_145))
		}(gopurs_runtime.FunctionData[func(GRec_Main_677406272) gopurs_runtime.Value](__callback_fn_144)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply(__callback_fn_146, __callback_arg_147).StrVal())
		__local_var_43_148 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_42_143))
		_ = __local_var_43_148
		var __t151 gopurs_runtime.Value
		if (result_41_142) != (true) {
			__t151 = gopurs_runtime.Apply(__local_var_43_148, gopurs_runtime.Value{})
		} else {
			__t151 = Get_Data_Unit_unit()
		}
		_dollar___unused_44_150 := __t151
		_ = _dollar___unused_44_150
		_dollar___unused_44_149 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_42_143), gopurs_runtime.Bool(result_41_142), gopurs_runtime.Value{})
		_ = _dollar___unused_44_149
		__local_var_45_153 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		input_45_152 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_45_153, gopurs_runtime.Value{})
		__local_var_46_154 := []int64{int64(11), int64(12)}
		__local_var_47_155 := Call_Main_operationResults(input_45_152.IntVal)
		arrayEq_arg_157 := __local_var_47_155
		_ = arrayEq_arg_157
		arrayEq_arg_158 := __local_var_46_154
		_ = arrayEq_arg_158
		result_48_156 := func() bool {
			arrayEq_leftValue := arrayEq_arg_157
			arrayEq_rightValue := arrayEq_arg_158
			arrayEq_left_159 := arrayEq_leftValue
			_ = arrayEq_left_159
			arrayEq_right_159 := arrayEq_rightValue
			_ = arrayEq_right_159
			return gopurs_runtime.EqualIntArray(arrayEq_left_159, arrayEq_right_159)
			return true
		}()
		_ = result_48_156
		message_49_159 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_46_154)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl(), gopurs_runtime.IntArray(__local_var_47_155)).StrVal())
		__local_var_50_160 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_49_159))
		_ = __local_var_50_160
		var __t163 gopurs_runtime.Value
		if (result_48_156) != (true) {
			__t163 = gopurs_runtime.Apply(__local_var_50_160, gopurs_runtime.Value{})
		} else {
			__t163 = Get_Data_Unit_unit()
		}
		_dollar___unused_51_162 := __t163
		_ = _dollar___unused_51_162
		_dollar___unused_51_161 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_49_159), gopurs_runtime.Bool(result_48_156), gopurs_runtime.Value{})
		_ = _dollar___unused_51_161
		__local_var_52_164 := Call_Main_skipLoop(input_45_152.IntVal)
		result_53_165 := (__local_var_52_164) == (int64(10))
		_ = result_53_165
		message_54_166 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(10)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_52_164))
		__local_var_55_167 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_54_166))
		_ = __local_var_55_167
		var __t170 gopurs_runtime.Value
		if (result_53_165) != (true) {
			__t170 = gopurs_runtime.Apply(__local_var_55_167, gopurs_runtime.Value{})
		} else {
			__t170 = Get_Data_Unit_unit()
		}
		_dollar___unused_56_169 := __t170
		_ = _dollar___unused_56_169
		_dollar___unused_56_168 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_54_166), gopurs_runtime.Bool(result_53_165), gopurs_runtime.Value{})
		_ = _dollar___unused_56_168
		__local_var_57_171 := GRec_Main_1112261219{[]int64{int64(10), int64(11)}, []int64{int64(10)}}
		__local_var_58_172 := Call_Main_freezeSnapshot(input_45_152.IntVal)
		arrayEq_arg_174 := __local_var_58_172.P_after
		_ = arrayEq_arg_174
		arrayEq_arg_175 := __local_var_57_171.P_after
		_ = arrayEq_arg_175
		var __t_and_178 bool = false
		if func() bool {
			arrayEq_leftValue := arrayEq_arg_174
			arrayEq_rightValue := arrayEq_arg_175
			arrayEq_left_176 := arrayEq_leftValue
			_ = arrayEq_left_176
			arrayEq_right_176 := arrayEq_rightValue
			_ = arrayEq_right_176
			return gopurs_runtime.EqualIntArray(arrayEq_left_176, arrayEq_right_176)
			return true
		}() {
			arrayEq_arg_176 := __local_var_58_172.P_before
			_ = arrayEq_arg_176
			arrayEq_arg_177 := __local_var_57_171.P_before
			_ = arrayEq_arg_177
			__t_and_178 = func() bool {
				arrayEq_leftValue := arrayEq_arg_176
				arrayEq_rightValue := arrayEq_arg_177
				arrayEq_left_178 := arrayEq_leftValue
				_ = arrayEq_left_178
				arrayEq_right_178 := arrayEq_rightValue
				_ = arrayEq_right_178
				return gopurs_runtime.EqualIntArray(arrayEq_left_178, arrayEq_right_178)
				return true
			}()
		}
		result_59_173 := __t_and_178
		_ = result_59_173
		__callback_fn_180 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_afterIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_beforeIsSymbol(), Get_Main_showArray()), Get_Main_showArray())), "show")
		__callback_arg_181 := __local_var_57_171
		__callback_fn_182 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_afterIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_beforeIsSymbol(), Get_Main_showArray()), Get_Main_showArray())), "show")
		__callback_arg_183 := __local_var_58_172
		message_60_179 := gopurs_runtime.ConcatString4("Expected: ", func(__native_callback func(GRec_Main_1112261219) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_181)
			}
			return gopurs_runtime.Apply(__callback_fn_180, BoxRec_Main_1112261219(__callback_arg_181))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1112261219) gopurs_runtime.Value](__callback_fn_180)).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1112261219) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_183)
			}
			return gopurs_runtime.Apply(__callback_fn_182, BoxRec_Main_1112261219(__callback_arg_183))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1112261219) gopurs_runtime.Value](__callback_fn_182)).StrVal())
		__local_var_61_184 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_60_179))
		_ = __local_var_61_184
		var __t187 gopurs_runtime.Value
		if (result_59_173) != (true) {
			__t187 = gopurs_runtime.Apply(__local_var_61_184, gopurs_runtime.Value{})
		} else {
			__t187 = Get_Data_Unit_unit()
		}
		_dollar___unused_62_186 := __t187
		_ = _dollar___unused_62_186
		_dollar___unused_62_185 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_60_179), gopurs_runtime.Bool(result_59_173), gopurs_runtime.Value{})
		_ = _dollar___unused_62_185
		__local_var_63_188 := Call_Main_aliasRead(input_45_152.IntVal)
		result_64_189 := (__local_var_63_188) == (int64(11))
		_ = result_64_189
		message_65_190 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(11)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_63_188))
		__local_var_66_191 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_65_190))
		_ = __local_var_66_191
		var __t194 gopurs_runtime.Value
		if (result_64_189) != (true) {
			__t194 = gopurs_runtime.Apply(__local_var_66_191, gopurs_runtime.Value{})
		} else {
			__t194 = Get_Data_Unit_unit()
		}
		_dollar___unused_67_193 := __t194
		_ = _dollar___unused_67_193
		_dollar___unused_67_192 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_65_190), gopurs_runtime.Bool(result_64_189), gopurs_runtime.Value{})
		_ = _dollar___unused_67_192
		__local_var_68_195 := gopurs_runtime.Apply(Call_Main_snapshotRead(input_45_152.IntVal), gopurs_runtime.Int(int64(5))).IntVal
		result_69_196 := (__local_var_68_195) == (int64(15))
		_ = result_69_196
		message_70_197 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_68_195))
		__local_var_71_198 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_70_197))
		_ = __local_var_71_198
		var __t201 gopurs_runtime.Value
		if (result_69_196) != (true) {
			__t201 = gopurs_runtime.Apply(__local_var_71_198, gopurs_runtime.Value{})
		} else {
			__t201 = Get_Data_Unit_unit()
		}
		_dollar___unused_72_200 := __t201
		_ = _dollar___unused_72_200
		_dollar___unused_72_199 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_70_197), gopurs_runtime.Bool(result_69_196), gopurs_runtime.Value{})
		_ = _dollar___unused_72_199
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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

func Call_Main_Emit__1834327443(__eta_norm_1_0 []int64, __eta_norm_0_1 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 621001451, UnsafePtr: unsafe.Pointer((&Constructor_Main_Emit[gopurs_runtime.Value]{1, gopurs_runtime.IntArray(__eta_norm_1_0), __eta_norm_0_1}))}
}

func Call_Main_Emit__1315694163(__eta_norm_1_0 int64, __eta_norm_0_1 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 621001451, UnsafePtr: unsafe.Pointer((&Constructor_Main_Emit[gopurs_runtime.Value]{1, gopurs_runtime.Int(__eta_norm_1_0), __eta_norm_0_1}))}
}

func Call_Main_Emit__203891187(__eta_norm_1_0 string, __eta_norm_0_1 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 621001451, UnsafePtr: unsafe.Pointer((&Constructor_Main_Emit[gopurs_runtime.Value]{1, gopurs_runtime.Str(__eta_norm_1_0), __eta_norm_0_1}))}
}

func Call_Main_Stop__1606680011(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 325197958, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stop[gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

func Call_Main_Stop__2802585741(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 325197958, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stop[gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

func Call_Main_Stop__916476971(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 325197958, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stop[gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

func Call_Main_Failed__2802585741(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 270449853, UnsafePtr: unsafe.Pointer((&Constructor_Main_Failed[gopurs_runtime.Value]{1, __eta_norm_0_0}))}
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
