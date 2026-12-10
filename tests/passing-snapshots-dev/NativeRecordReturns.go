package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_retainedIsSymbol gopurs_runtime.Value
var once_Main_retainedIsSymbol sync.Once

func Get_Main_retainedIsSymbol() gopurs_runtime.Value {
	once_Main_retainedIsSymbol.Do(func() {
		cache_Main_retainedIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("retained", 8)
		}))
	})
	return cache_Main_retainedIsSymbol
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}))
	})
	return cache_Main_eqRec
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main_showArray
}

func Get_Main_makeC() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeC(n_0_box.IntVal)
	})
}

func Get_Main_runC() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runC(n_0_box.IntVal))
	})
}

func Get_Main_makeB() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeB(n_0_box.IntVal)
	})
}

func Get_Main_runB() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runB(n_0_box.IntVal))
	})
}

func Get_Main_makeA() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_makeA(n_0_box.IntVal)
	})
}

func Get_Main_runA() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runA(n_0_box.IntVal))
	})
}

func Get_Main_firstSummary() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_firstSummary(n_0_box.IntVal)
	})
}

func Get_Main_callDynamic() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_callDynamic(f_0_box, value_1_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runA(int64(5))), gopurs_runtime.Int(int64(25))))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runB(int64(5))), gopurs_runtime.Int(int64(18))), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runC(int64(5))), gopurs_runtime.Int(int64(25))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runA(int64(-1))), gopurs_runtime.Int(int64(-1))), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runB(int64(-1))), gopurs_runtime.Int(int64(-1))), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runC(int64(-1))), gopurs_runtime.Int(int64(-1))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runA(int64(9))), gopurs_runtime.Int(int64(37))), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runB(int64(5))), gopurs_runtime.Int(int64(18))), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_runC(int64(10))), gopurs_runtime.Int(int64(40))), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(int64(42)), gopurs_runtime.Int(int64(42))), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_retainedIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))})))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.RecordDict1("retained", gopurs_runtime.StrWithCodeUnits("keep", 4)), gopurs_runtime.RecordDict1("retained", gopurs_runtime.StrWithCodeUnits("keep", 4))), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}), gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)})), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.StrWithCodeUnits("alpha", 5), gopurs_runtime.StrWithCodeUnits("alpha", 5)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		_dollar___unused_14_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_callDynamic(Get_Worker_decode(), gopurs_runtime.RecordDict4("active", "extra", "id", "name", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(42)), gopurs_runtime.Int(int64(-3)), gopurs_runtime.StrWithCodeUnits("alpha", 5)))), gopurs_runtime.StrWithCodeUnits("negative", 8)), gopurs_runtime.Value{})
		_ = _dollar___unused_14_14
		_dollar___unused_15_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Str(Call_Main_callDynamic(Get_Worker_decode(), gopurs_runtime.RecordDict5("active", "before", "id", "name", "nested", gopurs_runtime.Bool(false), gopurs_runtime.Float(1.25), gopurs_runtime.Int(int64(3)), gopurs_runtime.StrWithCodeUnits("beta", 4), gopurs_runtime.RecordDict1("retained", gopurs_runtime.StrWithCodeUnits("keep", 4))))), gopurs_runtime.StrWithCodeUnits("beta", 4)), gopurs_runtime.Value{})
		_ = _dollar___unused_15_15
		saved_16_16 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Worker_decode(UnboxRec_Main_1632667294(gopurs_runtime.RecordDict4("active", "extra", "id", "name", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(42)), gopurs_runtime.Int(int64(3)), gopurs_runtime.StrWithCodeUnits("alpha", 5))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}())
		refRd_st_18 := gopurs_runtime.AsEffectRef(saved_16_16)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		held_17_17 := refRd_val_18
		_ = held_17_17
		var __t20 gopurs_runtime.Value
		{
			if held_17_17.Type == 9 && held_17_17.IntVal == 2465973597 {
				__t20 = gopurs_runtime.RecordGet((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(held_17_17.UnsafePtr).V0, "name")
				goto end_branch_20
			}
		}
		{
			if held_17_17.Type == 9 && held_17_17.IntVal == 3711209382 {
				__t20 = gopurs_runtime.StrWithCodeUnits("", 0)
				goto end_branch_20
			}
		}
		{
			__t20 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_20:
		_dollar___unused_18_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", __t20, gopurs_runtime.StrWithCodeUnits("alpha", 5)), gopurs_runtime.Value{})
		_ = _dollar___unused_18_19
		first_19_21 := Call_Main_firstSummary(int64(7))
		_dollar___unused_20_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "id")
		}(first_19_21), gopurs_runtime.Int(int64(8))), gopurs_runtime.Value{})
		_ = _dollar___unused_20_22
		_dollar___unused_21_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V2
				}
			}
			return gopurs_runtime.RecordGet(_rec, "name")
		}(first_19_21), gopurs_runtime.StrWithCodeUnits("alpha", 5)), gopurs_runtime.Value{})
		_ = _dollar___unused_21_23
		_dollar___unused_22_24 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "active")
		}(first_19_21), gopurs_runtime.Bool(true)), gopurs_runtime.Value{})
		_ = _dollar___unused_22_24
		missing_23_25 := Call_Main_firstSummary(int64(-1))
		_dollar___unused_24_26 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "id")
		}(missing_23_25), gopurs_runtime.Int(int64(-1))), gopurs_runtime.Value{})
		_ = _dollar___unused_24_26
		_dollar___unused_25_27 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "active")
		}(missing_23_25), gopurs_runtime.Bool(false)), gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_makeC(n_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.RecordDictInterned([]string{"active", "id", "name", "tail", "values", "z"}, []gopurs_runtime.Value{gopurs_runtime.Bool(true), gopurs_runtime.Int(n_0), gopurs_runtime.StrWithCodeUnits("alpha", 5), gopurs_runtime.Bool(false), gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}), gopurs_runtime.StrWithCodeUnits("last", 4)})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys3 = gopurs_runtime.InternRecordKeys3("active", "id", "name")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys3 {
	return cache___gopurs_record_keys_Main_0
}

