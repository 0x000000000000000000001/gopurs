package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_valueIsSymbol gopurs_runtime.Value
var once_Main_valueIsSymbol sync.Once

func Get_Main_valueIsSymbol() gopurs_runtime.Value {
	once_Main_valueIsSymbol.Do(func() {
		cache_Main_valueIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("value", 5)
		}))
	})
	return cache_Main_valueIsSymbol
}

var cache_Main_positionIsSymbol gopurs_runtime.Value
var once_Main_positionIsSymbol sync.Once

func Get_Main_positionIsSymbol() gopurs_runtime.Value {
	once_Main_positionIsSymbol.Do(func() {
		cache_Main_positionIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("position", 8)
		}))
	})
	return cache_Main_positionIsSymbol
}

var cache_Main_lineIsSymbol gopurs_runtime.Value
var once_Main_lineIsSymbol sync.Once

func Get_Main_lineIsSymbol() gopurs_runtime.Value {
	once_Main_lineIsSymbol.Do(func() {
		cache_Main_lineIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("line", 4)
		}))
	})
	return cache_Main_lineIsSymbol
}

var cache_Main_columnIsSymbol gopurs_runtime.Value
var once_Main_columnIsSymbol sync.Once

func Get_Main_columnIsSymbol() gopurs_runtime.Value {
	once_Main_columnIsSymbol.Do(func() {
		cache_Main_columnIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("column", 6)
		}))
	})
	return cache_Main_columnIsSymbol
}

