package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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
		return Call_Main_freezeSnapshot(initial_0_box.IntVal)
	})
}

func Get_Main_collect() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(step_0_box gopurs_runtime.Value, start_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_collect(step_0_box, start_1_box.IntVal)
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
		keptRef_3_4 := gopurs_runtime.NewEffectRef(Call_Main_collect(step_2_2, int64(1)))
		refRd_st_6 := gopurs_runtime.AsEffectRef(keptRef_3_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		first_4_5 := refRd_val_6
		_dollar___unused_5_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", first_4_5, gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(11)), gopurs_runtime.IntArray([]int64{int64(3), int64(6), int64(9)}))), gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		_dollar___unused_6_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", Call_Main_collect(step_2_2, int64(3)), gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(11)), gopurs_runtime.IntArray([]int64{int64(9)}))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_8
		_dollar___unused_7_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", Call_Main_collect(step_2_2, int64(5)), gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(12)), gopurs_runtime.IntArray([]int64{}))), gopurs_runtime.Value{})
		_ = _dollar___unused_7_9
		refRd_st_11 := gopurs_runtime.AsEffectRef(keptRef_3_4)
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		preserved_8_10 := refRd_val_11
		_dollar___unused_9_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", preserved_8_10, gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(11)), gopurs_runtime.IntArray([]int64{int64(3), int64(6), int64(9)}))), gopurs_runtime.Value{})
		_ = _dollar___unused_9_12
		__st_array14 := []gopurs_runtime.Value{}
		_ = __st_array14
		__st_ref15 := int64(int64(0))
		__st_ref16 := true
		__st_ref17 := gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), gopurs_runtime.IntArray([]int64{}))
		for {
			if !(__st_ref16) {
				break
			}
			__st_value18 := int64(__st_ref15)
			_ = __st_value18
			var __st_branch19 gopurs_runtime.Value
			if (__st_value18) < (int64(2)) {
				__st_array14 = append(__st_array14, gopurs_runtime.Int(__st_value18))
				__st_value22 := int64(int64(len(__st_array14)))
				_ = __st_value22
				__st_ref15 = gopurs_runtime.IntAdd(__st_value18, int64(1))
				__st_value23 := int64(__st_ref15)
				_ = __st_value23
				__st_branch19 = Get_Data_Unit_unit()
			} else {
				__st_ref17 = gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(91)), gopurs_runtime.IntArray([]int64{}))
				__st_value20 := __st_ref17
				_ = __st_value20
				__st_ref16 = false
				__st_value21 := __st_ref16
				_ = __st_value21
				__st_branch19 = Get_Data_Unit_unit()
			}
			_ = __st_branch19
		}
		__st_value24 := gopurs_runtime.Value{}
		_ = __st_value24
		_dollar___unused_10_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", __st_ref17, gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(91)), gopurs_runtime.IntArray([]int64{}))), gopurs_runtime.Value{})
		_ = _dollar___unused_10_13
		__st_array26 := []gopurs_runtime.Value{}
		_ = __st_array26
		__st_ref27 := int64(int64(0))
		__st_ref28 := true
		__st_ref29 := gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), gopurs_runtime.StringArray([]string{}))
		for {
			if !(__st_ref28) {
				break
			}
			__st_value30 := int64(__st_ref27)
			_ = __st_value30
			var __st_branch31 gopurs_runtime.Value
			if (__st_value30) < (int64(2)) {
				__st_array26 = append(__st_array26, gopurs_runtime.StrWithCodeUnits("λ😀", 3))
				__st_value36 := int64(int64(len(__st_array26)))
				_ = __st_value36
				__st_ref27 = gopurs_runtime.IntAdd(__st_value30, int64(1))
				__st_value37 := int64(__st_ref27)
				_ = __st_value37
				__st_branch31 = Get_Data_Unit_unit()
			} else {
				__st_frozen32 := make([]gopurs_runtime.Value, len(__st_array26))
				copy(__st_frozen32, __st_array26)
				__st_value33 := __st_frozen32
				__st_ref29 = gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(__st_value30), gopurs_runtime.Array(__st_value33))
				__st_value34 := __st_ref29
				_ = __st_value34
				__st_ref28 = false
				__st_value35 := __st_ref28
				_ = __st_value35
				__st_branch31 = Get_Data_Unit_unit()
			}
			_ = __st_branch31
		}
		__st_value38 := gopurs_runtime.Value{}
		_ = __st_value38
		_dollar___unused_11_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec2()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", __st_ref29, gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(2)), gopurs_runtime.StringArray([]string{"λ😀", "λ😀"}))), gopurs_runtime.Value{})
		_ = _dollar___unused_11_25
		__st_array40 := []gopurs_runtime.Value{}
		_ = __st_array40
		__st_ref41 := int64(int64(0))
		__st_ref42 := true
		__st_ref43 := gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(0)), func() gopurs_runtime.Value {
			arr := [][]int64{}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}())
		for {
			if !(__st_ref42) {
				break
			}
			__st_value44 := int64(__st_ref41)
			_ = __st_value44
			var __st_branch45 gopurs_runtime.Value
			if (__st_value44) < (int64(2)) {
				__st_array40 = append(__st_array40, gopurs_runtime.IntArray([]int64{__st_value44, gopurs_runtime.IntAdd(__st_value44, int64(1))}))
				__st_value50 := int64(int64(len(__st_array40)))
				_ = __st_value50
				__st_ref41 = gopurs_runtime.IntAdd(__st_value44, int64(1))
				__st_value51 := int64(__st_ref41)
				_ = __st_value51
				__st_branch45 = Get_Data_Unit_unit()
			} else {
				__st_frozen46 := make([]gopurs_runtime.Value, len(__st_array40))
				copy(__st_frozen46, __st_array40)
				__st_value47 := __st_frozen46
				__st_ref43 = gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(__st_value44), gopurs_runtime.Array(__st_value47))
				__st_value48 := __st_ref43
				_ = __st_value48
				__st_ref42 = false
				__st_value49 := __st_ref42
				_ = __st_value49
				__st_branch45 = Get_Data_Unit_unit()
			}
			_ = __st_branch45
		}
		__st_value52 := gopurs_runtime.Value{}
		_ = __st_value52
		_dollar___unused_12_39 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec3()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_failedIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_nextIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valuesIsSymbol(), Call_Data_Show_showArray(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))})))), gopurs_runtime.RecordDict2("actual", "expected", __st_ref43, gopurs_runtime.RecordDict3("failed", "next", "values", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(2)), func() gopurs_runtime.Value {
			arr := [][]int64{[]int64{int64(0), int64(1)}, []int64{int64(1), int64(2)}}
			boxed := make([]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				boxed[i] = gopurs_runtime.IntArray(v)
			}
			return gopurs_runtime.Array(boxed)
		}())), gopurs_runtime.Value{})
		_ = _dollar___unused_12_39
		__local_var_13_54 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(10)))
		input_13_53 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_13_54, gopurs_runtime.Value{})
		_dollar___unused_14_55 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray1())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.IntArray(Call_Main_operationResults(input_13_53.IntVal)), gopurs_runtime.IntArray([]int64{int64(11), int64(12)})), gopurs_runtime.Value{})
		_ = _dollar___unused_14_55
		_dollar___unused_15_56 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_skipLoop(input_13_53.IntVal)), gopurs_runtime.Int(int64(10))), gopurs_runtime.Value{})
		_ = _dollar___unused_15_56
		_dollar___unused_16_57 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_afterIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_beforeIsSymbol(), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))), gopurs_runtime.RecordDict2("actual", "expected", Call_Main_freezeSnapshot(input_13_53.IntVal), gopurs_runtime.RecordDict2("after", "before", gopurs_runtime.IntArray([]int64{int64(10), int64(11)}), gopurs_runtime.IntArray([]int64{int64(10)}))), gopurs_runtime.Value{})
		_ = _dollar___unused_16_57
		__st_ref59 := input_13_53
		__st_ref59 = gopurs_runtime.Int(gopurs_runtime.IntAdd(input_13_53.IntVal, int64(1)))
		__st_value60 := __st_ref59
		_ = __st_value60
		_dollar___unused_17_58 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", __st_ref59, gopurs_runtime.Int(int64(11))), gopurs_runtime.Value{})
		_ = _dollar___unused_17_58
		_dollar___unused_18_61 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(Call_Main_snapshotRead(input_13_53.IntVal), gopurs_runtime.Int(int64(5))), gopurs_runtime.Int(int64(15))), gopurs_runtime.Value{})
		_ = _dollar___unused_18_61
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
	return gopurs_runtime.FuncCapInt(Cap1_Main_0, __st_value1)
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

