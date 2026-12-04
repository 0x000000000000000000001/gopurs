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

type GRec_Main_1556200366 = struct {
	P_actual   GRec_Main_1112261219
	P_expected GRec_Main_1112261219
}

type GRec_Main_1700619174 = struct {
	P_failed bool
	P_next   int64
	P_values []int64
}

type GRec_Main_185264366 = struct {
	P_actual   GRec_Main_681564162
	P_expected GRec_Main_681564162
}

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

type GRec_Main_3510178126 = struct {
	P_actual   GRec_Main_1700619174
	P_expected GRec_Main_1700619174
}

type GRec_Main_4261876558 = struct {
	P_actual   GRec_Main_677406272
	P_expected GRec_Main_677406272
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

type GRec_Main_885756974 = struct {
	P_actual   []int64
	P_expected []int64
}

var cache_Main_valuesIsSymbol gopurs_runtime.Value
var once_Main_valuesIsSymbol sync.Once

func Get_Main_valuesIsSymbol() gopurs_runtime.Value {
	once_Main_valuesIsSymbol.Do(func() {
		cache_Main_valuesIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("values", 6)
		}))
	})
	return cache_Main_valuesIsSymbol
}

var cache_Main_nextIsSymbol gopurs_runtime.Value
var once_Main_nextIsSymbol sync.Once

func Get_Main_nextIsSymbol() gopurs_runtime.Value {
	once_Main_nextIsSymbol.Do(func() {
		cache_Main_nextIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("next", 4)
		}))
	})
	return cache_Main_nextIsSymbol
}

var cache_Main_failedIsSymbol gopurs_runtime.Value
var once_Main_failedIsSymbol sync.Once

func Get_Main_failedIsSymbol() gopurs_runtime.Value {
	once_Main_failedIsSymbol.Do(func() {
		cache_Main_failedIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("failed", 6)
		}))
	})
	return cache_Main_failedIsSymbol
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valuesIsSymbol(), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, Get_Main_nextIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_failedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}))
	})
	return cache_Main_eqRec1
}

var cache_Main_eqRec2 gopurs_runtime.Value
var once_Main_eqRec2 sync.Once

func Get_Main_eqRec2() gopurs_runtime.Value {
	once_Main_eqRec2.Do(func() {
		cache_Main_eqRec2 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valuesIsSymbol(), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), gopurs_runtime.Value{}, Get_Main_nextIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_failedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}))
	})
	return cache_Main_eqRec2
}

var cache_Main_eqRec3 gopurs_runtime.Value
var once_Main_eqRec3 sync.Once

func Get_Main_eqRec3() gopurs_runtime.Value {
	once_Main_eqRec3.Do(func() {
		cache_Main_eqRec3 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valuesIsSymbol(), Call_Data_Eq_eqArray(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), gopurs_runtime.Value{}, Get_Main_nextIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_failedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}))
	})
	return cache_Main_eqRec3
}

var cache_Main_showArray1 gopurs_runtime.Value
var once_Main_showArray1 sync.Once

func Get_Main_showArray1() gopurs_runtime.Value {
	once_Main_showArray1.Do(func() {
		cache_Main_showArray1 = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main_showArray1
}

var cache_Main_beforeIsSymbol gopurs_runtime.Value
var once_Main_beforeIsSymbol sync.Once

func Get_Main_beforeIsSymbol() gopurs_runtime.Value {
	once_Main_beforeIsSymbol.Do(func() {
		cache_Main_beforeIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("before", 6)
		}))
	})
	return cache_Main_beforeIsSymbol
}

var cache_Main_afterIsSymbol gopurs_runtime.Value
var once_Main_afterIsSymbol sync.Once

func Get_Main_afterIsSymbol() gopurs_runtime.Value {
	once_Main_afterIsSymbol.Do(func() {
		cache_Main_afterIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("after", 5)
		}))
	})
	return cache_Main_afterIsSymbol
}

var cache_Main_eqRec4 gopurs_runtime.Value
var once_Main_eqRec4 sync.Once