func Get_Main_namedCallback() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(input_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_namedCallback(input_0_box)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_consume() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(callback_0_box gopurs_runtime.Value, input_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_consume(callback_0_box, input_1_box)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_choose() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(flag_0_box gopurs_runtime.Value, left_1_box gopurs_runtime.Value, right_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_choose((flag_0_box.IntVal) != (0), left_1_box, right_2_box)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		inputRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict2("position", "value", gopurs_runtime.RecordDict2("column", "line", gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3))), gopurs_runtime.Int(int64(7))))
		refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_2_1 := refRd_val_2
		callbackRef_3_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(token_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			{
				if (gopurs_runtime.RecordGet(token_3, "value").IntVal) > (int64(0)) {
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(token_3, "value").IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_3, "position"), "column").IntVal))}))}
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}
		end_branch_4:
			return __t4
		}))
		refRd_st_6 := gopurs_runtime.AsEffectRef(callbackRef_3_3)
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		callback_4_5 := refRd_val_6
		_ = callback_4_5
		_dollar___unused_5_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Maybe_eqMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_consume(callback_4_5, input_2_1)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(9))}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_7
		_dollar___unused_6_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Maybe_eqMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_consume(callback_4_5, gopurs_runtime.RecordUpdate1(input_2_1, "value", gopurs_runtime.Int(int64(0))))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_8
		identityRef_7_9 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(token_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, token_7}))}
		}))
		refRd_st_11 := gopurs_runtime.AsEffectRef(identityRef_7_9)
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		identity_8_10 := refRd_val_11
		_ = identity_8_10
		_dollar___unused_9_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Maybe_eqMaybe(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_positionIsSymbol()), Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_lineIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_columnIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})))))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Maybe_showMaybe(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))))), gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
			_v := Call_Main_consume(identity_8_10, input_2_1)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, input_2_1}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_12
		namedRef_10_13 := gopurs_runtime.NewEffectRef(Get_Main_namedCallback())
		refRd_st_15 := gopurs_runtime.AsEffectRef(namedRef_10_13)
		refRd_st_15.Mu.Lock()
		refRd_val_15 := refRd_st_15.Val
		refRd_st_15.Mu.Unlock()
		named_11_14 := refRd_val_15
		partialRef_12_16 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_consume(), named_11_14))
		refRd_st_18 := gopurs_runtime.AsEffectRef(partialRef_12_16)
		refRd_st_18.Mu.Lock()
		refRd_val_18 := refRd_st_18.Val
		refRd_st_18.Mu.Unlock()
		partial_13_17 := refRd_val_18
		_dollar___unused_14_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Maybe_eqMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(partial_13_17, input_2_1), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(10))}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_19
		factoryRef_15_20 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(token_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(offset_16 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(token_15, "value").IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_15, "position"), "line").IntVal), offset_16.IntVal))
			}), func(offset_16 int64) int64 {
				return gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(token_15, "value").IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_15, "position"), "line").IntVal), offset_16)
			})}))}
		}))
		refRd_st_22 := gopurs_runtime.AsEffectRef(factoryRef_15_20)
		refRd_st_22.Mu.Lock()
		refRd_val_22 := refRd_st_22.Val
		refRd_st_22.Mu.Unlock()
		factory_16_21 := refRd_val_22
		v_17_23 := Call_Main_consume(factory_16_21, input_2_1)
		_ = v_17_23
		var __t29 gopurs_runtime.Value
		if !v_17_23.V1 {
			__t29 = gopurs_runtime.Apply(gopurs_runtime.Apply(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(false), gopurs_runtime.Bool(true))), gopurs_runtime.Value{})
		} else {
			closureRef_18_25 := gopurs_runtime.NewEffectRef(v_17_23.V0)
			refRd_st_27 := gopurs_runtime.AsEffectRef(closureRef_18_25)
			refRd_st_27.Mu.Lock()
			refRd_val_27 := refRd_st_27.Val
			refRd_st_27.Mu.Unlock()
			saved_19_26 := refRd_val_27
			_dollar___unused_20_28 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(saved_19_26, gopurs_runtime.Int(int64(4))), gopurs_runtime.Int(int64(14))), gopurs_runtime.Value{})
			_ = _dollar___unused_20_28
			__t29 = gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Apply(saved_19_26, gopurs_runtime.Int(int64(5))), gopurs_runtime.Int(int64(15))), gopurs_runtime.Value{})
		}
		_dollar___unused_18_24 := __t29
		_ = _dollar___unused_18_24
		flagRef_19_30 := gopurs_runtime.NewEffectRef(gopurs_runtime.Bool(true))
		refRd_st_32 := gopurs_runtime.AsEffectRef(flagRef_19_30)
		refRd_st_32.Mu.Lock()
		refRd_val_32 := refRd_st_32.Val
		refRd_st_32.Mu.Unlock()
		flag_20_31 := refRd_val_32
		other_21_33 := gopurs_runtime.RecordUpdate1(input_2_1, "value", gopurs_runtime.Int(int64(12)))
		_dollar___unused_22_34 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_positionIsSymbol()), Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_lineIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_columnIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))))), gopurs_runtime.RecordDict2("actual", "expected", Call_Main_choose((flag_20_31.IntVal) != (0), input_2_1, other_21_33), input_2_1), gopurs_runtime.Value{})
		_ = _dollar___unused_22_34
		_dollar___unused_23_35 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_positionIsSymbol()), Call_Data_Eq_eqRec(gopurs_runtime.Value{}, gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(gopurs_runtime.Apply(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_lineIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_columnIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))))), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, gopurs_runtime.Apply2(Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol()), gopurs_runtime.Apply(Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol()), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))))), gopurs_runtime.RecordDict2("actual", "expected", Call_Main_choose(((flag_20_31.IntVal) != (0)) != (true), input_2_1, other_21_33), other_21_33), gopurs_runtime.Value{})
		_ = _dollar___unused_23_35
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("position", "value")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Call_Main_namedCallback(input_0 gopurs_runtime.Value) struct {
	V0 int64
	V1 bool
} {
	return struct {
		V0 int64
		V1 bool
	}{gopurs_runtime.IntAdd(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
			_k, _, _v := gopurs_runtime.RecordFields2(_rec)
			if (_k) == (Get___gopurs_record_keys_Main_0()) {
				return _v
			}
		}
		return gopurs_runtime.RecordGet(_rec, "value")
	}(input_0).IntVal, gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
		if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
			_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
			if (_k) == (Get___gopurs_record_keys_Main_0()) {
				return _v
			}
		}
		return gopurs_runtime.RecordGet(_rec, "position")
	}(input_0), "line").IntVal), true}
}

func Call_Main_consume(callback_0 gopurs_runtime.Value, input_1 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 bool
} {
	return func() struct {
		V0 gopurs_runtime.Value
		V1 bool
	} { _v := gopurs_runtime.Apply(callback_0, input_1); if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
		return struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
	}; return struct {
		V0 gopurs_runtime.Value
		V1 bool
	}{V0: gopurs_runtime.Value{}, V1: false} }()
}

func Call_Main_choose(flag_0 bool, left_1 gopurs_runtime.Value, right_2 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if flag_0 {
			return left_1
		}
	}
	{
		return right_2
	}
}