func Call_Main_runC(n_0 int64) int64 {
	v_1_0 := Call_Worker_decode(UnboxRec_Main_1632667294(gopurs_runtime.RecordDictInterned([]string{"active", "id", "name", "tail", "values", "z"}, []gopurs_runtime.Value{gopurs_runtime.Bool(true), gopurs_runtime.Int(n_0), gopurs_runtime.StrWithCodeUnits("alpha", 5), gopurs_runtime.Bool(false), gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}), gopurs_runtime.StrWithCodeUnits("last", 4)})))
	_ = v_1_0
	if !v_1_0.V2 {
		return int64(-1)
	} else {
		var __t1 int64
		{
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V0
					}
				}
				return gopurs_runtime.RecordGet(_rec, "active")
			}(v_1_0.V1).IntVal) != (0) {
				__t1 = int64(7)
				goto end_branch_1
			}
		}
		{
			__t1 = int64(0)
		}
	end_branch_1:
		return gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "id")
		}(v_1_0.V1).IntVal, int64(3)), __t1)
	}
}

func Call_Main_makeB(n_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict5("active", "before", "id", "name", "nested", gopurs_runtime.Bool(false), gopurs_runtime.Float(1.25), gopurs_runtime.Int(n_0), gopurs_runtime.StrWithCodeUnits("beta", 4), gopurs_runtime.RecordDict1("retained", gopurs_runtime.StrWithCodeUnits("keep", 4)))
}

func Call_Main_runB(n_0 int64) int64 {
	v_1_0 := Call_Worker_decode(UnboxRec_Main_1632667294(gopurs_runtime.RecordDict5("active", "before", "id", "name", "nested", gopurs_runtime.Bool(false), gopurs_runtime.Float(1.25), gopurs_runtime.Int(n_0), gopurs_runtime.StrWithCodeUnits("beta", 4), gopurs_runtime.RecordDict1("retained", gopurs_runtime.StrWithCodeUnits("keep", 4)))))
	_ = v_1_0
	if !v_1_0.V2 {
		return int64(-1)
	} else {
		var __t1 int64
		{
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V0
					}
				}
				return gopurs_runtime.RecordGet(_rec, "active")
			}(v_1_0.V1).IntVal) != (0) {
				__t1 = int64(7)
				goto end_branch_1
			}
		}
		{
			__t1 = int64(0)
		}
	end_branch_1:
		return gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "id")
		}(v_1_0.V1).IntVal, int64(3)), __t1)
	}
}