func Get_Main_eqRec4() gopurs_runtime.Value {
	once_Main_eqRec4.Do(func() {
		cache_Main_eqRec4 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_beforeIsSymbol(), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, Get_Main_afterIsSymbol(), Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})))
	})
	return cache_Main_eqRec4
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

func Get_Main_aliasRead() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(initial_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_aliasRead(initial_0_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t1 gopurs_runtime.Value
			{
				if (n_0.IntVal) < (int64(4)) {
					__t1 = gopurs_runtime.Value{Type: 9, IntVal: 621001451, UnsafePtr: unsafe.Pointer((&Constructor_Main_Emit[gopurs_runtime.Value]{1, gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
						if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
							return int64(int32((guardedLeft) * (guardedRight)))
						}
						return gopurs_runtime.IntMul(guardedLeft, guardedRight)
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
		stepRef_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_4 := gopurs_runtime.AsEffectRef(stepRef_1_2)
		refRd_st_4.Mu.Lock()
		refRd_val_4 := refRd_st_4.Val
		refRd_st_4.Mu.Unlock()
		step_2_3 := refRd_val_4
		keptRef_3_5 := gopurs_runtime.NewEffectRef(BoxRec_Main_1700619174(func(record GRec_Main_1397936957) GRec_Main_1700619174 {
			return GRec_Main_1700619174{record.P_failed, record.P_next, gopurs_runtime.UnboxIntArray(gopurs_runtime.Array(record.P_values))}
		}(Call_Main_collect(step_2_3, int64(1)))))
		refRd_st_7 := gopurs_runtime.AsEffectRef(keptRef_3_5)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		first_4_6 := refRd_val_7
		_dollar___unused_5_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), BoxRec_Main_3510178126(GRec_Main_3510178126{UnboxRec_Main_1700619174(first_4_6), GRec_Main_1700619174{false, int64(11), []int64{int64(3), int64(6), int64(9)}}}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_8
		_dollar___unused_6_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), BoxRec_Main_3510178126(GRec_Main_3510178126{func(record GRec_Main_1397936957) GRec_Main_1700619174 {
			return GRec_Main_1700619174{record.P_failed, record.P_next, gopurs_runtime.UnboxIntArray(gopurs_runtime.Array(record.P_values))}
		}(Call_Main_collect(step_2_3, int64(3))), GRec_Main_1700619174{false, int64(11), []int64{int64(9)}}}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_9
		_dollar___unused_7_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), BoxRec_Main_3510178126(GRec_Main_3510178126{func(record GRec_Main_1397936957) GRec_Main_1700619174 {
			return GRec_Main_1700619174{record.P_failed, record.P_next, gopurs_runtime.UnboxIntArray(gopurs_runtime.Array(record.P_values))}
		}(Call_Main_collect(step_2_3, int64(5))), GRec_Main_1700619174{false, int64(12), []int64{}}}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_10
		refRd_st_12 := gopurs_runtime.AsEffectRef(keptRef_3_5)
		refRd_st_12.Mu.Lock()
		refRd_val_12 := refRd_st_12.Val
		refRd_st_12.Mu.Unlock()
		preserved_8_11 := refRd_val_12
		_dollar___unused_9_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), BoxRec_Main_3510178126(GRec_Main_3510178126{UnboxRec_Main_1700619174(preserved_8_11), GRec_Main_1700619174{false, int64(11), []int64{int64(3), int64(6), int64(9)}}}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_13
		_dollar___unused_10_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), BoxRec_Main_3510178126(GRec_Main_3510178126{func(record GRec_Main_1397936957) GRec_Main_1700619174 {
			return GRec_Main_1700619174{record.P_failed, record.P_next, gopurs_runtime.UnboxIntArray(gopurs_runtime.Array(record.P_values))}
		}(Call_Main_collect(gopurs_runtime.Func(func(n_10 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t15 gopurs_runtime.Value
			{
				if (n_10.IntVal) < (int64(2)) {
					__t15 = gopurs_runtime.Value{Type: 9, IntVal: 621001451, UnsafePtr: unsafe.Pointer((&Constructor_Main_Emit[gopurs_runtime.Value]{1, n_10, gopurs_runtime.IntAdd(n_10.IntVal, int64(1))}))}
					goto end_branch_15
				}
			}
			{
				__t15 = gopurs_runtime.Value{Type: 9, IntVal: 270449853, UnsafePtr: unsafe.Pointer((&Constructor_Main_Failed[gopurs_runtime.Value]{1, int64(91)}))}
			}
		end_branch_15:
			return __t15
		}), int64(0))), GRec_Main_1700619174{true, int64(91), []int64{}}}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_14
		_dollar___unused_11_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec2()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), BoxRec_Main_185264366(GRec_Main_185264366{func(record GRec_Main_1397936957) GRec_Main_681564162 {
			return GRec_Main_681564162{record.P_failed, record.P_next, gopurs_runtime.UnboxStringArray(gopurs_runtime.Array(record.P_values))}
		}(Call_Main_collect(gopurs_runtime.Func(func(n_11 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t17 gopurs_runtime.Value
			{
				if (n_11.IntVal) < (int64(2)) {
					__t17 = gopurs_runtime.Value{Type: 9, IntVal: 621001451, UnsafePtr: unsafe.Pointer((&Constructor_Main_Emit[gopurs_runtime.Value]{1, gopurs_runtime.StrWithCodeUnits("λ😀", 3), gopurs_runtime.IntAdd(n_11.IntVal, int64(1))}))}
					goto end_branch_17
				}
			}
			{
				__t17 = gopurs_runtime.Value{Type: 9, IntVal: 325197958, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stop[gopurs_runtime.Value]{1, n_11.IntVal}))}
			}
		end_branch_17:
			return __t17
		}), int64(0))), GRec_Main_681564162{false, int64(2), []string{"λ😀", "λ😀"}}}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_16
		_dollar___unused_12_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec3()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), BoxRec_Main_4261876558(GRec_Main_4261876558{func(record GRec_Main_1397936957) GRec_Main_677406272 {
			return GRec_Main_677406272{record.P_failed, record.P_next, func() [][]int64 {
				arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(record.P_values))
				unboxed := make([][]int64, len(arr))
				for i, v := range arr {
					unboxed[i] = gopurs_runtime.UnboxIntArray(v)
				}
				return unboxed
			}()}
		}(Call_Main_collect(gopurs_runtime.Func(func(n_12 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t19 gopurs_runtime.Value
			{
				if (n_12.IntVal) < (int64(2)) {
					__t19 = gopurs_runtime.Value{Type: 9, IntVal: 621001451, UnsafePtr: unsafe.Pointer((&Constructor_Main_Emit[gopurs_runtime.Value]{1, gopurs_runtime.IntArray([]int64{n_12.IntVal, gopurs_runtime.IntAdd(n_12.IntVal, int64(1))}), gopurs_runtime.IntAdd(n_12.IntVal, int64(1))}))}
					goto end_branch_19
				}
			}
			{
				__t19 = gopurs_runtime.Value{Type: 9, IntVal: 325197958, UnsafePtr: unsafe.Pointer((&Constructor_Main_Stop[gopurs_runtime.Value]{1, n_12.IntVal}))}
			}
		end_branch_19:
			return __t19
		}), int64(0))), GRec_Main_677406272{false, int64(2), [][]int64{[]int64{int64(0), int64(1)}, []int64{int64(1), int64(2)}}}}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_18
		__local_var_13_21 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		input_13_20 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_13_21, gopurs_runtime.Value{})
		_dollar___unused_14_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray1())), BoxRec_Main_885756974(GRec_Main_885756974{Call_Main_operationResults(input_13_20.IntVal), []int64{int64(11), int64(12)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_22
		_dollar___unused_15_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_skipLoop(input_13_20.IntVal), int64(10)}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_23
		_dollar___unused_16_24 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_afterIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_beforeIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))), BoxRec_Main_1556200366(GRec_Main_1556200366{Call_Main_freezeSnapshot(input_13_20.IntVal), GRec_Main_1112261219{[]int64{int64(10), int64(11)}, []int64{int64(10)}}}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_24
		__st_ref26 := input_13_20
		__st_ref26 = gopurs_runtime.Int(gopurs_runtime.IntAdd(input_13_20.IntVal, int64(1)))
		__st_value27 := __st_ref26
		_ = __st_value27
		_dollar___unused_17_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{__st_ref26.IntVal, int64(11)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_25
		_dollar___unused_18_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{gopurs_runtime.Apply(Call_Main_snapshotRead(input_13_20.IntVal), gopurs_runtime.Int(int64(5))).IntVal, int64(15)}), gopurs_runtime.Value{})
		_ = _dollar___unused_18_28
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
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
	__st_ref0 := int64(initial_0)
	__st_value1 := int64(__st_ref0)
	__st_ref0 = gopurs_runtime.IntAdd(initial_0, int64(1))
	__st_value2 := int64(__st_ref0)
	_ = __st_value2
	return gopurs_runtime.Func(func(offset_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(gopurs_runtime.IntAdd(__st_value1, offset_4.IntVal))
	})
}

