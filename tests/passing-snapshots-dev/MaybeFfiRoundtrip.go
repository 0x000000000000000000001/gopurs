package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main_showArray
}

func Get_Main_makeMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(present_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_makeMaybe((present_0_box.IntVal) != (0), value_1_box.IntVal)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

//go:noinline
func Get_Main_checkSpan() gopurs_runtime.Value {
	return gopurs_runtime.Func5(func(label_0_box gopurs_runtime.Value, predicate_1_box gopurs_runtime.Value, values_2_box gopurs_runtime.Value, expectedInit_3_box gopurs_runtime.Value, expectedRest_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkSpan(label_0_box.StrVal(), func(boxedFn gopurs_runtime.Value) func(int64) bool {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) bool](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) bool {
				return (gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal) != (0)
			}
		}(predicate_1_box), gopurs_runtime.UnboxIntArray(values_2_box), gopurs_runtime.UnboxIntArray(expectedInit_3_box), gopurs_runtime.UnboxIntArray(expectedRest_4_box))
	})
}

func Get_Main_checkMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkMaybe(label_0_box.StrVal(), expected_1_box.StrVal(), gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](value_2_box))
	})
}

//go:noinline
func Get_Main_checkFindIndex() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(label_0_box gopurs_runtime.Value, expected_1_box gopurs_runtime.Value, predicate_2_box gopurs_runtime.Value, values_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkFindIndex(label_0_box.StrVal(), expected_1_box.StrVal(), func(boxedFn gopurs_runtime.Value) func(int64) bool {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) bool](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) bool {
				return (gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal) != (0)
			}
		}(predicate_2_box), gopurs_runtime.UnboxIntArray(values_3_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_checkMaybe("Nothing roundtrip", "Nothing", (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(nil))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_checkMaybe("Just zero roundtrip", "(Just 0)", (&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(0))})), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_checkMaybe("Just payload roundtrip", "(Just 7)", (&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(7))})), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		savedCases_4_4 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict4("absent", "payload", "present", "zero", gopurs_runtime.Bool(false), gopurs_runtime.Int(int64(7)), gopurs_runtime.Bool(true), gopurs_runtime.Int(int64(0))))
		refRd_st_6 := gopurs_runtime.AsEffectRef(savedCases_4_4)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		cases_5_5 := refRd_val_6
		_ = cases_5_5
		_dollar___unused_6_7 := gopurs_runtime.Apply(Call_Main_checkMaybe("constructed Nothing", "Nothing", func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_5, "absent").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_5, "payload").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply(Call_Main_checkMaybe("constructed Just zero", "(Just 0)", func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_5, "present").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_5, "zero").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		_dollar___unused_8_9 := gopurs_runtime.Apply(Call_Main_checkMaybe("constructed Just payload", "(Just 7)", func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Main_makeMaybe((gopurs_runtime.RecordGet(cases_5_5, "present").IntVal) != (0), gopurs_runtime.RecordGet(cases_5_5, "payload").IntVal)
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		saved_9_10 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_13 := gopurs_runtime.AsEffectRef(saved_9_10)
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		input_10_12 := refRd_val_13
		_ = input_10_12
		_dollar___unused_10_11 := gopurs_runtime.Apply(Call_Main_checkMaybe("empty, false", "Nothing", func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(v_11 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(false)
			}), gopurs_runtime.ArrayValues(input_10_12))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_10_11
		saved_11_14 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_17 := gopurs_runtime.AsEffectRef(saved_11_14)
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		input_12_16 := refRd_val_17
		_ = input_12_16
		_dollar___unused_12_15 := gopurs_runtime.Apply(Call_Main_checkMaybe("empty, true", "Nothing", func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(v_13 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(true)
			}), gopurs_runtime.ArrayValues(input_12_16))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_12_15
		saved_13_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(0)}))
		refRd_st_21 := gopurs_runtime.AsEffectRef(saved_13_18)
		refRd_st_21.Mu.Lock()
		refRd_val_21 := refRd_st_21.Val
		refRd_st_21.Mu.Unlock()
		input_14_20 := refRd_val_21
		_ = input_14_20
		_dollar___unused_14_19 := gopurs_runtime.Apply(Call_Main_checkMaybe("singleton, false", "Nothing", func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(v_15 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(false)
			}), gopurs_runtime.ArrayValues(input_14_20))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_14_19
		saved_15_22 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(0)}))
		refRd_st_25 := gopurs_runtime.AsEffectRef(saved_15_22)
		refRd_st_25.Mu.Lock()
		refRd_val_25 := refRd_st_25.Val
		refRd_st_25.Mu.Unlock()
		input_16_24 := refRd_val_25
		_ = input_16_24
		_dollar___unused_16_23 := gopurs_runtime.Apply(Call_Main_checkMaybe("singleton, true", "(Just 0)", func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(v_17 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(true)
			}), gopurs_runtime.ArrayValues(input_16_24))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_16_23
		saved_17_26 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_29 := gopurs_runtime.AsEffectRef(saved_17_26)
		refRd_st_29.Mu.Lock()
		refRd_val_29 := refRd_st_29.Val
		refRd_st_29.Mu.Unlock()
		input_18_28 := refRd_val_29
		_ = input_18_28
		_dollar___unused_18_27 := gopurs_runtime.Apply(Call_Main_checkMaybe("later match", "(Just 2)", func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(v_19 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_19.IntVal) == (int64(3)))
			}), gopurs_runtime.ArrayValues(input_18_28))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_18_27
		saved_19_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_33 := gopurs_runtime.AsEffectRef(saved_19_30)
		refRd_st_33.Mu.Lock()
		refRd_val_33 := refRd_st_33.Val
		refRd_st_33.Mu.Unlock()
		input_20_32 := refRd_val_33
		_ = input_20_32
		_dollar___unused_20_31 := gopurs_runtime.Apply(Call_Main_checkMaybe("no match", "Nothing", func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(gopurs_runtime.Func(func(v_21 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v_21.IntVal) == (int64(4)))
			}), gopurs_runtime.ArrayValues(input_20_32))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_20_31
		saved_21_34 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		refRd_st_37 := gopurs_runtime.AsEffectRef(saved_21_34)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		input_22_36 := refRd_val_37
		actual_23_38 := Call_Data_Array_span(gopurs_runtime.Func(func(v_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), gopurs_runtime.ArrayValues(input_22_36))
		_dollar___unused_24_39 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(actual_23_38), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _dollar___unused_24_39
		_dollar___unused_25_40 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(actual_23_38), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _dollar___unused_25_40
		__ffi_effect_arg_42 := "span empty"
		_dollar___unused_22_35 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_42)
		_ = _dollar___unused_22_35
		saved_23_43 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1)}))
		refRd_st_46 := gopurs_runtime.AsEffectRef(saved_23_43)
		refRd_st_46.Mu.Lock()
		refRd_val_46 := refRd_st_46.Val
		refRd_st_46.Mu.Unlock()
		input_24_45 := refRd_val_46
		actual_25_47 := Call_Data_Array_span(gopurs_runtime.Func(func(v_25 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), gopurs_runtime.ArrayValues(input_24_45))
		_dollar___unused_26_48 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(actual_25_47), gopurs_runtime.IntArray([]int64{int64(1)})), gopurs_runtime.Value{})
		_ = _dollar___unused_26_48
		_dollar___unused_27_49 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(actual_25_47), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _dollar___unused_27_49
		__ffi_effect_arg_51 := "span singleton all"
		_dollar___unused_24_44 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_51)
		_ = _dollar___unused_24_44
		saved_25_52 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1)}))
		refRd_st_55 := gopurs_runtime.AsEffectRef(saved_25_52)
		refRd_st_55.Mu.Lock()
		refRd_val_55 := refRd_st_55.Val
		refRd_st_55.Mu.Unlock()
		input_26_54 := refRd_val_55
		actual_27_56 := Call_Data_Array_span(gopurs_runtime.Func(func(v_27 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), gopurs_runtime.ArrayValues(input_26_54))
		_dollar___unused_28_57 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(actual_27_56), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _dollar___unused_28_57
		_dollar___unused_29_58 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(actual_27_56), gopurs_runtime.IntArray([]int64{int64(1)})), gopurs_runtime.Value{})
		_ = _dollar___unused_29_58
		__ffi_effect_arg_60 := "span singleton none"
		_dollar___unused_26_53 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_60)
		_ = _dollar___unused_26_53
		saved_27_61 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_64 := gopurs_runtime.AsEffectRef(saved_27_61)
		refRd_st_64.Mu.Lock()
		refRd_val_64 := refRd_st_64.Val
		refRd_st_64.Mu.Unlock()
		input_28_63 := refRd_val_64
		actual_29_65 := Call_Data_Array_span(gopurs_runtime.Func(func(v_29 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), gopurs_runtime.ArrayValues(input_28_63))
		_dollar___unused_30_66 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(actual_29_65), gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)})), gopurs_runtime.Value{})
		_ = _dollar___unused_30_66
		_dollar___unused_31_67 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(actual_29_65), gopurs_runtime.IntArray([]int64{})), gopurs_runtime.Value{})
		_ = _dollar___unused_31_67
		__ffi_effect_arg_69 := "span all"
		_dollar___unused_28_62 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_69)
		_ = _dollar___unused_28_62
		saved_29_70 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{int64(1), int64(2), int64(3)}))
		refRd_st_73 := gopurs_runtime.AsEffectRef(saved_29_70)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		input_30_72 := refRd_val_73
		actual_31_74 := Call_Data_Array_span(gopurs_runtime.Func(func(v_31 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v_31.IntVal) < (int64(3)))
		}), gopurs_runtime.ArrayValues(input_30_72))
		_dollar___unused_32_75 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(actual_31_74), gopurs_runtime.IntArray([]int64{int64(1), int64(2)})), gopurs_runtime.Value{})
		_ = _dollar___unused_32_75
		_dollar___unused_33_76 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(actual_31_74), gopurs_runtime.IntArray([]int64{int64(3)})), gopurs_runtime.Value{})
		_ = _dollar___unused_33_76
		__ffi_effect_arg_78 := "span prefix"
		_dollar___unused_30_71 := Effect_Console_Log_runEffectWorker(__ffi_effect_arg_78)
		_ = _dollar___unused_30_71
		saved_31_79 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(Call_Data_Array_go__range(int64(1), int64(10000))))
		refRd_st_81 := gopurs_runtime.AsEffectRef(saved_31_79)
		refRd_st_81.Mu.Lock()
		refRd_val_81 := refRd_st_81.Val
		refRd_st_81.Mu.Unlock()
		input_32_80 := refRd_val_81
		result_33_82 := Call_Data_Array_span(gopurs_runtime.Func(func(v_33 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), gopurs_runtime.ArrayValues(input_32_80))
		_dollar___unused_34_83 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(result_33_82)))), gopurs_runtime.Int(int64(10000))), gopurs_runtime.Value{})
		_ = _dollar___unused_34_83
		_dollar___unused_35_84 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(result_33_82)))), gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _dollar___unused_35_84
		__ffi_effect_arg_86 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_86)
	})
}