func Call_Main_makeA(n_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.RecordDict4("active", "extra", "id", "name", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(42)), gopurs_runtime.Int(n_0), gopurs_runtime.StrWithCodeUnits("alpha", 5))
}

func Call_Main_runA(n_0 int64) int64 {
	v_1_0 := Call_Worker_decode(UnboxRec_Main_1632667294(gopurs_runtime.RecordDict4("active", "extra", "id", "name", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(42)), gopurs_runtime.Int(n_0), gopurs_runtime.StrWithCodeUnits("alpha", 5))))
	_ = v_1_0
	if !v_1_0.V2 {
		return int64(-1)
	} else {
		var __t1 int64
		{
			if (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V0
					}
				}
				return gopurs_runtime.RecordGet(_rec, "active")
			}(v_1_0.V1).IntVal) != (0) {
				__t1 = int64(7)
				goto end_branch_1
			}
		}
		{
			__t1 = int64(0)
		}
	end_branch_1:
		return gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
			if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
				return int64(int32((guardedLeft) * (guardedRight)))
			}
			return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
		}(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
				if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V1
				}
			}
			return gopurs_runtime.RecordGet(_rec, "id")
		}(v_1_0.V1).IntVal, int64(3)), __t1)
	}
}

func Call_Main_firstSummary(n_0 int64) gopurs_runtime.Value {
	v_1_0 := Call_Worker_decode(UnboxRec_Main_1632667294(gopurs_runtime.RecordDict4("active", "extra", "id", "name", gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(42)), gopurs_runtime.Int(n_0), gopurs_runtime.StrWithCodeUnits("alpha", 5))))
	if !v_1_0.V2 {
		return gopurs_runtime.RecordDict3("active", "id", "name", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(-1)), gopurs_runtime.StrWithCodeUnits("", 0))
	} else {
		return v_1_0.V1
	}
}

func Call_Main_callDynamic(f_0 gopurs_runtime.Value, value_1 gopurs_runtime.Value) string {
	v_2_0 := gopurs_runtime.Apply(f_0, value_1)
	_ = v_2_0
	{
		if v_2_0.Type == 9 && v_2_0.IntVal == 3711209382 {
			return (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0.StrVal()
		}
	}
	{
		if v_2_0.Type == 9 && v_2_0.IntVal == 2465973597 {
			return func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
				if _rec.Type == gopurs_runtime.TypeRecord3 && _rec.UnsafePtr != nil {
					_d := (*gopurs_runtime.RecordData3)(_rec.UnsafePtr)
					if (_d.RecordKeys3) == (Get___gopurs_record_keys_Main_0()) {
						return _d.V2
					}
				}
				return gopurs_runtime.RecordGet(_rec, "name")
			}((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_2_0.UnsafePtr).V0).StrVal()
		}
	}
	{
		return gopurs_runtime.Fail[string]("Failed pattern match")
	}
}

func UnboxRec_Main_1632667294(orig gopurs_runtime.Value) struct {
	P_active bool
	P_id     int64
	P_name   string
} {
	_ = orig
	clone := struct {
		P_active bool
		P_id     int64
		P_name   string
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 == Get___gopurs_record_keys_Main_0() || (recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "active" && recordProjection_data.RecordKeys3.K1 == "id" && recordProjection_data.RecordKeys3.K2 == "name") {
			clone.P_active = (recordProjection_data.V0.IntVal) != (0)
			clone.P_id = recordProjection_data.V1.IntVal
			clone.P_name = recordProjection_data.V2.StrVal()
			return clone
		}
	}
	clone.P_active = (gopurs_runtime.RecordGet(orig, "active").IntVal) != (0)
	clone.P_id = gopurs_runtime.RecordGet(orig, "id").IntVal
	clone.P_name = gopurs_runtime.RecordGet(orig, "name").StrVal()
	return clone
}