func Call_Main_skipLoop(initial_0 int64) int64 {
	__st_ref0 := int64(initial_0)
	for {
		if !(false) {
			break
		}
		__st_value1 := int64(__st_ref0)
		__st_ref0 = gopurs_runtime.IntAdd(__st_value1, int64(1))
		__st_value2 := int64(__st_ref0)
		_ = __st_value2
		_ = Get_Data_Unit_unit()
	}
	__st_value3 := gopurs_runtime.Value{}
	_ = __st_value3
	return __st_ref0
}

func Call_Main_operationResults(initial_0 int64) []int64 {
	__st_ref0 := int64(initial_0)
	__st_array1 := []gopurs_runtime.Value{}
	__st_ref0 = gopurs_runtime.IntAdd(initial_0, int64(1))
	__st_value2 := int64(__st_ref0)
	__st_array1 = append(__st_array1, gopurs_runtime.Int(__st_value2))
	__st_value3 := int64(int64(len(__st_array1)))
	__st_value4 := int64(__st_ref0)
	__st_array1 = append(__st_array1, gopurs_runtime.Int(gopurs_runtime.IntAdd(__st_value4, __st_value3)))
	__st_value5 := int64(int64(len(__st_array1)))
	_ = __st_value5
	__st_frozen6 := make([]gopurs_runtime.Value, len(__st_array1))
	copy(__st_frozen6, __st_array1)
	return gopurs_runtime.UnboxIntArray(gopurs_runtime.Array(__st_frozen6))
}