func Call_Main_makeMaybe(present_0 bool, value_1 int64) struct {
	V0 int64
	V1 bool
} {
	{
		if present_0 {
			return struct {
				V0 int64
				V1 bool
			}{value_1, true}
		}
	}
	{
		return struct {
			V0 int64
			V1 bool
		}{int64(0), false}
	}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("init", "rest")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

//go:noinline
func Call_Main_checkSpan(label_0 string, predicate_1 func(int64) bool, values_2 []int64, expectedInit_3 []int64, expectedRest_4 []int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		saved_6_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(values_2))
		refRd_st_2 := gopurs_runtime.AsEffectRef(saved_6_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_7_1 := refRd_val_2
		actual_8_3 := Call_Data_Array_span(func(nativeFn func(int64) bool) gopurs_runtime.Value {
			return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool(nativeFn(boxFnArg0.IntVal))
			}), nativeFn)
		}(predicate_1), gopurs_runtime.ArrayValues(input_7_1))
		_dollar___unused_9_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "init")
		}(actual_8_3), gopurs_runtime.IntArray(expectedInit_3)), gopurs_runtime.Value{})
		_ = _dollar___unused_9_4
		_dollar___unused_10_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), gopurs_runtime.RecordDict2("actual", "expected", func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "rest")
		}(actual_8_3), gopurs_runtime.IntArray(expectedRest_4)), gopurs_runtime.Value{})
		_ = _dollar___unused_10_5
		__ffi_effect_arg_7 := label_0
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
	})
}

func Call_Main_checkMaybe(label_0 string, expected_1 string, value_2 *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		saved_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(value_2)})
		refRd_st_2 := gopurs_runtime.AsEffectRef(saved_4_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		actual_5_1 := refRd_val_2
		_dollar___unused_6_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), "show"), actual_5_1), gopurs_runtime.Str(expected_1)), gopurs_runtime.Value{})
		_ = _dollar___unused_6_3
		__ffi_effect_arg_5 := label_0
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
	})
}

func Call_Main_checkFindIndex(label_0 string, expected_1 string, predicate_2 func(int64) bool, values_3 []int64) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		saved_5_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray(values_3))
		refRd_st_2 := gopurs_runtime.AsEffectRef(saved_5_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_6_1 := refRd_val_2
		_ = input_6_1
		return gopurs_runtime.Apply(Call_Main_checkMaybe(label_0, expected_1, func() *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
			_v := Call_Data_Array_findIndex(func(nativeFn func(int64) bool) gopurs_runtime.Value {
				return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Bool(nativeFn(boxFnArg0.IntVal))
				}), nativeFn)
			}(predicate_2), gopurs_runtime.ArrayValues(input_6_1))
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)}
			}
			return nil
		}()), gopurs_runtime.Value{})
	})
}