func Call_Main_freezeSnapshot(initial_0 int64) gopurs_runtime.Value {
	values_1_0 := gopurs_runtime.STArrayNew()
	_dollar___unused_2_1 := gopurs_runtime.STArrayPushInt(values_1_0, initial_0)
	_ = _dollar___unused_2_1
	before_3_2 := gopurs_runtime.STArrayFreeze(values_1_0)
	_dollar___unused_4_3 := gopurs_runtime.STArrayPushInt(values_1_0, gopurs_runtime.IntAdd(initial_0, int64(1)))
	_ = _dollar___unused_4_3
	after_5_4 := gopurs_runtime.STArrayUnsafeFreeze(values_1_0)
	return gopurs_runtime.RecordDict2("after", "before", after_5_4, before_3_2)
}

func Call_Main_collect(step_0 gopurs_runtime.Value, start_1 int64) gopurs_runtime.Value {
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
	return __st_ref3
}

func Call_Main_aliasRead(initial_0 int64) int64 {
	__st_ref0 := int64(initial_0)
	__st_ref0 = gopurs_runtime.IntAdd(initial_0, int64(1))
	__st_value1 := int64(__st_ref0)
	_ = __st_value1
	return __st_ref0
}

func Cap1_Main_0(__st_value1 int64, offset_4 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Int(gopurs_runtime.IntAdd(__st_value1, offset_4.IntVal))
}