func Call_Main_freezeSnapshot(initial_0 int64) GRec_Main_1112261219 {
	return UnboxRec_Main_1112261219(gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_run(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		values_1_0 := gopurs_runtime.Apply(Get_Data_Array_ST_go__new(), gopurs_runtime.Value{})
		_dollar___unused_2_1 := gopurs_runtime.Int(func(_arr gopurs_runtime.Value, _x int64) int64 {
			if _n, _ok := gopurs_runtime.STArrayPushIntFast(_arr, _x); _ok {
				return _n
			}
			return gopurs_runtime.STArrayPushInt(_arr, _x)
		}(values_1_0, initial_0))
		_ = _dollar___unused_2_1
		before_3_2 := gopurs_runtime.STArrayFreeze(values_1_0)
		_dollar___unused_4_3 := gopurs_runtime.Int(func(_arr gopurs_runtime.Value, _x int64) int64 {
			if _n, _ok := gopurs_runtime.STArrayPushIntFast(_arr, _x); _ok {
				return _n
			}
			return gopurs_runtime.STArrayPushInt(_arr, _x)
		}(values_1_0, gopurs_runtime.IntAdd(initial_0, int64(1))))
		_ = _dollar___unused_4_3
		after_5_4 := gopurs_runtime.STArrayUnsafeFreeze(values_1_0)
		return gopurs_runtime.RecordDict2("after", "before", after_5_4, before_3_2)
	})))
}

func Call_Main_collect(step_0 gopurs_runtime.Value, start_1 int64) GRec_Main_1397936957 {
	__st_array0 := []gopurs_runtime.Value{}
	_ = __st_array0
	__st_ref1 := int64(start_1)
	__st_ref2 := true
	__st_ref3 := gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(start_1), gopurs_runtime.Array(nil))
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
				__st_ref3 = gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int((*Constructor_Main_Stop[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(__st_value10))
				__st_value11 := __st_ref3
				_ = __st_value11
				__st_ref2 = false
				__st_value12 := __st_ref2
				_ = __st_value12
				__st_branch6 = Get_Data_Unit_unit()
			} else {
				if __st_value5.Type == 9 && __st_value5.IntVal == 270449853 {
					__st_ref3 = gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(true), gopurs_runtime.Int((*Constructor_Main_Failed[gopurs_runtime.Value])(__st_value5.UnsafePtr).V0), gopurs_runtime.Array(nil))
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

func Call_Main_aliasRead(initial_0 int64) int64 {
	__st_ref0 := int64(initial_0)
	__st_ref0 = gopurs_runtime.IntAdd(initial_0, int64(1))
	__st_value1 := int64(__st_ref0)
	_ = __st_value1
	return __st_ref0
}

func Rebox_Main_1386611502_1469227923(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]int64])(unsafe.Pointer(in))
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

func Rebox_Main_3790796878_2168779490(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[GRec_Main_1112261219] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[struct {
		P_after  []int64
		P_before []int64
	}])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2321845281(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[GRec_Main_677406272] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[struct {
		P_failed bool
		P_next   int64
		P_values [][]int64
	}])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2737952170(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[bool])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_3029796611(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[GRec_Main_681564162] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[struct {
		P_failed bool
		P_next   int64
		P_values []string
	}])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_3343078663(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[GRec_Main_1700619174] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[struct {
		P_failed bool
		P_next   int64
		P_values []int64
	}])(unsafe.Pointer(in))
}

func UnboxRec_Main_1112261219(orig gopurs_runtime.Value) GRec_Main_1112261219 {
	_ = orig
	clone := struct {
		P_after  []int64
		P_before []int64
	}{}
	clone.P_after = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "after"))
	clone.P_before = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "before"))
	return clone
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
	clone.P_failed = (gopurs_runtime.RecordGet(orig, "failed").IntVal) != (0)
	clone.P_next = gopurs_runtime.RecordGet(orig, "next").IntVal
	clone.P_values = gopurs_runtime.UnboxIntArray(gopurs_runtime.RecordGet(orig, "values"))
	return clone
}

func BoxRec_Main_1112261219(orig GRec_Main_1112261219) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("after", "before", gopurs_runtime.IntArray(orig.P_after), gopurs_runtime.IntArray(orig.P_before))
}

func BoxRec_Main_1397936957(orig GRec_Main_1397936957) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), gopurs_runtime.Array(orig.P_values))
}

func BoxRec_Main_1556200366(orig GRec_Main_1556200366) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", BoxRec_Main_1112261219(orig.P_actual), BoxRec_Main_1112261219(orig.P_expected))
}

func BoxRec_Main_1700619174(orig GRec_Main_1700619174) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), gopurs_runtime.IntArray(orig.P_values))
}

func BoxRec_Main_185264366(orig GRec_Main_185264366) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", BoxRec_Main_681564162(orig.P_actual), BoxRec_Main_681564162(orig.P_expected))
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}

func BoxRec_Main_3510178126(orig GRec_Main_3510178126) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", BoxRec_Main_1700619174(orig.P_actual), BoxRec_Main_1700619174(orig.P_expected))
}

func BoxRec_Main_4261876558(orig GRec_Main_4261876558) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", BoxRec_Main_677406272(orig.P_actual), BoxRec_Main_677406272(orig.P_expected))
}

func BoxRec_Main_677406272(orig GRec_Main_677406272) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), func() gopurs_runtime.Value {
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
	return gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(orig.P_failed), gopurs_runtime.Int(orig.P_next), gopurs_runtime.StringArray(orig.P_values))
}

func BoxRec_Main_885756974(orig GRec_Main_885756974) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.IntArray(orig.P_actual), gopurs_runtime.IntArray(orig.P_expected))
}
